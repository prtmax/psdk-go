package emapi

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf8"
)

const MainControllerFirmwareFile uint16 = 1

type PrinterOptions struct {
	MTU         uint16 // Explicit transport packet limit, or zero to query the device.
	FallbackMTU uint16 // Used only when the device omits MTU; zero disables fallback.
}

// DefaultPrinterOptions matches the reference SDK's legacy MTU fallback.
func DefaultPrinterOptions() PrinterOptions { return PrinterOptions{FallbackMTU: 512} }

// Printer provides typed operations over a Session. Use one Printer per device.
type Printer struct {
	*Session
	opts      PrinterOptions
	deviceMTU uint16 // Protected by the session gate.
}

func NewPrinter(session *Session, opts PrinterOptions) (*Printer, error) {
	if session == nil {
		return nil, errors.New("EMAPI session is required")
	}
	return &Printer{Session: session, opts: opts}, nil
}

type DeviceInfo struct {
	DeviceType, DeviceModel, Brand, SerialNumber, HardwareVersion, SoftwareVersion, BootVersion Optional[string]
	MTU                                                                                         Optional[uint16]
}

type RFIDAuthFailurePolicy byte

const (
	RFIDAllowPrint  RFIDAuthFailurePolicy = 0
	RFIDForbidPrint RFIDAuthFailurePolicy = 1
)

type WiFiConnectionState byte

const (
	WiFiNotConnected     WiFiConnectionState = 0
	WiFiHotspotConnected WiFiConnectionState = 1
	WiFiIoTConnected     WiFiConnectionState = 2
	WiFiUnknown          WiFiConnectionState = 0xff
)

type WiFiConfig struct {
	SSID, Password   string
	EncryptionMethod Optional[byte]
}

type WiFiHotspotInfo struct {
	SSID     Optional[string]
	RSSI     Optional[int16]
	IP, Port Optional[string]
}

type PrinterParams struct {
	PrintSize, Resolution, DotsPerByte Optional[uint32]
}

type PrintStatus struct {
	PaperStatus, CoverStatus, LowBattery, Overheat, BatteryPercent Optional[byte]
	BatteryVoltage                                                 Optional[uint16]
	TPHTemperature                                                 Optional[int8]
}

func matchResponse(cmd Command, ack bool) ResponseMatcher {
	typ := byte(TypeResponse)
	if cmd.Type == TypePassthroughRequest {
		typ = TypePassthroughResponse
	}
	return func(response Command) bool {
		return response.IsResponseFor(typ, cmd.Parent, cmd.Child) && (!ack || len(response.Payload) == 0)
	}
}

// SendCommand exchanges a normal or passthrough request with its matching response.
func (p *Printer) SendCommand(ctx context.Context, cmd Command, requireACK bool) (Command, error) {
	if cmd.Type != TypeRequest && cmd.Type != TypePassthroughRequest {
		return Command{}, fmt.Errorf("invalid EMAPI request type %#02x", cmd.Type)
	}
	return p.SendAndWait(ctx, cmd, matchResponse(cmd, requireACK))
}

func request(parent, child byte, payload []byte) Command {
	typ := byte(TypeRequest)
	if parent == ParentWiFi {
		typ = TypePassthroughRequest
	}
	return Command{Type: typ, Parent: parent, Child: child, Payload: payload}
}

func (p *Printer) sendACK(ctx context.Context, parent, child byte, payload []byte) error {
	_, err := p.SendCommand(ctx, request(parent, child, payload), true)
	return err
}

func (p *Printer) query(ctx context.Context, parent, child byte) ([]byte, error) {
	response, err := p.SendCommand(ctx, request(parent, child, nil), false)
	return response.Payload, err
}

func (p *Printer) queryTLV(ctx context.Context, parent, child byte) (TLV, error) {
	payload, err := p.query(ctx, parent, child)
	if err != nil {
		return nil, err
	}
	return DecodeTLV(payload)
}

