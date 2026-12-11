package colorcore

import (
	"bytes"
	"errors"
	"math"
)

type T82Options byte

const (
	T82TypicalPrediction T82Options = 0x08
	T82TwoLineTemplate   T82Options = 0x40
	T82DefaultOptions               = T82TwoLineTemplate | T82TypicalPrediction
)

var ErrT82 = errors.New("invalid headerless T.82 band")

// Probability states shared with the ITU-T T.82 QM coders in PSDK C and Dart.
var qmTable = [...]struct {
	interval uint16
	lps, mps byte
	swap     byte
}{
	{0x5a1d, 1, 1, 1}, {0x2586, 14, 2, 0}, {0x1114, 16, 3, 0}, {0x080b, 18, 4, 0},
	{0x03d8, 20, 5, 0}, {0x01da, 23, 6, 0}, {0x00e5, 25, 7, 0}, {0x006f, 28, 8, 0},
	{0x0036, 30, 9, 0}, {0x001a, 33, 10, 0}, {0x000d, 35, 11, 0}, {0x0006, 9, 12, 0},
	{0x0003, 10, 13, 0}, {0x0001, 12, 13, 0}, {0x5a7f, 15, 15, 1}, {0x3f25, 36, 16, 0},
	{0x2cf2, 38, 17, 0}, {0x207c, 39, 18, 0}, {0x17b9, 40, 19, 0}, {0x1182, 42, 20, 0},
	{0x0cef, 43, 21, 0}, {0x09a1, 45, 22, 0}, {0x072f, 46, 23, 0}, {0x055c, 48, 24, 0},
	{0x0406, 49, 25, 0}, {0x0303, 51, 26, 0}, {0x0240, 52, 27, 0}, {0x01b1, 54, 28, 0},
	{0x0144, 56, 29, 0}, {0x00f5, 57, 30, 0}, {0x00b7, 59, 31, 0}, {0x008a, 60, 32, 0},
	{0x0068, 62, 33, 0}, {0x004e, 63, 34, 0}, {0x003b, 32, 35, 0}, {0x002c, 33, 9, 0},
	{0x5ae1, 37, 37, 1}, {0x484c, 64, 38, 0}, {0x3a0d, 65, 39, 0}, {0x2ef1, 67, 40, 0},
	{0x261f, 68, 41, 0}, {0x1f33, 69, 42, 0}, {0x19a8, 70, 43, 0}, {0x1518, 72, 44, 0},
	{0x1177, 73, 45, 0}, {0x0e74, 74, 46, 0}, {0x0bfb, 75, 47, 0}, {0x09f8, 77, 48, 0},
	{0x0861, 78, 49, 0}, {0x0706, 79, 50, 0}, {0x05cd, 48, 51, 0}, {0x04de, 50, 52, 0},
	{0x040f, 50, 53, 0}, {0x0363, 51, 54, 0}, {0x02d4, 52, 55, 0}, {0x025c, 53, 56, 0},
	{0x01f8, 54, 57, 0}, {0x01a4, 55, 58, 0}, {0x0160, 56, 59, 0}, {0x0125, 57, 60, 0},
	{0x00f6, 58, 61, 0}, {0x00cb, 59, 62, 0}, {0x00ab, 61, 63, 0}, {0x008f, 61, 32, 0},
	{0x5b12, 65, 65, 1}, {0x4d04, 80, 66, 0}, {0x412c, 81, 67, 0}, {0x37d8, 82, 68, 0},
	{0x2fe8, 83, 69, 0}, {0x293c, 84, 70, 0}, {0x2379, 86, 71, 0}, {0x1edf, 87, 72, 0},
	{0x1aa9, 87, 73, 0}, {0x174e, 72, 74, 0}, {0x1424, 72, 75, 0}, {0x119c, 74, 76, 0},
	{0x0f6b, 74, 77, 0}, {0x0d51, 75, 78, 0}, {0x0bb6, 77, 79, 0}, {0x0a40, 77, 48, 0},
	{0x5832, 80, 81, 1}, {0x4d1c, 88, 82, 0}, {0x438e, 89, 83, 0}, {0x3bdd, 90, 84, 0},
	{0x34ee, 91, 85, 0}, {0x2eae, 92, 86, 0}, {0x299a, 93, 87, 0}, {0x2516, 86, 71, 0},
	{0x5570, 88, 89, 1}, {0x4ca9, 95, 90, 0}, {0x44d9, 96, 91, 0}, {0x3e22, 97, 92, 0},
	{0x3824, 99, 93, 0}, {0x32b4, 99, 94, 0}, {0x2e17, 93, 86, 0}, {0x56a8, 95, 96, 1},
	{0x4f46, 101, 97, 0}, {0x47e5, 102, 98, 0}, {0x41cf, 103, 99, 0}, {0x3c3d, 104, 100, 0},
	{0x375e, 99, 93, 0}, {0x5231, 105, 102, 0}, {0x4c0f, 106, 103, 0}, {0x4639, 107, 104, 0},
	{0x415e, 103, 99, 0}, {0x5627, 105, 106, 1}, {0x50e7, 108, 107, 0}, {0x4b85, 109, 103, 0},
	{0x5597, 110, 109, 0}, {0x504f, 111, 107, 0}, {0x5a10, 110, 111, 1}, {0x5522, 112, 109, 0},
	{0x59eb, 112, 111, 1},
}

