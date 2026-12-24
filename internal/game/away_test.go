package game

import (
	"testing"
	"time"
)

// leaveFor makes a world with some beds and animals, shuts the game and opens it again after a while.
func leaveFor(t *testing.T, own bool, d time.Duration) (before, after *World, g *Game) {
	t.Helper()
	files := memStore{}
	now := time.Date(2026, 4, 12, 18, 0, 0, 0, time.UTC)
	g = New(files, noSpeaker{}, now)
	w := newWorld("小克", [2]int{}, own, 11)
	g.enter(w, 1)
	f := fieldSizes[0]
	for i, c := range []string{"radish", "siliconbud", "strawberry"} {
		p := w.dig("land", f[0]+i, f[1])
		p.Crop, p.Gene, p.Wet = c, [3]int{1, 1, 1}, 1500
	}
	w.newAnimal("chicken", 2)
	w.newAnimal("cow", 1)
	w.Friends["moss"].Met = true
	g.Swap(&play{})
	g.wait(5)
	w.save(g, 1)
	w.leave()
	before = w
	g = New(files, noSpeaker{}, now.Add(d))
	after = readWorld(g, 1)
	if after == nil {
		t.Fatal("the world cannot be read")
	}
	g.enter(after, 1)
	g.Swap(&play{})
	g.wait(3)
	return
}

func eggs(w *World) (n int) {
	for _, d := range w.Drops {
		n += b2i(d.ID == "egg" && d.Place == "coop")
	}
	return
}

// TestAway: the player comes back after four days, after forty days, and to a world with a time of its own.
func TestAway(t *testing.T) {
	was, w, g := leaveFor(t, false, 99*time.Hour)
	if d := w.Clock.Day() - was.Clock.Day(); d != 4 {
		t.Errorf("four days became %d", d)
	}
	if w.Clock.Min() != 21*60 {
		t.Errorf("the clock shows %s", clockText(w.Clock.Min()))
	}
	if w.Food < 300 || w.Rest < 150 || w.Fun < 400 {
		t.Errorf("he did not look after himself: %d %d %d", w.Food, w.Rest, w.Fun)
	}
	if len(w.Diary) < 3 {
		t.Errorf("only %d lines in the diary", len(w.Diary))
	}
	if p := w.plotAt[plotKey{"land", fieldSizes[0][0], fieldSizes[0][1]}]; p == nil || !p.ripe() {
		t.Error("the radish is not ripe")
	}
	for _, p := range w.Plots {
		if p.Dead {
			t.Errorf("%s died within four days", p.Crop)
		}
	}
	if len(w.Animals) != 2 || w.Animals[0].Love < 200 || eggs(w) != 2 { // the hen is grown after three days
		t.Errorf("animals: %d, love %d, eggs %d", len(w.Animals), w.Animals[0].Love, eggs(w))
	}
	if _, ok := g.Top().(*awayCard); !ok {
		t.Error("he does not tell about the days")
	}
	g.wait(200)
	g.press(KA)
	g.wait(60)
	if _, ok := g.Top().(*play); !ok {
		t.Error("the page cannot be closed")
	}

	was, w, _ = leaveFor(t, false, 40*24*time.Hour)
	if d := w.Clock.Day() - was.Clock.Day(); d != 40 {
		t.Errorf("forty days became %d", d)
	}
	if a := w.Clock.Age - was.Clock.Age; a != 7*1440 {
		t.Errorf("he lived %d minutes instead of a week", a)
	}

	was, w, g = leaveFor(t, true, 99*time.Hour)
	if w.Clock.Civ-was.Clock.Civ > 1 {
		t.Error("his own time went on without the player")
	}
	if _, ok := g.Top().(*play); !ok {
		t.Error("a page about days that did not happen")
	}
}

// TestForm: whoever stamps the form without changing anything gets a world that follows the clock of the computer.
func TestForm(t *testing.T) {
	now := time.Date(2026, 12, 24, 20, 15, 0, 0, time.UTC)
	g := New(memStore{}, noSpeaker{}, now)
	g.wait(3)
	g.press(KA) // the language
	g.wait(100)
	for range 5 {
		if g.stack[0].(*title).mode == "new" {
			break
		}
		g.press(KA)
		g.wait(5)
	}
	g.ui.focus["new"] = "stamp"
	g.press(KA)
	g.wait(120)
	w := g.W
	if w == nil {
		t.Fatal("no world")
	}
	if w.Clock.Own {
		t.Fatal("the new world has a time of its own")
	}
	if d := w.Clock.Today(); d.M != 12 || d.D != 24 || w.Clock.Min()/60 != 20 {
		t.Errorf("it is %s %s there", d, clockText(w.Clock.Min()))
	}
	if g.Files.Read(slotName(1)) == nil {
		t.Error("it was not saved")
	}
}
