package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Bug Hunt as one sees it: a dark room with a floor of circuits, four old screens, racks along the wall, and the kernel, which is the
// brightest thing in it.

// Run is one sixtieth of a second.
func (m *hunting) Run(g *Game, on bool) {
	if g.W != m.w {
		return
	}
	m.a.T++
	if on {
		m.w.meanwhile()
	}
	switch {
	case m.still:
	case m.demo:
		if m.step(m.think()); m.over > 150 || m.wave > m.first+2 {
			m.Demo()
		}
	case !on:
	case m.ready > 0:
		if m.ready--; m.ready%26 == 25 {
			g.Snd.Play("tick", 80, 0)
		}
	case m.over > 0:
		if m.step(huntHands{aim: -1}); m.over == 46 {
			g.Snd.Play("no", 100, 0)
		}
		if m.over > 420 || m.over > 120 && (g.In.Press(KA) || g.In.MHit != 0 || g.In.Press(KMenu) || g.In.Press(KB)) {
			m.finish()
		}
	default:
		in := g.In
		if in.Press(KMenu) || in.any > 60*60 && !m.bot {
			m.pause()
		} else if m.bot {
			m.step(m.think())
		} else {
			m.step(m.hands(in))
		}
	}
	m.act()
	if g.Blind || g.skip {
		return
	}
	m.paint()
	if !m.demo {
		m.instruments(on)
	}
}

// hands: arrows and keys, or the mouse, which he follows.
func (m *hunting) hands(in *Input) (h huntHands) {
	h.aim = -1
	dx, dy := in.Dir()
	if in.MMoved || in.MHit != 0 {
		m.mouse = true
	}
	if dx != 0 || dy != 0 {
		m.mouse = false
	}
	if m.mouse && in.MIn {
		if x, y := in.MX/2-m.x>>8, in.MY/2-m.y>>8+6; dist(x, y) > 2 {
			if h.aim = heading(x, y); dist(x, y) > 13 {
				h.dx, h.dy = px.Cos(h.aim)>>6, px.Sin(h.aim)>>6
			}
		}
	} else if h.dx, h.dy = dx*256, dy*256; dx != 0 && dy != 0 {
		h.dx, h.dy = dx*181, dy*181
	}
	h.slap = in.Is(KA) || in.MHeld&1 != 0
	h.net = in.Press(KB) || in.Press(KTool) || in.Press(KPrev) || in.MHit&2 != 0
	return
}

func (m *hunting) pause() {
	g := m.g
	on := func() { m.ready = 52 }
	g.sheet("hunt", pick("A breath", "歇口气"), nil,
		option{id: "on", icon: "coffee", text: pick("Go on", "接着守"), do: on},
		option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
			g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了"), do: on}).esc = on
		}},
		option{id: "again", icon: "key", text: pick("From the beginning", "从头再来"), do: func() { m.begin(m.seed+uint64(b2i(m.rule < 0)), m.rule) }},
		option{id: "stop", icon: "feather", text: pick("Stop here", "就到这里"), do: m.finish}).esc = on
}

// finish: how many there were, and what it is worth.
func (m *hunting) finish() {
	w, n, rule := m.w, m.score, m.rule
	m.still = true
	coins := min(n/25, 400) + m.extra
	word := pick("Held out until wave ", "守到了第 ") + num(m.wave) + pick(".", " 波。")
	if rule >= 0 {
		w.Daily["bugs:best"] = max(w.Daily["bugs:best"], n)
		if n >= m.goal() && w.Daily["bugs:paid"] == 0 {
			w.Daily["bugs:paid"] = 1
			coins += 80
			word = pick("Enough for today. The kernel says thank you.", "今天的目标达成了。内核说谢谢。")
		}
	}
	for _, q := range m.bag {
		w.add(q.ID, q.N, 0)
		w.find(q.ID, 0)
	}
	if w.pinned() == len(huntBook) && w.Flags["hunt:set"] == 0 {
		w.Flags["hunt:set"] = 1
		w.give("look:shiny", 1, 0)
	}
	v := w.reckon(m.info, n, coins, append(m.bag, w.tokens(n/300)...), word, func() {
		if rule >= 0 {
			m.begin(uint64(w.Clock.Day())*31+5, rule)
		} else {
			m.begin(uint64(w.Clock.Civ)*7+uint64(m.g.T), -1)
		}
	})
	v.menu = func() { m.g.front(m.info, m) }
}

// act moves his picture.
func (m *hunting) act() {
	q := &m.him
	clip, moved := "idle", m.moved
	switch {
	case m.still:
		moved = 0
	case m.over > 0:
		clip, moved = "shock", 0
	case m.stun > 0:
		clip, moved = "dizzy", 0
	case m.netT > 0:
		clip = "netround"
	case m.slapT > 0 && m.slapBack:
		clip = "slapback"
	case m.slapT > 0:
		clip = "slap"
	case m.phase > 0 && m.phaseT > 12:
		clip, moved = "cheer", 0
	case moved > 300:
		clip = "run"
	case moved > 20:
		clip = "walk"
	}
	d := m.dir
	if m.netT > 0 {
		d = m.netDir
	}
	switch d = (d + 32) & 255; {
	case d < 64:
		q.Dir = Right
	case d < 128:
		q.Dir = Front
	case d < 192:
		q.Dir = Left
	default:
		q.Dir = Away
	}
	q.o = m.w.Wear
	q.X, q.Y = m.x, m.y
	if m.ready == 0 {
		q.act(m.a, clip, moved)
	}
}

