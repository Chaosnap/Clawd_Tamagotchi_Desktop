package px

import "math"

// Stage turns the plain picture of a place into a lit one. The picture is coarse, the light is twice as fine: big quiet pixels under
// smooth light. Every pixel knows the row of the ground on which the thing stands that it shows, and some know which way their surface
// looks. So light is worked out by the place in the world and not on the screen: lamps light what is near them and turn redder with the
// distance, things throw shadows away from every lamp, on the ground and on the wall behind them, whoever stands before a fire is dark,
// the sun falls through windows and leaves, water and wet stones mirror. All in whole numbers, no graphics card, on several processors.
//
// The order of a picture: Begin; things are drawn on C; SunShadow, Dim, Contact, Room; Settle; Shine, Window; Light; Mirror, Streak,
// Veil, Shaft, Bow, Fog, Puff, Spark on F; Finish.
type Stage struct {
	C      *Canvas // what stands where, in the colours of an even light
	F      *Canvas // the lit picture, twice as fine
	Wet    []uint8 // how much the ground mirrors, 0: not at all
	Amb    [3]int  // light from everywhere, 256: colours as they are
	Sun    [3]int  // light that throws shadows
	Side   int     // where the sun stands: -256 far left .. 256 far right
	High   int     // and how high, 0..256
	Night  int     // how much colours fade where it is dark, 0..256
	Zoom   int     // 16: a pixel of the pictures is a pixel of the stage, 32: 2 x 2 of them
	Flat   int     // how much the ground is foreshortened, 16: not at all
	Before int     // a lamp so many pixels before a thing lights its front fully
	Until  int     // the last row of ground that takes shadows
	Ask    int     // what stands is in the shade if the ground so many rows before its foot is
	OX, OY int     // where the picture is in the world, so that spots of light stay where they are
	Breeze int     // moves the light between the leaves
	Heat   int     // the air trembles, 0..256
	Plain  bool    // only what is needed to see something
	Hues   bool    // leaves stay green and wood stays orange in coloured light
	Tint   int     // how much of the light of a lamp keeps its colour on a coloured thing, 0..256
	Sink   int     // weather reaches down to this row
	Only   bool    // what flies is drawn only before the sky and the far land: outside of a house and behind its windows
	near   []uint8 // shadows of the sun, fine, of what is close to the ground
	far    []uint8 // and soft, of what is high above it
	ao     []uint8 // where little light comes to
	lamp   []uint16
	lit    bool    // some lamp is on
	shady  bool    // something throws a shadow
	cast   [4]veil // shadows of one lamp
	mine   outline // of somebody who moves
	tmp    []uint8
	acc    []int32
	bank   []int16
	bw, bh int
	glow   []int32 // what shines, half as fine as C
	wide   []int32 // and what shines far, a quarter
	work   []int32
	soft   []int32
	edge   []uint16
	lut    [3][256]uint8
	out    [3][256]uint32 // the same, each colour at its place
	lines  map[*Pic]*outline
	glass  map[*Pic][]int32 // how much glass a picture has
	bays   map[*Pic][]Bay   // and where its windows are
	beam   []int
	tx, ty [256]int // light of the sun on a surface that looks to the side, up or down
	tu     [256]int // light from the sky on it
	low    [24]int  // light close to the ground
	tick   int
	figs   []figure
	fill   []uint8
	leaf   daylight
	wood   daylight
	stone  daylight
	sea    daylight
	red    int // how low and red the sun is, 0..256
}

// figure is somebody who walks about. Light falls on all of him alike, as on a cut-out of paper: no edge of a shadow or of a room
// runs across him, he is one flat shape everywhere.
type figure struct {
	x0, y0, x1, y1 int    // where he may be in the picture
	mid, wide      int    // the middle and half the width of his feet
	foot           int    // the row on which he stands
	lamp           [3]int // light of the lamps, 8 times
	sun            int    // how much of the sun reaches him, 0..256
}

// Figure announces somebody whose picture lies inside of a rectangle and gives the number for Opt.Fig.
func (s *Stage) Figure(x0, y0, x1, y1, foot int) uint8 {
	if len(s.figs) == 250 {
		return 0
	}
	s.figs = append(s.figs, figure{x0: max(x0, 0), y0: max(y0, 0), x1: min(x1, s.C.W), y1: min(y1, s.C.H), mid: (x0 + x1) / 2, wide: max((x1-x0)/4, 1), foot: foot})
	return uint8(len(s.figs))
}

// gather finds the one light for every figure: the mean of what falls on it.
func (s *Stage) gather() {
	w, h := s.C.W, s.C.H
	for i := range s.figs {
		f := &s.figs[i]
		code, n, sum := uint16(figured|(i+1)), 0, [3]int{}
		for y := f.y0; s.lit && y < f.y1; y++ {
			for x := f.x0; x < f.x1; x++ {
				if k := y*w + x; s.C.N[k] == code {
					l := s.lamp[k*3 : k*3+3]
					sum[0], sum[1], sum[2], n = sum[0]+int(l[0]), sum[1]+int(l[1]), sum[2]+int(l[2]), n+1
				}
			}
		}
		for k := range f.lamp {
			f.lamp[k] = sum[k] / max(n, 1)
		}
		n, sum = 0, [3]int{} // some of the light round his feet goes up to him, also when the lamp stands behind him
		z := max(1, s.Zoom>>4)
		for y := f.foot - 3*z; s.lit && y < f.foot+8*z; y += 2 * z {
			for x := f.mid - 14*z; x <= f.mid+14*z; x += 2 * z {
				if x >= 0 && x < w && y >= 0 && y < h && int(s.C.Z[y*w+x]) == y {
					l := s.lamp[(y*w+x)*3 : (y*w+x)*3+3]
					sum[0], sum[1], sum[2], n = sum[0]+int(l[0]), sum[1]+int(l[1]), sum[2]+int(l[2]), n+1
				}
			}
		}
		for k := range f.lamp {
			f.lamp[k] = max(f.lamp[k], sum[k]/max(n, 1)>>1)
		}
		f.sun = 256
		if j := f.foot + s.Ask; s.shady && j >= 0 && j < h {
			m, n := 0, 0
			for x := max(0, f.mid-f.wide); x <= min(w-1, f.mid+f.wide); x++ {
				m += min(255, int(s.near[(2*j*w+x)*2])+int(s.far[j*w+x]))
				n++
			}
			f.sun -= m / max(n, 1) * 220 >> 8
		}
	}
}

// outline is a silhouette with all its holes: the runs of row h, counted from the foot up, are all[at[h]:at[h+1]].
type outline struct {
	at  []int32
	all []run
}

type run struct{ a, b int16 } // the left and the right end of a piece of a row, from the anchor

// veil is a part of the shadows of one lamp; box tells which part of m is used.
type veil struct {
	m   []uint8
	box [4]int
}

// The veils: what falls close to a thing has a clear edge, what falls far from it a soft one.
const (
	firmGround = iota
	softGround
	firmWall
	softWall
)

// Lamp is a light at a place: X, Y its foot on the ground, H its height above it.
type Lamp struct {
	X, Y, H int
	R       int // how far it reaches
	Col     uint32
	A       int // strength, 256: full
	Cast    bool
	Cone    int    // 0: it shines to all sides, 1: a shade keeps its light from going up, 2: it shines up and down out of a shade
	Sky     bool   // light that comes from above: there is no lamp to be seen, neither in the mist nor in a puddle
	Wall    int    // row where the wall behind it stands, 0: there is none
	Box     [4]int // x0, y0, x1, y1 of the room that it can light, all 0: no limit
}

// Caster is something that stands in the light.
type Caster struct {
	P     *Pic
	X, Y  int
	Flip  bool
	Lift  int
	Deep  int // how thick it is, back to front
	Half  int // half the width of its foot, 0: as wide as the picture
	Fresh bool
	Leafy bool // light comes through it
	Solid bool // its shadow has no gaps: between legs there is none to be seen
}

// Bay is a window of a house at night, seen from outside: a whole bright room is behind it, so its light is soft.
type Bay struct {
	X, Y int // its middle, and the row where its wall stands
	H    int // how high its middle is above the ground
	A, B int // half its width, half its height
	N    int // how much glass it has, in pixels of the picture
	Col  uint32
	P    int // strength, 256: full
	Cast bool
}

// Pane is a window through which the sun falls into a room.
type Pane struct {
	P      *Pic
	X, Y   int // its anchor on the stage
	Flip   bool
	G0, G1 uint8 // the colours that are glass
	Line   int   // row where its wall stands
	Side   int   // how far the light goes to the right for each pixel into the room, times 256
	Drop   int   // and how far down
	Col    uint32
	A      int
	Box    [4]int
}

var (
	tone                [2048]uint16 // strong light is squeezed, but keeps its colour; times 1<<14, the same below
	fit                 [768]uint16
	calm                [1024]uint8                 // glow gets weaker the more there is of it
	fall0, fall1, fall2 [1025]uint16                // light by the square of the distance: the strongest colour of a lamp, the middle, the weakest
	cones               [3][514]uint16              // how much of a lamp goes to a side, from straight down to straight up
	inv                 [256]int                    // 1<<16 through a colour
	edgeRed, edgeBlue   [400]uint16                 // where a shadow of the sun begins, its edge is a little redder than the light
	bayFloor, bayFront  [bayReach * bayReach]uint32 // light of a window by the square of the distance, on the ground and on what stands; times 1<<30
	bayRoot             [bayReach * bayReach]uint8  // and the distance itself, 256: where it ends
)

const bayReach = 58 // the light of a window goes so many pixels of the pictures

const knee = 200 // brighter colours bend softly towards the brightest one, so that nothing burns out

