package esc

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"

	escargs "github.com/prtmax/psdk-go/fruits/esc/args"
)

func assertCommandHex(t *testing.T, want string, frame []byte, err error) {
	t.Helper()
	if got := hex.EncodeToString(frame); err != nil || want != got {
		t.Fatalf("want %s; got %s (%v)", want, got, err)
	}
}

func TestVendorDeviceCommandWire(t *testing.T) {
	wants := []string{
		"10ff3101", "10ff3103", "10ff2000", "10ff310b03", "10ff74", "10ff50f0", "10ff04", "10ff3305",
		"1b40", "1f11100020", "1f600202", "1fb211", "10ff20f2", "10ff3012", "10ff20f1", "10ff3300", "1fb210",
	}
	for i, want := range wants {
		got, err := DeviceCommand(i + 1).AppendCommand(nil)
		assertCommandHex(t, want, got, err)
	}
	got, err := AppendImageMode(nil, ImageGrayscale)
	assertCommandHex(t, "10ffbd02", got, err)
	assertCommandHex(t, "1b640a", AppendFeedRows(nil, 10), nil)
	assertCommandHex(t, "10ff050123abcd", AppendGapSample(nil, 0x0123abcd), nil)
	assertCommandHex(t, "10ff060123abcd", AppendGapCalibration(nil, 0x0123abcd), nil)
	assertCommandHex(t, "10ff310b0100", AppendStandbyMode(nil, 0), nil)
	assertCommandHex(t, "10ff310b0201", AppendSystemLanguage(nil, 1), nil)
	assertCommandHex(t, "10ff310b0402", AppendCalendarMode(nil, 2), nil)
	assertCommandHex(t, "10ff7903", AppendCommandSet(nil, 3), nil)
	if got, err := DecodeGapSample([]byte{0x81, 0, 0x10, 0xff}); err != nil || got != 0x810010ff {
		t.Fatalf("unexpected gap sample %x, %v", got, err)
	}
}

func TestVendorESCStandaloneQueryParity(t *testing.T) {
	// The combined frame comes from Rust test_dart_parity_simple_binary_query_commands.
	b := Generic(NewMockConnectedDevice("query"))
	b.BatteryVolume().GetShutdownTime().LearnLabelGap().Mac().Info().Model().Name().GetPaperTypeQ3().
		Position(escargs.NewEPosition()).PrinterVersion().SN().State().StopJob().VersionQuery().Wakeup().
		NfcPaper().NfcUID().NfcUsedLength().NfcRestLength().BTType(escargs.NewEBTType()).Cut().
		LineDotCut(escargs.NewELineDotCut())
	const want = "10ff50f110ff1310ff0310ff301210ff7010ff20f010ff301110ff851d0c" +
		"10ff20f110ff20f210ff4010fffe4510ff3010000000000000000000000000" +
		"10ff351210ff352110ff352210ff35231fb2101d56001d564201"
	assertCommandHex(t, want, b.StandaloneCommand().Binary(), nil)
	assertCommandHex(t, "10fffe01"+want+"10fffe45", b.Command().Binary(), nil)
}

func TestVendorESCSettingsParity(t *testing.T) {
	b := Generic(NewMockConnectedDevice("settings"))
	b.FeedRows(10).BackLineDot(31).PaperTypeQ3().SetPaperTypeQ3(escargs.Q3TransparentBlackMark).
		SetShutdownTime(escargs.NewESetShutdownTime().SetMinutes(300)).
		SetCurrentTime(escargs.NewESetCurrentTime().SetClockFields(escargs.ClockFields{
			Second: 1, Minute: 2, Hour: 3, Day: 4, Week: 5, Month: 6, Year: 7,
		})).
		EnableGray(escargs.NewEEnableGray()).NN(escargs.NewENN())
	assertCommandHex(t, "1b640a10ff811f10ff840210ff840110ff12012c10ff14020102030405060710ffbd0210ff20f9",
		b.StandaloneCommand().Binary(), nil)
	clock := escargs.NewESetCurrentTime().SetTime(time.Date(2026, 12, 11, 15, 4, 5, 0, time.UTC))
	assertCommandHex(t, "10ff140205040f0b050c1a", clock.Clause().AppendTo(nil), nil)
}

func TestVendorWiFiAndBindingWire(t *testing.T) {
	// Dart esc_wifi_test.dart: NUL-terminated UTF-8 and 16-bit TLV lengths.
	got, err := AppendProvisioningKey(nil, "abc")
	assertCommandHex(t, "10ff310761626300", got, err)
	got, err = AppendProvisioningHosts(nil, "a.com", "b.com")
	assertCommandHex(t, "10ff3106612e636f6d7c622e636f6d00", got, err)
	got, err = AppendWiFiSettings(nil, "\u4e2d", "P", 2)
	assertCommandHex(t, "10ff31020e00010300e4b8ad0201005003010002", got, err)
	got, err = AppendWiFiSettings(nil, strings.Repeat("S", 300), strings.Repeat("P", 260), 2)
	if err != nil || len(got) != 576 {
		t.Fatalf("wrong settings frame length: %d, %v", len(got), err)
	}
	assertCommandHex(t, "10ff31023a02012c01", got[:9], nil)
	assertCommandHex(t, "020401", got[309:312], nil)
	got, err = AppendBindDevice(nil, "AB", "https://p", "7")
	assertCommandHex(t, "10ff33011500010200414202090068747470733a2f2f7003010037", got, err)

	for _, build := range []func([]byte) ([]byte, error){
		DeviceCommand(0).AppendCommand,
		func(b []byte) ([]byte, error) { return AppendWiFiSettings(b, strings.Repeat("x", 65526), "", 0) },
		func(b []byte) ([]byte, error) { return AppendBindDevice(b, strings.Repeat("x", 65527), "", "") },
		func(b []byte) ([]byte, error) { return AppendProvisioningHosts(b, "a|b") },
		func(b []byte) ([]byte, error) { return AppendProvisioningKey(b, "a\x00b") },
	} {
		if b, err := build([]byte{0x77}); err == nil || string(b) != "w" {
			t.Fatalf("invalid input changed command: %x (%v)", b, err)
		}
	}
}
