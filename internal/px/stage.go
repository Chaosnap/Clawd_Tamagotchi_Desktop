package px

// Stage turns the plain picture of a place into a lit one. Every pixel knows the row of the ground on which the thing stands that it
// shows, so light is worked out by the place in the world and not on the screen: lamps light what is near them, things throw shadows
// away from every lamp, on the ground and on the wall behind them, whoever stands before a fire is dark, water mirrors its banks.
// Then come rays, glow, colours of the hour and a soft picture where the eye does not look. All in whole numbers, no graphics card.
type Stage struct {
	C      *Canvas
	Wet    []uint8 // water that mirrors
	Amb    [3]int  // light from everywhere, 256: colours as they are
	Sun    [3]int  // light that throws shadows
	Zoom   int     // 16: a pixel of the pictures is a pixel of the stage, 32: 2 x 2 of them
	Flat   int     // how much the ground is foreshortened, 16: not at all
	Before int     // a lamp so many pixels before a thing lights its front fully
	shade  []uint8 // shadow of the sun, 0..255
	lamp   []uint16
	lit    bool
	mask   []uint8 // shadow of one lamp on the ground
	wmask  []uint8 // ... and on the wall
	tmp    []uint8
	bw, bh int
	glow   []int32
	glow2  []int32
	soft   []int32
	edge   []uint16
	lut    [3][256]uint8
	spans  map[*Pic][]span
	beam   []int
}

type span struct{ a, b int16 } // the left and the right end of a row, from the anchor; a > b: empty

// Lamp is a light at a place: X, Y its foot on the ground, H its height above it.
type Lamp struct {
	X, Y, H int
	R       int // how far it reaches
	Col     uint32
	A       int // strength, 256: full
	Cast    bool
	Wall    int    // row where the wall behind it stands, 0: there is none
	Box     [4]int // x0, y0, x1, y1 of the room that it can light, all 0: no limit
}

// Caster is something that stands in the light.
type Caster struct {
	P     *Pic
	X, Y  int
	Flip  bool
	Lift  int
	Deep  int // how thick it is, back to front
	Fresh bool
}

// NewStage makes one of w x h pixels.
func NewStage(w, h int) *Stage {
	n := w * h
	s := &Stage{Zoom: 16, Flat: 27, Before: 14, C: NewCanvas(w, h), Wet: make([]uint8, n), shade: make([]uint8, n), lamp: make([]uint16, n*3), mask: make([]uint8, n), wmask: make([]uint8, n), tmp: make([]uint8, n), edge: make([]uint16, n), spans: map[*Pic][]span{}}
	s.C.Z = make([]int16, n)
	s.bw, s.bh = w/2, h/2
	s.glow, s.glow2, s.soft = make([]int32, s.bw*s.bh*3), make([]int32, s.bw*s.bh*3), make([]int32, s.bw*s.bh*3)
	for y := range h {
		for x := range w {
			u, v := (x*2-w)*256/w, (y*2-h)*256/h
			d := (u*u + v*v) >> 8 // 0 in the middle, 512 in the corners
			s.edge[y*w+x] = uint16(256 - max(0, d-150)*70/362)
		}
	}
	s.Grade(0, [3]int{}, [3]int{256, 256, 256})
	return s
}

// Begin forgets the last picture. The rows of the ground are set as if there was nothing but ground.
func (s *Stage) Begin() {
	clear(s.shade)
	clear(s.Wet)
	if s.lit {
		clear(s.lamp)
		s.lit = false
	}
	for y := range s.C.H {
		z := s.C.Z[y*s.C.W : (y+1)*s.C.W]
		for i := range z {
			z[i] = int16(y)
		}
	}
	s.C.Base = 0
}

// profile gives the ends of the rows of a picture, from the foot up.
func (s *Stage) profile(p *Pic, fresh bool) []span {
	if l, ok := s.spans[p]; ok && !fresh {
		return l
	}
	n := min(p.AY, p.H)
	l := make([]span, max(n, 0))
	for h := range l {
		row := p.P[(p.AY-1-h)*p.Stride:]
		q := span{1, 0}
		for x := range p.W {
			if row[x] != 0 {
				q.a = int16(x - p.AX)
				break
			}
		}
		for x := p.W - 1; x >= 0; x-- {
			if row[x] != 0 {
				q.b = int16(x - p.AX)
				break
			}
		}
		l[h] = q
	}
	if !fresh {
		s.spans[p] = l
	}
	return l
}

