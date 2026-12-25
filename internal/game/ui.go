package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// UI draws windows and buttons and asks at the same time whether they were used. Arrows move from one to the next, the mouse points at
// them; every screen works with keyboard, mouse and gamepad without further ado. What is chosen is never covered: buttons and lines
// change their colour, everything else gets four corners round it.
type UI struct {
	g       *Game
	c       *px.Canvas
	on      bool   // the screen on top takes the input
	key     string // name of the screen
	focus   map[string]string
	now     []widget
	mouse   bool
	over    int    // the widget under the mouse, -1: none
	point   bool   // the mouse is over something that can be used
	corner  [4]int // where the corners are, in sixteenths; they glide to where they belong
	cornerO string // the screen for which that is true
	snap    int    // ticks since something was used, backwards
	tip     string
	tipX    int
	tipY    int
	grab    string // the slider that the mouse holds
	field   string
	still   bool // a list has moved the choice already
}

type widget struct {
	id         string
	x, y, w, h int
	own        bool // shows by itself that it is chosen
	row        int  // part of a row that is entered at the place where it stands: 1 tabs, 2 keys of the computer
	sel        bool // this is the place
}

// Colours of the windows.
var (
	cPaper, cInk, cEdge, cDim, cSoft, cLine uint8
)

func init() {
	cPaper, cInk, cEdge, cDim, cSoft, cLine = px.Wood[8], px.Ink[1], px.Wood[1], px.Wood[3], px.Wood[7], px.Wood[6]
}

func (u *UI) begin(key string, on bool) {
	u.on, u.key, u.now, u.tip, u.still, u.over = on, key, u.now[:0], "", false, -1
}

func (u *UI) end() {
	in := u.g.In
	if !u.on || len(u.now) == 0 {
		return
	}
	at := -1
	for i, w := range u.now {
		if w.id == u.focus[u.key] {
			at = i
		}
	}
	if at < 0 { // nothing is chosen yet: the first thing on the page itself
		at = 0
		for i, w := range u.now { // a page without anything to choose leaves it on the open tab
			if w.sel {
				at = i
			}
		}
		for i := len(u.now) - 1; i >= 0; i-- {
			if u.now[i].row == 0 {
				at = i
			}
		}
		u.focus[u.key] = u.now[at].id
	}
	dx, dy := 0, 0
	switch {
	case in.Rep(KLeft):
		dx = -1
	case in.Rep(KRight):
		dx = 1
	case in.Rep(KUp):
		dy = -1
	case in.Rep(KDown):
		dy = 1
	}
	if (dx != 0 || dy != 0) && u.field == "" && !u.still {
		u.mouse = false
		a, best, score := u.now[at], -1, 1<<30
		for i, b := range u.now {
			if i == at {
				continue
			}
			ax, ay, bx, by := a.x+a.w/2, a.y+a.h/2, b.x+b.w/2, b.y+b.h/2
			along, off := (bx-ax)*dx+(by-ay)*dy, abs((bx-ax)*dy)+abs((by-ay)*dx)
			if dy != 0 && b.x < a.x+a.w && a.x < b.x+b.w || dx != 0 && b.y < a.y+a.h && a.y < b.y+b.h {
				off /= 6
			}
			if along <= 2 {
				continue
			}
			if s := along + off*3; s < score {
				best, score = i, s
			}
		}
		if best >= 0 {
			if r := u.now[best].row; r != 0 && r != a.row {
				for i, b := range u.now {
					if b.row == r && b.sel {
						best = i
					}
				}
			}
			at = best
			u.focus[u.key] = u.now[at].id
			u.g.Sound("tick")
		}
	}
	if u.mouse {
		at = u.over
	}
	if at >= 0 && !u.now[at].own {
		u.corners(u.now[at])
	} else {
		u.cornerO = ""
	}
	if u.tip != "" {
		u.drawTip()
	}
}

