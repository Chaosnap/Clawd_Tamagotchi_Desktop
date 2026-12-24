package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The sky behind places that are seen from the side: colours of the hour, stars, the moon as it is tonight, northern lights, a rainbow,
// clouds that have a lit and a dark side, lightning.

// cloudShape is a heap of round puffs with a flat foot; for every pixel it knows which way the surface looks.
type cloudShape struct {
	w, h int
	n    []int8 // to the right, up; -128: nothing there
}

var cloudShapes []*cloudShape

func init() {
	for i := range 14 {
		q := func(k, n int) int { return hash(i, k, 401) % n }
		w := 38 + q(0, 58)
		h := 14 + w/5 + q(1, 6)
		c := &cloudShape{w: w, h: h, n: make([]int8, w*h*2)}
		type puff struct{ x, y, r int }
		var l []puff
		add := func(x, y, r int) {
			r = min(r, x-1, w-1-x, y-1)
			if r > 2 {
				l = append(l, puff{x, y, r})
			}
		}
		for x := 5; x < w-4; x += 5 + q(60+x, 4) { // a flat row at the foot
			mid := 256 - abs(x-w/2)*2*256/w
			add(x, h-3-mid/90, 4+mid*h/900+q(80+x, 2))
		}
		for k := range 3 + w/22 { // and heaps on it
			x := w/5 + q(10+k, w*3/5)
			mid := 256 - abs(x-w/2)*2*256/w
			r := 5 + h*(60+mid)/1100 + q(40+k, 3)
			add(x, h*3/4-mid*h/620-q(50+k, 3), r)
		}
		// how high the surface is, then which way it looks
		z := make([]int, (w+2)*(h+2))
		for y := range h {
			for x := range w {
				best := 0
				for _, p := range l {
					if d := p.r*p.r - (x-p.x)*(x-p.x) - (y-p.y)*(y-p.y); d > 0 {
						best = max(best, isqrt(d<<8)+16)
					}
				}
				z[(y+1)*(w+2)+x+1] = best
			}
		}
		for y := range h {
			for x := range w {
				o, at := c.n[(y*w+x)*2:], (y+1)*(w+2)+x+1
				if z[at] == 0 || y >= h-1 && hash(x/5, i, 403)%3 == 0 {
					o[0] = -128
					continue
				}
				dx, dy := z[at-1]-z[at+1], z[at-w-2]-z[at+w+2]
				o[0] = int8(clamp(dx, -110, 110))
				o[1] = int8(clamp((dy+(h/2-y)*140/h)*3/4, -110, 110))
			}
		}
		for range 2 { // soften it, so that the puffs grow into each other
			t := slices.Clone(c.n)
			for y := 1; y < h-1; y++ {
				for x := 1; x < w-1; x++ {
					for k := range 2 {
						if at := (y*w+x)*2 + k; t[at&^1] != -128 {
							n, m := int(t[at])*2, 2
							for _, d := range [4]int{-2, 2, -2 * w, 2 * w} {
								if t[(at+d)&^1] != -128 {
									n, m = n+int(t[at+d]), m+1
								}
							}
							c.n[at] = int8(n / m)
						}
					}
				}
			}
		}
		cloudShapes = append(cloudShapes, c)
	}
}

// heaven tells where the sun or the moon stands in a landscape; by day it goes from the left to the right.
func heaven(min, base int) (x, y int, day bool) {
	if min > 330 && min < 1160 {
		a := (min - 330) * 128 / 830
		return ViewW/2 - px.Cos(a)*150>>14, base - 4 - px.Sin(a)*(base-22)>>14, true
	}
	a := (min - 1180 + 1440) % 1440 * 128 / 580
	return ViewW/2 - px.Cos(a)*130>>14, base - 14 - px.Sin(a)*(base-34)>>14, false
}

