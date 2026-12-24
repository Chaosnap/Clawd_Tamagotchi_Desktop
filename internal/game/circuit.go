package game

import "math/bits"

// The circuit puzzle: what a board is, how the current finds its way through it, and how boards are made.
//
// A current is a number of eight bits: four beats of the yellow kind and four of the blue kind. A steady yellow current is 0x0F. Wires
// that touch have the same current; parts read it on one side and give something else on the other.

const (
	chNone   uint8 = iota
	chWire         // all its ends hang together
	chTwin         // two wires that do not touch each other
	chSource       // gives
	chLamp         // wants something; nothing at all: it is a cat
	chSwitch       //
	chDiode        // in one direction only
	chDelay        // one beat later
	chNot          //
	chAnd          //
	chOr           //
	chXor          //
	chPart         // for the look
	chKinds
)

// The sides of a piece: 0 up, 1 right, 2 down, 3 left. Sets of sides are bits.
const (
	endUp    = 1
	endRight = 2
	endDown  = 4
	endLeft  = 8
)

// chip is one piece on a board.
type chip struct {
	k        uint8
	arms     [2]uint8 // of wires: the ends of its one or two wires; of parts: where it reads, where it gives
	rot, sol uint8    // quarter turns to the right; how it should be
	val      uint8    // what a source gives and a lamp wants
	on, want bool     // a switch, and how it should be
	loose    bool     // it belongs to nobody
	turn     int8     // ticks for which it still turns; it touches nothing meanwhile
	way      int8     // to which side
}

func rotl(m, n uint8) uint8 {
	n &= 3
	return (m<<n | m>>(4-n)) & 15
}

func opposite(d int) int { return (d + 2) & 3 }

// ends gives the sides on which it touches its neighbours.
func (p *chip) ends() uint8 {
	if p.turn > 0 {
		return 0
	}
	return rotl(p.arms[0]|p.arms[1], p.rot)
}

// same: it does the same in both positions.
func (p *chip) same(a, b uint8) bool {
	a0, a1, b0, b1 := rotl(p.arms[0], a), rotl(p.arms[1], a), rotl(p.arms[0], b), rotl(p.arms[1], b)
	return a0 == b0 && a1 == b1 || p.k == chTwin && a0 == b1 && a1 == b0
}

// turns: it can be turned, and that makes a difference.
func (p *chip) turns() bool {
	switch p.k {
	case chWire, chTwin, chDiode, chDelay:
		return !p.same(0, 1)
	}
	return false
}

// right: it is as it should be.
func (p *chip) right() bool {
	switch {
	case p.loose:
		return true
	case p.k == chSwitch:
		return p.on == p.want
	}
	return p.same(p.rot, p.sol)
}

// circuit is a board.
type circuit struct {
	W, H   int
	c      []chip
	all    uint8   // the currents that there are on it
	v      []uint8 // at every side of every piece: the current
	when   []int16 // how many pieces it has passed to get there, -1: it is not there
	steady bool    // it comes to rest

	root, list []int16
	cur, next  []uint8
}

func newCircuit(w, h int) *circuit {
	n := w * h * 4
	return &circuit{W: w, H: h, c: make([]chip, w*h), all: 0x0F, v: make([]uint8, n), when: make([]int16, n), root: make([]int16, n), cur: make([]uint8, n), next: make([]uint8, n)}
}

// beside gives the piece next to one, or -1.
func (q *circuit) beside(i, d int) int {
	x, y := i%q.W, i/q.W
	switch d {
	case 0:
		y--
	case 1:
		x++
	case 2:
		y++
	default:
		x--
	}
	if x < 0 || y < 0 || x >= q.W || y >= q.H {
		return -1
	}
	return y*q.W + x
}

func (q *circuit) find(i int) int {
	for int(q.root[i]) != i {
		q.root[i] = q.root[q.root[i]]
		i = int(q.root[i])
	}
	return i
}

func (q *circuit) join(a, b int) {
	if a, b = q.find(a), q.find(b); a != b {
		q.root[b] = int16(a)
	}
}

// touches: a piece and its neighbour on a side both reach the edge between them.
func (q *circuit) touches(i, d int) int {
	if q.c[i].ends()>>d&1 == 0 {
		return -1
	}
	j := q.beside(i, d)
	if j < 0 || q.c[j].ends()>>opposite(d)&1 == 0 {
		return -1
	}
	return j
}

// later is the current one beat later.
func later(v uint8) uint8 { return v<<1&0xEE | v>>3&0x11 }

