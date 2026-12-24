package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Bug Hunt: the inside of a machine, seen from above. What comes crawling out of the screens wants to eat the kernel in the middle. He
// stands in the way with two claws and a net. After every wave he chooses one of three cards; every fifth wave brings somebody large.

const (
	huntX, huntY   = 160, 102 // the middle of the ground that the kernel covers
	huntRX, huntRY = 27, 16
	huntTop        = 45 // where the wall ends
)

// vermin is a kind of bug.
type vermin struct {
	ID         string
	Name, Note Tx
	Pic        string
	HP, Speed  int // 1/256 of a pixel in a tick
	Bite, Pts  int
	R          int // how large it is
	From, Cost int // the first wave that has it, and how much of a wave it takes
}

const (
	bugAnt = iota
	bugBeetle
	bugMoth
	bugFork
	bugForklet
	bugLeak
	bugHeisen
	bugWorm
	bugNull
	bugQueen
	bugGhost
	bugLoop
	bugGold
)

var huntKinds = [...]vermin{
	bugAnt:     {"ant", T("Typo", "错字虫"), T("Small, and never alone. One letter too many, and there it crawls.", "个头小，从不单独行动。多打一个字母，它就爬出来了。"), "v_ant", 1, 98, 1, 10, 5, 1, 1},
	bugBeetle:  {"beetle", T("Beetle", "硬壳虫"), T("Its shell takes three slaps. It has lived in the code since 2009.", "壳要拍三下才开。它从 2009 年起就住在代码里。"), "v_beetle", 3, 62, 2, 30, 7, 2, 3},
	bugMoth:    {"moth", T("Moth", "飞蛾"), T("Flies to whatever shines. Its great-grandmother got stuck in a relay in 1947 and became famous.", "哪里亮就往哪里飞。它太奶奶 1947 年夹在继电器里，一夜成名。"), "v_moth", 1, 250, 1, 25, 7, 3, 2},
	bugFork:    {"fork", T("Fork bug", "分叉虫"), T("One slap makes two of it. In the net it stays in one piece.", "拍一下变两只。用网捞，它就还是一只。"), "v_fork", 1, 84, 1, 20, 6, 4, 3},
	bugForklet: {"fork", T("Fork bug", "分叉虫"), Tx{}, "v_forklet", 1, 122, 1, 10, 4, 99, 1},
	bugLeak:    {"leak", T("Memory leak", "内存泄漏"), T("Grows as long as nobody cares. Whoever stands in it is slow.", "没人管就越漏越大。踩进去走不快。"), "v_puddle", 1, 22, 1, 40, 6, 6, 4},
	bugHeisen:  {"heisen", T("Heisenbug", "海森虫"), T("While he looks at it, it is not there. Turn your back on it and slap behind you.", "盯着它，它就不在那里。转过身去，往背后拍。"), "v_heisen", 1, 84, 2, 50, 6, 7, 4},
	bugWorm:    {"worm", T("Worm", "蠕虫"), T("One piece after the other. Cut in the middle, it becomes two.", "一节接一节。从中间打断，就成了两条。"), "v_worm", 1, 76, 2, 12, 5, 8, 6},
	bugNull:    {"null", T("Null pointer", "空指针"), T("Cannot be seen. It points at nothing, and leaves its footprints there.", "看不见。它指向虚无，还在虚无上留了一串脚印。"), "v_null", 1, 92, 3, 60, 6, 9, 5},
	bugQueen:   {"queen", T("Queen of all bugs", "虫后"), T("She lays typos. When she is angry she runs, and does not look where. Let her.", "会产下一窝错字虫。生气了就闷头往前冲，让她撞。"), "v_queen", 26, 74, 3, 400, 17, 99, 99},
	bugGhost:   {"ghost", T("The great Heisenbug", "大海森虫"), T("Nobody has ever seen it clearly. That is exactly the problem.", "从来没有人看清过它。问题就出在这里。"), "v_ghost", 18, 66, 3, 700, 15, 99, 99},
	bugLoop:    {"loop", T("Infinite loop", "无限循环"), T("Runs round the kernel, and round, and round. It can only be stopped from behind.", "绕着内核一圈，又一圈，又一圈。只能从尾巴开始停下它。"), "v_bigworm", 3, 236, 3, 60, 9, 99, 99},
	bugGold:    {"gold", T("Golden bug", "金色甲虫"), T("Not a bug, a feature. Whoever is quick enough gets a hundred points.", "这不是虫子，是特性。追得上的话，值一百分。"), "v_beetle", 1, 330, 0, 100, 7, 99, 99},
}

// huntBook: the kinds in the order of the collection.
var huntBook = [12]int{bugAnt, bugBeetle, bugMoth, bugFork, bugLeak, bugHeisen, bugWorm, bugNull, bugQueen, bugGhost, bugLoop, bugGold}

// crawler is one of them.
type crawler struct {
	k, hp  int
	x, y   int // 1/256 of a pixel
	kx, ky int // how it is pushed
	dir    int // 0..255: to the right, down, to the left, up
	seed   int
	t      int
	in     int // ticks until it has climbed out of its screen
	door   int
	held   int // it cannot move
	bite   int
	hurt   int // it flashes
	size   int // of a leak
	seen   int // 0..256: how much is seen of those that hide
	shy    bool
	lead   *crawler // of a worm: the piece before this one
	last   bool     // nobody is behind it
	st, sT int      // what the large ones are doing
	gx, gy int
	off    bool
}

// here: it is in the room and can be hit.
func (b *crawler) here() bool { return !b.off && b.in == 0 }

func (b *crawler) large() bool { return b.k == bugQueen || b.k == bugGhost || b.k == bugLoop }

type huntSpawn struct{ t, door, k, n int }

// huntDoors: where the four screens stand, and two holes in the wall.
var huntDoors = [6][2]int{{33, 86}, {287, 86}, {33, 170}, {287, 170}, {104, 44}, {216, 44}}

const huntOut = 24 // ticks that it takes to climb out

// what stands about, if he has the cards
var (
	huntLampAt = [2][2]int{{88, 140}, {232, 140}}
	huntDuckAt = [2][2]int{{120, 64}, {200, 64}}
	huntTrapAt = [6][2]int{{160, 148}, {226, 102}, {94, 102}, {160, 62}, {206, 136}, {114, 136}}
)

// The cards.
const (
	cardNet = iota
	cardClaw
	cardCoffee
	cardTrap
	cardLamp
	cardGC
	cardDuck
	cardTests
	cardBack
	cardLog
	cardFuse
	cardRefactor
	cardKinds
)

type huntCard struct {
	Pic        string
	Name, Note Tx
	Most, Side int // Side: 0 he himself, 1 something that stands about, 2 the kernel
	From       int
}