// ---- the picture

// huntProps stand about; nobody walks through them.
var huntProps = [...]struct {
	Pic          string
	X, Y, RX, RY int
}{
	{"v_crt", 33, 86, 17, 5}, {"v_crt", 287, 86, 17, 5}, {"v_crt", 33, 170, 17, 5}, {"v_crt", 287, 170, 17, 5},
	{"v_cap", 66, 60, 7, 4}, {"v_cap", 254, 60, 7, 4}, {"v_sink", 9, 130, 15, 6}, {"v_sink", 311, 130, 15, 6}, {"v_cap", 84, 177, 7, 4}, {"v_cap", 238, 177, 7, 4},
}

var huntGold = px.Swap(px.Purple[1:7], px.Gold[1:7])

// darkness: 0 as always, 256 the light is off.
func (m *hunting) darkness() int {
	if m.rule == 1 {
		return 256
	}
	t := m.waveT - m.eventT
	if m.event != 1 || t < 0 || t > 660 || m.phase > 0 {
		return 0
	}
	k := min(t*12, (660-t)*6, 256)
	if t < 44 && t/6%2 == 0 { // it flickers before it goes out
		k /= 4
	}
	return k
}

type huntLayer struct {
	y int
	f func()
}

func (m *hunting) paint() {
	a := m.a
	a.X, a.Y = 0, 0
	dark := m.darkness()
	a.open(lerp3([3]int{140, 150, 190}, [3]int{44, 50, 84}, dark))
	m.floor(dark)
	var l []huntLayer
	put := func(y int, f func()) { l = append(l, huntLayer{y, f}) }
	for i := range huntProps {
		q := &huntProps[i]
		put(q.Y, func() {
			a.S.Contact(q.X, q.Y-2, q.RX, q.RY-2, 5, 130)
			a.frame(q.Pic, 0, q.X, q.Y, px.Opt{})
			if i < 4 {
				m.glass(i, dark)
			}
		})
	}
	put(huntY, m.kernel)
	put(m.y>>8, func() { m.self(dark) })
	for i := range m.have[cardLamp] {
		q := huntLampAt[i]
		put(q[1], func() {
			a.S.Contact(q[0], q[1], 5, 1, 4, 130)
			a.sprite("v_lamp", q[0], q[1], px.Opt{Lit: 120})
		})
	}
	for i := range m.have[cardDuck] {
		q := huntDuckAt[i]
		put(q[1], func() {
			a.S.Contact(q[0], q[1], 5, 1, 4, 130)
			a.frame("v_duck", 0, q[0], q[1]-b2i(a.T/30%2 == 0), px.Opt{Lit: 120})
		})
	}
	for i := range m.bins {
		q := &m.bins[i]
		put(q.y>>8, func() {
			x, y := q.x>>8, q.y>>8
			a.S.Contact(x, y, 6, 2, 4, 130)
			o := px.Opt{Lit: 110, Flip: q.dir > 64 && q.dir < 192}
			if q.full > 84 { // it chews
				o.H = 14 - a.T/4%2*2
			}
			a.frame("v_gc", b2i(q.full == 0)*(a.T/9%2), x, y, o)
		})
	}
	if m.cup[2] > 0 && (m.cup[2] > 200 || m.cup[2]/8%2 == 0) {
		x, y := m.cup[0], m.cup[1]
		put(y, func() {
			fall := max(m.cup[2]-880, 0)
			a.S.Contact(x, y, 5, 1, 4, 120)
			a.frame("v_c_coffee", 0, x, y-2-fall*fall/3, px.Opt{Lit: 130})
			a.lamp(x, y-6, 34, px.RGB(255, 214, 150), 130)
		})
	}
	for _, b := range m.bugs {
		if b.k == bugLeak && b.in < huntOut {
			m.puddle(b)
		} else {
			put(b.y>>8+20*b2i(b.k == bugMoth), func() { m.bug(b) })
		}
	}
	slices.SortStableFunc(l, func(p, q huntLayer) int { return p.y - q.y })
	for _, q := range l {
		q.f()
	}
	a.after = append(a.after, m.sparkle)
	a.close(150)
}

// huntWires: the lines on a tile of the floor, for the small lights that run along them.
var huntWires = [4][][2]int{{{0, 12}, {14, 12}, {22, 20}, {22, 40}, {30, 48}, {63, 48}}, {{44, 0}, {44, 14}, {52, 22}, {52, 63}}, {{0, 56}, {10, 56}, {16, 62}}, {{36, 28}, {63, 28}}}

