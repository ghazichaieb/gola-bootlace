// Copyright (c) 2026 Gola Services SUARL. Licensed under GPL-3.0-or-later; see LICENSE and ADDITIONAL-TERMS.md.
package proxmox

import (
	"os"
	"strings"
	"testing"
)

// With every proposed answer the ISOs are inside the container, so its disk must hold some (gola-bootlace#110): the place is asked first and decides the proposed size.
func TestTheDiskIsAskedAfterThePlaceOfTheISOsAndHoldsThem(t *testing.T) {
	data, err := os.ReadFile("bootlace-lxc.sh")
	if err != nil {
		t.Fatal(err)
	}
	text, at := string(data), -1
	for _, part := range []string{"Where are the ISO files kept", `if [ "$LIB_MODE" = container ]; then`, `takes 6 to 9 GB)" 32`, `the ISOs are elsewhere)" 8`, "for n in CT_CORES CT_MEMORY CT_DISK"} {
		i := strings.Index(text, part)
		if i <= at {
			t.Fatalf("%q is missing or too early", part)
		}
		at = i
	}
	if strings.Contains(text, "switch Secure Boot off") {
		t.Error("the script still asks to switch Secure Boot off")
	}
}
