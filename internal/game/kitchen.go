package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Cooking. After a recipe or out of his own head he chooses what goes in, cuts in rhythm, minds the heat and adds a pinch of salt.
// Every way of cooking wants something else from the claws. The better it goes, the more stars the dish has. What he has cooked once he
// can cook again without ceremony.

const (
	kChoose = iota
	kCut
	kHeat
	kSeason
	kDone
	kQuick
)

// mark is a moment at which something has to be done.
type mark struct {
	at   int
	item int // which ingredient
	dir  int // salad is tossed to the left or to the right
	got  int // 0 not yet, 1 good, 2 perfect, -1 missed
}

type crumb struct {
	x, y, vx, vy, g, life int // 1/16 of a cell
	col                   uint8
}

type kitchen struct {
	t, st, step int
	tab, how    int
	l           computer // its lists
	free        []string // what he has put in for an idea of his own
	d           *Dish    // what it becomes, nil: nobody knows
	hows        string
	pot         []string
	q           int // stars of the ingredients, all together
	marks       []mark
	knife       int // ticks that the knife is still down
	cuts        int // of the present ingredient
	word        Tx
	wordT       int
	heat, vel   int // 0..1000
	zone, wide  int
	want        int // where the zone is moving to
	in, burn    int
	flip        int // ticks that he may still toss the pan; negative: the food is in the air
	flips, cups int
	level, tail int
	cup         int
	swing       int
	points      [3]int
	got         string
	stars       int
	first       bool
	bits        []crumb
}

func newKitchen(g *Game, t *Thing) Screen {
	return &kitchen{l: computer{top: map[string]int{}, sel: map[string]string{}}, how: 1}
}

// edible tells what may go into a pot.
func edible(i *Item) bool {
	switch i.Kind {
	case "crop", "pantry", "fish":
		return i.ID != "tulip"
	case "farm":
		return i.ID != "wool" && i.ID != "hay"
	case "wild":
		return i.Has("fruit") || i.Has("mush") || i.Has("nut") || i.Has("herb") || i.Has("veg")
	case "sea":
		return i.Has("sea") || i.Has("seafood")
	}
	return i.ID == "bread" || i.ID == "tofu" || i.ID == "rope" || i.ID == "icecrystal"
}

// known are the recipes that he has, those he can cook at once first.
func (w *World) known() (l []*Dish, ready int) {
	var later []*Dish
	for _, d := range Dishes {
		if _, ok := w.Recipes[d.ID]; !ok {
			continue
		}
		if w.gather(d) != nil {
			l = append(l, d)
		} else {
			later = append(later, d)
		}
	}
	return append(l, later...), len(l)
}

func methodOf(id string) int {
	for i, m := range methods {
		if m.ID == id {
			return i
		}
	}
	return 0
}

// begin takes the ingredients and lights the fire.
func (k *kitchen) begin(g *Game, how string, d *Dish, pot []string) {
	w := g.W
	k.d, k.hows, k.pot, k.q = d, how, pot, 0
	for _, id := range pot {
		q := 5
		for _, s := range w.Bag {
			if s.ID == id {
				q = min(q, s.Q)
			}
		}
		if w.take(id, 1) {
			k.q += q
		}
	}
	k.points, k.bits, k.free = [3]int{-1, -1, -1}, nil, nil
	k.next(g, kCut)
}

// next goes on to a stage.
func (k *kitchen) next(g *Game, step int) {
	k.step, k.st, k.marks, k.wordT = step, 0, nil, 0
	r := g.W.rnd
	fast := 0
	if k.d != nil {
		fast = min(k.d.Price/30, 3)
	}
	switch step {
	case kCut:
		if k.hows == "brew" {
			k.next(g, kHeat)
			return
		}
		at, n := 80, 14-fast
		for i, id := range k.pot {
			p := One(r, []string{"x.x.x.x.", "x.x.xxx.", "x..x..x.", "xx..xx..", "x.xx.xx."})
			switch it := Items[id]; {
			case it.Has("egg"):
				p = "x..x...."
			case it.Has("milk") || it.Has("sauce") || it.Has("sweet") && it.Kind == "pantry" || it.Has("honey"):
				p = "x...x..."
			case it.Kind == "pantry":
				p = "x.xx.x.."
			}
			for j, ch := range p {
				if ch == 'x' {
					k.marks = append(k.marks, mark{at: at + j*n, item: i})
				}
			}
			at += len(p)*n + 2*n
		}
		k.cuts, k.knife = 0, 0
	case kHeat:
		k.heat, k.vel, k.in, k.burn, k.flip, k.flips = 0, 0, 0, 0, 0, 0
		k.zone, k.want, k.wide = 560, 560, 120+4*g.W.rank(Cooking)-fast*8
		switch k.hows {
		case "toss":
			at := 70
			for i := range 12 {
				k.marks = append(k.marks, mark{at: at, dir: r.N(2)*2 - 1})
				at += []int{34, 28, 24, 20}[i/3]
			}
		case "deep":
			at := 130
			for i := range 6 {
				k.marks = append(k.marks, mark{at: at, item: i})
				at += r.In(34, 62)
			}
		case "brew":
			k.cup, k.cups, k.level, k.tail = 0, 3, 0, 0
			for range k.cups {
				k.marks = append(k.marks, mark{at: r.In(56, 90)}) // how full it should be, of 100
			}
		}
	case kSeason:
		if k.hows == "brew" || k.hows == "blend" {
			k.finish(g)
			return
		}
		k.swing = r.N(256)
	}
}

// say shows a word for a moment.
func (k *kitchen) say(t Tx) { k.word, k.wordT = t, 34 }

var kPerfect, kGood, kMiss = T("Perfect!", "漂亮！"), T("Good", "不错"), T("Oh...", "哎呀")

// judge looks whether something was done in time.
func (k *kitchen) judge(g *Game, dir int) bool {
	best, d := -1, 99
	for i := range k.marks {
		if m := &k.marks[i]; m.got == 0 && abs(m.at-k.st) < d {
			best, d = i, abs(m.at-k.st)
		}
	}
	luck := g.W.rank(Cooking) / 4
	if best < 0 || d > 12 {
		return false
	}
	m := &k.marks[best]
	switch {
	case dir != 0 && m.dir != dir:
		m.got = -1
		k.say(kMiss)
	case d <= 3+luck:
		m.got = 2
		k.say(kPerfect)
	case d <= 8+luck:
		m.got = 1
		k.say(kGood)
	default:
		m.got = -1
		k.say(kMiss)
	}
	return m.got > 0
}

