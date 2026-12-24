package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Before the easel: tools, strokes, the way paint spreads, and the robot that colours a page while nobody paints.

const (
	toPencil = iota
	toBrush
	toBroad
	toSpray
	toBucket
	toLine
	toRing
	toStamp
	toPick
	toMirror
	toUndo
	toRedo
)

var easelTools = [12]struct {
	Pic        string
	Name, Note Tx
}{
	{"pencil", T("Pencil", "铅笔"), T("One dot, exactly.", "一次一格，要多准有多准。")},
	{"brush", T("Brush", "画笔"), T("Three dots, round. The wheel changes the width.", "三格宽的圆头。滚轮换粗细。")},
	{"broad", T("Broad brush", "大刷子"), T("For skies, and for changing one's mind.", "画天空用，反悔的时候也用。")},
	{"spray", T("Spray can", "喷罐"), T("Stars, snow, sand.", "星星、雪花、沙子。")},
	{"bucket", T("Bucket", "颜料桶"), T("Fills whatever hangs together.", "连成一片的，一下全涂满。")},
	{"line", T("Line", "直线"), T("Pull from here to there.", "按住，从这儿拉到那儿。")},
	{"ring", T("Circle", "圆"), T("Pull it open. Chosen twice it is filled.", "按住拉开。再点一次是实心的。")},
	{"stamp", T("Stamps", "图章"), T("Trees, neighbours, a whale. X turns them round.", "树、邻居、鲸鱼。X 翻个面。")},
	{"pick", T("Pick a colour", "吸管"), T("Takes a colour out of the picture. So does F.", "从画上取颜色，按 F 也行。")},
	{"mirror", T("Mirror", "镜子"), T("Both sides at once, then all four corners.", "左右一起画；再点一次，四个角一起。")},
	{"undo", T("Take back", "退一步"), T("Forty steps. Z does it, too.", "能退四十步，按 Z 也行。")},
	{"redo", T("Once more", "再来一次"), T("The step was not so bad after all. Or C.", "刚才那步其实还行。按 C 也行。")},
}

// draft is a picture that still stands on the easel.
type draft struct {
	P    []byte
	Book string `json:",omitempty"`
	Done []int  `json:",omitempty"`
	From string `json:",omitempty"` // the place on a photograph
}

type easeling struct {
	g    *Game
	w    *World
	a    *arena
	info *gameInfo
	him  puppet
	r    *Rand

	demo, bot, still, hush, inside bool

	p          []uint8
	was        []uint8 // what a dot looked like before the paint has arrived
	due        []int   // and when it arrives
	old, later []stepBack
	col        int // place in the tin, 0..44
	tool       int
	mirror     int // 0, 2 or 4
	disc       bool
	stamp      string
	flip       bool
	x, y       int // 1/256 of a dot
	lx, ly     int // the last dot of a stroke
	fx, fy     int // where a line begins
	from       bool
	ink        uint8 // the paint of the line that is being pulled
	down       bool
	grab       bool
	hold       int
	shelf      bool

	page  *pageOf
	book  string
	done  []bool
	left  int
	photo string

	order   *order
	seen    sight
	t       int
	strokes int
	begun   bool
	over    int // ticks since a page is full
	tip     int // the tool or paint that the pointer is on, for its note
	say     string
	sayT    int
	doing   string
	doT     int
	next    int // the robot
}

type stepBack struct {
	p    []uint8
	done []bool
}

func newEaseling(g *Game) Screen {
	return &easeling{g: g, w: g.W, a: g.newArena(), info: gameByID("easel")}
}

// begin puts a canvas on the easel.
func (m *easeling) begin(p []uint8) {
	w := m.w
	*m = easeling{g: m.g, w: w, a: m.a, info: m.info, hush: true, p: p, was: slices.Clone(p), due: make([]int, ptN), col: 17, tool: toBrush, x: 32 << 8, y: 22 << 8, tip: -1,
		stamp: "me", inside: w.here.Inside(), order: w.paintOrder(), r: NewRand(uint64(w.Clock.Civ)*17 + uint64(m.g.T))}
	o := w.Wear
	if k := LookOf("painter"); k != nil && (!w.festiveNow() || o.Hat == "" && o.Suit == "") { // for a feast he keeps on what he wears
		o = k.Outfit
		o.Skin = w.Wear.Skin
	}
	m.him = newPuppet(o)
	m.him.X, m.him.Y, m.him.Dir = 290<<8, 176<<8, Left
	m.a.bits = nil
	m.seen = glance(p)
	if o := m.order; o != nil {
		d := folkByID(o.Who)
		m.say, m.sayT = pick(d.Name.En+" says: “"+o.Ask.En+"”", d.Name.Zh+"说：“"+o.Ask.Zh+"”"), 420
	}
}

