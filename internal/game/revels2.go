package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The plays of the feasts that follow the moon, and of spring.

// blob is a disc in steps of two pixels.
func (g *Game) blob(x, y, rx, ry int, k uint8) {
	for j := -ry &^ 1; j < ry; j += 2 {
		w := isqrt(max(0, rx*rx-(j+1)*(j+1)*rx*rx/max(1, ry*ry))) &^ 1
		g.C.Rect(x-w, y+j, 2*w, 2, k)
	}
}

// rim is the edge of a disc, th pixels wide.
func (g *Game) rim(x, y, rx, ry, th int, k uint8) {
	for j := -ry &^ 1; j < ry; j += 2 {
		w := isqrt(max(0, rx*rx-(j+1)*(j+1)*rx*rx/max(1, ry*ry))) &^ 1
		in := 0
		if q := (rx-th)*(rx-th) - (j+1)*(j+1)*(rx-th)*(rx-th)/max(1, (ry-th)*(ry-th)); q > 0 && ry > th {
			in = isqrt(q) &^ 1
		}
		g.C.Rect(x-w, y+j, w-in, 2, k)
		g.C.Rect(x+in, y+j, w-in, 2, k)
	}
}

// ---- Chinese New Year's Eve: dumplings

func (g *Game) dumpling(x, y, n int) {
	g.blob(x, y+2*n, 9*n, 5*n, cEdge)
	g.blob(x, y, 9*n, 5*n, px.Wood[8])
	g.C.Rect(x-7*n, y+2*n, 14*n, 2*n, px.Wood[7])
	for i := -2; i <= 2; i++ {
		g.C.Rect(x+i*3*n-n/2, y-4*n+abs(i)*n/2, n, 3*n, px.Wood[6])
	}
}

func foldDumplings(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(174, line+15)
	s.A.Dir = Front
	const most = 10
	coin := r.In(3, most-1)
	n, size, at, shut := 0, 0, 0, 0
	b := &bout{Name: pick("Ten dumplings", "包十个饺子"), of: 3 * most, Help: []string{g.keyName(KA), pick("pinch it shut when the ring touches the edge", "光圈碰到饺子皮的边时捏一下")}}
	const cx, cy, rad = W / 2, 262, 38
	b.Draw = func(g *Game) {
		g.Panel(cx-170, cy-54, 340, 104)
		g.block(cx-160, cy-44, 320, 82, px.Wood[5], 1)
		for i := range 5 {
			g.C.Rect(cx-156, cy-36+i*16, 312, 2, px.Wood[4])
		}
		for i := range n {
			g.dumpling(cx+64+i%4*26, cy-26+i/4*24, 1)
		}
		if n >= most {
			return
		}
		if shut > 0 {
			g.dumpling(cx, cy, 4)
			return
		}
		g.blob(cx, cy, rad, rad*3/4, px.Wood[6])
		g.blob(cx, cy, rad-4, rad*3/4-4, px.Wood[8])
		g.blob(cx, cy, 14, 10, px.Red[5])
		g.blob(cx-4, cy-3, 5, 3, px.Green[4])
		if n == coin {
			g.sprite("z_coin", cx, cy-2-max(0, 24-(at-size)/3), px.Opt{})
		}
		g.rim(cx, cy, size, size*3/4, 4, px.Gold[4])
	}
	pace := 0
	if !s.bout(b, func(t int) bool {
		w.swayAll(t, 64, 2)
		if shut > 0 {
			if shut--; shut == 0 {
				if n++; n >= most {
					return false
				}
			}
			w.tapped()
			size = 0
			return true
		}
		if size == 0 {
			size, at, pace = 92, 92, 150+n*16+r.N(40)
		}
		size -= pace >> 8
		if (t*97)&255 < pace&255 {
			size--
		}
		slip := r.In(-3, 3)
		if n%4 == 3 && !w.sure() {
			slip = 9
		}
		if !w.steered() && size <= rad+slip {
			w.bot = tapAct + 1
		}
		k := w.tapped()
		d := abs(size - rad)
		switch {
		case k >= 0 && d <= 4:
			b.n += 3
			b.say(pick("Perfect", "漂亮"), px.Gold[5])
			g.Sound("ok")
			s.A.clip, s.A.set = nil, "clap"
			shut = 26
		case k >= 0 && d <= 12:
			b.n += 2
			b.say(pick("Good", "不错"), px.Mint[4])
			g.Sound("pick")
			shut = 26
		case k >= 0 || size < 8:
			b.say(pick("That one leaks", "露馅了"), px.Grey[5])
			g.Sound("splash")
			b.n++
			shut = 30
		}
		return true
	}) {
		return -1
	}
	// one of them has a coin in it; whoever has watched knows which
	order := []int{coin, (coin + r.In(1, 3)) % most, (coin + r.In(5, 8)) % most}
	slices.Sort(order)
	names, right := make([]string, 3), 0
	for i, k := range order {
		names[i] = pick("Number "+num(k+1), "第 "+num(k+1)+" 个")
		if k == coin {
			right = i
		}
	}
	w.board = nil
	if s.pick("pagu", pick("They are done. One of them has a coin in it. Which one do you take?", "煮好了。有一个里面包了硬币，你挑哪个？"), right, names...) == right {
		s.A.hold, s.A.holdT = "dumplings", 60
		s.Do("eat")
		w.g.Sound("coin")
		w.fly(s.A, "stars")
		s.Say("hero", T("Clink. That was a tooth or good luck.", "咔。不是牙，就是好运。"))
		if w.Daily["coin"] == 0 {
			w.Daily["coin"] = 1
			w.earn(88)
			w.buff("luck")
		}
	} else {
		s.A.hold, s.A.holdT = "dumplings", 60
		s.Do("eat")
		s.Say("pagu", T("Cabbage. Also a kind of luck. The coin was in number "+num(coin+1)+".", "白菜馅，也算一种福气。硬币在第 "+num(coin+1)+" 个里。"))
	}
	s.Hush()
	return b.stars()
}

