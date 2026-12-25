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
	paths  *ways // where one can walk; made when a way is looked for
	stale  bool  // something has been put down or taken away since then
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
	p.stale = true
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
	for _, j := range [2]int{y, y - 3} {
		for i := x - w/2; i < x+w/2; i += Cell4 {
			if p.Blocked(i, j) {
				return false
			}
		}
		if p.Blocked(x+w/2-1, j) {
			return false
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
