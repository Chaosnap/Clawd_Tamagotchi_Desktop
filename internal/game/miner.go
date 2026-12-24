package game

import (
	"encoding/base64"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The mine, seen from the side, as if the mountain was cut open: forty levels of rock, another one every day. He digs by walking against
// the rock. The lamp on his helmet shows what is near, everything else is dark, but ores glint. Oil, pack and hearts are small, so one
// has to know when to turn back.

const (
	mT      = 16 // pixels of a cell
	mW      = 30 // cells from wall to wall
	mLevelH = 10 // rows of a level
	mHall   = 8  // rows of the hall above the first level
	mLevels = 40
	mH      = mHall + mLevels*mLevelH + 1
)

// What a cell is made of.
const (
	mAir uint8 = iota
	mRock
	mHard
	mPlate   // never breaks
	mBoulder // falls when nothing holds it
	mGate
)

// lump is one cell.
type lump struct {
	kind  uint8
	hurt  uint8 // how much of it is broken off
	ore   uint8 // 1 + its number in mineOres
	wet   uint8 // 0..8
	hot   bool  // what is wet is lava
	gas   uint8 // 0..8
	climb uint8 // 1: a ladder, 2: a rope
	wob   uint8 // ticks until a boulder falls
}

func (l *lump) hard() bool { return l.kind != mAir }

// mineOre: From tells how common it is in each of the five kinds of rock.
type mineOre struct {
	ID   string
	Gem  bool
	From [5]int
}

var mineOres = []mineOre{
	{"coal", false, [5]int{7, 4, 0, 4, 0}},
	{"copper", false, [5]int{9, 4, 0, 0, 0}},
	{"clay", false, [5]int{4, 0, 0, 0, 0}},
	{"siliconore", false, [5]int{3, 4, 4, 2, 9}},
	{"iron", false, [5]int{2, 8, 4, 3, 0}},
	{"quartz", true, [5]int{2, 4, 3, 0, 2}},
	{"amethyst", true, [5]int{0, 2, 1, 0, 0}},
	{"geode", false, [5]int{0, 1, 1, 1, 0}},
	{"goldore", false, [5]int{0, 1, 3, 6, 4}},
	{"icecrystal", true, [5]int{0, 0, 5, 0, 0}},
	{"sapphire", true, [5]int{0, 0, 2, 0, 1}},
	{"amber", false, [5]int{1, 0, 2, 2, 0}},
	{"topaz", true, [5]int{0, 0, 0, 3, 1}},
	{"ruby", true, [5]int{0, 0, 0, 2, 1}},
	{"thunderglass", true, [5]int{0, 0, 0, 2, 1}},
	{"emerald", true, [5]int{0, 0, 0, 1, 2}},
	{"starstone", true, [5]int{0, 0, 0, 0, 2}},
	{"prism", true, [5]int{0, 0, 0, 0, 1}},
}

func oreNumber(id string) uint8 {
	for i := range mineOres {
		if mineOres[i].ID == id {
			return uint8(i + 1)
		}
	}
	return 0
}

var mineLayers = [5]Tx{T("Earth", "泥土"), T("Stone", "岩石"), T("Ice", "寒冰"), T("Embers", "余烬"), T("Silicon", "硅")}

// Strength of the rock in each layer, twice the number of strokes with a poor pick.
var mineTough = [5]uint8{4, 6, 8, 10, 12}

// find is something that stands about in the mine.
type mineThing struct {
	Name  string // its picture
	Use   string // door board shop lift chest cart shroom crystal lantern bones beam vent ice guard
	X, Y  int    // pixels; the middle of its foot, or the point from which it hangs
	Open  bool
	Hangs bool
	Data  int
	t     int
	vy    int
}

// foe is something that lives there and does not like visitors.
type foe struct {
	kind         string // bat golem bug
	x, y, vx, vy int    // 1/256 of a pixel; the middle of its foot
	hp, st, t    int
	dir          int
	flash        int
	gone         bool
}

// nugget is something that lies about and wants to be picked up.
type nugget struct {
	id           string
	x, y, vx, vy int
	t            int
}

type mineBomb struct{ x, y, vx, vy, t int }

// mining is the whole mine with him in it.
type mining struct {
	g      *Game
	w      *World
	a      *arena
	seed   int
	day    int
	cells  []lump
	things []*mineThing
	foes   []*foe
	loot   []*nugget
	bombs  []*mineBomb
	guard  *guardian
	r      *Rand

	him          puppet
	x, y, vx, vy int // 1/256 of a pixel, the middle of his feet
	dir          int // -1 left, 1 right
	ground       bool
	onLadder     bool
	peak         int // the highest row of pixels since he left the ground
	jumpT        int // ticks since the key for jumping was pressed
	push         int // for how long he has leant against the rock
	swing        int // ticks of a stroke, 0: none
	aimX, aimY   int // the cell that is struck
	aimD         int // 0 to the side, 1 down, 2 up
	safe         int // ticks for which nothing hurts him
	breath       int
	eatT         int
	stun         int
	hearts, most int
	oil          int
	oilMost      int
	dark         int // ticks without any oil
	pack         []Stack
	load         int
	room         int // what goes into the pack
	tool         int // of mineTools
	beltT        int // ticks for which the belt is shown
	level        int
	deepest      int
	signT        int // the name of the level is shown
	t            int
	start        int
	words        []mineWord
	near         *mineThing
	words2       func(g *Game) // what a guardian says at the moment
	full         int
	over         int // > 0: he has fainted
	rescued      bool
	count        map[string]int // of this trip
	trip         [3]int         // cells broken, foes hit, ticks
	hint         int
	frag         bool // the first guardian had something that belongs outside
	brought      []Stack
	rode         bool // since he was in the hall he has taken the lift or was carried
	low          int  // how deep he has been since then
	ride         *mineRide
	in, out      int // 1/256 of a pixel: where the middle of the picture is
	camX, camY   int // the same in pixels
	bot          bool
	tiles        [5][2][16]px.Pic
}

// mineRide: in the lift, from one floor to another.
type mineRide struct {
	t, n, x0, y0, x1, y1 int
	mole                 bool // on the head of the mole, who digs his own way
	hurt                 bool // it has found him lying about
}

// mineWord is a word that rises from a place: +2 copper.
type mineWord struct {
	x, y, t int
	id      string
	text    string
	n       int
}

const mLiftX = 7*mT + 8 // all stations of the lift lie below each other

var mineTools = []string{"ladder", "rope", "bomb", "lampoil", "food"}

func mineLayer(level int) int { return clamp((level-1)/5, 0, 4) }

// levelAt gives the level of a row, 0: the hall.
func levelAt(row int) int {
	if row < mHall {
		return 0
	}
	return min((row-mHall)/mLevelH+1, mLevels)
}

func levelTop(level int) int { return mHall + (level-1)*mLevelH }

var mineWall = lump{kind: mPlate}

// at gives a cell; around the mine nothing breaks.
func (m *mining) at(x, y int) *lump {
	if x < 0 || x >= mW || y < 0 || y >= mH {
		mineWall = lump{kind: mPlate}
		return &mineWall
	}
	return &m.cells[y*mW+x]
}

func (m *mining) carve(x, y int) *lump {
	c := m.at(x, y)
	if x > 0 && x < mW-1 && c.kind != mPlate {
		*c = lump{}
	}
	return c
}

func (m *mining) set(x, y int, kind uint8) {
	if x > 0 && x < mW-1 && y >= 0 && y < mH {
		m.cells[y*mW+x] = lump{kind: kind}
	}
}

func (m *mining) add(name, use string, x, y int) *mineThing {
	t := &mineThing{Name: name, Use: use, X: x, Y: y}
	m.things = append(m.things, t)
	return t
}

// stand puts something on the floor below an open cell.
func (m *mining) stand(name, use string, x, y int) *mineThing {
	for y+1 < mH && !m.at(x, y+1).hard() {
		y++
	}
	return m.add(name, use, x*mT+mT/2, (y+1)*mT)
}

// ---- how a mine is made

func (w *World) newMining() *mining {
	day := w.Clock.Day()
	m := &mining{w: w, day: day, seed: w.Seed*31 + day*7919 + 5}
	m.cells = make([]lump, mW*mH)
	m.r = NewRand(uint64(m.seed))
	m.make()
	m.restore()
	return m
}

// make fills the whole mountain first and then opens it, from the top to the bottom.
func (m *mining) make() {
	for l := 1; l <= mLevels; l++ {
		m.makeRock(l)
	}
	for x := range mW { // the bottom of the world
		m.cells[(mH-1)*mW+x] = lump{kind: mPlate}
	}
	m.makeHall()
	for l := 1; l <= mLevels; l++ {
		m.makeLevel(l)
	}
	for y := mHall - 1; y < mHall+3; y++ { // the ladder of the shaft stays, whatever has been dug beside it
		for x := 21; x < 24; x++ {
			m.cells[y*mW+x] = lump{climb: uint8(b2i(x == 21))}
		}
	}
	m.putDown()
}

// putDown puts everything down that has lost its floor while the rest was dug.
func (m *mining) putDown() {
	n := 0
	for _, t := range m.things {
		x, y := t.X/mT, t.Y/mT
		if t.Hangs {
			if t.Use == "ice" && !m.at(x, y-1).hard() {
				continue
			}
			m.things[n] = t
			n++
			continue
		}
		if t.Use == "shop" && y > mHall {
			for i := x - 2; i <= x+1; i++ {
				m.set(i, y, mHard)
			}
		}
		for y < mH-1 && !m.at(x, y).hard() {
			y++
		}
		if t.Y = y * mT; m.at(x, y-1).hard() || m.at(x, y-1).hot || y < mHall && t.Y != (mHall-1)*mT {
			continue
		}
		m.things[n] = t
		n++
	}
	m.things = m.things[:n]
	n = 0
	for _, f := range m.foes {
		x, y := f.x>>8/mT, f.y>>8/mT
		if f.kind == "bat" {
			if m.at(x, y).hard() || !m.at(x, y-1).hard() {
				continue
			}
		} else {
			for y < mH-1 && !m.at(x, y).hard() {
				y++
			}
			if f.y = (y * mT) << 8; m.at(x, y-1).hard() || m.at(x, y-1).hot {
				continue
			}
		}
		m.foes[n] = f
		n++
	}
	m.foes = m.foes[:n]
}

func (m *mining) makeHall() {
	for y := range mHall {
		for x := range mW {
			c := &m.cells[y*mW+x]
			switch {
			case y < 2 || y == mHall-1 || x == 0 || x == mW-1:
				c.kind = mPlate
			case x < 2 && y < 5:
				c.kind = mPlate
			default:
				c.kind = mAir
			}
		}
	}
	floor := (mHall - 1) * mT
	m.add("", "door", 26, floor)
	m.add("q_board", "board", 72, floor)
	m.add("q_moleshop", "shop", 176, floor)
	m.add("q_lift", "lift", mLiftX, floor)
	for _, x := range []int{mLiftX, 230, 306} {
		m.add("q_beam", "beam", x, floor).Data = 1
		t := m.add("q_lantern", "lantern", x-28*b2i(x == mLiftX), 2*mT+20)
		t.Hangs = true
	}
	c := m.add("q_cart", "cart", 420, floor)
	c.Open = true
	for y := mHall - 1; y < mHall+3; y++ { // the shaft
		for x := 21; x < 24; x++ {
			m.cells[y*mW+x] = lump{}
		}
		m.at(21, y).climb = 1
	}
	m.at(21, mHall-2).climb = 1
}

// makeRock fills the ten rows of a level.
func (m *mining) makeRock(l int) {
	top := levelTop(l)
	for y := top; y < top+mLevelH; y++ {
		for x := range mW {
			c := &m.cells[y*mW+x]
			*c = lump{kind: mRock}
			switch {
			case x == 0 || x == mW-1:
				c.kind = mPlate
			case noise(x*8, y*10, 34, m.seed+3) > 172:
				c.kind = mAir
			case noise(x*8, y*8, 26, m.seed+11) > 196-min(l, 30):
				c.kind = mHard
			}
		}
	}
}

// makeLevel puts veins of ore into a level, holes, and in each half something to be found.
func (m *mining) makeLevel(l int) {
	r := NewRand(uint64(m.seed) + uint64(l)*7907)
	k, top := mineLayer(l), levelTop(l)
	if l%5 == 0 {
		m.makeArena(r, l, top)
		return
	}
	for range 9 + r.N(4) {
		m.vein(r, k, top)
	}
	halves := r.shuffle(2)
	shop := l%5 == 3
	for i, h := range halves {
		x0 := 1 + h*14
		if shop && i == 0 {
			m.makeShop(r, x0, top)
		} else if r.P(82) || l == 1 {
			m.feature(r, l, k, x0, top)
		}
	}
	if r.P(30) && l > 1 { // somebody has been here before
		x := r.In(3, mW-4)
		for y := top; y < top+mLevelH; y++ {
			m.carve(x, y)
			if c := m.at(x, y); !c.hard() && !r.P(9) {
				c.climb = 1
			}
		}
	}
	for i := 0; i < 60 && m.ores(top) < 18; i++ { // holes have taken too much of it
		m.vein(r, k, top)
	}
	for range r.In(2, 3+min(l/6, 3)) { // boulders wait in the rock
		x, y := r.In(2, mW-3), r.In(top+1, top+mLevelH-2)
		if c := m.at(x, y); c.kind == mRock && c.ore == 0 && m.at(x, y+1).hard() {
			m.set(x, y, mBoulder)
		}
	}
	for y := top; y < top+mLevelH; y++ { // small things in the open places
		for x := 1; x < mW-1; x++ {
			c := m.at(x, y)
			if c.hard() || c.wet > 0 || c.climb > 0 {
				continue
			}
			floor, roof := m.at(x, y+1).hard(), m.at(x, y-1).hard()
			switch n := r.N(100); {
			case floor && n < 9 && k != 3:
				m.stand("q_shroom", "shroom", x, y).Data = r.N(2)
			case floor && n < 13:
				m.stand("q_bones", "bones", x, y)
			case roof && k == 2 && n < 40:
				t := m.add("q_stalactite", "ice", x*mT+8, y*mT)
				t.Hangs = true
			case roof && !floor && n < 8+l/3 && k < 4 && l > 1:
				m.foes = append(m.foes, &foe{kind: "bat", x: (x*mT + 8) << 8, y: (y*mT + 9) << 8, hp: 1, dir: 1})
			case floor && k == 4 && n < 22:
				m.foes = append(m.foes, &foe{kind: "bug", x: (x*mT + 8) << 8, y: ((y + 1) * mT) << 8, hp: 1, dir: 1 - 2*r.N(2)})
			}
		}
	}
}

// vein lets ore grow in the rock of a level.
func (m *mining) vein(r *Rand, k, top int) {
	sum := 0
	for _, o := range mineOres {
		sum += o.From[k]
	}
	n, ore := r.N(sum), uint8(0)
	for i, o := range mineOres {
		if n -= o.From[k]; n < 0 {
			ore = uint8(i + 1)
			break
		}
	}
	x, y := r.In(1, mW-2), r.In(top, top+mLevelH-1)
	size := r.In(2, 5)
	if mineOres[ore-1].Gem {
		size = r.In(1, 3)
	}
	for range size * 2 {
		if c := m.at(x, y); (c.kind == mRock || c.kind == mHard) && c.ore == 0 && size > 0 {
			c.ore = ore
			size--
		}
		if r.P(50) {
			x = clamp(x+1-2*r.N(2), 1, mW-2)
		} else {
			y = clamp(y+1-2*r.N(2), top, top+mLevelH-1)
		}
	}
}

// ores counts the ore of a level.
func (m *mining) ores(top int) (n int) {
	for y := top; y < top+mLevelH; y++ {
		for x := range mW {
			n += b2i(m.at(x, y).ore > 0)
		}
	}
	return
}

// hollow opens a round room, and gives the row of its floor in the middle.
func (m *mining) hollow(r *Rand, cx, cy, rx, ry int) int {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			if dx, dy := (x-cx)*100/max(rx, 1), (y-cy)*100/max(ry, 1); dx*dx+dy*dy <= 11000+r.N(2600) {
				m.carve(x, y)
			}
		}
	}
	y := cy
	for !m.at(cx, y+1).hard() && y < cy+ry+2 {
		y++
	}
	return y
}