// openBook begins a page of the colouring book.
func (m *easeling) openBook(id string) {
	q, p := bookPage(id)
	m.begin(p)
	m.page, m.book, m.done, m.left = q, id, make([]bool, len(q.want)), len(q.want)
	m.tool = toBucket
	m.col = int(paintOf[q.keys[0]]) - 1
}

// resume takes the picture that he has not finished.
func (m *easeling) resume(d *draft) {
	if len(d.P) != ptN {
		m.begin(blank())
		return
	}
	if d.Book != "" && px.Has("pt_book_"+d.Book) {
		m.openBook(d.Book)
		for _, i := range d.Done {
			if i >= 0 && i < len(m.done) && !m.done[i] {
				m.done[i] = true
				m.left--
			}
		}
		copy(m.p, d.P)
		copy(m.was, d.P)
	} else {
		m.begin(slices.Clone(d.P))
	}
	m.photo, m.begun = d.From, true
	m.seen = glance(m.p)
}

// keep leaves it on the easel until the next time.
func (m *easeling) keep() {
	if m.demo {
		return
	}
	if !m.begun {
		return
	}
	d := &draft{P: slices.Clone(m.p), From: m.photo}
	if m.page != nil {
		d.Book = m.book
		for i, ok := range m.done {
			if ok {
				d.Done = append(d.Done, i)
			}
		}
	}
	m.w.Draft = d
}

// ---- strokes

func (m *easeling) remember() {
	m.old = append(m.old, stepBack{slices.Clone(m.p), slices.Clone(m.done)})
	if len(m.old) > 40 {
		m.old = m.old[1:]
	}
	m.later = nil
	m.strokes++
	m.begun = true
}

func (m *easeling) step(from, to *[]stepBack) {
	n := len(*from)
	if n == 0 {
		m.sound("no", 290)
		return
	}
	*to = append(*to, stepBack{slices.Clone(m.p), slices.Clone(m.done)})
	q := (*from)[n-1]
	*from = (*from)[:n-1]
	for i := range m.p {
		m.set(i, q.p[i], 0)
	}
	if m.done = q.done; m.page != nil {
		m.left = 0
		for _, ok := range m.done {
			m.left += b2i(!ok)
		}
	}
	m.over = 0
	m.sound("page", 290)
}

// set gives a dot another colour, after some ticks.
func (m *easeling) set(i int, k uint8, late int) {
	if m.p[i] == k {
		return
	}
	m.was[i], m.due[i] = m.shown(i), m.a.T+late
	m.p[i] = k
}

func (m *easeling) shown(i int) uint8 {
	if m.due[i] > m.a.T {
		return m.was[i]
	}
	return m.p[i]
}

// twins calls f for a dot and for all its reflections.
func (m *easeling) twins(x, y int, f func(x, y int)) {
	f(x, y)
	if m.mirror >= 2 {
		f(ptW-1-x, y)
	}
	if m.mirror == 4 {
		f(x, ptH-1-y)
		f(ptW-1-x, ptH-1-y)
	}
}

func onCanvas(x, y int) bool { return x >= 0 && y >= 0 && x < ptW && y < ptH }

// tip of a tool: which dots it touches.
func dabs(tool int) (l [][2]int) {
	r := map[int]int{toBrush: 1, toBroad: 3}[tool]
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r+r/2 {
				l = append(l, [2]int{x, y})
			}
		}
	}
	return
}

var easelDabs = [3][][2]int{dabs(toPencil), dabs(toBrush), dabs(toBroad)}

