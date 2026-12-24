package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// How the tank looks. Every grain is one coarse pixel; what glows lights the cells around it, and from there the light runs on until
// something holds it back. What is written on the glass is written with a white pen.

// The colours of flowers and confetti.
var petalCols [8]uint8

func init() {
	petalCols = [8]uint8{px.Pink[3], px.Red[5], px.Gold[5], px.Purple[5], px.Blue[6], px.Orange[4], px.Pink[4], px.Grey[7]}
}

const (
	grainShine = 255 << 24
	grainFinal = 254 << 24
)

// shade gives the colour of a grain for a painting; 0: there is nothing.
func (m *tanking) shade(i, x, y int) uint8 {
	q := m.q
	k, s := q.m[i], q.s[i]
	l := stuff[k].Cols
	switch k {
	case mtNone, mtHero, mtSmoke, mtSteam:
		return 0
	case mtWall:
		return l[b2i(y&3 == 3 || (x+y>>2&1*4)&7 == 7)]
	case mtWood:
		return l[b2i(y&3 == 3)]
	case mtFlower, mtConfetti:
		if s == 0 {
			return px.Gold[4]
		}
		return petalCols[s>>5]
	case mtFire:
		return l[min(int(q.v[i])/12, 2)]
	case mtLamp:
		if q.e[i] > 0 {
			return px.Glow[3]
		}
	}
	if phase[k] == phLiquid && open(q.m[i-gridW]) && phase[q.m[i-gridW]] != phLiquid {
		return l[len(l)-1]
	}
	return l[b2i(s&7 == 0 && len(l) > 1)]
}

type critter struct {
	x, y int
	fish bool
	flip bool
	fast bool
}

