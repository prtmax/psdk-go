package printjob

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"

	"github.com/prtmax/psdk-go/fruits/inkjet"
	"github.com/prtmax/psdk-go/fruits/rgb"
)

const (
	RGB Protocol = "rgb"
	XPL Protocol = "xpl"
)

// SupportsImagePRN reports whether an image can be encoded as a complete
// offline job. Connection and interaction protocols are not PRN formats.
func (p Protocol) SupportsImagePRN() bool {
	return p.SupportsNativeQR() || p == RGB || p == XPL
}

// SupportsNativeQR reports whether EncodeQRCode can print a native QR symbol.
func (p Protocol) SupportsNativeQR() bool {
	switch p {
	case ESC, POS, CPCL, TSPL:
		return true
	default:
		return false
	}
}

type ImagePRNOptions struct {
	Thermal RasterOptions
	RGB     *rgb.RasterJobOptions
	XPL     *XPLImageOptions
}

type XPLImageOptions struct {
	Job    inkjet.XPLJob
	Raster inkjet.RasterOptions
}

// EncodeImagePRN returns a complete single-image print stream or no bytes on
// error. For XPL the caller supplies final raster pixels and paper dimensions
// in device dots. Use inkjet.WriteRasterDocument for paper fitting or N-up.
func EncodeImagePRN(ctx context.Context, protocol Protocol, img image.Image, opts ImagePRNOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if img == nil {
		return nil, errors.New("print image is required")
	}
	switch protocol {
	case ESC, POS, CPCL, TSPL:
		if opts.RGB != nil || opts.XPL != nil {
			return nil, errors.New("unexpected color options for a thermal job")
		}
		p, err := EncodeRasterWithOptions(protocol, img, opts.Thermal)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return p, nil
	case RGB:
		if opts.RGB == nil || opts.XPL != nil {
			return nil, errors.New("RGB image PRN requires RGB options only")
		}
		return rgb.AppendRasterJob(ctx, nil, img, *opts.RGB)
	case XPL:
		if opts.XPL == nil || opts.RGB != nil {
			return nil, errors.New("XPL image PRN requires XPL options only")
		}
		job, raster := opts.XPL.Job, opts.XPL.Raster
		if job.PageCount > 1 {
			return nil, errors.New("single-image XPL job cannot request more than one page")
		}
		job.PageCount = 1
		raster.ColorMode = job.ColorMode
		if img.Bounds().Dx() > int(raster.PageWidth) || img.Bounds().Dy() > int(raster.PageHeight) {
			return nil, errors.New("XPL image exceeds paper dimensions")
		}
		var out bytes.Buffer
		err := inkjet.WriteXPL(ctx, &out, job, func(ctx context.Context, _ uint32) (inkjet.XPLPage, error) {
			return inkjet.EncodeRasterImage(ctx, img, raster)
		})
		if err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	default:
		return nil, fmt.Errorf("unsupported image PRN protocol %q", protocol)
	}
}
