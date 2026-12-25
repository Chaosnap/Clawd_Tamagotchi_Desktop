package game

import "slices"

// The arcade, the night stall and the wardrobe.

// machine opens a small game without its front page, for a cut from one to the next.
func (d *show) machine(id string) machine {
	g := d.g
	for len(g.stack) > 1 {
		g.Pop()
	}
	g.wipe, g.dive, g.tilt = nil, nil, nil
	s := gameByID(id).New(g)
	g.Push(s)
	m := s.(machine)
	m.Demo()
	return m
}

// before stands him somewhere in front of a thing that can be used.
func (d *show) before(place, use, arg string, dx, dy, dir int) *Thing {
	w := d.g.W
	for _, t := range w.places[place].Things {
		if t.Use == use && (arg == "" || use == "arcade" && arcadeGame(t) == arg || t.Arg == arg) {
			w.goTo(place, t.X+dx, t.Y+dy, dir)
			return t
		}
	}
	d.Miss = append(d.Miss, d.parts[d.at].ID+": nothing to "+use+" in "+place)
	return nil
}

// showArcade: into one machine through its glass, and then from game to game.
func showArcade(d *show) {
	g := d.g
	var w *World
	var t *Thing
	d.cut(turnTilt, true, func() {
		w = d.world(1, 3, 1150, Sunny)
		w.Best["runner"], w.Flags["medal:runner"], w.Coins = 1240, 2, 400
		t = d.before("arcade", "arcade", "runner", -70, 14, Right)
	})
	if t == nil {
		return
	}
	d.does(func(s *S) {
		s.Do("lookup")
		s.Walk(t.X, t.Y+3)
		s.A.Dir = Away
	})
	d.wait(40)
	d.tell(T("Every machine in the arcade can be played.", "街机厅里的机器，每台都能玩。"))
	d.want(400, "he does not come to the machine", func() bool { return w.hero.script == nil })
	d.wait(20)
	w.playGame("runner")
	f, ok := g.Top().(*front)
	if !ok {
		d.Miss = append(d.Miss, "arcade: the runner does not open")
		return
	}
	d.until(120, func() bool { return g.dive == nil })
	d.wait(50)
	d.press("play", 40)
	d.arrow = false
	run := f.m.(*running)
	run.begin(11, false)
	run.bot = true
	run.goTo(0, runPart-620)
	run.gullAt = 1 << 30
	d.tell(T("Crab Runner. Sideways, of course.", "螃蟹快跑。当然是横着跑。"))
	d.wait(330)

	d.cut(turnPush, false, func() {
		m := d.machine("bugs").(*hunting)
		m.stage(8, -1, cardNet, cardNet, cardClaw, cardLamp, cardLamp, cardDuck, cardDuck, cardGC, cardTests, cardTrap, cardTrap)
		for range 150 {
			m.a.T++
			m.step(m.think())
			m.act()
		}
	})
	d.wait(20)
	d.tell(T("Bugs crawl out of the screens. He takes that personally.", "虫子从屏幕里爬出来，他一只一只抓。"))
	d.wait(230)
	d.hush() // the words go with the picture to which they belong

	var job *wiring
	d.cut(turnPage, false, func() {
		job = d.machine("circuit").(*wiring)
		job.open(wireJobs, 24)
		for range 9000 {
			if job.q.wrong() < 6 {
				break
			}
			job.step(job.think())
		}
		job.bot = true
	})
	d.wait(20)
	d.tell(T("60 broken things to repair, and a new one every day.", "接电路：60 件坏掉的东西等他修，每天再来一件。"))
	d.want(700, "the lamp stays dark", func() bool { return job.over > 0 })
	d.wait(110)
	d.hush()

	var tank *tanking
	d.cut(turnTea, false, func() {
		tank = d.machine("tank").(*tanking)
		tank.free()
		tank.scene(3)
		for range 460 {
			tank.a.T++
			tank.tick()
			tank.act()
		}
		tank.news = nil
		tank.choose(slices.Index(tankShelf[:], mtWater))
		tank.brush = 3
	})
	d.wait(20)
	d.mid = (tankX + tankW/2) * 2 // the shelf with the materials stays free
	d.tell(T("A tank with 45 materials. More than one of them explodes.", "粒子沙盒，45 种材料。会炸的不止一种。"))
	in := func(x, y int) (int, int) { return (tankX + x) * 2, (tankY + y) * 2 }
	at := func(x, y int) func() (int, int) { return func() (int, int) { return in(x, y) } }
	d.follow(50, at(70, 26))
	d.btn = 1
	d.follow(90, at(170, 30))
	d.follow(70, at(110, 22))
	d.btn = 0
	d.wait(110)
	d.hush()
	d.arrow, d.mid = false, W/2

	d.cut(turnPush, true, func() {
		m := d.machine("darts").(*darting)
		m.open(dartDuel, 1)
		m.phase, m.sayT = dpAim, 0
		m.bot = true
	})
	d.wait(20)
	d.tell(T("Darts against ten neighbours. Some of them are much too good.", "飞镖有十个对手，从不太会到太会。"))
	d.wait(250)
	d.hush()

	var claw *clawing
	d.cut(turnSweep, false, func() {
		claw = d.machine("claw").(*clawing)
		claw.open()
		claw.insert()
		claw.bot = true
		for range 60 * 20 {
			claw.step(claw.think())
			claw.act()
			if claw.st == cwDrop {
				break
			}
		}
	})
	d.wait(20)
	d.tell(T("24 soft toys to win. The claw is as weak as everywhere.", "24 个玩偶。爪子松得很真实。"))
	d.until(700, func() bool { return claw.st == cwPrize || claw.st == cwBack || claw.st == cwIdle })
	d.wait(130)
	d.hush()
}

