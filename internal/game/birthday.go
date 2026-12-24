package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The player's birthday. It is he who gives the party: in the morning he stands there with a crooked cake, in the evening it is
// suspiciously dark at home, and then there are a song, candles, a wish, and letters in the sky.

// tickBirthday begins what comes without being asked for.
func (w *World) tickBirthday() {
	h, y := w.hero, w.Clock.Today().Y
	if w.slot == 0 && !w.eager || w.talk != nil || w.board != nil || w.angling != nil || w.light != nil || w.g.wipe != nil || w.g.tilt != nil {
		return
	}
	if w.partying == 1 { // he has come home, and they are all there
		w.partying = 2
		h.stop()
		w.run(&h.Actor, false, surprise)
		return
	}
	if w.T%40 != 0 || w.partying > 0 || h.lifted || h.script != nil && !h.soft || h.set == "bed" || h.set == "sleep" || w.event != "" {
		return
	}
	if w.Flags["greeted"] != y {
		w.Flags["greeted"] = y
		h.stop()
		w.run(&h.Actor, false, greetBirthday)
	}
}

// greetBirthday: the first thing on that day.
func greetBirthday(s *S) {
	w := s.W
	s.A.soft = false
	defer func() { s.A.soft, s.A.hold, s.A.holdT = true, "", 0 }()
	s.Look(Front)
	s.Do("wave2")
	m := w.Clock.Min()
	hello := T("There you are, @. Do you know what day it is?", "你来啦，@。知道今天是什么日子吗？")
	if m >= 300 && m < 660 {
		hello = T("Good morning, @. I was up before the alarm clock. Do you know why?", "早上好，@。我今天比闹钟起得还早，知道为什么吗？")
	}
	s.Say("hero", hello)
	s.Hush()
	s.A.hold, s.A.holdT = "cake_birthday", 100000
	w.g.Sound("fanfare")
	for range 3 {
		w.fly(s.A, "confetti")
	}
	s.A.set = "happy"
	s.Wait(40)
	s.Say("hero", T("Happy birthday! I baked it myself. It leans a little: it is bowing to you.", "生日快乐！蛋糕是我自己烤的。有一点歪，那是它在给你鞠躬。"))
	s.A.set = ""
	s.Do("heartarms")
	s.A.hold, s.A.holdT = "", 0
	w.give("cake_birthday", 1, 3)
	if m < 1020 {
		s.Say("hero", T("Everybody has written, look into the box. And for tonight nothing is planned. Nothing whatsoever. Do not ask.", "大家都写了信，去信箱里看看。至于今天晚上，什么安排都没有。真的没有，别问。"))
	} else {
		s.Say("hero", T("Everybody has written, look into the box. And then there is that table over there. It has nothing to do with anything.", "大家都写了信，去信箱里看看。还有那边那张桌子……跟什么都没关系，真的。"))
	}
	s.Hush()
	w.feel(0, 0, 150)
	w.note(T("The birthday of the one behind the glass. Baked a cake. It has character.", "玻璃外面那位过生日。烤了个蛋糕，很有个性。"), "cake_birthday")
}

// comesHome is asked at the door: is it the evening for which they have been hiding?
func (w *World) comesHome(from *Place) {
	f := w.feast
	if f == nil || f.ID != "birthday" || from == nil || from.ID == "home" || w.here.ID != "home" || w.partying > 0 || w.Clock.Min() < 1020 && w.Clock.Min() >= 300 || w.Flags["birthday"] == w.Clock.Today().Y {
		return
	}
	w.partying, w.dark = 1, true
}

