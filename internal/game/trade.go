package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// ---- the shipping crate

type crate struct {
	l computer
	t int
}

func newCrate(g *Game) Screen {
	return &crate{l: computer{top: map[string]int{}, sel: map[string]string{}}}
}

// Over leaves the farm visible.
func (q *crate) Over() {}

// Run shows the bag at the left and the crate at the right; things change sides.
func (q *crate) Run(g *Game, on bool) {
	w, u, c := g.W, &g.ui, g.C
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(q.t*16, 90))
	const x, y, wd, ht = 24, 28, 592, 300
	g.Window(x, y, wd, ht, pick("Shipping crate", "出货箱"), 0)
	u.begin("crate", on)
	var bag []Stack
	for _, b := range w.sorted("") {
		if i := Items[b.ID]; i.Price > 1 && b.ID != "photo" && b.ID != "ticket" {
			bag = append(bag, b)
		}
	}
	pane := func(key string, l []Stack, x, cols int, title string) int {
		g.text(x, y+30, title)
		for i := range cols * 5 {
			if i >= len(l)-q.l.top[key]*cols {
				g.block(x+i%cols*36, y+50+i/cols*36, 32, 32, px.Wood[7], 1)
				g.block(x+i%cols*36+2, y+52+i/cols*36, 28, 28, cPaper, 1)
			}
		}
		at, used := q.l.tiles(g, key, x, y+50, cols, 5, 36, 36, len(l), func(i, sx, sy int) (hot, hit bool) {
			hot, hit = u.Slot(key+":"+num(i), sx, sy, l[i].ID, l[i].N, false)
			for k := range l[i].Q {
				c.Rect(sx+3+k*4, sy+27, 3, 3, px.Gold[4])
			}
			return
		})
		if at >= 0 {
			b := l[at]
			tx, ty := x+at%cols*36, y+50+(at/cols-q.l.top[key])*36+36
			u.Tip(nameOf(b.ID)+"  "+num(w.worth(b.ID, b.Q))+" × "+num(b.N), tx, ty)
			if on && g.In.Press(KTool) { // only one
				used = at + 1000
			}
		}
		return used
	}
	from := pane("bag", bag, x+14, 8, pick("Your bag", "背包"))
	back := pane("in", w.Crate, x+336, 6, pick("In the crate", "箱子里"))
	for i := range 3 {
		c.Rect(x+316+i*2, y+134+i*2, 2, 12-i*4, px.Crab[3])
	}
	switch {
	case from >= 0:
		b := bag[from%1000]
		n := b.N
		if from >= 1000 {
			n = 1
		}
		for i := range w.Bag {
			if w.Bag[i].ID == b.ID && w.Bag[i].Q == b.Q {
				w.drop(i, n)
				break
			}
		}
		w.Crate = pile(w.Crate, Stack{b.ID, n, b.Q})
		g.Sound("land")
	case back >= 0:
		b := w.Crate[back%1000]
		n := b.N
		if back >= 1000 {
			n = 1
		}
		if w.Crate[back%1000].N -= n; w.Crate[back%1000].N <= 0 {
			w.Crate = append(w.Crate[:back%1000], w.Crate[back%1000+1:]...)
		}
		w.add(b.ID, n, b.Q)
		g.Sound("pick")
	}
	sum := 0
	for _, b := range w.Crate {
		sum += w.worth(b.ID, b.Q) * b.N
	}
	by := y + ht - 58
	g.line(x+14, by, wd-28)
	g.dim(x+14, by+10, pick("Pagu fetches it before dawn and leaves the money.", "帕古天亮前会来取，钱留在原处。"))
	s := num(sum)
	px.Text12.Big(c, x+wd-16-px.Text12.Width(s)*2, by+6, s, px.Gold[1])
	g.iconAt("coin", x+wd-32-px.Text12.Width(s)*2, by+20, 2, px.Opt{})
	kx := x + 14
	kx += g.keyCap(kx, by+30, g.keyName(KA), false) + 6
	g.dim(kx, by+31, pick("the whole pile", "整叠放"))
	kx += px.Text12.Width(pick("the whole pile", "整叠放")) + 16
	kx += g.keyCap(kx, by+30, g.keyName(KTool), false) + 6
	g.dim(kx, by+31, pick("only one", "只放一个"))
	kx += px.Text12.Width(pick("only one", "只放一个")) + 16
	if u.Key(KMenu, kx, by+30) && on {
		g.Pop()
	}
	g.dim(kx+capWidth(g.keyName(KMenu))+6, by+31, pick("Close", "关上"))
	u.end()
	if on && g.In.Press(KB) {
		g.Pop()
		g.Sound("back")
	}
}

