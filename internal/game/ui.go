package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// UI draws windows and buttons and asks at the same time whether they were used. Arrows move a claw from button to button, the mouse
// points at them; every screen works with keyboard, mouse and gamepad without further ado.
type UI struct {
	g     *Game
	c     *px.Canvas
	on    bool   // the screen on top takes the input
	key   string // name of the screen
	focus map[string]string
	now   []widget
	last  map[string][]widget
	mouse bool
	claw  [4]int // where the claw is, moving to where it belongs
	tip   string
	tipX  int
	tipY  int
	grab  string // the slider that the mouse holds
	field string
	still bool // a list has moved the claw already
}

type widget struct {
	id         string
	x, y, w, h int
}

// Colours of the windows.
var (
	cPaper, cInk, cEdge, cDim, cSoft, cLine uint8
)

func init() {
	cPaper, cInk, cEdge, cDim, cSoft, cLine = px.Wood[8], px.Ink[1], px.Wood[1], px.Wood[3], px.Wood[7], px.Wood[6]
}

func (u *UI) begin(key string, on bool) {
	u.on, u.key, u.now, u.tip, u.still = on, key, nil, "", false
}

func (u *UI) end() {
	in := u.g.In
	if u.last == nil {
		u.last = map[string][]widget{}
	}
	u.last[u.key] = u.now
	if !u.on || len(u.now) == 0 {
		return
	}
	at := -1
	for i, w := range u.now {
		if w.id == u.focus[u.key] {
			at = i
		}
	}
	if at < 0 {
		at = 0
		u.focus[u.key] = u.now[0].id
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
			u.focus[u.key] = u.now[best].id
			u.g.Sound("tick")
		}
	}
	for _, w := range u.now {
		if w.id == u.focus[u.key] && !u.mouse && !strings.HasPrefix(w.id, "tab") {
			u.hand(w)
		}
	}
	if u.tip != "" {
		u.drawTip()
	}
}

// hand draws the claw that points at the focused widget.
func (u *UI) hand(w widget) {
	x, y := w.x-9, w.y+w.h/2
	if u.claw[2] != 1 {
		u.claw = [4]int{x, y, 1, 0}
	}
	u.claw[0] += (x-u.claw[0])/2 + sgn((x-u.claw[0])%2)
	u.claw[1] += (y-u.claw[1])/2 + sgn((y-u.claw[1])%2)
	u.g.pointer(u.claw[0]+px.Sin(u.g.T*4)*2>>14, u.claw[1], false)
}

// Area is the root of all widgets: is it the chosen one, and was it used?
func (u *UI) Area(id string, x, y, w, h int) (hot, hit bool) {
	u.now = append(u.now, widget{id, x, y, w, h})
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
		}
		if u.focus[u.key] == id || in.MHit != 0 {
			u.focus[u.key] = id
			return true, in.MHit&1 != 0
		}
	}
	if u.focus[u.key] == id && !u.mouse {
		return true, in.Press(KA) && u.field == ""
	}
	return
}

// Focus puts the claw on a widget.
func (u *UI) Focus(id string) { u.focus[u.key] = id }

// Focused gives the widget with the claw.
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
	a := [][]uint8{{px.Crab[3], px.Crab[4], px.Pink[3]}, {px.Sea[3], px.Sea[4], px.Mint[2]}, {px.Indigo[1], px.Indigo[2], px.Purple[4]}}[bar%3]
	for i := 0; i < w-4; i += 2 {
		for j := 0; j < 18; j += 2 {
			t := i * (len(a) - 1) * 16 / (w - 4)
			k := (t + px.Bayer[j/2&3<<2|i/2&3]) / 16
			g.C.Rect(x+2+i, y+2+j, 2, 2, a[min(k, len(a)-1)])
		}
	}
	g.C.Rect(x+2, y+20, w-4, 2, cEdge)
	px.Text12.Text(g.C, x+10, y+4, title, px.Grey[7], -1)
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

// pointer is the claw.
func (g *Game) pointer(x, y int, shut bool) {
	art := claw
	if shut {
		art = clawShut
	}
	for j, r := range art {
		for i, ch := range r {
			switch ch {
			case 'k':
				g.C.Rect(x-14+i*2, y-8+j*2, 2, 2, px.Wood[1])
			case 'C':
				g.C.Rect(x-14+i*2, y-8+j*2, 2, 2, px.Crab[3])
			case 'H':
				g.C.Rect(x-14+i*2, y-8+j*2, 2, 2, px.Crab[2])
			}
		}
	}
}

