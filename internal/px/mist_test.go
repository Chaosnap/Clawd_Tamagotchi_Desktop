package px

import "testing"

// step gives the largest jump of the red between two neighbours on the lit picture, along the rows and along the columns.
func step(c *Canvas) (most, top int) {
	at := func(x, y int) int { return int(c.P[y*c.W+x] & 255) }
	for y := 1; y < c.H; y++ {
		for x := 1; x < c.W; x++ {
			most = max(most, abs(at(x, y)-at(x-1, y)), abs(at(x, y)-at(x, y-1)))
			top = max(top, at(x, y))
		}
	}
	return
}

// TestSoftLight: light in the air has no edge anywhere, and it does not fill the picture with stripes.
func TestSoftLight(t *testing.T) {
	for _, q := range []struct {
		name string
		f    func(s *Stage)
	}{
		{"veil", func(s *Stage) {
			s.Veil(func(x, y int) int { return max(0, 120-abs(x-80)*2-abs(y-50)*2) }, RGB(255, 200, 150), false)
		}},
		{"shaft", func(s *Stage) { s.Shaft(90, 5, 14, 20, 50, 95, 30, 110, RGB(255, 200, 150), 7, 9999) }},
		{"bow", func(s *Stage) { s.Bow(230, 100, 160, 22, 5, 95, 150, 7) }},
	} {
		s := NewStage(160, 100)
		s.C.Fill(RGB(40, 40, 40))
		s.Begin(1)
		clear(s.F.P)
		q.f(s)
		if most, top := step(s.F); top < 40 || most > 12+top/16 {
			t.Errorf("%s: %d bright, with a step of %d", q.name, top, most)
		}
	}
}

// TestShaftHidden: who stands before the light hides it, who stands behind it does not.
func TestShaftHidden(t *testing.T) {
	s := NewStage(160, 100)
	s.Begin(1)
	for y := 40; y < 60; y++ {
		for x := range 160 {
			s.C.Z[y*160+x] = 90
		}
	}
	light := func(base int) int {
		clear(s.F.P)
		s.Shaft(60, 5, 40, 100, 60, 95, 40, 100, RGB(255, 200, 150), 7, base)
		return int(s.F.P[100*320+160] & 255)
	}
	if a, b := light(80), light(95); a != 0 || b == 0 {
		t.Errorf("before it %d, behind it %d", a, b)
	}
}

// TestBlockShadow: the shadow of a house is one shape: every row of it is one piece, and its end moves on evenly, without teeth.
func TestBlockShadow(t *testing.T) {
	p := NewPic(60, 50, 30, 50)
	p.Rect(-26, -36, 52, 36, 9)
	for i := range 14 {
		p.Rect(-28+i*2, -37-i, 56-i*4, 1, 9)
	}
	for _, skew := range []int{360, 90, -200} {
		s := NewStage(240, 160)
		s.Begin(1)
		s.BlockShadow(Caster{P: p, X: 120, Y: 130, Deep: 25}, skew, 105)
		ends := [2][]int{}
		for y := range s.C.H {
			row, a, b, gaps := s.far[y*240:(y+1)*240], -1, -1, 0
			for x, v := range row {
				if v = max(v, s.near[2*y*480+2*x]); v > 0 {
					if b >= 0 && x > b+1 {
						gaps++
					}
					if a < 0 {
						a = x
					}
					b = x
				}
			}
			if gaps > 0 {
				t.Fatalf("skew %d, row %d: %d gaps", skew, y, gaps)
			}
			if a >= 0 && a > 0 && b < 239 {
				ends[0], ends[1] = append(ends[0], a), append(ends[1], b)
			}
		}
		if len(ends[0]) < 25 {
			t.Fatalf("skew %d: only %d rows", skew, len(ends[0]))
		}
		for k, l := range ends {
			turns := 0
			for i := 2; i < len(l); i++ {
				if (l[i]-l[i-1])*(l[i-1]-l[i-2]) < 0 {
					turns++
				}
			}
			if turns > 2 {
				t.Errorf("skew %d, side %d: it goes to and fro %d times: %v", skew, k, turns, l)
			}
		}
	}
}
