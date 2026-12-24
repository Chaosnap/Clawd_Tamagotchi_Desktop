package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The end, which is not one: everybody walks past once more, from the evening into the next morning, and above them stands who made
// what. In a world of its own, so that nothing happens to the real one.

// caster is one of the parade.
type caster struct {
	kind, id string
	name     Tx
	line     Tx
}

var parade = []caster{
	{"crab", "plain", T("Clawd", "小克"), T("himself", "本人")},
	{"folk", "pip", T("Pip", "皮皮"), T("the post, and every opinion", "邮件，以及全部意见")},
	{"folk", "pagu", T("Pagu", "帕古"), T("the shop, currently in a new shell", "杂货店，最近刚换了壳")},
	{"crab", "chef", T("Clawd", "小克"), T("catering", "伙食")},
	{"folk", "otto", T("Otto", "奥托"), T("the lake", "湖")},
	{"pet", "duck", T("Duck", "鸭子"), T("water ballet", "水上芭蕾")},
	{"crab", "sailor", T("Clawd", "小克"), T("fish, and the ones that got away", "鱼，以及跑掉的那些")},
	{"folk", "bolt", T("Bolt", "螺丝"), T("cleaning, and one table leg", "清洁，以及某条桌腿")},
	{"folk", "hoot", T("Hoot", "胡特"), T("questions", "问题")},
	{"crab", "wizard", T("Clawd", "小克"), T("magic", "魔法")},
	{"pet", "cow", T("Cow", "奶牛"), T("milk and silence", "牛奶与沉默")},
	{"folk", "fern", T("Fern", "阿蕨"), T("herbs, rain", "草药、雨")},
	{"folk", "lumi", T("Lumi", "露米"), T("costumes, all 196", "服装，一共一百九十六套")},
	{"crab", "astronaut", T("Clawd", "小克"), T("special effects", "特效")},
	{"pet", "sheep", T("Sheep", "绵羊"), T("clouds", "云")},
	{"folk", "null", T("Null", "空空"), T("          ", "　　　　")},
	{"crab", "knight", T("Clawd", "小克"), T("stunts", "替身")},
	{"folk", "kernel", T("Kernel", "猫内核"), T("permissions", "权限")},
	{"crab", "sheetghost", T("Clawd", "小克"), T("not a stuntman, a sheet", "不是替身，是床单")},
	{"pet", "dog", T("Dog", "小狗"), T("morale", "士气")},
	{"crab", "dino", T("Clawd", "小克"), T("extinct, but in good spirits", "已灭绝，心情不错")},
	{"folk", "oracle", T("Oracle", "先知"), T("counting", "数数")},
	{"folk", "moss", T("Moss", "小苔"), T("set out yesterday", "昨天就出发了")},
	{"crab", "you", T("Clawd", "小克"), T("as you dressed him", "你给他穿的这一身")},
}

type credits struct {
	g     *Game // of its own
	w     *World
	t     int
	next  int
	gap   int
	on    []*marcher
	pages [][]string
	last  *guest
	over  int
	speed int
}

// marcher is one who walks past.
type marcher struct {
	*caster
	a   *Actor
	f   *Folk
	pet *Pet
	q   *guest
}

