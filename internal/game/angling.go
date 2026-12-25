package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Fishing. He stands at the edge, the camera looks into the water below him. The line is cast, the bait sinks to the depth at which the
// player holds it, a fish sees it, comes, pushes it and bites; then it is a matter of holding on and letting go.

const (
	stReady  = iota
	stCharge // the longer the key is held, the further the line will fly
	stFly
	stSink  // the bait is in the water
	stBite  // now!
	stFight // it is on the hook
	stLand  // it flies out of the water
	stCard  // and is looked at
	stLost
)

// hands is what the player does, or the robot.
type hands struct {
	hold, hit, let bool
	dx, dy         int
	quit           bool
	at, deep       int // where the mouse points to; at < 0: it does not count
}

type bubble struct{ x, y, r, t int }

// angling is the screen on which he fishes. The world goes on behind it.
type angling struct {
	w          *World
	c          *cut
	place      *Place
	from       [3]int // where he stood before
	fromAt     string
	st, t, T   int
	hx, hy     int  // the hook, 1/256 of a pixel
	pace       int  // how fast it is moved
	tipX, tipY int  // the end of the rod, 1/256
	aim        int  // the column at which the line will come down
	sunk       bool // the bait stays at its depth
	baits      []string
	bait       int
	armed      string // what hangs on the hook
	fish       []*swimmer
	junk       []*swimmer // what lies on the bottom
	who        *swimmer   // whoever is busy with the hook
	touch      int        // ticks that the hook lies on something
	window     int        // ticks in which one has to strike
	tension    int        // of the line, 0..1000
	strain     int        // how long it has been too much
	slack      int        // or nothing at all
	life       int        // the strength of the fish
	lives      int
	run, rest  int // ticks of a run that are left, and until the next one
	rx, ry     int // where it runs to
	lean       bool
	clean      bool // the rod has given way for the whole jump
	jump       int
	held       int // ticks that the key has been held
	twitch     int
	nudged     int
	next       int    // ticks until another fish comes
	luck       int    // makes a great one more likely
	cam        [2]int // where the camera looks, 1/256 of a pixel
	glides     [2]int
	bubs       []bubble
	msg        string
	msgT       int
	word       string // short praise over the water
	wordT      int
	perfect    bool // he struck at the right moment
	fresh      bool // the first of its kind
	record     bool
	grade      int // how good it is, 0..3
	coins      int
	loot       string
	caught     int
	mouse      bool
	robot      bool
	done       bool
	dollT      int
}

// waterAt tells in which water he fishes, by a point of it.
func (w *World) waterAt(x, y int) *fishery {
	id := map[string]string{"s": "sea", "h": "hot", "d": "wafer", "l": "lake", "r": "river", "p": "lotus"}[w.waterOf(x, y)]
	tx, ty := x/T8, y/T8
	switch {
	case w.here != w.land:
	case id == "lotus" && tx > 100:
		id = "basin"
	case id == "river" && tx > 104 && tx < 134 && ty < 68:
		id = "fall"
	}
	if id == "lake" && w.season() == 3 && w.nowAir().Temp < 2 {
		id = "ice"
	}
	return waterByID(id)
}

// fish: the player takes the rod, or he does it by himself.
func (w *World) fish(s *S, x, y int) {
	q, g := w.waterAt(x, y), w.g
	if !w.steered() || q == nil || g.tilt != nil || g.wipe != nil {
		w.angle(s, x, y)
		return
	}
	s.FaceTo(x, y)
	w.holdRod(s, q)
}

// holdRod: the camera turns to the water, and the player fishes until he has enough.
func (w *World) holdRod(s *S, q *fishery) {
	a := w.newAngling(q)
	defer a.over()
	a.enter(w.g)
	s.Wait(2)
	for !a.done {
		a.pose(s.A)
		s.Wait(1)
	}
	s.A.set = ""
	s.Wait(2)
}

func (w *World) newAngling(q *fishery) *angling {
	h := w.hero
	id := "water:" + q.ID
	p := w.places[id]
	if p == nil {
		p = w.buildWater(q)
		w.places[id] = p
	}
	a := &angling{w: w, c: p.Spot.Cut, place: p, fromAt: w.here.ID, next: 300, luck: 6}
	x, y := h.Px()
	a.from = [3]int{x, y, h.Dir}
	a.baits = append(a.baits, "")
	for _, b := range baitList {
		if b.ID == "coin" && w.Coins > 0 || b.ID != "coin" && w.count(b.ID) > 0 {
			a.baits = append(a.baits, b.ID)
			if b.ID == "bait" {
				a.bait = len(a.baits) - 1
			}
		}
	}
	a.armed = a.baits[a.bait]
	a.stock()
	a.scatter()
	a.reset()
	a.tipX, a.tipY = (a.c.Stand+28)<<8, (waterLine-20)<<8
	a.hang()
	a.cam = [2]int{(a.c.Stand + 46) << 8, a.c.Top << 8}
	return a
}

// enter turns the camera to the water.
func (a *angling) enter(g *Game) {
	w := a.w
	side := w.here.Side() != nil
	do := func() {
		w.goTo(a.place.ID, a.c.Stand, waterLine+8, Right)
		w.angling = a
		a.look()
		g.Push(a)
	}
	if side { // the water rises before the picture
		g.Wipe(curtainWave, do)
		g.Sound("splash")
	} else {
		g.Tilt(false, do)
	}
}

func (a *angling) close(g *Game) {
	w := a.w
	a.done = true
	g.Pop()
	do := func() {
		w.angling, w.camTo = nil, nil
		w.goTo(a.fromAt, a.from[0], a.from[1], a.from[2])
	}
	if p := w.places[a.fromAt]; p != nil && p.Side() != nil {
		g.Wipe(curtainWave, do)
	} else {
		g.Tilt(true, do)
	}
	g.Sound("back")
}

