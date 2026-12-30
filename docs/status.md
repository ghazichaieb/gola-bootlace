# Project status

Kept short on purpose. Last checked against the code, `git log` and the issues on 2026-12-30 (release 0.6.1). The history is in
[CHANGELOG.md](../CHANGELOG.md); the reasoning is in [architecture.md](architecture.md); what was tested is in [compatibility.md](compatibility.md).

## Where things stand

- **Latest release:** 0.6.1 (2026-12-30): the logo in Gola Red, and three small faults (#117 to #119). The one before, 0.6.0 (2026-12-27), brought installing without questions for Windows too, library folders with a search, rules that start one entry of an ISO's menu, own-disk start on every UEFI PC, Secure Boot for the HTTP boot entry and for the other ways to start an ISO, and the faults found while every step of the user guide was tried in the program (#98 to #116). It contains the pre-releases 0.5.2-rc.1 to rc.3.
- **Known limit:** the ASUS ExpertBook B3405CCA refuses the shim: its key database holds only the Windows CA, neither Microsoft third-party UEFI CA, so no shim can pass on it (see compatibility.md, #10, #79). It gets Windows through the `native:` rule.
- **Not yet done:** a measurement of the start of Windows over TFTP on a real PC (#77), and `-offer-delay` on the PCs with a Realtek chip (#51). A release is made by the maintainer only (see CONTRIBUTING.md).
- **Branches:** `main` is the only line that matters. `sb10` is the Secure Boot prototype of 0.5.0-rc.1, kept for reference, not to be merged.
- **Pull requests:** none open. #75 (restore configured boot entries immediately after restart, from @omar-akermi) was reviewed, changed by its author as asked, and merged (item 2 of #70).

## Open issues, grouped

| Group | Issues | State |
|---|---|---|
| Secure Boot | #10 | #10: ARM64 and a real-PC run of the built-in files are open; the built-in shim is now the project's re-signed release (2011 and 2023), waiting for a run on a PC that trusts only the 2023 CA (the ExpertBook turned out to trust neither third-party CA, so it cannot be that PC). #73: could not be reproduced in-process; waiting for the next real-PC run |
| Real-PC faults | #51 (ASUS P8Z77-V LX UEFI freeze), #57 (Pop!_OS 24.04 on an ASUS X299) | waiting for a packet capture (#51) and a test with a newer Pop!_OS image (#57) |
| Boot menu | #82 | group the ISOs of the menu by library folder |
| Unattended and Windows | #18, #16, #95 | #18: drivers and check bypass done and verified; kept open for the parts listed in its last comment. #16: low priority. #95: the old Setup may crash on older PCs with some images |
| Network boot variants | #19, #29, #30, #9 | #19: UEFI HTTP boot answered, untested on real firmware. #29: only stage 1 (dual-stack web port). #30: assessed, recommended not to build. #9: FreeBSD hand-off, OpenBSD, real-PC runs |
| Features with a first part done | #22, #23, #24, #25 | groups/model rules, Wake button (no schedules), per-ISO boot password (no whole-menu password), per-PC history (no "did it work" report) |
| Later | #26, #33, #49, #50, #83, #89 to #96 | persistence (deferred), Windows service and installer, more package formats, community-scripts submission, several PCs at once on the PCs page, and new features. #34 (audit) has its fourth pass in its comments |

## Building and testing

```
go build ./cmd/bootlace
go vet ./... && go test ./...
node --test tools/admin-views.test.cjs tools/admin-secureboot.test.cjs tools/admin-layout.test.cjs
```

`tools/build.sh` builds with the version read from the git tag; `tools/release.sh` prints the release commands and publishes nothing. Real-file tests need
`BOOTLACE_TEST_ISODIR` (see the README). The lab scripts (`tools/lab.ps1` and `tools/pxe_vm.ps1` for Hyper-V, `tools/proxmox/pve_run.sh` and `pve_uefi_vm.sh` for a Proxmox
host) boot an ISO in a virtual machine, BIOS or UEFI, with or without Secure Boot, and keep a screenshot. Real hardware results go in compatibility.md with the date.

## Rules that apply to every change

- A change a user would notice gets a line under "Unreleased" in the changelog in the same commit, and the documentation page it affects is updated with it.
- A test PC result or an ISO result is written down only after it was run to the end; say what was not run.
- Text that comes from outside (file names, ISO menu titles, kernel arguments) goes through `internal/ipxesafe` before it reaches an iPXE script.
- Credit people who contributed by their GitHub login in the changelog and in issue and pull request comments.
