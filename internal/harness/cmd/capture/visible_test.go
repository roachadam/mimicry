package main

import (
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// A page counts as visible once it says so, even if it started hidden; one
// that stays hidden is errHidden, and one that never reports is neither.
func TestAwaitVisible(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reports []string
		ok      bool
		hidden  bool
	}{
		{"visible", []string{"visible"}, true, false},
		{"hidden, then visible", []string{"hidden", "visible"}, true, false},
		{"hidden", []string{"hidden"}, false, true},
		{"silent", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			closed := false
			err := awaitVisible(t.Context(), 300*time.Millisecond, func(port int) (func() error, error) {
				for _, state := range tc.reports {
					req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(port)+"/"+state, nil)
					if err != nil {
						return nil, err
					}

					resp, err := http.DefaultClient.Do(req)
					if err != nil {
						return nil, err
					}

					_ = resp.Body.Close()
				}

				return func() error {
					closed = true
					return nil
				}, nil
			})

			if (err == nil) != tc.ok || errors.Is(err, errHidden) != tc.hidden {
				t.Errorf("error %v; want ok %v, hidden %v", err, tc.ok, tc.hidden)
			}

			if !closed {
				t.Error("the page was left open")
			}
		})
	}
}
