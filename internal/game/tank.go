package game

// The particle tank: every pixel in it is a grain of something. What a grain does depends only on what lies beside it.

const (
	tankW, tankH = 240, 144             // inside
	gridW, gridH = tankW + 2, tankH + 2 // with the glass around it
)

// What there is.
const (
	mtNone uint8 = iota
	mtEdge
	mtSand
	mtEarth
	mtSalt
	mtSnow
	mtWater
	mtOil
	mtAcid
	mtLava
	mtCoffee
	mtGas
	mtFire
	mtSpark
	mtWall
	mtWood
	mtMetal
	mtGlass
	mtIce
	mtSeed
	mtCrumbs
	mtPowder
	mtFirework
	mtAnt
	mtFish
	mtGlitch
	mtBattery
	mtLamp
	mtSpring
	mtDrain
	// what becomes of it
	mtRock
	mtMud
	mtBrine
	mtSteam
	mtSmoke
	mtEmber
	mtPlant
	mtFlower
	mtConfetti
	mtRocket
	mtHero // he himself, when he has jumped in
	mtKinds
	// what a reaction can do beside turning things into others
	mtSame
	mtBoom
	mtGrow
)

const (
	phNone uint8 = iota
	phSolid
	phPowder
	phHeavy // falls, but does not slide
	phLiquid
	phGas
	phLife
)

type tank struct {
	m, v, s, n []uint8 // what it is; how long it lasts or where it goes; its shade; when it moved
	e          []uint8 // the charge of a place
	live       []int32 // the places that are charged
	front      []int32 // where it goes on
	next       []int32
	r          uint32
	t          int
	stamp      uint8
	pull       int // where things fall: 0 down, 1 left, 2 up, 3 right, 4 nowhere
	wind       int // -3..3
	dn, sd     int // the way down and the way aside
	booms      int // in this tick
	found      func(note uint8, i int)
	puff       func(kind string, i, n int) // what is seen and heard outside of the grid
	wet        int                         // ants that got wet
	hurt       int                         // who got the current
	hit        uint8                       // what has happened to him in this tick
}

const (
	hitHot uint8 = 1 << iota
	hitZap
	hitBoom
	hitHole
)

// The neighbours of a grain.
var tankNear = [8]int{-gridW - 1, -gridW, -gridW + 1, -1, 1, gridW - 1, gridW, gridW + 1}
var tankFour = [4]int{gridW, -1, -gridW, 1}

func newTank(seed uint32) *tank {
	n := gridW * gridH
	q := &tank{m: make([]uint8, n), v: make([]uint8, n), s: make([]uint8, n), n: make([]uint8, n), e: make([]uint8, n), r: seed | 1}
	q.clear()
	q.lean(0)
	return q
}

func (q *tank) clear() {
	for i := range q.m {
		q.m[i], q.v[i], q.s[i], q.n[i], q.e[i] = mtNone, 0, 0, 0, 0
		if x, y := i%gridW, i/gridW; x == 0 || y == 0 || x == gridW-1 || y == gridH-1 {
			q.m[i] = mtEdge
		}
	}
	q.live, q.front, q.next = q.live[:0], q.front[:0], q.next[:0]
	q.wet, q.hurt, q.hit = 0, 0, 0
}

// lean sets where down is.
func (q *tank) lean(pull int) {
	q.pull = pull
	q.dn, q.sd = 0, 1
	if pull < 4 {
		q.dn = tankFour[pull]
		if pull&1 != 0 {
			q.sd = gridW
		}
	}
}

// at gives the grain at a point inside.
func (q *tank) at(x, y int) int { return (y+1)*gridW + x + 1 }

func (q *tank) rnd() uint32 {
	q.r ^= q.r << 13
	q.r ^= q.r >> 17
	q.r ^= q.r << 5
	return q.r
}

// odds: n times of 1024.
func (q *tank) odds(n uint32) bool { return q.rnd()>>7&1023 < n }

// put makes something of a grain.
func (q *tank) put(i int, k uint8) {
	r := uint8(q.rnd() >> 13)
	q.m[i], q.v[i], q.s[i], q.n[i] = k, 0, r, q.stamp
	switch k {
	case mtNone:
		q.s[i] = 0
	case mtFire:
		q.v[i] = 22 + r&31
	case mtEmber:
		q.v[i] = 150 + r&63
	case mtSteam:
		q.v[i] = 190 + r&63
	case mtSmoke:
		q.v[i] = 70 + r&63
	case mtRocket:
		q.v[i] = 60 + r&31
	case mtSpring:
		q.s[i] |= 16
	case mtAnt, mtFish:
		q.v[i] = r & 1
	}
}

