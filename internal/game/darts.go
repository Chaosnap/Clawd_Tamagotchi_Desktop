package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Darts: the board, how one gets rid of 301 points, and ten neighbours who all throw in a way of their own.

// ---- the board

// The numbers round the board, from the top to the right.
var dartOrder = [20]int{20, 1, 18, 4, 13, 6, 10, 15, 2, 17, 3, 19, 7, 16, 8, 11, 14, 9, 12, 5}

// dartSin is the sine of k times 18 degrees; 1024 is one.
var dartSin = [20]int{0, 316, 602, 828, 974, 1024, 974, 828, 602, 316, 0, -316, -602, -828, -974, -1024, -974, -828, -602, -316}

// dartAt gives the number, and how often it counts, for a point beside the middle (1/256 of a pixel). turned: how many quarters the
// board hangs turned to the right. Nothing: 0, 0.
func dartAt(x, y, turned int) (n, k int) {
	d := (x>>4)*(x>>4) + (y>>4)*(y>>4)
	in := func(r int) bool { return d < r*r } // 16 is a pixel
	switch {
	case in(40):
		return 25, 2
	case in(88):
		return 25, 1
	case !in(744):
		return 0, 0
	}
	best, at := -1<<60, 0
	for i := range 20 {
		if v := x*dartSin[i] - y*dartSin[(i+5)%20]; v > best {
			best, at = v, i
		}
	}
	k = 1
	if !in(680) {
		k = 2
	} else if !in(392) && in(456) {
		k = 3
	}
	return dartOrder[mod(at-5*turned, 20)], k
}

// dartGoal is a part of the board: the number, and once, twice or three times. 25 twice is the middle.
type dartGoal struct{ n, k int }

func (q dartGoal) worth() int { return q.n * q.k }

func (q dartGoal) String() string {
	switch {
	case q.n == 0:
		return "0"
	case q.n == 25 && q.k == 2:
		return "50"
	case q.k > 1:
		return num(q.k) + "×" + num(q.n)
	}
	return num(q.n)
}

// spot gives the point where one aims for it.
func (q dartGoal) spot(turned int) (x, y int) {
	if q.n == 25 {
		if q.k == 1 {
			return 0, 4 << 8
		}
		return 0, 0
	}
	at := 0
	for i, n := range dartOrder {
		if n == q.n {
			at = (i + 5*turned) % 20
		}
	}
	r := [4]int{0, 9000, 11392, 6784}[q.k]
	return dartSin[at] * r >> 10, -dartSin[(at+5)%20] * r >> 10
}

// dartPlans tells the easiest way to get rid of what is left: whether the last one has to be a double, how many darts he has, what is
// left. cost 0: there is none.
var dartPlans [2][4][181]struct {
	goal dartGoal
	cost int
}

func setDarts() {
	var goals []dartGoal
	for n := range 20 {
		for k := range 3 {
			goals = append(goals, dartGoal{n + 1, k + 1})
		}
	}
	goals = append(goals, dartGoal{25, 1}, dartGoal{25, 2})
	price := func(q dartGoal) int {
		if q.n == 25 {
			return 20 + 6*q.k
		}
		return [4]int{0, 10, 19, 24}[q.k]
	}
	for d := range 2 {
		for n := 1; n <= 3; n++ {
			for left := 1; left <= 180; left++ {
				p := &dartPlans[d][n][left]
				for _, q := range goals {
					c, rest := price(q), left-q.worth()
					switch {
					case rest < 0 || rest > 0 && n == 1 || rest == 0 && d == 1 && q.k != 2:
						continue
					case rest > 0:
						m := dartPlans[d][n-1][rest].cost
						if m == 0 {
							continue
						}
						c += m
					}
					if p.cost == 0 || c < p.cost {
						p.goal, p.cost = q, c
					}
				}
			}
		}
	}
}

// dartRoute lists where one has to hit to finish with the darts that he still has.
func dartRoute(left, darts int, double bool) (l []dartGoal) {
	d := b2i(double)
	for ; darts > 0 && left > 0 && left <= 180 && dartPlans[d][darts][left].cost > 0; darts-- {
		q := dartPlans[d][darts][left].goal
		l = append(l, q)
		left -= q.worth()
	}
	return
}

// dartNext is where a sensible person aims.
func dartNext(left, darts int, double bool, much dartGoal) dartGoal {
	if l := dartRoute(left, darts, double); l != nil {
		return l[0]
	}
	if left > 180 {
		return much
	}
	best, low := dartGoal{20, 1}, 1<<30
	for n := 20; n > 0; n-- { // so that the next three will do
		if rest := left - n; rest > 1 {
			if c := dartPlans[b2i(double)][3][rest].cost; c > 0 && c < low {
				best, low = dartGoal{n, 1}, c
			}
		}
	}
	return best
}

