package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// shop is the window in which he buys and sells: the keeper at the left, shelves at the right, a card about the chosen thing below.
type shop struct {
	id     string
	t      *trader
	l      computer // the lists scroll like those of the little computer
	tab    int
	goods  []good
	out    int // 0: the keeper is here, 1: away, 2: asleep
	talk   Talk
	words  string
	fly    []flier
	coins  int // as they are shown; they run after the true number
	amount int
	back   *px.Canvas
	since  int
	shake  int // the purse shakes: not enough
	still  int // ticks since the last word
}

// flier is a thing on its way from the shelf to the bag, or a coin on its way back.
type flier struct {
	id         string
	x, y, u, v int
	t, wait    int
}

const (
	shelfX, shelfY = 178, 66
	shelfW, shelfH = 55, 58
	shelfN, shelfR = 8, 3
)

func newShop(g *Game, id string) Screen {
	w, t := g.W, traders[id]
	s := &shop{id: id, t: t, l: computer{top: map[string]int{}, sel: map[string]string{}}, coins: w.Coins, amount: 1, goods: w.stock(id)}
	line := One(w.rnd, t.Hi)
	if f := w.folkOf(t.Who); f != nil && id != "farm" {
		switch home := w.places[id]; {
		case f.Place != home:
			s.out, line = 1, T("(Nobody is here. A note: take what you like, the jar takes the money.)", "（没人在，留了张字条：自己拿，钱放罐子里。）")
		case f.rest:
			s.out, line = 2, T("("+f.def.Name.En+" is asleep. On the jar: whisper, please, and pay here.)", "（"+f.def.Name.Zh+"睡着了。罐子上贴着：小声点，钱放这里。）")
		default:
			w.Friends[t.Who].Met = true
		}
	}
	s.say(line)
	return s
}

func (s *shop) say(t Tx) {
	s.words = t.String()
	s.talk.shown, s.talk.total, s.still = 0, len([]rune(s.words)), 0
}

// paint draws everything that does not move, with the light of two lamps on it.
func (s *shop) paint() {
	c := px.NewCanvas(W, H)
	f := wallStyle(s.t.Wall)
	for y := 0; y < H; y += 2 {
		for x := 0; x < W; x += 2 {
			c.Rect(x, y, 2, 2, f(x/2, y/2, 156))
		}
	}
	// the cupboard
	x, y, wd, ht := shelfX-8, shelfY-4, shelfN*shelfW+20, shelfR*shelfH+8
	c.Glaze(x+6, y+6, wd, ht, px.RGB(20, 12, 30), 90)
	c.Rect(x, y, wd, ht, px.Wood[3])
	c.Rect(x+4, y+2, wd-8, ht-6, px.Wood[1])
	for i := x + 4; i < x+wd-6; i += 22 {
		c.Rect(i, y+2, 2, ht-6, px.Ink[1])
	}
	for r := range shelfR {
		py := shelfY + r*shelfH + 43
		c.Glaze(x+4, py+6, wd-8, 6, 0, 90)
		c.Rect(x+2, py, wd-4, 2, px.Wood[5])
		c.Rect(x+2, py+2, wd-4, 4, px.Wood[4])
		c.Rect(x+2, py+6, wd-4, 2, px.Wood[2])
	}
	c.Rect(x, y, 2, ht, px.Wood[4])
	// the counter
	c.Rect(0, 300, W, 60, px.Wood[3])
	c.Rect(0, 298, W, 4, px.Wood[5])
	c.Rect(0, 302, W, 2, px.Wood[2])
	for i := 12; i < W; i += 52 {
		c.Rect(i, 310, 44, 2, px.Wood[2])
		c.Rect(i, 310, 2, 50, px.Wood[2])
	}
	for y := range H {
		for x := range W {
			dx, dy := x-400, (y-96)*3/2
			k := 132 + 150*52000/(52000+dx*dx+dy*dy)
			dx, dy = x-86, (y-80)*3/2
			k = max(k, 132+136*14000/(14000+dx*dx+dy*dy))
			v := c.P[y*W+x]
			r, g, b := int(v&255)*(k+8)>>8, int(v>>8&255)*k>>8, int(v>>16&255)*(k-14)>>8
			c.P[y*W+x] = uint32(min(255, r)) | uint32(min(255, g))<<8 | uint32(min(255, b))<<16
		}
	}
	// the awning
	for j := range 10 {
		c.Glaze(0, 30+j*2, W, 2, px.RGB(16, 10, 30), 120-j*12)
	}
	for i := 0; i < W; i += 2 {
		k := s.t.Cloth[i/20&1]
		d := i%20 - 9
		low := 26 + isqrt(max(0, 100-d*d))*7/10&^1
		c.Rect(i, 0, 2, low, k)
		c.Rect(i, 0, 2, 6, px.Darker[k])
		c.Rect(i, low-2, 2, 2, px.Darker[k])
	}
	// the sign
	name := s.t.Name.String()
	sw := px.Text12.Width(name)*2 + 36
	sx := shelfX + shelfN*shelfW/2 - sw/2
	c.Rect(sx+14, 0, 2, 8, px.Ink[1])
	c.Rect(sx+sw-16, 0, 2, 8, px.Ink[1])
	c.Glaze(sx+4, 36, sw, 4, px.RGB(16, 10, 30), 100)
	c.Rect(sx+2, 4, sw-4, 32, px.Wood[1])
	c.Rect(sx, 6, sw, 28, px.Wood[1])
	c.Rect(sx+2, 6, sw-4, 28, px.Wood[3])
	c.Rect(sx+2, 6, sw-4, 2, px.Wood[4])
	px.Text12.Big(c, sx+20, 10, name, px.Ink[1])
	px.Text12.Big(c, sx+18, 8, name, px.Wood[8])
	s.back = c
}

