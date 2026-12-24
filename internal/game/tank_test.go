package game

import (
	"testing"
	"time"
)

func tankAt(t *testing.T) (*Game, *tanking) {
	g, w := playing(t)
	g.Blind = true
	w.atMachine("tank")
	w.playGame("tank")
	through(g, w, 80)
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("the tank did not open: %T", g.Top())
	}
	m := f.m.(*tanking)
	m.free()
	g.Pop()
	return g, m
}

// What the materials do to each other when nobody helps them.
func TestTankMatter(t *testing.T) {
	for _, c := range []struct {
		name, text string
		ticks      int
		want       string
		n          int
	}{
		{"lava in water becomes rock", "cup wall 90,60 60,60 3\nfill water 93,90 54,27\nlava 110,64 20,10", 400, "rock", 60},
		{"sand and lava make glass", "cup wall 90,60 60,60 3\nfill sand 93,107 54,10\nlava 100,90 40,10", 900, "glass", 45},
		{"salt in water makes brine", "cup wall 90,60 60,60 3\nfill water 93,90 54,27\nsalt 110,70 20,8", 700, "brine", 200},
		{"wood burns", "wood 60,90 100,6\nfire 100,84 20,6", 1200, "wood", -340},
		{"ice melts over fire", "cup wall 90,60 60,60 3\nice 93,80 54,8\nfire 100,90 40,20", 300, "water", 40},
		{"a seed in mud grows and blossoms", "cup wall 100,100 40,40 4\nfill earth 104,120 32,16\nfill water 104,116 32,4\ndrop seed 112,112 3 8", 1600, "flower", 4},
		{"oil floats", "cup wall 90,60 60,60 3\nfill oil 93,100 54,17\nfill water 93,80 54,18", 1500, "oil", 800},
		{"acid does not eat glass", "cup glass 90,60 60,60 3\nfill acid 93,90 54,27", 900, "glass", 510},
		{"acid eats metal", "cup glass 90,60 60,60 3\nmetal 100,110 40,6\nfill acid 93,90 54,27", 900, "metal", -40},
		{"a spring never stops", "cup glass 90,60 60,60 3\nspring 116,70 8,4\ndrop water 118,69 1 1", 900, "water", 700},
	} {
		q := newTank(5)
		q.build(c.text)
		for range c.ticks {
			q.step()
		}
		n := q.count(matterByID(c.want), 0, 0, tankW, tankH)
		if c.n >= 0 && n < c.n || c.n < 0 && n > -c.n {
			t.Errorf("%s: %d %s, wanted %d", c.name, n, c.want, c.n)
		}
		t.Logf("%-36s %5d %s", c.name, n, c.want)
	}
	q := newTank(3) // the current
	_, lamps := q.build("bat 40,60\nmetal 47,63 60,1\nlamp 107,60")
	for range 120 {
		q.step()
	}
	if n, ok := q.wishes(&wish{kind: wishLit, n: 1}, lamps); !ok {
		t.Errorf("the lamp at the end of the wire is dark: %d", n)
	}
}

// Every experiment can be done the way it is written down, with three stars.
func TestTankTrials(t *testing.T) {
	g, m := tankAt(t)
	for i, q := range trials {
		m.open(i)
		m.bot = true
		n, from := 0, time.Now()
		worst := make([]int, len(q.Want))
		for n < 60*60 && m.over == 0 {
			g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
			n++
			for k := range worst {
				worst[k] = max(worst[k], m.have[k])
			}
		}
		took := time.Since(from)
		say := ""
		for k := range q.Want {
			s := &q.Want[k]
			say += "  " + stuff[s.m].ID + " " + num(m.have[k]) + " (" + num(worst[k]) + ") of " + num(s.n)
		}
		say += "  left"
		for k, p := range q.Kit {
			say += " " + stuff[p.m].ID + " " + num(m.left[k])
		}
		if m.over == 0 {
			t.Errorf("%2d %s does not work:%s", i, q.Name.En, say)
		} else if m.stars < 3 {
			t.Errorf("%2d %s: %d stars, %d used, not %d:%s", i, q.Name.En, m.stars, m.used, q.Best[0], say)
		}
		if m.over == 0 { // what it looks like
			for y := 0; y < tankH; y += 6 {
				l := make([]byte, 0, 80)
				for x := 0; x < tankW; x += 3 {
					var n [mtKinds]int
					best := uint8(0)
					for k := range 18 {
						if k := m.q.m[m.q.at(x+k%3, y+k/3)]; k != mtNone {
							if n[k]++; n[k] > n[best] || best == 0 {
								best = k
							}
						}
					}
					l = append(l, " #sESwWoALcgf*BWMGIsC!FafX+OSD"[min(int(best), 29)])
					if best > 29 {
						l[len(l)-1] = "rmb'~e|@:R"[best-30]
					}
				}
				t.Logf("%s", l)
			}
		}
		t.Logf("%2d %-34s %d stars, %4d used of %4d/%4d, %4d ticks, %3d ms %s", i, q.Name.En, m.stars, m.used, q.Best[0], q.Best[1], n, took.Milliseconds(), say)
	}
}