func (m *easeling) dab(x, y int, k uint8) {
	for _, d := range easelDabs[min(m.tool, 2)] {
		m.twins(x+d[0], y+d[1], func(x, y int) {
			if onCanvas(x, y) {
				m.set(y*ptW+x, k, 0)
			}
		})
	}
}

// along walks over all dots of a line.
func along(x0, y0, x1, y1 int, f func(x, y int)) {
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		f(x0+((x1-x0)*i*2+n*sgn(x1-x0))/(2*n), y0+((y1-y0)*i*2+n*sgn(y1-y0))/(2*n))
	}
}

// round calls f for the dots of a circle or a disc between two corners.
func round(x0, y0, x1, y1 int, full bool, f func(x, y int)) {
	x0, x1, y0, y1 = min(x0, x1), max(x0, x1), min(y0, y1), max(y0, y1)
	w, h := x1-x0+1, y1-y0+1
	in := func(x, y int) bool {
		if x < x0 || y < y0 || x > x1 || y > y1 {
			return false
		}
		a, b := (2*(x-x0)+1-w)*h, (2*(y-y0)+1-h)*w
		return a*a+b*b <= w*h*w*h
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if in(x, y) && (full || !in(x-1, y) || !in(x+1, y) || !in(x, y-1) || !in(x, y+1)) {
				f(x, y)
			}
		}
	}
}

// spill lets paint run over everything that hangs together.
func (m *easeling) spill(x, y int, k uint8) bool {
	var l []int
	some := false
	m.twins(x, y, func(x, y int) {
		at := y*ptW + x
		if m.p[at] == k {
			return
		}
		for _, i := range patchOf(m.p, at) {
			dx, dy := i%ptW-x, i/ptW-y
			m.set(i, k, isqrt(dx*dx+dy*dy)*3/4)
			l = append(l, i)
		}
		some = true
	})
	return some && len(l) > 0
}

// tint colours an area of the page; k 0 takes the paint off again.
func (m *easeling) tint(x, y int, k uint8) bool {
	n := m.page.area[y*ptW+x]
	if n < 0 || k != 0 && m.done[n] && m.p[y*ptW+x] == k || k == 0 && !m.done[n] {
		return false
	}
	m.remember()
	was := m.done[n]
	if m.done[n] = k != 0; was != m.done[n] {
		m.left += 1 - 2*b2i(k != 0)
	}
	if k == 0 {
		k = paper
	}
	for i, a := range m.page.area {
		if a == n {
			dx, dy := i%ptW-x, i/ptW-y
			if m.p[i] == k { // the paper has the right colour already: only the lines go
				continue
			}
			m.set(i, k, isqrt(dx*dx+dy*dy)*3/4)
		}
	}
	return true
}

// left of a number: so many areas still wait for it.
func (m *easeling) waits(no int) (n int) {
	for i, k := range m.page.want {
		n += b2i(int(k) == no && !m.done[i])
	}
	return
}

// true if the whole page looks as the book wants it.
func (m *easeling) faithful() bool {
	for i, a := range m.page.area {
		if a >= 0 && m.p[i] != m.page.keys[m.page.want[a]] {
			return false
		}
	}
	return true
}

