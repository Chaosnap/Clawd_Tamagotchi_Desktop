package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Spot is a sight that is seen from the side: a strip of ground before a wide landscape. He walks along it, sits down and looks.
type Spot struct {
	Kind string // lake sea peak glade spring camp die
	Line int    // row where the ground begins
	Deep int    // rows of ground
	Cut  *cut   // water that is cut open below the bank
	pic  *px.Pic
}

// ---- landscape: sky, hills and water behind everything, painted in fine pixels and a little out of focus

// landscape paints the background; line is the row of the place where the ground begins.
func (v *View) landscape(s *Scene, kind string, line int) {
	if v.far == nil {
		v.far = px.NewCanvas(ViewW, ViewH)
		v.soft = make([]uint32, ViewW*ViewH)
	}
	c, h := v.far, &v.Hour
	horizon := v.SY(line)
	base := clamp(horizon, 40, ViewH+40)
	off := v.X * v.Zoom >> 8
	if horizon < -40 { // deep under water nothing of it can be seen
		z := v.C.Z
		for i := range z {
			z[i] = int16(i / ViewW)
		}
		return
	}
	v.sky(c, h, s, off, base)
	switch kind {
	case "sea":
		v.farSea(c, h, s, off, base-26)
	case "lake":
		v.ridge(c, h, s, off/8, base-52, 22, 110, 1, 150, px.Pine[2], false)
		v.ridge(c, h, s, off/5, base-38, 12, 70, 2, 90, px.Pine[2], true)
		v.farWater(c, h, s, off, base-26, base+30)
	case "peak":
		v.ridge(c, h, s, off/14, base-34, 40, 90, 3, 170, px.Stone[3], false)
		v.ridge(c, h, s, off/9, base-16, 26, 60, 4, 110, px.Stone[2], false)
		v.mist(c, h, base-22, 24)
		v.ridge(c, h, s, off/5, base+4, 16, 44, 5, 50, px.Pine[2], true)
	case "glade", "camp":
		v.ridge(c, h, s, off/8, base-70, 14, 50, 6, 150, px.Pine[2], true)
		v.ridge(c, h, s, off/5, base-46, 14, 40, 7, 90, px.Pine[2], true)
		v.trunks(c, h, off/3, base)
	case "spring":
		v.ridge(c, h, s, off/9, base-56, 34, 80, 8, 150, px.Stone[3], false)
		v.ridge(c, h, s, off/5, base-24, 14, 50, 9, 80, px.Pine[2], true)
	case "die":
		v.circuits(c, off, base)
	case "river": // the other bank, and the river before it
		v.ridge(c, h, s, off/8, base-62, 16, 60, 6, 150, px.Pine[2], true)
		v.ridge(c, h, s, off/5, base-34, 14, 44, 7, 80, px.Pine[2], true)
		v.farWater(c, h, s, off, base-14, base+34)
	case "pond":
		v.ridge(c, h, s, off/9, base-48, 24, 120, 10, 160, px.Pine[3], false)
		v.ridge(c, h, s, off/6, base-30, 12, 80, 11, 100, px.Grass[3], false)
		v.ridge(c, h, s, off/4, base-18, 9, 38, 12, 40, px.Pine[2], true)
		v.farWater(c, h, s, off, base-12, base+34)
	case "town":
		v.ridge(c, h, s, off/9, base-46, 20, 120, 10, 160, px.Pine[3], false)
		v.ridge(c, h, s, off/6, base-26, 10, 50, 12, 90, px.Pine[2], true)
		v.roofs(c, h, off/4, base-12)
		v.farWater(c, h, s, off, base-12, base+34)
	case "fair":
		v.ridge(c, h, s, off/9, base-48, 22, 120, 10, 160, px.Pine[3], false)
		v.ridge(c, h, s, off/6, base-26, 10, 50, 12, 90, px.Pine[2], true)
		v.roofs(c, h, off/3, base+1)
	case "fall":
		v.ridge(c, h, s, off/9, base-34, 60, 64, 8, 140, px.Stone[3], false)
		v.ridge(c, h, s, off/5, base-16, 34, 34, 9, 60, px.Stone[2], false)
		v.farWater(c, h, s, off, base-10, base+34)
	case "hot":
		v.ridge(c, h, s, off/9, base-50, 34, 80, 8, 150, px.Stone[3], false)
		v.ridge(c, h, s, off/5, base-20, 14, 50, 9, 80, px.Pine[2], true)
		v.farWater(c, h, s, off, base-10, base+34)
	case "ice":
		v.ridge(c, h, s, off/8, base-46, 22, 110, 1, 150, px.Pine[2], false)
		v.ridge(c, h, s, off/5, base-22, 12, 70, 2, 90, px.Pine[2], true)
		air := h.distance()
		for y := max(0, base-14); y < min(ViewH, base+4); y++ {
			q := px.Mix(h.under(px.Pal[px.Grey[7-b2i((y-base)/3&1 == 0)]]), air, clamp(120-(y-base+14)*7, 0, 120))&0xFFFFFF | unlit
			for x := range ViewW {
				c.P[y*ViewW+x] = q
			}
		}
	default: // meadows and hills round his house
		v.ridge(c, h, s, off/9, base-44, 24, 120, 10, 160, px.Pine[3], false)
		v.ridge(c, h, s, off/6, base-26, 14, 90, 11, 100, px.Grass[3], false)
		v.ridge(c, h, s, off/4, base-12, 8, 46, 12, 50, px.Pine[2], true)
	}
	// out of focus: a small blur, twice
	n := 1
	if !v.Fancy || kind == "die" {
		n = 0
	}
	for range n {
		blur3(c.P, v.soft)
	}
	copy(v.C.P, c.P)
	z := v.C.Z
	for i := range z {
		z[i] = int16(i / ViewW)
	}
}

