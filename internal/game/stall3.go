package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The picture of the night stall, seen from the hearth: the square at this hour and in this weather, the guests at the counter, the pans,
// and he himself in front of them.

// By day the houses at the square have other colours, and no light behind the windows.
var stallDay = px.Swap(px.Purple[:4], px.Brick[1:5], px.Indigo[:4], px.Stone[2:6], px.Green[:2], px.Green[3:5], px.Red[1:3], px.Red[3:5], px.Pink[1:3], px.Pink[2:4], px.Glow[2:3], px.Sea[4:5], px.Glow[3:4], px.Grey[5:6], px.Glow[0:1], px.Red[3:4])

// The counter of the stall at the square is 72 pixels wide and becomes the whole picture.
var stallGlass = [4]int{-36, -50, 144, 81}

// thing draws something out of the bag with its middle at a point.
func (a *arena) thing(id string, x, y, n int, o px.Opt) {
	p, mp := picOf(id)
	if p == nil {
		return
	}
	if mp != nil && o.Map == nil {
		o.Map = mp
	}
	q := *p
	q.AX, q.AY = 0, 0
	o.W, o.H = p.W*n, p.H*n
	a.pic(&q, x-p.W*n/2, y-p.H*n/2, o)
}

func (m *stalling) paint() {
	a, w := m.a, m.w
	a.X, a.Y = 0, 0
	if m.demo {
		a.X = -76
	}
	air := w.nowAir()
	h := hourOf(solar(w.Clock.Min(), w.season()), air)
	h.moonlight(w.moonPhase())
	dark := h.darkness()
	var amb [3]int
	for i := range amb {
		amb[i] = clamp(h.amb[i]+h.sun[i]*3/4, 40, 256)
	}
	a.open(amb)
	m.square(&h, air, dark)
	for pass := range 2 { // whoever walks passes behind the others
		for _, q := range m.l {
			if (q.st == dsCome || q.st == dsGo) == (pass == 0) {
				m.sitter(q)
			}
		}
	}
	a.frame("l_frame", 0, 0, 0, px.Opt{})
	m.lanterns(dark)
	m.counter()
	for i := range m.fire {
		m.hearth(i)
	}
	for i := range m.air {
		q := &m.air[i]
		if q.t < 0 {
			continue
		}
		k := q.t * 256 / q.n
		x, y := q.x0+(q.x1-q.x0)*k>>8, q.y0+(q.y1-q.y0)*k>>8-k*(256-k)*22>>14
		a.thing(q.icon, x, y, 1, px.Opt{Lit: 150})
	}
	warm := px.RGB(255, 196, 130)
	a.lamp(160, 158, 190, warm, 70+dark/3) // the light of the lanterns on this side
	if q := &m.him; q.pic != nil {
		x := q.X >> 8
		a.glaze(x-15, stFloor-3, 30, 3, 0, 90)
		a.lamp(x, 156, 40, warm, 70)
		a.large(q.pic, x+q.px*2, stFloor+q.py*2, 2, px.Opt{Flip: q.flip, Lit: 110})
		if d := m.load; d != nil {
			_, by, _, _ := q.pic.Bounds()
			y := stFloor + (by-q.pic.AY+q.py)*2 - 12
			o := px.Opt{Lit: 150}
			burn(&o, d.state)
			a.large(px.Get("l_plate").F[0], x, y+15, 2, px.Opt{Lit: 150})
			a.thing(d.d.ID, x, y, 2, o)
			if d.age < 300 && d.taste&fvCool == 0 && a.T%9 == 0 {
				a.spit(x+a.r.In(-7, 7), y-8, 0, -a.r.In(50, 90), 0, 46, px.Grey[6], 0, 1, false)
			}
		}
	}
	a.close(56)
}

// burn gives food the colour of what has happened to it.
func burn(o *px.Opt, state int) {
	switch state {
	case ckRaw:
		o.Tint, o.TintA = px.Pal[px.Wood[7]]&0xFFFFFF, 110
	case ckOver:
		o.Tint, o.TintA = px.Pal[px.Wood[2]]&0xFFFFFF, 110
	case ckBurnt:
		o.Tint, o.TintA = px.Pal[px.Ink[0]]&0xFFFFFF, 225
	}
}

