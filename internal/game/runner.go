package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Crab Runner: he runs by himself, the player lets him jump and duck. Beach, forest, a city on a circuit board and the stars follow each
// other every five hundred metres; a little after every thousand a giant gull thinks that he is lunch.

const (
	runLow    = 138  // the row of the picture where the ground is
	runMetre  = 10   // pixels
	runPart   = 5000 // pixels of one landscape
	runSlow   = 560  // 1/256 of a pixel in a tick, at the beginning
	runFast   = 1150
	runFall   = 56
	runLeap   = 1130
	runTwice  = 980
	runBounce = 1010
	runRow    = 18 // height of a row in the patterns
)

// sprinter is what the rules know of him.
type sprinter struct {
	x, h, vh int // 1/256 of a pixel; h: above the ground
	ground   bool
	jumps    int // since he has left the ground
	late     int // ticks since there was ground under him
	wish     int // ticks for which a jump is remembered that came too early
	duck     bool
	small    bool
}

// step moves him by one tick. floor gives the height of what would carry him at a place, not higher than h. It tells whether he has
// jumped (1), jumped in the air (2) or landed (3).
func (b *sprinter) step(speed, fall int, press, hold, down bool, strong int, floor func(x, h int) (int, bool)) (did int) {
	b.x += speed
	if press {
		b.wish = 9
	}
	if b.wish > 0 {
		b.wish--
		if b.ground || b.jumps == 0 && b.late < 7 {
			b.vh, b.ground, b.jumps, b.wish, did = runLeap*strong>>8, false, 1, 0, 1
		} else if b.jumps < 2 {
			b.vh, b.jumps, b.wish, did = runTwice*strong>>8, 2, 0, 2
		}
	}
	if b.ground {
		if f, ok := floor(b.x>>8, b.h>>8); !ok || f<<8 < b.h {
			b.ground, b.late, b.vh = false, 0, 0
		}
	}
	if !b.ground {
		if b.vh > 0 && !hold {
			fall = fall * 5 / 2
		}
		if down {
			fall += 90
		}
		b.late++
		b.vh = max(b.vh-fall, -1500)
		was := b.h
		if b.h += b.vh; b.vh <= 0 {
			if f, ok := floor(b.x>>8, was>>8); ok && b.h <= f<<8 {
				b.h, b.vh, b.ground, b.jumps, did = f<<8, 0, true, 0, 3
			}
		}
	}
	b.duck = down && b.ground
	return
}

// runShape: what a letter of a pattern is in one of the four landscapes.
type runShape struct {
	Name string
	W, H int // the part of it that hurts
	Up   int // its lower edge above the ground
}

var runShapes = map[byte][4]runShape{
	'r': {{"r_rock", 11, 8, 0}, {"r_stump", 12, 11, 0}, {"r_fuse", 17, 9, 0}, {"r_crystal", 9, 18, 0}},
	'b': {{"r_castle", 19, 15, 0}, {"r_thorn", 18, 11, 0}, {"r_coil", 21, 11, 0}, {"r_dish", 19, 13, 0}},
	'T': {{"r_stool", 14, 31, 0}, {"r_trunk", 12, 31, 0}, {"r_cap", 9, 30, 0}, {"r_spire", 12, 31, 0}},
	'g': {{"r_gull", 11, 7, 12}, {"r_nest", 14, 90, 12}, {"beam", 6, 90, 12}, {"r_satellite", 26, 10, 12}},
	'|': {{"gate", 6, 25, 0}, {"gate", 6, 25, 0}, {"gate", 6, 25, 0}, {"gate", 6, 25, 0}},
	'l': {{"r_log", 13, 15, 0}, {"r_log", 13, 15, 0}, {"r_log", 13, 15, 0}, {"r_log", 13, 15, 0}},
	'm': {{"r_meteor", 11, 10, 0}, {"r_meteor", 11, 10, 0}, {"r_meteor", 11, 10, 0}, {"r_meteor", 11, 10, 0}},
	'x': {{"r0_bug", 13, 9, 0}, {"r1_bug", 13, 9, 0}, {"r2_bug", 13, 9, 0}, {"r3_bug", 13, 9, 0}},
	'X': {{"r0_bug", 13, 9, 0}, {"r1_bug", 13, 9, 0}, {"r2_bug", 13, 9, 0}, {"r3_bug", 13, 9, 0}},
}

// runThing is something on the way.
type runThing struct {
	kind  byte // as in the patterns; d: it is falling from the gull, o coin, * star, ? something good
	x, h  int  // pixels: its middle, its lower edge; of things that shine: their middle
	w, ht int
	vx    int // 1/256 of a pixel in a tick, from the moment he comes near
	born  int // that moment, 0: not yet
	long  int // for what falls: ticks until it is down
	name  string
	part  int
	off   bool
}

// at gives the place of a thing at a time.
func (t *runThing) at(now int) (x, h int) {
	x, h = t.x, t.h
	dt := now - t.born
	switch {
	case t.kind == 'm' && t.born == 0:
		h = 400
	case t.kind == 'm' && dt < t.long:
		x, h = x+(t.long-dt)*2, (t.long-dt)*4
	case t.kind == 'd' && dt < t.long:
		h = t.h * (t.long*t.long - dt*dt) / (t.long * t.long)
	case t.kind == 'd':
		h = 0
	case t.kind == 'X':
		h += px.Sin(now*3+t.x) * 2 >> 14
		fallthrough
	default:
		if t.vx != 0 && t.born > 0 {
			x += t.vx * dt >> 8
		}
	}
	return
}