// feature puts something worth the way into one half of a level, 14 cells wide.
func (m *mining) feature(r *Rand, l, k, x0, top int) {
	cx, cy := x0+r.In(5, 8), top+r.In(3, 5)
	kinds := [5]string{"hollow hollow gallery gallery fossil geode nest", "hollow gallery gas gas nest geode crystals fossil", "lake lake lake crystals hollow nest fossil", "lava lava lava nest crystals hollow gas", "crystals crystals hollow gallery nest geode"}
	switch One(r, strings.Fields(kinds[k])) {
	case "hollow":
		y := m.hollow(r, cx, cy, r.In(4, 6), r.In(1, 2))
		if r.P(60) {
			m.stand("q_chest", "chest", cx+r.In(-1, 1), y)
		}
		m.bats(r, cx, cy, r.N(3))
	case "gallery": // an old tunnel with rails
		y := top + r.In(4, 6)
		for x := x0; x < x0+13; x++ {
			for j := y - 1; j <= y; j++ {
				m.carve(x, j)
			}
			if c := m.at(x, y+1); c.kind != mPlate {
				*c = lump{kind: mRock}
			}
			if (x-x0)%4 == 1 {
				m.add("q_beam", "beam", x*mT+8, (y+1)*mT)
			}
		}
		m.add("q_lantern", "lantern", (x0+3)*mT+8, (y-1)*mT+15).Hangs = true
		m.add("q_cart", "cart", (x0+r.In(7, 11))*mT+8, (y+1)*mT)
		if r.P(50) {
			m.golem(x0+r.In(2, 10), y)
		}
	case "fossil":
		y := top + r.In(3, 7)
		for i := range r.In(2, 3) {
			x := x0 + 2 + i*4 + r.N(2)
			if c := m.at(x, y+r.N(2)); c.kind != mPlate && c.kind != mAir {
				*c = lump{kind: mHard, ore: 200 + uint8(r.N(3))}
			}
		}
	case "geode": // hard outside, and what a glitter inside
		for y := cy - 2; y <= cy+2; y++ {
			for x := cx - 3; x <= cx+3; x++ {
				if d := (x-cx)*(x-cx)*4 + (y-cy)*(y-cy)*9; d <= 36 {
					m.set(x, y, mHard)
					if d <= 18 {
						m.carve(x, y)
					}
				}
			}
		}
		for x := cx - 1; x <= cx+1; x++ {
			m.stand("q_crystal", "crystal", x, cy)
		}
		m.at(cx-2, cy).ore, m.at(cx+2, cy).ore = oreNumber("amethyst"), oreNumber("geode")
	case "crystals":
		y := m.hollow(r, cx, cy, 5, 2)
		for x := cx - 4; x <= cx+4; x += 2 {
			if !m.at(x, y).hard() {
				m.stand("q_crystal", "crystal", x, y)
			}
		}
		m.bats(r, cx, cy, 1+r.N(2))
	case "nest":
		y := m.hollow(r, cx, cy, 5, 2)
		m.golem(cx-2, y)
		if l > 5 {
			m.golem(cx+3, y)
		}
		m.stand("q_chest", "chest", cx, y)
	case "gas":
		m.hollow(r, cx, cy, 3, 1)
		for y := cy - 1; y <= cy+1; y++ {
			for x := cx - 3; x <= cx+3; x++ {
				if c := m.at(x, y); !c.hard() {
					c.gas = 6
				}
			}
		}
	case "lake", "lava":
		hot := k == 3
		m.hollow(r, cx, cy, 6, 3)
		for y := cy + 4; y > cy; y-- { // from the bottom up
			for x := cx - 7; x <= cx+7; x++ {
				if c := m.at(x, y); !c.hard() && x > 0 && x < mW-1 && m.shut(x, y) {
					c.wet, c.hot = 8, hot
				}
			}
		}
		if !hot && r.P(70) {
			m.stand("q_chest", "chest", cx+r.In(-2, 2), cy)
		}
		if hot { // a bridge that has not been finished
			for x := cx - 2; x <= cx+2; x += 2 {
				m.set(x, cy, mHard)
			}
		}
	}
}

