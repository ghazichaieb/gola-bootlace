package dhcp

import (
	"net"
	"testing"
)

func httpBootRequest(msg byte, arch uint16) *Packet {
	p := &Packet{
		Op: bootRequest, HType: 1, HLen: 6, XID: 0x1234abcd, Flags: flagBroadcast,
		CHAddr: [16]byte{0x52, 0x54, 0x00, 0x12, 0x34, 0x56},
		Opts: map[byte][]byte{
			OptMessageType: {msg},
			OptVendorClass: []byte("HTTPClient:Arch:00016:UNDI:003001"),
			OptClientArch:  {byte(arch >> 8), byte(arch)},
		},
	}
	req, err := Parse(p.Marshal())
	if err != nil {
		panic(err)
	}
	return req
}

func TestAUefiHttpBootClientIsToldTheWebAddressOfTheLoader(t *testing.T) {
	b := boot()
	b.HTTPBase = "http://192.168.1.10:8080"
	for _, tc := range []struct {
		msg  byte
		kind byte
	}{{Discover, Offer}, {Request, ACK}} {
		reply, ok := b.Reply(httpBootRequest(tc.msg, 7))
		if !ok {
			t.Fatalf("message %d: no answer", tc.msg)
		}
		want := "http://192.168.1.10:8080/ipxe/bootlace-x64.efi"
		if string(reply.Opts[OptBootFile]) != want || reply.File != want || reply.MessageType() != tc.kind {
			t.Errorf("message %d: option 67 %q, file %q, type %d", tc.msg, reply.Opts[OptBootFile], reply.File, reply.MessageType())
		}
		if string(reply.Opts[OptVendorClass]) != "HTTPClient" {
			t.Errorf("the firmware looks for the vendor class HTTPClient: %q", reply.Opts[OptVendorClass])
		}
		if !reply.YIAddr.Equal(net.IPv4zero) || !reply.SIAddr.Equal(net.IPv4zero) || reply.XID != 0x1234abcd {
			t.Errorf("a proxy answer gives no address: yiaddr %v siaddr %v", reply.YIAddr, reply.SIAddr)
		}
		if _, has := reply.Opts[OptVendorOpts]; has {
			t.Error("the PXE sub-options mean nothing to an HTTP boot client")
		}
	}
}

func TestHttpBootIsAnsweredOnlyWhenSetUpAndForAnArchitectureWithAFile(t *testing.T) {
	b := boot() // no HTTPBase
	if _, ok := b.Reply(httpBootRequest(Discover, 7)); ok {
		t.Error("without a web address there is nothing to say")
	}
	b.HTTPBase = "http://192.168.1.10:8080"
	if _, ok := b.Reply(httpBootRequest(Discover, 11)); ok {
		t.Error("ARM64 has no loader here")
	}
	if _, ok := b.Reply(httpBootRequest(Discover, 0)); ok {
		t.Error("a BIOS PC cannot HTTP boot")
	}
	// an ordinary PXE client is answered as before, and an ordinary computer is left alone
	req, _ := Parse(pxeRequest(Discover, 7, ""))
	if reply, ok := b.Reply(req); !ok || reply.File != "bootlace-x64.efi" {
		t.Errorf("PXE is unchanged: %v %v", ok, reply)
	}
	plain := httpBootRequest(Discover, 7)
	plain.Opts[OptVendorClass] = []byte("MSFT 5.0")
	if _, ok := b.Reply(plain); ok {
		t.Error("an ordinary computer is left to the network's DHCP server")
	}
}

