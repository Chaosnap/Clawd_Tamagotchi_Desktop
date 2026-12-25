package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The easel as one sees it, and the pages that belong to it. The canvas itself lies on the picture without any light: its colours are the
// ones in the tin at every hour.

const (
	ptC  = 6 // pixels of the window for one dot
	ptX0 = 17
	ptY0 = 11
)

// origin is the corner of the canvas in the window.
func (m *easeling) origin() (x, y int) { return (ptX0 - m.a.X) * 2, (ptY0 - m.a.Y) * 2 }

func (m *easeling) paint() {
	a, w := m.a, m.w
	a.X, a.Y = 0, 0
	if m.demo {
		a.X = -84
	}
	air := w.nowAir()
	h := hourOf(solar(w.Clock.Min(), w.season()), air)
	h.moonlight(w.moonPhase())
	var amb [3]int
	for i := range amb {
		amb[i] = clamp(h.amb[i]+h.sun[i]*3/4, 40, 256)
		if m.inside {
			amb[i] = (amb[i] + [3]int{236, 216, 196}[i]*2) / 3
		}
	}
	a.open(amb)
	if m.inside {
		a.frame("pt_studio", 0, 0, 0, px.Opt{})
		if a.X < 0 {
			a.frame("pt_studio", 0, -320, 0, px.Opt{})
		}
		a.frame("u_plant_big", 0, 252, 158, px.Opt{})
		a.sprite("u_lamp", 312, 160, px.Opt{})
	} else {
		m.meadow(&h, air)
	}
	a.C.Glaze(20-a.X, 176, 180, 4, 0, 70)
	a.frame("pt_easel", 0, 2, 0, px.Opt{})
	a.frame("pt_jar", 0, 24, 151, px.Opt{})
	a.frame("pt_tubes", 0, 66, 151, px.Opt{})
	a.frame("pt_cloth", 0, 190, 151, px.Opt{})
	k := h.darkness()
	a.lamp(112, 40, 190, px.RGB(255, 226, 180), 60+k*2/3)
	if !m.inside && k > 90 { // a lantern hangs on the easel
		a.sprite("y_lantern_paper", 214, 40, px.Opt{})
	}
	if q := &m.him; q.pic != nil {
		x := q.X >> 8
		a.glaze(x-15, 175, 30, 3, 0, 80)
		a.lamp(x, 150, 60, px.RGB(255, 224, 190), 50+k/2)
		a.large(q.pic, x+q.px*2, q.Y>>8+q.py*2, 2, px.Opt{Flip: q.flip, Lit: 120})
	}
	if !m.demo {
		a.frame("pt_tin", 0, 220, 3, px.Opt{Lit: 210})
		a.frame("pt_tray", 0, 220, 62, px.Opt{Lit: 210})
	}
	if m.over > 0 && m.over < 60 && m.over%4 == 0 {
		x, y := a.r.In(20, 206), a.r.In(12, 140)
		a.burst(x, y, 5, 260, []uint8{px.Glow[2], px.Glow[3], px.Glow[8]}, 1, true)
	}
	a.close(50)
}