// shut tells whether water stays in a cell.
func (m *mining) shut(x, y int) bool {
	c := m.at(x, y+1)
	return c.hard() || c.wet > 0 || y >= levelTop(levelAt(y))+mLevelH-1
}

func (m *mining) bats(r *Rand, cx, cy, n int) {
	for i := range n {
		x, y := cx-2+i*2, cy
		for y > 1 && !m.at(x, y-1).hard() {
			y--
		}
		if !m.at(x, y).hard() {
			m.foes = append(m.foes, &foe{kind: "bat", x: (x*mT + 8) << 8, y: (y*mT + 9) << 8, hp: 1, dir: 1})
		}
	}
}

// golem lies asleep in a cell and looks like a boulder.
func (m *mining) golem(x, y int) {
	if !m.at(x, y).hard() {
		m.foes = append(m.foes, &foe{kind: "golem", x: (x*mT + mT/2) << 8, y: ((y + 1) * mT) << 8, hp: 3 + levelAt(y)/8, dir: -1})
	}
}

// makeShop: a branch of the mole's, with a lantern so that one finds it.
func (m *mining) makeShop(r *Rand, x0, top int) {
	y := top + 6
	for x := x0 + 2; x <= x0+10; x++ {
		for j := y - 2; j <= y; j++ {
			m.set(x, j, mAir)
		}
		m.set(x, y+1, mHard)
	}
	m.add("q_moleshop", "shop", (x0+6)*mT+8, (y+1)*mT).Data = 1
	for _, x := range []int{x0 + 3, x0 + 9} {
		m.add("q_lantern", "lantern", x*mT+8, (y-2)*mT+15).Hangs = true
	}
}

