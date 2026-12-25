package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Thing is an object of a place: a tree, a house, a chair. (X, Y) is the middle of its foot in pixels.
type Thing struct {
	S      *px.Sprite
	X, Y   int
	Flip   bool
	Use    string // what happens when he uses it, see acts
	Arg    string // more about it: which room behind the door, which item lies there
	Tag    string // the name of the place, for scripts and the map
	Z      int    // drawn as if it stood that much further to the front (or, if negative, to the back)
	Lift   int    // height over the ground: on a table, on a wall
	Phase  int
	Hidden bool
	Shake  int // ticks that it still shakes
	Thin   int // how much one can see through it, while it hides him
	behind int // when he was last behind it
	Piece  *Piece
	Map    *px.Map
	Data   int
	Pane   func(v *View, t *Thing) // draws what moves on it: a screen, fish in a tank
	block  []int                   // x, y, w, h if it blocks something else than its foot
}

// Cell4 is the size of a square of the map of obstacles.
const Cell4 = 4

// Place is somewhere he can walk: the wide land or a room.
type Place struct {
	ID     string
	Name   Tx
	W, H   int     // pixels
	G      *Ground // seen from above
	House  *House  // or cut open and seen from the side
	Spot   *Spot   // or a sight, seen from the side
	block  []uint8
	cw     int
	Things []*Thing
	Swings []*Thing
	walk   []uint8 // by tile: 1 free, 2 taken; made when a way is looked for
	Spots  map[string][2]int
	crowns *canopy // the roof of its woods, see roof
	tall   int     // the highest picture, to know how far below the screen one has to look
}

func newPlace(id string, name Tx, w, h int) *Place {
	p := &Place{ID: id, Name: name, W: w, H: h, cw: (w + Cell4 - 1) / Cell4, Spots: map[string][2]int{}}
	p.block = make([]uint8, p.cw*((h+Cell4-1)/Cell4))
	return p
}

// Add puts a thing into the place and lets it block the ground at its foot.
func (p *Place) Add(name string, x, y int) *Thing {
	t := &Thing{S: px.Get(name), X: x, Y: y, Phase: hash(x, y, 5) & 255}
	p.Things = append(p.Things, t)
	p.footprint(t, 1)
	return t
}

func (p *Place) foot(t *Thing) (x, y, w, h int, ok bool) {
	f := t.S.Foot
	if t.block != nil {
		f = t.block
	}
	if len(f) != 4 || t.Lift > 0 {
		return
	}
	x = t.X + f[0]
	if t.Flip {
		x = t.X - f[0] - f[2]
	}
	return x, t.Y + f[1], f[2], f[3], true
}

func (p *Place) footprint(t *Thing, by int) {
	if x, y, w, h, ok := p.foot(t); ok {
		p.fill(x, y, w, h, by)
	}
}

// fill counts obstacles up or down on a rectangle.
func (p *Place) fill(x, y, w, h, by int) {
	for j := max(0, y/Cell4); j <= (y+h-1)/Cell4 && (j+1)*p.cw <= len(p.block); j++ {
		for i := max(0, x/Cell4); i <= (x+w-1)/Cell4 && i < p.cw; i++ {
			p.block[j*p.cw+i] = uint8(int(p.block[j*p.cw+i]) + by)
		}
	}
	p.walk = nil
}

// Remove takes a thing away.
func (p *Place) Remove(t *Thing) {
	if i := slices.Index(p.Things, t); i >= 0 {
		p.Things = slices.Delete(p.Things, i, i+1)
		p.footprint(t, -1)
	}
}

// Side tells whether the place is seen from the side.
func (p *Place) Side() any {
	if p.House != nil {
		return p.House
	}
	if p.Spot != nil {
		return p.Spot
	}
	return nil
}

// Inside tells whether there is a roof.
func (p *Place) Inside() bool { return p.House != nil }

// CellAt finds the room of a house.
func (p *Place) CellAt(x, y int) *Cell {
	if p.House == nil {
		return nil
	}
	for _, c := range p.House.Cells {
		if x >= c.X-4 && x < c.X+c.W+4 && y >= c.Y-6 && y <= c.Y+c.H+4 {
			return c
		}
	}
	return nil
}

// Sort puts the things into the order of their feet; call it after adding.
func (p *Place) Sort() {
	slices.SortStableFunc(p.Things, func(a, b *Thing) int { return a.Y + a.Z - b.Y - b.Z })
	for _, t := range p.Things {
		for _, f := range t.S.F {
			p.tall = max(p.tall, f.AY+t.Lift)
		}
	}
}

// Blocked tells whether a pixel cannot be entered.
func (p *Place) Blocked(x, y int) bool {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return true
	}
	return p.block[y/Cell4*p.cw+x/Cell4] != 0
}

// Free tells whether someone with feet w wide can stand at a point.
func (p *Place) Free(x, y, w int) bool {
	for _, dy := range [2]int{0, -3} {
		for dx := -w / 2; dx <= w/2; dx += Cell4 {
			if p.Blocked(x+dx, y+dy) {
				return false
			}
		}
	}
	return true
}

