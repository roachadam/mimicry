package server

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/profile"
)

// Multipart is the multipart scenario: the multipart/form-data bodies a
// browser writes for FormData sent by fetch() and XHR, and for a form
// posted by script, each of MultipartEntries, with MultipartBoundaries
// small fetch() bodies besides for their boundaries. The server keeps
// each request's body in the trace (keepBodies).
var Multipart = &Scenario{
	Name:       "multipart",
	Doc:        "multipart/form-data bodies: FormData by fetch() and XHR, and a form POST submitted by script, with text fields, names and file names to escape, files with and without a type, a Blob and an empty file, and 300 small FormData bodies for their boundaries; each body kept whole",
	keepBodies: true,
	multi: multipartPage{
		fixedHosts: fixedHosts{
			names: []string{
				kindsHost,
			},
			runFor: 20 * time.Second,
		},
	},
}

// MultipartEntry is one entry of the multipart page's form data: a text
// field (Value), or a file (File) with its name and type as the page
// gives them. A Blob is appended without a name of its own (FormData
// only: a form's file input takes Files); Empty is a file input with no
// file chosen, or FormData's new File([], "").
type MultipartEntry struct {
	Name     string `json:"name"`
	Value    string `json:"value,omitempty"`
	File     bool   `json:"file,omitempty"`
	FileName string `json:"fileName,omitempty"`
	Type     string `json:"type,omitempty"`
	Content  string `json:"content,omitempty"`
	Blob     bool   `json:"blob,omitempty"`
	Empty    bool   `json:"empty,omitempty"`
}

// MultipartEntries are the entries every step sends, in order: plain
// text; a value with every line ending and a non-ASCII letter; a name with
// a quote, a backslash, CR, LF and a non-ASCII letter; a typed file; a
// file name with the same characters, untyped; an untyped file whose
// extension has a well-known type; a Blob; an empty file.
func MultipartEntries() []MultipartEntry {
	return []MultipartEntry{
		{
			Name:  "text",
			Value: "mimicry",
		},
		{
			Name:  "note",
			Value: "one\ntwo\rthree\r\nfour é",
		},
		{
			Name:  "q\"b\\s\rc\nl é",
			Value: "x",
		},
		{
			Name:     "file",
			File:     true,
			FileName: "hello.txt",
			Type:     "text/plain",
			Content:  "hello\n",
		},
		{
			Name:     "odd",
			File:     true,
			FileName: "w\"e\\i\rr\nd é.bin",
			Content:  "x",
		},
		{
			Name:     "guess",
			File:     true,
			FileName: "guess.txt",
			Content:  "x",
		},
		{
			Name:    "blob",
			File:    true,
			Blob:    true,
			Content: "bin",
		},
		{
			Name:  "empty",
			File:  true,
			Empty: true,
		},
	}
}

// MultipartStep is one POST of the multipart page, to /mp/<Label> on the
// page's origin, by API: "fetch" or "xhr" with a FormData body of
// MultipartEntries; "form", a <form enctype=multipart/form-data> of them
// the script submits, which navigates to its answer and ends the page;
// or "boundary", a fetch() whose FormData holds the first entry only,
// sent for its boundary.
type MultipartStep struct {
	Label string `json:"label"`
	API   string `json:"api"`
}

// MultipartBoundaries is how many "boundary" steps a sample sends: enough
// boundaries for their characters' frequencies and lengths to show how
// the browser draws them (kindsgen's multipart.go).
const MultipartBoundaries = 300

// MultipartSteps lists the page's POSTs, one after another: fetch() and
// XHR twice each, the boundary steps, then the form.
func MultipartSteps() []MultipartStep {
	steps := []MultipartStep{
		{
			Label: "fetch.1",
			API:   "fetch",
		},
		{
			Label: "fetch.2",
			API:   "fetch",
		},
		{
			Label: "xhr.1",
			API:   "xhr",
		},
		{
			Label: "xhr.2",
			API:   "xhr",
		},
	}

	for i := range MultipartBoundaries {
		steps = append(steps, MultipartStep{
			Label: "boundary." + strconv.Itoa(i+1),
			API:   "boundary",
		})
	}

	return append(steps, MultipartStep{
		Label: "form.1",
		API:   "form",
	})
}

