package colorcore

import (
	"errors"
	"fmt"
	"image"
	"math"
	"sync"
)

// ICCIntent is the rendering intent encoded in an ICC profile.
type ICCIntent uint8

const (
	ICCPerceptual ICCIntent = iota
	ICCRelativeColorimetric
	ICCSaturation
	ICCAbsoluteColorimetric
)

var iccD50 = iccVector{0.96420288, 1, 0.82490540}

func (m iccMatrix) mul(v iccVector) (out iccVector) {
	for i, r := range m {
		out[i] = r[0]*v[0] + r[1]*v[1] + r[2]*v[2]
	}
	return out
}

func (m iccMatrix) inverse() (iccMatrix, error) {
	a, b, c := m[0][0], m[0][1], m[0][2]
	d, e, f := m[1][0], m[1][1], m[1][2]
	g, h, i := m[2][0], m[2][1], m[2][2]
	inv := iccMatrix{{e*i - f*h, c*h - b*i, b*f - c*e}, {f*g - d*i, a*i - c*g, c*d - a*f}, {d*h - e*g, b*g - a*h, a*e - b*d}}
	det := a*inv[0][0] + b*inv[1][0] + c*inv[2][0]
	if math.Abs(det) < 1e-12 {
		return iccMatrix{}, errors.New("singular ICC primary matrix")
	}
	for j := range inv {
		for k := range inv[j] {
			inv[j][k] /= det
		}
	}
	return inv, nil
}

func iccXYZToLab(xyz iccVector) iccVector {
	f := func(x float64) float64 {
		if x > 216./24389 {
			return math.Cbrt(x)
		}
		return (24389./27*x + 16) / 116
	}
	x, y, z := f(xyz[0]/iccD50[0]), f(xyz[1]), f(xyz[2]/iccD50[2])
	return iccVector{116*y - 16, 500 * (x - y), 200 * (y - z)}
}

func iccLabToXYZ(lab iccVector) iccVector {
	y := (lab[0] + 16) / 116
	f := func(x float64) float64 {
		if x3 := x * x * x; x3 > 216./24389 {
			return x3
		}
		return (116*x - 16) / (24389. / 27)
	}
	yr := lab[0] / (24389. / 27)
	if lab[0] > 8 {
		yr = y * y * y
	}
	return iccVector{f(y+lab[1]/500) * iccD50[0], yr, f(y-lab[2]/200) * iccD50[2]}
}

func (p *iccProfile) decodePCS(pipe *iccPipeline, raw iccVector) (xyz, lab iccVector) {
	if p.pcs == "XYZ " {
		for i, v := range raw {
			xyz[i] = v * (65535. / 32768)
		}
		return xyz, iccXYZToLab(xyz)
	}
	lab = iccVector{raw[0] * 100, raw[1]*255 - 128, raw[2]*255 - 128}
	if pipe.legacyLab {
		lab = iccVector{raw[0] * (65535. / 65280) * 100, raw[1]*(65535./256) - 128, raw[2]*(65535./256) - 128}
	}
	return iccLabToXYZ(lab), lab
}

func (p *iccProfile) encodePCS(pipe *iccPipeline, xyz, lab iccVector) (out iccVector) {
	switch {
	case p.pcs == "XYZ ":
		for i, v := range xyz {
			out[i] = v * (32768. / 65535)
		}
	case pipe.legacyLab:
		out = iccVector{lab[0] / 100 * (65280. / 65535), (lab[1] + 128) * (256. / 65535), (lab[2] + 128) * (256. / 65535)}
	default:
		out = iccVector{lab[0] / 100, (lab[1] + 128) / 255, (lab[2] + 128) / 255}
	}
	return out
}

func (p *iccProfile) blackPoint(intent ICCIntent) iccVector {
	switch p.class {
	case "link", "abst", "nmcl":
		return iccVector{}
	}
	if p.major >= 4 && (intent == ICCPerceptual || intent == ICCSaturation) {
		if p.matrix == nil {
			return iccVector{0.00336, 0.0034731, 0.00287}
		}
		intent = ICCRelativeColorimetric
	}
	lut := p.a2b[intent]
	if lut == nil && p.matrix != nil {
		lut = p.a2b[0]
	}
	var lab iccVector
	if lut != nil {
		_, lab = p.decodePCS(lut, lut.evaluate(iccVector{}))
	} else if p.matrix != nil {
		lab = iccXYZToLab(p.matrix.mul(iccVector{p.trc[0].eval(0), p.trc[1].eval(0), p.trc[2].eval(0)}))
	}
	l := lab[0]
	if l < 0 || l > 95 {
		l = 0
	}
	return iccLabToXYZ(iccVector{min(l, 50), 0, 0})
}

// ICCTransform is a reusable RGB ICC v2/v4 transform, safe for concurrent use.
// Construct it with NewICCTransform.
type ICCTransform struct {
	src, dst    *iccProfile
	in, out     *iccPipeline
	dstInverse  iccMatrix
	scale, bias iccVector
	adjustPCS   bool
	whiteDelta  iccVector
	grid        *iccPrinterGrid
	sourceCurve [3][256]float64
}