// square is what lies behind the counter.
func (m *stalling) square(h *hour, air *Air, dark int) {
	a, c := m.a, m.a.C
	for y := 0; y < 96; y += 3 {
		t := y * 512 / 96
		col := px.Mix(h.top, h.mid, min(t, 256))
		if t > 256 {
			col = px.Mix(h.mid, h.low, t-256)
		}
		c.Box(0, y, ViewW, 3, col&0xFFFFFF|runFinal)
	}
	for i := range 90 {
		x, y := hash(i, 1, 21)%410-90, 14+hash(i, 2, 21)%44
		if k := h.stars - hash(i, 4, 21)%120; k > 30 && hash(i, a.T/50, 3)%19 != 0 {
			c.Box(x-a.X, y, 1, 1, px.Mix(h.mid, 0xFFFFFF, min(k, 230))&0xFFFFFF|runFinal)
		}
	}
	if h.stars > 60 {
		m.moon(222, 34, m.w.moonPhase(), h)
	}
	o := px.Opt{}
	if dark < 120 {
		o.Map = stallDay
	}
	far, town := px.Get("l_far").F[0], px.Get("l_town")
	for _, x := range [2]int{-320, 0} {
		if x+320 <= a.X {
			continue
		}
		a.pic(far, x, 91, o)
		a.pic(town.F[0], x, 98, o)
		if dark >= 120 {
			a.lights(town, x, 98, dark)
		}
		for i := range 5 { // water of the fountain
			k := (a.T + i*13) % 30
			a.rect(x+172+i*4-(i-2)*k/20, 70+k*k/60, 1, 2, px.Water[4])
		}
	}
	m.passers(dark)
	k := max(air.Rain, air.Snow)
	for i := range k * 2 / 3 {
		x := hash(i, 3, 5)%(ViewW+40) - 20
		if air.Snow > air.Rain {
			y := (hash(i, 7, 5) + a.T/3*(2+i%3)/2) % 100
			c.Rect(x+px.Sin(a.T/2+i*40)*3>>14, y, 1+i%5/4, 1+i%5/4, px.Grey[7])
		} else {
			y := (hash(i, 7, 5) + a.T*5) % 110
			c.Glaze(x-y*air.Way*air.Wind/900, y-6, 1, 6, 0xF0DCC8, 90)
		}
	}
	if m.demo { // beside the stall
		a.rect(-320, 98, 320, 82, px.Purple[2-b2i(dark >= 120)])
		for j := range 9 {
			for i := range 8 {
				a.rect(-320+i*44+j%2*22, 102+j*9, 30, 1, px.Purple[3-2*b2i(dark >= 120)])
			}
		}
	}
}

// moon shows as much of itself as tonight in the real sky.
func (m *stalling) moon(x, y, phase int, h *hour) {
	k := px.Cos(phase * 128 / 14)
	for dy := -7; dy <= 7; dy++ {
		r := isqrt(56 - dy*dy)
		for dx := -r; dx <= r; dx++ {
			on := dx*16384 > r*k
			if phase > 14 {
				on = -dx*16384 > r*k
			}
			col := px.Mix(h.mid, px.RGB(120, 130, 190), 60)
			if on {
				if col = px.RGB(255, 246, 214); (dx+9)*(dy+11)%23 == 0 || dx > 1 && dx < 4 && dy > 1 && dy < 4 {
					col = px.RGB(226, 212, 184)
				}
			}
			m.a.C.Box(x+dx-m.a.X, y+dy, 1, 1, col&0xFFFFFF|runFinal)
		}
	}
}

// passers: somebody always crosses the square.
func (m *stalling) passers(dark int) {
	a := m.a
	for i, q := range [...]struct {
		s     string
		v, at int
	}{{"k_kernel_walk", 5, 60}, {"l_esc", 7, 400}, {"a_duck", 3, 260}} {
		if !px.Has(q.s) || q.s == "k_kernel_walk" && m.seated("kernel") || q.s == "l_esc" && m.seated("esc") {
			continue
		}
		d := (a.T*q.v/16 + q.at) % 1100
		x, flip := d-120, false
		if i == 1 {
			x, flip = 440-d, true
		}
		s := px.Get(q.s)
		p := s.F[a.T/9%len(s.F)]
		a.body(p, x, 95-(p.H-p.AY), px.Opt{Flip: flip, Tint: px.Pal[px.Indigo[0]] & 0xFFFFFF, TintA: dark / 3})
	}
}

func (m *stalling) seated(id string) bool {
	for _, q := range m.l {
		if q.def.ID == id {
			return true
		}
	}
	return false
}

