package px

import (
	"runtime"
	"sync"
)

// Bands runs f on strips of the rows a..b at the same time and waits for all of them; the strips begin at multiples of step after a.
// What f writes must lie in its own rows, so the picture does not depend on how many processors there are.
func Bands(a, b, step int, f func(y0, y1 int)) {
	n := min(runtime.GOMAXPROCS(0), 8, (b-a)/(step*4))
	if n <= 1 {
		if a < b {
			f(a, b)
		}
		return
	}
	at := func(i int) int {
		if i == n {
			return b
		}
		return a + (b-a)*i/n/step*step
	}
	var wg sync.WaitGroup
	wg.Add(n - 1)
	for i := 1; i < n; i++ {
		go func() {
			defer wg.Done()
			f(at(i), at(i+1))
		}()
	}
	f(a, at(1))
	wg.Wait()
}

// ---- shape

var reliefs = map[*Pic][]uint16{}

// Round gives a flat picture a shape as if it was a cushion, so that light models it: for every pixel the direction in which its
// surface looks, right in the high byte and down in the low one, 128 is straight ahead; 0 is a pixel that is flat.
func Round(p *Pic) []uint16 {
	if l, ok := reliefs[p]; ok {
		return l
	}
	w, h := p.W, p.H
	r := min(max(min(w, h)/5, 1), 9)
	pad := 2*r + 2
	bw, bh := w+2*pad, h+2*pad
	a, b := make([]int32, bw*bh), make([]int32, bw*bh)
	for y := range h {
		for x := range w {
			if p.P[y*p.Stride+x] != 0 {
				a[(y+pad)*bw+x+pad] = 4096
			}
		}
	}
	for range 2 {
		for y := range bh {
			for x := r; x < bw-r; x++ {
				n := int32(0)
				for i := -r; i <= r; i++ {
					n += a[y*bw+x+i]
				}
				b[y*bw+x] = n / int32(2*r+1)
			}
		}
		for y := r; y < bh-r; y++ {
			for x := range bw {
				n := int32(0)
				for i := -r; i <= r; i++ {
					n += b[(y+i)*bw+x]
				}
				a[y*bw+x] = n / int32(2*r+1)
			}
		}
	}
	l := make([]uint16, w*h)
	k := (2*r + 1) * 127
	for y := range h {
		for x := range w {
			if p.P[y*p.Stride+x] == 0 {
				continue
			}
			i := (y+pad)*bw + x + pad
			nx := min(max(int(a[i-1]-a[i+1])*k/6500, -120), 120)
			ny := min(max(int(a[i-bw]-a[i+bw])*k/6500, -120), 120)
			l[y*w+x] = uint16(nx+128)<<8 | uint16(ny+128)
		}
	}
	reliefs[p] = l
	return l
}

// Grain is smooth noise 0..255 with spots of the given size.
func Grain(x, y, size, seed int) int {
	i, u := x/size, x%size
	if u < 0 {
		i, u = i-1, u+size
	}
	j, v := y/size, y%size
	if v < 0 {
		j, v = j-1, v+size
	}
	h := func(i, j int) int {
		n := uint32(i*374761393 + j*668265263 + seed*1442695041)
		n = (n ^ n>>13) * 1274126177
		return int((n ^ n>>16) & 255)
	}
	u, v = u*256/size, v*256/size
	u, v = u*u*(768-2*u)>>16, v*v*(768-2*v)>>16
	a, b := h(i, j), h(i, j+1)
	a, b = a+(h(i+1, j)-a)*u>>8, b+(h(i+1, j+1)-b)*u>>8
	return a + (b-a)*v>>8
}