// over: whatever has ended it, he is back at his place.
func (a *angling) over() {
	w := a.w
	a.done, w.hero.pin = true, nil
	if w.angling == a {
		w.angling, w.camTo = nil, nil
		w.goTo(a.fromAt, a.from[0], a.from[1], a.from[2])
	}
}

func (a *angling) to(st int) { a.st, a.t, a.w.hero.pin = st, 0, nil }

func (a *angling) say(t Tx) { a.msg, a.msgT = t.String(), 150 }

func (a *angling) praise(t Tx) { a.word, a.wordT = t.String(), 60 }

// scatter lays something on the bottom.
func (a *angling) scatter() {
	w, c := a.w, a.c
	r := NewRand(uint64(w.Seed)*17 + uint64(w.Clock.Day())*101 + uint64(c.seed))
	put := func(id string) {
		x := r.In(c.from()+44, c.W-20)
		if c.Kind == "ice" {
			x = r.In(70, 182)
		}
		a.junk = append(a.junk, &swimmer{thing: id, x: x << 8, y: (c.floor(x) - 4) << 8, dir: 1})
	}
	if w.Daily["chest:"+c.ID] == 0 && r.P(60) {
		put("chest")
	}
	l := map[string][]string{"s": {"clam", "shell_spiral", "conch", "seaweed", "bottle"}, "l": {"boot", "bottle", "key", "gear"}, "r": {"boot", "stone", "quartz", "bottle"}, "p": {"boot", "key", "clay"}, "h": {"copper", "stone", "quartz"},
		"d": {"chip", "wire", "led", "battery"}}[c.Fish]
	for range 2 {
		if id := l[r.N(len(l))]; w.Daily["junk:"+c.ID] < 3 {
			put(id)
		}
	}
}

// ---- running

// Run lets the world go on and the fish swim.
func (a *angling) Run(g *Game, on bool) {
	w := a.w
	if g.W != w || w.hero == nil || a.done {
		a.done = true
		g.Pop()
		return
	}
	if on {
		h := hands{at: -1}
		if g.tilt != nil { // the camera is still turning
		} else if a.robot {
			h = a.machine()
		} else {
			h = a.hands(g)
		}
		if a.step(g, h); a.done {
			return
		}
		w.tick()
		if a.done { // he was called away
			return
		}
	}
	a.look()
	if g.paintWorld(w); g.skip || g.Blind {
		w.aim()
	}
	if g.tilt != nil {
		g.drawTilt()
		return
	}
	if g.skip {
		return
	}
	w.overlay(g, true)
	a.panel(g, on)
}

// hands reads the keys and the mouse.
func (a *angling) hands(g *Game) (h hands) {
	in := g.In
	h.dx, h.dy = in.Dir()
	h.at = -1
	if in.MMoved || in.MHit != 0 {
		a.mouse, g.ui.mouse = true, true
	}
	if h.dx != 0 || h.dy != 0 || in.Press(KA) {
		a.mouse = false
	}
	over, k := a.clicks(g)
	click := in.MHit&1 != 0 && !over && a.st != stCard
	h.hold = in.Is(KA) || in.MHeld&1 != 0 && a.st != stReady && a.st != stCard
	h.hit = in.Press(KA) || click || k == KA
	h.let = a.held > 0 && !h.hold
	h.quit = in.Press(KB) || in.Press(KMenu) || in.MHit&2 != 0 || k == KB
	if a.mouse && in.MIn && !over {
		h.at, h.deep = g.view.Point(in.MX, in.MY)
		if q := a.who; a.st == stFight && q != nil { // the rod leans to where the mouse is
			h.dx, h.dy = 0, 0
			if d := h.at - q.x>>8; abs(d) > 12 {
				h.dx = sgn(d)
			}
			if d := h.deep - q.y>>8; abs(d) > 12 {
				h.dy = sgn(d)
			}
		}
	}
	if d := b2i(in.Press(KNext) || k == KNext) - b2i(in.Press(KPrev) || k == KPrev) - sgn(in.Wheel); d != 0 && a.st == stReady {
		a.choose(d)
	}
	return
}

func (a *angling) choose(d int) {
	a.bait = mod(a.bait+d, len(a.baits))
	a.armed = a.baits[a.bait]
	a.w.g.Sound("tick")
}

// machine fishes by itself, for the tests.
func (a *angling) machine() (h hands) {
	h.at = -1
	switch a.st {
	case stReady:
		h.hold = a.t > 40
		h.hit = a.t%50 == 41
	case stCharge:
		h.hold = a.t < 24+hash(a.T/200, a.caught, 326)%110
	case stSink:
		q := a.who
		for _, f := range a.fish {
			if q == nil || a.who == nil && f.f != nil && abs(f.x-a.hx) < abs(q.x-a.hx) {
				q = f
			}
		}
		if q != nil && a.t > 30 {
			if d := q.y>>8 - a.hy>>8; abs(d) > 4 {
				h.dy = sgn(d)
			}
		}
		h.quit = a.t > 1500 && a.who == nil
	case stBite:
		h.hit = a.t == 8+4*(a.caught%5)
	case stFight:
		h.hold = a.tension < 740 && a.jump == 0
		if a.run > 0 {
			h.dx, h.dy = -a.rx, -a.ry
		}
	case stCard:
		h.hit = a.t > 100
	}
	h.let = a.held > 0 && !h.hold
	return
}

