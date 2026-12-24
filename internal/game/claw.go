package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The claw machine. The soft toys are round and really lie on each other, the claw hangs on a rope and swings, and what it holds slips
// a little with every jolt. The better it has been gripped in the middle, the longer it holds.

// id, how heavy, how rare, what is to be said about it.
const plushText = `
bear|20|0|Stuffed with cotton and patience.|里面填的是棉花，还有耐心。
bunny|10|0|One ear is longer. It hears more with that one.|一只耳朵长一点，那只听得更清楚。
cat|15|0|Looks past everybody. Very lifelike.|看谁都不正眼，做得很像。
dog|15|0|It has already forgiven him for the claw.|它已经原谅那只爪子了。
panda|25|0|Black, white, and round about it.|黑的，白的，剩下都是圆的。
fox|15|0|Looks as if it had planned all of this.|一脸“我早就算好了”的样子。
pig|25|0|It lay at the very bottom and did not mind.|一直压在最底下，它不介意。
frog|5|0|Fern says they are not related.|阿蕨说不是亲戚。
penguin|15|0|Dressed for the occasion.|穿得很正式，像是知道今天要出门。
duck|5|0|A good listener. Above all with bugs.|很会听人说话，尤其是讲 bug 的时候。
koala|15|1|Strictly speaking it held on to the claw.|严格来说，是它抱住了爪子。
tiger|20|1|The stripes are sewn on. The pride is real.|条纹是缝上去的，骄傲是真的。
sheep|10|1|Counting sheep: one. Good night.|数羊：一只。晚安。
owl|10|1|Hoot wants to know what it reads.|胡特想知道它平时看什么书。
octopus|20|1|Eight arms, and still it had to be fetched.|八只手，还是等着别人来抱。
whale|35|1|The heaviest pound of cotton in town.|全镇最沉的一斤棉花。
ghost|0|1|Weighs nothing. Null denies everything.|没有重量。空空说不是他。
snail|25|1|It came up slowly, and with dignity.|上来得很慢，很体面。
shark|30|2|Bites only those who hug it wrongly.|抱的姿势不对才咬人。
hedgehog|15|2|The spines are soft. Do not tell anyone.|刺是软的，别说出去。
robot|35|2|Bolt has saluted it.|螺丝对它敬了个礼。
dragon|30|3|It breathes lint.|会喷火，喷出来的是线头。
unicorn|15|3|It lay among all the others. So there are some.|就混在一堆玩偶里。所以说，是有的。
clawd|40|3|He looks at it for a long time. It looks back.|他看了它很久。它也看着他。
`

type plushy struct {
	ID           string
	Weight, Rare int
	Note         Tx
}

func (p *plushy) name() Tx { return Furnitures["plush_"+p.ID].Name }

var plushies []plushy

func setPlush() {
	for _, l := range strings.Split(strings.TrimSpace(plushText), "\n") {
		f := strings.Split(l, "|")
		p := plushy{ID: f[0], Note: T(f[3], f[4])}
		p.Weight, _ = strconv.Atoi(f[1])
		p.Rare, _ = strconv.Atoi(f[2])
		plushies = append(plushies, p)
	}
}

// hugged tells how many different ones he has won.
func (w *World) hugged() (n int) {
	for i := range plushies {
		n += b2i(w.Flags["plush:"+plushies[i].ID] > 0)
	}
	return
}

var clawUps = []upgrade{
	{"grip", "magnet", T("A new spring", "新弹簧"), [3]Tx{T("The claw holds a little tighter.", "爪子抓得紧一点。"), T("Tighter still. Null pretends not to have noticed.", "再紧一点。空空假装没看见。"), T("From a garage door. It means it.", "车库门上拆下来的，它是认真的。")}, [3]int{80, 200, 450}},
	{"line", "led", T("A pointer", "激光笔"), [3]Tx{T("A red line shows where the claw hangs.", "一条红线，指着爪子正下方。"), T("It turns green above the middle of a toy.", "正对着玩偶中间时，会变成绿色。"), T("Its weight calms the claw. It swings less.", "加了配重，爪子晃得没那么久了。")}, [3]int{50, 140, 320}},
}

// ---- what lies in the case