// pile adds a stack to others.
func pile(l []Stack, b Stack) []Stack {
	for i := range l {
		if l[i].ID == b.ID && l[i].Q == b.Q {
			l[i].N += b.N
			return l
		}
	}
	return append(l, b)
}

// ---- the notice board

// request is what somebody asks for on the board.
type request struct {
	Who string
	ID  string
	N   int
	Pay int
}

var requestTexts = map[string]Tx{
	"moss": T("Looking for @. No hurry. This year would be fine.", "想要@。不急，今年之内就行。"), "pagu": T("WANTED: @. I pay in coins that have been polished.", "求购@。用擦得锃亮的钱币付账。"), "pip": T("QUICK! @! I mean please. I am already back.", "快！@！我是说，拜托啦。我已经飞回来等了。"),
	"otto": T("@ wanted. In exchange I tell you where they bite.", "找@。换你一个会咬钩的好地方。"), "hoot": T("For a study I need @. Quiet delivery preferred.", "做研究需要@。请安静地送来。"), "bolt": T("REQUEST 404: @ NOT FOUND. PLEASE FIND.", "请求 404：未找到@。请协助查找。"),
	"fern": T("The soup is missing something. It says: @.", "汤里少了一样东西。它说，是@。"), "kernel": T("(A paw print, and a drawing of @. Surprisingly good.)", "（一个爪印，还有一张@的画，画得意外地好。）"), "lumi": T("For a new coat: @. It will be very light. In both ways.", "做新大衣要用@。会很轻，也会很亮。"), "null": T("… @. If somebody can read this.", "……@。要是有人看得见这张纸的话。"),
}

// requests of the day. They ask for things that can be found or made at this time of the year.
func (w *World) requests() (l []request) {
	r := NewRand(uint64(w.Seed)*31 + uint64(w.Clock.Day())*2654435761)
	season := num(int(w.season()))
	var goods []string
	for _, c := range cropOrder {
		if strings.Contains(c.Seasons, season) && c.Seed < 60 {
			goods = append(goods, c.ID)
		}
	}
	goods = append(goods, "wood", "stone", "berry", "shell_fan", "egg", "coal", "flour", "copper", "seaweed", "mushroom", "herb", "clam")
	used := map[string]bool{"oracle": true}
	for len(l) < 3 {
		d := One(r, folkDefs)
		if used[d.ID] {
			continue
		}
		used[d.ID] = true
		id := One(r, goods)
		if r.P(60) {
			if k := One(r, d.Ask); Items[k] != nil {
				id = k
			}
		}
		n := clamp(70/max(8, Items[id].Price), 1, 5)
		n = r.In(1, n)
		l = append(l, request{d.ID, id, n, Items[id].Price*n*17/10 + 8 + r.N(8)})
	}
	return
}

type notice struct{ t int }

func newNotice(g *Game) Screen { return &notice{} }

// Over leaves the plaza visible.
func (q *notice) Over() {}

