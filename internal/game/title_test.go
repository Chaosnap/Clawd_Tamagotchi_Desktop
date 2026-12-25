package game

import (
	"slices"
	"testing"
	"time"
)

var titleDay = time.Date(2026, 12, 24, 21, 40, 0, 0, time.UTC)

func titleAt(scene int) (*Game, *title) {
	g := New(memStore{}, noSpeaker{}, titleDay)
	g.Set.Told, g.Set.Stage = true, scene+1
	g.stack[0] = newTitle(g)
	return g, g.stack[0].(*title)
}

// TestTitle: in every scene they go about their business for some minutes, and nobody walks out of the picture, into the words or into the menu.
func TestTitle(t *testing.T) {
	for i, id := range stageIDs {
		g, m := titleAt(i)
		for k := range 9000 {
			g.skip = k%50 != 49
			g.Tick(&Input{Now: titleDay, MX: -1, MY: -1})
			q := m.q
			if g.skip || q.t < q.lit+60 {
				continue
			}
			if q.id != id {
				t.Fatalf("%s instead of %s", q.id, id)
			}
			for _, a := range q.cast {
				x, y, w, h := q.d.Box(a.c)
				who := a.name + a.set
				if x < -40 || x+w > W+40 || a.c.Z < 40 {
					t.Fatalf("%s, tick %d: %s stands at %d..%d", id, k, who, x, x+w)
				}
				if h > 0 && y < taglineY+24 && x < 520 && x+w > 120 {
					t.Fatalf("%s, tick %d: %s is as high as the words: %d", id, k, who, y)
				}
				if low := y + h; low > choiceY+4 && !a.c.Clip {
					t.Fatalf("%s, tick %d: %s stands in the menu: %d", id, k, who, low)
				}
			}
		}
		if m.q.t < 8000 {
			t.Errorf("%s has begun again after %d ticks", id, m.q.t)
		}
		if n := len(m.q.motes); n >= mostMotes {
			t.Errorf("%s: %d things fly about", id, n)
		}
		m.q.close()
	}
}

// TestTitleStill: only those who live there move. The camera and what is built stand still, so two pictures that lie long apart fit best on
// each other when neither is pushed to the side.
func TestTitleStill(t *testing.T) {
	for i, id := range stageIDs {
		g, m := titleAt(i)
		var l [3][]uint32
		for k, at := range [3]int{700, 1400, 2050} {
			for m.q == nil || m.q.t < at {
				g.skip = m.q == nil || m.q.t < at-1
				g.Tick(&Input{Now: titleDay, MX: -1, MY: -1})
			}
			l[k] = slices.Clone(g.C.P)
		}
		for k := 1; k < 3; k++ {
			best, least := 99, 1<<62
			for push := -6; push <= 6; push++ {
				sum := 0
				for y := 110; y < 310; y++ {
					for x := 10; x < W-10; x++ {
						a, b := l[0][y*W+x], l[k][y*W+x+push]
						for s := 0; s < 24; s += 8 {
							sum += min(abs(int(a>>s&255)-int(b>>s&255)), 40) // who walks about does not count for much
						}
					}
				}
				if sum < least {
					best, least = push, sum
				}
			}
			if best != 0 {
				t.Errorf("%s: the picture has moved by %d", id, best)
			}
		}
		m.q.close()
	}
}

// TestTitleTurns: whoever opens the game five times has seen all of them; and nobody waits long for the menu.
func TestTitleTurns(t *testing.T) {
	files, seen := memStore{}, map[string]bool{}
	for range stageIDs {
		g := New(files, noSpeaker{}, titleDay)
		if g.Set.Told = true; g.stack[0].(*title).mode != "" {
			g.stack[0] = newTitle(g)
		}
		g.wait(160)
		m := g.stack[0].(*title)
		seen[m.q.id] = true
		if m.word.t < menuAt {
			t.Errorf("%s: no menu after 160 ticks", m.q.id)
		}
		g.press(KRight)
		if g.press(KA); m.mode != "settings" {
			t.Errorf("%s: the second choice leads to %q", m.q.id, m.mode)
		}
		g.wait(10)
		g.press(KMenu)
		if m.mode != "" {
			t.Errorf("%s: no way back out of %q", m.q.id, m.mode)
		}
		m.q.close()
	}
	if len(seen) != len(stageIDs) {
		t.Error("only", seen)
	}
}

// TestTitleHurry: a key in the first moments leads to the menu at once, and does nothing else.
func TestTitleHurry(t *testing.T) {
	for i, id := range stageIDs {
		g, m := titleAt(i)
		g.wait(20)
		if g.press(KA); m.word.t < menuAt || m.mode != "" || g.wipe != nil {
			t.Errorf("%s: %d, %q", id, m.word.t, m.mode)
		}
		g.wait(200)
		m.q.close()
	}
}

// TestTitleTour: the check of a package (desk/tour.go) presses the mouse at a certain point to begin a new world.
func TestTitleTour(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, titleDay)
	g.wait(60)
	click := func(x, y int) {
		g.hover(3, x, y)
		g.Tick(&Input{Now: titleDay, MX: x, MY: y, MIn: true, MHit: 1, MHeld: 1})
		g.hover(1, x, y)
	}
	m := g.stack[0].(*title)
	if click(254, 213); m.mode != "" || !g.Set.Told {
		t.Fatal("no language was chosen")
	}
	g.wait(170)
	if click(TourNew[0], TourNew[1]); m.mode != "new" {
		t.Fatalf("mode %q", m.mode)
	}
}

func BenchmarkTitleCamp(b *testing.B)   { benchTitle(b, 0) }
func BenchmarkTitleRoom(b *testing.B)   { benchTitle(b, 1) }
func BenchmarkTitleSpring(b *testing.B) { benchTitle(b, 3) }
func BenchmarkTitlePier(b *testing.B)   { benchTitle(b, 4) }

func benchTitle(b *testing.B, scene int) {
	g, m := titleAt(scene)
	g.wait(400)
	for b.Loop() {
		g.Tick(&Input{Now: titleDay, MX: -1, MY: -1})
	}
	m.q.close()
}