// MultipartCaptures is p's existing multipart captures in dir (its own or
// the ones it inherits), which kindsgen derives the profile's multipart
// section from.
func MultipartCaptures(dir string, p *profile.Spec) ([]capture.File, error) {
	return existingCaptures(dir, p, Multipart)
}

type multipartPage struct {
	fixedHosts
}

func (p multipartPage) answer(req request) response {
	path, _, _ := strings.Cut(req.path, "?")

	switch path {
	case "/":
		return response{
			status:      200,
			contentType: "text/html; charset=utf-8",
			body:        multipartDocument(),
		}

	case "/done":
		return response{
			status:      200,
			contentType: "text/plain",
			body:        []byte("ok\n"),
		}
	}

	label, _ := strings.CutPrefix(path, "/mp/")

	i := slices.IndexFunc(MultipartSteps(), func(s MultipartStep) bool {
		return s.Label == label
	})
	if i < 0 || req.method != "POST" {
		return response{
			status:      404,
			contentType: "text/plain",
			body:        []byte("not found\n"),
		}
	}

	if MultipartSteps()[i].API == "form" {
		return response{
			status:      200,
			contentType: "text/html; charset=utf-8",
			body:        htmlPage("multipart", "", "<p>mimicry capture ok</p>\n<script>fetch('/done');</script>\n"),
		}
	}

	return response{
		status:      200,
		contentType: "text/plain",
		body:        []byte("ok\n"),
	}
}

// multipartDocument runs MultipartSteps one after another, 5 s at most
// each; the form's landing page asks for /done.
func multipartDocument() []byte {
	return htmlPage("multipart", "", "<script>(async () => {\nconst entries = "+string(mustJSON(MultipartEntries()))+
		";\nconst steps = "+string(mustJSON(MultipartSteps()))+";\n"+multipartScript+"\n})();</script>\n")
}

// multipartScript sends each step. FormData holds every entry (a boundary
// step's the first only); the form holds the text entries as hidden
// inputs, which keep their line endings, and each file entry but the Blob
// as a file input, the empty one with no file.
const multipartScript = `const file = e => new File([e.content || ''], e.fileName || '', e.type ? {type: e.type} : {});
function formData(s) {
  const d = new FormData();
  for (const e of s.api === 'boundary' ? entries.slice(0, 1) : entries) {
    if (!e.file) { d.append(e.name, e.value); continue; }
    if (e.blob) { d.append(e.name, new Blob([e.content])); continue; }
    d.append(e.name, file(e));
  }
  return d;
}
function submit(s) {
  const form = document.createElement('form');
  form.method = 'POST'; form.action = '/mp/' + s.label; form.enctype = 'multipart/form-data';
  for (const e of entries) {
    if (e.blob) { continue; }
    const input = document.createElement('input');
    input.name = e.name;
    if (!e.file) { input.type = 'hidden'; input.value = e.value; form.append(input); continue; }
    input.type = 'file';
    if (!e.empty) { const t = new DataTransfer(); t.items.add(file(e)); input.files = t.files; }
    form.append(input);
  }
  document.body.append(form);
  form.submit();
}
function run(s) {
  return new Promise(done => {
    const fin = () => done();
    setTimeout(fin, 5000);
    if (s.api === 'xhr') {
      const x = new XMLHttpRequest(); x.open('POST', '/mp/' + s.label);
      x.onloadend = fin; x.send(formData(s)); return;
    }
    fetch('/mp/' + s.label, {method: 'POST', body: formData(s)}).then(r => r.text()).then(fin, fin);
  });
}
for (const s of steps) {
  if (s.api === 'form') { submit(s); break; }
  await run(s);
}`
