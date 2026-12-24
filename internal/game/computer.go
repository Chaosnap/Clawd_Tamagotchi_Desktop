package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The little computer that he carries: everything that can be looked up, chosen or set. Every page has a key below the screen; Q and R
// go from one to the next, Z and C turn the tabs of a page.

type app struct {
	ID   string
	Name Tx
	Bar  int // colours of the title bar
	Run  func(p *computer, g *Game, w *World, x, y, wd, ht int)
}

var apps []app

func setApps() {
	apps = []app{
		{"today", T("Today", "今天"), 0, (*computer).today}, {"bag", T("Bag", "背包"), 0, (*computer).bag}, {"seeds", T("Seeds", "种子"), 1, (*computer).seeds}, {"book", T("Collection", "图鉴"), 1, (*computer).book},
		{"wardrobe", T("Wardrobe", "衣柜"), 2, (*computer).wardrobe}, {"folk", T("Neighbours", "邻居"), 0, (*computer).friends}, {"calendar", T("Calendar", "日历"), 0, (*computer).calendar}, {"diary", T("Diary", "日记"), 0, (*computer).diary},
		{"map", T("Map", "地图"), 1, nil}, {"arrange", T("Furnish", "布置"), 1, (*computer).arrange}, {"settings", T("Settings", "设置"), 2, (*computer).settings}, {"save", T("Save", "存档"), 2, (*computer).saves},
	}
}

type computer struct {
	page  string
	t     int // ticks since it was opened
	since int // ticks since the page was turned
	off   int // ticks since it is being closed
	dir   int // from which side the page came in
	tab   map[string]int
	top   map[string]int    // rows that are scrolled away
	sel   map[string]string // what was chosen on a page
	month int               // months that the calendar was turned
	turn  int               // how the doll in the mirror stands
	name  string
}

func newComputer(g *Game, page string) Screen {
	p := g.pc
	if p == nil {
		p = &computer{page: "today", tab: map[string]int{}, top: map[string]int{}, sel: map[string]string{}}
		g.pc = p
	}
	if page != "" {
		p.page = page
	}
	p.t, p.since, p.off, p.month, p.dir = 0, 0, 0, 0, 0
	return p
}

// Over leaves the world visible behind it.
func (p *computer) Over() {}

const (
	pcX, pcY   = 14, 8 // its screen
	pcW, pcH   = 612, 296
	keyY       = 309 // its keys
	keyW, keyH = 40, 32
)

// keyX is the left edge of key number i; they stand in groups of three.
func keyX(i int) int { return 39 + i*45 + i/3*9 }

func appAt(id string) int {
	for i := range apps {
		if apps[i].ID == id {
			return i
		}
	}
	return 0
}

func (p *computer) open(g *Game, page string) {
	if page == "map" {
		g.Pop()
		g.Push(newAtlas(g))
		g.Sound("page")
		return
	}
	p.dir = sgn(appAt(page) - appAt(p.page))
	p.page, p.since = page, 0
	g.ui.field = ""
	g.Sound("tab")
}

func (p *computer) shut(g *Game) {
	if p.off == 0 {
		p.off = 1
		g.Sound("tab")
	}
}

// Run shows it.
func (p *computer) Run(g *Game, on bool) {
	w, c, u, in := g.W, g.C, &g.ui, g.In
	if w == nil {
		g.Pop()
		return
	}
	p.t++
	p.since++
	k := min(p.t, 9)
	if p.off > 0 {
		if p.off++; p.off > 9 {
			g.Pop()
			return
		}
		k = 9 - p.off
	}
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), k*17)
	dy := (9 - k) * (9 - k) * 4
	p.frame(g, dy)
	now := &apps[appAt(p.page)]
	if now.Run == nil {
		now = &apps[0]
	}
	if k < 9 || p.t < 15 { // the screen comes on: a bright line that opens
		if k == 9 {
			h := (p.t - 8) * pcH / 6 &^ 1
			c.Rect(pcX, pcY+pcH/2-h/2, pcW, h, cPaper)
		}
		u.begin("pc", false)
		p.keys(g, w, dy, now)
		if on && p.off == 0 && p.t > 1 && (in.Press(KMenu) || in.Press(KB) || in.Press(KBag) && p.page == "bag") { // changed his mind
			p.shut(g)
			p.off = 9 - k + b2i(k == 9)
		}
		return
	}
	c.Rect(pcX, pcY, pcW, pcH, cPaper)
	g.titleBar(pcX, pcY, pcW, now.Name.String(), now.Bar)
	u.begin("pc:"+now.ID, on)
	d := w.Clock.Wall()
	px.Text10.Right(c, pcX+pcW-22-capWidth(g.keyName(KMenu)), pcY+4, d.String()+" "+weekdays[d.Wd].String()+"  "+clockText(w.Clock.Min()), px.Grey[7])
	if u.Key(KMenu, pcX+pcW-12-capWidth(g.keyName(KMenu)), pcY+1) {
		p.shut(g)
	}
	open := c.Clip(pcX, pcY+20, pcW, pcH-20)
	s := max(0, 7-p.since)
	now.Run(p, g, w, pcX+12+p.dir*s*s*2, pcY+30, pcW-24, pcH-36)
	open()
	if g.Top() != Screen(p) && on { // the page led somewhere else
		u.end()
		return
	}
	if i := p.keys(g, w, 0, now); i >= 0 && &apps[i] != now {
		p.open(g, apps[i].ID)
	}
	u.end()
	if !on || g.Top() != Screen(p) || p.off > 0 || u.field != "" {
		return
	}
	switch {
	case in.Press(KMenu) || in.Press(KB):
		p.shut(g)
	case in.Press(KBag):
		if p.page == "bag" {
			p.shut(g)
		} else {
			p.open(g, "bag")
		}
	case in.Press(KMap):
		p.open(g, "map")
	}
}

