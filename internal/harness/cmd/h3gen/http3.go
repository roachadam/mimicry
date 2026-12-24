package main

import (
	"maps"
	"math/bits"
	"slices"
	"strings"

	"golang.org/x/net/http2/hpack"

	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/profile"
)

// deriveHTTP3 derives the http3 section, Headers aside, from every
// connection that completed its handshake, but Firefox's side connections
// closed before their control stream reached the server and those pinned
// "http3" for the same: they show nothing of it.
func deriveHTTP3(s *captureSet) (*profile.HTTP3, error) {
	e := &collector{}
	done := slices.DeleteFunc(s.done(), func(c *conn) bool {
		return controlStream(c) == nil && (c.side || s.gap(c, "http3"))
	})

	if len(done) == 0 {
		e.add(s.conns[0], "no QUIC connection completed its handshake")

		return &profile.HTTP3{}, e.err()
	}

	h := &profile.HTTP3{}

	h.Settings, h.GreaseSetting, h.GreaseFrame = control(done, e)
	h.UniStreams = uniStreams(done, e)
	h.StreamsWithFinished = streamsWithFinished(s, done, e)
	h.EarlyRequestFirst = earlyRequestFirst(s, done, e)
	h.RequestsAfterConfirmed = requestsAfterConfirmed(done, e)
	h.QPACK = qpackRules(done, e)
	h.PriorityUpdateAfterHeaders, h.PriorityUpdateCompact = priorityUpdateForm(done, e)
	h.PriorityUpdateEarly = priorityUpdateEarly(done, e)
	h.PriorityUpdate = priorityUpdate(s, done, h, e)
	h.FirstDataFrame, h.MaxDataFrame = dataFrames(done, e)
	h.Discovery = discovery(s, e)

	return h, e.err()
}

// controlStream is c's control stream.
func controlStream(c *conn) *quictrace.H3Stream {
	for i := range c.c.H3.Streams {
		if c.c.H3.Streams[i].Type == quictrace.StreamControl {
			return &c.c.H3.Streams[i]
		}
	}

	return nil
}

// control derives the SETTINGS (in order, with one reserved setting last
// or none) and the reserved frame that follows them (or none), the same
// on every connection.
func control(done []*conn, e *collector) ([]profile.H3Setting, *profile.H3Grease, *profile.H3Grease) {
	var (
		settings                          []profile.H3Setting
		greaseIDs, greaseValues, frameIDs []uint64
		frameLengths                      []int
	)

	withSetting, withFrame := 0, 0

	for i, c := range done {
		cs := controlStream(c)
		if cs == nil || len(cs.Frames) == 0 || cs.Frames[0].Type != quictrace.FrameH3Settings {
			e.add(c, "no control stream starting with SETTINGS")

			continue
		}

		var got []profile.H3Setting
		for j, st := range cs.Frames[0].Settings {
			if st.Grease {
				if j != len(cs.Frames[0].Settings)-1 {
					e.add(c, "a reserved setting before the last")
				}

				withSetting++

				greaseIDs = append(greaseIDs, st.ID)
				greaseValues = append(greaseValues, st.Value)

				continue
			}

			got = append(got, profile.H3Setting{
				ID:    st.ID,
				Value: st.Value,
			})
		}

		if i == 0 {
			settings = got
		} else if !slices.Equal(got, settings) {
			e.add(c, "SETTINGS %v, another connection's %v", got, settings)
		}

		if len(cs.Frames) > 1 && cs.Frames[1].Grease {
			withFrame++

			frameIDs = append(frameIDs, cs.Frames[1].Type)
			frameLengths = append(frameLengths, int(cs.Frames[1].Length))
		}
	}

	var setting, frame *profile.H3Grease
	switch withSetting {
	case 0:
	case len(done):
		setting = &profile.H3Grease{
			IDBits:    greaseBits(greaseIDs),
			ValueBits: bits.Len64(slices.Max(greaseValues)),
		}

	default:
		e.add(done[0], "%d of %d connections send a reserved setting", withSetting, len(done))
	}

	switch withFrame {
	case 0:
	case len(done):
		frame = &profile.H3Grease{
			IDBits:    greaseBits(frameIDs),
			MaxLength: slices.Max(frameLengths),
		}

	default:
		e.add(done[0], "%d of %d connections send a reserved frame after SETTINGS", withFrame, len(done))
	}

	return settings, setting, frame
}