const runNear = 250 // pixels before him at which things begin to move

// runPattern is a piece of the way; one letter is about a third of a jump.
type runPattern struct {
	Lands string
	Level int
	Rows  []string
	Good  bool
	N     int
}

const runPatternText = `
* 0
.oooooo.

* 0
...o...
..o.o..
.o.r.o.

* 0
....o....
...o.o...
.oo.x.oo.

* 0
.ooo.g.ooo.

* 0
....oo....
...o..o...
.oo.__.oo.

* 0
...ooo....
...===....
..........

* 0
....?....
.........
.ooo.ooo.

* 1
...o......o...
..o.o....o.o..
.o.r.o..o.r.o.

* 1
..o..........
.o.o.........
o.r.o..oogoo.

* 1
...............
.oogoo....o....
........oo.roo.

* 1
.....o.....
...oo.oo...
..o.___.o..

* 1
.o....o....o.
.............
.x....x....x.

* 1
....?....
.........
....r....

* 1
...........oooo.
...........====.
....oooo........
....====........
..r......r......

* 1
.....o....
...oo.oo..
..o.b..o..

* 2
.....oo.....
...oo..oo...
..o.....oo..
.....T......

* 2
..............?.
.............===
.......===......
.===............
......r..r...r..

* 2
....o....oo......
...o.o.oo..oo....
..o...o......o...
...._______......

* 2
......o....o....o.......
......X....X....X.......
...__________________...

* 2
.oo.g.o.g.o.g.oo.

* 2
..o.....o.....o..
.o.o...o.o...o.o.
o._.o.o._.o.o._.o

* 2
.....o.........
...oo.oo.......
..o..x..oogoo..

* 3
..o.....o.....o..
.o.o...o.o...o.o.
o.r.o.o.b.o.o.r.o

* 3
....ooo..........
....===..........
.................
..__....__..oogoo

* 3
.........?.........
...o.....X.....o...
...X...........X...
.._______________..

* 3
....o........o....
...o.o......o.o...
..o.T.o....o.T.o..

* 4
..o....o....o....o..
.o.o..o.o..o.o..o.o.
...x.___.x.___.x....

* 4
.o.........o......
...............oo.
r....g.g..r...g.g.

0 0
..o......o....
.o.o....o.o...
o.r.o.oo.b.oo.

0 1
................
.oogoo..o.......
......o...oogoo.
.......b........

0 2
.....o........
...oo.oo......
..o.....oogo..
.....b........

0 3
.oo.g...T...g.oo.

1 0
......o....
.....o.o...
..oo..l..oo

1 1
....o.........o....
...o.o.......o.o...
.....l.........l...

1 2
.oogoo.........
.........o.....
........olo....

1 3
..o.........o..
.o.o.......o.o.
...l...g.....l.

2 1
....o....
...o.o...
..o.|.o..

2 2
....o........o....
...o.o......o.o...
..o.|.oogoo.o|.o..

2 3
.....o......o.....
....o.o....o.o....
..oo.|.o__o.|.oo..

2 1
....oooo.....
....====.....
.............
.gg......gg..

3 1
..oo.oo..
....m....

3 2
.o....o....o..
...m....m....m

3 1
...o.....o.....o...
..o.o...o.o...o.o..
.o.__..o.__..o.__..

3 3
......?.......
......===.....
..............
...______m....

3 2
...ooo.....ooo....
...===.....===....
..................
..____......____..
`

var runPatterns []*runPattern

func init() {
	for _, b := range strings.Split(strings.TrimSpace(runPatternText), "\n\n") {
		l := strings.Split(b, "\n")
		p := &runPattern{Lands: l[0][:1], Level: int(l[0][2] - '0'), Rows: l[1:]}
		for _, r := range p.Rows {
			p.N = max(p.N, len(r))
			p.Good = p.Good || strings.Contains(r, "?")
		}
		runPatterns = append(runPatterns, p)
	}
}

type runSpan struct {
	x0, x1 int
	h      int
	part   int
}

// runMark: a neighbour has come so far and rests at the side of the road.
type runMark struct {
	who string
	n   int // metres
	by  bool
}

type runWord struct {
	x, h, t int
	text    string
	col     uint8
}

type running struct {
	g    *Game
	w    *World
	a    *arena
	info *gameInfo
	him  puppet
	r    *Rand
	t    int

	b      sprinter
	things []*runThing
	gaps   []runSpan
	plats  []runSpan
	next   int // pixels: where the next pattern begins
	last   [2]int
	lead   []int // patterns that come first

	seed uint64
	nth  int

	demo  bool
	daily bool
	bot   bool
	plan  int        // the robot: what it is doing
	sees  []runThing // what it looks at
	woke  []int
	start int // ticks until he is as fast as he should be
	ready int // after a pause it does not go on at once
	still bool

	coins, seen      int // seen: coins shown, they follow
	since            [2]int
	word             uint8 // letters that he has
	shields          int
	dash, magnet     int
	spring, tiny     int
	gold             int
	chase            int
	slow, safe, lift int
	combo            int
	coinT, coinN     int
	over             int
	count            map[string]int
	done             []string // tasks that are finished
	extra            int
	prizes           []Stack
	dry              int // where he took the last coin
	marks            []runMark
	words            []runWord
	flip             int

	gull   *bigGull
	gullAt int // metres
	at     int // 1/256 of a pixel: where he is in the picture
	eye    int // the camera goes up with him
	near   int // how far the gull behind him has come into the picture
	ox, oy int // where the gull carries him, 1/256 of a pixel
}

