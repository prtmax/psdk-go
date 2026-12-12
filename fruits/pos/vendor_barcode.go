package pos

import (
	"errors"
	"slices"

	"github.com/prtmax/psdk-go/fruits/pos/types"
)

type VendorBarcodeType byte

const (
	VendorCode128 VendorBarcodeType = iota
	VendorCode39
	VendorCode93
	VendorCodabar
	VendorEAN8
	VendorEAN13
	VendorUPCA
	VendorUPCE
	VendorITF
)

var vendorBarcodeCodes = [...]struct{ receipt, page byte }{
	{73, 1}, {69, 0}, {72, 2}, {71, 3}, {68, 4}, {67, 5}, {65, 6}, {66, 7}, {70, 8},
}

type VendorReceiptBarcode struct {
	Type        VendorBarcodeType
	Height, HRI byte
	Data        []byte
}

func (b VendorReceiptBarcode) AppendCommand(dst []byte) ([]byte, error) {
	if b.Height == 0 || b.HRI > 3 {
		return dst, errors.New("invalid POS receipt barcode height or HRI")
	}
	var scratch [255]byte
	data, err := vendorBarcodeData(scratch[:0], b.Type, b.Data)
	if err != nil {
		return dst, err
	}
	dst = slices.Grow(dst, 12+len(data))
	dst = append(dst, 0x1d, 0x68, b.Height, 0x1d, 0x48, b.HRI, 0x1d, 0x6b, vendorBarcodeCodes[b.Type].receipt, byte(len(data)))
	dst = append(dst, data...)
	return append(dst, '\r', '\n'), nil
}

type VendorPageBarcode struct {
	Type          VendorBarcodeType
	X, Y          uint16
	Width, Height byte
	Rotation      types.Rotation
	Data          []byte
}

func (b VendorPageBarcode) AppendCommand(dst []byte) ([]byte, error) {
	if b.Width == 0 || b.Width >= 64 || b.Height == 0 || !validVendorRotation(b.Rotation) {
		return dst, errors.New("invalid POS page barcode size or rotation")
	}
	var scratch [255]byte
	data, err := vendorBarcodeData(scratch[:0], b.Type, b.Data)
	if err != nil {
		return dst, err
	}
	dst = slices.Grow(dst, 11+len(data))
	dst = vendorCoordinates(append(dst, "\x1c\x4c\x62"...), b.X, b.Y)
	dst = append(dst, vendorBarcodeCodes[b.Type].page, byte(b.Rotation)<<6|b.Width, b.Height, byte(len(data)))
	return append(dst, data...), nil
}

func vendorBarcodeData(dst []byte, sym VendorBarcodeType, data []byte) ([]byte, error) {
	if int(sym) >= len(vendorBarcodeCodes) || len(data) == 0 || len(data) > 506 {
		return nil, errors.New("invalid POS barcode type or length")
	}
	var err error
	if sym == VendorCode128 {
		data, err = appendVendorCode128(dst, data)
		if err != nil {
			return nil, err
		}
	}
	if len(data) > 255 {
		return nil, errors.New("encoded POS barcode exceeds 255 bytes")
	}
	return data, nil
}

// appendVendorCode128 encodes the firmware's selector format, not the
// bars themselves. The Java reference compares a receipt ID with a page ID,
// so it never enters its intended Code 128 branch.
func appendVendorCode128(dst, data []byte) ([]byte, error) {
	var set byte
	for i := 0; i < len(data); {
		c := data[i]
		if c > 127 {
			return nil, errors.New("POS Code 128 accepts ASCII only")
		}
		if set == 'C' && isDigitPair(data[i:]) ||
			len(data)-i >= 4 && isDigitPair(data[i:]) && isDigitPair(data[i+2:]) {
			if set != 'C' {
				set = 'C'
				dst = append(dst, '{', set)
			}
			dst = append(dst, (c-'0')*10+data[i+1]-'0')
			i += 2
		} else {
			next := set
			switch {
			case c < 32:
				next = 'A'
			case c >= 96:
				next = 'B'
			case set == 0 || set == 'C':
				next = 'A'
			}
			if next != set {
				set = next
				dst = append(dst, '{', set)
			}
			if c == '{' {
				dst = append(dst, c)
			}
			dst = append(dst, c)
			i++
		}
		if len(dst) > 255 {
			return nil, errors.New("encoded POS Code 128 exceeds 255 bytes")
		}
	}
	return dst, nil
}

func isDigitPair(p []byte) bool {
	return len(p) >= 2 && p[0]-'0' < 10 && p[1]-'0' < 10
}