const (
	toyR      = 2360 // 1/256 of a pixel
	clawRail  = 33 << 8
	clawFloor = 149 << 8
	clawUp    = 6 << 8 // the rope when the claw is up
	clawHome  = 84 << 8
	chuteX    = 57 << 8 // its wall
	chuteTop  = 88 << 8
	toyNull   = -1 // he himself, pretending
	toyCat    = -2
)

type toy struct {
	k      int // which of the plushies
	x, y   int
	ox, oy int // where it was before
	hx, hy int // where it was when it last went anywhere
	a      int // how it is turned, 65536 is the whole circle
	held   bool
	rest   int  // ticks that it has not moved
	out    int  // ticks since it fell into the chute
	near   bool // it touches another one
}

func (q *toy) asleep() bool { return q.rest > 40 }

const (
	cwIdle  uint8 = iota // waits for a coin
	cwAim                // can be moved
	cwDrop               // goes down
	cwGrip               // closes
	cwLift               // goes up
	cwCarry              // to the chute
	cwOpen               // lets go
	cwBack               // to where it began
	cwPrize              // something has come out
)

type clawHands struct {
	dx   int
	act  bool
	stop bool
}

type clawing struct {
	g           *Game
	w           *World
	a           *arena
	info        *gameInfo
	him         puppet
	r           *Rand
	demo, bot   bool
	still, hush bool

	st     uint8
	t, age int
	toys   []toy
	tx, tv int // the trolley: where it is and how fast it goes
	s, sv  int // how far the claw hangs aside of it, and how fast it swings
	l      int // the rope
	shut   int // 0 open, 48 closed
	got    int // the toy in the claw, -1: none
	gx, gy int // where it hangs, seen from the claw
	hold   int // how much more it bears
	wear   int
	left   int // time
	goal   int // the toy that the robot wants
	won    int // the kind on the card
	lean   int // where the stick points
	rear   [][4]int
	fresh  bool
	say    string
	sayT   int
	nullT  int // he is there to say something
	doing  string
	doT    int
	tries  int
	near   int
	before int
	coin   int // ticks since one was thrown in
	bag    []Stack
	pics   map[int]*px.Pic
}

func newClawing(g *Game) Screen {
	return &clawing{g: g, w: g.W, a: g.newArena(), info: gameByID("claw"), pics: map[int]*px.Pic{}}
}

func (m *clawing) open() {
	w := m.w
	*m = clawing{g: m.g, w: w, a: m.a, info: m.info, pics: m.pics, before: w.Best["claw"], got: -1, goal: -1, tx: clawHome, l: clawUp, hush: true, r: NewRand(uint64(w.Clock.Civ)*71 + uint64(m.g.T))}
	m.him = newPuppet(w.Wear)
	m.him.X, m.him.Y, m.him.Dir = 231<<8, 179<<8, Away
	m.a.bits = nil
	m.fill()
}

// fill puts in what is there today. What has been won today is missing, and when little is left Null brings more.
func (m *clawing) fill() {
	w := m.w
	for {
		r := NewRand(uint64(w.Seed)*13 + uint64(w.Clock.Day())*977 + uint64(w.Daily["claw:round"])*31 + 5)
		var pool, fresh, l []int
		for i := range plushies {
			p := &plushies[i]
			for range [4]int{9, 5, 2, 1}[p.Rare] {
				pool = append(pool, i)
			}
			if w.Flags["plush:"+p.ID] <= w.Daily["claw:"+p.ID] {
				for range 4 - p.Rare {
					fresh = append(fresh, i)
				}
			}
		}
		for i := range 32 {
			if i < 3 && len(fresh) > 0 {
				l = append(l, One(r, fresh))
			} else {
				l = append(l, One(r, pool))
			}
		}
		gone := map[int]int{}
		m.toys = m.toys[:0]
		for _, i := range r.shuffle(len(l)) {
			k := l[i]
			if gone[k]++; gone[k] > w.Daily["claw:"+plushies[k].ID] {
				m.toys = append(m.toys, toy{k: k})
			}
		}
		if len(m.toys) >= 12 {
			if w.Daily["claw:guest"] == 0 && r.P(30) {
				m.toys = append(m.toys, toy{k: -1 - r.N(2)})
			}
			for i := range m.toys {
				q := &m.toys[i]
				q.x, q.y = (70+i%13*18+r.In(-3, 3))<<8, (138-i/13*19)<<8
				q.a = r.In(-26, 26) << 8
				if r.P(25) {
					q.a = r.N(65536)
				}
				q.ox, q.oy = q.x, q.y
			}
			break
		}
		w.Daily["claw:round"]++
		for i := range plushies {
			delete(w.Daily, "claw:"+plushies[i].ID)
		}
	}
	for range 260 {
		m.fall()
	}
	r := NewRand(uint64(w.Clock.Day())*31 + 9)
	m.rear = m.rear[:0]
	for i := range 28 {
		m.rear = append(m.rear, [4]int{r.N(len(plushies) - 1), 68 + i%14*18 + r.In(-3, 3), 134 - i/14*15 + r.In(-3, 3), r.In(-10, 10)})
	}
}

