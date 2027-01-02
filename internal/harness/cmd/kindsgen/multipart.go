package main

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// multipartType is the Content-Type every multipart capture's request
// sent, before its boundary.
const multipartType = "multipart/form-data; boundary="

// deriveMultipart derives p.Multipart from the multipart captures
// (server.MultipartCaptures): the boundary of every POST of the page's
// steps. Without one it stays nil. The bodies are the e2e replay's to
// compare (TestMultipartMatchesBrowser); this reads their boundaries only.
func deriveMultipart(p *profile.Spec, dir string) error {
	p.Multipart = nil

	files, err := server.MultipartCaptures(dir, p)
	if err != nil || len(files) == 0 {
		return err
	}

	labels := map[string]bool{}
	for _, st := range server.MultipartSteps() {
		labels["/mp/"+st.Label] = true
	}

	var boundaries []string

	for _, f := range files {
		pages, err := loadFile(f)
		if err != nil {
			return err
		}

		for si, page := range pages {
			seen := 0

			for _, tr := range page.H2 {
				for _, r := range tr.Requests {
					if !labels[r.Path] {
						continue
					}

					seen++

					ct := ""
					for _, ins := range r.Instructions {
						if ins.Name == "content-type" {
							ct = ins.Value
						}
					}

					b, ok := strings.CutPrefix(ct, multipartType)
					if !ok || b == "" {
						return fmt.Errorf("%s: sample %d, %s: Content-Type %q is not %q and a boundary", filepath.Base(f.Path), si+1, r.Path, ct, multipartType)
					}

					boundaries = append(boundaries, b)
				}
			}

			if seen != len(labels) {
				return fmt.Errorf("%s: sample %d: %d of the page's %d POSTs", filepath.Base(f.Path), si+1, seen, len(labels))
			}
		}
	}

	m, err := multipartOf(boundaries)
	if err != nil {
		return err
	}

	p.Multipart = m

	return nil
}

// minBoundaries is the fewest boundaries multipartOf describes: enough
// that every character of a 62-character alphabet is seen (about 25 times
// each at 16 a boundary) and that the prefix they share ends where the
// random part starts. A capture has 900 or more.
const minBoundaries = 100

