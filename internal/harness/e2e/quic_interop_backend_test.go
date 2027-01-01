package e2e

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"

	"github.com/roachadam/mimicry/internal/harness/internal/udprelay"
)

// backendOpts configures a backend.
type backendOpts struct {
	// name is the backend's in X-Info.
	name string
	// retry: every connection must validate its address with a Retry.
	retry bool
	// no0RTT: sessions resume without early data.
	no0RTT bool
	// idle is the server's max_idle_timeout (default 30 s).
	idle time.Duration
	// tiny: tiny flow control windows and 2 concurrent request streams.
	tiny bool
	// versions are the QUIC versions the server accepts (default quic-go's,
	// 1 and 2); a client in another answers with Version Negotiation.
	versions []quic.Version
	// streamWindow and connWindow, when set, are the server's stream and
	// connection receive windows, initial and maximum.
	streamWindow, connWindow int
	// bigChain: a certificate chain several times larger than the client's
	// first flight, so the anti-amplification limit holds the server's.
	bigChain bool
	// holdToLimit: the server's datagrams to its first client are held
	// until it reaches its anti-amplification limit (limitGate). Not with
	// dualStack.
	holdToLimit bool
	// chacha: a server without AES hardware, which prefers ChaCha20 (in a
	// child process, GODEBUG=cpu.aes=off).
	chacha bool
	// dualStack: an IPv6 loopback socket besides the IPv4 one, for the
	// client's address to move to.
	dualStack bool
}

// backend is quic-go's HTTP/3 server on a dual-stack socket.
type backend struct {
	name   string
	target udprelay.Target
	srv    *http3.Server
	conns  atomic.Int64
	// keyUpdates counts the 1-RTT key updates the server started.
	keyUpdates atomic.Int64
	// ends are how the server's connections ended, for a failure's
	// message; amplification is the largest ratio, over its connections,
	// of the bytes the server sent to the bytes it had received while the
	// client's address was unvalidated (connTrace).
	mu            sync.Mutex
	ends          []string
	amplification float64
	// hellos are the extension types of each ClientHello received.
	hellos [][]uint16
	// closed is closed when /close has closed its connection.
	closed    chan struct{}
	closeOnce sync.Once
	rejected  atomic.Bool
	// streamBlocked counts the STREAM_DATA_BLOCKED frames received in
	// 1-RTT packets.
	streamBlocked atomic.Int64
	// tooEarly counts the requests answered 425 Too Early.
	tooEarly atomic.Int64
}

// backend starts a backend for the case, stopped when it ends.
func (e *interopEnv) backend(opts backendOpts) *backend {
	t := e.t
	t.Helper()

	if opts.chacha {
		b := e.childBackend(opts)

		e.backends = append(e.backends, b)

		return b
	}

	cert := e.pki.leaf
	if opts.bigChain {
		cert = e.pki.bigChain
	}

	b, stop, err := startBackend(opts, cert, e.pki.ticketKey)
	if err != nil {
		t.Fatal(err)
	}

	e.onClose(stop)

	e.backends = append(e.backends, b)

	return b
}

// h3Stream takes over w's HTTP/3 stream. The backend's handlers run under
// http3.Server, whose ResponseWriters are all HTTPStreamers.
func h3Stream(w http.ResponseWriter) *http3.Stream {
	s, ok := w.(http3.HTTPStreamer)
	if !ok {
		panic(fmt.Sprintf("h3Stream: %T is not an http3.HTTPStreamer", w))
	}

	return s.HTTPStream()
}

// taggedCIDs issues 8-byte connection IDs that start with tag, which the
// relay routes a moving client by (udprelay.Target.CIDTag); nil, quic-go's
// own, for tag 0.
func taggedCIDs(tag byte) quic.ConnectionIDGenerator {
	if tag == 0 {
		return nil
	}

	return cidTag(tag)
}

type cidTag byte

func (t cidTag) GenerateConnectionID() (quic.ConnectionID, error) {
	b := make([]byte, t.ConnectionIDLen())

	_, _ = rand.Read(b)
	b[0] = byte(t)

	return quic.ConnectionIDFromBytes(b), nil
}

func (cidTag) ConnectionIDLen() int {
	return 8
}