// blur3 is a cross-shaped blur over the neighbours.
func blur3(p, t []uint32) {
	copy(t, p)
	for y := 1; y < ViewH-1; y++ {
		for i := y*ViewW + 1; i < (y+1)*ViewW-1; i++ {
			a, b, d, e, m := t[i-1], t[i+1], t[i-ViewW], t[i+ViewW], t[i]
			rb := (a&0xFF00FF + b&0xFF00FF + d&0xFF00FF + e&0xFF00FF + 4*(m&0xFF00FF)) >> 3 & 0xFF00FF
			g := (a&0xFF00 + b&0xFF00 + d&0xFF00 + e&0xFF00 + 4*(m&0xFF00)) >> 3 & 0xFF00
			p[i] = rb | g | m&0xFF000000
		}
	}
}

// distance is the colour of much air: that of the horizon, in the evening more violet than orange.
func (h *hour) distance() uint32 {
	warm := clamp(int(h.low&255)-int(h.low>>16&255), 0, 150)
	return px.Mix(h.low, h.mid, 90+warm*4/5)
}

const unlit = 254 << 24 // a colour that takes no light and does not glow

// ridge paints a row of hills; trees gives it a jagged edge. haze 0..256: how much air is before it.
func (v *View) ridge(c *px.Canvas, h *hour, s *Scene, off, y0, high, wide, seed, haze int, col uint8, trees bool) {
	air := h.distance()
	base := px.Pal[col]
	if s.Season == 3 {
		base = px.Mix(base, px.RGB(226, 234, 242), 150)
	}
	haze = min(haze+s.Now.Fog*3/4+s.Now.Rain/5+s.Now.Snow/3, 250) // the further away, the more air is before it
	a, b := px.Mix(h.under(base), air, haze)&0xFFFFFF|unlit, px.Mix(h.under(px.Mix(base, px.RGB(20, 26, 50), 50)), air, haze)&0xFFFFFF|unlit
	for x := range ViewW {
		u := x + off + seed*1000
		top := y0 - noise(u, seed, wide, 65)*high>>8 - noise(u, seed+9, wide/3+1, 65)*high>>10
		edge := top
		if trees {
			k := mod(u, 9)
			i := fdiv(u, 9)
			t := 5 + hash(i, seed, 66)%9
			edge = top - max(0, t-abs(k-4)*t/4)
		}
		for y := max(0, edge); y < ViewH; y++ {
			q := a
			if y > top+5+noise(u, y, 14, 67)>>4 {
				q = b
			}
			if trees && (y-edge)%4 == 3 && mod(u, 9) != 4 {
				q = b
			}
			c.P[y*ViewW+x] = q
		}
	}
}

