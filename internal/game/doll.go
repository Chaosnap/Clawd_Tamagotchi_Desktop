package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Clawd is put together from flat parts by a Pose, so every action works with every outfit. All lengths are pixels of the world (two
// screen pixels), (0, 0) is the ground between his feet. Standing still he is 24 x 16 and one colour: body x -8..7, y -16..-5; arms
// 4 x 4 beside it at y -12..-9; four legs of 2 x 4; eyes 2 x 2. No outline, no highlight, and a mouth only in rare moments.
// Seen from the side the far columns are one shade darker. When he leans, whole columns move by a pixel.

// Leg: how far the foot is moved to the side and lifted.
type Leg struct{ X, Up int }

// Arm: where the hand is, counted from hanging at the side; for the left arm mirrored. In front of the body or behind it.
type Arm struct {
	X, Y  int
	Front bool
}

// Pose is how the figure stands at a moment.
type Pose struct {
	X, Y          int // everything, y < 0: off the ground; the caller adds it
	BX, BY        int // the body against the feet, BY > 0: lower
	W, H          int // added to the size of the body
	Tilt          int // so many steps of a pixel from one side to the other; > 0: he leans to the right
	Turn          int // everything turned, 256 is once round
	Side          int // -3..3: the whole figure looks to the left or right
	FX, FY        int // the face on the body
	L             [4]Leg
	RH, LH        Arm
	Eyes          string // of the eyes sheet; "left/right" for two different ones
	Mouth, Sign   string
	Tool          string // sprite in the right hand; with a leading "-" in the left one
	TX, TY, TTurn int
	Back          bool // seen from behind
	Low           int  // rows at the bottom that are hidden (in water, in bed)
}

var legX = [4]int{-8, -4, 2, 6}
var legSide = [4]int{-7, -3, 1, 5}

// eased mixes two poses, t of n.
func eased(a, b *Pose, t, n int) Pose {
	if t >= n {
		return *b
	}
	p := *b
	m := func(x, y int) int { return x + (y-x)*t/n }
	p.X, p.Y, p.BX, p.BY, p.W, p.H = m(a.X, b.X), m(a.Y, b.Y), m(a.BX, b.BX), m(a.BY, b.BY), m(a.W, b.W), m(a.H, b.H)
	p.Tilt, p.Turn, p.FX, p.FY, p.Low = m(a.Tilt, b.Tilt), m(a.Turn, b.Turn), m(a.FX, b.FX), m(a.FY, b.FY), m(a.Low, b.Low)
	for i := range p.L {
		p.L[i] = Leg{m(a.L[i].X, b.L[i].X), m(a.L[i].Up, b.L[i].Up)}
	}
	p.RH.X, p.RH.Y, p.LH.X, p.LH.Y = m(a.RH.X, b.RH.X), m(a.RH.Y, b.RH.Y), m(a.LH.X, b.LH.X), m(a.LH.Y, b.LH.Y)
	p.TX, p.TY, p.TTurn = m(a.TX, b.TX), m(a.TY, b.TY), m(a.TTurn, b.TTurn)
	return p
}

// Doll draws the figure into a picture of its own.
type Doll struct {
	pic, body, over, behind *px.Pic
}

const dollW, dollH, dollX, dollY = 112, 96, 56, 68

// NewDoll makes the canvases.
func NewDoll() *Doll {
	n := func() *px.Pic { return px.NewPic(dollW, dollH, dollX, dollY) }
	return &Doll{n(), n(), n(), n()}
}

type suitShape struct {
	main uint8 // commonest colour
	full int   // covers the head, too; 1: takes the place of the body
	wide int   // how far it reaches over the side of the body at the height of the arms
}

var suitShapes = map[string]*suitShape{}

func shapeOf(suit string) *suitShape {
	if s := suitShapes[suit]; s != nil {
		return s
	}
	s := &suitShape{}
	if suit != "" {
		q := px.Get("s_" + suit)
		f := q.F[0]
		var n [256]int
		for y := range f.H {
			for x := range f.W {
				if v := f.Get(x, y); v != 0 {
					n[v]++
					if gy := y - f.AY; gy >= 4 && gy <= 6 {
						s.wide = max(s.wide, x-f.AX-7)
					}
				}
			}
		}
		for i, k := range n {
			if k > n[s.main] {
				s.main = uint8(i)
			}
		}
		s.full = q.Whole
	}
	suitShapes[suit] = s
	return s
}

func ramped(r []uint8, i int) uint8 { return r[min(max(i, 0), len(r)-1)] }

// pattern gives the colour of a pixel of the skin; k is its shade in the ramp.
func pattern(kind string, r []uint8, k, x, y, t int) uint8 {
	h := func(a, b, c int) int { return hash3(a, b, c) & 1023 }
	switch kind {
	case "spots":
		cx, cy := (x+40)/5, (y+40)/5
		if u, v := (x+40)%5, (y+40)%5; h(cx, cy, 1) < 660 && u >= h(cx, cy, 2)%3 && u < h(cx, cy, 2)%3+2+h(cx, cy, 4)%2 && v >= h(cx, cy, 3)%3 && v < h(cx, cy, 3)%3+2 {
			return px.Ink[2]
		}
	case "rings":
		if u, v := (x+40+(y+40)/4%2*2)%5, (y+40)%4; v < 3 && u < 3 && (u != 1 || v != 1) && (u+v)%4 != 0 {
			return px.Wood[1]
		}
	case "stripes":
		if y < -13 && (x == -4 || x == 0 || x == 3) || (x < -4 || x > 4) && (y+40)%4 == 1 && y < -5 || y >= -4 && y&1 == 0 {
			return px.Ink[2]
		}
	case "melon":
		if (x+80+(y>>1&1))%4 < 2 {
			return ramped(r, k-1)
		}
	case "calico":
		if n := hash3((x+60)/5, (y+80)/4, 5) >> 3 & 3; n == 0 {
			return px.Orange[3]
		} else if n == 1 {
			return px.Ink[2]
		}
	case "camo":
		return ramped(r, k-1+h((x+40)/3+(y+40)/2%2, (y+40)/2, 6)%3)
	case "speck":
		if h(x, y, 7) < 90 {
			return ramped(r, k-1)
		}
	case "grain":
		if (y+40)%4 == 0 && (x+40+(y+40)*3)%9 != 0 {
			return ramped(r, k-1)
		}
	case "rainbow":
		c := [7]uint8{px.Crab[3], px.Orange[3], px.Gold[4], px.Green[5], px.Sea[5], px.Blue[6], px.Purple[5]}
		return c[((x+2*y+80)/4+t/20)%7]
	case "gleam":
		if d := (x - y + t/2) % 110; d >= 0 && d < 3 {
			return px.Gold[6]
		}
	case "stars":
		if n := h(x, y, 11); n < 40 && (n+t/20)%4 != 0 {
			return px.Glow[3]
		} else if n > 1000 {
			return px.Glow[8]
		}
	case "scan":
		if (y+80+t/6)%3 == 0 {
			return px.Sea[4]
		}
	}
	return r[k]
}

// drawing keeps what all parts of one picture need to know.
type drawing struct {
	*Doll
	p         *Pose
	o         *Outfit
	t         int
	r         []uint8 // ramp of the skin
	mid       int
	skin      *Skin
	turned    int // the face moves by so much
	dark      int // so many columns of the far side are darker
	arm       int // how far wide clothes push the arms out
	tint      *px.Map
	pants     uint8
	shoe      uint8
	sleeve    uint8
	allSleeve bool
}

// Draw makes the picture of a figure; t is the time in ticks.
func (d *Doll) Draw(p *Pose, o *Outfit, t int) *px.Pic {
	d.pic.Clear()
	g := drawing{Doll: d, p: p, o: o, t: t, skin: skinByID[o.Skin]}
	if g.skin == nil {
		g.skin = skins[0]
	}
	g.r = g.skin.Ramp
	g.mid = 3 * (len(g.r) - 1) / 6
	g.tint = px.Swap(px.Crab, g.r)
	g.turned = min(max(p.FX+p.Side, -4), 4)
	g.dark = min(abs(g.turned), 3)
	if p.Back {
		g.turned, g.dark = 0, 0
	}
	g.sleeve, g.allSleeve = colourOf(o.Arms)
	for i := range o.Legs {
		if o.Legs[i] == '/' {
			g.pants, _ = colourOf(o.Legs[:i])
			g.shoe, _ = colourOf(o.Legs[i+1:])
		}
	}
	if o.Legs != "" && g.pants == 0 {
		g.pants, _ = colourOf(o.Legs)
		g.shoe = g.pants
	}
	shape := shapeOf(o.Suit)
	g.arm = min(max(0, shape.wide), 3)

	// what he has on his back
	if o.Back != "" && !p.Back {
		d.behind.Clear()
		d.behind.Put(px.Get("b_"+o.Back).At(t), 0, -16, px.Opt{})
		g.bend(d.behind)
	}
	g.legs()
	for _, left := range [2]bool{true, false} {
		if a := g.hand(left); !a.Front {
			g.armBar(a, left, false)
		}
	}

	// body and clothes in their plain shape
	b := d.body
	b.Clear()
	for y := -16; y < -4 && shape.full != 1; y++ {
		for x := -8; x < 8; x++ {
			b.Set(x, y, pattern(g.skin.Pattern, g.r, g.mid, x, y, t))
		}
	}
	if o.Suit != "" {
		f := px.Get("s_" + o.Suit).At(t)
		if p.Back {
			fromBehind(f, shape, b)
		} else {
			b.Put(f, 0, -16, px.Opt{})
		}
	}
	paint := o.Face != "" && px.Get("f_"+o.Face).Under > 0
	if paint && !p.Back {
		b.Put(px.Get("f_"+o.Face).At(t), g.turned, p.FY-16, px.Opt{})
	}
	if g.dark > 0 {
		g.farSide(b)
	}
	if o.Neck != "" && !p.Back {
		b.Put(px.Get("n_"+o.Neck).At(t), 0, -16, px.Opt{})
	}
	if o.Back != "" && p.Back {
		b.Put(px.Get("b_"+o.Back).At(t), 0, -16, px.Opt{})
	}
	g.bend(b)
	if !p.Back {
		g.face()
	}
	v := d.over
	v.Clear()
	if o.Face != "" && !p.Back && !paint {
		v.Put(px.Get("f_"+o.Face).At(t), g.turned, p.FY-16, px.Opt{})
	}
	if o.Hat != "" {
		v.Put(px.Get("h_"+o.Hat).At(t), 0, -16, px.Opt{})
	}
	g.bend(v)

	// things in his hand, the hand round them, arms in front
	tool, left := p.Tool, false
	if tool != "" && tool[0] == '-' {
		tool, left = tool[1:], true
	}
	if len(tool) > 5 && tool[:5] == "food:" { // something from the bag, smaller than in the bag
		if f, m := picOf(tool[5:]); f != nil {
			a := g.hand(false)
			q := *f
			q.AX, q.AY = f.W/2, f.H*2/3
			x := 8 + a.X
			if a.X <= -6 {
				x = 1
			}
			d.pic.Put(&q, p.BX+x+p.TX, g.up(-10)+a.Y+p.TY, px.Opt{Map: m, W: max(4, f.W*3/4), H: max(4, f.H*3/4)})
		}
		tool = ""
	}
	if tool != "" {
		a := g.hand(left)
		g.tool(tool, a, left)
		if !a.Front {
			g.armBar(a, left, true)
		}
	}
	for _, l := range [2]bool{true, false} {
		if a := g.hand(l); a.Front {
			g.armBar(a, l, false)
		}
	}
	if p.Sign != "" {
		d.pic.Put(px.Get("x_"+p.Sign).At(t), p.BX, g.up(-16), px.Opt{Map: g.tint})
	}
	q := d.pic
	if p.Low > 0 {
		q.Rect(-dollX, -p.Low, dollW, p.Low+dollH, 0)
	}
	if p.Turn&255 != 0 {
		q = q.Turned((p.Turn+8)&^15, 0, -9)
	}
	return q
}

// up tells where a row of the head is in this pose.
func (g *drawing) up(y int) int {
	if g.p.H < -3 {
		return y + g.p.BY + 3
	}
	return y + g.p.BY - g.p.H
}

// step tells how far a column has moved down because he leans.
func (g *drawing) step(x int) int {
	t := g.p.Tilt
	if t < 0 {
		t, x = -t, -1-x
	}
	return (t*(2*min(max(x, -20), 19)+17)+16+320)>>5 - 10 - t/2
}

// farSide darkens the columns that are turned away.
func (g *drawing) farSide(b *px.Pic) {
	for y := -16; y < -4; y++ {
		x0 := -8
		for x0 > -14 && b.Get(x0-1+b.AX, y+b.AY) != 0 {
			x0--
		}
		if g.turned > 0 {
			for x := x0; x < x0+g.dark; x++ {
				b.Set(x, y, px.Darker[b.Get(x+b.AX, y+b.AY)])
			}
			continue
		}
		x1 := 7
		for x1 < 13 && b.Get(x1+1+b.AX, y+b.AY) != 0 {
			x1++
		}
		for x := x1; x > x1-g.dark; x-- {
			b.Set(x, y, px.Darker[b.Get(x+b.AX, y+b.AY)])
		}
	}
}

// fromBehind draws a suit without its details.
func fromBehind(f *px.Pic, s *suitShape, b *px.Pic) {
	for y := range f.H {
		for x := range f.W {
			gx, gy := x-f.AX, y-f.AY-16
			if f.Get(x, y) != 0 || s.full > 0 && gx >= -7 && gx < 7 && gy > -16 && gy < -5 {
				b.Set(gx, gy, s.main)
			}
		}
	}
}

// bend brings a layer into the shape of the pose. The face keeps its size: what is added or taken goes to the middle between the eyes
// and to the belly.
func (g *drawing) bend(src *px.Pic) {
	p := g.p
	bottom := p.BY - 5 // last row of the body
	for sy := -src.AY; sy < src.H-src.AY; sy++ {
		var y0, y1 int
		switch {
		case sy > -5:
			y0 = sy + p.BY
			y1 = y0 + 1
		case sy <= -9: // head and face
			y0 = g.up(sy)
			y1 = y0 + 1
		default: // belly: 4 rows become 4+H
			n := max(1, 4+p.H)
			i := sy + 8
			y0, y1 = bottom+1-n+i*n/4, bottom+1-n+(i+1)*n/4
		}
		for y := y0; y < y1; y++ {
			for sx := -src.AX; sx < src.W-src.AX; sx++ {
				v := src.P[(sy+src.AY)*src.Stride+sx+src.AX]
				if v == 0 {
					continue
				}
				down := y + g.step(sx)
				x, n := g.column(sx)
				for q := range n {
					g.pic.Set(x+q+p.BX, down, v)
				}
			}
		}
	}
}

// column tells where a column of the plain shape goes and how wide it gets.
func (g *drawing) column(x int) (int, int) {
	w := g.p.W
	switch {
	case w == 0:
		return x, 1
	case x < -3:
		return x - w/2, 1
	case x >= 3:
		return x + w - w/2, 1
	}
	n := max(1, 6+w)
	a, b := (x+3)*n/6, (x+4)*n/6
	return -3 - w/2 + a, b - a
}

func (g *drawing) face() {
	p, o := g.p, g.o
	if o.Face != "" {
		if b := px.Get("f_" + o.Face).Blind; b == 1 {
			return
		} else if b == 2 {
			g.eyes(true, false)
			return
		}
	}
	g.eyes(true, true)
	if p.Mouth != "" {
		x := g.turned
		g.pic.Put(px.Get("m_"+p.Mouth).At(g.t), x+p.BX, g.up(-10)+p.FY+g.step(x), px.Opt{Map: g.tint})
	}
}

func (g *drawing) eyes(l, r bool) {
	p := g.p
	left, right := p.Eyes, p.Eyes
	for i := range p.Eyes {
		if p.Eyes[i] == '/' {
			left, right = p.Eyes[:i], p.Eyes[i+1:]
			break
		}
	}
	if left == "" {
		left, right = "open", "open"
	}
	tint := g.tint
	if g.o.Eyes != "" { // clothes with a dark front: his eyes are lights
		m := *tint
		m[px.Ink[1]] = shade(g.o.Eyes)
		tint = &m
	}
	put := func(name string, x int, flip bool) {
		s := px.Get("e_" + name)
		c, _ := g.column(x)
		if flip && s.Same > 0 {
			flip = false
			c++ // the anchor is the right one of the two columns, this eye was given by its left one
		}
		g.pic.Put(s.At(g.t), c+p.BX, g.up(-13)+p.FY+g.step(x), px.Opt{Flip: flip, Map: tint})
	}
	if l {
		put(left, max(-5+g.turned, -7), false)
	}
	if r {
		put(right, min(4+g.turned, 6), true)
	}
}

func colourOf(s string) (c uint8, plus bool) {
	if s == "" {
		return 0, false
	}
	if s[len(s)-1] == '+' {
		return shade(s[:len(s)-1]), true
	}
	return shade(s), false
}

func (g *drawing) legs() {
	p := g.p
	for i, l := range p.L {
		x0, lx := legX[i], l.X
		if p.Side != 0 && !p.Back {
			x0 = legSide[i]
			if p.Side < 0 {
				lx = -lx
			}
		}
		top, foot := p.BY-4, -1-l.Up
		n := foot - top + 1
		for y := top - 2; y <= foot; y++ {
			x := x0 + p.BX
			if k := y - top; n > 0 && k >= 0 {
				x += floorDiv((lx-p.BX)*(2*k+1)+n, 2*n)
			}
			for k := range 2 {
				c := pattern(g.skin.Pattern, g.r, g.mid, x+k, y, g.t)
				if g.pants != 0 {
					c = g.pants
					if y == foot {
						c = g.shoe
					}
				}
				if g.turned > 0 && x0+k < -8+g.dark || g.turned < 0 && x0+k >= 8-g.dark {
					c = px.Darker[c]
				}
				g.pic.Set(x+k, y, c)
			}
		}
	}
}

func (g *drawing) hand(left bool) Arm {
	if left {
		return g.p.LH
	}
	return g.p.RH
}

// place gives the upper left corner of the hand's block for a right arm, before the body moves.
func (g *drawing) place(a Arm) (x, y int) {
	w := (g.p.W + 1) / 2
	return 8 + g.arm + w + a.X, a.Y - 12
}

// armBar draws an arm: a straight bar from the body to the hand, 4 pixels thick. only: nothing but the hand.
func (g *drawing) armBar(a Arm, left, only bool) {
	p := g.p
	hx, hy := g.place(a)
	w := (p.W + 1) / 2
	in := 4 + g.arm + w // the bar begins inside the body
	sx, sy := min(max(hx, -8), in), min(max(hy, -16), -8)
	if a.Front {
		sx = max(6+g.arm+w, hx)
	}
	n := max(abs(hx-sx), abs(hy-sy), 1)
	col := g.r[g.mid]
	sleeve := g.sleeve
	if a.Front { // so that it can be seen on the body
		col = ramped(g.r, g.mid-1)
		if sleeve != 0 {
			sleeve = px.Darker[sleeve]
			if sleeve == g.sleeve {
				sleeve = px.Lighter[sleeve]
			}
		}
	}
	if g.sleeve != 0 && g.allSleeve {
		col = sleeve
	}
	flat := abs(hx-sx) >= abs(hy-sy)
	end := func(x, y int) bool { // the last two pixels are the hand
		switch {
		case flat && (hx < sx || a.Front && hx == sx):
			return x < hx+2
		case flat:
			return x >= hx+2
		case hy < sy:
			return y < hy+2
		}
		return y >= hy+2
	}
	put := func(x, y int) {
		c := pattern(g.skin.Pattern, g.r, g.mid, x, y, g.t)
		if a.Front || g.allSleeve {
			c = col
		}
		if sleeve != 0 && !end(x, y) {
			c = sleeve
		}
		if !a.Front && g.dark > 0 && left == (g.turned > 0) && x >= hx+4-g.dark {
			c = px.Darker[c]
		}
		gx, at := x, 7
		if left {
			gx, at = -1-x, -8
		}
		if a.Front {
			at = gx
		}
		g.pic.Set(gx+p.BX, g.up(y)+g.step(at), c)
	}
	for i := 0; i <= n; i++ {
		if only && i < n {
			continue
		}
		x, y := sx+(hx-sx)*i/n, sy+(hy-sy)*i/n
		for v := range 4 {
			for u := range 4 {
				put(x+u, y+v)
			}
		}
	}
}

func (g *drawing) tool(name string, a Arm, left bool) {
	p := g.p
	x, y := g.place(a)
	x, y = x+1+p.TX, g.up(y)+2+p.TY
	f := px.Get(name).At(g.t)
	at := 7
	if left {
		x, at = -1-x, -8
	}
	if a := (p.TTurn + 8) &^ 15; a&255 != 0 {
		big := px.NewPic(72, 72, 36, 36)
		big.Put(f, 0, 0, px.Opt{})
		f = big.Turned(a, 0, 0)
	}
	g.pic.Put(f, x+p.BX, y+g.step(at), px.Opt{Flip: left})
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

func hash3(a, b, c int) int {
	h := uint32(2166136261)
	for _, v := range [3]int{a, b, c} {
		h = (h ^ uint32(v)) * 16777619
		h ^= h >> 13
	}
	h *= 0x5BD1E995
	return int((h ^ h>>15) >> 1)
}