// corners frames the chosen widget. The corners glide from one to the next, breathe, and close when it is used.
func (u *UI) corners(w widget) {
	to := [4]int{w.x * 16, w.y * 16, (w.x + w.w) * 16, (w.y + w.h) * 16}
	f := &u.corner
	if u.cornerO != u.key { // they come from a little further away
		u.cornerO = u.key
		*f = [4]int{to[0] - 128, to[1] - 128, to[2] + 128, to[3] + 128}
	}
	for i := range f {
		if d := to[i] - f[i]; abs(d) < 24 {
			f[i] = to[i]
		} else {
			f[i] += d * 2 / 5
		}
	}
	o := 3 + (px.Sin(u.g.T*3)+16384)>>14
	if u.snap > 0 {
		u.snap--
		o = 1
	}
	x0, y0, x1, y1 := f[0]/16-o, f[1]/16-o, f[2]/16+o, f[3]/16+o
	for _, r := range [8][4]int{{x0, y0, 8, 2}, {x0, y0, 2, 8}, {x1 - 8, y0, 8, 2}, {x1 - 2, y0, 2, 8}, {x0, y1 - 2, 8, 2}, {x0, y1 - 8, 2, 8}, {x1 - 8, y1 - 2, 8, 2}, {x1 - 2, y1 - 8, 2, 8}} {
		u.c.Rect(r[0], r[1], r[2], r[3], px.Crab[3])
	}
}

// Area is the root of all widgets: is it the chosen one, and was it used?
func (u *UI) Area(id string, x, y, w, h int) (hot, hit bool) {
	u.now = append(u.now, widget{id: id, x: x, y: y, w: w, h: h})
	if !u.on {
		return
	}
	in := u.g.In
	if in.MMoved || in.MHit != 0 {
		u.mouse = true
	}
	if u.mouse && in.in(x, y, w, h) && in.in(u.c.X0, u.c.Y0, u.c.X1-u.c.X0, u.c.Y1-u.c.Y0) {
		if u.focus[u.key] != id && in.MMoved {
			u.focus[u.key] = id
			u.g.Snd.Play("tick", 40, 0)
		}
		if u.focus[u.key] == id || in.MHit != 0 {
			u.focus[u.key] = id
			u.over, u.point, hit = len(u.now)-1, true, in.MHit&1 != 0
		}
	}
	hot = u.over == len(u.now)-1
	if u.focus[u.key] == id && !u.mouse {
		hot, hit = true, in.Press(KA) && u.field == ""
	}
	if hit {
		u.snap = 8
	}
	return
}

// own: the widget that was just made shows by itself that it is chosen.
func (u *UI) own() *widget {
	w := &u.now[len(u.now)-1]
	w.own = true
	return w
}

// down tells whether the chosen widget is being pressed at the moment.
func (u *UI) down() bool {
	return u.on && (u.mouse && u.g.In.MHeld&1 != 0 || !u.mouse && u.g.In.Is(KA) && u.field == "")
}

// Focus chooses a widget.
func (u *UI) Focus(id string) { u.focus[u.key] = id }

// Focused gives the chosen widget.
func (u *UI) Focused() string { return u.focus[u.key] }

// ---- pictures of the interface: everything in steps of two pixels, like the world

func (g *Game) box(x, y, w, h int, fill uint8) {
	c := g.C
	c.Rect(x+2, y, w-4, h, cEdge)
	c.Rect(x, y+2, w, h-4, cEdge)
	c.Rect(x+2, y+2, w-4, h-4, fill)
}

// Panel is a sheet of paper with a border and a soft shadow.
func (g *Game) Panel(x, y, w, h int) {
	x, y, w, h = x&^1, y&^1, w&^1, h&^1
	g.C.Glaze(x+4, y+h, w-4, 4, px.RGB(20, 16, 40), 90)
	g.C.Glaze(x+w, y+4, 4, h, px.RGB(20, 16, 40), 90)
	g.box(x, y, w, h, cPaper)
	g.C.Rect(x+2, y+h-4, w-4, 2, cSoft)
}

// Window is a panel with a bar that shows its name; bar: 0 warm, 1 cool, 2 night.
func (g *Game) Window(x, y, w, h int, title string, bar int) {
	g.Panel(x, y, w, h)
	x, y, w = x&^1, y&^1, w&^1
	g.titleBar(x+2, y+2, w-4, title, bar)
}

// titleBar is a strip of 20 pixels and the line below it.
func (g *Game) titleBar(x, y, w int, title string, bar int) {
	a := [][]uint8{{px.Crab[3], px.Crab[4], px.Pink[3]}, {px.Sea[3], px.Sea[4], px.Mint[2]}, {px.Indigo[1], px.Indigo[2], px.Purple[4]}}[bar%3]
	for i := 0; i < w; i += 2 {
		for j := 0; j < 18; j += 2 {
			t := i * (len(a) - 1) * 16 / w
			k := (t + px.Bayer[j/2&3<<2|i/2&3]) / 16
			g.C.Rect(x+i, y+j, 2, 2, a[min(k, len(a)-1)])
		}
	}
	g.C.Rect(x, y+18, w, 2, cEdge)
	px.Text12.Text(g.C, x+10, y+2, title, px.Grey[7], -1)
}

