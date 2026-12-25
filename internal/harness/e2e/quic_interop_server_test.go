package e2e

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/qlog"
	"github.com/quic-go/quic-go/qlogwriter"

	"github.com/roachadam/mimicry/internal/harness/internal/udprelay"
)

// shutdown sends GOAWAY and closes the backend once its requests are done.
func (b *backend) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	_ = b.srv.Shutdown(ctx)
}

// tracer is the backend's qlog: it counts the server's own 1-RTT key
// updates and keeps how each connection ended, and writes every event to
// $QLOGDIR when it is set.
func (b *backend) tracer(ctx context.Context, isClient bool, id quic.ConnectionID) qlogwriter.Trace {
	ct, _ := ctx.Value(connTraceKey{}).(*connTrace)

	return &serverTrace{
		b:     b,
		ct:    ct,
		inner: qlog.DefaultConnectionTracer(ctx, isClient, id),
	}
}

type serverTrace struct {
	b     *backend
	ct    *connTrace
	inner qlogwriter.Trace
}

func (t *serverTrace) AddProducer() qlogwriter.Recorder {
	r := &serverRecorder{
		b:  t.b,
		ct: t.ct,
	}
	if t.inner != nil {
		r.inner = t.inner.AddProducer()
	}

	return r
}

func (t *serverTrace) SupportsSchemas(schema string) bool {
	return schema == qlog.EventSchema
}

type serverRecorder struct {
	b     *backend
	ct    *connTrace
	inner qlogwriter.Recorder
}

func (r *serverRecorder) RecordEvent(ev qlogwriter.Event) {
	switch ev := ev.(type) {
	case qlog.KeyUpdated:
		if ev.KeyType == qlog.KeyTypeServer1RTT && ev.Trigger == qlog.KeyUpdateLocal {
			r.b.keyUpdates.Add(1)
		}

	case qlog.PacketReceived:
		r.ct.received(ev.Raw.Length, ev.Header.PacketType == qlog.PacketTypeHandshake)

		for _, f := range ev.Frames {
			switch f := f.Frame.(type) {
			case *qlog.StreamFrame:
				if f.Offset == 0 {
					r.ct.started(f.StreamID, ev.Header.PacketType == qlog.PacketType0RTT)
				}

			case *qlog.StreamDataBlockedFrame:
				if ev.Header.PacketType == qlog.PacketType1RTT {
					r.b.streamBlocked.Add(1)
				}
			}
		}

	case qlog.PacketDropped:
		r.ct.received(ev.Raw.Length, false)

	case qlog.PacketSent:
		if a, ok := r.ct.sent(ev.Raw.Length); ok {
			r.b.mu.Lock()

			r.b.amplification = max(r.b.amplification, a)
			r.b.mu.Unlock()
		}

	case qlog.ConnectionClosed:
		r.b.mu.Lock()

		r.b.ends = append(r.b.ends, fmt.Sprintf("%s %s %q", ev.Initiator, ev.Trigger, ev.Reason))
		r.b.mu.Unlock()
	}

	if r.inner != nil {
		r.inner.RecordEvent(ev)
	}
}

func (r *serverRecorder) Close() error {
	if r.inner != nil {
		return r.inner.Close()
	}

	return nil
}

type serverConnKey struct{}

type serverConn struct {
	qc *quic.Conn
	id int64
	ct *connTrace
}

type connTraceKey struct{}

// connTrace is what a server connection's qlog saw: in which packets each
// stream began, and the bytes the server received and sent before the
// client's address was validated.
type connTrace struct {
	mu      sync.Mutex
	streams map[quic.StreamID]*streamStart
	// validated: a Handshake packet from the client has been processed,
	// which validates its address (RFC 9000, section 8.1). Until then
	// in and out count the bytes the server received and sent, as its
	// anti-amplification limit does.
	validated bool
	in, out   int
}

// received counts n bytes received: a packet, a Handshake packet when
// handshake, or what the server dropped of a datagram (a padding of zeros
// after the packets, as Firefox sends).
func (c *connTrace) received(n int, handshake bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handshake {
		c.validated = true
	}

	if !c.validated {
		c.in += n
	}
}

