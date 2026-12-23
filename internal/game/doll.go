package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Clawd is drawn part by part from a Pose, so every action works with every outfit. All lengths are pixels, (0, 0) is the ground
// between his feet. Standing still he is 48 x 32: body x -16..15, y -32..-9; arms 8 x 8 beside it; four legs of 4 x 8.

// Leg: how far the foot is moved to the side and lifted.
type Leg struct{ X, Up int }

// Arm: where the hand is, counted from hanging at the side; for the left arm mirrored. In front of the body or behind it.
type Arm struct {
	X, Y  int
	Front bool
}

// Pose is how the figure stands at a moment.
type Pose struct {
	X, Y          int // everything, y < 0: off the ground
	BX, BY        int // the body against the feet, BY > 0: lower
	W, H          int // added to the size of the body
	Tilt          int // the head leans to the side
	Turn          int // everything turned, 256 is once round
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

var legX = [4]int{-16, -8, 4, 12}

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
	pic, torso, behind *px.Pic
	arm                *px.Pic
}

// NewDoll makes the canvases.
func NewDoll() *Doll {
	return &Doll{px.NewPic(168, 136, 84, 104), px.NewPic(136, 108, 68, 88), px.NewPic(136, 108, 68, 88), px.NewPic(168, 136, 84, 104)}
}

type suitShape struct {
	main  uint8 // commonest colour
	full  bool  // covers the head, too
	wide  int   // how far it reaches over the side of the body at the height of the arms
	below bool
}

var suitShapes = map[string]*suitShape{}

func shapeOf(suit string) *suitShape {
	if s := suitShapes[suit]; s != nil {
		return s
	}
	s := &suitShape{}
	if suit != "" {
		f := px.Get("s_" + suit).F[0]
		var n [256]int
		for y := range f.H {
			for x := range f.W {
				if v := f.Get(x, y); v != 0 {
					n[v]++
					if gy := y - f.AY; gy >= -26 && gy <= -15 {
						s.wide = max(s.wide, x-f.AX-15)
					}
				}
			}
		}
		for i, k := range n {
			if k > n[s.main] {
				s.main = uint8(i)
			}
		}
		s.full = f.Get(f.AX-15, f.AY-31) != 0 && f.Get(f.AX+14, f.AY-31) != 0
	}
	suitShapes[suit] = s
	return s
}

func ramped(r []uint8, i int) uint8 { return r[min(max(i, 0), len(r)-1)] }

// pattern changes a pixel of the skin; k is its shade in the ramp.
func pattern(kind string, r []uint8, k, x, y, t int) uint8 {
	h := func(a, b, c int) int { return hash3(a, b, c) & 1023 }
	switch kind {
	case "spots":
		cx, cy := (x+40)/9, (y+80)/8
		if h(cx, cy, 1) < 620 {
			dx, dy := (x+40)%9-4-h(cx, cy, 2)%3+1, (y+80)%8-4+h(cx, cy, 3)%3-1
			if dx*dx+dy*dy < 5+h(cx, cy, 4)%5 {
				return px.Ink[2]
			}
		}
	case "rings":
		dx, dy := (x+40+(y+80)/7%2*4)%8-4, (y+80)%7-3
		if d := dx*dx + dy*dy; d >= 4 && d <= 9 && (dx+dy)%5 != 0 {
			return px.Wood[1]
		}
	case "stripes":
		if (x+80+(y&7-4)*(y&7-4)/6)%8 < 2 && (y < -22 || x < -9 || x > 8) {
			return px.Ink[2]
		}
	case "melon":
		if (x+80+(y>>1&1))%7 < 3 {
			return ramped(r, k-1)
		}
	case "calico":
		if n := (hash3((x+60)/7, (y+80)/6, 5) >> 3) & 3; n == 0 {
			return px.Orange[3]
		} else if n == 1 && (x+y)&31 > 9 {
			return px.Ink[2]
		}
	case "camo":
		n := px.Sin(x*7+y*3) + px.Sin(y*13-x*2) + px.Sin(x*3+90)
		return ramped(r, 1+(n+49152)*3/98304)
	case "speck":
		if h(x, y, 7) < 90 {
			return ramped(r, k-1)
		}
		if h(x, y, 8) < 60 {
			return ramped(r, k+1)
		}
	case "grain":
		if (y+80+px.Sin(x*5)/8000)%5 == 0 {
			return ramped(r, k-1)
		}
	case "rainbow":
		c := [6][]uint8{px.Red, px.Orange, px.Gold, px.Mint, px.Blue, px.Purple}[((y+100)/4+t/12)%6]
		return ramped(c, len(c)/2+k-3)
	case "gleam":
		if d := (x - y + t*2) % 220; d >= 0 && d < 6 {
			return px.Gold[6]
		}
	case "stars":
		if n := h(x, y, 11); n < 26 && (n+t/20)%4 != 0 {
			return px.Glow[3]
		} else if n > 1000 {
			return px.Glow[8]
		}
	case "scan":
		if (y+t/6)&3 == 0 {
			return px.Sea[4]
		}
	}
	return r[k]
}

