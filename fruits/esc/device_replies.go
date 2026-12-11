package esc

import (
	"bytes"
	"encoding/hex"
	"errors"
	"net"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrEmptyDeviceReply     = errors.New("empty ESC device reply")
	ErrTruncatedDeviceReply = errors.New("truncated ESC device reply")
	ErrMalformedDeviceReply = errors.New("malformed ESC device reply")
)

func replyBeforeNUL(data []byte) []byte {
	if i := bytes.IndexByte(data, 0); i >= 0 {
		return data[:i]
	}
	return data
}

// DecodeDeviceText decodes a NUL-padded UTF-8 Wi-Fi name or provisioning key.
// An explicitly empty value (a NUL byte) is distinct from a missing response.
func DecodeDeviceText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyDeviceReply
	}
	data = replyBeforeNUL(data)
	if !utf8.Valid(data) {
		return "", ErrMalformedDeviceReply
	}
	return strings.TrimSpace(string(data)), nil
}

func DecodeDeviceSerial(data []byte) (string, error) {
	v, err := DecodeDeviceText(data)
	return strings.TrimSpace(strings.TrimPrefix(v, "PRINTER_SN ")), err
}

type WiFiState byte

const (
	WiFiDisconnected WiFiState = iota
	WiFiConnected
	WiFiCloudConnected
	WiFiUnknown WiFiState = 0xff
)

type WiFiStatus struct {
	State   WiFiState
	Mode    byte
	HasMode bool
}

func DecodeWiFiStatus(data []byte) (WiFiStatus, error) {
	result := WiFiStatus{State: WiFiUnknown}
	if len(data) == 0 {
		return result, ErrEmptyDeviceReply
	}
	if len(data) <= 2 && data[0] <= 0x0f {
		if len(data) == 2 {
			result.Mode, result.HasMode = data[0], true
		}
		if code := data[len(data)-1]; code <= byte(WiFiCloudConnected) {
			result.State = WiFiState(code)
			return result, nil
		}
		return result, ErrMalformedDeviceReply
	}
	v, err := DecodeDeviceText(data)
	if err != nil {
		return result, err
	}
	switch strings.ToUpper(v) {
	case "0", "00", "DISCONNECTED", "OFFLINE", "IDLE":
		result.State = WiFiDisconnected
	case "1", "01", "CONNECTED", "WIFI_CONNECTED":
		result.State = WiFiConnected
	case "2", "02", "CLOUD_CONNECTED":
		result.State = WiFiCloudConnected
	default:
		return result, ErrMalformedDeviceReply
	}
	return result, nil
}

func DecodeDeviceMAC(data []byte) ([6]byte, error) {
	if len(data) == 0 {
		return [6]byte{}, ErrEmptyDeviceReply
	}
	if len(data) < 6 {
		return [6]byte{}, ErrTruncatedDeviceReply
	}
	if len(bytes.TrimRight(data[6:], "\x00")) == 0 {
		return [6]byte(data[:6]), nil
	}
	data = replyBeforeNUL(data)
	if len(data) == 6 {
		return [6]byte(data), nil
	}
	if len(data) < 12 || !utf8.Valid(data) {
		return [6]byte{}, ErrMalformedDeviceReply
	}
	var mac [6]byte
	v := strings.TrimSpace(string(data))
	if len(v) == 12 {
		if _, err := hex.Decode(mac[:], []byte(v)); err == nil {
			return mac, nil
		}
	} else if addr, err := net.ParseMAC(v); err == nil && len(addr) == 6 && len(v) == 17 {
		return [6]byte(addr), nil
	}
	return [6]byte{}, ErrMalformedDeviceReply
}

func replyControl(b byte) bool { return b < 32 && b != '\t' && b != '\r' && b != '\n' }

// DecodeDeviceVersion returns the displayed version and whether the reply is
// numeric bytes rather than text. preferBinary removes heuristics on devices
// known to use binary versions, including printable version byte values.
func DecodeDeviceVersion(data []byte, preferBinary bool) (version string, binary bool, err error) {
	if len(data) == 0 || !preferBinary && len(data) == 1 && data[0] == 0 {
		return "", false, ErrEmptyDeviceReply
	}
	binary = preferBinary
	if !binary && len(data) <= 4 {
		for _, b := range data {
			if b != 0 && (data[0] == 0 || replyControl(b)) {
				binary = true
				break
			}
		}
	}
	if binary {
		if len(data) < 2 {
			return "", true, ErrTruncatedDeviceReply
		}
		if len(data) > 4 {
			return "", true, ErrMalformedDeviceReply
		}
		var tmp [15]byte
		v := tmp[:0]
		for i, b := range data {
			if i != 0 {
				v = append(v, '.')
			}
			v = strconv.AppendUint(v, uint64(b), 10)
		}
		return string(v), true, nil
	}
	for _, b := range replyBeforeNUL(data) {
		if replyControl(b) {
			return "", false, ErrMalformedDeviceReply
		}
	}
	v, err := DecodeDeviceText(data)
	if err == nil && v == "" {
		err = ErrEmptyDeviceReply
	}
	return v, false, err
}

type DeviceACK struct {
	OK      bool
	Code    byte
	HasCode bool
}

// DecodeDeviceACK recognizes text and legacy binary replies without treating
// arbitrary printable messages containing "OK" as success.
func DecodeDeviceACK(data []byte) (DeviceACK, error) {
	switch len(data) {
	case 0:
		return DeviceACK{}, ErrEmptyDeviceReply
	case 1:
		b := data[0]
		if b == 0xaa || replyControl(b) {
			return DeviceACK{b == 0xaa || b == 0, b, true}, nil
		}
	case 2:
		if data[0] <= 0x0f && replyControl(data[0]) {
			return DeviceACK{data[1] == 0, data[1], true}, nil
		}
	}
	trimmed := bytes.TrimRight(data, "\x00\t\r\n ")
	if len(trimmed) > 2 && (replyControl(trimmed[0]) || !utf8.Valid(trimmed)) {
		for i, b := range trimmed {
			if b < 0x80 && !replyControl(b) && b != '\t' && b != '\r' && b != '\n' && b != ' ' {
				if i > 0 && bytes.EqualFold(trimmed[i:], []byte("OK")) {
					return DeviceACK{OK: true}, nil
				}
				return DeviceACK{}, ErrMalformedDeviceReply
			}
		}
		return DeviceACK{}, ErrMalformedDeviceReply
	}
	if len(trimmed) > 0 && trimmed[0] == 0 {
		return DeviceACK{}, ErrMalformedDeviceReply
	}
	v, err := DecodeDeviceText(data)
	if err != nil {
		return DeviceACK{}, err
	}
	switch v = strings.ToUpper(v); v {
	case "":
		return DeviceACK{}, ErrEmptyDeviceReply
	case "OK":
		return DeviceACK{OK: true}, nil
	case "ER", "ER1", "ER2", "ER3", "ERR", "NG":
		return DeviceACK{}, nil
	default:
		for _, failure := range [...]string{"NOT OK", "NOK", "ERROR", "FAIL"} {
			if strings.Contains(v, failure) {
				return DeviceACK{}, nil
			}
		}
		return DeviceACK{}, ErrMalformedDeviceReply
	}
}