// reach is how far the line flies, and how deep it goes, by the rod.
func (a *angling) reach() (far, deep int) {
	l := clamp(a.w.level("rod"), 1, 3) - 1
	far = min([3]int{90, 124, 170}[l], a.c.W-a.c.from()-26)
	deep = max(min(a.c.Deep, 62), a.c.Deep*[3]int{66, 84, 100}[l]/100)
	return
}

func (a *angling) step(g *Game, h hands) {
	w, c := a.w, a.c
	a.t++
	a.T++
	a.twitch, a.nudged, a.msgT, a.wordT = max(0, a.twitch-1), max(0, a.nudged-1), max(0, a.msgT-1), max(0, a.wordT-1)
	short := h.let && a.held < 11
	if h.hold {
		a.held++
	} else {
		a.held = 0
	}
	far, _ := a.reach()
	x0 := c.from() + 12
	was := [2]int{a.hx, a.hy}
	switch a.st {
	case stReady:
		a.hang()
		switch {
		case h.quit:
			a.close(g)
			return
		case c.Kind == "ice":
			a.aim = (c.hole[0] + c.hole[1]) / 2
			if h.hit {
				a.cast()
			}
		case h.at > 0:
			if a.aim = clamp(h.at, x0, x0+far); h.hit {
				a.cast()
			}
		case h.hold && a.held > 1:
			a.to(stCharge)
			g.Sound("charge")
		}
	case stCharge:
		a.hang()
		p := a.t * 3 & 511
		if p > 256 {
			p = 512 - p
		}
		a.aim = x0 + far*p>>8
		if h.quit {
			a.to(stReady)
		} else if !h.hold {
			a.cast()
		}
	case stFly:
		const n = 26
		if a.t < 7 {
			a.hang()
			break
		}
		u := (a.t - 6) * 256 / n
		sx, sy := a.tipX>>8, a.tipY>>8+6
		a.hx = (sx<<8*(256-u) + a.aim<<8*u) >> 8
		a.hy = (sy<<8*(256-u)+c.Top<<8*u)>>8 - 26*4*u*(256-u)>>8
		if u >= 256 {
			a.hx, a.hy = a.aim<<8, (c.Top+3)<<8
			a.splash(a.aim, 5)
			a.sunk = false
			a.to(stSink)
			if n := w.Flags["told:fish"]; n < 3 {
				w.Flags["told:fish"] = n + 1
				a.say(T("Up and down: hold the bait where the fish are. A short press makes it dance.", "上下键：让饵停在鱼的高度。轻点一下，饵会抖一抖。"))
			}
		}
	case stSink:
		a.dangle(g, h, short)
	case stBite:
		a.waits(g, h)
	case stFight:
		a.fight(g, h)
	case stLand:
		a.lands(g)
	case stCard:
		if h.quit && a.t > 10 {
			a.close(g)
			return
		}
		if h.hit && a.t > 16 {
			a.again()
		}
	case stLost:
		a.hang()
		if a.t > 90 {
			a.reset()
		}
	}
	a.pace = dist(a.hx-was[0], a.hy-was[1])
	a.rod()

	n := 0
	for _, q := range a.fish {
		if q == a.who && a.st >= stFight || a.swim(q) {
			a.fish[n] = q
			n++
		} else if a.who == q {
			a.who = nil
		}
	}
	a.fish = a.fish[:n]
	if a.next--; a.next <= 0 { // somebody new
		a.next = w.rnd.In(200, 480)
		if len(a.fish) < 7+3*b2i(c.Deep > 80) {
			a.arrive(false)
		}
		if f := a.legend(); f != nil && w.Daily["great"] == 0 && w.rnd.P(a.luck) {
			w.Daily["great"] = 1
			a.bring(f, false)
			g.Sound("growl")
			w.quake = 10
			a.say(T("Something very large is passing by.", "有个很大的东西游过来了。"))
		}
	}
	a.rise()
}

// hang: the hook dangles from the end of the rod.
func (a *angling) hang() {
	a.hx = a.tipX + px.Sin(a.T*2)*3>>6
	a.hy = a.tipY + 13<<8
}

func (a *angling) cast() {
	a.to(stFly)
	a.w.g.Sound("swish")
	a.touch = 0
}

// again: the next one.
func (a *angling) again() { a.reset() }

func (a *angling) reset() {
	a.to(stReady)
	a.who = nil
	w := a.w
	if a.armed != "" && a.armed != "coin" && w.count(a.armed) == 0 || a.armed == "coin" && w.Coins == 0 { // used up
		a.baits = append(a.baits[:a.bait:a.bait], a.baits[a.bait+1:]...)
		a.bait = min(a.bait, len(a.baits)-1)
	}
	a.armed = a.baits[a.bait]
}

// eaten: the bait is gone.
func (a *angling) eaten() {
	if a.armed == "coin" {
		a.w.Coins = max(0, a.w.Coins-1)
	} else if a.armed != "" {
		a.w.take(a.armed, 1)
	}
}