// makeArena: the last level of every kind of rock belongs to a guardian. Nobody can dig round him.
func (m *mining) makeArena(r *Rand, l, top int) {
	for x := 4; x <= 25; x++ {
		for y := top + 1; y <= top+8; y++ {
			m.cells[y*mW+x] = lump{}
			if x == 4 || x == 25 || y == top+1 || y == top+8 {
				m.cells[y*mW+x].kind = mPlate
			}
		}
	}
	for x := 13; x <= 16; x++ {
		m.carve(x, top)
	}
	won := m.w.Flags["mine:guard"] >= l
	for x := 14; x <= 15; x++ {
		m.cells[(top+1)*mW+x] = lump{}
		m.carve(x+5, top+9)
		m.cells[(top+8)*mW+x+5] = lump{kind: mGate}
		if won {
			m.cells[(top+8)*mW+x+5] = lump{}
		}
	}
	m.add("q_lift", "lift", mLiftX, (top+8)*mT).Data = l
	m.add("", "guard", 15*mT, (top+8)*mT).Data = l
	for _, x := range []int{10, 20} {
		m.add("q_lantern", "lantern", x*mT, (top+2)*mT+15).Hangs = true
	}
}

// ---- what was dug today stays dug, also when the game is closed in between

func (m *mining) keep() {
	b := make([]byte, (mW*mH+7)/8+(len(m.things)+7)/8)
	fresh := m.untouched()
	for i := range m.cells {
		if m.cells[i].kind == mAir && fresh[i] != mAir {
			b[i>>3] |= 1 << (i & 7)
		}
	}
	o := (mW*mH + 7) / 8
	for i, t := range m.things {
		if t.Open || t.Use == "gone" {
			b[o+i>>3] |= 1 << (i & 7)
		}
	}
	m.w.Dug, m.w.DugDay = base64.StdEncoding.EncodeToString(b), m.day
}

