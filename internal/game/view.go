package game

import (
	"slices"
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The world is drawn on 320 x 180 pixels and doubled on the screen of 640 x 360, where the texts are written in fine letters.
const (
	ViewW, ViewH = 320, 180
	W, H         = 640, 360
)

// Weather is what falls from the sky.
type Weather int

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
	C      *px.Canvas
	L      *px.Light
	X, Y   int // upper left corner of the picture in the place
	shade  []uint8
	t      int
	draws  []drawn
	Frozen bool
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
	Actors  []Drawable
	Lamps   bool // the lamps are switched on, whatever the hour
	Tide    int  // -8..8
	Fires   []Glow
}

// Glow is a light that does not belong to a thing.
type Glow struct {
	X, Y, R int
	Col     uint32
	A       int
}

// Drawable is somebody who walks about between the things.
type Drawable interface {
	Feet() (x, y int)
	Draw(v *View)
}

func newView() *View {
	return &View{C: px.NewCanvas(ViewW, ViewH), L: px.NewLight(ViewW, ViewH), shade: make([]uint8, ViewW*ViewH)}
}

// daylight by the hour: the colour in which everything is seen.
var daylight = [][4]int{{0, 74, 80, 140}, {260, 78, 84, 142}, {330, 150, 124, 150}, {390, 236, 190, 170}, {460, 255, 244, 226}, {600, 255, 255, 255}, {930, 255, 255, 250}, {1020, 255, 236, 200}, {1090, 250, 186, 142}, {1140, 196, 134, 146}, {1200, 122, 104, 150}, {1290, 82, 86, 144}, {1440, 74, 80, 140}}

func dayLight(min int, w Weather) (r, g, b int) {
	i := sort.Search(len(daylight), func(i int) bool { return daylight[i][0] > min%1440 })
	a, c := daylight[i-1], daylight[min0(i, len(daylight)-1)]
	n, t := max(1, c[0]-a[0]), min%1440-a[0]
	r, g, b = a[1]+(c[1]-a[1])*t/n, a[2]+(c[2]-a[2])*t/n, a[3]+(c[3]-a[3])*t/n
	switch w {
	case Cloudy, Fog:
		r, g, b = r*226/256, g*232/256, b*240/256
	case Rain, Snow:
		r, g, b = r*186/256, g*200/256, b*222/256
	case Storm:
		r, g, b = r*140/256, g*152/256, b*188/256
	}
	return
}

func min0(a, b int) int { return min(a, b) }

// Dark tells how much the lamps are needed, 0..256.
func Dark(min int, w Weather) int {
	r, g, b := dayLight(min, w)
	return clamp((620-r-g-b)*256/260, 0, 256)
}

// Aim puts the camera so that a point is in the middle, but shows nothing outside.
func (v *View) Aim(p *Place, x, y int) {
	v.X, v.Y = x-ViewW/2, y-ViewH/2
	if p.W > ViewW {
		v.X = clamp(v.X, 0, p.W-ViewW)
	} else {
		v.X = (p.W - ViewW) / 2
	}
	if p.H > ViewH {
		v.Y = clamp(v.Y, 0, p.H-ViewH)
	} else {
		v.Y = (p.H - ViewH) / 2
	}
}

// At runs f when everything further back is drawn.
func (v *View) At(y int, f func()) { v.draws = append(v.draws, drawn{y, f}) }

var litGlass = map[int]*px.Map{}

func init() {
	for i, l := range [][]uint8{{px.Glow[1], px.Glow[2], px.Glow[3]}, {px.Glow[2], px.Glow[2], px.Glow[3]}} {
		litGlass[i] = px.Swap(px.Ramps["glass"], l)
	}
}

// Draw paints the place with everything in it.
func (v *View) Draw(s *Scene) {
	p, c := s.Place, v.C
	v.t = s.T
	v.draws = v.draws[:0]
	dark := Dark(s.Minute, s.Weather)
	out := p.Room == nil
	if out {
		r, g, b := dayLight(s.Minute, s.Weather)
		v.L.Reset(r, g, b)
		v.ground(p, s)
	} else {
		c.Fill(px.Pal[px.Ink[0]])
		v.room(p, s, dark)
	}

	// what can be seen: the things are in the order of their feet
	first := sort.Search(len(p.Things), func(i int) bool { return p.Things[i].Y+p.Things[i].Z >= v.Y-210 })
	var seen []*Thing
	for _, t := range p.Things[first:] {
		if t.Y+t.Z > v.Y+ViewH+p.tall+4 {
			break
		}
		if !t.Hidden && v.sees(t) {
			seen = append(seen, t)
		}
	}
	if out {
		v.shadows(seen, s)
	}
	for _, t := range seen {
		v.At(t.Y+t.Z, func() { v.thing(t, s, dark) })
	}
	for _, a := range s.Actors {
		x, y := a.Feet()
		if x > v.X-60 && x < v.X+ViewW+60 && y > v.Y-20 && y < v.Y+ViewH+90 {
			v.At(y, func() { a.Draw(v) })
		}
	}
	slices.SortStableFunc(v.draws, func(a, b drawn) int { return a.y - b.y })
	for i := range v.draws {
		v.draws[i].f()
	}
	for _, g := range s.Fires {
		v.L.Lamp(g.X-v.X, g.Y-v.Y, g.R, g.Col, g.A, true)
	}
}