// grains paints everything that is in the tank and gathers its light.
func (m *tanking) grains() (l []critter) {
	q, c, f, t := m.q, m.a.C, m.a.Q, m.a.T
	hold := make([]int16, f.W*f.H)
	up := -q.dn
	if q.pull == 4 {
		up = -gridW
	}
	glowing := func(cell int, r, g, b int32) {
		e := f.L[cell*3 : cell*3+3]
		e[0], e[1], e[2] = e[0]+r, e[1]+g, e[2]+b
	}
	for y := range tankH {
		out := c.P[(y+tankY)*c.W+tankX:]
		i := q.at(0, y) - 1
		row := (y + tankY - f.Y) / f.Cell * f.W
		for x := range tankW {
			i++
			k := q.m[i]
			if k == mtNone {
				continue
			}
			s, cell := q.s[i], row+(x+tankX-f.X)/f.Cell
			tint := &m.tint[k]
			col := tint[b2i(s&7 == 0)]
			ph := phase[k]
			switch k {
			case mtHero:
				continue
			case mtWater, mtBrine, mtCoffee, mtAcid, mtOil:
				a := 212
				if o := q.m[i+up]; phase[o] == phNone || phase[o] == phGas {
					col, a = tint[2], 236
				} else {
					col = tint[0]
				}
				col = px.Mix(out[x]&0xFFFFFF, col, a)
				hold[cell] += 2
			case mtLava:
				n := noise(x+t/9, y*2-t/14, 7, 31)
				switch {
				case phase[q.m[i+up]] == phNone || phase[q.m[i+up]] == phGas:
					col = px.Pal[px.Gold[5]] & 0xFFFFFF
				case n > 168:
					col = tint[2]
				case n < 96:
					col = tint[1]
				default:
					col = tint[0]
				}
				col |= grainFinal
				glowing(cell, 112, 46, 13)
			case mtFire:
				v := q.v[i]
				switch {
				case v > 26:
					col = tint[2]
				case v > 14:
					col = tint[1]
				case v > 6:
					col = tint[0]
				default:
					col = px.Pal[px.Glow[0]] & 0xFFFFFF
				}
				col |= grainShine
				glowing(cell, 168, 84, 26)
			case mtEmber:
				if (t>>3+int(s))&15 < 5 {
					col = tint[1]
				} else {
					col = tint[0]
				}
				col |= grainFinal
				glowing(cell, 70, 24, 8)
				hold[cell] += 6
			case mtRocket:
				col = tint[0] | grainShine
				glowing(cell, 1500, 1200, 560)
			case mtGlitch:
				col = px.Pal[px.Glow[(t/4+int(s))%10]]&0xFFFFFF | grainShine
				glowing(cell, 420, 200, 560)
			case mtGas:
				col = px.Mix(out[x]&0xFFFFFF, tint[0], 96)
			case mtSmoke:
				col = px.Mix(out[x]&0xFFFFFF, tint[0], min(60+int(q.v[i]), 170))
			case mtSteam:
				col = px.Mix(out[x]&0xFFFFFF, tint[0], 104)
			case mtGlass:
				a := 92
				if q.m[i-1] != mtGlass || q.m[i-gridW] != mtGlass {
					col, a = tint[1], 190
				}
				col = px.Mix(out[x]&0xFFFFFF, col, a)
				hold[cell]++
			case mtIce:
				col = tint[b2i((x+y)&15 == 0 || q.m[i-gridW] != mtIce)]
				col = px.Mix(out[x]&0xFFFFFF, col, 214)
				hold[cell] += 2
			case mtWall:
				col = tint[b2i(y&3 == 3 || (x+(y>>2&1)*4)&7 == 7)]
				hold[cell] += 9
			case mtWood:
				col = tint[b2i(y&3 == 3 || y&3 == 1 && hash(x>>3, y>>2, 5)&7 == 0 && x&7 < 3)]
				hold[cell] += 8
			case mtMetal:
				col = tint[b2i(x&7 == 7)]
				if q.m[i-gridW] != mtMetal {
					col = px.Pal[px.Stone[5]] & 0xFFFFFF
				}
				hold[cell] += 5
			case mtBattery:
				if t%40 < 5 {
					col = px.Pal[px.Gold[6]] & 0xFFFFFF
					glowing(cell, 30, 24, 8)
				} else {
					col = tint[0]
				}
			case mtLamp:
				if q.e[i] > 0 {
					col = px.Pal[px.Glow[3]]&0xFFFFFF | grainShine
					glowing(cell, 170, 136, 84)
				}
			case mtSpring:
				col = tint[(x+t/10)&1]
				if v := q.v[i]; v != 0 && (x+y+t/10)&1 == 0 {
					col = m.tint[v][0]
				}
			case mtDrain:
				switch (x + y*3 + t/5) & 7 {
				case 0:
					col = tint[1]
				case 1:
					col = px.Pal[px.Purple[2]] & 0xFFFFFF
				default:
					col = tint[0]
				}
				hold[cell] += 12
			case mtPlant:
				col = tint[b2i(s&3 == 0)]
				if q.v[i] > 0 {
					col = px.Pal[px.Green[5]] & 0xFFFFFF
				}
				hold[cell] += 3
			case mtFlower, mtConfetti:
				col = px.Pal[petalCols[s>>5]] & 0xFFFFFF
				if s == 0 {
					col = px.Pal[px.Gold[4]] & 0xFFFFFF
				}
			case mtFirework:
				col = tint[0]
				if s&1 == 0 {
					col = px.Pal[px.Grey[7]] & 0xFFFFFF
				}
			case mtAnt, mtFish:
				v := q.v[i]
				l = append(l, critter{x: x, y: y, fish: k == mtFish, flip: (v&1 != 0) != (k == mtAnt && q.sd < 0), fast: v&(antFast|antShock) != 0})
				if k == mtFish && bathes(q.m[i+gridW]) {
					col = px.Mix(out[x]&0xFFFFFF, m.tint[mtWater][0], 212)
				}
			default:
				if ph == phPowder || ph == phHeavy || ph == phSolid {
					hold[cell] += 7
				}
			}
			if e := int(q.e[i]); e > 0 && k != mtLamp {
				spark := px.Pal[px.Glow[3]] & 0xFFFFFF
				if ph == phLiquid {
					spark = px.Pal[px.Glow[5]] & 0xFFFFFF
				}
				col = px.Mix(col&0xFFFFFF, spark, min(40+e*15, 256))
				if e > 8 {
					col |= grainShine
				}
				glowing(cell, 24, 62, 78)
			}
			out[x] = col
		}
	}
	// what a cell hands on
	x0, x1 := (tankX-f.X)/f.Cell, (tankX+tankW-1-f.X)/f.Cell
	y0, y1 := (tankY-f.Y)/f.Cell, (tankY+tankH-1-f.Y)/f.Cell
	for j := range f.H {
		for i := range f.W {
			k := j*f.W + i
			f.Thru[k] = 226
			if i >= x0 && i <= x1 && j >= y0 && j <= y1 {
				f.Thru[k] = uint8(max(233-int(hold[k]), 60))
			}
			for e := k * 3; e < k*3+3; e++ {
				f.L[e] = min(f.L[e], 2500)
			}
		}
	}
	f.Flood()
	for j := y0; j <= y1; j++ { // the light above the tank
		v := int32(1500 - (j-y0)*640/(y1-y0))
		for i := x0; i <= x1; i++ {
			e := f.L[(j*f.W+i)*3:]
			e[0], e[1], e[2] = e[0]+v, e[1]+v, e[2]+v+70
		}
	}
	return
}

