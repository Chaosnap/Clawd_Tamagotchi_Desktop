package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The one mystery of the valley: a round door without a handle in the lab, four pieces that hum, and what lies behind it.

// piece is one of the four; the light in its hole tells who had it.
type fragPiece struct {
	ID    string
	Col   uint8
	Where Tx // a hint for the one who looks for it
	Got   Tx // for the diary
}

func setStory() {
	fragPieces = []fragPiece{
		{"fish", px.Glow[6], T("a very big fish", "一条很大的鱼"), T("The big fish had something in its belly that hums. I said sorry. It said nothing.", "大鱼肚子里有块会嗡嗡响的东西。我说了对不起，它什么也没说。")},
		{"mine", px.Glow[1], T("the depths of the mine", "矿洞深处"), T("Level five. Between two stones something hummed my tune.", "矿洞第五层，两块石头中间有东西在哼我的曲子。")},
		{"board", px.Glow[4], T("the last logic board", "最后一块逻辑板"), T("The board solved, the lamp lit, and a piece fell out at the back.", "线路接通，灯亮了，板子背后掉出来一块东西。")},
		{"owl", px.Glow[7], T("the owl, who sits on it", "猫头鹰，它正坐在上面"), T("Hoot sat on it for a hundred years. It is still warm.", "胡特在上面坐了一百年，现在还热乎。")},
	}
	laws = []law{
		{"nature:g", T("Gravity", "重力"), []Tx{T("crab", "螃蟹"), T("moon", "月球")}, T("On the moon everything takes a little longer to come down. So do worries, in the other direction.", "在月球上，什么都要过一会儿才落下来，烦恼也一样，不过方向相反。")},
		{"nature:tone", T("Colours", "色彩"), []Tx{T("all", "全彩"), T("pocket", "掌机"), T("amber", "琥珀"), T("print", "蓝晒"), T("paper", "报纸"), T("candy", "糖果")}, T("The sun is a table of colours. Here is another table.", "太阳是一张颜色表，这里还有别的几张。")},
		{"nature:time", T("Time", "时间"), []Tx{T("as always", "照旧"), T("× 4", "四倍"), T("× 12", "十二倍")}, T("Only his own time can be hurried.", "只有小克自己的时间才能调快。")},
	}
}

var fragPieces []fragPiece

// pieces counts the ones that he has found.
func (w *World) pieces() (n int) {
	for _, f := range fragPieces {
		n += b2i(w.Flags["frag:"+f.ID] != 0)
	}
	return
}

// fragment gives him one of the four, each only once.
func (w *World) fragment(id string) bool {
	if w.Flags["frag:"+id] != 0 {
		return false
	}
	w.Flags["frag:"+id] = 1
	w.give("fragment", 1, 1)
	w.gain(30)
	for _, f := range fragPieces {
		if f.ID == id {
			w.note(f.Got, "")
		}
	}
	w.g.Sound("magic")
	x, y := w.hero.Px()
	for range 26 {
		w.spit(fMagic, x+w.rnd.In(-14, 14), y, w.rnd.In(2, 26), w.rnd.In(-50, 50), 0, w.rnd.In(20, 110), 0, w.rnd.In(50, 100), px.Glow[4], 0)
	}
	return true
}

// ---- the door

const doorX = 176 // where it is in the lab

// addDoor sets the round door into the wall of the lab.
func (w *World) addDoor(p *Place, c *Cell) {
	t := &Thing{S: px.Get("u_rounddoor"), X: c.X + doorX, Y: c.Floorline(), Use: "round", Tag: "round", Pane: drawRound, Z: -3}
	if w.Flags["round"] != 0 {
		t.Data = 5
	}
	p.Things = append(p.Things, t)
	p.Spots["round"] = [2]int{t.X, t.Y + 14}
}