// late counts what was missed and gives the share of points, 0..100, once everything is over.
func (k *kitchen) late() (score int, over bool) {
	over = true
	for i := range k.marks {
		m := &k.marks[i]
		if m.got == 0 {
			if k.st-m.at > 12 {
				m.got = -1
				k.say(kMiss)
			} else {
				over = false
			}
		}
		score += max(0, m.got)
	}
	if len(k.marks) == 0 {
		return 50, true
	}
	return score * 50 / len(k.marks), over
}

func (k *kitchen) finish(g *Game) {
	w := g.W
	sum, n := 0, 0
	for i, p := range k.points {
		if p >= 0 {
			f := []int{35, 45, 20}[i]
			sum, n = sum+p*f, n+f
		}
	}
	total := sum / max(1, n)
	k.stars = min(4, total*4/88)
	if k.q >= 3*len(k.pot) || w.rank(Cooking) >= 8 {
		k.stars++
	}
	k.stars = clamp(k.stars, 0, 5)
	k.first = false
	switch {
	case k.burn > 200 || total < 12:
		k.got, k.stars = "burnt", 0
	case k.d == nil:
		k.got = "mystery"
	default:
		k.got = k.d.ID
		k.first = w.learn(k.got)
		w.Recipes[k.got]++
		w.Best["dish:"+k.got] = max(w.Best["dish:"+k.got], k.stars+1)
	}
	w.add(k.got, 1, k.stars)
	w.train(Cooking, 3+k.stars)
	w.day("cooked")
	w.feel(0, -6, 10+4*k.stars)
	k.step, k.st = kDone, 0
}

func (k *kitchen) toss(x, y, n int, col uint8) {
	for i := range n {
		h := hash(x+i, k.t, 71)
		k.bits = append(k.bits, crumb{x * 16, y * 16, h%25 - 12, -10 - h>>5%14, 2, 26 + h>>9%10, col})
	}
}

func (k *kitchen) steam(x, y int, col uint8) {
	h := hash(x, k.t, 73)
	k.bits = append(k.bits, crumb{x*16 + h%160 - 80, y * 16, h>>8%7 - 3, -8, 0, 50 + h>>12%20, col})
}

// Run cooks.
func (k *kitchen) Run(g *Game, on bool) {
	w := g.W
	k.t++
	if on {
		k.st++
	}
	if k.wordT > 0 {
		k.wordT--
	}
	if k.knife > 0 {
		k.knife--
	}
	k.scene(g)
	in := g.In
	if !on {
		in = &Input{}
	}
	hit := in.Press(KA) || in.MHit&1 != 0 || in.Press(KTool)
	hold := in.Is(KA) || in.MHeld&1 != 0 || in.Is(KTool)
	if k.step > kChoose && k.step < kDone && (in.Press(KB) || in.Press(KMenu)) { // in a hurry: he does it alone, not very well
		k.points[k.step-kCut] = 45
		if k.step == kSeason {
			k.finish(g)
		} else {
			k.next(g, k.step+1)
		}
		return
	}
	switch k.step {
	case kChoose:
		k.choose(g, on)
		if on && k.step == kChoose && (in.Press(KB) || in.Press(KMenu)) {
			g.Pop()
		}
	case kCut:
		k.cut(g, on, hit)
	case kHeat:
		switch k.hows {
		case "toss":
			k.mix(g, on, in)
		case "deep":
			k.fry(g, on, hit)
		case "brew":
			k.brew(g, on, hold)
		default:
			k.mind(g, on, hold, in)
		}
	case kSeason:
		k.season(g, on, hit)
	case kDone:
		k.serve(g, on)
	case kQuick:
		if k.st%14 == 1 {
			g.Sound(methods[methodOf(k.hows)].Snd)
		}
		if k.st%4 == 0 {
			k.steam(100, 34, px.Grey[7])
		}
		if k.st > 56 {
			d := k.d
			q := clamp(w.Best["dish:"+d.ID]-2, 0, 3)
			w.give(d.ID, 1, q)
			w.Recipes[d.ID]++
			w.train(Cooking, 1)
			w.day("cooked")
			k.step, k.st = kChoose, 0
		}
	}
	if k.wordT > 0 {
		s := k.word.String()
		col := px.Gold[5]
		if k.word == kMiss {
			col = px.Red[5]
		}
		y := 262 - min(34-k.wordT, 6)
		x := W/2 - px.Text12.Width(s)
		px.Text12.Big(g.C, x+2, y+2, s, px.Ink[1])
		px.Text12.Big(g.C, x, y, s, col)
	}
}

// ---- the picture: 160 x 90 cells of four pixels

func (k *kitchen) box(g *Game, x, y, w, h int, col uint8) { g.C.Rect(x*4, y*4, w*4, h*4, col) }

func (k *kitchen) put(g *Game, name string, x, y int, o px.Opt) {
	g.pic(px.Get("c_"+name).At(k.t), x*4, y*4, 4, o)
}

const (
	kTop = 52  // the row of the counter
	kWin = 129 // the middle of the window
)

