package mimicry

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/roachadam/mimicry/profile"
)

// MultipartWriter writes a multipart/form-data body as the profile's
// browser writes one for FormData sent by fetch() or XHR, or for a form's
// POST (decision 0077): the browser's boundary (profile.Multipart), and
// each part as the HTML standard encodes it, which every browser captured
// does byte for byte alike:
//
//   - a field's name and a text value have each lone CR or LF made CRLF;
//   - a name and a file name have '"', CR and LF written %22, %0D and
//     %0A, every other character (a backslash, a non-ASCII letter) as
//     it is, in UTF-8;
//   - a file's part carries its Content-Type, application/octet-stream
//     when it has none: no browser guesses one from the file name.
//
// Its methods are mime/multipart.Writer's that a form needs. Send the body
// with FormDataContentType as the request's Content-Type and its length
// known (a bytes.Buffer, or Request.ContentLength): every browser sends
// Content-Length with one.
//
// A browser names a Blob appended without a file name "blob", and an
// empty file input's part has the file name "" and no content.
type MultipartWriter struct {
	w        io.Writer
	boundary string
	// part is the file part being written, if any: its writes go to w.
	part *multipartPart
	// started reports a part written; closed, Close called.
	started bool
	closed  bool
}

// errMultipartClosed is the error of a write after Close.
var errMultipartClosed = errors.New("mimicry: MultipartWriter: write after Close")

// NewMultipartWriter returns a MultipartWriter writing to w with a new
// boundary drawn as p's browser draws one. A profile whose browser's
// boundary was never captured (no profile.Multipart) is an error wrapping
// ErrNotMeasured.
func NewMultipartWriter(w io.Writer, p profile.Profile) (*MultipartWriter, error) {
	spec, err := specOf(p)
	if err != nil {
		return nil, err
	}

	if spec.Multipart == nil {
		return nil, fmt.Errorf("%w: profile %s has no multipart/form-data boundary (the multipart capture)", ErrNotMeasured, spec.Name)
	}

	b, err := newBoundary(spec.Multipart, rand.Reader)
	if err != nil {
		return nil, err
	}

	return &MultipartWriter{
		w:        w,
		boundary: b,
	}, nil
}

// newBoundary draws a boundary as m describes, from random.
func newBoundary(m *profile.Multipart, random io.Reader) (string, error) {
	var b strings.Builder

	b.WriteString(m.BoundaryPrefix)

	if m.BoundaryChars > 0 {
		n := big.NewInt(int64(len(m.BoundaryAlphabet)))

		for range m.BoundaryChars {
			i, err := rand.Int(random, n)
			if err != nil {
				return "", fmt.Errorf("mimicry: multipart boundary: %w", err)
			}

			b.WriteByte(m.BoundaryAlphabet[i.Int64()])
		}

		return b.String(), nil
	}

	var buf [8]byte

	for range m.BoundaryHexNumbers {
		if _, err := io.ReadFull(random, buf[:]); err != nil {
			return "", fmt.Errorf("mimicry: multipart boundary: %w", err)
		}

		var v uint64
		for _, x := range buf {
			v = v<<8 | uint64(x)
		}

		b.WriteString(strconv.FormatUint(v, 16))
	}

	return b.String(), nil
}

// Boundary is the body's boundary.
func (m *MultipartWriter) Boundary() string {
	return m.boundary
}

// FormDataContentType is the request's Content-Type for the body,
// "multipart/form-data; boundary=" and the boundary, as every browser
// captured writes it.
func (m *MultipartWriter) FormDataContentType() string {
	return "multipart/form-data; boundary=" + m.boundary
}

// WriteField writes a text field: FormData's append(name, value), or a
// form's text input.
func (m *MultipartWriter) WriteField(name, value string) error {
	if err := checkFormText("field name", name); err != nil {
		return err
	}

	if !utf8.ValidString(value) {
		return fmt.Errorf("mimicry: multipart field %q: its value is not UTF-8, which no page can send", name)
	}

	if err := m.startPart(`form-data; name="` + escapeFormName(normalizeNewlines(name)) + `"`); err != nil {
		return err
	}

	return m.write("\r\n" + normalizeNewlines(value))
}