func init() {
	for i := range tone {
		v := i
		if d := i - 230; d > 0 {
			v = 230 + 190*d/(d+190)
		}
		tone[i] = uint16(v << 14 / max(i, 1))
	}
	for i := range fit {
		v := float64(i)
		if i > knee {
			v = knee + 54*(1-math.Exp(-(v-knee)/54))
		}
		fit[i] = uint16(v * (1 << 14) / math.Max(float64(i), 1))
	}
	bend := func(x, a, b float64) float64 { // 0 up to a, 1 from b on
		x = min(max((x-a)/(b-a), 0), 1)
		return x * x * (3 - 2*x)
	}
	for i := range cones[0] {
		up := float64(i-256) / 256 // the square of the sine
		cones[0][i] = 256
		cones[1][i] = uint16(62 + 194*bend(-up, -.06, .40))
		cones[2][i] = uint16(70 + 186*max(bend(-up, .02, .42), .86*bend(up, .10, .55)))
	}
	for v := range edgeRed {
		k := max(v*(256-v), 0) >> 8 // 0..64
		edgeRed[v], edgeBlue[v] = uint16(v+k*5/8), uint16(v-k*5/8)
	}
	for i := range calm {
		calm[i] = uint8(i * 250 / (250 + i))
	}
	for i := range inv {
		inv[i] = 1 << 16 / max(i, 1)
	}
	for i := range bayFloor {
		d := math.Sqrt(float64(i))
		f := math.Sqrt(1-d/bayReach) / ((d + 3) * float64(i+60)) * (1 << 30)
		bayFront[i], bayFloor[i], bayRoot[i] = uint32(f), uint32(f/(d+6)), uint8(d*256/bayReach)
	}
	for u := range fall0 {
		e := 1024 - u
		f := (e * e >> 8) * (300 + 724*1024/(1024+9*u)) >> 10 // 0..4096
		q := 0
		for (q+16)*(q+16) <= u<<10 {
			q += 16
		}
		fall0[u], fall1[u], fall2[u] = uint16(f), uint16(f*(1024-q*300>>10)>>10), uint16(f*(1024-q*560>>10)>>10)
	}
}

// NewStage makes one of w x h pixels.
func NewStage(w, h int) *Stage {
	n := w * h
	s := &Stage{Zoom: 16, Flat: 27, Before: 14, Tint: 92, C: NewCanvas(w, h), F: NewCanvas(2*w, 2*h), Wet: make([]uint8, n), near: make([]uint8, 4*n), far: make([]uint8, n), ao: make([]uint8, n), lamp: make([]uint16, n*3),
		tmp: make([]uint8, 4*n), acc: make([]int32, 2*w), bank: make([]int16, n), edge: make([]uint16, n), lines: map[*Pic]*outline{}, glass: map[*Pic][]int32{}, bays: map[*Pic][]Bay{}}
	for i := range s.cast {
		s.cast[i].m = make([]uint8, n)
	}
	s.C.Z, s.C.N = make([]int16, n), make([]uint16, n)
	s.fill = make([]uint8, 0, 512)
	s.bw, s.bh = w/2, h/2
	s.glow, s.work, s.soft, s.wide = make([]int32, s.bw*s.bh*3), make([]int32, s.bw*s.bh*3), make([]int32, s.bw*s.bh*3), make([]int32, (s.bw/2)*(s.bh/2)*3)
	for y := range h {
		for x := range w {
			u, v := (x*2-w)*256/w, (y*2-h)*256/h
			d := (u*u + v*v) >> 8 // 0 in the middle, 512 in the corners
			s.edge[y*w+x] = uint16(256 - max(0, d-150)*74/362)
		}
	}
	s.Grade(0, [3]int{}, [3]int{256, 256, 256})
	return s
}

// Begin forgets the last picture. The rows of the ground are set as if there was nothing but ground. Side, High and Zoom must be set.
func (s *Stage) Begin(t int) {
	s.tick = t
	s.figs = s.figs[:0]
	clear(s.Wet)
	clear(s.C.N)
	clear(s.ao)
	clear(s.wide)
	if s.shady {
		clear(s.near)
		clear(s.far)
		s.shady = false
	}
	if s.lit {
		clear(s.lamp)
		s.lit = false
	}
	for y := range s.C.H {
		z := s.C.Z[y*s.C.W : (y+1)*s.C.W]
		for i := range z {
			z[i] = int16(y)
		}
	}
	s.C.Base = 0
	s.Until, s.Ask, s.Sink = s.C.H, 2, s.C.H
	for i := range 256 {
		d := i - 128 // to the right, or down
		s.tx[i] = 142 + d*s.Side*3>>8
		s.ty[i] = 92 - d*(96+s.High)>>8
		s.tu[i] = 256 - d*4/5
	}
	for i := range s.low {
		d := max(0, 9-i*16/s.Zoom) // the last nine pixels above the ground
		s.low[i] = 256 - d*d
	}
}

// Forget drops what is remembered about pictures; call it when many new ones were made.
func (s *Stage) Forget() {
	s.lines, s.glass, s.bays = map[*Pic]*outline{}, map[*Pic][]int32{}, map[*Pic][]Bay{}
}

// profile gives the silhouette of a picture. What is above its foot counts, and nothing below its lower edge: the foot of a young crop
// lies deeper than that.
func (s *Stage) profile(p *Pic, fresh bool) *outline {
	if o, ok := s.lines[p]; ok && !fresh {
		return o
	}
	o := &s.mine
	if !fresh {
		o = &outline{}
		s.lines[p] = o
	}
	o.at, o.all = append(o.at[:0], 0), o.all[:0]
	for y := p.AY - 1; y >= 0; y-- {
		if y < p.H {
			row := p.P[y*p.Stride : y*p.Stride+p.W]
			for x := 0; x < p.W; x++ {
				if row[x] == 0 {
					continue
				}
				from := x
				for x+1 < p.W && row[x+1] != 0 {
					x++
				}
				o.all = append(o.all, run{int16(from - p.AX), int16(x - p.AX)})
			}
		}
		o.at = append(o.at, int32(len(o.all)))
	}
	return o
}

// ---- shadows of the sun

// SunShadow lays the outline of a thing on the ground: every row of it is moved by skew/256 to the left and by flat/256 back for each
// pixel of its height, flat < 0: towards us. What is close to the ground has a clear edge, what is high above it a soft one.
func (s *Stage) SunShadow(k Caster, skew, flat int) {
	p, st, z, W := k.P, s.Zoom>>3, max(1, s.Zoom>>4), s.C.W*2
	ay, lift := p.AY*s.Zoom>>4, k.Lift*s.Zoom>>4
	fl := max(abs(flat), 1)
	s.shady = true
	left, right := max(skew, 0)/fl, max(-skew, 0)/fl // so far the shadow moves on from one row to the next
	end := 2 * min(s.Until, s.C.H)
	for j := 0; j <= 2*ay*fl>>8; j++ {
		up := j * 128 / fl
		sy := (ay - 1 - up) * 16 / s.Zoom
		y := 2*k.Y + 1 - j - 2*lift*fl>>8
		if flat < 0 {
			y = 2*k.Y + j + 2*lift*fl>>8
		}
		if ay-1-up < 0 || sy >= p.H || y < 0 || y >= end {
			continue
		}
		row := p.P[sy*p.Stride : sy*p.Stride+p.W]
		h := up + lift
		x0 := 2*k.X + 1 - 2*h*skew>>8
		if k.Flip {
			x0 -= (p.W - 1 - p.AX) * st
		} else {
			x0 -= p.AX * st
		}
		soft, much := min(max(h-3*z, 0)*14/z, 255), 255-min(h/z, 60)*3/2 // it melts away with the height
		if k.Solid {
			row = filled(row, s.fill[:0])
		}
		for q := 0; q < p.W; q++ {
			u := q
			if k.Flip {
				u = p.W - 1 - q
			}
			if row[u] == 0 {
				continue
			}
			e := q + 1
			for e < p.W && (!k.Flip && row[e] != 0 || k.Flip && row[p.W-1-e] != 0) {
				e++
			}
			a, b := max(0, x0+q*st-left), min(W, x0+e*st+right)
			q = e
			if a >= b {
				continue
			}
			if v := uint8((255 - soft) * much >> 8); v > 0 {
				l := s.near[y*W+a : y*W+b]
				for i := range l {
					l[i] = max(l[i], v)
				}
			}
			if soft > 0 && y&1 == 0 {
				a, b = a>>1, (b+1)>>1
				l := s.far[y>>1*s.C.W+a : y>>1*s.C.W+b]
				v := uint8(soft * much >> 8)
				for i := range l {
					if k.Leafy && !s.Plain {
						n := Grain(a+i+s.OX+s.Breeze, (y>>1+s.OY)*2, 6, 5)
						if n > 150 { // where more of it comes through
							l[i] = max(l[i], uint8(int(v)*(256-(n-150)*5/4)>>8))
							continue
						}
					}
					l[i] = max(l[i], v)
				}
			}
		}
	}
}

// filled gives a row whose gaps are closed.
func filled(row, to []uint8) []uint8 {
	a, b := 0, len(row)-1
	for a <= b && row[a] == 0 {
		a++
	}
	for b > a && row[b] == 0 {
		b--
	}
	to = append(to, row...)
	for i := a; i <= b; i++ {
		to[i] = 1
	}
	return to
}

// BlockShadow is SunShadow for what is thick from front to back: houses, stalls, the well. Each slice of it throws the same shadow a
// little further back, all of them together are one shape with smooth sides.
func (s *Stage) BlockShadow(k Caster, skew, flat int) {
	st, z, W := s.Zoom>>3, max(1, s.Zoom>>4), s.C.W*2
	deep, fl, end := 2*(k.Deep-8)*s.Zoom>>4, max(flat, 1), 2*min(s.Until, s.C.H)
	o := s.profile(k.P, k.Fresh)
	tall := (len(o.at) - 1) * s.Zoom >> 4
	s.shady = true
	edge := func(up int) (a, b int) { // the columns that this height of it darkens
		h := min(up*16/s.Zoom, len(o.at)-2)
		l := o.all[o.at[h]:o.at[h+1]]
		if len(l) == 0 {
			return
		}
		a, b = int(l[0].a), int(l[len(l)-1].b)
		if k.Flip {
			a, b = -b, -a
		}
		x := 2*k.X + 1 - 2*up*skew>>8
		return x + a*st, x + (b+1)*st
	}
	soft := func(up int) int { return min(max(up-3*z, 0)*14/z, 255) }
	much := func(up int) int { return 255 - min(up/z, 60)*3/2 }
	for j := 0; ; j++ {
		y := 2*k.Y + 1 - j
		lo, hi := max(j-deep, 0)*128/fl, min(j*128/fl, tall-1)
		if lo >= tall || y < 0 {
			break
		}
		if y >= end {
			continue
		}
		// each height adds what the ones before did not reach; the darkest comes first
		melt := 22 * z // from here on it is all soft
		var a, b int
		fill := func(row []uint8, up, v, half int) {
			p, q := edge(up)
			if p >= q || v <= 0 {
				return
			}
			p, q = min(max(p>>half, 0), len(row)), min(max((q+half)>>half, 0), len(row))
			put := func(p, q int) {
				for i := p; i < q; i++ {
					row[i] = max(row[i], uint8(v))
				}
			}
			if a >= b {
				a, b = p, q
				put(p, q)
				return
			}
			if p < a {
				put(p, a)
				a = p
			}
			if q > b {
				put(b, q)
				b = q
			}
		}
		near := s.near[y*W : (y+1)*W]
		for up := lo; up <= min(hi, melt); up++ {
			fill(near, up, (255-soft(up))*much(up)>>8, 0)
		}
		if y&1 == 0 {
			a, b = 0, 0
			far, from := s.far[y>>1*s.C.W:(y>>1+1)*s.C.W], min(max(melt, lo), hi)
			for up := from; up <= hi; up++ {
				fill(far, up, soft(up)*much(up)>>8, 1)
			}
			for up := from - 1; up >= lo; up-- {
				fill(far, up, soft(up)*much(up)>>8, 1)
			}
		}
	}
}

