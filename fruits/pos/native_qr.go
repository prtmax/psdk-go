package pos

import "github.com/prtmax/psdk-go/internal/nativeqr"

// NativeQRCode adds the vendor GS l command from the Java POS SDK. It is
// distinct from QRCode, which emits the FS L Q page-mode command. Pass payload
// in the printer's text encoding (GB2312 on the Java SDK's target devices).
func (b *BasicPOS) NativeQRCode(version, level byte, payload string) error {
	data, err := nativeqr.Encode(version, level, payload)
	if err != nil {
		return err
	}
	b.commander.PushBinaryWithNewline(data, false)
	return nil
}

// EncodeQRCodeReceipt returns an offline POS receipt with a centered vendor QR
// and visible text lines. It does not wrap the POS stream in an ESC job frame.
func EncodeQRCodeReceipt(payload string, lines ...string) ([]byte, error) {
	return nativeqr.EncodeReceipt(payload, lines, nil, nil)
}
