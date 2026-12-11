package sublimation

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

const (
	StatusReady uint32 = 0x4d000201
	StatusHold  uint32 = 0x4d000902
	StatusSetup uint32 = 0x4d100000
	NoError     uint32 = 0x45000000
	LowBattery  uint32 = 0x57000801
)

type PrinterStatus struct {
	Main, Error, Warning uint32
	PaperBox, RibbonBox  byte
	Battery, CacheSlots  byte
	Charging             bool
}

func DecodePrinterStatus(p []byte) (PrinterStatus, error) {
	if err := validateReply(p, GetPrinterStatus, 40); err != nil {
		return PrinterStatus{}, err
	}
	be := binary.BigEndian
	return PrinterStatus{
		Main: be.Uint32(p[16:]), Error: be.Uint32(p[24:]), Warning: be.Uint32(p[28:]),
		PaperBox: p[37] >> 3 & 7, RibbonBox: p[37] & 7,
		Battery: p[38] & 0x7f, Charging: p[38]&0x80 != 0, CacheSlots: p[39],
	}, nil
}

func (s PrinterStatus) IsLowBattery() bool { return s.Battery != 0 && s.Warning == LowBattery }

type CardPosition byte

const (
	CardAbsent      CardPosition = 0
	CardAtPrint     CardPosition = 1
	CardAtD300RW    CardPosition = 2
	CardAtFlipper   CardPosition = 3
	CardAtContact   CardPosition = 4
	CardAtRFID      CardPosition = 5
	CardAt3In1      CardPosition = 6
	CardAtMagFinish CardPosition = 7
	CardAtMagReady  CardPosition = 9
	CardAtFrontClip CardPosition = 10
	CardAtBackClip  CardPosition = 11
	CardUnknown     CardPosition = 12
)

func DecodeCardPosition(p []byte) (CardPosition, error) {
	if len(p) != 8 {
		return CardUnknown, fmt.Errorf("invalid card position reply length %d", len(p))
	}
	if err := validateReply(p, GetCardPosition, 8); err != nil {
		return CardUnknown, err
	}
	switch pos := CardPosition(p[6]); pos {
	case CardAbsent, CardAtPrint, CardAtD300RW, CardAtFlipper, CardAtContact, CardAtRFID, CardAt3In1,
		CardAtMagFinish, CardAtMagReady, CardAtFrontClip, CardAtBackClip:
		return pos, nil
	default:
		return CardUnknown, nil
	}
}

type PrinterSensors uint32

const (
	SensorFeederHasCard PrinterSensors = 0x00000004
	SensorFrontClip     PrinterSensors = 0x00000020
	SensorBackClip      PrinterSensors = 0x00000800
)

func DecodePrinterSensors(p []byte) (PrinterSensors, error) {
	if err := validateReply(p, GetPrinterSensor, 13); err != nil {
		return 0, err
	}
	return PrinterSensors(binary.BigEndian.Uint32(p[9:])), nil
}

type ConsumablesInfo struct {
	Ribbon           Ribbon
	RemainingPercent byte
}

func DecodeConsumablesInfo(info, setting []byte) (ConsumablesInfo, error) {
	if err := validateReply(info, GetConsumablesInfo, 27); err != nil {
		return ConsumablesInfo{}, err
	}
	if err := validateReply(setting, GetConsumablesSetting, 11); err != nil {
		return ConsumablesInfo{}, err
	}
	return ConsumablesInfo{Ribbon(setting[10]), info[26]}, nil
}

func validateReply(p []byte, op Opcode, minimum int) error {
	if len(p) < minimum || !bytes.HasPrefix(p, []byte(op[:3])) ||
		(op[1] == 'r' && p[3] != op[3]) {
		return fmt.Errorf("invalid sublimation reply for opcode %x (length %d)", string(op), len(p))
	}
	return nil
}

func (c *Client) ReadPrinterStatus(ctx context.Context) (PrinterStatus, error) {
	req, _ := BuildQuery(GetPrinterStatus)
	p, err := c.Exchange(ctx, req, ExchangeOptions{})
	if err != nil {
		return PrinterStatus{}, err
	}
	return DecodePrinterStatus(p)
}
