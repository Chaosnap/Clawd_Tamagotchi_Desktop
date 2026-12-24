package game

import (
	"testing"
	"time"
)

// runAt gives the machine with nobody at the front; nobody looks.
func runAt(t *testing.T) (*Game, *running) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Blind = true
	w := stageWorld(g, 0, 4, 720, Sunny)
	g.Swap(&play{})
	g.wait(3)
	w.playGame("runner")
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("no front: %T", g.Top())
	}
	g.wait(80)
	return g, f.m.(*running)
}

// alone puts one pattern on an empty way.
func (m *running) alone(p *runPattern, part int) (end int) {
	m.begin(5, false)
	m.start = 0
	m.things, m.gaps, m.plats, m.lead, m.marks = nil, nil, nil, nil, nil
	x := part*runPart + 900
	m.b.x = x << 8
	m.next, m.gullAt = 1<<40, 1<<40
	m.put(p, x+330, part)
	return x + 330 + p.N*m.column(x) + 40
}

// way looks for keys with which a pattern can be passed: every four ticks he may press, hold, let go or duck.
func (m *running) way(end int) bool {
	type key struct {
		n, h, vh, jumps int
		ground, held    bool
	}
	seen := map[key]bool{}
	var try func(b sprinter, held bool, n int, now int) bool
	try = func(b sprinter, held bool, n, now int) bool {
		if b.x>>8 > end {
			return true
		}
		k := key{n, b.h >> 7, b.vh >> 5, b.jumps, b.ground, held}
		if seen[k] || len(seen) > 60000 {
			return false
		}
		seen[k] = true
		for _, do := range [4]int{0, 1, 2, 3} { // nothing, press, hold, down
			if do == 1 && b.jumps > 1 || do == 2 && (!held || b.vh <= 0) {
				continue
			}
			q, ok := b, true
			for i := 0; i < 4 && ok; i++ {
				fall := runFall
				if m.landAt(q.x>>8) == 3 {
					fall = 44
				}
				q.step(m.pace(q.x>>8), fall, do == 1 && i == 0, do == 1 || do == 2, do == 3, 256, m.floorAt)
				ok = q.h > -8<<8
				for _, t := range m.things {
					if d := t.x - q.x>>8; ok && d < 400 && d > -200 {
						c := *t
						if c.born == 0 && (c.vx != 0 && c.x+c.vx*runNear/m.pace(q.x>>8) < q.x>>8+runNear || c.kind == 'm' && c.x < q.x>>8+m.pace(q.x>>8)*(c.long+30)>>8) {
							t.born = now + i
							c.born = now + i
						}
						switch m.touch(&q, &c, now+i) {
						case 1:
							ok = false
						case 2:
							q.vh, q.jumps = runBounce, 1
						}
					}
				}
			}
			if ok && try(q, do == 1 || do == 2, n+1, now+4) {
				return true
			}
		}
		return false
	}
	for _, t := range m.things { // when it begins to move depends on the way alone
		t.born = 0
	}
	return try(m.b, false, 0, m.t+1)
}

// Every pattern can be passed in every landscape, slow and fast.
func TestRunnerPatterns(t *testing.T) {
	_, m := runAt(t)
	misses, all := 0, 0
	for i, p := range runPatterns {
		for part := range 12 {
			if p.Lands != "*" && int(p.Lands[0]-'0') != part&3 || p.Level > 2 && part < 4 || part > 7 && i%3 != 0 {
				continue
			}
			end := m.alone(p, part)
			if !m.way(end) {
				t.Errorf("nobody can pass this in landscape %d: %q", part, p.Rows)
			}
			end = m.alone(p, part)
			m.bot = true
			for n := 0; n < 700 && m.b.x>>8 < end; n++ {
				m.step(m.think())
			}
			if all++; m.count["hits"] > 0 {
				misses++
				t.Logf("the robot stumbles in landscape %d: %q", part, p.Rows)
			}
		}
	}
	if misses*8 > all {
		t.Errorf("the robot stumbles in %d of %d", misses, all)
	}
}

// The robot plays whole runs: nothing breaks, it comes far, and the gull is about.
func TestRunnerRuns(t *testing.T) {
	g, m := runAt(t)
	far, gulls := 0, 0
	for seed := range 6 {
		m.begin(uint64(seed)*31+7, seed == 5)
		m.bot = true
		n := 0
		for ; m.over == 0 && m.metres() < 2600 && n < 16000; n++ {
			m.step(m.think())
			m.play()
			if m.b.h>>8 > 170 {
				t.Fatalf("run %d: he flies away at %d m", seed, m.metres())
			}
		}
		t.Logf("run %d: %d m in %d s, coins %d, bugs %d, gull %d, hits %d, tasks %v", seed, m.metres(), n/60, m.coins, m.count["bugs"], m.count["gull"], m.count["hits"], m.done)
		far += m.metres()
		gulls += m.count["gull"]
	}
	if far < 6*500 {
		t.Errorf("six runs give only %d m", far)
	}
	if gulls == 0 {
		t.Error("nobody has ever jumped on the gull")
	}
	_ = g
}

// Whoever does nothing falls into the first hole, is carried on by a bubble, and at the second mistake the gull has him.
func TestRunnerEnds(t *testing.T) {
	g, m := runAt(t)
	g.press(KA) // play
	if g.Top() != Screen(m) || m.demo {
		t.Fatalf("it does not begin: %T, demo %v", g.Top(), m.demo)
	}
	m.lead, m.things, m.gaps, m.plats = nil, nil, []runSpan{{500, 620, 0, 0}, {1000, 1500, 0, 0}}, nil
	m.next, m.shields = 1<<40, 0
	carried := false
	for range 1500 {
		g.wait(1)
		carried = carried || m.lift > 0 && m.over == 0
		if m.still {
			break
		}
	}
	if !carried || !m.still {
		t.Fatalf("carried %v, over %v at %d m", carried, m.still, m.metres())
	}
	v, ok := g.Top().(*verdict)
	if !ok || v.menu == nil {
		t.Fatalf("no reckoning: %T", g.Top())
	}
	if g.W.Best["runner"] != m.metres() {
		t.Errorf("best %d, run %d", g.W.Best["runner"], m.metres())
	}
	g.wait(60)
	g.press(KA) // once more
	if m.still || m.metres() > 1 || g.Top() != Screen(m) {
		t.Errorf("not once more: %v %d %T", m.still, m.metres(), g.Top())
	}
	g.press(KB)
	if _, ok := g.Top().(*sheet); !ok {
		t.Errorf("no pause: %T", g.Top())
	}
}

// Upgrades cost coins and work.
func TestRunnerShelf(t *testing.T) {
	g, m := runAt(t)
	w := g.W
	w.Coins = 100
	m.Choose("shelf")
	g.wait(2)
	g.press(KA) // the bubble, 60 coins
	if w.up("runner", "bubble") != 1 || w.Coins != 40 {
		t.Fatalf("bubble %d, coins %d", w.up("runner", "bubble"), w.Coins)
	}
	g.wait(2)
	g.press(KA) // too dear now
	if w.up("runner", "bubble") != 1 || w.Coins != 40 {
		t.Errorf("bought without money: %d, %d", w.up("runner", "bubble"), w.Coins)
	}
	m.begin(1, false)
	if m.shields != 1 {
		t.Errorf("he starts with %d bubbles", m.shields)
	}
}