// Draw makes the picture of a figure; t is the time in ticks.
func (d *Doll) Draw(p *Pose, o *Outfit, t int) *px.Pic {
	d.pic.Clear()
	d.torso.Clear()
	d.behind.Clear()
	skin := skinByID[o.Skin]
	if skin == nil {
		skin = skins[0]
	}
	r := skin.Ramp
	mid := 3 * (len(r) - 1) / 6
	shape := shapeOf(o.Suit)
	tint := px.Swap(px.Crab, r)
	if skin.Pattern == "rainbow" {
		tint = &px.Same
	}

	// body, clothes and face in their plain shape
	b := d.torso
	for y := -32; y < -8; y++ {
		for x := -16; x < 16; x++ {
			k := mid
			if y == -32 {
				k++
			} else if y == -9 {
				k--
			}
			b.Set(x, y, pattern(skin.Pattern, r, k, x, y, t))
		}
	}
	if o.Suit != "" {
		f := px.Get("s_" + o.Suit).At(t)
		if p.Back {
			d.fromBehind(f, shape, b)
		} else {
			b.Put(f, 0, 0, px.Opt{})
		}
	}
	if o.Neck != "" && !p.Back {
		b.Put(px.Get("n_"+o.Neck).At(t), 0, 0, px.Opt{})
	}
	if !p.Back {
		d.face(p, o, t, tint)
	}
	if o.Back != "" {
		q := d.behind
		if p.Back {
			q = b
		}
		q.Put(px.Get("b_"+o.Back).At(t), 0, 0, px.Opt{})
	}
	if o.Hat != "" {
		b.Put(px.Get("h_"+o.Hat).At(t), 0, -32, px.Opt{})
	}

	// everything on its place
	d.bend(d.behind, p)
	if p.Low < 8 {
		d.legs(p, o, r, mid, skin, t)
	}
	side := min(max(0, shape.wide-1), 6)
	tool := func(front bool) {
		if p.Tool == "" {
			return
		}
		h, left, name := p.RH, false, p.Tool
		if name[0] == '-' {
			h, left, name = p.LH, true, name[1:]
		}
		if h.Front != front {
			return
		}
		x, y := 20+side+h.X+p.TX, h.Y-20+p.BY+p.TY
		f := px.Get(name).At(t)
		if p.TTurn&255 != 0 {
			big := px.NewPic(96, 96, 48, 48)
			big.Put(f, 0, 0, px.Opt{})
			f = big.Turned(p.TTurn, 0, 0)
		}
		if left {
			x = -1 - x
		}
		d.pic.Put(f, x+p.BX, y, px.Opt{Flip: left})
	}
	if !p.RH.Front {
		d.hand(p, o, p.RH, false, side, r, mid)
	}
	if !p.LH.Front {
		d.hand(p, o, p.LH, true, side, r, mid)
	}
	tool(false)
	d.bend(b, p)
	if p.LH.Front {
		d.hand(p, o, p.LH, true, side, r, mid)
	}
	if p.RH.Front {
		if p.Tool != "" && p.Tool[0] != '-' {
			tool(true)
			d.hand(p, o, p.RH, false, side, r, mid)
			return d.finish(p)
		}
		d.hand(p, o, p.RH, false, side, r, mid)
	}
	tool(true)
	return d.finish(p)
}