// Forget drops what is remembered about pictures; call it when many new ones were made.
func (s *Stage) Forget() { s.spans = map[*Pic][]span{} }

// SunShadow lays the outline of a picture on the ground: every row of it is moved by skew/256 to the left and by flat/256 back for each
// pixel of its height.
func (s *Stage) SunShadow(k Caster, skew, flat int) {
	p, w, zm := k.P, s.C.W, s.Zoom
	ph, pw := p.H*zm>>4, p.W*zm>>4
	ay, ax := p.AY*zm>>4, p.AX*zm>>4
	lift := k.Lift * zm >> 4
	n := ay * flat >> 8
	for j := -1; j <= n; j++ {
		up := max(0, j) * 256 / flat
		sy := ay - 1 - up
		y := k.Y - j - lift*flat>>8
		if sy < 0 || sy >= ph || y < 0 || y >= s.C.H {
			continue
		}
		q := min(sy*16/zm, p.H-1)
		row := p.P[q*p.Stride : q*p.Stride+p.W]
		x0 := k.X - ax - (up+lift)*skew>>8 + 1
		if k.Flip {
			x0 = k.X - (pw - 1 - ax) - (up+lift)*skew>>8 + 1
		}
		for i := max(0, -x0); i < pw && x0+i < w; i++ {
			q := min(i*16/zm, p.W-1)
			if k.Flip {
				q = p.W - 1 - q
			}
			if row[q] != 0 {
				s.shade[y*w+x0+i] = 255
			}
		}
	}
}

// Shade darkens a flat ellipse as if something stood above it, a: 0..255.
func (s *Stage) Shade(x, y, rx, ry, a int) {
	for j := max(0, y-ry); j <= min(s.C.H-1, y+ry); j++ {
		for i := max(0, x-rx); i <= min(s.C.W-1, x+rx); i++ {
			if d := (i-x)*(i-x)*256/(rx*rx+rx) + (j-y)*(j-y)*256/(ry*ry+ry); d < 256 {
				q := &s.shade[j*s.C.W+i]
				*q = uint8(max(int(*q), a*min(256, (256-d)*2)>>8))
			}
		}
	}
}

// Dim takes a part of the sun away from a rectangle, a: 0..255.
func (s *Stage) Dim(x, y, w, h, a int) {
	for j := y; j < min(y+h, s.C.H); j++ {
		row := s.shade[j*s.C.W+x : j*s.C.W+min(x+w, s.C.W)]
		for i := range row {
			row[i] = max(row[i], uint8(a))
		}
	}
}

// soften blurs a part of a mask by one pixel to every side.
func (s *Stage) soften(m []uint8, x0, y0, x1, y1 int) {
	w := s.C.W
	for y := y0; y < y1; y++ {
		r, t := m[y*w+x0:y*w+x1], s.tmp[y*w+x0:y*w+x1]
		n := len(r)
		if n < 3 {
			copy(t, r)
			continue
		}
		t[0], t[n-1] = r[0], r[n-1]
		for i := 1; i < n-1; i++ {
			t[i] = uint8((int(r[i-1]) + 2*int(r[i]) + int(r[i+1])) >> 2)
		}
	}
	for y := y0; y < y1; y++ {
		a, b := max(y-1, y0), min(y+1, y1-1)
		r, u, v, q := m[y*w+x0:y*w+x1], s.tmp[a*w+x0:a*w+x1], s.tmp[y*w+x0:y*w+x1], s.tmp[b*w+x0:b*w+x1]
		for i := range r {
			r[i] = uint8((int(u[i]) + 2*int(v[i]) + int(q[i])) >> 2)
		}
	}
}

