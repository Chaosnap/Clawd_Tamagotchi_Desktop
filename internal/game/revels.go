package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What one does at a feast. Every feast has something of its own; it lasts a minute or less, can be done as often as one likes, and ends
// by itself when he lives alone. Here is what all of them share, in the files after it the plays themselves.

// revel is the play of a feast.
type revel struct {
	Name  Tx
	Intro Tx
	After [2]Tx // the host's words when it went so so, and when it went well
	Diary Tx
	Do    func(s *S) int // 0 to 3 stars, -1: he has left it
}

var revels = map[string]*revel{}

// ---- keys

const (
	tapUp = iota
	tapDown
	tapLeft
	tapRight
	tapAct
)

// sure: he is being filmed, and hits every note.
func (w *World) sure() bool { return w.g.show != nil }

// tapped is the key that was pressed in this moment, -1 if there was none. When nobody steers it is the one that the play has put into
// w.bot (counted from 1).
func (w *World) tapped() int {
	k := w.bot - 1
	w.bot = 0
	if !w.steered() {
		return k
	}
	in := w.g.In
	for i, b := range [4]Btn{KUp, KDown, KLeft, KRight} {
		if in.Press(b) {
			return i
		}
	}
	if in.MHit&1 != 0 {
		for i, q := range w.tiles {
			if q[2] > 0 && in.in(q[0], q[1], q[2], q[3]) {
				return i
			}
		}
	}
	if in.Press(KA) || in.MHit&1 != 0 {
		return tapAct
	}
	return -1
}

// quits tells whether the player has had enough.
func (w *World) quits() bool {
	return w.steered() && (w.g.In.Press(KB) || w.g.In.Press(KMenu) || w.g.In.MHit&2 != 0)
}

// guide gives the direction in which something is steered that stands at (x, y) on the screen: by the keys, or towards the mouse while
// its button is held. When nobody steers it goes to where the play wants it.
func (w *World) guide(x, y, bx, by int) (dx, dy int) {
	if w.steered() {
		in := w.g.In
		if in.MHeld&1 == 0 {
			return in.Dir()
		}
		bx, by = in.MX, in.MY
	}
	if abs(bx-x) > 6 {
		dx = sgn(bx - x)
	}
	if abs(by-y) > 6 {
		dy = sgn(by - y)
	}
	return
}

// choose lets the player pick an answer; when nobody steers he takes the right one in most cases.
func (s *S) pick(who, text string, right int, opts ...string) int {
	w := s.W
	if w.steered() {
		return s.Ask(who, text, opts...)
	}
	s.say(who, text)
	k := right
	if right < 0 || !w.rnd.P(70) {
		k = w.rnd.N(len(opts))
	}
	s.say("hero", opts[k])
	return k
}

// ---- the head line of a play

var starAt = [3]int{30, 60, 88} // for so many percent of the points there is another star

// bout is what a play shows: its name, the points, the clock, which keys do what.
type bout struct {
	Name   string
	Help   []string // key, what it does, key, what it does
	n, of  int      // points and what is possible; of = 0: nothing is counted
	t, all int      // ticks that are left, and all of them; 0: there is no clock
	age    int
	word   string // the last remark
	col    uint8
	wordT  int
	Draw   func(g *Game)
}

func (b *bout) say(word string, col uint8) { b.word, b.col, b.wordT = word, col, 44 }

func (b *bout) stars() (n int) {
	k := b.n * 100 / max(1, b.of)
	for _, p := range starAt {
		n += b2i(k >= p)
	}
	return
}

var nightInk = px.RGB(24, 18, 40)

// shadeBox is a dark glass on which light letters can be read.
func (g *Game) shadeBox(x, y, w, h int) {
	g.C.Glaze(x+2, y, w-4, h, nightInk, 180)
	g.C.Glaze(x, y+2, 2, h-4, nightInk, 180)
	g.C.Glaze(x+w-2, y+2, 2, h-4, nightInk, 180)
}

