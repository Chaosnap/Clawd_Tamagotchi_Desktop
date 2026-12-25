package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Crab Runner as one sees it: four landscapes, each at day, at night and at the end of a day. Everything that is far away has its final
// colours; the ground, the things on it and he himself are lit.

type runMood struct {
	Sky  [4]uint32 // the rows 0, 47, 94, 141
	Amb  [3]int
	Dark int // 0..256: how much lamps are seen
}

var runMoods = [4][3]runMood{
	{ // beach
		{[4]uint32{hx("4a9fd8"), hx("86c8e8"), hx("cce8e4"), hx("f8ecc8")}, [3]int{262, 254, 240}, 0},
		{[4]uint32{hx("10143c"), hx("20306c"), hx("3c5c98"), hx("6488b4")}, [3]int{130, 150, 210}, 200},
		{[4]uint32{hx("503878"), hx("a85890"), hx("f08868"), hx("fcd488")}, [3]int{270, 218, 190}, 60},
	},
	{ // forest
		{[4]uint32{hx("a8d098"), hx("cce4a8"), hx("e8f0c0"), hx("f4f4d0")}, [3]int{212, 228, 200}, 0},
		{[4]uint32{hx("0c1c30"), hx("14343c"), hx("245450"), hx("3c7058")}, [3]int{112, 148, 156}, 200},
		{[4]uint32{hx("744030"), hx("c07040"), hx("f0a858"), hx("fcdc90")}, [3]int{240, 194, 158}, 60},
	},
	{ // the city on the board
		{[4]uint32{hx("141034"), hx("342060"), hx("783878"), hx("d86088")}, [3]int{170, 156, 214}, 150},
		{[4]uint32{hx("0c0c24"), hx("181c48"), hx("28386c"), hx("406c94")}, [3]int{124, 146, 200}, 220},
		{[4]uint32{hx("2c3070"), hx("6c5c9c"), hx("c890a8"), hx("f8cca8")}, [3]int{226, 204, 216}, 70},
	},
	{ // among the stars
		{[4]uint32{hx("080820"), hx("141440"), hx("2c2060"), hx("503080")}, [3]int{188, 176, 236}, 140},
		{[4]uint32{hx("04101c"), hx("0a2030"), hx("143848"), hx("205058")}, [3]int{146, 200, 212}, 170},
		{[4]uint32{hx("180c24"), hx("3c1c3c"), hx("784048"), hx("c07c54")}, [3]int{232, 196, 188}, 100},
	},
}

func (q *runMood) at(y int) uint32 {
	i := clamp(y/47, 0, 2)
	return px.Mix(q.Sky[i], q.Sky[i+1], clamp(y-i*47, 0, 47)*256/47) & 0xFFFFFF
}

func runMoodOf(part int) *runMood { return &runMoods[part&3][mod(fdiv(part, 4), 3)] }

const (
	runFinal = 254 << 24 // colours that no light changes
	runShine = 255 << 24
)

// Run is one sixtieth of a second.
func (m *running) Run(g *Game, on bool) {
	w := m.w
	if g.W != w {
		return
	}
	m.a.T++
	if on {
		w.meanwhile()
	}
	switch {
	case m.still:
	case m.demo:
		if m.over > 0 {
			if m.ending(); m.over > 120 {
				m.Demo()
			}
		} else {
			m.step(m.think())
		}
	case !on:
	case m.ready > 0:
		if m.ready--; m.ready%26 == 25 {
			g.Snd.Play("tick", 80, 0)
		}
	case m.over > 0:
		if m.ending(); m.over > 130 {
			m.finish()
		}
	default:
		in := g.In
		if in.Press(KB) || in.Press(KMenu) || in.any > 60*60 && !m.bot {
			m.pause()
		} else if m.bot {
			m.step(m.think())
		} else {
			m.step(in.Press(KA) || in.Press(KUp) || in.MHit&1 != 0, in.Is(KA) || in.Is(KUp) || in.MHeld&1 != 0, in.Is(KDown) || in.MHeld&2 != 0)
		}
	}
	m.play()
	if g.Blind || g.skip {
		return
	}
	m.paint()
	if !m.demo {
		m.instruments(on)
	}
}

func (m *running) pause() {
	m.g.sheet("run", pick("A breath", "歇口气"), nil,
		option{id: "on", icon: "coffee", text: pick("Run on", "接着跑"), do: func() { m.ready = 78 }},
		option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
			m.g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了"), do: func() { m.ready = 78 }})
		}},
		option{id: "again", icon: "key", text: pick("From the beginning", "从头再来"), do: func() { m.begin(m.seed+uint64(1-b2i(m.daily)), m.daily) }},
		option{id: "stop", icon: "feather", text: pick("Stop here", "就到这里"), do: m.finish}).esc = func() { m.ready = 78 }
}

// ending: the gull has him.
func (m *running) ending() {
	a, b := m.a, &m.b
	m.t++
	m.over++
	b.x += m.pace(b.x>>8) * max(46-m.over, 0) / 46
	switch {
	case m.over < 22:
		b.h -= b.h / 8
	case m.over == 22:
		a.sound("gull", b.x>>8)
		a.burst(b.x>>8, -b.h>>8-14, 16, 380, []uint8{px.Grey[7], px.Grey[6]}, 2, false)
	default:
		m.ox += min((m.over-22)*26, 640)
		m.oy += min((m.over-22)*18, 420)
	}
	a.moveBits(nil)
	if m.seen < m.coins {
		m.seen++
	}
}

// finish: how far he has come, and what it is worth.
func (m *running) finish() {
	w, n := m.w, m.metres()
	m.still = true
	coins, daily := m.coins/5+m.extra, m.daily
	word := pick("The gull has let him go. He is not lunch, he is a snack.", "大海鸥把他放了。它说塞不了牙缝。")
	if m.over == 0 {
		word = pick("He stopped by himself. That is an art, too.", "自己停下来的。这也是一种本事。")
	}
	if daily {
		w.Daily["run:best"] = max(w.Daily["run:best"], n)
		if n >= m.goal() && w.Daily["run:paid"] == 0 {
			w.Daily["run:paid"] = 1
			coins += 80
			word = pick("As far as he should today, and then some.", "今天的目标达成了，还多跑了一点。")
		}
	}
	if l := len(m.done); l > 0 {
		word = pick("Done: ", "完成了：") + m.done[l-1] + pick(".", "。")
	}
	v := w.reckon(m.info, n, coins, append(m.prizes, w.tokens(n/150)...), word, func() {
		if daily {
			m.begin(m.daySeed(), true)
		} else {
			m.begin(uint64(w.Clock.Civ)*7+uint64(m.g.T), false)
		}
	})
	v.menu = func() { m.g.front(m.info, m) }
}

