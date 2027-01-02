//go:build !quicbasicnet && linux

package quic

import (
	"net"
	"syscall"
	"testing"
	"time"
)

// TestSockaddrZoneCached checks that a link-local sender's zone is looked up
// once per scope ID, not once per datagram.
func TestSockaddrZoneCached(t *testing.T) {
	lo, err := net.InterfaceByName("lo")
	if err != nil {
		t.Skipf("no loopback interface: %v", err)
	}

	sa := &syscall.RawSockaddrInet6{
		Family:   syscall.AF_INET6,
		Addr:     [16]byte{0: 0xfe, 1: 0x80, 15: 1},
		Scope_id: uint32(lo.Index),
	}

	if got := sockaddrAddrPort(sa).Addr().Zone(); got != "lo" {
		t.Fatalf("zone = %q, want %q", got, "lo")
	}

	if allocs := testing.AllocsPerRun(100, func() { sockaddrAddrPort(sa) }); allocs != 0 {
		t.Errorf("sockaddrAddrPort allocates %v times per datagram, want 0", allocs)
	}
}

// TestSockaddrZoneRefreshed checks that a cached zone older than zoneTTL is
// looked up again, so a renamed interface gets its new name.
func TestSockaddrZoneRefreshed(t *testing.T) {
	lo, err := net.InterfaceByName("lo")
	if err != nil {
		t.Skipf("no loopback interface: %v", err)
	}

	id := uint32(lo.Index)

	zones.Lock()
	if zones.names == nil {
		zones.names = make(map[uint32]zoneName)
	}

	zones.names[id] = zoneName{name: "stale0", fetched: time.Now().Add(-2 * zoneTTL)}
	zones.Unlock()

	if got := scopeZone(id); got != "lo" {
		t.Fatalf("zone = %q, want %q", got, "lo")
	}
}