// dangle: the bait is in the water, the player holds it where he likes.
func (a *angling) dangle(g *Game, h hands, short bool) {
	w, c := a.w, a.c
	_, deep := a.reach()
	x := a.hx >> 8
	low := min(c.floor(x)-1, c.Top+deep) << 8
	up, down := h.dy < 0 || a.held > 11, h.dy > 0
	if h.at >= 0 && !h.hold { // the mouse tells the depth
		if d := h.deep<<8 - a.hy; abs(d) > 600 {
			up, down = false, d > 0
			a.hy += clamp(d/6, -150, 0)
			a.sunk = true
		}
	}
	switch {
	case up:
		a.sunk = true
		a.hy -= 150
		if c.hole[1] == 0 {
			a.hx -= 76
		}
		if a.t%14 == 0 {
			g.Sound("reel")
		}
	case down:
		a.sunk = true
		if a.hy += 210; a.hy > low && c.Top+deep < c.floor(x)-3 && a.msgT < 60 {
			a.say(T("That is all the line there is. A better rod has more.", "线到头了。好一点的鱼竿，线会更长。"))
		}
	case !a.sunk:
		a.hy += 92
	default:
		a.hy += px.Sin(a.T*4) * 10 >> 14
	}
	if c.hole[1] > 0 { // through the ice it can be swung to both sides
		mid := (c.hole[0] + c.hole[1]) << 7
		a.hx = clamp(a.hx+h.dx*90, mid-56<<8, mid+56<<8)
	} else if h.dx < 0 {
		a.hx -= 100
	}
	if short {
		a.sunk = true
		a.twitch = 60
		a.hy -= 700
		g.Sound("tick")
		a.bubbles(x, a.hy>>8, 1)
		if q := a.who; q != nil && q.mood >= fmPeck {
			a.scare(q)
			a.say(T("Too early! Wait until it really bites.", "早了！等它真的咬住再提。"))
			g.Sound("splash")
		}
	}
	a.hx = max(a.hx, (c.from()+5)<<8)
	a.hy = min(a.hy, low)
	if h.quit || a.hy < (c.Top+2)<<8 {
		if q := a.who; q != nil {
			a.lose(q, 120)
		}
		a.reset()
		g.Sound("drip")
		return
	}
	if a.who != nil {
		return
	}
	for _, q := range a.junk { // something lies there
		if dist(a.hx-q.x, a.hy-q.y)>>8 < 8 {
			if a.touch++; a.touch > 36 {
				a.touch = 0
				a.who = q
				a.hooked(false)
				if q.thing == "chest" {
					a.say(T("That is heavy!", "好沉！"))
				}
			}
			return
		}
	}
	a.touch = 0
	_ = w
}

// bitten: a fish has taken the bait.
func (a *angling) bitten(q *swimmer) {
	w := a.w
	q.set(fmBite, 0)
	a.who = q
	a.window = max(22, 56-3*q.f.Hard+2*w.rank(Fishing))
	a.to(stBite)
	w.g.Sound("pop")
	w.hero.sign, w.hero.signT = "bang", 40
	a.bubbles(a.hx>>8, a.hy>>8, 4)
}

// waits: the moment in which one has to strike.
func (a *angling) waits(g *Game, h hands) {
	q := a.who
	if q == nil {
		a.to(stSink)
		return
	}
	q.steer(q.x>>8+q.dir*3, q.y>>8+4, 90)
	mx, my := q.mouth()
	a.hx, a.hy = mx<<8, my<<8
	switch {
	case h.hit:
		if a.t < 13 {
			a.praise(T("Perfect!", "漂亮！"))
		}
		a.hooked(a.t < 13)
	case a.t > a.window || h.quit:
		a.eaten()
		a.scare(q)
		a.say(T("It has eaten the bait and left. No tip.", "饵吃完就走了，也不给小费。"))
		if a.reset(); a.armed != "" && !h.quit { // the hook is empty, it has to come up
			a.to(stLost)
			a.t = 60
		}
	}
}

// hooked: it hangs.
func (a *angling) hooked(perfect bool) {
	w, q := a.w, a.who
	a.to(stFight)
	a.tension, a.strain, a.slack, a.run, a.rest, a.jump, a.lean = 440, 0, 0, 0, 26, 0, false
	a.lives = 1
	q.set(fmPull, 0)
	if q.f != nil {
		a.lives = 260 + q.f.Hard*90 + min(q.size/8, 160) + 420*b2i(q.f.Rare == 5)
		for _, o := range a.fish { // the others want to have nothing to do with it
			if o != q && dist(o.x-q.x, o.y-q.y)>>8 < 46 {
				a.scare(o)
			}
		}
	}
	if a.life = a.lives; perfect {
		a.life = a.lives * 3 / 4
	}
	if a.perfect = perfect; q.f == nil {
		a.life = 0
		q.set(fmSpent, 0)
	}
	a.who = q
	w.g.Sound("reel")
}

// dash: it runs.
func (a *angling) dash(q *swimmer) {
	r, c := a.w.rnd, a.c
	x, y := q.x>>8, q.y>>8
	a.rx, a.ry = 1, 0
	n := r.In(38, 60) + q.f.Hard*3
	m := q.f.Move
	if m == 'm' {
		m = "cdsf"[r.N(4)]
	}
	switch m {
	case 'c':
		if r.P(25) {
			a.rx, a.ry = 0, 1
		}
	case 'd':
		if n -= 14; r.P(50) {
			a.rx = -1
		}
	case 's':
		if r.P(75) {
			a.rx, a.ry = 0, 1
		}
	case 'f':
		if r.P(75) {
			a.rx, a.ry = 0, -1
		}
	}
	if a.rx < 0 && x < c.from()+34 {
		a.rx = 1
	}
	if x > c.W-24 && a.rx > 0 {
		a.rx = -1
	}
	if _, h := q.half(); a.ry > 0 && y > c.floor(x)-h-10 {
		a.rx, a.ry = 1-2*b2i(x > c.W-60), 0
	}
	a.run = n
	a.bubbles(x, y, 6)
	a.w.g.Sound("swish")
}

