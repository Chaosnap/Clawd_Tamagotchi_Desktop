package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The title: a real corner of the world at the hour, in the season and in the weather of the moment, with the letters of his name in
// the sky. The A is alive.

type title struct {
	t    int
	mode string // "": the menu; slots, settings, new, lang
	m    int    // ticks since the mode changed
	w    *World // the corner, in a game of its own that makes no sound
	eye  int    // where the picture floats round
	drop [5]int // ticks that a letter goes on hopping
	tab  int
	slot int    // the chosen one in the list of worlds
	band [2]int // the soft strip behind the chosen line: its y and its width, in sixteenths
	form form
}

func newTitle(g *Game) Screen {
	t := &title{}
	if !g.Set.Told {
		t.mode = "lang"
	}
	return t
}

// titled tells whether the title is shown.
func (g *Game) titled() bool { _, ok := g.stack[0].(*title); return ok }

// titleScene chooses the corner by the hour.
func (t *title) scene(g *Game) {
	d := &Game{C: g.C, In: &Input{Now: g.In.Now}, Files: noStore{}, Snd: noSpeaker{}, Set: g.Set, view: g.view}
	d.Set.Names, d.Set.Hints, d.Set.AutoMin = false, false, 0
	d.ui = UI{g: d, c: g.C, focus: map[string]string{}}
	wear := Outfit{}
	if h := g.heads(true)[clamp(g.Set.Last, 1, Slots)]; h != nil {
		wear = h.Wear
	}
	w := newWorld("", [2]int{}, false, 7)
	d.enter(w, 0)
	w.Wear = wear
	place, clips := "lake", []string{"sit", "stargaze", "sitdrink", "guitar"}
	x := 100
	switch m, winter := w.Clock.Min(), w.season() == 3; {
	case m >= 1180 || m < 60:
		place, x, clips = "campfire", 112, []string{"sit", "guitar", "sitdrink", "stargaze", "sing", "nap"}
	case m < 330:
		place, x, clips = "peak", 104, []string{"stargaze", "telescope", "sit", "sleepy", "nap"}
	case winter:
		place, x, clips = "spring", 128, []string{"bath", "stargaze", "sing", "bath", "nap"}
	case m < 600:
		place, x, clips = "lake", 150, []string{"fish", "fish", "sitdrink", "stretch"}
	case m < 1020:
		place, x, clips = []string{"seaside", "glade"}[w.Clock.Day()&1], 110, []string{"idle_look", "sit", "bubbles", "kite", "read", "dance"}
	default:
		place, x, clips = "lake", 150, []string{"sit", "guitar", "fish", "sitdrink"}
	}
	p := w.places[place]
	y := p.Spots["in"][1]
	w.here = p
	if place == "spring" {
		y = p.Spot.Line + 16
		w.hero.robe, w.hero.quilt = &Outfit{Skin: wear.Skin, Hat: "towel"}, 3
	}
	w.hero.put(p, x, y)
	w.camTo = &[2]int{x - 30, y - 34}
	hx, hy := w.hero.Px()
	w.camAt, w.camWas, w.lead = p, [2]int{hx, hy}, [2]int{x - 30 - hx, y - 34 - hy + 28}
	t.eye = w.camTo[0]
	w.folk, w.pets = nil, nil
	w.run(&w.hero.Actor, true, func(s *S) {
		for i := 0; ; i++ {
			c := clips[i%len(clips)]
			if k := Clips[c]; k == nil || !k.Loop {
				s.Do(c)
			} else {
				s.A.set = c
				s.Wait(700)
				s.A.set = ""
			}
			s.Wait(60)
			if place != "spring" && i%2 == 1 {
				s.Walk(x+[]int{-14, 10, 0, 16}[i/2%4], y)
				s.Wait(90)
			}
		}
	})
	t.w = w
}

var letters = [5]string{"j_logo_c", "j_logo_l", "j_logo_a", "j_logo_w", "j_logo_d"}

