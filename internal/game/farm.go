package game

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Crop is a plant for the beds.
type Crop struct {
	ID      string
	Seasons string // digits; in the greenhouse everything grows
	Grow    int    // hours of growth until it is ripe
	Again   int    // hours until it carries again, 0: it is pulled out
	Yield   int
	Seed    int // price of a seed
}

// Crops by id, cropOrder in the order of the seed box.
var Crops = map[string]*Crop{}
var cropOrder []*Crop

const cropTable = `radish 03 16 0 1 4;tulip 0 30 0 1 8;pea 0 26 12 2 6;potato 0 34 0 2 6;strawberry 01 44 16 2 10;cabbage 02 38 0 1 8;garlic 03 34 0 2 6;tea 012 50 20 2 9;tomato 1 36 14 2 7;corn 12 48 0 2 8;watermelon 1 66 0 1 18;chili 1 34 12 2 7;blueberry 1 44 14 3 8;sunflower 12 44 0 1 9;eggplant 1 42 16 2 9;cucumber 1 28 12 2 6;rice 12 44 0 3 5;
pumpkin 2 62 0 1 16;carrot 02 24 0 2 5;sweetpotato 2 46 0 2 8;grape 2 54 18 3 10;wheat 012 26 0 3 4;soybean 12 34 0 3 5;napa 23 40 0 1 7;daikon 23 30 0 1 6;leek 023 30 0 2 6;frostberry 3 44 16 2 13;coffeebean 12 60 20 2 14;siliconbud 0123 80 0 1 30;starfruit 1 96 40 1 40`

func setCrops() {
	for _, l := range strings.Split(strings.ReplaceAll(cropTable, "\n", ""), ";") {
		f := strings.Fields(l)
		n := func(i int) int { v, _ := strconv.Atoi(f[i]); return v }
		c := &Crop{f[0], f[1], n(2), n(3), n(4), n(5)}
		Crops[c.ID] = c
		cropOrder = append(cropOrder, c)
		px.Get("p_" + c.ID)
		if Items[c.ID] == nil {
			panic("crop without an item: " + c.ID)
		}
	}
}

// Plot is a bed of earth, 16 x 16 pixels.
type Plot struct {
	In   string // place
	X, Y int    // in beds
	Crop string `json:",omitempty"`
	Age  int    `json:",omitempty"` // minutes of growth
	Wet  int    `json:",omitempty"` // minutes until it is dry
	Dry  int    `json:",omitempty"` // minutes without water
	Gene [3]int
	Rich int  `json:",omitempty"` // compost
	Dead bool `json:",omitempty"`
	Weed bool `json:",omitempty"`
	Cut  int  `json:",omitempty"` // how often it was harvested
}

func (p *Plot) ripe() bool { c := Crops[p.Crop]; return c != nil && !p.Dead && p.Age >= p.need() }

// need is the number of minutes of growth until the next harvest.
func (p *Plot) need() int {
	c := Crops[p.Crop]
	n := c.Grow
	if p.Cut > 0 {
		n = c.Again
	}
	return n * 60 * 100 / (100 + 9*p.Gene[0])
}

// stage is the number of the picture, 0..4.
func (p *Plot) stage() int {
	if p.ripe() {
		return 4
	}
	k := min(3, p.Age*4/max(1, p.need()))
	if p.Cut > 0 {
		k = 3
	}
	return k
}

type plotKey struct {
	in   string
	x, y int
}

func (p *Plot) key() plotKey { return plotKey{p.In, p.X, p.Y} }

// fieldSizes: how large the field is, by level: x, y, w, h in beds.
var fieldSizes = [][4]int{{90, 40, 7, 3}, {90, 40, 10, 4}, {90, 40, 13, 5}, {90, 39, 13, 7}}

// fieldPrices is what Bolt wants for the next size.
var fieldPrices = []int{0, 240, 620, 1400}

// inField tells whether a bed may be dug at a place.
func (w *World) inField(in string, x, y int) bool {
	switch in {
	case "land":
		f := fieldSizes[clamp(w.Fields-1, 0, len(fieldSizes)-1)]
		return x >= f[0] && y >= f[1] && x < f[0]+f[2] && y < f[1]+f[3]
	case "greenhouse":
		c := w.places[in].House.Cells[0]
		return y == 0 && x >= 0 && x < greenBeds && c != nil
	}
	return false
}

