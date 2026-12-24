package game

import (
	"slices"
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The world is drawn on 320 x 180 pixels and doubled on the screen of 640 x 360, where the texts are written in fine letters.
// There are two ways of looking at it: the wide land from above at an angle, and houses and special spots from the side, twice as near.
const (
	ViewW, ViewH = 320, 180
	W, H         = 640, 360
	Near, Wide   = 32, 16 // the two distances of the camera
)

// Weather is what falls from the sky.
type Weather int

// Kinds of weather.
const (
	Sunny Weather = iota
	Cloudy
	Rain
	Storm
	Snow
	Fog
	Windy
)

// View draws a place.
type View struct {
	S       *px.Stage
	C       *px.Canvas
	X, Y    int // upper left corner of the picture in the place, 1/16 of a pixel
	Zoom    int // 16: one to one
	T       int
	Hour    hour
	Dark    int // how much lamps are needed
	draws   []drawn
	day     int // number of the day, for the age of animals
	casters []px.Caster
	lamps   []px.Lamp
	far     *px.Canvas // landscape behind places that are seen from the side
	soft    []uint32
	focus   int
	blur    int
	bloom   int
	Fancy   bool     // all of the light, or only the simple part
	later   []func() // beams that are drawn after the light
	motes   [][2]int // dust that begins to float in a beam
}

type drawn struct {
	y int
	f func()
}

// Scene is what a view has to know of the world.
type Scene struct {
	Place   *Place
	Minute  int // of the day
	Season  Season
	Weather Weather
	T       int
	Phase   int // of the moon, 0..28
	Actors  []Drawable
	Fires   []Glow
	Flat    func(v *View) // things that lie on the ground
	Front   func(v *View) // things that fly, drawn before the light falls
	Air     func(v *View) // rain, snow, fog: drawn over the lit picture
}

// Glow is a light that does not belong to a thing; it stands on the ground at (X, Y), H above it.
type Glow struct {
	X, Y, R int
	Col     uint32
	A       int
	H       int
}

// Drawable is somebody who walks about between the things.
type Drawable interface {
	Feet() (x, y int)
	Draw(v *View)
}

func newView() *View {
	s := px.NewStage(ViewW, ViewH)
	return &View{S: s, C: s.C, Zoom: Wide, Fancy: true}
}

// SX and SY turn pixels of the place into pixels of the picture.
func (v *View) SX(x int) int { return (x<<4 - v.X) * v.Zoom >> 8 }

// SY is like SX.
func (v *View) SY(y int) int { return (y<<4 - v.Y) * v.Zoom >> 8 }

// Point tells where in the place a point of the screen is.
func (v *View) Point(mx, my int) (int, int) {
	return ((mx<<8)/(2*v.Zoom) + v.X) >> 4, ((my<<8)/(2*v.Zoom) + v.Y) >> 4
}

// Len is a length on the picture.
func (v *View) Len(n int) int { return n * v.Zoom >> 4 }

// span is how much of the place can be seen.
func (v *View) span() (w, h int) { return ViewW * 16 / v.Zoom, ViewH * 16 / v.Zoom }

// Put draws a picture at a point of the place.
func (v *View) Put(p *px.Pic, x, y int, o px.Opt) {
	if v.Zoom != 16 {
		if o.W == 0 {
			o.W = p.W
		}
		if o.H == 0 {
			o.H = p.H
		}
		o.W, o.H, o.Cut = o.W*v.Zoom>>4, o.H*v.Zoom>>4, o.Cut*v.Zoom>>4
	}
	v.C.Draw(p, v.SX(x), v.SY(y), o)
}

// Dot fills a small rectangle.
func (v *View) Dot(x, y, w, h int, c uint8) {
	a, b := v.SX(x), v.SY(y)
	v.C.Rect(a, b, max(1, v.SX(x+w)-a), max(1, v.SY(y+h)-b), c)
}

// Aim puts the camera so that a point is in the middle, but shows nothing outside. x and y in 1/16 of a pixel.
func (v *View) Aim(p *Place, x, y int) {
	w, h := v.span()
	fit := func(c, size, all int) int {
		if all <= size {
			return (all - size) << 3
		}
		return clamp(c-size<<3, 0, (all-size)<<4)
	}
	v.X, v.Y = fit(x, w, p.W), fit(y, h, p.H)
	v.X, v.Y = v.X&^15, v.Y&^15 // whole pixels, so that nothing trembles
}

// At runs f when everything further back is drawn.
func (v *View) At(y int, f func()) { v.draws = append(v.draws, drawn{y, f}) }

// Flatly draws something that lies on the ground, so that it takes light like the ground.
func (v *View) Flatly(f func()) {
	z := v.C.Z
	v.C.Z = nil
	f()
	v.C.Z = z
}

// Light adds a lamp at a point of the place.
func (v *View) Light(g Glow, cast bool, room *Cell) {
	l := px.Lamp{X: v.SX(g.X), Y: v.SY(g.Y), H: v.Len(g.H), R: v.Len(g.R), Col: g.Col, A: g.A, Cast: cast && v.Fancy}
	if room != nil {
		l.Wall = v.SY(room.Floorline())
		l.Box = [4]int{v.SX(room.X), v.SY(room.Y), v.SX(room.X + room.W), v.SY(room.Y + room.H)}
	}
	if l.X+l.R < 0 || l.X-l.R > ViewW || l.Y+l.R < 0 || l.Y-l.R-l.H > ViewH {
		return
	}
	v.lamps = append(v.lamps, l)
}

// Shadow tells the light about somebody who is not a thing.
func (v *View) Shadow(p *px.Pic, x, y, lift, deep int, flip bool) {
	v.casters = append(v.casters, px.Caster{P: p, X: v.SX(x), Y: v.SY(y), Lift: lift, Deep: deep, Flip: flip, Fresh: true})
}

var litGlass = map[int]*px.Map{}
var dayGlass *px.Map // lamps that are off

func init() {
	dayGlass = px.Swap(px.Glow[:5], []uint8{px.Wood[6], px.Wood[7], px.Gold[5], px.Gold[6], px.Wood[8]})
	for i, l := range [][]uint8{{px.Glow[1], px.Glow[2], px.Glow[3]}, {px.Glow[2], px.Glow[2], px.Glow[3]}} {
		litGlass[i] = px.Swap(px.Ramps["glass"], l)
	}
}

// Draw paints the place with everything in it, with light; Finish brings it to the screen.
func (v *View) Draw(s *Scene) {
	p, st := s.Place, v.S
	v.T = s.T
	v.Hour = hourOf(s.Minute, s.Weather)
	v.Dark = v.Hour.darkness()
	v.draws, v.casters, v.lamps, v.later, v.motes = v.draws[:0], v.casters[:0], v.lamps[:0], v.later[:0], v.motes[:0]
	st.Zoom, st.Flat, st.Before = v.Zoom, 27, 16
	st.Begin()
	st.Amb, st.Sun = v.Hour.amb, v.Hour.sun
	v.blur, v.bloom, v.focus = 256, 200, ViewH/2+4
	h := &v.Hour
	switch {
	case p.House != nil:
		st.Flat, st.Before = 40, 44
		v.house(p, s)
		v.blur = 0
	case p.Spot != nil:
		st.Flat, st.Before = 40, 44
		v.spot(p, s)
		v.blur = 0
	default:
		v.ground(p, s)
	}
	if s.Flat != nil {
		v.Flatly(func() { s.Flat(v) })
	}

	// what can be seen: the things are in the order of their feet
	vw, vh := v.span()
	x0, y0 := v.X>>4, v.Y>>4
	first := sort.Search(len(p.Things), func(i int) bool { return p.Things[i].Y+p.Things[i].Z >= y0-210 })
	for _, t := range p.Things[first:] {
		if t.Y+t.Z > y0+vh+p.tall+40 {
			break
		}
		f := t.S.F[0]
		if t.Hidden || t.X+f.W+40 < x0 || t.X-f.W-40 > x0+vw || t.Y-f.AY-t.Lift > y0+vh || t.Y+f.H-f.AY+90 < y0 {
			continue
		}
		v.At(t.Y+t.Z, func() { v.thing(t, s) })
	}
	for _, a := range s.Actors {
		x, y := a.Feet()
		if x > x0-60 && x < x0+vw+60 && y > y0-20 && y < y0+vh+90 {
			v.At(y, func() { a.Draw(v) })
		}
	}
	slices.SortStableFunc(v.draws, func(a, b drawn) int { return a.y - b.y })
	for i := 0; i < len(v.draws); i++ {
		v.C.Base = int16(clamp(v.SY(v.draws[i].y), -9999, 9999))
		v.draws[i].f()
	}
	if p.House != nil {
		v.hangLamps(p)
	}
	v.C.Base = int16(ViewH)
	if s.Front != nil {
		s.Front(v)
	}
	if p.Side() == nil && v.Fancy {
		v.sunShadows(s)
	}
	for _, g := range s.Fires {
		v.Light(g, false, p.CellAt(g.X, g.Y))
	}
	// the strongest lamps throw shadows, but not too many of them
	sort.SliceStable(v.lamps, func(i, j int) bool { return v.lamps[i].R*v.lamps[i].A > v.lamps[j].R*v.lamps[j].A })
	n := 0
	for _, l := range v.lamps {
		if l.Cast {
			if n++; n > 9 || l.R < 24 || l.A < 30 {
				l.Cast = false
			}
		}
		st.Shine(l, v.casters)
	}
	st.Light()
	if p.G != nil && v.Fancy {
		sky := px.Mix(h.mid, h.low, 100)
		st.Mirror(s.T, sky, h.tone(), 150)
	}
	if v.Fancy {
		v.beams(p, s)
		for _, f := range v.later {
			f()
		}
	}
	if s.Air != nil && p.House == nil {
		s.Air(v)
	}
	st.Grade(h.contrast, h.dark, h.light)
}

// Finish paints the picture on the screen.
func (v *View) Finish(c *px.Canvas) {
	b, q := v.bloom, v.blur
	if !v.Fancy {
		b, q = 0, 0
	}
	v.S.Finish(c, b, v.focus, 62, 58, q)
}

// thing draws one of them and lights its lamps.
func (v *View) thing(t *Thing, s *Scene) {
	sp := t.S
	if s.Season == 3 {
		if b := bareSprite[sp]; b != nil {
			sp = b
		}
	}
	pic := sp.At(v.T + t.Phase)
	o := px.Opt{Flip: t.Flip, Map: t.Map}
	x, y := t.X, t.Y-t.Lift
	if t.Shake > 0 {
		x += [4]int{1, 0, -1, 0}[t.Shake/3&3]
	}
	if s.Season == 2 && o.Map == nil && t.Phase&3 != 0 && sp.Sway > 0 && pic.H > 30 {
		o.Map = redLeaves[t.Phase&3-1]
	}
	if len(sp.Light) > 0 && len(sp.Light[0]) > 3 && sp.Light[0][3] > 1 { // lamps: off by day, and windows that are lit at night
		switch q := t.Piece; {
		case q == nil && v.Dark < 70:
			o.Map = dayGlass
		case q == nil && t.Phase%16 != 3 && sp.Foot != nil:
			o.Map = litGlass[t.Phase&1]
		case q != nil && sp.Use == "lamp":
			if c := s.Place.CellAt(t.X, t.Y); q.Off || c != nil && c.Off {
				o.Map = dayGlass
			}
		}
	}
	if t.Piece == nil && sp.Foot != nil && t.Lift == 0 {
		v.casters = append(v.casters, px.Caster{P: pic, X: v.SX(t.X), Y: v.SY(t.Y), Flip: t.Flip, Deep: sp.Foot[3]})
	} else if t.Piece != nil && sp.On == "" || sp.Sway > 0 && t.Lift == 0 {
		deep := 4
		if len(sp.Foot) == 4 {
			deep = min(sp.Foot[3], 10)
		}
		v.casters = append(v.casters, px.Caster{P: pic, X: v.SX(t.X), Y: v.SY(t.Y), Flip: t.Flip, Lift: t.Lift, Deep: deep})
	}
	switch {
	case sp.Glass > 0:
		v.window(t, pic, x, y, s)
	case sp.On == "rug":
		if s.Place.House != nil {
			o.W, o.H = pic.W, pic.H/2
		}
		v.Flatly(func() { v.Put(pic, x, y, o) })
	case t.Pane != nil:
		v.Put(pic, x, y, o)
		t.Pane(v, t)
	default:
		w := 0
		if sp.Sway > 0 && pic.H > 20 && s.Weather != Fog && s.Place.House == nil { // the wind moves the top by a pixel
			k := 1
			if s.Weather == Windy || s.Weather == Storm {
				k = 3
			}
			w = px.Sin((v.T*k+t.X*2+t.Phase*3)/3) >> 13
		}
		if w == 0 {
			v.Put(pic, x, y, o)
			break
		}
		n := pic.H * 45 / 100
		a, b := *pic, *pic
		a.H = n
		b.P, b.H, b.AY = pic.P[n*pic.Stride:], pic.H-n, pic.AY-n
		v.Put(&b, x, y, o)
		v.Put(&a, x+w, y, o)
	}
	v.thingLamps(t, sp, s)
}

// thingLamps lights the lamps of a thing.
func (v *View) thingLamps(t *Thing, sp *px.Sprite, s *Scene) {
	if len(sp.Light) == 0 || t.Piece != nil && t.Piece.Off {
		return
	}
	d := v.Dark
	var room *Cell
	if t.Piece != nil {
		d = max(d, 110)
		room = s.Place.CellAt(t.X, t.Y)
		if room != nil && room.Off && sp.Use != "fire" {
			return
		}
	}
	if d < 20 {
		return
	}
	deep := 3
	if t.Piece == nil && len(sp.Foot) == 4 && sp.Foot[2] > 30 {
		deep = 7 // before the wall of a house
	}
	for i, l := range sp.Light {
		if len(l) < 5 {
			continue
		}
		lx := l[0]
		if t.Flip {
			lx = -lx
		}
		a, jx := l[4], 0
		if l[3] <= 1 { // fire flickers
			a = a * (226 + noise(v.T, t.Phase*9+i, 5, 1)/9) >> 8
			jx = noise(v.T, t.Phase*7+i, 7, 2)*3>>8 - 1
		}
		high := max(5, -l[1])
		v.Light(Glow{X: t.X + lx + jx, Y: t.Y + deep, R: l[2] * 9 / 5, Col: px.Pal[px.Glow[l[3]]] & 0xFFFFFF, A: a * d * 5 >> 10, H: high + t.Lift}, l[2] > 15, room)
	}
}

// ---- the ground seen from above

func (v *View) ground(p *Place, s *Scene) {
	c, st := v.C, v.S
	water0, water1 := px.Water[0], px.Water[len(px.Water)-1]
	var pic *px.Pic
	at := -1
	for y := range ViewH {
		py := ((y<<8)/v.Zoom + v.Y) >> 4
		row, wt := c.P[y*ViewW:(y+1)*ViewW], st.Wet[y*ViewW:(y+1)*ViewW]
		at = -1
		for x := 0; x < ViewW; x++ {
			q := ((x<<8)/v.Zoom + v.X) >> 4
			if k := q >> 7; k != at {
				at = k
				pic = p.G.Chunk(k, py>>7)
			}
			i := pic.P[(py&127)<<7|q&127]
			row[x] = px.Pal[i]
			if i >= water0 && i <= water1 {
				wt[x] = 1
			}
		}
	}
	v.Flatly(func() { v.waves(p, s) })
}

// waves moves the water: short strokes that come and go, falling water, foam on the beach.
func (v *View) waves(p *Place, s *Scene) {
	g := p.G
	vw, vh := v.span()
	x0, y0 := v.X>>4, v.Y>>4
	for ty := y0 / T8; ty <= (y0+vh)/T8; ty++ {
		for tx := x0 / T8; tx <= (x0+vw)/T8; tx++ {
			k := g.At(tx, ty)
			if !wet(k) {
				continue
			}
			x, y := tx*T8, ty*T8
			if k == fall {
				for i := range T8 {
					h := hash(x+i, 0, 81)
					for j := range T8 {
						if q := (y + j - v.T*(5+h&3)/4 + h) & 31; q < 3 {
							v.Dot(x+i, y+j, 1, 1, px.Grey[7])
						} else if q < 12 || h&12 == 0 {
							v.Dot(x+i, y+j, 1, 1, px.Water[5])
						} else if h&12 == 4 {
							v.Dot(x+i, y+j, 1, 1, px.Water[3])
						}
					}
				}
				if g.At(tx, ty+1) != fall { // foam where it lands
					for i := range T8 {
						n := noise(x+i, v.T, 5, 82) / 40
						v.Dot(x+i, y+T8-n/2, 1, n, px.Grey[7])
					}
				}
				continue
			}
			h := hash(tx, ty, 83)
			if h&3 != 0 {
				continue
			}
			if s.Season == 3 && ty > 100 && ty < 140 && k == water { // ice near the banks
				v.Dot(x+h>>4&3, y+h>>6&7, 5, 1, px.Sea[6])
				continue
			}
			q := (v.T/6 + h>>3) & 31
			if q < 12 {
				n := min(q, 12-q)
				col := px.Water[3]
				if k == deep {
					col = px.Water[2]
				}
				v.Dot(x+h>>5&3+q/4, y+h>>7&7, n+1, 1, col)
			}
			if h&0x70 == 0 && s.Weather == Sunny && (v.T/5+h>>4)&63 < 4 { // the sun glitters
				v.Dot(x+h>>7&7, y+h>>10&7, 1, 1, px.Glow[4])
			}
			if s.Weather == Rain || s.Weather == Storm {
				if q = (v.T/3 + h) & 15; q < 4 {
					v.Dot(x+h>>6&7-q, y+h>>9&7, 1, 1, px.Water[5])
					v.Dot(x+h>>6&7+q, y+h>>9&7, 1, 1, px.Water[5])
				}
			}
		}
	}
	// foam: a line that runs up the sand and back
	for tx := x0 / T8; tx <= (x0+vw)/T8; tx++ {
		for ty := max(140, y0/T8-1); ty <= (y0+vh)/T8+1; ty++ {
			if g.At(tx, ty) == sand && wet(g.At(tx, ty+1)) {
				for i := range T8 {
					x := tx*T8 + i
					w := px.Sin(v.T/2+x/3)*3>>14 + px.Sin(v.T/3+x)>>14
					y := (ty+1)*T8 + 3 + w
					v.Dot(x, y, 1, 1, px.Water[5])
					if (x+v.T/9)&7 < 5 {
						v.Dot(x, y+3, 1, 1, px.Water[5])
					}
				}
			}
		}
	}
}

// sunShadows: every thing throws its outline on the ground, long in the morning and in the evening; at night the moon does it.
func (v *View) sunShadows(s *Scene) {
	h := s.Minute
	if h < 330 || h > 1170 {
		h = (h+720)%1440/2 + 390
	}
	skew := (750 - h) * 256 / 460 // to the left in the morning
	for i := range v.casters {
		v.S.SunShadow(v.casters[i], skew, 78)
	}
	if m := s.Minute; (s.Weather == Sunny || s.Weather == Windy) && m > 420 && m < 1100 { // shadows of clouds that drift by
		ox, oy := v.X>>4, v.Y>>4
		for y := 0; y < ViewH; y += 4 {
			for x := 0; x < ViewW; x += 4 {
				if n := noise(x+ox+s.T/5, (y+oy)*2, 210, 54); n > 184 {
					v.S.Dim(x, y, 4, 4, min((n-184)*7, 120))
				}
			}
		}
	}
}

// beams of light: the sun between the trees.
func (v *View) beams(p *Place, s *Scene) {
	h := &v.Hour
	if p.Side() != nil || s.Weather != Sunny && s.Weather != Windy {
		return
	}
	m := s.Minute
	if m < 350 || m > 1130 || m > 660 && m < 900 {
		return
	}
	trees := 0
	for i := range v.casters {
		if v.casters[i].P.H > 40 && v.casters[i].Deep < 12 {
			trees++
		}
	}
	if trees < 5 {
		return
	}
	a := min(trees-4, 8) * 7
	col := px.RGB(min(255, h.sun[0]*2), min(255, h.sun[1]*2), min(255, h.sun[2]*2))
	slope := 150
	v.S.Rays(v.X>>4, v.T, slope, col, a)
}

// Blot darkens a flat ellipse: the shadow right below somebody.
func (v *View) Blot(x, y, rx, ry, a int) {
	v.S.Shade(v.SX(x), v.SY(y), max(1, v.Len(rx)), max(1, v.Len(ry)), a)
	c := v.C
	sx, sy, u, w := v.SX(x), v.SY(y), max(1, v.Len(rx)), max(1, v.Len(ry))
	for j := -w; j <= w; j++ {
		for i := -u; i <= u; i++ {
			if X, Y := sx+i, sy+j; i*i*w*w+j*j*u*u <= u*u*w*w+u*w && X >= 0 && Y >= 0 && X < ViewW && Y < ViewH {
				q := &c.P[Y*ViewW+X]
				*q = px.Mix(*q, px.RGB(30, 26, 62), a)
			}
		}
	}
}
