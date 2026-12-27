package e2e

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/server"
	"github.com/roachadam/mimicry/internal/harness/internal/testprofiles"
)

// mimicry answers a server asking for a client certificate as the browser
// does, on the resume page of each client-certificate scenario (TLS 1.3
// and TLS 1.2-only servers, an EC P-256 and an RSA-2048 identity), given
// the run's identity through Config.GetClientCertificate: every connection
// that carried requests is one the browser made (TLS version, resumed or
// not, its flight, the certificates it sent, the leaf alone, and its
// CertificateVerify scheme); per host, as many such connections, offering
// a session, resumed and sending the certificate, as one browser sample;
// and in every sample as many connections per host dropped at the
// CertificateRequest, with nothing sent and the same end on the server's
// side, before the first that answered (tls.clientAuth.restart). Chrome's
// preconnect (clientCertPreconnects) and Firefox's speculative connections
// (clientCertSpeculative) are left out of the browser's samples.
func TestClientCertMatchesBrowser(t *testing.T) {
	for _, name := range testProfiles(t) {
		for _, sc := range clientCertScenarios() {
			t.Run(name+"/"+sc.Name, func(t *testing.T) {
				p, err := loadProfile(name)
				if err != nil {
					t.Fatal(err)
				}

				path, file, _ := capturePath(t, p, sc.Name, ".clientauth.json")
				skipIfMissing(t, path, file)

				want, err := capture.LoadClientAuth(path)
				if err != nil {
					t.Fatal(err)
				}

				got := runResumeCapture(t, p, sc).ClientAuth
				checkClientAuth(t, capture.Source(p, sc.Name), sc.Name, want, got)
			})
		}
	}
}

// clientCertScenarios are the scenarios whose server asks for a client
// certificate.
func clientCertScenarios() []*server.Scenario {
	return slices.DeleteFunc(slices.Clone(server.Scenarios), func(sc *server.Scenario) bool {
		return sc.ClientCert() == ""
	})
}

// clientCertPreconnects are the hosts, by the profile that took the
// capture, where every sample dropped one more connection at the
// CertificateRequest than mimicry: Chrome's preconnect to the page's host,
// which mimicry does not make (decision 0023, amendment 2026-10-30), met
// the CertificateRequest before Chrome had chosen its certificate. Edge
// makes none.
var clientCertPreconnects = map[string][]string{
	"chrome-156-macos": {
		"www.kinds-a.test",
	},
	"chrome-156-windows": {
		"www.kinds-a.test",
	},
	"chrome-157-linux": {
		"www.kinds-a.test",
	},
}

// clientCertSpeculative are the browsers, by the profile that took the
// capture, that open connections no request goes on, some dropped at the
// CertificateRequest and some answering it with an empty Certificate, in
// no pattern across samples: Firefox's speculative connections, which
// mimicry does not make (profiles/evidence/gaps.md). They are left
// out of the browser's samples.
var clientCertSpeculative = map[string]bool{
	"firefox-158-linux":   true,
	"firefox-159-macos":   true,
	"firefox-159-windows": true,
	"firefox-159-linux":   true,
	"firefox-162-linux":   true,
}

// clientCertH1Resumes are the captures, "<source>/<scenario>", whose every
// sample resumed another number of h1.kinds-a.test's five HTTP/1.1
// connections than mimicry: how many of those parallel connections open
// before the first one's session ticket arrives is timing, which no
// profile field holds. The host's offering, resumed and
// certificate-sending counts are left out of the comparison; its
// connections, each resumed or sending the certificate, are not.
var clientCertH1Resumes = map[string]string{
	"brave-157-windows/client-cert-ec": "Brave on Windows resumed 3 of its 5 HTTP/1.1 connections to h1.kinds-a.test in 3 of 3 samples (client-cert-rsa: 2 samples of 3, the third 2 as mimicry; macOS 2 in 6 of 6; Edge on Windows 3 in 1 of 6): whichever opened after the first one's ticket came resumed",
}

