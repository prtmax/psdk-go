package sublimation

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

type Ribbon byte

const (
	RibbonYMCKO   Ribbon = 4
	RibbonBlack   Ribbon = 10
	RibbonHalfYMC Ribbon = 13
	RibbonSilver  Ribbon = 40
	RibbonWhite   Ribbon = 42
)

const (
	ribbonDye = 1 << iota
	ribbonBlack
	ribbonSilver
	ribbonWhite
	ribbonOverlay
)

func (r Ribbon) panels() uint8 {
	switch r {
	case RibbonYMCKO, 12, RibbonHalfYMC, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		return ribbonDye | ribbonBlack | ribbonOverlay
	case RibbonBlack:
		return ribbonBlack
	case RibbonSilver:
		return ribbonSilver
	case RibbonWhite:
		return ribbonWhite
	default:
		return 0
	}
}

func (r Ribbon) Supported() bool { return r.panels() != 0 }

type DPIScale byte

const (
	DPI300x300  DPIScale = 1
	DPI300x600  DPIScale = 2
	DPI300x1200 DPIScale = 4
)

func (s DPIScale) resolved() (uint16, error) {
	if s == 0 {
		return 1, nil
	}
	if s != DPI300x300 && s != DPI300x600 && s != DPI300x1200 {
		return 0, fmt.Errorf("invalid sublimation DPI scale %d", s)
	}
	return uint16(s), nil
}

type ResinDither byte

const (
	ResinThreshold ResinDither = iota
	ResinNoDither
	ResinFloydSteinberg
	ResinBayer
)

type ResinOptions struct {
	Dither       ResinDither
	Threshold    *byte // Nil selects 128; a pointer allows an explicit zero.
	FontBeautify bool
}

type CardLayer struct {
	RGBA []byte // Straight RGBA, row-major, four bytes per pixel.
	DPI  DPIScale
}

type CardPage struct {
	Width, Height    uint16
	YMC, K, S, W     CardLayer // An empty layer is not printed.
	OffsetX, OffsetY uint16    // Dye-setting offsets in device dots.
	HalfOffset       uint16    // Distance from the half-ribbon origin.
	Overcoat         bool
	Resin            ResinOptions
}

type CardPageOptions struct {
	Ribbon           Ribbon
	Side             byte
	ICC              *colorcore.ICCTransform
	RequireOpaqueDye bool
	DyeCanvasHeight  uint16      // Zero uses page height.
	ResinCanvas      image.Point // Zero uses the firmware's 1016*dpi by 656 canvas.
	OvercoatSize     image.Point // Zero uses page size.
}

type CardPlane struct {
	Name    Plane
	Setting []byte // Nil when the preceding dye plane already set the geometry.
	Data    []byte
}

type EncodedCardPage struct{ Planes []CardPlane }

func (p EncodedCardPage) TotalBytes() (size int) {
	for _, plane := range p.Planes {
		size += len(plane.Setting) + len(plane.Data)
	}
	return size
}

const maxCardPixels = 16 << 20