// ---- Spring Festival: a lion with six legs

func lionDance(s *S) int {
	w := s.W
	line := w.here.Spot.Line
	defer w.wearing("liondance")()
	s.mount(184)
	if f := w.folkOf("pip"); f != nil { // the hind legs
		w.direct(f, func(q *S) {
			q.glide(168, line-7, 420)
			for t := 0; ; t++ {
				hx, _ := w.hero.Px()
				f.X += clamp((hx-15)<<8-f.X, -300, 300)
				f.Dir = Right
				f.hop = px.Sin(t%30*64/15) * 5 >> 14
				q.Wait(1)
			}
		})
	}
	n := s.dance(&dance{Name: T("A lion with six legs", "六条腿的狮子"), Beats: 40, Per: 30, Set: "dance2", Moves: [4]string{"jump", "stomp", "shake", "nod"}, Cue: "lion", Hit: func(q, n, all int) {
		if q > 1 && n%6 == 0 {
			for range 6 {
				w.spit(fPaper, 128+w.rnd.N(2)*104, line+3, 30, w.rnd.In(-90, 90), 0, w.rnd.In(20, 160), 5, 60, One(w.rnd, []uint8{px.Red[4], px.Red[5], px.Gold[4]}), 0)
			}
			w.g.Sound("crack")
		}
	}})
	if n < 0 {
		return n
	}
	if w.Daily["packets"] == 0 {
		w.Daily["packets"] = 1
		for i, l := range []struct {
			Who string
			T   Tx
		}{{"pagu", T("Much luck, many customers!", "恭喜发财，生意兴隆！")}, {"moss", T("Health. And time, lots of it.", "身体健康，慢慢长大。")}, {"hoot", T("May your nights be long and dark. That is a compliment.", "愿你夜夜都又长又黑，这是夸你。")}} {
			if a := w.actorOf(l.Who); a != nil {
				a.speak(l.T, w.Name)
				w.fly(a, "stars")
			}
			s.Wait(70 + i*10)
			w.give("redpacket", 1, 2)
		}
		s.Wait(60)
	}
	return n
}

// ---- Lantern Festival: riddles on lanterns

// hangRiddles hangs the lanterns that carry one.
func (w *World) hangRiddles(p *Place, line int) {
	for _, x := range []int{66, 104, 142, 218, 256, 294} {
		t := &Thing{S: px.Get("y_lantern_paper"), X: x, Y: line + 6, Lift: 26, Tag: "riddle", Phase: x, block: []int{0, 0, 0, 0}}
		t.Pane = func(v *View, t *Thing) {
			v.Dot(t.X, t.Y-t.Lift-24, 1, 16, px.Wood[2])
			v.Dot(t.X-1, t.Y-t.Lift+2, 3, 5, px.Wood[8])
			v.Dot(t.X, t.Y-t.Lift+3, 1, 3, px.Red[3])
		}
		p.Things = append(p.Things, t)
	}
}