func (k *kitchen) scene(g *Game) {
	c, w, q := g.C, g.W, &g.view.Hour
	// tiles
	for y := 0; y < kTop; y += 8 {
		for x := 0; x < 160; x += 10 {
			a := px.Wood[8]
			if y == 40 {
				a = px.Sea[5]
				if x/10&1 == 0 {
					a = px.Sea[4]
				}
			}
			k.box(g, x, y, 10, 8, px.Wood[7])
			k.box(g, x, y, 9, 7, a)
		}
	}
	// window and sky
	for y := 5; y < 36; y++ {
		c.Box((kWin-23)*4, y*4, 46*4, 4, px.Mix(q.top, q.low, (y-4)*256/36))
	}
	for i := range 2 { // hills, the far ones in the haze
		base := px.Pal[[2]uint8{px.Pine[3], px.Leaf[3]}[i]]
		if w.season() == 3 {
			base = px.Mix(base, px.RGB(226, 234, 242), 170)
		}
		col := px.Mix(q.under(base), q.distance(), [2]int{160, 60}[i])
		for x := range 46 {
			y := 30 + i*3 - noise(x+i*50, i, 17-i*4, 71)*(7-i)>>8
			c.Box((kWin-23+x)*4, y*4, 4, (36-y)*4, col)
		}
	}
	a := w.nowAir()
	for i := range a.Rain / 12 {
		h := hash(i, 7, 77)
		y := (h>>8 + k.t*2) % 124
		c.Glaze((kWin-23)*4+h%184, 20+y, 2, 8, px.RGB(210, 230, 250), 130)
	}
	for i := range a.Snow / 8 {
		h := hash(i, 9, 77)
		y := (h>>8 + k.t/3) % 124
		c.Glaze((kWin-23)*4+(h+px.Sin(k.t+h)>>11)&127, 20+y, 4, 4, 0xFFFFFF, 220)
	}
	k.put(g, "window", kWin, 38, px.Opt{})
	k.put(g, "shelf", 31, 28, px.Opt{})
	k.put(g, "rail", 82, 24, px.Opt{})
	if d := g.view.Dark; d > 60 { // in the evening only the lamp over the stove is on
		c.Glaze(0, 0, W, kTop*4, px.RGB(40, 22, 60), min(110, d/2))
		for r := 5; r > 0; r-- {
			c.Glaze((100-r*9)*4, 0, r*72, kTop*4, px.RGB(255, 190, 100), 9)
		}
	}
	// he stands behind the counter
	o := w.Wear
	if l := LookOf("chef"); l != nil {
		skin := o.Skin
		o = l.Outfit
		o.Skin = skin
	}
	clip := map[int]string{kChoose: "think", kCut: "idle_look", kSeason: "give", kDone: "cheer", kQuick: "wok"}[k.step]
	x := 36
	switch k.step {
	case kCut:
		if k.knife > 0 {
			clip = "chop"
		}
		x = 48
	case kHeat:
		if clip = methods[methodOf(k.hows)].Clip; k.hows == "brew" {
			clip = "give"
		} else if k.hows == "bake" {
			clip = "lookr"
		}
	case kDone:
		if k.got == "burnt" {
			clip = "facepalm"
		}
	}
	if k.step != kDone {
		g.figure(&o, x*4, kTop*4+14, 4, [4]int{0, 0, W, kTop * 4}, clip)
	}
	// the counter
	k.box(g, 0, kTop, 160, 6, px.Wood[6])
	k.box(g, 0, kTop, 160, 1, px.Wood[7])
	k.box(g, 0, kTop+6, 160, 32, px.Wood[4])
	k.box(g, 0, kTop+6, 160, 1, px.Wood[2])
	for x := 2; x < 160; x += 40 {
		k.box(g, x, kTop+9, 36, 26, px.Wood[3])
		k.box(g, x+1, kTop+10, 34, 24, px.Wood[4])
		k.box(g, x+15, kTop+13, 6, 1, px.Gold[4])
	}
	if cold := k.hows == "toss" || k.hows == "blend"; k.step == kChoose || k.step != kCut && !cold {
		k.put(g, "stove", 112, kTop+11, px.Opt{})
	}
	n := 0
	for i := range k.bits {
		b := k.bits[i]
		b.x, b.y, b.vy, b.life = b.x+b.vx, b.y+b.vy, b.vy+b.g, b.life-1
		if b.life > 0 {
			k.bits[n] = b
			n++
		}
	}
	k.bits = k.bits[:n]
}

// crumbs are drawn last.
func (k *kitchen) crumbs(g *Game) {
	for _, b := range k.bits {
		if b.g == 0 {
			g.C.Glaze(b.x>>4*4, b.y>>4*4, 8, 8, px.Pal[b.col], min(b.life*5, 120))
		} else {
			k.box(g, b.x>>4, b.y>>4, 1, 1, b.col)
		}
	}
}

// food draws a thing from the bag, a pixel as large as the cells of the kitchen.
func (k *kitchen) food(g *Game, id string, x, y int, o px.Opt) { g.iconAt(id, x*4, y*4, 4, o) }

// mainColour is the colour that a thing has most of.
func mainColour(id string) uint8 {
	p, m := picOf(id)
	if p == nil {
		return px.Wood[5]
	}
	var n [256]int
	for y := range p.H {
		for x := range p.W {
			if v := p.P[y*p.Stride+x]; v != 0 {
				if m != nil {
					v = m[v]
				}
				n[v]++
			}
		}
	}
	best := uint8(0)
	for i := 1; i < 256; i++ {
		c := px.Pal[i]
		if n[i] > n[best] && c&255+c>>8&255+c>>16&255 > 200 {
			best = uint8(i)
		}
	}
	return best
}

func (k *kitchen) flames(g *Game, x, y, n, tall int) {
	for i := range n {
		h := hash(i, k.t/5, 75)
		f := 1 + tall*(h%5+2)/8
		k.box(g, x+i*3, y-f, 2, f, px.Glow[1])
		if f > 2 {
			k.box(g, x+i*3, y-f/2, 2, f/2, px.Glow[2])
		}
	}
}

// strip is the dark board at the lower edge on which a stage is explained and measured.
func (k *kitchen) strip(g *Game, head, help Tx) {
	c := g.C
	g.block(20, 262, W-40, 88, px.Ink[1], 1)
	g.block(22, 264, W-44, 84, px.Ink[2], 1)
	px.Text12.Text(c, 34, 270, head.String(), px.Gold[4], -1)
	px.Text10.Right(c, W-34, 272, pick("Esc  let him do it", "Esc  让他自己来"), px.Ink[5])
	px.Text10.Center(c, 20, 333, W-40, help.String(), px.Wood[6])
}

// ---- first: what shall it be?

func (k *kitchen) choose(g *Game, on bool) {
	w, c, u := g.W, g.C, &g.ui
	g.Window(12, 12, 312, 336, pick("What shall we cook?", "做点什么？"), 0)
	u.begin("kitchen", on)
	u.Tabs(24, 40, 288, &k.tab, pick("Recipes", "菜谱"), pick("My own idea", "自由发挥"))
	if k.tab == 0 {
		k.recipes(g, w)
	} else {
		k.idea(g, w)
	}
	u.end()
	if u.tip == "" && k.step == kChoose {
		px.Text10.Outlined(c, 338, H-16, pick("Esc  leave the kitchen", "Esc  离开厨房"), px.Wood[8], px.Ink[1])
	}
}