func (q *tank) swap(i, j int) {
	q.m[i], q.m[j] = q.m[j], q.m[i]
	q.v[i], q.v[j] = q.v[j], q.v[i]
	q.s[i], q.s[j] = q.s[j], q.s[i]
	q.n[i], q.n[j] = q.stamp, q.stamp
}

func (q *tank) tell(note uint8, i int) {
	if note > 0 && q.found != nil {
		q.found(note, i)
	}
}

func (q *tank) show(kind string, i, n int) {
	if q.puff != nil {
		q.puff(kind, i, n)
	}
}

// step lets one sixtieth of a second pass.
func (q *tank) step() {
	q.t++
	q.stamp++
	q.booms = 0
	q.conduct()
	from, down, side, na, nb := (gridH-2)*gridW+1, -gridW, 1, tankH, tankW
	switch q.pull {
	case 1:
		from, down, side, na, nb = gridW+1, 1, gridW, tankW, tankH
	case 2:
		from, down = gridW+1, gridW
	case 3:
		from, down, side, na, nb = gridW+tankW, -1, gridW, tankW, tankH
	case 4:
		if q.t&1 != 0 {
			from, down = gridW+1, gridW
		}
	}
	if q.t&2 != 0 { // from the other side
		from, side = from+side*(nb-1), -side
	}
	for range na {
		i := from
		for range nb {
			if k := q.m[i]; !still[k] && q.n[i] != q.stamp {
				q.grain(i, k)
			}
			i += side
		}
		from += down
	}
}

// grain: what one of them does.
func (q *tank) grain(i int, k uint8) {
	if acts[k] {
		j := i + tankNear[q.rnd()>>11&7]
		if o := q.m[j]; o != mtNone && o != k {
			if c := rules[k][o]; c != 0 && q.react(i, j, &reactions[c]) {
				return
			}
		}
	}
	switch k {
	case mtFire:
		if q.v[i]--; q.v[i] == 0 {
			if q.put(i, mtNone); q.odds(330) {
				q.put(i, mtSmoke)
			}
			return
		}
		if q.rnd()&512 != 0 { // it holds on to what it burns
			return
		} else if o := q.m[i+q.dn]; (o == mtOil || o == mtBrine || o == mtMud) && q.odds(900) {
			return
		}
	case mtEmber:
		if q.t&3 == 0 {
			if q.v[i]--; q.v[i] == 0 {
				q.put(i, mtSmoke)
				return
			}
		}
		if j := i + tankNear[q.rnd()>>11&7]; q.m[j] == mtNone && q.odds(46) {
			q.put(j, mtFire)
		}
		return
	case mtSteam:
		if q.t&3 == 0 {
			if q.v[i]--; q.v[i] == 0 {
				if q.put(i, mtNone); q.odds(700) {
					q.put(i, mtWater)
				}
				return
			}
		}
		if q.rnd()&256 != 0 {
			return
		}
	case mtSmoke:
		if q.t&1 == 0 {
			if q.v[i]--; q.v[i] == 0 {
				q.put(i, mtNone)
				return
			}
		}
		if q.rnd()&256 != 0 {
			return
		}
	case mtGas:
		if q.rnd()&256 != 0 {
			return
		}
	case mtLava:
		if q.t&1 != 0 {
			return
		}
	case mtSnow:
		if q.rnd()&768 != 0 {
			return
		}
	case mtConfetti:
		if q.rnd()&1280 != 0 {
			return
		}
	case mtPowder:
		if q.v[i] > 0 {
			if q.v[i]--; q.v[i] == 0 {
				q.boom(i)
				return
			}
		}
	case mtMud: // it drinks, and the water seeps on from mud to mud and into the earth
		j := i + tankNear[q.rnd()>>11&7]
		switch o := q.m[j]; {
		case o == mtWater && q.v[i] < 5 && q.odds(160):
			q.put(j, mtNone)
			q.v[i] += 2
		case q.v[i] == 0:
		case o == mtEarth && q.odds(160):
			q.v[i]--
			q.put(j, mtMud)
		case o == mtMud && q.v[j] < q.v[i] && q.odds(500):
			q.v[i]--
			q.v[j]++
		}
	case mtSeed:
		if q.sprout(i) {
			return
		}
	case mtPlant:
		q.grow(i)
		return
	case mtRocket:
		q.fly(i)
		return
	case mtBattery:
		if q.t%40 == 0 {
			for _, d := range tankFour {
				q.zap(i + d)
			}
		}
		return
	case mtSpring:
		j := i + tankNear[q.rnd()>>11&7]
		switch o := q.m[j]; {
		case q.v[i] == 0:
			if ph := phase[o]; ph > phSolid && o != mtGlitch && o != mtSmoke && o != mtRocket {
				q.v[i] = o
				q.tell(noteSpring, i)
			}
		case o == mtNone && q.odds(uint32(40+320*b2i(q.s[i] > 15))):
			q.put(j, q.v[i])
		}
		return
	case mtDrain:
		if j := i + tankNear[q.rnd()>>11&7]; phase[q.m[j]] > phSolid && q.odds(700) {
			q.put(j, mtNone)
			q.tell(noteDrain, i)
		} else if q.m[j] == mtHero {
			q.hit |= hitHole
		}
		return
	case mtGlitch:
		q.glitch(i)
		return
	case mtAnt:
		q.ant(i)
		return
	case mtFish:
		q.fish(i)
		return
	}
	ph := phase[k]
	if ph == phSolid {
		return
	}
	if q.wind != 0 && q.odds(uint32(abs(q.wind)*int(light[k]))) {
		if j := i + sgn(q.wind); q.m[j] == mtNone {
			q.swap(i, j)
			return
		}
	}
	if q.pull == 4 {
		q.drift(i, k)
		return
	}
	switch ph {
	case phPowder:
		q.fall(i, k, false)
	case phHeavy:
		q.fall(i, k, true)
	case phLiquid:
		if !q.fall(i, k, false) && (k != mtLava || q.t&7 == 0) {
			q.run(i, k)
		}
	case phGas:
		q.rise(i)
	}
}