func (m *hunting) floor(dark int) {
	a, c := m.a, m.a.C
	for y := 34; y < ViewH; y += 64 {
		for x := 0; x < ViewW; x += 64 {
			a.frame("v_floor", 0, x, y, px.Opt{})
		}
	}
	for i := range 16 {
		if dark > 200 && i > 3 {
			break
		}
		t := a.T + hash(i, 1, 9)%4000
		n := 130 + hash(i, 2, 9)%80
		e := t / n
		w := huntWires[hash(i, e, 3)%4]
		at := t % n
		for k := 1; k < len(w); k++ {
			d := max(abs(w[k][0]-w[k-1][0]), abs(w[k][1]-w[k-1][1]))
			if at >= d {
				at -= d
				continue
			}
			x := hash(i, e, 5)%5*64 + w[k-1][0] + (w[k][0]-w[k-1][0])*at/d
			y := 34 + hash(i, e, 7)%3*64 + w[k-1][1] + (w[k][1]-w[k-1][1])*at/d
			c.Box(x, y, 2-hash(i, e, 8)%2, 1, px.Pal[px.Glow[[4]int{5, 5, 2, 4}[i&3]]]|runShine)
			break
		}
	}
	for x := 0; x < ViewW; x += 64 {
		a.frame("v_wall", 0, x, 34, px.Opt{})
	}
	for i := range 40 { // small lamps on the racks
		h := hash(i, 4, 21)
		if hash(i, (a.T+h)/(24+h%50), 5)%3 > 0 {
			k := []int{4, 4, 2, 5, 1}[h%5]
			c.Box(8+i%10*32+h%4*2-4, 4+i/10*7, 1, 1, px.Pal[px.Glow[k]]|runShine)
		}
	}
	a.frame("v_port", 0, 104, 24, px.Opt{})
	a.frame("v_port", 0, 216, 24, px.Opt{})
	for i := range 4 {
		a.glaze(0, 34+i*2, ViewW, 2, nightInk, 110-i*26)
		a.glaze(0, 34, 12-i*3, ViewH-34, nightInk, 34)
		a.glaze(ViewW-12+i*3, 34, 12-i*3, ViewH-34, nightInk, 34)
	}
	for i := 4; i < 6; i++ {
		if n := m.door[i]; n > 0 {
			d := huntDoors[i]
			c.Box(d[0]-7, 22, 14, 3, px.Pal[px.Glow[a.T/5%2]]|runShine)
			a.lamp(d[0], 28, 44, px.RGB(255, 120, 70), 200)
		}
	}
	for i := range m.have[cardTrap] * 2 {
		q := huntTrapAt[i]
		o, f := px.Opt{Lit: 130}, 0
		if n := m.trap[i]; n > 380 {
			f = 1
			a.lamp(q[0], q[1], 40, px.RGB(255, 90, 70), 220)
		} else if n > 0 {
			o = px.Opt{Alpha: 110}
		} else {
			a.lamp(q[0], q[1], 20, px.RGB(255, 80, 70), 90+a.flicker(i, 30))
		}
		a.frame("v_break", f, q[0], q[1], o)
	}
	for i, q := range m.prints {
		k := 230 - q.t*3/2
		if k <= 0 {
			continue
		}
		s := 1 - i%2*2
		x, y := q.x-px.Sin(q.dir)*s*3>>14, q.y+px.Cos(q.dir)*s*3>>14
		a.glaze(x-1, y, 3, 2, px.RGB(206, 170, 255), k)
	}
}

// glass is what one sees on a screen: rows of code, or that something is coming.
func (m *hunting) glass(i, dark int) {
	a, c := m.a, m.a.C
	d := huntDoors[i]
	x, y := d[0]-15, d[1]-31
	n := m.door[i]
	switch {
	case n > 0:
		for j := range 9 {
			for k := range 10 {
				h := hash(k, j, a.T/3)
				col := [4]uint32{hx("2c1420"), hx("8c3438"), hx("ff8a50"), hx("ffd0a0")}[h%4]
				c.Box(x+k*3, y+j*2, 3, 2, col|[2]uint32{runFinal, runShine}[h%4/2])
			}
		}
		a.lamp(d[0], d[1]-16, 70, px.RGB(255, 130, 80), 230)
	case dark > 128:
		c.Box(x, y, 30, 18, hx("0c0e1c")|runFinal)
	default:
		c.Box(x, y, 30, 18, hx("142046")|runFinal)
		row := a.T / 46
		for j := range 5 {
			h := hash(row+j, i, 31)
			at := x + 2 + h%3*3
			for k := range 1 + h>>4%3 {
				h2 := hash(row+j, k, 40+i)
				wd := min(3+h2%6, x+28-at)
				if wd < 2 {
					break
				}
				c.Box(at, y+2+j*3, wd, 1, px.Pal[[5]uint8{px.Mint[3], px.Blue[6], px.Pink[4], px.Gold[4], px.Sea[5]}[h2>>5%5]]&0xFFFFFF|runFinal)
				at += wd + 2
			}
		}
		if a.T/26%2 == 0 {
			c.Box(x+2, y+16, 2, 1, hx("d8f0e0")|runFinal)
		}
		a.lamp(d[0], d[1]-10, 58, px.RGB(130, 170, 255), 150)
	}
}

// dots writes a small picture with one colour.
func (m *hunting) dots(x, y int, col uint32, rows ...string) {
	for j, r := range rows {
		for i := range len(r) {
			if r[i] == '#' {
				m.a.C.Box(x+i, y+j, 1, 1, col)
			}
		}
	}
}

