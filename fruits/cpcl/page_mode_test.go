package cpcl

import (
	"testing"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/args"
)

func TestPageModeLocationMatchesRust(t *testing.T) {
	b := &BasicCPCL{commander: command.MakeCommander()}
	b.PageMode(args.NewCPageMode())
	if got := b.Binary(); len(got) != 0 {
		t.Fatalf("no-location emitted bytes: %q", got)
	}
	b.PageMode(args.NewCPageMode().SetLocation(args.Skip))
	if got := string(b.Binary()); got != "GAP-SENSE\r\nFORM\r\n" {
		t.Fatalf("label location mode: %q", got)
	}
}