func (b *bout) paint(g *Game) {
	c := g.C
	b.age++
	if b.Draw != nil {
		b.Draw(g)
	}
	if b.wordT > 0 {
		b.wordT--
		g.huge(b.word, W/2, 76-(44-b.wordT)/5, 2, b.col)
	}
	if g.show != nil { // there it needs neither a name nor an explanation
		return
	}
	const wd = 232
	ht := 22
	if b.of > 0 {
		ht += 10
	}
	x, y := (W-wd)/2, 8-(12-min(b.age, 12))*4
	g.shadeBox(x, y, wd, ht)
	px.Text12.Text(c, x+10, y+4, b.Name, px.Wood[8], -1)
	if b.of > 0 {
		n, bw := b.stars(), wd-20
		for i := range 3 {
			s := "j_nostar"
			if i < n {
				s = "j_star"
			}
			g.sprite(s, x+wd-44+i*14, y+9, px.Opt{})
		}
		c.Rect(x+10, y+22, bw, 4, px.Ink[2])
		c.Rect(x+10, y+22, bw*clamp(b.n, 0, b.of)/b.of, 4, px.Gold[4])
		for _, p := range starAt {
			c.Rect(x+10+bw*p/100, y+20, 2, 8, px.Wood[8])
		}
	}
	if b.all > 0 {
		k := px.Mint[3]
		if b.t < b.all/4 {
			k = px.Red[5]
		}
		c.Rect(x+10, y+ht-3, (wd-20)*max(0, b.t)/b.all, 2, k)
	}
	if len(b.Help) > 1 && b.age < 500 {
		n := 12
		for i := 0; i+1 < len(b.Help); i += 2 {
			n += capWidth(b.Help[i]) + px.Text12.Width(b.Help[i+1]) + 20
		}
		n -= 6
		x := (W - n) / 2
		y := H - 26 + max(0, b.age-480)*2
		g.shadeBox(x, y-4, n, 24)
		x += 10
		for i := 0; i+1 < len(b.Help); i += 2 {
			x += g.keyCap(x, y, b.Help[i], false) + 6
			px.Text12.Text(c, x, y+1, b.Help[i+1], px.Wood[8], -1)
			x += px.Text12.Width(b.Help[i+1]) + 14
		}
	}
}

// bout runs a play: step is called in every tick until it gives false, the clock has run out, or the player leaves; then it is false.
func (s *S) bout(b *bout, step func(t int) bool) bool {
	w := s.W
	b.age, b.t = 0, b.all
	w.board = b.paint
	for t := 0; ; t++ {
		if w.quits() {
			w.g.Sound("back")
			w.board = nil
			s.Wait(1)
			return false
		}
		if b.all > 0 {
			if b.t--; b.t <= 0 {
				return true
			}
		}
		if !step(t) {
			return true
		}
		s.Wait(1)
	}
}

// arrows names the four keys for the help line.
func (g *Game) arrows() string { return "←↑↓→" }

// huge writes with letters n times as large, with an edge round them, around the middle x.
func (g *Game) huge(s string, x, y, n int, col uint8) {
	wd := px.Text12.Width(s)
	if wd == 0 {
		return
	}
	t := px.NewCanvas(wd+2, 15)
	px.Text12.Text(t, 1, 1, s, px.Grey[7], -1)
	x -= wd * n / 2
	for pass := range 2 {
		for j := range t.H {
			for i := range t.W {
				if t.P[j*t.W+i]&0xFFFFFF == 0 {
					continue
				}
				if pass == 0 {
					g.C.Rect(x+i*n-2, y+j*n-2, n+4, n+4, cEdge)
				} else {
					g.C.Rect(x+i*n, y+j*n, n, n, col)
				}
			}
		}
	}
}

// bigStars is the result: up to three stars that pop up one after the other.
func (g *Game) bigStars(x, y, n, t int) {
	for i := range 3 {
		at := 10 + i*20
		s, k := "j_nostar", 5
		if i < n && t >= at {
			if s = "j_star"; t-at < 8 {
				k = 5 + (9-t+at)/3
			}
			if t == at {
				g.Sound("star")
			}
		}
		if px.Has(s) {
			g.pic(px.Get(s).F[0], x-64+i*64, y+8-b2i(i == 1)*10, k, px.Opt{})
		}
	}
}

// ---- moving about in a play

// glide goes straight to a point, also over an edge that cannot be crossed on foot.
func (s *S) glide(x, y, speed int) {
	a := s.A
	for range 2400 {
		dx, dy := x<<8+128-a.X, y<<8+128-a.Y
		d := isqrt((dx>>2)*(dx>>2)+(dy>>2)*(dy>>2)) << 2
		if d <= speed {
			a.X, a.Y = x<<8+128, y<<8+128
			return
		}
		a.X += dx * speed / d
		a.Y += dy * speed / d
		a.face(dx, dy/2)
		a.moved = speed
		s.Wait(1)
	}
}

// leap jumps to a point in n ticks.
func (s *S) leap(x, y, high, n int) {
	a := s.A
	x0, y0 := a.X, a.Y
	for i := 1; i <= n; i++ {
		a.X, a.Y = x0+(x<<8+128-x0)*i/n, y0+(y<<8+128-y0)*i/n
		a.Z = px.Sin(i*128/n) * high >> 14
		s.Wait(1)
	}
	a.Z = 0
}

// mount climbs onto the stage at the plaza.
func (s *S) mount(x int) {
	line := s.W.here.Spot.Line
	s.Walk(clamp(x, 134, 226), line+14)
	s.A.set = "jump"
	s.leap(x, line-6, 14, 18)
	s.A.set, s.A.Dir = "", Front
}

// called gives the first thing with a picture of this name.
func (p *Place) called(name string) *Thing {
	for _, t := range p.Things {
		if t.S.Name == name {
			return t
		}
	}
	return nil
}

