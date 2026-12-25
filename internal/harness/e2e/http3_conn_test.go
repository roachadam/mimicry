package e2e

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/diff"
	"github.com/roachadam/mimicry/internal/harness/internal/quictrace"
	"github.com/roachadam/mimicry/profile"
)

// capturedConn is a QUIC connection of a browser's capture, with where it
// is and the profile that took it (the key of its h3Gaps).
type capturedConn struct {
	at     string
	source string
	c      *quictrace.Conn
}

// capturedConns are every QUIC connection of the h3 captures p is checked
// against, unforced and -h3-local-roots, failed handshakes included,
// rewritten to p's version where inherited.
func capturedConns(t *testing.T, p *profile.Spec) []capturedConn {
	t.Helper()

	var out []capturedConn
	for _, sc := range []string{"h3-discovery", "h3-page"} {
		for _, cond := range []string{"", ".local-roots"} {
			if path, _, _ := capturePath(t, p, sc, cond+".pagetrace.json.gz"); !exists(path) {
				continue
			}

			pages, err := loadPages(t, p, sc, cond+".pagetrace.json.gz")
			if err != nil {
				t.Fatal(err)
			}

			source := capture.Source(p, sc)
			for i, page := range pages {
				for j, c := range page.QUIC {
					out = append(out, capturedConn{
						at:     fmt.Sprintf("%s%s sample %d connection %d (%s)", sc, cond, i+1, j+1, c.Host),
						source: source,
						c:      c,
					})
				}
			}
		}
	}

	return out
}

// flightRefs are every QUIC connection of the profile's h3 captures, by
// whether it resumed: what the first flight is held to.
func flightRefs(t *testing.T, p *profile.Spec) map[bool][]*quictrace.Conn {
	t.Helper()

	out := map[bool][]*quictrace.Conn{}
	for _, c := range capturedConns(t, p) {
		out[c.c.Resumed] = append(out[c.c.Resumed], c.c)
	}

	return out
}

// compareQUICConn compares one of mimicry's QUIC connections with the
// browser's at the same place (refs), its first flight with flights, and
// holds it to the profile's rules.
func compareQUICConn(t *testing.T, p *profile.Spec, got *quictrace.Conn, refs, flights []*quictrace.Conn, skip func(string) bool) {
	t.Helper()

	for _, v := range quicRuleViolations(p, got, t.Logf) {
		t.Errorf("rule: %s", v)
	}

	if len(flights) == 0 {
		t.Errorf("the browser has no connection resumed %v", got.Resumed)
	} else {
		compareFeatures(t, "first flight", flightFeatures(got), mapConns(flights, flightFeatures), skip)
		compareFeatures(t, "transport parameters", paramFeatures(got), mapConns(flights, paramFeatures), skip)
		compareFeatures(t, "packets", packetFeatures(got), mapConns(flights, packetFeatures), skip)
		compareHello(t, p, got, flights)
	}

	compareFeatures(t, "connection", connFeatures(got), mapConns(refs, connFeatures), skip)

	if got.H3 == nil {
		if refs[0].H3 != nil {
			t.Error("no HTTP/3: the handshake did not complete")
		}

		return
	}

	var h3refs []*quictrace.Conn
	for _, r := range refs {
		if r.H3 != nil {
			h3refs = append(h3refs, r)
		}
	}

	compareFeatures(t, "HTTP/3", h3Features(got), mapConns(h3refs, h3Features), skip)
}

func mapConns(conns []*quictrace.Conn, f func(*quictrace.Conn) features) []features {
	out := make([]features, len(conns))
	for i, c := range conns {
		out[i] = f(c)
	}

	return out
}