// greaseBits is the bit length of the largest N among reserved
// identifiers 0x1f * N + 0x21, or 0 when it reaches the varint's range
// (N up to (2^62 - 0x22) / 0x1f, 57 bits).
func greaseBits(ids []uint64) int {
	n := 0
	for _, id := range ids {
		n = max(n, bits.Len64((id-0x21)/0x1f))
	}

	if n >= 56 {
		return 0
	}

	return n
}

// position is a frame's place on the wire: datagram, packet, frame.
type position struct {
	datagram, packet, frame int
}

// firstFrames is where each stream's first STREAM frame is on c's wire.
func firstFrames(c *conn) map[uint64]position {
	out := map[uint64]position{}
	for di, d := range c.c.Datagrams {
		for pi, p := range d.Packets {
			for fi, f := range p.Frames {
				if f.Type != quictrace.FrameStream || f.Stream == nil {
					continue
				}

				if _, ok := out[*f.Stream]; !ok {
					out[*f.Stream] = position{di, pi, fi}
				}
			}
		}
	}

	return out
}

// uniStreams derives the client's unidirectional streams by ID: types fixed
// across connections, each opened at the handshake or with the first
// dynamic-table insert.
func uniStreams(done []*conn, e *collector) []profile.H3UniStream {
	types := map[int]uint64{}
	maxIndex := 0

	for _, c := range done {
		for _, st := range c.c.H3.Streams {
			i := int((st.ID - 2) / 4)
			if t, ok := types[i]; ok && t != st.Type {
				e.add(c, "stream %d is %s, another connection's %s", st.ID, quictrace.StreamTypeName(st.Type), quictrace.StreamTypeName(t))
			}

			types[i] = st.Type
			maxIndex = max(maxIndex, i)
		}
	}

	known := []uint64{
		quictrace.StreamControl,
		quictrace.StreamQPACKEncoder,
		quictrace.StreamQPACKDecoder,
	}

	var out []profile.H3UniStream

	for i := 0; i <= maxIndex; i++ {
		t, ok := types[i]
		if !ok {
			var missing []uint64
			for _, k := range known {
				if !slices.Contains(slices.Collect(maps.Values(types)), k) {
					missing = append(missing, k)
				}
			}

			if len(missing) != 1 {
				e.add(done[0], "stream %d is never used and its type cannot be told", 2+4*i)

				continue
			}

			out = append(out, profile.H3UniStream{
				Type: quictrace.StreamTypeName(missing[0]),
				Open: profile.H3OpenNever,
			})

			continue
		}

		out = append(out, profile.H3UniStream{
			Type: quictrace.StreamTypeName(t),
			Open: openRule(done, uint64(2+4*i), t, e),
		})
	}

	return out
}

// openRule is when stream id opens: at the handshake; on the first
// request using the dynamic table and only where one does; or, for an
// encoder that never inserts, as the server's SETTINGS allow a dynamic
// table, with Set Dynamic Table Capacity to the server's maximum, and
// only where they do.
func openRule(done []*conn, id, typ uint64, e *collector) string {
	if typ == quictrace.StreamControl {
		return profile.H3OpenAtHandshake
	}

	handshake, insert, settings := true, true, typ == quictrace.StreamQPACKEncoder
	for _, c := range done {
		first := firstFrames(c)
		ctl, hasCtl := first[2]
		at, opened := first[id]

		var inserting *quictrace.H3Request

		for i := range c.c.H3.Requests {
			if c.c.H3.Requests[i].Section.RequiredInsertCount > 0 {
				inserting = &c.c.H3.Requests[i]
				break
			}
		}

		if !opened || !hasCtl || at.datagram != ctl.datagram || at.packet != ctl.packet {
			handshake = false
		}

		switch {
		case inserting == nil:
			insert = insert && !opened
		case !opened:
			insert = false
		default:
			req := first[inserting.Stream]

			insert = insert && req.datagram == at.datagram && req.packet == at.packet
		}

		allowed := serverTableCapacity(c)

		settings = settings && inserting == nil && opened == (allowed > 0) && (!opened || announcesOnly(c, id, allowed))
	}

	switch {
	case handshake:
		return profile.H3OpenAtHandshake
	case insert:
		return profile.H3OpenOnFirstInsert
	case settings:
		return profile.H3OpenOnSettings
	}

	e.add(done[0], "stream %d opens neither at the handshake, with the first insert, nor on the server's SETTINGS", id)

	return ""
}

