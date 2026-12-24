package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What is written over the picture while he fishes: a small tray with the bait before the cast, nothing while one waits, one gauge while
// the fish pulls, and a card when it is out of the water.

const (
	trayW   = 408
	trayX   = (W - trayW) / 2
	barHigh = 44
	trayY   = H - barHigh - 8
	catchW  = 268
	catchH  = 214
	catchX  = W - catchW - 20
	catchY  = 58
)

// clicks tells what the mouse does on the tray or on the card: a key that lies there.
func (a *angling) clicks(g *Game) (over bool, k Btn) {
	in := g.In
	hit := in.MHit&1 != 0
	at := func(x, y, w, h int, b Btn) {
		if in.in(x, y, w, h) {
			if over = true; hit {
				k = b
			}
		}
	}
	k = KNone
	switch a.st {
	case stReady:
		if in.in(trayX, trayY, trayW, barHigh) {
			over = true
		}
		at(trayX+6, trayY+4, 26, 36, KPrev)
		at(trayX+32, trayY+4, 66, 36, KNext)
		at(trayX+306, trayY+22, 96, 20, KB)
	case stCard:
		at(catchX+12, catchY+catchH-28, 128, 22, KA)
		at(catchX+144, catchY+catchH-28, 112, 22, KB)
	}
	return
}

// cm writes a length.
func cm(n int) string { return num(n/10) + "." + num(n%10) + pick(" cm", " 厘米") }

// panel draws everything that is not part of the world.
func (a *angling) panel(g *Game, on bool) {
	v, c := g.view, g.C
	show := g.Set.Hud != hudNone
	over, _ := a.clicks(g)
	g.ui.point = g.ui.point || over && on
	fx, fy := v.FX(a.hx), v.FY(a.hy)
	if q := a.who; q != nil {
		_, h := q.half()
		fy -= h * 4
	}
	switch a.st {
	case stReady:
		a.tray(g)
	case stCharge:
		if g.Set.Hints && show {
			x, y := v.SX(a.aim)*2, v.SY(a.c.Top)*2
			g.prompt(x, y-12, g.keyName(KA), pick("let go", "松手"))
		}
	case stSink:
		a.moods(g)
	case stBite:
		g.prompt(fx, fy-26, g.keyName(KA), pick("now!", "提竿！"))
		left := max(0, a.window-a.t) * 30 / max(1, a.window)
		x, y := v.FX(a.hx), v.FY(a.hy)
		col := px.Gold[4]
		if a.t < 13 {
			col = px.Mint[3]
		}
		for i := range 4 { // corners that close
			dx, dy := (i&1*2-1)*(left+10), (i>>1*2-1)*(left+10)
			c.Rect((x+dx)&^1-b2i(i&1 == 1)*6, (y+dy)&^1, 8, 2, col)
			c.Rect((x+dx)&^1, (y+dy)&^1-b2i(i>>1 == 1)*6, 2, 8, col)
		}
	case stFight:
		a.gauge(g, show)
	case stCard:
		a.card(g)
	}
	if a.wordT > 0 {
		x, y := v.FX(a.hx), v.FY(a.hy)-40-(60-a.wordT)/3
		s := a.word
		wd := px.Text12.Width(s)
		px.Text12.Outlined(c, clamp(x-wd/2, 8, W-wd-8), clamp(y, 40, H-90), s, px.Gold[5], px.Ink[1])
	}
	if a.msgT > 0 && a.st != stCard {
		l := px.Text12.Wrap(a.msg, 420)
		wd := 0
		for _, s := range l {
			wd = max(wd, px.Text12.Width(s))
		}
		x, y, k := (W-wd)/2&^1, 14, min(256, a.msgT*16)
		c.Glaze(x-12, y-5, wd+24, len(l)*16+8, px.RGB(24, 18, 40), 176*k>>8)
		for i, s := range l {
			px.Text12.Text(c, x, y+i*16, s, px.Wood[8], -1)
		}
	}
	a.peephole(g)
}

// moods puts a small sign over a fish that has seen the bait.
func (a *angling) moods(g *Game) {
	q, v := a.who, g.view
	if q == nil || q.f == nil {
		return
	}
	s := map[int]string{fmLook: "x_query", fmCome: "x_dots", fmPeck: "x_dots"}[q.mood]
	if s == "" {
		return
	}
	_, h := q.half()
	x, y := v.FX(q.x), v.FY(q.y)-h*4-6
	g.sprite(s, x&^1, y&^1, px.Opt{Tint: px.RGB(255, 250, 236), TintA: 256})
}

