package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// What happens to the picture at a door. Most houses have the circle that closes round him. Some have something of their own, so that one
// looks forward to going there: paper doors at the teahouse, a page that turns at the library, stairs in the lighthouse, a television that
// is switched off, a roller shutter, a curtain of cloth. And some are entered like the sights: the camera comes down from above until the
// front of the house is seen from the side. The great ones are shown once a day, after that it goes quickly.

const (
	curtainSquares = iota
	curtainCircle
	curtainWave
	curtainPaper
	curtainScreen
	curtainShutter
	curtainCloth
)

const (
	turnTilt = iota // from above to the side
	turnPage        // a page of a book
	turnLift        // up the stairs of a tower
)

// passages: the houses with a curtain of their own.
var passages = map[string]int{"teahouse": curtainPaper, "arcade": curtainScreen, "workshop": curtainShutter, "tailor": curtainCloth}

// turns: the houses towards which the camera moves.
var turns = map[string]int{"home": turnTilt, "greenhouse": turnTilt, "barn": turnTilt, "moss": turnTilt, "library": turnPage, "lighthouse": turnLift}

// through changes the place between the land and a house in the way of that house.
func (w *World) through(house string, out bool, do func()) {
	g := w.g
	if k, ok := turns[house]; ok && w.day("turn:"+house) <= 2 { // in and out, once a day
		g.Turn(k, out, do)
		g.Sound(map[int]string{turnTilt: "door", turnPage: "page", turnLift: "step"}[k])
		return
	}
	k, ok := passages[house]
	if !ok {
		k = curtainCircle
	}
	g.Wipe(k, do)
	g.Sound([]string{"door", "door", "splash", "reel", "tick", "scrape", "cloth"}[k])
}

const wipeN = 16 // ticks until a curtain is closed

// drawCurtain draws one of the special ones; k: 0 open .. wipeN closed.
func (g *Game) drawCurtain(w *wipe, k int) {
	c, t := g.C, w.t
	e := k * 256 / wipeN
	e = e * e * (768 - 2*e) >> 16
	switch w.kind {
	case curtainPaper: // two doors of paper, and his shadow on them
		wd := (W / 2 * e >> 8) &^ 1
		for side := range 2 {
			x0 := wd - W/2
			if side == 1 {
				x0 = W - wd
			}
			c.Glaze(clamp(x0+[2]int{W / 2, -8}[side], 0, W-8), 0, 8, H, px.RGB(20, 12, 30), 70)
			c.Rect(x0, 0, W/2, H, px.Wood[3])
			for i := range 4 {
				for j := range 5 {
					x, y := x0+8+i*78, 8+j*70
					c.Rect(x, y, 70, 62, px.Wood[8])
					c.Rect(x, y+54, 70, 8, px.Wood[7])
					c.Glaze(x, y, 70, 62, px.RGB(255, 196, 120), 40+j*8)
				}
			}
			c.Rect(x0+[2]int{W/2 - 4, 0}[side], 0, 4, H, px.Wood[2])
			c.Rect(x0+[2]int{W/2 - 18, 12}[side], H/2-16, 6, 32, px.Wood[1]) // the handle
		}
		if q := g.W; e > 250 && q != nil && q.hero != nil && q.hero.pic != nil {
			p := q.hero.pic
			c.Draw(p, W/2, H-70, px.Opt{W: p.W * 6, H: p.H * 6, Tint: px.RGB(120, 72, 50), TintA: 256, Alpha: 150})
		}
	case curtainScreen: // the picture shrinks to a line, and to a dot
		h, wd := H, W
		if k <= wipeN*3/4 {
			h = max(4, H*(wipeN*3/4-k)/(wipeN*3/4)&^1)
		} else {
			h, wd = 4, max(4, W*(wipeN-k)*4/wipeN&^1)
		}
		y0, x0 := (H-h)/2&^1, (W-wd)/2&^1
		c.Rect(0, 0, W, y0, px.Ink[0])
		c.Rect(0, y0+h, W, H-y0-h, px.Ink[0])
		c.Rect(0, y0, x0, h, px.Ink[0])
		c.Rect(x0+wd, y0, W-x0-wd, h, px.Ink[0])
		if e > 40 {
			c.Glaze(x0, y0, wd, h, px.RGB(210, 255, 236), min(256, e+20))
			for y := y0; y < y0+h; y += 4 {
				c.Glaze(x0, y, wd, 2, px.RGB(20, 60, 70), 60)
			}
		}
		if k == wipeN {
			c.Rect(W/2-3, H/2-3, 6, 6, px.Mint[4])
		}
	case curtainShutter: // slats of steel come down
		h := ((H + 12) * e >> 8) &^ 1
		for y := h - 20; y > -20; y -= 20 {
			c.Rect(0, y, W, 20, px.Grey[3])
			c.Rect(0, y, W, 2, px.Grey[5])
			c.Rect(0, y+2, W, 4, px.Grey[4])
			c.Rect(0, y+16, W, 4, px.Grey[2])
		}
		c.Rect(0, h-6, W, 8, px.Gold[3])
		for x := 0; x < W; x += 32 {
			for i := range 4 {
				c.Rect(x+i*4, h-6+i*2, 16, 2, px.Ink[1])
			}
		}
		c.Glaze(0, h+2, W, 6, px.RGB(20, 12, 30), 90)
	default: // cloth that is drawn from both sides
		wd := W / 2 * e >> 8
		fold := func(x, u int) uint8 { // u: how far from the edge, before it was gathered
			switch v := px.Sin(u*5+x/90) >> 11; {
			case v > 4:
				return px.Pink[3]
			case v > -3:
				return px.Pink[2]
			case v > -7:
				return px.Red[2]
			}
			return px.Red[1]
		}
		for x := 0; x < W; x += 4 {
			in := x
			if x >= W/2 {
				in = W - 4 - x
			}
			sway := px.Sin(t*9+x)*6>>14 + 4
			if in < wd+sway {
				u := (wd + sway - in) * 256 / max(e, 40)
				c.Rect(x, 0, 4, H-6-px.Sin(u*5)*4>>14, fold(x, u))
				if wd+sway-in < 6 {
					c.Rect(x, 0, 4, H-6, px.Gold[3])
				}
			}
		}
		c.Rect(0, 0, W, 14*e>>8&^1, px.Red[1])
		if e > 60 {
			c.Rect(0, 14*e>>8&^1, W, 2, px.Gold[3])
		}
	}
}

