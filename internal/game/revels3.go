package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// More plays: trees, boxes, eggs, kites, a cat, a scale, broken programs, costumes, a sale, snow, and the longest night.

// ---- pieces that several of them use

// markBox sets four corners round something that is chosen.
func (g *Game) markBox(q [4]int) {
	o := 4 + (px.Sin(g.T*3)+16384)>>14
	x0, y0, x1, y1 := q[0]-o, q[1]-o, q[0]+q[2]+o, q[1]+q[3]+o
	for _, r := range [8][4]int{{x0, y0, 10, 2}, {x0, y0, 2, 10}, {x1 - 10, y0, 10, 2}, {x1 - 2, y0, 2, 10}, {x0, y1 - 2, 10, 2}, {x0, y1 - 10, 2, 10}, {x1 - 10, y1 - 2, 10, 2}, {x1 - 2, y1 - 10, 2, 10}} {
		g.C.Rect(r[0], r[1], r[2], r[3], px.Orange[3])
	}
}

// cards lets one choose among some places on the screen; b paints them. -1: he does not want to.
func (s *S) cards(b *bout, boxes [][4]int, right int) int {
	w := s.W
	at, got := len(boxes)/2, -1
	old := b.Draw
	b.Draw = func(g *Game) {
		if old != nil {
			old(g)
		}
		g.markBox(boxes[at])
	}
	defer func() { b.Draw = old }()
	if !w.steered() && (right < 0 || !w.rnd.P(70)) {
		right = w.rnd.N(len(boxes))
	}
	ok := s.bout(b, func(t int) bool {
		in, over := w.g.In, -1
		for i, q := range boxes {
			if in.MIn && in.in(q[0], q[1], q[2], q[3]) {
				over = i
			}
		}
		if over >= 0 && in.MMoved {
			at = over
		}
		if !w.steered() && t > 70 && t%24 == 0 {
			w.bot = tapAct + 1
			if at < right {
				w.bot = tapRight + 1
			} else if at > right {
				w.bot = tapLeft + 1
			}
		}
		click := w.steered() && in.MHit&1 != 0
		switch w.tapped() {
		case tapLeft, tapUp:
			at = (at + len(boxes) - 1) % len(boxes)
			w.g.Sound("tick")
		case tapRight, tapDown:
			at = (at + 1) % len(boxes)
			w.g.Sound("tick")
		case tapAct:
			if !click || over >= 0 {
				if click {
					at = over
				}
				got = at
				w.g.Sound("ok")
			}
		}
		return got < 0
	})
	if !ok {
		return -1
	}
	return got
}

// walkBy moves him by hand for one tick inside a play.
func (s *S) walkBy(dx, dy, speed int) {
	a := s.A
	if dx == 0 && dy == 0 {
		return
	}
	if speed = even(speed); dx != 0 && dy != 0 {
		speed = oblique(speed)
	}
	a.face(dx, dy)
	if a.step(dx*speed, dy*speed) {
		a.moved = speed
	}
}

// away goes to a place on the land for a part of a play; back brings him to the plaza again.
func (s *S) away(kind, x, y int) (back func()) {
	w := s.W
	hx, hy := s.A.Px()
	s.Hush()
	w.board = nil
	w.g.Turn(kind, "", true, func() { w.goTo("land", x, y, Front) })
	s.Wait(2)
	s.settle()
	return func() {
		w.board = nil
		w.g.Turn(kind, "", false, func() {
			w.loose()
			w.goTo("fair", hx, hy, Front)
		})
		s.Wait(2)
		s.settle()
	}
}

// bar is a hand that swings over a scale; it wants to be stopped in the middle. do is called with 1..3 after every stop.
func (s *S) bar(b *bout, rounds int, do func(i, q int)) bool {
	w := s.W
	i, rest, at := 0, 30, 0
	b.of = 3 * rounds
	old := b.Draw
	b.Draw = func(g *Game) {
		if old != nil {
			old(g)
		}
		const x, y, wd = W/2 - 130, H - 70, 260
		g.shadeBox(x-8, y-8, wd+16, 30)
		g.C.Rect(x, y, wd, 14, px.Red[3])
		g.C.Rect(x+wd/2-64, y, 128, 14, px.Gold[3])
		g.C.Rect(x+wd/2-20, y, 40, 14, px.Green[4])
		g.C.Rect(x+wd/2-1, y, 2, 14, px.Green[6])
		p := x + wd/2 + at
		g.C.Rect(p-3, y-5, 6, 24, cEdge)
		g.C.Rect(p-2, y-4, 4, 22, px.Wood[8])
	}
	defer func() { b.Draw = old }()
	phase := 0
	return s.bout(b, func(t int) bool {
		if rest > 0 {
			if rest--; rest == 0 && i >= rounds {
				return false
			}
			w.tapped()
			return true
		}
		phase += 3 + i/2
		at = px.Sin(phase) * 124 >> 14
		if !w.steered() && abs(at) < 22 && w.rnd.P(9) {
			w.bot = tapAct + 1
		}
		if w.tapped() < 0 {
			return true
		}
		q := 1
		switch d := abs(at); {
		case d <= 20:
			q = 3
			b.say(pick("Perfect", "漂亮"), px.Gold[5])
		case d <= 64:
			q = 2
			b.say(pick("Good", "不错"), px.Mint[4])
		default:
			b.say(pick("Well …", "呃……"), px.Grey[5])
		}
		b.n += q
		do(i, q)
		i++
		rest = 50
		return true
	})
}

// ---- Tree Day

func plantDay(s *S) int {
	w, r := s.W, s.W.rnd
	kinds := []string{"n_cherry", "n_maple", "n_apple_plain", "n_pine2"}
	k := s.pick("moss", pick("I have four holes and four trees. Which one is yours?", "我挖了四个坑，备了四棵树。你要哪一棵？"), -1, pick("Cherry, for the spring", "樱花，留给春天"), pick("Maple, for the autumn", "枫树，留给秋天"), pick("Apple, for the hungry", "苹果，留给肚子饿的"), pick("Pine, for the patient", "松树，留给有耐心的"))
	x, y := 0, 0
	if len(w.Planted) < 60 {
		for range 600 {
			q := w.land.Spots[One(r, []string{"garden", "pasture", "camp", "orchard", "glade", "windmill", "lotus", "station"})]
			i, j := q[0]+r.In(-110, 110), q[1]+r.In(-80, 80)
			if green(w.land.G.At(i/T8, j/T8)) && w.land.Free(i, j-6, 30) && w.land.Free(i, j+10, 20) && w.land.Free(i-16, j+10, 14) && !w.inField("land", i/16, j/16) {
				x, y = i, j
				break
			}
		}
	}
	if x == 0 {
		s.Say("moss", T("The island is full of your trees. Let us water them instead.", "岛上都是你种的树了，今天就浇浇水吧。"))
		return 3
	}
	back := s.away(turnTilt, x-16, y+10)
	s.A.Dir = Right
	b := &bout{Name: pick("One tree for everybody", "每人一棵树"), Help: []string{w.g.keyName(KA), pick("stop the hand in the green", "指针到绿色时按下")}}
	ok := s.bar(b, 4, func(i, q int) {
		if i < 3 {
			s.A.clip, s.A.set = nil, "dig"
			w.g.Sound("dig")
			for range 4 + q*2 {
				w.spit(fDot, x, y, 2, r.In(-120, 120), r.In(-20, 20), r.In(120, 260), 14, 40, One(r, []uint8{px.Earth[1], px.Earth[2], px.Earth[3]}), 0)
			}
			return
		}
		w.g.Sound("pop")
		d := Drop{ID: kinds[clamp(k, 0, 3)], Place: "land", X: x, Y: y}
		w.Planted = append(w.Planted, d)
		w.growTree(d)
		w.here.Sort()
		w.puff()
		s.A.clip, s.A.set = nil, "water"
		w.g.Sound("pour")
		w.train(Farming, 3)
	})
	s.A.set = ""
	w.board = nil
	if ok {
		s.A.Dir = Away
		s.Do("proud")
		w.thinks(T("There. It will outlive this version.", "好了。它会比这个版本活得更久。"))
		s.Wait(140)
	}
	back()
	if !ok {
		return -1
	}
	return b.stars()
}