// meadow is the garden behind the easel.
func (m *easeling) meadow(h *hour, air *Air) {
	a, c := m.a, m.a.C
	for y := 0; y < 124; y += 4 {
		t := y * 512 / 124
		col := px.Mix(h.top, h.mid, min(t, 256))
		if t > 256 {
			col = px.Mix(h.mid, h.low, t-256)
		}
		c.Box(0, y, ViewW, 4, col&0xFFFFFF|runFinal)
	}
	for i := range 60 {
		if k := h.stars - hash(i, 4, 33)%120; k > 40 {
			c.Box(hash(i, 1, 33)%ViewW, hash(i, 2, 33)%96, 1, 1, px.Mix(h.mid, 0xFFFFFF, min(k, 220))&0xFFFFFF|runFinal)
		}
	}
	cloud := px.Get("z_cloud").F[0]
	for i := range 2 + air.Cloud/80 {
		x := mod(hash(i, 5, 33)+a.T/(9+i*2), ViewW+90) - 60
		a.C.Draw(cloud, x, 12+hash(i, 6, 33)%70, px.Opt{W: 62, H: 16})
	}
	for _, x := range [2]int{-320, 0} {
		if x+320 > a.X {
			a.frame("l_far", 0, x, 126, px.Opt{Map: px.Swap(px.Indigo[:2], px.Green[1:3])})
			a.frame("pt_lawn", 0, x, 122, px.Opt{})
		}
	}
	a.frame("n_bush", 0, 236, 132, px.Opt{})
	a.frame("n_flowers_yellow", 0, 224, 146, px.Opt{})
	a.frame("n_flowers_blue", 0, 316, 150, px.Opt{})
	for i := range 2 {
		t := a.T + i*400
		x, y := 262+px.Sin(t/3+i*90)*34>>14, 118+px.Sin(t/2)*9>>14
		if h.darkness() < 110 && air.Rain < 40 {
			a.pic(px.Get("n_butterfly").At(t*2), x, y, px.Opt{})
		}
	}
	for i := range max(air.Rain, air.Snow) / 3 {
		x := hash(i, 3, 5) % ViewW
		if air.Snow > air.Rain {
			c.Rect(x+px.Sin(a.T/2+i*40)*3>>14, (hash(i, 7, 5)+a.T*2/3)%178, 1+i%2, 1+i%2, px.Grey[7])
		} else {
			c.Glaze(x, (hash(i, 7, 5)+a.T*5)%178, 1, 6, 0xF0DCC8, 90)
		}
	}
}

func (m *easeling) instruments(on bool) {
	g := m.g
	u := &g.ui
	m.canvas()
	if m.demo {
		return
	}
	m.tip = -1
	u.begin("easel", on && (m.shelf || u.mouse) && !m.down)
	if !m.shelf {
		u.still = true
	}
	m.tin()
	m.tray()
	done := false
	if m.begun {
		s := pick("Finished", "画好了")
		done = u.Button("done", 442, 316, 92, 26, s)
	}
	u.end()
	m.card()
	if m.sayT > 0 && m.tip < 0 {
		x, y := m.a.screen(290, 176)
		g.bubble(x, y-86, m.say, m.sayT)
	}
	if on && len(m.w.Pictures) < 2 && m.t < 60*40 {
		m.keys()
	}
	if done {
		m.finish()
	}
}

// keys, for the first pictures.
func (m *easeling) keys() {
	g, x := m.g, 38
	l := [][2]string{{g.keyName(KA), pick("paint", "画")}, {g.keyName(KB), pick("wipe", "擦")}, {g.keyName(KPrev) + " " + g.keyName(KNext), pick("colour", "换色")}, {"1–9", pick("tools", "工具")}, {g.keyName(KBag), pick("the tin", "去颜料盒")}}
	if m.page != nil && m.left > 0 {
		l[3][1] = pick("numbers", "数字")
	}
	if g.ui.mouse {
		l = [][2]string{{pick("left", "左键"), pick("paint", "画")}, {pick("right", "右键"), pick("wipe", "擦")}, {pick("wheel", "滚轮"), pick("width", "粗细")}, {"F", pick("take a colour", "取色")}}
	}
	for _, q := range l {
		x += g.keyCap(x, 334, q[0], false) + 5
		px.Text12.Outlined(g.C, x, 335, q[1], px.Wood[8], px.Ink[1])
		x += px.Text12.Width(q[1]) + 12
	}
}

