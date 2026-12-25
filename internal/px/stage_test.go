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
	l := s.profile(p, false)
	if len(l) != 7 {
		t.Fatalf("%d rows instead of 7", len(l))
	}
	for h, q := range l {
		if empty := q.a > q.b; empty != (h < 3) || !empty && (q.a != -1 || q.b != 1) {
			t.Errorf("row %d: %d to %d", h, q.a, q.b)
		}
	}
}
