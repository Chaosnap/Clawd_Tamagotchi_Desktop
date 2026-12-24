package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// How he moves in the mine, digs, and uses what he has brought.

const (
	mWide = 5  // half of his width
	mTall = 14 // his height without the helmet
	mFall = 40 // how he is pulled down
)

// mineHands is what the player does, or the robot.
type mineHands struct {
	dx, dy         int
	jump, act, hit bool // pressed in this tick: up, use, strike
	run            bool
	tool           int // -1, 1: the one before or after it; 10+n: this one
}

// hands reads the keys and the mouse: held down, he goes to where it points and digs what is in the way.
func (m *mining) hands(in *Input) (h mineHands) {
	h.dx, h.dy = in.Dir()
	h.jump, h.act, h.hit, h.run = in.Press(KUp), in.Press(KA), in.Press(KTool), in.Is(KRun)
	switch {
	case in.Press(KPrev) || in.Wheel > 0:
		h.tool = -1
	case in.Press(KNext) || in.Wheel < 0:
		h.tool = 1
	}
	for i := range mineTools {
		if in.Press(K1 + Btn(i)) {
			h.tool = 10 + i
		}
	}
	if in.MHeld&1 != 0 && in.MIn {
		dx, dy := in.MX/2+m.a.X-m.x>>8, in.MY/2+m.a.Y-m.y>>8+mTall/2
		if abs(dx) > 5 && abs(dx)*2 > abs(dy) {
			h.dx = sgn(dx)
		}
		if dy < -12 && abs(dy)*2 > abs(dx) {
			h.dy = -1
			h.jump = m.ground
		} else if dy > 12 && abs(dy) > abs(dx) {
			h.dy = 1
		}
	}
	if in.MHit&2 != 0 {
		h.act = true
	}
	if in.MHit&1 != 0 && m.fighting() {
		h.hit = true
	}
	return
}

// fits: there is room for him with his feet at a pixel.
func (m *mining) fits(x, y int) bool {
	for _, i := range [2]int{x - mWide, x + mWide} {
		for _, j := range [3]int{y - 1, y - 8, y - mTall} {
			if m.solidAt(i, j) {
				return false
			}
		}
	}
	return true
}

func (m *mining) cellOf(x, y int) *lump { return m.at(fdiv(x, mT), fdiv(y, mT)) }

// carried: something holds him at this height; through: he wants to go down a ladder.
func (m *mining) carried(x, y int, through bool) bool {
	if m.solidAt(x-mWide, y) || m.solidAt(x+mWide, y) {
		return true
	}
	return !through && y%mT == 0 && m.cellOf(x, y).climb > 0 && m.cellOf(x, y-1).climb == 0
}

// target is the cell that he leans against, and in which direction it lies.
func (m *mining) target(h *mineHands) (x, y, d int, ok bool) {
	px, py := m.x>>8, m.y>>8
	if h.dx != 0 && !m.fits(px+h.dx, py) {
		x = fdiv(px+h.dx*(mWide+1), mT)
		for _, j := range [3]int{py - 1, py - 8, py - mTall} {
			if y = fdiv(j, mT); m.at(x, y).hard() {
				return x, y, 0, true
			}
		}
	}
	under := func(j int) (int, bool) {
		for _, i := range [3]int{px, px - mWide, px + mWide} {
			if c := fdiv(i, mT); m.at(c, j).hard() {
				return c, true
			}
		}
		return 0, false
	}
	if h.dy > 0 && (m.ground || m.onLadder) {
		y = fdiv(py, mT)
		if x, ok = under(y); ok && m.at(fdiv(px, mT), y).climb == 0 {
			return x, y, 1, true
		}
	}
	if h.dy < 0 && (m.ground || m.onLadder) {
		y = fdiv(py-mTall-3, mT)
		if x, ok = under(y); ok {
			return x, y, 2, true
		}
	}
	return 0, 0, 0, false
}

