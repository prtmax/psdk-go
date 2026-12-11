package inkjet

import (
	"bytes"
	"strings"
	"testing"
)

func TestXSLDeviceQueryAndPushWire(t *testing.T) {
	const query = "\x1b%-12345X@PJL ENTER LANGUAGE=XSL\r\n@PJL XQUERY START\r\n" +
		"@PJL PRODUCT MODEL=?\r\n@PJL SERIAL NUMBER=?\r\n@PJL PRINTER NAME=?\r\n@PJL FIRMWARE VERSION=?\r\n" +
		"@PJL PRINTED TIMES=?\r\n@PJL STATUS UPDATE=?\r\n@PJL CONSUMABLE INFO=?\r\n@PJL BATTERY STATUS=?\r\n" +
		"@PJL XQUERY END\r\n\x1b%-12345X"
	if got := string(XSLDeviceInfoQuery()); got != query {
		t.Fatalf("query: %q", got)
	}
	for _, on := range []bool{false, true} {
		state := "OFF"
		if on {
			state = "ON"
		}
		want := "\x1b%-12345X@PJL ENTER LANGUAGE=XSL\r\n"
		for _, k := range []string{"DEVICE", "JOB", "PAGE", "CONSUMABLE"} {
			want += "@PJL " + k + " STATUS=" + state + "\r\n"
		}
		if got := string(AppendXSLPushControl(nil, on)); got != want+"\x1b%-12345X" {
			t.Fatalf("push %t: %q", on, got)
		}
	}
	if got, err := XSLWiFiConfiguration(WiFiStation, "office,1", "password"); err != nil || !bytes.Contains(got, []byte("@PJL WIFI STA CFG=\"office,1\",\"password\"\r\n")) {
		t.Fatalf("invalid configuration output: %v", err)
	}
	if got, err := AppendXSLQuery([]byte("p"), "SAFE", "BAD\r\n@PJL TEST"); err == nil || string(got) != "p" {
		t.Fatalf("unsafe batch modified buffer: %v", err)
	}
	if got, err := XSLWiFiConfiguration(WiFiStation, "office", "x\"\r\n"); err == nil || got != nil {
		t.Fatal("invalid credential was accepted")
	}
}

func TestXSLQueryRequiresFramingAndRedactsSecrets(t *testing.T) {
	const reply = "\x1b%-12345X@PJL ENTER LANGUAGE=XSL\r\n@PJL XQUERY OK\r\n" +
		"@PJL PRINTER NAME=\"H100\"\r\n@PJL WIFI STA CFG=\"office,1\",\"do-not-log\"\r\n" +
		"@PJL WIFI SAP CFG=malformed,do-not-log\r\n@PJL FUTURE TOKEN=do-not-log\r\n\x1b%-12345X"
	r, err := ParseXSLQuery(reply)
	if err != nil || r.Values[QueryPrinterName] != `"H100"` || r.Values[QueryWiFiSTAConfig] != `"office,1","[REDACTED]"` || r.Values[QueryWiFiSAPConfig] != `"[REDACTED]"` {
		t.Fatalf("unexpected safe result: %+v, %v", r, err)
	}
	for _, v := range r.Values {
		if strings.Contains(v, "do-not-log") {
			t.Fatal("retained a credential")
		}
	}
	for _, bad := range []string{strings.TrimSuffix(reply, UEL), strings.Replace(reply, "XQUERY OK", "XQUERY FAIL", 1), strings.Replace(reply, "XQUERY OK", "XQUERY OK\r\n@PJL XSET OK", 1)} {
		if _, err := ParseXSLQuery(bad); err == nil || strings.Contains(err.Error(), "do-not-log") {
			t.Fatal("accepted or exposed invalid response")
		}
	}
}

