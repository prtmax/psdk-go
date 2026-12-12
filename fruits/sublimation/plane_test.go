package sublimation

import (
	"encoding/hex"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func TestDyeAndOverlayMatchVendorVector(t *testing.T) {
	o := PlaneOptions{Width: 2, Height: 3, Side: 1, Mode: 1, HalfOffset: 10}
	bgra := []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255, 0, 0, 0, 255, 10, 20, 30, 255}
	frames, err := o.EncodeYMC(bgra)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [3]string{
		"1b4401001e00000059656c6c6f770000ff0300020000010a0000000000000000ff00ffff00e1",
		"1b4401001e0000004d6167656e746100ff0300020000010a0000000000000000ffffff0000eb",
		"1b4401001e0000004379616e00000000ff0300020000010a000000000000000000ffffff00f5",
	} {
		if got := hex.EncodeToString(frames[i]); got != want {
			t.Errorf("plane %d: %s, want %s", i, got, want)
		}
	}
	if out, err := o.EncodeOverlay(); err != nil || hex.EncodeToString(out) != "1b4401001e0000004f766572436f7274ff0300020000010a0000000000000000ffffffffffff" {
		t.Fatalf("overlay: %x, %v", out, err)
	}
	if out, err := o.SettingFrame(DyeSetting); err != nil || hex.EncodeToString(out[:]) != "1b43000018000000010003000200000000010000000000000000000000000000" {
		t.Fatalf("settings: %x, %v", out, err)
	}
	if out, err := o.AppendResinDots([]byte("p"), []byte{0xff, 0x7f, 0x08, 0xff, 0x7f, 0}); err != nil || string(out) != "p\x00\xff\xfa\xfa\x00\xff" {
		t.Fatalf("resin: %x, %v", out, err)
	}
	bgra[3] = 0
	if out, err := o.EncodeYMC(bgra); err == nil || out[0] != nil {
		t.Fatal("nonopaque pixels accepted")
	}
}

func TestResinAndFirmwareCompression(t *testing.T) {
	o := PlaneOptions{Width: 2, Height: 3, Side: 1, Mode: 1, HalfOffset: 10}
	gray := []byte{0xff, 0x7f, 0x08, 0xff, 0x7f, 0}
	scratch := make([]byte, 0, len(gray))
	for _, name := range []Plane{Black, Silver, White} {
		out, err := o.AppendResinPlane([]byte{0xcc}, scratch, name, gray)
		if err != nil || out[0] != 0xcc || string(out[1+PlaneHeaderSize:]) != "\x17\x00\xff\xfa\xfa\x00\xff\x11\x00\x00" {
			t.Fatalf("resin %s: %x (%v)", name, out, err)
		}
		if string(out[1+8:1+8+len(name)]) != string(name) {
			t.Fatalf("wrong resin name: %q", out[1+8:1+16])
		}
	}
	fw := []byte("D-380-reference-firmware")
	framed, err := AppendCompressedFirmwareChunk([]byte("p"), 1, 3, fw)
	if err != nil {
		t.Fatal(err)
	}
	want, err := BuildFirmwareLZOChunk(1, 3, uint32(len(fw)), colorcore.AppendLZO1X(nil, fw))
	if err != nil || string(framed) != "p"+string(want) {
		t.Fatalf("firmware: %x, %v", framed, err)
	}
}