// play moves him and the camera.
func (m *running) play() {
	b := &m.b
	clip, moved := "run", m.speed()
	switch {
	case m.still && m.over == 0:
		clip, moved = "idle", 0
	case m.over > 22:
		clip, moved = "held", 0
	case m.lift > 0:
		clip, moved = "float", 0
	case !b.ground && m.flip > 0:
		clip = "runflip"
	case !b.ground && b.vh > 0:
		clip = "minejump"
	case !b.ground:
		clip = "minefall"
	case m.slow > 44:
		clip = "stumble"
	case b.duck:
		clip = "runduck"
	case m.dash > 0:
		clip = "rundash"
	}
	q := &m.him
	q.o.Skin = m.w.Wear.Skin
	if m.gold > 0 {
		q.o.Skin = "gold"
	}
	q.X, q.Y, q.Dir = b.x+m.ox, -b.h-m.oy, Right
	if m.ready == 0 {
		q.act(m.a, clip, moved)
	}
	to := 74 << 8
	if m.demo {
		to = 206 << 8
	} else if m.dash > 0 {
		to = 92 << 8
	}
	m.at += (to - m.at) / 44
	m.eye += (clamp(b.h>>8-46, 0, 34)<<8 - m.eye) / 9
	if m.chase > 0 && m.over == 0 {
		m.near = min(m.near+1, 62)
	} else if m.over == 0 {
		m.near = max(m.near-1, 0)
	}
}

// ---- the picture

func (m *running) paint() {
	a := m.a
	a.X, a.Y = m.b.x>>8-m.at>>8, -(runLow + m.eye>>8)
	part := fdiv(a.X, runPart)
	split := (part+1)*runPart - a.X // the column where the next landscape begins
	// his eyes need a moment in the passage
	q, amb := runMoodOf(part), [3]int{}
	d := m.b.x>>8 - (part+1)*runPart
	next := runMoodOf(part + 1)
	k := clamp((d+30)*256/60, 0, 256)
	for i := range amb {
		amb[i] = (q.Amb[i]*(256-k) + next.Amb[i]*k) >> 8
		if n := 34 - abs(d); n > 0 {
			amb[i] = amb[i] * (256 - n*5) >> 8
		}
	}
	dark := (q.Dark*(256-k) + next.Dark*k) >> 8
	a.open(amb)
	m.land(part, 0, min(split, ViewW), q)
	m.land(part+1, max(split, 0), ViewW, next)
	m.road(part)
	if split > -40 && split < ViewW+40 {
		n := num(part & 3)
		x := (part + 1) * runPart
		a.rect(x-27, -240, 54, 100, [4]uint8{px.Sand[3], px.Earth[2], px.Ink[2], px.Indigo[1]}[part&3])
		a.frame("r"+n+"_gate", 0, x, 0, px.Opt{})
		for i := range 3 { // small lamps in it
			a.rect(x-16+i*16, -40, 2, 2, px.Glow[2])
			a.lamp(x-15+i*16, -38, 40, px.RGB(255, 206, 130), 150)
		}
	}
	for i := range m.marks {
		m.mark(&m.marks[i], i)
	}
	for _, t := range m.things {
		if !t.off {
			m.thing(t, dark)
		}
	}
	m.behind(dark)
	m.self(dark)
	if m.gull != nil {
		m.ahead()
	}
	a.after = append(a.after, func() { m.air(part, split, q, next) })
	a.close(150)
}

// blob fills an ellipse in one colour, cut off at its foot.
func (m *running) blob(cx, cy, rx, ry, foot int, col uint32) {
	for d := -ry; d <= ry && cy+d < foot; d++ {
		w := rx * isqrt(max(ry*ry-d*d, 0)<<8) / (ry << 4)
		m.a.C.Box(cx-w, cy+d, 2*w+1, 1, col)
	}
}

// ring is a flat circle of light in the sky.
func (m *running) ring(q *runMood, cx, cy, r, foot int, col uint32, k int) {
	for d := -r; d <= r && cy+d < foot; d++ {
		w := isqrt(max(r*r-d*d, 0))
		m.a.C.Box(cx-w, cy+d, 2*w+1, 1, px.Mix(q.at((cy+d)/3*3), col, k)&0xFFFFFF|runFinal)
	}
}

// layer draws a strip of the background again and again; f: how fast it goes by, 256 is the speed of the ground; up: its foot above it.
func (m *running) layer(name string, f, up, every int, o px.Opt) {
	p := px.Get(name).F[0]
	row := runLow + (-m.a.Y-runLow)*min(f*2, 256)>>8 - up
	for x := -mod(m.a.X*f>>8, every); x < ViewW; x += every {
		if o.Flip {
			m.a.C.Draw(p, x+every-1-p.AX*2, row, o)
		} else {
			m.a.C.Draw(p, x, row, o)
		}
	}
}

// land paints all that is far away, in the columns from xa to xb.
func (m *running) land(part, xa, xb int, q *runMood) {
	if xa >= xb {
		return
	}
	c := m.a.C
	done := c.Clip(xa, 0, xb-xa, ViewH)
	defer done()
	for y := 0; y < ViewH; y += 3 {
		c.Box(xa, y, xb-xa, 3, q.at(y)|runFinal)
	}
	mood := mod(fdiv(part, 4), 3)
	switch part & 3 {
	case 0:
		m.beach(q, mood)
	case 1:
		m.woods(part, q, mood)
	case 2:
		m.city(q, mood)
	default:
		m.stars(q, mood)
	}
}

// clouds: flat heaps in two colours.
func (m *running) clouds(q *runMood, n, low int, light uint32) {
	a := m.a
	for i := range n {
		h := hash(i, 3, 71)
		x := mod(h-a.X*(10+h%14)>>8-a.T*(3+i%3)/40, 470) - 75
		y, r := 12+h>>4%low, 6+h>>9%6
		sky := q.at(y)
		for pass := range 2 {
			d, col := -2*pass, px.Mix(sky, light, 120+100*pass)&0xFFFFFF|runFinal
			foot := y + 3 + d
			m.blob(x, y+d, r+8, r-1, foot, col)
			m.blob(x-r-5, y+2+d, r+2, r*2/3, foot, col)
			m.blob(x+r+6, y+1+d, r+4, r*3/4, foot, col)
		}
	}
}

