package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The mine as one sees it, the few instruments, and the way in and out.

func newMiner(g *Game) Screen {
	w := g.W
	m := w.newMining()
	m.g, m.a = g, g.newArena()
	m.a.r = NewRand(uint64(m.seed) + 99)
	o := w.Wear
	o.Hat = "hardhat"
	m.him = newPuppet(o)
	m.x, m.y, m.dir = 44<<8, (mHall-1)*mT<<8, 1
	m.ground = true
	m.count = map[string]int{}
	m.peak = m.y >> 8
	m.outfit()
	m.oil, m.hearts = m.oilMost, m.most
	m.tool = 0
	w.Daily["miner:was"] = w.Best["miner"]
	if w.Tools["pick"] == 0 {
		w.Tools["pick"] = 1
	}
	if w.day("mine:kit") == 1 {
		for _, q := range []Stack{{"ladder", 6, 0}, {"bomb", 1, 0}, {"rope", 1, 0}, {"lampoil", 1, 0}} {
			if n := q.N - w.count(q.ID); n > 0 {
				w.add(q.ID, n, 0)
			}
		}
	}
	for k := range 5 {
		for i, s := range [2]string{"_rock", "_wall"} {
			p := px.Get("q" + num(k) + s).F[0]
			for j := range 16 {
				m.tiles[k][i][j] = patch(p, j%4*mT, j/4*mT, mT, mT)
			}
		}
	}
	m.camera(true)
	if w.Flags["mine:first"] == 0 {
		w.Flags["mine:first"] = 1
		m.hint = 1
	}
	return m
}

// patch gives a part of a picture that shares its pixels.
func patch(p *px.Pic, x, y, w, h int) px.Pic {
	return px.Pic{W: w, H: h, Stride: p.Stride, P: p.P[y*p.Stride+x:]}
}

// outfit: what the mole has sold him.
func (m *mining) outfit() {
	t := m.w.Tools
	m.most = 3 + b2i(m.w.has("strong"))
	m.oilMost = [4]int{150, 200, 260, 330}[clamp(t["lamp"], 0, 3)] * 60
	m.room = [4]int{16, 24, 34, 46}[clamp(t["pack"], 0, 3)]
}

// Run is one sixtieth of a second.
func (m *mining) Run(g *Game, on bool) {
	w := m.w
	if g.W != w {
		return
	}
	m.a.T++
	if on {
		w.meanwhile()
		if m.hint == 1 {
			m.hint = 0
			g.sheet("mole", pick("The mole, foreman", "鼹鼠工头"), []string{pick("No helmet, no mine. Here, take this one. The lamp on it eats oil, so do not dream around.", "没头盔不许下矿。这顶给你。上面的灯要吃油，别在下面发呆。"),
				pick("Six ladders, a rope and a bomb are free every day. Everything else costs. I have children.", "每天白送六架梯子、一根绳子、一颗炸弹，别的要钱。我家有孩子。")}, option{id: "ok", icon: "tool:pick", text: pick("Down we go", "下去看看"), do: func() { m.open("help") }})
			on = false
		}
	}
	switch {
	case !on:
	case m.ride != nil:
		m.riding()
	case m.over > 0:
		m.step(mineHands{})
		if m.over > 170 {
			m.carriedUp()
		}
	default:
		in := g.In
		if in.Press(KB) || in.Press(KMenu) || in.any > 60*60 && !m.bot {
			m.open("pause")
		} else {
			h := m.hands(in)
			if m.bot {
				h = m.think()
			}
			m.step(h)
		}
	}
	m.outfit()
	m.camera(false)
	if g.Blind || g.skip {
		return
	}
	m.paint()
	m.instruments(on)
}

// Stow: the program is closed; what he has in his pack is not lost.
func (m *mining) Stow() {
	m.unload()
	m.keep()
}

func (m *mining) open(page string) {
	g, w := m.g, m.w
	switch page {
	case "pause":
		l := []option{{id: "on", icon: "tool:pick", text: pick("Go on digging", "接着挖")}, {id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() { m.open("help") }}}
		if m.level > 0 {
			note := pick("costs a third of the load", "收三分之一的石头")
			if m.load < 3 {
				note = pick("free, for once", "这次免费")
			}
			l = append(l, option{id: "mole", icon: "coin", text: pick("Call the mole", "喊鼹鼠来接"), note: note, do: func() {
				for i := range m.pack {
					m.pack[i].N -= m.pack[i].N / 3
				}
				m.moleTo(false)
			}})
		} else {
			l = append(l, option{id: "out", icon: "tool:lamp", text: pick("Out into the daylight", "出去晒太阳"), do: m.goOut})
		}
		g.sheet("mine", pick("A short rest", "歇口气"), nil, l...)
	case "help":
		g.sheet("help", pick("How it works", "怎么玩"), gameByID("miner").help(), option{id: "ok", icon: "tool:pick", text: pick("Understood", "明白了")})
	case "board":
		_, most, t := m.wish()
		now := w.Daily["mine:wish"]
		l := []string{pick("Wanted today: ", "今日愿望：") + t.String() + " " + pick("(", "（") + num(clamp(now, 0, most)) + "/" + num(most) + pick(")", "）")}
		if now < 0 {
			l = []string{pick("Wanted today: ", "今日愿望：") + t.String() + pick(". Done, thank you!", "。已经完成，谢谢！")}
		}
		if n := w.Best["miner"]; n > 0 {
			l = append(l, pick("Deepest so far: level ", "最深到过：第 ")+num(n)+pick(", ", " 层，")+mineLayers[mineLayer(n)].String())
		} else {
			l = append(l, pick("Deepest so far: here.", "最深到过：这儿。"))
		}
		l = append(l, One(NewRand(uint64(m.day)), []Tx{T("Somebody has scribbled: “DON'T dig straight down.” Below it: “Too late.”", "有人写着：“别往正下方挖。”下面一行：“晚了。”"), T("Lost: one spoon. It was a good spoon. — M.", "寻物：勺子一把，很好的勺子。——鼹鼠"),
			T("Boulders are not evil. They are only waiting.", "大石头不坏，它们只是在等。"), T("Water and lava do not get along. Use that.", "水和岩浆合不来，可以利用。"), T("Bats like lamps. It is nothing personal.", "蝙蝠喜欢灯，不是针对你。"), T("Whoever sings down there hears that he is not alone. It is only the echo. We think.", "在下面唱歌会听见有人和你一起唱。那是回声，我们觉得。")}).String())
		g.sheet("board", pick("Notices", "公告板"), l, option{id: "ok", icon: "book", text: pick("All right", "知道了")})
	case "lift":
		l := []option{}
		at := m.level
		add := func(n int, name string) {
			l = append(l, option{id: num(n), icon: "tool:lamp", text: name, off: n == at, do: func() { m.liftTo(n) }})
		}
		add(0, pick("The hall", "大厅"))
		for n := 5; n <= w.Flags["mine:guard"]; n += 5 {
			add(n, pick("Level ", "第 ")+num(n)+pick(": ", " 层："))
			l[len(l)-1].text += mineLayers[mineLayer(n)].String()
		}
		g.sheet("lift", pick("Where to?", "去几层？"), nil, l...)
	}
}

