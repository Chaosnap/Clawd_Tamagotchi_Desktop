package game

import (
	"cmp"
	"strings"
)

// showParts are the chapters, in this order. (A function: they and what they show know each other.)
func showParts() []part {
	return []part{
		{ID: "arrival", Name: T("Arrival", "开场"), Bare: true, Do: showArrival},
		{ID: "home", Name: T("Home", "家"), Do: showHome},
		{ID: "weather", Name: T("Light and weather", "光和天气"), Do: showWeather},
		{ID: "farm", Name: T("The farm", "种田"), Do: showFarm},
		{ID: "kitchen", Name: T("The kitchen", "厨房"), Do: showKitchen},
		{ID: "fishing", Name: T("Fishing", "钓鱼"), Do: showFishing},
		{ID: "mine", Name: T("The silicon mine", "硅矿深处"), Do: showMine},
		{ID: "arcade", Name: T("The arcade", "街机厅"), Tune: "arcade", Do: showArcade},
		{ID: "stall", Name: T("The night stall", "夜宵摊"), Tune: "stall", Do: showStall},
		{ID: "wardrobe", Name: T("The wardrobe", "衣柜"), Tune: "disco", Bare: true, Do: showWardrobe},
		{ID: "folk", Name: T("Neighbours and feasts", "邻居和节日"), Do: showFolk},
		{ID: "birthday", Name: T("A birthday", "生日"), Do: showBirthday},
		{ID: "pictures", Name: T("Pictures", "拍照和画画"), Do: showPictures},
		{ID: "alone", Name: T("While you are away", "你不在的时候"), Tune: "sideways", Do: showAlone},
		{ID: "night", Name: T("Good night", "晚安"), Tune: "credits", Bare: true, Do: showNight},
	}
}

// showArrival: a parcel comes over the sea, and somebody climbs out of it.
func showArrival(d *show) {
	w := d.world(0, 4, 610, Sunny)
	h := w.hero
	x, y := h.Px()
	x, y = w.land.Near(x+16, y+16, 16)
	q := w.places["seaside"].Spots["in"]
	w.goTo("seaside", q[0], q[1], Front)
	h.Unseen, w.cue = true, "voyage"
	w.camTo = &[2]int{w.here.W - 80, 0}
	at := 0
	d.does(func(s *S) {
		w.overTheSea(s)
		w.camTo = nil
		w.g.Tilt(true, func() {
			w.goTo("land", x, y, Front)
			w.camTo = &[2]int{x, y - 26}
			w.camX, w.camY = x, y-26
		})
		at, w.cue = 1, ""
		w.lands(s, x, y)
		at = 2
	})
	d.ahead(110, nil) // it is already on its way
	d.wait(60)
	d.tell(T("A parcel comes in over the sea. To: anybody.", "海上飘来一个包裹。收件人：随便。"))
	d.want(800, "the parcel does not land", func() bool { return at > 0 })
	d.wait(60)
	d.tell(T("On the lid: fragile, this side up, feed regularly.", "箱子上写着：易碎，此面朝上，定时喂食。"))
	d.want(1200, "nobody climbs out", func() bool { return !h.Unseen })
	d.wait(20)
	d.tell(T("This is Clawd. A crab, and quite a square one.", "这是小克。一只螃蟹，方方正正。"))
	d.want(700, "he does not look about", func() bool { return at > 1 })
	d.tell(T("From today on he lives here. That is the whole game.", "从今天起他住在这里。整个游戏就是这么回事。"))
	door := w.land.Spots["door:home"]
	d.act(400, func(s *S) {
		s.FaceTo(door[0], door[1])
		s.Do("happy")
		s.Walk(door[0], door[1])
	})
	d.read()
	d.does(func(s *S) { s.Enter("home") })
	d.want(60, "he does not go in", func() bool { return w.here.ID == "home" })
}

