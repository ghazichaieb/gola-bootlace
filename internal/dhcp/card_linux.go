// Copyright (c) 2026 Gola Services SUARL. Licensed under GPL-3.0-or-later; see LICENSE and ADDITIONAL-TERMS.md.
package dhcp

import (
	"net"
	"syscall"
	"unsafe"
)

// reportCard makes the system say, with every packet of conn, which network card it came in on (see readFrom).
func reportCard(conn *net.UDPConn) {
	if raw, err := conn.SyscallConn(); err == nil {
		_ = raw.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_PKTINFO, 1) })
	}
}

// readFrom reads one packet, with the index of the network card it came in on (0: not known).
func readFrom(conn *net.UDPConn, buf []byte) (n int, src *net.UDPAddr, card int, err error) {
	oob := make([]byte, 64)
	n, oobn, _, src, err := conn.ReadMsgUDP(buf, oob)
	if err != nil {
		return n, src, 0, err
	}
	return n, src, cardOf(oob[:oobn]), nil
}

// writeTo sends one packet, a broadcast through the given network card: Linux then needs no route for 255.255.255.255 (a network without a router has none), and a server with
// several cards answers on the network the question came from. Other addresses follow the routes, as always.
func writeTo(conn *net.UDPConn, b []byte, dst *net.UDPAddr, card int) error {
	var oob []byte
	if card != 0 && dst.IP.Equal(net.IPv4bcast) {
		oob = throughCard(card)
	}
	_, _, err := conn.WriteMsgUDP(b, oob, dst)
	return err
}

// cardOf is the index of the card in the control messages of a packet, 0 when there is none.
func cardOf(oob []byte) int {
	msgs, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		return 0
	}
	for _, m := range msgs {
		if m.Header.Level == syscall.IPPROTO_IP && m.Header.Type == syscall.IP_PKTINFO && len(m.Data) >= syscall.SizeofInet4Pktinfo {
			return int((*syscall.Inet4Pktinfo)(unsafe.Pointer(&m.Data[0])).Ifindex)
		}
	}
	return 0
}

// throughCard is the control message that sends a packet out of one network card (built as the standard library builds its own, see syscall.UnixRights).
func throughCard(card int) []byte {
	b := make([]byte, syscall.CmsgSpace(syscall.SizeofInet4Pktinfo))
	h := (*syscall.Cmsghdr)(unsafe.Pointer(&b[0]))
	h.Level, h.Type = syscall.IPPROTO_IP, syscall.IP_PKTINFO
	h.SetLen(syscall.CmsgLen(syscall.SizeofInet4Pktinfo))
	(*syscall.Inet4Pktinfo)(unsafe.Pointer(&b[syscall.CmsgLen(0)])).Ifindex = int32(card)
	return b
}
