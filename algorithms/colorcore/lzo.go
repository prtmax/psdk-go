// Package colorcore contains the portable codecs used by color print protocols.
package colorcore

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
)

var ErrLZO = errors.New("invalid LZO1X stream")

const lzoMaxDistance = 49151

var lzoTable = sync.Pool{New: func() any { return new([16384]int) }}

func lzoHash(src []byte) uint32 {
	return (binary.LittleEndian.Uint32(src) * 0x1824429d) >> 18
}

func lzoExtend(dst []byte, n int) []byte {
	for n > 255 {
		dst = append(dst, 0)
		n -= 255
	}
	return append(dst, byte(n))
}

func lzoLiterals(dst, src []byte, first bool) []byte {
	n := len(src)
	switch {
	case n == 0:
		return dst
	case first && n <= 238:
		dst = append(dst, byte(17+n))
	case n <= 18 && !first:
		dst = append(dst, byte(n-3))
	default:
		dst = lzoExtend(append(dst, 0), n-18)
	}
	return append(dst, src...)
}

func lzoMatch(dst []byte, length, distance int, trail []byte) []byte {
	switch {
	case length <= 8 && distance <= 2048:
		off := distance - 1
		dst = append(dst, byte((length-1)<<5|(off&7)<<2|len(trail)), byte(off>>3))
	case distance <= 16384:
		if n := length - 2; n <= 31 {
			dst = append(dst, 32|byte(n))
		} else {
			dst = lzoExtend(append(dst, 32), n-31)
		}
		off := distance - 1
		dst = binary.LittleEndian.AppendUint16(dst, uint16(off<<2|len(trail)))
	default:
		off := distance - 0x4000
		base := byte(16 | ((off >> 11) & 8))
		if n := length - 2; n <= 7 {
			dst = append(dst, base|byte(n))
		} else {
			dst = lzoExtend(append(dst, base), n-7)
		}
		dst = binary.LittleEndian.AppendUint16(dst, uint16(off<<2|len(trail)))
	}
	return append(dst, trail...)
}

// AppendLZO1X appends a raw LZO1X stream, using the same match selection as the
// PSDK C and Dart encoders. dst must not overlap src.
func AppendLZO1X(dst, src []byte) []byte {
	if len(src) < 4 {
		return append(lzoLiterals(dst, src, true), 0x11, 0, 0)
	}
	table := lzoTable.Get().(*[16384]int)
	clear(table[:])
	defer lzoTable.Put(table)
	table[lzoHash(src)] = 1
	literal, length, distance := 0, 0, 0
	emitGap := func(end int) {
		gap := src[literal:end]
		if length == 0 {
			dst = lzoLiterals(dst, gap, true)
			return
		}
		if len(gap) <= 3 {
			dst = lzoMatch(dst, length, distance, gap)
			return
		}
		dst = lzoLiterals(lzoMatch(dst, length, distance, nil), gap, false)
	}
	for i := 1; i <= len(src)-4; {
		h := lzoHash(src[i:])
		pos := table[h] - 1
		table[h] = i + 1
		if pos < 0 || i-pos > lzoMaxDistance || src[pos] != src[i] || src[pos+1] != src[i+1] || src[pos+2] != src[i+2] {
			i++
			continue
		}
		n := 3
		for n <= len(src)-i-8 && binary.LittleEndian.Uint64(src[pos+n:]) == binary.LittleEndian.Uint64(src[i+n:]) {
			n += 8
		}
		for n < len(src)-i && src[pos+n] == src[i+n] {
			n++
		}
		emitGap(i)
		if i+n <= len(src)-4 {
			step := 1
			if n > 32 {
				step = 4
			}
			for j := i + 1; j < i+n; j += step {
				table[lzoHash(src[j:])] = j + 1
			}
		}
		length, distance, literal = n, i-pos, i+n
		i += n
	}
	emitGap(len(src))
	return append(dst, 0x11, 0, 0)
}

type lzoDecoder struct {
	src, out []byte
	limit    int
}