// NewICCTransform parses RGB profiles with Matrix+TRC, mft1/mft2 or mAB/mBA
// tags. A nil source explicitly selects standard sRGB. Both input profiles can
// be discarded after construction.
func NewICCTransform(srcICC, dstICC []byte, intent ICCIntent) (*ICCTransform, error) {
	if intent > ICCAbsoluteColorimetric {
		return nil, fmt.Errorf("unsupported ICC rendering intent %d", intent)
	}
	src := &iccProfile{
		major: 4, class: "mntr", pcs: "XYZ ", white: iccVector{0.9642, 1, 0.8249},
		matrix: &iccMatrix{{0.4360412516, 0.3851129108, 0.1430458376}, {0.2224845402, 0.7169050786, 0.0606103812}, {0.0139201875, 0.0970672387, 0.7139125738}},
		trc:    [3]iccCurve{{kind: 1}, {kind: 1}, {kind: 1}},
	}
	var err error
	if srcICC != nil {
		if src, err = parseICC(srcICC); err != nil {
			return nil, fmt.Errorf("source profile: %w", err)
		}
	}
	dst, err := parseICC(dstICC)
	if err != nil {
		return nil, fmt.Errorf("destination profile: %w", err)
	}
	tag := intent
	if tag == ICCAbsoluteColorimetric {
		tag = ICCRelativeColorimetric
	}
	t := &ICCTransform{src: src, dst: dst, in: src.a2b[tag], out: dst.b2a[tag], scale: iccVector{1, 1, 1}}
	if t.in == nil {
		t.in = src.a2b[0]
	}
	if t.out == nil {
		t.out = dst.b2a[0]
	}
	if t.in == nil {
		if src.matrix == nil {
			return nil, errors.New("ICC source lacks A2B or Matrix+TRC tags")
		}
		for c, curve := range src.trc {
			for i := range t.sourceCurve[c] {
				t.sourceCurve[c][i] = curve.eval(float64(i) / 255)
			}
		}
	}
	if t.out == nil {
		if dst.matrix == nil {
			return nil, errors.New("ICC destination lacks B2A or Matrix+TRC tags")
		}
		t.dstInverse, err = dst.matrix.inverse()
		if err != nil {
			return nil, err
		}
	}
	if intent == ICCAbsoluteColorimetric {
		t.adjustPCS = true
		for i, v := range dst.white {
			if math.Abs(v) < 1e-12 {
				return nil, errors.New("degenerate ICC destination white point")
			}
			t.scale[i] = src.white[i] / v
		}
	} else if dst.major >= 4 && (intent == ICCPerceptual || intent == ICCSaturation) {
		from, to := src.blackPoint(intent), dst.blackPoint(intent)
		white := iccVector{0.9642, 1, 0.8249}
		if from != to && math.Abs(from[0]-white[0]) > 1e-12 && math.Abs(from[1]-white[1]) > 1e-12 && math.Abs(from[2]-white[2]) > 1e-12 {
			t.adjustPCS = true
			for i, v := range white {
				d := from[i] - v
				t.scale[i], t.bias[i] = (to[i]-v)/d, -v*(to[i]-from[i])/d
			}
		}
	}
	if intent != ICCAbsoluteColorimetric && (t.in != nil || t.out != nil) {
		white := t.evaluate(iccVector{1, 1, 1}, false)
		var delta iccVector
		for i, v := range white {
			if 65535-math.Round(unit(v)*65535) > 0xf000 {
				delta = iccVector{}
				break
			}
			if math.Round(unit(v)*65535) != 65535 {
				delta[i] = 1 - v
			}
		}
		t.whiteDelta = delta
	}
	if t.in == nil && t.out != nil && t.out.clut.data != nil && dst.class == "prtr" && dst.pcs == "Lab " {
		t.grid = newICCPrinterGrid(t)
	}
	return t, nil
}

func (t *ICCTransform) evaluate(v iccVector, prelinearized bool) iccVector {
	var xyz, lab iccVector
	if t.in != nil {
		xyz, lab = t.src.decodePCS(t.in, t.in.evaluate(v))
	} else {
		if !prelinearized {
			for i, x := range v {
				v[i] = t.src.trc[i].eval(x)
			}
		}
		xyz = t.src.matrix.mul(v)
	}
	if t.adjustPCS {
		for i, x := range xyz {
			xyz[i] = t.scale[i]*x + t.bias[i]
		}
	}
	if t.out != nil {
		if t.dst.pcs == "Lab " && (t.in == nil || t.adjustPCS) {
			lab = iccXYZToLab(xyz)
		}
		return t.out.evaluate(t.dst.encodePCS(t.out, xyz, lab))
	}
	out := t.dstInverse.mul(xyz)
	for i, v := range out {
		out[i] = t.dst.trc[i].inverse(v)
	}
	return out
}