func (g *Game) text(x, y int, s string) { px.Text12.Text(g.C, x, y, s, cInk, -1) }
func (g *Game) dim(x, y int, s string)  { px.Text12.Text(g.C, x, y, s, cDim, -1) }

// para writes a text in lines of at most w pixels and gives the y below it.
func (g *Game) para(x, y, w int, s string, col uint8) int {
	for _, l := range px.Text12.Wrap(s, w) {
		px.Text12.Text(g.C, x, y, l, col, -1)
		y += 16
	}
	return y
}

// sprite draws a picture twice as large, its anchor at (x, y).
func (g *Game) sprite(name string, x, y int, o px.Opt) {
	if !px.Has(name) {
		return
	}
	g.pic(px.Get(name).At(g.T), x, y, 2, o)
}

func (g *Game) pic(p *px.Pic, x, y, n int, o px.Opt) {
	o.W, o.H = p.W*n, p.H*n
	g.C.Draw(p, x, y, o)
}

// icon draws a thing in the middle of a square of 28 pixels.
func (g *Game) icon(id string, x, y int, o px.Opt) { g.fit(id, x, y, 28, 28, 2, o) }

// fit draws a thing in the middle of a box, as large as it allows, at most most times.
func (g *Game) fit(id string, x, y, w, h, most int, o px.Opt) {
	p, m := picOf(id)
	if p == nil {
		return
	}
	n := most
	for n > 1 && (p.W*n > w+4 || p.H*n > h+4) {
		n--
	}
	if n > 1 || p.W <= w+4 && p.H <= h+4 {
		g.iconAt(id, x+w/2, y+h/2, n, o)
		return
	}
	if m != nil && o.Map == nil { // too large even so
		o.Map = m
	}
	k := 2 + max(p.W/2/(w+4), p.H/2/(h+4))
	o.W, o.H = p.W/k, p.H/k
	q := *p
	q.AX, q.AY = 0, 0
	g.C.Draw(&q, x+w/2-o.W/2, y+h/2-o.H/2, o)
}

func (g *Game) iconAt(id string, x, y, n int, o px.Opt) {
	p, m := picOf(id)
	if p == nil {
		return
	}
	if m != nil && o.Map == nil {
		o.Map = m
	}
	o.W, o.H = p.W*n, p.H*n
	q := *p
	q.AX, q.AY = 0, 0
	g.C.Draw(&q, x-p.W*n/2, y-p.H*n/2, o)
}

// pointer is the arrow of the mouse; it turns to gold over something that can be used.
func (g *Game) pointer(x, y int, gold, down bool) {
	fill := px.Wood[8]
	if gold {
		fill = px.Gold[4]
	}
	if down {
		x, y = x+1, y+1
	}
	for j, r := range arrow {
		for i, ch := range r {
			switch ch {
			case 'k':
				g.C.Rect(x+i*2, y+j*2, 2, 2, px.Ink[1])
			case 'w':
				g.C.Rect(x+i*2, y+j*2, 2, 2, fill)
			}
		}
	}
}

var arrow = strings.Fields("k...... kk..... kwk.... kwwk... kwwwk.. kwwwwk. kwwkkkk kwk.... kk.....")

// ---- keys

// The names of the keys on the keyboard and on a gamepad.
var keyNames = map[Btn]string{KA: "E", KB: "X", KMenu: "Esc", KBag: "Tab", KTool: "F", KMap: "M", KPrev: "Q", KNext: "R", KZ: "Z", KC: "C", KPeek: "H", KWatch: "V"}
var padNames = map[Btn]string{KA: "A", KB: "B", KMenu: "Start", KBag: "Y", KTool: "X", KMap: "Back", KPrev: "LB", KNext: "RB", KZ: "LT", KC: "RT", KPeek: "LS", KWatch: "RS"}

func (g *Game) keyName(k Btn) string {
	if g.In.Pad {
		return padNames[k]
	}
	return keyNames[k]
}

func capWidth(s string) int { return max(16, px.Text10.Width(s)+8) }

