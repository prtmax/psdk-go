// Package thermalzlib encodes the ZLIB variant used by thermal printers.
package thermalzlib

import (
	"encoding/binary"
	"hash/adler32"
	"sync"

	"github.com/klauspost/compress/flate"
)

// HeaderSize is the number of bytes omitted by ESC/POS command 1F 00.
const HeaderSize = 2

type encoder struct {
	w   *flate.Writer
	dst []byte
}

func (e *encoder) Write(p []byte) (int, error) {
	e.dst = append(e.dst, p...)
	return len(p), nil
}

var encoders = sync.Pool{New: func() any {
	e := new(encoder)
	// 1024 is within NewWriterWindow's documented valid range.
	e.w, _ = flate.NewWriterWindow(e, 1024)
	return e
}}

// Append adds an RFC 1950 stream with a 1 KiB history. ESC/POS use the
// same stream but omit the CMF/FLG bytes, not its Adler-32 trailer.
func Append(dst, packed []byte) []byte {
	e := encoders.Get().(*encoder)
	e.dst = append(dst, 0x28, 0x91)
	e.w.Reset(e)
	_, _ = e.w.Write(packed)
	_ = e.w.Close()
	out := e.dst
	e.dst = nil
	encoders.Put(e)
	return binary.BigEndian.AppendUint32(out, adler32.Checksum(packed))
}