// RGB8 converts one pixel. The transform is independent of alpha.
func (t *ICCTransform) RGB8(r, g, b byte) (byte, byte, byte) {
	rgb := iccVector{float64(r) / 255, float64(g) / 255, float64(b) / 255}
	var out iccVector
	if t.grid != nil {
		out = t.grid.evaluate(t, r, g, b)
	} else {
		if t.in == nil {
			out = t.evaluate(iccVector{t.sourceCurve[0][r], t.sourceCurve[1][g], t.sourceCurve[2][b]}, true)
		} else {
			out = t.evaluate(rgb, false)
		}
		if t.whiteDelta != (iccVector{}) {
			w := max(0, min(rgb[0], rgb[1], rgb[2])*32-31)
			for i, delta := range t.whiteDelta {
				out[i] += w * delta
			}
		}
	}
	return iccQuantize(out[0]), iccQuantize(out[1]), iccQuantize(out[2])
}

func iccQuantize(v float64) byte { return byte(unit(v)*255 + 0.5) }

// ApplyNRGBA transforms src into dst, preserving the alpha channel and
// supporting subimages. The images may be identical, but must not otherwise
// overlap. Their sizes must match; their origins can differ.
func (t *ICCTransform) ApplyNRGBA(dst, src *image.NRGBA) error {
	if t == nil || t.src == nil || !validICCImage(dst) || !validICCImage(src) || dst.Rect.Size() != src.Rect.Size() {
		return errors.New("invalid transform or NRGBA buffers")
	}
	w, h := src.Rect.Dx()*4, src.Rect.Dy()
	for y := 0; y < h; y++ {
		in, out := src.Pix[y*src.Stride:][:w], dst.Pix[y*dst.Stride:][:w]
		for x := 0; x < w; x += 4 {
			out[x], out[x+1], out[x+2] = t.RGB8(in[x], in[x+1], in[x+2])
			out[x+3] = in[x+3]
		}
	}
	return nil
}

func validICCImage(p *image.NRGBA) bool {
	if p == nil || p.Rect.Dx() <= 0 || p.Rect.Dx() > math.MaxInt/4 || p.Rect.Dy() <= 0 {
		return false
	}
	w := p.Rect.Dx() * 4
	return p.Stride >= w && len(p.Pix) >= w && p.Rect.Dy()-1 <= (len(p.Pix)-w)/p.Stride
}

const iccGridSize = 33

type iccPrinterNode struct {
	once sync.Once
	rgb  iccVector
}

type iccPrinterGrid struct {
	input [3][256]float64
	axis  [3][iccGridSize]float64
	nodes [iccGridSize * iccGridSize * iccGridSize]iccPrinterNode
}

// Match the neutral-axis resampling used for Lab PCS printer CLUTs. The
// response table is reduced to 256 input coordinates and 33 inverse knots.
func newICCPrinterGrid(t *ICCTransform) *iccPrinterGrid {
	const samples, edge = 4096, 82
	var tables [3][samples]float64
	for i := 0; i < samples; i++ {
		x := float64(i) / (samples - 1)
		for j, v := range t.evaluate(iccVector{x, x, x}, false) {
			tables[j][i] = math.Round(unit(v)*65535) / 65535
		}
	}
	for c := range tables {
		a := &tables[c]
		for i := 0; i < edge; i++ {
			a[i] = a[edge] * float64(i) / edge
			a[samples-1-i] = 1 - (1-a[samples-1-edge])*float64(i)/edge
		}
		for i := 1; i < samples; i++ {
			if a[i] < a[i-1] {
				return nil
			}
		}
	}
	g := new(iccPrinterGrid)
	for c := range tables {
		a := &tables[c]
		for i := range g.input[c] {
			x := float64(i) / 255 * (samples - 1)
			lo := int(x)
			g.input[c][i] = a[lo] + (a[min(lo+1, samples-1)]-a[lo])*(x-float64(lo))
		}
		g.axis[c][iccGridSize-1] = 1
		lo := 0
		for i := 1; i < iccGridSize-1; i++ {
			y := float64(i) / (iccGridSize - 1)
			for a[lo+1] <= y {
				lo++
			}
			g.axis[c][i] = (float64(lo) + (y-a[lo])/(a[lo+1]-a[lo])) / (samples - 1)
		}
	}
	return g
}

func (g *iccPrinterGrid) evaluate(t *ICCTransform, r, green, b byte) iccVector {
	v := iccVector{g.input[0][r], g.input[1][green], g.input[2][b]}
	base, axes := iccGridPoint(v, [3]int{iccGridSize, iccGridSize, iccGridSize})
	return iccTetra(base, axes, func(i int) iccVector {
		n := &g.nodes[i]
		n.once.Do(func() {
			if i == len(g.nodes)-1 && t.whiteDelta != (iccVector{}) {
				n.rgb = iccVector{1, 1, 1}
			} else {
				n.rgb = t.evaluate(iccVector{g.axis[0][i/(iccGridSize*iccGridSize)], g.axis[1][i/iccGridSize%iccGridSize], g.axis[2][i%iccGridSize]}, false)
			}
		})
		return n.rgb
	})
}
