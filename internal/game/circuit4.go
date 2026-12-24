package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The picture of the repair shop: a desk seen from above, the board in the light of a lamp, a note with what is wrong, and he with his iron.

// The colours of a wire: nothing in it, yellow, blue, both.
var wireCols = [4]uint8{px.Orange[1], px.Glow[2], px.Glow[5], px.Glow[8]}

// The glass of a lamp for yellow and for blue current, dark and shining.
var wireGlass = [2][2]*px.Map{
	{px.Swap([]uint8{px.Grey[5], px.Grey[7]}, []uint8{px.Gold[2], px.Gold[4]}), px.Swap([]uint8{px.Gold[5]}, []uint8{px.Glow[2]})},
	{px.Swap([]uint8{px.Grey[5], px.Grey[7]}, []uint8{px.Blue[4], px.Blue[6]}), px.Swap([]uint8{px.Gold[5]}, []uint8{px.Glow[5]})},
}

var wireBlue = px.Swap([]uint8{px.Gold[4]}, []uint8{px.Blue[5]}) // a battery for the other colour
var wireHot = px.Swap([]uint8{px.Sea[2], px.Sea[3], px.Sea[4]}, []uint8{px.Sea[3], px.Sea[4], px.Sea[5]})

// origin gives the upper left corner of the board.
func (m *wiring) origin() (x, y int) {
	w, h := m.q.W*wireS, m.q.H*wireS
	return clamp(209-w/2, 110, 312-w), 90 - h/2
}

// middle gives the middle of a piece.
func (m *wiring) middle(i int) (x, y int) {
	x, y = m.origin()
	return x + i%m.q.W*wireS + wireS/2, y + i/m.q.W*wireS + wireS/2
}

func (m *wiring) beat() int { return m.t / wireBeat % 4 }

// shown gives the colour that one sees at a side of a piece at this moment.
func (m *wiring) shown(side int) int {
	if n := m.since[side]; n == 0 || m.t < n {
		return 0
	}
	v := m.q.v[side] >> m.beat() & 0x11
	return b2i(v&1 != 0) + 2*b2i(v&16 != 0)
}

// order is the slip that belongs to this board.
func (m *wiring) order() *wireOrder {
	n := m.no
	switch m.mode {
	case wireDay:
		n = mod(m.w.Clock.Day()*7, len(wireOrders))
	case wireOn:
		n = int((m.seed + uint64(m.no)*23) % uint64(len(wireOrders)))
	}
	return &wireOrders[n]
}

// spin turns a square picture round its middle; quarter turns are exact.
func spin(p *px.Pic, a int) *px.Pic {
	if a&255 == 0 {
		return p
	}
	o := px.NewPic(p.W, p.H, p.AX, p.AY)
	s, c := px.Sin(a), px.Sin(a+64)
	for y := range o.H {
		for x := range o.W {
			dx, dy := x*2+1-p.W, y*2+1-p.H
			sx, sy := (dx*c+dy*s)>>14+p.W, (dy*c-dx*s)>>14+p.H
			if sx >= 0 && sy >= 0 && sx>>1 < p.W && sy>>1 < p.H {
				o.P[y*o.Stride+x] = p.P[sy>>1*p.Stride+sx>>1]
			}
		}
	}
	return o
}

// strand paints one wire of a piece; aside: it passes the middle, because another one is there.
func strand(b *px.Pic, m uint8, aside bool, cols [4]int) {
	if aside && m != endUp|endDown && m != endLeft|endRight {
		k := wireCols[cols[0]]
		for d := range 4 {
			if m>>d&1 != 0 {
				k = wireCols[cols[d]]
			}
		}
		for i := range 9 {
			switch m {
			case endUp | endRight:
				b.Rect(-2+i, -10+i, 4, 4, k)
			case endRight | endDown:
				b.Rect(6-i, -2+i, 4, 4, k)
			case endDown | endLeft:
				b.Rect(-2-i, 6-i, 4, 4, k)
			case endLeft | endUp:
				b.Rect(-10+i, -2-i, 4, 4, k)
			}
		}
		return
	}
	for d := range 4 {
		if m>>d&1 != 0 {
			r := [4][4]int{{-2, -10, 4, 12}, {-2, -2, 12, 4}, {-2, -2, 4, 12}, {-10, -2, 12, 4}}[d]
			b.Rect(r[0], r[1], r[2], r[3], wireCols[cols[d]])
		}
	}
}

