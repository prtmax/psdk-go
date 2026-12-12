package inkjet

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"testing"
)

func TestXPLReferenceJobHeaders(t *testing.T) {
	// Shared prefix plus per-mode suffix from the Dart H100 V1.7 fixtures.
	const prefix = "0100000068656c6c6f2e7478740000000000000000000000000000000000000000000000" +
		"323032332d332d382031313a35383a32360000004d656574696e6720526f6f6d20303031" +
		"00000000000000000000000000000000302e302e302e3000000000000000000000000000" +
		"30303a30303a30303a30303a30303a303000000000000000000000000000000000000000" +
		"000000000000000000000000000000000001000000000000000000000000000000000000"
	for _, tc := range []struct {
		quality Quality
		color   ColorMode
		copies  uint32
		suffix  string
	}{
		{QualityStandard, ColorCMYK, 1, "0000000000000000000000000000000000000100000058025802010001000000"},
		{QualityDraft, ColorMixedBlack, 2, "000000000000000000000000000000010000020000002c015802010201000000"},
		{QualityPhoto, Monochrome, 3, "000000000000000000000000000000020000030000005802b004000101000000"},
		{QualityFine, ColorCMYK, 1, "0000000000000000000000000000000300000100000058025802010001000000"},
	} {
		res, _ := tc.quality.DefaultResolution()
		h, err := (XPLJob{tc.quality, res, tc.copies, 1, tc.color, ReferenceJobMetadata()}).Header()
		if err != nil || hex.EncodeToString(h[:]) != "5801d400"+prefix+tc.suffix {
			t.Errorf("quality %d: %x (%v)", tc.quality, h, err)
		}
	}
	for id := byte(0); id < 16; id++ {
		r, ok := ResolutionFromWireID(id)
		if got, valid := r.WireID(); !ok || !valid || got != id {
			t.Fatalf("resolution %d %v", id, r)
		}
	}
}

type writeHook struct {
	bytes.Buffer
	observe func([]byte)
}

func (w *writeHook) Write(data []byte) (int, error) {
	if w.observe != nil {
		w.observe(data)
	}
	return w.Buffer.Write(data)
}

func TestXPLPageBandStreamAndCancellation(t *testing.T) {
	job := XPLJob{Quality: QualityDraft, Resolution: Resolution{300, 600}, Copies: 1, PageCount: 2, ColorMode: Monochrome}
	compressed := []byte{0x11, 0x22}
	page := XPLPage{PaperCode: 3, Width: 7, Height: 1, AlignedWidth: 8, CanvasHeight: 1, Bands: []XPLBand{{AlignedWidth: 8, Rows: 1, DotCount: 4, JBIG: compressed}}}
	var calls []uint32
	source := func(_ context.Context, i uint32) (XPLPage, error) { calls = append(calls, i); return page, nil }
	var w bytes.Buffer
	if err := WriteXPL(context.Background(), &w, job, source); err != nil {
		t.Fatal(err)
	}
	expected, _ := hex.DecodeString("58021800010000000307000100000000000000000800010001012c0158031200000000000800010001000400000002000000112258040000")
	// Assert exact page bytes independent of the Go field offsets.
	start := len(XPLStreamOpen) + XPLJobHeaderSize
	if got := w.Bytes(); len(got) < start+len(expected) || !bytes.Equal(got[start:start+len(expected)], expected) {
		t.Fatalf("page framing: got %x, want %x", got[start:], expected)
	}
	if len(calls) != 2 || calls[0] != 0 || calls[1] != 1 || !bytes.HasSuffix(w.Bytes(), []byte(XPLJobEnd)) {
		t.Fatalf("incomplete job: pages %v, %x", calls, w.Bytes())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	broken := &writeHook{observe: func(p []byte) {
		if bytes.Equal(p, compressed) {
			cancel()
		}
	}}
	if err := WriteXPL(ctx, broken, job, source); !errors.Is(err, context.Canceled) || !bytes.HasSuffix(broken.Bytes(), compressed) {
		t.Fatalf("cancellation wrote a trailer: %x, %v", broken.Bytes(), err)
	}
	page.Bands[0].Channel = ChannelC
	w.Reset()
	if err := WriteXPL(context.Background(), &w, job, source); err == nil || w.Len() != start {
		t.Fatalf("invalid page was emitted: %d bytes, %v", w.Len(), err)
	}
}
