package game

import (
	"math/bits"
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The night stall. In the evening he stands behind the counter at the square and cooks what he has grown, caught and collected. Guests do
// not name a dish, they say what they feel like: something hot, something from the sea. Every dish on tonight's board carries such words.
// He puts it on a fire, takes it off in time and brings it while it is still steaming.

// ---- what a dish is like

const (
	fvHot = 1 << iota
	fvCool
	fvSweet
	fvSpicy
	fvSea
	fvVeg
	fvSoup
	fvDrink
	fvCrisp
	fvBig
	fvMild
	fvRich
	fvAll = fvRich<<1 - 1
)

type flavour struct {
	Name Tx // on the stamp: one sign in Chinese
	Say  Tx // how a guest puts it
	Col  uint8
	Ink  uint8
}

var flavours []flavour

// savours: dishes that are not what their recipe makes one think.
var savours = map[string]int{"jam": fvSweet, "candyapple": fvSweet | fvCrisp, "starjelly": fvSweet | fvCool, "pudding": fvSweet | fvMild | fvRich, "eggdish": fvRich | fvHot, "bread": fvCrisp | fvMild, "toast": fvCrisp | fvRich, "popcorn": fvCrisp | fvSweet,
	"onigiri": fvSea | fvMild, "sandwich": fvVeg | fvBig, "skewer": fvVeg | fvSpicy | fvCrisp, "tangyuan": fvSweet | fvSoup | fvHot, "bakedpotato": fvSweet | fvHot | fvMild, "coldtofu": fvCool | fvMild | fvVeg, "gingerbread": fvSweet | fvCrisp,
	"mooncake": fvSweet | fvRich, "stirfry": fvVeg | fvSpicy | fvHot, "noodlesoup": fvSoup | fvSpicy | fvHot | fvBig, "pickles": fvVeg | fvCrisp | fvSpicy, "grilledfish": fvSea | fvHot | fvCrisp, "pancakes": fvSweet | fvRich | fvBig}

func setStall() {
	c := px.Wood[8]
	flavours = []flavour{
		{T("hot", "热"), T("something warm", "想吃口热的"), px.Red[3], c}, {T("cool", "凉"), T("something cool", "想吃点凉的"), px.Blue[4], c}, {T("sweet", "甜"), T("something sweet", "想吃甜的"), px.Pink[1], c}, {T("spicy", "辣"), T("something with fire in it", "想吃辣的"), px.Orange[1], c},
		{T("sea", "鲜"), T("something from the water", "想吃水里的"), px.Sea[2], c}, {T("green", "素"), T("something green", "想吃素的"), px.Green[3], c}, {T("soup", "汤"), T("something to spoon", "想喝口汤"), px.Gold[1], c}, {T("drink", "饮"), T("something to drink", "渴了"), px.Purple[3], c},
		{T("crisp", "脆"), T("something that cracks", "想吃脆的"), px.Stone[2], c}, {T("filling", "饱"), T("a lot of it", "想吃饱"), px.Ink[3], c}, {T("gentle", "淡"), T("something gentle", "想吃清淡的"), px.Wood[6], px.Ink[1]}, {T("rich", "香"), T("something rich", "想吃香的"), px.Indigo[2], c},
	}
	for _, l := range strings.Split(strings.TrimSpace(stallText), "\n") {
		if f := strings.Split(l, "|"); len(f) == 4 {
			stallWords[f[0]+"|"+f[1]] = append(stallWords[f[0]+"|"+f[1]], T(f[2], f[3]))
		} else {
			panic("stall: " + l)
		}
	}
}

func savourOf(d *Dish) (m int) {
	if m = savours[d.ID]; m != 0 {
		return
	}
	need := func(l string) bool {
		for _, n := range d.Need {
			if strings.Contains(" "+l+" ", " "+n.Tag+" ") {
				return true
			}
		}
		return false
	}
	add := func(on bool, f int) {
		if on {
			m |= f
		}
	}
	add(d.Kind == "drink", fvDrink)
	add(need("sugar sweet fruit berry honey choco apple strawberry starfruit orange grape chestnut"), fvSweet)
	add(need("fishy shrimp seaweed"), fvSea)
	add(need("hot spice"), fvSpicy)
	add(need("egg milk cheese yogurt butter"), fvRich)
	add(m&(fvSea|fvSweet) == 0 && need("veg tomato corn pumpkin eggplant potato carrot mush herb leafy tofu"), fvVeg)
	add(strings.HasPrefix(d.ID, "soup_") || strings.Contains(" stew hotpot noodlesoup eggnoodles congee porridge siliconsoup ", " "+d.ID+" "), fvSoup)
	add(d.How == "deep" || d.How == "bake" && !strings.HasPrefix(d.ID, "cake_") || d.ID == "salad", fvCrisp)
	add(d.Food >= 280, fvBig)
	add(d.Buff == "calm", fvMild)
	cool := d.Buff == "cool" || need("cold") || d.How == "blend" || d.How == "toss" && !need("rice bread")
	add(cool, fvCool)
	add(!cool && (d.Buff == "warm" || d.How == "boil" || d.How == "steam" || d.How == "brew"), fvHot)
	if m == 0 {
		m = fvRich
	}
	for _, f := range [...]int{fvBig, fvMild, fvRich, fvHot} { // no more than four
		if ones(m) > 4 {
			m &^= f
		}
	}
	return
}

func ones(m int) int { return bits.OnesCount(uint(m)) }

// ---- the fire

type cooker struct {
	Pic   string
	Done  int // ticks until it is just right
	Wide  int // how long before and after that it is still good; 0: nothing burns
	Sound string
}

var cookers = map[string]cooker{"fry": {"l_fry", 300, 42, "sizzle"}, "boil": {"l_boil", 440, 74, "bubble"}, "steam": {"l_steam", 400, 70, "steam"}, "bake": {"l_bake", 500, 54, "oven"},
	"deep": {"l_deep", 250, 34, "sizzle"}, "brew": {"l_brew", 220, 0, "pour"}, "toss": {"l_toss", 130, 0, "stir"}, "blend": {"l_blend", 110, 0, "blend"}}

const (
	ckRaw = iota
	ckNearly
	ckGood
	ckPerfect
	ckOver
	ckBurnt
)

// burner is one of the fires on the hearth.
type burner struct {
	dish *Dish
	part serving
	t    int
	c    cooker
	wide int
	pop  int // ticks since something fell in
}

// state tells how far it is.
func (b *burner) state() int {
	if b.wide == 0 {
		if b.t < b.c.Done {
			return ckRaw
		} else if b.t < b.c.Done+300 {
			return ckPerfect
		}
		return ckGood
	}
	switch d := b.t - b.c.Done; {
	case d < -b.wide*2:
		return ckRaw
	case d < -b.wide:
		return ckNearly
	case abs(d) <= b.wide/3:
		return ckPerfect
	case d <= b.wide:
		return ckGood
	case d <= b.wide*2+90:
		return ckOver
	}
	return ckBurnt
}

// long: at the end of the scale everything is black.
func (b *burner) long() int { return b.c.Done + b.wide*2 + 90 }

// ---- the board

// serving is one plate: out of his own bag, or brought by Pagu.
type serving struct {
	paid int     // what Pagu has got for it
	back []Stack // what goes back into the bag if nobody wants it
	q    int
	made bool // it was cooked before and only has to become warm
}

type slip struct {
	d     *Dish
	taste int
	l     []serving
	pop   int
}

// pull takes one of a thing out of the bag, the plainest first, and tells how good it was.
func (w *World) pull(id string) (q int, ok bool) {
	at := -1
	for i, s := range w.Bag {
		if s.ID == id && (at < 0 || s.Q < w.Bag[at].Q) {
			at = i
		}
	}
	if at < 0 {
		return 0, false
	}
	q = w.Bag[at].Q
	w.drop(at, 1)
	return q, true
}

// plate takes what one plate of a dish needs out of the bag.
func (w *World) plate(d *Dish) (p serving, ok bool) {
	if q, ok := w.pull(d.ID); ok {
		return serving{back: []Stack{{d.ID, 1, q}}, q: q, made: true}, true
	}
	pot := w.gather(d)
	for _, id := range pot {
		q, _ := w.pull(id)
		p.back = append(p.back, Stack{id, 1, q})
		p.q += q
	}
	if len(pot) == 0 {
		return p, false
	}
	p.q /= len(pot)
	return p, true
}

// stallPlan is a line on the board: which dish, how many of it.
type stallPlan struct {
	ID string
	N  int
}

// ownPlates counts how many plates of every dish the bag gives; the dishes share what is in it.
func (w *World) ownPlates(l []stallPlan) []int {
	bag := w.Bag
	w.Bag = slices.Clone(bag)
	defer func() { w.Bag = bag }()
	n := make([]int, len(l))
	for i, q := range l {
		for n[i] < q.N {
			if _, ok := w.plate(dishByID[q.ID]); !ok {
				break
			}
			n[i]++
		}
	}
	return n
}

// plateCost: what Pagu takes for the things for one plate.
func plateCost(d *Dish) int { return max(2, d.Price*55/100) }

// ---- how well the stall is known

var fameSteps = [5]int{25, 80, 180, 340, 600}

func (w *World) fame() (level int) {
	for _, n := range fameSteps {
		level += b2i(w.Count["fame"] >= n)
	}
	return
}

var stallUps = []upgrade{
	{"stove", "coal", T("Fires", "灶眼"), [3]Tx{T("A third fire.", "多一个灶眼，一共三个。"), T("A fourth. His claws will need a plan.", "第四个灶眼。钳子得排个班了。"), T("Thick pans. Everything stays just right a little longer.", "厚底锅。每道菜恰到好处的时间都长一点。")}, [3]int{120, 320, 700}},
	{"seats", "wood", T("Seats", "座位"), [3]Tx{T("A fourth stool.", "第四把凳子。"), T("A fifth, from the workshop. It wobbles kindly.", "第五把，工坊做的，会友好地晃一晃。"), T("A sixth. Now it is a crowd.", "第六把。这就算热闹了。")}, [3]int{100, 280, 600}},
	{"board", "book", T("The board", "菜牌"), [3]Tx{T("Room for a fifth dish.", "能挂第五道菜。"), T("Room for a sixth.", "能挂第六道菜。"), T("Tidy shelves: Pagu's deliveries cost a third less.", "货架理好了：帕古送的货便宜三分之一。")}, [3]int{90, 240, 480}},
	{"lamps", "lantern", T("Lanterns", "灯笼"), [3]Tx{T("Warmer light. Guests wait a little longer.", "灯光更暖，客人愿意多等一会儿。"), T("One sees them from the station. More guests.", "从车站就能看见，客人更多。"), T("Nobody looks at the clock any more.", "再也没人看表了。")}, [3]int{80, 220, 450}},
}

func (m *stalling) up(id string) int {
	if m.demo {
		return 2
	}
	return clamp(m.w.up("stall", id), 0, 3)
}

// ---- an evening

const (
	stBench   = 104 << 8 // where he puts a dish on the counter
	stFloor   = 178
	stHearth  = 140
	stCounter = 96
)

const (
	dsCome uint8 = iota
	dsWait
	dsEat
	dsGo
)

// diner is a guest.
type diner struct {
	def       *dinerDef
	seat      int
	x, t      int // 1/256 of a pixel; ticks in this state
	st        uint8
	wish      int   // what it should be like
	dish      *Dish // or exactly this
	pat, most int
	got       *served
	mood      int
	mark      string // what stands over the head
	say       string
	sayT      int
	nap       int
	top       int  // where the head is in the picture
	right     bool // came from the right, and leaves that way
	step      int
}

// served is a dish that has left the fire.
type served struct {
	d     *Dish
	part  serving
	taste int
	state int
	age   int
}

// tossed: something flies from one place to another.
type tossed struct {
	icon           string
	x0, y0, x1, y1 int
	t, n           int
	land           func()
}

type stallHands struct {
	dx   int
	act  bool
	drop bool
	pick int // 1..6
	kind int // where the pointer sends him: 1 a guest, 2 a fire
	to   int
}

type stalling struct {
	g           *Game
	w           *World
	a           *arena
	info        *gameInfo
	him         puppet
	r           *Rand
	demo, bot   bool
	still, hush bool

	slips []slip
	fire  []burner
	seats []int
	l     []*diner
	air   []tossed
	x, v  int
	load  *served
	kind  int // what the pointer has told him: 1 a guest, 2 a fire, 3 a place
	to    int
	sel   int // the slip that is chosen with Q and R

	age, long int
	next      int
	rush      int // so many come at once
	rain      bool
	coins     int
	shown     int // the number on the till
	guests    int
	loved     int
	chain     int
	most      int
	fame      int
	cost      int
	calm      int // percent, how slowly patience ends
	trend     int // what many feel like tonight
	closing   int
	learned   string
	things    []Stack
	doing     string
	doT       int
	word      string
	wordT     int
	wordCol   uint8
	seen      map[string]int
}

func newStalling(g *Game) Screen {
	return &stalling{g: g, w: g.W, a: g.newArena(), info: gameByID("stall")}
}

// open begins an evening with a board.
func (m *stalling) open(l []slip, demo bool) {
	w := m.w
	*m = stalling{g: m.g, w: w, a: m.a, info: m.info, demo: demo, bot: demo, hush: true, slips: l, x: 160 << 8, calm: 100, next: 70, seen: map[string]int{}, r: NewRand(uint64(w.Clock.Civ)*131 + uint64(m.g.T))}
	o := w.Wear
	if !w.festiveNow() || o.Hat == "" && o.Suit == "" { // for a feast he keeps on what he wears
		if k := LookOf("chef"); k != nil {
			o = k.Outfit
			o.Skin = w.Wear.Skin
		}
	}
	m.him = newPuppet(o)
	m.him.Y, m.him.Dir = stFloor<<8, Front
	m.fire = make([]burner, min(2+m.up("stove"), 4))
	for i := range m.fire {
		m.fire[i].dish = nil
	}
	n := min(3+m.up("seats"), 6)
	for i := range n {
		m.seats = append(m.seats, 160+(i*2-n+1)*24)
	}
	m.rain = w.nowAir().Rain > 60
	m.trend, _ = w.appetite()
	m.long = m.evening()
	if m.up("lamps") > 0 {
		m.calm = 80
	}
	if m.up("lamps") > 2 {
		m.calm = 62
	}
	m.a.bits = nil
	m.rush = -1
	if m.long > 60*100 && m.r.P(70) {
		m.rush = m.long*45/100 + m.r.N(m.long/4)
	}
}

// evening tells for how many ticks guests come: by day not so long, and only once a day the whole time.
func (m *stalling) evening() int {
	if h := m.w.Clock.Min(); m.w.Daily["stall"] > 0 {
		return 60 * 90
	} else if h > 360 && h < 1020 {
		return 60 * 110
	}
	return 60*140 + 60*12*m.w.fame()
}

func (m *stalling) fireX(i int) int { return 160 + (i*2-len(m.fire)+1)*33 }

func (m *stalling) at(seat int) *diner {
	for _, q := range m.l {
		if q.seat == seat && q.st != dsGo {
			return q
		}
	}
	return nil
}

func (m *stalling) plates() (n int) {
	for i := range m.slips {
		n += len(m.slips[i].l)
	}
	return
}

func (m *stalling) step(h stallHands) {
	m.age++
	for _, p := range []*int{&m.doT, &m.wordT} {
		if *p > 0 {
			*p--
		}
	}
	for i := range m.slips {
		m.slips[i].pop = max(m.slips[i].pop-1, 0)
	}
	if d := m.coins - m.shown; d > 0 {
		m.shown += max(1, d/12)
	}
	m.a.moveBits(nil)
	if m.load != nil {
		m.load.age++
	}
	m.obey(h)
	m.burn()
	m.come()
	n := 0
	for _, q := range m.l {
		if m.mind(q) {
			m.l[n] = q
			n++
		}
	}
	m.l = m.l[:n]
	n = 0
	for _, q := range m.air {
		if q.t++; q.t < q.n {
			m.air[n] = q
			n++
		} else if q.land != nil {
			q.land()
		}
	}
	m.air = m.air[:n]
	over := m.age > m.long
	if !over && m.plates() == 0 && m.load == nil && m.idleFires() == len(m.fire) && m.age > 200 {
		over = true
		for _, q := range m.l { // the board is empty; nobody is angry about it
			if q.st == dsWait && q.got == nil && q.t > 60 {
				q.st, q.t, q.mood, q.mark = dsGo, 0, 2, "dots"
				q.words("gone", m)
			}
		}
	}
	if over && len(m.l) == 0 {
		if m.closing++; m.closing == 80 && !m.demo {
			m.finish()
		}
	}
}

func (m *stalling) idleFires() (n int) {
	for i := range m.fire {
		n += b2i(m.fire[i].dish == nil)
	}
	return
}

// obey: he walks, throws things into pans, takes, brings.
func (m *stalling) obey(h stallHands) {
	switch {
	case h.dx != 0:
		m.kind = 0
	case h.kind > 0:
		m.kind, m.to = h.kind, h.to
	}
	dx := h.dx
	if m.kind > 0 && dx == 0 {
		x := m.to
		switch m.kind {
		case 1:
			x = m.seats[min(m.to, len(m.seats)-1)]
		case 2:
			x = m.fireX(m.to)
		}
		if d := x<<8 - m.x; abs(d) < 700 {
			if m.kind < 3 {
				m.use(m.kind, m.to)
			}
			m.kind, h.act = 0, false
		} else {
			dx = sgn(d)
		}
	}
	m.v += clamp(dx*620-m.v, -90, 90)
	if dx == 0 {
		m.v = m.v * 200 / 256
	}
	m.x = clamp(m.x+m.v, 20<<8, 300<<8)
	if h.pick > 0 {
		m.start(h.pick - 1)
	}
	if h.act {
		if k, i := m.target(); k > 0 {
			m.use(k, i)
		} else if m.load == nil && m.sel < len(m.slips) {
			m.start(m.sel)
		}
	}
	if h.drop && m.load != nil {
		m.eat()
	}
}

// target finds what is in front of him: with a dish on his head a guest, otherwise a fire.
func (m *stalling) target() (kind, i int) {
	best := 30 << 8
	if m.load != nil {
		for s, x := range m.seats {
			if q := m.at(s); q != nil && q.st == dsWait && q.got == nil {
				if d := abs(x<<8 - m.x); d < best {
					best, kind, i = d, 1, s
				}
			}
		}
		return
	}
	for k := range m.fire {
		if m.fire[k].dish != nil {
			if d := abs(m.fireX(k)<<8 - m.x); d < best {
				best, kind, i = d, 2, k
			}
		}
	}
	return
}

func (m *stalling) use(kind, i int) bool {
	if kind == 1 {
		q := m.at(i)
		if q == nil || q.st != dsWait || m.load == nil {
			return false
		}
		m.serve(q)
		return true
	}
	return m.take(i)
}

// start puts a dish on a fire that is free, the nearest one.
func (m *stalling) start(i int) bool {
	if i < 0 || i >= len(m.slips) {
		return false
	}
	s := &m.slips[i]
	m.sel = i
	if len(s.l) == 0 {
		m.shout(pick("Sold out", "卖完了"), px.Wood[7])
		m.a.sound("no", 160)
		return false
	}
	at, best := -1, 1<<30
	for k := range m.fire {
		if d := abs(m.fireX(k)<<8 - m.x); m.fire[k].dish == nil && d < best {
			at, best = k, d
		}
	}
	if at < 0 {
		m.shout(pick("Every fire is taken", "灶眼都占着"), px.Wood[7])
		m.a.sound("no", 160)
		return false
	}
	p := s.l[0]
	s.l = s.l[1:]
	s.pop = 14
	m.lend()
	c := cookers[s.d.How]
	b := &m.fire[at]
	*b = burner{dish: s.d, part: p, t: -24, c: c, wide: c.Wide}
	if c.Wide > 0 {
		b.wide = c.Wide - min(s.d.Price/12, 6)
		if !m.demo {
			b.wide += m.w.rank(Cooking) * 2
		}
		if m.up("stove") > 2 {
			b.wide += 14
		}
	}
	if p.made { // it only has to become warm
		b.c.Done, b.wide = 110, 0
	}
	x := m.fireX(at)
	var l []string
	for _, n := range s.d.Need {
		l = append(l, tagIcon(n.Tag))
	}
	if p.made {
		l = []string{s.d.ID}
	} else if len(p.back) > 0 {
		l = l[:0]
		for _, k := range p.back {
			l = append(l, k.ID)
		}
	}
	for k, id := range l[:min(len(l), 4)] {
		m.air = append(m.air, tossed{icon: id, x0: m.slipX(i), y0: 30, x1: x + (k-1)*4, y1: stHearth - 12, t: -k * 5, n: 26, land: func() {
			b.pop = 10
			m.a.sound("chop", x)
			if k == 0 {
				m.a.sound(c.Sound, x)
			}
			m.a.burst(x, stHearth-14, 3, 160, []uint8{px.Wood[7], px.Grey[6]}, 1, false)
		}})
	}
	m.a.sound("swish", m.slipX(i))
	m.doing, m.doT = "point", 20
	return true
}

func (m *stalling) slipX(i int) int { return 160 + (i*2-len(m.slips)+1)*47/2 }

// burn lets the fires do their work.
func (m *stalling) burn() {
	for i := range m.fire {
		b := &m.fire[i]
		if b.dish == nil {
			continue
		}
		was := b.state()
		b.t++
		b.pop = max(b.pop-1, 0)
		now, x := b.state(), m.fireX(i)
		if now != was {
			switch now {
			case ckPerfect:
				m.a.sound("bell", x)
			case ckOver:
				m.a.sound("steam", x)
			case ckBurnt:
				m.a.sound("no", x)
			}
		}
		if m.age%50 == i*11 && now < ckBurnt {
			m.a.sound(b.c.Sound, x)
		}
		if m.g.Blind || b.t < 0 {
			continue
		}
		y := stHearth - 22
		switch {
		case now == ckPerfect && m.age%6 == 0:
			m.a.spit(x+m.a.r.In(-13, 13), y+m.a.r.In(-4, 8), 0, -70, 0, 26, px.Glow[2], px.Glow[3], 0, true)
		case now >= ckOver && m.age%(7-now) == 0:
			m.a.spit(x+m.a.r.In(-9, 9), y, m.a.r.In(-30, 30), -m.a.r.In(90, 170), -1, 60, [2]uint8{px.Grey[3], px.Ink[2]}[now-ckOver], 0, 2, false)
		case b.c.Wide > 0 && b.t > b.c.Done/3 && m.age%14 == i*3:
			m.a.spit(x+m.a.r.In(-9, 9), y, m.a.r.In(-20, 20), -m.a.r.In(60, 110), 0, 50, px.Grey[6], 0, 1, false)
		}
	}
}

// take: off the fire and onto his head.
func (m *stalling) take(i int) bool {
	b := &m.fire[i]
	if b.dish == nil || b.t < 0 || m.load != nil {
		return false
	}
	s, x := b.state(), m.fireX(i)
	if s == ckRaw && (b.wide == 0 || b.t < b.c.Done*6/10) {
		m.shout(pick("Not yet", "还早"), px.Wood[7])
		m.a.sound("no", x)
		return false
	}
	l := [6]Tx{ckRaw: T("Raw", "还生着"), ckNearly: T("A little early", "早了一点"), ckGood: T("Good", "不错"), ckPerfect: T("Just right!", "恰到好处！"), ckOver: T("A little late", "过了一点"), ckBurnt: T("Charcoal", "成炭了")}
	m.shout(l[s].String(), [6]uint8{px.Wood[7], px.Wood[7], px.Grey[7], px.Gold[5], px.Orange[2], px.Red[4]}[s])
	m.load = &served{d: b.dish, part: b.part, taste: savourOf(b.dish), state: s}
	if s == ckPerfect {
		m.a.sound("star", x)
		m.a.burst(x, stHearth-18, 10, 330, []uint8{px.Glow[2], px.Glow[3], px.Glow[1]}, 1, true)
	} else {
		m.a.sound("clink", x)
	}
	b.dish = nil
	m.doing, m.doT = "hold", 14
	return true
}

// eat: what nobody wants he eats himself.
func (m *stalling) eat() {
	d := m.load
	m.load = nil
	m.doing, m.doT = "gobble", 60
	m.a.sound("munch", m.x>>8)
	m.shout(pick("Quality control", "品控"), px.Wood[7])
	if !m.demo && d.state != ckBurnt {
		m.w.feel(d.d.Food/4, 0, 2)
	}
}

func (m *stalling) shout(s string, col uint8) { m.word, m.wordT, m.wordCol = s, 60, col }

// serve: the dish flies to the guest.
func (m *stalling) serve(q *diner) {
	d := m.load
	m.load = nil
	if k := m.thief(q, d); k != nil {
		q = k
	}
	q.got = d
	x := m.seats[q.seat]
	m.doing, m.doT = "serve", 26
	m.a.sound("swish", x)
	m.air = append(m.air, tossed{icon: d.d.ID, x0: m.x >> 8, y0: stFloor - 40, x1: x, y1: stBench>>8 - 6, n: 18, land: func() { m.judge(q) }})
}

// thief: whoever sits beside a hungry cat should look after the fish.
func (m *stalling) thief(q *diner, d *served) *diner {
	if d.taste&fvSea == 0 || q.def.ID == "kernel" || d.state == ckBurnt {
		return nil
	}
	for _, s := range [2]int{q.seat - 1, q.seat + 1} {
		if k := m.at(s); k != nil && k.def.ID == "kernel" && k.st == dsWait && k.got == nil && m.r.P(45) {
			k.words("steal", m)
			q.mark = "query"
			m.a.sound("meow", m.seats[s])
			return k
		}
	}
	return nil
}

// judge: the guest looks at the plate.
func (m *stalling) judge(q *diner) {
	d := q.got
	if q.st != dsWait {
		return
	}
	q.st, q.t, q.nap = dsEat, 0, 0
	m.a.sound("clink", m.seats[q.seat])
	hit, all := ones(q.wish&d.taste), ones(q.wish)
	switch {
	case d.state == ckBurnt && q.def.Habit != "any":
		q.mood = 0
	case q.def.Habit == "any":
		q.mood = 3
	case q.def.Habit == "sits":
		if q.mood = 1; d.taste&fvDrink != 0 {
			q.mood = 4
		}
	case q.dish != nil:
		if q.mood = 1; q.dish == d.d {
			q.mood = 3
		}
	case hit == all:
		q.mood = 3
	case hit > 0 && q.def.Habit != "critic":
		q.mood = 2
	default:
		q.mood = 1
	}
	if q.mood > 1 && d.taste&q.def.Hate != 0 && q.dish == nil {
		q.mood = b2i(hit == all)
		m.know(q.def, "h", d.taste&q.def.Hate)
	}
	if q.mood == 3 && q.def.Habit != "any" && (d.state == ckPerfect || d.state == ckGood && d.age < 240 && q.pat*2 > q.most) {
		q.mood = 4
	} else if q.mood > 1 && (d.state < ckGood || d.state == ckOver) {
		q.mood--
	}
	m.know(q.def, "t", q.wish)
	key := [5]string{"no", "meh", "ok", "yes", "love"}[q.mood]
	q.mark = [5]string{"anger", "sweat", "dots", "note", "heart"}[q.mood]
	if d.state == ckBurnt && q.mood == 0 {
		key = "coal"
	}
	q.words(key, m)
	m.a.sound([5]string{"growl", "sip", "munch", "happy", "cheer"}[q.mood], m.seats[q.seat])
	if q.mood >= 3 {
		m.chain++
		m.most = max(m.most, m.chain)
	} else {
		m.chain = 0
	}
	if q.mood == 4 {
		m.loved++
		m.a.burst(m.seats[q.seat], 80, 12, 300, []uint8{px.Pink[3], px.Pink[4], px.Red[4]}, 2, false)
		if m.chain > 1 {
			m.shout(num(m.chain)+pick(" in a row", " 连"), px.Pink[4])
		}
	}
}

// know writes down what a guest has asked for.
func (m *stalling) know(d *dinerDef, kind string, f int) {
	if m.demo {
		return
	}
	for i := range flavours {
		if f>>i&1 != 0 {
			m.w.Flags["guest:"+d.ID+":"+kind+num(i)] = 1
		}
	}
}

// ---- the guests

// come: somebody walks up to the counter.
func (m *stalling) come() {
	if m.age > m.long || m.plates() == 0 {
		return
	}
	if m.age == m.rush && !m.demo {
		m.shout(pick("The train is here!", "火车到站了！"), px.Gold[5])
		m.a.sound("train", 300)
		m.next = 0
	}
	if m.next--; m.next > 0 {
		return
	}
	var free []int
	for s := range m.seats {
		if m.at(s) == nil {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return
	}
	d := m.who()
	if d == nil {
		m.next = 60
		return
	}
	s := One(m.r, free)
	q := &diner{def: d, seat: s, right: m.seats[s] > 160 != m.r.P(20)}
	if q.x = -30 << 8; q.right {
		q.x = 350 << 8
	}
	m.l = append(m.l, q)
	m.seen[d.ID]++
	m.guests++
	busy := 660 - 40*m.level() - 30*b2i(m.up("lamps") > 1) - 24*len(m.seats) - m.age*160/m.long
	m.next = m.r.In(busy*7/10, busy)
	if m.age >= m.rush && m.age < m.rush+400 {
		m.next = 40
	}
}

func (m *stalling) level() int {
	if m.demo {
		return 4
	}
	return m.w.fame()
}

// who might come now. The same guest does not come twice within a short time, and never while still here.
func (m *stalling) who() *dinerDef {
	var l []*dinerDef
	for i := range dinerDefs {
		d := &dinerDefs[i]
		if d.Fame > m.level() || m.seen[d.ID] > 2 || m.seen[d.ID] > 0 && (!d.Again || m.r.P(50)) {
			continue
		}
		here := false
		for _, q := range m.l {
			here = here || q.def == d
		}
		if here || d.Habit == "sits" && len(m.l) == 0 || d.Always != 0 && !m.offers(d.Always) {
			continue
		}
		n := d.Odds
		if f := m.w.Friends[d.ID]; f != nil && !m.demo {
			if !f.Met {
				continue
			}
			n += f.P / 25
		}
		for range n {
			l = append(l, d)
		}
	}
	if len(l) == 0 {
		return nil
	}
	return One(m.r, l)
}

// offers: is there anything of this kind left?
func (m *stalling) offers(f int) bool {
	for i := range m.slips {
		if len(m.slips[i].l) > 0 && m.slips[i].taste&f == f {
			return true
		}
	}
	return false
}

// want decides what somebody feels like; mostly it can be found on the board.
func (m *stalling) want(q *diner) {
	d := q.def
	q.wish, q.dish = 0, nil
	switch d.Habit {
	case "sits", "any":
		return
	}
	var l []*slip
	for i := range m.slips {
		if s := &m.slips[i]; len(s.l) > 0 {
			if d.Habit == "number" || d.Habit == "riddle" || s.taste&d.Want != 0 && s.taste&d.Hate == 0 && s.taste&d.Always == d.Always {
				l = append(l, s)
				if s.taste&m.trend != 0 {
					l = append(l, s)
				}
			}
		}
	}
	pool := d.Want
	if len(l) > 0 && (m.r.P(85) || d.Habit == "number" || d.Habit == "riddle") {
		s := One(m.r, l)
		if d.Habit == "number" || d.Habit == "riddle" {
			q.dish = s.d
			return
		}
		pool = s.taste & d.Want
	}
	if pool == 0 {
		pool = fvAll
	}
	q.wish = pool & d.Always
	n := d.N
	if d.N > 1 && d.Habit != "critic" {
		n = m.r.In(1, d.N)
	}
	if f := pool & m.trend; f != 0 && q.wish == 0 && m.r.P(60) {
		q.wish = f & -f
	}
	for k := 0; ones(q.wish) < min(n, ones(pool)) && k < 200; k++ {
		q.wish |= pool & (1 << m.r.N(len(flavours)))
	}
}

// mind lets a guest live for one tick; false: gone.
func (m *stalling) mind(q *diner) bool {
	q.t++
	if q.sayT > 0 {
		q.sayT--
	}
	d := q.def
	switch q.st {
	case dsCome:
		to := m.seats[q.seat] << 8
		v := 400
		if d.Habit == "slow" {
			v = 200
		}
		if abs(to-q.x) > v {
			q.x += sgn(to-q.x) * v
			q.step++
			return true
		}
		q.x, q.st, q.t = to, dsWait, 0
		m.want(q)
		q.most = 2500 * d.Pat / 100
		if m.rain && d.Habit == "rain" {
			q.most *= 2
		}
		q.pat = q.most
		q.words("hi", m)
		m.a.sound("tick", to>>8)
	case dsWait:
		near := abs(m.x-q.x) < 34<<8
		switch {
		case q.got != nil:
			return true
		case d.Habit == "shy" && near && m.load == nil && q.t%80 == 0: // it changes when somebody looks
			m.want(q)
			q.mark = "query"
			m.a.sound("glitch", q.x>>8)
		case d.Habit == "steal" && q.nap == 0 && q.t > 200 && m.r.N(1500) == 0:
			q.nap = 500
		}
		if q.nap > 0 {
			q.nap--
			q.mark = "zzz"
			return true
		} else if q.mark == "zzz" {
			q.mark = ""
		}
		if m.calm >= 100 || m.r.N(100) < m.calm {
			q.pat--
		}
		if q.pat == q.most/4 && d.Habit != "sits" {
			q.mark = "sweat"
			q.words("late", m)
		}
		if q.pat <= 0 {
			if q.st, q.t, q.mood = dsGo, 0, 0; d.Habit == "sits" { // that was all he wanted
				q.mood, q.mark = 3, "note"
				m.gain(q, 0, 2)
				q.words("yes", m)
				return true
			}
			q.mark = "anger"
			m.chain = 0
			m.gain(q, 0, -1)
			m.a.sound("growl", q.x>>8)
		}
	case dsEat:
		if n := 300 * d.Eat / 100; q.t > n || q.mood == 0 && q.t > 70 {
			m.pay(q)
			q.st, q.t = dsGo, 0
		} else if q.t%70 == 30 && q.mood > 0 {
			m.a.sound("munch", q.x>>8)
		}
	case dsGo:
		v := 420
		if d.Habit == "slow" {
			v = 210
		}
		if q.t < 24 {
			return true
		}
		q.step++
		if q.right {
			q.x += v
		} else {
			q.x -= v
		}
		return q.x > -34<<8 && q.x < 354<<8
	}
	return true
}

// pay: coins jump over the counter, and what a guest thinks goes round.
func (m *stalling) pay(q *diner) {
	d, p := q.def, q.got
	n := p.d.Price * (100 + p.part.q*12) / 100 * [5]int{0, 50, 85, 115, 150}[q.mood] / 100 * d.Pay / 100 * (70 + 14*m.level()) / 100 // a famous stall may ask for more
	if q.mood >= 3 {
		n += n * min(m.chain*4, 25) / 100
	}
	m.gain(q, n, [5]int{-2, 0, 1, 2, 3}[q.mood]*(1+b2i(d.Habit == "critic")))
	if q.mood < 4 {
		return
	}
	w, x := m.w, m.seats[q.seat]
	switch d.Habit {
	case "news": // he tells everybody
		m.next = min(m.next, 50)
	case "trader": // his wagon is cheaper tomorrow
		if !m.demo {
			w.Flags["stall:deal"] = w.Clock.Day() + 1
		}
	case "wise": // tells what somebody else likes
		if m.demo {
			break
		}
		for _, i := range m.r.shuffle(len(dinerDefs)) {
			o := &dinerDefs[i]
			if f := o.Want | o.Always; o != d && o.Habit != "any" && o.Habit != "sits" && f != fvAll && m.level() >= o.Fame {
				m.know(o, "t", f)
				q.say, q.sayT = pick("Between us: "+o.name().En+" likes ", "悄悄告诉你，"+o.name().Zh+"爱吃")+savourWords(f)+pick(".", "的。"), 260
				break
			}
		}
	case "laugh":
		for _, o := range m.l {
			o.pat = min(o.pat+o.most/4, o.most)
			if o.st == dsWait {
				o.mark = "note"
			}
		}
	case "light":
		m.calm = max(m.calm-12, 50)
	case "ore", "sits":
		if !m.demo && w.day("stall:"+d.Habit) < 3 {
			id := One(m.r, []string{"quartz", "copper", "iron", "amethyst", "topaz", "geode"})
			if d.Habit == "sits" {
				id = One(m.r, []string{"geode", "fossil", "amethyst", "moss", "prism"})
			}
			if Items[id] == nil {
				id = "quartz"
			}
			m.tip(q, id)
		}
	case "recipe":
		if m.demo || m.learned != "" {
			break
		}
		for _, k := range Dishes { // the plainest one that he does not know
			if _, ok := w.Recipes[k.ID]; !ok && len(k.Need) < 4 && (m.learned == "" || k.Price < dishByID[m.learned].Price) && (hash(len(k.ID), k.Price, w.Clock.Day())%3 > 0) {
				m.learned = k.ID
			}
		}
		if m.learned != "" {
			w.learn(m.learned)
			q.say, q.sayT = pick("Where I come from we make: "+nameEn(m.learned)+". Like this.", "我们那儿有一道"+nameZh(m.learned)+"，我教你。"), 260
			m.a.sound("page", x)
		}
	}
	if f := w.folkOf(d.ID); f != nil && !m.demo && w.day("stall:"+d.ID) == 1 {
		w.befriend(f, 2)
	}
}

func (m *stalling) tip(q *diner, id string) {
	m.w.add(id, 1, 0)
	m.things = append(m.things, Stack{id, 1, 0})
	m.air = append(m.air, tossed{icon: id, x0: q.x >> 8, y0: 84, x1: 300, y1: 132, n: 40})
	m.a.sound("star", q.x>>8)
}

// gain: coins into the till, and a word about the stall.
func (m *stalling) gain(q *diner, n, fame int) {
	m.fame += fame
	m.coins += n
	if n > 0 {
		for i := range clamp(n/8, 1, 6) {
			m.air = append(m.air, tossed{icon: "coin", x0: q.x >> 8, y0: 92, x1: 303, y1: 88, t: -i * 5, n: 34, land: func() {
				if i == 0 {
					m.a.sound("coin", 298)
				}
			}})
		}
	}
	if !m.demo {
		w := m.w
		w.Count["fame"] = max(0, w.Count["fame"]+fame)
		w.Flags["guest:"+q.def.ID]++
		if q.mood == 4 {
			w.Flags["guest:"+q.def.ID+":love"]++
		}
	}
}

// ---- how it ends

// lend notes down what lies ready, so that nothing is lost if the game is closed in the middle of an evening.
func (m *stalling) lend() {
	if m.demo {
		return
	}
	m.w.Lent = m.w.Lent[:0]
	for i := range m.slips {
		for _, p := range m.slips[i].l {
			m.w.Lent = append(m.w.Lent, p.back...)
		}
	}
}

// close puts back what nobody has ordered; what Pagu has brought he takes back for four fifths of what it has cost.
func (m *stalling) close() (refund int) {
	for i := range m.slips {
		for _, p := range m.slips[i].l {
			for _, k := range p.back {
				m.w.add(k.ID, 1, k.Q)
			}
			refund += p.paid
		}
		m.slips[i].l = nil
	}
	m.w.Lent = nil
	return refund * 4 / 5
}

func (m *stalling) finish() {
	w := m.w
	m.still = true
	refund := m.close()
	w.earn(refund)
	w.day("stall")
	w.stat("stall")
	w.train(Cooking, m.guests/2+m.loved)
	word := num(m.guests) + pick(" guests, ", " 位客人，") + num(m.loved) + pick(" of them smitten.", " 位吃得心花怒放。")
	switch {
	case m.guests == 0:
		word = pick("Nobody came. The soup was good anyway.", "今晚没有人来。汤还是很好喝的。")
	case m.learned != "":
		word += " " + pick("New recipe: ", "学会了新菜：") + nameOf(m.learned) + pick(".", "。")
	case m.most > 4:
		word += " " + num(m.most) + pick(" in a row.", " 位连着满意。")
	}
	if refund > 4 {
		word += pick(" Pagu took back the rest: ", "剩下的料帕古收回去了，退 ") + num(refund) + pick(" coins.", " 币。")
	}
	v := w.reckon(m.info, m.coins, m.coins, m.things, word, func() { m.prepare() })
	v.menu = func() { m.g.front(m.info, m) }
	if len(v.things) == 0 {
		v.things = nil
	}
}

// ---- the machine

// sample is a board for looking on.
func (m *stalling) sample() (l []slip) {
	r := NewRand(uint64(m.g.T) + 7)
	how := map[string]bool{}
	for _, i := range r.shuffle(len(Dishes)) {
		d := Dishes[i]
		if how[d.How] || len(l) == 4 {
			continue
		}
		how[d.How] = true
		l = append(l, slip{d: d, taste: savourOf(d), l: make([]serving, 40)})
	}
	return
}

// Demo lets the robot keep the stall behind the front.
func (m *stalling) Demo() {
	m.open(m.sample(), true)
	for range 900 { // it has begun a while ago
		m.a.T++
		m.step(m.think())
		if m.age%8 == 0 {
			m.act()
		}
	}
}

func (m *stalling) Menu() []menuLine {
	w := m.w
	n := 0
	for i := range dinerDefs {
		n += b2i(w.Flags["guest:"+dinerDefs[i].ID] > 0)
	}
	return []menuLine{{"guests", pick("Guests", "客人"), num(n) + "/" + num(len(dinerDefs))}, {"ups", pick("Upgrades", "升级"), strings.Repeat("●", w.fame()) + strings.Repeat("○", 5-w.fame())}}
}

func (m *stalling) Choose(id string) bool {
	switch id {
	case "play":
		m.prepare()
	case "guests":
		m.g.Push(&guestBook{m: m})
		m.g.Sound("page")
	case "ups":
		m.g.workshelf(m.info, stallUps, "")
	}
	return false
}

// Run is one sixtieth of a second.
func (m *stalling) Run(g *Game, on bool) {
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
		if m.step(m.think()); m.closing > 60 {
			m.Demo()
		}
	case !on:
	default:
		in := g.In
		switch {
		case in.Press(KMenu) || in.any > 60*240 && !m.bot:
			m.pause()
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
	m.instruments(on)
}

func (m *stalling) hands(in *Input) (h stallHands) {
	h.dx, _ = in.Dir()
	h.act = in.Press(KA)
	h.drop = in.Press(KB)
	for i := range m.slips {
		if in.Press(K1 + Btn(i)) {
			h.pick = i + 1
		}
	}
	if n := len(m.slips); n > 0 {
		if in.Press(KNext) {
			m.sel = (m.sel + 1) % n
			m.a.sound("tick", 160)
		} else if in.Press(KPrev) {
			m.sel = (m.sel + n - 1) % n
			m.a.sound("tick", 160)
		} else if in.Press(KC) || in.Press(KDown) {
			h.pick = m.sel + 1
		}
	}
	if in.MIn && in.MHit&1 != 0 {
		m.g.ui.mouse = true
		switch k, i := m.point(in.MX/2, in.MY/2); k {
		case 4:
			h.pick = i + 1
		default:
			h.kind, h.to = k, i
		}
	}
	h.drop = h.drop || in.MIn && in.MHit&2 != 0
	if m.hush {
		m.hush = in.Is(KA) || in.MIn && in.MHeld&1 != 0
		h.act, h.kind, h.pick = false, 0, 0
	}
	return
}

// suits tells how well a dish goes with a guest, 0..4 as in judge but without the cooking.
func (m *stalling) suits(q *diner, d *Dish, taste int) int {
	switch {
	case q.def.Habit == "any":
		return 3
	case q.def.Habit == "sits":
		return 3 * (taste >> 7 & 1)
	case q.dish != nil:
		return 3 * b2i(q.dish == d)
	case taste&q.def.Hate != 0:
		return 0
	}
	hit := ones(q.wish & taste)
	if hit == ones(q.wish) {
		return 3
	}
	return b2i(hit > 0) * 2
}

// think: the robot cooks for whoever waits longest and is not yet cooked for.
func (m *stalling) think() (h stallHands) {
	m.hush = false
	if m.load != nil {
		best, at := 0, -1
		for s := range m.seats {
			if q := m.at(s); q != nil && q.st == dsWait && q.got == nil {
				if n := m.suits(q, m.load.d, m.load.taste)*1000 + 900 - q.pat*900/max(q.most, 1); n > best && n >= 1000 {
					best, at = n, s
				}
			}
		}
		if at < 0 || m.load.state == ckBurnt {
			h.drop = m.load.age > 120 || m.load.state == ckBurnt
			return
		}
		if d := m.seats[at]<<8 - m.x; abs(d) > 900 {
			h.dx = sgn(d)
		} else {
			k, i := m.target()
			h.act = k == 1 && i == at
			if !h.act {
				h.dx = sgn(d)
			}
		}
		return
	}
	best, at := 1<<30, -1
	for i := range m.fire {
		if b := &m.fire[i]; b.dish != nil {
			way := abs(m.fireX(i)<<8-m.x) / 600
			if d := b.c.Done - b.t - way; d < best {
				best, at = d, i
			}
		}
	}
	if at >= 0 && best < 60 {
		if d := m.fireX(at)<<8 - m.x; abs(d) > 900 {
			h.dx = sgn(d)
		} else if b := &m.fire[at]; b.t >= b.c.Done-2*b2i(b.wide > 0) {
			h.act = true
		}
	}
	if m.idleFires() == 0 || m.age%20 != 0 {
		return
	}
	waiting := map[*diner]bool{}
	for _, q := range m.l {
		if q.st == dsWait && q.got == nil {
			waiting[q] = true
		}
	}
	for i := range m.fire { // what is on the fire is meant for somebody
		if b := &m.fire[i]; b.dish != nil {
			var who *diner
			for _, q := range m.l {
				if waiting[q] && m.suits(q, b.dish, savourOf(b.dish)) > 1 && (who == nil || m.suits(q, b.dish, savourOf(b.dish)) > m.suits(who, b.dish, savourOf(b.dish))) {
					who = q
				}
			}
			delete(waiting, who)
		}
	}
	for _, q := range m.l {
		if !waiting[q] {
			continue
		}
		most := 1
		for i := range m.slips {
			if s := &m.slips[i]; len(s.l) > 0 && m.apart(cookers[s.d.How].Done+24) {
				if n := m.suits(q, s.d, s.taste); n > most {
					most, h.pick = n, i+1
				}
			}
		}
		if h.pick > 0 {
			return
		}
	}
	return
}

// apart: would a dish that is done in t ticks come at a time when nothing else has to be taken off?
func (m *stalling) apart(t int) bool {
	for i := range m.fire {
		if b := &m.fire[i]; b.dish != nil && b.wide > 0 && abs(b.c.Done-b.t-t) < 130 {
			return false
		}
	}
	return true
}

// act moves him.
func (m *stalling) act() {
	clip, v := m.doing, abs(m.v)
	if m.doT == 0 {
		clip = "idle"
		k, i := m.target()
		switch {
		case v > 120 && m.load != nil:
			clip = "carry"
		case v > 120:
			clip = "run"
		case m.load != nil:
			clip = "hold"
		case m.closing > 0:
			clip = "happy"
		case k == 2 && m.fire[i].c.Wide > 0:
			clip = "stir"
		}
	}
	if v > 120 {
		if m.him.Dir = Right; m.v < 0 {
			m.him.Dir = Left
		}
	} else if v < 30 {
		m.him.Dir, v = Front, 0
	}
	m.him.X = m.x
	m.him.act(m.a, clip, v/2)
}

func (m *stalling) pause() {
	g := m.g
	g.sheet("stalling", pick("The fires wait", "火先等着"), nil, option{id: "on", icon: "coffee", text: pick("Go on", "继续"), do: func() { m.hush = true }},
		option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
			g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
		}},
		option{id: "stop", icon: "feather", text: pick("Close for tonight", "今晚收摊"), do: m.finish}).esc = func() { m.hush = true }
}

func nightStall(s *S, t *Thing) {
	w := s.W
	if !w.steered() {
		s.Loop("backidle", 90)
		s.A.Dir = Front
		s.spend("eat", "slurp", 260, 65, nil)
		w.feel(60, 0, 16)
		return
	}
	w.playGame("stall")
	s.Wait(2)
}
