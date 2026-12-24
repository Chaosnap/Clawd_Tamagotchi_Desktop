package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The album: what he writes below his photographs, what there is to be found, the theme of the week, and pictures on the wall.

// motif is something that can be caught on a photograph.
type motif struct {
	Tag  string
	Name Tx
}

var motifs = []motif{{"me", T("Himself", "自拍")}, {"scenery", T("Only the land", "空镜头")}, {"friend", T("With a friend", "和朋友")}, {"crowd", T("A crowd", "热闹")}, {"all", T("Everybody", "全员合影")}, {"animal", T("Animals", "小动物")}, {"asleep", T("Somebody asleep", "睡着的邻居")}, {"morph", T("Not himself", "变身")}, {"jump", T("In the air", "跳在半空")}, {"behind", T("From behind", "背影")},
	{"dawn", T("Early light", "清晨")}, {"dusk", T("Evening light", "黄昏")}, {"night", T("Night", "夜景")}, {"stars", T("Stars", "星空")}, {"moon", T("Full moon", "满月")}, {"rain", T("Rain", "雨天")}, {"storm", T("Thunder", "雷雨")}, {"snow", T("Snow", "雪")}, {"fog", T("Fog", "雾")}, {"rainbow", T("Rainbow", "彩虹")}, {"aurora", T("Northern lights", "极光")}, {"meteor", T("Shooting star", "流星")},
	{"home", T("At home", "家里")}, {"garden", T("His garden", "家门口")}, {"farm", T("Farm", "农田牧场")}, {"plaza", T("Plaza", "广场")}, {"lake", T("Lake", "湖")}, {"seaside", T("Sea", "海")}, {"peak", T("Summit", "山顶")}, {"glade", T("Forest", "森林")}, {"spring", T("Hot spring", "温泉")}, {"campfire", T("Campfire", "篝火")}, {"die", T("The Die", "晶圆深处")}, {"feast", T("Feast", "节日")}}

func motifOf(tag string) *motif {
	for i := range motifs {
		if motifs[i].Tag == tag {
			return &motifs[i]
		}
	}
	return nil
}

func (w *World) motifCount() (n int) {
	for _, m := range motifs {
		n += b2i(w.Flags["motif:"+m.Tag] > 0)
	}
	return
}

func (s *Snap) has(tags ...string) bool {
	for _, t := range tags {
		if !slices.Contains(s.Tags, t) {
			return false
		}
	}
	return true
}

// whoName is the name of somebody on a photograph.
func whoName(id string) string {
	if kind, rest := kindOf(id); kind == "pet" {
		_, name := kindOf(rest)
		return name
	}
	if d := folkByID(id); d != nil {
		return d.Name.String()
	}
	return id
}

