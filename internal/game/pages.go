package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The pages of the little computer: today, bag, seeds, collection, wardrobe.

// fitted cuts a text that is too long.
func fitted(f *px.Font, s string, w int) string {
	if f.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && f.Width(string(r)+"…") > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// figure shows him large, busy with one thing after the other; box is what can be seen of him.
func (g *Game) figure(o *Outfit, x, y, n int, box [4]int, clip string) {
	c := g.C
	k, t := Clips[clip], g.T
	if k == nil {
		l := [...]string{"idle", "idle_look", "wave", "idle", "stretch", "idle_blink", "peace", "idle", "dance"}
		k, t = Clips[l[g.T/260%len(l)]], g.T%260
		if k == nil || !k.Loop && t >= k.Len {
			k, t = Clips["idle"], g.T
		}
	}
	pose := k.At(t, nil)
	pic := g.faceDoll().Draw(&pose, o, g.T)
	off := c.Clip(box[0], box[1], box[2], box[3])
	c.Draw(pic, x+pose.X*n, y+pose.Y*n, px.Opt{W: pic.W * n, H: pic.H * n})
	off()
}

// meadowBox is a frame with the sky of the hour and some grass.
func (g *Game) meadowBox(x, y, w, h int) {
	c, q := g.C, &g.view.Hour
	g.box(x, y, w, h, px.Wood[5])
	for j := 0; j < h-4; j += 4 {
		c.Box(x+2, y+2+j, w-4, min(4, h-4-j), px.Mix(q.top, q.mid, j*256/h))
	}
	gh := h / 6 &^ 1
	c.Rect(x+2, y+h-2-gh, w-4, gh, px.Grass[3])
	c.Rect(x+2, y+h-2-gh, w-4, 2, px.Grass[5])
}

// ---- today

type todo struct{ icon, text, page string }

const todoW = 162 // so much room has the text

// todos is what waits for him today.
func (w *World) todos() (l []todo) {
	add := func(icon, page string, t Tx) { l = append(l, todo{icon, t.String(), page}) }
	d, day := w.Clock.Today(), w.Clock.Day()
	if f := w.feast; f != nil {
		h := clockText(f.From) + "–" + clockText(f.To)
		t := T(f.Name.En+", "+h, f.Name.Zh+"，"+h)
		if px.Text12.Width(t.En) > todoW {
			t.En = f.Name.En + ", " + clockText(f.From)
		}
		add("firework", "calendar", t)
	}
	if d.isBirthday(w.Birth) {
		add("cake_birthday", "calendar", T("It is your birthday!", "今天是你的生日！"))
	}
	for _, f := range folkDefs {
		if d.isBirthday(f.Bd) && w.Friends[f.ID].Met {
			add("cake_berry", "folk", T(f.Name.En+" has a birthday", "今天"+f.Name.Zh+"过生日"))
		}
	}
	if n := w.unread(); n > 0 {
		add("letter", "diary", T(num(n)+" new letters in the box", "信箱里有 "+num(n)+" 封新信"))
	}
	ripe, dry, bad := 0, 0, 0
	for _, q := range w.Plots {
		switch {
		case q.Crop == "":
		case q.Dead:
			bad++
		case q.ripe():
			ripe++
		case q.Wet <= 0:
			dry++
		}
	}
	if ripe > 0 {
		add("carrot", "", T(num(ripe)+" beds are ripe", num(ripe)+" 块地可以收了"))
	}
	if dry > 0 {
		add("siliconbud", "", T(num(dry)+" beds are thirsty", num(dry)+" 块地渴了"))
	}
	if bad > 0 {
		add("compost", "", T(num(bad)+" beds want to be cleared", num(bad)+" 块地该清理了"))
	}
	ready, hungry := 0, 0
	for _, a := range w.pets {
		if a.An == nil {
			continue
		}
		if a.ready(day) {
			ready++
		}
		if a.def.Home != "home" && a.An.Fed < day {
			hungry++
		}
	}
	if ready > 0 {
		add("milk", "", T(num(ready)+" animals have something for you", num(ready)+" 只动物有东西给你"))
	}
	if hungry > 0 {
		add("hay", "", T(num(hungry)+" animals are hungry", num(hungry)+" 只动物还没吃饭"))
	}
	if n := len(w.Crate); n > 0 {
		sum := 0
		for _, s := range w.Crate {
			sum += w.worth(s.ID, s.Q) * s.N
		}
		add("coin", "", T("In the crate tonight: "+num(sum), "今晚出货箱能卖 "+num(sum)))
	}
	for _, f := range folkDefs {
		if q := w.Friends[f.ID]; q.Wish != "" && q.Met {
			add(q.Wish, "folk", T(f.Name.En+" would like "+nameEn(q.Wish), f.Name.Zh+"想要"+nameZh(q.Wish)))
		}
	}
	if o := w.paintOrder(); o != nil {
		f := folkByID(o.Who)
		add("u:easel", "folk", T(f.Name.En+" would like a picture", f.Name.Zh+"想要一幅画，条子贴在画架上"))
	}
	return
}

func (p *computer) today(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	// how he is
	g.meadowBox(x, y, 168, 126)
	c.Glaze(x+46, y+112, 76, 6, 0, 60)
	clip := ""
	switch {
	case w.Food < 200:
		clip = "hungry"
	case w.Rest < 180:
		clip = "sleepy"
	case w.Fun < 150:
		clip = "gloom"
	}
	g.figure(&w.Wear, x+84, y+116, 4, [4]int{x + 2, y + 2, 164, 122}, clip)
	g.text(x, y+132, w.Name)
	g.chip(x+px.Text12.Width(w.Name)+8, y+132, pick("Lv ", "等级 ")+num(w.Level), px.Crab[3], px.Grey[7])
	s := num(w.Coins)
	px.Text12.Right(c, x+168, y+132, s, px.Gold[1])
	g.iconAt("coin", x+158-px.Text12.Width(s), y+139, 1, px.Opt{})
	g.meter(x, y+150, 168, 8, w.XP, w.Level*20+10, px.Gold[4])
	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		by := y + 166 + i*20
		barIcon(c, i, x+2, by)
		col, low, _ := needCols(i)
		g.pill(x+26, by+2, 142, 10, v, col, low)
	}
	days, h := int(w.Clock.Age/1440)+1, w.Seconds/3600
	px.Text10.Text(c, x, y+232, T("Day "+num(days)+" together, "+num(h)+" h played", "在一起的第 "+num(days)+" 天，玩了 "+num(h)+" 小时").String(), cDim, -1)

	// what there is to do
	mx := x + 188
	d := w.Clock.Wall()
	g.text(mx, y, d.String()+"  "+weekdays[d.Wd].String())
	air := w.airTo.Name().String() + " " + num(w.airTo.Temp) + "°"
	px.Text12.Right(c, mx+206, y, air, cDim)
	weatherIcon(c, mx+206-px.Text12.Width(air)-22, y, w.weather(), w.Clock.Min(), g.T)
	g.line(mx, y+18, 208)
	l := w.todos()
	if len(l) == 0 {
		g.para(mx, y+28, 190, pick("Nothing urgent today. That is also a plan.", "今天没什么急事。这也算一种安排。"), cDim)
	}
	for i, t := range l {
		if i > 8 {
			break
		}
		ty := y + 24 + i*25
		hot, hit := false, false
		if t.page != "" {
			hot, hit = u.Line("todo"+num(i), mx, ty, 208, 24, false)
			for k := range 3 { // it leads somewhere
				c.Rect(mx+198+k*2, ty+7+k*2, 2, 10-k*4, px.Crab[3-b2i(hot)])
			}
		}
		g.fit(t.icon, mx+6, ty+3, 18, 18, 1, px.Opt{})
		g.text(mx+30, ty+5, fitted(px.Text12, t.text, todoW))
		if hit {
			p.open(g, t.page)
		}
	}

	// the coming days and what he has learned
	rx := x + 420
	g.dim(rx, y, pick("Forecast", "天气预报"))
	g.line(rx, y+18, 168)
	day := w.Clock.Day()
	for i := range 4 {
		q := planOf(w.Seed, day+i+1, w.seasonOf(day+i+1))
		fx := rx + i*42
		g.block(fx, y+26, 40, 60, px.Wood[7], 1)
		px.Text10.Center(c, fx, y+30, 41, weekdays[w.Clock.dateOf(day+i+1).Wd].String(), cDim)
		weatherIcon(c, fx+12, y+47, q.W, 720, g.T)
		px.Text10.Center(c, fx, y+69, 41, q.W.String(), cInk)
	}
	g.dim(rx, y+102, pick("Skills", "本事"))
	g.line(rx, y+120, 168)
	for i, n := range skillNames {
		ry := y + 128 + i*22
		g.text(rx, ry, n.String())
		r := w.rank(i)
		for k := range 10 {
			col := px.Wood[6]
			if k < r {
				col = px.Mint[1]
			}
			c.Rect(rx+62+k*10+k/5*4, ry+2, 8, 10, col)
		}
	}
}

