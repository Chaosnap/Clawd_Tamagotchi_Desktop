package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The balloon party, and the picture of the room with the board.

// ---- a party with balloons

const (
	blStar  uint8 = 5 + iota // before that: five colours
	blHeart                  // three darts more
	blBomb                   // takes those beside it along
)

type balloon struct {
	x, y, vy, t int
	kind        uint8
	gift        bool // a token hangs on it
	pop         int  // ticks since it has burst
}

type balloons struct {
	l            []balloon
	gifts        []bit
	darts, score int
	chain        int
	col          uint8 // of the last one
	t, wait      int
	burst, best  int
	tokens       int
	over, cool   int
}

// The board on the wall is 10 pixels wide and in the game 121: this is where the whole room of the game would be.
var dartGlass = [4]int{-13, -10, 106, 60}

var balloonGame = &gameInfo{ID: "balloons", At: "darts", Glass: dartGlass, Name: T("Balloon Party", "气球派对"), Unit: func(n int) string { return num(n) + pick(" points", " 分") }, Medals: [3]int{300, 700, 1300},
	Rivals: []rival{{"kernel", 980}, {"fern", 640}, {"pip", 420}, {"lumi", 210}, {"moss", 20}}}

func (p *balloons) open(m *darting) {
	*p = balloons{darts: 18}
	for i := range 5 {
		p.add(m, (150-i*24)<<8)
	}
}

func (p *balloons) add(m *darting, y int) {
	r := m.r
	b := balloon{x: r.In(108, 300) << 8, y: y, vy: r.In(100, 150) + min(p.t/40, 90), t: r.N(256), kind: uint8(r.N(3 + b2i(p.t > 500) + b2i(p.t > 1100)))}
	switch k := r.N(100); {
	case k < 7:
		b.kind, b.vy = blStar, b.vy+70
	case k < 13:
		b.kind = blHeart
	case k < 21 && p.t > 240:
		b.kind = blBomb
	case k < 30:
		b.gift = true
	}
	for _, q := range p.l { // not into another one
		if q.pop == 0 && abs(q.x-b.x) < 20<<8 && abs(q.y-b.y) < 26<<8 {
			b.y += 28 << 8
		}
	}
	p.l = append(p.l, b)
}