const greenBeds = 12 // beds in the greenhouse, along the back wall

// bedAt turns pixels into a bed.
func (w *World) bedAt(p *Place, x, y int) (int, int) {
	if p.House != nil {
		c := p.House.Cells[0]
		if y < c.Floorline()-14 || x < c.X+24 {
			return -1, -1
		}
		return (x - c.X - 24) / 18, 0
	}
	return fdiv(x, 16), fdiv(y, 16)
}

// bedPx is the middle of the lower edge of a bed.
func (w *World) bedPx(p *Place, x, y int) (int, int) {
	if p.House != nil {
		c := p.House.Cells[0]
		return c.X + 24 + x*18 + 9, c.Floorline() + 7
	}
	return x*16 + 8, y*16 + 14
}

func (w *World) plotHere(x, y int) *Plot { return w.plotAt[plotKey{w.here.ID, x, y}] }

// plotFor gives the bed that a point lies in, nil outside of the field.
func (w *World) plotFor(x, y int) *[2]int {
	if w.here.ID != "land" && w.here.ID != "greenhouse" {
		return nil
	}
	i, j := w.bedAt(w.here, x, y)
	if !w.inField(w.here.ID, i, j) {
		return nil
	}
	return &[2]int{i, j}
}

// seedNow is the packet that he sows from.
func (w *World) seedNow() *Lot {
	if len(w.Seeds) == 0 {
		return nil
	}
	w.SeedAt = clamp(w.SeedAt, 0, len(w.Seeds)-1)
	return &w.Seeds[w.SeedAt]
}

// plotTask says what there is to do at a bed: till sow water harvest weed clear feed, "" nothing.
func (w *World) plotTask(x, y int) string {
	p := w.plotHere(x, y)
	held := w.held()
	switch {
	case p == nil && w.here.ID == "greenhouse":
		if w.seedNow() != nil {
			return "sow"
		}
		return ""
	case p == nil:
		if held == "hoe" || held == "seeds" {
			return "till"
		}
		return ""
	case p.Weed:
		return "weed"
	case p.Dead:
		return "clear"
	case p.ripe():
		return "harvest"
	case p.Crop == "":
		if w.seedNow() != nil && held != "hoe" {
			return "sow"
		}
		if held == "hoe" && w.here.ID == "land" {
			return "fill"
		}
		return ""
	case held == "compost" && p.Rich == 0 && w.steered():
		return "feed"
	case p.Wet < 300:
		return "water"
	}
	return "look"
}

var taskNames = map[string]Tx{"till": T("Dig a bed", "翻一块地"), "sow": T("Sow ", "播种："), "water": T("Water", "浇水"), "harvest": T("Harvest ", "收获"), "weed": T("Pull weeds", "拔草"), "clear": T("Clear away", "清理"), "feed": T("Add compost", "施肥"), "fill": T("Level the bed", "填平"), "look": T("", "")}

func (w *World) plotHint(x, y int) string {
	t := w.plotTask(x, y)
	if t == "" {
		return ""
	}
	s := taskNames[t].String()
	p := w.plotHere(x, y)
	switch t {
	case "sow":
		s += nameOf(w.seedNow().Crop)
	case "harvest":
		s += nameOf(p.Crop)
	case "look":
		left := (p.need() - p.Age) / 60
		if !w.Clock.Own {
			left /= 3
		}
		s = nameOf(p.Crop) + pick(": about "+num(left+1)+" h", "：大约还要 "+num(left+1)+" 小时")
	}
	return s
}

// reach: how many beds a stroke of the hoe digs and a turn of the can waters, and how much more a tree or a rock gives.
func (w *World) reach(tool string) int { return [4]int{1, 2, 4, 6}[clamp(w.level(tool), 0, 3)] }