func TestAnHttpBootClientIsTreatedLikeAPXEOneByAServerThatHandsOutAddresses(t *testing.T) {
	b := boot()
	b.HTTPBase = "http://192.168.1.10:8080"
	f := &Full{PXEOnly: true, Boot: b, First: net.IPv4(192, 168, 1, 100), Last: net.IPv4(192, 168, 1, 120), Mask: net.CIDRMask(24, 32), Lease: 3600}
	reply, ok := f.Respond(httpBootRequest(Discover, 7))
	if !ok {
		t.Fatal("no answer")
	}
	if reply.YIAddr.To4() == nil || reply.YIAddr.Equal(net.IPv4zero) {
		t.Errorf("the PC needs an address too: %v", reply.YIAddr)
	}
	if string(reply.Opts[OptBootFile]) != "http://192.168.1.10:8080/ipxe/bootlace-x64.efi" || string(reply.Opts[OptVendorClass]) != "HTTPClient" {
		t.Errorf("option 67 %q, class %q", reply.Opts[OptBootFile], reply.Opts[OptVendorClass])
	}
}

// UEFI firmware that boots over HTTP does not say 7: it reports 16 (x64), 15 (x86), 19 (ARM64) and 20 (BIOS), the codes of the IANA list for HTTP boot. A first version
// answered only the code 7, and so no real firmware.
func TestFirmwareReportsTheHttpBootCodesNotTheOnesOfPXE(t *testing.T) {
	b := boot()
	b.HTTPBase = "http://192.168.1.10:8080"
	reply, ok := b.Reply(httpBootRequest(Discover, 16))
	if !ok || string(reply.Opts[OptBootFile]) != "http://192.168.1.10:8080/ipxe/bootlace-x64.efi" {
		t.Fatalf("x64 UEFI HTTP (16): %v %v", ok, reply)
	}
	if ClientArch(httpBootRequest(Discover, 16)).String() != "x64-efi" {
		t.Errorf("the log and the PC list name it %q", ClientArch(httpBootRequest(Discover, 16)))
	}
	for _, code := range []uint16{19, 20} {
		if _, ok := b.Reply(httpBootRequest(Discover, code)); ok {
			t.Errorf("code %d: no loader of that kind here", code)
		}
	}
	for code, want := range map[Arch]Arch{15: ArchIA32EFI, 16: ArchX64EFI, 19: ArchARM64, 20: ArchBIOS, 7: ArchX64EFI, 9: ArchX64EFI, 11: ArchARM64} {
		if got := code.Canonical(); got != want {
			t.Errorf("code %d folds to %d, want %d", code, got, want)
		}
	}
}

// gola-bootlace#76: a PC with Secure Boot on that uses the HTTP boot entry of its firmware needs the signed shim as much as one that uses PXE.
func TestAnHttpBootClientIsSentToTheShimByItsWebAddressWhenTheRouteIsForIt(t *testing.T) {
	b := boot()
	b.HTTPBase = "http://192.168.1.10:8080"
	seen := ""
	answered := true
	b.AnswerHTTP = func(mac string) bool { seen = mac; return answered }
	marked := true
	b.Shim = func(mac string) (string, bool) { return "sb/ipxe-shimx64.efi", marked }
	for _, tc := range []struct {
		marked bool
		want   string
	}{{true, "http://192.168.1.10:8080/sb/ipxe-shimx64.efi"}, {false, "http://192.168.1.10:8080/ipxe/bootlace-x64.efi"}} {
		marked, seen = tc.marked, ""
		reply, ok := b.Reply(httpBootRequest(Discover, 16))
		if !ok || string(reply.Opts[OptBootFile]) != tc.want || reply.File != tc.want {
			t.Errorf("marked %v: %v %q, want %q", tc.marked, ok, reply.Opts[OptBootFile], tc.want)
		}
		if seen != "52:54:00:12:34:56" {
			t.Errorf("asked for %q", seen)
		}
	}
	answered = false
	if reply, ok := b.Reply(httpBootRequest(Discover, 16)); !ok || reply.File != "http://192.168.1.10:8080/ipxe/none.efi" {
		t.Errorf("a PC that is not to be started is sent to an address that does not exist: %v %v", ok, reply)
	}
}
