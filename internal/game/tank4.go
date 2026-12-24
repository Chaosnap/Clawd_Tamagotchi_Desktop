package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The hands on the tank: what the pointer pours, what is taken back, what the experiments want. He walks along the rim and does it; and
// when he feels like it, he jumps in himself.

const (
	tankX, tankY = 6, 30 // where its inside begins on the screen, in coarse pixels
	bodyW, bodyH = 12, 15
)

var tankRadii = [4]int{0, 1, 3, 6}

// tankShot is how it was before a stroke.
type tankShot struct {
	m, v, s                     []uint8
	left                        []int
	used, wet, hurt, pull, wind int
	begun                       bool
}

type tanking struct {
	g    *Game
	w    *World
	a    *arena
	info *gameInfo
	him  puppet
	tint [mtKinds][4]uint32

	q      *tank
	trial  *trial // nil: he may do what he likes
	no     int
	back   int // the poster
	pics   []backPic
	lamps  [][2]int
	bats   [][2]int
	demo   bool
	bot    bool
	still  bool
	record bool // what he finds out goes into the book

	mat, brush, speed int
	x, y              int // the pointer, 1/256 of a grain
	hold              int // ticks for which an arrow has been held
	shelf             bool
	grab              bool // the button went down in the tank
	pressed           bool
	hush              bool // the key that was just used for something else is still down
	own               bool // his own drawing is in the tank
	lastX, lastY      int
	pouring           int // ticks since the last grain
	shots             []tankShot

	left  []int
	used  int
	begun bool
	held  int
	have  []int
	okay  []bool
	over  int
	stars int
	t     int

	news   []int
	newsT  int
	found  int // in this visit
	solved int
	earned int
	before int
	bag    []Stack
	doing  string
	doT    int
	bangT  int
	deed   int
	deedT  int
	body   diver
}

func newTanking(g *Game) Screen {
	m := &tanking{g: g, w: g.W, a: g.newArena(), info: gameByID("tank"), speed: 1, brush: 2}
	for k := range m.tint {
		for i := range m.tint[k] {
			l := stuff[k].Cols
			m.tint[k][i] = px.Pal[l[min(i, len(l)-1)]] & 0xFFFFFF
		}
	}
	m.him = newPuppet(g.W.Wear)
	m.him.X, m.him.Y, m.him.Dir = 126<<8, 27<<8, Right
	m.x, m.y = tankW/2<<8, tankH/3<<8
	m.fresh(1)
	return m
}

// fresh puts an empty tank there.
func (m *tanking) fresh(seed uint32) {
	m.q = newTank(seed * 2654435761)
	m.q.found, m.q.puff = m.finds, m.puffs
	m.trial, m.no, m.back, m.pics, m.lamps, m.bats = nil, -1, 0, nil, nil, nil
	m.demo, m.bot, m.still, m.record, m.own, m.hush = false, false, false, true, false, true
	m.mat, m.speed, m.pressed, m.grab, m.shots = 0, 1, false, false, nil
	m.left, m.used, m.begun, m.held, m.have, m.okay, m.over, m.stars = nil, 0, false, 0, nil, nil, 0, 0
	m.t, m.deed, m.deedT, m.doT, m.body = 0, 0, 0, 0, diver{}
	m.news, m.newsT = nil, 0
	m.a.bits = nil
}

// open builds an experiment.
func (m *tanking) open(no int) {
	m.fresh(uint32(no) + 7)
	q := trials[no]
	m.trial, m.no, m.back = q, no, q.Group
	m.build(q.Map)
	for _, p := range q.Kit {
		m.left = append(m.left, p.n)
	}
	m.have, m.okay = make([]int, len(q.Want)), make([]bool, len(q.Want))
	m.brush = 1
}

func (m *tanking) build(text string) {
	m.pics, m.lamps = m.q.build(text)
	m.seek()
}

// seek finds the batteries and lamps that are whole, to paint them as what they are.
func (m *tanking) seek() {
	q := m.q
	m.bats = nil
	if m.trial == nil {
		m.lamps = nil
	}
	for y := range tankH - 6 {
		for x := range tankW - 6 {
			i := q.at(x, y)
			k := q.m[i]
			if k != mtBattery && (k != mtLamp || m.trial != nil) || q.m[i-1] == k || q.m[i-gridW] == k || q.count(k, x, y, 7, 7) < 49 {
				continue
			}
			if k == mtBattery {
				m.bats = append(m.bats, [2]int{x, y})
			} else {
				m.lamps = append(m.lamps, [2]int{x, y})
			}
		}
	}
}

// free gives him the tank as he has left it.
func (m *tanking) free() {
	m.fresh(uint32(m.w.Clock.Civ))
	m.unpack(m.w.Tank)
	m.seek()
	m.own = true
}