var huntCards = [cardKinds]huntCard{
	cardNet:      {"net", T("Larger net", "大一号的网"), T("Reaches further and is ready sooner.", "够得更远，好得更快。"), 4, 0, 0},
	cardClaw:     {"claw", T("Hard claws", "硬爪子"), T("Every slap counts for one more.", "每一拍多算一下。"), 3, 0, 0},
	cardCoffee:   {"coffee", T("Caffeine", "咖啡因"), T("He walks and slaps faster.", "走得快，拍得也快。"), 3, 0, 0},
	cardTrap:     {"trap", T("Breakpoints", "断点"), T("Two red dots on the floor. Whatever runs over them stops.", "地上多两个红点，虫子踩到就停住。"), 3, 1, 0},
	cardLamp:     {"lamp", T("Lamp", "照明灯"), T("Moths prefer it to the kernel, and invisible things are visible in it.", "飞蛾更喜欢它，看不见的东西在灯下看得见。"), 2, 1, 2},
	cardGC:       {"gc", T("Garbage collector", "垃圾回收"), T("A small bin that goes about and eats small bugs and puddles.", "一只会走路的垃圾桶，专吃小虫和积水。"), 2, 1, 2},
	cardDuck:     {"duck", T("Rubber duck", "橡皮鸭"), T("Bugs near it begin to explain themselves, and slow down.", "靠近它的虫子会开始解释自己，越走越慢。"), 2, 1, 0},
	cardTests:    {"tests", T("Unit tests", "单元测试"), T("A shield for the kernel: two bites in every wave.", "给内核套个盾，每一波挡两口。"), 3, 2, 0},
	cardBack:     {"rollback", T("Rollback", "回滚"), T("When all is lost, everything runs backwards. Once.", "内核撑不住的时候，时间倒着走一次。"), 1, 2, 3},
	cardLog:      {"log", T("Log", "日志"), T("Shows what hides, and where the next ones will come out.", "藏着的看得见，接下来从哪儿出来也知道。"), 1, 0, 4},
	cardFuse:     {"fuse", T("Short circuit", "短路"), T("Now and then a slap jumps over to three others.", "拍着拍着，会窜出电火花，连累另外三只。"), 3, 0, 1},
	cardRefactor: {"refactor", T("Refactoring", "重构"), T("The kernel is whole again, and one tougher.", "内核完好如初，还多撑一下。"), 3, 2, 2},
}

// The rules of a day.
var huntRules = [5]struct{ Name, Note Tx }{
	{T("Typos only, but many", "只有错字虫，很多很多"), T("Only typos today. It must have been a long night for somebody.", "今天只有错字虫。看来有人昨晚熬夜了。")},
	{T("Power cut", "停电"), T("The light is off today. The bugs do not mind.", "今天停电。虫子倒是无所谓。")},
	{T("No cards", "没有卡片"), T("No cards today. Claws, a net, and that is it.", "今天没有卡片。就靠爪子和网。")},
	{T("They have had coffee", "虫子喝了咖啡"), T("They are quicker today, and count for more.", "今天的虫子特别快，分数也更高。")},
	{T("A kernel of glass", "玻璃内核"), T("One bite and it is over. Everything counts twice.", "被咬一口就结束。分数翻倍。")},
}

type huntHands struct {
	dx, dy    int // where he walks, 256 is his full speed
	aim       int // where he looks, 0..255; -1: where he walks
	slap, net bool
}

type huntBin struct{ x, y, dir, full int }

type huntPrint struct{ x, y, dir, t int }

// huntSpark is a flash from one to the other.
type huntSpark struct{ x0, y0, x1, y1, t int }

type hunting struct {
	g    *Game
	w    *World
	a    *arena
	info *gameInfo
	him  puppet
	r    *Rand
	t    int

	seed  uint64
	rule  int // of the day, -1: none
	demo  bool
	bot   bool
	still bool
	ready int
	mouse bool

	x, y, dir   int // he
	kx, ky      int
	moved       int
	wet         bool
	slapT       int
	slapDir     int
	slapBack    bool
	slapAt      int // ticks until he can do it again
	hits        int
	netT        int
	netDir      int
	netAt, netN int
	caught      int
	stun, quick int

	hp, most, shield int
	hurtT            int
	back             int // everything runs backwards
	backs            int // how often that has been used

	bugs   []*crawler
	queue  []huntSpawn
	door   [6]int // ticks that a screen flickers
	wave   int
	first  int
	waveT  int
	phase  int // 0 they come, 1 a breath, 2 the cards
	phaseT int
	have   [cardKinds]int
	trap   [6]int // ticks until it is ready again
	bins   []huntBin
	prints []huntPrint
	sparks []huntSpark
	boss   *crawler

	score, seen, combo, comboT int
	extra                      int
	count                      int
	bag                        []Stack
	words                      []runWord
	news, newsT                int
	event, eventT              int // 1 the light goes out, 2 a golden bug, 3 coffee
	cup                        [3]int
	over                       int

	pics map[huntPic]*px.Pic
}

type huntPic struct {
	p      *px.Pic
	dir, n int
}

func newHunt(g *Game) Screen {
	return &hunting{g: g, w: g.W, a: g.newArena(), info: gameByID("bugs"), pics: map[huntPic]*px.Pic{}}
}

// begin starts anew.
func (m *hunting) begin(seed uint64, rule int) {
	w := m.w
	*m = hunting{g: m.g, w: w, a: m.a, info: m.info, pics: m.pics, seed: seed, rule: rule, r: NewRand(seed), mouse: m.mouse}
	m.a.r, m.a.bits = NewRand(seed^77), nil
	m.him = newPuppet(w.Wear)
	m.x, m.y, m.dir = huntX<<8, (huntY+34)<<8, 64
	m.most = 8 + 2*w.up("bugs", "kernel")
	if rule == 4 {
		m.most = 1
	}
	m.hp = m.most
	m.next()
}

// Demo lets the robot play behind the front.
func (m *hunting) Demo() {
	m.begin(uint64(m.w.Clock.Civ)+uint64(m.g.T), -1)
	m.demo, m.bot = true, true
	m.wave = 2 + m.r.N(9)
	if m.wave%5 == 4 {
		m.wave++
	}
	for range m.wave {
		m.take(m.r.N(cardKinds))
	}
	m.next()
	m.first = m.wave
}

func (m *hunting) today() int { return mod(m.w.Clock.Day(), 5) }

func (m *hunting) goal() int { return [5]int{900, 600, 500, 900, 700}[m.today()] }

func (m *hunting) Menu() []menuLine {
	w := m.w
	s := huntRules[m.today()].Name.String() + "  +80"
	if n := w.Daily["bugs:best"]; w.Daily["bugs:paid"] > 0 {
		s = pick("done, ", "已完成，") + m.info.Unit(n)
	} else if n > 0 {
		s = num(n) + " / " + m.info.Unit(m.goal())
	}
	return []menuLine{{"daily", pick("Today's bugs", "今日的虫"), s}, {"book", pick("Collection", "虫子标本"), num(w.pinned()) + "/12"}, {"shelf", pick("Upgrades", "升级"), num(w.Coins) + pick(" coins", " 枚钱币")}}
}

// pinned tells how many kinds he has caught.
func (w *World) pinned() (n int) {
	for _, k := range huntBook {
		n += b2i(w.Flags["hunt:"+huntKinds[k].ID] > 0)
	}
	return
}

func (m *hunting) Choose(id string) bool {
	switch id {
	case "play":
		m.begin(uint64(m.w.Clock.Civ)*7+uint64(m.g.T), -1)
	case "daily":
		m.begin(uint64(m.w.Clock.Day())*31+5, m.today())
	case "book":
		m.g.Push(&specimens{})
		m.g.Sound("page")
		return false
	case "shelf":
		m.g.workshelf(m.info, huntUps, "")
		return false
	}
	return true
}