// Run lets the corner live and shows the menu.
func (t *title) Run(g *Game, on bool) {
	if t.w == nil {
		t.scene(g)
		g.Tune("title")
	}
	t.t++
	t.m++
	w, c, u := t.w, g.C, &g.ui
	w.g.In = &Input{Now: g.In.Now, any: 1 << 20}
	w.g.T++
	w.g.Set.Simple, w.g.Set.Calm, w.g.Set.Shake = g.Set.Simple, g.Set.Calm, g.Set.Shake
	w.tick()
	w.air.Fog, w.airTo.Fog = min(w.air.Fog, 120), min(w.airTo.Fog, 120) // he has to be seen
	w.g.toasts = nil
	w.camTo[0] = t.eye + px.Sin(t.t/8)*12>>14 // the picture floats to and fro
	w.camera()
	w.g.paintWorld(w)

	// darker at the left, where the menu is
	for i := 0; i < 320; i += 8 {
		c.Glaze(i, 0, 8, H, px.RGB(18, 12, 34), (320-i)*130/320)
	}
	if t.mode != "" {
		c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(t.m*14, 120))
	} else {
		t.logo(g, on)
	}
	switch t.mode {
	case "":
		t.menu(g, on)
	case "lang":
		t.language(g, on)
	case "slots":
		t.slots(g, on)
	case "settings":
		x, y := 48, 24
		g.Window(x, y, W-96, H-52, pick("Settings", "设置"), 2)
		u.begin("title-settings", on)
		if u.Key(KMenu, x+W-106-capWidth(g.keyName(KMenu)), y+3) {
			t.turn(g, "")
		}
		g.settingsPage(&t.tab, nil, x+14, y+32, W-124, H-104)
		u.end()
		t.leave(g, on)
	case "new":
		t.register(g, on)
	}
	s := "v" + Version + pick("   fan work, not official; Clawd belongs to Anthropic", "   非官方同人作品，Clawd 属于 Anthropic")
	px.Text10.Outlined(c, 12, H-18, s, px.Wood[7], px.Ink[1])
	s = w.airTo.Name().String() + " " + num(w.airTo.Temp) + "°   " + w.Clock.Wall().String() + "  " + clockText(w.Clock.Min())
	px.Text10.Outlined(c, W-12-px.Text10.Width(s), H-18, s, px.Wood[7], px.Ink[1])
}

// Version is set when a release is built.
var Version = "0.1"

func (t *title) turn(g *Game, mode string) {
	t.mode, t.m = mode, 0
	g.ui.field = ""
	g.Sound("tab")
}

func (t *title) leave(g *Game, on bool) {
	if on && g.ui.field == "" && t.m > 2 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		t.turn(g, "")
	}
}

// logo drops the letters into the picture. They can be pushed; every one has its own note.
func (t *title) logo(g *Game, on bool) {
	c, in := g.C, g.In
	x := 56
	snow := t.w.season() == 3
	for i, n := range letters {
		s := px.Get(n)
		f := s.F[0]
		if n == "j_logo_a" && (t.t%230 < 7 || t.t%230 > 14 && t.t%230 < 20) {
			f = s.F[1]
		}
		if snow {
			f = capped(f, 3)
		}
		lw := f.W * 2
		at := t.t - 24 - i*7
		dy := 0
		switch { // falls, and bounces twice
		case at < 0:
			x += lw + 8
			continue
		case at < 20:
			dy = -(20 - at) * (20 + at) * 160 / 400
		case at < 40:
			k := at - 30
			dy = -(100 - k*k) * 14 / 100
		case at < 52:
			k := at - 46
			dy = -(36 - k*k) * 5 / 36
		}
		if at == 20 {
			g.Sound("pluck" + num([]int{0, 4, 7, 9, 12}[i]))
		}
		if at > 60 {
			hot := on && in.in(x, 34, lw, 58)
			if t.drop[i] > 0 {
				t.drop[i]--
				dy -= t.drop[i] * (24 - t.drop[i]) * 14 / 144 // it hops
			} else if hot && (in.MHit&1 != 0) {
				t.drop[i] = 24
				g.Sound("pluck" + num([]int{0, 4, 7, 9, 12}[i]))
			} else if hot {
				dy -= 2
			}
			if k := (t.t - 400) % 720; k >= i*8 && k < i*8+16 && t.t > 400 { // now and then a wave runs through them
				q := k - i*8
				dy -= q * (16 - q) * 6 / 64
			}
		}
		dy &^= 1
		o := px.Opt{W: f.W * 2, H: f.H * 2}
		c.Glaze(x+4, 94, lw-4, 3, px.RGB(18, 12, 34), max(0, 90+dy))
		sh := o
		sh.Tint, sh.TintA, sh.Alpha = px.RGB(18, 12, 34), 255, 90
		c.Draw(f, x+f.AX*2+4, 94+dy+4, sh)
		c.Draw(f, x+f.AX*2, 94+dy, o)
		x += lw + 8
	}
	if t.t > 84 {
		s := "T A M A G O T C H I"
		px.Text12.Outlined(c, 60, 104, s, px.Gold[5], px.Ink[1])
		z := pick("a small town for one orange crab", "和小克一起过日子")
		px.Text12.Outlined(c, 60+px.Text12.Width(s)+16, 104, z, px.Wood[8], px.Ink[1])
	}
}