// tray: which bait, and who would like it.
func (a *angling) tray(g *Game) {
	w, c, in := a.w, g.C, g.In
	x, y := trayX, trayY
	if a.t < 10 { // it comes from below
		y += (10 - a.t) * 6
	}
	g.plate(x, y, trayW, barHigh, false)
	g.keyCap(x+10, y+14, g.keyName(KPrev), in.Is(KPrev))
	hot := in.in(x+32, trayY+4, 38, 36)
	g.box(x+34, y+5, 34, 34, px.Wood[7-b2i(hot)])
	name := pick("Bare hook", "空钩")
	n := 0
	switch a.armed {
	case "":
	case "coin":
		g.iconAt("coin", x+51, y+22, 2, px.Opt{})
		name, n = pick("A coin", "一枚硬币"), w.Coins
	default:
		g.fit(a.armed, x+37, y+8, 28, 28, 2, px.Opt{})
		name, n = nameOf(a.armed), w.count(a.armed)
	}
	g.keyCap(x+74, y+14, g.keyName(KNext), in.Is(KNext))
	tx := x + 100
	if n > 0 {
		name += " ×" + num(n)
	}
	g.text(tx, y+5, fitted(px.Text12, name, 196))
	// who likes it, of those that live here
	k, more := 0, 0
	for _, f := range Fishes {
		if f.Rare < 1 || !strings.Contains(f.Where, a.c.Fish) || likes(f, a.armed) < 2 {
			continue
		}
		if w.Found[f.ID] == nil || k > 3 {
			more++
			continue
		}
		g.fit(f.ID, tx+k*28, y+22, 26, 18, 2, px.Opt{})
		k++
	}
	s := pick("+", "还有 ") + num(more) + pick(" more", " 种")
	switch {
	case a.armed == "":
		s = pick("For fish with an open mind.", "等一条随缘的鱼。")
	case k == 0 && more > 0:
		s = num(more) + pick(" strangers here like it", " 种没见过的鱼爱吃")
	case k == 0:
		s = pick("Nobody here is fond of it.", "这里没谁爱吃这个。")
	case more == 0:
		s = ""
	}
	px.Text10.Text(c, tx+k*28+4*b2i(k > 0), y+25, s, cDim, -1)
	// what can be done
	c.Rect(x+300, y+8, 2, barHigh-16, cSoft)
	cast := pick("hold to cast", "按住抛竿")
	if a.c.hole[1] > 0 {
		cast = pick("let it down", "放线")
	}
	g.keyCap(x+310, y+4, g.keyName(KA), in.Is(KA))
	g.text(x+310+capWidth(g.keyName(KA))+6, y+5, cast)
	g.keyCap(x+310, y+23, g.keyName(KB), in.Is(KB))
	px.Text12.Text(c, x+310+capWidth(g.keyName(KB))+6, y+24, pick("go", "收竿"), cDim, -1)
}