// startBackend starts a backend; stop closes it.
func startBackend(opts backendOpts, cert tls.Certificate, ticketKey [32]byte) (*backend, func(), error) {
	// Loopback addresses, never a wildcard: a wildcard socket shares its
	// port with any socket bound to a loopback address, which then takes
	// its datagrams (another case's relay, say).
	v4, err := net.ListenUDP("udp4", &net.UDPAddr{
		IP: net.IPv4(127, 0, 0, 1),
	})
	if err != nil {
		return nil, nil, err
	}

	b := &backend{
		name: opts.name,
		target: udprelay.Target{
			IPv4: netip.MustParseAddrPort(v4.LocalAddr().String()),
		},
		closed: make(chan struct{}),
	}

	var pc net.PacketConn = v4

	if opts.dualStack {
		v6, err := net.ListenUDP("udp6", &net.UDPAddr{
			IP: net.IPv6loopback,
		})
		if err != nil {
			_ = v4.Close()
			return nil, nil, err
		}

		b.target.IPv6 = netip.MustParseAddrPort(v6.LocalAddr().String())
		pc = newDualConn(v4, v6)
	}

	if opts.holdToLimit {
		pc = newLimitGate(v4)
	}

	tlsConf := http3.ConfigureTLSConfig(&tls.Config{
		Certificates: []tls.Certificate{
			cert,
		},
		MinVersion: tls.VersionTLS13,
	})
	tlsConf.SetSessionTicketKeys([][32]byte{
		ticketKey,
	})

	tlsConf.GetConfigForClient = func(ch *tls.ClientHelloInfo) (*tls.Config, error) {
		b.mu.Lock()

		b.hellos = append(b.hellos, ungreased(ch.Extensions))

		b.mu.Unlock()

		return nil, nil //nolint:nilnil // nil keeps tlsConf (crypto/tls)
	}

	qconf := &quic.Config{
		MaxIdleTimeout: cmp.Or(opts.idle, 30*time.Second),
		Allow0RTT:      !opts.no0RTT,
		Tracer:         b.tracer,
		Versions:       opts.versions,
	}
	if opts.streamWindow > 0 {
		qconf.InitialStreamReceiveWindow = uint64(opts.streamWindow)
		qconf.MaxStreamReceiveWindow = uint64(opts.streamWindow)
	}

	if opts.connWindow > 0 {
		qconf.InitialConnectionReceiveWindow = uint64(opts.connWindow)
		qconf.MaxConnectionReceiveWindow = uint64(opts.connWindow)
	}

	if opts.tiny {
		qconf.InitialStreamReceiveWindow = 8 * kib
		qconf.MaxStreamReceiveWindow = 8 * kib
		qconf.InitialConnectionReceiveWindow = 16 * kib
		qconf.MaxConnectionReceiveWindow = 16 * kib
		qconf.MaxIncomingStreams = 2
	}

	if opts.name != "" {
		b.target.CIDTag = opts.name[0]
	}

	tr := &quic.Transport{
		Conn:                  pc,
		ConnectionIDGenerator: taggedCIDs(b.target.CIDTag),
		ConnContext: func(ctx context.Context, _ *quic.ClientInfo) (context.Context, error) {
			return context.WithValue(ctx, connTraceKey{}, &connTrace{
				streams: map[quic.StreamID]*streamStart{},
			}), nil
		},
	}
	if opts.retry {
		tr.VerifySourceAddress = func(net.Addr) bool {
			return true
		}
	}

	ln, err := tr.ListenEarly(tlsConf, qconf)
	if err != nil {
		_ = pc.Close()
		return nil, nil, err
	}

	b.srv = &http3.Server{
		Handler: interopHandler(b),
		ConnContext: func(ctx context.Context, c *quic.Conn) context.Context {
			ct, _ := c.Context().Value(connTraceKey{}).(*connTrace)

			return context.WithValue(ctx, serverConnKey{}, &serverConn{
				qc: c,
				id: b.conns.Add(1),
				ct: ct,
			})
		},
	}

	done := make(chan struct{})

	go func() {
		defer close(done)

		_ = b.srv.ServeListener(ln)
	}()

	stop := func() {
		_ = b.srv.Close()
		_ = ln.Close()
		_ = tr.Close()
		_ = pc.Close()

		<-done
	}

	return b, stop, nil
}

// limitGate is a server socket that holds the server's datagrams to its
// first client until the server has sent three times the bytes it received
// from it, its anti-amplification limit (RFC 9000, section 8.1), then sends
// them in order and holds nothing more.
//
// Before the handshake is confirmed quic-go sends one datagram per turn of
// its run loop and takes in what has arrived between two (Conn.sendPackets).
// On loopback a run loop stalled by a loaded machine let the client's
// Handshake ACK in, validating its address, before the server reached its
// limit. Held, nothing of the flight can be acknowledged before the server
// is at its limit, as on any path whose round trip is longer than the
// server takes to send it. The bytes are counted as quic-go counts them,
// whole datagrams in and out; a server that stops short of the limit is let
// go after limitGateValve.
type limitGate struct {
	net.PacketConn

	udp *net.UDPConn

	mu sync.Mutex
	// client is the first client's address, once it has sent; in and out
	// count the bytes received from and sent to it while the gate holds
	// the datagrams to it (held).
	client  net.Addr
	in, out int
	held    [][]byte
	open    bool
	valve   *time.Timer
}

// limitGateValve is how long a limitGate holds a server that has stopped
// short of its limit (a chain too small for the case).
const limitGateValve = 5 * time.Second

func newLimitGate(udp *net.UDPConn) *limitGate {
	return &limitGate{
		PacketConn: udp,
		udp:        udp,
	}
}

