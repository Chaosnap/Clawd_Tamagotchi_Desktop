package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The picture of the claw machine, the card of what has been won, and the shelf with all soft toys.

// The machine in the room is 28 pixels wide and in the game 320.
var clawGlass = [4]int{-11, -45, 88, 96}

// The machine beside this one is blue.
var clawBlue = px.Swap(px.Red, px.Blue, px.Purple, px.Indigo)

// turned gives a soft toy as it lies, 256 is a whole turn; its anchor is its middle.
func (m *clawing) turned(k, a int) *px.Pic {
	i := (a + 4) >> 3 & 31
	id := k<<5 | i
	p := m.pics[id]
	if p == nil {
		s := px.Get("u_plush_" + plushies[k].ID).F[0]
		p = px.NewPic(29, 29, 14, 14)
		for y := range s.H {
			for x := range s.W {
				if v, i, j := s.P[y*s.Stride+x], x-s.AX+14, y-s.AY+23; v != 0 && i >= 0 && j >= 0 && i < p.W && j < p.H {
					p.P[j*p.Stride+i] = v
				}
			}
		}
		p = spin(p, i*8)
		m.pics[id] = p
	}
	return p
}

// piece paints one that lies or hangs in the case.
func (m *clawing) piece(q *toy) {
	a := m.a
	x, y := q.x>>8, q.y>>8
	switch q.k {
	case toyNull:
		a.pic(px.Get("k_null").At(a.T), x, y+9, px.Opt{})
	case toyCat:
		a.pic(px.Get("k_kernel_sleep").At(a.T), x, y+9, px.Opt{})
	default:
		a.pic(m.turned(q.k, q.a>>8), x, y, px.Opt{})
	}
}

