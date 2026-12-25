package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The field lies in patches: a few beds here, a few there, no two rows in line, with grass and ways between them, and round every plant some
// earth of its own. A farm begins with three of them. The others are wild until Bolt has been paid for clearing them.

// acre is a patch of the field.
type acre struct {
	At   [2]int // its upper left corner on the land, in pixels
	X, Y int    // the number of its first bed, as it is written down. The numbers of different patches never touch
	W, H int    // how many beds it has
	Size int    // the size of the farm from which on it belongs to it
}

const bedSize = 20 // a bed with the earth round it, in pixels

var acres = []acre{
	{[2]int{1510, 624}, 75, 31, 4, 2, 1}, {[2]int{1516, 680}, 76, 34, 3, 3, 1}, {[2]int{1606, 630}, 80, 31, 3, 2, 1},
	{[2]int{1408, 624}, 70, 31, 3, 3, 2}, {[2]int{1592, 682}, 80, 34, 4, 3, 2},
	{[2]int{1412, 700}, 70, 35, 3, 2, 3}, {[2]int{1688, 678}, 85, 34, 4, 3, 3}, {[2]int{1784, 682}, 90, 34, 3, 3, 3},
	{[2]int{1862, 676}, 94, 34, 3, 3, 4}, {[2]int{1512, 524}, 75, 26, 4, 2, 4}, {[2]int{1622, 520}, 81, 26, 2, 2, 4},
}

// fieldPrices is what Bolt wants for the next size.
var fieldPrices = []int{0, 240, 620, 1400}

// acresOf lists the patches of a farm of some size.
func acresOf(size int) []acre {
	n := 0
	for n < len(acres) && acres[n].Size <= max(1, size) {
		n++
	}
	return acres[:n]
}

// bedsOf counts the beds of a farm of some size.
func bedsOf(size int) (n int) {
	for _, a := range acresOf(size) {
		n += a.W * a.H
	}
	return
}

// bedNo gives a bed by its place in the row of all beds, those of the first patch first.
func bedNo(i int) (x, y int) {
	for _, a := range acres {
		if i < a.W*a.H {
			return a.X + i%a.W, a.Y + i/a.W
		}
		i -= a.W * a.H
	}
	return -1, -1
}

// acreOf finds the patch to which a bed belongs, nil: there is no such bed.
func acreOf(x, y int) *acre {
	for i := range acres {
		if a := &acres[i]; x >= a.X && y >= a.Y && x < a.X+a.W && y < a.Y+a.H {
			return a
		}
	}
	return nil
}

// acreAt finds the patch at a point of the land, or one that is not farther away than some pixels. Whether it has been cleared does not matter.
func acreAt(x, y, near int) *acre {
	for i := range acres {
		a := &acres[i]
		if x >= a.At[0]-near && y >= a.At[1]-near && x < a.At[0]+a.W*bedSize+near && y < a.At[1]+a.H*bedSize+near {
			return a
		}
	}
	return nil
}

// tilled tells whether a point of the land lies in a patch that has been cleared.
func (w *World) tilled(x, y int) bool {
	a := acreAt(x, y, 0)
	return a != nil && a.Size <= max(1, w.Fields)
}

// clearAcres shows on the land which patches belong to the farm: there the wild plants are gone, and the earth lies open.
func (w *World) clearAcres() {
	w.cleared = w.Fields
	var l [][4]int
	for _, a := range acresOf(w.Fields) {
		l = append(l, [4]int{a.At[0], a.At[1], a.At[0] + a.W*bedSize, a.At[1] + a.H*bedSize})
	}
	w.land.G.soils = l
	clear(w.land.G.chunks)
	for _, t := range w.land.Things {
		if t.Tag == "wild" {
			t.Hidden = w.tilled(t.X, t.Y)
		}
	}
	w.miniKey = -1
}

// wilds lets grass, stones and a few flowers grow where the field is going to be.
func (l *lander) wilds() {
	kinds := [10]string{"n_grass3", "n_grass1", "n_fern", "n_grass3", "n_clover", "n_pebble", "n_grass2", "n_flower_white", "n_flower_yellow", "n_grass3"}
	for _, a := range acres {
		for i := range a.W * a.H * 4 {
			x, y := a.At[0]+i%(a.W*2)*10, a.At[1]+i/(a.W*2)*10
			if h := hash(x, y, 77); h%100 < 34 && a.Size > 1 {
				l.Add(kinds[h/100%10], x+h>>8%8, y+7+h>>5%3).Tag = "wild"
			}
		}
	}
}

// drawAcres paints the beds, dry ones light and wet ones dark, and lets the plants stand on them.
func (w *World) drawAcres(v *View) {
	vw, vh := v.span()
	x0, y0 := v.X>>4, v.Y>>4
	for _, p := range w.Plots {
		if p.In != "land" {
			continue
		}
		x, y := w.bedPx(w.land, p.X, p.Y)
		if x+12 < x0 || x-12 > x0+vw || y < y0 || y-40 > y0+vh {
			continue
		}
		mound(v, x, y, p.Wet > 0)
		for i := range 4 * p.Rich {
			k := hash(p.X*4+i, p.Y, 141)
			v.Dot(x-7+k%12, y-10+k>>4%7, 2, 1, px.Gold[2])
		}
		w.drawCrop(v, p, x, y-1)
	}
}

