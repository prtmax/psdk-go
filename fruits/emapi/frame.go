// Package emapi implements the EMAPI printer control and transport protocol.
package emapi

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"slices"
)

const (
	FrameHead = 0x02
	FrameTail = 0x03
	Reserved  = 0x00

	TypeRequest             = 0x01
	TypeResponse            = 0x02
	TypeError               = 0x03
	TypePassthroughRequest  = 0x41
	TypePassthroughResponse = 0x42
	TypePassthroughError    = 0x43

	ParentSystem  = 0x01
	ParentPrinter = 0x02
	ParentRFID    = 0x05
	ParentWiFi    = 0x06
	ParentReport  = 0x09
	ParentFile    = 0x0a

	ChildDeviceInfo      = 0x01
	ChildSleepShutdown   = 0x04
	ChildSetShutdownTime = 0x05

	ChildPrinterParams         = 0x01
	ChildPrintStatus           = 0x04
	ChildTransferData          = 0x06
	ChildPrintSelfTestPage     = 0x0c
	ChildRFIDUID               = 0x01
	ChildRFIDCardInfo          = 0x02
	ChildRFIDPaperLength       = 0x03
	ChildRFIDAuthFailurePolicy = 0x04

	ChildWiFiConfig          = 0x01
	ChildWiFiConnectionState = 0x02
	ChildWiFiHotspotInfo     = 0x03
	ChildWiFiConfigStatus    = 0x04
	ChildWiFiFileStart       = 0x05
	ChildWiFiFileTransfer    = 0x06
	ChildWiFiFileEnd         = 0x07

	ChildReportPrintResult         = 0x01
	ChildReportPrinterStatus       = 0x02
	ChildReportFlowControl         = 0x03
	ChildReportUpgradeStatus       = 0x04
	ChildReportBluetoothConnection = 0x05
	ChildReportRFIDStatus          = 0x0a

	ChildFileStart    = 0x01
	ChildFileTransfer = 0x02
	ChildFileEnd      = 0x03
	ChildFileUpgrade  = 0x04
	TagMTU            = 0x08

	CRCSeed             = 0x35769521
	FrameOverhead       = 9
	CommandHeaderLength = 5
	MinFrameLength      = FrameOverhead + CommandHeaderLength
	MaxPayloadLength    = math.MaxUint16 - CommandHeaderLength
	maxFrameLength      = math.MaxUint16 + FrameOverhead
)

var (
	ErrFrameLength   = errors.New("invalid EMAPI frame length")
	ErrFrameMarker   = errors.New("invalid EMAPI frame marker")
	ErrFrameCRC      = errors.New("invalid EMAPI frame CRC")
	ErrPayloadLength = errors.New("invalid EMAPI command payload length")
)

type Command struct {
	Type, Parent, Child byte
	Payload             []byte
}

func (c Command) IsResponseFor(cmdType, parent, child byte) bool {
	return c.Type == cmdType && c.Parent == parent && c.Child == child
}

func (c Command) IsACKFor(parent, child byte) bool {
	return c.IsResponseFor(TypeResponse, parent, child) && len(c.Payload) == 0
}

func (c Command) IsProtocolError() bool    { return c.Type == TypeError }
func (c Command) IsPassthroughError() bool { return c.Type == TypePassthroughError }
func (c Command) IsError() bool            { return c.IsProtocolError() || c.IsPassthroughError() }

func CRC32(data []byte) uint32 { return CRC32WithSeed(data, CRCSeed) }

func CRC32WithSeed(data []byte, seed uint32) uint32 {
	return crc32.Update(seed, crc32.IEEETable, data)
}

// AppendFrame writes a complete EMAPI frame and returns dst unchanged on error.
func AppendFrame(dst []byte, cmd Command) ([]byte, error) {
	if len(cmd.Payload) > MaxPayloadLength {
		return dst, fmt.Errorf("%w: %d > %d", ErrPayloadLength, len(cmd.Payload), MaxPayloadLength)
	}
	dataLength := CommandHeaderLength + len(cmd.Payload)
	dst = slices.Grow(dst, dataLength+FrameOverhead)
	dst = append(dst, FrameHead, Reserved)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(dataLength))
	start := len(dst)
	dst = append(dst, cmd.Type, cmd.Parent, cmd.Child)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(cmd.Payload)))
	dst = append(dst, cmd.Payload...)
	dst = binary.LittleEndian.AppendUint32(dst, CRC32(dst[start:]))
	return append(dst, FrameTail), nil
}

func EncodeFrame(cmd Command) ([]byte, error) { return AppendFrame(nil, cmd) }

// DecodeFrame validates exactly one frame and returns an independent payload.
func DecodeFrame(frame []byte) (Command, error) {
	if len(frame) < MinFrameLength {
		return Command{}, ErrFrameLength
	}
	if frame[0] != FrameHead || frame[len(frame)-1] != FrameTail {
		return Command{}, ErrFrameMarker
	}
	length := int(binary.LittleEndian.Uint16(frame[2:4]))
	if length < CommandHeaderLength || len(frame) != length+FrameOverhead {
		return Command{}, ErrFrameLength
	}
	data := frame[4 : 4+length]
	wantCRC := binary.LittleEndian.Uint32(frame[4+length:])
	if gotCRC := CRC32(data); gotCRC != wantCRC {
		return Command{}, fmt.Errorf("%w: got %08x, want %08x", ErrFrameCRC, gotCRC, wantCRC)
	}
	if int(binary.LittleEndian.Uint16(data[3:5])) != len(data)-CommandHeaderLength {
		return Command{}, ErrPayloadLength
	}
	return Command{data[0], data[1], data[2], slices.Clone(data[CommandHeaderLength:])}, nil
}

// FrameParser consumes transport fragments. Its zero value is ready to use.
// Call Add again (with nil if needed) after an invalid frame to parse buffered
// bytes. It returns good commands received before an error as well.
type FrameParser struct{ pending []byte }

func (p *FrameParser) Reset() { p.pending = nil }

func (p *FrameParser) Add(fragment []byte) (commands []Command, err error) {
	data := fragment
	if len(p.pending) != 0 {
		data = append(p.pending, fragment...)
	}
	for {
		i := bytes.IndexByte(data, FrameHead)
		if i < 0 {
			p.keep(nil)
			return commands, nil
		}
		data = data[i:]
		if len(data) < 4 {
			break
		}
		length := int(binary.LittleEndian.Uint16(data[2:4])) + FrameOverhead
		if length < MinFrameLength {
			p.keep(data[1:])
			return commands, ErrFrameLength
		}
		if len(data) < length {
			break
		}
		cmd, err := DecodeFrame(data[:length])
		data = data[length:]
		if err != nil {
			p.keep(data)
			return commands, err
		}
		commands = append(commands, cmd)
	}
	p.keep(data)
	return commands, nil
}

func (p *FrameParser) keep(data []byte) {
	if cap(p.pending) > maxFrameLength && len(data) <= maxFrameLength {
		p.pending = slices.Clone(data)
		return
	}
	p.pending = append(p.pending[:0], data...)
}
