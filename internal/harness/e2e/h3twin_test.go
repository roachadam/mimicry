package e2e

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
	"github.com/roachadam/mimicry/profile"
)

// repeatsEnv, when 1, has TestHTTP3EdgeMatchesBrowser run the profiles
// chromeTwin leaves out: CI's nightly run and release gate set it.
const repeatsEnv = "MIMICRY_H3_REPEATS"

// chromeTwin names the Chrome profile in this run whose HTTP/3 rules Edge's
// or Brave's p repeats, "" for none: the edge pages (mostly waits, two thirds
// of the Chromium browsers' time) then check the same code with the same
// values. Its healthy pages (TestHTTP3MatchesBrowser) still run, and h3gen
// still holds its rules to its own captures. A profile MIMICRY_PROFILES names
// always runs.
func chromeTwin(t *testing.T, p *profile.Spec) string {
	t.Helper()

	if p.Browser != "edge" && p.Browser != "brave" || os.Getenv(repeatsEnv) == "1" || os.Getenv(testprofiles.Env) != "" {
		return ""
	}

	for _, name := range testProfiles(t) {
		c, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}

		if c.Browser == "chrome" && c.Platform == p.Platform && sameRules("", h3Rules(t, c), h3Rules(t, p)) {
			return name
		}
	}

	return ""
}

// h3Rules are p's http3 and quic sections without what TestHTTP3MatchesBrowser
// checks for every profile: the first CRYPTO frame's length, the shuffled
// transport parameters' order and the Initial packet numbers.
func h3Rules(t *testing.T, p *profile.Spec) map[string]any {
	t.Helper()

	data, err := json.Marshal(map[string]any{
		"http3": p.HTTP3,
		"quic":  p.QUIC,
	})
	if err != nil {
		t.Fatal(err)
	}

	var rules map[string]any
	if err := json.Unmarshal(data, &rules); err != nil {
		t.Fatal(err)
	}

	quic, ok := rules["quic"].(map[string]any)
	if !ok {
		t.Fatalf("%s: no quic section", p.Name)
	}

	params := map[string]any{}

	list, _ := quic["transportParameters"].([]any)
	for _, tp := range list {
		if m, ok := tp.(map[string]any); ok {
			// version_information's own order is shuffled too.
			delete(m, "versions")

			id, _ := m["id"].(string)

			params[id] = m
		}
	}

	quic["transportParameters"] = params

	delete(quic, "packetNumbers")
	delete(quic, "crypto")

	return rules
}

// sameRules reports whether a and b, under the key k, are the same rules:
// equal, but for measured times (keys ending in Ms, and what is in them),
// which two captures of one browser give a little apart (sameTime).
func sameRules(k string, a, b any) bool {
	if strings.HasSuffix(k, "Ms") {
		return sameTime(a, b)
	}

	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)

	if !aok || !bok {
		return reflect.DeepEqual(a, b)
	}

	if len(am) != len(bm) {
		return false
	}

	for k, v := range am {
		if w, ok := bm[k]; !ok || !sameRules(k, v, w) {
			return false
		}
	}

	return true
}

// sameTime reports whether two measured times are one browser's: numbers
// within triggerSlack or a tenth of each other, ranges whose ends are, and
// lists of samples whose medians are.
func sameTime(a, b any) bool {
	switch a := a.(type) {
	case float64:
		b, ok := b.(float64)

		return ok && math.Abs(a-b) <= max(triggerSlack, max(a, b)/10)

	case map[string]any:
		b, ok := b.(map[string]any)

		return ok && len(a) == len(b) && sameTime(a["min"], b["min"]) && sameTime(a["max"], b["max"])

	case []any:
		b, ok := b.([]any)
		if !ok || len(a) == 0 || len(b) == 0 {
			return ok && len(a) == len(b)
		}

		return sameTime(a[len(a)/2], b[len(b)/2])

	default:
		return reflect.DeepEqual(a, b)
	}
}