func (a *angling) fight(g *Game, h hands) {
	w, c, q := a.w, a.c, a.who
	if q == nil {
		a.reset()
		return
	}
	hard := 3
	if q.f != nil {
		hard = q.f.Hard
	}
	hw, hh := q.half()
	x, y := q.x>>8, q.y>>8
	if h.quit { // he lets it go
		a.lets(T("Off you go. We never saw each other.", "走吧，就当咱们没见过。"), false)
		return
	}

	// what it does
	running := a.run > 0
	if a.life > 0 && a.jump == 0 {
		if running {
			if a.run--; a.run == 0 {
				a.rest = w.rnd.In(44, 96) - hard*3
			}
		} else if a.rest--; a.rest <= 0 {
			a.dash(q)
			running = true
		}
	}
	a.lean = running && (a.rx != 0 && h.dx == -a.rx || a.ry != 0 && h.dy == -a.ry)
	if a.jump > 0 {
		a.leaps(g, h, q)
	} else {
		tx, ty := a.tipX>>8, a.tipY>>8
		d := dist(x-tx, y-ty) + 1
		fx, fy := px.Sin(q.t*6)*36>>14, 16
		switch {
		case a.life <= 0:
			fx, fy = 0, 34
		case running:
			sp := 110 + hard*24
			fx, fy = a.rx*sp, a.ry*sp
		}
		if h.hold {
			p := 170 + w.level("rod")*24
			if a.life <= 0 {
				p += 60
			} else if running {
				p = p * (70 - hard*5) / 100
			}
			fx, fy = fx+(tx-x)*p/d, fy+(ty-y)*p/d
			if a.t%12 == 0 {
				g.Sound("reel")
			}
		}
		if a.lean {
			fx, fy = fx*5/8, fy*5/8
		}
		q.vx += (fx - q.vx) / 7
		q.vy += (fy - q.vy) / 7
		if running && a.rx != 0 && a.rx != q.dir && q.turn == 0 {
			q.dir, q.turn = a.rx, turnTicks
		}
		q.t++
		a.float(q)
		top := (c.Top + hh - 1) << 8
		if c.hole[1] > 0 && (x < c.hole[0]+3 || x > c.hole[1]-3) {
			top = (c.Top + 7 + hh) << 8
		}
		if q.y < top {
			if running && a.ry < 0 && q.f != nil && !upright(q.f.ID) && c.hole[1] == 0 { // out of the water!
				a.jump, a.clean = 1, true
				q.vx, q.vy = 70, -330
				a.splash(x, 9)
				g.Sound("splash")
			} else {
				q.y, q.vy = top, 0
				if a.t%9 == 0 {
					a.splash(x, 2)
				}
			}
		}
		q.x = clamp(q.x, (c.from()+hw/2)<<8, (c.W-6)<<8)
	}
	mx, my := q.mouth()
	a.hx, a.hy = mx<<8, my<<8

	// the line
	want := 40
	switch {
	case a.jump > 0:
		want = 260 + 900*b2i(h.hold)
	case a.life <= 0:
		want = 90 + 420*b2i(h.hold)
	case h.hold && running:
		want = 610 + hard*56
	case h.hold:
		want = 420 + hard*16
	case running:
		want = 290 + hard*26
	}
	if want -= 130 * b2i(a.lean); want > 500 {
		want -= (w.level("rod") - 1) * 55
	}
	a.tension += (want - a.tension) / 22
	a.tension = clamp(a.tension+sgn(want-a.tension), 0, 1000)
	if a.tension > 860 {
		a.strain += (a.tension - 830) / 18
		if a.t%max(4, 16-a.strain/16) == 0 {
			g.Sound("tick")
		}
		if a.strain > 250 {
			g.Sound("crack")
			w.quake = 6
			a.lets(T("The line has snapped. It was a strong opinion.", "线断了。对方态度很强硬。"), true)
			return
		}
	} else {
		a.strain = max(0, a.strain-3)
	}
	if a.tension < 120 && hard > 2 && a.life > 0 {
		if a.slack++; a.slack > 140 {
			a.lets(T("The line went slack and it shook off the hook.", "线松了，它甩掉钩子跑了。"), true)
			return
		}
	} else {
		a.slack = max(0, a.slack-4)
	}
	if a.life > 0 {
		use := b2i(a.tension > 260) + b2i(a.tension > 480) + b2i(running) + 2*b2i(a.lean)
		if a.life -= use; a.life <= 0 {
			q.set(fmSpent, 0)
			a.run = 0
			g.Sound("pop")
			a.praise(T("It is tired. Reel in!", "它累了，收线！"))
		}
	}
	// here it is
	if a.jump == 0 && y < c.Top+hh+9 && (c.hole[1] == 0 && x < c.from()+hw+18 || c.hole[1] > 0 && x > c.hole[0] && x < c.hole[1]) {
		if a.life > a.lives/4 { // one last run
			a.life -= a.lives / 5
			a.dash(q)
			a.rx, a.ry = 1, b2i(c.hole[1] > 0)
			return
		}
		a.to(stLand)
		a.splash(x, 12)
		g.Sound("splash")
		q.vx, q.vy = q.x, q.y // where its flight begins
	}
}

// leaps: it jumps out of the water. Whoever gives way now, tires it.
func (a *angling) leaps(g *Game, h hands, q *swimmer) {
	c := a.c
	a.jump++
	q.x += q.vx
	q.y += q.vy
	q.vy += 14
	q.dir, q.turn = -1, 0 // the line pulls at its head
	a.clean = a.clean && !h.hold
	if _, hh := q.half(); q.vy > 0 && q.y > (c.Top+hh)<<8 {
		a.jump, a.run, a.rest = 0, 0, 40
		a.splash(q.x>>8, 10)
		g.Sound("splash")
		if a.clean {
			a.life = max(1, a.life-110)
			a.praise(T("Well given way!", "松得好！"))
		}
	}
}

