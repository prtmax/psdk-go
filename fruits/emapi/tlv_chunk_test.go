package emapi

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
)

func TestWiFiTLVWireVector(t *testing.T) {
	payload, err := AppendTLV(nil, TLVString(1, "demo"), TLVString(2, "secret"))
	if err != nil {
		t.Fatal(err)
	}
	frame, err := EncodeFrame(Command{TypePassthroughRequest, ParentWiFi, ChildWiFiConfig, payload})
	const want = "02001700410601120001050064656d6f0002070073656372657400cf76602703"
	if err != nil || hex.EncodeToString(frame) != want {
		t.Fatalf("got %x, %v; want %s", frame, err, want)
	}
	tlv, err := DecodeTLV(payload)
	clear(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok, err := tlv.String(1); !ok || err != nil || got != "demo" {
		t.Fatalf("SSID: got %q, %t, %v", got, ok, err)
	}
	if _, ok, err := tlv.Uint8(9); ok || err != nil {
		t.Fatalf("absent tag: got %t, %v", ok, err)
	}
}

func TestTLVValidationAndDuplicateTags(t *testing.T) {
	data, err := AppendTLV(nil, TLVUint16(1, 2), TLVUint8(1, 3), TLVUint16(2, 512), TLVUint32(3, 65536))
	if err != nil {
		t.Fatal(err)
	}
	tlv, err := DecodeTLV(data)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok, err := tlv.Uint8(1); !ok || err != nil || n != 3 {
		t.Fatalf("tag 1: got %d, %t, %v", n, ok, err)
	}
	if n, ok, err := tlv.Uint16(2); !ok || err != nil || n != 512 {
		t.Fatalf("tag 2: got %d, %t, %v", n, ok, err)
	}
	if n, ok, err := tlv.Uint32(3); !ok || err != nil || n != 65536 {
		t.Fatalf("tag 3: got %d, %t, %v", n, ok, err)
	}
	if _, ok, err := tlv.Uint32(1); !ok || !errors.Is(err, ErrMalformedTLV) {
		t.Fatalf("wrong type: got %t, %v", ok, err)
	}
	for _, malformed := range [][]byte{{1}, {1, 2, 0, 0}} {
		if _, err := DecodeTLV(malformed); !errors.Is(err, ErrMalformedTLV) {
			t.Fatalf("accepted %x: %v", malformed, err)
		}
	}
}

func TestChunkCapacityAndOwnership(t *testing.T) {
	if n, err := PrintPayloadCapacity(185); err != nil || n != 171 {
		t.Fatalf("print payload capacity: %d, %v", n, err)
	}
	if n, err := FilePayloadCapacity(185); err != nil || n != 160 {
		t.Fatalf("file payload capacity: %d, %v", n, err)
	}
	if _, err := FilePayloadCapacity(49); err == nil {
		t.Fatal("accepted file packet too small for an aligned block")
	}
	src := []byte("abcdefg")
	chunks, err := ChunkPrintData(src, MinFrameLength+3)
	clear(src)
	if err != nil || len(chunks) != 3 || !bytes.Equal(chunks[0], []byte("abc")) || string(chunks[1]) != "def" || string(chunks[2]) != "g" {
		t.Fatalf("chunks: %q, %v", chunks, err)
	}
}