func (m *running) beach(q *runMood, mood int) {
	a, c, t := m.a, m.a.C, m.a.T
	const hor = 95
	sx, sy, light := 244, 40, hx("fff6cc")
	far, near := hx("a0dce4"), hx("389cc4")
	cloud := hx("fafcfc")
	fancy, round := m.g.view.Fancy, [2]int{100, 170} // how far its light reaches, and how strong it is
	switch mood {
	case 0:
		if !fancy {
			m.ring(q, sx, sy, 27, hor, light, 50)
			m.ring(q, sx, sy, 19, hor, light, 110)
		}
		m.blob(sx, sy, 12, 12, hor, light|runShine)
	case 1:
		sx, sy, light, round = 92, 34, hx("e8f0f8"), [2]int{76, 90}
		far, near, cloud = hx("5078a8"), hx("142c5c"), hx("6080b0")
		for i := range 60 {
			h := hash(i, 1, 83)
			if k := px.Sin(t*(1+i%2)+h) + 12000; k > 0 {
				y := h >> 7 % 84
				c.Box(mod(h-a.X*4>>8, ViewW), y, 1, 1, px.Mix(q.at(y), hx("fcf8e8"), min(k>>6, 256))&0xFFFFFF|runShine)
			}
		}
		if !fancy {
			m.ring(q, sx, sy, 24, hor, light, 34)
		}
		m.blob(sx, sy, 11, 11, hor, light|runShine)
		m.blob(sx+5, sy-3, 9, 9, hor, q.at(sy)|runFinal)
	case 2:
		sx, sy, light, round = 210, 84, hx("ffe8a8"), [2]int{170, 150}
		far, near, cloud = hx("f4a878"), hx("74508c"), hx("f8b0a0")
		if !fancy {
			m.ring(q, sx, sy, 48, hor, light, 40)
			m.ring(q, sx, sy, 33, hor, light, 90)
		}
		m.blob(sx, sy, 20, 20, hor, light|runShine)
	}
	m.clouds(q, 6, 50, cloud)
	tint := px.Opt{Lit: 254, Tint: q.at(80), TintA: 40 + 130*b2i(mood == 1)}
	m.layer("r0_far", 22, runLow-hor-1, 300, tint)
	if mood == 1 { // the lighthouse
		x := -mod(a.X*22>>8, 300) + 133
		if k := px.Sin(t * 2); k > 0 {
			for _, d := range [2]int{0, 300} {
				lx := x + d
				a.after = append(a.after, func() { a.S.Halo(lx, hor-36, 30+k>>10, px.RGB(255, 236, 170), k>>6) })
			}
		}
	}
	// the sea: every row goes by at its own speed
	gy := -a.Y + 8
	for y := hor; y < gy; y++ {
		d := y - hor
		col := px.Mix(far, near, min(d*256/36, 256)) & 0xFFFFFF
		c.Box(0, y, ViewW, 1, col|runFinal)
		if d&1 == 1 {
			ln, off := 6+d/3, a.X*(8+d*2)>>8+t*(6+d)/50
			for i := fdiv(off, ln); i*ln-off < ViewW; i++ {
				if h := hash(i, y, 91); h%6 == 0 {
					c.Box(i*ln-off, y, ln-1-h>>4%3, 1, px.Mix(col, light, 84)&0xFFFFFF|runFinal)
				}
			}
		}
		for i := range 2 + d/14 { // the sun on it
			h, wd := hash(t/11+i*7, y, 92), 3+d*2/3
			if h&3 != 0 {
				c.Box(sx+h>>2%(2*wd+1)-wd, y, 2+h>>8%4, 1, light|runShine)
			}
		}
	}
	// a sail far out
	x := mod(300-a.X*16>>8-t/14, 560) - 60
	for i := range 9 {
		c.Box(x+4, hor-7+i, 1+i*2/3, 1, px.Mix(hx("fafafa"), q.at(80), 60+110*b2i(mood == 1))&0xFFFFFF|runFinal)
	}
	c.Box(x-1, hor+3, 12, 2, px.Mix(hx("8c4c3c"), q.at(80), 60)&0xFFFFFF|runFinal)
	if fancy {
		m.haze(sx, sy, round[0], round[1], px.Mix(light, hx("ffb070"), 90*b2i(mood == 2))&0xFFFFFF)
	}
	m.layer("r0_near", 112, -5, 192, px.Opt{})
}

// sunny calls f for every place of the wood in which light falls through the crowns, if it can be seen: the column of its middle, how wide
// it is, and how strong just now.
func (m *running) sunny(part int, f func(x, r, k int)) {
	a := m.a
	for i := fdiv(a.X-80, 140); i*140 < a.X+ViewW+80; i++ {
		h := hash(i, 3, 103)
		if x := i*140 + h%80; fdiv(x, runPart) == part {
			f(x-a.X, 26+h>>8%18, 180+px.Sin(a.T/2+h)>>8)
		}
	}
}

// haze is the light round the sun or the moon: a cloud of it, uneven and without an edge, on all that is far away.
func (m *running) haze(cx, cy, r, k int, col uint32) {
	off, t := m.a.X*40>>8, m.a.T
	m.a.S.Veil(func(x, y int) int {
		dx, dy := x-cx, (y-cy)*5/4
		d := max(256-isqrt(dx*dx+dy*dy)*256/r, 0)
		n := noise(x+off+t/10, y*2, 54, 73)*3/4 + noise(x+off-t/14, y*3, 25, 74)/4
		return k * d >> 8 * d >> 8 * (110 + clamp((n-70)*2, 0, 146)) >> 8
	}, col, true)
}

var woodLight = [3]uint32{px.RGB(255, 250, 206), px.RGB(176, 224, 236), px.RGB(255, 206, 124)}

