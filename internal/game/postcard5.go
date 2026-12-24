package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// hold lets n ticks go by with keys held down.
func (g *Game) hold(n int, keys ...Btn) {
	bits := uint32(0)
	for _, k := range keys {
		bits |= 1 << k
	}
	for i := range n {
		in := &Input{Now: g.In.Now, MX: -1, MY: -1, Held: bits}
		if i == 0 {
			in.Hit = bits
		}
		g.Tick(in)
	}
}

// hover lets n ticks go by with the mouse at a point.
func (g *Game) hover(n, x, y int) {
	for range n {
		g.Tick(&Input{Now: g.In.Now, MX: x, MY: y, MIn: true})
	}
}

// film puts 24 moments side by side: what is round him, every few ticks.
func (g *Game) film(name string, every int, step func()) Postcard {
	const wd, ht = W / 6, H / 4
	o := px.NewCanvas(W, H)
	for i := range 24 {
		for range every {
			step()
		}
		w, v := g.W, g.view
		hx, hy := w.hero.Px()
		if p := w.hero.pin; p != nil {
			hx, hy = p[0], p[1]+4
		}
		x0, y0 := clamp(v.SX(hx)*2-wd/2, 0, W-wd), clamp(v.SY(hy)*2-ht+18, 0, H-ht)
		for y := range ht - 2 {
			copy(o.P[(i/6*ht+y)*W+i%6*wd:][:wd-2], g.C.P[(y0+y)*W+x0:][:wd-2])
		}
	}
	return Postcard{name, o}
}

// MoveCards takes pictures of how he goes, climbs, freezes and swings, and of the instruments.
func MoveCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 12, 5, 0, 0, time.UTC))
	world := func(s Season, min int, q Weather, place, spot string, dx, dy int) *World {
		w := stageWorld(g, s, 3, min, q)
		w.Food, w.Rest, w.Fun, w.Coins, w.Level = 820, 430, 650, 1280, 12
		p := w.places[place]
		at := p.Spots[spot]
		x, y := p.Near(at[0]+dx, at[1]+dy, 14)
		w.goTo(place, x, y, Front)
		w.camAt = nil
		for id, f := range w.Friends {
			f.Met = id != "null"
		}
		g.Swap(&play{})
		g.wait(150)
		g.toasts = nil
		return w
	}
	keys := func(k ...Btn) func() { return func() { g.hold(1, k...) } }
	world(1, 720, Sunny, "land", "plaza", -60, 26)
	g.hold(8, KRight)
	l = append(l, g.film("300_walk_right", 3, keys(KRight)))
	g.hold(8, KLeft, KRun)
	l = append(l, g.film("301_run_left", 2, keys(KLeft, KRun)))
	g.hold(8, KDown)
	l = append(l, g.film("302_walk_front", 3, keys(KDown)))
	g.hold(8, KUp)
	l = append(l, g.film("303_walk_back", 3, keys(KUp)))
	world(1, 720, Rain, "land", "plaza", 60, 26)
	g.hold(8, KLeft)
	l = append(l, g.film("304_walk_umbrella", 3, keys(KLeft)))
	w := world(1, 720, Sunny, "home", "in", 0, 0)
	w.goTo("home", 220, 218, Away)
	g.wait(4)
	l = append(l, g.film("305_climb", 5, keys(KUp)))
	w = world(3, 720, Snow, "land", "home", 0, 24)
	w.run(&w.hero.Actor, true, func(s *S) { s.Loop("cold", 9999) })
	l = append(l, g.film("306_cold", 5, func() { g.wait(1) }))
	for i, min := range []int{560, 1110} {
		w = world(Season(i), min, Sunny, "land", "home", 0, 24)
		w.run(&w.hero.Actor, true, func(s *S) { swinging(s, w.land.Swings[0]) })
		g.wait(500)
		if i == 0 {
			l = append(l, g.film("307_swing", 7, func() { g.wait(1) }))
		}
		g.wait(20)
		l = append(l, g.snap([]string{"308_swing_morning", "309_swing_evening"}[i]))
	}

	world(1, 725, Sunny, "land", "plaza", 0, 20)
	l = append(l, g.snap("310_hud_noon"))
	g.hover(20, hudM+110, hudM+40)
	l = append(l, g.snap("311_hud_need"))
	g.hover(20, W-60, 100)
	l = append(l, g.snap("312_hud_map"))
	g.hover(20, beltX+3*beltStep+10, H-20)
	l = append(l, g.snap("313_hud_belt"))
	w = world(2, 1290, Rain, "land", "plaza", 0, 20)
	w.Food = 120
	g.wait(10)
	l = append(l, g.snap("314_hud_rain_night"))
	world(3, 1000, Snow, "home", "in", 60, 0)
	l = append(l, g.snap("315_hud_home"))
	world(2, 1100, Cloudy, "lake", "in", 90, 0)
	g.hover(20, 40, 40)
	l = append(l, g.snap("316_hud_lake"))
	world(0, 480, Fog, "land", "owl", 0, 20)
	l = append(l, g.snap("317_hud_fog"))
	world(1, 1000, Storm, "shop", "in", 40, 0)
	l = append(l, g.snap("318_hud_shop"))
	world(1, 1400, Sunny, "land", "beach", 0, 0)
	g.hover(20, W-60, 40)
	l = append(l, g.snap("319_hud_sky"))
	return
}