// Run shows the shop.
func (s *shop) Run(g *Game, on bool) {
	w, u, c := g.W, &g.ui, g.C
	s.since++
	if s.back == nil {
		s.paint()
	}
	copy(c.P, s.back.P)
	s.keeper(g, w)

	names := make([]string, len(s.t.Tabs))
	for i, t := range s.t.Tabs {
		names[i] = t.String()
	}
	if s.t.Buys != nil {
		names = append(names, pick("Sell", "卖东西"))
	}
	u.begin("shop-"+s.id+num(s.tab), on)
	old := s.tab
	u.Tabs(shelfX-8, 40, shelfN*shelfW+20, &s.tab, names...)
	if s.tab != old {
		s.amount = 1
	}
	if s.tab < len(s.t.Tabs) {
		s.shelves(g, w)
	} else {
		s.selling(g, w)
	}
	if u.Key(KMenu, 14, 334) && on {
		g.Pop()
		g.Sound("back")
	}
	px.Text12.Outlined(c, 20+capWidth(g.keyName(KMenu)), 335, pick("Leave", "离开"), px.Wood[8], px.Ink[1])
	u.end()
	s.flying(g)
	if on && g.In.Press(KB) {
		g.Pop()
		g.Sound("back")
	}
	if n := 255 - s.since*22; n > 0 {
		c.Glaze(0, 0, W, H, px.RGB(18, 12, 30), n)
	}
}