// withoutH1Resumes is clientAuthCounts' s with h1.kinds-a.test's
// offering, resumed and certificate-sending counts left out, but whether
// every connection either resumed or sent the certificate
// (clientCertH1Resumes).
func withoutH1Resumes(s string) string {
	hosts := strings.Split(s, ", ")
	for i, h := range hosts {
		if rest, ok := strings.CutPrefix(h, "h1.kinds-a.test "); ok {
			n := strings.Split(rest, "/")
			if len(n) != 4 {
				continue
			}

			resumed, err1 := strconv.Atoi(n[2])
			sent, err2 := strconv.Atoi(n[3])

			if err1 == nil && err2 == nil {
				hosts[i] = "h1.kinds-a.test " + n[0] + " (" + strconv.Itoa(resumed+sent) + " resumed or sending)"
			}
		}
	}

	return strings.Join(hosts, ", ")
}

// checkClientAuth compares got, mimicry's handshakes on a
// client-certificate scenario's page, with want, the browser's samples of
// scenario captured by source.
func checkClientAuth(t *testing.T, source, scenario string, want [][]capture.ClientAuth, got []capture.ClientAuth) {
	t.Helper()

	browserConns := map[string]bool{}
	browserEnds := map[string]bool{}
	samples := make([]string, len(want))

	for i, sample := range want {
		for _, c := range sample {
			switch {
			case len(c.Requests) > 0:
				browserConns[clientAuthConn(c)] = true
			case len(c.Flight) == 0:
				browserEnds[c.Error] = true
			}
		}

		samples[i] = clientAuthCounts(sample)
	}

	for i, c := range got {
		switch {
		case len(c.Requests) > 0:
			if d := clientAuthConn(c); !browserConns[d] {
				t.Errorf("connection %d (%s) is %s; the browser's are %q", i+1, c.Host, d, slices.Sorted(maps.Keys(browserConns)))
			}

		case len(c.Flight) == 0:
			if !browserEnds[c.Error] {
				t.Errorf("connection %d (%s), dropped at the CertificateRequest, ended as %q; the browser's %q", i+1, c.Host, c.Error, slices.Sorted(maps.Keys(browserEnds)))
			}

		default:
			t.Errorf("connection %d (%s) answered the CertificateRequest (%s) and carried no request", i+1, c.Host, strings.Join(c.Flight, ", "))
		}
	}

	if g := clientAuthCounts(got); !slices.Contains(samples, g) {
		why, pinned := clientCertH1Resumes[gapScenario(clientCertH1Resumes, source, scenario)]
		if pinned && slices.ContainsFunc(samples, func(s string) bool {
			return withoutH1Resumes(s) == withoutH1Resumes(g)
		}) {
			t.Logf("known gap: connections per host %s: %s", g, why)
		} else {
			t.Errorf("connections per host (carrying requests/offering a session/resumed/sending the certificate):\n got %s\nwant one of %q", g, samples)
		}
	}

	gotDrops, gotLate := clientAuthDrops(got)
	if gotLate > 0 {
		t.Errorf("%d connections dropped at the CertificateRequest after their host's first that carried requests; only the first may be", gotLate)
	}

	if clientCertSpeculative[gapSource(clientCertSpeculative, source)] {
		if len(gotDrops) > 0 {
			t.Errorf("connections dropped at the CertificateRequest %v; the browser drops none it needs (its others are speculative)", gotDrops)
		}

		if !slices.ContainsFunc(want, func(sample []capture.ClientAuth) bool {
			return slices.ContainsFunc(sample, func(c capture.ClientAuth) bool {
				return len(c.Requests) == 0
			})
		}) {
			t.Error("known gap no longer appears: the browser opened no speculative connection")
		}

		return
	}

	for i, sample := range want {
		drops, late := clientAuthDrops(sample)
		if late > 0 {
			t.Errorf("sample %d dropped %d connections at the CertificateRequest after their host's first that carried requests, which mimicry never does", i+1, late)
		}

		for _, host := range clientCertPreconnects[gapSource(clientCertPreconnects, source)] {
			if drops[host] != gotDrops[host]+1 {
				t.Errorf("sample %d: %d connections to %s dropped at the CertificateRequest, mimicry's %d: the known gap (Chrome's preconnect, one more) no longer appears", i+1, drops[host], host, gotDrops[host])
			}

			drops[host]--
		}

		maps.DeleteFunc(drops, func(_ string, n int) bool {
			return n == 0
		})

		if !maps.Equal(drops, gotDrops) {
			t.Errorf("connections dropped at the CertificateRequest per host: got %v, sample %d's %v", gotDrops, i+1, drops)
		}

		if slices.ContainsFunc(sample, func(c capture.ClientAuth) bool {
			return len(c.Requests) == 0 && len(c.Flight) > 0
		}) {
			t.Errorf("sample %d answered a CertificateRequest on a connection that carried no request, which only clientCertSpeculative's browsers do", i+1)
		}
	}
}