// ---- the neighbours

type dartFoe struct {
	Who                 string
	From                int  // what both begin with
	Double              bool // the last dart has to hit a double
	Spread              int  // how far his darts go astray, 1/256 of a pixel
	Aim                 dartGoal
	Habit               string
	Rule, Hi, Win, Lose Tx // Win: when he wins himself
}

var dartFoes = []dartFoe{
	{"moss", 101, false, 3600, dartGoal{20, 1}, "slow", T("His darts take their time.", "他的飞镖飞得一点也不急。"),
		T("I threw the first one this morning. It should be here soon.", "第一支我今天早上就扔了，应该快到了。"), T("Slow is a direction, too.", "慢，也是一个方向。"), T("Well done. I am still looking at your second dart.", "打得好。我还在看你的第二支。")},
	{"pip", 101, false, 3300, dartGoal{20, 3}, "three", T("Throws all three at once and sorts them out later.", "三支一起扔，回头再说。"),
		T("Three at a time! Saves postage!", "三支一起！省邮费！"), T("Delivered! Delivered! Delivered!", "送到！送到！送到！"), T("Return to sender…", "退回寄件人……")},
	{"pagu", 201, false, 2800, dartGoal{19, 3}, "turn", T("The board is second-hand. It turns a little after every visit.", "靶子是二手的，每扔完一轮就自己转一下。"),
		T("One previous owner. He never said which side is up.", "前主人只有一位。他没说哪边朝上。"), T("The house always wins. It is on my back.", "房子总是赢的。它就在我背上。"), T("I will take a discount on my pride.", "我的面子，打个折吧。")},
	{"fern", 201, false, 2500, dartGoal{20, 3}, "bug", T("A fly walks over the board. Whoever hits it takes off 40 more.", "靶子上有只苍蝇。扎中它，再减 40。"),
		T("Do not mind the fly. I do not mind it either. Much.", "别管那只苍蝇。我也不管。尽量不管。"), T("The fly and I are both very happy.", "苍蝇和我都很高兴。"), T("I was thinking of lunch.", "我刚才在想午饭。")},
	{"otto", 201, false, 2200, dartGoal{18, 3}, "wave", T("They play on his boat. Everything sways with the waves.", "在他船上比。什么都跟着浪晃。"),
		T("Feel the wave. Throw when it breathes out.", "感觉一下浪。等它呼气的时候扔。"), T("The wave did it. I only asked.", "是浪干的，我只是问了它一声。"), T("You float well.", "你浮得不错。")},
	{"lumi", 201, false, 1900, dartGoal{25, 2}, "dark", T("The lamp is off. Only she gives light.", "灯关着，只有她会亮。"),
		T("I shine where it is beautiful. That may not be where it is useful.", "我照好看的地方。不一定是有用的地方。"), T("I saw it first. I was the light.", "我先看见的。我就是那盏灯。"), T("You are quite bright in the dark.", "黑的时候，你还挺亮。")},
	{"kernel", 301, false, 1800, dartGoal{25, 2}, "paw", T("He sweeps a dart off the board. Be quick.", "他会把靶子上的飞镖扒拉下来。动作要快。"),
		T("What hangs can also fall.", "挂着的东西，都可以掉下来。"), T("Gravity and I are on the same team.", "我和重力是一队的。"), T("I let you win. Write that down.", "我让你的。记下来。")},
	{"bolt", 301, false, 1400, dartGoal{20, 3}, "wind", T("His fan is on. The darts drift.", "他的风扇开着，飞镖会偏。"),
		T("Target: found. Fan: on. Reason: dust.", "目标：已找到。风扇：开。理由：有灰。"), T("Result: as expected. Joy: four percent.", "结果：符合预期。喜悦：百分之四。"), T("Recalculating… recalculating… congratulations.", "重新计算……重新计算……恭喜。")},
	{"hoot", 301, true, 1300, dartGoal{20, 3}, "", T("By the book: the last dart has to hit the outer ring.", "按书上来：最后一支必须扎进外圈。"),
		T("The last one goes into the outer ring. It says so in the book. I wrote the book.", "最后一支要进外圈。书上这么写的。书是我写的。"), T("Page 301. The end.", "第三百零一页。完。"), T("There will have to be a new edition.", "看来得出修订版了。")},
	{"null", 301, true, 1150, dartGoal{20, 3}, "blank", T("There are no numbers. The last one still has to hit the outer ring.", "靶子上没有数字。最后一支还是得进外圈。"),
		T("The numbers? I took them down. They were loud.", "数字？我摘了。太吵。"), T("Nothing is my favourite number. I got there first.", "零是我最喜欢的数字。我先到的。"), T("You came to nothing before me. Welcome.", "你比我先归零。欢迎。")},
}