// keeper draws who sells, what is said, and the purse.
func (s *shop) keeper(g *Game, w *World) {
	c := g.C
	t := &s.talk
	d := folkByID(s.t.Who)
	if s.out != 2 || d == nil {
		t.t++
	}
	if t.shown < t.total {
		if t.t%2 == 0 {
			t.shown++
		}
		if t.t%7 == 0 && s.out == 0 && d != nil {
			g.Snd.Play("voice_"+d.ID, 60, 0)
		}
	} else if s.still++; s.still > 900 && s.out == 0 {
		s.say(One(w.rnd, s.t.Hi))
	}
	x, y := 46, 42
	if d == nil || s.out == 1 {
		g.box(x, y, 84, 80, px.Wood[5])
		c.Rect(x+2, y+2, 80, 56, px.Wood[3])
		c.Rect(x+2, y+58, 80, 20, px.Wood[4])
		c.Glaze(x+22, y+70, 42, 4, 0, 90)
		if s.id == "mole" {
			off := c.Clip(x+2, y+2, 80, 76)
			q := px.Get("q_bigmole").F[g.T/40%2]
			c.Draw(q, x+42, y+80, px.Opt{W: q.W * 2, H: q.H * 2})
			off()
		} else {
			q := *px.Get("u_jars").F[0]
			c.Draw(&q, x+42, y+72, px.Opt{W: q.W * 3, H: q.H * 3})
		}
	} else {
		g.portrait(w, t, d, x, y)
	}
	if d != nil {
		n := d.Name.String()
		tw := px.Text12.Width(n) + 20
		g.block(88-tw/2, y+76, tw, 18, px.Ink[1], 1)
		px.Text12.Center(c, 88-tw/2, y+78, tw, n, px.Wood[8])
		if f := w.Friends[d.ID]; f.P >= 40 && s.id != "arcade" {
			g.chip(88-36, y+97, pick("friend: 10% off", "熟客九折"), px.Mint[2], px.Ink[1])
		} else {
			g.hearts(88-30, y+98, f.P, 5)
		}
	}
	// a sheet with a tail
	g.Panel(12, 158, 152, 92)
	for i := range 4 {
		c.Rect(82+i*2, 158-i*2, 14-i*4, 2, cPaper)
		c.Rect(80+i*2, 158-i*2, 2, 2, cEdge)
		c.Rect(96-i*2, 158-i*2, 2, 2, cEdge)
	}
	left := t.shown
	for i, l := range px.Text12.Wrap(s.words, 134) {
		if left <= 0 || i > 4 {
			break
		}
		px.Text12.Text(c, 22, 166+i*16, l, cInk, left)
		left -= len([]rune(l))
	}
	// the purse
	if d := w.Coins - s.coins; d != 0 {
		s.coins += d/6 + sgn(d)
	}
	dx := 0
	if s.shake > 0 {
		s.shake--
		dx = px.Sin(s.shake*40) >> 12
	}
	g.block(12+dx, 258, 152, 28, px.Ink[1], 1)
	g.iconAt("coin", 28+dx, 272, 2, px.Opt{})
	px.Text12.Big(c, 44+dx, 260, num(s.coins), px.Gold[5])
	if s.id == "arcade" {
		n := num(w.count("ticket"))
		tw := px.Text12.Width(n)
		px.Text12.Text(c, 154-tw+dx, 266, n, px.Purple[6], -1)
		g.iconAt("ticket", 142-tw+dx, 272, 1, px.Opt{})
	}
	g.sprite("j_bag", 146, 330+min(0, s.bagHop()), px.Opt{})
}

// bagHop: the bag jumps when something falls into it.
func (s *shop) bagHop() int {
	for _, f := range s.fly {
		if n := f.t - f.wait; n > 26 && n < 34 {
			return -px.Sin((n-26)*16) * 6 >> 14
		}
	}
	return 0
}

// flying moves everything that is on its way.
func (s *shop) flying(g *Game) {
	k := 0
	for _, f := range s.fly {
		f.t++
		n := f.t - f.wait
		if n == 26 {
			g.Snd.Play("pop", 50, -40)
		}
		if n > 0 && n <= 26 {
			x := f.x + (f.u-f.x)*n/26
			y := f.y + (f.v-f.y)*n/26 - px.Sin(n*128/26)*54>>14
			g.stand(f.id, x, y+12, 30, 30, 2-n/18, px.Opt{})
		}
		if n < 36 {
			s.fly[k] = f
			k++
		}
	}
	s.fly = s.fly[:k]
}

// stand puts the picture of a thing onto a shelf: x is its middle, y the row on which it stands.
func (g *Game) stand(id string, x, y, w, h, most int, o px.Opt) {
	p, m := picOf(id)
	if p == nil {
		return
	}
	if o.Map == nil {
		o.Map = m
	}
	g.standing(p, x, y, w, h, most, o)
}

