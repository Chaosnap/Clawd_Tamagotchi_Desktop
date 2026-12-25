package game

import (
	"maps"
	"slices"
	"testing"
	"time"
)

// Whoever looks for a way finds one if there is one, goes along it without ever standing still, and arrives.
func TestWays(t *testing.T) {
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, 700, Sunny)
	for _, id := range slices.Sorted(maps.Keys(w.places)) {
		p, r := w.places[id], NewRand(uint64(len(id))*31+7)
		point := func() (int, int) {
			for {
				if x, y := r.N(p.W), r.N(p.H); p.Free(x, y, feet) {
					return x, y
				}
			}
		}
		n := 60
		if p == w.land {
			n = 500
		}
		apart, odd, turns := 0, 0, 0
		var all, worst time.Duration
		for range n {
			x0, y0 := point()
			x1, y1 := point()
			start := time.Now()
			way := p.Way(x0, y0, x1, y1)
			took := time.Since(start)
			all, worst = all+took, max(worst, took)
			if !p.joined(x0, y0, x1, y1) {
				apart++
				continue
			}
			a := &Actor{Wide: feet}
			a.put(p, x0, y0)
			at, long := [2]int{x0, y0}, 0
			for _, q := range way {
				if bearing(at, q) < 0 {
					odd++
				}
				long += max(abs(q[0]-at[0]), abs(q[1]-at[1])) + min(abs(q[0]-at[0]), abs(q[1]-at[1]))/2
				at = q
			}
			turns += len(way)
			a.way = way
			still, ticks := 0, 0
			for {
				x, y := a.X, a.Y
				if a.follow(384) {
					break
				}
				if ticks++; a.X == x && a.Y == y {
					still++
				}
				if i, j := a.Px(); !p.Free(i, j, feet) {
					t.Fatalf("%s: from %d,%d to %d,%d he stands in something at %d,%d", id, x0, y0, x1, y1, i, j)
				}
				if ticks > long+60 {
					break
				}
			}
			near := 1
			if p.ladderAt(x1, y1) != nil { // there he climbs in the middle
				near = 8
			}
			if x, y := a.Px(); dist(x-x1, y-y1) > near {
				t.Errorf("%s: from %d,%d to %d,%d he comes as far as %d,%d by %v", id, x0, y0, x1, y1, x, y, way)
			}
			if still > 0 {
				t.Errorf("%s: from %d,%d to %d,%d he stands still for %d ticks", id, x0, y0, x1, y1, still)
			}
		}
		t.Logf("%s: %d ways, %d apart, %d turns, %d crooked pieces; %v on the average, %v at most", id, n, apart, turns, odd, all/time.Duration(n), worst)
		if p == w.land { // is it worth while to turn less often?
			for _, toll := range []int32{3, 8, 14, 22} {
				old, long, n := turnToll, 0, 0
				turnToll = toll
				r := NewRand(77)
				for range 200 {
					x, y := p.Near(r.N(p.W), r.N(p.H), feet)
					u, v := p.Near(r.N(p.W), r.N(p.H), feet)
					at := [2]int{x, y}
					for _, q := range p.Way(x, y, u, v) {
						long += dist(q[0]-at[0], q[1]-at[1])
						at = q
						n++
					}
				}
				t.Logf("a turn costs %d: %d turns, %d px", toll, n, long)
				turnToll = old
			}
		}
		if odd > n/6 {
			t.Errorf("%s: %d of %d ways have pieces in none of the eight directions", id, odd, n)
		}
	}
}

// Something is put down in front of him while he is on his way: he goes round it.
func TestDetour(t *testing.T) {
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, 700, Sunny)
	p := w.land
	at := p.Spots["plaza"]
	a := &Actor{Wide: feet}
	x0, y0 := p.Near(at[0]-120, at[1], feet)
	x1, y1 := p.Near(at[0]+120, at[1], feet)
	a.put(p, x0, y0)
	a.way = p.Way(x0, y0, x1, y1)
	for i := 0; ; i++ {
		if i == 20 {
			x, y := a.Px()
			p.fill(x+14, y-20, 12, 40, 1)
		}
		if a.follow(384) {
			break
		}
		if i > 600 {
			t.Fatal("he never arrives")
		}
	}
	if x, y := a.Px(); dist(x-x1, y-y1) > 2 {
		t.Errorf("he comes as far as %d,%d and not to %d,%d", x, y, x1, y1)
	}
}

// He stays in the middle of the picture while he walks, which moves by the same bit in every tick; when he stops, it stops with him.
func TestCamera(t *testing.T) {
	g, w := playing(t)
	v := g.view
	see := func() (bg, he int) {
		w.aim()
		x, _ := g.over(&w.hero.Actor)
		return v.SX(0) * 2, x
	}
	for _, q := range [][3]int{{0, 0, 384 * 4 >> 8}, {int(KRun), 0, 640 * 4 >> 8}} {
		p := w.places["arcade"]
		in := p.Spots["in"]
		w.goTo("arcade", in[0]+110, in[1], Front)
		g.wait(70)
		steer := func(n int) {
			if q[0] != 0 {
				g.hold(n, KRight, Btn(q[0]))
			} else {
				g.hold(n, KRight)
			}
		}
		steer(3)
		bg, he := see()
		for i := range 20 {
			steer(1)
			b, h := see()
			if h != he {
				t.Errorf("tick %d: he moves on the screen from %d to %d", i, he, h)
			}
			if bg-b != q[2] {
				t.Errorf("tick %d: the picture moves by %d instead of %d", i, bg-b, q[2])
			}
			bg, he = b, h
		}
		g.wait(1)
		bg, he = see()
		for i := range 60 {
			g.wait(1)
			if b, h := see(); b != bg || h != he {
				t.Errorf("%d ticks after he has stopped the picture still moves: %d %d, before %d %d", i, b, h, bg, he)
			}
		}
	}
}
