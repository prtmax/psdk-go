package rgb

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"slices"
	"strconv"

	_ "golang.org/x/image/bmp"
)

type ImageMode byte

const (
	Overwrite ImageMode = iota
	OR
	XOR
	Raw
	JPEG
	PNG
	BMP
)

type ImageQuality byte

const (
	Fast ImageQuality = iota
	Detailed
	Photo
)

type ImageOptions struct {
	X, Y    int32
	Mode    ImageMode
	Quality ImageQuality
}

func DefaultImageOptions() ImageOptions { return ImageOptions{Mode: JPEG, Quality: Fast} }

const maxImagePixels = 64 << 20

func imageSize(data []byte, opts ImageOptions) (image.Point, error) {
	if opts.Mode > BMP || opts.Quality > Photo {
		return image.Point{}, errors.New("invalid RGB bitmap mode or quality")
	}
	reader := bytes.NewReader(data)
	config, _, err := image.DecodeConfig(reader)
	if err != nil {
		return image.Point{}, fmt.Errorf("decode RGB bitmap header: %w", err)
	}
	if config.Width < 1 || config.Height < 1 || config.Width > maxImagePixels/config.Height {
		return image.Point{}, fmt.Errorf("unsupported RGB bitmap size %dx%d", config.Width, config.Height)
	}
	reader.Reset(data)
	im, _, err := image.Decode(reader)
	if err != nil {
		return image.Point{}, fmt.Errorf("decode RGB bitmap: %w", err)
	}
	return im.Bounds().Size(), nil
}

func appendNumbers(dst []byte, numbers ...int) []byte {
	for i, n := range numbers {
		if i != 0 {
			dst = append(dst, ',')
		}
		dst = strconv.AppendInt(dst, int64(n), 10)
	}
	return dst
}

func appendImageFields(dst []byte, s image.Point, length int, opts ImageOptions) []byte {
	return appendNumbers(dst, int(opts.X), int(opts.Y), s.X, s.Y, int(opts.Quality), int(opts.Mode), length)
}

// AppendBitmap forwards the original image bytes. The mode is a firmware
// instruction independent of the image format used to derive its dimensions.
func AppendBitmap(dst, data []byte, opts ImageOptions) ([]byte, error) {
	size, err := imageSize(data, opts)
	if err != nil {
		return dst, err
	}
	return appendBitmap(dst, data, size, opts), nil
}

func appendBitmap(dst, data []byte, size image.Point, opts ImageOptions) []byte {
	var head [96]byte
	prefix := appendImageFields(append(head[:0], "BITMAP "...), size, len(data), opts)
	dst = slices.Grow(dst, len(prefix)+1+len(data)+4)
	dst = append(dst, prefix...)
	dst = append(dst, ',')
	dst = append(dst, data...)
	return append(dst, "\r\n\r\n"...)
}

type PrintJobOptions struct {
	Bitmap                              ImageOptions
	PaperWidthMM, PaperHeightMM, Copies int32
}

// AppendPrintJob appends a complete offline RGB job. It preserves the input
// image bytes and requires paper size and copy count to be selected by the
// caller. Use ImageTransfer instead for devices that require BITMAP_SN.
func AppendPrintJob(dst, data []byte, opts PrintJobOptions) ([]byte, error) {
	if err := opts.validate(); err != nil {
		return dst, err
	}
	size, err := imageSize(data, opts.Bitmap)
	if err != nil {
		return dst, err
	}
	return appendPrintJob(dst, data, size, opts), nil
}

func (o PrintJobOptions) validate() error {
	if o.PaperWidthMM <= 0 || o.PaperHeightMM <= 0 || o.Copies <= 0 ||
		o.Bitmap.X < 0 || o.Bitmap.Y < 0 || o.Bitmap.Mode > BMP || o.Bitmap.Quality > Photo {
		return errors.New("invalid RGB print job options")
	}
	return nil
}

func appendPrintJob(dst, data []byte, size image.Point, opts PrintJobOptions) []byte {
	page := Page(opts.PaperWidthMM, opts.PaperHeightMM)
	print := Print(opts.Copies)
	dst = slices.Grow(dst, len(data)+len(page)+len(Clear)+len(print)+101)
	dst = Clear.AppendTo(page.AppendTo(dst))
	dst = appendBitmap(dst, data, size, opts.Bitmap)
	return print.AppendTo(dst)
}