func (k *kitchen) recipes(g *Game, w *World) {
	u := &g.ui
	l, ready := w.known()
	at, used := k.l.tiles(g, "dish", 24, 68, 8, 7, 35, 35, len(l), func(i, x, y int) (hot, hit bool) {
		hot, hit = u.Slot("dish:"+num(i), x, y, l[i].ID, 1, k.l.sel["dish"] == l[i].ID)
		if i >= ready {
			g.C.Glaze(x+2, y+2, 28, 28, px.Pal[px.Wood[7]], 150)
		}
		return
	})
	g.dim(24, 322, pick("Can be cooked now: ", "现在能做：")+num(ready)+" / "+num(len(l)))
	i := k.l.chosen(g, "dish", len(l), at, used, func(i int) string { return l[i].ID })
	if i < 0 {
		return
	}
	d := l[i]
	x, y := 336, 12
	g.Panel(x, y, 292, 318)
	g.block(x+12, y+12, 76, 76, px.Wood[7], 1)
	g.iconAt(d.ID, x+50, y+50, 4, px.Opt{})
	px.Text12.Big(g.C, x+100, y+12, fitted(px.Text12, d.Name.String(), 92), cInk)
	best := w.Best["dish:"+d.ID] - 1
	g.stars(x+100, y+42, max(0, best))
	if best < 0 {
		g.dim(x+166, y+39, pick("not yet cooked", "还没做过"))
	}
	m := methodOf(d.How)
	cx := x + 100 + g.chip(x+100, y+58, methods[m].Name.String(), px.Crab[3], px.Grey[7])
	if b := buffNames[d.Buff]; b.En != "" {
		g.chip(cx, y+58, b.String(), px.Sea[3], px.Grey[7])
	}
	px.Text10.Text(g.C, x+100, y+76, pick("Food ", "饱腹 ")+num(d.Food/10)+pick("   worth ", "   值 ")+num(d.Price), cDim, -1)
	g.line(x+12, y+96, 268)
	yy := y + 104
	for _, n := range d.Need {
		have := 0
		for _, s := range w.Bag {
			if it := Items[s.ID]; it != nil && it.Has(n.Tag) {
				have += s.N
			}
		}
		g.icon(tagIcon(n.Tag), x+14, yy-4, px.Opt{})
		g.text(x+48, yy+3, tagName(n.Tag))
		col := px.Green[3]
		if have < n.N {
			col = px.Red[3]
		}
		px.Text12.Right(g.C, x+274, yy+3, num(have)+" / "+num(n.N), col)
		yy += 27
	}
	g.para(x+14, max(yy+4, y+216), 264, d.Note.String(), cDim)
	pot := w.gather(d)
	if pot == nil {
		g.dim(x+14, y+286, pick("Something is missing.", "还差点东西。"))
		return
	}
	if u.Button("cook", x+14, y+280, 128, 26, pick("Light the fire", "开火")) || used >= 0 && !u.mouse {
		k.begin(g, d.How, d, pot)
		return
	}
	if best >= 0 && u.Button("quick", x+150, y+280, 128, 26, pick("As always", "照旧来一份")) {
		for _, id := range pot {
			w.take(id, 1)
		}
		k.d, k.hows, k.step, k.st = d, d.How, kQuick, 0
	}
}

func (k *kitchen) idea(g *Game, w *World) {
	u := &g.ui
	for i, m := range methods {
		x, y := 24+i%4*72, 68+i/4*24
		if u.Button("how"+num(i), x, y, 68, 20, m.Name.String()) {
			k.how = i
		}
		if k.how == i {
			g.C.Rect(x+2, y, 64, 2, px.Crab[3])
			g.C.Rect(x+2, y+18, 64, 2, px.Crab[3])
			g.C.Rect(x, y+2, 2, 16, px.Crab[3])
			g.C.Rect(x+66, y+2, 2, 16, px.Crab[3])
			g.C.Rect(x+6, y+8, 4, 4, px.Crab[3])
		}
	}
	left := map[string]int{}
	var l []string
	for _, s := range w.sorted("") {
		if i := Items[s.ID]; !edible(i) {
			continue
		}
		if left[s.ID] == 0 {
			l = append(l, s.ID)
		}
		left[s.ID] += s.N
	}
	for _, id := range k.free {
		left[id]--
	}
	at, used := k.l.tiles(g, "food", 24, 122, 8, 5, 35, 35, len(l), func(i, x, y int) (bool, bool) {
		return u.Slot("food:"+num(i), x, y, l[i], left[l[i]], false)
	})
	if at >= 0 {
		g.dim(24, 304, nameOf(l[at])+" ×"+num(left[l[at]]))
	}
	if len(l) == 0 {
		g.dim(24, 126, pick("Nothing in the bag that can be cooked.", "包里没有能下锅的东西。"))
	}
	if used >= 0 {
		if len(k.free) < 5 && left[l[used]] > 0 {
			k.free = append(k.free, l[used])
			g.Sound("pop")
		} else {
			g.Sound("no")
		}
	}
	x, y := 336, 12
	g.Panel(x, y, 292, 230)
	px.Text12.Big(g.C, x+16, y+12, pick("In the pot", "锅里"), cInk)
	for i := range 5 {
		id := ""
		if i < len(k.free) {
			id = k.free[i]
		}
		if _, hit := u.Slot("pot"+num(i), x+16+i*52, y+46, id, 1, false); hit && id != "" {
			k.free = append(k.free[:i:i], k.free[i+1:]...)
			g.Sound("pop")
			return
		}
		if i < 4 {
			px.Text12.Text(g.C, x+54+i*52, y+55, "+", cDim, -1)
		}
	}
	m := methods[k.how]
	s := pick("Choose up to five things and a way to cook them.", "选一到五样东西，再选一种做法。")
	if len(k.free) > 0 {
		d := cookWhat(m.ID, k.free)
		ok := false
		if d != nil {
			_, ok = w.Recipes[d.ID]
		}
		switch {
		case d == nil:
			s = One(NewRand(uint64(len(k.free)*31+k.how)), []Tx{T("No idea what this becomes. That never stopped anybody.", "不知道会变成什么，不过从来没人因此停手。"), T("The pot looks at him. He looks at the pot.", "锅看着他，他看着锅。"), T("Brave. Very brave.", "勇敢，非常勇敢。")}).String()
		case ok:
			s = pick("This will be: ", "这会变成：") + d.Name.String()
			g.iconAt(d.ID, x+146, y+150, 4, px.Opt{})
		default:
			s = pick("It smells as if this could become something!", "闻起来好像能成！")
			g.iconAt(d.ID, x+146, y+150, 4, px.Opt{Tint: px.Pal[px.Wood[5]], TintA: 255})
		}
	}
	g.para(x+16, y+92, 262, s, cDim)
	if len(k.free) > 0 {
		if u.Button("cook", x+14, y+194, 128, 26, pick("Light the fire", "开火")) {
			k.begin(g, m.ID, cookWhat(m.ID, k.free), k.free)
			return
		}
		if u.Button("clear", x+150, y+194, 128, 26, pick("Take it out", "都拿出来")) {
			k.free = nil
		}
	}
}

// ---- second: the knife