func (v *View) sees(t *Thing) bool {
	f := t.S.F[0]
	return t.X+f.W > v.X && t.X-f.W < v.X+ViewW && t.Y-f.AY-t.Lift < v.Y+ViewH && t.Y+f.H-f.AY > v.Y
}

// thing draws one of them and lights its lamps.
func (v *View) thing(t *Thing, s *Scene, dark int) {
	sp := t.S
	if s.Season == 3 {
		if b := bareSprite[sp]; b != nil {
			sp = b
		}
	}
	pic := sp.At(v.t + t.Phase)
	o := px.Opt{Flip: t.Flip, Map: t.Map}
	x, y := t.X-v.X, t.Y-v.Y-t.Lift
	if t.Shake > 0 {
		x += [4]int{1, 0, -1, 0}[t.Shake/3&3]
	}
	if s.Season == 2 && o.Map == nil && t.Phase&3 != 0 && sp.Sway > 0 && pic.H > 30 {
		o.Map = redLeaves[t.Phase&3-1]
	}
	lit := dark > 90 && t.Phase%16 != 3
	if lit && len(sp.Light) > 0 && sp.Foot != nil {
		o.Map = litGlass[t.Phase&1]
	}
	if t.S.Glass > 0 && dark < 60 {
		o.Shine = false
	}
	if t.S.Sway > 0 && pic.H > 12 && s.Weather != Fog { // the wind moves the top by a pixel
		w := px.Sin((v.t*(1+int(s.Weather)/3)+t.X*2+t.Phase*3)/3) >> 13
		if w != 0 && pic.H > 20 {
			v.sway(pic, x, y, w, o)
			v.lamps(t, sp, x, y, dark)
			return
		}
	}
	v.C.Draw(pic, x, y, o)
	v.lamps(t, sp, x, y, dark)
}

// sway draws the upper half moved to the side.
func (v *View) sway(p *px.Pic, x, y, w int, o px.Opt) {
	n := p.H * 45 / 100
	a, b := *p, *p
	a.H = n
	b.P, b.H, b.AY = p.P[n*p.Stride:], p.H-n, p.AY-n
	v.C.Draw(&b, x, y, o)
	v.C.Draw(&a, x+w, y, o)
}

func (v *View) lamps(t *Thing, sp *px.Sprite, x, y, dark int) {
	if dark < 20 && sp.On == "" && t.Piece == nil {
		return
	}
	if t.Piece != nil && t.Piece.Off {
		return
	}
	for i, l := range sp.Light {
		if len(l) < 5 {
			continue
		}
		lx := l[0]
		if t.Flip {
			lx = -lx
		}
		f := 256
		if l[3] <= 1 { // fire flickers
			f = 236 + noise(v.t, t.Phase*9+i, 5, 1)/12
		}
		d := dark
		if t.Piece != nil {
			d = max(dark, 120)
		}
		v.L.Lamp(x+lx, y+l[1], l[2], px.Pal[px.Glow[l[3]]], l[4]*d>>8*f>>8, l[1] > -14)
	}
}

// ---- the ground

func (v *View) ground(p *Place, s *Scene) {
	c := v.C
	for cy := v.Y / chunkSize; cy <= (v.Y+ViewH-1)/chunkSize; cy++ {
		for cx := v.X / chunkSize; cx <= (v.X+ViewW-1)/chunkSize; cx++ {
			c.Draw(p.G.Chunk(cx, cy), cx*chunkSize-v.X, cy*chunkSize-v.Y, px.Opt{})
		}
	}
	v.waves(p, s)
}

