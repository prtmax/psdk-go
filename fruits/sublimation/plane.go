package sublimation

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

const PlaneHeaderSize = 32

// The firmware spells the overlay plane OverCort.
type Plane string

const (
	Yellow  Plane = "Yellow"
	Magenta Plane = "Magenta"
	Cyan    Plane = "Cyan"
	Black   Plane = "Black"
	Silver  Plane = "Silver"
	White   Plane = "White"
	Overlay Plane = "OverCort"
)

type PlaneOptions struct {
	Width, Height      uint16
	Side, Ribbon, Mode byte
	HalfOffset         uint16
}

func (o PlaneOptions) Header(name Plane, payloadLength int) ([PlaneHeaderSize]byte, error) {
	var out [PlaneHeaderSize]byte
	if o.Width == 0 || o.Height == 0 || payloadLength <= 0 || uint64(payloadLength) > math.MaxUint32-24 {
		return out, errors.New("invalid sublimation plane geometry or payload length")
	}
	switch name {
	case Yellow, Magenta, Cyan, Overlay:
		if uint64(payloadLength) != uint64(o.Width)*uint64(o.Height) {
			return out, errors.New("invalid sublimation dye plane payload length")
		}
	case Black, Silver, White:
	default:
		return out, errors.New("invalid sublimation plane name")
	}
	out[0], out[1], out[2] = 0x1b, 0x44, o.Side
	put := binary.LittleEndian
	put.PutUint32(out[4:], uint32(payloadLength)+24)
	copy(out[8:16], name)
	out[16] = 0xff
	put.PutUint16(out[17:], o.Height)
	put.PutUint16(out[19:], o.Width)
	out[21], out[22] = o.Ribbon, o.Mode
	put.PutUint16(out[23:], o.HalfOffset)
	return out, nil
}

// AppendPlane emits the header and existing payload. Resin (K/S/W) payloads
// are already LZO1X-compressed; dye and overlay payloads are raw column-major.
func (o PlaneOptions) AppendPlane(dst []byte, name Plane, payload []byte) ([]byte, error) {
	if len(payload) > math.MaxInt-PlaneHeaderSize-len(dst) {
		return dst, errors.New("sublimation plane exceeds Go slice bounds")
	}
	h, err := o.Header(name, len(payload))
	if err != nil {
		return dst, err
	}
	dst = slices.Grow(dst, len(h)+len(payload))
	dst = append(dst, h[:]...)
	return append(dst, payload...), nil
}

// EncodeYMC accepts opaque row-major RGBA and writes all three dye frames in
// one traversal directly into final wire buffers. Indices are Y, M, and C.
func (o PlaneOptions) EncodeYMC(rgba []byte) ([3][]byte, error) {
	return o.EncodeYMCWithICC(rgba, nil)
}

// EncodeYMCWithICC applies an optional reusable ICC transform while writing
// the dye frames, without allocating a full-size corrected raster.
func (o PlaneOptions) EncodeYMCWithICC(rgba []byte, transform *colorcore.ICCTransform) ([3][]byte, error) {
	return o.encodeYMC(rgba, transform, false)
}

func (o PlaneOptions) encodeYMC(rgba []byte, transform *colorcore.ICCTransform, flatten bool) ([3][]byte, error) {
	var frames [3][]byte
	w, h := int(o.Width), int(o.Height)
	if w == 0 || h == 0 || uint64(w)*uint64(h)*4 != uint64(len(rgba)) {
		return frames, errors.New("sublimation RGBA does not match plane dimensions")
	}
	if !flatten {
		for i := 3; i < len(rgba); i += 4 {
			if rgba[i] != 0xff {
				return frames, errors.New("sublimation YMC requires opaque RGBA")
			}
		}
	}
	n := w * h
	for i, name := range [3]Plane{Yellow, Magenta, Cyan} {
		header, err := o.Header(name, n)
		if err != nil {
			return [3][]byte{}, err
		}
		frames[i] = make([]byte, PlaneHeaderSize+n)
		copy(frames[i], header[:])
	}
	yPlane, mPlane, cPlane := frames[0][PlaneHeaderSize:], frames[1][PlaneHeaderSize:], frames[2][PlaneHeaderSize:]
	// Small tiles keep both source rows and destination columns hot.
	const tile = 32
	for x0 := 0; x0 < w; x0 += tile {
		for y0 := 0; y0 < h; y0 += tile {
			for y := y0; y < min(y0+tile, h); y++ {
				src := (y*w + x0) * 4
				dst := x0*h + y
				for x := x0; x < min(x0+tile, w); x++ {
					r, g, b := rgba[src], rgba[src+1], rgba[src+2]
					if flatten && rgba[src+3] != 255 {
						r, g, b = colorcore.CompositeWhite(r, g, b, rgba[src+3])
					}
					if transform != nil {
						r, g, b = transform.RGB8(r, g, b)
					}
					yPlane[dst], mPlane[dst], cPlane[dst] = ^b, ^g, ^r
					src += 4
					dst += h
				}
			}
		}
	}
	return frames, nil
}

