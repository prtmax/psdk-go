package inkjet

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strings"
)

// PacketTransport represents an already connected GATT link. Read must obey
// cancellation; the platform adapter owns notification setup and MTU negotiation.
// A provisioning exchange requires exclusive access to the link.
type PacketTransport interface {
	Write(context.Context, []byte) error
	Read(context.Context) ([]byte, error)
}

// ProvisionACL sends credentials once as an atomic ATT write. It reassembles
// fragmented replies, ignores echoes and stale query acknowledgements, and never
// retries credentials after a write error. The caller sets the context deadline.
func ProvisionACL(ctx context.Context, link PacketTransport, ssid, password string, mtu int) error {
	if link == nil || mtu < ACLMinATTMTU {
		return errors.New("ACL provisioning requires a connected link and sufficient ATT MTU")
	}
	request, err := AppendACLWiFi(nil, ssid, password, true)
	if err != nil {
		return err
	}
	defer clear(request)
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := link.Write(ctx, request); err != nil {
		return err
	}
	var pending []byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		fragment, err := link.Read(ctx)
		if err != nil {
			return err
		}
		if len(fragment) == 0 {
			return io.ErrNoProgress
		}
		if bytes.Equal(fragment, request) {
			continue
		}
		if len(fragment) > 4096-len(pending) {
			return errors.New("ACL provisioning response exceeds limit")
		}
		pending = append(pending, fragment...)
		for len(pending) >= ACLHeaderSize {
			if len(pending) <= len(request) && bytes.HasPrefix(request, pending) {
				if len(pending) == len(request) {
					pending = nil
				}
				break
			}
			if bytes.HasPrefix(pending, request) {
				pending = pending[len(request):]
				continue
			}
			// Resynchronize only before an ACL marker. A reply for this
			// command with malformed fields is rejected rather than skipped.
			i := bytes.Index(pending, []byte{0xac, 0})
			if i < 0 {
				pending = pending[len(pending)-1:]
				break
			}
			pending = pending[i:]
			if len(pending) < ACLHeaderSize {
				break
			}
			frame := pending[:ACLHeaderSize]
			pending = pending[ACLHeaderSize:]
			if frame[2] != byte(ACLWiFiConfig) || frame[3] != 0 {
				continue
			}
			reply, err := DecodeACLResponse(frame, ACLWiFiConfig)
			if err != nil {
				return err
			}
			if !reply.Success {
				return errors.New("printer rejected ACL Wi-Fi credentials")
			}
			return nil
		}
	}
}

// WiFiDetails deliberately exposes credentials only through explicit field
// access; normal formatting and JSON output redact the password.
type WiFiDetails struct {
	Interface       WiFiInterface
	SSID            string
	Password        string `json:"-"`
	Address         netip.Addr
	Enabled, Linked *bool
}

func (w WiFiDetails) String() string {
	return fmt.Sprintf("WiFiDetails{interface:%d ssid:%q password:[REDACTED] address:%s}", w.Interface, w.SSID, w.Address)
}

func (w WiFiDetails) GoString() string { return w.String() }

// QueryWiFiDetails supports the station and the printer's SoftAP. Unlike the
// general status query, this explicit credential operation returns the password.
// The caller owns stream deadlines and exclusive access, including on BLE.
func QueryWiFiDetails(stream io.ReadWriter, mode WiFiInterface) (WiFiDetails, error) {
	prefix, err := mode.name()
	if err != nil {
		return WiFiDetails{}, err
	}
	keys := []QueryKey{QueryKey(prefix + " ENABLE"), QueryKey(prefix + " CFG"), QueryKey(prefix + " IPV4")}
	if mode == WiFiStation {
		keys = append(keys, QueryWiFiSTALinked)
	}
	request, _ := AppendXSLQuery(nil, keys...)
	raw, err := exchangeXSL(stream, request, "XQUERY")
	if err != nil {
		return WiFiDetails{}, err
	}
	defer clear(raw)
	ack := ParseXSLAck(string(raw))
	if !ack.Query || !ack.OK || !ack.StartUEL || !ack.EndUEL {
		return WiFiDetails{}, errors.New("invalid Wi-Fi configuration query response")
	}
	out := WiFiDetails{Interface: mode}
	var parseErr error
	configured := false
	walkXSLLines(string(raw), func(line string) {
		key, value, ok := pjlField(line)
		if !ok {
			return
		}
		switch key {
		case prefix + " CFG":
			reader := csv.NewReader(strings.NewReader(value))
			reader.FieldsPerRecord, reader.TrimLeadingSpace = 2, true
			fields, err := reader.Read()
			if err != nil || len(fields) != 2 || fields[0] == "" {
				parseErr = errors.New("invalid Wi-Fi credentials in printer response")
				return
			}
			out.SSID, out.Password, configured = fields[0], fields[1], true
		case prefix + " IPV4":
			out.Address, _ = netip.ParseAddr(stripXSLQuotes(value))
		case prefix + " ENABLE", prefix + " LINKED":
			var target **bool = &out.Enabled
			if key == prefix+" LINKED" {
				target = &out.Linked
			}
			value = strings.ToUpper(stripXSLQuotes(value))
			if value == "ON" || value == "OFF" {
				enabled := value == "ON"
				*target = &enabled
			}
		}
	})
	if parseErr != nil {
		return WiFiDetails{}, parseErr
	}
	if !configured {
		return WiFiDetails{}, errors.New("printer did not return Wi-Fi credentials")
	}
	return out, nil
}