var boardNews = []Tx{T("LOST: one sock. FOUND: one sock. They do not match.", "寻物：袜子一只。招领：袜子一只。不是同一双。"), T("The bench on the plaza has been sat on 10 000 times. Congratulations, bench.", "广场长椅被坐满一万次。恭喜长椅。"), T("Whoever borrowed the ladder: we are still up here.", "借走梯子的朋友：我们还在上面。"),
	T("Free to a good home: seven tomatoes and an opinion.", "赠送：番茄七个，意见一条。"), T("Choir tonight. No previous notes required.", "今晚合唱，不要求识谱。"), T("The well asks not to be thanked so loudly at night.", "水井表示，夜里道谢请小声一点。"), T("The clock tower is not late. There is no clock tower.", "钟楼没有慢。这里没有钟楼。"),
	T("Reward for the return of my motivation. Small, blue, runs fast.", "悬赏寻找我的干劲：小小的，蓝色，跑得快。"), T("Do not feed the bugs. They file reports about it.", "请勿投喂虫子，它们会写报告。"), T("Please close the gate. The sheep have opinions about freedom.", "请随手关门。羊对自由有自己的看法。"), T("Speed limit for clouds: none so far.", "云的限速：暂无。"), T("Tomorrow has been confirmed.", "明天已确认会到来。")}

// Run shows three requests, the weather, the coming feasts and some news.
func (q *notice) Run(g *Game, on bool) {
	w, u, c := g.W, &g.ui, g.C
	q.t++
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(q.t*16, 90))
	const x, y, wd, ht = 40, 16, 560, 316
	c.Glaze(x+6, y+ht, wd-6, 6, px.RGB(20, 12, 30), 90)
	g.box(x, y, wd, ht, px.Wood[3])
	c.Rect(x+2, y+2, wd-4, 2, px.Wood[4])
	c.Rect(x+10, y+10, wd-20, ht-20, px.Wood[1])
	c.Rect(x+12, y+12, wd-24, ht-24, px.Wood[5])
	for i := range 60 { // crumbs of cork
		c.Rect(x+14+hash(i, 7, 91)%(wd-32)&^1, y+14+hash(i, 8, 91)%(ht-32)&^1, 4, 2, px.Wood[4+i%2*2])
	}
	u.begin("notice", on)
	paper := func(px0, py, pw, ph, tilt int, pin uint8) {
		c.Glaze(px0+4, py+4, pw, ph, px.RGB(40, 20, 20), 70)
		c.Rect(px0, py, pw, ph, cPaper)
		c.Rect(px0, py+ph-2, pw, 2, cSoft)
		c.Rect(px0+pw/2-3+tilt, py-3, 6, 6, pin)
		c.Rect(px0+pw/2-3+tilt, py-3, 2, 2, px.Lighter[pin])
	}
	for i, r := range w.requests() {
		d := folkByID(r.Who)
		nx, ny := x+24+i*174, y+28+i%2*6
		paper(nx, ny, 164, 146, 6-i*5, [3]uint8{px.Red[4], px.Gold[3], px.Blue[4]}[i])
		g.face(d, nx+24, ny+42, 2, true)
		g.text(nx+48, ny+10, d.Name.String())
		n := w.count(r.ID)
		px.Text12.Text(c, nx+48, ny+27, "+"+num(r.Pay), px.Gold[1], -1)
		g.iconAt("coin", nx+56+px.Text12.Width("+"+num(r.Pay)), ny+34, 1, px.Opt{})
		what := pick(num(r.N)+" ", num(r.N)+" 个") + nameOf(r.ID)
		if english && r.N == 1 {
			what = nameOf(r.ID)
		}
		g.para(nx+10, ny+50, 144, strings.Replace(requestTexts[r.Who].String(), "@", what, 1), cInk)
		done := w.Daily["req"+num(i)] > 0
		g.block(nx+8, ny+112, 28, 28, px.Wood[7], 1)
		g.icon(r.ID, nx+8, ny+112, px.Opt{})
		if done {
			stamp(c, nx+100, ny+124, pick("DONE", "已完成"))
			continue
		}
		col := px.Red[2]
		if n >= r.N {
			col = px.Green[2]
		}
		px.Text12.Text(c, nx+42, ny+120, num(min(n, 99))+"/"+num(r.N), col, -1)
		if u.Button("req"+num(i), nx+90, ny+114, 66, 24, pick("Hand over", "交给他们")) {
			if n < r.N {
				g.Sound("no")
				continue
			}
			w.take(r.ID, r.N)
			w.Daily["req"+num(i)] = 1
			w.earn(r.Pay)
			w.Count["requests"]++
			f := w.Friends[r.Who]
			f.P = min(100, f.P+4)
			f.Met = true
			g.Sound("fanfare")
			g.Toast("heart", d.Name.String()+pick(" is happy", "很高兴"))
		}
	}
	// the weather
	ly := y + 194
	paper(x+24, ly, 164, 96, -4, px.Mint[1])
	g.dim(x+34, ly+7, pick("Weather", "天气"))
	day := w.Clock.Day()
	for i := range 4 {
		k := planOf(w.Seed, day+i+1, w.seasonOf(day+i+1))
		fx := x + 32 + i*38
		px.Text10.Center(c, fx, ly+27, 36, weekdays[w.Clock.dateOf(day+i+1).Wd].String(), cDim)
		weatherIcon(c, fx+10, ly+44, k.W, 720, g.T)
		px.Text10.Center(c, fx, ly+68, 36, k.W.String(), cInk)
	}
	// feasts
	paper(x+198, ly+4, 188, 96, 8, px.Purple[4])
	g.dim(x+208, ly+11, pick("Coming up", "快到了"))
	l, in := w.coming(40)
	if len(l) == 0 {
		g.para(x+208, ly+36, 168, pick("Nothing for a while. Ordinary days are underrated.", "最近没有节日。平常日子也很好。"), cInk)
	}
	for i, f := range l {
		if i > 2 {
			break
		}
		g.fit(f.Icon, x+206, ly+28+i*22, 20, 20, 1, px.Opt{})
		g.text(x+232, ly+32+i*22, fitted(px.Text12, f.Name.String(), 96))
		t := pick("in "+num(in[i])+" d", num(in[i])+" 天后")
		if in[i] == 0 {
			t = pick("today", "今天")
		}
		px.Text12.Right(c, x+378, ly+32+i*22, t, px.Crab[1])
	}
	// news
	paper(x+396, ly, 140, 96, -10, px.Orange[3])
	if w.Flags[w.themeKey()] > 0 && day%2 == 0 {
		g.para(x+406, ly+12, 122, boardNews[day%len(boardNews)].String(), cInk)
	} else {
		g.themeCard(w, x+396, ly)
	}
	if u.Key(KMenu, x+wd-20-capWidth(g.keyName(KMenu)), y+ht+4) && on {
		g.Pop()
	}
	u.end()
	if on && g.In.Press(KB) {
		g.Pop()
		g.Sound("back")
	}
}

