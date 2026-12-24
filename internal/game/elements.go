package game

import (
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// ---- what the weather and the place let fly

// near calls f for every thing whose foot is close to the picture.
func (w *World) nearThings(f func(t *Thing)) {
	p, y0, y1 := w.here, w.camY-130, w.camY+170
	i := sort.Search(len(p.Things), func(i int) bool { return p.Things[i].Y+p.Things[i].Z >= y0 })
	for ; i < len(p.Things); i++ {
		t := p.Things[i]
		if t.Y+t.Z > y1 {
			break
		}
		if abs(t.X-w.camX) < 210 && !t.Hidden {
			f(t)
		}
	}
}

// sky lets the weather act and gives the place its breath: smoke, sparks, spray, leaves.
func (w *World) sky() {
	r, a := w.rnd, &w.air
	w.bolt++
	if a.Storm > 90 && w.bolt > 240 && r.N(400) == 0 {
		w.bolt, w.boltAt = 0, r.N(256)
		w.thunder = 20 + r.N(130) // the further away it is, the later it is heard
	}
	if w.thunder > 0 {
		if w.thunder--; w.thunder == 0 {
			vol := 100
			if w.here.Inside() {
				vol = 60
			}
			w.g.Snd.Play("thunder", vol, w.boltAt/3-42)
			w.quake = 8
		}
	}
	if w.g.Blind {
		return
	}
	inside := w.here.Inside()
	if q := w.here.Spot; q != nil && q.Kind == "spring" && w.T%5 == 0 { // hot water
		w.spit(fMist, 74+r.N(112), q.Line+7+r.N(15), 1, r.In(-12, 12)+a.Wind*a.Way/8, 0, r.In(12, 30), 0, r.In(110, 180), px.Grey[7], 0)
	}
	if w.T%4 == 0 {
		min := w.Clock.Min()
		stove := a.Temp < 14 || min > 1020 && min < 1330 || min > 360 && min < 500
		var tree *Thing
		n := 0
		w.nearThings(func(t *Thing) {
			s := t.S
			switch {
			case len(s.Smoke) == 2 && stove && w.T%12 == 0:
				w.spit(fSmoke, t.X+s.Smoke[0]+r.In(-1, 1), t.Y, -s.Smoke[1], r.In(-6, 6), 0, r.In(34, 48), 0, r.In(150, 210), px.Grey[6], 0)
			case (t.Use == "fire" || s.Use == "fire") && (t.Piece == nil || !t.Piece.Off):
				high := 8
				if t.Piece != nil {
					high = 14
				}
				if r.P(46) {
					w.spit(fEmber, t.X+r.In(-6, 6), t.Y+1, high+r.N(5), r.In(-30, 30), 0, r.In(50, 150), 0, r.In(36, 130), 0, 0)
				}
				if !inside && r.P(24) {
					w.spit(fSmoke, t.X+r.In(-4, 4), t.Y, 22, r.In(-8, 8), 0, r.In(40, 60), 0, 130, px.Grey[4], 0)
				}
			case s.Name == "y_fountain":
				for range 2 {
					w.spit(fDrop, t.X+r.In(-3, 3), t.Y-8, 36, r.In(-46, 46), r.In(-16, 16), r.In(20, 80), 9, 90, px.Water[5], 0)
				}
			case leafy[s] && s.Sway > 0:
				if n++; r.N(n) == 0 {
					tree = t
				}
			}
		})
		if tree != nil && !inside {
			w.shed(tree)
		}
		if w.here.G != nil && w.T%8 == 0 {
			w.spray()
		}
	}
	h := w.hero
	if !inside && a.Temp < 3 && w.T%130 < 12 && w.T%4 == 0 && h.morph == nil { // his breath
		x, y := h.Px()
		d := 1
		if h.Dir == Left {
			d = -1
		}
		w.spit(fSteam, x+d*9, y, 8, d*36, 0, 12, 0, 50, px.Grey[7], 0)
	}
	if !inside && (a.Wind > 110 || w.season() == 2) && r.N(max(6, 60-a.Wind/5)) == 0 { // leaves from somewhere else
		w.leaf(w.camX-a.Way*r.In(120, 190), w.camY+r.In(-70, 110), r.In(20, 80))
	}
}

// leaf lets one fly, in the colours of the season.
func (w *World) leaf(x, y, z int) {
	r := w.rnd
	k, c := fLeaf, px.Leaf[r.In(3, 5)]
	switch w.season() {
	case 0:
		k, c = fPetal, px.Bloom[r.In(2, 4)]
	case 2:
		c = One(r, []uint8{px.Orange[2], px.Orange[3], px.Red[3], px.Gold[3]})
	case 3:
		return
	}
	if q := w.here.Spot; q != nil {
		y = q.Line + r.N(q.Deep+1)
	}
	w.spit(k, x, y, z, r.In(-20, 20), r.In(-8, 14), 0, 1, 420, c, 0)
}

// shed lets a tree lose something.
func (w *World) shed(t *Thing) {
	r, odds := w.rnd, 2+w.air.Wind/24
	switch w.season() {
	case 0:
		if t.S.Name == "n_cherry" || t.S.Name == "n_peach" || t.S.Name == "n_peach_plain" {
			odds += 26
		} else {
			return
		}
	case 2:
		odds += 14
	case 3:
		if w.air.White > 150 && r.P(2) { // snow slides from a branch
			for range 6 {
				w.spit(fDot, t.X+r.In(-7, 7), t.Y-1, r.In(18, 26), 0, 0, 0, 6, 80, px.Grey[7], 0)
			}
		}
		return
	}
	if r.P(odds) {
		f := t.S.F[0]
		w.leaf(t.X+r.In(-f.W/3, f.W/3), t.Y+r.In(-2, 5), r.In(f.AY/2, f.AY*4/5))
	}
}

// spray is the mist where water falls.
func (w *World) spray() {
	g, r := w.here.G, w.rnd
	if g.feet == nil {
		g.feet = [][2]int{}
		for y := 1; y < g.H; y++ {
			for x := range g.W {
				if g.At(x, y-1) == fall && g.At(x, y) != fall {
					g.feet = append(g.feet, [2]int{x, y})
				}
			}
		}
	}
	for _, f := range g.feet {
		x, y := f[0]*T8, f[1]*T8
		if abs(x-w.camX) < 180 && abs(y-w.camY) < 130 && r.P(24) {
			w.spit(fMist, x+r.N(8), y+r.In(0, 4), 2, r.In(-24, 24), r.In(0, 12), r.In(6, 26), 0, 90, px.Grey[7], 0)
			if r.P(50) {
				w.spit(fDrop, x+r.N(8), y+1, 2, r.In(-50, 50), r.In(-10, 26), r.In(60, 150), 10, 60, px.Water[5], 0)
			}
		}
	}
}

// ---- weather over the lit picture

// drawSky paints rain, snow, fog and everything that glitters in the air, in fine pixels. What is near is large and blurred, what is
// far small and slow; all of it takes the light of the place where it is, so that rain shows in the light of a lamp.
func (w *World) drawSky(v *View) {
	st, a, t := v.S, &w.air, w.T
	ox, oy := v.X*v.Zoom>>7, v.Y*v.Zoom>>7
	gust := a.gust(v.X>>4+80, v.Y>>4+40, t)
	side := w.here.Side() != nil
	white := px.RGB(255, 255, 255)
	ground := func(x, y int) bool { return int(v.C.Z[y>>1*ViewW+x>>1]) == y>>1 && !st.Only }

	if thick := a.Fog + a.Snow/6 + a.Rain/8 + a.Snow*a.Wind>>9; thick > 8 && v.Fancy || thick > 90 {
		top, line := 34*v.Zoom>>4, ViewH*2/3
		if s := w.here.Spot; s != nil {
			line = v.SY(s.Line)
		}
		drift := a.Blow >> 6
		st.Fog(func(x, y int) int {
			wx, wy := x+st.OX, y+st.OY
			n := noise(wx-drift, wy*2, 96, 53)*5/8 + noise(wx+drift/3, wy*3, 36, 54)*3/8
			d := thick * clamp(n*2-70, 30, 256) >> 8
			if side { // it lies on the ground and on the water
				d = d * clamp(300-abs(y-line)*3, 60, 256) >> 8
			}
			return min(d, 216)
		}, px.RGB(208, 215, 226), top)
	}
	if a.Rain > 6 {
		slant := clamp(gust/3+a.Way*10, -170, 170)
		for i := range 40 + a.Rain*2 {
			k := hash(i, 0, 51)
			deep := k & 3
			sp := 17 - deep*3
			long := (20-deep*4)*(110+a.Rain)>>8 + 2
			u := t*sp + k*5
			cyc := u / (H + 60)
			y := u - cyc*(H+60) - 30
			x := mod(hash(i, cyc, 52)-ox+y*slant>>8, W+60) - 30
			if x < 0 || x >= W || y < 0 || y >= H {
				continue
			}
			col := px.Mix(st.In(x>>1, y>>1, px.RGB(214, 228, 250)), px.RGB(190, 208, 240), 90)
			al := 60 + (3-deep)*30 + a.Rain/7
			for j := range long {
				st.Drop(x-j*slant>>8, y-j, 1, 1, col, al*(long-j)/long, 9999)
			}
		}
		for i := range a.Rain / 2 { // where it lands
			u := t + i*7
			cyc, age := u/14, u%14
			x, y := mod(hash(i, cyc, 55)-ox, W), mod(hash(i, cyc, 56)-oy, H)
			if !ground(x, y) || x < 4 || x > W-5 || y < 4 || y > H-4 {
				continue
			}
			col := px.Mix(st.In(x>>1, y>>1, px.RGB(214, 228, 250)), white, 40)
			if st.Wet[y>>1*ViewW+x>>1] > 150 {
				rr := 1 + age/2
				for b := 0; b < 256; b += 24 {
					st.Drop(x+px.Cos(b)*rr>>14, y+px.Sin(b)*rr>>15, 1, 1, col, 200-age*13, 9999)
				}
			} else if age < 8 {
				st.Drop(x, y-2+age/4, 1, 2, col, 190-age*20, 9999)
				st.Drop(x-1-age/3, y-3+age*age/14, 1, 1, col, 200-age*18, 9999)
				st.Drop(x+1+age/3, y-3+age*age/14, 1, 1, col, 200-age*18, 9999)
			}
		}
	}
	if a.Snow > 6 {
		for i := range 40 + a.Snow*3/2 {
			k := hash(i, 0, 57)
			deep := k & 3
			u := t*(11-deep*2)/8 + k
			cyc := u / (H + 20)
			y := u - cyc*(H+20) - 10
			x := mod(hash(i, cyc, 58)-ox*(6-deep)/6+px.Sin(t/(1+deep)+k)*(9-deep*2)>>14+a.Blow*(5-deep)>>5, W+20) - 10
			if x < 0 || x >= W || y < 0 || y >= H {
				continue
			}
			col := px.Mix(st.In(x>>1, y>>1, white), white, 70)
			if a.Wind > 110 && deep < 3 { // a storm draws them into streaks
				n := 3 + a.Wind/50 - deep
				for j := range n {
					st.Drop(x-j*a.Way*2, y-j*(4-deep)/3, 2, 2-deep/2, col, (200-deep*30)*(n-j)/n, 9999)
				}
				continue
			}
			switch deep {
			case 0:
				st.Puff(x, y, 4+k>>4&1, col, 210, 9999, false)
			case 1:
				st.Drop(x, y, 2, 2, col, 240, 9999)
			case 2:
				st.Drop(x, y, 2, 2, col, 150, 9999)
			default:
				st.Drop(x, y, 1, 1, col, 200, 9999)
			}
		}
	}
	if st.Only || !v.Fancy {
		return
	}
	w.glitter(v, ox, oy, ground)
}

// glitter: frost and snow in the sun, dust and pollen in warm air, fireflies, moths round the lamps.
func (w *World) glitter(v *View, ox, oy int, ground func(x, y int) bool) {
	st, a, t := v.S, &w.air, w.T
	season := w.season()
	if shine := max(a.Frost, b2i(season == 3)*(40+v.sunlit/2)); shine > 30 && a.Snow < 60 {
		for i := range 90 {
			k := hash(i, 3, 59)
			if tw := px.Sin(t*2+k) - 13400; tw > 0 {
				x, y := mod(hash(i, 1, 59)*5-ox, W), mod(hash(i, 2, 59)*3-oy, H)
				if ground(x, y) && st.Wet[y>>1*ViewW+x>>1] == 0 {
					st.Spark(x, y, 1+k>>5&1, 1, px.RGB(236, 246, 255), tw*shine>>12, 60, 9999)
				}
			}
		}
	}
	if season != 3 && v.sunlit > 110 && a.Rain < 10 {
		col := px.RGB(255, 244, 196)
		for i := range 40 {
			k := hash(i, 4, 60)
			x := mod(hash(i, 5, 60)-ox+a.Blow>>5+px.Sin(t/3+k)*14>>14, W)
			y := mod(hash(i, 6, 60)-oy-t/(7+k&3)+px.Sin(t/4+k*3)*9>>14, H)
			if s := st.Shaded(x>>1, y>>1); s < 110 {
				st.Spark(x, y, 1+k>>6&1, 1+k>>6&1, col, (90+px.Sin(t+k)*70>>14)*(110-s)/110*v.sunlit>>8, 0, 9999)
			}
		}
	}
	if dark := v.Dark; dark > 120 && a.Rain < 20 && a.Temp > 12 {
		if season == 1 || season == 0 {
			col := px.RGB(196, 255, 110)
			for i := range 34 {
				k := hash(i, 7, 60)
				x := mod(hash(i, 8, 60)*3-ox+px.Sin(t/3+k)*26>>14+px.Sin(t/5+k*7)*18>>14, W)
				y := mod(hash(i, 9, 60)*3-oy+px.Cos(t/4+k*3)*15>>14, H)
				if y >= 2*st.Sink { // not below the surface
					continue
				}
				if r, g, _ := st.LightAt(x>>1, y>>1); r+g > 420 || w.here.G != nil && !w.wild(v, x, y) {
					continue
				}
				if b := px.Sin(t+k) + 3000; b > 0 {
					n := b * dark >> 14
					st.Spark(x, y, 2, 2, col, min(n*2, 256), min(n*2, 256), 9999)
					st.Halo(x>>1, y>>1, 18, col, n/3)
				}
			}
		}
		for i, l := range v.lamps {
			if i > 7 || l.H < 16*v.Zoom>>4 || l.A < 70 {
				continue
			}
			for j := range 3 {
				k := i*90 + j*71
				r := (6 + j*3) * v.Zoom >> 3
				x := 2*l.X + px.Cos(t*(3+j)+k)*r>>14 + px.Sin(t*5+k)*r>>16
				y := 2*(l.Y-l.H) + px.Sin(t*(2+j)+k*3)*r*3>>16
				n := 1 + (t/4+j)&1
				st.Drop(x, y, n, 3-n, px.RGB(238, 226, 200), 220, 9999)
			}
		}
	}
}

// wild tells whether a point of the lit picture shows grass, wood or water.
func (w *World) wild(v *View, x, y int) bool {
	px, py := v.Point(x, y)
	k := w.here.G.At(px/T8, py/T8)
	return green(k) || wet(k)
}
