package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The repair shop: on the desk lies a board, in front of it sits he, beside him stands what somebody has brought. When every lamp has what it
// wants, the thing works again.

const (
	wireS    = 20 // the size of a piece
	wireTurn = 8  // ticks of a quarter turn
	wireBeat = 24
)

const (
	wireJobs = iota // what the neighbours have brought
	wireDay         // one a day
	wireOn          // one after the other
)

type wireStep struct {
	i, dir int
	first  bool // the first turn of a move
}

type wireHands struct {
	dx, dy     int
	cell       int // where the pointer is, -1: nowhere
	turn       int // 1 to the right, -1 to the left
	undo, hint bool
}

type wiring struct {
	g    *Game
	w    *World
	a    *arena
	info *gameInfo
	him  puppet
	pics map[int]*px.Pic

	q         *circuit
	since     []int // for every side: the tick at which one sees the current there; 0: there is none
	mode, no  int
	seed      uint64
	demo, bot bool
	still     bool
	cx, cy    int
	gx, gy    int // where the corners are, 1/16
	t         int
	moves     int
	par       int
	last      int
	steps     []wireStep
	shine     int
	angry     int
	over      int // ticks since it works
	stars     int
	hints     int
	hint      int // ticks for which a piece glows
	hintAt    int
	shake     int // ticks for which a piece shakes its head
	shakeAt   int
	news      []int
	newsT     int
	paw       int // ticks since somebody reached for a piece
	pawAt     int
	pawEnd    bool
	doing     string // what he does, and how long
	doT       int
	earned    int
	bag       []Stack
	solvedNow int
	before    int // how many there were when he began
}

func newWiring(g *Game) Screen {
	return &wiring{g: g, w: g.W, a: g.newArena(), info: gameByID("circuit"), pics: map[int]*px.Pic{}}
}

// open lays a board on the desk.
func (m *wiring) open(mode, no int) {
	w := m.w
	*m = wiring{g: m.g, w: w, a: m.a, info: m.info, pics: m.pics, mode: mode, no: no, seed: m.seed, earned: m.earned, bag: m.bag, solvedNow: m.solvedNow, before: m.before, last: -1}
	var p *wirePlan
	seed := uint64(no) + 1
	switch mode {
	case wireJobs:
		p = boardOf(no/10, no%10)
	case wireDay:
		d := w.Clock.Day()
		p, seed = boardOf(mod(d, 6), 7), 900_000+uint64(d)
	default:
		seed += m.seed
		p = boardOf(NewRand(seed).N(6), min(3+no/2, 10))
	}
	m.q = makeBoard(seed, p)
	m.par = m.q.wrong()
	m.since = make([]int, len(m.q.v))
	for i, v := range m.q.v {
		m.since[i] = b2i(v != 0)
	}
	m.cx, m.cy = m.q.W/2, m.q.H/2
	m.gx, m.gy = m.cx*wireS*16, m.cy*wireS*16
	m.him = newPuppet(w.Wear)
	m.him.X, m.him.Y, m.him.Dir = 24<<8, 168<<8, Right
	m.a.bits, m.a.r = nil, NewRand(seed)
	m.shine, _, _, m.angry = m.q.lamps()
}

// Demo lets him repair something behind the front.
func (m *wiring) Demo() {
	r := NewRand(uint64(m.w.Clock.Civ)*31 + uint64(m.g.T))
	m.earned, m.bag, m.solvedNow = 0, nil, 0
	m.open(wireJobs, r.In(1, 4)*10+r.In(3, 9))
	m.demo, m.bot = true, true
}

// repaired counts what he has repaired so far.
func (w *World) repaired(ch int) (n, stars int) {
	for i := range wireOrders {
		if s := w.Flags["wire:"+num(i)]; s > 0 && (ch < 0 || i/10 == ch) {
			n++
			stars += s
		}
	}
	return
}

// wireOpen: a chapter begins when six of the one before are done.
func (w *World) wireOpen(ch int) bool {
	if ch == 0 {
		return true
	}
	n, _ := w.repaired(ch - 1)
	return n >= 6
}

// nextJob gives the first thing after a number that still waits, or -1.
func (m *wiring) nextJob(from int) int {
	for k := range len(wireOrders) {
		if i := mod(from+k, len(wireOrders)); m.w.Flags["wire:"+num(i)] == 0 && m.w.wireOpen(i/10) {
			return i
		}
	}
	return -1
}

