package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/roachadam/mimicry"
	"github.com/roachadam/mimicry/profile"
)

// An SDK's harness driver (the Node SDK's test/fixtures/harness-driver.ts,
// the Python SDK's tests/e2e_driver.py) sends a page's requests and
// WebSocket messages through its SDK as a test here asks. Both speak one
// protocol: a sdkCommand per line on stdin, a sdkAnswer per line on stdout,
// matched by id; commands run concurrently there (a socket's reads wait
// while its writes go). The types below are its schema; each driver
// declares the same fields in its own language. Bytes cross as base64 (Go's
// encoding of []byte in JSON).
//
//	op       args        result
//	"start"  sdkStart    null
//	"send"   sdkSend     null
//	"dial"   sdkDial     the socket's number
//	"write"  sdkMessage  null
//	"read"   sdkMessage  the message's data
//	"close"  sdkMessage  null

// sdkCommand is one command to a driver.
type sdkCommand struct {
	ID   int    `json:"id"`
	Op   string `json:"op"`
	Args any    `json:"args"`
}

// sdkAnswer is a driver's answer to a command: an error, or its result.
type sdkAnswer struct {
	ID     int             `json:"id"`
	Error  string          `json:"error,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
}

// sdkStart creates the driver's client: profile is the profile's JSON
// (profile.Encode), rootCAs PEM.
type sdkStart struct {
	Profile          string `json:"profile"`
	RootCAs          string `json:"rootCAs"`
	DNSServer        string `json:"dnsServer"`
	Proxy            string `json:"proxy"`
	BrowserProxyAuth bool   `json:"browserProxyAuth"`
}

// sdkSend sends one request and reads its response.
type sdkSend struct {
	Method      string      `json:"method"`
	URL         string      `json:"url"`
	Options     sdkOptions  `json:"options"`
	Header      []sdkHeader `json:"header"`
	HeaderOrder []string    `json:"headerOrder"`
	Body        []byte      `json:"body"`
	Stream      bool        `json:"stream"`
	Exact       bool        `json:"exact"`
}

// sdkOptions is mimicry-core's Options (coreOptions), enums as numbers,
// keys the Node SDK's Options (the Node driver hands it on as it is).
type sdkOptions struct {
	Kind            int        `json:"kind"`
	Page            string     `json:"page"`
	Priority        int        `json:"priority"`
	CrossOrigin     int        `json:"crossOrigin"`
	Credentials     int        `json:"credentials"`
	NoCORS          bool       `json:"noCORS"` //nolint:tagliatelle // the Node SDK's key
	Stylesheet      string     `json:"stylesheet"`
	IgnoreCORS      bool       `json:"ignoreCORS"` //nolint:tagliatelle // the Node SDK's key
	HeaderPlacement []sdkPlace `json:"headerPlacement"`
	ClientHints     int        `json:"clientHints"`
}

type sdkPlace struct {
	Header string `json:"header"`
	After  string `json:"after"`
	Before string `json:"before"`
}

// sdkHeader is a header name with its values; none removes a default, as
// in Go.
type sdkHeader struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

// sdkDial opens a WebSocket.
type sdkDial struct {
	URL       string      `json:"url"`
	Page      string      `json:"page"`
	Protocols []string    `json:"protocols"`
	Header    []sdkHeader `json:"header"`
}

// sdkMessage is a message to write to socket WS, or the socket to read
// from or close.
type sdkMessage struct {
	WS     int    `json:"ws"`
	Binary bool   `json:"binary"`
	Data   []byte `json:"data"`
}

// sdkVia sends a page's requests through an SDK's driver.
type sdkVia struct {
	t *testing.T
	// name is the driver's, for errors ("the Node driver").
	name string
	enc  *json.Encoder

	mu      sync.Mutex
	next    int
	waiting map[int]chan sdkAnswer
	// failed is why no command can be answered any more, once set.
	failed error
}

// startSDK starts the driver cmd runs for p's page s, its client reaching
// the page as startCore's does: s's CA, its proxy (credentials given the
// browser's way when browserAuth), else the DNS stub at dns.
func startSDK(t *testing.T, name string, cmd *exec.Cmd, p *profile.Spec, s *pageSession, dns string, browserAuth bool) via {
	t.Helper()

	var stderr lockedBuffer

	cmd.Env = append(os.Environ(), "MIMICRY_CORE="+absPath(t, coreBinary(t)))
	cmd.Stderr = &stderr

	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	v := &sdkVia{
		t:       t,
		name:    name,
		enc:     json.NewEncoder(in),
		waiting: map[int]chan sdkAnswer{},
	}

	done := make(chan struct{})

	go v.answers(out, done)

	t.Cleanup(func() {
		_ = in.Close()

		<-done

		if err := cmd.Wait(); err != nil {
			t.Errorf("%s: %v: %s", name, err, stderr.String())
		}
	})

	spec, err := profile.Encode(p)
	if err != nil {
		t.Fatal(err)
	}

	roots, err := os.ReadFile(s.ca.CertPath)
	if err != nil {
		t.Fatal(err)
	}

	start := sdkStart{
		Profile:          string(spec),
		RootCAs:          string(roots),
		DNSServer:        dns,
		BrowserProxyAuth: browserAuth,
	}
	if s.proxy != nil {
		start.Proxy = s.proxy.String()
	}

	if _, err := v.call("start", start); err != nil {
		t.Fatalf("%s: %v: %s", name, err, stderr.String())
	}

	return v
}

// absPath is p made absolute.
func absPath(t *testing.T, p string) string {
	t.Helper()

	a, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}

	return a
}

// lockedBuffer is a bytes.Buffer safe to read while exec's goroutine
// copies a child's output into it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

// answers hands the driver's answers to their callers until it ends.
func (v *sdkVia) answers(out io.Reader, done chan<- struct{}) {
	defer close(done)

	sc := bufio.NewScanner(out)
	sc.Buffer(nil, 64<<20)

	for sc.Scan() {
		var a sdkAnswer
		if err := json.Unmarshal(sc.Bytes(), &a); err != nil {
			v.fail(fmt.Errorf("%s wrote %q: %w", v.name, sc.Text(), err))

			return
		}

		v.mu.Lock()

		ch := v.waiting[a.ID]
		delete(v.waiting, a.ID)
		v.mu.Unlock()

		if ch != nil {
			ch <- a
		}
	}

	if err := sc.Err(); err != nil {
		v.fail(fmt.Errorf("reading %s: %w", v.name, err))

		return
	}

	v.fail(fmt.Errorf("%s ended", v.name))
}

// fail answers every waiting command with err, and every later one.
func (v *sdkVia) fail(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.failed == nil {
		v.failed = err
	}

	for id, ch := range v.waiting {
		ch <- sdkAnswer{
			ID:    id,
			Error: err.Error(),
		}

		delete(v.waiting, id)
	}
}

// call runs one command and returns its result.
func (v *sdkVia) call(op string, args any) (json.RawMessage, error) {
	ch := make(chan sdkAnswer, 1)

	v.mu.Lock()

	if v.failed != nil {
		v.mu.Unlock()

		return nil, v.failed
	}

	v.next++

	id := v.next

	v.waiting[id] = ch

	err := v.enc.Encode(sdkCommand{
		ID:   id,
		Op:   op,
		Args: args,
	})
	v.mu.Unlock()

	if err != nil {
		return nil, err
	}

	select {
	case a := <-ch:
		if a.Error != "" {
			return nil, errors.New(a.Error)
		}

		return a.Result, nil

	case <-v.t.Context().Done():
		return nil, context.Cause(v.t.Context())
	}
}

// sdkHeaders is h as the drivers take it, by name (HeaderOrderKey left
// out).
func sdkHeaders(h http.Header) []sdkHeader {
	out := make([]sdkHeader, 0, len(h))

	for _, name := range slices.Sorted(maps.Keys(h)) {
		if name == mimicry.HeaderOrderKey {
			continue
		}

		values := h[name]
		if values == nil {
			values = []string{}
		}

		out = append(out, sdkHeader{
			Name:   name,
			Values: values,
		})
	}

	return out
}

func (v *sdkVia) send(q pageReq) error {
	o := coreOptions(q.r)

	places := make([]sdkPlace, 0, len(o.GetHeaderPlacement()))
	for _, pl := range o.GetHeaderPlacement() {
		places = append(places, sdkPlace{
			Header: pl.GetHeader(),
			After:  pl.GetAfter(),
			Before: pl.GetBefore(),
		})
	}

	order := q.header[mimicry.HeaderOrderKey]
	if order == nil {
		order = []string{}
	}

	_, err := v.call("send", sdkSend{
		Method: q.method,
		URL:    q.target,
		Options: sdkOptions{
			Kind:            int(o.GetKind()),
			Page:            o.GetPage(),
			Priority:        int(o.GetPriority()),
			CrossOrigin:     int(o.GetCrossOrigin()),
			Credentials:     int(o.GetCredentials()),
			NoCORS:          o.GetNoCors(),
			Stylesheet:      o.GetStylesheet(),
			IgnoreCORS:      o.GetIgnoreCors(),
			HeaderPlacement: places,
			ClientHints:     int(o.GetClientHints()),
		},
		Header:      sdkHeaders(q.header),
		HeaderOrder: order,
		Body:        []byte(q.body),
		Stream:      q.stream,
		Exact:       q.exact,
	})

	return err
}

func (v *sdkVia) dial(target string, opts mimicry.WebSocketOptions) (wsConn, error) {
	page := ""
	if opts.From != nil {
		page = opts.From.String()
	}

	protocols := opts.Protocols
	if protocols == nil {
		protocols = []string{}
	}

	r, err := v.call("dial", sdkDial{
		URL:       target,
		Page:      page,
		Protocols: protocols,
		Header:    sdkHeaders(opts.Header),
	})
	if err != nil {
		return nil, err
	}

	var id int
	if err := json.Unmarshal(r, &id); err != nil {
		return nil, err
	}

	return sdkSocket{
		v:  v,
		ws: id,
	}, nil
}

// sdkSocket is a WebSocket of an SDK, by its driver's number.
type sdkSocket struct {
	v  *sdkVia
	ws int
}

func (s sdkSocket) write(binary bool, data []byte) error {
	_, err := s.v.call("write", sdkMessage{
		WS:     s.ws,
		Binary: binary,
		Data:   data,
	})

	return err
}

func (s sdkSocket) read() ([]byte, error) {
	r, err := s.v.call("read", sdkMessage{
		WS: s.ws,
	})
	if err != nil {
		return nil, err
	}

	var data []byte
	if err := json.Unmarshal(r, &data); err != nil {
		return nil, err
	}

	if data == nil {
		return []byte{}, nil
	}

	return data, nil
}

func (s sdkSocket) close() error {
	_, err := s.v.call("close", sdkMessage{
		WS: s.ws,
	})

	return err
}
