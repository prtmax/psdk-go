package inkjet

import (
	"regexp"
	"strconv"
	"strings"
)

type DeviceState string

const (
	DeviceInitializing DeviceState = "INIT"
	DeviceReady        DeviceState = "READY"
	DevicePrinting     DeviceState = "PRINT"
	DeviceError        DeviceState = "ERROR"
)

type DeviceStatus struct {
	State     DeviceState
	FaultCode *uint32 // Retains codes introduced by newer firmware.
}

type InkState string

const (
	InkNormal InkState = "NORMAL"
	InkLow    InkState = "LOW"
	InkEmpty  InkState = "ZERO"
	InkError  InkState = "ERROR"
)

type CartridgeStatus struct {
	State   InkState
	Percent int
}

type Consumables struct {
	Ink        [4]*CartridgeStatus // Indexed by ChannelK, ChannelC, ChannelM, ChannelY.
	Capability string
}

type BatteryState string

const (
	BatteryCharge    BatteryState = "CHARGE"
	BatteryDischarge BatteryState = "DISCHARGE"
	BatteryLow       BatteryState = "LOW"
	BatteryNone      BatteryState = "NONE"
)

type BatteryStatus struct {
	State   BatteryState
	Percent *int
}

type PrintState string

const (
	PrintNormal   PrintState = "NORMAL"
	PrintCanceled PrintState = "CANCEL"
	PrintDone     PrintState = "DONE"
)

type JobStatus struct {
	State PrintState
	ID    *int
	Name  string
}
type PageStatus struct {
	State      PrintState
	ID, Copies *int
}

type RealtimeStatus struct {
	Device      DeviceStatus
	Job         JobStatus
	Page        PageStatus
	Consumables *Consumables
	Battery     *BatteryStatus
}

func stripXSLQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func xslInt(s string) *int {
	n, err := strconv.Atoi(stripXSLQuotes(s))
	if err != nil {
		return nil
	}
	return &n
}

// walkStatusFields splits only unquoted commas in a PJL push value.
func walkStatusFields(s string, field func(k, v string)) string {
	primary := ""
	start := 0
	first, quoted := true, false
	for i := 0; i <= len(s); i++ {
		if i < len(s) {
			if s[i] == '"' {
				quoted = !quoted
			}
			if s[i] != ',' || quoted {
				continue
			}
		}
		item := strings.TrimSpace(s[start:i])
		if first {
			primary = strings.ToUpper(stripXSLQuotes(item))
			first = false
		} else if k, v, ok := strings.Cut(item, "="); ok {
			field(strings.ToUpper(strings.TrimSpace(k)), strings.TrimSpace(v))
		}
		start = i + 1
	}
	return primary
}

func ParseDeviceStatus(s string) DeviceStatus {
	var out DeviceStatus
	state := walkStatusFields(s, func(k, v string) {
		if k != "CODE" {
			return
		}
		v = stripXSLQuotes(v)
		base := 10
		if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
			base = 16
			v = v[2:]
		}
		if n, err := strconv.ParseUint(v, base, 32); err == nil {
			v := uint32(n)
			out.FaultCode = &v
		}
	})
	switch state {
	case "INIT", "CHECKING":
		out.State = DeviceInitializing
	case "READY", "IDLE", "ONLINE":
		out.State = DeviceReady
	case "PRINT", "PRINTING", "WORKING":
		out.State = DevicePrinting
	case "ERROR", "WARNING":
		out.State = DeviceError
	}
	return out
}

var cartridgePattern = regexp.MustCompile(`(?i)\[([CMYK])\s*=\s*([a-z]+)\s*,\s*PERCENT\s*=\s*(-?[0-9]+)\]`)

func ParseConsumables(s string) *Consumables {
	out := new(Consumables)
	found := false
	for _, match := range cartridgePattern.FindAllStringSubmatch(s, -1) {
		idx := strings.Index("KCMY", strings.ToUpper(match[1]))
		state := InkState(strings.ToUpper(match[2]))
		if state == "EMPTY" {
			state = InkEmpty
		}
		switch state {
		case InkNormal, InkLow, InkEmpty, InkError:
			percent, _ := strconv.Atoi(match[3])
			out.Ink[idx] = &CartridgeStatus{state, percent}
			found = true
		}
	}
	if !found {
		return nil
	}
	upper := strings.ToUpper(s)
	for _, m := range [...]string{"CMYK", "CMY", "MONO"} {
		if strings.Contains(upper, m) {
			out.Capability = m
			break
		}
	}
	return out
}

func ParseBatteryStatus(s string) *BatteryStatus {
	var percent *int
	state := BatteryState(walkStatusFields(s, func(k, v string) {
		if k == "PERCENT" {
			percent = xslInt(v)
		}
	}))
	switch state {
	case BatteryCharge, BatteryDischarge, BatteryLow, BatteryNone:
		return &BatteryStatus{state, percent}
	default:
		return nil
	}
}

// ApplyPush applies one recognized status line; unknown noise is ignored.
func (r *RealtimeStatus) ApplyPush(line string) bool {
	line = strings.TrimSpace(strings.ReplaceAll(line, UEL, ""))
	k, v, ok := pjlField(line)
	if !ok {
		return false
	}
	switch k {
	case "DEVICE STATUS":
		value := ParseDeviceStatus(v)
		if value.State == "" && value.FaultCode == nil {
			return false
		}
		if value.State != "" {
			r.Device.State = value.State
		}
		r.Device.FaultCode = value.FaultCode
	case "JOB STATUS":
		var id *int
		var name *string
		state := PrintState(walkStatusFields(v, func(field, raw string) {
			switch field {
			case "ID":
				id = xslInt(raw)
			case "NAME":
				s := stripXSLQuotes(raw)
				name = &s
			}
		}))
		if !validPrintState(state) {
			return false
		}
		r.Job.State = state
		if id != nil {
			r.Job.ID = id
		}
		if name != nil {
			r.Job.Name = *name
		}
	case "PAGE STATUS":
		var id, copies *int
		state := PrintState(walkStatusFields(v, func(field, raw string) {
			switch field {
			case "ID":
				id = xslInt(raw)
			case "COPIES":
				copies = xslInt(raw)
			}
		}))
		if !validPrintState(state) {
			return false
		}
		r.Page.State = state
		if id != nil {
			r.Page.ID = id
		}
		if copies != nil {
			r.Page.Copies = copies
		}
	case "CONSUMABLE INFO", "CONSUMABLE STATUS":
		value := ParseConsumables(v)
		if value == nil {
			return false
		}
		r.Consumables = value
	case "BATTERY STATUS":
		value := ParseBatteryStatus(v)
		if value == nil {
			return false
		}
		r.Battery = value
	default:
		return false
	}
	return true
}

func validPrintState(s PrintState) bool {
	return s == PrintNormal || s == PrintCanceled || s == PrintDone
}