func (m *wiring) Menu() []menuLine {
	w := m.w
	n, stars := w.repaired(-1)
	day := wireChapters[mod(w.Clock.Day(), 6)].String() + "  +60"
	if w.Daily["wire:paid"] > 0 {
		day = pick("done", "已完成")
	}
	l := []menuLine{{"list", pick("Repair slips", "修理单"), num(n) + "/60  ★" + num(stars)}, {"daily", pick("Today's board", "今日电路"), day}}
	if n >= 6 {
		l = append(l, menuLine{"on", pick("Without end", "修个没完"), pick("best ", "最多连修 ") + num(w.Flags["wire:row"])})
	}
	return l
}

func (m *wiring) Choose(id string) bool {
	m.earned, m.bag, m.solvedNow, m.before = 0, nil, 0, m.w.Best["circuit"]
	switch id {
	case "play":
		n := m.nextJob(0)
		if n < 0 { // everything has been repaired
			m.g.Push(&wireList{m: m})
			return false
		}
		m.open(wireJobs, n)
		m.intro()
	case "list":
		m.g.Push(&wireList{m: m, at: max(m.nextJob(0), 0)})
		m.g.Sound("page")
		return false
	case "daily":
		m.open(wireDay, 0)
		m.intro()
	case "on":
		m.seed = uint64(m.w.Clock.Civ)*77 + uint64(m.g.T)
		m.open(wireOn, 0)
	}
	return true
}

// ---- one tick