// ---- how they move

// try goes there if whatever is there makes way.
func (q *tank) try(i, j int, k uint8) bool {
	p := sinks[k][q.m[j]]
	if p == 0 || p < 255 && uint8(q.rnd()>>9) >= p {
		return false
	}
	q.swap(i, j)
	return true
}

func open(k uint8) bool { p := phase[k]; return p == phNone || p >= phLiquid }

func (q *tank) fall(i int, k uint8, straight bool) bool {
	j := i
	for range speeds[k] {
		if q.m[j+q.dn] != mtNone {
			break
		}
		j += q.dn
	}
	if j != i {
		q.swap(i, j)
		return true
	}
	if q.try(i, i+q.dn, k) {
		return true
	}
	if straight {
		return false
	}
	s := q.sd
	if q.rnd()&256 != 0 {
		s = -s
	}
	return open(q.m[i+s]) && q.try(i, i+q.dn+s, k) || open(q.m[i-s]) && q.try(i, i+q.dn-s, k)
}

// run lets a liquid flow aside, and over the first edge.
func (q *tank) run(i int, k uint8) {
	s := q.sd
	if q.v[i]&1 != 0 {
		s = -s
	}
	j := i
	for range flows[k] {
		if o := phase[q.m[j+s]]; o != phNone && o != phGas {
			break
		}
		j += s
		if sinks[k][q.m[j+q.dn]] == 255 {
			j += q.dn
			break
		}
	}
	if j != i {
		q.swap(i, j)
		return
	}
	q.v[i] ^= 1
}

func (q *tank) lift(i, j int) bool {
	switch phase[q.m[j]] {
	case phNone:
	case phLiquid:
		if q.rnd()&512 != 0 {
			return false
		}
	default:
		return false
	}
	q.swap(i, j)
	return true
}

func (q *tank) rise(i int) {
	r, s := q.rnd()>>5, q.sd
	if r&1 != 0 {
		s = -s
	}
	if r&6 != 0 && q.lift(i, i-q.dn) || r&6 == 0 && q.lift(i, i-q.dn+s) {
		return
	}
	q.lift(i, i+s)
}