// Shine adds a lamp. The things in l throw shadows if the lamp does.
func (s *Stage) Shine(q Lamp, l []Caster) {
	w, h := s.C.W, s.C.H
	r := q.R
	if q.Box[2] == 0 {
		q.Box = [4]int{0, 0, w, h}
	}
	x0, x1 := max(0, q.X-r, q.Box[0]), min(w, q.X+r+1, q.Box[2])
	y0, y1 := max(0, q.Y-q.H-r, q.Box[1]), min(h, q.Y+r*16/s.Flat+2, q.Box[3])
	if x0 >= x1 || y0 >= y1 || q.A <= 0 {
		return
	}
	s.lit = true
	if q.Cast {
		for y := y0; y < y1; y++ {
			clear(s.mask[y*w+x0 : y*w+x1])
			if q.Wall > 0 {
				clear(s.wmask[y*w+x0 : y*w+x1])
			}
		}
		for i := range l {
			if k := &l[i]; abs(k.X-q.X) < r+40 && abs(k.Y-q.Y) < r && k.Y > y0 && k.Y < y1+30 {
				s.throw(&q, k, x0, y0, x1, y1)
			}
		}
		s.soften(s.mask, x0, y0, x1, y1)
		if q.Wall > 0 {
			s.soften(s.wmask, x0, y0, x1, y1)
		}
	}
	cr, cg, cb := int(q.Col&255)*q.A>>8, int(q.Col>>8&255)*q.A>>8, int(q.Col>>16&255)*q.A>>8
	r2 := r * r
	near := max(1, s.Before*s.Zoom>>4) // a lamp that much before a thing lights it fully
	for y := y0; y < y1; y++ {
		z := s.C.Z[y*w+x0 : y*w+x1]
		out := s.lamp[(y*w+x0)*3 : (y*w+x1)*3]
		for i := range z {
			b := int(z[i])
			dx, dy, dz := x0+i-q.X, (b-q.Y)*s.Flat>>4, b-y-q.H
			d := dx*dx + dy*dy + dz*dz
			if d >= r2 {
				continue
			}
			f := 256 - d<<8/r2
			f = f * f >> 8
			if b != y { // it stands: we see its front, which is dark if the lamp is behind it
				f = f * min(max(180+(q.Y-b)*120/near, 70), 256) >> 8
			}
			if q.Cast {
				g := b
				if b != y {
					if g = b + 2; q.Y < b {
						g = b - 7*s.Zoom>>4 - 2 // behind its own foot
					}
				}
				if b != y && b == q.Wall {
					f = f * (256 - int(s.wmask[y*w+x0+i])*200>>8) >> 8
				} else if g >= y0 && g < y1 {
					f = f * (256 - int(s.mask[g*w+x0+i])*215>>8) >> 8
				}
			}
			o := out[i*3 : i*3+3]
			o[0] += uint16(cr * f >> 8)
			o[1] += uint16(cg * f >> 8)
			o[2] += uint16(cb * f >> 8)
		}
	}
}