// Run is one sixtieth of a second.
func (m *wiring) Run(g *Game, on bool) {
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
		if m.step(m.think()); m.over > 200 {
			m.Demo()
		}
	case !on:
	default:
		in := g.In
		switch {
		case in.Press(KMenu) || in.Press(KB) || in.any > 60*300 && !m.bot && m.over == 0:
			m.pause()
		case m.over > 80 && (in.Press(KA) || in.MHit&1 != 0):
			m.goOn()
		case m.bot:
			m.step(m.think())
		default:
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

func (m *wiring) hands(in *Input) (h wireHands) {
	h.cell = -1
	for i, k := range [4]Btn{KUp, KRight, KDown, KLeft} {
		if in.Rep(k) {
			h.dx, h.dy = [4]int{0, 1, 0, -1}[i], [4]int{-1, 0, 1, 0}[i]
		}
	}
	if x, y := m.origin(); in.MIn && (in.MMoved || in.MHit != 0 || in.Wheel != 0) {
		if cx, cy := in.MX/2-x, in.MY/2-y; cx >= 0 && cy >= 0 && cx < m.q.W*wireS && cy < m.q.H*wireS {
			h.cell = cy/wireS*m.q.W + cx/wireS
		}
	}
	over := h.cell >= 0
	switch {
	case in.Press(KA) || in.Press(KNext) || over && in.MHit&1 != 0 || over && in.Wheel < 0:
		h.turn = 1
	case in.Press(KPrev) || over && in.MHit&2 != 0 || over && in.Wheel > 0:
		h.turn = -1
	}
	h.undo, h.hint = in.Press(KZ), in.Press(KTool)
	return
}

func (m *wiring) step(h wireHands) {
	m.t++
	for _, p := range []*int{&m.hint, &m.shake, &m.doT} {
		if *p > 0 {
			*p--
		}
	}
	m.a.moveBits(nil)
	if m.newsT++; len(m.news) > 0 && m.newsT > 540 {
		m.news, m.newsT = m.news[1:], 0
	}
	stopped := false
	for i := range m.q.c {
		if p := &m.q.c[i]; p.turn > 0 {
			if p.turn--; p.turn == 0 {
				stopped = true
			}
		}
	}
	if stopped {
		m.current()
	}
	if m.over > 0 {
		m.over++
		m.enjoy()
		return
	}
	if h.cell >= 0 {
		m.cx, m.cy = h.cell%m.q.W, h.cell/m.q.W
	} else if h.dx != 0 || h.dy != 0 {
		m.cx, m.cy = mod(m.cx+h.dx, m.q.W), mod(m.cy+h.dy, m.q.H)
		m.a.sound("tick", 200)
	}
	at := m.cy*m.q.W + m.cx
	switch {
	case h.turn != 0:
		m.turn(at, h.turn)
	case h.undo:
		m.undo()
	case h.hint:
		m.help()
	}
	m.reachFor()
	if m.beats() && m.t%wireBeat == 0 {
		m.drum()
	}
}

// turn turns a piece or moves a switch.
func (m *wiring) turn(i, dir int) {
	p := &m.q.c[i]
	x, y := m.middle(i)
	switch {
	case p.k == chSwitch:
		p.on = !p.on
		m.a.sound("click", x)
		m.a.burst(x, y, 4, 200, []uint8{px.Glow[2]}, 1, true)
	case p.turns():
		p.rot = (p.rot + uint8(dir)) & 3
		p.turn, p.way = wireTurn, int8(dir)
		m.a.sound("reel", x)
	default:
		if p.k != chNone {
			m.shake, m.shakeAt = 16, i
			m.a.sound("no", x)
		}
		return
	}
	first := i != m.last
	if first {
		m.moves++
	}
	m.last = i
	m.steps = append(m.steps, wireStep{i, dir, first})
	if m.doing, m.doT = "solder", 50; m.paw > 0 && m.paw < 60 && m.pawAt == i { // shoo!
		m.paw, m.pawEnd = 61, true
		m.a.sound("cat", x)
	}
	m.current()
}

func (m *wiring) undo() {
	n := len(m.steps)
	if n == 0 {
		return
	}
	q := m.steps[n-1]
	m.steps = m.steps[:n-1]
	if p := &m.q.c[q.i]; p.k == chSwitch {
		p.on = !p.on
	} else {
		p.rot = (p.rot - uint8(q.dir)) & 3
		p.turn, p.way = wireTurn, int8(-q.dir)
	}
	if q.first {
		m.moves--
		m.last = -1
	}
	m.cx, m.cy = q.i%m.q.W, q.i/m.q.W
	m.a.sound("back", 200)
	m.current()
}

// help points at a piece that is not as it should be.
func (m *wiring) help() {
	best, near := -1, 1<<30
	for i := range m.q.c {
		if p := &m.q.c[i]; !p.right() {
			d := abs(i%m.q.W-m.cx) + abs(i/m.q.W-m.cy)
			for e := range 4 { // where the current already is
				if j := m.q.beside(i, e); j >= 0 && m.q.v[j*4+opposite(e)] != 0 {
					d -= 20
				}
			}
			if d < near {
				near, best = d, i
			}
		}
	}
	if best < 0 {
		return
	}
	m.hints++
	m.hint, m.hintAt = 150, best
	m.cx, m.cy = best%m.q.W, best/m.q.W
	m.a.sound("idea", 200)
	m.doing, m.doT = "idea", 80
}

// current lets it flow again and looks what has become of the lamps.
func (m *wiring) current() {
	m.q.flow()
	shine, _, _, angry := m.q.lamps()
	if shine > m.shine {
		m.a.sound("pluck"+num([5]int{0, 4, 7, 9, 12}[min(shine-1, 4)]), 200)
	}
	if angry > m.angry {
		m.a.sound("cat", 200)
		m.doing, m.doT = "shock", 70
	}
	m.shine, m.angry = shine, angry
	for i, v := range m.q.v {
		switch {
		case v == 0:
			m.since[i] = 0
		case m.since[i] == 0: // it runs along the wires
			m.since[i] = m.t + 1 + int(max(m.q.when[i], 0))*2
		}
	}
	if m.q.done() && m.over == 0 {
		m.solved()
	}
}

func (m *wiring) beats() bool {
	for i := range m.q.c {
		if p := &m.q.c[i]; p.k == chSource && p.val != yellow && p.val != blue {
			return true
		}
	}
	return false
}

// drum: on every beat one hears the lamps that shine as they should.
func (m *wiring) drum() {
	b, n := m.t/wireBeat%4, 0
	for i := range m.q.c {
		if p := &m.q.c[i]; p.k == chLamp && p.val != 0 {
			if m.q.content(i) && p.val>>b&0x11 != 0 {
				x, _ := m.middle(i)
				m.a.sound([6]string{"kick", "hat", "pluck7", "snare", "pluck12", "pluck4"}[n%6], x)
			}
			n++
		}
	}
}

// reachFor: now and then the cat plays with a piece. Whoever touches the piece in time keeps it.
func (m *wiring) reachFor() {
	if m.paw > 0 {
		if m.paw++; m.paw == 60 {
			if p := &m.q.c[m.pawAt]; p.turns() {
				p.rot = (p.rot + 1) & 3
				p.turn, p.way = wireTurn, 1
				x, _ := m.middle(m.pawAt)
				m.a.sound("bonk", x)
				m.doing, m.doT = "facepalm", 90
				m.last = -1
				m.current()
			}
		}
		if m.paw > 90 {
			m.paw = -1 // once is enough
		}
		return
	}
	if m.paw < 0 || m.t < 60*22 || m.t%600 != 0 || m.mode == wireJobs && m.no < 20 || !m.a.r.P(30) {
		return
	}
	for range 40 {
		if i := m.a.r.N(len(m.q.c)); m.q.c[i].turns() && m.q.c[i].right() && !m.q.c[i].loose {
			m.paw, m.pawAt, m.pawEnd = 1, i, false
			m.a.sound("meow", 280)
			return
		}
	}
}

// rating gives the stars that he would get now; limit: how often he may still touch something without losing one.
func (m *wiring) rating() int {
	n := 1 + b2i(m.moves <= m.limit(2)) + b2i(m.moves <= m.limit(3))
	if m.hints > 0 {
		n = min(n, 2)
	}
	return n
}

func (m *wiring) limit(stars int) int {
	if stars > 2 {
		return m.par + 2 + m.par/5
	}
	return m.par + 5 + m.par*3/5
}

// solved: everything shines.
func (m *wiring) solved() {
	w := m.w
	m.over = 1
	m.stars = m.rating()
	m.a.sound("fanfare", 200)
	m.doing, m.doT = "cheer", 1000
	m.news, m.paw = nil, 0
	if m.demo {
		return
	}
	m.solvedNow++
	w.stat("boards")
	pay := 0
	switch m.mode {
	case wireJobs:
		key := "wire:" + num(m.no)
		was := w.Flags[key]
		w.Flags[key] = max(was, m.stars)
		if pay = 4 * max(m.stars-was, 0); was == 0 {
			pay += 8 + m.no/10*4
			if m.no%2 == 1 {
				m.get([6]string{"wire", "led", "battery", "gear", "magnet", "chip"}[m.no/2%6], 1+m.no/30)
			}
			if f := w.folkOf(wireOrders[m.no].Who); f != nil && w.Friends[f.def.ID] != nil {
				w.befriend(f, 2)
			}
			w.gain(5)
			ch := m.no / 10
			if n, _ := w.repaired(ch); n == 10 {
				m.get("u:"+[6]string{"lights", "neon", "lamp_lava", "trainset", "printer3d", "jukebox"}[ch], 1)
			}
			n, _ := w.repaired(-1)
			w.Best["circuit"] = max(w.Best["circuit"], n)
			if n >= 12 {
				w.fragment("board")
			}
		}
	case wireDay:
		if w.Daily["wire:paid"] == 0 {
			w.Daily["wire:paid"] = 1
			pay = 60
			m.get("chip", 1)
		}
	default:
		pay = 5 + m.no + 2*m.stars
		w.Flags["wire:row"] = max(w.Flags["wire:row"], m.no+1)
	}
	if pay > 0 {
		w.earn(pay)
		m.earned += pay
	}
}

func (m *wiring) get(id string, n int) {
	m.w.give(id, n, 0)
	if len(id) < 2 || id[1] != ':' {
		m.bag = append(m.bag, Stack{id, n, 0})
	}
}

// enjoy: the current runs through everything once more, and the lamps answer one after the other.
func (m *wiring) enjoy() {
	n := 0
	for i := range m.q.c {
		if p := &m.q.c[i]; p.k == chLamp && p.val != 0 {
			if m.over == 18+n*7 {
				x, y := m.middle(i)
				m.a.burst(x, y, 9, 420, []uint8{px.Glow[2], px.Glow[3], px.Glow[1]}, 2, true)
				m.a.sound("pluck"+num([5]int{0, 4, 7, 9, 12}[n%5]), x)
			}
			n++
		}
	}
	if m.over == 40 {
		m.a.burst(66, 150, 22, 520, []uint8{px.Glow[2], px.Glow[3], px.Glow[8], px.Glow[5]}, 2, true)
		m.a.sound("magic", 66)
	}
	if m.beats() && m.over%wireBeat == 0 {
		m.t = m.over
		m.drum()
	}
}

// goOn: the next one, please.
func (m *wiring) goOn() {
	switch m.mode {
	case wireJobs:
		if n := m.nextJob(m.no); n >= 0 {
			if n/10 != m.no/10 { // another chapter: he may choose
				m.over = 1000
				m.g.Push(&wireList{m: m, at: n})
				return
			}
			m.open(wireJobs, n)
			m.intro()
			m.g.Sound("page")
			return
		}
		m.finish()
	case wireDay:
		m.finish()
	default:
		m.open(wireOn, m.no+1)
		m.g.Sound("page")
	}
}

// intro explains the parts that he has never seen.
func (m *wiring) intro() {
	l := map[int]bool{}
	for i := range m.q.c {
		p := &m.q.c[i]
		switch {
		case p.k == chSource && p.val != yellow && p.val != blue:
			l[wpClock] = true
		case p.k == chSource && p.val == blue:
			l[wpBlue] = true
		case p.k == chSource:
			l[wpBattery] = true
		case p.k == chLamp && p.val == 0:
			l[wpCat] = true
		case p.k == chLamp && p.val&0x0F != 0 && p.val&0xF0 != 0:
			l[wpBoth] = true
		case p.k == chTwin:
			l[wpTwin] = true
		case p.k >= chSwitch && p.k <= chXor:
			l[wpSwitch+int(p.k-chSwitch)] = true
		}
	}
	for k := range wireParts {
		if key := "wire:met:" + num(k); l[k] && m.w.Flags[key] == 0 {
			m.w.Flags[key] = 1
			m.news = append(m.news, k)
		}
	}
	m.newsT = 0
}

func (m *wiring) pause() {
	g := m.g
	l := []option{{id: "on", icon: "coffee", text: pick("Go on", "接着修"), do: func() {}},
		{id: "undo", icon: "clock", text: pick("Start this one again", "这块重来"), do: func() { m.open(m.mode, m.no) }}}
	if m.mode == wireJobs {
		l = append(l, option{id: "list", icon: "letter", text: pick("Repair slips", "修理单"), do: func() { g.Push(&wireList{m: m, at: m.no}) }})
	}
	l = append(l, option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
		g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
	}}, option{id: "stop", icon: "feather", text: pick("Close the shop", "打烊"), do: m.finish})
	g.sheet("wiring", pick("A breath", "歇口气"), nil, l...)
}

