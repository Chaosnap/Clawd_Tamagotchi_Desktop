package game

import "time"

// The neighbours, the feasts, a birthday, pictures, days alone, and the end.

// showFolk: two presents, and then once through the year to its last second.
func showFolk(d *show) {
	var w *World
	var f *Folk
	meet := func(kind int, s Season, min int, spot string, dx, dy int, id string) {
		d.cut(kind, false, func() {
			w = d.world(s, 4, min, Sunny)
			d.put("land", spot, dx, dy, Right)
			hx, hy := w.hero.Px()
			x, y := w.land.Near(hx+30, hy, folkByID(id).Wide)
			f = d.seat(id, x, y, Left)
		})
	}
	give := func(it string) {
		d.act(200, func(s *S) {
			w.handOver(s, f, it)
			f.emote("heart", 110)
		})
		d.wait(f.speak(thanks[f.def.ID][0], w.Name) - 10)
	}
	meet(turnSweep, 0, 640, "plaza", -24, 58, "moss")
	d.wait(40)
	d.tell(T("Eleven neighbours. The right present makes them talk.", "11 位邻居。送对了礼物，话就多了。"))
	give("strawberry")
	meet(turnPush, 1, 1100, "pier", 0, -20, "otto")
	d.wait(30)
	give("sushi")
	d.hush()

	d.high, d.tune = true, "feast"
	for i, q := range []struct {
		id            string
		late          time.Duration
		kind, more, n int
	}{{"spring", 0, turnTea, 330, 150}, {"dragon", 0, turnTilt, 260, 150}, {"qixi", 0, turnPage, 330, 130}, {"summer", 0, turnSweep, 330, 130}, {"halloween", 2, turnPush, 360, 130}, {"xmaseve", 3, turnTea, 400, 220}} {
		var tree *Thing
		d.cut(q.kind, i&1 == 1, func() {
			w = d.feast(q.id, q.late*time.Hour)
			if q.id == "xmaseve" { // it snows on the lamps of the tree
				d.sky(1215, Air{Cloud: 150, Snow: 70, White: 230, Wind: 30, Way: 1, Temp: -3})
			}
			w.goTo("fair", 150, w.places["fair"].Spot.Line+16, Right)
			w.run(&w.hero.Actor, true, w.joinFeast)
			if !d.ahead(1500, func() bool { return w.board != nil }) {
				d.Miss = append(d.Miss, "folk: nobody plays at "+q.id)
			}
			if tree = w.here.called("y_fairtree"); tree != nil { // the last notes, and then all of it is alight
				d.ahead(3000, func() bool { return tree.Data > treeLamps*4/5 })
			} else {
				d.ahead(q.more, nil)
			}
		})
		d.wait(26)
		d.tag = feastByID(q.id).Name.String()
		switch i {
		case 0:
			d.tell(T("28 feasts, on the same days as yours.", "28 个节日，和现实里同一天。"))
		case 3:
			d.tell(T("Each of them has a game of its own.", "每个节日都有自己的玩法。"))
		}
		if tree != nil {
			d.want(700, "the tree stays dark", func() bool { return tree.Data > treeLamps })
		}
		d.wait(q.n - 26)
	}
	d.hush()
	d.high = false
	d.cut(turnRock, false, func() { // the last seconds of the year
		w = d.feast("yearend", 119*time.Minute+46*time.Second)
		w.goTo("fair", 180, w.places["fair"].Spot.Line+16, Front)
		w.afar, w.mind.next = true, 1<<30
	})
	d.tag = ""
	d.tell(T("And on the last evening everybody counts backwards.", "一年的最后一晚，大家一起倒数。"))
	d.want(400, "nobody counts", func() bool { return w.toGo > 0 })
	d.tune = "" // the last ten seconds are silent, and then there is a tune for the new year
	d.want(900, "it never gets midnight", func() bool { return w.Flags["midnight"] > 0 })
	d.hush()
	d.wait(600)
}