func guessLanterns(s *S) int {
	w, r := s.W, s.W.rnd
	line := w.here.Spot.Line
	var l []*Thing
	for _, t := range w.here.Things {
		if t.Tag == "riddle" {
			t.Hidden = false
			l = append(l, t)
		}
	}
	if len(l) == 0 {
		w.hangRiddles(w.here, line)
		return guessLanterns(s)
	}
	at, right := r.N(len(riddleList)), 0
	for i := range 4 {
		t := l[i*len(l)/4]
		s.Walk(t.X-12, line+13)
		s.A.Dir = Right
		s.Do("lookup")
		q := &riddleList[(at+i*5)%len(riddleList)]
		k := s.pick("hoot", q.Q.String(), q.Right, q.A[0].String(), q.A[1].String(), q.A[2].String())
		s.Hush()
		if k == q.Right {
			right++
			w.g.Sound("ok")
			s.A.set = "cheer"
			t.Hidden = true
			w.skyLantern(t.X, t.Y)
			s.Wait(60)
			s.A.set = ""
		} else {
			w.g.Sound("no")
			s.A.sign, s.A.signT = "query", 60
			s.Say("hoot", T("No: "+q.A[q.Right].En+". This one stays down here and thinks about it.", "不对，是"+q.A[q.Right].Zh+"。这盏先留在下面想想。"))
			s.Hush()
		}
	}
	s.Walk(180, line+14)
	s.A.Dir = Away
	s.stepBack(true)
	s.A.set = "stargaze"
	for i := range 14 {
		w.skyLantern(30+i*89%300, line+3+i%4*3)
		s.Wait(22)
	}
	s.Wait(220)
	s.A.set = ""
	s.stepBack(false)
	return [5]int{0, 1, 2, 2, 3}[right]
}

// ---- Dragon Boat Festival: a race on the lake, there and back

type racer struct {
	*prop
	pos, v int // 1/256 of a pixel along the course
	crew   []*Folk
	skill  int
}

