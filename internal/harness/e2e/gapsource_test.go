package e2e

import "testing"

func TestCarriedGap(t *testing.T) {
	gaps := map[string]string{
		"chrome-155-macos/h3-broken silence": "155",
		"chrome-157-linux/h3-broken closed5": "linux",
		"edge-157-macos/h3-broken silence":   "edge",
		"edge-159-macos/h3-broken silence":   "edge 159",
		"safari-26-macos/h3-vn delay":        "safari",
	}

	for _, tc := range []struct{ name, feature, want string }{
		{"chrome-155-macos/h3-broken", "silence", "155"},
		{"chrome-159-macos/h3-broken", "silence", "155"},
		{"chrome-159-macos/h3-broken", "closed5", "linux"},
		{"chrome-159-macos/h3-broken", "new", ""},
		{"chrome-159-macos/h3-early", "silence", ""},
		// Its own entries are the whole list.
		{"edge-159-macos/h3-broken", "closed5", ""},
		{"edge-159-macos/h3-broken", "silence", "edge 159"},
		{"safari-27-macos/h3-vn", "delay", "safari"},
		{"safari-26-ios/h3-vn", "delay", ""},
		{"firefox-162-macos/h3-broken", "silence", ""},
		{"chrome-160-ios/h3-broken", "silence", ""},
	} {
		if got, ok := carriedGap(gaps, tc.name, tc.feature); got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s %s: %q (%t), want %q", tc.name, tc.feature, got, ok, tc.want)
		}
	}
}