// span lists the beds that he reaches from where he stands, the one before him first.
func (w *World) span(task string, x, y int) [][2]int {
	l := [][2]int{{x, y}}
	switch task {
	case "till": // two rows, away from him
		n, dx, dy := w.reach("hoe"), 1, 1
		if hx, hy := w.hero.Px(); w.here.House == nil {
			bx, by := w.bedPx(w.here, x, y)
			dx, dy = 1-2*b2i(bx < hx), 1-2*b2i(by-6 < hy)
		}
		for i := range 3 {
			for j := range 2 {
				if at := [2]int{x + i*dx, y + j*dy}; len(l) < n && i+j > 0 && w.inField(w.here.ID, at[0], at[1]) && w.plotHere(at[0], at[1]) == nil {
					l = append(l, at)
				}
			}
		}
	case "water": // the nearest thirsty ones
		for r := 1; r < 5; r++ {
			for dy := -r; dy <= r; dy++ {
				for _, dx := range [2]int{abs(dy) - r, r - abs(dy)} {
					at := [2]int{x + dx, y + dy}
					if p := w.plotHere(at[0], at[1]); len(l) < w.reach("can") && p != nil && p.Crop != "" && !p.Dead && p.Wet < 900 && !slices.Contains(l, at) {
						l = append(l, at)
					}
				}
			}
		}
	}
	return l
}

// markBeds shows which beds that will be.
func (w *World) markBeds(g *Game, at *[2]int) {
	l := w.span(w.plotTask(at[0], at[1]), at[0], at[1])
	x0, y0, x1, y1 := 1<<20, 1<<20, -1<<20, -1<<20
	for _, q := range l {
		x, y := w.bedPx(w.here, q[0], q[1])
		x0, y0, x1, y1 = min(x0, x-8), min(y0, y-14), max(x1, x+8), max(y1, y+2)
	}
	v := g.view
	x0, y0, x1, y1 = v.SX(x0)*2, v.SY(y0)*2, v.SX(x1)*2, v.SY(y1)*2
	g.markBox([4]int{x0 + 4, y0 + 4, x1 - x0 - 8, y1 - y0 - 8})
}

// tend does what there is to do at a bed.
func (w *World) tend(s *S, x, y int) {
	task := w.plotTask(x, y)
	bx, by := w.bedPx(w.here, x, y)
	s.FaceTo(bx, by-6)
	h := &w.hero.Actor
	if h.Dir == Front || h.Dir == Away {
		h.Dir = Right
		if bx < h.X>>8 {
			h.Dir = Left
		}
	}
	p := w.plotHere(x, y)
	all := w.span(task, x, y)
	switch task {
	case "till":
		s.Do("hoe")
		for _, q := range all {
			w.dig(w.here.ID, q[0], q[1])
			w.train(Farming, 1)
		}
		w.feel(0, -4, 0)
	case "fill":
		s.Do("hoe")
		w.unplot(p)
	case "sow":
		l := w.seedNow()
		if c := Crops[l.Crop]; w.here.ID == "land" && !strings.ContainsRune(c.Seasons, rune('0'+int(w.season()))) {
			w.g.Sound("no")
			w.g.Toast("seed:"+l.Crop, pick("Not in this season", "这个季节种不活"))
			s.Do("shake")
			return
		}
		s.Do("sow")
		if l = w.seedNow(); l == nil {
			return
		}
		if p == nil {
			p = w.dig(w.here.ID, x, y)
		}
		p.Crop, p.Gene, p.Age, p.Dry, p.Cut = l.Crop, l.Gene, 0, 0, 0
		l.N--
		if l.N <= 0 {
			w.Seeds = append(w.Seeds[:w.SeedAt], w.Seeds[w.SeedAt+1:]...)
			w.SeedAt = 0
		}
		w.stat("sown")
		w.train(Farming, 1)
	case "water":
		s.Do("water")
		for _, q := range all {
			if p := w.plotHere(q[0], q[1]); p != nil {
				p.Wet = 1500
				w.train(Farming, 1)
			}
		}
		w.feel(0, -2, 2)
	case "feed":
		if w.take("compost", 1) {
			s.Do("sow")
			p.Rich = 1
			w.g.Sound("rustle")
		}
	case "weed":
		s.Do("tug")
		p.Weed = false
		if w.rnd.P(40) {
			w.give("herb", 1, 0)
		}
	case "clear":
		s.Do("tug")
		p.Dead, p.Crop, p.Age, p.Cut = false, "", 0, 0
	case "harvest":
		s.Do("harvest")
		w.reap(p)
	case "look":
		s.Do("lookdown")
	}
}