var huntUps = []upgrade{
	{"kernel", "v_c_refactor", T("Patch", "补丁"), [3]Tx{T("The kernel can take two bites more.", "内核多撑两口。"), T("Another two.", "再多撑两口。"), T("And two more. It looks like a quilt.", "又多两口。它现在像一床百衲被。")}, [3]int{50, 180, 480}},
	{"net", "v_c_net", T("Longer handle", "网柄加长"), [3]Tx{T("The net reaches a little further.", "网够得远一点。"), T("… and further.", "……更远一点。"), T("He keeps knocking things off shelves with it.", "他老是用它把架子上的东西碰下来。")}, [3]int{40, 160, 420}},
	{"claw", "v_c_claw", T("Warming up", "热身"), [3]Tx{T("He slaps a little faster.", "拍得快一点。"), T("… and faster.", "……更快一点。"), T("One hears the slap before one sees it.", "还没看见，声音就先到了。")}, [3]int{50, 180, 480}},
	{"sleeve", "v_c_log", T("Wide sleeves", "宽袖子"), [3]Tx{T("Every third time there is a fourth card.", "每三次有一次能从四张里挑。"), T("Every other time.", "每两次有一次。"), T("Always. Where does he keep them? He has no sleeves.", "次次都有。他把牌藏哪儿了？他又没有袖子。")}, [3]int{60, 220, 560}},
}

// ---- the waves

// next begins the next wave.
func (m *hunting) next() {
	m.wave++
	m.phase, m.phaseT, m.waveT = 0, 0, 0
	m.shield = 2 * m.have[cardTests]
	m.event, m.eventT, m.boss = 0, 0, nil
	r := NewRand(m.seed*7919 + uint64(m.wave))
	m.queue = nil
	add := func(t, door, k, n int) { m.queue = append(m.queue, huntSpawn{t, door, k, n}) }
	n, t := m.wave, 70
	doors := min(2+n/2, 6)
	budget := 5 + n*2 + n*n/6
	if n%5 == 0 && m.rule != 0 { // somebody large, and a few small ones
		k := [3]int{bugQueen, bugGhost, bugLoop}[(n/5-1)%3]
		add(t, r.N(4), k, 7+n/5*2)
		if n >= 20 { // now two of them
			add(t+500, r.N(4), [3]int{bugGhost, bugLoop, bugQueen}[(n/5-1)%3], 7+n/5*2)
		}
		budget = 3 + n/2
		t = 420
	} else if n >= 3 && r.P(45) {
		m.event, m.eventT = 1+r.N(3), r.In(260, 620)
	}
	if m.rule == 0 {
		budget = budget*3/2 + 3
	}
	for budget > 0 {
		k, all := bugAnt, 0
		for i := range huntKinds {
			q := &huntKinds[i]
			if q.From > n || q.From == 99 || q.Cost > budget || m.rule == 0 && i > 0 || n%5 == 0 && i > bugFork {
				continue
			}
			c := 3
			if n-q.From < 2 { // what is new comes for certain
				c = 6
			}
			if all += c; r.N(all) < c {
				k = i
			}
		}
		d := r.N(doors)
		if n < 3 {
			d = r.N(4)
		}
		switch k {
		case bugAnt: // they come in rows
			l := min(r.In(3, 4+n/4), budget)
			for i := range l {
				add(t+i*13, d, k, 0)
			}
			budget -= l
		case bugWorm:
			add(t, d, k, min(5+n/4, 11))
			budget -= huntKinds[k].Cost
		default:
			add(t, d, k, 0)
			budget -= huntKinds[k].Cost
		}
		t += max(r.In(60, 124)-n*3, 18)
	}
}

// spawn puts a bug before one of the screens.
func (m *hunting) spawn(k, door, n int) *crawler {
	d := huntDoors[door]
	x, y := d[0]+m.r.In(-9, 9), d[1]+6
	b := &crawler{k: k, x: x << 8, y: y << 8, hp: huntKinds[k].HP, seed: m.r.N(256), in: huntOut, door: door, seen: 256, last: true, dir: 64}
	switch k {
	case bugBeetle, bugWorm:
		b.hp += m.wave / 11
	case bugLeak:
		b.size = 5
	case bugNull:
		b.seen = 0
	case bugQueen, bugGhost:
		b.hp += max(m.wave/5-1, 0) * 4
		m.boss = b
	case bugMoth:
		b.gx = m.r.N(256)
	}
	m.bugs = append(m.bugs, b)
	if k == bugWorm || k == bugLoop {
		for i := 1; i < n; i++ {
			q := &crawler{k: k, x: b.x, y: b.y, hp: b.hp, seed: b.seed, in: huntOut + i*9, door: door, seen: 256, lead: m.bugs[len(m.bugs)-1], dir: 64}
			m.bugs = append(m.bugs, q)
		}
		b.last = false
		m.bugs[len(m.bugs)-1].last = true
		if k == bugLoop {
			m.boss = b
			b.sT = 118
		}
	}
	if !m.demo {
		id := huntKinds[k].ID
		if m.w.Flags["hunt:met:"+id] == 0 {
			m.w.Flags["hunt:met:"+id] = 1
			m.news, m.newsT = k, 420
		}
	}
	return b
}

// arrive lets them come at their time.
func (m *hunting) arrive() {
	early := 46
	if m.have[cardLog] > 0 {
		early = 120
	}
	for _, q := range m.queue {
		if q.t-m.waveT <= early {
			m.door[q.door] = max(m.door[q.door], 6)
		}
	}
	n := 0
	for _, q := range m.queue {
		if q.t > m.waveT {
			m.queue[n] = q
			n++
			continue
		}
		m.spawn(q.k, q.door, q.n)
		m.door[q.door] = huntOut
		if q.k >= bugQueen {
			m.a.sound("growl", huntDoors[q.door][0])
			m.a.quake = 14
		} else {
			m.a.sound("zap", huntDoors[q.door][0])
		}
	}
	m.queue = m.queue[:n]
	for i := range m.door {
		if m.door[i] > 0 {
			m.door[i]--
		}
	}
	if m.event > 0 && m.waveT == m.eventT {
		m.a.sound("bell", huntX)
		switch m.event {
		case 1:
			m.a.sound("no", huntX)
		case 2:
			b := m.spawn(bugGold, m.r.N(2)*2+m.r.N(2), 0)
			b.gx = 1 - 2*b2i(b.x > huntX<<8)
		case 3:
			m.cup = [3]int{m.r.In(70, 118) + 132*m.r.N(2), m.r.In(66, 164), 900}
		}
	}
}

// flow: what comes after what.
func (m *hunting) flow() {
	if m.phase == 0 {
		m.waveT++
		if len(m.queue) > 0 {
			return
		}
		for _, b := range m.bugs {
			if !b.off && b.k != bugGold {
				return
			}
		}
		m.phase, m.phaseT = 1, 0
		n := 20 + m.wave*5
		if m.hp == m.most {
			n *= 2
		}
		m.score += n
		m.say(huntX, huntY-44, pick("Wave ", "第 ")+num(m.wave)+pick(" is over  +", " 波守住了  +")+num(n), px.Gold[5])
		m.a.sound("fanfare", huntX)
		if m.hp < m.most && m.rule != 4 {
			m.hp++
		}
		return
	}
	if m.phaseT++; m.phase == 1 && m.phaseT == 96 {
		l := m.offer()
		switch {
		case m.rule == 2 || len(l) == 0:
			m.next()
		case m.bot:
			m.take(One(m.r, l))
			m.next()
		default:
			m.phase = 2
			m.g.Push(&dealing{m: m, l: l})
			m.g.Sound("page")
		}
	}
}