// goOut leaves the mine.
func (m *mining) goOut() {
	w, g := m.w, m.g
	m.unload()
	m.keep()
	i := gameByID("miner")
	bye := func() {
		if m.frag {
			m.frag = false
			w.fragment("mine")
		}
	}
	if m.deepest == 0 {
		g.quitGame(i)
		bye()
		return
	}
	word := ""
	if m.rescued {
		word = pick("The mole carried him up once. It says he snores.", "鼹鼠背他上来过一次，说他会打呼噜。")
	}
	w.stat("mined")
	w.reckon(i, m.deepest, 0, m.brought, word, func() {
		m.deepest, m.brought, m.rescued, m.trip = 0, nil, false, [3]int{}
		m.x, m.y = 60<<8, (mHall-1)*mT<<8
	})
	bye()
}

// unload puts everything from his pack into the bag.
func (m *mining) unload() {
	w := m.w
	n := 0
	for _, q := range m.pack {
		if q.N < 1 {
			continue
		}
		w.add(q.ID, q.N, 0)
		w.find(q.ID, 0)
		n += q.N
		k := len(m.brought)
		for i := range m.brought {
			if m.brought[i].ID == q.ID {
				k = i
			}
		}
		if k == len(m.brought) {
			m.brought = append(m.brought, Stack{ID: q.ID})
		}
		m.brought[k].N += q.N
		m.wished("bring:"+q.ID, q.N)
	}
	m.pack, m.load = nil, 0
	if n > 0 {
		m.a.sound("coin", m.x>>8)
		m.say("", 0, pick("+"+num(n)+" into the bag", "+"+num(n)+" 收进包里"))
		w.gain(n / 3)
	}
	if !m.rode && m.low > 0 {
		m.wished("walk", m.low)
	}
	m.rode, m.low = false, 0
}

// wished: something has been done that may be wanted today.
func (m *mining) wished(key string, n int) {
	w := m.w
	k, most, _ := m.wish()
	if k != key || w.Daily["mine:wish"] < 0 {
		return
	}
	switch key {
	case "deep":
		w.Daily["mine:wish"] = m.deepest
	case "walk":
		w.Daily["mine:wish"] = max(n, w.Daily["mine:wish"])
	default:
		w.Daily["mine:wish"] += n
	}
	if w.Daily["mine:wish"] >= most {
		w.Daily["mine:wish"] = -1
		w.earn(80)
		w.gain(12)
		w.add("lampoil", 1, 0)
		w.stat("wishes")
		m.a.sound("fanfare", m.x>>8)
		m.g.Toast("coin", pick("Today's wish is done: +80 and a can of oil", "今日愿望完成：+80，还有一罐灯油"))
	}
}

// carriedUp: the mole has found him.
func (m *mining) carriedUp() {
	for i := range m.pack {
		m.pack[i].N = (m.pack[i].N + 1) / 2
	}
	m.over, m.rescued = 0, true
	m.w.feel(0, -120, 0)
	m.moleTo(true)
}

// moleTo: the mole comes out of the floor, takes him on its head and digs home.
func (m *mining) moleTo(hurt bool) {
	for i := 0; i < 40 && !m.solidAt(m.x>>8, m.y>>8); i++ { // it needs a floor to come out of
		m.y += 256
	}
	x, y := 200, (mHall-1)*mT
	m.ride = &mineRide{n: clamp(170+abs(y-m.y>>8)/16, 200, 330), x0: m.x >> 8, y0: m.y >> 8, x1: x, y1: y, mole: true, hurt: hurt}
	m.guard, m.bombs, m.rode = nil, nil, true
	m.him.clip = nil
	m.a.quake = 16
	m.a.sound("rumble", m.x>>8)
}

const moleT = 54 // ticks for coming up, and for going down

// rise gives how much of the mole is out of the floor; less than nothing while it digs.
func (r *mineRide) rise() int {
	t := min(r.t, r.n-r.t)
	if t < 22 {
		return t * 40 / 22
	}
	return min(40, 40-(t-30)*3)
}

func (m *mining) onMole() {
	r, a := m.ride, m.a
	k := smooth(clamp(r.t-moleT, 0, r.n-2*moleT) * 256 / (r.n - 2*moleT))
	m.x, m.y = lerp(r.x0<<8, r.x1<<8, k), lerp(r.y0<<8, r.y1<<8, k)
	q := &m.him
	up := r.rise()
	q.X, q.Dir = m.x, Front
	if r.t < 22 || r.n-r.t < 22 { // it comes up under him, or goes down again
		q.Y = m.y - max(up-4, 0)<<8
	} else { // on its head, also when that is below the floor
		q.Y = m.y - (up-4)<<8
	}
	clip := "sit"
	if r.hurt && r.t < r.n-60 {
		clip = "dizzy"
	}
	q.act(a, clip, 0)
	dust := mineDust[mineLayer(max(1, levelAt(fdiv(m.y>>8, mT))))]
	if r.t > moleT && r.t < r.n-moleT {
		a.quake = max(a.quake, 2)
		if r.t%3 == 0 {
			a.burst(m.x>>8, m.y>>8-4, 5, 500, dust, 2, false)
		}
	} else if up > 0 && up < 38 {
		a.burst(m.x>>8+a.r.In(-20, 20), m.y>>8-2, 2, 380, dust, 2, false)
	}
	if r.t%11 == 0 && (r.t > moleT-14 || up < 38) {
		a.sound("dig", m.x>>8)
	}
}

