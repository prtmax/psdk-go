package args

import (
	"testing"

	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

func TestQRCodeMatchesDartAndRustCPCL(t *testing.T) {
	qr := NewCQRCode().SetPosition(10, 20).SetWidth(4).SetCodeRotation(types.CodeRotation90).
		SetCorrectLevel(types.CorrectLevelM).SetContent("A\r\n\u4e2d")
	const want = "SETQRVER 1\nVB QR 10 20 M 2 U 4\nMA,A  \u4e2d\nENDQR"
	if got := qr.Clause().String(); got != want {
		t.Fatalf("got %q; want %q", got, want)
	}
}