// noteFor is the line that he writes below a picture.
func (w *World) noteFor(s *Snap) string {
	one := func(l ...Tx) string { return l[hash(w.Photos, s.Day, 71)%len(l)].String() }
	who := ""
	for i, id := range s.Who {
		if i == 2 && len(s.Who) > 3 {
			who += pick(" and others", "他们")
			break
		}
		if i > 0 {
			who += pick([2]string{", ", " and "}[b2i(i == len(s.Who)-1)], "、")
		}
		who += whoName(id)
	}
	at := s.Where
	switch {
	case s.has("all"):
		return one(T("Everybody. Nobody blinked. Pip blinked.", "全员到齐，没有人眨眼。皮皮眨了。"), T("All of us. It took nine attempts and a biscuit.", "所有人。拍了九次，外加一块饼干。"))
	case s.has("aurora"):
		return one(T("The sky ran a screen saver.", "天空开了屏保。"), T("Green. I checked: it was not the monitor.", "绿色的。我确认过，不是显示器的问题。"))
	case s.has("meteor"):
		return one(T("It was faster than my wish. I sent the wish after it.", "它比我的愿望快，我让愿望追上去了。"))
	case s.has("rainbow"):
		return one(T("Seven colours, no licence needed.", "七种颜色，无需授权。"), T("The rain said sorry.", "雨来道歉了。"))
	case s.has("morph"):
		return one(T("Who is this? Asking for myself.", "这是谁？替我自己问的。"), T("My passport photo is out of date again.", "证件照又过期了。"))
	case s.has("crowd"):
		return one(T(who+". The picture is full. So am I, a little.", who+"。画面满满的，心里也是。"), T("More neighbours than pixels.", "邻居比像素还多。"))
	case s.has("asleep"):
		return one(T("Do not wake: "+who+".", "勿扰："+who+"。"), T("I pressed the shutter very quietly.", "我按快门按得非常轻。"))
	case s.has("me", "friend"):
		return one(T("With "+who+". "+at+", a good hour.", "和"+who+"，在"+at+"，正是好时候。"), T(who+" and me. I am the orange one.", who+"和我。橘色的那个是我。"), T("We said cheese. "+who+" meant it.", "我们喊了茄子。"+who+"是认真想吃。"))
	case s.has("animal"):
		return one(T(who+" did not hold still. That is the charm.", who+"不肯站好，这才可爱。"), T("Model: "+who+". Fee: snacks.", "模特："+who+"。酬劳：零食。"))
	case s.has("storm"):
		return one(T("The flash was not mine.", "闪光灯不是我开的。"))
	case s.has("snow"):
		return one(T("White, with an orange dot. The dot is me.", "一片白，中间一个橘点。橘点是我。"), T("The world is on mute.", "世界开了静音。"))
	case s.has("rain"):
		return one(T("Rain. The camera has an umbrella, I do not.", "下雨。相机有伞，我没有。"), T("Every puddle keeps a small sky.", "每个水洼都存了一小片天。"))
	case s.has("fog"):
		return one(T("Somewhere in there is "+at+".", at+"就在这里面的某处。"))
	case s.has("moon"):
		return one(T("The moon came out with the lens cap off.", "月亮今天没盖镜头盖。"))
	case s.has("stars"):
		return one(T("I counted them. Then I lost count, and began to look.", "我数星星，数乱了，才开始看。"))
	case s.has("dusk"):
		return one(T("The sun saves its work.", "太阳在保存今天。"), T("The light was orange. We matched.", "光是橘色的，我们很配。"))
	case s.has("dawn"):
		return one(T("Today, freshly unpacked.", "刚拆封的今天。"))
	case s.has("night"):
		return one(T("Dark, but cosy dark.", "黑是黑，但是很舒服的黑。"))
	case s.has("behind"):
		return one(T("My good side.", "我好看的那一面。"))
	case s.has("jump"):
		return one(T("I am still up there.", "我现在还在上面。"))
	case s.has("home"):
		return one(T("Home. The sofa insisted on being in it.", "家。沙发坚持要入镜。"), T("Nothing happened, beautifully.", "什么都没发生，发生得很美。"))
	case s.has("scenery"):
		return one(T(at+". I was behind the camera, for once.", at+"。难得我站在相机后面。"), T("Nobody in it. It was quiet, too.", "画面里没有人，当时也很安静。"))
	}
	return one(T(at+". A good day.", at+"。好天气，好心情。"), T("Proof that I was here.", "我来过的证据。"), T("I practised this pose for four minutes.", "这个姿势我练了四分钟。"), T("Orange is a neutral colour.", "橘色是百搭色。"), T("Saved. Also in the heart.", "已保存，心里也存了一份。"))
}

// ---- the theme of the week

type theme struct {
	Name Tx
	Tags []string
	W    Weather // it needs this weather in the week, or -1
}

var themes = []theme{{T("Two in one picture", "两个人的合影"), []string{"me", "friend"}, -1}, {T("The colour of the evening", "黄昏的颜色"), []string{"dusk"}, -1}, {T("Somebody with four legs", "四条腿的模特"), []string{"animal"}, -1}, {T("Water, and somebody beside it", "水边的人"), []string{"lake", "me"}, -1}, {T("The sea at any hour", "海的一天"), []string{"seaside"}, -1},
	{T("Night in the valley", "山谷的夜"), []string{"night"}, -1}, {T("Up in the air", "跳起来的瞬间"), []string{"jump"}, -1}, {T("Rainy day", "下雨天"), []string{"rain"}, Rain}, {T("Everything white", "一片白"), []string{"snow"}, Snow}, {T("Something in the fog", "雾里有什么"), []string{"fog"}, Fog}, {T("Forest light", "森林里的光"), []string{"glade"}, -1},
	{T("Four neighbours or more", "四个以上的邻居"), []string{"crowd"}, -1}, {T("My home", "我的家"), []string{"home"}, -1}, {T("The plaza is busy", "热闹的广场"), []string{"plaza", "friend"}, -1}, {T("From behind", "一个背影"), []string{"behind"}, -1}, {T("The field and I", "我和我的田"), []string{"farm", "me"}, -1}, {T("Dawn, for early birds", "给早起的人：清晨"), []string{"dawn"}, -1}, {T("View from the summit", "山顶的风景"), []string{"peak"}, -1}}