func boatRace(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	hx, hy := s.A.Px()
	const x0, x1 = 356, 612
	lanes := [3]int{936, 980, 1024}
	var boats [3]*racer
	var hidden []*Thing
	s.Hush()
	g.Turn(turnTilt, "", true, func() {
		w.goTo("land", x0-20, lanes[1], Right)
		for _, t := range w.land.Things {
			if t.S.Name == "y_boat" {
				t.Hidden = true
				hidden = append(hidden, t)
			}
		}
		crew := [3][]string{{"moss", "pagu", "hoot"}, {"fern", "pip"}, {"bolt", "otto", "null"}}
		maps := [3]*px.Map{px.Swap(px.Green, px.Blue), nil, px.Swap(px.Green, px.Purple)}
		for i := range boats {
			q := w.bring("y_dragonboat", w.land, x0, lanes[i], 0)
			q.Low, q.Map = 3, maps[i]
			boats[i] = &racer{prop: q, skill: [3]int{64, 0, 74}[i]}
			for _, id := range crew[i] {
				if f := w.folkOf(id); f != nil {
					boats[i].crew = append(boats[i].crew, f)
					w.direct(f, func(s *S) {
						for {
							s.Wait(60)
						}
					})
				}
			}
		}
	})
	seatAll := func(t int) {
		for i, b := range boats {
			b.Flip = b.pos >= (x1-x0)<<8
			at := b.pos
			if b.Flip {
				at = 2*(x1-x0)<<8 - b.pos
			}
			b.X = x0 + at>>8
			dir := 1
			if b.Flip {
				dir = -1
			}
			rock := px.Sin(t*2+i*80) >> 14
			for k, f := range b.crew {
				f.X, f.Y = (b.X+dir*(k*20-26+b2i(i == 1)*20*b2i(k > 0)))<<8, (b.Y-1)<<8
				f.Z, f.Dir = 7+rock, b2i(b.Flip)
			}
			if i == 1 {
				s.A.X, s.A.Y, s.A.Z = b.X<<8, (b.Y-1)<<8, 7+rock
				s.A.Dir = b2i(b.Flip)
				w.camTo = &[2]int{b.X, b.Y + 16} // room for the drum
			}
		}
	}
	defer func() {
		for _, t := range hidden {
			t.Hidden = false
		}
		for _, b := range boats {
			if b != nil {
				w.dismiss(b.prop)
			}
		}
	}()
	s.Wait(2)
	for w.g.tilt != nil {
		seatAll(0)
		s.Wait(1)
	}
	const per = 40
	w.cue = "silence" // the drum is all the music that they need
	defer func() { w.cue = "" }()
	size, glow, drumT := 0, 0, 0
	b := &bout{Name: pick("There and back", "划过去，再划回来"), Help: []string{g.keyName(KA), pick("pull when the ring meets the drum", "光圈碰到鼓边时划一桨")}}
	const cx, cy, rad = W / 2, H - 62, 20
	b.Draw = func(g *Game) {
		g.shadeBox(cx-150, cy-32, 300, 64)
		g.blob(cx, cy, rad+2, rad+2, cEdge)
		g.blob(cx, cy, rad, rad, px.Red[3])
		g.blob(cx, cy, rad-6, rad-6, [2]uint8{px.Wood[7], px.Gold[5]}[b2i(glow > 0)])
		if size > 6 {
			g.rim(cx, cy, size, size, 4, px.Gold[4])
		}
		for i, q := range boats { // how far everybody is
			for k := range 2 {
				x := []int{cx - 138, cx + 42}[k]
				g.C.Rect(x, cy-14+i*12, 96, 4, px.Ink[2])
				p := clamp(q.pos*96/((x1-x0)<<8)-k*96, 0, 96)
				g.C.Rect(x, cy-14+i*12, p, 4, []uint8{px.Blue[4], px.Green[4], px.Purple[3]}[i])
			}
		}
	}
	rank, done := 0, 0
	stroke := func(q *racer, power int) {
		q.v += power
		for k := range 3 {
			w.spit(fDrop, q.X-30+k*26, q.Y+4, 3, r.In(-60, 60), 0, r.In(40, 110), 9, 26, px.Water[5], 0)
		}
		w.spit(fRing, q.X-44+r.N(80), q.Y+3, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
	}
	ok := s.bout(b, func(t int) bool {
		glow = max(0, glow-1)
		if t < 60 { // the start
			if t == 58 {
				b.say(pick("Go!", "划！"), px.Gold[5])
				g.Sound("fanfare")
			}
			seatAll(t)
			w.tapped()
			return true
		}
		k := (t - 60) % per
		size = rad + (per-k)*3/2 - 2
		if k == 0 {
			g.Sound("drum")
			drumT = 0
			for i, q := range boats {
				if i != 1 {
					stroke(q, 96+r.N(40)*q.skill/64)
				}
			}
		}
		near := min(k, per-k)
		if !w.steered() && k == per-1-r.N(3) && (r.P(86) || w.sure()) {
			w.bot = tapAct + 1
		}
		if w.tapped() >= 0 && drumT == 0 {
			drumT = 1
			switch {
			case near <= 4:
				stroke(boats[1], 150)
				b.say(pick("Perfect", "漂亮"), px.Gold[5])
				glow = 8
			case near <= 9:
				stroke(boats[1], 112)
				b.say(pick("Good", "不错"), px.Mint[4])
			default:
				stroke(boats[1], 40)
				b.say(pick("Out of time", "没踩上点"), px.Grey[5])
			}
			g.Sound("splash")
			s.A.clip, s.A.set = nil, "paddle"
		}
		if k == per/2 { // the next stroke is allowed
			drumT = 0
		}
		for i, q := range boats {
			if q.pos >= 2*(x1-x0)<<8 {
				continue
			}
			q.pos += q.v
			q.v -= q.v/26 + 1
			q.v = max(0, q.v)
			if q.pos >= 2*(x1-x0)<<8 {
				done++
				if i == 1 {
					rank = done
				}
			}
		}
		seatAll(t)
		return rank == 0 && t < 60*70
	})
	w.board = nil
	if ok {
		if rank == 1 {
			g.Sound("fanfare")
			w.fly(s.A, "confetti")
		}
		s.A.set = "cheer"
		for t := range 100 {
			seatAll(t)
			s.Wait(1)
		}
	}
	s.A.set, s.A.Z = "", 0
	g.Turn(turnTilt, "", false, func() {
		w.camTo = nil
		w.loose()
		w.goTo("fair", hx, hy, Front)
	})
	s.Wait(2)
	s.settle()
	if !ok {
		return -1
	}
	return clamp(4-max(1, rank), 1, 3)
}

// ---- Qixi: a bridge of magpies

func magpieBridge(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+14)
	s.A.Dir = Away
	s.stepBack(true)
	s.A.set = "stargaze"
	const gaps = 9
	const x0, step = W/2 - 160, 40
	arch := func(i int) (int, int) { d := i - gaps/2; return x0 + i*step, 118 + d*d*3/2 }
	type bird struct{ x, y, v, to, t int } // to: -1 flies past, the gap it goes to, or -2: it has been used
	var full [gaps]bool
	birds := []*bird{}
	left, wait, meet := 16, 20, 0
	b := &bout{Name: pick("A bridge of magpies", "搭一座鹊桥"), of: gaps, Help: []string{g.keyName(KA), pick("call a bird down when it is over a gap", "喜鹊飞到缺口上方时叫它下来")}}
	pic := px.Get("y_magpie")
	star := func(g *Game, x, y int, k uint8) {
		tw := px.Sin(g.T*5) * 3 >> 14
		g.C.Rect(x-1, y-9-tw, 2, 18+2*tw, k)
		g.C.Rect(x-9-tw, y-1, 18+2*tw, 2, k)
		g.blob(x, y, 5, 5, k)
		g.blob(x, y, 3, 3, px.Glow[9])
	}
	b.Draw = func(g *Game) {
		for i := range gaps {
			x, y := arch(i)
			if full[i] {
				g.pic(pic.F[g.T/16&1], x, y+g.T/20%2, 2, px.Opt{})
			} else {
				g.C.Rect(x-10, y+4, 20, 2, px.Indigo[4])
				g.C.Rect(x-10, y+2, 2, 2, px.Indigo[4])
				g.C.Rect(x+8, y+2, 2, 2, px.Indigo[4])
			}
		}
		k := smooth(min(256, meet*2))
		ax, ay := arch(0)
		bx, by := arch(gaps - 1)
		mx, my := arch(gaps / 2)
		star(g, lerp(ax-34, mx-14, k), lerp(ay, my-16, k), px.Glow[5])
		star(g, lerp(bx+34, mx+14, k), lerp(by, my-16, k), px.Glow[8])
		for _, q := range birds {
			g.pic(pic.F[g.T/6&1], q.x>>8, q.y>>8, 2, px.Opt{})
		}
		px.Text12.Outlined(g.C, W/2+124, 12, pick("birds ", "喜鹊 ")+num(left), px.Wood[8], cEdge)
	}
	ok := s.bout(b, func(t int) bool {
		if wait--; wait <= 0 && left > 0 && len(birds) < 3 {
			left--
			birds = append(birds, &bird{x: -20 << 8, y: (62 + r.N(3)*8) << 8, v: r.In(420, 620) + t/8, to: -1})
			wait = r.In(50, 90)
		}
		tap := w.tapped() >= 0
		var best *bird
		for _, q := range birds {
			if q.to == -1 && (best == nil || q.x > best.x) && q.x>>8 < x0+gaps*step {
				best = q
			}
		}
		if best != nil {
			i := clamp((best.x>>8-x0+step/2)/step, 0, gaps-1)
			x, _ := arch(i)
			d := abs(best.x>>8 - x)
			if !w.steered() && !full[i] && d < 5 && r.P(60) {
				tap = true
			}
			if tap {
				taken := full[i]
				for _, q := range birds {
					taken = taken || q.to == i
				}
				if !taken && d <= 16 {
					best.to = i
					g.Sound("chick")
				} else {
					best.to = -3 // it has misunderstood
					b.say(pick("Hm?", "啊？"), px.Grey[5])
					g.Sound("no")
				}
			}
		}
		n := 0
		for _, q := range birds {
			switch {
			case q.to >= 0:
				x, y := arch(q.to)
				q.x += (x<<8 - q.x) / 7
				q.y += (y<<8 - q.y) / 7
				if q.t++; q.t > 26 {
					if !full[q.to] {
						full[q.to] = true
						b.n++
						g.Sound("pluck" + num([]int{0, 4, 7, 9, 12}[b.n%5]))
					}
					continue
				}
			case q.to == -3:
				q.y -= 300
				q.x += q.v
				if q.y < -20<<8 {
					continue
				}
			default:
				if q.x += q.v; q.x > (W+30)<<8 {
					continue
				}
			}
			birds[n] = q
			n++
		}
		birds = birds[:n]
		return b.n < gaps && (left > 0 || len(birds) > 0)
	})
	if !ok {
		s.A.set = ""
		s.stepBack(false)
		return -1
	}
	w.board = b.paint
	b.Help = nil
	if b.n >= gaps*6/10 { // the bridge holds
		for meet = 1; meet < 230; meet++ {
			if meet == 140 {
				g.Sound("fanfare")
				b.say(pick("They have found each other", "他们见面了"), px.Pink[4])
				for range 8 {
					w.spit(fHeart, 180+r.In(-20, 20), line-1, r.In(60, 84), r.In(-30, 30), 0, r.In(10, 50), 0, 90, px.Pink[3], 0)
				}
			}
			s.Wait(1)
		}
	} else {
		b.say(pick("Next year, then", "那就明年吧"), px.Grey[6])
		s.Wait(100)
	}
	s.A.set = ""
	w.board = nil
	s.stepBack(false)
	s.writeLetter("lumi", pick("Tonight letters of all kinds are allowed. To whom does yours go?", "今晚什么信都可以寄。你想写给谁？"))
	return b.stars()
}