// swayAll lets everybody who is here hop in time; t counts ticks, per of them are a beat.
func (w *World) swayAll(t, per, high int) {
	for i, f := range w.folk {
		if f.Place != w.here || f.rest {
			continue
		}
		k := (t + i%2*per/2) % per * 128 / per
		f.hop = px.Sin(k) * high >> 14
	}
}

// stepBack lets the camera go away from the plaza until all of it is in the picture, or come back.
func (s *S) stepBack(far bool) {
	w := s.W
	if w.afar == far {
		return
	}
	w.g.Turn(turnPull, "", !far, func() { w.afar = far })
	w.g.Sound("swish")
	s.Wait(2)
	s.settle()
}

// gaze turns the camera to a point, softly; nobody has to follow it by hand.
func (s *S) gaze(x, y, n int) {
	w := s.W
	hx, hy := w.hero.Px()
	from := [2]int{hx, hy - 28}
	if w.camTo != nil {
		from = *w.camTo
	}
	for i := 1; i <= n; i++ {
		k := smooth(i * 256 / n)
		w.camTo = &[2]int{lerp(from[0], x, k), lerp(from[1], y, k)}
		s.Wait(1)
	}
}

// ---- a dance

type note struct{ at, key, q, t, slip int } // q: 0 it is still coming, 1 missed, 2 good, 3 perfect; t: since when

// dance is a play with arrows that glide into a ring; they want to be touched while they are in it.
type dance struct {
	Name  Tx
	Beats int
	Per   int // ticks of a beat
	Set   string
	Moves [4]string           // what he does for up, down, left, right
	Hit   func(q, n, all int) // after every arrow: how well, how many so far, of how many
	Each  func(t int)
	Cue   string
}

// the patterns of a bar, in halves of a beat; the later ones are fuller.
var bars = [][]int{{0, 4}, {0, 2, 4, 6}, {0, 2, 4}, {0, 4, 6}, {0, 2, 3, 4}, {0, 3, 4, 6}, {0, 2, 4, 5, 6}, {0, 2, 3, 4, 6}, {0, 1, 2, 4, 6}}

func (s *S) dance(d *dance) int {
	w, r := s.W, s.W.rnd
	var l []*note
	at, last := 8*d.Per, r.N(4) // two bars until the first one arrives
	for b := range d.Beats / 4 {
		k := r.N(min(len(bars), 3+b))
		if b < 2 {
			k = b
		}
		for i, h := range bars[k] {
			if i%2 == 0 || r.P(45) {
				last = (last + r.In(1, 3)) % 4
			}
			slip := r.In(-4, 4)
			if w.sure() {
				slip /= 2
			} else if r.P(18) {
				slip = r.In(6, 16)
			}
			l = append(l, &note{at: at + h*d.Per/2, key: last, slip: slip})
		}
		at += 4 * d.Per
	}
	g := w.g
	b := &bout{Name: d.Name.String(), of: 3 * len(l), Help: []string{g.arrows(), pick("when the arrow is in the ring", "箭头进圈时按同一个方向"), g.keyName(KA), pick("fits every arrow", "哪个箭头都行，分数低一点")}}
	now, glow, glowKey, row, hits, moveT, begun := 0, 0, 0, 0, 0, 0, false
	b.Draw = func(g *Game) {
		c := g.C
		const x0, y0, wd = 110, H - 74, 420
		const ring = x0 + 46
		g.shadeBox(x0, y0, wd, 40)
		for k := range 8 { // the beats
			x := ring + (k*d.Per-now%d.Per)*2
			if x > ring+18 && x < x0+wd-4 {
				c.Glaze(x, y0+4, 2, 32, px.RGB(255, 246, 220), 40)
			}
		}
		k := px.Wood[8]
		if glow > 0 {
			k = arrowCols[glowKey][1]
		}
		e := glow / 3
		for _, q := range [4][4]int{{-16 - e, -16 - e, 32 + 2*e, 2}, {-16 - e, 14 + e, 32 + 2*e, 2}, {-16 - e, -14 - e, 2, 28 + 2*e}, {14 + e, -14 - e, 2, 28 + 2*e}} {
			c.Rect(ring+q[0], y0+20+q[1], q[2], q[3], k)
		}
		for i := len(l) - 1; i >= 0; i-- {
			n := l[i]
			x, y, a := ring+(n.at-now)*2, y0+20, 0
			if n.q > 1 { // it flies up
				x, y, a = ring, y-(now-n.t)*2, (now-n.t)*14
			} else if n.q == 1 {
				a = 120 + (now-n.t)*8
			}
			if x < x0+14 || x > x0+wd-14 || a > 250 {
				continue
			}
			g.arrowNote(x, y, n.key, a)
		}
		if row > 3 {
			px.Text12.Outlined(c, ring-px.Text12.Width("×"+num(row))/2, y0-16, "×"+num(row), px.Gold[5], cEdge)
		}
	}
	done := s.bout(b, func(t int) bool {
		if now = t; !begun { // from here on tune and arrows go together
			begun = true
			w.beat(d.Cue, d.Per)
		}
		glow = max(0, glow-1)
		g.drum(t, d.Per)
		w.swayAll(t, d.Per, 4)
		if d.Each != nil {
			d.Each(t)
		}
		score := func(n *note, q int) {
			n.q, n.t = q, t
			if q > 1 {
				b.n += q
				hits++
				row++
				glow, glowKey, moveT = 10, n.key, 20
				s.A.clip, s.A.set = nil, d.Moves[n.key]
				if q == 3 {
					b.say(pick("Perfect", "漂亮"), px.Gold[5])
				} else {
					b.say(pick("Good", "不错"), px.Mint[4])
				}
				g.Sound("pluck" + num([]int{12, 4, 7, 9}[n.key]))
			} else {
				row = 0
				b.say(pick("Missed", "漏了"), px.Grey[5])
			}
			if d.Hit != nil {
				d.Hit(q, hits, len(l))
			}
		}
		if moveT > 0 {
			if moveT--; moveT == 0 {
				s.A.set = d.Set
			}
		}
		if s.A.set == "" {
			s.A.set = d.Set
		}
		var best *note
		for _, n := range l {
			if n.q != 0 {
				continue
			}
			if t > n.at+11 {
				score(n, 1)
				continue
			}
			if abs(n.at-t) <= 11 && (best == nil || abs(n.at-t) < abs(best.at-t)) {
				best = n
			}
			if !w.steered() && t == n.at+n.slip {
				w.bot = n.key + 1
			}
		}
		if k := w.tapped(); k >= 0 && best != nil {
			switch {
			case k == best.key && abs(best.at-t) <= 5:
				score(best, 3)
			case k == best.key || k == tapAct:
				score(best, 2)
			default:
				score(best, 1)
			}
		}
		return t < at+20
	})
	w.cue, s.A.set = "", ""
	w.swayAll(0, 32, 0)
	if !done {
		return -1
	}
	return b.stars()
}

