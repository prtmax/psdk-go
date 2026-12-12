package esc

import escargs "github.com/prtmax/psdk-go/fruits/esc/args"

// AppendRasterJob appends a framed normal-mode job for an already packed
// bitmap. Each row must contain ceil(width/8) bytes, MSB first, with 1 for ink.
func AppendRasterJob(dst, raster []byte, width, height int) []byte {
	return AppendRasterCommandJob(dst, escargs.EImage{Width: width, Height: height, ImageData: raster})
}

// AppendRasterCommandJob wraps an already prepared monochrome raster command.
func AppendRasterCommandJob(dst []byte, raster escargs.EImage) []byte {
	dst = append(dst, escProtocolHeader...)
	dst = raster.AppendTo(dst)
	return append(dst, escProtocolFooter...)
}
