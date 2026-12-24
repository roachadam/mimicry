package capture

import (
	"strings"
	"testing"

	"github.com/roachadam/mimicry/profiles"
)

// Safari's own captures from an earlier patch version read as the
// profile's; another client's user agent, or another major version, stays.
func TestSelfRewriter(t *testing.T) {
	p, err := profiles.ByName("safari-27-macos")
	if err != nil {
		t.Fatal(err)
	}

	ua := headerValue(p.Spec(), "user-agent")
	i := strings.Index(ua, "Version/")
	version, _, _ := strings.Cut(ua[i:], " ")

	with := func(v string) string {
		return strings.Replace(ua, version, v, 1)
	}

	rw := newSelfRewriter(p.Spec())

	for in, want := range map[string]string{
		with("Version/27.0.1"):                ua,
		"User-Agent: " + with("Version/27.0"): "User-Agent: " + ua,
		ua:                                    ua,
		with("Version/26.2"):                  with("Version/26.2"),
		"x-note: Version/27.0.1":              "x-note: Version/27.0.1",
		"Other/1.0 Version/27.0.1 Safari/1.0": "Other/1.0 Version/27.0.1 Safari/1.0",
	} {
		if got := rw.Value(in); got != want {
			t.Errorf("Value(%q) = %q, want %q", in, got, want)
		}
	}
}
