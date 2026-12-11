// Package sublimation implements the binary dye-sublimation printer protocol.
package sublimation

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"slices"
)

const RPCHeaderSize = 8
const MaxRPCResponsePayload = 1 << 20

// Opcode is the four-byte command prefix, including its selector.
type Opcode string

const (
	GetPrinterStatus      Opcode = "\x1c\x41\x50\x00"
	GetConsumablesInfo    Opcode = "\x1c\x41\x4f\x00"
	GetCardPosition       Opcode = "\x1c\xaa\x8c\x00"
	GetPrinterSensor      Opcode = "\x1f\x54\x02\x00"
	GetPrinterInfo        Opcode = "\x1c\xaa\x83\x00"
	GetPrintCardCount     Opcode = "\x1c\xaa\x88\x00"
	GetModelID            Opcode = "\x1c\x72\x81\x00"
	GetVersionInfo1       Opcode = "\x1c\x72\x49\x00"
	GetVersionInfo2       Opcode = "\x1c\x72\x49\x02"
	GetCardSetting        Opcode = "\x1c\x72\x43\x00"
	GetNetworkSetting1    Opcode = "\x1c\x72\x45\x00"
	GetNetworkSetting2    Opcode = "\x1c\x72\x45\x01"
	GetFrontImageSetting  Opcode = "\x1c\x72\x47\x00"
	GetBackImageSetting   Opcode = "\x1c\x72\x47\x01"
	GetPrinterSetting     Opcode = "\x1c\x72\x50\x00"
	GetEDSSetting         Opcode = "\x1c\x72\x50\x02"
	GetConsumablesSetting Opcode = "\x1c\x72\x52\x00"
	GetMaintainSetting1   Opcode = "\x1c\x72\x4d\x01"
	GetMaintainSetting4   Opcode = "\x1c\x72\x4d\x04"
	GetMaintainSetting5   Opcode = "\x1c\x72\x4d\x05"
	GetMaintainSetting6   Opcode = "\x1c\x72\x4d\x06"
)

func BuildQuery(op Opcode) ([]byte, error) {
	if len(op) != 4 {
		return nil, errors.New("sublimation opcode must be four bytes")
	}
	switch op {
	case GetPrinterSensor:
		return []byte(string(op) + "\x7f\xff\xff"), nil
	case GetCardPosition:
		return frame(op, 8), nil
	case GetPrinterInfo, GetPrintCardCount:
		return frame(op, 16), nil
	default:
		return frame(op, 0), nil
	}
}

func BuildSerialNumberQuery(flag byte) []byte { return []byte{0x1f, 0x52, 0x09, flag} }

// AppendRPC appends a standard command with a little-endian payload length.
func AppendRPC(dst []byte, op Opcode, payload []byte) ([]byte, error) {
	if len(op) != 4 || uint64(len(payload)) > math.MaxUint32 || len(payload) > math.MaxInt-RPCHeaderSize-len(dst) {
		return dst, errors.New("invalid sublimation command size")
	}
	dst = slices.Grow(dst, RPCHeaderSize+len(payload))
	dst = append(dst, op...)
	dst = binary.LittleEndian.AppendUint32(dst, uint32(len(payload)))
	return append(dst, payload...), nil
}

func frame(op Opcode, size int) []byte {
	out := make([]byte, RPCHeaderSize+size)
	copy(out, op)
	binary.LittleEndian.PutUint32(out[4:], uint32(size))
	return out
}

type Framing byte

const (
	Adaptive Framing = iota
	Standard
	Fixed4
	Fixed8
	PrinterSensor
	SerialAuto
	SerialLegacy
	SerialExtended
	ModelID
)

func IsSixByteSerialHeader(p []byte) bool {
	return len(p) >= 6 && bytes.HasPrefix(p, []byte("\x1f\x52\x09")) &&
		((p[4] != 0 && p[5] == 0) || (p[3] != 0 && p[4] == 0 && p[5] == 0))
}