// Dim takes a part of the sun away from a rectangle, a: 0..255.
func (s *Stage) Dim(x, y, w, h, a int) {
	s.shady = true
	for j := max(0, y); j < min(y+h, s.C.H); j++ {
		if x < s.C.W && x+w > 0 {
			row := s.far[j*s.C.W+max(x, 0) : j*s.C.W+min(x+w, s.C.W)]
			for i := range row {
				row[i] = max(row[i], uint8(a))
			}
		}
	}
}

// Contact darkens the ground round a foot of 2*rx x 2*ry pixels; it fades over r pixels, a: 0..255.
func (s *Stage) Contact(x, y, rx, ry, r, a int) {
	w := s.C.W
	k := 65536 / max(1, r*r)
	for j := max(0, y-ry-r); j <= min(s.C.H-1, y+ry+r); j++ {
		dy := max(0, abs(j-y)-ry) * s.Flat >> 4
		z, ao := s.C.Z[j*w:(j+1)*w], s.ao[j*w:(j+1)*w]
		for i := max(0, x-rx-r); i <= min(w-1, x+rx+r); i++ {
			dx := max(0, abs(i-x)-rx)
			if d := 256 - (dx*dx+dy*dy)*k>>8; d > 0 && int(z[i]) == j {
				ao[i] = uint8(255 - (255-int(ao[i]))*(65536-a*d*d>>8)>>16)
			}
		}
	}
}

// Room makes the corners of a room darker: its wall ends at row line.
func (s *Stage) Room(x0, y0, x1, y1, line, r int) {
	w := s.C.W
	k := func(d, r, a int) int { // how dark it is d pixels from an edge
		if d >= r {
			return 0
		}
		d = 256 - d*256/r
		return a * d >> 8 * d >> 8
	}
	for y := max(0, y0); y < min(s.C.H, y1); y++ {
		e := 256
		if y < line {
			e = e * (256 - k(y-y0, r*3/2, 110)) >> 8 * (256 - k(line-1-y, r, 90)) >> 8
		} else {
			e = e * (256 - k(y-line, r/2, 100)) >> 8
		}
		z, ao := s.C.Z[y*w:(y+1)*w], s.ao[y*w:(y+1)*w]
		for x := max(0, x0); x < min(w, x1); x++ {
			if f := int(z[x]); f != line && f != y {
				continue
			}
			q := e
			if d := min(x-x0, x1-1-x); d < r*2 {
				q = q * (256 - k(d, r*2, 90)) >> 8
			}
			ao[x] = uint8(255 - (255-int(ao[x]))*q>>8)
		}
	}
}

// haze blurs a part of a mask: every pixel becomes the mean of 2r+1 neighbours, across and down.
func (s *Stage) haze(m []uint8, w, x0, y0, x1, y1, r int) {
	n := x1 - x0
	if n <= r+1 || y1-y0 <= r+1 {
		return
	}
	d := 65536/(2*r+1) + 1
	for y := y0; y < y1; y++ {
		a, t := m[y*w+x0:y*w+x1], s.tmp[y*w+x0:y*w+x1]
		sum := int(a[0]) * (r + 1)
		for i := 1; i <= r; i++ {
			sum += int(a[i])
		}
		for i := range a {
			t[i] = uint8(min(sum*d>>16, 255))
			sum += int(a[min(i+r+1, n-1)]) - int(a[max(i-r, 0)])
		}
	}
	acc := s.acc[:n]
	for i, v := range s.tmp[y0*w+x0 : y0*w+x1] {
		acc[i] = int32(v) * int32(r+1)
	}
	for j := 1; j <= r; j++ {
		for i, v := range s.tmp[(y0+j)*w+x0 : (y0+j)*w+x1] {
			acc[i] += int32(v)
		}
	}
	for y := y0; y < y1; y++ {
		a, b := min(y+r+1, y1-1), max(y-r, y0)
		in, out, o := s.tmp[a*w+x0:a*w+x1], s.tmp[b*w+x0:b*w+x1], m[y*w+x0:y*w+x1]
		for i := range o {
			o[i] = uint8(min(int(acc[i])*d>>16, 255))
			acc[i] += int32(in[i]) - int32(out[i])
		}
	}
}

// Settle makes the edges of the shadows soft; after it no more of them can be added.
func (s *Stage) Settle() {
	if !s.shady {
		return
	}
	W, H := s.C.W*2, s.C.H*2
	Bands(0, H, 1, func(a, b int) {
		for y := a; y < b; y++ {
			r, t := s.near[y*W:(y+1)*W], s.tmp[y*W:(y+1)*W]
			copy(t[:2], r[:2])
			copy(t[W-2:], r[W-2:])
			for i := 2; i < W-2; i++ {
				t[i] = uint8((int(r[i-2]) + int(r[i+2]) + 4*(int(r[i-1])+int(r[i+1])) + 6*int(r[i])) >> 4)
			}
		}
	})
	Bands(0, H, 1, func(a, b int) {
		for y := a; y < b; y++ {
			line := func(j int) []uint8 { j = min(max(j, 0), H-1) * W; return s.tmp[j : j+W] }
			r, t, u, v, q, o := s.near[y*W:(y+1)*W], line(y-2), line(y-1), line(y), line(y+1), line(y+2)
			for i := range r {
				r[i] = uint8((int(t[i]) + int(o[i]) + 4*(int(u[i])+int(q[i])) + 6*int(v[i])) >> 4)
			}
		}
	})
	s.haze(s.far, s.C.W, 0, 0, s.C.W, s.C.H, 2)
	s.haze(s.far, s.C.W, 0, 0, s.C.W, s.C.H, 1)
}

// ---- lamps

// Shine adds a lamp. The things in l throw shadows if the lamp does.
func (s *Stage) Shine(q Lamp, l []Caster) {
	w, h := s.C.W, s.C.H
	r := q.R
	if q.Box[2] == 0 {
		q.Box = [4]int{0, 0, w, h}
	}
	x0, x1 := max(0, q.X-r, q.Box[0]), min(w, q.X+r+1, q.Box[2])
	y0, y1 := max(0, q.Y-q.H-r, q.Box[1]), min(h, q.Y+r*16/s.Flat+2, q.Box[3])
	if x0 >= x1 || y0 >= y1 || q.A <= 0 || r <= 0 {
		return
	}
	s.lit = true
	var some [4]bool
	if q.Cast && !s.Plain {
		for i := range s.cast {
			s.cast[i].box = [4]int{w, h, 0, 0}
		}
		for i := range l {
			if k := &l[i]; abs(k.X-q.X) < r+40 && abs(k.Y-q.Y) < r && k.Y > y0 && k.Y < y1+30 {
				s.throw(&q, k, x0, y0, x1, y1)
			}
		}
		wide := 2 + s.Zoom>>4 // how soft the soft ones are
		for i, r := range [4][2]int{{1, 0}, {wide, 2}, {1, 1}, {wide + 1, 2}} {
			v := &s.cast[i]
			b := &v.box
			if b[0] >= b[2] || b[1] >= b[3] {
				continue
			}
			n := r[0] + r[1] + 1
			*b = [4]int{max(b[0]-n, x0), max(b[1]-n, y0), min(b[2]+n, x1), min(b[3]+n, y1)}
			for _, r := range r {
				if r > 0 {
					s.haze(v.m, w, b[0], b[1], b[2], b[3], r)
				}
			}
			some[i] = true
		}
		defer func() { // the next lamp finds them empty
			for i, v := range s.cast {
				for y := v.box[1]; y < v.box[3] && some[i]; y++ {
					clear(v.m[y*w+v.box[0] : y*w+v.box[2]])
				}
			}
		}()
	}
	onGround, onWall := some[firmGround] || some[softGround], some[firmWall] || some[softWall]
	firm, soft, wfirm, wsoft := s.cast[firmGround].m, s.cast[softGround].m, s.cast[firmWall].m, s.cast[softWall].m
	cr, cg, cb := int(q.Col&255)*q.A>>8, int(q.Col>>8&255)*q.A>>8, int(q.Col>>16&255)*q.A>>8
	fr, fg, fb := &fall0, &fall1, &fall2 // warm light becomes redder with the distance, cold light bluer
	if cb > cr {
		fr, fb = fb, fr
	}
	r2 := r * r
	k10 := 1 << 30 / r2
	near, st := max(1, s.Before*s.Zoom>>4), max(1, s.Zoom>>4)
	cone := &cones[q.Cone]
	Bands(y0, y1, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			z, shape := s.C.Z[y*w+x0:y*w+x1], s.C.N[y*w+x0:y*w+x1]
			above := s.C.Z[max(y-st, 0)*w+x0:]
			out := s.lamp[(y*w+x0)*3 : (y*w+x1)*3]
			for i := range z {
				b := int(z[i])
				dx, dy, dz := x0+i-q.X, (b-q.Y)*s.Flat>>4, b-y-q.H
				d := dx*dx + dy*dy + dz*dz
				if d >= r2 {
					continue
				}
				m := 256
				if b != y { // it stands: we see its front, which is dark if the lamp is behind it
					m = min(max(176+(q.Y-b)*120/near, 64), 256)
					if n := shape[i]; n == 0 { // the edges that look at the lamp catch more of it, the others less
						e, side := 0, min(max(dx, -20), 20)
						if i >= st && int(z[i-st]) < b-4 {
							e = side
						}
						if i < len(z)-st && int(z[i+st]) < b-4 {
							e -= side
						}
						if dz < -3 && int(above[i]) < b-4 {
							e += 12
						}
						if q.Y < b {
							e *= 2
						}
						m = max(m+e*3, 40)
					} else if n < figured {
						m = m * min(max(236+((int(n&255)-128)*dz-(int(n>>8)-128)*dx)*3/r, 90), 400) >> 8
					}
				}
				if q.Cone > 0 {
					m = m * int(cone[dz*abs(dz)*256/(d|1)+256]) >> 8
				}
				if onWall && b != y && b == q.Wall {
					j := y*w + x0 + i
					m = m * (256 - min(int(wfirm[j])+int(wsoft[j]), 255)*172>>8) >> 8
				} else if onGround {
					g := b
					if b != y {
						if g = b + 2; q.Y < b {
							g = b - 7*s.Zoom>>4 - 2 // behind its own foot
						}
					}
					if g >= y0 && g < y1 {
						j := g*w + x0 + i
						k := min(int(firm[j])+int(soft[j]), 255)
						if b == q.Wall && b != y { // only its lowest part
							k = k * max(256-(b-y)*340/s.Zoom, 0) >> 8
						} else if b != y { // what is higher looks out of the shadow
							k = k * max(256-(b-y)*80/s.Zoom, 70) >> 8
						}
						m = m * (256 - k*226>>8) >> 8
					}
				}
				u := d * k10 >> 20
				o := out[i*3 : i*3+3]
				o[0] += uint16(cr * int(fr[u]) >> 9 * m >> 8)
				o[1] += uint16(cg * int(fg[u]) >> 9 * m >> 8)
				o[2] += uint16(cb * int(fb[u]) >> 9 * m >> 8)
			}
		}
	})
}