// move takes him one tick further and tells what he looks like.
func (m *mining) move(h mineHands) (clip string, moved int) {
	x, y := m.x>>8, m.y>>8
	water := m.cellOf(x, y-6)
	swims := water.wet >= 4 && !water.hot
	ladder := m.cellOf(x, y-1).climb > 0 || m.cellOf(x, y-9).climb > 0
	if m.stun > 0 || m.eatT > 0 {
		h = mineHands{}
	}
	if h.dx != 0 {
		m.dir = h.dx
	}
	// the pick
	clip = "idle"
	if tx, ty, d, ok := m.target(&h); ok && m.swing == 0 {
		if m.push++; m.push > 5 || d > 0 && m.push > 2 {
			m.aimX, m.aimY, m.aimD, m.swing = tx, ty, d, 1
		}
	} else if !ok {
		m.push = 0
	}
	if m.swing == 0 && (h.hit || h.dx != 0 && m.foeAhead()) {
		m.aimX, m.aimY, m.aimD, m.swing = fdiv(x+m.dir*(mWide+6), mT), fdiv(y-6, mT), 0, 1
	}
	strikes := m.swing > 0
	if strikes {
		if m.swing == 1 {
			m.him.clipT = 0
		}
		if m.swing++; m.swing == 6 {
			m.blow()
		}
		if m.swing > 13-b2i(m.w.level("pick") > 2)*2 {
			m.swing = 0
		}
	}
	// ladders and ropes
	if m.onLadder && !ladder {
		m.onLadder = false
	}
	if ladder && !m.onLadder && (h.dy < 0 && !(m.ground && m.cellOf(x, y-1).climb == 0) || h.dy > 0 && !m.solidAt(x, y)) || h.dy > 0 && m.ground && m.cellOf(x, y).climb > 0 {
		m.onLadder, m.vx, m.vy = true, 0, 0
	}
	if m.onLadder {
		m.ground, m.peak = false, y
		c := fdiv(x, mT)*mT + mT/2
		if h.dy != 0 && x != c {
			m.x += sgn(c-x) << 8
		}
		step := h.dy * 300
		for n := (m.y+step)>>8 - y; n != 0; n -= sgn(n) {
			if j := m.y >> 8; h.dy < 0 && !m.fits(m.x>>8, j-1) || h.dy > 0 && m.carried(m.x>>8, j, true) {
				if step = 0; h.dy > 0 {
					m.onLadder, m.ground, m.push = false, true, -1<<20 // whoever goes on digging presses the key again
				}
				break
			}
			m.y += sgn(n) << 8
		}
		m.y = m.y&^255 | (m.y+step)&255
		if h.dx != 0 && h.dy == 0 && m.fits(x+h.dx, y) {
			m.onLadder, m.vx = false, h.dx*240
			m.x += h.dx << 8
		}
		if strikes {
			return m.stroke(), 0
		}
		return "climb", abs(step)
	}
	// to the side
	top, gain := 320, 44
	if h.run {
		top = 420
	}
	if swims {
		top, gain = 210, 22
	}
	if m.swing > 0 || h.dx == 0 {
		m.vx -= clamp(m.vx, -34, 34)
	} else {
		m.vx = clamp(m.vx+h.dx*gain, -top, top)
	}
	to := m.x + m.vx
	for s := to>>8 - m.x>>8; s != 0; s -= sgn(s) {
		if !m.fits(m.x>>8+sgn(s), m.y>>8) {
			to, m.vx = m.x, 0
			break
		}
		m.x += sgn(s) << 8
	}
	moved = abs(m.vx)
	m.x = to
	x = m.x >> 8
	if h.dy > 0 && m.ground && m.push > 0 || !m.ground && h.dx == 0 { // into the middle of a hole, so that he falls in
		c := fdiv(x, mT)*mT + mT/2
		if s := sgn(c - x); s != 0 && m.fits(x+s, y) {
			m.x += s << 8
		}
	}
	// up and down
	if m.jumpT > 0 {
		m.jumpT--
	}
	if h.jump {
		m.jumpT = 7
	}
	if m.jumpT > 0 && m.ground && m.swing == 0 && !m.solidAt(x-mWide, y-mTall-3) && !m.solidAt(x+mWide, y-mTall-3) {
		m.vy = -690 - 80*b2i(m.w.Tools["boots"] > 0) - 90*b2i(m.w.Tools["boots"] > 2)
		m.ground, m.jumpT = false, 0
		m.a.sound("hop", x)
	}
	if swims {
		m.vy += 9
		if h.dy < 0 {
			m.vy -= 30
		} else if h.dy > 0 {
			m.vy += 14
		}
		m.vy, m.peak = clamp(m.vy, -300, 240), y
		if h.dy < 0 && m.cellOf(x, y-14).wet == 0 && h.jump {
			m.vy = -620 // out of the water
		}
	} else if !m.ground {
		if m.vy < -260 && h.dy >= 0 {
			m.vy = -260 // a short press is a small jump
		}
		m.vy = min(m.vy+mFall, 1400)
	}
	m.fallTo(m.y+m.vy, h.dy > 0)
	x, y = m.x>>8, m.y>>8
	switch {
	case strikes:
		clip = m.stroke()
	case swims:
		clip, moved = "swim", abs(m.vx)+abs(m.vy)/2
	case !m.ground && m.vy > 700:
		clip, moved = "minefall", 0
	case !m.ground:
		clip, moved = "minejump", 0
	case moved > 60:
		if clip = "walk"; h.run && moved > 330 {
			clip = "run"
		}
	default:
		moved = 0
		if clip = "idle"; m.level > 0 && m.oil == 0 {
			clip = "scared"
		}
	}
	return
}