// offer gives the cards among which he may choose.
func (m *hunting) offer() (l []int) {
	n := 3
	if k := m.w.up("bugs", "sleeve"); k > 2 || k == 2 && m.wave%2 == 0 || k == 1 && m.wave%3 == 0 {
		n = 4
	}
	for _, k := range m.r.shuffle(cardKinds) {
		q := &huntCards[k]
		if len(l) == n || m.have[k] >= q.Most || q.From > m.wave || k == cardRefactor && m.hp == m.most && m.wave%4 != 0 {
			continue
		}
		if m.wave == 1 && len(l) == 0 && q.Side != 0 { // the first one is for his hands
			continue
		}
		l = append(l, k)
	}
	return
}

// take: he has chosen a card.
func (m *hunting) take(k int) {
	if m.have[k] >= huntCards[k].Most {
		return
	}
	m.have[k]++
	switch k {
	case cardGC:
		m.bins = append(m.bins, huntBin{x: (120 + 80*len(m.bins)) << 8, y: 134 << 8})
	case cardRefactor:
		m.most++
		m.hp = m.most
	}
}

// ---- directions: 0 to the right, 64 down, 128 to the left, 192 up

func heading(dx, dy int) int {
	best, most := 0, -1<<62
	for a := 0; a < 256; a += 4 {
		if v := dx*px.Cos(a) + dy*px.Sin(a); v > most {
			best, most = a, v
		}
	}
	return best
}

// away gives by how much one direction differs from another, -128..127.
func away(a, b int) int { return mod(a-b+128, 256) - 128 }

func veer(a, to, n int) int { return (a + clamp(away(to, a), -n, n)) & 255 }

// aside pushes a point out of an ellipse; all in 1/256 of a pixel, the radii in pixels.
func aside(x, y *int, cx, cy, rx, ry int) bool {
	dx, dy := *x-cx<<8, *y-cy<<8
	ex, ey := dx/rx, dy/ry
	d := isqrt(ex*ex + ey*ey)
	if d >= 256 {
		return false
	}
	if d < 8 {
		*y = cy<<8 + ry<<8
		return true
	}
	*x, *y = cx<<8+dx*256/d, cy<<8+dy*256/d
	return true
}

// ---- one tick

func (m *hunting) step(h huntHands) {
	m.t++
	for _, p := range []*int{&m.slapT, &m.slapAt, &m.netAt, &m.quick, &m.hurtT, &m.back, &m.newsT, &m.cup[2]} {
		if *p > 0 {
			*p--
		}
	}
	if m.comboT > 0 {
		if m.comboT--; m.comboT == 0 {
			m.combo = 0
		}
	}
	m.move(h)
	switch {
	case m.netT > 0:
		m.sweep()
	case m.stun > 0:
	case h.net && m.netAt == 0:
		m.netT, m.netN, m.netDir, m.caught = 19, 19, m.dir-64, 0
		m.him.clip = nil
		m.a.sound("swish", m.x>>8)
	case h.slap && m.slapAt == 0:
		m.slap(h)
	}
	if m.over == 0 {
		m.arrive()
	}
	for i := 0; i < len(m.bugs); i++ { // it may grow meanwhile
		if b := m.bugs[i]; !b.off {
			m.crawl(b)
		}
	}
	m.apart()
	m.helpers()
	n := 0
	for _, b := range m.bugs {
		if !b.off {
			m.bugs[n] = b
			n++
		}
	}
	clear(m.bugs[n:])
	m.bugs = m.bugs[:n]
	m.fade()
	if m.over == 0 {
		m.flow()
	} else {
		m.over++
	}
	m.a.moveBits(nil)
	if m.seen < m.score {
		m.seen += max((m.score-m.seen)/9, 1)
	}
}

// fade: footprints, sparks and words grow old.
func (m *hunting) fade() {
	n := 0
	for _, q := range m.prints {
		if q.t++; q.t < 150 {
			m.prints[n] = q
			n++
		}
	}
	m.prints, n = m.prints[:n], 0
	for _, q := range m.sparks {
		if q.t++; q.t < 14 {
			m.sparks[n] = q
			n++
		}
	}
	m.sparks, n = m.sparks[:n], 0
	for _, q := range m.words {
		if q.t++; q.t < 64 {
			m.words[n] = q
			n++
		}
	}
	m.words = m.words[:n]
}

func (m *hunting) say(x, y int, s string, col uint8) {
	if !m.demo {
		m.words = append(m.words, runWord{x: x, h: -y, text: s, col: col})
	}
}

func (m *hunting) move(h huntHands) {
	v := 350 + 44*m.have[cardCoffee] + 130*b2i(m.quick > 0)
	if m.wet {
		v = v * 130 >> 8
	}
	if m.netT > 0 {
		v /= 2
	}
	if m.stun > 0 {
		m.stun--
		v = 0
	}
	if m.over > 0 {
		v = 0
	}
	x0, y0 := m.x, m.y
	m.x += h.dx*v>>8 + m.kx
	m.y += h.dy*v>>8 + m.ky
	m.kx, m.ky = m.kx*200/256, m.ky*200/256
	m.x, m.y = clamp(m.x, 10<<8, 310<<8), clamp(m.y, (huntTop+7)<<8, 176<<8)
	aside(&m.x, &m.y, huntX, huntY+3, huntRX+7, huntRY+4)
	for i := range 4 {
		aside(&m.x, &m.y, huntDoors[i][0], huntDoors[i][1]-3, 24, 7)
	}
	m.moved = dist(m.x-x0, m.y-y0)
	if v > 0 && m.netT == 0 {
		if h.aim >= 0 {
			m.dir = h.aim
		} else if h.dx != 0 || h.dy != 0 {
			m.dir = heading(h.dx, h.dy)
		}
	}
	m.wet = false
	for _, b := range m.bugs {
		if b.k == bugLeak && b.here() && dist(b.x-m.x, (b.y-m.y)*2)>>8 < b.size {
			m.wet = true
		}
	}
	if m.cup[2] > 0 && dist(m.cup[0]-m.x>>8, m.cup[1]-m.y>>8) < 12 {
		m.cup[2], m.quick, m.netAt = 0, 700, 0
		m.a.sound("slurp", m.x>>8)
		m.say(m.x>>8, m.y>>8-20, pick("Coffee!", "咖啡！"), px.Gold[5])
	}
}

// from gives where a bug is, seen from him: direction and distance in pixels to its skin.
func (m *hunting) from(b *crawler) (dir, d int) {
	dx, dy := b.x-m.x, b.y-m.y+4<<8
	r := huntKinds[b.k].R
	if b.k == bugLeak {
		r = b.size * 3 / 4
	}
	return heading(dx, dy), max(dist(dx, dy)>>8-r, 0)
}

