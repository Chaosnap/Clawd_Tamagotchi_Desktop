package game

import (
	"testing"
	"time"
)

func checkBoard(t *testing.T, name string, seed uint64, p *wirePlan) {
	t.Helper()
	from := time.Now()
	q := makeBoard(seed, p)
	took := time.Since(from)
	if q == nil {
		t.Errorf("%s: there is no board", name)
		return
	}
	q.flow()
	if q.done() {
		t.Errorf("%s works already", name)
	}
	par := q.wrong()
	var n [chKinds]int
	both, loose := 0, 0
	for i := range q.c {
		c := &q.c[i]
		n[c.k]++
		both += b2i(c.k == chLamp && c.val&0x0F != 0 && c.val&0xF0 != 0)
		loose += b2i(c.loose)
		c.rot, c.on = c.sol, c.want
	}
	for k, want := range p.Parts {
		if n[k] < want {
			t.Errorf("%s: %d of kind %d, not %d", name, n[k], k, want)
		}
	}
	if both < p.Both {
		t.Errorf("%s: %d lamps for two, not %d", name, both, p.Both)
	}
	q.flow()
	shine, all, cats, angry := q.lamps()
	if !q.done() {
		t.Errorf("%s does not work as it was made: %d of %d lamps, %d of %d cats are angry", name, shine, all, angry, cats)
	}
	if q.wrong() != 0 {
		t.Errorf("%s: %d pieces are wrong when all are right", name, q.wrong())
	}
	t.Logf("%-10s %dx%d par %2d lamps %2d both %d cats %d loose %d wire %2d twin %d switch %d diode %d delay %d not %d and %d or %d xor %d  %d ms", name, q.W, q.H, par, all, both, cats, loose,
		n[chWire], n[chTwin], n[chSwitch], n[chDiode], n[chDelay], n[chNot], n[chAnd], n[chOr], n[chXor], took.Milliseconds())
}

// Every board can be solved, does not solve itself, and has in it what its chapter is about.
func TestWireBoards(t *testing.T) {
	for n := range wireOrders {
		checkBoard(t, "job "+num(n), uint64(n)+1, boardOf(n/10, n%10))
	}
	for d := range 24 {
		checkBoard(t, "day "+num(d), 900_000+uint64(d), boardOf(d%6, 7))
	}
	for n := range 30 {
		seed := uint64(n)*977 + 5
		checkBoard(t, "on "+num(n), seed, boardOf(NewRand(seed).N(6), min(3+n/2, 10)))
	}
}

// bench has a part in the middle, a source at the left, one at the right and one below, and a lamp above.
func bench(k uint8, left, right, below uint8) *circuit {
	q := newCircuit(3, 3)
	q.all = 0xFF
	q.c[1] = chip{k: chLamp, arms: [2]uint8{endDown}}
	q.c[3] = chip{k: chSource, arms: [2]uint8{0, endRight}, val: left}
	q.c[5] = chip{k: chSource, arms: [2]uint8{0, endLeft}, val: right}
	q.c[7] = chip{k: chSource, arms: [2]uint8{0, endUp}, val: below}
	switch k {
	case chAnd, chOr, chXor:
		q.c[4] = chip{k: k, arms: [2]uint8{endLeft | endRight, endUp}}
	case chTwin:
		q.c[4] = chip{k: k, arms: [2]uint8{endLeft | endRight, endUp | endDown}}
	case chWire:
		q.c[4] = chip{k: k, arms: [2]uint8{15}}
	default:
		q.c[4] = chip{k: k, arms: [2]uint8{endDown, endUp}}
	}
	q.flow()
	return q
}