// showHome: six rooms in which most things can be used and everything can be moved.
func showHome(d *show) {
	g, w := d.g, d.g.W
	if !d.flow {
		w = d.world(0, 4, 610, Sunny)
		d.put("home", "in", 0, 0, Right)
	}
	home := w.places["home"]
	d.until(120, func() bool { return g.tilt == nil })
	sofa := home.lookFor("u_sofa_red")
	if sofa == nil {
		sofa = home.having("fire")[0]
	}
	d.does(func(s *S) { s.use(sofa) }) // the window is in the picture from here
	d.wait(30)
	d.tell(T("Six rooms. By day the light comes in through the windows.", "六个房间。白天的光从窗户进来。"))
	d.wait(110)
	d.lapse(610, 1290, 330, nil)
	d.tell(T("In the evening from the lamps and the fire.", "晚上靠灯，还有壁炉。"))
	d.wait(100)
	w.hero.stop()
	d.act(700, func(s *S) { s.Climb(&home.House.Ladders[0], true) })
	d.does(func(s *S) { s.use(home.having("piano")[0]) })
	d.tell(T("176 kinds of furniture, and most of them do something.", "176 种家具，大多都能用。"))
	d.want(400, "he does not play", func() bool { return w.playing > 0 })
	d.wait(330)
	d.hush()

	// everything can be moved
	for i, f := range furnitureOrder {
		if i%3 == 0 {
			w.Store[f.ID] = 1 + i%4/3
		}
	}
	w.Store["toilet"] = 1
	for i, s := range wallStyles {
		if i%2 == 0 {
			w.Flags["wall:"+s.ID] = 1
		}
	}
	var p *decor
	d.high = true
	d.cut(turnPlan, false, func() {
		w.hero.stop()
		w.light = &staged{640, w.air}
		p = newDecor(g, "living").(*decor)
		g.Push(p)
	})
	d.wait(70)
	room := p.cell(w)
	table := func() *Piece {
		for _, q := range p.pieces(w).Pieces {
			if q.ID == "table_small" {
				return q
			}
		}
		return nil
	}()
	if table == nil {
		d.Miss = append(d.Miss, "home: no table")
		return
	}
	d.tell(T("Everything can be moved. The radio comes along with its table.", "东西都能搬。收音机跟着桌子一起走。"))
	on := func(q *Piece) func() (int, int) {
		return func() (int, int) {
			x, y, bw, bh := boxOf(room, q)
			return g.view.SX(x+bw/2) * 2, g.view.SY(y+bh/2) * 2
		}
	}
	d.follow(50, on(table))
	d.follow(16, on(table))
	d.click()
	d.want(10, "the table stays", func() bool { return p.hold != nil })
	left := func() (int, int) { // the front row, before the sofa
		return g.view.SX(room.X+56-p.off[0]) * 2, g.view.SY(room.Floorline()+18-p.off[1]) * 2
	}
	d.follow(70, left)
	d.follow(14, left)
	d.click()
	d.want(10, "the table finds no place", func() bool { return p.hold == nil })
	d.wait(30)
	d.tap(KBag)
	d.until(40, func() bool { return p.up == drawerH })
	d.press("tab2", 40)
	n := 0
	for _, f := range furnitureOrder {
		if f.ID == "toilet" {
			break
		}
		n += b2i(w.Store[f.ID] > 0 && strings.Contains(" "+drawerTabs[2].Groups+" ", " "+f.Group+" "))
	}
	d.press("draw2:"+num(n), 40)
	d.want(10, "nothing comes out of the drawer", func() bool { return p.hold != nil })
	d.tell(T("A toilet in the living room? Nobody will stop you.", "马桶放客厅？没人拦着。"))
	spot := func() (int, int) {
		return g.view.SX(room.X+88) * 2, g.view.SY(room.Floorline()+6-p.off[1]) * 2
	}
	d.follow(60, spot)
	d.follow(14, spot)
	d.click()
	d.want(10, "it finds no place", func() bool { return p.hold == nil })
	d.wait(70)
	d.tap(KBag)
	d.until(40, func() bool { return p.up == drawerH })
	d.press("tab7", 40)
	d.tell(T("Wallpaper hangs as soon as one looks at it.", "墙纸看一眼就贴上了。"))
	for i := range 6 {
		d.onto("draw7:"+num(i), 24)
		d.wait(18)
	}
	d.click()
	d.wait(20)
	d.tap(KBag)
	d.read()
	d.wait(40)
}