func (o PlaneOptions) EncodeOverlay() ([]byte, error) {
	n := uint64(o.Width) * uint64(o.Height)
	if n > math.MaxInt-PlaneHeaderSize || n > math.MaxUint32-24 {
		return nil, errors.New("sublimation overlay exceeds wire length")
	}
	h, err := o.Header(Overlay, int(n))
	if err != nil {
		return nil, err
	}
	out := make([]byte, PlaneHeaderSize+int(n))
	copy(out, h[:])
	for i := PlaneHeaderSize; i < len(out); i++ {
		out[i] = 0xff
	}
	return out, nil
}

// AppendResinDots maps row-major gray values to column-major K/S/W levels.
func (o PlaneOptions) AppendResinDots(dst, gray []byte) ([]byte, error) {
	w, h := int(o.Width), int(o.Height)
	if w == 0 || h == 0 || uint64(w)*uint64(h) != uint64(len(gray)) {
		return dst, errors.New("sublimation gray does not match plane dimensions")
	}
	dst = slices.Grow(dst, len(gray))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			switch gray[y*w+x] {
			case 0xff:
				dst = append(dst, 0)
			case 0x7f:
				dst = append(dst, 0xfa)
			default:
				dst = append(dst, 0xff)
			}
		}
	}
	return dst, nil
}

// AppendResinPlane maps gray levels and compresses a Black, Silver, or White
// plane. dst can be reused across planes; scratch must not alias gray or dst.
func (o PlaneOptions) AppendResinPlane(dst, scratch []byte, name Plane, gray []byte) ([]byte, error) {
	if name != Black && name != Silver && name != White {
		return dst, errors.New("expected a sublimation resin plane name")
	}
	resin, err := o.AppendResinDots(scratch[:0], gray)
	if err != nil {
		return dst, err
	}
	start := len(dst)
	out := append(dst, make([]byte, PlaneHeaderSize)...)
	out = colorcore.AppendLZO1X(out, resin)
	h, err := o.Header(name, len(out)-start-PlaneHeaderSize)
	if err != nil {
		return dst, err
	}
	copy(out[start:], h[:])
	return out, nil
}

type PlaneSetting byte

const (
	DyeSetting     PlaneSetting = 0x43
	OverlaySetting PlaneSetting = 0x4d
	ResinSetting   PlaneSetting = 0x4b
)

func (o PlaneOptions) SettingFrame(kind PlaneSetting) ([PlaneHeaderSize]byte, error) {
	if o.Width == 0 || o.Height == 0 || (kind != DyeSetting && kind != OverlaySetting && kind != ResinSetting) {
		return [PlaneHeaderSize]byte{}, errors.New("invalid sublimation print settings")
	}
	return buildPlaneSetting(kind, uint16(o.Side), o.Height, o.Width, uint16(o.Ribbon), o.Mode), nil
}

func buildPlaneSetting(kind PlaneSetting, arg0, arg1, arg2, arg3 uint16, mode byte) [PlaneHeaderSize]byte {
	var out [PlaneHeaderSize]byte
	out[0], out[1], out[4] = 0x1b, byte(kind), 24
	put := binary.LittleEndian
	put.PutUint16(out[8:], arg0)
	put.PutUint16(out[10:], arg1)
	put.PutUint16(out[12:], arg2)
	put.PutUint16(out[14:], arg3)
	out[17] = mode
	return out
}