var claw = strings.Fields("....kkk. ...kCCCk kkkCCk.. CCCCCk.. HHHCCk.. kkkCCCkk ...kCCCk ....kkk.")
var clawShut = strings.Fields("........ ....kkk. kkkkCCCk CCCCCkkk HHHCCCCk kkkkkkk. ........ ........")

// ---- widgets

// Button draws a button.
func (u *UI) Button(id string, x, y, w, h int, label string) bool {
	hot, hit := u.Area(id, x, y, w, h)
	c := u.c
	fill, edge, ink := px.Wood[7], px.Wood[3], cInk
	if hot {
		fill, edge, ink = px.Crab[3], px.Crab[1], px.Grey[7]
	}
	c.Rect(x+2, y, w-4, h, edge)
	c.Rect(x, y+2, w, h-4, edge)
	c.Rect(x+2, y+2, w-4, h-4, fill)
	if hot {
		c.Rect(x+2, y+h-4, w-4, 2, px.Crab[2])
	} else {
		c.Rect(x+2, y+h-4, w-4, 2, px.Wood[6])
	}
	px.Text12.Center(c, x, y+(h-14)/2, w, label, ink)
	if hit {
		u.g.Sound("ok")
	}
	return hit
}

// Row is a line of a list.
func (u *UI) Row(id string, x, y, w, h int, label, right string, dim bool) (hot, hit bool) {
	hot, hit = u.Area(id, x, y, w, h)
	ink := cInk
	if dim {
		ink = px.Wood[4]
	}
	if hot {
		u.c.Rect(x, y, w, h, px.Crab[3])
		ink = px.Grey[7]
	}
	px.Text12.Text(u.c, x+6, y+(h-14)/2, label, ink, -1)
	if right != "" {
		px.Text12.Right(u.c, x+w-6, y+(h-14)/2, right, ink)
	}
	if hit {
		u.g.Sound("ok")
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
	if hot {
		edge = px.Crab[2]
		fill = px.Wood[6]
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
	bx := x + w - 34
	fill, knob := px.Wood[4], bx+2
	if *v {
		fill, knob = px.Mint[2], bx+16
	}
	u.c.Rect(bx, y+3, 30, 14, cEdge)
	u.c.Rect(bx+2, y+5, 26, 10, fill)
	u.c.Rect(knob, y+5, 12, 10, px.Grey[7])
	_ = hot
	if hit {
		*v = !*v
	}
	return hit
}

// Slider changes a number from 0 to top.
func (u *UI) Slider(id string, x, y, w int, label string, v *int, top int) bool {
	hot, _ := u.Area(id, x, y, w, 20)
	ink := cInk
	if hot {
		u.c.Rect(x, y, w, 20, px.Crab[3])
		ink = px.Grey[7]
	}
	px.Text12.Text(u.c, x+6, y+3, label, ink, -1)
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
		ink = px.Grey[7]
	}
	s := names[clamp(*v, 0, len(names)-1)]
	sw := 104
	px.Text12.Center(u.c, x+w-sw-14, y+3, sw, s, ink)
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
	if u.focus[u.key] == id && u.on {
		k = px.Grey[7]
	}
	for i := range 4 {
		u.c.Rect(x+13+dir*(3-i*2), y+9-i*2, 2, 2+i*4, k)
	}
	return hit
}

// Tabs shows names in a row and changes v.
func (u *UI) Tabs(x, y int, v *int, names ...string) bool {
	old := *v
	for i, n := range names {
		w := px.Text12.Width(n) + 18
		hot, hit := u.Area("tab"+num(i), x, y, w, 20)
		fill, ink := px.Wood[6], cDim
		if i == *v {
			fill, ink = cPaper, cInk
		}
		if hot {
			fill, ink = px.Crab[3], px.Grey[7]
		}
		u.c.Rect(x+2, y, w-4, 20, cEdge)
		u.c.Rect(x, y+2, w, 18, cEdge)
		u.c.Rect(x+2, y+2, w-4, 18, fill)
		px.Text12.Center(u.c, x, y+4, w, n, ink)
		if hit {
			*v = i
		}
		x += w - 2
	}
	if u.on && u.field == "" {
		if u.g.In.Press(KPrev) {
			*v = (*v + len(names) - 1) % len(names)
		}
		if u.g.In.Press(KNext) {
			*v = (*v + 1) % len(names)
		}
	}
	if *v != old {
		u.g.Sound("tab")
		return true
	}
	return false
}

// Field takes a line of text.
func (u *UI) Field(id string, x, y, w int, v *string, most int) {
	hot, hit := u.Area(id, x, y, w, 22)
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

// Tip shows a note beside the mouse or the claw at the end of the tick.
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