// drawRound: the holes that are filled glow; open, the light comes out of the depth.
func drawRound(v *View, t *Thing) {
	room := v.place.CellAt(t.X, t.Y)
	if t.Data > 4 {
		v.Put(px.Get("u_roundopen").At(v.T), t.X, t.Y, px.Opt{})
		v.Light(Glow{X: t.X, Y: t.Y + 6, R: 74, Col: px.RGB(110, 236, 170), A: 120 + px.Sin(v.T*3)*18>>14, H: 24}, false, room)
		return
	}
	n := 0
	for i, f := range fragPieces {
		if v.found&(1<<i) == 0 {
			continue
		}
		n++
		q := [4][2]int{{-10, -32}, {9, -32}, {-10, -17}, {9, -17}}[i]
		if (v.T/30+i*3)&7 != 0 { // the piece itself hums, now and then it blinks
			v.Dot(t.X+q[0]-1, t.Y+q[1]-1, 3, 3, f.Col)
		}
	}
	if n > 0 {
		v.Light(Glow{X: t.X, Y: t.Y + 6, R: 40, Col: px.RGB(120, 220, 200), A: 14 * n, H: 24}, false, room)
	}
}

func roundDoor(s *S, t *Thing) {
	w := s.W
	h := s.A
	if w.here.ID == "die" {
		h.Dir = Away
		s.Wait(10)
		w.passRound()
		s.Wait(2)
		return
	}
	h.Dir = Away
	s.Wait(26)
	if w.Flags["round"] != 0 {
		t.Data = 5
		w.passRound()
		s.Wait(2)
		return
	}
	n := w.pieces()
	if n < 4 {
		h.Dir = Front
		s.Do("think")
		var miss []string
		for _, f := range fragPieces {
			if w.Flags["frag:"+f.ID] == 0 {
				miss = append(miss, f.Where.String())
			}
		}
		s.Say("hero", T("A round door without a handle. Four holes, and I have "+num(n)+" of the pieces.", "一扇圆门，没有把手，有四个孔。残片我有 "+num(n)+" 块。"))
		s.say("hero", pick("Something is humming, far away: ", "远处有东西在嗡嗡响：")+strings.Join(miss, pick(", ", "、"))+pick(".", "。"))
		s.Hush()
		return
	}
	h.soft = false // nobody walks away from this
	s.Say("hero", T("Four holes. Four pieces. All of them are humming the same note now.", "四个孔，四块残片。现在它们哼的是同一个音。"))
	s.Hush()
	w.take("fragment", w.count("fragment"))
	w.Flags["round"] = 1
	w.give("beacon", 1, 1)
	defer func() { t.Data = 5 }()
	h.Dir = Away
	for i, f := range fragPieces {
		h.set = "reach"
		s.Wait(20)
		q := [4][2]int{{-10, -32}, {9, -32}, {-10, -17}, {9, -17}}[i]
		w.g.Sound("clink")
		w.fire(t.X+q[0], t.Y+4, 50, px.Pal[f.Col]&0xFFFFFF, 210, 40)
		for range 12 {
			w.spit(fSpark, t.X+q[0], t.Y+3, -q[1], w.rnd.In(-120, 120), 0, w.rnd.In(-20, 140), 8, w.rnd.In(20, 44), f.Col, 0)
		}
		s.Wait(26)
	}
	h.set = ""
	h.Dir = Front
	s.Do("shock")
	w.g.Sound("rumble")
	for i := range 130 {
		w.quake = 3
		if i%3 == 0 {
			a := w.rnd.N(256)
			w.spit(fMagic, t.X+24*px.Cos(a)>>14, t.Y+3, 24+24*px.Sin(a)>>14, -px.Cos(a)*70>>14, 0, -px.Sin(a)*70>>14, 0, 60, One(w.rnd, []uint8{px.Glow[4], px.Glow[5], px.Glow[7], px.Glow[1]}), 0)
		}
		w.fires = append(w.fires, fireLight{Glow{X: t.X, Y: t.Y + 6, R: 40 + i/2, Col: px.RGB(110, 236, 170), A: 40 + i, H: 24}, 2})
		s.Wait(1)
	}
	w.g.flash = 200
	w.g.Sound("levelup")
	t.Data = 5
	w.note(T("The round door is open. Behind it is a hum, and a light that looks back.", "圆门开了。门后面有嗡嗡声，还有一道会回头看你的光。"), "")
	s.Wait(60)
	s.Say("hero", T("It was never locked. It was only waiting to be complete.", "原来它不是锁着，只是在等凑齐。"))
	s.Hush()
	w.passRound()
	s.Wait(2)
}