func (m *tanking) paint() {
	a := m.a
	a.X, a.Y = 0, 0
	a.open([3]int{92, 88, 118})
	a.pic(px.Get("g_back" + num(m.back)).F[0], tankX, tankY, px.Opt{})
	for _, p := range m.pics {
		s, dy := px.Get(p.name), 0
		if m.over > 0 && m.over < 120 && p.name[:2] == "k_" {
			dy = max(0, px.Sin(m.over*9)*5>>14)
		}
		a.pic(s.At(a.T), tankX+p.x, tankY+p.y-dy, px.Opt{})
	}
	l := m.grains()
	for _, b := range m.bats {
		if i := m.q.at(b[0], b[1]); m.q.m[i] != mtBattery || m.q.m[i+3*gridW+3] != mtBattery || m.q.m[i+6*gridW+6] != mtBattery {
			continue
		}
		a.frame("g_bat7", b2i(a.T%40 < 5), tankX+b[0]+3, tankY+b[1]+3, px.Opt{})
	}
	for _, b := range m.lamps {
		o := px.Opt{}
		on := b2i(m.q.e[m.q.at(b[0]+3, b[1]+3)] > 0)
		if on > 0 {
			o.Shine = true
		}
		if m.q.m[m.q.at(b[0]+3, b[1]+3)] == mtLamp {
			a.frame("g_lamp7", on, tankX+b[0]+3, tankY+b[1]+3, o)
		}
	}
	for _, b := range l {
		name, n := "g_anty", 7
		if b.fish {
			name, n = "g_fishy", 9
		}
		if b.fast {
			n = 3
		}
		// both look to the left as they are drawn
		a.frame(name, (a.T+b.x*3)/n, tankX+b.x, tankY+b.y, px.Opt{Flip: !b.flip})
	}
	if m.body.in {
		m.him.show(a, px.Opt{Lit: 170})
	}
	a.pic(px.Get("g_room").F[b2i(m.trial != nil)], 0, 0, px.Opt{})
	a.glaze(tankX+4, 34, 2, 58, 0xFFFFFF, 26) // the glass
	a.shelfLight(tankX+tankW+6, 6)
	if !m.body.in {
		a.glaze(m.him.X>>8-7, 27, 14, 1, 0, 90)
		m.him.show(a, px.Opt{Lit: 205})
	}
	a.close(130)
}

// shelfLight: a warm light over the shelf, where the light of the tank does not reach.
func (a *arena) shelfLight(x, y int) {
	f := a.Q
	for j := (y - f.Y) / f.Cell; j < f.H-3; j++ {
		for i := (x - f.X) / f.Cell; i < f.W; i++ {
			e := f.L[(j*f.W+i)*3:]
			e[0], e[1], e[2] = e[0]+1330, e[1]+1290, e[2]+1080
		}
	}
}

// ---- what is written on the glass

// dashes draws a frame with a pen: strokes of eight pixels with gaps between them.
func (g *Game) dashes(x, y, w, h int, col uint32, a int) {
	c := g.C
	for i := 0; i < w; i += 14 {
		c.Glaze(x+i, y, min(8, w-i), 2, col, a)
		c.Glaze(x+i, y+h-2, min(8, w-i), 2, col, a)
	}
	for i := 0; i < h; i += 14 {
		c.Glaze(x, y+i, 2, min(8, h-i), col, a)
		c.Glaze(x+w-2, y+i, 2, min(8, h-i), col, a)
	}
}

// marks shows where something is wanted, and how much of it is there.
func (m *tanking) marks() {
	g, c := m.g, m.g.C
	q := m.trial
	if h := q.Hand; h[2] > 0 && m.over == 0 { // he cannot reach further
		x, y, x1, y1 := (tankX+h[0])*2, (tankY+h[1])*2, (tankX+h[0]+h[2])*2, (tankY+h[1]+h[3])*2
		l, t, r, b := tankX*2, tankY*2, (tankX+tankW)*2, (tankY+tankH)*2
		for _, k := range [4][4]int{{l, t, r - l, y - t}, {l, y1, r - l, b - y1}, {l, y, x - l, y1 - y}, {x1, y, r - x1, y1 - y}} {
			if k[2] > 0 && k[3] > 0 {
				c.Glaze(k[0], k[1], k[2], k[3], nightInk, 58)
			}
		}
		g.dashes(x, y, x1-x, y1-y, px.Pal[px.Gold[5]]&0xFFFFFF, 190)
	}
	for i := range q.Want {
		s := &q.Want[i]
		if s.kind > wishMost || s.w >= tankW {
			continue
		}
		x, y, w, h := (tankX+s.x)*2, (tankY+s.y)*2, s.w*2, s.h*2
		col := px.Pal[px.Grey[7]] & 0xFFFFFF
		if m.okay[i] {
			col = px.Pal[px.Mint[3]] & 0xFFFFFF
		}
		if s.kind == wishMost { // the frame is there already
			continue
		}
		g.dashes(x, y, w, h, col, 200)
		k := grainIcon(s.m)
		wd := k.W + 6 + px.Text10.Width(m.amount(i))
		lx, ly := clamp(x+w/2-wd/2, tankX*2+4, (tankX+tankW)*2-wd-4), y-16
		if ly < tankY*2+4 {
			ly = y + h + 4
		}
		c.Glaze(lx-4, ly-2, wd+8, 16, nightInk, 130)
		g.pic(k, lx+k.AX, ly+6, 1, px.Opt{})
		ink := px.Grey[7]
		if m.okay[i] {
			ink = px.Mint[3]
		}
		px.Text10.Text(c, lx+k.W+6, ly, m.amount(i), ink, -1)
	}
}

// amount writes how far a wish has come.
func (m *tanking) amount(i int) string {
	s, n := &m.trial.Want[i], m.have[i]
	switch s.kind {
	case wishMost:
		return num(n) + pick(" (at most ", "（最多 ") + num(s.n) + pick(")", "）")
	case wishDry, wishSafe:
		return ""
	}
	return num(min(n, s.n)) + "/" + num(s.n)
}

