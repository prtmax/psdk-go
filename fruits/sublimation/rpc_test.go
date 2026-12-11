package sublimation

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"testing"
)

func hexBytes(t *testing.T, value string) []byte {
	t.Helper()
	b, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRPCShapesAndAdaptiveFramer(t *testing.T) {
	for _, tc := range []struct {
		op   Opcode
		wire string
	}{
		{GetPrinterStatus, "1c41500000000000"}, {GetPrinterSensor, "1f5402007fffff"},
		{GetCardPosition, "1caa8c00080000000000000000000000"},
		{GetPrintCardCount, "1caa88001000000000000000000000000000000000000000"},
		{GetNetworkSetting2, "1c72450100000000"}, {GetEDSSetting, "1c72500200000000"},
	} {
		got, err := BuildQuery(tc.op)
		if err != nil || hex.EncodeToString(got) != tc.wire {
			t.Errorf("query %x: got %x, %v; want %s", tc.op, got, err, tc.wire)
		}
	}
	for _, tc := range []struct {
		wire string
		mode Framing
	}{
		{"1f540400", Adaptive}, {"1caa8c0000010203", Adaptive},
		{"1c72810003004d3031", Adaptive},
		{"1f54020006000000010203040506", Adaptive},
		{"1f540200ffff00000102030405", Adaptive},
		{"1f52090300414243", Adaptive}, {"1f5209050300414243", Adaptive},
		{"1f5209000000", SerialExtended}, {"1f52090000", SerialLegacy},
		{"1c41500103000000010203", Adaptive},
	} {
		b := hexBytes(t, tc.wire)
		for i := 0; i < len(b); i++ {
			if n, err := FrameLength(b[:i], tc.mode); n != 0 || err != nil {
				t.Errorf("partial %x/%d: %d, %v", b, i, n, err)
			}
		}
		if n, err := FrameLength(append(bytes.Clone(b), 0x11), tc.mode); n != len(b) || err != nil {
			t.Errorf("complete %x: %d, %v", b, n, err)
		}
	}
	if _, err := FrameLength(hexBytes(t, "1c41500001001000"), Standard); err == nil {
		t.Fatal("oversized response accepted")
	}
}

func TestRPCMatchingDiscriminatesSettings(t *testing.T) {
	query, _ := BuildQuery(GetPrinterSetting)
	for _, tt := range []struct {
		reply string
		match bool
	}{
		{"1c725000", true}, {"1c775000", true}, {"1c415000", false}, {"1c725002", false}, {"1c775002", false},
	} {
		if got := MatchResponse(query, hexBytes(t, tt.reply)); got != tt.match {
			t.Errorf("reply %s: %t", tt.reply, got)
		}
	}
}

func TestSettingsPreserveUnknownFieldsAndValidateReply(t *testing.T) {
	prior := frame(GetMaintainSetting4, 32)
	for i := 8; i < len(prior); i++ {
		prior[i] = byte(i)
	}
	offset := uint16(0xfedc)
	retry := byte(9)
	got, err := BuildSetMaintainSettings4(prior, MaintainSettings4{EncryptionRetryTimes: &retry, EncryptionRetryOffset: &offset})
	want := bytes.Clone(prior)
	want[1], want[31], want[34], want[35] = 0x77, 9, 0xdc, 0xfe
	if err != nil || !bytes.Equal(got, want) || prior[31] != 31 {
		t.Fatalf("settings: %x, %v", got, err)
	}
	if _, err := BuildSetPrinterSettings(prior, true, 10); err == nil {
		t.Fatal("wrong reply selector accepted")
	}
	if _, err := BuildSetMaintainSettings4(prior[:39], MaintainSettings4{}); err == nil {
		t.Fatal("truncated reply accepted")
	}
	addresses := NetworkSettings{7, true, netip.MustParseAddr("192.168.4.5"), netip.MustParseAddr("192.168.4.1"), netip.MustParseAddr("255.255.255.0")}
	data, err := BuildSetNetworkSettings(addresses)
	if err != nil || !bytes.Equal(data[8:27], hexBytes(t, "49074680530504a8c0470104a8c04d00ffffff")) {
		t.Fatalf("network: %x, %v", data, err)
	}
	if ip, err := DecodeReversedIPv4(data[13:17]); ip != addresses.IP || err != nil {
		t.Fatalf("IP: %v, %v", ip, err)
	}
}

func TestCardAndFirmwareFrames(t *testing.T) {
	move, err := BuildMoveCardTo(4, 2, 5)
	if err != nil || string(move[8:]) != "RFID Find Card\x24\x05" {
		t.Fatalf("move: %x, %v", move, err)
	}
	if got := BuildRecycleCard(true); len(got) != 24 || binary.LittleEndian.Uint32(got[4:]) != 8 || !bytes.Equal(got[8:10], []byte{2, 1}) {
		t.Fatalf("recycle: %x", got)
	}
	data := []byte{1, 2, 3}
	if got, err := BuildFirmwareUpload(data); err != nil || hex.EncodeToString(got) != "1c7746001300000046575550000000000000000000000000010203" {
		t.Fatalf("FWUP: %x, %v", got, err)
	}
	if got, err := BuildFirmwareLZOChunk(1, 2, 256, data); err != nil || hex.EncodeToString(got) != "1c7746011300000046574c5a010002000001000003000000010203" {
		t.Fatalf("FWLZ: %x, %v", got, err)
	}
	if _, err := BuildFirmwareLZOChunk(2, 2, 256, data); err == nil {
		t.Fatal("out of range chunk accepted")
	}
}