func (k *kitchen) cut(g *Game, on, hit bool) {
	c := g.C
	now := len(k.pot) - 1
	for i := len(k.marks) - 1; i >= 0; i-- { // the ingredient whose turn it is
		if k.marks[i].got == 0 || k.st-k.marks[i].at < 16 {
			now = k.marks[i].item
		}
	}
	done := 0
	for _, m := range k.marks {
		done += b2i(m.item == now && m.got != 0)
	}
	k.put(g, "board", 84, kTop+4, px.Opt{})
	for i := now + 1; i < len(k.pot); i++ { // what is still waiting
		g.iconAt(k.pot[i], (12+i*9-now*9)*4, (kTop+1)*4, 2, px.Opt{})
	}
	it := Items[k.pot[now]]
	pour, egg, dust := it.Has("milk") || it.Has("sauce") || it.Has("honey"), it.Has("egg"), it.Kind == "pantry" && !it.Has("tofu") && !it.Has("noodle")
	knife := !pour && !egg && !dust
	if on && hit {
		k.knife = 8
		if k.judge(g, 0) {
			switch {
			case pour:
				g.Sound("pour")
				k.toss(84, 46, 3, px.Lighter[mainColour(it.ID)])
			case egg:
				g.Sound("crack")
				k.toss(84, 46, 4, px.Wood[8])
			case dust:
				g.Sound("rustle")
				k.toss(84, 44, 6, px.Grey[7])
			default:
				g.Sound("chop")
				k.toss(82+done*3, 48, 3, mainColour(it.ID))
			}
		} else {
			g.Sound("tick")
		}
	}
	// the thing in slices
	if knife {
		p, _ := picOf(it.ID)
		if p != nil {
			n := done + 1
			for i := range n {
				a, b := p.W*i/n, p.W*(i+1)/n
				x := 84*4 - p.W*2 + a*4 + (i*2-n+1)*3
				off := c.Clip(x, 0, (b-a)*4, H)
				g.iconAt(it.ID, x-a*4+p.W*2, (kTop+2)*4-p.H*2, 4, px.Opt{})
				off()
			}
		}
		ky := 42
		if k.knife > 3 {
			ky = 51
		} else if k.knife > 0 {
			ky = 47
		}
		k.put(g, "knife", 90+done*2, ky, px.Opt{})
	} else {
		k.put(g, "bowl", 84, kTop+4, px.Opt{})
		dy := 0
		if k.knife > 3 {
			dy = 4
		}
		k.food(g, it.ID, 84, 26+dy, px.Opt{})
		if pour && k.knife > 0 {
			k.box(g, 83, 33+dy, 2, 6, px.Lighter[mainColour(it.ID)])
		}
	}
	k.crumbs(g)
	k.strip(g, T("Cut in rhythm", "跟着节奏备菜"), T("Space, E or a click when a mark is on the line", "标记碰到线的时候，按空格、E 或点一下"))
	k.lane(g, func(m *mark, x int, col uint8) {
		c.Rect(x-3, 293, 6, 26, col)
		if m.got == 0 {
			c.Rect(x-5, 291, 10, 4, col)
		}
	})
	last := -1
	for i := range k.marks { // where the next ingredient begins
		if m := &k.marks[i]; m.item != last {
			last = m.item
			if x := 150 + (m.at-k.st)*3 - 34; x > 40 && x < W-60 {
				g.iconAt(k.pot[m.item], x+7, 306, 1, px.Opt{})
			}
		}
	}
	if score, over := k.late(); over && len(k.marks) > 0 && k.st > k.marks[len(k.marks)-1].at+30 {
		k.points[0] = score
		k.next(g, kHeat)
	}
}

// lane lets the marks run towards the line.
func (k *kitchen) lane(g *Game, draw func(m *mark, x int, col uint8)) {
	c := g.C
	c.Rect(34, 290, W-68, 32, px.Ink[0])
	c.Rect(34, 305, W-68, 2, px.Ink[3])
	off := c.Clip(34, 286, W-68, 40)
	for i := range k.marks {
		m := &k.marks[i]
		x := 150 + (m.at-k.st)*3
		if x < 30 || x > W {
			continue
		}
		col := px.Crab[3]
		switch m.got {
		case 1:
			col = px.Gold[3]
		case 2:
			col = px.Glow[2]
		case -1:
			col = px.Ink[4]
		}
		draw(m, x&^1, col)
	}
	off()
	col := px.Wood[8]
	if k.knife > 0 {
		col = px.Glow[2]
	}
	c.Rect(149, 286, 2, 40, col)
	c.Rect(145, 284, 10, 2, col)
	c.Rect(145, 326, 10, 2, col)
}

// ---- third: the fire, in six ways

// mix tosses a salad: to the left, to the right.
func (k *kitchen) mix(g *Game, on bool, in *Input) {
	c := g.C
	dir := 0
	switch {
	case in.Press(KLeft) || in.MHit&1 != 0 && in.MX < W/2:
		dir = -1
	case in.Press(KRight) || in.MHit&1 != 0:
		dir = 1
	}
	if on && dir != 0 {
		k.knife = 10
		k.swing = dir
		if k.judge(g, dir) {
			g.Sound("stir")
			k.toss(84+dir*10, 38, 5, mainColour(k.pot[k.st%len(k.pot)]))
		} else {
			g.Sound("tick")
		}
	}
	lean := k.swing * min(k.knife, 5)
	for i, id := range k.pot {
		up := px.Sin(k.knife*12+i*40) * k.knife / 10 * 8 >> 14
		k.food(g, id, 84+(i*2-len(k.pot)+1)*5+lean, 36-abs(up), px.Opt{})
	}
	k.put(g, "bowl", 84+lean/2, kTop+4, px.Opt{})
	k.crumbs(g)
	k.strip(g, T("Toss it", "拌一拌"), T("Left and right as the arrows say, or click on that side of the window", "看箭头按左右键，或者点画面的左边、右边"))
	k.lane(g, func(m *mark, x int, col uint8) {
		for i := range 5 {
			c.Rect(x+m.dir*(4-i*2), 305-i*2, 2, 2+i*4, col)
		}
	})
	if score, over := k.late(); over && k.st > k.marks[len(k.marks)-1].at+34 {
		k.points[1] = score
		k.next(g, kSeason)
	}
}

