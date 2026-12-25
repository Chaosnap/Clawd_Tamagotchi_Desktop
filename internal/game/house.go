package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Cell is a room of a house that is cut open: a wall at the back and a strip of floor before it.
type Cell struct {
	ID          string
	Name        Tx
	X, Y, W, H  int // inside, pixels of the place
	Wall, Floor string
	Off         bool // the light is off
	Lamp        int  // colour of the lamp at the ceiling, a number of the ramp glow; -1: there is none
	LampX       int  // where it hangs, 0: in the middle
	Day         int  // daylight without windows, 0..256
	Mine        bool // he may furnish it
	Shut        bool // not opened yet
}

// floorDeep is the number of rows of floor. Things stand at the back (row 6) or in front (the last row); he walks between them.
const floorDeep = 20

// Floorline is the row where the wall ends.
func (c *Cell) Floorline() int { return c.Y + c.H - floorDeep }

// Rows where furniture stands.
func (c *Cell) back() int  { return c.Floorline() + 6 }
func (c *Cell) front() int { return c.Floorline() + floorDeep }

// House is one or more rooms with what is round them.
type House struct {
	Cells   []*Cell
	Gaps    [][4]int // doorways in the walls between rooms: x, y, w, h
	Ladders [][3]int // x of the middle, upper floor row, lower floor row
	Boards  [][2]int // doorways that are nailed up: x, row of the floor
	Exit    int      // whoever is left of it has gone out
	Ground  int      // row of the ground outside, 0: nothing outside can be seen
	Roof    []uint8  // ramp of the tiles
	Shell   []uint8  // ramp of the walls
	pic     *px.Pic
	key     string
}

func (h *House) look() (s string) {
	for _, c := range h.Cells {
		s += c.Wall + "/" + c.Floor + " "
		if c.Shut {
			s += "-"
		}
	}
	return
}

// blockAll closes everything but the floors, the doorways and the ladders.
func (p *Place) blockAll() {
	h := p.House
	open := make([]bool, len(p.block))
	free := func(x, y, w, hh int) {
		for j := max(0, y/Cell4); j < (y+hh)/Cell4; j++ {
			for i := max(0, x/Cell4); i < min(p.cw, (x+w)/Cell4); i++ {
				open[j*p.cw+i] = true
			}
		}
	}
	for _, c := range h.Cells {
		free(c.X, c.Floorline(), c.W, floorDeep+3)
	}
	for _, g := range h.Gaps { // only their floor: nobody walks up a doorway
		free(g[0]-4, g[1]+g[3]-floorDeep, g[2]+8, floorDeep+3)
		if h.Exit > 0 && g[0] <= 40 { // and some steps out of the house
			free(16, g[1]+g[3]-floorDeep, 28, floorDeep+3)
		}
	}
	for _, l := range h.Ladders {
		free(l[0]-12, l[1], 24, l[2]-l[1]+8)
	}
	for i := range p.block {
		p.block[i] = 1
		if open[i] {
			p.block[i] = 0
		}
	}
	p.stale = true
}

// newHouse makes a place of rooms.
func newHouse(id string, name Tx, w, hh int, h *House) *Place {
	p := newPlace(id, name, w, hh)
	p.House = h
	p.blockAll()
	return p
}