func (m *mining) stroke() string { return [3]string{"pickside", "pickdown", "pickup"}[m.aimD] }

// fallTo moves him up or down until something is in the way.
func (m *mining) fallTo(to int, through bool) {
	was := m.ground
	for m.y>>8 != to>>8 || m.vy >= 0 {
		x, y := m.x>>8, m.y>>8
		if m.vy < 0 {
			if !m.fits(x, y-1) {
				if s := b2i(m.solidAt(x-mWide, y-mTall-1)) - b2i(m.solidAt(x+mWide, y-mTall-1)); s != 0 && m.fits(x+s*4, y-1) {
					m.x += s << 9 // round the corner
					continue
				}
				m.vy, to = 0, m.y
				break
			}
			m.y -= 256
			m.peak = min(m.peak, y-1)
			continue
		}
		if m.carried(x, y, through) {
			if !was {
				m.landed(y)
			}
			m.ground, m.vy, to, m.peak = true, 0, y<<8, y
			break
		}
		if m.ground = false; m.y>>8 >= to>>8 {
			break
		}
		m.y += 256
	}
	m.y = to
}

// landed: from too high it hurts.
func (m *mining) landed(y int) {
	n := (y - m.peak) / mT
	m.a.sound("land", m.x>>8)
	if n >= 2 {
		for i := range 6 {
			m.a.spit(m.x>>8+(i*2-5)*2, y-1, (i*2-5)*30, -m.a.r.In(10, 60), 6, 30, px.Stone[4], 0, 1, false)
		}
	}
	if n > 5+2*m.w.Tools["boots"] && m.safe == 0 {
		m.hurt(1, "fall")
		m.stun = 40
		m.him.clip = nil
	}
}

func (m *mining) foeAhead() bool {
	x, y := m.x>>8, m.y>>8
	for _, f := range m.foes {
		if dx := (f.x>>8 - x) * m.dir; f.awake() && dx > -2 && dx < 25 && abs(f.y>>8-y) < 16 {
			return true
		}
	}
	return m.guard != nil && m.guard.ahead(m)
}

func (m *mining) tough(c *lump, y int) uint8 {
	if c.kind == mBoulder {
		return 10
	}
	n := mineTough[mineLayer(levelAt(y))]
	if c.kind == mHard {
		n = n * 7 / 4
	}
	if c.ore > 0 {
		n += 2
	}
	return n
}

