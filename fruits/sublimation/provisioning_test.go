package sublimation

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestBLEMeshReferenceCommands(t *testing.T) {
	get, err := AppendMeshFrame(nil, MeshGetSSID, nil)
	if err != nil || hex.EncodeToString(get) != "a55300000100f9" {
		t.Fatalf("mesh query %x: %v", get, err)
	}
	set, err := AppendMeshWiFiMode(nil, MeshStation)
	if err != nil || hex.EncodeToString(set) != "a55301000580017f" {
		t.Fatalf("mesh set %x: %v", set, err)
	}
	all := append([]byte("noise"), get...)
	all = append(all, set...)
	for i := 0; i <= len(all); i++ {
		var p MeshParser
		items, err := p.Add(all[:i])
		if err != nil {
			t.Fatal(err)
		}
		more, err := p.Add(all[i:])
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, more...)
		if len(items) != 2 || items[0].Command != MeshGetSSID || items[1].Command != MeshSetWiFiMode || !bytes.Equal(items[1].Payload, []byte{1}) {
			t.Fatalf("split %d: %+v", i, items)
		}
	}
	set[len(set)-1] ^= 1
	var p MeshParser
	if _, err := p.Add(append(set, get...)); err == nil {
		t.Fatal("accepted invalid checksum")
	}
	if frames, err := p.Add(nil); err != nil || len(frames) != 1 || frames[0].Command != MeshGetSSID {
		t.Fatalf("parser lost next frame: %+v (%v)", frames, err)
	}
}

func TestUDP1901ReferenceCommands(t *testing.T) {
	mac := [6]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66}
	var cred [12]byte
	copy(cred[:], "admin\x00admin\x00")
	sub := []byte{0xaa, 0xbb}
	status := byte(1)
	for _, tc := range []struct {
		cmd    UDPCommand
		status *byte
		want   string
	}{
		{UDPGetStatus, nil, "ff170811223344556661646d696e0061646d696e000004aabbfe"},
		{UDPSetStatus, &status, "ff180911223344556661646d696e0061646d696e000005aabb0102"},
	} {
		got, err := AppendUDPCommand(nil, tc.cmd, mac, cred, sub, tc.status)
		if err != nil || hex.EncodeToString(got) != tc.want {
			t.Fatalf("UDP command %02x mismatched fixture: %v", tc.cmd, err)
		}
	}
	if _, err := AppendUDPCommand(nil, UDPSetStatus, mac, cred, make([]byte, 234), &status); err == nil {
		t.Fatal("accepted wraparound length")
	}
	p := []byte{0xff, 2, 8, 0, 9}
	r, err := DecodeUDPReply(p, UDPGetStatus)
	if err != nil || r.Status != 0 || r.Command != UDPGetStatus {
		t.Fatalf("reply %+v: %v", r, err)
	}
	if _, err := DecodeUDPReply(p, UDPSetStatus); err == nil {
		t.Fatal("accepted mismatched reply")
	}
	p[4] ^= 1
	if _, err := DecodeUDPReply(p, UDPGetStatus); err == nil {
		t.Fatal("accepted bad checksum")
	}
}
