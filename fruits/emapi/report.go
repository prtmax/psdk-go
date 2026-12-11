package emapi

import (
	"errors"
	"fmt"
)

// Optional preserves the difference between an absent TLV and a zero value.
type Optional[T any] struct {
	Value   T
	Present bool
}

func optional[T any](tag byte, read func(byte) (T, bool, error), firstError *error) Optional[T] {
	if *firstError != nil {
		return Optional[T]{}
	}
	value, present, err := read(tag)
	*firstError = err
	return Optional[T]{Value: value, Present: present}
}

const (
	PaperNormal = 0x00
	PaperOut    = 0x01
	PaperJam    = 0x02
	CoverNormal = 0x00
	CoverOpen   = 0x01
	FlowBusy    = 0x01
)

type Report struct {
	Command Command
	// Details is one of the report types below, or nil for unknown reports.
	Details any
}

type PrintResultReport struct{ Result byte }
type FlowControlReport struct{ State byte }
type UpgradeStatusReport struct{ Status byte }
type BluetoothConnectionReport struct{ State byte }

type PrinterStatusReport struct {
	PaperStatus, CoverStatus, BatteryState, Overheat, NFCPaperRecognition, BatteryLevelStage Optional[byte]
}

func (s PrinterStatusReport) OutOfPaper() bool {
	return s.PaperStatus.Present && s.PaperStatus.Value == PaperOut
}
func (s PrinterStatusReport) PaperJammed() bool {
	return s.PaperStatus.Present && s.PaperStatus.Value == PaperJam
}
func (s PrinterStatusReport) CoverOpened() bool {
	return s.CoverStatus.Present && s.CoverStatus.Value == CoverOpen
}
func (s PrinterStatusReport) HasBlockingFault() bool {
	return s.OutOfPaper() || s.PaperJammed() || s.CoverOpened()
}

type RFIDCardInfo struct {
	PaperModel, PaperLength, PaperWidth, PaperColor, PaperMaterialNumber Optional[string]
}

func readRFIDCardInfo(t TLV, err *error) RFIDCardInfo {
	return RFIDCardInfo{
		PaperModel:          optional(0x01, t.String, err),
		PaperLength:         optional(0x02, t.String, err),
		PaperWidth:          optional(0x03, t.String, err),
		PaperColor:          optional(0x04, t.String, err),
		PaperMaterialNumber: optional(0x05, t.String, err),
	}
}

type RFIDStatusReport struct {
	RFIDCardInfo
	RemainingPaperLength Optional[uint32]
}

type WiFiConfigStatusReport struct {
	SSID  Optional[string]
	State Optional[byte]
}

var ErrNotReport = errors.New("EMAPI command is not a report")

func (c Command) IsReport() bool {
	return (c.Type == TypeRequest && c.Parent == ParentReport) || c.Type == TypePassthroughRequest
}

// DecodeReport decodes unsolicited printer traffic while preserving unknown reports.
func DecodeReport(c Command) (Report, error) {
	if !c.IsReport() {
		return Report{}, ErrNotReport
	}
	r := Report{Command: c}
	if c.Type == TypePassthroughRequest {
		if c.Parent != ParentWiFi || c.Child != ChildWiFiConfigStatus {
			return r, nil
		}
		t, err := DecodeTLV(c.Payload)
		r.Details = WiFiConfigStatusReport{optional(0x01, t.String, &err), optional(0x02, t.Uint8, &err)}
		return r, err
	}
	switch c.Child {
	case ChildReportPrintResult, ChildReportFlowControl, ChildReportUpgradeStatus, ChildReportBluetoothConnection:
		if len(c.Payload) == 0 {
			return Report{}, fmt.Errorf("%w: report %#02x has no state byte", ErrPayloadLength, c.Child)
		}
		value := c.Payload[0]
		switch c.Child {
		case ChildReportPrintResult:
			r.Details = PrintResultReport{value}
		case ChildReportFlowControl:
			r.Details = FlowControlReport{value}
		case ChildReportUpgradeStatus:
			r.Details = UpgradeStatusReport{value}
		case ChildReportBluetoothConnection:
			r.Details = BluetoothConnectionReport{value}
		}
	case ChildReportPrinterStatus:
		t, err := DecodeTLV(c.Payload)
		r.Details = PrinterStatusReport{
			PaperStatus:         optional(0x01, t.Uint8, &err),
			CoverStatus:         optional(0x02, t.Uint8, &err),
			BatteryState:        optional(0x03, t.Uint8, &err),
			Overheat:            optional(0x04, t.Uint8, &err),
			NFCPaperRecognition: optional(0x05, t.Uint8, &err),
			BatteryLevelStage:   optional(0x06, t.Uint8, &err),
		}
		return r, err
	case ChildReportRFIDStatus:
		t, err := DecodeTLV(c.Payload)
		r.Details = RFIDStatusReport{readRFIDCardInfo(t, &err), optional(0x06, t.Uint32, &err)}
		return r, err
	}
	return r, nil
}

type PrinterFaultError struct{ Status PrinterStatusReport }

func (e *PrinterFaultError) Error() string {
	return fmt.Sprintf("EMAPI print stopped: out of paper=%t, paper jam=%t, cover open=%t",
		e.Status.OutOfPaper(), e.Status.PaperJammed(), e.Status.CoverOpened())
}
