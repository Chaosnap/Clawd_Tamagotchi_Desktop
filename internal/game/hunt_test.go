package game

import (
	"testing"
	"time"
)

// huntAt gives the machine with nobody at the front; nobody looks.
func huntAt(t *testing.T) (*Game, *hunting) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Blind = true
	stageWorld(g, 0, 4, 720, Sunny)
	g.Swap(&play{})
	g.wait(3)
	g.W.playGame("bugs")
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("no front: %T", g.Top())
	}
	g.wait(80)
	return g, f.m.(*hunting)
}

func (m *hunting) idles(n int) {
	for range n {
		m.step(huntHands{aim: -1})
	}
}

// slaps once and waits until he can do it again.
func (m *hunting) slaps() {
	for m.slapAt > 0 {
		m.idles(1)
	}
	m.step(huntHands{aim: -1, slap: true})
}

func (m *hunting) alive(k int) (n int) {
	for _, b := range m.bugs {
		n += b2i(!b.off && b.k == k)
	}
	return
}

// Every kind does what the collection says about it.
func TestHuntHabits(t *testing.T) {
	_, m := huntAt(t)
	m.empty()
	m.lay(bugAnt, 174, 136, 0)
	if m.slaps(); m.alive(bugAnt) != 0 || m.score != 10 {
		t.Errorf("an ant survives a slap (%d points)", m.score)
	}
	m.empty()
	b := m.lay(bugBeetle, 174, 136, 0)
	for i := range 3 {
		if b.off {
			t.Errorf("the beetle gives up after %d slaps", i)
		}
		m.x, m.y = b.x-14<<8, b.y
		m.slaps()
	}
	if !b.off {
		t.Error("the beetle survives three slaps")
	}
	m.empty()
	m.lay(bugFork, 174, 136, 0)
	if m.slaps(); m.alive(bugForklet) != 2 {
		t.Errorf("a slapped fork leaves %d", m.alive(bugForklet))
	}
	m.empty()
	m.lay(bugFork, 178, 136, 0)
	m.lay(bugAnt, 146, 140, 0)
	m.lay(bugAnt, 160, 152, 0)
	m.step(huntHands{aim: -1, net: true})
	if m.idles(24); len(m.bugs) != 0 || m.caught != 3 {
		t.Errorf("the net leaves %d and has %d", len(m.bugs), m.caught)
	}
	if m.netAt == 0 {
		t.Error("the net is ready at once")
	}
	// a heisenbug stands still as long as he looks at it, and can be hit only behind him
	m.empty()
	b = m.lay(bugHeisen, 160, 156, 0)
	m.idles(3)
	y := b.y
	m.slaps()
	if m.idles(60); b.off || abs(b.y-y) > 256 || !b.shy {
		t.Errorf("looked at, it does something: off %v shy %v moved %d", b.off, b.shy, b.y-y)
	}
	m.dir = 192
	if m.idles(8); b.shy || b.y == y {
		t.Error("it does not come when he looks away")
	}
	for range 200 {
		if _, d := m.from(b); b.off || d < 14 {
			break
		}
		m.idles(1)
	}
	if m.slaps(); !b.off || !m.slapBack {
		t.Errorf("the slap behind him misses: %v %v", b.off, m.slapBack)
	}
	// a worm that is cut in the middle
	m.empty()
	m.lay(bugWorm, 60, 130, 7)
	m.idles(30)
	m.catch(m.bugs[3], 0)
	m.idles(30)
	heads, ends := 0, 0
	for _, q := range m.bugs {
		heads += b2i(q.lead == nil)
		ends += b2i(q.last)
	}
	if len(m.bugs) != 6 || heads != 2 || ends != 2 {
		t.Errorf("the worm has %d pieces, %d heads, %d ends", len(m.bugs), heads, ends)
	}
	// what cannot be seen
	m.empty()
	b = m.lay(bugNull, 60, 150, 0)
	if m.idles(50); b.seen > 0 || len(m.prints) < 4 {
		t.Errorf("one sees it (%d) or not its feet (%d)", b.seen, len(m.prints))
	}
	m.have[cardLog] = 1
	if m.idles(30); b.seen < 250 {
		t.Error("the log does not show it")
	}
	// moths and lamps
	m.empty()
	m.have[cardLamp] = 2
	b = m.lay(bugMoth, 40, 90, 0)
	if m.idles(1600); !b.off || m.hp != m.most {
		t.Errorf("the lamp does not get the moth: off %v, kernel %d", b.off, m.hp)
	}
	m.empty()
	m.lay(bugMoth, 40, 90, 0)
	if m.idles(1600); m.hp == m.most {
		t.Error("a moth does no harm")
	}
	// a leak grows and makes him slow
	m.empty()
	b = m.lay(bugLeak, 60, 150, 0)
	if m.idles(500); b.size < 12 {
		t.Errorf("the leak stays small: %d", b.size)
	}
	m.x, m.y = b.x, b.y
	m.idles(2)
	if !m.wet {
		t.Error("he does not get wet")
	}
	// a breakpoint
	m.empty()
	m.have[cardTrap] = 1
	b = m.lay(bugAnt, huntTrapAt[1][0]+20, huntTrapAt[1][1], 0)
	if m.idles(60); b.held == 0 || m.trap[1] == 0 {
		t.Error("the breakpoint does not hold it")
	}
}