// sent counts a packet of n bytes sent. Before the client's address is
// validated it returns the ratio of the bytes sent to the bytes received
// so far, and true.
func (c *connTrace) sent(n int) (float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.validated || c.in == 0 {
		return 0, false
	}

	c.out += n

	return float64(c.out) / float64(c.in), true
}

// streamStart is how a stream began: done is closed once its first bytes
// (offset 0) have arrived, in a 0-RTT packet when zeroRTT.
type streamStart struct {
	done    chan struct{}
	zeroRTT bool
}

// start returns id's streamStart.
func (c *connTrace) start(id quic.StreamID) *streamStart {
	c.mu.Lock()
	defer c.mu.Unlock()

	s := c.streams[id]
	if s == nil {
		s = &streamStart{
			done: make(chan struct{}),
		}
		c.streams[id] = s
	}

	return s
}

// started records that id's first bytes arrived, in a 0-RTT packet or
// not; a retransmission of them changes nothing.
func (c *connTrace) started(id quic.StreamID, zeroRTT bool) {
	s := c.start(id)

	c.mu.Lock()
	defer c.mu.Unlock()

	select {
	case <-s.done:
	default:
		s.zeroRTT = zeroRTT
		close(s.done)
	}
}

// inZeroRTT reports whether id's first bytes arrived in a 0-RTT packet.
// quic-go hands a packet's frames to its streams before it logs the
// packet, so a handler reading the request may have to wait for the log;
// false if ctx ends first.
func (c *connTrace) inZeroRTT(ctx context.Context, id quic.StreamID) bool {
	s := c.start(id)

	select {
	case <-s.done:
		return s.zeroRTT
	case <-ctx.Done():
		return false
	}
}

// HTTP/3 error codes (RFC 9114, section 8.1).
const (
	h3NoError          = 0x100
	h3RequestRejected  = 0x10b
	h3RequestCancelled = 0x10c
)

// interopHandler serves the cases' requests; b is nil on the TCP server.
//
//	/info            nothing but X-Info
//	/bytes?n=&seed=  n bytes of seed's stream
//	/upload          the body's length and SHA-256
//	/reset?n=        n bytes, then the stream reset (H3_REQUEST_CANCELLED)
//	/reject          H3_REQUEST_REJECTED on the backend's first one
//	/close           a response, then CONNECTION_CLOSE (H3_NO_ERROR)
//	/too-early       425 Too Early if it arrived in 0-RTT
func interopHandler(b *backend) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sc, _ := r.Context().Value(serverConnKey{}).(*serverConn)

		var info connInfo

		if sc != nil {
			info = infoOf(b, sc, r)

			j, err := json.Marshal(info)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)

				return
			}

			w.Header().Set("X-Info", string(j))
		}

		q := r.URL.Query()
		n, _ := strconv.Atoi(q.Get("n"))

		switch r.URL.Path {
		case "/info":
		case "/bytes":
			seed, _ := strconv.ParseUint(q.Get("seed"), 10, 64)

			w.Header().Set("Content-Length", strconv.Itoa(n))

			_, _ = w.Write(interopBytes(n, seed))

		case "/upload":
			h := sha256.New()

			m, err := io.Copy(h, r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)

				return
			}

			_, _ = fmt.Fprintf(w, "%d %x", m, h.Sum(nil))

		case "/reset":
			if sc == nil {
				w.WriteHeader(http.StatusNotFound)

				return
			}

			w.WriteHeader(http.StatusOK)

			_, _ = w.Write(interopBytes(n, 1))
			_ = http.NewResponseController(w).Flush()

			str := h3Stream(w)
			str.CancelWrite(h3RequestCancelled)
			str.CancelRead(h3RequestCancelled)

		case "/reject":
			if sc != nil && b.rejected.CompareAndSwap(false, true) {
				// Unprocessed, so no response (RFC 9114, 4.1.1).
				// HTTPStream flushes a 200 HEADERS first, which a client
				// would read before the reset when it goes out first;
				// a write deadline already past keeps it off the stream.
				_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(-time.Second))

				str := h3Stream(w)
				str.CancelWrite(h3RequestRejected)
				str.CancelRead(h3RequestRejected)
			}

		case "/close":
			if sc == nil {
				w.WriteHeader(http.StatusNotFound)

				return
			}

			_ = http.NewResponseController(w).Flush()

			go func() {
				time.Sleep(50 * time.Millisecond)

				_ = sc.qc.CloseWithError(h3NoError, "")

				b.closeOnce.Do(func() {
					close(b.closed)
				})
			}()

		case "/too-early":
			if info.Early {
				b.tooEarly.Add(1)
				w.WriteHeader(http.StatusTooEarly)
			}

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

