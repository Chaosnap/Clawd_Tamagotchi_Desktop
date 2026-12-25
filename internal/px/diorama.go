package px

import (
	"cmp"
	"math"
	"slices"
)

// A Diorama is a small stage with depth, like a theatre in a box: flat pictures stand upright on a ground that is seen in perspective,
// and lamps stand between them. Light is worked out for every pixel of the ground and of the pictures. Shadows are the silhouettes of
// what stands between a lamp and that pixel: sharp where they begin, softer the further they fall. What never moves is lit once; what
// moves is laid into that light again in every picture.
//
// The ground is drawn on a grid of 320 x 180, the result is twice as fine. X goes to the right, Y up and Z away from us, all in pixels of
// the pictures; the eye is eyeUp above the ground and looks at the row eyeRow.
type Diorama struct {
	Edge  int        // the first row of the ground
	Amb   [3]float32 // light from everywhere, 1: colours as they are
	Moon  Beam
	Lamps []*Flame
	Cards []*Card // what never moves
	Cast  []*Card // who moves
	Back  *Canvas // what is seen behind the ground, 640 wide
	G     *Canvas // the picture before its light spreads, 640 x 360
	Cam   float32 // the eye stands so far to the right
	Fade  int     // 0: black .. 256
	Plain bool    // without shadows of what moves, and without glow
	Veil  uint32  // the colour that lies behind words
	Hush  int     // how much of it can be seen, 0..256
	veil  []uint8 // where it lies, for four pixels of the screen

	soil, own   []uint32
	gloss       []uint8
	rest, touch []float32 // little light comes to where things stand; the same with those who move
	box         [4]int
	moon, mvis  []float32
	mbox        [4]int
	gleam       []float32
	order       []*Card
	shapes      map[shapeKey]*shape
	glow, work  []int32 // 160 x 90
	tight       []int32
	wide, wwork []int32 // 80 x 45
	lut         [3][256]uint8
	thin        [256]int32
	edge        []uint16
}

const (
	boxW, boxH = 320, 180
	eyeRow     = 77.0
	eyeUp      = 36.0
	eyeFar     = 240.0 // so far away a pixel of a picture is a pixel of the grid
	margin     = 16    // columns of the ground beyond the picture, for an eye that moves
	soilW      = boxW + 2*margin
	hem        = 8 // room round a silhouette, for its softness
)

// Beam is light from far away. (X, Y, Z) points to where it comes from and has the length 1.
type Beam struct {
	X, Y, Z float32
	Col     [3]float32 // 0..1
	Floor   float32    // how much of it lies on the ground
	On      float32    // how much of it things take that stand upright
	Spec    float32    // how much of it smooth ground mirrors
}

// Flame is a lamp.
type Flame struct {
	X, Y, Z float32
	Col     [3]float32 // 0..1
	A, R    float32    // how strong it is and how far it reaches
	Size    float32    // a large flame makes soft shadows
	Soft    bool       // it throws none
	Spec    float32    // how much of it smooth ground mirrors
	Now     float32    // how bright it is at this moment, 1: as always
	floor   []float32
	gleam   []float32
	vis     []float32
	box     [4]int
}

// How light falls on a card.
const (
	CardThing = iota // it is flat
	CardBody         // a little round, with an edge of light
	CardWall         // takes light from all sides
	CardTent         // a lamp shines through it from inside
)

// Card is a picture that stands upright.
type Card struct {
	Pic  *Pic
	More []*Pic // further pictures of something that moves in its place
	Flip bool
	X, Z float32
	N    int     // a pixel of it is N x N on the screen
	Lift float32 // it is so many of its pixels above the ground, or below the water
	Clip bool    // only what is higher than Line above the ground can be seen: he stands in water or behind a counter
	Line int
	Kind int
	T    int     // ticks for each picture, if there are more
	Thin bool    // throws no shadow
	Less float32 // so much of the light of lamps does not reach it, 0..1
	Near float32 // the same for lamps that hang on it
	Lamp *Flame  // the lamp that makes its lights shine; nil: they always do
	Live bool    // its picture is painted anew all the time
	Hide bool
	Draw func() // draws itself instead

	s     *shape
	f     int // which of its pictures is shown
	faces [][]uint8
	mine  shape
	lit   [][]float32
	vis   [][]float32
	boxes [][4]int
	moon  []float32
	out   []uint32
}

type shapeKey struct {
	p    *Pic
	flip bool
}

// shape is a picture made ready: cropped, turned round if need be, and its silhouette in five degrees of softness.
type shape struct {
	w, h, ax, ay int
	p            []uint8
	sw, sh       int
	soft         [5][]uint8
	tmp          []uint8
}

// NewDiorama makes an empty stage; the ground begins at the row edge.
func NewDiorama(edge int) *Diorama {
	n := soilW * (boxH - edge)
	d := &Diorama{Edge: edge, Back: NewCanvas(2*boxW, 2*boxH), G: NewCanvas(2*boxW, 2*boxH), Fade: 256, Hush: 256, shapes: map[shapeKey]*shape{}}
	d.soil, d.own, d.gloss = make([]uint32, n), make([]uint32, n), make([]uint8, n)
	d.glow, d.work, d.tight = make([]int32, 160*90*3), make([]int32, 160*90*3), make([]int32, 160*90*3)
	d.wide, d.wwork = make([]int32, 80*45*3), make([]int32, 80*45*3)
	d.veil, d.edge = make([]uint8, boxW*boxH), make([]uint16, boxW*boxH)
	for y := range boxH {
		for x := range boxW { // dark towards the corners, and below, where the words are
			u, v := (float64(2*x)-320)/410, (float64(2*y)-186)/250
			k := min(max(1.10-(u*u+v*v)*.40, .36), 1.04)
			if y > 143 {
				k *= 1 - .42*min(max((float64(2*y)-286)/56, 0), 1)
			}
			d.edge[y*boxW+x] = uint16(k * 256)
		}
	}
	for v := range 256 {
		q := float64(v)
		o := q + (q*q*(765-2*q)/65025-q)*.24
		for i, k := range [3][2]float64{{1.02, 2}, {1, 0}, {.98, 7}} {
			d.lut[i][v] = uint8(min(max(o*k[0]+k[1], 0), 255))
		}
		d.thin[v] = int32(256 * (1 - .90*min(max((q-80)/130, 0), 1)))
	}
	return d
}