// showBirthday: the day for which he has planned nothing. Nothing whatsoever.
func showBirthday(d *show) {
	var w *World
	d.cut(turnTea, false, func() {
		w = d.feast("birthday", 9*time.Hour)
		q := w.places["home"].Spots["in"]
		w.goTo("home", q[0], q[1], Right)
		d.ahead(150, nil)
	})
	if !w.dark {
		d.Miss = append(d.Miss, "birthday: the light is on")
	}
	d.wait(30)
	d.tell(T("He asks for your birthday. On that day there will be a power cut.", "他会问你的生日。到了那天，家里会停电。"))
	d.want(1500, "it stays dark", func() bool { return !w.dark })
	d.hush()
	d.wait(290)

	d.high = true
	d.cut(turnPage, false, func() {
		if !d.ahead(5000, func() bool { return w.board != nil }) {
			d.Miss = append(d.Miss, "birthday: no cake")
		}
		d.ahead(20, nil)
	})
	d.wait(20)
	d.tell(T("The cake leans a little, and one of the candles does not take no for an answer.", "蛋糕有点歪。蜡烛里有一根，怎么吹都不肯灭。"))
	d.wait(430)
	d.hush()

	d.high = false
	d.cut(turnTilt, true, func() {
		if !d.ahead(5000, func() bool { return w.here.ID == "fair" }) {
			d.Miss = append(d.Miss, "birthday: nobody goes outside")
		}
		d.ahead(70, nil)
	})
	d.wait(60)
	d.tell(T("And in the end the sky writes your name.", "最后，天上会写你的名字。"))
	d.wait(560)
	d.hush()
}

// showPictures: the camera, and the easel.
func showPictures(d *show) {
	g := d.g
	var w *World
	d.high = true
	d.cut(turnPush, false, func() {
		w = d.world(1, 4, 960, Sunny)
		w.Wear = LookOf("sailor").Outfit
		d.put("land", "beach", 0, 0, Front)
		d.sky(960, Air{Cloud: 90, Wind: 50, Way: 1, Temp: 24})
		hx, hy := w.hero.Px()
		for _, q := range []struct {
			id          string
			dx, dy, dir int
		}{{"otto", -76, 8, Right}, {"kernel", 78, 12, Left}, {"lumi", 74, -16, Left}, {"pip", -84, -14, Right}} {
			x, y := w.land.Near(hx+q.dx, hy+q.dy, folkByID(q.id).Wide)
			d.seat(q.id, x, y, q.dir)
		}
	})
	d.wait(80)
	d.does(w.takePhoto)
	if !d.want(60, "he has no camera", func() bool { _, ok := g.Top().(*lens); return ok }) {
		return
	}
	l := g.Top().(*lens)
	tab := func(i int) {
		d.point(W/2-len(lensTabs)*22+i*44+21, barY+16, 24)
		d.wait(6)
		d.click()
	}
	cell := func(i, n int) {
		d.point(34+i%11*52+24, barY-32, n)
		d.wait(6)
		d.click()
	}
	d.wait(50)
	tab(tabPose)
	d.wait(14)
	for _, k := range []int{3, 7, 9} {
		cell(k, 20)
		d.wait(42)
	}
	d.tell(T("The camera is always at hand: poses, faces, colours, frames.", "随时能拍照。姿势、表情、滤镜都能换。"))
	tab(tabFace)
	d.wait(10)
	for _, k := range []int{6, 5} {
		cell(k, 20)
		d.wait(34)
	}
	tab(tabTone)
	d.wait(10)
	for _, k := range []int{2, 4, 6, 7, 1} {
		cell(k, 16)
		d.wait(30)
	}
	tab(tabEdge)
	d.wait(10)
	for _, k := range []int{6, 2, 1} {
		cell(k, 16)
		d.wait(28)
	}
	tab(tabPose)
	d.wait(8)
	cell(4, 18) // hooray
	tab(tabPose)
	d.tell(T("Call out once, and the neighbours squeeze in.", "喊一声，邻居们都会凑过来。"))
	d.point(60, barY+14, 30)
	d.wait(6)
	d.click()
	l.face = 0
	d.wait(120)
	d.point(W-42, barY+12, 40)
	d.wait(20)
	d.click()
	d.wait(150)
	d.hush()
	d.arrow = false

	var m *easeling
	all := 0
	d.cut(turnPage, false, func() {
		w.hero.stop()
		m = d.machine("easel").(*easeling)
		m.openBook("train")
		m.demo, m.bot, m.order, m.sayT = true, true, nil, 0
		all = m.left
		m.next = 40
	})
	d.wait(20)
	d.tell(T("At the easel you do the painting yourself.", "画架上可以自己画。"))
	d.want(900, "the picture is not finished", func() bool { // the large fields one by one, and then faster and faster
		if m.left < all {
			m.next = min(m.next, max(3, 14-(all-m.left)/2))
		}
		return m.left == 0
	})
	d.wait(50)
	d.hush()
	m.begun = true
	m.finish()
	d.wait(120)

	d.high = false
	d.cut(turnTilt, false, func() {
		for len(g.stack) > 1 {
			g.Pop()
		}
		n := num(len(w.Pictures) - 1)
		r := w.Rooms["living"]
		for i, q := range r.Pieces {
			if q.ID == "poster_crab" {
				r.Pieces[i] = &Piece{ID: "painting:" + n, X: q.X, Y: q.Y}
			}
		}
		w.rebuildHome()
		w.Wear = Outfit{}
		x, y, _ := w.house("living")
		w.goTo("home", x+22, y, Away)
		d.sky(1200, Air{Cloud: 60, Wind: 40, Way: 1, Temp: 20})
	})
	d.does(func(s *S) {
		s.A.Dir = Away
		s.Loop("backidle", 900)
	})
	d.wait(30)
	d.tell(T("Framed, it hangs on the wall at home.", "画完裱起来，挂在家里。"))
	d.wait(120)
	d.hush()
}

