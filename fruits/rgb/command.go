// Package rgb encodes the RGB printer command stream, including BITMAP_SN.
package rgb

import (
	"errors"
	"slices"
	"strconv"
)

type Command string

const (
	State        Command = "\x1b!?\r\n"
	Battery      Command = "BATTERY?\r\n"
	InkBoxInfo   Command = "INK?\r\n"
	Info         Command = "CONFIG?\r\n"
	Model        Command = "PRODUCT_TYPE?\r\n"
	SerialNumber Command = "PRINTER_SN?\r\n"
	NN           Command = "\x10\xff\x20\xf9"
	Clear        Command = "CLS\r\n"
	Cancel       Command = "CANCEL\r\n"
	PowerOff     Command = "POWEROFF\r\n"
	PrinterClean Command = "PRINTERCLEAN START\r\n"
	SelfTest     Command = "SELFTEST\r\n"
	EjectPaper   Command = "EJECTPAPER\r\n"
)

func (c Command) AppendTo(dst []byte) []byte { return append(dst, c...) }

// Page retains signed values used by the reference wire-format API.
func Page(widthMM, heightMM int32) Command {
	return Command("SIZE " + decimal(widthMM) + " mm," + decimal(heightMM) + " mm\r\n")
}

func Print(copies int32) Command { return Command("PRINT 1," + decimal(copies) + "\r\n") }

func decimal(v int32) string { return strconv.FormatInt(int64(v), 10) }

type ShutdownTime byte

const (
	ShutdownNever ShutdownTime = iota
	Shutdown15Min
	Shutdown30Min
	Shutdown60Min
)

func SetShutdownTime(t ShutdownTime) (Command, error) {
	if t > Shutdown60Min {
		return "", errors.New("invalid RGB shutdown time")
	}
	return Command("TIMER " + string([]byte{byte(t)}) + "\r\n"), nil
}

// AppendOTA appends the firmware command. The two pairs of CRLF are part of
// the reference command stream and may also appear inside the counted payload.
func AppendOTA(dst, data []byte) []byte {
	prefix := strconv.AppendInt([]byte("OTA "), int64(len(data)), 10)
	dst = slices.Grow(dst, len(prefix)+1+len(data)+4)
	dst = append(dst, prefix...)
	dst = append(dst, ',')
	dst = append(dst, data...)
	return append(dst, "\r\n\r\n"...)
}