// scaleAt tells how large things are on a row of the ground.
func scaleAt(row int) float32 { return (float32(row) + .5 - eyeRow) / eyeUp }

// Place gives the point of the ground that is seen at a column and a row of the picture.
func Place(col, row float32) (x, z float32) {
	z = eyeFar * eyeUp / (row - eyeRow)
	return (col - boxW/2) * z / eyeFar, z
}

// Seen is the opposite of Place: where on the picture, 640 wide, a point is that lies y above the ground.
func (d *Diorama) Seen(x, y, z float32) (sx, sy int) {
	return int(math.Round(float64(boxW+x*2*eyeFar/z))) + d.Shift(z), int(math.Round(float64(2 * (eyeRow + eyeFar*(eyeUp-y)/z))))
}

// Shift tells how far the moving eye pushes something at the distance z to the side, in pixels of the screen.
func (d *Diorama) Shift(z float32) int { return -int(math.Round(float64(2 * d.Cam * eyeFar / z))) }

// Ground asks for the colour of every point of the ground, for how smooth it is, 0..255, and for a light that it has of itself.
func (d *Diorama) Ground(f func(x, z, k float32) (col uint32, gloss int, own uint32)) {
	Bands(d.Edge, boxH, 1, func(ya, yb int) {
		for r := ya; r < yb; r++ {
			k := scaleAt(r)
			for g := range soilW {
				i := (r-d.Edge)*soilW + g
				c, s, o := f((float32(g)+.5-margin-boxW/2)/k, eyeFar/k, k)
				d.soil[i], d.gloss[i], d.own[i] = c, uint8(s), o
			}
		}
	})
}

// Own changes the light that some points of the ground have of themselves, on every step-th row, beginning with the row from.
func (d *Diorama) Own(from, step int, f func(x, z, k float32, was uint32) uint32) {
	for r := d.Edge + from%step; r < boxH; r += step {
		k := scaleAt(r)
		row := d.own[(r-d.Edge)*soilW : (r-d.Edge+1)*soilW]
		for g := range row {
			if row[g] != 0 {
				row[g] = f((float32(g)+.5-margin-boxW/2)/k, eyeFar/k, k, row[g])
			}
		}
	}
}

// Shade lays a soft dark spot behind words, a: 0..1.
func (d *Diorama) Shade(cx, cy, rx, ry int, a float64) {
	for y := max(0, (cy-ry)/2); y < min(boxH, (cy+ry)/2); y++ {
		for x := max(0, (cx-rx)/2); x < min(boxW, (cx+rx)/2); x++ {
			u, v := float64(2*x-cx)/float64(rx), float64(2*y-cy)/float64(ry)
			if e := u*u + v*v; e < 1 {
				i := y*boxW + x
				was := float64(d.veil[i]) / 255
				d.veil[i] = uint8(255 * (1 - (1-was)*(1-a*math.Pow(1-e, 1.4))))
			}
		}
	}
}

// ---- silhouettes

func (s *shape) take(p *Pic, flip bool, x, y, w, h int) {
	s.w, s.h, s.ax, s.ay = w, h, p.AX-x, p.AY-y
	if flip {
		s.ax = w - 1 - s.ax
	}
	s.p = grown(s.p, w*h)
	for j := range h {
		src, dst := p.P[(y+j)*p.Stride+x:(y+j)*p.Stride+x+w], s.p[j*w:(j+1)*w]
		copy(dst, src)
		if flip {
			slices.Reverse(dst)
		}
	}
	s.sw, s.sh = w+2*hem, h+2*hem
	n := s.sw * s.sh
	s.tmp = grown(s.tmp, n)
	for l := range s.soft {
		s.soft[l] = grown(s.soft[l], n)
	}
	b := s.soft[0]
	clear(b)
	for j := range h {
		for i, v := range s.p[j*w : (j+1)*w] {
			if v != 0 {
				b[(j+hem)*s.sw+i+hem] = 255
			}
		}
	}
	for l, r := range [4]int{1, 2, 4, 7} {
		copy(s.soft[l+1], b)
		smear(s.soft[l+1], s.tmp, s.sw, s.sh, r)
	}
}

func grown[V any](l []V, n int) []V {
	if cap(l) < n {
		return make([]V, n)
	}
	return l[:n]
}

// smear softens a silhouette: twice the mean of 2r+1 pixels along the rows and down the columns.
func smear(a, t []uint8, w, h, r int) {
	n := 2*r + 1
	for range 2 {
		for y := range h {
			in, out, sum := a[y*w:(y+1)*w], t[y*w:(y+1)*w], 0
			for x := range min(r, w) {
				sum += int(in[x])
			}
			for x := range in {
				if x+r < w {
					sum += int(in[x+r])
				}
				out[x] = uint8(sum / n)
				if x >= r {
					sum -= int(in[x-r])
				}
			}
		}
		for x := range w {
			sum := 0
			for y := range min(r, h) {
				sum += int(t[y*w+x])
			}
			for y := range h {
				if y+r < h {
					sum += int(t[(y+r)*w+x])
				}
				a[y*w+x] = uint8(sum / n)
				if y >= r {
					sum -= int(t[(y-r)*w+x])
				}
			}
		}
	}
}

// stop tells how much light is caught at a point of the silhouette, 0..1. l: how soft its edge is, 0..3.99; fine: the shadow is much
// larger than the picture and must not show its pixels.
func (s *shape) stop(u, v, l float32, fine bool) float32 {
	u, v = u+hem, v+hem
	if fine {
		u, v = u-.5, v-.5
	}
	if u < 0 || v < 0 {
		return 0
	}
	i, j, a := int(u), int(v), int(l)
	if i >= s.sw-1 || j >= s.sh-1 {
		return 0
	}
	f, k := l-float32(a), j*s.sw+i
	m, n := s.soft[a], s.soft[a+1]
	if !fine {
		p := float32(m[k])
		return (p + (float32(n[k])-p)*f) / 255
	}
	x, y := u-float32(i), v-float32(j)
	at := func(k int) float32 {
		p := float32(m[k])
		return p + (float32(n[k])-p)*f
	}
	return ((at(k)*(1-x)+at(k+1)*x)*(1-y) + (at(k+s.sw)*(1-x)+at(k+s.sw+1)*x)*y) / 255
}

