package game

// Whatever stands before him and hides him gets thin, so that he is never lost behind a stall or under a tree.

const thinnest = 150 // so much is taken away from it, of 256

// hides tells how much of a small body at (x, y) a thing covers, in points of 20.
func (t *Thing) hides(x, y int) (n int) {
	if t.Y <= y || t.Hidden || t.S.On == "rug" {
		return
	}
	p := t.S.F[0]
	for j := range 4 {
		for i := range 5 {
			a, b := x-8+i*4-t.X, y-15+j*4-t.Y+t.Lift+p.AY
			if t.Flip {
				a = -a
			}
			if a += p.AX; a >= 0 && b >= 0 && a < p.W && b < p.H && p.P[b*p.Stride+a] != 0 {
				n++
			}
		}
	}
	return
}

// tickThin lets things before him fade, and brings them back when he has gone on.
func (w *World) tickThin() {
	x, y := w.hero.Px()
	if w.T%4 == 0 && w.hero.pin == nil {
		for _, t := range w.here.Things {
			if t.Y <= y || t.Y > y+120 || abs(t.X-x) > 90 {
				continue
			}
			if most := 8 - b2i(t.Thin > 0)*3; t.hides(x, y-w.hero.Z) > most {
				if t.Thin == 0 {
					w.thins = append(w.thins, t)
				}
				t.Thin, t.behind = max(t.Thin, 1), w.T
			}
		}
	}
	n := 0
	for _, t := range w.thins {
		want := 0
		if w.T-t.behind < 8 && t.behind <= w.T {
			want = thinnest
		}
		if t.Thin += clamp(want-t.Thin, -10, 10); t.Thin > 0 {
			w.thins[n] = t
			n++
		}
	}
	w.thins = w.thins[:n]
}
