package esc

import "github.com/prtmax/psdk-go/internal/nativeqr"

// NativeQRCode adds a vendor QR command to a job. Payload is sent as-is;
// choose the character encoding expected by the printer before calling it.
func (b *BasicESC) NativeQRCode(version, level byte, payload string) error {
	data, err := nativeqr.Encode(version, level, payload)
	if err != nil {
		return err
	}
	b.commander.PushBinaryWithNewline(data, false)
	return nil
}

// EncodeQRCodeReceipt returns a complete offline vendor ESC job with a centered
// QR code followed by the supplied human-readable lines. Version 2, level 0
// and the 16-dot feed match the deployed receipt format.
func EncodeQRCodeReceipt(payload string, lines ...string) ([]byte, error) {
	return nativeqr.EncodeReceipt(payload, lines, escProtocolHeader, escProtocolFooter)
}
