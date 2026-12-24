package game

// Pictures of the night stall.

// atStall puts him before the stall at the square.
func (w *World) atStall() {
	for _, t := range w.land.Things {
		if t.Use == "stall" {
			w.goTo("land", t.X, t.Y+8, Away)
			w.hero.stop()
			w.g.wait(30)
			return
		}
	}
}

// sky sets the hour and the weather for a picture.
func (w *World) setSky(min int, q Weather) {
	w.Clock.Civ += int64(min - w.Clock.Min())
	k := dayWeather{W: q, To: 1440, Way: 1}
	k.fill(func(i, n int) int { return n / 2 })
	w.light = &staged{min: min, air: k.air(w.Clock.Day(), min, w.season(), 0)}
}

// watch lets the robot keep the stall for some time, or until something is so.
func (m *stalling) watch(ticks int, until func() bool) {
	m.bot = true
	for range ticks {
		m.a.T++
		m.step(m.think())
		m.act()
		if until != nil && until() {
			break
		}
	}
	m.bot, m.hush = false, false
}

func (g *Game) stallPictures(shot func(string)) (l []Postcard) {
	w := g.W
	for len(g.stack) > 1 {
		g.Pop()
	}
	w.Coins = 420
	for _, f := range w.Friends {
		f.Met = true
	}
	w.setSky(1220, Sunny)
	w.atStall()
	shot("960_stall_there")
	w.playGame("stall")
	l = append(l, g.strip("961_stall_in", 5))
	m := g.Top().(*front).m.(*stalling)
	g.wait(150)
	shot("962_stall_front")
	m.Choose("play")
	g.wait(20)
	shot("963_stall_board")
	p := g.Top().(*stallPrep)
	for range 3 {
		g.press(KUp)
	}
	g.press(KLeft)
	g.press(KLeft)
	g.wait(10)
	shot("964_stall_board_keys")
	p.back()
	for i := range dinerDefs { // some have been here
		if d := &dinerDefs[i]; i%4 != 2 {
			w.Flags["guest:"+d.ID] = 1 + i%7
			w.Flags["guest:"+d.ID+":love"] = i % 4
			for k := range flavours {
				if d.Want>>k&1 != 0 && k%3 != 1 && d.Want != fvAll {
					w.Flags["guest:"+d.ID+":t"+num(k)] = 1
				}
				if d.Hate>>k&1 != 0 {
					w.Flags["guest:"+d.ID+":h"+num(k)] = 1
				}
			}
		}
	}
	m.Choose("guests")
	g.wait(20)
	shot("965_stall_guests")
	g.press(KB)
	m.Choose("ups")
	g.wait(20)
	shot("966_stall_ups")
	g.press(KB)
	m.prepare()
	p = g.Top().(*stallPrep)
	if !p.begin() {
		panic("the stall did not open")
	}
	g.wait(200)
	shot("967_stall_first_guest")
	cooks := func() bool {
		for i := range m.fire {
			if b := &m.fire[i]; b.dish != nil && b.c.Wide > 0 && b.state() == ckPerfect {
				return true
			}
		}
		return false
	}
	m.watch(60*40, cooks)
	g.wait(2)
	shot("968_stall_golden")
	m.watch(60*40, func() bool { return m.load != nil && m.load.age > 6 })
	g.wait(2)
	shot("969_stall_carries")
	m.bot = true
	l = append(l, g.strip("970_stall_serves", 12))
	m.watch(60*60, func() bool {
		for _, q := range m.l {
			if q.st == dsEat && q.mood == 4 && q.t > 12 {
				return true
			}
		}
		return false
	})
	g.wait(2)
	shot("971_stall_love")

	// when it is known everywhere
	w.Count["fame"], w.Count["stall"] = 700, 12
	for _, u := range stallUps {
		w.Flags["up:stall:"+u.ID] = 3
	}
	w.Coins = 9000
	for _, d := range Dishes {
		w.learn(d.ID)
	}
	full := func(min int, q Weather, name string) {
		w.setSky(min, q)
		m.close()
		m.prepare()
		b := g.Top().(*stallPrep)
		b.suggest()
		w.Coins = 9000
		b.begin()
		m.watch(60*90, func() bool {
			n := 0
			for _, k := range m.l {
				n += b2i(k.st == dsWait || k.st == dsEat)
			}
			return n > 4 && m.age > 900
		})
		g.wait(2)
		shot(name)
	}
	full(1330, Sunny, "972_stall_full")
	full(1290, Rain, "973_stall_rain")
	full(1250, Snow, "974_stall_snow")
	full(1110, Sunny, "975_stall_dusk")
	full(760, Cloudy, "976_stall_day")
	for i, id := range []string{"critic", "null", "esc", "duck", "heisen", "stone"} { // those with habits
		for k := range dinerDefs {
			if dinerDefs[k].ID == id && i < len(m.seats) {
				q := &diner{def: &dinerDefs[k], seat: i, x: m.seats[i] << 8, st: dsWait, most: 2500, pat: 2500 - i*420}
				if i == 0 {
					m.l = nil
				}
				m.want(q)
				m.l = append(m.l, q)
			}
		}
	}
	w.setSky(1330, Sunny)
	g.wait(2)
	shot("977_stall_habits")
	english = true
	for _, q := range m.l {
		q.words("hi", m)
	}
	g.wait(2)
	shot("978_stall_english")
	m.prepare()
	g.wait(20)
	shot("979_stall_board_english")
	english = false
	g.Pop()
	m.coins, m.guests, m.loved, m.most = 1240, 21, 13, 6
	m.finish()
	g.wait(130)
	shot("980_stall_verdict")
	for len(g.stack) > 1 {
		g.Pop()
	}
	w.light = nil
	return
}