// ---- the bag

var bagTabs = []struct {
	Name  Tx
	Kinds string
}{
	{T("All", "全部"), ""}, {T("Food", "吃的"), "dish drink"}, {T("Harvest", "收成"), "crop wild farm pantry"}, {T("Catch", "渔获"), "fish bug sea"}, {T("Materials", "材料"), "stuff gem"}, {T("Other", "其他"), "special feast"}, {T("Tools", "工具"), "-"},
}

// tools are what he can hold without having it in the bag.
func (w *World) tools() []string {
	l := []string{"hand", "seeds", "rod", "net"}
	for _, t := range []string{"axe", "pick", "hoe", "can", "wand", "camera", "guitar", "skateboard", "bubblewand", "kite"} {
		if w.Tools[t] > 0 {
			l = append(l, t)
		}
	}
	return l
}

func isTool(id string) bool { return id == "hand" || id == "seeds" || toolPics[id] != "" }

// usable tells what E would do with a thing out of the bag; "": nothing in particular.
func usable(id string) string {
	i := Items[id]
	switch {
	case i == nil:
		return ""
	case id == "potion" || strings.HasPrefix(id, "potion_"):
		return pick("Drink it", "喝下去")
	case id == "sapling":
		return pick("Plant it here", "种在这里")
	case id == "sprinkler":
		return pick("Set it up here", "装在这里")
	case id == "gift" || id == "redpacket" || id == "geode":
		return pick("Open it", "打开")
	case id == "record":
		return pick("Play it", "放来听听")
	case id == "book":
		return pick("Read", "看书")
	case id == "firework" || id == "lantern":
		return pick("Let it fly", "放飞")
	case i.Kind == "drink":
		return pick("Drink", "喝掉")
	case i.Food > 0:
		return pick("Eat", "吃掉")
	}
	return pick("Show it", "举起来看看")
}