// blow: the pick comes down.
func (m *mining) blow() {
	x, y := m.x>>8, m.y>>8
	hit := false
	if m.aimD == 0 {
		for _, f := range m.foes {
			if dx := (f.x>>8 - x) * m.dir; f.kind != "boulder" && dx > -6 && dx < 27 && abs(f.y>>8-y) < 18 {
				m.strike(f, 1+m.w.level("pick")/2)
				hit = true
			}
		}
		if m.guard != nil && m.guard.struck(m, 1+m.w.level("pick")/2) {
			hit = true
		}
	}
	c := m.at(m.aimX, m.aimY)
	if hit || !c.hard() {
		if !hit {
			m.a.sound("swish", x)
		}
		return
	}
	// the side of the cell that was struck
	bx, by := m.aimX*mT+mT/2, m.aimY*mT+mT/2
	switch m.aimD {
	case 0:
		bx = m.aimX*mT + mT*b2i(m.dir < 0)
		by = clamp(y-6, m.aimY*mT, m.aimY*mT+mT)
	case 1:
		by = m.aimY * mT
	case 2:
		by = m.aimY*mT + mT
	}
	if c.kind == mPlate || c.kind == mGate {
		m.a.sound("clink", x)
		m.a.burst(bx, by, 7, 420, []uint8{px.Glow[2], px.Glow[3]}, 0, true)
		m.push = -20
		return
	}
	m.a.sound("pick", x)
	k := mineLayer(levelAt(m.aimY))
	m.a.burst(bx, by, 5, 300, mineDust[k], 1, false)
	if m.a.r.P(40) || c.kind == mHard {
		m.a.burst(bx, by, 3, 420, []uint8{px.Glow[2], px.Glow[1]}, 0, true)
	}
	if c.hurt += [4]uint8{2, 3, 4, 6}[clamp(m.w.level("pick"), 0, 3)]; c.hurt >= m.tough(c, m.aimY) {
		m.smash(m.aimX, m.aimY)
	}
}

// smash breaks a cell; what was in it falls out.
func (m *mining) smash(x, y int) {
	c := m.at(x, y)
	if c.kind == mAir || c.kind == mPlate || c.kind == mGate {
		return
	}
	was, k := *c, mineLayer(levelAt(y))
	*c = lump{}
	bx, by := x*mT+mT/2, y*mT+mT/2
	m.a.sound("crack", bx)
	m.a.burst(bx, by, 14, 380, mineDust[k], 2, false)
	m.a.burst(bx, by, 8, 300, mineDust[k], 1, false)
	if was.kind != mRock {
		m.a.quake = max(m.a.quake, 6)
	}
	m.trip[0]++
	m.count["break"]++
	pick := m.w.level("pick")
	switch {
	case was.ore >= 200:
		m.drop("fossil", bx, by)
		m.a.sound("idea", bx)
	case was.ore > 0:
		for range 1 + b2i(m.r.P(18*pick)) + b2i(m.r.P(12+k*4)) {
			m.drop(mineOres[was.ore-1].ID, bx, by)
		}
	case was.kind != mRock && m.r.P(40):
		m.drop("stone", bx, by)
	case m.r.N(150) == 0:
		m.drop(One(m.r, []string{"key", "book", "record", "boot", "gear"}), bx, by)
	}
	for _, d := range [4][2]int{{0, -1}, {1, 0}, {-1, 0}, {0, 1}} { // gas and water find the hole by themselves; so do boulders
		if q := m.at(x+d[0], y+d[1]); q.kind == mBoulder && d[1] < 0 {
			q.wob = 1
		}
	}
}

func (m *mining) drop(id string, x, y int) {
	m.loot = append(m.loot, &nugget{id: id, x: x << 8, y: y << 8, vx: m.r.In(-150, 150), vy: -m.r.In(200, 420)})
}

// tickLoot: things fall, bounce, and fly into the pack of whoever is near.
func (m *mining) tickLoot() {
	n := 0
	hx, hy := m.x>>8, m.y>>8-7
	for _, q := range m.loot {
		q.t++
		x, y := q.x>>8, q.y>>8
		if d := dist(x-hx, y-hy); q.t > 22 && d < 34 && m.load < m.room && m.over == 0 {
			q.vx, q.vy = (hx-x)*46, (hy-y)*46
			if q.x, q.y = q.x+q.vx, q.y+q.vy; d < 9 {
				m.stowAway(q.id)
				continue
			}
		} else {
			q.vy = min(q.vy+30, 1200)
			if m.solidAt((q.x+q.vx)>>8, y-2) {
				q.vx = -q.vx / 2
			}
			if m.solidAt(x, (q.y+q.vy)>>8) {
				if q.vy, q.vx = -q.vy/3, q.vx*2/3; abs(q.vy) < 90 {
					q.vy, q.vx = 0, 0
				}
			}
			if c := m.cellOf(x, y); c.wet > 3 && !c.hot {
				q.vy = min(q.vy, 90)
			}
			q.x, q.y = q.x+q.vx, q.y+q.vy
			if q.t > 60 && d < 20 && m.load >= m.room && m.full == 0 {
				m.full = 240
				m.a.sound("no", x)
			}
		}
		if q.t < 60*90 {
			m.loot[n] = q
			n++
		}
	}
	m.loot = m.loot[:n]
	if m.full > 0 {
		m.full--
	}
}