// flow lets the current run until nothing changes any more.
func (q *circuit) flow() {
	for i := range q.root {
		q.root[i] = int16(i)
	}
	for i := range q.c {
		p := &q.c[i]
		if p.turn == 0 && (p.k == chWire || p.k == chTwin || p.k == chSwitch && p.on) {
			for _, m := range p.arms {
				first := -1
				for d := range 4 {
					if rotl(m, p.rot)>>d&1 != 0 {
						if first < 0 {
							first = d
						}
						q.join(i*4+first, i*4+d)
					}
				}
			}
		}
		for d := 1; d < 3; d++ {
			if j := q.touches(i, d); j >= 0 {
				q.join(i*4+d, j*4+opposite(d))
			}
		}
	}
	clear(q.cur)
	q.steady = false
	for range 48 {
		clear(q.next)
		for i := range q.c {
			p := &q.c[i]
			if p.turn > 0 {
				continue
			}
			var out uint8
			switch p.k {
			case chSource:
				out = p.val
			case chDiode, chDelay, chNot, chAnd, chOr, chXor:
				n := 0
				for d := range 4 {
					if rotl(p.arms[0], p.rot)>>d&1 == 0 {
						continue
					}
					v := q.cur[q.find(i*4+d)]
					switch {
					case n == 0:
						out = v
					case p.k == chAnd:
						out &= v
					case p.k == chOr:
						out |= v
					case p.k == chXor:
						out ^= v
					}
					n++
				}
				switch p.k {
				case chNot:
					out = ^out & q.all
				case chDelay:
					out = later(out)
				}
			default:
				continue
			}
			for d := range 4 {
				if rotl(p.arms[1], p.rot)>>d&1 != 0 {
					q.next[q.find(i*4+d)] |= out
				}
			}
		}
		same := true
		for i := range q.cur {
			if q.cur[i] != q.next[i] {
				same = false
				break
			}
		}
		q.cur, q.next = q.next, q.cur
		if same {
			q.steady = true
			break
		}
	}
	for i := range q.v {
		q.v[i] = q.cur[q.find(i)]
		q.when[i] = -1
	}
	q.trace()
}

// trace finds out on which way it comes: the number of pieces from where it begins.
func (q *circuit) trace() {
	q.list = q.list[:0]
	reach := func(i, t int) {
		if q.when[i] < 0 && q.v[i] != 0 {
			q.when[i] = int16(t)
			q.list = append(q.list, int16(i))
		}
	}
	for i := range q.c {
		if p := &q.c[i]; p.k == chSource {
			for d := range 4 {
				if p.ends()>>d&1 != 0 {
					reach(i*4+d, 0)
				}
			}
		}
	}
	for at, more := 0, true; more; {
		for ; at < len(q.list); at++ {
			i, d := int(q.list[at])/4, int(q.list[at])%4
			t := int(q.when[q.list[at]])
			if j := q.touches(i, d); j >= 0 {
				reach(j*4+opposite(d), t)
			}
			p := &q.c[i]
			if p.turn > 0 {
				continue
			}
			switch p.k {
			case chWire, chTwin, chSwitch:
				if p.k == chSwitch && !p.on {
					break
				}
				for _, m := range p.arms {
					if m = rotl(m, p.rot); m>>d&1 != 0 {
						for e := range 4 {
							if m>>e&1 != 0 {
								reach(i*4+e, t+1)
							}
						}
					}
				}
			case chDiode, chDelay, chNot, chAnd, chOr, chXor:
				if rotl(p.arms[0], p.rot)>>d&1 != 0 {
					for e := range 4 {
						if rotl(p.arms[1], p.rot)>>e&1 != 0 {
							reach(i*4+e, t+1)
						}
					}
				}
			}
		}
		more = false // what a part gives although nothing comes in
		for i := range q.c {
			if p := &q.c[i]; p.k >= chDiode && p.k <= chXor {
				for e := range 4 {
					if j := i*4 + e; !more && p.turn == 0 && rotl(p.arms[1], p.rot)>>e&1 != 0 && q.v[j] != 0 && q.when[j] < 0 {
						reach(j, 0)
						more = true
					}
				}
			}
		}
	}
}

// got is what comes in at a lamp.
func (q *circuit) got(i int) (v uint8) {
	for d := range 4 {
		if q.c[i].ends()>>d&1 != 0 {
			v |= q.v[i*4+d]
		}
	}
	return
}

func (q *circuit) content(i int) bool { return q.got(i) == q.c[i].val }