// writeLetter: a few kind words to one of three neighbours, or to the one behind the glass.
func (s *S) writeLetter(who, text string) {
	w := s.W
	if w.Daily["card"] > 0 {
		return
	}
	var l []*Folk
	for _, f := range w.folk {
		if f.def.ID != "oracle" && w.Friends[f.def.ID].Met {
			l = append(l, f)
		}
	}
	slices.SortStableFunc(l, func(a, b *Folk) int { return w.Friends[b.def.ID].P - w.Friends[a.def.ID].P })
	l = l[:min(3, len(l))]
	names := []string{}
	for _, f := range l {
		names = append(names, f.def.Name.String())
	}
	names = append(names, pick("To the one behind the glass", "写给玻璃外面的那位"))
	k := s.pick(who, text, -1, names...)
	w.Daily["card"] = 1
	s.Hush()
	s.A.Dir = Front
	s.Loop("write", 110)
	if k >= len(l) {
		w.g.Sound("paper")
		w.thinks(T("Dear @, nothing special. I only wanted you to have a letter.", "亲爱的@：没什么特别的事，只是想让你也收到一封信。"))
		s.Do("heartarms")
		s.Wait(120)
		w.feel(0, 0, 60)
		return
	}
	f := l[k]
	w.g.Sound("page")
	w.befriend(f, 6)
	f.emote("heart", 120)
	w.fly(&f.Actor, "heart")
	s.Say(f.def.ID, T("For me? I will read it seven times. Then I will read it aloud.", "给我的？我先读七遍，再大声读一遍。"))
	s.Hush()
}

