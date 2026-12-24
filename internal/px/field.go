package px

// Field is light that has to find its way, for games that are seen from the side: the picture is cut into small cells, and some of them
// hold light back. What reaches a cell has come through the two cells before it, so rock throws a soft shadow, a lamp shines round no
// corner, and still the first bit of a wall is lit. Pour puts all of it on the stage before Light.
type Field struct {
	Cell, W, H int     // W x H cells of Cell x Cell pixels
	X, Y       int     // the pixel of the stage at which they begin
	Thru       []uint8 // how much light a cell lets through, 255: all of it
	L          []int32 // three colours for every cell, 2048: full light
	vis        []int32
	tmp        []int32
}

// NewField makes one of w x h cells.
func NewField(cell, w, h int) *Field {
	n := w * h
	return &Field{Cell: cell, W: w, H: h, Thru: make([]uint8, n), L: make([]int32, n*3), vis: make([]int32, n), tmp: make([]int32, n*3)}
}

// Clear makes it dark. x, y: where the first cell begins on the stage.
func (f *Field) Clear(x, y int) {
	f.X, f.Y = x, y
	clear(f.L)
	for i := range f.Thru {
		f.Thru[i] = 255
	}
}

// Block sets how much light goes through a rectangle; x, y, w, h in pixels of the stage.
func (f *Field) Block(x, y, w, h int, thru uint8) {
	x, y = x-f.X, y-f.Y
	for j := max(0, y/f.Cell); j < min(f.H, (y+h+f.Cell-1)/f.Cell); j++ {
		for i := max(0, x/f.Cell); i < min(f.W, (x+w+f.Cell-1)/f.Cell); i++ {
			f.Thru[j*f.W+i] = thru
		}
	}
}

