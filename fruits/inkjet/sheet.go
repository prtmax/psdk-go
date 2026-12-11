package inkjet

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

type rasterSlot struct {
	page    *image.NRGBA
	fit     image.Rectangle
	clip    image.Rectangle
	rotate  bool
	xOffset []int
}

// RasterSheet holds a prepared XPL page layout. Source images must not be
// modified while the sheet is in use. Multiple consumers can encode it safely.
type RasterSheet struct {
	geometry colorcore.CanvasGeometry
	slots    []rasterSlot
}

// PrepareRasterSheet plans one physical sheet. SourceSize in the options is
// replaced per source page to preserve each page's aspect and orientation.
func PrepareRasterSheet(pages []*image.NRGBA, options colorcore.CanvasOptions) (*RasterSheet, error) {
	if len(pages) == 0 || len(pages) > options.NUp || len(pages) > 9 {
		return nil, errors.New("XPL sheet page count exceeds N-up capacity or has no pages")
	}
	sheet := &RasterSheet{slots: make([]rasterSlot, 0, len(pages))}
	var offsets []int
	for i, p := range pages {
		if p == nil || p.Rect.Dx() <= 0 || p.Rect.Dy() <= 0 || p.Rect.Dx() > math.MaxInt/4 {
			return nil, fmt.Errorf("invalid XPL source page %d", i)
		}
		row := p.Rect.Dx() * 4
		if p.Stride < row || len(p.Pix) < row || p.Rect.Dy()-1 > (len(p.Pix)-row)/p.Stride {
			return nil, fmt.Errorf("invalid XPL source page %d stride", i)
		}
		options.SourceSize = p.Rect.Size()
		g, err := colorcore.ComputeCanvasGeometry(options)
		if err != nil {
			return nil, fmt.Errorf("XPL sheet page %d: %w", i, err)
		}
		if i == 0 {
			if g.CanvasSize.X > 65528 || g.CanvasSize.Y > math.MaxUint16 || g.PageSize.X > math.MaxUint16 || g.PageSize.Y > math.MaxUint16 {
				return nil, errors.New("sheet dimensions exceed XPL geometry limits")
			}
			sheet.geometry = g
			offsets = make([]int, 0, g.Printable.Dx()*g.Rows)
		}
		cell := g.Printable
		if options.NUp > 1 {
			w, h := cell.Dx()/g.Columns, cell.Dy()/g.Rows
			pos := cell.Min.Add(image.Pt(i%g.Columns*w, i/g.Columns*h))
			cell = image.Rectangle{Min: pos, Max: pos.Add(image.Pt(w, h))}
		}
		fit := g.Slots[i]
		clipped := fit.Intersect(cell)
		if clipped.Empty() {
			continue
		}
		start := len(offsets)
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			if g.RotateSource {
				sx := scaleIndex(x-fit.Min.X, p.Rect.Dy(), fit.Dx())
				offsets = append(offsets, (p.Rect.Dy()-1-sx)*p.Stride)
			} else {
				offsets = append(offsets, scaleIndex(x-fit.Min.X, p.Rect.Dx(), fit.Dx())*4)
			}
		}
		sheet.slots = append(sheet.slots, rasterSlot{p, fit, clipped, g.RotateSource, offsets[start:len(offsets)]})
	}
	return sheet, nil
}

func scaleIndex(at, src, dst int) int { return int(int64(at) * int64(src) / int64(dst)) }

func (s *RasterSheet) PageSize() image.Point   { return s.geometry.PageSize }
func (s *RasterSheet) CanvasSize() image.Point { return s.geometry.CanvasSize }

// Encode applies the layout while encoding stripes. The planned physical page
// dimensions override the PageWidth and PageHeight fields in opts.
func (s *RasterSheet) Encode(ctx context.Context, opts RasterOptions) (XPLPage, error) {
	if s == nil || s.geometry.CanvasSize.X == 0 {
		return XPLPage{}, errors.New("XPL sheet is not prepared")
	}
	canvas := s.CanvasSize()
	page := s.PageSize()
	opts.PageWidth, opts.PageHeight = uint16(page.X), uint16(page.Y)
	row := make([]byte, canvas.X*4)
	return encodeRasterRows(ctx, canvas.X, canvas.Y, opts, func(y int) []byte {
		s.renderRow(row, y)
		return row
	})
}

func (s *RasterSheet) renderRow(row []byte, y int) {
	for i := range row {
		row[i] = 255
	}
	for _, slot := range s.slots {
		if y < slot.clip.Min.Y || y >= slot.clip.Max.Y {
			continue
		}
		p := slot.page
		var base int
		if slot.rotate {
			base = scaleIndex(y-slot.fit.Min.Y, p.Rect.Dx(), slot.fit.Dy()) * 4
		} else {
			base = scaleIndex(y-slot.fit.Min.Y, p.Rect.Dy(), slot.fit.Dy()) * p.Stride
		}
		out := row[slot.clip.Min.X*4:]
		for i, src := range slot.xOffset {
			copy(out[i*4:i*4+4], p.Pix[base+src:base+src+4])
		}
	}
}