var arrowCols = [4][2]uint8{{px.Pink[2], px.Pink[4]}, {px.Blue[3], px.Blue[5]}, {px.Green[3], px.Green[5]}, {px.Orange[2], px.Orange[4]}}

var arrowPic = [7]string{"...x...", "..xxx..", ".xxxxx.", "xxxxxxx", "..xxx..", "..xxx..", "..xxx.."}

// arrowNote draws an arrow on a small tile around (x, y); a: how much one can see through it.
func (g *Game) arrowNote(x, y, key, a int) {
	if a > 160 {
		return
	}
	q := arrowCols[key]
	g.block(x-11, y-10, 22, 22, cEdge, 1)
	g.block(x-11, y-12, 22, 22, q[0], 1)
	for j, l := range arrowPic {
		for i, ch := range l {
			if ch == '.' {
				continue
			}
			u, v := i-3, j-3
			switch key {
			case tapDown:
				v = -v
			case tapLeft:
				u, v = v, u
			case tapRight:
				u, v = -v, u
			}
			g.C.Rect(x+u*2-1, y-1+v*2-1, 2, 2, px.Wood[8])
		}
	}
	if a > 100 {
		g.C.Glaze(x-11, y-12, 22, 24, nightInk, 150)
	}
}

// ---- Christmas Eve: every note lights a lamp on the tree

// fairTree draws the lamps on the tree of the plaza; Data of them are lit.
func fairTree(v *View, t *Thing) {
	i := 0
	for j := range 6 {
		n := 7 - j
		hw := 19 - j*3
		for k := range n {
			x := t.X - hw + k*2*hw/max(1, n-1)
			y := t.Y - 14 - j*10 - (k%2)*2 + abs(k*2-n+1)/2
			on := i < t.Data
			col := [6]uint8{px.Glow[0], px.Glow[2], px.Glow[4], px.Glow[5], px.Glow[8], px.Glow[1]}[(i*5+j)%6]
			if on && (v.T/24+i)%5 != 0 {
				v.Dot(x, y, 2, 2, col)
			} else {
				v.Dot(x, y, 2, 2, px.Pine[1])
			}
			i++
		}
	}
	lit := min(t.Data, i)
	if lit > 0 {
		for _, q := range [3][3]int{{0, 22, 0}, {-8, 38, 4}, {5, 56, 8}} {
			v.Light(Glow{X: t.X + q[0], Y: t.Y + 4, R: 30 + lit, Col: px.Pal[[3]uint8{px.Glow[1], px.Glow[2], px.Glow[8]}[q[2]/4]] & 0xFFFFFF, A: 30 + lit*4, H: q[1]}, false, nil)
		}
	}
	c := px.Gold[2]
	if t.Data >= 40 {
		c = px.Glow[2]
		v.Light(Glow{X: t.X, Y: t.Y + 4, R: 84, Col: px.RGB(255, 226, 150), A: 220, H: 74}, false, nil)
	}
	for _, q := range [4][4]int{{0, -78, 1, 7}, {-3, -76, 7, 2}, {-2, -74, 5, 1}, {-2, -73, 2, 2}} {
		v.Dot(t.X+q[0], t.Y+q[1], q[2], q[3], c)
	}
	v.Dot(t.X+1, t.Y-73, 2, 2, c)
}