// stamp is a red mark on a piece of paper.
func stamp(c *px.Canvas, x, y int, s string) {
	tw := px.Text12.Width(s) + 14
	x -= tw / 2
	y -= 10
	c.Rect(x+2, y, tw-4, 2, px.Red[4])
	c.Rect(x+2, y+18, tw-4, 2, px.Red[4])
	c.Rect(x, y+2, 2, 16, px.Red[4])
	c.Rect(x+tw-2, y+2, 2, 16, px.Red[4])
	px.Text12.Text(c, x+7, y+4, s, px.Red[4], -1)
}

// ---- making things

// plan of something that he can make: how many come out, what it takes, which rank he needs.
type making struct {
	ID   string
	N    int
	Rank int
	Tab  int
	Need []Stack
}

var makings = readMakings(`
0|plank*2|1|wood:3
0|rope|1|hay:4
0|compost*2|1|hay:3
0|cloth*2|1|wool
0|brick*2|2|clay:2 coal
0|paint*2|2|berry:3 herb
0|glass*2|2|quartz coal
0|bar_copper|2|copper:3 coal
0|bar_iron|3|iron:3 coal
0|bar_gold|4|goldore:3 coal
0|wire*2|2|bar_copper
0|gear*2|3|bar_iron
0|magnet|4|bar_iron wire:2
0|led*2|4|glass wire quartz
0|battery|4|bar_copper wire orange
0|chip|5|siliconore:3 wire bar_gold
0|chip*2|6|siliconbud:2 wire
1|bait*6|1|seaweed
1|sapling|2|acorn:5 compost
1|sprinkler|3|bar_iron gear rope
1|gift|2|cloth rope candy
1|lantern|2|cloth plank coal
1|firework|3|coal:2 paint rope
1|potion|4|herb:3 honey mushroom_glow
1|hay*3|1|wheat:2
1|flag:scarecrow|2|hay:8 cloth plank:2
1|u:pot|1|clay:3
1|u:vase|2|clay:4 paint
1|u:candles|2|honey:2 rope
1|u:crabdoll|3|cloth:3 wool:2
1|u:duck|3|cloth paint magnet
1|u:snowglobe|4|glass:2 icecrystal plank
1|u:terrarium|3|glass:3 herb:2 stone:2
1|u:bunting_red|2|cloth rope
1|u:bunting_blue|2|cloth rope
1|u:bunting_green|2|cloth rope
1|u:wreath|2|pinecone:4 berry:3 rope
1|u:rubik|4|gear paint:2 chip
2|u:stool|1|plank:2
2|u:chair|1|plank:3
2|u:table_small|1|plank:3
2|u:bench|2|plank:5
2|u:table|2|plank:5
2|u:table_cloth|2|plank:4 cloth:2
2|u:bookshelf_low|2|plank:6 rope
2|u:chest|3|plank:6 bar_iron
2|u:easel|2|plank:4 rope
2|u:bookshelf|4|plank:9 paint
2|u:bed_patch|3|plank:8 cloth:4
2|u:hammock|3|rope:5 cloth:3
2|u:bean_red|2|cloth:4 hay:4
2|u:bean_blue|2|cloth:4 hay:4
2|u:bean_green|2|cloth:4 hay:4
2|u:rug_red|3|cloth:6 paint
2|u:rug_blue|3|cloth:6 paint
2|u:rug_green|3|cloth:6 paint
2|u:rug_star|5|cloth:8 paint:2 starstone
2|u:rug_heart|4|cloth:7 paint:2
2|u:clock|3|gear:3 plank:2
2|u:cuckoo|5|gear:5 plank:4 feather
2|u:lamp_desk|4|led wire bar_iron
2|u:lamp|4|led cloth:2 plank
2|u:lamp_moon|5|led:2 glass:3 shell_moon
2|u:lamp_lava|5|led glass:4 honey
2|u:lights|4|led:3 wire:2
2|u:neon|6|led:4 glass:3 wire:2
2|u:kotatsu|5|plank:6 cloth:4 coal:4
2|u:chess|3|plank:3 stone:4
2|u:trainset|6|gear:6 plank:3 bar_iron paint
2|u:radio|5|chip wire:3 plank:2
2|u:robot|6|gear:4 battery chip bar_iron:2
2|u:scope|7|chip:2 led:2 wire:4 glass
2|u:telescope|7|glass:4 bar_copper:3 gear:2 plank:3
2|u:tank|5|glass:8 plank:3
2|u:fireplace|6|brick:14 stone:6
2|u:oven_brick|6|brick:16 clay:4
2|u:printer3d|8|chip:2 gear:6 wire:4 bar_iron:3
2|u:statue|5|stone:24
2|u:piano|8|plank:12 wire:8 bar_iron:2
2|u:throne|9|bar_gold:3 cloth:6 ruby:2
`)