// fall moves the soft toys: every one is a ball that remembers where it was.
func (m *clawing) fall() {
	for i := range m.toys {
		q := &m.toys[i]
		switch {
		case q.held:
			continue
		case q.out > 0:
			q.out++
			q.y += min(200+q.out*40, 1000)
			continue
		case q.asleep():
			q.ox, q.oy = q.x, q.y
			continue
		}
		vx, vy := (q.x-q.ox)*248/256, (q.y-q.oy)*252/256+26
		q.ox, q.oy = q.x, q.y
		q.x, q.y = q.x+clamp(vx, -1400, 1400), q.y+clamp(vy, -1400, 1400)
	}
	for range 5 {
		m.part()
		m.fingers()
		for i := range m.toys {
			m.toys[i].bounds()
		}
	}
	for i := range m.toys {
		q := &m.toys[i]
		if q.held || q.out > 0 || q.asleep() {
			continue
		}
		dx, dy := q.x-q.ox, q.y-q.oy
		q.a += dx * 4
		if q.y >= clawFloor-toyR-64 { // it rubs
			q.ox += dx / 5
		} else if q.near {
			q.ox, q.oy = q.ox+dx/8, q.oy+dy/8
		}
		q.near = false
		if q.rest++; abs(q.x-q.hx)+abs(q.y-q.hy) > 400 { // trembling does not count
			q.hx, q.hy, q.rest = q.x, q.y, 0
		}
		if q.x < chuteX && q.y > 118<<8 {
			q.out = 1
			m.a.sound("splat", 35)
		}
	}
}

// part pushes those apart who are in each other.
func (m *clawing) part() {
	for i := range m.toys {
		p := &m.toys[i]
		for j := i + 1; j < len(m.toys); j++ {
			q := &m.toys[j]
			dx, dy := q.x-p.x, q.y-p.y
			if p.out+q.out > 0 || p.asleep() && q.asleep() || abs(dx) >= 2*toyR || abs(dy) >= 2*toyR {
				continue
			}
			d2 := dx*dx + dy*dy
			if d2 >= 4*toyR*toyR {
				continue
			}
			d := max(isqrt(d2), 1)
			k := 2*toyR - d
			p.near, q.near = true, true
			if k < 40 {
				continue
			}
			a, b := k/2, k/2
			switch {
			case p.held || p.asleep() && k < 260:
				a, b = 0, k
			case q.held || q.asleep() && k < 260:
				a, b = k, 0
			default:
				if p.asleep() {
					p.rest = 0
				}
				if q.asleep() {
					q.rest = 0
				}
			}
			p.x, p.y = p.x-dx*a/d, p.y-dy*a/d
			q.x, q.y = q.x+dx*b/d, q.y+dy*b/d
		}
	}
}

func (q *toy) bounds() {
	if q.held || q.out > 0 {
		return
	}
	if q.y > chuteTop { // beside the wall of the chute
		if q.x >= chuteX {
			q.x = max(q.x, chuteX+2<<8+toyR)
		} else {
			q.x = min(q.x, chuteX-toyR)
		}
	} else if dx, dy := q.x-chuteX, q.y-chuteTop; dx*dx+dy*dy < toyR*toyR { // on its edge
		if dx == 0 {
			dx = 1
		}
		d := max(isqrt(dx*dx+dy*dy), 1)
		q.x, q.y = q.x+dx*(toyR-d)/d, q.y+dy*(toyR-d)/d
	}
	q.x = clamp(q.x, 12<<8+toyR, 307<<8-toyR)
	if q.x > chuteX {
		q.y = min(q.y, clawFloor-toyR)
	}
}