// serverTableCapacity is the dynamic table capacity c's server allowed
// (its scenario's SETTINGS_QPACK_MAX_TABLE_CAPACITY), 0 for none.
func serverTableCapacity(c *conn) uint64 {
	sc, err := server.ScenarioByName(c.scenario)
	if err != nil {
		return 0
	}

	for _, s := range sc.H3Settings() {
		if s[0] == quictrace.SettingQPACKMaxTableCapacity {
			return s[1]
		}
	}

	return 0
}

// announcesOnly reports whether c's stream id carried only one Set
// Dynamic Table Capacity, to capacity.
func announcesOnly(c *conn, id, capacity uint64) bool {
	for _, st := range c.c.H3.Streams {
		if st.ID == id {
			return len(st.Encoder) == 1 && st.Encoder[0].Op == quictrace.OpSetCapacity && st.Encoder[0].Capacity == capacity
		}
	}

	return false
}

// streamsWithFinished: on the completed full handshakes without 0-RTT,
// the control stream starts in the datagram that carries the Finished, or
// on none; a connection that differs from most is pinned in sampleGaps
// ("streamsWithFinished").
func streamsWithFinished(s *captureSet, done []*conn, e *collector) bool {
	var (
		vs    []bool
		conns []*conn
	)

	for _, c := range done {
		if c.c.EarlyData {
			continue
		}

		finished := -1
		for _, pk := range c.packets() {
			if pk.p.Type == quictrace.PacketHandshake && hasFrame(pk.p, quictrace.FrameCrypto) {
				finished = pk.datagram
				break
			}
		}

		ctl, ok := firstFrames(c)[2]

		vs = append(vs, ok && ctl.datagram == finished)
		conns = append(conns, c)
	}

	return majority(s, vs, conns, "streamsWithFinished", e)
}

// earlyRequestFirst: in 0-RTT, a request stream's first frame before the
// control stream's, on every connection that sent a request in 0-RTT. Where
// none did (the page's request after the idle can miss it), the order stays
// the one the profile started from.
func earlyRequestFirst(s *captureSet, done []*conn, e *collector) bool {
	var vs []bool
	for _, c := range done {
		var order []uint64
		for _, pk := range c.packets() {
			if pk.p.Type != quictrace.Packet0RTT {
				continue
			}

			for _, f := range pk.p.Frames {
				if f.Type == quictrace.FrameStream && f.Stream != nil && !slices.Contains(order, *f.Stream) {
					order = append(order, *f.Stream)
				}
			}
		}

		req := slices.IndexFunc(order, func(id uint64) bool {
			return id%4 == 0
		})
		if req < 0 {
			continue
		}

		ctl := slices.Index(order, 2)

		vs = append(vs, ctl < 0 || req < ctl)
	}

	if len(vs) == 0 {
		return s.p.HTTP3 != nil && s.p.HTTP3.EarlyRequestFirst
	}

	return allSame(vs, done[0], "0-RTT request before the control stream", e)
}

// pendingRequestMillis bounds how soon after Finished a full handshake's
// first request must leave to count as waiting (Safari: 0.7–2.4 ms;
// script-driven ones start at 47 ms).
const pendingRequestMillis = 20

// requestsAfterConfirmed: whether a waiting first request leaves only after
// acknowledging a server packet sent after the client's Finished (Safari's
// HANDSHAKE_DONE): newer than the client's first 1-RTT packet after the
// Finished acknowledged, so never in that packet (Safari on an iPhone sends
// it there). Not measured without a waiting request.
func requestsAfterConfirmed(done []*conn, e *collector) bool {
	var vs []bool
	for _, c := range done {
		if c.c.Resumed {
			continue
		}

		finished := int64(-1)
		first, newer := true, false
		base := int64(-1)

		for _, pk := range c.packets() {
			if pk.p.Type == quictrace.PacketHandshake && hasFrame(pk.p, quictrace.FrameCrypto) && finished < 0 {
				finished = pk.d.Micros
			}

			if pk.p.Type != quictrace.Packet1RTT || finished < 0 {
				continue
			}

			largest := int64(-1)
			request := false

			for _, f := range pk.p.Frames {
				switch {
				case f.Type == quictrace.FrameAck:
					largest = int64(f.Largest)
				case f.Type == quictrace.FrameStream && f.Stream != nil && *f.Stream%4 == 0:
					request = true
				}
			}

			if request {
				if pk.d.Micros-finished <= pendingRequestMillis*1000 {
					vs = append(vs, !first && (newer || largest > base))
				}

				break
			}

			if first {
				base, first = largest, false
			} else if largest > base {
				newer = true
			}
		}
	}

	return allSame(vs, done[0], "first request after the handshake is confirmed", e)
}