func readMakings(s string) (l []making) {
	for _, q := range strings.Split(strings.TrimSpace(s), "\n") {
		f := strings.Split(q, "|")
		m := making{N: 1}
		m.Tab, _ = strconv.Atoi(f[0])
		id, n, many := strings.Cut(f[1], "*")
		if m.ID = id; many {
			m.N, _ = strconv.Atoi(n)
		}
		m.Rank, _ = strconv.Atoi(f[2])
		for _, k := range strings.Fields(f[3]) {
			id, n, many := strings.Cut(k, ":")
			b := Stack{ID: id, N: 1}
			if many {
				b.N, _ = strconv.Atoi(n)
			}
			m.Need = append(m.Need, b)
		}
		l = append(l, m)
	}
	return
}

type craft struct {
	l    computer
	tab  int
	t    int
	work int // ticks that are left of making m
	m    *making
	got  int // ticks since it was finished
}

func newCraft(g *Game) Screen {
	return &craft{l: computer{top: map[string]int{}, sel: map[string]string{}}, got: 999}
}

// Over leaves the workshop visible.
func (q *craft) Over() {}

// can tells whether everything for it is there.
func (w *World) can(m *making) bool {
	if w.rank(Crafting) < m.Rank {
		return false
	}
	for _, b := range m.Need {
		if w.count(b.ID) < b.N {
			return false
		}
	}
	return true
}