type qmEncoder struct {
	state, mps          [1024]byte
	a, c                uint32
	bits, pending, last int
	out                 []byte
}

func (e *qmEncoder) emit(b byte) {
	e.out = append(e.out, b)
	if b == 0xff {
		e.out = append(e.out, 0)
	}
}

func (e *qmEncoder) byteOut() {
	x := int(e.c >> 19)
	switch {
	case x > 0xff:
		if e.last >= 0 {
			e.emit(byte(e.last + 1))
		}
		for ; e.pending > 0; e.pending-- {
			e.out = append(e.out, 0)
		}
		e.last = x & 0xff
	case x == 0xff:
		e.pending++
	default:
		if e.last >= 0 {
			e.out = append(e.out, byte(e.last))
		}
		for ; e.pending > 0; e.pending-- {
			e.emit(0xff)
		}
		e.last = x
	}
	e.c &= 0x7ffff
}

func (e *qmEncoder) encode(cx int, pixel byte) {
	p := qmTable[e.state[cx]]
	interval := uint32(p.interval)
	e.a -= interval
	if pixel == e.mps[cx] {
		if e.a >= 0x8000 {
			return
		}
		if e.a < interval {
			e.c += e.a
			e.a = interval
		}
		e.state[cx] = p.mps
	} else {
		if e.a >= interval {
			e.c += e.a
			e.a = interval
		}
		e.state[cx] = p.lps
		e.mps[cx] ^= p.swap
	}
	for e.a < 0x8000 {
		e.a <<= 1
		e.c <<= 1
		e.bits--
		if e.bits == 0 {
			e.byteOut()
			e.bits = 8
		}
	}
}

func (e *qmEncoder) flush() []byte {
	x := (e.a - 1 + e.c) & 0xffff0000
	if x < e.c {
		x |= 0x8000
	}
	e.c = x << e.bits
	if e.c&0xf8000000 != 0 {
		if e.last >= 0 {
			e.emit(byte(e.last + 1))
		}
		if e.c&0x07fff800 != 0 {
			for ; e.pending > 0; e.pending-- {
				e.out = append(e.out, 0)
			}
		}
	} else {
		if e.last >= 0 {
			e.out = append(e.out, byte(e.last))
		}
		for ; e.pending > 0; e.pending-- {
			e.emit(0xff)
		}
	}
	if e.c&0x07fff800 != 0 {
		e.emit(byte(e.c >> 19))
		if e.c&0x7f800 != 0 {
			e.emit(byte(e.c >> 11))
		}
	}
	return append(e.out, 0xff, 0x02)
}

type qmDecoder struct {
	state, mps [1024]byte
	a, c       uint32
	bits       int
	src        []byte
	marker     bool
	bad        bool
}

func (d *qmDecoder) nextByte() uint32 {
	if d.bad || d.marker {
		return 0
	}
	if len(d.src) == 0 {
		d.bad = true
		return 0
	}
	b := d.src[0]
	d.src = d.src[1:]
	if b != 0xff {
		return uint32(b)
	}
	if len(d.src) == 0 {
		d.bad = true
		return 0
	}
	code := d.src[0]
	d.src = d.src[1:]
	switch code {
	case 0:
		return 0xff
	case 2, 3:
		d.marker = true
	default:
		d.bad = true
	}
	return 0
}

func (d *qmDecoder) decode(cx int) byte {
	p := qmTable[d.state[cx]]
	interval := uint32(p.interval)
	d.a -= interval
	m := d.mps[cx]
	if d.c>>16 < d.a {
		if d.a >= 0x8000 {
			return m
		}
		if d.a < interval {
			d.state[cx] = p.lps
			d.mps[cx] ^= p.swap
			m ^= 1
		} else {
			d.state[cx] = p.mps
		}
	} else {
		d.c -= d.a << 16
		if d.a < interval {
			d.state[cx] = p.mps
		} else {
			d.state[cx] = p.lps
			d.mps[cx] ^= p.swap
			m ^= 1
		}
		d.a = interval
	}
	for d.a < 0x8000 {
		if d.bits == 0 {
			d.c |= d.nextByte() << 8
			d.bits = 8
		}
		d.a <<= 1
		d.c <<= 1
		d.bits--
	}
	return m
}