// lamps counts the lamps, cats not included, and how many of all are content.
func (q *circuit) lamps() (shine, all, cats, angry int) {
	for i := range q.c {
		if p := &q.c[i]; p.k == chLamp {
			if p.val == 0 {
				cats++
				angry += b2i(!q.content(i))
			} else {
				all++
				shine += b2i(q.content(i))
			}
		}
	}
	return
}

// done: everybody has what he wants.
func (q *circuit) done() bool {
	if !q.steady {
		return false
	}
	for i := range q.c {
		if p := &q.c[i]; p.turn > 0 || p.k == chLamp && !q.content(i) {
			return false
		}
	}
	return true
}

// wrong counts the pieces that are not as they were made.
func (q *circuit) wrong() (n int) {
	for i := range q.c {
		n += b2i(!q.c[i].right())
	}
	return
}

// ---- how a board is made

// wirePlan tells what there is on a board.
type wirePlan struct {
	W, H, Fill  int     // Fill: percent of it that belong to somebody
	Give        []uint8 // the sources
	Parts       [chKinds]int
	Both        int // lamps that want both colours
	Cats, Loose int
}

type weaver struct {
	q    *circuit
	r    *Rand
	wire []int // the pieces of wire
}

func (m *weaver) free(i int) bool { return i >= 0 && m.q.c[i].k == chNone }

// lay puts a new piece of wire that is reached from side d.
func (m *weaver) lay(i, d int) {
	m.q.c[i] = chip{k: chWire, arms: [2]uint8{1 << d}}
	m.wire = append(m.wire, i)
}

func armsOf(m uint8) int { return bits.OnesCount8(m) }

// grow goes on by one piece from some wire: with wire, a part in the line, or across another wire.
func (m *weaver) grow(kind uint8) bool {
	q, r := m.q, m.r
	for range 90 {
		i, d := One(r, m.wire), r.N(4)
		p := &q.c[i]
		n := armsOf(p.arms[0])
		if p.k != chWire || n > 2 || n > 1 && r.P(72) || p.arms[0]>>d&1 != 0 {
			continue
		}
		j, o := q.beside(i, d), opposite(d)
		if j < 0 {
			continue
		}
		b := &q.c[j]
		switch {
		case b.k == chNone && kind == chWire:
			p.arms[0] |= 1 << d
			m.lay(j, o)
			return true
		case b.k == chNone && kind != chTwin:
			far := q.beside(j, d)
			if !m.free(far) {
				continue
			}
			p.arms[0] |= 1 << d
			*b = chip{k: kind, arms: [2]uint8{endDown, endUp}, rot: uint8(d)}
			if kind == chSwitch {
				*b = chip{k: kind, arms: [2]uint8{endUp | endDown}, rot: uint8(d & 1), on: r.P(62)}
			}
			m.lay(far, o)
			return true
		case b.k == chWire && kind == chTwin && armsOf(b.arms[0]) == 2 && b.arms[0]>>o&1 == 0:
			e := d // where it comes out again
			if b.arms[0] != endUp|endDown && b.arms[0] != endLeft|endRight {
				e = bits.TrailingZeros8(^(b.arms[0] | 1<<o) & 15)
			}
			far := q.beside(j, e)
			if !m.free(far) {
				continue
			}
			p.arms[0] |= 1 << d
			b.k, b.arms[1] = chTwin, 1<<o|1<<e
			m.lay(far, opposite(e))
			return true
		}
	}
	return false
}

// gate puts a part between two wires.
func (m *weaver) gate(kind uint8) bool {
	q, r := m.q, m.r
	for range 260 {
		i, d := r.N(len(q.c)), r.N(4)
		a, b, far := q.beside(i, (d+3)&3), q.beside(i, (d+1)&3), q.beside(i, d)
		if !m.free(i) || a < 0 || b < 0 || !m.free(far) {
			continue
		}
		pa, pb := &q.c[a], &q.c[b]
		if pa.k != chWire || pb.k != chWire || armsOf(pa.arms[0]) > 2 || armsOf(pb.arms[0]) > 2 {
			continue
		}
		pa.arms[0] |= 1 << ((d + 1) & 3)
		pb.arms[0] |= 1 << ((d + 3) & 3)
		q.c[i] = chip{k: kind, arms: [2]uint8{endLeft | endRight, endUp}, rot: uint8(d)}
		m.lay(far, opposite(d))
		return true
	}
	return false
}

