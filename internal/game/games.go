package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// What all games in the game have in common: the way in and out, the sheet for a pause, the reckoning at the end with the scores of the
// neighbours, and the time that goes by in the world meanwhile.

type rival struct {
	Who   string // a neighbour, or somebody else by name
	Score int
}

type gameInfo struct {
	ID     string
	Name   Tx
	Unit   func(n int) string
	Medals [3]int // bronze, silver, gold
	Rivals []rival
	Help   []Tx
	New    func(g *Game) Screen
	Mouth  bool   // one goes in through a hole in the rock and not through a screen
	At     string // what one plays on, if it is not one of the machines with a screen
	Glass  [4]int // the part of it that becomes the game: x and y from its foot; width and height on the canvas
}

var games []*gameInfo

func setGames() {
	games = []*gameInfo{
		{ID: "miner", Name: T("Silicon Miner", "硅矿深处"), Unit: func(n int) string { return pick("level ", "第 ") + num(n) + pick("", " 层") }, Medals: [3]int{5, 12, 20}, Mouth: true,
			Rivals: []rival{{"mole", 40}, {"bolt", 24}, {"pagu", 13}, {"otto", 8}, {"kernel", 4}, {"pip", 1}},
			Help: []Tx{T("{o}Walk against the rock{} and he digs. Up and down work, too.", "{o}朝石头走{}就会挖，上下也一样。"), T("{o}The lamp{} burns oil. When it is dark down there, go home.", "{o}矿灯{}要烧油。灯暗了，就该回家了。"),
				T("{o}E{} uses what he holds: ladder, rope, bomb, oil, food. {o}Q{} and {o}R{} choose.", "{o}E{} 用手里的东西：梯子、绳子、炸弹、灯油、吃的。{o}Q{}、{o}R{} 切换。"), T("{o}The pack{} is emptied in the hall. Whoever faints loses half of it.", "{o}背包{}到大厅才会清空。晕倒会丢一半。"),
				T("What glitters in the dark is meant for him.", "黑暗里会闪的，都是留给他的。")},
			New: newMiner},
		{ID: "runner", Name: T("Crab Runner", "螃蟹快跑"), Unit: func(n int) string { return num(n) + pick(" m", " 米") }, Medals: [3]int{500, 1500, 3000},
			Rivals: []rival{{"pip", 2600}, {"bolt", 1800}, {"fern", 1100}, {"otto", 700}, {"pagu", 320}, {"moss", 60}},
			Help: []Tx{T("He runs by himself. {o}Space{} jumps, and once more in the air. Let go early and he jumps low.", "他自己会跑。{o}空格{}起跳，在空中还能再跳一次。早点松开就跳得低。"),
				T("{o}Down{} ducks; in the air it brings him down quickly.", "{o}↓{} 蹲下；在空中按，落得快。"),
				T("Bugs can be jumped on. The more without touching the ground, the more coins.", "虫子可以踩。不落地连着踩，钱币翻倍。"),
				T("After a bump the giant gull is behind him for ten seconds. A second one, and it takes him home.", "撞一次，大海鸥会追他十秒。这时候再撞一次，就被叼回去了。"),
				T("C, L, A, W, D: whoever finds them all runs on gold.", "集齐 C、L、A、W、D，路上会全是金子。")},
			New: newRunner},
		{ID: "bugs", Name: T("Bug Hunt", "捉虫行动"), Unit: func(n int) string { return num(n) + pick(" points", " 分") }, Medals: [3]int{800, 3000, 9000},
			Rivals: []rival{{"fern", 8200}, {"bolt", 5100}, {"kernel", 2800}, {"hoot", 1500}, {"pagu", 600}, {"lumi", 30}},
			Help: []Tx{T("The kernel stands in the middle. Bugs crawl out of the screens and want to eat it. Do not let them.", "内核在正中间。虫子会从显示器里爬出来啃它，别让它们得逞。"),
				T("{o}E{} or a click slaps, the arrows or the pointer lead him. {o}X{} or the right button swings the net all round; it needs a moment afterwards.", "{o}E{} 或点左键拍，方向键或鼠标带着他走。{o}X{} 或点右键抡一圈网，之后要歇一会儿。"),
				T("After every wave he takes a card. Every fifth wave brings somebody large.", "每守住一波，挑一张卡。每五波会来一只大的。"),
				T("Every kind has its own habits. The collection tells what he has found out.", "每种虫都有自己的脾气，弄清楚的都写在标本册里。")},
			New: newHunt},
		{ID: "circuit", Name: T("Circuit Clinic", "电路谜题"), Unit: func(n int) string { return num(n) + pick(" repaired", " 件") }, Medals: [3]int{12, 30, 60},
			Rivals: []rival{{"bolt", 52}, {"hoot", 37}, {"lumi", 24}, {"pip", 13}, {"moss", 3}},
			Help: []Tx{T("The neighbours bring what is broken. Turn the pieces until every lamp has its current, and it works again.", "街坊们会送坏掉的东西来。转动板子上的零件，让每盏灯都通上电，东西就修好了。"),
				T("{o}E{} or a click turns to the right, {o}Q{} or the right button to the left. {o}Z{} takes a step back, {o}F{} points at a piece that is wrong.", "{o}E{} 或左键往右转，{o}Q{} 或右键往左转。{o}Z{} 退一步，{o}F{} 指出一块放错的。"),
				T("The fewer pieces he touches, the more stars. With a hint it is two at most.", "动过的零件越少，星星越多。用了提示，最多两颗星。"),
				T("New parts introduce themselves.", "没见过的零件，头一次出场会自我介绍。")},
			New: newWiring},
		{ID: "tank", Name: T("Particle Tank", "粒子沙盒"), Unit: func(n int) string { return num(n) + pick(" found out", " 件") }, Medals: [3]int{15, 40, 70},
			Rivals: []rival{{"bolt", 55}, {"hoot", 47}, {"fern", 28}, {"null", 12}, {"kernel", 9}},
			Help: []Tx{T("Take something from the shelf and pour it into the tank. What happens then is up to it.", "从架子上拿点什么，倒进缸里。接下来的事由它们自己决定。"),
				T("{o}E{} or the left button pours, {o}X{} or the right one takes away. {o}Q{} and {o}R{} choose, {o}F{} or the wheel changes the size.", "{o}E{} 或左键倒，{o}X{} 或右键擦掉。{o}Q{}、{o}R{} 换材料，{o}F{} 或滚轮换粗细。"),
				T("Two things that meet may become a third. The notebook remembers it.", "两样东西碰到一起，可能变成第三样。发现了什么，都会记进笔记。"),
				T("The experiments want something. The less he uses, the more stars.", "实验有要求。用得越省，星星越多。"),
				T("{o}M{}: he jumps in himself.", "{o}M{}：他自己跳进去。")},
			New: newTanking},
		{ID: "darts", Name: T("Darts", "飞镖"), Unit: func(n int) string { return num(n) + pick(" with three", " 分") }, Medals: [3]int{60, 100, 140}, At: "darts", Glass: dartGlass,
			Rivals: []rival{{"hoot", 140}, {"bolt", 121}, {"kernel", 85}, {"otto", 60}, {"pip", 45}, {"moss", 26}, {"null", 0}},
			Help: []Tx{T("Both begin with the same number. Whoever comes to exactly 0 first has won.", "两边从同一个数开始往下减，谁先正好减到 0，谁赢。"),
				T("{o}Hold{} E or the left button: the ring grows small and large again. {o}Let go{} when it is small.", "{o}按住{} E 或左键，圆圈会一缩一放。圈最小的时候{o}松手{}。"),
				T("{o}C{} or the right button holds his breath. The claw sways less, for a while.", "{o}C{} 或右键屏住呼吸，钳子会稳一阵子。"),
				T("The outer ring counts twice, the inner one three times, the middle 50.", "外圈算双倍，里面那圈算三倍，正中间 50 分。"),
				T("Everybody throws in a way of their own. So does he.", "每个对手都有自己的扔法。他也一样。")},
			New: newDarting},
		{ID: "claw", Name: T("Claw Machine", "抓娃娃机"), Unit: func(n int) string { return num(n) + pick(" kinds", " 种") }, Medals: [3]int{5, 12, 20}, At: "claw", Glass: clawGlass,
			Rivals: []rival{{"pip", 19}, {"null", 14}, {"moss", 6}, {"bolt", 3}},
			Help: []Tx{T("Five coins a try. {o}Left{} and {o}right{} or the pointer move the claw, {o}E{} or a click lets it down.", "五枚钱币抓一次。{o}←{}、{o}→{} 或鼠标挪爪子，{o}E{} 或点一下放下去。"),
				T("It hangs on a rope and swings. Whoever waits until it is calm aims better.", "爪子挂在绳子上，会晃。等它不晃了再放，准得多。"),
				T("{o}E{} again closes it on the way down.", "下降的时候再按一次 {o}E{}，它会提前合上。"),
				T("The nearer to the middle, the better it holds. Heavy ones slip more easily.", "抓得越靠中间越牢。重的更容易滑。"),
				T("What he wins he may put anywhere at home. And hug it.", "抓到的玩偶可以摆在家里，也可以抱。")},
			New: newClawing},
		{ID: "stall", Name: T("Night Stall", "夜宵摊"), Unit: func(n int) string { return num(n) + pick(" coins", " 币") }, Medals: [3]int{300, 900, 2000}, At: "stall", Glass: stallGlass,
			Rivals: []rival{{"pagu", 1800}, {"otto", 1100}, {"mole", 640}, {"moss", 210}, {"kernel", 9}},
			Help: []Tx{T("Before the fires are lit he writes the board. What the bag has is his own, the rest Pagu brings.", "先排好今晚的菜牌。包里有料的用自己的，缺的由帕古送来。"),
				T("Guests do not name a dish, they show what they feel like. {o}1–6{} or a click on a slip puts a dish on the fire.", "客人不报菜名，只说想吃什么样的。{o}1–6{} 或点菜牌，菜就下锅。"),
				T("{o}E{} or a click takes it off: when the gauge is golden it is just right. Then to the guest while it is hot.", "{o}E{} 或点锅起锅，指针走到金色时恰到好处。趁热端给客人。"),
				T("Every word that fits counts. What somebody does not like is written in the book about the guests.", "对上的口味越多越好。谁不吃什么，客人册里都会记下来。"),
				T("Good evenings get about, and then others come, too.", "口碑传开了，会有不一样的客人来。")},
			New: newStalling},
		{ID: "easel", Name: T("At the Easel", "画画"), Unit: func(n int) string { return num(n) + pick(" pictures", " 幅") }, Medals: [3]int{3, 10, 25}, At: "paint",
			Help: []Tx{T("{o}E{} or the left button paints, {o}X{} or the right one takes the paint off again. {o}Z{} takes a step back.", "{o}E{} 或左键画，{o}X{} 或右键擦掉。画错了按 {o}Z{} 退一步。"),
				T("{o}Q{} and {o}R{} change the colour, {o}F{} takes one out of the picture. {o}1–9{} are the tools.", "{o}Q{}、{o}R{} 换颜色，{o}F{} 从画上取色，{o}1–9{} 换工具。"),
				T("{o}Tab{} leads to the tin and back. With the mouse one simply clicks.", "{o}Tab{} 跳到颜料盒，再按跳回来。用鼠标就直接点。"),
				T("In the colouring book every number has its paint. Whoever knows better takes another one.", "填色本里，一个数字配一种颜色。有自己的主意，换别的也行。"),
				T("Neighbours order pictures. Their wishes stand beside the tin and tick themselves off.", "街坊会来约画。要求写在颜料盒下面，画到了会自己打勾。")},
			New: newEaseling},
	}
}