func (d *Doll) finish(p *Pose) *px.Pic {
	q := d.pic
	if p.Low > 0 {
		q.Rect(-84, -p.Low, 168, p.Low+32, 0)
	}
	if p.Turn&255 != 0 {
		q = q.Turned(p.Turn, 0, -18)
	}
	return q
}

// fromBehind draws a suit without its details.
func (d *Doll) fromBehind(f *px.Pic, s *suitShape, b *px.Pic) {
	for y := range f.H {
		for x := range f.W {
			gx, gy := x-f.AX, y-f.AY
			v := f.Get(x, y)
			if v == 0 && !(s.full && gx >= -15 && gx < 15 && gy > -31 && gy < -10) {
				continue
			}
			c := s.main
			if f.Get(x, y-1) == 0 && (gy <= -31 || !s.full) {
				c = px.Lighter[c]
			} else if f.Get(x, y+1) == 0 && gy >= -10 {
				c = px.Darker[c]
			}
			b.Set(gx, gy, c)
		}
	}
}

func (d *Doll) face(p *Pose, o *Outfit, t int, tint *px.Map) {
	b := d.torso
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
	if p.Sign != "" {
		b.Put(px.Get("x_"+p.Sign).At(t), 0, 0, px.Opt{Map: tint})
	}
	x, y := p.FX, p.FY
	if o.Eyes != "" { // clothes with a dark front: his eyes are lights
		m := *tint
		m[px.Ink[1]] = shade(o.Eyes)
		tint = &m
	}
	mirror := func(s *px.Sprite, ex int, flip bool) { // an eye is 4 wide, its anchor is the left column
		flip = flip && s.Same == 0
		if flip {
			ex += 3
		}
		b.Put(s.At(t), ex, y-28, px.Opt{Flip: flip, Map: tint})
	}
	mirror(px.Get("e_"+left), x-12, false)
	mirror(px.Get("e_"+right), x+8, true)
	if p.Mouth != "" {
		b.Put(px.Get("m_"+p.Mouth).At(t), x, y-19, px.Opt{Map: tint})
	}
	if o.Face != "" {
		b.Put(px.Get("f_"+o.Face).At(t), x, y, px.Opt{})
	}
}