// throw lays the shadow of a thing that stands in the light of a lamp: every row of its silhouette, moved and widened away from the lamp.
// At its foot the shadow is dark and has a clear edge; the further it goes the weaker and the softer it is.
func (s *Stage) throw(q *Lamp, k *Caster, x0, y0, x1, y1 int) {
	w, zm := s.C.W, s.Zoom
	deep := max(k.Deep, 2) * zm >> 4
	cy := k.Y - deep/2
	if abs(k.X-q.X) < 5*zm>>4 && abs(cy-q.Y) < 4*zm>>4+deep/2+2 { // the lamp hangs on it
		return
	}
	o := s.profile(k.P, k.Fresh)
	fill := func(n, y, a, b, v int) {
		if v <= 0 || y < y0 || y >= y1 {
			return
		}
		a, b = max(a, x0), min(b, x1-1)
		if a > b {
			return
		}
		l := &s.cast[n]
		l.box = [4]int{min(l.box[0], a), min(l.box[1], y), max(l.box[2], b+1), max(l.box[3], y+1)}
		row := l.m[y*w+a : y*w+b+1]
		for i := range row {
			row[i] = max(row[i], uint8(v))
		}
	}
	onWall := q.Wall > 0 && q.Y > k.Y+1 && k.Y > q.Wall+7*zm>>4 // what leans on the wall throws none there
	tw, vw, sw := 0, 0, 0
	if onWall {
		tw = (q.Y - q.Wall) * 256 / (q.Y - k.Y)
		vw, sw = min(255, (4*256-tw)*255/600), min(max((tw-290)*256/400, 0), 256)
		onWall = tw < 4*256
	}
	rows := len(o.at) - 1
	step := 1 + rows/44
	for h := 0; h < rows; h += step {
		h0, h1 := (h+k.Lift)*zm>>4, (h+step+k.Lift)*zm>>4
		t0, t1 := 5*256, 5*256
		if h0 < q.H*9/10 {
			t0, t1 = q.H*256/(q.H-h0), min(q.H*256/max(q.H-h1, 1), 5*256) // 256: at its foot
		}
		ya, yb := q.Y+(cy-q.Y)*t0>>8, q.Y+(cy-q.Y)*t1>>8
		for _, r := range o.all[o.at[h]:o.at[h+1]] {
			a, b := int(r.a), int(r.b)
			if k.Flip {
				a, b = -b, -a
			}
			a, b = a*zm>>4, (b+1)*zm>>4-1
			if t0 < 5*256 {
				n := max(abs(yb-ya), 1)
				aside := abs((k.X+(a+b)/2-q.X)*(t1-t0)) >> 8 / max((b-a)*t0>>9, 1) // it goes to the side: more pieces, and all of them thick
				n = min(max(n, aside+1), 48)
				for i := 0; i <= n; i++ {
					t := t0 + (t1-t0)*i/n
					xa, xb, d := q.X+(k.X+a-q.X)*t>>8, q.X+(k.X+b-q.X)*t>>8, max(1, deep*t>>9)
					v, f := min(255, (5*256-t)*255/900), min(max((t-330)*256/560, 0), 256)
					from, to := 0, 0
					if i == 0 || aside > 0 {
						from = -d
					}
					if i == n || aside > 0 {
						to = d
					}
					if yb < ya {
						from, to = -to, -from
					}
					for j := from; j <= to; j++ {
						in, y := (xb-xa)*j*j/(d*d*3+1)/2, ya+(yb-ya)*i/n+j
						fill(firmGround, y, xa+in, xb-in, v*(256-f)>>8)
						fill(softGround, y, xa+in, xb-in, v*f>>8)
					}
				}
			}
			if onWall {
				xa, xb := q.X+(k.X+a-q.X)*tw>>8, q.X+(k.X+b-q.X)*tw>>8
				for z := q.H + (h0-q.H)*tw>>8; z <= q.H+(h1-q.H)*tw>>8; z++ {
					fill(firmWall, q.Wall-z, xa, xb, vw*(256-sw)>>8)
					fill(softWall, q.Wall-z, xa, xb, vw*sw>>8)
				}
			}
		}
	}
}

// Window lets the sun fall through a window: its panes lie on the floor with the bars between them, and bend over what stands there.
// Shadows of the things in the room must have been laid towards us and settled.
func (s *Stage) Window(q Pane) {
	w, st, p := s.C.W, max(1, s.Zoom>>4), q.P
	left, top := q.X-p.AX*st, q.Y-p.AY*st
	if q.Flip {
		left = q.X - (p.W-1-p.AX)*st
	}
	right, bottom := left+p.W*st, top+p.H*st
	cr, cg, cb := int(q.Col&255)*q.A>>5, int(q.Col>>8&255)*q.A>>5, int(q.Col>>16&255)*q.A>>5
	see := func(x, y int) int {
		if x < left || y < top || x >= right || y >= bottom {
			return 0
		}
		i := (x - left) / st
		if q.Flip {
			i = p.W - 1 - i
		}
		if v := p.P[(y-top)/st*p.Stride+i]; v >= q.G0 && v <= q.G1 {
			return 64
		}
		return 0
	}
	s.lit = true
	for y := max(0, q.Box[1]); y < min(s.C.H, q.Box[3]); y++ {
		z := s.C.Z[y*w : (y+1)*w]
		for x := max(0, q.Box[0]); x < min(w, q.Box[2]); x++ {
			b := int(z[x])
			if b <= q.Line+1 {
				continue
			}
			d := (b - q.Line) * s.Flat >> 4
			yy, xx, o := q.Line-(b-y)-d*q.Drop>>8, x-d*q.Side>>8, 1+d>>5
			if xx < left-o || xx >= right+o || yy < top-o || yy >= bottom+o {
				continue
			}
			k := see(xx-o, yy-o) + see(xx+o, yy-o) + see(xx-o, yy+o) + see(xx+o, yy+o)
			if k == 0 {
				continue
			}
			if b != y {
				k = k * 100 >> 8 // it comes from behind
			} else if s.shady {
				k = k * (256 - min(255, int(s.near[(2*y*w+x)*2])+int(s.far[y*w+x]))) >> 8
			}
			l := s.lamp[(y*w+x)*3 : (y*w+x)*3+3]
			l[0] += uint16(cr * k >> 8)
			l[1] += uint16(cg * k >> 8)
			l[2] += uint16(cb * k >> 8)
		}
	}
}

// Shines adds the light of a window: a soft pool before its wall, strongest a step away from it. Whoever stands in it throws a soft
// shadow towards us; we see him from the dark side, only his upper edge catches some of it.
func (s *Stage) Shines(q Bay, l []Caster) {
	w, h, zm := s.C.W, s.C.H, s.Zoom
	reach := bayReach * zm >> 4
	x0, x1 := max(0, q.X-q.A-reach), min(w, q.X+q.A+reach+1)
	y0, y1 := max(0, q.Y-q.H-q.B-8*zm>>4), min(h, q.Y+reach*16/s.Flat+2)
	if x0 >= x1 || y0 >= y1 || q.P <= 0 {
		return
	}
	s.lit = true
	dark, some := s.cast[softGround].m, false
	if q.Cast && !s.Plain {
		for i := range s.cast {
			s.cast[i].box = [4]int{w, h, 0, 0}
		}
		lamp := Lamp{X: q.X, Y: q.Y - 3*zm>>4, H: q.H + 10*zm>>4}
		for i := range l {
			if k := &l[i]; abs(k.X-q.X) < q.A+reach && k.Y > q.Y+3*zm>>4 && k.Y < y1+10*zm>>4 {
				s.throw(&lamp, k, x0, y0, x1, y1)
			}
		}
		a, b := &s.cast[firmGround], &s.cast[softGround].box
		for y := a.box[1]; y < a.box[3]; y++ { // all of it is soft
			from, to := a.m[y*w+a.box[0]:y*w+a.box[2]], dark[y*w+a.box[0]:y*w+a.box[2]]
			for i, v := range from {
				to[i] = max(to[i], v)
			}
			clear(from)
		}
		*b = [4]int{max(min(a.box[0], b[0])-5, x0), max(min(a.box[1], b[1])-5, y0), min(max(a.box[2], b[2])+5, x1), min(max(a.box[3], b[3])+5, y1)}
		if b[0] < b[2] && b[1] < b[3] {
			some = true
			for range 2 {
				s.haze(dark, w, b[0], b[1], b[2], b[3], 2)
			}
			defer func() {
				for y := b[1]; y < b[3]; y++ {
					clear(dark[y*w+b[0] : y*w+b[2]])
				}
			}()
		}
	}
	cr, cg, cb := int(q.Col&255), int(q.Col>>8&255), int(q.Col>>16&255)
	a, st := q.N*q.P*6, max(1, zm>>4)
	low, half := (q.H-q.B*2/5)*16/zm, q.A*7/10
	Bands(y0, y1, 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			z, above := s.C.Z[y*w+x0:y*w+x1], s.C.Z[max(y-st, 0)*w+x0:]
			out := s.lamp[(y*w+x0)*3 : (y*w+x1)*3]
			for i := range z {
				b := int(z[i])
				if b <= q.Y {
					continue
				}
				d, dx, dz := (b-q.Y)*s.Flat/zm, max(abs(x0+i-q.X)-half, 0)*16/zm, low
				if b != y {
					dz = max(abs(b-y-q.H)-q.B/2, 0) * 16 / zm
				}
				u := dx*dx + d*d + dz*dz
				if u >= len(bayFloor) {
					continue
				}
				e, sh := 0, 205
				if b == y {
					e = a * (d + 3) * (q.H*16/zm + 6) * int(bayFloor[u]) >> 30
				} else {
					e, sh = a*(d+3)*int(bayFront[u])>>30, 82
					if int(above[i]) < b-4 {
						e = e * 5 >> 3
					} else {
						e = e * 3 >> 4
					}
				}
				if g := b + 2*b2n(b != y); some && g < h {
					e = e * (256 - int(dark[g*w+x0+i])*sh>>8) >> 8
				}
				t, o := int(bayRoot[u]), out[i*3:i*3+3]
				o[0] += uint16(cr * e >> 5)
				o[1] += uint16(cg * e >> 5 * (256 - t*56>>8) >> 8)
				o[2] += uint16(cb * e >> 5 * (256 - t*115>>8) >> 8)
			}
		}
	})
}

