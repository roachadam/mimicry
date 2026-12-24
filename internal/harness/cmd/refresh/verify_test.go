package main

import (
	"slices"
	"testing"
)

func TestFailedE2E(t *testing.T) {
	const e2e = "--- FAIL: TestHTTP3ACKEvery (42.99s)\n    --- FAIL: TestHTTP3ACKEvery/brave-159-macos (42.98s)\n--- FAIL: TestQUICInterop (0.00s)\nFAIL\nFAIL\tgithub.com/roachadam/mimicry/internal/harness/e2e\t308.982s\n" //nolint:dupword // go test prints it twice

	for _, tt := range []struct {
		name, out string
		want      []string
	}{
		{"e2e only", e2e + "ok  \tgithub.com/roachadam/mimicry/internal/harness/cmd/h3gen\t7.3s\nFAIL\n", []string{"TestHTTP3ACKEvery", "TestQUICInterop"}},
		{"a generator too", e2e + "--- FAIL: TestRegenerate (1.00s)\nFAIL\nFAIL\tgithub.com/roachadam/mimicry/internal/harness/cmd/h3gen\t7.3s\nFAIL\n", nil}, //nolint:dupword // go test prints it twice
		{"panic or timeout", "x\npanic: test timed out after 30m0s\n" + e2e, nil},
		{"build failure", "FAIL\tgithub.com/roachadam/mimicry/internal/harness/e2e [build failed]\nFAIL\n", nil},
		{"passed", "ok  \tgithub.com/roachadam/mimicry/internal/harness/e2e\t99s\n", nil},
	} {
		if got := failedE2E(tt.out); !slices.Equal(got, tt.want) {
			t.Errorf("%s: failedE2E = %v, want %v", tt.name, got, tt.want)
		}
	}
}