// dartWon tells how many of them he has beaten.
func (w *World) dartWon() (n int) {
	for i := range dartFoes {
		n += b2i(w.Flags["darts:"+dartFoes[i].Who] > 0)
	}
	return
}

func (w *World) dartOpen(i int) bool { return i == 0 || w.Flags["darts:"+dartFoes[i-1].Who] > 0 }

var dartUps = []upgrade{
	{"dart", "u:dartboard", T("Darts", "飞镖"), [3]Tx{T("Steel tips. They stray less.", "钢头的，偏得少一点。"), T("Brass, nicely balanced.", "黄铜的，拿着很稳。"), T("Made of a fallen star. They want to go home.", "流星打的，自己想往靶上飞。")}, [3]int{60, 160, 380}},
	{"calm", "herbtea", T("A steady claw", "稳稳的钳子"), [3]Tx{T("He can hold his breath longer.", "气能屏得久一点。"), T("And his claw sways less.", "钳子也晃得少了。"), T("He was a stone in a former life.", "他上辈子是一块石头。")}, [3]int{50, 140, 320}},
}

// ---- the machine

const (
	dartDuel  uint8 = iota // against a neighbour
	dartAlone              // for practice
	dartParty              // balloons
)

const (
	dpHello uint8 = iota
	dpAim
	dpTell
	dpFoe
	dpOver
)

// dartHit is a dart in the board, beside the middle.
type dartHit struct {
	x, y, n, k, who, t int
	gone               int // ticks since it fell out
}

type dartFly struct {
	who, x0, y0, x, y int // from a point of the picture to one beside the middle
	t, n              int
}

type dartNote struct {
	x, y, t int
	text    string
	col     uint8
}

type dartHands struct {
	mx, my int // the pointer, 1/256 of a pixel; -1: none
	dx, dy int
	hold   bool // draws back and aims; letting go throws
	calm   bool
	next   bool // goes on
}

type darting struct {
	g           *Game
	w           *World
	a           *arena
	info        *gameInfo
	him         puppet
	r           *Rand
	demo, bot   bool
	still, hush bool

	mode, phase uint8
	t, age      int
	no          int
	foe         *dartFoe
	left, from  [2]int
	thrown, sum [2]int // of this visit
	void        [2]bool
	loosed      int // darts that have left the claw in this visit
	lastT       int
	told, hurry bool
	logs        [2][]int
	stuck       []dartHit
	fly         []dartFly
	notes       []dartNote

	x, y, speed    int // where his claw points
	mouse          bool
	pull           int
	breath, amount int // what is left of it; how much his claw sways, 256 is normal
	gasp           int
	want           [2]int // of the robot: where it will hit

	turned, ang int // the board
	wind        int
	bug         [4]int // where the fly is and where it goes
	bugT        int
	paw, pawAt  int
	say         string
	sayT        int
	call        string
	callT       int
	callCol     uint8
	doing       string
	doT, foeHop int
	top, visits int
	won         bool
	stars       int
	party       balloons
	before      int
	bag         []Stack
}

func newDarting(g *Game) Screen {
	return &darting{g: g, w: g.W, a: g.newArena(), info: gameByID("darts")}
}

const dartX, dartY = 160, 71 // the middle of the board

func (m *darting) open(mode uint8, no int) {
	w := m.w
	*m = darting{g: m.g, w: w, a: m.a, info: m.info, mode: mode, no: no, before: w.Best["darts"], breath: 256, amount: 256, hush: true, r: NewRand(uint64(w.Clock.Civ)*131 + uint64(m.g.T))}
	m.him = newPuppet(w.Wear)
	m.him.X, m.him.Y, m.him.Dir = 50<<8, 177<<8, Right
	m.x, m.y = (dartX-20)<<8, (dartY+16)<<8
	m.a.bits = nil
	if mode == dartDuel {
		m.foe = &dartFoes[no]
		m.left = [2]int{m.foe.From, m.foe.From}
	}
	switch m.begin(0); mode {
	case dartDuel:
		m.phase = dpHello
		m.speak(m.foe.Hi, 260)
	case dartParty:
		m.party.open(m)
	}
}

func (m *darting) habit() string {
	if m.foe == nil {
		return ""
	}
	return m.foe.Habit
}

func (m *darting) speak(t Tx, n int) { m.say, m.sayT = t.String(), n }

// Demo lets him play against somebody behind the front.
func (m *darting) Demo() {
	r := NewRand(uint64(m.w.Clock.Civ)*17 + uint64(m.g.T))
	m.open(dartDuel, r.N(min(m.w.dartWon()+3, len(dartFoes))))
	m.demo, m.bot, m.phase, m.sayT = true, true, dpAim, 0
}