// untouched gives the kinds of all cells as they were in the morning.
func (m *mining) untouched() []uint8 {
	q := &mining{w: m.w, day: m.day, seed: m.seed, cells: make([]lump, mW*mH)}
	q.r = NewRand(uint64(q.seed))
	q.make()
	l := make([]uint8, len(q.cells))
	for i := range q.cells {
		l[i] = q.cells[i].kind
	}
	return l
}

func (m *mining) restore() {
	w := m.w
	if w.Dug == "" || w.DugDay != m.day {
		return
	}
	b, err := base64.StdEncoding.DecodeString(w.Dug)
	o := (mW*mH + 7) / 8
	if err != nil || len(b) < o {
		return
	}
	for i := range m.cells {
		if b[i>>3]>>(i&7)&1 != 0 {
			m.cells[i] = lump{}
		}
	}
	for i, t := range m.things {
		if j := o + i>>3; j < len(b) && b[j]>>(i&7)&1 != 0 {
			t.Open = true
			if t.Use == "shroom" || t.Use == "crystal" || t.Use == "ice" {
				t.Use = "gone"
			}
		}
	}
	n := 0
	for _, f := range m.foes { // whoever has lost his floor has left
		x, y := f.x>>8/mT, f.y>>8/mT
		if f.kind == "bat" && m.at(x, y-1).hard() || f.kind != "bat" && m.at(x, y).hard() && !m.at(x, y-1).hard() {
			m.foes[n] = f
			n++
		}
	}
	m.foes = m.foes[:n]
}

