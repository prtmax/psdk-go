// Package nativeqr encodes the vendor-specific ESC and POS QR command.
package nativeqr

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const HeaderSize = 6

var ErrContentLength = errors.New("native QR content must be 1 to 65535 bytes")

// Size validates the payload length and returns the encoded command size.
func Size(payload string) (int, error) {
	if len(payload) == 0 || len(payload) > math.MaxUint16 {
		return 0, ErrContentLength
	}
	return HeaderSize + len(payload), nil
}

// Encode returns a complete vendor QR command without a job envelope.
func Encode(version, level byte, payload string) ([]byte, error) {
	size, err := Size(payload)
	if err != nil {
		return nil, err
	}
	return appendCommand(make([]byte, 0, size), version, level, payload), nil
}

// Append appends GS l, the version and error correction level, then the
// little-endian byte count and the already encoded payload. It does not add LF.
func Append(dst []byte, version, level byte, payload string) ([]byte, error) {
	if _, err := Size(payload); err != nil {
		return dst, err
	}
	return appendCommand(dst, version, level, payload), nil
}

func appendCommand(dst []byte, version, level byte, payload string) []byte {
	dst = append(dst, 0x1d, 0x6c, version, level)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(payload)))
	return append(dst, payload...)
}

// ValidateText rejects printer control characters in a visible line of text.
func ValidateText(line string) error {
	for i := 0; i < len(line); i++ {
		if line[i] < ' ' || line[i] == 0x7f {
			return fmt.Errorf("printer text contains control byte %#x", line[i])
		}
	}
	return nil
}

// EncodeReceipt emits a centered native QR followed by visible text lines.
func EncodeReceipt(payload string, lines []string, header, footer []byte) ([]byte, error) {
	qrSize, err := Size(payload)
	if err != nil {
		return nil, err
	}
	const prefix = "\x1b\x61\x01"
	const afterQR = "\x1b\x4a\x10\x1b\x61\x01\r\n"
	size := len(header) + len(prefix) + qrSize + len(afterQR) + len(footer)
	for _, line := range lines {
		if err := ValidateText(line); err != nil {
			return nil, err
		}
		if len(line) > math.MaxInt-size-2 {
			return nil, errors.New("receipt length overflows int")
		}
		size += len(line) + 2
	}
	data := make([]byte, 0, size)
	data = append(data, header...)
	data = append(data, prefix...)
	data = appendCommand(data, 2, 0, payload)
	data = append(data, afterQR...)
	for _, line := range lines {
		data = append(data, line...)
		data = append(data, '\r', '\n')
	}
	return append(data, footer...), nil
}
