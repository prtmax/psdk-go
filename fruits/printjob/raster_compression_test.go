package printjob

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"testing"
)

func TestCompressedRasterProtocolFrames(t *testing.T) {
	bitmap := image.NewGray(image.Rect(0, 0, 9, 2))
	layout := RasterLayout{Paper: Paper{WidthDots: 200, HeightDots: 100, DPI: 200}, X: 17, Y: 2}
	for _, tc := range []struct {
		protocol    Protocol
		compression RasterCompression
		opcode      byte
	}{
		{ESC, RasterCompressed, 0}, {ESC, RasterCompressedESCModelA, 0x10},
		{POS, RasterCompressed, 0}, {CPCL, RasterCompressed, 0}, {TSPL, RasterCompressed, 0},
	} {
		got, err := EncodeRasterWithOptions(tc.protocol, bitmap, RasterOptions{Threshold: 190, Layout: layout, Compression: tc.compression})
		if err != nil {
			t.Fatal(err)
		}
		var compressed []byte
		switch tc.protocol {
		case ESC, POS:
			if tc.protocol == ESC {
				if !bytes.HasPrefix(got, []byte("\x10\xff\xfe\x01")) || !bytes.HasSuffix(got, []byte("\x10\xff\xfe\x45")) {
					t.Fatalf("missing ESC job framing: %x", got)
				}
				got = got[4 : len(got)-4]
			}
			if len(got) < 10 || got[0] != 0x1f || got[1] != tc.opcode || string(got[2:6]) != "\x00\x02\x00\x02" || int(binary.BigEndian.Uint32(got[6:])) != len(got)-10 {
				t.Fatalf("%s invalid raster header: %x", tc.protocol, got)
			}
			compressed = got[10:]
			if tc.opcode == 0 {
				compressed = append([]byte{0x28, 0x91}, compressed...)
			}
		case CPCL:
			const before, after = "! 0 200 200 100 1\r\nPAGE-WIDTH 200\r\nZG 2 2 2 2 ", "\r\nPRINT\r\n"
			compressed = inspectCompressedTextRaster(t, got, before, ' ', after)
		case TSPL:
			const before, after = "SIZE 25.400 mm,12.700 mm\r\nCLS\r\nBITMAP 17,2,2,2,3,", "\r\nPRINT 1,1\r\n"
			compressed = inspectCompressedTextRaster(t, got, before, ',', after)
		}
		if !bytes.HasPrefix(compressed, []byte{0x28, 0x91}) {
			t.Fatalf("%s wrong compression window: %x", tc.protocol, compressed)
		}
		r, err := zlib.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil || string(raw) != "\xff\x80\xff\x80" {
			t.Fatalf("%s wrong decompressed raster/padding: %x, %v", tc.protocol, raw, err)
		}
	}
}

func inspectCompressedTextRaster(t *testing.T, data []byte, prefix string, sep byte, suffix string) []byte {
	t.Helper()
	if !bytes.HasPrefix(data, []byte(prefix)) || !bytes.HasSuffix(data, []byte(suffix)) {
		t.Fatalf("wrong compressed raster command: %q", data)
	}
	body := data[len(prefix) : len(data)-len(suffix)]
	n, payload, ok := bytes.Cut(body, []byte{sep})
	if !ok || string(n) != fmt.Sprint(len(payload)) {
		t.Fatalf("wrong raster size separator or length: %q", body)
	}
	return payload
}
