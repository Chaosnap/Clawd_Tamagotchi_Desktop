package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Sunlight in the air, out of doors. In the open there is only a breath of it, on the side from which a low sun comes. In a wood it is
// something: under the crowns it is shady, and through the gaps between them light falls on the ground in a few places, each of them as
// wide as its gap, each with a little lit mist above it, and with a passing cloud they fade one after the other. Whoever walks into
// such a place stands in the light.

// gap is a hole in the roof of a wood: where the light lies that comes through it, and how wide it is.
type gap struct{ x, y, r int }

// canopy is the roof of a wood.
type canopy struct {
	w, h int
	a    []uint8 // how thick it is above every 16 pixels of the ground
	gaps []gap
}

// roof gives the crowns of a place; they are looked at once.
func (p *Place) roof() *canopy {
	if p.crowns != nil || p.G == nil {
		return p.crowns
	}
	g := p.G
	q := &canopy{w: g.W/2 + 2, h: g.H/2 + 2}
	q.a = make([]uint8, q.w*q.h)
	p.crowns = q
	for j := range q.h {
		for i := range q.w {
			n := 0
			for y := j*2 - 4; y <= j*2+4; y++ {
				for x := i*2 - 4; x <= i*2+4; x++ {
					n += b2i(x >= 0 && y >= 0 && x < g.W && y < g.H && g.At(x, y) == forest)
				}
			}
			q.a[j*q.w+i] = uint8(clamp((n-24)*5, 0, 255)) // nothing yet at the edge of the wood
		}
	}
	var trees []*Thing
	for _, t := range p.Things {
		if t.S.F[0].H > 24 && q.at(t.X, t.Y) > 0 {
			trees = append(trees, t)
		}
	}
	const wide, high = 92, 66
	for j := range g.H*T8/high + 1 {
		for i := range g.W*T8/wide + 1 {
			best, at := 0, gap{}
			for k := range 12 { // the place with the most room round it
				h := hash(i*13+k, j, 401)
				x, y := i*wide+h%wide, j*high+h>>8%high
				if q.at(x, y) < 170 {
					continue
				}
				room := 60
				for _, t := range trees {
					if f := t.S.F[0]; abs(t.X-x) < 100 && abs(t.Y-y) < 130 {
						dx := max(abs(t.X-x)-f.W/2, 0)
						dy := max(y+3-t.Y, t.Y-f.AY-y, 0) * 3 / 2 // behind a crown nobody sees it
						room = min(room, max(dx, dy))
					}
				}
				if room > best {
					best, at = room, gap{x, y, clamp(13+room/2, 15, 27)}
				}
			}
			if best > 5 {
				q.gaps = append(q.gaps, at)
			}
		}
	}
	return q
}

// at tells how thick the roof is above a point of the ground, 0..255.
func (q *canopy) at(x, y int) int {
	x, y = clamp(x, 0, q.w*16-17), clamp(y, 0, q.h*16-17)
	i, j, u, v := x>>4, y>>4, x&15, y&15
	a, b := q.a[j*q.w+i:], q.a[(j+1)*q.w+i:]
	return ((int(a[0])*(16-u)+int(a[1])*u)*(16-v) + (int(b[0])*(16-u)+int(b[1])*u)*v) >> 8
}

// sunCol is the colour of the light that comes straight from the sun.
func (v *View) sunCol() uint32 {
	h := &v.Hour
	return px.RGB(min(255, h.sun[0]*2), min(255, h.sun[1]*2), min(255, h.sun[2]*2))
}

