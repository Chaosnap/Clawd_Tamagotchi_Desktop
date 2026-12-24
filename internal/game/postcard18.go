package game

// Pictures of the particle tank.

// begin lets the robot do an experiment for some time.
func (m *tanking) begin(no, ticks int) {
	m.open(no)
	m.bot = true
	for range ticks {
		m.a.T++
		m.robot()
		m.tick()
		m.act()
	}
	m.g.press(KDown)
	m.g.wait(4)
}

func (g *Game) tankPictures(shot func(string)) (l []Postcard) {
	w := g.W
	g.quitGame(gameByID("circuit"))
	g.wait(80)
	w.atMachine("tank")
	for i := range 13 {
		w.Flags["trial:"+num(i)] = 1 + i*7%3
	}
	for i := range 21 {
		w.Flags["find:"+num(i*2+1)] = 3
	}
	w.Best["tank"] = 34
	w.Flags["medal:tank"] = 1
	w.playGame("tank")
	l = append(l, g.strip("870_tank_in", 5))
	m := g.Top().(*front).m.(*tanking)
	g.wait(200)
	shot("871_tank_front")
	m.Choose("list")
	g.wait(20)
	shot("872_tank_trials")
	g.press(KB)
	m.Choose("book")
	g.wait(20)
	shot("873_tank_book")
	g.press(KB)
	g.Pop()
	m.free()
	g.wait(20)
	shot("874_tank_empty")
	for i, k := range [4]int{1, 2, 3, 4} {
		m.scene(k)
		for range 500 {
			m.a.T++
			m.tick()
			m.act()
		}
		g.wait(4)
		m.news = nil
		shot(num(875+i) + "_tank_" + tankScenes[k].ID)
	}
	m.scene(1)
	m.dive()
	l = append(l, g.strip("879_tank_dive", 9, KRight))
	m.scene(3)
	for i, k := range [...]uint8{mtFire, mtWater, mtAcid, mtGlitch, mtFirework, mtMetal} { // a little of everything
		m.q.stroke(20+i*36, 20, 40+i*36, 24, 4, k, 1<<30)
	}
	g.wait(60)
	m.news, m.newsT = []int{int(noteStone) - 1}, 20
	g.wait(3)
	shot("880_tank_mixed")
	m.news = nil
	m.shelf = true
	g.In.any = 0
	g.press(KRight)
	g.wait(3)
	shot("881_tank_shelf")
	m.shelf = false
	for i, q := range [][2]int{{0, 260}, {1, 300}, {3, 500}, {5, 420}, {6, 160}, {9, 500}, {11, 400}, {14, 200}, {15, 260}, {17, 160}, {18, 700}, {20, 500}, {22, 500}, {24, 190}, {26, 330}, {27, 300}, {28, 60}, {29, 200}} {
		m.begin(q[0], q[1])
		shot(num(882+i) + "_tank_trial" + num(q[0]))
	}
	m.begin(0, 10)
	for range 3000 {
		if m.over > 0 {
			break
		}
		m.a.T++
		m.robot()
		m.tick()
		m.act()
	}
	l = append(l, g.strip("900_tank_worked", 7))
	g.wait(80)
	shot("901_tank_next")
	m.begin(21, 900)
	english = true
	g.wait(2)
	shot("902_tank_english")
	english = false
	m.scene(1)
	for range 300 {
		m.tick()
	}
	m.hang()
	g.wait(30)
	shot("903_tank_framed")
	m.solved, m.found, m.earned = 3, 7, 96
	m.finish()
	g.wait(130)
	shot("904_tank_card")
	return
}