func (m *running) woods(part int, q *runMood, mood int) {
	c, night := m.a.C, b2i(mood == 1)
	if mood == 1 {
		m.blob(230, 34, 12, 12, ViewH, hx("e0f4ec")|runShine)
	} else if mood == 2 {
		m.blob(90, 76, 18, 18, ViewH, hx("ffeca8")|runShine)
	}
	m.layer("r1_far", 16, 20, 192, px.Opt{Lit: 254, Flip: true, Tint: q.at(70), TintA: 176})
	m.layer("r1_far", 40, 2, 192, px.Opt{Lit: 254, Tint: q.at(96), TintA: 96 + 84*night + 40*b2i(mood == 2)})
	gy := -m.a.Y
	for i := range 12 { // mist between the trees
		c.Glaze(0, gy-48+i*4, ViewW, 4, q.Sky[3]|runFinal, i*(10+4*night))
	}
	if o := [3][4]int{{230, 30, 210, 130}, {230, 34, 150, 90}, {90, 76, 200, 130}}[mood]; m.g.view.Fancy { // the sun stands in the mist behind the trunks
		m.haze(o[0], o[1], o[2], o[3], woodLight[mood])
	}
	m.sunny(part, func(x, r, k int) { m.a.lamp(x+m.a.X, -4, r+8, woodLight[mood], k*[3]int{150, 70, 124}[mood]>>8) })
	m.layer("r1_near", 112, -3, 192, px.Opt{Tint: q.at(90), TintA: 26})
	top := runLow + (-m.a.Y-runLow)*224>>8 + 4 - 150 // above the crowns are more of them
	if top <= 0 {
		return
	}
	leaf := func(k uint8) uint32 { return px.Mix(px.Pal[k], q.at(90), 26) }
	c.Box(0, 0, ViewW, top, leaf(px.Green[3]))
	for x := -mod(m.a.X*112>>8, 192); x < ViewW+20; x += 96 {
		for i, d := range [5][3]int{{6, 16, 17}, {48, 6, 20}, {84, 24, 15}, {28, 38, 18}, {70, 48, 20}} {
			cx, cy, rx := x+d[0], top-d[1], d[2]
			ry := rx * 3 / 4
			k := leaf(px.Green[4])
			if i&1 == 1 {
				k = leaf(px.Green[2])
			}
			for y := max(cy-ry, 0); y < min(cy+ry, top); y++ {
				w := isqrt(max(ry*ry-(y-cy)*(y-cy), 0)) * rx / ry
				c.Box(cx-w, y, w*2, 1, k)
			}
		}
	}
}

func (m *running) city(q *runMood, mood int) {
	a, c, t := m.a, m.a.C, m.a.T
	gy := -a.Y
	fancy := m.g.view.Fancy
	if !fancy {
		m.ring(q, 86, 58, 40, ViewH, hx("ff9cc0"), 44)
	}
	m.ring(q, 86, 58, 29, ViewH, hx("ffb0b8"), 110)
	for i := range 5 { // bands across the moon
		c.Box(56, 66+i*5, 62, 1+i/2, q.at(66+i*5)|runFinal)
	}
	if fancy {
		m.haze(86, 60, 104, 100-34*b2i(mood == 1), hx("ff90b4"))
	}
	m.layer("r2_far", 14, 20, 192, px.Opt{Lit: 254, Flip: true, Tint: q.at(70), TintA: 170})
	m.layer("r2_far", 34, 0, 192, px.Opt{Lit: 254, Tint: q.at(90), TintA: 50 + 60*b2i(mood == 2)})
	for i := range 14 {
		c.Glaze(0, gy-56+i*4, ViewW, 4, q.Sky[3]|runFinal, i*8)
	}
	for i := range 6 { // somebody drives home
		h, dir := hash(i, 2, 85), 1-i&1*2
		x, y := mod(h+dir*t*(3+i%3)/3-a.X*44>>8, 420)-50, 30+h>>6%46+(gy-runLow)/3
		c.Box(x, y, 5, 1, hx("c8d0f0")|runFinal)
		c.Box(x+1, y-1, 3, 1, hx("8088c0")|runFinal)
		c.Rect(x+2+2*dir, y, 1, 1, px.Glow[3])
		c.Rect(x+2-2*dir, y, 1, 1, px.Glow[0])
	}
	m.layer("r2_near", 112, -2, 192, px.Opt{})
	for x := -mod(a.X*112>>8, 192); x < ViewW+60; x += 192 { // their signs
		for _, l := range [3][3]int{{30, 38, 5}, {90, 24, 8}, {151, 50, 2}} {
			if sx := x + l[0]; sx > c.X0-50 && sx < c.X1+50 {
				a.lamp(sx+a.X, -l[1], 54, px.Pal[px.Glow[l[2]]]&0xFFFFFF, 90+a.flicker(l[0], 20))
			}
		}
	}
}

func (m *running) stars(q *runMood, mood int) {
	a, c, t := m.a, m.a.C, m.a.T
	if m.g.view.Fancy && mood != 1 { // clouds of dust, very far away
		off, k := a.X*5>>8, [3]int{96, 0, 150}[mood]
		a.S.Veil(func(x, y int) int {
			n := noise(x+off, y*2, 96, 87)*2/3 + noise(x+off-t/24, y*2+40, 38, 88)/3
			return k * clamp((n-92)*3, 0, 256) >> 8 * clamp(300-abs(y-92-x/9+18)*3, 0, 256) >> 8
		}, [3]uint32{hx("9050c0"), 0, hx("f8a060")}[mood], true)
	} else if mood == 2 {
		for i := range 7 {
			h := hash(i, 5, 87)
			m.ring(q, mod(h-a.X*5>>8, 420)-50, 60+h>>5%60, 24+h>>8%24, ViewH, hx("f8c080"), 26+i*4)
		}
	}
	for i := range 130 {
		h := hash(i, 1, 81)
		k := px.Sin(t*(1+i%3)+h) + 14000
		if k <= 0 {
			continue
		}
		y := hash(i, 2, 81) % ViewH
		col := [3]uint32{hx("fcf8e8"), hx("a8d8fc"), hx("fcc8d8")}[i%3]
		x := mod(h-a.X*(4+i%5)>>8, ViewW)
		c.Box(x, y, 1, 1, px.Mix(q.at(y), col, min(k>>6, 256))&0xFFFFFF|runShine)
		if i%19 == 0 && k > 24000 { // the bright ones
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				c.Box(x+d[0], y+d[1], 1, 1, px.Mix(q.at(y), col, 120)&0xFFFFFF|runFinal)
			}
		}
	}
	if mood == 1 {
		m.g.view.aurora(c, 200, t, 110)
	}
	if k := t % 260; k < 26 { // one falls
		h := hash(t/260, 4, 81)
		x, y := 60+h%220-k*5, 10+h>>8%50+k*2
		for i := range 9 {
			c.Box(x+i*3, y-i, 3, 1, px.Mix(q.at(y), hx("fcf8e8"), 250-i*27)&0xFFFFFF|runShine)
		}
	}
	m.layer("r3_far", 7, 26, 430, px.Opt{Lit: 254, Tint: q.at(60), TintA: 40})
	m.layer("r3_near", 84, 0, 192, px.Opt{Lit: 254, Tint: q.at(120), TintA: 40})
}

