package game

import "time"

// ChanceCards takes pictures of what comes by without being asked for.
func ChanceCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	n := 600
	shot := func(name string) {
		g.toasts = nil
		g.wait(1)
		l = append(l, g.snap(num(n)+"_"+name))
		n++
	}
	strip := func(name string, every int) {
		l = append(l, g.strip(num(n)+"_"+name, every))
		n++
	}
	var w *World
	begin := func(id, place, spot string, dx, dy int, s Season, min int, q Weather) {
		w = stageWorld(g, s, 3, min, q)
		at := w.places[place].Spots[spot]
		x, y := w.places[place].Near(at[0]+dx, at[1]+dy, 14)
		w.goTo(place, x, y, Front)
		g.Swap(&play{})
		if id == "bow" {
			w.air.Bow, w.airTo.Bow = 230, 230
		}
		g.wait(30)
		for _, c := range chances {
			if c.ID == id {
				w.happens(c)
			}
		}
	}
	begin("parcel", "land", "home", 40, 40, 0, 640, Sunny)
	g.wait(210)
	shot("parcel")
	begin("plane", "land", "garden", 60, 40, 0, 700, Windy)
	g.wait(140)
	shot("plane")
	begin("visitor", "land", "plaza", 0, 60, 1, 660, Sunny)
	for i := 0; i < 2400 && (len(w.guests) == 0 || w.guests[0].bubbleT == 0); i++ {
		g.idle(1)
	}
	g.wait(40)
	shot("visitor")
	begin("ducks", "land", "farm", 0, 60, 0, 560, Sunny)
	g.wait(560)
	shot("ducks")
	begin("cloud", "land", "pasture", 0, 30, 0, 780, Sunny)
	for i := 0; i < 900 && w.hero.bubbleT == 0; i++ {
		g.idle(1)
	}
	g.wait(30)
	shot("cloud")
	begin("mole", "land", "garden", 60, 50, 2, 900, Sunny)
	g.wait(260)
	shot("mole")
	begin("ufo", "land", "pasture", 0, 40, 1, 1330, Sunny)
	strip("ufo", 34)
	begin("ufo", "land", "pasture", 0, 40, 1, 1330, Sunny)
	g.wait(420)
	shot("ufo")
	begin("vending", "land", "home", 60, 60, 2, 1390, Sunny)
	g.wait(20)
	for _, t := range w.land.Things {
		if t.Use == "vending" {
			x, y := w.land.Near(t.X, t.Y+16, 14)
			w.goTo("land", x, y, Away)
		}
	}
	g.wait(40)
	shot("vending")
	begin("whale", "lake", "in", 40, 0, 1, 1090, Sunny)
	g.wait(330)
	shot("whale")
	begin("bow", "land", "farm", 0, 40, 0, 900, Sunny)
	w.air.Bow, w.airTo.Bow = 230, 230
	g.wait(130)
	shot("bow")
	begin("fuse", "home", "in", 60, 0, 2, 1200, Storm)
	g.wait(130)
	shot("fuse")
	begin("radio", "home", "in", 60, 0, 3, 1260, Snow)
	g.wait(60)
	shot("radio")
	begin("bubbles", "land", "plaza", 0, 60, 0, 640, Sunny)
	g.wait(240)
	shot("bubbles")
	return
}