// sky paints the air. base is the row of the horizon.
func (v *View) sky(c *px.Canvas, h *hour, s *Scene, off, base int) {
	t, q := s.T, s.Now
	end := min(ViewH, base+6)
	sx, sy, day := heaven(s.Minute, base)
	clear := max(0, 256-max(0, q.Cloud-90)*2-q.Fog)
	flash := 0
	if q.Storm > 0 && s.Bolt < 20 {
		flash = (20 - s.Bolt) * 9
		if s.Bolt/3&1 == 1 {
			flash /= 3
		}
	}
	for y := range ViewH {
		k := clamp(y*256/max(1, base), 0, 256)
		col := px.Mix(h.mid, h.low, max(0, k-140)*256/116)
		if k < 140 {
			col = px.Mix(h.top, h.mid, k*256/140)
		}
		if flash > 0 {
			col = px.Mix(col, px.RGB(200, 206, 255), flash*(256-k/2)>>8)
		}
		row := c.P[y*ViewW : (y+1)*ViewW]
		col = col&0xFFFFFF | unlit
		for x := range row {
			row[x] = col
		}
	}
	add := func(x, y int, col uint32, a int) {
		if x >= 0 && y >= 0 && x < ViewW && y < end && a > 0 {
			p := &c.P[y*ViewW+x]
			*p = px.Mix(*p&0xFFFFFF, col, min(a, 256))&0xFFFFFF | unlit
		}
	}
	if h.stars > 0 {
		v.stars(c, h, s, base, end, add)
	}
	if q.Aurora > 10 {
		v.aurora(c, q.Aurora, t, end)
	}
	// the sun or the moon
	if clear > 20 {
		halo, col, r := h.low, px.RGB(255, 246, 214), 9
		if !day {
			halo, col, r = h.mid, px.RGB(244, 240, 222), 7
		}
		wide := r * 9
		for j := -wide; j <= wide; j++ {
			for i := -wide; i <= wide; i++ {
				d := i*i + j*j
				if d < wide*wide {
					e := 256 - isqrt(d<<8)*16/wide
					add(sx+i, sy+j, px.Mix(halo, col, 60+e/2), e*e>>8*clear*110>>16)
				}
			}
		}
		for j := -r; j <= r; j++ {
			for i := -r; i <= r; i++ {
				x, y := sx+i, sy+j
				if i*i+j*j > r*r+r/2 || x < 0 || y < 0 || x >= ViewW || y >= end {
					continue
				}
				if day {
					c.P[y*ViewW+x] = col | 0xFF000000
					continue
				}
				// 0 new moon, 14 full moon, 28 new again
				wd := isqrt(52 - j*j)
				edge := wd - s.Phase*wd/7
				hidden := i < edge
				if s.Phase > 14 {
					edge = wd - (s.Phase-14)*wd/7
					hidden = i > edge
				}
				switch {
				case hidden:
					add(x, y, px.RGB(150, 160, 210), 26)
				case hash((i+9)/3, (j+9)/3, 402)%4 == 0: // its seas
					c.P[y*ViewW+x] = px.RGB(206, 204, 206) | unlit
				default:
					c.P[y*ViewW+x] = col | unlit
				}
			}
		}
	}
	if q.Bow > 10 {
		cx, cy := ViewW-sx, base+26
		cols := [6]uint32{hx("ff6a5a"), hx("ffb04a"), hx("fff07a"), hx("8ae88a"), hx("7ab8ff"), hx("b48aff")}
		for y := max(0, cy-150); y < end; y++ {
			for x := range ViewW {
				d := isqrt((x-cx)*(x-cx) + (y-cy)*(y-cy))
				if d >= 112 && d < 130 {
					add(x, y, cols[(129-d)/3], q.Bow*76>>8)
				} else if d < 112 && d > 60 {
					add(x, y, px.RGB(255, 255, 255), q.Bow*(d-60)>>11)
				} else if d >= 144 && d < 150 {
					add(x, y, cols[(d-144)], q.Bow*22>>8)
				}
			}
		}
	}
	v.clouds(c, h, s, off, base, end, sx, day, flash)
	if q.Storm > 100 && s.Bolt < 12 {
		v.lightning(c, s, base)
	}
}

