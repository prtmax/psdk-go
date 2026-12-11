package esc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// DeviceCommand is a standalone vendor command, without print-job framing.
type DeviceCommand uint8

const (
	ReadWiFiStatus DeviceCommand = iota + 1
	ReadWiFiName
	ReadProvisioningKey
	ReadSystemLanguage
	ReadCommandSet
	ReadTemperatureHumidity
	RestoreSettings
	ResetNetworkSettings
	Initialize
	ReversePaperA
	ChangeSpeedA
	SwitchBluetoothType
	ReadDeviceSerial
	ReadDeviceMAC
	ReadDeviceFirmware
	ReadDeviceInfo
	SetBluetoothType
)

var deviceCommands = [...]string{
	ReadWiFiStatus:          "\x10\xff\x31\x01",
	ReadWiFiName:            "\x10\xff\x31\x03",
	ReadProvisioningKey:     "\x10\xff\x20\x00",
	ReadSystemLanguage:      "\x10\xff\x31\x0b\x03",
	ReadCommandSet:          "\x10\xff\x74",
	ReadTemperatureHumidity: "\x10\xff\x50\xf0",
	RestoreSettings:         "\x10\xff\x04",
	ResetNetworkSettings:    "\x10\xff\x33\x05",
	Initialize:              "\x1b\x40",
	ReversePaperA:           "\x1f\x11\x10\x00\x20",
	ChangeSpeedA:            "\x1f\x60\x02\x02",
	SwitchBluetoothType:     "\x1f\xb2\x11",
	ReadDeviceSerial:        "\x10\xff\x20\xf2",
	ReadDeviceMAC:           "\x10\xff\x30\x12",
	ReadDeviceFirmware:      "\x10\xff\x20\xf1",
	ReadDeviceInfo:          "\x10\xff\x33\x00",
	SetBluetoothType:        "\x1f\xb2\x10",
}

// StandaloneCommand returns the command buffer without the vendor print-job
// envelope. Use it for device queries and settings, or for jobs targeting
// firmware that expects unframed ESC commands.
func (b *BasicESC) StandaloneCommand() command.Command {
	return b.commander.CommandWithoutTrailingNewlines()
}

// Device adds a fixed device command to the current buffer.
func (b *BasicESC) Device(c DeviceCommand) error {
	p, err := c.AppendCommand(nil)
	if err == nil {
		b.commander.PushBinaryWithNewline(p, false)
	}
	return err
}

func (b *BasicESC) FeedRows(rows byte) *BasicESC {
	b.commander.PushBinaryWithNewline(AppendFeedRows(nil, rows), false)
	return b
}

func (c DeviceCommand) AppendCommand(dst []byte) ([]byte, error) {
	if c == 0 || int(c) >= len(deviceCommands) || deviceCommands[c] == "" {
		return dst, fmt.Errorf("unknown ESC device command %d", c)
	}
	return append(dst, deviceCommands[c]...), nil
}

func AppendFeedRows(dst []byte, rows byte) []byte { return append(dst, 0x1b, 0x64, rows) }

type ImageMode byte

const (
	ImageBinary ImageMode = iota
	ImageTwoColor
	ImageGrayscale
)

func AppendImageMode(dst []byte, mode ImageMode) ([]byte, error) {
	if mode > ImageGrayscale {
		return dst, fmt.Errorf("invalid ESC image mode %d", mode)
	}
	return append(dst, 0x10, 0xff, 0xbd, byte(mode)), nil
}

func AppendGapSample(dst []byte, dac uint32) []byte {
	return binary.BigEndian.AppendUint32(append(dst, 0x10, 0xff, 0x05), dac)
}

func AppendGapCalibration(dst []byte, dac uint32) []byte {
	return binary.BigEndian.AppendUint32(append(dst, 0x10, 0xff, 0x06), dac)
}

func DecodeGapSample(data []byte) (uint32, error) {
	if len(data) != 4 {
		return 0, errors.New("invalid ESC gap sensor response length")
	}
	return binary.BigEndian.Uint32(data), nil
}

func AppendStandbyMode(dst []byte, mode byte) []byte {
	return append(dst, 0x10, 0xff, 0x31, 0x0b, 0x01, mode)
}

func AppendSystemLanguage(dst []byte, language byte) []byte {
	return append(dst, 0x10, 0xff, 0x31, 0x0b, 0x02, language)
}

func AppendCalendarMode(dst []byte, mode byte) []byte {
	return append(dst, 0x10, 0xff, 0x31, 0x0b, 0x04, mode)
}

func AppendCommandSet(dst []byte, commandSet byte) []byte {
	return append(dst, 0x10, 0xff, 0x79, commandSet)
}

func AppendProvisioningKey(dst []byte, key string) ([]byte, error) {
	if !utf8.ValidString(key) || strings.IndexByte(key, 0) != -1 {
		return dst, errors.New("invalid ESC provisioning key encoding")
	}
	dst = append(dst, 0x10, 0xff, 0x31, 0x07)
	return append(append(dst, key...), 0), nil
}

func AppendProvisioningHosts(dst []byte, hosts ...string) ([]byte, error) {
	if len(hosts) == 0 {
		return dst, errors.New("at least one ESC provisioning host is required")
	}
	for _, host := range hosts {
		if host == "" || !utf8.ValidString(host) || strings.ContainsAny(host, "|\x00\r\n") {
			return dst, errors.New("invalid ESC provisioning host")
		}
	}
	dst = append(dst, 0x10, 0xff, 0x31, 0x06)
	for i, host := range hosts {
		if i != 0 {
			dst = append(dst, '|')
		}
		dst = append(dst, host...)
	}
	return append(dst, 0), nil
}

// AppendWiFiSettings writes the ESC vendor TLV, using UTF-8 byte lengths.
func AppendWiFiSettings(dst []byte, ssid, password string, mode byte) ([]byte, error) {
	const overhead = 10
	if len(ssid) > math.MaxUint16-overhead || len(password) > math.MaxUint16-overhead-len(ssid) || !utf8.ValidString(ssid) || !utf8.ValidString(password) {
		return dst, errors.New("invalid ESC Wi-Fi settings length or encoding")
	}
	dst = append(dst, 0x10, 0xff, 0x31, 0x02)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(overhead+len(ssid)+len(password)))
	dst = binary.LittleEndian.AppendUint16(append(dst, 1), uint16(len(ssid)))
	dst = append(dst, ssid...)
	dst = binary.LittleEndian.AppendUint16(append(dst, 2), uint16(len(password)))
	dst = append(dst, password...)
	return append(dst, 3, 1, 0, mode), nil
}

// AppendBindDevice encodes the device binding fields as UTF-8 TLVs.
func AppendBindDevice(dst []byte, onceCode, serverBaseURL, expiresAt string) ([]byte, error) {
	fields := [...]string{onceCode, serverBaseURL, expiresAt}
	total := 3 * len(fields)
	for _, field := range fields {
		if len(field) > math.MaxUint16-total || !utf8.ValidString(field) {
			return dst, errors.New("invalid ESC binding data length or encoding")
		}
		total += len(field)
	}
	dst = binary.LittleEndian.AppendUint16(append(dst, 0x10, 0xff, 0x33, 0x01), uint16(total))
	for i, field := range fields {
		dst = binary.LittleEndian.AppendUint16(append(dst, byte(i+1)), uint16(len(field)))
		dst = append(dst, field...)
	}
	return dst, nil
}