// ---- the claw

func (m *clawing) at() (x, y int) { return m.tx + m.s, clawRail + m.l }

// fingers push whatever is in their way.
func (m *clawing) fingers() {
	if m.st != cwDrop && m.st != cwGrip {
		return
	}
	x, y := m.at()
	y += 23 << 8
	d := [4]int{10, 8, 5, 2}[min(m.shut/16, 3)] << 8
	for side := -1; side < 2; side += 2 {
		for i := range m.toys {
			q := &m.toys[i]
			dx, dy := q.x-x-side*d, q.y-y
			if q.held || q.out > 0 || abs(dx) >= toyR || abs(dy) >= toyR || dx*dx+dy*dy >= toyR*toyR {
				continue
			}
			n := max(isqrt(dx*dx+dy*dy), 1)
			q.x, q.y = q.x+dx*(toyR-n)/n/2, q.y+dy*(toyR-n)/n/4
			q.rest = 0
		}
	}
}

func (m *clawing) enter(st uint8) { m.st, m.t = st, 0 }

func (m *clawing) step(h clawHands) {
	m.t++
	m.age++
	for _, p := range []*int{&m.sayT, &m.nullT, &m.doT, &m.coin} {
		if *p > 0 {
			*p--
		}
	}
	m.lean = h.dx
	m.a.moveBits(nil)
	m.swing(h)
	m.fall()
	if m.got >= 0 {
		q := &m.toys[m.got]
		x, y := m.at()
		m.gx -= sgn(m.gx) * min(abs(m.gx), 24)
		q.x, q.y = x+m.gx, y+m.gy
		q.ox, q.oy = q.x-m.tv-m.sv, q.y
		if m.wear += abs(m.sv); m.hold-m.wear>>8 < 0 {
			m.lose()
		}
	}
	for i := range m.toys {
		if m.toys[i].out > 46 {
			m.win(i)
			break
		}
	}
	switch m.st {
	case cwIdle:
		if h.act && m.t > 12 {
			m.insert()
		}
	case cwAim:
		if m.left--; h.act && m.t > 8 || m.left <= 0 {
			m.enter(cwDrop)
			for i := range m.toys {
				m.toys[i].rest = 0
			}
			m.a.sound("reel", m.tx>>8)
		}
	case cwDrop:
		if m.l += 400; h.act && m.t > 6 || m.touches() {
			m.enter(cwGrip)
			m.a.sound("clink", m.tx>>8)
		}
	case cwGrip:
		most := 48
		if m.below() >= 0 {
			most = 17
		}
		if m.shut = min(m.shut+1, most); m.t > 34 {
			m.grip()
			m.enter(cwLift)
			m.a.sound("reel", m.tx>>8)
		}
	case cwLift:
		if m.got < 0 {
			m.shut = min(m.shut+1, 48)
		}
		if m.l = max(m.l-310, clawUp); m.l == clawUp {
			m.a.sound("clink", m.tx>>8)
			m.jolt(60)
			m.enter(cwCarry)
			if m.got < 0 {
				m.enter(cwBack)
			}
		}
	case cwCarry:
		if m.got < 0 {
			m.enter(cwBack)
		} else if m.t == 26 {
			m.jolt(12)
		} else if m.t > 40 && abs(m.tx-35<<8) < 300 && abs(m.tv) < 30 {
			m.jolt(12)
			m.enter(cwOpen)
		}
	case cwOpen:
		if m.t > 24 {
			if m.shut = max(m.shut-2, 0); m.got >= 0 && m.shut < 10 {
				m.toys[m.got].held = false
				m.got = -1
			}
		}
		if m.t > 110 {
			m.enter(cwBack)
		}
	case cwBack:
		m.shut = max(m.shut-1, 0)
		if abs(m.tx-clawHome) < 400 && abs(m.tv) < 40 && m.shut == 0 && !m.falling() {
			m.enter(cwIdle)
			m.hush = true
		}
	case cwPrize:
		if h.act && m.t > 40 || m.demo {
			m.enter(cwBack)
			m.hush = true
		}
	}
}