const huntReach = 19

// slap: one claw, quickly, at what is nearest. He can also strike behind himself without looking.
func (m *hunting) slap(h huntHands) {
	dir, near := m.dir, huntReach+5
	for _, b := range m.bugs {
		if !b.here() || b.shy {
			continue
		}
		a, d := m.from(b)
		hides := b.k == bugHeisen || b.k == bugGhost
		if h.aim >= 0 && abs(away(a, m.dir)) > 60 && !hides { // with the mouse he strikes where it points
			continue
		}
		if hides {
			d -= 6
		}
		if d < near {
			near, dir = d, a
		}
	}
	m.slapDir, m.slapBack = dir, abs(away(dir, m.dir)) > 76
	if !m.slapBack {
		m.dir = dir
	}
	m.slapT = 13
	m.slapAt = max(18-3*m.have[cardCoffee]-2*m.w.up("bugs", "claw")*b2i(!m.demo)-3*b2i(m.quick > 0), 7)
	m.him.clip = nil
	m.kx, m.ky = m.kx+px.Cos(dir)*210>>14, m.ky+px.Sin(dir)*210>>14
	hit := false
	var at *crawler
	for _, b := range m.bugs { // not those that come out of a fork just now
		if !b.here() {
			continue
		}
		if a, d := m.from(b); d <= huntReach && (abs(away(a, dir)) < 50 || d < 2) {
			if m.hit(b, 1+m.have[cardClaw], a) {
				hit, at = true, b
			}
		}
	}
	if !hit {
		m.a.sound("swish", m.x>>8)
		return
	}
	m.hits++
	if n := m.have[cardFuse]; n > 0 && m.hits%(8-2*n) == 0 {
		m.leap(at)
	}
}

// leap: a spark jumps from one to three others.
func (m *hunting) leap(b *crawler) {
	x, y := b.x>>8, b.y>>8
	m.a.sound("zap", x)
	for range 3 {
		var q *crawler
		near := 96
		for _, o := range m.bugs {
			if o == b || !o.here() || o.hurt > 0 || o.k == bugLoop && !o.last {
				continue
			}
			if d := dist(o.x>>8-x, o.y>>8-y); d < near {
				near, q = d, o
			}
		}
		if q == nil {
			return
		}
		m.sparks = append(m.sparks, huntSpark{x, y, q.x >> 8, q.y >> 8, 0})
		x, y = q.x>>8, q.y>>8
		q.shy = false
		m.hit(q, 1, 0)
	}
}

// hit: a bug is struck from a direction. false: it did not mind.
func (m *hunting) hit(b *crawler, n, dir int) bool {
	a, x, y := m.a, b.x>>8, b.y>>8
	switch {
	case b.shy:
		if m.t%4 == 0 {
			m.say(x, y-10, "?", px.Glow[5])
		}
		return false
	case b.k == bugLoop && !b.last: // it can only be stopped from behind
		a.sound("clink", x)
		a.burst(x, y, 4, 300, []uint8{px.Grey[7], px.Pink[4]}, 1, true)
		return false
	case b.k == bugLeak:
		b.size -= 4 * n
		b.hurt = 8
		a.sound("splash", x)
		a.burst(x, y, 9, 300, px.Wood[2:4], 2, false)
		if b.size < 5 {
			m.catch(b, 0)
		}
		return true
	case b.k == bugQueen && b.st == queenDizzy:
		n *= 2
	}
	b.hp -= n
	b.hurt, b.bite = 9, 0
	push := 640
	if b.k == bugBeetle {
		push = 420
	} else if b.large() {
		push = 60
	}
	b.kx, b.ky = px.Cos(dir)*push>>14, px.Sin(dir)*push>>14
	if b.hp <= 0 {
		m.catch(b, 0)
		return true
	}
	a.sound("bonk", x)
	a.burst(x, y, 4, 260, huntColours(b.k), 1, false)
	if b.k == bugGhost && b.hp%4 == 0 { // it is somewhere else
		m.vanish(b)
	}
	return true
}

func huntColours(k int) []uint8 {
	switch k {
	case bugAnt:
		return px.Red[2:5]
	case bugBeetle:
		return px.Purple[2:5]
	case bugMoth:
		return px.Wood[5:8]
	case bugFork, bugForklet, bugQueen:
		return px.Orange[1:4]
	case bugWorm, bugLoop:
		return px.Pink[2:5]
	case bugGold:
		return px.Gold[3:6]
	case bugLeak:
		return px.Wood[2:5]
	}
	return px.Sea[4:7]
}

// catch: one less. how: 0 with a claw, 1 with the net, 2 something else did it.
func (m *hunting) catch(b *crawler, how int) {
	b.off = true
	a, w, k := m.a, m.w, &huntKinds[b.k]
	x, y := b.x>>8, b.y>>8
	m.combo++
	m.comboT = 140
	pts := k.Pts * m.times()
	switch m.rule {
	case 3:
		pts = pts * 3 / 2
	case 4:
		pts *= 2
	}
	m.score += pts
	m.count++
	m.say(x, y-8, "+"+num(pts), [3]uint8{px.Wood[8], px.Gold[5], px.Mint[3]}[how])
	a.burst(x, y, 11, 380, huntColours(b.k), 2, false)
	if how == 1 {
		a.sound("pop", x)
	} else {
		a.sound("splat", x)
	}
	if m.combo%6 == 0 && m.combo <= 24 {
		a.sound("star", x)
	}
	if !m.demo {
		w.Flags["hunt:"+k.ID]++
	}
	switch b.k {
	case bugFork:
		if how == 1 {
			break
		}
		for i := range 2 {
			q := &crawler{k: bugForklet, hp: 1, x: b.x, y: b.y, dir: b.dir, seed: m.r.N(256), seen: 256, last: true, held: 14}
			d := b.dir + 64 + i*128
			q.kx, q.ky = px.Cos(d)*560>>14, px.Sin(d)*560>>14
			m.bugs = append(m.bugs, q)
		}
	case bugGold:
		m.extra += 12
		a.sound("coin", x)
	case bugQueen, bugGhost:
		m.won(b)
	case bugLoop:
		for _, q := range m.bugs {
			if !q.off && q.k == bugLoop {
				if q == b.lead {
					q.last, q.held = true, 0
				}
				q.sT = min(q.sT+10, 118) // it is thrown back a little
			}
		}
		if b.lead == nil || b.lead.off {
			m.won(b)
		}
	case bugWorm:
		if b.lead != nil {
			b.lead.last = true
		}
	}
}

func (m *hunting) times() int { return min(1+m.combo/6, 5) }