func gameByID(id string) *gameInfo {
	for _, i := range games {
		if i.ID == id {
			return i
		}
	}
	return nil
}

func gameName(id string) string {
	if i := gameByID(id); i != nil {
		return i.Name.String()
	}
	return id
}

// ---- in and out

// dive leads into a game and out of it: the picture of the game begins small, on the glass of the machine or in the mouth of the mine,
// and grows until it is everything.
type dive struct {
	t, n  int
	old   []uint32
	now   []uint32
	glass [4]int
	back  bool
	crt   bool
}

// playGame opens a game.
func (w *World) playGame(id string) {
	g, i := w.g, gameByID(id)
	if i == nil || i.New == nil || g.wipe != nil || g.dive != nil || g.tilt != nil {
		return
	}
	w.day("play:" + id)
	d := &dive{n: 72, crt: !i.Mouth && i.At == "", old: make([]uint32, W*H), now: make([]uint32, W*H)}
	if !g.Blind {
		w.paint(g.C)
		copy(d.old, g.C.P)
		d.glass = g.mouthOf(i)
	}
	s := i.New(g)
	g.Push(s)
	if m, ok := s.(machine); ok {
		g.front(i, m)
	}
	g.dive = d
	g.Sound("tunnel")
}

func (g *Game) mouthOf(i *gameInfo) [4]int {
	if i.At != "" {
		return g.glassOf(i.At, i.Glass)
	} else if !i.Mouth {
		return g.cabinet()
	}
	for _, t := range g.W.land.Things {
		if t.Use == "door" && t.Arg == "mine" {
			return [4]int{g.view.SX(t.X-12) * 2, g.view.SY(t.Y-29) * 2, 48, 56}
		}
	}
	return [4]int{W/2 - 24, H/2 - 28, 48, 56}
}