func (p *Printer) QueryDeviceInfo(ctx context.Context) (DeviceInfo, error) {
	if err := p.acquire(ctx); err != nil {
		return DeviceInfo{}, err
	}
	defer p.release()
	return p.queryDeviceInfoLocked(ctx)
}

func (p *Printer) queryDeviceInfoLocked(ctx context.Context) (DeviceInfo, error) {
	cmd := request(ParentSystem, ChildDeviceInfo, nil)
	response, err := p.send(ctx, cmd, matchResponse(cmd, false), p.Session.opts.MaxRetries)
	if err != nil {
		return DeviceInfo{}, err
	}
	t, err := DecodeTLV(response.Payload)
	info := DeviceInfo{
		DeviceType:      optional(0x01, t.String, &err),
		DeviceModel:     optional(0x02, t.String, &err),
		Brand:           optional(0x03, t.String, &err),
		SerialNumber:    optional(0x04, t.String, &err),
		HardwareVersion: optional(0x05, t.String, &err),
		SoftwareVersion: optional(0x06, t.String, &err),
		BootVersion:     optional(0x07, t.String, &err),
		MTU:             optional(TagMTU, t.Uint16, &err),
	}
	if err != nil {
		return DeviceInfo{}, err
	}
	if info.MTU.Present {
		p.deviceMTU = info.MTU.Value
	}
	return info, nil
}

func (p *Printer) SleepShutdown(ctx context.Context) error {
	return p.sendACK(ctx, ParentSystem, ChildSleepShutdown, nil)
}

func (p *Printer) SetShutdownTime(ctx context.Context, minutes uint16) error {
	return p.sendACK(ctx, ParentSystem, ChildSetShutdownTime, binary.LittleEndian.AppendUint16(nil, minutes))
}

func (p *Printer) QueryRFIDUID(ctx context.Context) (string, error) {
	payload, err := p.query(ctx, ParentRFID, ChildRFIDUID)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(payload) {
		return "", errors.New("EMAPI RFID UID is not UTF-8")
	}
	return string(payload), nil
}

func (p *Printer) QueryRFIDCardInfo(ctx context.Context) (RFIDCardInfo, error) {
	t, err := p.queryTLV(ctx, ParentRFID, ChildRFIDCardInfo)
	info := readRFIDCardInfo(t, &err)
	return info, err
}

func (p *Printer) QueryRFIDPaperLength(ctx context.Context) (uint32, error) {
	payload, err := p.query(ctx, ParentRFID, ChildRFIDPaperLength)
	if err != nil {
		return 0, err
	}
	if len(payload) != 4 {
		return 0, fmt.Errorf("%w: RFID paper length requires four bytes", ErrPayloadLength)
	}
	return binary.LittleEndian.Uint32(payload), nil
}

func (p *Printer) SetRFIDAuthFailurePolicy(ctx context.Context, policy RFIDAuthFailurePolicy) error {
	if policy != RFIDAllowPrint && policy != RFIDForbidPrint {
		return fmt.Errorf("invalid EMAPI RFID authentication policy %d", policy)
	}
	return p.sendACK(ctx, ParentRFID, ChildRFIDAuthFailurePolicy, []byte{byte(policy)})
}

func (p *Printer) SetWiFiConfig(ctx context.Context, config WiFiConfig) error {
	entries := [3]TLVEntry{TLVString(0x01, config.SSID), TLVString(0x02, config.Password)}
	count := 2
	if config.EncryptionMethod.Present {
		entries[2] = TLVUint8(0x03, config.EncryptionMethod.Value)
		count++
	}
	payload, err := AppendTLV(nil, entries[:count]...)
	if err != nil {
		return err
	}
	return p.sendACK(ctx, ParentWiFi, ChildWiFiConfig, payload)
}