// roofs: the houses round the plaza, seen from the pond.
func (v *View) roofs(c *px.Canvas, h *hour, off, base int) {
	air := h.distance()
	far := func(k uint8) uint32 { return px.Mix(h.under(px.Pal[k]), air, 64)&0xFFFFFF | unlit }
	walls := [4]uint32{far(px.Wood[7]), far(px.Sand[4]), far(px.Wood[6]), far(px.Stone[5])}
	tops := [4]uint32{far(px.Red[3]), far(px.Sea[3]), far(px.Orange[2]), far(px.Purple[3])}
	pane := far(px.Blue[3])
	if v.Dark > 90 {
		pane = px.Pal[px.Glow[2]]
	}
	for i := -1; i < 9; i++ {
		q := hash(i, 0, 98)
		x, w, n := i*48+q%14-off, 28+q>>4%10, 14+q>>8%7
		top := base - n - 13
		for y := max(0, top); y < min(base, ViewH); y++ {
			for u := range w {
				a, d := x+u, y-top
				if a < 0 || a >= ViewW {
					continue
				}
				col := walls[q>>2&3]
				if d < 13 {
					if in := (13 - d) * w / 44; u < in || u >= w-in {
						continue
					}
					if col = tops[q>>6&3]; d%4 == 3 {
						col = px.Mix(col&0xFFFFFF, px.RGB(20, 16, 40), 50)&0xFFFFFF | unlit
					}
				} else if d < 15 {
					col = px.Mix(col&0xFFFFFF, px.RGB(20, 16, 40), 70)&0xFFFFFF | unlit
				} else if k := u % 10; k > 2 && k < 7 && d > 16 && d < 21 && u < w-3 {
					col = pane
				}
				c.P[y*ViewW+a] = col
			}
		}
	}
}

func (v *View) mist(c *px.Canvas, h *hour, y0, n int) {
	air := h.low
	for y := y0; y < y0+n; y++ {
		if y < 0 || y >= ViewH {
			continue
		}
		a := 150 - abs(y-y0-n/2)*300/n
		for x := range ViewW {
			p := &c.P[y*ViewW+x]
			if a > 0 {
				*p = px.Mix(*p&0xFFFFFF, air, min(256, a*(120+noise(x+v.T/8, y*3, 50, 68))>>8))&0xFFFFFF | unlit
			}
		}
	}
}

// trunks: tall trees that stand close together.
func (v *View) trunks(c *px.Canvas, h *hour, off, base int) {
	air := h.distance()
	for layer := range 2 {
		haze := 110 - layer*60
		o := off * (layer + 2) / 2
		far := func(c uint8) uint32 { return px.Mix(h.under(px.Pal[c]), air, haze)&0xFFFFFF | unlit }
		wood, dark, leaf, leaf2 := far(px.Wood[2]), far(px.Wood[1]), far(px.Leaf[2]), far(px.Leaf[1])
		gap := 34 + layer*18
		for x := range ViewW {
			u := x + o + layer*900
			i, k := fdiv(u, gap), mod(u, gap)
			q := hash(i, layer, 69)
			at, w := 6+q%(gap-14), 3+layer*2+q>>6%3
			if k >= at && k < at+w {
				for y := 0; y < min(ViewH, base+6); y++ {
					col := wood
					if k > at+w/2 {
						col = dark
					}
					c.P[y*ViewW+x] = col
				}
			}
			n := 18 + noise(u, layer, 26, 70)*(44-layer*14)>>8 + noise(u, layer+5, 7, 70)>>4
			for y := range min(n, ViewH) {
				col := leaf
				if y > n-6-noise(u, y, 8, 71)>>5 || noise(u, y, 9, 72) < 90 {
					col = leaf2
				}
				c.P[y*ViewW+x] = col
			}
		}
	}
	for x := range ViewW { // bushes at their feet
		u := x + off*2
		n := 6 + noise(u, 0, 15, 73)*16>>8
		for y := max(0, base-n); y < ViewH; y++ {
			col := px.Mix(h.under(px.Pal[px.Leaf[1]]), air, 40)
			if y < base-n+3 {
				col = px.Mix(h.under(px.Pal[px.Leaf[2]]), air, 40)
			}
			c.P[y*ViewW+x] = col&0xFFFFFF | unlit
		}
	}
}

