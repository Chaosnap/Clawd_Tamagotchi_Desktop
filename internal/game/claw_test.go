package game

import "testing"

func clawAt(t *testing.T) (*Game, *clawing) {
	g, w := playing(t)
	g.Blind = true
	w.Coins = 5000
	w.atClaw()
	if w.here.ID != "arcade" {
		t.Fatal("no claw machine stands in the arcade")
	}
	w.playGame("claw")
	through(g, w, 80)
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("the claw machine did not open: %T", g.Top())
	}
	m := f.m.(*clawing)
	g.Pop()
	return g, m
}

// The toys lie still, inside the case, and not in each other, on every day.
func TestClawPile(t *testing.T) {
	_, m := clawAt(t)
	for day := range 12 {
		m.w.Clock.Civ += 1440
		m.open()
		for range 400 {
			m.fall()
		}
		wake, deep, high := 0, 0, 0
		for i := range m.toys {
			q := &m.toys[i]
			wake += b2i(!q.asleep())
			high = max(high, 149-(q.y-toyR)>>8)
			if q.x < chuteX || q.x > 308<<8 || q.y > clawFloor || q.y < clawRail || q.out > 0 {
				t.Errorf("day %d: %v lies at %d, %d", day, q.k, q.x>>8, q.y>>8)
			}
			for j := range i {
				o := &m.toys[j]
				deep = max(deep, 2*toyR-isqrt((q.x-o.x)*(q.x-o.x)+(q.y-o.y)*(q.y-o.y)))
			}
		}
		if wake > 2 || deep > 5<<8 || high > 74 {
			t.Errorf("day %d: %d of %d move, %d/256 in each other, %d high", day, wake, len(m.toys), deep, high)
		}
	}
}

// A patient player wins about every second or third time; an impatient one does not.
func TestClawOdds(t *testing.T) {
	_, m := clawAt(t)
	play := func(level, tries int, calm bool) (won int) {
		m.w.Flags["up:claw:grip"] = level
		for n := range tries {
			if n%12 == 0 {
				m.w.Clock.Civ += 1440
				m.w.Daily = map[string]int{}
				m.open()
				m.r = NewRand(uint64(n + level*100))
			}
			before := len(m.bag)
			m.t = 100
			m.enter(cwIdle)
			m.insert()
			for range 60 * 60 {
				h := m.think()
				if !calm && m.st == cwAim && h.dx == 0 { // as soon as it is there
					h.act = m.t > 30
				}
				if m.step(h); m.st == cwIdle {
					break
				}
			}
			if m.st != cwIdle {
				t.Fatalf("a try does not end: state %d after %d ticks", m.st, m.t)
			}
			won += b2i(len(m.bag) > before)
		}
		return
	}
	hasty, calm, strong := play(0, 60, false), play(0, 60, true), play(3, 60, true)
	t.Logf("of 60 tries: %d in a hurry, %d with patience, %d with the strongest spring; %d kinds", hasty, calm, strong, m.w.hugged())
	if calm < 18 || calm > 52 || strong < calm || hasty > calm {
		t.Error("that is not fair")
	}
	have := 0
	for _, s := range m.w.Bag {
		if kind, id := kindOf(s.ID); kind == "u" && Furnitures[id] != nil && Furnitures[id].Group == "fun" {
			have++
		}
	}
	if have < m.w.hugged() || m.w.Best["claw"] != m.w.hugged() {
		t.Errorf("%d kinds won, %d in the bag, best %d", m.w.hugged(), have, m.w.Best["claw"])
	}
}

// Nobody gets a try for nothing, and whoever hides among the toys is not for sale.
func TestClawGuests(t *testing.T) {
	g, m := clawAt(t)
	m.w.Coins = 7
	if !m.Choose("play") || m.w.Coins != 2 {
		t.Fatalf("a try has cost %d", 7-m.w.Coins)
	}
	if m.enter(cwIdle); m.insert() || m.w.Coins != 2 {
		t.Error("a try without coins")
	}
	for _, k := range []int{toyNull, toyCat} {
		m.w.Daily["claw:guest"] = 0
		m.toys = append(m.toys, toy{k: k})
		q := &m.toys[len(m.toys)-1]
		x, y := m.at()
		q.x, q.y = x, y+19<<8
		n := len(m.toys)
		m.shut = 17
		m.grip()
		if m.got >= 0 || k == toyNull && (len(m.toys) != n-1 || len(m.bag) == 0) || k == toyCat && len(m.toys) != n {
			t.Errorf("guest %d: holds %d, %d of %d there, %v", k, m.got, len(m.toys), n, m.bag)
		}
	}
	m.tries = 5
	m.finish()
	through(g, m.w, 30)
	if _, ok := g.Top().(*verdict); !ok {
		t.Errorf("no reckoning: %T", g.Top())
	}
}