// firstFlight is the client's datagrams before it heard from the server or
// its first PTO expired. A trace has no timers, so the PTO shows as the first
// probe, which brings nothing new (RFC 9002, 6.2.4): the flight ends at the
// first datagram with an ACK, with data already sent (sentData), or with only
// PINGs and PADDING. A loaded machine's late server leaves mimicry's probes
// out, as it would the browser's.
func firstFlight(c *quictrace.Conn) []quictrace.Datagram {
	var sent sentData
	for i := range c.Datagrams {
		d := &c.Datagrams[i]
		pings, fresh := false, false

		for pi := range d.Packets {
			pk := &d.Packets[pi]
			for fi := range pk.Frames {
				f := &pk.Frames[fi]
				switch {
				case f.Type == quictrace.FrameAck, sent.repeats(pk, f):
					return c.Datagrams[:i]
				case f.Type == quictrace.FramePing:
					pings = true
				case f.Type != quictrace.FramePadding:
					fresh = true
				}
			}
		}

		if pings && !fresh {
			return c.Datagrams[:i]
		}

		for pi := range d.Packets {
			sent.addPacket(&d.Packets[pi])
		}
	}

	return c.Datagrams
}

// sentData is what a client's frames carried so far, to tell data sent
// again (a probe's, or loss recovery's) from new: CRYPTO and STREAM bytes,
// by packet number space and stream, and NEW_CONNECTION_ID sequence
// numbers.
type sentData struct {
	spans []sentSpan
	ncids map[uint64]bool
}

// sentSpan is the bytes [start, end) of a CRYPTO frame's packet number
// space or of a STREAM frame's stream.
type sentSpan struct {
	space      string
	stream     uint64
	start, end uint64
}

// frameSpan is the bytes f carries in pk; false for a frame without.
func frameSpan(pk *quictrace.Packet, f *quictrace.Frame) (sentSpan, bool) {
	switch {
	case f.Type == quictrace.FrameCrypto:
		return sentSpan{space: pnSpace(pk.Type), start: f.Offset, end: f.Offset + f.Length}, true
	case f.Type == quictrace.FrameStream && f.Stream != nil:
		return sentSpan{stream: *f.Stream, start: f.Offset, end: f.Offset + f.Length}, true
	}

	return sentSpan{}, false
}

// repeats reports whether f, in pk, carries something already sent.
func (s *sentData) repeats(pk *quictrace.Packet, f *quictrace.Frame) bool {
	if f.Type == quictrace.FrameNewConnectionID {
		return s.ncids[f.Sequence]
	}

	x, ok := frameSpan(pk, f)

	return ok && slices.ContainsFunc(s.spans, func(y sentSpan) bool {
		return y.space == x.space && y.stream == x.stream && y.start < x.end && x.start < y.end
	})
}

// addPacket records what pk's frames carry.
func (s *sentData) addPacket(pk *quictrace.Packet) {
	for i := range pk.Frames {
		f := &pk.Frames[i]
		if f.Type == quictrace.FrameNewConnectionID {
			if s.ncids == nil {
				s.ncids = map[uint64]bool{}
			}

			s.ncids[f.Sequence] = true
		} else if x, ok := frameSpan(pk, f); ok {
			s.spans = append(s.spans, x)
		}
	}
}

// flightFeatures describe the datagrams of the first flight that carry
// Initial packets, and those packets' headers. Their packet numbers, DCID
// lengths and how the ClientHello is cut into them (with the byte a cut
// can leave unused, cryptoLeftover) are random per connection in some
// browsers: quicRuleViolations checks those.
func flightFeatures(c *quictrace.Conn) features {
	f := newFeatures()
	initials := 0
	dgrams := 0

	for _, d := range firstFlight(c) {
		types := make([]string, 0, len(d.Packets))
		hasInitial := false

		for _, pk := range d.Packets {
			types = append(types, pk.Type)
			hasInitial = hasInitial || pk.Type == quictrace.PacketInitial
		}

		if !hasInitial {
			continue
		}

		dp := fmt.Sprintf("datagram %d", dgrams+1)
		dgrams++

		f.num[dp+" size"] = d.Size
		f.cat[dp+" packets"] = strings.Join(types, "+")
		f.cat[dp+" trailing padding"] = strconv.FormatBool(d.Trailing > 0 && !cryptoLeftover(&d))

		for _, pk := range d.Packets {
			if pk.Type != quictrace.PacketInitial {
				continue
			}

			ip := fmt.Sprintf("Initial %d", initials+1)
			initials++
			// The low bits are the packet number's length.
			f.cat[ip+" first byte"] = fmt.Sprintf("0x%02x", pk.FirstByte&^0x03)
			if pk.SCIDLength != nil {
				f.cat[ip+" scid length"] = strconv.Itoa(*pk.SCIDLength)
			}

			// Whether a token is sent is the client's; its length is the
			// server's: quic-go's tokens carry its RTT estimate as an
			// ASN.1 integer, 89 or 90 B on loopback by the RTT measured.
			if pk.TokenLength != nil {
				f.cat[ip+" token"] = strconv.FormatBool(*pk.TokenLength > 0)
			}
		}
	}

	f.num["datagrams with Initials"] = dgrams

	return f
}