func (m *clawing) falling() bool {
	for i := range m.toys {
		if m.toys[i].out > 0 {
			return true
		}
	}
	return false
}

// steer gives the way to somewhere, with the brakes in time.
func (m *clawing) steer(x int) int {
	d := x - m.tx
	if abs(d) < 120 || sgn(d) == sgn(m.tv) && abs(d) < m.tv*m.tv/44 {
		return 0
	}
	return sgn(d)
}

// swing moves the trolley and lets the claw hang after it.
func (m *clawing) swing(h clawHands) {
	dx, most := 0, 360
	switch m.st {
	case cwAim:
		dx = h.dx
	case cwCarry:
		if most = 300; m.t > 26 {
			dx = m.steer(35 << 8)
		}
	case cwBack:
		dx = m.steer(clawHome)
	}
	was := m.tv
	if dx != 0 {
		m.tv = clamp(m.tv+dx*14, -most, most)
	} else {
		m.tv -= sgn(m.tv) * min(abs(m.tv), 22)
	}
	if m.tx += m.tv; m.tx < 26<<8 || m.tx > 293<<8 {
		m.tx, m.tv = clamp(m.tx, 26<<8, 293<<8), 0
	}
	if m.st == cwAim && m.tv != 0 && m.age%9 == 0 {
		m.a.sound("tick", m.tx>>8)
	}
	m.sv -= m.tv - was
	m.sv -= m.s * 100 / (m.l + 24<<8)
	k := 253
	if m.up("line") > 2 {
		k = 249
	}
	m.sv = m.sv * k / 256
	m.s += m.sv
}

func (m *clawing) up(id string) int {
	if m.demo {
		return 1
	}
	return m.w.up("claw", id)
}

// touches: it cannot go further down.
func (m *clawing) touches() bool {
	x, y := m.at()
	if y+25<<8 >= clawFloor {
		return true
	}
	for i := range m.toys {
		q := &m.toys[i]
		if q.out == 0 && abs(q.x-x) < 8<<8 && q.y-toyR < y+12<<8 {
			return true
		}
	}
	return false
}

// below finds the toy between the fingers.
func (m *clawing) below() int {
	x, y := m.at()
	best, low := -1, 1<<30
	for i := range m.toys {
		q := &m.toys[i]
		dx, dy := abs(q.x-x), abs(q.y-y-19<<8)
		if v := dx*2 + dy; q.out == 0 && dx < 10<<8 && dy < 10<<8 && v < low {
			best, low = i, v
		}
	}
	return best
}

// grip decides how well it is held.
func (m *clawing) grip() {
	i := m.below()
	if i < 0 {
		m.talk(clawMiss)
		return
	}
	q := &m.toys[i]
	x, y := m.at()
	switch q.k {
	case toyNull:
		m.toys = append(m.toys[:i], m.toys[i+1:]...)
		m.w.Daily["claw:guest"] = 1
		m.a.burst(q.x>>8, q.y>>8, 18, 380, []uint8{px.Purple[5], px.Grey[6]}, 2, false)
		m.a.sound("puff", x>>8)
		m.bag = append(m.bag, m.w.tokens(3)...)
		m.speak(T("Put me down. I was asleep. Here, three tokens, and you have not seen me.", "放我下来，我在睡觉。给你三个代币，就当没见过我。"))
		return
	case toyCat:
		if m.w.Daily["claw:guest"] == 0 {
			m.w.Daily["claw:guest"] = 1
			if f := m.w.folkOf("kernel"); f != nil {
				m.w.befriend(f, 2)
			}
		}
		m.a.sound("meow", x>>8)
		m.speak(T("That is Kernel. The claw may stroke it. That is all it may do.", "那是内核。爪子可以摸摸它，别的就不行了。"))
		return
	}
	m.got = i
	q.held, q.rest = true, 0
	m.gx, m.gy = q.x-x, q.y-y
	m.wear = 0
	m.hold = 178 - abs(m.gx)*18>>8 - plushies[q.k].Weight + 28*m.up("grip") - m.r.N(100)
	for k := range m.toys { // whoever lay on it comes down
		m.toys[k].rest = 0
	}
}