// drift: without gravity things float about and keep to their own kind.
func (q *tank) drift(i int, k uint8) {
	r := q.rnd()
	if r&7 > 1 {
		return
	}
	j := i + tankNear[r>>5&7]
	if q.m[j] != mtNone {
		return
	}
	a, b := 0, -1
	for _, d := range tankNear {
		a += b2i(q.m[i+d] == k)
		b += b2i(q.m[j+d] == k)
	}
	if b >= a || r>>9&63 < 3 {
		q.swap(i, j)
	}
}

// ---- what they do to each other

type reaction struct {
	A, B uint8 // what becomes of the two
	P    uint32
	Note uint8
}

// bake turns a lump of mud into bricks: the heat goes through.
func (q *tank) bake(i int) {
	q.put(i, mtWall)
	l := []int{i}
	for k := 0; k < len(l) && len(l) < 150; k++ {
		for _, d := range tankFour {
			if j := l[k] + d; q.m[j] == mtMud && q.odds(940) {
				q.put(j, mtWall)
				l = append(l, j)
			}
		}
	}
	q.show("steam", i, len(l))
}

func (q *tank) react(i, j int, c *reaction) bool {
	if !q.odds(c.P) {
		return false
	}
	q.tell(c.Note, i)
	if q.m[j] == mtHero {
		q.hit |= hitHot
	}
	if q.m[j] == mtMud && c.B == mtWall {
		q.bake(j)
		return false
	}
	switch c.B {
	case mtSame:
	case mtBoom:
		q.boom(j)
	default:
		q.put(j, c.B)
	}
	switch c.A {
	case mtSame:
		return false
	case mtGrow:
		q.v[i] = max(q.v[i], 6+uint8(q.rnd()>>9&7))
		return true
	}
	q.put(i, c.A)
	return true
}

// boom: what is near is gone, what is a little further away flies.
func (q *tank) boom(i int) {
	if q.booms > 5 {
		q.put(i, mtFire)
		return
	}
	q.booms++
	q.show("boom", i, 0)
	const r = 9
	x, y := i%gridW, i/gridW
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			d := dx*dx + dy*dy
			X, Y := x+dx, y+dy
			if d > r*r || X < 1 || Y < 1 || X > tankW || Y > tankH {
				continue
			}
			j := Y*gridW + X
			k := q.m[j]
			ph := phase[k]
			switch {
			case k == mtDrain || k == mtSpring || k == mtBattery || k == mtEdge:
			case k == mtHero:
				q.hit |= hitBoom
			case k == mtFirework:
				q.put(j, mtRocket)
			case k == mtWall || k == mtMetal:
				if d < 12 && q.odds(400) {
					q.put(j, mtNone)
				}
			case d < 26 && ph != phLife && (k != mtPowder || d < 6) || ph == phSolid && d < 56:
				if q.put(j, mtNone); q.odds(420) {
					q.put(j, mtFire)
				}
			case k == mtPowder:
				if q.v[j] == 0 {
					q.v[j] = 2 + uint8(q.rnd()>>9&3)
				}
			case ph > phSolid:
				n := 1 + int(q.rnd()>>9&1)
				if tx, ty := X+dx*n+dx/2, Y+dy*n-3; tx > 0 && ty > 0 && tx <= tankW && ty <= tankH && q.m[ty*gridW+tx] == mtNone {
					q.swap(j, ty*gridW+tx)
				}
			}
		}
	}
}

// ---- the current

func (q *tank) charge(i int) {
	k := q.m[i]
	if q.e[i] > 0 && (k != mtLamp || q.e[i] > 20) {
		return
	}
	if q.e[i] == 0 {
		q.live = append(q.live, int32(i))
	}
	q.e[i] = 14
	switch k {
	case mtLamp:
		q.e[i] = 46
		q.tell(noteLamp, i)
	case mtMetal:
		q.tell(noteMetal, i)
	default:
		q.tell(noteWet, i)
	}
	q.next = append(q.next, int32(i))
}

func (q *tank) conduct() {
	n := 0
	for _, i := range q.live {
		if q.e[i]--; q.e[i] > 0 {
			q.live[n] = i
			n++
		}
	}
	q.live = q.live[:n]
	for range 2 {
		q.front, q.next = q.next, q.front[:0]
		for _, i := range q.front {
			for _, d := range tankFour {
				q.zap(int(i) + d)
			}
		}
	}
}

