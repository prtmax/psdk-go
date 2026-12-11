package inkjet

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"unicode/utf8"
)

const XSLStreamOpen = UEL + "@PJL ENTER LANGUAGE=XSL\r\n"

type QueryKey string

const (
	QueryProductModel    QueryKey = "PRODUCT MODEL"
	QuerySerialNumber    QueryKey = "SERIAL NUMBER"
	QueryPrinterName     QueryKey = "PRINTER NAME"
	QueryFirmwareVersion QueryKey = "FIRMWARE VERSION"
	QueryPrintedTimes    QueryKey = "PRINTED TIMES"
	QueryStatusUpdate    QueryKey = "STATUS UPDATE"
	QueryConsumableInfo  QueryKey = "CONSUMABLE INFO"
	QueryBatteryStatus   QueryKey = "BATTERY STATUS"
	QueryWiFiSTAEnable   QueryKey = "WIFI STA ENABLE"
	QueryWiFiSTAConfig   QueryKey = "WIFI STA CFG"
	QueryWiFiSTAIPv4     QueryKey = "WIFI STA IPV4"
	QueryWiFiSTALinked   QueryKey = "WIFI STA LINKED"
	QueryWiFiSAPEnable   QueryKey = "WIFI SAP ENABLE"
	QueryWiFiSAPConfig   QueryKey = "WIFI SAP CFG"
	QueryWiFiSAPIPv4     QueryKey = "WIFI SAP IPV4"
	QueryBLEEnable       QueryKey = "BLE DEVICE ENABLE"
	QueryBLEName         QueryKey = "BLE DEVICE NAME"
	QueryPowerSave       QueryKey = "POWER SAVE"
	QueryPowerSleep      QueryKey = "POWER SLEEP"
	QueryLanguage        QueryKey = "LANGUAGE CODE"
)

func XSLDeviceInfoQuery() []byte {
	out, _ := AppendXSLQuery(nil, QueryProductModel, QuerySerialNumber, QueryPrinterName, QueryFirmwareVersion,
		QueryPrintedTimes, QueryStatusUpdate, QueryConsumableInfo, QueryBatteryStatus)
	return out
}

// AppendXSLQuery supports known keys and future keys using the same wire
// syntax. It rejects embedded command delimiters before appending anything.
func AppendXSLQuery(dst []byte, keys ...QueryKey) ([]byte, error) {
	if len(keys) == 0 {
		return dst, errors.New("XSL query requires at least one key")
	}
	for _, key := range keys {
		if !validPJL(string(key)) || strings.ContainsRune(string(key), '=') {
			return dst, errors.New("invalid XSL query key")
		}
	}
	dst = append(dst, XSLStreamOpen...)
	dst = append(dst, "@PJL XQUERY START\r\n"...)
	for _, key := range keys {
		dst = append(dst, "@PJL "...)
		dst = append(dst, key...)
		dst = append(dst, "=?\r\n"...)
	}
	return append(dst, "@PJL XQUERY END\r\n"+UEL...), nil
}

func validPJL(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && validPJLValue(s)
}

func validPJLValue(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] == 0x7f {
			return false
		}
	}
	return true
}

func AppendXSLSet(dst []byte, lines ...string) ([]byte, error) {
	if len(lines) == 0 {
		return dst, errors.New("XSL set requires at least one line")
	}
	for _, line := range lines {
		if !validPJL(line) || strings.HasPrefix(line, "@PJL ") {
			return dst, errors.New("invalid XSL set line")
		}
	}
	dst = append(dst, XSLStreamOpen+"@PJL XSET START\r\n"...)
	for _, line := range lines {
		dst = append(dst, "@PJL "...)
		dst = append(dst, line...)
		dst = append(dst, "\r\n"...)
	}
	return append(dst, "@PJL XSET END\r\n"+UEL...), nil
}

func AppendXSLPushControl(dst []byte, enabled bool) []byte {
	dst = append(dst, XSLStreamOpen...)
	for _, field := range [...]string{"DEVICE", "JOB", "PAGE", "CONSUMABLE"} {
		dst = append(dst, "@PJL "...)
		dst = append(dst, field...)
		dst = append(dst, " STATUS="...)
		dst = append(dst, onOff(enabled)...)
		dst = append(dst, "\r\n"...)
	}
	return append(dst, UEL...)
}

func onOff(enabled bool) string {
	if enabled {
		return "ON"
	}
	return "OFF"
}

type WiFiInterface byte

const (
	WiFiStation WiFiInterface = iota
	WiFiAccessPoint
)

func (m WiFiInterface) name() (string, error) {
	switch m {
	case WiFiStation:
		return "WIFI STA", nil
	case WiFiAccessPoint:
		return "WIFI SAP", nil
	default:
		return "", errors.New("invalid XSL Wi-Fi interface")
	}
}

func XSLWiFiConfiguration(mode WiFiInterface, ssid, password string) ([]byte, error) {
	p, err := mode.name()
	if err != nil {
		return nil, err
	}
	for _, v := range [2]string{ssid, password} {
		if len(v) == 0 || len(v) > 64 || !validPJLValue(v) || strings.ContainsRune(v, '"') {
			return nil, errors.New("invalid XSL Wi-Fi credential")
		}
	}
	return AppendXSLSet(nil, p+` CFG="`+ssid+`","`+password+`"`)
}

func XSLWiFiEnable(mode WiFiInterface, enabled bool) ([]byte, error) {
	p, err := mode.name()
	if err != nil {
		return nil, err
	}
	return AppendXSLSet(nil, p+" ENABLE="+onOff(enabled))
}