func (m *mining) paintMole() {
	a, r := m.a, m.ride
	if r.t > moleT && r.t < r.n-moleT {
		a.lamp(m.x>>8, m.y>>8-6, 60, px.RGB(255, 214, 150), 170)
		return
	}
	up, x, y := r.rise(), m.x>>8, m.y>>8
	old := a.C.Y1
	a.C.Y1 = clamp(y-a.Y, 0, ViewH)
	if up > 0 {
		a.frame("q_bigmole", m.t/16%2, x, y+40-up, px.Opt{})
		a.lamp(x, y-up+6, 80, px.RGB(255, 226, 176), 220)
	}
	m.him.show(a, px.Opt{})
	a.C.Y1 = old
	if up < 36 {
		for j := range 9 { // the earth it has thrown up
			h := 4 - abs(j-4)*2/3
			a.rect(x-22+j*5, y-h, 5, h+1, px.Earth[3])
			a.rect(x-22+j*5, y-h, 5, 1, px.Earth[4])
		}
	}
}

// ---- the lift

// station is where one steps out of the lift.
func (m *mining) station(l int) (x, y int) {
	if l == 0 {
		return mLiftX, (mHall - 1) * mT
	}
	return mLiftX, (levelTop(l) + 8) * mT
}

func (m *mining) liftTo(l int) {
	x, y := m.station(l)
	m.ride = &mineRide{n: clamp(70+abs(y-m.y>>8)/12, 90, 190), x0: m.x >> 8, y0: m.y >> 8, x1: x, y1: y}
	m.a.sound("door", m.x>>8)
	m.guard = nil
	m.bombs = nil
	if l > 0 || m.level > 0 {
		m.rode = true
	}
}

func (m *mining) riding() {
	r := m.ride
	if r.t++; r.mole {
		m.onMole()
	} else {
		k := smooth(r.t * 256 / r.n)
		m.x, m.y = lerp(r.x0<<8, r.x1<<8, k), lerp(r.y0<<8, r.y1<<8, k)
		m.him.X, m.him.Y, m.him.Dir = m.x, m.y, Front
		m.him.act(m.a, "idle", 0)
		if r.t%16 == 0 {
			m.a.sound("tick", m.x>>8)
		}
	}
	m.a.moveBits(nil)
	if r.t < r.n {
		return
	}
	m.ride = nil
	m.vx, m.vy, m.ground, m.onLadder, m.peak, m.safe = 0, 0, true, false, m.y>>8, 60
	m.where()
	if !r.mole {
		m.a.sound("bell", m.x>>8)
	} else if r.hurt {
		m.g.sheet("rescue", pick("The mole", "鼹鼠"), []string{pick("You were lying about. I took you up, and half of the stones. The other half was too heavy for you anyway.", "你躺在路中间。我把你背上来了，石头收一半。反正另一半你也背不动。")}, option{id: "ok", icon: "coin", text: pick("Thank you", "谢谢")})
	}
}

// ---- the picture

func (m *mining) camera(now bool) {
	x, y := m.x+m.dir*22<<8, m.y-16<<8
	if m.guard != nil && m.guard.done < 200 {
		q := m.guard
		x, y = (15*mT<<8+m.x)/2, (q.floor-44)<<8
	} else if m.ride != nil {
		x, y = m.x, m.y-20<<8
	} else if m.vy > 500 {
		y += 30 << 8
	}
	x = clamp(x, (ViewW/2-6)<<8, (mW*mT-ViewW/2+6)<<8)
	y = clamp(y, (ViewH/2)<<8, (mH*mT-ViewH/2)<<8)
	if now {
		m.in, m.out = x, y
	} else {
		m.in += (x - m.in) / 14
		m.out += (y - m.out) / (9 - 5*b2i(m.ride != nil || m.vy > 500))
	}
	m.camX, m.camY = m.in>>8, m.out>>8
	m.a.X, m.a.Y = m.camX-ViewW/2, m.camY-ViewH/2
}

var mineAir = [6][3]int{{50, 42, 60}, {44, 46, 66}, {38, 54, 86}, {66, 40, 42}, {40, 52, 72}, {74, 64, 84}}

