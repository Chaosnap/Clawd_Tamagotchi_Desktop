package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Who comes to the night stall, what they say, the board that is written before the fires are lit, and the book about the guests.

// dinerDef is somebody who may come.
type dinerDef struct {
	ID     string
	Name   Tx // the neighbours have theirs already
	Note   Tx // for the book
	Sprite string
	Flap   int // the second picture: ticks for each, 0: only when something was not good, -1: while walking, -2: now and then
	Up     int // hovers so high
	Want   int
	Hate   int
	Always int // this has to be in it
	N      int // so many wishes at once
	Pat    int // patience, percent
	Pay    int // percent
	Eat    int // how long it takes, percent
	Odds   int
	Fame   int  // comes when the stall is that well known
	Again  bool // more than once in an evening
	Habit  string
}

var dinerDefs = []dinerDef{
	{ID: "moss", Sprite: "k_moss", Want: fvSoup | fvVeg | fvMild | fvHot, Hate: fvSpicy, N: 2, Pat: 190, Pay: 150, Eat: 170, Odds: 3, Habit: "slow",
		Note: T("Walks slowly, eats slowly, never asks how long it takes. Pays well for the quiet.", "走得慢，吃得慢，从不催。为了这份清静，钱给得很大方。")},
	{ID: "pagu", Sprite: "k_pagu", Want: fvSea | fvRich | fvBig | fvDrink, N: 2, Pat: 110, Pay: 115, Eat: 100, Odds: 3, Habit: "trader",
		Note: T("Brings the goods. If it was good, tomorrow's goods cost less.", "备菜都是他送的货。吃高兴了，第二天的货会便宜些。")},
	{ID: "pip", Sprite: "k_pip", Want: fvCrisp | fvSweet | fvMild | fvBig, Hate: fvSpicy, N: 1, Pat: 62, Pay: 85, Eat: 60, Odds: 3, Habit: "news",
		Note: T("Cannot wait. But when it was good, the whole square hears of it at once.", "一刻也等不了。不过吃高兴了，整个广场马上都会知道。")},
	{ID: "otto", Sprite: "k_otto", Want: fvSea | fvCool | fvCrisp | fvRich, Hate: fvVeg, N: 2, Pat: 130, Pay: 100, Eat: 90, Odds: 3, Habit: "laugh",
		Note: T("Laughs so loudly that everybody else waits more gladly.", "笑声很大。旁边的人听了，都愿意多等一会儿。")},
	{ID: "hoot", Sprite: "k_hoot", Flap: -2, Want: fvVeg | fvRich | fvHot | fvDrink | fvSoup, Hate: fvSweet, N: 2, Pat: 120, Pay: 130, Eat: 110, Odds: 3, Habit: "wise",
		Note: T("Knows what the others like, and tells it over a good plate.", "知道别的客人爱吃什么。吃得满意就会告诉你。")},
	{ID: "bolt", Sprite: "k_bolt", Want: fvAll, N: 1, Pat: 140, Pay: 60, Eat: 70, Odds: 2, Habit: "any",
		Note: T("Takes everything, even what has burnt. Calls it recycling.", "什么都收，烧糊的也收。管这叫回收利用。")},
	{ID: "fern", Sprite: "k_fern", Flap: -2, Want: fvSweet | fvSoup | fvMild | fvHot, Hate: fvSpicy, N: 2, Pat: 110, Pay: 100, Eat: 100, Odds: 3, Habit: "rain",
		Note: T("Twice as patient when it rains.", "下雨天，耐心翻倍。")},
	{ID: "kernel", Sprite: "k_kernel_sit", Want: fvSea | fvRich | fvHot | fvCool, Always: fvSea, Hate: fvSweet, N: 2, Pat: 100, Pay: 45, Eat: 80, Odds: 3, Habit: "steal",
		Note: T("Takes the fish from the plate next door. Pays with a look, mostly.", "会顺走邻座的鱼。付钱？看你一眼，就算付过大半了。")},
	{ID: "lumi", Sprite: "k_lumi", Flap: 5, Up: 7, Want: fvSweet | fvDrink | fvHot | fvMild, Hate: fvSpicy, N: 2, Pat: 100, Pay: 100, Eat: 90, Odds: 3, Habit: "light",
		Note: T("After a good plate the lanterns shine more softly, and nobody is in a hurry.", "吃得开心，灯笼的光都会变柔，大家也就不着急了。")},
	{ID: "null", Sprite: "k_null", Flap: 30, Up: 3, Want: fvAll, N: 1, Pat: 150, Pay: 140, Eat: 90, Odds: 2, Habit: "riddle",
		Note: T("Never knows the name of the dish, only what people say about it.", "从来想不起菜名，只记得别人是怎么形容它的。")},
	{ID: "bug", Name: T("A small bug", "小虫子"), Sprite: "a_bug", Flap: -1, Want: fvSweet | fvCrisp | fvBig, N: 1, Pat: 95, Pay: 85, Eat: 70, Odds: 3, Again: true,
		Note: T("Not a bug in the stall. A guest.", "不是摊子的 bug，是客人。")},
	{ID: "bat", Name: T("A bat", "蝙蝠"), Sprite: "a_bat", Flap: 6, Up: 13, Want: fvDrink | fvSweet | fvCool, N: 1, Pat: 75, Pay: 100, Eat: 60, Odds: 2, Again: true,
		Note: T("Found the stall by the sound of the pan. Thirsty most of the time.", "听着锅铲声找过来的，多半是渴了。")},
	{ID: "fishy", Name: T("A fish", "一条鱼"), Sprite: "a_fishy", Flap: 14, Up: 4, Want: fvVeg | fvSoup | fvCool, Hate: fvSea, N: 1, Pat: 100, Pay: 110, Eat: 90, Odds: 2, Again: true,
		Note: T("Nothing from the water, please. That would be family.", "水里的一概不要，那都是亲戚。")},
	{ID: "crate", Name: T("A parcel", "包裹"), Sprite: "a_crate", Want: fvBig | fvRich | fvHot, N: 2, Pat: 120, Pay: 105, Eat: 120, Odds: 2, Again: true,
		Note: T("Was empty all its life. Would like to change that.", "一直是空的，很想改变一下现状。")},
	{ID: "duck", Name: T("A rubber duck", "小黄鸭"), Sprite: "v_duck", Want: fvDrink | fvSoup, N: 1, Pat: 160, Pay: 130, Eat: 100, Odds: 2, Again: true, Habit: "mute",
		Note: T("Never says what it would like. It listens until one finds out by oneself.", "从不说想吃什么，只是听着，等你自己想明白。")},
	{ID: "esc", Name: T("The Esc key", "Esc 键"), Sprite: "l_esc", Flap: -1, Want: fvAll, N: 1, Pat: 58, Pay: 190, Eat: 40, Odds: 2, Fame: 1, Again: true, Habit: "number",
		Note: T("Says a number, pays double, is gone.", "只报号码，付双倍，转身就走。")},
	{ID: "heisen", Name: T("A Heisenbug", "海森堡虫"), Sprite: "a_heisen", Flap: 9, Up: 2, Want: fvAll &^ fvBig, N: 1, Pat: 130, Pay: 170, Eat: 80, Odds: 2, Fame: 1, Habit: "shy",
		Note: T("Changes its mind while somebody stands before it with empty claws.", "空着手站在它面前，它想吃的东西就会变。")},
	{ID: "cactus", Name: T("A traveller", "赶路的仙人掌"), Sprite: "a_cactus", Want: fvDrink | fvCool | fvSoup, N: 1, Pat: 160, Pay: 110, Eat: 120, Odds: 2, Fame: 1, Habit: "recipe",
		Note: T("Comes from far away. For a good plate there is a recipe from home.", "从很远的地方来。招待得好，会教一道家乡菜。")},
	{ID: "mole", Name: T("The mole", "鼹鼠"), Sprite: "a_mole", Want: fvSpicy | fvBig | fvHot | fvRich, N: 2, Pat: 130, Pay: 75, Eat: 90, Odds: 2, Fame: 1, Habit: "ore",
		Note: T("Adds what is in the pocket. Ore, usually.", "兜里有什么就添什么，一般是矿石。")},
	{ID: "stone", Name: T("A stone", "一块石头"), Sprite: "l_stone", Flap: -2, Want: 0, N: 0, Pat: 110, Pay: 100, Eat: 160, Odds: 1, Fame: 2, Habit: "sits",
		Note: T("Orders nothing. It likes to sit here. If somebody brought it a drink anyway…", "什么也不点，就是喜欢坐在这儿。要是还是给它倒了一杯……")},
	{ID: "critic", Name: T("The critic", "评论家"), Sprite: "l_critic", Flap: -2, Want: fvAll, N: 3, Pat: 115, Pay: 280, Eat: 150, Odds: 2, Fame: 3, Habit: "critic",
		Note: T("Everything has to fit. If it does, one reads about it in the whole land.", "每一样都得对上。全对上了，全岛都会读到。")},
}