func (t *title) menu(g *Game, on bool) {
	c, u := g.C, &g.ui
	if t.t < 70 {
		if on && (g.In.any == 0 && t.t > 6) {
			t.t = 100 // whoever is in a hurry
		}
		return
	}
	type line struct{ id, text, small string }
	var l []line
	any := false
	for _, h := range g.heads(false)[1:] {
		any = any || h != nil
	}
	last := clamp(g.Set.Last, 1, Slots)
	if h := g.heads(false)[last]; h != nil {
		l = append(l, line{"go", pick("Continue", "继续"), h.Name + pick(", day ", "，第 ") + num(int(h.Clock.Age/1440)+1) + pick("", " 天")})
	}
	l = append(l, line{"new", pick("New world", "新的世界"), ""})
	if any {
		l = append(l, line{"slots", pick("Worlds", "存档"), ""})
	}
	l = append(l, line{"settings", pick("Settings", "设置"), ""}, line{"quit", pick("Leave", "离开"), ""})
	u.begin("title"+num(len(l)), on)
	const y, high = 142, 36
	at, used := -1, ""
	for i, q := range l {
		hot, hit := u.Area(q.id, 40, y+i*high, 250, high-2)
		u.own()
		if hot {
			at = i
		}
		if hit {
			used = q.id
		}
	}
	extra := func(i int) int {
		if l[i].small == "" {
			return 0
		}
		return px.Text12.Width(l[i].small) + 14
	}
	if at >= 0 { // a soft strip and a line glide to what is chosen
		to := [2]int{(y + at*high) * 16, (px.Text12.Width(l[at].text)*2 + extra(at)) * 16}
		if t.band[0] == 0 {
			t.band = [2]int{to[0], 0}
		}
		for i := range to {
			if d := to[i] - t.band[i]; abs(d) < 24 {
				t.band[i] = to[i]
			} else {
				t.band[i] += d / 3
			}
		}
		by, bw := t.band[0]/16, t.band[1]/16
		for i := 0; i < bw+96; i += 4 {
			c.Glaze(28+i, by, 4, high-2, px.RGB(18, 12, 34), min(i*5, (bw+96-i)*3, 150))
		}
		c.Rect(62, by+high-6, bw&^1, 2, px.Crab[3])
	}
	for i, q := range l {
		in := clamp((t.t-70-i*5)*20, 0, 200)
		x, ly, col := 62-(200-in)*(200-in)/200, y+i*high, px.Wood[8]
		if i == at {
			col = px.Gold[5]
		}
		px.Text12.Big(c, x+2, ly+4, q.text, px.Ink[1])
		px.Text12.Big(c, x, ly+2, q.text, col)
		if q.small != "" {
			px.Text12.Outlined(c, x+px.Text12.Width(q.text)*2+14, ly+10, q.small, px.Wood[7], px.Ink[1])
		}
	}
	for _, q := range l {
		if q.id != used {
			continue
		}
		switch q.id {
		case "go":
			t.play(g, last)
		case "new":
			t.form = form{name: "小克", month: 0, day: 1}
			if g.Set.English {
				t.form.name = "Clawd"
			}
			t.turn(g, "new")
		case "slots", "settings":
			t.turn(g, q.id)
		case "quit":
			g.Quit = true
		}
	}
	u.end()
}

// play goes into a world.
func (t *title) play(g *Game, slot int) {
	g.Sound("door")
	g.Wipe(curtainClawd, func() {
		w := readWorld(g, slot)
		if w == nil {
			g.Toast("", pick("This world cannot be read.", "这个世界读不出来了。"))
			return
		}
		t.w.leave()
		g.toasts = nil
		g.enter(w, slot)
		g.Set.Last = slot
		g.SaveSettings()
		g.Swap(&play{})
	})
}

func (t *title) language(g *Game, on bool) {
	u := &g.ui
	g.Panel(W/2-150, 150, 300, 104)
	px.Text12.Center(g.C, W/2-126, 168, 120, "你好！", cInk)
	px.Text12.Center(g.C, W/2+6, 168, 120, "Hello!", cInk)
	u.begin("lang", on)
	if u.Button("zh", W/2-126, 196, 120, 34, "中文") {
		g.Set.English, g.Set.Told = false, true
		g.SaveSettings()
		t.turn(g, "")
	}
	if u.Button("en", W/2+6, 196, 120, 34, "English") {
		g.Set.English, g.Set.Told = true, true
		g.SaveSettings()
		t.turn(g, "")
	}
	u.end()
}

