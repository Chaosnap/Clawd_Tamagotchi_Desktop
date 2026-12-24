package game

import "time"

// GameCards takes pictures of the games.
func GameCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	shot := func(name string) {
		g.toasts = nil
		l = append(l, g.snap(name))
	}
	l = append(l, g.mineCards(shot)...)
	g.wait(80)
	l = append(l, g.runnerCards(shot)...)
	l = append(l, g.huntPictures(shot)...)
	l = append(l, g.wirePictures(shot)...)
	l = append(l, g.tankPictures(shot)...)
	l = append(l, g.dartPictures(shot)...)
	l = append(l, g.clawPictures(shot)...)
	l = append(l, g.stallPictures(shot)...)
	l = append(l, g.easelPictures(shot)...)
	return
}

// dropAt puts him somewhere on a level where there is something to see.
func (m *mining) dropAt(l int) {
	top := levelTop(l)
	m.x, m.y = 15*mT<<8, (top+4)*mT<<8
	best := 0
	for _, t := range m.things {
		n := map[string]int{"chest": 5, "crystal": 4, "cart": 3, "shop": 2, "shroom": 1}[t.Use]
		if y := t.Y/mT - 1; !t.Hangs && n > best && y >= top && y < top+mLevelH-1 {
			best = n
			m.x, m.y = (t.X+20)<<8, t.Y<<8
		}
	}
	for y := m.y>>8/mT - 1; y >= m.y>>8/mT-2; y-- {
		m.carve(m.x>>8/mT, y)
	}
	m.vx, m.vy, m.peak, m.guard = 0, 0, m.y>>8, nil
	m.where()
	m.camera(true)
}

func (g *Game) mineCards(shot func(name string)) (l []Postcard) {
	w := stageWorld(g, 0, 3, 720, Sunny)
	w.Food, w.Rest, w.Fun, w.Coins, w.Level = 820, 640, 700, 1240, 9
	w.Tools["pick"], w.Tools["lamp"] = 2, 1
	w.Flags["mine:first"] = 1
	for _, t := range w.land.Things {
		if t.Use == "door" && t.Arg == "mine" {
			w.goTo("land", t.X+4, t.Y+12, Away)
		}
	}
	g.Swap(&play{})
	g.wait(40)
	shot("720_mine_door")
	w.playGame("miner")
	l = append(l, g.strip("721_mine_in", 5))
	m := g.Top().(*mining)
	g.wait(20)
	shot("722_mine_hall")
	m.x = 196 << 8
	g.wait(40)
	shot("723_mine_mole")
	g.press(KA)
	g.wait(60)
	shot("724_mine_shop")
	g.Pop()
	m.open("board")
	g.wait(20)
	shot("725_mine_board")
	g.Pop()
	m.open("pause")
	g.wait(20)
	shot("726_mine_pause")
	g.Pop()
	m.open("help")
	g.wait(20)
	shot("727_mine_help")
	g.Pop()
	m.dropAt(1)
	m.bot = true
	g.wait(200)
	l = append(l, g.strip("728_mine_dig", 6))
	for i, lv := range []int{2, 4, 7, 9, 11, 13, 16, 18, 22, 28} {
		m.dropAt(lv)
		m.oil, m.hearts, m.safe = m.oilMost, 3, 0
		g.wait(30)
		shot(num(729+i*2) + "_mine_level" + num(lv))
		m.beltT = 100
		g.wait(150)
		shot(num(730+i*2) + "_mine_level" + num(lv) + "b")
	}
	for k := range 4 {
		m.bot = true
		lv := 5 + 5*k
		w.Flags["mine:guard"] = lv - 5
		m.guard, m.over, m.hearts = nil, 0, 3
		m.x, m.y = 11*mT<<8, (levelTop(lv)+8)*mT<<8
		m.level, m.ground = 0, true
		m.where()
		m.camera(true)
		g.wait(60)
		shot(num(750+k*4) + "_guard" + num(lv))
		for i := range 3 {
			m.hearts, m.over = 3, 0
			g.wait([4][3]int{{230, 120, 330}, {260, 60, 300}, {180, 60, 420}, {130, 40, 60}}[k][i])
			shot(num(751+k*4+i) + "_guard" + num(lv) + [3]string{"b", "c", "d"}[i])
		}
	}
	g.press(KUp) // or he believes that nobody is there, and rests
	m.guard, m.over, m.hearts, m.bot = nil, 0, 3, false
	w.Flags["mine:guard"] = 15
	m.x, m.y = mLiftX<<8, (mHall-1)*mT<<8
	m.pack = []Stack{{"copper", 6, 0}, {"amethyst", 2, 0}, {"iron", 4, 0}}
	m.where()
	m.camera(true)
	g.wait(20)
	m.open("lift")
	g.wait(20)
	shot("770_mine_lift")
	g.press(KB)
	g.wait(3)
	m.liftTo(10)
	l = append(l, g.strip("771_mine_ride", 7))
	g.wait(60)
	m.guard = nil
	m.moleTo(false)
	l = append(l, g.strip("774_mine_mole_home", 15))
	g.wait(100)
	m.deepest = 12
	w.Best["miner"] = 12
	m.goOut()
	g.wait(130)
	shot("772_mine_result")
	g.press(KB)
	l = append(l, g.strip("773_mine_out", 4))
	return
}