func (m *darting) Menu() []menuLine {
	w := m.w
	n := w.dartWon()
	next := pick("everybody beaten", "全都赢过了")
	if n < len(dartFoes) {
		next = pick("next: ", "下一位：") + rivalName(dartFoes[n].Who)
	}
	best := func(id, unit string) string {
		if w.Best[id] == 0 {
			return ""
		}
		return num(w.Best[id]) + unit
	}
	return []menuLine{{"list", pick("Opponents", "对手"), num(n) + "/10  " + next}, {"party", pick("Balloon party", "气球派对"), best("balloons", pick(" points", " 分"))},
		{"alone", pick("Practice", "自己练练"), best("darts", pick(" with three", " 分，三镖"))}, {"shelf", pick("Upgrades", "升级"), ""}}
}

func (m *darting) Choose(id string) bool {
	w := m.w
	switch id {
	case "play":
		m.open(dartDuel, min(w.dartWon(), len(dartFoes)-1))
	case "list":
		m.g.Push(&dartList{m: m, at: min(w.dartWon(), len(dartFoes)-1)})
		m.g.Sound("page")
		return false
	case "party":
		m.open(dartParty, 0)
	case "alone":
		m.open(dartAlone, 0)
	case "shelf":
		m.g.workshelf(m.info, dartUps, "")
		return false
	}
	return true
}

// Run is one sixtieth of a second.
func (m *darting) Run(g *Game, on bool) {
	if g.W != m.w {
		return
	}
	m.a.T++
	if on {
		m.w.meanwhile()
	}
	switch {
	case m.still:
	case m.demo:
		if m.step(m.think()); m.phase == dpOver && m.t > 200 {
			m.Demo()
		}
	case !on:
	default:
		in := g.In
		switch {
		case in.Press(KB) && m.pull > 0: // not yet
			m.pull, m.hush = 0, true
		case in.Press(KMenu) || in.Press(KB) || in.any > 60*300 && !m.bot && m.phase != dpOver:
			m.pause()
		case m.bot:
			m.step(m.think())
		default:
			m.step(m.hands(in))
		}
	}
	m.act()
	if g.Blind || g.skip {
		return
	}
	m.paint()
	if !m.demo {
		m.instruments(on)
	}
}

func (m *darting) hands(in *Input) (h dartHands) {
	h.mx, h.my = -1, -1
	if h.dx, h.dy = in.Dir(); h.dx != 0 || h.dy != 0 {
		m.mouse = false
	} else if in.MIn && (in.MMoved || in.MHit != 0) {
		m.mouse = true
	}
	if m.mouse && in.MIn {
		h.mx, h.my = in.MX<<7, in.MY<<7
	}
	h.hold = in.Is(KA) || in.MIn && in.MHeld&1 != 0
	h.next = in.Press(KA) || in.MIn && in.MHit&1 != 0
	if m.hush { // the key that has chosen the game is still down
		m.hush = h.hold
		h.hold = false
	}
	h.calm = in.Is(KC) || in.MIn && in.MHeld&2 != 0
	return
}

func (m *darting) enter(phase uint8) { m.phase, m.t = phase, 0 }

// begin is the start of a visit: the darts are pulled out.
func (m *darting) begin(who int) {
	m.stuck, m.loosed, m.lastT, m.pull, m.paw, m.told, m.hurry = nil, 0, 0, 0, 0, false, false
	if who == 0 {
		m.enter(dpAim)
		m.fresh(0)
		m.want = [2]int{m.r.In(-1500, 1500), m.r.In(-1500, 1500)}
	} else {
		m.enter(dpFoe)
	}
	m.breeze()
	if m.habit() == "bug" && m.bugT <= 0 {
		m.bug = [4]int{m.r.In(-30, 30) << 8, m.r.In(-30, 30) << 8, 0, 0}
		m.bugT = 1
	}
}

func (m *darting) fresh(who int) {
	m.from[who], m.thrown[who], m.sum[who], m.void[who] = m.left[who], 0, 0, false
}

func (m *darting) breeze() {
	if m.habit() == "wind" {
		m.wind = m.r.In(3, 10) * (m.r.N(2)*2 - 1)
	}
}

// sway tells where the claw really points at a moment.
func (m *darting) sway(age int) (x, y int) {
	x = (px.Sin(age*5/4) + px.Sin(age*11/4+40)/2) * 14
	y = (px.Sin(age*7/4+64) + px.Sin(age*3+90)/2) * 12
	k := m.amount
	if m.mode == dartParty {
		k /= 2
	}
	return x * k >> 16, y * k >> 16 // about five pixels
}

// ring is how exactly he throws after so many ticks; it breathes in and out.
func (m *darting) ring(pull int) int {
	k := abs(42-pull%84) * 256 / 42
	up := m.w.up("darts", "dart")
	if m.demo || m.bot {
		up = 1
	}
	return 700 - up*110 + (3100-up*300)*k*k>>16
}