func allSame(vs []bool, c *conn, what string, e *collector) bool {
	if len(vs) == 0 {
		return false
	}

	for _, v := range vs[1:] {
		if v != vs[0] {
			e.add(c, "%s differs between connections: %v", what, vs)

			break
		}
	}

	return vs[0]
}

// qpackRules derives the encoder policy from the connections whose
// server allowed a dynamic table, and the Huffman rule from every string
// sent.
func qpackRules(done []*conn, e *collector) profile.QPACK {
	out := profile.QPACK{
		Huffman: huffman(done, e),
	}
	indexAll, newNames, used := true, true, false

	var firsts []bool

	for _, c := range done {
		var (
			inserts []quictrace.EncoderInstruction
			encoder uint64
		)

		for _, st := range c.c.H3.Streams {
			if st.Type != quictrace.StreamQPACKEncoder {
				continue
			}

			encoder = st.ID
			for _, in := range st.Encoder {
				if in.Op != quictrace.OpSetCapacity {
					inserts = append(inserts, in)
				}
			}
		}

		if len(inserts) == 0 {
			continue
		}

		used = true

		names := make([]string, 0, len(inserts))

		for _, in := range inserts {
			if in.Op != quictrace.OpInsertLiteral || slices.Contains(names, in.Name) {
				newNames = false
			}

			names = append(names, in.Name)
		}

		for _, q := range c.c.H3.Requests {
			for _, f := range q.Section.Fields {
				if f.Rep != quictrace.RepIndexed && f.Rep != quictrace.RepIndexedPostBase {
					indexAll = false
				}
			}
		}

		firsts = append(firsts, insertsFirst(c, encoder)...)
	}

	switch {
	case !used:
		return out
	case indexAll:
		out.Encoder = profile.QPACKIndexAll
	case newNames:
		out.Encoder = profile.QPACKNewNames
	default:
		e.add(done[0], "the dynamic table is used neither for every field nor for new names once")
	}

	out.InsertsFirst = allSame(firsts, done[0], "inserts before their request", e)

	return out
}

// insertsFirst reports, for every packet carrying both a request's first
// frame and encoder stream data, whether the encoder data comes first.
func insertsFirst(c *conn, encoder uint64) []bool {
	starts := map[uint64]bool{}

	var out []bool

	for _, d := range c.c.Datagrams {
		for _, p := range d.Packets {
			enc, req := -1, -1
			for fi, f := range p.Frames {
				if f.Type != quictrace.FrameStream || f.Stream == nil {
					continue
				}

				id := *f.Stream
				switch {
				case id == encoder && f.Offset > 0 && enc == -1:
					enc = fi
				case id%4 == 0 && !starts[id]:
					starts[id] = true

					if req == -1 {
						req = fi
					}
				}
			}

			if enc >= 0 && req >= 0 {
				out = append(out, enc < req)
			}
		}
	}

	return out
}

// huffman: always if every string is Huffman-coded, shorter if exactly
// those whose code is strictly shorter are.
func huffman(done []*conn, e *collector) profile.HuffmanRule {
	type str struct {
		s       string
		huffman bool
	}

	var all []str

	for _, c := range done {
		for _, q := range c.c.H3.Requests {
			for _, f := range q.Section.Fields {
				switch f.Rep {
				case quictrace.RepLiteral:
					all = append(all, str{f.Name, f.NameHuffman}, str{f.Value, f.ValueHuffman})
				case quictrace.RepLiteralRef, quictrace.RepLiteralPostBaseRef:
					all = append(all, str{f.Value, f.ValueHuffman})
				}
			}
		}

		for _, st := range c.c.H3.Streams {
			for _, in := range st.Encoder {
				switch in.Op {
				case quictrace.OpInsertLiteral:
					all = append(all, str{in.Name, in.NameHuffman}, str{in.Value, in.ValueHuffman})
				case quictrace.OpInsertNameRef:
					all = append(all, str{in.Value, in.ValueHuffman})
				}
			}
		}
	}

	always := true
	for _, s := range all {
		always = always && s.huffman
	}

	if always {
		return profile.HuffmanAlways
	}

	for _, s := range all {
		if shorter := hpack.HuffmanEncodeLength(s.s) < uint64(len(s.s)); s.huffman != shorter {
			e.add(done[0], "%q sent with Huffman %v: neither always nor only when shorter", s.s, s.huffman)

			break
		}
	}

	return profile.HuffmanShorter
}

