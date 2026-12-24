package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// ---- rockets

// rocket climbs, trailing sparks, and bursts into a picture.
type rocket struct {
	x, y, z int // 1/256 of a pixel
	vz      int
	wide    int // of the picture in the sky, 256: a star may fly 46 pixels
	shape   string
	seed    int
}

// rocket sends one up. shape: "" a ball, or ring, heart, star, crab, willow, palm, smile, or "text:…" for letters.
func (w *World) rocket(x, y int, shape string) {
	r := w.rnd
	vz, wide := r.In(340, 372), 250 // seen from above it must not leave the picture
	if w.here.Side() != nil {
		vz, wide = r.In(370, 430), 132
		if w.afar {
			vz, wide = r.In(470, 540), 230
		}
	}
	w.rockets = append(w.rockets, rocket{x << 8, y << 8, 8 << 8, vz, wide, shape, r.N(1 << 20)})
	w.g.Sound("rocket")
}

func (w *World) tickRockets() {
	n := 0
	for _, q := range w.rockets {
		q.vz -= 6
		q.z += q.vz
		q.x += px.Sin(w.T*9+q.seed) * 40 >> 14
		x, y, z := q.x>>8, q.y>>8, q.z>>8
		if w.T%2 == 0 {
			w.spit(fEmber, x, y, z-3, w.rnd.In(-20, 20), 0, w.rnd.In(-90, -20), 0, w.rnd.In(18, 34), px.Glow[1], 0)
		}
		if q.vz < 60 {
			w.burst(x, y, z, q.wide, q.shape, q.seed)
			continue
		}
		w.rockets[n] = q
		n++
	}
	w.rockets = w.rockets[:n]
}

// The pictures that are written into the sky, a star for every letter that is not a dot.
var skyPics = map[string][]string{
	"heart": {".xx.xx.", "x..x..x", "x.....x", "x.....x", ".x...x.", "..x.x..", "...x..."},
	"star":  {"....x....", "...x.x...", "xxx...xxx", ".x.....x.", "..x...x..", ".x..x..x.", ".xx...xx."},
	"crab":  {"..xxxxxxxx..", "..x..xx..x..", "xxx.xxxx.xxx", "x..........x", "..xxxxxxxx..", "..x.x..x.x.."},
	"smile": {"..xxxxx..", ".x.....x.", "x..x.x..x", "x.......x", "x.x...x.x", "x..xxx..x", ".x.....x.", "..xxxxx.."},
	"fish":  {"...xxxx....x", ".xx....xx.xx", "x.o......x.x", ".xx....xx.xx", "...xxxx....x"},
	"moon":  {"...xxx.", ".xx..x.", "x..x...", "x.x....", "x..x...", ".xx..x.", "...xxx."},
	"tree":  {"...x...", "..x.x..", ".x...x.", "..x.x..", ".x...x.", "x.....x", "xxxxxxx", "...x..."},
	"egg":   {"..xxx..", ".x...x.", "x.x.x.x", "xx.x.xx", "x.....x", ".x...x.", "..xxx.."},
}