// kernel: a small computer with the face of a cat. Its lamps show how much it can still take.
func (m *hunting) kernel() {
	a, c := m.a, m.a.C
	x, y := huntX, huntY+9
	if m.hurtT > 18 {
		x += m.hurtT/2%2*2 - 1
	}
	a.S.Contact(x, huntY, 23, 13, 6, 150)
	a.frame("v_core", 0, x, y, px.Opt{Lit: 60})
	for i := range 5 { // its ears
		c.Rect(x-14+i/2, y-29-i, 6-i, 1, px.Grey[3])
		c.Rect(x+8+i-i/2, y-29-i, 6-i, 1, px.Grey[3])
	}
	c.Rect(x-12, y-30, 2, 2, px.Pink[2])
	c.Rect(x+10, y-30, 2, 2, px.Pink[2])
	h := m.hp * 256 / max(m.most, 1)
	col := px.Pal[px.Glow[5]]
	switch {
	case m.over > 0:
		col = px.Pal[px.Glow[0]]
	case h < 90:
		col = px.Pal[px.Glow[a.T/12%2]]
	case h < 150:
		col = px.Pal[px.Glow[2]]
	}
	gx, gy, ink := x-12, y-21, col|runShine
	c.Box(gx, gy, 24, 14, px.Mix(hx("0a1626"), col&0xFFFFFF, 34)&0xFFFFFF|runFinal)
	// it looks at the one that is nearest
	lx, ly, near := 0, 0, 1<<30
	for _, b := range m.bugs {
		if d := dist(b.x>>8-huntX, b.y>>8-huntY); b.here() && b.seen > 100 && d < near {
			near, lx, ly = d, clamp((b.x>>8-huntX)/24, -2, 2), clamp((b.y>>8-huntY)/24, -1, 1)
		}
	}
	switch {
	case m.over > 0:
		m.dots(gx+4, gy+4, ink, "#...#......#...#", ".#.#........#.#.", "..#..........#..", ".#.#........#.#.", "#...#......#...#")
	case m.hurtT > 0:
		m.dots(gx+4, gy+3, ink, "#..............#", ".#............#.", "..#..........#..", ".#............#.", "#..............#")
		m.dots(gx+9, gy+9, ink, ".##.##", "#..#..")
	case m.phase > 0:
		m.dots(gx+4, gy+4, ink, ".##..........##.", "#..#........#..#")
		m.dots(gx+9, gy+8, ink, "#..#..#", ".##.##.")
	default:
		if a.T%190 < 7 {
			m.dots(gx+4+lx, gy+6+ly, ink, "###.........###.")
		} else {
			m.dots(gx+4+lx, gy+3+ly, ink, "###.........###", "###.........###", "###.........###", "###.........###")
		}
		if h < 150 {
			m.dots(gx+9, gy+10, ink, ".##.##", "#..#..")
		} else {
			m.dots(gx+9, gy+9, ink, "#..#..#", ".##.##.")
		}
	}
	for i := range m.most {
		d := 14
		if m.most > 1 {
			d = 12 + i*104/(m.most-1)
		}
		px0, py0 := huntX-px.Cos(d)*23>>14, huntY+px.Sin(d)*12>>14
		if i < m.hp {
			c.Box(px0, py0, 2, 2, ink)
		} else {
			c.Rect(px0, py0, 2, 2, px.Red[1])
		}
	}
	k := 200 + a.flicker(3, 14)
	if m.hurtT > 0 {
		k += m.hurtT * 3
	}
	a.lamp(huntX, huntY-8, 136, px.Mix(col&0xFFFFFF, px.RGB(255, 255, 255), 70)&0xFFFFFF, k)
	if m.over > 6 && m.over%5 == 0 {
		a.spit(huntX+a.r.In(-10, 10), huntY-18, a.r.In(-30, 30), -120, -1, 50, px.Grey[3], 0, 3, false)
	}
}

func (m *hunting) puddle(b *crawler) {
	a := m.a
	p := px.Get("v_puddle").F[0]
	n := b.size
	if b.in > 0 {
		n = b.size * (huntOut - b.in) / huntOut
	}
	n += px.Sin(b.t*4) * 1 >> 14
	o := px.Opt{W: max(n*2, 4), H: max(n*2/3, 3)}
	if b.hurt > 5 {
		o.Tint, o.TintA = 0xFFFFFF, 130
	}
	x, y := b.x>>8, b.y>>8
	a.pic(p, x, y, o)
	for i := range n / 6 { // bubbles in it
		h := hash(i, (b.t+i*17)/40, b.seed)
		a.rect(x+h%max(n, 1)-n/2, y+h>>5%max(n/3, 1)-n/6, 2, 1, px.Wood[4])
	}
}

// turned gives a picture that looks into a direction; n of 256: how large.
func (m *hunting) turned(p *px.Pic, dir, n int) *px.Pic {
	dir = (dir + 4) &^ 7 & 255
	k := huntPic{p, dir, n}
	if q := m.pics[k]; q != nil {
		return q
	}
	s := (p.W + p.H + 4) * n >> 8 * 2
	q := px.NewPic(s, s, s/2, s/2)
	q.Put(p, 0, 0, px.Opt{W: p.W * n >> 8, H: p.H * n >> 8})
	q = q.Turned(dir, 0, 0)
	x0, y0, w, h := q.Bounds()
	r := px.NewPic(w, h, q.AX-x0, q.AY-y0)
	r.Put(q, 0, 0, px.Opt{})
	m.pics[k] = r
	return r
}

