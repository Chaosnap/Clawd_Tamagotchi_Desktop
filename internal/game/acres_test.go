package game

import (
	"slices"
	"testing"
	"time"
)

// TestAcres looks at the patches of the field: enough beds, room between them, nothing that stands in the way, and a way to each of them.
func TestAcres(t *testing.T) {
	for i, n := range []int{21, 40, 65, 91} { // as many as the field had when it was one piece
		if got := bedsOf(i + 1); got < n {
			t.Errorf("a farm of size %d has %d beds, and it had %d", i+1, got, n)
		}
	}
	for i, a := range acres {
		for _, b := range acres[:i] {
			if a.X <= b.X+b.W && b.X <= a.X+a.W && a.Y <= b.Y+b.H && b.Y <= a.Y+a.H {
				t.Errorf("the numbers of two patches touch: %v, %v", a, b)
			}
			dx := max(a.At[0]-b.At[0]-b.W*bedSize, b.At[0]-a.At[0]-a.W*bedSize)
			dy := max(a.At[1]-b.At[1]-b.H*bedSize, b.At[1]-a.At[1]-a.H*bedSize)
			if max(dx, dy) < 12 {
				t.Errorf("only %d pixels of grass between two patches: %v, %v", max(dx, dy), a, b)
			}
		}
	}
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, 700, Sunny)
	for size := 1; size <= 4; size++ {
		w.Fields = size
		w.clearAcres()
		from := w.land.Spots["farm"]
		n := 0
		for i := range bedsOf(4) {
			x, y := bedNo(i)
			bx, by := w.bedPx(w.land, x, y)
			if u, v := w.bedAt(w.land, bx, by); u != x || v != y {
				t.Fatalf("bed %d,%d lies at %d,%d, and there is %d,%d", x, y, bx, by, u, v)
			}
			sx, sy := w.sprinklerAt(x, y)
			if u, v := w.bedAt(w.land, sx, sy); u != x || v != y {
				t.Fatalf("the sprinkler of %d,%d stands on %d,%d", x, y, u, v)
			}
			if w.inField("land", x, y) != (i < bedsOf(size)) || w.tilled(bx, by) != (i < bedsOf(size)) {
				t.Fatalf("size %d: bed %d,%d", size, x, y)
			}
			n += b2i(w.inField("land", x, y))
			if !w.land.Free(bx, by-4, 14) || !w.land.joined(from[0], from[1], bx, by-4) {
				t.Errorf("nobody comes to bed %d,%d at %d,%d", x, y, bx, by)
			}
		}
		if n != bedsOf(size) {
			t.Errorf("size %d: %d beds", size, n)
		}
		for _, q := range w.land.Things {
			if !q.Hidden && w.tilled(q.X, q.Y) {
				t.Errorf("size %d: %s stands in a bed at %d,%d", size, q.S.Name, q.X, q.Y)
			}
		}
	}
	// a stroke stays in its patch
	w.Tools["hoe"], w.Tools["can"] = 3, 3
	for i := range bedsOf(4) {
		x, y := bedNo(i)
		bx, by := w.bedPx(w.land, x, y)
		for _, dx := range [2]int{-15, 15} {
			w.goTo("land", bx+dx, by-3, Right)
			for _, at := range w.span("till", x, y) {
				if acreOf(at[0], at[1]) != acreOf(x, y) {
					t.Fatalf("from bed %d,%d he digs %v", x, y, at)
				}
			}
		}
	}
}

