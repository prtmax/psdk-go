package cpcl

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/prtmax/psdk-go/algorithms/thermalraster"
	"github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
	"github.com/prtmax/psdk-go/internal/thermalzlib"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const maxCanvasPixels = 16 << 20

type TextCanvasOptions struct {
	Font     types.Font
	Rotation types.Rotation
	Bold     bool
	Opacity  *uint8 // Nil is opaque; a pointer allows an explicit zero.
	// Dither composites over white and applies the CPCL canvas' 48-weight
	// diffusion kernel to convert partially transparent text into ink dots.
	Dither bool
	// Typeface is a reusable parsed OpenType font. Nil selects the vendor
	// Rust SDK's 5x7 glyph set; other characters use its question-mark glyph.
	Typeface *opentype.Font
}

// RenderTextCanvas rasterizes a label using the configured printer font
// height and a two-dot margin. The built-in typeface is single-line.
func RenderTextCanvas(text string, opts TextCanvasOptions) (*image.NRGBA, error) {
	if !utf8.ValidString(text) || len(text) > math.MaxUint16 || opts.Font.Height <= 0 || opts.Font.Height > 1024 {
		return nil, errors.New("invalid CPCL text or font height")
	}
	switch opts.Rotation {
	case types.Rotation0, types.Rotation90, types.Rotation180, types.Rotation270:
	default:
		return nil, errors.New("invalid CPCL canvas rotation")
	}
	opacity := byte(255)
	if opts.Opacity != nil {
		opacity = *opts.Opacity
	}
	var canvas *image.NRGBA
	var err error
	if opts.Typeface == nil {
		canvas, err = renderDotText(text, opts.Font.Height, opts.Bold, opacity)
	} else {
		canvas, err = renderFontText(text, opts.Typeface, opts.Font.Height, opts.Bold, opacity)
	}
	if err != nil {
		return nil, err
	}
	canvas = rotateCanvas(canvas, opts.Rotation)
	if opts.Dither {
		ditherCanvas(canvas)
	}
	return canvas, nil
}