// quitGame goes back to where he was.
func (g *Game) quitGame(i *gameInfo) {
	d := &dive{n: 64, crt: !i.Mouth && i.At == "", back: true, old: make([]uint32, W*H), now: make([]uint32, W*H)}
	copy(d.old, g.C.P)
	for len(g.stack) > 1 { // the game, and whatever lies on it
		if _, ok := g.Top().(*play); ok {
			break
		}
		g.Pop()
	}
	if g.W != nil && !g.Blind {
		g.W.aim()
		d.glass = g.mouthOf(i)
	}
	g.dive = d
	g.Sound("tunnel")
}

func (g *Game) drawDive() {
	d := g.dive
	if d.t++; d.t >= d.n {
		g.dive = nil
		return
	}
	if g.Blind {
		return
	}
	copy(d.now, g.C.P)
	k := smooth(d.t * 256 / d.n)
	if d.back {
		into(d.now, d.old, g.C.P, d.glass, k, d.crt)
	} else {
		into(d.old, d.now, g.C.P, d.glass, 256-k, d.crt)
	}
}

// meanwhile: the world goes on while he plays, in his own time half as fast.
func (w *World) meanwhile() {
	if w.Clock.Own && w.g.T&1 == 0 {
		return
	}
	was := w.Clock.Civ
	if n := w.Clock.tick(w.g.In.Now, 1); n > 0 {
		w.pass(n, int(w.Clock.Civ-was))
	}
}

