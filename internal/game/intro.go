package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// overTheSea: the parcel comes along the coast, seen from the side. Somebody in it has a look. Any key ends this sooner.
func (w *World) overTheSea(s *S) {
	p, h := w.here, w.hero
	y := p.Spot.Line + p.Spot.Deep - 3
	x := p.W << 8
	box, ball := w.bring("z_parcel", p, p.W, y, 50), w.bring("z_balloon", p, p.W, y, 58)
	shut, peek := box.S, px.Get("z_parcel_peek")
	gull := w.bring("z_parcel", p, 0, y-1, 74) // a gull has a look, too
	gull.Alpha, gull.Then = 256, func(v *View) {
		b := Critter{kind: "gull", t: w.T}
		b.draw(w, v, gull.X, gull.Y, gull.Z)
	}
	defer func() { w.dismiss(box, ball, gull) }()
	w.camTo = &[2]int{p.W - 80, 0}
	for t := range 560 {
		if in := w.g.In; t > 40 && (in.Hit != 0 || in.MHit != 0) {
			break
		}
		x -= 118 + px.Sin(t*2)*30>>14
		box.X, box.Z = x>>8, 48+px.Sin(t*3)*5>>14
		ball.X, ball.Z = box.X+px.Sin(t*3+40)*2>>14, box.Z+8
		w.camTo[0] = min(p.W-80, box.X+px.Sin(t)*6>>14)
		gull.X = box.X - 110 + (t-120)*3/2
		box.S = shut
		if t > 150 && t < 400 {
			box.S = peek
			switch at := gull.X - box.X; {
			case t%90 < 6:
				box.Still = 4
			case t < 170 || at > 80:
				box.Still = 1
			case at < -6:
				box.Still = 2
			case at > 6:
				box.Still = 3
			default:
				box.Still = 1
			}
			if t == 151 || t == 399 {
				w.g.Sound("rustle")
			}
		}
		h.X = box.X<<8 + 128 // the sounds of the sea are heard from there
		s.Wait(1)
	}
}

// intro: how he comes to the valley. A parcel hangs on a balloon, and in the parcel sits somebody.
func (w *World) intro() {
	h := w.hero
	x, y := h.Px()
	x, y = w.land.Near(x+16, y+16, 16)
	h.Unseen = true
	w.hideHud = 60 * 60
	w.cue = "voyage"
	q := w.places["seaside"].Spots["in"]
	w.goTo("seaside", q[0], q[1], Front)
	w.camTo = &[2]int{w.here.W - 80, 0}
	w.run(&h.Actor, false, func(s *S) {
		defer func() { h.Unseen, w.hideHud, w.cue = false, 0, "" }()
		w.overTheSea(s)
		w.camTo = nil
		w.g.Tilt(true, func() {
			w.goTo("land", x, y, Front)
			w.camTo = &[2]int{x, y - 26}
			w.camX, w.camY = x, y-26
		})
		w.unpacks(s, x, y)
	})
}

// unpacks: the parcel comes down before his house, he climbs out of it and looks about.
func (w *World) unpacks(s *S, x, y int) {
	w.lands(s, x, y)
	s.Say("hero", T("Hello! I am @. The parcel says: fragile, this side up, feed regularly.", "你好！我是@。包裹上写着：易碎，此面朝上，定时喂食。"))
	s.Say("hero", T("Is that my house? It even has a door.", "那是我的家吗？居然还有门。"))
	s.Hush()
	w.camTo = nil
	s.FaceTo(w.land.Spots["door:home"][0], w.land.Spots["door:home"][1])
	s.Do("happy")
}

// lands: the parcel comes down, and he climbs out of it.
func (w *World) lands(s *S, x, y int) {
	h := w.hero
	box := w.bring("z_parcel", w.land, x, y, 170)
	ball := w.bring("z_balloon", w.land, x, y, 178)
	defer w.dismiss(box)
	w.camTo = &[2]int{x, y - 26}
	s.settle()
	s.Wait(20)
	for i := 0; box.Z > 0; i++ {
		box.Z--
		box.X = x + px.Sin(i*3)*min(10, box.Z/4)>>14
		ball.X, ball.Z = box.X+px.Sin(i*3+20)*2>>14, box.Z+8
		s.Wait(2)
	}
	box.X = x
	w.g.Sound("land")
	for i := range 8 {
		w.spit(fSmoke, x+(i*2-7)*2, y+1, 1, (i*2-7)*22, 0, 20, 0, 34, px.Sand[4], px.Sand[2])
	}
	w.show(func(s *S) { // the balloon has done its work
		defer w.dismiss(ball)
		for i := range 260 {
			ball.Z++
			ball.X = x + i*i/900 + px.Sin(i*4)*3>>14
			s.Wait(1)
		}
	})
	s.Wait(70)
	for i := range 3 {
		w.g.Sound("rustle")
		for k := range 10 + i*8 {
			box.X = x + k&1*2 - 1
			box.Z = k & 2 >> 1 * (i + 1)
			s.Wait(2)
		}
		box.X, box.Z = x, 0
		s.Wait(50 - i*10)
	}
	w.g.Sound("pop")
	w.dismiss(box)
	h.Unseen = false
	for range 4 {
		w.fly(&h.Actor, "confetti")
	}
	h.Dir = Front
	s.Do("jump")
	s.Do("lookl")
	s.Do("lookr")
	h.sign, h.signT = "bang", 50
	s.Do("wave")
}
