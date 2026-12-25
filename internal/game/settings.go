package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Settings and saves; the title shows the same pages as the little computer.

var setTabs = []Tx{T("Picture", "画面"), T("Sound", "声音"), T("Game", "玩法"), T("Keys", "按键")}

// waits are the times that can be chosen for "he lives by himself when nobody has steered for", in seconds.
var waits = []int{10, 30, 60, 120, 300, 600, 1800}

func (p *computer) settings(g *Game, w *World, x, y, wd, ht int) {
	t := p.tab["set"]
	g.settingsPage(&t, w, x, y, wd, ht)
	p.tab["set"] = t
}

// settingsPage changes the settings; everything takes effect at once. Left and right change what is chosen.
func (g *Game) settingsPage(tab *int, w *World, x, y, wd, ht int) {
	u, s := &g.ui, &g.Set
	names := make([]string, len(setTabs))
	for i, t := range setTabs {
		names[i] = t.String()
	}
	*tab = clamp(*tab, 0, len(names)-1)
	u.Tabs(x, y, wd, tab, names...)
	old := *s
	const cw = 344
	n := 0
	row := func() int { n++; return y + 9 + n*23 }
	help := ""
	hint := func(id string, t Tx) {
		if u.Focused() == id {
			help = t.String()
		}
	}
	two := func(id, label string, v *bool, a, b string) {
		k := b2i(*v)
		if u.Choice(id, x, row(), cw, label, &k, []string{a, b}) {
			*v = k == 1
		}
	}
	switch *tab {
	case 0:
		sizes := []string{pick("as fits", "自动"), "640×360", "1280×720", "1920×1080", "2560×1440", "3200×1800", "3840×2160"}
		u.Choice("size", x, row(), cw, pick("Window", "窗口大小"), &s.Size, sizes)
		hint("size", T("Every pixel stays a square, so the window grows in whole steps. You can also pull at its edge.", "每个像素都保持正方形，所以窗口按整数倍放大。也可以直接拖窗口的边。"))
		u.Toggle("full", x, row(), cw, pick("Full screen", "全屏"), &s.Full)
		hint("full", T("F11 switches at any time, Alt+Enter too.", "随时可以按 F11 或 Alt+回车切换。"))
		u.Toggle("mini", x, row(), cw, pick("Mini window", "迷你窗口"), &s.Mini)
		hint("mini", T("A small window above all others, for the corner of the desktop. He lives in it while you work.", "一个总在最前面的小窗口，摆在桌面角落。你干活，他在里面过日子。"))
		if k := [3]int{1, 0, 2}[clamp(s.Hud, 0, 2)]; u.Choice("hud", x, row(), cw, pick("Instruments", "界面显示"), &k, []string{pick("always", "完整"), pick("when wanted", "极简"), pick("hidden", "隐藏")}) {
			s.Hud = [3]int{hudFull, hudSlim, hudNone}[k]
		}
		hint("hud", [3]Tx{T("Only the hour is there. The belt, his needs and the map come when they are wanted: when you choose something, at the edge of the window, or with H.", "画面上只留一个时间。换物品、鼠标移到边上，或者按 H 的时候，物品栏、状态和地图才出来，过一会儿自己退下。"), T("The strip, the map and the belt are always there.", "状态、地图和物品栏一直都在。"), T("Nothing but the world. H shows everything for a moment.", "画面上什么都不放。想看的时候按一下 H。")}[clamp(s.Hud, 0, 2)])
		two("light", pick("Light", "光影"), &s.Simple, pick("fine", "精致"), pick("simple", "简单"))
		hint("light", T("Simple light has no shadows of lamps, no glow and no layers of fog.", "简单模式没有灯影、泛光和层层的雾，更省电。"))
		two("rate", pick("Pictures a second", "每秒画面"), &s.Calm, "60", "30")
		hint("rate", T("Thirty pictures a second keep a laptop cool.", "30 帧能让笔记本更凉快。"))
		u.Toggle("scan", x, row(), cw, pick("Scan lines", "扫描线"), &s.Scan)
		hint("scan", T("Like a television from the year in which pixels were born.", "像像素刚出生那年的电视机。"))
		u.Toggle("shake", x, row(), cw, pick("Shaking and flashes", "震动和闪光"), &s.Shake)
		scenes := []string{pick("by turns", "轮流换")}
		for _, q := range stageNames {
			scenes = append(scenes, q.String())
		}
		u.Choice("stage", x, row(), cw, pick("Title", "标题画面"), &s.Stage, scenes)
		hint("stage", T("Another scene whenever the game is opened, or always the one that you like best.", "每次打开游戏换一幕，也可以固定成你最喜欢的那一幕。"))
		hint("shake", T("Switch this off if flashes are unpleasant for you. Lightning stays dark then.", "如果闪光让你不舒服，就关掉它，闪电也不会再闪。"))
	case 1:
		u.Slider("music", x, row(), cw, pick("Music", "音乐"), &s.Music, 10)
		hint("music", T("Every place has its tune, and the hour and the weather have a say in it, too.", "每个地方都有自己的曲子，还会跟着时间和天气换。"))
		if u.Slider("sfx", x, row(), cw, pick("Sounds", "音效"), &s.Sfx, 10) {
			g.Volume()
			g.Sound("coin")
		}
		u.Toggle("mute", x, row(), cw, pick("Mute", "静音"), &s.Mute)
		hint("mute", T("N switches at any time.", "随时可以按 N 切换。"))
		u.Toggle("hush", x, row(), cw, pick("Silent in the background", "切到别的窗口时静音"), &s.Hush)
		hint("hush", T("As long as another window is in front, he is quiet.", "你在用别的窗口时，他就不出声。"))
		if w != nil && w.g == g {
			g.songs(w, x, row()+6, cw)
		}
	case 2:
		two("lang", "语言 / Language", &s.English, "中文", "English")
		u.Toggle("hints", x, row(), cw, pick("Hints for keys", "按键提示"), &s.Hints)
		u.Toggle("names", x, row(), cw, pick("Names over heads", "头上显示名字"), &s.Names)
		u.Toggle("south", x, row(), cw, pick("Southern half of the world", "我在南半球"), &s.South)
		hint("south", T("Turns the seasons round.", "季节会反过来。"))
		if w != nil && w.g == g {
			own := w.Clock.Own
			two("clock", pick("Time", "时间"), &own, pick("like here", "现实同步"), pick("his own", "小克的时间"))
			hint("clock", T("Like here: his day is your day, with your season and your festivals. His own: a day takes 24 minutes, a season seven days.", "现实同步：他的今天就是你的今天，季节和节日都一样。小克的时间：一天 24 分钟，一季七天。"))
			if own != w.Clock.Own {
				g.Ask(pick("Change how time goes by? Plants and animals keep their age, dates in the diary shift.", "要换一种时间走法吗？作物和动物的年龄不变，日记里的日期会跟着挪。"), pick("Change it", "换"), false, func() { w.reclock(own) })
			}
		}
		here, k, l := w != nil && w.g == g, 0, []string{}
		for i, n := range waits {
			if n*60 <= s.patience() {
				k = i
			}
			t := T(num(n)+" seconds", num(n)+" 秒")
			if n >= 60 {
				t = T(num(n/60)+" minutes", num(n/60)+" 分钟")
			}
			if n == 60 {
				t.En = "1 minute"
			}
			l = append(l, pick("after "+t.En, "停手 "+t.Zh+"后"))
		}
		name := pick("He lives by himself", "小克自己过日子")
		if here {
			name = w.Name + pick(" lives by himself", "自己过日子")
			if l = append([]string{pick("never", "关闭")}, l...); w.Stay {
				k = -1
			}
			k++
		}
		if u.Choice("alone", x, row(), cw, name, &k, l) {
			if here {
				w.Stay, w.idle = k == 0, 0
				k--
			}
			if k >= 0 {
				s.Alone = waits[k]
			}
		}
		say := T("When nobody has steered for so long he eats, goes out and visits people, and things happen to him. Any key or click, and he is yours again.", "停手这么久，他就自己吃饭、出门、串门，还会遇到各种小事。按任意键或点一下鼠标，就换你来。")
		if here && w.Stay {
			say = T("He stays where he is and waits until you come back.", "没人操作的时候，他就待在原地等你回来。")
		}
		hint("alone", say)
		if here && g.pc != nil {
			if u.Button("watch", x+cw-206, row()+3, 206, 22, pick("Watch him right now", "现在就看他自己过日子")) && w.letGo() {
				g.pc.shut(g)
			}
			hint("watch", T("The same as "+g.keyName(KWatch)+" while you play. Any key or click, and he is yours again.", "玩的时候按 "+g.keyName(KWatch)+" 也一样。按任意键或点一下鼠标，就换你来。"))
		}
	case 3:
		k := []struct{ key, do string }{
			{pick("W  A  S  D", "W  A  S  D"), pick("walk (arrows, too)", "走路，方向键也行")}, {"Shift", pick("run", "跑")}, {pick("E  Space  Enter", "E  空格  回车"), pick("use, talk, confirm", "使用、说话、确定")}, {pick("Esc  X", "Esc  X"), pick("back, this computer", "返回、打开小电脑")}, {"F", pick("use what he holds", "用手里的东西")}, {"1 – 8  " + pick("wheel", "滚轮"), pick("choose from the belt", "换腰带上的东西")},
			{"Tab  I", pick("bag", "背包")}, {"M", pick("map", "地图")}, {"Q  R", pick("page before, after", "换一页")}, {"Z  C", pick("tab before, after", "换标签")}, {"H", pick("look at everything", "看一眼状态")}, {"V", pick("watch him live by himself", "看他自己过日子")}, {"N", pick("mute", "静音")}, {"F11", pick("full screen", "全屏")}, {"F12", pick("screenshot", "截图")},
		}
		for i, q := range k {
			kx, ky := x+i/8*(wd/2+8), y+30+i%8*22
			for _, k := range strings.Split(q.key, "  ") {
				kx += g.keyCap(kx, ky, k, false) + 3
			}
			g.text(x+i/8*(wd/2+8)+118, ky+1, q.do)
		}
		g.line(x, y+206, wd)
		if u.Button("credits", x+wd-110, y+ht-26, 110, 24, pick("Who made this", "制作名单")) {
			g.Wipe(curtainClawd, func() { g.Push(newCredits(g)) })
		}
		g.para(x, y+214, wd, pick("The mouse works everywhere: click on the ground to walk, on things to use them. Gamepads work, too.", "鼠标哪里都能用：点地面走过去，点东西就使用。也支持手柄。"), cDim)
	}
	if *tab != 3 { // what the chosen setting means
		hx, hw := x+cw+22, wd-cw-22
		g.block(hx, y+32, hw, 160, px.Wood[7], 1)
		o := Outfit{}
		if w != nil {
			o = w.Wear
		}
		g.figure(&o, hx+hw/2, y+82, 2, [4]int{hx + 2, y + 34, hw - 4, 156}, "point")
		if help == "" {
			help = pick("Left and right change a value.", "用左右键调整。")
		}
		g.para(hx+12, y+96, hw-24, help, cInk)
	}
	if *s != old {
		g.SaveSettings()
		if s.South != old.South && w != nil && w.g == g {
			w.setDay()
			w.colours()
		}
	}
}

