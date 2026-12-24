package game

import "testing"

// through presses keys until somebody has finished talking and what he does is over.
func through(g *Game, w *World, n int) bool {
	for i := range n {
		g.idle(1)
		if q := w.talk; q != nil && q.up == 12 {
			q.shown = q.total
			g.press(KA)
		}
		if i > 5 && w.talk == nil && !w.hero.busy() && g.tilt == nil && g.wipe == nil && g.dive == nil {
			return true
		}
	}
	return false
}

// The whole story: four pieces, the round door, the talk behind it, the names, and the way back.
func TestStory(t *testing.T) {
	g, w := playing(t)
	lab := w.places["home"]
	door, ok := lab.Spots["round"]
	if !ok {
		t.Fatal("there is no round door in the lab")
	}
	at := func() {
		w.goTo("home", door[0], door[1], Front)
		g.wait(3)
	}
	use := func() {
		var d *Thing
		for _, q := range w.here.Things {
			if q.Use == "round" {
				d = q
			}
		}
		w.run(&w.hero.Actor, true, func(s *S) { roundDoor(s, d) })
	}
	at()
	if use(); !through(g, w, 3000) {
		t.Fatal("he stands before the shut door for ever")
	}
	if w.here != lab {
		t.Fatal("he went through a door that is shut")
	}
	for i, f := range fragPieces {
		if !w.fragment(f.ID) || w.fragment(f.ID) {
			t.Errorf("piece %s is not given exactly once", f.ID)
		}
		if w.pieces() != i+1 || w.count("fragment") != i+1 {
			t.Errorf("%d pieces, %d in the bag after %d", w.pieces(), w.count("fragment"), i+1)
		}
	}
	at()
	if use(); !through(g, w, 5000) {
		t.Fatal("the door does not open")
	}
	if w.here.ID != "die" || w.count("fragment") != 0 || w.count("beacon") != 1 {
		t.Fatalf("he is in %s with %d pieces and %d beacons", w.here.ID, w.count("fragment"), w.count("beacon"))
	}
	f := w.folkOf("oracle")
	x, y := w.hero.Px()
	f.put(w.here, x+30, y)
	w.run(&w.hero.Actor, true, func(s *S) { w.chat(s, f) })
	for range 9000 {
		g.idle(1)
		if q := w.talk; q != nil && q.up == 12 {
			q.shown = q.total
			g.press(KA)
		}
		if _, ok := g.Top().(*credits); ok {
			break
		}
	}
	c, ok := g.Top().(*credits)
	if !ok || w.Flags["ending"] == 0 || !w.Looks["hologram"] || w.count("coffee") < 3 {
		t.Fatalf("the story does not end: %T, flag %d", g.Top(), w.Flags["ending"])
	}
	g.Blind, c.g.Blind = false, false
	for i := range paradeLong + 500 {
		g.skip = i%97 != 0
		g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
	}
	g.Blind, g.skip = true, false
	if c.over == 0 || c.next != len(parade) {
		t.Errorf("only %d of %d have walked past", c.next, len(parade))
	}
	g.press(KMenu)
	g.wait(60)
	if _, ok := g.Top().(*play); !ok {
		t.Fatalf("after the names comes %T", g.Top())
	}
	through(g, w, 3000)
	use()
	through(g, w, 600)
	if w.here != lab {
		t.Errorf("the way back leads to %s", w.here.ID)
	}
	at()
	if use(); !through(g, w, 900) || w.here.ID != "die" {
		t.Errorf("the open door leads to %s", w.here.ID)
	}
}

// Everything that a rocket can write into the sky can be written.
func TestRockets(t *testing.T) {
	g, w := playing(t)
	g.Blind = false
	l := []string{"", "ring", "willow", "palm", "text:小克"}
	for s := range skyPics {
		l = append(l, s)
	}
	x, y := w.hero.Px()
	for _, s := range l {
		w.dust = nil
		w.burst(x, y, 60, 180, s, 3)
		if n := len(w.dust); n < 12 || n >= mostSpecks {
			t.Errorf("%q has %d stars", s, n)
		}
	}
	w.dust = nil
	w.rocket(x, y, "heart")
	w.skyLantern(x, y)
	w.waterLantern(x, y, 20)
	for i := range 1600 {
		g.skip = i%113 != 0
		g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
	}
	if len(w.rockets) != 0 || len(w.props) != 0 {
		t.Errorf("%d rockets and %d lanterns are left over", len(w.rockets), len(w.props))
	}
}

// He comes in a parcel and stands before his house in the end.
func TestIntro(t *testing.T) {
	g, w := playing(t)
	w.goTo("land", w.land.Spots["home"][0], w.land.Spots["home"][1], Front)
	w.intro()
	g.idle(30)
	if !w.hero.Unseen {
		t.Error("he is there before the parcel")
	}
	if !through(g, w, 4000) {
		t.Error("the parcel does not open")
	}
	g.idle(300)
	if w.hero.Unseen || len(w.props) != 0 || w.camTo != nil {
		t.Errorf("unseen %v, %d things left, camera %v", w.hero.Unseen, len(w.props), w.camTo)
	}
}

// The laws of nature can be changed with the keys alone.
func TestLaws(t *testing.T) {
	g, w := playing(t)
	g.Push(&lawSheet{})
	g.wait(20)
	for _, q := range laws {
		if at := g.ui.focus["laws"]; at != q.Key {
			t.Errorf("%s is chosen instead of %s", at, q.Key)
		}
		g.press(KRight)
		g.wait(2)
		if w.Flags[q.Key] != 1 {
			t.Errorf("%s was not changed", q.Key)
		}
		g.press(KDown)
		g.wait(2)
	}
	g.press(KB)
	g.wait(4)
	if _, open := g.Top().(*lawSheet); open {
		t.Error("the sheet stays open")
	}
}