// waves moves the water: short strokes that come and go, falling water, foam on the beach.
func (v *View) waves(p *Place, s *Scene) {
	g, c := p.G, v.C
	for ty := v.Y / T8; ty <= (v.Y+ViewH)/T8; ty++ {
		for tx := v.X / T8; tx <= (v.X+ViewW)/T8; tx++ {
			k := g.At(tx, ty)
			if !wet(k) {
				continue
			}
			x, y := tx*T8-v.X, ty*T8-v.Y
			if g.At(tx-1, ty) == cliff || g.At(tx+1, ty) == cliff || g.At(tx-3, ty) == cliff && g.At(tx+3, ty) == cliff { // a waterfall
				for i := range T8 {
					h := hash(tx*T8+i, 0, 81)
					for j := range T8 {
						if q := (ty*T8 + j - v.t*3/4*(2+h&1)/2 + h) & 15; q < 4 {
							c.Set(x+i, y+j, px.Water[5])
						} else if q < 9 {
							c.Set(x+i, y+j, px.Water[4])
						}
					}
				}
				continue
			}
			h := hash(tx, ty, 83)
			if h&3 != 0 {
				continue
			}
			if s.Season == 3 && ty > 100 && ty < 140 && k == water { // ice near the banks
				c.Rect(x+h>>4&3, y+h>>6&7, 5, 1, px.Sea[6])
				continue
			}
			q := (v.t/6 + h>>3) & 31
			if q < 12 {
				n := min(q, 12-q)
				col := px.Water[3]
				if k == deep {
					col = px.Water[2]
				}
				c.Rect(x+h>>5&3+q/4, y+h>>7&7, n+1, 1, col)
			}
			if s.Weather == Rain || s.Weather == Storm {
				if q = (v.t/3 + h) & 15; q < 4 {
					c.Rect(x+h>>6&7-q, y+h>>9&7, 1, 1, px.Water[5])
					c.Rect(x+h>>6&7+q, y+h>>9&7, 1, 1, px.Water[5])
				}
			}
		}
	}
	// foam: a line that runs up the sand and back
	for tx := v.X / T8; tx <= (v.X+ViewW)/T8; tx++ {
		for ty := max(140, v.Y/T8-1); ty <= (v.Y+ViewH)/T8+1; ty++ {
			if g.At(tx, ty) == sand && wet(g.At(tx, ty+1)) {
				for i := range T8 {
					x := tx*T8 + i
					w := px.Sin(v.t/2+x/3)*3>>14 + px.Sin(v.t/3+x)>>14
					y := (ty+1)*T8 + 3 + w
					c.Set(x-v.X, y-v.Y, px.Water[5])
					if (x+v.t/9)&7 < 5 {
						c.Set(x-v.X, y+3-v.Y, px.Water[5])
					}
				}
			}
		}
	}
}

// shadows: every thing throws its outline on the ground, long in the morning and in the evening.
func (v *View) shadows(l []*Thing, s *Scene) {
	h := s.Minute
	if h < 330 || h > 1170 || s.Weather >= Rain && s.Weather <= Fog {
		h = 760
	}
	skew := (750 - h) * 256 / 460 // to the left in the afternoon
	flat := 70
	clear(v.shade)
	for _, t := range l {
		if t.S.Foot == nil && t.S.Sway == 0 || t.Lift > 0 {
			continue
		}
		sp := t.S
		if s.Season == 3 {
			if b := bareSprite[sp]; b != nil {
				sp = b
			}
		}
		p := sp.At(v.t + t.Phase)
		n := p.AY * flat >> 8
		for j := -1; j <= n; j++ {
			up := max(0, j) * 256 / flat
			sy := p.AY - 1 - up
			y := t.Y - j - v.Y
			if sy < 0 || sy >= p.H || y < 0 || y >= ViewH {
				continue
			}
			row := p.P[sy*p.Stride : sy*p.Stride+p.W]
			x0 := t.X - p.AX - v.X - up*skew>>8 + 1
			if t.Flip {
				x0 = t.X - (p.W - 1 - p.AX) - v.X - up*skew>>8 + 1
			}
			for i := range row {
				k := i
				if t.Flip {
					k = p.W - 1 - i
				}
				if x := x0 + i; row[k] != 0 && x >= 0 && x < ViewW {
					v.shade[y*ViewW+x] = 1
				}
			}
		}
	}
	a := 72
	if s.Weather != Sunny && s.Weather != Windy {
		a = 40
	}
	col := px.RGB(38, 36, 74)
	for i, m := range v.shade {
		if m != 0 {
			v.C.P[i] = px.Mix(v.C.P[i], col, a)
		}
	}
}

// Blot darkens a flat ellipse: the shadow of somebody.
func (v *View) Blot(x, y, rx, ry int) {
	c := v.C
	for j := -ry; j <= ry; j++ {
		for i := -rx; i <= rx; i++ {
			if u, w := x+i-v.X, y+j-v.Y; i*i*ry*ry+j*j*rx*rx <= rx*rx*ry*ry+rx*ry && u >= 0 && w >= 0 && u < ViewW && w < ViewH {
				q := &c.P[w*ViewW+u]
				*q = px.Mix(*q, px.RGB(38, 36, 74), 80)
			}
		}
	}
}

// Double copies the picture of the world to the screen, every pixel 2 x 2.
func (v *View) Double(c *px.Canvas) {
	for y := range ViewH {
		src := v.C.P[y*ViewW : (y+1)*ViewW]
		a := c.P[y*2*W : (y*2+1)*W]
		for x, p := range src {
			p &= 0xFFFFFF
			a[x*2], a[x*2+1] = p, p
		}
		copy(c.P[(y*2+1)*W:(y*2+2)*W], a)
	}
}
