package colorcore

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

type iccVector [3]float64
type iccMatrix [3]iccVector

type iccSamples struct {
	data []byte
	wide bool
}

func (s iccSamples) len() int {
	if s.wide {
		return len(s.data) / 2
	}
	return len(s.data)
}

func (s iccSamples) at(i int) float64 {
	if s.wide {
		return float64(binary.BigEndian.Uint16(s.data[i*2:])) / 65535
	}
	return float64(s.data[i]) / 255
}

type iccCurve struct {
	kind int // 0: identity, 1: sRGB, 2: table, 3-7: parametric functions 0-4
	p    [7]float64
	t    iccSamples
}

func unit(x float64) float64 { return min(1, max(0, x)) }

func (c iccCurve) eval(x float64) float64 {
	x = unit(x)
	switch c.kind {
	case 0:
		return x
	case 1:
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	case 2:
		s := x * float64(c.t.len()-1)
		i := int(s)
		lo := c.t.at(i)
		return lo + (c.t.at(min(i+1, c.t.len()-1))-lo)*(s-float64(i))
	case 3:
		return math.Pow(x, c.p[0])
	case 4, 5:
		base := max(0, c.p[1]*x+c.p[2])
		return unit(math.Pow(base, c.p[0]) + c.p[3])
	case 6, 7:
		if x >= c.p[4] {
			return unit(math.Pow(max(0, c.p[1]*x+c.p[2]), c.p[0]) + c.p[5])
		}
		return unit(c.p[3]*x + c.p[6])
	}
	return x
}

func (c iccCurve) inverse(y float64) float64 {
	y = unit(y)
	switch c.kind {
	case 0:
		return y
	case 1:
		if y <= 0.0031308 {
			return y * 12.92
		}
		return unit(1.055*math.Pow(y, 1/2.4) - 0.055)
	case 3:
		return math.Pow(y, 1/c.p[0])
	case 2:
		lo, hi := 0, c.t.len()-1
		if y <= c.t.at(lo) {
			return 0
		}
		if y >= c.t.at(hi) {
			return 1
		}
		for lo+1 < hi {
			mid := (lo + hi) / 2
			if c.t.at(mid) <= y {
				lo = mid
			} else {
				hi = mid
			}
		}
		low, high := c.t.at(lo), c.t.at(hi)
		return (float64(lo) + (y-low)/(high-low)) / float64(c.t.len()-1)
	default:
		lo, hi := 0., 1.
		for i := 0; i < 24; i++ {
			mid := (lo + hi) / 2
			if c.eval(mid) < y {
				lo = mid
			} else {
				hi = mid
			}
		}
		return (lo + hi) / 2
	}
}

func iccFixed(b []byte) float64 { return float64(int32(binary.BigEndian.Uint32(b))) / 65536 }

func parseICCCurve(b []byte) (iccCurve, int, error) {
	if len(b) < 12 {
		return iccCurve{}, 0, fmt.Errorf("truncated curve")
	}
	var c iccCurve
	size := 12
	switch string(b[:4]) {
	case "curv":
		count := uint64(binary.BigEndian.Uint32(b[8:]))
		if count > uint64((len(b)-12)/2) {
			return c, 0, fmt.Errorf("truncated curve table")
		}
		size += 2 * int(count)
		switch count {
		case 0:
		case 1:
			c.kind, c.p[0] = 3, float64(binary.BigEndian.Uint16(b[12:]))/256
		default:
			c.kind, c.t = 2, iccSamples{b[12:size], true}
		}
	case "para":
		kind := int(binary.BigEndian.Uint16(b[8:]))
		counts := [...]int{1, 3, 4, 5, 7}
		if kind >= len(counts) || len(b) < 12+4*counts[kind] {
			return c, 0, fmt.Errorf("unsupported or truncated parametric curve")
		}
		size += 4 * counts[kind]
		c.kind = 3 + kind
		for i := 0; i < counts[kind]; i++ {
			c.p[i] = iccFixed(b[12+i*4:])
		}
	default:
		return c, 0, fmt.Errorf("unsupported curve type %q", b[:4])
	}
	if c.kind >= 3 && c.p[0] <= 0 {
		return c, 0, fmt.Errorf("nonpositive curve gamma")
	}
	return c, size, nil
}

