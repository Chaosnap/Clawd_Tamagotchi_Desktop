package game

import (
	"slices"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Film is a row of pictures for the read-me: what a single picture cannot show.
type Film struct {
	Name  string
	Wait  int  // hundredths of a second from one to the next
	Twice bool // every pixel twice as large, for the head of a page
	Pics  []*px.Canvas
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

// Films takes those that are named, or all of them.
func Films(only ...string) (l []Film) {
	for _, f := range []struct {
		name string
		take func() Film
	}{{"title", func() Film { return titleFilm(false) }}, {"title_en", func() Film { return titleFilm(true) }}, {"door", doorFilm}, {"fish", fishFilm}, {"day", dayFilm}} {
		if len(only) == 0 || slices.Contains(only, f.name) {
			l = append(l, f.take())
		}
	}
	return
}

// seamless lets the last n pictures pass slowly into the first n, which are taken away: after the end it goes on as if nothing were.
func (f *Film) seamless(n int) {
	long := len(f.Pics) - n
	for i := range n {
		a, b := f.Pics[long+i], f.Pics[i]
		for k := range a.P {
			a.P[k] = px.Mix(a.P[k], b.P[k], (i+1)*256/(n+1))
		}
	}
	f.Pics = f.Pics[n:]
}

// roundTicks is how long the film of the title takes: all that has a rhythm there, the fire, the guitar and those who breathe, is at its end
// where it was at its beginning.
const roundTicks = 672

// filmCue: from a tick of the round on somebody has another look, and something flies up from him.
type filmCue struct {
	at        int
	look, fly string
}

// follows lets somebody do the same in every round.
func (m *mime) follows(from int, l ...filmCue) {
	m.does(func(s *S) {
		for i := 0; ; i++ {
			c := l[i%len(l)]
			for s.Wait(1); (m.q.t-from)%roundTicks != c.at; {
				s.Wait(1)
			}
			if m.look = c.look; c.look == "laugh" {
				m.hop = 16
			}
			if c.fly != "" {
				m.q.fly(&m.Actor, c.fly)
			}
		}
	})
}

// titleFilm: the camp fire of the title, without a beginning and without an end. He plays, the frog sings along, the otter drinks its tea;
// a star falls, he points at it and plays on.
func titleFilm(abroad bool) Film {
	defer func(a, b bool, v string) { Abroad, Version = a, v; SetEnglish(b) }(Abroad, english, Version)
	Abroad, Version = abroad, "" // it will be looked at for longer than a version lasts
	SetEnglish(abroad)
	f := Film{Name: "title", Wait: 7, Twice: true}
	if abroad {
		f.Name = "title_en"
	}
	files, night := memStore{}, time.Date(2026, 4, 12, 21, 40, 0, 0, time.UTC)
	g := New(files, noSpeaker{}, night)
	w := richWorld(g, pick("Clawd", "小克"), 0, 3, 640)
	w.Wear = LookOf("beanie").Outfit
	w.save(g, 1)
	w.leave()
	g.Set.Told, g.Set.English, g.Set.Last, g.Set.Stage = true, abroad, 1, 1
	g.SaveSettings()
	g = New(files, noSpeaker{}, night)
	g.wait(260) // the fire burns, the word and the menu are there
	t := g.stack[0].(*title)
	q := t.q
	from, otto, fern, hoot, kernel, moss := q.t, q.cast[1], q.cast[2], q.cast[3], q.cast[4], q.cast[5]
	till := func(s *S, at int) {
		for s.Wait(1); (q.t-from)%roundTicks != at; {
			s.Wait(1)
		}
	}
	q.hero.does(func(s *S) {
		for s.Look(Front); ; {
			s.Set("guitar")
			till(s, 352)
			q.star = [3]int{starTicks, 405, 4}
			till(s, 364)
			s.Do("pointup")
			till(s, 436)
		}
	})
	for _, m := range q.cast {
		if m.beat > 0 {
			m.beat = roundTicks / 4
		}
	}
	otto.follows(from, filmCue{at: 30, look: "mug"}, filmCue{at: 190, look: "sip"}, filmCue{at: 244, look: "mug"}, filmCue{at: 330}, filmCue{at: 480, look: "laugh"}, filmCue{at: 566})
	hoot.follows(from, filmCue{at: 70, look: "left"}, filmCue{at: 190}, filmCue{at: 356, look: "right"}, filmCue{at: 460})
	kernel.follows(from, filmCue{at: 2, look: "in"}, filmCue{at: 80}, filmCue{at: 170, look: "in"}, filmCue{at: 248, fly: "zz"}, filmCue{at: 338, look: "in"}, filmCue{at: 416},
		filmCue{at: 506, look: "in"}, filmCue{at: 584}, filmCue{at: 620, look: "ear"}, filmCue{at: 627}, filmCue{at: 636, look: "ear"}, filmCue{at: 643})
	var sings []filmCue
	for i := range roundTicks / 48 {
		if i != 7 && i != 8 { // he does not play then
			sings = append(sings, filmCue{i*48 + 1, "sing", [3]string{"note", "", ""}[i%3]}, filmCue{at: i*48 + 29})
		}
	}
	fern.follows(from, sings...)
	at := moss.X
	moss.does(func(s *S) { // a little way there, and back
		for {
			k := (q.t - from) % roundTicks
			if moss.X, moss.Dir = at+int(320*swell(k, roundTicks)), Right; k > roundTicks/4 && k < roundTicks*3/4 {
				moss.Dir = Left
			}
			s.Wait(1)
		}
	})
	g.idle(roundTicks)
	t.word.t = 1400 // the eyes in the word look the same way at the beginning and at the end
	const soft = 8
	f.roll(g, roundTicks+soft*filmTicks)
	f.seamless(soft)
	return f
}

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