// rock is how far the waves have pushed the room to the right, 1/256 of a pixel.
func (m *darting) rock(age int) int {
	if m.habit() != "wave" {
		return 0
	}
	return px.Sin(age) * 7 >> 6
}

func (m *darting) step(h dartHands) {
	m.t++
	m.age++
	for _, p := range []*int{&m.sayT, &m.callT, &m.doT, &m.foeHop, &m.gasp} {
		if *p > 0 {
			*p--
		}
	}
	for i := range m.stuck {
		q := &m.stuck[i]
		q.t++
		if q.gone > 0 {
			q.gone++
		}
	}
	n := 0
	for _, q := range m.notes {
		if q.t++; q.t < 64 {
			m.notes[n] = q
			n++
		}
	}
	m.notes = m.notes[:n]
	m.a.moveBits(func(x, y int) bool { return y > 176 })
	if d := m.turned*64 - m.ang; d != 0 {
		m.ang += min(d, 3)
	}
	m.aim(h)
	if m.mode == dartParty {
		m.party.step(m, h)
		return
	}
	m.flights()
	m.walkBug()
	if m.paw >= 230 && m.phase != dpAim { // too late, it goes away again
		m.paw = max(m.paw+1, 331)
	}
	switch m.phase {
	case dpHello:
		if h.next && m.t > 12 || m.t > 250 {
			m.sayT = min(m.sayT, 8)
			m.enter(dpAim)
			m.hush = true
		}
	case dpAim:
		m.release(h)
		if m.habit() == "paw" {
			m.reach()
		}
		if m.flying(0) == 0 && (m.thrown[0] == 3 || m.void[0]) {
			m.tally(0, true)
			m.enter(dpTell)
		}
	case dpTell:
		if wait := 62 + 50*b2i(m.sum[0] >= 100); m.t > wait || h.next && m.t > 20 {
			m.swing()
			if m.mode == dartAlone {
				m.begin(0)
			} else {
				m.begin(1)
			}
			m.hush = h.hold
		}
	case dpFoe:
		m.foeTurn(h)
	case dpOver:
		if m.won && m.t%26 == 1 && m.t < 150 {
			m.a.burst(m.r.In(100, 220), m.r.In(20, 90), 18, 620, []uint8{px.Glow[2], px.Glow[5], px.Glow[8], px.Glow[4]}, 2, true)
			m.a.sound("burst", dartX)
		}
		if !m.demo && (m.t > 230 || h.next && m.t > 50) {
			m.finish()
		}
	}
}

// swing: the second-hand board turns when a visit is over.
func (m *darting) swing() {
	if m.habit() == "turn" {
		m.turned++
		m.a.sound("reel", dartX)
	}
}

// aim moves his claw.
func (m *darting) aim(h dartHands) {
	switch {
	case h.mx >= 0:
		m.x += (h.mx - m.x) / 5
		m.y += (h.my - m.y) / 5
	case h.dx != 0 || h.dy != 0:
		m.speed = min(m.speed+9, 380)
		v := m.speed
		if h.dx != 0 && h.dy != 0 {
			v = v * 181 >> 8
		}
		m.x, m.y = m.x+h.dx*v, m.y+h.dy*v
	default:
		m.speed = 90
	}
	lo := 98
	hi := 222
	if m.mode == dartParty {
		hi = 312
	}
	m.x, m.y = clamp(m.x, lo<<8, hi<<8), clamp(m.y, 8<<8, 138<<8)
	up := m.w.up("darts", "calm")
	to := 256 - 40*b2i(up > 1) - 40*b2i(up > 2)
	if m.w.Rest < 250 {
		to += 90 // tired
	}
	if m.w.has("calm") {
		to -= 60
	}
	switch {
	case m.gasp > 0:
		to += 160
	case h.calm && m.breath > 0:
		to = 50
		if m.age%(1+min(up, 2)) == 0 {
			m.breath -= 2
		}
		if m.breath <= 0 {
			m.gasp = 110
			m.a.sound("gasp", 60)
		}
	case m.breath < 256:
		m.breath++
	}
	m.amount += (to - m.amount) / 10
}

// point gives the point of the picture where the claw points now.
func (m *darting) point() (x, y int) {
	sx, sy := m.sway(m.age)
	return m.x + sx, m.y + sy
}

func (m *darting) flying(who int) (n int) {
	for _, q := range m.fly {
		n += b2i(q.who == who)
	}
	return
}

