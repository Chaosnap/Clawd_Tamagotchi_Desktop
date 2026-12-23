package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Spot is a sight that is seen from the side: a strip of ground before a wide landscape. He walks along it, sits down and looks.
type Spot struct {
	Kind string // lake sea peak glade spring camp die
	Line int    // row where the ground begins
	Deep int    // rows of ground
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
	default: // meadows and hills round his house
		v.ridge(c, h, s, off/9, base-44, 24, 120, 10, 160, px.Pine[3], false)
		v.ridge(c, h, s, off/6, base-26, 14, 90, 11, 100, px.Grass[3], false)
		v.ridge(c, h, s, off/4, base-12, 8, 46, 12, 50, px.Pine[2], true)
	}
	// out of focus: a small blur, twice
	n := 2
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

const unlit = 254 << 24 // a colour that takes no light and does not glow

// sky paints the air with sun, moon, stars and clouds.
func (v *View) sky(c *px.Canvas, h *hour, s *Scene, off, base int) {
	t := s.T
	for y := range ViewH {
		k := clamp(y*256/max(1, base), 0, 256)
		for x := range ViewW {
			q := k + px.Bayer[y&3<<2|x&3] - 8
			q = clamp(q, 0, 256) &^ 7
			var col uint32
			if q < 140 {
				col = px.Mix(h.top, h.mid, q*256/140)
			} else {
				col = px.Mix(h.mid, h.low, (q-140)*256/116)
			}
			c.P[y*ViewW+x] = col&0xFFFFFF | unlit
		}
	}
	if h.stars > 0 {
		for i := range 130 {
			x, y := hash(i, 1, 61)%ViewW, hash(i, 2, 61)%clamp(base-20, 1, ViewH)
			b := hash(i, 3, 61)
			tw := 150 + px.Sin(t+b)*90>>14
			a := min(256, tw*h.stars>>8*(120+b&127)>>7)
			p := &c.P[y*ViewW+x]
			e := uint32(unlit)
			if b%5 == 0 {
				e = 0xFF000000
			}
			*p = px.Mix(*p&0xFFFFFF, px.RGB(255, 246, 224), a)&0xFFFFFF | e
			if b%11 == 0 && a > 150 && x > 0 && x < ViewW-1 && y > 0 {
				for _, d := range [4]int{-1, 1, -ViewW, ViewW} {
					q := &c.P[y*ViewW+x+d]
					*q = px.Mix(*q&0xFFFFFF, px.RGB(200, 214, 255), a/3)&0xFFFFFF | unlit
				}
			}
		}
		if h.stars > 150 { // a band of faint light and a shooting star now and then
			for y := range min(base, ViewH) {
				for x := range ViewW {
					if n := noise(x+y, y*2-x/2, 26, 62) - abs(x-y*3/2-90)*2; n > 60 {
						p := &c.P[y*ViewW+x]
						*p = px.Mix(*p&0xFFFFFF, px.RGB(120, 130, 200), min(n-60, 90)/2)&0xFFFFFF | unlit
					}
				}
			}
			if k := t % 900; k < 26 {
				x, y := hash(t/900, 5, 61)%220+60-k*5, hash(t/900, 6, 61)%40+8+k*2
				for i := range 12 {
					if u, w := x+i*5/2, y-i; u >= 0 && u < ViewW && w >= 0 && w < ViewH {
						c.P[w*ViewW+u] = px.Mix(c.P[w*ViewW+u]&0xFFFFFF, px.RGB(255, 255, 240), 240-i*20)&0xFFFFFF | 0xFF000000
					}
				}
			}
		}
	}
	m := s.Minute
	clear := s.Weather == Sunny || s.Weather == Windy || s.Weather == Cloudy
	if m > 330 && m < 1160 && clear { // the sun goes from the left to the right
		a := (m - 330) * 128 / 830
		x, y := ViewW/2-px.Cos(a)*150>>14, base-4-px.Sin(a)*(base-22)>>14
		disc(c, x, y, 9, h.low, px.RGB(255, 246, 214), base)
	} else if (m > 1180 || m < 320) && clear {
		a := (m - 1180 + 1440) % 1440 * 128 / 580
		x, y := ViewW/2-px.Cos(a)*130>>14, base-14-px.Sin(a)*(base-34)>>14
		disc(c, x, y, 7, h.mid, px.RGB(244, 240, 222), base)
		// the part that lies in the dark: 0 new moon, 14 full moon, 28 new again
		for j := -7; j <= 7; j++ {
			wide := isqrt(52 - j*j)
			edge := wide - s.Phase*wide/7 // from the right end to the left one
			if s.Phase > 14 {
				edge = wide - (s.Phase-14)*wide/7
			}
			for i := -wide; i <= wide; i++ {
				hidden := i < edge
				if s.Phase > 14 {
					hidden = i > edge
				}
				if u, w := x+i, y+j; hidden && u >= 0 && w >= 0 && u < ViewW && w < min(ViewH, base) {
					c.P[w*ViewW+u] = px.Mix(h.top, h.mid, 150)&0xFFFFFF | unlit
				}
			}
		}
	}
	// clouds: flat below, round above, in two tones
	n, dens := 7, 0
	switch s.Weather {
	case Cloudy, Snow, Fog:
		n, dens = 13, 1
	case Rain, Storm:
		n, dens = 16, 2
	}
	light, shade := px.Mix(h.low, px.RGB(255, 255, 255), 110), px.Mix(h.mid, h.low, 90)
	if h.stars > 100 {
		light, shade = px.Mix(h.mid, h.low, 170), px.Mix(h.top, h.mid, 200)
	}
	if dens == 2 {
		light, shade = px.Mix(h.mid, px.RGB(210, 220, 232), 50), px.Mix(h.top, px.RGB(40, 48, 66), 80)
	}
	for i := range n {
		q := hash(i, 7, 63)
		w := 34 + q%50 + dens*24
		sp := 14 - q>>5%6
		if s.Weather == Windy {
			sp /= 3
		}
		x := mod(q*7+t/max(1, sp)-off/12, ViewW+2*w+60) - w - 30
		y := 12 + q>>7%max(1, base*2/5)
		for j := -9 - dens*3; j <= 2; j++ {
			for u := -w / 2; u < w/2; u++ {
				px0, py := x+u, y+j
				if px0 < 0 || px0 >= ViewW || py < 0 || py >= min(base, ViewH) {
					continue
				}
				r := noise(u+q, i*50, 9, 64)*(10+dens*3)>>8 - u*u*9/(w*w/4+1)
				if -j > r || j > 1 && (u+q)%5 == 0 {
					continue
				}
				col := light
				if j > -r/3 {
					col = shade
				}
				c.P[py*ViewW+px0] = col&0xFFFFFF | unlit
			}
		}
	}
}