func (p *computer) bag(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	names := make([]string, len(bagTabs))
	for i, t := range bagTabs {
		names[i] = t.Name.String()
	}
	t := p.tab["bag"]
	u.Tabs(x, y, wd, &t, names...)
	p.tab["bag"] = t
	px.Text12.Right(c, x+wd, y+3, num(w.Coins), px.Gold[1])
	g.iconAt("coin", x+wd-10-px.Text12.Width(num(w.Coins)), y+10, 1, px.Opt{})
	var l []Stack
	if bagTabs[t].Kinds == "-" {
		for _, id := range w.tools() {
			l = append(l, Stack{ID: id})
		}
	} else {
		l = w.sorted(bagTabs[t].Kinds)
	}
	id := func(i int) string { return l[i].ID + "/" + num(l[i].Q) }
	gy := y + 28
	for i := range 45 {
		if i >= len(l)-p.top["bag"]*9 { // empty places
			g.block(x+i%9*36, gy+i/9*36, 32, 32, px.Wood[7], 1)
			g.block(x+i%9*36+2, gy+i/9*36+2, 28, 28, cPaper, 1)
		}
	}
	at, used := p.tiles(g, "bag", x, gy, 9, 5, 36, 36, len(l), func(i, sx, sy int) (hot, hit bool) {
		s := l[i]
		if isTool(s.ID) {
			hot, hit = u.Slot("bag:"+num(i), sx, sy, "", 0, p.sel["bag"] == id(i))
			w.hotIcon(g, s.ID, sx+2, sy+2)
			return
		}
		hot, hit = u.Slot("bag:"+num(i), sx, sy, s.ID, s.N, p.sel["bag"] == id(i))
		for k := range s.Q {
			c.Rect(sx+3+k*4, sy+27, 3, 3, px.Gold[4])
		}
		return
	})
	k := p.chosen(g, "bag", len(l), at, used, id)
	if at >= 0 && u.mouse {
		u.Tip(w.nameOfHeld(l[at].ID), g.In.MX+16, g.In.MY+20)
	}
	if u.on && at >= 0 { // a number puts it on the belt
		for i := range 8 {
			if g.In.Press(K1 + Btn(i)) {
				w.Hot[i] = l[at].ID
				g.Sound("pick")
			}
		}
	}
	if used >= 0 && !u.mouse {
		u.Focus("do")
	}

	// the belt
	by := y + 214
	g.dim(x, by+9, pick("Belt", "腰带"))
	for i := range 8 {
		bx := x + 36 + i*36
		hot, hit := u.Slot("belt"+num(i), bx, by, "", 0, i == w.HotAt)
		w.hotIcon(g, w.Hot[i], bx+2, by+2)
		px.Text10.Outlined(c, bx+3, by+1, num(i+1), px.Grey[6], cEdge)
		if hot && w.Hot[i] != "" {
			u.Tip(w.nameOfHeld(w.Hot[i])+pick(": again to take it off", "：再按一次取下"), bx, by+36)
		}
		if hit {
			if k >= 0 && w.Hot[i] != l[k].ID {
				w.Hot[i] = l[k].ID
			} else {
				w.Hot[i] = ""
			}
			g.Sound("pick")
		}
	}
	px.Text10.Text(c, x, y+ht-10, pick("Choose something, then a place on the belt. Or press 1–8.", "先选东西，再点腰带上的格子；也可以直接按 1–8。"), px.Wood[5], -1)

	// what it is
	dx, dw := x+344, wd-344
	if k < 0 {
		g.para(dx, y+40, dw, pick("Nothing here yet. The world is full of things that lie about.", "这里还是空的。外面到处都是可以捡的东西。"), cDim)
		return
	}
	s := l[k]
	if isTool(s.ID) {
		g.block(dx, y+28, dw, 64, px.Wood[7], 1)
		w.hotIcon(g, s.ID, dx+dw/2-14, y+46)
		g.text(dx, y+100, w.nameOfHeld(s.ID))
		g.para(dx, y+120, dw, toolNote(s.ID), cDim)
		return
	}
	g.card(w, dx, y+28, dw, s.ID, s.Q, s.N)
	if do := usable(s.ID); do != "" && u.Button("do", dx, y+ht-38, dw, 26, do) {
		g.Pop()
		w.useItem(s.ID)
	}
}

