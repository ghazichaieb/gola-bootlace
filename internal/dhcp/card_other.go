//go:build !linux

// Copyright (c) 2026 Gola Services SUARL. Licensed under GPL-3.0-or-later; see LICENSE and ADDITIONAL-TERMS.md.
package dhcp

import "net"

// Only Linux needs to be told the network card of an answer (see card_linux.go). On Windows the socket is bound to this server's own address, which decides it.

func reportCard(*net.UDPConn) {}

func readFrom(conn *net.UDPConn, buf []byte) (n int, src *net.UDPAddr, card int, err error) {
	n, src, err = conn.ReadFromUDP(buf)
	return n, src, 0, err
}

func writeTo(conn *net.UDPConn, b []byte, dst *net.UDPAddr, _ int) error {
	_, err := conn.WriteToUDP(b, dst)
	return err
}