// burst: every star flies until the air stops it, so a picture appears for a moment and falls apart.
func (w *World) burst(x, y, z, wide int, shape string, seed int) {
	pairs := [][2]uint8{{px.Glow[2], px.Glow[0]}, {px.Glow[5], px.Glow[6]}, {px.Glow[8], px.Glow[7]}, {px.Glow[4], px.Glow[5]}, {px.Glow[1], px.Glow[8]}, {px.Glow[9], px.Glow[2]}, {px.Glow[7], px.Glow[5]}}
	col := pairs[seed%len(pairs)]
	r := w.rnd
	w.soundAt("burst", x, y)
	w.fire(x, y, 230, px.Pal[col[0]]&0xFFFFFF, 150, 26)
	fly := 13 * wide >> 8
	star := func(dx, dy, life int, c, d uint8) { // so many pixels from the middle in the end
		w.spit(fFlare, x, y, z, dx*13*wide>>8+r.In(-3, 3), 0, dy*13*wide>>8+r.In(-3, 3), 0, life+r.N(16), c, d)
	}
	pic := skyPics[shape]
	switch {
	case len(shape) > 5 && shape[:5] == "text:":
		s := shape[5:]
		n := px.Text12.Width(s)
		k := 3 - b2i(n > 50) - b2i(n > 90)
		c := px.NewCanvas(n+2, 14)
		px.Text12.Text(c, 1, 1, s, px.Grey[7], -1)
		for j := range c.H {
			for i := range c.W {
				if c.P[j*c.W+i]&0xFFFFFF != 0 {
					w.spit(fLetter, x, y, z, (i-c.W/2)*k*13*wide>>8, 0, ((c.H/2-j)*k+4)*13*wide>>8, 0, 120+r.N(16), col[0], col[1])
				}
			}
		}
		return
	case pic != nil:
		for j, l := range pic {
			for i, ch := range l {
				if ch != '.' {
					star((i-len(l)/2)*6, (len(pic)/2-j)*6, 84, col[0], col[1])
				}
			}
		}
		return
	case shape == "ring":
		for a := 0; a < 256; a += 8 {
			star(px.Cos(a)*44>>14, px.Sin(a)*17>>14, 70, col[0], col[1])
		}
		for range 14 {
			a := r.N(256)
			star(px.Cos(a)*16>>14, px.Sin(a)*16>>14, 60, px.Glow[9], col[0])
		}
		return
	case shape == "willow":
		for a := 0; a < 256; a += 6 {
			k := r.In(18, 46)
			w.spit(fFlare, x, y, z, px.Cos(a)*k*fly>>14, 0, px.Sin(a)*k*fly>>14+90*wide>>8, 0, r.In(110, 150), px.Glow[2], px.Glow[1])
		}
		return
	case shape == "palm":
		for i := range 9 {
			a := i*256/9 + 8
			for k := 14; k < 56; k += 5 {
				star(px.Cos(a)*k>>14, px.Sin(a)*k>>14+(56-k)/5, 80, col[0], col[1])
			}
		}
		return
	}
	for ring, k := range [3]int{46, 32, 17} { // a ball: three shells
		for a := ring * 3; a < 256; a += [3]int{7, 10, 18}[ring] {
			c := col[0]
			if ring == 1 {
				c = col[1]
			}
			star(px.Cos(a)*k>>14, px.Sin(a)*k>>14, 66, c, col[1])
		}
	}
}

// show of rockets: n of them round a place, every so many ticks.
func (s *S) rockets(x, y, n, every int, shapes ...string) {
	w := s.W
	for i := range n {
		sh := ""
		if len(shapes) > 0 {
			sh = shapes[i%len(shapes)]
		}
		w.rocket(x+w.rnd.In(-90, 90), y+w.rnd.In(-10, 10), sh)
		s.Wait(every + w.rnd.N(every/3+1))
	}
}

// ---- lanterns that rise or float

// skyLantern lets a paper lantern go up into the sky.
func (w *World) skyLantern(x, y int) {
	q := w.bring("y_lantern_paper", w.here, x, y, 16)
	q.Lit = 250
	seed := w.rnd.N(256)
	q.Then = func(v *View) {
		v.Light(Glow{X: q.X, Y: q.Y, R: 54, Col: px.RGB(255, 176, 90), A: 150 * (256 - q.Alpha) >> 8, H: q.Z}, false, nil)
	}
	w.show(func(s *S) {
		defer w.dismiss(q)
		for i := range 1500 {
			if q.Z += b2i(i%3 == 0); i > 1240 {
				q.Alpha = min(250, i-1240)
			}
			q.X = x + i*w.air.Wind*w.air.Way/3000 + px.Sin(i+seed)*5>>14
			s.Wait(1)
		}
	})
}

// waterLantern sets one on the water; it drifts away.
func (w *World) waterLantern(x, y, vx int) {
	q := w.bring("y_lantern_float", w.here, x, y, 0)
	q.Lit = 250
	seed := w.rnd.N(256)
	q.Then = func(v *View) {
		v.Light(Glow{X: q.X, Y: q.Y, R: 42, Col: px.RGB(255, 160, 100), A: 150 * (256 - q.Alpha) >> 8, H: 7}, false, nil)
	}
	w.show(func(s *S) {
		defer w.dismiss(q)
		for i := range 1400 {
			q.X = x + i*vx/256
			q.Y = y + px.Sin(i/2+seed)*3>>14
			q.Z = px.Sin(i*3+seed)*2>>14 + 1
			if i > 1200 {
				q.Alpha = min(250, i-1200)
			}
			s.Wait(1)
		}
	})
}