// FrameLength reports the length of the first complete response, or zero for
// a fragment. Use SerialLegacy or SerialExtended when the printer layout is
// known; the wire prefix is ambiguous without the model or a heuristic.
func FrameLength(p []byte, fmtMode Framing) (int, error) {
	if fmtMode == Adaptive {
		if len(p) < 4 {
			return 0, nil
		}
		switch string(p[:3]) {
		case "\x1f\x54\x04":
			if p[3] == 0 {
				fmtMode = Fixed4
			} else {
				fmtMode = Standard
			}
		case "\x1c\xaa\x8c":
			fmtMode = Fixed8
		case "\x1f\x54\x02":
			fmtMode = PrinterSensor
		case "\x1f\x52\x09":
			fmtMode = SerialAuto
		case "\x1c\x72\x81":
			fmtMode = ModelID
		default:
			fmtMode = Standard
		}
	}
	var header, limit int
	var size uint32
	switch fmtMode {
	case Fixed4:
		header = 4
	case Fixed8:
		header = 8
	case Standard:
		header, limit = 8, MaxRPCResponsePayload
		if len(p) < header {
			return 0, nil
		}
		size = binary.LittleEndian.Uint32(p[4:8])
	case ModelID:
		header, limit = 6, 4096
		if len(p) < header {
			return 0, nil
		}
		size = uint32(binary.LittleEndian.Uint16(p[4:6]))
	case PrinterSensor:
		if len(p) < 4 {
			return 0, nil
		}
		if !bytes.HasPrefix(p, []byte("\x1f\x54\x02")) {
			return FrameLength(p, Standard)
		}
		header = 13
		if p[3] == 0 {
			if len(p) < 8 {
				return 0, nil
			}
			n := binary.LittleEndian.Uint32(p[4:8])
			if n >= 5 && n <= 256 {
				header, limit, size = 8, 256, n
			}
		}
	case SerialLegacy, SerialExtended, SerialAuto:
		header, limit = 5, 4096
		if fmtMode == SerialExtended || (fmtMode == SerialAuto && IsSixByteSerialHeader(p)) {
			header++
		}
		if len(p) < header {
			return 0, nil
		}
		if !bytes.HasPrefix(p, []byte("\x1f\x52\x09")) {
			return 0, errors.New("invalid serial-number reply prefix")
		}
		size = uint32(binary.LittleEndian.Uint16(p[header-2 : header]))
		// A five-byte prefix with a nonzero legacy low byte may still be extended.
		if fmtMode == SerialAuto && len(p) == 5 && size != 0 {
			return 0, nil
		}
	default:
		return 0, errors.New("unknown sublimation response format")
	}
	if size > uint32(limit) {
		return 0, fmt.Errorf("sublimation response payload %d exceeds %d bytes", size, limit)
	}
	total := header + int(size)
	if len(p) < total {
		return 0, nil
	}
	return total, nil
}

// MatchResponse treats read/write setting opcodes as a pair but never mixes
// selectors (e.g. NetworkSetting1 vs NetworkSetting2). Other families may
// return a status byte in the selector position.
func MatchResponse(req, reply []byte) bool {
	if len(req) < 4 || len(reply) < 4 || req[0] != reply[0] || req[2] != reply[2] {
		return false
	}
	isSetting := func(b byte) bool { return b == 0x72 || b == 0x77 }
	if req[0] == 0x1c && isSetting(req[1]) && isSetting(reply[1]) {
		return req[3] == reply[3]
	}
	return req[1] == reply[1]
}

func AppendReversedIPv4(dst []byte, addr netip.Addr) ([]byte, error) {
	if !addr.Is4() {
		return dst, errors.New("expected native IPv4 address")
	}
	a := addr.As4()
	return append(dst, a[3], a[2], a[1], a[0]), nil
}

func DecodeReversedIPv4(p []byte) (netip.Addr, error) {
	if len(p) < 4 {
		return netip.Addr{}, errors.New("truncated reversed IPv4 address")
	}
	return netip.AddrFrom4([4]byte{p[3], p[2], p[1], p[0]}), nil
}
