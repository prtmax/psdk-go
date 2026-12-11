package inkjet

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type aclTestLink struct {
	writes    [][]byte
	fragments [][]byte
	writeErr  error
}

func (l *aclTestLink) Write(ctx context.Context, p []byte) error {
	l.writes = append(l.writes, bytes.Clone(p))
	return l.writeErr
}
func (l *aclTestLink) Read(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(l.fragments) == 0 {
		return nil, io.EOF
	}
	p := l.fragments[0]
	l.fragments = l.fragments[1:]
	return p, nil
}

func aclReply(cmd uint16, status byte) []byte {
	p := make([]byte, ACLHeaderSize)
	binary.LittleEndian.PutUint16(p, ACLMagic)
	binary.LittleEndian.PutUint16(p[2:], cmd)
	p[4], p[6] = 1, status
	return p
}

func TestACLProvisioningFragmentedEchoAndStaleReplies(t *testing.T) {
	request, _ := AppendACLWiFi(nil, "office", "secret", true)
	reply := aclReply(ACLWiFiConfig, 1)
	all := append(bytes.Clone(request), aclReply(ACLQuery, 1)...)
	all = append(all, reply...)
	for split := 0; split <= len(all); split++ {
		link := &aclTestLink{}
		for _, p := range [][]byte{all[:split], all[split:]} {
			if len(p) > 0 {
				link.fragments = append(link.fragments, p)
			}
		}
		if err := ProvisionACL(context.Background(), link, "office", "secret", ACLMinATTMTU); err != nil {
			t.Fatalf("split %d: %v", split, err)
		}
		if len(link.writes) != 1 || !bytes.Equal(link.writes[0], request) {
			t.Fatal("credentials were changed or replayed")
		}
	}
}

func TestACLProvisioningDoesNotRetryFailures(t *testing.T) {
	for _, status := range []byte{0, 2} {
		link := &aclTestLink{fragments: [][]byte{aclReply(ACLWiFiConfig, status)}}
		if err := ProvisionACL(context.Background(), link, "office", "secret", ACLMinATTMTU); err == nil || len(link.writes) != 1 {
			t.Fatal("invalid ACK accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	link := &aclTestLink{}
	if err := ProvisionACL(ctx, link, "office", "secret", ACLMinATTMTU); !errors.Is(err, context.Canceled) || len(link.writes) != 0 {
		t.Fatal("canceled operation wrote credentials")
	}
	if err := ProvisionACL(context.Background(), link, "office", "secret", ACLMinATTMTU-1); err == nil || len(link.writes) != 0 {
		t.Fatal("MTU bound ignored")
	}
	link.writeErr = io.ErrClosedPipe
	if err := ProvisionACL(context.Background(), link, "office", "secret", ACLMinATTMTU); !errors.Is(err, io.ErrClosedPipe) || len(link.writes) != 1 {
		t.Fatal("write failure replayed")
	}
}

func TestWiFiCredentialQueryAndRedaction(t *testing.T) {
	for _, mode := range []WiFiInterface{WiFiStation, WiFiAccessPoint} {
		prefix, _ := mode.name()
		reply := UEL + "@PJL XQUERY OK\r\n@PJL " + prefix + " CFG=\"office,one\",\"private-token\"\r\n@PJL " + prefix + " ENABLE=ON\r\n@PJL " + prefix + " IPV4=192.168.1.1\r\n" + UEL
		var sent bytes.Buffer
		stream := struct {
			io.Reader
			io.Writer
		}{strings.NewReader(reply), &sent}
		got, err := QueryWiFiDetails(stream, mode)
		if err != nil || got.SSID != "office,one" || got.Password != "private-token" || got.Enabled == nil || !*got.Enabled || got.Address.String() != "192.168.1.1" {
			t.Fatalf("credentials missing: %v", err)
		}
		jsonBytes, _ := json.Marshal(got)
		for _, text := range []string{fmt.Sprint(got), fmt.Sprintf("%#v", got), string(jsonBytes)} {
			if strings.Contains(text, "private-token") {
				t.Fatal("password leaked")
			}
		}
		if !bytes.Contains(sent.Bytes(), []byte(prefix+" CFG=?")) {
			t.Fatal("wrong interface queried")
		}
	}
	if _, err := QueryWiFiDetails(nil, WiFiInterface(9)); err == nil {
		t.Fatal("invalid interface accepted")
	}
}
