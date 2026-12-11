package network

import (
	"bytes"
	"fmt"
	"net/netip"
	"strings"
	"testing"
)

func makeInkjetReply() []byte {
	b := make([]byte, 109)
	copy(b[12:32], "ColorJet-4201")
	copy(b[60:70], "SN42010001")
	copy(b[72:76], []byte{192, 168, 1, 77})
	copy(b[84:109], "Inkjet 4201")
	return b
}

func makeSublimationReply() []byte {
	b := make([]byte, 36)
	copy(b, []byte{0xff, 0x01, 0x01, 0x02, 0, 77, 1, 168, 192, 0x60, 0x50, 0x40, 0x30, 0x20, 0x10})
	copy(b[19:35], "SubPhotoPro")
	for _, v := range b[:35] {
		b[35] += v
	}
	return b
}

func TestDiscoveryBinaryDartFixtures(t *testing.T) {
	source := netip.MustParseAddr("192.168.1.98")
	for _, c := range []struct {
		proto           UDPProtocol
		probe           []byte
		reply           []byte
		model, name, id string
	}{
		{UDPInkjet, []byte{0x2e, 0x2c, 0x3a, 1, 0, 0}, makeInkjetReply(), "ColorJet-4201", "Inkjet 4201", "SN42010001"},
		{UDPSublimation, []byte{0xff, 1, 1, 2}, makeSublimationReply(), "SubPhotoPro", "SubPhotoPro_5060", "10:20:30:40:50:60"},
	} {
		wire, err := c.proto.AppendProbe([]byte{7})
		if err != nil || len(wire) == 0 || wire[0] != 7 || !bytes.Equal(wire[1:], c.probe) {
			t.Fatalf("%d probe: %x, %v", c.proto, wire, err)
		}
		p, ok := c.proto.DecodeReply(c.reply, source, DecodeOptions{})
		id := p.Serial
		if c.proto == UDPSublimation {
			id = p.MAC
		}
		if !ok || p.Endpoint.String() != "192.168.1.77:9100" || p.Source != source || p.Model != c.model || p.Name != c.name || id != c.id {
			t.Fatalf("%d reply: %+v", c.proto, p)
		}
		if _, ok := c.proto.DecodeReply(c.reply[:28], source, DecodeOptions{}); ok {
			t.Fatal("accepted truncated binary reply")
		}
	}
	b := makeSublimationReply()
	b[35] ^= 0x55
	if _, ok := UDPSublimation.DecodeReply(b, source, DecodeOptions{}); ok {
		t.Fatal("accepted bad checksum by default")
	}
	if d, ok := UDPSublimation.DecodeReply(b, source, DecodeOptions{AllowInvalidChecksum: true}); !ok || d.ChecksumValid {
		t.Fatal("checksum compatibility not reported")
	}
	ink := makeInkjetReply()
	clear(ink[72:76])
	if p, ok := UDPInkjet.DecodeReply(ink, source, DecodeOptions{}); !ok || p.Endpoint.Addr() != source {
		t.Fatalf("reply source did not replace an unusable IP: %+v", p)
	}
}

func TestDiagnosticDartFixturesAndCredentialHandling(t *testing.T) {
	for _, raw := range []string{
		"NET BROADCAST,MODEL:D300Kp,SOFT:1.2.3,WIFI NAME:LabAP,WIFI PASSWORD:private,wordSecret,WIFI IP:192.168.1.50,WIFI MAC:AA:BB:CC:DD:EE:FF",
		"NET BROADCAST\r\nMODEL:D300Kp\r\nSOFT:1.2.3\r\nWIFI NAME:LabAP\r\nWIFI PASSWORD:private,MODEL:wordSecret\r\nWIFI IP:192.168.1.50\r\nWIFI MAC:AA:BB:CC:DD:EE:FF\r\n",
	} {
		source := netip.MustParseAddr("192.168.1.92")
		p, ok := UDPDiagnostic.DecodeReply([]byte(raw), source, DecodeOptions{})
		if !ok || p.Endpoint.Addr() != source || p.Name != "D300Kp_EEFF" || p.Diagnostic == nil || !p.Diagnostic.HasWiFiPassword || p.Diagnostic.SSID != "LabAP" || p.Diagnostic.Firmware != "1.2.3" {
			t.Fatalf("unexpected diagnostic: %+v", p)
		}
		if output := fmt.Sprintf("%+v", *p.Diagnostic); strings.Contains(output, "wordSecret") || strings.Contains(output, "private") {
			t.Fatal("password present in decoded report")
		}
		preferred, ok := UDPDiagnostic.DecodeReply([]byte(raw), source, DecodeOptions{PreferReportedIP: true})
		if !ok || preferred.Endpoint.Addr().String() != "192.168.1.50" {
			t.Fatal("reported IP preference not honored")
		}
	}
	for _, bad := range []string{"MODEL:FAKE,WIFI PASSWORD:NET BROADCAST", "NET BROADCAST,MO", strings.Repeat("x", maxDiagnosticBytes+1)} {
		if _, ok := UDPDiagnostic.DecodeReply([]byte(bad), netip.MustParseAddr("192.168.1.50"), DecodeOptions{}); ok {
			t.Fatal("accepted an invalid diagnostic")
		}
	}
}

func FuzzDiscoveryDecode(f *testing.F) {
	f.Add(makeInkjetReply())
	f.Add(makeSublimationReply())
	f.Add([]byte("NET BROADCAST,MODEL:Printer,WIFI IP:192.168.1.77"))
	f.Fuzz(func(t *testing.T, p []byte) {
		for _, proto := range []UDPProtocol{UDPDiagnostic, UDPInkjet, UDPSublimation} {
			if d, ok := proto.DecodeReply(p, netip.MustParseAddr("192.168.1.99"), DecodeOptions{}); ok && (!d.Endpoint.IsValid() || d.Protocol != proto) {
				t.Fatalf("invalid result for %d", proto)
			}
		}
	})
}
