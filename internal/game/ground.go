package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Kinds of ground. The soft ones flow into each other, the hard ones (from plank on) keep the borders of their tiles.
const (
	grass uint8 = iota
	forest
	meadow
	path
	sand
	water
	deep
	rocky
	soft // ---- end of the soft kinds
	plank
	plaza
	cliff
	stairs
	fall // falling water
	void
	turned // earth where something is going to grow; it lies on top of what the tiles say
)

// T8 is the size of a tile of the ground in pixels.
const T8 = 8

// Ground is the ground of a place: a kind and a height per tile. Pictures of it are painted when they are needed.
type Ground struct {
	W, H   int // tiles
	Kind   []uint8
	Level  []uint8
	chunks map[int]*px.Pic
	damps  map[int][]uint8
	feet   [][2]int // where water falls down
	soils  [][4]int // the patches of the field: left, top, right, bottom, in pixels
}

func newGround(w, h int) *Ground {
	return &Ground{W: w, H: h, Kind: make([]uint8, w*h), Level: make([]uint8, w*h), chunks: map[int]*px.Pic{}, damps: map[int][]uint8{}}
}

// At gives the kind of a tile.
func (g *Ground) At(x, y int) uint8 {
	x, y = clamp(x, 0, g.W-1), clamp(y, 0, g.H-1)
	return g.Kind[y*g.W+x]
}

func (g *Ground) set(x, y int, k uint8) {
	if x >= 0 && y >= 0 && x < g.W && y < g.H {
		g.Kind[y*g.W+x] = k
	}
}

func (g *Ground) level(x, y int) int {
	return int(g.Level[clamp(y, 0, g.H-1)*g.W+clamp(x, 0, g.W-1)])
}

// kindAt finds the kind of ground of a pixel: the neighbours vote by distance, some noise makes the border look grown.
func (g *Ground) kindAt(x, y int) uint8 {
	if k := g.At(fdiv(x, T8), fdiv(y, T8)); k >= soft {
		return k
	}
	fx, fy := x-T8/2, y-T8/2
	i, j := fdiv(fx, T8), fdiv(fy, T8)
	u, v := (fx-i*T8)*2+1, (fy-j*T8)*2+1
	t := [4]uint8{g.At(i, j), g.At(i+1, j), g.At(i, j+1), g.At(i+1, j+1)}
	if t[0] == t[1] && t[1] == t[2] && t[2] == t[3] {
		return t[0]
	}
	w := [4]int{(16 - u) * (16 - v), u * (16 - v), (16 - u) * v, u * v}
	best, k := -1000, t[0]
	for a := range 4 {
		if t[a] >= soft {
			continue
		}
		s := 0
		for b := range 4 {
			if t[b] == t[a] {
				s += w[b]
			}
		}
		s += noise(x, y, 7, 40+int(t[a]))/2 - 64
		if s > best {
			best, k = s, t[a]
		}
	}
	return k
}

const chunkSize = 128

// Chunk gives the painted ground of a square, 128 pixels wide.
func (g *Ground) Chunk(cx, cy int) *px.Pic {
	key := cy<<12 | cx
	if p := g.chunks[key]; p != nil {
		return p
	}
	p := px.NewPic(chunkSize, chunkSize, 0, 0)
	g.paint(p, cx*chunkSize, cy*chunkSize)
	g.chunks[key] = p
	return p
}

// Damp tells for every pixel of a chunk how low the ground is there, 0..255: water gathers where it is high, snow lies longest where it
// is low.
func (g *Ground) Damp(cx, cy int) []uint8 {
	key := cy<<12 | cx
	if l := g.damps[key]; l != nil {
		return l
	}
	l := make([]uint8, chunkSize*chunkSize)
	for y := range chunkSize {
		for x := range chunkSize {
			u, v := cx*chunkSize+x, (cy*chunkSize+y)*2
			l[y*chunkSize+x] = uint8(noise(u, v, 26, 213)*3/4 + noise(u, v, 9, 214)/4)
		}
	}
	g.damps[key] = l
	return l
}

// forget lets the ground be painted again round a tile.
func (g *Ground) forget(x, y int) {
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			delete(g.chunks, ((y+j)*T8/chunkSize)<<12|(x+i)*T8/chunkSize)
		}
	}
}

func (g *Ground) paint(p *px.Pic, x0, y0 int) {
	const m, up = 2, 8 // the kinds of the pixels around are needed, too
	w := chunkSize + 2*m
	k := make([]uint8, w*(chunkSize+up+4))
	for y := range chunkSize + up + 4 {
		for x := range w {
			k[y*w+x] = g.kindAt(x0+x-m, y0+y-up)
		}
	}
	for _, q := range g.soils {
		for y := max(q[1]-6, y0-up); y < min(q[3]+6, y0+chunkSize+4); y++ {
			for x := max(q[0]-6, x0-m); x < min(q[2]+6, x0+chunkSize+m); x++ { // trodden down a little farther than it was dug
				dx, dy, far := max(q[0]-x, x-q[2]+1, 0)*16, max(q[1]-y, y-q[3]+1, 0)*16, 51+(noise(x, y, 11, 31)-128)*4/15
				if dx*dx+dy*dy <= far*far {
					k[(y-y0+up)*w+x-x0+m] = turned
				}
			}
		}
	}
	for y := range chunkSize {
		for x := range chunkSize {
			i := (y+up)*w + x + m
			p.P[y*chunkSize+x] = g.pixel(x0+x, y0+y, k, i, w)
		}
	}
}

