package game

import "testing"

func dartsAt(t *testing.T) (*Game, *darting) {
	g, w := playing(t)
	g.Blind = true
	w.atBoard()
	if w.here.ID != "teahouse" {
		t.Fatal("no board hangs in the teahouse")
	}
	w.playGame("darts")
	through(g, w, 80)
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("the darts did not open: %T", g.Top())
	}
	m := f.m.(*darting)
	g.Pop()
	return g, m
}

// Every part of the board is where it is aimed for, however the board hangs.
func TestDartBoard(t *testing.T) {
	for turned := range 4 {
		l := []dartGoal{{25, 1}, {25, 2}}
		for n := range 20 {
			for k := range 3 {
				l = append(l, dartGoal{n + 1, k + 1})
			}
		}
		for _, q := range l {
			x, y := q.spot(turned)
			if n, k := dartAt(x, y, turned); n != q.n || k != q.k {
				t.Errorf("turned %d: aimed for %v, got %d x %d", turned, q, k, n)
			}
		}
	}
	if n, k := dartAt(0, -50<<8, 0); n != 0 || k != 0 {
		t.Errorf("beside the board counts %d x %d", k, n)
	}
	for _, c := range []struct {
		left   int
		double bool
		want   int
	}{{180, false, 3}, {179, false, 0}, {170, true, 3}, {40, true, 1}, {1, true, 0}, {2, true, 1}, {60, false, 1}, {25, false, 1}} {
		l := dartRoute(c.left, 3, c.double)
		sum := 0
		for _, q := range l {
			sum += q.worth()
		}
		if len(l) != c.want || c.want > 0 && sum != c.left || c.double && c.want > 0 && l[len(l)-1].k != 2 {
			t.Errorf("%d left, double %v: %v", c.left, c.double, l)
		}
	}
}

// Every game comes to an end, and the later opponents are the harder ones.
func TestDartFoes(t *testing.T) {
	g, m := dartsAt(t)
	mean := func(l []int) int {
		n := 0
		for _, v := range l {
			n += v
		}
		return n * 10 / max(len(l), 1)
	}
	for i := range dartFoes {
		won, ticks, a, b, visits := 0, 0, 0, 0, 0
		const rounds = 4
		for range rounds {
			m.open(dartDuel, i)
			m.bot = true
			n := 0
			for ; n < 60*60*8 && m.phase != dpOver; n++ {
				g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
			}
			if m.phase != dpOver {
				t.Errorf("%s: no end, %v left after %d visits", m.foe.Who, m.left, len(m.logs[0]))
			}
			won += b2i(m.won)
			ticks += n
			a, b, visits = a+mean(m.logs[0]), b+mean(m.logs[1]), visits+len(m.logs[0])
		}
		t.Logf("%-7s %d of %d won, %4d seconds and %d visits a game, on average %d.%d against %d.%d with three darts", dartFoes[i].Who, won, rounds, ticks/60/rounds, visits/rounds, a/rounds/10, a/rounds%10, b/rounds/10, b/rounds%10)
	}
}

// A won game is paid, and opens the next opponent.
func TestDartPrize(t *testing.T) {
	g, m := dartsAt(t)
	w := g.W
	m.Choose("play")
	m.bot = true
	m.phase, m.left[0] = dpAim, 20
	m.from[0] = 20
	was, n := w.Coins, 0
	for ; n < 60*120; n++ {
		if g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1}); m.phase == dpOver {
			m.bot = false
		}
		if _, ok := g.Top().(*verdict); ok {
			break
		}
	}
	if w.Flags["darts:moss"] == 0 || w.Coins <= was || w.count("ticket") == 0 || !w.dartOpen(1) {
		t.Errorf("after %d ticks: won %v, stars %d, coins %d -> %d, tokens %d", n, m.won, w.Flags["darts:moss"], was, w.Coins, w.count("ticket"))
	}
}

func TestBalloons(t *testing.T) {
	g, m := dartsAt(t)
	for range 3 {
		m.open(dartParty, 0)
		m.bot = true
		n := 0
		for ; n < 60*180; n++ {
			g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
			if _, ok := g.Top().(*verdict); ok {
				g.Pop()
				break
			}
		}
		p := &m.party
		if p.burst < 5 || p.darts > 0 {
			t.Errorf("%d balloons, %d darts left after %d seconds", p.burst, p.darts, n/60)
		}
		t.Logf("%d points with %d balloons, chain %d, %d tokens, %d seconds", p.score, p.burst, p.best, p.tokens, n/60)
	}
}