// shape gives a picture made ready; those that never change are kept.
func (d *Diorama) shape(p *Pic, flip bool) *shape {
	key := shapeKey{p, flip}
	s := d.shapes[key]
	if s == nil {
		s = &shape{}
		s.take(p, flip, 0, 0, p.W, p.H)
		d.shapes[key] = s
	}
	return s
}

// ---- light

func root(v float32) float32 { return float32(math.Sqrt(float64(v))) }

func up(v float32) int { return int(math.Ceil(float64(v))) }

func within(v, a, b float32) float32 { return max(a, min(b, v)) }

// arrive tells how much of a lamp comes to a distance.
func (f *Flame) arrive(d float32) float32 {
	r := d / f.R
	return within(1.2-r/2.6, 0, 1) / (1 + r*r*3) * f.A
}

// blurred chooses the silhouette for the softness of an edge, r pixels.
func blurred(r float32) float32 {
	switch {
	case r >= 4:
		r = 3 + (r-4)/3
	case r >= 2:
		r = 2 + (r-2)/2
	}
	return within(r, 0, 3.99)
}

// ray says how a card at zc is thrown on something at z: a point (x, y) there lies behind the point (x*q+ox, y*q+oy) of the card.
type ray struct{ q, ox, oy, soft float32 }

type light interface {
	ray(zc, z float32, ground bool) (ray, bool)
}

func (f *Flame) ray(zc, z float32, ground bool) (ray, bool) {
	if f.Soft || max(f.Z-z, z-f.Z) < .01 {
		return ray{}, false
	}
	t := (zc - z) / (f.Z - z)
	if t <= .002 || t >= .99 || !ground && t >= .985 {
		return ray{}, false
	}
	return ray{1 - t, t * f.X, t * f.Y, blurred(f.Size * t)}, true
}

func (b *Beam) ray(zc, z float32, ground bool) (ray, bool) {
	t := (zc - z) / b.Z
	if t <= 0 || !ground && t <= .5 {
		return ray{}, false
	}
	return ray{1, t * b.X, t * b.Y, blurred(t * .018)}, true
}

func (c *Card) throws() bool { return !c.Thin && !c.Hide && c.Draw == nil && c.s != nil }

// throw lays the shadow of a card on the ground: o is multiplied by what gets past it, box grows by the part that it touches.
func (d *Diorama) throw(c *Card, l light, o []float32, box *[4]int) {
	s := c.s
	for r := d.Edge; r < boxH; r++ {
		k := scaleAt(r)
		y, ok := l.ray(c.Z, eyeFar/k, true)
		if !ok {
			continue
		}
		v := float32(s.ay) + c.Lift - y.oy
		if v < -hem || v >= float32(s.h+hem) {
			continue
		}
		step := y.q / k
		at := (.5-margin-boxW/2)*step + y.ox - c.X + float32(s.ax)
		a, b := max(0, up((-hem-at)/step)), min(soilW, up((float32(s.w+hem)-at)/step))
		if a >= b {
			continue
		}
		row := o[(r-d.Edge)*soilW : (r-d.Edge+1)*soilW]
		for g := a; g < b; g++ {
			row[g] *= 1 - s.stop(at+float32(g)*step, v, y.soft, y.q < .6)
		}
		grow(box, a, r-d.Edge, b, r-d.Edge+1)
	}
}

// beside lays the shadow that comes from the thickness of a card: right beside a lamp its silhouette alone would throw but a thin line.
func (d *Diorama) beside(c *Card, f *Flame, o []float32, box *[4]int) {
	dx, dz := c.X-f.X, c.Z-f.Z
	if f.Soft || max(dx, -dx) < 6 || c.Kind == CardWall {
		return
	}
	deep, high := within(float32(c.s.w)*.1, 3, 7), float32(c.s.ay)+c.Lift
	wide := deep + f.Size + 1
	for r := d.Edge; r < boxH; r++ {
		k := scaleAt(r)
		z := eyeFar/k - f.Z
		a, b := max(.02, 1-(high+f.Size+1)/f.Y), float32(.99) // the part of the way from the lamp to the ground at which it stands
		switch lo, hi := (dz-wide)/z, (dz+wide)/z; {
		case z > .01:
			a, b = max(a, lo), min(b, hi)
		case z < -.01:
			a, b = max(a, hi), min(b, lo)
		case max(dz, -dz) > wide:
			continue
		}
		if a >= b {
			continue
		}
		x0, x1 := f.X+dx/b, f.X+dx/a
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		g0, g1 := max(0, up(max(x0*k, -boxW)+margin+boxW/2-.5)), min(soilW, up(min(x1*k, boxW)+margin+boxW/2-.5))
		if g0 >= g1 {
			continue
		}
		row := o[(r-d.Edge)*soilW : (r-d.Edge+1)*soilW]
		for g := g0; g < g1; g++ {
			t := dx / ((float32(g)+.5-margin-boxW/2)/k - f.X)
			p, e, y := f.Size*(1-t)+.6, t*z-dz, f.Y*(1-t)
			s := within((deep-max(e, -e))/p+.5, 0, 1) * within((high-y)/p+.5, 0, 1)
			if c.Lift > 2 {
				s *= within((y-c.Lift)/p+.5, 0, 1)
			}
			row[g] *= 1 - s*.94
		}
		grow(box, g0, r-d.Edge, g1, r-d.Edge+1)
	}
}

