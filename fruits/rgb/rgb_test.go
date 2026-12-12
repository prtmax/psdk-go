package rgb

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"testing"
)

func pngFixture(t *testing.T) []byte {
	t.Helper()
	const image = "89504e470d0a1a0a0000000d49484452000000010000000108060000001f15c4890000000a49444154789c63000100000500010d0a2db40000000049454e44ae426082"
	data, err := hex.DecodeString(image)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRGBCommandWireParity(t *testing.T) {
	for _, tt := range []struct {
		cmd  Command
		wire string
	}{
		{State, "\x1b\x21\x3f\r\n"}, {Battery, "BATTERY?\r\n"}, {InkBoxInfo, "INK?\r\n"}, {Info, "CONFIG?\r\n"},
		{NN, "\x10\xff\x20\xf9"}, {Page(-40, 30), "SIZE -40 mm,30 mm\r\n"}, {Print(-2), "PRINT 1,-2\r\n"},
		{Clear, "CLS\r\n"}, {Cancel, "CANCEL\r\n"}, {PowerOff, "POWEROFF\r\n"}, {Model, "PRODUCT_TYPE?\r\n"},
		{SerialNumber, "PRINTER_SN?\r\n"}, {PrinterClean, "PRINTERCLEAN START\r\n"}, {SelfTest, "SELFTEST\r\n"}, {EjectPaper, "EJECTPAPER\r\n"},
	} {
		if got := string(tt.cmd.AppendTo(nil)); got != tt.wire {
			t.Errorf("got %q, want %q", got, tt.wire)
		}
	}
	if cmd, err := SetShutdownTime(Shutdown30Min); err != nil || string(cmd) != "TIMER \x02\r\n" {
		t.Fatalf("shutdown: %q, %v", cmd, err)
	}
	if out := AppendOTA(nil, []byte("\x01\x02\r\n")); string(out) != "OTA 4,\x01\x02\r\n\r\n\r\n" {
		t.Fatalf("OTA: %q", out)
	}
}

func TestRGBBitmapWireParity(t *testing.T) {
	data := pngFixture(t)
	for _, tt := range []struct {
		opts   ImageOptions
		header string
	}{
		{ImageOptions{X: 2, Y: 3, Mode: PNG, Quality: Detailed}, "BITMAP 2,3,1,1,1,5,67,"},
		{DefaultImageOptions(), "BITMAP 0,0,1,1,0,4,67,"},
	} {
		out, err := AppendBitmap(nil, data, tt.opts)
		if err != nil || string(out) != tt.header+string(data)+"\r\n\r\n" {
			t.Fatalf("bitmap: %q, %v", out, err)
		}
	}
	if out, err := AppendBitmap([]byte("keep"), data[:40], DefaultImageOptions()); err == nil || string(out) != "keep" {
		t.Fatalf("accepted a truncated image: %q, %v", out, err)
	}
}

func TestAppendRGBPrintJob(t *testing.T) {
	data := pngFixture(t)
	opts := PrintJobOptions{
		Bitmap:       ImageOptions{X: 2, Y: 3, Mode: PNG, Quality: Detailed},
		PaperWidthMM: 60, PaperHeightMM: 30, Copies: 2,
	}
	out, err := AppendPrintJob([]byte("prefix:"), data, opts)
	want := "prefix:SIZE 60 mm,30 mm\r\nCLS\r\nBITMAP 2,3,1,1,1,5,67," + string(data) + "\r\n\r\nPRINT 1,2\r\n"
	if err != nil || string(out) != want {
		t.Fatalf("job: %q, %v", out, err)
	}
	for _, tc := range []struct {
		data []byte
		opts PrintJobOptions
	}{{data[:40], opts}, {data, PrintJobOptions{}}} {
		if out, err := AppendPrintJob([]byte("keep"), tc.data, tc.opts); err == nil || string(out) != "keep" {
			t.Fatalf("accepted invalid job: %q, %v", out, err)
		}
	}
}

type recordWriter struct {
	writes [][]byte
	before func(int)
}

func (w *recordWriter) Write(ctx context.Context, data []byte) error {
	if w.before != nil {
		w.before(len(w.writes))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w.writes = append(w.writes, bytes.Clone(data))
	return nil
}

func TestRGBSequencedBitmapFraming(t *testing.T) {
	data := pngFixture(t)
	transfer, err := NewImageTransfer(data, ImageOptions{X: 2, Y: 3, Mode: PNG, Quality: Detailed}, 3)
	if err != nil {
		t.Fatal(err)
	}
	const header = "BITMAP_SN 2,3,1,1,1,5,67,23,6"
	if got := string(transfer.AppendHeader(nil)); got != header+"\r\n" || transfer.PacketCount() != 23 || transfer.PacketSize() != 6 {
		t.Fatalf("header: %q", got)
	}
	clear(data) // Construction owns its image for deferred resends.
	if packet, err := transfer.AppendPacket(nil, 0); err != nil || string(packet) != "\x00\x00\x89\x50\x4e\x97" {
		t.Fatalf("packet: %x, %v", packet, err)
	}
	w := new(recordWriter)
	if err := transfer.Send(context.Background(), w, 0); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 25 || string(w.writes[0]) != header+"," || string(w.writes[24]) != "\r\n" {
		t.Fatalf("initial framing: %q", w.writes)
	}
	last := w.writes[23]
	if last[0] != 0 || last[1] != 22 || len(last) != 4 || last[2] != last[3] {
		t.Fatalf("last packet: %x", last)
	}
	w.writes = nil
	if err := transfer.Resend(context.Background(), w, 22, 0); err != nil {
		t.Fatal(err)
	}
	if len(w.writes) != 3 || string(w.writes[0]) != "BITMAP_SN_RESEND " || !bytes.Equal(w.writes[1], last) || string(w.writes[2]) != "\r\n" {
		t.Fatalf("resend framing: %q", w.writes)
	}
	if err := transfer.Resend(context.Background(), w, 23, 0); err == nil || len(w.writes) != 3 {
		t.Fatalf("out-of-range packet sent: %v", err)
	}
}

func TestRGBNotificationCancelsAndDefersResend(t *testing.T) {
	transfer, err := NewImageTransfer(pngFixture(t), DefaultImageOptions(), 10)
	if err != nil {
		t.Fatal(err)
	}
	w := new(recordWriter)
	session, err := NewTransferSession(transfer, w, 0)
	if err != nil {
		t.Fatal(err)
	}
	w.before = func(n int) {
		if n == 2 {
			if ok, err := session.NotifyResponse("\u4e2d ignored\r\nbitmap_sn_resend 1\r\n"); err != nil || !ok {
				t.Fatalf("notify: %t, %v", ok, err)
			}
		}
	}
	if err := session.Send(context.Background()); !errors.Is(err, ErrResendRequested) || len(w.writes) != 2 {
		t.Fatalf("expected cancellation without trailing newline: %q, %v", w.writes, err)
	}
	w.before, w.writes = nil, nil
	if ok, err := session.ResendPending(context.Background()); err != nil || !ok || len(w.writes) != transfer.PacketCount()+1 || w.writes[1][1] != 1 {
		t.Fatalf("pending resend: %q, %t, %v", w.writes, ok, err)
	}
	if ok, err := session.ResendPending(context.Background()); err != nil || ok {
		t.Fatalf("request was not consumed: %t, %v", ok, err)
	}
}