func disc(c *px.Canvas, x, y, r int, halo, col uint32, base int) {
	for j := -r * 4; j <= r*4; j++ {
		for i := -r * 4; i <= r*4; i++ {
			u, w := x+i, y+j
			if u < 0 || w < 0 || u >= ViewW || w >= min(ViewH, base+4) {
				continue
			}
			d := i*i + j*j
			p := &c.P[w*ViewW+u]
			if d <= r*r+r/2 {
				*p = col&0xFFFFFF | 0xFF000000
			} else if a := 90 - d*90/(r*r*16); a > 0 {
				*p = px.Mix(*p&0xFFFFFF, px.Mix(halo, col, 128), a)&0xFFFFFF | unlit
			}
		}
	}
}

// ridge paints a row of hills; trees gives it a jagged edge. haze 0..256: how much air is before it.
func (v *View) ridge(c *px.Canvas, h *hour, s *Scene, off, y0, high, wide, seed, haze int, col uint8, trees bool) {
	air := h.open(px.Mix(h.low, h.mid, 90))
	base := px.Pal[col]
	if s.Season == 3 {
		base = px.Mix(base, px.RGB(226, 234, 242), 150)
	}
	a, b := px.Mix(base, air, haze)&0xFFFFFF, px.Mix(px.Mix(base, px.RGB(20, 26, 50), 50), air, haze)&0xFFFFFF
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

func (v *View) mist(c *px.Canvas, h *hour, y0, n int) {
	air := h.open(h.low)
	for y := y0; y < y0+n; y++ {
		if y < 0 || y >= ViewH {
			continue
		}
		a := 150 - abs(y-y0-n/2)*300/n
		for x := range ViewW {
			p := &c.P[y*ViewW+x]
			if e := *p & 0xFF000000; a > 0 {
				*p = px.Mix(*p&0xFFFFFF, air, a*(120+noise(x+v.T/8, y*3, 50, 68))>>8)&0xFFFFFF | e
			}
		}
	}
}

// trunks: tall trees that stand close together.
func (v *View) trunks(c *px.Canvas, h *hour, off, base int) {
	air := h.open(px.Mix(h.low, h.mid, 90))
	for layer := range 2 {
		haze := 110 - layer*60
		o := off * (layer + 2) / 2
		wood, dark := px.Mix(px.Pal[px.Wood[2]], air, haze)&0xFFFFFF, px.Mix(px.Pal[px.Wood[1]], air, haze)&0xFFFFFF
		leaf, leaf2 := px.Mix(px.Pal[px.Leaf[2]], air, haze)&0xFFFFFF, px.Mix(px.Pal[px.Leaf[1]], air, haze)&0xFFFFFF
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
			col := px.Mix(px.Pal[px.Leaf[1]], air, 40)
			if y < base-n+3 {
				col = px.Mix(px.Pal[px.Leaf[2]], air, 40)
			}
			c.P[y*ViewW+x] = col & 0xFFFFFF
		}
	}
}

