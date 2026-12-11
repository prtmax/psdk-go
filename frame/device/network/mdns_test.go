package network

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func mdnsPrinterPackets(t *testing.T, farewell bool) ([]byte, []byte) {
	t.Helper()
	service := dnsmessage.MustNewName(printerMDNSName)
	instance := dnsmessage.MustNewName("Office Printer._printer._tcp.local.")
	host := dnsmessage.MustNewName("prt-office.local.")
	ttl := uint32(120)
	if farewell {
		ttl = 0
	}
	hdr := dnsmessage.Header{Response: true, Authoritative: true}
	ptr := dnsmessage.Message{Header: hdr, Answers: []dnsmessage.Resource{
		{Header: dnsmessage.ResourceHeader{Name: service, Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.PTRResource{PTR: instance}},
	}}
	other := dnsmessage.Message{Header: hdr, Additionals: []dnsmessage.Resource{
		{Header: dnsmessage.ResourceHeader{Name: instance, Class: dnsmessage.ClassINET | 0x8000, TTL: ttl}, Body: &dnsmessage.SRVResource{Port: 515, Target: host}},
		{Header: dnsmessage.ResourceHeader{Name: instance, Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.TXTResource{TXT: []string{"Product=ColorJet", "sn=SN001", "WIFI Password=should-not-leak"}}},
		{Header: dnsmessage.ResourceHeader{Name: host, Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.AResource{A: [4]byte{192, 168, 1, 77}}},
	}}
	p, err := ptr.Pack()
	if err != nil {
		t.Fatal(err)
	}
	o, err := other.Pack()
	if err != nil {
		t.Fatal(err)
	}
	return p, o
}

func TestMDNSCombinesRecordsAndHandlesGoodbye(t *testing.T) {
	ptr, details := mdnsPrinterPackets(t, false)
	s := newMDNSState()
	s.ingest(details)
	if len(s.results(0)) != 0 {
		t.Fatal("reported printer without the printer-service PTR")
	}
	s.ingest(ptr)
	s.ingest(ptr)
	got := s.results(0)
	if len(got) != 1 {
		t.Fatalf("wrong result count: %v", got)
	}
	p := got[0]
	if p.Endpoint.String() != "192.168.1.77:9100" || p.AdvertisedPort != 515 || p.Instance != "Office Printer" || p.Host != "prt-office.local." || p.Model != "ColorJet" || p.Serial != "SN001" || p.TXT["wifi password"] != "[REDACTED]" {
		t.Fatalf("unexpected printer: %+v", p)
	}
	if got := s.results(9102); got[0].Endpoint.Port() != 9102 {
		t.Fatal("RAW port override not applied")
	}
	farewell, _ := mdnsPrinterPackets(t, true)
	s.ingest(farewell)
	if len(s.results(0)) != 0 {
		t.Fatal("did not remove the printer on a goodbye record")
	}
}

func TestMDNSBrowseSendsFollowup(t *testing.T) {
	local := netip.MustParseAddrPort("127.0.0.1:0")
	server, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(local))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	_ = server.SetDeadline(time.Now().Add(2 * time.Second))
	client, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(local))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ptr, details := mdnsPrinterPackets(t, false)
	result := make(chan error, 1)
	go func() {
		result <- func() error {
			var buf [2048]byte
			for i, reply := range [][]byte{ptr, details} {
				n, remote, err := server.ReadFromUDPAddrPort(buf[:])
				if err != nil {
					return err
				}
				var q dnsmessage.Message
				if err := q.Unpack(buf[:n]); err != nil || q.Response || len(q.Questions) != 1+2*i || q.Questions[0].Name.String() != printerMDNSName || q.Questions[0].Type != dnsmessage.TypePTR {
					return fmt.Errorf("unexpected mDNS probe: %+v, %v", q, err)
				}
				if i == 1 && (q.Questions[1].Type != dnsmessage.TypeSRV || q.Questions[2].Type != dnsmessage.TypeTXT) {
					return fmt.Errorf("unexpected mDNS follow-up: %+v", q.Questions)
				}
				if _, err := server.WriteToUDPAddrPort(reply, remote); err != nil {
					return err
				}
			}
			return nil
		}()
	}()
	got, err := browseMDNS(context.Background(), client, server.LocalAddr().(*net.UDPAddr).AddrPort(), MDNSOptions{Timeout: 400 * time.Millisecond})
	if e := <-result; e != nil {
		t.Fatal(e)
	}
	if err != nil || len(got) != 1 || got[0].Model != "ColorJet" {
		t.Fatalf("mDNS results: %+v, %v", got, err)
	}
}
