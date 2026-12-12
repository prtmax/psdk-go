package inkjet

import (
	"context"
	"errors"
	"io"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/prtmax/psdk-go/frame/device/network"
)

type XSLIdentity struct {
	Endpoint                      netip.AddrPort
	Model, Name, Serial, Firmware string
	Status                        string
	PrintedTimes                  *uint64
}

// ProbeXSL identifies an inkjet on a known TCP endpoint, such as the gateway
// of its SoftAP. It never probes other hosts or changes the Wi-Fi association.
func ProbeXSL(ctx context.Context, endpoint netip.AddrPort, localIP netip.Addr, timeout time.Duration) (XSLIdentity, error) {
	if timeout <= 0 {
		return XSLIdentity{}, errors.New("positive XSL identity probe timeout required")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	dev, err := network.DialTCP(ctx, endpoint, network.TCPOptions{LocalIP: localIP})
	if err != nil {
		return XSLIdentity{}, err
	}
	defer dev.Close()
	id, err := queryIdentity(dev.Stream(ctx))
	if err == nil {
		id.Endpoint = endpoint
		if id.Name == "" {
			id.Name = endpoint.Addr().String()
		}
	}
	return id, err
}

func queryIdentity(stream io.ReadWriter) (XSLIdentity, error) {
	result, err := QueryXSL(stream, XSLDeviceInfoQuery())
	if err != nil {
		return XSLIdentity{}, err
	}
	return xslIdentity(result)
}

func parseXSLIdentity(response []byte) (XSLIdentity, error) {
	result, err := ParseXSLQuery(string(response))
	if err != nil {
		return XSLIdentity{}, err
	}
	return xslIdentity(result)
}

func xslIdentity(result XSLQueryResult) (XSLIdentity, error) {
	value := func(key QueryKey) string {
		v := result.Values[key]
		if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
			v = v[1 : len(v)-1]
		}
		return strings.TrimSpace(v)
	}
	id := XSLIdentity{
		Model: value(QueryProductModel), Name: value(QueryPrinterName),
		Serial: value(QuerySerialNumber), Firmware: value(QueryFirmwareVersion),
	}
	if id.Model == "" && id.Name == "" && id.Serial == "" {
		return XSLIdentity{}, errors.New("XSL response has no printer identity")
	}
	if id.Name == "" {
		id.Name = id.Model
	}
	if n, err := strconv.ParseUint(value(QueryPrintedTimes), 10, 64); err == nil {
		id.PrintedTimes = &n
	}
	id.Status, _, _ = strings.Cut(value("DEVICE STATUS"), ",")
	return id, nil
}