// press uses the tool at a dot: first is the moment when it touches the canvas.
func (m *easeling) press(x, y int, first, wipe bool) {
	k := paints[m.col]
	if wipe {
		k = paper
	}
	m.doing, m.doT = "paint", 40
	sx := 17 + x*3
	if m.page != nil && m.left > 0 {
		if !first {
			return
		}
		if wipe {
			if m.tint(x, y, 0) {
				m.sound("page", sx)
			}
			return
		}
		n := m.left
		if !m.tint(x, y, k) {
			return
		}
		m.sound("pluck"+[8]string{"0", "4", "7", "9", "12", "9", "7", "4"}[(len(m.done)-m.left)&7], sx)
		m.sound("splash", sx)
		if no := slices.Index(m.page.keys, k); no >= 0 && m.waits(no) == 0 && n != m.left && m.left > 0 {
			m.sound("star", sx)
			for i := range m.page.keys { // on to a number that still waits
				if j := (no + 1 + i) % len(m.page.keys); m.waits(j) > 0 {
					m.col = int(paintOf[m.page.keys[j]]) - 1
					break
				}
			}
		}
		if m.left == 0 {
			m.over = 1
			m.sound("fanfare", 160)
			m.tool = toBrush
		}
		return
	}
	switch m.tool {
	case toPencil, toBrush, toBroad:
		if first {
			m.remember()
			m.lx, m.ly = x, y
		}
		along(m.lx, m.ly, x, y, func(x, y int) { m.dab(x, y, k) })
		if m.lx, m.ly = x, y; m.t%14 == 0 || first {
			m.sound("brush", sx)
		}
	case toSpray:
		if first {
			m.remember()
		}
		for range 3 {
			a, d := m.r.N(256), m.r.N(7)
			m.twins(x+px.Cos(a)*d>>14, y+px.Sin(a)*d>>14, func(x, y int) {
				if onCanvas(x, y) {
					m.set(y*ptW+x, k, 0)
				}
			})
		}
		if m.t%10 == 0 {
			m.sound("fizz", sx)
		}
	case toBucket:
		if first {
			m.remember()
			if m.spill(x, y, k) {
				m.sound("splash", sx)
			} else {
				m.old = m.old[:len(m.old)-1]
				m.sound("no", sx)
			}
		}
	case toLine, toRing:
		if first {
			m.fx, m.fy, m.from, m.ink = x, y, true, k
			m.sound("scratch", sx)
		}
	case toStamp:
		if !first {
			return
		}
		if wipe {
			m.flip = !m.flip
			m.sound("tick", sx)
			return
		}
		m.remember()
		q := slices.Clone(m.p)
		pic := m.stampPic()
		stampOn(q, pic, x, y, m.flip)
		if m.mirror >= 2 {
			stampOn(q, pic, ptW-1-x, y, !m.flip)
		}
		for i := range q {
			m.set(i, q[i], 0)
		}
		m.sound("clap", sx)
	case toPick:
		if first {
			m.pick(x, y)
			m.tool = toBrush
		}
	}
}

// let go: a line or a circle is drawn where it was pulled to.
func (m *easeling) release(x, y int) {
	if !m.from {
		return
	}
	m.from = false
	m.remember()
	m.shape(x, y, func(x, y int) { m.set(y*ptW+x, m.ink, 0) })
	m.sound("brush", 17+x*3)
}

// shape gives the dots of the line or the circle that is being pulled.
func (m *easeling) shape(x, y int, f func(x, y int)) {
	g := func(x, y int) {
		m.twins(x, y, func(x, y int) {
			if onCanvas(x, y) {
				f(x, y)
			}
		})
	}
	if m.tool == toRing {
		round(m.fx, m.fy, x, y, m.disc, g)
	} else {
		along(m.fx, m.fy, x, y, g)
	}
}

func (m *easeling) pick(x, y int) {
	if n := int(paintOf[m.p[y*ptW+x]]); n > 0 {
		m.col = n - 1
		m.sound("pop", 17+x*3)
	}
}

func (m *easeling) stampPic() *px.Pic {
	if m.stamp == "me" {
		pose := Pose{}
		if k := Clips["idle"]; k != nil {
			pose = k.At(0, nil)
		}
		return m.g.faceDoll().Draw(&pose, &m.w.Wear, 0)
	}
	return px.Get(m.stamp).F[0]
}

// choose takes a tool out of the tray; some of them do something at once.
func (m *easeling) choose(i int) {
	if m.page != nil && m.left > 0 && i != toUndo && i != toRedo && i != toBucket {
		m.remark(T("First the numbers, then the freedom.", "先把数字填完，再自由发挥。"))
		m.sound("no", 260)
		return
	}
	m.from = false
	switch i {
	case toMirror:
		m.mirror = map[int]int{0: 2, 2: 4, 4: 0}[m.mirror]
		m.sound("click", 260)
	case toUndo:
		m.step(&m.old, &m.later)
	case toRedo:
		m.step(&m.later, &m.old)
	case toStamp:
		m.tool = i
		m.g.Push(&stampSheet{m: m})
		m.sound("page", 260)
	default:
		if i == toRing {
			m.disc = m.tool == toRing && !m.disc
		}
		m.tool = i
		m.sound("ok", 260)
	}
}