// keyCap draws a key, 16 pixels high, and gives its width; down: it is being pressed.
func (g *Game) keyCap(x, y int, s string, down bool) int {
	c, w, h := g.C, capWidth(s), 16
	if down {
		y, h = y+2, 14
	}
	c.Rect(x+1, y, w-2, h, cEdge)
	c.Rect(x, y+1, w, h-2, cEdge)
	c.Rect(x+1, y+1, w-2, h-2, cPaper)
	if !down {
		c.Rect(x+1, y+h-3, w-2, 2, px.Wood[5])
	}
	px.Text10.Center(c, x, y+1, w+1, s, cInk)
	return w
}

// Key draws a key that can be clicked as well. It tells whether one of the two happened.
func (u *UI) Key(k Btn, x, y int) bool {
	g := u.g
	s := g.keyName(k)
	over := u.on && g.In.in(x-2, y-2, capWidth(s)+4, 20)
	u.point = u.point || over
	g.keyCap(x, y, s, u.on && g.In.Is(k) || over && g.In.MHeld&1 != 0)
	return u.on && u.field == "" && (g.In.Press(k) || over && g.In.MHit&1 != 0)
}

// ---- widgets

// Button draws a button. It goes down while it is pressed.
func (u *UI) Button(id string, x, y, w, h int, label string) bool {
	hot, hit := u.Area(id, x, y, w, h)
	u.own()
	c, d := u.c, 0
	fill, edge, low, ink := px.Wood[7], px.Wood[3], px.Wood[6], cInk
	if hot {
		fill, edge, low, ink = px.Crab[3], px.Crab[0], px.Crab[2], px.Grey[7]
		if u.down() {
			d = 2
		}
	}
	c.Rect(x+2, y+d, w-4, h-d, edge)
	c.Rect(x, y+d+2, w, h-d-4, edge)
	c.Rect(x+2, y+d+2, w-4, h-d-4, fill)
	if d == 0 {
		c.Rect(x+2, y+h-4, w-4, 2, low)
	}
	px.Text12.Center(c, x, y+(h-15+d)/2, w, label, ink)
	if hit {
		u.g.Sound("ok")
	}
	return hit
}

// Row is a line of a list.
func (u *UI) Row(id string, x, y, w, h int, label, right string, dim bool) (hot, hit bool) {
	hot, hit = u.Area(id, x, y, w, h)
	u.own()
	ink := cInk
	if dim {
		ink = cDim
	}
	u.choose(hot, x, y, w, h)
	px.Text12.Text(u.c, x+6+b2i(hot)*2, y+(h-14)/2, label, ink, -1)
	if right != "" {
		px.Text12.Right(u.c, x+w-6, y+(h-14)/2, right, ink)
	}
	if hit {
		u.g.Sound("ok")
	}
	return
}

// Line is a line of a list that is painted by whoever asks for it; this is its background. on: it is the one that is being looked at.
// choose is how a chosen line looks everywhere: a darker sheet with an orange mark at its left. The text on it keeps its colour.
func (u *UI) choose(hot bool, x, y, w, h int) {
	if hot {
		u.g.block(x, y, w, h, px.Wood[6], 1)
		u.c.Rect(x, y+4, 2, h-8, px.Crab[3])
	}
}

func (u *UI) Line(id string, x, y, w, h int, on bool) (hot, hit bool) {
	hot, hit = u.Area(id, x, y, w, h)
	u.own()
	switch {
	case hot:
		u.g.block(x, y, w, h, px.Wood[6], 1)
	case on:
		u.g.block(x, y, w, h, px.Wood[7], 1)
	}
	if hot || on {
		u.c.Rect(x, y+4, 2, h-8, px.Crab[3])
	}
	return
}

// Slot is a square with a thing in it.
func (u *UI) Slot(id string, x, y int, thing string, n int, on bool) (hot, hit bool) {
	hot, hit = u.Area(id, x, y, 32, 32)
	c := u.c
	edge, fill := px.Wood[5], px.Wood[7]
	if on {
		edge, fill = px.Crab[3], px.Gold[5]
	}
	c.Rect(x+2, y, 28, 32, edge)
	c.Rect(x, y+2, 32, 28, edge)
	c.Rect(x+2, y+2, 28, 28, fill)
	if thing != "" {
		dy := 0
		if hot {
			dy = -px.Sin(u.g.T*5) >> 13
		}
		u.g.icon(thing, x+2, y+2+min(0, dy), px.Opt{})
		if n > 1 {
			s := num(n)
			px.Text10.Outlined(c, x+30-px.Text10.Width(s), y+19, s, px.Grey[7], cEdge)
		}
	}
	return
}