// ---- a sheet with a few choices over a game

type option struct {
	id, icon string // icon: a thing or a sprite
	text     string
	note     string
	tip      string // written below as long as this one is chosen
	off      bool
	do       func()
}

type sheet struct {
	title string
	lines []string
	opts  []option
	t     int
	wide  int
	key   string
	at    string // what is chosen at the beginning
	esc   func()
}

// Over leaves the game visible.
func (q *sheet) Over() {}

func (g *Game) sheet(key, title string, lines []string, opts ...option) *sheet {
	q := &sheet{key: key, title: title, lines: lines, opts: opts, wide: 300}
	g.Push(q)
	g.Sound("tab")
	return q
}

// Run waits for a choice.
func (q *sheet) Run(g *Game, on bool) {
	q.t++
	c, u := g.C, &g.ui
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(q.t*20, 120))
	var l []string
	for _, s := range q.lines {
		l = append(l, px.Text12.Wrap(s, q.wide-40)...)
		l = append(l, "")
	}
	if len(l) > 0 {
		l = l[:len(l)-1]
	}
	ht := 40 + len(q.opts)*30
	for _, s := range l {
		if ht += 17; s == "" {
			ht -= 10
		}
	}
	if len(l) > 0 {
		ht += 8
	}
	tips := false
	for _, o := range q.opts {
		tips = tips || o.tip != ""
	}
	if tips {
		ht += 36
	}
	x, y := (W-q.wide)/2, (H-ht)/2&^1
	g.Window(x, y, q.wide, ht, q.title, 2)
	u.begin("sheet:"+q.key, on)
	ty := y + 32
	for _, s := range l {
		if s == "" {
			ty += 7
			continue
		}
		g.text(x+20, ty, s)
		ty += 17
	}
	if len(l) > 0 {
		ty += 8
	}
	for i, o := range q.opts {
		if q.t == 1 && (i == 0 || o.id == q.at) {
			u.Focus(o.id)
		}
		by := ty + i*30
		if o.off {
			g.box(x+16, by, q.wide-32, 24, px.Wood[7])
			px.Text12.Text(c, x+48, by+5, o.text, cDim, -1)
			if o.tip != "" { // it can be read even so
				u.Area(o.id, x+16, by, q.wide-32, 24)
			}
		} else if u.Button(o.id, x+16, by, q.wide-32, 24, "") {
			g.Pop()
			if o.do != nil {
				o.do()
			}
			return
		} else {
			ink := cInk
			if u.focus["sheet:"+q.key] == o.id {
				ink = px.Grey[7]
			}
			px.Text12.Text(c, x+48, by+5, o.text, ink, -1)
		}
		if px.Has(o.icon) {
			p := *px.Get(o.icon).F[0]
			p.AX, p.AY = p.W/2, p.H/2
			c.Draw(&p, x+32, by+12, px.Opt{})
		} else if o.icon != "" {
			g.fit(o.icon, x+22, by+2, 20, 20, 1, px.Opt{})
		}
		if o.tip != "" && u.focus["sheet:"+q.key] == o.id {
			g.para(x+20, y+ht-38, q.wide-40, o.tip, cDim)
		}
		if o.note != "" {
			col := cDim
			if !o.off && u.focus["sheet:"+q.key] == o.id {
				col = px.Wood[8]
			}
			px.Text10.Right(c, x+q.wide-26, by+6, o.note, col)
		}
	}
	u.end()
	if on && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
		if q.esc != nil {
			q.esc()
		}
	}
}