// canvas draws the picture, the numbers of the book and what the tool would do.
func (m *easeling) canvas() {
	g, c := m.g, m.g.C
	x0, y0 := m.origin()
	for y := range ptH {
		for x := 0; x < ptW; {
			k, n := m.shown(y*ptW+x), 1
			for x+n < ptW && m.shown(y*ptW+x+n) == k {
				n++
			}
			c.Rect(x0+x*ptC, y0+y*ptC, n*ptC, ptC, k)
			x += n
		}
	}
	if m.page != nil && m.left > 0 {
		m.numbers(x0, y0)
	}
	if m.demo {
		return
	}
	if m.mirror > 0 { // where the mirror stands
		for y := 0; y < ptH*ptC; y += 12 {
			c.Glaze(x0+ptW*ptC/2-1, y0+y, 2, 6, px.Pal[px.Crab[3]]&0xFFFFFF, 150)
		}
	}
	if m.mirror == 4 {
		for x := 0; x < ptW*ptC; x += 12 {
			c.Glaze(x0+x, y0+ptH*ptC/2-1, 6, 2, px.Pal[px.Crab[3]]&0xFFFFFF, 150)
		}
	}
	over := g.In.MIn && g.In.in(x0, y0, ptW*ptC, ptH*ptC)
	if g.ui.mouse && !over && !m.down || m.shelf {
		return
	}
	x, y := m.x>>8, m.y>>8
	col := px.Pal[paints[m.col]] & 0xFFFFFF
	dot := func(x, y int) {
		if onCanvas(x, y) {
			c.Box(x0+x*ptC, y0+y*ptC, ptC, ptC, col)
		}
	}
	bx, by, bw, bh := x, y, 1, 1
	switch {
	case m.page != nil && m.left > 0:
		if n := m.page.area[y*ptW+x]; n >= 0 && !m.done[n] {
			for i, a := range m.page.area {
				if a == n {
					c.Glaze(x0+i%ptW*ptC, y0+i/ptW*ptC, ptC, ptC, col, 90)
				}
			}
			if !m.page.roomy[n] || m.page.keys[m.page.want[n]] != paints[m.col] { // which number was it?
				s := num(int(m.page.want[n]) + 1)
				tx := clamp(x0+x*ptC+14, x0, x0+ptW*ptC-20)
				g.block(tx, y0+y*ptC-18, 20, 16, px.Ink[1], 1)
				px.Text10.Center(c, tx, y0+y*ptC-16, 21, s, px.Wood[8])
			}
		}
	case m.from:
		m.shape(x, y, dot)
	case m.tool == toStamp:
		p := m.stampPic()
		_, _, w, h := p.Bounds()
		bx, by, bw, bh = x-w/2, y-h/2, w, h
		off := c.Clip(x0, y0, ptW*ptC, ptH*ptC)
		q := *p
		px0, py0, _, _ := p.Bounds()
		q.AX, q.AY = px0, py0
		if m.flip {
			q.AX = px0 + w - 1
		}
		c.Draw(&q, x0+bx*ptC+b2i(m.flip)*(ptC-1), y0+by*ptC, px.Opt{W: p.W * ptC, H: p.H * ptC, Flip: m.flip, Alpha: 170})
		off()
	case m.tool == toSpray:
		bx, by, bw, bh = x-6, y-6, 13, 13
	case m.tool == toPick || m.tool == toBucket || m.tool == toLine || m.tool == toRing:
		dot(x, y)
	default:
		l := easelDabs[min(m.tool, 2)]
		for _, d := range l {
			m.twins(x+d[0], y+d[1], dot)
		}
		r := (isqrt(len(l)*4) - 1) / 2
		bx, by, bw, bh = x-r, y-r, 2*r+1, 2*r+1
	}
	// four corners, dark and light, so that they are seen on every colour
	for k, edge := range [2]uint8{px.Ink[0], px.Grey[7]} {
		a, b := x0+bx*ptC-4+k*2, y0+by*ptC-4+k*2
		w, h := bw*ptC+8-k*4, bh*ptC+8-k*4
		for i := range 4 {
			cx, cy := a+(i&1)*(w-6), b+i>>1*(h-2)
			c.Rect(cx, cy, 6, 2, edge)
			c.Rect(a+(i&1)*(w-2), b+i>>1*(h-6), 2, 6, edge)
		}
	}
}

