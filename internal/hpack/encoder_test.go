package hpack

import (
	"encoding/hex"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	xhpack "golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/profile"
)

var policies = map[string]*profile.HPACK{
	"chrome-like": {
		WithoutIndexing: []string{
			":method",
			":path",
		},
		NameMatch:   profile.NameMatchStaticFirst,
		Huffman:     profile.HuffmanShorter,
		SizeUpdates: profile.SizeUpdatesOnChange,
	},
	"firefox-like": {
		WithoutIndexing: []string{
			":path",
		},
		NeverIndexed: []string{
			"cookie",
		},
		LiteralOnExactMatch: true,
		NameMatch:           profile.NameMatchHighestIndex,
		Huffman:             profile.HuffmanAlways,
	},
	"safari-like": {
		WithoutIndexing: []string{
			":path",
			"content-length",
		},
		NeverIndexed: []string{
			"cookie",
		},
		NameMatch: profile.NameMatchStaticFirst,
		Huffman:   profile.HuffmanShorter,
	},
}

// A decoder must recover every block exactly while the table fills, evicts
// and resizes, and see never-indexed fields as sensitive.
func TestDecoderAgreesUnderEvictionAndResize(t *testing.T) {
	names := []string{":path", ":authority", "cookie", "accept", "user-agent", "content-length", "x-custom", "referer"}
	for name, policy := range policies {
		t.Run(name, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // seeded on purpose: deterministic test data
			enc := NewEncoder(policy)
			dec := xhpack.NewDecoder(maxTableSize, nil)

			for block := range 300 {
				// Resize now and then, including a dip and back between two blocks
				// (two size updates). The dip is to 0: x/net's decoder takes a
				// second update only after the first emptied the table.
				switch block % 50 {
				case 10:
					enc.SetPeerTableSize(256)
				case 20:
					enc.SetPeerTableSize(0)
					enc.SetPeerTableSize(8192)

				case 30:
					enc.SetPeerTableSize(defaultTableSize)
				}

				fields := make([]Field, 1+rng.IntN(8))
				for i := range fields {
					fields[i] = Field{
						Name:  names[rng.IntN(len(names))],
						Value: strconv.Itoa(rng.IntN(20)) + "{^}" + string("abcdefghijklmnopqrstuvwxyz"[rng.IntN(26)]),
					}
				}

				got, err := dec.DecodeFull(enc.AppendBlock(nil, fields))
				if err != nil {
					t.Fatalf("block %d: %v", block, err)
				}

				if len(got) != len(fields) {
					t.Fatalf("block %d: decoded %d fields, sent %d", block, len(got), len(fields))
				}

				for i, f := range fields {
					if got[i].Name != f.Name || got[i].Value != f.Value {
						t.Fatalf("block %d field %d: decoded %s: %s, sent %s: %s", block, i, got[i].Name, got[i].Value, f.Name, f.Value)
					}

					wantSensitive := slices.Contains(policy.NeverIndexed, f.Name)
					if got[i].Sensitive != wantSensitive {
						t.Fatalf("block %d: %s sensitive %v, want %v", block, f.Name, got[i].Sensitive, wantSensitive)
					}
				}
			}
		})
	}
}

