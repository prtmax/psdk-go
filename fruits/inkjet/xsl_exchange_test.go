package inkjet

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestXSLCmdsOnStream(t *testing.T) {
	var sent bytes.Buffer
	stream := struct {
		io.Reader
		io.Writer
	}{iotest.OneByteReader(strings.NewReader(UEL + "@PJL PRODUCT MODEL=\"X1\"\r\n@PJL XQUERY OK\r\n" + UEL)), &sent}
	query, _ := AppendXSLQuery(nil, QueryProductModel)
	got, err := QueryXSL(stream, query)
	if err != nil || got.Values[QueryProductModel] != "\"X1\"" || !bytes.Equal(sent.Bytes(), query) {
		t.Fatalf("query got %+v, %v; sent %q", got, err, sent.Bytes())
	}
	set, _ := XSLWiFiConfiguration(WiFiStation, "ssid", "secret-token")
	for _, tc := range []struct {
		reply string
		ok    bool
	}{
		{UEL + "@PJL XSET OK\r\n" + UEL, true},
		{UEL + "@PJL WIFI STA CFG=\"ssid\",\"secret-token\"\r\n@PJL XSET FAIL\r\n" + UEL, false},
		{UEL + "@PJL XQUERY OK\r\n" + UEL, false},
		{UEL + "@PJL XSET OK\r\n", false},
	} {
		sent.Reset()
		stream.Reader = iotest.OneByteReader(strings.NewReader(tc.reply))
		err := SetXSL(stream, set)
		if (err == nil) != tc.ok || !bytes.Equal(set, sent.Bytes()) {
			t.Fatalf("set got %v; sent %q; reply %q", err, sent.Bytes(), tc.reply)
		}
		if err != nil && strings.Contains(err.Error(), "secret-token") {
			t.Fatal("device reply leaked credentials")
		}
	}
	sent.Reset()
	if err := SetXSL(stream, query); err == nil || sent.Len() != 0 {
		t.Fatal("XSET sent an XQUERY request")
	}
	stream.Reader = strings.NewReader(UEL + strings.Repeat("x", maxXSLReply))
	if _, err := QueryXSL(stream, query); err == nil {
		t.Fatal("accepted oversized response")
	}
}

func TestReadXSLPushSnapshots(t *testing.T) {
	wire := UEL + "@PJL DEVICE STATUS=READY\r\n@PJL JOB STATUS=NORMAL, ID=7\n" +
		UEL + "@PJL STATUS NOISE=?\n" + UEL + "@PJL BATTERY STATUS=DISCHARGE, PERCENT=34\r\n" +
		UEL + "@PJL DEVICE STATUS=PRINT\n" + UEL
	end := errors.New("done")
	var snapshots []RealtimeStatus
	err := ReadXSLPush(iotest.OneByteReader(strings.NewReader(wire)), func(s RealtimeStatus) error {
		switch len(snapshots) {
		case 1:
			if s.Job.ID == nil || *s.Job.ID != 7 {
				t.Fatalf("job: %+v", s.Job)
			}
			*s.Job.ID = 99
		case 3:
			if s.Device.State != DevicePrinting || s.Job.ID == nil || *s.Job.ID != 7 {
				t.Fatalf("status: %+v", s)
			}
			return end
		}
		snapshots = append(snapshots, s)
		return nil
	})
	if !errors.Is(err, end) || len(snapshots) != 3 {
		t.Fatalf("got %d snapshots, %v", len(snapshots), err)
	}
}