func (m *mining) paint() {
	a := m.a
	lv := levelAt(fdiv(m.camY, mT))
	amb := mineAir[mineLayer(max(1, lv))]
	if lv == 0 {
		amb = mineAir[5]
	}
	if m.guard != nil {
		for i := range amb {
			amb[i] += 26
		}
	}
	if q := m.oilMost / 4; m.oil < q && lv > 0 { // the dark comes nearer
		for i := range amb {
			amb[i] = amb[i] * (90 + 166*m.oil/q) >> 8
		}
	}
	a.open(amb)
	c := a.C
	c.Fill(px.Pal[px.Ink[0]] & 0xFFFFFF)
	x0, y0 := fdiv(a.X, mT), fdiv(a.Y, mT)
	x1, y1 := x0+ViewW/mT+2, y0+ViewH/mT+2
	// what lies behind
	for y := y0; y <= y1; y++ {
		k := mineLayer(max(1, levelAt(y)))
		for x := x0; x <= x1; x++ {
			q := m.at(x, y)
			if q.hard() && q.kind != mGate {
				continue
			}
			a.pic(&m.tiles[k][1][mod(y, 4)*4+mod(x, 4)], x*mT, y*mT, px.Opt{})
		}
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if q := m.at(x, y); q.climb == 1 {
				a.frame("q_ladder", 0, x*mT+8, (y+1)*mT, px.Opt{})
			} else if q.climb == 2 {
				a.frame("q_rope", 0, x*mT+8, (y+1)*mT, px.Opt{})
			}
		}
	}
	for _, t := range m.things {
		if t.Name == "" || t.Use == "gone" || t.X < a.X-50 || t.X > a.X+ViewW+50 || t.Y < a.Y-20 || t.Y > a.Y+ViewH+60 {
			continue
		}
		m.paintThing(t)
	}
	if m.guard != nil {
		m.guard.paint(m)
	}
	for _, f := range m.foes {
		m.paintFoe(f)
	}
	for _, q := range m.loot {
		if p, mp := picOf(q.id); p != nil {
			s := *p
			s.AX, s.AY = s.W/2, s.H/2
			a.pic(&s, q.x>>8, q.y>>8-4, px.Opt{Map: mp})
		}
	}
	for _, b := range m.bombs {
		a.frame("q_bomb", b.t/6, b.x>>8, b.y>>8, px.Opt{})
		a.lamp(b.x>>8+2, b.y>>8-9, 36, px.RGB(255, 170, 70), 180+b.t%12*8)
	}
	// the rock
	for y := y0; y <= y1; y++ {
		k := mineLayer(max(1, levelAt(y)))
		for x := x0; x <= x1; x++ {
			m.paintCell(x, y, k)
		}
	}
	if m.ride != nil && m.ride.mole {
		m.paintMole()
	} else if m.ride != nil {
		m.paintRide(y0*mT, y1*mT+mT)
	} else if m.safe&4 == 0 || m.over > 0 { // his helmet does not fit under every roof, so he comes after the rock
		m.him.show(a, px.Opt{})
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if q := m.at(x, y); q.wet > 0 {
				m.paintWet(x, y, q)
			}
			if q := m.at(x, y); q.gas > 1 { // slow clouds that belong to no cell
				for j := range 2 {
					h := hash(x*3+j, y, 41)
					gx := x*mT + h%mT + px.Sin(m.t*(3+h>>4&3)/8+h)*9>>14
					gy := y*mT + h>>4%mT + px.Cos(m.t*(2+h>>6&3)/8+h>>3)*6>>14
					n, r := int(q.gas), 16+h>>8%18
					a.after = append(a.after, func() { a.S.Puff((gx-a.X)*2, (gy-a.Y)*2, r, px.RGB(126, 170, 76), 9*n, 9999, false) })
				}
			}
		}
	}
	// how the light goes: rock holds it back
	for y := y0 - 1; y <= y1+1; y++ {
		for x := x0 - 1; x <= x1+1; x++ {
			if m.at(x, y).hard() && !(m.ride != nil && !m.ride.mole && x > 5 && x < 9) {
				a.Q.Block(x*mT-a.X, y*mT-a.Y, mT, mT, 206)
			}
		}
	}
	m.shine()
	m.glints(x0, y0, x1, y1)
	a.close(200)
}

func (m *mining) shine() {
	a, x, y := m.a, m.x>>8, m.y>>8
	far := m.lampFar()
	fl := a.flicker(3, 10)
	if m.oil == 0 && m.level > 0 {
		a.lamp(x, y-8, 34, px.RGB(255, 150, 90), 110+fl)
		return
	}
	if m.over > 0 {
		far = far * 2 / 3
	}
	warm := px.RGB(255, 226, 176)
	a.lamp(x+m.dir*4, y-13, far, warm, 280+fl)
	if m.over == 0 && m.ride == nil { // it shines ahead
		a.lamp(x+m.dir*26, y-10, far*3/4, warm, 150+fl)
	}
	a.lamp(x, y-10, 24, px.RGB(255, 240, 220), 70)
}

func (m *mining) paintThing(t *mineThing) {
	a := m.a
	s := px.Get(t.Name)
	i := 0
	switch t.Use {
	case "chest":
		i = b2i(t.Open)
	case "shroom", "bones":
		i = t.Data
	case "shop":
		i = m.t / 40
	case "lift":
		if m.w.Flags["mine:guard"] >= max(5, t.Data) {
			i = 1
		}
	case "ice":
		x := t.X
		if t.t > 0 && t.t < 26 {
			x += m.t/2%2*2 - 1
		}
		a.pic(s.F[0], x, t.Y, px.Opt{})
		return
	}
	y := t.Y
	if t.Hangs { // from the roof, on a short chain
		a.rect(t.X, t.Y-s.F[0].H-6, 1, 7, px.Grey[3])
	}
	a.pic(s.F[mod(i, len(s.F))], t.X, y, px.Opt{})
	if t.Use == "lift" && i == 0 {
		return
	}
	if t.Use != "cart" || !t.Open {
		a.lights(s, t.X, y, 256)
	}
	if t.Use == "cart" && !t.Open {
		k := [5]uint8{px.Orange[2], px.Brick[3], px.Sea[5], px.Gold[4], px.Purple[4]}[mineLayer(max(1, levelAt(t.Y/mT-1)))]
		for i := range 5 {
			a.rect(t.X-7+i*3, t.Y-11-i%2, 3, 2, k)
		}
	}
}

func (m *mining) paintFoe(f *foe) {
	a := m.a
	x, y := f.x>>8, f.y>>8
	if x < a.X-20 || x > a.X+ViewW+20 || y < a.Y-20 || y > a.Y+ViewH+40 {
		return
	}
	o := px.Opt{Flip: f.dir > 0}
	if f.flash > 6 {
		o.Tint, o.TintA = px.RGB(255, 255, 255), 200
	}
	switch f.kind {
	case "bat":
		if f.st == 0 {
			o.Upside = true
			a.frame("a_bat", 1, x, y-4, o)
			break
		}
		a.frame("a_bat", f.t/6, x, y, o)
	case "golem":
		i := 0
		switch f.st {
		case 1:
			i = b2i(f.t > 16)
			x += b2i(f.t < 16) * (f.t/2%2*2 - 1)
		case 2:
			i = 2 + f.t/9%2
		case 3:
			i = 4 * b2i(f.t < 30)
			if f.t >= 30 {
				i = 1
			}
		}
		a.frame("q_golem", i, x, y, o)
		if f.st > 0 {
			a.lamp(x, y-9, 20, px.RGB(255, 190, 90), 90)
		}
	case "bug":
		p := px.Get("a_bug").F[f.t/8%2]
		q := *p
		q.AY = q.H
		o.Flip = f.dir < 0
		a.pic(&q, x, y, o)
		a.lamp(x, y-5, 26, px.RGB(90, 230, 255), 90)
	case "boulder":
		a.frame("q_boulder", 0, x, y, o)
	}
}

