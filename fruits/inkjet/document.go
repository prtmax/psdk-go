package inkjet

import (
	"context"
	"errors"
	"image"
	"io"
	"math"
	"unsafe"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

type RasterDocumentOptions struct {
	Layout     colorcore.CanvasOptions
	Raster     RasterOptions
	Reverse    bool // Reverse sheets, retaining the order of slots on each sheet.
	Collate    bool // Repeat complete sets in software; otherwise the printer repeats each sheet.
	CacheBytes int  // Budget for encoded sheets reused across collated copies; zero disables caching.
}

// WriteRasterDocument groups pages by N-up capacity and streams a complete
// XPL job. It derives page count, raster resolution and color mode from the
// document and job; callers supply the number of copies in job.Copies.
func WriteRasterDocument(ctx context.Context, w io.Writer, job XPLJob, pages []*image.NRGBA, opts RasterDocumentOptions) error {
	n := opts.Layout.NUp
	if len(pages) == 0 || job.Copies == 0 || opts.CacheBytes < 0 || (n != 1 && n != 2 && n != 4 && n != 9) {
		return errors.New("invalid XPL document settings")
	}
	sheets := (len(pages)-1)/n + 1
	if uint64(sheets) > math.MaxUint32 || opts.Collate && uint64(sheets) > math.MaxUint32/uint64(job.Copies) {
		return errors.New("XPL document exceeds page limit")
	}
	job.PageCount = uint32(sheets)
	if opts.Collate {
		job.PageCount *= job.Copies
		job.Copies = 1
	}
	opts.Layout.DPIX, opts.Layout.DPIY = int(job.Resolution.X), int(job.Resolution.Y)
	opts.Raster.ColorMode = job.ColorMode
	remaining := opts.CacheBytes
	var cache map[int]XPLPage
	if opts.Collate && job.PageCount > uint32(sheets) && remaining > 0 {
		cache = make(map[int]XPLPage)
	}
	return WriteXPL(ctx, w, job, func(ctx context.Context, i uint32) (XPLPage, error) {
		index := int(i % uint32(sheets))
		if opts.Reverse {
			index = sheets - index - 1
		}
		if p, ok := cache[index]; ok {
			return p, nil
		}
		from := index * n
		sheet, err := PrepareRasterSheet(pages[from:from+min(n, len(pages)-from)], opts.Layout)
		if err != nil {
			return XPLPage{}, err
		}
		page, err := sheet.Encode(ctx, opts.Raster)
		if err == nil && cache != nil && i < uint32(sheets) && remaining > 0 {
			// Charge slice capacity, not just compressed wire length. Leave
			// room for map bookkeeping in addition to the stored page.
			cost := int64(2*unsafe.Sizeof(XPLPage{})) + int64(cap(page.Bands))*int64(unsafe.Sizeof(XPLBand{}))
			for _, band := range page.Bands {
				cost += int64(cap(band.JBIG))
			}
			if cost <= int64(remaining) {
				cache[index] = page
				remaining -= int(cost)
			}
		}
		return page, err
	})
}