// showAlone: nobody touches anything.
func showAlone(d *show) {
	g := d.g
	var w *World
	live := func(kind int, back bool, s Season, min int, q Weather, look, spot string, dx, dy int, then func()) {
		d.cut(kind, back, func() {
			w = d.world(s, 3, min, q)
			w.Food, w.Rest, w.Fun = 620, 640, 600
			w.Wear = LookOf(look).Outfit
			for range 3 {
				w.newAnimal("sheep", 1)
			}
			d.put("land", spot, dx, dy, Front)
			w.auto, w.autoT, w.mind.next = true, 9*60, 1<<30
			d.ahead(40, nil) // until the neighbours have come to where they are at this hour
			then()
		})
	}
	idea := func(key string, n int, f func() bool) {
		w.follow(ideaOf(key))
		if !d.ahead(n, f) {
			d.Miss = append(d.Miss, "alone: nothing comes of "+key)
		}
	}
	h := func() *Hero { return w.hero }

	var moss *Folk
	from := 0
	live(turnSweep, false, 0, 400, Sunny, "starband", "door:moss", 10, 30, func() {
		moss = w.folkOf("moss")
		idea("race", 1200, func() bool { return h().bubbleT > 0 && near(h(), moss, 40) })
		from, _ = moss.Px()
	})
	d.wait(40)
	d.tell(T("Leave him alone, and he lives by himself.", "你不动手，他就自己过日子。"))
	d.wait(500)
	d.tag = "×6" // a snail takes its time
	for range 270 {
		if x, _ := moss.Px(); x >= from+54 || moss.signT > 0 && moss.sign == "stars" {
			break
		}
		d.ahead(5, nil)
		d.wait(1)
	}
	d.tag = ""
	d.wait(270)

	live(turnTilt, false, 0, 640, Sunny, "farmer", "pasture", 0, 10, func() {
		idea("sheep", 1500, func() bool { return h().set == "count" })
	})
	d.wait(30)
	d.tell(T("75 ideas of his own. Which one it will be depends on the weather.", "75 种主意，做哪个看天气，也看心情。"))
	d.wait(500)

	live(turnSweep, true, 2, 700, Windy, "farmer", "plaza", -40, 58, func() {
		idea("hat", 600, func() bool { return h().robe != nil })
		d.ahead(20, nil)
	})
	d.wait(270)
	d.hush()

	live(turnTea, false, 1, 1330, Sunny, "beanie", "pasture", 0, 40, func() {
		for _, c := range chances {
			if c.ID == "ufo" {
				w.happens(c)
			}
		}
		d.ahead(190, nil)
	})
	d.wait(30)
	d.tell(T("And now and then something happens that nobody has expected.", "偶尔也会碰上谁都没料到的事。"))
	d.wait(560)
	d.hush()

	d.cut(turnPage, false, func() {
		w = d.world(2, 6, 1000, Sunny)
		for _, k := range []string{"sheep", "chicken", "duck"} {
			w.newAnimal(k, 1)
		}
		for i, k := range Dishes {
			if i%5 == 0 {
				w.Recipes[k.ID] = 1
			}
		}
		x, y, dir := w.house("living")
		w.goTo("home", x, y, dir)
		w.did, w.deeds = map[string]int{}, nil
		for i := range 4 {
			w.alone(w.Clock.Day() - 4 + i)
		}
		g.Push(&awayCard{deeds: w.deeds, title: T("4 days without you", "你不在的这 4 天"), foot: pick("3 beds are ripe. 2 letters in the box.", "3 块地熟了。信箱里有 2 封信。")})
		w.deeds = nil
	})
	d.wait(60)
	d.tell(T("The same when the game is closed. He writes it down for you.", "关掉游戏也一样。做了什么，他都给你记着。"))
	d.wait(200)
	d.press("back", 50)
	d.arrow = false
	d.hush()
	d.wait(210)
}