func (m *tanking) wishText(s *wish) string {
	name := stuff[s.m].Name.String()
	switch s.kind {
	case wishLit:
		return pick("Lamps on", "灯亮着")
	case wishSwim:
		return pick("Fish swimming", "鱼在游")
	case wishDry:
		return pick("All feet dry", "没人湿脚")
	case wishSafe:
		return pick("Fish unharmed", "鱼没触电")
	case wishMost:
		if s.n == 0 {
			return pick("No ", "没有") + name
		}
		return pick("Hardly any ", "几乎没有") + name
	}
	return name
}

// aim shows where the next grain goes.
func (m *tanking) aim() {
	g, c := m.g, m.g.C
	if m.shelf || m.over > 0 || m.trial != nil && len(m.trial.Kit) == 0 || g.ui.mouse && !m.overTank() || m.body.in && !g.ui.mouse {
		return
	}
	r := tankRadii[m.brush]
	x, y := (tankX+m.x>>8)*2, (tankY+m.y>>8)*2
	n := r*2 + 2
	col := px.Pal[px.Grey[7]] & 0xFFFFFF
	for _, k := range [4][4]int{{x - n - 4, y, 6, 2}, {x + n, y, 6, 2}, {x, y - n - 4, 2, 6}, {x, y + n, 2, 6}} {
		c.Glaze(k[0], k[1]+2, k[2], k[3], 0, 110)
		c.Glaze(k[0], k[1], k[2], k[3], col, 230)
	}
}

func (m *tanking) overTank() bool {
	return m.g.In.in(tankX*2, tankY*2, tankW*2, tankH*2)
}

// ---- the shelf at the right

const tankSideX = 510

func (m *tanking) instruments(on bool) {
	g := m.g
	u := &g.ui
	g.toastY = 64
	if m.trial != nil {
		m.marks()
	}
	m.aim()
	u.begin("tank", on && (m.shelf || u.mouse) && m.over == 0)
	if !m.shelf {
		u.still = true
	}
	if m.trial == nil {
		m.shelfFree()
	} else {
		m.shelfTrial()
	}
	u.end()
	switch {
	case m.over > 80:
		s := pick("Next, please", "下一个")
		if n := m.nextTrial(m.no); n < 0 || trials[n].Group != m.trial.Group {
			s = pick("Choose another", "选下一个")
		}
		g.keyHint(252, 336, g.keyName(KA), s)
	case len(m.news) > 0:
		m.slip()
	case g.Set.Hud == hudFull || g.Set.Hud == hudSlim && m.t < 60*14 && (m.trial == nil && g.W.findings() < 4 || m.no == 0):
		m.keys()
	}
	if m.trial != nil && m.trial.Pull && m.over == 0 {
		m.sides()
	}
}

// slot is one compartment with a picture in the middle.
func (m *tanking) slot(id, pic string, frame, x, y, h int, chosen bool) (hot, hit bool) {
	g, u := m.g, &m.g.ui
	hot, hit = u.Area(id, x, y, 28, h)
	u.own()
	if chosen {
		g.C.Rect(x, y, 28, h-2, px.Gold[5])
	} else if hot {
		g.C.Rect(x, y, 28, h-2, px.Wood[2])
	}
	s := px.Get(pic)
	p := s.F[mod(frame, len(s.F))]
	dy := 0
	if hot && u.down() {
		dy = 2
	}
	bx, by, w, ph := p.Bounds()
	g.pic(p, x+14-(bx-p.AX)*2-w, y+(h-2)/2-(by-p.AY)*2-ph+dy, 2, px.Opt{})
	return
}