// farSea: the open sea with an island, sails and the way of the sun or the moon on it.
func (v *View) farSea(c *px.Canvas, h *hour, s *Scene, off, y0 int) {
	air := px.Mix(h.low, h.mid, 110)
	for x := range ViewW {
		u := x + off/16
		n := 13 - abs(u-60)/3 + noise(u, 0, 12, 74)>>6
		m := 8 - abs(u-250)/6 + noise(u, 0, 9, 75)>>6
		for y := y0 - max(n, m); y < min(y0, ViewH); y++ {
			if y >= 0 {
				c.P[y*ViewW+x] = px.Mix(h.under(px.Pal[px.Pine[2]]), air, 170)&0xFFFFFF | unlit
			}
		}
	}
	v.farWater(c, h, s, off, y0, ViewH)
	// a sail
	x := ViewW - (v.T/20+off/10)%(ViewW+80) + 20
	for j := range 9 {
		for i := range j/2 + 1 {
			if u, w := x+i, y0-9+j; u >= 0 && u < ViewW && w >= 0 && w < ViewH {
				c.P[w*ViewW+u] = h.under(px.Pal[px.Grey[7]])&0xFFFFFF | unlit
			}
		}
	}
	for i := -4; i < 6; i++ {
		if u := x + i; u >= 0 && u < ViewW && y0 >= 0 && y0 < ViewH {
			c.P[y0*ViewW+u] = h.under(px.Pal[px.Wood[3]])&0xFFFFFF | unlit
		}
	}
}

// farWater: a water level from row a to row b. It mirrors the hills and the sky that were painted before it, broken by its waves, and
// the sun or the moon lays a way of light on it.
func (v *View) farWater(c *px.Canvas, h *hour, s *Scene, off, a, b int) {
	gx, _, day := heaven(s.Minute, a)
	shine := px.RGB(255, 240, 200)
	if !day {
		shine = px.RGB(214, 222, 250)
	}
	shine = px.Mix(shine, h.low, 90)
	clear := max(0, 200-s.Now.Cloud)
	if !day {
		clear = clear * (28 - abs(s.Phase-14)) / 28
	}
	t := v.T
	rough := 1 + s.Now.Wind/60
	body := px.Mix(h.under(px.Pal[px.Water[2]]), h.top, 90)
	for y := max(0, a); y < min(ViewH, b); y++ {
		d := y - a
		from := max(0, a-2-d*5/4)
		shift := px.Sin(y*23+t*3)*(1+d/12)*rough>>14 + (noise(y*7, t/5, 6, 77)-128)*(2+d/8)*rough>>9
		deep := clamp(56+d*3, 0, 190)
		dark := px.Mix(body, px.RGB(12, 24, 56), 110)
		for x := range ViewW {
			w := noise(x*3/(d/6+2)+t*rough/9, y*6+t/14, 9, 76)
			src := c.P[max(0, from-w>>6)*ViewW+clamp(x+shift, 0, ViewW-1)] & 0xFFFFFF
			q := px.Mix(src, body, deep)
			if w > 164 {
				q = px.Mix(q, dark, min(w-140, 90))
			} else if w < 78 {
				q = px.Mix(q, h.low, min(78-w, 60))
			}
			if clear > 20 {
				if k := 3 + d/2 + noise(y*5, t/6, 8, 77)>>5; abs(x-gx) < k && w < 60+clear/4 {
					e := uint32(unlit)
					if w < 20+clear/6 && abs(x-gx) < k/2 {
						e = 0xFF000000
					}
					c.P[y*ViewW+x] = px.Mix(q, shine, min(256, 90+clear))&0xFFFFFF | e
					continue
				}
			}
			c.P[y*ViewW+x] = q&0xFFFFFF | unlit
		}
	}
}