func (w *World) themeKey() string { return "theme:" + num(w.Clock.Day()/7) }

// theme is what the neighbours want to see this week; one that needs rain only comes if it rains.
func (w *World) theme() *theme {
	week := w.Clock.Day() / 7
	for i := range 40 {
		q := &themes[hash(week, i, w.Seed&0xFFFF+3)%len(themes)]
		if q.W < 0 {
			return q
		}
		for d := range 7 {
			if day := week*7 + d; planOf(w.Seed, day, w.seasonOf(day)).W == q.W {
				return q
			}
		}
	}
	return &themes[0]
}

func (q *theme) fits(s *Snap) bool { return s != nil && s.has(q.Tags...) }

// entry is the newest photograph of this week that fits the theme.
func (w *World) entry() string {
	q, week := w.theme(), w.Clock.Day()/7
	for i := len(w.Album) - 1; i >= 0; i-- {
		if s := w.Snaps[w.Album[i]]; s != nil && s.Day/7 == week && q.fits(s) {
			return w.Album[i]
		}
	}
	return ""
}

// themeCard is the sheet on the notice board, 140 x 96.
func (g *Game) themeCard(w *World, x, y int) {
	c, u, q := g.C, &g.ui, w.theme()
	g.dim(x+10, y+7, pick("Photo of the week", "本周摄影题目"))
	name := w.entry()
	done := w.Flags[w.themeKey()] > 0
	yy := y + 25
	for _, l := range px.Text12.Wrap(q.Name.String(), 122) {
		px.Text12.Text(c, x+10, yy, l, px.Crab[1], -1)
		yy += 15
	}
	if done {
		stamp(c, x+92, y+76, pick("CHOSEN", "已入选"))
	}
	if name != "" {
		s := w.Snaps[name]
		h := 34
		wd := min(62, s.X*h/max(1, s.Y))
		c.Rect(x+8, y+54, wd+4, h+4, px.Grey[7])
		c.Rect(x+8, y+h+58, wd+4, 2, px.Grey[4])
		if t := g.thumbOf(g.printOf(w, name), name, wd, h); t != nil {
			g.paste(t, x+10, y+56)
		}
	} else if !done {
		px.Text10.Text(c, x+10, y+64, pick("Any photo of this", "拍一张符合的照片"), cDim, -1)
		px.Text10.Text(c, x+10, y+76, pick("week will do. +80", "就能交，奖励 80"), cDim, -1)
	}
	if !done && name != "" && u.Button("theme", x+80, y+62, 54, 24, pick("Hand in", "投稿")) {
		w.Flags[w.themeKey()] = 1
		w.earn(80)
		w.give("ticket", 2, 0)
		w.Count["themes"]++
		f := w.Friends["pip"]
		f.P, f.Met = min(100, f.P+4), true
		w.note(T("My photo hangs on the notice board: "+q.Name.En+". Pip flew past it eleven times.", "我的照片挂上了公告栏，题目是“"+q.Name.Zh+"”。皮皮从它前面飞过去十一次。"), "photo")
		g.Sound("fanfare")
		g.Toast("photo", pick("Chosen! +80 and two tickets", "入选了！+80，外加两张游戏券"))
	}
}

// ---- the page

func (w *World) snapOf(name string) *Snap {
	if s := w.Snaps[name]; s != nil {
		if s.X == 0 {
			s.X, s.Y = W, H
		}
		return s
	}
	return &Snap{X: W, Y: H, Day: -1}
}

