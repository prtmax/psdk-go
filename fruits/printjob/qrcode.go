// Package printjob encodes complete jobs without connecting to a printer.
package printjob

import (
	"errors"
	"fmt"
	"math"

	"github.com/prtmax/psdk-go/frame/father/command"
	cpclargs "github.com/prtmax/psdk-go/fruits/cpcl/args"
	"github.com/prtmax/psdk-go/fruits/esc"
	"github.com/prtmax/psdk-go/fruits/pos"
	tsplargs "github.com/prtmax/psdk-go/fruits/tspl/args"
	"github.com/prtmax/psdk-go/internal/nativeqr"
)

type Protocol string

const (
	ESC  Protocol = "esc"
	POS  Protocol = "pos"
	CPCL Protocol = "cpcl"
	TSPL Protocol = "tspl"
)

type Paper struct {
	WidthDots, HeightDots int
	DPI                   int // Required for TSPL SIZE in millimeters.
}

func (p Paper) validate(protocol Protocol) error {
	if p.WidthDots < 1 || p.HeightDots < 1 || p.WidthDots > math.MaxUint16 || p.HeightDots > math.MaxUint16 {
		return fmt.Errorf("invalid paper dimensions: %dx%d dots", p.WidthDots, p.HeightDots)
	}
	if protocol == TSPL && (p.DPI < 1 || p.DPI > math.MaxUint16) {
		return fmt.Errorf("invalid TSPL paper resolution: %d DPI", p.DPI)
	}
	return nil
}

// QRLayout applies to page-based CPCL and TSPL printers. All coordinates are
// in dots. The caller determines the available space for the QR symbol and text.
type QRLayout struct {
	Paper
	X, Y              int
	CellWidth         int
	TextX, FirstTextY int
	LineHeight        int
}

// EncodeQRCode builds a native QR job and appends the visible lines. Receipt
// protocols ignore layout; CPCL and TSPL require an explicit layout.
func EncodeQRCode(protocol Protocol, payload string, lines []string, layout QRLayout) ([]byte, error) {
	switch protocol {
	case ESC:
		return esc.EncodeQRCodeReceipt(payload, lines...)
	case POS:
		return pos.EncodeQRCodeReceipt(payload, lines...)
	case CPCL, TSPL:
	default:
		return nil, fmt.Errorf("unsupported print protocol %q", protocol)
	}
	if err := layout.Paper.validate(protocol); err != nil {
		return nil, err
	}
	if err := nativeqr.ValidateText(payload); err != nil {
		return nil, err
	}
	if payload == "" {
		return nil, errors.New("QR content is empty")
	}
	if layout.X < 0 || layout.X >= layout.WidthDots || layout.Y < 0 || layout.Y >= layout.HeightDots {
		return nil, errors.New("QR position is outside the label")
	}
	maxCellWidth := 20
	if protocol == TSPL {
		maxCellWidth = 10
	}
	if layout.CellWidth < 2 || layout.CellWidth > maxCellWidth {
		return nil, fmt.Errorf("%s QR cell width must be 2 to %d dots", protocol, maxCellWidth)
	}
	if len(lines) > 0 && (layout.TextX < 0 || layout.TextX >= layout.WidthDots || layout.FirstTextY < 0 ||
		layout.FirstTextY >= layout.HeightDots || layout.LineHeight <= 0 ||
		len(lines)-1 > (layout.HeightDots-1-layout.FirstTextY)/layout.LineHeight) {
		return nil, errors.New("QR job text positions are outside the label")
	}
	for _, line := range lines {
		if err := nativeqr.ValidateText(line); err != nil {
			return nil, err
		}
	}

	job := command.Make()
	if protocol == CPCL {
		job.PushText(cpclargs.NewCPage().SetSize(layout.WidthDots, layout.HeightDots).Clause().String())
		job.PushText(cpclargs.NewCQRCode().SetPosition(layout.X, layout.Y).SetWidth(layout.CellWidth).SetContent(payload).Clause().String())
		for i, line := range lines {
			text := cpclargs.NewCText().SetPosition(layout.TextX, layout.FirstTextY+i*layout.LineHeight).SetContent(line)
			job.PushText(text.Clause().String())
		}
		return job.PushText(cpclargs.NewCPrint().Clause().String()).Command().Binary(), nil
	}
	const mmPerInch = 25.4
	mmPerDot := mmPerInch / float64(layout.DPI)
	job.PushText(tsplargs.NewTSize().SetSizeMM(float64(layout.WidthDots)*mmPerDot, float64(layout.HeightDots)*mmPerDot).Clause().String())
	job.PushText(tsplargs.NewTClear().Clause().String())
	job.PushText(tsplargs.NewTQRCode().SetPosition(layout.X, layout.Y).SetCellWidth(layout.CellWidth).SetContent(payload).Clause().String())
	for i, line := range lines {
		text := tsplargs.NewTText().SetPosition(layout.TextX, layout.FirstTextY+i*layout.LineHeight).SetContent(line)
		job.PushText(text.Clause().String())
	}
	return job.PushText(tsplargs.NewTPrint().Clause().String()).Command().Binary(), nil
}
