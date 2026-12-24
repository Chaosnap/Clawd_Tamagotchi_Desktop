package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The swing. Its frame is a picture, the ropes and the seat are worked out from one angle: they go away from us and towards us, never to
// the side. Who sits on it moves with the seat and only with it.

const (
	beamAt  = 44      // height of the beam from which it hangs
	ropeLen = 34      // so the seat rests ten pixels over the ground
	swingTo = 28 * 16 // how far it goes at most, 1/16 of 1/256 of a turn
)

// swingT is the time in its round: 0 is the middle on the way to us.
func swingT(t int) int { return t * 5 / 3 & 255 }

// finely is the sine of an angle that is given 16 times finer.
func finely(a int) int { return (px.Sin(a>>4)*(16-a&15) + px.Sin(a>>4+1)*(a&15)) >> 4 }

// hang tells where the seat is: over which row of the ground, and how high.
func (t *Thing) hang(T int, air *Air) (row, high int) {
	far := t.Data
	if far == 0 && air != nil { // nobody has touched it for a while: the wind plays with it
		far = 12 + min(abs(air.gust(t.X, t.Y, T))/2, 70)
	}
	a := far * px.Sin(swingT(T)) >> 14
	d, z := finely(a)*ropeLen>>6, beamAt<<8-finely(a+64*16)*ropeLen>>6
	return t.Y + (d*5/8+128)>>8, (z + 128) >> 8
}

// seat is what hangs between the ropes; it takes its place among those who walk about, so it can be before or behind the frame.
type seat struct {
	t   *Thing
	row int
	z   int
}

func (q seat) Feet() (int, int) { return q.t.X, q.row }

func (q seat) Draw(v *View) {
	x, y := q.t.X, q.row-q.z
	e := clamp((q.row-q.t.Y)/6, -1, 1) // nearer to us everything is a little wider
	top := q.t.Y - beamAt + 1
	mid := top + (y-top)/2
	for _, s := range [2]int{-1, 1} {
		a, b := x+s*10, x+s*(10+e)
		if s < 0 {
			a, b = a-1, b-1
		}
		if y > top {
			v.Dot(a, top, 1, mid-top, px.Wood[6])
			v.Dot(b, mid, 1, y-mid, px.Wood[6])
		}
	}
	v.Blot(x, q.row, 8, 1, 40)
	v.Dot(x-12-e, y, 24+2*e, 2, px.Red[3])
	v.Dot(x-12-e, y+2, 24+2*e, 1, px.Red[1])
}

func swinging(s *S, t *Thing) {
	w, a := s.W, s.A
	place := a.Place
	defer func() {
		a.pin, a.Z = nil, 0
		if a.Place == place { // he jumps off to the front
			x, y := place.Near(t.X, t.Y+10, a.Wide)
			a.X, a.Y = x<<8+128, y<<8+128
		}
	}()
	a.Dir, a.pin = Front, &[3]int{t.X, t.Y, beamAt + 6}
	a.tell("swing")
	w.stat("swing")
	w.swung = t
	for i := 0; i < 1500 || w.steered(); i++ {
		t.Data = min(t.Data+1, swingTo)
		row, high := t.hang(w.T, nil)
		a.X, a.Y, a.Z = t.X<<8+128, row<<8+128, high-4
		k := swingT(w.T)
		switch { // he stretches his legs on the way up to us and pulls them in on the way back
		case t.Data < 90:
			a.set = "swingsit"
		case k < 64 || k >= 192:
			a.set = "swingfore"
		default:
			a.set = "swingback"
		}
		if k < swingT(w.T-1) && t.Data > 60 {
			w.noise(a, "swish")
		}
		if i%60 == 59 {
			w.feel(0, 0, 3)
		}
		s.Wait(1)
	}
}

// restSwing lets a swing come to rest after he has left it.
func (w *World) restSwing() {
	if t := w.swung; t != nil && w.hero.pin == nil {
		if t.Data -= 2; t.Data <= 0 {
			t.Data, w.swung = 0, nil
		}
	}
}