// paintHouse draws walls, floors, beams and the roof; what is not house stays empty.
func paintHouse(p *Place) *px.Pic {
	h := p.House
	o := px.NewPic(p.W, p.H, 0, 0)
	sh := h.Shell
	if sh == nil {
		sh = px.Wood
	}
	x0, y0, x1, y1 := p.W, p.H, 0, 0
	for _, c := range h.Cells {
		x0, y0, x1, y1 = min(x0, c.X), min(y0, c.Y), max(x1, c.X+c.W), max(y1, c.Y+c.H)
	}
	const t = 8 // thickness of the walls
	if h.Ground > 0 {
		for y := h.Ground; y < p.H; y++ {
			for x := range p.W {
				d := y - h.Ground
				c := px.Earth[3]
				if noise(x, y, 9, 45) > 170 {
					c = px.Earth[2]
				}
				if d < 5+hash(x/2, 0, 46)%3 {
					c = px.Grass[3]
				}
				if d < 2 {
					c = px.Grass[4]
				}
				o.P[y*p.W+x] = c
			}
		}
		for x := range p.W { // grass on the ground
			if k := hash(x, 1, 46); k%7 == 0 {
				o.Rect(x, h.Ground-1-k>>5&1, 1, 2, px.Grass[4])
			}
		}
	}
	// roof: rows of tiles that become narrower
	if h.Roof != nil {
		top := y0 - 4
		for y := max(0, top-46); y < top; y++ {
			d := top - y
			a, b := x0-t-12+d*3/2, x1+t+12-d*3/2
			for x := max(0, a); x < min(p.W, b); x++ {
				c := h.Roof[3]
				if d%6 == 0 {
					c = h.Roof[1]
				} else if (x+d/6%2*5)%10 == 0 {
					c = h.Roof[2]
				} else if hash((x+d/6%2*5)/10, d/6, 47)%5 == 0 {
					c = h.Roof[4]
				}
				if x-a < 3 || b-x < 4 {
					c = sh[3]
				}
				o.P[y*p.W+x] = c
			}
		}
		o.Rect(x0-t-13, top, x1-x0+2*t+26, 3, sh[4])
		o.Rect(x0-t-13, top+3, x1-x0+2*t+26, 1, sh[2])
	}
	// the body of the house: everything round the rooms is wall
	bottom := y1 + 3
	if h.Ground > 0 {
		bottom = max(bottom, h.Ground+4)
	}
	for y := max(0, y0-4); y < min(p.H, bottom); y++ {
		for x := max(0, x0-t); x < min(p.W, x1+t); x++ {
			c := sh[2]
			switch {
			case x < x0-t+2 || x >= x1+t-2:
				c = sh[1]
			case x < x0-1 || x > x1:
				c = sh[3]
				if y%9 == 0 {
					c = sh[2]
				}
			case y > y1:
				c = px.Stone[2]
				if y%5 == 0 || (x+y/5*7)%13 == 0 {
					c = px.Stone[1]
				}
			}
			o.P[y*p.W+x] = c
		}
	}
	for _, c := range h.Cells {
		w, f := wallStyle(c.Wall), floorStyle(c.Floor)
		if c.Shut {
			w, f = wallStyle("wood"), floorStyle("dark")
		}
		line := c.Floorline()
		for y := c.Y; y < c.Y+c.H; y++ {
			for x := c.X; x < c.X+c.W; x++ {
				var k uint8
				switch {
				case y < c.Y+3: // a beam under the ceiling
					k = sh[4]
					if y == c.Y+2 {
						k = sh[2]
					}
				case y < line-2:
					k = w(x-c.X, y-c.Y-3, line-c.Y-5)
					if y == c.Y+3 {
						k = px.Darker[k]
					}
				case y < line:
					k = sh[4]
					if y == line-1 {
						k = sh[1]
					}
				default:
					k = f(x-c.X, y-line)
				}
				o.P[y*p.W+x] = k
			}
		}
		// posts at both sides
		o.Rect(c.X-1, c.Y, 1, c.H, sh[1])
		o.Rect(c.X+c.W, c.Y, 1, c.H, sh[1])
	}
	for _, g := range h.Gaps {
		c := p.CellAt(g[0]-8, g[1]+g[3]/2)
		f := floorStyle("boards")
		if c != nil {
			f = floorStyle(c.Floor)
		}
		for y := g[1]; y < g[1]+g[3]; y++ {
			for x := g[0]; x < g[0]+g[2]; x++ {
				k := sh[2]
				if y < g[1]+2 {
					k = sh[4]
				} else if y >= g[1]+g[3]-floorDeep {
					k = f(x-g[0]+3, y-(g[1]+g[3]-floorDeep))
				}
				o.P[y*p.W+x] = k
			}
		}
	}
	for _, b := range h.Boards { // planks across a doorway
		for i := range 4 {
			y := b[1] - 24 + i*9
			o.Rect(b[0]-3, y+i%2, 14, 4, sh[5])
			o.Rect(b[0]-3, y+i%2+3, 14, 1, sh[3])
			o.Rect(b[0]-1, y+i%2+1, 1, 1, px.Grey[3])
			o.Rect(b[0]+8, y+i%2+1, 1, 1, px.Grey[3])
		}
	}
	for _, l := range h.Ladders {
		x := l[0]
		for y := l[1]; y < l[2]-4; y++ {
			if y > l[1]+floorDeep-6 && y < l[1]+floorDeep+8 { // the hatch
				o.Rect(x-10, y, 20, 1, px.Ink[1])
			}
			o.Rect(x-8, y, 2, 1, sh[5])
			o.Rect(x+6, y, 2, 1, sh[4])
			if (y-l[1])%5 == 2 {
				o.Rect(x-6, y, 12, 1, sh[5])
			}
			if (y-l[1])%5 == 3 {
				o.Rect(x-6, y, 12, 1, sh[2])
			}
		}
	}
	return o
}