func newRunner(g *Game) Screen {
	m := &running{g: g, w: g.W, a: g.newArena(), info: gameByID("runner")}
	m.at = 206 << 8
	return m
}

// Demo lets the robot run behind the front.
func (m *running) Demo() {
	m.begin(uint64(m.w.Clock.Civ)+uint64(m.g.T), false)
	m.demo, m.bot, m.start, m.marks, m.lead = true, true, 0, nil, nil
	m.b.x = (int(m.seed%4)*runPart + 300) << 8
	m.things, m.gaps, m.plats = nil, nil, nil
	m.next = m.b.x>>8 + 200
	m.gullAt = 1 << 30
}

// begin starts anew.
func (m *running) begin(seed uint64, daily bool) {
	w := m.w
	keep := m.at
	*m = running{g: m.g, w: w, a: m.a, info: m.info, r: NewRand(seed), seed: seed, daily: daily, at: keep, start: 60, count: map[string]int{}, gullAt: 1060, last: [2]int{-1, -1}}
	m.a.r, m.a.bits = NewRand(seed^77), nil
	m.him = newPuppet(w.Wear)
	m.him.Dir = Right
	m.b.ground = true
	m.next = 260
	m.shields = w.up("runner", "bubble")
	if w.Best["runner"] < 150 { // whoever is new gets one thing after the other
		m.lead = []int{0, 1, 3, 2, 4, 6, 5}
	}
	for _, r := range m.info.Rivals {
		m.marks = append(m.marks, runMark{who: r.Who, n: r.Score})
	}
	if n := w.Best["runner"]; n > 0 {
		m.marks = append(m.marks, runMark{n: n})
	}
	m.lay()
}

func (m *running) daySeed() uint64 { return uint64(m.w.Clock.Day())*31 + 9 }

// goal: how far one should come today.
func (m *running) goal() int { return 500 + m.w.Clock.Day()%5*100 }

func (m *running) Menu() []menuLine {
	w := m.w
	s := pick("get to ", "跑到 ") + m.info.Unit(m.goal()) + "  +80"
	if n := w.Daily["run:best"]; w.Daily["run:paid"] > 0 {
		s = pick("done, ", "已完成，") + m.info.Unit(n)
	} else if n > 0 {
		s = m.info.Unit(n) + " / " + m.info.Unit(m.goal())
	}
	return []menuLine{{"daily", pick("Today's way", "今日赛道"), s}, {"shelf", pick("Upgrades", "升级"), num(w.Coins) + pick(" coins", " 枚钱币")}}
}

func (m *running) Choose(id string) bool {
	switch id {
	case "play":
		m.begin(uint64(m.w.Clock.Civ)*7+uint64(m.g.T), false)
	case "daily":
		m.begin(m.daySeed(), true)
	case "shelf":
		m.g.workshelf(m.info, runUps, "")
		return false
	}
	return true
}

var runUps = []upgrade{
	{"bubble", "r_i_bubble", T("Bubble", "泡泡"), [3]Tx{T("He starts with one bubble. It takes one bump for him.", "起跑自带一个泡泡，替他挨一次撞。"), T("He starts with two.", "起跑自带两个。"), T("He starts with three.", "起跑自带三个。")}, [3]int{60, 220, 600}},
	{"magnet", "r_i_magnet", T("Magnet", "磁铁"), [3]Tx{T("It pulls coins from further away.", "能从更远的地方吸钱币。"), T("… and holds out longer.", "……吸得也更久。"), T("Coins hear him coming.", "钱币听到他来，自己就动了。")}, [3]int{40, 160, 420}},
	{"coffee", "r_i_coffee", T("Coffee", "咖啡"), [3]Tx{T("The dash lasts a second longer.", "冲刺多一秒。"), T("Two seconds longer.", "多两秒。"), T("Three and a half. He can hear colours.", "多三秒半。他能听见颜色了。")}, [3]int{50, 180, 480}},
	{"luck", "r_star", T("Clover", "四叶草"), [3]Tx{T("Good things lie on the way more often.", "路上更常见到好东西。"), T("Even more often.", "还要更常见。"), T("It is nearly unfair.", "几乎有点不公平。")}, [3]int{70, 240, 640}},
}

func (m *running) metres() int { return m.b.x >> 8 / runMetre }

func runPace(metres int) int {
	return min(runSlow+metres*29/100, runFast) + clamp((metres-2500)/12, 0, 260)
}

// pace is how fast he comes to a place, a pixel of the way.
func (m *running) pace(x int) int {
	if m.demo {
		return 640
	}
	return runPace(max(x/runMetre, 0))
}

func (m *running) speed() int {
	v := m.pace(m.b.x >> 8)
	if m.start > 0 { // from standing
		v = v * (60 - m.start) / 60
	}
	if m.slow > 0 {
		v = v * (256 - min(m.slow, 60)*110/60) >> 8
	}
	if m.dash > 0 {
		v += v * min(m.dash, 40) / 55
	}
	return v
}

// ---- the way

func (m *running) landAt(x int) int { return fdiv(x, runPart) & 3 }

