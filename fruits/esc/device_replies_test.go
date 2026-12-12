package esc

import (
	"errors"
	"testing"
)

func TestDeviceRepliesMatchDartFixtures(t *testing.T) {
	for _, tc := range []struct {
		reply string
		want  WiFiStatus
		err   error
	}{
		{"\x01", WiFiStatus{State: WiFiConnected}, nil},
		{"\x01\x02", WiFiStatus{State: WiFiCloudConnected, Mode: 1, HasMode: true}, nil},
		{" cloud_connected\r\n", WiFiStatus{State: WiFiCloudConnected}, nil},
		{"\x01\x09", WiFiStatus{State: WiFiUnknown, Mode: 1, HasMode: true}, ErrMalformedDeviceReply},
		{"", WiFiStatus{State: WiFiUnknown}, ErrEmptyDeviceReply},
	} {
		if got, err := DecodeWiFiStatus([]byte(tc.reply)); got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("Wi-Fi reply %q: %+v, %v", tc.reply, got, err)
		}
	}
	ssid, err := DecodeDeviceText([]byte("\u6253\u5370AP\x00\xff"))
	if err != nil || ssid != "\u6253\u5370AP" {
		t.Errorf("SSID: %q, %v", ssid, err)
	}
	if sn, err := DecodeDeviceSerial([]byte("PRINTER_SN QA-001\x00tail")); sn != "QA-001" || err != nil {
		t.Errorf("serial: %q, %v", sn, err)
	}
	wantMAC := [6]byte{0xa0, 0xb1, 0, 0x33, 0x44, 0x56}
	for _, reply := range [][]byte{wantMAC[:], []byte("a0:b1:00:33:44:56"), []byte("A0-B1-00-33-44-56\x00"), []byte("A0B100334456"), append(wantMAC[:], 0, 0)} {
		if got, err := DecodeDeviceMAC(reply); got != wantMAC || err != nil {
			t.Errorf("MAC reply %q: %x, %v", reply, got, err)
		}
	}
	if _, err := DecodeDeviceMAC([]byte{1, 2, 3}); !errors.Is(err, ErrTruncatedDeviceReply) {
		t.Errorf("short MAC: %v", err)
	}
	for _, tc := range []struct {
		reply, want    string
		prefer, binary bool
		err            error
	}{
		{"\x01", "", true, true, ErrTruncatedDeviceReply},
		{"\x01\x02\x03", "1.2.3", true, true, nil},
		{"\x00\x02\x05", "0.2.5", false, true, nil},
		{"1\x01234", "", false, false, ErrMalformedDeviceReply},
		{"\x00", "", false, false, ErrEmptyDeviceReply},
		{"V2.1\r\n\x00", "V2.1", false, false, nil},
	} {
		if got, binary, err := DecodeDeviceVersion([]byte(tc.reply), tc.prefer); got != tc.want || binary != tc.binary || !errors.Is(err, tc.err) {
			t.Errorf("version reply %q: %q (%t), %v", tc.reply, got, binary, err)
		}
	}
}

func TestDeviceACKMatchesDartFixtures(t *testing.T) {
	for _, b := range []string{"\xaa", "\x00", "\x01\x00", "\x01\xaaOK\r\n", "OK"} {
		if a, err := DecodeDeviceACK([]byte(b)); err != nil || !a.OK {
			t.Errorf("success ACK %q: %+v, %v", b, a, err)
		}
	}
	for _, b := range []string{"\x03", "\x01\x02", "ER", "ER1", "NG", "NOT OK", "FAIL"} {
		if a, err := DecodeDeviceACK([]byte(b)); err != nil || a.OK {
			t.Errorf("failure ACK %q: %+v, %v", b, a, err)
		}
	}
	for _, b := range []string{"\x80", "printer says OK", "\x00\xaa\x01", "\x01\xaaOK!"} {
		if a, err := DecodeDeviceACK([]byte(b)); !errors.Is(err, ErrMalformedDeviceReply) || a.OK {
			t.Errorf("malformed ACK %q: %+v, %v", b, a, err)
		}
	}
	if _, err := DecodeDeviceACK([]byte(" \r\n")); !errors.Is(err, ErrEmptyDeviceReply) {
		t.Errorf("empty ACK: %v", err)
	}
}