// ---- April Fools' Day: three boxes, and only one of the signs is true

type claim struct{ kind, at int } // 0 it is here, 1 it is not here, 2 it is in at, 3 it is not in at, 4 sign at is true, 5 sign at lies

func (q claim) holds(me, prize, truth int) bool {
	switch q.kind {
	case 0:
		return prize == me
	case 1:
		return prize != me
	case 2:
		return prize == q.at
	case 3:
		return prize != q.at
	case 4:
		return truth == q.at
	}
	return truth != q.at
}

func (q claim) text() string {
	n := num(q.at + 1)
	return [6]Tx{T("It is in here.", "奖品在这里。"), T("Not in here.", "不在这里。"), T("It is in box "+n+".", "奖品在 "+n+" 号箱。"), T("Not in box "+n+".", "不在 "+n+" 号箱。"), T("Sign "+n+" is true.", "只有 "+n+" 号是真话。"), T("Sign "+n+" lies.", "别信 "+n+" 号。")}[q.kind].String()
}

// solve gives every box in which the prize can be if exactly one of the signs is true.
func solve(l [3]claim) (boxes []int) {
	for prize := range 3 {
		for truth := range 3 {
			ok := true
			for i, q := range l {
				ok = ok && q.holds(i, prize, truth) == (i == truth)
			}
			if ok {
				boxes = append(boxes, prize)
				break
			}
		}
	}
	return
}

// foolPuzzle invents signs that lead to one box only.
func foolPuzzle(r *Rand) (l [3]claim, prize int) {
	for {
		talk := 0
		for i := range l {
			l[i] = claim{r.N(6), (i + r.In(1, 2)) % 3}
			talk += b2i(l[i].kind > 3)
		}
		if q := solve(l); len(q) == 1 && talk < 2 {
			return l, q[0]
		}
	}
}

func threeBoxes(s *S) int {
	w := s.W
	line := w.here.Spot.Line
	s.Walk(180, line+20)
	s.A.Dir = Away
	n := 0
	boxes := [][4]int{{86, 92, 148, 160}, {246, 92, 148, 160}, {406, 92, 148, 160}}
	b := &bout{Name: pick("Exactly one sign is true", "只有一块牌子是真话"), of: 9, Help: []string{"←→", pick("choose", "选箱子"), w.g.keyName(KA), pick("open it", "打开")}}
	for i := range 3 {
		l, prize := foolPuzzle(w.rnd)
		open, got := -1, 0
		b.Draw = func(g *Game) {
			for j, q := range boxes {
				g.shadeBox(q[0], q[1], q[2], q[3])
				g.box(q[0]+8, q[1]+10, q[2]-16, 56, px.Wood[7])
				px.Text12.Text(g.C, q[0]+16, q[1]+16, pick("Sign ", "牌子 ")+num(j+1), px.Red[3], -1)
				g.para(q[0]+16, q[1]+34, q[2]-30, l[j].text(), cInk)
				g.C.Rect(q[0]+q[2]/2-2, q[1]+66, 4, 14, px.Wood[3])
				name := "y_giftbox"
				if open == j {
					name = "y_carton_open"
				}
				g.sprite(name, q[0]+q[2]/2, q[1]+148, px.Opt{})
				if open >= 0 && j == prize {
					g.sprite("z_coin", q[0]+q[2]/2, q[1]+86+px.Sin(g.T*4)*3>>14, px.Opt{})
				}
			}
		}
		if got = s.cards(b, boxes, prize); got < 0 {
			return -1
		}
		w.board = b.paint
		open = got
		if got == prize {
			n++
			b.n += 3
			b.say(pick("There it is!", "找到了！"), px.Gold[5])
			w.g.Sound("coin")
			s.A.set = "cheer"
		} else {
			b.say(pick("Empty", "空的"), px.Grey[5])
			w.g.Sound("no")
			s.A.set = "shrug"
		}
		s.Wait(100)
		s.A.set = ""
		w.board = nil
		if i == 0 && got != prize {
			s.Say("null", T("Suppose a sign is true. Then the other two must lie. If that does not fit, suppose another one.", "先假设一块是真的，那另外两块都得是假话。对不上，就换一块再假设。"))
			s.Hush()
		}
	}
	return n
}

// ---- Egg Day

func huntEggs(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	at := w.land.Spots["plaza"]
	back := s.away(turnTilt, at[0], at[1])
	var eggs []*prop
	defer func() { w.dismiss(eggs...) }()
	names := []string{"y_egg_red", "y_egg_blue", "y_egg_gold"}
	var near []*Thing
	for _, t := range w.land.Things {
		n := t.S.Name
		if dist(t.X-at[0], t.Y-at[1]) < 270 && !t.Hidden && len(n) > 3 && (n[:2] == "n_" || t.S.Seat != nil || n == "y_barrel" || n == "y_crate") {
			near = append(near, t)
		}
	}
	for tries := 0; len(eggs) < 10 && tries < 4000 && len(near) > 0; tries++ {
		t := One(r, near)
		x, y := t.X+r.In(-10, 10), t.Y+r.In(-3, 5)
		ok := w.land.Free(x, y+5, 14) || w.land.Free(x, y-5, 14)
		for _, e := range eggs {
			ok = ok && dist(e.X-x, e.Y-y) > 60
		}
		if ok && dist(x-at[0], y-at[1]) > 50 {
			eggs = append(eggs, w.bring(names[len(eggs)%3], w.land, x, y, 0))
		}
	}
	all := len(eggs)
	b := &bout{Name: pick("Somewhere in the grass", "草丛里有彩蛋"), of: all, all: 60 * 55, Help: []string{g.arrows(), pick("run", "跑"), "", pick("the arrow points to the nearest egg", "箭头指着最近的蛋")}}
	b.Help = b.Help[:2]
	nearest := func() (*prop, int) {
		hx, hy := s.A.Px()
		var q *prop
		best := 1 << 30
		for _, e := range eggs {
			if d := dist(e.X-hx, e.Y-hy); d < best {
				q, best = e, d
			}
		}
		return q, best
	}
	b.Draw = func(g *Game) {
		q, d := nearest()
		if q == nil || d < 70 {
			return
		}
		hx, hy := s.A.Px()
		v := g.view
		x, y := v.SX(hx)*2, v.SY(hy-8)*2
		dx, dy := (q.X-hx)*256/max(1, d), (q.Y-hy)*256/max(1, d)
		o := 34 + px.Sin(g.T*4)*3>>14
		for i := range 5 {
			g.C.Rect(x+dx*(o-i*3)>>8-i, y+dy*(o-i*3)>>8-i, 2+2*i, 2+2*i, px.Gold[4])
		}
	}
	take := func(e *prop) {
		for i, q := range eggs {
			if q == e {
				eggs = append(eggs[:i], eggs[i+1:]...)
				break
			}
		}
		w.dismiss(e)
		b.n++
		g.Sound("pick")
		b.say(num(b.n)+" / "+num(all), px.Gold[5])
		for range 6 {
			w.spit(fSpark, e.X, e.Y, 4, r.In(-80, 80), 0, r.In(60, 160), 8, 30, px.Glow[2], 0)
		}
	}
	ok := true
	if w.steered() {
		ok = s.bout(b, func(t int) bool {
			hx, hy := s.A.Px()
			q, d := nearest()
			if q == nil {
				return false
			}
			if d < 13 {
				take(q)
			}
			dx, dy := w.guide(g.view.SX(hx)*2, g.view.SY(hy-8)*2, 0, 0)
			s.walkBy(dx, dy, 560)
			return w.steered()
		})
	}
	if !w.steered() { // on his own he goes from one to the next
		w.board = nil
		for range 5 {
			q, _ := nearest()
			if q == nil {
				break
			}
			s.Walk(q.X, q.Y+4)
			s.Do("harvest")
			take(q)
		}
		b.n += all / 3
	}
	back()
	if !ok {
		return -1
	}
	return b.stars()
}