// mound paints the earth of one bed: dry it is lighter than the ground round it, wet it is darker. The middle of its lower edge is at (x, y).
func mound(v *View, x, y int, wet bool) {
	base, light, dark := px.Earth[4], px.Earth[5], px.Earth[3]
	if wet {
		base, light, dark = px.Earth[1], px.Earth[2], px.Earth[0]
	}
	v.Dot(x-6, y-13, 13, 1, light)
	v.Dot(x-7, y-12, 15, 1, light)
	v.Dot(x-8, y-11, 17, 9, base)
	for _, j := range [2]int{9, 5} {
		v.Dot(x-8, y-j, 17, 1, dark)
		v.Dot(x-8, y-j+1, 17, 1, light)
	}
	v.Dot(x-7, y-2, 15, 1, dark)
	v.Dot(x-6, y-1, 13, 1, dark)
}

// sprinklerAt is the place of a sprinkler that waters the beds round one: in the lane beside it, where no plant is in its way.
func (w *World) sprinklerAt(x, y int) (int, int) {
	bx, by := w.bedPx(w.land, x, y)
	return bx + bedSize/2 - 1, by
}

// plantable tells whether a tree can stand at a point: in the grass, with some room, and not where the field is or will be.
func (w *World) plantable(x, y int) bool {
	return green(w.land.G.At(x/T8, (y+6)/T8)) && w.land.Free(x, y, 20) && acreAt(x, y, 14) == nil
}

// inTheWay tells whether a tree stands where the field, its ways or its things are now.
func (w *World) inTheWay(x, y int) bool {
	if acreAt(x, y, 14) != nil || !green(w.land.G.At(x/T8, y/T8)) && !green(w.land.G.At(x/T8, (y+6)/T8)) {
		return true
	}
	return slices.ContainsFunc(farmThings, func(q farmThing) bool {
		return len(px.Get(q.name).Foot) == 4 && dist(x-q.x, y-q.y) < 16
	})
}

// resettle brings a farm from the time when its field was one large piece into the patches. What grew together stays together, a sprinkler
// for which there is no patch goes back into the bag, and a tree that stands in the way moves to the side.
func (w *World) resettle() {
	var l []*Plot
	taken := map[[2]int]bool{}
	for _, p := range w.Plots {
		if p.In != "land" {
			continue
		}
		if acreOf(p.X, p.Y) == nil {
			l = append(l, p)
		} else {
			taken[[2]int{p.X, p.Y}] = true
		}
	}
	slices.SortStableFunc(l, func(a, b *Plot) int { return (a.Y-b.Y)*1000 + a.X - b.X })
	first := map[string]int{"": 1 << 20} // bare beds come last
	for i, p := range l {
		if _, ok := first[p.Crop]; !ok {
			first[p.Crop] = i
		}
	}
	slices.SortStableFunc(l, func(a, b *Plot) int { return first[a.Crop] - first[b.Crop] })
	at := 0
	for _, p := range l {
		x, y := bedNo(at)
		for taken[[2]int{x, y}] {
			at++
			x, y = bedNo(at)
		}
		p.X, p.Y = x, y
		at++
	}
	w.Plots = slices.DeleteFunc(w.Plots, func(p *Plot) bool { return p.In == "land" && acreOf(p.X, p.Y) == nil }) // more than there can be

	var room [][2]int
	for _, a := range acresOf(w.Fields) {
		for x := 1; x <= a.W; x += 2 + b2i(a.W < 4) {
			room = append(room, [2]int{a.X + min(x, a.W-1), a.Y + 1})
		}
	}
	old := func(d *Drop) bool {
		if d.Place != "land" {
			return false
		}
		if a, b := w.bedAt(w.land, d.X, d.Y); acreOf(a, b) != nil {
			x, y := w.sprinklerAt(a, b)
			return x != d.X || y != d.Y
		}
		return true
	}
	for i := range w.Sprinklers {
		if d := &w.Sprinklers[i]; d.Place == "land" && !old(d) {
			x, y := w.bedAt(w.land, d.X, d.Y)
			room = slices.DeleteFunc(room, func(q [2]int) bool { return q == [2]int{x, y} })
		}
	}
	var kept []Drop
	for _, d := range w.Sprinklers {
		switch {
		case !old(&d):
			kept = append(kept, d)
		case len(room) > 0:
			d.X, d.Y = w.sprinklerAt(room[0][0], room[0][1])
			kept, room = append(kept, d), room[1:]
		default:
			w.add("sprinkler", 1, d.Q)
		}
	}
	w.Sprinklers = kept

	for i := range w.Planted {
		d := &w.Planted[i]
		if d.Place != "land" || !w.inTheWay(d.X, d.Y) {
			continue
		}
		alone := func(x, y int) bool { // the other trees are not in the land yet
			return !slices.ContainsFunc(w.Planted, func(o Drop) bool { return o.Place == "land" && dist(o.X-x, o.Y-y) < 24 })
		}
	search:
		for r := 16; r < 480; r += 8 {
			for a := 0; a < 256; a += 16 {
				if x, y := d.X+r*px.Cos(a)>>14, d.Y+r*px.Sin(a)>>14; w.plantable(x, y) && !w.inTheWay(x, y) && alone(x, y) {
					d.X, d.Y = x, y
					break search
				}
			}
		}
	}
}