// hideGuests puts his friends round the table in the living room; it gives those who have come.
func (w *World) hideGuests() (l []*Folk) {
	home := w.places["home"]
	c := home.House.Cells[0]
	for _, f := range w.folk {
		if f.def.ID != "oracle" && (w.Friends[f.def.ID].Met || f.def.ID == "pip" || f.def.ID == "moss") {
			l = append(l, f)
		}
	}
	slices.SortStableFunc(l, func(a, b *Folk) int {
		k := func(f *Folk) int { return w.Friends[f.def.ID].P + 1000*b2i(f.def.ID == "pip") }
		return k(b) - k(a)
	})
	l = l[:min(8, len(l))]
	mid, line := c.X+c.W/2, c.Floorline()
	for i, f := range l {
		x := mid + []int{-34, 36, -54, 58, -72, 76, -44, 48}[i]
		f.put(home, x, line+[]int{15, 14, 11, 10, 16, 15, 5, 5}[i])
		f.home, f.rest, f.Unseen = [2]int{x, line + 14}, false, false
		f.Dir = b2i(x > mid)
		w.direct(f, func(q *S) {
			for {
				q.Wait(60)
			}
		})
	}
	return
}

// surprise: it is dark, and somebody sneezes.
func surprise(s *S) {
	w := s.W
	s.A.soft = false
	l := w.hideGuests()
	defer func() {
		w.dark, w.partying = false, 0
		s.A.soft, s.A.set = true, ""
		w.board, w.cue, w.camTo, w.afar = nil, "", nil, false
		w.loose()
	}()
	c := w.here.House.Cells[0]
	s.Wait(50)
	s.A.Dir = Front
	s.Say("hero", T("Oh. A power cut. How very unexpected, @. Come in, come in.", "哎呀，停电了。真是太意外了，@。快进来，快进来。"))
	s.Hush()
	s.Walk(c.X+c.W/2-8, c.Floorline()+19)
	s.A.Dir = Front
	w.g.Sound("sneeze")
	if len(l) > 1 {
		l[1].speak(T("Hatschi.", "阿嚏。"), w.Name)
		s.Wait(60)
		l[0].speak(T("Shhh!", "嘘——！"), w.Name)
	}
	s.Wait(90)
	s.Say("hero", T("That was the refrigerator. Three. Two. One.", "那是冰箱。三，二，一。"))
	s.Hush()
	w.dark = false
	w.g.Sound("tick")
	w.g.flash = 150
	w.g.Sound("fanfare")
	hy := c.Floorline() + 18
	for i := range 80 {
		side := i & 1
		w.spit(fPaper, c.X+6+side*(c.W-12), hy, 20, (1-2*side)*w.rnd.In(60, 420), 0, w.rnd.In(120, 420), 9, w.rnd.In(80, 170), One(w.rnd, []uint8{px.Red[4], px.Gold[4], px.Mint[3], px.Blue[4], px.Pink[4]}), 0)
	}
	for i, f := range l {
		if i < 4 { // more of them cannot be read
			f.speak([]Tx{T("HAPPY BIRTHDAY!", "生日快乐！！"), T("Surprise!", "惊喜！")}[i&1], w.Name)
		}
		f.emote([]string{"heart", "bang", "stars"}[i%3], 100)
	}
	s.A.set = "cheer"
	for t := range 110 {
		w.swayAll(t, 28, 8)
		s.Wait(1)
	}
	s.A.set = ""
	w.swayAll(0, 28, 0)
	s.Say("hero", T("Did you look surprised? You looked very surprised. Thank you.", "你装得很惊讶吧？特别惊讶。谢谢配合。"))
	s.Hush()
	if n := w.party(s); n >= 0 {
		s.verdict(w.feast, fineries["birthday"], revels["birthday"], n)
	}
}

// ---- the party

// Their song: everybody has a line. The tune is his own.
var birthdaySong = []struct {
	Who string
	T   Tx
}{
	{"pip", T("♪ The sun went round, it brought you here,", "♪ 太阳绕了一整圈，")}, {"otto", T("♪ it took its time, it took a year.", "♪ 慢慢绕，绕了一年。")},
	{"lumi", T("♪ We lit a light for every wish,", "♪ 每个愿望点一盏，")}, {"kernel", T("♪ (and one for fish.)", "♪ （还有一盏给小鱼干。）")},
	{"bolt", T("♪ So blow them out, the floor is swept,", "♪ 尽管吹吧地扫好了，")}, {"moss", T("♪ a slow good year, and nicely kept.", "♪ 祝你慢慢地，好好地。")},
}

