package game

// Pictures of the claw machine.

// atClaw puts him before the claw machine in the arcade.
func (w *World) atClaw() {
	for _, t := range w.places["arcade"].Things {
		if t.Use == "claw" {
			w.goTo("arcade", t.X, t.Y+8, Away)
			w.hero.stop()
			w.g.wait(30)
			return
		}
	}
}

func (g *Game) clawPictures(shot func(string)) (l []Postcard) {
	w := g.W
	for len(g.stack) > 1 {
		g.Pop()
	}
	w.Coins = 260
	w.atClaw()
	shot("940_claw_there")
	for i := range plushies {
		if i%3 != 1 && plushies[i].Rare < 3 {
			w.Flags["plush:"+plushies[i].ID] = 1 + i%4/3
		}
	}
	w.Best["claw"], w.Flags["medal:claw"] = w.hugged(), 1
	w.playGame("claw")
	l = append(l, g.strip("941_claw_in", 5))
	m := g.Top().(*front).m.(*clawing)
	g.wait(150)
	shot("942_claw_front")
	m.Choose("shelf")
	g.wait(20)
	shot("943_claw_shelf")
	for range 9 {
		g.press(KRight)
	}
	g.wait(6)
	shot("944_claw_shelf_unknown")
	g.press(KB)
	m.Choose("ups")
	g.wait(20)
	shot("945_claw_ups")
	g.press(KB)
	g.Pop()
	w.Flags["up:claw:line"] = 2
	m.open()
	shot("946_claw_idle")
	m.insert()
	g.wait(12)
	shot("947_claw_coin")
	m.bot = true
	for range 60 * 20 {
		if m.step(m.think()); m.st == cwDrop {
			break
		}
		m.act()
	}
	l = append(l, g.strip("948_claw_grip", 14))
	for n := 0; m.st != cwPrize && n < 60*400; n++ {
		m.step(m.think())
		m.act()
	}
	m.bot = false
	g.press(KDown)
	l = append(l, g.strip("949_claw_won", 5))
	shot("950_claw_card")
	g.wait(60)
	shot("951_claw_card_later")
	m.enter(cwBack)
	m.speak(clawLost[0])
	g.wait(60)
	shot("952_claw_null")
	english = true
	m.enter(cwPrize)
	m.won, m.fresh = len(plushies)-1, true
	g.wait(90)
	shot("953_claw_english")
	english = false
	m.tries = 4
	m.finish()
	g.wait(130)
	shot("954_claw_verdict")
	for len(g.stack) > 1 {
		g.Pop()
	}
	return
}