// Toggle is a switch.
func (u *UI) Toggle(id string, x, y, w int, label string, v *bool) bool {
	hot, hit := u.Row(id, x, y, w, 20, label, "", false)
	bx := x + w - 38
	fill, knob := px.Wood[7], bx+2
	if *v {
		fill, knob = px.Mint[2], bx+18
	}
	u.g.block(bx, y+3, 32, 14, cEdge, 1)
	u.c.Rect(bx+2, y+5, 28, 10, fill)
	u.c.Rect(knob-2, y+5, 14, 10, cEdge)
	if hot && u.down() {
		knob += 1 - 2*b2i(*v)
	}
	u.c.Rect(knob, y+5, 10, 10, px.Grey[7])
	if hit {
		*v = !*v
	}
	return hit
}

// Slider changes a number from 0 to top.
func (u *UI) Slider(id string, x, y, w int, label string, v *int, top int) bool {
	hot, _ := u.Area(id, x, y, w, 20)
	u.own()
	u.choose(hot, x, y, w, 20)
	px.Text12.Text(u.c, x+6+b2i(hot)*2, y+3, label, cInk, -1)
	bx, bw := x+w-118, 100
	u.c.Rect(bx, y+8, bw, 4, cEdge)
	u.c.Rect(bx, y+8, bw**v/top, 4, px.Gold[4])
	k := bx + bw**v/top
	u.c.Rect(k-4, y+4, 8, 12, cEdge)
	u.c.Rect(k-2, y+6, 4, 8, px.Grey[7])
	in, old := u.g.In, *v
	if u.on {
		if in.MHit&1 != 0 && in.in(bx-6, y, bw+12, 20) {
			u.grab = u.key + id
		}
		if in.MHeld&1 == 0 {
			if u.grab == u.key+id {
				u.grab = ""
			}
		} else if u.grab == u.key+id {
			*v = clamp((in.MX-bx)*top*2/bw+1, 0, top*2) / 2
		}
		if hot && !u.mouse {
			if in.Rep(KLeft) {
				*v, u.still = max(0, *v-1), true
			}
			if in.Rep(KRight) {
				*v, u.still = min(top, *v+1), true
			}
			if in.Press(KA) {
				*v = (*v + max(1, top/5)) % (top + max(1, top/5))
				*v = min(*v, top)
			}
		}
	}
	return *v != old
}

// Choice goes through a row of names.
func (u *UI) Choice(id string, x, y, w int, label string, v *int, names []string) bool {
	hot, hit := u.Row(id, x, y, w, 20, label, "", false)
	ink := cInk
	if hot {
		ink = px.Crab[1]
	}
	s := names[clamp(*v, 0, len(names)-1)]
	sw := 104
	px.Text12.Center(u.c, x+w-sw-14, y+3, sw, s, cInk)
	for i := range 3 {
		u.c.Rect(x+w-sw-22+i*2, y+9-i*2, 2, 2+i*4, ink)
		u.c.Rect(x+w-10-i*2, y+9-i*2, 2, 2+i*4, ink)
	}
	if hit {
		if u.mouse && u.g.In.MX < x+w-sw/2-14 {
			*v = (*v + len(names) - 1) % len(names)
		} else {
			*v = (*v + 1) % len(names)
		}
		return true
	}
	if hot && u.on && !u.mouse {
		if u.g.In.Rep(KLeft) {
			*v, u.still = (*v+len(names)-1)%len(names), true
			u.g.Sound("tick")
			return true
		}
		if u.g.In.Rep(KRight) {
			*v, u.still = (*v+1)%len(names), true
			u.g.Sound("tick")
			return true
		}
	}
	return false
}

// Arrow is a small button that points to the left (-1) or to the right (1).
func (u *UI) Arrow(id string, x, y, dir int) bool {
	hit := u.Button(id, x, y, 28, 20, "")
	k := cInk
	if q := u.now[len(u.now)-1]; u.on && (u.mouse && u.over == len(u.now)-1 || !u.mouse && u.focus[u.key] == q.id) {
		k = px.Grey[7]
	}
	for i := range 4 {
		u.c.Rect(x+13+dir*(3-i*2), y+9-i*2, 2, 2+i*4, k)
	}
	return hit
}