// release: he holds the dart back as long as the key is down.
func (m *darting) release(h dartHands) {
	if m.loosed >= 3 || m.void[0] || m.ang != m.turned*64 {
		m.pull = 0
		return
	}
	if h.hold {
		if m.pull == 0 {
			m.a.sound("tick", 60)
		}
		m.pull++
		return
	}
	if m.pull == 0 {
		return
	}
	x, y := m.point()
	r := m.ring(m.pull)
	for {
		dx, dy := m.r.In(-r, r), m.r.In(-r, r)
		if dx*dx+dy*dy <= r*r {
			x, y = x+dx, y+dy
			break
		}
	}
	m.pull = 0
	m.loosed++
	m.doing, m.doT = "dartthrow", 34
	m.want = [2]int{m.r.In(-1500, 1500), m.r.In(-1500, 1500)}
	m.throw(0, 72, 146, x-dartX<<8-m.rock(m.age), y-dartY<<8, 15)
}

// throw lets a dart fly; x and y beside the middle of the board.
func (m *darting) throw(who, x0, y0, x, y, n int) {
	m.fly = append(m.fly, dartFly{who, x0, y0, x + m.wind<<8, y, 0, n})
	if n < 100 {
		m.a.sound("swish", x0)
	}
}

func (m *darting) flights() {
	l := m.fly
	m.fly = nil
	for _, q := range l {
		if q.t++; q.t < q.n {
			m.fly = append(m.fly, q)
			continue
		}
		m.landed(q)
	}
}

func (m *darting) landed(q dartFly) {
	if m.phase == dpOver {
		return
	}
	n, k := dartAt(q.x, q.y, m.turned)
	v, who := n*k, q.who
	m.stuck = append(m.stuck, dartHit{x: q.x, y: q.y, n: n, k: k, who: who})
	m.thrown[who]++
	X, Y := q.x>>8+dartX, q.y>>8+dartY
	if m.void[who] {
		return
	}
	col := px.Wood[8]
	switch {
	case v == 0:
		m.a.sound("knock", X)
		col = px.Grey[5]
	case n == 25:
		m.a.sound("bell", X)
		col = px.Gold[5]
	case k == 3:
		m.a.sound("pluck12", X)
		col = px.Gold[5]
	case k == 2:
		m.a.sound("pluck7", X)
		col = px.Gold[5]
	default:
		m.a.sound("chop", X)
	}
	text := num(v)
	if k > 1 {
		text = dartGoal{n, k}.String() + "  " + text
		m.a.burst(X, Y, 5+2*k, 260, []uint8{px.Glow[2], px.Glow[3]}, 1, true)
	}
	m.note(X, Y, text, col)
	if who == 0 && k == 3 && !m.demo {
		m.doing, m.doT = "happy", 50
	}
	if m.mode == dartAlone {
		m.sum[0] += v
		return
	}
	if m.bugT > 0 && dist(q.x-m.bug[0], q.y-m.bug[1]) < 1150 { // the fly
		m.bugT = -200
		m.a.sound("pop", X)
		if v < m.left[who]-41 {
			v += 40
			m.note(X, Y-14, pick("the fly  40", "苍蝇  40"), px.Pink[4])
		}
		if m.foe.Who == "fern" && m.sayT == 0 {
			m.speak(T("It has moved.", "它搬家了。"), 110)
		}
	}
	m.sum[who] += v
	left := m.left[who] - v
	switch {
	case left == 0 && (!m.foe.Double || k == 2):
		m.left[who] = 0
		m.tally(who, true)
		m.over(who == 0)
		return
	case left <= 0 || m.foe.Double && left == 1:
		m.void[who] = true
		m.left[who], m.sum[who] = m.from[who], 0
		m.note(X, Y-14, pick("too much", "过头了"), px.Red[5])
		m.a.sound("no", X)
		if who == 0 {
			m.doing, m.doT = "facepalm", 60
		}
	default:
		m.left[who] = left
	}
	if who == 1 && m.foe.Habit == "slow" && (m.thrown[1] == 3 || m.void[1]) { // somebody else is throwing already
		m.tally(1, false)
	}
}

func (m *darting) note(x, y int, s string, col uint8) {
	m.notes = append(m.notes, dartNote{x, y, 0, s, col})
}

// tally writes the sum of a visit on the slate.
func (m *darting) tally(who int, loud bool) {
	n := m.sum[who]
	m.logs[who] = append(m.logs[who], n)
	if who == 0 {
		m.visits++
		m.top = max(m.top, n)
	}
	if !loud {
		return
	}
	if m.callT, m.call, m.callCol = 70, num(n), px.Wood[8]; n >= 100 {
		m.callT, m.callCol = 120, px.Gold[5]
		m.a.sound("cheer", dartX)
		if who == 0 {
			m.doing, m.doT = "cheer", 100
			m.a.burst(dartX, dartY, 26, 640, []uint8{px.Glow[2], px.Glow[8], px.Glow[5]}, 2, true)
		} else {
			m.foeHop = 60
		}
	}
	if n == 180 {
		m.a.sound("fanfare", dartX)
		m.a.quake = 12
	}
}