func (p *Printer) QueryWiFiConnectionState(ctx context.Context) (WiFiConnectionState, error) {
	payload, err := p.query(ctx, ParentWiFi, ChildWiFiConnectionState)
	if err != nil {
		return WiFiUnknown, err
	}
	if len(payload) == 0 {
		return WiFiUnknown, fmt.Errorf("%w: no Wi-Fi connection state", ErrPayloadLength)
	}
	if payload[0] > byte(WiFiIoTConnected) {
		return WiFiUnknown, nil
	}
	return WiFiConnectionState(payload[0]), nil
}

func (p *Printer) QueryWiFiHotspotInfo(ctx context.Context) (WiFiHotspotInfo, error) {
	t, err := p.queryTLV(ctx, ParentWiFi, ChildWiFiHotspotInfo)
	rssi := optional(0x02, t.Uint16, &err)
	info := WiFiHotspotInfo{
		SSID: optional(0x01, t.String, &err), RSSI: Optional[int16]{int16(rssi.Value), rssi.Present},
		IP: optional(0x03, t.String, &err), Port: optional(0x04, t.String, &err),
	}
	return info, err
}

func (p *Printer) QueryPrinterParams(ctx context.Context) (PrinterParams, error) {
	t, err := p.queryTLV(ctx, ParentPrinter, ChildPrinterParams)
	params := PrinterParams{
		PrintSize: optional(0x01, t.Uint32, &err), Resolution: optional(0x02, t.Uint32, &err),
		DotsPerByte: optional(0x03, t.Uint32, &err),
	}
	return params, err
}

func (p *Printer) QueryPrintStatus(ctx context.Context) (PrintStatus, error) {
	t, err := p.queryTLV(ctx, ParentPrinter, ChildPrintStatus)
	temp := optional(0x07, t.Uint8, &err)
	status := PrintStatus{
		PaperStatus:    optional(0x01, t.Uint8, &err),
		CoverStatus:    optional(0x02, t.Uint8, &err),
		LowBattery:     optional(0x03, t.Uint8, &err),
		Overheat:       optional(0x04, t.Uint8, &err),
		BatteryPercent: optional(0x05, t.Uint8, &err),
		BatteryVoltage: optional(0x06, t.Uint16, &err),
		TPHTemperature: Optional[int8]{int8(temp.Value), temp.Present},
	}
	return status, err
}

func (p *Printer) PrintSelfTestPage(ctx context.Context) error {
	return p.sendACK(ctx, ParentPrinter, ChildPrintSelfTestPage, nil)
}

// MTU queries once per connection if the device option was not set explicitly.
func (p *Printer) MTU(ctx context.Context) (int, error) {
	if err := p.acquire(ctx); err != nil {
		return 0, err
	}
	defer p.release()
	return p.mtuLocked(ctx)
}

func (p *Printer) mtuLocked(ctx context.Context) (int, error) {
	if p.opts.MTU != 0 {
		return int(p.opts.MTU), nil
	}
	if p.deviceMTU == 0 {
		info, err := p.queryDeviceInfoLocked(ctx)
		if err != nil {
			return 0, err
		}
		if !info.MTU.Present {
			p.deviceMTU = p.opts.FallbackMTU
		}
		if p.deviceMTU == 0 {
			return 0, errors.New("valid EMAPI packet length is unavailable")
		}
	}
	return int(p.deviceMTU), nil
}

// PrintESC sends one ACK-gated print job. Losing a chunk ACK is terminal;
// resending bytes may print the same data twice.
func (p *Printer) PrintESC(ctx context.Context, data []byte) error {
	if len(data) == 0 {
		return ctx.Err()
	}
	if err := p.acquire(ctx); err != nil {
		return err
	}
	defer p.release()
	mtu, err := p.mtuLocked(ctx)
	if err != nil {
		return err
	}
	p.printing = true
	defer func() { p.printing, p.fault = false, nil }()
	return WalkPrintChunks(data, mtu, func(chunk []byte) error {
		cmd := request(ParentPrinter, ChildTransferData, chunk)
		_, err := p.send(ctx, cmd, matchResponse(cmd, true), 0)
		return err
	})
}