// shelfFree: everything there is, what it is like, and the tools.
func (m *tanking) shelfFree() {
	g := m.g
	c := g.C
	show := -1
	for i, k := range tankShelf {
		x, y := tankSideX+i%4*32, 10+i/4*26
		s := px.Get("g_" + stuff[k].ID)
		hot, hit := m.slot("m"+num(i), s.Name, g.T/max(s.T, 1), x, y, 24, i == m.mat)
		if hot {
			show = i
		}
		if hit {
			m.mat = i
			if !g.ui.mouse { // and back to the tank with it
				m.shelf, m.hush = false, true
			}
			g.Sound("ok")
		}
	}
	if show < 0 {
		show = m.mat
	}
	name, note := stuff[tankShelf[show]].Name.String(), stuff[tankShelf[show]].Note.String()
	q := m.q
	tool := [12]struct {
		id, pic    string
		frame      int
		name, note Tx
		do         func()
	}{
		{"speed", "g_speed", m.speed, T("Time", "时间"), T("Stands still, goes, runs.", "停住、正常、快进。"), m.pace},
		{"brush", "g_brush", m.brush, T("Size", "粗细"), T("Four sizes. The wheel does it, too.", "四种大小，滚轮也能换。"), func() { m.brush = mod(m.brush+1, 4); g.Sound("tick") }},
		{"undo", "g_undo", 0, T("Take back", "退一步"), T("Sixteen strokes, not more.", "最多退十六笔。"), m.undo},
		{"new", "g_empty", 0, T("A new tank", "换一缸"), T("Empty, or with something in it.", "空的，或者有点什么的。"), m.renew},
		{"pull", "g_pull", q.pull, T("Down", "哪边是下"), T("Gravity is only a habit.", "重力只是一种习惯。"), func() { m.turn(mod(q.pull+1, 5)) }},
		{"wind", "g_wind", abs(q.wind), T("Wind", "风"), T("To the right, to the left, or none.", "往右吹、往左吹，或者不吹。"), m.gust},
		{"dive", "g_dive", 0, T("Jump in", "跳进去"), T("The arrows move him then.", "进去以后用方向键走。"), m.dive},
		{"frame", "g_frame", 0, T("Frame it", "裱起来"), T("A picture for the wall at home.", "做成一幅画，挂到家里。"), m.hang},
		{"flask", "g_flask", 0, T("Experiments", "做实验"), T("Thirty small tasks.", "三十个小题目。"), func() { m.keep(); g.Push(&trialList{m: m, at: max(m.nextTrial(0), 0)}); g.Sound("page") }},
		{"book", "j_diary", 0, T("Notebook", "观察笔记"), T("What he has found out.", "记着他发现的事。"), func() { g.Push(&findBook{m: m}); g.Sound("page") }},
		{"help", "j_book", 0, T("How it works", "怎么玩"), T("Five lines, no exam.", "五行字，不考试。"), func() {
			g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
		}},
		{"door", "g_door", 0, T("Enough", "不玩了"), T("The tank stays as it is.", "缸里的东西会留着。"), m.finish},
	}
	for i := range tool {
		k := &tool[i]
		hot, hit := m.slot(k.id, k.pic, k.frame, tankSideX+i%4*32, 256+i/4*30, 26, false)
		if k.id == "wind" && q.wind < 0 { // the other way round
			c.Rect(tankSideX+i%4*32+4, 256+i/4*30+20, 8, 2, px.Gold[4])
		}
		if hot {
			name, note = k.name.String(), k.note.String()
		}
		if hit {
			k.do()
			return
		}
	}
	px.Text12.Text(c, tankSideX+6, 197, name, px.Crab[2], -1)
	y := 212
	l := px.Text10.Wrap(note, 114)
	for _, r := range l[:min(len(l), 3)] {
		px.Text10.Text(c, tankSideX+6, y, r, cInk, -1)
		y += 11
	}
}

// gust: the next strength, and from the strongest to the other side.
func (m *tanking) gust() {
	next := map[int]int{0: 1, 1: 2, 2: 3, 3: -1, -1: -2, -2: -3, -3: 0}
	m.blow(next[m.q.wind])
}

// renew asks what should be in the new tank.
func (m *tanking) renew() {
	g := m.g
	var o []option
	icons := map[string]string{"empty": "paper", "hills": "sapling", "sea": "fish", "volcano": "coal", "night": "lantern"}
	for i := range tankScenes {
		s := &tankScenes[i]
		o = append(o, option{id: s.ID, icon: icons[s.ID], text: s.Name.String(), tip: s.Note.String(), do: func() {
			m.scene(i)
			g.Sound("splash")
		}})
	}
	o = append(o, option{id: "back", icon: "", text: pick("Leave it as it is", "还是不换了")})
	g.sheet("tankscene", pick("A new tank", "换一缸"), nil, o...)
}