// numbers: lines between the areas that wait for paint, and what belongs into them.
func (m *easeling) numbers(x0, y0 int) {
	c, q := m.g.C, m.page
	now := slices.Index(q.keys, paints[m.col])
	open := func(i int) bool { return q.area[i] >= 0 && !m.done[q.area[i]] }
	pale := px.Pal[paints[m.col]] & 0xFFFFFF
	k := 46 + px.Sin(m.a.T*2)*14>>14
	for y := range ptH {
		for x := range ptW {
			i := y*ptW + x
			if open(i) && int(q.want[q.area[i]]) == now && !m.demo {
				c.Glaze(x0+x*ptC, y0+y*ptC, ptC, ptC, pale, k)
			}
		}
	}
	line := px.Wood[5]
	for y := range ptH {
		for x := range ptW {
			i := y*ptW + x
			if x < ptW-1 && q.area[i] != q.area[i+1] && (open(i) || open(i+1)) {
				c.Rect(x0+x*ptC+ptC-1, y0+y*ptC, 2, ptC+1, line)
			}
			if y < ptH-1 && q.area[i] != q.area[i+ptW] && (open(i) || open(i+ptW)) {
				c.Rect(x0+x*ptC, y0+y*ptC+ptC-1, ptC+1, 2, line)
			}
		}
	}
	for n := range q.want {
		if m.done[n] || !q.roomy[n] {
			continue
		}
		ink := cDim
		if int(q.want[n]) == now && !m.demo {
			ink = cInk
		}
		px.Text10.Center(c, x0+q.at[n][0]*ptC, y0+q.at[n][1]*ptC, 2*ptC+1, num(int(q.want[n])+1), ink)
	}
}

// tin: the 45 colours.
func (m *easeling) tin() {
	g, u, c := m.g, &m.g.ui, m.g.C
	x0, y0 := m.a.screen(224, 6)
	book := m.page != nil && m.left > 0
	for i, k := range paints {
		x, y := x0+i/5*20, y0+i%5*20
		hot, hit := u.Area("pan"+num(i), x, y, 20, 20)
		u.own()
		dy := 0
		if hot && u.down() {
			dy = 2
		}
		no := -1
		if book {
			no = slices.Index(m.page.keys, k)
		}
		c.Rect(x+2, y+2, 16, 16, px.Ink[0])
		c.Rect(x+2, y+2+dy, 16, 14, k)
		c.Rect(x+2, y+14+dy, 16, 2, px.Darker[k])
		if book && no < 0 {
			c.Glaze(x+2, y+2, 16, 16, px.Pal[px.Ink[2]]&0xFFFFFF, 170)
		}
		if i == m.col {
			c.Rect(x, y, 20, 2, px.Grey[7])
			c.Rect(x, y+18, 20, 2, px.Grey[7])
			c.Rect(x, y, 2, 20, px.Grey[7])
			c.Rect(x+18, y, 2, 20, px.Grey[7])
		} else if hot {
			c.Rect(x, y, 20, 2, px.Gold[4])
			c.Rect(x, y+18, 20, 2, px.Gold[4])
		}
		if no >= 0 {
			ink := px.Grey[7]
			if bright(px.Pal[k]) > 130 {
				ink = px.Ink[0]
			}
			if m.waits(no) > 0 {
				px.Text10.Center(c, x+1, y+4+dy, 19, num(no+1), ink)
			} else {
				px.Text10.Center(c, x+1, y+4+dy, 19, "✓", ink)
			}
		}
		if hit {
			m.col = i
			g.Sound("pop")
			if !u.mouse { // and back to the canvas with it
				m.shelf, m.hush = false, true
			}
		}
	}
}

