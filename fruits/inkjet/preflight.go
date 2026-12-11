package inkjet

import (
	"errors"
	"io"
)

type PreflightOutcome uint8

const (
	PreflightProceed PreflightOutcome = iota
	PreflightWarning
	PreflightMonochrome
	PreflightBlocked
)

type CheckCode uint8

const (
	CheckAlreadyRunning CheckCode = 11 + iota
	CheckInvalidParams
	CheckAllInkEmpty
	CheckColorInkEmpty
	CheckBlackInkEmpty
	CheckAllInkLow
	CheckColorInkLow
	CheckBlackInkLow
)

// PreflightOptions changes supply handling only when explicitly requested.
type PreflightOptions struct {
	ColorMode                ColorMode
	ContinueOnLowSupply      bool
	MonochromeWhenColorEmpty bool
}

type PreflightResult struct {
	Outcome   PreflightOutcome
	ColorMode ColorMode
	CheckCode CheckCode
	FaultCode *uint32
}

func (r PreflightResult) CanProceed() bool { return r.Outcome != PreflightBlocked }

// EvaluatePreflight follows the Dart inkjet supply/channel rules. An unknown
// nonzero hardware fault blocks printing, even when the printer reports READY.
// Missing status fields are retained as unknown, rather than inventing faults.
func EvaluatePreflight(status RealtimeStatus, opts PreflightOptions) (PreflightResult, error) {
	r := PreflightResult{ColorMode: opts.ColorMode, FaultCode: copyStatusValue(status.Device.FaultCode)}
	if opts.ColorMode > Monochrome {
		r.Outcome, r.CheckCode = PreflightBlocked, CheckInvalidParams
		return r, errors.New("invalid inkjet preflight color mode")
	}
	var fault FaultCode
	if status.Device.FaultCode != nil {
		fault = FaultCode(*status.Device.FaultCode)
		info, known := fault.Info()
		if fault != 0 && (!known || !fault.IsInkLevel() && info.BlocksPrinting) {
			r.Outcome = PreflightBlocked
			return r, nil
		}
	}
	colorEmpty := fault >= FaultColorYInkLifeEnd && fault <= FaultColorCInkLifeEnd
	colorLow := fault >= FaultColorYInkLowLevel && fault <= FaultColorCInkLowLevel
	blackEmpty, blackLow := fault == FaultBlackInkLifeEnd, fault == FaultBlackInkLowLevel
	if supplies := status.Consumables; supplies != nil {
		for channel, cartridge := range supplies.Ink {
			if cartridge == nil {
				continue
			}
			if channel == int(ChannelK) {
				blackEmpty = blackEmpty || cartridge.State == InkEmpty || cartridge.State == InkError
				blackLow = blackLow || cartridge.State == InkLow
			} else {
				colorEmpty = colorEmpty || cartridge.State == InkEmpty || cartridge.State == InkError
				colorLow = colorLow || cartridge.State == InkLow
			}
		}
	}
	if opts.ColorMode != Monochrome && colorEmpty && !blackEmpty && opts.MonochromeWhenColorEmpty {
		r.ColorMode = Monochrome
		r.Outcome = PreflightMonochrome
		r.CheckCode = CheckAllInkEmpty
		if opts.ColorMode == ColorMixedBlack {
			r.CheckCode = CheckColorInkEmpty
		}
		if blackLow {
			r.CheckCode = CheckBlackInkLow
			if !opts.ContinueOnLowSupply {
				r.Outcome = PreflightBlocked
			}
		}
		return r, nil
	}
	var empty, low bool
	var emptyCode, lowCode CheckCode
	switch opts.ColorMode {
	case ColorCMYK:
		empty, low, emptyCode, lowCode = colorEmpty || blackEmpty, colorLow || blackLow, CheckAllInkEmpty, CheckAllInkLow
	case ColorMixedBlack:
		empty, low, emptyCode, lowCode = colorEmpty, colorLow, CheckColorInkEmpty, CheckColorInkLow
	case Monochrome:
		empty, low, emptyCode, lowCode = blackEmpty, blackLow, CheckBlackInkEmpty, CheckBlackInkLow
	}
	if empty {
		r.Outcome, r.CheckCode = PreflightBlocked, emptyCode
	} else if low {
		r.Outcome, r.CheckCode = PreflightBlocked, lowCode
		if opts.ContinueOnLowSupply {
			r.Outcome = PreflightWarning
		}
	}
	return r, nil
}

// CheckPreflight queries both the hardware and the consumables on one stream.
func CheckPreflight(stream io.ReadWriter, opts PreflightOptions) (PreflightResult, error) {
	request, _ := AppendXSLQuery(nil, QueryStatusUpdate, QueryConsumableInfo)
	query, err := QueryXSL(stream, request)
	if err != nil {
		return PreflightResult{Outcome: PreflightBlocked, ColorMode: opts.ColorMode}, err
	}
	var status RealtimeStatus
	status.Device = ParseDeviceStatus(query.Values["DEVICE STATUS"])
	status.Consumables = ParseConsumables(query.Values[QueryConsumableInfo])
	return EvaluatePreflight(status, opts)
}