// scene begins with something that somebody has prepared.
func (m *tanking) scene(k int) {
	m.fresh(uint32(m.w.Clock.Civ) + uint32(k))
	m.back = tankScenes[k].Back
	m.build(tankScenes[k].Map)
	m.own = true
}

// pack writes down what is in the tank: runs of the same.
func (m *tanking) pack() (l []byte) {
	q := m.q
	l = append(l, uint8(m.back), uint8(q.pull), uint8(q.wind+3))
	var n, k, v uint8
	for y := range tankH {
		for x := range tankW {
			i := q.at(x, y)
			a, b := q.m[i], q.v[i]
			switch a {
			case mtHero:
				a, b = mtNone, 0
			case mtFlower, mtConfetti:
				b = q.s[i]
			case mtSpring:
				if q.s[i] < 16 { // one that only drips
					b |= 128
				}
			case mtPlant, mtGlitch, mtAnt, mtFish, mtEmber:
			default:
				b = 0
			}
			if n > 0 && (a != k || b != v || n == 255) {
				l = append(l, n, k, v)
				n = 0
			}
			n, k, v = n+1, a, b
		}
	}
	return append(l, n, k, v)
}

func (m *tanking) unpack(l []byte) {
	q := m.q
	if len(l) < 6 {
		return
	}
	m.back = int(l[0]) % 5
	q.lean(int(l[1]) % 5)
	q.wind = clamp(int(l[2])-3, -3, 3)
	at := 0
	for i := 3; i+2 < len(l); i += 3 {
		for range l[i] {
			if at >= tankW*tankH {
				return
			}
			if k := l[i+1]; k > mtEdge && k < mtHero {
				o := q.at(at%tankW, at/tankW)
				q.put(o, k)
				switch k {
				case mtFlower, mtConfetti:
					q.s[o] = l[i+2]
				case mtSpring:
					if q.v[o] = l[i+2] & 127; q.v[o] >= mtKinds {
						q.v[o] = 0
					}
					if l[i+2] > 127 {
						q.s[o] = 1
					}
				case mtGlitch:
					if q.v[o] = l[i+2]; q.v[o] >= mtHero {
						q.v[o] = 0
					}
				case mtPlant, mtAnt, mtFish, mtEmber:
					q.v[o] = l[i+2]
				}
			}
			at++
		}
	}
}

// keep remembers his own drawing.
func (m *tanking) keep() {
	if m.own {
		m.w.Tank = m.pack()
	}
}

// Demo lets him do an experiment behind the front.
func (m *tanking) Demo() {
	m.keep()
	nice := [...]int{0, 7, 9, 15, 17, 20, 23, 24, 28, 29}
	m.open(nice[NewRand(uint64(m.w.Clock.Civ)*31+uint64(m.g.T)).N(len(nice))])
	m.demo, m.bot, m.record = true, true, false
	m.solved, m.found, m.earned, m.bag = 0, 0, 0, nil
}

// tried counts the experiments that have worked.
func (w *World) tried(group int) (n, stars int) {
	for i, q := range trials {
		if s := w.Flags["trial:"+num(i)]; s > 0 && (group < 0 || q.Group == group) {
			n++
			stars += s
		}
	}
	return
}

// trialOpen: a row begins when four of the one before have worked.
func (w *World) trialOpen(group int) bool {
	if group == 0 {
		return true
	}
	n, _ := w.tried(group - 1)
	return n >= 4
}

func (w *World) findings() (n int) {
	for i := range finds {
		n += b2i(w.Flags["find:"+num(i+1)] > 0)
	}
	return
}

func (m *tanking) nextTrial(from int) int {
	for k := range len(trials) {
		if i := mod(from+k, len(trials)); m.w.Flags["trial:"+num(i)] == 0 && m.w.trialOpen(trials[i].Group) {
			return i
		}
	}
	return -1
}

func (m *tanking) Menu() []menuLine {
	n, stars := m.w.tried(-1)
	return []menuLine{{"list", pick("Experiments", "做实验"), num(n) + "/30  ★" + num(stars)},
		{"book", pick("Notebook", "观察笔记"), num(m.w.findings()) + "/" + num(len(finds))}}
}

func (m *tanking) Choose(id string) bool {
	m.earned, m.bag, m.solved, m.found, m.before = 0, nil, 0, 0, m.w.Best["tank"]
	switch id {
	case "play":
		m.free()
		return true
	case "list":
		m.g.Push(&trialList{m: m, at: max(m.nextTrial(0), 0)})
		m.g.Sound("page")
	case "book":
		m.g.Push(&findBook{m: m})
		m.g.Sound("page")
	}
	return false
}

// ---- one tick