// lanterns hang between the seats.
func (m *stalling) lanterns(dark int) {
	a := m.a
	l := []int{-72, 72}
	if len(m.seats)%2 == 0 {
		l = []int{-48, 48}
	}
	if m.up("lamps") > 1 {
		if len(m.seats)%2 == 0 {
			l = append(l, -96, 96)
		} else {
			l = append(l, -24, 24)
		}
	}
	p := px.Get("l_lantern")
	wind := 2 + m.w.nowAir().Wind/16
	for i, x := range l {
		q := p.F[0].Turned((px.Sin(a.T+i*70)*wind>>14)&255, 0, 0)
		a.pic(q, 160+x, 16, px.Opt{})
		k := (210 - 24*len(l)) * (96 + dark*5/8) >> 8
		a.lamp(160+x, 34, 104, px.RGB(255, 170, 96), k+a.flicker(i, 12))
		a.lamp(160+x, 34, 26, px.RGB(255, 224, 150), k*3/4)
	}
}

// counter: the plank, and what stands on it.
func (m *stalling) counter() {
	a := m.a
	a.frame("l_counter", 0, 0, stCounter, px.Opt{})
	for _, q := range m.l {
		if q.st == dsEat && q.got != nil {
			x := m.seats[q.seat]
			a.frame("l_plate", 0, x, stBench>>8, px.Opt{})
			o := px.Opt{Lit: 60}
			burn(&o, q.got.state)
			if q.mood > 0 {
				o.Cut = min(q.t/(30*q.def.Eat/100+1), 11)
			}
			if o.Cut < 11 {
				a.thing(q.got.d.ID, x, stBench>>8-9+o.Cut, 1, o)
			}
		}
	}
	// a stick of incense burns as long as guests come
	n := max(m.long-m.age, 0) * 24 / max(m.long, 1)
	a.frame("l_censer", 0, 17, stBench>>8+1, px.Opt{})
	if m.demo {
		n = 14
	}
	a.rect(17, stBench>>8-8-n, 1, n+1, px.Red[4])
	if n > 0 {
		a.rect(17, stBench>>8-9-n, 1, 1, px.Glow[1])
		if a.T%16 == 0 {
			a.spit(17, stBench>>8-10-n, a.r.In(-8, 8), -40, 0, 80, px.Grey[5], 0, 1, false)
		}
	}
	a.frame("l_till", 0, 303, stBench>>8+3, px.Opt{})
	a.sprite("l_cat", 17, stHearth, px.Opt{})
	a.frame("l_sticks", 0, 296, stHearth, px.Opt{})
	a.frame("l_sauce", 0, 306, stHearth, px.Opt{})
}

// where the food is while it cooks: from the foot of the pan; 1: in front of it.
var panFood = map[string][3]int{"fry": {0, -13, 0}, "boil": {0, -19, 0}, "steam": {0, -20, 0}, "bake": {0, -8, 1}, "deep": {0, -17, 0}, "brew": {14, -8, 1}, "toss": {0, -15, 0}, "blend": {0, -14, 1}}

func (m *stalling) hearth(i int) {
	a, b := m.a, &m.fire[i]
	x, y := m.fireX(i), stHearth
	a.C.Glaze(x-a.X-20, y-1, 40, 2, 0, 90)
	a.frame("l_stove", 0, x, y, px.Opt{})
	if b.dish == nil {
		return
	}
	st, how := b.state(), b.dish.How
	y -= 8
	if b.c.Wide > 0 || how == "brew" || b.part.made {
		a.sprite("l_flame", x, y+3, px.Opt{})
		a.lamp(x, y-6, 40, px.RGB(255, 150, 70), 120+a.flicker(i*3, 24))
	}
	if st >= ckNearly && st < ckBurnt && b.c.Wide > 0 || how == "blend" && st == ckRaw {
		y -= a.T / 4 & 1 // it rattles
	}
	f := panFood[how]
	food := func() {
		if b.t < 0 {
			return
		}
		o := px.Opt{Lit: 70}
		burn(&o, st)
		if st <= ckNearly {
			o.Tint, o.TintA = px.Pal[px.Wood[7]]&0xFFFFFF, clamp((b.c.Done-b.t)*170/max(b.c.Done, 1), 0, 170)
		}
		dy := -b.pop / 3
		if k := b.t % 100; how == "fry" && k < 24 && st < ckBurnt { // tossed into the air
			dy -= k * (24 - k) / 12
		}
		a.thing(b.dish.ID, x+f[0], y+f[1]+dy, 1, o)
	}
	if f[2] == 0 {
		food()
	}
	a.frame(b.c.Pic, 0, x, y, px.Opt{})
	if f[2] == 1 {
		food()
	}
}

