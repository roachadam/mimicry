package h2

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"golang.org/x/net/http2"

	"github.com/roachadam/mimicry/profiles"
)

// dataGate is a connection whose peer stopped reading as the request body
// began: a DATA frame's write blocks until the connection closes, as a
// socket's does once its send buffer is full. writing is closed as the
// first one blocks.
type dataGate struct {
	net.Conn
	writing, closed chan struct{}
	block, shut     sync.Once
}

func newDataGate(conn net.Conn) *dataGate {
	return &dataGate{
		Conn:    conn,
		writing: make(chan struct{}),
		closed:  make(chan struct{}),
	}
}

func (g *dataGate) Write(b []byte) (int, error) {
	// A frame header's type is its fourth byte; the framer writes each
	// frame in one call.
	if len(b) >= 9 && http2.FrameType(b[3]) == http2.FrameData {
		g.block.Do(func() {
			close(g.writing)
		})
		<-g.closed

		return 0, net.ErrClosed
	}

	return g.Conn.Write(b)
}

func (g *dataGate) Close() error {
	g.shut.Do(func() {
		close(g.closed)
	})

	return g.Conn.Close()
}

// A request whose context ends while its body's DATA frame is blocked in
// the socket (the peer or a proxy stopped reading) fails with the context's
// error at once: neither RoundTrip nor a read of the response body waits
// for the write lock the blocked frame holds. The RST_STREAM that cannot be
// written closes the connection after resetTimeout, which frees the blocked
// writer; another request in flight then fails as on any lost connection,
// not as one to send again.
func TestCancelWhileBodyWriteBlocked(t *testing.T) {
	for _, tc := range []struct {
		name string
		// answered: the response headers arrived before the context
		// ended, so the caller is reading the body.
		answered bool
	}{
		{
			name: "awaiting the response",
		},
		{
			name:     "reading the response body",
			answered: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := clockwork.NewFakeClockAt(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

			var gate *dataGate

			c, pr := newPeerWith(t, peerConfig{
				profile: profiles.ChromeMacOS().Spec(),
				clock:   clock,
				wrap: func(conn net.Conn) net.Conn {
					gate = newDataGate(conn)
					return gate
				},
			})

			other := roundTripAsync(c, get(t, "/other"))

			pr.headers()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://example.com/upload", strings.NewReader("x"))
			if err != nil {
				t.Fatal(err)
			}

			upload := roundTripAsync(c, req)
			h := pr.headers()

			<-gate.writing

			// What the caller waits on when the context ends: RoundTrip,
			// or a read of the response body.
			ended := make(chan error, 1)

			if tc.answered {
				pr.respond(h.StreamID, 10, nil, false)

				r := <-upload
				if r.err != nil {
					t.Fatal(r.err)
				}

				defer func() {
					_ = r.resp.Body.Close()
				}()

				go func() {
					_, err := io.ReadAll(r.resp.Body)
					ended <- err
				}()
			} else {
				go func() {
					r := <-upload
					if r.err == nil {
						_ = r.resp.Body.Close()
					}

					ended <- r.err
				}()
			}

			cancel()

			select {
			case err := <-ended:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("error %v, want the context's", err)
				}

			case <-time.After(2 * time.Second):
				t.Fatal("still blocked 2 s after the context ended, behind the request body's blocked DATA frame")
			}

			select {
			case <-c.Done():
				t.Fatal("the connection closed before resetTimeout")
			default:
			}

			// The RST_STREAM waits for the write lock under its timer.
			if err := clock.BlockUntilContext(t.Context(), 1); err != nil {
				t.Fatal(err)
			}

			clock.Advance(resetTimeout)
			waitDone(t, c)

			if c.CanTakeNewRequest() {
				t.Fatal("the connection still takes requests with its writer blocked")
			}

			if r := <-other; r.err == nil || errors.Is(r.err, ErrConnUnusable) {
				t.Fatalf("other request in flight: %v, want a non-retryable error", r.err)
			}

			for f := range pr.frames {
				if d, ok := f.(*dataCopy); ok {
					t.Fatalf("a DATA frame of %d bytes went out", len(d.data))
				}
			}
		})
	}
}
