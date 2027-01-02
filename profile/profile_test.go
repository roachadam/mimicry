package profile

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func readValid(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func parseValid(t *testing.T) *Spec {
	t.Helper()

	p, err := Parse(readValid(t))
	if err != nil {
		t.Fatal(err)
	}

	return p.Spec()
}

func TestParseRejects(t *testing.T) {
	valid := string(readValid(t))
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{
			name: "unknown field",
			in:   strings.Replace(valid, `"platform"`, `"os"`, 1),
			want: `unknown object member name "os"`,
		},
		{
			name: "miscased key",
			in:   strings.Replace(valid, `"extensionOrder"`, `"ExtensionOrder"`, 1),
			want: `unknown object member name "ExtensionOrder"`,
		},
		{
			name: "repeated key",
			in:   strings.Replace(valid, `"name": "example-chrome-like",`, `"name": "example-chrome-like", "name": "other",`, 1),
			want: `duplicate object member name "name"`,
		},
		{
			name: "key repeated in a map",
			in: strings.Replace(valid, `"sizeUpdates": "on_change"
    }`, `"sizeUpdates": "on_change",
      "neverIndexBelow": {
        "cookie": 20,
        "cookie": 21
      }
    }`, 1),
			want: `duplicate object member name "cookie"`,
		},
		{
			name: "trailing data",
			in:   valid + "{}",
			want: "after top-level value",
		},
		{
			name: "byte out of range",
			in: strings.Replace(valid, `"compressionMethods": [
      0
    ]`, `"compressionMethods": [
      256
    ]`, 1),
			want: "does not fit in a byte",
		},
		{
			name: "bad hex",
			in:   strings.Replace(valid, `"data": "0100000000"`, `"data": "01x"`, 1),
			want: "invalid hex",
		},
		{
			name: "invalid profile",
			in:   strings.Replace(valid, `"name": "example-chrome-like"`, `"name": ""`, 1),
			want: "name: is required",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.in == valid {
				t.Fatal("test input was not modified; the replacement target is missing")
			}

			_, err := Parse([]byte(tc.in))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func extIndex(t *testing.T, p *Spec, typ Code) int {
	t.Helper()

	for i := range p.TLS.Extensions {
		if p.TLS.Extensions[i].Type == typ {
			return i
		}
	}

	t.Fatalf("extension %s not in test profile", typ)

	return -1
}

func TestValidate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(t *testing.T, p *Spec)
		path   string
		want   string
	}{
		{
			name: "captures inherited from itself",
			mutate: func(_ *testing.T, p *Spec) {
				p.CapturesFrom = map[string]string{
					"cookies": p.Name,
				}
			},
			path: "capturesFrom.cookies",
			want: "names the profile itself",
		},
		{
			name: "captures inherited from another browser",
			mutate: func(_ *testing.T, p *Spec) {
				p.CapturesFrom = map[string]string{
					"cookies": "firefox-158-test",
				}
			},
			path: "capturesFrom.cookies",
			want: "is not a chrome profile: captures are inherited only from the same browser",
		},
		{
			name: "captures inherited for a malformed scenario",
			mutate: func(_ *testing.T, p *Spec) {
				p.CapturesFrom = map[string]string{
					"Cookies": "chrome-155-test",
				}
			},
			path: "capturesFrom.Cookies",
			want: "must be a capture scenario's name",
		},
		{
			name: "no cipher suites",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.CipherSuites = nil
			},
			path: "tls.cipherSuites",
			want: "is required",
		},
		{
			name: "unknown extension order",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.ExtensionOrder = "random"
			},
			path: "tls.extensionOrder",
			want: `must be "fixed" or "shuffled"`,
		},
		{
			name: "repeated key share group",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				ks := &p.TLS.Extensions[extIndex(t, p, ExtKeyShare)]

				ks.KeyShares = append(ks.KeyShares, 0x001d)
			},
			path: "tls.extensions[11].keyShares",
			want: "repeats 0x001d",
		},
		{
			name: "repeated extension",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Extensions = append(p.TLS.Extensions, Extension{
					Type: 0x0017,
				})
			},
			path: "tls.extensions[19]",
			want: "duplicates extension 0x0017",
		},
		{
			name: "pre_shared_key not last",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Extensions = append([]Extension{
					{
						Type: ExtPreSharedKey,
					},
				}, p.TLS.Extensions...)
			},
			path: "tls.extensions[0]",
			want: "must be the last extension",
		},
		{
			name: "payload on a generated extension",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtServerName)].Data = Bytes{
					0x00,
				}
			},
			path: "tls.extensions[1]",
			want: "generated per connection; remove data",
		},
		{
			name: "typed extension without its field",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtSupportedVersions)].Versions = nil
			},
			path: "tls.extensions[13]",
			want: "needs versions",
		},
		{
			name: "helloRetry without a cookie rule",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.HelloRetry = &HelloRetry{}
			},
			path: "tls.helloRetry",
			want: "needs exactly one of cookieAfter and cookieShuffled",
		},
		{
			name: "helloRetry cookie slot in a shuffled order",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				after := ExtSignatureAlgorithms

				p.TLS.ExtensionOrder = ExtensionOrderShuffled
				p.TLS.HelloRetry = &HelloRetry{
					CookieAfter: &after,
				}
			},
			path: "tls.helloRetry.cookieAfter",
			want: "needs a fixed extension order",
		},
		{
			name: "clientAuth with PKCS#1 in TLS 1.3",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.ClientAuth = &ClientAuth{
					TLS13: []Code{
						0x0401,
					},
				}
			},
			path: "tls.clientAuth.tls13",
			want: "signature scheme 0x0401 is RSA PKCS#1, which TLS 1.3 forbids in CertificateVerify",
		},
		{
			name: "clientAuth with two schemes for one key type",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.ClientAuth = &ClientAuth{
					TLS12: []Code{
						0x0401,
						0x0804,
					},
				}
			},
			path: "tls.clientAuth.tls12",
			want: "two signature schemes for RSA keys",
		},
		{
			name: "clientAuth with a scheme no client signs with",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.ClientAuth = &ClientAuth{
					TLS12: []Code{
						0x0201,
					},
				}
			},
			path: "tls.clientAuth.tls12",
			want: "signature scheme 0x0201 is not one a client signs with",
		},
		{
			name: "clientAuth without a scheme",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.ClientAuth = &ClientAuth{}
			},
			path: "tls.clientAuth",
			want: "measures no signature scheme; leave it out instead",
		},
		{
			name: "clientAuth resuming without resumption",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = nil
				p.TLS.ClientAuth = &ClientAuth{
					TLS13: []Code{
						0x0403,
					},
					Resume: true,
				}
			},
			path: "tls.clientAuth.resume",
			want: "needs tls.resumption: a profile that never resumes cannot resume a session with a client certificate",
		},
		{
			name: "typed extension with the wrong field",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtALPN)].ALPS = []string{
					"h2",
				}
			},
			path: "tls.extensions[7]",
			want: "takes alpn, not alps",
		},
		{
			name: "typed field on a data extension",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, 0x0005)].Groups = []Code{
					0x001d,
				}
			},
			path: "tls.extensions[8]",
			want: "takes data, not groups",
		},
		{
			name: "key share outside supported_groups",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				ks := &p.TLS.Extensions[extIndex(t, p, ExtKeyShare)]

				ks.KeyShares = append(ks.KeyShares, 0x0019)
			},
			path: "tls.extensions.key_share",
			want: "group 0x0019 is not in supported_groups",
		},
		{
			name: "legacyVersion other than TLS 1.2's",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.LegacyVersion = 0x0301
			},
			path: "tls.legacyVersion",
			want: "must be 0x0303",
		},
		{
			name: "no legacyVersion",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.LegacyVersion = 0
			},
			path: "tls.legacyVersion",
			want: "must be 0x0303",
		},
		{
			name: "record version other than TLS 1.0's",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.RecordVersion = 0x0303
			},
			path: "tls.recordVersion",
			want: "must be 0x0301",
		},
		{
			name: "no record version",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.RecordVersion = 0
			},
			path: "tls.recordVersion",
			want: "must be 0x0301",
		},
		{
			name: "session ID uTLS does not send",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.SessionIDLength = 0
			},
			path: "tls.sessionIdLength",
			want: "must be 32",
		},
		{
			name: "key share without lengths",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtKeyShare)].KeyShareLengths = nil
			},
			path: "tls.extensions[11]",
			want: "needs keyShareLengths",
		},
		{
			name: "fewer key share lengths than key shares",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				ks := &p.TLS.Extensions[extIndex(t, p, ExtKeyShare)]

				ks.KeyShareLengths = ks.KeyShareLengths[:2]
			},
			path: "tls.extensions[11].keyShareLengths",
			want: "has 2 lengths for 3 key shares",
		},
		{
			name: "key share length not its group's",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtKeyShare)].KeyShareLengths[2] = 33
			},
			path: "tls.extensions[11].keyShareLengths[2]",
			want: "group 0x001d's key is 32 bytes, not 33",
		},
		{
			name: "empty GREASE key share",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtKeyShare)].KeyShareLengths[0] = 0
			},
			path: "tls.extensions[11].keyShareLengths[0]",
			want: "needs at least one byte",
		},
		{
			name: "key share for a group without key generation",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtSupportedGroups)].Groups = append(p.TLS.Extensions[extIndex(t, p, ExtSupportedGroups)].Groups, 0x0100)

				ks := &p.TLS.Extensions[extIndex(t, p, ExtKeyShare)]

				ks.KeyShares = append(ks.KeyShares, 0x0100)
				ks.KeyShareLengths = append(ks.KeyShareLengths, 256)
			},
			path: "tls.extensions[11].keyShareLengths[3]",
			want: "cannot generate a key for group 0x0100",
		},
		{
			name: "ECH without its shape",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH = nil
			},
			path: "tls.extensions[16]",
			want: "needs ech",
		},
		{
			name: "ECH shape on another extension",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtALPN)].ECH = p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH
			},
			path: "tls.extensions[7]",
			want: "takes alpn, not ech",
		},
		{
			name: "ECH without cipher suites",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.CipherSuites = nil
			},
			path: "tls.extensions[16].ech.cipherSuites",
			want: "is required",
		},
		{
			name: "ECH AEAD uTLS cannot name",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.CipherSuites[0].AEAD = 0xffff
			},
			path: "tls.extensions[16].ech.cipherSuites[0]",
			want: "AEAD 0xffff is not an HPKE AEAD",
		},
		{
			name: "ECH KDF uTLS cannot name",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.CipherSuites[0].KDF = 0
			},
			path: "tls.extensions[16].ech.cipherSuites[0]",
			want: "KDF 0x0000 is not an HPKE KDF",
		},
		{
			name: "ECH cipher suites out of order",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				ech := p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH

				ech.CipherSuites = []HPKESuite{
					{
						KDF:  1,
						AEAD: 3,
					},
					{
						KDF:  1,
						AEAD: 1,
					},
				}
			},
			path: "tls.extensions[16].ech.cipherSuites[1]",
			want: "sorted and unique",
		},
		{
			name: "ECH encapsulated key not X25519's",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.EncLength = 65
			},
			path: "tls.extensions[16].ech.encLength",
			want: "must be 32",
		},
		{
			name: "ECH without payload lengths",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.PayloadLengths = nil
			},
			path: "tls.extensions[16].ech.payloadLengths",
			want: "is required",
		},
		{
			name: "ECH payload no longer than the tag",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.PayloadLengths[0] = 16
			},
			path: "tls.extensions[16].ech.payloadLengths[0]",
			want: "no longer than the 16-byte AEAD tag",
		},
		{
			name: "ECH payload lengths repeated",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtEncryptedClientHello)].ECH.PayloadLengths[1] = 176
			},
			path: "tls.extensions[16].ech.payloadLengths[1]",
			want: "sorted and unique",
		},
		{
			name: "h2 offered without http2",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2 = nil
			},
			path: "http2",
			want: "ALPN offers h2",
		},
		{
			name: "repeated setting",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Settings = append(p.HTTP2.Settings, Setting{
					ID:    1,
					Value: 4096,
				})
			},
			path: "http2.settings[4]",
			want: "repeats setting 1",
		},
		{
			name: "window update too large",
			mutate: func(_ *testing.T, p *Spec) {
				// With the initial 65535, one past the largest window.
				p.HTTP2.WindowUpdate = 1<<31 - 65535
			},
			path: "http2.windowUpdate",
			want: "exceeds",
		},
		{
			name: "priority on itself",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Priorities = []Priority{
					{
						StreamID:  3,
						DependsOn: 3,
					},
				}
			},
			path: "http2.priorities[0]",
			want: "cannot depend on itself",
		},
		{
			name: "incomplete pseudo-header order",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.PseudoHeaderOrder = p.HTTP2.PseudoHeaderOrder[:3]
			},
			path: "http2.pseudoHeaderOrder",
			want: "exactly once",
		},
		{
			name: "even first stream ID",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.FirstStreamID = 2
			},
			path: "http2.firstStreamId",
			want: "odd stream ID",
		},
		{
			name: "unknown GOAWAY reply code",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.GoAwayReply = "NO_ERR"
			},
			path: "http2.goawayReply",
			want: "RFC 9113 error code name",
		},
		{
			name: "chained priorities without a priority",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.ChainPriorities = true
				p.HTTP2.HeadersPriority = nil
			},
			path: "http2.chainPriorities",
			want: "needs headersPriority",
		},
		{
			name: "opening records out of order",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.OpeningRecords = [][]string{
					{
						OpeningSettings,
						OpeningPreface,
					},
				}
			},
			path: "http2.openingRecords",
			want: "in order",
		},
		{
			name: "request frames split across records",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.StreamWindowUpdate = 1

				o := p.HTTP2.Opening()

				p.HTTP2.OpeningRecords = [][]string{
					o[:len(o)-1],
					o[len(o)-1:],
				}
			},
			path: "http2.openingRecords",
			want: "last record",
		},
		{
			name: "update threshold beyond any window",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.ConnectionUpdateThreshold = 1 << 31
			},
			path: "http2.connectionUpdateThreshold",
			want: "maximum window",
		},
		{
			name: "unknown HPACK name match",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = &HPACK{
					NameMatch: "lowest",
					Huffman:   HuffmanShorter,
				}
			},
			path: "http2.hpack.nameMatch",
			want: `must be "static_first" or "highest_index"`,
		},
		{
			name: "header both without indexing and never indexed",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = &HPACK{
					WithoutIndexing: []string{
						"cookie",
					},
					NeverIndexed: []string{
						"cookie",
					},
					NameMatch: NameMatchStaticFirst,
					Huffman:   HuffmanShorter,
				}
			},
			path: "http2.hpack.withoutIndexing[0]",
			want: "also in neverIndexed",
		},
		{
			name: "non-positive never-index length",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = &HPACK{
					NeverIndexBelow: map[string]int{
						"cookie": 0,
					},
					NameMatch:   NameMatchStaticFirst,
					Huffman:     HuffmanShorter,
					SizeUpdates: SizeUpdatesOnChange,
				}
			},
			path: "http2.hpack.neverIndexBelow[cookie]",
			want: "positive length",
		},
		{
			name: "index limit above the table",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = &HPACK{
					IndexLimitPercent: 101,
					NameMatch:         NameMatchStaticFirst,
					Huffman:           HuffmanShorter,
					SizeUpdates:       SizeUpdatesOnChange,
				}
			},
			path: "http2.hpack.indexLimitPercent",
			want: "at most 100",
		},
		{
			name: "header frame too small for a block",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.MaxHeaderFrame = 5
			},
			path: "http2.maxHeaderFrame",
			want: "no room for a header block",
		},
		{
			name: "unknown size update rule",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = &HPACK{
					NameMatch:   NameMatchStaticFirst,
					Huffman:     HuffmanShorter,
					SizeUpdates: "sometimes",
				}
			},
			path: "http2.hpack.sizeUpdates",
			want: `must be "on_change" or "always"`,
		},
		{
			name: "unknown third-party policy",
			mutate: func(_ *testing.T, p *Spec) {
				p.Cookies = DefaultCookies()
				p.Cookies.ThirdParty = "block_all"
			},
			path: "cookies.thirdParty",
			want: "must be one of",
		},
		{
			name: "Lax exception without Lax by default",
			mutate: func(_ *testing.T, p *Spec) {
				p.Cookies = DefaultCookies()
				p.Cookies.UnsetSameSite = SameSiteNone
				p.Cookies.LaxAllowsUnsafeSeconds = 120
			},
			path: "cookies.laxAllowsUnsafeSeconds",
			want: "applies only when",
		},
		{
			name: "HTTP/1.1 header repeated in another case",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
						{
							Name:  "Accept",
							Value: "*/*",
						},
						{
							Name:  "accept",
							Value: "*/*",
						},
					},
				}
			},
			path: "http1.headers[2]",
			want: "repeats header accept",
		},
		{
			name: "HTTP/1.1 headers without Host",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name:  "Accept",
							Value: "*/*",
						},
					},
				}
			},
			path: "http1.headers",
			want: "must place Host",
		},
		{
			name: "upload join limit past a record",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
					},
					UploadRecords: &UploadRecords{
						HeadApart: true,
						JoinUpTo:  MaxRecord + 1,
					},
				}
			},
			path: "http1.uploadRecords.joinUpTo",
			want: "must be 0 to 16384",
		},
		{
			name: "upload join limit on one stream",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
					},
					UploadRecords: &UploadRecords{
						JoinUpTo: 1400,
					},
				}
			},
			path: "http1.uploadRecords.joinUpTo",
			want: "needs headApart",
		},
		{
			name: "uppercase header",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[2].Name = "User-Agent"
			},
			path: "headers[2]",
			want: "must be lowercase",
		},
		{
			name: "repeated header",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers = append(p.Headers, Header{
					Name: "accept",
				})
			},
			path: "headers[7]",
			want: "repeats header accept",
		},
		{
			name: "pseudo-header in headers",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[0].Name = ":path"
			},
			path: "headers[0]",
			want: "belongs in http2.pseudoHeaderOrder",
		},
		{
			name: "unknown kind",
			mutate: func(_ *testing.T, p *Spec) {
				p.Kinds = map[string]*Kind{
					"eventsource": {
						Headers: p.Headers,
					},
				}
			},
			path: "kinds.eventsource",
			want: "is not a request kind",
		},
		{
			name: "other-headers marker in the navigation",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[1].Name = OtherHeaders
			},
			path: "headers[1]",
			want: "belongs only in a kind's lists",
		},
		{
			name: "variant repeating the default condition",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Headers: p.Headers,
					},
				}
			},
			path: "variants[0]",
			want: "repeats the default condition",
		},
		{
			name: "two variants with one condition",
			mutate: func(_ *testing.T, p *Spec) {
				v := Variant{
					Method:  "POST",
					Site:    SiteCrossSite,
					Headers: p.Headers,
				}

				p.Variants = []Variant{v, v}
			},
			path: "variants[1]",
			want: "repeats an earlier variant's condition",
		},
		{
			name: "variant with an unknown site",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Site:    "same-origin",
						Headers: p.Headers,
					},
				}
			},
			path: "variants[0].site",
			want: "must be empty (same-origin)",
		},
		{
			name: "page-set headers without corsChecked",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Method:  "POST",
						PageSet: true,
						Headers: p.Headers,
					},
				}
			},
			path: "variants[0].pageSet",
			want: "needs corsChecked",
		},
		{
			name: "two page-set variants with one condition",
			mutate: func(_ *testing.T, p *Spec) {
				v := Variant{
					CORSChecked: true,
					PageSet:     true,
					Headers:     p.Headers,
				}

				p.Variants = []Variant{v, v}
			},
			path: "variants[1]",
			want: "repeats an earlier variant's condition",
		},
		{
			name: "redirect conditions without redirected",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Method:               "POST",
						OriginBeforeRedirect: true,
						Headers:              p.Headers,
					},
					{
						Method:                  "PUT",
						MethodChangedByRedirect: true,
						Headers:                 p.Headers,
					},
				}
			},
			path: "variants[1]",
			want: "crossOriginRedirect, originBeforeRedirect, methodChangedByRedirect and insecureBeforeRedirect need redirected",
		},
		{
			name: "cross-site redirect not cross-origin",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Redirected:        true,
						CrossSiteRedirect: true,
						Headers:           p.Headers,
					},
				}
			},
			path: "variants[0].crossSiteRedirect",
			want: "needs crossOriginRedirect",
		},
		{
			name: "cross-site redirect on a kind",
			mutate: func(_ *testing.T, p *Spec) {
				p.Kinds = map[string]*Kind{
					KindImage: {
						Headers: p.Headers,
						Variants: []Variant{
							{
								Redirected:          true,
								CrossOriginRedirect: true,
								CrossSiteRedirect:   true,
								Headers:             p.Headers,
							},
						},
					},
				}
			},
			path: "kinds.image.variants[0].crossSiteRedirect",
			want: "is a navigation's condition",
		},
		{
			name: "name with an empty part",
			mutate: func(_ *testing.T, p *Spec) {
				p.Name = "chrome--macos"
			},
			path: "name",
			want: "lowercase letters and digits in parts joined by dashes",
		},
		{
			name: "name with a dot",
			mutate: func(_ *testing.T, p *Spec) {
				p.Name = "safari-26.1-macos"
			},
			path: "name",
			want: "lowercase letters and digits in parts joined by dashes",
		},
		{
			name: "TLS 1.2 only",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtSupportedVersions)].Versions = []Code{
					0x0303,
				}
			},
			path: "tls.extensions",
			want: "must offer TLS 1.3",
		},
		{
			name: "no supported_versions",
			mutate: func(_ *testing.T, p *Spec) {
				removeExtension(p, ExtSupportedVersions)
			},
			path: "tls.extensions",
			want: "must offer TLS 1.3",
		},
		{
			name: "three GREASE extensions",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Extensions = append(p.TLS.Extensions, Extension{
					Type: GREASE,
				})
			},
			path: "tls.extensions[19]",
			want: "more than 2 GREASE extensions",
		},
		{
			name: "first GREASE extension with a body uTLS does not send",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Extensions[0].Data = Bytes{
					1, 2, 3, 4,
				}
			},
			path: "tls.extensions[0]",
			want: "body must be empty, the one uTLS sends, not 01020304",
		},
		{
			name: "second GREASE extension without the body uTLS sends",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Extensions[17].Data = nil
			},
			path: "tls.extensions[17]",
			want: "body must be 00",
		},
		{
			name: "status_request body uTLS does not send",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtStatusRequest)].Data = Bytes{
					1, 0,
				}
			},
			path: "tls.extensions[8]",
			want: "body must be 0100000000",
		},
		{
			name: "extended_master_secret with a body",
			mutate: func(t *testing.T, p *Spec) {
				t.Helper()

				p.TLS.Extensions[extIndex(t, p, ExtExtendedMasterSecret)].Data = Bytes{
					0,
				}
			},
			path: "tls.extensions[2]",
			want: "body must be empty",
		},
		{
			name: "resumption leaving out key_share",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{
					Drop: []Code{
						ExtKeyShare,
					},
				}
			},
			path: "tls.resumption.drop[0]",
			want: "cannot leave out extension 0x0033",
		},
		{
			name: "resumption leaving out an extension twice",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{
					Drop: []Code{
						ExtSessionTicket,
						ExtSessionTicket,
					},
				}
			},
			path: "tls.resumption.drop",
			want: "repeats 0x0023",
		},
		{
			name: "resumption leaving out an extension not sent",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{
					Drop: []Code{
						ExtDelegatedCredentials,
					},
				}
			},
			path: "tls.resumption.drop[0]",
			want: "is not in the ClientHello",
		},
		{
			name: "resumption without psk_key_exchange_modes",
			mutate: func(_ *testing.T, p *Spec) {
				removeExtension(p, ExtPSKKeyExchangeModes)

				p.TLS.Resumption = &Resumption{}
			},
			path: "tls.resumption",
			want: "needs psk_key_exchange_modes",
		},
		{
			name: "TLS 1.2 tickets without session_ticket",
			mutate: func(_ *testing.T, p *Spec) {
				removeExtension(p, ExtSessionTicket)

				p.TLS.Resumption = &Resumption{
					TLS12: TLS12Reuse,
				}
			},
			path: "tls.resumption.tls12",
			want: "needs session_ticket",
		},
		{
			name: "unknown TLS 1.2 ticket use",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{
					TLS12: "forever",
				}
			},
			path: "tls.resumption.tls12",
			want: "must be empty",
		},
		{
			name: "TLS 1.3 resumption with GREASE ECH but no resumed payload lengths",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{}
			},
			path: "tls.resumption.echPayloadLengths",
			want: "is required with encrypted_client_hello",
		},
		{
			name: "resumed ECH payload lengths without encrypted_client_hello",
			mutate: func(_ *testing.T, p *Spec) {
				removeExtension(p, ExtEncryptedClientHello)

				p.TLS.Resumption = &Resumption{
					ECHPayloadLengths: []uint16{
						400,
					},
				}
			},
			path: "tls.resumption.echPayloadLengths",
			want: "needs encrypted_client_hello",
		},
		{
			name: "resumed ECH payload lengths unsorted",
			mutate: func(_ *testing.T, p *Spec) {
				p.TLS.Resumption = &Resumption{
					ECHPayloadLengths: []uint16{
						400,
						240,
					},
				}
			},
			path: "tls.resumption.echPayloadLengths[1]",
			want: "sorted and unique",
		},
		{
			name: "server push enabled",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Settings[1].Value = 1
			},
			path: "http2.settings[1]",
			want: "SETTINGS_ENABLE_PUSH must be 0",
		},
		{
			name: "initial window beyond the largest",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Settings[2].Value = 1 << 31
			},
			path: "http2.settings[2]",
			want: "exceeds the maximum window",
		},
		{
			name: "frame size below the smallest",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Settings = append(p.HTTP2.Settings, Setting{
					ID:    5,
					Value: 1<<14 - 1,
				})
			},
			path: "http2.settings[4]",
			want: "SETTINGS_MAX_FRAME_SIZE must be from 2^14 to 2^24-1",
		},
		{
			name: "frame size beyond the largest",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Settings = append(p.HTTP2.Settings, Setting{
					ID:    5,
					Value: 1 << 24,
				})
			},
			path: "http2.settings[4]",
			want: "SETTINGS_MAX_FRAME_SIZE must be from 2^14 to 2^24-1",
		},
		{
			name: "stream window beyond the largest",
			mutate: func(_ *testing.T, p *Spec) {
				// SETTINGS_INITIAL_WINDOW_SIZE is 6291456.
				p.HTTP2.StreamWindowUpdate = 1<<31 - 6291456
			},
			path: "http2.streamWindowUpdate",
			want: "exceeds the maximum window",
		},
		{
			name: "priority on a stream beyond 2^31",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Priorities = []Priority{
					{
						StreamID: 1 << 31,
					},
				}
			},
			path: "http2.priorities[0]",
			want: "streamId must be below 2^31",
		},
		{
			name: "priority depending on a stream beyond 2^31",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.Priorities = []Priority{
					{
						StreamID:  3,
						DependsOn: 1<<31 + 1,
					},
				}
			},
			path: "http2.priorities[0]",
			want: "dependsOn must be below 2^31",
		},
		{
			name: "HTTP/2 without HPACK rules",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP2.HPACK = nil
			},
			path: "http2.hpack",
			want: "is required",
		},
		{
			name: "header value with CR LF",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[2].Value = "x\r\nInjected: 1"
			},
			path: "headers[2]",
			want: "must not contain CR, LF or NUL",
		},
		{
			name: "header value with NUL",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[2].Value = "x\x00"
			},
			path: "headers[2]",
			want: "must not contain CR, LF or NUL",
		},
		{
			name: "header name not a token",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers[0].Name = "x y"
			},
			path: "headers[0]",
			want: "is not a header name",
		},
		{
			name: "connection header over HTTP/2",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers = append(p.Headers, Header{
					Name:  "connection",
					Value: "keep-alive",
				})
			},
			path: "headers[7]",
			want: "connection-specific",
		},
		{
			name: "host header over HTTP/2",
			mutate: func(_ *testing.T, p *Spec) {
				p.Headers = append(p.Headers, Header{
					Name: "host",
				})
			},
			path: "headers[7]",
			want: "connection-specific",
		},
		{
			name: "HTTP/1.1 header value with LF",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
						{
							Name:  "Accept",
							Value: "a\nb",
						},
					},
				}
			},
			path: "http1.headers[1]",
			want: "must not contain CR, LF or NUL",
		},
		{
			name: "HTTP/1.1 header name not a token",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
						{
							Name: "Bad(Name)",
						},
					},
				}
			},
			path: "http1.headers[1]",
			want: "is not a header name",
		},
		{
			name: "CONNECT without Host",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.Connect = p.Proxy.Connect[1:]
			},
			path: "proxy.connect",
			want: "must place Host",
		},
		{
			name: "CONNECT user agent with none in headers",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Headers = slices.DeleteFunc(p.Headers, func(h Header) bool {
					return h.Name == "user-agent"
				})
			},
			path: "proxy.connect",
			want: "places User-Agent, but headers has no user-agent",
		},
		{
			name: "credential timing without connectAuth",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ConnectAuth = nil
			},
			path: "proxy",
			want: "need connectAuth",
		},
		{
			name: "connectAuth without Proxy-Authorization",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ConnectAuth = p.Proxy.Connect
			},
			path: "proxy.connectAuth",
			want: "must place Proxy-Authorization",
		},
		{
			name: "CONNECT credentials sent always",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ConnectCredentials = CredentialsAlways
			},
			path: "proxy.connectCredentials",
			want: `must be "after_challenge" or "on_challenge"`,
		},
		{
			name: "forward credentials on challenge",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ForwardCredentials = CredentialsOnChallenge
			},
			path: "proxy.forwardCredentials",
			want: `must be "after_challenge" or "always"`,
		},
		{
			name: "forward auth both after and before",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ForwardAuth.Before = "accept"
			},
			path: "proxy.forwardAuth",
			want: "not both",
		},
		{
			name: "forward connection not a header name",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ForwardConnection = "X\r\nY"
			},
			path: "proxy.forwardConnection",
			want: "is not a header name",
		},
		{
			name: "SOCKS5 offering authentication",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.SOCKS5.Methods = []int{
					0,
					2,
				}
			},
			path: "proxy.socks5.methods",
			want: "must be [0]",
		},
		{
			name: "SOCKS5 naming targets by address",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.SOCKS5.Address = "ipv4"
			},
			path: "proxy.socks5.address",
			want: `must be "domain"`,
		},
		{
			name: "SOCKS4A without its DSTIP",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.SOCKS4 = &SOCKS4{
					Hostname: true,
				}
			},
			path: "proxy.socks4.hostnameDstip",
			want: "must be SOCKS4A's 0.0.0.x",
		},
		{
			name: "SOCKS4 host names only, without SOCKS4A",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.SOCKS4 = &SOCKS4{
					HostnameOnly: true,
				}
			},
			path: "proxy.socks4",
			want: "need hostname",
		},
		{
			name: "WebSocket through a proxy, unknown ws:// way",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.WebSocket = &ProxyWebSocket{
					Plain: "absolute",
				}
			},
			path: "proxy.websocket.plain",
			want: `must be "tunnel" or "forward"`,
		},
		{
			name: "WebSocket proxy credentials without connectAuth",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.ConnectAuth, p.Proxy.ConnectCredentials, p.Proxy.ForwardCredentials, p.Proxy.ForwardAuth = nil, "", "", nil
				p.Proxy.WebSocket = &ProxyWebSocket{
					Plain:       PlainWebSocketTunnel,
					Credentials: true,
				}
			},
			path: "proxy.websocket.credentials",
			want: "needs connectAuth",
		},
		{
			name: "WebSocket proxy credentials on a forwarded handshake that waits for a challenge",
			mutate: func(_ *testing.T, p *Spec) {
				p.Proxy = validProxy()
				p.Proxy.WebSocket = &ProxyWebSocket{
					Plain:       PlainWebSocketForward,
					Credentials: true,
				}
			},
			path: "proxy.websocket.credentials",
			want: `needs forwardCredentials "always"`,
		},
		{
			name: "nil kind",
			mutate: func(_ *testing.T, p *Spec) {
				p.Kinds = map[string]*Kind{
					KindImage: nil,
				}
			},
			path: "kinds.image",
			want: "is empty",
		},
		{
			name: "urgency that changes nothing",
			mutate: func(_ *testing.T, p *Spec) {
				p.Kinds = map[string]*Kind{
					KindImage: {
						Headers: p.Headers,
						High:    &Urgency{},
					},
				}
			},
			path: "kinds.image.high",
			want: "changes nothing",
		},
		{
			name: "kind without HTTP/1.1 headers when the navigation has them",
			mutate: func(_ *testing.T, p *Spec) {
				p.HTTP1 = &HTTP1{
					Headers: []Header{
						{
							Name: "Host",
						},
					},
				}
				p.Kinds = map[string]*Kind{
					KindImage: {
						Headers: p.Headers,
					},
				}
			},
			path: "kinds.image.http1",
			want: "is required because the profile has http1",
		},
		{
			name: "variant with method GET",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Method:  "GET",
						Site:    SiteCrossSite,
						Headers: p.Headers,
					},
				}
			},
			path: "variants[0].method",
			want: "must be empty for GET",
		},
		{
			name: "non-secure variant with HTTP/2 headers",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Insecure: true,
						Headers:  p.Headers,
						HTTP1: []Header{
							{
								Name: "Host",
							},
						},
					},
				}
			},
			path: "variants[0].headers",
			want: "must be empty",
		},
		{
			name: "non-secure variant without HTTP/1.1 headers",
			mutate: func(_ *testing.T, p *Spec) {
				p.Variants = []Variant{
					{
						Insecure: true,
					},
				}
			},
			path: "variants[0].http1",
			want: "is required for a non-secure variant",
		},
		{
			name: "unknown preflight cache",
			mutate: func(_ *testing.T, p *Spec) {
				p.Context = &Context{
					PreflightCache: "forever",
				}
			},
			path: "context.preflightCache",
			want: `must be empty, "replace" or "merge"`,
		},
		{
			name: "unknown redirect origin rule",
			mutate: func(_ *testing.T, p *Spec) {
				p.Redirects = &Redirects{
					MethodChangeOrigin: "sometimes",
				}
			},
			path: "redirects.methodChangeOrigin",
			want: `must be "keep" or "drop"`,
		},
		{
			name: "no navigation redirect limit",
			mutate: func(_ *testing.T, p *Spec) {
				p.Redirects = &Redirects{
					MethodChangeOrigin: RedirectOriginDrop,
					HopPreflight:       RedirectPreflightOwn,
				}
			},
			path: "redirects.navigationLimit",
			want: "must be positive",
		},
		{
			name: "unknown hop preflight rule",
			mutate: func(_ *testing.T, p *Spec) {
				p.Redirects = &Redirects{
					MethodChangeOrigin: RedirectOriginDrop,
					NavigationLimit:    20,
					HopPreflight:       "always",
				}
			},
			path: "redirects.hopPreflight",
			want: `must be "own" or "inherit"`,
		},
		{
			name: "unknown navigation site rule",
			mutate: func(_ *testing.T, p *Spec) {
				p.Redirects = &Redirects{
					MethodChangeOrigin: RedirectOriginDrop,
					NavigationLimit:    20,
					HopPreflight:       RedirectPreflightOwn,
					NavigationSite:     "sometimes",
				}
			},
			path: "redirects.navigationSite",
			want: `must be "chain" or "restart"`,
		},
		{
			name: "unknown navigation origin rule",
			mutate: func(_ *testing.T, p *Spec) {
				p.Redirects = &Redirects{
					MethodChangeOrigin: RedirectOriginDrop,
					NavigationLimit:    20,
					HopPreflight:       RedirectPreflightOwn,
					NavigationSite:     RedirectSiteChain,
					NavigationOrigin:   "never",
				}
			},
			path: "redirects.navigationOrigin",
			want: `must be "taint" or "cross_origin"`,
		},
		{
			name: "no cookie rules",
			mutate: func(_ *testing.T, p *Spec) {
				p.Cookies = nil
			},
			path: "cookies",
			want: "is required",
		},
		{
			name: "multipart boundary prefix with a space",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix:     "----form boundary",
					BoundaryHexNumbers: 2,
				}
			},
			path: "multipart.boundaryPrefix",
			want: `" " is no character of a boundary`,
		},
		{
			name: "multipart negative count",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix: "--",
					BoundaryChars:  -1,
				}
			},
			path: "multipart",
			want: "must not be negative",
		},
		{
			name: "multipart characters and hex numbers",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix:     "--",
					BoundaryChars:      16,
					BoundaryAlphabet:   "ab",
					BoundaryHexNumbers: 2,
				}
			},
			path: "multipart",
			want: "exactly one of boundaryChars and boundaryHexNumbers",
		},
		{
			name: "multipart prefix alone",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix: "--",
				}
			},
			path: "multipart",
			want: "exactly one of boundaryChars and boundaryHexNumbers",
		},
		{
			name: "multipart characters without an alphabet",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix: "--",
					BoundaryChars:  16,
				}
			},
			path: "multipart.boundaryAlphabet",
			want: "required with boundaryChars",
		},
		{
			name: "multipart alphabet with a quote",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix:   "--",
					BoundaryChars:    16,
					BoundaryAlphabet: `ab"`,
				}
			},
			path: "multipart.boundaryAlphabet",
			want: `"\"" is no character of a boundary`,
		},
		{
			name: "multipart hex numbers with an alphabet",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix:     "--",
					BoundaryHexNumbers: 2,
					BoundaryAlphabet:   "ab",
				}
			},
			path: "multipart.boundaryAlphabet",
			want: "goes with boundaryChars, not boundaryHexNumbers",
		},
		{
			name: "multipart boundary over 70 characters",
			mutate: func(_ *testing.T, p *Spec) {
				p.Multipart = &Multipart{
					BoundaryPrefix:     "----geckoformboundary",
					BoundaryHexNumbers: 4,
				}
			},
			path: "multipart",
			want: "a boundary of up to 85 characters is longer than RFC 2046's 70",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := parseValid(t)
			tc.mutate(t, p)

			err := p.Validate()

			var verr *ValidationError

			if !errors.As(err, &verr) {
				t.Fatalf("Validate() = %v, want a *ValidationError", err)
			}

			for _, problem := range verr.Problems {
				if problem.Path == tc.path && strings.Contains(problem.Message, tc.want) {
					return
				}
			}

			t.Fatalf("no problem at %s containing %q; got:\n%v", tc.path, tc.want, err)
		})
	}
}

func removeExtension(p *Spec, typ Code) {
	p.TLS.Extensions = slices.DeleteFunc(p.TLS.Extensions, func(e Extension) bool {
		return e.Type == typ
	})
}

// validProxy returns a proxy section with no problem of its own; each
// TestValidate case breaks one thing.
func validProxy() *Proxy {
	return &Proxy{
		Connect: []Header{
			{
				Name: "Host",
			},
			{
				Name: "User-Agent",
			},
		},
		ConnectAuth: []Header{
			{
				Name: "Host",
			},
			{
				Name: "User-Agent",
			},
			{
				Name: "Proxy-Authorization",
			},
		},
		ConnectCredentials: CredentialsAfterChallenge,
		ForwardCredentials: CredentialsAfterChallenge,
		ForwardConnection:  "Proxy-Connection",
		ForwardAuth: &ForwardAuth{
			After: []string{
				"connection",
			},
		},
		SOCKS5: &SOCKS5{
			Methods: []int{
				0,
			},
			Address: SOCKS5Domain,
		},
	}
}