// near tells whether two of them stand next to each other.
func near(h *Hero, f *Folk, r int) bool {
	hx, hy := h.Px()
	x, y := f.Px()
	return f.Place == h.Place && dist(hx-x, hy-y) < r
}

// showNight: a fire, a song, and what has to be said.
func showNight(d *show) {
	var w *World
	d.cut(turnTilt, true, func() {
		w = d.world(1, 5, 1290, Sunny)
		w.Wear = LookOf("beanie").Outfit
		d.put("campfire", "in", 86, 0, Right)
		d.sky(1290, Air{Cloud: 30, Wind: 30, Way: 1, Temp: 19})
		hx, hy := w.hero.Px()
		for _, q := range []struct {
			id          string
			dx, dy, dir int
		}{{"otto", 40, -1, Left}, {"moss", 66, 2, Left}, {"pip", -26, 0, Right}, {"lumi", -44, -4, Right}} {
			d.seat(q.id, hx+q.dx, hy+q.dy, q.dir)
		}
		k := d.seat("kernel", hx+34, hy+8, Left)
		k.rest = true
		k.emote("zzz", 4000)
	})
	d.does(func(s *S) { s.Loop("guitar", 1<<20) })
	d.wait(110)
	for _, t := range []Tx{
		T("Free, for macOS, Windows and Linux.", "免费，macOS、Windows、Linux 都能玩。"),
		T("GitHub: Chaosnap/Clawd_Tamagotchi_Desktop", "GitHub 搜 Clawd_Tamagotchi_Desktop"),
		T("An unofficial fan work. Clawd belongs to Anthropic.", "非官方同人作品，Clawd 属于 Anthropic。"),
		T("Poses, expressions and costumes are inspired by Clawd on Desk by 鹿鹿 (@rullerzhou-afk).", "姿势、表情和服装，灵感来源于鹿鹿的 Clawd on Desk。"),
	} {
		d.tell(t)
		d.wait(30)
	}
	d.hush()
	d.does(func(s *S) {
		s.Do("yawn")
		s.Loop("sleep", 1<<20)
	})
	d.wait(60)
	d.tell(T("Good night.", "晚安。"))
	d.lapse(1290, 1400, 260, nil)
	d.hush()
}