func (i *gameInfo) help() (l []string) {
	for _, t := range i.Help {
		l = append(l, t.String())
	}
	return
}

// tokens: the arcade pays with money of its own, at most forty a day.
func (w *World) tokens(n int) []Stack {
	if n = min(n, 40-w.Daily["tickets"]); n <= 0 {
		return nil
	}
	w.Daily["tickets"] += n
	w.add("ticket", n, 0)
	return []Stack{{"ticket", n, 0}}
}

// ---- the reckoning

type verdict struct {
	i      *gameInfo
	score  int
	was    int // the best before
	t      int
	coins  int
	things []Stack
	word   string
	beaten []string
	rows   []rival
	again  func()
	menu   func() // back to the front of the machine
	at     int
}

// reckon notes a score, pays, tells who was beaten and shows the card. word: a sentence below it.
func (w *World) reckon(i *gameInfo, score, coins int, things []Stack, word string, again func()) *verdict {
	g := w.g
	v := &verdict{i: i, score: score, was: w.Best[i.ID], coins: coins, things: things, word: word, again: again}
	if i.ID == "miner" { // it is written down on the way
		v.was = w.Daily["miner:was"]
	}
	w.Best[i.ID] = max(w.Best[i.ID], score)
	if coins > 0 {
		w.earn(coins)
	}
	for _, r := range i.Rivals {
		if score >= r.Score && w.Flags["beat:"+i.ID+":"+r.Who] == 0 {
			w.Flags["beat:"+i.ID+":"+r.Who] = 1
			w.Flags["lost:"+r.Who] = w.Clock.Day() + 1
			v.beaten = append(v.beaten, r.Who)
		}
	}
	for k, n := range i.Medals {
		if score >= n && w.Flags["medal:"+i.ID] <= k {
			w.Flags["medal:"+i.ID] = k + 1
			prize := [3]int{40, 120, 300}[k]
			w.earn(prize)
			v.coins += prize
			w.gain(10 + 10*k)
			if k == 2 {
				w.add("medal", 1, 0)
				w.find("medal", 0)
				v.things = append(v.things, Stack{"medal", 1, 0})
			}
		}
	}
	w.feel(-10, -15, 60)
	own := false
	for _, r := range i.Rivals {
		if !own && max(v.was, score) >= r.Score {
			own, v.at = true, len(v.rows)
			v.rows = append(v.rows, rival{"", max(v.was, score)})
		}
		v.rows = append(v.rows, r)
	}
	if !own {
		v.at = len(v.rows)
		v.rows = append(v.rows, rival{"", max(v.was, score)})
	}
	g.Push(v)
	return v
}

// Over leaves the game visible.
func (v *verdict) Over() {}

func rivalName(who string) string {
	if d := folkByID(who); d != nil {
		return d.Name.String()
	}
	if t := map[string]Tx{"mole": T("The mole", "鼹鼠"), "nobody": T("Nobody", "没有人")}[who]; t.En != "" {
		return t.String()
	}
	return who
}