// songs lists his records; one that is chosen here can be heard wherever he goes.
func (g *Game) songs(w *World, x, y, wd int) {
	u := &g.ui
	var l []*song
	for _, q := range songList {
		if w.knowsSong(q) {
			l = append(l, q)
		}
	}
	const per = 10
	pages := (len(l) + per - 1) / per
	g.songPage = clamp(g.songPage, 0, pages-1)
	g.dim(x+6, y, pick("His records", "他的唱片")+"  "+num(len(l))+"/"+num(len(songList)))
	if pages > 1 {
		if u.Button("songs<", x+wd-74, y-4, 22, 20, "<") {
			g.songPage = (g.songPage + pages - 1) % pages
			g.Sound("page")
		}
		px.Text12.Center(g.C, x+wd-52, y, 30, num(g.songPage+1)+"/"+num(pages), px.Wood[2])
		if u.Button("songs>", x+wd-22, y-4, 22, 20, ">") {
			g.songPage = (g.songPage + 1) % pages
			g.Sound("page")
		}
	}
	for k, q := range l[g.songPage*per : min(len(l), g.songPage*per+per)] {
		plays, right := w.song == q.ID && w.songT > 0, ""
		if plays {
			right = "♪"
		}
		if _, hit := u.Row("song"+q.ID, x+k%2*172, y+20+k/2*20, 170, 20, fitted(px.Text12, q.Name.String(), 140), right, false); hit {
			if plays {
				w.song, w.songT = "", 0
			} else {
				w.spin(q.ID, "", 240)
			}
		}
	}
}