// bend brings body, clothes and hat into the shape of the pose. The face keeps its size: what is added or taken goes to the middle
// between the eyes and to the belly.
func (d *Doll) bend(src *px.Pic, p *Pose) {
	bottom := p.BY - 9 // last row of the body
	for sy := -src.AY; sy < src.H-src.AY; sy++ {
		// a row of the plain shape goes to one or more rows of the picture
		var y0, y1 int
		switch {
		case sy > -9:
			y0 = sy + p.BY
			y1 = y0 + 1
		case sy <= -18: // head and face
			y0 = sy + p.BY - p.H
			if h := 9 + p.H; h < 1 {
				y0 = sy + p.BY + 8
			}
			y1 = y0 + 1
		default: // belly: 9 rows become 9+H
			n := max(1, 9+p.H)
			i := sy + 17
			y0, y1 = bottom+1-n+i*n/9, bottom+1-n+(i+1)*n/9
		}
		for y := y0; y < y1; y++ {
			lean := p.BX + p.Tilt*(bottom-y)/24
			for sx := -src.AX; sx < src.W-src.AX; sx++ {
				v := src.P[(sy+src.AY)*src.Stride+sx+src.AX]
				if v == 0 {
					continue
				}
				x := sx
				switch {
				case sx < -5:
					x -= p.W / 2
				case sx >= 5:
					x += p.W - p.W/2
				case p.W > 0:
					x = -5 - p.W/2 + (sx+5)*(10+p.W)/10
					for q := 0; q < (sx+6)*(10+p.W)/10-(sx+5)*(10+p.W)/10; q++ {
						d.pic.Set(x+q+lean, y, v)
					}
					continue
				case p.W < 0:
					x = -5 - p.W/2 + (sx+5)*max(1, 10+p.W)/10
				}
				d.pic.Set(x+lean, y, v)
			}
		}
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

func (d *Doll) legs(p *Pose, o *Outfit, r []uint8, mid int, skin *Skin, t int) {
	var pants, shoe uint8
	for i := range o.Legs {
		if o.Legs[i] == '/' {
			pants, _ = colourOf(o.Legs[:i])
			shoe, _ = colourOf(o.Legs[i+1:])
		}
	}
	if o.Legs != "" && pants == 0 {
		pants, _ = colourOf(o.Legs)
		shoe = pants
	}
	for i, l := range p.L {
		top, foot := p.BY-9, -1-l.Up
		n := foot - top
		for y := top; y <= foot; y++ {
			x := legX[i] + p.BX
			if n > 0 {
				x += (l.X - p.BX) * (y - top) / n
			}
			for k := range 4 {
				c := pattern(skin.Pattern, r, mid, x+k, y, t)
				if pants != 0 {
					c = pants
					if y > foot-3 {
						c = shoe
					}
				}
				if k == 3 {
					c = px.Darker[c]
				}
				d.pic.Set(x+k, y, c)
			}
		}
	}
}

// hand draws an arm: blocks of 8 x 8 from the shoulder to the hand.
func (d *Doll) hand(p *Pose, o *Outfit, a Arm, left bool, side int, r []uint8, mid int) {
	q := d.arm
	q.Clear()
	sleeve, whole := colourOf(o.Arms)
	hx, hy := 20+side+a.X+(p.W+1)/2, a.Y-20+p.BY
	sx, sy := 20+side+(p.W+1)/2, p.BY-20
	if a.Front || a.Y < -6 {
		sx = 15 + side + p.W/2
	}
	if a.Front && a.X > -6 {
		sx = min(sx, hx)
	}
	n := max(abs(hx-sx), abs(hy-sy), 1)
	x0, x1, y0, y1 := 999, -999, 999, -999
	for i := 0; i <= n; i++ {
		x, y := sx+(hx-sx)*i/n, sy+(hy-sy)*i/n
		x0, x1, y0, y1 = min(x0, x-4), max(x1, x+3), min(y0, y-4), max(y1, y+3)
		q.Rect(x-4, y-4, 8, 8, 1)
	}
	dx, dy := hx-(12+side), hy-sy // direction of the arm
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if q.Get(x+q.AX, y+q.AY) == 0 {
				continue
			}
			c := r[mid]
			if sleeve != 0 && (whole || (x*2+1-hx*2)*dx+(y*2+1-hy*2)*dy < -abs(dx)-abs(dy)) {
				c = sleeve
			}
			up, down := q.Get(x+q.AX, y-1+q.AY) == 0, q.Get(x+q.AX, y+1+q.AY) == 0
			if up {
				c = px.Lighter[c]
			}
			if down {
				c = px.Darker[c]
			}
			gx := x
			if left {
				gx = -1 - x
			}
			gx += p.BX
			if a.Front && !down { // an edge where the arm lies on the body
				for _, e := range [3][2]int{{-1, 0}, {1, 0}, {0, 1}} {
					if q.Get(x+e[0]+q.AX, y+e[1]+q.AY) == 0 {
						ex := e[0]
						if left {
							ex = -ex
						}
						if d.pic.Get(gx+ex+d.pic.AX, y+e[1]+d.pic.AY) != 0 {
							c = px.Darker[c]
							break
						}
					}
				}
			}
			d.pic.Set(gx, y, c)
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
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
