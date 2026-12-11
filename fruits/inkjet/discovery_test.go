package inkjet

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestProbeXSLFragmentedDartFixture(t *testing.T) {
	addr := netip.MustParseAddr("127.0.0.1")
	l, err := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.AddrPortFrom(addr, 0)))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_ = l.SetDeadline(time.Now().Add(time.Second))
	result := make(chan error, 1)
	go func() {
		result <- func() error {
			conn, err := l.AcceptTCP()
			if err != nil {
				return err
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(time.Second))
			want := UEL + "@PJL ENTER LANGUAGE=XSL\r\n@PJL XQUERY START\r\n" +
				"@PJL PRODUCT MODEL=?\r\n@PJL SERIAL NUMBER=?\r\n@PJL PRINTER NAME=?\r\n@PJL FIRMWARE VERSION=?\r\n" +
				"@PJL PRINTED TIMES=?\r\n@PJL STATUS UPDATE=?\r\n@PJL CONSUMABLE INFO=?\r\n@PJL BATTERY STATUS=?\r\n@PJL XQUERY END\r\n" + UEL
			read := make([]byte, len(want))
			if _, err := io.ReadFull(conn, read); err != nil {
				return err
			}
			if string(read) != want {
				return fmt.Errorf("unexpected XSL query: %q", read)
			}
			for _, part := range []string{
				UEL[:2], UEL[2:] + "@PJL ENTER LANGUAGE=XSL\r\n@PJL XQUERY START\r\n@PJL PRODUCT MODEL=\"ColorJet-Pro\"\r\n",
				"@PJL SERIAL NUMBER=\"CJ90012345\"\r\n@PJL PRINTER NAME=\"Office Color Inkjet\"\r\n@PJL FIRMWARE VERSION=\"2.0.1\"\r\n",
				"@PJL PRINTED TIMES=128\r\n@PJL DEVICE STATUS=READY,CODE=0\r\n@PJL XQUERY OK\r\n@PJL XQUERY END\r\n" + UEL[:5], UEL[5:],
			} {
				if _, err := io.WriteString(conn, part); err != nil {
					return err
				}
			}
			return nil
		}()
	}()
	id, err := ProbeXSL(context.Background(), l.Addr().(*net.TCPAddr).AddrPort(), addr, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if e := <-result; e != nil {
		t.Fatal(e)
	}
	if id.Model != "ColorJet-Pro" || id.Name != "Office Color Inkjet" || id.Serial != "CJ90012345" || id.Firmware != "2.0.1" || id.PrintedTimes == nil || *id.PrintedTimes != 128 || id.Status != "READY" {
		t.Fatalf("wrong identity: %+v", id)
	}
}

func TestParseXSLIdentityRequiresIdentityAndSuccess(t *testing.T) {
	for _, reply := range []string{
		UEL + "@PJL XQUERY OK\r\n" + UEL,
		UEL + "@PJL PRODUCT MODEL=\"P\"\r\n@PJL XQUERY FAIL\r\n" + UEL,
		UEL + "@PJL PRODUCT MODEL=\"P\"\r\n@PJL XQUERY OK\r\n",
	} {
		if _, err := parseXSLIdentity([]byte(reply)); err == nil {
			t.Errorf("accepted incomplete or failed identity response %q", reply)
		}
	}
}