// ---- Mid-Autumn: six dice in a bowl

type throwOf struct {
	Name   Tx
	Points int
}

var throws = []throwOf{{T("Nothing yet", "没中"), 0}, {T("One four", "一秀"), 1}, {T("Two fours", "二举"), 2}, {T("Four alike", "四进"), 4}, {T("Three fours", "三红"), 4}, {T("One to six", "对堂"), 6}, {T("The best scholar", "状元"), 10}}

// judge gives the number of the row for six dice, 1 to 6.
func judge(d [6]int) int {
	var n [7]int
	for _, k := range d {
		n[k]++
	}
	most := 0
	straight := true
	for k := 1; k <= 6; k++ {
		if k != 4 {
			most = max(most, n[k])
		}
		straight = straight && n[k] == 1
	}
	switch {
	case n[4] >= 4 || most >= 5:
		return 6
	case straight:
		return 5
	case n[4] == 3:
		return 4
	case most == 4:
		return 3
	}
	return min(2, n[4])
}

func (g *Game) die(x, y, k, n int) {
	g.block(x-7*n, y-6*n, 14*n, 14*n, cEdge, 1)
	g.block(x-7*n, y-7*n, 14*n, 14*n, px.Wood[8], 1)
	col := px.Ink[2]
	if k == 1 || k == 4 {
		col = px.Red[3]
	}
	dots := [7][]int{{}, {4}, {0, 8}, {0, 4, 8}, {0, 2, 6, 8}, {0, 2, 4, 6, 8}, {0, 2, 3, 5, 6, 8}}[clamp(k, 0, 6)]
	for _, q := range dots {
		s := 2 * n
		if k == 1 {
			s = 4 * n
		}
		g.C.Rect(x+(q%3-1)*4*n-s/2, y+(q/3-1)*4*n-s/2, s, s, col)
	}
}

