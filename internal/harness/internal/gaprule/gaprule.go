// Package gaprule matches known-difference pins against capture keys,
// including version-independent rules whose profile pattern names a browser
// family and platform (chrome-*-linux) instead of one version.
//
// A rule also bounds how many distinct keys of one profile it may match, so
// a real behaviour change (more gaps than the bound allows) still fails.
package gaprule

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Match reports whether s matches pattern, where '*' matches any run of
// characters (including none).
func Match(pattern, s string) bool {
	// Iterative wildcard match with backtracking to the last '*'.
	pi, si := 0, 0
	star, mark := -1, 0

	for si < len(s) {
		switch {
		case pi < len(pattern) && pattern[pi] == '*':
			star = pi
			pi++

			mark = si

		case pi < len(pattern) && pattern[pi] == s[si]:
			pi++

			si++

		case star >= 0:
			pi = star + 1
			mark++

			si = mark

		default:
			return false
		}
	}

	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}

	return pi == len(pattern)
}

// PinLine formats a ready-to-paste map entry for a pin in key with why.
func PinLine(key, why string) string {
	return fmt.Sprintf("pin: %q: %q,", key, why)
}

// Rule is a version-independent known-difference pin. Pattern and Also
// match the full gap key with '*' wildcards; Profile is the prefix of
// Pattern that names the capture's profile (a browser family, platform and
// version wildcard such as "chrome-*-linux"), used to tell whether the rule
// applies to a profile at all. Min and Max bound how many distinct matching
// keys one profile may show (Min 0: the rule need not appear; Max 0:
// unbounded).
type Rule struct {
	Profile string
	Pattern string
	Also    []string
	Why     string
	Min     int
	Max     int
}

// Matches reports whether key matches Pattern or any of Also.
func (r Rule) Matches(key string) bool {
	if Match(r.Pattern, key) {
		return true
	}

	for _, pattern := range r.Also {
		if Match(pattern, key) {
			return true
		}
	}

	return false
}

// Set is a run's usage tracker over exact pins and rules. A Set is safe for
// concurrent use.
type Set struct {
	mu sync.Mutex

	exact map[string]string
	rules []Rule

	seen    map[string]bool
	matched []map[string]bool
}

// New returns a Set over exact pins and rules. exact may be nil.
func New(exact map[string]string, rules []Rule) *Set {
	return &Set{
		exact:   exact,
		rules:   rules,
		seen:    map[string]bool{},
		matched: make([]map[string]bool, len(rules)),
	}
}

// LookupExact reports whether an exact pin matches key, marking it used,
// without consulting rules.
func (s *Set) LookupExact(key string) (why string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.exact == nil {
		return "", false
	}

	why, ok = s.exact[key]
	if ok {
		s.seen[key] = true
	}

	return why, ok
}

// Lookup reports whether key is pinned, marking it used. Exact pins win
// over rules; otherwise the first matching rule applies.
func (s *Set) Lookup(key string) (why string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.exact != nil {
		if why, ok := s.exact[key]; ok {
			s.seen[key] = true

			return why, true
		}
	}

	for i, r := range s.rules {
		if !r.Matches(key) {
			continue
		}

		if s.matched[i] == nil {
			s.matched[i] = map[string]bool{}
		}

		s.matched[i][key] = true

		return r.Why, true
	}

	return "", false
}

// LookupRules reports whether a rule pins key, marking it used, without
// consulting exact pins.
func (s *Set) LookupRules(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, r := range s.rules {
		if !r.Matches(key) {
			continue
		}

		if s.matched[i] == nil {
			s.matched[i] = map[string]bool{}
		}

		s.matched[i][key] = true

		return true
	}

	return false
}

// UnusedExact returns the exact pins include selects that were never used.
func (s *Set) UnusedExact(include func(key string) bool) []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	var out []string
	for key := range s.exact {
		if include(key) && !s.seen[key] {
			out = append(out, key)
		}
	}

	slices.Sort(out)

	return out
}

// Violations returns the bounds each rule applicable to sources broke: a
// rule matched fewer than Min or more than Max distinct keys. sources are
// the profile names whose captures this run checks (the profile itself and
// the profiles it inherits from).
func (s *Set) Violations(sources []string) []error {
	return s.violations("", sources)
}

// ViolationsFor is Violations for a run whose keys are prefixed by name
// (the e2e tests' "<source>/<scenario>"): only rules whose leading token
// (the pattern up to its first space) matches name are applicable.
func (s *Set) ViolationsFor(name string, sources []string) []error {
	return s.violations(name, sources)
}

func (s *Set) violations(name string, sources []string) []error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var errs []error

	for i, r := range s.rules {
		if !slices.ContainsFunc(sources, func(source string) bool {
			return Match(r.Profile, source)
		}) {
			continue
		}

		if name != "" {
			prefix, _, _ := strings.Cut(r.Pattern, " ")
			if !Match(prefix, name) {
				continue
			}
		}

		n := len(s.matched[i])
		if n < r.Min {
			errs = append(errs, fmt.Errorf("gap rule %q matched %d keys, fewer than its %d (%s)", r.Pattern, n, r.Min, r.Why))
		}

		if r.Max > 0 && n > r.Max {
			keys := make([]string, 0, n)
			for k := range s.matched[i] {
				keys = append(keys, k)
			}

			slices.Sort(keys)

			errs = append(errs, fmt.Errorf("gap rule %q matched %d keys, more than its %d: %s (%s)", r.Pattern, n, r.Max, strings.Join(keys, "; "), r.Why))
		}
	}

	return errs
}
