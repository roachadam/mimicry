package h3

import (
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

// A :status outside 100–599 is a malformed response (RFC 9110, 15).
func TestStatusAbove599IsMalformed(t *testing.T) {
	// HEADERS: QPACK prefix 0 0, a literal with the name of static index 24
	// (:status), value "600".
	c := rawH3(t, []byte{0x01, 0x08, 0x00, 0x00, 0x5f, 0x09, 0x03, '6', '0', '0'})

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.RoundTrip(req)
	if err == nil {
		_ = resp.Body.Close()

		t.Fatalf("status %d accepted", resp.StatusCode)
	}
}

// A DATA frame after the trailers fails the request and closes the
// connection with H3_FRAME_UNEXPECTED (RFC 9114, 4.1).
func TestDataAfterTrailersIsUnexpected(t *testing.T) {
	c := rawH3(t, []byte{
		0x01, 0x03, 0x00, 0x00, 0xd9, // HEADERS :status 200
		0x00, 0x02, 'o', 'k', // DATA "ok"
		0x01, 0x02, 0x00, 0x00, // HEADERS: empty trailers
		0x00, 0x01, 'x', // DATA after the trailers
	})

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	got, err := io.ReadAll(resp.Body)

	ce, ok := errors.AsType[*connError](err)
	if !ok || ce.code != codeFrameUnexpected {
		t.Fatalf("body %q, err %v, want H3_FRAME_UNEXPECTED", got, err)
	}

	select {
	case <-c.qc.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("connection still open")
	}
}