// lets: it is free again.
func (a *angling) lets(t Tx, lost bool) {
	q, w := a.who, a.w
	if q.f != nil {
		a.eaten()
		a.scare(q)
		if lost {
			w.stat("lostfish")
		}
	} else {
		q.y = (a.c.floor(q.x>>8) - 4) << 8
	}
	a.who = nil
	a.say(t)
	a.reset()
	a.to(stLost)
	if !lost {
		a.t = 50
	}
}

// lands: it flies to him in an arc.
func (a *angling) lands(g *Game) {
	q, c, w := a.who, a.c, a.w
	const n = 34
	u := min(a.t*256/n, 256)
	ex, ey := c.Stand<<8, (waterLine-24)<<8
	q.x = q.vx + (ex-q.vx)*u>>8
	q.y = q.vy + (ey-q.vy)*u>>8 - 22*4*u*(256-u)>>8
	q.dir, q.turn = 1-2*(a.t/6&1), 0
	a.hx, a.hy = q.x, q.y
	if a.t%3 == 0 {
		w.spit(fDrop, q.x>>8, c.Top, max(1, c.Top-q.y>>8), w.rnd.In(-30, 30), 0, w.rnd.In(-10, 40), 9, 60, px.Water[5], 0)
	}
	if a.t >= n {
		a.award(g)
	}
}

// award: it is his.
func (a *angling) award(g *Game) {
	q, w, c := a.who, a.w, a.c
	n := 0
	for _, o := range a.fish {
		if o != q {
			a.fish[n] = o
			n++
		}
	}
	a.fish = a.fish[:n]
	a.fresh, a.record, a.coins, a.loot = false, false, 0, ""
	switch {
	case q.f != nil:
		a.eaten()
		if o := w.Found[q.f.ID]; o != nil {
			a.record = q.size > o.Max
		}
		a.grade = min(w.rnd.N(2)+b2i(a.perfect)+b2i(w.rank(Fishing) > 5 && w.rnd.P(40)), 3)
		a.fresh = w.landed(q.f, q.size, a.grade)
		a.caught++
		a.luck += 4 + 3*q.f.Rare
		w.feel(0, -4, 26+8*q.f.Rare)
		for _, o := range a.fish {
			o.known = o.known || o.f == q.f
		}
	case q.thing == "chest":
		w.Daily["chest:"+c.ID] = 1
		w.stat("chest")
		a.coins = w.rnd.In(18, 60)
		w.Coins += a.coins
		w.Count["earned"] += a.coins
		if l := []string{"pearl", "amethyst", "topaz", "geode", "conch", "fossil", "thunderglass", "battery", "record", "quartz", "sapphire", "bar_gold"}; w.Count["chest"] == 3 && !w.Looks["diver"] {
			a.loot = "look:diver"
		} else {
			a.loot = One(w.rnd, l)
		}
		w.give(a.loot, 1, 0)
		w.gain(4)
	default:
		w.day("junk:" + c.ID)
		w.add(q.thing, 1, 0)
	}
	for i, o := range a.junk {
		if o == q {
			a.junk = append(a.junk[:i], a.junk[i+1:]...)
			break
		}
	}
	if a.fresh || q.thing == "chest" {
		g.Sound("fanfare")
	} else {
		g.Sound("happy")
	}
	a.to(stCard)
}

// landed: a fish goes into the bag and into the book.
func (w *World) landed(f *Fish, size, q int) bool {
	w.add(f.ID, 1, q)
	fresh := w.find(f.ID, size)
	w.day("fish")
	w.stat("fish")
	w.train(Fishing, f.Rare)
	if size >= 700 && !strings.Contains(f.Where, "s") && w.fragment("fish") {
		w.thinks(T("There is something in its belly. It hums.", "它肚子里有东西，会嗡嗡响。"))
	}
	return fresh
}

// ---- how it looks

// pose tells him what to do with his body.
func (a *angling) pose(h *Actor) {
	set, dir := "rodhold", Right
	switch a.st {
	case stCharge:
		set = "rodback"
	case stFly:
		set = "rodcast"
	case stSink:
		if q := a.who; q != nil && q.mood >= fmLook {
			set = "rodwatch"
		} else if a.t > 700 {
			set = "rodbored"
		}
	case stBite:
		set = "rodbang"
	case stFight:
		if set = "rodpull"; a.tension > 700 || a.jump > 0 {
			set = "rodstrain"
		} else if a.held == 0 {
			set = "rodgive"
		}
	case stLand:
		set = "rodland"
	case stCard:
		if set, dir = "rodproud", Front; a.t < 70 && (a.fresh || a.coins > 0) {
			set = "rodshow"
		}
	case stLost:
		set = "rodlost"
	}
	if h.set != set {
		h.set, h.clip = set, nil
	}
	h.Dir = dir
}

// rod moves the end of the rod: it is swung, it nods, it bends.
func (a *angling) rod() {
	x, y := a.c.Stand+8, waterLine-3
	dx, dy := 20, -17
	switch a.st {
	case stCharge:
		dx, dy = -16, -19
	case stFly:
		if a.t < 5 {
			dx, dy = -18, -16
		} else {
			dx, dy = 25, -10
		}
	case stSink:
		dx, dy = 22, -14+2*b2i(a.nudged > 4)-3*b2i(a.twitch > 48)
	case stBite:
		dx, dy = 22, -7+a.t/5&1
	case stFight:
		b := a.tension / 80
		dx, dy = 21-b/3, -18+b
		if a.lean {
			dx += -6 * a.rx
			dy += -3 * a.ry
		}
		if a.tension > 860 && a.t&2 == 0 {
			dy++
		}
	case stLand, stCard:
		dx, dy = 12, -20
	}
	a.tipX += ((x+dx)<<8 - a.tipX) / 4
	a.tipY += ((y+dy)<<8 - a.tipY) / 4
}

