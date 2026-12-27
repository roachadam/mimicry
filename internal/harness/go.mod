module github.com/roachadam/mimicry/internal/harness

go 1.27.5

require (
	github.com/jonboulle/clockwork v0.5.0
	github.com/quic-go/quic-go v0.64.1
	github.com/roachadam/mimicry v0.0.0-00010101000000-000000000000
	github.com/roachadam/utls v1.8.4
	golang.org/x/crypto v0.60.0
	golang.org/x/net v0.64.0
	golang.org/x/sync v0.25.0
	software.sslmate.com/src/go-pkcs12 v0.7.4
)

require (
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/molecule-man/go-brrr v1.3.1 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	go.uber.org/mock v0.6.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

// The harness is never imported by others, so this replace only affects it.
replace github.com/roachadam/mimicry => ../../