// reclock changes the way in which time goes by. All days that are written down somewhere move along.
func (w *World) reclock(own bool) {
	c := &w.Clock
	if c.Own == own {
		return
	}
	was, min, s := c.Day(), c.Min(), w.season()
	c.Own, c.sub = own, 0
	if own {
		d := (int(c.Age/1440)/28+1)*28 + int(s)*7 + 2
		c.Civ = int64(d)*1440 + dawn + int64((min-dawn+1440)%1440)
	} else {
		c.Civ = civil(w.g.In.Now)
	}
	k := c.Day() - was
	w.LastDay += k
	for i := range w.Trees {
		w.Trees[i] += k
	}
	for _, a := range w.Animals {
		a.Born, a.Fed, a.Got, a.Pat = a.Born+k, a.Fed+k, a.Got+k, a.Pat+k
	}
	for _, f := range w.Friends {
		if f.Day >= 0 {
			f.Day += k
		}
		if f.Gifted >= 0 {
			f.Gifted += k
		}
	}
	for i := range w.Mail {
		w.Mail[i].Day += k
	}
	for i := range w.Diary {
		w.Diary[i].Day += k
	}
	for i := range w.Pictures {
		w.Pictures[i].Day += k
	}
	for _, f := range w.Found {
		f.Day += k
	}
	w.feastDay = -1
	w.setDay()
	w.colours()
}