// standing does the same with a picture.
func (g *Game) standing(p *px.Pic, x, y, w, h, most int, o px.Opt) {
	bx, by, bw, bh := p.Bounds()
	if bw < 1 || bh < 1 {
		return
	}
	q := px.Pic{W: bw, H: bh, Stride: p.Stride, P: p.P[by*p.Stride+bx:]}
	n := max(1, most)
	for n > 1 && (bw*n > w || bh*n > h) {
		n--
	}
	o.W, o.H = bw*n, bh*n
	if bw > w || bh > h {
		k := max((bw+w-1)/w, (bh+h-1)/h)
		o.W, o.H = bw/k, bh/k
	}
	g.C.Draw(&q, x-o.W/2, y-o.H, o)
}

// tag is the little sheet with the price.
func (g *Game) tag(x, y int, s string, dot, fill, ink uint8) {
	tw := px.Text10.Width(s) + 10
	if dot != 0 {
		tw += 7
	}
	x -= tw / 2
	c := g.C
	c.Rect(x+tw/2-1, y-3, 2, 3, px.Wood[1])
	c.Rect(x, y, tw, 14, px.Wood[1])
	c.Rect(x+1, y+1, tw-2, 12, fill)
	if dot != 0 {
		c.Rect(x+4, y+5, 5, 5, dot)
		x += 7
	}
	px.Text10.Text(c, x+5, y+2, s, ink, -1)
}

// cell draws one place on the shelves and what stands in it.
func (s *shop) cell(g *Game, key string, i, x, y int, id string, gone bool) (hot, hit bool) {
	u, c := &g.ui, g.C
	hot, hit = u.Area(key+":"+num(i), x+1, y-1, shelfW-2, shelfH-2)
	chosen := s.l.sel[key] == s.idAt(key, i)
	if hot || chosen {
		for k := range 5 {
			c.Glaze(x+3+k*2, y+3+k*4, shelfW-6-k*4, 40-k*4, px.RGB(255, 214, 140), 22+10*b2i(hot))
		}
	}
	drop := clamp(12-s.since+i%(shelfN*shelfR)/3, 0, 12) // everything is put onto the shelf when he comes in
	lift := 0
	if hot {
		lift = 2 + px.Sin(g.T*5)*2>>14
	}
	c.Glaze(x+shelfW/2-15, y+40, 30, 3, 0, 110)
	o := px.Opt{}
	if gone {
		o.Tint, o.TintA = px.RGB(43, 26, 32), 215
	}
	g.stand(id, x+shelfW/2, y+43-lift-drop*drop/6, 50, 38, 2, o)
	return
}

func (s *shop) idAt(key string, i int) string {
	if key == "sell" {
		return s.l.sel["sell#"+num(i)]
	}
	return key + s.l.sel[key+"#"+num(i)]
}

func (s *shop) shelves(g *Game, w *World) {
	key := "good" + num(s.tab)
	var l []*good
	for i := range s.goods {
		if s.goods[i].Tab == s.tab {
			l = append(l, &s.goods[i])
			s.l.sel[key+"#"+num(len(l)-1)] = s.goods[i].ID
		}
	}
	id := func(i int) string { return key + l[i].ID }
	was := s.l.sel[key]
	at, used := s.l.tiles(g, key, shelfX, shelfY, shelfN, shelfR, shelfW, shelfH, len(l), func(i, x, y int) (hot, hit bool) {
		q := l[i]
		hot, hit = s.cell(g, key, i, x, y, q.ID, q.Left < 0)
		dot, fill, ink := px.Gold[3], px.Wood[8], px.Ink[1]
		if q.Token {
			dot = px.Purple[4]
		}
		text := num(q.Price)
		have := w.Coins
		if q.Token {
			have = w.count("ticket")
		}
		switch {
		case q.Left < 0:
			text, dot, fill, ink = pick("gone", "售完"), 0, px.Wood[5], px.Wood[2]
			if w.owns(q.ID) {
				text = pick("yours", "已有")
			}
		case have < q.Price:
			fill, ink = px.Wood[6], px.Red[2]
		case q.Price < q.Old:
			fill = px.Mint[4]
		}
		g.tag(x+shelfW/2, y+44, text, dot, fill, ink)
		return
	})
	k := s.l.chosen(g, key, len(l), at, used, id)
	if k < 0 {
		px.Text12.Center(g.C, shelfX, shelfY+80, shelfN*shelfW, pick("Nothing here today.", "今天这里是空的。"), px.Wood[6])
		return
	}
	q := l[k]
	if s.cardFor(g, w, q, nil) || used >= 0 && was == id(used) {
		row := k/shelfN - s.l.top[key]
		s.buy(g, w, q, shelfX+k%shelfN*shelfW+shelfW/2, shelfY+row*shelfH+20)
	}
}