func TestSizeUpdates(t *testing.T) {
	chrome := &profile.HPACK{
		NameMatch:   profile.NameMatchStaticFirst,
		Huffman:     profile.HuffmanShorter,
		SizeUpdates: profile.SizeUpdatesOnChange,
	}
	firefoxAndSafari := &profile.HPACK{
		NameMatch:   profile.NameMatchStaticFirst,
		Huffman:     profile.HuffmanShorter,
		SizeUpdates: profile.SizeUpdatesAlways,
	}
	safari := &profile.HPACK{
		NameMatch:    profile.NameMatchStaticFirst,
		Huffman:      profile.HuffmanShorter,
		SizeUpdates:  profile.SizeUpdatesAlways,
		MaxTableSize: 4096,
	}
	tests := []struct {
		name   string
		policy *profile.HPACK
		sizes  []uint32
		want   string // hex prefix of the next block
	}{
		{
			name:   "unchanged default size emits nothing",
			policy: chrome,
			sizes:  []uint32{4096},
			want:   "82",
		},
		{
			// Captured: Firefox and Safari answer an explicit 4096.
			name:   "always: an unchanged size is signalled",
			policy: firefoxAndSafari,
			sizes:  []uint32{4096},
			want:   "3fe11f" + "82",
		},
		{
			// Captured: offered 64 KiB or 1 MiB, Safari announces 4096.
			name:   "a capped table announces its cap",
			policy: safari,
			sizes:  []uint32{1 << 20},
			want:   "3fe11f" + "82",
		},
		{
			name:   "larger size",
			policy: chrome,
			sizes:  []uint32{65536},
			want:   "3fe1ff03" + "82",
		},
		{
			name:   "beyond the table bound still announces the peer's value",
			policy: chrome,
			sizes:  []uint32{1048576},
			want:   "3fe1ff3f" + "82",
		},
		{
			name:   "down then up emits the minimum first",
			policy: chrome,
			sizes:  []uint32{2048, 8192},
			want:   "3fe10f" + "3fe13f" + "82",
		},
		{
			name:   "two increases emit only the final size",
			policy: chrome,
			sizes:  []uint32{8192, 16384},
			want:   "3fe17f" + "82",
		},
		{
			name:   "up then down emits only the final, smaller size",
			policy: chrome,
			sizes:  []uint32{16384, 8192},
			want:   "3fe13f" + "82",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enc := NewEncoder(tt.policy)
			for _, s := range tt.sizes {
				enc.SetPeerTableSize(s)
			}

			block := enc.AppendBlock(nil, []Field{
				{
					Name:  ":method",
					Value: "GET",
				},
			})
			if got := hex.EncodeToString(block); got != tt.want {
				t.Errorf("block %s, want %s", got, tt.want)
			}

			// Size updates are emitted once.
			if got := hex.EncodeToString(enc.AppendBlock(nil, []Field{{Name: ":method", Value: "GET"}})); got != "82" {
				t.Errorf("second block %s, want 82", got)
			}
		})
	}
}

// A field enters the table only up to the policy's share of the table in
// effect, its entry's size (name, value and 32) counted to the byte, and
// otherwise goes as a literal without indexing each time; with no limit an
// entry larger than the table still enters it, emptying it, so it is a
// literal again next time. The decoder agrees throughout.
func TestIndexLimit(t *testing.T) {
	// A block's first byte, masked with 0xc0, by representation.
	const (
		indexed     = 0x80
		incremental = 0x40
		without     = 0x00
	)

	tests := []struct {
		percent uint32
		table   uint32
		size    int
		// first and second are the field's representations the first
		// and the second time it is sent.
		first, second byte
	}{
		{
			percent: 50,
			table:   4096,
			size:    2048,
			first:   incremental,
			second:  indexed,
		},
		{
			percent: 50,
			table:   4096,
			size:    2049,
			first:   without,
			second:  without,
		},
		{
			percent: 50,
			table:   2048,
			size:    1024,
			first:   incremental,
			second:  indexed,
		},
		{
			percent: 50,
			table:   2048,
			size:    1025,
			first:   without,
			second:  without,
		},
		{
			percent: 75,
			table:   4096,
			size:    3072,
			first:   incremental,
			second:  indexed,
		},
		{
			percent: 75,
			table:   4096,
			size:    3073,
			first:   without,
			second:  without,
		},
		{
			percent: 75,
			table:   65536,
			size:    49153,
			first:   without,
			second:  without,
		},
		{
			percent: 0,
			table:   4096,
			size:    4096,
			first:   incremental,
			second:  indexed,
		},
		{
			percent: 0,
			table:   4096,
			size:    10240,
			first:   incremental,
			second:  incremental,
		},
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(int(tt.percent))+"% of "+strconv.Itoa(int(tt.table))+" at "+strconv.Itoa(tt.size), func(t *testing.T) {
			enc := NewEncoder(&profile.HPACK{
				IndexLimitPercent: tt.percent,
				NameMatch:         profile.NameMatchStaticFirst,
				Huffman:           profile.HuffmanShorter,
				SizeUpdates:       profile.SizeUpdatesOnChange,
			})
			dec := xhpack.NewDecoder(4096, nil)
			dec.SetAllowedMaxDynamicTableSize(tt.table)

			enc.SetPeerTableSize(tt.table)

			if _, err := dec.DecodeFull(enc.AppendBlock(nil, nil)); err != nil {
				t.Fatal(err)
			}

			f := Field{
				Name:  "x-probe",
				Value: strings.Repeat("v", tt.size-len("x-probe")-32),
			}

			for i, want := range []byte{tt.first, tt.second} {
				block := enc.AppendBlock(nil, []Field{
					f,
				})

				got, err := dec.DecodeFull(block)
				if err != nil || len(got) != 1 || got[0].Name != f.Name || got[0].Value != f.Value {
					t.Fatalf("block %d decodes to %v (%v)", i+1, got, err)
				}

				if rep := block[0] & 0xc0; rep != want {
					t.Errorf("block %d starts %#x, representation %#x, want %#x", i+1, block[0], rep, want)
				}
			}
		})
	}
}