// weave makes a board that works, or nil.
func weave(r *Rand, p *wirePlan) *circuit {
	q := newCircuit(p.W, p.H)
	m := &weaver{q: q, r: r}
	q.all = 0
	for _, v := range p.Give {
		if v&0x0F != 0 {
			q.all |= 0x0F
		}
		if v&0xF0 != 0 {
			q.all |= 0xF0
		}
		ok := false
		for range 60 {
			i, d := r.N(len(q.c)), r.N(4)
			if j := q.beside(i, d); m.free(i) && m.free(j) {
				q.c[i] = chip{k: chSource, arms: [2]uint8{0, 1 << d}, val: v}
				m.lay(j, opposite(d))
				ok = true
				break
			}
		}
		if !ok {
			return nil
		}
	}
	var parts []uint8
	for k, n := range p.Parts {
		for range n {
			parts = append(parts, uint8(k))
		}
	}
	for i, j := range r.shuffle(len(parts)) {
		parts[i], parts[j] = parts[j], parts[i]
	}
	want := p.W * p.H * p.Fill / 100
	for i := 0; ; i++ {
		used := 0
		for k := range q.c {
			used += b2i(q.c[k].k != chNone)
		}
		if used >= want && len(parts) == 0 {
			break
		}
		if i > 260 {
			return nil
		}
		if len(parts) > 0 && (used >= want*3/4 || i > 1 && r.P(40)) {
			ok := false
			if k := parts[0]; k >= chAnd {
				ok = m.gate(k)
			} else {
				ok = m.grow(k)
			}
			if ok {
				parts = parts[1:]
				continue
			}
		}
		if used < want && !m.grow(chWire) {
			if len(parts) > 0 {
				return nil
			}
			break
		}
	}
	for i := range q.c { // whatever ends becomes a lamp
		if b := &q.c[i]; b.k == chWire && armsOf(b.arms[0]) == 1 {
			b.k = chLamp
		}
	}
	q.flow()
	if !q.steady {
		return nil
	}
	for i := range q.c {
		if b := &q.c[i]; b.k == chLamp {
			if b.val = q.got(i); b.val == 0 && p.Cats == 0 {
				return nil
			}
		}
	}
	// lamps for two colours stand between two wires; cats lie beside one that does not touch them
	both, cats := p.Both, p.Cats
	for _, i := range r.shuffle(len(q.c)) {
		if !m.free(i) || both == 0 && cats == 0 {
			continue
		}
		warm, cold := -1, -1
		for d := range 4 {
			j := q.beside(i, d)
			if j < 0 || q.c[j].k != chWire || armsOf(q.c[j].arms[0]) > 2 {
				continue
			}
			switch v := q.v[j*4+bits.TrailingZeros8(q.c[j].arms[0])]; {
			case v&0xF0 == 0 && v != 0:
				warm = d
			case v&0x0F == 0 && v != 0:
				cold = d
			}
		}
		switch {
		case both > 0 && warm >= 0 && cold >= 0:
			q.c[q.beside(i, warm)].arms[0] |= 1 << opposite(warm)
			q.c[q.beside(i, cold)].arms[0] |= 1 << opposite(cold)
			q.c[i] = chip{k: chLamp, arms: [2]uint8{1<<warm | 1<<cold}}
			both--
		case both == 0 && cats > 0 && warm+cold > -2:
			q.c[i] = chip{k: chLamp, arms: [2]uint8{1 << max(warm, cold)}}
			cats--
		}
	}
	if both > 0 {
		return nil
	}
	for i := range q.c {
		b := &q.c[i]
		if b.k == chNone && p.Loose > 0 && r.P(p.Loose) {
			*b = chip{k: chWire, arms: [2]uint8{One(r, []uint8{3, 5, 7})}, rot: uint8(r.N(4)), loose: true}
		} else if b.k == chNone && r.P(60) {
			*b = chip{k: chPart, val: uint8(r.N(3))}
		}
		b.sol, b.want = b.rot, b.on
	}
	q.flow()
	for i := range q.c {
		if b := &q.c[i]; b.k == chLamp && b.val == 0 {
			b.val = q.got(i)
		}
	}
	return q
}

// scramble turns everything somewhere.
func (q *circuit) scramble(r *Rand) {
	for range 8 {
		for i := range q.c {
			p := &q.c[i]
			if p.turns() && !p.loose {
				if p.rot = p.sol; r.P(88) {
					p.rot = (p.sol + 1 + uint8(r.N(3))) & 3
				}
			} else if p.k == chSwitch {
				p.on = r.P(50)
			}
		}
		if q.flow(); !q.done() && q.wrong()*3 >= len(q.c) {
			return
		}
	}
}

