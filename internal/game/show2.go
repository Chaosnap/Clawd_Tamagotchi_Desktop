package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The kitchen, the water and the mine.

// showKitchen: fried rice, from the list of recipes to the last bite.
func showKitchen(d *show) {
	g := d.g
	var w *World
	var k *kitchen
	d.cut(turnSweep, false, func() {
		w = d.world(0, 4, 1090, Sunny)
		for i, q := range Dishes {
			if i%5 != 3 {
				w.Recipes[q.ID] = 1 + i%4
				w.Best["dish:"+q.ID] = 3 + i%4
			}
		}
		for _, i := range itemOrder {
			if edible(i) && i.Kind != "dish" && i.Kind != "drink" {
				w.add(i.ID, 6, 3)
			}
		}
		x, y, dir := w.house("kitchen")
		w.goTo("home", x, y, dir)
	})
	d.does(func(s *S) { s.Loop("hungry", 120); s.Do("happy") })
	d.wait(40)
	d.tell(T("82 dishes. The cutting and the heat are up to you.", "82 道菜。切菜、看火候，都得自己来。"))
	d.wait(60)
	d.hush()
	d.high = true // his board is below
	d.cut(turnPage, false, func() {
		w.hero.stop()
		k = newKitchen(g, nil).(*kitchen)
		g.Push(k)
	})
	d.wait(50)
	l, _ := w.known()
	at := -1
	for i, q := range l {
		if q.ID == "friedrice" {
			at = i
		}
	}
	d.press("dish:"+num(at), 50)
	d.wait(50)
	d.press("cook", 40)
	d.arrow = false
	if !d.want(20, "the fire is not lit", func() bool { return k.step == kCut }) {
		return
	}
	d.read()
	for k.step == kCut { // the knife comes down at the right moment, all but once
		for i := range k.marks {
			if m := &k.marks[i]; m.got == 0 && m.at == k.st+1-b2i(i == 5)*7 {
				d.hits = 1 << KA
			}
		}
		if k.st == 330 {
			d.tell(T("If you cut it crooked, he eats it all the same.", "切歪了他也吃，不挑。"))
		}
		d.wait(1)
	}
	for k.step == kHeat {
		d.keys = 0
		if k.heat+k.vel*abs(k.vel)/90 < k.zone {
			d.keys = 1 << KA
		}
		if k.flip > 0 && k.flip < 38 {
			d.hits = 1 << KUp
		}
		d.wait(1)
	}
	d.keys = 0
	for k.step == kSeason {
		if p := px.Sin(k.swing+(k.st+1)*3) >> 7; k.points[2] < 0 && k.st > 70 && abs(p) < 12 {
			d.hits = 1 << KA
		}
		d.wait(1)
	}
	d.wait(170)
	d.press("eat", 40)
	d.arrow = false
	d.want(30, "the plate stays where it is", func() bool { return g.Top() != Screen(k) })
	d.wait(190)
}

// house gives a spot on the floor of a room at home, a little to the left of its middle.
func (w *World) house(room string) (x, y, dir int) {
	h := w.places["home"].House
	for i, q := range homePlan {
		if q.ID == room {
			c := h.Cells[i]
			x, y = w.places["home"].Near(c.X+c.W/2-20, c.Floorline()+8, 14)
			return x, y, Right
		}
	}
	return 0, 0, Right
}

