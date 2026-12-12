package sublimation

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
	"unicode/utf8"
)

type MeshCommand uint16

const (
	MeshGetSSID MeshCommand = 1 + iota
	MeshGetPassword
	MeshGetIPParams
	MeshGetWiFiStatus
)

const (
	MeshSetRouterSSID MeshCommand = 0x8001 + iota
	MeshSetRouterPassword
	MeshSetLocalSSID
	MeshSetLocalPassword
	MeshSetWiFiMode
)

const meshMarker = "\xa5\x53"
const meshFrameOverhead = 7

func sum8(p []byte) byte {
	var s byte
	for _, b := range p {
		s += b
	}
	return s
}

// AppendMeshFrame emits the BLE Mesh command with a little-endian length and
// command, followed by the protocol's one-byte additive checksum.
func AppendMeshFrame(dst []byte, cmd MeshCommand, payload []byte) ([]byte, error) {
	if len(payload) > math.MaxUint16 || len(payload) > math.MaxInt-meshFrameOverhead-len(dst) {
		return dst, errors.New("BLE Mesh payload exceeds frame size")
	}
	start := len(dst)
	dst = slices.Grow(dst, meshFrameOverhead+len(payload))
	dst = append(dst, meshMarker...)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(payload)))
	dst = binary.LittleEndian.AppendUint16(dst, uint16(cmd))
	dst = append(dst, payload...)
	return append(dst, sum8(dst[start:])), nil
}

func AppendMeshCredential(dst []byte, cmd MeshCommand, value string) ([]byte, error) {
	lo, hi := 0, 64
	switch cmd {
	case MeshSetRouterSSID, MeshSetLocalSSID:
		lo, hi = 1, 32
	case MeshSetRouterPassword, MeshSetLocalPassword:
	default:
		return dst, errors.New("not a BLE Mesh credential command")
	}
	if len(value) < lo || len(value) > hi || !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
		return dst, errors.New("invalid BLE Mesh Wi-Fi credential")
	}
	return AppendMeshFrame(dst, cmd, []byte(value))
}

type MeshWiFiMode byte

const (
	MeshAccessPoint MeshWiFiMode = 0
	MeshStation     MeshWiFiMode = 1
)

func AppendMeshWiFiMode(dst []byte, mode MeshWiFiMode) ([]byte, error) {
	if mode != MeshAccessPoint && mode != MeshStation {
		return dst, errors.New("invalid BLE Mesh Wi-Fi mode")
	}
	return AppendMeshFrame(dst, MeshSetWiFiMode, []byte{byte(mode)})
}

type MeshFrame struct {
	Command       MeshCommand
	Payload       []byte
	Checksum      byte
	ChecksumValid bool
}

func (f MeshFrame) Successful() bool {
	return f.ChecksumValid && len(f.Payload) > 0 && f.Payload[0] == 0
}

func DecodeMeshFrame(p []byte, strict bool) (MeshFrame, error) {
	if len(p) < meshFrameOverhead || !bytes.HasPrefix(p, []byte(meshMarker)) {
		return MeshFrame{}, errors.New("invalid BLE Mesh frame header")
	}
	if len(p) != meshFrameOverhead+int(binary.LittleEndian.Uint16(p[2:4])) {
		return MeshFrame{}, errors.New("BLE Mesh payload length mismatch")
	}
	end := len(p) - 1
	valid := p[end] == sum8(p[:end])
	if strict && !valid {
		return MeshFrame{}, errors.New("BLE Mesh checksum mismatch")
	}
	return MeshFrame{MeshCommand(binary.LittleEndian.Uint16(p[4:6])), slices.Clone(p[6:end]), p[end], valid}, nil
}

// MeshParser reassembles split notifications and skips noise before a marker.
// A zero MaxBuffer uses the reference SDK's 16 KiB limit.
type MeshParser struct {
	MaxBuffer         int
	AcceptBadChecksum bool
	pending           []byte
}

func (p *MeshParser) Reset() { p.pending = p.pending[:0] }