// priorityUpdates are the PRIORITY_UPDATE frames of c's control stream, by
// request stream.
func priorityUpdates(c *conn) map[uint64]quictrace.H3Frame {
	updates := map[uint64]quictrace.H3Frame{}

	if cs := controlStream(c); cs != nil {
		for _, f := range cs.Frames {
			if f.Type == quictrace.FrameH3PriorityUpdateRequest && f.ID != nil {
				updates[*f.ID] = f
			}
		}
	}

	return updates
}

// priorityUpdateForm derives where PRIORITY_UPDATEs go and how their values
// are written: in every packet that starts a request with one and carries
// control stream data, that data follows the request's (after) or leads it;
// and every value whose header has a space after a comma drops it (compact)
// or keeps it.
func priorityUpdateForm(done []*conn, e *collector) (after, compact bool) {
	var follows, leads, drops, keeps int

	for _, c := range done {
		updates := priorityUpdates(c)
		if len(updates) == 0 {
			continue
		}

		stream := controlStream(c).ID
		started := map[uint64]bool{}

		for _, pk := range c.packets() {
			control, request := -1, -1

			for i, f := range pk.p.Frames {
				if f.Type != quictrace.FrameStream || f.Stream == nil {
					continue
				}

				if *f.Stream == stream {
					control = i
				} else if _, ok := updates[*f.Stream]; ok && !started[*f.Stream] {
					started[*f.Stream] = true
					request = i
				}
			}

			switch {
			case control < 0 || request < 0:
			case control > request:
				follows++
			default:
				leads++
			}
		}

		for _, q := range c.c.H3.Requests {
			u, ok := updates[q.Stream]
			value := priorityOf(q)

			switch {
			case !ok || !strings.Contains(value, ", "):
			case u.Priority == value:
				keeps++
			case u.Priority == strings.ReplaceAll(value, ", ", ","):
				drops++
			}
		}

		if follows > 0 && leads > 0 {
			e.add(c, "control stream data after the request in %d packets, before it in %d", follows, leads)

			break
		}

		if drops > 0 && keeps > 0 {
			e.add(c, "PRIORITY_UPDATE values without the header's space in %d requests, with it in %d", drops, keeps)

			break
		}
	}

	return follows > 0, drops > 0
}

// earlyRequest reports whether q's stream started in a 0-RTT packet of c.
func earlyRequest(c *conn, q quictrace.H3Request) bool {
	for _, pk := range c.packets() {
		if slices.ContainsFunc(pk.p.Frames, func(f quictrace.Frame) bool {
			return f.Type == quictrace.FrameStream && f.Stream != nil && *f.Stream == q.Stream
		}) {
			return pk.p.Type == quictrace.Packet0RTT
		}
	}

	return false
}

// priorityUpdateEarly is the one PRIORITY_UPDATE value every 0-RTT request
// without a priority header got, or "" if none got one.
func priorityUpdateEarly(done []*conn, e *collector) string {
	value, first := "", true

	for _, c := range done {
		updates := priorityUpdates(c)

		for _, q := range c.c.H3.Requests {
			if hasPriority(q) || !earlyRequest(c, q) {
				continue
			}

			got := updates[q.Stream].Priority
			if first {
				value, first = got, false
			}

			if got != value {
				e.add(c, "%s: PRIORITY_UPDATE %q for a 0-RTT request without a priority header, another's %q", q.Path, got, value)
			}
		}
	}

	return value
}

