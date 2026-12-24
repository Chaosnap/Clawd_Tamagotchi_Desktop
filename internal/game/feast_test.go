package game

import (
	"testing"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The tables of the feasts name only things that exist.
func TestFinery(t *testing.T) {
	for _, f := range feasts {
		q := fineries[f.ID]
		if q == nil {
			t.Errorf("%s: no finery", f.ID)
			continue
		}
		if folkByID(q.Host) == nil {
			t.Errorf("%s: nobody is called %s", f.ID, q.Host)
		}
		for _, h := range q.Hats {
			if !px.Has("z_hat_" + h) {
				t.Errorf("%s: no hat %s", f.ID, h)
			}
		}
		if q.Look != "" && LookOf(q.Look).ID != q.Look {
			t.Errorf("%s: no look %s", f.ID, q.Look)
		}
		if Items[q.Gift] == nil {
			t.Errorf("%s: no gift %s", f.ID, q.Gift)
		}
		for _, id := range q.Food {
			if Items[id] == nil {
				t.Errorf("%s: no food %s", f.ID, id)
			}
		}
		if r := revels[f.ID]; r == nil || r.Name.En == "" || r.Name.Zh == "" || r.Do == nil {
			t.Errorf("%s: no play", f.ID)
		}
	}
}

// Every feast can be played: by himself, by somebody who presses all kinds of keys, and by somebody who leaves in the middle.
func TestRevels(t *testing.T) {
	for _, f := range feasts {
		for mode := range 3 {
			g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
			g.Blind = true
			w := feastWorld(g, f.ID)
			line := w.places["fair"].Spot.Line
			w.goTo("fair", 150, line+16, Right)
			g.Swap(&play{})
			g.idle(10)
			w.auto = mode == 0
			ended := false
			w.run(&w.hero.Actor, true, func(s *S) {
				w.joinFeast(s)
				ended = true
				s.Wait(30)
			})
			coins := w.Coins
			r := NewRand(uint64(7 + mode))
			for i := range 60 * 60 * 6 {
				g.idle(1)
				w.idle, w.auto = 0, mode == 0
				if q := w.talk; q != nil && q.up >= 12 {
					q.shown = q.total
					if i%7 == 0 {
						g.press(KA)
					}
				} else if mode == 1 && w.board != nil && i%9 == 0 {
					g.press(One(r, []Btn{KUp, KDown, KLeft, KRight, KA, KA, KA}))
				} else if mode == 2 && w.board != nil && i%400 == 399 {
					g.press(KB)
				}
				if ended && g.tilt == nil {
					break
				}
			}
			if !ended {
				t.Errorf("%s (%d) does not come to an end; talk %v, board %v", f.ID, mode, w.talk != nil, w.board != nil)
				w.stopAll()
				continue
			}
			w.auto = false
			for i := 0; i < 3000 && len(w.props) > 0; i++ { // lanterns fly for a while
				g.idle(1)
				w.idle = 0
			}
			if w.board != nil || w.camTo != nil || w.light != nil || w.afar || w.cue != "" || w.hero.robe != nil || w.hero.Z != 0 || w.hero.Unseen || w.dark || w.partying != 0 {
				t.Errorf("%s (%d) leaves something behind: board %v camera %v light %v far %v cue %q robe %v height %d dark %v party %d", f.ID, mode, w.board != nil, w.camTo != nil, w.light != nil, w.afar, w.cue, w.hero.robe != nil, w.hero.Z, w.dark, w.partying)
			}
			if w.here.ID != "fair" {
				t.Errorf("%s (%d) ends at %s", f.ID, mode, w.here.ID)
			}
			if len(w.props) > 0 {
				t.Errorf("%s (%d) leaves %d things", f.ID, mode, len(w.props))
			}
			for _, q := range w.folk {
				if q.staged || q.Unseen {
					t.Errorf("%s (%d): %s is still playing", f.ID, mode, q.def.ID)
				}
			}
			if _, y := w.hero.Px(); y < line+2 {
				t.Errorf("%s (%d): he stands at %d, the ground begins at %d", f.ID, mode, y, line)
			}
			if mode == 0 && (w.Daily["prize"] == 0 || w.Coins <= coins) {
				t.Errorf("%s: no prize", f.ID)
			}
			w.stopAll()
		}
	}
}

// Three signs always lead to one box.
func TestFoolPuzzle(t *testing.T) {
	r := NewRand(5)
	for range 200 {
		l, prize := foolPuzzle(r)
		if q := solve(l); len(q) != 1 || q[0] != prize {
			t.Fatalf("%v: %v, want %d", l, q, prize)
		}
	}
}

func TestDice(t *testing.T) {
	for _, q := range []struct {
		d [6]int
		n int
	}{{[6]int{1, 2, 3, 5, 6, 6}, 0}, {[6]int{4, 2, 3, 5, 6, 6}, 1}, {[6]int{4, 4, 3, 5, 6, 6}, 2}, {[6]int{2, 2, 2, 2, 6, 5}, 3}, {[6]int{4, 4, 4, 1, 2, 3}, 4}, {[6]int{1, 2, 3, 4, 5, 6}, 5}, {[6]int{4, 4, 4, 4, 1, 1}, 6}, {[6]int{3, 3, 3, 3, 3, 1}, 6}} {
		if n := judge(q.d); n != q.n {
			t.Errorf("%v is %s, want %s", q.d, throws[n].Name.En, throws[q.n].Name.En)
		}
	}
}

// The evening of the birthday: it is dark at home, they are all there, and afterwards everybody stands under the open sky.
func TestBirthday(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Blind = true
	w := feastWorld(g, "birthday")
	w.Flags["greeted"] = 0
	at := w.land.Spots["home"]
	w.goTo("land", at[0], at[1]+20, Front)
	g.Swap(&play{})
	for i := range 60 * 60 {
		g.idle(1)
		if q := w.talk; q != nil && q.up >= 12 && i%7 == 0 {
			q.shown = q.total
			g.press(KA)
		}
		if i > 60 && !w.hero.busy() {
			break
		}
	}
	if w.Flags["greeted"] != 2026 || w.count("cake_birthday") == 0 {
		t.Error("no greeting, or no cake")
	}
	now := g.In.Now.Add(9 * time.Hour)
	g.In.Now, w.Clock.Civ = now, civil(now)
	in := w.places["home"].Spots["in"]
	w.goTo("home", in[0], in[1], Right)
	if !w.dark || w.partying != 1 {
		t.Fatal("nobody is hiding")
	}
	guests := 0
	for i := range 60 * 60 * 6 {
		if w.board != nil && i%70 < 40 {
			g.hold(1, KA)
		} else {
			g.idle(1)
		}
		w.idle = 0
		if q := w.talk; q != nil && q.up >= 12 && i%7 == 0 {
			q.shown = q.total
			g.press(KA)
		}
		n := 0
		for _, f := range w.folk {
			n += b2i(f.Place == w.here)
		}
		if w.here.ID == "home" {
			guests = max(guests, n)
		}
		if i > 200 && !w.hero.busy() && g.tilt == nil {
			break
		}
	}
	if guests < 6 {
		t.Errorf("%d guests", guests)
	}
	if w.hero.busy() || w.here.ID != "fair" || w.dark || w.partying != 0 || w.afar || w.board != nil {
		t.Errorf("it ends at %s; busy %v, dark %v, party %d, far %v", w.here.ID, w.hero.busy(), w.dark, w.partying, w.afar)
	}
	if w.Flags["birthday"] != 2026 || !w.Looks["birthday"] {
		t.Error("the day is not marked, or no clothes")
	}
	// who was away on the day itself finds it kept for a week
	w = feastWorld(g, "birthday")
	w.Count["min"] = 9999
	w.Clock.Civ += 3 * 1440
	g.In.Now = g.In.Now.Add(3 * 24 * time.Hour)
	w.setDay()
	if w.feast == nil || w.feast.ID != "birthday" {
		t.Error("three days later it is forgotten")
	}
	w.stopAll()
}
