package udprelay

import (
	"net"
	"net/netip"
	"testing"
	"time"
)

// A client that moves to a new local port after RebindAddress (Chrome's
// pathDegrading migrate) reaches the server from the new family, as the
// clients already there do.
func TestRebindAddressNewSession(t *testing.T) {
	v4 := listen(t, "udp4", net.IPv4(127, 0, 0, 1))

	v6, err := net.ListenUDP("udp6", &net.UDPAddr{IP: net.IPv6loopback})
	if err != nil {
		t.Skipf("no IPv6 loopback: %v", err)
	}

	t.Cleanup(func() {
		_ = v6.Close()
	})

	r, err := New(Target{IPv4: addrOf(t, v4), IPv6: addrOf(t, v6)}, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = r.Close()
	})

	send := func() {
		t.Helper()

		c := listen(t, "udp4", net.IPv4(127, 0, 0, 1))
		if _, err := c.WriteToUDPAddrPort([]byte{0x40, 1, 2, 3}, r.Addr()); err != nil {
			t.Fatal(err)
		}
	}

	arrives := func(on *net.UDPConn) netip.AddrPort {
		t.Helper()

		_ = on.SetReadDeadline(time.Now().Add(2 * time.Second))

		buf := make([]byte, 64)

		_, from, err := on.ReadFromUDPAddrPort(buf)
		if err != nil {
			t.Fatalf("nothing reached the server's %s: %v", on.LocalAddr(), err)
		}

		return from
	}

	send()
	arrives(v4)

	if err := r.RebindAddress(); err != nil {
		t.Fatal(err)
	}

	send()

	if from := arrives(v6); !from.Addr().Is6() || from.Addr().Is4In6() {
		t.Errorf("the new client reached the server from %s, want IPv6", from)
	}

	if got := r.Stats().Sessions; got != 2 {
		t.Errorf("sessions: %d, want 2", got)
	}
}

func listen(t *testing.T, network string, ip net.IP) *net.UDPConn {
	t.Helper()

	c, err := net.ListenUDP(network, &net.UDPAddr{IP: ip})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = c.Close()
	})

	return c
}

func addrOf(t *testing.T, c *net.UDPConn) netip.AddrPort {
	t.Helper()

	a, ok := c.LocalAddr().(*net.UDPAddr)
	if !ok {
		t.Fatalf("%T is not a *net.UDPAddr", c.LocalAddr())
	}

	return a.AddrPort()
}
