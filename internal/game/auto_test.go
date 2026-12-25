package game

import (
	"fmt"
	"io"
	"testing"
	"time"
)

// Whatever comes into his mind he can do, and it comes to an end.
func TestIdeas(t *testing.T) {
	fits := []struct {
		s   Season
		min int
		q   Weather
	}{{0, 600, Sunny}, {1, 1290, Sunny}, {2, 1000, Rain}, {3, 780, Snow}, {2, 900, Windy}, {1, 1130, Sunny}, {1, 700, Storm}}
	left := map[string]*idea{}
	for _, q := range ideas {
		if left[q.Key] != nil {
			t.Errorf("two ideas are called %s", q.Key)
		}
		left[q.Key] = q
	}
	for i, f := range fits {
		g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
		w := stageWorld(g, f.s, 3, f.min, f.q)
		for id, k := range w.Friends {
			k.Met = id != "null"
		}
		for _, k := range []string{"guitar", "kite", "skateboard", "bubblewand"} {
			w.Tools[k] = 1
		}
		w.Wear = LookOf("farmer").Outfit
		for k, c := range []string{"radish", "carrot", "potato"} {
			p := w.dig("land", fieldSizes[0][0]+k, fieldSizes[0][1])
			p.Crop, p.Gene = c, [3]int{1, 1, 1}
		}
		w.newAnimal("chicken", 2)
		w.newAnimal("sheep", 1)
		w.add("hay", 5, 0)
		g.Swap(&play{})
		g.wait(5)
		w.auto = true
		start := w.Clock.Civ
		for _, q := range ideas {
			w.Clock.Civ, w.Food, w.Rest, w.Fun = start, 500, 500, 500
			if left[q.Key] == nil || i < len(fits)-1 && q.Odds(w, w.moment()) <= 0 {
				continue
			}
			delete(left, q.Key)
			w.follow(q)
			n := 0
			for ; n < 60*600 && w.hero.script != nil; n++ {
				g.idle(1)
			}
			if w.hero.script != nil {
				x, y := w.hero.Px()
				t.Errorf("%s does not come to an end; he is in %s at %d,%d and does %q", q.Key, w.here.ID, x, y, w.hero.set)
				w.hero.stop()
			}
			if !w.auto {
				t.Fatalf("%s: he does not live by himself any more", q.Key)
			}
			if w.hero.Unseen || w.hero.robe != nil || w.hero.quilt != 0 || w.hero.Z != 0 || w.hero.board {
				t.Errorf("%s leaves something behind", q.Key)
				w.hero.Unseen, w.hero.robe, w.hero.quilt, w.hero.Z, w.hero.board = false, nil, 0, 0, false
			}
			for _, k := range w.folk {
				if k.talking {
					t.Errorf("%s: %s goes on talking", q.Key, k.def.ID)
					k.talking = false
				}
			}
		}
		w.leave()
	}
}

// A day by himself: he does many things, sees places and looks after himself.
func TestAlone(t *testing.T) {
	for _, f := range []struct {
		s Season
		q Weather
	}{{0, Sunny}, {3, Snow}} {
		l := Watch(io.Discard, f.s, 360, f.q, 24*60)
		if len(l.Ideas) < 14 || len(l.Places) < 5 || l.Low[0] < 100 || l.Low[1] < 40 || l.Low[2] < 100 || l.Longest > 700 || l.Idle > 400 {
			t.Errorf("season %d: %+v", f.s, l)
		}
	}
}