// turnTo makes it another season at once.
func (w *World) turnTo(s Season) {
	w.Clock.Civ = int64((int(s)*7+2)*1440 + w.Clock.Min())
	w.setDay()
	w.settleAir()
	w.colours()
}

// showWeather: a day and a night, rain and thunder, four seasons, and the lights in the north.
func showWeather(d *show) {
	var w *World
	clear := Air{Cloud: 50, Wind: 50, Way: 1, Temp: 24}
	d.cut(turnTilt, true, func() {
		w = d.world(1, 4, 700, Sunny)
		d.put("land", "plaza", 0, 0, Front)
		d.sky(650, clear)
	})
	d.wait(60)
	d.tell(T("The shadows go with the sun, and at night the lamps come on.", "影子跟着太阳走，天黑了灯才亮。"))
	d.lapse(650, 1230, 360, nil)
	d.tell(T("By default it is as late here as on your computer. When it gets dark there, it gets dark here.", "默认跟着你电脑的时钟。你那边天黑，他这边也黑。"))
	d.lapse(1230, 650+1440, 540, nil)
	d.hush()

	d.cut(turnPush, false, func() {
		d.put("land", "home", 0, 24, Front)
		d.sky(1190, Air{Cloud: 256, Rain: 230, Storm: 60, Wind: 190, Way: 1, Wet: 256, Puddle: 200, Temp: 18})
	})
	d.wait(24)
	d.tell(T("It rains, it blows, it thunders. He has an umbrella.", "会下雨，会刮风，会打雷。他有伞。"))
	d.does(func(s *S) {
		x, y := s.A.Px()
		s.Walk(x+70, y+8)
		s.Look(Front)
	})
	for i, n := range []int{60, 90, 130} {
		d.wait(n)
		w.bolt, w.boltAt, w.thunder = 0, 60+i*70, 16+i*8
	}
	d.wait(70)
	d.hush()

	tree := func(s Season, a Air) {
		w.turnTo(s)
		d.put("land", "glade", 0, 4, Front)
		d.sky([4]int{640, 760, 960, 700}[s], a)
	}
	d.cut(turnSweep, false, func() { tree(0, Air{Cloud: 60, Wind: 120, Way: 1, Temp: 17}) })
	d.does(func(s *S) { s.Do("stretch"); s.Loop("happy", 90) })
	d.wait(76)
	d.tell(T("Four seasons, and this is the same tree in all of them.", "一年四季，树还是这一棵。"))
	d.wait(110)
	d.cut(turnSweep, false, func() { tree(1, Air{Cloud: 30, Wind: 50, Way: 1, Temp: 29}) })
	d.does(func(s *S) { s.Loop("read", 400) })
	d.wait(170)
	d.cut(turnSweep, false, func() { tree(2, Air{Cloud: 90, Wind: 220, Way: 1, Temp: 13}) })
	d.does(func(s *S) { s.Loop("kite", 400) })
	d.wait(180)
	d.cut(turnSweep, false, func() { tree(3, Air{Cloud: 200, Snow: 130, Wind: 40, Way: 1, White: 230, Temp: -4}) })
	d.does(func(s *S) { s.Loop("cold", 400) })
	d.wait(180)
	d.hush()

	d.cut(turnTilt, false, func() {
		d.put("peak", "in", 60, 0, Right)
		d.sky(1400, Air{Cloud: 20, Wind: 40, Way: 1, White: 180, Temp: -6, Aurora: 230})
	})
	d.does(func(s *S) {
		x, y := s.A.Px()
		s.Walk(x+60, y)
		s.A.Dir = Away
		s.Loop("backidle", 900)
	})
	d.wait(60)
	d.tell(T("On a winter's night, with some luck, there are northern lights.", "冬天夜里爬到山顶，运气好能看见极光。"))
	d.wait(200)
	d.hush()
}