// Tabs shows names in a row above a page that is wd pixels wide, and changes v. The row is 22 pixels high; the chosen tab is one with
// the page. Z and C turn the tabs from everywhere, the arrows as soon as they are chosen.
func (u *UI) Tabs(x, y, wd int, v *int, names ...string) bool {
	c, in, old := u.c, u.g.In, *v
	c.Rect(x, y+20, wd, 2, cEdge)
	to, room, all := old, 20, 0
	for _, n := range names {
		all += px.Text12.Width(n) + 2
	}
	if keys := 44 * b2i(u.g.Set.Hints && len(names) > 1); all+len(names)*room+keys > wd { // a long row stands closer
		room = max(8, (wd-keys-all)/len(names)&^1)
	}
	for i, n := range names {
		w := px.Text12.Width(n) + room
		hot, hit := u.Area("tab"+num(i), x, y, w, 20)
		q := u.own()
		q.row, q.sel = 1, i == old
		fill, ink, d, low := px.Wood[6], cDim, 2, 20
		switch {
		case i == old && hot && !u.mouse:
			fill, ink, d, low = cPaper, px.Crab[2], 0, 22
		case i == old:
			fill, ink, d, low = cPaper, cInk, 0, 22
		case hot:
			fill, ink, d = px.Wood[7], cInk, 0
		}
		c.Rect(x+2, y+d, w-4, low-d, cEdge)
		c.Rect(x, y+d+2, w, low-d-2, cEdge)
		c.Rect(x+2, y+d+2, w-4, low-d-2, fill)
		if fill == cPaper {
			c.Rect(x+2, y+2, w-4, 2+2*b2i(hot && !u.mouse), px.Crab[3])
		}
		px.Text12.Center(c, x, y+4+d/2, w, n, ink)
		if hit || hot && !u.mouse {
			to = i
		}
		x += w + 2
	}
	d := 0
	if u.on && u.field == "" {
		d = b2i(in.Press(KC)) - b2i(in.Press(KZ))
	}
	if u.g.Set.Hints && len(names) > 1 {
		if x += 6; u.Key(KZ, x, y+1) {
			d = -1
		}
		if x += capWidth(u.g.keyName(KZ)) + 2; u.Key(KC, x, y+1) {
			d = 1
		}
	}
	if d != 0 {
		to = mod(old+d, len(names))
		if _, ok := after(u.focus[u.key], "tab"); ok {
			u.focus[u.key] = "tab" + num(to)
		}
	}
	if to == old {
		return false
	}
	*v = to
	u.g.Sound("tab")
	return true
}

// Field takes a line of text.
func (u *UI) Field(id string, x, y, w int, v *string, most int) {
	hot, hit := u.Area(id, x, y, w, 22)
	u.own()
	c, in := u.c, u.g.In
	edge := px.Wood[4]
	if u.field == id {
		edge = px.Crab[3]
	} else if hot {
		edge = px.Crab[4]
	}
	c.Rect(x, y, w, 22, edge)
	c.Rect(x+2, y+2, w-4, 18, px.Grey[7])
	end := px.Text12.Text(c, x+8, y+5, *v, cInk, -1)
	if u.field == id {
		if u.g.T/24%2 == 0 {
			c.Rect(end+1, y+5, 1, 13, cInk)
		}
		if u.on {
			r := []rune(*v)
			for _, q := range in.Text {
				if len(r) < most && q >= ' ' && q != '{' && q != '}' {
					r = append(r, q)
				}
			}
			if in.Rep(KErase) && len(r) > 0 {
				r = r[:len(r)-1]
			}
			*v = string(r)
			if in.Press(KEnter) || in.MHit != 0 && !in.in(x, y, w, 22) {
				u.field = ""
			}
		}
	} else if hit {
		u.field = id
		u.g.Sound("ok")
	}
}

// Tip shows a note at the end of the tick.
func (u *UI) Tip(s string, x, y int) { u.tip, u.tipX, u.tipY = s, x, y }

func (u *UI) drawTip() {
	l := px.Text12.Wrap(u.tip, 210)
	w := 0
	for _, s := range l {
		w = max(w, px.Text12.Width(s))
	}
	w, h := w+16, len(l)*16+10
	x, y := clamp(u.tipX, 4, W-w-6), u.tipY
	if y+h > H-6 {
		y = u.tipY - h - 40
	}
	y = max(4, y)
	u.g.box(x, y, w, h, px.Ink[2])
	for i, s := range l {
		px.Text12.Text(u.c, x+8, y+5+i*16, s, px.Wood[8], -1)
	}
}

func num(n int) string {
	if n < 0 {
		return "-" + num(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return num(n/10) + string(rune('0'+n%10))
}