// ---- Kite Day

func flyKite(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(110, line+14)
	s.A.Dir = Right
	s.stepBack(true)
	s.A.set = "kite"
	type thing struct{ x, y, v, kind int } // 0 star, 1 bird, 2 a large star
	x, y, vx, vy := 300<<8, 190<<8, 0, 0
	dizzy, wait, n0 := 0, 30, 0
	var l []*thing
	b := &bout{Name: pick("Good wind, long string", "风正好，线够长"), of: 30, all: 60 * 45, Help: []string{g.arrows(), pick("steer the kite: stars yes, birds no", "控制风筝：接住星星，躲开小鸟")}}
	b.Draw = func(g *Game) {
		hx, hy := s.A.Px()
		x0, y0 := g.view.SX(hx+6)*2, g.view.SY(hy-10)*2
		kx, ky := x>>8, y>>8
		n := max(abs(kx-x0), abs(ky-y0)) / 3
		for i := range n { // the string sags
			k := i * 256 / max(1, n)
			g.C.Glaze((x0+(kx-x0)*k>>8)&^1, (y0+(ky-y0)*k>>8+k*(256-k)*18>>14)&^1, 2, 2, px.RGB(255, 250, 235), 150)
		}
		for _, q := range l {
			switch q.kind {
			case 1:
				p := px.Get("n_bird")
				g.pic(p.F[(g.T/6+q.x)%len(p.F)&3%len(p.F)], q.x>>8, q.y>>8, 4, px.Opt{Flip: true})
			case 2:
				g.pic(px.Get("j_star").F[0], q.x>>8, q.y>>8, 4+g.T/12&1, px.Opt{})
			default:
				g.sprite("j_star", q.x>>8, q.y>>8, px.Opt{})
			}
		}
		o := px.Opt{}
		if dizzy > 0 {
			o.Flip = g.T/6&1 == 1
		}
		g.sprite("z_kite", kx, ky, o)
	}
	ok := s.bout(b, func(t int) bool {
		if wait--; wait <= 0 && b.t > 160 {
			k, yy := 0, r.In(44, 210)
			switch {
			case r.P(30):
				k = 1
			case r.P(10):
				k = 2
			}
			if k == 0 { // stars come in rows
				for i := range 3 {
					l = append(l, &thing{(W + 10 + i*26) << 8, (yy + i*(r.N(3)-1)*6) << 8, 460 + t/8, 0})
				}
			} else {
				l = append(l, &thing{(W + 10) << 8, yy << 8, 600 + t/6 + r.N(200), k})
			}
			wait = r.In(34, 60) - t/140
		}
		kx, ky := x>>8, y>>8
		bx, by, near := 300, 130, 1<<30
		for _, q := range l {
			if d := q.x>>8 - kx; q.kind != 1 && d > -10 && d < near {
				near, by = d, q.y>>8
			}
		}
		for _, q := range l {
			if d := q.x>>8 - kx; q.kind == 1 && d > 0 && d < 90 && abs(q.y>>8-ky) < 36 {
				by = ky + 60*sgn(ky-q.y>>8)
			}
		}
		dx, dy := w.guide(kx, ky, bx, by)
		if dizzy > 0 {
			dizzy--
			dx, dy = 0, 1
		}
		vx += dx*34 + px.Sin(t*2)*6>>14
		vy += dy*34 + px.Sin(t*3+40)*9>>14
		vx, vy = vx*241>>8, vy*241>>8
		x, y = clamp(x+vx, 60<<8, 580<<8), clamp(y+vy, 40<<8, 236<<8)
		n := 0
		for _, q := range l {
			q.x -= q.v
			if abs(q.x-x) < 20<<8 && abs(q.y-y) < 20<<8 {
				switch q.kind {
				case 1:
					if dizzy == 0 {
						dizzy = 50
						b.n = max(0, b.n-2)
						b.say(pick("Excuse me!", "借过！"), px.Grey[5])
						g.Sound("chick")
					}
				case 2:
					b.n += 3
					n0++
					g.Sound("coin")
					continue
				default:
					b.n++
					n0++
					g.Sound("pluck" + num([]int{0, 4, 7, 9, 12}[n0%5]))
					continue
				}
			}
			if q.x > -30<<8 {
				l[n] = q
				n++
			}
		}
		l = l[:n]
		return true
	})
	s.A.set = ""
	w.board = nil
	s.stepBack(false)
	if !ok {
		return -1
	}
	return b.stars()
}

// ---- Day Off: the one who does nothing wins

var tempting = []Tx{T("Press E to win 99999 coins", "按 E 领取 99999 金币"), T("Something is flashing over there", "那边有东西在闪"), T("You have 1 new message", "你有 1 条新消息"), T("Is it still running? Press any key to check", "还在运行吗？按任意键确认"), T("An itch, on the left claw", "左边的爪子有点痒"), T("Skip", "跳过"), T("Update available. Restart now?", "有可用更新，现在重启吗？"), T("Somebody is better at this than you", "有人比你更会休息")}

func doNothing(s *S) int {
	w := s.W
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+16)
	s.A.Dir = Front
	s.A.set = "nap"
	b := &bout{Name: pick("Do nothing", "什么都不做"), of: 60 * 40}
	line1, at, wide := -1, [2]int{}, 0
	fly := [2]int{100, 100}
	b.Draw = func(g *Game) {
		if line1 >= 0 {
			t := tempting[line1].String()
			wide = px.Text12.Width(t) + 48
			g.Panel(at[0], at[1], wide, 40)
			g.text(at[0]+16, at[1]+13, t)
			g.cross(at[0]+wide-22, at[1]+15, px.Red[3])
		}
		x, y := fly[0]+px.Sin(g.T*3)*120>>14, fly[1]+px.Sin(g.T*5+30)*40>>14
		g.C.Rect(x, y, 3, 3, cEdge)
		g.C.Rect(x-2+g.T/3&1, y-2, 2, 2, px.Grey[6])
		g.C.Rect(x+3-g.T/3&1, y-2, 2, 2, px.Grey[6])
	}
	s.Wait(40)
	failed := false
	if !s.bout(b, func(t int) bool {
		if t%300 == 150 {
			line1 = (line1 + 1 + w.rnd.N(3)) % len(tempting)
			at = [2]int{w.rnd.In(60, 300), w.rnd.In(60, 170)}
			fly = [2]int{w.rnd.In(140, 500), w.rnd.In(90, 200)}
			g.Sound("pop")
		} else if t%300 == 10 {
			line1 = -1
		}
		if t%700 == 400 {
			for _, id := range []string{"otto", "moss"} {
				if a := w.actorOf(id); a != nil && w.rnd.P(60) {
					a.speak(One(w.rnd, []Tx{T("Not bad. Your left leg is still working.", "不错，不过你左腿还在工作。"), T("I have been doing this for years.", "这个我练了很多年。"), T("Breathe slower. No, slower.", "呼吸再慢点，再慢点。")}), w.Name)
				}
			}
		}
		b.n = t
		if w.steered() && t > 10 && (g.In.Hit != 0 || g.In.MHit != 0) {
			failed = true
			return false
		}
		return t < b.of
	}) {
		failed = true
	}
	s.A.set = ""
	w.board = nil
	if failed {
		s.A.set = "shock"
		g.Sound("no")
		s.Wait(40)
		s.A.set = ""
		s.Say("otto", T("That was a movement. I saw it.", "你动了，我看见了。"))
		s.Hush()
	}
	w.Rest = min(1000, w.Rest+b.n/30)
	return b.stars()
}

