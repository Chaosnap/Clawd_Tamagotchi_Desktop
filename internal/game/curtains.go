package game

import (
	"math"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What happens to the picture at a door. Nothing is laid over it: the world itself turns into what lies behind the door. On most days one
// simply goes through the door, and the room grows out of the doorway. Some houses have a way of their own, shown once a day: the camera
// comes down from above, a page is turned, one climbs a tower; the whole world was only a game on a machine in the arcade; it becomes a
// drawing from which Bolt builds the workshop; it is a garment with a zip at the tailor's, and a reflection in a cup of tea.

const (
	turnDoor   = iota // through the door, quickly
	turnTilt          // from above to the side
	turnPage          // a page of a book
	turnLift          // up the stairs of a tower
	turnScreen        // out of the screen of an arcade machine
	turnPlan          // a drawing, and what is built from it
	turnZip           // a zip is opened
	turnTea           // rings on a cup of tea
	turnTunnel        // the round door
	turnPull          // the camera steps back until twice as much is in the picture
	turnSweep         // from here on only in the show: another season goes over the land
	turnPush          // the next picture pushes the old one aside
	turnRock          // down through the ground
)

// turns: the houses with a way of their own.
var turns = map[string]int{"home": turnTilt, "greenhouse": turnTilt, "barn": turnTilt, "moss": turnTilt, "library": turnPage, "lighthouse": turnLift, "arcade": turnScreen, "workshop": turnPlan, "tailor": turnZip, "teahouse": turnTea}

// how long each of them takes, and how it sounds.
var passTicks = [...]int{30, 46, 46, 46, 56, 64, 60, 54, 92, 40, 66, 26, 70}
var passSounds = [...]string{"door", "swish", "page", "step", "coin", "tick", "zip", "drip", "tunnel", "swish", "swish", "swish", "tunnel"}

// tilt leads from one picture to another.
type tilt struct {
	kind  int
	house string
	back  bool // out of the house
	t     int
	old   []uint32
	now   []uint32
	him   [2]int // where he stood in the old picture
	door  [2]int // the threshold in it, if it shows the land
	glass [4]int // the screen of a machine in it, if it shows the arcade
}

// through changes the place between the land and a house in the way of that house.
func (w *World) through(house string, out bool, do func()) {
	k, ok := turns[house]
	if !ok || w.day("turn:"+house) > 2 { // in and out, once a day
		k = turnDoor
	}
	w.g.Turn(k, house, out, do)
	w.g.Sound(passSounds[k])
}

// Tilt changes the place while the camera turns; back: from the side to above.
func (g *Game) Tilt(back bool, do func()) {
	g.Turn(turnTilt, "", back, do)
	g.Sound("swish")
}

// Turn changes the place and leads from the old picture to the new one.
func (g *Game) Turn(kind int, house string, back bool, do func()) {
	q := &tilt{kind: kind, house: house, back: back, old: make([]uint32, W*H), now: make([]uint32, W*H)}
	if g.W != nil && !g.Blind {
		g.W.paint(g.C) // without instruments
		q.him, q.door, q.glass = g.himself(), g.doorway(house), g.cabinet()
	}
	copy(q.old, g.C.P)
	do()
	g.tilt = q
}

func (g *Game) drawTilt() {
	if !g.turned(g.tilt) {
		g.tilt = nil
	}
}

// turned leads one step further from one picture to the other; false: it is there.
func (g *Game) turned(q *tilt) bool {
	q.t++
	n := passTicks[q.kind]
	if q.t >= n {
		return false
	}
	if g.Blind {
		return true
	}
	copy(q.now, g.C.P)
	out := g.C.P
	t := q.t * 256 / n
	e := smooth(t)
	switch q.kind {
	case turnDoor:
		g.dived(q, out, e)
	case turnTilt:
		folded(q.old, q.now, out, e, q.back)
	case turnPage:
		turnedPage(q.old, q.now, out, e, q.back)
	case turnLift:
		lifted(q.old, q.now, out, e, q.back, towerWall)
	case turnScreen:
		g.screened(q, out, e)
	case turnPlan:
		g.drafted(q, out, t)
	case turnZip:
		g.zipped(q, out, t)
	case turnTea:
		g.rippled(q, out, e)
	case turnTunnel:
		g.tunnelled(q, out, t)
	case turnPull:
		pulled(q.old, q.now, out, e, q.back)
	case turnSweep:
		swept(q.old, q.now, out, t, q.back)
	case turnPush:
		pushed(q.old, q.now, out, e, q.back)
	case turnRock:
		lifted(q.old, q.now, out, e, true, underground)
	}
	return true
}

// swept: an edge that leans goes over the picture from left to right; behind it is the other one. back: from right to left.
func swept(old, now, out []uint32, k int, back bool) {
	const soft = 130
	x0 := (W+2*soft+80)*k>>8 - soft - 40
	for y := range H {
		e := x0 + (H/2-y)/5
		for x := range W {
			u := x
			if back {
				u = W - 1 - x
			}
			i := y*W + x
			if (px.Bayer[y/2&3<<2|x/2&3]+1)*16 <= (e-u)*256/soft+128 {
				out[i] = now[i]
			} else {
				out[i] = old[i]
			}
		}
	}
}

// pushed: the new picture comes from the right and pushes the old one out; back: from the left.
func pushed(old, now, out []uint32, k int, back bool) {
	s := W * k >> 8 &^ 1
	for y := range H {
		a, b, to := old[y*W:(y+1)*W], now[y*W:(y+1)*W], out[y*W:(y+1)*W]
		if back {
			copy(to[s:], a[:W-s])
			copy(to[:s], b[W-s:])
		} else {
			copy(to[:W-s], a[s:])
			copy(to[W-s:], b[:s])
		}
	}
}

// underground is what lies between the grass and the mine: earth, stones, now and then something that glitters.
func underground(x, d int) uint8 {
	x, d = x/2, d/2
	switch n := noise(x, d, 9, 83); {
	case d < 12+noise(x, 3, 16, 85)*12>>8:
		return px.Earth[1+b2i(n > 130)]
	case hash(x/3, d/3, 87)%130 == 0:
		return [3]uint8{px.Sea[4], px.Gold[4], px.Purple[4]}[hash(x/3, d/3, 89)%3]
	case n > 176:
		return px.Stone[2]
	case n > 96:
		return px.Stone[1]
	}
	return px.Stone[0]
}

// pulled: the wide picture is the large one, twice as far away; it grows or shrinks between the two.
func pulled(old, now, out []uint32, k int, back bool) {
	near, wide := old, now
	if back {
		near, wide, k = now, old, 256-k
	}
	z := spread(256-k, 2) // how large the wide picture is: 2 .. 1
	step := int(65536 / z)
	mix := clamp((70-k)*4, 0, 256) // at the near end the true picture takes over
	for y := range H {
		v := clamp(((y-H/2)*step>>16)+H/2, 0, H-1) * W
		u := (-W/2)*step + W/2<<16
		for x := range W {
			c := wide[v+clamp(u>>16, 0, W-1)]
			u += step
			if mix > 0 {
				c = px.Mix(c, near[y*W+x], mix)
			}
			out[y*W+x] = c
		}
	}
}

// smooth begins and ends gently; k: 0..256.
func smooth(k int) int {
	k = clamp(k, 0, 256)
	return k * k * (768 - 2*k) >> 16
}

func lerp(a, b, k int) int { return a + (b-a)*k>>8 }

// spread grows from 1 to n, always by the same share, as things do that one comes nearer to; k: 0..256.
func spread(k int, n float64) float64 { return math.Pow(n, float64(k)/256) }

// himself is the point on the screen where he stands.
func (g *Game) himself() [2]int {
	x, y := g.W.hero.Px()
	return [2]int{g.view.SX(x) * 2, g.view.SY(y) * 2}
}

// doorway is the middle of the threshold of a house, while the land is in the picture.
func (g *Game) doorway(house string) [2]int {
	if house == "round" {
		for _, t := range g.W.here.Things {
			if t.Tag == "round" {
				return [2]int{g.view.SX(t.X) * 2, g.view.SY(t.Y-24) * 2}
			}
		}
	}
	for _, t := range g.W.land.Things {
		if t.Use == "door" && t.Arg == house && len(t.S.Door) == 2 {
			return [2]int{g.view.SX(t.X+t.S.Door[0]) * 2, g.view.SY(t.Y+t.S.Door[1]) * 2}
		}
	}
	p := g.himself()
	p[1] -= 12
	return p
}

// cabinet is the glass of the arcade machine nearest to the middle of the picture.
func (g *Game) cabinet() [4]int { return g.glassOf("arcade", [4]int{-10, -41, 80, 72}) }

// glassOf finds a part of the nearest thing with a use: q is its corner, seen from its foot, and its size on the canvas.
func (g *Game) glassOf(use string, q [4]int) [4]int {
	best, r := 1<<30, [4]int{(W - q[2]) / 2, (H - q[3]) / 2, q[2], q[3]}
	for _, t := range g.W.here.Things {
		if t.Use == use && !t.Hidden {
			x, y := g.view.SX(t.X+q[0])*2, g.view.SY(t.Y-t.Lift+q[1])*2
			if d := abs(x + q[2]/2 - W/2); d < best {
				best, r = d, [4]int{x, y, q[2], q[3]}
			}
		}
	}
	return r
}

var night = px.RGB(20, 12, 30)

// ---- through the door

// dived: one comes nearer to the house until the doorway is as large as the picture, and in it the room; out of the house the same
// backwards.
func (g *Game) dived(q *tilt, out []uint32, k int) {
	land, room, door, him := q.old, q.now, q.door, g.himself()
	if q.back {
		land, room, door, him, k = q.now, q.old, g.doorway(q.house), q.him, 256-k
	}
	s, sr := spread(k, 26), spread(256-k, 0.36)
	at := func(v float64) int { return int(v * s) }
	tx, ty := lerp(door[0], W/2, k), lerp(door[1]-19, H/2, k)               // the middle of the doorway
	x0, x1, y0, y1 := tx-at(14), tx+at(14), ty-at(19), ty+at(19)            // the doorway
	ax, ay := lerp(tx, him[0], k), lerp(ty+at(17), him[1], k)               // where he stands
	step, stepR, rim := int(65536/s), int(65536/sr), clamp(at(2), 2, 40)&^1 // of the two pictures; the frame of the door
	frame, dim := px.Pal[px.Wood[2]]&0xFFFFFF, (256-k)*120>>8
	for y := range H {
		row := out[y*W : (y+1)*W]
		ly := clamp((door[1]-19)<<16+(y-ty)*step, 0, H<<16-1) >> 16 * W
		ry := clamp(him[1]<<16+(y-ay)*stepR, 0, H<<16-1) >> 16 * W
		lx, rx := door[0]<<16+(0-tx)*step, him[0]<<16+(0-ax)*stepR
		for x := range row {
			switch {
			case x >= x0 && x < x1 && y >= y0 && y < y1:
				row[x] = px.Mix(room[ry+clamp(rx>>16, 0, W-1)], night, dim)
			case x >= x0-rim && x < x1+rim && y >= y0-rim && y < y1:
				row[x] = frame
			default:
				row[x] = land[ly+clamp(lx>>16, 0, W-1)]
			}
			lx += step
			rx += stepR
		}
	}
}

// ---- from above to the side

// folded: the ground is folded up towards the lower edge while the new sky comes down.
func folded(old, now, out []uint32, k int, back bool) {
	low, high := old, now // low: the picture that is folded away
	if back {
		low, high, k = now, old, 256-k
	}
	edge := H * k * 70 / 25600 &^ 1 // the row where the ground begins
	for y := range H {
		to := out[y*W : (y+1)*W]
		if y < edge { // the sky comes from above
			src := clamp(y+(H*70/100-edge), 0, H-1)
			copy(to, high[src*W:src*W+W])
			continue
		}
		u := clamp((y-edge)*H/max(1, H-edge), 0, H-1)
		row, below := low[u*W:u*W+W], high[y*W:(y+1)*W]
		// the ground gets nearer to the eye below: a little wider, and it dissolves into the new one
		wide := 256 + k*(y-edge)/max(1, H-edge)/3
		fade := clamp((k-110)*2, 0, 256) // of the new ground
		for x := range to {
			if (px.Bayer[y/2&3<<2|x/2&3]+1)*16 <= fade {
				to[x] = below[x]
			} else {
				to[x] = row[clamp((x-W/2)*256/wide+W/2, 0, W-1)]
			}
		}
	}
}

// ---- the page of a book

// turnedPage: the old picture is a page that is turned over; back: from the left to the right.
func turnedPage(old, now, out []uint32, e int, back bool) {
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

// ---- up a tower

// lifted: the camera goes up through a tower; back: down again.
func lifted(old, now, out []uint32, e int, back bool, wallOf func(x, d int) uint8) {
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
				out[y*W+x] = px.Pal[wallOf(x, d)] & 0xFFFFFF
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

// ---- out of the screen

// screened: the camera goes back, and what was the world is a game on one of the machines in the hall. Out of the hall it goes into the
// screen again.
func (g *Game) screened(q *tilt, out []uint32, k int) {
	hall, game, glass := q.now, q.old, g.cabinet()
	if q.back {
		hall, game, glass, k = q.old, q.now, q.glass, 256-k
	}
	into(hall, game, out, glass, k, true)
}

// into: k = 0: the picture game fills everything, 256: it is a small screen (glass) in the picture hall. crt: it looks like one.
func into(hall, game, out []uint32, glass [4]int, k int, crt bool) {
	if glass[2] < 16 { // nobody has painted it yet
		glass = [4]int{W/2 - 32, H/2 - 18, 64, 36}
	}
	w0 := glass[2]
	h0 := w0 * H / W
	x0, y0 := glass[0], glass[1]+(glass[3]-h0)/2 // the game on the glass; bars above and below it
	z := float64(W) / float64(w0)
	u := int(65536 * (spread(k, z) - 1) / (z - 1)) // how much of the hall is seen
	left, top := x0*(65536-u), y0*(65536-u)
	step := (w0*(65536-u) + W*u) / W
	lines, dissolve := clamp(min(k*2, (200-k)*3), 0, 80), (k-206)*6
	if !crt {
		lines = 0
	}
	tint := px.RGB(120, 255, 210)
	for y := range H {
		row := out[y*W : (y+1)*W]
		sy := top + y*step
		hy := clamp(sy>>16, 0, H-1)
		inY := hy >= glass[1] && hy < glass[1]+glass[3]
		gy := (sy - y0<<16) * W / w0 >> 16
		sx := left
		for x := range row {
			hx := clamp(sx>>16, 0, W-1)
			if !inY || hx < glass[0] || hx >= glass[0]+glass[2] || (px.Bayer[y/2&3<<2|x/2&3]+1)*16 <= dissolve {
				row[x] = hall[hy*W+hx]
			} else if gx := (sx - x0<<16) * W / w0 >> 16; gy >= 0 && gy < H && gx >= 0 && gx < W {
				c := game[gy*W+gx]
				if lines > 0 {
					c = px.Mix(c, tint, lines/5)
					if gy&7 < 3 {
						c = px.Mix(c, 0x100808, lines)
					}
				}
				if d := hx - glass[0] + hy - glass[1]; crt && k > 40 && d > 34 && d < 44 { // light on the glass
					c = px.Mix(c, 0xFFFFFF, 26)
				}
				row[x] = c
			} else {
				row[x] = 0x140E10
			}
			sx += step
		}
	}
}

// ---- a drawing

// drafted: a line of light goes through the world and leaves a drawing of it; the drawing changes into that of the workshop, and the third
// line builds it.
func (g *Game) drafted(q *tilt, out []uint32, t int) {
	line := func(a, b int) int { return lerp(-24, W+24, smooth((t-a)*256/(b-a))) }
	l1, l2, l3 := line(0, 130), line(60, 196), line(126, 256)
	paper, fine, wide := px.RGB(30, 62, 128), px.RGB(40, 76, 146), px.RGB(62, 104, 178)
	chalk := px.RGB(214, 234, 255)
	lum := func(c uint32) int { return int(c&255)*3 + int(c>>8&255)*6 + int(c>>16&255) }
	plan := func(src []uint32, x, y int) uint32 {
		c := paper
		if x%40 < 2 || y%40 < 2 {
			c = wide
		} else if x%8 < 2 && y%8 < 2 {
			c = fine
		}
		x, y = x&^1, y&^1
		i := y*W + x
		a := lum(src[i])
		c = px.Mix(c, wide, clamp(a/20, 0, 120))
		d := 0
		if x+2 < W {
			d = abs(a - lum(src[i+2]))
		}
		if y+2 < H {
			d = max(d, abs(a-lum(src[i+2*W])))
		}
		return px.Mix(c, chalk, clamp((d-190)*2/3, 0, 236))
	}
	for y := range H {
		row := out[y*W : (y+1)*W]
		for x := range row {
			u := x
			if q.back {
				u = W - 1 - x
			}
			i := y*W + x
			var c uint32
			switch {
			case u >= l1:
				c = q.old[i]
			case u >= l2:
				c = plan(q.old, x, y)
			case u >= l3:
				c = plan(q.now, x, y)
			default:
				c = q.now[i]
			}
			for k, l := range [3]int{l1, l2, l3} { // the lines shine
				if d := abs(u - l); d < 22 {
					s := (22 - d) * (22 - d) / 3
					if d < 2 {
						s = 256
					}
					c = px.Mix(c, [3]uint32{px.RGB(170, 236, 255), px.RGB(210, 240, 255), px.RGB(255, 232, 150)}[k], min(s, 256))
				}
			}
			row[x] = c
		}
	}
	c := g.C
	side := func(u int) int { // from the direction of the lines to the screen
		if q.back {
			return W - u
		}
		return u
	}
	a, b := side(l3), side(l1)
	if a > b {
		a, b = b, a
	}
	if a, b = max(a+4, 0), min(b-4, W); b > a+8 { // what a draughtsman writes on it
		off := c.Clip(a, 0, b-a, H)
		h := g.himself()
		if u := h[0]; q.back != (u < side(l2)) {
			h = q.him
		}
		ch := px.Blue[6]
		for i := 0; i < 256; i += 3 {
			c.Rect(h[0]+px.Cos(i)*58>>14&^1, h[1]-16+px.Sin(i)*58>>14&^1, 2, 2, ch)
		}
		c.Rect(h[0]-74, h[1]-16, 148, 2, ch)
		c.Rect(h[0], h[1]-90, 2, 148, ch)
		px.Text10.Text(c, h[0]+46, h[1]-72, "φ 12 × 8", ch, -1)
		for i, s := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
			px.Text10.Text(c, 60+i*80, 6, s, ch, -1)
			px.Text10.Text(c, 6, 30+i*40, num(i+1), ch, -1)
		}
		c.Rect(40, H-30, W-80, 2, ch) // a measure
		for i := range 5 {
			c.Rect(40+i*2, H-30-i*2, 2, 2+i*4, ch)
			c.Rect(W-42-i*2, H-30-i*2, 2, 2+i*4, ch)
		}
		px.Text10.Text(c, W/2-18, H-26, "1 : 1", ch, -1)
		off()
	}
	for i := range 14 { // sparks where it is built
		r := hash(q.t/2, i, 611)
		if u := l3 - r%26; u > 0 && u < W {
			c.Box(side(u)&^1, r>>6%H&^1, 2, 2, [2]uint32{px.RGB(255, 244, 190), px.RGB(255, 190, 90)}[r>>16&1])
		}
	}
}

// ---- a zip

// zipped: the world is a garment. The slider runs down, the cloth opens and is drawn aside, and there is the shop; out of the shop it is
// closed again.
func (g *Game) zipped(q *tilt, out []uint32, t int) {
	cloth, under, him := q.old, q.now, q.him
	if q.back {
		cloth, under, him, t = q.now, q.old, g.himself(), 256-t
	}
	m := clamp(him[0], W/4, W*3/4) &^ 1
	sy := lerp(-24, H+60, smooth((t-14)*256/166))
	aside := smooth((t-118)*256/138) * (W*3/4 + 40) >> 8
	seam := clamp((t-2)*14, 0, 256) // the zip appears
	gold, gold2, dark := px.Pal[px.Gold[5]]&0xFFFFFF, px.Pal[px.Gold[2]]&0xFFFFFF, px.Pal[px.Ink[1]]&0xFFFFFF
	band, band2, thread := px.Pal[px.Purple[3]]&0xFFFFFF, px.Pal[px.Purple[2]]&0xFFFFFF, px.Pal[px.Pink[4]]&0xFFFFFF
	for y := range H {
		row, from, below := out[y*W:(y+1)*W], cloth[y*W:(y+1)*W], under[y*W:(y+1)*W]
		open := aside
		if d := sy - y; d > 0 {
			open += (d*d/1500 + d/8) &^ 1
		}
		tooth := y / 6 & 1
		for x := range row {
			d, side := x-m, 1
			if d < 0 {
				d, side = -d-1, 0
			}
			u := d - open // from the edge of the cloth
			if u < 0 {
				c := below[x]
				if u > -26 {
					c = px.Mix(c, night, (26+u)*5)
				}
				row[x] = c
				continue
			}
			src := m + u
			if side == 0 {
				src = m - 1 - u
			}
			c := from[clamp(src, 0, W-1)]
			if open > 0 && u < 90 { // folds
				if f := px.Sin(u*7+y/2) * (90 - u) * min(open, 60) / (90 * 60) >> 8; f > 0 {
					c = px.Mix(c, 0xFFFFFF, f*5>>2)
				} else {
					c = px.Mix(c, night, -f*2)
				}
			}
			var z uint32
			switch {
			case u < 6 && (tooth == side || open == 0 && u < 2):
				if z = gold; y%6 > 3 || u < 2 {
					z = gold2
				}
			case u < 6:
				z = dark
			case u < 18:
				if z = band; u >= 16 {
					z = band2
				} else if u >= 10 && u < 12 && y/4%3 > 0 {
					z = thread
				}
			default:
				row[x] = c
				continue
			}
			row[x] = px.Mix(c, z, seam)
		}
	}
	if sy < H+30 { // the slider and its tab, which swings
		c := g.C
		c.Rect(m-10, sy-14, 20, 22, px.Gold[2])
		c.Rect(m-8, sy-14, 16, 18, px.Gold[4])
		c.Rect(m-8, sy-14, 16, 4, px.Gold[5])
		c.Rect(m-3, sy-8, 6, 8, px.Gold[1])
		for i := range 13 {
			dx := px.Sin(q.t*13) * i * 5 / 12 >> 14 &^ 1
			wd := 6
			if i > 7 {
				wd = 10
			}
			c.Rect(m-wd/2+dx, sy+6+i*2, wd, 2, px.Gold[4-b2i(i%12 == 0)])
		}
		c.Rect(m-2+px.Sin(q.t*13)*4>>14&^1, sy+24, 4, 4, px.Gold[1])
	}
}

// ---- a cup of tea

// rippled: the world is a reflection. A drop falls where he stands, and in the rings that run outwards there is the other picture.
func (g *Game) rippled(q *tilt, out []uint32, e int) {
	cx, cy := lerp(q.him[0], W/2, e), lerp(q.him[1]-14, H/2, e)
	r := e * 800 >> 8
	tea, gleam := px.RGB(196, 118, 44), px.RGB(255, 236, 190)
	for y := 0; y < H; y += 2 {
		for x := 0; x < W; x += 2 {
			dx, dy := x-cx, (y-cy)*5/4
			d := isqrt(dx*dx + dy*dy)
			z := d - r
			src, sx, sy := q.now, x, y
			if z > 0 {
				src = q.old
			}
			i := y*W + x
			if z < -150 || z > 70 {
				out[i], out[i+1], out[i+W], out[i+W+1] = src[i], src[i+1], src[i+W], src[i+W+1]
				continue
			}
			env := 256 - z*256/70
			if z < 0 {
				env = 256 + z*256/150
			}
			wave := px.Sin(z*7) * env >> 14 // -256..256
			if d > 0 {
				sx, sy = clamp(x+dx*wave*15/d>>8, 0, W-2)&^1, clamp(y+dy*wave*15/d>>8, 0, H-2)&^1
			}
			k := sy*W + sx
			t := env * 90 >> 8
			for _, o := range [4]int{0, 1, W, W + 1} {
				c := px.Mix(src[k+o], tea, t)
				if wave > 150 {
					c = px.Mix(c, gleam, (wave-150)*3/2)
				} else if wave < -140 {
					c = px.Mix(c, night, (-wave-140)/2)
				}
				out[i+o] = c
			}
		}
	}
}

// ---- curtains

const (
	curtainClawd = iota // black, with a hole of his shape
	curtainWave         // of water
)

const wipeN = 18 // ticks until a curtain is closed

var shape = [8]string{"..########..", "..########..", "############", "############", "..########..", "..########..", "..#.#..#.#..", "..#.#..#.#.."}

// drawShape paints everything black but a hole in the shape of him; k: 0 open .. wipeN closed.
func (g *Game) drawShape(k int) {
	cx, cy := W/2, H/2
	if q := g.W; q != nil && q.hero != nil && !g.titled() {
		h := g.himself()
		cx, cy = clamp(h[0], 80, W-80)&^1, clamp(h[1]-16, 60, H-60)&^1
	}
	if k == 0 {
		return
	}
	s := (int(2*spread(256-k*256/wipeN, 110)) - 2) &^ 1 // one of his squares
	c := g.C
	x0, y0 := cx-6*s, cy-3*s
	c.Rect(0, 0, W, max(0, y0), px.Ink[0])
	if y0+8*s < H {
		c.Rect(0, max(0, y0+8*s), W, H, px.Ink[0])
	}
	if s <= 0 {
		return
	}
	for j, r := range shape {
		y := y0 + j*s
		c.Rect(0, y, max(0, x0), s, px.Ink[0])
		if x0+12*s < W {
			c.Rect(x0+12*s, y, W, s, px.Ink[0])
		}
		for i, q := range r {
			if q == '.' || (i == 3 || i == 8) && j == 1 && s < 46 { // and his eyes
				c.Rect(x0+i*s, y, s, s, px.Ink[0])
			}
		}
	}
}

// ---- through the round door

// polar gives for every square of two pixels of a picture four times as large its distance from the middle and its direction.
var polar []uint16

func polars() []uint16 {
	if polar == nil {
		polar = make([]uint16, W*H)
		for y := range H {
			for x := range W {
				dx, dy := float64(x-W/2)+.5, float64(y-H/2)+.5
				d := min(int(math.Hypot(dx, dy)*2), 1023)
				a := int(math.Atan2(dy, dx)*32/math.Pi) + 32
				polar[y*W+x] = uint16(d&1023 | a&63<<10)
			}
		}
	}
	return polar
}

// tunnelled: the round door becomes larger until one falls in, past rings of copper and running lights; at the end the other side is a
// small bright disc that opens. t: 0..256.
func (g *Game) tunnelled(q *tilt, out []uint32, t int) {
	in, come := smooth(t*256/104), smooth((t-128)*2)
	s := spread(in, 9)
	him := g.himself()
	tx, ty := lerp(q.door[0], W/2, in), lerp(q.door[1], H/2, in)
	hole := int(64 * s * float64(min(t, 26)) / 26) // in the old picture
	disc := 0                                      // in which one sees the new one
	sn := 1.0
	if come > 0 {
		sn = spread(256-come, 0.12)
		disc = int(380 * sn * float64(min(come, 60)) / 60)
	}
	ax, ay := lerp(W/2, him[0], come), lerp(H/2, him[1]-20, come)
	step, stepN := int(65536/s), int(65536/sn)
	l := polars()
	traces := [4]uint32{px.Pal[px.Glow[4]] & 0xFFFFFF, px.Pal[px.Glow[5]] & 0xFFFFFF, px.Pal[px.Glow[7]] & 0xFFFFFF, px.Pal[px.Glow[1]] & 0xFFFFFF}
	deep, wall, copper := px.RGB(8, 14, 24), px.RGB(20, 58, 52), px.RGB(196, 146, 66)
	for y := 0; y < H; y += 2 {
		ly := clamp(q.door[1]<<16+(y-ty)*step, 0, H<<16-1) >> 16 &^ 1 * W
		ny := clamp((him[1]-20)<<16+(y-ay)*stepN, 0, H<<16-1) >> 16 &^ 1 * W
		for x := 0; x < W; x += 2 {
			u, v := (x-tx)/2+W/2, (y-ty)/2+H/2
			d, a := 1023, 0
			if u >= 0 && u < W && v >= 0 && v < H {
				k := l[v*W+u]
				d, a = int(k&1023), int(k>>10)
			}
			var c uint32
			switch {
			case d < disc:
				c = q.now[ny+clamp(him[0]<<16+(x-ax)*stepN, 0, W<<16-1)>>16&^1]
			case d < disc+6 && disc > 0:
				c = px.RGB(236, 255, 240)
			case d >= hole:
				c = q.old[ly+clamp(q.door[0]<<16+(x-tx)*step, 0, W<<16-1)>>16&^1]
			case d >= hole-6:
				c = copper
			default:
				z := 9000/(d+14) + t*t/170 // how far away the wall is there
				near := clamp(d*2, 0, 256)
				c = px.Mix(deep, wall, near*(160+z>>4&1*96)>>8)
				lane := a &^ 1
				if z&31 < 3 {
					c = px.Mix(c, copper, near*3>>2)
				} else if a&1 == 0 && hash(lane, 3, 12)%3 == 0 {
					c = px.Mix(c, traces[lane>>1&3], near>>2)
					if hash(lane, z>>3+t*(1+lane&3)/40, 5)%5 == 0 {
						c = px.Mix(c, traces[lane>>1&3], near)
					}
				}
			}
			out[y*W+x], out[y*W+x+1], out[y*W+W+x], out[y*W+W+x+1] = c, c, c, c
		}
	}
}
