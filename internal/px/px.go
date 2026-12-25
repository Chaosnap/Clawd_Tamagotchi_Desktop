// Package px draws the pictures of the game. A Pic is a picture of palette numbers (0: transparent), a Canvas is the screen in real
// colours. Light falls on a Canvas pixel by pixel; colours of the ramp "glow" shine by themselves.
package px

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"sort"
	"strconv"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/assets"
)

// Pic is a picture or a part of a sheet. (AX, AY) is the pixel that is put at the place where it is drawn.
type Pic struct {
	W, H, AX, AY, Stride int
	P                    []uint8
}

// Sprite is a named row of pictures. T is the number of ticks per picture. The other fields are what the art files tell about it.
type Sprite struct {
	Name  string
	F     []*Pic
	T     int
	Foot  []int   `json:"foot"`  // x, y, w, h of the ground that it blocks, from the anchor
	Light [][]int `json:"light"` // x, y, radius, colour number, strength, and what its shade does: 1 keeps it from going up, 2 lets it out above and below
	Top   []int   `json:"top"`   // x, y, w, h of a surface that carries small things
	Seat  []int   `json:"seat"`  // x, y where someone sits or lies
	Sway  int     `json:"sway"`  // moves in the wind
	Same  int     `json:"same"`  // an eye that is not mirrored
	Smoke []int   `json:"smoke"` // x, y of a chimney
	Door  []int   `json:"door"`  // x, y where one goes in
	On    string  `json:"on"`    // furniture: wall, rug, table; empty: floor
	Use   string  `json:"use"`   // furniture: what it is good for
	Glass int     `json:"window"`
	Clear int     `json:"clear"` // a house of glass: at night one looks into it
	Lamp  []int   `json:"lamp"`  // the turning light of a lighthouse
	Quilt int     `json:"blanket"`
	Whole int     `json:"whole"` // clothes that take the place of the body; 2: they have holes, the body is behind them
	Blind int     `json:"blind"` // something before the eyes; 2: only before the right one
	Under int     `json:"under"` // paint on the face, below the eyes
}

// Map exchanges colours.
type Map [256]uint8

// Colours of the palette, from dark to light.
var (
	Ink, Wood, Crab, Red, Orange, Gold, Green, Sea, Blue, Purple, Pink, Mint, Grey, Stone, Brick, Earth, Sand, Indigo []uint8
	Grass, Leaf, Pine, Bloom, Water, Glow                                                                             []uint8
	Ramps                                                                                                             = map[string][]uint8{}
	Pal                                                                                                               [256]uint32 // R, G<<8, B<<16, shine<<24
	Darker, Lighter                                                                                                   Map
	Same                                                                                                              Map
	sprites                                                                                                           = map[string]*Sprite{}
)

func init() {
	raw, err := assets.FS.ReadFile("gfx/atlas.json")
	if err != nil {
		panic(err)
	}
	var a struct {
		Ramps   map[string][2]int
		RGB     []string
		Glow    []int
		Sprites map[string]struct {
			Sprite
			S string  `json:"s"`
			F [][]int `json:"f"`
			T int     `json:"t"`
		}
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		panic(err)
	}
	for i := range Same {
		Same[i], Darker[i], Lighter[i] = uint8(i), uint8(i), uint8(i)
	}
	for i, h := range a.RGB {
		v, _ := strconv.ParseUint(h, 16, 32)
		Pal[i] = uint32(v>>16&255 | v&0xFF00 | v&255<<16)
	}
	for _, i := range a.Glow {
		Pal[i] |= 0xFF000000
	}
	for n, r := range a.Ramps {
		l := make([]uint8, r[1])
		for i := range l {
			l[i] = uint8(r[0] + i)
			if n != "glow" && i > 0 {
				Darker[l[i]], Lighter[l[i-1]] = l[i-1], l[i]
			}
		}
		Ramps[n] = l
	}
	for _, i := range Ramps["pane"] { // they show their own colour, but shine only a little
		Pal[i] |= 253 << 24
	}
	for n, p := range map[string]*[]uint8{"ink": &Ink, "wood": &Wood, "crab": &Crab, "red": &Red, "orange": &Orange, "gold": &Gold, "green": &Green, "sea": &Sea, "blue": &Blue, "purple": &Purple, "pink": &Pink, "mint": &Mint, "grey": &Grey,
		"stone": &Stone, "brick": &Brick, "earth": &Earth, "sand": &Sand, "indigo": &Indigo, "grass": &Grass, "leaf": &Leaf, "pine": &Pine, "bloom": &Bloom, "water": &Water, "glow": &Glow} {
		if *p = Ramps[n]; *p == nil {
			panic("no ramp " + n)
		}
	}
	sheets := map[string]*image.Paletted{}
	for n, s := range a.Sprites {
		im := sheets[s.S]
		if im == nil {
			b, err := assets.FS.ReadFile("gfx/" + s.S + ".png")
			if err != nil {
				panic(err)
			}
			i, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				panic(err)
			}
			im = i.(*image.Paletted)
			sheets[s.S] = im
		}
		o := s.Sprite
		o.Name, o.T = n, max(s.T, 1)
		for _, f := range s.F {
			o.F = append(o.F, &Pic{W: f[2], H: f[3], AX: f[4], AY: f[5], Stride: im.Stride, P: im.Pix[f[1]*im.Stride+f[0]:]})
		}
		sprites[n] = &o
	}
}