func (d *lzoDecoder) literal(n int) bool {
	if n > len(d.src) || n > d.limit-len(d.out) {
		return false
	}
	d.out = append(d.out, d.src[:n]...)
	d.src = d.src[n:]
	return true
}

func (d *lzoDecoder) match(n, distance int) bool {
	i := len(d.out)
	if distance > i || distance <= 0 || n > d.limit-i {
		return false
	}
	d.out = slices.Grow(d.out, n)[:i+n]
	// The reference may overlap its destination. Seed it with the prior bytes,
	// then double the initialized range instead of copying one byte at a time.
	copied := copy(d.out[i:], d.out[i-distance:i])
	for copied < n {
		copied += copy(d.out[i+copied:], d.out[i:i+copied])
	}
	return true
}

func (d *lzoDecoder) extended(base int) (int, bool) {
	n := base
	for i, b := range d.src {
		if b != 0 {
			d.src = d.src[i+1:]
			return n + int(b), true
		}
		if n > math.MaxInt-510 || n+255 > d.limit {
			return 0, false
		}
		n += 255
	}
	return 0, false
}

// AppendDecodedLZO1X decodes one raw stream to exactly size bytes, excluding
// dst's prefix. It rejects trailing data, invalid offsets and early EOF.
// A failed decode leaves the returned length unchanged. dst must not overlap src.
func AppendDecodedLZO1X(dst, src []byte, size int) ([]byte, error) {
	if size < 0 || size > math.MaxInt-len(dst) || len(src) < 3 {
		return dst, ErrLZO
	}
	base := len(dst)
	// Grow a small initial window. An untrusted expected size alone must not
	// force a full allocation for a stream that fails validation immediately.
	if cap(dst)-base < min(size, 4096) {
		dst = slices.Grow(dst, min(size, 4096))
	}
	// Reserve the prefix throughout decoding so reallocation keeps it intact.
	d := lzoDecoder{src: src, out: dst, limit: size + base}
	const (
		normal = iota
		first
		trail
	)
	state := normal
	if t := int(d.src[0]); t > 17 {
		d.src = d.src[1:]
		if !d.literal(t - 17) {
			return dst, ErrLZO
		}
		state = first
		if t < 21 {
			state = trail
		}
	}
	for len(d.src) > 0 {
		t := int(d.src[0])
		d.src = d.src[1:]
		var n, off, tail int
		switch {
		case t < 16 && state == normal:
			n = t + 3
			if t == 0 {
				var ok bool
				n, ok = d.extended(18)
				if !ok {
					return dst, ErrLZO
				}
			}
			if !d.literal(n) {
				return dst, ErrLZO
			}
			state = first
			continue
		case t < 16 || t >= 64:
			if len(d.src) < 1 {
				return dst, ErrLZO
			}
			b := int(d.src[0])
			d.src = d.src[1:]
			tail = t & 3
			if t >= 64 {
				n, off = (t>>5)+1, 1+(t>>2&7)+(b<<3)
			} else {
				n, off = 2, 1+(t>>2)+(b<<2)
				if state == first {
					n, off = n+1, off+2048
				}
			}
		default:
			mask := 31
			if t < 32 {
				mask = 7
			}
			n = (t & mask) + 2
			if n == 2 {
				var ok bool
				n, ok = d.extended(mask + 2)
				if !ok {
					return dst, ErrLZO
				}
			}
			if len(d.src) < 2 {
				return dst, ErrLZO
			}
			word := int(binary.LittleEndian.Uint16(d.src))
			d.src = d.src[2:]
			off, tail = word>>2, word&3
			if t >= 32 {
				off++
			} else {
				off += (t & 8) << 11
				if off == 0 {
					if t != 0x11 || word != 0 || len(d.src) != 0 || len(d.out) != d.limit {
						return dst, fmt.Errorf("%w: invalid end marker or output size", ErrLZO)
					}
					return d.out, nil
				}
				off += 0x4000
			}
		}
		if off > len(d.out)-base || !d.match(n, off) || !d.literal(tail) {
			return dst, ErrLZO
		}
		state = normal
		if tail != 0 {
			state = trail
		}
	}
	return dst, ErrLZO
}