// nameOfHeld names things and tools.
func (w *World) nameOfHeld(id string) string {
	switch id {
	case "hand":
		return pick("Claws", "爪子")
	case "seeds":
		return pick("Seed bag", "种子袋")
	}
	if t := toolNames[id]; t.En != "" {
		return t.String()
	}
	return nameOf(id)
}

var toolNotes = map[string]Tx{
	"hand": T("They do nearly everything. Press E in front of something.", "几乎什么都能做。走到东西跟前按 E。"), "seeds": T("F takes the next packet. E sows in dug earth.", "按 F 换下一种，在翻好的地上按 E 播种。"),
	"rod": T("Stand at the water and press E.", "站到水边按 E。"), "net": T("Sneak up slowly, then F.", "慢慢靠近，再按 F。"), "axe": T("Fells dead wood and old trees.", "砍枯木和老树。"), "pick": T("For the mine and stubborn stones.", "下矿和敲顽固的石头用。"),
	"wand": T("Turns him into something. Again turns him back.", "把他变成别的东西，再挥一次变回来。"), "camera": T("F takes a picture of the window. Pictures lie in the album.", "按 F 给整个画面拍照，照片放在相册里。"), "guitar": T("Five strings, no wrong notes.", "五根弦，没有错音。"), "skateboard": T("F gets on and off.", "按 F 上下滑板。"), "bubblewand": T("Purely for joy.", "纯粹为了开心。"), "kite": T("Wants wind.", "需要一点风。"),
}

func toolNote(id string) string { return toolNotes[id].String() }

// card tells everything about a thing and gives the y below it.
func (g *Game) card(w *World, x, y, wd int, id string, q, n int) int {
	c, i := g.C, Items[id]
	g.block(x, y, wd, 64, px.Wood[7], 1)
	g.iconAt(id, x+34, y+32+px.Sin(g.T*3)*2>>14, 4, px.Opt{})
	l := px.Text12.Wrap(nameOf(id), wd-74)
	for k, s := range l {
		if k < 2 {
			g.text(x+70, y+6+k*15, s)
		}
	}
	if i == nil {
		return y + 72
	}
	if q > 0 {
		g.stars(x+70, y+36, q)
	}
	s := kindNames[i.Kind].String()
	px.Text10.Text(c, x+70, y+48, s, cDim, -1)
	if i.Price > 0 {
		v := num(w.worth(id, q))
		px.Text12.Right(c, x+wd-6, y+46, v, px.Gold[1])
		g.iconAt("coin", x+wd-16-px.Text12.Width(v), y+53, 1, px.Opt{})
	}
	y = g.para(x, y+72, wd, i.Note.String(), cInk) + 4
	if i.Food > 0 {
		s := pick("Fills ", "饱腹 +") + num(i.Food*(100+q*12)/1000)
		if d := dishByID[id]; d != nil && buffNames[d.Buff].En != "" {
			s += pick(", then: ", "，之后") + buffNames[d.Buff].String()
		}
		y = g.para(x, y, wd, s, px.Orange[1])
	}
	if n > 1 {
		px.Text10.Text(c, x, y, pick("You have ", "有 ")+num(n), cDim, -1)
		y += 14
	}
	return y
}

// ---- seeds