// infoOf is sc's connInfo, as of now, for request r.
func infoOf(b *backend, sc *serverConn, r *http.Request) connInfo {
	cs := sc.qc.ConnectionState()
	info := connInfo{
		Backend:  b.name,
		Conn:     sc.id,
		Resumed:  cs.TLS.DidResume,
		Used0RTT: cs.Used0RTT,
		Cipher:   cs.TLS.CipherSuite,
		Remote:   sc.qc.RemoteAddr().String(),
	}

	// Every request on the backend's HTTP/3 server has a body that knows
	// its stream, GET's included.
	str, ok := r.Body.(interface{ StreamID() quic.StreamID })
	if !ok {
		panic(fmt.Sprintf("infoOf: the request's body (%T) knows no stream", r.Body))
	}

	info.Early = sc.ct.inZeroRTT(r.Context(), str.StreamID())

	return info
}

const (
	extPreSharedKey = 41
	extEarlyData    = 42
)

// lastHello returns the extension types of the last ClientHello b
// received that offered a ticket (pre_shared_key).
func (b *backend) lastHello(t *testing.T) []uint16 {
	t.Helper()

	b.mu.Lock()
	defer b.mu.Unlock()

	for _, h := range slices.Backward(b.hellos) {
		if slices.Contains(h, extPreSharedKey) {
			return h
		}
	}

	t.Fatalf("backend %s received no hello offering a ticket", b.name)

	return nil
}

// ungreased copies exts with every GREASE value (RFC 8701) as 0x0a0a, so
// hellos compare whatever values they drew.
func ungreased(exts []uint16) []uint16 {
	out := make([]uint16, len(exts))
	for i, t := range exts {
		if t&0x0f0f == 0x0a0a && t>>8 == t&0xff {
			t = 0x0a0a
		}

		out[i] = t
	}

	return out
}

// sameSet reports whether a and b hold the same extension types, in any
// order (a shuffling profile reorders them per hello).
func sameSet(a, b []uint16) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

// interopPKI is the cases' certificates: a root the client trusts, the
// origin's leaf under it, and a large chain (leaf and padded
// intermediates) for the amplification case.
type interopPKI struct {
	roots     *x509.CertPool
	leaf      tls.Certificate
	bigChain  tls.Certificate
	ticketKey [32]byte
	// dir holds the leaf's PEM files, for the child process.
	dir string
}

// bigChainIntermediates and bigChainPad size the large chain: about 16 KB,
// over four times what any profile's first flight lets the server send.
const (
	bigChainIntermediates = 4
	bigChainPad           = 3000
)

