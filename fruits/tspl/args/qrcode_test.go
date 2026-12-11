package args

import (
	"testing"

	"github.com/prtmax/psdk-go/fruits/tspl/types"
)

func TestQRCodeMatchesRustTSPL(t *testing.T) {
	qr := NewTQRCode().SetPosition(10, 20).SetRotation(types.Rotation90).SetVersion(7).
		SetContent("a\"b\r\nc")
	const want = `QRCODE 10,20,M,4,A,90,M2,S7,V7,"a\["]b  c"`
	if got := qr.Clause().String(); got != want {
		t.Fatalf("got %q; want %q", got, want)
	}
	const wantAuto = `QRCODE 10,20,M,4,A,90,M2,S7,"a\["]b  c"`
	if got := qr.SetVersion(0).Clause().String(); got != wantAuto {
		t.Fatalf("got %q; want %q", got, wantAuto)
	}
}