// photos is the page of the album.
func (p *computer) album(g *Game, w *World, x, y, dx, dw, ht int) {
	c, u := g.C, &g.ui
	love := p.tab["love"] > 0
	var l []string
	for i := len(w.Album) - 1; i >= 0; i-- {
		if !love || w.snapOf(w.Album[i]).Star {
			l = append(l, w.Album[i])
		}
	}
	if len(w.Album) == 0 {
		g.put("n_camera", x+124, y+70, 4, false)
		g.para(x+20, y+110, 220, pick("No photographs yet. Take the camera from the bag and press F. F12 always takes the whole window.", "还没有照片。从背包拿出相机，按 F 就能拍。F12 随时能截下整个窗口。"), cDim)
		return
	}
	for i, s := range []string{pick("All", "全部"), pick("Favourites", "喜欢的")} {
		if hot, hit := u.Area("love"+num(i), x+i*62, y, 60, 18); true {
			fill, ink := px.Wood[7], cDim
			if i == b2i(love) {
				fill, ink = px.Crab[3], px.Grey[7]
			} else if hot {
				fill = px.Wood[6]
			}
			g.block(x+i*62, y, 60, 18, fill, 1)
			px.Text12.Center(c, x+i*62, y+2, 60, s, ink)
			if hit {
				p.tab["love"] = i
				g.Sound("tick")
			}
		}
	}
	px.Text10.Right(c, x+248, y+4, pick("motifs ", "题材 ")+num(w.motifCount())+"/"+num(len(motifs)), cDim)
	y0 := y
	y, ht = y+22, ht-22
	id := func(i int) string { return l[i] }
	at, used := p.tiles(g, "phot", x, y, 3, 3, 82, 68, len(l), func(i, sx, sy int) (hot, hit bool) {
		hot, hit = u.Area("phot:"+num(i), sx, sy, 78, 64)
		s := w.snapOf(l[i])
		h := 52
		wd := s.X * h / s.Y
		if wd > 70 {
			wd, h = 70, 70*s.Y/s.X
		}
		wd, h = wd&^1, h&^1
		lift := 2 * b2i(hot)
		px0, py := sx+39-wd/2, sy+32-h/2-lift
		if p.sel["phot"] == l[i] {
			c.Rect(px0-5, py-5, wd+10, h+10, px.Crab[4])
		}
		c.Glaze(px0-1, py-1+lift, wd+6, h+6, 0, 60)
		c.Rect(px0-3, py-3, wd+6, h+6, px.Grey[7])
		if t := g.thumbOf(g.printOf(w, l[i]), l[i], wd, h); t != nil {
			g.paste(t, px0, py)
		} else {
			c.Rect(px0, py, wd, h, px.Wood[6])
		}
		if s.Star {
			g.sprite("j_heart", px0+wd-4, py+4, px.Opt{})
		}
		return
	})
	if len(l) == 0 {
		g.para(x+20, y+40, 210, pick("Press the heart below a picture that you like.", "在喜欢的照片下面点爱心，就会收在这里。"), cDim)
		return
	}
	k := p.chosen(g, "phot", len(l), at, used, id)
	if k < 0 {
		return
	}
	name := l[k]
	s := w.snapOf(name)
	const most = 140
	h := most
	wd := s.X * h / s.Y
	if wd > dw-40 {
		wd, h = dw-40, (dw-40)*s.Y/s.X
	}
	wd, h = wd&^1, h&^1
	bx := dx + (dw-wd)/2&^1
	c.Glaze(bx-3, y0-3+4, wd+12, h+12, 0, 60)
	c.Rect(bx-5, y0-1, wd+10, h+10, px.Grey[7])
	if t := g.thumbOf(g.printOf(w, name), name, wd, h); t != nil {
		g.paste(t, bx, y0+4)
	} else {
		c.Rect(bx, y0+4, wd, h, px.Wood[6])
		if g.prints.gone[name] {
			px.Text12.Center(c, bx, y0+h/2, wd, pick("The file is gone", "文件不见了"), cDim)
		}
	}
	if hot, hit := u.Area("big", bx, y0+4, wd, h); hot && u.mouse || hit {
		u.Tip(pick("Look at it in full size", "看大图"), g.In.MX, g.In.MY)
		if hit {
			g.Push(&viewer{l: l, at: k})
			g.Sound("page")
		}
	}
	ty := y0 + h + 16
	if s.Day >= 0 {
		for i, q := range px.Text12.Wrap(s.Note, dw-20) {
			if i < 2 {
				px.Text12.Center(c, dx, ty, dw, q, cInk)
				ty += 15
			}
		}
		px.Text10.Center(c, dx, ty+3, dw, w.Clock.dateOf(s.Day).String()+"  "+clockText(s.Min)+"  "+s.Where+"  "+weatherNames[s.W].String(), cDim)
	} else {
		px.Text10.Center(c, dx, ty+6, dw, name, cDim)
	}
	by := y0 + ht + 22 - 26
	heart := pick("Like", "喜欢")
	if s.Star {
		heart = pick("Liked", "已喜欢")
	}
	bw := (dw - 24) / 4
	if u.Button("like", dx, by, bw, 24, heart) && w.Snaps[name] != nil {
		s.Star = !s.Star
		g.Sound("tick")
	}
	if u.Button("hang", dx+bw+8, by, bw, 24, pick("Hang up", "挂起来")) {
		id := "photo:" + num(s.Shape) + ":" + name
		if w.Store[id] == 0 {
			w.Store[id] = 1
			g.Sound("paper")
			g.Toast("photo", pick("Framed. It lies with the furniture for the walls.", "装好框了，在布置房间的墙饰里。"))
		} else {
			g.Toast("photo", pick("It is already framed.", "已经装好框了，去布置房间就能挂。"))
		}
	}
	if u.Button("send", dx+2*(bw+8), by, bw, 24, pick("Give away", "送人")) {
		g.Push(&giver{name: name})
		g.Sound("tab")
	}
	if u.Button("toss", dx+3*(bw+8), by, bw, 24, pick("Throw away", "删掉")) {
		g.Ask(pick("Take this picture out of the album? The file in the folder stays.", "把这张从相册里拿掉吗？文件夹里的文件会留着。"), pick("Take it out", "拿掉"), true, func() {
			if i := slices.Index(w.Album, name); i >= 0 {
				w.Album = slices.Delete(w.Album, i, i+1)
				delete(w.Snaps, name)
			}
		})
	}
}