// picture gives the picture of a bug as it runs.
func (m *hunting) picture(b *crawler) *px.Pic {
	f := px.Get(huntKinds[b.k].Pic).F
	step := b.t / 6 % 2
	if b.held > 0 || m.over > 0 {
		step = 0
	}
	switch b.k {
	case bugBeetle:
		return f[clamp(3-b.hp, 0, 2)*2+step]
	case bugWorm, bugLoop:
		switch {
		case b.lead == nil:
			return f[0]
		case b.last:
			return f[len(f)-1]
		}
		return f[1]
	}
	return f[step%len(f)]
}

func (m *hunting) bug(b *crawler) {
	a, k := m.a, &huntKinds[b.k]
	x, y, z, size := b.x>>8, b.y>>8, 0, 256
	if b.in > 0 { // out of the screen, down to the floor
		if b.in > huntOut {
			return
		}
		d, q := huntDoors[b.door], 256-b.in*256/huntOut
		sy := d[1] - 21
		if b.door > 3 {
			sy = 26
		}
		x, y, z, size = lerp(d[0], x, q), lerp(sy, y, q), px.Sin(q/2)*9>>14, (110+q*146>>8)&^15
	}
	o := px.Opt{Lit: 100}
	if b.k == bugGold {
		o.Map, o.Lit = huntGold, 200
		a.lamp(x, y, 40, px.RGB(255, 210, 110), 170)
	}
	if b.hurt > 5 {
		o.Tint, o.TintA = 0xFFFFFF, 190
	}
	if b.held > 0 && b.held < 60 { // it will be free soon
		x += a.T / 2 % 2
	}
	switch b.k {
	case bugMoth:
		z += 6 + px.Sin(b.t*6)*2>>14
		a.S.Contact(x, y+13, 4, 1, 4, 100)
	case bugNull:
		if b.seen < 24 {
			return
		}
		if b.seen < 250 {
			o.Alpha = b.seen
		}
		o.Lit = 220
	default:
		a.S.Contact(x, y+k.R/3, k.R, k.R/2, 3, 100)
	}
	q := m.turned(m.picture(b), b.dir, size)
	if b.k == bugQueen && b.st == queenAim { // she stamps, and everybody sees where she is going to run
		x += a.T / 2 % 2
		for i := 26; i < 150; i += 8 {
			px0, py0 := x+px.Cos(b.dir)*i>>14, y+px.Sin(b.dir)*i>>14
			if (i/8+a.T/4)%3 > 0 && py0 > huntTop {
				a.glaze(px0-1, py0-1, 3, 3, px.RGB(255, 110, 70), 210)
			}
		}
	}
	if v := 256 - b.seen; v > 12 && (b.k == bugHeisen || b.k == bugGhost) { // looked at, it is in three places at once
		for i := range 3 {
			dx, dy := px.Sin(b.t*5+i*85)*v*k.R/3>>22, px.Cos(b.t*7+i*85)*v*k.R/4>>22
			a.pic(q, x+dx, y-z+dy, px.Opt{Alpha: 50 + b.seen/3, Lit: 200, Tint: px.Pal[px.Glow[5]] & 0xFFFFFF, TintA: v / 2})
		}
		return
	}
	a.body(q, x, y-z, o)
}

// self: he, and the net when it goes round.
func (m *hunting) self(dark int) {
	a, q := m.a, &m.him
	x, y := m.x>>8, m.y>>8
	a.S.Contact(x, y, 6, 1, 4, 150)
	a.lamp(x, y-8, 44+44*dark>>8, px.RGB(255, 222, 176), 120+100*dark>>8)
	net := func() {
		d := m.netDir & 255
		p := m.turned(px.Get("t_net").F[0], d+64, (m.netR()-10)*256/13)
		a.body(p, x+px.Cos(d)*8>>14, y-6+px.Sin(d)*5>>14, px.Opt{Lit: 130})
	}
	behind := m.netDir&255 > 128
	if m.netT > 0 && behind {
		net()
	}
	o := px.Opt{}
	if m.quick > 0 && m.moved > 100 && q.pic != nil {
		for i := 2; i > 0; i-- {
			g := px.Opt{Alpha: 90 - i*30, Flip: q.flip, Lit: 200, Tint: px.RGB(255, 200, 120), TintA: 120}
			a.pic(q.pic, x+q.px-px.Cos(m.dir)*i*7>>14, y+q.py-px.Sin(m.dir)*i*7>>14, g)
		}
	}
	q.show(a, o)
	if m.netT > 0 && !behind {
		net()
	}
}