// showFishing: a large one from the lake, and what lives elsewhere.
func showFishing(d *show) {
	g := d.g
	var w *World
	d.cut(turnTea, false, func() {
		w = d.world(1, 3, 640, Sunny)
		w.Tools["rod"] = 3
		w.add("bait", 12, 0)
		for i, f := range Fishes {
			if i%3 != 2 && f.ID != "pike" {
				w.Found[f.ID] = &Found{N: 2, Max: (f.Min + f.Max) / 2}
			}
		}
		d.put("land", "pier", 0, 0, Right)
	})
	at := func(id string) *angling {
		d.does(func(s *S) { w.holdRod(s, waterByID(id)) })
		d.want(160, "he does not take the rod: "+id, func() bool { return w.angling != nil && g.tilt == nil })
		return w.angling
	}
	d.wait(60)
	a := at("lake")
	if a == nil {
		return
	}
	d.wait(16)
	d.tell(T("The camera goes down into the water with the line.", "镜头会跟着鱼线沉到水里。"))
	d.hold(44, KA)
	d.wait(40)
	d.hold(60, KDown)
	b := a.bring(fishByID("pike"), true)
	b.size, b.x, b.y, b.dir = 960, a.hx+44<<8, a.hy, -1
	a.who = b
	b.set(fmLook, 60)
	d.wait(34)
	a.bitten(b)
	d.wait(16)
	d.hold(50, KA)
	d.tell(T("9 waters, 51 kinds of fish. Some would rather stay.", "九片水域，51 种鱼。有的不太想上来。"))
	a.dash(b)
	d.hold(30, KA, KLeft)
	d.hold(34, KA)
	d.wait(10)
	d.hold(30, KA)
	a.run, a.rx, a.ry, a.jump, a.clean = 30, 0, -1, 1, true
	b.y, b.vx, b.vy = (a.c.Top+2)<<8, 50, -330
	d.wait(46)
	a.jump, a.life = 0, 0
	a.to(stLand)
	b.vx, b.vy = b.x, (a.c.Top+4)<<8
	d.wait(170)
	d.hush()

	// the same in other places: only the first moments
	for i, q := range []struct {
		water      string
		s          Season
		min        int
		a          Air
		cast, down int
	}{
		{"ice", 3, 690, Air{Cloud: 60, Wind: 20, White: 230, Temp: -6}, 3, 70},
		{"sea", 1, 1125, Air{Cloud: 90, Wind: 60, Temp: 22}, 60, 100},
		{"wafer", 0, 700, Air{Cloud: 40, Wind: 30, Temp: 17}, 44, 60},
	} {
		d.cut([]int{turnPush, turnSweep, turnPush}[i], i == 1, func() {
			w = d.world(q.s, 3, q.min, Sunny)
			w.Tools["rod"] = 3
			w.add("bait", 12, 0)
			w.add("shrimp", 4, 0)
			d.sky(q.min, q.a)
			d.does(func(s *S) { w.holdRod(s, waterByID(q.water)) })
			w.hero.tick(w) // he already stands there
			g.tilt = nil
		})
		if a = w.angling; a == nil {
			d.Miss = append(d.Miss, "fishing: no water: "+q.water)
			return
		}
		d.wait(30)
		d.hold(q.cast, KA)
		d.wait(30)
		d.hold(q.down, KDown)
		d.wait(60)
	}
}

// showMine: into the rock, deeper, and somebody who guards the way.
func showMine(d *show) {
	g := d.g
	var w *World
	d.cut(turnPush, true, func() {
		w = d.world(0, 3, 1000, Sunny)
		w.Tools["pick"], w.Tools["lamp"], w.Best["miner"] = 2, 3, 22
		w.Flags["mine:first"], w.Flags["mine:guard"] = 1, 5
		for _, t := range w.land.Things {
			if t.Use == "door" && t.Arg == "mine" {
				w.goTo("land", t.X+4, t.Y+22, Away)
			}
		}
	})
	d.does(func(s *S) {
		x, y := s.A.Px()
		s.Walk(x, y-9)
	})
	d.wait(56)
	w.playGame("miner")
	m, ok := g.Top().(*mining)
	if !ok {
		d.Miss = append(d.Miss, "mine: it does not open")
		return
	}
	d.until(120, func() bool { return g.dive == nil })
	m.bot = true
	d.tell(T("The mine has 40 levels. What lies in them is new every day.", "矿洞有 40 层，里面有什么，每天都不一样。"))
	d.wait(60)
	deeper := func(level int) {
		d.cut(turnRock, false, func() {
			m.dropAt(level)
			m.oil, m.hearts, m.safe, m.bot = m.oilMost, m.most, 0, true
		})
	}
	deeper(4)
	d.wait(300)
	deeper(18)
	d.tell(T("The deeper, the hotter. And the odder.", "越往下越热，也越怪。"))
	d.wait(260)
	d.cut(turnRock, false, func() {
		w.Flags["mine:guard"] = 5
		m.guard, m.over, m.hearts, m.oil = nil, 0, m.most, m.oilMost
		m.x, m.y = 11*mT<<8, (levelTop(10)+8)*mT<<8
		m.level, m.ground = 0, true
		m.where()
		m.camera(true)
	})
	d.wait(30)
	d.tell(T("On every fifth level somebody guards the way down.", "每五层有一个看门的。"))
	for range 560 {
		m.hearts = max(m.hearts, 2)
		d.wait(1)
	}
	d.hush()
}