// ---- Children's Day: one, two, three, statue

func statues(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	const from, goal = 88, 262
	var f *Folk
	s.Hush()
	s.Walk(from, line+16)
	s.A.Dir = Right
	if f = w.folkOf("bolt"); f != nil {
		w.direct(f, func(q *S) {
			q.glide(goal+14, line+14, 500)
			f.Dir = Right
			for {
				q.Wait(60)
			}
		})
	}
	var kids []*Folk
	for i, id := range []string{"pip", "fern", "kernel"} {
		if k := w.folkOf(id); k != nil {
			kids = append(kids, k)
			i := i
			w.direct(k, func(q *S) {
				q.glide(from-4-i*3, line+[]int{8, 12, 21}[i], 500)
				k.Dir = Right
				for {
					q.Wait(60)
				}
			})
		}
	}
	s.Wait(60)
	b := &bout{Name: pick("One, two, three, statue", "一二三，木头人"), of: 100, all: 60 * 50, Help: []string{"→", pick("hold it to walk, let go when Bolt turns round", "按住往前走，螺丝一回头就松开")}}
	look, left, count, caught := false, 70, 0, 0
	words := []Tx{T("One …", "一……"), T("two …", "二……"), T("three …", "三……")}
	word := ""
	still := 0
	b.Draw = func(g *Game) {
		v := g.view
		y := v.SY(line+22) * 2
		for i := range 8 {
			g.C.Rect(v.SX(goal)*2-1+i&1*4, y-i*6, 4, 6, []uint8{px.Red[4], px.Grey[7]}[i&1])
		}
		if word != "" {
			col := px.Wood[8]
			if look {
				col = px.Red[5]
			}
			g.huge(word, W/2, 60, 2, col)
		}
	}
	won := false
	ok := s.bout(b, func(t int) bool {
		if left--; left <= 0 {
			switch {
			case look:
				look, count, left, word = false, 0, r.In(30, 60), ""
				if f != nil {
					f.Dir = Right
				}
			case count < 3:
				word = words[count].String()
				g.Sound("tick")
				count++
				left = r.In(14, 46)
			default:
				look, left = true, r.In(60, 100)
				word = pick("Statue!", "木头人！")
				g.Sound("bang")
				if f != nil {
					f.Dir = Left
					f.emote("bang", 40)
				}
				still = 0
			}
		}
		hx, _ := s.A.Px()
		go1 := 0
		if w.steered() {
			go1, _ = w.guide(g.view.SX(hx)*2, 0, 0, 0)
			if g.In.Is(KA) {
				go1 = 1
			}
		} else if !look && (count < 3 || left > 12) {
			go1 = 1
		}
		if go1 != 0 {
			s.A.X += go1 * 190
			s.A.moved, s.A.Dir = 190, b2i(go1 < 0)
			s.A.X = max(s.A.X, from<<8)
		}
		if look {
			if still++; go1 != 0 && still > 14 { // a moment to stop is allowed
				caught++
				g.Sound("no")
				b.say(pick("Caught!", "抓到你了！"), px.Red[5])
				s.A.set = "shock"
				s.Wait(24)
				s.A.set = ""
				for hx > max(from, hx-1) && s.A.X > from<<8 && still > 0 {
					s.A.X -= 900
					still--
					s.Wait(1)
				}
				still = -60
			}
		}
		for i, k := range kids { // the others play as well
			if !look && k.X < (goal-20-i*24)<<8 {
				k.X += 120 + (t+i*40)%90
				k.moved = 120
			} else if look && still == 30+i*9 && r.P(30) {
				k.emote("sweat", 50)
			}
		}
		b.n = clamp((s.A.X>>8-from)*88/(goal-from), 0, 88)
		if hx >= goal {
			won = true
			b.n = clamp(100-caught*14, 60, 100)
			return false
		}
		return true
	})
	w.board = nil
	if won && f != nil {
		s.Do("highfive")
		g.Sound("happy")
		f.emote("sweat", 80)
	}
	if !ok {
		return -1
	}
	return b.stars()
}

// ---- Midsummer: round the fire

func roundFire(s *S) int {
	w := s.W
	line := w.here.Spot.Line
	s.Walk(150, line+18)
	s.A.Dir = Front
	return s.dance(&dance{Name: T("The songs are not counted", "没人数唱了几首"), Beats: 44, Per: 34, Set: "dance", Moves: [4]string{"jump", "hula", "spin", "clap"}, Cue: "summer", Each: func(t int) {
		if t%16 == 0 {
			w.spit(fEmber, 180+w.rnd.In(-10, 10), line+9, 30, w.rnd.In(-20, 20), 0, w.rnd.In(50, 120), 0, 90, px.Glow[1], 0)
		}
		k := t * 256 / 1770 // he goes a part of the way round it
		s.A.X = (180 - px.Cos(k)*34>>14) << 8
	}, Hit: func(q, n, all int) {
		if q > 1 {
			for range 4 {
				w.spit(fSpark, 180+w.rnd.In(-8, 8), line+9, 40, w.rnd.In(-90, 90), 0, w.rnd.In(60, 190), 5, 50, px.Glow[2], px.Glow[1])
			}
		}
	}})
}

// ---- Cat Day: in which box is the mayor?

func catBox(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+20)
	s.A.Dir = Away
	xs := []int{132, 164, 196, 228}
	var box []*prop
	for _, x := range xs {
		q := w.bring("y_carton_open", w.here, x, line+12, 0)
		box = append(box, q)
	}
	defer func() { w.dismiss(box...) }()
	shut := func(q *prop, on bool) {
		q.S = px.Get("y_carton_open")
		if on {
			q.S = px.Get("y_carton")
		}
	}
	f := w.folkOf("kernel")
	b := &bout{Name: pick("Where is the mayor?", "镇长在哪个箱子里？"), of: 12, Help: []string{"←→", pick("choose", "选箱子"), g.keyName(KA), pick("open it", "打开")}}
	right := 0
	for round := range 4 {
		at := r.N(len(box))
		for _, q := range box {
			shut(q, false)
		}
		w.board = b.paint
		if f != nil { // he jumps in
			in := false
			w.direct(f, func(q *S) {
				x := box[at].X
				q.glide(x-22, line+16, 600)
				f.Dir = Right
				q.Wait(16)
				q.leap(x, line+11, 22, 20)
				in = true
				f.Unseen = true
				for {
					q.Wait(60)
				}
			})
			s.until(400, func() bool { return in })
		}
		g.Sound("land")
		s.Wait(14)
		for _, q := range box {
			shut(q, true)
		}
		g.Sound("clap")
		s.Wait(20)
		ticks := max(12, 34-round*7)
		for range 4 + round*2 { // two of them change places
			i := r.N(len(box))
			j := (i + 1 + r.N(len(box)-1)) % len(box)
			xi, xj := box[i].X, box[j].X
			g.Sound("scrape")
			for k := 1; k <= ticks; k++ {
				e := smooth(k * 256 / ticks)
				box[i].X, box[j].X = lerp(xi, xj, e), lerp(xj, xi, e)
				arc := px.Sin(k*128/ticks) * 7 >> 14
				box[i].Y, box[j].Y = line+12+arc, line+12-arc
				if w.quits() {
					w.board = nil
					return -1
				}
				s.Wait(1)
			}
			box[i], box[j] = box[j], box[i]
			if at == i {
				at = j
			} else if at == j {
				at = i
			}
		}
		rects := make([][4]int, len(box))
		for i, q := range box {
			rects[i] = [4]int{g.view.SX(q.X)*2 - 44, g.view.SY(q.Y)*2 - 54, 88, 58}
		}
		k := s.cards(b, rects, at)
		if k < 0 {
			return -1
		}
		w.board = b.paint
		shut(box[k], false)
		if k == at {
			right++
			b.n += 3
			b.say(pick("Meow", "喵"), px.Gold[5])
			g.Sound("cat")
			s.A.set = "cheer"
		} else {
			b.say(pick("Only air", "只有空气"), px.Grey[5])
			g.Sound("no")
			s.Wait(30)
			shut(box[at], false)
		}
		if f != nil {
			x := box[at].X
			f.Unseen = false
			f.put(w.here, x, line+11)
			w.direct(f, func(q *S) {
				q.leap(x-20, line+17, 18, 18)
				f.emote([]string{"zzz", "heart"}[b2i(k == at)], 70)
				for {
					q.Wait(60)
				}
			})
		}
		s.Wait(80)
		s.A.set = ""
	}
	w.board = nil
	return [5]int{0, 1, 2, 2, 3}[right]
}

