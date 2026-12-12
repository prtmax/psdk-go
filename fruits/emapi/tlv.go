package emapi

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"unicode/utf8"
)

const tlvHeaderLength = 3

var ErrMalformedTLV = errors.New("malformed EMAPI TLV")

type TLVEntry struct {
	Tag   byte
	Value []byte
}

func TLVUint8(tag, value byte) TLVEntry { return TLVEntry{tag, []byte{value}} }
func TLVUint16(tag byte, value uint16) TLVEntry {
	return TLVEntry{tag, binary.LittleEndian.AppendUint16(make([]byte, 0, 2), value)}
}
func TLVUint32(tag byte, value uint32) TLVEntry {
	return TLVEntry{tag, binary.LittleEndian.AppendUint32(make([]byte, 0, 4), value)}
}
func TLVString(tag byte, value string) TLVEntry {
	return TLVEntry{tag, append(append(make([]byte, 0, len(value)+1), value...), 0)}
}

// AppendTLV encodes entries in the given order and does not modify dst on error.
func AppendTLV(dst []byte, entries ...TLVEntry) ([]byte, error) {
	total := 0
	for _, entry := range entries {
		size := len(entry.Value)
		if size > math.MaxUint16 || size > math.MaxInt-tlvHeaderLength-total-len(dst) {
			return dst, fmt.Errorf("%w: tag %#02x value length %d", ErrMalformedTLV, entry.Tag, size)
		}
		total += tlvHeaderLength + size
	}
	dst = slices.Grow(dst, total)
	for _, entry := range entries {
		dst = append(dst, entry.Tag)
		dst = binary.LittleEndian.AppendUint16(dst, uint16(len(entry.Value)))
		dst = append(dst, entry.Value...)
	}
	return dst, nil
}

// TLV maps each tag to its value. When a tag is repeated, the last value wins.
type TLV map[byte][]byte

// DecodeTLV copies the wire data once so decoded values are independent of the input.
func DecodeTLV(data []byte) (TLV, error) {
	data = slices.Clone(data)
	entries := make(TLV)
	for len(data) != 0 {
		if len(data) < tlvHeaderLength {
			return nil, fmt.Errorf("%w: truncated header", ErrMalformedTLV)
		}
		tag := data[0]
		size := int(binary.LittleEndian.Uint16(data[1:3]))
		data = data[tlvHeaderLength:]
		if size > len(data) {
			return nil, fmt.Errorf("%w: truncated tag %#02x value", ErrMalformedTLV, tag)
		}
		entries[tag] = data[:size:size]
		data = data[size:]
	}
	return entries, nil
}

func (t TLV) fixed(tag byte, size int) ([]byte, bool, error) {
	value, ok := t[tag]
	if ok && len(value) != size {
		return nil, true, fmt.Errorf("%w: tag %#02x has %d value bytes, want %d", ErrMalformedTLV, tag, len(value), size)
	}
	return value, ok, nil
}

func (t TLV) Uint8(tag byte) (byte, bool, error) {
	value, ok, err := t.fixed(tag, 1)
	if !ok || err != nil {
		return 0, ok, err
	}
	return value[0], true, nil
}

func (t TLV) Uint16(tag byte) (uint16, bool, error) {
	value, ok, err := t.fixed(tag, 2)
	if !ok || err != nil {
		return 0, ok, err
	}
	return binary.LittleEndian.Uint16(value), true, nil
}

func (t TLV) Uint32(tag byte) (uint32, bool, error) {
	value, ok, err := t.fixed(tag, 4)
	if !ok || err != nil {
		return 0, ok, err
	}
	return binary.LittleEndian.Uint32(value), true, nil
}

func (t TLV) String(tag byte) (string, bool, error) {
	value, ok := t[tag]
	if !ok {
		return "", false, nil
	}
	if n := len(value); n > 0 && value[n-1] == 0 {
		value = value[:n-1]
	}
	if !utf8.Valid(value) {
		return "", true, fmt.Errorf("%w: tag %#02x contains invalid UTF-8", ErrMalformedTLV, tag)
	}
	return string(value), true, nil
}