func (t *title) slots(g *Game, on bool) {
	u := &g.ui
	x, y := 50, 42
	g.Window(x, y, 540, 278, pick("Worlds", "存档"), 1)
	u.begin("title-slots", on)
	if u.Key(KMenu, x+530-capWidth(g.keyName(KMenu)), y+3) {
		t.turn(g, "")
	}
	for i := 1; i <= Slots; i++ {
		cx, cy := x+12+(i-1)%3*(cardW+6), y+34+(i-1)/3*(cardH+8)
		_, hit := g.slotCard("slot"+num(i), cx, cy, i, i == g.Set.Last)
		if hit && g.heads(false)[i] != nil {
			t.play(g, i)
		} else if hit {
			g.Sound("no")
		}
	}
	at, ok := after(u.Focused(), "slot")
	if ok && u.on {
		t.slot = at
	}
	by := y + 243
	if u.Button("shut", x+12, by, 100, 24, pick("Back", "返回")) {
		t.turn(g, "")
	}
	if h := g.heads(false)[clamp(t.slot, 1, Slots)]; h != nil {
		k := clamp(t.slot, 1, Slots)
		if u.Button("erase", x+396, by, 130, 24, pick("Erase place ", "删除第 ")+num(k)+pick("", " 格")) {
			g.Ask(pick("Erase the world of ", "真的要删掉")+h.Name+pick("? It cannot be brought back.", "的世界吗？删了就找不回来了。"), pick("Erase", "删除"), true, func() {
				g.Files.Remove(slotName(k))
				g.heads(true)
				g.Sound("paper")
			})
		}
	}
	u.end()
	t.leave(g, on)
}

// ---- a new world: the form at the registration office

type form struct {
	name       string
	month, day int // of the player's birthday; month 0: not told
	own        bool
	stay       bool // he waits when nobody steers
	skin, look int
	stamp      int // ticks since it was stamped
}

var firstSkins = []string{"", "pink", "mint", "purple", "green", "red"}
var firstLooks = []string{"plain", "beanie", "hoodie", "rain", "starband", "paperboat"}

func (f *form) wear() Outfit {
	o := LookOf(firstLooks[f.look]).Outfit
	o.Skin = firstSkins[f.skin]
	return o
}