// zap: a charge reaches a grain.
func (q *tank) zap(j int) {
	switch k := q.m[j]; k {
	case mtPowder:
		q.boom(j)
		q.tell(noteFuse, j)
	case mtGas:
		q.put(j, mtFire)
		q.tell(noteFuse, j)
	case mtFirework:
		q.put(j, mtRocket)
	case mtGlitch:
		q.put(j, mtConfetti)
		q.tell(noteReboot, j)
	case mtFish, mtAnt:
		q.v[j] |= 64
		q.hurt++
	case mtHero:
		if q.hit |= hitZap; q.e[j] == 0 {
			q.tell(noteZap, j)
			q.charge(j)
		}
	default:
		if conducts[k] {
			q.charge(j)
		}
	}
}

// ---- what grows, flies and lives

func (q *tank) sprout(i int) bool {
	r := q.rnd()
	o := q.m[i+tankNear[r>>11&7]]
	if o != mtMud && o != mtWater && o != mtCoffee || !q.odds(60) {
		return false
	}
	ground := o == mtMud
	for _, d := range tankNear {
		k := q.m[i+d]
		ground = ground || k == mtEarth || k == mtMud || k == mtSand
	}
	if !ground {
		return false
	}
	q.put(i, mtPlant)
	q.v[i] = 26 + uint8(r>>17&31)
	q.tell(noteSprout, i)
	return true
}

// grow: the tip of a plant goes up and leaves a stem.
func (q *tank) grow(i int) {
	v := q.v[i]
	if v == 0 || (q.t+i)%5 != 0 {
		return
	}
	r := q.rnd() >> 6
	d, s := -q.dn, q.sd
	if r&1 != 0 {
		s = -s
	}
	if q.pull == 4 {
		d = tankFour[r>>1&3]
	}
	j := i + d
	switch r >> 3 & 7 {
	case 0, 1:
		j = i + d + s
	case 2:
		j = i + s
	}
	if ph := phase[q.m[j]]; ph != phNone && ph != phGas && ph != phLiquid {
		if q.odds(200) {
			q.v[i]--
		}
		return
	}
	q.v[i] = 0
	if v == 1 { // it opens
		q.put(j, mtFlower)
		q.s[j] = 0
		c := uint8(32 + r>>8&127)
		for _, e := range tankFour {
			if q.m[j+e] == mtNone {
				q.put(j+e, mtFlower)
				q.s[j+e] = c
			}
		}
		q.tell(noteFlower, j)
		return
	}
	q.put(j, mtPlant)
	q.v[j] = v - 1
	if v > 14 && q.odds(70) { // a branch
		q.v[i] = v / 2
	}
	if q.odds(300) && q.m[j-s] == mtNone { // a leaf
		q.put(j-s, mtPlant)
	}
}

// fly: a rocket goes up until it has no more fuel, or meets something.
func (q *tank) fly(i int) {
	d := -q.dn
	if q.pull == 4 {
		d = tankNear[q.s[i]&7]
	}
	for range 2 {
		q.v[i]--
		j := i + d
		switch q.rnd() >> 8 & 15 {
		case 0:
			j += q.sd
		case 1:
			j -= q.sd
		}
		if ph := phase[q.m[j]]; q.v[i] == 0 || ph != phNone && ph != phGas && ph != phLiquid {
			break
		}
		q.swap(i, j)
		if q.m[i] == mtNone {
			q.put(i, mtFire)
			q.v[i] = 5
		}
		i = j
		if q.v[i] == 1 {
			break
		}
	}
	if q.v[i] > 1 {
		if ph := phase[q.m[i+d]]; ph == phNone || ph == phGas || ph == phLiquid {
			return
		}
	}
	c := uint8(q.rnd()>>9) & 224
	q.put(i, mtNone)
	q.show("star", i, int(c>>5))
	q.tell(noteRocket, i)
	x, y := i%gridW, i/gridW
	for range 46 {
		r := q.rnd() >> 4
		dx, dy := int(r&31)-15, int(r>>5&31)-15
		if X, Y := x+dx, y+dy; dx*dx+dy*dy < 230 && X > 0 && Y > 0 && X <= tankW && Y <= tankH && q.m[Y*gridW+X] == mtNone {
			q.put(Y*gridW+X, mtConfetti)
			q.s[Y*gridW+X] = c | q.s[Y*gridW+X]&31
		}
	}
}