// fry takes things out of the oil when they are golden.
func (k *kitchen) fry(g *Game, on, hit bool) {
	c := g.C
	if k.st%22 == 1 {
		g.Sound("sizzle")
	}
	k.flames(g, 94, kTop, 12, 3)
	first := -1
	for i := range k.marks {
		if k.marks[i].got == 0 && first < 0 {
			first = i
		}
	}
	if on && hit {
		if k.judge(g, 0) {
			g.Sound("pop")
		} else {
			g.Sound("tick")
		}
	}
	k.put(g, "fryer", 112, kTop+1, px.Opt{})
	for i := range k.marks {
		m := &k.marks[i]
		id := k.pot[m.item%len(k.pot)]
		x := 94 + i*7
		if m.got != 0 { // on the rack at the left
			o := px.Opt{Tint: px.Pal[px.Gold[3]], TintA: 90}
			if m.got < 0 {
				o = px.Opt{Tint: px.Pal[px.Ink[1]], TintA: 170}
			}
			g.iconAt(id, (56+i*8)*4, (kTop+1)*4, 2, o)
			continue
		}
		left := m.at - k.st
		if left > 100 {
			continue
		}
		y := 33 + px.Sin(k.st*3+i*50)>>13
		if left > 88 {
			y = 33 - (left-88)*2
		}
		if left == 88 {
			g.Sound("sizzle")
			k.toss(x, 32, 5, px.Orange[4])
		}
		ripe := clamp(256-left*3, 0, 256)
		g.iconAt(id, x*4, y*4, 2, px.Opt{Tint: px.Pal[px.Gold[3]], TintA: ripe * 110 / 256})
		if k.st%6 == i {
			k.toss(x, 34, 1, px.Orange[5])
		}
		if i == first || left < 60 { // the ring closes
			r := 9 + max(0, left)/4
			col := px.Grey[6]
			if abs(left) <= 8 {
				col = px.Glow[2]
			}
			for a := 0; a < 256; a += 8 {
				c.Rect((x*4+r*2*px.Cos(a)>>14)&^1, (y*4+r*2*px.Sin(a)>>14)&^1, 2, 2, col)
			}
		}
	}
	k.crumbs(g)
	k.strip(g, T("Out of the oil when it is golden", "炸到金黄就捞"), T("Space, E or a click when the ring has closed", "圆圈缩到最小时，按空格、E 或点一下"))
	for i := range k.marks {
		col := []uint8{px.Ink[4], px.Ink[3], px.Gold[3], px.Glow[2]}[k.marks[i].got+1]
		g.block(W/2-90+i*31, 298, 24, 16, col, 1)
	}
	if score, over := k.late(); over && k.st > k.marks[len(k.marks)-1].at+34 {
		k.points[1] = score
		k.next(g, kSeason)
	}
}

var brewColours = map[string]uint8{}

func brewColour(d *Dish) uint8 {
	if d == nil {
		return px.Purple[4]
	}
	switch d.ID {
	case "coffee":
		return px.Wood[2]
	case "latte", "milktea":
		return px.Wood[5]
	case "cocoa":
		return px.Wood[3]
	case "fruittea":
		return px.Orange[3]
	case "herbtea":
		return px.Leaf[5]
	case "ricewine":
		return px.Sand[4]
	}
	return px.Gold[3]
}

// brew fills three cups up to their lines; what is on its way out of the pot still falls after one lets go.
func (k *kitchen) brew(g *Game, on, hold bool) {
	col := brewColour(k.d)
	k.flames(g, 94, kTop, 12, 2)
	cx := func(i int) int { return 50 + i*22 }
	pouring := on && hold && k.st > 30 && k.cup < k.cups
	if pouring {
		k.tail = 12
		if k.st%14 == 0 {
			g.Sound("pour")
		}
	}
	if k.cup < k.cups {
		if k.tail > 0 {
			k.tail--
			if on {
				k.level += 9 // of 1000
			}
			if !pouring && k.tail == 0 {
				d := abs(k.level/10 - k.marks[k.cup].at)
				m := &k.marks[k.cup]
				m.item = k.level / 10
				switch {
				case d <= 4:
					m.got = 100
					k.say(kPerfect)
				case d <= 11:
					m.got = 70
					k.say(kGood)
				default:
					m.got = 25
					k.say(kMiss)
				}
				if m.item > 100 {
					m.got = 10
				}
				k.cup, k.level = k.cup+1, 0
				g.Sound("clink")
			}
		}
	}
	for i := range k.cups {
		x, lv := cx(i), 0
		if i < k.cup {
			lv = k.marks[i].item
		} else if i == k.cup {
			lv = k.level / 10
		}
		h := min(lv, 104) * 12 / 100
		k.box(g, x-6, kTop+1-h, 12, h, col)
		if h > 0 {
			k.box(g, x-6, kTop+1-h, 12, 1, px.Lighter[col])
		}
		k.put(g, "cup", x, kTop+3, px.Opt{})
		ly := kTop + 1 - k.marks[i].at*12/100
		k.box(g, x-10, ly, 3, 1, px.Crab[3])
		k.box(g, x+7, ly, 3, 1, px.Crab[3])
		if i == k.cup && k.tail > 0 {
			k.box(g, x-1, 24, 1+b2i(k.tail > 6), kTop+1-h-24, col)
			if lv > 100 {
				k.toss(x, 40, 2, col)
			}
		}
	}
	tx, ty := 112, kTop-1
	if k.cup < k.cups {
		tx, ty = cx(k.cup)+17, 30
		if k.tail == 0 {
			ty += px.Sin(k.t*3) >> 14
		}
	}
	k.put(g, "teapot", tx, ty, px.Opt{})
	k.crumbs(g)
	k.strip(g, T("Fill the cups up to the mark", "倒到线上"), T("Hold Space, E or the mouse button to pour. Some more always comes after.", "按住空格、E 或鼠标倒，松手后还会再流一点点"))
	for i := range k.cups {
		n := k.marks[i].got
		c := px.Ink[3]
		if n > 80 {
			c = px.Glow[2]
		} else if n > 50 {
			c = px.Gold[3]
		} else if n > 0 {
			c = px.Ink[5]
		}
		g.block(W/2-45+i*31, 298, 24, 16, c, 1)
	}
	if k.cup >= k.cups {
		if k.flips++; k.flips > 40 {
			k.points[1] = (k.marks[0].got + k.marks[1].got + k.marks[2].got) / 3
			k.next(g, kSeason)
		}
	}
}