func newInteropPKI(t *testing.T) *interopPKI {
	t.Helper()

	now := time.Now()
	rootKey, rootCert := mustCert(t, nil, nil, "interop root", nil, true, 0, now)
	pki := &interopPKI{
		roots: x509.NewCertPool(),
		dir:   t.TempDir(),
	}
	pki.roots.AddCert(rootCert)

	if _, err := rand.Read(pki.ticketKey[:]); err != nil {
		t.Fatal(err)
	}

	leafKey, leafCert := mustCert(t, rootKey, rootCert, interopHost, []string{interopHost}, false, 0, now)

	pki.leaf = tls.Certificate{
		Certificate: [][]byte{
			leafCert.Raw,
		},
		PrivateKey: leafKey,
		Leaf:       leafCert,
	}
	// leaf <- intermediate n <- ... <- intermediate 1 <- root.
	parentKey, parentCert := rootKey, rootCert

	var chain [][]byte

	for i := range bigChainIntermediates {
		parentKey, parentCert = mustCert(t, parentKey, parentCert, fmt.Sprintf("interop intermediate %d", i+1), nil, true, bigChainPad, now)
		chain = append([][]byte{parentCert.Raw}, chain...)
	}

	bigKey, bigLeaf := mustCert(t, parentKey, parentCert, interopHost, []string{interopHost}, false, bigChainPad, now)

	pki.bigChain = tls.Certificate{
		Certificate: append([][]byte{bigLeaf.Raw}, chain...),
		PrivateKey:  bigKey,
		Leaf:        bigLeaf,
	}

	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		t.Fatal(err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: leafCert.Raw,
	})
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyDER,
	})

	for name, data := range map[string][]byte{
		"cert.pem": certPEM,
		"key.pem":  keyPEM,
	} {
		if err := os.WriteFile(filepath.Join(pki.dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return pki
}

// mustCert issues a certificate for cn (self-signed without a parent),
// padded with a non-critical extension of pad bytes.
func mustCert(t *testing.T, parentKey *ecdsa.PrivateKey, parent *x509.Certificate, cn string, dns []string, ca bool, pad int, now time.Time) (*ecdsa.PrivateKey, *x509.Certificate) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		t.Fatal(err)
	}

	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: cn,
		},
		DNSNames:              dns,
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		BasicConstraintsValid: true,
		IsCA:                  ca,
		KeyUsage:              x509.KeyUsageDigitalSignature,
	}
	if ca {
		tmpl.KeyUsage |= x509.KeyUsageCertSign
	} else {
		tmpl.ExtKeyUsage = []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		}
	}

	if pad > 0 {
		tmpl.ExtraExtensions = []pkix.Extension{
			{
				// A private OID (Go's own arc), ignored by verifiers.
				Id:    asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 11129, 99, 1},
				Value: bytes.Repeat([]byte{0x04}, pad),
			},
		}
	}

	if parent == nil {
		parent, parentKey = tmpl, key
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, parentKey)
	if err != nil {
		t.Fatal(err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	return key, cert
}

// interopChildEnv makes the test binary a backend (TestMain): its value is
// the directory with the leaf's PEM files.
const interopChildEnv = "MIMICRY_INTEROP_BACKEND"

// childBackend starts a backend in a child process with AES hardware
// support off, so crypto/tls prefers ChaCha20-Poly1305 (Go's server picks
// AES-GCM only when it has the hardware and the client lists it first, as
// every profile does). It serves until the case ends.
func (e *interopEnv) childBackend(opts backendOpts) *backend {
	t := e.t
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^$") //nolint:gosec // the test binary itself

	cmd.Env = append(os.Environ(), interopChildEnv+"="+e.pki.dir, "GODEBUG=cpu.aes=off", "MIMICRY_INTEROP_NAME="+opts.name)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	e.onClose(func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	})

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("child backend: %v", err)
	}

	port, err := strconv.ParseUint(strings.TrimSpace(line), 10, 16)
	if err != nil {
		t.Fatalf("child backend said %q", line)
	}

	return &backend{
		name: opts.name,
		target: udprelay.Target{
			IPv4: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(port)),
		},
		closed: make(chan struct{}),
	}
}

// runChildBackend is the child process of childBackend: it serves a
// backend with dir's certificate, prints its port, and stops when its
// standard input closes.
func runChildBackend(dir string) int {
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	b, stop, err := startBackend(backendOpts{
		name: os.Getenv("MIMICRY_INTEROP_NAME"),
	}, cert, key)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}
	defer stop()

	fmt.Println(b.target.IPv4.Port())

	_, _ = io.Copy(io.Discard, os.Stdin)

	return 0
}
