package nativeqr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

func TestAppend(t *testing.T) {
	for _, size := range []int{1, 255, 256, 65535} {
		payload := strings.Repeat("\x80", size)
		got, err := Append([]byte{0x42}, 2, 3, payload)
		if err != nil || len(got) != 7+size || !bytes.Equal(got[:5], []byte{0x42, 0x1d, 0x6c, 2, 3}) {
			t.Fatalf("encode %d bytes: got length %d, error %v", size, len(got), err)
		}
		if binary.LittleEndian.Uint16(got[5:7]) != uint16(size) || string(got[7:]) != payload {
			t.Fatalf("wrong length field or payload for %d bytes", size)
		}
	}
	for _, payload := range []string{"", strings.Repeat("x", 65536)} {
		got, err := Append([]byte{0x42}, 2, 0, payload)
		if !errors.Is(err, ErrContentLength) || !bytes.Equal(got, []byte{0x42}) {
			t.Fatalf("invalid payload length %d mutated output or returned wrong error: %v", len(payload), err)
		}
	}
}