// shelfTrial: a note with what is wanted, what he may use, and a few tools.
func (m *tanking) shelfTrial() {
	g, q, u := m.g, m.trial, &m.g.ui
	c := g.C
	const x = tankSideX
	px.Text10.Text(c, x+8, 20, pick("Experiment ", "实验 ")+num(m.no/6+1)+"-"+num(m.no%6+1), cDim, -1)
	px.Text12.Text(c, x+8, 32, q.Name.String(), px.Crab[2], -1)
	y := 50
	f, step := px.Text12, 15
	l := f.Wrap(q.Say.String(), 108)
	if len(l) > 4 || english {
		f, step = px.Text10, 12
		l = f.Wrap(q.Say.String(), 108)
	}
	for _, s := range l {
		f.Text(c, x+8, y, s, cInk, -1)
		y += step
	}
	y = 166 - len(q.Want)*13
	g.line(x+8, y-5, 108)
	for i := range q.Want {
		s := &q.Want[i]
		ink := cInk
		if m.okay[i] {
			ink = cDim
			for k, d := range [5]int{5, 7, 9, 5, 1} { // done
				c.Rect(x+8+k*2, y+d, 2, 4, px.Mint[1])
			}
		} else {
			g.box(x+8, y+1, 10, 10, cPaper)
		}
		px.Text10.Text(c, x+22, y, m.wishText(s), ink, -1)
		px.Text10.Right(c, x+118, y, m.short(i), ink)
		y += 13
	}
	// what there is
	y = 178
	for i, p := range q.Kit {
		hot, hit := u.Area("k"+num(i), x, y, 124, 28)
		u.own()
		if hit {
			m.mat = i
			g.Sound("ok")
		}
		fill := px.Wood[2]
		switch {
		case i == m.mat:
			fill = px.Gold[5]
		case hot:
			fill = px.Wood[3]
		}
		g.block(x, y, 124, 28, fill, 1)
		k := px.Get("g_" + stuff[p.m].ID)
		pic := k.At(g.T)
		bx, by, w, h := pic.Bounds()
		g.pic(pic, x+18-(bx-pic.AX)*2-w, y+14-(by-pic.AY)*2-h, 2, px.Opt{})
		ink, bar := px.Wood[8], px.Mint[2]
		if i == m.mat {
			ink, bar = cInk, px.Crab[3]
		}
		px.Text12.Text(c, x+36, y+3, stuff[p.m].Name.String(), ink, -1)
		px.Text10.Right(c, x+118, y+5, num(m.left[i]), ink)
		c.Rect(x+36, y+20, 82, 4, cEdge)
		c.Rect(x+36, y+20, 82*m.left[i]/p.n, 4, bar)
		y += 32
	}
	// how many stars it would be now
	n := m.rating()
	if m.over > 0 {
		n = m.stars
	}
	for i := range 3 {
		s := "j_star"
		if i >= n || m.over > 0 && m.over < 24+i*14 {
			s = "j_nostar"
		}
		k := 2
		if m.over >= 24+i*14 && m.over < 30+i*14 && i < n {
			k = 3
			if m.over == 24+i*14 {
				g.Sound("star")
			}
		}
		g.pic(px.Get(s).F[0], x+8+i*14, 304, k, px.Opt{})
	}
	s := pick("used ", "用了 ") + num(m.used)
	if q.Pull {
		s = pick("turns ", "转了 ") + num(m.used)
	}
	if m.over == 0 && n > 1 {
		s += "/" + num(q.Best[3-n])
	}
	px.Text10.Right(c, x+122, 298, s, px.Wood[7])
	for i, k := range [4]struct {
		id, pic string
		frame   int
		do      func()
	}{{"speed", "g_speed", m.speed, m.pace}, {"brush", "g_brush", m.brush, func() { m.brush = mod(m.brush+1, 4); g.Sound("tick") }},
		{"undo", "g_undo", 0, m.undo}, {"again", "g_again", 0, func() { m.open(m.no); g.Sound("page") }}} {
		if i == 1 && q.Wind && len(q.Kit) > 0 { // here the wind matters more
			k.id, k.pic, k.frame, k.do = "wind", "g_wind", abs(m.q.wind), m.gust
		}
		if _, hit := m.slot(k.id, k.pic, k.frame, x+i*32, 318, 26, false); hit {
			k.do()
			return
		}
	}
}

func (m *tanking) short(i int) string {
	s := &m.trial.Want[i]
	switch s.kind {
	case wishDry, wishSafe:
		return ""
	case wishMost:
		return num(m.have[i])
	}
	if m.held > 0 && m.trial.Hold > 90 && m.okay[i] && i == 0 {
		return num((m.trial.Hold-m.held+59)/60) + pick(" s", " 秒")
	}
	return m.amount(i)
}

// sides: arrows at the four sides of the tank turn the world.
func (m *tanking) sides() {
	g, u := m.g, &m.g.ui
	x0, y0, w, h := tankX*2, tankY*2, tankW*2, tankH*2
	for i, p := range [4][2]int{{x0 + w/2, y0 + h - 16}, {x0 + 16, y0 + h/2}, {x0 + w/2, y0 + 16}, {x0 + w - 16, y0 + h/2}} {
		over := u.on && g.In.in(p[0]-14, p[1]-14, 28, 28)
		u.point = u.point || over
		fill := nightInk
		if over {
			fill = px.Pal[px.Wood[3]] & 0xFFFFFF
		}
		g.C.Glaze(p[0]-14, p[1]-14, 28, 28, fill, 150)
		if i == m.q.pull {
			g.C.Rect(p[0]-14, p[1]+12, 28, 2, px.Gold[4])
		}
		g.pic(px.Get("g_pull").F[i], p[0], p[1], 2, px.Opt{})
		if over && g.In.MHit&1 != 0 {
			m.turn(i)
		}
	}
}

// keys tells what the keys do, in the strip above the tank.
func (m *tanking) keys() {
	g, c := m.g, m.g.C
	l := [][2]string{{g.keyName(KA), pick("pour", "倒")}, {g.keyName(KPrev) + " " + g.keyName(KNext), pick("choose", "换材料")}, {g.keyName(KTool), pick("size", "粗细")}, {g.keyName(KZ), pick("undo", "退一步")}, {g.keyName(KBag), pick("shelf", "去架子")}}
	if m.trial != nil && m.trial.Pull {
		l = [][2]string{{"↑↓←→", pick("turn the world", "转动世界")}, {g.keyName(KZ), pick("undo", "退一步")}}
	} else if m.body.in {
		l = [][2]string{{"← →", pick("walk", "走")}, {"↑", pick("jump", "跳")}, {g.keyName(KA), pick("throw", "撒")}, {g.keyName(KB), pick("dig", "挖")}, {g.keyName(KMap), pick("out", "出去")}}
	}
	wd := -14
	for _, q := range l {
		wd += capWidth(q[0]) + px.Text12.Width(q[1]) + 20
	}
	x := 14
	if m.him.X>>8 < 130 {
		x = 492 - wd
	}
	c.Glaze(x-6, 7, wd+12, 22, nightInk, 160)
	for _, q := range l {
		x += g.keyCap(x, 10, q[0], false) + 6
		px.Text12.Text(c, x, 11, q[1], px.Wood[8], -1)
		x += px.Text12.Width(q[1]) + 14
	}
}