// finish: how many work again.
func (m *wiring) finish() {
	w := m.w
	m.still = true
	if m.solvedNow == 0 {
		m.g.front(m.info, m)
		return
	}
	n, _ := w.repaired(-1)
	word := pick("Repaired today: ", "这次修好了 ") + num(m.solvedNow) + pick(". No screws left over. Almost.", " 件。螺丝一颗没剩。差不多。")
	v := w.reckon(m.info, n, 0, append(m.bag, w.tokens(m.solvedNow*3)...), word, func() {
		if k := m.nextJob(0); k >= 0 {
			m.Choose("play")
		} else {
			m.Choose("on")
		}
	})
	v.coins, v.was = v.coins+m.earned, m.before
	v.menu = func() { m.g.front(m.info, m) }
}

// ---- the robot: it knows how it should be, and goes where the current already is

func (m *wiring) think() (h wireHands) {
	h.cell = -1
	if m.over > 0 || m.t%7 != 0 || m.t < 30 {
		return
	}
	best, near := -1, 1<<30
	for i := range m.q.c {
		p := &m.q.c[i]
		if p.right() || p.turn > 0 {
			continue
		}
		d := (abs(i%m.q.W-m.cx) + abs(i/m.q.W-m.cy)) * 3
		for e := range 4 {
			if j := m.q.beside(i, e); j >= 0 && m.q.v[j*4+opposite(e)] != 0 {
				d -= 8
			}
		}
		if d < near {
			near, best = d, i
		}
	}
	if best < 0 {
		return
	}
	x, y := best%m.q.W, best/m.q.W
	switch {
	case x != m.cx:
		h.dx = sgn(x - m.cx)
	case y != m.cy:
		h.dy = sgn(y - m.cy)
	default:
		h.turn = 1
		if p := &m.q.c[best]; p.same((p.rot+3)&3, p.sol) {
			h.turn = -1
		}
	}
	return
}

// act moves him.
func (m *wiring) act() {
	clip := m.doing
	if m.doT == 0 {
		clip = "sitdrink"
		switch k := m.a.T / 200 % 5; {
		case m.angry > 0:
			clip = "scared"
		case k == 1:
			clip = "think"
		case k == 3:
			clip = "lookr"
		}
	}
	m.him.o = m.w.Wear
	m.him.act(m.a, clip, 0)
}