// look leads the camera.
func (a *angling) look() {
	w, c := a.w, a.c
	x, y := c.Stand+46, c.Top
	switch a.st {
	case stCharge:
		x += (a.aim - c.from()) / 4
	case stFly:
		x = max(x, a.hx>>8-20)
	case stSink, stBite, stFight:
		x, y = max(x, a.hx>>8-24), max(y, a.hy>>8-4)
	case stLand, stCard:
		x, y = c.Stand+42, c.Top-12 // room for what he says over the fish
	}
	if c.hole[1] > 0 {
		x = c.Stand + 16
	}
	vw, vh := 160, 90
	x, y = clamp(x, vw/2, c.W-vw/2), clamp(y, vh/2, a.place.H-vh/2)
	for i, t := range [2]int{x << 8, y << 8} {
		glide(&a.cam[i], &a.glides[i], t, 12)
	}
	w.camTo = &[2]int{a.cam[0] >> 8, a.cam[1] >> 8}
	w.camX, w.camY, w.fine = w.camTo[0], w.camTo[1], [2]int{a.cam[0] >> 4, a.cam[1] >> 4}
}

func (a *angling) bubbles(x, y, n int) {
	for range n {
		if len(a.bubs) < 90 {
			a.bubs = append(a.bubs, bubble{(x + a.w.rnd.In(-3, 3)) << 8, (y + a.w.rnd.In(-3, 3)) << 8, 1 + a.w.rnd.N(3), a.w.rnd.N(256)})
		}
	}
}

// rise lets the bubbles go up, and new ones come from the bottom.
func (a *angling) rise() {
	c := a.c
	if a.T%23 == 0 && c.Kind != "die" {
		k := a.T / 23 % 5
		x := c.from() + 20 + hash(k, c.seed, 327)%max(1, c.W-c.from()-30)
		a.bubbles(x, c.floor(x)-1, 1)
	}
	if q := a.who; q != nil && a.st == stFight && a.run > 0 && a.T%5 == 0 {
		a.bubbles(q.x>>8-q.dir*6, q.y>>8, 1)
	}
	n := 0
	for _, b := range a.bubs {
		b.t++
		b.y -= 60 + b.r*22
		b.x += px.Sin(b.t*5)*30>>14 + c.Flow*2
		if b.y > (c.Top+2)<<8 {
			a.bubs[n] = b
			n++
		}
	}
	a.bubs = a.bubs[:n]
}

// splash throws drops up from the surface.
func (a *angling) splash(x, n int) {
	w, r := a.w, a.w.rnd
	for range n {
		w.spit(fDrop, x+r.In(-3, 3), a.c.Top, 2, r.In(-70, 70), 0, r.In(50, 90+n*12), 9, 80, px.Water[4+r.N(2)], 0)
	}
	w.soundAt("splash", x, a.c.Top)
	a.bubbles(x, a.c.Top+5, min(n, 7))
}

// draw puts the fish and the hook into the water.
func (a *angling) draw(v *View) {
	for _, q := range a.junk {
		if q != a.who || a.st < stFight {
			q.draw(v, a.c, a.T)
		}
	}
	for _, q := range a.fish {
		if q != a.who {
			q.draw(v, a.c, a.T)
		}
	}
	if a.st != stCard && a.st != stLand && a.st < stFight {
		a.hook(v)
	}
	if q := a.who; q != nil && a.st != stCard && a.st != stLand {
		q.draw(v, a.c, a.T)
	}
}

// hook and bait.
func (a *angling) hook(v *View) {
	x, y := a.hx>>8, a.hy>>8
	o := px.Opt{Lit: 170}
	v.Put(bead(px.Grey[6], 1, 3), x, y, o)
	v.Put(bead(px.Grey[5], 1, 1), x-1, y+1, o)
	k := map[byte]uint8{'w': px.Pink[3], 'g': px.Gold[4], 'b': px.Red[4], 'm': px.Orange[4], 'l': px.Glow[6], 'c': px.Gold[5], 'p': px.Green[4], 'h': px.Red[3], '$': px.Gold[5]}[tasteOf(a.armed)]
	if k == 0 {
		return
	}
	e := px.Sin(a.T*7) >> 14
	v.Put(bead(k, 2, 2), x+b2i(e > 0), y+3, o)
	v.Put(bead(px.Lighter[k], 1, 1), x+b2i(e > 0)-1, y+2, o)
	if tasteOf(a.armed) == 'l' {
		v.Light(Glow{X: x, Y: y, R: 18, Col: px.RGB(140, 255, 200), A: 110}, false, nil)
	}
}

// stick is the rod itself, drawn right after him.
type stick struct{ a *angling }

// Feet of the rod are his.
func (s stick) Feet() (int, int) { return s.a.c.Stand, waterLine + 9 }