// house draws a place that is cut open.
func (v *View) house(p *Place, s *Scene) {
	h := p.House
	c := v.C
	if k := h.look(); h.pic == nil || h.key != k {
		h.pic, h.key = paintHouse(p), k
	}
	if h.Ground > 0 {
		v.landscape(s, "home", h.Ground)
	} else {
		c.Fill(px.Pal[px.Ink[0]])
	}
	z := c.Z
	c.Z = nil
	v.Put(h.pic, 0, 0, px.Opt{})
	c.Z = z
	// the walls stand on the row where the floor begins
	for _, q := range h.Cells {
		line := v.SY(q.Floorline())
		for y := max(0, v.SY(q.Y)); y < min(ViewH, line); y++ {
			row := z[y*ViewW : (y+1)*ViewW]
			for x := max(0, v.SX(q.X)); x < min(ViewW, v.SX(q.X+q.W)); x++ {
				row[x] = int16(line)
			}
		}
	}
	// inside: a part of the daylight, and the lamps
	d := v.Dark
	n := 256 - d
	st := v.S
	st.Amb = [3]int{70 + n*94>>8, 64 + n*94>>8, 90 + n*78>>8} // at night lamps and the fire have to do it
	st.Sun = [3]int{}
	for _, q := range h.Cells {
		if q.Off || q.Lamp < 0 {
			continue
		}
		x := q.LampX
		if x == 0 {
			x = q.W / 2
		}
		a := 60 + d*180>>8
		line := q.Floorline()
		v.Light(Glow{X: q.X + x, Y: line + 10, R: 150, Col: px.Mix(px.Pal[px.Glow[q.Lamp]]&0xFFFFFF, px.RGB(255, 216, 160), 130), A: a * 5 / 4, H: line + 10 - q.Y - 17, Cone: 1}, true, q)
	}
	v.bloom = 170
}

// hangLamp finds a piece of ceiling for the lamp of a room: in the middle, unless something hangs on the wall behind it.
func (c *Cell) hangLamp(p *Place) {
	best := 1 << 30
	for x := 16; x <= c.W-16; x += 2 {
		k := abs(x - c.W/2)
		for _, t := range p.Things {
			f := t.S.F[0]
			if l := t.X - f.AX; t.Y > c.Floorline()+8 || t.Y < c.Floorline() || t.Y-t.Lift-f.AY > c.Y+17 || c.X+x < l-8 || c.X+x > l+f.W+8 {
				continue
			}
			if k += 60; t.Lift+f.AY > 56 { // garlands: they may pass behind it
				k -= 50
			}
		}
		if k < best {
			best, c.LampX = k, x
		}
	}
}