// tray: the twelve tools.
func (m *easeling) tray() {
	g, u, c := m.g, &m.g.ui, m.g.C
	x0, y0 := m.a.screen(222, 64)
	book := m.page != nil && m.left > 0
	for i := range easelTools {
		x, y := x0+i%6*32, y0+i/6*32
		hot, hit := u.Area("tool"+num(i), x, y, 30, 30)
		u.own()
		on := i == m.tool || i == toMirror && m.mirror > 0
		if on {
			c.Rect(x, y, 30, 30, px.Gold[5])
		} else if hot {
			c.Rect(x, y, 30, 30, px.Wood[3])
		}
		pic := easelTools[i].Pic
		if i == toMirror && m.mirror == 4 {
			pic = "mirror4"
		}
		dy := 0
		if hot && u.down() {
			dy = 2
		}
		o := px.Opt{}
		if book && i != toBucket && i < toUndo || i == toUndo && len(m.old) == 0 || i == toRedo && len(m.later) == 0 {
			o.Alpha = 90
		}
		g.pic(px.Get("pt_t_" + pic).F[0], x+15, y+15+dy, 2, o)
		if i == toRing && m.disc {
			c.Disc(x+15, y+15+dy, 6, 6, px.Mint[2])
		}
		if hot {
			m.tip = i
		}
		if hit {
			m.choose(i)
			if !u.mouse && i != toUndo && i != toRedo {
				m.shelf, m.hush = false, true
			}
		}
	}
}

// card: what a tool does, what somebody wishes, or how far the page is.
func (m *easeling) card() {
	g, c := m.g, m.g.C
	const x, y, wd = 442, 202, 188
	book := m.page != nil && m.left > 0
	if m.tip < 0 && (m.order == nil && !book || m.sayT > 0) { // or he has the word at the moment
		return
	}
	ht := 60
	if m.tip < 0 && m.order != nil && !book {
		ht = 24 + len(m.order.Wish)*16 + 6
	}
	g.box(x, y, wd, ht, cPaper)
	switch {
	case m.tip >= 0:
		t := &easelTools[m.tip]
		px.Text12.Text(c, x+10, y+6, t.Name.String(), px.Crab[2], -1)
		if m.tip < 9 {
			px.Text10.Right(c, x+wd-10, y+8, num(m.tip+1), cDim)
		}
		for i, l := range px.Text10.Wrap(t.Note.String(), wd-20) {
			px.Text10.Text(c, x+10, y+25+i*13, l, cInk, -1)
		}
	case book:
		name := ""
		for i := range bookNames {
			if bookNames[i].ID == m.book {
				name = bookNames[i].Name.String()
			}
		}
		n := len(m.done)
		px.Text12.Text(c, x+10, y+6, fitted(px.Text12, name, 120), px.Crab[2], -1)
		px.Text10.Right(c, x+wd-10, y+8, num(n-m.left)+"/"+num(n), cDim)
		g.pill(x+10, y+25, wd-20, 8, (n-m.left)*1000/n, px.Mint[2], px.Mint[1])
		px.Text10.Text(c, x+10, y+40, pick("By numbers, or as he likes.", "按数字涂，或者按自己的来。"), cDim, -1)
	default:
		o := m.order
		d := folkByID(o.Who)
		px.Text12.Text(c, x+10, y+6, pick(d.Name.En+" would like", d.Name.Zh+"想要一幅画"), px.Crab[2], -1)
		for i, q := range o.Wish {
			ok, n, most := q.met(&m.seen)
			ly := y + 25 + i*16
			c.Rect(x+10, ly+1, 10, 10, px.Wood[5])
			c.Rect(x+12, ly+3, 6, 6, [2]uint8{px.Wood[8], px.Mint[2]}[b2i(ok)])
			ink := cInk
			if ok {
				ink = px.Mint[0]
			}
			px.Text10.Text(c, x+26, ly, q.text(), ink, -1)
			if q.Kind != "few" && !ok {
				px.Text10.Right(c, x+wd-10, ly, num(n)+"/"+num(most), cDim)
			}
		}
	}
}

// ---- the stamps

const stampNames = "me k_moss k_pagu k_pip k_otto k_hoot k_bolt k_fern k_kernel_sit k_lumi k_null k_oracle " +
	"z_sun z_moon z_cloud z_stars n_bird z_balloon z_kite z_plane z_ufo z_whale a_fishy n_butterfly " +
	"n_spire n_pine2 n_palm2 n_sapling n_bush n_rosebush n_sunflower n_tulips n_flowers_red n_flowers_blue n_fern n_reeds " +
	"n_mushroom n_stump n_rock1 n_crystal n_shell1 n_starfish n_coral n_searock y_palmboat y_boat y_sandcastle y_umbrella " +
	"y_snowman y_campfire y_tent y_bench y_fence_white y_lamp y_lamp_red y_signpost y_pot y_present a_cactus u_plush_cat"