// under lays the shadow of a card on another one that stands behind it.
func (c *Card) under(by *Card, l light, o []float32, box *[4]int) {
	y, ok := l.ray(by.Z, c.Z, false)
	if !ok {
		return
	}
	s, m := c.s, by.s
	ax := (c.X-float32(s.ax)+.5)*y.q + y.ox - by.X + float32(m.ax)
	ay := float32(m.ay) + by.Lift - (float32(s.ay)+c.Lift-.5)*y.q - y.oy
	i0, i1 := max(0, up((-hem-ax)/y.q)), min(s.w, up((float32(m.w+hem)-ax)/y.q))
	j0, j1 := max(0, up((-hem-ay)/y.q)), min(s.h, up((float32(m.h+hem)-ay)/y.q))
	if i0 >= i1 || j0 >= j1 {
		return
	}
	for j := j0; j < j1; j++ {
		v, row := ay+float32(j)*y.q, o[j*s.w:(j+1)*s.w]
		for i := i0; i < i1; i++ {
			row[i] *= 1 - m.stop(ax+float32(i)*y.q, v, y.soft, y.q < .6)
		}
	}
	grow(box, i0, j0, i1, j1)
}

func grow(b *[4]int, x0, y0, x1, y1 int) {
	if b == nil {
		return
	}
	if b[0] == b[2] {
		*b = [4]int{x0, y0, x1, y1}
		return
	}
	*b = [4]int{min(b[0], x0), min(b[1], y0), max(b[2], x1), max(b[3], y1)}
}

// ones forgets the shadows of the last picture.
func ones(o []float32, w int, b *[4]int) {
	for y := b[1]; y < b[3]; y++ {
		row := o[y*w+b[0] : y*w+b[2]]
		for i := range row {
			row[i] = 1
		}
	}
	*b = [4]int{}
}

func allOnes(n int) []float32 {
	o := make([]float32, n)
	for i := range o {
		o[i] = 1
	}
	return o
}

// takes tells how much light from a direction a pixel of a card takes; bodies are a little round, and edges that look at the light
// catch more of it, most of all when it comes from behind.
func (c *Card) takes(q int, y, lx, ly, lz float32) float32 {
	s := c.s
	i, j := q%s.w, q/s.w
	var f float32
	switch {
	case c.Kind == CardBody:
		nx, ny := within(float32(i-s.ax)/9, -1, 1)*.55, float32(0)
		if y > 12 {
			ny = .22
		}
		f = max(0, nx*lx+ny*ly-root(1-nx*nx-ny*ny)*lz)
	case lz >= 0:
	case c.Kind == CardWall:
		f = .42 - .58*lz
	default:
		f = .12 - .88*lz
	}
	var e float32
	if lx > .12 && (i == s.w-1 || s.p[q+1] == 0) || lx < -.12 && (i == 0 || s.p[q-1] == 0) {
		e = max(lx, -lx)
	}
	if ly > .05 && (j == 0 && c.Kind != CardWall || j > 0 && s.p[q-s.w] == 0) {
		e += .30 + ly*.6
	}
	switch {
	case lz > 0 && c.Kind == CardBody:
		e *= .50
	case lz > 0:
		e *= .42
	case c.Kind == CardBody:
		e *= .08
	default:
		e *= .16
	}
	return f + .04 + e
}

// bathe works out how much of a lamp every pixel of a card gets, without shadows; false: nothing comes to it.
func (c *Card) bathe(f *Flame, o []float32) bool {
	s, some := c.s, false
	lz, share := f.Z-c.Z, 1-c.Less
	if x := f.X - c.X; c.Near > 0 && x*x+lz*lz < 26*26 {
		share = 1 - c.Near
	}
	for j := range s.h {
		y := float32(s.ay) + c.Lift - float32(j) - .5
		ly := f.Y - y
		for i := range s.w {
			q := j*s.w + i
			o[q] = 0
			if s.p[q] == 0 {
				continue
			}
			lx := f.X - c.X - float32(i-s.ax) - .5
			d := root(lx*lx + ly*ly + lz*lz)
			if a := f.arrive(d); a > .004 && d > .01 {
				o[q] = a * c.takes(q, y, lx/d, ly/d, lz/d) * share
				some = true
			}
		}
	}
	return some
}

// moonlit does the same for the light from far away.
func (c *Card) moonlit(b *Beam, o []float32) {
	s := c.s
	for j := range s.h {
		y := float32(s.ay) + c.Lift - float32(j) - .5
		for i := range s.w {
			q := j*s.w + i
			o[q] = 0
			if s.p[q] != 0 {
				o[q] = c.takes(q, y, b.X, b.Y, b.Z)
			}
		}
	}
}

// lean: little light comes to the ground where something stands.
func (d *Diorama) lean(c *Card, o []float32, box *[4]int) {
	wide, deep := max(3, float32(c.s.w)*.46), float32(7)
	if c.Kind == CardBody {
		wide, deep = 9, 5
	}
	for r := d.Edge; r < boxH; r++ {
		k := scaleAt(r)
		z := (eyeFar/k - c.Z) / deep
		if z*z > 1.7 {
			continue
		}
		half := root(1.7-z*z) * wide
		a, b := max(0, up((c.X-half)*k+margin+boxW/2-.5)), min(soilW, up((c.X+half)*k+margin+boxW/2-.5))
		if a >= b {
			continue
		}
		row := o[(r-d.Edge)*soilW : (r-d.Edge+1)*soilW]
		for g := a; g < b; g++ {
			x := ((float32(g)+.5-margin-boxW/2)/k - c.X) / wide
			row[g] *= 1 - .46*within(1.25-(x*x+z*z)*.75, 0, 1)
		}
		grow(box, a, r-d.Edge, b, r-d.Edge+1)
	}
}

// ---- what never moves