// farSea: the open sea with an island, sails and the way of the sun or the moon on it.
func (v *View) farSea(c *px.Canvas, h *hour, s *Scene, off, y0 int) {
	air := h.open(px.Mix(h.low, h.mid, 110))
	for x := range ViewW {
		u := x + off/16
		n := 13 - abs(u-60)/3 + noise(u, 0, 12, 74)>>6
		m := 8 - abs(u-250)/6 + noise(u, 0, 9, 75)>>6
		for y := y0 - max(n, m); y < min(y0, ViewH); y++ {
			if y >= 0 {
				c.P[y*ViewW+x] = px.Mix(px.Pal[px.Pine[2]], air, 170) & 0xFFFFFF
			}
		}
	}
	v.farWater(c, h, s, off, y0, ViewH)
	// a sail
	x := ViewW - (v.T/20+off/10)%(ViewW+80) + 20
	for j := range 9 {
		for i := range j/2 + 1 {
			if u, w := x+i, y0-9+j; u >= 0 && u < ViewW && w >= 0 && w < ViewH {
				c.P[w*ViewW+u] = px.Pal[px.Grey[7]]
			}
		}
	}
	for i := -4; i < 6; i++ {
		if u := x + i; u >= 0 && u < ViewW && y0 >= 0 && y0 < ViewH {
			c.P[y0*ViewW+u] = px.Pal[px.Wood[3]]
		}
	}
}

// farWater: a water level from row a to row b that takes its colour from the sky.
func (v *View) farWater(c *px.Canvas, h *hour, s *Scene, off, a, b int) {
	m := s.Minute
	day := m > 330 && m < 1160
	ang := (m - 330) * 128 / 830
	if !day {
		ang = (m - 1180 + 1440) % 1440 * 128 / 580
	}
	gx := ViewW/2 - px.Cos(ang)*150>>14
	shine := px.RGB(255, 244, 214)
	if !day {
		shine = px.RGB(214, 222, 250)
	}
	clear := s.Weather == Sunny || s.Weather == Windy || s.Weather == Cloudy
	for y := max(0, a); y < min(ViewH, b); y++ {
		d := y - a
		col := px.Mix(px.Mix(h.low, h.mid, 128), px.Mix(px.Pal[px.Water[2]]&0xFFFFFF, h.top, 120), min(256, 60+d*6))
		dark := px.Mix(col, px.RGB(16, 30, 60), 40)
		for x := range ViewW {
			q := col
			w := noise(x*3/(d/6+2)+v.T/9, y*6+v.T/14, 9, 76)
			if w > 158 {
				q = dark
			}
			if clear {
				if k := 3 + d/2 + noise(y*5, v.T/6, 8, 77)>>5; abs(x-gx) < k && w < 104 {
					e := uint32(unlit)
					if w < 78 {
						e = 0xFF000000
					}
					c.P[y*ViewW+x] = px.Mix(q, shine, 150)&0xFFFFFF | e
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
		q.pic = paintSpot(p)
	}
	c := v.C
	z := c.Z
	c.Z = nil
	v.Put(q.pic, 0, 0, px.Opt{})
	c.Z = z
	v.bloom = 230
	switch q.Kind {
	case "lake", "sea":
		v.edgeWater(p, s)
	case "die":
		v.S.Amb, v.S.Sun = [3]int{150, 170, 160}, [3]int{}
		v.bloom = 330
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
	case "die":
		for x := range p.W {
			for y := line; y < p.H; y++ {
				o.P[y*p.W+x] = floorStyle("circuit")(x, y-line)
				if y == line {
					o.P[y*p.W+x] = px.Gold[4]
				}
			}
		}
	default:
		soil(0, p.W, 3, grass)
	}
	return o
}