func (d *dinerDef) name() Tx {
	if f := folkByID(d.ID); f != nil {
		return f.Name
	}
	return d.Name
}

// savourWords writes out what is in m.
func savourWords(m int) string {
	var l []string
	for i := range flavours {
		if m>>i&1 != 0 {
			l = append(l, flavours[i].Name.String())
		}
	}
	return strings.Join(l, pick(", ", "、"))
}

// what they say: who|when|English|Chinese. *: anybody.
var stallWords = map[string][]Tx{}

const stallText = `
moss|hi|Good evening. There is no hurry.|晚上好，不着急。
moss|love|I shall think of it all the long way home.|回家的路很长，正好慢慢回味。
moss|late|I have all evening. Has the evening?|我有一整晚。夜有没有，就不知道了。
moss|no|Hm. Perhaps I came too early.|嗯……也许是我来早了。
pagu|hi|Good location. What is the rent?|地段不错，租金多少？
pagu|love|This I could sell. At a price.|这个我能卖，能卖贵。
pagu|no|I own shells that taste better.|我的壳都比这好吃。
pagu|late|Time is money. Mine, mostly.|时间就是钱，主要是我的钱。
pip|hi|Quick quick quick!|快快快快快！
pip|love|I'll tell everybody! Everybody!|我要告诉所有人！所有人！
pip|late|Now? And now?|好了吗？现在呢？
pip|no|Pfff!|呸呸呸！
otto|hi|Ha! Smells like a good day.|哈！闻着就是好日子。
otto|love|Hahaha! Splendid!|哈哈哈哈！太好吃了！
otto|no|Ha… ha. No.|哈……哈。不行。
otto|late|My belly laughs, too. No, it growls.|肚子也在笑。不对，在叫。
hoot|hi|I have read about this stall.|我在书上读到过这个摊子。
hoot|love|Somebody should write this down.|这道菜应该记下来。
hoot|no|Page one: never again.|第一页：不要再点。
hoot|late|That was a whole chapter.|等的工夫，看完了一章。
bolt|hi|Crumbs detected.|检测到碎屑。
bolt|yes|Plate clean. Counter clean.|盘子干净。台面干净。
bolt|late|Battery: 20 %.|电量：百分之二十。
fern|hi|Any flies? Only asking.|有苍蝇吗？随便问问。
fern|love|Ribbit. That means wonderful.|呱。意思是太好吃了。
fern|no|My tongue went back by itself.|舌头自己缩回来了。
fern|late|It is getting dry here.|这里有点干了。
kernel|hi|…|……
kernel|steal|It was always mine.|这本来就是我的。
kernel|love|Prrr.|呼噜。
kernel|no|(pushes the plate off the counter)|（把盘子推下了台子）
kernel|late|(looks at the fish, then at you)|（看看鱼，再看看你）
lumi|hi|Lanterns! Oh. And food.|灯笼！哦，还有吃的。
lumi|love|It shines inside!|里面在发光！
lumi|no|It is dark in there.|里面黑黑的。
lumi|late|One more round about the lamp.|那我再绕灯笼飞一圈。
null|love|So that was its name.|原来它叫这个名字。
null|no|Not this one. But also sad.|不是这个。不过也挺伤感的。
null|late|I have waited since 1987.|我从 1987 年就在等了。
bug|hi|I am a feature.|我是功能，不是虫。
bug|love|Reproducible. Every time!|可复现。次次好吃！
bug|no|Won't fix.|不予修复。
bat|hi|I heard you.|我听见你了。
bat|love|It echoes!|有回声！
bat|no|No echo.|没有回声。
fishy|hi|Not from the water. Family.|不要水里的，那是亲戚。
fishy|love|Blub!|咕噜！
fishy|no|I knew them.|我认识它。
crate|hi|Unpacking…|正在拆箱……
crate|love|Installed. No errors.|安装完成，没有报错。
crate|no|Dependency missing.|缺少依赖。
duck|love|Quack!|嘎！
esc|love|Next.|下一个。
esc|yes|Enter.|回车。
esc|no|Undo.|撤销。
esc|late|Esc. Esc. Esc.|退出。退出。退出。
heisen|hi|Don't look at me.|别看我。
heisen|love|I was never here.|我没来过。
heisen|no|It was good until you looked.|你没看的时候，还挺好吃的。
cactus|hi|A long way. Something wet?|路很长。有水吗？
cactus|love|I could hug you. Better not.|真想抱抱你。还是算了。
cactus|no|Dry. I know dry.|干的。干的我熟。
mole|hi|Is it evening? I can't tell.|天黑了吗？我看不出来。
mole|love|Here. It was in the way.|给，挖的时候挡路了。
mole|no|I have eaten better stones.|比这好吃的石头我吃过。
stone|yes|(is a little warmer)|（好像暖了一点）
stone|love|(something glitters)|（有什么在闪）
critic|hi|Behave as if I were not here.|你们当我不在就好。
critic|love|It fits. On every side.|严丝合缝，每一边都对。
critic|meh|One corner is missing.|缺了一个角。
critic|no|It fits nowhere.|哪儿都对不上。
critic|late|I am making a note of this.|我记下来了。
*|hi|Good evening!|晚上好！
*|hi|Is this seat free?|这儿有人吗？
*|love|Just like in my dream!|我梦里就是这个味！
*|love|How did you know?|你怎么知道的！
*|yes|Good!|好吃！
*|yes|Just what I wanted.|就想吃这个。
*|ok|Not bad.|不赖。
*|ok|It will do.|还行。
*|meh|Not quite what I meant.|跟我想的不太一样。
*|meh|Interesting.|很有想法。
*|no|No, thank you.|不了，谢谢。
*|no|Hm. No.|嗯……不了。
*|coal|Is that… coal?|这是……炭？
*|coal|It has been a dish once.|它曾经也是一道菜。
*|late|Excuse me…|那个……
*|late|Still waiting…|还在等哦……
*|gone|Sold out? Tomorrow, then.|卖完了？那明天再来。
*|gone|Good night, stall.|晚安，摊子。
`