func b2n(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Bays finds the windows of a picture; the bars between its panes, up to three pixels thick, do not part a window. X, H, A and B are in
// pixels of the picture, from its anchor.
func (s *Stage) Bays(p *Pic, g0, g1 uint8) []Bay {
	if l, ok := s.bays[p]; ok {
		return l
	}
	var l []Bay
	seen := make([]bool, p.W*p.H)
	is := func(x, y int) bool {
		if x < 0 || y < 0 || x >= p.W || y >= p.H || seen[y*p.W+x] {
			return false
		}
		v := p.P[y*p.Stride+x]
		return v >= g0 && v <= g1
	}
	for i := range seen {
		if !is(i%p.W, i/p.W) {
			continue
		}
		seen[i] = true
		x0, y0, x1, y1, n := p.W, p.H, 0, 0, 0
		for todo := []int{i}; len(todo) > 0; {
			x, y := todo[len(todo)-1]%p.W, todo[len(todo)-1]/p.W
			todo = todo[:len(todo)-1]
			x0, y0, x1, y1, n = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1), n+1
			for v := y - 3; v <= y+3; v++ {
				for u := x - 3; u <= x+3; u++ {
					if is(u, v) {
						seen[v*p.W+u] = true
						todo = append(todo, v*p.W+u)
					}
				}
			}
		}
		if n >= 6 {
			l = append(l, Bay{X: (x0+x1)/2 - p.AX, H: p.AY - (y0+y1)/2, A: (x1 - x0) / 2, B: (y1 - y0) / 2, N: min(n, 190)})
		}
	}
	s.bays[p] = l
	return l
}

// Spill lets the light of a room fall out of the windows of a house at night: they lie on the ground before it with the bars between them,
// and grow wider, softer and weaker with the distance. The lamp hangs high above the floor and deep behind the wall; reach tells how far
// its light goes.
func (s *Stage) Spill(q Pane, high, deep, reach int) {
	w, st, p := s.C.W, max(1, s.Zoom>>4), q.P
	left, top := q.X-p.AX*st, q.Y-p.AY*st
	if q.Flip {
		left = q.X - (p.W-1-p.AX)*st
	}
	right := left + p.W*st
	cr, cg, cb := int(q.Col&255)*q.A>>5, int(q.Col>>8&255)*q.A>>5, int(q.Col>>16&255)*q.A>>5
	sum, row := s.glassOf(p, q.G0, q.G1), p.W+1
	upTo := func(u, v int) int { // the glass above and to the left of a point, which is given in 1/256 of a pixel; times 1<<16
		u, v = min(max(u, 0), p.W<<8-1), min(max(v, 0), p.H<<8-1)
		i, a, b := v>>8*row+u>>8, u&255, v&255
		return (int(sum[i])*(256-a)+int(sum[i+1])*a)*(256-b) + (int(sum[i+row])*(256-a)+int(sum[i+row+1])*a)*b
	}
	wide := (right - left) * (deep + reach) / (2 * deep) // of the light where it ends
	mid := q.X<<8 + st*128
	for y := max(0, q.Line-high); y < min(s.C.H, q.Line+reach); y++ {
		z, half := s.C.Z[y*w:(y+1)*w], wide
		if y > q.Line {
			half = min(half, (right-left)*(deep+y-q.Line)/(2*deep)+4)
		}
		for x := max(0, q.X-half); x < min(w, q.X+half); x++ {
			b := int(z[x])
			d := b - q.Line
			if d < 1 || d >= reach {
				continue
			}
			t := d << 16 / (deep + d) // of the way from here to the lamp it is so far to the wall
			u, v := x<<8+128, (b-y)<<8
			u, v = u+(mid-u)*t>>16, v+(high<<8-v)*t>>16
			u, v = (u-left<<8)/st, ((q.Line-top)<<8-v)/st
			if q.Flip {
				u = p.W<<8 - u
			}
			o := (150 + d*10) / st // the spot on the window that this point sees
			k := (upTo(u+o, v+o) - upTo(u-o, v+o) - upTo(u+o, v-o) + upTo(u-o, v-o)) * 64 / (o * o)
			if k <= 0 {
				continue
			}
			if b != y { // it comes from behind
				k = k * 90 >> 8
			}
			f := (reach - d) * 256 / reach
			k = k * f >> 8 * (128 + f/2) >> 8
			l := s.lamp[(y*w+x)*3 : (y*w+x)*3+3]
			l[0] += uint16(cr * k >> 8)
			l[1] += uint16(cg * k >> 8)
			l[2] += uint16(cb * k >> 8)
		}
	}
	s.lit = true
}

