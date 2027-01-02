package mimicry

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/profile"
	"github.com/roachadam/mimicry/profiles"
)

// A MultipartWriter refuses what no capture measured (ErrNotMeasured) and
// what no page can send, and never lets a name, file name or type start a
// header line of its own: the body holds no line the caller's text made.
func TestMultipartWriterRefuses(t *testing.T) {
	unmeasured := profiles.ChromeMacOS().With(func(s *profile.Spec) {
		s.Multipart = nil
	})

	for _, tc := range []struct {
		name    string
		profile profile.Profile
		write   func(*MultipartWriter) error
		// notMeasured wants an error wrapping ErrNotMeasured; refused any
		// other error.
		notMeasured, refused bool
		// line, when set, is a line the body must not hold.
		line string
	}{
		{
			name:        "a profile without a multipart capture",
			profile:     unmeasured,
			notMeasured: true,
		},
		{
			name:    "a tab in a name",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				return m.WriteField("a\tb", "x")
			},
			notMeasured: true,
		},
		{
			name:    "a NUL in a file name",
			profile: profiles.FirefoxMacOS(),
			write: func(m *MultipartWriter) error {
				_, err := m.CreateFormFile("f", "a\x00.bin", "")
				return err
			},
			notMeasured: true,
		},
		{
			name:    "a body without parts",
			profile: profiles.SafariMacOS(),
			write: func(*MultipartWriter) error {
				return nil
			},
			notMeasured: true,
		},
		{
			name:    "a name that is not UTF-8",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				return m.WriteField("a\xffb", "x")
			},
			refused: true,
		},
		{
			name:    "a content type with CRLF",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				_, err := m.CreateFormFile("f", "a.txt", "text/plain\r\nX-Evil: 1")
				return err
			},
			refused: true,
		},
		{
			name:    "a field after Close",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				if err := m.WriteField("a", "b"); err != nil {
					return err
				}

				if err := m.Close(); err != nil {
					return err
				}

				return m.WriteField("c", "d")
			},
			refused: true,
		},
		{
			name:    "a file part written after the next part",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				f, err := m.CreateFormFile("f", "a.txt", "")
				if err != nil {
					return err
				}

				if err := m.WriteField("a", "b"); err != nil {
					return err
				}

				_, err = io.WriteString(f, "late")

				return err
			},
			refused: true,
		},
		{
			name:    "CRLF and a quote in a name and a file name",
			profile: profiles.ChromeMacOS(),
			write: func(m *MultipartWriter) error {
				if err := m.WriteField("a\r\nX-Evil: 1", "x"); err != nil {
					return err
				}

				_, err := m.CreateFormFile("f", "a\"; name=\"g\r\nX-Evil: 2", "")

				return err
			},
			line: "X-Evil",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer

			m, err := NewMultipartWriter(&b, tc.profile)
			if err == nil {
				if err = tc.write(m); err == nil {
					err = m.Close()
				}
			}

			switch {
			case tc.notMeasured && !errors.Is(err, ErrNotMeasured):
				t.Fatalf("error %v, want one wrapping ErrNotMeasured", err)
			case tc.refused && (err == nil || errors.Is(err, ErrNotMeasured)):
				t.Fatalf("error %v, want a refusal", err)
			case !tc.notMeasured && !tc.refused && err != nil:
				t.Fatal(err)
			}

			if tc.line == "" {
				return
			}

			for l := range strings.SplitSeq(b.String(), "\r\n") {
				if strings.HasPrefix(l, tc.line) {
					t.Errorf("the body has the line %q:\n%s", l, b.String())
				}
			}
		})
	}
}