// keys draws the keys below the screen and gives the number of the one that was chosen, or -1.
func (p *computer) keys(g *Game, w *World, dy int, now *app) int {
	c, u, used := g.C, &g.ui, -1
	for i := range apps {
		a := &apps[i]
		x, y := keyX(i), keyY+dy
		hot, hit := false, false
		if u.on {
			hot, hit = u.Area("app:"+a.ID, x, y, keyW, keyH)
			q := &u.now[len(u.now)-1]
			q.row, q.sel = 2, a == now
		}
		if hit {
			used = i
		}
		fill, low, ink, down := px.Ink[3], px.Ink[2], cDim, 0
		switch {
		case a == now:
			fill, ink, down = px.Gold[5], cInk, 2
		case hot && u.down():
			fill, ink, down = px.Ink[4], cInk, 2
		case hot:
			fill, low, ink = px.Ink[4], px.Ink[3], cInk
		}
		g.block(x, y+down, keyW, keyH-down, cEdge, 1)
		c.Rect(x+2, y+down+2, keyW-4, keyH-down-4, fill)
		if down == 0 {
			c.Rect(x+2, y+keyH-4, keyW-4, 2, low)
		}
		hop := 0
		if hot && down == 0 {
			hop = 2
		}
		g.sprite("j_"+a.ID, x+keyW/2, y+15+down-hop, px.Opt{})
		px.Text10.Center(c, x-6, y+keyH+1, keyW+12, a.short(), ink)
		if p.badge(w, a.ID) > 0 {
			c.Rect(x+keyW-7, y+down-3, 10, 10, cEdge)
			c.Rect(x+keyW-5, y+down-1, 6, 6, px.Red[4])
		}
	}
	d := 0
	if u.Key(KPrev, 16, keyY+8+dy) {
		d = -1
	}
	if u.Key(KNext, W-16-capWidth(g.keyName(KNext)), keyY+8+dy) {
		d = 1
	}
	if d != 0 {
		used = mod(appAt(now.ID)+d, len(apps))
		if apps[used].Run == nil { // the map is a sheet of its own
			used = mod(used+d, len(apps))
		}
	}
	return used
}

// short is the name that fits below a key.
func (a *app) short() string {
	if s, ok := shortNames[a.ID]; ok && english {
		return s
	}
	return a.Name.String()
}

var shortNames = map[string]string{"book": "Finds", "wardrobe": "Clothes", "folk": "Friends", "calendar": "Dates", "arrange": "Rooms", "settings": "Setup"}

// badge: a red dot at a program that has something new.
func (p *computer) badge(w *World, id string) int {
	switch id {
	case "diary":
		return w.unread()
	case "today":
		if w.feast != nil {
			return 1
		}
	}
	return 0
}

// frame draws the machine; dy: it is still so far down.
func (p *computer) frame(g *Game, dy int) {
	g.block(2, dy, 636, 358, cEdge, 4, 2, 1, 1)
	g.block(4, 2+dy, 632, 354, cPaper, 4, 2, 1, 1)
	g.block(pcX-2, pcY-2+dy, pcW+4, pcH+4, cEdge, 1)
	g.C.Rect(pcX, pcY+dy, pcW, pcH, px.Ink[1])
}

// ---- small things that all pages use