// reap takes the fruit of a ripe bed.
func (w *World) reap(p *Plot) {
	c := Crops[p.Crop]
	if c == nil {
		return
	}
	r := w.rnd
	n := c.Yield
	for i := 0; i < p.Gene[1]; i++ {
		if r.P(30) {
			n++
		}
	}
	q := clamp(p.Gene[2]+r.In(-1, 1)+p.Rich+w.rank(Farming)/5, 0, 5)
	w.give(p.Crop, n, q)
	w.stat("harvested")
	w.train(Farming, 3)
	w.feel(0, -3, 14)
	if r.P(34) { // seeds for the next time
		w.addSeeds(p.Crop, w.bred(p), r.In(1, 2))
		w.g.Toast("seed:"+p.Crop, nameOf("seed:"+p.Crop))
	}
	w.crossing(p)
	if c.Again > 0 {
		p.Cut++
		p.Age = 0
	} else {
		p.Crop, p.Age, p.Cut, p.Rich = "", 0, 0, 0
	}
}

// bred gives the traits of the children: like the parent, now and then a little better, rarely worse.
func (w *World) bred(p *Plot) (g [3]int) {
	g = p.Gene
	for i := range g {
		switch n := w.rnd.N(100); {
		case n < 24+p.Rich*10:
			g[i]++
		case n > 91:
			g[i]--
		}
		g[i] = clamp(g[i], 0, 5)
	}
	return
}

// Two ripe neighbours can have a child that is neither.
var crossings = [][3]string{{"sunflower", "blueberry", "starfruit"}, {"strawberry", "blueberry", "frostberry"}, {"radish", "corn", "siliconbud"}, {"tea", "chili", "coffeebean"}, {"garlic", "radish", "leek"}, {"pea", "wheat", "soybean"}, {"carrot", "potato", "sweetpotato"}, {"cabbage", "leek", "napa"}, {"watermelon", "pumpkin", "grape"}}

func (w *World) crossing(p *Plot) {
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		q := w.plotAt[plotKey{p.In, p.X + d[0], p.Y + d[1]}]
		if q == nil || q.Crop == "" || q.Age*2 < q.need() {
			continue
		}
		for _, c := range crossings {
			if (c[0] == p.Crop && c[1] == q.Crop || c[1] == p.Crop && c[0] == q.Crop) && w.rnd.P(30) {
				w.addSeeds(c[2], [3]int{max(p.Gene[0], q.Gene[0]), max(p.Gene[1], q.Gene[1]), max(p.Gene[2], q.Gene[2])}, 1)
				w.g.Sound("fanfare")
				w.g.Toast("seed:"+c[2], pick("Something new came up: ", "长出了新东西：")+nameOf("seed:"+c[2]))
				if w.Flags["cross:"+c[2]] == 0 {
					w.Flags["cross:"+c[2]] = 1
					w.note(T(nameEn(p.Crop)+" and "+nameEn(q.Crop)+" had an idea together.", nameZh(p.Crop)+"和"+nameZh(q.Crop)+"一起想出了一个主意。"), "seed:"+c[2])
				}
				return
			}
		}
	}
}

func nameEn(id string) string {
	if i := Items[id]; i != nil {
		return i.Name.En
	}
	return id
}

func nameZh(id string) string {
	if i := Items[id]; i != nil {
		return i.Name.Zh
	}
	return id
}

func (w *World) dig(in string, x, y int) *Plot {
	k := plotKey{in, x, y}
	if p := w.plotAt[k]; p != nil {
		return p
	}
	p := &Plot{In: in, X: x, Y: y}
	w.Plots = append(w.Plots, p)
	w.plotAt[k] = p
	return p
}

func (w *World) unplot(p *Plot) {
	if i := slices.Index(w.Plots, p); i >= 0 {
		w.Plots = slices.Delete(w.Plots, i, i+1)
		delete(w.plotAt, p.key())
	}
}

// addSeeds puts seeds into the box, equal ones together.
func (w *World) addSeeds(crop string, g [3]int, n int) {
	for i := range w.Seeds {
		if l := &w.Seeds[i]; l.Crop == crop && l.Gene == g {
			l.N += n
			return
		}
	}
	w.Seeds = append(w.Seeds, Lot{Crop: crop, Gene: g, N: n})
	w.sortSeeds()
}

