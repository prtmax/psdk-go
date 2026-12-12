package inkjet

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	ACLStreamOpen           = UEL + "@PJL ENTER LANGUAGE=ACL\r\n"
	ACLMagic         uint16 = 0x00ac
	ACLQuery         uint16 = 23
	ACLWiFiConfig    uint16 = 24
	ACLHeaderSize           = 16
	ACLWiFiSlotSize         = 64
	ACLWiFiFrameSize        = len(ACLStreamOpen) + ACLHeaderSize + 2*ACLWiFiSlotSize + len(UEL)
	ACLMinATTMTU            = ACLWiFiFrameSize + 3
)

func AppendACL(dst []byte, cmd uint16, payload []byte) ([]byte, error) {
	if len(payload) > math.MaxUint16 {
		return dst, errors.New("inkjet ACL payload is too large")
	}
	dst = slices.Grow(dst, len(ACLStreamOpen)+ACLHeaderSize+len(payload)+len(UEL))
	dst = append(dst, ACLStreamOpen...)
	start := len(dst)
	dst = append(dst, make([]byte, ACLHeaderSize)...)
	put := binary.LittleEndian
	put.PutUint16(dst[start:], ACLMagic)
	put.PutUint16(dst[start+2:], cmd)
	put.PutUint16(dst[start+4:], uint16(len(payload)))
	dst = append(dst, payload...)
	return append(dst, UEL...), nil
}

// AppendACLWiFi emits two fixed 64-byte UTF-8 slots. The returned frame
// contains credentials; clear the caller-owned byte buffer after sending it.
func AppendACLWiFi(dst []byte, ssid, password string, rejectControls bool) ([]byte, error) {
	for _, value := range [2]string{ssid, password} {
		if len(value) == 0 || len(value) > ACLWiFiSlotSize || !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 || (rejectControls && strings.ContainsAny(value, "\r\n")) {
			return dst, errors.New("invalid inkjet ACL Wi-Fi credential")
		}
	}
	var payload [2 * ACLWiFiSlotSize]byte
	copy(payload[:ACLWiFiSlotSize], ssid)
	copy(payload[ACLWiFiSlotSize:], password)
	out, err := AppendACL(dst, ACLWiFiConfig, payload[:])
	clear(payload[:])
	return out, err
}

type ACLResponse struct {
	Command uint16
	Success bool
}

// DecodeACLResponse requires a valid ACL marker, a single boolean status byte,
// and (when nonzero) the expected command number.
func DecodeACLResponse(p []byte, expected uint16) (ACLResponse, error) {
	if len(p) != ACLHeaderSize || binary.LittleEndian.Uint16(p) != ACLMagic || binary.LittleEndian.Uint16(p[4:]) != 1 || p[6] > 1 {
		return ACLResponse{}, errors.New("malformed inkjet ACL response")
	}
	cmd := binary.LittleEndian.Uint16(p[2:])
	if expected != 0 && expected != cmd {
		return ACLResponse{}, errors.New("inkjet ACL response command does not match")
	}
	return ACLResponse{cmd, p[6] == 1}, nil
}