func (m *mining) paintCell(x, y, k int) {
	a := m.a
	c := m.at(x, y)
	if !c.hard() {
		return
	}
	X, Y := x*mT, y*mT
	switch c.kind {
	case mRock:
		a.pic(&m.tiles[k][0][mod(y, 4)*4+mod(x, 4)], X, Y, px.Opt{})
	case mHard:
		a.pic(&m.tiles[k][0][mod(y, 4)*4+mod(x, 4)], X, Y, px.Opt{})
		a.frame("q_hard", hash(x, y, 5)&1, X, Y, px.Opt{})
	case mPlate:
		if x < 0 || x >= mW || y < 0 { // the mountain goes on
			a.pic(&m.tiles[k][0][mod(y, 4)*4+mod(x, 4)], X, Y, px.Opt{})
			return
		}
		a.frame("q_plate", 0, X, Y, px.Opt{})
		return
	case mBoulder:
		dx := 0
		if c.wob > 0 {
			dx = m.t/2%2*2 - 1
		}
		a.pic(&m.tiles[k][1][mod(y, 4)*4+mod(x, 4)], X, Y, px.Opt{})
		a.frame("q_boulder", 0, X+8+dx, Y+mT, px.Opt{})
		return
	case mGate:
		if m.at(x-1, y).kind != mGate {
			a.frame("q_gate", 0, X+16, Y+mT, px.Opt{})
		}
		return
	}
	if c.ore >= 200 {
		a.frame("q_fossil", int(c.ore)-200, X+8, Y+14, px.Opt{})
	} else if c.ore > 0 {
		a.frame("q_ore_"+mineOres[c.ore-1].ID+num(hash(x, y, 9)&1), 0, X, Y, px.Opt{})
	}
	// open sides are rounded off
	open := func(i, j int) bool { q := m.at(i, j); return !q.hard() || q.kind == mBoulder }
	crust := func(name string) *px.Pic { return px.Get("q" + num(k) + name).F[0] }
	along := func(p *px.Pic, y int) { // 16 pixels of a crust; its anchor is the edge of the rock
		a.pic(&px.Pic{W: mT, H: p.H, AY: p.AY, Stride: p.Stride, P: p.P[mod(x, 4)*mT:]}, X, y, px.Opt{})
	}
	upright := func(x int, flip bool) {
		p := crust("_left")
		a.pic(&px.Pic{W: p.W, H: mT, AX: p.AX, Stride: p.Stride, P: p.P[mod(y+b2i(flip), 4)*mT*p.Stride:]}, x, Y, px.Opt{Flip: flip})
	}
	if open(x, y+1) {
		along(crust("_bot"), Y+mT-1)
	}
	if open(x-1, y) {
		upright(X, false)
	}
	if open(x+1, y) {
		upright(X+mT-1, true)
	}
	if open(x, y-1) {
		along(crust("_top"), Y)
	}
	if n := int(c.hurt) * 3 / int(m.tough(c, y)); c.hurt > 0 {
		a.frame("q_crack"+num(clamp(n, 0, 2)), 0, X, Y, px.Opt{})
	}
}

func (m *mining) paintWet(x, y int, c *lump) {
	a := m.a
	h := int(c.wet) * 2
	X, Y := x*mT, y*mT+mT-h
	top := m.at(x, y-1).wet == 0
	if c.hot { // slow and thick, with a darker skin that drifts on it; only its edge glows
		for i := range mT / 4 {
			d := 0
			if top {
				d = (px.Sin(m.t+(X+i*4)*5) + 16384) >> 14
			}
			a.C.Box(X+i*4-a.X, Y-d-a.Y, 4, h+d, px.Pal[px.Red[4]]&0xFFFFFF|254<<24)
			for j := 0; j < h; j += 4 {
				if n := noise(X+i*4-m.t/9, Y+j, 13, 5); n > 150 {
					a.C.Box(X+i*4-a.X, Y+j-a.Y, 4, 4, px.Pal[px.Red[3]]&0xFFFFFF|254<<24)
				} else if n < 84 {
					a.C.Box(X+i*4-a.X, Y+j-a.Y, 4, 4, px.Pal[px.Orange[3]]&0xFFFFFF|254<<24)
				}
			}
			if top {
				a.rect(X+i*4, Y-d, 4, 1, px.Glow[2])
				a.rect(X+i*4, Y-d+1, 4, 1, px.Glow[1])
			}
		}
		if top && (x+y)&1 == 0 {
			a.lamp(X+8, Y-3, 62, px.RGB(255, 110, 40), 130+a.flicker(x, 26))
			if m.t%40 == x*7%40 && a.r.P(50) {
				a.spit(X+a.r.N(mT), Y, a.r.In(-30, 30), -a.r.In(150, 380), 9, 50, px.Glow[2], px.Glow[1], 1, true)
			}
		}
		return
	}
	for i := range mT / 2 {
		d := 0
		if top {
			d = (px.Sin(m.t*2+(X+i*2)*6) + px.Sin(m.t*3-(X+i*2)*3) + 32768) >> 15
		}
		a.glaze(X+i*2, Y-d, 2, h+d, px.Pal[px.Water[2]]&0xFFFFFF, 150)
		if top {
			a.glaze(X+i*2, Y-d, 2, 1, px.Pal[px.Water[5]]&0xFFFFFF, 220)
		}
	}
}

// paintRide: the lift in its shaft; the rock goes by behind it.
func (m *mining) paintRide(y0, y1 int) {
	a, r, x, y := m.a, m.ride, m.x>>8, m.y>>8
	top, end := min(r.y0, r.y1)-46, max(r.y0, r.y1)
	y0, y1 = max(y0, top), min(y1, end)
	a.rect(x-17, y0, 34, y1-y0, px.Ink[0])
	for q := y0 - mod(y0, 12); q < y1; q += 12 { // sleepers
		if q >= y0 {
			a.rect(x-17, q, 34, 1, px.Ink[1])
		}
	}
	for _, d := range [2]int{-15, 14} {
		a.rect(x+d, y0, 1, y1-y0, px.Grey[3])
	}
	a.rect(x-1, y0, 1, y-44-y0, px.Grey[4])
	a.frame("q_lift", 0, x, y+1, px.Opt{})
	a.lights(px.Get("q_lift"), x, y+1, 256)
	m.him.show(a, px.Opt{})
	for d := -10; d <= 10; d += 5 { // the bars before him
		a.rect(x+d, y-30, 1, 28, px.Grey[4])
	}
	if r.t%5 == 0 {
		a.spit(x-15+30*a.r.N(2), y-a.r.N(40), a.r.In(-40, 40), a.r.In(-60, 60), 8, 22, px.Glow[2], px.Glow[1], 1, true)
	}
}

