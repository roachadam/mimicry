package headerorder

import (
	"net/http"
	"net/url"
	"slices"
	"testing"
)

// BuildRequest and FinishRequest refuse what is not valid on the wire,
// with the protocol's prefix, and send content-length: 0 for an empty body
// only where the plan asks for it and the request allows it.
func TestBuildRequest(t *testing.T) {
	zero := &Plan{
		Headers:           prof,
		ZeroContentLength: true,
	}

	tests := []struct {
		name    string
		method  string
		url     *url.URL
		header  http.Header
		plan    *Plan
		o       RequestOptions
		wantErr string
		// wantZero is whether content-length: 0 is sent.
		wantZero bool
	}{
		{
			name: "bad name",
			header: http.Header{
				"Bad Name": {"v"},
			},
			o: RequestOptions{
				Prefix: "h2",
			},
			wantErr: `h2: invalid header field name "bad name"`,
		},
		{
			name: "bad value",
			header: http.Header{
				"X-A": {"a\nb"},
			},
			o: RequestOptions{
				Prefix: "h3",
			},
			wantErr: `h3: invalid value for header field "x-a"`,
		},
		{
			name: "path without slash",
			url: &url.URL{
				Scheme: "https",
				Host:   "a.test",
				Opaque: "x",
			},
			o: RequestOptions{
				Prefix: "h2",
			},
			wantErr: `h2: invalid path "x"`,
		},
		{
			name:   "invalid method",
			method: "BAD METHOD",
			o: RequestOptions{
				Prefix: "h3",
			},
			wantErr: `h3: invalid method "BAD METHOD"`,
		},
		{
			name: "zero content-length",
			plan: zero,
			o: RequestOptions{
				Prefix: "h2",
			},
			wantZero: true,
		},
		{
			name: "zero content-length refused",
			plan: zero,
			o: RequestOptions{
				Prefix:  "h2",
				Method:  http.MethodConnect,
				NoEmpty: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := tt.url
			if u == nil {
				u = &url.URL{
					Scheme: "https",
					Host:   "a.test",
					Path:   "/",
				}
			}

			req := &http.Request{
				Method: tt.method,
				URL:    u,
				Header: tt.header,
			}
			if tt.plan != nil {
				req = req.WithContext(WithPlan(t.Context(), tt.plan))
			}

			tt.o.Headers = prof

			r, fields, err := BuildRequest(nil, req, tt.o)
			if err == nil {
				fields, err = FinishRequest(req.Context(), fields, tt.o.Prefix)
			}

			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error %v, want %s", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			zero := slices.Contains(fields, Field{
				Name:  "content-length",
				Value: "0",
			})
			if zero != tt.wantZero || r.Empty != tt.wantZero {
				t.Errorf("content-length: 0 sent %v (Empty %v), want %v: %v", zero, r.Empty, tt.wantZero, names(fields))
			}
		})
	}
}
