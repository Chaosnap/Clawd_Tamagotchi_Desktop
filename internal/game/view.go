package game

import (
	"slices"
	"sort"
	"strings"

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
	Min     int // the minute of the sun, see solar
	Dark    int // how much lamps are needed
	draws   []drawn
	day     int // number of the day, for the age of animals
	casters []px.Caster
	lamps   []px.Lamp
	far     *px.Canvas // landscape behind places that are seen from the side
	rays    []int      // light below the surface of water
	soft    []uint32
	focus   int
	blur    int
	bloom   int
	Fancy   bool     // all of the light, or only the simple part
	later   []func() // beams that are drawn after the light
	panes   []px.Pane
	spills  []px.Pane // windows of houses at night, light falls out of them
	bays    []px.Bay
	blots   [][5]int
	air     Air
	sunlit  int                                  // how much sun there is, 0..256
	hung    func(id string, w, h int) *px.Canvas // gives the pictures in frames
	place   *Place
	found   int      // which pieces of the round door he has, a bit for each
	gauge   [4]int   // what the gauges in the die show
	hats    []string // what the neighbours wear today
	led     string   // what the boards of lights say
	minute  int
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
	Now     Air
	Bolt    int // ticks since the last flash of lightning
	BoltAt  int // where it was, 0..256
	T       int
	Phase   int // of the moon, 0..28
	Actors  []Drawable
	Fires   []Glow
	Flat    func(v *View) // things that lie on the ground
	Water   func(v *View) // what swims in water that is cut open
	Front   func(v *View) // things that fly, drawn over the lit picture
	Air     func(v *View) // rain, snow, fog, the same
}