// won: somebody large gives up, and the small ones go with it.
func (m *hunting) won(b *crawler) {
	a := m.a
	a.quake = 18
	a.sound("bang", b.x>>8)
	a.sound("fanfare", b.x>>8)
	for range 3 {
		a.burst(b.x>>8, b.y>>8, 16, 640, huntColours(b.k), 3, false)
	}
	a.burst(b.x>>8, b.y>>8, 20, 700, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
	m.boss = nil
	var l []Stack
	switch (m.wave/5 - 1) % 3 {
	case 0:
		l = []Stack{{"chip", 1, 0}, {"wire", 3, 0}}
	case 1:
		l = []Stack{{"battery", 2, 0}, {"gear", 2, 0}}
	default:
		l = []Stack{{"led", 3, 0}, {"magnet", 1, 0}, {"chip", 2, 0}}
	}
	for _, q := range l {
		at := -1
		for i := range m.bag {
			if m.bag[i].ID == q.ID {
				at = i
			}
		}
		if at >= 0 {
			m.bag[at].N += q.N
		} else {
			m.bag = append(m.bag, q)
		}
	}
	m.extra += 20
}

func (m *hunting) netR() int { return 30 + 5*m.have[cardNet] + 3*m.w.up("bugs", "net")*b2i(!m.demo) }

// sweep: the net goes once round him.
func (m *hunting) sweep() {
	m.netT--
	from := m.netDir
	m.netDir += 14
	r := m.netR()
	for _, b := range m.bugs {
		if !b.here() || b.shy {
			continue
		}
		dir, d := m.from(b)
		if d > r-4 || mod(dir-from, 256) >= 14 {
			continue
		}
		if n := 2 + m.have[cardNet]/2; b.k == bugLeak || b.large() || b.hp > n {
			m.hit(b, n, dir)
		} else {
			m.caught++
			m.catch(b, 1)
		}
	}
	if m.netT > 0 {
		return
	}
	m.netAt = max(230-34*m.have[cardNet]-24*m.have[cardCoffee], 60)
	if n := m.caught; n > 2 {
		m.score += n * n * 3
		m.say(m.x>>8, m.y>>8-38, num(n)+pick(" at once  +", " 只一网打尽  +")+num(n*n*3), px.Gold[5])
		m.a.sound("cheer", m.x>>8)
		m.a.quake = max(m.a.quake, 4)
	}
}

// ---- they

// rush: how fast one is at the moment, 256 is as usual.
func (m *hunting) rush(b *crawler) int {
	v := 256 + min(m.wave, 40)*6
	if m.rule == 3 {
		v = v * 7 / 5
	}
	for i := range m.have[cardDuck] {
		if q := huntDuckAt[i]; dist(b.x>>8-q[0], b.y>>8-q[1]) < 40 {
			v = v * 128 >> 8
		}
	}
	return v
}

func (m *hunting) crawl(b *crawler) {
	b.t++
	if b.hurt > 0 {
		b.hurt--
	}
	if b.in > 0 {
		b.in--
		return
	}
	b.x, b.y = b.x+b.kx, b.y+b.ky
	b.kx, b.ky = b.kx*205/256, b.ky*205/256
	k := &huntKinds[b.k]
	defer func() {
		b.x, b.y = clamp(b.x, 4<<8, 316<<8), clamp(b.y, huntTop<<8, 177<<8)
		if b.k != bugMoth && b.k != bugLeak && b.k != bugLoop {
			aside(&b.x, &b.y, huntX, huntY, huntRX+k.R/2, huntRY+k.R/2)
		}
	}()
	if m.over > 0 {
		return
	}
	if m.back > 0 { // time runs backwards
		if !b.large() {
			b.x -= px.Cos(b.dir) * 700 >> 14
			b.y -= px.Sin(b.dir) * 700 >> 14
		}
		return
	}
	if b.held > 0 {
		b.held--
		return
	}
	v := k.Speed * m.rush(b) >> 8
	switch b.k {
	case bugMoth:
		m.flutter(b, v)
	case bugLeak:
		m.leak(b, v)
	case bugHeisen, bugGhost:
		m.hide(b, v)
	case bugWorm:
		if !m.follow(b, 8) {
			m.toKernel(b, v, 26)
		}
	case bugLoop:
		if !m.follow(b, 13) {
			m.circle(b, v)
		}
	case bugNull:
		m.toKernel(b, v, 10)
		if b.t%10 == 0 {
			m.prints = append(m.prints, huntPrint{b.x >> 8, b.y >> 8, b.dir, 0})
		}
		to := 256 * b2i(m.have[cardLog] > 0 || b.hurt > 0 || m.inLamp(b.x>>8, b.y>>8))
		b.seen += clamp(to-b.seen, -10, 24)
	case bugQueen:
		m.reign(b, v)
	case bugGold:
		b.dir = 64 + 64*b2i(b.gx < 0) - 64*b2i(b.gx > 0) + px.Sin(b.t*3)*40>>14
		b.x += px.Cos(b.dir) * v >> 14
		b.y += px.Sin(b.dir) * v >> 14
		if b.t%6 == 0 {
			m.a.spit(b.x>>8, b.y>>8, 0, 0, 0, 40, px.Glow[2], px.Glow[1], 1, true)
		}
		if x := b.x >> 8; b.t > 60 && (x < 6 || x > 314) {
			b.off = true
		}
	default:
		sway := 14
		if b.k == bugBeetle {
			sway = 4
		}
		m.toKernel(b, v, sway)
	}
	// a breakpoint
	if b.k != bugMoth && b.k != bugLeak && !b.large() && b.k != bugGold {
		for i := range m.have[cardTrap] * 2 {
			if q := huntTrapAt[i]; m.trap[i] == 0 && dist(b.x>>8-q[0], b.y>>8-q[1]) < 9 {
				m.trap[i] = 420
				b.held = 200
				m.a.sound("tick", q[0])
				m.a.burst(q[0], q[1], 8, 260, []uint8{px.Glow[0], px.Glow[1]}, 1, true)
			}
		}
	}
}

// toKernel: it walks to the kernel, and eats when it is there.
func (m *hunting) toKernel(b *crawler, v, sway int) bool {
	dx, dy := huntX<<8-b.x, huntY<<8-b.y
	r := huntKinds[b.k].R
	ex, ey := dx/(huntRX+r), dy/(huntRY+r)
	if ex*ex+ey*ey <= 258*258 {
		b.dir = veer(b.dir, heading(dx, dy), 9)
		if b.bite++; b.bite >= 70 {
			b.bite = 0
			m.nibble(b)
		}
		return true
	}
	b.dir = veer(b.dir, heading(dx, dy)+px.Sin(b.t*4+b.seed)*sway>>14, 5)
	b.x += px.Cos(b.dir) * v >> 14
	b.y += px.Sin(b.dir) * v >> 14
	return false
}

// nibble: the kernel is bitten.
func (m *hunting) nibble(b *crawler) {
	n := huntKinds[b.k].Bite
	if k := min(n, m.shield); k > 0 {
		m.shield -= k
		n -= k
		m.a.sound("clink", huntX)
	}
	if n == 0 || m.over > 0 {
		return
	}
	m.hp = max(m.hp-n, 0)
	m.hurtT = 34
	m.combo, m.comboT = 0, 0
	m.a.quake = max(m.a.quake, 5)
	m.a.sound("crack", huntX)
	m.a.burst(huntX, huntY-14, 7, 420, []uint8{px.Glow[5], px.Grey[6]}, 1, true)
	if m.hp > 0 {
		return
	}
	if m.have[cardBack] > m.backs {
		m.backs++
		m.hp, m.back = min(3, m.most), 80
		m.a.sound("magic", huntX)
		m.say(huntX, huntY-40, pick("Rolled back", "已回滚"), px.Glow[5])
		return
	}
	m.over = 1
	m.a.quake = 24
	m.a.sound("bang", huntX)
}

// follow: a piece of a worm keeps behind the one before it.
func (m *hunting) follow(b *crawler, gap int) bool {
	if b.lead == nil {
		return false
	}
	if b.lead.off {
		b.lead = nil
		return false
	}
	dx, dy := b.lead.x-b.x, b.lead.y-b.y
	d := max(isqrt(dx*dx+dy*dy), 1)
	if gap <<= 8; d > gap {
		b.x += dx * (d - gap) / d
		b.y += dy * (d - gap) / d
	}
	b.dir = heading(dx, dy)
	return true
}

func (m *hunting) inLamp(x, y int) bool {
	for i := range m.have[cardLamp] {
		if dist(huntLampAt[i][0]-x, huntLampAt[i][1]-y) < 62 {
			return true
		}
	}
	return false
}

// flutter: a moth circles round the next light.
func (m *hunting) flutter(b *crawler, v int) {
	cx, cy, lamp := huntX, huntY-14, false
	near := 1 << 30
	for i := range m.have[cardLamp] {
		if d := dist(huntLampAt[i][0]-b.x>>8, huntLampAt[i][1]-b.y>>8); d < near {
			near, cx, cy, lamp = d, huntLampAt[i][0], huntLampAt[i][1]-10, true
		}
	}
	b.gx += 2
	r := 42 + px.Sin(b.t*3)*9>>14
	if lamp {
		r = 20
	}
	if b.st == 1 { // it dives
		r = 8
	}
	tx, ty := cx<<8+px.Cos(b.gx)*r>>6, cy<<8+px.Sin(b.gx)*r*5/8>>6
	to := heading(tx-b.x, ty-b.y)
	b.dir = veer(b.dir, to, 7)
	b.x += px.Cos(b.dir) * v >> 14
	b.y += px.Sin(b.dir) * v >> 14
	if dist(cx-b.x>>8, cy-b.y>>8) < 64 {
		b.sT++
	}
	switch {
	case lamp && b.sT > 210: // too near
		m.a.sound("zap", cx)
		m.a.burst(cx, cy, 6, 300, []uint8{px.Glow[2], px.Glow[1]}, 1, true)
		m.catch(b, 2)
	case !lamp && b.st == 0 && b.sT > 230:
		b.st, b.sT = 1, 0
	case b.st == 1 && b.sT > 50:
		b.st, b.sT = 0, 0
		m.nibble(b)
	}
}

func (m *hunting) leak(b *crawler, v int) {
	if b.t%52 == 0 && b.size < 24 {
		b.size++
	}
	dx, dy := huntX<<8-b.x, huntY<<8-b.y
	if d := dist(dx, dy) >> 8; d > huntRX+b.size-6 {
		b.dir = heading(dx, dy)
		b.x += px.Cos(b.dir) * v >> 14
		b.y += px.Sin(b.dir) * v >> 14
	} else if b.bite++; b.bite > 120 {
		b.bite = 0
		m.nibble(b)
	}
}

// hide: whoever is looked at stands still and is not there.
func (m *hunting) hide(b *crawler, v int) {
	dir, d := m.from(b)
	b.shy = d < 150 && abs(away(dir, m.dir)) < 46 && m.stun == 0
	b.seen += clamp(256*b2i(!b.shy)-b.seen, -24, 24)
	if b.shy {
		if b.sT++; b.k == bugGhost && b.sT > 200 { // it has had enough of that
			m.vanish(b)
		}
		return
	}
	b.sT = max(b.sT-1, 0)
	m.toKernel(b, v, 18)
}

// vanish: the great one is somewhere else, and has left something behind.
func (m *hunting) vanish(b *crawler) {
	a := m.a
	a.sound("magic", b.x>>8)
	a.burst(b.x>>8, b.y>>8, 14, 420, []uint8{px.Glow[5], px.Glow[3]}, 1, true)
	b.sT, b.bite = 0, 0
	for range 9 {
		q := huntDoors[m.r.N(6)]
		if dist(q[0]-b.x>>8, q[1]-b.y>>8) > 110 {
			b.x, b.y = q[0]<<8, (q[1]+12)<<8
			break
		}
	}
	a.burst(b.x>>8, b.y>>8, 14, 420, []uint8{px.Glow[5], px.Glow[3]}, 1, true)
	n := 0
	for _, q := range m.bugs {
		n += b2i(q.k == bugHeisen && !q.off)
	}
	if n < 3 && b.t > 60 {
		m.spawn(bugHeisen, m.r.N(4), 0)
	}
}

// What the queen does, one after the other.
const (
	queenWalk = iota
	queenLay
	queenAim
	queenRun
	queenDizzy
)

func (m *hunting) reign(b *crawler, v int) {
	b.sT++
	go2 := func(st int) { b.st, b.sT = st, 0 }
	switch b.st {
	case queenWalk: // round the kernel, a little nearer every time
		if b.bite < 2 {
			a := heading(b.x-huntX<<8, (b.y-huntY<<8)*3/2) + 26
			tx, ty := huntX<<8+px.Cos(a)*92>>6, huntY<<8+px.Sin(a)*54>>6
			b.dir = veer(b.dir, heading(tx-b.x, ty-b.y), 3)
			b.x += px.Cos(b.dir) * v >> 14
			b.y += px.Sin(b.dir) * v >> 14
			if b.sT > 170 {
				b.bite++
				go2(queenLay)
			}
			return
		}
		// now she is hungry
		if d := b.bite; m.toKernel(b, v*5/4, 6) || b.sT > 420 {
			if b.sT > 420 || b.gx > 60 {
				if b.sT <= 420 {
					m.nibble(b)
				}
				b.gx, b.bite = 0, 0
				go2(queenLay)
				return
			}
			b.gx, b.bite = b.gx+1, d
		}
	case queenLay:
		if b.sT == 20 || b.sT == 34 || b.sT == 48 {
			q := &crawler{k: bugAnt, hp: 1, x: b.x - px.Cos(b.dir)*20>>6, y: b.y - px.Sin(b.dir)*20>>6, dir: b.dir + 128, seed: m.r.N(256), seen: 256, last: true, held: 26}
			d := b.dir + 128 + m.r.In(-40, 40)
			q.kx, q.ky = px.Cos(d)*300>>14, px.Sin(d)*300>>14
			m.bugs = append(m.bugs, q)
			m.a.sound("pop", b.x>>8)
		}
		if b.sT > 66 {
			go2(queenAim)
		}
	case queenAim:
		if b.sT < 40 {
			b.dir = veer(b.dir, heading(m.x-b.x, m.y-b.y), 6)
		}
		if b.sT == 1 {
			m.a.sound("growl", b.x>>8)
		}
		if b.sT > 58 {
			m.a.sound("charge", b.x>>8)
			go2(queenRun)
		}
	case queenRun:
		b.x += px.Cos(b.dir) * 900 >> 14
		b.y += px.Sin(b.dir) * 900 >> 14
		x, y := b.x>>8, b.y>>8
		if b.sT%3 == 0 {
			m.a.spit(x, y+4, m.a.r.In(-90, 90), -60, 4, 24, px.Grey[4], 0, 2, false)
		}
		if m.stun == 0 && dist(m.x>>8-x, m.y>>8-y) < 20 { // out of the way!
			m.stun = 70
			d := heading(m.x-b.x, m.y-b.y)
			m.kx, m.ky = px.Cos(d)*900>>14, px.Sin(d)*900>>14
			m.a.sound("bonk", x)
			m.a.quake = 8
		}
		dx, dy := (x-huntX)*256/(huntRX+14), (y-huntY)*256/(huntRY+12)
		into := dx*dx+dy*dy < 256*256
		cx, cy := px.Cos(b.dir), px.Sin(b.dir)
		wall := x < 16 && cx < 0 || x > 304 && cx > 0 || y < huntTop+8 && cy < 0 || y > 170 && cy > 0
		if into {
			m.nibble(b)
		}
		if into || wall || b.sT > 74 {
			m.a.quake = 12
			m.a.sound("bang", x)
			b.kx, b.ky = -px.Cos(b.dir)*500>>14, -px.Sin(b.dir)*500>>14
			go2(queenDizzy)
		}
	case queenDizzy:
		if b.sT > 150 {
			go2(queenWalk)
		}
	}
}

// circle: the infinite loop runs round the kernel, and comes nearer all the time.
func (m *hunting) circle(b *crawler, v int) {
	if b.last { // only its head is left
		m.toKernel(b, v*3/4, 30)
		return
	}
	if b.t%9 == 0 && b.sT > 46 {
		b.sT--
	}
	a := heading(b.x-huntX<<8, (b.y-huntY<<8)*3/2) + 18
	tx, ty := huntX<<8+px.Cos(a)*b.sT>>6, huntY<<8+px.Sin(a)*b.sT*2/3>>6
	b.dir = veer(b.dir, heading(tx-b.x, ty-b.y), 6)
	b.x += px.Cos(b.dir) * v >> 14
	b.y += px.Sin(b.dir) * v >> 14
	if b.sT <= 46 {
		if b.bite++; b.bite > 110 {
			b.bite = 0
			m.nibble(b)
		}
	}
}

// apart: they do not stand in each other.
func (m *hunting) apart() {
	for i, b := range m.bugs {
		if !b.here() || b.k == bugLeak || b.k == bugLoop || b.k == bugWorm || b.k == bugMoth {
			continue
		}
		for _, q := range m.bugs[i+1:] {
			if !q.here() || q.k == bugLeak || q.k == bugLoop || q.k == bugWorm || q.k == bugMoth {
				continue
			}
			dx, dy := q.x-b.x, q.y-b.y
			if r := (huntKinds[b.k].R + huntKinds[q.k].R) * 200; abs(dx) < r && abs(dy) < r {
				if dx == 0 && dy == 0 {
					dx = 1 + b.seed
				}
				d := heading(dx, dy)
				px0, py0 := px.Cos(d)*60>>14, px.Sin(d)*60>>14
				if !b.large() {
					b.x, b.y = b.x-px0, b.y-py0
				}
				if !q.large() {
					q.x, q.y = q.x+px0, q.y+py0
				}
			}
		}
	}
}

// helpers: the bins go about, the traps get ready again.
func (m *hunting) helpers() {
	for i := range m.trap {
		if m.trap[i] > 0 {
			m.trap[i]--
		}
	}
	if m.over > 0 {
		return
	}
	for i := range m.bins {
		q := &m.bins[i]
		if q.full > 0 {
			q.full--
			continue
		}
		var to *crawler
		near := 130
		for _, b := range m.bugs {
			if !b.here() || b.k != bugAnt && b.k != bugForklet && b.k != bugFork && b.k != bugLeak {
				continue
			}
			if d := dist(b.x-q.x, b.y-q.y) >> 8; d < near {
				near, to = d, b
			}
		}
		x, y := (120+80*i)<<8, 146<<8
		if to != nil {
			x, y = to.x, to.y
		}
		if d := dist(x-q.x, y-q.y) >> 8; d > 5 {
			q.dir = veer(q.dir, heading(x-q.x, y-q.y), 8)
			q.x += px.Cos(q.dir) * 150 >> 14
			q.y += px.Sin(q.dir) * 150 >> 14
			aside(&q.x, &q.y, huntX, huntY+2, huntRX+8, huntRY+5)
		}
		if to != nil && near < 10 {
			q.full = 100
			m.a.sound("munch", q.x>>8)
			if to.k == bugLeak && to.size > 11 {
				to.size -= 7
			} else {
				m.catch(to, 2)
			}
		}
	}
}

// ---- the robot

func (m *hunting) think() (h huntHands) {
	h.aim = -1
	if m.over > 0 {
		return
	}
	var q *crawler
	most, near := -1<<30, 0
	for _, b := range m.bugs {
		if !b.here() || b.k == bugLoop && !b.last {
			continue
		}
		_, d := m.from(b)
		if d < m.netR()-6 && !b.shy {
			near += 1 + 2*b2i(b.k == bugFork || b.k == bugHeisen || b.large())
		}
		v := -d - dist(b.x>>8-huntX, b.y>>8-huntY)*2 + huntKinds[b.k].Bite*16
		if b.k == bugNull && b.seen < 60 { // he sees no more than anybody else
			v -= 60
		}
		if b.k == bugMoth || b.k == bugLeak {
			v -= 30
		}
		if v > most {
			most, q = v, b
		}
	}
	h.net = near >= 3
	if b := m.boss; b != nil && b.k == bugQueen && (b.st == queenAim && b.sT > 30 || b.st == queenRun) { // out of her way
		d := b.dir + 64
		if away(heading(m.x-b.x, m.y-b.y), b.dir) < 0 {
			d = b.dir - 64
		}
		if dist(m.x-b.x, m.y-b.y)>>8 < 150 {
			h.dx, h.dy = px.Cos(d)>>6, px.Sin(d)>>6
			return
		}
	}
	tx, ty := huntX<<8, 146<<8
	if m.cup[2] > 0 {
		tx, ty = m.cup[0]<<8, m.cup[1]<<8
	}
	if q == nil {
		if dist(tx-m.x, ty-m.y)>>8 > 6 {
			a := heading(tx-m.x, ty-m.y)
			h.dx, h.dy = px.Cos(a)>>6, px.Sin(a)>>6
		}
		return
	}
	a, d := m.from(q)
	if q.k == bugHeisen || q.k == bugGhost {
		switch {
		case !q.shy && d <= huntReach:
			h.slap = true
		case q.shy && d < 26, q.shy && m.t%90 > 40: // turn the back on it
			h.dx, h.dy = -px.Cos(a)>>7, -px.Sin(a)>>7
		case d > 26:
			h.dx, h.dy = px.Cos(a)>>6, px.Sin(a)>>6
		}
		return
	}
	h.slap = d <= huntReach-2
	if d > huntReach-8 {
		// not through the kernel
		if x, y := m.x+px.Cos(a)*24>>6, m.y+px.Sin(a)*24>>6; aside(&x, &y, huntX, huntY+3, huntRX+9, huntRY+6) {
			side := 44
			if away(heading(huntX<<8-m.x, huntY<<8-m.y), a) > 0 {
				side = -44
			}
			a += side
		}
		h.dx, h.dy = px.Cos(a)>>6, px.Sin(a)>>6
	}
	return
}