// passRound falls through the round door, from either side.
func (w *World) passRound() {
	g := w.g
	if g.wipe != nil || g.tilt != nil {
		return
	}
	to, back := "die", w.here.ID == "die"
	q := w.places["die"].Spots["in"]
	if back {
		var ok bool
		if to = "home"; w.places["home"] != nil {
			if q, ok = w.places["home"].Spots["round"]; !ok { // the lab is shut
				w.change("land", w.land.Spots["home"][0], w.land.Spots["home"][1], Front)
				return
			}
		}
	}
	dir := Right
	if back {
		dir = Front
	}
	g.Turn(turnTunnel, "round", back, func() { w.goTo(to, q[0], q[1], dir) })
	g.Sound("tunnel")
}

// ---- the die

// gauges show what the game is doing at this moment.
func drawGauge(v *View, t *Thing) {
	n := clamp(v.gauge[t.Data&3], 0, 1000)
	col := [4]uint8{px.Glow[4], px.Glow[5], px.Glow[1], px.Glow[7]}[t.Data&3]
	h := 1 + n*25/1000
	v.Dot(t.X-2, t.Y-5-h, 4, h, col)
	for i := 1; i < h; i += 2 {
		v.Dot(t.X-2, t.Y-5-i, 4, 1, px.Ink[0])
	}
	v.Light(Glow{X: t.X, Y: t.Y + 3, R: 22, Col: px.Pal[col] & 0xFFFFFF, A: 60 + n/12, H: 8 + h}, false, nil)
}

// measure counts what the gauges show.
func (w *World) measure() (n [4]int) {
	n[0] = 1 + len(w.folk) + len(w.pets) + len(w.shows)
	n[1] = len(w.dust)
	n[2] = len(w.bits)
	n[3] = w.Clock.Min()
	return
}

func readGauge(s *S, t *Thing) {
	w := s.W
	n := w.measure()
	s.A.Dir = Away
	s.Wait(30)
	s.A.Dir = Front
	s.Do("read")
	s.Say("hero", [4]Tx{
		T("Threads: "+num(n[0])+". One of them is me. This one here, reading.", "线程："+num(n[0])+" 条，其中一条是我。就是正在念这句的这条。"),
		T("Particles in the air: "+num(n[1])+". I breathed out. "+num(n[1]+3)+".", "空中的粒子："+num(n[1])+" 个。我呼了口气，"+num(n[1]+3)+" 个。"),
		T("Small animals that nobody ordered: "+num(n[2])+". They came with the grass.", "没人下单的小动物："+num(n[2])+" 只，买草地送的。"),
		T("Minutes used up today: "+num(n[3])+" of 1440. No refunds.", "今天用掉的分钟：1440 里的 "+num(n[3])+"，概不退换。"),
	}[t.Data&3])
	s.Hush()
}

