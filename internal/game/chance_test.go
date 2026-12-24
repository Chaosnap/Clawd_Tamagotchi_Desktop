package game

import (
	"testing"
	"time"
)

// scenes in which the chance events can happen; the others happen on a sunny forenoon on the plaza.
var chanceAt = map[string]struct {
	place string
	min   int
	q     Weather
}{
	"ufo": {"land", 1330, Sunny}, "vending": {"land", 1350, Sunny}, "whale": {"lake", 700, Sunny}, "fuse": {"home", 1000, Storm},
	"radio": {"home", 1240, Sunny}, "knock": {"home", 700, Sunny}, "bow": {"land", 700, Sunny},
}

func chanceWorld(g *Game, id string) *World {
	c, ok := chanceAt[id]
	if !ok {
		c.place, c.min, c.q = "land", 700, Sunny
	}
	w := stageWorld(g, 1, 4, c.min, c.q) // not on a feast day
	w.eager = true
	at := w.places[c.place].Spots["in"]
	if c.place == "land" {
		at = w.land.Spots["plaza"]
		at[1] += 26
	}
	w.goTo(c.place, at[0], at[1], Front)
	if id == "bow" {
		w.plan = dayWeather{W: Rain, From: 400, To: 690, Power: 200}
		w.plan.fill(func(i, n int) int { return n / 2 })
		w.settleAir()
		w.air.Bow, w.airTo.Bow = 220, 220
	}
	for i, f := range w.folk {
		w.Friends[f.def.ID].Met = true
		w.Friends[f.def.ID].P = 20 + i
	}
	g.Swap(&play{})
	g.wait(3)
	return w
}

// Everything that can come by can happen, comes to its end, and leaves nothing behind, whether he is steered or not.
func TestChances(t *testing.T) {
	for _, q := range chances {
		for _, alone := range []bool{false, true} {
			g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
			g.Blind = true
			w := chanceWorld(g, q.ID)
			if q.Fits(w, w.moment()) <= 0 {
				t.Errorf("%s cannot happen in %s", q.ID, w.here.ID)
			}
			w.auto = alone
			w.happens(q)
			w.chanceT = 1 << 30 // and nothing else after it
			n := 0
			for ; n < 60*620 && w.event != ""; n++ {
				g.idle(1)
				w.idle = 0
				if t := w.talk; t != nil && t.up > 60 {
					t.shown = t.total
					g.press(KA)
				}
				if alone && !w.auto { // a key was pressed
					w.auto = true
				}
				if q.ID == "bow" {
					w.air.Bow, w.airTo.Bow = 220, 220
				}
			}
			g.idle(900)
			if w.event != "" {
				t.Errorf("%s (alone %v) does not come to an end", q.ID, alone)
			}
			if len(w.props)+len(w.guests)+len(w.voices) != 0 || w.dark || w.hero.Z != 0 && w.hero.script == nil {
				t.Errorf("%s (alone %v) leaves %d things, %d guests, %d voices; dark: %v; he is %d high", q.ID, alone, len(w.props), len(w.guests), len(w.voices), w.dark, w.hero.Z)
			}
			for _, th := range w.land.Things {
				if th.Tag == "chance" {
					t.Errorf("%s (alone %v) leaves its %s", q.ID, alone, th.Use)
				}
			}
			if alone && (q.ID == "parcel" || q.ID == "plane" || q.ID == "bow" || q.ID == "vending") && w.Count[q.ID] == 0 {
				t.Errorf("he does not use the %s by himself", q.ID)
			}
			if !alone && q.ID == "ufo" && !w.Looks["alien"] {
				t.Error("they did not find him")
			}
			w.leave()
		}
	}
}

// In an hour of play something happens every few minutes, and never the same twice in a row.
func TestChanceComes(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
	g.Blind = true
	w := chanceWorld(g, "")
	last, n := "", 0
	for i := range 60 * 60 * 40 {
		g.idle(1)
		if i%600 == 0 { // he stays at the plaza, by day
			w.Clock.Civ = w.Clock.Civ/1440*1440 + 700
			w.idle = 0
		}
		if w.event != "" && w.event != last {
			last = w.event
			n++
		}
	}
	if n < 4 || n > 16 {
		t.Errorf("%d things in forty minutes", n)
	}
	for i, a := range w.lately {
		for _, b := range w.lately[:i] {
			if a == b {
				t.Errorf("%s twice in %v", a, w.lately)
			}
		}
	}
}