type stampSheet struct {
	m *easeling
	t int
}

// Over leaves the canvas visible.
func (q *stampSheet) Over() {}

// Run shows sixty stamps.
func (q *stampSheet) Run(g *Game, on bool) {
	c, u := g.C, &g.ui
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*16, 110))
	const x, y, wd, ht = 20, 34, 600, 292
	g.Window(x, y, wd, ht, pick("Stamps", "图章"), 1)
	u.begin("stamps", on)
	l := stampsAll()
	if q.t == 1 {
		u.Focus(q.m.stamp)
	}
	for i, id := range l {
		bx, by := x+16+i%12*48, y+32+i/12*50
		if f := w0(g.W, id); f != nil && !f.Met { // he has not met this one
			g.block(bx, by, 44, 46, px.Wood[7], 1)
			px.Text12.Center(c, bx, by+16, 44, "?", px.Wood[5])
			continue
		}
		hot, hit := u.Area(id, bx, by, 44, 46)
		u.own()
		g.block(bx, by, 44, 46, [2]uint8{px.Wood[7], px.Grey[7]}[b2i(hot)], 1)
		if id == "me" {
			o := g.W.Wear
			g.figure(&o, bx+22, by+42, 1, [4]int{bx, by, 44, 46}, "idle")
		} else {
			p := px.Get(id).F[0]
			g.standing(p, bx+22, by+42, 40, 40, 2, px.Opt{})
		}
		if hit {
			q.m.stamp, q.m.flip, q.m.hush = id, false, true
			g.Pop()
			g.Sound("pop")
			break
		}
	}
	u.end()
	if on && g.Top() == Screen(q) && (g.In.Press(KB) || g.In.Press(KMenu)) {
		q.m.hush = true
		g.Pop()
		g.Sound("back")
	}
}

// w0 finds the friend whom a stamp shows.
func w0(w *World, stamp string) *Friend {
	for _, d := range folkDefs {
		if stamp == d.Sprite || stamp == d.Sprite+"_sit" || strings.HasPrefix(stamp, "k_"+d.ID) {
			return w.Friends[d.ID]
		}
	}
	return nil
}

// ---- the book, and the photographs

type bookList struct {
	m *easeling
	t int
}

// Over leaves the easel visible.
func (q *bookList) Over() {}

// Run shows the pages: those that he has done in their colours, the others as lines.
func (q *bookList) Run(g *Game, on bool) {
	c, u, w := g.C, &g.ui, g.W
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*16, 110))
	const x, y, wd, ht = 74, 14, 492, 332
	g.Window(x, y, wd, ht, pick("The colouring book", "填色本"), 1)
	u.begin("book", on)
	name := ""
	for i := range bookNames {
		b := &bookNames[i]
		bx, by := x+16+i%5*93, y+30+i/5*66
		hot, hit := u.Area(b.ID, bx, by, 88, 60)
		u.own()
		edge := px.Wood[5]
		if hot {
			edge, name = px.Crab[3], b.Name.String()
		}
		c.Rect(bx, by, 88, 60, edge)
		c.Rect(bx+2, by+2, 84, 56, px.Wood[8])
		p := px.Get("pt_book_" + b.ID).F[0]
		if w.Flags["book:"+b.ID] > 0 {
			g.pic(p, bx+12, by+8, 1, px.Opt{})
		} else {
			g.outline(p, bx+12, by+8)
		}
		if hit {
			q.m.open(func() { q.m.openBook(b.ID) })
			g.Sound("page")
			break
		}
	}
	u.end()
	px.Text12.Center(c, x, y+ht-28, wd, name, cInk)
	if on && g.Top() == Screen(q) && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
}