// sitter draws a guest behind the counter.
func (m *stalling) sitter(q *diner) {
	a, d := m.a, q.def
	s := px.Get(d.Sprite)
	x, y, k := q.x>>8, stCounter+4, 0
	walks := q.st == dsCome || q.st == dsGo && q.t >= 24
	o := px.Opt{Lit: 118, Flip: m.x < q.x}
	switch {
	case d.Flap > 0:
		k = (a.T + q.seat*7) / d.Flap
	case d.Flap == -1:
		k = b2i(walks) * q.step / 6
	case d.Flap == -2:
		k = b2i((a.T+q.seat*37)%170 < 8)
	case d.Flap == 0 && len(s.F) > 1 && q.st >= dsEat && q.mood == 0:
		k = 1 // into the shell
	}
	if q.nap > 0 && d.ID == "kernel" {
		s, k = px.Get("k_kernel_sleep"), 0
	}
	switch {
	case walks:
		o.Flip = q.right == (q.st == dsCome)
		if d.Up == 0 {
			y -= abs(px.Sin(q.step*8)) * 3 >> 14
		}
	case q.st == dsEat && q.mood > 0:
		y += q.t / 9 & 1
		if q.mood == 4 && q.t < 50 { // a jump for joy
			y -= abs(px.Sin(q.t*5)) * 7 >> 14
		}
	case q.st == dsWait && q.pat*4 < q.most && q.nap == 0 && d.Habit != "sits":
		x += a.T / 5 & 1 // cannot sit still any longer
	}
	if d.Up > 0 {
		y -= d.Up + px.Sin(a.T*2+q.seat*50)*2>>14
	}
	p := s.F[mod(k, len(s.F))]
	y -= (p.H - p.AY) * 2
	a.large(p, x, y, 2, o)
	q.top = y - p.AY*2
	if q.mark != "" && (q.st >= dsEat || q.mark == "zzz" || q.mark == "query") && px.Has("x_"+q.mark) {
		f := px.Get("x_" + q.mark)
		a.pic(blown(f.F[a.T/14%len(f.F)], 2), x+4, q.top-2, px.Opt{Lit: 220})
	}
}

// ---- what lies on the picture

// point tells what is under the pointer: 1 a guest, 2 a fire, 3 a place, 4 a slip.
func (m *stalling) point(x, y int) (kind, to int) {
	switch {
	case y < 27:
		for i := range m.slips {
			if abs(x-m.slipX(i)) < 23 {
				return 4, i
			}
		}
		return 0, 0
	case y < 110:
		for s, sx := range m.seats {
			if abs(x-sx) < 24 {
				return 1, s
			}
		}
	case y < 148:
		for i := range m.fire {
			if abs(x-m.fireX(i)) < 26 {
				return 2, i
			}
		}
	}
	return 3, x
}

func (m *stalling) instruments(on bool) {
	g, c := m.g, m.g.C
	for i := range m.slips {
		m.slipOut(i, on)
	}
	x, y := m.a.screen(293, stBench>>8-6)
	s := num(m.shown)
	px.Text10.Center(c, x, y-1, 40, s, px.Glow[2])
	if m.demo {
		return
	}
	for i := range m.fire {
		if m.fire[i].dish != nil && m.fire[i].t >= 0 {
			m.gauge(i)
		}
	}
	for _, q := range m.l {
		m.speech(q)
	}
	x = m.x >> 7 &^ 1
	if m.wordT > 0 {
		y := 2*(stFloor-52) - (60-m.wordT)/3&^1
		if m.load != nil {
			y -= 44
		}
		px.Text12.Outlined(c, clamp(x-px.Text12.Width(m.word)/2, 6, W-6-px.Text12.Width(m.word)), y, m.word, m.wordCol, px.Ink[0])
	}
	if !on {
		return
	}
	k, i := m.target()
	if in := g.In; g.ui.mouse && in.MIn {
		if k, i = m.point(in.MX/2, in.MY/2); k > 0 && k < 3 || k == 4 && len(m.slips[i].l) > 0 {
			g.ui.point = true
		}
		if k == 1 && (m.load == nil || m.at(i) == nil) || k == 2 && (m.load != nil || m.fire[i].dish == nil) {
			k = 0
		}
	}
	switch k {
	case 1:
		g.markBox([4]int{m.seats[i]*2 - 26, stCounter*2 + 2, 52, 18})
	case 2:
		g.markBox([4]int{m.fireX(i)*2 - 36, stHearth*2 - 66, 72, 66})
	}
	if m.w.Count["stall"] > 1 || m.guests > 5 {
		return
	}
	// how it goes, in the first two evenings
	keys := "1–" + num(len(m.slips))
	switch {
	case m.load != nil:
		g.keyRow(340, [][2]string{{"← →", pick("walk", "走过去")}, {g.keyName(KA), pick("serve it", "端给客人")}, {g.keyName(KB), pick("eat it himself", "自己吃掉")}})
	case m.idleFires() == len(m.fire):
		g.keyRow(340, [][2]string{{keys, pick("put a dish on the fire", "下锅")}, {g.keyName(KPrev) + " " + g.keyName(KNext), pick("choose", "选菜")}, {g.keyName(KA), pick("start", "开火")}})
	default:
		g.keyRow(340, [][2]string{{g.keyName(KA), pick("take it off when it is golden", "变金色时起锅")}, {keys, pick("one more dish", "再下一道")}})
	}
}