// What he has drawn is there again the next time.
func TestTankKeeps(t *testing.T) {
	_, m := tankAt(t)
	for k := range tankScenes {
		m.scene(k)
		for range 50 {
			m.tick()
		}
		m.keep()
		n := len(m.w.Tank)
		was := append([]uint8(nil), m.q.m...)
		m.free()
		for i := range was {
			if was[i] != m.q.m[i] {
				t.Fatalf("%s: grain %d is %d and was %d", tankScenes[k].ID, i, m.q.m[i], was[i])
			}
		}
		t.Logf("%-8s %6d bytes, %d lamps", tankScenes[k].ID, n, len(m.lamps))
	}
	if p := m.picture(); len(p) != 64*44 {
		t.Error("the picture has another size")
	}
}

// He jumps in, walks about, swims and comes out; there is always all of him and never more.
func TestTankDive(t *testing.T) {
	g, m := tankAt(t)
	count := func() int { return m.q.count(mtHero, 0, 0, tankW, tankH) }
	for k := range tankScenes {
		m.scene(k)
		m.dive()
		if !m.body.in {
			t.Fatalf("%s: he does not get in", tankScenes[k].ID)
		}
		lo, hi := tankW, 0
		for n := range 1500 {
			in := &Input{Now: g.In.Now, MX: -1, MY: -1}
			switch n / 250 % 3 {
			case 0:
				in.Held = 1 << KRight
			case 1:
				in.Held = 1 << KLeft
			}
			if n%50 == 0 {
				in.Hit = 1 << KUp
				in.Held |= 1 << KUp
			}
			g.Tick(in)
			if c := count(); c != bodyW*bodyH {
				t.Fatalf("%s: %d grains of him after %d ticks", tankScenes[k].ID, c, n)
			}
			x, y := m.body.x>>8, m.body.y>>8
			lo, hi = min(lo, x), max(hi, x)
			if x < bodyW/2 || x > tankW-bodyW/2 || y < bodyH-1 || y >= tankH {
				t.Fatalf("%s: he is outside, %d, %d", tankScenes[k].ID, x, y)
			}
		}
		m.dive()
		if n := count(); n > 0 {
			t.Errorf("%s: %d grains of him are left", tankScenes[k].ID, n)
		}
		t.Logf("%-8s he walked from %d to %d", tankScenes[k].ID, lo, hi)
	}
}

// A tank full of everything must not take too long.
func TestTankSpeed(t *testing.T) {
	_, m := tankAt(t)
	worst := time.Duration(0)
	for k := range tankScenes {
		m.scene(k)
		from := time.Now()
		for range 300 {
			m.q.step()
		}
		one := time.Since(from) / 300
		worst = max(worst, one)
		t.Logf("%-8s %v for a step", tankScenes[k].ID, one)
	}
	m.fresh(3)
	m.q.build("fill water 0,0 240,40\nfill sand 0,40 240,30\nfill oil 0,70 240,30\nfill gas 0,100 240,44")
	from := time.Now()
	for range 300 {
		m.q.step()
	}
	one := time.Since(from) / 300
	t.Logf("%-8s %v for a step", "full", one)
	if one > 6*time.Millisecond {
		t.Errorf("a full tank takes %v for a step", one)
	}
}
