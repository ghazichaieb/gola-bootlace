// Copyright (c) 2026 Gola Services SUARL. Licensed under GPL-3.0-or-later; see LICENSE and ADDITIONAL-TERMS.md.
package httpd

import (
	"strings"
	"testing"

	"github.com/gola-services/gola-bootlace/internal/config"
	"github.com/gola-services/gola-bootlace/internal/menu"
)

// Debian's installer asks for the network card before it can fetch the file (gola-bootlace#111): the card is on the kernel line, unless the ISO or the PC names one.
func TestThePreseedKernelLineNamesTheCardThePCStartedFrom(t *testing.T) {
	for _, tc := range []struct{ kind, mac, arg, want string }{
		{"preseed", ansMAC, "", " netcfg/choose_interface=auto BOOTIF=01-aa-bb-cc-dd-ee-01 ---"},
		{"preseed", "", "", " netcfg/choose_interface=auto ---"},
		{"preseed", ansMAC, "interface=eth1", ""},
		{"preseed", ansMAC, "netcfg/choose_interface=eth1", ""},
		{"kickstart", ansMAC, "", ""},
	} {
		s, _ := answerServer(t, func(c *config.Config) {
			c.Answers[ansID] = config.AnswerFile{Name: "X", Kind: tc.kind, Content: "x"}
		})
		entry := menu.Entry{Kind: "Debian installer", Commands: []string{"kernel http://s/linux --- quiet", "boot"}}
		got := s.entryForPC(s.settings(), ansISO, entry, config.PCOptions{Args: tc.arg}, tc.mac).Commands[0]
		if tc.want != "" && !strings.Contains(got, tc.want) || tc.want == "" && (strings.Contains(got, "BOOTIF") || strings.Contains(got, "=auto")) {
			t.Errorf("%+v: %s", tc, got)
		}
	}
}
