package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Small things that happen to him while he lives by himself. Nobody plans them; whoever looks at the right moment sees them.

// says lets words float over his head and waits until they can have been read.
func (s *S) says(t Tx) {
	s.W.thinks(t)
	s.Wait(s.W.hero.bubbleT)
}

// lookFor finds a thing by the name of its picture.
func (p *Place) lookFor(name string) *Thing {
	for _, t := range p.Things {
		if t.S.Name == name && !t.Hidden {
			return t
		}
	}
	return nil
}

func happenings() []*idea {
	out := func(w *World) int { return b2i(w.here == w.land) }
	return []*idea{
		{"coin", "", 2400, func(w *World, m *moment) int { return 9 * out(w) * b2i(!m.wet) }, func(s *S) {
			w := s.W
			s.Loop("lookdown", 70)
			s.Do("harvest")
			w.earn(w.rnd.In(1, 3))
			s.says(w.said("ev:coin", []Tx{T("A coin. Heads up, for once.", "一枚钱币，正面朝上，难得。"), T("Somebody lost this. Me, perhaps, in advance.", "有人掉的。可能是未来的我掉的。"), T("The ground has paid me.", "大地给我发工资了。")}))
		}, nil},
		{"hiccup", "", 3000, func(w *World, m *moment) int { return 7 }, func(s *S) {
			w := s.W
			for range 3 {
				w.thinks(T("Hic!", "嗝！"))
				w.noise(s.A, "pop")
				s.Do("hop")
				s.Wait(w.rnd.In(40, 90))
			}
			s.Loop("drink", 120)
			s.says(T("... There. It is over.", "……好了，停了。"))
			s.Wait(30)
			w.thinks(T("Hic.", "嗝。"))
			s.Do("hop")
			s.Do("facepalm")
			w.feel(0, 0, 8)
		}, nil},
		{"slip", "", 1500, func(w *World, m *moment) int { return 26 * out(w) * b2i(m.snowy || m.wet || m.cold) }, func(s *S) {
			w := s.W
			x, y := w.hero.Px()
			d := 34
			if s.A.Dir == Left {
				d = -34
			}
			x, y = w.here.Near(x+d, y, 14)
			s.A.set = "slide"
			for i := 0; i < 40; i++ {
				hx, hy := w.hero.Px()
				if dist(hx-x, hy-y) < 3 {
					break
				}
				s.A.toward(x, y, 420)
				s.A.set = "slide"
				s.Wait(1)
			}
			s.Do("splat")
			w.fly(s.A, "dust")
			s.Loop("dizzy", 80)
			s.says(w.said("ev:slip", []Tx{T("I meant to do that. Look how flat I am.", "我是故意的，你看我多平。"), T("The ground is closer than it looks.", "地面比看起来近。"), T("Ten points for the landing. From me.", "落地动作满分，我打的。")}))
			s.Do("laugh")
			w.feel(0, -4, 14)
		}, nil},
		{"echo", "mountain", 2400, func(w *World, m *moment) int { return 11 * b2i(!m.wet) }, func(s *S) {
			w := s.W
			if !s.travel("peak") {
				return
			}
			s.A.Dir = Right
			l := [][2]Tx{{T("Hello!", "你好——！"), T("(far away) ... hello ... lo ...", "（远远地）……你好……好……")}, {T("Who is there?", "谁在那儿——！"), T("(far away) ... you ... you ...", "（远远地）……你呀……你呀……")}, {T("Good night, mountain!", "山，晚安——！"), T("(far away) ... good night, crab ...", "（远远地）……螃蟹，晚安……")}}
			q := One(w.rnd, l)
			s.A.set = "cheer"
			s.says(q[0])
			s.A.set = "listen"
			s.Wait(60)
			s.says(q[1])
			s.Do("shock")
			s.says(T("It was politer than last time.", "它比上次有礼貌。"))
			w.feel(0, 0, 18)
		}, nil},
		{"hat", "", 1800, func(w *World, m *moment) int {
			return 60 * out(w) * b2i(m.windy && w.Wear.Hat != "" && px.Has("h_"+w.Wear.Hat) && w.hero.morph == nil)
		}, hatChase, nil},
		{"leaf", "", 1500, func(w *World, m *moment) int { return (6 + 14*b2i(m.s == 2)) * out(w) * b2i(!m.wet && m.s < 3) }, func(s *S) {
			w := s.W
			x, y := w.hero.Px()
			c := px.Leaf[4]
			if w.season() == 2 {
				c = px.Orange[3]
			}
			w.spit(fLeaf, x-4, y, 60, 4, 0, -10, 2, 150, c, 0)
			s.Loop("lookup", 80)
			s.Do("sneeze")
			w.spit(fLeaf, x+6, y, 18, 90, 0, 40, 2, 120, c, 0)
			s.says(w.said("ev:leaf", []Tx{T("A leaf landed on me. I was a branch for a moment.", "一片叶子落在我头上，我当了一会儿树枝。"), T("Bless me. Said the leaf.", "“保重”，叶子说的。")}))
		}, nil},
		{"fallingstar", "", 1200, func(w *World, m *moment) int { return 24 * out(w) * b2i(m.night && m.clear) }, func(s *S) {
			w := s.W
			x, y := w.hero.Px()
			s.A.Dir = Front
			s.A.set = "stargaze"
			s.Wait(80)
			for i := range 3 {
				w.spit(fFlare, x-70+i*2, y-40, 90, 620, 60, -110, 0, 46, px.Glow[2], px.Glow[7])
			}
			s.Wait(30)
			s.Do("shock")
			s.says(w.said("ev:star", []Tx{T("A falling star! I wished that the next one is slower.", "流星！我许的愿是：下一颗飞慢点。"), T("One star less up there. Still enough. I counted roughly.", "天上少了一颗。还够，我大概数过。"), T("Quick, a wish! ... Too slow. Another one of these, please.", "快许愿！……晚了。麻烦再来一颗。")}))
			w.feel(0, 0, 20)
		}, nil},
		{"scarecrow", "farm", 3000, func(w *World, m *moment) int { return 12 * dry(m) }, func(s *S) {
			w := s.W
			if !s.travel("land") {
				return
			}
			if t := w.here.lookFor("y_scarecrow"); t != nil && s.WalkTo(&target{thing: t}) {
				s.Do("salute")
				s.says(T("Good posture. Teach me.", "站得真直，教教我。"))
				s.A.Dir = Front
				s.Loop("handsup", 200)
				s.says(T("My arms are tired. How do you do it? ... Ah. Straw.", "胳膊酸了。你怎么做到的？……哦，稻草。"))
			}
		}, nil},
		{"hide", "forest", 2400, func(w *World, m *moment) int { return 11 * dry(m) }, func(s *S) {
			w := s.W
			if s.stroll(One(w.rnd, []string{"owl", "camp"}), 60) {
				s.Loop("sneak", 60)
				s.Loop("hide", 200)
				s.says(w.said("ev:hide", []Tx{T("Nobody can find me. Not even me.", "谁也找不到我，连我自己也找不到。"), T("I am hiding. Nobody is looking. I am winning.", "我在躲猫猫。没人找我，我赢定了。")}))
				s.Do("peek")
				s.Do("wave")
			}
		}, nil},
		{"stones", "lake", 1800, func(w *World, m *moment) int { return 13 * dry(m) }, func(s *S) {
			w := s.W
			if !s.travel("lake") {
				return
			}
			q := w.here.Spot
			if !s.WalkTo(&target{water: true, x: 170, y: q.Line + q.Deep + 6}) {
				return
			}
			best := 0
			for range 3 {
				s.A.Dir = Right
				s.Do("throw")
				hx, _ := w.hero.Px()
				n := w.rnd.In(1, 6)
				best = max(best, n)
				for i := range n {
					w.g.Sound("drip")
					w.spit(fWave, hx+18+i*(16-i), q.Line+q.Deep+8, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
					s.Wait(max(5, 14-i*2))
				}
				s.Wait(40)
			}
			s.says(T("The best one jumped "+num(best)+" times. The lake asked for the stone back.", "最好的一颗跳了 "+num(best)+" 下。湖问能不能把石头要回去。"))
			w.feel(0, -4, 20)
		}, nil},
		{"sheep", "farm", 2400, func(w *World, m *moment) int { return 14 * dry(m) * b2i(len(w.Animals) > 1) }, func(s *S) {
			w := s.W
			if s.stroll("pasture", 60) {
				s.Loop("count", 160)
				s.says(T("One. Two. That one I have counted. Two. ... zzz", "一只。两只。那只数过了。两只。……呼。"))
				s.Loop("nap", 200)
				s.Do("shock")
				s.says(T("Counting animals should come with a warning.", "数动物应该附一张警告标签。"))
				w.feel(0, 20, 8)
			}
		}, nil},
		{"phone", "", 3000, func(w *World, m *moment) int { return 8 * b2i(m.h > 7 && m.h < 23) }, func(s *S) {
			w := s.W
			w.noise(s.A, "tick")
			s.Do("shock")
			s.A.set = "phone"
			l := [][]Tx{{T("Yes? ... Wrong number. ... Yes, a crab. ... No, not for sale.", "喂？……打错了。……对，我是螃蟹。……不卖。")}, {T("Hello? ... That is me. ... No, the other one.", "喂？……是我。……不是，是另一个我。")}, {T("You have reached Clawd. Please speak after the beep. ... Beep.", "您好，这里是小克，请在哔声后留言。……哔。"), T("... Nobody spoke. Polite people.", "……没人说话，真有礼貌。")}}
			for _, t := range One(w.rnd, l) {
				s.says(t)
			}
			s.A.set = ""
			s.Do("shrug")
		}, nil},
		{"race", "", 2400, func(w *World, m *moment) int {
			f := w.folkOf("moss")
			hx, hy := w.hero.Px()
			if f == nil || f.Place != w.here || w.here != w.land || f.rest || !w.Friends["moss"].Met || m.wet {
				return 0
			}
			x, y := f.Px()
			return 60 * b2i(dist(x-hx, y-hy) < 260)
		}, raceMoss, nil},
		{"mailbox", "home", 1500, func(w *World, m *moment) int { return 26 * b2i(w.unread() > 0 && !m.night) }, func(s *S) {
			w := s.W
			if !s.travel("land") {
				return
			}
			l := w.here.having("mail")
			if len(l) == 0 || !s.WalkTo(&target{thing: l[0]}) {
				return
			}
			s.Do("peek")
			s.says(w.said("ev:mail", []Tx{T("There is mail. I only read the envelope. That is allowed.", "有信！我只看信封，这不算偷看。"), T("A letter. I will leave it for you. It smells of news.", "有封信，留给你拆。闻起来像新闻。")}))
			s.Do("hop")
		}, nil},
		{"hello", "", 1200, func(w *World, m *moment) int { return 9 }, func(s *S) {
			w := s.W
			s.A.Dir = Front
			s.A.set = "stare"
			s.Wait(90)
			s.A.set = "wave"
			s.says(w.said("ev:hello", []Tx{T("Are you still there? ... Never mind. I only wanted to ask.", "你还在吗？……没事，我就问问。"), T("Have you had some water? I have. It was wet.", "你喝水了吗？我喝了，挺湿的。"), T("I know that you are looking. I walk a little nicer then.", "我知道你在看，所以刚才走得特别好看。"), T("You may join in at any time. Or just look. Looking is fine.", "随时可以来带我玩。光看着也行，看着也挺好。"), T("Sit up straight. You. I have no back.", "坐直一点。说你呢，我没有背。")}))
			s.Do("peace")
		}, nil},
		{"dig", "", 2400, func(w *World, m *moment) int { return 9 * out(w) * dry(m) * b2i(!m.snowy) }, func(s *S) {
			w := s.W
			for range 3 {
				s.Do("dig")
			}
			switch w.rnd.N(5) {
			case 0:
				w.earn(w.rnd.In(2, 6))
				s.says(T("Buried treasure. Small treasure. Buried not very deep.", "宝藏！小宝藏，埋得也不深。"))
			case 1:
				w.give("fossil", 1, 0)
				s.Do("proud")
			case 2:
				w.give("wire", 1, 0)
				s.says(T("A wire. It goes on down there. I put the rest back.", "一根电线，底下还连着，剩下的我塞回去了。"))
			default:
				s.says(w.said("ev:dig", []Tx{T("A hole. I made it myself.", "一个坑，我亲手做的。"), T("Nothing. But now I know it.", "什么都没有，但现在我确定了。")}))
			}
			w.feel(0, -6, 12)
		}, nil},
		{"thunder", "", 240, func(w *World, m *moment) int { return 90 * b2i(w.weather() == Storm) }, func(s *S) {
			w := s.W
			if !w.here.Inside() && !s.travel("home") {
				return
			}
			s.Do("shock")
			s.Loop("scared", 120)
			s.says(w.said("ev:storm", []Tx{T("I am not afraid. The table is. I am keeping it company.", "我不怕，是桌子怕，我在陪它。"), T("Thunder is only the sky moving furniture.", "打雷就是天上在搬家具。"), T("I counted: five. The storm is five away.", "我数到五，雷离我五个远。")}))
			s.Loop("hide", 160)
		}, nil},
		{"stuckshell", "beach", 2400, func(w *World, m *moment) int { return 12 * dry(m) }, func(s *S) {
			w := s.W
			if !s.stroll("beach", 80) {
				return
			}
			s.Do("harvest")
			s.says(T("A shell. One can hear the sea in it.", "一个贝壳，据说里面能听见大海。"))
			s.Loop("listen", 120)
			s.says(w.said("ev:shell", []Tx{T("It says: please leave a message.", "它说：请留言。"), T("It is occupied. Sorry! Sorry.", "里面有人。对不起！打扰了。"), T("I hear the sea. It could also be the sea.", "听见大海了。也可能就是旁边那个大海。")}))
			s.Do("bow")
			w.feel(0, 0, 16)
		}, nil},
	}
}

// hatChase: the wind takes his hat, and he runs after it.
func hatChase(s *S) {
	w := s.W
	h, p := w.hero, w.here
	name := w.Wear.Hat
	if !px.Has("h_" + name) {
		return
	}
	pic := *px.Get("h_" + name).F[0]
	pic.AX, pic.AY = pic.W/2, pic.H
	x, y := h.Px()
	t := &Thing{S: &px.Sprite{Name: "h_" + name, F: []*px.Pic{&pic}, T: 1}, X: x, Y: y + 1, Lift: 14}
	bare := w.Wear
	bare.Hat = ""
	h.robe = &bare
	p.Things = append(p.Things, t)
	p.Sort()
	defer func() { // whatever happens, he has it on again
		h.robe = nil
		p.Remove(t)
	}()
	w.g.Sound("swish")
	way := sgn(w.nowAir().Way)
	if way == 0 {
		way = 1
	}
	s.Set("shock")
	for hop := range w.rnd.In(3, 5) {
		tx, ty := p.Near(t.X+way*w.rnd.In(30, 54), t.Y+w.rnd.In(-14, 14), 14)
		fx, fy, fl := t.X, t.Y, t.Lift
		for i := 1; i <= 46; i++ {
			t.X, t.Y = fx+(tx-fx)*i/46, fy+(ty-fy)*i/46
			t.Lift = fl*(46-i)/46 + px.Sin(i*128/46)*18>>14
			t.Flip = i/8&1 == 1
			if i%6 == 0 {
				p.Sort()
			}
			if hop > 0 || i > 30 {
				s.A.toward(t.X-way*16, t.Y, 430)
			}
			s.Wait(1)
		}
		for range 50 { // he is almost there
			hx, hy := h.Px()
			if dist(hx-t.X, hy-t.Y) < 18 {
				break
			}
			s.A.toward(t.X-way*14, t.Y, 430)
			s.Wait(1)
		}
		s.FaceTo(t.X, t.Y)
		if hop < 2 {
			s.Do("harvest") // and the wind is faster
		}
	}
	for range 90 {
		hx, hy := h.Px()
		if dist(hx-t.X, hy-t.Y) < 12 {
			break
		}
		s.A.toward(t.X, t.Y, 400)
		s.Wait(1)
	}
	s.Do("harvest")
	t.Hidden = true
	h.robe = nil
	s.Do("proud")
	s.says(w.said("ev:hat", []Tx{T("Got it! The wind says it only wanted to try it on.", "抓到了！风说它只是想试戴一下。"), T("My hat went for a walk. I was not invited.", "帽子自己去散步了，没叫我。")}))
	w.feel(0, -8, 24)
}

// raceMoss: a race against the snail.
func raceMoss(s *S) {
	w := s.W
	f := w.folkOf("moss")
	if f == nil || !s.WalkTo(&target{folk: f}) {
		return
	}
	x, y := f.Px()
	if f.Place != w.here || f.talking {
		return
	}
	tx, ty := w.here.Near(x+64, y, 16)
	defer func() {
		if f.Place != nil {
			w.run(&f.Actor, true, f.live)
		}
	}()
	w.run(&f.Actor, true, func(q *S) { q.Wait(100000) })
	s.Wait(w.hero.speak(T("To that blade of grass over there. Ready?", "跑到那边那根草为止。准备好了吗？"), w.Name))
	s.Wait(f.speak(T("I was born ready. That was a while ago.", "我生来就准备好了，那是很久以前的事了。"), w.Name))
	w.thinks(T("Three. Two. One. Go!", "三，二，一，跑！"))
	s.Wait(50)
	w.run(&f.Actor, true, func(q *S) { q.Walk(tx, ty); q.Wait(100000) })
	hx, hy := w.hero.Px()
	gx, gy := w.here.Near(tx, ty+12, 14)
	for i := 0; i < 1500; i++ {
		fx, _ := f.Px()
		if abs(fx-tx) < 5 {
			break
		}
		// he takes care to lose
		k := clamp((fx-x)*220/max(1, tx-x), 0, 220)
		if ax, ay := w.hero.Px(); dist(ax-hx, ay-hy) < dist(gx-hx, gy-hy)*k/256 {
			s.A.toward(gx, gy, 150)
		} else if i%160 < 60 {
			s.A.set = "stretch"
		} else {
			s.A.set = ""
		}
		s.Wait(1)
	}
	s.A.set = ""
	s.Walk(gx, gy)
	f.emote("stars", 90)
	w.fly(&f.Actor, "confetti")
	w.cheers(160)
	s.Wait(f.speak(T("I won. I shall slow down now.", "我赢了。现在可以慢一点了。"), w.Name))
	s.Do("clap")
	s.says(T("Beaten by a shell's length.", "输了一个壳的距离。"))
	w.feel(0, -4, 30)
	if q := w.Friends["moss"]; q != nil && w.day("race") == 1 {
		q.P = min(100, q.P+4)
	}
}

// ---- fishing without the player

// waterOf tells which water lies at a point: r river, l lake, p pond, s sea, h hot spring, d the die.
func (w *World) waterOf(x, y int) string {
	if q := w.here.Spot; q != nil {
		switch q.Kind {
		case "sea":
			return "s"
		case "spring":
			return "h"
		case "die":
			return "d"
		}
		return "l"
	}
	tx, ty := x/T8, y/T8
	switch {
	case dist(tx-208, ty-27) < 13:
		return "h"
	case dist(tx-38, ty-112) < 11 || dist(tx-150, ty-126) < 9:
		return "p"
	case ty > 148:
		return "s"
	case tx > 30 && tx < 92 && ty > 106 && ty < 138:
		return "l"
	}
	return "r"
}

// bites draws a fish that is about in a water at this hour.
func (w *World) bites(water string, rare int) *Fish {
	var l []*Fish
	sum := 0
	for _, f := range Fishes {
		if f.Rare > 0 && f.Rare <= rare && strings.Contains(f.Where, water) && awake(f.Seasons, f.From, f.To, w.season(), w.Clock.Min()) {
			l = append(l, f)
			sum += rareOdds[f.Rare]
		}
	}
	if sum == 0 {
		return nil
	}
	k := w.rnd.N(sum)
	for _, f := range l {
		if k -= rareOdds[f.Rare]; k < 0 {
			return f
		}
	}
	return nil
}

// fish: for the time being the same for him and for the player.
func (w *World) fish(s *S, x, y int) { w.angle(s, x, y) }

// angle: he fishes in peace.
func (w *World) angle(s *S, x, y int) {
	r, water := w.rnd, w.waterOf(x, y)
	for n := range r.In(2, 3) {
		if s.FaceTo(x, y); n == 0 {
			s.A.tell("fish")
		}
		s.Do("cast")
		w.soundAt("splash", x, y)
		w.spit(fWave, x, y, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
		s.A.set = "fish"
		for range r.In(6, 22) {
			s.Wait(40)
			if r.P(20) {
				w.spit(fWave, x, y, 0, 0, 0, 0, 0, 30, px.Water[5], 0)
			}
		}
		w.soundAt("drip", x, y)
		s.A.sign, s.A.signT = "bang", 50
		s.Wait(14)
		f := w.bites(water, 4)
		if f == nil || r.P(24-2*w.rank(Fishing)) {
			s.Loop("reel", 50)
			s.Do(One(r, []string{"shrug", "lookdown", "pout"}))
			w.thinks(w.said("gotaway", []Tx{T("It let go. We part as friends.", "它松口了，我们和平分手。"), T("That was either a fish or an opinion.", "刚才那下要么是鱼，要么是个想法。"), T("Got away. It was this big. I have short arms, imagine the rest.", "跑了。有这——么大。我胳膊短，剩下的你自己想。")}))
			s.Wait(40)
			continue
		}
		s.Loop("reel", 60+f.Hard*16)
		w.soundAt("splash", x, y)
		size := f.Min + (f.Max-f.Min)*(r.N(50)+r.N(51))/100
		w.catchFish(s, f, size, r.N(3))
		s.Wait(r.In(30, 90))
	}
	w.feel(0, -4, 10)
}

// catchFish: it is his, and it is written down.
func (w *World) catchFish(s *S, f *Fish, size, q int) {
	w.add(f.ID, 1, q)
	fresh := w.find(f.ID, size)
	w.day("fish")
	w.stat("fish")
	w.train(Fishing, f.Rare)
	w.showOff(s, f.ID, fresh)
}

// ---- the stars

func stargazing(s *S, t *Thing) {
	w := s.W
	if w.here == w.land { // up here the camera turns to the sky
		w.visit("peak")
		s.Wait(2)
		return
	}
	s.spend("stars", "telescope", 480, 60, func(i int) { w.feel(0, 0, 4) })
}