func XSLWiFiIPv4(mode WiFiInterface, addr netip.Addr) ([]byte, error) {
	p, err := mode.name()
	if err != nil {
		return nil, err
	}
	if !addr.Is4() {
		return nil, errors.New("XSL Wi-Fi configuration requires IPv4")
	}
	return AppendXSLSet(nil, p+" IPV4="+addr.String())
}

func XSLPower(save bool, sleepMinutes uint32) ([]byte, error) {
	return AppendXSLSet(nil, "POWER SAVE="+onOff(save), "POWER SLEEP="+strconv.FormatUint(uint64(sleepMinutes), 10))
}

type XSLAction string

const (
	NozzleClean      XSLAction = "NOZZLE CLEAN"
	NozzleDeepClean  XSLAction = "NOZZLE DEEP CLEAN"
	NozzleTest       XSLAction = "NOZZLE TEST"
	NozzleAdjust     XSLAction = "NOZZLE ADJUST"
	FactoryRestore   XSLAction = "FACTORY RESTORE"
	PrintDemo        XSLAction = "PRINT DEMO"
	PrintPrinterInfo XSLAction = "PRINT PRINTER INFO"
	PrintNetworkInfo XSLAction = "PRINT NETWORK INFO"
)

func XSLMaintenance(action XSLAction) ([]byte, error) {
	switch action {
	case NozzleClean, NozzleDeepClean, NozzleTest, NozzleAdjust, FactoryRestore, PrintDemo, PrintPrinterInfo, PrintNetworkInfo:
		return AppendXSLSet(nil, string(action))
	default:
		return nil, errors.New("invalid XSL maintenance action")
	}
}

func XSLNozzleWet(hours byte) ([]byte, error) {
	switch hours {
	case 0, 1, 4, 8:
		return AppendXSLSet(nil, "NOZZLE WET="+strconv.Itoa(int(hours)))
	default:
		return nil, errors.New("invalid XSL nozzle wet interval")
	}
}

func XSLLanguage(language string) ([]byte, error) {
	switch language {
	case "ENGLISH", "CHINESE":
		return AppendXSLSet(nil, "LANGUAGE CODE="+language)
	default:
		return nil, errors.New("invalid XSL printer language")
	}
}

type XSLAck struct{ Query, Set, OK, Fail, StartUEL, EndUEL bool }

// ParseXSLAck reports transport markers separately from the device ACK.
func ParseXSLAck(raw string) XSLAck {
	raw = strings.TrimSpace(raw)
	a := XSLAck{StartUEL: strings.HasPrefix(raw, UEL), EndUEL: strings.HasSuffix(raw, UEL) && len(raw) >= 2*len(UEL)}
	walkXSLLines(raw, func(line string) {
		switch strings.ToUpper(line) {
		case "@PJL XQUERY OK":
			a.Query, a.OK = true, true
		case "@PJL XQUERY FAIL":
			a.Query, a.Fail = true, true
		case "@PJL XSET OK":
			a.Set, a.OK = true, true
		case "@PJL XSET FAIL":
			a.Set, a.Fail = true, true
		}
	})
	a.OK = a.OK && !a.Fail && a.Query != a.Set
	return a
}

func walkXSLLines(raw string, consume func(string)) {
	raw = strings.TrimSuffix(strings.TrimPrefix(raw, UEL), UEL)
	for raw != "" {
		var line string
		line, raw, _ = strings.Cut(raw, "\n")
		if line = strings.TrimSpace(line); line != "" {
			consume(line)
		}
	}
}

func pjlField(line string) (string, string, bool) {
	if len(line) < 5 || !strings.EqualFold(line[:5], "@PJL ") {
		return "", "", false
	}
	key, value, ok := strings.Cut(line[5:], "=")
	if !ok || strings.TrimSpace(key) == "" {
		return "", "", false
	}
	return strings.ToUpper(strings.TrimSpace(key)), strings.TrimSpace(value), true
}

// XSLQueryResult exposes ordinary fields through Values. Credential values
// are never retained; Wi-Fi CFG entries contain the SSID and a redaction.
type XSLQueryResult struct {
	Values map[QueryKey]string
}

func ParseXSLQuery(raw string) (XSLQueryResult, error) {
	a := ParseXSLAck(raw)
	if !a.StartUEL || !a.EndUEL || !a.Query || !a.OK {
		return XSLQueryResult{}, fmt.Errorf("invalid or failed XSL query response: %+v", a)
	}
	r := XSLQueryResult{Values: make(map[QueryKey]string)}
	walkXSLLines(strings.TrimSpace(raw), func(line string) {
		k, v, ok := pjlField(line)
		if ok && k != "ENTER LANGUAGE" {
			r.Values[QueryKey(k)] = redactXSLField(k, v)
		}
	})
	return r, nil
}

func redactXSLField(k, v string) string {
	if k == string(QueryWiFiSTAConfig) || k == string(QueryWiFiSAPConfig) {
		if strings.HasPrefix(v, `"`) {
			if _, i, ok := strings.Cut(v[1:], `"`); ok && strings.HasPrefix(strings.TrimSpace(i), ",") {
				return v[:len(v)-len(i)] + `,"[REDACTED]"`
			}
		}
		return `"[REDACTED]"`
	}
	for _, part := range [...]string{"PASSWORD", "PASSWD", "PWD", "PSK", "SECRET", "TOKEN"} {
		if strings.Contains(k, part) && v != "" {
			return `"[REDACTED]"`
		}
	}
	return v
}