func (p *computer) seeds(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	t := p.tab["seeds"]
	u.Tabs(x, y, wd, &t, pick("All", "全部"), pick("This season", "当季能种"), pick("Kept", "收藏"))
	p.tab["seeds"] = t
	var l []int
	now := rune('0' + int(w.season()))
	for i, s := range w.Seeds {
		k := Crops[s.Crop]
		if k == nil || t == 1 && !strings.ContainsRune(k.Seasons, now) || t == 2 && !s.Kept {
			continue
		}
		l = append(l, i)
	}
	id := func(i int) string {
		s := w.Seeds[l[i]]
		return s.Crop + num(s.Gene[0]) + num(s.Gene[1]) + num(s.Gene[2])
	}
	cols := [3]uint8{px.Mint[1], px.Orange[3], px.Pink[2]}
	px.Text10.Text(c, x+144, y+27, pick("speed   size    taste", "长势    个头    味道"), cDim, -1)
	at, used := p.tiles(g, "seeds", x, y+40, 1, 9, 300, 24, len(l), func(i, sx, sy int) (hot, hit bool) {
		s := w.Seeds[l[i]]
		hot, hit = u.Line("seeds:"+num(i), sx, sy, 300, 23, p.sel["seeds"] == id(i))
		g.iconAt(s.Crop, sx+15, sy+11, 1, px.Opt{})
		col := cInk
		if !strings.ContainsRune(Crops[s.Crop].Seasons, now) {
			col = cDim
		}
		px.Text12.Text(c, sx+30, sy+4, fitted(px.Text12, nameOf(s.Crop), 98), col, -1)
		for k, v := range s.Gene {
			g.pips(sx+144+k*42, sy+8, v, cols[k])
		}
		px.Text12.Right(c, sx+294, sy+4, "×"+num(s.N), col)
		if s.Kept && l[i] != w.SeedAt {
			g.sprite("j_lock", sx+134, sy+11, px.Opt{})
		}
		if l[i] == w.SeedAt { // this one is in his hand
			g.sprite("j_check", sx+134, sy+11, px.Opt{})
		}
		return
	})
	k := p.chosen(g, "seeds", len(l), at, used, id)
	if used >= 0 && !u.mouse {
		u.Focus("sow")
	}
	dx, dw := x+320, wd-320
	if k < 0 {
		g.para(dx, y+40, dw, pick("No packets here. Pagu sells seeds, Moss knows about them, and ripe plants leave some behind.", "这里没有种子。帕古卖种子，小苔懂种子，成熟的作物也会留下种子。"), cDim)
		return
	}
	s := &w.Seeds[l[k]]
	q := Crops[s.Crop]
	g.block(dx, y+28, dw, 58, px.Wood[7], 1)
	c.Rect(dx+4, y+74, dw-8, 8, px.Earth[2])
	sp := px.Get("p_" + s.Crop)
	for i, f := range sp.F {
		if i < 5 {
			g.pic(f, dx+30+i*52, y+76, 2, px.Opt{})
		}
	}
	g.text(dx, y+92, nameOf(s.Crop))
	g.seasonChips(dx+dw-84, y+92, q.Seasons)
	h := q.Grow * 100 / (100 + 9*s.Gene[0])
	if !w.Clock.Own {
		h /= 3 // his real days are long enough
	}
	txt := T("Ripe after "+num(h)+" h of wet earth", "浇够水，"+num(h)+" 小时后成熟")
	if q.Again > 0 {
		txt = T(txt.En+", then again and again", txt.Zh+"，之后还会再结")
	}
	yy := g.para(dx, y+112, dw, txt.String()+pick(". ", "。"), cInk)
	for i, n := range [3]Tx{T("Speed", "长势"), T("Size", "个头"), T("Taste", "味道")} {
		g.dim(dx, yy+4+i*16, n.String())
		g.pips(dx+44, yy+7+i*16, s.Gene[i], cols[i])
	}
	g.para(dx+90, yy+4, dw-90, pick("Ripe plants pass on two of their traits.", "成熟的作物会把特点传给种子。"), cDim)
	if u.Button("sow", dx, y+ht-38, dw/2-4, 26, pick("Sow these", "就种这个")) {
		w.SeedAt = l[k]
		has := false
		for i := range w.Hot {
			if w.Hot[i] == "seeds" {
				w.HotAt, has = i, true
			}
		}
		if !has {
			w.Hot[w.HotAt] = "seeds"
		}
		w.hotT = 120
	}
	kept := pick("Keep", "收藏")
	if s.Kept {
		kept = pick("Kept", "已收藏")
	}
	if u.Button("keep", dx+dw/2+4, y+ht-38, dw/2-4, 26, kept) {
		s.Kept = !s.Kept
	}
}

// ---- the collection

type entry struct {
	id    string
	known bool // its picture can be seen
	done  bool // caught, cooked, worn
}

var bookTabs = []Tx{T("Fish", "鱼"), T("Insects", "虫子"), T("Crops", "作物"), T("Recipes", "菜谱"), T("Finds", "宝贝"), T("Looks", "形象"), T("Medals", "奖章")}

func (w *World) entries(t int) (l []entry) {
	found := func(id string) entry { f := w.Found[id] != nil; return entry{id, f, f} }
	switch t {
	case 0:
		for _, f := range Fishes {
			l = append(l, found(f.ID))
		}
	case 1:
		for _, b := range Bugs {
			l = append(l, found(b.ID))
		}
	case 2:
		for _, c := range cropOrder {
			l = append(l, found(c.ID))
		}
	case 3:
		for _, d := range Dishes {
			n, ok := w.Recipes[d.ID]
			l = append(l, entry{d.ID, ok, n > 0})
		}
	case 4:
		for _, i := range itemOrder {
			if strings.Contains(" wild sea gem farm special feast ", " "+i.Kind+" ") && !strings.HasPrefix(i.ID, "potion_") {
				l = append(l, found(i.ID))
			}
		}
	case 5:
		for _, k := range Looks {
			l = append(l, entry{"look:" + k.ID, w.Looks[k.ID], w.Looks[k.ID]})
		}
	}
	return
}