// glints: what is worth something sparkles in the dark now and then.
func (m *mining) glints(x0, y0, x1, y1 int) {
	a := m.a
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := m.at(x, y)
			if c.ore == 0 || c.ore >= 200 {
				continue
			}
			h := hash(x, y, 77)
			t := (m.t + h) % (260 + h%200)
			if t > 26 {
				continue
			}
			o := mineOres[c.ore-1]
			X, Y := (x*mT+4+h%8-a.X)*2, (y*mT+4+h/8%8-a.Y)*2
			n := 26 - abs(t*2-26)
			if !o.Gem {
				n /= 2
			}
			col := px.RGB(255, 240, 200)
			a.after = append(a.after, func() {
				a.S.Spark(X, Y, 2, 2, col, n*9, 60, 9999)
				if n > 12 {
					a.S.Spark(X-2, Y, 6, 2, col, n*4, 30, 9999)
					a.S.Spark(X, Y-2, 2, 6, col, n*4, 30, 9999)
				}
			})
		}
	}
}

func (q *guardian) paint(m *mining) {
	a := m.a
	x, y := q.x>>8, q.y>>8
	o := px.Opt{Flip: q.dir > 0}
	if q.flash > 5 {
		o.Tint, o.TintA = px.RGB(255, 255, 255), 190
	}
	if q.tired > 0 {
		x += b2i(q.tired < 40) * (m.t/2%2*2 - 1)
	}
	old := a.C.Y1
	i := 0
	switch q.kind {
	case 0:
		switch {
		case q.done > 0:
			i = m.t / 30 % 2
		case q.tired > 0:
			i = 3
		case q.st == 3 && q.t%34 > 12 && q.t%34 < 28 && q.t < 34*(2+q.round):
			i = 2
		default:
			i = m.t / 16 % 2
		}
		a.C.Y1 = clamp(q.floor-a.Y, 0, ViewH)
		if q.st != 1 {
			a.frame("q_bigmole", i, x, y, o)
			a.lamp(x, y-36, 60, px.RGB(255, 226, 176), 130)
		} else { // the floor bulges above him
			a.C.Y1 = old
			for j := range 9 {
				h := 5 - abs(j-4)
				a.rect(x-18+j*4, q.floor-h, 4, h+1, px.Earth[3])
				a.rect(x-18+j*4, q.floor-h, 4, 1, px.Earth[4])
			}
		}
	case 1:
		switch {
		case q.done > 0:
			i = 0
		case q.tired > 0:
			i = 3
		case q.st == 2 && q.t > 24:
			i = 2
		case q.st == 1:
			i = q.t / 11 % 2
		}
		a.frame("q_icegolem", i, x, y, o)
		a.lamp(x, y-36, 70, px.RGB(120, 220, 255), 150)
	case 2:
		for j := range 3 {
			a.rect(q.holeX(j)-15, q.floor-2, 30, 3, px.Ink[0])
			a.rect(q.holeX(j)-17, q.floor-3, 5, 3, px.Brick[2])
			a.rect(q.holeX(j)+12, q.floor-3, 5, 3, px.Brick[2])
		}
		a.C.Y1 = clamp(q.floor-a.Y, 0, ViewH)
		if q.st == 4 { // it hangs over the edge
			for j := range 3 {
				a.frame("q_wormring", 0, x-q.dir*(8+j*11), y-2+j*7, o)
			}
		} else {
			for j := 3; j > 0; j-- {
				a.frame("q_wormring", 0, x+px.Sin(m.t*3+j*40)*2>>14, y+j*12-2, o)
			}
		}
		if q.tired > 0 {
			i = 2
		} else if q.st == 3 && q.t%(40-6*q.round) > 8 || q.done > 0 && q.wordsT > 0 {
			i = 1
		}
		a.frame("q_worm", i, x, y, o)
		if q.st != 1 {
			a.lamp(x, y-14, 90, px.RGB(255, 130, 50), 190+a.flicker(5, 30))
		} else {
			a.lamp(x, q.floor-4, 50, px.RGB(255, 100, 40), min(q.t*4, 200))
		}
	case 3:
		o.Flip = false
		if q.done > 0 {
			i = 0
		} else if q.rest > 0 && q.round > 0 {
			i = 2
		} else if q.inStep() && q.rest == 0 {
			i = 1
		}
		a.frame("q_clock", i, x, y, o)
		cx, cy := x, y-27
		b := 90
		if i == 1 {
			b = 230
		}
		a.lamp(cx, cy, 80, px.RGB(190, 200, 255), b)
		h1, h2 := m.t/3, m.t/36
		if q.done == 0 && q.rest == 0 {
			h1, h2 = q.hand>>4-64, -64-q.hand>>4
		}
		for k, h := range [2]int{h1, h2} {
			for r := 0; r < 13-2*k; r++ {
				a.rect(cx+px.Cos(h)*r>>14, cy+px.Sin(h)*r>>14, 2, 2, px.Ink[1])
			}
		}
		if q.done == 0 && q.rest == 0 && q.hand > 0 { // hands of light
			for _, h := range [2]int{h1, h2} {
				for r := 20; r < 180; r += 7 {
					X, Y := cx+px.Cos(h)*r>>14, cy+px.Sin(h)*r>>14
					if Y >= q.floor {
						break
					}
					a.lamp(X, Y, 22, px.RGB(170, 190, 255), 70)
				}
				a.after = append(a.after, func() {
					for r := 40; r < 360; r += 2 {
						X, Y := (cx-a.X)*2+px.Cos(h)*r>>14, (cy-a.Y)*2+px.Sin(h)*r>>14
						if Y >= (q.floor-a.Y)*2 {
							break
						}
						a.S.Spark(X-2, Y-2, 5, 5, px.RGB(190, 206, 255), 70, 20, 9999)
						a.S.Spark(X-1, Y-1, 2, 2, px.RGB(250, 250, 255), 230, 60, 9999)
					}
				})
			}
		}
	}
	a.C.Y1 = old
	for _, s := range q.shots {
		if s.t < 0 {
			continue
		}
		sx, sy := s.x>>8, s.y>>8
		switch s.kind {
		case 0:
			a.rect(sx-3, sy-3, 6, 6, px.Stone[3])
			a.rect(sx-2, sy-3, 3, 2, px.Stone[4])
		case 1:
			a.frame("q_stalactite", 0, sx, sy-5, px.Opt{})
		case 2:
			a.lamp(sx, sy, 34, px.RGB(255, 130, 50), 170)
			a.after = append(a.after, func() {
				a.S.Spark((sx-a.X)*2-4, (sy-a.Y)*2-4, 8, 8, px.Pal[px.Glow[1]]&0xFFFFFF, 256, 60, 9999)
				a.S.Spark((sx-a.X)*2-2, (sy-a.Y)*2-2, 4, 4, px.Pal[px.Glow[2]]&0xFFFFFF, 256, 60, 9999)
			})
		}
	}
	for _, s := range q.waves {
		k := px.Stone[4]
		if q.kind == 1 {
			k = px.Blue[7]
		} else if q.kind == 3 {
			k = px.Glow[5]
		}
		h := 9 + px.Sin(s.t*20)*2>>14
		a.rect(s.x-3, q.floor-h, 3, h, k)
		a.rect(s.x, q.floor-h+3, 3, h-3, k)
		a.rect(s.x+s.dir*4-1, q.floor-h/2, 3, h/2, k)
		a.lamp(s.x, q.floor-6, 28, px.RGB(150, 210, 255), 110)
	}
	if q.wordsT > 0 {
		top := y - [4]int{44, 52, 34, 52}[q.kind]
		m.words2 = func(g *Game) {
			wx, wy := a.screen(x, top)
			g.bubble(wx, wy, q.words, q.wordsT)
		}
	}
	if q.tired > 0 && q.kind != 3 { // stars go round the head
		for j := range 3 {
			t := m.t*4 + j*85
			a.rect(x+px.Cos(t)*14>>14, y-[4]int{42, 48, 30, 0}[q.kind]+px.Sin(t)*3>>14, 2, 2, px.Glow[2])
		}
	}
}