// slipOut: a wooden slip for every dish hangs from the beam.
func (m *stalling) slipOut(i int, on bool) {
	g, c, s := m.g, m.g.C, &m.slips[i]
	x, _ := m.a.screen(m.slipX(i), 0)
	x -= 44
	y := 6 - s.pop/3&^1
	hot := on && !m.demo && (g.ui.mouse && g.In.MIn && g.In.MY < 54 && abs(g.In.MX-x-44) < 46 || !g.ui.mouse && m.sel == i && m.load == nil)
	c.Rect(x+14, 0, 2, y+2, px.Ink[1])
	c.Rect(x+72, 0, 2, y+2, px.Ink[1])
	c.Glaze(x+2, y+44, 84, 4, nightInk, 90)
	g.box(x, y, 88, 44, [2]uint8{px.Wood[6], px.Wood[7]}[b2i(hot)])
	c.Rect(x+2, y+40, 84, 2, px.Wood[5])
	o := px.Opt{}
	if len(s.l) == 0 {
		o = px.Opt{Tint: px.Pal[px.Wood[5]] & 0xFFFFFF, TintA: 200}
	}
	g.icon(s.d.ID, x+5, y+5, o)
	if n := len(s.l); n > 0 {
		t := num(n)
		px.Text10.Outlined(c, x+34-px.Text10.Width(t), y+26, t, px.Grey[7], cEdge)
	}
	k := 0
	for f := range flavours {
		if s.taste>>f&1 != 0 {
			g.stamp(x+37+k%2*19, y+2+k/2*19, f)
			k++
		}
	}
	px.Text10.Text(c, x+78, y+4, num(i+1), cDim, -1)
	if len(s.l) == 0 {
		c.Glaze(x+2, y+2, 84, 38, px.Pal[px.Wood[6]]&0xFFFFFF, 130)
		px.Text12.Center(c, x, y+14, 88, pick("sold out", "卖完了"), px.Red[2])
	}
	if hot {
		g.markBox([4]int{x + 1, y + 1, 86, 42})
	}
}

// gauge stands beside a pan like a thermometer: pale, green, gold, green, dark.
func (m *stalling) gauge(i int) {
	c, b := m.g.C, &m.fire[i]
	x, _ := m.a.screen(m.fireX(i)+21, 0)
	const y, h = 2*stHearth - 66, 60
	c.Rect(x, y, 12, h+4, px.Ink[1])
	c.Rect(x-2, y+2, 16, h, px.Ink[1])
	c.Rect(x+2, y+2, 8, h, px.Ink[3])
	st := b.state()
	if b.wide == 0 {
		n := min(b.t*h/max(b.c.Done, 1), h) &^ 1
		col := px.Sea[4]
		if st != ckRaw {
			col = [2]uint8{px.Gold[4], px.Gold[3]}[m.a.T/10%2]
		}
		c.Rect(x+2, y+2+h-n, 8, n, col)
		return
	}
	from, all := b.c.Done-b.wide*2, b.long()
	at := func(t int) int { // the end is the interesting part
		if t < from {
			return t * 20 / max(from, 1)
		}
		return 20 + (t-from)*(h-20)/max(all-from, 1)
	}
	part := func(a, z int, col uint8) {
		p, q := at(a)&^1, at(z)&^1
		c.Rect(x+2, y+2+h-q, 8, max(q-p, 2), col)
	}
	part(0, from, px.Ink[4])
	part(from, b.c.Done-b.wide, px.Sea[3])
	part(b.c.Done-b.wide, b.c.Done+b.wide, px.Green[4])
	part(b.c.Done+b.wide, b.c.Done+b.wide*2+90, px.Brick[2])
	part(b.c.Done-b.wide/3, b.c.Done+b.wide/3, px.Gold[4])
	t := y + 2 + h - at(min(b.t, all))&^1
	col := px.Grey[7]
	if st == ckPerfect && m.a.T/5%2 == 0 {
		col = px.Glow[2]
	}
	c.Rect(x-4, t-3, 20, 6, px.Ink[0])
	c.Rect(x-2, t-1, 16, 2, col)
}