func (t *title) register(g *Game, on bool) {
	c, u, f := g.C, &g.ui, &t.form
	x, y, wd, ht := 92, 10, 456, 340
	slide := max(0, 12-t.m)
	y += slide * slide * 2
	// the paper
	c.Glaze(x+6, y+ht, wd-6, 6, px.RGB(18, 12, 34), 110)
	c.Rect(x, y, wd, ht, px.Wood[6])
	c.Rect(x+2, y+2, wd-4, ht-4, px.Grey[7])
	c.Rect(x+10, y+10, wd-20, 2, px.Crab[3])
	c.Rect(x+10, y+ht-12, wd-20, 2, px.Crab[3])
	px.Text12.Big(c, x+22, y+20, pick("Registration", "居民登记表"), px.Ink[2])
	px.Text10.Text(c, x+24, y+48, pick("for persons, crabs and others", "人类、螃蟹及其他居民通用"), cDim, -1)
	u.begin("new", on && f.stamp == 0)
	// the photograph
	px0, py0 := x+24, y+70
	g.meadowBox(px0, py0, 132, 116)
	o := f.wear()
	g.figure(&o, px0+66, py0+106, 4, [4]int{px0 + 2, py0 + 2, 128, 112}, "")
	if u.Button("skin", px0, py0+124, 132, 24, pick("Shell: ", "壳：")+skinByID[firstSkins[f.skin]].Name.String()) {
		f.skin = (f.skin + 1) % len(firstSkins)
	}
	if u.Button("look", px0, py0+152, 132, 24, pick("Wears: ", "穿：")+LookOf(firstLooks[f.look]).Name.String()) {
		f.look = (f.look + 1) % len(firstLooks)
	}
	// the questions
	fx, fw := x+180, wd-204
	g.dim(fx, y+56, pick("What is he called?", "他叫什么名字？"))
	u.Field("name", fx, y+74, fw, &f.name, 12)
	g.dim(fx, y+104, pick("When is your birthday? He would like to know.", "你的生日是哪天？他想知道。"))
	m := []string{pick("not telling", "先不说")}
	for i := range 12 {
		m = append(m, pick(months[i], num(i+1)+" 月"))
	}
	u.Choice("month", fx, y+122, fw, pick("Month", "月份"), &f.month, m)
	if f.month > 0 {
		n := [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[f.month-1]
		var d []string
		for i := range n {
			d = append(d, num(i+1)+pick("", " 日"))
		}
		k := clamp(f.day, 1, n) - 1
		u.Choice("day", fx, y+144, fw, pick("Day", "日子"), &k, d)
		f.day = k + 1
	}
	g.dim(fx, y+174, pick("How does time go by?", "时间怎么走？"))
	k := b2i(f.own)
	if u.Choice("clock", fx, y+192, fw, pick("Time", "时间"), &k, []string{pick("like here", "和现实同步"), pick("his own", "小克的时间")}) {
		f.own = k == 1
	}
	px.Text10.Text(c, fx+6, y+214, [2]Tx{T("Your clock, your seasons, your festivals.", "跟着你的钟表、季节和节日走。"), T("A day is 24 minutes, a season is a week.", "一天 24 分钟，一季七天。")}[k].String(), cDim, -1)
	g.dim(fx, y+236, pick("And when nobody steers?", "没人操作的时候呢？"))
	alone := !f.stay
	if u.Toggle("alone", fx, y+254, fw, pick("He lives by himself", "小克自己过日子"), &alone) {
		f.stay = !alone
	}
	px.Text10.Text(c, fx+6, y+276, [2]Tx{T("He is up to something. Any key takes over.", "自己吃饭、出门、串门，你一操作就换你来。"), T("He stays where he is and waits for you.", "待在原地，等你回来。")}[b2i(f.stay)].String(), cDim, -1)
	if u.Button("stamp", x+wd-136, y+ht-42, 112, 26, pick("Stamp it", "盖章入住")) {
		free := 0
		for i := Slots; i >= 1; i-- {
			if g.heads(false)[i] == nil {
				free = i
			}
		}
		if free == 0 {
			g.Toast("", pick("All six places are taken. Erase a world first.", "六个位置都满了，先删掉一个世界吧。"))
			t.turn(g, "slots")
		} else {
			f.stamp = 1
			g.Sound("axe")
		}
	}
	if u.Button("shut", x+24, y+ht-42, 72, 26, pick("Back", "返回")) {
		t.turn(g, "")
	}
	u.end()
	if f.stamp == 0 {
		t.leave(g, on)
		return
	}
	// the stamp comes down
	f.stamp++
	s := max(0, 10-f.stamp)
	sx, sy, r := x+142, y+176, 34+s*8 // over the corner of the picture
	col := px.Pal[px.Red[3]]
	for j := -r; j <= r; j += 2 {
		for i := -r; i <= r; i += 2 {
			d := i*i + j*j
			if d <= r*r && d >= (r-5)*(r-5) || d <= (r-9)*(r-9) && d >= (r-12)*(r-12) {
				if hash(i, j, 12)%9 != 0 {
					c.Box(sx+i, sy+j, 2, 2, col)
				}
			}
		}
	}
	if s == 0 {
		px.Text12.Big(c, sx-px.Text12.Width(pick("OK", "入住")), sy-12, pick("OK", "入住"), px.Red[3])
	}
	if f.stamp == 60 {
		g.Wipe(curtainClawd, func() { t.begin(g) })
	}
}

// begin makes the world out of the form.
func (t *title) begin(g *Game) {
	f := &t.form
	slot := 0
	for i := Slots; i >= 1; i-- {
		if g.heads(true)[i] == nil {
			slot = i
		}
	}
	if slot == 0 {
		return
	}
	name := f.name
	if name == "" {
		name = pick("Clawd", "小克")
	}
	b := [2]int{f.month, f.day}
	if f.month == 0 {
		b = [2]int{}
	}
	w := newWorld(name, b, f.own, int(civil(g.In.Now)*7919+int64(g.T))&0x7FFFFFF)
	w.Stay = f.stay
	t.w.leave()
	g.toasts = nil
	w.Wear, w.Look = f.wear(), firstLooks[f.look]
	g.enter(w, slot)
	w.Looks[w.Look] = true
	if s := w.Wear.Skin; s != "" {
		w.Flags["skin:"+s] = 1
	}
	g.Set.Last = slot
	g.SaveSettings()
	w.save(g, slot)
	g.Swap(&play{})
	w.intro()
}