// ---- the instruments

func (m *mining) instruments(on bool) {
	g, w := m.g, m.w
	c := g.C
	if f := m.words2; f != nil {
		m.words2 = nil
		f(g)
	}
	for _, q := range m.words {
		x, y := m.a.screen(q.x, q.y)
		y -= min(q.t, 24)
		s := q.text
		if q.id != "" {
			s = "+" + num(q.n)
			g.fit(q.id, x-22, y-3, 20, 20, 1, px.Opt{})
		} else {
			x -= px.Text12.Width(s)/2 + 4
		}
		px.Text12.Outlined(c, x+4, y, s, px.Grey[7], cEdge)
	}
	g.toastY = 40
	if m.ride != nil && m.ride.mole {
		return
	}
	if m.ride != nil { // the floors go by
		x, y := m.a.screen(m.x>>8+26, m.y>>8-30)
		s := pick("The hall", "大厅")
		if l := levelAt(fdiv(m.y>>8-8, mT)); l > 0 {
			s = gameByID("miner").Unit(l)
		}
		px.Text12.Big(c, x+2, y+2, s, cEdge)
		px.Text12.Big(c, x, y, s, px.Wood[8])
		return
	}
	if g.Set.Hud == hudNone && m.hearts > 1 && m.oil > m.oilMost/4 {
		return
	}
	// lamp, hearts, pack
	if m.level > 0 || g.Set.Hud == hudFull {
		x, y := 12, 10
		g.sprite("t_lamp", x+4, y+2, px.Opt{})
		k, low := px.Gold[4], px.Gold[3]
		if m.oil < m.oilMost/4 && m.t/16%2 == 0 {
			k, low = px.Red[4], px.Red[3]
		}
		g.C.Rect(x+14, y+2, 66, 10, cEdge)
		g.pill(x+16, y+4, 62, 6, m.oil*1000/m.oilMost, k, low)
		x += 90
		for i := range m.most {
			s := "j_heart"
			if i >= m.hearts {
				s = "j_noheart"
			}
			d := 0
			if m.hearts == 1 && i == 0 {
				d = m.t / 10 % 2 * 2
			}
			g.sprite(s, x+i*13+5, y+7-d, px.Opt{})
		}
		x += m.most*13 + 8
		col := px.Grey[7]
		if m.load >= m.room {
			col = px.Red[5]
		}
		g.iconAt("stone", x+6, y+7, 1, px.Opt{})
		px.Text12.Outlined(c, x+16, y, num(m.load)+"/"+num(m.room), col, cEdge)
		x += 24 + px.Text12.Width("00/00")
		px.Text12.Outlined(c, x, y, gameByID("miner").Unit(m.level), px.Wood[7], cEdge)
	}
	if q := m.guard; q != nil && q.st > 0 && q.done == 0 && q.wordsT == 0 { // over its head: how much patience it has left
		x, y := m.a.screen(q.x>>8, min(q.y>>8, q.floor)-[4]int{46, 54, 36, 54}[q.kind])
		for i := range 3 {
			s := "j_heart"
			if i < q.round {
				s = "j_noheart"
			}
			g.sprite(s, x-14+i*14, y, px.Opt{Map: guardMap})
		}
		if q.tired > 0 || q.kind == 3 {
			g.C.Rect(x-24, y+4, 48, 8, cEdge)
			g.pill(x-22, y+6, 44, 4, q.hp*1000/q.most, px.Sea[4], px.Sea[3])
		}
	}
	if m.signT > 0 {
		m.card()
	}
	if m.full > 0 && m.full%60 > 12 {
		x, y := m.a.screen(m.x>>8, m.y>>8-34)
		s := pick("The pack is full", "背包满了")
		px.Text12.Outlined(c, x-px.Text12.Width(s)/2, y, s, px.Gold[5], cEdge)
	}
	if m.beltT > 0 || g.Set.Hud == hudFull {
		m.belt()
	}
	if !on || m.over > 0 {
		return
	}
	if t := m.near; t != nil {
		x, y := m.a.screen(t.X, t.Y-30-16*b2i(t.Use == "lift" || t.Use == "shop"))
		g.prompt(x, y, g.keyName(KA), mineUses[t.Use].String())
	} else if q := m.guard; q != nil && q.kind == 3 && q.near(m) && w.Best["miner"] < 25 {
		x, y := m.a.screen(q.x>>8, q.y>>8-60)
		g.prompt(x, y, g.keyName(KTool), pick("Strike on the beat", "踩着点敲"))
	} else if m.level == 0 && m.t < 900 && m.deepest == 0 && w.Best["miner"] < 3 {
		x, y := m.a.screen(22*mT+8, (mHall-2)*mT-12)
		g.prompt(x, y, "↓", pick("The way down", "从这里下去"))
	}
}