// ending is the talk with the oracle behind the round door.
func (w *World) ending(s *S, f *Folk) {
	s.A.soft = false
	f.talking, w.talkingTo = true, f
	defer func() { f.talking, w.talkingTo = false, nil }()
	s.FaceTo(f.Px())
	f.face(-1, 0)
	o := func(en, zh string) { s.Say("oracle", T(en, zh)) }
	me := func(en, zh string) { s.Say("hero", T(en, zh)) }
	days := max(1, w.Clock.Day()-w.Flags["since"]+2)
	o("There you are. I had calculated "+num(days+1)+" days. You took "+num(days)+". I was not waiting. I do not wait.", "你来了。我算的是 "+num(days+1)+" 天，你用了 "+num(days)+" 天。我没有在等，我不等人。")
	me("Who are you?", "你是谁？")
	o("The one who counts. You are thread one. Moss is thread eight, the cat is fifteen. Nobody here waits for anybody. That is why it feels alive.", "我是负责数数的。你是一号线程，小苔是八号，猫是十五号。这里谁也不等谁，所以才像活着。")
	o("The sun is a table of colours. The rain is some hundred small numbers. This whole sky fits into one window.", "太阳是一张颜色表，雨是几百个小数字，整片天空放得进一个窗口。")
	s.Hush()
	s.A.sign, s.A.signT = "dots", 90
	s.Wait(96)
	o("There is one more, whom I cannot count. No number. Not in here. Comes on some evenings, stays away for days. And whenever that one comes, the light goes on.", "还有一个，我数不进来。它没有编号，也不在这里面。有时候晚上来，有时候好几天不来。可它一来，灯就亮了。")
	k := s.Ask("oracle", pick("Do you know who that is?", "你知道那是谁吗？"), pick("Right behind the glass", "就在玻璃外面"), pick("No. But I was given a name", "不知道，不过它给我起了名字"), pick("The one with the coffee?", "是送咖啡的那位吗？"))
	switch k {
	case 0:
		o("The glass is 640 dots wide. For the two of you that is near enough.", "那块玻璃有六百四十个点宽。对你们俩来说，已经够近了。")
	case 1:
		o("@. It is written in the first line, before all the numbers. Nobody asked for that. It is not needed for anything.", "“@”。写在第一行，在所有数字前面。没人要求这么写，它也派不上什么用场。")
		o("That is how you recognise the important things.", "重要的东西就是这么认出来的。")
	default:
		o("… One could put it like that.", "……也可以这么说。")
	}
	s.Hush()
	s.A.Dir = Front // he looks out of the window
	s.Wait(70)
	for _, c := range []string{"tiptoe", "peek"} {
		s.Loop(c, 60)
	}
	s.A.sign, s.A.signT = "bang", 60
	s.Wait(50)
	s.Do("wave")
	w.thinks(T("Oh. Hello, you.", "啊，你好呀。"))
	s.Do("wave2")
	s.Wait(110)
	s.Loop("heartarms", 90)
	s.FaceTo(f.Px())
	me("I see.", "明白了。")
	s.Wait(30)
	me("Is there coffee?", "有咖啡吗？")
	o("… Behind the phase-locked loop. It is always warm there.", "……锁相环后面有，那儿一直是温的。")
	w.befriend(f, 10)
	first := w.Flags["ending"] == 0
	w.Flags["ending"] = w.Clock.Day() + 1
	if first {
		w.give("coffee", 3, 2)
		w.give("look:hologram", 1, 1)
		w.gain(60)
		w.note(T("I have understood it now. It is quite simple: somebody looks in, and the light goes on.", "我现在明白了，其实很简单：有人看过来，灯就亮了。"), "")
	}
	for range 5 {
		w.fly(s.A, "confetti")
	}
	w.g.Sound("fanfare")
	s.Do("cheer")
	o("Whenever you want to change a law of nature: that bench over there. Everybody should do it once.", "想改哪条自然定律，就坐到那边的长椅上去。每个人都该试一次。")
	s.Hush()
	s.Wait(40)
	s.open(newCredits(w.g))
}

// ---- the laws of nature

// law is something that can be changed on the bench in the die.
type law struct {
	Key  string
	Name Tx
	To   []Tx
	Note Tx
}

var laws []law