// jolt: it slips a little.
func (m *clawing) jolt(n int) {
	if m.got < 0 {
		return
	}
	if m.hold -= n; m.hold-m.wear>>8 < 70 {
		m.gy += 500
		m.a.sound("squeak", m.tx>>8)
	} else {
		m.gy += 160
	}
}

// lose: and there it goes.
func (m *clawing) lose() {
	q := &m.toys[m.got]
	q.held, q.rest = false, 0
	m.got = -1
	m.near++
	m.a.sound("squeak", q.x>>8)
	if q.x > chuteX+8<<8 {
		m.doing, m.doT = "shock", 60
		m.talk(clawLost)
	}
}

// insert takes the coins.
func (m *clawing) insert() bool {
	if !m.demo && !m.w.pay(5) {
		m.speak(T("Five coins. I do not make the prices. Yes, I do.", "五枚钱币。价钱不是我定的。……是我定的。"))
		m.a.sound("no", 160)
		m.t = 0
		return false
	}
	m.enter(cwAim)
	m.left = 60 * 20
	m.tries++
	m.coin = 30
	m.goal = -1
	m.a.sound("coin", 200)
	return true
}

// win: something has come out below.
func (m *clawing) win(i int) {
	k := m.toys[i].k
	m.toys = append(m.toys[:i], m.toys[i+1:]...)
	switch {
	case m.got > i:
		m.got--
	case m.got == i:
		m.got = -1
	}
	m.goal = -1
	if k < 0 {
		return
	}
	m.won = k
	m.enter(cwPrize)
	if m.demo {
		return
	}
	w, id := m.w, plushies[k].ID
	w.Flags["plush:"+id]++
	w.Daily["claw:"+id]++
	m.fresh = w.Flags["plush:"+id] == 1
	w.Best["claw"] = max(w.Best["claw"], w.hugged())
	w.Store["plush_"+id]++
	m.bag = append(m.bag, Stack{"u:plush_" + id, 1, 0})
	w.feel(0, 0, 40)
	m.him.Dir = Front
	m.doing, m.doT = "cheer", 160
	m.a.sound("fanfare", 160)
	if len(m.toys) < 12 {
		m.fill()
	}
}

// ---- what Null says

var clawMiss = []Tx{T("Air. We have a lot of it.", "抓到了空气。这个我们有很多。"), T("The claw has practised closing. It was very good.", "爪子练习了一次合上，做得很好。"),
	T("Above the belly, not above the ear. You did not hear that from me.", "对准肚子，别对准耳朵。这话不是我说的。")}

var clawLost = []Tx{T("Almost. “Almost” is a large unit.", "差一点。“一点”是个很大的单位。"), T("It held on for two seconds. As a hug, that is not short.", "它抱了两秒。作为拥抱，不算短了。"),
	T("Wait until it has stopped swinging. I never said that.", "等它不晃了再放。这话我没说过。"), T("The claw is honest. It only gets tired.", "爪子很老实，就是容易累。"),
	T("It fell. It did not look unhappy.", "它掉回去了，看起来也没有不高兴。"), T("They talk about you in there. Kindly.", "它们在里面聊你呢，都是好话。")}

func (m *clawing) talk(l []Tx) {
	if m.demo || m.tries < 2 && len(l) > 3 || m.sayT > 0 {
		return
	}
	m.speak(l[(m.tries+m.near)%len(l)])
}

func (m *clawing) speak(t Tx) {
	if !m.demo {
		m.say, m.sayT, m.nullT = t.String(), 240, 270
	}
}

// ---- the machine

// Demo lets it play by itself behind the front.
func (m *clawing) Demo() {
	m.open()
	m.demo, m.bot = true, true
	m.insert()
}

func (m *clawing) Menu() []menuLine {
	return []menuLine{{"shelf", pick("My soft toys", "我的玩偶"), num(m.w.hugged()) + "/" + num(len(plushies))}, {"ups", pick("Upgrades", "升级"), ""}}
}

func (m *clawing) Choose(id string) bool {
	switch id {
	case "play":
		if m.w.Coins < 5 {
			m.g.Toast("coin", pick("Five coins a try", "五枚钱币一次"))
			m.g.Sound("no")
			return false
		}
		m.open()
		return m.insert()
	case "shelf":
		m.g.Push(&plushShelf{m: m})
		m.g.Sound("page")
	case "ups":
		m.g.workshelf(m.info, clawUps, "")
	}
	return false
}

