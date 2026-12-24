package game

import "time"

// StoryCards takes pictures of the round door, of what lies behind it, of the parade at the end, and of fireworks.
func StoryCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	n := 550
	shot := func(name string) {
		l = append(l, g.snap(num(n)+"_"+name))
		n++
	}
	strip := func(name string, every int) {
		l = append(l, g.strip(num(n)+"_"+name, every))
		n++
	}
	w := stageWorld(g, 1, 3, 1290, Sunny)
	q := w.places["home"].Spots["round"]
	door := func() *Thing {
		for _, t := range w.here.Things {
			if t.Use == "round" {
				return t
			}
		}
		return nil
	}
	say := func(k int) { // so many sheets of a talk further
		for i := 0; i < 2500 && k > 0; i++ {
			g.idle(1)
			if t := w.talk; t != nil && t.up == 12 {
				t.shown = t.total
				if k--; k > 0 {
					g.press(KA)
				}
			}
		}
		g.wait(12)
	}
	w.goTo("home", q[0]-26, q[1], Right)
	g.Swap(&play{})
	w.fragment("fish")
	w.fragment("board")
	g.wait(240)
	g.toasts = nil
	g.wait(2)
	shot("door")
	w.fragment("mine")
	w.fragment("owl")
	g.wait(200)
	g.toasts = nil
	w.run(&w.hero.Actor, true, func(s *S) { roundDoor(s, door()) })
	say(1)
	g.press(KA)
	g.wait(280)
	shot("opens")
	for i := 0; i < 900 && w.Flags["round"] == 0 || w.talk == nil && i < 900; i++ {
		g.idle(1)
	}
	say(1)
	g.press(KA)
	for i := 0; i < 200 && g.tilt == nil; i++ {
		g.idle(1)
	}
	strip("tunnel", 5)
	g.wait(60)
	g.toasts = nil
	g.wait(2)
	shot("die")
	f := w.folkOf("oracle")
	x, y := w.hero.Px()
	w.goTo("die", 160, y, Right)
	f.put(w.here, 192, y)
	_ = x
	g.wait(20)
	w.run(&w.hero.Actor, true, func(s *S) { w.chat(s, f) })
	say(4)
	shot("oracle")
	g.press(KA)
	say(2)
	shot("question")
	g.press(KA)
	say(1)
	g.press(KA)
	g.wait(260)
	shot("hello")
	for i := 0; i < 5000; i++ {
		g.idle(1)
		if t := w.talk; t != nil && t.up == 12 {
			t.shown = t.total
			g.press(KA)
		}
		if _, ok := g.Top().(*credits); ok {
			break
		}
	}
	g.wait(110)
	shot("names")
	g.wait(330)
	shot("names2")
	g.wait(520)
	shot("names3")
	g.wait(560)
	shot("names4")
	g.wait(paradeLong - 1520 + 190)
	shot("thanks")
	g.wait(160)
	shot("thanks2")
	g.press(KMenu)
	g.wait(80)
	w.stopAll()
	g.Push(&lawSheet{})
	w.Flags["nature:tone"] = 1
	g.wait(30)
	shot("laws")
	for i, name := range []string{"amber", "print", "paper", "candy"} {
		w.Flags["nature:tone"] = i + 2
		g.wait(3)
		shot(name)
	}
	g.press(KMenu)
	w = stageWorld(g, 1, 3, 1330, Sunny)
	p := w.land.Spots["plaza"]
	w.goTo("land", p[0], p[1]+30, Front)
	w.folk = nil
	g.Swap(&play{})
	g.wait(20)
	hx, hy := w.hero.Px()
	for _, s := range [][2]string{{"", "ball"}, {"heart", "heart"}, {"crab", "crab"}, {"text:小克", "name"}, {"willow", "willow"}, {"palm", "palm"}} {
		w.dust = nil
		w.burst(hx, hy-10, 48, 180, s[0], len(s[0])*3)
		g.wait(26)
		shot("rocket_" + s[1])
	}
	w.dust = nil
	w.skyLantern(hx-30, hy)
	w.skyLantern(hx+36, hy+8)
	g.wait(200)
	shot("lanterns")
	w.props, w.shows = nil, nil
	w.goTo("land", w.land.Spots["home"][0], w.land.Spots["home"][1], Front)
	w.Clock.Civ = w.Clock.Civ/1440*1440 + 620
	w.airMin = -1
	g.wait(60)
	w.intro()
	g.wait(210)
	shot("arrives_sea")
	strip("arrives_over", 24)
	strip("arrives", 40)
	return
}

// stopAll ends whatever he was doing.
func (w *World) stopAll() {
	w.hero.stop()
	w.talk, w.talkingTo, w.camTo = nil, nil, nil
}