// sound: behind the front he paints without a word.
func (m *easeling) sound(name string, x int) {
	if !m.demo {
		m.a.sound(name, x)
	}
}

func (m *easeling) remark(t Tx) { m.say, m.sayT = t.String(), 200 }

var easelTalk = []Tx{T("Bold.", "大胆。"), T("I would have done it exactly like that. Later.", "换我也会这么画，只是会晚一点。"), T("From over here it already looks like something.", "从我这边看，已经像点什么了。"),
	T("One does not have to know yet what it will be.", "画的是什么，可以等画完再说。"), T("It is finished when the arm is tired.", "画到手酸，就算画完了。"), T("There is still orange. I am only saying.", "橙色还有很多。我就是说说。"),
	T("I like the empty spot. It is looking back.", "我喜欢空着的那块，它也在看我们。"), T("That was no mistake. That was a decision.", "那不是失误，是决定。")}

// ---- the machine behind the front

func (m *easeling) Demo() {
	m.keep()
	id := bookNames[NewRand(uint64(m.w.Clock.Civ)*31+uint64(m.g.T)).N(len(bookNames))].ID
	m.openBook(id)
	m.demo, m.bot, m.order = true, true, nil
	for range len(m.done) / 3 { // it has begun a while ago
		m.next = 0
		m.robot()
	}
	for i := range m.due {
		m.due[i] = 0
	}
}

// robot colours one area after the other, the large ones first.
func (m *easeling) robot() {
	if m.next--; m.next > 0 {
		return
	}
	at := -1
	for i := range m.done {
		if !m.done[i] && (at < 0 || m.page.size[i] > m.page.size[at]) {
			at = i
		}
	}
	if at < 0 {
		return
	}
	q := m.page
	m.next = 42
	m.col = int(paintOf[q.keys[q.want[at]]]) - 1
	x, y := q.at[at][0], q.at[at][1]
	m.x, m.y = x<<8+128, y<<8+128
	m.press(x, y, true, false)
}

func (m *easeling) Menu() []menuLine {
	n := 0
	for i := range bookNames {
		n += b2i(m.w.Flags["book:"+bookNames[i].ID] > 0)
	}
	l := []menuLine{{"book", pick("Colouring book", "填色本"), num(n) + "/" + num(len(bookNames))}}
	if len(m.w.Album) > 0 {
		l = append(l, menuLine{"photo", pick("After a photo", "照着照片画"), ""})
	}
	return append(l, menuLine{"album", pick("All my pictures", "画册"), num(len(m.w.Pictures))})
}

func (m *easeling) Choose(id string) bool {
	g, w := m.g, m.w
	switch id {
	case "play":
		if d := w.Draft; d != nil {
			g.sheet("draft", pick("One still stands here", "画架上还有一幅"), nil,
				option{id: "on", icon: "paint", text: pick("Go on with it", "接着画"), do: func() { m.open(func() { m.resume(d) }) }},
				option{id: "new", icon: "u:picture", text: pick("A new canvas", "换张新的"), tip: pick("The one on the easel is thrown away.", "画架上那张就不要了。"), do: func() { w.Draft = nil; m.open(func() { m.begin(blank()) }) }},
				option{id: "back", icon: "", text: pick("Not now", "先不画")})
			return false
		}
		m.begin(blank())
		return true
	case "book":
		g.Push(&bookList{m: m})
		g.Sound("page")
	case "photo":
		g.Push(&photoList{m: m})
		g.Sound("page")
	case "album":
		p := newComputer(g, "diary").(*computer)
		p.tab["diary"] = 2
		g.Push(p)
		g.Sound("page")
	}
	return false
}

// open clears away everything that lies on the canvas and begins.
func (m *easeling) open(f func()) {
	for len(m.g.stack) > 1 && m.g.Top() != Screen(m) {
		m.g.Pop()
	}
	f()
}