// ---- saves

// heads reads what the list of worlds shows; fresh: again from the disk.
func (g *Game) heads(fresh bool) *[Slots + 1]*Head {
	if g.head == nil || fresh {
		g.head = &[Slots + 1]*Head{}
		for i := 1; i <= Slots; i++ {
			g.head[i] = readHead(g, i)
		}
	}
	return g.head
}

const cardW, cardH = 168, 96

// card of a world: he stands in its light.
func (g *Game) slotCard(id string, x, y, slot int, now bool) (hot, hit bool) {
	c, u := g.C, &g.ui
	h := g.heads(false)[slot]
	hot, hit = u.Area(id, x, y, cardW, cardH)
	edge := px.Wood[4]
	if now {
		edge = px.Crab[3]
	}
	g.block(x, y, cardW, cardH, edge, 1)
	if h == nil {
		g.block(x+2, y+2, cardW-4, cardH-4, px.Wood[7], 1)
		c.Rect(x+cardW/2-8, y+34, 16, 4, px.Wood[5])
		c.Rect(x+cardW/2-2, y+28, 4, 16, px.Wood[5])
		px.Text12.Center(c, x, y+58, cardW, pick("empty", "空位"), cDim)
		return
	}
	q := hourOf(solar(h.Clock.Min(), h.Clock.Today().Season()), &Air{})
	for j := 2; j < cardH-2; j += 2 {
		c.Box(x+2, y+j, cardW-4, 2, px.Mix(q.top, q.mid, j*256/cardH))
	}
	ground := [4]uint8{px.Green[4], px.Green[3], px.Orange[2], px.Grey[6]}[h.Clock.Today().Season()]
	c.Rect(x+2, y+50, cardW-4, 12, ground)
	c.Rect(x+2, y+60, cardW-4, cardH-62, cPaper)
	c.Glaze(x+18, y+55, 40, 4, 0, 60)
	pose := Pose{}
	if hot {
		if k := Clips["walk"]; k != nil {
			pose = k.At(g.T, nil)
		}
	}
	pic := g.faceDoll().Draw(&pose, &h.Wear, g.T)
	off := c.Clip(x+2, y+2, cardW-4, 58)
	c.Draw(pic, x+38+pose.X*2, y+58+pose.Y*2, px.Opt{W: pic.W * 2, H: pic.H * 2})
	off()
	px.Text12.Outlined(c, x+cardW-8-px.Text12.Width(clockText(h.Clock.Min())), y+6, clockText(h.Clock.Min()), px.Grey[7], px.Ink[1])
	px.Text10.Outlined(c, x+cardW-8-px.Text10.Width(num(slot)), y+44, num(slot), px.Grey[7], px.Ink[1])
	g.text(x+8, y+64, fitted(px.Text12, h.Name, 90))
	px.Text10.Right(c, x+cardW-8, y+66, pick("Lv ", "等级 ")+num(h.Level), px.Crab[2])
	d := h.Clock.Today()
	px.Text10.Text(c, x+8, y+80, d.String()+pick(", day ", "，第 ")+num(int(h.Clock.Age/1440)+1)+pick("", " 天"), cDim, -1)
	px.Text10.Right(c, x+cardW-8, y+80, num(h.Seconds/3600)+":"+num(h.Seconds/60%60/10)+num(h.Seconds/60%60%10), cDim)
	return
}