// ---- one picture as large as it goes

type viewer struct {
	l  []string
	at int
	t  int
}

// Run shows it on a dark table; left and right turn the pages.
func (q *viewer) Run(g *Game, on bool) {
	w, c, in := g.W, g.C, g.In
	q.t++
	c.Rect(0, 0, W, H, px.Wood[1])
	for i := range 9 {
		c.Rect(0, i*44, W, 2, px.Wood[0])
	}
	name := q.l[q.at]
	s := w.snapOf(name)
	pw, ph := s.X, s.Y
	if ph > 304 {
		pw, ph = pw*304/ph&^1, 304
	}
	x, y := (W-pw)/2&^1, 14
	if p := g.printOf(w, name); p != nil {
		c.Glaze(x-2, y, pw+14, ph+14, 0, 110)
		c.Rect(x-6, y-6, pw+12, ph+12, px.Grey[7])
		if p.W != pw || p.H != ph {
			p = g.thumbOf(p, name, pw, ph)
		}
		g.paste(p, x, y)
	} else {
		c.Rect(x-6, y-6, pw+12, ph+12, px.Wood[2])
	}
	px.Text12.Center(c, 0, H-30, W, w.Clock.dateOf(s.Day).String()+"  "+clockText(s.Min)+"  "+s.Where+"  "+weatherNames[s.W].String(), px.Wood[7])
	px.Text10.Center(c, 0, H-14, W, num(q.at+1)+" / "+num(len(q.l)), px.Wood[5])
	if !on {
		return
	}
	d := b2i(in.Rep(KRight) || in.Rep(KNext) || in.Wheel < 0) - b2i(in.Rep(KLeft) || in.Rep(KPrev) || in.Wheel > 0)
	for i := range 2 {
		ax := 10 + i*(W-40)
		hot := in.MIn && in.in(ax-10, 100, 40, 130)
		col := px.Wood[4+4*b2i(hot)]
		for j := range 10 {
			c.Rect(ax+8+(1-2*i)*(min(j, 9-j)*-2+4), 155+j*2, 4, 2, col)
		}
		if hot {
			g.ui.point = true
			if in.MHit&1 != 0 {
				d = 2*i - 1
			}
		}
	}
	if d != 0 {
		q.at = mod(q.at+d, len(q.l))
		g.Sound("page")
	} else if in.Press(KA) || in.Press(KB) || in.Press(KMenu) || in.MHit&1 != 0 && !in.in(0, 100, 30, 130) && !in.in(W-40, 100, 40, 130) {
		g.Pop()
		g.Sound("back")
	}
}

