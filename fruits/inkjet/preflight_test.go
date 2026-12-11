package inkjet

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestPreflightMatchesDartReference(t *testing.T) {
	data, err := os.ReadFile("testdata/preflight_reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Faults []FaultInfo
		Cases  [][8]int
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Faults) != 31 || len(fixture.Cases) != 6720 {
		t.Fatal("incomplete Dart fixture")
	}
	for _, want := range fixture.Faults {
		got, ok := want.Code.Info()
		if !ok || !reflect.DeepEqual(got, want) {
			t.Fatalf("fault %#x: %+v != %+v", want.Code, got, want)
		}
	}
	states := [...]InkState{InkNormal, InkLow, InkEmpty, InkError}
	for _, c := range fixture.Cases {
		var status RealtimeStatus
		if c[0] >= 0 {
			code := uint32(c[0])
			status.Device.FaultCode = &code
		}
		status.Consumables = &Consumables{}
		status.Consumables.Ink[ChannelC] = &CartridgeStatus{State: states[c[3]]}
		status.Consumables.Ink[ChannelK] = &CartridgeStatus{State: states[c[4]]}
		got, err := EvaluatePreflight(status, PreflightOptions{ColorMode: ColorMode(c[1]),
			ContinueOnLowSupply: c[2]&1 != 0, MonochromeWhenColorEmpty: c[2]&2 != 0})
		if err != nil || int(got.Outcome) != c[5] || int(got.ColorMode) != c[6] || int(got.CheckCode) != c[7] || got.CanProceed() != (c[5] != 3) {
			t.Fatalf("Dart case %v: %+v, %v", c, got, err)
		}
	}
}

func TestPreflightQueryRejectsFailuresAndInvalidOptions(t *testing.T) {
	request, _ := AppendXSLQuery(nil, QueryStatusUpdate, QueryConsumableInfo)
	response := UEL + "@PJL XQUERY OK\r\n@PJL DEVICE STATUS=READY,CODE=0x22\r\n" + UEL
	var sent bytes.Buffer
	stream := struct {
		io.Reader
		io.Writer
	}{bytes.NewReader([]byte(response)), &sent}
	got, err := CheckPreflight(stream, PreflightOptions{})
	if err != nil || got.CanProceed() || got.FaultCode == nil || *got.FaultCode != 0x22 || !bytes.Equal(sent.Bytes(), request) {
		t.Fatalf("query: %+v, %v", got, err)
	}
	if got, err := CheckPreflight(nil, PreflightOptions{}); err == nil || got.CanProceed() {
		t.Fatal("missing transport accepted")
	}
	if got, err := EvaluatePreflight(RealtimeStatus{}, PreflightOptions{ColorMode: 10}); err == nil || got.CanProceed() {
		t.Fatal("invalid color accepted")
	}
	for _, raw := range []string{"0x39", " 57 ", "0X39"} {
		if code, ok := ParseFaultCode(raw); !ok || code != FaultColorYInkLowLevel || !code.IsInkLevel() || !code.IsLowInk() {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"-1", "garbage", "0x02", "4294967296"} {
		if _, ok := ParseFaultCode(raw); ok {
			t.Fatal(raw)
		}
	}
}