// priorityUpdate: each request with a priority header gets a matching
// PRIORITY_UPDATE in h's form (priorityUpdateForm, priorityUpdateEarly), no
// later than its HEADERS unless h's follow them, or sampleGaps pins
// "priorityUpdate <path>"; or no connection sends any; a connection that
// differs from most is pinned ("priorityUpdate"). A connection that sent
// neither a request with a priority header nor a PRIORITY_UPDATE measures
// nothing and is left out.
func priorityUpdate(s *captureSet, done []*conn, h *profile.HTTP3, e *collector) bool {
	var (
		vs    []bool
		conns []*conn
	)

	for _, c := range done {
		cs := controlStream(c)
		if cs == nil {
			e.add(c, "no control stream")

			continue
		}

		updates := priorityUpdates(c)
		if len(updates) == 0 {
			if !slices.ContainsFunc(c.c.H3.Requests, hasPriority) {
				continue
			}

			conns = append(conns, c)
			vs = append(vs, false)

			continue
		}

		conns = append(conns, c)

		vs = append(vs, true)

		matched := 0

		for _, q := range c.c.H3.Requests {
			value, ok := priorityOf(q), hasPriority(q)
			want := value

			if h.PriorityUpdateCompact {
				want = strings.ReplaceAll(value, ", ", ",")
			}

			u, has := updates[q.Stream]
			late := u.Millis > q.Millis && !h.PriorityUpdateAfterHeaders
			// The server reads the two streams side by side, so 1 ms is no order.
			ahead := u.Millis < q.Millis-1 && h.PriorityUpdateAfterHeaders

			switch {
			case !ok && has && earlyRequest(c, q):
				// priorityUpdateEarly checked its value.
				matched++
			case ok != has:
				e.add(c, "%s: priority header %v, PRIORITY_UPDATE %v", q.Path, ok, has)
			case ok && u.Priority == want && late && s.gap(c, "priorityUpdate "+q.Path):
				matched++
			case ok && u.Priority == want && late:
				e.addPin(c, "priorityUpdate "+q.Path, "%s: PRIORITY_UPDATE %q at %d ms for priority %q at %d ms", q.Path, u.Priority, u.Millis, value, q.Millis)
			case ok && (u.Priority != want || late || ahead):
				e.add(c, "%s: PRIORITY_UPDATE %q at %d ms for priority %q at %d ms", q.Path, u.Priority, u.Millis, value, q.Millis)
			case ok:
				matched++
			}
		}

		if matched != len(updates) {
			e.add(c, "%d PRIORITY_UPDATEs for %d requests with a priority", len(updates), matched)
		}
	}

	return majority(s, vs, conns, "priorityUpdate", e)
}

// priorityOf is q's priority header value, "" without one.
func priorityOf(q quictrace.H3Request) string {
	for _, f := range q.Section.Fields {
		if f.Name == "priority" {
			return f.Value
		}
	}

	return ""
}

// hasPriority reports whether q carried a priority header.
func hasPriority(q quictrace.H3Request) bool {
	return slices.ContainsFunc(q.Section.Fields, func(f quictrace.FieldLine) bool {
		return f.Name == "priority"
	})
}

// dataFrames derives how request bodies are framed: one DATA frame each,
// or frames of a cap after a first of its own size.
func dataFrames(done []*conn, e *collector) (first, most int) {
	type body struct {
		c      *conn
		path   string
		frames []int
	}

	var bodies []body

	for _, c := range done {
		for _, q := range c.c.H3.Requests {
			var frames []int
			for _, f := range q.Frames {
				if f.Type == quictrace.FrameH3Data {
					frames = append(frames, int(f.Length))
				}
			}

			if len(frames) > 0 {
				bodies = append(bodies, body{c, q.Path, frames})
			}
		}
	}

	for _, b := range bodies {
		if len(b.frames) > 1 {
			first = max(first, b.frames[0])
			for _, n := range b.frames[1:] {
				most = max(most, n)
			}
		}
	}

	if most == 0 {
		return 0, 0
	}

	for _, b := range bodies {
		total := 0
		for _, n := range b.frames {
			total += n
		}

		want := []int{min(total, first)}
		for left := total - want[0]; left > 0; left -= min(left, most) {
			want = append(want, min(left, most))
		}

		if !slices.Equal(b.frames, want) {
			e.add(b.c, "%s: DATA frames %v, not %v", b.path, b.frames, want)
		}
	}

	return first, most
}

// label is a request path's step label ("/h3/fetch1.so": "fetch1.so").
func label(path string) string {
	l, _ := strings.CutPrefix(path, "/h3/")
	return l
}