// glitch copies what it touches and leaves what it touched before.
func (q *tank) glitch(i int) {
	if q.t&3 != 0 {
		return
	}
	j := i + tankNear[q.rnd()>>11&7]
	switch o := q.m[j]; {
	case o == mtNone:
		if q.odds(420) {
			q.swap(i, j)
		}
	case o == mtEdge || o == mtGlitch || o == mtRocket || o == mtHero || !q.odds(110):
	case q.v[i] == 0:
		q.v[i] = o
	case q.v[i] != o:
		old := q.v[i]
		q.put(j, old)
		q.v[i] = o
		q.tell(noteGlitch, i)
	}
}

const ( // what an ant remembers
	antBack  = 1
	antFast  = 2
	antWet   = 4
	antFood  = 8 // three bits
	antShock = 64
)

func (q *tank) ant(i int) {
	dn, sd := q.dn, q.sd
	if q.pull == 4 {
		dn, sd = 0, 1
	}
	v := q.v[i]
	wet, up, held := false, i-dn, false
	for _, d := range tankNear {
		switch o := q.m[i+d]; phase[o] {
		case phLiquid:
			switch o {
			case mtCoffee:
				v |= antFast
				q.tell(noteAntCoffee, i)
			case mtLava:
				v |= antShock
			}
			wet = wet || o != mtLava && o != mtOil
		case phSolid, phPowder, phHeavy:
			held = true
		}
		if q.m[i+d] == mtFire || q.m[i+d] == mtEmber {
			v |= antShock
		}
	}
	if wet && v&antWet == 0 {
		v |= antWet
		q.wet++
		q.tell(noteAntWet, i)
	}
	q.v[i] = v
	if v&antShock != 0 { // away from here
		if q.odds(60) {
			q.v[i] &^= antShock
		}
		if j := i + tankNear[q.rnd()>>11&7]; open(q.m[j]) && q.m[j] != mtLava && q.m[j] != mtFire {
			q.swap(i, j)
		}
		return
	}
	if q.pull == 4 {
		q.drift(i, mtAnt)
		return
	}
	below := q.m[i+dn]
	switch {
	case phase[q.m[up]] == phLiquid: // it swims up
		q.swap(i, up)
		return
	case !held && (below == mtNone || phase[below] == phGas):
		q.swap(i, i+dn)
		return
	}
	if v&antFast == 0 && (q.t+int(q.s[i]))%4 != 0 {
		return
	}
	if v&antBack != 0 {
		sd = -sd
	}
	f := i + sd
	free := func(j int) bool { p := phase[q.m[j]]; return p == phNone || p == phGas }
	solid := func(j int) bool { p := phase[q.m[j]]; return p >= phSolid && p <= phHeavy || p == phLife }
	if r := q.rnd() >> 6; q.pull&1 == 0 && r&3 == 0 { // it smells crumbs from afar, and forgets them again
		d, h := 2+int(r>>2&63), int(r>>8&15)-9
		x, y := i%gridW, i/gridW+h
		if y > 0 && y < gridH-1 {
			a, b := x-d > 0 && q.m[y*gridW+x-d] == mtCrumbs, x+d < gridW && q.m[y*gridW+x+d] == mtCrumbs
			if a != b && (b != (sd > 0)) {
				q.v[i] ^= antBack
				return
			}
		}
	}
	switch {
	case q.odds(5):
		q.v[i] ^= antBack
	case q.m[f] == mtCrumbs || q.m[f-dn] == mtCrumbs || q.m[f+dn] == mtCrumbs:
		for _, j := range [3]int{f, f - dn, f + dn} {
			if q.m[j] == mtCrumbs {
				q.put(j, mtNone)
				break
			}
		}
		q.tell(noteAntFood, i)
		q.show("crumb", i, 0)
		if n := v / antFood & 7; n < 5 {
			q.v[i] += antFood
		} else { // the news spreads
			q.v[i] &^= antFood * 7
			if free(up) {
				q.put(up, mtAnt)
			}
		}
	case free(f):
		if j := f + dn; free(j) && solid(i+dn) && !solid(j+dn) && solid(j-sd) { // down over an edge
			q.swap(i, j)
			return
		}
		if phase[q.m[f+dn]] == phLiquid { // it would get wet
			if q.v[i] ^= antBack; q.odds(20) {
				q.swap(i, f)
			}
			return
		}
		q.swap(i, f)
	case free(up) && free(f-dn):
		q.swap(i, f-dn)
	case free(up):
		q.swap(i, up)
	case phase[q.m[f]] == phPowder && q.odds(200): // it digs
		q.swap(i, f)
	default:
		q.v[i] ^= antBack
	}
}