// Run is one sixtieth of a second.
func (m *clawing) Run(g *Game, on bool) {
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
		m.step(m.think())
	case !on:
	default:
		in := g.In
		switch {
		case in.Press(KMenu) || in.Press(KB) || in.any > 60*300 && !m.bot && m.st != cwIdle:
			if m.st == cwIdle {
				m.finish()
			} else {
				m.pause()
			}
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

func (m *clawing) hands(in *Input) (h clawHands) {
	h.dx, _ = in.Dir()
	if h.dx == 0 && in.MIn && m.g.ui.mouse {
		h.dx = m.steer(clamp(in.MX<<7, 27<<8, 292<<8))
	}
	if in.MMoved {
		m.g.ui.mouse = true
	} else if in.Is(KLeft) || in.Is(KRight) {
		m.g.ui.mouse = false
	}
	h.act = in.Press(KA) || in.Press(KDown) || in.MIn && in.MHit&1 != 0
	if m.hush { // the key that has chosen something is still down
		m.hush = in.Is(KA) || in.MIn && in.MHeld&1 != 0
		h.act = false
	}
	return
}

// think: the robot looks for something that lies on top, waits until the claw hangs still, and lets it down.
func (m *clawing) think() (h clawHands) {
	m.hush = false
	switch m.st {
	case cwIdle:
		h.act = m.t > 40
	case cwPrize:
		h.act = m.t > 90
	case cwAim:
		if m.goal < 0 || m.goal >= len(m.toys) {
			low := 1 << 30
			for i := range m.toys {
				q := &m.toys[i]
				v := q.y + m.r.N(12<<8)
				for j := range m.toys {
					if o := &m.toys[j]; j != i && abs(o.x-q.x) < 15<<8 && o.y < q.y {
						v += 40 << 8
					}
				}
				if q.k >= 0 && q.out == 0 && q.x > chuteX && v < low {
					m.goal, low = i, v
				}
			}
			return
		}
		h.dx = m.steer(m.toys[m.goal].x)
		h.act = h.dx == 0 && abs(m.s) < 160 && abs(m.sv) < 24 && m.tv == 0 && m.t > 30
	}
	return
}

// act moves him.
func (m *clawing) act() {
	clip := m.doing
	if m.doT == 0 {
		if m.st != cwPrize {
			m.him.Dir = Away
		}
		switch m.st {
		case cwAim:
			clip = "type"
		case cwDrop, cwGrip:
			clip = "lookdown"
		case cwLift, cwCarry, cwOpen:
			clip = "lookup"
		case cwPrize:
			clip = "happy"
		default:
			clip = "idle"
		}
	}
	m.him.o = m.w.Wear
	m.him.act(m.a, clip, 0)
}

func (m *clawing) pause() {
	g := m.g
	g.sheet("clawing", pick("A breath", "歇口气"), nil, option{id: "on", icon: "coffee", text: pick("Go on", "继续"), do: func() { m.hush = true }},
		option{id: "help", icon: "book", text: pick("How it works", "怎么玩"), do: func() {
			g.sheet("help", pick("How it works", "怎么玩"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
		}},
		option{id: "stop", icon: "feather", text: pick("Let go of the stick", "松开摇杆"), do: m.finish}).esc = func() { m.hush = true }
}

// finish: what he carries home.
func (m *clawing) finish() {
	w := m.w
	m.still = true
	n := 0
	for _, q := range m.bag {
		n += b2i(q.ID != "ticket")
	}
	if n == 0 && m.tries < 3 {
		m.g.quitGame(m.info)
		return
	}
	word := num(n) + pick(" out of ", " 个，试了 ") + num(m.tries) + pick(" tries. His arms are full.", " 次。抱了个满怀。")
	if n == 0 {
		word = pick("Nothing this time. They waved after him.", "这次什么也没抓到。它们在里面冲他挥了挥手。")
	}
	v := w.reckon(m.info, w.hugged(), 0, m.bag, word, func() {
		if !m.Choose("play") {
			m.g.front(m.info, m)
		}
	})
	v.was = m.before
	v.menu = func() { m.g.front(m.info, m) }
}
