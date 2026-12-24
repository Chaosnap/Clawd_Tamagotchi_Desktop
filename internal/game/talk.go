package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Talk is what is being said at the moment: a box at the bottom of the window with the picture of whoever speaks. When nobody steers,
// the same words float over the head for a while instead.
type Talk struct {
	who   string // a neighbour, "hero", or "": a voice without a face
	lines []string
	shown int // letters that can be read
	total int
	t     int
	up    int // how far the box has come in, 0..12
	opts  []choice
	at    int
	done  bool
	fresh bool // the options appear after the text
}

type choice struct{ icon, text string }

const talkWide = 462

func (t *Talk) set(text string) {
	t.lines = px.Text12.Wrap(text, talkWide)
	t.total = 0
	for _, l := range t.lines {
		t.total += len([]rune(l))
	}
}

func (w *World) actorOf(who string) *Actor {
	if who == "hero" {
		return &w.hero.Actor
	}
	if f := w.folkOf(who); f != nil && f.Place == w.here {
		return &f.Actor
	}
	return nil
}

// Say lets somebody speak and waits until it has been read.
func (s *S) Say(who string, t Tx) { s.say(who, t.String()) }

func (s *S) say(who, text string) { s.talk(who, text, nil) }

func (s *S) talk(who, text string, opts []choice) int {
	w := s.W
	text = strings.ReplaceAll(text, "@", w.Name)
	if !w.steered() || s.A != &w.hero.Actor {
		a := w.actorOf(who)
		if a == nil {
			a = &w.hero.Actor
		}
		n := 80 + 6*len([]rune(text))
		if english {
			n = 80 + 3*len(text)
		}
		a.bubble, a.bubbleT = text, n
		s.Wait(n + 10)
		return 0
	}
	for i := range opts {
		opts[i].text = strings.ReplaceAll(opts[i].text, "@", w.Name)
	}
	t := &Talk{who: who, opts: opts}
	t.set(text)
	if o := w.talk; o != nil {
		t.up = o.up
	}
	w.talk = t
	for !t.done {
		s.Wait(1)
	}
	return t.at
}

// Ask gives the number of the answer that was chosen; the last one is taken when the player goes back.
func (s *S) Ask(who, text string, opts ...string) int {
	l := make([]choice, len(opts))
	for i, o := range opts {
		l[i].text = o
	}
	return s.talk(who, text, l)
}

// Hush puts the box away.
func (s *S) Hush() { s.W.talk = nil }