// road paints the ground with its holes and what floats above it.
func (m *running) road(part int) {
	a := m.a
	for p := part; p <= part+1; p++ {
		x0, x1 := max(p*runPart, a.X), min((p+1)*runPart, a.X+ViewW)
		if x0 >= x1 {
			continue
		}
		done := a.C.Clip(x0-a.X, 0, x1-x0, ViewH)
		tile := px.Get("r" + num(p&3) + "_ground").F[0]
		for x := x0 - mod(x0, 64); x < x1; x += 64 {
			a.pic(tile, x, 0, px.Opt{})
		}
		if p&3 == 2 { // something runs along the wires
			for i, y := range [3]int{12, 20, 32} {
				for j := range 3 {
					x := a.X + mod(j*130+i*47+a.T*(5+i)/2-a.X, ViewW+60) - 30
					a.rect(x-7, y, 8, 1, px.Glow[[3]int{5, 8, 2}[i]])
					a.lamp(x, y, 26, px.Pal[px.Glow[[3]int{5, 8, 2}[i]]]&0xFFFFFF, 90)
				}
			}
		}
		done()
	}
	for _, q := range m.gaps {
		if q.x1 > a.X && q.x0 < a.X+ViewW {
			m.hole(q)
		}
	}
	for _, q := range m.plats {
		if q.x1 < a.X || q.x0 > a.X+ViewW {
			continue
		}
		a.glaze(q.x0+3, 1, q.x1-q.x0-6, 2, nightInk, 60)
		done := a.C.Clip(q.x0-a.X, 0, q.x1-q.x0, ViewH)
		for x := q.x0; x < q.x1; x += 48 {
			a.frame("r"+num(q.part&3)+"_plat", 0, x, -q.h, px.Opt{})
		}
		done()
	}
}

func (m *running) hole(q runSpan) {
	a, c, t := m.a, m.a.C, m.a.T
	x, w, gy := q.x0-a.X, q.x1-q.x0, -a.Y
	side := px.Ink[1]
	switch q.part & 3 {
	case 0: // the sea has got in
		night := runMoodOf(q.part)
		c.Rect(x, gy, w, ViewH, px.Sand[1])
		c.Rect(x, gy, w, 3, px.Sand[2])
		col := px.Mix(hx("2c86b4"), night.at(40), 60+110*b2i(night.Dark > 100)) & 0xFFFFFF
		for i := 0; i < w; i += 2 {
			d := (px.Sin(t*3+(q.x0+i)*9)*2 + px.Sin(t*2-(q.x0+i)*5)) >> 14
			c.Box(x+i, gy+10+d, min(2, w-i), ViewH, col|runFinal)
			c.Box(x+i, gy+10+d, min(2, w-i), 1, px.Mix(col, hx("f4fcfc"), 190)&0xFFFFFF|runFinal)
			c.Box(x+i, gy+17+d/2, min(2, w-i), 1, px.Mix(col, hx("f4fcfc"), 50*b2i(hash((q.x0+i)/8, t/40, 3)&1 == 0))&0xFFFFFF|runFinal)
		}
		side = px.Sand[2]
	case 1:
		for i := range 11 {
			c.Box(x, gy+i*4, w, 4, px.Mix(hx("2c1c1c"), hx("0c080c"), min(i*32, 256))&0xFFFFFF|runFinal)
		}
		for i := 0; i < w; i += 13 { // roots
			h := hash(q.x0+i, 1, 7)
			c.Rect(x+i+h%9, gy, 1, 4+h>>4%9, px.Earth[1])
		}
		side = px.Earth[1]
	case 2:
		c.Box(x, gy, w, ViewH, hx("0a0a18")|runFinal)
		for i := range 6 {
			c.Glaze(x, gy+2+i*(i+5)/2*2, w, 1, px.RGB(80, 230, 255), 150-i*22)
		}
		for i := 6; i < w; i += 14 {
			c.Glaze(x+i, gy, 1, ViewH, px.RGB(80, 230, 255), 46)
		}
		a.lamp(q.x0+w/2, 20, 60, px.RGB(80, 230, 255), 70)
	default: // nothing at all
		p := runMoodOf(q.part)
		for y := gy; y < ViewH; y += 3 {
			c.Box(x, y, w, 3, p.at(y)|runFinal)
		}
		for i := range w / 5 {
			if h := hash(q.x0+i, 2, 9); px.Sin(t+h) > 0 {
				c.Box(x+h%w, gy+h>>8%40, 1, 1, hx("fcf8e8")|runShine)
			}
		}
		side = px.Purple[2]
	}
	high := 44 - 24*b2i(q.part&3 == 3)
	c.Rect(x-2, gy+1, 2, high, side)
	c.Rect(x+w, gy+1, 2, high, side)
}

// mark: somebody who came so far.
func (m *running) mark(q *runMark, i int) {
	a := m.a
	x := q.n * runMetre
	if x < a.X-40 || x > a.X+ViewW+40 {
		return
	}
	y := 26 + i%2*4
	a.rect(x-13, y-30, 1, 30, px.Wood[3])
	col := px.Orange[3]
	if q.who == "" {
		col = px.Gold[4]
	}
	for j := range 5 {
		d := px.Sin(a.T*4-j*30) >> 14
		a.rect(x-12+j*2, y-30+d, 2, 7, col)
	}
	a.glaze(x-10, y-1, 20, 2, nightInk, 80)
	if d := folkByID(q.who); d != nil {
		s := px.Get(d.Sprite)
		k := 0
		if q.by { // they cheer
			k = -abs(px.Sin(a.T*9)) * 5 >> 14
		}
		a.body(s.F[a.T/24%len(s.F)], x+2, y+k, px.Opt{Lit: 90})
	} else if q.who == "" {
		a.frame("y_signpost", 0, x+2, y, px.Opt{})
	}
}