func (g *limitGate) ReadFrom(p []byte) (int, net.Addr, error) {
	n, from, err := g.PacketConn.ReadFrom(p)
	if err != nil {
		return n, from, err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.client == nil {
		g.client = from
	}

	if !g.open && from.String() == g.client.String() {
		g.in += n
	}

	return n, from, nil
}

func (g *limitGate) WriteTo(p []byte, addr net.Addr) (int, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.open || g.client == nil || addr.String() != g.client.String() {
		return g.PacketConn.WriteTo(p, addr)
	}

	g.out += len(p)

	g.held = append(g.held, bytes.Clone(p))

	if g.valve == nil {
		g.valve = time.AfterFunc(limitGateValve, func() {
			g.mu.Lock()
			defer g.mu.Unlock()

			g.release()
		})
	}

	if g.out >= 3*g.in {
		g.release()
	}

	return len(p), nil
}

// release sends the held datagrams and opens the gate; g.mu must be held.
func (g *limitGate) release() {
	if g.open {
		return
	}

	g.open = true
	g.valve.Stop()

	for _, b := range g.held {
		_, _ = g.PacketConn.WriteTo(b, g.client)
	}

	g.held = nil
}

// SetReadBuffer and SetWriteBuffer size the socket's buffers, as quic-go
// asks.
func (g *limitGate) SetReadBuffer(n int) error {
	return g.udp.SetReadBuffer(n)
}

func (g *limitGate) SetWriteBuffer(n int) error {
	return g.udp.SetWriteBuffer(n)
}

// dualConn is one PacketConn over an IPv4 and an IPv6 socket: it reads
// from both and writes each datagram from the socket of its address's
// family, so a server on it sees its client move between the two.
type dualConn struct {
	v4, v6 *net.UDPConn
	in     chan dualPacket
	done   chan struct{}
	once   sync.Once

	mu       sync.Mutex
	deadline time.Time
	wake     chan struct{}
}

type dualPacket struct {
	b    []byte
	from net.Addr
}

func newDualConn(v4, v6 *net.UDPConn) *dualConn {
	c := &dualConn{
		v4:   v4,
		v6:   v6,
		in:   make(chan dualPacket, 256),
		done: make(chan struct{}),
		wake: make(chan struct{}),
	}
	for _, s := range []*net.UDPConn{v4, v6} {
		go func() {
			for {
				buf := make([]byte, 64*kib)

				n, from, err := s.ReadFrom(buf)
				if err != nil {
					return
				}

				select {
				case c.in <- dualPacket{
					b:    buf[:n],
					from: from,
				}:
				case <-c.done:
					return
				}
			}
		}()
	}

	return c
}

func (c *dualConn) ReadFrom(p []byte) (int, net.Addr, error) {
	for {
		n, from, again, err := c.readOnce(p)
		if !again {
			return n, from, err
		}
	}
}

// readOnce waits for a datagram until the read deadline; again: the
// deadline changed meanwhile.
func (c *dualConn) readOnce(p []byte) (n int, from net.Addr, again bool, err error) {
	c.mu.Lock()

	deadline, wake := c.deadline, c.wake
	c.mu.Unlock()

	var expired <-chan time.Time
	if !deadline.IsZero() {
		d := time.Until(deadline)
		if d <= 0 {
			return 0, nil, false, os.ErrDeadlineExceeded
		}

		t := time.NewTimer(d)

		defer t.Stop()

		expired = t.C
	}

	select {
	case pkt := <-c.in:
		return copy(p, pkt.b), pkt.from, false, nil
	case <-c.done:
		return 0, nil, false, net.ErrClosed
	case <-expired:
		return 0, nil, false, os.ErrDeadlineExceeded
	case <-wake:
		return 0, nil, true, nil
	}
}

func (c *dualConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	ua, ok := addr.(*net.UDPAddr)
	if !ok {
		return 0, fmt.Errorf("dualConn: address %v", addr)
	}

	if ua.IP.To4() != nil {
		return c.v4.WriteTo(p, addr)
	}

	return c.v6.WriteTo(p, addr)
}

func (c *dualConn) Close() error {
	c.once.Do(func() {
		close(c.done)
	})

	return errors.Join(c.v4.Close(), c.v6.Close())
}

func (c *dualConn) LocalAddr() net.Addr {
	return c.v4.LocalAddr()
}

func (c *dualConn) SetDeadline(t time.Time) error {
	return c.SetReadDeadline(t)
}

// SetReadDeadline wakes a waiting ReadFrom, which takes up the new one.
func (c *dualConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.deadline = t
	close(c.wake)

	c.wake = make(chan struct{})

	return nil
}

func (c *dualConn) SetWriteDeadline(time.Time) error {
	return nil
}

// SetReadBuffer and SetWriteBuffer size both sockets' buffers, as quic-go
// asks.
func (c *dualConn) SetReadBuffer(n int) error {
	return errors.Join(c.v4.SetReadBuffer(n), c.v6.SetReadBuffer(n))
}

func (c *dualConn) SetWriteBuffer(n int) error {
	return errors.Join(c.v4.SetWriteBuffer(n), c.v6.SetWriteBuffer(n))
}