// ---- giving a picture to somebody

type giver struct {
	name string
	t    int
}

// Over leaves the album visible.
func (q *giver) Over() {}

var photoThanks = map[string]Tx{
	"moss": T("I will look at it slowly. That takes until autumn.", "我慢慢看，大概能看到秋天。"), "pagu": T("Priceless. I mean it: I will not put a price on it.", "无价之宝。我是说，我不给它标价了。"), "pip": T("For me? For me! I have shown it to everybody already!", "给我的？给我的！我已经拿去给所有人看过了！"),
	"otto": T("Goes right beside the fish that got away.", "就挂在那条溜走的大鱼旁边。"), "hoot": T("A document. I shall file it under “pleasant”.", "珍贵的史料。我把它归到“愉快”一类。"), "bolt": T("IMAGE RECEIVED. STORED TWICE. ONCE WOULD NOT DO.", "收到图片。存了两份。一份不够。"),
	"fern": T("It smells of paper and of that day.", "闻起来有纸的味道，还有那天的味道。"), "kernel": T("(Sits down on it. That is a yes.)", "（一屁股坐在上面。意思是喜欢。）"), "lumi": T("I will hang it where it is light. So: beside me.", "我要挂在有光的地方，也就是我旁边。"), "null": T("I can be seen on it? … Oh.", "我也能被拍到吗？……啊。"), "oracle": T("I had expected it. I am glad all the same.", "我早就料到了，但还是很高兴。"),
}

// Run shows the friends that he can give it to.
func (q *giver) Run(g *Game, on bool) {
	w, u, c := g.W, &g.ui, g.C
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(q.t*16, 90))
	const x, y, wd, ht = 150, 92, 340, 172
	g.Window(x, y, wd, ht, pick("Who gets this picture?", "这张送给谁？"), 0)
	u.begin("giver", on)
	s := w.snapOf(q.name)
	i := 0
	said := ""
	for _, d := range folkDefs {
		f := w.Friends[d.ID]
		if f == nil || !f.Met {
			continue
		}
		bx, by := x+16+i%6*52, y+36+i/6*52
		i++
		hot, hit := u.Area("to"+d.ID, bx, by, 48, 48)
		fill := px.Wood[7]
		if hot {
			fill = px.Grey[7]
			said = d.Name.String()
			if slices.Contains(s.Who, d.ID) {
				said += pick(" is on it. That counts double.", "也在照片里，会特别高兴。")
			}
		}
		g.block(bx, by, 48, 48, fill, 1)
		g.face(d, bx+24, by+42, 2, true)
		if slices.Contains(s.Who, d.ID) {
			g.sprite("j_heart", bx+40, by+8, px.Opt{})
		}
		if !hit {
			continue
		}
		key := "gave:" + q.name + ":" + d.ID
		if w.Flags[key] > 0 || w.Daily["photo:"+d.ID] > 0 {
			g.Toast("", d.Name.String()+pick(" already has one today.", "今天已经收到过一张了。"))
			g.Sound("no")
			continue
		}
		w.Flags[key], w.Daily["photo:"+d.ID] = 1, 1
		n := 3 + 6*b2i(slices.Contains(s.Who, d.ID))
		f.P = min(100, f.P+n)
		w.Count["photogifts"]++
		g.Pop()
		g.Sound("happy")
		g.Toast("heart", d.Name.String()+pick(": ", "：")+photoThanks[d.ID].String())
		break
	}
	if i == 0 {
		g.para(x+20, y+50, wd-40, pick("He does not know anybody yet. Go and say hello first.", "还不认识谁呢。先去打个招呼吧。"), cDim)
	}
	px.Text12.Center(c, x, y+ht-28, wd, said, cInk)
	u.end()
	if on && g.Top() == Screen(q) && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
}

// ---- on the wall