// mind keeps the heat where it belongs: wok, pot, steamer, oven and mixer answer differently.
func (k *kitchen) mind(g *Game, on, hold bool, in *Input) {
	c, r := g.C, g.W.rnd
	const long = 560
	up, down, drag := 9, 6, 24
	switch k.hows {
	case "boil":
		up, down, drag = 6, 5, 30
	case "steam":
		up, down, drag = 5, 4, 34
	case "bake":
		up, down, drag = 4, 3, 40
	case "blend":
		up, down, drag = 14, 11, 16
	}
	if on {
		if hold {
			k.vel += up
		} else {
			k.vel -= down
		}
		k.vel -= k.vel / drag
		k.heat += k.vel / 8
		if k.heat < 0 || k.heat > 1000 {
			k.heat, k.vel = clamp(k.heat, 0, 1000), 0
		}
		if k.st%(110-10*b2i(k.hows == "fry")) == 0 {
			k.want = r.In(330, 800)
		}
		k.zone += sgn(k.want-k.zone) * min(abs(k.want-k.zone), 2+b2i(k.hows == "fry" || k.hows == "blend"))
	}
	ok := abs(k.heat-k.zone) < k.wide
	if on && k.st > 100 {
		k.in += b2i(ok)
		if k.heat > k.zone+k.wide {
			k.burn++
		}
	}
	snd := methods[methodOf(k.hows)].Snd
	if k.st%(46-k.heat/50) == 1 {
		g.Sound(snd)
	}
	hot := k.heat > k.zone+k.wide
	if k.st%max(2, 9-k.heat/140) == 0 {
		col := px.Grey[7]
		if hot {
			col = px.Ink[4]
		}
		k.steam(112, 34, col)
	}
	x := 112
	if k.hows != "blend" && k.hows != "bake" {
		k.flames(g, x-17, kTop, 12, 1+k.heat/150)
	}
	jump := func(i int) int { return abs(px.Sin(k.t*(3+k.heat/200)+i*47)) * (1 + k.heat/300) >> 14 }
	switch k.hows {
	case "fry":
		// now and then the pan wants to be tossed
		if on && k.flip == 0 && k.st > 120 && k.st < long && (k.st-120)%130 == 0 {
			k.flip = 56
			g.Sound("idea")
		}
		up := 0
		if k.flip > 0 {
			k.flip--
			if on && (in.Press(KUp) || in.MHit&2 != 0 || in.Wheel != 0) {
				k.flip = -36
				k.flips++
				k.say(kGood)
				g.Sound("swish")
				k.toss(x, 36, 6, px.Orange[4])
			}
			px.Text12.Big(c, x*4-26, 84+k.t/6&1*2, pick("Toss!", "颠锅！"), px.Glow[2])
		} else if k.flip < 0 {
			k.flip++
			f := -k.flip
			up = f * (36 - f) / 14
		}
		for i, id := range k.pot {
			k.food(g, id, x+(i*2-len(k.pot)+1)*5, 38-jump(i)-up, px.Opt{Tint: px.Pal[px.Gold[2]], TintA: k.st * 70 / long})
		}
		k.put(g, "wok", x, kTop-1, px.Opt{})
	case "boil":
		for i, id := range k.pot {
			k.food(g, id, x+(i*2-len(k.pot)+1)*5, 32-jump(i), px.Opt{})
		}
		k.put(g, "pot", x, kTop-1, px.Opt{})
		if hot { // it boils over
			k.toss(x-17+k.st%2*34, 34, 1, px.Grey[7])
		}
	case "steam":
		k.put(g, "steamer", x, kTop-1, px.Opt{})
		k.put(g, "steamlid", x, 28-b2i(k.heat > 500)*(k.t/5&1), px.Opt{})
	case "bake":
		k.put(g, "oven", x, kTop, px.Opt{})
		off := c.Clip((x-20)*4, 18*4, 160, 27*4)
		c.Glaze((x-20)*4, 18*4, 160, 27*4, px.RGB(255, 130, 40), 20+k.heat/9)
		id := "mystery"
		if k.d != nil {
			id = k.d.ID
		}
		pale := clamp(150-k.st*150/long, 0, 150)
		k.food(g, id, x, 37-k.st*3/long, px.Opt{Tint: px.Pal[px.Wood[7]], TintA: pale})
		k.flames(g, x-17, 47, 12, 3+k.heat/90)
		off()
	case "blend":
		col := px.Purple[4]
		if len(k.pot) > 0 {
			col = mainColour(k.pot[0])
		}
		sm := clamp(k.in*256/300, 0, 256)
		shake := 0
		if k.heat > 200 {
			shake = k.t/2&1 - k.t/3&1
		}
		k.box(g, x-9+shake, 26, 18, 21, col)
		for i := range 10 {
			h := hash(i, k.t/3, 79)
			k.box(g, x-8+shake+h%16, 27+h>>5%18, 2, 1, px.Lighter[col])
		}
		if sm < 200 {
			for i, id := range k.pot {
				a := k.t*(1+k.heat/200) + i*256/len(k.pot)
				g.iconAt(id, (x+shake+px.Cos(a)*4>>14)*4, (36+px.Sin(a*2)*4>>14)*4, 2, px.Opt{Alpha: 256 - sm})
			}
		}
		k.put(g, "blender", x+shake, kTop+4, px.Opt{})
	}
	k.crumbs(g)
	k.strip(g, []Tx{T("Mind the heat", "看着火候"), T("Not too fast", "别转太快")}[b2i(k.hows == "blend")], []Tx{T("Hold Space, E or the mouse button for more heat, let go for less", "按住空格、E 或鼠标加热，松开降温，让指针留在亮的一段里"), T("Hold for more heat. When the pan wants to be tossed: Up, W, or the right button", "按住加热，松开降温。喊“颠锅”时按上键、W 或鼠标右键")}[b2i(k.hows == "fry")])
	// the gauge
	const gx, gw = 60, 520
	c.Rect(gx-2, 292, gw+4, 24, px.Ink[0])
	for i := 0; i < gw; i += 4 {
		c.Box(gx+i, 294, 4, 20, px.Mix(px.Pal[px.Blue[2]], px.Pal[px.Red[3]], i*256/gw))
	}
	a, b := gx+max(0, k.zone-k.wide)*gw/1000, gx+min(1000, k.zone+k.wide)*gw/1000
	c.Rect(a&^1, 294, (b-a)&^1, 20, px.Mint[2])
	c.Rect(a&^1, 294, (b-a)&^1, 4, px.Mint[3])
	p := (gx + k.heat*gw/1000) &^ 1
	c.Rect(p-3, 288, 8, 32, px.Ink[0])
	col := px.Grey[7]
	if ok {
		col = px.Glow[2]
	}
	c.Rect(p-1, 290, 4, 28, col)
	c.Rect(gx, 324, gw, 4, px.Ink[0])
	c.Rect(gx, 324, gw*min(k.st, long)/long, 4, px.Gold[3])
	if k.burn > 60 && k.t/12&1 == 0 {
		px.Text12.Right(c, W-34, 288-20, pick("It is burning!", "要糊了！"), px.Red[4])
	}
	if k.st > long || k.burn > 200 {
		s := k.in * 100 / (long - 100)
		if k.hows == "fry" {
			s = s*85/100 + k.flips*5
		}
		k.points[1] = clamp(s*115/100, 0, 100)
		k.next(g, kSeason)
	}
}