// over: somebody has got rid of everything.
func (m *darting) over(he bool) {
	m.won = he
	m.fly = nil
	m.enter(dpOver)
	if m.call, m.callCol, m.callT = pick("Won!", "赢了！"), px.Gold[5], 230; !he {
		m.call, m.callCol = pick("Next time", "下次吧"), px.Wood[8]
	}
	if he {
		m.a.sound("fanfare", dartX)
		m.doing, m.doT = "cheer", 230
		m.speak(m.foe.Lose, 230)
		m.stars = 1 + b2i(m.left[1]*4 >= m.foe.From) + b2i(m.left[1]*2 >= m.foe.From)
	} else {
		m.a.sound("back", dartX)
		m.doing, m.doT = "bow", 60
		m.speak(m.foe.Win, 230)
	}
}

// foeTurn: the other one throws.
func (m *darting) foeTurn(h dartHands) {
	f := m.foe
	if m.loosed == 0 {
		if m.flying(1) > 0 { // the last ones are still on their way
			m.t = 0
			return
		}
		if m.t < 34 || m.ang != m.turned*64 {
			return
		}
		m.fresh(1)
	}
	wait, fly := 48, 15
	switch f.Habit {
	case "three":
		wait = 5
	case "slow":
		wait, fly = 40, 420
	}
	m.hurry = m.hurry || h.next // yes, yes
	if m.loosed < 3 && !m.void[1] && (m.loosed == 0 || m.hurry || m.t-m.lastT >= wait && (f.Habit == "slow" || f.Habit == "three" || m.flying(1) == 0)) {
		m.foeHop = 16
		m.lastT = m.t
		m.foeThrow(fly + m.loosed*24*b2i(f.Habit == "slow"))
		m.loosed++
		return
	}
	if f.Habit == "slow" {
		if m.loosed == 3 && m.t-m.lastT > 50 {
			m.begin(0)
		}
		return
	}
	if m.flying(1) == 0 && (m.thrown[1] == 3 || m.void[1]) {
		if !m.told { // the pause before the darts are pulled out
			m.told, m.lastT = true, m.t
			m.tally(1, true)
		}
		if n := m.t - m.lastT; n > 60 || h.next && n > 12 {
			m.swing()
			m.begin(0)
			m.hush = h.hold
		}
	}
}

func (m *darting) foeThrow(n int) {
	f := m.foe
	left := m.left[1]
	q := dartNext(left, 3-m.loosed, f.Double, f.Aim)
	x, y := q.spot(m.turned)
	if f.Habit == "bug" && m.bugT > 0 && left > 90 && m.r.P(40) { // he cannot help it
		x, y = m.bug[0], m.bug[1]
	}
	s := f.Spread
	if f.Habit == "wind" && len(m.logs[1])*3+m.loosed == m.r.N(5)+3 {
		s *= 6 // recalculating
	}
	off := func() int { return m.r.In(-s, s) + m.r.In(-s, s) + m.r.In(-s, s) }
	x0, y0 := 256, 150
	if f.Who == "lumi" {
		x0, y0 = m.moth()
	}
	m.throw(1, x0, y0, x+off()-m.wind<<8, y+off(), n)
}

// walkBug: the fly goes here and there.
func (m *darting) walkBug() {
	b := &m.bug
	switch {
	case m.habit() != "bug" || m.bugT == 0:
		return
	case m.bugT < 0:
		if m.bugT++; m.bugT == 0 {
			m.bugT = 1
		}
		return
	}
	if m.bugT++; m.bugT%70 == 2 {
		b[2], b[3] = m.r.In(-38, 38)<<8, m.r.In(-38, 38)<<8
	}
	if m.bugT%70 < 40 {
		b[0], b[1] = b[0]+clamp((b[2]-b[0])/12, -150, 150), b[1]+clamp((b[3]-b[1])/12, -150, 150)
	}
}

// reach: the paw comes down and takes the best dart.
func (m *darting) reach() {
	if len(m.stuck) == 0 {
		return
	}
	if m.paw++; m.paw == 230 {
		best := -1
		for i := range m.stuck {
			if q := &m.stuck[i]; q.who == 0 && q.gone == 0 && (best < 0 || q.n*q.k > m.stuck[best].n*m.stuck[best].k) {
				best = i
			}
		}
		m.pawAt = best
		m.a.sound("meow", dartX)
	}
	if m.paw == 330 && !m.void[0] && m.pawAt >= 0 {
		q := &m.stuck[m.pawAt]
		q.gone = 1
		m.left[0] += q.n * q.k
		m.sum[0] -= q.n * q.k
		m.a.sound("tick", dartX)
		m.note(q.x>>8+dartX, q.y>>8+dartY, "-"+num(q.n*q.k), px.Red[5])
		m.doing, m.doT = "shock", 50
	}
}