// ---- Harvest: how heavy is it?

func weighIt(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+18)
	s.A.Dir = Front
	type weight struct {
		id string
		n  int
	}
	kinds := [4]weight{{"pumpkin", 9}, {"carrot", 2}, {"strawberry", 1}, {"corn", 5}} // up, down, left, right
	n, goal, sum, tilt, over, wait := 0, 0, 0, 0, 0, 0
	var on []int
	next := func() { goal, sum, on, over = r.In(17+n*8, 32+n*9), 0, nil, 0 }
	next()
	b := &bout{Name: pick("Balance the scale", "把秤配平"), of: 9, Help: []string{g.arrows(), pick("put something on the scale", "往秤上加"), g.keyName(KA), pick("take the last one off", "拿掉最后一个")}}
	const cx, cy = W / 2, 214
	w.tiles = [4][4]int{}
	b.Draw = func(g *Game) {
		g.Panel(cx-200, cy-104, 400, 176)
		// the beam
		for i := -100; i <= 100; i += 2 {
			g.C.Rect(cx+i, (cy-50+tilt*i/100)&^1, 2, 6, px.Gold[3])
		}
		g.C.Rect(cx-3, cy-56, 6, 80, px.Gold[2])
		g.C.Rect(cx-30, cy+22, 60, 6, px.Gold[2])
		for side, x := range [2]int{cx - 100, cx + 100} {
			y := cy - 48 - tilt + side*2*tilt
			for i := range 10 {
				g.C.Rect(x-i*3, y+i*3, 2, 3, px.Gold[4])
				g.C.Rect(x+i*3, y+i*3, 2, 3, px.Gold[4])
			}
			g.C.Rect(x-34, y+30, 68, 6, px.Gold[4])
			g.C.Rect(x-28, y+36, 56, 4, px.Gold[2])
			if side == 0 {
				p := px.Get("y_bigpumpkin").F[0]
				g.C.Draw(p, x, y+30, px.Opt{W: p.W, H: p.H})
				continue
			}
			for i, k := range on {
				g.iconAt(kinds[k].id, x-24+i%5*12, y+22-i/5*12, 1, px.Opt{})
			}
		}
		for i, k := range kinds {
			x := cx - 192 + i*98
			w.tiles[i] = [4]int{x, cy + 36, 90, 28}
			g.box(x, cy+36, 90, 28, px.Wood[7])
			g.arrowNote(x+14, cy+51, i, 0)
			g.iconAt(k.id, x+42, cy+49, 1, px.Opt{})
			g.text(x+58, cy+43, num(k.n))
		}
		if over > 0 {
			g.dim(cx-190, cy-98, pick("Pumpkin "+num(n+1)+" of 3", "第 "+num(n+1)+" 个南瓜，共 3 个"))
		}
		s := pick("on the scale: ", "已经放了 ") + num(sum)
		px.Text12.Right(g.C, cx+190, cy-98, s, cDim)
	}
	defer func() { w.tiles = [4][4]int{} }()
	adds := 0
	if !s.bout(b, func(t int) bool {
		want := clamp((sum-goal)*3/2, -20, 20)
		tilt += sgn(want - tilt)
		over = 1
		if wait > 0 {
			if wait--; wait == 0 {
				if n++; n == 3 {
					n = 2
					return false
				}
				next()
				adds = 0
			}
			w.tapped()
			return true
		}
		if !w.steered() && t%36 == 20 {
			d := goal - sum
			switch {
			case d >= 9:
				w.bot = tapUp + 1
			case d >= 5:
				w.bot = tapRight + 1
			case d >= 2:
				w.bot = tapDown + 1
			default:
				w.bot = tapLeft + 1
			}
		}
		k := w.tapped()
		switch {
		case k == tapAct && len(on) > 0:
			sum -= kinds[on[len(on)-1]].n
			on = on[:len(on)-1]
			adds++
			g.Sound("pop")
		case k >= 0 && k < 4 && len(on) < 20:
			sum += kinds[k].n
			on = append(on, k)
			adds++
			g.Sound("clink")
		}
		if sum == goal {
			best := goal/9 + goal%9/5 + goal%9%5/2 + goal%9%5%2 // the largest first
			switch {
			case adds <= best+1:
				b.n += 3
				b.say(pick("Perfect", "漂亮"), px.Gold[5])
			case adds <= best+5:
				b.n += 2
				b.say(pick("Balanced", "平了"), px.Mint[4])
			default:
				b.n++
				b.say(pick("At last", "终于平了"), px.Mint[3])
			}
			g.Sound("ok")
			s.A.clip, s.A.set = nil, "cheer"
			wait = 80
		}
		return t < 60*120
	}) {
		s.A.set = ""
		return -1
	}
	s.A.set = ""
	return b.stars()
}

// ---- Programmers' Day: which line is wrong?

type broken struct {
	Head Tx
	Code []string
	Bad  int
	Why  Tx
}

var brokens = []broken{
	{T("It adds up ten numbers.", "把十个数加起来。"), []string{"sum = 0", "for i = 0 to 10:", "    sum = sum + a[i]", "print(sum)"}, 1, T("0 to 10 are eleven numbers. Everybody counts wrong here once.", "0 到 10 是十一个数，每个人都在这儿数错过一次。")},
	{T("It finds the largest number.", "找出最大的数。"), []string{"best = 0", "for x in list:", "    if x > best:", "        best = x"}, 0, T("If all numbers are below zero, zero wins without having been there.", "要是全是负数，0 就会不战而胜，可它根本没参赛。")},
	{T("It swaps two cups.", "交换两个杯子。"), []string{"a = tea", "b = coffee", "a = b", "b = a"}, 2, T("Now both of them are coffee. A third cup is needed.", "这下两杯都是咖啡了，得有第三个杯子。")},
	{T("It counts backwards.", "倒着数。"), []string{"n = 10", "while n > 0:", "    print(n)", "    n = n + 1"}, 3, T("This countdown takes for ever. The rocket is still waiting.", "这个倒数永远数不完，火箭还在等。")},
	{T("It tells whether a number is even.", "判断是不是偶数。"), []string{"r = n mod 2", "if r == 1:", "    print('even')", "else:", "    print('odd')"}, 1, T("Whoever has one left over is odd.", "除以二还剩一个的，是奇数。")},
	{T("It feeds the crab.", "喂螃蟹。"), []string{"while hungry:", "    food = food + 1", "    eat(cookie)", "    hungry = food > 0"}, 1, T("The more he eats the more there is. Please do not repair this one.", "越吃越多。这个请不要修。")},
	{T("Leap years.", "判断闰年。"), []string{"if y mod 4 == 0:", "    leap = yes", "if y mod 100 == 0:", "    leap = yes"}, 3, T("Every hundred years it is left out. Once in a while a calendar takes a rest, too.", "整百年一般不闰，日历偶尔也要休息。")},
	{T("A lamp that blinks (Verilog).", "一盏会闪的灯（Verilog）。"), []string{"always @(posedge clk) begin", "    count <= count + 1;", "    led = count[24];", "end"}, 2, T("Inside a clock, use <=. Two kinds of equals signs in one room always end in tears.", "时钟里要用 <=。两种等号住一间屋，迟早要哭。")},
	{T("Bedtime.", "该睡觉了。"), []string{"if time > 23:00:", "    tired = True", "    open(one_more_episode)", "    sleep()"}, 2, T("A classic. It has never been fixed anywhere.", "经典问题，全世界都没修好过。")},
}

