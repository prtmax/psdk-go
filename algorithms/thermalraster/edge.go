package thermalraster

type edgeTap struct {
	x, y   int
	factor float64
}

var edgeKernels = [...][]edgeTap{
	EdgeFloyd:      {{1, 0, 7. / 16}, {-1, 1, 3. / 16}, {0, 1, 5. / 16}, {1, 1, 1. / 16}},
	EdgeAtkinson:   {{1, 0, 1. / 8}, {2, 0, 1. / 8}, {-1, 1, 1. / 8}, {0, 1, 1. / 8}, {1, 1, 1. / 8}, {0, 2, 1. / 8}},
	EdgeBurkes:     {{1, 0, 8. / 32}, {2, 0, 4. / 32}, {-2, 1, 2. / 32}, {-1, 1, 4. / 32}, {0, 1, 8. / 32}, {1, 1, 4. / 32}, {2, 1, 2. / 32}},
	EdgeSierraLite: {{1, 0, 2. / 4}, {-1, 1, 1. / 4}, {0, 1, 1. / 4}},
	EdgeStucki:     {{1, 0, 8. / 42}, {2, 0, 4. / 42}, {-2, 1, 2. / 42}, {-1, 1, 4. / 42}, {0, 1, 8. / 42}, {1, 1, 4. / 42}, {2, 1, 2. / 42}, {-2, 2, 1. / 42}, {-1, 2, 2. / 42}, {0, 2, 4. / 42}, {1, 2, 2. / 42}, {2, 2, 1. / 42}},
}

func applyEdgeDither(out []byte, rows *luminanceRows, opts Options, stride int) {
	w, h := rows.bounds.Dx(), rows.bounds.Dy()
	depth := byte(opts.EdgeDepth) + 1
	threshold := float64(opts.Threshold)
	distance := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x, lum := range rows.next() {
			if lum < threshold {
				distance[y*w+x] = depth + 1
			}
		}
	}
	blackDistances(distance, w, h)
	rows.y = 0
	// Store only the next two rows of diffusion; the edge mask is shared by
	// every kernel and never changes as pixels are quantized.
	storage := make([]float64, 3*w)
	diffusion := [3][]float64{storage[:w], storage[w : 2*w], storage[2*w:]}
	kernel := edgeKernels[opts.EdgeMode]
	for y := 0; y < h; y++ {
		row := out[y*stride:][:stride]
		for x, lum := range rows.next() {
			d := distance[y*w+x]
			dark := d != 0
			if dark && d <= depth {
				value := min(255, max(0, lum+diffusion[0][x]))
				dark = value < threshold
				delta := value
				if !dark {
					delta -= 255
				}
				for _, tap := range kernel {
					nx, ny := x+tap.x, y+tap.y
					if nx >= 0 && nx < w && ny < h {
						next := distance[ny*w+nx]
						if next != 0 && next <= depth {
							diffusion[tap.y][nx] += delta * tap.factor
						}
					}
				}
			}
			writeInk(row, x, dark != opts.Reverse)
		}
		clear(diffusion[0])
		diffusion = [3][]float64{diffusion[1], diffusion[2], diffusion[0]}
	}
}

// Each cell holds the clipped distance to the nearest white pixel. Two
// passes over the eight-neighbor grid replace the depth-by-depth frontiers.
func blackDistances(d []byte, w, h int) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if d[i] <= 1 {
				continue
			}
			if x > 0 {
				d[i] = min(d[i], d[i-1]+1)
			}
			if y > 0 {
				for sx := max(0, x-1); sx <= min(w-1, x+1); sx++ {
					d[i] = min(d[i], d[(y-1)*w+sx]+1)
				}
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			i := y*w + x
			if d[i] <= 1 {
				continue
			}
			if x+1 < w {
				d[i] = min(d[i], d[i+1]+1)
			}
			if y+1 < h {
				for sx := max(0, x-1); sx <= min(w-1, x+1); sx++ {
					d[i] = min(d[i], d[(y+1)*w+sx]+1)
				}
			}
		}
	}
}