// circuits: the inside of the wafer.
func (v *View) circuits(c *px.Canvas, off, base int) {
	for y := range ViewH {
		for x := range ViewW {
			u := x + off/3
			i, j := fdiv(u, 14), fdiv(y, 12)
			k := hash(i, j, 78)
			a, b := mod(u, 14), mod(y, 12)
			col := px.Pal[px.Green[0]]
			on := k&1 == 0 && b == 6 || k&2 == 0 && a == 7
			if on {
				col = px.Pal[px.Green[1]]
				if (u+y*3-v.T*2)&127 < 5 && k&16 == 0 {
					col = px.Pal[px.Glow[7]]
				}
			}
			if k&12 == 0 && a > 3 && a < 11 && b > 2 && b < 10 {
				col = px.Pal[px.Ink[2]]
				if a > 4 && a < 10 && b > 3 && b < 9 {
					col = px.Pal[px.Ink[1]]
					if (v.T/40+k>>5)&3 == 0 && a&1 == 0 && b&1 == 1 {
						col = px.Pal[px.Glow[6+k>>7%3]]
					}
				}
			}
			c.P[y*ViewW+x] = col
		}
	}
}

// ---- the strip of ground

func (v *View) spot(p *Place, s *Scene) {
	q := p.Spot
	v.landscape(s, q.Kind, q.Line)
	if q.pic == nil {
		if q.Cut != nil {
			q.pic = paintCut(p)
		} else {
			q.pic = paintSpot(p)
		}
	}
	c := v.C
	z := c.Z
	c.Z = nil
	v.Put(q.pic, 0, 0, px.Opt{})
	c.Z = z
	v.bloom = 230
	v.damp(q, s)
	if q.Cut != nil {
		v.open(p, s)
		if q.Kind != "die" {
			return
		}
	}
	switch q.Kind {
	case "lake", "sea":
		v.edgeWater(p, s)
	case "spring":
		v.basin(p)
	case "die":
		v.S.Amb, v.S.Sun = [3]int{150, 170, 160}, [3]int{}
		v.bloom = 330
	}
}

// damp makes the ground of a sight wet, or lays snow on it.
func (v *View) damp(q *Spot, s *Scene) {
	soak, lies := s.Now.Wet, 0
	if s.Season == 3 && s.Now.Rain == 0 {
		soak, lies = 0, max(0, s.Now.White-80)*3/2
	}
	if soak < 16 && lies == 0 || q.Kind == "die" {
		return
	}
	for y := max(0, v.SY(q.Line-2)); y < min(ViewH, v.SY(q.Line+q.Deep+2)); y++ {
		py := ((y<<8)/v.Zoom + v.Y) >> 4
		for x := range ViewW {
			qx := ((x<<8)/v.Zoom + v.X) >> 4
			i := q.pic.Get(qx, py)
			g := int(gloss[i])
			if i == 0 || g == 0 {
				continue
			}
			at := y*ViewW + x
			n := noise(qx, py*3, 22, 213)*3/4 + noise(qx, py*3, 8, 214)/4
			if lies > 0 {
				if e := lies - n; e > 6 {
					v.C.P[at] = px.Pal[px.Grey[7]]
				} else if e > 0 {
					v.C.P[at] = px.Pal[px.Grey[6]]
				}
				continue
			}
			k := px.Mix(0x301808, v.C.P[at]&0xFFFFFF, 256-soak*58>>8)
			v.S.Wet[at] = uint8(g * soak >> 8)
			if n+s.Now.Puddle/5 > 208 {
				v.S.Wet[at] = 210
				k = px.Mix(k, px.Pal[px.Water[2]]&0xFFFFFF, 110)
			}
			v.C.P[at] = k & 0xFFFFFF
		}
	}
}