// Draw paints the rod: a curve that is stiff near his claw and soft at its end. What flies to him is drawn here, too.
func (s stick) Draw(v *View) {
	a := s.a
	if a.st != stCard {
		x0, y0 := (a.c.Stand+7)<<8, (waterLine-2)<<8
		if a.st == stCharge || a.st == stFly && a.t < 6 {
			x0, y0 = (a.c.Stand+4)<<8, (waterLine-8)<<8
		}
		bend := 0
		if a.st == stFight {
			bend = a.tension
		} else if a.st == stBite {
			bend = 500
		}
		dx, dy := a.tipX-x0, a.tipY-y0
		cx, cy := x0+dx/2-bend, y0+dy/2-bend*3 // the middle lies higher when it bends
		const n = 26
		for i := range n + 1 {
			u := i * 256 / n
			x := ((x0*(256-u)+cx*u)>>8*(256-u) + (cx*(256-u)+a.tipX*u)>>8*u) >> 16
			y := ((y0*(256-u)+cy*u)>>8*(256-u) + (cy*(256-u)+a.tipY*u)>>8*u) >> 16
			c := px.Wood[4]
			switch {
			case i < 5:
				c = px.Red[3]
			case i > n-2:
				c = px.Red[4]
			case i > n*2/3:
				c = px.Wood[5]
			}
			w := 1 + b2i(i < 12)
			v.Dot(x, y, w, w, c)
		}
		if a.st != stLand { // the reel
			v.Dot(x0>>8+1, y0>>8+1, 2, 2, px.Grey[4])
		}
	}
	if q := a.who; q != nil && a.st == stLand {
		q.draw(v, a.c, a.T)
	}
	if a.st == stReady || a.st == stCharge || a.st == stFly || a.st == stLost {
		a.hook(v)
	}
	if q := a.who; q != nil && a.st == stCard { // it lies on his claws
		p, m := px.Get("d_chest_open").F[0], (*px.Map)(nil)
		switch {
		case q.f != nil:
			l := picOfFish(q.f, grownTo(q.f, q.size))
			p, m = l.f[(a.T/9)&3*b2i(a.t < 60)], l.m
		case q.thing != "chest":
			p, m = picOf(q.thing)
		}
		if p != nil {
			o := *p
			o.AX, o.AY = p.W/2, p.H
			v.Put(&o, a.c.Stand, waterLine-11-min(3, a.t/4)-b2i(a.T/25&1 == 0), px.Opt{Map: m, Lit: 230})
			a.w.hero.pin = &[3]int{a.c.Stand, waterLine, 14 + p.H} // whatever he says about it stands above it
		}
	}
}

// front paints what is thinner than everything else: the line, bubbles, dust in the water, the ring to which the line will fly.
func (a *angling) front(v *View) {
	st, c := v.S, a.c
	white := px.RGB(240, 246, 250)
	top := v.SY(c.Top) * 2
	// what drifts in the water
	if c.Kind != "die" {
		for i := range 46 {
			h := hash(i, 1, 328)
			x := mod(h*7+a.T*(2+i%3+abs(c.Flow)*3)*sgn(2*c.Flow+1)/9-v.X*v.Zoom>>7, W)
			y := mod(hash(i, 2, 328)*5+px.Sin(a.T/3+h)*9>>14-v.Y*v.Zoom>>7, H)
			if y > top+8 {
				st.Drop(x, y, 2, 2, px.Mix(c.tones[0], white, 90), 60+h>>4&63, 9999)
			}
		}
	}
	for _, b := range a.bubs {
		x, y, r := v.FX(b.x), v.FY(b.y), b.r+1
		col := px.Mix(c.tones[0], white, 140)
		if r < 3 {
			st.Drop(x, y, 2*r-1, 2*r-1, col, 170, 9999)
			continue
		}
		st.Drop(x-r+2, y-r, 2*r-4, 2, col, 190, 9999)
		st.Drop(x-r+2, y+r-2, 2*r-4, 2, col, 150, 9999)
		st.Drop(x-r, y-r+2, 2, 2*r-4, col, 170, 9999)
		st.Drop(x+r-2, y-r+2, 2, 2*r-4, col, 170, 9999)
		st.Drop(x-r+2, y-r+2, 2, 2, white, 220, 9999)
	}
	if a.st == stCard {
		return
	}
	// where the line will come down
	if a.st == stCharge || a.st == stReady && a.mouse && c.hole[1] == 0 {
		x, y := v.SX(a.aim)*2, top
		k := 10 + px.Sin(a.T*5)*3>>14
		for _, e := range [4][3]int{{-k, 0, 8}, {k - 8, 0, 8}, {-k + 6, -4, 2*k - 12}, {-k + 6, 4, 2*k - 12}} {
			st.Drop(x+e[0], y+e[1], e[2], 2, px.RGB(255, 244, 190), 230, 9999)
		}
		sx, sy := v.FX(a.tipX), v.FY(a.tipY)
		for i := 1; i < 12; i++ {
			u := i * 256 / 12
			st.Drop((sx*(256-u)+x*u)>>8, (sy*(256-u)+y*u)>>8-90*4*u*(256-u)>>16, 2, 2, white, 60+i*9, 9999)
		}
	}
	// the line
	x0, y0, x1, y1 := v.FX(a.tipX), v.FY(a.tipY), v.FX(a.hx), v.FY(a.hy)
	sag, col, al := 10, white, 170
	switch a.st {
	case stFight:
		sag = max(0, (260-a.tension)/6)
		switch {
		case a.tension > 860 && a.T&4 == 0:
			col, al = px.RGB(255, 90, 80), 256
		case a.tension > 700:
			col, al = px.RGB(255, 210, 120), 230
		}
	case stFly:
		sag = -12
	case stBite, stLand:
		sag = 0
	case stReady, stCharge, stLost:
		sag = 0
	}
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		u := i * 256 / n
		x := x0 + (x1-x0)*i/n - sag*4*u*(256-u)>>17
		y := y0 + (y1-y0)*i/n + sag*4*u*(256-u)>>16
		w := 1 + b2i(a.st == stFight)
		k := al
		if y > top {
			k = al * 3 / 4
		}
		st.Drop(x, y, w, w, col, k, 9999)
	}
}
