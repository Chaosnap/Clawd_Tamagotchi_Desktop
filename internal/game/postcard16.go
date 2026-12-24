package game

// Pictures of Bug Hunt.

// stage begins a wave with some cards.
func (m *hunting) stage(wave, rule int, cards ...int) {
	switch m.g.Top().(type) {
	case *dealing, *verdict:
		m.g.Pop()
	}
	m.begin(uint64(wave)*13+5, rule)
	m.bot = true
	for _, k := range cards {
		m.take(k)
	}
	m.wave = wave - 1
	m.next()
}

// empty is a room in which nothing comes by itself.
func (m *hunting) empty() {
	m.begin(3, -1)
	m.queue = []huntSpawn{{1 << 30, 0, bugAnt, 0}}
	m.bugs = nil
}

// lay puts a bug somewhere; it is already out of its screen.
func (m *hunting) lay(k, x, y, n int) *crawler {
	at := len(m.bugs)
	b := m.spawn(k, 0, n)
	for i, q := range m.bugs[at:] {
		q.in, q.x, q.y = 0, (x+i*8)<<8, y<<8
	}
	return b
}

func (g *Game) huntPictures(shot func(string)) (l []Postcard) {
	w := g.W
	g.quitGame(gameByID("runner"))
	g.wait(80)
	w.atMachine("bugs")
	w.Best["bugs"] = 1500
	w.Flags["medal:bugs"] = 1
	for i := range huntKinds {
		w.Flags["hunt:met:"+huntKinds[i].ID] = 1
		if i%3 != 2 || i == bugLeak {
			w.Flags["hunt:"+huntKinds[i].ID] = 90 / (i + 2)
		}
	}
	w.playGame("bugs")
	l = append(l, g.strip("810_hunt_in", 5))
	m := g.Top().(*front).m.(*hunting)
	g.wait(260)
	shot("811_hunt_front")
	m.Choose("book")
	g.wait(20)
	shot("812_hunt_book")
	g.press(KB)
	m.Choose("shelf")
	g.wait(20)
	shot("813_hunt_shelf")
	g.press(KB)
	g.Pop()
	m.stage(1, -1)
	g.wait(190)
	shot("814_hunt_first")
	w.Flags["hunt:met:beetle"] = 0
	m.stage(2, -1, cardNet)
	m.queue = append([]huntSpawn{{90, 1, bugBeetle, 0}}, m.queue...)
	g.wait(150)
	shot("815_hunt_news")
	m.stage(4, -1, cardTrap, cardLamp, cardGC)
	g.wait(380)
	shot("816_hunt_four")
	m.stage(8, -1, cardNet, cardNet, cardClaw, cardLamp, cardLamp, cardDuck, cardDuck, cardGC, cardTests, cardTrap, cardTrap)
	g.wait(200)
	shot("817_hunt_shelf")
	g.wait(330)
	shot("818_hunt_eight")
	m.stage(12, -1, cardLog, cardFuse, cardFuse, cardClaw, cardCoffee, cardTests)
	g.wait(560)
	shot("819_hunt_twelve")
	m.stage(9, 1, cardLamp, cardCoffee)
	g.wait(420)
	shot("820_hunt_dark")
	m.empty()
	m.newsT = 0
	for i := range 9 {
		m.lay([3]int{bugAnt, bugFork, bugBeetle}[i%3], 160+i%5*13-28, 128+i*29%40, 0)
	}
	m.x, m.y = 160<<8, 146<<8
	m.netT, m.netN, m.netDir = 19, 19, 0
	l = append(l, g.strip("821_hunt_net", 1))
	m.empty()
	m.lay(bugBeetle, 176, 150, 0)
	m.lay(bugAnt, 150, 160, 0)
	m.bot = true
	l = append(l, g.strip("822_hunt_slap", 2))
	m.empty()
	m.lay(bugHeisen, 200, 146, 0)
	m.lay(bugHeisen, 130, 150, 0)
	m.lay(bugNull, 100, 130, 0).seen = 200
	m.lay(bugGold, 220, 80, 0)
	m.x, m.y, m.dir = 160<<8, 148<<8, 0
	g.wait(24)
	shot("823_hunt_shy")
	m.stage(5, -1, cardClaw, cardNet)
	g.wait(300)
	shot("824_hunt_queen")
	l = append(l, g.strip("825_hunt_queen", 26))
	m.stage(10, -1, cardClaw, cardClaw, cardNet, cardCoffee)
	g.wait(330)
	shot("826_hunt_ghost")
	l = append(l, g.strip("827_hunt_ghost", 26))
	m.stage(15, -1, cardClaw, cardClaw, cardClaw, cardCoffee, cardTests, cardTests)
	g.wait(420)
	shot("828_hunt_loop")
	m.stage(3, -1, cardNet, cardClaw)
	g.press(KDown)
	m.bot, m.phase, m.phaseT, m.queue, m.bugs = false, 1, 95, nil, nil
	g.wait(60)
	shot("829_hunt_cards")
	l = append(l, g.strip("830_hunt_take", 2, KA))
	m.stage(7, -1, cardNet, cardClaw)
	m.score, m.seen, m.combo, m.hp = 2130, 2130, 14, 1
	g.wait(200)
	m.hp = 1
	m.nibble(&crawler{k: bugAnt})
	l = append(l, g.strip("831_hunt_over", 7))
	g.wait(110)
	shot("832_hunt_blue")
	for range 40 {
		if _, ok := g.Top().(*verdict); ok {
			break
		}
		g.wait(12)
	}
	g.wait(110)
	shot("833_hunt_card")
	return
}