// poolAt measures how far a point is from the middle of the hot spring: up to 256 it lies in the water. y counts from the edge of the ground.
func poolAt(x, y int) int {
	u, v := (x-130)*256/62, (y-15)*256/9
	return isqrt(u*u+v*v) + (noise(x, y*3, 14, 97)-128)/9
}

func inPool(p *Place, x, y int) bool {
	return p != nil && p.Spot != nil && p.Spot.Kind == "spring" && poolAt(x, y-p.Spot.Line) < 246
}

// basin moves the water of the hot spring.
func (v *View) basin(p *Place) {
	h := &v.Hour
	sky := px.Mix(h.mid, h.low, 120)
	pic := p.Spot.pic
	for y := max(0, v.SY(p.Spot.Line)); y < ViewH; y++ {
		py := ((y<<8)/v.Zoom + v.Y) >> 4
		for x := range ViewW {
			qx := ((x<<8)/v.Zoom + v.X) >> 4
			if pic.Get(qx, py) != px.Water[3] {
				continue
			}
			n := noise(qx+v.T/12, py*3-v.T/40, 13, 79)
			col, k := px.Water[3], 46
			switch {
			case pic.Get(qx, py-1) != px.Water[3]: // the shadow of the stones
				col, k = px.Water[1], 10
			case n > 172:
				col = px.Water[5]
			case n > 142:
				col = px.Water[4]
			case n < 84:
				col = px.Water[2]
			}
			i := y*ViewW + x
			v.C.P[i] = px.Mix(px.Pal[col]&0xFFFFFF, sky, k) & 0xFFFFFF
			v.S.Wet[i] = 120
		}
	}
}

// edgeWater: the water before and beside a pier, cut open so that one can see into it.
func (v *View) edgeWater(p *Place, s *Scene) {
	line := p.Spot.Line + 9
	h := &v.Hour
	z := v.C.Z
	v.C.Z = nil
	defer func() { v.C.Z = z }()
	sky := px.Mix(h.mid, h.low, 120)
	for y := max(0, v.SY(line)); y < ViewH; y++ {
		py := ((y<<8)/v.Zoom + v.Y) >> 4
		d := py - line
		for x := range ViewW {
			pxx := ((x<<8)/v.Zoom + v.X) >> 4
			if p.Spot.pic.Get(pxx, py) != 0 {
				continue
			}
			w := px.Sin(pxx*4+v.T/2)>>13 + px.Sin(pxx*7-v.T/3)>>14
			if d < w {
				continue
			}
			i := y*ViewW + x
			q := &v.C.P[i]
			v.S.Wet[i] = uint8(max(60, 200-d*8))
			if d <= w+1 {
				*q = px.Mix(px.Pal[px.Water[5]]&0xFFFFFF, sky, 90)&0xFFFFFF | unlit
				continue
			}
			col := px.Water[2]
			if d > 14 {
				col = px.Water[1]
			}
			if noise(pxx+v.T/9, py*2, 12, 79) > 168 {
				col = px.Water[3]
			}
			*q = px.Mix(px.Pal[col]&0xFFFFFF, sky, max(0, 60-d*2)) & 0xFFFFFF
		}
	}
}