// ---- between two pictures

// turnedPage: the old picture is a page that is turned over; back: from the left to the right.
func (g *Game) turnedPage(old, now []uint32, out []uint32, e int, back bool) {
	paper, ink := px.Pal[px.Wood[8]]&0xFFFFFF, px.Pal[px.Wood[6]]&0xFFFFFF
	dark := px.RGB(24, 14, 34)
	fold := W + 60 - (W+200)*e>>8 // where the page is bent
	roll := 26 + 74*e>>8          // how much of its back can be seen
	for y := range H {
		lean := (H - y) * 40 / H // the lower corner goes first
		f := fold + lean
		for x := range W {
			u := x
			if back {
				u = W - 1 - x
			}
			i := y*W + x
			switch d := u - f; {
			case d >= roll: // the next page
				q := now[i]
				if s := d - roll; s < 40 {
					q = px.Mix(q, dark, (40-s)*3)
				}
				out[i] = q
			case d >= 0: // the back of the old one, bent
				k := d * 256 / roll
				q := paper
				if (y/2)%8 < 2 && (x/2*7+y/16*13)%97 > 18 {
					q = ink
				}
				out[i] = px.Mix(q, dark, clamp(150-k, 0, 130)+clamp(k-200, 0, 56))
			default:
				q := old[i]
				if d > -24 {
					q = px.Mix(q, dark, (24+d)*3)
				}
				out[i] = q
			}
		}
	}
}

// lifted: the camera goes up through a tower; back: down again.
func (g *Game) lifted(old, now []uint32, out []uint32, e int, back bool) {
	const wall = 220 // rows of stone between the two pictures
	way := (H + wall) * e >> 8 &^ 1
	for y := range H {
		row := y - way // rows of the old picture; what lies above it is the wall, and then the new one
		src := old
		if back {
			row = y + way
		}
		switch {
		case !back && row < -wall:
			src, row = now, row+wall+H
		case back && row >= H+wall:
			src, row = now, row-wall-H
		case row < 0 || row >= H:
			d := -row - 1
			if back {
				d = row - H
			}
			for x := range W {
				out[y*W+x] = px.Pal[towerWall(x, d)] & 0xFFFFFF
			}
			continue
		}
		copy(out[y*W:(y+1)*W], src[row*W:(row+1)*W])
	}
}

// towerWall is a wall of stone with stairs that go round, and a window.
func towerWall(x, d int) uint8 {
	x, d = x/2, d/2
	if r := d + x/5; r%22 < 3 && d > 8 && d < 104 { // the stairs
		return px.Wood[4+b2i(r%22 == 0)]
	}
	if wx, wy := x-222, d-56; abs(wx) < 13 && abs(wy) < 20 && wx*wx+(wy+7)*(wy+7)*b2i(wy < -7) < 169 {
		if abs(wx) > 10 || wy > 17 || abs(wx) < 1 {
			return px.Wood[2]
		}
		return px.Blue[5]
	}
	row := d / 9
	if d%9 == 0 || (x+row%2*11)%22 == 0 {
		return px.Stone[1]
	}
	return px.Stone[2+b2i(hash((x+row%2*11)/22, row, 97)%4 == 0)]
}
