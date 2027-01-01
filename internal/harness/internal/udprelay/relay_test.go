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
	v4 := listen(t)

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

		c := listen(t)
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

// After SetTarget, a new connection goes to the new server, while a client
// of an existing one that moves to a new port (a short header whose
// connection ID carries the old server's tag) stays with its server.
func TestSetTargetRoutesMovedClientByCID(t *testing.T) {
	a, b := listen(t), listen(t)

	r, err := New(Target{IPv4: addrOf(t, a), CIDTag: 'A'}, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = r.Close()
	})

	sendFromNewPort(t, r, []byte{0xc0, 1, 2, 3}) // Initial
	arrivesOn(t, a)

	r.SetTarget(Target{IPv4: addrOf(t, b), CIDTag: 'B'})

	sendFromNewPort(t, r, []byte{0x40, 'A', 9, 9}) // short header, A's CID
	arrivesOn(t, a)

	sendFromNewPort(t, r, []byte{0xc0, 4, 5, 6}) // a new connection's Initial
	arrivesOn(t, b)
}

// A blackhole drops what is still delayed in the relay, and AfterForwarded
// fires at the relay's byte count.
func TestBlackholeDropsDelayed(t *testing.T) {
	srv := listen(t)

	r, err := New(Target{IPv4: addrOf(t, srv)}, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = r.Close()
	})

	fired := make(chan struct{})
	r.AfterForwarded(ToServer, 4, func() {
		close(fired)
	})

	sendFromNewPort(t, r, []byte{0xc0, 1, 2, 3})
	arrivesOn(t, srv)

	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("AfterForwarded did not fire after 4 bytes")
	}

	r.SetBoth(Impairment{Delay: 200 * time.Millisecond})
	sendFromNewPort(t, r, []byte{0xc0, 4, 5, 6})
	time.Sleep(50 * time.Millisecond)
	r.SetBoth(Impairment{Blackhole: true})

	_ = srv.SetReadDeadline(time.Now().Add(500 * time.Millisecond))

	if _, _, err := srv.ReadFromUDPAddrPort(make([]byte, 64)); err == nil {
		t.Error("a datagram delayed before the blackhole still arrived")
	}
}

func sendFromNewPort(t *testing.T, r *Relay, p []byte) {
	t.Helper()

	c := listen(t)
	if _, err := c.WriteToUDPAddrPort(p, r.Addr()); err != nil {
		t.Fatal(err)
	}
}

func arrivesOn(t *testing.T, on *net.UDPConn) {
	t.Helper()

	_ = on.SetReadDeadline(time.Now().Add(2 * time.Second))

	if _, _, err := on.ReadFromUDPAddrPort(make([]byte, 64)); err != nil {
		t.Fatalf("nothing reached %s: %v", on.LocalAddr(), err)
	}
}

func listen(t *testing.T) *net.UDPConn {
	t.Helper()

	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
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
