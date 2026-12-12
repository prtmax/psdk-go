package network

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
)

const printerMDNSName = "_printer._tcp.local."

var printerMDNSTarget = netip.MustParseAddrPort("224.0.0.251:5353")

type MDNSOptions struct {
	Interface *net.Interface
	Timeout   time.Duration
	// RawPort substitutes the transport port for services advertised on LPD
	// port 515. Zero selects the standard raw printer port 9100.
	RawPort uint16
}

type MDNSPrinter struct {
	Endpoint                           netip.AddrPort
	AdvertisedPort                     uint16
	Instance, Host, Model, Serial, MAC string
	TXT                                map[string]string
}

// DiscoverMDNS browses IPv4 _printer._tcp.local. services on the selected
// interface. It only returns complete PTR + SRV + A results. TXT is optional.
func DiscoverMDNS(ctx context.Context, opts MDNSOptions) ([]MDNSPrinter, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Timeout <= 0 {
		return nil, errors.New("positive printer mDNS timeout required")
	}
	conn, err := net.ListenMulticastUDP("udp4", opts.Interface, net.UDPAddrFromAddrPort(printerMDNSTarget))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if opts.Interface != nil {
		if err := ipv4.NewPacketConn(conn).SetMulticastInterface(opts.Interface); err != nil {
			return nil, err
		}
	}
	return browseMDNS(ctx, conn, printerMDNSTarget, opts)
}

type mdnsService struct {
	port       uint16
	name, host string
}

type mdnsState struct {
	instances map[string]struct{}
	services  map[string]mdnsService
	addresses map[string]netip.Addr
	text      map[string]map[string]string
}

func newMDNSState() mdnsState {
	return mdnsState{make(map[string]struct{}), make(map[string]mdnsService), make(map[string]netip.Addr), make(map[string]map[string]string)}
}

func makeMDNSQuery(names []dnsmessage.Question) ([]byte, error) {
	n := dnsmessage.MustNewName(printerMDNSName)
	qs := make([]dnsmessage.Question, 1, len(names)+1)
	qs[0] = dnsmessage.Question{Name: n, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET}
	m := dnsmessage.Message{Questions: append(qs, names...)}
	return m.Pack()
}

func browseMDNS(ctx context.Context, conn *net.UDPConn, target netip.AddrPort, opts MDNSOptions) ([]MDNSPrinter, error) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline := time.Now().Add(opts.Timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return nil, err
	}
	state := newMDNSState()
	interval := min(opts.Timeout/2, 300*time.Millisecond)
	interval = max(interval, time.Millisecond)
	packet := make([]byte, 9001)
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return state.results(opts.RawPort), err
		}
		query, err := makeMDNSQuery(state.pending())
		if err != nil {
			return state.results(opts.RawPort), err
		}
		if _, err := conn.WriteToUDPAddrPort(query, target); err != nil {
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			return state.results(opts.RawPort), err
		}
		end := time.Now().Add(interval)
		if deadline.Before(end) {
			end = deadline
		}
		if err := conn.SetReadDeadline(end); err != nil {
			return state.results(opts.RawPort), err
		}
		for time.Now().Before(end) {
			n, source, err := conn.ReadFromUDPAddrPort(packet)
			if err != nil {
				if ctx.Err() != nil {
					return state.results(opts.RawPort), ctx.Err()
				}
				if isTimeout(err) {
					break
				}
				if isOversizedUDP(err) {
					continue
				}
				return state.results(opts.RawPort), err
			}
			if n < len(packet) && source.Port() == target.Port() {
				state.ingest(packet[:n])
			}
		}
	}
	if d, ok := ctx.Deadline(); ok && !time.Now().Before(d) {
		return state.results(opts.RawPort), context.DeadlineExceeded
	}
	return state.results(opts.RawPort), ctx.Err()
}