// Glow is a light that does not belong to a thing; it stands on the ground at (X, Y), H above it.
type Glow struct {
	X, Y, R int
	Col     uint32
	A       int
	H       int
	Cone    int // what its shade does, see px.Lamp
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

// Body puts somebody who walks about into the picture: he takes one light for all of him, that of the row foot on which he stands.
func (v *View) Body(p *px.Pic, x, y, foot int, o px.Opt) {
	a, b, w, h := p.Bounds()
	a, b = a-p.AX, b-p.AY
	if o.Flip {
		a = -a - w + 1
	}
	o.Fig = v.S.Figure(v.SX(x+a)-1, v.SY(y+b)-1, v.SX(x+a+w)+1, v.SY(y+b+h)+1, v.SY(foot))
	v.Put(p, x, y, o)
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
	l := px.Lamp{X: v.SX(g.X), Y: v.SY(g.Y), H: v.Len(g.H), R: v.Len(g.R), Col: g.Col, A: g.A, Cone: g.Cone, Cast: cast && v.Fancy}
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
	v.casters = append(v.casters, px.Caster{P: p, X: v.SX(x), Y: v.SY(y), Lift: lift, Deep: deep, Flip: flip, Fresh: true, Solid: true})
}

// Blot darkens the ground right below somebody, rx and ry are the radii of the spot.
func (v *View) Blot(x, y, rx, ry, a int) { v.blots = append(v.blots, [5]int{x, y, rx, ry, a}) }

var litGlass = map[int]*px.Map{}
var dayGlass *px.Map                      // lamps that are off
var relief = map[*px.Sprite]bool{}        // things that are round: light models them
var leafy = map[*px.Sprite]bool{}         // and those that let some of it through
var blossoms = map[*px.Sprite]bool{}      // flowers of the meadow
var lengthwise = map[*px.Sprite]*px.Pic{} // fences that run away from the viewer, and how high they are: their shadow is a band

func init() {
	dayGlass = px.Swap(px.Glow[:5], []uint8{px.Wood[6], px.Wood[7], px.Gold[5], px.Gold[6], px.Wood[8]})
	warm := px.Ramps["pane"]
	for i, l := range [][]uint8{warm, {warm[1], warm[1], warm[2]}, {warm[0], warm[0], warm[0]}, {warm[0], warm[0], warm[1]}} {
		litGlass[i] = px.Swap(px.Ramps["glass"], l)
	}
	for _, n := range px.Names("n_") {
		q := px.Get(n)
		blossoms[q] = strings.HasPrefix(n, "n_flower") || strings.HasPrefix(n, "n_clover") || n == "n_lotus" || n == "n_lily"
		if len(q.Foot) == 4 || q.F[0].H > 9 {
			relief[q] = true
		}
		if q.Sway > 0 && q.F[0].H > 34 && !strings.HasSuffix(n, "_bare") && n != "n_dead" {
			leafy[q] = true
		}
	}
	for _, n := range []string{"y_wishtree", "y_xmastree"} {
		relief[px.Get(n)], leafy[px.Get(n)] = true, true
	}
	relief[px.Get("y_snowman")] = true
	q := px.Get("y_fence_v")
	p := *q.F[0]
	n := p.H - q.Foot[3] + 1
	p.P, p.H, p.AY = p.P[(p.H-n)*p.Stride:], n, n
	lengthwise[q] = &p
}

// Draw paints the place with everything in it, with light; Finish brings it to the screen.
func (v *View) Draw(s *Scene) {
	p, st := s.Place, v.S
	v.T, v.air = s.T, s.Now
	v.Min = solar(s.Minute, s.Season)
	v.Hour = hourOf(v.Min, &s.Now)
	h := &v.Hour
	h.moonlight(s.Phase)
	v.Dark = h.darkness()
	v.draws, v.casters, v.lamps, v.later, v.panes, v.spills, v.bays, v.blots = v.draws[:0], v.casters[:0], v.lamps[:0], v.later[:0], v.panes[:0], v.spills[:0], v.bays[:0], v.blots[:0]
	side := p.Side() != nil
	sx, sy, day := heaven(v.Min, ViewH)
	st.Zoom, st.Flat, st.Before, st.Plain, st.Hues = v.Zoom, 27, 16, !v.Fancy, p.House == nil
	st.High = 256 - sy*256/ViewH
	if st.Side = (ViewW/2 - sx) * 256 / 150; side { // the land is seen from the south, the sights from the north
		st.Side = -st.Side
	}
	st.Night = 0
	if !day {
		st.Night = 150
	}
	st.Heat = 0
	if !side {
		st.Heat = s.Now.Heat
	}
	st.OX, st.OY = v.X*v.Zoom>>8, v.Y*v.Zoom>>8
	st.Breeze = s.Now.gust(v.X>>4+80, v.Y>>4+40, s.T)/60 + px.Sin(s.T)>>13
	if side {
		st.Flat, st.Before = 40, 44
	}
	st.Tint = 92
	if p.House == nil { // lamps are amber out in the blue night; in rooms the colours of the things count
		st.Tint = 180
	}
	st.Begin(s.T)
	st.Amb, st.Sun = h.amb, h.sun
	v.sunlit = clamp((h.sun[0]+h.sun[1]+h.sun[2]-60)*256/220, 0, 256)
	if !day {
		v.sunlit = 0
	}
	v.blur, v.bloom, v.focus = 256, 200, ViewH/2+4
	switch {
	case p.House != nil:
		v.house(p, s)
		v.blur = 0
	case p.Spot != nil:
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
		if t.Hidden || t.Tag == "sunk" || t.X+f.W+90 < x0 || t.X-f.W-90 > x0+vw || t.Y-f.AY-t.Lift > y0+vh || t.Y+f.H-f.AY+90 < y0 {
			continue
		}
		v.At(t.Y+t.Z, func() { v.thing(t, s) })
	}
	for _, a := range s.Actors {
		x, y := a.Feet()
		if x > x0-60 && x < x0+vw+60 && y > y0-20 && y < y0+vh+90 {
			if q, ok := a.(*prop); ok && q.Far {
				y = -1000
			}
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
	if p.Spot != nil && p.Spot.Cut != nil {
		v.inWater(p, s)
	}
	v.shadows(p, s)
	for _, g := range s.Fires {
		v.Light(g, false, p.CellAt(g.X, g.Y))
	}
	if s.Bolt < 16 && s.Now.Storm > 0 && p.House == nil { // lightning lights the land from the side
		k := (16 - s.Bolt) * 11
		if s.Bolt/3&1 == 1 {
			k /= 3
		}
		for i, c := range [3]int{190, 206, 256} {
			st.Amb[i] += c * k >> 10
			st.Sun[i] += c * k >> 8
		}
	}
	// the strongest lamps throw shadows, but not too many of them
	sort.SliceStable(v.lamps, func(i, j int) bool { return v.lamps[i].R*v.lamps[i].A > v.lamps[j].R*v.lamps[j].A })
	n := 0
	for _, l := range v.lamps {
		if l.Cast {
			if n++; n > 6 || l.R < 24 || l.A < 30 {
				l.Cast = false
			}
		}
		st.Shine(l, v.casters)
	}
	for _, q := range v.panes {
		st.Window(q)
	}
	for i, q := range v.bays {
		q.Cast = i < 8
		st.Shines(q, v.casters)
	}
	for _, q := range v.spills { // and very faintly the bars of the windows
		st.Spill(q, v.Len(80), v.Len(60), v.Len(40))
	}
	st.Light()
	if p.House == nil && v.Fancy {
		if p.G != nil || p.Spot.Kind != "die" {
			st.Mirror(s.T, px.Mix(h.mid, h.low, 170), px.Mix(h.top, h.mid, 110), h.tone(), 190)
		}
		haze := 16 + s.Now.Fog*90>>8 + s.Now.Rain*40>>8 + s.Now.Snow*40>>8 // light hangs in wet air
		for _, l := range v.lamps {
			if l.A > 60 {
				st.Streak(l, s.T, min(l.A, 256))
			}
			if l.A > 40 {
				st.Halo(l.X, l.Y-l.H, l.R*3/4, l.Col, min(l.A, 300)*haze>>8)
			}
		}
	}
	if v.Fancy {
		if p.House != nil {
			for _, l := range v.lamps {
				st.Halo(l.X, l.Y-l.H, l.R/2, l.Col, min(l.A, 256)*20>>8)
			}
		}
		v.beams(p, s)
		for _, f := range v.later {
			f()
		}
	}
	if s.Front != nil {
		s.Front(v)
	}
	if s.Air != nil {
		st.Only = p.House != nil
		if p.Spot != nil && p.Spot.Cut != nil { // no rain below the surface
			st.Sink = clamp(v.SY(p.Spot.Cut.Top), 0, ViewH)
		}
		if st.Sink > 0 {
			s.Air(v)
		}
		st.Only, st.Sink = false, ViewH
	}
	st.Grade(h.contrast, h.dark, h.light)
}

// shadows lets everything darken the ground: right at its foot, and where it takes the sun away.
func (v *View) shadows(p *Place, s *Scene) {
	st, z := v.S, v.Zoom>>4
	if p.Spot != nil { // the sun is behind everything there
		st.Ask = -8 * z
	}
	for _, b := range v.blots {
		st.Contact(v.SX(b[0]), v.SY(b[1]), max(1, b[2]*z-3), b[3]*z/2, 6*z, min(b[4]*3, 200)) // close to his feet
	}
	for i := range v.casters {
		k := &v.casters[i]
		if k.Fresh || k.Lift > 6 {
			continue
		}
		rx, deep := k.P.W*z/2, k.Deep*z
		if k.Half > 0 {
			rx = k.Half * z
		}
		if k.Leafy {
			st.Contact(k.X, k.Y-2, 0, 0, k.P.W*z*5/8, 96) // little light from the sky comes below a tree
		}
		st.Contact(k.X, k.Y-deep/2, max(rx-3, 1), deep/2, min(7, 2+k.P.H/4)*z, min(120, 50+k.P.H*7)) // a tuft of grass does not make it as dark as a chest
	}
	skew, flat, q := slant(v.Min)
	switch {
	case p.House != nil:
		for _, c := range p.House.Cells {
			st.Room(v.SX(c.X), v.SY(c.Y), v.SX(c.X+c.W), v.SY(c.Y+c.H), v.SY(c.Floorline()), 26)
		}
		if len(v.panes) > 0 {
			k := v.panes[0]
			for _, c := range v.casters {
				if c.Lift < 4 {
					st.SunShadow(c, -k.Side*256/max(k.Drop, 1), -(4096 * 256 / max(k.Drop*st.Flat, 1)))
				}
			}
		}
	case p.Spot != nil:
		if v.sunlit > 20 && p.Spot.Kind != "die" {
			st.Until = v.SY(p.Spot.Line + p.Spot.Deep)
			for _, c := range v.casters {
				st.SunShadow(c, -skew, -(40 + q*q>>10)) // the sun is behind them
			}
		}
	default:
		if s.Bolt < 16 && s.Now.Storm > 0 {
			skew, flat = (128-s.BoltAt)*3, 70
		} else if h := v.Hour.sun; h[0]+h[1]+h[2] < 24 {
			break
		}
		for _, c := range v.casters {
			for d := 0; d == 0 || d < c.Deep-8; d += 5 { // houses are thick
				e := c
				e.Y -= d
				st.SunShadow(e, skew, flat)
			}
		}
		if v.sunlit > 130 && v.air.Cloud > 24 && v.air.Cloud < 200 { // shadows of clouds that drift by
			ox, oy, drift := v.X>>4, v.Y>>4, v.air.Blow>>7
			for y := 0; y < ViewH; y += 4 {
				for x := 0; x < ViewW; x += 4 {
					n := noise(x+ox-drift, (y+oy)*2, 200, 54)*3/4 + noise(x+ox-drift, (y+oy)*2, 60, 55)/4
					if n -= 196 - v.air.Cloud/2; n > 0 {
						st.Dim(x, y, 4, 4, min(n*6, (v.sunlit-130)*3/2, 165))
					}
				}
			}
		}
	}
	st.Settle()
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
		if blossoms[sp] { // under the snow
			return
		}
	}
	pic := sp.At(v.T + t.Phase)
	o := px.Opt{Flip: t.Flip, Map: t.Map}
	x, y := t.X, t.Y-t.Lift
	open := s.Place.House == nil
	if t.Thin > 0 {
		o.Alpha = 256 - t.Thin
	}
	if relief[sp] {
		o.Round = px.Round(pic)
	}
	if open && s.Season == 3 && v.air.White > 0 && len(sp.Foot) == 4 && sp.Use != "fire" {
		pic = capped(pic, 1+v.air.White/90)
	}
	if t.Shake > 0 {
		x += [4]int{1, 0, -1, 0}[t.Shake/3&3]
	}
	if s.Season == 2 && o.Map == nil && t.Phase&3 != 0 && sp.Sway > 0 && pic.H > 30 {
		o.Map = redLeaves[t.Phase&3-1]
	}
	lamp := len(sp.Light) > 0 && len(sp.Light[0]) > 3 && sp.Light[0][3] > 1
	on := v.wake(t, sp)
	home := on > 0 && t.houses(sp) && (t.Phase%16 != 3 || sp.Clear > 0) // somebody is in
	switch q := t.Piece; {                                              // lamps are off by day, and at night windows are lit
	case lamp && q == nil && on == 0:
		o.Map = dayGlass
	case (home || lamp && q == nil && t.Phase%16 != 3 && sp.Foot != nil) && sp.Clear == 0:
		o.Map = litGlass[t.Phase&1]
		if home && on < 200 { // it is just coming on, or only a small one burns
			o.Map = litGlass[2+b2i(on > 90)]
		}
	case lamp && q != nil && sp.Use == "lamp":
		if c := s.Place.CellAt(t.X, t.Y); q.Off || c != nil && c.Off {
			o.Map = dayGlass
		}
	}
	if home && v.Fancy {
		glass, a := px.Ramps["glass"], v.Dark*on>>8
		if s.Season == 3 && v.air.White > 90 {
			a = a * 180 >> 8 // snow is bright enough
		}
		if sp.Clear > 0 { // all of it is glass
			a = a * 180 >> 8
		} else {
			a = a * 5 >> 2
		}
		q := px.Pane{P: pic, X: v.SX(t.X), Y: v.SY(y), Flip: t.Flip, G0: glass[0], G1: glass[len(glass)-1], Line: v.SY(t.Y), Col: ember, A: a * 72 >> 8}
		v.spills = append(v.spills, q)
		for _, b := range v.S.Bays(pic, q.G0, q.G1) {
			if t.Flip {
				b.X = -b.X
			}
			b.X, b.Y, b.H, b.A, b.B, b.Col, b.P = q.X+v.Len(b.X), q.Line, v.Len(b.H+t.Lift), v.Len(b.A), v.Len(b.B), ember, a
			if b.X+b.A > -60 && b.X-b.A < ViewW+60 && b.Y > -60 && b.Y-b.H < ViewH+10 {
				v.bays = append(v.bays, b)
			}
		}
	}

	k := px.Caster{P: pic, X: v.SX(t.X), Y: v.SY(t.Y), Flip: t.Flip, Deep: 4, Leafy: leafy[sp]}
	if len(sp.Foot) == 4 {
		k.Deep, k.Half = sp.Foot[3], sp.Foot[2]/2
	}
	if t.Piece == nil && sp.Foot != nil && t.Lift == 0 {
		if post := lengthwise[sp]; post != nil {
			for d := 0; d < sp.Foot[3]; d += 2 {
				q := k
				q.P, q.Y, q.Deep = post, v.SY(t.Y-d), 2
				v.casters = append(v.casters, q)
			}
		} else {
			v.casters = append(v.casters, k)
		}
	} else if t.Piece != nil && sp.On == "" || sp.Sway > 0 && t.Lift == 0 {
		k.Deep, k.Lift = min(k.Deep, 10), t.Lift
		v.casters = append(v.casters, k)
	}
	switch {
	case sp.Glass > 0:
		v.window(t, pic, x, y, s)
	case sp.On == "rug":
		if !open {
			o.W, o.H = pic.W, pic.H/2
		}
		v.Flatly(func() { v.Put(pic, x, y, o) })
	case t.Pane != nil:
		v.Put(pic, x, y, o)
		t.Pane(v, t)
	default:
		lean := 0
		if sp.Sway > 0 && open {
			g := v.air.gust(t.X, t.Y, v.T)
			lean = g*pic.H/12 + px.Sin((v.T*(2+abs(g)/90)+t.X*2+t.Phase*3)/2)*(pic.H*(40+abs(g)))>>19 // 256 is a pixel
		}
		v.bend(pic, x, y, o, lean>>6)
	}
	if sp.Clear > 0 && home { // bulbs hang between the plants
		for _, l := range sp.Light {
			v.Dot(x+l[0], y+l[1]-6, 1, 5, px.Ink[2])
			v.Dot(x+l[0]-1, y+l[1]-1, 3, 2, px.Glow[2])
		}
	}
	v.thingLamps(t, sp, s, on)
}

var ember = px.RGB(255, 120, 34) // the light of lamps and windows at night: on green grass it becomes amber

// wake tells how bright the lamps of a thing burn, 0..256. They do not all come on at the same moment: street lamps go on one after the
// other, people turn on the light when it gets too dark for them, and late at night most of them leave only a small one on.
func (v *View) wake(t *Thing, sp *px.Sprite) int {
	if t.Piece != nil || sp.Use == "fire" {
		return 256
	}
	if !t.houses(sp) {
		return clamp((v.Dark-28-t.Phase%5*7)*256/14, 0, 256)
	}
	k := clamp((v.Dark-14-t.Phase*7%9*13)*256/14, 0, 256)
	if q := (v.Min + 720) % 1440; q < 1040 && sp.Clear == 0 { // from a quarter to twelve on
		k = k * (256 - clamp((q-705-t.Phase%7*14)*256/6, 0, 256)*150>>8) >> 8
	}
	return k
}

// houses tells whether it is a house in which somebody lives or works.
func (t *Thing) houses(sp *px.Sprite) bool {
	return t.Piece == nil && len(sp.Foot) == 4 && sp.Foot[2] > 30 && len(sp.Light) > 0
}

// bend draws a picture that the wind moves: its rows go to the side, the higher the further, like a branch. top: the way of the
// highest row in quarters of a pixel.
func (v *View) bend(p *px.Pic, x, y int, o px.Opt, top int) {
	n := clamp((abs(top)+2)/4, 0, 4)
	if n == 0 || p.H < 4 {
		v.Put(p, x, y, o)
		return
	}
	row := p.H
	for i := 0; i <= n; i++ { // from the foot up; piece i is moved by i pixels
		up := 0
		if i < n { // it ends at the height h with h*h*n = (i+1/2)*H*H
			up = p.H - isqrt(p.H*p.H*(2*i+1)/(2*n))
		}
		if up >= row {
			continue
		}
		q, e := *p, o
		q.P, q.H, q.AY = p.P[up*p.Stride:], row-up, p.AY-up
		if o.Round != nil {
			e.Round = o.Round[up*p.W:]
		}
		v.Put(&q, x+i*sgn(top), y, e)
		row = up
	}
}

type capKey struct {
	p *px.Pic
	n int
}

var caps = map[capKey]*px.Pic{}

// capped gives a picture with n pixels of snow on everything that looks up.
func capped(p *px.Pic, n int) *px.Pic {
	key := capKey{p, n}
	if q := caps[key]; q != nil {
		return q
	}
	o := px.NewPic(p.W, p.H, p.AX, p.AY)
	for y := range p.H {
		copy(o.P[y*o.Stride:(y+1)*o.Stride], p.P[y*p.Stride:y*p.Stride+p.W])
	}
	g0, g1 := px.Glow[0], px.Glow[len(px.Glow)-1]
	for x := range p.W {
		for y := 0; y < p.H; y++ {
			if p.Get(x, y) == 0 || p.Get(x, y-1) != 0 {
				continue
			}
			run := 0
			for p.Get(x, y+run) != 0 {
				run++
			}
			d := n - hash(x>>1, y>>2, 87)&1
			if run < 3 {
				d = min(d, 1)
			}
			for i := range min(d, run) {
				if c := p.Get(x, y+i); c >= g0 && c <= g1 {
					break
				}
				c := px.Grey[7]
				if i == d-1 && d > 1 {
					c = px.Grey[5]
				}
				o.P[(y+i)*o.Stride+x] = c
			}
			y += run
		}
	}
	caps[key] = o
	return o
}

// thingLamps lights the lamps of a thing.
func (v *View) thingLamps(t *Thing, sp *px.Sprite, s *Scene, on int) {
	if len(sp.Light) == 0 || t.Piece != nil && t.Piece.Off {
		return
	}
	d := v.Dark * on >> 8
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
	deep, share := 3, 256
	if t.houses(sp) && sp.Clear == 0 {
		deep, share = 7, 130 // before the wall of a house; the rest comes out of its windows
	}
	if room == nil && s.Season == 3 && v.air.White > 90 {
		share = share * 190 >> 8 // snow is bright enough
	}
	for i, l := range sp.Light {
		if len(l) < 5 {
			continue
		}
		lx := l[0]
		if t.Flip {
			lx = -lx
		}
		a, jx, cone := l[4]*share>>8, 0, 0
		if len(l) > 5 {
			cone = l[5]
		}
		if l[3] <= 1 { // fire flickers
			a = a * (226 + noise(v.T, t.Phase*9+i, 5, 1)/9) >> 8
			jx = noise(v.T, t.Phase*7+i, 7, 2)*3>>8 - 1
		}
		high, r := max(5, -l[1]), l[2]*5/2
		if s.Place.G != nil { // out in the night they reach further
			a, r = a*5/4, l[2]*3
		}
		col := px.Mix(px.Pal[px.Glow[l[3]]]&0xFFFFFF, px.RGB(255, 170, 84), 70)
		if room == nil && l[3] < 4 { // out there warm lamps are amber
			a, col = a*9/8, px.Mix(px.Pal[px.Glow[l[3]]]&0xFFFFFF, ember, 200)
		}
		if sp.Use == "fire" {
			a, r = a*3/2, r*9/8
			if room == nil {
				col = px.RGB(255, 112, 32)
			} else {
				col = px.RGB(255, 142, 62)
			}
		}
		v.Light(Glow{X: t.X + lx + jx, Y: t.Y + deep, R: r, Col: col, A: a * d * 6 >> 10, H: high + t.Lift, Cone: cone}, l[2] > 15, room)
	}
}

// ---- the ground seen from above

var gloss [256]uint8 // how much a colour of the ground mirrors when it is wet

func init() {
	for _, l := range [][]uint8{px.Stone, px.Grey} {
		for _, c := range l {
			gloss[c] = 120
		}
	}
	for _, c := range px.Wood {
		gloss[c] = 84
	}
	for _, l := range [][]uint8{px.Earth, px.Sand} {
		for _, c := range l {
			gloss[c] = 52
		}
	}
}

func (v *View) ground(p *Place, s *Scene) {
	c, st := v.C, v.S
	water0, water1 := px.Water[0], px.Water[len(px.Water)-1]
	grass0, grass1 := px.Grass[0], px.Grass[len(px.Grass)-1]
	q := &s.Now
	soak, pools, lies := q.Wet, q.Puddle > 24, 0
	if s.Season == 3 && q.Rain == 0 {
		soak, pools, lies = 0, false, max(0, q.White-110)*3/2 // snow covers the ways, too
	}
	dim := 256 - soak*58>>8
	// waves of wind in the grass, asked for every field of 8 x 8
	const fw = ViewW/8 + 2
	var wind [fw]int
	blow := q.Wind > 70 && s.Season != 3
	for y := range ViewH {
		py := y + v.Y>>4
		if blow && (y == 0 || py&7 == 0) {
			for i := range wind {
				x := v.X>>4&^7 + i*8
				wind[i] = abs(q.gust(x, py, v.T))
			}
		}
		row, wt := c.P[y*ViewW:(y+1)*ViewW], st.Wet[y*ViewW:(y+1)*ViewW]
		var pic *px.Pic
		var damp []uint8
		at := -1
		x0 := v.X >> 4
		for x := range row {
			qx := x + x0
			if k := qx >> 7; k != at {
				at = k
				pic = p.G.Chunk(k, py>>7)
				if pools || lies > 0 {
					damp = p.G.Damp(k, py>>7)
				}
			}
			i := pic.P[(py&127)<<7|qx&127]
			if i >= water0 && i <= water1 {
				wt[x] = 255
				row[x] = px.Pal[i]
				continue
			}
			if blow && i >= grass0 && i <= grass1 {
				if g := wind[(qx-x0&^7)>>3]; g > 90 { // blades that bow show their light side: short strokes, one for a field of 10 x 5
					row := fdiv(py, 5)
					u := qx + row&1*5
					n := hash(fdiv(u, 10), row, 212)
					if n&255 < (g-90)*2 && py-row*5 == n>>8%5 && mod(u, 10) >= n>>12&3 && mod(u, 10) < n>>12&3+3+n>>14&3 {
						i = px.Lighter[i]
					}
				}
			}
			k := px.Pal[i]
			if soak > 0 {
				k = px.Mix(0x301808, k, dim) & 0xFFFFFF
				if g := int(gloss[i]); g > 0 {
					wt[x] = uint8(g * soak >> 8)
					if pools && g > 40 {
						if n := int(damp[(py&127)<<7|qx&127]) + q.Puddle/5; n > 208 {
							wt[x] = 210
							k = px.Mix(k, px.Pal[px.Water[2]]&0xFFFFFF, 110) & 0xFFFFFF
						} else if n > 203 {
							k = px.Mix(k, 0x301808, 60) & 0xFFFFFF
						}
					}
				}
			} else if lies > 0 && gloss[i] > 0 {
				if n := lies - int(damp[(py&127)<<7|qx&127]); n > 6 {
					k = px.Pal[px.Grey[7]]
				} else if n > 0 {
					k = px.Pal[px.Grey[6]]
				}
			}
			row[x] = k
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
			if h&0x70 == 0 && v.sunlit > 120 && (v.T/5+h>>4)&63 < 4 { // the sun glitters
				v.Dot(x+h>>7&7, y+h>>10&7, 1, 1, px.Glow[4])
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

// beams of light: the sun between the trees.
func (v *View) beams(p *Place, s *Scene) {
	h := &v.Hour
	if p.Side() != nil || v.sunlit < 90 {
		return
	}
	m := v.Min
	if m < 350 || m > 1130 || m > 660 && m < 900 {
		return
	}
	trees := 0
	for i := range v.casters {
		if v.casters[i].Leafy {
			trees++
		}
	}
	mist := s.Now.Fog + s.Now.Wet/4
	if trees < 4 && mist < 60 {
		return
	}
	a := (min(trees, 10)*5 + mist/6) * v.sunlit >> 8
	col := px.RGB(min(255, h.sun[0]*2), min(255, h.sun[1]*2), min(255, h.sun[2]*2))
	slope := 150 // they fall away from the sun
	if v.S.Side < 0 {
		slope = -150
	}
	v.S.Rays(v.X>>4, v.T, slope, col, min(a, 90))
}