func wet(k uint8) bool   { return k == water || k == deep || k == fall }
func green(k uint8) bool { return k <= meadow }

// tuft: small marks on a cell of the ground: is there a blade of grass at this pixel, and is it the light one?
var tufts = [4][5]string{{"..l..", "d.l.d", ".dld.", "..d..", "....."}, {".l...", ".l.d.", "..dd.", ".....", "....."}, {"...l.", "l..l.", ".l.d.", ".ddd.", "....."}, {"l...l", ".l.l.", "..d..", ".....", "....."}}

func (g *Ground) pixel(x, y int, k []uint8, i, w int) uint8 {
	me := k[i]
	above := func(n int) uint8 { return k[i-n*w] }
	switch me {
	case grass, forest, meadow:
		n := noise(x, y, 44, 3)*3/4 + noise(x, y, 13, 4)/4
		c := 4
		switch {
		case me == forest:
			c = 3
			if n < 96 {
				c = 2
			}
		case n < 82:
			c = 3
		case n > 172:
			c = 5
		}
		below := k[i+w]
		if below == path || below == plaza || below == sand || wet(below) || below == rocky || below == turned {
			return px.Grass[c-1]
		}
		if a := above(1); a == path || a == sand || wet(a) || a == plaza || a == turned {
			return px.Grass[c+1]
		}
		if above(1) == cliff || above(2) == cliff || above(3) == cliff {
			return px.Grass[2]
		}
		share := 20
		if me == meadow {
			share = 46
		}
		cx, cy := fdiv(x, 11), fdiv(y, 9)
		h := hash(cx, cy, 7)
		if h%100 < share {
			u, v := x-cx*11-h>>8%6, y-cy*9-h>>11%4
			if u >= 0 && v >= 0 && u < 5 && v < 5 {
				switch tufts[h>>7&3][v][u] {
				case 'l':
					return px.Grass[c+1]
				case 'd':
					return px.Grass[c-1]
				}
			}
		}
		if me == forest {
			cx, cy = fdiv(x, 9), fdiv(y, 7)
			if h = hash(cx, cy, 9); h%100 < 12 && y-cy*7 == h>>7%7 && x-cx*9 >= h>>9%6 && x-cx*9 < h>>9%6+2 {
				return [3]uint8{px.Leaf[4], px.Orange[1], px.Wood[3]}[h>>12%3]
			}
		}
		return px.Grass[c]
	case path:
		if green(above(1)) || green(above(2)) || above(1) == cliff {
			return px.Earth[4]
		}
		if noise(x, y, 26, 11) > 178 {
			return px.Sand[1]
		}
		cx, cy := fdiv(x, 13), fdiv(y, 9)
		if h := hash(cx, cy, 12); h%100 < 34 {
			u, v := x-cx*13-h>>7%9, y-cy*9-h>>10%7
			if v == 0 && u >= 0 && u < 2+h>>12%2 {
				return px.Earth[4]
			}
			if v == 1 && u >= 0 && u < 2 && h&1 == 0 {
				return px.Earth[3]
			}
		}
		return px.Earth[5]
	case turned: // darker than the ways, so that he stands out from it in the red light of the evening, too
		if above(1) != turned || k[i+w] != turned {
			return px.Earth[2]
		}
		cx, cy := fdiv(x, 9), fdiv(y, 6)
		h := hash(cx, cy, 33)
		if u, v := x-cx*9-h>>7%6, y-cy*6-h>>10%4; v == 0 && u >= 0 { // clods
			if h%100 < 36 && u < 2+h>>12%3 {
				return px.Earth[2]
			}
			if h%100 > 88 && u < 2 {
				return px.Earth[4]
			}
		}
		return px.Earth[3]
	case sand:
		if green(above(1)) || green(above(2)) {
			return px.Sand[2]
		}
		if wet(k[i+w]) || wet(k[i+2]) || wet(k[i-2]) || wet(k[i+3*w]) {
			return px.Sand[2]
		}
		if noise(x, y, 40, 14) > 160 {
			return px.Sand[4]
		}
		cx, cy := fdiv(x, 17), fdiv(y, 8)
		if h := hash(cx, cy, 15); h%100 < 30 {
			u, v := x-cx*17-h>>7%9, y-cy*8-h>>10%7
			if v == 0 && u >= 0 && u < 3+h>>12%4 {
				return px.Sand[2]
			}
		}
		return px.Sand[3]
	case water, deep:
		for n := 1; n <= 5; n++ {
			a := above(n)
			if green(a) || a == path || a == plaza || a == cliff && n < 3 {
				switch {
				case n <= 2:
					return px.Earth[3]
				case n == 3:
					return px.Earth[2]
				}
				return px.Water[1]
			}
			if a == sand {
				if n <= 2 {
					return px.Water[5]
				}
				return px.Water[4]
			}
			if !wet(a) {
				break
			}
		}
		if me == deep {
			return px.Water[1+(noise(x, y, 30, 17)+hash(x>>1, y>>1, 3)&15)/200]
		}
		if !wet(k[i+w]) || !wet(k[i+1]) || !wet(k[i-1]) {
			return px.Water[4]
		}
		if noise(x, y, 22, 18) > 170 {
			return px.Water[3]
		}
		return px.Water[2]
	case rocky:
		if above(1) == cliff || above(2) == cliff {
			return px.Stone[2]
		}
		if green(above(1)) {
			return px.Stone[2]
		}
		c := 3
		if noise(x, y, 30, 21) > 150 {
			c = 4
		}
		cx, cy := fdiv(x, 12), fdiv(y, 8)
		if h := hash(cx, cy, 22); h%100 < 36 {
			u, v := x-cx*12-h>>7%7, y-cy*8-h>>10%6
			if v == 0 && u >= 0 && u < 3+h>>12%3 {
				return px.Stone[c-1]
			}
			if v == 1 && u == 1 {
				return px.Stone[c-1]
			}
		}
		return px.Stone[c]
	case plank:
		return g.plankPixel(x, y)
	case plaza:
		r := fdiv(y, 7)
		q := x + (r&1)*6
		cx := fdiv(q, 12)
		if y-r*7 == 6 || q-cx*12 == 11 {
			return px.Stone[4]
		}
		if h := hash(cx, r, 24); h%100 < 14 {
			return px.Sand[4]
		} else if h%100 > 90 {
			return px.Stone[4]
		}
		if green(above(1)) {
			return px.Stone[4]
		}
		return px.Stone[5]
	case cliff:
		return g.cliffPixel(x, y)
	case fall:
		return px.Grey[6]
	case stairs:
		v := (y%4 + 4) % 4
		tx := fdiv(x, T8)
		ty := fdiv(y, T8)
		if g.At(tx-1, ty) != stairs && x-tx*T8 < 2 || g.At(tx+1, ty) != stairs && x-tx*T8 > 5 {
			return px.Stone[2]
		}
		return [4]uint8{px.Stone[5], px.Stone[4], px.Stone[4], px.Stone[3]}[v]
	}
	return px.Ink[0]
}

