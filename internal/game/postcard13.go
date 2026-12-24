package game

import "time"

// feastWorld is a world on the day of a feast, a quarter of an hour after it has begun.
func feastWorld(g *Game, id string) *World {
	f := feastByID(id)
	w := newWorld("小克", [2]int{5, 4}, false, 42)
	w.Stay = true
	for _, r := range homePlan {
		w.fillFlag("room:" + r.ID)
	}
	from := int(civil(time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)) / 1440)
	w.Flags["since"] = from - 200
	day := from
	for ; day < from+420; day++ {
		w.Clock.Civ = int64(day)*1440 + 720
		if w.feastOf(w.Clock.Today()) == f {
			break
		}
	}
	g.enter(w, 0)
	for i, q := range w.folk {
		w.Friends[q.def.ID].Met = true
		w.Friends[q.def.ID].P = 20 + i
	}
	at := f.From + 15
	if id == "yearend" {
		at = 1320
	}
	now := time.Unix((int64(day)*1440+int64(at))*60, 0).UTC()
	g.In.Now = now
	w.Clock.Civ = civil(now)
	w.feastDay = -1
	w.setDay()
	q := Sunny
	if id == "snow" {
		q = Snow
	}
	w.plan = dayWeather{W: q, From: 0, To: 1440}
	w.plan.fill(func(i, n int) int { return n / 2 })
	w.settleAir()
	if id == "snow" || id == "xmaseve" || id == "christmas" {
		w.air.White, w.airTo.White = 230, 230
	}
	w.colours()
	w.eager = true
	w.chanceT = 1 << 30
	w.Flags["greeted"] = w.Clock.Today().Y
	return w
}

// FeastCards takes pictures of every feast: the plaza from above, from the side, and what is played there.
func FeastCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	n := 620
	shot := func(name string) {
		g.toasts = nil
		g.wait(1)
		l = append(l, g.snap(num(n)+"_"+name))
		n++
	}
	for _, f := range feasts {
		w := feastWorld(g, f.ID)
		at := w.land.Spots["stage"]
		w.goTo("land", at[0]+20, at[1]+6, Front)
		g.Swap(&play{})
		g.wait(40)
		shot("land_" + f.ID)
		w.goTo("fair", 150, w.places["fair"].Spot.Line+16, Right)
		g.wait(60)
		shot("fair_" + f.ID)
		w.auto = true
		w.run(&w.hero.Actor, true, w.joinFeast)
		for i := 0; i < 60*90 && w.board == nil; i++ { // until the play has begun
			g.idle(1)
			w.auto = true
		}
		g.idle(300)
		w.auto = true
		g.wait(60)
		shot("play_" + f.ID)
		w.stopAll()
	}
	// the birthday at home
	w := feastWorld(g, "birthday")
	now := g.In.Now.Add(9 * time.Hour)
	g.In.Now, w.Clock.Civ = now, civil(now)
	home := w.places["home"]
	in := home.Spots["in"]
	w.goTo("home", in[0], in[1], Right)
	g.Swap(&play{})
	w.auto = true
	for i := 0; i < 60*60 && w.dark; i++ {
		g.idle(1)
		w.auto = true
	}
	g.wait(50)
	shot("surprise")
	for i := 0; i < 60*90 && w.board == nil; i++ {
		g.idle(1)
		w.auto = true
	}
	g.wait(90)
	shot("candles")
	for i := 0; i < 60*90 && w.here.ID != "fair"; i++ {
		g.idle(1)
		w.auto = true
	}
	for i := 0; i < 60*20 && len(w.rockets) < 1; i++ {
		g.idle(1)
		w.auto = true
	}
	g.wait(330)
	shot("letters")
	w.stopAll()
	return
}
