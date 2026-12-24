package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// How he goes: the legs follow the way he has really gone, so feet and ground fit together at every speed, whatever his hands are
// doing meanwhile: carrying a pot, holding an umbrella, waving a flag.

const (
	tread = 26 << 8 // all four legs were in the air once when he has walked so far, 1/256 of a pixel
	leap  = 42 << 8 // or run
	rungs = 20 << 8 // or climbed
)

// glides are actions in which he moves without his legs.
var glides = map[string]bool{"swim": true, "skate": true, "float": true, "fly": true, "paddle": true}

// tramp counts the way and makes the sound of the steps; it gives the time in the round of the legs, 0..255.
func (a *Actor) tramp(w *World, long int, quiet bool) int {
	was := a.phase
	a.phase += a.moved << 16 / long
	if was>>15 != a.phase>>15 && !quiet {
		w.noise(a, "step")
	}
	a.phase &= 65535
	return a.phase >> 8
}

// rounded gives n times the sine of t, to the nearest whole number.
func rounded(t, n int) int { return (px.Sin(t)*n + 8192) >> 14 }

// stride: two legs carry him while the two others swing forward, the body rises over every step, the claws go up and down in turn.
func (a *Actor) stride(w *World, p *Pose, clip string) {
	long, lift, reach := tread, 2, 1
	if a.moved > 460 {
		long, lift, reach = leap, 3, 2
	}
	t := a.tramp(w, long, clip == "tiptoe" || clip == "sneak")
	side := a.Dir == Right || a.Dir == Left
	for i := range p.L {
		q := (t + i&1*128) & 255
		l := Leg{}
		if q < 128 {
			l = Leg{-reach + (2*reach*q+64)/128, rounded(q, lift)}
		} else {
			l.X = reach - (2*reach*(q-128)+64)/128
		}
		if !side {
			l.X = 0
		}
		p.L[i] = l
	}
	if abs(px.Sin(t)) > 10000 {
		p.BY--
		if reach == 2 {
			p.Y--
		}
	}
	switch {
	case a.Dir == Right || side && a.mirrored(p):
		p.BX += reach
	case a.Dir == Left:
		p.BX -= reach
	default: // towards us or away he waddles
		p.BX += rounded(t, 1)
	}
	if p.RH == (Arm{}) && p.LH == (Arm{}) {
		p.RH.Y = rounded(t, lift)
		p.LH.Y = -p.RH.Y
	}
}

// climb: hand over hand up a ladder; he holds on where he stops.
func (a *Actor) climb(w *World, p *Pose) {
	t := a.phase >> 8
	if a.moved > 0 {
		t = a.tramp(w, rungs, false)
	}
	s := rounded(t, 3)
	p.Back = true
	p.RH, p.LH = Arm{X: -3, Y: -6 + s}, Arm{X: -3, Y: -6 - s}
	for i := range p.L {
		k := rounded(t, 1)
		if i < 2 {
			k = -k
		}
		p.L[i] = Leg{0, 1 + k}
	}
	p.BX += rounded(t, 1)
}

// ladderAt gives the ladder on which somebody at a point climbs.
func (p *Place) ladderAt(x, y int) *[3]int {
	if p == nil || p.House == nil {
		return nil
	}
	for i := range p.House.Ladders {
		if l := &p.House.Ladders[i]; abs(x-l[0]) < 12 && y > l[1]+floorDeep-3 && y < l[2]+4 {
			return l
		}
	}
	return nil
}

// ---- ways out and up

// wayOut is where one leaves a place that is seen from the side: its left end. near: so close one can see it.
func (p *Place) wayOut() (x, y, near int, ok bool) {
	switch {
	case p.House != nil && p.House.Exit > 0:
		return 44, p.Spots["in"][1], 26, true
	case p.Spot != nil:
		return 8, p.Spots["in"][1], 14, true
	}
	return
}

// Depart goes out of a house or away from a sight.
func (s *S) Depart() {
	if x, y, _, ok := s.W.here.wayOut(); ok {
		s.Walk(x, y)
		s.A.Dir = Left
		s.W.goOut()
		s.Wait(2)
	}
}

// Climb goes to the other end of a ladder.
func (s *S) Climb(l *[3]int, up bool) {
	a, b := l[2]+8, l[1]+8
	if !up {
		a, b = b, a
	}
	if s.Walk(l[0], a) {
		s.Walk(l[0], b)
	}
}