// paintSpot draws the ground of a sight.
func paintSpot(p *Place) *px.Pic {
	q := p.Spot
	o := px.NewPic(p.W, p.H, 0, 0)
	line, deep := q.Line, q.Deep
	soil := func(x0, x1, top int, k uint8) { // ground with an edge, cut open below
		for x := x0; x < x1; x++ {
			wob := noise(x, 1, 12, 86) >> 6
			end := line + deep + 3 + wob
			for y := line - top; y < p.H; y++ {
				d := y - line
				var c uint8
				switch k {
				case sand:
					c = px.Sand[3]
					if n := noise(x, y*3, 26, 87); n > 160 {
						c = px.Sand[4]
					} else if hash(x/3, y, 88)%31 == 0 {
						c = px.Sand[2]
					}
				case rocky:
					c = px.Stone[3]
					if n := noise(x, y*3, 16, 87); n > 150 {
						c = px.Stone[4]
					} else if hash(x/3, y, 88)%17 == 0 {
						c = px.Stone[2]
					}
				default:
					c = px.Grass[4]
					if n := noise(x, y*3, 22, 87); n > 158 {
						c = px.Grass[5]
					} else if n < 90 {
						c = px.Grass[3]
					}
					if h := hash(x/2, y/2, 88); h%23 == 0 {
						c = px.Grass[3]
					} else if h%29 == 0 {
						c = px.Grass[5]
					}
				}
				if d < 0 { // the far edge is uneven
					if hash(x, 0, 89)%(2-d) != 0 {
						continue
					}
				}
				if y >= end-2 {
					c = px.Darker[c]
				}
				if y >= end {
					c = px.Earth[3]
					if n := noise(x, y, 8, 90); n > 170 {
						c = px.Earth[2]
					} else if hash(x/3, y/2, 91)%23 == 0 {
						c = px.Stone[3]
					}
					if k == rocky {
						c = px.Stone[1+noise(x, y, 7, 90)>>7]
					}
				}
				o.P[y*p.W+x] = c
			}
		}
	}
	pier := func(x0, x1 int) {
		for x := x0; x < x1; x++ {
			for y := line; y < line+deep; y++ {
				r := tileRow(y - line)
				c := px.Wood[4]
				if x%7 == 0 {
					c = px.Wood[2]
				} else if hash(x/7, 0, 92)%4 == 0 {
					c = px.Wood[5]
				}
				if r[1] == 0 && y > line && x%7 == 3 {
					c = px.Wood[3]
				}
				o.P[y*p.W+x] = c
			}
			o.Rect(x, line+deep, 1, 3, px.Wood[3])
			o.Rect(x, line+deep+2, 1, 1, px.Wood[1])
			o.Rect(x, line-1, 1, 1, px.Wood[5])
		}
		for x := x0 + 8; x < x1; x += 34 {
			o.Rect(x, line+deep+3, 5, p.H-line-deep-3, px.Wood[2])
			o.Rect(x, line+deep+3, 2, p.H-line-deep-3, px.Wood[3])
			o.Rect(x-1, line-9, 5, 10, px.Wood[3])
			o.Rect(x-1, line-9, 2, 10, px.Wood[4])
			o.Rect(x-1, line-10, 5, 1, px.Wood[5])
		}
	}
	switch q.Kind {
	case "lake":
		soil(0, 90, 2, grass)
		pier(84, p.W-6)
	case "sea":
		soil(0, 150, 2, sand)
		pier(144, p.W-6)
	case "peak":
		soil(0, p.W, 3, rocky)
	case "spring":
		soil(0, p.W, 2, rocky)
		for y := line + 2; y < line+deep; y++ {
			for x := 56; x < 204; x++ {
				var c uint8
				switch r := poolAt(x, y-line); {
				case r < 256:
					c = px.Water[3]
				case r < 256+24+(y-line)*2: // stones round it
					k := hash((x+(y-line)/3*4)/7, (y-line)/3, 98)
					c = px.Stone[2+k%3]
					if (x+(y-line)/3*4)%7 == 0 {
						c = px.Stone[1]
					} else if poolAt(x, y-line-1) < 256 {
						c = px.Stone[5]
					}
				default:
					continue
				}
				o.P[y*p.W+x] = c
			}
		}
	case "fair":
		pavement(o, p.W, p.H, line, deep)
	case "die":
		for x := range p.W {
			for y := line; y < p.H; y++ {
				k := floorStyle("circuit")(x, y-line)
				if y == line {
					k = px.Gold[4]
				} else if slices.Contains(px.Gold, k) { // quieter than on the floor of a room
					k = px.Darker[px.Darker[k]]
				}
				o.P[y*p.W+x] = k
			}
		}
	default:
		soil(0, p.W, 3, grass)
	}
	return o
}