// runTalk draws the box and takes the input for it.
func (w *World) runTalk(g *Game, on bool) {
	t, in, c := w.talk, g.In, g.C
	if on {
		t.t++
		if t.up < 12 {
			t.up++
		}
		if t.up == 12 && t.shown < t.total && (t.t%2 == 0 || english) {
			t.shown++
			if t.shown%3 == 1 {
				g.Snd.Play("voice_"+t.voice(), 70, 0)
			}
		}
	}
	h := 96
	y := H - 14 - h + (12-t.up)*(12-t.up)
	x := 24
	name := ""
	d := folkByID(t.who)
	bar := px.Crab
	switch {
	case d != nil:
		name = d.Name.String()
	case t.who == "hero":
		name = w.Name
	}
	g.Panel(x, y, W-2*x, h)
	tx := x + 18
	if name != "" {
		g.portrait(w, t, d, x+8, y+8)
		tx = x + 110
		n := px.Text12.Width(name) + 20
		c.Rect(tx-6, y-10, n, 20, cEdge)
		c.Rect(tx-4, y-8, n-4, 16, bar[3])
		px.Text12.Text(c, tx+4, y-7, name, px.Grey[7], -1)
	}
	left := t.shown
	for i, l := range t.lines {
		n := len([]rune(l))
		if left <= 0 {
			break
		}
		px.Text12.Text(c, tx, y+18+i*18, l, cInk, min(left, n))
		left -= n
	}
	full := t.shown >= t.total
	if full && len(t.opts) == 0 && t.t/16%2 == 0 {
		for i := range 3 { // go on
			c.Rect(W-x-24+i*2, y+h-16+i*2, 10-i*4, 2, px.Crab[3])
		}
	}
	if full && len(t.opts) > 0 {
		wide, pics := 120, false
		for _, o := range t.opts {
			pics = pics || o.icon != ""
		}
		for _, o := range t.opts {
			wide = max(wide, px.Text12.Width(o.text)+34+26*b2i(pics))
		}
		oh := len(t.opts)*22 + 12
		ox, oy := W-x-wide, y-oh-8
		u := &g.ui
		if !t.fresh {
			t.fresh = true
			u.focus["talk"] = "0"
		}
		u.begin("talk", on)
		g.Panel(ox, oy, wide, oh)
		for i, o := range t.opts {
			label := o.text
			if pics {
				label = "    " + label
			}
			_, hit := u.Row(num(i), ox+6, oy+6+i*22, wide-12, 22, label, "", false)
			if o.icon != "" {
				g.iconAt(o.icon, ox+20, oy+17+i*22, 1, px.Opt{})
			}
			if hit {
				t.at, t.done = i, true
			}
		}
		u.end()
		if on && in.Press(KB) {
			t.at, t.done = len(t.opts)-1, true
			g.Sound("ok")
		}
		return
	}
	if on && (in.Press(KA) || in.Press(KEnter) || in.Press(KB) || in.MHit&1 != 0) {
		if !full {
			t.shown = t.total
		} else {
			t.done = true
			g.Sound("tick")
		}
	}
}

func (t *Talk) voice() string {
	if t.who == "" {
		return "hero"
	}
	return t.who
}

// portrait shows the speaker large, in a frame with a coloured background.
func (g *Game) portrait(w *World, t *Talk, d *folkDef, x, y int) {
	c := g.C
	g.box(x, y, 84, 80, px.Wood[5])
	back := [2]uint8{px.Sea[4], px.Sea[5]}
	if d != nil {
		k := d.Col()
		back = [2]uint8{px.Darker[k], k}
		if d.ID == "null" || d.ID == "hoot" {
			back = [2]uint8{px.Indigo[1], px.Indigo[2]}
		}
	}
	for j := 0; j < 76; j += 2 {
		for i := 0; i < 80; i += 2 {
			k := back[0]
			if (j*16/76 + px.Bayer[j/2&3<<2|i/2&3]) > 15 {
				k = back[1]
			}
			c.Rect(x+2+i, y+2+j, 2, 2, k)
		}
	}
	defer c.Clip(x+2, y+2, 80, 76)()
	talking := t.shown < t.total
	bob := 0
	if talking && t.t/6&1 == 0 {
		bob = -2
	}
	if d == nil {
		p := Pose{Side: 1}
		if talking {
			p.Mouth = []string{"", "o"}[t.t/8&1]
		}
		if t.t%170 < 7 {
			p.Eyes = "blink"
		}
		pic := g.faceDoll().Draw(&p, &w.Wear, g.T)
		c.Draw(pic, x+42, y+74+bob, px.Opt{W: pic.W * 3, H: pic.H * 3})
		return
	}
	s := px.Get(d.Sprite)
	k := 0
	if t.t%170 < 7 && len(s.F) > 1 {
		k = 1
	}
	f := s.F[k]
	n := 4
	if f.W > 22 || f.H > 20 {
		n = 3
	}
	if f.W < 12 {
		n = 5
	}
	z := 0
	if d.Hover > 0 {
		z = 8 + px.Sin(g.T*2)*4>>14
	}
	q := *f
	q.AX, q.AY = f.W/2, f.H
	c.Draw(&q, x+42, y+76+bob-z, px.Opt{W: f.W * n, H: f.H * n})
}

// faceDoll is a doll for the interface, so that the one in the world is not disturbed.
func (g *Game) faceDoll() *Doll {
	if g.doll == nil {
		g.doll = NewDoll()
	}
	return g.doll
}