// piece gives the picture of the wires and the part of a piece. cols: the colours at its sides before it is turned; a: how far it is
// turned, 256 is once round.
func (m *wiring) piece(p *chip, cols [4]int, a int) *px.Pic {
	key := int(p.k) | int(p.arms[0])<<4 | int(p.arms[1])<<8 | a&255>>2<<20
	for d, k := range cols {
		key |= k << (12 + d*2)
	}
	if q := m.pics[key]; q != nil {
		return q
	}
	b := px.NewPic(28, 28, 14, 14)
	if a&63 != 0 {
		b.Put(px.Get("w_plate").F[0], 0, 0, px.Opt{})
	}
	strand(b, p.arms[0], p.k == chTwin, cols)
	if p.k == chTwin && p.arms[1] == endUp|endDown { // the bridge
		b.Rect(-4, -5, 8, 10, px.Sea[3])
	} else if p.k == chTwin && p.arms[1] == endLeft|endRight {
		b.Rect(-5, -4, 10, 8, px.Sea[3])
	}
	strand(b, p.arms[1], p.k == chTwin, cols)
	switch p.k {
	case chDiode:
		b.Put(px.Get("w_diode").F[0], 0, 0, px.Opt{})
	case chDelay:
		b.Put(px.Get("w_snail").F[0], 0, 0, px.Opt{})
	case chNot, chAnd, chOr, chXor:
		b.Put(px.Get("w_gate").F[0], 0, 0, px.Opt{})
	}
	b = spin(b, a&255)
	m.pics[key] = b
	return b
}

// angle: how far a piece is turned at this moment.
func (p *chip) angle() int { return int(p.rot)*64 - int(p.way)*int(p.turn)*64/wireTurn }

// draw paints a piece.
func (m *wiring) draw(i int) {
	a, p := m.a, &m.q.c[i]
	x, y := m.middle(i)
	if m.shake > 0 && m.shakeAt == i {
		x += px.Sin(m.shake*32) * 2 >> 14
	}
	hot := i == m.cy*m.q.W+m.cx && m.over == 0
	switch {
	case p.k == chNone:
		a.rect(x-1, y-1, 2, 2, px.Sea[2])
		return
	case p.k == chPart:
		a.frame("w_part"+num(int(p.val)), 0, x, y, px.Opt{})
		return
	case p.turn > 0:
	case p.turns() || p.k == chSwitch:
		o := px.Opt{}
		if hot {
			o.Map = wireHot
		}
		a.frame("w_plate", 0, x, y, o)
	default:
		a.frame("w_seat", 0, x, y, px.Opt{})
	}
	if m.hint > 0 && m.hintAt == i {
		a.glaze(x-9, y-9, 18, 18, px.RGB(255, 210, 90), 70+px.Sin(m.hint*6)*50>>14)
	}
	var cols [4]int
	seen := 0
	for d := range 4 {
		if p.turn == 0 {
			k := m.shown(i*4 + d)
			cols[(d-int(p.rot))&3] = k
			if p.ends()>>d&1 != 0 {
				seen |= k
			}
		}
	}
	a.pic(m.piece(p, cols, p.angle()), x, y, px.Opt{})
	if seen > 0 {
		a.lamp(x, y, 17, px.Pal[wireCols[seen]]&0xFFFFFF, 34)
	}
	switch p.k {
	case chSource:
		switch p.val {
		case yellow:
			a.frame("w_battery", 0, x, y, px.Opt{})
		case blue:
			a.frame("w_battery", 0, x, y, px.Opt{Map: wireBlue})
		default:
			a.frame("w_clock", [4]int{0, 1, 2, 1}[m.beat()], x, y+1, px.Opt{})
		}
	case chSwitch:
		a.frame("w_switch", b2i(p.on), x, y, px.Opt{})
	case chLamp:
		m.lamp(i, x, y, seen)
	}
}

