package emapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
)

type scriptConnection struct {
	writes []Command
	reads  [][]byte
}

func (c *scriptConnection) Write(ctx context.Context, frame []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd, err := DecodeFrame(frame)
	if err == nil {
		c.writes = append(c.writes, cmd)
	}
	return err
}

func (c *scriptConnection) Read(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(c.reads) == 0 {
		return nil, ErrResponseTimeout
	}
	packet := c.reads[0]
	c.reads = c.reads[1:]
	if len(packet) == 0 {
		return nil, ErrResponseTimeout
	}
	return packet, nil
}

func newScriptPrinter(t *testing.T, c *scriptConnection, sessionOpts SessionOptions, printerOpts PrinterOptions) *Printer {
	t.Helper()
	s, err := NewSession(c, sessionOpts)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPrinter(s, printerOpts)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func packet(t *testing.T, cmds ...Command) []byte {
	t.Helper()
	var out []byte
	for _, cmd := range cmds {
		var err error
		out, err = AppendFrame(out, cmd)
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func testTLV(t *testing.T, entries ...TLVEntry) []byte {
	t.Helper()
	payload, err := AppendTLV(nil, entries...)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

func TestSessionRetriesOnlyMatchingErrors(t *testing.T) {
	ack := Command{Type: TypeResponse, Parent: ParentSystem, Child: ChildSleepShutdown}
	c := &scriptConnection{reads: [][]byte{
		packet(t, ack)[:7], nil, // An incomplete response times out.
		packet(t, Command{Type: TypeError, Parent: ParentSystem, Child: ChildSleepShutdown}),
		packet(t, Command{Type: TypeError, Parent: ParentRFID, Child: ChildRFIDUID}, ack),
	}}
	p := newScriptPrinter(t, c, DefaultSessionOptions(), PrinterOptions{})
	if err := p.SleepShutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(c.writes) != 3 {
		t.Fatalf("writes = %v", c.writes)
	}
	for _, cmd := range c.writes {
		if !cmd.IsResponseFor(TypeRequest, ParentSystem, ChildSleepShutdown) {
			t.Errorf("wrong command: %v", cmd)
		}
	}
}

func TestPrintChunksGateOnFlowAndIgnoreStaleACK(t *testing.T) {
	ack := Command{Type: TypeResponse, Parent: ParentPrinter, Child: ChildTransferData}
	flow := Command{Type: TypeRequest, Parent: ParentReport, Child: ChildReportFlowControl, Payload: []byte{FlowBusy}}
	idle := flow
	idle.Payload = []byte{0}
	c := &scriptConnection{reads: [][]byte{
		packet(t, Command{TypeResponse, ParentSystem, ChildDeviceInfo, testTLV(t, TLVUint16(TagMTU, 17))}),
		packet(t, flow, ack),
		packet(t, idle, ack), // Second ACK arrived before that chunk was sent.
		nil,                  // The actual second-chunk ACK never arrives.
	}}
	p := newScriptPrinter(t, c, DefaultSessionOptions(), PrinterOptions{})
	if err := p.PrintESC(context.Background(), []byte("abcdefg")); !errors.Is(err, ErrResponseTimeout) {
		t.Fatalf("expected the missing ACK to fail the job, got %v", err)
	}
	if len(c.writes) != 3 || string(c.writes[1].Payload) != "abc" || string(c.writes[2].Payload) != "def" {
		t.Fatalf("expected a device query and exactly two print writes: %v", c.writes)
	}
	if mtu, err := p.MTU(context.Background()); mtu != 17 || err != nil || len(c.writes) != 3 {
		t.Fatalf("negotiated MTU was not cached: %d, %v, writes %v", mtu, err, c.writes)
	}
	for _, want := range []byte{FlowBusy, 0} {
		got, ok := p.PollReport()
		if !ok || got.Details != (FlowControlReport{want}) {
			t.Fatalf("flow report = %+v, want %d", got, want)
		}
	}
}

func TestPrintFaultStopsBeforeNextChunk(t *testing.T) {
	ack := Command{Type: TypeResponse, Parent: ParentPrinter, Child: ChildTransferData}
	for _, tc := range []struct{ tag, code byte }{{1, PaperOut}, {1, PaperJam}, {2, CoverOpen}} {
		t.Run(fmt.Sprintf("%d-%d", tc.tag, tc.code), func(t *testing.T) {
			fault := Command{TypeRequest, ParentReport, ChildReportPrinterStatus, testTLV(t, TLVUint8(tc.tag, tc.code))}
			c := &scriptConnection{reads: [][]byte{packet(t, ack, fault)}}
			p := newScriptPrinter(t, c, DefaultSessionOptions(), PrinterOptions{MTU: 16})
			var pe *PrinterFaultError
			if err := p.PrintESC(context.Background(), []byte("abcd")); !errors.As(err, &pe) || !pe.Status.HasBlockingFault() {
				t.Fatalf("expected the blocking print fault, got %v", err)
			}
			if len(c.writes) != 1 || string(c.writes[0].Payload) != "ab" {
				t.Fatalf("failed to stop after first chunk: %v", c.writes)
			}
			c.reads = [][]byte{packet(t, ack)}
			if err := p.PrintESC(context.Background(), []byte("xy")); err != nil {
				t.Fatalf("next job was affected by previous print fault: %v", err)
			}
		})
	}
}

func TestReportModesAndRFID(t *testing.T) {
	rfid := Command{TypeRequest, ParentReport, ChildReportRFIDStatus,
		testTLV(t, TLVString(1, "A40"), TLVUint32(6, 5678))}
	wifi := Command{TypePassthroughRequest, ParentWiFi, ChildWiFiConfigStatus,
		testTLV(t, TLVString(1, "SSID"), TLVUint8(2, 0))}
	ack := Command{Type: TypeResponse, Parent: ParentSystem, Child: ChildSleepShutdown}
	for _, legacy := range []bool{false, true} {
		c := &scriptConnection{reads: [][]byte{packet(t, rfid, wifi, ack)}}
		p := newScriptPrinter(t, c, SessionOptions{LegacyReportACK: legacy}, PrinterOptions{})
		if err := p.SleepShutdown(context.Background()); err != nil {
			t.Fatal(err)
		}
		if legacy {
			if len(c.writes) != 3 || !c.writes[1].IsACKFor(ParentReport, ChildReportRFIDStatus) ||
				!c.writes[2].IsResponseFor(TypePassthroughResponse, ParentWiFi, ChildWiFiConfigStatus) || len(c.writes[2].Payload) != 0 {
				t.Fatalf("wrong legacy ACKs: %v", c.writes)
			}
		} else if len(c.writes) != 1 {
			t.Fatalf("modern mode wrote a report ACK: %v", c.writes)
		}
		r, err := p.ReadReport(context.Background())
		info, ok := r.Details.(RFIDStatusReport)
		if err != nil || !ok || info.PaperModel.Value != "A40" || info.RemainingPaperLength != (Optional[uint32]{5678, true}) {
			t.Fatalf("RFID report %+v, %v", r, err)
		}
		r, err = p.ReadReport(context.Background())
		wifiInfo, ok := r.Details.(WiFiConfigStatusReport)
		if err != nil || !ok || wifiInfo.SSID.Value != "SSID" || wifiInfo.State != (Optional[byte]{0, true}) {
			t.Fatalf("Wi-Fi report %+v, %v", r, err)
		}
	}
}

func TestIdleReportReadAndBoundedQueue(t *testing.T) {
	printerStatus := func(level byte) Command {
		return Command{TypeRequest, ParentReport, ChildReportPrinterStatus, testTLV(t, TLVUint8(6, level))}
	}
	ack := Command{Type: TypeResponse, Parent: ParentSystem, Child: ChildSleepShutdown}
	c := &scriptConnection{reads: [][]byte{packet(t, printerStatus(1)), packet(t, printerStatus(2), printerStatus(3), ack)}}
	p := newScriptPrinter(t, c, SessionOptions{ReportLimit: 1}, PrinterOptions{})
	r, err := p.ReadReport(context.Background())
	if err != nil || r.Details.(PrinterStatusReport).BatteryLevelStage.Value != 1 {
		t.Fatalf("idle read = %v, %v", r, err)
	}
	if err := p.SleepShutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, ok := p.PollReport()
	if !ok || r.Details.(PrinterStatusReport).BatteryLevelStage.Value != 3 || p.DroppedReports() != 1 {
		t.Fatalf("overflowed queue = %v, dropped %d", r, p.DroppedReports())
	}
}

func TestPrinterFacadeWirePayloads(t *testing.T) {
	c := &scriptConnection{reads: [][]byte{
		packet(t, Command{TypeResponse, ParentSystem, ChildDeviceInfo, testTLV(t, TLVString(2, "A40"), TLVUint16(TagMTU, 80))}),
		packet(t, Command{TypeResponse, ParentRFID, ChildRFIDPaperLength, []byte{0x34, 0x12, 0, 0}}),
		packet(t, Command{TypePassthroughResponse, ParentWiFi, ChildWiFiHotspotInfo, testTLV(t, TLVUint16(2, 0xffc4))}),
		packet(t, Command{TypeResponse, ParentPrinter, ChildPrintStatus, testTLV(t, TLVUint16(6, 7300), TLVUint8(7, 0xf6))}),
		packet(t, Command{Type: TypeResponse, Parent: ParentSystem, Child: ChildSetShutdownTime}),
		packet(t, Command{Type: TypeResponse, Parent: ParentRFID, Child: ChildRFIDAuthFailurePolicy}),
		packet(t, Command{Type: TypePassthroughResponse, Parent: ParentWiFi, Child: ChildWiFiConfig}),
		packet(t, Command{Type: TypeResponse, Parent: ParentFile, Child: ChildFileStart}),
		packet(t, Command{Type: TypePassthroughResponse, Parent: ParentWiFi, Child: ChildWiFiFileTransfer}),
	}}
	p := newScriptPrinter(t, c, SessionOptions{}, PrinterOptions{})
	ctx := context.Background()
	if info, err := p.QueryDeviceInfo(ctx); err != nil || info.DeviceModel.Value != "A40" || info.MTU.Value != 80 || info.SerialNumber.Present {
		t.Fatalf("device info: %+v, %v", info, err)
	}
	if n, err := p.QueryRFIDPaperLength(ctx); err != nil || n != 0x1234 {
		t.Fatalf("RFID length: %d, %v", n, err)
	}
	if info, err := p.QueryWiFiHotspotInfo(ctx); err != nil || info.RSSI.Value != -60 {
		t.Fatalf("hotspot info: %+v, %v", info, err)
	}
	if ps, err := p.QueryPrintStatus(ctx); err != nil || ps.TPHTemperature.Value != -10 || ps.BatteryVoltage.Value != 7300 {
		t.Fatalf("print status: %+v, %v", ps, err)
	}
	for _, run := range []func() error{
		func() error { return p.SetShutdownTime(ctx, 30) },
		func() error { return p.SetRFIDAuthFailurePolicy(ctx, RFIDForbidPrint) },
		func() error { return p.SetWiFiConfig(ctx, WiFiConfig{"demo", "secret", Optional[byte]{1, true}}) },
		func() error { return p.StartMainControllerOTA(ctx, MainControllerFirmwareFile, 9) },
		func() error { return p.TransferWiFiFileDownloadChunk(ctx, 3, []byte("abc")) },
	} {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	for i, tt := range []struct {
		typ, parent, child byte
		payload            string
	}{
		{TypeRequest, ParentSystem, ChildSetShutdownTime, "\x1e\x00"},
		{TypeRequest, ParentRFID, ChildRFIDAuthFailurePolicy, "\x01"},
		{TypePassthroughRequest, ParentWiFi, ChildWiFiConfig, "\x01\x05\x00demo\x00\x02\x07\x00secret\x00\x03\x01\x00\x01"},
		{TypeRequest, ParentFile, ChildFileStart, "\x01\x02\x00\x01\x00\x02\x04\x00\x09\x00\x00\x00"},
		{TypePassthroughRequest, ParentWiFi, ChildWiFiFileTransfer, "\x03\x00\x03\x00abc"},
	} {
		got := c.writes[4+i]
		if !got.IsResponseFor(tt.typ, tt.parent, tt.child) || !bytes.Equal(got.Payload, []byte(tt.payload)) {
			t.Fatalf("request %d: got %+v, want %+v", i, got, tt)
		}
	}
	if err := p.TransferMainControllerOTAChunk(ctx, 1, make([]byte, 33)); !errors.Is(err, ErrPayloadLength) || len(c.writes) != 9 {
		t.Fatalf("oversize chunk: got %v, writes %d", err, len(c.writes))
	}
}