// slip tells what he has just found out, above the tank and not over his head.
func (m *tanking) slip() {
	g, c := m.g, m.g.C
	q := &finds[m.news[0]]
	const wd = 340
	x := 8
	if m.him.X>>8 < 130 && !m.body.in {
		x = 156
	}
	y := 4 - (max(0, 10-m.newsT)+max(0, m.newsT-410))*6
	g.Panel(x, y, wd, 48)
	g.formula(q, x+8, y+10, true)
	px.Text10.Text(c, x+118, y+4, pick("Found out  ", "新发现  ")+num(g.W.findings())+"/"+num(len(finds)), px.Crab[2], -1)
	f := px.Text12
	l := f.Wrap(q.Say.String(), wd-126)
	if len(l) > 2 {
		f = px.Text10
		l = f.Wrap(q.Say.String(), wd-126)
	}
	for i, s := range l[:min(len(l), 3)] {
		f.Text(c, x+118, y+16+i*(14-3*b2i(f == px.Text10)), s, cInk, -1)
	}
}

// formula shows what was put together and what came of it; 100 pixels wide.
func (g *Game) formula(q *find, x, y int, known bool) {
	c := g.C
	at := [3]int{x + 12, x + 46, x + 88}
	if q.Of[1] == mtNone { // out of itself
		at[0] = x + 28
	}
	for i, k := range q.Of {
		if i == 1 && k == mtNone {
			continue
		}
		if !known {
			px.Text12.Center(c, at[i]-12, y+4, 24, "?", cLine)
			continue
		}
		g.grainPic(k, at[i], y+12)
	}
	if !known {
		return
	}
	if q.Of[1] != mtNone {
		c.Rect(x+26, y+11, 6, 2, cDim)
		c.Rect(x+28, y+9, 2, 6, cDim)
	}
	c.Rect(x+62, y+11, 8, 2, cDim)
	c.Rect(x+68, y+7, 2, 10, cDim)
	c.Rect(x+70, y+9, 2, 6, cDim)
	c.Rect(x+72, y+11, 2, 2, cDim)
}

var grainIcons = map[uint8]*px.Pic{}

// grainIcon is a small picture of a material, with its anchor in the middle.
func grainIcon(k uint8) *px.Pic {
	if p := grainIcons[k]; p != nil {
		return p
	}
	var p *px.Pic
	if s := "g_" + stuff[k].ID; px.Has(s) {
		p = cropped(px.Get(s).F[0])
	} else if k == mtHero {
		p = cropped(px.Get("g_dive").F[0])
	} else { // a handful of it
		p = px.NewPic(9, 9, 4, 4)
		l := stuff[k].Cols
		if k == mtFlower || k == mtConfetti {
			l = petalCols[:]
		}
		for y := range 9 {
			for x := range 9 {
				if (x-4)*(x-4)+(y-4)*(y-4) > 18 {
					continue
				}
				n := hash(x, y, int(k)) & 7
				if k != mtFlower && k != mtConfetti {
					n = b2i(n < 2 && len(l) > 1)
				}
				p.Set(x-4, y-4, l[n])
			}
		}
	}
	grainIcons[k] = p
	return p
}

// grainPic shows a material on paper, 22 pixels large.
func (g *Game) grainPic(k uint8, x, y int) {
	if k == mtNone {
		g.C.Rect(x-8, y-1, 16, 2, cLine)
		return
	}
	g.pic(grainIcon(k), x, y, 2, px.Opt{})
}

// ---- the experiments

type trialList struct {
	m     *tanking
	t, at int
}

// Over leaves the tank visible.
func (q *trialList) Over() {}