func (v *View) stars(c *px.Canvas, h *hour, s *Scene, base, end int, add func(x, y int, col uint32, a int)) {
	t := s.T
	if h.stars > 120 { // a band of faint light
		for y := 0; y < end; y += 2 {
			for x := 0; x < ViewW; x += 2 {
				if n := noise(x+y, y*2-x/2, 26, 62)*3/4 + noise(x, y, 9, 63)/4 - abs(x-y*3/2-90)*2; n > 56 {
					col := px.Mix(px.RGB(110, 120, 200), px.RGB(196, 160, 210), noise(x, y, 40, 64))
					for k := range 4 {
						add(x+k&1, y+k>>1, col, min(n-56, 100)*h.stars>>9)
					}
				}
			}
		}
	}
	for i := range 190 {
		x, y := hash(i, 1, 61)%ViewW, hash(i, 2, 61)%clamp(base-16, 1, ViewH)
		b := hash(i, 3, 61)
		tw := 150 + px.Sin(t*(1+b&1)+b)*90>>14
		a := min(256, tw*h.stars>>8*(110+b&127)>>7)
		col := [4]uint32{px.RGB(255, 246, 224), px.RGB(210, 224, 255), px.RGB(255, 222, 190), px.RGB(255, 255, 255)}[b>>7&3]
		if y >= end {
			continue
		}
		p := &c.P[y*ViewW+x]
		e := uint32(unlit)
		if b%5 == 0 && a > 90 {
			e = 0xFF000000
		}
		*p = px.Mix(*p&0xFFFFFF, col, a)&0xFFFFFF | e
		if b%11 == 0 && a > 130 {
			for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				add(x+d[0], y+d[1], col, a/3)
			}
		}
	}
	gap := 900 - s.Now.Meteor*3
	for i := range 1 + s.Now.Meteor/70 {
		u := t + i*gap/3
		if k := u % gap; k < 34 && h.stars > 100 {
			x, y := hash(u/gap, 5+i, 61)%260+60-k*5, hash(u/gap, 6+i, 61)%50+4+k*2
			for j := range 20 {
				add(x+j*5/2, y-j, px.RGB(255, 255, 240), (240-j*12)*min(256, (34-k)*16)>>8)
			}
			if x >= 0 && x < ViewW && y >= 0 && y < end {
				c.P[y*ViewW+x] = px.RGB(255, 255, 245) | 0xFF000000
			}
		}
	}
}

// aurora: curtains of green light that fold slowly, violet at their upper edge.
func (v *View) aurora(c *px.Canvas, a, t, end int) {
	for k := range 3 {
		for x := max(c.X0, 0); x < min(c.X1, ViewW); x++ {
			foot := 58 + k*16 + px.Sin(x*(2+k)/2+t/(4+k)+k*70)*(12-k*2)>>14 + noise(x+t/5, k, 60, 410)*20>>8
			ray := (noise(x*3+t/2, k, 11, 411)/2 + noise(x+t/9, k+9, 50, 412)*3/4 - 60) * 3 / 2
			if ray <= 0 {
				continue
			}
			high := 40 + noise(x-t/7, k, 34, 413)>>2
			for y := max(0, foot-high); y < min(foot+5, end); y++ {
				d := foot - y
				e := 256 - d*256/high
				if d < 0 {
					e = 256 + d*50
				}
				e = e * ray >> 8 * a >> 8
				col := px.Mix(px.RGB(70, 240, 160), px.RGB(150, 90, 230), clamp(d*300/high, 0, 256))
				p := &c.P[y*ViewW+x]
				*p = px.Mix(*p&0xFFFFFF, col, clamp(e, 0, 224))&0xFFFFFF | unlit
			}
		}
	}
}

