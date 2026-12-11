package pos

import (
	"encoding/hex"
	"testing"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

func TestPagePDF417Wire(t *testing.T) {
	// Java PPagePDF with rotation 270 and the GB2312 payload for "A" + U+4E2D.
	p := PagePDF417{X: 0x0132, Y: 0x02ab, Width: 3, Rotation: types.Rotation270, Data: []byte{'A', 0xd6, 0xd0}}
	b := &BasicPOS{commander: command.MakeCommander()}
	if err := b.PDF417(p); err != nil {
		t.Fatal(err)
	}
	const want = "1c4c423201ab0200c003030041d6d0"
	if got := hex.EncodeToString(b.Command().Binary()); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	p.Data = make([]byte, 65536)
	if got, err := p.AppendCommand([]byte{9}); err == nil || len(got) != 1 || got[0] != 9 {
		t.Fatal("overflowing payload changed output")
	}
}