// The switch: on for every world that does not say otherwise, also for old ones; any key takes the reins; it is saved.
func TestSwitch(t *testing.T) {
	files := memStore{}
	now := time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC)
	g := New(files, noSpeaker{}, now)
	w := newWorld("小克", [2]int{}, true, 11)
	g.enter(w, 1)
	g.Swap(&play{})
	g.idle(230)
	if w.auto {
		t.Error("he does not wait for the player at all")
	}
	g.idle(60)
	if !w.auto {
		t.Fatal("he does not begin to live by himself")
	}
	about := func() string {
		h := w.hero
		x, y := h.Px()
		s := fmt.Sprintf("auto %v, busy %v, soft %v, does %q, plan %q, in %s at %d,%d, idle %d, %d screens, curtain %v, talk %v", w.auto, h.busy(), h.soft, h.set, w.mind.plan, w.here.ID, x, y, w.idle, len(g.stack), g.wipe != nil || g.tilt != nil, w.talk != nil)
		if w.talk != nil {
			s += fmt.Sprintf(" %+v", *w.talk)
		}
		return s
	}
	was := about()
	g.press(KPeek)
	if !w.auto {
		t.Error("a look at his needs disturbs him")
	}
	g.press(KA)
	if w.auto || w.hero.busy() {
		t.Error("the first key does more than taking the reins:", about(), "before:", was)
	}
	for g.wipe != nil || g.tilt != nil { // he was just going through a door
		g.idle(1)
	}
	g.press(KMenu)
	if len(g.stack) != 2 {
		t.Error("the menu does not open:", about())
	}
	g.press(KMenu)
	g.idle(3500)
	if w.auto {
		t.Error("he takes the reins again too early")
	}
	g.idle(4000)
	if !w.auto {
		t.Error("he does not go on by himself:", about())
	}
	g.press(KMenu)
	if w.auto || len(g.stack) != 1 {
		t.Error("the key for the menu does more than taking the reins")
	}
	w.Stay = true
	g.idle(9000)
	if w.auto {
		t.Error("he does not stay although he should")
	}
	w.save(g, 1)
	w.leave()
	g = New(files, noSpeaker{}, now)
	if w = readWorld(g, 1); w == nil || !w.Stay {
		t.Error("the switch is not saved")
	}
}

// When he begins to live by himself can be chosen, and whoever wants to watch does not have to wait.
func TestLetGo(t *testing.T) {
	now := time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC)
	files := memStore{"settings.json": []byte(`{"AutoMin": 5}`)}
	if g := New(files, noSpeaker{}, now); g.Set.patience() != 5*3600 {
		t.Error("what was chosen before is forgotten:", g.Set.patience())
	}
	files = memStore{"settings.json": []byte(`{"AutoMin": 2}`)}
	g := New(files, noSpeaker{}, now)
	if g.Set.patience() != 3600 {
		t.Error("he waits for", g.Set.patience(), "ticks")
	}
	w := newWorld("小克", [2]int{}, true, 11)
	g.enter(w, 1)
	g.Swap(&play{})
	g.idle(4)
	g.hold(3, KWatch)
	if !w.auto {
		t.Fatal("the key does not let him go")
	}
	g.hold(20, KWatch) // it is still down
	g.idle(30)
	if !w.auto {
		t.Error("the same key takes the reins again")
	}
	g.hover(5, 200, 200)
	if !w.auto {
		t.Error("moving the mouse takes the reins")
	}
	g.press(KWatch)
	if w.auto {
		t.Error("the key does not take the reins")
	}
	for g.wipe != nil || g.tilt != nil {
		g.idle(1)
	}
	// from the settings, with the mouse, whose button is let go late
	pc := newComputer(g, "settings").(*computer)
	pc.tab["set"] = 2
	g.Push(pc)
	g.idle(20)
	g.ui.focus["pc:settings"] = "watch"
	g.press(KA)
	g.idle(30)
	if !w.auto || len(g.stack) != 1 {
		t.Errorf("the button in the settings does not let him go: %v, %d screens", w.auto, len(g.stack))
	}
	g.press(KA)
	for g.wipe != nil || g.tilt != nil {
		g.idle(1)
	}
	// he sits on a bench, and the player goes away
	w.run(&w.hero.Actor, true, func(s *S) {
		s.Set("sit")
		for i := 0; i < 100 || w.steered(); i++ {
			s.Wait(1)
		}
	})
	g.Set.Alone = 10
	w.idle = 0
	g.idle(500)
	if w.auto {
		t.Error("ten seconds are not over yet")
	}
	g.idle(200)
	if !w.auto || w.hero.set == "sit" {
		t.Errorf("he goes on sitting: %v, %q", w.auto, w.hero.set)
	}
}
