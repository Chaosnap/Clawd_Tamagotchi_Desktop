package game

import (
	"testing"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func playing(t *testing.T) (*Game, *World) {
	t.Helper()
	g := New(memStore{}, newListener(t), time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
	g.Blind = true
	w := stageWorld(g, 1, 3, 600, Sunny)
	g.Swap(&play{})
	g.wait(2)
	return g, w
}

// Out of every house and away from every sight: with the arrow key, and with the key for everything.
func TestWayOut(t *testing.T) {
	g, w := playing(t)
	for id, p := range w.places {
		if p == w.land {
			continue
		}
		if _, _, _, ok := p.wayOut(); !ok {
			if id != "greenhouse" {
				t.Errorf("%s has no way out", id)
			}
			continue
		}
		for _, how := range []string{"left", "key"} {
			in := p.Spots["in"]
			w.goTo(id, in[0], in[1], Front)
			g.wait(70)
			if w.here != p {
				t.Fatalf("%s: he is in %s", id, w.here.ID)
			}
			n := 0
			for ; n < 500 && w.here == p; n++ {
				if how == "left" {
					g.hold(1, KLeft)
					continue
				}
				if x, _ := w.hero.Px(); x > in[0]+8 {
					g.hold(1, KLeft)
				} else if n%60 == 0 {
					if w.near == nil || !w.near.out {
						g.hold(3, KLeft)
						continue
					}
					g.press(KA)
				} else {
					g.wait(1)
				}
			}
			want := w.land
			if id == "die" { // behind the round door in the lab
				want = w.places["home"]
			}
			if w.here != want {
				x, y := w.hero.Px()
				t.Errorf("%s: he cannot get out (%s), he stands at %d,%d", id, how, x, y)
			}
			g.wait(60)
		}
	}
}

// At home the other floor can be reached by the ladder only, whatever keys are pressed.
func TestFloors(t *testing.T) {
	g, w := playing(t)
	h := w.places["home"]
	rnd := NewRand(77)
	floor := func() int {
		_, y := w.hero.Px()
		return b2i(y > 176)
	}
	w.goTo("home", 120, 222, Front)
	g.wait(70)
	was, climbs := floor(), 0
	for range 500 {
		k := []Btn{KUp, KDown, KLeft, KRight, KUp, KDown}[rnd.N(6)]
		for range 5 + rnd.N(60) {
			g.hold(1, k)
			if w.here != h { // he went out of the door
				w.goTo("home", 230, 222, Front)
				g.wait(70)
				was = floor()
				break
			}
			x, y := w.hero.Px()
			if !h.Free(x, y, 14) {
				t.Fatalf("he stands in something at %d,%d", x, y)
			}
			if f := floor(); f != was {
				if was = f; h.ladderAt(x, y) == nil {
					t.Fatalf("another floor at %d,%d, and no ladder", x, y)
				}
				climbs++
			}
		}
	}
	t.Log(climbs, "times on the ladder")
	w.goTo("home", 220, 216, Away)
	g.hold(400, KUp)
	if floor() != 0 {
		x, y := w.hero.Px()
		t.Errorf("he does not come up the ladder: %d,%d", x, y)
	}
	g.wait(3)
	if n := w.near; n == nil || n.rail == nil || n.up {
		t.Errorf("no way down is offered at the top of the ladder: %+v", n)
	}
	g.press(KA)
	g.wait(260)
	if floor() != 1 {
		x, y := w.hero.Px()
		t.Errorf("he does not climb down by himself: %d,%d", x, y)
	}
}

// Whoever walks moves his legs, whichever way he goes and whatever he carries.
func TestStride(t *testing.T) {
	g, w := playing(t)
	at := w.land.Spots["plaza"]
	for _, q := range []Weather{Sunny, Rain} {
		for _, k := range []Btn{KRight, KLeft, KDown, KUp} {
			w.plan.W = q
			d := map[Btn][2]int{KRight: {1, 0}, KLeft: {-1, 0}, KDown: {0, 1}, KUp: {0, -1}}[k]
			x, y := at[0], at[1]
			for try := 0; ; try++ { // a point with room before him
				x, y = w.land.Near(at[0]+try%9*16-64, at[1]+try/9*16-40, 14)
				free := true
				for n := range 60 {
					free = free && w.land.Free(x+d[0]*n, y+d[1]*n, 14)
				}
				if free || try > 200 {
					break
				}
			}
			w.goTo("land", x, y, Front)
			g.wait(70)
			g.hold(6, k)
			legs := map[[4]Leg]bool{}
			for range 30 {
				g.hold(1, k)
				if w.hero.moved == 0 {
					t.Fatalf("he does not walk (%d)", k)
				}
				p := w.hero.animate(w)
				legs[p.L] = true
			}
			if len(legs) < 4 {
				t.Errorf("only %d positions of the legs while he walks (%d, %s)", len(legs), k, w.hero.clip.Name)
			}
		}
	}
	w.goTo("home", 220, 216, Away)
	g.wait(70)
	g.hold(40, KUp)
	if w.hero.clip.Name != "climb" {
		t.Errorf("on the ladder he does %q", w.hero.clip.Name)
	}
}

// He is one piece: when he leans nothing slides apart, and in no action a part of him floats beside him.
func TestOnePiece(t *testing.T) {
	d := NewDoll()
	for _, id := range []string{"", "pajama", "santa", "detective", "wizard", "chef"} {
		o := Outfit{}
		if id != "" {
			o = LookOf(id).Outfit
		}
		o.Back = ""
		plain := *d.Draw(&Pose{}, &o, 0)
		plain.P = append([]uint8{}, plain.P...)
		for tilt := -4; tilt <= 4; tilt++ {
			p := d.Draw(&Pose{Tilt: tilt}, &o, 0)
			by := (abs(tilt) + 1) / 2 * sgn(tilt)
			for y := -30; y < -4; y++ {
				for x := -20; x < 20; x++ {
					if a, b := plain.P[(y+plain.AY)*plain.Stride+x+plain.AX], p.P[(y+p.AY)*p.Stride+x+by+p.AX]; a != b {
						t.Fatalf("%s, tilt %d: pixel %d,%d is %d instead of %d", id, tilt, x, y, b, a)
					}
				}
			}
		}
	}
	for name, c := range Clips {
		for i := range 12 {
			p := c.At(c.Len*(2*i+1)/24, &Pose{})
			p.Sign, p.Tool, p.Mouth, p.Low = "", "", "", 0
			if n := pieces(d.Draw(&p, &Outfit{}, 0)); n != 1 {
				t.Errorf("%s: he falls into %d pieces at %d of %d", name, n, c.Len*(2*i+1)/24, c.Len)
				break
			}
		}
	}
}

// pieces counts the separate parts of a picture.
func pieces(p *px.Pic) (n int) {
	seen := make([]bool, p.W*p.H)
	var todo [][2]int
	for y := range p.H {
		for x := range p.W {
			if p.P[y*p.Stride+x] == 0 || seen[y*p.W+x] {
				continue
			}
			n++
			todo = append(todo, [2]int{x, y})
			seen[y*p.W+x] = true
			for len(todo) > 0 {
				q := todo[len(todo)-1]
				todo = todo[:len(todo)-1]
				for j := max(0, q[1]-1); j <= min(p.H-1, q[1]+1); j++ {
					for i := max(0, q[0]-1); i <= min(p.W-1, q[0]+1); i++ {
						if p.P[j*p.Stride+i] != 0 && !seen[j*p.W+i] {
							seen[j*p.W+i] = true
							todo = append(todo, [2]int{i, j})
						}
					}
				}
			}
		}
	}
	return
}

// He is never lost: whatever hides him gets thin, and comes back when he has gone on.
func TestThin(t *testing.T) {
	g, w := playing(t)
	n := 0
	for _, q := range w.land.Things {
		p := q.S.F[0]
		if q.Hidden || p.H < 40 || p.W < 40 || q.hides(q.X, q.Y-14) < 16 || !w.land.Free(q.X, q.Y-14, 14) {
			continue
		}
		if n++; n > 12 {
			break
		}
		w.goTo("land", q.X, q.Y-14, Front)
		g.wait(70)
		if q.Thin != thinnest {
			t.Errorf("%s at %d,%d hides him", q.S.Name, q.X, q.Y)
		}
		w.goTo("land", w.land.Spots["plaza"][0], w.land.Spots["plaza"][1]+20, Front)
		g.wait(40)
		if q.Thin != 0 {
			t.Errorf("%s stays thin", q.S.Name)
		}
	}
	t.Log(n, "things looked at")
}

// The swing goes to and fro, never to the side, and he stays on it.
func TestSwing(t *testing.T) {
	g, w := playing(t)
	q := w.land.Swings[0]
	w.goTo("land", q.X, q.Y+20, Front)
	g.wait(70)
	w.run(&w.hero.Actor, true, func(s *S) { swinging(s, q) })
	low, high, near, far := 99, 0, -99, 99
	for i := range 900 {
		g.wait(1)
		x, y := w.hero.Px()
		if x != q.X {
			t.Fatalf("he is %d pixels beside the seat", x-q.X)
		}
		if i > 500 {
			row, z := q.hang(w.T, nil)
			if y != row || w.hero.Z != z-4 {
				t.Fatalf("the seat is at %d, %d and he at %d, %d", row, z, y, w.hero.Z)
			}
			low, high, near, far = min(low, z), max(high, z), max(near, row-q.Y), min(far, row-q.Y)
		}
	}
	if low < 8 || low > 12 || high < 16 || near < 10 || far > -10 {
		t.Errorf("height %d..%d, way %d..%d", low, high, far, near)
	}
	g.hold(5, KDown)
	if x, y := w.hero.Px(); w.hero.busy() || w.hero.Z != 0 || !w.land.Free(x, y, 14) {
		t.Error("he does not get off")
	}
	g.wait(400)
	if q.Data != 0 {
		t.Error("the swing does not come to rest")
	}
}

// Everything on the instruments does something, and tells what.
func TestInstruments(t *testing.T) {
	g, w := playing(t)
	g.Set.Hud = hudFull
	p := g.Top().(*play)
	g.wait(60)
	click := func(x, y int) {
		g.hover(2, x, y)
		g.Tick(&Input{Now: g.In.Now, MX: x, MY: y, MIn: true, MHeld: 1, MHit: 1})
		g.hover(12, x, y)
	}
	for _, q := range []struct {
		x, y int
		id   string
	}{{hudM + 14, hudM + 14, "face"}, {needX + 10, hudM + 14, "need0"}, {coinX + 14, hudM + 14, "coins"}, {W - 60, hudM + 12, "sky"}, {W - 60, 60, "map"}} {
		if s := p.hudAt(w, q.x, q.y); s != q.id {
			t.Fatalf("%q is at the place of %q", s, q.id)
		}
		click(q.x, q.y)
		if g.Top() == Screen(p) {
			t.Errorf("a click on %q opens nothing", q.id)
		}
		g.Swap(p)
		for g.Top() != Screen(p) {
			g.Pop()
		}
		g.wait(20)
	}
	click(needX+2*needW+10, hudM+14)
	if w.hero.label != "dance" || !w.hero.busy() {
		t.Error("he does not dance")
	}
	click(beltX+5*beltStep+10, H-20)
	if w.HotAt != 5 {
		t.Error("a click on the belt chooses nothing")
	}
}

// Usually the picture belongs to the world: the instruments come when they are wanted, and go again.
func TestSlim(t *testing.T) {
	g, w := playing(t)
	p := g.Top().(*play)
	g.hover(400, W/2, H/2)
	if p.in != [3]int{} {
		t.Fatalf("instruments are there without a reason: %v", p.in)
	}
	g.press(K4)
	g.hover(20, W/2, H/2)
	if p.in != [3]int{0, 0, 256} || w.HotAt != 3 {
		t.Errorf("after choosing something: %v", p.in)
	}
	g.hover(300, W/2, H/2)
	if p.in != [3]int{} {
		t.Errorf("they do not go again: %v", p.in)
	}
	for i, q := range [3][2]int{{60, 4}, {W - 40, 10}, {W / 2, H - 4}} {
		g.In.MMoved, g.still = true, 0
		g.hover(30, q[0], q[1])
		if p.in[i] != 256 || p.in[0]+p.in[1]+p.in[2] != 256 {
			t.Errorf("the mouse at the edge %v: %v", q, p.in)
		}
		g.hover(60, W/2, H/2)
	}
	g.press(KPeek)
	g.wait(30)
	if p.in != [3]int{256, 256, 256} {
		t.Errorf("H does not show them: %v", p.in)
	}
	g.wait(400)
	g.Set.Hud = hudNone
	g.press(K3)
	g.hover(20, 60, 4)
	if p.in != [3]int{} {
		t.Errorf("hidden, but there: %v", p.in)
	}
	g.Set.Hud = hudFull
	g.wait(30)
	if p.in != [3]int{256, 256, 256} {
		t.Errorf("always there, but not there: %v", p.in)
	}
}

// TestPassages: a house with a way of its own shows it every time somebody goes in or out, not only once a day.
func TestPassages(t *testing.T) {
	g, w := playing(t)
	for id, kind := range turns {
		for i := range 3 {
			in := w.places[id].Spots["in"]
			w.change(id, in[0], in[1], Right)
			if g.tilt == nil || g.tilt.kind != kind || g.tilt.back {
				t.Fatalf("%s: the way in is another one the %d. time", id, i+1)
			}
			g.wait(80)
			if g.tilt != nil || w.here.ID != id {
				t.Fatalf("%s: he does not arrive", id)
			}
			w.goOut()
			if g.tilt == nil || g.tilt.kind != kind || !g.tilt.back {
				t.Fatalf("%s: the way out is another one the %d. time", id, i+1)
			}
			g.wait(80)
		}
	}
}
