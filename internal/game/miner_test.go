package game

import (
	"testing"
	"time"
)

// mineAt gives a mine with him in it; nobody looks.
func mineAt(t *testing.T, day int) (*Game, *mining) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	g.Blind = true
	w := stageWorld(g, 0, day, 720, Sunny)
	w.Flags["mine:first"] = 1
	g.Swap(&play{})
	g.wait(3)
	w.playGame("miner")
	m, ok := g.Top().(*mining)
	if !ok {
		t.Fatal("the mine is shut")
	}
	g.wait(80)
	return g, m
}

// Every mine has ore on every level, chambers one can get into, and nothing that stands in the rock.
func TestMineIsMade(t *testing.T) {
	_, m := mineAt(t, 3)
	for i := range 40 {
		w := m.w
		w.Seed = i * 977
		q := w.newMining()
		for l := 1; l <= mLevels; l++ {
			top, ore := levelTop(l), 0
			for y := top; y < top+mLevelH; y++ {
				for x := range mW {
					ore += b2i(q.at(x, y).ore > 0)
				}
			}
			if l%5 != 0 && ore < 14 {
				t.Errorf("mine %d, level %d: only %d pieces of ore", i, l, ore)
			}
			if l%5 == 0 && (q.at(14, top).hard() || q.at(14, top+1).hard() || q.at(14, top+2).hard() || q.at(19, top+8).kind != mGate) {
				t.Errorf("mine %d, level %d: the chamber is not as it should be", i, l)
			}
		}
		for _, s := range q.things {
			if s.Hangs || s.Use == "gone" {
				continue
			}
			if x, y := s.X/mT, s.Y/mT; q.at(x, y-1).hard() || !q.at(x, y).hard() {
				t.Errorf("mine %d: %s %s stands wrong at %d,%d", i, s.Name, s.Use, x, y)
			}
		}
		for _, f := range q.foes {
			if q.solidAt(f.x>>8, f.y>>8-6) {
				t.Errorf("mine %d: %s is in the rock", i, f.kind)
			}
		}
	}
}

// The robot digs its way down. He is never in the rock, and what he finds comes home.
func TestMinerDigs(t *testing.T) {
	for day := 1; day < 4; day++ {
		g, m := mineAt(t, day)
		m.bot = true
		m.w.Tools["pick"] = 3
		found := 0
		for i := range 60 * 240 {
			g.In.any = 0
			m.hearts, m.over, m.oil = 3, 0, m.oilMost
			m.room = 999
			g.wait(1)
			if !m.fits(m.x>>8, m.y>>8) {
				t.Fatalf("day %d, tick %d: he is in the rock at %d,%d", day, i, m.x>>8, m.y>>8)
			}
			if found = max(found, m.load); m.deepest >= 6 {
				break
			}
		}
		if m.deepest < 4 || found < 8 {
			t.Errorf("day %d: he came to level %d and found %d", day, m.deepest, found)
		}
		b := m.load
		m.moleTo(day == 2)
		m.bot = false
		g.wait(400)
		if _, ok := g.Top().(*sheet); ok != (day == 2) {
			t.Errorf("day %d: the mole has nothing to say, or too much: %T", day, g.Top())
		} else if ok {
			g.press(KA)
			g.wait(3)
		}
		if m.level != 0 || m.load != 0 || len(m.brought) == 0 && b > 0 {
			t.Errorf("day %d: level %d, still %d in the pack, %d kinds brought", day, m.level, m.load, len(m.brought))
		}
		m.goOut()
		g.wait(40)
		if _, ok := g.Top().(*verdict); !ok {
			t.Fatalf("day %d: no reckoning but %T", day, g.Top())
		}
		g.press(KB)
		g.wait(80)
		if _, ok := g.Top().(*play); !ok {
			t.Fatalf("day %d: not back in the world but %T", day, g.Top())
		}
		// what was dug stays dug on this day
		dug := 0
		q := m.w.newMining()
		for k := range q.cells {
			dug += b2i(m.cells[k].kind == mAir && q.cells[k].kind != mAir)
		}
		if dug > 0 {
			t.Errorf("day %d: %d cells have grown back", day, dug)
		}
	}
}

// Each of the eight guardians can be made to give up, and then the way is open.
func TestGuardians(t *testing.T) {
	g, m := mineAt(t, 2)
	m.w.Tools["pick"] = 2
	m.bot = true
	for l := 5; l <= mLevels; l += 5 {
		m.guard = nil
		m.x, m.y = 11*mT<<8, (levelTop(l)+8)*mT<<8
		m.level, m.ground, m.vy = 0, true, 0
		m.where()
		if m.guard == nil {
			t.Fatalf("level %d: nobody is there", l)
		}
		n, hurt := 0, 0
		for ; n < 60*200 && m.guard.done == 0; n++ {
			g.In.any = 0
			if m.hearts < 3 {
				hurt++
			}
			m.hearts, m.over = 3, 0
			g.wait(1)
		}
		if m.guard.done == 0 {
			t.Errorf("level %d: the guardian is still there after %d ticks, round %d, hp %d", l, n, m.guard.round, m.guard.hp)
			m.w.Flags["mine:guard"] = l
			continue
		}
		t.Logf("level %d: %d seconds, hurt %d times", l, n/60, hurt)
		if m.at(19, levelTop(l)+8).hard() {
			t.Errorf("level %d: the gate is shut", l)
		}
	}
}

// Ladders and ropes carry him, and he comes out at the top.
func TestMinerClimbs(t *testing.T) {
	g, m := mineAt(t, 2)
	top := levelTop(2)
	for y := top; y < top+8; y++ {
		for x := 3; x < 12; x++ {
			m.set(x, y, mAir)
		}
	}
	for x := 3; x < 12; x++ {
		m.set(x, top+8, mRock)
		m.set(x, top+3, mRock)
	}
	for y := top + 3; y < top+8; y++ {
		m.set(5, y, mAir)
		m.at(5, y).climb = 1
	}
	m.foes, m.things = nil, nil
	m.x, m.y = (5*mT+8)<<8, (top+8)*mT<<8
	m.where()
	g.hold(160, KUp)
	if y := m.y >> 8 / mT; y != top+3 {
		t.Errorf("he stands in row %d and not on the ladder at %d", y-top, 3)
	}
	g.hold(20, KRight)
	g.wait(30)
	if !m.ground || m.y>>8 != (top+3)*mT {
		t.Errorf("he does not stand beside the hole: %d, %v", m.y>>8-(top+3)*mT, m.ground)
	}
	g.hold(30, KLeft)
	m.x = (5*mT + 8) << 8
	g.hold(120, KDown)
	if m.y>>8 != (top+8)*mT {
		t.Errorf("he did not come down: %d", m.y>>8-(top+8)*mT)
	}
}
