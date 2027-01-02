package main

import (
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/profile"
)

// seeded is a deterministic random source for drawing boundaries.
func seeded(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed)) //nolint:gosec // deterministic test randomness
}

// multipartOf derives the two boundary forms the captures show from
// boundaries drawn the same way, and refuses what the captures cannot
// tell: too few boundaries, random parts of mixed lengths, a leading zero,
// weights other than one or two, frequencies no weighting fits, lengths
// that fit one count of hex numbers no better than another, and numbers
// that are not 64 bits.
func TestMultipartOf(t *testing.T) {
	const webkit = "----WebKitFormBoundary"

	const gecko = "----geckoformboundary"

	const alnum = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	// chars draws n boundaries of 16 characters of alphabet, each listed
	// character as likely as any other.
	chars := func(n int, alphabet string) []string {
		r := seeded(1)
		out := make([]string, n)

		for i := range out {
			var b strings.Builder

			b.WriteString(webkit)

			for range 16 {
				b.WriteByte(alphabet[r.IntN(len(alphabet))])
			}

			out[i] = b.String()
		}

		return out
	}
	// hex draws n boundaries of two unpadded 64-bit hex numbers.
	hex := func(n int) []string {
		r := seeded(2)
		out := make([]string, n)

		for i := range out {
			out[i] = gecko + strconv.FormatUint(r.Uint64(), 16) + strconv.FormatUint(r.Uint64(), 16)
		}

		return out
	}

	for _, tc := range []struct {
		name       string
		boundaries []string
		want       *profile.Multipart
		err        string
	}{
		{
			name:       "WebKit: A and B twice as likely",
			boundaries: chars(1000, alnum+"AB"),
			want: &profile.Multipart{
				BoundaryPrefix:   webkit,
				BoundaryChars:    16,
				BoundaryAlphabet: alnum + "AB",
			},
		},
		{
			name:       "Firefox: two hex numbers",
			boundaries: hex(4000),
			want: &profile.Multipart{
				BoundaryPrefix:     gecko,
				BoundaryHexNumbers: 2,
			},
		},
		{
			name:       "too few boundaries",
			boundaries: chars(minBoundaries-1, alnum+"AB"),
			err:        "99 boundaries, fewer than the 100",
		},
		{
			name: "mixed lengths",
			boundaries: func() []string {
				b := chars(1000, alnum+"AB")

				b[7] = b[7][:len(b[7])-1]

				return b
			}(),
			err: "random parts of 16 and 15 characters",
		},
		{
			name: "a leading zero",
			boundaries: func() []string {
				b := hex(1000)

				b[3] = gecko + "0" + b[3][len(gecko)+1:]

				return b
			}(),
			err: "has a leading zero",
		},
		{
			name: "a boundary that is the prefix alone",
			boundaries: func() []string {
				b := hex(1000)

				b[5] = gecko

				return b
			}(),
			err: "a boundary is the prefix alone",
		},
		{
			name:       "a character three times as likely",
			boundaries: chars(1000, alnum+"AA"),
			err:        "'A' seen",
		},
		{
			// A at 1.4 times the others rounds to weight 1, which its
			// count does not fit.
			name:       "frequencies no weighting fits",
			boundaries: chars(4000, strings.Repeat(alnum, 5)+"AA"),
			err:        "the frequencies fit no weighting",
		},
		{
			// All 32 digits long: 100 boundaries barely favour one
			// 128-bit number over two 64-bit ones.
			name: "lengths that tell no count",
			boundaries: func() []string {
				r := seeded(3)
				b := make([]string, minBoundaries)

				for i := range b {
					digits := []byte{
						"123456789abcdef"[r.IntN(15)],
					}
					for range 31 {
						digits = append(digits, "0123456789abcdef"[r.IntN(16)])
					}

					b[i] = gecko + string(digits)
				}

				return b
			}(),
			err: "tell no count of numbers from another",
		},
		{
			name: "one 128-bit number",
			boundaries: func() []string {
				r := seeded(4)
				b := make([]string, 1000)

				for i := range b {
					lo := strconv.FormatUint(r.Uint64(), 16)

					b[i] = gecko + strconv.FormatUint(r.Uint64(), 16) + strings.Repeat("0", 16-len(lo)) + lo
				}

				return b
			}(),
			err: "fit 1 numbers of 32 digits, not 64 bits each",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := multipartOf(tc.boundaries)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("multipartOf = %+v, %v; want an error containing %q", got, err, tc.err)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("multipartOf = %+v; want %+v", got, tc.want)
			}
		})
	}
}
