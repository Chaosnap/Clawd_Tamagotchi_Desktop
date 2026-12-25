package px

import "testing"

// In the violet light of the evening grass stays green, Clawd stays orange, and what has no colour of its own takes that of the light.
func TestHues(t *testing.T) {
	s := NewStage(8, 8)
	s.Hues = true
	light := func(r, g, b int) (int, int, int) {
		a, u := s.own(r, g, b)
		p, _ := s.under(r, g, b, a[0]+u[0], a[1]+u[1], a[2]+u[2])
		return int(p & 255), int(p >> 8 & 255), int(p >> 16)
	}
	for _, q := range []struct {
		name     string
		amb, sun [3]int
		orange   int // how much more green than blue there has to be in him, in hundredths
	}{{"18:40", [3]int{134, 120, 160}, [3]int{77, 48, 32}, 15}, {"19:50", [3]int{96, 98, 150}, [3]int{24, 28, 46}, 0}} {
		s.Amb, s.Sun = q.amb, q.sun
		s.hues()
		if r, g, b := light(150, 186, 92); g <= r+8 || g <= b {
			t.Errorf("%s: grass is not green: %d %d %d", q.name, r, g, b)
		}
		if r, g, b := light(217, 120, 87); r <= g || (g-b)*100 < (r-b)*q.orange {
			t.Errorf("%s: he is not orange: %d %d %d", q.name, r, g, b)
		}
		if r, g, b := light(200, 200, 200); b <= g || r+12 < g {
			t.Errorf("%s: snow does not take the colour of the light: %d %d %d", q.name, r, g, b)
		}
	}
	s.Amb, s.Sun = [3]int{170, 178, 204}, [3]int{104, 92, 66}
	s.hues()
	if r, g, b := light(150, 186, 92); abs(r-150) > 14 || abs(g-186) > 14 || abs(b-92) > 14 {
		t.Errorf("by day colours are as they are: %d %d %d", r, g, b)
	}
}

// TestProfile: a young plant stands a little above the earth, so its foot is below the lower edge of its picture. In a sheet something else
// comes there, or nothing at all: the last row of the sheet once stopped the game when a lamp shone on such a plant.
func TestProfile(t *testing.T) {
	s := NewStage(32, 32)
	p := NewPic(5, 4, 2, 7)
	p.Rect(-1, -7, 3, 4, 9)
	o := s.profile(p, false)
	if len(o.at) != 8 {
		t.Fatalf("%d rows instead of 7", len(o.at)-1)
	}
	for h := range 7 {
		q := o.all[o.at[h]:o.at[h+1]]
		if len(q) != b2n(h >= 3) || len(q) == 1 && q[0] != (run{-1, 1}) {
			t.Errorf("row %d: %v", h, q)
		}
	}
}

func b2n(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestLampShadow: a table stands beside a lamp. Light comes through between its legs, close to it its shadow has a clear edge, and far from
// it a soft one.
func TestLampShadow(t *testing.T) {
	s := NewStage(160, 100)
	s.Begin(1)
	s.C.Fill(RGB(200, 200, 200))
	p := NewPic(20, 14, 10, 14)
	p.Rect(-10, -14, 20, 3, 9)
	p.Rect(-10, -11, 2, 11, 9)
	p.Rect(8, -11, 2, 11, 9)
	s.Shine(Lamp{X: 80, Y: 80, H: 40, R: 160, Col: RGB(255, 200, 150), A: 256, Cast: true}, []Caster{{P: p, X: 80, Y: 60, Deep: 3}})
	at := func(x, y int) int { return int(s.lamp[(y*160+x)*3]) }
	// the lamp is 40 high and 20 rows in front of it: the foot stays where it is, and what is 11 high falls 7 rows behind it
	if leg, gap := at(70, 57), at(80, 57); leg*3 > gap*2 {
		t.Errorf("behind a leg there is %d, between the legs %d", leg, gap)
	}
	if top, free := at(80, 49), at(80, 40); top*3 > free*2 {
		t.Errorf("behind the top there is %d, further away %d", top, free)
	}
	for _, v := range s.cast {
		for _, k := range v.m {
			if k != 0 {
				t.Fatal("the next lamp would see these shadows")
			}
		}
	}
}

// TestShoulder: however bright the light is, a colour stays below white and keeps its hue, and more light is never darker.
func TestShoulder(t *testing.T) {
	s := NewStage(8, 8)
	was := 0
	for l := 0; l < 2000; l += 7 {
		p, _ := s.under(230, 190, 120, l, l, l)
		r, g, b := int(p&255), int(p>>8&255), int(p>>16&255)
		if r < was-1 || r > 254 || l > 200 && (r-g < 8 || g-b < 12) {
			t.Fatalf("light %d: %d %d %d after %d", l, r, g, b, was)
		}
		was = r
	}
}