// words: what somebody says. Those without lines of their own say little.
func (q *diner) words(key string, m *stalling) {
	l := stallWords[q.def.ID+"|"+key]
	if len(l) == 0 {
		if key == "hi" && m.r.P(50) || q.def.Habit == "mute" || q.def.Habit == "sits" {
			return
		}
		if key == "hi" && q.wish != 0 && m.r.P(70) { // what the first stamp means
			for i := range flavours {
				if q.wish>>i&1 != 0 {
					q.say, q.sayT = flavours[i].Say.String(), 130
					return
				}
			}
		}
		l = stallWords["*|"+key]
	}
	if len(l) > 0 {
		q.say, q.sayT = One(m.r, l).String(), 130
	}
}

// appetite: what many feel like this evening, and why.
func (w *World) appetite() (f int, why Tx) {
	a := w.nowAir()
	switch {
	case a.Snow > 40:
		return fvHot | fvSoup, T("It snows.", "下雪了")
	case a.Rain > 60:
		return fvHot | fvSoup, T("It rains.", "下着雨")
	case a.Temp < 8:
		return fvHot | fvBig, T("It is cold.", "天冷")
	case a.Temp > 25:
		return fvCool | fvDrink, T("It is hot.", "天热")
	}
	l := [6]int{fvCrisp, fvSweet, fvSea, fvVeg, fvSpicy, fvRich}
	k := hash(w.Clock.Day(), 5, w.Seed&0xFFFF)
	return l[k%6] | l[(k/7%5+k%6+1)%6], T("Tonight's talk of the square.", "今晚大家都在念叨")
}

