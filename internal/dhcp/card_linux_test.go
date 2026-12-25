// Copyright (c) 2026 Gola Services SUARL. Licensed under GPL-3.0-or-later; see LICENSE and ADDITIONAL-TERMS.md.
package dhcp

import (
	"errors"
	"net"
	"syscall"
	"testing"
	"time"
)

func TestAPacketNamesTheCardItCameInOn(t *testing.T) {
	srv, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	reportCard(srv)
	pc, err := net.DialUDP("udp4", nil, srv.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if _, err := pc.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	_ = srv.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 64)
	n, src, card, err := readFrom(srv, buf)
	if err != nil {
		t.Fatal(err)
	}
	lo, err := net.InterfaceByName("lo")
	if err != nil {
		t.Skipf("no loopback card: %v", err)
	}
	if string(buf[:n]) != "hello" || src.Port != pc.LocalAddr().(*net.UDPAddr).Port || card != lo.Index {
		t.Fatalf("got %q from %v on card %d, want card %d", buf[:n], src, card, lo.Index)
	}
}

func TestTheControlMessageCarriesTheCard(t *testing.T) {
	if got := cardOf(throughCard(7)); got != 7 {
		t.Fatalf("card %d, want 7", got)
	}
	if got := cardOf(nil); got != 0 {
		t.Fatalf("no message gave card %d", got)
	}
}

// The card has to reach the system: a card that does not exist is refused, whatever the routes of the computer are.
func TestABroadcastLeavesThroughTheGivenCard(t *testing.T) {
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	err = writeTo(conn, []byte("x"), &net.UDPAddr{IP: net.IPv4bcast, Port: 9}, 1<<30)
	if !errors.Is(err, syscall.ENODEV) && !errors.Is(err, syscall.ENETUNREACH) {
		t.Fatalf("a broadcast through a card that does not exist: %v", err)
	}
	cards, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cards {
		if c.Flags&net.FlagBroadcast != 0 && c.Flags&net.FlagUp != 0 {
			if err := writeTo(conn, []byte("x"), &net.UDPAddr{IP: net.IPv4bcast, Port: 9}, c.Index); err != nil {
				t.Fatalf("a broadcast through %s: %v", c.Name, err)
			}
			return
		}
	}
	t.Skip("this computer has no network card that broadcasts")
}
