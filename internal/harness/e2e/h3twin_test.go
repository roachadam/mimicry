package e2e

import (
	"encoding/json"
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

		if c.Browser == "chrome" && c.Platform == p.Platform && reflect.DeepEqual(h3Rules(t, c), h3Rules(t, p)) {
			return name
		}
	}

	return ""
}

// h3Rules are p's http3 and quic sections without what differs between two
// samples of one browser, or is checked on the healthy pages alone: measured
// times, the first CRYPTO frame's length, the shuffled transport parameters'
// order and the Initial packet numbers.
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
	dropTimes(rules)

	return rules
}

// dropTimes removes the measured times (keys ending in Ms) under v.
func dropTimes(v any) {
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			if strings.HasSuffix(k, "Ms") {
				delete(v, k)
			} else {
				dropTimes(e)
			}
		}

	case []any:
		for _, e := range v {
			dropTimes(e)
		}
	}
}