func (s *shop) buy(g *Game, w *World, q *good, x, y int) {
	if q.Left < 0 {
		g.Sound("no")
		if !w.owns(q.ID) {
			s.say(T("That one is gone for today. Tomorrow is a new shelf.", "这个今天没有了。明天又是新的一架。"))
		}
		return
	}
	n := s.many(q)
	have := w.Coins
	if q.Token {
		have = w.count("ticket")
	}
	if n = min(n, have/max(1, q.Price)); n < 1 {
		g.Sound("no")
		s.shake = 20
		if s.out == 0 {
			s.say(s.t.Poor)
		}
		return
	}
	for _, m := range q.Cost {
		if w.count(m.ID) < m.N {
			g.Sound("no")
			s.say(T("That also needs: "+nameEn(m.ID)+" ×"+num(m.N)+".", "还需要"+nameZh(m.ID)+" ×"+num(m.N)+"。"))
			return
		}
	}
	do := func() {
		if q.Token {
			w.take("ticket", q.Price*n)
		} else {
			w.Coins -= q.Price * n
		}
		for _, m := range q.Cost {
			w.take(m.ID, m.N)
		}
		w.deliver(q.ID, n, q.Q)
		w.Daily["buy:"+s.id+":"+q.ID] += n
		w.Count["bought"] += n
		s.thanks(w)
		g.Sound("coin")
		if kind, _ := kindOf(q.ID); kind == "room" || kind == "big" || kind == "tool" || kind == "pet" || q.ID == "field" {
			g.Sound("fanfare")
			g.Toast(q.ID, nameOf(q.ID))
		}
		for i := range min(n, 5) {
			s.fly = append(s.fly, flier{id: q.ID, x: x, y: y, u: 146, v: 326, wait: i * 4})
		}
		if s.out == 0 && (s.still > 60 || s.talk.shown >= s.talk.total) {
			s.say(One(w.rnd, s.t.Sold))
		}
		s.goods = w.stock(s.id)
	}
	if q.Price*n >= 250 && !q.Token {
		g.Ask(pick("Buy ", "买下“")+nameOf(q.ID)+pick(" for ", "”，花 ")+num(q.Price*n)+pick(" coins?", " 枚钱币？"), pick("Buy it", "买"), false, do)
		return
	}
	do()
}

// thanks: whoever does business with somebody gets to know him.
func (s *shop) thanks(w *World) {
	if f := w.Friends[s.t.Who]; f != nil && s.out == 0 && w.day("deal:"+s.t.Who) == 1 {
		f.P = min(100, f.P+1)
	}
}

// many says how many he wants at once.
func (s *shop) many(q *good) int {
	n := s.amount
	if kind, _ := kindOf(q.ID); kind != "" && kind != "seed" && kind != "u" && kind != "pet" || q.ID == "field" {
		n = 1
	}
	if q.Left > 0 {
		n = min(n, q.Left)
	}
	return n
}