func TestACLReferenceFrames(t *testing.T) {
	p, err := AppendACL(nil, ACLQuery, nil)
	if err != nil || len(p) != 59 || string(p[:34]) != ACLStreamOpen || !bytes.Equal(p[34:40], []byte{0xac, 0, 23, 0, 0, 0}) || !bytes.HasSuffix(p, []byte(UEL)) {
		t.Fatalf("query: %x, %v", p, err)
	}
	frame, err := AppendACLWiFi(nil, "\u4e2d\u6587", "password", true)
	if err != nil || len(frame) != 187 || ACLMinATTMTU != 190 || !bytes.Equal(frame[34:40], []byte{0xac, 0, 24, 0, 128, 0}) || !bytes.Equal(bytes.TrimRight(frame[50:114], "\x00"), []byte("\u4e2d\u6587")) || !bytes.Equal(bytes.TrimRight(frame[114:178], "\x00"), []byte("password")) {
		t.Fatalf("Wi-Fi command invalid: %v", err)
	}
	clear(frame)
	for status := byte(0); status <= 2; status++ {
		var response [16]byte
		copy(response[:], []byte{0xac, 0, 24, 0, 1, 0, status})
		got, err := DecodeACLResponse(response[:], ACLWiFiConfig)
		if status < 2 && (err != nil || got.Success != (status == 1)) || status == 2 && err == nil {
			t.Fatalf("status %d: %+v, %v", status, got, err)
		}
		if _, err := DecodeACLResponse(response[:], ACLQuery); err == nil {
			t.Fatal("accepted stale ACL ACK")
		}
		response[0] = 0
		if _, err := DecodeACLResponse(response[:], 0); err == nil {
			t.Fatal("accepted invalid ACL magic")
		}
	}
}

func TestXSLRealtimeStatusParsing(t *testing.T) {
	var status RealtimeStatus
	for _, line := range []string{
		UEL + "@PJL DEVICE STATUS=WARNING,CODE=0xF2",
		`@PJL JOB STATUS=NORMAL,ID=17,NAME="test, job"`,
		`@PJL PAGE STATUS=DONE,ID=2,COPIES=3`,
		`@PJL BATTERY STATUS=CHARGE,PERCENT=82`,
		`@PJL CONSUMABLE STATUS=CMYK [C=LOW,PERCENT=17][M=NORMAL,PERCENT=77][Y=EMPTY,PERCENT=0][K=ERROR,PERCENT=-1]`,
	} {
		if !status.ApplyPush(line) {
			t.Fatalf("unhandled status line %q", line)
		}
	}
	if status.Device.State != DeviceError || status.Device.FaultCode == nil || *status.Device.FaultCode != 0xf2 {
		t.Fatalf("device: %+v", status.Device)
	}
	if status.Job.Name != "test, job" || status.Job.ID == nil || *status.Job.ID != 17 || status.Job.State != PrintNormal {
		t.Fatalf("job: %+v", status.Job)
	}
	if status.Page.Copies == nil || *status.Page.Copies != 3 || status.Page.State != PrintDone {
		t.Fatalf("page: %+v", status.Page)
	}
	if status.Battery == nil || status.Battery.Percent == nil || *status.Battery.Percent != 82 || status.Battery.State != BatteryCharge {
		t.Fatalf("battery: %+v", status.Battery)
	}
	if status.Consumables == nil || status.Consumables.Capability != "CMYK" {
		t.Fatalf("consumables: %+v", status.Consumables)
	}
	for i, want := range [4]CartridgeStatus{{InkError, -1}, {InkLow, 17}, {InkNormal, 77}, {InkEmpty, 0}} {
		if got := status.Consumables.Ink[i]; got == nil || *got != want {
			t.Errorf("channel %d: %+v, want %+v", i, got, want)
		}
	}
	if status.ApplyPush("@PJL XSET OK") || !status.ApplyPush("@pjl device status=ONLINE") || status.Device.FaultCode != nil || status.Device.State != DeviceReady {
		t.Fatalf("expected healthy status to clear the previous fault: %+v", status.Device)
	}
}