func WriteTextCanvasPNG(w io.Writer, text string, opts TextCanvasOptions) error {
	if w == nil {
		return errors.New("CPCL canvas PNG writer is required")
	}
	canvas, err := RenderTextCanvas(text, opts)
	if err != nil {
		return err
	}
	return (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(w, canvas)
}

type CanvasRasterOptions struct {
	X, Y      int
	Compress  bool
	Threshold *uint8 // Nil uses the SDK's image threshold of 190.
}

// AppendCanvasRaster appends one CG or ZG command, terminated by CRLF.
func AppendCanvasRaster(dst []byte, img image.Image, opts CanvasRasterOptions) ([]byte, error) {
	if img == nil || !validCanvas(img.Bounds().Dx(), img.Bounds().Dy()) {
		return dst, errors.New("invalid CPCL canvas geometry")
	}
	threshold := 190
	if opts.Threshold != nil {
		threshold = int(*opts.Threshold)
	}
	packed, err := thermalraster.AppendBitmap(nil, img, thermalraster.Options{Threshold: threshold})
	if err != nil {
		return dst, err
	}
	if opts.Compress {
		packed = thermalzlib.Append(nil, packed)
	}
	arg := args.CImage{StartX: opts.X, StartY: opts.Y, Image: packed, Width: img.Bounds().Dx(), Height: img.Bounds().Dy(), Compress: opts.Compress}
	return append(arg.AppendTo(dst), '\r', '\n'), nil
}

// AppendCanvasImage accepts an externally rendered PNG, JPEG, or BMP.
func AppendCanvasImage(dst, encoded []byte, opts CanvasRasterOptions) ([]byte, error) {
	r := bytes.NewReader(encoded)
	cfg, _, err := image.DecodeConfig(r)
	if err != nil {
		return dst, err
	}
	if !validCanvas(cfg.Width, cfg.Height) {
		return dst, errors.New("CPCL canvas image exceeds pixel limits")
	}
	r.Reset(encoded)
	img, _, err := image.Decode(r)
	if err != nil {
		return dst, err
	}
	return AppendCanvasRaster(dst, img, opts)
}

// TextCanvas adds rendered text to an existing CPCL page without a PNG round trip.
func (b *BasicCPCL) TextCanvas(text string, textOpts TextCanvasOptions, rasterOpts CanvasRasterOptions) error {
	img, err := RenderTextCanvas(text, textOpts)
	if err != nil {
		return err
	}
	return b.CanvasRaster(img, rasterOpts)
}

func (b *BasicCPCL) CanvasRaster(img image.Image, opts CanvasRasterOptions) error {
	data, err := AppendCanvasRaster(nil, img, opts)
	if err != nil {
		return err
	}
	b.commander.PushBinaryWithNewline(data, false)
	return nil
}

func validCanvas(w, h int) bool {
	return w > 0 && h > 0 && w <= math.MaxUint16 && h <= math.MaxUint16 && h <= maxCanvasPixels/w
}

func blankCanvas(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	return img
}

func renderDotText(text string, height int, bold bool, opacity byte) (*image.NRGBA, error) {
	scale := max(1, height/7)
	count := max(1, utf8.RuneCountInString(text))
	w, h := 4+(count*6-1)*scale, 4+7*scale
	if !validCanvas(w, h) {
		return nil, errors.New("CPCL dot text exceeds canvas limits")
	}
	img := blankCanvas(w, h)
	x := 2
	for _, r := range text {
		for row, pattern := range canvasGlyph(r) {
			for col := 0; col < 5; col++ {
				if pattern&(16>>col) == 0 {
					continue
				}
				left, top := x+col*scale, 2+row*scale
				right := left + scale
				if bold {
					right++
				}
				for py := top; py < top+scale; py++ {
					for px := left; px < right; px++ {
						i := img.PixOffset(px, py)
						img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 0, 0, 0, opacity
					}
				}
			}
		}
		x += 6 * scale
	}
	return img, nil
}

func renderFontText(text string, typeface *opentype.Font, height int, bold bool, opacity byte) (*image.NRGBA, error) {
	face, err := opentype.NewFace(typeface, &opentype.FaceOptions{Size: float64(height), DPI: 72})
	if err != nil {
		return nil, err
	}
	defer face.Close()
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	metrics := face.Metrics()
	step := max(1, metrics.Height.Ceil())
	if len(lines) > math.MaxUint16/step {
		return nil, errors.New("CPCL text has too many lines")
	}
	left, top, right, bottom := 0, 0, 1, len(lines)*step
	baseline := metrics.Ascent.Ceil()
	// Bound each line before Fixed26_6 accumulation can overflow on extreme text.
	for y, line := range lines {
		var advance int64
		prev := rune(-1)
		for _, r := range line {
			if prev >= 0 {
				advance += int64(face.Kern(prev, r))
			}
			glyph, ok := face.GlyphAdvance(r)
			if !ok {
				return nil, errors.New("CPCL typeface does not contain all text glyphs")
			}
			advance += int64(glyph)
			if advance > math.MaxUint16*64 || advance < -math.MaxUint16*64 {
				return nil, errors.New("CPCL text line is too wide")
			}
			prev = r
		}
		bounds, _ := font.BoundString(face, line)
		left = min(left, bounds.Min.X.Floor())
		right = max(right, bounds.Max.X.Ceil(), fixed.Int26_6(advance).Ceil())
		top = min(top, baseline+y*step+bounds.Min.Y.Floor())
		bottom = max(bottom, baseline+y*step+bounds.Max.Y.Ceil())
	}
	if bold {
		right++
	}
	w, h := right-left+4, bottom-top+4
	if !validCanvas(w, h) {
		return nil, errors.New("CPCL OpenType text exceeds canvas limits")
	}
	img := blankCanvas(w, h)
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.NRGBA{A: opacity}), Face: face}
	for y, line := range lines {
		d.Dot = fixed.P(2-left, 2-top+baseline+y*step)
		d.DrawString(line)
		if bold {
			d.Dot = fixed.P(3-left, 2-top+baseline+y*step)
			d.DrawString(line)
		}
	}
	return img, nil
}

func rotateCanvas(img *image.NRGBA, rotation types.Rotation) *image.NRGBA {
	if rotation == types.Rotation0 {
		return img
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	result := img.Rect
	if rotation != types.Rotation180 {
		result = image.Rect(0, 0, h, w)
	}
	dst := image.NewNRGBA(result)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			nx, ny := w-1-x, h-1-y
			switch rotation {
			case types.Rotation90:
				nx, ny = h-1-y, x
			case types.Rotation270:
				nx, ny = y, w-1-x
			}
			p, q := img.PixOffset(x, y), dst.PixOffset(nx, ny)
			copy(dst.Pix[q:q+4], img.Pix[p:p+4])
		}
	}
	return dst
}

func ditherCanvas(img *image.NRGBA) {
	const divisor = 48
	weights := [3][5]int{{0, 0, 0, 7, 5}, {3, 5, 7, 5, 3}, {1, 3, 5, 3, 1}}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	buf := make([]float32, 3*w)
	rows := [3][]float32{buf[:w], buf[w : 2*w], buf[2*w:]}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			value := 255 - (255-float32(img.Pix[i]))*float32(img.Pix[i+3])/255 + rows[0][x]
			quantized := float32(0)
			if value >= 128 {
				quantized = 255
			}
			v := byte(quantized)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, v, v, 255
			delta := (value - quantized) / divisor
			for dy := 0; dy < 3 && dy+y < h; dy++ {
				for dx := max(-2, -x); dx <= min(2, w-1-x); dx++ {
					rows[dy][x+dx] += delta * float32(weights[dy][dx+2])
				}
			}
		}
		clear(rows[0])
		rows = [3][]float32{rows[1], rows[2], rows[0]}
	}
}