// ---- words in the picture

// overlay writes what floats over the world: words, names, the mark over the thing that can be used.
func (w *World) overlay(g *Game, busy bool) {
	v := g.view
	at := func(x, y int) (int, int) { return v.SX(x) * 2, v.SY(y) * 2 }
	z := v.Zoom / 16
	if n := w.near; n != nil && w.steered() && !busy && w.talk == nil && !w.hero.busy() {
		x, y := at(n.x0, n.y0)
		if n.plot != nil && g.Set.Hud != hudNone {
			w.markBeds(g, n.plot)
		}
		if n.hint != "" && g.Set.Hints && g.Set.Hud != hudNone && w.hero.bubbleT == 0 {
			key := g.keyName(KA)
			g.prompt(x, w.aside(g, x, y, capWidth(key)+px.Text12.Width(n.hint)+14), key, n.hint)
		} else {
			g.mark(x, (y+px.Sin(w.T*5)*3>>14)&^1)
		}
	} else {
		w.hintUp = 0
	}
	if g.Set.Names && w.steered() && w.talk == nil {
		w.names(g)
	}
	say := func(a *Actor, tall int) {
		if a.bubbleT > 0 && a.Place == w.here {
			x, y := at(a.Px())
			y -= (tall + a.Z) * 2 * z
			if a.pin != nil {
				x, y = at(a.pin[0], a.pin[1]-a.pin[2])
			}
			g.bubble(x, y-10, a.bubble, a.bubbleT)
		}
	}
	for _, f := range w.folk {
		say(&f.Actor, f.def.Hover+px.Get(f.def.Sprite).F[0].H)
	}
	for _, q := range w.guests {
		say(&q.Actor, 22)
	}
	for _, a := range w.voices {
		say(a, 14)
	}
	say(&w.hero.Actor, 22)
	if h := w.hero; h.busy() && h.soft && h.moved == 0 && h.set != "" && w.steered() && w.talk == nil && !busy { // how he gets up again, for some seconds
		if h.sat++; h.sat < 240 && g.Set.Hints && g.Set.Hud != hudNone {
			g.keyHint(W/2, H-28, pick("WASD", "方向键"), pick("get up", "起来"))
		}
	} else {
		h.sat = 0
	}
	if h := w.hero; h.labelT > 0 && h.bubbleT == 0 && w.talk == nil {
		x, y := at(h.Px())
		top := 20
		if h.pic != nil {
			top = max(top, h.top)
		}
		y -= (top + h.Z) * 2 * z
		if h.pin != nil {
			x, y = at(h.pin[0], h.pin[1]-h.pin[2])
		}
		g.label(x, y-16, h.label, h.labelT)
	}
}

// names writes below those who stand close by who they are, the closest first. In a crowd nobody's name lies on another one or on
// somebody's face; that of the closest is always there.
func (w *World) names(g *Game) {
	type box struct{ x0, y0, x1, y1 int }
	type one struct {
		f       *Folk
		x, y, d int
	}
	v, z := g.view, g.view.Zoom/16
	hx, hy := w.hero.Px()
	body := func(x, y int) box { return box{v.SX(x)*2 - 20*z, v.SY(y)*2 - 40*z, v.SX(x)*2 + 20*z, v.SY(y) * 2} }
	faces, near := []box{body(hx, hy)}, []one{}
	for _, f := range w.folk {
		if f.Place != w.here {
			continue
		}
		x, y := f.Px()
		faces = append(faces, body(x, y))
		if d := dist(x-hx, y-hy); d < 60/z+20 && f.bubbleT == 0 && f.signT == 0 {
			near = append(near, one{f, x, y, d})
		}
	}
	slices.SortStableFunc(near, func(a, b one) int { return a.d - b.d })
	for i, q := range near {
		x, y, s := v.SX(q.x)*2, v.SY(q.y)*2, q.f.def.Name.String()
		wd := px.Text10.Width(s)
		b := box{x - wd/2 - 4, y + 2, x + wd/2 + 4, y + 16}
		if i > 0 && slices.ContainsFunc(faces, func(o box) bool { return b.x0 < o.x1 && o.x0 < b.x1 && b.y0 < o.y1 && o.y0 < b.y1 }) {
			continue
		}
		faces = append(faces, b)
		px.Text10.Outlined(g.C, x-wd/2, y+4, s, px.Grey[7], px.Ink[1])
	}
}