func findBroken(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(150, line+15)
	s.A.Dir = Front
	s.A.set = "typehard"
	right := 0
	b := &bout{Name: pick("One line is wrong", "有一行写错了"), of: 9, Help: []string{"↑↓", pick("choose the line", "选一行"), g.keyName(KA), pick("this one", "就是它")}}
	from := r.N(len(brokens))
	for i := range 3 {
		q := &brokens[(from+i*4)%len(brokens)]
		boxes := make([][4]int, len(q.Code))
		for j := range boxes {
			boxes[j] = [4]int{170, 104 + j*22, 300, 18}
		}
		got := -1
		b.Draw = func(g *Game) {
			c := g.C
			g.box(150, 62, 340, 166, px.Ink[1])
			c.Rect(152, 64, 336, 20, px.Ink[3])
			for j, k := range []uint8{px.Red[4], px.Gold[4], px.Green[4]} {
				c.Rect(160+j*12, 71, 6, 6, k)
			}
			px.Text12.Text(c, 206, 67, q.Head.String(), px.Grey[7], -1)
			for j, l := range q.Code {
				y := boxes[j][1]
				if got >= 0 && j == q.Bad {
					c.Rect(166, y, 308, 18, px.Red[2])
				}
				px.Text12.Text(c, 160, y+2, num(j+1), px.Ink[5], -1)
				px.Text12.Text(c, 180, y+2, l, []uint8{px.Mint[4], px.Gold[5]}[b2i(len(l) > 0 && l[0] != ' ')], -1)
			}
		}
		if got = s.cards(b, boxes, q.Bad); got < 0 {
			s.A.set = ""
			return -1
		}
		w.board = b.paint
		if got == q.Bad {
			right++
			b.n += 3
			b.say(pick("Found it", "抓到了"), px.Gold[5])
			g.Sound("coin")
			w.fly(s.A, "bulb")
		} else {
			b.say(pick("That one is fine", "这行没错"), px.Grey[5])
			g.Sound("no")
		}
		s.Wait(70)
		w.board = nil
		s.Say("bolt", q.Why)
		s.Hush()
	}
	s.A.set = ""
	if right > 0 {
		w.train(Coding, right*2)
	}
	return right
}

// ---- Halloween: the costume contest

var lent = []string{"witch", "vampire", "mummy", "skeleton", "franken", "jiangshi", "sheetghost", "devil", "pumpkin", "alien", "cactus", "toast", "ragdoll", "octopus", "wolf", "notfound"}

func costumes(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	pickOf := r.shuffle(len(lent))[:4]
	boxes := make([][4]int, 4)
	for i := range boxes {
		boxes[i] = [4]int{104 + i*110, 100, 100, 132}
	}
	b := &bout{Name: pick("Who are you today?", "今天你是谁？"), Help: []string{"←→", pick("choose", "挑一套"), g.keyName(KA), pick("put it on", "穿上")}}
	b.Draw = func(g *Game) {
		for i, k := range pickOf {
			q := boxes[i]
			g.Panel(q[0], q[1], q[2], q[3])
			l := LookOf(lent[k])
			g.figure(&l.Outfit, q[0]+q[2]/2, q[1]+96, 3, [4]int{q[0] + 2, q[1] + 2, q[2] - 4, q[3] - 4}, "idle")
			px.Text12.Center(g.C, q[0], q[1]+108, q[2], l.Name.String(), cInk)
		}
	}
	k := s.cards(b, boxes, -1)
	if k < 0 {
		return -1
	}
	look := lent[pickOf[k]]
	w.board = nil
	defer w.wearing(look)()
	w.puff()
	g.Sound("magic")
	s.mount(150)
	// the light wanders over the stage; whoever strikes a pose in it is seen
	const poses = 6
	n, spot, rest, flash := 0, 0, 40, 0
	b = &bout{Name: pick("In the spotlight", "聚光灯下"), of: 3 * poses, Help: []string{g.keyName(KA), pick("strike a pose while the light is on you", "灯光照到你时摆个姿势")}}
	moves := []string{"peace", "flip", "heartarms", "proud", "spin", "wink", "bow", "robodance"}
	light := w.bring("y_lamp", w.here, 180, line-5, 0) // it hangs too high to be seen; what one sees is mist without an edge, and him
	light.Alpha = 255
	light.Then = func(v *View) {
		x, y := v.SX(spot), v.SY(line-5)
		v.Light(Glow{X: spot, Y: line - 5, R: 48, Col: px.RGB(255, 236, 190), A: 150 + flash*10, H: 44}, true, nil)
		v.later = append(v.later, func() {
			v.S.Shaft(x-6, -10, 12, 26+flash*5, x-30, y+10, 60, 76+flash*9, px.RGB(255, 240, 204), v.T, 9999)
		})
	}
	defer w.dismiss(light)
	phase := r.N(256)
	ok := s.bout(b, func(t int) bool {
		phase += 2 + n/3
		hx, _ := s.A.Px()
		spot = 180 + px.Sin(phase)*62>>14 + px.Sin(phase*2+30)*14>>14
		flash = max(0, flash-1)
		if t%60 == 0 && rest <= 0 {
			w.noise(s.A, "step")
		}
		if rest > 0 {
			if rest--; rest == 0 {
				s.A.set = ""
				if n >= poses {
					return false
				}
			} else if rest < 60 && n < poses && n > 0 { // on to another place on the stage
				to := 140 + n*37%80
				if abs(hx-to) > 2 {
					s.A.X += sgn(to-hx) * 260
					s.A.moved, s.A.Dir, s.A.set = 260, b2i(to < hx), ""
				} else {
					s.A.Dir = Front
				}
			}
			w.tapped()
			return true
		}
		s.A.Dir = Front
		d := abs(spot - hx)
		if !w.steered() && d < 14 && r.P(10) {
			w.bot = tapAct + 1
		}
		if w.tapped() >= 0 {
			q := 0
			switch {
			case d <= 9:
				q = 3
				b.say(pick("What a pose!", "这姿势绝了"), px.Gold[5])
			case d <= 22:
				q = 2
				b.say(pick("Good", "不错"), px.Mint[4])
			default:
				b.say(pick("In the dark", "没照到"), px.Grey[5])
			}
			b.n += q
			n++
			s.A.clip, s.A.set = nil, One(r, moves)
			rest = 110
			if q > 0 {
				flash = 8
				g.flash = 70
				g.Sound("shutter")
				w.cheers(200)
			}
		}
		return true
	})
	if !ok {
		return -1
	}
	spot, _ = s.A.Px()
	// the jury
	jury := []string{"hoot", "lumi", "kernel"}
	marks := [3]int{}
	for i, id := range jury {
		marks[i] = clamp(4+b.n*5/b.of+hash(len(look)*7+int(look[0]), i, int(id[0]))%3, 1, 10)
	}
	shown := 0
	w.board = func(g *Game) {
		for i := range shown {
			x := W/2 - 90 + i*90
			g.Panel(x-26, 70, 52, 56)
			g.huge(num(marks[i]), x, 82, 2, px.Red[3])
			px.Text12.Center(g.C, x-40, 130, 80, folkByID(jury[i]).Name.String(), px.Wood[8])
		}
	}
	for shown < 3 {
		s.Wait(34)
		shown++
		g.Sound("drum")
	}
	s.Wait(110)
	w.board = nil
	return b.stars()
}

