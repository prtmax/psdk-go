package network

import (
	"strings"
)

const maxDiagnosticBytes = 8192

type DiagnosticInterface struct {
	IP, Subnet, Gateway, MAC string
	DHCP                     bool
}

// Diagnostic stores nonsecret fields from the UDP 22368 report. Password
// bytes are never returned, including through formatted output or errors.
type Diagnostic struct {
	Model, Firmware, Hostname, SSID         string
	Ribbon, PaperBox, Battery, SocketStatus string
	WLAN, WiFi                              DiagnosticInterface
	HasWiFiPassword                         bool
}

func parseDiagnostic(data []byte) (Diagnostic, bool) {
	var d Diagnostic
	if len(data) == 0 || len(data) > maxDiagnosticBytes {
		return d, false
	}
	text := strings.TrimSpace(strings.ToValidUTF8(string(data), "\uFFFD"))
	stop := strings.IndexAny(text, ",\r\n")
	if stop < 0 {
		return d, false
	}
	if header := strings.TrimSpace(text[:stop]); header != "NET BROADCAST" && !strings.HasPrefix(header, "NET BROADCAST ") {
		return d, false
	}
	lineMode := text[stop] != ','
	var seen uint32
	for chunk := text[stop+1:]; len(chunk) > 0; {
		i := len(chunk)
		if lineMode {
			if n := strings.IndexAny(chunk, "\r\n"); n >= 0 {
				i = n
			}
		} else if n := diagnosticFieldEnd(chunk); n >= 0 {
			i = n
		}
		key, value, ok := strings.Cut(chunk[:i], ":")
		if ok {
			d.set(strings.TrimSpace(key), strings.TrimSpace(value), &seen)
		}
		if i == len(chunk) {
			break
		}
		chunk = strings.TrimLeft(chunk[i+1:], ",\r\n")
	}
	return d, seen != 0
}

// In comma reports the next separator must introduce a key: commas can be
// part of an SSID or password. CRLF packets are split only at line boundaries.
func diagnosticFieldEnd(s string) int {
	for at := 0; at < len(s); {
		i := strings.IndexAny(s[at:], ",\r\n")
		if i < 0 {
			break
		}
		at += i
		if s[at] != ',' {
			return at
		}
		tail := strings.TrimLeft(s[at+1:], " \t")
		for j, c := range []byte(tail) {
			if j == 0 && (c < 'A' || c > 'Z') {
				break
			}
			if c == ':' {
				return at
			}
			if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ' ') {
				break
			}
		}
		at++
	}
	return -1
}

func (d *Diagnostic) set(key, value string, seen *uint32) {
	// Recognize only printer-defined fields. Keeping the first value matches
	// the reference parser even when firmware emits repeated fields.
	var field *string
	var flag *bool
	var index uint
	switch key {
	case "MODEL":
		field, index = &d.Model, 0
	case "SOFT":
		field, index = &d.Firmware, 1
	case "WLAN HOSTNAME":
		field, index = &d.Hostname, 2
	case "WIFI NAME":
		field, index = &d.SSID, 3
	case "WRIBBON CARTRIDGE":
		field, index = &d.Ribbon, 4
	case "PAPER BOX":
		field, index = &d.PaperBox, 5
	case "BATTERY LEVEL":
		field, index = &d.Battery, 6
	case "SORKET STATUS", "SOCKET STATUS":
		field, index = &d.SocketStatus, 7
	case "WIFI PASSWORD":
		// Do not keep a slice referencing the original report.
		d.HasWiFiPassword = d.HasWiFiPassword || value != ""
		return
	default:
		var iface *DiagnosticInterface
		switch {
		case strings.HasPrefix(key, "WLAN "):
			iface, index = &d.WLAN, 8
		case strings.HasPrefix(key, "WIFI "):
			iface, index = &d.WiFi, 13
		default:
			return
		}
		switch key[5:] {
		case "IP":
			field = &iface.IP
		case "SUBNET":
			field, index = &iface.Subnet, index+1
		case "GATEWAY":
			field, index = &iface.Gateway, index+2
		case "MAC":
			field, index = &iface.MAC, index+3
		case "DHCP":
			flag, index = &iface.DHCP, index+4
		default:
			return
		}
	}
	bit := uint32(1) << index
	if *seen&bit != 0 {
		return
	}
	*seen |= bit
	if field != nil {
		*field = strings.Clone(value)
	} else {
		*flag = value != "" && !strings.EqualFold(value, "OFF")
	}
}