// Run shows what can be tried.
func (q *trialList) Run(g *Game, on bool) {
	q.t++
	m, w, c, u := q.m, g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(q.t*20, 140))
	const wd, ht = 480, 300
	x, y := (W-wd)/2, (H-ht)/2&^1
	n, stars := w.tried(-1)
	g.Window(x, y, wd, ht, pick("Experiments", "做实验")+"   "+num(n)+"/30   ★"+num(stars), 1)
	u.begin("trials", on)
	if q.t == 1 {
		u.Focus("o" + num(q.at))
	}
	taken := -1
	for r := range 5 {
		ry, free := y+32+r*42, w.trialOpen(r)
		done, _ := w.tried(r)
		ink, low := cInk, cDim
		if !free {
			ink, low = cLine, cLine
		}
		px.Text12.Text(c, x+18, ry+4, trialGroups[r].String(), ink, -1)
		px.Text10.Text(c, x+18, ry+20, num(done)+"/6", low, -1)
		if done == 6 {
			g.fit("u:"+trialPrizes[r], x+92, ry+4, 28, 28, 2, px.Opt{})
		}
		for i := range 6 {
			k, cx := r*6+i, x+140+i*54
			if !free {
				g.box(cx, ry, 46, 36, cSoft)
				if i == 0 {
					g.sprite("j_lock", cx+23, ry+18, px.Opt{})
				}
				continue
			}
			hot, hit := u.Area("o"+num(k), cx, ry, 46, 36)
			u.own()
			if hot {
				q.at = k
			}
			if hit {
				taken = k
			}
			got := w.Flags["trial:"+num(k)]
			fill := px.Wood[7]
			if got > 0 {
				fill = px.Gold[5]
			}
			g.box(cx, ry, 46, 36, fill)
			g.grainPic(trials[k].Want[0].m, cx+23, ry+15+3*b2i(got == 0))
			for s := range got {
				c.Rect(cx+23-got*4+s*8+1, ry+29, 6, 4, px.Orange[2])
			}
			if k == q.at {
				g.markBox([4]int{cx, ry, 46, 36})
			}
		}
	}
	o := trials[q.at]
	g.line(x+16, y+246, wd-32)
	px.Text12.Text(c, x+18, y+254, o.Name.String(), px.Crab[2], -1)
	f, step := px.Text12, 15
	l := f.Wrap(o.Say.String(), wd-250)
	if len(l) > 2 {
		f, step = px.Text10, 12
		l = f.Wrap(o.Say.String(), wd-250)
	}
	for i, s := range l {
		f.Text(c, x+140, y+254+i*step, s, cInk, -1)
	}
	if u.Key(KA, x+wd-92, y+268) && taken < 0 {
		taken = q.at
	}
	u.end()
	px.Text12.Text(c, x+wd-68, y+269, pick("Try it", "试试"), cInk, -1)
	switch {
	case taken >= 0 && q.t > 4:
		g.Pop()
		if _, ok := g.Top().(*front); ok {
			g.Pop()
			m.earned, m.bag, m.solved, m.found, m.before = 0, nil, 0, 0, w.Best["tank"]
		}
		m.open(taken)
		g.Sound("page")
	case on && (g.In.Press(KB) || g.In.Press(KMenu)):
		g.Pop()
		g.Sound("back")
	}
}

// ---- the notebook

type findBook struct {
	m        *tanking
	t, at, p int
}

// Over leaves the tank visible.
func (q *findBook) Over() {}

// Run shows a page of what he has found out.
func (q *findBook) Run(g *Game, on bool) {
	q.t++
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(q.t*20, 140))
	const wd, ht, cols, rows = 508, 304, 4, 6
	x, y := (W-wd)/2, (H-ht)/2&^1
	pages := (len(finds) + cols*rows - 1) / (cols * rows)
	g.Window(x, y, wd, ht, pick("Notebook", "观察笔记")+"   "+num(w.findings())+"/"+num(len(finds))+"      "+num(q.p+1)+" / "+num(pages), 1)
	turn := 0
	if on {
		turn = b2i(g.In.Press(KNext)) - b2i(g.In.Press(KPrev))
	}
	u.begin("finds"+num(q.p), on)
	for i := range cols * rows {
		k := q.p*cols*rows + i
		if k >= len(finds) {
			break
		}
		cx, cy := x+16+i%cols*120, y+30+i/cols*34
		hot, _ := u.Area("f"+num(k), cx, cy, 116, 30)
		u.own()
		known := w.Flags["find:"+num(k+1)] > 0
		if hot {
			q.at = k
		}
		fill := cPaper
		if k == q.at {
			fill = px.Wood[7]
		}
		g.box(cx, cy, 116, 30, fill)
		if !known {
			px.Text12.Center(c, cx, cy+8, 116, "?", cLine)
		} else {
			g.formula(&finds[k], cx+8, cy+3, true)
		}
		if k == q.at {
			g.markBox([4]int{cx, cy, 116, 30})
		}
	}
	g.line(x+16, y+238, wd-32)
	if o := &finds[q.at]; w.Flags["find:"+num(q.at+1)] > 0 {
		g.para(x+18, y+246, wd-150, o.Say.String(), cInk)
	} else {
		g.para(x+18, y+246, wd-150, pick("Not found out yet. It has to do with: ", "还没发现。和它有关：")+stuff[o.Of[0]].Name.String(), cDim)
	}
	if u.Key(KPrev, x+wd-112, y+262) {
		turn = -1
	}
	if u.Key(KNext, x+wd-90, y+262) {
		turn = 1
	}
	px.Text12.Text(c, x+wd-68, y+263, pick("Page", "翻页"), cInk, -1)
	u.end()
	if turn != 0 {
		q.p = mod(q.p+turn, pages)
		q.at = q.p * cols * rows
		g.Sound("page")
	}
	if on && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
}