// block is a box whose corners are stairs: row i begins steps[i] double pixels further in.
func (g *Game) block(x, y, w, h int, k uint8, steps ...int) {
	for i, s := range steps {
		g.C.Rect(x+s*2, y+i*2, w-s*4, 2, k)
		g.C.Rect(x+s*2, y+h-2-i*2, w-s*4, 2, k)
	}
	g.C.Rect(x, y+len(steps)*2, w, h-len(steps)*4, k)
}

func (g *Game) cross(x, y int, k uint8) {
	for i := range 5 {
		g.C.Rect(x+i*2, y+i*2, 2, 2, k)
		g.C.Rect(x+8-i*2, y+i*2, 2, 2, k)
	}
}

// stars draws a quality of 0..5.
func (g *Game) stars(x, y, q int) {
	for i := range 5 {
		s := "j_star"
		if i >= q {
			s = "j_nostar"
		}
		g.sprite(s, x+5+i*12, y+4, px.Opt{})
	}
}

// hearts draws n of of/20 hearts; a half one is a smaller one.
func (g *Game) hearts(x, y, n, of int) {
	for i := range of {
		s := "j_heart"
		if n < (i+1)*100/of {
			s = "j_noheart"
		}
		g.sprite(s, x+5+i*12, y+4, px.Opt{})
	}
}

// meter is a bar of w pixels.
func (g *Game) meter(x, y, w, h, n, most int, col uint8) {
	g.C.Rect(x, y, w, h, cEdge)
	g.C.Rect(x+2, y+2, w-4, h-4, px.Wood[6])
	v := (w - 4) * clamp(n, 0, most) / max(1, most) &^ 1
	g.C.Rect(x+2, y+2, v, h-4, col)
	if h > 8 {
		g.C.Rect(x+2, y+2, v, 2, px.Lighter[col])
	}
}

// pips shows a number of 0..5 as five small bars.
func (g *Game) pips(x, y, n int, col uint8) {
	for i := range 5 {
		k := px.Wood[6]
		if i < n {
			k = col
		}
		g.C.Rect(x+i*6, y, 4, 8, k)
	}
}

// chip is a small label; it gives its width.
func (g *Game) chip(x, y int, s string, fill, ink uint8) int {
	w := px.Text10.Width(s) + 10
	g.C.Rect(x+2, y, w-4, 14, fill)
	g.C.Rect(x, y+2, w, 10, fill)
	px.Text10.Text(g.C, x+5, y+1, s, ink, -1)
	return w + 4
}

var seasonShort = [4]Tx{T("Sp", "春"), T("Su", "夏"), T("Au", "秋"), T("Wi", "冬")}

// seasonChips shows in which seasons something is about.
func (g *Game) seasonChips(x, y int, l string) int {
	cols := [4]uint8{px.Pink[2], px.Green[3], px.Orange[2], px.Blue[4]}
	for i := range 4 {
		fill, ink := px.Wood[7], px.Wood[5]
		if strings.ContainsRune(l, rune('0'+i)) {
			fill, ink = cols[i], px.Grey[7]
		}
		x += g.chip(x, y, seasonShort[i].String(), fill, ink) - 1
	}
	return x
}

func (g *Game) line(x, y, w int) { g.C.Rect(x, y, w, 2, cSoft) }

// after reads the number behind a prefix.
func after(s, prefix string) (int, bool) {
	if !strings.HasPrefix(s, prefix) {
		return 0, false
	}
	n, err := strconv.Atoi(s[len(prefix):])
	return n, err == nil
}

// tiles lays n widgets in rows of cols and lets them scroll. draw paints number i and tells whether it is pointed at and was used; its
// name must be key + ":" + num(i).
func (p *computer) tiles(g *Game, key string, x, y, cols, rows, cw, ch, n int, draw func(i, x, y int) (hot, hit bool)) (at, used int) {
	at, used = -1, -1
	all := (n + cols - 1) / cols
	most := max(0, all-rows)
	top := clamp(p.top[key], 0, most)
	u, in := &g.ui, g.In
	if u.on {
		if in.Wheel != 0 && in.in(x, y, cols*cw+10, rows*ch) {
			top = clamp(top-sgn(in.Wheel), 0, most)
		}
		if f, ok := after(u.Focused(), key+":"); ok && !u.mouse {
			row := f / cols
			switch {
			case in.Rep(KDown) && row == top+rows-1 && top < most:
				top++
				f = min(f+cols, n-1)
				u.still = true
			case in.Rep(KUp) && row == top && top > 0:
				top--
				f -= cols
				u.still = true
			}
			if u.still {
				u.Focus(key + ":" + num(f))
				g.Sound("tick")
			}
			if row = f / cols; row < top {
				top = row
			} else if row >= top+rows {
				top = row - rows + 1
			}
		}
	}
	p.top[key] = top
	for i := top * cols; i < min(n, (top+rows)*cols); i++ {
		hot, hit := draw(i, x+i%cols*cw, y+(i/cols-top)*ch)
		if hot {
			at = i
		}
		if hit {
			used = i
		}
	}
	if most > 0 { // how far it is scrolled
		bh := rows*ch - 2
		kh := max(14, bh*rows/all)
		g.C.Rect(x+cols*cw+2, y, 4, bh, cSoft)
		g.C.Rect(x+cols*cw+2, y+(bh-kh)*top/most, 4, kh, px.Crab[3])
	}
	return
}