// CreateFormFile starts a file field and returns the writer its content
// goes to, until the next part or Close: FormData's append(name, file), or
// a form's file input. contentType is the file's type, "" for none
// (application/octet-stream is sent), and is written as given: a page's
// File has a lowercase type of printable ASCII.
func (m *MultipartWriter) CreateFormFile(name, filename, contentType string) (io.Writer, error) {
	if err := checkFormText("field name", name); err != nil {
		return nil, err
	}

	if err := checkFormText("file name", filename); err != nil {
		return nil, err
	}

	for i := range len(contentType) {
		if contentType[i] < ' ' || contentType[i] > '~' {
			return nil, fmt.Errorf("mimicry: multipart file %q: content type %q is not printable ASCII", name, contentType)
		}
	}

	if contentType == "" {
		contentType = "application/octet-stream"
	}

	disposition := `form-data; name="` + escapeFormName(normalizeNewlines(name)) + `"; filename="` + escapeFormName(filename) + `"`
	if err := m.startPart(disposition); err != nil {
		return nil, err
	}

	if err := m.write("Content-Type: " + contentType + "\r\n\r\n"); err != nil {
		return nil, err
	}

	m.part = &multipartPart{
		m: m,
	}

	return m.part, nil
}

// Close writes the closing delimiter. It does not close the underlying
// writer. A body without parts is an error wrapping ErrNotMeasured: no
// capture holds an empty FormData's.
func (m *MultipartWriter) Close() error {
	if m.closed {
		return nil
	}

	if !m.started {
		return fmt.Errorf("%w: how a browser writes a multipart/form-data body without parts", ErrNotMeasured)
	}

	err := m.write("\r\n--" + m.boundary + "--\r\n")

	m.part, m.closed = nil, true

	return err
}

// startPart ends the part before, if any, and writes a part's delimiter
// and Content-Disposition header.
func (m *MultipartWriter) startPart(disposition string) error {
	if m.closed {
		return errMultipartClosed
	}

	if m.part != nil {
		m.part.done = true
		m.part = nil
	}

	lead := "--"
	if m.started {
		lead = "\r\n--"
	}

	m.started = true

	return m.write(lead + m.boundary + "\r\nContent-Disposition: " + disposition + "\r\n")
}

func (m *MultipartWriter) write(s string) error {
	_, err := io.WriteString(m.w, s)

	return err
}

// multipartPart is a file part's content writer.
type multipartPart struct {
	m    *MultipartWriter
	done bool
}

func (p *multipartPart) Write(b []byte) (int, error) {
	if p.done || p.m.closed {
		return 0, errors.New("mimicry: MultipartWriter: write to a part after the next part or Close")
	}

	return p.m.w.Write(b)
}

// checkFormText refuses a name or file name the multipart capture did not
// measure: a control character other than CR and LF (ErrNotMeasured), or
// text that is not UTF-8, which no page can send.
func checkFormText(what, s string) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("mimicry: multipart %s %q is not UTF-8, which no page can send", what, s)
	}

	for _, r := range s {
		if (r < ' ' && r != '\r' && r != '\n') || r == 0x7f {
			return fmt.Errorf("%w: how a browser writes a multipart %s with the control character %U (only CR and LF were captured)", ErrNotMeasured, what, r)
		}
	}

	return nil
}

// normalizeNewlines makes each lone CR or LF in s a CRLF.
func normalizeNewlines(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}

	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	return strings.ReplaceAll(s, "\n", "\r\n")
}

// formNameEscapes are the HTML standard's escapes of a name or file name.
var formNameEscapes = strings.NewReplacer(`"`, "%22", "\r", "%0D", "\n", "%0A")

func escapeFormName(s string) string {
	return formNameEscapes.Replace(s)
}