func (s *mdnsState) ingest(packet []byte) {
	var message dnsmessage.Message
	if err := message.Unpack(packet); err != nil || !message.Response || message.RCode != dnsmessage.RCodeSuccess || message.OpCode != 0 {
		return
	}
	const maxEntries = 1024
	ingest := func(records []dnsmessage.Resource) {
		for _, r := range records {
			if r.Header.Class&0x7fff != dnsmessage.ClassINET {
				continue
			}
			key := strings.ToLower(r.Header.Name.String())
			remove := r.Header.TTL == 0
			switch body := r.Body.(type) {
			case *dnsmessage.PTRResource:
				name := strings.ToLower(body.PTR.String())
				if key != printerMDNSName || !isPrinterInstance(name) {
					continue
				}
				if remove {
					delete(s.instances, name)
				} else if len(s.instances) < maxEntries {
					s.instances[name] = struct{}{}
				}
			case *dnsmessage.SRVResource:
				host := strings.ToLower(body.Target.String())
				if !isPrinterInstance(key) {
					continue
				}
				if remove {
					delete(s.services, key)
				} else if len(s.services) < maxEntries && body.Port != 0 && strings.HasSuffix(host, ".local.") {
					s.services[key] = mdnsService{body.Port, r.Header.Name.String(), host}
				}
			case *dnsmessage.AResource:
				addr := netip.AddrFrom4(body.A)
				if !strings.HasSuffix(key, ".local.") || !usablePrinterIP(addr) {
					continue
				}
				if remove && s.addresses[key] == addr {
					delete(s.addresses, key)
				} else if !remove && len(s.addresses) < maxEntries {
					s.addresses[key] = addr
				}
			case *dnsmessage.TXTResource:
				if !isPrinterInstance(key) {
					continue
				}
				if remove {
					delete(s.text, key)
				} else if len(s.text) < maxEntries {
					s.text[key] = parseMDNSText(body.TXT)
				}
			}
		}
	}
	ingest(message.Answers)
	ingest(message.Additionals)
}

func isPrinterInstance(name string) bool { return strings.HasSuffix(name, "."+printerMDNSName) }

func parseMDNSText(fields []string) map[string]string {
	m := make(map[string]string, min(len(fields), 32))
	for _, field := range fields {
		if len(m) >= 32 {
			break
		}
		key, val, _ := strings.Cut(field, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		if key == "" {
			continue
		}
		if _, exists := m[key]; exists {
			continue
		}
		for _, secret := range []string{"password", "passphrase", "passwd", "pwd", "psk", "pass", "secret", "token", "key"} {
			if strings.Contains(key, secret) && val != "" {
				val = "[REDACTED]"
				break
			}
		}
		m[key] = val
	}
	return m
}

func (s *mdnsState) pending() []dnsmessage.Question {
	var qs []dnsmessage.Question
	add := func(name string, typ dnsmessage.Type) {
		if n, err := dnsmessage.NewName(name); err == nil {
			qs = append(qs, dnsmessage.Question{Name: n, Type: typ, Class: dnsmessage.ClassINET})
		}
	}
	for key := range s.instances {
		if len(qs) >= 4 {
			break
		}
		if svc, ok := s.services[key]; !ok {
			add(key, dnsmessage.TypeSRV)
		} else if !s.addresses[svc.host].IsValid() {
			add(svc.host, dnsmessage.TypeA)
		}
		if _, ok := s.text[key]; !ok {
			add(key, dnsmessage.TypeTXT)
		}
	}
	return qs
}

func (s *mdnsState) results(rawPort uint16) []MDNSPrinter {
	if rawPort == 0 {
		rawPort = RawPrintPort
	}
	var out []MDNSPrinter
	for name := range s.instances {
		svc, ok := s.services[name]
		if !ok || !s.addresses[svc.host].IsValid() {
			continue
		}
		port := svc.port
		if port == 515 {
			port = rawPort
		}
		txt := s.text[name]
		out = append(out, MDNSPrinter{
			Endpoint: netip.AddrPortFrom(s.addresses[svc.host], port), AdvertisedPort: svc.port,
			Instance: svc.name[:len(svc.name)-len(printerMDNSName)-1], Host: svc.host,
			Model: firstText(txt, "product", "ty", "model", "mdl"), Serial: firstText(txt, "sn", "serial"), MAC: txt["mac"], TXT: txt,
		})
	}
	slices.SortFunc(out, func(a, b MDNSPrinter) int {
		if order := a.Endpoint.Compare(b.Endpoint); order != 0 {
			return order
		}
		return strings.Compare(a.Instance, b.Instance)
	})
	return out
}

func firstText(txt map[string]string, keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(txt[key]); v != "" {
			return v
		}
	}
	return ""
}