// ---- fourth: a pinch of salt

func (k *kitchen) season(g *Game, on, hit bool) {
	c := g.C
	x := 112
	switch k.hows {
	case "fry":
		k.put(g, "wok", x, kTop-1, px.Opt{})
	case "boil":
		k.put(g, "pot", x, kTop-1, px.Opt{})
	case "steam":
		k.put(g, "steamer", x, kTop-1, px.Opt{})
	default:
		k.put(g, "bowl", x, kTop, px.Opt{})
	}
	k.crumbs(g)
	speed := 3 + b2i(k.d != nil && k.d.Price > 44)
	pos := px.Sin(k.swing+k.st*speed) >> 7 // -128..128
	if k.points[2] < 0 && on && hit && k.st > 10 {
		d := max(0, abs(pos)-g.W.rank(Cooking))
		switch {
		case d < 16:
			k.points[2] = 100
			k.say(kPerfect)
		case d < 48:
			k.points[2] = 70
			k.say(kGood)
		default:
			k.points[2] = 25
			k.say([]Tx{T("Salty!", "咸了！"), T("A bit bland", "淡了点")}[b2i(pos < 0)])
		}
		k.swing = pos
		k.st = 1000
		g.Sound("shutter")
	}
	dy := 0
	if k.points[2] >= 0 {
		pos = k.swing
		if t := k.st - 1000; t < 36 {
			dy = t / 4 & 1 * 2
			if t%6 == 0 {
				k.toss(x, 24, 3, px.Grey[7])
			}
		} else if t > 56 {
			k.finish(g)
			return
		}
	}
	k.put(g, "salt", x+pos/16, 22+dy, px.Opt{Upside: true})
	k.strip(g, T("A pinch of salt", "最后撒一撮盐"), T("Space, E or a click when the needle is in the middle", "指针摆到正中间时，按空格、E 或点一下"))
	const m = W / 2
	c.Rect(m-262, 292, 524, 24, px.Ink[0])
	for _, z := range [][3]int{{260, int(px.Red[2])}, {97, int(px.Gold[2])}, {33, int(px.Mint[2])}} {
		c.Rect(m-z[0], 294, z[0]*2, 20, uint8(z[1]))
	}
	c.Rect(m+pos*2-3, 288, 8, 32, px.Ink[0])
	c.Rect(m+pos*2-1, 290, 4, 28, px.Grey[7])
}

// ---- fifth: on the plate

var tasteWords = []Tx{T("Edible", "能吃"), T("Home-made", "家常味道"), T("Rather good", "挺不错"), T("Delicious", "真好吃"), T("His best", "拿手好菜"), T("Legendary", "传说级")}

func (k *kitchen) serve(g *Game, on bool) {
	w, c, u := g.W, g.C, &g.ui
	c.Glaze(0, 0, W, H, px.RGB(30, 16, 44), min(k.st*8, 130))
	const cx, cy = 370, 116
	if k.got != "burnt" { // the light behind it turns
		for j := range 30 {
			for i := range 80 {
				dx, dy := i*8+4-cx, j*8+4-cy
				for r := range 10 {
					a := r*256/10 + k.t/3
					if px.Cos(a)*dy-px.Sin(a)*dx >= 0 && dx*px.Sin(a+13)-dy*px.Cos(a+13) > 0 {
						c.Glaze(i*8, j*8, 8, 8, px.RGB(255, 214, 120), min(k.st*2, 20+k.stars*9))
						break
					}
				}
			}
		}
	}
	hop := max(0, 16-k.st)
	g.pic(px.Get("c_plate").At(0), cx, cy+82, 6, px.Opt{})
	g.iconAt(k.got, cx, cy+8-hop*hop/2+px.Sin(k.t*2)*2>>14&^1, 8, px.Opt{})
	if k.st%7 == 0 {
		col := px.Grey[7]
		if k.got == "burnt" {
			col = px.Ink[4]
		}
		k.steam(cx/4, 18, col)
	}
	o := w.Wear
	if l := LookOf("chef"); l != nil {
		skin := o.Skin
		o = l.Outfit
		o.Skin = skin
	}
	clip := []string{"cheer", "proud", "heartarms"}[len(k.got)%3]
	if k.got == "burnt" {
		clip = "facepalm"
	}
	g.figure(&o, 140, 230, 5, [4]int{0, 0, W, 228}, clip)
	k.crumbs(g)
	if k.st == 1 {
		if k.got == "burnt" {
			g.Sound("no")
		} else {
			g.Sound("clink")
		}
	}
	x, y := 60, 226+max(0, 20-k.st)*6
	g.Panel(x, y, W-120, 116)
	px.Text12.Big(c, x+20, y+14, nameOf(k.got), cInk)
	for i := range 5 {
		t := k.st - 24 - i*11
		if i < k.stars && t == 0 {
			g.Sound("pluck" + num([]int{0, 4, 7, 9, 12}[i]))
			k.toss(40+i*6, 60, 5, px.Gold[4])
		}
		s := "j_nostar"
		if i < k.stars && t >= 0 {
			s = "j_star"
		}
		g.sprite(s, x+26+i*22, y+54-2*b2i(t >= 0 && t < 5), px.Opt{})
	}
	if k.st > 24+k.stars*11 {
		s := tasteWords[k.stars]
		if k.got == "burnt" {
			s = T("Black on the outside, black on the inside. Consistent.", "外面是黑的，里面也是黑的，很统一。")
		}
		g.text(x+140, y+47, s.String())
	}
	if it := Items[k.got]; it != nil {
		g.dim(x+20, y+72, fitted(px.Text12, it.Note.String(), W-160))
	}
	if k.first && k.st > 40 {
		if k.st == 41 {
			g.Sound("fanfare")
		}
		s := pick("New recipe!", "新菜谱！")
		sw := px.Text12.Width(s) + 20
		g.block(x+W-120-sw-14, y-10, sw, 24, px.Crab[3], 1)
		px.Text12.Text(c, x+W-120-sw-4, y-5, s, px.Grey[7], -1)
	}
	u.begin("served", on && k.st > 30)
	if u.Button("eat", x+W-120-250, y+84, 112, 24, pick("Eat it while hot", "趁热吃")) {
		id := k.got
		g.Pop()
		w.run(&w.hero.Actor, true, func(s *S) { w.eat(s, id) })
	} else if u.Button("more", x+W-120-130, y+84, 112, 24, pick("Into the bag", "收进包里")) {
		k.step, k.st = kChoose, 0
	}
	u.end()
	if on && k.st > 30 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		k.step, k.st = kChoose, 0
	}
}
