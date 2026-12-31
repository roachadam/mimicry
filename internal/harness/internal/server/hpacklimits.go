package server

import (
	"slices"
	"strconv"

	"golang.org/x/net/http2"
)

// The HPACK scenarios run the capture page, then send a list of fetch()
// requests with page-set headers (Scenario.HPACKRequests), one after
// another on the page's connection, to see what each browser's HPACK
// encoder does with chosen entries and table sizes.

// HPACKLimits is the hpack-limits scenario: one request whose page-set
// headers make a header block of about 40 KB, then one per size of
// HPACKProbeSizes, each with one page-set header whose HPACK entry has
// that size. It shows which entries a browser leaves out of its dynamic
// table, and how it splits a block across HEADERS and CONTINUATION frames.
var HPACKLimits = hpackScenario(&Scenario{
	Name: "hpack-limits",
	Doc:  "page-set headers whose HPACK entries are sized around half, three quarters and all of the default 4096-byte header table, and a 48 KB header block: which entries each browser indexes, and how it splits a block into HEADERS and CONTINUATION frames",
}, hpackLimitsRequests(4096))

// HPACKLimits2048 is hpack-limits against a 2048-byte header table and
// 64 KiB frames: whether the indexing bound is a share of the table, and
// whether the split follows the server's SETTINGS_MAX_FRAME_SIZE.
var HPACKLimits2048 = hpackScenario(&Scenario{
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
}, hpackLimitsRequests(2048))

// HPACKLimits3000 and HPACKLimits4095 probe each byte within 2 of a half,
// three quarters and all of a table that does not divide evenly
// (hpackRoundingSizes): how a browser rounds its indexing bound.
var (
	HPACKLimits3000 = hpackRoundingScenario(3000)
	HPACKLimits4095 = hpackRoundingScenario(4095)
)

// HPACKTable0 is the hpack-table-0 scenario: the server allows no header
// table, and the page repeats one request (hpackRepeatRequests): whether a
// browser still emits literals with incremental indexing into a table of
// zero bytes, each one evicting itself.
var HPACKTable0 = hpackScenario(&Scenario{
	Name: "hpack-table-0",
	Doc:  "the server allows a 0-byte header table, and the page sends one request five times: whether a browser stops indexing, or keeps emitting incremental literals that evict themselves",
	Settings: []http2.Setting{
		{
			ID:  http2.SettingHeaderTableSize,
			Val: 0,
		},
	},
}, hpackRepeatRequests())

// HPACKTable65536 is the hpack-table-65536 scenario: the server allows a
// 64 KiB header table. The page sends 24 KB of entries twice (whether the
// browser's table holds them), then probes the indexing bound at a half
// and three quarters of 4096 and of 65536 bytes: which table the browser
// takes, and whether its bound scales with it.
var HPACKTable65536 = hpackScenario(&Scenario{
	Name: "hpack-table-65536",
	Doc:  "the server allows a 64 KiB header table: whether a browser's dynamic table grows to it (24 KB of entries sent twice), and its indexing bound at a half and three quarters of 4096 and 65536 bytes",
	Settings: []http2.Setting{
		{
			ID:  http2.SettingHeaderTableSize,
			Val: 65536,
		},
	},
}, hpackTable65536Requests())

// HPACKEvict is the hpack-evict scenario: a request whose page-set header
// is larger than the default 4096-byte table, between page-set headers the
// table already holds (hpackEvictRequests). It shows when an encoder that
// indexes it (Chromium's) empties its table: at that entry, so the headers
// before it are referenced and those after it are not, or once the block
// is encoded.
var HPACKEvict = hpackScenario(&Scenario{
	Name: "hpack-evict",
	Doc:  "a page-set header larger than the 4096-byte header table, between page-set headers already in the table: whether a browser empties its table at that entry, or after the block",
}, hpackEvictRequests())

// HPACKRequest is one request of an HPACK scenario's page after the
// capture page: a fetch() of Path with Headers set by the page, in order.
type HPACKRequest struct {
	Path    string      `json:"path"`
	Headers [][2]string `json:"headers"`
}

// HPACKRequests lists the requests an HPACK scenario's page sends after
// the capture page, in order; none for any other scenario. Values are
// deterministic, so every sample and mimicry send the same bytes.
func (sc *Scenario) HPACKRequests() []HPACKRequest {
	return sc.hpackRequests
}

// hpackScenario makes sc an HPACK scenario sending reqs: its page sends
// them one after another, and its traces are gzipped.
func hpackScenario(sc *Scenario, reqs []HPACKRequest) *Scenario {
	sc.gzipTraces = true
	sc.hpackRequests = reqs
	sc.respond = hpackResponse(reqs)

	return sc
}

// hpackRoundingScenario is hpack-limits-<table>: the server allows a table
// of table bytes, and the page probes hpackRoundingSizes.
func hpackRoundingScenario(table uint32) *Scenario {
	t := int(table)

	return hpackScenario(&Scenario{
		Name: "hpack-limits-" + strconv.Itoa(t),
		Doc:  "page-set headers whose HPACK entries are each byte within 2 of a half, three quarters and all of a " + strconv.Itoa(t) + "-byte header table, which does not divide evenly: how a browser rounds its indexing bound",
		Settings: []http2.Setting{
			{
				ID:  http2.SettingHeaderTableSize,
				Val: table,
			},
		},
	}, hpackProbes(hpackRoundingSizes(t)))
}

// HPACKProbeName is the header each probe sets. An entry's size is its
// name's and value's lengths plus 32 (RFC 7541, 4.1).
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

	sizes = append(sizes, hpackRoundingSizes(table)...)
	sizes = append(sizes, table*5/2)
	slices.Sort(sizes)

	return slices.Compact(sizes)
}