// ---- stamps

var stampArt = [12][]string{
	{"..#..#.", ".#..#..", "..#..#.", ".......", "#######", "#######", ".#####."},
	{"...#...", "#..#..#", ".#.#.#.", "..###..", ".#.#.#.", "#..#..#", "...#..."},
	{".####..", "##..##.", "#.##.#.", "##..##.", ".####..", "..#....", "..#...."},
	{"...#...", "..##...", "..###..", ".####..", "######.", "######.", ".####.."},
	{".......", "..###.#", ".#####.", "#.#####", ".#####.", "..###.#", "......."},
	{"....###", "..#####", ".#####.", ".####..", ".###...", "#......", "#......"},
	{".....#.", "....#..", "...#...", "#######", "#######", ".#####.", "..###.."},
	{"....##.", "....#..", ".#####.", ".#...#.", ".#####.", "..###..", "..###.."},
	{".#####.", "##.#.##", "#######", "#.#.#.#", "#######", "##.#.##", ".#####."},
	{".......", "..###..", ".#####.", "#######", "#######", ".......", "#######"},
	{"...#...", "...#...", "..###..", ".#####.", ".#####.", ".#####.", "..###.."},
	{".......", "....##.", "..####.", "######.", "#.####.", "####.#.", "######."},
}

// stamp shows one word about a dish: 18 pixels wide and high.
func (g *Game) stamp(x, y, i int) {
	f := &flavours[i]
	g.C.Rect(x+2, y, 14, 18, f.Col)
	g.C.Rect(x, y+2, 18, 14, f.Col)
	if english {
		pixels(g.C, x+2, y+2, stampArt[i], map[byte]uint8{'#': f.Ink})
		return
	}
	px.Text12.Center(g.C, x, y+2, 19, f.Name.Zh, f.Ink)
}

