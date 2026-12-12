package wifi

import (
	"bytes"
	"net/netip"
	"strings"
	"testing"

	"github.com/prtmax/psdk-go/fruits/wifi/args"
)

func TestWiFiCommandsMatchDartWire(t *testing.T) {
	must := func(cmd TextCommand, err error) TextCommand {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return cmd
	}
	ip := netip.MustParseAddr
	for _, tt := range []struct {
		cmd     TextCommand
		want    string
		dialect TextDialect
	}{
		{must(ATSetSSID("MyWifi", "MyPwd")), "BLUETOOTH SETSSID,MyWifi,MyPwd", BluetoothAT},
		{must(ATSetSSID("OpenNet", "")), "BLUETOOTH SETSSID,OpenNet", BluetoothAT},
		{ATGetSSID, "BLUETOOTH GETSSID", BluetoothAT},
		{ATGetPassword, "BLUETOOTH GETPASSWORD", BluetoothAT},
		{ATGetLinkState, "BLUETOOTH GETLINKSTATE", BluetoothAT},
		{WLANSetDHCP, "WLAN DHCP", TSPLWLAN},
		{must(WLANSetIP(ip("192.168.1.10"), ip("255.255.255.0"), ip("192.168.1.1"))), `WLAN IP "192.168.1.10","255.255.255.0","192.168.1.1"`, TSPLWLAN},
		{must(WLANSetSSID("Office")), `WLAN SSID "Office"`, TSPLWLAN},
		{must(WLANSetSSID("")), `WLAN SSID ""`, TSPLWLAN},
		{must(WLANSetPassword("secret")), `WLAN PWD "secret"`, TSPLWLAN},
		{must(WLANSetPassword("")), `WLAN PWD ""`, TSPLWLAN},
		{WLANReset, "WLAN DEFAULT", TSPLWLAN},
		{WLANSetRole(2), "WLAN ROLE 2", TSPLWLAN},
		{must(WLANSetAP("myAp", "myPwd", ip("192.168.4.1"))), "WLAN LAP myAp,myPwd,192.168.4.1", TSPLWLAN},
		{must(WLANSetAP("myAp", "", netip.Addr{})), "WLAN LAP myAp,192.168.1.1", TSPLWLAN},
		{WLANGetDHCP, "DIAGNOSTIC REPORT WIFIDHCP", TSPLWLAN},
		{WLANGetGateway, "DIAGNOSTIC REPORT WIFIGATEWAY", TSPLWLAN},
		{WLANGetIP, "DIAGNOSTIC REPORT WIFIIP", TSPLWLAN},
		{WLANGetMask, "DIAGNOSTIC REPORT WIFIMASK", TSPLWLAN},
		{WLANGetSSID, "DIAGNOSTIC REPORT WIFISSID", TSPLWLAN},
		{WLANGetPassword, "DIAGNOSTIC REPORT WIFIPWD", TSPLWLAN},
		{WLANGetRole, "DIAGNOSTIC REPORT WIFIROLE", TSPLWLAN},
		{WLANGetAPSSID, "DIAGNOSTIC REPORT APSSID", TSPLWLAN},
		{WLANGetAPPassword, "DIAGNOSTIC REPORT APPASSWORD", TSPLWLAN},
		{WLANGetInfo, "DIAGNOSTIC REPORT WIFIINFO", TSPLWLAN},
	} {
		out, err := AppendTextCommands(nil, GBK, tt.cmd)
		if err != nil || string(out) != tt.want+"\r\n" || tt.cmd.Dialect() != tt.dialect {
			t.Errorf("got %q, %v, dialect %v; want %q, dialect %v", out, err, tt.cmd.Dialect(), tt.want, tt.dialect)
		}
	}
	if InferTextDialect("  wlan dhcp\r\n") != TSPLWLAN || InferTextDialect("CLS") != UnknownDialect {
		t.Fatal("incorrect dialect inference")
	}
}

