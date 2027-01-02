package native

import (
	"context"
	"errors"
	"net"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/roachadam/mimicry/internal/httpsrr"
)

// TestFailedDialEndsTheECHLookup checks that a dial that fails does not
// leave its HTTPS record lookup waiting until the request ends.
func TestFailedDialEndsTheECHLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errDial := errors.New("dial failed")

		e := newTestEngine(t, options{
			dial: func(context.Context, string, string) (net.Conn, error) {
				return nil, errDial
			},
		})

		// The nameserver answers nothing until the test ends.
		unblock := make(chan struct{})
		defer close(unblock)

		e.https = httpsrr.New(httpsrr.Config{
			Resolver: &net.Resolver{
				PreferGo: true,
				Dial: func(context.Context, string, string) (net.Conn, error) {
					<-unblock

					return nil, errDial
				},
			},
		})

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://site.example/", nil)
		if err != nil {
			t.Fatal(err)
		}

		r, err := e.route(req)
		if err != nil {
			t.Fatal(err)
		}

		if _, _, err := e.dialOnce(ctx, req, r); !errors.Is(err, errDial) {
			t.Fatalf("dialOnce: %v, want %v", err, errDial)
		}

		synctest.Wait()

		buf := make([]byte, 1<<20)
		if stacks := string(buf[:runtime.Stack(buf, true)]); strings.Contains(stacks, "startECHLookup") {
			t.Fatal("the ECH lookup still waits after its dial failed")
		}
	})
}