// showFarm: from the bed to the harvest, and the animals.
func showFarm(d *show) {
	var w *World
	here, there := acres[1], acres[4] // in these two he digs beds
	d.cut(turnTilt, true, func() {
		w = d.world(0, 3, 500, Sunny)
		w.Fields = 4
		w.fillFlag("scarecrow")
		w.Wear = LookOf("farmer").Outfit
		w.Tools["can"], w.Tools["hoe"] = 3, 3
		for _, k := range []string{"cow", "cow", "sheep", "sheep", "goat", "pig", "chicken", "chicken", "chicken", "duck", "duck"} {
			w.newAnimal(k, 2)
		}
		for i, id := range []string{"wheat", "", "strawberry", "radish", "", "pea", "tulip", "cabbage", "potato", "tulip", "strawberry"} {
			a := acres[i]
			for n := range a.W * a.H {
				if id == "" && n%a.W < 3 && n/a.W < 2 {
					continue
				}
				p := w.dig("land", a.X+n%a.W, a.Y+n/a.W)
				p.Crop, p.Wet = cmp.Or(id, "carrot"), 900
				p.Age = p.need() * (2 + (n*7+i*5)%3) / 4
			}
		}
		x, y := w.bedPx(w.land, here.X, here.Y)
		w.goTo("land", x-20, y+2, Right)
		w.camAt = nil
	})
	var beds []*Plot
	d.wait(50)
	d.tell(T("Dig, sow, water.", "翻地，播种，浇水。"))
	d.act(700, func(s *S) {
		x, y := s.A.Px()
		wide := there.At[0] - here.At[0]
		for i, a := range [2]acre{here, there} {
			s.Walk(x+i*wide, y)
			s.A.Dir = Right
			s.Do("hoe")
			for k := range 6 {
				beds = append(beds, w.dig("land", a.X+k%3, a.Y+k/3))
			}
		}
		for i := range 2 {
			s.Walk(x+wide-i*wide, y)
			s.A.Dir = Right
			s.Do("sow")
			for _, p := range beds[6-i*6 : 12-i*6] {
				p.Crop, p.Age = "cabbage", 0
			}
		}
		for i := range 2 {
			s.Walk(x+i*wide, y)
			s.A.Dir = Right
			s.Do("water")
			for _, p := range beds[i*6 : 6+i*6] {
				p.Wet = 1500
			}
		}
	})
	if len(beds) < 12 {
		d.Miss = append(d.Miss, "farm: the beds are not ready")
		return
	}
	d.tell(T("Then wait. Here we can hurry; a real bed takes some days.", "然后等。这里可以快进，真种下去要等几天。"))
	air := w.air
	air.Cloud, air.Rain = 60, 0
	d.does(func(s *S) { s.Loop("sit", 2000) })
	d.sky(500, air)
	d.lapse(500, 500+2*1440, 420, func(k int) {
		for i, p := range beds {
			p.Age = min(p.need(), p.need()*max(0, k-i%5*6)/216)
		}
	})
	for _, p := range beds {
		p.Age = p.need()
	}
	d.tell(T("30 crops. Their seeds can be crossed, and now and then one mutates.", "30 种庄稼。种子能杂交，偶尔还会变异。"))
	d.act(700, func(s *S) {
		for i := range 5 {
			p := beds[[5]int{3, 4, 5, 9, 10}[i]] // the lower row of the one, then of the other
			x, y := w.bedPx(w.land, p.X, p.Y)
			s.Walk(x-13, y+2)
			s.A.Dir = Right
			w.tend(s, p.X, p.Y)
		}
		s.Do("cheer")
	})
	d.hush()

	d.cut(turnPush, true, func() {
		d.put("land", "pasture", 0, 30, Right)
		w.light = nil
	})
	d.wait(40)
	d.tell(T("Cows, sheep, goats, pigs, chickens, ducks. They remember who strokes them.", "牛、羊、猪、鸡、鸭。谁摸过它们，它们都记得。"))
	for range 2 {
		var next *Pet
		far := 1 << 30
		hx, hy := w.hero.Px()
		for _, p := range w.pets {
			if x, y := p.Px(); p.Place == w.land && p.An.Pat != w.Clock.Day() && dist(x-hx, y-hy) < far {
				next, far = p, dist(x-hx, y-hy)
			}
		}
		if next == nil {
			break
		}
		d.act(420, func(s *S) {
			if s.WalkTo(&target{pet: next}) {
				w.care(s, next)
			}
		})
	}
	d.hush()
}