// Has tells whether there is a sprite of this name.
func Has(name string) bool { return sprites[name] != nil }

// Get gives a sprite; a wrong name is a mistake in the program.
func Get(name string) *Sprite {
	if s := sprites[name]; s != nil {
		return s
	}
	panic("no sprite " + name)
}

// Names lists all sprites that begin with a prefix.
func Names(prefix string) (l []string) {
	for n := range sprites {
		if len(n) >= len(prefix) && n[:len(prefix)] == prefix {
			l = append(l, n)
		}
	}
	sort.Strings(l)
	return
}

// At gives the picture for a time in ticks.
func (s *Sprite) At(t int) *Pic {
	if len(s.F) == 1 {
		return s.F[0]
	}
	return s.F[(t/s.T%len(s.F)+len(s.F))%len(s.F)]
}

// Swap makes a map that puts ramp b in the place of ramp a; pairs follow each other.
func Swap(pairs ...[]uint8) *Map {
	m := Same
	for i := 0; i+1 < len(pairs); i += 2 {
		m.Swap(pairs[i], pairs[i+1])
	}
	return &m
}

// Swap puts ramp b in the place of ramp a.
func (m *Map) Swap(a, b []uint8) *Map {
	for i, c := range a {
		m[c] = b[(i*(len(b)-1)*2+len(a)-1)/max(1, 2*(len(a)-1))]
	}
	return m
}

// After gives the map that first does a, then m.
func (m *Map) After(a *Map) *Map {
	o := Map{}
	for i := range o {
		o[i] = m[a[i]]
	}
	return &o
}

// ---- pictures of palette numbers

// NewPic makes an empty picture with its anchor at (ax, ay).
func NewPic(w, h, ax, ay int) *Pic {
	return &Pic{W: w, H: h, AX: ax, AY: ay, Stride: w, P: make([]uint8, w*h)}
}

// Clear empties a picture that owns its pixels.
func (p *Pic) Clear() { clear(p.P) }

// Get reads a pixel, 0 outside; x and y count from the corner.
func (p *Pic) Get(x, y int) uint8 {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return 0
	}
	return p.P[y*p.Stride+x]
}

// Set writes a pixel; x and y count from the anchor.
func (p *Pic) Set(x, y int, c uint8) {
	x, y = x+p.AX, y+p.AY
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.P[y*p.Stride+x] = c
	}
}

// Rect fills a rectangle; x and y count from the anchor.
func (p *Pic) Rect(x, y, w, h int, c uint8) {
	x, y = x+p.AX, y+p.AY
	x1, y1 := min(x+w, p.W), min(y+h, p.H)
	x, y = max(x, 0), max(y, 0)
	for ; y < y1; y++ {
		for i := x; i < x1; i++ {
			p.P[y*p.Stride+i] = c
		}
	}
}