func (p *computer) book(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	names := make([]string, len(bookTabs))
	for i, t := range bookTabs {
		names[i] = t.String()
	}
	t := p.tab["book"]
	if u.Tabs(x, y, wd, &t, names...) {
		p.top["book"], p.sel["book"] = 0, ""
	}
	p.tab["book"] = t
	if t == 6 {
		p.medals(g, w, x, y+28, wd, ht-28)
		return
	}
	l := w.entries(t)
	n := 0
	for _, e := range l {
		n += b2i(e.done)
	}
	px.Text12.Right(c, x+wd, y+3, num(n)+" / "+num(len(l)), cDim)
	id := func(i int) string { return l[i].id }
	at, used := p.tiles(g, "book", x, y+28, 9, 6, 36, 36, len(l), func(i, sx, sy int) (hot, hit bool) {
		e := l[i]
		hot, hit = u.Slot("book:"+num(i), sx, sy, "", 0, p.sel["book"] == e.id)
		o := px.Opt{}
		if !e.known {
			o.Tint, o.TintA = px.Pal[px.Wood[5]], 255
		} else if !e.done {
			o.Alpha = 120
		}
		size := 2
		if t == 5 {
			size = 1
		}
		g.iconAt(e.id, sx+16, sy+16, size, o)
		return
	})
	k := p.chosen(g, "book", len(l), at, used, id)
	if k < 0 {
		return
	}
	p.entry(g, w, x+344, y+28, wd-344, ht-28, t, l[k])
}

var whereNames = map[byte]Tx{'r': T("river", "河里"), 'l': T("lake", "湖里"), 'p': T("ponds", "池塘"), 's': T("sea", "海里"), 'h': T("hot spring", "温泉"), 'd': T("the wafer", "晶圆里")}
var bugWhere = map[byte]Tx{'g': T("grass and flowers", "草地花丛"), 't': T("trees", "树上"), 'w': T("by the water", "水边"), 'f': T("forest", "森林"), 'b': T("beach", "沙滩"), 'r': T("under stones", "石头下"), 'l': T("at lamps", "灯下"), 'i': T("indoors", "屋里")}

func whereText(l string, m map[byte]Tx) string {
	var s []string
	for i := range len(l) {
		if t, ok := m[l[i]]; ok {
			s = append(s, t.String())
		}
	}
	return strings.Join(s, pick(", ", "、"))
}

func hoursText(from, to int) string {
	if from == 0 && to == 24 {
		return pick("all day", "全天")
	}
	return num(from) + ":00–" + num(to) + ":00"
}

// entry is a page of the collection.
func (p *computer) entry(g *Game, w *World, x, y, wd, ht, t int, e entry) {
	c := g.C
	g.block(x, y, wd, 76, px.Wood[7], 1)
	o := px.Opt{}
	if !e.known {
		o.Tint, o.TintA = px.Pal[px.Wood[5]], 255
	}
	if t == 5 {
		g.iconAt(e.id, x+wd/2, y+40, 2, o)
	} else {
		g.iconAt(e.id, x+wd/2, y+38+px.Sin(g.T*3)*2>>14, 4, o)
	}
	name := "？？？"
	if e.known {
		name = nameOf(e.id)
	}
	g.text(x, y+82, fitted(px.Text12, name, wd))
	yy := y + 102
	f := w.Found[e.id]
	fact := func(k, v string) {
		g.dim(x, yy, k)
		for _, s := range px.Text12.Wrap(v, wd-44) {
			g.text(x+44, yy, s)
			yy += 16
		}
	}
	about := func(where, seasons string, from, to, rare int) {
		fact(pick("Where", "在哪"), where)
		fact(pick("When", "几点"), hoursText(from, to))
		g.seasonChips(x, yy+1, seasons)
		px.Text10.Right(c, x+wd-44, yy+2, pick("rare", "稀有"), cDim)
		for i := range 5 {
			k := px.Wood[6]
			if i < rare {
				k = px.Purple[4]
			}
			c.Rect(x+wd-40+i*8, yy+5, 6, 6, k)
		}
		yy += 20
	}
	switch t {
	case 0:
		for _, q := range Fishes {
			if q.ID == e.id {
				about(whereText(q.Where, whereNames), q.Seasons, q.From, q.To, q.Rare)
			}
		}
		if f != nil {
			fact(pick("Best", "最大"), num(f.Max/10)+"."+num(f.Max%10)+" cm   ×"+num(f.N))
		}
	case 1:
		for _, q := range Bugs {
			if q.ID == e.id {
				about(whereText(q.Where, bugWhere), q.Seasons, q.From, q.To, q.Rare)
			}
		}
		if f != nil {
			fact(pick("Seen", "见过"), "×"+num(f.N))
		}
	case 2:
		if q := Crops[e.id]; q != nil {
			g.seasonChips(x, yy+1, q.Seasons)
			yy += 20
			if f != nil {
				fact(pick("Best", "最好"), "×"+num(f.N))
				g.stars(x+90, yy-14, f.Max)
			}
		}
	case 3:
		d := dishByID[e.id]
		if d == nil {
			break
		}
		if !e.known {
			g.para(x, yy, wd, pick("Somebody knows how this is made. Or try it: wrong pots teach, too.", "总有人知道怎么做。也可以自己乱试，煮错也是学。"), cDim)
			return
		}
		for i, n := range d.Need {
			ix := x + 14 + i*36
			g.iconAt(tagIcon(n.Tag), ix, yy+12, 2, px.Opt{})
			if n.N > 1 {
				px.Text10.Outlined(c, ix+6, yy+14, "×"+num(n.N), px.Grey[7], cEdge)
			}
		}
		yy += 30
		s := make([]string, 0, 5)
		for _, n := range d.Need {
			s = append(s, tagName(n.Tag))
		}
		how := ""
		for _, m := range methods {
			if m.ID == d.How {
				how = m.Name.String()
			}
		}
		fact(pick("How", "做法"), how)
		fact(pick("Needs", "材料"), strings.Join(s, pick(", ", "、")))
		if f != nil {
			g.stars(x, yy+3, f.Max)
			yy += 16
		}
	case 5:
		if !e.known {
			g.para(x, yy, wd, pick("Lumi may have it in her window. Friends give things away, too, and festivals leave some behind.", "也许在露米的橱窗里。好朋友会送衣服，节日也会留下几件。"), cDim)
		}
		return
	}
	if e.known && f != nil {
		if i := Items[e.id]; i != nil {
			yy = g.para(x, yy+4, wd, i.Note.String(), cInk)
		}
		px.Text10.Text(c, x, y+ht-16, pick("First: ", "第一次：")+w.Clock.dateOf(f.Day).String(), cDim, -1)
	} else if e.known {
		if i := Items[e.id]; i != nil {
			g.para(x, yy+4, wd, i.Note.String(), cInk)
		}
	}
}