func t82Size(width, rows int, opts T82Options) (int, int, bool) {
	if width < 8 || width%8 != 0 || rows < 1 || opts & ^T82DefaultOptions != 0 || width/8 > math.MaxInt/rows {
		return 0, 0, false
	}
	return width / 8, width / 8 * rows, true
}

func rowBit(row []byte, x int) byte {
	if x>>3 >= len(row) {
		return 0
	}
	return row[x>>3] >> uint(7-x&7) & 1
}

// window carries the T.82 template across a row, requiring only the incoming
// pixels instead of rebuilding the 10-bit context for each symbol.
type t82Window struct {
	prev, older         []byte
	above, far, history int
	two                 bool
}

func newWindow(prev, older []byte, two bool) t82Window {
	w := t82Window{prev: prev, older: older, two: two}
	w.above = int(rowBit(prev, 0)<<2 | rowBit(prev, 1)<<1 | rowBit(prev, 2))
	w.far = int(rowBit(older, 0)<<1 | rowBit(older, 1))
	return w
}

func (w *t82Window) context() int {
	if w.two {
		return w.above<<4 | w.history
	}
	return w.far<<7 | w.above<<2 | w.history
}

func (w *t82Window) advance(x int, pixel byte) {
	if w.two {
		w.above = (w.above<<1 | int(rowBit(w.prev, x+3))) & 63
		w.history = (w.history<<1 | int(pixel)) & 15
	} else {
		w.above = (w.above<<1 | int(rowBit(w.prev, x+3))) & 31
		w.far = (w.far<<1 | int(rowBit(w.older, x+2))) & 7
		w.history = (w.history<<1 | int(pixel)) & 3
	}
}

func predictedRow(row, prev []byte) bool {
	if prev != nil {
		return bytes.Equal(row, prev)
	}
	for _, b := range row {
		if b != 0 {
			return false
		}
	}
	return true
}

// AppendT82Band emits a single headerless JBIG-1 stripe. Bits are packed MSB
// first, rows are byte-aligned, and dst must not overlap packed.
func AppendT82Band(dst, packed []byte, width, rows int, opts T82Options) ([]byte, error) {
	stride, size, ok := t82Size(width, rows, opts)
	if !ok || len(packed) != size {
		return dst, ErrT82
	}
	e := qmEncoder{a: 0x10000, bits: 11, last: -1, out: dst}
	two, tp := opts&T82TwoLineTemplate != 0, opts&T82TypicalPrediction != 0
	tpContext := 0x0e5
	if two {
		tpContext = 0x195
	}
	var prev, older []byte
	lastTypical := false
	for y := 0; y < rows; y++ {
		row := packed[y*stride : (y+1)*stride]
		typical := false
		if tp {
			typical = predictedRow(row, prev)
			var same byte
			if typical == lastTypical {
				same = 1
			}
			e.encode(tpContext, same)
			lastTypical = typical
		}
		if !typical {
			w := newWindow(prev, older, two)
			for x := 0; x < width; x++ {
				p := rowBit(row, x)
				e.encode(w.context(), p)
				w.advance(x, p)
			}
		}
		older, prev = prev, row
	}
	return e.flush(), nil
}

// DecodeT82Band decodes one headerless band of a known size. maxBytes caps
// output allocation for dimensions obtained from a device or file.
func DecodeT82Band(src []byte, width, rows int, opts T82Options, maxBytes int) ([]byte, error) {
	stride, size, ok := t82Size(width, rows, opts)
	if !ok || size > maxBytes || len(src) < 2 || src[len(src)-2] != 0xff || (src[len(src)-1] != 2 && src[len(src)-1] != 3) {
		return nil, ErrT82
	}
	d := qmDecoder{a: 0x10000, src: src}
	d.c = d.nextByte()<<24 | d.nextByte()<<16
	out := make([]byte, size)
	two, tp := opts&T82TwoLineTemplate != 0, opts&T82TypicalPrediction != 0
	tpContext := 0x0e5
	if two {
		tpContext = 0x195
	}
	var prev, older []byte
	typical := false
	for y := 0; y < rows && !d.bad; y++ {
		row := out[y*stride : (y+1)*stride]
		if tp && d.decode(tpContext) == 0 {
			typical = !typical
		}
		if typical {
			copy(row, prev)
		} else {
			w := newWindow(prev, older, two)
			for x := 0; x < width && !d.bad; x++ {
				p := d.decode(w.context())
				row[x>>3] |= p << uint(7-x&7)
				w.advance(x, p)
			}
		}
		older, prev = prev, row
	}
	for i := 0; i < 8 && !d.marker && !d.bad; i++ {
		d.nextByte()
	}
	if d.bad || !d.marker || len(d.src) != 0 {
		return nil, ErrT82
	}
	return out, nil
}
