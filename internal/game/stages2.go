package game

import (
	"math"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The five scenes of the title. Columns and rows are those of the picture, 320 x 180; x and z are points of the ground.

// thing is something that stands in a scene and stays there.
type thing struct {
	name     string
	col, row float32
	n        int
}

func (q *stage) stand(l []thing) {
	for _, t := range l {
		q.put(t.name, t.col, t.row, t.n)
	}
}

// guest is somebody at a column and a row.
func (q *stage) guest(name string, col, row float32, n int) *mime {
	x, z := px.Place(col, row)
	return q.friend(name, x, z, n)
}

// star is Clawd himself, in clothes that suit the place and in the colour that he has in the world of the player.
func (q *stage) clad(look string) Outfit {
	o := LookOf(look).Outfit
	if h := q.g.heads(false)[clamp(q.g.Set.Last, 1, Slots)]; h != nil {
		o.Skin = h.Wear.Skin
	}
	return o
}

// starlight: what is there before anybody lights a lamp.
func (q *stage) starlight() {
	q.d.Moon = px.Beam{X: -.34, Y: .62, Z: .70, Col: shine(140, 160, 255), Floor: .42, On: .5}
	q.d.Amb = [3]float32{.150, .165, .330}
}

func tint(i uint8) uint32 { return px.Pal[i] & 0xFFFFFF }

func grain(x, z float32, m, n, seed int) float64 { // noise, 0..1
	return float64(noise(int(x*float32(m))+9000, int(z*float32(m))+9000, n, seed)) / 255
}

func cell(v, n float32) int { return int(math.Floor(float64(v / n))) }

// ---- what somebody does

// sips: a mug in his hands, and now and then something to laugh about.
func (m *mime) sips(first int) *mime {
	return m.does(func(s *S) {
		s.Wait(first)
		for {
			m.shows(s, "mug", s.W.rnd.In(140, 260))
			m.shows(s, "sip", 54)
			m.shows(s, "mug", s.W.rnd.In(60, 160))
			s.Wait(s.W.rnd.In(60, 200))
			if s.W.rnd.P(45) {
				m.laughs(s)
			}
		}
	})
}

func (m *mime) laughs(s *S) {
	m.hop = 16
	m.look = "laugh"
	s.Wait(18)
	m.hop = 16
	s.Wait(74)
	m.look = ""
}

// dozes: a sleeping cat. Its side goes up and down; an ear moves when something can be heard.
func (m *mime) dozes() *mime {
	m.beat, m.wink = 0, 1<<30
	return m.does(func(s *S) {
		for i := 1; ; i++ {
			m.shows(s, "in", 78)
			if i%5 == 0 {
				m.shows(s, "ear", 7)
				s.Wait(9)
				m.shows(s, "ear", 7)
			}
			if i%3 == 0 {
				m.q.fly(&m.Actor, "zz")
			}
			s.Wait(82)
		}
	})
}

// swishes: a cat that sits and looks, and its tail does not sit still.
func (m *mime) swishes() *mime {
	return m.does(func(s *S) {
		for {
			s.Wait(s.W.rnd.In(120, 340))
			for range s.W.rnd.In(1, 3) {
				m.shows(s, "tail", 26)
				s.Wait(26)
			}
		}
	})
}

// peers: an owl turns its head to one side and to the other.
func (m *mime) peers() *mime {
	return m.does(func(s *S) {
		for {
			s.Wait(s.W.rnd.In(160, 380))
			m.shows(s, One(s.W.rnd, []string{"left", "right"}), s.W.rnd.In(70, 150))
		}
	})
}

// creeps: a snail goes a little way and comes back; that takes the whole evening.
func (m *mime) creeps(far float32) *mime {
	from := m.X
	return m.does(func(s *S) {
		for {
			for _, to := range []int{from + int(far*256), from} {
				s.A.Dir = Right
				if to < s.A.X {
					s.A.Dir = Left
				}
				for abs(to-s.A.X) > 3 {
					s.A.X += sgn(to-s.A.X) * 3
					s.Wait(1)
				}
				m.shows(s, "in", 160)
				s.Wait(90)
			}
		}
	})
}

// drones: the frog. When Clawd plays or sings, it sings along; else it thinks.
func (m *mime) drones() *mime {
	return m.does(func(s *S) {
		for i := 0; ; i++ {
			if jams[m.q.hero.set] == "" {
				s.Wait(20)
				if s.W.rnd.P(3) {
					m.laughs(s)
				}
				continue
			}
			m.look = "sing"
			if i%4 == 0 {
				m.q.fly(&m.Actor, "note")
			}
			s.Wait(28)
			m.look = ""
			s.Wait(20)
		}
	})
}

// floats: up and down with the water, and slowly to and fro.
func (m *mime) floats(far float32, period int) *mime {
	from, up := m.X, m.lift
	m.beat, m.c.Thin = 0, true
	return m.does(func(s *S) {
		for {
			t := m.q.t + m.off*7
			m.X = from + int(far*256*swell(t, period))
			m.lift = up + float32(b2i(t%132 < 66))
			s.Wait(1)
		}
	})
}

// ---- the camp by the lake: he makes a fire, and they sit round it until it is late

func (q *stage) camp() {
	d := q.begins(105, 1)
	q.lit = 52 // the third stroke of kindle
	q.nightLake()
	q.falling()
	d.Ground(clearing)
	q.starlight()
	q.stand([]thing{{"n_pine", 18, 112, 2}, {"n_pine", 302, 111, 2}, {"n_pine2", 52, 109, 2}, {"n_pine2", 268, 109, 2}, {"n_pine", -6, 121, 2}, {"n_pine", 326, 121, 2}})
	x, z := px.Place(92, 119)
	in := q.lamp(x, 10, z-8, shine(255, 186, 100), 1.0, 26).soft().goes(q.lit+34, 24)
	tent := q.put("y_tent", 92, 119, 2)
	tent.Kind, tent.Lamp = px.CardTent, in.Flame
	left, right := q.put("n_log", 104, 137, 3), q.put("n_log", 222, 139, 3)
	right.Flip = true
	q.tufts([3]int{40, 133, 3}, [3]int{66, 126, 2}, [3]int{132, 118, 2}, [3]int{186, 116, 2}, [3]int{248, 121, 2}, [3]int{290, 136, 3}, [3]int{20, 150, 4}, [3]int{304, 153, 4}, [3]int{150, 113, 2}, [3]int{214, 113, 2}, [3]int{70, 112, 2})

	_, z = px.Place(160, 150)
	low, high := px.Get("st_fire"), px.Get("y_campfire")
	fire := &px.Card{Pic: low.F[0], Z: z, N: 4, Thin: true}
	d.Cast = append(d.Cast, fire)
	flame := q.lamp(0, 13, z-2, shine(255, 182, 112), 4.0, 74).goes(q.lit, 46)
	flame.Size = 2.6
	q.lamp(0, 26, z-46, shine(255, 180, 120), 1.15, 130).soft().goes(q.lit+8, 60)

	wear := q.clad("beanie")
	if h := q.g.heads(false)[clamp(q.g.Set.Last, 1, Slots)]; h != nil && (h.Wear.Hat != "" || h.Wear.Suit != "") {
		wear = h.Wear // round the fire he wears what the player has given him
	}
	x, z = px.Place(198, 150)
	q.hero = q.crab(wear, x, z, 4)
	q.friend("k_otto", 0, z, 3).sits(left, 2.4, 6).sips(q.lit + 150)
	q.friend("k_fern", 0, z, 3).left().sits(right, 5.8, 6).drones()
	q.guest("k_hoot", 262, 124, 2).left().peers()
	q.guest("k_kernel_sleep", 92, 152, 4).dozes()
	q.guest("k_moss", 268, 150, 3).creeps(9)

	log := func(s *S) { // puts something on the fire
		s.Look(Left)
		s.Set("throw")
		s.Wait(16)
		q.embers(320, 284, 26, 18)
		q.hark("puff", 34, 0)
		flame.wild = .12
		s.Wait(30)
		flame.wild = .05
		s.A.set = ""
	}
	q.hero.does(func(s *S) {
		s.Look(Left)
		if !q.bright {
			s.Do("kindle")
			s.Look(Front)
			s.Wait(60)
			s.Do("wave")
			s.Wait(40)
		}
		for i := 0; ; i++ {
			s.Look(Front)
			switch i % 6 {
			case 0:
				s.Loop("guitar", 1120)
			case 1:
				s.Wait(40)
				s.Do("wave")
				s.Loop("sitdrink", 700)
			case 2:
				log(s)
				s.Wait(70)
				s.Do("happy")
			case 3:
				q.wish()
				s.Do("pointup")
				s.Loop("stargaze", 720)
			case 4:
				s.Loop("sing", 620)
			case 5:
				s.Loop("sit", 420)
				s.Do("yawn")
				log(s)
			}
			s.Wait(90)
		}
	})
	q.live = func() {
		q.heaven()
		k := q.t - q.lit
		switch {
		case k < 0:
			fire.Pic = low.F[0]
		case k < 26:
			fire.Pic = low.F[1+k/6&1]
		case k < 58:
			fire.Pic = low.F[3+k/6&1]
		default:
			fire.Pic = high.At(q.t)
		}
		if k == 0 {
			q.embers(320, 290, 34, 14)
			q.hark("puff", 50, 0)
		}
		if k > 40 && q.rnd.N(9) == 0 {
			q.embers(320, 256, 1, 16)
		}
		if k > 300 && q.rnd.N(1400) == 0 {
			q.wish()
		}
		flame.X = .7 * flicker(q.t*2) // the shadows are not quite still
	}
	q.over = func() {
		on := q.on(q.lit+20, 90)
		q.plume(320, 236, 150, 26, 16, 340, px.RGB(150, 140, 190), .16, on)
		q.glowworms(16, 20, 620, 196, 300, on)
		q.dust(34, on)
	}
	q.hears = func(h *hearing) {
		h[hFire], h[hCrickets], h[hWater], h[hOwl] = int(66*q.on(q.lit, 60)), 50, 10, 24
	}
}

// clearing: grass, trodden bare round the fire.
func clearing(x, z, _ float32) (uint32, int, uint32) {
	n, n2 := grain(x, z, 3, 40, 21), grain(x, z, 3, 13, 25)
	e := math.Hypot(float64(x), float64(z)-150) + 16*(n-.5) + 7*(n2-.5)
	id := hash(cell(x, 3), cell(z, 3), 3)
	if e < 50 {
		c := tint(px.Earth[3])
		if n2 >= .55 {
			c = px.Mix(c, tint(px.Earth[2]), 130)
		}
		if id%23 == 0 {
			c = tint(px.Stone[3])
		}
		return c, 0, 0
	}
	c := tint(px.Grass[2])
	if n2 >= .5 {
		c = px.Mix(c, tint(px.Grass[1]), 130)
	}
	if e < 54 {
		c = px.Mix(c, tint(px.Earth[2]), 120)
	}
	if id%7 == 0 {
		c = px.Mix(c, tint(px.Grass[3]), 120)
	}
	if id%89 == 0 {
		c = tint([3]uint8{px.Gold[5], px.Pink[4], px.Grey[7]}[id%3])
	}
	return c, 0, 0
}

// ---- at home in the snow: he claps his claws, and one light after the other goes on

func (q *stage) room() {
	d := q.begins(118, 3)
	q.lit, q.step = 40, "step_wood"
	xmas := q.w.Clock.Today().M == 12
	d.Ground(planks)
	d.Moon = px.Beam{X: -.10, Y: .50, Z: .86, Col: shine(150, 184, 255), Floor: 1.7, On: 1, Spec: .35}
	d.Amb = [3]float32{.290, .225, .270}
	flakes := q.village()

	x, z := px.Place(62, 121)
	hearth := q.lamp(x, 11, z-13, shine(255, 160, 84), 4.2, 64).goes(q.lit, 40)
	hearth.Size, hearth.Spec, hearth.low, hearth.wild = 3, .35, .24, .07
	x, z = px.Place(303, 125.5)
	tall := q.lamp(x, 33, z-5, shine(255, 200, 124), 3.4, 72).goes(q.lit+16, 5)
	tall.Size, tall.Spec, tall.wild = 3, .35, .01
	q.lamp(10, 56, 70, shine(255, 190, 130), 2.1, 100).soft().goes(q.lit+10, 40)
	x, z = px.Place(160, 119)
	q.lamp(x, 44, z-16, shine(255, 190, 120), .9, 90).soft().goes(q.lit+20, 40)
	x, z = px.Place(216, 122)
	tree := q.lamp(x, 24, z-9, shine(255, 176, 130), .7, 34).soft().goes(q.lit+34, 8)
	tree.wild = .02

	q.put("st_wall", 160, 119, 2).Kind = px.CardWall
	q.put("u_bookshelf_wide", 10, 120.5, 2).Thin = true
	c := q.put("u_fireplace", 62, 121, 2)
	c.Thin, c.Less, c.Lamp = true, .45, hearth.Flame
	q.put("u_lamp", 303, 125.5, 3).Lamp = tall.Flame
	sofa, chair := q.put("u_sofa_red", 266, 127, 3), q.put("u_armchair", 28, 143, 3)
	chair.Flip = true
	if xmas {
		q.put("u_xmas", 216, 122, 2).Lamp = tree.Flame
		q.put("u_presents", 226, 140, 3)
	} else {
		q.put("u_plant_palm", 216, 122, 2)
		q.put("u_stool", 226, 137, 3)
	}
	q.bulbs(204, 52, 58, 122, 62, 8, 7, q.lit+26)
	q.bulbs(204, 198, 62, 268, 56, 8, 7, q.lit+30)

	look := "pajama"
	if xmas {
		look = "winter"
	}
	x, z = px.Place(160, 152)
	q.hero = q.crab(q.clad(look), x, z, 4)
	q.friend("k_otto", 0, z, 3).left().sits(sofa, -7.2, 7).sips(q.lit + 170)
	q.friend("k_fern", 0, z, 3).left().sits(sofa, 10.8, 8).drones()
	hoot := q.friend("k_hoot", 0, z, 3).sits(chair, 1.6, 9)
	hoot.look = "read"
	hoot.does(func(s *S) {
		for {
			s.Wait(s.W.rnd.In(260, 420))
			hoot.look = "page"
			q.noise(s.A, "page")
			s.Wait(16)
			hoot.look = "read"
		}
	})
	q.guest("k_kernel_sleep", 104, 152, 4).left().dozes()

	q.hero.does(func(s *S) {
		if !q.bright {
			s.Wait(22)
			s.Do("clap")
			s.Do("happy")
			s.Wait(50)
			s.Do("wave")
			s.Wait(30)
		}
		for i := 0; ; i++ {
			s.Look(Front)
			switch i % 6 {
			case 0:
				s.Loop("dance", 480)
				s.Do("bow")
			case 1:
				s.Loop("mug", 560)
			case 2: // looks out at the snow
				s.Look(Away)
				s.Wait(420)
				s.Look(Front)
				s.Do("wave")
			case 3:
				s.Loop("read", 700)
			case 4:
				s.Loop("dance2", 420)
			case 5:
				s.Loop("violin", 900)
			}
			s.Wait(100)
		}
	})
	q.live = func() {
		flakes()
		switch q.t {
		case q.lit, q.lit + 34:
			q.hark("click", 40, 0)
		case q.lit + 16:
			q.hark("click", 60, 60)
		}
		if q.t > q.lit+40 && q.rnd.N(16) == 0 {
			q.embers(124, 226, 1, 14)
		}
	}
	q.over = func() { q.dust(46, q.on(q.lit+10, 90)) }
	q.hears = func(h *hearing) {
		h[hFire], h[hRoof], h[hSnow], h[hMuffle] = 34+int(22*q.on(q.lit, 60)), 40, 34, 0
	}
}

// planks of the floor, and a round rug.
func planks(x, z, _ float32) (uint32, int, uint32) {
	if p := math.Hypot(float64(x), float64(z)-116); p < 44 {
		ring := min(5, int(p/7.4))
		c := [6]uint8{px.Red[3], px.Sand[4], px.Red[3], px.Red[2], px.Sand[4], px.Red[2]}[ring]
		if a := math.Atan2(float64(z)-116, float64(x)); ring == 3 && int((a/(2*math.Pi)+.5)*22)&1 == 0 {
			c = px.Gold[4]
		}
		return tint(c), 0, 0
	}
	u := cell(x+400, 13)
	at := z + float32(hash(u, 2, 2)%90)
	id := hash(u, cell(at, 70), 31)
	c := tint(px.Wood[3+b2i(id%3 == 0)])
	if id%5 == 1 {
		c = px.Mix(tint(px.Wood[3]), tint(px.Wood[2]), 90)
	}
	if x+400-float32(u)*13 < .9 || at-float32(cell(at, 70))*70 < 1.2 {
		c = tint(px.Wood[2])
	}
	return c, (id & 255) * 4 / 5, 0
}

// village is what one sees through the round window: a small moon, the houses down there under their snow. What it gives lets more snow fall.
func (q *stage) village() func() {
	b := q.d.Back
	dark := []hue{{0, px.RGB(8, 10, 34)}, {.22, px.RGB(13, 22, 60)}, {.42, px.RGB(22, 40, 92)}, {.62, px.RGB(38, 66, 126)}, {.80, px.RGB(68, 104, 160)}, {1, px.RGB(126, 160, 198)}}
	const x0, x1 = 240, 400
	for y := range 2 * q.d.Edge {
		for x := x0; x < x1; x++ {
			d := math.Hypot(float64(x/2)-171.5, float64(y/2)-71.5) - 7
			v := float64(clamp(y/2-58, 0, 60))/60*.42 + math.Exp(-max(0, d)/13)*.55
			c := hueAt(dark, .16+.8*(math.Floor(min(1, v)*20)+.5)/20)
			if d <= 0 {
				c = px.RGB(250, 244, 222)
			}
			b.P[y*W+x] = c
		}
	}
	for i := range 40 {
		x, y := 2*(125+hash(i, 1, 3)%70), 2*(58+hash(i, 2, 3)%30)
		b.P[y*W+x] = px.Mix(b.P[y*W+x], px.RGB(255, 250, 236), 140)
	}
	for _, h := range [2]struct {
		at, a int
		b     float64
		col   uint32
	}{{0, 9, 61, px.RGB(112, 140, 196)}, {3, 6, 33, px.RGB(150, 176, 220)}} {
		for x := x0; x < x1; x++ {
			for y := 200 + h.at*4 - int(float64(h.a*2)*math.Sin(float64(x)/h.b+float64(h.at))); y < 2*q.d.Edge; y++ {
				b.P[y*W+x] = h.col
			}
		}
	}
	glass := px.Ramps["glass"][0]
	for _, h := range []thing{{"b2_cottage", 141, 104, 2}, {"b2_teahouse", 184, 107, 2}} {
		f := px.Get(h.name).F[0]
		for i := range f.W / 2 {
			top := -1
			for j := range f.H / 2 {
				v := f.Get(2*i, 2*j)
				if v == 0 {
					continue
				}
				if top < 0 {
					top = j
				}
				if j < top+3 && top < f.H*31/100 { // snow on whatever looks up
					v = px.Grey[7-b2i(j == top+2)]
				}
				c := tint(v)
				if v >= glass && v < glass+3 {
					c = px.RGB(255, 200, 112)
				} else {
					c = px.Mix(px.RGB(int(c&255)*16/118, int(c>>8&255)*28/118, int(c>>16&255)*66/118), px.RGB(16, 28, 66), 30)
				}
				for k := range 4 {
					x, y := int(h.col)*2+(i-f.AX/2)*2+k&1, int(h.row)*2+(j-f.AY/2)*2+k>>1
					if x >= 0 && x < W && y >= 0 && y < 2*q.d.Edge {
						b.P[y*W+x] = c
					}
				}
			}
		}
	}
	softened(b, 2*q.d.Edge, 30)
	const wx, wy, ww, wh = 264, 126, 112, 110
	still := make([]uint32, ww*wh)
	for y := range wh {
		copy(still[y*ww:(y+1)*ww], b.P[(wy+y)*W+wx:])
	}
	return func() {
		for y := range wh {
			copy(b.P[(wy+y)*W+wx:(wy+y)*W+wx+ww], still[y*ww:(y+1)*ww])
		}
		for i := range 60 {
			n := 1 + b2i(i%3 != 0)
			y := (hash(i, 6, 78)%(wh*16) + q.t*(5+hash(i, 8, 78)%5)*n) % (wh * 16) / 16
			x := (hash(i, 7, 78)%ww + int(5*swell(q.t+i*53, 300)) + ww - q.t/9%ww) % ww
			for k := range n * n {
				if u, v := x+k%n, y+k/n; u < ww && v < wh {
					b.P[(wy+v)*W+wx+u] = px.RGB(236, 240, 252)
				}
			}
		}
	}
}

// ---- the stall at night: when the bell rings, it is open

func (q *stage) stall() {
	d := q.begins(105, 1)
	q.lit = 44
	q.nightLake()
	q.falling()
	d.Ground(clearing)
	q.starlight()
	q.stand([]thing{{"n_pine", 22, 112, 2}, {"n_oak2", 292, 112, 2}, {"n_pine2", 62, 109, 2}, {"n_pine2", 250, 108, 2}, {"n_pine", -8, 121, 2}})

	red := shine(255, 164, 104)
	x, z := px.Place(76, 136)
	one := q.lamp(x, 29, z-1, red, 2.6, 60).goes(q.lit, 14)
	q.put("y_lamp_red", 76, 136, 3).Lamp = one.Flame
	x, z = px.Place(244, 136)
	two := q.lamp(x, 29, z-1, red, 2.6, 60).goes(q.lit+12, 14)
	q.put("y_lamp_red", 244, 136, 3).Lamp = two.Flame
	one.Size, two.Size = 2.8, 2.8
	x, z = px.Place(160, 141)
	own := q.lamp(x, 20, z-14, shine(255, 200, 132), .62, 60).soft().goes(q.lit+22, 16)
	q.lamp(0, 46, 84, shine(255, 190, 130), 1.5, 110).soft().goes(q.lit+6, 60)
	q.put("st_stall", 160, 141, 3).Lamp = own.Flame
	s1, s2 := q.put("d_stool", 90, 150, 4), q.put("d_stool", 235, 151, 4)
	q.tufts([3]int{34, 128, 2}, [3]int{18, 142, 3}, [3]int{66, 121, 2}, [3]int{256, 120, 2}, [3]int{300, 132, 3}, [3]int{308, 152, 4}, [3]int{10, 153, 4})
	q.bulbs(400, 18, 54, 112, 70, 13, 7, q.lit+24)
	q.bulbs(400, 208, 70, 302, 54, 13, 7, q.lit+34)

	q.hero = q.crab(q.clad("chef"), x, z-.1, 3)
	const up = 7 // his feet, behind the counter
	q.hero.lift, q.hero.c.Clip, q.hero.c.Line, q.hero.c.Thin = up, true, 10, true
	q.friend("k_otto", 0, z, 4).sits(s1, 0, 8).sips(q.lit + 160)
	q.friend("k_fern", 0, z, 4).left().sits(s2, 0, 8).drones()
	q.guest("k_kernel_sit", 130, 152, 4).swishes()
	q.guest("k_moss", 285, 147, 3).left().creeps(-9)
	q.guest("k_hoot", 48, 143, 3).peers()
	dog := q.guest("i_dog", 196, 153, 3).left()
	dog.lift = 5
	wag := func(s *S, n int) {
		for range n {
			dog.shows(s, "wag", 7)
			s.Wait(7)
		}
	}
	dog.does(func(s *S) {
		s.Wait(q.lit + 60)
		for {
			wag(s, 9)
			s.Wait(s.W.rnd.In(120, 300))
			if s.W.rnd.P(40) {
				dog.hop = 16
				s.Wait(20)
			}
		}
	})
	steam := 0
	q.hero.does(func(s *S) {
		m := q.hero
		if m.lift = up; !q.bright {
			m.lift = up - 26 // he is still looking for something down there
			s.Wait(q.lit + 8)
			for t := range 16 { // and there he is
				m.lift = up - 26 + float32(t+1)*26/16 + 3*float32(px.Sin(t*8))/16384
				s.Wait(1)
			}
			m.lift = up
			s.Do("cheer")
			s.Wait(20)
		}
		for i := 0; ; i++ {
			switch i % 7 {
			case 0, 4:
				steam = 200
				s.Loop("wok", 420)
			case 1:
				s.Do("taste")
				s.Do("wave")
			case 2:
				s.Loop("chop", 260)
			case 3:
				s.Do("serve")
				s.Look(One(s.W.rnd, []int{Left, Right}))
				s.Do("give")
				s.Look(Front)
				q.cast[1+i%2].hop = 16
			case 5:
				s.Loop("stir", 380)
			case 6:
				s.Loop("sing", 420)
			}
			s.Wait(40)
		}
	})
	q.live = func() {
		q.heaven()
		switch k := q.t - q.lit; k {
		case 0:
			q.hark("bell", 60, 0)
		case 12:
			q.hark("click", 40, 40)
		}
		if q.t > 500 && q.rnd.N(1500) == 0 {
			q.wish()
		}
		steam = max(0, steam-1)
	}
	q.over = func() {
		on := q.on(q.lit+20, 60)
		more := on * (1 + min(float32(steam)/60, 1))
		q.plume(272, 246, 84, 14, 10, 260, px.RGB(255, 220, 180), .16, more)
		q.plume(362, 248, 80, 12, 9, 300, px.RGB(255, 220, 180), .13, on)
		q.glowworms(9, 20, 620, 200, 300, on)
		q.dust(34, on)
	}
	q.hears = func(h *hearing) {
		on := q.on(q.lit, 60)
		h[hCrowd], h[hFire], h[hCrickets], h[hWater] = int(22*on), int(34*on), 44, 8
	}
}

// ---- the hot spring in the snow: somebody comes up out of the steam

const poolX, poolZ, poolW, poolD = 0, 150, 80, 42

func (q *stage) spring() {
	d := q.begins(105, 3)
	q.lit, q.step = 40, "step_snow"
	q.nightLake()
	d.Ground(q.snowfield)
	d.Moon = px.Beam{X: -.30, Y: .62, Z: .72, Col: shine(150, 172, 255), Floor: .55, On: .5}
	d.Amb = [3]float32{.190, .205, .385}

	house := q.lampPair(26, 64, 113, q.lit-14)
	q.put("st_teahouse", 44, 113, 2).Lamp = house.Flame
	q.stand([]thing{{"st_pine", 300, 111, 2}, {"st_pine2", 268, 109, 2}, {"st_pine", 328, 120, 2}, {"st_pine2", 98, 108, 2}})
	rock := func(i int, deg float64, n int, wide, deep float64) {
		a := deg * math.Pi / 180
		q.set([4]string{"st_rock2", "st_rock1", "st_rock3", "st_rock1"}[i&3], float32(poolW*wide*math.Cos(a)), float32(poolZ+poolD*deep*math.Sin(a)), n)
	}
	for i, a := range [11]float64{8, 24, 40, 56, 74, 92, 110, 128, 146, 164, 180} { // behind the water
		rock(i, a, 2+b2i(i%3 == 0), 1.06, 1.12)
	}
	for i, a := range [4]float64{200, 218, 322, 340} {
		rock(i+1, a, 3, 1.05, 1.08)
	}
	var lamps [2]*glimmer
	for i, x := range [2]float32{-88, 88} {
		l := q.lamp(x, 12, 178-6, shine(255, 190, 112), 3.3, 70).goes(q.lit+i*14, 16)
		l.Size, l.Spec = 2.4, 1.1
		c := q.set("st_lantern", x, 178, 4)
		c.Near, c.Lamp = .70, l.Flame
		lamps[i] = l
	}
	q.lamp(-16, 40, 84, shine(255, 200, 150), 2.3, 100).soft().goes(q.lit+6, 60)

	q.hero = q.crab(Outfit{Hat: "towel", Skin: q.clad("plain").Skin}, 0, 142, 4).bathes(5)
	otto := q.friend("k_otto_float", -50, 150, 3)
	otto.floats(9, 1900)
	q.friend("k_fern", 46, 158, 3).left().bathes(3).drones()
	q.friend("d_duck", 30, 122, 4).floats(5, 1300)
	q.friend("d_bucket", -24, 121, 3).floats(3, 1700)
	q.friend("k_kernel_sit", -66, 118, 4).swishes()
	q.friend("k_hoot", 70, 121, 4).left().peers()
	q.friend("k_pagu", 62, 196, 2).beat = 260

	q.hero.does(func(s *S) {
		m := q.hero
		if m.lift = -5; !q.bright {
			m.lift = -24 // under the water
			for range 5 {
				s.Wait((q.lit + 4) / 5)
				q.spit(fRing, 320+q.span(-16, 16), 288, 0, -.3, 26, 2, px.RGB(214, 240, 255))
			}
			q.hark("splash", 60, 0)
			for range 26 {
				q.spit(fDrop, 320+q.span(-34, 34), 284, q.span(-1.4, 1.4), q.span(-3.2, -1.2), 60, 2, px.RGB(206, 236, 246))
			}
			for t := range 14 {
				m.lift = -24 + float32(t+1)*19/14 + 4*float32(px.Sin(t*9))/16384
				s.Wait(1)
			}
			m.lift = -5
			s.Do("shake")
			s.Wait(10)
		}
		for i := 0; ; i++ {
			switch i % 6 {
			case 0:
				s.Loop("soak", 760)
			case 1:
				s.Do("wave")
				s.Wait(60)
			case 2:
				s.Loop("scrub", 260)
			case 3:
				s.Loop("sing", 620)
			case 4:
				s.Loop("soak", 420)
				s.Do("lookup")
			case 5:
				s.Do("stretch")
			}
			s.Wait(50)
		}
	})
	q.live = func() {
		q.heaven()
		d.Own(q.t, 4, q.ripples)
		if q.t == q.lit || q.t == q.lit+14 {
			q.hark("click", 36, (q.t-q.lit)*12-80)
		}
		otto.look = ""
		if (q.t+300)%700 < 40 && q.t%20 < 10 { // he swims a little
			otto.look = "kick"
		}
	}
	q.over = func() {
		for i := range 110 {
			f := (hash(i, 1, 66)%420 + q.t) % 420
			t := float64(f) / 420
			x := 130 + hash(i, 2, 66)%390 + int(18*math.Sin(t*5+float64(i)))
			y := 300 - int(170*t) - hash(i, 3, 66)%34
			warm := max(0, 1-float64(min(abs(x-83), abs(x-557)))/130) * float64(min(lamps[b2i(x > W/2)].Now, 1))
			a := .085 * (1 - t*.7) * min(1, t*7, (1-t)*5)
			d.Puff(x, y, 7+int(17*t), px.Mix(px.RGB(186, 200, 232), px.RGB(255, 220, 172), int(warm*256)), int(a*256))
		}
		n := 210
		if q.g.Set.Calm {
			n = 90
		}
		q.flakes(n)
	}
	q.hears = func(h *hearing) { h[hWater], h[hSnow], h[hWind], h[hOwl] = 46, 22, 12, 20 }
}

// lampPair: two windows of the same house.
func (q *stage) lampPair(a, b, row float32, at int) *glimmer {
	var l *glimmer
	for _, col := range [2]float32{a, b} {
		x, z := px.Place(col, row)
		l = q.lamp(x, 18, z-8, shine(255, 196, 120), 1, 34).soft().goes(at, 12)
	}
	l.wild = .01
	return l
}

// snowfield, with the pool in its middle.
func (q *stage) snowfield(x, z, k float32) (uint32, int, uint32) {
	d := pool(x, z)
	n := grain(x, z, 2, 30, 21)
	if d < 1 {
		c := [3]uint32{px.RGB(52, 122, 132), px.RGB(46, 108, 122), px.RGB(60, 136, 140)}[q.ring(x, d, n)%3]
		if d >= .93 {
			c = px.RGB(28, 62, 82)
		}
		return c, 140, q.ripples(x, z, k, 0)
	}
	switch {
	case d < 1.10:
		return px.RGB(150, 160, 190), 0, 0
	case n+.25*grain(x, z, 3, 13, 25) < .72:
		return px.RGB(226, 232, 244), 0, 0
	}
	return px.RGB(204, 214, 234), 0, 0
}

// pool: 0 in its middle, 1 at its rim.
func pool(x, z float32) float64 {
	return math.Hypot(float64(x-poolX)/poolW, float64(z-poolZ)/poolD)
}

func (q *stage) ring(x float32, d, n float64) int {
	return int(d*7 + math.Sin(float64(x)/11+float64(q.t)/70)*.5 + n*1.2 + 90 - float64(q.t%25200)/280)
}

// ripples: the water shines a little of itself, in rings that go outwards.
func (q *stage) ripples(x, z, _ float32, _ uint32) uint32 {
	d := pool(x, z)
	c := [3]int{12, 42, 56}
	if q.ring(x, d, grain(x, z, 2, 30, 21))%3 == 2 {
		c = [3]int{20, 56, 68}
	}
	e := int((.55 + .45*max(0, 1-d)) * 256)
	return px.RGB(c[0]*e>>8, c[1]*e>>8, c[2]*e>>8)
}

// ---- the pier: he lights his lantern, and those on the water answer, one after the other

// ship is a lantern that swims on the lake.
type ship struct {
	c    *px.Card
	l    *glimmer
	k    float32
	x    float32
	seed int
}

// kite is a lantern of paper that rises into the sky.
type kite struct {
	x, y float32 // on the screen
	n    int
	seed int
	free bool // Clawd has let it go
}

const pierX, pierZ = 54, 262

func (q *stage) pier() {
	d := q.begins(105, 1)
	q.lit, q.step = 52, "step_wood"
	q.nightLake()
	q.falling()
	d.Ground(q.lake)
	q.starlight()
	for _, x := range [2]float32{-52, 52} {
		for _, z := range [3]float32{258, 200, 146} {
			q.set("st_post", x, z, 2+b2i(z < 170))
		}
	}
	x, z := float32(-30), float32(134)
	own := q.lamp(x, 10, z+3, shine(255, 190, 110), 3.7, 70).goes(q.lit, 26)
	own.Spec = .5
	c := q.set("q_lantern", x, z, 4)
	c.Near, c.Lamp = .70, own.Flame
	q.lamp(-20, 46, 84, shine(255, 196, 140), 1.35, 100).soft().goes(q.lit+6, 60)

	r := NewRand(21)
	var fleet []*ship
	for range 170 {
		z := float32([3]int{r.In(100, 190), r.In(150, 330), r.In(240, 620)}[r.N(3)])
		x := float32(r.In(-150, 150))
		if z > 330 {
			x *= 2
		}
		k := 240 / z
		col, row := 160+x*k, 77+36*k
		near := false
		for _, o := range fleet {
			near = near || max(o.x*o.k-x*k, x*k-o.x*o.k) < 17*k && max(o.k-k, k-o.k)*36 < 5*k
		}
		if near || len(fleet) > 32 || x > -66 && x < 66 && z < 290 || row < 107 || row > 153 || col < -4 || col > 324 {
			continue
		}
		s := &ship{k: k, x: x, seed: r.N(4096)}
		s.l = &glimmer{Flame: &px.Flame{}, wild: .10}
		s.l.goes(q.lit+20+int(math.Hypot(float64(x+30), float64(z-134))/3.4), 10)
		q.lights = append(q.lights, s.l)
		n := 1
		for _, v := range [3]float32{.75, 1.25, 1.8} {
			n += b2i(k >= v)
		}
		s.c = &px.Card{Pic: px.Get("y_lantern_float").F[0], X: x, Z: z, N: n, Thin: true, Lamp: s.l.Flame}
		d.Cast = append(d.Cast, s.c)
		fleet = append(fleet, s)
	}
	d.Cast = append(d.Cast, &px.Card{Z: 80000, Draw: func() {
		for _, s := range fleet {
			q.gleams(s)
		}
	}})
	var kites []*kite
	for i := range 13 {
		x := r.In(24, W-24)
		if i%4 != 0 && x > 120 && x < 520 {
			x = (x + 260) % W
		}
		kites = append(kites, &kite{x: float32(x), y: float32(r.In(-10, 190)), n: 1 + b2i(i%3 == 0), seed: i * 77})
	}

	q.hero = q.crab(q.clad("yukata"), 0, 140, 4)
	q.friend("k_kernel_sit", 29, 128, 4).left().swishes()
	q.friend("k_otto", -40, 182, 3).sips(q.lit + 200)
	q.friend("k_fern", 30, 196, 3).left().drones()
	q.friend("k_pip", -8, 232, 2)
	hoot := q.friend("k_hoot", 52, 146, 3).left()
	hoot.lift = 13
	hoot.peers()

	letGo := func(s *S) { // one of paper, for the sky
		s.Do("pointup")
		x, y, _ := q.hero.head()
		if len(kites) < 18 {
			kites = append(kites, &kite{x: float32(x), y: float32(y - 16), n: 2, seed: q.t, free: true})
		}
		s.Set("starry")
		s.Wait(200)
		s.A.set = ""
	}
	q.hero.does(func(s *S) {
		if !q.bright {
			s.Look(Left)
			s.Do("kindle")
			s.Look(Front)
			s.Wait(50)
			s.Do("wave")
			s.Wait(20)
		}
		for i := 0; ; i++ {
			s.Look(Front)
			switch i % 5 {
			case 0:
				letGo(s)
			case 1:
				s.Loop("flute", 900)
			case 2:
				s.Loop("stargaze", 520)
				q.wish()
				s.Do("wave")
			case 3: // looks at the lights
				s.Look(Away)
				s.Wait(380)
			case 4:
				s.Loop("sit", 420)
				letGo(s)
			}
			s.Wait(80)
		}
	})
	q.live = func() {
		q.heaven()
		d.Own(q.t, 5, q.water)
		if q.t == q.lit {
			q.hark("puff", 40, -20)
		}
		for _, s := range fleet {
			s.c.X = s.x + 5*swell(q.t+s.seed, 2300+s.seed%900)
			s.c.Lift = float32(b2i((q.t+s.seed)%150 < 70))
			if q.t == s.l.at && s.seed%3 == 0 {
				q.hark("pluck"+num([5]int{12, 16, 19, 21, 24}[s.seed%5]), 12, int(s.x))
			}
		}
		n := 0
		for _, k := range kites {
			k.y -= .12 + float32(k.n)*.05
			k.x += .10 * swell(q.t+k.seed*9, 900)
			if gone := k.y < -20 || k.x > 126 && k.x < 514 && k.y < 118; gone && k.free {
				continue
			} else if gone {
				k.x, k.y = float32((q.rnd.In(530, W+100))%W), 196
			}
			kites[n] = k
			n++
		}
		kites = kites[:n]
	}
	paper := px.Get("y_lantern_paper").F[0]
	q.over = func() {
		on := q.on(q.lit+40, 120)
		for _, k := range kites {
			a := min(1, (196-k.y)/20) * on
			if k.free {
				a = 1
			}
			if k.x > 110 && k.x < 530 { // between the words it gets lost
				a *= max(0, min(1, (k.y-118)/50))
			}
			q.stamp(paper, int(k.x), int(k.y), k.n, int(a*256))
		}
		q.glowworms(8, 20, 620, 180, 300, on)
	}
	q.hears = func(h *hearing) { h[hWater], h[hCrickets], h[hOwl] = 38, 44, 16 }
}

// stamp paints a small picture into the air, it shines.
func (q *stage) stamp(p *px.Pic, x, y, n, a int) {
	for j := range p.H {
		for i := range p.W {
			if v := p.Get(i, j); v != 0 {
				q.d.Dot(x+(i-p.AX)*n, y+(j-p.AY)*n, n, tint(v), a, true)
			}
		}
	}
}

// gleams: the light that a swimming lantern throws on the water round it, broken into dashes.
func (q *stage) gleams(s *ship) {
	a := s.l.Now
	if a < .02 {
		return
	}
	d, k := q.d, s.k
	cx, cy := d.Seen(s.c.X, 0, s.c.Z)
	step := int(5*k) + 2
	for y := max(cy-int(12*k), 2*d.Edge) &^ 1; y < min(H, cy+int(24*k)); y += 2 {
		v := float32(y-cy) / (24 * k)
		if v < 0 {
			v *= 2
		}
		z := float32(8640) / (float32(y)/2 + .5 - 77)
		row := y / 2
		for x := cx - int(26*k); x < cx+int(26*k); x += step {
			u := (float32(x+step/2-cx) + 0) / (26 * k)
			e := u*u + v*v
			if wx := (float32(x) - 320) / 2 * z / 240; e >= 1 || z < pierZ && wx > -pierX-8 && wx < pierX+8 {
				continue
			}
			b := (1 - e) * (1 - e) * a * (.45 + .9*float32(q.dash(x/step, row)+.5))
			d.Shine(x, y, step, px.RGB(255, 150, 70), int(b*108))
		}
	}
}

// lake: boards of the pier, and round them the water that shows the sky.
func (q *stage) lake(x, z, k float32) (uint32, int, uint32) {
	if x > -pierX && x < pierX && z < pierZ {
		v := cell(z+400, 9.5)
		id := hash(v, 3, 31)
		c := tint(px.Wood[3+b2i(id%4 == 0)])
		if id%5 == 1 {
			c = px.Mix(tint(px.Wood[3]), tint(px.Wood[2]), 110)
		}
		joint := z+400-float32(v)*9.5 < 1
		if joint {
			c = tint(px.Wood[1])
		}
		if x > 50 || x < -50 {
			c = tint(px.Wood[2-b2i(joint)])
		}
		if hash(cell(x, 3), v, 9)%23 == 0 {
			c = px.Mix(c, tint(px.Wood[2]), 120)
		}
		return c, 64 + (id&255)/5, 0
	}
	return px.RGB(8, 10, 22), 0, q.water(x, z, k, 0)
}

// water is what a point of the lake mirrors.
func (q *stage) water(x, z, k float32, _ uint32) uint32 {
	row := cell(z, 5)
	if z >= 400 {
		row = 1000 + cell(z, 14)
	}
	n := q.dash(cell(x+float32(hash(row, 2, 3)%60), 17), row)
	r := 77 + 36*float64(k)
	f := min(max((r-77)/70, 0), 1)
	at := clamp(int(2*77-r+n*(5+34*f)), 0, skyRows-1)*ViewW + clamp(int(160+float64(x*k)+n*6), 0, ViewW-1)
	s := q.sky.p[at]
	if side := q.sky.p[max(at-2, 0)]; f > .12 && s&255+s>>8&255+s>>16&255 > side&255+side>>8&255+side>>16&255 {
		s = side // so close by a star would be a long line
	}
	c := px.Mix(px.RGB(12, 17, 46), s, int((.80-.30*f)*256))
	if z < pierZ && x > -pierX-8 && x < pierX+8 { // the shadow of the pier
		c = px.Mix(0, c, 115)
	}
	return c
}