func (p *computer) medals(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	n := 0
	for _, m := range medals {
		n += b2i(m.Now(w) >= m.Most)
	}
	px.Text12.Right(c, x+wd, y-25, num(n)+" / "+num(len(medals)), cDim)
	mw := wd/2 - 8
	p.tiles(g, "medal", x, y, 2, 6, mw+4, 38, len(medals), func(i, sx, sy int) (hot, hit bool) {
		m := &medals[i]
		hot, hit = u.Area("medal:"+num(i), sx, sy, mw, 34)
		v := m.Now(w)
		done := v >= m.Most
		g.block(sx, sy, mw, 34, px.Wood[7], 1)
		o := px.Opt{}
		if !done {
			o.Tint, o.TintA = px.Pal[px.Wood[5]], 255
		}
		g.fit(m.Icon, sx+6, sy+3, 28, 28, 2, o)
		g.text(sx+42, sy+3, m.Name.String())
		if done {
			g.sprite("j_star", sx+mw-12, sy+10, px.Opt{})
		} else {
			px.Text10.Right(c, sx+mw-6, sy+5, num(v)+"/"+num(m.Most), cDim)
		}
		px.Text10.Text(c, sx+42, sy+19, fitted(px.Text10, m.Note.String(), mw-50), cDim, -1)
		return
	})
}

// ---- the wardrobe

var wearTabs = []Tx{T("Outfits", "整套"), T("Hats", "帽子"), T("Faces", "脸上"), T("Clothes", "衣服"), T("Necks", "脖子"), T("Backs", "背后"), T("Colour", "颜色"), T("My sets", "搭配")}

// wearable is something that can be put on: a look, a part of one, a colour or a combination that was kept.
type wearable struct {
	id  string
	fit Outfit // what the small picture shows
	put func(o Outfit) Outfit
	nam string
	on  bool
}

func (w *World) wearables(t int) (l []wearable) {
	bare := Outfit{Skin: w.Wear.Skin}
	part := func(get func(o *Outfit) string, set func(o *Outfit, from *Outfit)) {
		seen := map[string]bool{}
		none := bare
		l = append(l, wearable{"none", none, func(o Outfit) Outfit { set(&o, &Outfit{}); return o }, pick("Nothing", "不戴"), get(&w.Wear) == ""})
		for _, k := range Looks {
			v := get(&k.Outfit)
			if v == "" || seen[v] || !w.Looks[k.ID] {
				continue
			}
			seen[v] = true
			fit := bare
			set(&fit, &k.Outfit)
			from := k.Outfit
			l = append(l, wearable{v, fit, func(o Outfit) Outfit { set(&o, &from); return o }, k.Name.String(), get(&w.Wear) == v})
		}
	}
	switch t {
	case 0:
		for _, k := range Looks {
			if !w.Looks[k.ID] {
				continue
			}
			fit := k.Outfit
			if fit.Skin == "" {
				fit.Skin = w.Wear.Skin
			}
			l = append(l, wearable{k.ID, fit, func(o Outfit) Outfit {
				if k.Skin == "" {
					fit.Skin = o.Skin
				}
				return fit
			}, k.Name.String(), w.Look == k.ID})
		}
	case 1:
		part(func(o *Outfit) string { return o.Hat }, func(o, f *Outfit) { o.Hat = f.Hat })
	case 2:
		part(func(o *Outfit) string { return o.Face }, func(o, f *Outfit) { o.Face, o.Eyes = f.Face, f.Eyes })
	case 3:
		part(func(o *Outfit) string { return o.Suit }, func(o, f *Outfit) { o.Suit, o.Arms, o.Legs = f.Suit, f.Arms, f.Legs })
	case 4:
		part(func(o *Outfit) string { return o.Neck }, func(o, f *Outfit) { o.Neck = f.Neck })
	case 5:
		part(func(o *Outfit) string { return o.Back }, func(o, f *Outfit) { o.Back = f.Back })
	case 6:
		for _, s := range skins {
			if s.ID != "" && w.Flags["skin:"+s.ID] == 0 {
				continue
			}
			l = append(l, wearable{"skin:" + s.ID, Outfit{Skin: s.ID}, func(o Outfit) Outfit { o.Skin = s.ID; return o }, s.Name.String(), w.Wear.Skin == s.ID})
		}
	case 7:
		for i, s := range w.Sets {
			l = append(l, wearable{"set" + num(i), s.Outfit, func(Outfit) Outfit { return s.Outfit }, s.Name, w.Wear == s.Outfit})
		}
	}
	return
}

