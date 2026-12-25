package px

import "math"

// Light that hangs in the air. Nothing here has an edge and nothing is repeated side by side: a row of parallel stripes is what one sees
// at once, and it looks cheap. Light in the air is a cloud: bright where it comes in, uneven, and lost before one can say where it ends.

func ease(v int) int { v = min(max(v, 0), 256); return v * v * (768 - 2*v) >> 16 }

// wave is a smooth row of random numbers 0..255, one per 256.
func wave(u, seed int) int {
	i := u >> 8
	f := u & 255
	f = f * f * (768 - 2*f) >> 16
	h := func(i int) int {
		n := uint32(i*374761393 + seed*668265263)
		n = (n ^ n>>13) * 1274126177
		return int(n >> 24)
	}
	return h(i) + (h(i+1)-h(i))*f>>8
}

// Veil is light that lies over a part of the picture: dens gives how much of it there is (0..256) at a point of C. It is asked every 8
// pixels and goes over smoothly in between. early: it is painted before the light is, and only on what has its final colours already:
// it hangs behind everything that comes after it.
func (s *Stage) Veil(dens func(x, y int) int, col uint32, early bool) {
	c := s.C
	nw, nh := c.W/8+2, c.H/8+2
	if len(s.beam) < nw*nh {
		s.beam = make([]int, max(nw*nh, 2048))
	}
	net, top := s.beam, 0
	for j := range nh {
		for i := range nw {
			n := max(dens(i*8, j*8), 0)
			net[j*nw+i], top = n, max(top, n)
		}
	}
	if top == 0 {
		return
	}
	o, n := s.F, 4 // so many pixels from one point to the next, as a power of 2
	xa, xb := 0, s.F.W
	if early {
		o, n, xa, xb = c, 3, c.X0, c.X1
	}
	size := 1 << n
	cr, cg, cb := int(col&255), int(col>>8&255), int(col>>16&255)
	Bands(0, o.H, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			a, b, v := net[y>>n*nw:], net[(y>>n+1)*nw:], y&(size-1)
			row := o.P[y*o.W : (y+1)*o.W]
			for i := 0; i<<n < len(row); i++ {
				l, r := a[i]*(size-v)+b[i]*v, a[i+1]*(size-v)+b[i+1]*v
				if l|r == 0 {
					continue
				}
				for u, p := range row[i<<n : min((i+1)<<n, len(row))] {
					if x := i<<n + u; x < xa || x >= xb || early && p>>24 != 254 {
						continue
					}
					k := l*(size-u) + r*u // 256 is 256 << 2n
					q := uint32(min(255, int(p&255)+cr*k>>(2*n+8))) | uint32(min(255, int(p>>8&255)+cg*k>>(2*n+8)))<<8 | uint32(min(255, int(p>>16&255)+cb*k>>(2*n+8)))<<16
					row[i<<n+u] = q | p&0xFF000000
				}
			}
		}
	})
}

// Shaft is lit mist between two places: from one w0 wide at (x0, y0), a0 bright, down to one of w1 at (x1, y1), a1 bright; x0 and x1 are
// their left ends, all in pixels of C. It is brightest in its middle and gets lost to all sides, and it is never quite straight, for the
// mist in it is uneven and drifts. What stands before the row base hides it.
func (s *Stage) Shaft(x0, y0, w0, a0, x1, y1, w1, a1 int, col uint32, t, base int) {
	f := s.F
	high := 2 * (y1 - y0)
	if high <= 0 {
		return
	}
	m0, m1 := (2*x0+w0)<<8, (2*x1+w1)<<8 // its middle, and half its width: 1/256 of a pixel of F, or one would see its rows
	h0, h1 := w0*3<<7, w1*3<<7
	for y := max(0, 2*y0); y < min(f.H, 2*y1); y++ {
		k := (y - 2*y0) * 256 / high
		at := func(a, b int) int { return a + (b-a)*(y-2*y0)/high }
		half := at(h0, h1) * (208<<8 + wave(y*3-t/3, 31)*96) >> 16
		mid := at(m0, m1) + (wave(y*2+t/4, 32)-128)*(half>>9)
		e := at(a0<<8, a1<<8) >> 4 * ease(k*4) >> 8 * ease((256-k)*4) >> 8 * (180 + wave(y*4-t/2, 33)*76>>8) >> 8 // 4096: 1
		if e <= 0 || half < 256 {
			continue
		}
		row := f.P[y*f.W : (y+1)*f.W]
		for x := max(0, (mid-half)>>8); x <= min(f.W-1, (mid+half)>>8); x++ {
			q := (x<<8 - mid) * 256 / half
			q = 256 - q*q>>8
			if n := q * q >> 4 * e >> 16; q > 0 && n > 0 && !s.Hidden(x, y, base) {
				row[x] = more(row[x], col, n)
			}
		}
	}
}

// spectrum is a rainbow from its outer side to its inner one.
var spectrum = func() (l [256]uint32) {
	cols := [7]uint32{RGB(255, 92, 88), RGB(255, 156, 72), RGB(255, 226, 110), RGB(132, 226, 130), RGB(92, 204, 226), RGB(108, 150, 255), RGB(178, 124, 246)}
	for i := range l {
		k := i * 6
		l[i] = Mix(cols[k>>8], cols[k>>8+1], k&255) & 0xFFFFFF
	}
	return
}()

// Bow is the foot of a rainbow: an arc w wide of a circle round (cx, cy) with the radius r, on its left side, between the rows y0 and y1,
// where it comes out of the grass; all in pixels of C. Its colours melt into each other, and outside of it stands a second one that can
// hardly be seen, with the colours the other way round.
func (s *Stage) Bow(cx, cy, r, w, y0, y1, a, t int) {
	f := s.F
	R, W := float64(2*r), float64(2*w)
	for y := max(0, 2*y0); y < min(f.H, 2*y1); y++ {
		up := 2*y1 - y
		e := a * ease(up*6) >> 8 * (256 - ease((up*256/(2*(y1-y0))-70)*256/186)) >> 8 * (196 + wave(y*3+t/3, 41)*60>>8) >> 8
		if e <= 0 {
			continue
		}
		dy := float64(y - 2*cy)
		far, near := R+W*2.2, R-W/2
		if dy*dy >= near*near {
			continue
		}
		xa, xb := 2*cx-int(math.Sqrt(far*far-dy*dy)), 2*cx-int(math.Sqrt(near*near-dy*dy))
		row := f.P[y*f.W : (y+1)*f.W]
		for x := max(0, xa); x <= min(f.W-1, xb); x++ {
			dx := float64(x - 2*cx)
			d := int((math.Sqrt(dx*dx+dy*dy) - R) * 256 / W) // from the middle of it, 128 is its edge
			n, u := e, 128-d*3/2
			if d > 150 { // the second one
				n, u, d = e*56>>8, 128+(d-358)*3/4, (d-358)*5/8
			}
			q := 256 - d*d>>6
			if q <= 0 {
				continue
			}
			n = n * q >> 8 * q >> 8
			col := spectrum[min(max(u, 0), 255)]
			row[x] = more(Mix(row[x], col, n*200>>8)&0xFFFFFF, col, n*40>>8)
		}
	}
}