// lay puts the next patterns before him.
func (m *running) lay() {
	x := m.b.x >> 8
	for m.next < x+440 {
		part := fdiv(m.next, runPart)
		if end := (part + 1) * runPart; m.next > end-190 { // round a passage it is empty
			m.next = end + 110
			continue
		}
		if at := m.gullAt * runMetre; m.next > at-240 && !m.demo {
			if m.gull == nil && x > at-240 {
				m.gull = &bigGull{hp: clamp(m.gullAt/1000, 1, 3)}
				m.a.sound("gull", x+150)
			}
			if m.next < x+440 && m.gull != nil {
				m.next = x + 440
			}
			return
		}
		d := min(m.next/runMetre/280, 6)
		if m.demo {
			d = 2
		}
		m.nth++ // the way depends on nothing that he does
		m.r = NewRand(m.seed*1000003 + uint64(m.nth))
		k, p := 0, (*runPattern)(nil)
		if len(m.lead) > 0 {
			k, m.lead = m.lead[0], m.lead[1:]
			p = runPatterns[k]
		} else {
			good := m.metres()-m.since[1] > 90-m.w.up("runner", "luck")*18
			land, all := byte('0'+part&3), 0
			for i, q := range runPatterns {
				if q.Lands != "*" && q.Lands[0] != land || q.Level > d || q.Level < d-3 && !q.Good || i == m.last[0] || i == m.last[1] || q.Good != good || m.gold > 0 && i > 0 {
					continue
				}
				n := 2 + b2i(q.Lands != "*")*2
				if all += n; m.r.N(all) < n {
					k, p = i, q
				}
			}
			if p == nil {
				p, k = runPatterns[0], 0
			}
		}
		m.last = [2]int{k, m.last[0]}
		m.put(p, m.next, part)
		m.next += p.N*m.column(m.next) + m.pace(m.next)*(36-min(d*3, 15))>>8
	}
}

// column is the width of a letter: faster, and everything is further apart.
func (m *running) column(x int) int { return 16 * m.pace(x) / 590 }

// put lays one pattern.
func (m *running) put(p *runPattern, x0, part int) {
	cw, k := m.column(x0), part&3
	for r, row := range p.Rows {
		h := (len(p.Rows) - 1 - r) * runRow
		for c := range len(row) {
			x := x0 + c*cw + cw/2
			switch ch := row[c]; ch {
			case '.':
			case '_', '=':
				l, h0 := &m.gaps, 0
				if ch == '=' {
					l, h0 = &m.plats, h+14
				}
				if n := len(*l) - 1; n >= 0 && (*l)[n].x1 == x0+c*cw && (*l)[n].h == h0 {
					(*l)[n].x1 += cw
				} else {
					*l = append(*l, runSpan{x0 + c*cw, x0 + (c+1)*cw, h0, part})
				}
			case 'o', '*':
				m.things = append(m.things, &runThing{kind: ch, x: x, h: h + 8, w: 10, ht: 10, part: part})
			case '?':
				m.gift(x, h+8, part)
			default:
				s := runShapes[ch][k]
				t := &runThing{kind: ch, x: x, h: h + s.Up, w: s.W, ht: s.H, name: s.Name, part: part, long: 46}
				switch ch {
				case 'x':
					t.vx = -76
				case 'l':
					t.vx = -170
				}
				t.x -= t.vx * runNear / m.pace(x) // they come towards him and are there in time
				m.things = append(m.things, t)
			}
		}
	}
}

var runLetters = "CLAWD"

// gift puts something good on the way: a letter, a help or a star.
func (m *running) gift(x, h, part int) {
	t := &runThing{kind: '?', x: x, h: h, w: 16, ht: 16, part: part}
	at := x / runMetre
	m.since[1] = at
	switch {
	case at-m.since[0] > 170 && m.word != 31:
		for i := range 5 {
			if m.word>>i&1 == 0 {
				t.name = "l_" + runLetters[i:i+1]
				break
			}
		}
		m.since[0] = at
	case m.r.P(86):
		l := []string{"coffee", "magnet", "spring", "shrink", "bubble", "coffee", "magnet"}
		if m.shields > 2 {
			l = l[:4]
		}
		t.name = "i_" + One(m.r, l)
	default:
		t.name = "star"
	}
	m.things = append(m.things, t)
}

// floorAt gives what carries him.
func (m *running) floorAt(x, h int) (int, bool) {
	best, ok := 0, h >= -3
	if m.dash == 0 && m.gold == 0 {
		for _, q := range m.gaps {
			if x > q.x0 && x < q.x1 {
				ok = false
			}
		}
	}
	for _, q := range m.plats {
		if x >= q.x0-4 && x <= q.x1+4 && h >= q.h-1 && (q.h > best || !ok) {
			best, ok = q.h, true
		}
	}
	return best, ok
}

// touch tells what a thing does to him: 0 nothing, 1 it hurts, 2 he jumps on it, 3 he takes it.
func (m *running) touch(b *sprinter, t *runThing, now int) int {
	x, h := t.at(now)
	wd, up := 5, 13
	if b.small {
		wd, up = 3, 7
	}
	if b.duck {
		up = up * 8 / 13
	}
	bx, bh := b.x>>8, b.h>>8
	switch t.kind {
	case 'o', '*', '?':
		if abs(bx-x) < wd+t.w/2+2 && bh < h+t.ht/2+2 && bh+up > h-t.ht/2-2 {
			return 3
		}
		return 0
	}
	if abs(bx-x) >= wd+t.w/2 || bh >= h+t.ht || bh+up <= h {
		return 0
	}
	if (t.kind == 'x' || t.kind == 'X') && b.vh < 0 && bh >= h+t.ht-9 {
		return 2
	}
	return 1
}

// ---- one tick