// chosen moves a choice: the arrows take it along, the mouse has to click.
func (p *computer) chosen(g *Game, key string, n, at, used int, id func(i int) string) int {
	if used >= 0 {
		p.sel[key] = id(used)
	} else if at >= 0 && !g.ui.mouse && g.ui.on {
		p.sel[key] = id(at)
	}
	for i := range n {
		if id(i) == p.sel[key] {
			return i
		}
	}
	if n > 0 {
		return 0
	}
	return -1
}

// ---- a question

type ask struct {
	text      string
	yes, no   string
	do        func()
	t         int
	dangerous bool
}

// Over leaves what is below visible.
func (a *ask) Over() {}

// Ask puts a question; do runs if the answer is yes.
func (g *Game) Ask(text, yes string, danger bool, do func()) {
	g.Push(&ask{text: text, yes: yes, no: pick("No", "算了"), do: do, dangerous: danger})
	g.Sound("tab")
}

// Run waits for the answer.
func (a *ask) Run(g *Game, on bool) {
	a.t++
	g.C.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(a.t*20, 110))
	l := px.Text12.Wrap(a.text, 250)
	h := len(l)*16 + 70
	x, y := W/2-140, H/2-h/2
	g.Panel(x, y, 280, h)
	for i, s := range l {
		px.Text12.Center(g.C, x, y+16+i*16, 280, s, cInk)
	}
	u := &g.ui
	u.begin("ask", on)
	if a.t == 1 {
		u.Focus("no")
	}
	yes := u.Button("yes", x+24, y+h-36, 108, 24, a.yes)
	no := u.Button("no", x+148, y+h-36, 108, 24, a.no)
	u.end()
	if on && (g.In.Press(KB) || g.In.Press(KMenu)) {
		no = true
	}
	if no {
		g.Pop()
	} else if yes {
		g.Pop()
		a.do()
	}
}

// ---- choosing something out of the bag

type picker struct {
	title string
	ok    func(i *Item) bool
	got   string
	top   computer // only for its lists
	t     int
}

// Over leaves the world visible.
func (q *picker) Over() {}

// Run shows what fits.
func (q *picker) Run(g *Game, on bool) {
	w, u := g.W, &g.ui
	if q.t++; q.t == 1 {
		q.top.top, q.top.sel = map[string]int{}, map[string]string{}
	}
	var l []Stack
	for _, s := range w.sorted("") {
		if i := Items[s.ID]; i != nil && q.ok(i) && (len(l) == 0 || l[len(l)-1].ID != s.ID) {
			s.N = w.count(s.ID)
			l = append(l, s)
		}
	}
	g.C.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(q.t*16, 90))
	x, y := W/2-172, 84
	g.Window(x, y, 344, 194, q.title, 0)
	u.begin("picker", on)
	at, used := q.top.tiles(g, "pick", x+16, y+32, 9, 4, 34, 34, len(l), func(i, sx, sy int) (bool, bool) {
		return u.Slot("pick:"+num(i), sx, sy, l[i].ID, l[i].N, false)
	})
	if at >= 0 {
		g.text(x+18, y+172, nameOf(l[at].ID))
	}
	u.end()
	if used >= 0 {
		q.got = l[used].ID
		g.Pop()
		return
	}
	if on && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
	}
}

// sorted gives what is in the bag, in the order of the book, the best first; kinds: "" or some kinds of items.
func (w *World) sorted(kinds string) (l []Stack) {
	for _, s := range w.Bag {
		if i := Items[s.ID]; i != nil && (kinds == "" || strings.Contains(" "+kinds+" ", " "+i.Kind+" ")) {
			l = append(l, s)
		}
	}
	for i := 1; i < len(l); i++ { // it is short, and nearly in order
		for j := i; j > 0; j-- {
			a, b := Items[l[j-1].ID], Items[l[j].ID]
			if a.Sort < b.Sort || a.Sort == b.Sort && l[j-1].Q >= l[j].Q {
				break
			}
			l[j-1], l[j] = l[j], l[j-1]
		}
	}
	return
}