func (p *computer) saves(g *Game, w *World, x, y, wd, ht int) {
	u := &g.ui
	if p.since == 1 {
		g.heads(true)
	}
	g.dim(x, y, pick("Saved by itself every minute. Choose another place to put a copy there.", "每分钟自动存一次。选别的位置可以存一份副本。"))
	for i := 1; i <= Slots; i++ {
		_, hit := g.slotCard("slot"+num(i), x+(i-1)%3*(wd-cardW)/2, y+22+(i-1)/3*(cardH+8), i, i == w.slot)
		if !hit {
			continue
		}
		if i == w.slot {
			w.save(g, i)
			g.heads(true)
			g.Toast("", pick("Saved", "存好了"))
			continue
		}
		put := func() {
			w.save(g, i)
			g.heads(true)
			g.Toast("", pick("A copy lies in place ", "副本放在第 ")+num(i)+pick("", " 格了"))
		}
		if g.heads(false)[i] != nil {
			g.Ask(pick("There is a world in this place. Replace it with a copy of this one?", "这一格已经有一个世界了。用现在这个的副本盖掉它吗？"), pick("Replace", "盖掉"), true, put)
		} else {
			put()
		}
	}
	by := y + ht - 28
	if u.Button("now", x, by, 122, 26, pick("Save now", "现在存一次")) {
		w.save(g, w.slot)
		g.heads(true)
		g.Toast("", pick("Saved", "存好了"))
	}
	if u.Button("title", x+wd-252, by, 122, 26, pick("To the title", "回到标题")) {
		g.Wipe(curtainClawd, g.toTitle)
	}
	if u.Button("quit", x+wd-122, by, 122, 26, pick("Leave the game", "离开游戏")) {
		g.Ask(pick("Close the game? Everything is saved.", "要关掉游戏吗？进度会存好。"), pick("Good night", "晚安"), false, g.leaveGame)
	}
}

// toTitle saves and shows the title.
func (g *Game) toTitle() {
	if w := g.W; w != nil {
		w.save(g, w.slot)
		w.leave()
	}
	g.W, g.pc = nil, nil
	g.toasts = nil
	g.Swap(newTitle(g))
}

// Leave is called when the window is closed: everything is saved.
func (g *Game) Leave() {
	if d := g.show; d != nil {
		d.over()
	}
	g.leaveGame()
}

// Where tells where he stands and whether he can be steered, for the check of a package (desk/tour.go).
func (g *Game) Where() (place string, x, y int, free bool) {
	w := g.W
	if w == nil {
		return
	}
	_, ok := g.Top().(*play)
	x, y = w.hero.Px()
	return w.here.ID, x, y, ok && g.wipe == nil && g.dive == nil && w.talk == nil && !w.hero.busy()
}

// Typing tells whether the keys write a text at the moment.
func (g *Game) Typing() bool { return g.ui.field != "" }

// Snap keeps a picture of the window.
func (g *Game) Snap() {
	g.Photo("clawd_" + g.In.Now.Format("2006-01-02_150405"))
	g.flash = max(g.flash, 90)
	g.Sound("shutter")
	g.Toast("i_photo", pick("Kept in the folder “photos”", "截图放进 photos 文件夹了"))
}

func (g *Game) leaveGame() {
	if w := g.W; w != nil {
		for _, s := range g.stack { // whoever is in the mine has his pack with him
			if q, ok := s.(interface{ Stow() }); ok {
				q.Stow()
			}
		}
		w.save(g, w.slot)
	}
	g.SaveSettings()
	g.Quit = true
}