func (m *clawing) paint() {
	a := m.a
	a.X, a.Y = 0, 0
	if m.demo {
		a.X = -78
	}
	win := m.st == cwPrize
	a.open([3]int{172, 160, 184})
	back, front := px.Get("o_caseback").F[0], px.Get("o_case")
	if m.demo {
		a.pic(back, -324, 0, px.Opt{Map: clawBlue})
		a.pic(front.At(a.T+24), -324, 0, px.Opt{Map: clawBlue})
		a.rect(-4, 0, 4, ViewH, px.Ink[0])
	}
	a.pic(back, 0, 0, px.Opt{})
	for i := len(m.rear) - 1; i >= 0; i-- { // those at the back, in the dark
		q := m.rear[i]
		a.pic(m.turned(q[0], q[3]), q[1], q[2], px.Opt{Tint: px.Pal[px.Purple[1]] & 0xFFFFFF, TintA: 150})
	}
	x, y := m.at()
	x, y = x>>8, y>>8
	a.frame("o_trolley", 0, m.tx>>8, 20, px.Opt{})
	a.C.Line(m.tx>>8-a.X, 27, x-a.X, y, 1, px.Grey[3])
	order := make([]int, 0, len(m.toys))
	for i := range m.toys {
		if i != m.got {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(i, j int) int { return m.toys[j].y>>10 - m.toys[i].y>>10 })
	for _, i := range order {
		q := &m.toys[i]
		if q.out == 0 {
			a.S.Contact(q.x>>8-a.X, q.y>>8+9, 7, 2, 4, 60)
		}
		m.piece(q)
	}
	if m.got >= 0 {
		m.piece(&m.toys[m.got])
	}
	a.frame("o_claw", min(m.shut/16, 3), x, y, px.Opt{})
	for i := range 100 { // the glass
		a.glaze(248-i/4*2, 28+i, 16, 1, 0xFFFFFF, 12)
		a.glaze(272-i/4*2, 28+i, 6, 1, 0xFFFFFF, 12)
	}
	a.pic(front.At(a.T), 0, 0, px.Opt{})
	if win && m.t > 4 { // it lies behind the flap
		done := a.C.Clip(15-a.X, 161, 40, 17)
		a.pic(m.turned(m.won, 0), 35, 169+max(0, 12-m.t), px.Opt{Lit: 120})
		done()
	}
	m.panel()
	white := px.RGB(255, 236, 214)
	for i := range 4 {
		col := white
		if win {
			col = px.Pal[px.Glow[[4]int{1, 8, 5, 2}[(i+a.T/8)%4]]] & 0xFFFFFF
		}
		a.lamp(40+i*80, 40, 100, col, 150+a.flicker(i, 10))
		a.lamp(40+i*80, 122, 70, col, 90)
	}
	for i := range 10 {
		a.lamp(11+i*32, 9, 24, px.RGB(255, 214, 120), 46)
	}
	a.lamp(8, 178, 72, px.RGB(255, 120, 190), 110) // the neon of the room
	a.lamp(312, 178, 72, px.RGB(110, 170, 255), 110)
	if m.demo {
		a.lamp(-60, 60, 90, px.RGB(150, 180, 255), 90)
	}
	m.pointer(x, y)
	if m.nullT > 0 && !m.demo {
		k := 20 - min(m.nullT, 270-m.nullT, 20)
		a.large(px.Get("k_null").At(a.T), 298+k*k/9, 138+px.Sin(a.T*2)*3>>14, 2, px.Opt{Lit: 150, Alpha: 225})
	}
	if q := &m.him; q.pic != nil && !m.demo {
		a.glaze(q.X>>8-15, 177, 30, 3, 0, 90)
		a.lamp(q.X>>8, 158, 46, white, 130)
		a.large(q.pic, q.X>>8+q.px*2, q.Y>>8+q.py*2+4, 2, px.Opt{Flip: q.flip, Lit: 110})
	}
	a.close(60)
	m.letters()
}

// panel: what is on the front below the glass.
func (m *clawing) panel() {
	a := m.a
	lean := 0
	if m.st == cwAim {
		lean = m.lean
	}
	a.frame("o_stick", 1+lean, 200, 177, px.Opt{})
	a.frame("o_push", b2i(m.st == cwDrop && m.t < 14), 256, 174, px.Opt{})
	a.rect(270, 156, 38, 17, px.Red[1])
	a.rect(272, 158, 34, 13, px.Ink[0])
	a.rect(280, 175, 18, 3, px.Grey[4])
	a.rect(284, 176, 10, 1, px.Ink[0])
	a.lamp(289, 164, 22, px.RGB(255, 90, 60), 70)
	if k := 30 - m.coin; m.coin > 0 && !m.demo {
		a.frame("z_coin", k/3, 238+k*51/30, 172-(k*(30-k))*22/225, px.Opt{Lit: 160})
	}
}

// letters: the small display, and what is painted on the front.
func (m *clawing) letters() {
	g, a := m.g, m.a
	s, col := "", px.Glow[0]
	switch m.st {
	case cwIdle:
		if s = "^_^"; a.T/50%2 == 0 {
			s = pick("5 coins", "5 枚")
		}
	case cwAim:
		if s = num((m.left + 59) / 60); m.left < 300 && a.T/12%2 == 0 {
			s = ""
		}
	case cwDrop, cwGrip:
		s = ">_<"
	case cwLift, cwCarry, cwOpen:
		s = "O_O"
	case cwBack:
		s = "T_T"
	case cwPrize:
		s, col = "^o^", px.Glow[2+a.T/8%2]
	}
	x, y := a.screen(272, 158)
	px.Text10.Center(g.C, x, y+7, 68, s, col)
	if g.show != nil { // words stand here
		return
	}
	x, y = a.screen(72, 159)
	s = pick("Take me home", "带我回家")
	px.Text12.Big(g.C, x+2, y+2, s, px.Red[1])
	px.Text12.Big(g.C, x, y, s, px.Gold[5])
}

// pointer is a line of light that shows what hangs below the claw.
func (m *clawing) pointer(x, y int) {
	n := m.up("line")
	if n == 0 || m.st != cwAim || m.demo {
		return
	}
	end, near := 149, 99
	for i := range m.toys {
		q := &m.toys[i]
		dx := abs(q.x>>8 - x)
		if q.out > 0 || dx > 8 {
			continue
		}
		if top := (q.y - isqrt(toyR*toyR-dx*dx<<16)) >> 8; top < end {
			end, near = top, dx
		}
	}
	col := px.Pal[px.Glow[0]] & 0xFFFFFF
	if n > 1 && near < 3 {
		col = px.Pal[px.Glow[4]] & 0xFFFFFF
	}
	a := m.a
	a.after = append(a.after, func() {
		fx := (x - a.X) * 2
		for fy := (y+13)*2 - a.T/2%6; fy < end*2; fy += 6 {
			if fy > (y+13)*2 {
				a.S.Spark(fx, fy, 1, 3, col, 170, 20, 9999)
			}
		}
		a.S.Spark(fx-2, end*2-1, 6, 2, col, 240, 60, 9999)
	})
}

// instruments: nothing but what one needs to know at this moment.
func (m *clawing) instruments(on bool) {
	g := m.g
	if m.sayT > 0 && m.nullT < 254 {
		g.bubble(560, 206, m.say, m.sayT)
	}
	switch {
	case m.st == cwPrize:
		m.card()
	case !on:
	case m.st == cwIdle && m.t > 8:
		g.keyRow(336, [][2]string{{g.keyName(KA), pick("5 of ", "投 5 枚，还有 ") + num(m.w.Coins) + pick(" coins", "")}, {g.keyName(KB), pick("enough", "回去")}})
	case m.st == cwAim && m.tries < 4:
		g.keyRow(336, [][2]string{{"← →", pick("move the claw", "挪爪子")}, {g.keyName(KA), pick("let it down", "放下去")}})
	case m.st == cwDrop && m.tries < 3:
		g.keyRow(336, [][2]string{{g.keyName(KA), pick("close it now", "现在就合上")}})
	}
}

// card shows what has come out.
func (m *clawing) card() {
	g, c, w := m.g, m.g.C, m.w
	t := m.t - 24
	if t < 0 {
		return
	}
	p := &plushies[m.won]
	c.Glaze(0, 0, W, H, nightInk, min(t*8, 96))
	const wd, ht = 376, 148
	in := max(0, 14-t)
	x, y := 50, 86+in*in/2&^1
	g.Panel(x, y, wd, ht)
	sun := [2]uint8{px.Gold[4], px.Gold[5]}
	if strings.Contains("clawd duck tiger fox pig", p.ID) { // golden ones do not show on gold
		sun = [2]uint8{px.Sea[4], px.Sea[5]}
	}
	g.box(x+14, y+14, 116, ht-28, sun[0])
	done := c.Clip(x+16, y+16, 112, ht-32)
	cx, cy := x+72, y+ht/2
	for i := range 10 { // rays
		for r := 20; r < 90; r += 4 {
			k := i*256/10 + m.a.T/5
			n := (r/7 + 2) &^ 1
			c.Rect((cx+px.Cos(k)*r>>14-n/2)&^1, (cy+px.Sin(k)*r>>14-n/2)&^1, n, n, sun[1])
		}
	}
	done()
	hop := 0
	if t < 60 {
		hop = abs(px.Sin(t*6)) * (60 - t) / 5 >> 14 &^ 1
	}
	g.pic(m.turned(m.won, 0), cx, cy-hop, 4, px.Opt{})
	name := p.name().String()
	tx := x + 146
	px.Text12.Big(c, tx, y+14, name, px.Crab[2])
	n := w.Flags["plush:"+p.ID]
	g.para(tx, y+48, wd-164, p.Note.String(), cInk)
	s := pick("There are ", "家里已经有 ") + num(n) + pick(" of them at home now.", " 只了，它们会互相作伴。")
	if m.fresh {
		k := w.hugged()
		if s = num(k) + "/" + num(len(plushies)) + pick(" kinds. It may sit on a table or a shelf.", " 种。可以摆在桌上、柜上。"); k == len(plushies) {
			s = pick("All of them. The machine is speechless.", "集齐了！机器都说不出话来了。")
		}
		if wd := px.Text12.Width(name)*2 + 10; tx+wd+44 < x+376 {
			g.chip(tx+wd, y+18, pick("new", "新"), px.Crab[3], px.Wood[8])
		}
	}
	px.Text10.Text(c, tx, y+ht-46, s, cDim, -1)
	if m.t > 40 {
		g.keyHint(x+wd-54, y+ht-28, g.keyName(KA), pick("hug", "抱走"))
	}
}

// ---- the shelf

type plushShelf struct {
	m     *clawing
	t, at int
}

// Over leaves the machine visible.
func (q *plushShelf) Over() {}

// Run shows three boards; whoever is not there yet is a shadow.
func (q *plushShelf) Run(g *Game, on bool) {
	q.t++
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(q.t*20, 140))
	const wd, ht, bw, bh = 584, 316, 68, 68
	x, y := (W-wd)/2, (H-ht)/2&^1
	g.Window(x, y, wd, ht, pick("My soft toys", "我的玩偶")+"   "+num(w.hugged())+"/"+num(len(plushies)), 0)
	u.begin("plushies", on)
	if q.t == 1 {
		u.Focus("p" + num(q.at))
	}
	for i := range 3 {
		by := y + 34 + i*(bh+4)
		c.Rect(x+16, by+bh-8, wd-32, 6, px.Wood[4])
		c.Rect(x+16, by+bh-2, wd-32, 2, px.Wood[2])
	}
	for i := range plushies {
		p := &plushies[i]
		bx, by, n := x+20+i%8*bw, y+34+i/8*(bh+4), w.Flags["plush:"+p.ID]
		hot, hit := u.Area("p"+num(i), bx, by, bw, bh)
		u.own()
		if hot || hit {
			q.at = i
		}
		o := px.Opt{}
		if n == 0 {
			o = px.Opt{Tint: px.Pal[px.Wood[6]] & 0xFFFFFF, TintA: 256}
		}
		hop := 0
		if i == q.at && n > 0 {
			hop = abs(px.Sin(q.t*4)) * 4 >> 14 &^ 1
		}
		g.standing(px.Get("u_plush_" + p.ID).F[0], bx+bw/2, by+bh-8-hop, bw-8, bh-12, 2, o)
		if n > 1 {
			px.Text10.Right(c, bx+bw-4, by+4, "×"+num(n), cDim)
		}
		if i == q.at {
			g.markBox([4]int{bx + 2, by, bw - 4, bh - 8})
		}
	}
	u.end()
	p := &plushies[q.at]
	rare := [4]Tx{T("common", "常见"), T("not often seen", "不常见"), T("rare", "难得"), T("a legend", "传说里才有")}[p.Rare].String()
	name, note := p.name().String(), p.Note.String()
	if w.Flags["plush:"+p.ID] == 0 {
		name = "？？？"
		note = [4]Tx{T("It lies there almost every day.", "几乎天天都在里面躺着。"), T("Some days it is there.", "有些日子会在。"), T("Now and then something looks out from below.", "偶尔会从底下露出半张脸。"), T("Nobody has ever got it out.", "听说还没有谁抓到过。")}[p.Rare].String()
	}
	px.Text12.Text(c, x+20, y+258, name, px.Crab[2], -1)
	px.Text10.Right(c, x+wd-20, y+260, rare, cDim)
	g.para(x+20, y+278, wd-40, note, cInk)
	if on && q.t > 4 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
}