// paramFeatures describe the transport parameters: which, with what
// values, how many GREASE ones. Their order, GREASE lengths,
// version_information's order and initial_rtt's value are random per
// connection in some browsers: quicRuleViolations checks those.
func paramFeatures(c *quictrace.Conn) features {
	f := newFeatures()

	var ids []string

	grease := 0

	for _, tp := range c.TransportParameters {
		if tp.Grease {
			grease++
			continue
		}

		id := fmt.Sprintf("0x%x", tp.ID)

		ids = append(ids, id)

		v := tp.Hex

		switch {
		case tp.ID == uint64(profile.TPInitialRTT):
			v = "the cached RTT"
		case tp.Value != nil:
			v = strconv.FormatUint(*tp.Value, 10)
		case tp.Versions != nil:
			rest := slices.Clone(tp.Versions[1:])
			for i, ver := range rest {
				if n, err := strconv.ParseUint(ver, 16, 32); err == nil && profile.IsGREASEVersion(uint32(n)) {
					rest[i] = "G"
				}
			}

			slices.Sort(rest)

			v = tp.Versions[0] + " " + strings.Join(rest, ",")

		case tp.Name == "initial_source_connection_id":
			v = "length " + strconv.Itoa(tp.Length)
		}

		f.cat[id] = v
	}

	slices.Sort(ids)

	f.cat["set"] = strings.Join(ids, " ")
	f.num["GREASE parameters"] = grease

	return f
}

// packetFeatures describe the packets after the first flight: frame
// types sent at all and credit values. ACK delays and the spin bit are
// random per connection or timing, and so is whether PADDING is sent at
// all (where a datagram's padding goes): quicRuleViolations checks those.
// The first flight is flightFeatures', connFeatures' (0-RTT) and the
// rules': whether its Initials carry a PING at all is chance, none where
// the CRYPTO cuts use up a packet's padding (CryptoSplitShuffle), as in an
// Initial of Chrome's own (chrome-155-macos h3-discovery.local-roots
// sample 1, chrome-156-windows h3-early.local-roots sample 2). A probe in
// an Initial or Handshake packet, one bringing nothing new (only PING,
// PADDING and data already sent: RFC 9002, 6.2.4), is left out too: it
// says the server answered the handshake late, which on a loaded machine
// (or with the markup's hold, sendMarkup) is timing, as firstFlight leaves
// it out. 1-RTT ones count: a PING there is a keep-alive or a probe after
// the handshake, which the browser's samples show or not.
func packetFeatures(c *quictrace.Conn) features {
	f := newFeatures()
	types := map[string]bool{}
	flight := len(firstFlight(c))

	var sent sentData

	for di := range c.Datagrams {
		for pi := range c.Datagrams[di].Packets {
			pk := &c.Datagrams[di].Packets[pi]
			handshake := pk.Type == quictrace.PacketInitial || pk.Type == quictrace.PacketHandshake
			probe := di >= flight && handshake && !bringsNew(pk, &sent)

			sent.addPacket(pk)

			if di < flight || probe {
				continue
			}

			for _, fr := range pk.Frames {
				types[fr.Type] = true
				switch fr.Type {
				case quictrace.FrameMaxData, quictrace.FrameMaxStreamData, quictrace.FrameMaxStreams:
					// Credit: only values the browser sent.
					f.cat[fmt.Sprintf("sends %s %d", fr.Type, fr.Max)] = "yes"
				}
			}
		}
	}

	delete(types, quictrace.FramePadding)

	for typ := range types {
		f.cat["sends "+typ] = "yes"
	}

	return f
}