// mineWishes are what is asked for today, on the board in the hall; everybody has the same.
func (m *mining) wish() (key string, n int, t Tx) {
	r := NewRand(uint64(m.day)*13 + 7)
	r.N(5)
	switch r.N(5) {
	case 0:
		id := One(r, []string{"copper", "iron", "coal", "siliconore", "quartz"})
		n = r.In(5, 8)
		return "bring:" + id, n, T("Bring up "+num(n)+" × "+Items[id].Name.En, "带上来 "+num(n)+" 块"+Items[id].Name.Zh)
	case 1:
		n = r.In(3, 6)
		return "deep", n, T("Reach level "+num(n)+" today", "今天到第 "+num(n)+" 层")
	case 2:
		n = r.In(3, 6)
		return "foes", n, T("Shoo away "+num(n)+" who live down there", "赶跑 "+num(n)+" 只住在下面的")
	case 3:
		n = 60 + r.N(5)*10
		return "break", n, T("Break "+num(n)+" pieces of rock", "敲开 "+num(n)+" 块石头")
	}
	n = 2 + r.N(2)
	return "walk", n, T("Climb back from level "+num(n)+" on your own legs", "从第 "+num(n)+" 层自己爬回来")
}

func (m *mining) solidAt(x, y int) bool { return m.at(fdiv(x, mT), fdiv(y, mT)).hard() }

var mineDust = [5][]uint8{px.Earth[2:5], px.Stone[2:5], px.Blue[4:7], px.Brick[1:4], px.Indigo[1:4]}