// TestOldField brings farms from the time when the field was one piece into the game: nothing may be lost on the way, and it happens once.
func TestOldField(t *testing.T) {
	land, grass := newLand(), [2]int{2000, 860} // a place that is in nobody's way
	for !land.Free(grass[0], grass[1], 20) || !green(land.G.At(grass[0]/T8, grass[1]/T8)) {
		grass[0] += 8
	}
	for i, f := range [][4]int{{90, 40, 7, 3}, {90, 40, 10, 4}, {90, 40, 13, 5}, {90, 39, 13, 7}} {
		g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
		w := newWorld("Clawd", [2]int{}, true, 5)
		w.fill()
		w.Fields, w.LastDay = i+1, w.Clock.Day() // it is not the first morning, on which weeds come up
		kinds := []string{"radish", "tomato", "", "corn", "wheat"}
		had := map[Plot]int{}
		for n := range f[2] * f[3] {
			p := &Plot{In: "land", X: f[0] + n%f[2], Y: f[1] + n/f[2], Crop: kinds[n/f[2]%5], Wet: n * 7}
			if p.Crop != "" {
				p.Age = n * 11
			}
			w.Plots = append(w.Plots, p)
			q := *p
			q.X, q.Y = 0, 0
			had[q]++
		}
		w.Plots = append(w.Plots, &Plot{In: "greenhouse", X: 3, Crop: "tea"})
		for n := range 3 + i*9 { // more than there is room for
			w.Sprinklers = append(w.Sprinklers, Drop{ID: "sprinkler", Place: "land", X: (f[0]+n*2%f[2])*16 + 8, Y: (f[1]+n/3%f[3])*16 + 9, Q: n & 1})
		}
		sprinklers := len(w.Sprinklers) + w.count("sprinkler")
		for _, q := range [][2]int{grass, {1430, 650}, {1492, 700}, {1540, 540}, {1692, 640}, {1700, 700}, {1705, 704}, {1900, 700}} {
			w.Planted = append(w.Planted, Drop{ID: "n_oak", Place: "land", X: q[0], Y: q[1]})
		}
		g.enter(w, 1)

		beds := map[[2]int]bool{}
		for _, p := range w.Plots {
			if p.In != "land" {
				continue
			}
			if at := [2]int{p.X, p.Y}; !w.inField("land", p.X, p.Y) || beds[at] || w.plotAt[p.key()] != p {
				t.Errorf("size %d: %s lies at %v", i+1, p.Crop, at)
			} else {
				beds[at] = true
			}
			q := *p
			q.X, q.Y = 0, 0
			had[q]--
		}
		for q, n := range had {
			if n != 0 {
				t.Errorf("size %d: %d of %+v", i+1, -n, q)
			}
		}
		for n, d := range w.Sprinklers {
			x, y := w.bedAt(w.land, d.X, d.Y)
			if u, v := w.sprinklerAt(x, y); !w.inField("land", x, y) || u != d.X || v != d.Y || slices.ContainsFunc(w.Sprinklers[:n], func(o Drop) bool { return o.X == d.X && o.Y == d.Y }) {
				t.Errorf("size %d: a sprinkler at %d,%d", i+1, d.X, d.Y)
			}
		}
		if n := len(w.Sprinklers) + w.count("sprinkler"); n != sprinklers {
			t.Errorf("size %d: %d sprinklers became %d", i+1, sprinklers, n)
		}
		for n, d := range w.Planted {
			if w.inTheWay(d.X, d.Y) || slices.ContainsFunc(w.Planted[:n], func(o Drop) bool { return dist(o.X-d.X, o.Y-d.Y) < 5 }) {
				t.Errorf("size %d: a tree at %d,%d", i+1, d.X, d.Y)
			}
		}
		if d := w.Planted[0]; d.X != grass[0] || d.Y != grass[1] {
			t.Errorf("a tree that was in nobody's way has moved to %d,%d", d.X, d.Y)
		}
		w.leave()
		var plots []Plot
		for _, p := range w.Plots {
			plots = append(plots, *p)
		}
		trees, water := slices.Clone(w.Planted), slices.Clone(w.Sprinklers)
		g.enter(w, 1)
		for n, p := range w.Plots {
			if *p != plots[n] {
				t.Errorf("size %d: the second time %v moves to %v", i+1, plots[n], *p)
			}
		}
		if !slices.Equal(trees, w.Planted) || !slices.Equal(water, w.Sprinklers) {
			t.Errorf("size %d: trees or sprinklers move a second time", i+1)
		}
		w.leave()
	}
}