// bringsNew reports whether pk carries a frame other than PING and PADDING
// that sent has not seen.
func bringsNew(pk *quictrace.Packet, sent *sentData) bool {
	for fi := range pk.Frames {
		fr := &pk.Frames[fi]
		if fr.Type != quictrace.FramePing && fr.Type != quictrace.FramePadding && !sent.repeats(pk, fr) {
			return true
		}
	}

	return false
}

// connFeatures describe a connection against the browser's at its place:
// 0-RTT, its 0-RTT packets' frames, NEW_CONNECTION_IDs and how it ended.
// Data sent again counts once (sentData), and a 0-RTT probe with nothing new
// not at all.
func connFeatures(c *quictrace.Conn) features {
	f := newFeatures()

	f.cat["resumed"] = strconv.FormatBool(c.Resumed)
	f.cat["0-RTT"] = strconv.FormatBool(c.EarlyData)

	var early []string

	ncids := 0
	closes := "none"

	var sent sentData

	for di := range c.Datagrams {
		for pi := range c.Datagrams[di].Packets {
			pk := &c.Datagrams[di].Packets[pi]

			var frames []string

			fresh := len(pk.Frames) == 0

			for fi := range pk.Frames {
				fr := &pk.Frames[fi]
				repeat := sent.repeats(pk, fr)

				switch fr.Type {
				case quictrace.FrameNewConnectionID:
					if !repeat {
						ncids++
					}

				case quictrace.FrameConnectionClose:
					closes = fmt.Sprintf("0x%x frame 0x%x", derefCode(fr.ErrorCode), fr.FrameType)
				}

				fresh = fresh || !repeat && fr.Type != quictrace.FramePadding && fr.Type != quictrace.FramePing
				if pk.Type == quictrace.Packet0RTT && fr.Type != quictrace.FramePadding {
					s := fr.Type
					if fr.Stream != nil {
						s += fmt.Sprintf("(%d)", *fr.Stream)
					}

					frames = append(frames, s)
				}
			}

			sent.addPacket(pk)

			if pk.Type == quictrace.Packet0RTT && fresh {
				early = append(early, strings.Join(frames, " "))
			}
		}
	}

	f.cat["0-RTT packets"] = strings.Join(early, " | ")
	f.num["NEW_CONNECTION_IDs"] = ncids
	f.cat["client CONNECTION_CLOSE"] = closes

	if c.Close != nil {
		f.cat["ended by"] = c.Close.By
	}

	return f
}

func derefCode(c *uint64) uint64 {
	if c == nil {
		return 0
	}

	return *c
}

// compareHello compares the connection's ClientHello with the browser's
// (diff.Compare as the profile's QUIC hello orders extensions; the
// transport parameters are compared apart): it must have no differences
// from at least one of them, and reuse its X25519 key across key shares
// as theirs with both shares do (read from the hellos' bytes).
func compareHello(t *testing.T, p *profile.Spec, got *quictrace.Conn, flights []*quictrace.Conn) {
	t.Helper()

	if got.Hello == nil {
		t.Errorf("ClientHello not parsed: %s", got.HelloError)

		return
	}

	if reused, both := x25519Reuse(got.ClientHelloBytes()); both {
		for _, w := range flights {
			if r, wb := x25519Reuse(w.ClientHelloBytes()); wb && r != reused {
				t.Errorf("ClientHello reuses the X25519 key across key shares: %v, the browser's %v", reused, r)

				break
			}
		}
	}

	g := profile.Spec{
		TLS: helloWithoutParams(got.Hello, p),
	}

	var first []diff.Difference

	for _, w := range flights {
		if w.Hello == nil {
			continue
		}

		want := profile.Spec{
			TLS: helloWithoutParams(w.Hello, p),
		}
		d := diff.Compare(&want, &g)

		if len(d) == 0 {
			return
		}

		if first == nil {
			first = d
		}
	}

	for _, d := range first {
		t.Errorf("ClientHello: %s", d)
	}
}