// moth: where Lumi is.
func (m *darting) moth() (x, y int) {
	k := 40
	if m.phase == dpHello || m.phase == dpOver {
		return 232 + px.Sin(m.age)*8>>14, 100 + px.Cos(m.age*2)*5>>14
	}
	return dartX + (px.Sin(m.age*2/3)*k+px.Sin(m.age*3/2)*9)>>14, dartY + (px.Cos(m.age)*k*3/4+px.Sin(m.age*5/2)*6)>>14
}

// ---- the robot

func (m *darting) think() (h dartHands) {
	h.mx, h.my = -1, -1
	m.hush = false
	if m.mode == dartParty {
		return m.party.think(m)
	}
	if m.phase != dpAim || m.loosed >= 3 {
		h.next = m.phase == dpHello && m.t > 100
		return
	}
	left, double, much := 501, false, dartGoal{20, 3}
	if m.foe != nil {
		left, double = m.left[0], m.foe.Double
	}
	x, y := dartNext(left, 3-m.loosed+m.flying(0), double, much).spot(m.turned)
	if m.flying(0) > 0 || m.thrown[0] < m.loosed {
		return
	}
	at := m.age + 1 + clamp(42-m.pull, 0, 42)
	sx, sy := m.sway(at)
	x, y = x+dartX<<8+m.rock(at)-sx-m.wind<<8+m.want[0], y+dartY<<8-sy+m.want[1]
	dx, dy := x-m.x, y-m.y
	m.x, m.y = m.x+clamp(dx/7, -420, 420), m.y+clamp(dy/7, -420, 420)
	h.hold = m.pull > 0 && m.pull < 42 || m.pull == 0 && m.t > 24 && abs(dx)+abs(dy) < 1200
	return
}

// act moves him.
func (m *darting) act() {
	clip := m.doing
	switch {
	case m.doT > 0:
	case m.pull > 0:
		clip = "dartpull"
	case m.mode == dartParty && m.party.darts > 0, m.phase == dpAim && m.loosed < 3 && m.mode != dartParty:
		clip = "dartaim"
	case m.phase == dpFoe && m.t/300%2 == 1:
		clip = "lookr"
	default:
		clip = "idle"
	}
	m.him.o = m.w.Wear
	m.him.act(m.a, clip, 0)
}

// ---- the end

func (m *darting) pause() {
	g := m.g
	l := []option{{id: "on", icon: "coffee", text: pick("Go on", "继续"), do: func() { m.hush = true }}, {id: "again", icon: "clock", text: pick("From the beginning", "从头来"), do: func() { m.open(m.mode, m.no) }}}
	if m.mode == dartDuel {
		l = append(l, option{id: "list", icon: "letter", text: pick("Somebody else", "换个对手"), do: func() { g.Push(&dartList{m: m, at: m.no}) }})
	}
	l = append(l, option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
		g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
	}}, option{id: "stop", icon: "feather", text: pick("Put the darts away", "收起飞镖"), do: m.finish})
	g.sheet("darting", pick("A breath", "歇口气"), nil, l...).esc = func() { m.hush = true }
}

// finish: what the match has brought.
func (m *darting) finish() {
	w := m.w
	m.still = true
	menu := func() { m.g.front(m.info, m) }
	again := func() { m.open(m.mode, m.no) }
	if m.mode == dartParty {
		m.party.finish(m, again, menu)
		return
	}
	if m.visits == 0 {
		menu()
		return
	}
	pay, word := 0, pick("Practice. The wall has learned a lot, too.", "练习。墙也学到了不少。")
	if m.mode == dartDuel {
		key := "darts:" + m.foe.Who
		who := rivalName(m.foe.Who)
		if f := w.folkOf(m.foe.Who); f != nil && w.day(key) == 1 {
			w.befriend(f, 2)
		}
		switch {
		case m.won:
			if pay = 4 + 3*m.stars; w.Flags[key] == 0 {
				pay += 16 + 8*m.no
				if w.gain(8); m.no == len(dartFoes)-1 {
					w.give("u:trophy", 1, 0)
				}
				again = func() { m.Choose("play") }
			}
			w.Flags[key] = max(w.Flags[key], m.stars)
			word = pick("Won against "+who+", who still had "+num(m.left[1])+".", "赢了"+who+"，对方还剩 "+num(m.left[1])+" 分。")
		case m.phase == dpOver:
			pay = 3
			word = pick(who+" was faster. "+num(m.left[0])+" were left.", who+"先归零了。还差 "+num(m.left[0])+" 分。")
		default:
			word = pick("Broken off. The darts say nothing.", "没打完。飞镖没说什么。")
		}
		m.bag = append(m.bag, w.tokens(2+3*b2i(m.won)+m.no/2*b2i(m.won))...)
	}
	v := w.reckon(m.info, m.top, pay, m.bag, word, again)
	v.menu = menu
}
