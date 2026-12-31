package server

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/http2"
)

// HPACKLimits is the hpack-limits scenario: the capture page, then one
// request whose page-set headers make a header block of about 40 KB, then
// one per size of HPACKProbeSizes, each with one page-set header whose
// HPACK entry has that size (see HPACKLimitsRequests). It shows which
// entries a browser leaves out of its dynamic table, and how it splits a
// block across HEADERS and CONTINUATION frames.
var HPACKLimits = &Scenario{
	Name:       "hpack-limits",
	Doc:        "page-set headers whose HPACK entries are sized around half, three quarters and all of the default 4096-byte header table, and a 48 KB header block: which entries each browser indexes, and how it splits a block into HEADERS and CONTINUATION frames",
	gzipTraces: true,
	respond:    hpackLimitsResponse(4096),
}

// HPACKLimits2048 is hpack-limits against a 2048-byte header table and
// 64 KiB frames: whether the indexing bound is a share of the table, and
// whether the split follows the server's SETTINGS_MAX_FRAME_SIZE.
var HPACKLimits2048 = &Scenario{
	Name: "hpack-limits-2048",
	Doc:  "hpack-limits with a 2048-byte header table and 64 KiB frames allowed: whether the indexing bound scales with the table, and whether the split follows MAX_FRAME_SIZE",
	Settings: []http2.Setting{
		{
			ID:  http2.SettingHeaderTableSize,
			Val: 2048,
		},
		{
			ID:  http2.SettingMaxFrameSize,
			Val: 65536,
		},
	},
	gzipTraces: true,
	respond:    hpackLimitsResponse(2048),
}

// HPACKProbeName is the header each hpack-limits probe sets. An entry's
// size is its name's and value's lengths plus 32 (RFC 7541, 4.1).
const HPACKProbeName = "x-hpack-probe"

// hpackBigHeaders and hpackBigValue shape the big block: 12 headers of
// 4000 characters, about 40 KB once Huffman-coded, so it needs a HEADERS
// frame and two CONTINUATIONs at the default 16384-byte frame size.
const (
	hpackBigHeaders = 12
	hpackBigValue   = 4000
)

// HPACKProbeSizes are the entry sizes the hpack-limits page probes for a
// table of table bytes, ascending: every table/64 bytes from a quarter of
// the table to a quarter past it, each byte within 2 of a half, three
// quarters and all of it, and two and a half tables.
func HPACKProbeSizes(table int) []int {
	var sizes []int
	for s := table / 4; s <= table+table/4; s += table / 64 {
		sizes = append(sizes, s)
	}

	for _, at := range []int{table / 2, table * 3 / 4, table} {
		for d := -2; d <= 2; d++ {
			sizes = append(sizes, at+d)
		}
	}

	sizes = append(sizes, table*5/2)
	slices.Sort(sizes)

	return slices.Compact(sizes)
}

// HPACKLimitsRequest is one request of the hpack-limits page after the
// capture page: a fetch() of Path with Headers set by the page, in order.
type HPACKLimitsRequest struct {
	Path    string      `json:"path"`
	Headers [][2]string `json:"headers"`
}

// HPACKLimitsRequests lists the hpack-limits page's requests for a table of
// table bytes, in the order it sends them: /big-block, then
// /probe/<size> for each of HPACKProbeSizes. Values are deterministic, so
// every sample and mimicry send the same bytes.
func HPACKLimitsRequests(table int) []HPACKLimitsRequest {
	big := HPACKLimitsRequest{
		Path: "/big-block",
	}
	for i := range hpackBigHeaders {
		name := "x-hpack-big-" + strconv.Itoa(10+i)

		big.Headers = append(big.Headers, [2]string{
			name,
			cookieValue(name, hpackBigValue),
		})
	}

	sizes := HPACKProbeSizes(table)
	reqs := append(make([]HPACKLimitsRequest, 0, 1+len(sizes)), big)

	for _, s := range sizes {
		size := strconv.Itoa(s)

		reqs = append(reqs, HPACKLimitsRequest{
			Path: "/probe/" + size,
			Headers: [][2]string{
				{
					HPACKProbeName,
					cookieValue("probe-"+size, s-len(HPACKProbeName)-32),
				},
			},
		})
	}

	return reqs
}

// hpackLimitsResponse answers the hpack-limits page for a table of table
// bytes: its script sends HPACKLimitsRequests one after another, then asks
// for /done.
func hpackLimitsResponse(table int) func(string, int) (response, bool) {
	script := []byte("(async () => {\nconst reqs = " + string(mustJSON(HPACKLimitsRequests(table))) + ";\n" + hpackLimitsScript + "\n})();\n")

	return func(path string, _ int) (response, bool) {
		switch {
		case path == "/app.js":
			return response{
				status:      200,
				contentType: "text/javascript",
				body:        script,
			}, true

		case path == "/big-block" || strings.HasPrefix(path, "/probe/"):
			return response{
				status:      200,
				contentType: "text/plain",
				body:        []byte("ok\n"),
			}, true
		}

		return response{}, false
	}
}

// hpackLimitsScript sends each request with fetch(), its headers in a
// Headers object filled in order.
const hpackLimitsScript = `for (const r of reqs) {
  const h = new Headers();
  for (const [n, v] of r.headers) h.append(n, v);
  await (await fetch(r.path, {headers: h})).text();
}
await fetch('/done');`