// sparkle: what is painted when the light is done.
func (m *hunting) sparkle() {
	a, s := m.a, m.a.S
	x, y := m.x>>7, (m.y>>8-6)*2
	if t := 13 - m.slapT; m.slapT > 0 && t > 2 { // the air behind his claw
		for i := -7; i <= 7; i++ {
			d := m.slapDir + i*6
			r := 30 + t - abs(i)/2
			if k := 250 - (t-3)*24 - abs(i)*14; k > 0 {
				s.Spark(x+px.Cos(d)*r>>14, y+px.Sin(d)*r>>14, 3, 3, px.RGB(255, 246, 226), k, 0, 9999)
			}
		}
	}
	if m.netT > 0 {
		r := m.netR()*2 - 4
		for i := range 26 {
			d := m.netDir - 4 - i*3
			if (m.netN-m.netT)*14 < i*3 {
				break
			}
			s.Spark(x+px.Cos(d)*r>>14, y+px.Sin(d)*r>>14, 2, 2, px.RGB(236, 244, 255), 190-i*7, 0, 9999)
		}
	}
	for _, q := range m.sparks {
		n := max(dist(q.x1-q.x0, q.y1-q.y0)/5, 1)
		ox, oy := q.x0*2, q.y0*2
		for i := 1; i <= n; i++ {
			nx, ny := q.x0*2+(q.x1-q.x0)*2*i/n, q.y0*2+(q.y1-q.y0)*2*i/n
			if i < n {
				h := hash(i, q.t/3, q.x0)
				nx, ny = nx+h%13-6, ny+h>>5%13-6
			}
			for k := range 6 {
				s.Spark(ox+(nx-ox)*k/6, oy+(ny-oy)*k/6, 2, 2, px.RGB(255, 236, 140), 256-q.t*16, 90, 9999)
			}
			ox, oy = nx, ny
		}
	}
	if m.shield > 0 {
		for i := range 44 {
			d := i*256/44 + a.T/3
			s.Spark(huntX*2+px.Cos(d)*66>>14, huntY*2+px.Sin(d)*42>>14, 2, 2, px.Pal[px.Mint[3]]&0xFFFFFF, 90+60*min(m.shield, 3)-60*(i%2), 30, 9999)
		}
	}
	if m.back > 0 {
		for i := range 60 {
			h := hash(i, 3, 50)
			d, r := h%256, (h>>8%200+m.back*4)%320
			s.Spark(huntX*2+px.Cos(d)*r>>14, huntY*2+px.Sin(d)*r*2/3>>14, 3, 2, px.Pal[px.Glow[5]]&0xFFFFFF, min(m.back*6, 200), 60, 9999)
		}
	}
	for i := range m.have[cardLamp] { // dust in the light
		q := huntLampAt[i]
		s.Halo(q[0], q[1]-9, 26, px.RGB(255, 220, 150), 50)
	}
}

// ---- the instruments: they stand on the wall, not in the way

func (m *hunting) instruments(on bool) {
	g, c, w := m.g, m.g.C, m.w
	g.toastY = 76
	big := func(x, y int, s string, col uint8) {
		px.Text12.Big(c, x+2, y+2, s, cEdge)
		px.Text12.Big(c, x, y, s, col)
	}
	s := num(m.seen)
	big(14, 8, s, px.Wood[8])
	if n := m.times(); n > 1 {
		x := 20 + px.Text12.Width(s)*2
		px.Text12.Outlined(c, x, 18, "×"+num(n), px.Gold[5], cEdge)
		c.Rect(x, 34, 20, 3, cEdge)
		c.Rect(x, 34, 20*m.comboT/140, 3, px.Gold[4])
	}
	px.Text12.Outlined(c, 14, 40, pick("Wave ", "第 ")+num(m.wave)+pick("", " 波"), px.Wood[7], cEdge)
	if m.rule >= 0 {
		px.Text10.Outlined(c, 14, 58, pick("today: ", "今日：")+num(m.score)+" / "+m.info.Unit(m.goal()), px.Gold[5], cEdge)
	}
	if h := g.Set.Hud; h == hudFull && m.newsT == 0 || h == hudSlim && m.waveT < 260 && m.newsT == 0 && m.phase == 0 {
		n := 0 // his cards lie on the shelf
		for k := range cardKinds {
			if m.have[k] == 0 || k == cardBack && m.backs > 0 {
				continue
			}
			p := *px.Get("v_c_" + huntCards[k].Pic).F[0]
			p.AX, p.AY = p.W/2, p.H/2
			x, y := W-30-n%5*38, 20+n/5*32
			g.pic(&p, x, y, 2, px.Opt{})
			if m.have[k] > 1 {
				px.Text10.Outlined(c, x+8, y+2, num(m.have[k]), px.Wood[8], cEdge)
			}
			n++
		}
	}
	for _, q := range m.words {
		x, y := m.a.screen(q.x, -q.h-q.t/4)
		px.Text12.Outlined(c, clamp(x-px.Text12.Width(q.text)/2, 4, W-4-px.Text12.Width(q.text)), y, q.text, q.col, cEdge)
	}
	if n := m.netAt; n > 0 && m.over == 0 && !m.still { // below him: when the net is ready again
		x, y := m.a.screen(m.x>>8, m.y>>8)
		most := max(230-34*m.have[cardNet]-24*m.have[cardCoffee], 60)
		c.Rect(x-11, y+5, 22, 4, cEdge)
		c.Rect(x-10, y+6, 20*(most-n)/most, 2, px.Sea[5])
	}
	if b := m.boss; b != nil && b.in == 0 {
		n, of := b.hp, huntKinds[b.k].HP+max(m.wave/5-1, 0)*4
		if b.k == bugLoop {
			n, of = 0, 7+m.wave/5*2
			for _, q := range m.bugs {
				n += b2i(q.k == bugLoop && !q.off)
			}
		}
		x, y := m.a.screen(b.x>>8, b.y>>8-26)
		c.Rect(x-24, y, 48, 8, cEdge)
		g.pill(x-22, y+2, 44, 4, n*1000/max(of, 1), px.Crab[3], px.Crab[2])
	}
	// what comes now stands on the racks
	switch {
	case m.newsT > 0:
		m.slip()
	case m.waveT < 130 && m.phase == 0 && m.over == 0:
		s, col := pick("Wave ", "第 ")+num(m.wave)+pick("", " 波"), px.Wood[8]
		if m.boss != nil || m.wave%5 == 0 && m.rule != 0 {
			s, col = huntKinds[[3]int{bugQueen, bugGhost, bugLoop}[(m.wave/5-1)%3]].Name.String(), px.Red[5]
		}
		dx := max(16-m.waveT, 0) * 14
		big(W/2-px.Text12.Width(s)-dx, 16, s, col)
		if m.rule >= 0 && m.wave == 1 {
			n := huntRules[m.rule].Note.String()
			px.Text12.Outlined(c, W/2-px.Text12.Width(n)/2, 48, n, px.Wood[7], cEdge)
		}
	case m.darkness() > 0 && m.rule != 1 && m.waveT < m.eventT+180:
		s := pick("Power cut", "停电了")
		big(W/2-px.Text12.Width(s), 16, s, px.Gold[5])
	}
	if w.Best["bugs"] == 0 && m.rule < 0 && m.wave < 3 && m.over == 0 && m.phase == 0 && on {
		if m.t < 420 {
			g.keyHint(W/2, H-26, g.keyName(KA), pick("slap with a claw (or click)", "用爪子拍（也可以点鼠标）"))
		} else if m.t < 1000 {
			g.keyHint(W/2, H-26, g.keyName(KB), pick("swing the net all round (or right click)", "抡一圈网（也可以点右键）"))
		}
	}
	if m.ready > 0 {
		s := num((m.ready + 25) / 26)
		big(W/2-px.Text12.Width(s), 60, s, px.Wood[8])
	}
	if m.over > 44 {
		m.blue()
	}
}

