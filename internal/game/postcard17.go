package game

// Pictures of the repair shop.

// begun is a board on which the robot has already done a part, in percent.
func (m *wiring) begun(mode, no, share int) {
	m.open(mode, no)
	for range 9000 {
		if m.q.wrong()*100 <= m.par*(100-share) || m.over > 0 {
			break
		}
		m.step(m.think())
	}
	m.g.press(KDown)
	m.g.wait(50)
}

func (g *Game) wirePictures(shot func(string)) (l []Postcard) {
	w := g.W
	g.quitGame(gameByID("bugs"))
	g.wait(80)
	w.atMachine("circuit")
	for i := range 27 {
		w.Flags["wire:"+num(i)] = 1 + i*7%3
	}
	w.Best["circuit"] = 27
	w.Flags["medal:circuit"] = 1
	w.playGame("circuit")
	l = append(l, g.strip("840_wire_in", 5))
	m := g.Top().(*front).m.(*wiring)
	g.wait(400)
	shot("841_wire_front")
	m.Choose("list")
	g.wait(20)
	shot("842_wire_list")
	g.press(KB)
	g.Pop()
	m.open(wireJobs, 0)
	m.intro()
	g.wait(60)
	shot("843_wire_first")
	for i, q := range [][2]int{{8, 60}, {16, 70}, {25, 80}, {29, 60}, {33, 70}, {38, 80}, {45, 70}, {49, 80}, {52, 70}, {57, 80}, {59, 90}} {
		m.begun(wireJobs, q[0], q[1])
		shot(num(844+i) + "_wire_job" + num(q[0]))
	}
	m.begun(wireOn, 20, 85)
	shot("855_wire_large")
	m.open(wireJobs, 24)
	m.bot = true
	for range 9000 {
		if m.q.wrong() < 2 {
			break
		}
		m.step(m.think())
	}
	l = append(l, g.strip("856_wire_solved", 7))
	g.wait(60)
	shot("857_wire_done")
	m.begun(wireJobs, 36, 60)
	for i := range m.q.c {
		if p := &m.q.c[i]; p.turns() && p.right() && i/m.q.W > 1 {
			m.paw, m.pawAt = 1, i
			break
		}
	}
	l = append(l, g.strip("858_wire_paw", 6))
	m.begun(wireJobs, 41, 30)
	m.news, m.newsT = []int{wpAnd}, 0
	g.press(KTool)
	g.wait(30)
	shot("859_wire_hint")
	english = true
	m.begun(wireJobs, 46, 70)
	m.news, m.newsT = []int{wpXor}, 0
	g.wait(30)
	shot("860_wire_english")
	english = false
	m.begun(wireJobs, 51, 60)
	l = append(l, g.strip("861_wire_beat", 6))
	m.solvedNow, m.earned = 4, 73
	m.finish()
	g.wait(120)
	shot("862_wire_card")
	return
}