func mooncakeDice(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(174, line+15)
	s.A.Dir = Front
	var d [6]int
	for i := range d {
		d[i] = r.In(1, 6)
	}
	left, roll, row, best := 6, 0, -1, 0
	hold := 40
	b := &bout{Name: pick("Dice for mooncakes", "博饼"), of: 14, Help: []string{g.keyName(KA), pick("throw the dice", "掷骰子")}}
	const cx, cy = W/2 - 70, 236
	b.Draw = func(g *Game) {
		g.blob(cx, cy+10, 92, 58, cEdge)
		g.blob(cx, cy+4, 90, 56, px.Blue[4])
		g.blob(cx, cy, 90, 54, px.Grey[7])
		g.rim(cx, cy, 84, 49, 4, px.Blue[4])
		for i := range d {
			x, y := cx-48+i%3*48, cy-16+i/3*34
			k := d[i]
			if roll > 0 {
				k = 1 + (g.T/3+i*5)%6
				x += px.Sin(g.T*13+i*70) * roll / 3 >> 14
				y += px.Cos(g.T*11+i*50)*roll/5>>14 - roll/4
			}
			g.die(x, y, k, 2)
		}
		g.Panel(cx+120, 146, 150, 140)
		for i := len(throws) - 1; i > 0; i-- {
			y := 154 + (len(throws)-1-i)*18
			if i == row && roll == 0 {
				g.C.Rect(cx+126, y-1, 138, 18, px.Gold[4])
			}
			g.text(cx+134, y+1, throws[i].Name.String())
			px.Text12.Right(g.C, cx+256, y+1, num(throws[i].Points), cDim)
		}
		g.dim(cx+134, 268, pick("throws left: ", "还能掷 ")+num(left)+pick("", " 次"))
	}
	if !s.bout(b, func(t int) bool {
		if roll > 0 {
			if roll--; roll%9 == 8 {
				g.Sound("clink")
			}
			if roll == 0 {
				row = judge(d)
				b.n += throws[row].Points
				best = max(best, row)
				if row > 0 {
					b.say(throws[row].Name.String(), px.Gold[5])
					g.Sound("coin")
					s.A.clip, s.A.set = nil, "cheer"
				} else {
					g.Sound("no")
				}
				hold = 80
			}
			w.tapped()
			return true
		}
		if hold--; hold == 0 {
			s.A.set = ""
		}
		if left == 0 {
			return hold > 0
		}
		if !w.steered() && hold < -20 {
			w.bot = tapAct + 1
		}
		if w.tapped() >= 0 && hold < 50 {
			left--
			roll = 46
			for i := range d {
				d[i] = r.In(1, 6)
			}
			g.Sound("shake")
		}
		return true
	}) {
		return -1
	}
	if best == 6 && !w.Looks["zhuangyuan"] {
		w.give("look:zhuangyuan", 1, 0)
	}
	if best == 6 {
		return 3
	}
	return max(1, b.stars())
}

// ---- Valentine's Day: hearts fall out of the sky

func catchHearts(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(180, line+15)
	type drop struct{ x, y, v, kind int } // 0 heart, 1 golden, 2 a bill
	var l []*drop
	b := &bout{Name: pick("Hearts from above", "天上掉下来的心"), of: 30, all: 60 * 28, Help: []string{"←→", pick("catch them", "接住它们")}}
	b.Draw = func(g *Game) {
		v := g.view
		for _, q := range l {
			x, y := v.SX(q.x)*2, q.y>>8
			switch q.kind {
			case 2:
				g.C.Rect(x-7, y-9, 14, 18, cEdge)
				g.C.Rect(x-6, y-8, 12, 16, px.Grey[7])
				for i := range 4 {
					g.C.Rect(x-4, y-6+i*4, 8-i%2*3, 1, px.Grey[4])
				}
			case 1:
				g.sprite("j_heart", x, y, px.Opt{Map: goldHeart})
			default:
				g.sprite("j_heart", x, y, px.Opt{})
			}
		}
	}
	wait := 20
	if !s.bout(b, func(t int) bool {
		w.swayAll(t, 48, 2)
		if wait--; wait <= 0 && b.t > 90 {
			k := 0
			if r.P(18) {
				k = 2
			} else if r.P(12) {
				k = 1
			}
			l = append(l, &drop{r.In(112, 248), 0, r.In(330, 480) + t/6, k})
			wait = r.In(22, 46) - t/120
		}
		hx, hy := s.A.Px()
		// by himself he runs to the lowest good one
		bx, low := hx, -1
		for _, q := range l {
			if q.kind != 2 && q.y > low {
				bx, low = q.x, q.y
			}
		}
		v := g.view
		dx, _ := w.guide(v.SX(hx)*2, 0, v.SX(bx)*2, 0)
		if x := hx + dx*2; dx != 0 && x > 104 && x < 256 {
			s.A.X += dx * 512
			s.A.moved, s.A.Dir = 512, b2i(dx < 0)
		} else {
			s.A.Dir = Front
		}
		n := 0
		top := v.SY(hy-15) * 2
		for _, q := range l {
			q.y += q.v
			if y := q.y >> 8; y > top && y < top+26 && abs(q.x-hx) < 12 {
				switch q.kind {
				case 2:
					b.n = max(0, b.n-2)
					b.say(pick("A bill", "是账单"), px.Grey[5])
					g.Sound("no")
				case 1:
					b.n += 3
					b.say(pick("A golden one", "金色的"), px.Gold[5])
					g.Sound("coin")
				default:
					b.n++
					g.Sound("pop")
				}
				s.A.sign, s.A.signT = "heart", 20
				continue
			}
			if v.SY(line+18)*2 < q.y>>8 {
				continue
			}
			l[n] = q
			n++
		}
		l = l[:n]
		return true
	}) {
		return -1
	}
	w.board = nil
	s.writeLetter("lumi", pick("There is one card left. To whom does it go? To like yourself is allowed.", "还剩一张卡片，写给谁？喜欢自己也算数。"))
	return b.stars()
}