const candles = 7

// cakeOf is the state of the large cake on the screen.
type cakeOf struct {
	lit    [candles]bool
	gust   int // how strong the air blows, 0 to 256
	breath int // how much he has breathed in, 0 to 256
	smoke  [candles]int
}

func (g *Game) bigCake(q *cakeOf, cx, y int) {
	c := g.C
	// the plate, two storeys, the upper one a little to the side
	g.blob(cx, y+10, 116, 12, cEdge)
	g.blob(cx, y+6, 114, 12, px.Grey[7])
	layer := func(x, y, w, h int, k, k2 uint8) {
		c.Rect(x-w/2-2, y-h, w+4, h+4, cEdge)
		c.Rect(x-w/2, y-h, w, h+2, k)
		c.Rect(x-w/2, y-h, w, 8, px.Wood[8])
		for i := 0; i < w; i += 16 { // the icing runs down
			c.Rect(x-w/2+i, y-h+8, 10, 4+hash(i, h, 5)%4*2, px.Wood[8])
		}
		c.Rect(x-w/2, y-h/3, w, 4, k2)
	}
	layer(cx, y+4, 176, 40, px.Pink[3], px.Red[3])
	layer(cx+8, y-36, 128, 34, px.Pink[4], px.Pink[2])
	for i := range 5 {
		c.Rect(cx-76+i*36, y-42, 8, 6, px.Red[4])
	}
	top := y - 70
	for i := range candles {
		x := cx + 8 - 54 + i*18
		k := []uint8{px.Blue[4], px.Gold[4], px.Mint[3]}[i%3]
		c.Rect(x-3, top-22, 6, 24, cEdge)
		c.Rect(x-2, top-22, 4, 22, k)
		c.Rect(x-2, top-16, 4, 4, px.Wood[8])
		if q.lit[i] {
			lean := q.gust*14>>8 + px.Sin(g.T*5+i*47)*2>>14
			h := 14 - q.gust*7>>8 + g.T/5%2*2
			for j := 0; j < h; j += 2 {
				wd := 6 - abs(j*2-h)*4/h&^1
				kk := px.Glow[2]
				if j > h*2/3 {
					kk = px.Glow[1]
				} else if j < 4 {
					kk = px.Glow[9]
				}
				c.Rect(x-wd/2+lean*j/h, top-24-j, wd, 2, kk)
			}
		} else if q.smoke[i] > 0 {
			q.smoke[i]--
			for j := range 4 {
				a := q.smoke[i] - j*5
				if a > 0 {
					c.Glaze(x-1+px.Sin(g.T*4+j*40+i*30)*4>>14, top-28-j*8-(60-q.smoke[i])/6, 4, 4, px.RGB(220, 216, 226), min(150, a*4))
				}
			}
		}
	}
}