const treeLamps = 27

func lightTree(s *S) int {
	w := s.W
	line := w.here.Spot.Line
	tree := w.here.called("y_fairtree")
	if tree == nil {
		return 3
	}
	tree.Data = 0
	s.Walk(158, line+15)
	s.A.Dir = Front
	n := s.dance(&dance{Name: T("Light the tree", "点亮圣诞树"), Beats: 36, Per: 40, Set: "sing", Moves: [4]string{"cheer", "clap", "wave", "wave2"}, Cue: "carol", Hit: func(q, n, all int) {
		tree.Data = n * treeLamps / max(1, all)
		if q > 1 {
			w.spit(fMagic, tree.X+w.rnd.In(-16, 16), tree.Y+1, w.rnd.In(14, 60), 0, 0, 30, 0, 40, px.Glow[2], 0)
		}
	}})
	if n < 0 {
		tree.Data = treeLamps
		return n
	}
	w.board = nil // the last note is gone: now the tree has the picture to itself
	tree.Data = treeLamps
	s.A.Dir = Right
	s.Wait(30)
	w.g.Sound("drum")
	s.Wait(40)
	tree.Data = 40
	w.g.flash = 120
	w.g.Sound("fanfare")
	for range 26 {
		a := w.rnd.N(256)
		w.spit(fSpark, tree.X, tree.Y+1, 75, px.Cos(a)*w.rnd.In(60, 190)>>14, 0, px.Sin(a)*w.rnd.In(60, 190)>>14, 5, w.rnd.In(40, 80), px.Glow[2], px.Glow[1])
	}
	s.A.set = "cheer"
	w.cheers(300)
	s.stepBack(true)
	s.Wait(150)
	s.stepBack(false)
	s.A.set = ""
	w.Flags["stocking"] = w.Clock.Day() + 1
	return n
}

// ---- Christmas: presents that have lost their names

type swap struct {
	Who      string
	Clue, Is Tx
}

var swaps = []swap{
	{"otto", T("It goes glug when he shakes it. It would like to float.", "摇一摇，咕嘟咕嘟，好像很想浮起来。"), T("a bath duck that has seen the sea", "一只见过大海的洗澡鸭")},
	{"hoot", T("Square and heavy. It smells of dust and quiet evenings.", "方方的，很沉，闻着像灰尘和安静的晚上。"), T("a novel, last page first", "一本把结局放在第一页的小说")},
	{"kernel", T("It rustles. The box is clearly better than what is in it.", "沙沙响。这盒子明显比里面的东西好。"), T("the box", "就是这个盒子")},
	{"bolt", T("Full of fluff. On purpose.", "里面全是绒毛，而且是故意放的。"), T("a brand new brush", "一把崭新的刷子")},
	{"lumi", T("Light as nothing, and something glows through the paper.", "轻得像没有东西，光从包装纸里透出来。"), T("a night light shaped like the moon", "一盏月亮形的小夜灯")},
	{"pagu", T("It rattles like coins. The price is still on it, crossed out twice.", "哗啦啦像硬币响。价签还在，划掉了两次。"), T("a bigger house, inflatable", "一间大一号的充气房子")},
	{"fern", T("Damp. Somebody has watered this present.", "潮乎乎的，有人给这份礼物浇过水。"), T("a jar of rain, hardly used", "一罐雨，九成新")},
	{"pip", T("Address, stamp, and it has been forwarded twice already.", "写了地址，贴了邮票，已经被转寄过两次。"), T("a bag that all the letters fit into", "一个装得下所有信的邮包")},
	{"moss", T("It arrived last, and it says: no hurry.", "它最后一个到，上面写着：不急。"), T("a calendar with nine months of spring", "一本有九个月是春天的日历")},
	{"null", T("There is nothing in it. Somebody thought about this for a long time.", "里面什么都没有，看得出挑了很久。"), T("nothing, beautifully wrapped", "一份包装精美的“没有”")},
}