// wood lays the shade of the crowns on the ground and lets light through their gaps.
func (v *View) wood(p *Place, s *Scene, skew, flat int) {
	if v.sunlit < 40 || s.Season == 3 || p.G == nil {
		return
	}
	q, st := p.roof(), v.S
	type pool struct{ x, y, r, a, seed int } // on the screen
	var l []pool
	for i, k := range q.gaps {
		x, y := v.SX(k.x), v.SY(k.y)
		if x < -90 || x > ViewW+90 || y < -40 || y > ViewH+110 {
			continue
		}
		breath := 150 + noise(v.T/3, i*777, 256, 402)*106>>8 + px.Sin(v.T/4+i*50)>>9
		l = append(l, pool{x, y, v.Len(k.r), breath * v.sunlit >> 8, i})
	}
	for y := 0; y < ViewH; y += 4 {
		for x := 0; x < ViewW; x += 4 {
			n := q.at(v.Point(2*x, 2*y))
			if n == 0 {
				continue
			}
			for _, k := range l {
				dx, dy := x+2-k.x, (y+2-k.y)*27/16
				if d := (dx*dx + dy*dy) * 160 / (k.r * k.r); d < 256 {
					n = n * d >> 8
				}
			}
			st.Dim(x, y, 4, 4, n*150>>8*v.sunlit>>8)
		}
	}
	if !v.Fancy {
		return
	}
	col := v.sunCol()
	skew = clamp(skew, -150, 150)
	for _, k := range l {
		v.lamps = append(v.lamps, px.Lamp{X: k.x, Y: k.y, H: k.r / 2, R: k.r * 9 / 4, Col: col, A: k.a * 170 >> 8, Sky: true})
		v.later = append(v.later, func() {
			long, wide, base := v.Len(74)+k.r, k.r*3/2, k.y+2
			st.Shaft(k.x+long*skew>>8-wide/3, k.y-long*(256-flat)>>8, wide*2/3, 0, k.x-wide/2, k.y+k.r/3, wide, k.a*88>>8, col, v.T+k.seed*999, base)
			for j := range 6 { // what floats in it is seen for a moment
				h := hash(j, k.seed, 403)
				up := 6 + (h>>4+v.T/(5+j&1))%60
				x := 2*k.x + v.Len(up)*skew>>7 + px.Sin(v.T/3+h)*k.r*3/2>>14 + h>>9&1
				y := 2*k.y - v.Len(up)*(256-flat)>>7
				if a := px.Sin(v.T*(2+j&1)/2+h) >> 6; a > 0 {
					st.Spark(x, y, 1+h>>10&1, 1+h>>10&1, col, a*(66-up)/66*k.a>>8, 0, base)
				}
			}
		})
	}
}

// lowSun is the breath of light on the side from which a low sun comes; mist makes more of it.
func (v *View) lowSun(p *Place, s *Scene) {
	low := clamp((abs(v.Min-750)-150)*2, 0, 256)
	a := (40 + min(s.Now.Fog+s.Now.Wet/4, 200)/5) * low >> 8 * v.sunlit >> 8
	if p.Side() != nil || a < 3 {
		return
	}
	t := v.T
	v.S.Veil(func(x, y int) int {
		d := x
		if v.S.Side > 0 {
			d = ViewW - x
		}
		k := max(256-(d*210+y*150)/250, 0)
		u, w := v.Point(2*x, 2*y)
		n := noise(u+t/16, w*3/2, 110, 71)*3/4 + noise(u-t/24, w*2, 47, 72)/4
		return a * k >> 8 * k >> 8 * (70 + clamp((n-70)*2, 0, 186)) >> 8
	}, v.sunCol(), false)
}

// glints lays the gold of a low sun on open water: short lines that come and go. They belong to the water and not to the screen.
func (v *View) glints() {
	st, sun := v.S, v.Hour.sun
	low := max(256-abs(v.Min-1082)*256/80, 256-abs(v.Min-392)*256/64)
	low = low * clamp((sun[0]-sun[2])*256/110, 0, 256) >> 8
	if low < 8 {
		return
	}
	const wide = 14 // each row of the water has one line in so many pixels, or none
	col := px.Mix(v.Hour.low, px.RGB(255, 236, 190), 70)
	vw, vh := v.span()
	x0, y0, thick := v.X>>4, v.Y>>4, 2*v.Len(1)
	for y := y0; y <= y0+vh; y++ {
		Y := v.SY(y)
		if Y < 0 || Y >= ViewH {
			continue
		}
		for c := fdiv(x0, wide) - 1; c <= fdiv(x0+vw, wide); c++ {
			u := v.T + hash(c, y, 421)&255
			h := hash(c, y, 422+u>>7)
			if h%1000 > 12+low*78>>8 {
				continue
			}
			k := hash(h, c, 423)
			x, n, a := c*wide+k%wide+u&127>>5, 3+k>>4%7, (84+k>>7%132)*px.Sin(u&127)>>14
			for i := range n {
				X := v.SX(x + i)
				if X < 0 || X >= ViewW || st.Wet[Y*ViewW+X] != 255 || int(st.C.Z[Y*ViewW+X]) != Y {
					continue
				}
				b := a
				if i == 0 || i == n-1 {
					b = a >> 1
				}
				st.Spark(2*X, 2*Y, thick, thick, col, b, b>>3, Y)
			}
		}
	}
}