// Run is one sixtieth of a second.
func (m *easeling) Run(g *Game, on bool) {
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
		if m.robot(); m.left == 0 {
			if m.over++; m.over > 260 {
				m.Demo()
			}
		}
	case !on:
	default:
		m.t++
		in := g.In
		if in.Press(KMenu) || in.any > 60*600 {
			m.pause()
		} else {
			m.hands(in)
		}
		if m.t%10 == 0 {
			m.seen = glance(m.p)
		}
		if m.over > 0 {
			m.over++
		}
		if m.t%1200 == 0 { // the window may be closed at any time
			m.keep()
		}
		if m.strokes > 6 && m.t%(60*50) == 0 && m.sayT == 0 {
			m.remark(One(m.r, easelTalk))
		}
	}
	m.sayT = max(m.sayT-1, 0)
	m.doT = max(m.doT-1, 0)
	m.act()
	if g.Blind || g.skip {
		return
	}
	m.paint()
	m.instruments(on)
}

func (m *easeling) act() {
	clip := "idle"
	switch {
	case m.doT > 0:
		clip = m.doing
	case m.over > 0 && m.over < 200:
		clip = "cheer"
	case m.sayT > 0:
		clip = "think"
	case m.a.T%900 > 780:
		clip = "idle_look"
	}
	m.him.act(m.a, clip, 0)
}

func (m *easeling) hands(in *Input) {
	u := &m.g.ui
	if in.MMoved || in.MHit != 0 {
		m.shelf, u.mouse = false, true
	}
	x0, y0 := m.origin()
	mx, my := in.MX-x0, in.MY-y0
	over := in.MIn && mx >= 0 && my >= 0 && mx < ptW*ptC && my < ptH*ptC
	if in.Press(KBag) {
		m.shelf = !m.shelf
		u.mouse = false
		m.g.Sound("tab")
	}
	dx, dy := in.Dir()
	if m.shelf {
		dx, dy = 0, 0
	}
	if dx != 0 || dy != 0 {
		u.mouse = false
		v := 256
		if m.hold++; m.hold > 1 && m.hold < 14 { // one dot, and after a moment it runs
			v = 0
		} else if m.hold > 1 {
			v = min(40+m.hold*4, 200)
		}
		m.x, m.y = clamp(m.x+dx*v, 0, ptW<<8-1), clamp(m.y+dy*v, 0, ptH<<8-1)
	} else {
		m.hold = 0
		if !u.mouse {
			m.x, m.y = m.x&^255+128, m.y&^255+128
		}
	}
	if u.mouse && (over || m.down) {
		m.x, m.y = clamp(mx*256/ptC, 0, ptW<<8-1), clamp(my*256/ptC, 0, ptH<<8-1)
	}
	if in.MHit != 0 {
		m.grab = over
	}
	touch := m.grab && in.MHeld&1 != 0
	wipe := m.grab && in.MHeld&2 != 0
	if m.hush = m.hush && (in.Is(KA) || in.Is(KB)); !m.shelf && !u.mouse && !m.hush {
		touch, wipe = in.Is(KA), in.Is(KB)
	}
	x, y := m.x>>8, m.y>>8
	switch {
	case touch || wipe:
		m.press(x, y, !m.down, wipe && !touch)
		m.down = true
	case m.down:
		m.down = false
		m.release(x, y)
	}
	if m.shelf {
		if in.Press(KB) {
			m.shelf, m.hush = false, true
			m.g.Sound("tab")
		}
		return
	}
	switch {
	case in.Press(KZ):
		m.step(&m.old, &m.later)
	case in.Press(KC):
		m.step(&m.later, &m.old)
	case in.Press(KTool):
		m.pick(x, y)
	case in.Press(KPrev):
		m.other(-1)
	case in.Press(KNext):
		m.other(1)
	case over && in.Wheel != 0 && m.tool <= toBroad:
		m.tool = clamp(m.tool-sgn(in.Wheel), toPencil, toBroad)
		m.g.Sound("tick")
	}
	for i := range 9 {
		if !in.Press(K1 + Btn(i)) {
			continue
		}
		if m.page != nil && m.left > 0 {
			if i < len(m.page.keys) {
				m.col = int(paintOf[m.page.keys[i]]) - 1
				m.g.Sound("tick")
			}
		} else {
			m.choose(i)
		}
		return
	}
}

