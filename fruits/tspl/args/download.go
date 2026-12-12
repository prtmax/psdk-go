package args

import (
	"encoding/binary"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/prtmax/psdk-go/internal/printertext"
)

const maxDownloadBMPBytes = 32 << 20

// AppendTo appends a named DOWNLOAD F command. Use it instead of the
// legacy Clause method when the bitmap or filename can be invalid.
func (t *TDownloadBmp) AppendTo(dst []byte) ([]byte, error) {
	if t.FileName == "" || strings.IndexFunc(t.FileName, unicode.IsControl) >= 0 {
		return dst, errors.New("invalid TSPL download name")
	}
	layout, err := parseDownloadBMP(t.ImageData)
	if err != nil {
		return dst, err
	}
	file := printertext.Encode(quotedText.Replace(t.FileName), "GBK")
	dst = slices.Grow(dst, len(file)+len(t.ImageData)+32)
	dst = append(dst, `DOWNLOAD F,"`...)
	dst = append(dst, file...)
	dst = strconv.AppendInt(append(dst, '"', ','), int64(len(t.ImageData)), 10)
	dst = layout.appendBitmap(append(dst, ','), t.ImageData, false)
	return append(dst, '\r', '\n'), nil
}

type FlashBitmapFormat byte

const (
	FlashBitmapBinary FlashBitmapFormat = iota
	FlashBitmapDecimal
)

// AppendFlashBitmap appends an indexed bitmap download. Older firmware uses
// the decimal format; newer devices can accept the more compact binary form.
func AppendFlashBitmap(dst []byte, index byte, bmp []byte, format FlashBitmapFormat) ([]byte, error) {
	if format != FlashBitmapBinary && format != FlashBitmapDecimal {
		return dst, errors.New("invalid TSPL flash download format")
	}
	layout, err := parseDownloadBMP(bmp)
	if err != nil {
		return dst, err
	}
	if format == FlashBitmapBinary {
		dst = slices.Grow(dst, len(bmp)+32)
		dst = strconv.AppendUint(append(dst, "DOWNLOAD "...), uint64(index), 10)
		dst = strconv.AppendInt(append(dst, ','), int64(len(bmp)), 10)
		dst = layout.appendBitmap(append(dst, ','), bmp, true)
		return append(dst, '\r', '\n'), nil
	}
	data := layout.appendBitmap(nil, bmp, true)
	dst = slices.Grow(dst, len(data)*4+48)
	dst = strconv.AppendUint(append(dst, "DOWNLOAD 165,90,"...), uint64(index), 10)
	for shift := 0; shift < 32; shift += 8 {
		dst = strconv.AppendUint(append(dst, ','), uint64(byte(len(data)>>shift)), 10)
	}
	for _, b := range data {
		dst = strconv.AppendUint(append(dst, ','), uint64(b), 10)
	}
	return append(dst, ",0,\r\n"...), nil
}

type downloadBMP struct {
	offset, stride, rows, packed int
	keep                         byte
	invert                       bool
}

func parseDownloadBMP(p []byte) (downloadBMP, error) {
	var l downloadBMP
	if len(p) < 62 || len(p) > maxDownloadBMPBytes || string(p[:2]) != "BM" {
		return l, errors.New("invalid TSPL BMP file")
	}
	le := binary.LittleEndian
	size := int64(le.Uint32(p[2:]))
	offset, dib := int64(le.Uint32(p[10:])), int64(le.Uint32(p[14:]))
	if (size != 0 && size != int64(len(p))) || dib < 40 || offset < 14+dib+8 || offset > int64(len(p)) ||
		le.Uint16(p[26:]) != 1 || le.Uint16(p[28:]) != 1 || le.Uint32(p[30:]) != 0 {
		return l, errors.New("TSPL download requires an uncompressed one-bit BMP with a palette")
	}
	w, h := int64(int32(le.Uint32(p[18:]))), int64(int32(le.Uint32(p[22:])))
	if h < 0 {
		h = -h
	}
	if w <= 0 || h == 0 {
		return l, errors.New("invalid TSPL BMP dimensions")
	}
	stride := (w + 31) / 32 * 4
	if stride > (int64(len(p))-offset)/h {
		return l, errors.New("truncated TSPL BMP pixels")
	}
	l.offset, l.stride, l.rows, l.packed = int(offset), int(stride), int(h), int((w+7)/8)
	l.keep = 0xff << ((8 - w%8) % 8)
	palette := int(14 + dib)
	l.invert = p[palette] != 0xff || p[palette+1] != 0xff || p[palette+2] != 0xff
	return l, nil
}

func (l downloadBMP) appendBitmap(dst, bmp []byte, flash bool) []byte {
	start := len(dst)
	dst = append(dst, bmp...)
	p := dst[start+l.offset:]
	if flash && !l.invert {
		return dst
	}
	for i := 0; i < l.rows; i++ {
		row := p[i*l.stride : (i+1)*l.stride]
		if flash {
			for j := range row[:l.packed] {
				row[j] = ^row[j]
			}
			clear(row[l.packed:])
		} else {
			for j := range row[l.packed:] {
				row[l.packed+j] = 0xff
			}
		}
		row[l.packed-1] &= l.keep
	}
	return dst
}