// gauge shows how taut the line is. In the green part all is well.
func (a *angling) gauge(g *Game, show bool) {
	c, q, v := g.C, a.who, g.view
	const wd = 240
	x, y := (W-wd)/2, H-38
	if q == nil {
		return
	}
	if show {
		c.Glaze(x-34, y-8, wd+118, 34, px.RGB(24, 18, 40), 168)
		at := func(t int) int { return x + (wd*t/1000)&^1 }
		c.Rect(x-2, y-2, wd+4, 14, px.Ink[0])
		c.Rect(x, y, wd, 10, px.Indigo[1])
		c.Rect(at(260), y, at(700)-at(260), 10, px.Green[2])
		c.Rect(at(700), y, at(860)-at(700), 10, px.Gold[1])
		c.Rect(at(860), y, x+wd-at(860), 10, px.Red[1])
		col := px.Blue[4]
		switch {
		case a.tension >= 860:
			if col = px.Red[4]; a.T&4 == 0 {
				col = px.Orange[4]
			}
		case a.tension >= 700:
			col = px.Gold[4]
		case a.tension >= 260:
			col = px.Green[5]
		}
		c.Rect(x, y+2, at(a.tension)-x, 6, col)
		c.Rect(at(a.tension)-1, y-4, 4, 18, px.Wood[8])
		// its strength
		c.Rect(x, y+16, wd, 4, px.Ink[0])
		if a.life > 0 {
			c.Rect(x, y+16, max(2, wd*a.life/max(1, a.lives)&^1), 4, px.Pink[3])
		}
		if q.f != nil && q.known {
			g.fit(q.f.ID, x-30, y-3, 24, 22, 2, px.Opt{})
		} else {
			px.Text12.Center(c, x-32, y, 26, "?", px.Wood[8])
		}
		s, down := pick("reel in", "收线"), g.In.Is(KA)
		k := px.Wood[8]
		switch {
		case a.jump > 0:
			s, k = pick("let go!", "松手！"), px.Gold[4]
		case a.tension > 790:
			s, k = pick("let go!", "松手！"), px.Red[5]
		}
		g.keyCap(x+wd+8, y-3, g.keyName(KA), down || a.mouse && g.In.MHeld&1 != 0)
		px.Text12.Text(c, x+wd+capWidth(g.keyName(KA))+14, y-2, s, k, -1)
	}
	if a.run > 0 && a.jump == 0 && a.life > 0 { // lean against it
		_, h := q.half()
		s := map[[2]int]string{{1, 0}: "←", {-1, 0}: "→", {0, 1}: "↑", {0, -1}: "↓"}[[2]int{a.rx, a.ry}]
		fx, fy := v.FX(q.x)-8-a.rx*(a.T/6&3)*2, v.FY(q.y)-h*4-26-a.ry*(a.T/6&3)*2
		g.keyCap(clamp(fx, 8, W-28)&^1, clamp(fy, 40, H-70)&^1, s, a.lean)
	}
}

// peephole shows him in a small picture when the camera has followed the hook into the deep.
func (a *angling) peephole(g *Game) {
	v, c, h := g.view, g.C, a.w.hero
	if v.SY(waterLine) > 6 || h.pic == nil || a.st == stCard {
		return
	}
	const wd, ht = 64, 56
	const x, y = W - wd - 12, 12
	c.Glaze(x+2, y+ht, wd, 2, px.RGB(20, 16, 40), 80)
	g.box(x, y, wd, ht, px.Wood[7])
	off := c.Clip(x+2, y+2, wd-4, ht-4)
	for j := 0; j < ht; j += 4 {
		q := px.Mix(v.Hour.mid, v.Hour.low, j*256/ht) & 0xFFFFFF
		if a.c.Kind == "die" {
			q = px.Pal[px.Ink[1]] & 0xFFFFFF
		}
		c.Box(x, y+j, wd, 4, q)
	}
	k := px.Wood[4]
	if a.c.Pier == 0 {
		switch k = px.Grass[4]; a.c.Kind {
		case "ice":
			k = px.Grey[7]
		case "die":
			k = px.Green[1]
		case "fall", "hot", "town":
			k = px.Stone[3]
		}
	}
	c.Rect(x, y+ht-10, wd, 10, k)
	c.Rect(x, y+ht-10, wd, 2, px.Lighter[k])
	c.Draw(h.pic, x+wd/2-6+h.px*2, y+ht-8+h.py*2, px.Opt{W: h.pic.W * 2, H: h.pic.H * 2, Flip: h.flip})
	off()
	d := max(0, a.hy>>8-a.c.Top)
	s := num(d/10) + "." + num(d%10) + pick(" m", " 米")
	px.Text10.Outlined(c, x-px.Text10.Width(s)-6, y+2, s, px.Wood[8], px.Ink[1])
}