// ---- Big Sale: the right things from the belt

func rushSale(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+15)
	s.A.Dir = Front
	goods := []string{"coffee", "book", "gift", "cookies", "record", "cloth", "teacup", "corn", "icecream", "firework", "burger", "soda"}
	type item struct {
		x, k, t int
		got     bool
	}
	var belt []*item
	var list [3]int
	fill := func(i int) {
		for {
			k := r.N(len(goods))
			if !slices.Contains(list[:], k) {
				list[i] = k
				return
			}
		}
	}
	list = [3]int{-1, -1, -1}
	for i := range list {
		fill(i)
	}
	wait, bump := 0, 0
	b := &bout{Name: pick("Only what is on the list", "只抢清单上的"), of: 14, all: 60 * 42, Help: []string{g.keyName(KA), pick("grab what is in the ring", "东西进圈时抢下来")}}
	const by = H - 96
	b.Draw = func(g *Game) {
		c := g.C
		g.Panel(24, 96, 96, 118)
		g.text(40, 104, pick("Wanted", "清单"))
		for i, k := range list {
			g.iconAt(goods[k], 56, 136+i*28, 2, px.Opt{})
			px.Text12.Text(c, 76, 129+i*28, nameOf(goods[k]), cDim, 5)
		}
		c.Rect(0, by+18, W, 22, px.Ink[2])
		c.Rect(0, by+18, W, 2, px.Ink[4])
		for x := -(g.T * 2 % 32); x < W; x += 32 {
			c.Rect(x, by+24, 16, 10, px.Ink[3])
		}
		for _, q := range belt {
			y := by
			if q.got {
				y -= (g.T - q.t) * 5
				if y < 0 {
					continue
				}
			}
			g.iconAt(goods[q.k], q.x>>8, y, 2, px.Opt{})
		}
		o := bump / 2
		g.rim(W/2, by, 28+o, 28+o, 4, px.Orange[3])
	}
	if !s.bout(b, func(t int) bool {
		bump = max(0, bump-1)
		if wait--; wait <= 0 {
			k := r.N(len(goods))
			if r.P(46) {
				k = list[r.N(3)]
			}
			belt = append(belt, &item{x: (W + 24) << 8, k: k})
			wait = max(26, 46-t/110)
		}
		var in *item
		n := 0
		for _, q := range belt {
			if !q.got {
				q.x -= 480 + t/9
			}
			if abs(q.x>>8-W/2) < 28 && !q.got && (in == nil || abs(q.x>>8-W/2) < abs(in.x>>8-W/2)) {
				in = q
			}
			if q.x > -40<<8 && (!q.got || g.T-q.t < 60) {
				belt[n] = q
				n++
			}
		}
		belt = belt[:n]
		if !w.steered() && in != nil && abs(in.x>>8-W/2) < 8 && slices.Contains(list[:], in.k) && r.P(60) {
			w.bot = tapAct + 1
		}
		if w.tapped() >= 0 {
			bump = 8
			if in == nil {
				g.Sound("tick")
				return true
			}
			in.got, in.t = true, g.T
			if i := slices.Index(list[:], in.k); i >= 0 {
				b.n++
				b.say(pick("Got it", "抢到了"), px.Gold[5])
				g.Sound("coin")
				s.A.clip, s.A.set = nil, "give"
				fill(i)
			} else {
				b.n = max(0, b.n-1)
				b.say(pick("Who needs that?", "这谁要啊"), px.Grey[5])
				g.Sound("no")
				s.A.clip, s.A.set = nil, "facepalm"
			}
		}
		return true
	}) {
		s.A.set = ""
		return -1
	}
	s.A.set = ""
	return b.stars()
}

// ---- First Snow

func buildSnowman(s *S) int {
	w := s.W
	g := w.g
	line := w.here.Spot.Line
	s.Walk(150, line+16)
	s.A.Dir = Right
	sizes := [3]int{44, 32, 23} // half the width of the balls, from the lowest to the head
	var made [3]int
	n, size, wait, held := 0, 8, 30, false
	b := &bout{Name: pick("Three balls make a person", "三个球堆成一个人"), of: 9, Help: []string{g.keyName(KA), pick("hold to roll, let go when the ball fills the ring", "按住滚雪球，和圈一样大时松开")}}
	const cx, by = W/2 + 30, 268
	b.Draw = func(g *Game) {
		y := by
		for i := range n {
			g.blob(cx, y-made[i], made[i], made[i], px.Grey[6])
			g.blob(cx-2, y-made[i]-2, made[i]-3, made[i]-3, px.Grey[7])
			y -= made[i]*2 - 8
		}
		if n < 3 {
			x := cx - 120
			g.blob(x+px.Sin(g.T*b2i(held)*6)*4>>14, by-size, size, size, px.Grey[7])
			g.rim(x, by-sizes[n], sizes[n]+3, sizes[n]+3, 4, px.Orange[3])
		}
	}
	if !s.bout(b, func(t int) bool {
		if wait > 0 {
			if wait--; wait == 0 && n == 3 {
				return false
			}
			return true
		}
		goal := sizes[n]
		down := w.steered() && (g.In.Is(KA) || g.In.MHeld&1 != 0) || !w.steered() && size < goal+w.rnd.In(-2, 3)
		if down {
			held = true
			if t%(4-n/2) == 0 {
				size++
			}
			s.A.set = "push"
			if t%12 == 0 {
				g.Sound("step_snow")
			}
			if size < goal+16 {
				return true
			}
		}
		if !held {
			return true
		}
		q := 1
		switch d := abs(size - goal); {
		case d <= 2:
			q = 3
			b.say(pick("Perfect", "漂亮"), px.Gold[5])
		case d <= 6:
			q = 2
			b.say(pick("Good", "不错"), px.Mint[4])
		default:
			b.say(pick("It has character", "很有个性"), px.Grey[5])
		}
		b.n += q
		made[n] = size
		n++
		size, held, wait = 8, false, 40
		s.A.set = ""
		g.Sound("land")
		return true
	}) {
		s.A.set = ""
		return -1
	}
	hats := []string{"wool", "chef", "crown", "propeller", "straw"}
	boxes := make([][4]int, len(hats))
	for i := range boxes {
		boxes[i] = [4]int{150 + i*70, 60, 60, 44}
	}
	old := b.Draw
	b2 := &bout{Name: pick("It needs a hat", "还缺一顶帽子"), Help: []string{"←→", pick("choose", "挑一顶"), g.keyName(KA), pick("this one", "就它了")}}
	b2.Draw = func(g *Game) {
		old(g)
		for i, h := range hats {
			q := boxes[i]
			g.shadeBox(q[0], q[1], q[2], q[3])
			g.pic(px.Get("z_hat_" + h).F[0], q[0]+q[2]/2, q[1]+q[3]/2, 4, px.Opt{})
		}
	}
	k := s.cards(b2, boxes, -1)
	w.board = nil
	if k < 0 {
		k = 0
	}
	w.Flags["snowman"] = 1 + k + 10*clamp((made[0]-36)/4, 0, 3)
	w.g.Sound("happy")
	w.setFairGround(w.festal)
	s.Do("proud")
	return b.stars()
}

