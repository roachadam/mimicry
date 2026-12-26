package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
)

// exitHidden is the exit status of a run stopped by errHidden, which
// cmd/refresh reports as such.
const exitHidden = 3

// errHidden is the browser's page being hidden: another window covers it, or
// the screen is locked. macOS suspends a hidden page's timers (Safari 27.3.1
// behind Setup Assistant never ended h3-discovery's idle spell).
var errHidden = errors.New("the browser's window is hidden: something covers it, or the screen is locked")

// visibleWait is how long a page may take to report itself visible: a new
// tab can start hidden, and several browsers may be launching at once.
const visibleWait = 45 * time.Second

// visiblePage reports its visibility at once and on every change.
const visiblePage = `<!doctype html><title>mimicry visibility check</title><script>
const report = () => fetch('/' + document.visibilityState, {method: 'POST'});
document.addEventListener('visibilitychange', report);
report();
</script>
`

// checkVisible opens a page in b and returns errHidden unless it reports
// itself visible.
func checkVisible(ctx context.Context, b *browser.Browser, opts options) error {
	return awaitVisible(ctx, visibleWait, func(port int) (func() error, error) {
		s, err := b.Open(ctx, browser.Target{
			Host:  "127.0.0.1",
			Addr:  "127.0.0.1",
			Port:  port,
			Plain: true,
		}, opts.headless)
		if err != nil {
			return nil, err
		}

		return s.Close, nil
	})
}

// awaitVisible serves visiblePage on a loopback port, has open show it, and
// waits for its report.
func awaitVisible(ctx context.Context, wait time.Duration, open func(port int) (closePage func() error, err error)) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}

	visible, hidden := make(chan struct{}, 1), make(chan struct{}, 1)
	notify := func(c chan struct{}) http.HandlerFunc {
		return func(http.ResponseWriter, *http.Request) {
			select {
			case c <- struct{}{}:
			default:
			}
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		_, _ = w.Write([]byte(visiblePage))
	})
	mux.HandleFunc("POST /visible", notify(visible))
	mux.HandleFunc("POST /hidden", notify(hidden))

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: wait,
	}
	defer func() { _ = srv.Close() }()

	go func() { _ = srv.Serve(ln) }()

	port, err := tcpPort(ln)
	if err != nil {
		return err
	}

	closePage, err := open(port)
	if err != nil {
		return err
	}

	defer func() {
		if err := closePage(); err != nil {
			log.Printf("visibility check: cleaning up: %v", err)
		}
	}()

	select {
	case <-visible:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
	}

	select {
	case <-hidden:
		return errHidden
	default:
		return fmt.Errorf("visibility check: no report from the page within %s", wait)
	}
}