func (s *shop) selling(g *Game, w *World) {
	var l []Stack
	for _, b := range w.sorted("") {
		if s.t.Buys(Items[b.ID]) > 0 {
			s.l.sel["sell#"+num(len(l))] = b.ID + "/" + num(b.Q)
			l = append(l, b)
		}
	}
	id := func(i int) string { return l[i].ID + "/" + num(l[i].Q) }
	price := func(b Stack) int { return max(1, w.worth(b.ID, b.Q)*s.t.Buys(Items[b.ID])/100) }
	was := s.l.sel["sell"]
	at, used := s.l.tiles(g, "sell", shelfX, shelfY, shelfN, shelfR, shelfW, shelfH, len(l), func(i, x, y int) (hot, hit bool) {
		b := l[i]
		hot, hit = s.cell(g, "sell", i, x, y, b.ID, false)
		if b.N > 1 {
			px.Text10.Outlined(g.C, x+shelfW-6-px.Text10.Width(num(b.N)), y+28, num(b.N), px.Grey[7], px.Ink[1])
		}
		for k := range b.Q {
			g.C.Rect(x+4, y+36-k*4, 3, 3, px.Gold[4])
		}
		g.tag(x+shelfW/2, y+44, num(price(b)), px.Gold[3], px.Wood[8], px.Ink[1])
		return
	})
	k := s.l.chosen(g, "sell", len(l), at, used, id)
	if k < 0 {
		px.Text12.Center(g.C, shelfX, shelfY+80, shelfN*shelfW, pick("Nothing in your bag that is wanted here.", "包里没有这里想要的东西。"), px.Wood[6])
		return
	}
	b := l[k]
	go1 := s.cardFor(g, w, &good{ID: b.ID, Price: price(b), Q: b.Q}, &b)
	all := g.ui.on && g.In.Press(KTool)
	if !go1 && !all && !(used >= 0 && was == id(used)) {
		return
	}
	n := min(b.N, s.amount)
	if all {
		n = b.N
	}
	for i := range w.Bag {
		if w.Bag[i].ID == b.ID && w.Bag[i].Q == b.Q {
			w.drop(i, n)
			break
		}
	}
	sum := price(b) * n
	w.Coins += sum
	w.Count["earned"] += sum
	w.Count["sold"] += n
	s.thanks(w)
	g.Sound("coin")
	row := k/shelfN - s.l.top["sell"]
	s.fly = append(s.fly, flier{id: b.ID, x: shelfX + k%shelfN*shelfW + shelfW/2, y: shelfY + row*shelfH + 20, u: 88, v: 90})
	for i := range min(6, 1+sum/20) {
		s.fly = append(s.fly, flier{id: "coin", x: 88, y: 96, u: 30, v: 264, wait: 14 + i*3})
	}
	if s.out == 0 && len(s.t.Paid) > 0 && (s.still > 60 || s.talk.shown >= s.talk.total) {
		s.say(One(w.rnd, s.t.Paid))
	}
}