func (w *World) sortSeeds() {
	var now *Lot
	if l := w.seedNow(); l != nil {
		c := *l
		now = &c
	}
	at := map[string]int{}
	for i, c := range cropOrder {
		at[c.ID] = i
	}
	sort.SliceStable(w.Seeds, func(i, j int) bool {
		a, b := w.Seeds[i], w.Seeds[j]
		if a.Crop != b.Crop {
			return at[a.Crop] < at[b.Crop]
		}
		return a.Gene[0]+a.Gene[1]+a.Gene[2] > b.Gene[0]+b.Gene[1]+b.Gene[2]
	})
	if now != nil {
		for i, l := range w.Seeds {
			if l.Crop == now.Crop && l.Gene == now.Gene {
				w.SeedAt = i
			}
		}
	}
}

// farmMinutes lets the plants grow.
func (w *World) farmMinutes(n int) {
	grow := n
	if !w.Clock.Own {
		grow = n * 3 // his real days are long enough
	}
	wet, air := w.wetNow(), w.airTo
	for _, p := range w.Plots {
		n, grow := n, grow
		if p.In == "land" {
			if wet {
				p.Wet = max(p.Wet, 1500)
			} else if air.Temp > 29 { // the heat drinks from the beds, too
				n = n * 3 / 2
			}
			if c := Crops[p.Crop]; c != nil && air.Temp < 3 && !strings.Contains(c.Seasons, "3") {
				grow /= 2
			}
		}
		if p.Crop == "" || p.Dead {
			p.Wet = max(0, p.Wet-n)
			continue
		}
		if p.Wet > 0 {
			k := grow
			if p.Weed {
				k /= 2
			}
			p.Age = min(p.Age+k, p.need())
			p.Wet = max(0, p.Wet-n)
			p.Dry = 0
		} else if !p.ripe() {
			p.Dry += n
			if p.Dry > 4*1440 {
				p.Dead = true
			}
		}
	}
	for _, d := range w.Sprinklers {
		if (w.Clock.Min()/10)%72 < (n+9)/10 {
			w.sprinkle(d)
		}
	}
}

// sprinkle waters the beds round a sprinkler.
func (w *World) sprinkle(d Drop) {
	r := 1
	if d.Q > 0 {
		r = 2
	}
	x, y := fdiv(d.X, 16), fdiv(d.Y, 16)
	for _, p := range w.Plots {
		if p.In == d.Place && abs(p.X-x) <= r && abs(p.Y-y) <= r {
			p.Wet = 1500
		}
	}
}

// farmDawn: weeds, the end of a season, birds.
func (w *World) farmDawn() {
	r := w.rnd
	s := w.season()
	eaten := ""
	for _, p := range w.Plots {
		if p.In != "land" {
			continue
		}
		if p.Crop == "" {
			p.Weed = p.Weed || r.P(12)
			continue
		}
		if c := Crops[p.Crop]; c != nil && !strings.ContainsRune(c.Seasons, rune('0'+int(s))) && !p.ripe() && r.P(50) {
			p.Dead = true
		}
		if !p.Dead && r.P(5) {
			p.Weed = true
		}
		if p.ripe() && w.Flags["scarecrow"] == 0 && r.P(6) && eaten == "" {
			eaten = p.Crop
			p.Crop, p.Age, p.Cut = "", 0, 0
		}
	}
	if eaten != "" {
		w.note(T("A crow ate one "+nameEn(eaten)+". It left a feather and no apology.", "乌鸦吃掉了一个"+nameZh(eaten)+"，留下一根羽毛，没有道歉。"), "feather")
		w.add("feather", 1, 0)
	}
	if s == 3 && w.season() == 3 && r.P(8) {
		w.Flags["frost"]++
	}
}