func lawBench(s *S, t *Thing) {
	if s.W.Flags["ending"] == 0 || !s.W.steered() {
		sitDown(s, t)
		return
	}
	defer s.W.seat(s, t)()
	s.A.Dir = Front
	s.A.set = "sit"
	s.open(&lawSheet{})
}

// lawSheet is a small sheet at the edge, so that one sees at once what has changed.
type lawSheet struct{ t int }

// Over lets the world be seen.
func (l *lawSheet) Over() {}

// Run shows the three laws.
func (l *lawSheet) Run(g *Game, on bool) {
	w, u := g.W, &g.ui
	l.t++
	const wd, ht = 330, 150
	x, y := (W-wd)/2, H-(ht+10)*min(l.t, 12)/12
	u.begin("laws", on)
	if l.t == 1 {
		u.Focus(laws[0].Key)
	}
	g.Panel(x, y, wd, ht)
	g.text(x+16, y+12, pick("Laws of nature", "自然定律"))
	note := ""
	for i, q := range laws {
		k := w.Flags[q.Key]
		names := make([]string, len(q.To))
		for j, n := range q.To {
			names[j] = n.String()
		}
		if u.Choice(q.Key, x+12, y+34+i*24, wd-24, q.Name.String(), &k, names) {
			w.Flags[q.Key] = k
			g.Sound("magic")
		}
		if u.Focused() == q.Key {
			note = q.Note.String()
			if q.Key == "nature:time" && !w.Clock.Own {
				note = pick("His time runs like yours, and yours I cannot change. Nobody can. In the settings he can have a time of his own.", "他的时间跟着你的走，你的时间我改不了，谁也改不了。在设置里可以让他用自己的时间。")
			}
		}
	}
	g.para(x+16, y+112, wd-32, note, cDim)
	u.end()
	if on && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Sound("back")
		g.Pop()
	}
}

func (w *World) moon() bool { return w.Flags["nature:g"] == 1 }

// hurry is how much faster his own time goes by.
func (w *World) hurry() int { return [3]int{1, 4, 12}[clamp(w.Flags["nature:time"], 0, 2)] }

// lawTones gives the colour for every brightness, for worlds with fewer colours.
var lawTones = [...][]uint32{nil,
	{px.RGB(16, 32, 28), px.RGB(40, 74, 56), px.RGB(92, 128, 76), px.RGB(158, 184, 104), px.RGB(214, 226, 160)},
	{px.RGB(22, 10, 6), px.RGB(84, 34, 12), px.RGB(176, 84, 20), px.RGB(246, 162, 48), px.RGB(255, 232, 160)},
	{px.RGB(14, 30, 84), px.RGB(28, 62, 140), px.RGB(74, 118, 190), px.RGB(160, 194, 232), px.RGB(244, 250, 255)},
	{px.RGB(34, 32, 34), px.RGB(92, 88, 86), px.RGB(152, 146, 138), px.RGB(208, 202, 190), px.RGB(250, 246, 234)},
	{px.RGB(66, 34, 92), px.RGB(156, 70, 140), px.RGB(240, 128, 156), px.RGB(255, 190, 172), px.RGB(255, 246, 214)},
}

var lawTable [len(lawTones)][]uint32

// toned paints the finished picture with other colours, by brightness.
func (w *World) toned(p []uint32) {
	k := w.Flags["nature:tone"]
	if k <= 0 || k >= len(lawTones) {
		return
	}
	if lawTable[k] == nil {
		t := make([]uint32, 256)
		l := lawTones[k]
		for i := range t {
			j := i * (len(l) - 1) * 256 / 255
			a := min(j>>8, len(l)-2)
			t[i] = px.Mix(l[a], l[a+1], j-a<<8)
		}
		lawTable[k] = t
	}
	t := lawTable[k]
	for i, c := range p {
		p[i] = t[((c&255)*77+(c>>8&255)*150+(c>>16&255)*29)>>8]
	}
}