func newCredits(g *Game) Screen {
	d := &Game{C: g.C, In: &Input{Now: g.In.Now}, Files: noStore{}, Snd: noSpeaker{}, Set: g.Set, view: g.view, Blind: g.Blind}
	d.Set.Names, d.Set.Hints, d.Set.AutoMin = false, false, 0
	d.ui = UI{g: d, c: g.C, focus: map[string]string{}}
	w := newWorld("", [2]int{}, true, 11)
	d.enter(w, 0)
	if g.W != nil { // the trees have the colours of the season already
		w.Clock.Civ = int64((int(g.W.season())*7 + 2) * 1440)
	}
	p := w.buildSpot(&spotPlan{"credits", Tx{}, "lake", 230, 150, 92, 16, "n_willow 30 3; n_reeds 66 6; y_lamp 108 3; n_rock1 146 5; n_pine2 206 3; n_grass1 88 11; n_flowers_blue 176 10", 100, "home"})
	w.places["credits"] = p
	w.folk, w.pets = nil, nil
	w.here = p
	w.hero.put(p, 115, 92+10)
	w.hero.Unseen = true
	w.camTo = &[2]int{115, 64}
	c := &credits{g: d, w: w, speed: 1}
	wear := Outfit{}
	days, fish, dishes, steps := 0, 0, 0, 0
	if o := g.W; o != nil {
		wear = o.Wear
		days, fish, dishes, steps = max(1, o.Clock.Day()-o.Flags["since"]+2), o.Count["fish"], o.Count["cooked"], o.Count["steps"]
	}
	c.last = &guest{Actor: Actor{ID: "guest", Wide: 12}, doll: NewDoll(), o: wear}
	c.pages = [][]string{
		{"Clawd Tamagotchi", pick("desktop edition", "桌面版")},
		{pick("made by", "制作"), "Chaosnap"},
		{pick("Clawd is a character of Anthropic.", "Clawd 是 Anthropic 的角色。"), pick("This is an unofficial, non-commercial fan game.", "这是一个非官方、非商业的同人游戏。")},
		{pick("Poses, expressions and costumes are inspired by", "小克的姿势、表情和服装灵感来源于"), pick("Clawd on Desk by 鹿鹿 (@rullerzhou-afk)", "鹿鹿（@rullerzhou-afk）的 Clawd on Desk")},
		{pick("The valley comes from CLAWD.OS,", "这片山谷来自 CLAWD.OS，"), pick("where it lives inside a chip.", "在那里，它住在一块芯片里。")},
		{pick("Pictures, music, sounds, words and code", "图画、音乐、音效、文字和代码"), pick("were made for this game.", "都是为这个游戏做的。")},
		{pick("Letters: Fusion Pixel Font © TakWolf, OFL 1.1", "字体：缝合像素字体 © TakWolf，OFL 1.1"), pick("Window and sound: Ebitengine, Apache 2.0", "窗口和声音：Ebitengine，Apache 2.0")},
	}
	if days > 0 {
		c.pages = append(c.pages, []string{pick("You two have had "+num(days)+" days,", "你们一起过了 "+num(days)+" 天，"), pick(num(fish)+" fish and "+num(dishes)+" dishes", "钓了 "+num(fish)+" 条鱼，做了 "+num(dishes)+" 道菜，")})
		if steps > 0 {
			c.pages[len(c.pages)-1][1] += pick(", and "+num(steps)+" steps.", "走了 "+num(steps)+" 步。")
		} else {
			c.pages[len(c.pages)-1][1] = pick(num(fish)+" fish and "+num(dishes)+" dishes.", "钓了 "+num(fish)+" 条鱼，做了 "+num(dishes)+" 道菜。")
		}
	}
	return c
}

// enters lets the next one walk in at the left.
func (c *credits) enters(q *caster) {
	w := c.w
	p := w.here
	m := &marcher{caster: q}
	y := p.Spots["in"][1]
	switch q.kind {
	case "folk":
		m.f = &Folk{Actor: Actor{ID: q.id, Wide: 10}, def: folkByID(q.id)}
		m.a = &m.f.Actor
	case "pet":
		m.pet = &Pet{Actor: Actor{ID: q.id, Wide: 10}, An: &Animal{Kind: q.id, Born: -99}, def: speciesOf(q.id)}
		m.a = &m.pet.Actor
	default:
		o := Outfit{}
		if l := LookOf(q.id); l != nil {
			o = l.Outfit
		}
		m.q = &guest{Actor: Actor{ID: "guest", Wide: 12}, doll: NewDoll(), o: o}
		if q.id == "you" {
			m.q = c.last
		}
		m.a = &m.q.Actor
	}
	m.a.put(p, 14, y)
	m.a.Dir = Right
	c.on = append(c.on, m)
}

const paradeLong = 24*78 + 260 // ticks until the last one stands in the middle

// Run lets them walk by.
func (c *credits) Run(g *Game, on bool) {
	w := c.w
	if c.t == 0 {
		g.Tune("credits")
	}
	c.speed = 1
	if on && g.In.Held&(1<<KA|1<<KRun) != 0 && c.over == 0 {
		c.speed = 4
	}
	for range c.speed {
		c.step()
	}
	w.g.In = &Input{Now: g.In.Now, any: 1 << 20}
	a := &w.light.air
	a.White = 0
	w.g.skip = g.skip
	w.g.paintWorld(w)
	if !g.Blind {
		c.words(g)
	}
	if on && (g.In.Press(KB) || g.In.Press(KMenu) || c.over > 200 && g.In.Hit != 0) {
		g.Sound("back")
		g.Wipe(curtainClawd, func() { g.Pop() })
	}
}