// snowPerson draws hat, face and scarf on the plain body; Data tells which hat.
func snowPerson(v *View, t *Thing) {
	hats := []string{"wool", "chef", "crown", "propeller", "straw"}
	x, y := t.X, t.Y
	v.Dot(x-2, y-14, 1, 1, px.Ink[1])
	v.Dot(x+2, y-14, 1, 1, px.Ink[1])
	v.Dot(x, y-13, 3, 1, px.Orange[3])
	v.Dot(x-4, y-10, 9, 2, px.Red[3])
	v.Dot(x+2, y-9, 2, 3, px.Red[3])
	p := *px.Get("z_hat_" + hats[clamp(t.Data%10-1, 0, len(hats)-1)]).F[0]
	p.AX, p.AY = p.W/2, p.H
	v.Put(&p, x, y-16, px.Opt{Lit: 80})
}

// ---- Winter Solstice: four lanterns through the longest night

func fourLamps(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	if w.Daily["vote"] == 0 {
		w.Daily["vote"] = 1
		k := s.pick("kernel", pick("First the vote, as every year: dumplings or sweet balls?", "先投票，年年如此：冬至吃饺子还是汤圆？"), -1, pick("Dumplings", "饺子"), pick("Sweet balls", "汤圆"))
		w.g.Sound("page")
		s.Say("kernel", T("Counted. "+[2]string{"Dumplings", "Sweet balls"}[clamp(k, 0, 1)]+": one more vote. Result: a tie, as every year. Both, then.", "计票完毕，"+[2]string{"饺子", "汤圆"}[clamp(k, 0, 1)]+"多了一票。结果：平局，年年平局。那就都吃。"))
		s.Hush()
	}
	line := w.here.Spot.Line
	s.Walk(180, line+16)
	s.A.Dir = Front
	var l []int
	at, lit, litT, wait, mine, longest := 0, -1, 0, 50, false, 0
	b := &bout{Name: pick("Keep the light going", "把光传下去"), of: 7, Help: []string{g.arrows(), pick("light them in the same order", "按同样的顺序点亮")}}
	pos := [4][2]int{{W / 2, 86}, {W / 2, 206}, {W/2 - 96, 146}, {W/2 + 96, 146}}
	b.Draw = func(g *Game) {
		for i, q := range pos {
			on := i == lit
			k := arrowCols[i][0]
			w.tiles[i] = [4]int{q[0] - 34, q[1] - 34, 68, 68}
			if on {
				k = arrowCols[i][1]
				for d := 46; d > 26; d -= 6 {
					g.C.Glaze(q[0]-d, q[1]-d, 2*d, 2*d, px.Pal[k]&0xFFFFFF, 26)
				}
			}
			g.C.Rect(q[0]-1, q[1]-44, 2, 14, px.Wood[3])
			g.block(q[0]-26, q[1]-28, 52, 56, cEdge, 4, 2, 1)
			g.block(q[0]-24, q[1]-26, 48, 52, k, 4, 2, 1)
			g.C.Rect(q[0]-14, q[1]-30, 28, 4, px.Gold[3])
			g.C.Rect(q[0]-14, q[1]+26, 28, 4, px.Gold[3])
			g.C.Rect(q[0]-1, q[1]+30, 2, 12, px.Red[4])
			g.arrowNote(q[0], q[1]+2, i, 0)
		}
	}
	defer func() { w.tiles = [4][4]int{} }()
	show := func(k int) {
		lit, litT = k, 22
		g.Sound("pluck" + num([]int{12, 0, 4, 7}[k]))
	}
	if !s.bout(b, func(t int) bool {
		if litT > 0 {
			if litT--; litT == 0 {
				lit = -1
			}
		}
		if wait > 0 {
			wait--
			w.tapped()
			return true
		}
		if !mine { // the row is shown, one longer every time
			if at == 0 {
				l = append(l, r.N(4))
			}
			if at < len(l) {
				show(l[at])
				at++
				wait = max(24, 42-len(l)*2)
				return true
			}
			mine, at = true, 0
			b.say(pick("Now you", "到你了"), px.Wood[8])
			return true
		}
		if !w.steered() && t%26 == 0 {
			w.bot = l[at] + 1
			if r.P(3+2*len(l)) && !w.sure() {
				w.bot = 1 + r.N(4)
			}
		}
		k := w.tapped()
		if k < 0 || k == tapAct {
			return true
		}
		show(k)
		s.A.clip, s.A.set = nil, []string{"cheer", "squat", "wave", "wave2"}[k]
		if k != l[at] {
			b.say(pick("It has gone out", "灯灭了"), px.Grey[5])
			g.Sound("no")
			wait = 30
			return false
		}
		if at++; at == len(l) {
			longest = len(l)
			b.n = longest
			mine, at, wait = false, 0, 50
			if longest >= b.of {
				g.Sound("fanfare")
				return false
			}
			b.say(pick("Good", "不错"), px.Mint[4])
		}
		return true
	}) {
		s.A.set = ""
		return -1
	}
	s.Wait(40)
	s.A.set = ""
	return b.stars()
}

// ---- the day he came

func memories(s *S) int {
	w, r := s.W, s.W.rnd
	right := 0
	type quiz struct {
		Q Tx
		N int
		U Tx
	}
	years := max(1, w.Clock.Today().Y-w.Clock.dateOf(w.Flags["since"]-1).Y)
	l := []quiz{
		{T("How many days have we known each other?", "我们认识多少天了？"), w.Clock.Day() - w.Flags["since"] + 2, T(" days", " 天")},
		{T("How many fish have you talked into coming along?", "你一共说服了多少条鱼跟你走？"), w.Count["fish"], T(" fish", " 条")},
		{T("How often have you slept in that bed?", "那张床你睡过多少回？"), w.Count["slept"], T(" times", " 回")},
		{T("How many friends have you made here?", "你在这儿交了几个朋友？"), w.friendsMet(), T("", " 个")},
		{T("How many pictures are in the album?", "相册里有多少张照片？"), len(w.Album), T(" pictures", " 张")},
	}
	o := r.shuffle(len(l))
	for i := range 3 {
		q := l[o[i]]
		k := []int{q.N, q.N + max(2, q.N/3) + r.N(4), max(0, q.N-max(1, q.N/4)-r.N(3))}
		if k[2] == k[0] {
			k[2] = q.N + max(7, q.N/2) + 5
		}
		p := r.shuffle(3)
		names, at := make([]string, 3), 0
		for j, m := range p {
			names[j] = num(k[m]) + q.U.String()
			if m == 0 {
				at = j
			}
		}
		if s.pick("moss", q.Q.String(), at, names...) == at {
			right++
			w.g.Sound("ok")
			s.A.sign, s.A.signT = "heart", 60
			s.Say("moss", One(r, []Tx{T("Exactly. I counted too, slowly.", "没错，我也数了，数得很慢。"), T("Right. You were there, after all.", "对，毕竟你在场。")}))
		} else {
			w.g.Sound("pop")
			s.Say("moss", T("It was "+names[at]+". It felt like that to me as well.", "是"+names[at]+"。不过我也觉得像你说的那样。"))
		}
	}
	s.Say("moss", T(num(years)+pick(" year", "")+". On the first evening the light in the little house went on, and nobody asked why. We were just glad.", "第 "+num(years)+" 年了。第一天晚上，小屋的灯亮了，谁也没问为什么，大家就是高兴。"))
	s.Hush()
	s.stepBack(true)
	s.A.set = "heartarms"
	for i := range 6 {
		w.rocket(60+i*48, w.here.Spot.Line-2, []string{"heart", "", "crab", "ring", "heart", "star"}[i])
		s.Wait(24)
	}
	s.Wait(150)
	s.A.set = ""
	s.stepBack(false)
	return max(1, right)
}

func (w *World) friendsMet() (n int) {
	for _, f := range w.Friends {
		n += b2i(f.Met)
	}
	return
}