// speech: what a guest says and what he would like, over his head; below it how much patience is left.
func (m *stalling) speech(q *diner) {
	g, c := m.g, m.g.C
	waits := q.st == dsWait && q.got == nil && q.nap == 0 && q.def.Habit != "sits"
	var text []string
	if q.sayT > 0 {
		text = px.Text12.Wrap(q.say, 112)
	}
	if !waits && len(text) == 0 {
		return
	}
	row, high, small := 0, 0, []string(nil)
	if waits {
		high = 20
		switch h := q.def.Habit; {
		case h == "mute":
			row = 26
		case h == "any":
			row = px.Text12.Width(pick("anything", "什么都行"))
		case q.dish != nil && h == "number":
			row = 24
		case q.dish != nil:
			small = px.Text10.Wrap(q.dish.Note.String(), 120)
			for _, l := range small {
				row = max(row, px.Text10.Width(l))
			}
			high = len(small)*13 + 4
		default:
			row = ones(q.wish)*20 - 2
		}
	}
	wd := row
	for _, l := range text {
		wd = max(wd, px.Text12.Width(l))
	}
	wd = (max(wd, 26) + 13) &^ 1
	ht := len(text)*15 + high + 6*b2i(waits) + 8
	ht += ht & 1
	x, _ := m.a.screen(q.x>>8, 0)
	bx := clamp(x-wd/2, 4, W-wd-4) &^ 1
	by := clamp(q.top*2-10-ht, 56, 200)
	if q.sayT > 0 && q.sayT < 8 && !waits {
		by += 8 - q.sayT
	}
	by &^= 1
	g.box(bx, by, wd, ht, cPaper)
	tx := clamp(x, bx+8, bx+wd-8) &^ 1
	c.Rect(tx-4, by+ht-2, 8, 4, cEdge)
	c.Rect(tx-2, by+ht-2, 4, 4, cPaper)
	c.Rect(tx-2, by+ht+2, 4, 2, cEdge)
	y := by + 4
	for _, l := range text {
		px.Text12.Text(c, bx+7, y, l, cInk, -1)
		y += 15
	}
	if !waits {
		return
	}
	px0 := bx + (wd-row)/2&^1
	switch h := q.def.Habit; {
	case h == "mute":
		for i := range 3 {
			c.Rect(px0+i*10, y+8-2*b2i(m.a.T/14%4 == i), 4, 4, cDim)
		}
	case h == "any":
		px.Text12.Text(c, px0, y+3, pick("anything", "什么都行"), cInk, -1)
	case q.dish != nil && h == "number":
		for i := range m.slips {
			if m.slips[i].d == q.dish {
				g.keyCap(px0+4, y+1, num(i+1), false)
			}
		}
	case q.dish != nil:
		for i, l := range small {
			px.Text10.Text(c, px0, y+2+i*13, l, cInk, -1)
		}
	default:
		for i := range flavours {
			if q.wish>>i&1 == 0 {
				continue
			}
			g.stamp(px0, y, i)
			if m.load != nil && m.load.taste>>i&1 == 0 { // the dish in his claws does not have it
				c.Glaze(px0, y, 18, 18, px.Pal[px.Wood[8]]&0xFFFFFF, 170)
			}
			px0 += 20
		}
	}
	y += high
	n := q.pat * 1000 / max(q.most, 1)
	col := px.Mint[2]
	if n < 250 {
		col = [2]uint8{px.Red[3], px.Red[5]}[m.a.T/12%2]
	} else if n < 550 {
		col = px.Gold[3]
	}
	c.Rect(bx+6, y+2, wd-12, 4, px.Wood[6])
	c.Rect(bx+6, y+2, max((wd-12)*n/1000&^1, 2), 4, col)
}