func (m *running) step(press, hold, down bool) {
	m.t++
	a, b := m.a, &m.b
	for _, p := range []*int{&m.dash, &m.magnet, &m.spring, &m.tiny, &m.gold, &m.chase, &m.slow, &m.safe, &m.coinT, &m.flip, &m.start} {
		if *p > 0 {
			*p--
		}
	}
	b.small = m.tiny > 0
	x := b.x >> 8
	fall, strong := runFall, 256
	if m.landAt(x) == 3 {
		fall = 44 // it is easier up there
	}
	if m.spring > 0 {
		strong = 326
	}
	for _, t := range m.things { // whatever moves begins when he comes near
		if t.wakes(x, m.pace(x), m.speed()) {
			t.born = m.t
			if t.kind == 'm' {
				a.sound("swish", t.x)
			}
		}
	}
	if m.lift > 0 {
		m.carry(press)
	} else {
		switch b.step(m.speed(), fall, press, hold, down, strong, m.floorAt) {
		case 1:
			a.sound("hop", x)
			m.dust(5)
		case 2:
			a.sound("swish", x)
			m.flip = 24
			m.count["twice"]++
			for i := range 6 {
				a.spit(x-5+i*2, -b.h>>8, a.r.In(-90, 90), 160, 2, 16, px.Grey[7], 0, 1, true)
			}
		case 3:
			a.sound("land", x)
			m.dust(7)
			m.combo = 0
		}
		if b.h < -34<<8 {
			m.fallen()
		}
	}
	x = b.x >> 8
	if b.ground && m.t%7 == 0 {
		m.dust(1)
	}
	if m.dash > 0 && m.t&1 == 0 {
		a.spit(x-6, -b.h>>8-a.r.In(2, 14), -a.r.In(100, 400), 0, 0, 20, px.Glow[2], px.Glow[1], 1, true)
	}
	m.collide()
	m.pull()
	if m.gull != nil {
		m.gull.step(m)
	}
	m.lay()
	m.clean()
	m.passed()
	m.tasks()
	a.moveBits(nil)
	if m.seen < m.coins {
		m.seen++
	}
}

func (m *running) dust(n int) {
	cols := [4][]uint8{px.Sand[3:6], px.Leaf[3:6], px.Grey[3:6], px.Purple[4:7]}[m.landAt(m.b.x>>8)]
	for range n {
		m.a.spit(m.b.x>>8-4+m.a.r.In(-3, 5), -m.b.h>>8-1, -m.a.r.In(20, 200), -m.a.r.In(20, 160), 9, m.a.r.In(12, 26), One(m.a.r, cols), 0, 1, false)
	}
}

func (m *running) collide() {
	a, b, x := m.a, &m.b, m.b.x>>8
	for _, t := range m.things {
		if t.off || abs(t.x-x) > 420 {
			continue
		}
		tx, th := t.at(m.t)
		if t.kind == 'd' && m.t-t.born == t.long {
			a.burst(tx, -2, 8, 260, px.Sand[3:6], 1, false)
			a.sound("splat", tx)
		}
		if t.kind == 'm' && t.born > 0 && m.t-t.born == t.long {
			a.burst(tx, -3, 16, 420, []uint8{px.Glow[1], px.Glow[2]}, 1, true)
			a.sound("bang", tx)
			a.quake = max(a.quake, 6)
		}
		switch m.touch(b, t, m.t) {
		case 1:
			if t.kind != 'g' && t.kind != '|' && (m.dash > 0 || m.gold > 0) || m.dash > 0 {
				t.off = true
				a.burst(tx, -th-t.ht/2, 14, 700, px.Stone[2:5], 2, false)
				a.sound("bang", tx)
				a.quake = max(a.quake, 5)
				break
			}
			m.bump()
		case 2:
			t.off = true
			b.vh, b.jumps = runBounce, 1
			m.combo++
			n := min(1<<(m.combo-1), 16)
			m.coins += n
			m.count["bugs"]++
			m.count["combo"] = max(m.count["combo"], m.combo)
			m.say(tx, th+18, "×"+num(m.combo)+"  +"+num(n), px.Gold[5])
			a.burst(tx, -th-5, 12, 420, [][]uint8{px.Red[2:5], px.Green[3:6], px.Sea[3:6], px.Purple[3:6]}[t.part&3], 2, false)
			a.sound("squeak", tx)
			g := []int{0, 4, 7, 9, 12}
			a.sound("pluck"+num(g[min(m.combo-1, 4)]), tx)
		case 3:
			t.off = true
			m.take(t, tx, th)
		}
	}
}