// hangLamps draws the lamps at the ceilings; they are in front of everything.
func (v *View) hangLamps(p *Place) {
	for _, q := range p.House.Cells {
		if q.Lamp < 0 {
			continue
		}
		x := q.LampX
		if x == 0 {
			x = q.W / 2
		}
		x += q.X
		v.C.Base = int16(v.SY(q.Floorline() + 1))
		v.Dot(x, q.Y+3, 1, 8, px.Ink[2])
		sway := 0
		shade := []uint8{px.Crab[2], px.Crab[3], px.Crab[4]}
		switch q.Lamp {
		case 5, 6, 7:
			shade = []uint8{px.Grey[2], px.Grey[3], px.Grey[4]}
		case 3, 4:
			shade = []uint8{px.Sea[2], px.Sea[3], px.Sea[4]}
		}
		v.Dot(x-2+sway, q.Y+11, 5, 1, shade[2])
		v.Dot(x-4+sway, q.Y+12, 9, 2, shade[1])
		v.Dot(x-6+sway, q.Y+14, 13, 1, shade[0])
		bulb := px.Grey[6]
		if !q.Off {
			bulb = px.Glow[3]
		}
		v.Dot(x-2+sway, q.Y+15, 5, 1, bulb)
	}
}

// window draws a window and what can be seen through it; by day the sun falls in, on clear nights the moon.
func (v *View) window(t *Thing, pic *px.Pic, x, y int, s *Scene) {
	glass := px.Ramps["glass"]
	g0, g1 := glass[0], glass[len(glass)-1]
	v.Put(pic, x, y, px.Opt{Flip: t.Flip})
	c, h := v.C, &v.Hour
	sx, sy := v.SX(x-pic.AX), v.SY(y-pic.AY)
	if t.Flip {
		sx = v.SX(x - (pic.W - 1 - pic.AX))
	}
	z := v.Zoom
	gx0, gy0, gx1, gy1 := pic.W, pic.H, 0, 0
	for j := max(0, -sy); j < pic.H*z>>4 && sy+j < ViewH; j++ {
		q := min(j*16/z, pic.H-1)
		for i := max(0, -sx); i < pic.W*z>>4 && sx+i < ViewW; i++ {
			u := min(i*16/z, pic.W-1)
			k := u
			if t.Flip {
				k = pic.W - 1 - u
			}
			if k := pic.P[q*pic.Stride+k]; k < g0 || k > g1 {
				continue
			}
			gx0, gy0, gx1, gy1 = min(gx0, u), min(gy0, q), max(gx1, u), max(gy1, q)
			c.P[(sy+j)*ViewW+sx+i] = v.outside(t.X*2+i, j, pic.H*z>>4, h, s)&0xFFFFFF | unlit
		}
	}
	room := s.Place.CellAt(t.X, t.Y)
	if room == nil || gx1 <= gx0 {
		return
	}
	line := room.Floorline()
	left, wide := x-pic.AX+gx0, gx1-gx0+1 // of the glass, in the place
	if t.Flip {
		left = x - (pic.W - 1 - pic.AX) + gx0
	}
	mx, high := left+wide/2, line-(y-pic.AY+(gy0+gy1)/2)
	// light from the whole sky
	n := 256 - v.Dark
	if n > 40 {
		v.Light(Glow{X: mx, Y: line + 6, R: 112, Col: px.Mix(h.mid, px.RGB(255, 250, 240), 150), A: n * 96 >> 8, H: high}, false, room)
	} else {
		v.Light(Glow{X: mx, Y: line + 8, R: 84, Col: px.RGB(110, 132, 226), A: 64, H: high}, false, room)
	}
	if s.Bolt < 16 && s.Now.Storm > 0 {
		v.Light(Glow{X: mx, Y: line + 8, R: 190, Col: px.RGB(206, 214, 255), A: (16 - s.Bolt) * 24, H: high}, false, room)
	}
	// and straight from the sun
	m, col, a := v.Min, px.RGB(min(255, h.sun[0]*9/4), min(255, h.sun[1]*9/4), min(255, h.sun[2]*9/4)), v.sunlit*300>>8
	if m < 330 || m > 1170 {
		full := 256 - abs(s.Phase-14)*18
		m, col, a = (m+720)%1440/2+390, px.RGB(120, 144, 230), max(0, 110-s.Now.Cloud)*full>>8
	}
	if a < 14 {
		return
	}
	q := (750 - m) * 256 / 420
	pane := px.Pane{P: pic, X: v.SX(x), Y: v.SY(y), Flip: t.Flip, G0: g0, G1: g1, Line: v.SY(line), Side: q * 250 >> 8, Drop: 200 + (256-q*q>>8)*190>>8, Col: col, A: a, Box: [4]int{v.SX(room.X), v.SY(room.Y), v.SX(room.X + room.W), v.SY(room.Y + room.H)}}
	v.panes = append(v.panes, pane)
	deep := high * 256 / pane.Drop                          // how far into the room the middle of the light comes
	px1, py1 := mx+deep*pane.Side>>8, line+deep*16/v.S.Flat // where it lies
	if py1 < line+floorDeep {
		v.Light(Glow{X: px1, Y: py1, R: 90, Col: col, A: a / 5, H: 3}, false, room) // the floor throws some of it back
	}
	v.later = append(v.later, func() {
		x0, y0, w0, x1, y1 := v.SX(left), v.SY(line-high), v.Len(wide), v.SX(px1-wide/2), v.SY(min(py1+3, line+floorDeep))
		v.S.Shaft(x0, y0, w0, a*46>>8, x1, y1, w0, a*12>>8, col, v.T, 9999)
		for i := range 18 { // dust floats in it, and shines most in its middle
			k := (hash(i, 1, 403) + v.T/(4+i&3)) & 255
			u := px.Sin(v.T/(2+i&1)+i*50) * 120 >> 14
			X, Y := 2*x0+(2*(x1-x0))*k>>8+2*w0*(128+u)>>8, 2*y0+2*(y1-y0)*k>>8
			v.S.Spark(X, Y, 1, 1, col, max(0, 90+px.Sin(v.T+i*37)*90>>14)*(256-abs(u)*3/2)>>8*(300-k)>>8, 0, 9999)
		}
	})
}