// The kernel is bitten, has a shield, and can be rolled back.
func TestHuntKernel(t *testing.T) {
	_, m := huntAt(t)
	m.empty()
	m.lay(bugAnt, huntX-huntRX-8, huntY, 0)
	m.y = 170 << 8
	if m.idles(300); m.hp >= m.most-2 || m.hp < m.most-5 {
		t.Errorf("an ant bites %d times in five seconds", m.most-m.hp)
	}
	m.empty()
	m.shield = 2
	b := m.lay(bugAnt, huntX-huntRX-8, huntY, 0)
	for m.shield > 0 && m.t < 900 {
		m.idles(1)
	}
	if m.hp != m.most {
		t.Error("the shield lets something through")
	}
	m.have[cardBack], m.hp = 1, 1
	x := b.x
	m.nibble(b)
	if m.over > 0 || m.hp != 3 {
		t.Errorf("no rollback: %d", m.hp)
	}
	if m.idles(70); abs(b.x-x) < 60<<8 {
		t.Errorf("nobody is thrown back: %d", (b.x-x)>>8)
	}
	m.hp = 1
	if m.nibble(b); m.over == 0 {
		t.Error("there is a second rollback")
	}
}

// Whoever is large can be beaten.
func TestHuntBosses(t *testing.T) {
	_, m := huntAt(t)
	for i, l := range [3][]int{{cardClaw, cardNet, cardCoffee, cardTests}, {cardClaw, cardClaw, cardNet, cardNet, cardCoffee, cardCoffee, cardTrap, cardTests, cardDuck}, {cardClaw, cardClaw, cardClaw, cardNet, cardNet, cardCoffee, cardCoffee, cardFuse, cardFuse, cardTests, cardTests, cardGC, cardLog, cardRefactor}} {
		won, sum := 0, 0
		for seed := range 4 {
			m.begin(uint64(seed)*17+3, -1)
			m.bot = true
			for _, k := range l {
				m.take(k)
			}
			m.most, m.hp = 40, 40
			m.wave = i*5 + 4
			m.next()
			n := 0
			for ; m.over == 0 && m.phase == 0 && n < 60*150; n++ {
				m.step(m.think())
			}
			if m.phase == 1 {
				won++
				sum += n
			}
			t.Logf("wave %d seed %d: phase %d after %d s, kernel %d of %d, %d points", m.wave, seed, m.phase, n/60, m.hp, m.most, m.score)
		}
		if won < 3 {
			t.Errorf("wave %d was won %d times out of 4", i*5+5, won)
		}
	}
}

// The robot plays: nothing breaks, nobody leaves the room, and it gets somewhere.
func TestHuntRuns(t *testing.T) {
	_, m := huntAt(t)
	waves := 0
	for seed := range 10 {
		rule := -1
		if seed > 4 {
			rule = seed - 5
		}
		m.begin(uint64(seed)*31+7, rule)
		m.bot = true
		n := 0
		for ; m.over == 0 && n < 60*60*9; n++ {
			m.step(m.think())
			m.act()
			for _, b := range m.bugs {
				if x, y := b.x>>8, b.y>>8; x < 0 || x > 320 || y < 40 || y > 180 {
					t.Fatalf("run %d: a %s at %d, %d", seed, huntKinds[b.k].ID, x, y)
				}
			}
			if x, y := m.x, m.y; aside(&x, &y, huntX, huntY+3, huntRX+4, huntRY+2) {
				t.Fatalf("run %d: he stands in the kernel", seed)
			}
			if len(m.bugs) > 260 {
				t.Fatalf("run %d: %d bugs", seed, len(m.bugs))
			}
		}
		t.Logf("run %d rule %d: wave %d in %d s, %d points, %d bugs, cards %v", seed, rule, m.wave, n/60, m.score, m.count, m.have)
		if rule < 0 {
			waves += m.wave
		}
	}
	if waves < 25 {
		t.Errorf("the robot does not get far: %d waves in five runs", waves)
	}
}

// The cards: never one that is finished, and the game goes on when there are none left.
func TestHuntCards(t *testing.T) {
	g, m := huntAt(t)
	m.begin(9, -1)
	for i := range 60 {
		m.wave = 3 + i
		l := m.offer()
		for j, k := range l {
			if m.have[k] >= huntCards[k].Most {
				t.Fatalf("card %d is offered again", k)
			}
			for _, o := range l[:j] {
				if o == k {
					t.Fatal("twice the same card")
				}
			}
		}
		if len(l) == 0 {
			break
		}
		m.take(l[i%len(l)])
	}
	for k := range cardKinds {
		if k != cardRefactor && m.have[k] < huntCards[k].Most {
			t.Errorf("card %d never came to the end: %d", k, m.have[k])
		}
	}
	// by hand: three cards come up, one is taken with a key
	for {
		if _, ok := g.Top().(*play); ok {
			break
		}
		g.Pop()
	}
	g.Push(m)
	m.begin(9, -1)
	m.phase, m.phaseT, m.queue, m.bugs = 1, 95, nil, nil
	g.wait(40)
	d, ok := g.Top().(*dealing)
	if !ok {
		t.Fatalf("no cards: %T", g.Top())
	}
	k := d.l[1]
	g.press(K1 + 1)
	if g.wait(40); m.have[k] != 1 || m.wave != 2 {
		t.Errorf("the card was not taken: %d, wave %d", m.have[k], m.wave)
	}
	// all kinds are pinned down
	for _, k := range huntBook {
		g.W.Flags["hunt:"+huntKinds[k].ID] = 1
	}
	m.finish()
	if !g.W.Looks["shiny"] || g.W.Best["bugs"] != m.score {
		t.Error("the full collection is worth nothing")
	}
}