// cardFor tells everything about what is chosen; b: it comes out of his bag. It gives true if the button was used.
func (s *shop) cardFor(g *Game, w *World, q *good, b *Stack) bool {
	c, u := g.C, &g.ui
	const x, y, wd, ht = 170, 246, 460, 106
	g.Panel(x, y, wd, ht)
	bx, by, bw := x+8, y+8, 88
	g.block(bx, by, bw, bw, px.Wood[7], 1)
	c.Rect(bx+4, by+70, bw-8, 2, px.Wood[6])
	kind, rest := kindOf(q.ID)
	switch kind {
	case "look":
		g.figure(&LookOf(rest).Outfit, bx+bw/2, by+76, 2, [4]int{bx + 2, by + 2, bw - 4, bw - 4}, "")
	case "skin":
		o := w.Wear
		o.Skin = rest
		g.figure(&o, bx+bw/2, by+76, 2, [4]int{bx + 2, by + 2, bw - 4, bw - 4}, "")
	default:
		c.Glaze(bx+bw/2-22, by+74, 44, 4, 0, 50)
		g.stand(q.ID, bx+bw/2, by+76, bw-10, 66, 4, px.Opt{})
	}
	tx, tw := x+108, 228
	name := nameOf(q.ID)
	if kind == "tool" {
		if n := w.level(rest); n > 0 && len(toolDeals[rest].Zh) > 0 && strings.Contains(toolDeals[rest].Zh, "@") || rest == "net" || rest == "rod" {
			name += pick(", level ", " ") + num(max(1, n)+1) + pick("", " 级")
		}
	}
	g.text(tx, y+9, fitted(px.Text12, name, tw))
	if q.Q > 0 {
		g.stars(tx+px.Text12.Width(fitted(px.Text12, name, tw))+8, y+12, q.Q)
	}
	ly := y + 28
	for i, l := range px.Text12.Wrap(s.about(w, q), tw) {
		if i > 3 {
			break
		}
		px.Text12.Text(c, tx, ly, l, cDim, -1)
		ly += 16
	}
	switch kind {
	case "seed":
		g.seasonChips(tx, y+ht-20, Crops[rest].Seasons)
	default:
		mx := tx
		for _, m := range q.Cost {
			col := cInk
			if w.count(m.ID) < m.N {
				col = px.Red[2]
			}
			g.fit(m.ID, mx, y+ht-24, 18, 18, 1, px.Opt{})
			t := num(w.count(m.ID)) + "/" + num(m.N)
			px.Text12.Text(c, mx+22, y+ht-21, t, col, -1)
			mx += 34 + px.Text12.Width(t)
		}
	}

	// price, how many, and the button
	rx, rw := x+wd-108, 98
	n := s.many(q)
	if b != nil {
		n = min(b.N, s.amount)
	}
	unit := "coin"
	if q.Token {
		unit = "ticket"
	}
	total := num(q.Price * n)
	ww := px.Text12.Width(total)*2 + 24
	g.iconAt(unit, rx+rw-ww+8, y+20, 2, px.Opt{})
	px.Text12.Big(c, rx+rw-ww+24, y+8, total, px.Gold[1])
	have := w.countOf(q.ID)
	if b != nil {
		have = b.N
	}
	if have > 0 {
		px.Text10.Right(c, rx+rw, y+34, pick("you have ", "已有 ")+num(have), cDim)
	}
	single := s.manyOf(q, b) < 2
	if !single {
		kw := capWidth(g.keyName(KPrev))
		steps := []int{1, 5, 10, 50}
		at := 0
		for i, v := range steps {
			if v <= s.amount {
				at = i
			}
		}
		if u.Key(KPrev, rx+4, y+50) && at > 0 {
			s.amount = steps[at-1]
			g.Sound("tick")
		}
		if u.Key(KNext, rx+rw-kw-4, y+50) && at < len(steps)-1 {
			s.amount = steps[at+1]
			g.Sound("tick")
		}
		px.Text12.Center(c, rx, y+51, rw, "×"+num(n), cInk)
	}
	label := pick("Buy", "买下")
	if b != nil {
		label = pick("Sell", "卖掉")
		if g.Set.Hints {
			cw := capWidth(g.keyName(KTool))
			g.keyCap(tx, y+ht-22, g.keyName(KTool), false)
			px.Text12.Text(c, tx+cw+6, y+ht-21, pick("sell all of them", "全部卖掉"), cDim, -1)
		}
	} else if q.Token {
		label = pick("Exchange", "兑换")
	}
	return u.Button("go", rx, y+ht-32, rw, 24, label)
}

// manyOf: how many could change hands at once.
func (s *shop) manyOf(q *good, b *Stack) int {
	if b != nil {
		return b.N
	}
	kind, _ := kindOf(q.ID)
	if q.ID == "field" || kind != "" && kind != "seed" && kind != "u" && kind != "pet" {
		return 1
	}
	if q.Left != 0 {
		return max(q.Left, 1)
	}
	return 99
}

// level of a tool; net and rod he has from the beginning.
func (w *World) level(tool string) int {
	if tool == "net" || tool == "rod" {
		return max(1, w.Tools[tool])
	}
	return w.Tools[tool]
}

// countOf tells how many of anything he has, not only of things in the bag.
func (w *World) countOf(id string) (n int) {
	kind, rest := kindOf(id)
	switch kind {
	case "":
		return w.count(id)
	case "u":
		n = w.Store[rest]
		for _, r := range w.Rooms {
			for _, p := range r.Pieces {
				n += b2i(p.ID == rest)
			}
		}
	case "seed":
		for _, l := range w.Seeds {
			if l.Crop == rest {
				n += l.N
			}
		}
	case "pet":
		for _, a := range w.Animals {
			n += b2i(a.Kind == rest)
		}
	}
	return
}