// Near gives a free point close to one.
func (p *Place) Near(x, y, w int) (int, int) {
	for r := 0; r < 160; r += 4 {
		for a := 0; a < 256; a += 16 {
			i, j := x+r*px.Cos(a)>>14, y+r*px.Sin(a)>>14
			if p.Free(i, j, w) {
				return i, j
			}
			if r == 0 {
				break
			}
		}
	}
	return x, y
}

// ---- ways

func (p *Place) tiles() (int, int) { return p.W / T8, p.H / T8 }

func (p *Place) free(i, j int) bool {
	w, h := p.tiles()
	if i < 0 || j < 0 || i >= w || j >= h {
		return false
	}
	if p.walk == nil {
		p.walk = make([]uint8, w*h)
	}
	v := &p.walk[j*w+i]
	if *v == 0 {
		*v = 2
		if p.Free(i*T8+T8/2, j*T8+T8/2+2, 14) {
			*v = 1
		}
	}
	return *v == 1
}

type node struct{ f, at int32 }

// Way finds points in pixels that lead from one point to another, nil if there is no way. Paths are liked better than grass.
func (p *Place) Way(x0, y0, x1, y1 int) [][2]int {
	w, h := p.tiles()
	n := w * h
	a, b := clamp(y0/T8, 0, h-1)*w+clamp(x0/T8, 0, w-1), clamp(y1/T8, 0, h-1)*w+clamp(x1/T8, 0, w-1)
	if a == b {
		return [][2]int{{x1, y1}}
	}
	cost, from := make([]int32, n), make([]int32, n)
	heap := []node{{0, int32(a)}}
	cost[a] = 1
	guess := func(i int32) int32 { return int32(dist(int(i)%w-b%w, int(i)/w-b/w)) * 9 }
	push := func(v node) {
		heap = append(heap, v)
		for i := len(heap) - 1; i > 0 && heap[i].f < heap[(i-1)/2].f; i = (i - 1) / 2 {
			heap[i], heap[(i-1)/2] = heap[(i-1)/2], heap[i]
		}
	}
	pop := func() node {
		v := heap[0]
		heap[0] = heap[len(heap)-1]
		heap = heap[:len(heap)-1]
		for i := 0; ; {
			c := 2*i + 1
			if c >= len(heap) {
				break
			}
			if c+1 < len(heap) && heap[c+1].f < heap[c].f {
				c++
			}
			if heap[i].f <= heap[c].f {
				break
			}
			heap[i], heap[c] = heap[c], heap[i]
			i = c
		}
		return v
	}
	closed := make([]bool, n)
	best, near := int32(a), guess(int32(a))
	for len(heap) > 0 {
		at := pop().at
		if closed[at] {
			continue
		}
		closed[at] = true
		if d := guess(at); d < near {
			best, near = at, d
		}
		if at == int32(b) {
			break
		}
		x, y := int(at)%w, int(at)/w
		for d := range 8 {
			dx, dy := [8]int{1, -1, 0, 0, 1, 1, -1, -1}[d], [8]int{0, 0, 1, -1, 1, -1, 1, -1}[d]
			i, j := x+dx, y+dy
			if !p.free(i, j) || d > 3 && (!p.free(x+dx, y) || !p.free(x, y+dy)) {
				continue
			}
			c := int32(10)
			if d > 3 {
				c = 14
			}
			if p.G != nil {
				if k := p.G.At(i, j); k == path || k == plaza || k == plank || k == stairs {
					c = c * 9 / 10
				} else {
					c = c * 13 / 10
				}
			}
			q := int32(j*w + i)
			if t := cost[at] + c; cost[q] == 0 || t < cost[q] {
				cost[q], from[q] = t, at
				push(node{t + guess(q), q})
			}
		}
	}
	end := int32(b)
	if cost[b] == 0 {
		if best == int32(a) {
			return nil
		}
		end = best
	}
	var l [][2]int
	for i := end; i != int32(a); i = from[i] {
		l = append(l, [2]int{int(i)%w*T8 + T8/2, int(i)/w*T8 + T8/2 + 2})
	}
	slices.Reverse(l)
	if end == int32(b) && p.Free(x1, y1, 12) {
		l[len(l)-1] = [2]int{x1, y1}
	}
	return p.straight(x0, y0, l)
}

// straight leaves out points that can be reached directly.
func (p *Place) straight(x, y int, l [][2]int) (o [][2]int) {
	at := [2]int{x, y}
	for i := 0; i < len(l); {
		k := i
		for j := min(len(l)-1, i+14); j > i; j-- {
			if p.sees(at, l[j]) {
				k = j
				break
			}
		}
		at = l[k]
		o = append(o, at)
		i = k + 1
	}
	return
}

func (p *Place) sees(a, b [2]int) bool {
	n := max(abs(b[0]-a[0]), abs(b[1]-a[1]))/3 + 1
	for i := 0; i <= n; i++ {
		if !p.Free(a[0]+(b[0]-a[0])*i/n, a[1]+(b[1]-a[1])*i/n, 14) {
			return false
		}
	}
	return true
}