// Run shows how it went, one thing after the other.
func (v *verdict) Run(g *Game, on bool) {
	w := g.W
	v.t++
	c, u := g.C, &g.ui
	c.Glaze(0, 0, W, H, px.RGB(18, 12, 34), min(v.t*14, 140))
	const wd = 440
	ht := max(252+max(0, len(v.rows)-6)*18, 246+16*len(px.Text12.Wrap(v.word, 196)))
	x, y := (W-wd)/2, (H-ht)/2&^1-max(0, 12-v.t)*max(0, 12-v.t)/2&^1
	g.Window(x, y, wd, ht, v.i.Name.String(), 2)
	// how far
	shown := v.score * min(v.t, 50) / 50
	if v.t < 50 && v.t%5 == 0 && shown > 0 {
		g.Snd.Play("tick", 50, 0)
	}
	g.dim(x+24, y+34, pick("This time", "这一次"))
	px.Text12.Big(c, x+24, y+50, v.i.Unit(shown), cInk)
	if v.t > 56 && v.score > v.was {
		if v.t == 57 {
			g.Sound("levelup")
		}
		g.chip(x+24, y+84, pick("a new record", "新纪录"), px.Crab[3], px.Grey[7])
	} else if v.t > 56 {
		g.dim(x+24, y+84, pick("Best so far: ", "最好成绩：")+v.i.Unit(max(v.was, v.score)))
	}
	// medals
	for k := range 3 {
		mx, my := x+36+k*62, y+124
		got := max(v.was, v.score) >= v.i.Medals[k]
		o := px.Opt{Map: medalMaps[k]}
		if !got || v.t < 66+k*10 {
			o = px.Opt{Map: shadowMap}
		} else if v.t == 66+k*10 && v.was < v.i.Medals[k] {
			g.Sound("star")
		}
		g.iconAt("medal", mx, my, 2, o)
		px.Text10.Center(c, mx-31, my+18, 62, v.i.Unit(v.i.Medals[k]), cDim)
	}
	// what he got
	gx := x + 24
	if v.coins > 0 && v.t > 90 {
		g.iconAt("coin", gx+8, y+176, 2, px.Opt{})
		s := "+" + num(v.coins*min(v.t-90, 30)/30)
		px.Text12.Text(c, gx+22, y+169, s, cInk, -1)
		gx += 34 + px.Text12.Width(s)
	}
	for k, q := range v.things {
		if v.t > 96+k*6 && gx < x+212 {
			g.fit(q.ID, gx, y+166, 20, 20, 1, px.Opt{})
			s := "×" + num(q.N)
			px.Text10.Text(c, gx+21, y+172, s, cDim, -1)
			gx += 28 + px.Text10.Width(s)
		}
	}
	if v.word != "" {
		g.para(x+24, y+192, 196, v.word, cDim)
	}
	// who else
	lx := x + 236
	g.dim(lx, y+34, pick("Who got how far", "大家的成绩"))
	for k, r := range v.rows {
		ry := y + 54 + k*20
		who, col := rivalName(r.Who), cInk
		if k == v.at {
			who = pick("Clawd", "小克")
			c.Rect(lx-6, ry-3, 192, 20, px.Wood[6])
			c.Rect(lx-6, ry-3, 4, 20, px.Orange[3])
		}
		if r.Who == "" && r.Score == 0 {
			px.Text12.Text(c, lx+24, ry, who, cDim, -1)
			continue
		}
		px.Text10.Right(c, lx+14, ry+2, num(k+1), cDim)
		px.Text12.Text(c, lx+24, ry, who, col, -1)
		px.Text12.Right(c, lx+180, ry, v.i.Unit(r.Score), col)
	}
	if len(v.beaten) > 0 && v.t > 70 {
		s := ""
		for k, b := range v.beaten {
			if k > 0 {
				s += pick(", ", "、")
			}
			s += rivalName(b)
		}
		g.para(lx, y+58+len(v.rows)*20, 188, pick("Now ahead of ", "超过了")+s+pick(".", "。"), cDim)
	}
	u.begin("verdict", on && v.t > 30)
	if v.t == 1 {
		u.Focus("again")
	}
	menu := v.menu != nil && u.Button("menu", x+wd-314, y+ht-36, 92, 24, pick("Menu", "菜单"))
	again := v.again != nil && u.Button("again", x+wd-214, y+ht-36, 98, 24, pick("Once more", "再来一次"))
	out := u.Button("out", x+wd-108, y+ht-36, 92, 24, pick("Enough", "回去"))
	u.end()
	if on && v.t > 30 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		out = true
	}
	switch {
	case menu:
		g.Pop()
		v.menu()
	case again:
		g.Pop()
		v.again()
	case out:
		g.Pop()
		w.g.quitGame(v.i)
	}
}

var medalMaps [3]*px.Map
var shadowMap *px.Map

func init() {
	medalMaps[0] = px.Swap(px.Gold, px.Orange[:5])
	medalMaps[1] = px.Swap(px.Gold, px.Grey[1:])
	shadowMap = new(px.Map)
	for i := range shadowMap {
		if i > 0 {
			shadowMap[i] = px.Wood[6]
		}
	}
}