func (m *mining) stowAway(id string) {
	m.load++
	m.a.sound("pop", m.x>>8)
	for i := range m.pack {
		if m.pack[i].ID == id {
			m.pack[i].N++
			m.say(id, 1, "")
			return
		}
	}
	m.pack = append(m.pack, Stack{id, 1, 0})
	m.say(id, 1, "")
}

// say lets a word rise over his head; the same thing twice is counted together.
func (m *mining) say(id string, n int, text string) {
	for i := range m.words {
		if q := &m.words[i]; q.id == id && id != "" && q.t < 70 {
			q.n += n
			q.t = min(q.t, 12)
			return
		}
	}
	for i := range m.words {
		m.words[i].y -= 9
	}
	m.words = append(m.words, mineWord{x: m.x >> 8, y: m.y>>8 - 28, id: id, text: text, n: n})
}

// ---- what he has with him

// usable tells how many of a tool there are.
func (m *mining) usable(id string) int {
	if id == "food" {
		n := 0
		for _, q := range m.w.Bag {
			if i := Items[q.ID]; i != nil && i.Kind == "dish" {
				n += q.N
			}
		}
		return n
	}
	return m.w.count(id)
}

func (m *mining) use() {
	w, id := m.w, mineTools[m.tool]
	x, y := m.x>>8, m.y>>8
	m.beltT = max(m.beltT, 150)
	no := func(t Tx) {
		m.a.sound("no", x)
		m.say("", 0, t.String())
	}
	if m.usable(id) == 0 {
		no(T("None left", "用完了"))
		return
	}
	cx, cy := fdiv(x, mT), fdiv(y-1, mT)
	switch id {
	case "ladder":
		for m.at(cx, cy).climb > 0 {
			cy--
		}
		if c := m.at(cx, cy); c.hard() || cy < fdiv(y-1, mT)-3 {
			no(T("No room", "放不下"))
			return
		}
		m.at(cx, cy).climb = 1
		m.a.sound("knock", x)
		w.take(id, 1)
	case "rope":
		top := cy
		for top > cy-9 && !m.at(cx, top-1).hard() {
			top--
		}
		if ax := cx + m.dir; top == cy-9 || top == cy {
			// nothing to hang it from: down over the edge before him
			if m.at(ax, cy).hard() || m.at(ax, cy+1).hard() {
				no(T("Nothing to hang it from", "没地方挂"))
				return
			}
			for j := cy; j < cy+9 && !m.at(ax, j).hard(); j++ {
				m.at(ax, j).climb = 2
			}
		} else {
			for j := top; j <= cy; j++ {
				m.at(cx, j).climb = 2
			}
		}
		m.a.sound("swish", x)
		w.take(id, 1)
	case "bomb":
		m.bombs = append(m.bombs, &mineBomb{x: x << 8, y: (y - 2) << 8, vx: m.dir * 130, vy: -160})
		m.a.sound("fizz", x)
		w.take(id, 1)
	case "lampoil":
		if m.oil > m.oilMost*4/5 {
			no(T("The lamp is full", "灯还是满的"))
			return
		}
		m.oil = min(m.oilMost, m.oil+m.oilMost/2)
		m.dark = 0
		m.a.sound("pour", x)
		m.a.burst(x, y-14, 14, 200, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
		w.take(id, 1)
	case "food":
		if m.hearts >= m.most {
			no(T("He is fine", "他好得很"))
			return
		}
		best := -1
		for i, q := range w.Bag { // the simplest dish
			if it := Items[q.ID]; it != nil && it.Kind == "dish" && (best < 0 || it.Price < Items[w.Bag[best].ID].Price) {
				best = i
			}
		}
		q := w.Bag[best]
		w.take(q.ID, 1)
		w.feel(Items[q.ID].Food/2, 0, 10)
		m.hearts++
		m.eatT = 70
		m.say(q.ID, 1, "")
	}
}

// ---- loss and rescue

func (m *mining) hurt(n int, by string) {
	if m.safe > 0 || m.over > 0 {
		return
	}
	m.hearts -= n
	m.safe = 100
	m.a.quake = max(m.a.quake, 10)
	m.a.sound("cough", m.x>>8)
	m.him.sign, m.him.signT = "sweats", 60
	if m.hearts <= 0 {
		m.over = 1
		m.him.clip = nil
	}
}

// lamp tells how far his light reaches.
func (m *mining) lampFar() int {
	r := [4]int{100, 120, 142, 168}[clamp(m.w.Tools["lamp"], 0, 3)]
	if q := m.oilMost / 4; m.oil < q {
		r = r * (90 + 166*m.oil/q) >> 8
	}
	return r
}

// step is one sixtieth of a second in the mine.
func (m *mining) step(h mineHands) {
	m.t++
	a := m.a
	if m.over > 0 {
		m.over++
		m.fallTo(m.y+500, false)
		m.him.X, m.him.Y = m.x, m.y
		m.him.act(a, "splat", 0)
		m.tickLoot()
		a.moveBits(m.solidAt)
		return
	}
	m.trip[2]++
	if h.tool != 0 {
		if h.tool >= 10 {
			m.tool = h.tool - 10
		} else {
			m.tool = mod(m.tool+h.tool, len(mineTools))
		}
		m.beltT = 170
		a.sound("tick", m.x>>8)
	}
	m.findNear()
	if h.act {
		if m.near != nil {
			m.touch(m.near)
		} else {
			m.use()
		}
	}
	clip, moved := m.move(h)
	switch {
	case m.eatT > 0:
		m.eatT--
		clip, moved = "gobble", 0
	case m.stun > 0:
		m.stun--
		clip, moved = "splat", 0
	}
	m.him.X, m.him.Y, m.him.Dir = m.x, m.y, Left
	if m.dir > 0 {
		m.him.Dir = Right
	}
	m.him.act(a, clip, moved)
	for _, v := range []*int{&m.safe, &m.beltT, &m.signT, &m.hint} {
		if *v > 0 {
			*v--
		}
	}
	m.where()
	m.air()
	m.tickCells()
	m.tickThings()
	m.tickBombs()
	m.tickFoes()
	if m.guard != nil {
		m.guard.tick(m)
	}
	m.tickLoot()
	a.moveBits(m.solidAt)
	n := 0
	for _, q := range m.words {
		if q.t++; q.t < 100 {
			m.words[n] = q
			n++
		}
	}
	m.words = m.words[:n]
}

// where: on which level he is.
func (m *mining) where() {
	l := levelAt(fdiv(m.y>>8-1, mT))
	if l == m.level {
		return
	}
	if m.level = l; l == 0 {
		m.oil, m.dark, m.hearts = m.oilMost, 0, m.most
		m.unload()
		m.signT = 0
		return
	}
	m.signT = 150
	if l > m.deepest {
		m.deepest = l
		if l > m.w.Best["miner"] {
			m.w.Best["miner"] = l
		}
		m.w.Daily["mine:deep"] = max(m.w.Daily["mine:deep"], l)
	}
	m.wished("deep", 0)
	if l%5 == 0 {
		m.meet(l)
	}
}

// air: light, breath, gas, heat.
func (m *mining) air() {
	x, y := m.x>>8, m.y>>8
	if m.level > 0 && !m.fighting() {
		if m.oil > 0 {
			if m.oil--; m.oil == m.oilMost/4 {
				m.say("", 0, pick("The oil is running low", "灯油不多了"))
				m.a.sound("drip", x)
			}
		} else if m.dark++; m.dark%1200 == 0 {
			m.hurt(1, "dark")
		}
	}
	head := m.cellOf(x, y-12)
	if head.wet >= 7 && !head.hot {
		if m.breath++; m.breath%40 == 0 {
			m.a.spit(x+m.dir*5, y-10, 0, -90, 0, 50, px.Water[5], 0, 1, false)
		}
		if m.breath > 600 && m.breath%120 == 0 {
			m.safe = 0
			m.hurt(1, "water")
		}
	} else {
		m.breath = max(0, m.breath-8)
	}
	if c := m.cellOf(x, y-2); c.hot && c.wet > 1 && m.safe == 0 {
		m.hurt(1, "lava")
		m.vy, m.ground = -900, false
		m.a.burst(x, y-2, 16, 500, []uint8{px.Glow[1], px.Glow[2]}, 1, true)
		m.a.sound("sizzle", x)
	}
	if head.gas > 1 {
		if m.count["gas"]++; m.count["gas"]%50 == 1 {
			m.a.sound("cough", x)
			m.him.sign, m.him.signT = "sweat", 40
		}
		if m.count["gas"]%170 == 169 {
			m.hurt(1, "gas")
		}
	} else {
		m.count["gas"] = max(0, m.count["gas"]-2)
	}
}

// region is the part of the mine in which something happens, in cells.
func (m *mining) region(more int) (x0, y0, x1, y1 int) {
	x0, y0 = max(0, fdiv(m.camX-ViewW/2, mT)-more), max(0, fdiv(m.camY-ViewH/2, mT)-more)
	return x0, y0, min(mW, x0+ViewW/mT+2+2*more), min(mH, y0+ViewH/mT+3+2*more)
}

// tickCells: boulders lose their hold, water, lava and gas look for their way.
func (m *mining) tickCells() {
	x0, y0, x1, y1 := m.region(5)
	for y := y1 - 1; y >= y0; y-- {
		for i := range x1 - x0 {
			x := x0 + i
			if m.t&1 == 0 {
				x = x1 - 1 - i
			}
			c := &m.cells[y*mW+x]
			switch {
			case c.kind == mBoulder:
				if b := m.at(x, y+1); b.hard() || b.climb == 1 {
					c.wob = 0
				} else if c.wob++; c.wob > 42 {
					*c = lump{}
					m.foes = append(m.foes, &foe{kind: "boulder", x: (x*mT + 8) << 8, y: ((y + 1) * mT) << 8, hp: 99})
				} else if c.wob%10 == 1 {
					m.a.sound("scrape", x*mT)
					m.a.burst(x*mT+8, y*mT+15, 3, 100, px.Stone[2:5], 1, false)
				}
			case c.wet > 0 && m.t%5 == 0:
				m.flow(x, y, c)
			case c.gas > 0 && m.t%12 == 0:
				m.waft(x, y, c)
			}
		}
	}
}

func (m *mining) flow(x, y int, c *lump) {
	if c.hot && m.t%20 != 0 {
		return
	}
	meet := func(q *lump, i, j int) bool { // water and lava make stone
		if q.wet == 0 || q.hot == c.hot {
			return false
		}
		*q = lump{kind: mHard}
		c.wet = 0
		m.a.sound("steam", i*mT)
		for range 12 {
			m.a.spit(i*mT+m.a.r.N(mT), j*mT, m.a.r.In(-40, 40), -m.a.r.In(60, 160), 0, 60, px.Grey[6], 0, 2, false)
		}
		return true
	}
	if b := m.at(x, y+1); !b.hard() {
		if meet(b, x, y+1) {
			return
		}
		if n := min(c.wet, 8-b.wet); n > 0 {
			b.wet, b.hot, b.gas = b.wet+n, c.hot, 0
			if c.wet -= n; c.wet == 0 {
				c.hot = false
				return
			}
		}
	}
	for _, s := range [2]int{1 - 2*(m.t/5&1), 2*(m.t/5&1) - 1} {
		if q := m.at(x+s, y); !q.hard() && q.wet+1 < c.wet {
			if meet(q, x+s, y) {
				return
			}
			q.wet, q.hot, q.gas = q.wet+1, c.hot, 0
			c.wet--
		}
	}
	if c.wet == 1 && m.r.N(30) == 0 {
		c.wet, c.hot = 0, false
	}
}

func (m *mining) waft(x, y int, c *lump) {
	d := One(m.r, [][2]int{{0, -1}, {0, 1}, {1, 0}, {-1, 0}})
	if q := m.at(x+d[0], y+d[1]); !q.hard() && q.wet == 0 && q.gas+1 < c.gas {
		n := (c.gas - q.gas) / 2
		q.gas, c.gas = q.gas+n, c.gas-n
	}
	if m.r.N(60) == 0 {
		c.gas--
	}
}

// tickBombs: two seconds, then it is loud.
func (m *mining) tickBombs() {
	n := 0
	for _, b := range m.bombs {
		b.t++
		b.vy = min(b.vy+mFall, 1200)
		if m.solidAt((b.x+b.vx)>>8+4*sgn(b.vx), b.y>>8-3) {
			b.vx = -b.vx / 2
		}
		if m.solidAt(b.x>>8, (b.y+b.vy)>>8) {
			b.vy, b.vx = -b.vy/3, b.vx*3/4
			if abs(b.vy) < 80 {
				b.vy = 0
			}
		}
		b.x, b.y = b.x+b.vx, b.y+b.vy
		if b.t%6 == 0 {
			m.a.spit(b.x>>8+2, b.y>>8-9, m.a.r.In(-60, 60), -m.a.r.In(40, 140), 8, 16, px.Glow[2], px.Glow[0], 0, true)
		}
		if b.t < 115 {
			m.bombs[n] = b
			n++
			continue
		}
		m.bang(b.x>>8, b.y>>8-4, 40)
	}
	m.bombs = m.bombs[:n]
}

// bang breaks everything within r pixels but plates, and lights gas.
func (m *mining) bang(x, y, r int) {
	m.a.sound("bang", x)
	m.a.quake = max(m.a.quake, 26)
	m.g.flash = max(m.g.flash, 90)
	m.a.burst(x, y, 46, 900, []uint8{px.Glow[1], px.Glow[2], px.Glow[3]}, 1, true)
	m.a.burst(x, y, 24, 500, px.Grey[2:5], 3, false)
	var gas [][2]int
	for j := fdiv(y-r, mT); j <= fdiv(y+r, mT); j++ {
		for i := fdiv(x-r, mT); i <= fdiv(x+r, mT); i++ {
			if dist(i*mT+mT/2-x, j*mT+mT/2-y) > r {
				continue
			}
			if c := m.at(i, j); c.hard() {
				m.smash(i, j)
			} else if c.climb = 0; c.gas > 0 {
				gas = append(gas, [2]int{i, j})
			}
		}
	}
	for _, f := range m.foes {
		if dist(f.x>>8-x, f.y>>8-8-y) < r+8 {
			m.strike(f, 4)
		}
	}
	if m.guard != nil {
		m.guard.bang(m, x, y, r)
	}
	if dist(m.x>>8-x, m.y>>8-7-y) < r-4 {
		m.hurt(1, "bang")
		m.vx, m.vy, m.ground = sgn(m.x>>8-x)*500, -520, false
	}
	for len(gas) > 0 { // all gas that hangs together goes up in one flame
		p := gas[len(gas)-1]
		gas = gas[:len(gas)-1]
		c := m.at(p[0], p[1])
		if c.gas == 0 {
			continue
		}
		c.gas = 0
		m.a.burst(p[0]*mT+8, p[1]*mT+8, 7, 400, []uint8{px.Glow[1], px.Glow[2]}, 2, true)
		if dist(m.x>>8-p[0]*mT-8, m.y>>8-7-p[1]*mT-8) < 16 {
			m.hurt(1, "bang")
		}
		for _, d := range [4][2]int{{0, -1}, {0, 1}, {1, 0}, {-1, 0}} {
			if q := m.at(p[0]+d[0], p[1]+d[1]); q.gas > 0 {
				gas = append(gas, [2]int{p[0] + d[0], p[1] + d[1]})
			} else if q.kind == mRock {
				m.smash(p[0]+d[0], p[1]+d[1])
			}
		}
	}
}