// Lamp adds the light of a lamp at a pixel of the stage that reaches r pixels far; a = 256: colours near it are as they are.
func (f *Field) Lamp(x, y, r int, col uint32, a int) {
	if r <= 0 || a <= 0 {
		return
	}
	x, y = x-f.X, y-f.Y
	ci, cj, n := fdivide(x, f.Cell), fdivide(y, f.Cell), r/f.Cell+1
	if ci+n < 0 || cj+n < 0 || ci-n >= f.W || cj-n >= f.H {
		return
	}
	cr, cg, cb := int(col&255)*a>>8, int(col>>8&255)*a>>8, int(col>>16&255)*a>>8
	fr, fg, fb := &fall0, &fall1, &fall2 // warm light becomes redder with the distance, cold light bluer
	if cb > cr {
		fr, fb = fb, fr
	}
	k10 := 1 << 30 / (r * r)
	at := func(i, j int) (v int) { // the light that leaves a cell; a lamp may stand outside of the picture
		if i < 0 || j < 0 || i >= f.W || j >= f.H {
			return 256
		}
		return int(f.vis[j*f.W+i]) * int(f.Thru[j*f.W+i]) >> 8
	}
	give := func(i, j, v int) {
		if i < 0 || j < 0 || i >= f.W || j >= f.H {
			return
		}
		f.vis[j*f.W+i] = int32(v)
		dx, dy := i*f.Cell+f.Cell/2-x, j*f.Cell+f.Cell/2-y
		d := dx*dx + dy*dy
		if d >= r*r || v <= 0 {
			return
		}
		u := d * k10 >> 20
		o := f.L[(j*f.W+i)*3:]
		o[0] += int32(cr * int(fr[u]) >> 9 * v >> 8)
		o[1] += int32(cg * int(fg[u]) >> 9 * v >> 8)
		o[2] += int32(cb * int(fb[u]) >> 9 * v >> 8)
	}
	give(ci, cj, 256)
	for k := 1; k <= n; k++ { // ring by ring
		for q := -k; q <= k; q++ {
			b := abs(q)
			for s := -1; s <= 1; s += 2 {
				// from the side: the column at distance k
				i, j := ci+s*k, cj+q
				if i >= 0 && i < f.W && j >= 0 && j < f.H {
					give(i, j, (at(i-s, j)*(k-b)+at(i-s, j-sign(q))*b)/k)
				}
				// from above and below, without the corners
				if i, j = ci+q, cj+s*k; b < k && i >= 0 && i < f.W && j >= 0 && j < f.H {
					give(i, j, (at(i, j-s)*(k-b)+at(i-sign(q), j-s)*b)/k)
				}
			}
		}
	}
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func fdivide(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// Flood lets the light that already stands in the cells run on from one to the next, weaker with every step; Thru says how much of it a
// cell hands on. A cell keeps the brightest of what reaches it, so many small flames are one fire and not a sun.
func (f *Field) Flood() {
	w, h, l := f.W, f.H, f.L
	take := func(i, j int, t int32) {
		a, b := l[i*3:i*3+3], l[j*3:j*3+3]
		for k := range a {
			if v := b[k] * t >> 8; v > a[k] {
				a[k] = v
			}
		}
	}
	for range 2 {
		for i := range w * h {
			x, t := i%w, int32(f.Thru[i])
			d := t - (256-t)*t*105>>16 // across the corner
			if x > 0 {
				take(i, i-1, t)
			}
			if i >= w {
				take(i, i-w, t)
				if x > 0 {
					take(i, i-w-1, d)
				}
				if x < w-1 {
					take(i, i-w+1, d)
				}
			}
		}
		for i := w*h - 1; i >= 0; i-- {
			x, t := i%w, int32(f.Thru[i])
			d := t - (256-t)*t*105>>16
			if x < w-1 {
				take(i, i+1, t)
			}
			if i < w*(h-1) {
				take(i, i+w, t)
				if x > 0 {
					take(i, i+w-1, d)
				}
				if x < w-1 {
					take(i, i+w+1, d)
				}
			}
		}
	}
}

// At gives the light at a pixel of the stage, 256: full.
func (f *Field) At(x, y int) (r, g, b int) {
	i, j := min(max((x-f.X)/f.Cell, 0), f.W-1), min(max((y-f.Y)/f.Cell, 0), f.H-1)
	l := f.L[(j*f.W+i)*3:]
	return int(l[0]) >> 3, int(l[1]) >> 3, int(l[2]) >> 3
}

// soften lets neighbours share their light.
func (f *Field) soften() {
	w, h := f.W, f.H
	for y := range h {
		for x := range w {
			a, b := max(x-1, 0), min(x+1, w-1)
			for k := range 3 {
				f.tmp[(y*w+x)*3+k] = (f.L[(y*w+a)*3+k] + 2*f.L[(y*w+x)*3+k] + f.L[(y*w+b)*3+k]) >> 2
			}
		}
	}
	for y := range h {
		a, b := max(y-1, 0), min(y+1, h-1)
		for i := range w * 3 {
			f.L[y*w*3+i] = (f.tmp[a*w*3+i] + 2*f.tmp[y*w*3+i] + f.tmp[b*w*3+i]) >> 2
		}
	}
}

// Pour gives the light of a field to the stage.
func (s *Stage) Pour(f *Field) {
	f.soften()
	s.lit = true
	w, h, n := s.C.W, s.C.H, 2*f.Cell
	Bands(0, h, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			qy := min(max(2*(y-f.Y)+1-f.Cell, 0), (f.H-1)*n-1)
			j, v := qy/n, int32(qy%n)
			a, b := f.L[j*f.W*3:(j+1)*f.W*3], f.L[(j+1)*f.W*3:(j+2)*f.W*3]
			out := s.lamp[y*w*3 : (y+1)*w*3]
			for x := range w {
				qx := min(max(2*(x-f.X)+1-f.Cell, 0), (f.W-1)*n-1)
				i, u, m := qx/n*3, int32(qx%n), int32(n)
				for k := range 3 {
					t := (a[i+k]*(m-u)+a[i+3+k]*u)*(m-v) + (b[i+k]*(m-u)+b[i+3+k]*u)*v
					out[x*3+k] = uint16(min(int32(out[x*3+k])+t/(m*m), 40000))
				}
			}
		}
	})
}
