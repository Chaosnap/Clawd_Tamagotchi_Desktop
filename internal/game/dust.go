package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// ---- small things that fly

// speck is a small thing that flies about for a while. It is drawn on the lit picture, twice as fine as everything else, takes the
// light of the place where it is, or gives light itself.
type speck struct {
	x, y, z, vx, vy, vz, g int // 1/256 of a pixel; x and y on the ground, z above it
	life, t                int
	kind                   uint8
	col, col2              uint8
	seed                   uint8
}

// Kinds of specks.
const (
	fDot uint8 = iota
	fBig
	fHeart
	fNote
	fZ
	fStar
	fRing
	fDrop
	fSmoke
	fLeaf
	fPaper
	fSpark
	fEmber // glows from yellow to dark red and dies
	fSteam
	fPetal
	fFlare // a star of a firework, with a tail
	fWave  // a ring on water or a wet stone
	fMagic
	fMist
	fLetter // a star of a word: it shines less, or nobody could read it
	fKinds
)

// matter tells how a kind moves.
type matter struct {
	drag  int // how much of its speed is left after a tick, of 256
	wind  int // how much of the wind takes it along, of 256
	turn  int // how much it staggers
	lands int // on the ground: 0 it is gone, 1 it lies a while, 2 it splashes, 3 it goes on
}

var matters = [fKinds]matter{
	fDot: {256, 10, 0, 1}, fBig: {256, 10, 0, 1}, fHeart: {250, 20, 6, 3}, fNote: {250, 30, 8, 3}, fZ: {250, 10, 6, 3}, fStar: {246, 10, 0, 0}, fRing: {250, 50, 5, 0}, fDrop: {256, 6, 0, 2}, fSmoke: {244, 190, 8, 3},
	fLeaf: {248, 230, 14, 1}, fPaper: {246, 90, 12, 1}, fSpark: {248, 20, 0, 0}, fEmber: {246, 120, 14, 0}, fSteam: {244, 130, 8, 3}, fPetal: {246, 220, 12, 1}, fFlare: {243, 20, 0, 3}, fLetter: {243, 20, 0, 3}, fWave: {256, 0, 0, 3}, fMagic: {240, 0, 10, 3}, fMist: {250, 160, 6, 3},
}

const mostSpecks = 900

func (w *World) spit(kind uint8, x, y, z, vx, vy, vz, g, life int, col, col2 uint8) {
	if len(w.dust) < mostSpecks && !w.g.Blind {
		w.specks++
		w.dust = append(w.dust, speck{x << 8, y << 8, z << 8, vx, vy, vz, g, max(life, 1), 0, kind, col, col2, uint8(w.specks * 57)})
	}
}