func swapPresents(s *S) int {
	w, r := s.W, s.W.rnd
	line := w.here.Spot.Line
	order := r.shuffle(len(swaps))
	right := 0
	for i := range 4 {
		q := swaps[order[i]]
		s.Walk(182+r.In(-8, 8), line+15)
		s.A.Dir = Front
		s.A.hold, s.A.holdT = "gift", 90000
		w.g.Sound("paper")
		s.Do("shake")
		l := []string{q.Who}
		for _, k := range r.shuffle(len(swaps)) {
			if len(l) < 3 && swaps[k].Who != q.Who {
				l = append(l, swaps[k].Who)
			}
		}
		o := r.shuffle(3)
		names, at := make([]string, 3), 0
		for j, k := range o {
			names[j] = folkByID(l[k]).Name.String()
			if k == 0 {
				at = j
			}
		}
		k := s.pick("hero", pick("Present "+num(i+1)+" of 4 has lost its name. ", "第 "+num(i+1)+" 份礼物（共 4 份）的名字掉了。")+q.Clue.String(), at, names...)
		s.Hush()
		to := w.folkOf(l[o[k]])
		if to == nil {
			continue
		}
		fx, fy := to.Px()
		side := 18
		if fx > 180 {
			side = -18
		}
		s.Walk(fx+side, clamp(fy, line+8, line+22))
		s.FaceTo(fx, fy)
		s.A.hold, s.A.holdT = "", 0
		s.Do("give")
		if k == at {
			right++
			w.g.Sound("happy")
			to.emote("heart", 90)
			for range 2 {
				w.fly(&to.Actor, "heart")
				for j := range 16 {
					to.hop = px.Sin(j*8) * 8 >> 14
					s.Wait(1)
				}
			}
			s.Say(q.Who, T("For me? It is "+q.Is.En+"! How did you know?", "给我的？是"+q.Is.Zh+"！你怎么知道的？"))
			w.Friends[q.Who].P = min(100, w.Friends[q.Who].P+2)
		} else {
			w.g.Sound("pop")
			to.emote("query", 80)
			s.Say(l[o[k]], T("Oh, "+q.Is.En+". Lovely. I will … pass it on to "+folkByID(q.Who).Name.En+".", "哦，是"+q.Is.Zh+"。真好。我……替你转交给"+folkByID(q.Who).Name.Zh+"吧。"))
		}
		s.Hush()
	}
	return [5]int{0, 1, 2, 2, 3}[right]
}

// shuffle gives the numbers from 0 to n-1 in a new order.
func (r *Rand) shuffle(n int) []int {
	l := make([]int, n)
	for i := range l {
		j := r.N(i + 1)
		l[i] = l[j]
		l[j] = i
	}
	return l
}

// ---- New Year's Eve: the wishes of the crowd are fired into the sky

var skyKeys = [4]string{"heart", "smile", "star", "crab"} // up, down, left, right

// skyPic draws the picture of a rocket with dots of n pixels.
func (g *Game) skyPic(shape string, x, y, n int, col uint8) {
	p := skyPics[shape]
	for j, l := range p {
		for i, ch := range l {
			if ch != '.' {
				g.C.Rect(x-len(l)*n/2+i*n, y-len(p)*n/2+j*n, n, n, col)
			}
		}
	}
}

func directSky(s *S) int {
	w, r := s.W, s.W.rnd
	line := w.here.Spot.Line
	g := w.g
	s.mount(180)
	s.A.set = "conduct"
	s.stepBack(true)
	wish, left, most, n, last := -1, 0, 0, 0, -1
	const rounds = 14
	b := &bout{Name: pick("What the crowd wants to see", "大家想看什么烟花"), of: 3 * rounds, Help: []string{g.arrows(), pick("fire the picture that they call for", "放出大家喊的那个图案")}}
	b.Draw = func(g *Game) {
		if wish >= 0 {
			g.box(W/2-34, 50, 68, 52, px.Ink[2])
			g.skyPic(skyKeys[wish], W/2, 74, 4, arrowCols[wish][1])
			g.C.Rect(W/2-28, 94, 56*left/max(1, most), 4, px.Gold[4])
		}
		for i, k := range skyKeys { // which key has which picture
			x := W/2 - 132 + [4]int{88, 176, 0, 264}[i]
			w.tiles[i] = [4]int{x - 34, H - 64, 68, 30}
			g.shadeBox(x-34, H-64, 68, 30)
			g.arrowNote(x-18, H-49, i, 0)
			g.skyPic(k, x+14, H-49, 2, arrowCols[i][1])
		}
	}
	pause := 40
	if !s.bout(b, func(t int) bool {
		w.swayAll(t, 60, 3)
		if wish < 0 {
			if pause--; pause <= 0 {
				if n == rounds {
					return false
				}
				n++
				for wish = r.N(4); wish == last; wish = r.N(4) {
				}
				last = wish
				most = max(64, 150-n*7)
				left = most
				for _, f := range w.folk {
					if f.Place == w.here && r.P(40) {
						f.emote("bang", 50)
					}
				}
				g.Sound("happy")
			}
			w.tapped()
			return true
		}
		left--
		if !w.steered() && left == most/2 {
			w.bot = wish + 1
			if r.P(14) && !w.sure() {
				w.bot = 1 + (wish+1)%4
			}
		}
		switch k := w.tapped(); {
		case left <= 0:
			b.say(pick("Too late", "晚了一步"), px.Grey[5])
			wish, pause = -1, 24
		case k < 0 || k == tapAct:
		case k == wish:
			if left > most/2 {
				b.n += 3
				b.say(pick("Perfect", "漂亮"), px.Gold[5])
			} else {
				b.n += 2
				b.say(pick("Good", "不错"), px.Mint[4])
			}
			w.rocket(180+r.In(-90, 90), line-2, skyKeys[wish])
			s.A.clip, s.A.set = nil, "conduct"
			wish, pause = -1, 26
		default:
			b.say(pick("A dud", "哑炮"), px.Grey[5])
			g.Sound("fizz")
			for range 10 {
				w.spit(fSmoke, 180, line-2, 14, r.In(-60, 60), 0, r.In(20, 90), 0, 50, px.Grey[4], 0)
			}
			wish, pause = -1, 30
		}
		return true
	}) {
		s.stepBack(false)
		return -1
	}
	for i := range 7 {
		w.rocket(70+i*37, line-2, []string{"", "willow", "ring", "heart", "ring", "palm", ""}[i])
		s.Wait(16)
	}
	s.A.set = "cheer"
	s.Wait(150)
	s.stepBack(false)
	return b.stars()
}

