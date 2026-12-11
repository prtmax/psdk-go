// Package network implements LAN transports and discovery for PSDK printers.
package network

import (
	"bytes"
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// UDPProtocol identifies an on-wire printer discovery protocol by its target port.
type UDPProtocol uint16

const (
	UDPSublimation UDPProtocol = 1901
	UDPInkjet      UDPProtocol = 4201
	UDPDiagnostic  UDPProtocol = 22368

	InkjetMulticastGroup = "224.0.1.55"
	RawPrintPort         = 9100
	DiagnosticProbe      = "DIAGNOSTIC REPORT NETBROADCAST\r\n"
	InkjetProbe          = "\x2e\x2c\x3a\x01\x00\x00"
	SublimationProbe     = "\xff\x01\x01\x02"
)

func (p UDPProtocol) probe() (wire string, bindPort uint16) {
	switch p {
	case UDPDiagnostic:
		return DiagnosticProbe, 22369
	case UDPInkjet:
		return InkjetProbe, 65534
	case UDPSublimation:
		return SublimationProbe, uint16(UDPSublimation)
	default:
		return "", 0
	}
}

// AppendProbe encodes a discovery datagram without opening a socket.
func (p UDPProtocol) AppendProbe(dst []byte) ([]byte, error) {
	wire, _ := p.probe()
	if wire == "" {
		return dst, fmt.Errorf("unsupported printer discovery protocol %d", p)
	}
	return append(dst, wire...), nil
}

type Printer struct {
	Endpoint                 netip.AddrPort
	Source, ReportedIP       netip.Addr
	Protocol                 UDPProtocol
	Model, Name, Serial, MAC string
	ChecksumValid            bool // Meaningful only for UDP 1901.
	Diagnostic               *Diagnostic
}

// DecodeOptions selects explicit firmware compatibility rules. The zero value
// requires a valid checksum for UDP 1901 and prefers the source for UDP 22368.
type DecodeOptions struct {
	AllowInvalidChecksum bool
	PreferReportedIP     bool
	RequireUsableSource  bool
}

// DecodeReply decodes a single reply. False means the datagram is unrelated or
// malformed, or it provides no usable IPv4 printer address.
func (p UDPProtocol) DecodeReply(data []byte, source netip.Addr, opts DecodeOptions) (Printer, bool) {
	source = source.Unmap()
	if opts.RequireUsableSource && !usablePrinterIP(source) {
		return Printer{}, false
	}
	result := Printer{Protocol: p, Source: source}
	switch p {
	case UDPDiagnostic:
		d, ok := parseDiagnostic(data)
		if !ok {
			return Printer{}, false
		}
		result.Diagnostic, result.Model, result.MAC = &d, d.Model, d.WiFi.MAC
		if result.MAC == "" {
			result.MAC = d.WLAN.MAC
		}
		result.Name = printerName(result.Model, result.MAC)
		result.ReportedIP = firstUsable(parseIP(d.WiFi.IP), parseIP(d.WLAN.IP))
	case UDPInkjet:
		if len(data) < 109 {
			return Printer{}, false
		}
		result.ReportedIP = netip.AddrFrom4([4]byte(data[72:76]))
		result.Model = printerField(data[12:32])
		result.Serial = printerField(data[60:70])
		result.Name = printerField(data[84:109])
	case UDPSublimation:
		if len(data) < 35 || data[0] != 0xff {
			return Printer{}, false
		}
		var sum byte
		for _, b := range data[:len(data)-1] {
			sum += b
		}
		result.ChecksumValid = sum == data[len(data)-1]
		if !result.ChecksumValid && !opts.AllowInvalidChecksum {
			return Printer{}, false
		}
		result.ReportedIP = netip.AddrFrom4([4]byte{data[8], data[7], data[6], data[5]})
		mac := [...]byte{data[14], data[13], data[12], data[11], data[10], data[9]}
		result.MAC = net.HardwareAddr(mac[:]).String()
		result.Model = printerField(data[19:min(35, len(data)-1)])
		result.Name = printerName(result.Model, result.MAC)
	default:
		return Printer{}, false
	}
	address := firstUsable(result.ReportedIP, source)
	if p == UDPDiagnostic && !opts.PreferReportedIP {
		address = firstUsable(source, result.ReportedIP)
	}
	if !address.IsValid() {
		return Printer{}, false
	}
	result.Endpoint = netip.AddrPortFrom(address, RawPrintPort)
	if result.Name == "" {
		result.Name = result.Model
		if result.Name == "" {
			result.Name = address.String()
		}
	}
	return result, true
}

func printerField(data []byte) string {
	if i := bytes.IndexByte(data, 0); i >= 0 {
		data = data[:i]
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(data), "\uFFFD"))
}

var macSeparators = strings.NewReplacer(":", "", "-", "")

func printerName(model, mac string) string {
	if model == "" || mac == "" {
		return model
	}
	compact := strings.ToUpper(macSeparators.Replace(mac))
	if compact == "" {
		return model
	}
	return model + "_" + compact[max(0, len(compact)-4):]
}

func parseIP(text string) netip.Addr {
	ip, _ := netip.ParseAddr(text)
	return ip.Unmap()
}

func usablePrinterIP(ip netip.Addr) bool {
	if !ip.Is4() {
		return false
	}
	a := ip.As4()[0]
	return a != 0 && a != 127 && a < 224
}

func firstUsable(a, b netip.Addr) netip.Addr {
	if usablePrinterIP(a) {
		return a
	}
	if usablePrinterIP(b) {
		return b
	}
	return netip.Addr{}
}