// Run shows what he can make; making happens on the bench at the right.
func (q *craft) Run(g *Game, on bool) {
	w, u, c := g.W, &g.ui, g.C
	q.t++
	q.got++
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(q.t*16, 90))
	const x, y, wd, ht = 20, 20, 600, 320
	g.Window(x, y, wd, ht, pick("Workbench", "手工台"), 1)
	u.begin("craft"+num(q.tab), on && q.work == 0)
	names := []string{pick("Materials", "材料"), pick("Small things", "小东西"), pick("Furniture", "家具")}
	u.Tabs(x+14, y+30, wd-28, &q.tab, names...)
	r := w.rank(Crafting)
	rt := pick("Crafting ", "手工 ") + num(r) + pick("", " 级")
	px.Text12.Right(c, x+wd-16, y+33, rt, cDim)
	var l []*making
	for i := range makings {
		if makings[i].Tab == q.tab {
			l = append(l, &makings[i])
		}
	}
	key := "make" + num(q.tab)
	id := func(i int) string { return l[i].ID + num(l[i].N) }
	gx, gy := x+16, y+62
	at, used := q.l.tiles(g, key, gx, gy, 8, 6, 38, 38, len(l), func(i, sx, sy int) (hot, hit bool) {
		m := l[i]
		hot, hit = u.Slot(key+":"+num(i), sx, sy, "", 0, q.l.sel[key] == id(i))
		o := px.Opt{}
		switch {
		case r < m.Rank:
			o.Tint, o.TintA = px.RGB(139, 107, 90), 256
		case !w.can(m):
			o.Tint, o.TintA = px.RGB(246, 231, 200), 120
		}
		g.icon(m.ID, sx+2, sy+2, o)
		if r < m.Rank {
			px.Text10.Outlined(c, sx+3, sy+1, num(m.Rank), px.Grey[7], cEdge)
		} else if m.N > 1 {
			px.Text10.Outlined(c, sx+30-px.Text10.Width(num(m.N)), sy+19, num(m.N), px.Grey[7], cEdge)
		}
		return
	})
	was := q.l.sel[key]
	k := q.l.chosen(g, key, len(l), at, used, id)
	m := l[max(0, k)]

	// the bench
	bx, by, bw := x+344, y+62, 240
	g.meadowBench(bx, by, bw, 104)
	clip := ""
	if q.work > 0 {
		clip = "hammer"
	} else if q.got < 60 {
		clip = "happy"
	}
	g.figure(&w.Wear, bx+66, by+94, 3, [4]int{bx + 2, by + 2, bw - 4, 100}, clip)
	show := m
	if q.work > 0 {
		show = q.m
	}
	lift := 0
	if q.work == 0 && q.got < 40 {
		lift = px.Sin(q.got*128/40) * 16 >> 14
	}
	o := px.Opt{}
	if r < show.Rank {
		o.Tint, o.TintA = px.RGB(43, 26, 32), 230
	} else if q.work > 0 {
		o.Alpha = 90 + (60-q.work)*2
	}
	g.stand(show.ID, bx+168, by+80-lift, 76, 60, 3, o)
	if q.work > 0 && q.work%20 < 4 {
		for i := range 5 {
			c.Rect(bx+128+hash(q.work, i, 3)%60, by+40+hash(q.work, i, 4)%30, 4, 4, px.Gold[4+i%2])
		}
	}
	ty := by + 112
	name := nameOf(show.ID)
	if show.N > 1 {
		name += " ×" + num(show.N)
	}
	g.text(bx, ty, name)
	if n := w.countOf(show.ID); n > 0 {
		px.Text12.Right(c, bx+bw, ty, pick("have ", "已有 ")+num(n), cDim)
	}
	g.line(bx, ty+18, bw)
	for i, b := range show.Need {
		nx, ny := bx+i%2*122, ty+24+i/2*24
		have := w.count(b.ID)
		col := cInk
		if have < b.N {
			col = px.Red[2]
		}
		g.fit(b.ID, nx, ny, 20, 20, 1, px.Opt{})
		g.text(nx+24, ny+4, fitted(px.Text12, nameOf(b.ID), 58))
		px.Text12.Right(c, nx+114, ny+4, num(min(have, 99))+"/"+num(b.N), col)
	}
	switch {
	case q.work > 0:
		g.meter(bx, y+ht-36, bw, 14, 60-q.work, 60, px.Mint[2])
	case r < show.Rank:
		g.para(bx, y+ht-46, bw, pick("Needs crafting level "+num(show.Rank)+". Making things teaches how to make things.", "要手工 "+num(show.Rank)+" 级。多做东西，自然就会了。"), px.Crab[1])
	default:
		if u.Button("make", bx, y+ht-40, bw, 26, pick("Make it", "动手做")) || used >= 0 && was == id(used) {
			if w.can(m) {
				q.m, q.work = m, 60
			} else {
				g.Sound("no")
			}
		}
	}
	if u.Key(KMenu, x+wd-8-capWidth(g.keyName(KMenu)), y+4) && on {
		g.Pop()
	}
	u.end()
	if q.work > 0 {
		if q.work--; q.work%20 == 14 {
			g.Sound("hammer")
		}
		if q.work == 0 {
			q.finish(g, w)
		}
		return
	}
	if on && g.In.Press(KB) {
		g.Pop()
		g.Sound("back")
	}
}

