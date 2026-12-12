package args

import (
	"github.com/prtmax/psdk-go/fruits/tspl/types"
	"strings"
	"testing"
)

func TestDartBarcodeTypesAndQuotedContent(t *testing.T) {
	for _, name := range []types.CodeType{types.CODE128, types.CODE39, types.CODE93, types.ITF, types.UPCA, types.UPCE, types.CODABAR, types.EAN8, types.EAN13} {
		got := NewTBarCode().SetCodeType(name).SetContent("12\"\r\n34").Clause().String()
		want := "BARCODE 0,0,\"" + name + "\",40,1,0,2,2,\"12\\[\"]  34\""
		if got != want || strings.ContainsAny(got, "\r\n") {
			t.Fatalf("%s: %q", name, got)
		}
	}
}