// showStall: an evening behind the counter.
func showStall(d *show) {
	g := d.g
	var w *World
	var t *Thing
	d.cut(turnTilt, false, func() {
		w = d.world(1, 3, 1230, Sunny)
		w.Coins = 900
		w.setSky(1230, Sunny)
		for i, q := range Dishes {
			if i%4 != 3 {
				w.Recipes[q.ID] = 1 + i%3
			}
		}
		for _, q := range itemOrder {
			if edible(q) && q.Kind != "dish" && q.Kind != "drink" {
				w.add(q.ID, 6, 3)
			}
		}
		t = d.before("land", "stall", "", 0, 8, Away)
	})
	if t == nil {
		return
	}
	d.wait(50)
	d.tell(T("In the evening he may keep the stall.", "晚上可以摆个夜宵摊。"))
	d.wait(70)
	w.playGame("stall")
	f, ok := g.Top().(*front)
	if !ok {
		d.Miss = append(d.Miss, "stall: it does not open")
		return
	}
	g.Pop()
	m := f.m.(*stalling)
	m.prepare()
	p := g.Top().(*stallPrep)
	p.suggest()
	if !p.begin() {
		d.Miss = append(d.Miss, "stall: nothing to sell")
		return
	}
	m.watch(60*60, func() bool { // the shop is full, and something will be golden in a moment
		n, soon := 0, false
		for _, q := range m.l {
			n += b2i(q.st == dsWait && q.got == nil && q.pat*2 > q.most)
		}
		for i := range m.fire {
			b := &m.fire[i]
			soon = soon || b.dish != nil && b.wide > 0 && b.c.Done-b.t > 60 && b.c.Done-b.t < 130
		}
		return m.load == nil && n > 1 && soon && m.guests > 2
	})
	m.bot = true
	coins := m.coins
	d.until(120, func() bool { return g.dive == nil })
	d.tell(T("Guests do not order a dish. They only say what they feel like.", "客人不报菜名，只说想吃什么样的。"))
	d.want(700, "nobody pays", func() bool { return m.coins > coins })
	d.wait(60)
	d.tell(T("They wait. But not for ever.", "他们会等，但不会一直等。"))
	d.wait(420)
	d.hush()
}

// showWardrobe: a hundred and ninety-six outfits, and what else he can be.
func showWardrobe(d *show) {
	g := d.g
	var w *World
	var p *computer
	d.cut(turnPage, false, func() {
		w = d.world(0, 4, 660, Sunny)
		for _, k := range Looks {
			w.Looks[k.ID] = true
		}
		for _, k := range skins {
			w.Flags["skin:"+k.ID] = 1
		}
		x, y, dir := w.house("bedroom")
		w.goTo("home", x, y, dir)
		p = newComputer(g, "wardrobe").(*computer)
		g.Push(p)
	})
	d.wait(60)
	at := func(id string) int { return slices.IndexFunc(Looks, func(k *Look) bool { return k.ID == id }) }
	for _, id := range []string{"farmer", "astronaut", "pirate", "wukong", "santa", "shark", "bubbletea", "robot"} { // without words: they would lie over the page
		row := at(id) / 7
		for n := 0; p.top["wear"] < row-1 && n < 40; n++ { // down to its row
			x, y, ok := d.widget("wear:"+num(p.top["wear"]*7+10), 128)
			if !ok {
				break
			}
			if !d.arrow || n == 0 {
				d.point(x, y, 16)
			}
			d.wheel = -1
			d.wait(2)
		}
		d.press("wear:"+num(at(id)), 22)
		d.wait(26)
	}
	d.wait(20)
	d.arrow = false

	d.cut(turnSweep, false, func() {
		for len(g.stack) > 1 {
			g.Pop()
		}
		w.Wear = LookOf("wukong").Outfit
		d.put("land", "plaza", 0, 58, Front)
		d.sky(700, Air{Cloud: 60, Wind: 60, Way: 1, Temp: 20})
	})
	for i, q := range [][2]string{{"wukong", "cheer"}, {"samurai", "wave"}, {"chef", "happy"}, {"diver", "wave"}, {"hanfu", "happy"}, {"rocker", "cheer"}, {"panda", "sit"}, {"dragon", "cheer"}} {
		w.Wear = LookOf(q[0]).Outfit
		w.puff()
		g.Sound("cloth")
		d.does(func(s *S) { s.Loop(q[1], 200) })
		d.wait(38)
		if i == 0 {
			d.tell(T("196 outfits. He can work the farm in every one of them.", "196 套衣服。每一套都能穿着去种地。"))
		}
	}
	w.Wear = Outfit{}
	d.tell(T("Or he turns into something else altogether.", "也可以干脆变成别的东西。"))
	for i, id := range []string{"teapot", "ghost", "ufo", "cat", "barrel"} {
		w.become(id, 600)
		d.does(func(s *S) {
			x, y := s.A.Px()
			s.Walk(x+[2]int{46, -46}[i&1], y)
		})
		d.wait(74)
	}
	w.unmorph()
	d.wait(40)
	d.hush()
}