// lamp paints what wants something: a lamp, or a cat that wants nothing.
func (m *wiring) lamp(i, x, y, seen int) {
	a, p := m.a, &m.q.c[i]
	if p.val == 0 {
		n := m.a.T / 40 % 2
		if seen > 0 {
			n = 2
			x += m.a.T / 3 & 1
			if m.a.T%9 == 0 {
				a.burst(x, y-4, 2, 300, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
			}
		}
		a.rect(x-8, y+3, 17, 5, px.Red[3])
		a.rect(x-8, y+7, 17, 1, px.Red[2])
		a.frame("w_cat", n, x, y-1, px.Opt{})
		return
	}
	class := b2i(p.val&0x0F != 0) + 2*b2i(p.val&0xF0 != 0)
	if m.over > 0 { // they answer one after the other
		y -= max(0, 6-abs(m.over-24-i%7*5)) / 2
	}
	for h := range 2 {
		k := h
		if class < 3 {
			k = class - 1
		}
		lit := seen >> k & 1
		done := a.C.Clip(x-8+h*8, y-10, 8, 20)
		a.frame("w_bulb", lit, x, y-1, px.Opt{Map: wireGlass[k][lit]})
		done()
		if lit > 0 {
			a.lamp(x-3+h*6, y-3, 44, px.Pal[wireCols[k+1]]&0xFFFFFF, 62)
		}
	}
	if seen&^class != 0 && a.T/4%3 > 0 { // that is not what it wanted
		a.glaze(x-6, y-7, 12, 8, px.Pal[wireCols[seen]]&0xFFFFFF, 90)
		if a.T%23 == 0 {
			a.burst(x, y-4, 2, 240, []uint8{px.Red[4], px.Orange[3]}, 1, true)
		}
	}
}

// What else lies on the desk, where there is room.
var wireTools = []struct {
	name       string
	x, y, w, h int
}{
	{"w_meter", 114, 8, 28, 36}, {"w_iron", 190, 4, 52, 26}, {"w_spool", 112, 70, 24, 20}, {"w_tin", 112, 148, 34, 24}, {"w_driver", 212, 166, 44, 9},
	{"w_cup", 288, 152, 26, 20}, {"w_screws", 290, 104, 26, 14},
}

func (m *wiring) paint() {
	a, q := m.a, m.q
	a.X, a.Y = 0, 0
	amb := [3]int{158, 146, 150}
	if t := m.w.Clock.Min(); t < 390 || t > 1110 {
		amb = [3]int{112, 104, 136}
	}
	a.open(amb)
	a.C.Tile(px.Get("w_desk").F[0], 0, 0, ViewW, ViewH, 0, 0, px.Opt{})
	x, y := m.origin()
	w, h := q.W*wireS, q.H*wireS
	for _, t := range wireTools {
		if t.x+t.w < x-8 || t.x > x+w+8 || t.y+t.h < y-8 || t.y > y+h+10 {
			a.glaze(t.x-3, t.y+t.h-5, t.w-2, 5, 0, 60)
			a.sprite(t.name, t.x+t.w/2, t.y+t.h-2, px.Opt{})
		}
	}
	// the board
	a.glaze(x-11, y-2, w+14, h+14, 0, 90)
	a.rect(x-6, y-6, w+12, h+14, px.Sea[0])
	a.rect(x-6, y-6, w+12, h+11, px.Sea[2])
	a.rect(x-4, y-4, w+8, h+7, px.Sea[1])
	for i := range 4 {
		a.rect(x-5+i%2*(w+8), y-5+i/2*(h+7), 2, 2, px.Gold[4])
	}
	for i := range q.c {
		if q.c[i].turn == 0 {
			m.draw(i)
		}
	}
	for i := range q.c {
		if q.c[i].turn > 0 {
			m.draw(i)
		}
	}
	m.customer()
	a.sprite("w_lampneck", 320, min(0, y-6-34), px.Opt{})
	m.reach()
	a.after = append(a.after, m.pulses)
	a.close(120)
	m.signs()
}

// customer paints the slip, what has been brought, and him.
func (m *wiring) customer() {
	a := m.a
	if m.demo { // the list of the front lies there
		return
	}
	a.sprite("w_note", 6, 6, px.Opt{Lit: 226})
	s := px.Get(m.order().Thing)
	const tx, ty = 68, 168
	a.glaze(tx-47, 154, 86, 22, 0, 70)
	a.sprite("w_mat", tx, 174, px.Opt{})
	a.lamp(tx, 120, 74, px.Pal[px.Gold[5]]&0xFFFFFF, 70)
	p := s.F[0]
	_, _, pw, ph := p.Bounds()
	a.glaze(tx-pw/2-4, ty-3, pw+2, 5, 0, 90)
	a.glaze(14, 167, 15, 4, 0, 90)
	if m.over > 0 {
		hop := max(0, px.Sin(m.over*10)*4>>14)
		if m.over > 64 {
			hop = 0
		}
		a.pic(s.At(a.T), tx, ty-hop, px.Opt{})
		a.lights(s, tx, ty-hop, 256)
		a.lamp(tx, ty-ph/2, 60, px.Pal[px.Glow[2]]&0xFFFFFF, 90)
	} else {
		dx := 0
		if m.doing == "solder" && m.doT > 0 {
			dx = m.doT / 3 & 1
		}
		a.pic(p, tx+dx, ty, px.Opt{Tint: px.RGB(26, 20, 52), TintA: 104})
		if a.T%38 == 0 {
			a.spit(tx+a.r.In(-pw/4, pw/4), ty-ph+3, a.r.In(-24, 24), -84, -1, 80, px.Grey[4], px.Grey[2], 2, false)
		}
	}
	m.him.show(a, px.Opt{})
}

// reach paints the paw of the cat that wants to play as well.
func (m *wiring) reach() {
	if m.paw <= 0 {
		return
	}
	a := m.a
	x, y := m.middle(m.pawAt)
	in := smooth(min(m.paw, 40) * 256 / 40)
	dx := 0
	switch {
	case m.paw > 60:
		in = smooth(max(90-m.paw, 0) * 256 / 30)
		if m.pawEnd {
			in = max(74-m.paw, 0) * 18
		}
	case m.paw > 50:
		dx = (m.paw - 55) // it bats
	case m.paw > 40:
		dx = px.Sin(m.paw*40) * 2 >> 14
	}
	y = (y+36)*in>>8 - 26
	a.glaze(x-9+dx, -1, 10, y-6, 0, 70)
	a.rect(x-5+dx, -1, 10, y-15, px.Grey[2])
	a.sprite("w_paw", x+dx, y, px.Opt{})
}

// pulses: small lights run along the wires, so that one sees where the current comes from.
func (m *wiring) pulses() {
	q, s, t, every := m.q, m.a.S, m.a.T, 80
	if m.over > 0 {
		t, every = t*2, 40
	}
	for i := range q.c {
		p := &q.c[i]
		if p.turn > 0 || p.k == chNone || p.k == chPart {
			continue
		}
		x, y := m.middle(i)
		for _, l := range p.arms {
			if l = rotl(l, p.rot); p.k != chTwin {
				l = p.ends()
			}
			first := 1 << 14
			for d := range 4 {
				if l>>d&1 != 0 && q.when[i*4+d] >= 0 {
					first = min(first, int(q.when[i*4+d]))
				}
			}
			for d := range 4 {
				w := int(q.when[i*4+d])
				if l>>d&1 == 0 || w < 0 || m.shown(i*4+d) == 0 {
					continue
				}
				out := w > first || p.k == chSource || p.k >= chDiode && p.k <= chXor && rotl(p.arms[1], p.rot)>>d&1 != 0
				k := mod(t-w*20, every)
				if out {
					k = mod(t-(w-1)*20-10, every)
				}
				if k >= 10 {
					continue
				}
				if !out {
					k = 10 - k
				}
				dx, dy := [4]int{0, 1, 0, -1}[d]*k, [4]int{-1, 0, 1, 0}[d]*k
				s.Spark((x+dx)*2-2, (y+dy)*2-2, 4, 4, px.Pal[px.Glow[3]]&0xFFFFFF, 230, 80, 9999)
			}
			if p.k != chTwin {
				break
			}
		}
	}
}

// signs writes what is written on the parts.
func (m *wiring) signs() {
	c, q := m.g.C, m.q
	beats := m.beats()
	for i := range q.c {
		p := &q.c[i]
		x, y := m.middle(i)
		x, y = x*2, y*2
		switch {
		case p.k >= chNot && p.k <= chXor:
			s := wireParts[wpSwitch+int(p.k-chSwitch)].Sign.String()
			f := px.Text12
			if english {
				f = px.Text10
			}
			f.Center(c, x-16, y-7, 32, s, px.Wood[8])
		case p.k == chLamp && p.val == 0:
			if q.got(i) == 0 {
				for k := range 2 {
					if t := (m.a.T + k*60) % 120; t < 90 {
						px.Text10.Outlined(c, x+8+t/12+k*3, y-14-t/7, "z", px.Wood[8], cEdge)
					}
				}
			}
		case beats && p.k == chLamp:
			m.dots(x, y+12, p.val, q.got(i))
		case beats && p.k == chSource:
			m.dots(x, y+12, p.val, p.val)
		}
	}
	if m.over == 0 {
		x, y := m.origin()
		for i, to := range [2]int{m.cx * wireS * 16, m.cy * wireS * 16} {
			at := [2]*int{&m.gx, &m.gy}[i]
			if d := to - *at; abs(d) < 24 {
				*at = to
			} else {
				*at += d / 2
			}
		}
		m.g.markBox([4]int{(x*16+m.gx)/8 + 4, (y*16+m.gy)/8 + 4, wireS*2 - 8, wireS*2 - 8})
	}
}

// dots shows four beats: which of them somebody wants, and which he gets.
func (m *wiring) dots(x, y int, want, got uint8) {
	c, b := m.g.C, m.beat()
	c.Rect(x-17, y-1, 34, 8, px.Ink[0])
	for i := range 4 {
		w, g := want>>i&0x11 != 0, got>>i&0x11 != 0
		k := px.Ink[2]
		switch {
		case w && g:
			k = px.Gold[4]
		case w:
			k = px.Wood[4]
		case g:
			k = px.Red[4]
		}
		q := x - 15 + i*8
		c.Rect(q, y, 6, 6, k)
		if w && !g { // empty
			c.Rect(q+2, y+2, 2, 2, px.Ink[0])
		}
		if i == b {
			c.Rect(q, y+7, 6, 2, px.Wood[8])
		}
	}
}

// ---- what is written over it

func (m *wiring) instruments(on bool) {
	g, c := m.g, m.g.C
	g.toastY = 176
	const x, y = 12, 14
	o := m.order()
	name := ""
	if f := folkByID(o.Who); f != nil {
		dy := 0
		if m.over > 0 && m.over < 90 {
			dy = max(0, px.Sin(m.over*12)*8>>14) &^ 1
		}
		g.standing(px.Get(f.Sprite).At(g.T), x+34, y+60-dy, 56, 44, 2, px.Opt{})
		name = f.Name.String()
	}
	px.Text12.Text(c, x+70, y+24, name, cInk, -1)
	s := pick("Slip ", "修理单 ") + num(m.no/10+1) + "-" + num(m.no%10+1)
	switch m.mode {
	case wireDay:
		s = pick("Today's board", "今日电路")
	case wireOn:
		s = pick("In a row: ", "连修 第 ") + num(m.no+1) + pick("", " 件")
	}
	px.Text10.Text(c, x+70, y+42, s, cDim, -1)
	say := o.Say.String()
	if m.over > 0 {
		say = wireThanks[o.Who][m.no%2].String()
	}
	if l := px.Text12.Wrap(say, 162); len(l) > 4 {
		for i, r := range px.Text10.Wrap(say, 164) {
			px.Text10.Text(c, x+12, y+64+i*12, r, cInk, -1)
		}
	} else {
		g.para(x+12, y+66, 162, say, cInk)
	}
	// how many stars it would be now
	n := m.rating()
	if m.over > 0 {
		n = m.stars
	}
	for i := range 3 {
		s := "j_star"
		if i >= n || m.over > 0 && m.over < 24+i*14 {
			s = "j_nostar"
		}
		k := 2
		if m.over >= 24+i*14 && m.over < 30+i*14 && i < n {
			k = 3
			if m.over == 24+i*14 {
				g.Sound("star")
			}
		}
		g.pic(px.Get(s).F[0], x+18+i*14, y+140, k, px.Opt{})
	}
	s = pick("moves ", "动了 ") + num(m.moves)
	if m.over == 0 && n > 1 {
		s += " / " + num(m.limit(n))
	}
	px.Text10.Right(c, x+174, y+134, s, cDim)
	switch {
	case m.over > 80:
		s := pick("Next, please", "下一件")
		if m.mode == wireDay {
			s = pick("Done for today", "收工")
		}
		g.keyHint(418, 336, g.keyName(KA), s)
	case m.over > 0:
	case len(m.news) > 0:
		m.slip()
	case g.Set.Hud == hudFull || g.Set.Hud == hudSlim && (m.mode == wireJobs && m.no < 3 || g.In.any > 540):
		m.keys()
	}
}

// keys tells which keys do what.
func (m *wiring) keys() {
	g, c := m.g, m.g.C
	l := [4][2]string{{g.keyName(KA), pick("turn", "右转")}, {g.keyName(KPrev), pick("turn left", "左转")}, {g.keyName(KZ), pick("undo", "退一步")}, {g.keyName(KTool), pick("a hint", "提示")}}
	wd := -14
	for _, q := range l {
		wd += capWidth(q[0]) + px.Text12.Width(q[1]) + 20
	}
	x, y := 418-wd/2, 336
	c.Glaze(x-10, y-3, wd+20, 22, nightInk, 160)
	for _, q := range l {
		x += g.keyCap(x, y, q[0], false) + 6
		px.Text12.Text(c, x, y+1, q[1], px.Wood[8], -1)
		x += px.Text12.Width(q[1]) + 14
	}
}

// slip explains a part that he sees for the first time.
func (m *wiring) slip() {
	g, c := m.g, m.g.C
	k := &wireParts[m.news[0]]
	dy := (max(0, 12-m.newsT) + max(0, m.newsT-528)) * 6
	const x, wd = 222, 392
	y := H - 66 + dy
	g.Panel(x, y, wd, 58)
	g.box(x+10, y+8, 40, 40, px.Sea[3])
	m.part(k.Pic, x+30, y+28)
	if s := k.Sign.String(); s != "" {
		px.Text12.Center(c, x+14, y+21, 32, s, px.Wood[8])
	}
	px.Text12.Text(c, x+62, y+7, k.Name.String(), px.Crab[2], -1)
	g.para(x+62, y+23, wd-76, k.Note.String(), cDim)
}

// part paints one of them on paper.
func (m *wiring) part(name string, x, y int) {
	g := m.g
	switch name {
	case "twin":
		g.pic(m.piece(&chip{k: chTwin, arms: [2]uint8{endLeft | endRight, endUp | endDown}}, [4]int{0, 1, 0, 1}, 0), x, y, 2, px.Opt{})
	case "blue":
		g.pic(px.Get("w_battery").F[0], x, y, 2, px.Opt{Map: wireBlue})
	case "both":
		for h := range 2 {
			done := g.C.Clip(x-16+h*16, y-20, 16, 40)
			g.pic(px.Get("w_bulb").F[1], x, y, 2, px.Opt{Map: wireGlass[h][1]})
			done()
		}
	default:
		f := px.Get(name).F
		g.pic(f[g.T/40%min(len(f), 2)], x, y, 2, px.Opt{})
	}
}

// ---- the slips of all neighbours

type wireList struct {
	m     *wiring
	t, at int
}

// Over leaves the desk visible.
func (q *wireList) Over() {}

// Run shows what waits and what has been repaired.
func (q *wireList) Run(g *Game, on bool) {
	q.t++
	m, w, c, u := q.m, g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(q.t*20, 140))
	const wd, ht = 560, 316
	x, y := (W-wd)/2, (H-ht)/2&^1
	n, stars := w.repaired(-1)
	g.Window(x, y, wd, ht, pick("Repair slips", "修理单")+"   "+num(n)+"/60   ★"+num(stars), 0)
	u.begin("slips", on)
	if q.t == 1 {
		u.Focus("o" + num(q.at))
	}
	pickd := -1
	for ch := range 6 {
		ry, open := y+30+ch*38, w.wireOpen(ch)
		done, _ := w.repaired(ch)
		ink, low := cInk, cDim
		if !open {
			ink, low = cLine, cLine
		}
		px.Text12.Text(c, x+16, ry+3, wireChapters[ch].String(), ink, -1)
		px.Text10.Text(c, x+16, ry+19, num(done)+"/10", low, -1)
		for i := range 10 {
			k, cx := ch*10+i, x+122+i*42
			if !open {
				g.box(cx, ry, 36, 32, cSoft)
				if i == 0 && done == 0 {
					g.sprite("j_lock", cx+18, ry+16, px.Opt{})
				}
				continue
			}
			hot, hit := u.Area("o"+num(k), cx, ry, 36, 32)
			u.own()
			if hot {
				q.at = k
			}
			if hit {
				pickd = k
			}
			got := w.Flags["wire:"+num(k)]
			fill, o := px.Wood[7], px.Opt{Tint: px.RGB(26, 20, 52), TintA: 120}
			if got > 0 {
				fill, o = px.Gold[5], px.Opt{}
			}
			g.box(cx, ry, 36, 32, fill)
			g.standing(px.Get(wireOrders[k].Thing).F[0], cx+18, ry+25+3*b2i(got == 0), 32, 23+3*b2i(got == 0), 2, o)
			for s := range got {
				c.Rect(cx+18-got*4+s*8+1, ry+26, 6, 4, px.Orange[2])
			}
			if k == q.at {
				g.markBox([4]int{cx, ry, 36, 32})
			}
		}
	}
	o := &wireOrders[q.at]
	g.line(x+16, y+260, wd-32)
	name := ""
	if f := folkByID(o.Who); f != nil {
		name = f.Name.String()
	}
	px.Text12.Text(c, x+16, y+268, name, px.Crab[2], -1)
	g.para(x+122, y+268, wd-250, o.Say.String(), cInk)
	if u.Key(KA, x+wd-112, y+282) && pickd < 0 {
		pickd = q.at
	}
	u.end()
	px.Text12.Text(c, x+wd-88, y+283, pick("Repair it", "修这件"), cInk, -1)
	switch {
	case pickd >= 0 && q.t > 4:
		g.Pop()
		if _, ok := g.Top().(*front); ok {
			g.Pop()
			m.earned, m.bag, m.solvedNow, m.before = 0, nil, 0, w.Best["circuit"]
		}
		m.open(wireJobs, pickd)
		m.intro()
		g.Sound("page")
	case on && (g.In.Press(KB) || g.In.Press(KMenu)):
		g.Pop()
		g.Sound("back")
	}
}