// ---- New Year's Day: the first sunrise

var resolutions = []Tx{T("Go to bed earlier", "早点睡"), T("Drink more water, less coffee", "多喝水，少喝咖啡"), T("Finish one thing that was begun", "把一件开了头的事做完"), T("Nothing. Stay as we are", "什么都不改，就这样挺好")}

func firstSun(s *S) int {
	w := s.W
	s.Hush()
	line := w.here.Spot.Line
	hx, hy := s.A.Px()
	p := w.places["peak"]
	up := [3]string{"bolt", "moss", "pip"}
	w.g.Turn(turnPage, "", false, func() {
		_, y := p.Near(104, p.Spots["in"][1], 12)
		w.goTo("peak", 104, y, Right)
		for i, id := range up {
			if f := w.folkOf(id); f != nil {
				f.put(p, 128+i*20, y-3+i*3)
				w.direct(f, func(s *S) {
					for {
						s.Wait(60)
					}
				})
				f.Dir = Left
			}
		}
		q := dayWeather{W: Sunny, To: 1440, Way: 1}
		q.fill(func(i, n int) int { return n / 2 })
		a := q.air(w.Clock.Day(), 400, w.season(), 0)
		a.White, a.Cloud = max(120, w.airTo.White), 70
		w.light = &staged{372, a}
	})
	s.Wait(2)
	s.settle()
	s.A.set = "sit"
	s.A.Dir = Right
	w.camTo = &[2]int{118, 104}
	lines := map[int][2]Tx{
		60:  {T("bolt", ""), T("In four minutes. Statistically it has always worked.", "还有四分钟。从统计上看，它每次都成功了。")},
		420: {T("moss", ""), T("I left on Tuesday to be here in time.", "为了赶上，我上周二就出发了。")},
		780: {T("pip", ""), T("There! No. That was a lamp.", "出来了！不对，那是盏灯。")},
	}
	for t := range 1500 {
		if t%22 == 0 {
			w.light.min = min(438, w.light.min+1)
		}
		if l, ok := lines[t]; ok {
			if a := w.actorOf(l[0].En); a != nil {
				a.speak(l[1], w.Name)
			}
		}
		if t == 1160 {
			w.g.Sound("fanfare")
			s.A.set = "cheer"
			for _, id := range up {
				if f := w.folkOf(id); f != nil {
					f.emote("stars", 90)
				}
			}
		}
		if w.quits() && t > 60 {
			break
		}
		s.Wait(1)
	}
	s.A.set = ""
	year := w.Clock.Today().Y
	if k := w.Flags["resolve"]; k > 0 && w.Flags["resolveY"] < year && k <= len(resolutions) {
		done := s.pick("bolt", pick("Last year you wrote down: “"+resolutions[k-1].En+"”. I kept the note. Did it work out?", "去年你写的是“"+resolutions[k-1].Zh+"”，字条我还留着。做到了吗？"), 0, pick("Yes, really", "真的做到了"), pick("Mostly. In spirit", "大体上吧，心意到了"), pick("Which note?", "什么字条？"))
		s.Say("bolt", [3]Tx{
			T("Then you may tear it up. That is the best part.", "那就撕掉吧，这一步最痛快。"),
			T("Spirit counts. I have swept many corners in spirit.", "心意也算数。我用心意扫过很多角落。"),
			T("I swept it up just now. A fresh start.", "刚刚被我扫走了，正好重新开始。")}[clamp(done, 0, 2)])
	}
	names := make([]string, len(resolutions))
	for i, q := range resolutions {
		names[i] = q.String()
	}
	k := s.pick("bolt", pick("A new year, a new note. What shall I write down?", "新的一年，新的字条。写点什么？"), -1, names...)
	w.Flags["resolve"], w.Flags["resolveY"] = k+1, year
	s.Say("bolt", T("Written down. I will ask again in a year. I never forget, I am only sometimes switched off.", "记好了，一年后我再来问。我从不忘事，只是偶尔关机。"))
	s.Hush()
	w.camTo = nil
	w.g.Turn(turnPage, "", true, func() {
		w.light = nil
		w.loose()
		w.goTo("fair", hx, clamp(hy, line+4, line+22), Front)
	})
	s.Wait(2)
	s.settle()
	return 3
}

