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
	for _, g := range h.Gaps {
		free(g[0]-4, g[1], g[2]+8, g[3]+3)
	}
	for _, l := range h.Ladders {
		free(l[0]-12, l[1]-8, 24, l[2]-l[1]+16)
	}
	for i := range p.block {
		p.block[i] = 1
		if open[i] {
			p.block[i] = 0
		}
	}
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
		if s.Air != nil {
			s.Air(v)
		}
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
	st.Amb = [3]int{98 + n*66>>8, 94 + n*64>>8, 116 + n*52>>8}
	st.Sun = [3]int{}
	for _, q := range h.Cells {
		if q.Off || q.Lamp < 0 {
			continue
		}
		x := q.LampX
		if x == 0 {
			x = q.W / 2
		}
		a := 60 + d*190>>8
		line := q.Floorline()
		v.Light(Glow{X: q.X + x, Y: line + 10, R: 104, Col: px.Mix(px.Pal[px.Glow[q.Lamp]]&0xFFFFFF, px.RGB(255, 226, 180), 120), A: a, H: line + 10 - q.Y - 17}, true, q)
	}
	v.bloom = 170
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

// window draws a window and what can be seen through it; by day the sun falls in.
func (v *View) window(t *Thing, pic *px.Pic, x, y int, s *Scene) {
	glass := px.Ramps["glass"]
	g0, g1 := glass[0], glass[len(glass)-1]
	v.Put(pic, x, y, px.Opt{Flip: t.Flip})
	c, h := v.C, &v.Hour
	sx, sy := v.SX(x-pic.AX), v.SY(y-pic.AY)
	z := v.Zoom
	gx0, gy0, gx1, gy1 := pic.W, pic.H, 0, 0
	for j := max(0, -sy); j < pic.H*z>>4 && sy+j < ViewH; j++ {
		q := min(j*16/z, pic.H-1)
		for i := max(0, -sx); i < pic.W*z>>4 && sx+i < ViewW; i++ {
			u := min(i*16/z, pic.W-1)
			k := pic.P[q*pic.Stride+u]
			if k < g0 || k > g1 {
				continue
			}
			gx0, gy0, gx1, gy1 = min(gx0, u), min(gy0, q), max(gx1, u), max(gy1, q)
			c.P[(sy+j)*ViewW+sx+i] = v.outside(t.X*2+i, j, pic.H*z>>4, h, s) | 254<<24
		}
	}
	room := s.Place.CellAt(t.X, t.Y)
	if room == nil || gx1 <= gx0 {
		return
	}
	// light from outside
	line := room.Floorline()
	mx := x - pic.AX + (gx0+gx1)/2
	if n := 256 - v.Dark; n > 40 {
		v.Light(Glow{X: mx, Y: line + 7, R: 74, Col: px.Mix(h.mid, px.RGB(255, 250, 240), 150), A: n * 90 >> 8, H: line + 7 - (y - pic.AY + (gy0+gy1)/2)}, false, room)
	} else {
		v.Light(Glow{X: mx, Y: line + 7, R: 50, Col: px.RGB(110, 130, 220), A: 60, H: 30}, false, room)
	}
	if sun := h.sun[0] + h.sun[1]; sun > 90 && v.Dark < 200 && (s.Weather == Sunny || s.Weather == Windy) {
		t.Data = 1
		dx := (750 - s.Minute) * 60 / 400
		col := px.RGB(min(255, h.sun[0]*2), min(255, h.sun[1]*2), min(255, h.sun[2]*2))
		x0, x1, top, end := v.SX(x-pic.AX+gx0), v.SX(x-pic.AX+gx1+1), v.SY(y-pic.AY+gy0), v.SY(line+floorDeep)
		v.later = append(v.later, func() { v.S.Beam(x0, top, x1-x0, end, v.Len(dx), col, min(sun/3, 84)) })
		if v.T%26 == 0 {
			v.motes = append(v.motes, [2]int{x - pic.AX + gx0 + hash(v.T, 1, 3)%max(1, gx1-gx0), y - pic.AY + gy1 + hash(v.T, 2, 3)%20})
		}
	}
}

// outside is the colour of a point behind a window: sky, a hill, what falls.
func (v *View) outside(x, y, h int, hr *hour, s *Scene) uint32 {
	t := y * 256 / max(1, h)
	c := hr.top
	if t < 128 {
		c = px.Mix(hr.top, hr.mid, t*2)
	} else {
		c = px.Mix(hr.mid, hr.low, t*2-256)
	}
	far, near := h*62/100+px.Sin(x*2)*h/9>>14, h*80/100+px.Sin(x*3+90)*h/12>>14
	lit := func(i uint8, haze int) uint32 {
		p := px.Pal[i]
		o := uint32(0)
		for k := range 3 {
			o |= min(255, (p>>(8*k)&255)*uint32(hr.amb[k]+hr.sun[k])>>8) << (8 * k)
		}
		return px.Mix(o, hr.low, haze)
	}
	if y > near {
		return lit(px.Grass[4], 20)
	}
	if y > far {
		return lit(px.Grass[3], 120)
	}
	switch s.Weather {
	case Rain, Storm:
		if (x*5+y-v.T*3)&31 < 3 && (x*7)&7 == 0 {
			return px.Mix(c, px.RGB(200, 220, 240), 130)
		}
	case Snow:
		if hash(x, (y-v.T/3+4096)&1023, 97)%40 == 0 {
			return px.RGB(245, 248, 255)
		}
	}
	if hr.stars > 100 && hash(x, y, 98)%90 == 0 {
		return px.RGB(250, 246, 220)
	}
	return c
}