// aside gives the height for a hint that is wd wide and belongs at (x, y). If it would lie on his face, it goes up over his head.
func (w *World) aside(g *Game, x, y, wd int) int {
	v, h, top, up := g.view, w.hero, 20, 0
	if h.pic != nil {
		top = max(top, h.top)
	}
	hx, hy := h.Px()
	z := v.Zoom / 16
	hx, hy = v.SX(hx)*2, v.SY(hy-h.Z)*2
	head, bx := hy-top*2*z, clamp(x-wd/2, 4, W-wd-4)
	if bx < hx+20*z && bx+wd > hx-20*z && y-4 > head && y-26 < hy-10*z {
		up = y - head + 2
	}
	w.hintUp += clamp(up-w.hintUp, -8, 8)
	return y - w.hintUp
}

// prompt says what a key does with the thing below it.
func (g *Game) prompt(x, y int, key, text string) {
	kw, tw := capWidth(key), px.Text12.Width(text)
	wd := kw + tw + 14
	bx, by := clamp(x-wd/2, 4, W-wd-4)&^1, clamp(y-26, 4, H-26)&^1
	c, dark := g.C, px.RGB(24, 18, 40)
	c.Glaze(bx+2, by, wd-4, 22, dark, 176)
	c.Glaze(bx, by+2, 2, 18, dark, 176)
	c.Glaze(bx+wd-2, by+2, 2, 18, dark, 176)
	if x = clamp(x, bx+10, bx+wd-10) &^ 1; y > 32 {
		c.Glaze(x-4, by+22, 8, 2, dark, 176)
		c.Glaze(x-2, by+24, 4, 2, dark, 176)
	}
	g.keyCap(bx+3, by+3, key, false)
	px.Text12.Text(c, bx+kw+8, by+4, text, px.Wood[8], -1)
}

// mark is a small arrow that points down.
func (g *Game) mark(x, y int) {
	for i, r := range []string{".kkkkk.", "kCCCCCk", "kCCCCCk", ".kCCCk.", "..kCk..", "...k..."} {
		for j, ch := range r {
			switch ch {
			case 'k':
				g.C.Rect(x-7+j*2, y-14+i*2, 2, 2, px.Wood[1])
			case 'C':
				g.C.Rect(x-7+j*2, y-14+i*2, 2, 2, px.Gold[4])
			}
		}
	}
}

// bubble is a small sheet of paper with a tail over somebody's head.
func (g *Game) bubble(x, y int, s string, left int) {
	l := px.Text12.Wrap(s, 210)
	w := 0
	for _, r := range l {
		w = max(w, px.Text12.Width(r))
	}
	w, h := (w+17)&^1, len(l)*16+10
	bx := clamp(x-w/2, 4, W-w-4) &^ 1
	by := clamp(y-h, 4, H-h-4) &^ 1
	if left < 8 {
		by += 8 - left
	}
	g.box(bx, by, w, h, cPaper)
	tx := clamp(x, bx+8, bx+w-8) &^ 1
	g.C.Rect(tx-4, by+h-2, 8, 4, cEdge)
	g.C.Rect(tx-2, by+h-2, 4, 4, cPaper)
	g.C.Rect(tx-2, by+h+2, 4, 2, cEdge)
	for i, r := range l {
		px.Text12.Text(g.C, bx+8, by+5+i*16, r, cInk, -1)
	}
}