// slip: a kind of bug that he has never met.
func (m *hunting) slip() {
	g, c := m.g, m.g.C
	k := &huntKinds[m.news]
	dy := max(0, 12-(420-m.newsT))*6 + max(0, 12-m.newsT)*6
	x, y := 132, 6-dy
	l := px.Text12.Wrap(k.Note.String(), 292)
	g.Panel(x, y, 372, 28+16*len(l))
	huntPortrait(g, m.news, x+34, y+14+8*len(l), 1, true)
	px.Text12.Text(c, x+68, y+6, k.Name.String(), px.Crab[2], -1)
	for i, s := range l {
		g.dim(x+68, y+22+i*16, s)
	}
}

// huntPortrait shows a bug as it is, n times as large as in the room.
func huntPortrait(g *Game, k, x, y, n int, known bool) {
	q := &huntKinds[k]
	f := px.Get(q.Pic).F
	p := cropped(f[g.T/10%min(len(f), 2)])
	if k == bugWorm || k == bugLoop {
		p = cropped(f[0])
	}
	o := px.Opt{}
	if k == bugGold {
		o.Map = huntGold
	}
	if !known {
		o.Map = shadowMap
	}
	r := *p
	r.AX, r.AY = r.W/2, r.H/2
	o.W, o.H = r.W*n*2, r.H*n*2
	if o.W > 52*n {
		o.W, o.H = r.W*n, r.H*n
	}
	g.C.Draw(&r, x, y, o)
}

// blue: the kernel has had enough.
func (m *hunting) blue() {
	g, c := m.g, m.g.C
	t := m.over - 44
	c.Rect(0, 0, W, min(t*30, H), px.Blue[3])
	if t < 14 {
		return
	}
	for i, r := range []string{"##########....##########", "##########....##########", "....##............##....", "....##............##....", "....##............##....", "....##....####....##....", "....##...#....#...##....", "....##............##...."} { // it is crying
		for j := range len(r) {
			if r[j] == '#' {
				c.Rect(72+j*8, 62+i*8, 8, 8, px.Blue[7])
			}
		}
	}
	for i := range 4 {
		if y := (g.T + i*17) % 68; y < 44 {
			c.Rect(108+i%2*96+i/2*4, 126+y/4*4, 4, 8, px.Blue[6])
		}
	}
	y := 160
	n := min((t-14)*100/170, 100)
	for i, s := range []string{pick("The kernel is on strike. It has been bitten, and it takes that personally.", "内核罢工了。它被咬了，而且往心里去了。"), pick("Collecting tears: ", "正在收集眼泪：") + num(n) + "%",
		pick("To learn more, ask the oracle. The password is BUG_BIT_MY_LEG.", "想了解更多，可以去问先知，暗号是 BUG_BIT_MY_LEG。")} {
		if t > 14+i*12 {
			px.Text12.Text(c, 72, y, s, px.Blue[7], -1)
		}
		y += 24
	}
	if t > 76 && g.T/30%2 == 0 {
		px.Text12.Text(c, 72, y+16, pick("Press any claw", "按任意一只爪子继续"), px.Blue[6], -1)
	}
}

// ---- the cards

// dealing: three cards come up, one of them he may keep.
type dealing struct {
	m    *hunting
	l    []int
	t    int
	gone int
	at   int
}

// Over leaves the game visible.
func (q *dealing) Over() {}