func (m *running) thing(t *runThing, dark int) {
	a, now := m.a, m.a.T
	x, h := t.at(m.t)
	if x < a.X-40 || x > a.X+ViewW+60 {
		return
	}
	lit := func(r, k int, col uint32) {
		if dark > 0 {
			a.lamp(x, -h, r, col, k*dark>>8)
		}
	}
	shadow := func(w int) {
		if h > -4 && !m.empty(x) {
			a.glaze(x-w/2-2, 0, w, 1, nightInk, 90)
			a.glaze(x-w/2-1, 1, w-4, 1, nightInk, 60)
		}
	}
	switch t.kind {
	case 'o':
		a.frame("z_coin", now/7+t.x/16, x, -h, px.Opt{Lit: 210})
		lit(22, 90, px.RGB(255, 210, 110))
	case '*':
		a.frame("r_star", 0, x, -h+px.Sin(now*4+t.x)*2>>14, px.Opt{Lit: 230})
		lit(40, 160, px.RGB(255, 220, 120))
	case '?':
		a.frame("r_"+t.name, 0, x, -h+px.Sin(now*4+t.x)*2>>14, px.Opt{Lit: 220})
		lit(44, 170, px.RGB(170, 240, 240))
		if now%9 == 0 {
			a.spit(x+a.r.In(-9, 9), -h+a.r.In(-9, 9), 0, -40, 0, 26, px.Glow[3], px.Glow[5], 0, true)
		}
	case 'x', 'X':
		shadow(12)
		y := -h
		if t.kind == 'X' { // small wings
			for _, d := range [2]int{-1, 4} {
				a.glaze(x+d, y-12-now/3%2*2, 4, 3+now/3%2*2, px.RGB(230, 245, 255), 190)
			}
		}
		a.frame(t.name, now/7, x, y, px.Opt{Lit: 60})
	case 'l':
		shadow(16)
		a.frame("r_log", -(x / 5), x, 0, px.Opt{Lit: 30})
	case 'm':
		m.meteor(t, x, h)
	case 'd':
		k := clamp((m.t-t.born)*256/max(t.long, 1), 0, 256)
		if !m.empty(x) {
			a.glaze(x-3-k*5>>8, 0, 6+k*10>>8, 2, nightInk, 60+k*110>>8)
		}
		if p, mp := picOf(t.name); p != nil {
			q := *p
			q.AX, q.AY = q.W/2, q.H-2
			a.pic(&q, x, -h, px.Opt{Map: mp, Lit: 90})
		}
	case '|':
		a.rect(x-4, -4, 9, 4, px.Ink[2])
		a.rect(x-4, -4, 9, 1, px.Grey[3])
		a.rect(x-4, -28, 9, 4, px.Ink[2])
		a.rect(x-4, -28, 9, 1, px.Grey[3])
		m.laser(x, -24, -4)
	case 'g':
		if t.name == "beam" {
			a.rect(x-5, -20, 11, 8, px.Ink[2])
			a.rect(x-5, -20, 11, 1, px.Grey[3])
			a.rect(x-3, -13, 7, 1, px.Glow[0])
			m.laser(x, -170, -20)
			break
		}
		y := -h
		if t.name == "r_gull" || t.name == "r_satellite" {
			shadow(14)
			y += px.Sin(now*3+t.x) >> 14
		} else { // it hangs and swings a little
			x += px.Sin(now+t.x) >> 14
		}
		a.frame(t.name, now/9, x, y, px.Opt{Lit: 50})
	default:
		shadow(t.w + 6)
		a.frame(t.name, 0, x, -h, px.Opt{Lit: 30})
		if t.name == "r_crystal" || t.name == "r_spire" {
			lit(40, 130, px.RGB(240, 140, 220))
		} else if t.name == "r_fuse" || t.name == "r_coil" {
			lit(36, 120, px.RGB(255, 190, 110))
		}
	}
}

func (m *running) laser(x, y0, y1 int) {
	a := m.a
	w := 1 + a.T/3%2
	a.rect(x-w/2, y0, 1+w, y1-y0, px.Glow[0])
	a.rect(x, y0, 1, y1-y0, px.Glow[3])
	for y := max(y0, a.Y); y < y1; y += 16 {
		a.lamp(x, y+8, 40, px.RGB(255, 70, 70), 110+a.flicker(y, 40))
	}
	if a.T%5 == 0 {
		a.spit(x, y1, a.r.In(-120, 120), -a.r.In(0, 200), 10, 16, px.Glow[2], px.Glow[0], 0, true)
	}
}

func (m *running) meteor(t *runThing, x, h int) {
	a := m.a
	if t.born == 0 {
		return
	}
	left := t.long - (m.t - t.born)
	if left > 0 { // where it will come down
		k := 256 - left*256/t.long
		r := 4 + k*9>>8
		a.rect(t.x-r, 0, 2*r, 1, px.Glow[0])
		a.glaze(t.x-r, 1, 2*r, 2, px.RGB(255, 80, 50), 60+k/2)
		a.lamp(t.x, -3, 40, px.RGB(255, 90, 50), k*3/4)
		for range 3 {
			a.spit(x+a.r.In(-4, 6), -h-a.r.In(4, 14), a.r.In(60, 260), -a.r.In(200, 500), 0, a.r.In(10, 26), px.Glow[2], px.Glow[1], 1, true)
		}
	} else {
		a.rect(x-9, -1, 18, 2, px.Ink[1])
		if a.T%12 == 0 {
			a.spit(x+a.r.In(-6, 6), -12, a.r.In(-20, 20), -60, 0, 30, px.Glow[1], px.Glow[0], 1, true)
		}
	}
	a.frame("r_meteor", a.T/5, x, -h, px.Opt{Lit: 170})
	a.lamp(x, -h-7, 60, px.RGB(255, 150, 70), 190)
}

// empty tells whether there is a hole.
func (m *running) empty(x int) bool {
	for _, q := range m.gaps {
		if x > q.x0 && x < q.x1 {
			return true
		}
	}
	return false
}

func (m *running) self(dark int) {
	a, b, q := m.a, &m.b, &m.him
	x, y := q.X>>8, q.Y>>8
	if m.over > 22 && y < a.Y-70 {
		return
	}
	// his shadow on whatever is below him
	if f, ok := m.floorAt(b.x>>8, max(b.h>>8, 0)); ok && m.over < 22 {
		k := clamp(256-(b.h>>8-f)*4, 70, 256)
		w := 14 * k >> 8
		a.glaze(x-w/2-1, -f, w, 1, nightInk, 110*k>>8)
		a.glaze(x-w/2+1, -f+1, w-3, 1, nightInk, 70*k>>8)
	}
	if dark > 0 {
		a.lamp(x+6, y-10, 90, px.RGB(255, 226, 180), 150*dark>>8)
	}
	if m.gold > 0 {
		a.lamp(x, y-8, 70, px.RGB(255, 214, 110), 120+a.flicker(2, 40))
		if m.t%3 == 0 {
			a.spit(x+a.r.In(-9, 9), y-a.r.In(0, 16), -120, -50, 0, 30, px.Glow[2], px.Glow[3], 0, true)
		}
	}
	if q.pic == nil || m.safe > 0 && m.over == 0 && m.safe/4%2 == 0 && m.lift == 0 {
		return
	}
	o := px.Opt{}
	if b.small {
		o.W, o.H = q.pic.W*10/16, q.pic.H*10/16
	}
	if m.dash > 0 {
		a.lamp(x, y-8, 60, px.RGB(255, 180, 80), 130)
		for i := 3; i > 0; i-- {
			g := o
			g.Alpha, g.Flip, g.Lit, g.Tint, g.TintA = 40+(3-i)*40, q.flip, 200, px.RGB(255, 190, 90), 130
			a.pic(q.pic, x+q.px-i*9, y+q.py+i%2, g)
		}
	}
	q.show(a, o)
	if m.spring > 0 && b.ground {
		a.rect(x-6, y-1, 4, 1, px.Grey[6])
		a.rect(x+2, y-1, 4, 1, px.Grey[6])
	}
	if m.shields > 0 || m.lift > 0 {
		r := 13 + m.shields/2 + px.Sin(a.T*4)>>15
		for i := range 48 {
			t := i * 256 / 48
			px0, py0 := x+px.Cos(t)*r>>14, y-7+px.Sin(t)*r>>14
			a.glaze(px0, py0, 1, 1, px.RGB(200, 244, 255), 110+80*b2i(i > 26 && i < 38))
		}
		a.glaze(x-r*2/3, y-7-r*2/3, 3, 1, px.RGB(255, 255, 255), 200)
		a.glaze(x-r*2/3, y-7-r*2/3, 1, 3, px.RGB(255, 255, 255), 200)
	}
	if m.magnet > 0 && m.t%10 < 5 {
		for i := range 3 {
			a.glaze(x+13+i*4, y-14+i, 1, 14-i*2, px.RGB(255, 120, 120), 150-i*40)
		}
	}
}

