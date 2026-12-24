package game

import (
	"testing"
	"time"
)

// anglerIn puts him at the edge of a water, with bait.
func anglerIn(g *Game, id string, s Season, min int) (*World, *angling) {
	w := stageWorld(g, s, 3, min, Sunny)
	g.Swap(&play{})
	for _, b := range []string{"bait", "shrimp", "corn"} {
		w.add(b, 60, 0)
	}
	w.goTo("land", 153*T8, 74*T8, Front)
	g.idle(4)
	w.run(&w.hero.Actor, false, func(s *S) { w.holdRod(s, waterByID(id)) })
	g.idle(4)
	return w, w.angling
}

// TestAngling lets a robot fish in every water, and he has to come back to where he was.
func TestAngling(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC))
	g.Blind = true
	for i, q := range waters {
		s := Season(i % 3)
		if q.Kind == "ice" {
			s = 3
		}
		w, a := anglerIn(g, q.ID, s, 700)
		if a == nil {
			t.Fatalf("%s: he does not fish", q.ID)
		}
		x, y := a.from[0], a.from[1]
		a.robot = true
		n := 0
		for ; n < 60 && a.caught < 3 && !a.done; n++ {
			g.idle(120)
		}
		if a.caught < 3 {
			who := ""
			if a.who != nil && a.who.f != nil {
				who = a.who.f.ID
			}
			t.Errorf("%s: only %d fish in two minutes (state %d since %d, %d fish in the water, %s at the hook, tension %d, life %d)", q.ID, a.caught, a.st, a.t, len(a.fish), who, a.tension, a.life)
		}
		for _, f := range a.fish {
			if f.x>>8 < -40 || f.x>>8 > q.W+80 || f.y>>8 < a.c.Top-60 || f.y>>8 > a.place.H {
				t.Errorf("%s: %s swims at %d,%d", q.ID, f.f.ID, f.x>>8, f.y>>8)
			}
		}
		t.Logf("%s: %d fish in %d s", q.ID, a.caught, n*2)
		a.robot = false
		for range 8 { // the player has enough
			if g.press(KB); a.done {
				break
			}
			g.idle(100)
		}
		g.idle(90)
		hx, hy := w.hero.Px()
		if !a.done || w.here != w.land || abs(hx-x)+abs(hy-y) > 2 || len(g.stack) != 1 || w.angling != nil {
			t.Errorf("%s: he does not come back: done %v, in %s at %d,%d instead of %d,%d, %d screens", q.ID, a.done, w.here.ID, hx, hy, x, y, len(g.stack))
		}
	}
}

// TestAnglingSaved: whoever closes the game while he fishes finds him at the shore again.
func TestAnglingSaved(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC))
	g.Blind = true
	w, a := anglerIn(g, "lake", 1, 700)
	if a == nil {
		t.Fatal("he does not fish")
	}
	w.stow()
	if w.At != "land" || w.X != a.from[0] || w.Y != a.from[1] {
		t.Errorf("he is kept in %s at %d,%d", w.At, w.X, w.Y)
	}
	w.hero.stop() // something else happens
	g.idle(3)
	if w.here != w.land || len(g.stack) != 1 || w.angling != nil {
		t.Errorf("he is in %s, %d screens", w.here.ID, len(g.stack))
	}
}

// TestTastes: every fish likes something, and everything that it likes can be put on a hook.
func TestTastes(t *testing.T) {
	for _, f := range Fishes {
		if f.Rare < 1 {
			continue
		}
		best := 0
		for _, b := range baitList {
			if b.ID != "coin" && Items[b.ID] == nil {
				t.Errorf("no item %s", b.ID)
			}
			best = max(best, likes(f, b.ID))
		}
		if best < 3 {
			t.Errorf("%s likes nothing", f.ID)
		}
		if p := picOfFish(f, 1); p.f[0].W < 4 {
			t.Errorf("%s has no picture", f.ID)
		}
	}
}

// TestWaters: at every hour of every season something lives in each water.
func TestWaters(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC))
	g.Blind = true
	for s := range Season(4) {
		w := stageWorld(g, s, 3, 0, Sunny)
		for h := range 24 {
			w.Clock.Civ = int64((int(s)*7+2)*1440 + h*60)
			for _, q := range waters {
				if w.bites(q.Fish, 4) == nil {
					t.Errorf("%s: nobody at home in season %d at %d", q.ID, s, h)
				}
			}
		}
	}
	// and every shore leads to its water
	w := stageWorld(g, 1, 3, 720, Sunny)
	for _, l := range []struct {
		id   string
		x, y int
	}{{"lake", 80, 122}, {"sea", 174, 164}, {"lotus", 40, 112}, {"basin", 150, 126}, {"hot", 208, 28}} {
		if q := w.waterAt(l.x*T8, l.y*T8); q == nil || q.ID != l.id {
			t.Errorf("at %d,%d there is %v, not %s", l.x, l.y, q, l.id)
		}
	}
}
