package game

import (
	"slices"
	"strings"
	"testing"
)

// TestShow goes through the whole show for videos in both languages: every chapter comes to its end, nothing stays away that it waits
// for, the words can be read, and in the end the title is back with the settings of before.
func TestShow(t *testing.T) {
	defer func(a, b bool) { Abroad = a; SetEnglish(b) }(Abroad, english)
	for _, abroad := range []bool{false, true} {
		var g *Game
		ticks := 0
		seen := map[string]int{}
		log, miss := Reel(nil, true, abroad, 0, func(q *Game, chapter string, n int) {
			g, ticks = q, n
			seen[chapter]++
			if d := q.show; d != nil && d.lineT == 0 && len(d.lines) > 2 {
				t.Errorf("%s: %d lines of words: %q", chapter, len(d.lines), d.lines)
			}
		})
		for _, m := range miss {
			t.Errorf("english %v: %s", abroad, m)
		}
		for _, p := range showParts() {
			if seen[p.ID] < 300 {
				t.Errorf("%s is over after %d ticks", p.ID, seen[p.ID])
			}
		}
		if g == nil || g.show != nil {
			t.Fatal("the show does not end")
		}
		if _, ok := g.stack[0].(*title); !ok || g.Set.Hud != 0 || !g.Set.Hints || !g.Set.Names || g.Set.English != abroad {
			t.Error("not everything is as it was before", g.Set)
		}
		t.Logf("english %v: %d:%02d, %d entries", abroad, ticks/3600, ticks/60%60, len(log))
	}
}

// TestShowKeys: whoever films can go to and fro, hold the picture and leave; and nothing is written but his settings.
func TestShowKeys(t *testing.T) {
	files := memStore{}
	g := OpenShow(files, noSpeaker{}, showDay)
	g.Blind = true
	g.wait(200)
	g.press(KA)
	g.wait(60)
	d := g.show
	if d == nil {
		t.Fatal("the show does not begin")
	}
	at := func(want int) {
		t.Helper()
		if g.show != d || d.at != want {
			t.Fatalf("chapter %d instead of %d", d.at, want)
		}
	}
	at(0)
	g.press(KRight)
	at(1)
	g.wait(200)
	g.press(KLeft) // to its beginning
	at(1)
	if d.t > 20 {
		t.Error("it does not begin again")
	}
	g.press(KLeft)
	at(0)
	g.Blind = false
	g.wait(110)
	g.press(KA)
	was := d.T
	g.wait(50)
	if d.T != was {
		t.Error("the picture does not stand still")
	}
	with := slices.Clone(g.C.P)
	g.press(KPeek)
	if len(d.lines) == 0 || slices.Equal(with, g.C.P) || !slices.Equal(d.clean, g.C.P) {
		t.Error("the words do not go while the picture is held")
	}
	g.press(KPeek)
	if !slices.Equal(with, g.C.P) {
		t.Error("the words do not come back")
	}
	g.Blind = true
	g.press(KA)
	g.wait(50)
	if d.T == was {
		t.Error("it does not go on")
	}
	for i := 1; i < len(d.parts); i++ { // every chapter can also be the first one
		g.press(KRight)
		at(i)
		g.wait(150)
	}
	if len(d.Miss) > 0 {
		t.Error(d.Miss)
	}
	g.press(KMenu)
	g.wait(60)
	if _, ok := g.stack[0].(*title); g.show != nil || !ok {
		t.Error("Esc does not lead back to the title")
	}
	g.wait(140) // until the word stands there again
	g.press(KA)
	g.wait(100)
	if g.show == nil {
		t.Error("it does not begin a second time")
	}
	g.Leave()
	for n := range files {
		if !strings.HasPrefix(n, "settings") {
			t.Error("the show has written", n)
		}
	}
}