// take: coins, stars, letters and helps.
func (m *running) take(t *runThing, x, h int) {
	a := m.a
	n := 1
	switch {
	case t.kind == '*' || t.name == "star":
		n = 5
		a.sound("star", x)
	case t.kind == 'o':
	case strings.HasPrefix(t.name, "l_"):
		n = 0
		m.word |= 1 << strings.IndexByte(runLetters, t.name[2])
		a.sound("star", x)
		if m.word == 31 {
			m.word = 0
			m.gold = 600
			m.count["word"]++
			a.sound("levelup", x)
			m.say(x, 60, "CLAWD!", px.Gold[5])
			m.gild()
		}
	default:
		n = 0
		m.help(t.name[2:])
		a.sound("magic", x)
	}
	if n > 0 {
		m.coins += n
		m.count["coins"] = m.coins
		m.dry = m.metres()
		if m.coinT == 0 { // coins that follow each other make a tune
			m.coinN = 0
		}
		m.coinT = 26
		a.sound("pluck"+num([]int{0, 4, 7, 9, 12}[m.coinN%5]), x)
		m.coinN++
	}
	a.burst(x, -h, 5+n, 240, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
}

func (m *running) help(id string) {
	w := m.w
	switch id {
	case "coffee":
		m.dash = 150 + []int{0, 60, 120, 210}[clamp(w.up("runner", "coffee"), 0, 3)]
		m.count["coffee"]++
		m.a.sound("sip", m.b.x>>8)
	case "bubble":
		m.shields = min(m.shields+1, 3)
	case "magnet":
		m.magnet = 540 + 120*w.up("runner", "magnet")
	case "spring":
		m.spring = 600
	case "shrink":
		m.tiny = 480
	}
	m.say(m.b.x>>8, 34, runHelps[id].String(), px.Sea[6])
}

var runHelps = map[string]Tx{"coffee": T("Coffee!", "咖啡！"), "bubble": T("Bubble", "泡泡"), "magnet": T("Magnet", "磁铁"), "spring": T("Spring shoes", "弹簧鞋"), "shrink": T("Tiny", "变小了")}

// gild turns everything that lies before him into coins.
func (m *running) gild() {
	x := m.b.x >> 8
	for _, t := range m.things {
		if t.off || t.x < x+20 || t.kind == 'o' || t.kind == '*' || t.kind == '?' {
			continue
		}
		m.a.burst(t.x, -t.h-6, 8, 300, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
		*t = runThing{kind: '*', x: t.x, h: min(t.h, 40) + 8, w: 14, ht: 14, part: t.part}
	}
}

// pull: the magnet.
func (m *running) pull() {
	if m.magnet == 0 && m.gold == 0 {
		return
	}
	r := []int{54, 76, 100, 130}[clamp(m.w.up("runner", "magnet"), 0, 3)]
	x, h := m.b.x>>8, m.b.h>>8+7
	for _, t := range m.things {
		if t.off || t.kind != 'o' && t.kind != '*' {
			continue
		}
		if dx, dh := x-t.x, h-t.h; dx*dx+dh*dh < r*r {
			t.x += dx/5 + sgn(dx) + m.speed()>>8
			t.h += dh/5 + sgn(dh)
		}
	}
}

// bump: he has run against something.
func (m *running) bump() {
	a, x := m.a, m.b.x>>8
	if m.safe > 0 || m.lift > 0 || m.over > 0 {
		return
	}
	if m.shields > 0 {
		m.shields--
		m.safe = 80
		a.sound("pop", x)
		a.burst(x, -m.b.h>>8-7, 18, 380, []uint8{px.Glow[5], px.Glow[3]}, 1, true)
		return
	}
	m.count["hits"]++
	a.quake = 10
	a.sound("bonk", x)
	a.burst(x+6, -m.b.h>>8-8, 10, 420, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
	m.slow, m.safe = 70, 100
	if m.chase > 0 {
		m.over = 1
		a.sound("gull", x-60)
		return
	}
	m.chase = 600 + min(m.metres(), 3000)/5
	a.sound("gull", x-140)
}

// fallen: out of a hole a bubble carries him.
func (m *running) fallen() {
	if m.shields == 0 {
		m.safe = 0
		m.bump()
		if m.over > 0 {
			return
		}
	} else {
		m.shields--
		m.a.sound("bubble", m.b.x>>8)
	}
	m.lift, m.b.vh, m.b.jumps, m.b.duck = 1, 0, 2, false
}

func (m *running) carry(press bool) {
	b := &m.b
	m.lift++
	b.x += m.speed()
	b.h += clamp(44<<8-b.h, -500, 620)
	b.ground, b.vh = false, 0
	free := true
	for i := -8; i < 46; i += 6 {
		if _, ok := m.floorAt(b.x>>8+i, 0); !ok {
			free = false
		}
	}
	if m.lift > 50 && free && (press || m.lift > 80) {
		m.lift, m.safe, b.jumps = 0, 50, 1
		m.a.sound("pop", b.x>>8)
		m.a.burst(b.x>>8, -b.h>>8-7, 14, 300, []uint8{px.Glow[5], px.Glow[3]}, 1, true)
	}
}

// clean forgets what lies behind him.
func (m *running) clean() {
	x, n := m.b.x>>8-300, 0
	for _, t := range m.things {
		if tx, _ := t.at(m.t); !t.off && (tx > x || t.x > x) {
			m.things[n] = t
			n++
		}
	}
	m.things = m.things[:n]
	for _, l := range []*[]runSpan{&m.gaps, &m.plats} {
		for len(*l) > 0 && (*l)[0].x1 < x {
			*l = (*l)[1:]
		}
	}
	n = 0
	for _, q := range m.words {
		if q.t++; q.t < 60 {
			m.words[n] = q
			n++
		}
	}
	m.words = m.words[:n]
}

func (m *running) say(x, h int, s string, col uint8) {
	if !m.demo {
		m.words = append(m.words, runWord{x: x, h: h, text: s, col: col})
	}
}

// passed: he runs by a neighbour who came so far, or by his own best.
func (m *running) passed() {
	if m.demo {
		return
	}
	for i := range m.marks {
		q := &m.marks[i]
		if q.by || m.metres() < q.n {
			continue
		}
		q.by = true
		s := pick("a new record!", "新纪录！")
		if q.who != "" {
			s = pick("ahead of ", "超过") + rivalName(q.who) + "!"
			if !m.g.Set.English {
				s = "超过" + rivalName(q.who) + "！"
			}
			m.coins += 5
		}
		m.say(m.b.x>>8, 52, s, px.Wood[8])
		m.a.sound("cheer", m.b.x>>8)
	}
}

// ---- small tasks: three at a time, everything within one run

type runTask struct {
	Name Tx
	Key  string
	N    int
}

var runTasks = []runTask{
	{T("Take 40 coins", "捡 40 枚钱币"), "coins", 40},
	{T("Jump on 5 bugs", "踩 5 只虫子"), "bugs", 5},
	{T("Reach the forest", "跑到森林"), "metres", 510},
	{T("Jump twice in the air 6 times", "二段跳 6 次"), "twice", 6},
	{T("300 metres without a coin", "连着 300 米不捡钱币"), "dry", 300},
	{T("3 bugs without touching the ground", "不落地连踩 3 只虫子"), "combo", 3},
	{T("Reach the city", "跑到电路城"), "metres", 1010},
	{T("Jump on the giant gull", "踩一脚大海鸥"), "gull", 1},
	{T("Take 120 coins", "捡 120 枚钱币"), "coins", 120},
	{T("Two coffees", "喝两杯咖啡"), "coffee", 2},
	{T("Spell CLAWD", "集齐 CLAWD"), "word", 1},
	{T("Reach the stars", "跑到星空"), "metres", 1510},
	{T("Jump on 20 bugs", "踩 20 只虫子"), "bugs", 20},
	{T("800 metres without a coin", "连着 800 米不捡钱币"), "dry", 800},
	{T("5 bugs without touching the ground", "不落地连踩 5 只虫子"), "combo", 5},
	{T("Send the gull home twice", "把大海鸥气走两次"), "gulls", 2},
	{T("Take 300 coins", "捡 300 枚钱币"), "coins", 300},
	{T("Reach 3000 metres", "跑到 3000 米"), "metres", 3000},
}

// open gives the three tasks that are to be done now.
func (m *running) open() (l []int) {
	for i := range runTasks {
		if m.w.Flags["run:task:"+num(i)] == 0 && len(l) < 3 {
			l = append(l, i)
		}
	}
	return
}

func (m *running) tasks() {
	if m.demo || m.t%6 != 0 {
		return
	}
	m.count["metres"], m.count["dry"] = m.metres(), m.metres()-m.dry
	for _, i := range m.open() {
		q := runTasks[i]
		if m.count[q.Key] < q.N {
			continue
		}
		m.w.Flags["run:task:"+num(i)] = 1
		m.extra += 20 + i*5
		m.done = append(m.done, q.Name.String())
		m.g.Toast("ticket", q.Name.String()+"  +"+num(20+i*5))
		m.a.sound("levelup", m.b.x>>8)
		if i == len(runTasks)-1 || len(m.open()) == 0 {
			m.w.give("look:medal", 1, 0)
		}
	}
}

// ---- the giant gull

// bigGull flies along with him; x counts from him.
type bigGull struct {
	st, t  int // 0 comes, 1 throws, 2 takes aim, 3 dives, 4 has been hit, 5 leaves, 6 has been beaten
	x, h   int // 1/256 of a pixel
	hp, n  int
	drops  int
	sulks  bool
	facing int
}

var gullDrops = []string{"icecream", "boot", "coconut", "sushi", "fries", "book", "pizza"}

func (q *bigGull) turn(st int) { q.st, q.t = st, 0 }

func (q *bigGull) step(m *running) {
	q.t++
	a, b := m.a, &m.b
	x := b.x >> 8
	glide := func(tx, th, n int) {
		q.x += (tx<<8 - q.x) / n
		q.h += (th<<8 - q.h) / n
	}
	switch q.st {
	case 0:
		if q.t == 1 {
			q.x, q.h = 330<<8, 130<<8
		}
		if glide(170, 96, 22); q.t > 80 {
			q.drops = 3 + m.gullAt/1000
			q.turn(1)
		}
	case 1:
		glide(178+px.Sin(q.t*2)*24>>14, 94+px.Sin(q.t*5)*6>>14, 16)
		if q.t%46 == 20 {
			if q.drops--; q.drops < 0 {
				q.turn(2)
				break
			}
			long := clamp(230*256/m.speed()-24, 26, 46)
			t := &runThing{kind: 'd', x: x + q.x>>8 + 6, h: q.h>>8 - 6, w: 10, ht: 8, born: m.t, long: long, name: One(a.r, gullDrops), part: fdiv(x, runPart)}
			m.things = append(m.things, t)
			a.sound("swish", t.x)
		}
	case 2:
		if glide(216, 74, 14); q.t == 8 {
			a.sound("gull", x+200)
		}
		if q.t > 54 {
			q.turn(3)
		}
	case 3:
		q.x -= 760 + m.speed()/4
		d := q.x>>8 - 8
		q.h = (5 + d*d*70/(208*208)) << 8
		if q.x < -170<<8 {
			q.n++
			if q.turn(0); q.n > 2 {
				q.turn(5)
			}
		}
		// he can jump on its back; it is large enough
		dx, bh, top := abs(q.x>>8), b.h>>8, q.h>>8+22
		if dx < 34 && m.over == 0 {
			if b.vh < 0 && bh >= top-10 && bh <= top+6 {
				q.hp--
				b.vh, b.jumps = runBounce+160, 1
				m.count["gull"]++
				m.coins += 10
				m.say(x, bh+20, "+10", px.Gold[5])
				a.sound("squeak", x)
				a.sound("gull", x)
				a.quake = 8
				a.burst(x+q.x>>8, -top, 26, 520, []uint8{px.Grey[7], px.Grey[6], px.Grey[5]}, 2, false)
				if q.turn(4); q.hp <= 0 {
					q.turn(6)
				}
			} else if bh < top-10 && bh+13 > q.h>>8 && dx < 26 {
				m.bump()
			}
		}
	case 4:
		q.h += 300 - q.t*4
		q.x += 700
		if q.t > 60 {
			q.drops = 3
			q.turn(1)
		}
	case 5: // it has had enough of him
		q.x += 500
		q.h += 420
		if q.t > 70 {
			m.leave()
		}
	case 6: // it falls behind the hills
		if q.t == 1 {
			a.sound("fanfare", x)
			m.count["gulls"]++
			for i := range 26 {
				m.things = append(m.things, &runThing{kind: 'o', x: x + 130 + i*13, h: 10 + abs(px.Sin(i*12))*42>>14, w: 10, ht: 10, part: fdiv(x, runPart)})
			}
			m.gift(x+130+27*13, 14, fdiv(x, runPart))
		}
		q.x += 300
		q.h += 700 - q.t*34
		if q.t > 90 {
			m.leave()
		}
	}
}

func (m *running) leave() {
	m.gull = nil
	m.gullAt += 1000
	m.next = m.b.x>>8 + 440
}

// ---- the robot: it looks a good second ahead and does what is best

// runPlans: what he could do (0 run on, 1 duck, 2 jump high, 3 jump low, 4 let go), after how many ticks, and what it costs him.
var runPlans = [...]struct{ do, at, cost int }{{0, 0, 0}, {1, 0, 6}, {4, 0, 3}, {2, 0, 34}, {3, 0, 34}, {2, 6, 34}, {2, 12, 34}, {2, 18, 34}, {2, 25, 34}, {2, 34, 34}, {2, 44, 34},
	{3, 8, 34}, {3, 18, 34}, {1, 10, 8}}

func (m *running) think() (press, hold, down bool) {
	b, x := &m.b, m.b.x>>8
	hold = b.vh > 0
	if m.t&1 == 1 { // he thinks every other tick
		return false, hold && m.plan != 3 && m.plan != 4, m.plan == 1
	}
	m.sees = m.sees[:0]
	for _, t := range m.things {
		if d := t.x - x; !t.off && d < 440 && d > -60 {
			m.sees = append(m.sees, *t)
		}
	}
	best, most := 0, -1<<30
	for i, p := range runPlans {
		jump := p.do == 2 || p.do == 3
		if p.do == 4 && !hold || jump && p.at == 0 && b.jumps > 1 {
			continue
		}
		n, coins := m.foresee(p.do, p.at, 84)
		v := n*100 + min(coins, 8)*16 - p.cost
		if jump && !b.ground { // the second jump is for need
			v -= 90
		}
		if v > most {
			best, most = i, v
		}
	}
	if m.plan = 0; runPlans[best].at > 0 {
		return false, hold, false
	}
	m.plan = runPlans[best].do
	return m.plan == 2 || m.plan == 3, m.plan == 2 || m.plan == 0 && hold, m.plan == 1
}

// foresee tries a plan. It tells after how many ticks something happens to him, and what he has collected by then.
func (m *running) foresee(do, at, n int) (last, coins int) {
	b, sp, pace := m.b, m.speed(), m.pace(m.b.x>>8)
	fall, strong := runFall, 256
	if m.landAt(b.x>>8) == 3 {
		fall = 44
	}
	if m.spring > 0 {
		strong = 326
	}
	if len(m.woke) < len(m.sees) {
		m.woke = make([]int, len(m.sees)+16)
	}
	clear(m.woke) // -1: it is gone, else when it has begun to move
	land, twice := -99, false
	for i := range n {
		press, hold, down := false, b.vh > 0 && do != 4, false
		switch {
		case do == 1:
			down = i >= at && i < at+26
		case (do == 2 || do == 3) && i >= at:
			press, hold = i == at, do == 2
		}
		if i > at+12 && !twice && b.vh < -300 && b.jumps < 2 && !b.ground { // a second jump, if there is nothing below him
			if _, ok := m.floorAt(b.x>>8+(b.h>>8)*sp>>10, 0); !ok && b.h < 26<<8 {
				press, hold, twice = true, true, true
			}
		}
		if b.step(sp, fall, press, hold, down, strong, m.floorAt) == 3 {
			land = i
		}
		if b.h < -10<<8 {
			return i, coins
		}
		x, now := b.x>>8, m.t+i+1
		for k := range m.sees {
			t := &m.sees[k]
			if d := t.x - x; m.woke[k] < 0 || d > 400 || d < -60 || t.vx == 0 && t.kind != 'm' && d > 40 {
				continue
			}
			c := *t
			if c.wakes(x, pace, sp) && m.woke[k] == 0 {
				m.woke[k] = now
			}
			if m.woke[k] > 0 {
				c.born = m.woke[k]
			}
			switch m.touch(&b, &c, now) {
			case 1:
				return i - max(0, 12-(i-land)), coins // whoever has just landed cannot help it
			case 2:
				m.woke[k] = -1
				b.vh, b.jumps = runBounce, 1
				coins += 2
			case 3:
				m.woke[k] = -1
				coins++
			}
		}
		if q := m.gull; q != nil && q.st == 3 {
			x := q.x>>8 - (760+sp/4)*(i+1)>>8
			d := x - 8
			h := 5 + d*d*70/(208*208)
			if bh := b.h >> 8; abs(x) < 30 {
				if b.vh < 0 && bh >= h+12 && bh <= h+28 {
					return n, coins + 20
				} else if bh < h+12 && bh+13 > h {
					return i, coins
				}
			}
		}
	}
	return n, coins
}

// wakes: whatever moves begins when he comes near.
func (t *runThing) wakes(x, pace, speed int) bool {
	return t.born == 0 && (t.vx != 0 && t.x+t.vx*runNear/pace < x+runNear || t.kind == 'm' && t.x < x+speed*(t.long+30)>>8)
}