// stamps shows several in a row; the width is returned.
func (g *Game) stamps(x, y, m int) int {
	was := x
	for i := range flavours {
		if m>>i&1 != 0 {
			g.stamp(x, y, i)
			x += 20
		}
	}
	return max(x-was-2, 0)
}

// ---- tonight's board

type stallPrep struct {
	m        *stalling
	l        computer // the list
	all      []*Dish
	alone    map[string]int // so many plates would come out of the bag if it were the only dish
	plan     []stallPlan
	own      []int
	cost     int
	t        int
	why      Tx
	trend    int
	cheap    bool
	expected int
}

const stallMost = 8 // plates of one dish

// prepare opens the board.
func (m *stalling) prepare() {
	w := m.w
	p := &stallPrep{m: m, l: computer{top: map[string]int{}, sel: map[string]string{}, tab: map[string]int{}}, alone: map[string]int{}}
	p.trend, p.why = w.appetite()
	p.cheap = w.Flags["stall:deal"] == w.Clock.Day()
	var later []*Dish
	for _, d := range Dishes {
		if _, ok := w.Recipes[d.ID]; !ok && w.count(d.ID) == 0 {
			continue
		}
		if n := w.ownPlates([]stallPlan{{d.ID, stallMost}})[0]; n > 0 {
			p.alone[d.ID] = n
			p.all = append(p.all, d)
		} else {
			later = append(later, d)
		}
	}
	p.all = append(p.all, later...)
	p.expected = m.expect()
	for _, k := range w.Tonight { // as the last time, if he still can
		if d := dishByID[k.ID]; d != nil && len(p.plan) < p.room() && (p.alone[k.ID] > 0 || w.Recipes[k.ID] >= 0 && p.knows(k.ID)) {
			p.plan = append(p.plan, k)
		}
	}
	if p.count(); len(p.plan) == 0 || p.cost > w.Coins {
		p.suggest()
	}
	m.g.Push(p)
	m.g.Sound("page")
}

func (p *stallPrep) knows(id string) bool { _, ok := p.m.w.Recipes[id]; return ok }

// expect guesses how many guests there will be.
func (m *stalling) expect() int {
	seats := min(3+m.w.up("stall", "seats"), 6)
	return m.evening() / max(560-34*m.w.fame()-20*seats, 345)
}

func (p *stallPrep) room() int { return min(4+p.m.w.up("stall", "board"), 6) }

// freight is what Pagu takes for the goods for one plate.
func (p *stallPrep) freight(d *Dish) int {
	n := plateCost(d)
	if p.m.w.up("stall", "board") > 2 {
		n = n * 2 / 3
	}
	if p.cheap {
		n = n * 4 / 5
	}
	return max(n, 1)
}

// count works out what comes from his own bag, and what the rest costs.
func (p *stallPrep) count() {
	p.own, p.cost = p.m.w.ownPlates(p.plan), 0
	for i, k := range p.plan {
		p.cost += (k.N - p.own[i]) * p.freight(dishByID[k.ID])
	}
}

func (p *stallPrep) sum() (n int) {
	for _, k := range p.plan {
		n += k.N
	}
	return
}

func (p *stallPrep) at(id string) int {
	for i, k := range p.plan {
		if k.ID == id {
			return i
		}
	}
	return -1
}

// more adds a plate, or a dish.
func (p *stallPrep) more(id string) {
	g := p.m.g
	if i := p.at(id); i >= 0 {
		if p.plan[i].N >= stallMost {
			g.Sound("no")
			return
		}
		p.plan[i].N++
	} else if len(p.plan) >= p.room() {
		g.Sound("no")
		g.Toast("book", pick("The board is full.", "菜牌挂满了，先撤下一道。"))
		return
	} else {
		p.plan = append(p.plan, stallPlan{id, clamp(p.alone[id], 3, 5)})
	}
	p.count()
	g.Sound("pop")
}

func (p *stallPrep) less(i int) {
	if p.plan[i].N--; p.plan[i].N <= 0 {
		p.plan = append(p.plan[:i], p.plan[i+1:]...)
	}
	p.count()
	p.m.g.Sound("back")
}

