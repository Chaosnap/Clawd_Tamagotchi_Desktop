package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// What stands about in the mine, who lives there, and the four who keep the ways down.

var mineUses = map[string]Tx{
	"door": T("Go out", "出去"), "board": T("Look at the board", "看看公告板"), "shop": T("See the mole", "找鼹鼠"), "lift": T("Take the lift", "坐升降机"),
	"chest": T("Open it", "打开"), "cart": T("Look into the cart", "翻翻矿车"), "shroom": T("Pick it", "采下来"),
}

func (m *mining) findNear() {
	x, y := m.x>>8, m.y>>8
	m.near = nil
	if m.over > 0 || m.fighting() || !m.ground {
		return
	}
	best := 30
	for _, t := range m.things {
		if _, ok := mineUses[t.Use]; !ok || t.Open && (t.Use == "chest" || t.Use == "cart") {
			continue
		}
		reach := 14 + 10*b2i(t.Use == "shop")
		if d := abs(t.X - x); d <= reach && abs(t.Y-y) < 14 && d < best {
			best, m.near = d, t
		}
	}
}

// touch uses what stands before him.
func (m *mining) touch(t *mineThing) {
	w, k := m.w, mineLayer(max(1, m.level))
	switch t.Use {
	case "door":
		m.goOut()
	case "board":
		m.open("board")
	case "shop":
		m.a.sound("door", t.X)
		m.g.Push(newShop(m.g, "mole"))
	case "lift":
		if w.Flags["mine:guard"] == 0 {
			m.a.sound("clink", t.X)
			m.say("", 0, pick("Out of order. The key hangs on level 5.", "停用中，钥匙挂在第 5 层。"))
			return
		}
		m.open("lift")
	case "chest":
		t.Open = true
		m.a.sound("door", t.X)
		n := 12 + m.level*3 + m.r.N(12)
		w.earn(n)
		m.a.sound("coin", t.X)
		m.say("coin", n, "")
		m.a.burst(t.X, t.Y-8, 16, 380, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
		sum := 0
		for _, o := range mineOres {
			sum += o.From[k] * b2i(Items[o.ID].Price > 9)
		}
		for range m.r.In(2, 3) {
			q := m.r.N(max(1, sum))
			for _, o := range mineOres {
				if q -= o.From[k] * b2i(Items[o.ID].Price > 9); q < 0 {
					m.drop(o.ID, t.X, t.Y-8)
					break
				}
			}
		}
		switch m.r.N(6) {
		case 0:
			m.drop("bomb", t.X, t.Y-8)
		case 1:
			m.drop("lampoil", t.X, t.Y-8)
		case 2:
			m.drop(One(m.r, []string{"magnet", "battery", "record", "key", "amber", "fossil"}), t.X, t.Y-8)
		}
	case "cart":
		t.Open = true
		m.a.sound("scrape", t.X)
		for range m.r.In(3, 5) {
			m.drop([5]string{"copper", "iron", "iron", "goldore", "siliconore"}[k], t.X, t.Y-9)
		}
	case "shroom":
		t.Use = "gone"
		m.a.sound("pop", t.X)
		m.drop("mushroom", t.X, t.Y-4)
	}
}

func (m *mining) tickThings() {
	x, y := m.x>>8, m.y>>8
	for _, t := range m.things {
		if t.Y < m.camY-150 || t.Y > m.camY+190 {
			continue
		}
		switch t.Use {
		case "ice": // it feels steps
			switch {
			case t.t == 0:
				if abs(t.X-x) < 9 && y > t.Y && y < t.Y+7*mT {
					free := true
					for j := t.Y + 8; j < y-8; j += 8 {
						free = free && !m.solidAt(t.X, j)
					}
					if free {
						t.t = 1
						m.a.sound("crack", t.X)
					}
				}
			case t.t < 26:
				t.t++
			default:
				if t.vy = min(t.vy+44, 1500); m.solidAt(t.X, t.Y+8+t.vy>>8) {
					m.shatter(t)
					continue
				}
				t.Y += t.vy >> 8
				if abs(t.X-x) < 8 && abs(t.Y+4-y+7) < 11 {
					m.hurt(1, "ice")
					m.shatter(t)
				}
				for _, f := range m.foes {
					if !f.gone && abs(f.x>>8-t.X) < 9 && abs(f.y>>8-6-t.Y) < 9 && t.Use == "ice" {
						m.strike(f, 3)
						m.shatter(t)
					}
				}
			}
		case "vent": // hot air: whoever stands in it goes up
			if t.t++; t.t%260 > 90 {
				continue
			}
			if t.t%260 == 1 {
				m.a.sound("steam", t.X)
			}
			if t.t%3 == 0 {
				m.a.spit(t.X+m.a.r.In(-3, 3), t.Y-4, m.a.r.In(-30, 30), -m.a.r.In(500, 800), 0, 26, px.Grey[6], 0, 2, false)
			}
			if d := t.Y - y; abs(t.X-x) < 9 && d >= -2 && d < 92 && m.over == 0 {
				m.vy, m.ground, m.peak = max(m.vy-110, -560), false, y
			}
		}
	}
}

func (m *mining) shatter(t *mineThing) {
	t.Use = "gone"
	t.Open = true
	m.a.sound("clink", t.X)
	m.a.burst(t.X, t.Y+6, 12, 320, []uint8{px.Blue[6], px.Blue[7], px.Grey[7]}, 1, false)
}

// ---- who lives there

func (f *foe) awake() bool {
	return !f.gone && (f.kind == "bug" || f.st > 0 && f.kind != "boulder")
}

// strike: somebody is hit.
func (m *mining) strike(f *foe, n int) {
	if f.gone || f.flash > 7 {
		return
	}
	x, y := f.x>>8, f.y>>8-7
	f.flash = 14
	if f.kind == "golem" && f.st == 0 {
		f.st, f.t = 1, 0
	}
	m.a.sound("bonk", x)
	m.a.burst(x, y, 6, 320, []uint8{px.Glow[3], px.Glow[2]}, 0, true)
	if f.kind != "golem" {
		f.vx = m.dir * 420
	}
	if f.hp -= n; f.hp > 0 {
		return
	}
	f.gone = true
	m.trip[1]++
	m.wished("foes", 1)
	switch f.kind {
	case "golem":
		m.a.sound("crack", x)
		m.a.burst(x, y, 18, 420, px.Stone[2:5], 2, false)
		for range 2 {
			m.drop("stone", x, y)
		}
		if k := mineLayer(max(1, m.level)); m.r.P(60) {
			m.drop([5]string{"geode", "geode", "icecrystal", "topaz", "emerald"}[k], x, y)
		}
	case "bat": // he has had enough and goes home
		m.a.sound("squeak", x)
		m.a.burst(x, y, 10, 240, px.Purple[2:5], 1, false)
		if m.r.P(20) {
			m.drop("feather", x, y)
		}
	case "bug":
		m.a.sound("zap", x)
		m.a.burst(x, y, 12, 360, []uint8{px.Glow[5], px.Glow[4]}, 1, true)
		if m.r.P(50) {
			m.drop(One(m.r, []string{"wire", "wire", "led", "gear", "battery", "chip"}), x, y)
		}
	}
}

func (m *mining) tickFoes() {
	x, y := m.x>>8, m.y>>8
	x0, y0, x1, y1 := m.region(6)
	n := 0
	for _, f := range m.foes {
		fx, fy := f.x>>8, f.y>>8
		if i, j := fdiv(fx, mT), fdiv(fy, mT); f.kind != "boulder" && !f.gone && (i < x0 || i > x1 || j < y0 || j > y1) {
			m.foes[n] = f
			n++
			continue
		}
		f.t++
		if f.flash > 0 {
			f.flash--
		}
		dx, dy := x-fx, y-7-fy
		switch {
		case f.gone:
		case f.kind == "bat":
			m.bat(f, dx, dy)
		case f.kind == "golem":
			m.walkGolem(f, dx, dy+7)
		case f.kind == "bug":
			m.crawl(f, dx, dy+7)
		case f.kind == "boulder":
			f.vy = min(f.vy+mFall, 1500)
			f.y += f.vy
			fy = f.y >> 8
			if abs(dx) < 13 && fy > y-mTall && fy-16 < y && f.vy > 200 {
				m.hurt(1, "boulder")
				f.gone = true
			}
			for _, q := range m.foes {
				if q != f && q.kind != "boulder" && !q.gone && abs(q.x>>8-fx) < 14 && abs(q.y>>8-fy) < 14 {
					m.strike(q, 9)
				}
			}
			if m.solidAt(fx, fy) || f.gone {
				i, j := fdiv(fx, mT), fdiv(fy, mT)-1
				m.a.quake = max(m.a.quake, 9)
				m.a.sound("land", fx)
				m.a.sound("bonk", fx)
				if c := m.at(i, j); !f.gone && !c.hard() && f.vy < 1400 {
					*c = lump{kind: mBoulder}
				} else {
					m.a.burst(fx, fy-8, 16, 380, px.Stone[2:5], 2, false)
					m.drop("stone", fx, fy-8)
				}
				f.gone = true
			}
		}
		if !f.gone {
			m.foes[n] = f
			n++
		}
	}
	m.foes = m.foes[:n]
}

func (m *mining) bat(f *foe, dx, dy int) {
	switch f.st {
	case 0:
		if dist(dx, dy) < 72 && f.t > 30 {
			f.st, f.t = 1, 0
			m.a.sound("squeak", f.x>>8)
		}
		return
	case 1: // towards the light, in curves
		f.vx += sgn(dx)*9 + px.Sin(f.t*4)*12>>14
		f.vy += sgn(dy)*7 + px.Cos(f.t*7)*16>>14
		f.vx, f.vy = clamp(f.vx, -260, 260), clamp(f.vy, -200, 200)
		if dist(dx, dy) < 10 {
			m.hurt(1, "bat")
			f.st, f.t = 2, 0
		} else if f.t > 900 {
			f.st, f.t = 2, 0
		}
	case 2: // away
		f.vx, f.vy = clamp(f.vx-sgn(dx)*10, -300, 300), clamp(f.vy-6, -220, 120)
		if f.t > 130 {
			f.st, f.t = 1, 0
		}
	}
	if m.solidAt((f.x+f.vx)>>8+5*sgn(f.vx), f.y>>8) {
		f.vx = -f.vx
	}
	if m.solidAt(f.x>>8, (f.y+f.vy)>>8+4*sgn(f.vy)) {
		f.vy = -f.vy
	}
	f.x, f.y = f.x+f.vx, f.y+f.vy
	if f.vx != 0 {
		f.dir = sgn(f.vx)
	}
}

// settle lets somebody fall who has lost the ground under his feet.
func (m *mining) settle(f *foe) bool {
	if m.solidAt(f.x>>8, f.y>>8) {
		f.vy = 0
		return true
	}
	f.vy = min(f.vy+mFall, 1200)
	for i := 0; i < f.vy>>8+1 && !m.solidAt(f.x>>8, f.y>>8); i++ {
		f.y += 256
	}
	return false
}

func (m *mining) walkGolem(f *foe, dx, dy int) {
	if !m.settle(f) {
		return
	}
	switch f.st {
	case 0:
		if abs(dx) < 56 && abs(dy) < 18 && m.over == 0 {
			f.st, f.t = 1, 0
			m.a.sound("growl", f.x>>8)
		}
	case 1: // stands up
		if f.t > 34 {
			f.st, f.t = 2, 0
		}
	case 2:
		if dx != 0 {
			f.dir = sgn(dx)
		}
		if abs(dx) < 23 && abs(dy) < 18 {
			f.st, f.t = 3, 0
			return
		}
		if nx := f.x>>8 + f.dir*9; !m.solidAt(nx, f.y>>8-4) && m.solidAt(nx, f.y>>8+2) {
			f.x += f.dir * (90 + 5*mineLayer(max(1, m.level)))
		}
		if f.t > 420 && abs(dx) > 110 {
			f.st, f.t = 0, 0
		}
	case 3: // lifts his arms: time to jump
		if f.t == 30 {
			m.a.quake = max(m.a.quake, 12)
			m.a.sound("land", f.x>>8)
			m.a.sound("rumble", f.x>>8)
			for i := range 10 {
				m.a.spit(f.x>>8+(i-5)*6, f.y>>8-1, (i-5)*40, -m.a.r.In(80, 240), 14, 30, px.Stone[4], 0, 2, false)
			}
			if abs(dx) < 30 && abs(dy) < 6 && m.ground {
				m.hurt(1, "golem")
				m.vx, m.vy, m.ground = sgn(dx)*420, -420, false
			}
		}
		if f.t > 84 {
			f.st, f.t = 2, 0
		}
	}
}

func (m *mining) crawl(f *foe, dx, dy int) {
	if !m.settle(f) {
		return
	}
	if f.dir == 0 {
		f.dir = 1
	}
	if f.vx != 0 { // knocked back
		if nx := (f.x + f.vx) >> 8; !m.solidAt(nx, f.y>>8-4) {
			f.x += f.vx
		}
		f.vx = f.vx * 3 / 4
		return
	}
	if nx := f.x>>8 + f.dir*8; m.solidAt(nx, f.y>>8-4) || !m.solidAt(nx, f.y>>8+2) {
		f.dir = -f.dir
	} else {
		f.x += f.dir * (110 + 90*b2i(abs(dy) < 8 && abs(dx) < 90))
	}
	if abs(dx) < 10 && abs(dy) < 11 {
		m.hurt(1, "bug")
	}
}

// ---- those who keep the ways down

type shot struct {
	x, y, vx, vy int
	t            int
	kind         uint8 // 0 a stone, 1 an icicle, 2 an ember
}

type wave struct{ x, dir, t int }

// guardian keeps the way down. He has three rounds; strokes count only when he is out of breath.
type guardian struct {
	level, kind  int // 0 mole, 1 ice golem, 2 worm, 3 clock
	x, y, vx, vy int // 1/256 of a pixel, the middle of his feet
	dir, st, t   int
	round        int
	hp, most     int
	tired        int
	flash        int
	pops         int
	done         int
	fast         int
	hole         int
	hand         int // of the clock, 1/16 of 1/256 of a turn, from the top
	rest         int // ticks in which he does nothing
	pause        int // of the hands of the clock
	beat         int
	left, right  int
	floor        int
	shots        []shot
	waves        []wave
	words        string
	wordsT       int
}

var guardWords = [4][5]Tx{
	{T("Halt! The earth ends here. After it comes stone. Nobody has ever asked for that.", "站住！泥土到这里为止，再下去是石头，从来没人要过。"), T("Wait … my glasses …", "等等……我的眼镜……"), T("Now with both paws!", "这次用两只爪子！"),
		T("All right, all right. You dig like a relative. Down you go.", "好吧好吧，你挖土像我亲戚。下去吧。"), T("You again. With the same pick.", "又是你，还是那把镐子。")},
	{T("COLD. IS. GOOD. LAMP. IS. WARM.", "冷。好。灯。热。"), T("TOO. WARM.", "太。热。"), T("MORE. COLD.", "再。冷。一点。"), T("YOU. ARE. WARM. BUT. NICE.", "你。热。但是。人好。"), T("YOU. AGAIN. HM.", "又。是。你。嗯。")},
	{T("Sss … fresh air? Who has left the door open?", "嘶……有新鲜空气？谁没关门？"), T("Heartburn …", "烧心……"), T("Where was I? Here? Or here?", "我刚才在哪儿？这儿？还是这儿？"),
		T("Better than any tablet. Go on, it only gets odder from here.", "比吃胃药管用。走吧，下面只会越来越怪。"), T("Oh. The draught is back.", "哦，那阵风又来了。")},
	{T("TICK. You are 0.4 seconds late. TOCK.", "嘀。你迟到了 0.4 秒。嗒。"), T("… tock? tick? Which was it?", "……嗒？嘀？刚才是哪个？"), T("Faster, then.", "那就快一点。"),
		T("In step at last. Go. The time down there is your own.", "总算合拍了。去吧，下面的时间归你自己。"), T("TICK. On time, for once. TOCK.", "嘀。难得准时。嗒。")},
}

// meet: he comes into the chamber of a guardian.
func (m *mining) meet(l int) {
	if m.w.Flags["mine:guard"] >= l || m.guard != nil && m.guard.level == l {
		return
	}
	k := (l/5 - 1) % 4
	q := &guardian{level: l, kind: k, dir: -1, fast: (l - 1) / 20, left: 5 * mT, right: 25 * mT, floor: (levelTop(l) + 8) * mT}
	q.most = [4]int{4, 5, 5, 3}[k] + q.fast*2
	q.hp = q.most
	if q.x, q.y = 15*mT<<8, q.floor<<8; k == 2 {
		q.y -= 42 << 8
		q.hole = 1
	}
	m.guard = q
}

// back: he goes on with what he does all day.
func (q *guardian) back() { q.st, q.t, q.pops = [4]int{4, 1, 5, 2}[q.kind], 0, 0 }

func (m *mining) fighting() bool { return m.guard != nil && m.guard.st > 0 && m.guard.done == 0 }

func (q *guardian) say(t Tx) {
	q.words, q.wordsT = t.String(), 60+len([]rune(t.String()))*b2i(english)*3+len([]rune(t.String()))*b2i(!english)*9
}

func (q *guardian) half() int { return [4]int{20, 22, 12, 23}[q.kind] }

// near tells whether his pick reaches the guardian.
func (q *guardian) near(m *mining) bool {
	dx, dy := (q.x>>8-m.x>>8)*m.dir, abs(q.y>>8-m.y>>8)
	return q.st > 0 && q.done == 0 && dx > -12 && dx < 20+q.half() && dy < 34
}

func (q *guardian) ahead(m *mining) bool {
	if q.kind == 3 {
		return false // there one has to wait for the right moment
	}
	return q.tired > 0 && q.near(m)
}

// struck: his pick comes down, perhaps on the guardian.
func (q *guardian) struck(m *mining, n int) bool {
	if !q.near(m) || q.kind == 0 && q.st == 1 || q.kind == 2 && q.st == 1 {
		return false
	}
	open := q.tired > 0
	if q.kind == 3 {
		open = q.rest == 0 && q.inStep() && q.flash == 0
	}
	if !open {
		m.a.sound("clink", q.x>>8)
		m.vx = -m.dir * 380
		if q.kind == 3 && q.rest == 0 { // out of step
			q.waves = append(q.waves, wave{q.x >> 8, -1, 0}, wave{q.x >> 8, 1, 0})
			m.a.sound("no", q.x>>8)
		}
		return true
	}
	q.hit(m, n)
	return true
}

func (q *guardian) inStep() bool {
	k := q.beat % 40
	return k < 9 || k > 33
}

func (q *guardian) hit(m *mining, n int) {
	if q.kind == 3 {
		n = 1
	}
	q.flash = 12
	m.a.sound("bonk", q.x>>8)
	if q.kind == 3 {
		m.a.sound("bell", q.x>>8)
	}
	m.a.burst(q.x>>8, q.y>>8-18, 10, 420, []uint8{px.Glow[3], px.Glow[2]}, 1, true)
	m.a.quake = max(m.a.quake, 5)
	if q.hp -= n; q.hp > 0 {
		return
	}
	q.hp, q.tired = q.most, 0
	if q.round++; q.round >= 3 {
		q.yield(m)
		return
	}
	q.say(guardWords[q.kind][2])
	q.back()
	q.hand, q.rest = 0, 90
}

func (q *guardian) bang(m *mining, x, y, r int) {
	if q.st == 0 || q.done > 0 || dist(q.x>>8-x, q.y>>8-20-y) > r+q.half() {
		return
	}
	if q.kind == 2 && q.st == 3 && q.tired == 0 { // well thrown: into the open mouth
		q.st, q.t, q.tired = 4, 0, 200
		q.say(guardWords[2][1])
		q.hit(m, 3)
	} else if q.tired > 0 {
		q.hit(m, 3)
	}
}

// yield: he gives up, opens the gate and is not cross at all.
func (q *guardian) yield(m *mining) {
	w := m.w
	q.done, q.tired, q.shots, q.waves = 1, 0, nil, nil
	q.say(guardWords[q.kind][3])
	m.a.sound("fanfare", q.x>>8)
	first := w.Flags["mine:guard"] < q.level
	w.Flags["mine:guard"] = max(w.Flags["mine:guard"], q.level)
	top := levelTop(q.level)
	for x := 19; x <= 20; x++ {
		m.cells[(top+8)*mW+x] = lump{}
		m.a.burst(x*mT+8, (top+8)*mT+8, 14, 380, []uint8{px.Stone[4], px.Gold[3], px.Gold[5]}, 2, false)
	}
	for range 40 {
		m.a.spit(m.a.r.In(q.left, q.right), top*mT+36, m.a.r.In(-60, 60), 0, 3, 150, One(m.a.r, []uint8{px.Pink[4], px.Gold[5], px.Sea[5], px.Mint[3], px.Red[4]}), 0, 1, false)
	}
	m.hearts = m.most
	if !first {
		return
	}
	w.earn([8]int{120, 220, 350, 600, 500, 600, 700, 1500}[q.level/5-1])
	switch q.level {
	case 5:
		m.frag = true
	case 10:
		w.give("u:snowglobe", 1, 0)
	case 15:
		w.give("u:lamp_lava", 1, 0)
	case 20:
		w.give("u:cuckoo", 1, 0)
	case 25:
		w.give("bar_gold", 2, 0)
	case 30:
		w.give("prism", 1, 0)
	case 35:
		w.give("starstone", 1, 0)
	case 40:
		w.give("crown", 1, 0)
		w.give("look:galaxy", 1, 0)
	}
	w.gain(10 + q.level)
	w.note(T("Level "+num(q.level)+" of the mine: somebody was in the way. Now we greet each other.", "矿洞第 "+num(q.level)+" 层有位守门的。现在我们见面会打招呼。"), "t_pick")
}

func (q *guardian) tick(m *mining) {
	a := m.a
	for _, v := range []*int{&q.flash, &q.wordsT, &q.rest} {
		if *v > 0 {
			*v--
		}
	}
	if q.beat++; q.done > 0 {
		q.done++
		if q.y < q.floor<<8 {
			q.y = min(q.y+900, q.floor<<8)
		}
		return
	}
	if q.st == 0 { // waits until he has come down
		if m.ground && m.y>>8 == q.floor {
			q.back()
			q.rest = 120
			t := guardWords[q.kind][0]
			if q.level > 20 || m.w.Daily["mine:met:"+num(q.level)] > 0 {
				t = guardWords[q.kind][4]
			}
			m.w.Daily["mine:met:"+num(q.level)] = 1
			q.say(t)
			a.sound("rumble", q.x>>8)
		}
		return
	}
	if q.tired > 0 {
		if q.tired--; q.tired == 0 {
			q.back()
		} else if q.tired%30 == 0 {
			a.sound("tick", q.x>>8)
		}
	}
	if q.rest == 0 || q.kind == 3 {
		q.t++
		switch q.kind {
		case 0:
			q.mole(m)
		case 1:
			q.ice(m)
		case 2:
			q.worm(m)
		case 3:
			q.clock(m)
		}
	}
	q.fly(m)
}

// tire: now is the time.
func (q *guardian) tire(m *mining) {
	q.tired, q.t, q.pops = 210-20*q.fast, 0, 0
	q.say(guardWords[q.kind][1])
	m.a.sound("yawn", q.x>>8)
}

func (q *guardian) push(m *mining, reach int) {
	dx := m.x>>8 - q.x>>8
	if abs(dx) < reach && m.y > q.y-34<<8 && m.safe == 0 {
		m.hurt(1, "guard")
		m.vx, m.vy, m.ground = sgn(dx)*640, -560, false
	}
}

// mole: he digs towards him, comes up, throws stones and dives again.
func (q *guardian) mole(m *mining) {
	a, dx := m.a, m.x>>8-q.x>>8
	switch q.st {
	case 1: // below
		q.y = (q.floor + 44) << 8
		q.x = clamp(q.x+clamp(dx*20, -260-70*q.round-60*q.fast, 260+70*q.round+60*q.fast), (q.left+24)<<8, (q.right-24)<<8)
		if q.t%3 == 0 {
			a.spit(q.x>>8+a.r.In(-9, 9), q.floor-1, a.r.In(-80, 80), -a.r.In(80, 260), 14, 24, px.Earth[a.r.In(2, 4)], 0, 2, false)
		}
		if q.t%14 == 0 {
			a.sound("dig", q.x>>8)
		}
		if q.t > 110-14*q.round {
			q.st, q.t = 2, 0
			a.sound("rumble", q.x>>8)
		}
	case 2: // the floor bulges, then he is there
		if q.t < 26 {
			a.spit(q.x>>8+a.r.In(-16, 16), q.floor-1, a.r.In(-100, 100), -a.r.In(200, 500), 18, 30, px.Earth[a.r.In(2, 4)], 0, 2, false)
			return
		}
		q.y = (q.floor + max(0, 44-(q.t-26)*6)) << 8
		if q.t < 38 {
			q.push(m, 24)
			return
		}
		q.st, q.t, q.y = 3, 0, q.floor<<8
	case 3:
		if q.tired > 0 {
			return
		}
		if q.dir = sgn(dx); q.t%34 == 18 && q.t < 34*(2+q.round) {
			a.sound("swish", q.x>>8)
			for i := range 1 + q.round/2 + q.fast {
				vx := clamp(dx*256/52, -900, 900) + i*160
				q.shots = append(q.shots, shot{x: q.x, y: q.y - 34<<8, vx: vx, vy: -880, kind: 0})
			}
		}
		if q.t > 34*(2+q.round)+16 {
			if q.pops++; q.pops > 2 {
				q.tire(m)
				return
			}
			q.st, q.t = 4, 0
		}
	case 4: // down again
		if q.y = (q.floor + min(44, q.t*5)) << 8; q.t > 12 {
			q.st, q.t = 1, 0
		}
	}
}

// ice: he walks, jumps, and the floor and the roof feel it.
func (q *guardian) ice(m *mining) {
	a, dx := m.a, m.x>>8-q.x>>8
	switch q.st {
	case 1:
		if q.tired > 0 {
			return
		}
		if q.dir = sgn(dx); q.dir == 0 {
			q.dir = 1
		}
		q.x = clamp(q.x+q.dir*(130+40*q.round+50*q.fast), (q.left+28)<<8, (q.right-28)<<8)
		if q.t%22 == 0 {
			a.sound("land", q.x>>8)
			a.quake = max(a.quake, 3)
		}
		q.push(m, 24)
		if q.t > 96-14*q.round {
			q.st, q.t, q.vy = 2, 0, 0
			a.sound("growl", q.x>>8)
		}
	case 2:
		if q.t < 24 { // bends his knees
			return
		}
		if q.t == 24 {
			q.vy, q.vx = -1150, clamp(dx*256/52, -700, 700)
			a.sound("hop", q.x>>8)
		}
		q.vy += 44
		q.x, q.y = clamp(q.x+q.vx, (q.left+28)<<8, (q.right-28)<<8), q.y+q.vy
		if q.vy > 0 {
			q.push(m, 24)
		}
		if q.y < q.floor<<8 {
			return
		}
		q.y, q.vy = q.floor<<8, 0
		a.quake = max(a.quake, 24)
		a.sound("bang", q.x>>8)
		q.waves = append(q.waves, wave{q.x >> 8, -1, 0}, wave{q.x >> 8, 1, 0})
		for i := range 3 + q.round + q.fast {
			x := clamp(m.x>>8+(i-1)*46+m.r.In(-14, 14), q.left+10, q.right-10)
			q.shots = append(q.shots, shot{x: x << 8, y: (q.floor - 6*mT + 1) << 8, t: -34 - i*9, kind: 1})
		}
		if q.pops++; q.pops > 2 {
			q.tire(m)
			q.st = 1
			return
		}
		q.st, q.t = 1, 0
	}
}

func (q *guardian) holeX(i int) int { return q.left + 52 + i*(q.right-q.left-104)/2 }

// worm: three holes, and one never knows. When its mouth is open, a bomb goes down well.
func (q *guardian) worm(m *mining) {
	a, dx := m.a, m.x>>8-q.x>>8
	switch q.st {
	case 1: // below: the next hole glows
		if q.t == 1 {
			q.hole = mod(q.hole+1+m.r.N(2), 3)
			q.x, q.y = q.holeX(q.hole)<<8, (q.floor+70)<<8
		}
		if q.t%4 == 0 {
			a.spit(q.x>>8+a.r.In(-8, 8), q.floor-1, a.r.In(-50, 50), -a.r.In(150, 420), 4, 40, px.Glow[1], px.Glow[0], 1, true)
		}
		if q.t > 64-8*q.round {
			q.st, q.t = 2, 0
			a.sound("rumble", q.x>>8)
		}
	case 2:
		if q.y = (q.floor + 70 - min(q.t*7, 112)) << 8; q.t < 12 {
			q.push(m, 16)
		}
		if q.t > 18 {
			q.st, q.t = 3, 0
		}
	case 3:
		q.y = (q.floor-42)<<8 + px.Sin(q.t*4)*3>>6
		if q.dir = sgn(dx); q.t%(40-6*q.round) == 24 && q.t < 150 {
			a.sound("fizz", q.x>>8)
			vx := clamp((m.x-q.x)/46, -900, 900)
			for i := -1; i <= b2i(q.round > 0)+q.fast; i++ {
				q.shots = append(q.shots, shot{x: q.x, y: q.y - 12<<8, vx: vx + i*190, vy: -620, kind: 2})
			}
		}
		if q.t > 168 {
			if q.pops++; q.pops > 2 {
				q.st = 4
				q.tire(m)
				return
			}
			q.st, q.t = 5, 0
		}
	case 4: // it lies there and feels sorry for itself
		if q.y = min(q.y+900, q.floor<<8); q.t < 12 {
			q.x += q.dir * 256 * 2
		}
	case 5:
		if q.y = max(q.y, (q.floor-42+q.t*6)<<8); q.t > 18 {
			q.st, q.t = 1, 0
		}
	}
}

// clock: it can only be struck on the beat. Its hands are of light; they fall from twelve to the floor on both sides.
func (q *guardian) clock(m *mining) {
	a := m.a
	if q.beat%40 == 0 {
		a.sound([]string{"tick", "tock"}[q.beat/40%2], q.x>>8)
	}
	if q.pause > 0 || q.rest > 0 {
		q.pause = max(0, q.pause-1)
		return
	}
	if q.hand += 15 + 4*q.round + 4*q.fast; q.hand > 104*16 {
		q.hand, q.pause = 0, 110-14*q.round
		if q.round > 0 {
			q.waves = append(q.waves, wave{q.x >> 8, -1, 0}, wave{q.x >> 8, 1, 0})
			a.sound("bell", q.x>>8)
		}
		return
	}
	// does one of them touch him?
	x, y := abs(m.x>>8-q.x>>8), m.y>>8-7-(q.floor-27)
	t := q.hand>>4 - 64
	along, across := (x*px.Cos(t)+y*px.Sin(t))>>14, (y*px.Cos(t)-x*px.Sin(t))>>14
	if along > 24 && along < 180 && abs(across) < 7 && m.safe == 0 {
		m.hurt(1, "clock")
		a.sound("zap", m.x>>8)
	}
}

// fly moves what the guardians throw.
func (q *guardian) fly(m *mining) {
	x, y := m.x>>8, m.y>>8-7
	n := 0
	for _, s := range q.shots {
		if s.t++; s.t < 0 { // a warning from the roof
			if s.t%5 == 0 {
				m.a.spit(s.x>>8+m.a.r.In(-3, 3), s.y>>8, 0, 60, 6, 30, px.Blue[6], 0, 1, false)
			}
			q.shots[n] = s
			n++
			continue
		}
		s.vy += [3]int{36, 44, 24}[s.kind]
		s.x, s.y = s.x+s.vx, s.y+s.vy
		sx, sy := s.x>>8, s.y>>8
		if s.kind == 2 && s.t%3 == 0 {
			m.a.spit(sx, sy, m.a.r.In(-30, 30), m.a.r.In(-30, 30), 0, 20, px.Glow[1], px.Glow[0], 1, true)
		}
		if dist(sx-x, sy-y) < 11 && m.safe == 0 {
			m.hurt(1, "shot")
			s.t = 9999
		}
		if s.t >= 9999 || sy >= q.floor || sx < q.left || sx > q.right {
			cols := [3][]uint8{px.Earth[2:5], {px.Blue[6], px.Grey[7]}, {px.Glow[1], px.Glow[2]}}[s.kind]
			m.a.burst(sx, min(sy, q.floor-2), 8, 300, cols, 1, s.kind == 2)
			m.a.sound([3]string{"crack", "clink", "sizzle"}[s.kind], sx)
			continue
		}
		q.shots[n] = s
		n++
	}
	q.shots = q.shots[:n]
	n = 0
	for _, s := range q.waves {
		s.t++
		s.x += s.dir * 3
		if abs(s.x-x) < 7 && m.y>>8 > q.floor-9 && s.t > 6 {
			m.hurt(1, "wave")
		}
		if s.x > q.left && s.x < q.right {
			q.waves[n] = s
			n++
		}
	}
	q.waves = q.waves[:n]
}