// other takes the next paint: out of the whole tin, or out of those that the page still needs.
func (m *easeling) other(d int) {
	m.g.Sound("tick")
	if m.page == nil || m.left == 0 {
		m.col = mod(m.col+d, len(paints))
		return
	}
	at := slices.Index(m.page.keys, paints[m.col])
	for range m.page.keys {
		if at = mod(at+d, len(m.page.keys)); m.waits(at) > 0 {
			break
		}
	}
	m.col = int(paintOf[m.page.keys[at]]) - 1
}

func (m *easeling) pause() {
	g := m.g
	o := []option{{id: "on", icon: "paint", text: pick("Go on", "接着画"), do: func() { m.hush = true }}}
	if m.begun {
		o = append(o, option{id: "done", icon: "u:painting", text: pick("Finished", "画好了"), do: m.finish})
	}
	o = append(o, option{id: "help", icon: "book", text: pick("How it works", "怎么画"), do: func() {
		g.sheet("help", pick("How it works", "怎么画"), m.info.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
	}}, option{id: "stop", icon: "feather", text: pick("Leave it on the easel", "先放着，下次接着画"), do: func() {
		m.keep()
		g.quitGame(m.info)
	}})
	g.sheet("easel", pick("A short pause", "歇一会儿"), nil, o...).esc = func() { m.hush = true }
}

// finish: the picture is framed.
func (m *easeling) finish() {
	if !m.begun {
		return
	}
	w := m.w
	m.seen = glance(m.p)
	q := Painting{Day: w.Clock.Day(), P: slices.Clone(m.p), Star: m.stars()}
	if m.book != "" {
		for i := range bookNames {
			if bookNames[i].ID == m.book {
				q.Name = bookNames[i].Name.String()
			}
		}
		if m.left == 0 {
			w.Flags["book:"+m.book]++
		}
	} else if q.Name = titleFor(m.p, 0); m.photo != "" {
		q.Name = m.photo
	}
	w.Pictures = append(w.Pictures, q)
	n := len(w.Pictures) - 1
	w.Store["painting:"+num(n)] = 1
	w.Draft = nil
	m.still, m.begun = true, false
	f := &framed{m: m, n: n}
	if w.day("painted") <= 3 {
		w.train(Painter, 6+q.Star*3)
		w.feel(0, -10, 60)
	}
	f.medal = w.prize(m.info, w.works())
	m.g.Push(f)
	m.g.flash = 10
	m.g.Sound("shutter")
}

// stars, one to three, for the trouble that he has taken.
func (m *easeling) stars() int {
	n := min(m.seen.cols, 8) + (ptN-m.seen.blank)*8/ptN + min(m.strokes/8, 5) + m.w.rank(Painter)
	if m.page != nil {
		n = 8 + 4*b2i(m.left == 0) + m.w.rank(Painter) + 3*b2i(!m.faithful())
	}
	return 1 + b2i(n > 10) + b2i(n > 17)
}

// prize gives the medals of a game that has no reckoning, and what belongs to them; it tells how many coins that is.
func (w *World) prize(i *gameInfo, score int) (coins int) {
	w.Best[i.ID] = max(w.Best[i.ID], score)
	for k, n := range i.Medals {
		if score >= n && w.Flags["medal:"+i.ID] <= k {
			w.Flags["medal:"+i.ID] = k + 1
			c := [3]int{40, 120, 300}[k]
			w.earn(c)
			coins += c
			w.gain(10 + 10*k)
		}
	}
	return
}

// ---- who paints when nobody holds his claw, and the way to the easel

func paintPicture(s *S, t *Thing) {
	w := s.W
	if w.steered() {
		if i := gameByID("easel"); i != nil { // the board on the easel becomes the board in the game
			if i.Glass = [4]int{-6, -13, 24, 14}; w.here.Inside() {
				i.Glass = [4]int{-6, -13, 48, 27}
			}
		}
		w.playGame("easel")
		s.Wait(2)
		return
	}
	s.spend("paint", "paint", 840, 60, func(int) { w.feel(0, -1, 3) })
	if t := w.paintsHimself(w.rnd, w.Clock.Day(), w.Clock.Min()/60, w.weather()); t.En != "" {
		s.A.speak(T("Finished. It is called “"+strings.TrimSuffix(t.En, ".")+"”.", "画完了，叫《"+t.Zh+"》。"), "")
		s.plays("proud")
	}
}