// outline draws only the edges between the colours of a picture.
func (g *Game) outline(p *px.Pic, x, y int) {
	at := func(i, j int) uint8 { return p.Get(i-p.AX, j-p.AY) }
	for j := range ptH {
		for i := range ptW {
			if i < ptW-1 && at(i, j) != at(i+1, j) || j < ptH-1 && at(i, j) != at(i, j+1) {
				g.C.Rect(x+i, y+j, 1, 1, px.Wood[4])
			}
		}
	}
}

type photoList struct {
	m   *easeling
	t   int
	top int
}

// Over leaves the easel visible.
func (q *photoList) Over() {}

// Run shows his last photographs as he would paint them.
func (q *photoList) Run(g *Game, on bool) {
	c, u, w := g.C, &g.ui, g.W
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*16, 110))
	const x, y, wd, ht = 74, 14, 492, 332
	g.Window(x, y, wd, ht, pick("Which one shall it be?", "照着哪一张画？"), 0)
	u.begin("photos", on)
	name := ""
	most := max(0, (len(w.Album)+4)/5-4)
	if on && g.In.Wheel != 0 {
		q.top = clamp(q.top-sgn(g.In.Wheel), 0, most)
	}
	for i := range 20 {
		n := len(w.Album) - 1 - i - q.top*5
		if n < 0 {
			break
		}
		id := w.Album[n]
		bx, by := x+16+i%5*93, y+30+i/5*66
		hot, hit := u.Area(id, bx, by, 88, 60)
		u.own()
		edge := px.Wood[5]
		s := w.snapOf(id)
		if hot {
			edge, name = px.Crab[3], s.Where+" · "+clockText(s.Min)
		}
		c.Rect(bx, by, 88, 60, edge)
		c.Rect(bx+2, by+2, 84, 56, px.Wood[7])
		p := g.printOf(w, id)
		if t := g.thumbOf(p, id, 80, 52); t != nil {
			g.paste(t, bx+4, by+4)
		}
		if hit && p != nil {
			from := s.Where
			q.m.open(func() {
				q.m.begin(fromPhoto(p))
				q.m.photo, q.m.begun = from, true
				q.m.remark(T("So that is what it looks like in dots.", "原来一格一格地看是这样的。"))
			})
			g.Sound("page")
			break
		}
	}
	u.end()
	if most > 0 {
		px.Text10.Right(c, x+wd-16, y+ht-24, num(q.top+1)+"/"+num(most+1), cDim)
	}
	px.Text12.Center(c, x, y+ht-28, wd, name, cInk)
	if on && g.Top() == Screen(q) {
		switch {
		case g.In.Press(KB) || g.In.Press(KMenu):
			g.Pop()
			g.Sound("back")
		case g.In.Press(KNext):
			q.top = min(q.top+1, most)
		case g.In.Press(KPrev):
			q.top = max(q.top-1, 0)
		}
	}
}

// ---- finished

type framed struct {
	m     *easeling
	n, t  int
	other int // how often another name was asked for
	medal int
	sent  string
}

// Over leaves the easel visible.
func (q *framed) Over() {}