// glassOf counts the pixels of glass above and to the left of every corner of a picture.
func (s *Stage) glassOf(p *Pic, g0, g1 uint8) []int32 {
	if l, ok := s.glass[p]; ok {
		return l
	}
	w := p.W + 1
	l := make([]int32, w*(p.H+1))
	for y := range p.H {
		n := int32(0)
		for x := range p.W {
			if v := p.P[y*p.Stride+x]; v >= g0 && v <= g1 {
				n++
			}
			l[(y+1)*w+x+1] = l[y*w+x+1] + n
		}
	}
	s.glass[p] = l
	return l
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// ---- everything falls on the picture

// Light lets everything fall on the picture: from everywhere, from the sun and from the lamps. What is brighter than the screen can
// show goes into the glow.
func (s *Stage) Light() {
	clear(s.glow)
	s.gather()
	s.hues()
	Bands(0, s.C.H, 2, func(a, b int) {
		for y := a; y < b; y++ {
			s.row(y)
		}
	})
}

// daylight is what comes from everywhere, and what the sun or the moon adds.
type daylight struct{ amb, sun [3]int }

// hues works out how things with a strong colour of their own look in the light of the hour. Violet light on green grass makes grey, and on
// orange it makes red: true to nature, but muddy. So leaves stay green in the evening and turn to teal in shadows and at night, and
// earth, wood and he himself stay orange. Stone, snow and walls do take the colour, but no more of it than lilac: they do not turn pink.
// Water stays blue: a red sun would turn it green, and with the pink of the sky in it that is grey, too.
func (s *Stage) hues() {
	a, u := s.Amb, s.Sun
	s.leaf, s.wood, s.stone, s.sea, s.red = daylight{a, u}, daylight{a, u}, daylight{a, u}, daylight{a, u}, 0
	if !s.Hues {
		return
	}
	d := min(max((200-(a[0]+a[1]+a[2])/3)*256/75, 0), 256)         // 0 in the brightest day, 256 at night
	d = d * (256 - min((u[0]+u[1]+u[2])*256/225, 256)*205>>8) >> 8 // and little as long as the sun makes it gold
	m := (a[0] + a[1]) / 2
	s.leaf.amb = [3]int{m * (256 - d*115>>8) >> 8, max(m, a[1]), a[2] * (256 + d*79>>8) >> 8}
	m = (u[0] + u[1]) / 2
	k := min(max((250-u[0]-u[1]-u[2])*256/90, 128), 243) // leaves in the sun of the afternoon may be yellow
	s.leaf.sun = [3]int{u[0] + (min(m, u[0])-u[0])*k>>8, u[1] + (max(m, u[1])-u[1])*k>>8, u[2]}
	s.red = min(max((u[0]-u[2]-60)*256/80, 0), 256)
	m = (u[0] + u[1] + u[2]) / 3
	for i, cool := range [3]int{128, 243, 371} {
		s.sea.amb[i] = s.leaf.amb[i] + (a[i]-s.leaf.amb[i])*s.red>>8
		s.sea.sun[i] = s.leaf.sun[i] + (m*cool>>8-s.leaf.sun[i])*s.red>>8
	}
	for _, q := range []*[3]int{&s.wood.amb, &s.wood.sun} {
		if q[0] > q[1] {
			q[1] += (q[0] - q[1]) * 120 >> 8
		}
		if q[2] > q[1] {
			q[2] -= (q[2] - q[1]) * 110 >> 8
		}
	}
	s.stone.amb[1] += max(a[2]-a[1], 0) * 26 >> 8
	s.stone.amb[2] -= max(u[0]-u[2], 0) * max(a[2]-a[1], 0) >> 8 // a red sun under a blue sky: rose, but no magenta
	s.stone.sun[1] += max(u[0]-u[1], 0) * 80 >> 8
}

// own gives the light of the hour for a colour.
func (s *Stage) own(r, g, b int) (a, u [3]int) {
	a, u = s.Amb, s.Sun
	if !s.Hues {
		return
	}
	leaf := 0
	if g > b {
		leaf = min((g-b)*256/70, 256) * min(max((g-r-4)*256/14, 0), 256) >> 8 // the yellow grass of autumn is not green
	}
	wood := 0
	if r > b {
		wood = min((r-b)*256/90, 256) * (256 - leaf) >> 8
	}
	sea := min(max((min(g, b)-r-24)*256/60, 0), 256-leaf)
	stone := 256 - leaf - wood - sea
	for k := range 3 {
		a[k] = (s.leaf.amb[k]*leaf + s.wood.amb[k]*wood + s.stone.amb[k]*stone + s.sea.amb[k]*sea) >> 8
		u[k] = (s.leaf.sun[k]*leaf + s.wood.sun[k]*wood + s.stone.sun[k]*stone + s.sea.sun[k]*sea) >> 8
	}
	return
}

func (s *Stage) row(y int) {
	c := s.C
	w, h, W := c.W, c.H, c.W*2
	row, z, shape, ao := c.P[y*w:(y+1)*w], c.Z[y*w:(y+1)*w], c.N[y*w:(y+1)*w], s.ao[y*w:(y+1)*w]
	zu, zd := c.Z[max(y-1, 0)*w:], c.Z[min(y+1, h-1)*w:]
	o0, o1 := s.F.P[2*y*W:(2*y+1)*W], s.F.P[(2*y+1)*W:(2*y+2)*W]
	n0, n1 := s.near[2*y*W:(2*y+1)*W], s.near[(2*y+1)*W:(2*y+2)*W]
	gl := s.glow[y>>1*s.bw*3 : (y>>1+1)*s.bw*3]
	sunny := s.shady && s.Sun[0]+s.Sun[1]+s.Sun[2] > 0
	st, rimX, rimY, tint := max(1, s.Zoom>>4), s.Side*3>>4, s.High>>2, s.Tint
	above := c.Z[max(y-st, 0)*w:]
	for x, p := range row {
		e := int(p >> 24)
		if e >= 253 {
			if e != 254 {
				n := int32(8) // 253: a window with light behind it, it shines only a little
				if e == 253 {
					n = 3
				}
				p &= 0xFFFFFF
				o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = p, p, p, p
				q := gl[x>>1*3 : x>>1*3+3]
				q[0] += int32(p&255) * n >> 3
				q[1] += int32(p>>8&255) * n >> 3
				q[2] += int32(p>>16) * n >> 3
			} else {
				s.distant(x, y, p, o0, o1)
			}
			continue
		}
		r, g, b := int(p&255), int(p>>8&255), int(p>>16&255)
		f, i := int(z[x]), y*w+x
		ka, kf := 256-int(ao[x]), 256
		amb, sun := s.own(r, g, b)
		if v := shape[x]; v > figured {
			q := &s.figs[v&255-1]
			l := [3]int{}
			for k := range l {
				l[k] = max(amb[k]+sun[k]*q.sun>>8, e) + q.lamp[k]>>3
			}
			p, _ = s.under(r, g, b, l[0], l[1], l[2])
			o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = p, p, p, p
			continue
		} else if v != 0 {
			kf, ka = max(s.tx[v>>8]+s.ty[v&255], 20), ka*s.tu[v&255]>>8
		} else if f != y { // it is flat, but its edges tell where the sun stands
			if x >= st && int(z[x-st]) < f-4 {
				kf -= rimX
			}
			if x < w-st && int(z[x+st]) < f-4 {
				kf += rimX
			}
			if int(above[x]) < f-4 {
				kf += rimY
			}
		}
		v0, v1, v2, v3 := 256, 256, 256, 256
		if f == y {
			kf = kf * (512 - int(ao[x])) >> 9
			if sunny {
				m := 256 - int(s.far[i])
				gx, gy := 0, 0
				if x > 0 && x < w-1 {
					gx = (int(s.far[i-1]) - int(s.far[i+1])) >> 3
				}
				if y > 0 && y < h-1 {
					gy = (int(s.far[i-w]) - int(s.far[i+w])) >> 3
				}
				v0, v1, v2, v3 = max(m-gx-gy-int(n0[2*x]), 0), max(m+gx-gy-int(n0[2*x+1]), 0), max(m-gx+gy-int(n1[2*x]), 0), max(m+gx+gy-int(n1[2*x+1]), 0)
			}
		} else {
			up := f - y
			if up >= 0 && up < len(s.low) {
				ka, kf = ka*s.low[up]>>8, kf*s.low[up]>>8
			}
			if j := f + s.Ask; sunny && j >= 0 && j < h { // in the shadow if the ground before it is, but higher up less so
				k := min(255, int(s.near[(2*j*w+x)*2])+int(s.far[j*w+x]))
				v0 = 256 - k*min(max(0, 220-up*40/s.Zoom*4), 220)>>8
				v1, v2, v3 = v0, v0, v0
			}
		}
		a0, a1, a2 := amb[0]*ka>>8, amb[1]*ka>>8, amb[2]*ka>>8
		s0, s1, s2 := sun[0]*kf>>8, sun[1]*kf>>8, sun[2]*kf>>8
		if e > 0 {
			a0, a1, a2 = max(a0, e), max(a1, e), max(a2, e)
		}
		if s.lit {
			j := i * 3
			l := s.lamp[j : j+3]
			l0, l1, l2 := int(l[0]), int(l[1]), int(l[2])
			if l0|l1|l2 != 0 {
				// a surface throws back some of the light of a lamp in the colour of the lamp and not in its own
				lum := (r*77 + g*150 + b*29) * tint >> 8
				k0, k1, k2 := min(256-tint+lum*inv[r]>>16, 512), min(256-tint+lum*inv[g]>>16, 512), min(256-tint+lum*inv[b]>>16, 512)
				l0, l1, l2 = l0*k0>>8, l1*k1>>8, l2*k2>>8
				a, b2, u, d := j, j, j, j
				if x > 0 && int(z[x-1]) == f {
					a = j - 3
				}
				if x < w-1 && int(z[x+1]) == f {
					b2 = j + 3
				}
				if t := int(zu[x]); y > 0 && (t == f || f == y && t == y-1) {
					u = j - 3*w
				}
				if t := int(zd[x]); y < h-1 && (t == f || f == y && t == y+1) {
					d = j + 3*w
				}
				m := s.lamp
				gx0, gx1, gx2 := (int(m[b2])-int(m[a]))*k0>>11, (int(m[b2+1])-int(m[a+1]))*k1>>11, (int(m[b2+2])-int(m[a+2]))*k2>>11
				gy0, gy1, gy2 := (int(m[d])-int(m[u]))*k0>>11, (int(m[d+1])-int(m[u+1]))*k1>>11, (int(m[d+2])-int(m[u+2]))*k2>>11
				var o int
				if gx0|gx1|gx2|gy0|gy1|gy2 == 0 && v0 == v1 && v0 == v2 && v0 == v3 { // the same light on all four
					o0[2*x], o = s.under(r, g, b, a0+s0*int(edgeRed[v0])>>8+l0>>3, a1+s1*v0>>8+l1>>3, a2+s2*int(edgeBlue[v0])>>8+l2>>3)
					o0[2*x+1], o1[2*x], o1[2*x+1] = o0[2*x], o0[2*x], o0[2*x]
					if o > 0 {
						q := gl[x>>1*3 : x>>1*3+3]
						q[0] += int32(int(o0[2*x]&255) * o >> 10)
						q[1] += int32(int(o0[2*x]>>8&255) * o >> 10)
						q[2] += int32(int(o0[2*x]>>16&255) * o >> 10)
					}
					continue
				}
				o0[2*x], o = s.under(r, g, b, a0+s0*int(edgeRed[v0])>>8+(l0-gx0-gy0)>>3, a1+s1*v0>>8+(l1-gx1-gy1)>>3, a2+s2*int(edgeBlue[v0])>>8+(l2-gx2-gy2)>>3)
				o0[2*x+1], _ = s.under(r, g, b, a0+s0*int(edgeRed[v1])>>8+(l0+gx0-gy0)>>3, a1+s1*v1>>8+(l1+gx1-gy1)>>3, a2+s2*int(edgeBlue[v1])>>8+(l2+gx2-gy2)>>3)
				o1[2*x], _ = s.under(r, g, b, a0+s0*int(edgeRed[v2])>>8+(l0-gx0+gy0)>>3, a1+s1*v2>>8+(l1-gx1+gy1)>>3, a2+s2*int(edgeBlue[v2])>>8+(l2-gx2+gy2)>>3)
				o1[2*x+1], _ = s.under(r, g, b, a0+s0*int(edgeRed[v3])>>8+(l0+gx0+gy0)>>3, a1+s1*v3>>8+(l1+gx1+gy1)>>3, a2+s2*int(edgeBlue[v3])>>8+(l2+gx2+gy2)>>3)
				if o > 0 {
					q := gl[x>>1*3 : x>>1*3+3]
					q[0] += int32(int(o0[2*x]&255) * o >> 10)
					q[1] += int32(int(o0[2*x]>>8&255) * o >> 10)
					q[2] += int32(int(o0[2*x]>>16&255) * o >> 10)
				}
				continue
			}
		}
		o0[2*x], _ = s.under(r, g, b, a0+s0*int(edgeRed[v0])>>8, a1+s1*v0>>8, a2+s2*int(edgeBlue[v0])>>8)
		if v0 == v1 && v0 == v2 && v0 == v3 {
			o0[2*x+1], o1[2*x], o1[2*x+1] = o0[2*x], o0[2*x], o0[2*x]
			continue
		}
		o0[2*x+1], _ = s.under(r, g, b, a0+s0*int(edgeRed[v1])>>8, a1+s1*v1>>8, a2+s2*int(edgeBlue[v1])>>8)
		o1[2*x], _ = s.under(r, g, b, a0+s0*int(edgeRed[v2])>>8, a1+s1*v2>>8, a2+s2*int(edgeBlue[v2])>>8)
		o1[2*x+1], _ = s.under(r, g, b, a0+s0*int(edgeRed[v3])>>8, a1+s1*v3>>8, a2+s2*int(edgeBlue[v3])>>8)
	}
}

// under gives a colour under a light. The second number tells how much too bright it is for the screen.
func (s *Stage) under(r, g, b, lr, lg, lb int) (uint32, int) {
	m := max(lr, lg, lb)
	if m > 230 {
		t := int(tone[min(m, 2047)])
		lr, lg, lb = lr*t>>14, lg*t>>14, lb*t>>14
	} else if m < 190 && s.Night > 0 { // in the dark one sees less colour
		k := (190 - m) * s.Night >> 9
		y := (r*77 + g*150 + b*29) >> 8
		r, g, b = r+(y-r)*k>>8, g+(y-g)*k>>8, b+(y-b)*k>>8
	}
	r, g, b = r*max(lr, 0)>>8, g*max(lg, 0)>>8, b*max(lb, 0)>>8
	m = max(r, g, b)
	if m <= knee {
		return uint32(r | g<<8 | b<<16), 0
	}
	t, o := int(fit[min(m, len(fit)-1)]), min(max(m-255, 0), 200)
	r, g, b = r*t>>14, g*t>>14, b*t>>14
	if o > 0 { // the brightest spots are a little paler, but they keep their colour
		v, k := max(r, g, b), o*3>>3
		r, g, b = r+(v-r)*k>>8, g+(v-g)*k>>8, b+(v-b)*k>>8
	}
	return uint32(r | g<<8 | b<<16), o
}

// distant paints a pixel of the sky or the land far behind: smooth, out of focus.
func (s *Stage) distant(x, y int, p uint32, o0, o1 []uint32) {
	c := s.C
	w, i := c.W, y*c.W+x
	l, r, u, d := p, p, p, p
	if x > 0 && c.P[i-1]>>24 == 254 {
		l = c.P[i-1]
	}
	if x < w-1 && c.P[i+1]>>24 == 254 {
		r = c.P[i+1]
	}
	if y > 0 && c.P[i-w]>>24 == 254 {
		u = c.P[i-w]
	}
	if y < c.H-1 && c.P[i+w]>>24 == 254 {
		d = c.P[i+w]
	}
	if l == p && r == p && u == p && d == p {
		p &= 0xFFFFFF
		o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = p, p, p, p
		return
	}
	var a, b, e, f uint32
	for k := 0; k < 24; k += 8 {
		m := int(p >> k & 255)
		gx, gy := (int(r>>k&255)-int(l>>k&255))>>3, (int(d>>k&255)-int(u>>k&255))>>3
		a |= uint32(min(max(m-gx-gy, 0), 255)) << k
		b |= uint32(min(max(m+gx-gy, 0), 255)) << k
		e |= uint32(min(max(m-gx+gy, 0), 255)) << k
		f |= uint32(min(max(m+gx+gy, 0), 255)) << k
	}
	o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = a, b, e, f
}

// ---- on the lit picture

// more adds light to a colour.
func more(p, col uint32, a int) uint32 {
	return min(255, p&255+(col&255)*uint32(a)>>8) | min(255, p>>8&255+(col>>8&255)*uint32(a)>>8)<<8 | min(255, p>>16&255+(col>>16&255)*uint32(a)>>8)<<16
}

// Mirror lets water and wet ground show what stands on it, upside down and moved by the waves; far and near are the colours that come
// from the sky at the upper and at the lower edge of the picture, tint tells how much of them the water takes. Open water takes less of a
// golden sky, or it would be grey; what it has of the gold are the glints that View.glints lays on it.
func (s *Stage) Mirror(t int, far, near uint32, tint, amount int) {
	c, f := s.C, s.F
	w, h, W := c.W, c.H, c.W*2
	some := false
	for y := range h {
		wet, z, b := s.Wet[y*w:(y+1)*w], c.Z[y*w:(y+1)*w], s.bank[y*w:(y+1)*w]
		for x, v := range wet {
			b[x] = int16(y)
			if v != 0 && int(z[x]) == y {
				some = true
				if y > 0 {
					b[x] = s.bank[(y-1)*w+x]
				} else {
					b[x] = -99
				}
			}
		}
	}
	if !some {
		return
	}
	open := tint * (256 - s.red*141>>8) >> 8
	Bands(0, h, 1, func(ya, yb int) {
		for Y := 2 * ya; Y < 2*yb; Y++ {
			y := Y >> 1
			wave := Sin(Y*5 + t*2)
			jump := Grain(Y, t/9, 3, 8) - 128
			sky := Mix(far, near, y*256/h)
			for x := range w {
				i := y*w + x
				v := int(s.Wet[i])
				if v == 0 || int(c.Z[i]) != y {
					continue
				}
				d := y - int(s.bank[i])
				q := f.P[Y*W+2*x : Y*W+2*x+2]
				if d < 76 && s.bank[i] >= 0 {
					sx := 2*x + wave*min(d, 12)>>16
					if v < 200 { // stones scatter it
						sx = 2*x + jump*min(d+4, 24)>>9
					}
					if sy := y - 2*d - 3; sy >= 0 && sx >= 0 && sx < W-1 {
						g := int(c.Z[sy*w+sx>>1])
						if g != sy && abs(g-int(s.bank[i])) < 26 && 2*g-1-y >= 0 && 2*g-1-y < h && int(c.Z[(2*g-1-y)*w+sx>>1]) == g {
							a := amount * (84 - d) / 84 * v >> 8
							src := f.P[(4*g-1-Y)*W+sx:]
							u, e := src[0], src[1]
							if sx&1 == 1 { // the next one may belong to the water
								e = u
							}
							q[0], q[1] = Mix(q[0], u, a), Mix(q[1], e, a)
							continue
						}
					}
				}
				a := tint * v >> 8
				if v == 255 {
					a = open
				}
				q[0], q[1] = Mix(q[0], sky, a), Mix(q[1], sky, a)
			}
		}
	})
}

// Streak is the broken column of light under a lamp on water and wet ground.
func (s *Stage) Streak(q Lamp, t, a int) {
	c := s.C
	w, W, H := c.W, c.W*2, c.H*2
	x, y, long := 2*q.X, 2*(q.Y+q.H), 2*q.H+30
	for Y := max(0, 2*q.Y); Y < min(H, y+long); Y++ {
		d := abs(Y - y)
		fade := 256 - d*256/long
		wide := 3 + d/7
		mid := x + Sin(Y*13+t*3)*min(d, 30)>>18
		k := (Grain(Y, t/7, 3, 9) - 70) * 2
		if fade <= 0 || k <= 0 {
			continue
		}
		fade = fade * min(k, 256) >> 8 * a >> 8
		for X := max(0, mid-wide*2); X < min(W, mid+wide*2); X++ {
			i := Y>>1*w + X>>1
			if s.Wet[i] == 0 || int(c.Z[i]) != Y>>1 {
				continue
			}
			e := 256 - abs(X-mid)*128/wide
			o := &s.F.P[Y*W+X]
			*o = more(*o, q.Col, e*e>>8*fade>>8*int(s.Wet[i])>>8)
		}
	}
}

// LightAt tells how bright it is before a pixel of C, 256: colours as they are.
func (s *Stage) LightAt(x, y int) (r, g, b int) {
	x, y = min(max(x, 0), s.C.W-1), min(max(y, 0), s.C.H-1)
	r, g, b = s.Amb[0]+s.Sun[0]*3>>2, s.Amb[1]+s.Sun[1]*3>>2, s.Amb[2]+s.Sun[2]*3>>2
	if s.lit {
		l := s.lamp[(y*s.C.W+x)*3:]
		r, g, b = r+int(l[0])>>3, g+int(l[1])>>3, b+int(l[2])>>3
	}
	return min(r, 420), min(g, 420), min(b, 420)
}

// Shaded tells how much shadow lies on a pixel of the ground, 0..510.
func (s *Stage) Shaded(x, y int) int {
	if !s.shady {
		return 0
	}
	return int(s.far[y*s.C.W+x]) + int(s.near[(2*y*s.C.W+x)*2])
}

// In gives a colour in the light before a pixel of C.
func (s *Stage) In(x, y int, col uint32) uint32 {
	r, g, b := s.LightAt(x, y)
	c, _ := s.under(int(col&255), int(col>>8&255), int(col>>16&255), r, g, b)
	return c
}

// Hidden tells whether a pixel of F shows something that stands before the row base.
func (s *Stage) Hidden(X, Y, base int) bool {
	i := Y>>1*s.C.W + X>>1
	z := int(s.C.Z[i])
	return s.Only && s.C.P[i]>>24 != 254 || !s.Only && z != Y>>1 && z > base
}

// Drop paints a small block of w x h fine pixels, a: 1..256; what stands before row base hides it.
func (s *Stage) Drop(X, Y, w, h int, col uint32, a, base int) {
	f := s.F
	for y := max(0, Y); y < min(s.Sink*2, Y+h); y++ {
		for x := max(0, X); x < min(f.W, X+w); x++ {
			if !s.Hidden(x, y, base) {
				p := &f.P[y*f.W+x]
				*p = Mix(*p, col, a) & 0xFFFFFF
			}
		}
	}
}

// Spark is like Drop, but it shines: it adds light, and glow of it goes round.
func (s *Stage) Spark(X, Y, w, h int, col uint32, a, glow, base int) {
	f := s.F
	for y := max(0, Y); y < min(s.Sink*2, Y+h); y++ {
		for x := max(0, X); x < min(f.W, X+w); x++ {
			if s.Hidden(x, y, base) {
				continue
			}
			p := &f.P[y*f.W+x]
			*p = more(Mix(*p, col, a)&0xFFFFFF, col, a>>1)
			q := s.glow[(y>>2*s.bw+x>>2)*3:]
			q[0] += int32(int(col&255) * glow >> 8)
			q[1] += int32(int(col>>8&255) * glow >> 8)
			q[2] += int32(int(col>>16&255) * glow >> 8)
		}
	}
}

// Puff paints a round soft spot of radius r (fine pixels): smoke, steam, dust. add: it is light and not matter.
func (s *Stage) Puff(X, Y, r int, col uint32, a, base int, add bool) {
	f := s.F
	r2 := r*r + r
	for y := max(0, Y-r); y <= min(s.Sink*2-1, Y+r); y++ {
		for x := max(0, X-r); x <= min(f.W-1, X+r); x++ {
			d := (x-X)*(x-X) + (y-Y)*(y-Y)
			if d >= r2 || s.Hidden(x, y, base) {
				continue
			}
			k := 256 - d*256/r2
			k = k * (512 - k) >> 8 * k >> 8 * a >> 8 // soft at its edge
			p := &f.P[y*f.W+x]
			if add {
				*p = more(*p, col, k)
			} else {
				*p = Mix(*p, col, k) & 0xFFFFFF
			}
		}
	}
}

// Halo is light that hangs in the air round a lamp, wide and faint; x, y, r in pixels of C.
func (s *Stage) Halo(x, y, r int, col uint32, a int) {
	w, h := s.bw/2, s.bh/2
	for j := max(0, (y-r)>>2); j <= min(h-1, (y+r)>>2); j++ {
		for i := max(0, (x-r)>>2); i <= min(w-1, (x+r)>>2); i++ {
			dx, dy := i*4+2-x, j*4+2-y
			d := 256 - (dx*dx+dy*dy)*256/(r*r)
			if d <= 0 {
				continue
			}
			d = d * d >> 8 * a >> 8
			q := s.wide[(j*w+i)*3:]
			q[0] += int32(int(col&255) * d >> 8)
			q[1] += int32(int(col>>8&255) * d >> 8)
			q[2] += int32(int(col>>16&255) * d >> 8)
		}
	}
}

// Fog lays mist over the picture. dens gives its thickness (0..256) at a point of C, it is asked every 8 pixels; top is how high it
// stands: what is higher looks out of it. Lamps light it.
func (s *Stage) Fog(dens func(x, y int) int, col uint32, top int) {
	c := s.C
	w, h, W := c.W, c.H, c.W*2
	nw, nh := w/8+2, h/8+2
	if len(s.beam) < nw*nh {
		s.beam = make([]int, max(nw*nh, 2048))
	}
	net := s.beam
	for j := range nh {
		for i := range nw {
			net[j*nw+i] = dens(i*8, j*8)
		}
	}
	cr, cg, cb := int(col&255), int(col>>8&255), int(col>>16&255)
	Bands(0, min(h, s.Sink), 1, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			n0, n1, v := net[y>>3*nw:], net[(y>>3+1)*nw:], y&7
			z := c.Z[y*w : (y+1)*w]
			for x := range w {
				if s.Only && c.P[y*w+x]>>24 != 254 {
					continue
				}
				i, u := x>>3, x&7
				d := ((n0[i]*(8-u)+n0[i+1]*u)*(8-v) + (n1[i]*(8-u)+n1[i+1]*u)*v) >> 6
				if up := int(z[x]) - y; up > 0 {
					d = d * max(0, top-up) / top
				}
				if d <= 0 {
					continue
				}
				r, g, b := s.LightAt(x, y)
				m := (r + g + b) / 3 // it takes the brightness of the light, but only half of its colour
				r, g, b = (r+m)>>1, (g+m)>>1, (b+m)>>1
				q := uint32(min(250, 16+cr*r*5>>10)) | uint32(min(250, 16+cg*g*5>>10))<<8 | uint32(min(250, 18+cb*b*5>>10))<<16
				for k := range 2 {
					o := s.F.P[(2*y+k)*W+2*x : (2*y+k)*W+2*x+2]
					o[0], o[1] = Mix(o[0], q, d)&0xFFFFFF, Mix(o[1], q, d)&0xFFFFFF
				}
			}
		}
	})
}

