package h3

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/profile"
)

// countingReader counts the bytes read from it.
type countingReader struct {
	r    *strings.Reader
	read int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)

	c.read += n

	return n, err
}

// A body longer or shorter than its ContentLength fails, as on HTTP/2,
// whether the profile sends it in one DATA frame or several, and nothing
// past the length is sent.
func TestBodyMustMatchContentLength(t *testing.T) {
	c := rawH3(t, okResponse)

	for _, frame := range []int{0, 4} {
		for _, tc := range []struct {
			body string
			want error
		}{
			{"abcdef", nil},
			{"abcdefghij", errBodyTooLong},
			{"abc", errBodyTooShort},
		} {
			h := *c.h3

			h.MaxDataFrame = frame
			h.FirstDataFrame = 0

			s, err := c.qc.NewStream(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			body := &countingReader{r: strings.NewReader(tc.body)}
			r := &requestStream{c: &Conn{h3: &h}, s: s}

			err = r.writeBody(body, 6)
			_ = s.Close()

			if !errors.Is(err, tc.want) {
				t.Errorf("MaxDataFrame %d, body %q: err %v, want %v", frame, tc.body, err, tc.want)
			}

			if body.read > 7 {
				t.Errorf("MaxDataFrame %d, body %q: read %d bytes of a 6-byte body", frame, tc.body, body.read)
			}
		}
	}

	// RoundTrip fails with the body's error, though the server (as any
	// answering after the reset) still sends 200.
	for _, frame := range []int{0, 4} {
		rc := rawH3With(t, okResponse, func(h *profile.HTTP3) {
			h.MaxDataFrame = frame
			h.FirstDataFrame = 0
		})

		for _, tc := range []struct {
			body string
			want error
		}{
			{"abcdef", nil},
			{"abcdefghij", errBodyTooLong},
			{"abc", errBodyTooShort},
		} {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://localhost/", strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}

			req.ContentLength = 6

			resp, err := rc.RoundTrip(req)
			if err == nil {
				_, err = io.ReadAll(resp.Body)
				_ = resp.Body.Close()
			}

			if !errors.Is(err, tc.want) {
				t.Errorf("RoundTrip, MaxDataFrame %d, body %q: err %v, want %v", frame, tc.body, err, tc.want)
			}
		}
	}
}
