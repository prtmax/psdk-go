package wifi

import (
	"errors"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/prtmax/psdk-go/fruits/wifi/args"
	"golang.org/x/text/encoding/simplifiedchinese"
)

type TextDialect uint8

const (
	UnknownDialect TextDialect = iota
	BluetoothAT
	TSPLWLAN
)

// InferTextDialect identifies WLAN, diagnostic, and Bluetooth AT commands.
func InferTextDialect(s string) TextDialect {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	for _, rule := range []struct {
		prefix  string
		dialect TextDialect
	}{{"BLUETOOTH ", BluetoothAT}, {"WLAN ", TSPLWLAN}, {"DIAGNOSTIC REPORT ", TSPLWLAN}} {
		if len(s) >= len(rule.prefix) && strings.EqualFold(s[:len(rule.prefix)], rule.prefix) {
			return rule.dialect
		}
	}
	return UnknownDialect
}

type TextEncoding uint8

const (
	GBK TextEncoding = iota // The reference SDK's firmware default.
	UTF8
)

// TextCommand is a Wi-Fi command line without its CRLF delimiter. Use the
// command constructors for values from users, or Raw for arbitrary wire bytes.
type TextCommand string

const (
	ATGetSSID      TextCommand = "BLUETOOTH GETSSID"
	ATGetPassword  TextCommand = "BLUETOOTH GETPASSWORD"
	ATGetLinkState TextCommand = "BLUETOOTH GETLINKSTATE"

	WLANSetDHCP TextCommand = "WLAN DHCP"
	WLANReset   TextCommand = "WLAN DEFAULT"

	WLANGetDHCP       TextCommand = "DIAGNOSTIC REPORT WIFIDHCP"
	WLANGetGateway    TextCommand = "DIAGNOSTIC REPORT WIFIGATEWAY"
	WLANGetIP         TextCommand = "DIAGNOSTIC REPORT WIFIIP"
	WLANGetMask       TextCommand = "DIAGNOSTIC REPORT WIFIMASK"
	WLANGetSSID       TextCommand = "DIAGNOSTIC REPORT WIFISSID"
	WLANGetPassword   TextCommand = "DIAGNOSTIC REPORT WIFIPWD"
	WLANGetRole       TextCommand = "DIAGNOSTIC REPORT WIFIROLE"
	WLANGetAPSSID     TextCommand = "DIAGNOSTIC REPORT APSSID"
	WLANGetAPPassword TextCommand = "DIAGNOSTIC REPORT APPASSWORD"
	WLANGetInfo       TextCommand = "DIAGNOSTIC REPORT WIFIINFO"
)

func (c TextCommand) Dialect() TextDialect { return InferTextDialect(string(c)) }

// AppendTextCommands validates and encodes a batch atomically. Commands use
// one CRLF each. Errors never include any credential values.
func AppendTextCommands(dst []byte, encoding TextEncoding, commands ...TextCommand) ([]byte, error) {
	if encoding != GBK && encoding != UTF8 {
		return dst, errors.New("unsupported Wi-Fi command encoding")
	}
	size, ascii := 0, true
	for _, cmd := range commands {
		if cmd.Dialect() == UnknownDialect || !utf8.ValidString(string(cmd)) || strings.ContainsAny(string(cmd), "\r\n\x00") {
			return dst, errors.New("invalid Wi-Fi command line")
		}
		if len(cmd) > math.MaxInt-size-len(dst)-2 {
			return dst, errors.New("Wi-Fi command batch is too large")
		}
		size += len(cmd) + 2
		ascii = ascii && isASCII(string(cmd))
	}
	if encoding == UTF8 || ascii {
		dst = slices.Grow(dst, size)
		for _, cmd := range commands {
			dst = append(dst, cmd...)
			dst = append(dst, '\r', '\n')
		}
		return dst, nil
	}
	var text strings.Builder
	text.Grow(size)
	for _, cmd := range commands {
		text.WriteString(string(cmd))
		text.WriteString("\r\n")
	}
	encoded, err := simplifiedchinese.GBK.NewEncoder().String(text.String())
	if err != nil {
		return dst, fmt.Errorf("Wi-Fi command cannot be encoded as GBK: %w", err)
	}
	return append(dst, encoded...), nil
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func validateCredential(label, value string, minSize, maxSize int, forbidden string) error {
	if !utf8.ValidString(value) || strings.ContainsAny(value, "\r\n\x00"+forbidden) {
		return fmt.Errorf("%s contains bytes unsupported by this Wi-Fi command", label)
	}
	if len(value) < minSize || len(value) > maxSize {
		return fmt.Errorf("%s must be %d to %d UTF-8 bytes", label, minSize, maxSize)
	}
	return nil
}

// ValidateSTACredentials checks lengths and characters for the comma-separated
// Bluetooth AT format. A zero-length password is valid for an open network.
func ValidateSTACredentials(ssid, password string) error {
	if err := validateCredential("SSID", ssid, 1, 32, ","); err != nil {
		return err
	}
	return validateCredential("Wi-Fi password", password, 0, 64, ",")
}

func ATSetSSID(ssid, password string) (TextCommand, error) {
	if err := ValidateSTACredentials(ssid, password); err != nil {
		return "", err
	}
	return TextCommand((&args.WSetSSID{Name: ssid, Password: password}).Clause().String()), nil
}

func WLANSetSSID(ssid string) (TextCommand, error) {
	if err := validateCredential("SSID", ssid, 0, 32, `"`); err != nil {
		return "", err
	}
	return TextCommand(`WLAN SSID "` + ssid + `"`), nil
}

func WLANSetPassword(password string) (TextCommand, error) {
	if err := validateCredential("Wi-Fi password", password, 0, 64, `"`); err != nil {
		return "", err
	}
	return TextCommand(`WLAN PWD "` + password + `"`), nil
}

func WLANSetIP(ip, mask, gateway netip.Addr) (TextCommand, error) {
	if !ip.Is4() || !mask.Is4() || !gateway.Is4() {
		return "", errors.New("WLAN IP requires an IPv4 address, mask, and gateway")
	}
	return TextCommand(`WLAN IP "` + ip.String() + `","` + mask.String() + `","` + gateway.String() + `"`), nil
}

func WLANSetRole(role uint8) TextCommand { return TextCommand("WLAN ROLE " + strconv.Itoa(int(role))) }

const DefaultAPAddress = "192.168.1.1"

// WLANSetAP configures access-point credentials. An unset IP uses the legacy
// WLAN LAP command default. A blank password omits that field on the wire.
func WLANSetAP(ssid, password string, ip netip.Addr) (TextCommand, error) {
	if err := ValidateSTACredentials(ssid, password); err != nil {
		return "", err
	}
	address := DefaultAPAddress
	if ip.IsValid() {
		if !ip.Is4() {
			return "", errors.New("WLAN LAP requires an IPv4 address")
		}
		address = ip.String()
	}
	if password == "" {
		return TextCommand("WLAN LAP " + ssid + "," + address), nil
	}
	return TextCommand("WLAN LAP " + ssid + "," + password + "," + address), nil
}

// QueueText appends validated and encoded text commands to an existing Wi-Fi job.
func (b *BasicWIFI) QueueText(encoding TextEncoding, commands ...TextCommand) error {
	data, err := AppendTextCommands(nil, encoding, commands...)
	if err == nil && len(data) != 0 {
		b.commander.PushBinaryWithNewline(data, false)
	}
	return err
}