func (g *Ground) plankPixel(x, y int) uint8 {
	tx, ty := fdiv(x, T8), fdiv(y, T8)
	u, v := x-tx*T8, y-ty*T8
	side := !wet(g.At(tx-1, ty)) && !wet(g.At(tx+1, ty)) // a bridge from west to east
	if side {
		if g.At(tx, ty-1) != plank && v < 2 || g.At(tx, ty+1) != plank && v > 5 {
			if v == 7 {
				return px.Wood[2]
			}
			return px.Wood[3]
		}
		if x&3 == 0 {
			return px.Wood[3]
		}
		return px.Wood[4+hash(x>>2, ty, 26)%5/4]
	}
	if g.At(tx-1, ty) != plank && u < 2 || g.At(tx+1, ty) != plank && u > 5 {
		return px.Wood[3]
	}
	if g.At(tx, ty+1) != plank && v > 5 {
		return px.Wood[2]
	}
	if y&3 == 0 {
		return px.Wood[3]
	}
	return px.Wood[4+hash(tx, y>>2, 27)%5/4]
}

// cliffPixel: columns of rock with a lip of grass at the top and a dark foot.
func (g *Ground) cliffPixel(x, y int) uint8 {
	tx, ty := fdiv(x, T8), fdiv(y, T8)
	top := ty
	for g.At(tx, top-1) == cliff && ty-top < 8 {
		top--
	}
	d := y - top*T8 // pixels below the edge
	lip := 2 + hash(x>>1, top, 31)&3/2
	if d < lip {
		if d == 0 {
			return px.Grass[5]
		}
		return px.Grass[3]
	}
	if d == lip {
		return px.Stone[1]
	}
	if g.At(tx, ty+1) != cliff && y-ty*T8 > 5 {
		return px.Stone[1]
	}
	q := x + noise(x, y, 9, 33)>>6
	c := fdiv(q, 7)
	u := q - c*7
	h := hash(c, top, 34)
	k := 3
	if h%5 == 0 {
		k = 2
	}
	switch {
	case u == 0:
		return px.Stone[k-1]
	case u == 1:
		return px.Stone[k+1]
	case (d+h)%13 == 0 && u > 2:
		return px.Stone[k-1]
	}
	return px.Stone[k]
}
