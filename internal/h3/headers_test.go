package h3

import (
	"net/http"
	"testing"

	"github.com/roachadam/mimicry/internal/headerorder"
	"github.com/roachadam/mimicry/profiles"
)

// Firefox omits alt-used's port on 443 and writes it otherwise. No capture
// runs on 443; realcheck caught it
// (internal/harness/reports/realcheck-2026-10-25.md).
func TestAltUsedPort(t *testing.T) {
	tests := []struct {
		port string
		want string
	}{
		{
			port: "443",
			want: "www.example.com",
		},
		{
			port: "8443",
			want: "www.example.com:8443",
		},
	}
	for _, tt := range tests {
		fields := placeAltUsed(profiles.FirefoxMacOS().Spec(), altUsedValue("www.example.com", tt.port), []headerorder.Field{
			{
				Name:  "user-agent",
				Value: "x",
			},
		}, nil)
		got := ""

		for _, f := range fields {
			if f.Name == "alt-used" {
				got = f.Value
			}
		}

		if got != tt.want {
			t.Errorf("port %s: alt-used %q, want %q", tt.port, got, tt.want)
		}
	}
}

// HTTP/3 sends no CONNECT request: CONNECT-UDP has its own head.
func TestHeadRefusesConnect(t *testing.T) {
	req, err := http.NewRequestWithContext(t.Context(), http.MethodConnect, "https://www.example.com/", nil)
	if err != nil {
		t.Fatal(err)
	}

	const want = `h3: invalid method "CONNECT"`
	if _, err := Head(profiles.ChromeMacOS().Spec(), "www.example.com", "443", req); err == nil || err.Error() != want {
		t.Errorf("error %v, want %s", err, want)
	}
}