// Build lights it. It has to be called when all cards and lamps are in their places.
func (d *Diorama) Build() {
	n := soilW * (boxH - d.Edge)
	for _, c := range d.Cards {
		if c.Draw != nil {
			continue
		}
		c.s = d.shape(c.Pic, c.Flip)
		c.faces = [][]uint8{c.s.p}
		for _, p := range c.More { // they stand on the same foot; what is wider than the first one is cut
			q, l := d.shape(p, c.Flip), make([]uint8, c.s.w*c.s.h)
			for j := range c.s.h {
				for i := range c.s.w {
					if x, y := i-c.s.ax+q.ax, j-c.s.ay+q.ay; x >= 0 && y >= 0 && x < q.w && y < q.h {
						l[j*c.s.w+i] = q.p[y*q.w+x]
					}
				}
			}
			c.faces = append(c.faces, l)
		}
	}
	d.rest = allOnes(n)
	for _, c := range d.Cards {
		if c.Draw == nil && c.Kind != CardWall {
			d.lean(c, d.rest, nil)
		}
	}
	d.touch = slices.Clone(d.rest)
	for _, f := range d.Lamps {
		d.floor(f, n)
	}
	// the moon on the ground
	d.moon, d.mvis = allOnes(n), allOnes(n)
	b := &d.Moon
	for _, c := range d.Cards {
		if c.throws() {
			d.throw(c, b, d.moon, nil)
		}
	}
	if b.Spec > 0 {
		d.gleam = make([]float32, n)
		d.mirror(func(x, z float32) (float32, float32, float32, float32) { return b.X, b.Y, b.Z, b.Spec }, 22, d.gleam)
		for i, v := range d.moon {
			d.gleam[i] *= v
		}
	}
	for i := range d.moon {
		d.moon[i] *= b.Y
	}
	Bands(0, len(d.Cards), 1, func(a, b int) {
		for _, c := range d.Cards[a:b] {
			if c.Draw == nil {
				d.bathed(c)
			}
		}
	})
}

// floor lights the ground with one lamp.
func (d *Diorama) floor(f *Flame, n int) {
	f.floor, f.vis = make([]float32, n), allOnes(n)
	for _, c := range d.Cards {
		if c.throws() {
			d.throw(c, f, f.vis, nil)
			d.beside(c, f, f.vis, nil)
		}
	}
	Bands(d.Edge, boxH, 1, func(ya, yb int) {
		for r := ya; r < yb; r++ {
			k := scaleAt(r)
			lz := f.Z - eyeFar/k
			for g := range soilW {
				lx := f.X - (float32(g)+.5-margin-boxW/2)/k
				t := root(lx*lx + f.Y*f.Y + lz*lz)
				if a := f.arrive(t); a > .004 {
					i := (r-d.Edge)*soilW + g
					f.floor[i] = (.16 + .84*f.Y/t) * a * f.vis[i]
				}
			}
		}
	})
	if f.Spec > 0 {
		f.gleam = make([]float32, n)
		d.mirror(func(x, z float32) (float32, float32, float32, float32) {
			lx, lz := f.X-x, f.Z-z
			t := root(lx*lx + f.Y*f.Y + lz*lz)
			return lx / t, f.Y / t, lz / t, f.arrive(t) * f.Spec
		}, 34, f.gleam)
		for i, v := range f.vis {
			f.gleam[i] *= v
		}
	}
	f.vis = allOnes(n)
}