func bathes(k uint8) bool { return k == mtWater || k == mtBrine || k == mtCoffee }

func (q *tank) fish(i int) {
	n := 0
	for _, d := range tankFour {
		o := q.m[i+d]
		n += b2i(bathes(o) || o == mtFish)
		if o == mtCoffee {
			q.v[i] |= 2
			q.tell(noteFishCoffee, i)
		}
		if o == mtPlant || o == mtFlower {
			if q.odds(16) {
				q.put(i+d, mtWater)
				q.tell(noteFishPlant, i)
			}
		}
	}
	if n < 2 { // on dry land
		if q.v[i] |= 32; q.pull == 4 {
			q.drift(i, mtFish)
			return
		}
		if q.try(i, i+q.dn, mtFish) {
			return
		}
		if q.odds(24) {
			for k := range 5 { // it jumps
				s := q.sd
				if q.v[i]&1 != 0 {
					s = -s
				}
				if j := i - q.dn + s*(k&1); q.m[j] == mtNone || bathes(q.m[j]) {
					q.swap(i, j)
					i = j
				}
			}
			if q.odds(300) {
				q.v[i] ^= 1
			}
		}
		return
	}
	if q.v[i]&32 != 0 {
		q.v[i] &^= 32
		q.tell(noteFish, i)
	}
	if q.v[i]&64 != 0 && q.odds(100) {
		q.v[i] &^= 64
	}
	if q.v[i]&(2|64) == 0 && (q.t+int(q.s[i]))%4 != 0 {
		return
	}
	s := 1
	if q.v[i]&1 != 0 {
		s = -1
	}
	j := i + s
	switch q.rnd() >> 8 & 15 {
	case 0:
		j -= gridW
	case 1:
		j += gridW
	}
	if bathes(q.m[j]) {
		q.swap(i, j)
	} else if q.odds(400) {
		q.v[i] ^= 1
	}
}

// ---- the hand from outside

// spill puts something into the empty places round a point and tells how many grains it took. mtNone takes everything away.
func (q *tank) spill(x, y, r int, k uint8, most int) (n int) {
	if most <= 0 {
		return
	}
	thick := uint32(1024)
	switch phase[k] {
	case phPowder, phHeavy, phLiquid, phGas:
		if thick = 560; r < 2 {
			thick = 800
		}
	case phLife:
		thick = uint32(max(12, 260/((r+1)*(r+1))))
	}
	if r == 0 {
		thick = 1024
	}
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			X, Y := x+dx, y+dy
			if dx*dx+dy*dy > r*r+r || X < 0 || Y < 0 || X >= tankW || Y >= tankH {
				continue
			}
			i := q.at(X, Y)
			switch o := q.m[i]; {
			case k == mtNone:
				if o != mtNone && o != mtHero {
					q.put(i, mtNone)
					n++
				}
			case k == mtSpark:
				n = 1
				if o == mtNone {
					if q.odds(60) {
						q.put(i, mtFire)
						q.v[i] = 5
					}
				} else {
					q.zap(i)
				}
			case (o == mtNone || phase[o] == phGas) && n < most && q.odds(thick):
				q.put(i, k)
				n++
			}
		}
	}
	return
}

// stroke does it along a line.
func (q *tank) stroke(x0, y0, x1, y1, r int, k uint8, most int) (n int) {
	if x0 == x1 && y0 == y1 {
		return q.spill(x0, y0, r, k, most)
	}
	d := max(abs(x1-x0), abs(y1-y0), 1)
	step := max(1, r)
	if phase[k] == phLife {
		step = d
	}
	was := y0
	for t := 0; ; t = min(t+step, d) {
		x, y := x0+(x1-x0)*t/d, y0+(y1-y0)*t/d
		if r == 0 && y != was && k != mtNone { // the finest line has no corners that things slip through
			n += q.spill(x, was, r, k, most-n)
		}
		was = y
		n += q.spill(x, y, r, k, most-n)
		if t == d {
			return
		}
	}
}

// count tells how much of something is in a part of it.
func (q *tank) count(k uint8, x, y, w, h int) (n int) {
	for j := max(y, 0); j < min(y+h, tankH); j++ {
		for i := max(x, 0); i < min(x+w, tankW); i++ {
			n += b2i(q.m[q.at(i, j)] == k)
		}
	}
	return
}