// suggest: many different words, first what the bag gives, and what the weather asks for.
func (p *stallPrep) suggest() {
	w := p.m.w
	p.plan = nil
	have, how := 0, map[string]bool{}
	for len(p.plan) < p.room() {
		best, id := -1<<30, ""
		for _, d := range p.all {
			if p.at(d.ID) >= 0 {
				continue
			}
			f := savourOf(d)
			n := ones(f&^have)*7 + ones(f&p.trend)*6 + min(p.alone[d.ID], 5)*3 + min(d.Price/12, 6)
			if !how[d.How] {
				n += 4
			}
			if p.alone[d.ID] == 0 && p.freight(d)*3 > w.Coins/3 {
				n -= 60
			}
			if n > best {
				best, id = n, d.ID
			}
		}
		if id == "" || best < -20 {
			break
		}
		have |= savourOf(dishByID[id])
		how[dishByID[id].How] = true
		p.plan = append(p.plan, stallPlan{id, 1})
	}
	if len(p.plan) == 0 {
		p.count()
		return
	}
	// plates for everybody who is expected, and two more
	for n, i := p.expected+2, 0; p.sum() < n && i < 200; i++ {
		k := &p.plan[i%len(p.plan)]
		if k.N >= stallMost {
			continue
		}
		k.N++
		if p.count(); p.cost > w.Coins*2/3 {
			k.N--
		}
	}
	p.count()
}

// begin lights the fires.
func (p *stallPrep) begin() bool {
	w, m := p.m.w, p.m
	if p.sum() == 0 || p.cost > 0 && !w.pay(p.cost) {
		return false
	}
	w.Tonight = append([]stallPlan(nil), p.plan...)
	var l []slip
	for _, k := range p.plan {
		d := dishByID[k.ID]
		s := slip{d: d, taste: savourOf(d)}
		for range k.N {
			q, ok := w.plate(d)
			if !ok { // not in the bag: Pagu brings it
				q.paid = p.freight(d)
			}
			s.l = append(s.l, q)
		}
		l = append(l, s)
	}
	m.open(l, false)
	m.cost = p.cost
	m.lend()
	for len(m.g.stack) > 1 && m.g.Top() != Screen(m) {
		m.g.Pop()
	}
	m.g.Sound("fanfare")
	return true
}

func (p *stallPrep) back() {
	g, m := p.m.g, p.m
	g.Pop()
	g.Sound("back")
	if g.Top() == Screen(m) {
		g.front(m.info, m)
	}
}

// Over leaves the stall visible.
func (p *stallPrep) Over() {}

