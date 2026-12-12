// Package inkjet implements printer commands for the inkjet protocol family.
package inkjet

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode/utf8"
)

const (
	UEL               = "\x1b%-12345X"
	XPLStreamOpen     = UEL + "@PJL ENTER LANGUAGE=XPL\r\n"
	XPLPageEnd        = "\x58\x04\x00\x00"
	XPLJobEnd         = "\x58\x05\x00\x00" + UEL
	XPLMaxBandRows    = 300
	XPLJobHeaderSize  = 216
	XPLPageHeaderSize = 28
	XPLBandHeaderSize = 22
)

type Resolution struct{ X, Y uint16 }

var supportedDPI = [...]uint16{150, 300, 600, 1200}

func ResolutionFromWireID(id byte) (Resolution, bool) {
	if id >= 16 {
		return Resolution{}, false
	}
	return Resolution{supportedDPI[id/4], supportedDPI[id%4]}, true
}

func (r Resolution) WireID() (byte, bool) {
	for i, x := range supportedDPI {
		if r.X != x {
			continue
		}
		for j, y := range supportedDPI {
			if r.Y == y {
				return byte(i*4 + j), true
			}
		}
	}
	return 0, false
}

type Quality byte

const (
	QualityStandard Quality = iota
	QualityDraft
	QualityPhoto
	QualityFine
)

func (q Quality) DefaultResolution() (Resolution, bool) {
	switch q {
	case QualityStandard, QualityFine:
		return Resolution{600, 600}, true
	case QualityDraft:
		return Resolution{300, 600}, true
	case QualityPhoto:
		return Resolution{600, 1200}, true
	default:
		return Resolution{}, false
	}
}

type ColorMode byte

const (
	ColorCMYK ColorMode = iota
	ColorMixedBlack
	Monochrome
)

const (
	ChannelK byte = iota
	ChannelC
	ChannelM
	ChannelY
)

func (m ColorMode) mode() (channels string, color, subcolor byte) {
	switch m {
	case ColorCMYK:
		return "\x00\x01\x02\x03", 1, 0
	case ColorMixedBlack:
		return "\x01\x02\x03", 1, 2
	case Monochrome:
		return "\x00", 0, 1
	default:
		return "", 0, 0
	}
}

type JobMetadata struct {
	ID                                             uint32
	Name, Timestamp, Location, ClientIP, ClientMAC string
}

// ReferenceJobMetadata returns the metadata used by the vendor SDK fixtures.
func ReferenceJobMetadata() JobMetadata {
	return JobMetadata{1, "hello.txt", "2023-3-8 11:58:26", "Meeting Room 001", "0.0.0.0", "00:00:00:00:00:00"}
}

type XPLJob struct {
	Quality           Quality
	Resolution        Resolution
	Copies, PageCount uint32
	ColorMode         ColorMode
	Metadata          JobMetadata
}

// Header builds the 216-byte XPL job header. Copies and PageCount must be
// explicit: for collated copies, stream each copy's pages with Copies set to 1.
func (j XPLJob) Header() ([XPLJobHeaderSize]byte, error) {
	var out [XPLJobHeaderSize]byte
	channels, color, subcolor := j.ColorMode.mode()
	if _, ok := j.Resolution.WireID(); !ok || j.Quality > QualityFine || len(channels) == 0 || j.Copies == 0 || j.PageCount == 0 {
		return out, errors.New("invalid XPL job settings")
	}
	copy(out[:], "\x58\x01\xd4\x00")
	p := out[4:]
	put := binary.LittleEndian
	put.PutUint32(p[0:], j.Metadata.ID)
	for _, field := range []struct {
		slot  []byte
		value string
	}{
		{p[4:36], j.Metadata.Name}, {p[36:56], j.Metadata.Timestamp},
		{p[56:88], j.Metadata.Location}, {p[88:108], j.Metadata.ClientIP}, {p[108:140], j.Metadata.ClientMAC},
	} {
		if err := putCString(field.slot, field.value); err != nil {
			return [XPLJobHeaderSize]byte{}, err
		}
	}
	p[161], p[195] = 1, byte(j.Quality)
	put.PutUint32(p[198:], j.Copies)
	put.PutUint16(p[202:], j.Resolution.X)
	put.PutUint16(p[204:], j.Resolution.Y)
	p[206], p[207] = color, subcolor
	put.PutUint32(p[208:], j.PageCount)
	return out, nil
}

func putCString(slot []byte, value string) error {
	if !utf8.ValidString(value) {
		return errors.New("invalid UTF-8 in XPL metadata")
	}
	for i := 0; i < len(value); i++ {
		if value[i] == 0 {
			return errors.New("NUL in XPL metadata")
		}
	}
	n := min(len(slot)-1, len(value))
	for n < len(value) && !utf8.RuneStart(value[n]) {
		n--
	}
	copy(slot, value[:n])
	return nil
}

type XPLPage struct {
	PaperCode, MediaCode       byte
	Width, Height              uint16
	AlignedWidth, CanvasHeight uint16
	Bands                      []XPLBand
}

