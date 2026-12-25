package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The title: a small stage (stages.go), the word over it (title_word.go) and one row of choices below. Every time another scene comes.

type title struct {
	t    int
	mode string // "": the menu; slots, settings, new, lang
	m    int    // ticks since the mode changed
	q    *stage
	at   int // which scene it is
	fade int // 0: black .. 256
	word word
	bar  [2]int // the light under the choice: its middle and its half, in sixteenths
	tab  int
	slot int // the chosen one in the list of worlds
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

// after so many ticks without anybody another scene comes
const sceneTicks = 100 * 60

// raise lets the next scene begin.
func (t *title) raise(g *Game, first bool) {
	n := len(stageIDs)
	if first {
		t.at = mod(g.Set.Turn, n)
	} else {
		t.at = (t.at + 1) % n
	}
	if k := g.Set.Stage; k > 0 {
		t.at = (k - 1) % n
	} else {
		g.Set.Turn = (t.at + 1) % n
	}
	if first && g.Set.Stage == 0 {
		g.SaveSettings()
	}
	if t.q != nil {
		t.q.close()
	}
	t.q = newStage(g, stageIDs[t.at], false)
}

// Run lets the scene live and shows the menu.
func (t *title) Run(g *Game, on bool) {
	if t.q == nil {
		t.raise(g, true)
	}
	t.t++
	t.m++
	to := 256
	switch q := t.q; {
	case t.mode == "lang" && q.t == 0: // it waits in the dark until one knows in which language it goes on
		to = 170
	case g.Set.Stage > 0 && t.at != (g.Set.Stage-1)%len(stageIDs), g.Set.Stage == 0 && t.mode == "" && g.In.any > sceneTicks && q.t > sceneTicks:
		if to = 0; t.fade == 0 {
			t.raise(g, false)
		}
	}
	t.fade += clamp(to-t.fade, -12, 8)
	c, u, q := g.C, &g.ui, t.q
	if t.mode != "lang" || q.t > 0 {
		q.tick()
	}
	if t.word.t > 0 || q.t >= q.lit+22 {
		t.word.t++
	}
	q.d.Hush = min(t.word.t*6, 256)
	g.sparing(t.mode == "" && t.word.t < 100, func() { q.paint(c, t.fade) })

	if t.mode == "" {
		t.word.draw(g, on)
		t.menu(g, on)
		t.small(g)
		return
	}
	if t.mode != "lang" {
		c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(t.m*14, 130))
	}
	switch t.mode {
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
}

// small print: what this is, and what the day outside is like.
func (t *title) small(g *Game) {
	w, a := t.q.w, clamp((t.word.t-menuAt-20)*4, 0, 116)
	if w.Clock.Civ = civil(g.In.Now); w.airMin != w.Clock.Civ {
		w.setAir()
	}
	f, what := px.Text10, pick("fan work, not official; Clawd belongs to Anthropic", "非官方同人作品，Clawd 属于 Anthropic")
	if Version != "" {
		what = "v" + Version + "   " + what
	}
	f.Ink(g.C, 12, H-15, what, wordCream, wordNight, 0, a)
	s := w.airTo.Name().String() + " " + num(w.airTo.Temp) + "°   " + w.Clock.Wall().String() + "  " + clockText(w.Clock.Min())
	f.Ink(g.C, W-12-f.Width(s), H-15, s, wordCream, wordNight, 0, a)
}

// Version is set when a release is built.
var Version = "1.2"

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

func (t *title) menu(g *Game, on bool) {
	if t.word.t < menuAt {
		if on && g.In.any == 0 && t.m > 6 { // whoever is in a hurry
			t.q.hurry()
			t.word.t, t.fade = menuAt+40, 256
		}
		return
	}
	var l []menuLine
	any := false
	for _, h := range g.heads(false)[1:] {
		any = any || h != nil
	}
	last := clamp(g.Set.Last, 1, Slots)
	if h := g.heads(false)[last]; h != nil {
		l = append(l, menuLine{"go", pick("Continue", "继续"), h.Name + pick(", day ", "，第 ") + num(int(h.Clock.Age/1440)+1) + pick("", " 天")})
	}
	l = append(l, menuLine{"new", pick("New world", "新的世界"), ""})
	if any {
		l = append(l, menuLine{"slots", pick("Worlds", "存档"), ""})
	}
	l = append(l, menuLine{"settings", pick("Settings", "设置"), ""}, menuLine{"quit", pick("Leave", "离开"), ""})
	used := t.choices(g, on, t.word.t-menuAt, l)
	switch used {
	case "":
		if on && g.ui.over < 0 && g.In.MHit&1 != 0 {
			t.q.touched(g.In.MX, g.In.MY)
		}
	case "go":
		if g.reel {
			g.Sound("door")
			g.roll()
			break
		}
		t.play(g, last)
	case "new":
		t.form = form{name: "小克", month: 0, day: 1}
		if g.Set.English {
			t.form.name = "Clawd"
		}
		t.turn(g, "new")
	case "quit":
		g.Quit = true
	default:
		t.turn(g, used)
	}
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
		t.q.close()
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
	t.q.close()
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