// EncodeCardPage performs color conversion and compression without I/O. Job
// runners can validate and encode both sides before a physical card is fed.
func EncodeCardPage(ctx context.Context, page CardPage, opts CardPageOptions) (EncodedCardPage, error) {
	if err := ctx.Err(); err != nil {
		return EncodedCardPage{}, err
	}
	count := uint64(page.Width) * uint64(page.Height)
	panels := opts.Ribbon.panels()
	if count == 0 || count > maxCardPixels || panels == 0 || opts.Side > 2 {
		return EncodedCardPage{}, errors.New("invalid card geometry, ribbon, or print side")
	}
	if page.Overcoat && panels&ribbonOverlay == 0 {
		return EncodedCardPage{}, errors.New("ribbon does not support overcoat")
	}
	inputs := [...]struct {
		layer CardLayer
		bit   uint8
		name  Plane
	}{{page.YMC, ribbonDye, Yellow}, {page.K, ribbonBlack, Black}, {page.S, ribbonSilver, Silver}, {page.W, ribbonWhite, White}}
	var scales [4]uint16
	planeCount := 0
	for i, in := range inputs {
		if len(in.layer.RGBA) == 0 {
			continue
		}
		if panels&in.bit == 0 || uint64(len(in.layer.RGBA)) != count*4 {
			return EncodedCardPage{}, fmt.Errorf("invalid %s layer for ribbon %d or card size", in.name, opts.Ribbon)
		}
		var err error
		scales[i], err = in.layer.DPI.resolved()
		if err != nil {
			return EncodedCardPage{}, err
		}
		planeCount++
	}
	if scales[0] != 0 {
		planeCount += 2
	}
	if page.Overcoat {
		planeCount++
	}
	if planeCount == 0 {
		return EncodedCardPage{}, errors.New("card page has no enabled planes")
	}
	if page.Resin.Dither > ResinBayer || !validSettingSize(opts.ResinCanvas) || !validSettingSize(opts.OvercoatSize) {
		return EncodedCardPage{}, errors.New("invalid card canvas or resin settings")
	}
	if page.HalfOffset != 0 && (opts.Ribbon != RibbonHalfYMC || scales[0] == 0) {
		return EncodedCardPage{}, errors.New("half offset requires a half-YMC dye layer")
	}
	out := EncodedCardPage{Planes: make([]CardPlane, 0, planeCount)}
	data := PlaneOptions{Width: page.Width, Height: page.Height, Ribbon: byte(opts.Ribbon), Side: opts.Side}
	if scale := scales[0]; scale != 0 {
		if uint32(page.Width)*uint32(scale) > math.MaxUint16 || opts.Ribbon == RibbonHalfYMC && page.HalfOffset > 508*scale {
			return EncodedCardPage{}, errors.New("sublimation dye width or half-offset exceeds protocol bounds")
		}
		dye := data
		if opts.Ribbon == RibbonHalfYMC {
			dye.HalfOffset = 508*scale - page.HalfOffset
		}
		height := opts.DyeCanvasHeight
		if height == 0 {
			height = page.Height
		}
		settings := buildPlaneSetting(DyeSetting, page.OffsetX, page.OffsetY, height, page.Width*scale, byte(scale))
		frames, err := dye.encodeYMC(page.YMC.RGBA, opts.ICC, !opts.RequireOpaqueDye)
		if err != nil {
			return EncodedCardPage{}, err
		}
		out.Planes = append(out.Planes, CardPlane{Yellow, settings[:], frames[0]}, CardPlane{Magenta, nil, frames[1]}, CardPlane{Cyan, nil, frames[2]})
	}
	var gray, scratch []byte
	for i := 1; i < len(inputs); i++ {
		if scales[i] == 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return EncodedCardPage{}, err
		}
		in := inputs[i]
		if gray == nil {
			work := make([]byte, 2*int(count))
			gray, scratch = work[:int(count):int(count)], work[int(count):]
		}
		if err := prepareResinGray(gray, in.layer.RGBA, int(page.Width), int(page.Height), page.Resin); err != nil {
			return EncodedCardPage{}, err
		}
		frame, err := data.AppendResinPlane(nil, scratch, in.name, gray)
		if err != nil {
			return EncodedCardPage{}, err
		}
		size := opts.ResinCanvas
		if size == (image.Point{}) {
			size = image.Pt(1016*int(scales[i]), 656)
		}
		// The card protocol uses 1B 4D for K/S/W and 1B 4B for overcoat.
		settings := buildPlaneSetting(OverlaySetting, 0, 0, uint16(size.Y), uint16(size.X), byte(scales[i]))
		out.Planes = append(out.Planes, CardPlane{in.name, settings[:], frame})
	}
	if page.Overcoat {
		if err := ctx.Err(); err != nil {
			return EncodedCardPage{}, err
		}
		overlay := data
		if size := opts.OvercoatSize; size != (image.Point{}) {
			if size.Y > maxCardPixels/size.X {
				return EncodedCardPage{}, errors.New("sublimation overcoat exceeds raster limit")
			}
			overlay.Width, overlay.Height = uint16(size.X), uint16(size.Y)
		}
		frame, err := overlay.EncodeOverlay()
		if err != nil {
			return EncodedCardPage{}, err
		}
		settings := buildPlaneSetting(ResinSetting, 0, 0, overlay.Height, overlay.Width, 1)
		out.Planes = append(out.Planes, CardPlane{Overlay, settings[:], frame})
	}
	if err := ctx.Err(); err != nil {
		return EncodedCardPage{}, err
	}
	return out, nil
}

func validSettingSize(size image.Point) bool {
	return size == (image.Point{}) || size.X > 0 && size.Y > 0 && size.X <= math.MaxUint16 && size.Y <= math.MaxUint16
}