// outside is the colour of a point behind a window: sky, hills, drops on the pane.
func (v *View) outside(x, y, h int, hr *hour, s *Scene) uint32 {
	t := y * 256 / max(1, h)
	c := px.Mix(hr.mid, hr.low, max(0, t*2-256))
	if t < 128 {
		c = px.Mix(hr.top, hr.mid, t*2)
	}
	q := &s.Now
	if q.Cloud > 30 {
		if n := noise(x-q.Blow>>8, y*3, 34, 96) + q.Cloud/2 - 170; n > 0 {
			c = px.Mix(c, px.Mix(hr.low, hr.mid, clamp(n*2, 0, 256)), min(n*4, 200))
		}
	}
	if s.Bolt < 16 && q.Storm > 0 {
		c = px.Mix(c, px.RGB(220, 226, 255), (16-s.Bolt)*14)
	}
	far, near := h*62/100+px.Sin(x*2)*h/9>>14, h*80/100+px.Sin(x*3+90)*h/12>>14
	haze := clamp(q.Fog+q.Rain/3+q.Snow/3, 0, 200)
	g0, g1 := px.Pal[px.Grass[3]], px.Pal[px.Grass[4]]
	switch {
	case y > near:
		c = px.Mix(hr.under(g1), hr.low, 20+haze/2)
	case y > far-hash(x/3, 0, 95)%5: // woods
		c = px.Mix(hr.under(g0), hr.low, min(110+haze, 250))
	case hr.stars > 100 && hash(x, y, 98)%90 == 0:
		c = px.RGB(250, 246, 220)
	}
	if q.Rain > 30 { // drops run down the pane, some of them stay
		k := hash(x/2, 0, 97)
		run := y - (v.T/(3+k&3)+k)%(h+40) + 20
		if k%5 == 0 && run > -9 && run <= 0 || hash(x/2, y/2, 99)%47 == 0 {
			c = px.Mix(c, px.RGB(214, 230, 250), 70)
		}
	}
	return c
}