func TestWiFiTextEncodingAndBatch(t *testing.T) {
	cmd, err := ATSetSSID("\u4e2d\u6587WiFi", "abc")
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "BLUETOOTH SETSSID,"
	const suffix = "WiFi,abc\r\nBLUETOOTH GETLINKSTATE\r\n"
	for _, tt := range []struct {
		encoding TextEncoding
		want     string
	}{
		{GBK, prefix + "\xd6\xd0\xce\xc4" + suffix},
		{UTF8, prefix + "\u4e2d\u6587" + suffix},
	} {
		out, err := AppendTextCommands([]byte("prefix:"), tt.encoding, cmd, ATGetLinkState)
		if err != nil || string(out) != "prefix:"+tt.want {
			t.Fatalf("got %x, %v; want %x", out, err, tt.want)
		}
	}
	wifi := Generic(NewMockConnectedDevice("test"))
	wifi.SetSSID(args.NewWSetSSID().SetName("OpenNet"))
	if err := wifi.QueueText(GBK, WLANGetInfo); err != nil {
		t.Fatal(err)
	}
	const want = "BLUETOOTH SETSSID,OpenNet\r\nDIAGNOSTIC REPORT WIFIINFO\r\n"
	if output := string(wifi.Binary()); output != want {
		t.Fatalf("mixed legacy/typed output %q, want %q", output, want)
	}
}

func TestWiFiRejectsInvalidInlineValues(t *testing.T) {
	for _, bad := range []string{"", strings.Repeat("a", 33), "Bad\r\nSSID", "a,b", "\xff", "\x00"} {
		if _, err := ATSetSSID(bad, ""); err == nil {
			t.Errorf("accepted SSID %q", bad)
		}
	}
	if _, err := ATSetSSID("ssid", strings.Repeat("\u4e2d", 22)); err == nil {
		t.Fatal("long multi-byte password was accepted")
	}
	if _, err := WLANSetSSID(`quoted"ssid`); err == nil {
		t.Fatal("accepted ambiguous unescaped quote")
	}
	for _, bad := range []TextCommand{"BLUETOOTH GETSSID\r\nWLAN DEFAULT", "WLAN SSID \U0001F600"} {
		dst := []byte("prefix")
		out, err := AppendTextCommands(dst, GBK, ATGetSSID, bad)
		if err == nil || !bytes.Equal(out, dst) {
			t.Fatalf("invalid batch was appended: %q, %v", out, err)
		}
	}
}

func TestBluetoothLinkStateFragmentation(t *testing.T) {
	const stream = "\u4e2d\u6587\r\nOK\rGETLINKSTATE:Disconnected\r\n getlinkstate:Connected,10.0.0.1\r"
	if got := ParseBluetoothLinkState(stream); got != LinkConnected {
		t.Fatalf("parsed %v", got)
	}
	for split := 0; split <= len(stream); split++ {
		buf, err := NewLinkStateBuffer(64)
		if err != nil {
			t.Fatal(err)
		}
		found, seen := LinkUnknown, false
		for _, fragment := range []string{stream[:split], stream[split:]} {
			state, ok, err := buf.Add([]byte(fragment))
			if err != nil {
				t.Fatal(err)
			}
			if ok {
				found, seen = state, true
			}
		}
		if !seen || found != LinkConnected {
			t.Fatalf("split %d: %v, %t", split, found, seen)
		}
	}
	buf, _ := NewLinkStateBuffer(32)
	if _, _, err := buf.Add([]byte(strings.Repeat("x", 33))); err == nil {
		t.Fatal("accepted an overlong line")
	}
	state, ok, err := buf.Add([]byte("GETLINKSTATE:Connected\r\nGETLINKSTATE:Disconnected\r\n"))
	if err != nil || !ok || state != LinkDisconnected {
		t.Fatalf("failed to discard only the overlong line: %v, %t, %v", state, ok, err)
	}
}