var guardMap = px.Swap(px.Red, px.Sea, px.Pink, px.Sea)

// card names the level that he has just reached.
func (m *mining) card() {
	t := 150 - m.signT
	y := 44 - max(0, 10-t)*3 - max(0, 10-m.signT)*3
	name := mineLayers[mineLayer(m.level)].String()
	s := gameByID("miner").Unit(m.level)
	wd := max(px.Text12.Width(s)*2, px.Text12.Width(name)) + 40
	m.g.shadeBox((W-wd)/2, y, wd, 52)
	px.Text12.Big(m.g.C, (W-px.Text12.Width(s)*2)/2, y+4, s, px.Wood[8])
	px.Text12.Center(m.g.C, (W-wd)/2, y+33, wd, name, px.Gold[4])
}

// belt shows what he can use; the one in the middle of the frame is in his claw.
func (m *mining) belt() {
	g := m.g
	n := len(mineTools)
	x, y := (W-n*40)/2, H-46
	if m.beltT < 8 && g.Set.Hud != hudFull {
		y += (8 - m.beltT) * 6
	}
	for i, id := range mineTools {
		bx := x + i*40
		g.plate(bx, y, 34, 34, i == m.tool)
		o := px.Opt{}
		k := m.usable(id)
		if k == 0 {
			o.Map = shadowMap
		}
		icon := id
		if id == "food" {
			icon = "onigiri"
		}
		g.icon(icon, bx+3, y+3, o)
		s := num(k)
		px.Text10.Outlined(g.C, bx+31-px.Text10.Width(s), y+22, s, px.Grey[7], cEdge)
	}
	name := pick("Something to eat", "吃点东西")
	if id := mineTools[m.tool]; id != "food" {
		name = nameOf(id)
	}
	px.Text12.Outlined(g.C, x+m.tool*40+17-px.Text12.Width(name)/2, y-18, name, px.Grey[7], cEdge)
	g.keyCap(x-24, y+9, g.keyName(KPrev), false)
	g.keyCap(x+n*40+2, y+9, g.keyName(KNext), false)
}

// ---- the mole's branch

func stockMole(w *World, r *Rand, add func(q good)) {
	add(good{ID: "ladder", Price: 4})
	add(good{ID: "rope", Price: 12})
	add(good{ID: "bomb", Price: 15})
	add(good{ID: "lampoil", Price: 18})
	add(good{ID: "sandwich", Price: 15, Left: 3})
	for _, t := range []string{"lamp", "pack", "boots"} {
		n := w.Tools[t] - w.Daily["buy:mole:tool:"+t]
		if n >= 0 && n < len(mineSteps) {
			add(good{ID: "tool:" + t, Price: mineSteps[n].Price, Cost: mineSteps[n].Cost, Left: 1, Tab: 1})
		}
	}
}

// mineSteps: what the levels of lamp, pack and boots cost.
var mineSteps = []struct {
	Price int
	Cost  []Stack
}{{80, nil}, {240, []Stack{{"bar_iron", 2, 0}}}, {600, []Stack{{"bar_gold", 2, 0}, {"topaz", 1, 0}}}}

// ---- a robot that digs, for tests and pictures

func (m *mining) think() (h mineHands) {
	x, y := m.x>>8, m.y>>8
	switch {
	case m.guard != nil && m.fighting():
		q := m.guard
		dx := q.x>>8 - x
		if q.tired > 0 || q.kind == 3 {
			if h.dx = sgn(dx); abs(dx) < q.half()+10 {
				if q.kind == 3 && q.inStep() || q.kind != 3 {
					h.hit = sgn(dx) == m.dir || dx == 0
				}
				if abs(dx) < q.half() && h.hit {
					h.dx = 0
				}
			}
		} else if abs(dx) < 70 {
			h.dx = -sgn(dx)
			if x < q.left+24 || x > q.right-24 {
				h.dx = -h.dx
			}
		}
		for _, s := range q.waves {
			if abs(s.x-x) < 22 {
				h.jump, h.dy = true, -1
			}
		}
	case m.level == 0:
		if h.dx = sgn(22*mT + 8 - x); abs(22*mT+8-x) < 6 {
			h.dx, h.dy = 0, 1
		}
	default:
		// down, and sideways to whatever glitters
		h.dy = 1
		cx, cy := fdiv(x, mT), fdiv(y-1, mT)
		if levelAt(cy)%5 == 4 && cy == levelTop(levelAt(cy))+mLevelH-1 && m.ground { // above the chamber: to its hole
			if h.dx = sgn(15*mT - x); abs(15*mT-x) < 5 {
				h.dx = 0
			} else {
				h.dy = 0
			}
			return
		}
		if m.guard != nil && levelAt(cy)%5 == 0 { // through the open gate
			if h.dx = sgn(20*mT - x); abs(20*mT-x) < 5 {
				h.dx = 0
			} else {
				h.dy = 0
			}
			return
		}
		for d := 1; d < 5; d++ {
			for _, s := range [2]int{1, -1} {
				if c := m.at(cx+s*d, cy); c.ore > 0 && c.kind != mPlate && m.ground {
					h.dx, h.dy = s, 0
					return
				}
				if m.at(cx+s*d, cy).kind == mPlate {
					break
				}
			}
		}
		if m.at(cx, cy+1).kind == mPlate {
			h.dx, h.dy = 1-2*(m.t/200%2), 0
		}
		if m.oil < m.oilMost/3 && m.usable("lampoil") > 0 {
			h.tool, h.act = 13, m.tool == 3
		}
	}
	return
}
