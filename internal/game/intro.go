package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// intro: how he comes to the valley. A parcel hangs on a balloon, and in the parcel sits somebody.
func (w *World) intro() {
	h := w.hero
	x, y := h.Px()
	x, y = w.land.Near(x+16, y+16, 16)
	h.put(w.land, x, y)
	h.Unseen = true
	box := w.bring("z_parcel", w.land, x, y, 170)
	ball := w.bring("z_balloon", w.land, x, y, 178)
	w.hideHud = 60 * 60
	w.cue = "voyage"
	w.camTo = &[2]int{x, y - 26}
	w.run(&h.Actor, false, func(s *S) {
		pop := func() {
			h.Unseen = false
			w.dismiss(box)
		}
		defer pop()
		defer func() { w.hideHud, w.cue = 0, "" }()
		w.camTo = &[2]int{x, y - 26}
		s.Wait(50)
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
		pop()
		for range 4 {
			w.fly(&h.Actor, "confetti")
		}
		h.Dir = Front
		s.Do("jump")
		s.Do("lookl")
		s.Do("lookr")
		h.sign, h.signT = "bang", 50
		s.Do("wave")
		s.Say("hero", T("Hello! I am @. The parcel says: fragile, this side up, feed regularly.", "你好！我是@。包裹上写着：易碎，此面朝上，定时喂食。"))
		s.Say("hero", T("Is that my house? It even has a door.", "那是我的家吗？居然还有门。"))
		s.Hush()
		w.camTo = nil
		s.FaceTo(w.land.Spots["door:home"][0], w.land.Spots["door:home"][1])
		s.Do("happy")
	})
}