// about is what the card says.
func (s *shop) about(w *World, q *good) string {
	kind, rest := kindOf(q.ID)
	switch kind {
	case "":
		if q.ID == "field" {
			a, b := fieldSizes[clamp(w.Fields-1, 0, 3)], fieldSizes[clamp(w.Fields, 0, 3)]
			return pick("From ", "从 ") + num(a[2]) + "×" + num(a[3]) + pick(" to ", " 格变成 ") + num(b[2]) + "×" + num(b[3]) + pick(" beds. The fence moves over by itself, slowly.", " 格。围栏会自己慢慢挪过去。")
		}
		i := Items[q.ID]
		t := i.Note.String()
		if i.Food > 0 {
			t += pick(" Fills +", "饱腹 +") + num(i.Food*(100+q.Q*12)/1000) + pick(".", "。")
		}
		return t
	case "u":
		f := Furnitures[rest]
		t := groupNames[f.Group].String()
		if f.Use != "" {
			if a, ok := uses[f.Use]; ok {
				t += pick(". With it he can: ", "。可以用来：") + a.Hint.String()
			}
		}
		return t + pick(". It is brought to your house.", "。买了就送到家里。")
	case "look":
		return pick("A whole outfit. The parts can be worn one by one, too.", "一整套。每一件也可以拆开来搭配。")
	case "skin":
		return pick("A new colour from head to claw. It does not come off in the wash.", "从头到爪换一种颜色，洗澡不掉色。")
	case "seed":
		k := Crops[rest]
		t := pick("Ripe after ", "") + num(k.Grow) + pick(" hours with water", " 小时成熟")
		if k.Again > 0 {
			t += pick(", then again every ", "，之后每 ") + num(k.Again) + pick("", " 小时再结一次")
		}
		return t + pick(". A harvest sells for about ", "。收成大约卖 ") + num(Items[rest].Price*k.Yield) + pick(".", "。")
	case "wall", "floor":
		return pick("For any room. Change it whenever you like when you furnish the house.", "哪个房间都能用，布置房间的时候随时能换。")
	case "tool":
		return strings.ReplaceAll(toolDeals[rest].String(), "@", num([]int{1, 2, 4, 6}[clamp(w.level(rest)+1, 0, 3)]))
	case "room":
		return map[string]Tx{"lab": T("A place with a rack, a workbench and a door that is round and does not open yet.", "有机柜和工作台，还有一扇圆门，现在还打不开。"), "studio": T("Light from the north, an easel, a piano. Bring your own ideas.", "朝北的光，一个画架，一架钢琴。灵感自备。"),
			"attic": T("Under the roof: a telescope, an aquarium, and a chest that nobody remembers.", "屋顶下面，有望远镜、鱼缸和一只没人记得的箱子。")}[rest].String()
	case "big":
		return pick("Room for four more animals.", "多住四只动物。")
	case "pet":
		d := speciesOf(rest)
		t := d.Note.String()
		if n := w.roomFor(d.Home); n > 0 {
			t += pick(" Free places: ", "还能住 ") + num(n) + pick(".", " 只。")
		} else {
			t += pick(" But the house is full.", "可惜屋里已经住满了。")
		}
		return t
	case "dish":
		d := dishByID[rest]
		t := ""
		for _, k := range methods {
			if k.ID == d.How {
				t = k.Name.String() + pick(": ", "：")
			}
		}
		for i, n := range d.Need {
			if i > 0 {
				t += pick(", ", "、")
			}
			t += tagName(n.Tag)
			if n.N > 1 {
				t += "×" + num(n.N)
			}
		}
		return t
	case "cross":
		for _, k := range crossings {
			if k[2] == rest {
				return pick("Plant "+nameEn(k[0])+" and "+nameEn(k[1])+" side by side, let both get ripe, and pick one. Now and then the seed is something new.", "把"+nameZh(k[0])+"和"+nameZh(k[1])+"种在一起，都长好了再收，偶尔会收到新的种子。")
			}
		}
	case "flag":
		return pick("Keeps the crows away. He also listens well.", "能赶乌鸦，也很会听人说话。")
	}
	return ""
}