type iccProfile struct {
	major      byte
	class, pcs string
	matrix     *iccMatrix
	trc        [3]iccCurve
	white      iccVector
	a2b, b2a   [3]*iccPipeline
}

func parseICC(data []byte) (*iccProfile, error) {
	if len(data) < 132 || string(data[36:40]) != "acsp" {
		return nil, fmt.Errorf("missing or truncated ICC header")
	}
	size := uint64(binary.BigEndian.Uint32(data))
	count := uint64(binary.BigEndian.Uint32(data[128:]))
	tableEnd := 132 + 12*count
	if size > uint64(len(data)) || tableEnd > size {
		return nil, fmt.Errorf("invalid ICC size or tag table")
	}
	if string(data[16:20]) != "RGB " || (string(data[20:24]) != "XYZ " && string(data[20:24]) != "Lab ") {
		return nil, fmt.Errorf("unsupported ICC RGB conversion %q to %q", data[16:20], data[20:24])
	}
	data = bytes.Clone(data[:int(size)])
	p := &iccProfile{major: data[8], class: string(data[12:16]), pcs: string(data[20:24]), white: iccD50}
	tags := make(map[string][]byte)
	for j := 0; j < int(count); j++ {
		entry := data[132+12*j:]
		name := string(entry[:4])
		off, n := uint64(binary.BigEndian.Uint32(entry[4:])), uint64(binary.BigEndian.Uint32(entry[8:]))
		if off < tableEnd || n < 4 || off+n > size {
			return nil, fmt.Errorf("ICC tag %q outside profile", name)
		}
		switch name {
		case "rXYZ", "gXYZ", "bXYZ", "wtpt", "rTRC", "gTRC", "bTRC", "A2B0", "A2B1", "A2B2", "B2A0", "B2A1", "B2A2":
			if _, exists := tags[name]; exists {
				return nil, fmt.Errorf("duplicate ICC tag %q", name)
			}
			tags[name] = data[int(off):int(off+n)]
		}
	}
	readXYZ := func(b []byte) (iccVector, bool) {
		if len(b) < 20 || string(b[:4]) != "XYZ " {
			return iccVector{}, false
		}
		return iccVector{iccFixed(b[8:]), iccFixed(b[12:]), iccFixed(b[16:])}, true
	}
	var matrix iccMatrix
	complete := p.pcs == "XYZ "
	for i, ch := range []string{"r", "g", "b"} {
		v, ok := readXYZ(tags[ch+"XYZ"])
		c, _, err := parseICCCurve(tags[ch+"TRC"])
		complete = complete && ok && err == nil
		p.trc[i] = c
		for j := range v {
			matrix[j][i] = v[j]
		}
	}
	if complete {
		p.matrix = &matrix
	}
	if wp, ok := readXYZ(tags["wtpt"]); ok && !(p.major < 4 && p.class == "mntr") {
		p.white = wp
	}
	for i := range p.a2b {
		for _, d := range []struct {
			name string
			lut  *[3]*iccPipeline
			lab  bool
		}{{"A2B", &p.a2b, false}, {"B2A", &p.b2a, p.pcs == "Lab "}} {
			name := d.name + string(rune('0'+i))
			if t := tags[name]; t != nil {
				lut, err := parseICCPipeline(t, d.lab, p.pcs == "Lab ")
				if err != nil {
					return nil, fmt.Errorf("ICC tag %s: %w", name, err)
				}
				d.lut[i] = lut
			}
		}
	}
	if p.matrix == nil && p.a2b == [3]*iccPipeline{} && p.b2a == [3]*iccPipeline{} {
		return nil, fmt.Errorf("ICC profile has no matrix or LUT")
	}
	return p, nil
}