// mirror works out where a light is mirrored in the ground.
func (d *Diorama) mirror(from func(x, z float32) (lx, ly, lz, a float32), sharp float64, o []float32) {
	Bands(d.Edge, boxH, 1, func(ya, yb int) {
		for r := ya; r < yb; r++ {
			k := scaleAt(r)
			z := eyeFar / k
			for g := range soilW {
				x := (float32(g) + .5 - margin - boxW/2) / k
				lx, ly, lz, a := from(x, z)
				if a < .004 {
					continue
				}
				n := root(x*x + eyeUp*eyeUp + z*z)
				hx, hy, hz := lx-x/n, ly+eyeUp/n, lz-z/n
				if h := hy / (root(hx*hx+hy*hy+hz*hz) + 1e-6); h > .5 {
					i := (r-d.Edge)*soilW + g
					o[i] = float32(math.Pow(float64(h), sharp)) * a * (.35 + .9*float32(d.gloss[i])/255) * b2f(d.gloss[i] > 0)
				}
			}
		}
	})
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func (d *Diorama) bathed(c *Card) {
	n := c.s.w * c.s.h
	c.lit, c.vis, c.boxes = make([][]float32, len(d.Lamps)), make([][]float32, len(d.Lamps)), make([][4]int, len(d.Lamps))
	c.moon, c.out = make([]float32, n), make([]uint32, n)
	for i, f := range d.Lamps {
		o := make([]float32, n)
		if !c.bathe(f, o) {
			continue
		}
		for _, q := range d.Cards {
			if q != c && q.throws() {
				c.under(q, f, o, nil)
			}
		}
		c.lit[i], c.vis[i] = o, allOnes(n)
	}
	c.moonlit(&d.Moon, c.moon)
	for _, q := range d.Cards {
		if q != c && q.throws() {
			c.under(q, &d.Moon, c.moon, nil)
		}
	}
}

// ---- one picture

// Paint puts the picture of this moment on the screen; t: ticks. air draws what flies, over everything that stands.
func (d *Diorama) Paint(dst *Canvas, t int, air func()) {
	for _, c := range d.Cast {
		if c.Draw != nil || c.Hide {
			continue
		}
		if c.Live {
			x, y, w, h := c.Pic.Bounds()
			c.mine.take(c.Pic, c.Flip, x, y, max(w, 1), max(h, 1))
			c.s = &c.mine
		} else {
			c.s = d.shape(c.Pic, c.Flip)
		}
	}
	d.shadows()
	Bands(0, len(d.Cards), 1, func(a, b int) {
		for _, c := range d.Cards[a:b] {
			if c.Draw == nil && !c.Hide {
				c.f = 0
				if n := len(c.faces); n > 1 {
					c.f = t / max(c.T, 1) % n
				}
				d.colour(c, c.faces[c.f], c.lit, c.vis, c.moon)
			}
		}
	})
	for _, c := range d.Cast {
		if c.Draw == nil && !c.Hide {
			d.figure(c)
		}
	}
	g := d.G
	copy(g.P[:4*d.Edge*boxW], d.Back.P)
	Bands(d.Edge, boxH, 1, func(ya, yb int) {
		for r := ya; r < yb; r++ {
			d.row(r)
		}
	})
	d.order = append(append(d.order[:0], d.Cards...), d.Cast...)
	slices.SortStableFunc(d.order, func(a, b *Card) int { return cmp.Compare(b.Z, a.Z) })
	for _, c := range d.order {
		switch {
		case c.Hide:
		case c.Draw != nil:
			c.Draw()
		default:
			d.put(c)
		}
	}
	if air != nil {
		air()
	}
	d.finish(dst)
}

// shadows of those who move, on the ground and on what stands there.
func (d *Diorama) shadows() {
	for y := d.box[1]; y < d.box[3]; y++ {
		copy(d.touch[y*soilW+d.box[0]:y*soilW+d.box[2]], d.rest[y*soilW+d.box[0]:y*soilW+d.box[2]])
	}
	d.box = [4]int{}
	ones(d.mvis, soilW, &d.mbox)
	for _, f := range d.Lamps {
		ones(f.vis, soilW, &f.box)
	}
	for _, c := range d.Cards {
		for i := range c.vis {
			if c.vis[i] != nil {
				ones(c.vis[i], c.s.w, &c.boxes[i])
			}
		}
	}
	for _, c := range d.Cast {
		if c.Draw != nil || c.Hide || c.Thin {
			continue
		}
		if c.Lift < 3 {
			d.lean(c, d.touch, &d.box)
		}
		if d.Plain {
			continue
		}
		d.throw(c, &d.Moon, d.mvis, &d.mbox)
		for i, f := range d.Lamps {
			if f.Soft || f.Now <= 0 {
				continue
			}
			d.throw(c, f, f.vis, &f.box)
			d.beside(c, f, f.vis, &f.box)
			for _, q := range d.Cards {
				if q.Draw == nil && q.vis[i] != nil {
					q.under(c, f, q.vis[i], &q.boxes[i])
				}
			}
		}
	}
}

// row lights a row of the ground and writes it down, twice as fine and moved by the eye.
func (d *Diorama) row(r int) {
	at := (r - d.Edge) * soilW
	var line [soilW]uint32
	k := scaleAt(r)
	off := margin*2 + int(math.Round(float64(2*d.Cam*k)))
	for g := range line {
		i := at + g
		l := d.Amb
		v := d.moon[i] * d.mvis[i]
		for q := range 3 {
			l[q] += d.Moon.Col[q] * d.Moon.Floor * v
		}
		var s [3]float32
		if d.gleam != nil {
			v := d.gleam[i] * d.mvis[i] * 255
			for q := range 3 {
				s[q] = d.Moon.Col[q] * v
			}
		}
		for _, f := range d.Lamps {
			if f.floor[i] > 0 {
				v := f.floor[i] * f.vis[i] * f.Now
				l[0] += f.Col[0] * v
				l[1] += f.Col[1] * v
				l[2] += f.Col[2] * v
			}
			if f.gleam != nil && f.gleam[i] > 0 {
				v := f.gleam[i] * f.vis[i] * f.Now * 200
				s[0] += f.Col[0] * v
				s[1] += f.Col[1] * v
				s[2] += f.Col[2] * v
			}
		}
		c, o, a := d.soil[i], d.own[i], d.touch[i]
		line[g] = calmed(float32(c&255)*l[0]*a+s[0]+float32(o&255), float32(c>>8&255)*l[1]*a+s[1]+float32(o>>8&255), float32(c>>16&255)*l[2]*a+s[2]+float32(o>>16&255))
	}
	p, q := d.G.P[4*r*boxW:4*r*boxW+2*boxW], d.G.P[4*r*boxW+2*boxW:4*r*boxW+4*boxW]
	for x := range p {
		p[x] = line[min(max((x+off)>>1, 0), soilW-1)]
	}
	copy(q, p)
}

// calmed: what is brighter than a screen can be bends softly towards the brightest colour and gets warmer instead of burning out.
func calmed(r, g, b float32) uint32 {
	m := max(r, g, b)
	if m <= 170 {
		return uint32(r) | uint32(g)<<8 | uint32(b)<<16
	}
	c := &calmTable[min(int(m), len(calmTable)-1)]
	return uint32(min(r*c[0]+c[1], 255)) | uint32(min(g*c[0]+c[1]*.86, 255))<<8 | uint32(min(b*c[0]+c[1]*.66, 255))<<16
}

var calmTable = func() (l [1600][2]float32) {
	for i := range l {
		if i >= 170 {
			v := float64(i)
			n, t := 170+80*(1-math.Exp(-(v-170)/80)), .34*min(max((v-190)/170, 0), 1)
			l[i] = [2]float32{float32(n / v * (1 - t)), float32(n * t)}
		}
	}
	return
}()

const solid, shining = 1 << 24, 255 << 24

// colour gives the pixels of a card their colours in this light.
func (d *Diorama) colour(c *Card, p []uint8, lit, vis [][]float32, moon []float32) {
	if c.s.w*c.s.h < 6000 {
		d.rows(c, p, lit, vis, moon, 0, c.s.h)
		return
	}
	Bands(0, c.s.h, 1, func(a, b int) { d.rows(c, p, lit, vis, moon, a, b) })
}

func (d *Diorama) rows(c *Card, p []uint8, lit, vis [][]float32, moon []float32, from, to int) {
	s := c.s
	on := float32(1)
	if c.Lamp != nil {
		on = within(c.Lamp.Now, 0, 1)
	}
	high := float32(44)
	if c.Kind == CardBody {
		high = 18
	}
	m := d.Moon.Col
	for q := range m {
		m[q] *= d.Moon.On
	}
	g0, g1, w0 := Glow[0], Glow[len(Glow)-1], Ramps["glass"][0]
	for j := from; j < to; j++ {
		y := float32(s.ay) + c.Lift - float32(j)
		a := .72 + .28*within(y/high, 0, 1)
		for i := range s.w {
			q := j*s.w + i
			v := p[q]
			if v == 0 {
				c.out[q] = 0
				continue
			}
			u := Pal[v]
			l := [3]float32{d.Amb[0] * a, d.Amb[1] * a, d.Amb[2] * a}
			for k, o := range lit {
				if o == nil || o[q] == 0 {
					continue
				}
				f := d.Lamps[k]
				t := o[q] * f.Now
				if vis != nil {
					t *= vis[k][q]
				}
				l[0] += f.Col[0] * t
				l[1] += f.Col[1] * t
				l[2] += f.Col[2] * t
			}
			if t := moon[q]; t > 0 {
				l[0] += m[0] * t
				l[1] += m[1] * t
				l[2] += m[2] * t
			}
			r, g, b := float32(u&255), float32(u>>8&255), float32(u>>16&255)
			switch {
			case v >= g0 && v <= g1 && on > .02: // a light
				o := calmed(r*l[0]*.4, g*l[1]*.4, b*l[2]*.4)
				c.out[q] = Mix(o, uint32(r*.96)|uint32(g*.96)<<8|uint32(b*.96)<<16, int(on*256))&0xFFFFFF | uint32(on*255)<<24
			case v >= w0 && v < w0+3 && on > .02: // a window with light behind it
				c.out[q] = Mix(calmed(r*l[0], g*l[1], b*l[2]), panes[v-w0], int(on*256))&0xFFFFFF | uint32(on*255)<<24
			case c.Kind == CardTent && v >= Wood[0]:
				k := (.62 + .5*within(1-max(float32(i-s.ax), float32(s.ax-i))/22, 0, 1)*within(1.2-y/34, 0, 1)) * on
				c.out[q] = calmed(r*(k*1.15+l[0]*(1-on)), g*(k*.86+l[1]*(1-on)), b*(k*.52+l[2]*(1-on))) | solid
			default:
				c.out[q] = calmed(r*l[0], g*l[1], b*l[2]) | solid
			}
		}
	}
}

var panes = [3]uint32{RGB(214, 120, 52), RGB(246, 170, 82), RGB(255, 212, 126)}

// figure lights somebody who moves. A shadow that falls on him makes all of him darker; no edge of it runs across him.
func (d *Diorama) figure(c *Card) {
	s := c.s
	n := s.w * s.h
	c.out, c.moon = grown(c.out, n), grown(c.moon, n)
	for len(c.lit) < len(d.Lamps) {
		c.lit = append(c.lit, nil)
	}
	for i, f := range d.Lamps {
		o := grown(c.lit[i], n)
		if f.Now <= 0 || !c.bathe(f, o) {
			clear(o)
		} else if !f.Soft && !d.Plain {
			if a := d.past(c, f); a < .99 {
				for q := range o {
					o[q] *= a
				}
			}
		}
		c.lit[i] = o
	}
	c.moonlit(&d.Moon, c.moon)
	d.colour(c, s.p, c.lit, nil, c.moon)
}

// past tells how much of a lamp comes to somebody past everything else, 0..1: the mean of nine points.
func (d *Diorama) past(c *Card, f *Flame) float32 {
	s, sum := c.s, float32(0)
	var at [9][2]float32
	for i := range at {
		at[i] = [2]float32{c.X - float32(s.ax) + float32(s.w)*(.2+.3*float32(i%3)), float32(s.ay) + c.Lift - float32(s.h)*(.15+.3*float32(i/3))}
	}
	var v [9]float32
	for i := range v {
		v[i] = 1
	}
	for _, l := range [2][]*Card{d.Cards, d.Cast} {
		for _, q := range l {
			if q == c || !q.throws() {
				continue
			}
			y, ok := f.ray(q.Z, c.Z, false)
			if !ok {
				continue
			}
			for i, p := range at {
				v[i] *= 1 - q.s.stop(p[0]*y.q+y.ox-q.X+float32(q.s.ax), float32(q.s.ay)+q.Lift-p[1]*y.q-y.oy, max(y.soft, 2), false)
			}
		}
	}
	for _, q := range v {
		sum += q
	}
	return sum / 9
}

// Spot gives the upper left corner of a card on the screen.
func (d *Diorama) Spot(c *Card) (x, y int) {
	x, y = d.Seen(c.X, 0, c.Z)
	return x - c.s.ax*c.N, y - int(math.Round(float64((float32(c.s.ay)+c.Lift)*float32(c.N))))
}

// Box is the place that a card takes on the screen.
func (d *Diorama) Box(c *Card) (x, y, w, h int) {
	if c.s == nil || c.Draw != nil {
		return
	}
	x, y = d.Spot(c)
	return x, y, c.s.w * c.N, c.s.h * c.N
}

func (d *Diorama) put(c *Card) {
	s, g, n := c.s, d.G, c.N
	x0, y0 := d.Spot(c)
	rows := s.h
	if c.Clip {
		rows = min(rows, s.ay+int(c.Lift)-c.Line)
	}
	for j := range max(rows, 0) {
		for y := max(0, y0+j*n); y < min(g.H, y0+j*n+n); y++ {
			row := g.P[y*g.W : (y+1)*g.W]
			for i, v := range c.out[j*s.w : (j+1)*s.w] {
				if v == 0 {
					continue
				}
				for x := max(0, x0+i*n); x < min(g.W, x0+i*n+n); x++ {
					row[x] = v
				}
			}
		}
	}
}

// Dot paints a square of n x n pixels of the screen; a: 0..256, shine: it gives light.
func (d *Diorama) Dot(x, y, n int, col uint32, a int, shine bool) {
	g := d.G
	for j := max(0, y); j < min(g.H, y+n); j++ {
		for i := max(0, x); i < min(g.W, x+n); i++ {
			p := &g.P[j*g.W+i]
			v := Mix(*p&0xFFFFFF, col, a) & 0xFFFFFF
			if shine {
				v |= shining
			}
			*p = v
		}
	}
}

// Puff paints a round cloud of steam or smoke in blocks of two pixels, thinner towards its edge.
func (d *Diorama) Puff(x, y, r int, col uint32, a int) {
	x, y = x&^1, y&^1
	for j := -r &^ 1; j <= r; j += 2 {
		for i := -r &^ 1; i <= r; i += 2 {
			if e := i*i + j*j; e <= r*r {
				d.Dot(x+i, y+j, 2, col, a*(r*r*5/4-e)/(r*r*5/4), false)
			}
		}
	}
}

// Shine adds light to a stripe of w x 2 pixels.
func (d *Diorama) Shine(x, y, w int, col uint32, a int) {
	g := d.G
	r, gr, b := int(col&255)*a>>8, int(col>>8&255)*a>>8, int(col>>16&255)*a>>8
	for j := max(0, y); j < min(g.H, y+2); j++ {
		for i := max(0, x); i < min(g.W, x+w); i++ {
			p := &g.P[j*g.W+i]
			c := *p
			*p = c&0xFF000000 | uint32(min(int(c&255)+r, 255)) | uint32(min(int(c>>8&255)+gr, 255))<<8 | uint32(min(int(c>>16&255)+b, 255))<<16
		}
	}
}

// ---- light that spreads

func (d *Diorama) blooming() {
	const w, h = 160, 90
	g := d.G
	Bands(0, h, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			for x := range w {
				var t [3]int
				for j := range 4 {
					for _, c := range g.P[(y*4+j)*g.W+x*4 : (y*4+j)*g.W+x*4+4] {
						r, gr, b := int(c&255), int(c>>8&255), int(c>>16&255)
						k := int(c >> 24)
						if k <= 1 {
							k = 0
						}
						if l := (r*3 + gr*6 + b) / 10; l > 176 {
							k += min((l-176)*180/70, 180)
						}
						if k > 0 {
							t[0] += r * k
							t[1] += gr * k
							t[2] += b * k
						}
					}
				}
				o := d.glow[(y*w+x)*3 : (y*w+x)*3+3]
				o[0], o[1], o[2] = int32(t[0]>>8), int32(t[1]>>8), int32(t[2]>>8) // 16 times
			}
		}
	})
	for y := range h / 2 {
		for x := range w / 2 {
			i, o := (y*2*w+x*2)*3, (y*w/2+x)*3
			for k := range 3 {
				d.wide[o+k] = (d.glow[i+k] + d.glow[i+3+k] + d.glow[i+w*3+k] + d.glow[i+w*3+3+k]) >> 2
			}
		}
	}
	small := d.tight
	copy(small, d.glow)
	for range 2 {
		box(small, d.work, w, h, 1, false)
		box(d.work, small, w, h, 1, true)
		box(d.glow, d.work, w, h, 4, false)
		box(d.work, d.glow, w, h, 4, true)
		box(d.wide, d.wwork, w/2, h/2, 6, false)
		box(d.wwork, d.wide, w/2, h/2, 6, true)
	}
	for y := range h {
		j := min(max((y-1)>>1, 0), h/2-2)
		v := int32(min(max(y*2-1-j*4, 0), 4))
		a, b := d.wide[j*w/2*3:(j+1)*w/2*3], d.wide[(j+1)*w/2*3:(j+2)*w/2*3]
		for x := range w {
			i := min(max((x-1)>>1, 0), w/2-2)
			u := int32(min(max(x*2-1-i*4, 0), 4))
			for k := range 3 {
				t := ((a[i*3+k]*(4-u)+a[i*3+3+k]*u)*(4-v) + (b[i*3+k]*(4-u)+b[i*3+3+k]*u)*v) >> 4
				p := &d.glow[(y*w+x)*3+k]
				*p = (small[(y*w+x)*3+k]*77 + *p*159 + t*159) >> 8
			}
		}
	}
}