// drawPlots paints the beds on the ground and lets the plants stand up.
func (w *World) drawPlots(v *View) {
	if w.here.ID == "greenhouse" {
		for i := range greenBeds { // boxes along the wall
			x, y := w.bedPx(w.here, i, 0)
			p := w.plotAt[plotKey{"greenhouse", i, 0}]
			v.At(y-1, func() {
				v.Dot(x-8, y-7, 17, 7, px.Wood[3])
				v.Dot(x-8, y-7, 17, 1, px.Wood[5])
				c := px.Earth[3]
				if p != nil && p.Wet > 0 {
					c = px.Earth[2]
				}
				v.Dot(x-7, y-6, 15, 2, c)
			})
			if p != nil {
				w.drawCrop(v, p, x, y-4)
			}
		}
		return
	}
	if w.here.ID != "land" {
		return
	}
	vw, vh := v.span()
	x0, y0 := v.X>>4, v.Y>>4
	f := fieldSizes[clamp(w.Fields-1, 0, len(fieldSizes)-1)]
	if f[0]*16 > x0+vw || (f[0]+f[2])*16 < x0 || f[1]*16 > y0+vh+20 || (f[1]+f[3])*16 < y0 {
		return
	}
	// the border of the field
	for x := f[0] * 16; x < (f[0]+f[2])*16; x += 3 {
		v.Dot(x, f[1]*16-2, 1, 1, px.Grass[2])
		v.Dot(x, (f[1]+f[3])*16+1, 1, 1, px.Grass[2])
	}
	for _, p := range w.Plots {
		x, y := p.X*16, p.Y*16
		if p.In != "land" || x+16 < x0 || x > x0+vw || y+16 < y0 || y-34 > y0+vh {
			continue
		}
		a, b, c := px.Earth[3], px.Earth[4], px.Earth[2]
		if p.Wet > 0 {
			a, b, c = px.Earth[2], px.Earth[3], px.Earth[1]
		}
		v.Dot(x+1, y+1, 14, 14, a)
		for j := range 3 {
			v.Dot(x+1, y+2+j*5, 14, 1, b)
			v.Dot(x+1, y+5+j*5, 14, 1, c)
		}
		if w.plotAt[plotKey{"land", p.X - 1, p.Y}] != nil {
			v.Dot(x-1, y+1, 2, 14, a)
			for j := range 3 {
				v.Dot(x-1, y+2+j*5, 2, 1, b)
				v.Dot(x-1, y+5+j*5, 2, 1, c)
			}
		}
		if p.Rich > 0 {
			for i := range 4 {
				k := hash(p.X*4+i, p.Y, 141)
				v.Dot(x+2+k%12, y+2+k>>4%12, 1, 1, px.Gold[2])
			}
		}
		w.drawCrop(v, p, x+8, y+13)
	}
}

func (w *World) drawCrop(v *View, p *Plot, x, y int) {
	if p.Weed {
		q := px.Get("p_weed")
		v.At(y+1, func() { v.Put(q.At(v.T), x, y, px.Opt{}) })
	}
	if p.Crop == "" {
		return
	}
	s := px.Get("p_" + p.Crop)
	k := p.stage()
	pic := s.F[min(k, len(s.F)-1)]
	if p.Dead {
		pic = px.Get("p_dead").F[0]
	}
	v.At(y, func() {
		v.Put(pic, x, y, px.Opt{Flip: hash(p.X, p.Y, 142)&1 == 0 && k < 4})
		if k == 4 && !p.Dead && (v.T/8+p.X*5+p.Y*3)%40 < 3 {
			v.Dot(x-3+(p.X*7+v.T/40)%7, y-6-(p.Y*5+v.T/40)%7, 1, 1, px.Glow[4])
		}
	})
	if k > 1 {
		v.casters = append(v.casters, px.Caster{P: pic, X: v.SX(x), Y: v.SY(y), Deep: 4})
	}
}

// ---- shipping

// sellCrate turns what lies in the crate into coins, at night.
func (w *World) sellCrate() {
	sum, n := 0, 0
	for _, s := range w.Crate {
		sum += w.worth(s.ID, s.Q) * s.N
		n += s.N
	}
	w.Crate = nil
	if n > 0 {
		w.Coins += sum
		w.Count["earned"] += sum
		w.post("pagu", T(num(n)+" things sold from your crate for "+num(sum)+" coins. I kept the crate. No, here it is.", "你箱子里的 "+num(n)+" 件东西卖了 "+num(sum)+" 枚钱币。箱子我留下了。开玩笑的，还你。"), "", 0)
	}
}

// worth is the price of a thing with its stars.
func (w *World) worth(id string, q int) int {
	i := Items[id]
	if i == nil {
		return 0
	}
	return max(1, i.Price*(100+q*20)/100)
}

// growTree lets a planted tree stand in the land.
func (w *World) growTree(d Drop) {
	p := w.places[d.Place]
	if p == nil || !px.Has(d.ID) {
		return
	}
	t := p.Add(d.ID, d.X, d.Y)
	t.Use = "shake"
}
