package game

// Pictures of the darts and of the party with balloons.

// atBoard puts him before the board in the teahouse.
func (w *World) atBoard() {
	for _, t := range w.places["teahouse"].Things {
		if t.Use == "darts" {
			w.goTo("teahouse", t.X, t.Y+8, Away)
			w.hero.stop()
			w.g.wait(30)
			return
		}
	}
}

// watch lets the robot play for some time.
func (m *darting) watch(ticks int) {
	m.bot = true
	for range ticks {
		m.a.T++
		m.step(m.think())
		m.act()
	}
	m.g.press(KDown)
	m.g.wait(4)
}

func (g *Game) dartPictures(shot func(string)) (l []Postcard) {
	w := g.W
	for len(g.stack) > 1 {
		g.Pop()
	}
	w.atBoard()
	shot("905_darts_wall")
	for i, n := range []int{3, 2, 1, 2} {
		w.Flags["darts:"+dartFoes[i].Who] = n
	}
	w.Best["darts"], w.Best["balloons"], w.Flags["medal:darts"] = 85, 640, 1
	w.playGame("darts")
	l = append(l, g.strip("906_darts_in", 5))
	m := g.Top().(*front).m.(*darting)
	g.wait(200)
	shot("907_darts_front")
	m.Choose("list")
	g.wait(20)
	shot("908_darts_list")
	g.press(KB)
	m.Choose("shelf")
	g.wait(20)
	shot("909_darts_shelf")
	g.press(KB)
	g.Pop()
	m.open(dartDuel, 0)
	g.wait(60)
	shot("910_darts_hello")
	m.bot = true
	g.wait(90)
	l = append(l, g.strip("911_darts_throw", 7))
	for i, q := range [][2]int{{0, 700}, {1, 560}, {2, 900}, {3, 620}, {4, 420}, {5, 520}, {6, 470}, {7, 860}, {8, 500}, {9, 430}} {
		m.open(dartDuel, q[0])
		m.watch(q[1])
		shot(num(912+i) + "_darts_" + dartFoes[q[0]].Who)
	}
	m.open(dartDuel, 6) // the paw
	m.phase, m.sayT, m.left[0], m.bot = dpAim, 0, 180, true
	for _, x := range [2]int{0, 1200} {
		m.landed(dartFly{who: 0, x: x, y: -26 << 8})
	}
	m.loosed, m.paw = 2, 228
	m.bot = false
	l = append(l, g.strip("922_darts_paw", 8))
	m.open(dartDuel, 1) // three times twenty
	m.phase, m.sayT = dpAim, 0
	m.left, m.from = [2]int{181, 120}, [2]int{181, 120}
	for i := range 3 {
		m.landed(dartFly{who: 0, x: (i - 1) * 700, y: -26 << 8})
	}
	m.loosed = 3
	g.wait(16)
	shot("923_darts_180")
	m.landed(dartFly{who: 0, y: -26 << 8})
	m.left[0], m.phase = 0, dpAim
	m.over(true)
	g.wait(70)
	shot("924_darts_won")
	m.finish()
	g.wait(140)
	shot("925_darts_card")
	g.Pop()
	m.open(dartAlone, 0)
	g.wait(4)
	g.hold(24, KA)
	shot("926_darts_alone")
	m.open(dartParty, 0)
	m.watch(330)
	shot("927_balloons")
	l = append(l, g.strip("928_balloons_pop", 6))
	m.watch(500)
	shot("929_balloons_later")
	english = true
	m.open(dartDuel, 3)
	g.wait(40)
	shot("930_darts_english")
	english = false
	for len(g.stack) > 1 {
		g.Pop()
	}
	return
}