func TestWireParts(t *testing.T) {
	for _, r := range []struct {
		k                 uint8
		left, right, down uint8
		want              uint8
	}{
		{chWire, yellow, 0, 0, yellow}, {chWire, yellow, blue, 0, 0xFF}, {chTwin, yellow, 0, blue, blue}, {chDiode, 0, 0, yellow, yellow},
		{chAnd, yellow, yellow, 0, yellow}, {chAnd, yellow, blue, 0, 0}, {chAnd, 0b0101, 0b0001, 0, 0b0001}, {chOr, yellow, 0, 0, yellow}, {chOr, 0b0100, 0b0001, 0, 0b0101},
		{chXor, yellow, yellow, 0, 0}, {chXor, 0, blue, 0, blue}, {chNot, 0, 0, yellow, blue}, {chDelay, 0, 0, 0b0001, 0b0010}, {chDelay, 0, 0, 0b1000, 0b0001},
		{chDelay, 0, 0, 0x81, 0x12},
	} {
		if q := bench(r.k, r.left, r.right, r.down); !q.steady || q.got(1) != r.want {
			t.Errorf("part %d with %08b %08b %08b gives %08b, not %08b", r.k, r.left, r.right, r.down, q.got(1), r.want)
		}
	}
	// a diode the wrong way round
	q := bench(chDiode, 0, 0, yellow)
	q.c[4].rot = 2
	if q.flow(); q.got(1) != 0 {
		t.Error("the diode lets it through from both sides")
	}
	// what turns touches nothing
	q = bench(chWire, yellow, 0, 0)
	q.c[4].turn = 3
	if q.flow(); q.got(1) != 0 || q.done() {
		t.Error("a piece gives current while it turns")
	}
	// a part that contradicts itself never comes to rest, and nobody waits for it
	q = newCircuit(2, 2)
	q.c[0] = chip{k: chNot, arms: [2]uint8{endDown, endRight}}
	q.c[1] = chip{k: chWire, arms: [2]uint8{endLeft | endDown}}
	q.c[3] = chip{k: chWire, arms: [2]uint8{endUp | endLeft}}
	q.c[2] = chip{k: chWire, arms: [2]uint8{endRight | endUp}}
	if q.flow(); q.steady || q.done() {
		t.Error("a snake that bites its tail is content")
	}
}

func wireAt(t *testing.T) (*Game, *wiring) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Blind = true
	stageWorld(g, 0, 4, 720, Sunny)
	g.Swap(&play{})
	g.wait(3)
	g.W.playGame("circuit")
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("no front: %T", g.Top())
	}
	g.wait(80)
	return g, f.m.(*wiring)
}

// The robot repairs everything that the neighbours bring.
func TestWireShop(t *testing.T) {
	g, m := wireAt(t)
	w := g.W
	if !m.Choose("play") {
		t.Fatal("nothing to repair")
	}
	g.Pop()
	coins, three, ticks := w.Coins, 0, 0
	for i := range wireOrders {
		if i > 0 {
			k := m.nextJob(0)
			if k < 0 {
				t.Fatalf("only %d boards are to be had", i)
			}
			m.open(wireJobs, k)
			m.intro()
		}
		no, n := m.no, 0
		for ; m.over == 0; n++ {
			if n > 60*200 {
				t.Fatalf("job %d: %d pieces are still wrong", no, m.q.wrong())
			}
			m.step(m.think())
		}
		ticks += n
		three += b2i(m.stars == 3)
		for range 90 {
			m.step(wireHands{cell: -1})
		}
	}
	if n, stars := w.repaired(-1); n != 60 || w.Best["circuit"] != 60 {
		t.Errorf("%d boards and %d stars, best %d", n, stars, w.Best["circuit"])
	}
	if w.Flags["frag:board"] == 0 {
		t.Error("the piece of the heart is missing")
	}
	if m.nextJob(0) >= 0 {
		t.Error("something still waits")
	}
	t.Logf("60 boards in %d s, %d with three stars, %d coins", ticks/60, three, w.Coins-coins)
	m.finish()
	if _, ok := g.Top().(*verdict); !ok {
		t.Errorf("no reckoning but %T", g.Top())
	}
}

// Taking back leads to the beginning, and a hint costs a star.
func TestWireUndo(t *testing.T) {
	_, m := wireAt(t)
	m.open(wireJobs, 13)
	first := make([]uint8, len(m.q.c))
	for i := range m.q.c {
		first[i] = m.q.c[i].rot
	}
	r := NewRand(4)
	for range 40 {
		m.step(wireHands{cell: r.N(len(m.q.c)), turn: r.N(2)*2 - 1})
		if m.over > 0 {
			t.Skip("solved by accident")
		}
	}
	if m.moves == 0 {
		t.Error("nothing was counted")
	}
	for range 60 {
		m.step(wireHands{cell: -1, undo: true})
	}
	for range 10 {
		m.step(wireHands{cell: -1})
	}
	for i := range m.q.c {
		if m.q.c[i].rot != first[i] {
			t.Errorf("piece %d is not as it was", i)
		}
	}
	if m.moves != 0 {
		t.Errorf("%d moves are left", m.moves)
	}
	if m.rating() != 3 {
		t.Errorf("%d stars at the beginning", m.rating())
	}
	m.step(wireHands{cell: -1, hint: true})
	if m.hint == 0 || m.q.c[m.hintAt].right() || m.rating() != 2 {
		t.Error("the hint is not one")
	}
}