// ---- the end

// box blurs a small picture of w x h with three colours.
func box(a, b []int32, w, h, r int, down bool) {
	n, m, step, line := w, h, 3, w*3
	if down {
		n, m, step, line = h, w, w*3, 3
	}
	d := int32(2*r + 1)
	for j := range m {
		for ch := range 3 {
			o := j*line + ch
			sum := a[o] * int32(r+1)
			for i := 1; i <= r; i++ {
				sum += a[o+min(i, n-1)*step]
			}
			for i := range n {
				b[o+i*step] = sum / d
				sum += a[o+min(i+r+1, n-1)*step] - a[o+max(i-r, 0)*step]
			}
		}
	}
}

// Grade chooses the colours of the hour: con adds contrast (0..256), dark is mixed into the shadows, light multiplies the bright parts.
func (s *Stage) Grade(con int, dark, light [3]int) {
	for k := range 3 {
		for v := range 256 {
			q := v * v * (765 - 2*v) / 65025 // a soft S
			o := v + (q-v)*con>>8
			o = o * light[k] >> 8
			o += dark[k] * (255 - min(o, 255)) / 255
			s.lut[k][v] = uint8(min(max(o, 0), 255))
		}
	}
}

// blooming spreads what shines: close and strong, wide and faint. The result is in glow.
func (s *Stage) blooming() {
	w, h := s.bw, s.bh
	hw, hh := w/2, h/2
	for y := range hh {
		for x := range hw {
			i := (y*2*w + x*2) * 3
			o := s.wide[(y*hw+x)*3 : (y*hw+x)*3+3]
			for k := range 3 {
				o[k] += (s.glow[i+k] + s.glow[i+3+k] + s.glow[i+w*3+k] + s.glow[i+w*3+3+k]) >> 2
			}
		}
	}
	for range 2 {
		box(s.glow, s.work, w, h, 2, false)
		box(s.work, s.glow, w, h, 2, true)
		box(s.wide, s.work, hw, hh, 4, false)
		box(s.work, s.wide, hw, hh, 3, true)
	}
	for y := range h {
		j := min(max((y-1)>>1, 0), hh-2)
		v := int32(min(max(y*2-1-j*4, 0), 4)) // quarters
		a, b := s.wide[j*hw*3:(j+1)*hw*3], s.wide[(j+1)*hw*3:(j+2)*hw*3]
		for x := range w {
			i := min(max((x-1)>>1, 0), hw-2)
			u := int32(min(max(x*2-1-i*4, 0), 4))
			o := s.glow[(y*w+x)*3 : (y*w+x)*3+3]
			for k := range 3 {
				t := (a[i*3+k]*(4-u)+a[i*3+3+k]*u)*(4-v) + (b[i*3+k]*(4-u)+b[i*3+3+k]*u)*v
				o[k] = o[k]*5>>3 + t*7>>7
			}
		}
	}
}