// fly lets something fly from somebody.
func (w *World) fly(a *Actor, name string) {
	if w.theatre != nil {
		w.theatre.fly(a, name)
		return
	}
	if a.Place != w.here {
		return
	}
	x, y := a.Px()
	dx := 1
	if a.Dir == Left {
		dx = -1
	}
	r := w.rnd
	switch name {
	case "zz":
		w.spit(fZ, x+dx*8, y, 16, dx*40, 0, 70, 0, 100, px.Grey[7], 0)
	case "dust", "puff":
		for i := range 6 {
			w.spit(fSmoke, x+(i*2-5)*2, y+1, 1, (i*2-5)*24+r.In(-10, 10), 0, 16+r.N(26), 0, 26+r.N(14), px.Sand[4], px.Sand[2])
		}
	case "dirt":
		for range 8 {
			w.spit(fDot, x+dx*14, y, 2, dx*r.In(-30, 130), r.In(-20, 20), r.In(110, 280), 14, 60, px.Earth[r.In(2, 4)], 0)
		}
		w.spit(fSmoke, x+dx*14, y, 2, dx*20, 0, 24, 0, 30, px.Earth[4], 0)
	case "water":
		for range 6 {
			w.spit(fDrop, x+dx*(20+r.N(6)), y, 9, dx*r.In(20, 100), r.In(-20, 40), r.In(-20, 60), 12, 60, px.Water[5], px.Water[5])
		}
	case "drops":
		for range 7 {
			w.spit(fDrop, x+r.In(-8, 8), y, r.In(6, 14), r.In(-100, 100), r.In(-20, 20), r.In(30, 150), 12, 60, px.Water[5], 0)
		}
	case "stars", "spark", "magic", "bubble":
		k, c, n := fStar, px.Glow[3], 5
		if name == "spark" {
			k, c, n = fSpark, px.Glow[2], 9
		} else if name == "magic" {
			k, c, n = fMagic, px.Glow[8], 10
		} else if name == "bubble" {
			k, c = fRing, px.Water[5]
		}
		for range n {
			w.spit(k, x+r.In(-12, 12), y, r.In(4, 22), r.In(-60, 60), 0, r.In(10, 100), 0, r.In(34, 60), c, 0)
		}
	case "heart":
		w.spit(fHeart, x+r.In(-8, 8), y, 18, r.In(-20, 20), 0, 60, 0, 60, px.Pink[2], 0)
	case "note":
		w.spit(fNote, x+r.In(-10, 10), y, 17, r.In(-30, 30), 0, 60, 0, 60, One(r, []uint8{px.Glow[3], px.Glow[6], px.Glow[9]}), 0)
	case "confetti", "chips", "seed", "crumb", "leaf", "pancake":
		cols := []uint8{px.Red[3], px.Gold[4], px.Mint[2], px.Blue[5], px.Pink[3]}
		k, n := fPaper, 6
		switch name {
		case "chips":
			cols, k = []uint8{px.Wood[5], px.Wood[6]}, fDot
		case "seed", "crumb":
			cols, k = []uint8{px.Gold[4], px.Wood[4]}, fDot
		case "leaf":
			cols, k = []uint8{px.Leaf[4], px.Leaf[3]}, fLeaf
		case "pancake":
			cols = []uint8{px.Gold[3], px.Wood[5]}
		case "confetti":
			n = 40
		}
		for range n {
			w.spit(k, x+dx*r.In(-6, 12), y, r.In(6, 18), r.In(-120, 120), r.In(-24, 24), r.In(60, 240), 8, 110, One(r, cols), 0)
		}
	case "steam":
		w.spit(fSteam, x+dx*6, y, 14, r.In(-10, 10), 0, r.In(30, 50), 0, 60, px.Grey[7], 0)
	case "ghost":
		w.spit(fSteam, x, y, 18, r.In(-10, 10), 0, 50, 0, 60, px.Glow[7], 0)
	case "bulb", "flash":
		w.fire(x, y, 70, px.Pal[px.Glow[4]], 200, 20)
	case "ice":
		for range 9 {
			w.spit(fMagic, x+r.In(-9, 9), y, r.In(2, 18), r.In(-40, 40), 0, r.In(20, 80), 6, 44, px.Glow[6], 0)
		}
	}
}

// tickDust moves everything that flies.
func (w *World) tickDust() {
	n := 0
	inside, moon := w.here.Inside(), w.moon()
	w.tickRockets()
	for _, s := range w.dust {
		s.t++
		m := &matters[s.kind]
		if !moon || s.t&3 == 0 {
			s.vz -= s.g
		}
		wind := 0
		if !inside && m.wind > 0 {
			wind = w.air.gust(s.x>>8, s.y>>8, w.T) * m.wind >> 8
		}
		if s.z > 0 || s.g == 0 {
			s.vx = wind + (s.vx-wind)*m.drag>>8
			s.vy = s.vy * m.drag >> 8
			if s.kind == fFlare || s.kind == fLetter {
				s.vz = s.vz*m.drag>>8 - 1
			} else if s.g == 0 {
				s.vz = s.vz * (m.drag + 512) / 768
			}
			if m.turn > 0 {
				s.vx += px.Sin(s.t*3+int(s.seed)) * m.turn >> 14
			}
		}
		s.x, s.y, s.z = s.x+s.vx, s.y+s.vy, s.z+s.vz
		switch s.kind {
		case fLeaf, fPaper, fPetal:
			s.vz = max(s.vz, -52-int(s.seed)&15)
		}
		if s.z < 0 && s.g > 0 {
			switch m.lands {
			case 1:
				if s.vz != 0 {
					s.z, s.vx, s.vy, s.vz, s.g = 0, 0, 0, 0, 0
					s.life = s.t + 50 + int(s.seed)&63
				}
			case 2:
				if s.seed&1 == 0 {
					w.dust[n] = speck{s.x, s.y, 0, 0, 0, 0, 0, 14, 0, fWave, s.col, 0, s.seed}
					n++
				}
				continue
			case 0:
				continue
			}
		}
		if s.t < s.life {
			w.dust[n] = s
			n++
		}
	}
	w.dust = w.dust[:n]
}