var wearPics = map[Outfit]*px.Pic{}

// wearPic is a small picture of him in an outfit.
func wearPic(o Outfit) *px.Pic {
	if p := wearPics[o]; p != nil {
		return p
	}
	p := NewDoll().Draw(&Pose{}, &o, 0)
	x, y, w, h := p.Bounds()
	q := px.NewPic(w, h, p.AX-x, p.AY-y)
	for j := range h {
		copy(q.P[j*w:(j+1)*w], p.P[(y+j)*p.Stride+x:])
	}
	if len(wearPics) > 600 {
		clear(wearPics)
	}
	wearPics[o] = q
	return q
}

func (p *computer) wardrobe(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	names := make([]string, len(wearTabs))
	for i, t := range wearTabs {
		names[i] = t.String()
	}
	t := p.tab["wear"]
	if u.Tabs(x, y, wd, &t, names...) {
		p.top["wear"] = 0
	}
	p.tab["wear"] = t

	// the mirror
	g.block(x, y+30, 150, 172, px.Wood[3], 2, 1)
	g.block(x+4, y+34, 142, 164, px.Blue[5], 2, 1)
	c.Rect(x+4, y+170, 142, 24, px.Blue[4])
	c.Glaze(x+30, y+184, 90, 6, 0, 50)
	for i := range 3 { // the glass
		for j := range 40 {
			c.Glaze(x+20+i*9+j, y+100-j*2+i*4, 4, 2, 0xFFFFFF, 40)
		}
	}
	clip := [4]string{"", "walk", "backidle", "dance"}[p.turn%4]
	g.figure(&w.Wear, x+75, y+188, 5, [4]int{x + 4, y + 34, 142, 164}, clip)
	if u.Button("turn", x, y+210, 72, 26, pick("Turn", "转一转")) {
		p.turn++
	}
	if u.Button("keep", x+78, y+210, 72, 26, pick("Keep set", "存搭配")) {
		have := false
		for _, s := range w.Sets {
			have = have || s.Outfit == w.Wear
		}
		if have || len(w.Sets) >= 60 {
			g.Sound("no")
		} else {
			w.Sets = append(w.Sets, OutfitSet{pick("Set ", "搭配 ") + num(len(w.Sets)+1), w.Wear})
			g.Toast("cloth", pick("Kept: set ", "已保存：搭配 ")+num(len(w.Sets)))
		}
	}

	l := w.wearables(t)
	if len(l) == 0 {
		g.para(x+170, y+40, 300, pick("No sets yet. Put things together and press “Keep set”.", "还没有搭配。自己配好以后按“存搭配”。"), cDim)
		return
	}
	at, used := p.tiles(g, "wear", x+168, y+30, 7, 3, 59, 68, len(l), func(i, sx, sy int) (hot, hit bool) {
		q := l[i]
		hot, hit = u.Area("wear:"+num(i), sx, sy, 56, 64)
		edge, fill := px.Wood[5], px.Wood[7]
		if q.on {
			edge, fill = px.Crab[3], px.Gold[5]
		}
		g.block(sx, sy, 56, 64, edge, 1)
		g.block(sx+2, sy+2, 52, 60, fill, 1)
		pic := wearPic(q.fit)
		n := 2
		if pic.W > 26 || pic.H > 30 {
			n = 1
		}
		dy := 0
		if hot {
			dy = -(g.T / 10 & 1) * 2
		}
		off := c.Clip(sx+2, sy+2, 52, 60)
		fy := sy + 58
		if n == 1 {
			fy = sy + 48
		}
		c.Draw(pic, sx+28, fy+dy, px.Opt{W: pic.W * n, H: pic.H * n})
		off()
		return
	})
	if at >= 0 {
		g.text(x+168, y+238, l[at].nam)
		if t == 7 && u.on && g.In.Press(KErase) {
			w.Sets = append(w.Sets[:at], w.Sets[at+1:]...)
			g.Sound("paper")
			return
		}
	}
	px.Text12.Right(c, x+wd-8, y+238, num(len(l)), cDim)
	if used >= 0 {
		w.Wear = l[used].put(w.Wear)
		w.Look = ""
		if t == 0 {
			w.Look = l[used].id
		}
		g.Sound("cloth")
		w.stat("dressed")
	}
}