// multipartOf describes how boundaries were drawn: a prefix they all
// start with, then either a fixed number of characters (their alphabet and
// each character's weight from the frequencies seen) or lowercase
// hexadecimal numbers without leading zeros (how many, from the lengths
// seen). It refuses fewer than minBoundaries, and boundaries that fit
// neither.
func multipartOf(boundaries []string) (*profile.Multipart, error) {
	if len(boundaries) < minBoundaries {
		return nil, fmt.Errorf("multipart: %d boundaries, fewer than the %d that show how they are drawn", len(boundaries), minBoundaries)
	}

	prefix := boundaries[0]
	for _, b := range boundaries[1:] {
		for !strings.HasPrefix(b, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}

	random := make([]string, len(boundaries))
	for i, b := range boundaries {
		random[i] = b[len(prefix):]
	}

	if !slices.ContainsFunc(random, func(r string) bool {
		return strings.Trim(r, "0123456789abcdef") != ""
	}) {
		n, err := hexNumbers(random)
		if err != nil {
			return nil, fmt.Errorf("multipart: %d boundaries after %q, lowercase hexadecimal: %w", len(random), prefix, err)
		}

		return &profile.Multipart{
			BoundaryPrefix:     prefix,
			BoundaryHexNumbers: n,
		}, nil
	}

	alphabet, err := boundaryAlphabet(random)
	if err != nil {
		return nil, fmt.Errorf("multipart: %d boundaries after %q: %w", len(random), prefix, err)
	}

	return &profile.Multipart{
		BoundaryPrefix:   prefix,
		BoundaryChars:    len(random[0]),
		BoundaryAlphabet: alphabet,
	}, nil
}

// boundaryAlphabet is the alphabet random parts of one length were drawn
// from: every character seen, once, then again each one seen about twice
// as often as the median character. Every character's count must fit its
// weight within six standard deviations, and no weight but one or two is
// modelled.
func boundaryAlphabet(random []string) (string, error) {
	counts := map[byte]int{}
	total := 0

	for _, r := range random {
		if len(r) != len(random[0]) {
			return "", fmt.Errorf("random parts of %d and %d characters, and no hexadecimal numbers", len(random[0]), len(r))
		}

		for i := range len(r) {
			counts[r[i]]++
		}

		total += len(r)
	}

	chars := slices.Sorted(func(yield func(byte) bool) {
		for ch := range counts {
			if !yield(ch) {
				return
			}
		}
	})

	sorted := make([]int, 0, len(chars))
	for _, ch := range chars {
		sorted = append(sorted, counts[ch])
	}

	slices.Sort(sorted)

	median := float64(sorted[len(sorted)/2])
	weights := map[byte]int{}
	sum := 0

	for _, ch := range chars {
		w := int(math.Round(float64(counts[ch]) / median))
		if w != 1 && w != 2 {
			return "", fmt.Errorf("%q seen %d times, %.1f times the median character's: no weight but 1 or 2 is modelled", ch, counts[ch], float64(counts[ch])/median)
		}

		weights[ch] = w

		sum += w
	}

	unit := float64(total) / float64(sum)

	var twice []byte

	for _, ch := range chars {
		want := unit * float64(weights[ch])
		if z := (float64(counts[ch]) - want) / math.Sqrt(want); math.Abs(z) > 6 {
			return "", fmt.Errorf("%q seen %d times, %.0f expected at weight %d: the frequencies fit no weighting", ch, counts[ch], want, weights[ch])
		}

		if weights[ch] == 2 {
			twice = append(twice, ch)
		}
	}

	return string(chars) + string(twice), nil
}

// hexNumbers is how many numbers, each unpadded lowercase hexadecimal of
// 64 bits, the random parts are: the count whose length distribution fits
// the lengths seen best, by a likelihood ratio of at least a thousand over
// any other split of the longest part's digits into equal numbers.
func hexNumbers(random []string) (int, error) {
	lengths := map[int]int{}
	longest := 0

	for _, r := range random {
		switch {
		case r == "":
			return 0, errors.New("a boundary is the prefix alone")
		case r[0] == '0' && len(r) > 1:
			return 0, fmt.Errorf("%q has a leading zero", r)
		}

		lengths[len(r)]++

		longest = max(longest, len(r))
	}

	best, bestLL, second := 0, math.Inf(-1), math.Inf(-1)

	for k := 1; k <= longest; k++ {
		if longest%k != 0 {
			continue
		}

		ll := hexLogLikelihood(lengths, k, longest/k)

		switch {
		case ll > bestLL:
			best, bestLL, second = k, ll, bestLL
		case ll > second:
			second = ll
		}
	}

	if bestLL-second < math.Log(1000) {
		return 0, fmt.Errorf("lengths %v tell no count of numbers from another (log-likelihood %.1f against %.1f)", lengths, bestLL, second)
	}

	if longest/best != 16 {
		return 0, fmt.Errorf("lengths %v fit %d numbers of %d digits, not 64 bits each", lengths, best, longest/best)
	}

	return best, nil
}

// hexLogLikelihood is the log-likelihood of lengths if each random part
// were k uniformly random numbers of digits hexadecimal digits, each
// written without leading zeros.
func hexLogLikelihood(lengths map[int]int, k, digits int) float64 {
	// one[d] is the chance that one number takes d digits.
	one := make([]float64, digits+1)
	for d := 1; d <= digits; d++ {
		if d == 1 {
			one[d] = math.Pow(16, float64(1-digits))
		} else {
			one[d] = 15 * math.Pow(16, float64(d-1-digits))
		}
	}

	dist := []float64{1}

	for range k {
		next := make([]float64, len(dist)+digits)
		for i, p := range dist {
			for d := 1; d <= digits; d++ {
				next[i+d] += p * one[d]
			}
		}

		dist = next
	}

	ll := 0.0

	for n, count := range lengths {
		if n >= len(dist) || dist[n] == 0 {
			return math.Inf(-1)
		}

		ll += float64(count) * math.Log(dist[n])
	}

	return ll
}