// Run shows what he can cook at the left and the board at the right.
func (p *stallPrep) Run(g *Game, on bool) {
	p.t++
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(p.t*20, 140))
	const x, y, wd, ht = 14, 10, 612, 340
	g.Window(x, y, wd, ht, pick("Tonight's board", "今晚的菜牌"), 2)
	u.begin("stallprep", on)
	if p.t == 1 {
		u.Focus("go")
	}

	// what he can cook
	px.Text12.Text(c, x+16, y+30, pick("What he can cook", "会做的菜"), cInk, -1)
	px.Text10.Right(c, x+296, y+32, pick("pale: Pagu brings the goods", "浅色的：帕古送料"), cDim)
	at, used := p.l.tiles(g, "dish", x+16, y+50, 8, 6, 35, 35, len(p.all), func(i, x, y int) (hot, hit bool) {
		d := p.all[i]
		hot, hit = u.Slot("dish:"+num(i), x, y, d.ID, p.alone[d.ID], p.at(d.ID) >= 0)
		if p.alone[d.ID] == 0 {
			c.Glaze(x+2, y+2, 28, 28, px.Pal[px.Wood[7]], 120)
		}
		return
	})
	i := p.l.chosen(g, "dish", len(p.all), at, used, func(i int) string { return p.all[i].ID })
	if used >= 0 {
		p.more(p.all[used].ID)
	}
	if i >= 0 {
		p.about(g, p.all[i], x+16, y+268)
	}

	// the board
	bx, bw := x+318, 278
	c.Rect(x+306, y+30, 2, ht-44, px.Wood[6])
	px.Text12.Text(c, bx, y+30, pick("On the board", "挂出去的"), cInk, -1)
	px.Text10.Right(c, bx+bw, y+32, num(len(p.plan))+" / "+num(p.room()), cDim)
	cut, add := -1, -1
	for i := range p.room() {
		ly := y + 50 + i*36
		if i >= len(p.plan) {
			for k := 0; k < bw; k += 8 {
				c.Rect(bx+k, ly+30, 4, 2, px.Wood[6])
			}
			continue
		}
		k := p.plan[i]
		d := dishByID[k.ID]
		g.block(bx, ly, bw, 32, px.Wood[7], 1)
		g.icon(k.ID, bx+4, ly+2, px.Opt{})
		px.Text12.Text(c, bx+38, ly+3, fitted(px.Text12, d.Name.String(), 88), cInk, -1)
		s := pick("own ", "自家 ") + num(p.own[i])
		if n := k.N - p.own[i]; n > 0 {
			s = pick("goods ", "进货 ") + num(n*p.freight(d))
			if p.own[i] > 0 {
				s = pick("own ", "自家 ") + num(p.own[i]) + "  " + s
			}
		}
		px.Text10.Text(c, bx+38, ly+18, s, cDim, -1)
		g.stamps(bx+130, ly+7, savourOf(d))
		if p.step("less:"+num(i), bx+bw-62, ly+7, "-") {
			cut = i
		}
		px.Text12.Center(c, bx+bw-44, ly+9, 24, num(k.N), cInk)
		if p.step("more:"+num(i), bx+bw-20, ly+7, "+") {
			add = i
		}
	}
	if cut >= 0 {
		p.less(cut)
	} else if add >= 0 {
		p.more(p.plan[add].ID)
	}

	// the evening
	sy := y + 270
	s := p.why.String() + pick(" Many want", "，更多人想吃")
	px.Text12.Text(c, bx, sy+2, s, cInk, -1)
	g.stamps(bx+px.Text12.Width(s)+6, sy, p.trend)
	s = pick("About ", "大约会来 ") + num(p.expected) + pick(" guests, ", " 位客人，备了 ") + num(p.sum()) + pick(" plates", " 份")
	px.Text10.Text(c, bx, sy+22, s, cDim, -1)
	if p.cost > 0 {
		s, col := pick("goods ", "进货 ")+num(p.cost), cDim
		if p.cost > w.Coins {
			s, col = pick("not enough coins", "钱不够进货"), px.Red[3]
		}
		px.Text10.Right(c, bx+bw, sy+22, s, col)
	}
	if u.Button("auto", bx, y+ht-34, 108, 24, pick("Fill it for me", "帮我搭配")) {
		p.suggest()
	}
	if u.Button("go", bx+118, y+ht-34, bw-118, 24, pick("Light the fires", "生火，开摊")) {
		if !p.begin() {
			g.Sound("no")
		}
	}
	u.end()
	if on && p.t > 4 && g.Top() == Screen(p) && (g.In.Press(KB) || g.In.Press(KMenu)) {
		p.back()
	}
}

// step is a small button beside a number.
func (p *stallPrep) step(id string, x, y int, s string) bool {
	g := p.m.g
	hot, hit := g.ui.Area(id, x-2, y-2, 22, 22)
	g.ui.own()
	fill, ink := px.Wood[5], cInk
	if hot {
		fill, ink = px.Crab[3], px.Grey[7]
	}
	g.C.Rect(x+2, y, 14, 18, cEdge)
	g.C.Rect(x, y+2, 18, 14, cEdge)
	g.C.Rect(x+2, y+2, 14, 14, fill)
	g.C.Rect(x+4, y+8, 10, 2, ink)
	if s == "+" {
		g.C.Rect(x+8, y+4, 2, 10, ink)
	}
	return hit
}

// about tells what one should know of a dish.
func (p *stallPrep) about(g *Game, d *Dish, x, y int) {
	c := g.C
	g.line(x, y-4, 280)
	name := d.Name.String()
	px.Text12.Text(c, x, y+4, name, px.Crab[2], -1)
	g.stamps(x+px.Text12.Width(name)+8, y+1, savourOf(d))
	q := cookers[d.How]
	s := methods[methodOf(d.How)].Name.String() + "   " + num((q.Done+30)/60) + pick(" seconds", " 秒")
	if q.Wide == 0 {
		s += pick(", never burns", "，不会糊")
	} else if q.Wide < 45 {
		s += pick(", burns easily", "，容易糊")
	}
	px.Text10.Text(c, x, y+24, s, cDim, -1)
	s = pick("Goods for a plate: ", "进一份的料：") + num(p.freight(d)) + pick("", " 币")
	if n := p.alone[d.ID]; n > 0 {
		s = pick("The bag is enough for ", "包里的料够做 ") + num(n) + pick("", " 份")
		if n >= stallMost {
			s = pick("There is plenty in the bag.", "包里的料很充足")
		}
	}
	px.Text10.Right(c, x+280, y+24, s, cDim)
	px.Text10.Text(c, x, y+42, fitted(px.Text10, d.Note.String(), 280), cDim, -1)
}