func (c *credits) step() {
	w := c.w
	c.t++
	min := 1050 + clamp(c.t, 0, paradeLong)*(1440+385-1050)/paradeLong
	q := dayWeather{W: Sunny, To: 1440, Way: 1}
	q.fill(func(i, n int) int { return n / 2 })
	w.light = &staged{min % 1440, q.air(w.Clock.Day(), min%1440, 1, 0)}
	w.g.T++
	w.T++
	w.tickDust()
	n := 0
	for _, f := range w.fires {
		if f.left--; f.left > 0 {
			w.fires[n] = f
			n++
		}
	}
	w.fires = w.fires[:n]
	if c.gap--; c.gap <= 0 && c.next < len(parade) {
		c.enters(&parade[c.next])
		c.next++
		c.gap = 78
	}
	n = 0
	for _, m := range c.on {
		const pace = 150
		x, _ := m.a.Px()
		m.a.moved = pace
		if m.id == "you" && x >= 114 {
			m.a.moved = 0
			c.finale(m)
		} else {
			m.a.X += pace
		}
		switch {
		case m.f != nil:
			m.f.t++
		case m.pet != nil:
			m.pet.t++
		default:
			m.q.dress(w)
		}
		if x < 226 {
			c.on[n] = m
			n++
		}
	}
	c.on = c.on[:n]
	w.cast = w.cast[:0]
	for _, m := range c.on {
		switch {
		case m.f != nil:
			w.cast = append(w.cast, m.f)
		case m.pet != nil:
			w.cast = append(w.cast, m.pet)
		default:
			w.cast = append(w.cast, m.q)
		}
	}
}

// finale: he is alone, turns round and sees who has been watching.
func (c *credits) finale(m *marcher) {
	c.over++
	a := m.a
	a.Dir = Front
	switch k := c.over; {
	case k < 50:
		a.set = ""
	case k < 110:
		a.set = "lookout"
	case k < 150:
		a.set, a.sign, a.signT = "", "bang", 2
	case k < 290:
		a.set = "wave"
	case k < 420:
		a.set = "heartarms"
	default:
		a.set = "sit"
	}
	if c.over == 160 {
		for range 5 {
			c.w.fly(a, "confetti")
		}
	}
	if c.over > 100 && c.over%70 == 0 && c.over < 700 {
		c.w.rocket(40+hash(c.over, 1, 7)%150, 80, []string{"", "heart", "crab", "star"}[c.over/70&3])
	}
}

// words stand in the sky, and below somebody's feet who he is.
func (c *credits) words(g *Game) {
	centre := func(y int, s string, col uint8) {
		px.Text12.Outlined(g.C, (W-px.Text12.Width(s))/2, y, s, col, px.Ink[0])
	}
	fade := func(t, long int) uint8 {
		k := min(t, long-t) / 6
		return []uint8{px.Ink[2], px.Ink[4], px.Grey[4], px.Grey[5], px.Grey[7]}[clamp(k, 0, 4)]
	}
	long := (paradeLong - 100) / len(c.pages)
	if i := (c.t - 20) / long; c.t > 20 && i < len(c.pages) && c.over == 0 {
		t := (c.t - 20) % long
		p := c.pages[i]
		if i == 0 {
			s := p[0]
			x := W/2 - px.Text12.Width(s)
			for _, d := range [4][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}} {
				px.Text12.Big(g.C, x+d[0], 60+d[1], s, px.Ink[0])
			}
			px.Text12.Big(g.C, x, 60, s, fade(t, long))
			centre(94, p[1], fade(t, long))
		} else {
			for j, s := range p {
				centre(66+j*22, s, fade(t, long))
			}
		}
	}
	for _, m := range c.on {
		x, _ := m.a.Px()
		if d := x - 100; d >= 0 && d < 46 && c.over == 0 {
			col := fade(d, 46)
			sx := g.view.SX(x) * 2
			y := g.view.SY(118) * 2
			s := m.name.String()
			if m.id == "you" && g.W != nil {
				s = g.W.Name
			}
			px.Text12.Outlined(g.C, sx-px.Text12.Width(s)/2, y, s, col, px.Ink[0])
			s = m.line.String()
			px.Text12.Outlined(g.C, sx-px.Text12.Width(s)/2, y+17, s, px.Gold[5], px.Ink[0])
		}
	}
	if c.over > 120 {
		centre(66, pick("Thank you for looking in on him.", "谢谢你来看他。"), fade(c.over-120, 1<<20))
	}
	if c.over > 260 {
		centre(90, pick("The end is not planned. See you tomorrow.", "没有安排结局。明天见。"), fade(c.over-260, 1<<20))
	}
	if c.t < 260 {
		px.Text10.Outlined(g.C, W-12-px.Text10.Width(pick("hold E: faster   Esc: back", "按住 E 快进　Esc 返回")), H-18, pick("hold E: faster   Esc: back", "按住 E 快进　Esc 返回"), px.Grey[5], px.Ink[0])
	}
}