// Opt says how a picture is drawn. The zero value draws it as it is.
type Opt struct {
	Map    *Map     // exchanged colours
	Flip   bool     // mirrored left to right
	Upside bool     // mirrored top to bottom
	W, H   int      // size, 0: its own
	Alpha  int      // 1..255: translucent, 0: solid
	Tint   uint32   // colour mixed in
	TintA  int      // how much of it, 0..255
	Cut    int      // rows left out at the bottom
	Dither int      // 1..15: only so many of 16 pixels
	Shine  bool     // does not take light
	Lit    int      // 1..253: at least so much light falls on it
	Round  []uint16 // its shape, see Round
	Fig    uint8    // the number of a figure that is lit as a whole, see Stage.Figure
}

// Put draws q into p, its anchor at (x, y) counted from the anchor of p.
func (p *Pic) Put(q *Pic, x, y int, o Opt) {
	w, h := q.W, q.H
	if o.W > 0 {
		w = o.W
	}
	if o.H > 0 {
		h = o.H
	}
	ax, ay := q.AX*w/q.W, q.AY*h/q.H
	if o.Flip {
		ax = w - 1 - ax
	}
	x, y = x+p.AX-ax, y+p.AY-ay
	for j := max(0, -y); j < h-o.Cut && y+j < p.H; j++ {
		sy := j * q.H / h
		if o.Upside {
			sy = q.H - 1 - sy
		}
		src, dst := q.P[sy*q.Stride:], p.P[(y+j)*p.Stride:]
		for i := max(0, -x); i < w && x+i < p.W; i++ {
			sx := i
			if w != q.W {
				sx = i * q.W / w
			}
			if o.Flip {
				sx = q.W - 1 - sx
			}
			if v := src[sx]; v != 0 {
				if o.Map != nil {
					v = o.Map[v]
				}
				dst[x+i] = v
			}
		}
	}
}

// Turned gives the picture turned by a (256 is a whole turn) round (cx, cy), counted from the anchor.
func (p *Pic) Turned(a, cx, cy int) *Pic {
	if a&255 == 0 {
		return p
	}
	o := NewPic(p.W, p.H, p.AX, p.AY)
	s, c := Sin(a), Sin(a+64)
	cx, cy = (cx+p.AX)*2+1, (cy+p.AY)*2+1
	for y := range o.H {
		for x := range o.W {
			dx, dy := x*2+1-cx, y*2+1-cy
			sx, sy := (dx*c+dy*s)>>14+cx, (dy*c-dx*s)>>14+cy
			if sx >= 0 && sy >= 0 && sx>>1 < p.W && sy>>1 < p.H {
				o.P[y*o.Stride+x] = p.P[sy>>1*p.Stride+sx>>1]
			}
		}
	}
	return o
}

// Bounds gives the smallest rectangle that holds all pixels, from the corner.
func (p *Pic) Bounds() (x0, y0, w, h int) {
	x0, y0 = p.W, p.H
	x1, y1 := -1, -1
	for y := range p.H {
		for x, v := range p.P[y*p.Stride : y*p.Stride+p.W] {
			if v != 0 {
				x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return 0, 0, 0, 0
	}
	return x0, y0, x1 - x0 + 1, y1 - y0 + 1
}

var sine [65]int

// Sin of a, 256 is a whole turn, the result is times 16384. Whole numbers only, so it is the same everywhere.
func Sin(a int) int {
	if sine[64] == 0 {
		// x in quarter turns times 2^14; sin by the series 1.5706x - 0.6432x^3 + 0.0727x^5
		for i := range sine {
			x := i << 8
			x2 := x * x >> 14
			sine[i] = x * (25733 - x2*(10538-x2*1191>>14)>>14) >> 14
		}
		sine[64] = 16384
	}
	a &= 255
	switch {
	case a <= 64:
		return sine[a]
	case a <= 128:
		return sine[128-a]
	case a <= 192:
		return -sine[a-128]
	}
	return -sine[256-a]
}

// Cos of a, like Sin.
func Cos(a int) int { return Sin(a + 64) }
