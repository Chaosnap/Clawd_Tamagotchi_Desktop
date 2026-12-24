package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// strip puts small copies of the screen side by side: n pictures, every so many ticks.
func (g *Game) strip(name string, every int, keys ...Btn) Postcard {
	const wd, ht = W / 4, H / 4
	o := px.NewCanvas(W, H)
	for i := range 16 {
		g.hold(every, keys...)
		q := shrink(g.C, 0, 0, W, H, wd-2, ht-2)
		for y := range q.H {
			copy(o.P[(i/4*ht+y)*W+i%4*wd:], q.P[y*q.W:(y+1)*q.W])
		}
	}
	return Postcard{name, o}
}

// WaterCards takes pictures of the waters that are cut open, and of fishing in them.
func WaterCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 7, 4, 12, 5, 0, 0, time.UTC))
	shot := func(name string) { l = append(l, g.snap(name)) }
	begin := func(id string, s Season, min int, q Weather, wait int) *angling {
		w := stageWorld(g, s, 3, min, q)
		w.Food, w.Rest, w.Fun, w.Coins, w.Level = 820, 640, 700, 1240, 9
		w.Tools["rod"] = 3
		w.add("bait", 12, 0)
		w.add("corn", 5, 0)
		w.add("shrimp", 4, 0)
		for i, f := range Fishes {
			if i%3 != 2 {
				w.Found[f.ID] = &Found{N: 2, Max: (f.Min + f.Max) / 2}
			}
		}
		g.Swap(&play{})
		g.wait(30)
		g.toasts = nil
		w.run(&w.hero.Actor, false, func(s *S) { w.holdRod(s, waterByID(id)) })
		g.wait(wait)
		return w.angling
	}
	dive := func(cast, down int) {
		g.hold(cast, KA)
		g.wait(36)
		g.hold(down, KDown)
	}
	for i, v := range []struct {
		id         string
		s          Season
		min        int
		q          Weather
		cast, down int
	}{{"lake", 1, 640, Sunny, 44, 70}, {"sea", 1, 1090, Cloudy, 60, 110}, {"river", 2, 900, Sunny, 30, 30}, {"lotus", 1, 560, Rain, 40, 26}, {"basin", 0, 1290, Sunny, 40, 20}, {"fall", 0, 730, Sunny, 44, 44},
		{"hot", 3, 1180, Snow, 36, 20}, {"ice", 3, 680, Sunny, 3, 60}, {"wafer", 0, 700, Sunny, 44, 60}, {"lake", 1, 1410, Sunny, 44, 70}, {"sea", 0, 760, Storm, 50, 90}} {
		if begin(v.id, v.s, v.min, v.q, 90) == nil {
			continue
		}
		shot(num(400+i*2) + "_" + v.id)
		dive(v.cast, v.down)
		shot(num(401+i*2) + "_" + v.id + "_deep")
	}
	// the camera turns
	if begin("lake", 1, 640, Sunny, 0) != nil {
		l = append(l, g.strip("424_tilt", 3))
	}
	w := stageWorld(g, 1, 3, 700, Sunny)
	w.goTo("seaside", 90, 78, Right)
	g.Swap(&play{})
	g.wait(30)
	w.run(&w.hero.Actor, false, func(s *S) { w.holdRod(s, waterByID("sea")) })
	l = append(l, g.strip("425_wave", 2))
	// a fish, from the first look to the card
	a := begin("lake", 1, 600, Sunny, 80)
	if a == nil {
		return
	}
	shot("426_ready")
	g.hold(40, KA)
	shot("427_charge")
	g.wait(16)
	shot("428_flies")
	g.wait(24)
	g.hold(40, KDown)
	meet := func(id string, size int) *swimmer {
		q := a.bring(fishByID(id), true)
		q.size = size
		q.known = a.w.Found[id] != nil
		q.x, q.y, q.dir = a.hx+20<<8, a.hy, -1
		a.who = q
		return q
	}
	q := meet("pike", 960)
	q.set(fmLook, 60)
	g.wait(16)
	shot("429_looks")
	a.bitten(q)
	g.wait(14)
	shot("430_bite")
	g.press(KA)
	g.hold(70, KA)
	a.dash(q)
	g.hold(14, KA, KLeft)
	shot("431_fight")
	a.tension = 900
	g.hold(12, KA)
	shot("432_strain")
	a.run, a.rx, a.ry, a.jump, a.clean = 30, 0, -1, 1, true
	q.y, q.vx, q.vy = (a.c.Top+2)<<8, 50, -330
	g.wait(20)
	shot("433_jump")
	a.jump, a.life = 0, 0
	a.to(stLand)
	q.vx, q.vy = q.x, (a.c.Top+4)<<8
	g.wait(16)
	shot("434_lands")
	g.wait(24)
	shot("435_card_new")
	g.wait(80)
	shot("436_card")
	g.press(KA)
	g.wait(10)
	g.hold(40, KA)
	g.wait(40)
	q = meet("legend_moss", 1700)
	q.y = (a.c.Top + a.c.Deep/2) << 8
	q.set(fmRoam, 400)
	a.who = nil
	g.wait(30)
	shot("437_legend")
	a.who = &swimmer{thing: "chest", x: a.hx, y: a.hy, dir: 1}
	a.to(stLand)
	a.who.vx, a.who.vy = a.hx, a.hy
	g.wait(90)
	shot("438_chest")
	// all of them as they swim, twice as large as their pixels
	for page := range 2 {
		o := px.NewCanvas(W, H)
		for y := range H {
			for x := range W {
				o.P[y*W+x] = px.Mix(px.RGB(60, 150, 176), px.RGB(28, 60, 110), y*256/H)
			}
		}
		for i, f := range Fishes[min(page*30, len(Fishes)):min(page*30+30, len(Fishes))] {
			cx, cy := i%6*106+53, i/6*72+30
			if f.Rare > 4 {
				cy += 2
			}
			p := picOfFish(f, grownTo(f, f.Max))
			for k := range 2 {
				q := p.f[k*2]
				n := 2 - b2i(f.Rare > 4 || q.W > 40)
				o.Draw(q, cx-26+k*52, cy, px.Opt{Map: p.m, W: q.W * n, H: q.H * n, Flip: k == 1})
			}
			px.Text10.Center(o, cx-53, cy+28, 106, f.Name.Zh, px.Wood[8])
		}
		l = append(l, Postcard{"44" + num(page) + "_fish", o})
	}
	return
}
