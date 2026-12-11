package colorcore

import (
	"encoding/binary"
	"fmt"
)

type iccAxis struct {
	fraction float64
	stride   int
}

func iccGridPoint(v iccVector, grid [3]int) (int, [3]iccAxis) {
	stride := [...]int{grid[1] * grid[2], grid[2], 1}
	var axes [3]iccAxis
	var base int
	for i, x := range v {
		x = unit(x) * float64(grid[i]-1)
		lo := int(x)
		base += lo * stride[i]
		axes[i] = iccAxis{x - float64(lo), stride[i]}
		if lo == grid[i]-1 {
			axes[i].stride = 0
		}
	}
	return base, axes
}

func iccMix(a, b iccVector, weight float64) iccVector {
	return iccVector{a[0] + weight*(b[0]-a[0]), a[1] + weight*(b[1]-a[1]), a[2] + weight*(b[2]-a[2])}
}

func iccTetra(base int, axis [3]iccAxis, at func(int) iccVector) iccVector {
	if axis[0].fraction < axis[1].fraction {
		axis[0], axis[1] = axis[1], axis[0]
	}
	if axis[1].fraction < axis[2].fraction {
		axis[1], axis[2] = axis[2], axis[1]
	}
	if axis[0].fraction < axis[1].fraction {
		axis[0], axis[1] = axis[1], axis[0]
	}
	prev := at(base)
	out := prev
	for _, a := range axis {
		if a.fraction == 0 {
			break
		}
		base += a.stride
		next := at(base)
		for ch := range out {
			out[ch] += a.fraction * (next[ch] - prev[ch])
		}
		prev = next
	}
	return out
}

type iccPipeline struct {
	order          string
	legacyLab, tri bool
	a, b, m        *[3]iccCurve
	matrix         *iccMatrix
	bias           iccVector
	grid           [3]int
	clut           iccSamples
}

func (p *iccPipeline) evaluate(v iccVector) iccVector {
	curve := func(v iccVector, c *[3]iccCurve) iccVector {
		if c != nil {
			for i := range v {
				v[i] = c[i].eval(v[i])
			}
		}
		return v
	}
	matrix := func(v iccVector) iccVector {
		if p.matrix != nil {
			v = p.matrix.mul(v)
			for i := range v {
				v[i] = unit(v[i] + p.bias[i])
			}
		}
		return v
	}
	clut := func(v iccVector) iccVector {
		if p.clut.data == nil {
			return v
		}
		base, a := iccGridPoint(v, p.grid)
		at := func(i int) iccVector {
			i *= 3
			return iccVector{p.clut.at(i), p.clut.at(i + 1), p.clut.at(i + 2)}
		}
		if !p.tri {
			return iccTetra(base, a, at)
		}
		interpYZ := func(i int) iccVector {
			lo := iccMix(at(i), at(i+a[2].stride), a[2].fraction)
			j := i + a[1].stride
			hi := iccMix(at(j), at(j+a[2].stride), a[2].fraction)
			return iccMix(lo, hi, a[1].fraction)
		}
		return iccMix(interpYZ(base), interpYZ(base+a[0].stride), a[0].fraction)
	}
	switch p.order {
	case "mft1", "mft2":
		return curve(clut(curve(matrix(v), p.a)), p.b)
	case "mAB ":
		return curve(matrix(curve(clut(curve(v, p.a)), p.m)), p.b)
	default:
		return curve(clut(curve(matrix(curve(v, p.b)), p.m)), p.a)
	}
}

func parseICCPipeline(b []byte, trilinear, legacyLab bool) (*iccPipeline, error) {
	if len(b) < 32 || b[8] != 3 || b[9] != 3 {
		return nil, fmt.Errorf("unsupported or truncated 3-channel LUT")
	}
	p := &iccPipeline{order: string(b[:4]), tri: trilinear}
	readMat := func(b []byte) *iccMatrix {
		var m iccMatrix
		for i := range m {
			for j := range m[i] {
				m[i][j] = iccFixed(b[(i*3+j)*4:])
			}
		}
		return &m
	}
	switch p.order {
	case "mft1", "mft2":
		wide := p.order == "mft2"
		header, in, out, precision := 48, 256, 256, 1
		if wide {
			header, precision = 52, 2
		}
		g := int(b[10])
		if len(b) < header || g < 2 {
			return nil, fmt.Errorf("invalid legacy LUT header")
		}
		if wide {
			in, out = int(binary.BigEndian.Uint16(b[48:])), int(binary.BigEndian.Uint16(b[50:]))
		}
		clutBytes := 3 * g * g * g * precision
		if in < 2 || out < 2 || len(b) < header+3*(in+out)*precision+clutBytes {
			return nil, fmt.Errorf("truncated legacy LUT tables")
		}
		p.legacyLab, p.matrix = wide && legacyLab, readMat(b[12:])
		p.grid = [3]int{g, g, g}
		data := b[header:]
		table := func(entries int) *[3]iccCurve {
			var curves [3]iccCurve
			for i := range curves {
				curves[i] = iccCurve{kind: 2, t: iccSamples{data[:entries*precision], wide}}
				data = data[entries*precision:]
			}
			return &curves
		}
		p.a = table(in)
		p.clut, data = iccSamples{data[:clutBytes], wide}, data[clutBytes:]
		p.b = table(out)
	case "mAB ", "mBA ":
		part := func(i, minLen int) ([]byte, error) {
			off := uint64(binary.BigEndian.Uint32(b[i:]))
			if off == 0 {
				return nil, nil
			}
			if off < 32 || off%4 != 0 || off+uint64(minLen) > uint64(len(b)) {
				return nil, fmt.Errorf("ICC LUT section outside tag")
			}
			end := uint64(len(b))
			for j := 12; j <= 28; j += 4 {
				next := uint64(binary.BigEndian.Uint32(b[j:]))
				if next > off && next < end {
					end = next
				}
			}
			if end-off < uint64(minLen) {
				return nil, fmt.Errorf("overlapping ICC LUT sections")
			}
			return b[int(off):int(end)], nil
		}
		for _, tag := range []struct {
			pos int
			dst **[3]iccCurve
		}{{12, &p.b}, {20, &p.m}, {28, &p.a}} {
			data, err := part(tag.pos, 12)
			if err != nil {
				return nil, err
			}
			if data == nil {
				continue
			}
			var curves [3]iccCurve
			for i := range curves {
				c, n, err := parseICCCurve(data)
				if err != nil {
					return nil, err
				}
				curves[i] = c
				if i < len(curves)-1 {
					data = data[min(len(data), (n+3)&^3):]
				}
			}
			*tag.dst = &curves
		}
		if data, err := part(16, 48); err != nil {
			return nil, err
		} else if data != nil {
			p.matrix = readMat(data)
			p.bias = iccVector{iccFixed(data[36:]), iccFixed(data[40:]), iccFixed(data[44:])}
		}
		if data, err := part(24, 20); err != nil {
			return nil, err
		} else if data != nil {
			p.grid = [3]int{int(data[0]), int(data[1]), int(data[2])}
			precision := int(data[16])
			n := 3 * p.grid[0] * p.grid[1] * p.grid[2] * precision
			if p.grid[0] < 2 || p.grid[1] < 2 || p.grid[2] < 2 || (precision != 1 && precision != 2) || n > len(data)-20 {
				return nil, fmt.Errorf("invalid ICC multidimensional LUT payload")
			}
			p.clut = iccSamples{data[20 : 20+n], precision == 2}
		}
	default:
		return nil, fmt.Errorf("unsupported LUT type %q", p.order)
	}
	return p, nil
}
