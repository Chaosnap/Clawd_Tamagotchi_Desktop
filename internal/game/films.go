package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Film is a row of pictures for the read-me: what a single picture cannot show.
type Film struct {
	Name string
	Wait int // hundredths of a second from one to the next
	Pics []*px.Canvas
}

const filmTicks = 4 // from one picture to the next

// roll lets the game go on and keeps every fourth picture.
func (f *Film) roll(g *Game, ticks int, keys ...Btn) {
	for range ticks / filmTicks {
		g.toasts = nil
		g.hold(filmTicks, keys...)
		f.Pics = append(f.Pics, g.snap("").Pic)
	}
}

// Films takes them all.
func Films() []Film { return []Film{doorFilm(), fishFilm(), dayFilm()} }

// doorFilm: home in the evening, from above; in through the door, once around, and out again.
func doorFilm() Film {
	f := Film{Name: "door", Wait: 7}
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Set.Hud = hudNone
	w := stageWorld(g, 0, 6, 1130, Sunny) // no feast on that day
	q := w.land.Spots["home"]
	w.goTo("land", q[0], q[1]+40, Away)
	g.Swap(&play{})
	g.wait(60)
	g.toasts = nil
	f.roll(g, 8)
	for i := 0; i < 30 && g.tilt == nil; i++ {
		f.roll(g, filmTicks, KUp)
	}
	f.roll(g, 56)
	f.roll(g, 72, KRight)
	f.roll(g, 28)
	for i := 0; i < 60 && g.tilt == nil; i++ {
		f.roll(g, filmTicks, KLeft)
	}
	f.roll(g, 56)
	f.roll(g, 44, KDown)
	return f
}

// fishFilm: from the bank into the water, and something large that does not want to come out.
func fishFilm() Film {
	f := Film{Name: "fish", Wait: 7}
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 7, 4, 12, 5, 0, 0, time.UTC))
	w := stageWorld(g, 1, 3, 640, Sunny)
	w.Food, w.Rest, w.Fun, w.Level = 820, 640, 700, 9
	w.Tools["rod"] = 3
	w.add("bait", 12, 0)
	q := w.land.Spots["pier"]
	x, y := w.land.Near(q[0], q[1], 14)
	w.goTo("land", x, y, Right)
	g.Swap(&play{})
	g.wait(60)
	g.toasts = nil
	f.roll(g, 24)
	w.run(&w.hero.Actor, false, func(s *S) { w.holdRod(s, waterByID("lake")) })
	f.roll(g, 68)
	a := w.angling
	if a == nil {
		return f
	}
	f.roll(g, 44, KA)
	f.roll(g, 40)
	f.roll(g, 60, KDown)
	b := a.bring(fishByID("pike"), true)
	b.size, b.x, b.y, b.dir = 960, a.hx+44<<8, a.hy, -1
	a.who = b
	b.set(fmLook, 60)
	f.roll(g, 28)
	a.bitten(b)
	f.roll(g, 16)
	f.roll(g, 48, KA)
	a.dash(b)
	f.roll(g, 24, KA, KLeft)
	f.roll(g, 24, KA)
	a.run, a.rx, a.ry, a.jump, a.clean = 30, 0, -1, 1, true
	b.y, b.vx, b.vy = (a.c.Top+2)<<8, 50, -330
	f.roll(g, 44)
	a.jump, a.life = 0, 0
	a.to(stLand)
	b.vx, b.vy = b.x, (a.c.Top+4)<<8
	f.roll(g, 120)
	return f
}

// dayFilm: the plaza for a day and a night with a shower in the afternoon, twenty minutes from one picture to the next, and an hour at night.
func dayFilm() Film {
	f := Film{Name: "day", Wait: 9}
	g := Blank(time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC))
	w := stageWorld(g, 1, 4, 290, Sunny)
	at := w.land.Spots["plaza"]
	x, y := w.land.Near(at[0], at[1], 14)
	w.hero.put(w.land, x, y)
	w.here = w.land
	w.camX, w.camY = x, y-10
	run := func(n int) {
		for range n {
			w.T++
			w.hero.tick(w)
			w.sky()
			w.tickAir()
			w.tickDust()
		}
	}
	p := dayWeather{W: Rain, Rest: Sunny}
	p.fill(func(i, n int) int { return n / 2 })
	p.From, p.To, p.Power = 830-dawn, 1000-dawn, 220
	w.plan, w.next = p, p
	w.settleAir()
	run(160)
	does := []struct {
		from int
		set  string
	}{{0, "sleep"}, {330, "stretch"}, {420, "wave"}, {500, "read"}, {680, "eat"}, {780, "guitar"}, {830, ""}, {1010, "happy"}, {1080, "sketch"}, {1200, "dance"}, {1300, "sparkler"}, {1400, "stargaze"}}
	for i := 0; i < 1440; {
		step := 20
		if m := w.Clock.Min(); m >= 1380 || m < 280 {
			step = 60
		}
		i += step
		w.Clock.Civ += int64(step)
		w.settleAir()
		set := ""
		for _, q := range does {
			if w.Clock.Min() >= q.from {
				set = q.set
			}
		}
		if w.hero.set != set { // nothing of what he did before hangs in the air
			w.hero.set = set
			run(90)
		}
		run(5)
		w.bolt = 999
		w.paint(g.C)
		f.Pics = append(f.Pics, g.snap("").Pic)
	}
	return f
}