func (q *craft) finish(g *Game, w *World) {
	m := q.m
	if !w.can(m) {
		return
	}
	for _, b := range m.Need {
		w.take(b.ID, b.N)
	}
	w.deliver(m.ID, m.N, clamp(w.rank(Crafting)/2, 0, 5))
	w.train(Crafting, 2+m.Rank)
	w.gain(2 + m.Rank)
	w.feel(-4, -4, 12)
	w.Count["made"] += m.N
	g.Sound("happy")
	q.got = 0
}

// meadowBench is the background of the workbench: a wall with tools and a wooden top.
func (g *Game) meadowBench(x, y, w, h int) {
	c := g.C
	g.box(x, y, w, h, px.Sea[2])
	off := c.Clip(x+2, y+2, w-4, h-4)
	for i := 0; i < w; i += 28 {
		c.Rect(x+i, y+2, 2, h, px.Sea[1])
	}
	for i, n := range []string{"t_axe", "t_pick", "t_hoe", "t_net"} {
		if px.Has(n) {
			p := px.Get(n).F[0]
			q := *p
			q.AX, q.AY = q.W/2, 0
			c.Draw(&q, x+110+i*34, y+8, px.Opt{Tint: px.RGB(24, 52, 60), TintA: 190})
		}
	}
	c.Rect(x, y+80, w, 24, px.Wood[3])
	c.Rect(x, y+80, w, 4, px.Wood[5])
	c.Rect(x, y+84, w, 2, px.Wood[2])
	c.Glaze(x+36, y+94, 60, 4, 0, 60)
	off()
}