// finish lets light spread into the dark, darkens the corners and sets the colours.
func (d *Diorama) finish(dst *Canvas) {
	const w, h = 160, 90
	if !d.Plain {
		d.blooming()
	}
	g := d.G
	dark := [3]int32{int32(d.Veil & 255), int32(d.Veil >> 8 & 255), int32(d.Veil >> 16 & 255)}
	Bands(0, boxH, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			j := min(max((y-1)>>1, 0), h-2)
			v := int32(min(max(y*2-1-j*4, 0), 4))
			p, q := d.glow[j*w*3:(j+1)*w*3], d.glow[(j+1)*w*3:(j+2)*w*3]
			i0, i1 := g.P[2*y*g.W:(2*y+1)*g.W], g.P[(2*y+1)*g.W:(2*y+2)*g.W]
			o0, o1 := dst.P[2*y*dst.W:(2*y+1)*dst.W], dst.P[(2*y+1)*dst.W:(2*y+2)*dst.W]
			for x := range boxW {
				var b [3]int32
				if !d.Plain {
					i := min(max((x-1)>>1, 0), w-2)
					u := int32(min(max(x*2-1-i*4, 0), 4))
					i *= 3
					for k := range b {
						b[k] = ((p[i+k]*(4-u)+p[i+3+k]*u)*(4-v) + (q[i+k]*(4-u)+q[i+3+k]*u)*v) >> 8
					}
				}
				k, a := int32(d.edge[y*boxW+x])*int32(d.Fade)>>8, int32(d.veil[y*boxW+x])*int32(d.Hush)>>8
				end := func(c uint32) uint32 {
					r, gr, bl := int32(c&255), int32(c>>8&255), int32(c>>16&255)
					t := d.thin[(r*3+gr*6+bl)/10]
					r, gr, bl = min((r+b[0]*t>>8)*k>>8, 255), min((gr+b[1]*t>>8)*k>>8, 255), min((bl+b[2]*t>>8)*k>>8, 255)
					r, gr, bl = int32(d.lut[0][r]), int32(d.lut[1][gr]), int32(d.lut[2][bl])
					if a > 0 {
						r, gr, bl = r+(dark[0]-r)*a>>8, gr+(dark[1]-gr)*a>>8, bl+(dark[2]-bl)*a>>8
					}
					return uint32(r) | uint32(gr)<<8 | uint32(bl)<<16
				}
				c0, c1, c2, c3 := i0[2*x], i0[2*x+1], i1[2*x], i1[2*x+1]
				e := end(c0)
				o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = e, e, e, e
				if c1 != c0 {
					o0[2*x+1] = end(c1)
				}
				if c2 != c0 {
					o1[2*x] = end(c2)
				}
				if c3 != c0 {
					o1[2*x+1] = end(c3)
				}
			}
		}
	})
}