// clientAuthConn describes a connection that carried requests as compared:
// its TLS version, whether it resumed, its flight, the certificates sent
// and the CertificateVerify scheme.
func clientAuthConn(c capture.ClientAuth) string {
	certs := make([]string, len(c.Certificates))
	for i, cert := range c.Certificates {
		certs[i] = fmt.Sprintf("%s from %s (%s, CA %v, %d bytes of extensions)", cert.Subject, cert.Issuer, cert.Key, cert.CA, cert.Extensions)
	}

	return fmt.Sprintf("TLS %s, resumed %v, flight [%s], certificates [%s], CertificateVerify %s", c.Version, c.Resumed, strings.Join(c.Flight, " "), strings.Join(certs, "; "), c.CertificateVerify)
}

// clientAuthCounts summarizes the connections of conns that carried
// requests, per host in the order hosts first appear: how many, how many
// offered a session to resume, resumed and sent the certificate.
func clientAuthCounts(conns []capture.ClientAuth) string {
	type counts struct {
		used, offered, resumed, certified int
	}

	var hosts []string

	per := map[string]*counts{}

	for _, c := range slices.SortedStableFunc(slices.Values(conns), func(a, b capture.ClientAuth) int {
		return cmp.Compare(a.Millis, b.Millis)
	}) {
		if len(c.Requests) == 0 {
			continue
		}

		n := per[c.Host]
		if n == nil {
			n = &counts{}
			per[c.Host] = n
			hosts = append(hosts, c.Host)
		}

		n.used++

		if c.PSKIdentities > 0 || c.Ticket {
			n.offered++
		}

		if c.Resumed {
			n.resumed++
		}

		if len(c.Certificates) > 0 {
			n.certified++
		}
	}

	parts := make([]string, len(hosts))
	for i, h := range hosts {
		n := per[h]

		parts[i] = fmt.Sprintf("%s %d/%d/%d/%d", h, n.used, n.offered, n.resumed, n.certified)
	}

	return strings.Join(parts, ", ")
}

// clientAuthDrops counts, per host, the connections of conns that sent
// nothing after the server's CertificateRequest and carried no request,
// before the host's first connection that carried requests; late counts
// those after it.
func clientAuthDrops(conns []capture.ClientAuth) (before map[string]int, late int) {
	before = map[string]int{}

	used := map[string]bool{}

	for _, c := range slices.SortedStableFunc(slices.Values(conns), func(a, b capture.ClientAuth) int {
		return cmp.Compare(a.Millis, b.Millis)
	}) {
		switch {
		case len(c.Requests) > 0:
			used[c.Host] = true
		case c.Request == nil || len(c.Flight) > 0:
		case used[c.Host]:
			late++
		default:
			before[c.Host]++
		}
	}

	return before, late
}

// clientCertMissing are the profiles with no client-certificate capture,
// and why: missingCaptures holds an entry for each of their scenarios.
// Without one a profile has no tls.clientAuth, and a client certificate is
// ErrNotMeasured (the root package's TestClientCertificate).
var clientCertMissing = map[string]string{
	"chrome-155-macos":          "the client-certificate scenarios came after Chrome 155, no longer installable as branded Chrome",
	"firefox-158-macos":         "the client-certificate scenarios were captured with Firefox 159 only (2026-11-08)",
	"firefox-158-windows":       "the client-certificate scenarios were captured with Firefox 159 only (2026-11-08)",
	"safari-26-macos":           "Safari takes no client-certificate scenario (server.Scenario.UnsupportedBy)",
	"safari-27-macos":           "Safari takes no client-certificate scenario (server.Scenario.UnsupportedBy)",
	testprofiles.InheritingName: "chrome-155-macos, whose captures it inherits, has none",
}

// withClientCertMissing adds to missing an entry for each
// client-certificate scenario of each profile in clientCertMissing.
func withClientCertMissing(missing map[string]string) map[string]string {
	for name, why := range clientCertMissing {
		for _, sc := range clientCertScenarios() {
			missing[name+"."+sc.Name+".clientauth.json"] = why
		}
	}

	return missing
}