func (p *MeshParser) Add(fragment []byte) ([]MeshFrame, error) {
	limit := p.MaxBuffer
	if limit == 0 {
		limit = 16384
	}
	if limit < meshFrameOverhead || len(fragment) > limit-len(p.pending) {
		p.Reset()
		return nil, errors.New("BLE Mesh buffer limit exceeded")
	}
	buf := fragment
	if len(p.pending) != 0 {
		buf = append(p.pending, fragment...)
	}
	var frames []MeshFrame
	for len(buf) > 0 {
		i := bytes.Index(buf, []byte(meshMarker))
		if i < 0 {
			if buf[len(buf)-1] == meshMarker[0] {
				buf = buf[len(buf)-1:]
			} else {
				buf = nil
			}
			break
		}
		buf = buf[i:]
		if len(buf) < 4 {
			break
		}
		n := meshFrameOverhead + int(binary.LittleEndian.Uint16(buf[2:4]))
		if n > limit {
			p.Reset()
			return frames, errors.New("BLE Mesh frame exceeds buffer limit")
		}
		if len(buf) < n {
			break
		}
		decoded, err := DecodeMeshFrame(buf[:n], !p.AcceptBadChecksum)
		buf = buf[n:]
		if err != nil {
			p.pending = append(p.pending[:0], buf...)
			return frames, err
		}
		frames = append(frames, decoded)
	}
	p.pending = append(p.pending[:0], buf...)
	return frames, nil
}

type MeshIPParams struct {
	IP, SubnetMask, Gateway netip.Addr
	TCPPort, UDPPort        uint16
}

func DecodeMeshIPParams(p []byte) (MeshIPParams, error) {
	if len(p) < 16 {
		return MeshIPParams{}, errors.New("truncated BLE Mesh IP settings")
	}
	ip, _ := DecodeReversedIPv4(p)
	mask, _ := DecodeReversedIPv4(p[4:])
	gw, _ := DecodeReversedIPv4(p[8:])
	return MeshIPParams{ip, mask, gw, binary.LittleEndian.Uint16(p[12:]), binary.LittleEndian.Uint16(p[14:])}, nil
}

func DecodeMeshWiFiStatus(p []byte) (mode MeshWiFiMode, connected bool, err error) {
	if len(p) < 2 {
		return 0, false, errors.New("truncated BLE Mesh Wi-Fi status")
	}
	if p[0] > byte(MeshStation) || p[1] > 1 {
		return MeshWiFiMode(p[0]), false, errors.New("unknown BLE Mesh Wi-Fi status")
	}
	return MeshWiFiMode(p[0]), p[1] == 1, nil
}

const CommandUDPPort = 1901

type UDPCommand byte

const (
	UDPGetStatus UDPCommand = 0x08
	UDPSetStatus UDPCommand = 0x09
)

// AppendUDPCommand encodes a UDP 1901 request using explicit device credentials.
// For a get command status must be nil; for a set command exactly one status is sent.
func AppendUDPCommand(dst []byte, cmd UDPCommand, mac [6]byte, credentials [12]byte, sub []byte, status *byte) ([]byte, error) {
	if cmd != UDPGetStatus && cmd != UDPSetStatus || (cmd == UDPSetStatus) != (status != nil) || len(sub) == 0 || len(sub) > 234 {
		return dst, errors.New("invalid UDP 1901 command")
	}
	bodyLen := 21 + len(sub)
	if status != nil {
		bodyLen++
	}
	if bodyLen > 255 {
		return dst, errors.New("UDP 1901 body exceeds one-byte length")
	}
	start := len(dst)
	dst = slices.Grow(dst, bodyLen+3)
	dst = append(dst, 0xff, byte(bodyLen), byte(cmd))
	dst = append(dst, mac[:]...)
	dst = append(dst, credentials[:]...)
	dst = binary.BigEndian.AppendUint16(dst, uint16(bodyLen-19))
	dst = append(dst, sub...)
	if status != nil {
		dst = append(dst, *status)
	}
	return append(dst, sum8(dst[start:])), nil
}

type UDPReply struct {
	Command UDPCommand
	Status  byte
	Payload []byte
}

func DecodeUDPReply(packet []byte, expected UDPCommand) (UDPReply, error) {
	if len(packet) < 5 || len(packet) > 258 || packet[0] != 0xff || int(packet[1]) != len(packet)-3 {
		return UDPReply{}, errors.New("invalid UDP 1901 reply header or length")
	}
	end := len(packet) - 1
	if packet[end] != sum8(packet[:end]) {
		return UDPReply{}, errors.New("UDP 1901 checksum mismatch")
	}
	cmd := UDPCommand(packet[2])
	if cmd != expected || cmd != UDPGetStatus && cmd != UDPSetStatus {
		return UDPReply{}, fmt.Errorf("unexpected UDP 1901 reply command 0x%02x", cmd)
	}
	return UDPReply{cmd, packet[3], slices.Clone(packet[4:end])}, nil
}