// clouds: a veil when the sky is covered, heaps when it is fair, both lit from where the sun is.
func (v *View) clouds(c *px.Canvas, h *hour, s *Scene, off, base, end, sx int, day bool, flash int) {
	q := s.Now
	light, shade := px.Mix(h.low, px.RGB(255, 255, 255), 130), px.Mix(h.mid, h.low, 80)
	if h.stars > 60 {
		k := min(256, h.stars*2)
		light, shade = px.Mix(light, px.Mix(h.mid, h.low, 200), k), px.Mix(shade, px.Mix(h.top, h.mid, 210), k)
	}
	grim := max(q.Rain*3/4, q.Storm)
	if grim > 0 && day {
		light, shade = px.Mix(light, px.RGB(170, 182, 200), grim), px.Mix(shade, px.RGB(74, 84, 108), grim)
	}
	if flash > 0 {
		light, shade = px.Mix(light, px.RGB(255, 255, 255), flash), px.Mix(shade, px.RGB(190, 196, 240), flash*3/4)
	}
	drift := q.Blow >> 8
	if veil := q.Cloud - 120; veil > 0 {
		const g = 4
		var net [(ViewW/g + 2) * (ViewH/g + 2)]int
		w := ViewW/g + 2
		for j := range end/g + 2 {
			for i := range w {
				x, y := i*g-drift, j*g
				n := noise(x, y*3, 70, 420)*5/8 + noise(x*2, y*5, 52, 421)*3/8
				net[j*w+i] = clamp((n-150+veil)*3, 0, 256)
			}
		}
		for y := range end {
			n0, n1, b := net[y/g*w:], net[(y/g+1)*w:], y%g
			for x := range ViewW {
				i, a := x/g, x%g
				d := ((n0[i]*(g-a)+n0[i+1]*a)*(g-b) + (n1[i]*(g-a)+n1[i+1]*a)*b) >> 4
				if d > 0 {
					p := &c.P[y*ViewW+x]
					*p = px.Mix(*p&0xFFFFFF, px.Mix(light, shade, clamp(d+y*60/end, 0, 256)), d*220>>8)&0xFFFFFF | unlit
				}
			}
		}
	}
	var tones [6]uint32
	for i := range tones {
		tones[i] = px.Mix(shade, light, i*256/(len(tones)-1))
	}
	n := 5 + min(q.Cloud, 180)/16
	if q.Aurora > 40 {
		n = 2
	}
	side, high := (sx-ViewW/2)*2, 150
	if !day {
		high = 90
	}
	for i := range n {
		p := cloudShapes[(i*5+3)%len(cloudShapes)]
		k := hash(i, 7, 63)
		depth := 2 + k>>9%3 // the further, the slower and the smaller
		w, hh := p.w*(6-depth)/3, p.h*(6-depth)/3
		x := mod(k*7+drift*2/depth-off/(6*depth), ViewW+w+40) - w - 20
		y := 4 + (i*37+k)%max(1, base*(6-depth)/7) - hh/3
		for j := range hh {
			yy := y + j
			if yy < 0 || yy >= end {
				continue
			}
			for u := range w {
				xx := x + u
				if xx < 0 || xx >= ViewW {
					continue
				}
				o := p.n[(j*p.h/hh*p.w+u*p.w/w)*2:]
				if o[0] == -128 {
					continue
				}
				b := 132 + (int(o[0])*side>>9 + int(o[1])*high>>7) // a few quiet tones
				col := tones[clamp(b, 0, 255)*len(tones)>>8]
				a := 250 - depth*26
				if j > hh*3/4 {
					a -= (j - hh*3/4) * 90 / max(1, hh/4)
				}
				z := &c.P[yy*ViewW+xx]
				*z = px.Mix(*z&0xFFFFFF, col, max(a, 0))&0xFFFFFF | unlit
			}
		}
	}
}

// lightning is a crooked line from the clouds to the hills, with branches.
func (v *View) lightning(c *px.Canvas, s *Scene, base int) {
	x, y := s.BoltAt*ViewW>>8, 18
	seed := s.BoltAt*7 + 3
	put := func(x, y int, a int) {
		if x > 0 && x < ViewW-1 && y >= 0 && y < min(ViewH, base) {
			c.P[y*ViewW+x] = px.Mix(c.P[y*ViewW+x]&0xFFFFFF, px.RGB(250, 250, 255), a) | 0xFF000000
		}
	}
	for y < base-4 {
		n := 4 + hash(y, 1, seed)%7
		d := hash(y, 2, seed)%5 - 2
		if hash(y, 3, seed)%4 == 0 {
			bx := x
			for i := range 14 {
				bx += sgn(d) * (hash(i, y, seed) & 1)
				put(bx, y+i, 170-i*10)
			}
		}
		for range n {
			x += d * (hash(y, 4, seed) & 1)
			put(x, y, 256)
			put(x+1, y, 200)
			y++
		}
	}
}