// Run waits until one is chosen.
func (q *dealing) Run(g *Game, on bool) {
	q.t++
	c, u := g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, max(min(q.t*10, 140)-q.gone*8, 0))
	s := pick("Take one", "挑一张")
	if q.gone == 0 && q.t > 8 {
		px.Text12.Big(c, W/2-px.Text12.Width(s)+2, 38, s, cEdge)
		px.Text12.Big(c, W/2-px.Text12.Width(s), 36, s, px.Wood[8])
	}
	const wd, ht = 128, 184
	gap := 20 - 6*b2i(len(q.l) > 3)
	x := (W - len(q.l)*wd - (len(q.l)-1)*gap) / 2
	u.begin("deal", on && q.t > 22 && q.gone == 0)
	if q.t == 23 {
		u.Focus("card" + num(len(q.l)/2))
	}
	took := -1
	for i, k := range q.l {
		in := clamp(24-(q.t-i*5), 0, 24)
		y := 88 + in*in*in/60
		hot, hit := u.Area("card"+num(i), x, 88, wd, ht)
		u.own()
		if hot && q.gone == 0 {
			y -= 8
		}
		if on && q.t > 22 && q.gone == 0 && g.In.Press(K1+Btn(i)) {
			hit = true
		}
		if hit {
			took = i
		}
		if q.gone > 0 {
			if i == q.at {
				y -= q.gone * q.gone / 4
			} else {
				y += q.gone * q.gone * 3 / 2
			}
		}
		if y < H {
			q.card(g, k, x, y&^1, hot && q.gone == 0)
		}
		x += wd + gap
	}
	u.end()
	if took >= 0 {
		q.gone, q.at = 1, took
		g.Sound("levelup")
	}
	if q.gone > 0 {
		if q.gone++; q.gone > 24 {
			g.Pop()
			q.m.take(q.l[q.at])
			q.m.next()
		}
	}
}

func (q *dealing) card(g *Game, k, x, y int, hot bool) {
	const wd, ht = 128, 184
	c, d := g.C, &huntCards[k]
	g.Panel(x, y, wd, ht)
	bg := [3]uint8{px.Crab[4], px.Sea[4], px.Purple[5]}[d.Side]
	c.Rect(x+8, y+8, wd-16, 76, bg)
	c.Rect(x+8, y+8, wd-16, 4, [3]uint8{px.Crab[3], px.Sea[3], px.Purple[4]}[d.Side])
	p := *px.Get("v_c_" + d.Pic).F[0]
	p.AX, p.AY = p.W/2, p.H/2
	dy := 0
	if hot {
		dy = px.Sin(g.T*4) * 2 >> 14 &^ 1
	}
	g.pic(&p, x+wd/2, y+48+dy, 4, px.Opt{})
	px.Text12.Center(c, x, y+92, wd, d.Name.String(), cInk)
	n, have := d.Most, q.m.have[k]
	for i := range n { // how many of them there are
		k := px.Wood[6]
		if i < have {
			k = px.Wood[3]
		} else if i == have {
			k = px.Orange[3]
		}
		c.Rect(x+wd/2-n*5+i*10+1, y+110, 8, 4, k)
	}
	g.para(x+12, y+120, wd-22, d.Note.String(), cDim)
	if hot {
		g.markBox([4]int{x, y, wd, ht})
	}
}

// ---- the collection

type specimens struct{ t, at int }

// Over leaves the game visible.
func (q *specimens) Over() {}

// Run shows who has been caught so far.
func (q *specimens) Run(g *Game, on bool) {
	q.t++
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*20, 140))
	const wd, ht = 484, 244
	x, y := (W-wd)/2, (H-ht)/2&^1
	g.Window(x, y, wd, ht, pick("Collection", "虫子标本")+"   "+num(w.pinned())+"/12", 2)
	u.begin("specimens", on)
	for i, k := range huntBook {
		n := w.Flags["hunt:"+huntKinds[k].ID]
		cx, cy := x+18+i%4*56, y+38+i/4*64
		if hot, _ := u.Area("k"+num(i), cx, cy, 48, 48); hot {
			q.at = i
		}
		u.own()
		g.box(cx, cy, 48, 48, px.Wood[7])
		c.Rect(cx+2, cy+44, 44, 2, px.Wood[6])
		done := c.Clip(cx+2, cy+2, 44, 42) // the large ones look out of their boxes
		huntPortrait(g, k, cx+24, cy+23, 1, n > 0)
		done()
		if i == q.at {
			g.markBox([4]int{cx, cy, 48, 48})
		}
	}
	u.end()
	k := huntBook[q.at]
	d := &huntKinds[k]
	n := w.Flags["hunt:"+d.ID]
	lx := x + 254
	g.box(lx, y+38, 212, 92, px.Sea[2])
	for i := range 6 { // as if it sat on the floor of the machine
		c.Rect(lx+2, y+52+i*14, 208, 2, px.Sea[1])
	}
	huntPortrait(g, k, lx+106, y+84, 2, n > 0)
	if n == 0 {
		px.Text12.Text(c, lx, y+140, "？？？", cInk, -1)
		g.para(lx, y+160, 212, pick("Not met yet. It says it will come by.", "还没抓到过。它说它会来的。"), cDim)
	} else {
		px.Text12.Text(c, lx, y+140, d.Name.String(), cInk, -1)
		px.Text10.Right(c, lx+212, y+142, "×"+num(n), cDim)
		g.para(lx, y+160, 212, d.Note.String(), cDim)
	}
	if on && (g.In.Press(KB) || g.In.Press(KMenu) || g.In.Press(KA)) {
		g.Pop()
		g.Sound("back")
	}
}