// Finish adds the glow, sets the colours and paints the picture on the screen, which is twice as large as C. Rows far from focus are
// out of focus; near and far tell how many rows below and above it stay sharp, blur: 0..256.
func (s *Stage) Finish(dst *Canvas, bloom, focus, near, far, blur int) {
	f := s.F
	w, W, bw, bh := s.C.W, f.W, s.bw, s.bh
	if s.Plain {
		bloom, blur = 0, 0
	}
	if bloom > 0 {
		s.blooming()
	}
	if blur > 0 { // a small soft copy
		Bands(0, bh, 1, func(ya, yb int) {
			for y := ya; y < yb; y++ {
				for x := range bw {
					i := y*4*W + x*4
					a, b, d, e := f.P[i], f.P[i+2], f.P[i+2*W], f.P[i+2*W+2]
					q := s.soft[(y*bw+x)*3 : (y*bw+x)*3+3]
					q[0] = int32(a&255 + b&255 + d&255 + e&255)
					q[1] = int32(a>>8&255 + b>>8&255 + d>>8&255 + e>>8&255)
					q[2] = int32(a>>16&255 + b>>16&255 + d>>16&255 + e>>16&255)
				}
			}
		})
		box(s.soft, s.work, bw, bh, 1, false)
		box(s.work, s.soft, bw, bh, 1, true)
	}
	for v := range 256 {
		s.out[0][v], s.out[1][v], s.out[2][v] = uint32(s.lut[0][v]), uint32(s.lut[1][v])<<8, uint32(s.lut[2][v])<<16
	}
	heat := s.Heat
	Bands(0, s.C.H, 1, func(ya, yb int) {
		// Glow and softness change slowly, so they are worked out once for each coarse pixel, that is for four fine ones.
		var shine, soft [1300]int32
		var bent [2][1400]uint32
		for y := ya; y < yb; y++ {
			j := min(max((y-1)>>1, 0), bh-2)
			v := int32(min(max(y*2-1-j*4, 0), 4)) // quarters
			a := 0
			if blur > 0 {
				d := max(focus-far-y, y-(focus+near)) * 2
				a = min(max(d*4, 0), 256) * blur >> 8
			}
			if bloom > 0 {
				p, q := s.glow[j*bw*3:(j+1)*bw*3], s.glow[(j+1)*bw*3:(j+2)*bw*3]
				for i := range p {
					shine[i] = p[i]*(4-v) + q[i]*v
				}
			}
			if a > 0 {
				p, q := s.soft[j*bw*3:(j+1)*bw*3], s.soft[(j+1)*bw*3:(j+2)*bw*3]
				for i := range p {
					soft[i] = p[i]*(4-v) + q[i]*v
				}
			}
			r0, r1 := f.P[2*y*W:(2*y+1)*W], f.P[(2*y+1)*W:(2*y+2)*W]
			if heat > 0 { // the air trembles
				for k, r := range [2][]uint32{r0, r1} {
					if off := Sin((2*y+k)*7+s.tick*5) * heat >> 22; off != 0 {
						for x := range W {
							bent[k][x] = r[min(max(x+off, 0), W-1)]
						}
						if k == 0 {
							r0 = bent[0][:W]
						} else {
							r1 = bent[1][:W]
						}
					}
				}
			}
			o0, o1, ed := dst.P[2*y*W:(2*y+1)*W], dst.P[(2*y+1)*W:(2*y+2)*W], s.edge[y*w:(y+1)*w]
			for x, e16 := range ed {
				e := uint32(e16)
				q := finer{a: a}
				i := min(max((x-1)>>1, 0), bw-2)
				u := int32(min(max(x*2-1-i*4, 0), 4))
				i *= 3
				if bloom > 0 {
					t0, t1, t2 := shine[i]*(4-u)+shine[i+3]*u, shine[i+1]*(4-u)+shine[i+4]*u, shine[i+2]*(4-u)+shine[i+5]*u
					if t0|t1|t2 != 0 { // light laid over light never becomes flat white
						q.k0, q.k1, q.k2 = int(calm[min(int(t0)*bloom>>12, 1023)]), int(calm[min(int(t1)*bloom>>12, 1023)]), int(calm[min(int(t2)*bloom>>12, 1023)])
					}
				}
				if a > 0 {
					q.m0, q.m1, q.m2 = int(soft[i]*(4-u)+soft[i+3]*u)>>6, int(soft[i+1]*(4-u)+soft[i+4]*u)>>6, int(soft[i+2]*(4-u)+soft[i+5]*u)>>6
				}
				p0, p1, p2, p3 := r0[2*x], r0[2*x+1], r1[2*x], r1[2*x+1]
				c := s.finest(&q, p0, e)
				if p0 == p1 && p0 == p2 && p0 == p3 {
					o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = c, c, c, c
					continue
				}
				o0[2*x], o0[2*x+1], o1[2*x], o1[2*x+1] = c, s.finest(&q, p1, e), s.finest(&q, p2, e), s.finest(&q, p3, e)
			}
		}
	})
}

// finer is what is added to four fine pixels: a soft colour, a of 256, and three strengths of glow.
type finer struct{ a, m0, m1, m2, k0, k1, k2 int }

func (s *Stage) finest(q *finer, p, e uint32) uint32 {
	r, g, b := int(p&255), int(p>>8&255), int(p>>16&255)
	if q.a > 0 {
		r, g, b = r+(q.m0-r)*q.a>>8, g+(q.m1-g)*q.a>>8, b+(q.m2-b)*q.a>>8
	}
	if q.k0|q.k1|q.k2 != 0 {
		r, g, b = min(r+q.k0*(280-r)>>8, 255), min(g+q.k1*(280-g)>>8, 255), min(b+q.k2*(280-b)>>8, 255)
	}
	c := s.out[0][r&255] | s.out[1][g&255] | s.out[2][b&255]
	return (c&0xFF00FF*e)>>8&0xFF00FF | (c&0xFF00*e)>>8&0xFF00
}