// hpackRoundingSizes are each byte within 2 of a half, three quarters and
// all of a table of table bytes, the shares rounded down: both sides of a
// bound rounded either way, ascending.
func hpackRoundingSizes(table int) []int {
	var sizes []int

	for _, at := range []int{table / 2, table * 3 / 4, table} {
		for d := -2; d <= 2; d++ {
			sizes = append(sizes, at+d)
		}
	}

	return sizes
}

// hpackProbes are one request per size, /probe/<size>, each setting
// HPACKProbeName so that its entry has that size.
func hpackProbes(sizes []int) []HPACKRequest {
	reqs := make([]HPACKRequest, 0, len(sizes))

	for _, s := range sizes {
		size := strconv.Itoa(s)

		reqs = append(reqs, HPACKRequest{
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

// hpackLimitsRequests lists the hpack-limits page's requests for a table
// of table bytes: /big-block, then the probes of HPACKProbeSizes.
func hpackLimitsRequests(table int) []HPACKRequest {
	big := HPACKRequest{
		Path: "/big-block",
	}
	for i := range hpackBigHeaders {
		name := "x-hpack-big-" + strconv.Itoa(10+i)

		big.Headers = append(big.Headers, [2]string{
			name,
			cookieValue(name, hpackBigValue),
		})
	}

	return append([]HPACKRequest{big}, hpackProbes(HPACKProbeSizes(table))...)
}

// hpackRepeatRequests are hpack-table-0's: /repeat/1 to /repeat/5, each
// with the same two page-set headers.
func hpackRepeatRequests() []HPACKRequest {
	headers := [][2]string{
		{
			"x-hpack-repeat-a",
			cookieValue("repeat-a", 24),
		},
		{
			"x-hpack-repeat-b",
			cookieValue("repeat-b", 24),
		},
	}

	reqs := make([]HPACKRequest, 0, 5)
	for i := range 5 {
		reqs = append(reqs, HPACKRequest{
			Path:    "/repeat/" + strconv.Itoa(i+1),
			Headers: headers,
		})
	}

	return reqs
}

// hpackTable65536Requests are hpack-table-65536's: /fill/1 and /fill/2,
// each with 12 page-set headers of 2000-byte entries (24 KB: more than a
// 4096-byte table holds, each within a half of it), then probes on both
// sides of a half and three quarters of 4096 and 65536 bytes.
func hpackTable65536Requests() []HPACKRequest {
	fill := make([][2]string, 0, 12)

	for i := range 12 {
		name := "x-hpack-fill-" + strconv.Itoa(10+i)

		fill = append(fill, [2]string{
			name,
			cookieValue(name, 2000-len(name)-32),
		})
	}

	probes := hpackProbes([]int{2048, 2049, 3072, 3073, 32768, 32769, 49152, 49153})
	reqs := make([]HPACKRequest, 0, 2+len(probes))

	for _, path := range []string{"/fill/1", "/fill/2"} {
		reqs = append(reqs, HPACKRequest{
			Path:    path,
			Headers: fill,
		})
	}

	return append(reqs, probes...)
}

// hpackEvictName is hpack-evict's oversized header; hpackEvictEntry its
// entry's size there, larger than the default 4096-byte table.
const (
	hpackEvictName  = "x-hpack-evict-m"
	hpackEvictEntry = 6000
)

// hpackEvictRequests are hpack-evict's: page-set headers a, b and c, then
// hpackEvictName, then x, y and z, all with short values (Chrome sends
// them in its hash table's order instead, decision 0021). /evict/warm-1
// and /evict/warm-2 put them in the table and refer to them;
// /evict/oversized sends hpackEvictName with a value making its entry
// hpackEvictEntry bytes, its name still the table's; /evict/after-1 and
// /evict/after-2 are warm-1 again, to see what the table kept.
func hpackEvictRequests() []HPACKRequest {
	names := []string{"a", "b", "c", "m", "x", "y", "z"}
	headers := func(oversized bool) [][2]string {
		h := make([][2]string, 0, len(names))

		for _, n := range names {
			name := "x-hpack-evict-" + n
			value := cookieValue(name, 16)

			if oversized && name == hpackEvictName {
				value = cookieValue("evict-oversized", hpackEvictEntry-len(name)-32)
			}

			h = append(h, [2]string{
				name,
				value,
			})
		}

		return h
	}

	steps := []string{"warm-1", "warm-2", "oversized", "after-1", "after-2"}
	reqs := make([]HPACKRequest, 0, len(steps))

	for _, step := range steps {
		reqs = append(reqs, HPACKRequest{
			Path:    "/evict/" + step,
			Headers: headers(step == "oversized"),
		})
	}

	return reqs
}

// hpackResponse answers an HPACK scenario's page: its script sends reqs
// one after another, then asks for /done; each of reqs gets a short body.
func hpackResponse(reqs []HPACKRequest) func(string, int) (response, bool) {
	script := []byte("(async () => {\nconst reqs = " + string(mustJSON(reqs)) + ";\n" + hpackScript + "\n})();\n")

	paths := map[string]bool{}
	for _, r := range reqs {
		paths[r.Path] = true
	}

	return func(path string, _ int) (response, bool) {
		switch {
		case path == "/app.js":
			return response{
				status:      200,
				contentType: "text/javascript",
				body:        script,
			}, true

		case paths[path]:
			return response{
				status:      200,
				contentType: "text/plain",
				body:        []byte("ok\n"),
			}, true
		}

		return response{}, false
	}
}

// hpackScript sends each request with fetch(), its headers in a Headers
// object filled in order.
const hpackScript = `for (const r of reqs) {
  const h = new Headers();
  for (const [n, v] of r.headers) h.append(n, v);
  await (await fetch(r.path, {headers: h})).text();
}
await fetch('/done');`