// Run is one sixtieth of a second.
func (m *tanking) Run(g *Game, on bool) {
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
		m.robot()
		if m.tick(); m.over > 170 || m.t > 60*50 {
			m.Demo()
		}
	case !on:
	default:
		in := g.In
		switch {
		case in.Press(KMenu) || in.any > 60*600 && !m.bot && m.over == 0:
			m.pause()
		case m.over > 80 && (in.Press(KA) || in.MHit&1 != 0):
			m.goOn()
		case m.bot:
			m.robot()
			m.tick()
		default:
			m.hands(in)
			m.tick()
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

// what is in his hand.
func (m *tanking) matter() uint8 {
	if m.trial == nil {
		return tankShelf[m.mat]
	}
	if len(m.trial.Kit) == 0 {
		return mtNone
	}
	return m.trial.Kit[m.mat].m
}

func (m *tanking) choices() int {
	if m.trial == nil {
		return len(tankShelf)
	}
	return len(m.trial.Kit)
}

func (m *tanking) choose(k int) {
	if n := m.choices(); n > 0 {
		m.mat = mod(k, n)
		m.g.Sound("tick")
	}
}

func (m *tanking) hands(in *Input) {
	u := &m.g.ui
	if m.over > 0 {
		m.pressed = false
		return
	}
	if in.MMoved || in.MHit != 0 {
		m.shelf, u.mouse = false, true
	}
	mx, my := (in.MX-tankX*2)>>1, (in.MY-tankY*2)>>1
	over := in.MIn && mx >= 0 && my >= 0 && mx < tankW && my < tankH
	dx, dy := in.Dir()
	if in.Press(KBag) {
		m.shelf = !m.shelf
		u.mouse = false
		m.g.Sound("tab")
	}
	if m.shelf {
		dx, dy = 0, 0
	}
	if m.trial != nil && m.trial.Pull && !m.shelf { // nothing to pour: the arrows turn the world
		for i, k := range [4]Btn{KDown, KLeft, KUp, KRight} {
			if in.Press(k) {
				m.turn(i)
			}
		}
		dx, dy = 0, 0
	}
	jump := false
	switch {
	case m.body.in:
		if jump = in.Press(KUp) || in.Press(KRun); in.Is(KUp) && m.body.wet > 6 {
			jump = true
		}
		m.steer(dx, dy, jump)
	case dx != 0 || dy != 0:
		u.mouse = false
		m.hold++
		v := min(150+m.hold*12, 620)
		m.x, m.y = clamp(m.x+dx*v, 0, tankW<<8-1), clamp(m.y+dy*v, 0, tankH<<8-1)
	default:
		m.hold = 0
	}
	if over && u.mouse {
		m.x, m.y = mx<<8+128, my<<8+128
	}
	if in.MHit != 0 {
		m.grab = over
	}
	pour := m.grab && over && in.MHeld&1 != 0
	wipe := m.grab && over && in.MHeld&2 != 0
	x, y := m.x>>8, m.y>>8
	if !m.shelf && !u.mouse {
		if m.hush = m.hush && in.Is(KA); !m.hush {
			pour = in.Is(KA)
		}
		wipe = in.Is(KB) || in.Is(KC)
		if b := &m.body; b.in { // from his own hands
			x, y = b.x>>8+[4]int{11, -12, 0, 0}[b.dir&1], b.y>>8-7
			x, y = clamp(x, 0, tankW-1), clamp(y, 0, tankH-1)
			if wipe {
				y = min(y+2, tankH-1)
			}
		}
	}
	m.pour(x, y, pour, wipe && m.trial == nil)
	switch {
	case in.Press(KPrev):
		m.choose(m.mat - 1)
	case in.Press(KNext):
		m.choose(m.mat + 1)
	case in.Press(KTool) || over && in.Wheel < 0:
		m.brush = mod(m.brush+1, 4)
		m.g.Sound("tick")
	case over && in.Wheel > 0:
		m.brush = mod(m.brush-1, 4)
		m.g.Sound("tick")
	case in.Press(KZ):
		m.undo()
	case in.Press(KPeek):
		m.pace()
	case in.Press(KMap) && m.trial == nil:
		m.dive()
	}
}

func (m *tanking) pace() {
	m.speed = mod(m.speed+1, 3)
	m.g.Sound("click")
}

// turn: another side is down now.
func (m *tanking) turn(pull int) {
	if pull == m.q.pull {
		return
	}
	m.remember()
	m.q.lean(pull)
	if m.begun = true; m.trial != nil {
		m.used++
	}
	m.a.quake = 8
	m.g.Sound("rumble")
}

func (m *tanking) blow(wind int) {
	m.begun = true
	m.q.wind = clamp(wind, -3, 3)
	m.g.Sound("swish")
}

// pour gives something from (lastX, lastY) to here, or takes it away.
func (m *tanking) pour(x, y int, pour, wipe bool) {
	if !pour && !wipe {
		m.pressed = false
		return
	}
	k := m.matter()
	if wipe {
		k = mtNone
	} else if k == mtNone {
		return
	}
	most := 1 << 30
	if m.trial != nil {
		if h := m.trial.Hand; h[2] > 0 && (x < h[0] || y < h[1] || x >= h[0]+h[2] || y >= h[1]+h[3]) {
			m.pressed = false
			return
		}
		if most = m.left[m.mat]; most <= 0 {
			if !m.pressed {
				m.pressed = true
				m.g.Sound("no")
			}
			return
		}
	}
	first := !m.pressed
	if first {
		m.remember()
		m.pressed, m.lastX, m.lastY = true, x, y
	}
	if k == mtBattery || k == mtLamp { // these come in one piece
		if first {
			m.place(x, y, k)
		}
		return
	}
	n := m.q.stroke(m.lastX, m.lastY, x, y, tankRadii[m.brush], k, most)
	m.lastX, m.lastY = x, y
	if m.trial != nil {
		m.left[m.mat] -= n
		m.used += n
	}
	if m.begun = true; n > 0 {
		if m.pouring > 9 {
			m.a.sound(pourSound(k), x+tankX)
			m.pouring = 0
		}
		m.doing, m.doT = pourClip(k), 26
	}
}

// place puts down a battery or a lamp.
func (m *tanking) place(x, y int, k uint8) {
	x, y = clamp(x-3, 0, tankW-7), clamp(y-3, 0, tankH-7)
	for j := range 7 {
		for i := range 7 {
			if o := m.q.at(x+i, y+j); m.q.m[o] != mtHero {
				m.q.put(o, k)
			}
		}
	}
	m.seek()
	m.begun = true
	m.a.sound("click", x+tankX)
	m.doing, m.doT = "hammer", 26
}

func pourSound(k uint8) string {
	switch phase[k] {
	case phLiquid:
		return "drip"
	case phPowder, phHeavy:
		return "step_sand"
	case phGas:
		if k == mtGas {
			return "steam"
		}
		return "sizzle"
	case phLife:
		return "pop"
	case phNone:
		return "scrub"
	}
	return "click"
}

func pourClip(k uint8) string {
	switch {
	case phase[k] == phLiquid:
		return "water"
	case k == mtFire || k == mtSpark:
		return "sparkler"
	case phase[k] == phPowder:
		return "sow"
	case phase[k] == phSolid && k < mtBattery:
		return "hammer"
	}
	return "magic"
}

// remember how it is now, to be able to go back.
func (m *tanking) remember() {
	if m.g.Blind {
		return
	}
	q := m.q
	s := tankShot{used: m.used, wet: q.wet, hurt: q.hurt, pull: q.pull, wind: q.wind, begun: m.begun, left: append([]int(nil), m.left...)}
	if len(m.shots) > 15 { // the oldest one gives its paper
		s.m, s.v, s.s = m.shots[0].m, m.shots[0].v, m.shots[0].s
		m.shots = append(m.shots[:0], m.shots[1:]...)
	}
	s.m, s.v, s.s = append(s.m[:0], q.m...), append(s.v[:0], q.v...), append(s.s[:0], q.s...)
	m.shots = append(m.shots, s)
}

func (m *tanking) undo() {
	n := len(m.shots)
	if n == 0 || m.over > 0 {
		m.g.Sound("no")
		return
	}
	s, q := m.shots[n-1], m.q
	m.shots = m.shots[:n-1]
	copy(q.m, s.m)
	copy(q.v, s.v)
	copy(q.s, s.s)
	clear(q.e)
	q.live, q.front, q.next = q.live[:0], q.front[:0], q.next[:0]
	m.used, q.wet, q.hurt, q.wind, m.begun, m.held = s.used, s.wet, s.hurt, s.wind, s.begun, 0
	q.lean(s.pull)
	copy(m.left, s.left)
	for i, k := range q.m {
		if k == mtHero {
			q.put(i, mtNone)
		}
	}
	if b := &m.body; b.in {
		if x, y, ok := m.room(b.x>>8, b.y>>8); ok {
			b.x, b.y = x<<8, y<<8
			m.stamp()
		} else {
			b.in = false
		}
	}
	m.seek()
	m.g.Sound("back")
}

// tick lets time go on in the tank.
func (m *tanking) tick() {
	m.t++
	m.pouring++
	m.newsT++
	for _, p := range []*int{&m.doT, &m.bangT, &m.body.clipT} {
		if *p > 0 {
			*p--
		}
	}
	if len(m.news) > 0 && m.newsT > 420 {
		m.news, m.newsT = m.news[1:], 0
	}
	m.a.moveBits(nil)
	if m.over > 0 {
		m.over++
		m.enjoy()
	}
	if m.trial != nil && !m.begun { // nothing happens before he begins
		return
	}
	for range [3]int{0, 1, 3}[m.speed] {
		m.q.hit = 0
		m.q.step()
		if m.body.in {
			m.knocks()
		}
	}
	if m.trial != nil && m.over == 0 {
		m.judge()
	}
}

// judge looks whether everything is as it should be, and has been so for long enough.
func (m *tanking) judge() {
	if m.t%5 != 0 || m.speed == 0 {
		return
	}
	all := true
	for i := range m.trial.Want {
		was := m.okay[i]
		m.have[i], m.okay[i] = m.q.wishes(&m.trial.Want[i], m.lamps)
		if all = all && m.okay[i]; m.okay[i] && !was && m.t > 30 && m.trial.Want[i].kind < wishDry && m.trial.Want[i].kind != wishMost {
			m.a.sound("pluck7", 120)
		}
	}
	if !all {
		m.held = 0
		return
	}
	if m.held += 5 * (1 + 2*b2i(m.speed == 2)); m.held >= m.trial.Hold {
		m.worked()
	}
}

func (m *tanking) rating() int {
	return 1 + b2i(m.used <= m.trial.Best[0]) + b2i(m.used <= m.trial.Best[1])
}

func (m *tanking) worked() {
	w := m.w
	m.over, m.stars, m.pressed = 1, m.rating(), false
	m.a.sound("fanfare", 120)
	m.doing, m.doT = "cheer", 1000
	if m.demo {
		return
	}
	m.solved++
	key := "trial:" + num(m.no)
	was := w.Flags[key]
	w.Flags[key] = max(was, m.stars)
	pay := 4 * max(m.stars-was, 0)
	if g := m.trial.Group; was == 0 {
		pay += 10 + g*5
		w.gain(6)
		if m.no%3 == 2 {
			m.get([5]string{"glass", "coal", "battery", "sapling", "chip"}[g], 1+g/3)
		}
		if n, _ := w.tried(g); n == 6 {
			m.get("u:"+trialPrizes[g], 1)
		}
	}
	if pay > 0 {
		w.earn(pay)
		m.earned += pay
	}
	m.tally()
}

// tally: what he has found out and what has worked, together.
func (m *tanking) tally() {
	n, _ := m.w.tried(-1)
	m.w.Best["tank"] = max(m.w.Best["tank"], n+m.w.findings())
}

func (m *tanking) get(id string, n int) {
	m.w.give(id, n, 0)
	if len(id) < 2 || id[1] != ':' {
		m.bag = append(m.bag, Stack{id, n, 0})
	}
}

func (m *tanking) enjoy() {
	if m.over%14 == 6 && m.over < 90 {
		x := m.a.r.In(30, 220)
		m.a.burst(x, tankY+m.a.r.In(16, 90), 16, 420, []uint8{px.Glow[2], px.Glow[8], px.Glow[5], px.Glow[4]}, 2, true)
		m.a.sound("pluck"+num([5]int{0, 4, 7, 9, 12}[m.over/14%5]), x)
	}
}

func (m *tanking) goOn() {
	if n := m.nextTrial(m.no); n >= 0 && trials[n].Group == m.trial.Group {
		m.open(n)
		m.g.Sound("page")
		return
	}
	m.over = 1000
	m.g.Push(&trialList{m: m, at: max(m.nextTrial(m.no), 0)})
	m.g.Sound("page")
}

// finds is told by the tank what has just happened for the first time.
func (m *tanking) finds(note uint8, i int) {
	if !m.record {
		return
	}
	key := "find:" + num(int(note))
	if m.w.Flags[key] > 0 {
		return
	}
	m.w.Flags[key] = m.w.Clock.Day()&0xFFFFF + 1
	m.found++
	m.earned += 3
	m.w.earn(3)
	m.tally()
	if m.news = append(m.news, int(note)-1); len(m.news) == 1 {
		m.newsT = 0
	}
	m.g.Sound("idea")
	m.doing, m.doT = "idea", 70
	if !m.g.Blind {
		x, y := i%gridW-1+tankX, i/gridW-1+tankY
		m.a.burst(x, y, 10, 260, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
	}
}

// puffs is told what is seen and heard beyond the grains.
func (m *tanking) puffs(kind string, i, n int) {
	x, y := i%gridW-1+tankX, i/gridW-1+tankY
	switch kind {
	case "boom":
		if m.bangT == 0 {
			m.bangT = 4
			m.a.sound("bang", x)
			m.a.quake = max(m.a.quake, 10)
			m.a.burst(x, y, 12, 620, []uint8{px.Glow[1], px.Glow[2], px.Glow[3]}, 2, true)
		}
		if m.doT == 0 {
			m.doing, m.doT = "scared", 50
		}
	case "star":
		m.a.sound("burst", x)
		m.a.burst(x, y, 22, 560, []uint8{px.Glow[[8]int{8, 0, 2, 7, 6, 1, 5, 3}[n&7]], px.Glow[3]}, 1, true)
	case "steam": // clay that has been fired
		m.a.sound("sizzle", x)
		for range 5 {
			m.a.spit(x+m.a.r.In(-6, 6), y+m.a.r.In(-3, 3), m.a.r.In(-40, 40), m.a.r.In(-160, -60), 0, 44, px.Grey[5], 0, 2, false)
		}
	case "crumb":
		if m.pouring > 4 {
			m.a.sound("munch", x)
		}
	}
}

func (m *tanking) pause() {
	g := m.g
	m.keep()
	l := []option{{id: "on", icon: "coffee", text: pick("Go on", "继续"), do: func() {}}}
	if m.trial != nil {
		l = append(l, option{id: "again", icon: "clock", text: pick("Start this one again", "这个重来"), do: func() { m.open(m.no) }},
			option{id: "free", icon: "paint", text: pick("Draw as he likes", "随便玩"), do: m.free})
	}
	l = append(l, option{id: "list", icon: "letter", text: pick("Experiments", "做实验"), do: func() { g.Push(&trialList{m: m, at: max(m.no, 0)}) }},
		option{id: "book", icon: "diary", text: pick("Notebook", "观察笔记"), do: func() { g.Push(&findBook{m: m}) }},
		option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
			g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
		}}, option{id: "stop", icon: "feather", text: pick("Put the lid on", "盖上盖子"), do: m.finish})
	g.sheet("tanking", pick("A breath", "歇口气"), nil, l...)
}

// finish: what has come of it.
func (m *tanking) finish() {
	w := m.w
	m.keep()
	m.still = true
	if m.solved == 0 && m.found == 0 {
		m.g.quitGame(m.info)
		return
	}
	s := pick("Found out: ", "新发现 ") + num(m.found) + pick(". Worked: ", " 条，实验成功 ") + num(m.solved) + pick(". The tank is still in one piece.", " 次。缸还是完整的。")
	v := w.reckon(m.info, w.Best["tank"], 0, append(m.bag, w.tokens(m.solved*3+m.found)...), s, func() { m.Choose("play") })
	v.coins, v.was = v.coins+m.earned, m.before
	v.menu = func() { m.g.front(m.info, m) }
}

// hang makes a painting of what is in the tank.
func (m *tanking) hang() {
	w := m.w
	if w.Daily["tank:hung"] >= 3 {
		m.g.Toast("paint", pick("Three pictures a day are enough.", "一天三幅就够啦。"))
		m.g.Sound("no")
		return
	}
	w.Daily["tank:hung"]++
	p := Painting{Name: pick("In the tank", "缸里的世界"), Day: w.Clock.Day(), Star: 2, P: m.picture()}
	w.Pictures = append(w.Pictures, p)
	w.Store["painting:"+num(len(w.Pictures)-1)] = 1
	m.g.flash = 14
	m.g.Sound("shutter")
	m.g.Toast("paint", pick("Framed. It can be hung on a wall at home.", "裱好了，可以挂到家里的墙上。"))
}

// picture is the tank seen from further away, in the colours of the palette.
func (m *tanking) picture() []byte {
	l := make([]byte, 64*44)
	back := px.Get("g_back" + num(m.back)).F[0]
	for y := range 44 {
		for x := range 64 {
			var n [9]uint8
			best, most := uint8(0), 0
			for k := range n {
				i, j := 24+x*3+k%3, 6+y*3+k/3
				if n[k] = m.shade(m.q.at(i, j), i, j); n[k] == 0 {
					n[k] = back.Get(i, j)
				}
				c := 0
				for _, o := range n[:k+1] {
					c += b2i(o == n[k])
				}
				if c > most {
					best, most = n[k], c
				}
			}
			l[y*64+x] = best
		}
	}
	return l
}

// ---- he himself in the tank

type diver struct {
	in             bool
	x, y           int // the point between his feet, 1/256 of a grain
	vx, vy, fx, fy int
	dir            int // 0 right, 1 left
	ground         bool
	wet            int
	clip           string
	clipT          int
}

func (m *tanking) stamp() {
	b, q := &m.body, m.q
	for y := range bodyH {
		for x := range bodyW {
			q.put(q.at(clamp(b.x>>8-bodyW/2+x, 0, tankW-1), clamp(b.y>>8-bodyH+1+y, 0, tankH-1)), mtHero)
		}
	}
}

func (m *tanking) wipeHim() {
	for i, k := range m.q.m {
		if k == mtHero {
			m.q.put(i, mtNone)
		}
	}
}

// room looks for a place where he fits, near a point; loose things make way.
func (m *tanking) room(x, y int) (int, int, bool) {
	for d := range 120 {
		for s := -1; s <= 1; s += 2 {
			X := x + s*d
			if X < bodyW/2 || X > tankW-bodyW/2 {
				continue
			}
			ok := true
			for j := range bodyH {
				for i := range bodyW {
					ok = ok && phase[m.q.m[m.q.at(X-bodyW/2+i, y-bodyH+1+j)]] != phSolid
				}
			}
			if ok {
				return X, y, true
			}
		}
	}
	return 0, 0, false
}

// dive: in he goes, or out again.
func (m *tanking) dive() {
	b := &m.body
	if b.in {
		m.wipeHim()
		b.in = false
		m.him.X = (b.x>>8 + tankX) << 8
		m.him.clip = nil
		m.g.Sound("hop")
		return
	}
	x, y, ok := 0, 0, false
	for d := bodyH - 1; d < tankH && !ok; d += 5 { // the first place from above
		x, y, ok = m.room(clamp(m.him.X>>8-tankX, 8, tankW-9), d)
	}
	if !ok {
		m.g.Sound("no")
		return
	}
	m.remember()
	*b = diver{in: true, x: x << 8, y: y << 8, vy: 60}
	m.stamp()
	m.him.clip = nil
	m.g.Sound("jump")
}

// shift moves him by one grain; what flows or lies loosely there hops past him.
func (m *tanking) shift(dx, dy int) bool {
	q, b := m.q, &m.body
	x, y := b.x>>8-bodyW/2, b.y>>8-bodyH+1
	n, loose := bodyW, 0
	if dx != 0 {
		n = bodyH
	}
	var to, from [bodyH]int
	for k := range n {
		var i, j int
		switch {
		case dx > 0:
			i, j = q.at(x+bodyW, y+k), q.at(x, y+k)
		case dx < 0:
			i, j = q.at(x-1, y+k), q.at(x+bodyW-1, y+k)
		case dy > 0:
			i, j = q.at(x+k, y+bodyH), q.at(x+k, y)
		default:
			i, j = q.at(x+k, y-1), q.at(x+k, y+bodyH-1)
		}
		switch phase[q.m[i]] {
		case phSolid:
			return false
		case phPowder, phHeavy, phLife:
			loose++
		}
		to[k], from[k] = i, j
	}
	if loose > 0 && (dy > 0 && q.pull == 0 || m.t%(1+loose/2) != 0) {
		return false
	}
	for k := range n {
		q.swap(to[k], from[k])
	}
	b.x += dx << 8
	b.y += dy << 8
	return true
}

// ledge tells whether there is a step that he can take, not higher than five grains.
func (m *tanking) ledge(s int) bool {
	q, b := m.q, &m.body
	x, y := b.x>>8-bodyW/2, b.y>>8-bodyH+1
	front := x + bodyW
	if s < 0 {
		front = x - 1
	}
	for h := 1; h < 6 && y-h >= 0; h++ {
		for k := range bodyW {
			if phase[q.m[q.at(x+k, y-h)]] == phSolid {
				return false
			}
		}
		ok := true
		for k := range bodyH {
			ok = ok && phase[q.m[q.at(front, y-h+k)]] != phSolid
		}
		if ok {
			return true
		}
	}
	return false
}

// steer moves him by a tick.
func (m *tanking) steer(dx, dy int, jump bool) {
	q, b := m.q, &m.body
	if m.speed == 0 && m.trial == nil { // time stands still, he does not
		q.stamp++
	}
	x, y := b.x>>8-bodyW/2, b.y>>8-bodyH+1
	b.wet = 0
	for k := range bodyH {
		b.wet += b2i(phase[q.m[q.at(x-1, y+k)]] == phLiquid) + b2i(phase[q.m[q.at(x+bodyW, y+k)]] == phLiquid)
	}
	if dx != 0 {
		b.dir = b2i(dx < 0)
	}
	if q.pull != 0 { // he has taken a balloon along
		b.vx += (dx*230 - b.vx) / 9
		b.vy += (dy*230 + px.Sin(m.a.T*2)*26>>14 - b.vy) / 9
		b.ground = false
	} else {
		top := 236 - 80*b2i(b.wet > 10)
		b.vx += clamp(dx*top-b.vx, -34, 34)
		switch {
		case jump && b.wet > 6:
			b.vy = max(b.vy-70, -520)
		case jump && b.ground:
			b.vy = -840
			b.ground = false
			m.g.Sound("hop")
		}
		if b.vy += 44; b.wet > 0 {
			b.vy += dy*60 - b.wet*3
			b.vy = b.vy * 232 >> 8
		}
		b.vy = clamp(b.vy, -1500, 900)
	}
	was := b.wet > 10
	b.fx, b.fy = b.fx+b.vx, b.fy+b.vy
	rose := false
	for abs(b.fx) >= 256 {
		s := sgn(b.fx)
		if m.shift(s, 0) {
			b.fx -= s << 8
			continue
		}
		if q.pull == 0 && !rose && (b.ground || b.wet > 0) && m.ledge(s) && m.shift(0, -1) { // up a step
			rose = true
			continue
		}
		b.fx, b.vx = 0, b.vx/2
	}
	if rose {
		b.fy, b.vy = 0, min(b.vy, 0)
	}
	land := false
	for abs(b.fy) >= 256 {
		s := sgn(b.fy)
		if !m.shift(0, s) {
			land = s > 0
			b.fy, b.vy = 0, 0
			break
		}
		b.fy -= s << 8
	}
	if land && !b.ground && q.pull == 0 {
		m.g.Sound("land")
	}
	b.ground = land || rose || b.ground && b.vy >= 0 && b.vy < 90 && b.fy < 256
	if b.wet > 10 && !was && b.vy > 200 {
		m.g.Sound("splash")
	}
	if !m.g.In.Is(KA) && !m.g.ui.mouse { // the pointer stays with him
		m.x, m.y = b.x, clamp(b.y-7<<8, 0, tankH<<8-1)
	}
}

// knocks: what the tank does to him.
func (m *tanking) knocks() {
	b, h := &m.body, m.q.hit
	switch {
	case h&hitHole != 0:
		for i, k := range m.q.m {
			if k == mtSpring {
				if x, y, ok := m.room(clamp(i%gridW-1, 8, tankW-9), clamp(i/gridW+bodyH/2, bodyH-1, tankH-1)); ok {
					m.wipeHim()
					b.x, b.y, b.vx, b.vy = x<<8, y<<8, 0, -500
					m.stamp()
					m.finds(noteTunnel, i)
					b.clip, b.clipT = "dizzy", 90
					m.g.Sound("tunnel")
				}
				return
			}
		}
		if b.clipT == 0 {
			b.vy, b.vx = -900, m.a.r.In(-300, 300)
			b.clip, b.clipT = "confused", 50
			m.g.Sound("hop")
		}
	case h&hitBoom != 0:
		b.vy, b.vx = -1100, m.a.r.In(-700, 700)
		b.clip, b.clipT = "dizzy", 80
	case b.clipT > 0:
	case h&hitZap != 0:
		b.clip, b.clipT = "zapped", 50
		m.g.Sound("zap")
	case h&hitHot != 0:
		b.vy = -760
		b.clip, b.clipT = "shock", 34
		m.g.Sound("squeak")
	}
}

// ---- who does it

// robot goes on with the way that is written down for an experiment.
func (m *tanking) robot() {
	if m.trial == nil || m.deed >= len(m.trial.Do) || m.over > 0 {
		m.pour(0, 0, false, false)
		return
	}
	d := &m.trial.Do[m.deed]
	switch d.what {
	case "wait":
		m.pour(0, 0, false, false)
	case "pull":
		m.turn(d.r)
	case "wind":
		m.blow(d.r)
	default:
		for i, p := range m.trial.Kit {
			if p.m == d.m {
				m.mat = i
			}
		}
		m.brush = d.r
		k, n := m.deedT, max(d.n-1, 1)
		x, y := d.x0+(d.x1-d.x0)*k/n, d.y0+(d.y1-d.y0)*k/n
		if d.y0 < 0 { // just above whatever lies there
			for y = 0; y < tankH-1 && open(m.q.m[m.q.at(x, y+1)]) && phase[m.q.m[m.q.at(x, y+1)]] != phLiquid; {
				y++
			}
		}
		m.x, m.y = x<<8, y<<8
		m.pour(x, y, true, false)
	}
	if m.deedT++; m.deedT >= d.n {
		m.deed, m.deedT, m.pressed = m.deed+1, 0, false
	}
}

// act: he walks along the rim to where the pointer is, or does whatever one does in a tank.
func (m *tanking) act() {
	q, b := &m.him, &m.body
	q.o = m.w.Wear
	if b.in {
		x, y := (b.x>>8+tankX)<<8, (b.y>>8+tankY+1)<<8
		moved := abs(x - q.X)
		q.X, q.Y, q.Dir = x, y, Right
		if b.dir == 1 {
			q.Dir = Left
		}
		clip := "idle"
		switch {
		case b.clipT > 0:
			clip, moved = b.clip, 0
		case m.q.pull != 0:
			clip, moved = "balloonhold", 0
		case b.wet > 14:
			clip = "swim"
		case !b.ground && b.vy < 0:
			clip, moved = "minejump", 0
		case !b.ground && b.vy > 260:
			clip, moved = "minefall", 0
		case m.doT > 0 && m.pressed:
			clip, moved = m.doing, 0
		case moved > 0:
			clip = "walk"
		}
		q.act(m.a, clip, moved)
		return
	}
	q.Y = 27 << 8
	to := clamp(m.x>>8+tankX, 14, 238) << 8
	d, moved := to-q.X, 0
	if far := 26 << 8; abs(d) > far || q.moved > 0 && abs(d) > 4<<8 {
		v := min(clamp(abs(d)/14, 120, 520), abs(d))
		q.X += sgn(d) * v
		if moved, q.Dir = v, Right; d < 0 {
			q.Dir = Left
		}
	}
	clip := "idle"
	switch {
	case m.over > 0:
		clip = "cheer"
	case moved > 0:
		clip = "walk"
	case m.doT > 0:
		clip = m.doing
	case m.a.T/220%3 == 1:
		clip = "lookdown"
	}
	q.act(m.a, clip, moved)
}
