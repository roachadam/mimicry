package server

import "slices"

// Planned is a scenario a refresh captures (cmd/refresh), with its number
// of samples.
type Planned struct {
	Scenario *Scenario
	Samples  int
}

// QuickScenarios are the fingerprint layer a quick refresh recaptures for
// every new browser version: hellos, SETTINGS and request headers per
// transport, and the client hints, whose full version moves with every
// release. Hellos get three samples (they vary per connection); other
// scenarios inherit captures through the profile's capturesFrom.
var QuickScenarios = []Planned{
	{
		Scenario: DefaultScenario,
		Samples:  3,
	},
	{
		Scenario: scenarioNamed("http1"),
		Samples:  1,
	},
	{
		Scenario: Kinds,
		Samples:  1,
	},
	{
		Scenario: KindsHTTP1,
		Samples:  1,
	},
	{
		Scenario: KindsPlain,
		Samples:  1,
	},
	{
		Scenario: WebSocket,
		Samples:  1,
	},
	{
		Scenario: WebSocketH2,
		Samples:  1,
	},
	{
		Scenario: H3Discovery,
		Samples:  3,
	},
	{
		Scenario: H3Page,
		Samples:  3,
	},
	{
		Scenario: HRR,
		Samples:  3,
	},
	{
		Scenario: ECH,
		Samples:  3,
	},
	{
		Scenario: ECHH3,
		Samples:  3,
	},
	{
		Scenario: ClientHints,
		Samples:  3,
	},
}

// TimedScenarios are the pages whose captures are read for milliseconds, or
// for how much a browser's reads kept up with a download, which a loaded
// machine changes: h3gen refused captures of each taken with eight browsers
// at once (2026-12-26). A refresh takes them after everything else, with
// the machine quiet.
var TimedScenarios = []string{
	"h3-blackhole",
	"h3-broken",
	"h3-discovery",
	"h3-download",
	"h3-early",
	"h3-lowered",
	"h3-lowered-data",
	"h3-lowered-stream-data",
	"h3-lowered-streams",
	"h3-streams-blocked",
	"h3-too-early",
	"slow-idle",
}

// FullScenarios are every scenario, three samples each: a full refresh,
// before a release or when a quick one shows a change beyond version
// strings. Replays (not in Scenarios) are the refresh tool's to add.
func FullScenarios() []Planned {
	out := make([]Planned, len(Scenarios))
	for i, sc := range Scenarios {
		out[i] = Planned{
			Scenario: sc,
			Samples:  3,
		}
	}

	return out
}

// IOSScenarios are what a refresh captures of Safari on an iPhone, three
// samples each (decision 0051): the fingerprint layer, the scenarios
// kindsgen and the rules are derived from, how uploads are cut into TLS
// records (http1-upload, h2-upload), the HPACK encoder's limits (the
// hpack-* scenarios, decision 0075), and the QUIC failure pair
// (h3-blackhole, h3-broken: the fallback, loss and keep-alive rules), from
// which the profile inherits every other scenario but those
// NotInheritedOnIOS keeps out. The direct scenarios come first, then the
// proxy ones, for which someone sets the iPhone's Wi-Fi proxy by hand.
func IOSScenarios() []Planned {
	names := []string{
		"page",
		"kinds",
		"kinds-http1",
		"kinds-plain",
		"range",
		"cookies",
		"cors",
		"cors-edge",
		"cors-edge-cookies",
		"redirects2",
		"redirects2-cookies",
		"headers-order",
		"http1",
		"http1-upload",
		"h2-upload",
		"hpack-limits",
		"hpack-limits-2048",
		"hpack-limits-3000",
		"hpack-limits-4095",
		"hpack-table-0",
		"hpack-table-65536",
		"hpack-evict",
		"h3-discovery",
		"h3-page",
		"resume",
		"websocket",
		"websocket-h2",
		"h3-blackhole",
		"h3-broken",
		"proxy-connect",
		"proxy-plain",
	}
	out := make([]Planned, len(names))

	for i, name := range names {
		out[i] = Planned{
			Scenario: scenarioNamed(name),
			Samples:  3,
		}
	}

	return out
}

// iosSafariOnly are the scenarios a refresh captures of Safari alone among an
// iPhone's browsers, which take them from it: they differ between macOS and
// iOS (27.2 on macOS reordered a plain-HTTP navigation's headers, 27.3.1 on
// iOS did not), not between WebKit's browsers there.
var iosSafariOnly = []string{
	"cookies-edge2",
	"nav-redirect-so",
	"nav-redirect-so-cookies",
	"nav-redirect-ss",
	"nav-redirect-ss-cookies",
	"nav-redirect-cs",
	"nav-redirect-cs-cookies",
	"nav-redirect-http",
	"nav-redirect-http-cookies",
	"set-cookie",
	"slow-idle",
	"urls",
}

// IOSSafariScenarios are IOSScenarios and those only Safari's captures hold
// (iosSafariOnly), three samples each, the proxy ones last.
func IOSSafariScenarios() []Planned {
	out := make([]Planned, 0, len(iosSafariOnly)+len(IOSScenarios()))
	for _, name := range iosSafariOnly {
		out = append(out, Planned{
			Scenario: scenarioNamed(name),
			Samples:  3,
		})
	}

	ios := IOSScenarios()
	i := slices.IndexFunc(ios, func(p Planned) bool {
		return p.Scenario.Proxy != ""
	})

	return slices.Insert(ios, i, out...)
}

// IOSQuickScenarios are the QuickScenarios an iPhone takes (those in
// IOSScenarios), none of them through a proxy: what a quick refresh
// recaptures where the browser has an older profile on iOS to inherit the
// other IOSScenarios from.
func IOSQuickScenarios() []Planned {
	ios := IOSScenarios()

	return slices.DeleteFunc(slices.Clone(QuickScenarios), func(q Planned) bool {
		return !slices.ContainsFunc(ios, func(p Planned) bool {
			return p.Scenario == q.Scenario
		})
	})
}

// scenarioNamed is ScenarioByName for a name Scenarios is known to hold.
func scenarioNamed(name string) *Scenario {
	sc, err := ScenarioByName(name)
	if err != nil {
		panic(err)
	}

	return sc
}