var goldHeart = px.Swap(px.Red, px.Gold, px.Pink, px.Gold)

// ---- Pi Day: a knife goes round

func cutPie(s *S) int {
	w, r := s.W, s.W.rnd
	g := w.g
	line := w.here.Spot.Line
	s.Walk(174, line+15)
	s.A.Dir = Front
	rounds := []int{4, 6, 7}
	var cuts []int
	n, knife, speed, show, share := 0, 0, 260, 0, 0
	b := &bout{Name: pick("A pie for everybody", "人人有派"), of: 9, Help: []string{g.keyName(KA), pick("cut", "切一刀")}}
	const cx, cy, rad = W / 2, 226, 64
	fill := []uint8{px.Red[4], px.Orange[3], px.Purple[3]}
	b.Draw = func(g *Game) {
		g.blob(cx, cy+8, rad+14, rad+4, cEdge)
		g.blob(cx, cy, rad+12, rad+2, px.Grey[7])
		g.blob(cx, cy, rad+2, rad-6, px.Wood[4])
		g.blob(cx, cy-3, rad-4, rad-12, px.Wood[6])
		g.blob(cx, cy-3, rad-12, rad-19, fill[n%3])
		for i := -3; i <= 3; i++ { // the lattice
			h := isqrt(max(0, (rad-12)*(rad-12)-i*i*196)) * 3 / 4
			g.C.Rect(cx+i*14-2, cy-3-h, 4, 2*h, px.Wood[6])
		}
		ray := func(a, from, to, th int, k uint8) {
			for d := from; d < to; d += 2 {
				g.C.Rect((cx+px.Cos(a>>8)*d>>14)&^1, (cy-3+px.Sin(a>>8)*d*7/8>>14)&^1, th, th, k)
			}
		}
		for _, a := range cuts {
			ray(a, 0, rad-2, 4, px.Wood[2])
		}
		if show == 0 {
			ray(knife, 10, rad+6, 4, px.Grey[7])
			ray(knife, rad+6, rad+24, 6, px.Wood[3])
		}
		s := pick("Cut it into "+num(rounds[n%3])+" equal slices", "切成一样大的 "+num(rounds[n%3])+" 块")
		if show > 0 {
			s = pick("The largest slice is "+num(share/100)+"."+two(share%100)+" times the smallest", "最大的一块是最小的 "+num(share/100)+"."+two(share%100)+" 倍")
		}
		x := cx - px.Text12.Width(s)/2
		px.Text12.Outlined(g.C, x, 130, s, px.Wood[8], cEdge)
	}
	if !s.bout(b, func(t int) bool {
		if show > 0 {
			w.tapped()
			if show--; show == 0 {
				if n++; n == len(rounds) {
					n--
					return false
				}
				cuts, speed = nil, 260+n*50
			}
			return true
		}
		knife = (knife + speed) & 0xFFFF
		want := rounds[n]
		if !w.steered() && len(cuts) > 0 {
			next := (cuts[0] + len(cuts)*65536/want + r.In(-700, 900)) & 0xFFFF
			if d := (knife - next) & 0xFFFF; d < speed*2 {
				w.bot = tapAct + 1
			}
		} else if !w.steered() && t > 40 {
			w.bot = tapAct + 1
		}
		if w.tapped() >= 0 && t > 6 {
			cuts = append(cuts, knife)
			g.Sound("chop")
			if len(cuts) == want {
				q := slices.Clone(cuts)
				slices.Sort(q)
				small, large := 1<<20, 0
				for i := range q {
					d := (q[(i+1)%want] - q[i] + 65536) % 65536
					small, large = min(small, d), max(large, d)
				}
				share = min(999, large*100/max(1, small))
				switch {
				case share <= 135:
					b.n += 3
					b.say(pick("Perfect", "漂亮"), px.Gold[5])
				case share <= 190:
					b.n += 2
					b.say(pick("Good", "不错"), px.Mint[4])
				default:
					b.n++
					b.say(pick("Somebody gets crumbs", "有人只能吃渣"), px.Grey[5])
				}
				g.Sound("ok")
				show = 130
			}
		}
		return true
	}) {
		return -1
	}
	return b.stars()
}
