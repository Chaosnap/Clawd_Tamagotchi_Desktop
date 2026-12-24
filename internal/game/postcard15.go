package game

// Pictures of Crab Runner.

// goTo puts him somewhere on the way.
func (m *running) goTo(part, in int) {
	if _, ok := m.g.Top().(*verdict); ok {
		m.g.Pop()
	}
	m.still, m.ox, m.oy = false, 0, 0
	m.b = sprinter{x: (part*runPart + in) << 8, ground: true}
	m.things, m.gaps, m.plats, m.words, m.gull = nil, nil, nil, nil, nil
	m.start, m.chase, m.near, m.slow, m.safe, m.lift, m.over = 0, 0, 0, 0, 0, 0, 0
	m.at = 74 << 8
	m.next = m.b.x>>8 + 180
	m.gullAt = max(m.metres()/1000*1000+1060, 1060)
	m.dry = m.metres()
}

// atMachine puts him before the machine of a game.
func (w *World) atMachine(id string) {
	for _, t := range w.places["arcade"].Things {
		if t.Use == "arcade" && arcadeGame(t) == id {
			w.goTo("arcade", t.X, t.Y+3, Away)
			w.hero.stop()
			w.g.wait(30)
			return
		}
	}
}

func (g *Game) runnerCards(shot func(string)) (l []Postcard) {
	w := g.W
	w.atMachine("runner")
	w.Best["runner"] = 640
	w.Flags["medal:runner"] = 1
	w.Coins = 700
	w.playGame("runner")
	l = append(l, g.strip("780_run_in", 5))
	f := g.Top().(*front)
	m := f.m.(*running)
	g.wait(200)
	shot("781_run_front")
	m.Choose("shelf")
	g.wait(20)
	shot("782_run_shelf")
	g.press(KB)
	g.Pop()
	m.begin(11, false)
	m.bot = true
	g.wait(75)
	shot("783_run_start")
	for i, q := range [12]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} {
		m.goTo(q, 1200+i*170)
		g.wait(170 + i*9)
		shot(num(784+i) + "_run_" + [4]string{"beach", "forest", "city", "stars"}[i&3] + [3]string{"", "_night", "_evening"}[i/4])
	}
	m.goTo(0, runPart-330)
	m.gullAt = 1 << 30
	l = append(l, g.strip("796_run_passage", 11))
	m.goTo(1, 2000)
	g.wait(60)
	m.help("coffee")
	g.wait(40)
	shot("797_run_dash")
	m.goTo(2, 1500)
	m.dash = 0
	m.word = 31
	m.things = append(m.things, &runThing{kind: '?', x: m.b.x>>8 + 40, h: 10, w: 16, ht: 16, name: "l_C", part: 2})
	g.wait(90)
	shot("798_run_gold")
	m.gold, m.word = 0, 5
	m.goTo(2, 600)
	m.gullAt = m.metres() + 30
	l = append(l, g.strip("799_run_gull", 34))
	m.goTo(3, 900)
	m.shields = 2
	g.wait(60)
	shot("800_run_bubble")
	m.shields, m.tiny = 0, 400
	m.goTo(4, 900)
	g.wait(80)
	shot("801_run_tiny")
	m.goTo(5, 900)
	m.tiny = 0
	m.bump()
	g.wait(90)
	shot("802_run_chase")
	m.safe = 0
	m.bump()
	l = append(l, g.strip("803_run_caught", 6))
	g.wait(140)
	shot("804_run_card")
	return
}
