package sublimation

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
)

func settingFrame(op Opcode, size int) []byte {
	out := frame(op, size-8)
	out[1] = 0x77
	return out
}

func updateSetting(prior []byte, op Opcode, lengths ...int) ([]byte, error) {
	for _, n := range lengths {
		if len(prior) == n && string(prior[:4]) == string(op) && binary.LittleEndian.Uint32(prior[4:8]) == uint32(n-8) {
			out := settingFrame(op, n)
			copy(out[8:], prior[8:])
			return out, nil
		}
	}
	return nil, fmt.Errorf("invalid prior sublimation settings frame for opcode %x", string(op))
}

type CardSettings struct {
	CardType, StandardExit, ErrorExit, FeedingMode uint16
}

// BuildSetCardSettings accepts nil only to build the full 40-byte legacy
// command. Supply a prior response to retain existing reserved fields.
func BuildSetCardSettings(prior []byte, s CardSettings) ([]byte, error) {
	var out []byte
	if prior == nil {
		out = settingFrame(GetCardSetting, 40)
	} else {
		var err error
		out, err = updateSetting(prior, GetCardSetting, 40)
		if err != nil {
			return nil, err
		}
	}
	for i, pair := range [4]struct {
		tag   string
		value uint16
	}{{"CT", s.CardType}, {"SE", s.StandardExit}, {"EE", s.ErrorExit}, {"SS", s.FeedingMode}} {
		offset := 8 + i*4
		copy(out[offset:], pair.tag)
		binary.LittleEndian.PutUint16(out[offset+2:], pair.value)
	}
	return out, nil
}

type NetworkSettings struct {
	PrinterID               byte
	StaticIP                bool
	IP, Gateway, SubnetMask netip.Addr
}

func BuildSetNetworkSettings(s NetworkSettings) ([]byte, error) {
	out := settingFrame(GetNetworkSetting1, 40)
	out[8], out[9], out[10] = 'I', s.PrinterID, 'F'
	if s.StaticIP {
		out[11] = 0x80
	}
	for _, field := range [3]struct {
		offset int
		tag    byte
		addr   netip.Addr
	}{{12, 'S', s.IP}, {17, 'G', s.Gateway}, {22, 'M', s.SubnetMask}} {
		out[field.offset] = field.tag
		if _, err := AppendReversedIPv4(out[field.offset+1:field.offset+1], field.addr); err != nil {
			return nil, fmt.Errorf("network field %c: %w", field.tag, err)
		}
	}
	return out, nil
}

func BuildSetNetworkTimeout(prior []byte, seconds uint32) ([]byte, error) {
	out, err := updateSetting(prior, GetNetworkSetting2, 40, 44)
	if err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint32(out[23:], seconds)
	return out, nil
}

type ImageBalance struct{ Yellow, Magenta, Cyan, Black, Overlay int8 }

func BuildSetImageBalance(front bool, s ImageBalance) []byte {
	op := GetBackImageSetting
	if front {
		op = GetFrontImageSetting
	}
	out := settingFrame(op, 40)
	for i, v := range [5]int8{s.Yellow, s.Magenta, s.Cyan, s.Black, s.Overlay} {
		n := 8 + i*4
		out[n], out[n+1], out[n+2] = "YMCKO"[i], 'B', byte(v)
	}
	return out
}

func BuildSetPrinterSettings(prior []byte, buzzer bool, autoShutdownMinutes uint16) ([]byte, error) {
	if autoShutdownMinutes == 1 {
		return nil, errors.New("auto shutdown must be disabled (0) or at least two minutes")
	}
	out, err := updateSetting(prior, GetPrinterSetting, 40)
	if err != nil {
		return nil, err
	}
	out[9], out[11] = wireBool(buzzer), wireBool(autoShutdownMinutes != 0)
	binary.LittleEndian.PutUint16(out[14:], autoShutdownMinutes)
	return out, nil
}

func wireBool(v bool) byte {
	if v {
		return 1
	}
	return 0
}

type EDSSettings struct {
	Language, LCDContrast, LCDEnabled, ColorBrightness, USBIDEnabled, FeedBoxEmptyDetect *byte
}

func BuildSetEDSSettings(prior []byte, s EDSSettings) ([]byte, error) {
	out, err := updateSetting(prior, GetEDSSetting, 40)
	if err != nil {
		return nil, err
	}
	for i, p := range [6]*byte{s.Language, s.LCDContrast, s.LCDEnabled, s.ColorBrightness, s.USBIDEnabled, s.FeedBoxEmptyDetect} {
		if p != nil {
			out[[6]int{10, 13, 16, 22, 31, 37}[i]] = *p
		}
	}
	return out, nil
}

func BuildSetConsumablesSettings(ribbonType byte, nearEndAlert uint16) []byte {
	out := settingFrame(GetConsumablesSetting, 44)
	copy(out[8:], "RT")
	out[10] = ribbonType
	copy(out[12:], "RN")
	binary.LittleEndian.PutUint16(out[14:], nearEndAlert)
	return out
}

type MaintainSettings4 struct {
	IgnoreRibbonWhenInit, EncryptionRetryTimes *byte
	EncryptionRetryOffset                      *uint16
}

func BuildSetMaintainSettings4(prior []byte, s MaintainSettings4) ([]byte, error) {
	out, err := updateSetting(prior, GetMaintainSetting4, 40)
	if err != nil {
		return nil, err
	}
	if s.EncryptionRetryTimes != nil {
		out[31] = *s.EncryptionRetryTimes
	}
	if s.EncryptionRetryOffset != nil {
		binary.LittleEndian.PutUint16(out[34:], *s.EncryptionRetryOffset)
	}
	if s.IgnoreRibbonWhenInit != nil {
		out[38] = *s.IgnoreRibbonWhenInit
	}
	return out, nil
}

type MaintainSettings5 struct{ HoldCardOnEject, RecyclingBoxFullDetect *byte }

func BuildSetMaintainSettings5(prior []byte, s MaintainSettings5) ([]byte, error) {
	out, err := updateSetting(prior, GetMaintainSetting5, 44)
	if err != nil {
		return nil, err
	}
	if s.HoldCardOnEject != nil {
		out[10] = *s.HoldCardOnEject
	}
	if s.RecyclingBoxFullDetect != nil {
		out[13] = *s.RecyclingBoxFullDetect
	}
	return out, nil
}

func BuildSetMaintainSettings6(prior []byte, notEjectCardOnInit byte) ([]byte, error) {
	out, err := updateSetting(prior, GetMaintainSetting6, 44)
	if err != nil {
		return nil, err
	}
	copy(out[8:], "IE")
	out[10] = notEjectCardOnInit
	return out, nil
}