// party is the middle of the day. It works at the plaza and round the table at home; the end is always under the open sky.
func (w *World) party(s *S) int {
	g := w.g
	y := w.Clock.Today().Y
	w.Flags["birthday"] = y
	inside := w.here.ID == "home"
	mid := 180
	if inside {
		c := w.here.House.Cells[0]
		mid = c.X + c.W/2
		if w.partying == 0 {
			w.partying = 2
			g.Turn(turnPage, "", false, func() { w.hideGuests() })
			s.Wait(2)
			s.settle()
		}
		s.Walk(mid-8, c.Floorline()+19)
	} else {
		s.Walk(mid, w.here.Spot.Line+15)
	}
	s.A.Dir = Front
	// the song
	w.cue = "birthday"
	const per = 32
	line := 0
	var at *Actor
	for t := 0; line <= len(birthdaySong); t++ {
		w.swayAll(t, per, 5)
		if t%per == 0 {
			g.Sound([]string{"kick", "hat", "snare", "hat"}[t/per%4])
		}
		if t%(per*4) == 0 {
			if line < len(birthdaySong) {
				q := birthdaySong[line]
				if at = w.actorOf(q.Who); at == nil || at.Place != w.here {
					at = s.A
				}
				at.speak(q.T, w.Name)
				at.bubbleT = per * 4
				w.fly(at, "note")
			}
			line++
		}
		s.A.set = []string{"sing", "clap"}[t/(per*4)&1]
		if w.quits() && t > 30 {
			break
		}
		s.Wait(1)
	}
	if at != nil {
		at.bubble, at.bubbleT = "", 0
	}
	w.swayAll(0, per, 0)
	s.A.set = ""
	s.A.Dir = Right
	w.cue = ""
	// the candles; one of them is from Null and does not take no for an answer
	q := &cakeOf{}
	for i := range q.lit {
		q.lit[i] = true
	}
	joke, again := 1+w.rnd.N(candles-2), 2
	b := &bout{Name: pick("Blow out the candles", "吹蜡烛"), Help: []string{g.keyName(KA), pick("hold to breathe in, let go to blow", "按住吸气，松开就吹")}}
	b.Draw = func(g *Game) {
		const cx, cy = W/2 + 96, H - 70
		n := 0
		for _, on := range q.lit {
			n += b2i(on)
		}
		for d := 200; d > 60; d -= 28 { // the light of the candles
			g.C.Glaze(cx-d, cy-110-d/3, 2*d, 110+2*d/3, px.RGB(255, 196, 110), n*2)
		}
		g.bigCake(q, cx, cy)
		if q.breath > 0 {
			g.shadeBox(cx-64, cy+20, 128, 14)
			g.C.Rect(cx-60, cy+24, 120*q.breath/256, 6, []uint8{px.Mint[3], px.Gold[4], px.Red[4]}[b2i(q.breath > 130)+b2i(q.breath > 236)])
		}
	}
	if inside {
		w.dark = true
	}
	held, blow, wait, puffs := false, 0, 30, 0
	s.bout(b, func(t int) bool {
		if t%6 == 0 {
			n := 0
			for _, on := range q.lit {
				n += b2i(on)
			}
			w.fire(mid, s.A.Y>>8+4, 70+n*8, px.RGB(255, 190, 110), 40+n*22+w.rnd.N(14), 7)
		}
		left := 0
		for _, on := range q.lit {
			left += b2i(on)
		}
		if blow > 0 {
			blow--
			q.gust = min(256, blow*16)
			if blow%8 == 4 && puffs > 0 && left > 0 {
				puffs--
				i := w.rnd.N(candles)
				for !q.lit[i] {
					i = (i + 1) % candles
				}
				q.lit[i], q.smoke[i] = false, 60
				g.Sound("puff")
			}
			if blow == 0 {
				s.A.set = ""
				wait = 16
			}
			return true
		}
		q.gust = 0
		if wait > 0 {
			wait--
			return true
		}
		if left == 0 {
			if again > 0 {
				again--
				q.lit[joke] = true
				g.Sound("pop")
				b.say([]string{pick("Null!", "空空！"), pick("Again?", "又来？")}[again], px.Glow[2])
				if a := w.actorOf("null"); a != nil && a.Place == w.here {
					a.speak(T("It is a very loyal candle.", "这根蜡烛很忠诚。"), w.Name)
				}
				wait = 20
				return true
			}
			return false
		}
		down := w.steered() && (g.In.Is(KA) || g.In.MHeld&1 != 0) || !w.steered() && q.breath < 130+w.rnd.N(60)
		switch {
		case down && q.breath < 256:
			if !held {
				held = true
				s.A.set = "yawn"
			}
			q.breath = min(256, q.breath+4)
		case held:
			puffs = 1 + q.breath/70
			if q.breath >= 256 { // too much of a good thing
				puffs = 1
				s.A.set = "cough"
				g.Sound("cough")
				b.say(pick("Too much air", "吸过头了"), px.Grey[6])
			} else {
				s.A.clip, s.A.set = nil, "blow"
				g.Sound("blow")
			}
			held, q.breath, blow = false, 0, 40
		}
		return true
	})
	w.board = nil
	w.dark = false
	s.A.Dir = Front
	s.A.set = "cheer"
	w.cheers(300)
	g.Sound("happy")
	s.Wait(60)
	s.A.set = ""
	// the wish
	if w.Flags["secret"] > 0 && w.Flags["secret"] < y {
		s.pick("hero", pick("Last year you had a wish and did not say it. Do not say it now either. Only: did it come true?", "去年你许了个愿，没说出来。现在也别说。只问一句：灵了吗？"), 0, pick("It did", "灵了"), pick("It is on its way", "还在路上"))
		s.Do("proud")
		delete(w.Flags, "secret")
	}
	k := s.pick("hero", pick("And now a wish, @. Here it also works if you say it out loud.", "该许愿了，@。在我们这儿，说出来也灵。"), -1, pick("A bit of luck for the days to come", "接下来的日子运气好一点"), pick("Something that glitters", "一样闪闪发光的东西"), pick("That everybody keeps coming by", "大家都常来坐坐"), pick("I will not tell", "不告诉你"))
	s.Hush()
	w.g.Sound("magic")
	w.fly(s.A, "stars")
	switch k {
	case 0:
		w.buff("luck")
		w.Flags["luck"] = int(w.Clock.Age) + 1440*b2i(w.Clock.Own)*3 + 4320*b2i(!w.Clock.Own)
	case 1:
		w.post("oracle", T("Somebody has wished for something that glitters. It was lying about here anyway.", "有人许愿想要一样闪闪发光的东西。反正它一直躺在我这儿。"), One(w.rnd, []string{"topaz", "amethyst", "pearl"}), 1)
		w.g.Toast("letter", pick("Something is in the letter box", "信箱里有东西到了"))
	case 2:
		for _, f := range w.folk {
			if q := w.Friends[f.def.ID]; q.Met {
				q.P = min(100, q.P+3)
				if f.Place == w.here {
					f.emote("heart", 120)
				}
			}
		}
	default:
		w.Flags["secret"] = y
		s.Say("hero", T("Good. Then I will not ask. I will only be very curious.", "好，那我不问。我就是特别好奇而已。"))
	}
	// and now everybody outside, heads up
	s.Say("hero", T("There is one more thing. It needs a lot of sky.", "还有一样东西，得用上一整片天空。"))
	s.Hush()
	line = w.places["fair"].Spot.Line
	if inside {
		g.Turn(turnPage, "", false, func() {
			w.partying, w.dark = 0, false
			w.setFairGround(w.feast)
			w.goTo("fair", 180, line+15, Away)
			w.loose()
			w.afar = true
		})
		g.Sound("page")
		s.Wait(2)
		s.settle()
	} else {
		s.A.Dir = Away
		s.stepBack(true)
	}
	s.A.set = "stargaze"
	name := w.Name
	if n := len([]rune(name)); n == 0 || n > 6 {
		name = pick("YOU", "你")
	}
	for i, k := range []string{"", "ring", "text:" + pick("HAPPY", "生日"), "text:" + pick("BIRTHDAY", "快乐"), "text:" + name, "heart", "crab"} {
		x := []int{110, 250, 108, 250, 180, 100, 262}[i]
		w.rocket(x, line-2, k)
		s.Wait([]int{40, 70, 30, 170, 190, 40, 60}[i])
		if i == 4 {
			w.cheers(300)
		}
	}
	for i := range 5 {
		w.rocket(80+i*50, line-2, []string{"willow", "", "ring", "", "willow"}[i])
		s.Wait(12)
	}
	s.Wait(170)
	s.A.set = ""
	s.stepBack(false)
	return 3
}