// behind: the gull that is after him.
func (m *running) behind(dark int) {
	if m.near == 0 && m.over == 0 {
		return
	}
	a, b := m.a, &m.b
	x, h := b.x>>8-170+m.near+px.Sin(m.t*2)*5>>14, 44+px.Sin(m.t*3)*6>>14
	if k := clamp(m.over*256/22, 0, 256); k > 0 {
		x, h = lerp(x, b.x>>8-4, smooth(k)), lerp(h, b.h>>8+30, smooth(k))
		if m.over > 22 {
			x, h = b.x>>8-4+m.ox>>8, b.h>>8+30+m.oy>>8
		}
	}
	if !m.empty(x) {
		a.glaze(x-22, 0, 44, 2, nightInk, 70)
	}
	p := px.Get("r_giant").F
	a.body(p[m.t/9%len(p)], x, -h, px.Opt{Flip: true, Lit: 90})
	if m.over == 0 && m.near > 40 && m.t%50 < 24 {
		a.rect(x+48, -h-6, 2, 1, px.Grey[7])
		a.rect(x+50, -h-9, 2, 1, px.Grey[7])
	}
}

// ahead: the gull that wants a fight.
func (m *running) ahead() {
	a, q := m.a, m.gull
	x, h := m.b.x>>8+q.x>>8, q.h>>8
	p := px.Get("r_giant").F
	o := px.Opt{Lit: 90, Flip: q.st == 5}
	i := m.t / 9
	switch q.st {
	case 2: // it takes aim
		x += m.t / 2 % 2 * 2
		i = 0
		if q.t > 8 && q.t/6%2 == 0 {
			for j := range 12 { // the way it will take
				d := q.x>>8 - 20 - j*18
				dd := d - 8
				a.rect(m.b.x>>8+d, -(12 + dd*dd*70/(208*208)), 5, 1, px.Glow[0])
			}
		}
	case 3:
		i = 0
	case 4, 6:
		o.Tint, o.TintA = px.RGB(255, 255, 255), max(0, 200-q.t*16)
		if q.st == 6 {
			o.Upside = q.t/8%2 == 1
		}
	}
	if !m.empty(x) {
		a.glaze(x-22, 0, 44, 2, nightInk, clamp(110-h/2, 30, 110))
	}
	a.body(p[i%len(p)], x, -h, o)
	if q.st < 5 { // its patience
		for j := range q.hp {
			a.rect(x-q.hp*3+j*6, -h-46, 4, 3, px.Sea[5])
		}
	}
}

// air: everything that hangs in the light, painted when it is done.
func (m *running) air(part, split int, qa, qb *runMood) {
	a, s, t := m.a, m.a.S, m.a.T
	fancy := m.g.view.Fancy
	for i, q := range [2]*runMood{qa, qb} {
		p := part + i
		x0, x1 := 0, min(split, ViewW)
		if i == 1 {
			x0, x1 = max(split, 0), ViewW
		}
		if x0 >= x1 {
			continue
		}
		mood := mod(fdiv(p, 4), 3)
		switch p & 3 {
		case 1:
			if fancy { // lit mist above every such place, and a little of it all along the ground
				var l [][3]int
				m.sunny(p, func(x, r, k int) { l = append(l, [3]int{x, r * 3 / 2, k}) })
				glow := func(x, y int) (n int) {
					for _, o := range l {
						dx, dy := (x-o[0])*256/o[1], (y+a.Y+24)*256/52
						if d := 256 - (dx*dx+dy*dy)>>8; d > 0 {
							n += d * d >> 8 * o[2] >> 8
						}
					}
					return
				}
				s.Veil(func(x, y int) int {
					if x < x0 || x >= x1 {
						return 0
					}
					low := max(256-abs(y+a.Y+8)*256/36, 0)
					return glow(x, y)*[3]int{80, 46, 62}[mood]>>8 + low*noise(x+a.X+t/6, y*3, 42, 75)>>8*[3]int{30, 46, 26}[mood]>>8
				}, woodLight[mood], false)
				for j := range 30 { // what floats there
					h := hash(j, 9, 104)
					x, y := mod(h-a.X*2+px.Sin(t/2+h)*30>>14, W), -2*a.Y-6-(h>>9+t/(3+j&1))%130
					if k := glow(x/2, y/2) * (px.Sin(t+h) + 16384) >> 15; k > 6 && x > 2*x0 && x < 2*x1 {
						s.Spark(x, y, 1+j&1, 1+j&1, woodLight[mood], min(k*2, 256), 0, 9999)
					}
				}
			}
			if mood == 1 {
				for j := range 26 {
					h := hash(j, 7, 95)
					x := mod(h-a.X*(150+h%120)>>7+px.Sin(t+h)*20>>14, W)
					y := 70 + h>>5%190 + px.Cos(t*2/3+h)*16>>14
					if k := px.Sin(t*2+h) + 5000; k > 0 && x > 2*x0 && x < 2*x1 {
						s.Spark(x, y, 2, 2, px.RGB(200, 255, 120), min(k>>5, 256), min(k>>6, 200), 9999)
					}
				}
			} else if a.T%9 == 0 {
				a.spit(a.X+x0+a.r.N(x1-x0+60), a.Y-4, -a.r.In(0, 120), a.r.In(60, 140), 0, 190, One(a.r, []uint8{px.Leaf[4], px.Leaf[3], px.Gold[3], px.Orange[2]}), 0, 2, false)
			}
		case 2:
			if mood == 1 {
				for j := range 110 {
					h := hash(j, 3, 97)
					x := mod(h-a.X*3-t*3, W)
					y := mod(h>>5+t*(14+h&3), H)
					if x > 2*x0 && x < 2*x1 {
						s.Drop(x, y, 1, 7+h&3, px.RGB(170, 200, 240), 80, 9999)
					}
				}
			} else if mood == 2 {
				for j := range 70 {
					h := hash(j, 4, 97)
					x, y := mod(h-a.X*(260+h&127)>>7+px.Sin(t+h)*8>>14, W), mod(h>>5+t*(2+h&1), H)
					if x > 2*x0 && x < 2*x1 {
						s.Drop(x, y, 1+h>>3&1, 1+h>>3&1, px.RGB(250, 250, 255), 200, 9999)
					}
				}
			}
			for j := range 4 { // lamps on the roofs
				if x := mod(j*120-a.X*34>>8, 400) - 30; t/30%2 == j%2 && x > x0 && x < x1 {
					s.Halo(x, -a.Y-78+j%3*14, 9, px.RGB(255, 80, 80), 120)
				}
			}
		}
		if fancy { // something close goes by, too near to be sharp
			col := [4]uint32{hx("7c5838"), hx("142c1c"), hx("100c28"), hx("181034")}[p&3]
			if q.Dark > 100 {
				col = px.Mix(col, px.RGB(8, 8, 24), 140)
			}
			for j := range 4 {
				h := hash(j, 6, 99)
				x := mod(j*230+h%90-a.X*3, 920) - 120
				if x < 2*x0-20 || x > 2*x1+20 {
					continue
				}
				for d := range 4 {
					s.Puff(x+d*26, H+6-h>>(4+d)&15, 26+h>>d&15, col, 150, 9999, false)
				}
			}
		}
	}
	if m.dash > 0 || m.gold > 0 {
		for j := range 18 {
			h := hash(j, t/40, 101)
			x := mod(h-t*(14+h&7), W+140) - 70
			s.Spark(x, 30+h>>3%250, 40+h&31, 1, px.RGB(255, 246, 214), 70, 0, 9999)
		}
	}
}