// throw draws the shadow of a thing that stands in the light of a lamp: slices of it, moved and widened away from the lamp.
func (s *Stage) throw(q *Lamp, k *Caster, x0, y0, x1, y1 int) {
	w, zm := s.C.W, s.Zoom
	sp := s.profile(k.P, k.Fresh)
	deep := max(k.Deep, 2) * zm >> 4
	cy := k.Y - deep/2
	if abs(k.X-q.X) < 5*zm>>4 && abs(cy-q.Y) < 4*zm>>4+deep/2+2 { // the lamp hangs on it
		return
	}
	fill := func(m []uint8, y, a, b int) {
		if y < y0 || y >= y1 {
			return
		}
		a, b = max(a, x0), min(b, x1-1)
		if a <= b {
			row := m[y*w+a : y*w+b+1]
			for i := range row {
				row[i] = 255
			}
		}
	}
	for h := 0; h < len(sp); h += 2 {
		a, b := int(sp[h].a), int(sp[h].b)
		if a > b {
			continue
		}
		if k.Flip {
			a, b = -b, -a
		}
		a, b = a*zm>>4, (b+1)*zm>>4-1
		hh := (h + k.Lift) * zm >> 4
		// on the ground
		if hh < q.H*9/10 {
			t := q.H * 256 / (q.H - hh) // 256: at its foot
			if t < 5*256 {
				xa, xb := q.X+(k.X+a-q.X)*t>>8, q.X+(k.X+b-q.X)*t>>8
				yc, dd := q.Y+(cy-q.Y)*t>>8, max(1, deep*t>>9)
				for j := -dd; j <= dd; j++ {
					in := (xb - xa) * j * j / (dd*dd*3 + 1) / 2
					fill(s.mask, yc+j, xa+in, xb-in)
				}
			}
		}
		// on the wall
		if q.Wall > 0 && q.Y > k.Y+1 && k.Y > q.Wall+1 {
			t := (q.Y - q.Wall) * 256 / (q.Y - k.Y)
			if t < 4*256 {
				xa, xb := q.X+(k.X+a-q.X)*t>>8, q.X+(k.X+b-q.X)*t>>8
				z0, z1 := q.H+(hh-q.H)*t>>8, q.H+(hh+2*zm>>4-q.H)*t>>8
				for z := z0; z <= z1; z++ {
					fill(s.wmask, q.Wall-z, xa, xb)
				}
			}
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// knee keeps many lamps from burning everything white.
func knee(l int) int {
	if l > 240 {
		return 240 + (l-240)*3>>3
	}
	return l
}

// Light lets everything fall on the picture: from everywhere, from the sun and from the lamps. What is brighter than the screen can
// show goes into the glow.
func (s *Stage) Light() {
	c := s.C
	w := c.W
	s.soften(s.shade, 0, 0, w, c.H)
	clear(s.glow)
	for y := range c.H {
		row, z, sh := c.P[y*w:(y+1)*w], c.Z[y*w:(y+1)*w], s.shade[y*w:(y+1)*w]
		gl := s.glow[y>>1*s.bw*3:]
		for x, p := range row {
			e := int(p >> 24)
			r, g, b := int(p&255), int(p>>8&255), int(p>>16&255)
			if e == 254 { // the sky: neither lit nor glowing
				continue
			}
			if e == 255 {
				q := gl[x>>1*3 : x>>1*3+3]
				q[0] += int32(r * 3 >> 2)
				q[1] += int32(g * 3 >> 2)
				q[2] += int32(b * 3 >> 2)
				continue
			}
			k := int(sh[x])
			if f := int(z[x]); f != y { // a standing thing is in the shadow if the ground before it is
				k = 0
				if f += 2; f >= 0 && f < c.H {
					k = int(s.shade[f*w+x]) * 3 >> 2
				}
			}
			k = 256 - k
			lr, lg, lb := s.Amb[0]+s.Sun[0]*k>>8, s.Amb[1]+s.Sun[1]*k>>8, s.Amb[2]+s.Sun[2]*k>>8
			if s.lit {
				l := s.lamp[(y*w+x)*3 : (y*w+x)*3+3]
				lr, lg, lb = lr+int(l[0])*5>>2, lg+int(l[1])*5>>2, lb+int(l[2])*5>>2
			}
			if e > 0 {
				lr, lg, lb = max(lr, e), max(lg, e), max(lb, e)
			}
			lr, lg, lb = knee(lr), knee(lg), knee(lb)
			r, g, b = r*lr>>8, g*lg>>8, b*lb>>8
			if r|g|b > 255 {
				q := gl[x>>1*3 : x>>1*3+3]
				q[0] += int32(max(0, r-240) >> 1)
				q[1] += int32(max(0, g-240) >> 1)
				q[2] += int32(max(0, b-240) >> 1)
				r, g, b = min(r, 255), min(g, 255), min(b, 255)
			}
			row[x] = uint32(r) | uint32(g)<<8 | uint32(b)<<16
		}
	}
}

// Mirror lets water show what stands on its bank, upside down and moved by the waves; sky is the
// colour from above, tone how much of it the water takes.
func (s *Stage) Mirror(t int, sky uint32, tone, amount int) {
	c := s.C
	w := c.W
	for x := range w {
		edge := -1
		for y := range c.H {
			i := y*w + x
			if s.Wet[i] == 0 || int(c.Z[i]) != y {
				edge = y
				continue
			}
			p := c.P[i] & 0xFFFFFF
			d := y - edge
			if edge >= 0 && d < 70 {
				sx := x + Sin(y*9+t*2)*min(d, 12)>>17
				if sy := edge - d - 3; sy >= 0 && sx >= 0 && sx < w {
					f := int(c.Z[sy*w+sx])
					if j := (2*f-y)*w + sx; f != sy && abs(f-edge) < 26 && 2*f-y >= 0 && 2*f-y < c.H && int(c.Z[j]) == f {
						c.P[i] = Mix(p, c.P[j]&0xFFFFFF, amount*(80-d)/80)
						continue
					}
				}
			}
			c.P[i] = Mix(p, sky, tone)
		}
	}
}

// Rays are beams that fall slanting through the picture; slope in 1/256, col their light, a: 0..256.
func (s *Stage) Rays(ox, t, slope int, col uint32, a int) {
	c := s.C
	r, g, b := int(col&255)*a>>8, int(col>>8&255)*a>>8, int(col>>16&255)*a>>8
	n := c.W + c.H*slope>>8 + 2
	if len(s.beam) < n {
		s.beam = make([]int, n)
	}
	for i := range n {
		u := (i + ox) * 256
		s.beam[i] = min(max(wave(u/40, 77+t/1800)+wave(u/13, 5)/2-190+wave(t/2+u/200, 9)/3, 0)*3, 256)
	}
	for y := range c.H {
		fade := 256 - y*200/c.H
		row, l := c.P[y*c.W:(y+1)*c.W], s.beam[y*slope>>8:]
		for x, p := range row {
			n := l[x] * fade >> 8
			if n > 0 {
				row[x] = min(255, p&255+uint32(r*n>>8)) | min(255, p>>8&255+uint32(g*n>>8))<<8 | min(255, p>>16&255+uint32(b*n>>8))<<16 | p&0xFF000000
			}
		}
	}
}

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

// Beam is the light that falls through a window: a slanting stripe from (x, y), w wide, down to the row end, moved by dx.
func (s *Stage) Beam(x, y, w, end, dx int, col uint32, a int) {
	c := s.C
	if end <= y {
		return
	}
	for j := max(0, y); j < min(c.H, end); j++ {
		k := j - y
		xa := x + dx*k/(end-y)
		f := a * (256 - k*110/(end-y)) >> 8
		for i := max(0, xa); i < min(c.W, xa+w); i++ {
			e := min(i-xa, xa+w-1-i)
			q := f
			if e < 4 {
				q = f * (e + 1) / 5
			}
			p := c.P[j*c.W+i]
			c.P[j*c.W+i] = min(255, p&255+(col&255)*uint32(q)>>8) | min(255, p>>8&255+(col>>8&255)*uint32(q)>>8)<<8 | min(255, p>>16&255+(col>>16&255)*uint32(q)>>8)<<16 | p&0xFF000000
		}
	}
}

func (s *Stage) box(a, b []int32, r int, down bool) {
	w, h := s.bw, s.bh
	n, m, step, line := w, h, 3, w*3
	if down {
		n, m, step, line = h, w, w*3, 3
	}
	d := int32(2*r + 1)
	for j := range m {
		for ch := range 3 {
			o := j*line + ch
			sum := a[o] * int32(r+1)
			for i := 1; i <= r; i++ {
				sum += a[o+min(i, n-1)*step]
			}
			for i := range n {
				b[o+i*step] = sum / d
				sum += a[o+min(i+r+1, n-1)*step] - a[o+max(i-r, 0)*step]
			}
		}
	}
}

// Grade chooses the colours of the hour: con adds contrast (0..256), dark is mixed into the shadows, light multiplies the bright parts.
func (s *Stage) Grade(con int, dark, light [3]int) {
	for k := range 3 {
		for v := range 256 {
			q := v * v * (765 - 2*v) / 65025 // a soft S
			o := v + (q-v)*con>>8
			o = o * light[k] >> 8
			o += dark[k] * (255 - min(o, 255)) / 255
			s.lut[k][v] = uint8(min(max(o, 0), 255))
		}
	}
}

// Finish adds the glow, sets the colours and paints the picture twice as large. Rows far from focus are out of focus; near and far tell
// how many rows below and above it stay sharp, blur: 0..256.
func (s *Stage) Finish(dst *Canvas, bloom, focus, near, far, blur int) {
	c := s.C
	w, h := c.W, c.H
	if bloom > 0 {
		for range 2 {
			s.box(s.glow, s.glow2, 4, false)
			s.box(s.glow2, s.glow, 3, true)
		}
	}
	for y := range h {
		row, ed := c.P[y*w:(y+1)*w], s.edge[y*w:(y+1)*w]
		gl := s.glow[y>>1*s.bw*3:]
		for x, p := range row {
			r, g, b := int(p&255), int(p>>8&255), int(p>>16&255)
			if bloom > 0 {
				q := gl[x>>1*3 : x>>1*3+3]
				r, g, b = r+int(q[0])*bloom>>8, g+int(q[1])*bloom>>8, b+int(q[2])*bloom>>8
			}
			e := int(ed[x])
			row[x] = uint32(s.lut[0][min(r, 255)])*uint32(e)>>8 | uint32(s.lut[1][min(g, 255)])*uint32(e)>>8<<8 | uint32(s.lut[2][min(b, 255)])*uint32(e)>>8<<16
		}
	}
	any := blur > 0
	if any { // a small soft copy
		for y := range s.bh {
			for x := range s.bw {
				a, b, d, e := c.P[y*2*w+x*2], c.P[y*2*w+x*2+1], c.P[(y*2+1)*w+x*2], c.P[(y*2+1)*w+x*2+1]
				q := s.glow2[(y*s.bw+x)*3 : (y*s.bw+x)*3+3]
				q[0] = int32(a&255+b&255+d&255+e&255) * 4
				q[1] = int32(a>>8&255+b>>8&255+d>>8&255+e>>8&255) * 4
				q[2] = int32(a>>16&255+b>>16&255+d>>16&255+e>>16&255) * 4
			}
		}
		s.box(s.glow2, s.soft, 1, false)
		s.box(s.soft, s.glow2, 1, true)
		s.box(s.glow2, s.soft, 1, false)
		s.box(s.soft, s.glow2, 1, true)
	}
	W := w * 2
	for y := range h * 2 {
		out := dst.P[y*W : (y+1)*W]
		a := 0
		if any {
			d := max((focus-far)-y/2, y/2-(focus+near))
			a = min(max(d*7, 0), 256) * blur >> 8
		}
		if a == 0 {
			if y&1 == 1 {
				if out0 := dst.P[(y-1)*W : y*W]; true {
					d := 0
					if any {
						d = max((focus-far)-(y-1)/2, (y-1)/2-(focus+near))
					}
					if d <= 0 {
						copy(out, out0)
						continue
					}
				}
			}
			for x, p := range c.P[y/2*w : (y/2+1)*w] {
				out[x*2], out[x*2+1] = p, p
			}
			continue
		}
		// between four points of the soft copy
		fy := y*2 - 3
		j := min(max(fy>>3, 0), s.bh-2)
		v := int32(min(max(fy-j<<3, 0), 8))
		u0, u1 := s.glow2[j*s.bw*3:(j+1)*s.bw*3], s.glow2[(j+1)*s.bw*3:(j+2)*s.bw*3]
		src := c.P[y/2*w : (y/2+1)*w]
		for x := range out {
			fx := x*2 - 3
			i := min(max(fx>>3, 0), s.bw-2)
			u := int32(min(max(fx-i<<3, 0), 8))
			var q uint32
			for k := range 3 {
				t0 := u0[i*3+k]*(8-u) + u0[i*3+3+k]*u
				t1 := u1[i*3+k]*(8-u) + u1[i*3+3+k]*u
				q |= uint32(min((t0*(8-v)+t1*v)>>10, 255)) << (8 * k)
			}
			out[x] = Mix(src[x>>1], q, a)
		}
	}
}