// pieceOf finds a piece of furniture; what he has photographed or painted becomes one when it is needed.
func pieceOf(id string) *Furniture {
	if f := Furnitures[id]; f != nil {
		return f
	}
	kind, rest := kindOf(id)
	f := &Furniture{ID: id, Group: "wall", On: "wall", Sort: 9999}
	switch kind {
	case "photo":
		shape, _ := kindOf(rest)
		s := map[string]string{"1": "u_photo_square", "2": "u_photo_tall", "3": "u_photo_wide"}[shape]
		if s == "" {
			s = "u_photo"
		}
		f.S, f.Name = px.Get(s), T("A photograph", "一张照片")
	case "painting":
		f.S, f.Name = px.Get("u_picture"), T("His own painting", "自己画的画")
	default:
		return nil
	}
	Furnitures[id] = f
	return f
}

// pictures that he has made himself, for the drawer of the walls.
func (w *World) ownPictures() (l []string) {
	for id, n := range w.Store {
		if n > 0 && (strings.HasPrefix(id, "photo:") || strings.HasPrefix(id, "painting:")) {
			l = append(l, id)
		}
	}
	slices.Sort(l)
	return
}

// hung gives the picture in a frame at a size.
func (w *World) hung(id string, wd, h int) *px.Canvas {
	g := w.g
	kind, rest := kindOf(id)
	switch kind {
	case "photo":
		_, name := kindOf(rest)
		if t := g.prints.thumbs[name+"/"+num(wd)+"x"+num(h)]; t != nil {
			return t
		}
		return g.thumbOf(g.printOf(w, name), name, wd, h)
	case "painting":
		n := 0
		for _, ch := range rest {
			n = n*10 + int(ch-'0')
		}
		return w.canvas(n, wd, h)
	}
	if n := len(w.Pictures) - 1 - b2i(id == "painting_wide"); id == "painting" || id == "painting_wide" { // the frames from the shop show what he painted last
		return w.canvas(n, wd, h)
	}
	return nil
}

// canvas is one of his paintings in a size; before there is any, the one that came with the frame.
func (w *World) canvas(n, wd, h int) *px.Canvas {
	name := "canvas" + num(n)
	if n >= 0 && n < len(w.Pictures) {
		name += "_" + num(w.Pictures[n].Day)
	}
	if t := w.g.prints.thumbs[name+"/"+num(wd)+"x"+num(h)]; t != nil {
		return t
	}
	c := px.NewCanvas(64, 44)
	if n >= 0 && n < len(w.Pictures) && len(w.Pictures[n].P) >= 64*44 {
		for i := range c.P {
			c.P[i] = px.Pal[w.Pictures[n].P[i]]
		}
	} else { // an orange block on a hill, in the evening
		c.Rect(0, 0, 64, 44, px.Gold[6])
		c.Rect(0, 14, 64, 30, px.Orange[5])
		c.Disc(46, 20, 8, 8, px.Red[5])
		c.Disc(18, 58, 34, 34, px.Green[4])
		c.Disc(56, 64, 32, 32, px.Green[3])
		c.Rect(14, 17, 12, 7, px.Crab[3])
		c.Rect(16, 19, 2, 2, px.Ink[1])
		c.Rect(22, 19, 2, 2, px.Ink[1])
		for i := range 4 {
			c.Rect(14+i*3+b2i(i > 1), 24, 2, 3, px.Crab[3])
		}
	}
	return w.g.thumbOf(c, name, wd, h)
}

// drawHung fills a frame on the wall.
func drawHung(v *View, t *Thing) {
	if v.hung == nil || t.Piece == nil {
		return
	}
	f := t.S.F[0]
	x0, y0 := v.SX(t.X-f.AX+2), v.SY(t.Y-t.Lift-f.AY+2)
	wd, h := v.Len(f.W-4), v.Len(f.H-4)
	p := v.hung(t.Piece.ID, wd, h)
	if p == nil {
		return
	}
	c := v.C
	for j := max(0, -y0); j < min(h, c.H-y0); j++ {
		for i := max(0, -x0); i < min(wd, c.W-x0); i++ {
			k := (y0+j)*c.W + x0 + i
			c.P[k] = c.P[k]&0xFF000000 | p.P[j*wd+i]
		}
	}
}