// card: what it is, how long, what it eats.
func (a *angling) card(g *Game) {
	q, w, c := a.who, a.w, g.C
	if q == nil {
		return
	}
	x, y := catchX, catchY
	if a.t < 14 {
		x += (14 - a.t) * (14 - a.t) * 3 / 2
	}
	x &^= 1
	g.Panel(x, y, catchW, catchH)
	in := catchW - 28
	name, note := "", ""
	switch {
	case q.f != nil:
		name, note = q.f.Name.String(), q.f.Note.String()
	case q.thing == "chest":
		name, note = pick("A chest", "沉在水底的箱子"), pick("Somebody has been looking for this for a long time. Too bad.", "有人找它找了很久。真可惜。")
	default:
		if name = nameOf(q.thing); Items[q.thing] != nil {
			note = Items[q.thing].Note.String()
		}
	}
	g.text(x+14, y+9, fitted(px.Text12, name, 150))
	switch {
	case a.fresh:
		s := pick("New!", "第一次钓到")
		g.chip(x+catchW-14-px.Text10.Width(s)-10, y+10, s, px.Orange[2], px.Grey[7])
	case a.record:
		s := pick("Record", "新纪录")
		g.chip(x+catchW-14-px.Text10.Width(s)-10, y+10, s, px.Sea[3], px.Grey[7])
	}
	// it swims in a piece of its water
	bx, by, bh := x+14, y+30, 74
	g.box(bx, by, in, bh, cEdge)
	off := c.Clip(bx+2, by+2, in-4, bh-4)
	for j := 0; j < bh; j += 4 {
		k := j * (a.c.n - 1) / bh
		c.Box(bx, by+j, in, 4, a.c.tones[k])
		for i := range 5 {
			if h := hash(i, j, 98); h%5 == 0 {
				c.Box(bx+(h>>4+a.T/4)%in, by+j, 10+h>>3%30, 2, a.c.tones[max(0, k-1)])
			}
		}
	}
	mx, my := bx+in/2, by+bh/2+px.Sin(a.T*2)*3>>14
	switch {
	case q.f != nil && winds(q.f.ID):
		g.fit(q.f.ID, mx-40, my-30, 80, 60, 5, px.Opt{})
	case q.f != nil:
		l := picOfFish(q.f, 1)
		p := l.f[a.T/11&3]
		n := clamp(min((in-24)/l.f[0].W, (bh-14)/l.f[0].H), 1, 6)
		if q.f.Rare < 5 {
			n = min(n, 3+grownTo(q.f, q.size))
		}
		g.pic(p, mx, my, n, px.Opt{Map: l.m, Flip: true})
	case q.thing == "chest":
		g.pic(px.Get("d_chest_open").F[0], mx, my+22, 4, px.Opt{})
	default:
		g.fit(q.thing, mx-32, my-28, 64, 56, 4, px.Opt{})
	}
	off()
	ly := by + bh + 6
	switch {
	case q.f != nil:
		f := q.f
		g.text(x+14, ly, cm(q.size))
		if o := w.Found[f.ID]; o != nil && !a.record && !a.fresh {
			px.Text10.Text(c, x+22+px.Text12.Width(cm(q.size)), ly+2, pick("best ", "最大 ")+cm(o.Max), cDim, -1)
		}
		v := num(w.worth(f.ID, a.grade))
		px.Text12.Right(c, x+catchW-14, ly, v, px.Gold[1])
		g.iconAt("coin", x+catchW-26-px.Text12.Width(v), ly+7, 1, px.Opt{})
		g.stars(x+14, ly+20, f.Rare)
		// what it likes
		t, n := tastes[f.ID], 0
		for i := len(t) - 1; i >= 0; i-- {
			for _, b := range baitList {
				if b.Taste == t[i] {
					g.fit(b.ID, x+catchW-36-n*24, ly+16, 22, 18, 2, px.Opt{})
					n++
					break
				}
			}
		}
		s := pick("likes", "爱吃")
		px.Text10.Text(c, x+catchW-18-n*24-px.Text10.Width(s), ly+20, s, cDim, -1)
	case q.thing == "chest":
		s := pick("Inside: ", "里面有：") + num(a.coins) + pick(" coins, ", " 枚硬币，") + nameOf(a.loot)
		g.para(x+14, ly, in, s, cInk)
	default:
		g.text(x+14, ly, pick("It bites, in a way.", "也算是咬钩了。"))
	}
	ly += 40
	for i, s := range px.Text12.Wrap(note, in) {
		if i < 2 {
			px.Text12.Text(c, x+14, ly+i*15, s, cDim, -1)
		}
	}
	by = y + catchH - 26
	k := g.In
	g.keyCap(x+16, by+2, g.keyName(KA), k.Is(KA))
	g.text(x+16+capWidth(g.keyName(KA))+6, by+3, pick("Once more", "再来一竿"))
	g.keyCap(x+150, by+2, g.keyName(KB), k.Is(KB))
	px.Text12.Text(c, x+150+capWidth(g.keyName(KB))+6, by+3, pick("Enough", "收竿"), cDim, -1)
}