// worth tells how good a board is.
func (q *circuit) worth(p *wirePlan) int {
	shine, wants, tees, cats := 0, map[uint8]bool{}, 0, 0
	for i := range q.c {
		b := &q.c[i]
		switch {
		case b.k == chLamp && b.val != 0:
			shine++
			wants[b.val] = true
		case b.k == chLamp:
			cats++
		case b.k == chWire && !b.loose:
			tees += b2i(armsOf(b.arms[0]) == 3)
		}
	}
	if shine == 0 || cats > p.Cats+1 {
		return -1
	}
	return 200 + q.wrong()*3 + tees*2 + len(wants)*9 - abs(shine-2-p.W*p.H/9)*7
}

// makeBoard makes some and takes the best. The same number always gives the same board.
func makeBoard(seed uint64, p *wirePlan) *circuit {
	var best *circuit
	most := 0
	for n := range 900 {
		r := NewRand(seed*100003 + uint64(n))
		q := weave(r, p)
		if q == nil {
			continue
		}
		q.scramble(r)
		if q.done() {
			continue
		}
		if v := q.worth(p); v > most {
			most, best = v, q
		}
		if best != nil && n > 50 {
			break
		}
	}
	return best
}

const (
	yellow = 0x0F
	blue   = 0xF0
)

// boardOf tells what the boards of a chapter are like; i 0..9, 10 and more for those without an end.
func boardOf(ch, i int) *wirePlan {
	size := [11][2]int{{4, 3}, {5, 3}, {5, 4}, {6, 4}, {6, 5}, {7, 5}, {7, 5}, {8, 5}, {8, 6}, {9, 6}, {10, 7}}[min(i, 10)]
	if ch == 0 && i < 2 {
		size = [2]int{3 + i, 3}
	}
	p := &wirePlan{W: size[0], H: size[1], Fill: 88, Give: []uint8{yellow}}
	has := func(l ...uint8) {
		for _, k := range l {
			p.Parts[k]++
		}
	}
	many := func(k uint8, n int) { p.Parts[k] += max(n, 0) }
	switch ch {
	case 0:
		if i > 5 {
			p.Give = append(p.Give, yellow)
		}
		if i > 7 {
			p.Fill, p.Loose = 80, 70
		}
	case 1: // over and past each other
		p.Fill = 84
		many(chTwin, 1+i/2)
		if i > 2 {
			p.Give = append(p.Give, yellow)
		}
	case 2: // one way, and cats
		p.Fill = 80
		many(chDiode, 1+i/3)
		many(chTwin, i/4)
		p.Cats = 1 + i/3
	case 3: // two colours
		p.Fill = 82
		p.Give = append(p.Give, blue)
		many(chTwin, i/3)
		many(chDiode, i/6)
		if i > 1 {
			p.Both = 1 + (i-2)/3
		}
	case 4: // parts that think
		p.Fill = 74
		if i > 1 {
			p.Give = append(p.Give, yellow)
		}
		switch min(i, 9) {
		case 0:
			has(chAnd)
		case 1:
			has(chAnd, chSwitch)
		case 2:
			has(chOr, chSwitch)
		case 3:
			has(chNot, chSwitch)
		case 4:
			has(chAnd, chNot, chSwitch)
		case 5:
			has(chXor, chSwitch, chSwitch)
		case 6:
			has(chAnd, chOr, chSwitch, chSwitch)
		case 7:
			has(chXor, chNot, chSwitch, chSwitch)
		case 8:
			has(chAnd, chXor, chOr, chSwitch, chSwitch, chTwin)
		default:
			has(chAnd, chXor, chOr, chNot, chSwitch, chSwitch, chSwitch, chTwin)
		}
		p.Cats = b2i(i > 2) + b2i(i > 6)
	default: // the beat
		p.Fill = 78
		p.Give = [][]uint8{{0b0101}, {0b0001}, {0b0101, yellow}, {0b0001}, {0b0001}, {0b0101, yellow}, {0b0101, 0b0001}, {0b0001, yellow}, {0b0001, 0b0101}, {0b0001, 0b0101, yellow}}[min(i, 9)]
		switch min(i, 9) {
		case 0:
			has(chTwin)
		case 1, 2:
			has(chDelay)
		case 3:
			has(chDelay, chDelay)
		case 4:
			has(chDelay, chOr)
		case 5:
			has(chDelay, chAnd)
		case 6:
			has(chDelay, chDelay, chXor)
		case 7:
			has(chDelay, chNot, chTwin)
		case 8:
			has(chDelay, chDelay, chDelay, chOr, chTwin)
		default:
			has(chDelay, chDelay, chDelay, chAnd, chOr, chXor, chTwin)
		}
		p.Cats = b2i(i == 7 || i > 8)
	}
	return p
}