// ---- the book about the guests

type guestBook struct {
	m     *stalling
	t, at int
}

// Over leaves the stall visible.
func (b *guestBook) Over() {}

// Run shows who has been here; the others are shadows.
func (b *guestBook) Run(g *Game, on bool) {
	b.t++
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, nightInk, min(b.t*20, 140))
	const wd, ht, bw, bh = 584, 324, 78, 64
	x, y := (W-wd)/2, (H-ht)/2&^1
	n := 0
	for i := range dinerDefs {
		n += b2i(w.Flags["guest:"+dinerDefs[i].ID] > 0)
	}
	g.Window(x, y, wd, ht, pick("The guests", "客人们")+"   "+num(n)+"/"+num(len(dinerDefs)), 2)
	for k := range w.fame() {
		g.sprite("l_fame", x+wd-20-k*24, y+3, px.Opt{})
	}
	u.begin("guests", on)
	if b.t == 1 {
		u.Focus("g" + num(b.at))
	}
	for i := range 3 { // three planks to sit on
		c.Rect(x+16, y+30+i*(bh+4)+bh-8, wd-32, 6, px.Wood[4])
		c.Rect(x+16, y+30+i*(bh+4)+bh-2, wd-32, 2, px.Wood[2])
	}
	for i := range dinerDefs {
		d := &dinerDefs[i]
		bx, by, met := x+18+i%7*bw, y+30+i/7*(bh+4), w.Flags["guest:"+d.ID]
		hot, hit := u.Area("g"+num(i), bx, by, bw, bh)
		u.own()
		if hot || hit {
			b.at = i
		}
		o := px.Opt{}
		if met == 0 {
			o = px.Opt{Tint: px.Pal[px.Wood[6]] & 0xFFFFFF, TintA: 256}
		}
		hop := 0
		if i == b.at && met > 0 {
			hop = abs(px.Sin(b.t*4)) * 4 >> 14 &^ 1
		}
		g.standing(px.Get(d.Sprite).F[0], bx+bw/2, by+bh-8-hop, bw-8, bh-14, 2, o)
		if n := w.Flags["guest:"+d.ID+":love"]; n > 0 {
			for k := range min(n, 3) { // hearts for good plates
				g.pic(px.Get("x_heart").F[1], bx+12+k*12, by+14, 2, px.Opt{})
			}
		}
		if i == b.at {
			g.markBox([4]int{bx + 3, by, bw - 6, bh - 8})
		}
	}
	u.end()
	d := &dinerDefs[b.at]
	ty := y + 240
	name, note := d.name().String(), d.Note.String()
	if w.Flags["guest:"+d.ID] == 0 {
		name = "？？？"
		switch {
		case d.Fame > w.fame():
			note = pick("Will come when the stall is better known.", "等摊子的名声再响一点，就会来。")
		case folkByID(d.ID) != nil && !w.Friends[d.ID].Met:
			note = pick("Lives somewhere around here. One has not met yet.", "就住在附近，不过还没打过招呼。")
		default:
			note = pick("Walked past yesterday, and looked back twice.", "昨天从摊子前走过，回头看了两次。")
		}
	}
	px.Text12.Text(c, x+20, ty, name, px.Crab[2], -1)
	like, hate := 0, 0
	for i := range flavours {
		like |= b2i(w.Flags["guest:"+d.ID+":t"+num(i)] > 0) << i
		hate |= b2i(w.Flags["guest:"+d.ID+":h"+num(i)] > 0) << i
	}
	tx := x + 40 + px.Text12.Width(name)
	if like != 0 {
		s := pick("likes", "爱吃")
		px.Text10.Text(c, tx, ty+2, s, cDim, -1)
		tx += px.Text10.Width(s) + 6
		tx += g.stamps(tx, ty-3, like) + 14
	}
	if hate != 0 {
		s := pick("not", "不要")
		px.Text10.Text(c, tx, ty+2, s, cDim, -1)
		tx += px.Text10.Width(s) + 6
		g.stamps(tx, ty-3, hate)
	}
	if n := w.Flags["guest:"+d.ID]; n > 0 {
		px.Text10.Right(c, x+wd-20, ty+2, num(n)+pick(" visits", " 次光顾"), cDim)
	}
	g.para(x+20, ty+26, wd-40, note, cInk)
	if on && b.t > 4 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
}