func (p *balloons) step(m *darting, h dartHands) {
	p.t++
	if p.cool > 0 {
		p.cool--
	}
	if p.wait--; p.wait <= 0 && p.over == 0 {
		p.add(m, 200<<8)
		p.wait = max(38-p.t/80, 16) + m.r.N(12)
	}
	n := 0
	for _, b := range p.l {
		if b.t++; b.pop > 0 {
			b.pop++
		} else {
			b.y -= b.vy
			b.x += px.Sin(b.t*2) * 40 >> 14
		}
		if b.y > -30<<8 && b.pop < 12 {
			p.l[n] = b
			n++
		}
	}
	p.l = p.l[:n]
	n = 0
	for _, q := range p.gifts {
		q.vy += 12
		if q.x, q.y = q.x+q.vx, q.y+q.vy; q.y < 172<<8 {
			p.gifts[n] = q
			n++
			continue
		}
		m.a.sound("clink", q.x>>8)
		m.a.burst(q.x>>8, 170, 8, 300, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
	}
	p.gifts = p.gifts[:n]
	if h.next && !m.hush && p.darts > 0 && p.cool == 0 && p.t > 10 {
		x, y := m.point()
		p.darts--
		p.cool = 14
		m.doing, m.doT = "dartthrow", 22
		m.throw(0, 72, 146, x-dartX<<8, y-dartY<<8, 12)
	}
	l := m.fly
	m.fly = nil
	for _, q := range l {
		if q.t++; q.t < q.n {
			m.fly = append(m.fly, q)
		} else {
			p.hit(m, q.x+dartX<<8, q.y+dartY<<8)
		}
	}
	if p.darts == 0 && len(m.fly) == 0 {
		if p.over++; p.over == 90 && !m.demo {
			m.finish()
		}
	}
}

// hit: a dart comes where a balloon may be, or several behind each other.
func (p *balloons) hit(m *darting, x, y int) {
	n := 0
	for i := range p.l {
		b := &p.l[i]
		dx, dy := (x-b.x)>>4, (y-b.y)>>4
		if b.pop == 0 && dx*dx*121+dy*dy*81 < 11200*256 {
			n++
			p.blow(m, b, n)
		}
	}
	if n > 0 {
		return
	}
	p.chain = 0
	if m.stuck = append(m.stuck, dartHit{x: x - dartX<<8, y: y - dartY<<8}); len(m.stuck) > 9 {
		m.stuck = m.stuck[1:]
	}
	m.a.sound("knock", x>>8)
}

// blow lets one burst; nth: how many this dart has got by now.
func (p *balloons) blow(m *darting, b *balloon, nth int) {
	x, y := b.x>>8, b.y>>8
	b.pop = 1
	p.burst++
	pts, col := 10, balloonInk(b.kind)
	switch b.kind {
	case blStar:
		p.chain = min(p.chain+1, 6)
		pts = 50
	case blHeart:
		p.darts += 3
		m.note(x, y-12, pick("+3 darts", "飞镖 +3"), px.Pink[4])
	case blBomb:
		m.a.quake = 8
		m.a.sound("bang", x)
		m.a.burst(x, y, 20, 700, []uint8{px.Glow[1], px.Glow[2]}, 2, true)
		for i := range p.l {
			if q := &p.l[i]; q.pop == 0 && dist(q.x-b.x, q.y-b.y) < 52<<8 {
				p.blow(m, q, nth)
			}
		}
	default:
		if p.chain == 0 || p.col != b.kind {
			p.chain = 0
		}
		p.chain = min(p.chain+1, 6)
		p.col = b.kind
		pts = 10 * p.chain
	}
	pts *= min(nth, 3)
	p.score += pts
	p.best = max(p.best, p.chain)
	if b.gift && p.tokens < 4 {
		p.tokens++
		p.gifts = append(p.gifts, bit{x: b.x, y: b.y + 24<<8, vx: m.r.In(-40, 40)})
	}
	m.note(x, y, "+"+num(pts), col)
	m.a.sound("pop", x)
	if p.chain > 1 {
		m.a.sound("pluck"+num([5]int{0, 4, 7, 9, 12}[min(p.chain-2, 4)]), x)
	}
	m.a.burst(x, y, 9, 420, []uint8{col}, 2, false)
}

func balloonInk(kind uint8) uint8 {
	return [8]uint8{px.Red[5], px.Blue[5], px.Green[5], px.Orange[4], px.Purple[5], px.Glow[2], px.Pink[4], px.Grey[5]}[kind]
}

func (p *balloons) finish(m *darting, again, menu func()) {
	w := m.w
	if p.burst == 0 {
		menu()
		return
	}
	word := num(p.burst) + pick(" balloons. The longest chain: ", " 只气球。同色最多连了 ") + num(p.best) + pick(".", " 只。")
	v := w.reckon(balloonGame, p.score, p.score/30, w.tokens(p.tokens+p.score/250), word, again)
	v.menu = menu
}

// think: the robot likes to stay with a colour.
func (p *balloons) think(m *darting) (h dartHands) {
	h.mx, h.my = -1, -1
	best, bx, by := -1<<60, 0, 0
	for i := range p.l {
		b := &p.l[i]
		if b.pop > 0 || b.y > 134<<8 || b.y < 26<<8 {
			continue
		}
		x, y := b.x, b.y-b.vy*13
		v := -dist(x-m.x, y-m.y)>>8 + 40*b2i(b.kind == p.col || b.kind >= blStar) - (134-b.y>>8)/4
		if v > best {
			best, bx, by = v, x, y
		}
	}
	if best == -1<<60 {
		return
	}
	sx, sy := m.sway(m.age + 1)
	dx, dy := bx-sx-m.x, by-sy-m.y
	m.x, m.y = m.x+clamp(dx/6, -420, 420), m.y+clamp(dy/6, -420, 420)
	h.next = dist(dx, dy) < 900 && p.t%5 == 0
	return
}

// ---- the picture

var (
	dartBulbs   = px.Swap([]uint8{px.Glow[3]}, []uint8{px.Grey[3]})
	balloonMaps = [5]*px.Map{nil, px.Swap(px.Red, px.Blue), px.Swap(px.Red, px.Green), px.Swap(px.Red, px.Orange), px.Swap(px.Red, px.Purple)}
)

// blown gives a picture whose pixels are n times as large.
func blown(p *px.Pic, n int) *px.Pic {
	q := px.NewPic(p.W*n, p.H*n, p.AX*n, p.AY*n)
	for y := range q.H {
		for x := range q.W {
			q.P[y*q.Stride+x] = p.P[y/n*p.Stride+x/n]
		}
	}
	return q
}

// large draws somebody who stands close to the viewer.
func (a *arena) large(p *px.Pic, x, y, n int, o px.Opt) { a.body(blown(p, n), x, y, o) }

func (m *darting) paint() {
	a := m.a
	a.X, a.Y = -(m.rock(m.age) >> 8), 0
	if m.demo {
		a.X -= 74
	}
	dark := m.habit() == "dark"
	if dark {
		a.open([3]int{40, 38, 58})
	} else {
		a.open([3]int{124, 108, 116})
	}
	pub := px.Get("o_pub").F[0]
	for i := -1; i <= 1; i++ {
		a.pic(pub, i*320, 0, px.Opt{})
	}
	m.outside()
	if dark {
		a.frame("o_lampbar", 0, dartX, -2, px.Opt{Map: dartBulbs})
	} else {
		a.sprite("o_lampbar", dartX, -2, px.Opt{})
		a.lamp(dartX, 56, 150, px.RGB(255, 208, 150), 120)
		a.lamp(44, 150, 78, px.RGB(255, 222, 190), 150)
		a.lamp(276, 150, 78, px.RGB(255, 222, 190), 150)
	}
	if m.mode == dartParty {
		a.frame("o_doors", 0, dartX, 7, px.Opt{})
	} else {
		m.board()
	}
	m.darts()
	if m.mode == dartParty {
		m.balloonsIn()
	}
	if m.paw >= 230 {
		m.catch()
	}
	if m.foe != nil {
		m.other()
	}
	q := &m.him
	a.glaze(q.X>>8-15, 176, 30, 3, 0, 90)
	if q.pic != nil {
		a.large(q.pic, q.X>>8+q.px*2, q.Y>>8+q.py*2, 2, px.Opt{Flip: q.flip, Lit: 110})
	}
	a.close(56)
}

// outside is what one sees through the window: the sky of this hour, and the weather.
func (m *darting) outside() {
	w, a := m.w, m.a
	air := w.nowAir()
	h := hourOf(solar(w.Clock.Min(), w.season()), air)
	if h.stars < 100 {
		for j := range 44 {
			if j < 21 || j > 22 {
				col := px.Mix(h.top, h.low, j*256/44)&0xFFFFFF | runFinal
				a.C.Box(241-a.X, 17+j, 32, 1, col)
				a.C.Box(275-a.X, 17+j, 32, 1, col)
			}
		}
	}
	n := max(air.Rain, air.Snow) / 10
	for i := range n {
		x, y := hash(i, 3, 5)%64, 0
		if air.Snow > air.Rain {
			y = (hash(i, 7, 5) + m.a.T/4) % 44
		} else {
			y = (hash(i, 7, 5) + m.a.T*2) % 44
		}
		if x += 2 * b2i(x > 31); y != 21 && y != 22 {
			a.rect(241+x, 17+y, 1, 1+b2i(air.Rain >= air.Snow && y != 20 && y < 43), px.Grey[6])
		}
	}
}

func (m *darting) board() {
	a := m.a
	p := px.Get("o_board").F[0]
	if m.habit() == "blank" && (m.phase != dpHello || m.t > 90) {
		p = px.Get("o_boardblank").F[0]
	}
	if m.ang&255 != 0 {
		p = spin(p, m.ang)
	}
	a.C.Disc(dartX-a.X+2, dartY-a.Y+4, 61, 61, px.Earth[0])
	a.pic(p, dartX, dartY, px.Opt{})
	if m.bugT > 0 {
		a.pic(px.Get("o_bug").At(a.T), dartX+m.bug[0]>>8, dartY+m.bug[1]>>8, px.Opt{Flip: m.bug[2] < m.bug[0], Lit: 170})
	}
	if m.habit() == "wind" { // which way the fan blows
		x := 100
		if m.wind < 0 {
			x = 220
		}
		a.large(px.Get("o_sock").F[clamp(abs(m.wind)/4, 0, 2)], x, 10, 2, px.Opt{Flip: m.wind < 0, Lit: 150})
	}
}

func (m *darting) dartMap(who int) *px.Map {
	if who == 0 || m.foe == nil {
		return nil
	}
	return px.Swap([]uint8{px.Red[3]}, []uint8{folkByID(m.foe.Who).Col()})
}

// darts paints those in the board and those in the air.
func (m *darting) darts() {
	a := m.a
	for i := range m.stuck {
		q := &m.stuck[i]
		x, y := dartX+q.x>>8, dartY+q.y>>8+q.gone*q.gone/9
		if y > 176 {
			continue
		}
		if q.t < 8 && q.gone == 0 {
			x += q.t>>1&1*2 - 1
		} else if q.gone == 0 {
			a.glaze(x+1-8*q.who, y+4, 7, 5, 0, 70)
		}
		a.frame("o_dart", 0, x, y, px.Opt{Flip: q.who == 1, Map: m.dartMap(q.who), Lit: 120})
	}
	for _, q := range m.fly {
		k := q.t * 256 / q.n
		x, y := q.x0+(dartX+q.x>>8-q.x0)*k>>8, q.y0+(dartY+q.y>>8-q.y0)*k>>8-k*(256-k)*22>>14
		if q.n > 100 {
			y += px.Sin(q.t*3) * 2 >> 14
		}
		a.frame("o_dartfly", min(k>>6, 3), x, y, px.Opt{Flip: q.who == 1, Map: m.dartMap(q.who), Lit: 170})
	}
}

// catch paints the paw that wants a dart.
func (m *darting) catch() {
	if m.pawAt < 0 || m.pawAt >= len(m.stuck) {
		return
	}
	a, q := m.a, &m.stuck[m.pawAt]
	x, y := dartX+q.x>>8+2, dartY+q.y>>8
	in, dx := smooth(min(m.paw-230, 70)*256/70), 0
	switch {
	case m.paw > 330:
		in = smooth(max(364-m.paw, 0) * 256 / 34)
	case m.paw > 306:
		dx = (m.paw>>2&1*2 - 1) * 2
	}
	y = -16 + (y+16)*in>>8
	a.rect(x-5+dx/2, -4, 10, y-2, px.Grey[2])
	a.frame("w_paw", 0, x+dx, y, px.Opt{})
}

// other is the neighbour who plays against him.
func (m *darting) other() {
	a := m.a
	d := folkByID(m.foe.Who)
	s := px.Get(d.Sprite)
	f := s.F[0]
	if len(s.F) > 1 && (a.T+len(d.ID)*37)%190 < 7 {
		f = s.F[1]
	}
	hop := px.Sin(m.foeHop%16*8) * 9 >> 14
	if m.foe.Who == "lumi" { // she flies, and she is the lamp
		x, y := m.moth()
		a.lamp(x, y, 74, px.RGB(255, 232, 176), 250+a.flicker(3, 14))
		a.pic(s.F[a.T/6%len(s.F)], x, y, px.Opt{Lit: 240})
		if a.T%9 == 0 {
			a.spit(x+a.r.In(-4, 4), y+3, a.r.In(-20, 20), 40, 0, 40, px.Glow[2], 0, 1, true)
		}
		return
	}
	a.glaze(262-f.W, 176, f.W*2, 3, 0, 90)
	a.large(f, 262, 177-hop-d.Hover, 2, px.Opt{Flip: true, Lit: 110})
}

func (m *darting) balloonsIn() {
	a := m.a
	for i := range m.party.l {
		b := &m.party.l[i]
		x, y := b.x>>8, b.y>>8
		if b.pop > 0 {
			a.large(px.Get("o_pop").F[min(b.pop/5, 1)], x, y, 2, px.Opt{Map: px.Swap([]uint8{px.Red[3]}, []uint8{balloonInk(b.kind)}), Lit: 255})
			continue
		}
		if b.gift {
			a.sprite("z_gift", x, y+24, px.Opt{Lit: 120})
		}
		name, o := "o_balloon", px.Opt{Lit: 130}
		switch b.kind {
		case blStar:
			name = "o_balloonstar"
			a.lamp(x, y, 26, px.RGB(255, 220, 120), 110)
		case blHeart:
			name = "o_balloonheart"
		case blBomb:
			name = "o_balloonbomb"
		default:
			o.Map = balloonMaps[b.kind]
		}
		a.sprite(name, x, y, o)
	}
	for _, q := range m.party.gifts {
		a.sprite("z_gift", q.x>>8, q.y>>8, px.Opt{Lit: 130})
	}
}

// ---- what is written over it

func (m *darting) instruments(on bool) {
	g, a := m.g, m.a
	c := g.C
	m.slate()
	var used [][3]int // the newest stands at its dart, older ones that are in its way move up
	for i := len(m.notes) - 1; i >= 0; i-- {
		q := m.notes[i]
		x, y := a.screen(q.x, q.y)
		wd := px.Text12.Width(q.text)
		x, y = x-wd/2, y-22-min(q.t, 16)
		for _, o := range used {
			if x < o[1]+4 && o[0] < x+wd+4 && abs(y-o[2]) < 14 {
				y = o[2] - 14
			}
		}
		used = append(used, [3]int{x, x + wd, y})
		px.Text12.Outlined(c, x, y, q.text, q.col, px.Ink[1])
	}
	if m.callT > 0 {
		n := 3
		if m.callT > 64 && m.callT&2 != 0 && m.phase != dpOver {
			n = 4
		}
		x, y := W/2, 274
		if g.show != nil { // the words of the show stand there
			x, y = 540, 222
		}
		g.huge(m.call, x, y, n, m.callCol)
	}
	party := m.mode == dartParty && m.party.over == 0
	if on && (party || m.phase == dpAim && m.loosed < 3 && !m.void[0] && m.mode != dartParty) {
		m.mark()
	}
	if m.sayT > 0 && m.foe != nil {
		x, y := 262, 136
		if m.foe.Who == "lumi" {
			x, y = m.moth()
			x, y = x-a.X, y-8
		}
		g.bubble(x*2, y*2, m.say, m.sayT)
	}
	switch {
	case m.callT > 0:
	case party && m.party.t < 400:
		g.keyRow(336, [][2]string{{g.keyName(KA), pick("throw", "扔")}})
	case m.mode != dartParty && m.phase == dpAim && m.visits < 2:
		g.keyRow(336, [][2]string{{g.keyName(KA), pick("hold, aim, let go", "按住，瞄准，松手")}, {g.keyName(KC), pick("hold his breath", "屏住呼吸")}})
	}
}

// keyRow writes some keys and what they do beside each other in the middle of the picture.
func (g *Game) keyRow(y int, l [][2]string) {
	if g.show != nil { // nobody plays, and the words of the show stand here
		return
	}
	wd := -14
	for _, q := range l {
		wd += capWidth(q[0]) + px.Text12.Width(q[1]) + 20
	}
	x := (W - wd) / 2 &^ 1
	g.C.Glaze(x-6, y-3, wd+12, 22, nightInk, 160)
	for _, q := range l {
		x += g.keyCap(x, y, q[0], false) + 6
		px.Text12.Text(g.C, x, y+1, q[1], px.Wood[8], -1)
		x += px.Text12.Width(q[1]) + 14
	}
}

// mark shows where he points, and how exactly.
func (m *darting) mark() {
	g, c := m.g, m.g.C
	x, y := m.point()
	x, y = x>>7&^1, y>>7&^1
	if m.pull > 0 {
		r := m.ring(m.pull) >> 7
		col := px.Wood[8]
		if r <= 4 {
			col = px.Glow[2]
		}
		g.rim(x+1, y+1, max(r, 2)+4, max(r, 2)+4, 2, px.Ink[1])
		g.rim(x+1, y+1, max(r, 2)+2, max(r, 2)+2, 2, col)
	}
	for _, q := range [4][4]int{{-14, 0, 8, 2}, {8, 0, 8, 2}, {0, -14, 2, 8}, {0, 8, 2, 8}} {
		c.Rect(x+q[0], y+q[1]+2, q[2], q[3], px.Ink[1])
		c.Rect(x+q[0], y+q[1], q[2], q[3], px.Grey[7])
	}
	c.Rect(x, y, 2, 2, px.Orange[3])
	if m.breath < 250 {
		c.Rect(x-13, y+21, 28, 6, px.Ink[1])
		col := px.Sea[5]
		if m.gasp > 0 {
			col = px.Red[4]
		}
		c.Rect(x-12, y+22, max(m.breath, 0)*26>>8, 4, col)
	}
}

// slate writes with chalk who has how much left.
func (m *darting) slate() {
	g := m.g
	c := g.C
	x, y := m.a.screen(11, 17)
	white, soft, gold := px.Wood[8], px.Sea[5], px.Gold[4]
	big := func(s string, x, y int, col uint8) { px.Text12.Big(c, x-px.Text12.Width(s), y, s, col) }
	rule := func(y int) { c.Rect(x+6, y, 132, 2, px.Sea[2]) }
	if m.mode == dartParty {
		p := &m.party
		px.Text12.Center(c, x, y+6, 144, pick("Points", "得分"), soft)
		big(num(p.score), x+72, y+24, white)
		rule(y + 56)
		px.Text12.Center(c, x, y+64, 144, pick("darts  ", "飞镖  ")+num(p.darts), white)
		if p.chain > 1 {
			big("×"+num(p.chain), x+72, y+88, balloonInk(p.col))
			px.Text12.Center(c, x, y+122, 144, pick("same colour", "同色连击"), soft)
		} else {
			for i, s := range px.Text12.Wrap(pick("The same colour again counts more.", "接着打同一种颜色，分数会翻。"), 128) {
				px.Text12.Center(c, x, y+92+i*16, 144, s, soft)
			}
		}
		return
	}
	who := b2i(m.phase == dpFoe)
	if m.mode == dartAlone {
		px.Text12.Center(c, x, y+6, 144, pick("Practice", "练习"), soft)
		big(num(m.sum[0]), x+72, y+24, white)
		rule(y + 54)
		px.Text12.Center(c, x, y+62, 144, pick("best  ", "最好  ")+num(max(m.top, m.before)), gold)
	} else {
		px.Text12.Center(c, x, y+4, 72, pick("Clawd", "小克"), soft)
		px.Text12.Center(c, x+72, y+4, 72, rivalName(m.foe.Who), soft)
		if m.phase != dpOver && m.phase != dpHello {
			c.Rect(x+18+72*who, y+20, 36, 2, px.Orange[3])
		}
		big(num(m.left[0]), x+36, y+26, white)
		big(num(m.left[1]), x+108, y+26, white)
		rule(y + 54)
		n := max(len(m.logs[0]), len(m.logs[1]))
		for i := max(0, n-3); i < n; i++ {
			for k := range 2 {
				if i < len(m.logs[k]) {
					px.Text10.Center(c, x+72*k, y+60+(i-max(0, n-3))*14, 72, num(m.logs[k][i]), soft)
				}
			}
		}
	}
	rule(y + 106)
	k := 0
	for i := range m.stuck { // the darts of this visit
		if q := &m.stuck[i]; q.gone == 0 && q.who == who && k < 3 {
			px.Text12.Center(c, x+4+k*46, y+112, 46, dartGoal{q.n, q.k}.String(), white)
			k++
		}
	}
	for ; k < 3; k++ {
		c.Rect(x+25+k*46, y+118, 4, 4, px.Sea[2])
	}
	switch {
	case m.habit() == "wind":
		s := "→ "
		if m.wind < 0 {
			s = "← "
		}
		px.Text12.Center(c, x, y+136, 144, pick("wind  ", "风  ")+strings.Repeat(s, (abs(m.wind)+2)/3), gold)
	case m.mode == dartDuel && m.phase == dpAim && m.loosed < 3:
		if l := dartRoute(m.left[0], 3-m.loosed, m.foe.Double); l != nil {
			s := ""
			for i, q := range l {
				if i > 0 {
					s += "  "
				}
				s += q.String()
			}
			px.Text12.Center(c, x, y+136, 144, "→ "+s, gold)
		}
	}
}

// ---- the list of those who want to play

type dartList struct {
	m     *darting
	t, at int
}

// Over leaves the room visible.
func (q *dartList) Over() {}

// Run shows ten faces and what is special about them.
func (q *dartList) Run(g *Game, on bool) {
	q.t++
	m, w, c, u := q.m, g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(q.t*20, 140))
	const wd, ht, bw, bh = 584, 310, 104, 92
	x, y := (W-wd)/2, (H-ht)/2&^1
	g.Window(x, y, wd, ht, pick("Opponents", "对手")+"   "+num(w.dartWon())+"/10", 0)
	u.begin("dartlist", on)
	if q.t == 1 {
		u.Focus("o" + num(q.at))
	}
	picked := -1
	for i := range dartFoes {
		f := &dartFoes[i]
		bx, by, open := x+16+i%5*(bw+8), y+32+i/5*(bh+8), w.dartOpen(i)
		if open {
			hot, hit := u.Area("o"+num(i), bx, by, bw, bh)
			u.own()
			if hot {
				q.at = i
			}
			if hit {
				picked = i
			}
		}
		got := w.Flags["darts:"+f.Who]
		fill, ink, o := px.Wood[7], cInk, px.Opt{}
		switch {
		case got > 0:
			fill = px.Gold[5]
		case !open:
			ink, o = cLine, px.Opt{Tint: px.Pal[px.Wood[5]], TintA: 255}
		}
		g.box(bx, by, bw, bh, fill)
		d := folkByID(f.Who)
		g.standing(px.Get(d.Sprite).F[0], bx+bw/2, by+50, 72, 42, 2, o)
		px.Text12.Center(c, bx, by+55, bw, d.Name.String(), ink)
		s := num(f.From)
		if f.Double {
			s += "  2×"
		}
		if open {
			px.Text10.Center(c, bx, by+72, bw, s, cDim)
		} else {
			g.sprite("j_lock", bx+bw/2, by+78, px.Opt{})
		}
		for k := range got {
			c.Rect(bx+6+k*10, by+6, 6, 6, px.Orange[2])
		}
		if i == q.at {
			g.markBox([4]int{bx, by, bw, bh})
		}
	}
	f := &dartFoes[q.at]
	g.line(x+16, y+240, wd-32)
	px.Text12.Text(c, x+20, y+250, rivalName(f.Who), px.Crab[2], -1)
	s := f.Rule.String()
	if w.Flags["darts:"+f.Who] > 0 {
		s = f.Lose.String()
	}
	g.para(x+100, y+250, wd-250, s, cInk)
	if u.Key(KA, x+wd-120, y+266) && picked < 0 {
		picked = q.at
	}
	u.end()
	px.Text12.Text(c, x+wd-96, y+267, pick("A game", "来一局"), cInk, -1)
	switch {
	case picked >= 0 && q.t > 4:
		g.Pop()
		if _, ok := g.Top().(*front); ok {
			g.Pop()
		}
		m.open(dartDuel, picked)
		g.Sound("ok")
	case on && (g.In.Press(KB) || g.In.Press(KMenu)):
		g.Pop()
		m.hush = true
		g.Sound("back")
	}
}
