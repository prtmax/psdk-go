package emapi

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
)

func TestFrameWireVectors(t *testing.T) {
	for _, tt := range []struct {
		cmd  Command
		wire string
	}{
		{Command{TypeRequest, ParentPrinter, ChildTransferData, nil}, "020005000102060000e2abb4d103"},
		{Command{TypeRequest, ParentSystem, ChildDeviceInfo, nil}, "02000500010101000089124ec603"},
		{Command{TypeRequest, ParentPrinter, ChildTransferData, []byte{0x10, 0xff, 0xfe}}, "02000800010206030010fffe73347f4603"},
		{Command{TypeRequest, ParentSystem, ChildSetShutdownTime, []byte{0x1e, 0}}, "0200070001010502001e006fd7e9d303"},
		{Command{TypeResponse, ParentReport, ChildReportFlowControl, nil}, "020005000209030000d894de4703"},
	} {
		frame, err := EncodeFrame(tt.cmd)
		if err != nil || hex.EncodeToString(frame) != tt.wire {
			t.Fatalf("got %x, %v; want %s", frame, err, tt.wire)
		}
		decoded, err := DecodeFrame(frame)
		if err != nil || !decoded.IsResponseFor(tt.cmd.Type, tt.cmd.Parent, tt.cmd.Child) || !bytes.Equal(decoded.Payload, tt.cmd.Payload) {
			t.Fatalf("decoded %+v, %v; want %+v", decoded, err, tt.cmd)
		}
	}
}

func TestParserSplitAndConcatenatedFrames(t *testing.T) {
	first, _ := EncodeFrame(Command{TypeResponse, ParentPrinter, ChildTransferData, []byte{0x02, 0x03}})
	second, _ := EncodeFrame(Command{TypeResponse, ParentSystem, ChildDeviceInfo, nil})
	for i := 0; i < len(first); i++ {
		p := new(FrameParser)
		prefix := append([]byte{0x99, 0x88}, first[:i]...)
		if got, err := p.Add(prefix); err != nil || len(got) != 0 {
			t.Fatalf("split %d: got %v, %v for prefix", i, got, err)
		}
		clear(prefix)
		remaining := append(bytes.Clone(first[i:]), second...)
		got, err := p.Add(remaining)
		clear(remaining)
		if err != nil || len(got) != 2 || !bytes.Equal(got[0].Payload, []byte{0x02, 0x03}) || !got[1].IsACKFor(ParentSystem, ChildDeviceInfo) {
			t.Fatalf("split %d: parsed %v, %v", i, got, err)
		}
	}
}

func TestParserReturnsGoodCommandsAroundBadCRC(t *testing.T) {
	good, _ := EncodeFrame(Command{TypeResponse, ParentReport, ChildReportFlowControl, nil})
	bad := bytes.Clone(good)
	bad[6] ^= 1
	p := new(FrameParser)
	got, err := p.Add(append(append(bytes.Clone(good), bad...), good...))
	if len(got) != 1 || !errors.Is(err, ErrFrameCRC) {
		t.Fatalf("good followed by bad: %v, %v", got, err)
	}
	got, err = p.Add(nil)
	if len(got) != 1 || err != nil {
		t.Fatalf("after bad: %v, %v", got, err)
	}
}

func TestFramePayloadBoundaries(t *testing.T) {
	cmd := Command{Type: TypeRequest, Parent: ParentPrinter, Child: ChildTransferData, Payload: make([]byte, MaxPayloadLength)}
	frame, err := EncodeFrame(cmd)
	if err != nil || len(frame) != maxFrameLength {
		t.Fatalf("max frame length: got %d, %v", len(frame), err)
	}
	if decoded, err := DecodeFrame(frame); err != nil || len(decoded.Payload) != MaxPayloadLength {
		t.Fatalf("max payload length: got %d, %v", len(decoded.Payload), err)
	}
	cmd.Payload = append(cmd.Payload, 0)
	if out, err := AppendFrame([]byte{0x42}, cmd); !errors.Is(err, ErrPayloadLength) || !bytes.Equal(out, []byte{0x42}) {
		t.Fatalf("oversized payload: got %x, %v", out, err)
	}
}