// Run shows the picture in its frame, and what can be done with it.
func (q *framed) Run(g *Game, on bool) {
	c, u, w := g.C, &g.ui, g.W
	q.t++
	if q.n >= len(w.Pictures) {
		g.Pop()
		return
	}
	p := &w.Pictures[q.n]
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*16, 150))
	fx, fy := 26, 50-max(0, 14-q.t)*max(0, 14-q.t)/2&^1
	c.Glaze(fx+8, fy+12, 312, 232, 0, 80)
	g.pic(px.Get("pt_frame").F[0], fx+28, fy+28, 4, px.Opt{})
	g.painting(p, fx+28, fy+28, 4)
	if q.t > 10 && q.t < 40 { // light runs over it
		k := (q.t - 10) * 14
		for j := range 44 {
			if a := k - j*2; a > 0 && a < 250 {
				c.Glaze(fx+28+a, fy+28+j*4, 10, 4, 0xFFFFFF, 70)
			}
		}
	}
	const x, y, wd = 356, 30, 264
	o := q.m.order
	fits := o != nil && o.met(&q.m.seen) && q.sent == ""
	ht := 196
	if fits || q.sent != "" {
		ht += 76
	}
	g.Window(x, y, wd, ht, pick("Finished", "画好了"), 0)
	u.begin("framed", on && q.t > 14)
	if q.t == 1 {
		u.Focus("again")
		if fits {
			u.Focus("send")
		}
	}
	px.Text10.Text(c, x+16, y+30, pick("It is called", "这幅画叫"), cDim, -1)
	u.Field("name", x+16, y+44, wd-32-62, &p.Name, pick(24, 12))
	if u.Button("other", x+wd-72, y+43, 56, 24, pick("another", "换一个")) {
		q.other++
		p.Name = titleFor(p.P, q.other)
	}
	g.bigStars(x+88, y+80, p.Star, q.t-16)
	px.Text10.Right(c, x+wd-16, y+82, w.Clock.dateOf(p.Day).String(), cDim)
	yy := y + 104
	px.Text10.Text(c, x+16, yy, pick("Framed. It lies with the furniture.", "已经裱好，和家具放在一起。"), cDim, -1)
	yy += 20
	act := ""
	if fits || q.sent != "" {
		d := folkByID(o.Who)
		g.block(x+12, yy, wd-24, 70, px.Wood[7], 1)
		g.face(d, x+40, yy+60, 2, true)
		if q.sent != "" {
			g.para(x+68, yy+8, wd-88, q.sent, cInk)
		} else {
			px.Text12.Text(c, x+68, yy+8, pick("Just what "+d.Name.En+" wanted!", "正是"+d.Name.Zh+"想要的！"), px.Crab[2], -1)
			if u.Button("send", x+68, yy+32, wd-88, 26, pick("Give it to "+d.Name.En+"  +", "交给"+d.Name.Zh+"  +")+num(q.price())+pick(" coins", " 币")) {
				act = "send"
			}
		}
		yy += 76
	}
	bw := (wd - 40) / 2
	if u.Button("again", x+16, yy, bw, 26, pick("Another one", "再画一幅")) {
		act = "again"
	}
	if u.Button("give", x+24+bw, yy, bw, 26, pick("For somebody…", "送给谁……")) {
		act = "give"
	}
	if u.Button("back", x+16, yy+30, wd-32, 26, pick("Back to the garden air", "收好，回去")) {
		act = "back"
	}
	u.end()
	if q.medal > 0 && q.t == 50 {
		g.Toast("medal", pick("A medal, and ", "得到奖章，还有 ")+num(q.medal)+pick(" coins", " 币"))
	}
	if on && act == "" && u.field == "" && q.t > 14 && g.In.Press(KMenu) {
		act = "back"
	}
	switch act {
	case "send":
		q.deliver()
	case "again":
		g.Pop()
		g.front(q.m.info, q.m)
	case "give":
		g.Push(&handing{n: q.n})
		g.Sound("tab")
	case "back":
		g.quitGame(q.m.info)
	}
}

func (q *framed) price() int { return 60 + 25*len(q.m.order.Wish) + 15*q.m.w.Pictures[q.n].Star }

// deliver: the one who has asked gets it.
func (q *framed) deliver() {
	w, o := q.m.w, q.m.order
	n := q.price()
	w.Daily["order"] = 1
	w.stat("orders")
	w.earn(n)
	w.gain(12)
	w.bestow(q.n, o.Who, 8)
	q.sent = o.Thanks.String()
	w.g.Sound("coin")
	w.g.Sound("happy")
	w.note(T("Painted a picture for "+folkByID(o.Who).Name.En+".", "给"+folkByID(o.Who).Name.Zh+"画了一幅画。"), "paint")
}

// stampsAll gives the names of all stamps.
func stampsAll() []string { return strings.Fields(stampNames) }