// helloWithoutParams is h with quic_transport_parameters' body and GREASE
// ECH's cipher suite and payload length left out (picked per connection;
// quicRuleViolations holds them to the profile's), and the extension
// order the profile's QUIC hello has.
func helloWithoutParams(h *profile.TLS, p *profile.Spec) profile.TLS {
	out := *h

	out.Extensions = slices.Clone(h.Extensions)

	for i := range out.Extensions {
		e := &out.Extensions[i]
		switch {
		case e.Type == profile.ExtQUICTransportParameters:
			*e = profile.Extension{
				Type: profile.ExtQUICTransportParameters,
			}

		case e.ECH != nil:
			ech := *e.ECH

			ech.CipherSuites, ech.PayloadLengths = nil, nil
			e.ECH = &ech
		}
	}

	out.ExtensionOrder = p.TLS.QUIC.ExtensionOrder

	return out
}

// h3Features describe the HTTP/3 layer: unidirectional streams,
// SETTINGS, control stream frames, QPACK instructions, and per request
// its field lines, frames, PRIORITY_UPDATE and end.
func h3Features(c *quictrace.Conn) features {
	f := newFeatures()
	uni := make([]string, 0, len(c.H3.Streams))

	var control []string

	priority := map[uint64]string{}

	for _, s := range c.H3.Streams {
		uni = append(uni, fmt.Sprintf("%d:%s", s.ID, s.Name))
		switch s.Type {
		case quictrace.StreamControl:
			for _, fr := range s.Frames {
				name := fr.Name
				switch {
				case fr.Grease:
					name = "GREASE"
				case fr.Type == quictrace.FrameH3PriorityUpdateRequest:
					if fr.ID != nil {
						priority[*fr.ID] = fr.Priority
					}

					continue
				}

				control = append(control, name)

				var settings []string

				greaseSettings := 0

				for _, st := range fr.Settings {
					if st.Grease {
						greaseSettings++
						continue
					}

					settings = append(settings, fmt.Sprintf("0x%x=%d", st.ID, st.Value))
				}

				if fr.Type == quictrace.FrameH3Settings {
					f.cat["SETTINGS"] = strings.Join(settings, " ")
					f.cat["GREASE settings"] = strconv.Itoa(greaseSettings)
				}
			}

		case quictrace.StreamQPACKEncoder:
			var ins []string
			for _, in := range s.Encoder {
				ins = append(ins, normalisePort(fmt.Sprintf("%+v", in)))
			}

			f.cat["encoder stream"] = strings.Join(ins, "\n")

		case quictrace.StreamQPACKDecoder:
			var ins []string
			for _, in := range s.Decoder {
				ins = append(ins, fmt.Sprintf("%+v", in))
			}

			f.cat["decoder stream"] = strings.Join(ins, " ")
		}
	}

	f.cat["unidirectional streams"] = strings.Join(uni, " ")
	f.cat["control stream"] = strings.Join(control, " ")

	paths := make([]string, 0, len(c.H3.Requests))

	for _, r := range c.H3.Requests {
		paths = append(paths, r.Path)

		rp := r.Path + " "

		var lines, reps []string

		for _, fl := range r.Section.Fields {
			lines = append(lines, normalisePort(fl.Name+": "+fl.Value))
			reps = append(reps, normalisePort(fmt.Sprintf("%s static=%v index=%d %s: %s", fl.Rep, fl.Static, fl.Index, fl.Name, fl.Value)))
		}

		f.cat[rp+"header list"] = strings.Join(lines, "\n")
		f.cat[rp+"field lines"] = strings.Join(reps, "\n")
		f.cat[rp+"section prefix"] = fmt.Sprintf("ric=%d sign=%v delta=%d", r.Section.RequiredInsertCount, r.Section.Sign, r.Section.DeltaBase)

		var frames []string

		for _, fr := range r.Frames {
			s := fr.Name
			if fr.Type == quictrace.FrameH3Data {
				s += fmt.Sprintf("(%d)", fr.Length)
			}

			frames = append(frames, s)
		}

		f.cat[rp+"frames"] = strings.Join(frames, " ")
		f.cat[rp+"PRIORITY_UPDATE"] = priority[r.Stream]
		f.cat[rp+"end"] = r.End
	}

	f.cat["requests"] = strings.Join(paths, " ")

	return f
}