func (p XPLPage) Header(id uint32, mode ColorMode) ([XPLPageHeaderSize]byte, error) {
	var out [XPLPageHeaderSize]byte
	channels, _, _ := mode.mode()
	if id == 0 || len(channels) == 0 || p.Width == 0 || p.Height == 0 || p.CanvasHeight == 0 || p.AlignedWidth == 0 || p.AlignedWidth%8 != 0 {
		return out, errors.New("invalid XPL page settings")
	}
	copy(out[:], "\x58\x02\x18\x00")
	b := out[4:]
	put := binary.LittleEndian
	put.PutUint32(b[0:], id)
	b[4], b[9] = p.PaperCode, p.MediaCode
	put.PutUint16(b[5:], p.Width)
	put.PutUint16(b[7:], p.Height)
	put.PutUint16(b[16:], p.AlignedWidth)
	put.PutUint16(b[18:], p.CanvasHeight)
	b[20], b[21] = 1, byte(len(channels))
	put.PutUint16(b[22:], XPLMaxBandRows)
	return out, nil
}

type XPLBand struct {
	TopRow, AlignedWidth, Rows uint16
	Channel                    byte
	DotCount                   uint32
	JBIG                       []byte // ITU-T T.82 stream without the 20-byte BIH.
}

func (b XPLBand) Header() ([XPLBandHeaderSize]byte, error) {
	var out [XPLBandHeaderSize]byte
	if b.AlignedWidth == 0 || b.AlignedWidth%8 != 0 || b.Rows == 0 || b.Rows > XPLMaxBandRows ||
		b.Channel > ChannelY || len(b.JBIG) == 0 || uint64(len(b.JBIG)) > math.MaxUint32 ||
		b.DotCount > uint32(b.AlignedWidth)*uint32(b.Rows) {
		return out, errors.New("invalid XPL band settings")
	}
	copy(out[:], "\x58\x03\x12\x00")
	p := out[4:]
	put := binary.LittleEndian
	put.PutUint16(p[2:], b.TopRow)
	put.PutUint16(p[4:], b.AlignedWidth)
	put.PutUint16(p[6:], b.Rows)
	p[8], p[9] = 1, b.Channel
	put.PutUint32(p[10:], b.DotCount)
	put.PutUint32(p[14:], uint32(len(b.JBIG)))
	return out, nil
}

func (p XPLPage) validateBands(mode ColorMode) error {
	channels, _, _ := mode.mode()
	top, index := 0, 0
	for top < int(p.CanvasHeight) {
		rows := min(XPLMaxBandRows, int(p.CanvasHeight)-top)
		for i := 0; i < len(channels); i++ {
			if index >= len(p.Bands) {
				return errors.New("missing XPL band")
			}
			b := p.Bands[index]
			if int(b.TopRow) != top || int(b.Rows) != rows || b.AlignedWidth != p.AlignedWidth || b.Channel != channels[i] {
				return fmt.Errorf("unexpected XPL band %d geometry or channel order", index)
			}
			if _, err := b.Header(); err != nil {
				return fmt.Errorf("XPL band %d: %w", index, err)
			}
			index++
		}
		top += rows
	}
	if index != len(p.Bands) {
		return errors.New("unexpected extra XPL bands")
	}
	return nil
}

// WriteXPL writes pages provided in device order, one at a time. A page and its
// bands are validated before emitting its header; cancellation or write failure
// stops the stream without a success trailer. Use a deadline-aware writer for
// transport writes that may themselves block.
func WriteXPL(ctx context.Context, w io.Writer, job XPLJob, page func(context.Context, uint32) (XPLPage, error)) error {
	if w == nil || page == nil {
		return errors.New("XPL writer and page source are required")
	}
	jobHeader, err := job.Header()
	if err != nil {
		return err
	}
	write := func(p []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
		return nil
	}
	if err := write([]byte(XPLStreamOpen)); err != nil {
		return err
	}
	if err := write(jobHeader[:]); err != nil {
		return err
	}
	for i := uint32(0); i < job.PageCount; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		p, err := page(ctx, i)
		if err != nil {
			return fmt.Errorf("XPL page %d: %w", i+1, err)
		}
		h, err := p.Header(i+1, job.ColorMode)
		if err != nil {
			return fmt.Errorf("XPL page %d: %w", i+1, err)
		}
		if err := p.validateBands(job.ColorMode); err != nil {
			return fmt.Errorf("XPL page %d: %w", i+1, err)
		}
		if err := write(h[:]); err != nil {
			return err
		}
		var bandHeader [XPLBandHeaderSize]byte
		for _, band := range p.Bands {
			bandHeader, _ = band.Header() // Validated with the whole page above.
			if err := write(bandHeader[:]); err != nil {
				return err
			}
			if err := write(band.JBIG); err != nil {
				return err
			}
		}
		if err := write([]byte(XPLPageEnd)); err != nil {
			return err
		}
	}
	return write([]byte(XPLJobEnd))
}