// ---- midnight

// tickFeast is what happens on feast days without being asked for.
func (w *World) tickFeast() {
	f := w.feast
	if f == nil {
		w.toGo, w.led = 0, ""
		return
	}
	if f.ID == "birthday" {
		w.tickBirthday()
	}
	if f.ID == "yearend" || f.ID == "eve" {
		left, rest := 0, 0 // of the last ten seconds; until midnight
		if w.Clock.Own {
			if rest = 1440 - w.Clock.Min(); rest <= 10 && rest > 0 {
				left = rest
			}
		} else {
			t := w.g.In.Now
			if rest = 86400 - t.Hour()*3600 - t.Minute()*60 - t.Second(); rest <= 10 {
				left = rest
			}
		}
		if left != w.toGo {
			if left == 0 && w.toGo == 1 {
				w.midnight(f)
			} else if left > 0 {
				w.g.Sound("tick")
			}
			w.toGo, w.toGoT = left, 0
		}
		w.toGoT++
		if w.T%20 == 0 && f.ID == "yearend" {
			switch m := w.Clock.Min(); {
			case m < 300 || w.Flags["midnight"] == w.Clock.Day()+1:
				w.led = num(w.Clock.Wall().Y)
			case w.Clock.Own:
				w.led = num(rest)
			default:
				w.led = num(rest/3600) + ":" + two(rest/60%60) + ":" + two(rest%60)
			}
		}
	}
	if f.ID == "code" {
		w.led = "1024"
	}
	// in the evening of the loud feasts a rocket goes up now and then somewhere behind the houses
	if m := w.Clock.Min(); w.here == w.land && (m > 1140 || m < 60) && w.T%600 == 599 && slices.Contains([]string{"yearend", "eve", "spring", "summer", "newyear", "birthday"}, f.ID) && w.rnd.P(45) && w.light == nil && len(w.rockets) == 0 {
		w.rocket(w.camX+w.rnd.In(-120, 120), w.camY+w.rnd.In(20, 70), One(w.rnd, []string{"", "ring", "willow", "palm", "heart", "star"}))
	}
}

func two(n int) string {
	if n < 10 {
		return "0" + num(n)
	}
	return num(n)
}

// midnight: the new year begins, wherever he is.
func (w *World) midnight(f *Feast) {
	day := w.Clock.Day()
	if w.Flags["midnight"] == day+1 {
		return
	}
	w.Flags["midnight"] = day + 1
	w.g.Sound("fanfare")
	w.g.flash = 160
	y := w.Clock.Wall().Y
	if w.Clock.Wall().M == 12 && !w.Clock.Own {
		y++
	}
	w.give("firework", 3, 2)
	w.feel(0, 0, 200)
	w.note(T("Midnight. Everybody counted backwards and nobody got lost.", "零点。大家一起倒数，谁也没数丢。"), "firework")
	if h := w.hero; !h.busy() || h.soft && h.set != "bed" && h.set != "sleep" {
		h.stop()
		w.run(&h.Actor, true, func(s *S) {
			s.Look(Front)
			s.Loop("cheer", 240)
			s.Do("heartarms")
			w.thinks(T("Happy new year, @. Glad you are here.", "新年快乐，@。你在真好。"))
			s.Loop("happy", 200)
		})
	}
	for _, o := range w.folk {
		if o.Place == w.here && !o.rest {
			o.emote("heart", 160)
		}
	}
	if w.here.Inside() { // one hears them, and the windows light up
		w.show(func(s *S) {
			for range 26 {
				w.g.Sound("burst")
				w.g.flash = max(w.g.flash, w.rnd.In(20, 70))
				s.Wait(w.rnd.In(16, 50))
			}
		})
		return
	}
	w.show(func(s *S) {
		text := "text:" + num(y)
		if f.ID == "eve" {
			text = "text:" + pick("Good luck", "恭喜发财")
		}
		l := []string{"", "ring", text, "heart", "willow", "star", "palm", "", "crab", "smile", "ring", text, "willow", "", "heart", "palm"}
		at := w.here
		for i := range 40 {
			if w.here != at {
				return
			}
			x, yy := w.camX+w.rnd.In(-110, 110), w.camY+w.rnd.In(20, 60)
			if q := w.here.Spot; q != nil {
				yy = q.Line - 2
			}
			sh := l[i%len(l)]
			if len(sh) > 5 {
				x = w.camX
			}
			w.rocket(x, yy, sh)
			s.Wait(w.rnd.In(18, 60))
		}
	})
}

// countdown paints the last ten seconds.
func (g *Game) countdown(w *World) {
	n := 9 - min(4, w.toGoT/5)
	g.huge(num(w.toGo), W/2, 44, n, px.Gold[5])
}