// ---- instruments

func (m *running) instruments(on bool) {
	g, c, w := m.g, m.g.C, m.w
	g.toastY = 76
	big := func(x, y int, s string) {
		px.Text12.Big(c, x+2, y+2, s, cEdge)
		px.Text12.Big(c, x, y, s, px.Wood[8])
	}
	big(14, 10, num(m.metres()))
	px.Text12.Outlined(c, 18+px.Text12.Width(num(m.metres()))*2, 20, pick("m", "米"), px.Wood[7], cEdge)
	if g.Set.Hud != hudNone {
		g.iconAt("coin", 24, 54, 2, px.Opt{})
		px.Text12.Outlined(c, 38, 47, num(m.seen), px.Gold[5], cEdge)
		m.helps()
	}
	// letters and names in the world
	for _, q := range m.words {
		x, y := m.a.screen(q.x, -q.h-q.t/4)
		if x > -60 && x < W+60 {
			px.Text12.Outlined(c, x-px.Text12.Width(q.text)/2, y, q.text, q.col, cEdge)
		}
	}
	for _, q := range m.marks {
		x, y := m.a.screen(q.n*runMetre, -10)
		if x > -60 && x < W+60 {
			s := pick("his best", "最好成绩")
			if q.who != "" {
				s = rivalName(q.who)
			}
			px.Text10.Outlined(c, x-24, y-2, s, px.Wood[8], cEdge)
		}
	}
	// the beginning: what there is to do, and how
	if n := m.t; n < 330 && !m.demo && m.over == 0 {
		slide := max(0, 26-n)*8 + max(0, n-300)*8
		y := H - 22 - 16*len(m.open())
		for i, k := range m.open() {
			x := 14 - slide - i*slide/3
			c.Rect(x, y+2, 8, 8, cEdge)
			c.Rect(x+2, y+4, 4, 4, px.Wood[7])
			px.Text12.Outlined(c, x+14, y-1, runTasks[k].Name.String(), px.Wood[8], cEdge)
			y += 16
		}
	}
	if w.Best["runner"] < 150 && m.t > 20 && m.t < 900 && m.over == 0 && on {
		if len(m.things) > 0 && m.ducks() {
			g.keyHint(W/2, H-40, g.keyName(KDown), pick("duck", "蹲下"))
		} else {
			g.keyHint(W/2, H-40, pick("Space", "空格"), pick("jump, and once more in the air", "起跳，空中还能再跳一次"))
		}
	}
	if m.daily {
		n, of := m.metres(), m.goal()
		g.pill(W/2-80, 14, 160, 6, n*1000/of, px.Orange[3], px.Orange[2])
		s := pick("today: ", "今日：") + m.info.Unit(of)
		if n >= of {
			s = pick("done!", "达成！")
		}
		px.Text10.Outlined(c, W/2-px.Text10.Width(s)/2, 24, s, px.Wood[8], cEdge)
	}
	if m.ready > 0 {
		s := num((m.ready + 25) / 26)
		big(W/2-px.Text12.Width(s), H/2-40, s)
	}
}

// ducks tells whether the next thing before him hangs low.
func (m *running) ducks() bool {
	for _, t := range m.things {
		if d := t.x - m.b.x>>8; !t.off && d > 0 && d < 200 && t.kind != 'o' && t.kind != '*' && t.kind != '?' {
			return t.kind == 'g'
		}
	}
	return false
}

// helps: the letters that he has, and what is at work.
func (m *running) helps() {
	c := m.g.C
	x := W - 112
	for i := range 5 {
		s := px.Get("r_l_" + runLetters[i:i+1]).F[0]
		o := px.Opt{}
		if m.word>>i&1 == 0 && m.gold == 0 {
			o = px.Opt{Tint: nightInk, TintA: 130, Alpha: 130}
		}
		y := 18
		if m.gold > 0 {
			y += px.Sin(m.t*6-i*30) * 2 >> 14
		}
		c.Draw(s, x+i*20+8, y, o)
	}
	x = W - 24
	for _, q := range [5]struct {
		id      string
		n, most int
	}{{"coffee", m.dash, 150 + []int{0, 60, 120, 210}[clamp(m.w.up("runner", "coffee"), 0, 3)]}, {"magnet", m.magnet, 540 + 120*m.w.up("runner", "magnet")}, {"spring", m.spring, 600}, {"shrink", m.tiny, 480}, {"bubble", m.shields, 0}} {
		if q.n <= 0 {
			continue
		}
		c.Draw(px.Get("r_i_" + q.id).F[0], x, 46, px.Opt{})
		if q.most > 0 {
			c.Rect(x-10, 58, 20, 4, cEdge)
			c.Rect(x-9, 59, max(18*q.n/q.most, 1), 2, px.Sea[5])
		} else if q.n > 1 {
			px.Text10.Outlined(c, x+4, 48, "×"+num(q.n), px.Wood[8], cEdge)
		}
		x -= 26
	}
}