var small = map[uint8][]string{
	fHeart: {".x.x.", "xxxxx", "xxxxx", ".xxx.", "..x.."}, fNote: {"..xx", "..x.", "..x.", "xxx.", "xx.."}, fZ: {"xxxx", "..x.", ".x..", "xxxx"}, fStar: {"..x..", ".xxx.", "xxxxx", ".xxx.", "..x.."},
	fRing: {".xx.", "x..x", "x..x", ".xx."},
}

// FX and FY turn a point of the place (1/256 of a pixel) into a pixel of the lit picture, which is twice as fine.
func (v *View) FX(x int) int { return (x>>4 - v.X) * v.Zoom >> 7 }

// FY is like FX.
func (v *View) FY(y int) int { return (y>>4 - v.Y) * v.Zoom >> 7 }

var emberCols = [6]uint32{px.RGB(255, 246, 200), px.RGB(255, 214, 110), px.RGB(255, 160, 60), px.RGB(240, 96, 40), px.RGB(180, 50, 34), px.RGB(96, 30, 34)}

func (w *World) drawDust(v *View) {
	z, st := v.Zoom>>3, v.S // z: a pixel of the pictures in pixels of the lit one
	for i := range w.dust {
		s := &w.dust[i]
		x, y := v.FX(s.x), v.FY(s.y-s.z)
		if x < -40 || y < -40 || x > W+40 || y > H+40 {
			continue
		}
		base := v.SY(s.y>>8) + 1
		left := s.life - s.t
		fade := min(256, left*256/max(1, s.life/3))
		col := px.Pal[s.col] & 0xFFFFFF
		lit := func(c uint32) uint32 { return st.In(x>>1, y>>1, c) }
		switch s.kind {
		case fDot:
			st.Drop(x, y-z, z, z, lit(col), min(fade*2, 256), base)
		case fBig:
			st.Drop(x-z/2, y-2*z, 2*z, 2*z, lit(col), min(fade*2, 256), base)
		case fDrop:
			c := px.Mix(lit(col), px.RGB(255, 255, 255), 60)
			n := clamp(abs(s.vz)/70, 1, 4)
			for k := range n {
				st.Drop(x-s.vx*k/400, y-z+s.vz*k/300, max(1, z/2), max(1, z/2)+1, c, 220-k*40, base)
			}
		case fLeaf, fPaper, fPetal:
			c := px.Pal[s.col] & 0xFFFFFF
			ph := (s.t/5 + int(s.seed)) & 3
			if s.z == 0 {
				ph = int(s.seed) & 1
			}
			if ph == 2 {
				c = px.Pal[px.Lighter[s.col]] & 0xFFFFFF
			} else if ph == 3 {
				c = px.Pal[px.Darker[s.col]] & 0xFFFFFF
			}
			n := z // they tumble: wide, narrow, wide, a line
			if s.kind == fPetal {
				n = max(1, z*3/4)
			}
			wd, hh := [4]int{2 * n, n + n/2, 2 * n, max(1, n/2)}[ph], [4]int{n, n + n/2, n, 2 * n}[ph]
			st.Drop(x-wd/2, y-hh, wd, hh, lit(c), fade, base)
		case fSpark:
			for k := range 3 {
				st.Spark(x-s.vx*k/300, y+s.vz*k/300, max(1, z/2), max(1, z/2), col, max(0, fade-k*70), 90-k*30, base)
			}
		case fEmber:
			k := min(s.t*6/s.life, 5)
			a := fade
			if hash(s.t/3, int(s.seed), 404)&3 == 0 {
				a = a * 5 / 8
			}
			n := max(1, z/2)
			if k > 2 {
				n = max(1, z/3)
			}
			st.Spark(x, y, n, n, emberCols[k], a, 150-k*26, base)
		case fLetter:
			c := col
			if s.t > s.life*2/3 {
				c = px.Mix(col, px.Pal[s.col2]&0xFFFFFF, min(256, (s.t-s.life*2/3)*768/max(1, s.life)))
			}
			if left < s.life/4 && hash(s.t/2, int(s.seed), 405)&1 == 0 {
				continue
			}
			st.Spark(x-z/2, y-z/2, z, z, c, fade, 46, 9999)
		case fFlare:
			c := col
			if s.col2 != 0 && s.t > s.life/2 {
				c = px.Mix(col, px.Pal[s.col2]&0xFFFFFF, min(256, (s.t-s.life/2)*512/max(1, s.life/2)))
			}
			if left < s.life/4 && hash(s.t/2, int(s.seed), 405)&1 == 0 {
				continue
			}
			st.Spark(x-z/2, y-z/2, z, z, c, fade, 190, 9999)
			for k := 1; k < 6; k++ { // the tail
				n := max(1, z-k*z/5)
				st.Spark(x-s.vx*k*z/420, y+s.vz*k*z/420, n, n, c, max(0, fade-k*44), max(0, 150-k*30), 9999)
			}
		case fSmoke, fSteam, fMist:
			r := z*3 + s.t*z*6/s.life
			a := 110
			if s.kind == fSteam {
				r, a = z*2+s.t*z*5/s.life, 96
			} else if s.kind == fMist {
				r, a = z*4+s.t*z*7/s.life, 60
			}
			a = a * min(256, s.t*30) >> 8 * min(256, left*300/s.life) >> 8
			st.Puff(x, y-z, r, lit(col), a, base, false)
			if s.kind == fSmoke { // a heap of three balls, the upper one is lighter
				k := int(s.seed)&7 - 3
				st.Puff(x-r/2, y-z+r/4+k/2, r*2/3, lit(col), a*3/4, base, false)
				st.Puff(x+r/3, y-z-r/3-k/2, r*3/4, lit(px.Mix(col, px.RGB(255, 255, 255), 80)), a*3/4, base, false)
			}
		case fWave:
			r := z + s.t*z*5/s.life
			c := px.Mix(lit(col), px.RGB(255, 255, 255), 50)
			for a := 0; a < 256; a += max(4, 200/r) {
				st.Drop(x+px.Cos(a)*r>>14, y+px.Sin(a)*r>>15, 1, 1, c, fade*5>>3, base)
			}
		case fMagic:
			n := 1 + abs(px.Sin(s.t*7+int(s.seed)))*z*2>>14
			st.Spark(x, y, max(1, z/2), max(1, z/2), px.Mix(col, px.RGB(255, 255, 255), 150), fade, 200, base)
			for k := 1; k <= n; k++ {
				a := fade * (n + 1 - k) / (n + 1)
				st.Spark(x-k, y, 1, 1, col, a, 60, base)
				st.Spark(x+k, y, 1, 1, col, a, 60, base)
				st.Spark(x, y-k, 1, 1, col, a, 60, base)
				st.Spark(x, y+k, 1, 1, col, a, 60, base)
			}
		default:
			art := small[s.kind]
			a := min(fade, s.t*50)
			if s.kind == fStar && (s.t < 8 || left < 10) {
				st.Spark(x, y, z, z, col, 256, 100, base)
				continue
			}
			for j, r := range art {
				for i, ch := range r {
					if ch != 'x' {
						continue
					}
					if s.kind == fStar {
						st.Spark(x+(i-2)*z, y+(j-2)*z, z, z, col, a, 40, base)
					} else {
						st.Drop(x+(i-2)*z, y+(j-2)*z, z, z, col, a, base)
					}
				}
			}
		}
	}
}
