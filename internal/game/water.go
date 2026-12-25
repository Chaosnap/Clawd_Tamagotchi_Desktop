package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Water that is cut open. When he casts his line the camera comes down to the bank, and one looks into the water as into a tank:
// flat bands of colour, light that falls in from above, plants that sway, what has sunk here, and the fish.

// fishery is one of the waters in which he fishes.
type fishery struct {
	ID     string
	Name   Tx
	Fish   string // its letter in the table of fish
	Kind   string // the landscape behind
	W      int
	Deep   int    // how deep it is, in pixels
	Bank   int    // where the ground ends
	Pier   int    // where the pier ends; 0: he stands on the bank
	Cols   string // from the surface down
	Floor  string // sand mud stone wafer
	Weed   int    // how much grows there, 0..100
	Flow   int    // how fast it runs, in 1/16 of a pixel per tick
	Shore  string // what stands on the bank: "name x row"
	Ground string // what lies on the bottom: "name x"
	Top    string // what swims on the surface: "name x"
}

// The waters; the first ones are those of the piers.
var waters = []*fishery{
	{ID: "lake", Name: T("The lake", "湖"), Fish: "l", Kind: "lake", W: 262, Deep: 104, Bank: 34, Pier: 92, Cols: "8fcfc0 5fb0a8 429197 357a8c 2b627e 234c6d 1d3a59", Floor: "mud", Weed: 62,
		Shore: "y_lamp 56 3; n_reeds 26 8; n_grass1 12 9", Ground: "y_statue 128; d_rowboat 196; n_rock2 156; d_pot 172; n_rock1 236; d_sign 112"},
	{ID: "sea", Name: T("The sea", "海"), Fish: "s", Kind: "sea", W: 330, Deep: 134, Bank: 46, Pier: 100, Cols: "86dcd8 4fbccb 3399c0 2a7bae 235f97 1e477c 1a345f 15254a", Floor: "sand", Weed: 40,
		Shore: "y_lamp 64 3; y_barrel 32 5; n_shell1 14 10", Ground: "d_coral_red 124; d_coral_gold 146; d_anemone 164; d_wreck 236; d_clam 174; d_coral_pink 306; d_coral_violet 188; d_anchor 296; d_star 134; d_dome 136"},
	{ID: "river", Name: T("The river", "河"), Fish: "r", Kind: "river", W: 236, Deep: 56, Bank: 74, Cols: "a4d6bb 74b89f 559c8c 43807c 35666b", Floor: "pebble", Weed: 46, Flow: 5,
		Shore: "n_rock2 20 3; n_reeds 44 2; n_fern 32 11", Ground: "n_rock3 116; n_boulder 152; d_bike 190; n_rock1 212; n_rock2 132", Top: ""},
	{ID: "lotus", Name: T("Lotus pond", "荷塘"), Fish: "p", Kind: "pond", W: 214, Deep: 46, Bank: 70, Cols: "a9c98a 82ae7c 659372 4f7a68 3e625c", Floor: "mud", Weed: 74,
		Shore: "n_reeds 46 1; n_fern 14 8; n_stump 32 5", Ground: "d_lantern 150; n_rock1 118; d_pot 186", Top: "d_lotus 112; d_pad 134; d_pad 158; d_lotus 176; d_pad 196"},
	{ID: "basin", Name: T("The pond at the plaza", "广场的池塘"), Fish: "p", Kind: "town", W: 206, Deep: 40, Bank: 70, Cols: "a9e2dc 78c9cd 58adc0 4590ac 387694", Floor: "tile", Weed: 24,
		Shore: "y_flowerbed 26 4; n_reeds 46 1", Ground: "n_rock1 112; d_pot 150; n_rock2 182", Top: "d_duck 150; d_pad 118; d_pad 184"},
	{ID: "fall", Name: T("Below the waterfall", "瀑布下的水潭"), Fish: "r", Kind: "fall", W: 224, Deep: 78, Bank: 72, Cols: "c4ebe6 8fd2d8 63b3c8 4793b5 38759d 2e5b82", Floor: "stone", Weed: 22, Flow: -3,
		Shore: "n_rock3 20 4; n_fern 42 2; n_rock1 34 11", Ground: "n_boulder 118; n_rock3 150; n_spire 186"},
	{ID: "hot", Name: T("Warm brook", "温泉溪"), Fish: "h", Kind: "hot", W: 210, Deep: 40, Bank: 72, Cols: "cfe6c2 a4d1b6 80b9a9 659f97 518582", Floor: "ember", Weed: 8,
		Shore: "y_lamp_red 38 3; n_rock2 16 5", Ground: "n_rock2 116; n_boulder 152; n_rock1 186"},
	{ID: "ice", Name: T("A hole in the ice", "冰窟窿"), Fish: "l", Kind: "ice", W: 236, Deep: 96, Bank: 0, Cols: "cfeaf2 8fc4dc 5f9dc4 3f77a6 2c5785 214471 1a355c", Floor: "mud", Weed: 34,
		Shore: "d_bucket 92 8; d_stool 78 9; n_pine1 24 2; n_rock1 206 3", Ground: "d_rowboat 178; y_statue 66; n_rock2 40; n_rock1 212; d_pot 146"},
	{ID: "wafer", Name: T("Stream of data", "数据流"), Fish: "d", Kind: "die", W: 240, Deep: 92, Bank: 72, Cols: "2f7a5c 1f5c4c 17483f 123a36 0f2f2f 0c2527", Floor: "wafer", Weed: 0, Flow: 7,
		Shore: "u_rack 24 4", Ground: "u_rack 140; u_rack 160; d_sign 206"},
}

func waterByID(id string) *fishery {
	for _, q := range waters {
		if q.ID == id {
			return q
		}
	}
	return nil
}

// cut is such a water with everything that is needed to paint it.
type cut struct {
	*fishery
	Top   int        // row of its surface
	Stand int        // where he stands
	hole  [2]int     // in the ice, from one column to another
	tones [22]uint32 // the colours, with one between each two, and at the end some darker ones for what stands further back
	n     int        // how many without the dark ones
	bed   []int      // row of the bottom in every column
	seed  int
	tone  []uint8 // for painting: the colour of every pixel that can be seen
}

const waterLine = 62 // row on which he stands, and where the far shore begins

// buildWater makes the place in which he fishes.
func (w *World) buildWater(q *fishery) *Place {
	p := newPlace("water:"+q.ID, q.Name, q.W, waterLine+15+q.Deep+16)
	c := &cut{fishery: q, Top: waterLine + 15, seed: len(q.ID)*31 + q.W}
	p.Spot = &Spot{Kind: q.Kind, Line: waterLine, Deep: 12, Cut: c}
	if c.Stand = q.Bank - 10; q.Pier > 0 {
		c.Stand = q.Pier - 12
	} else if q.Kind == "ice" {
		c.Stand, c.hole = 106, [2]int{116, 138}
	}
	cols := strings.Fields(q.Cols)
	c.n = 2*len(cols) - 1
	for i := range c.n {
		c.tones[i] = hx(cols[i/2])
		if i&1 == 1 {
			c.tones[i] = px.Mix(hx(cols[i/2]), hx(cols[i/2+1]), 128) & 0xFFFFFF
		}
	}
	for i := range 4 { // still darker ones, for what stands further back
		c.tones[c.n+i] = px.Mix(c.tones[c.n-1], px.RGB(8, 14, 34), 36+i*34) & 0xFFFFFF
	}
	c.bed = make([]int, q.W)
	slope := 26 + q.Deep/2
	from := q.Bank
	if q.Pier > 0 {
		from = q.Bank + 8
	}
	for x := range c.bed {
		t := clamp((x-from)*256/slope, 0, 256)
		t = t * (512 - t) >> 8
		if q.Kind == "ice" {
			t = 256
		}
		c.bed[x] = c.Top + 4 + (q.Deep-4)*t>>8 - noise(x, c.seed, 34, 311)*9>>8 - noise(x, c.seed, 11, 312)*3>>8
		if x < from {
			c.bed[x] = waterLine
		}
	}
	for i := range p.block {
		p.block[i] = 1
		if y := i / p.cw * Cell4; y+Cell4 > waterLine && y < waterLine+12 && i%p.cw*Cell4 < c.Stand+4 {
			p.block[i] = 0
		}
	}
	put := func(s string, f func(t *Thing, n int)) {
		for _, l := range strings.Split(s, ";") {
			if v := strings.Fields(l); len(v) > 1 && px.Has(v[0]) {
				x, _ := strconv.Atoi(v[1])
				t := &Thing{S: px.Get(v[0]), X: x, Phase: x * 7 & 255, block: []int{0, 0, 0, 0}}
				n := 0
				if len(v) > 2 {
					n, _ = strconv.Atoi(v[2])
				}
				f(t, n)
				p.Things = append(p.Things, t)
			}
		}
	}
	put(q.Shore, func(t *Thing, n int) { t.Y = waterLine + n })
	put(q.Ground, func(t *Thing, n int) {
		low := 0 // it stands on its lowest corner
		for d := -t.S.F[0].W / 3; d <= t.S.F[0].W/3; d++ {
			low = max(low, c.bed[clamp(t.X+d, 0, q.W-1)])
		}
		t.Y, t.Tag = low+2, "sunk"
	})
	p.Spots["in"] = [2]int{c.Stand, waterLine + 8}
	p.Spots["back"] = w.land.Spots["pier"]
	p.Sort()
	p.tall = 90
	return p
}

// floor gives the row of the bottom.
func (c *cut) floor(x int) int { return c.bed[clamp(x, 0, len(c.bed)-1)] }

// from is the first column that is water.
func (c *cut) from() int {
	switch {
	case c.Pier > 0:
		return c.Pier + 2
	case c.hole[1] > 0:
		return 4
	}
	return c.Bank + 4
}

// band gives the number of the colour of the water at a point: they lie in broad stripes that move a little.
func (c *cut) band(x, y, t int) int {
	d := y - c.Top
	k := d*(c.n/2)*256/(c.Deep+4) + (noise(x+t/11, y*2, 28, 313)-128)*150>>7
	return clamp(k>>8, 0, c.n/2) * 2
}

// shade gives the colour of the water at a point.
func (c *cut) shade(x, y int) uint32 { return c.tones[c.band(x, y, 0)] }

// marks on the colours of the pixels
const (
	behind  = 32 // hills and plants far behind
	nearer  = 64 // and less far
	noWater = 255
)

// open paints the water that is cut open and the ground below it, in whole pixels of the place.
func (v *View) open(p *Place, s *Scene) {
	c, pic := p.Spot.Cut, p.Spot.pic
	z := v.Zoom >> 4
	x0, y0 := v.X>>4, v.Y>>4
	vw, vh := v.span()
	xa, xb := max(x0, 0), min(x0+vw+1, p.W)
	ya, yb := max(y0, c.Top-2), min(y0+vh+1, p.H)
	w := xb - xa
	if ya >= yb || w <= 0 {
		return
	}
	if len(c.tone) < w*(yb-ya) {
		c.tone = make([]uint8, w*(yb-ya))
	}
	t := s.T
	sun := v.sunlit
	if sun == 0 { // the moon
		sun = 130 - abs(s.Phase-14)*7
	}
	sun = sun * (300 - s.Now.Cloud*4/5) / 300
	if c.Kind == "die" {
		sun = 0
	}
	wave := func(x int) int {
		if c.Kind == "ice" {
			return 0
		}
		return (px.Sin(x*5+t*2)>>13 + px.Sin(x*11-t)>>14) / 2
	}

	// first the numbers of the colours
	for y := ya; y < yb; y++ {
		row := c.tone[(y-ya)*w : (y-ya+1)*w]
		d := y - c.Top
		for i := range row {
			x := xa + i
			if pic.Get(x, y) != 0 || d < wave(x) {
				row[i] = noWater
				continue
			}
			k := c.band(x, y, t)
			if d < 14 && c.Kind != "ice" && noise(x*2+t/5, y*6, 15, 325) > 186 {
				k--
			}
			if d < 26 && x < c.Pier+4 && c.Pier > 0 { // in the shade of the pier
				k += 2
			}
			row[i] = uint8(clamp(k, 0, c.n-1))
		}
	}
	// what stands further back moves less when the camera moves
	if c.Deep > 30 {
		for l := range 2 {
			c.backdrop(l, xa, xb, ya, yb, x0*(2-l)/3-l*400, t)
		}
	}

	lit := uint32(c.lit()) << 24
	sky := px.Mix(v.Hour.mid, v.Hour.low, 120)
	shine := px.Mix(px.Mix(c.tones[0], sky, 70), px.RGB(255, 255, 255), 110)&0xFFFFFF | lit
	for y := ya; y < yb; y++ {
		row := c.tone[(y-ya)*w : (y-ya+1)*w]
		d := y - c.Top
		for i, m := range row {
			x := xa + i
			var col uint32
			if m == noWater {
				g := pic.Get(x, y)
				if g == 0 || y <= c.Top+1 {
					continue // the air, the bank and the pier
				}
				col = px.Pal[g]
				k := c.band(x, y, t)
				if d < 58 && sun > 90 && x > c.Bank && y < c.bed[x]+3 { // a net of light
					if n := noise(x*2+t/5, y*5, 11, 317) - noise(x*2-t/6, y*5+70, 11, 318); abs(n) < 14 {
						col = px.Mix(col, px.RGB(255, 250, 214), 80)
					}
				}
				a := clamp(70+d*110/max(c.Deep, 60), 60, 190)
				if c.Floor == "wafer" {
					a /= 3
				}
				if in := x - c.Bank + 24; in < 40 && c.Kind != "ice" { // the cut through the bank keeps the colour of the earth
					a = a * max(in, 0) / 40
					col = px.Mix(col, px.RGB(24, 18, 40), clamp(d*2, 0, 130))
				}
				col = px.Mix(col&0xFFFFFF, c.tones[k], a)&0xFFFFFF | lit
			} else if e := d - wave(x); e < 2 && (c.hole[1] == 0 || x >= c.hole[0] && x < c.hole[1]) { // the surface
				if col = shine; e == 1 {
					col = px.Mix(c.tones[0], shine, 90)&0xFFFFFF | lit
				}
			} else {
				k := int(m & 31)
				if m&nearer != 0 {
					k = min(k+3, c.n+2)
				} else if m&behind != 0 {
					k = min(k+1, c.n)
				}
				col = c.tones[k] | lit
			}
			a, b := (x-x0)*z, (y-y0)*z
			for j := b; j < min(b+z, ViewH); j++ {
				for h := a; h < min(a+z, ViewW); h++ {
					v.C.P[j*ViewW+h] = col
				}
			}
		}
	}
	if c.Floor == "wafer" {
		v.bits(c, t, lit)
	}
	if sun > 30 && v.Fancy {
		v.later = append(v.later, func() { v.sunBelow(c, sun, t) })
	}
}

// sunBelow is the light under the surface: it sways in the upper water like a cloud and gets lost further down. Under the ice there is
// only what comes through the hole.
func (v *View) sunBelow(c *cut, sun, t int) {
	col, line := px.Mix(v.sunCol(), px.RGB(214, 250, 240), 130)&0xFFFFFF, v.SY(c.Top)
	lean := 60 // away from where it comes from
	if v.S.Side < 0 {
		lean = -60
	}
	if c.hole[1] > 0 {
		x, wide, deep := v.SX(c.hole[0]), v.Len(c.hole[1]-c.hole[0]), v.Len(c.Deep)
		v.S.Shaft(x, line-3, wide, sun*150>>8, x-wide/3-lean*deep>>9, line+deep*7/8, wide*5/3, sun*16>>8, col, t, 9999)
		return
	}
	v.S.Veil(func(x, y int) int {
		d, u := (y-line)*16/v.Zoom, clamp((x<<8/v.Zoom+v.X)>>4, 0, c.W-1)
		if d <= 0 || d >= c.Deep {
			return 0
		}
		k := 256 - d*256/c.Deep
		k = k * k >> 8 * min(d*18, 256) >> 8 * clamp((c.bed[u]+12-c.Top-d)*16, 0, 256) >> 8 // nothing on the bank and on the bottom
		n := noise(u*2+d*lean>>7+t/9, d*2, 62, 315)*3/4 + noise(u*2-t/7, d*3, 27, 316)/4
		return k * clamp((n-88)*3, 0, 256) >> 8 * sun >> 8 * 54 >> 8
	}, col, false)
}

// backdrop marks the hills under water and the plants on them, one of two rows. off: how far the row is moved.
func (c *cut) backdrop(l, xa, xb, ya, yb, off, t int) {
	w := xb - xa
	mark := uint8(behind)
	if l == 1 {
		mark = nearer
	}
	deep := min(c.Deep, 110)
	rise := func(u int) int { // the row of the hill
		return c.Top + c.Deep - 3 - (noise(u, c.seed+l, 52, 319)*(38-l*18)+noise(u, c.seed+l, 15, 320)*8)>>8*deep/100
	}
	set := func(x, y int) {
		if x >= xa && x < xb && y >= ya && y < yb {
			if q := &c.tone[(y-ya)*w+x-xa]; *q != noWater {
				*q |= mark
			}
		}
	}
	for x := xa; x < xb; x++ {
		for y := max(ya, rise(x-off)); y < yb; y++ {
			set(x, y)
		}
	}
	if c.Weed == 0 {
		return
	}
	gap := 12 - c.Weed/18
	for i := fdiv(xa-off, gap) - 1; i <= fdiv(xb-off, gap)+1; i++ {
		h := hash(i, l, 314+c.seed)
		if h%100 >= c.Weed {
			continue
		}
		u := i*gap + h>>4%gap
		foot, high := rise(u)+2, (12+h>>7%34)*deep/90
		for up := range high {
			x := u + off + px.Sin(t+up*5+h)*up/high*4>>14 + c.Flow*up/14
			y := foot - up
			set(x, y)
			if up < high*2/3 {
				set(x+1, y)
			}
			if q := (up + h) % 7; q < 2 && up < high-3 { // leaves, on one side and on the other
				side := 1 - (up+h)/7&1*2
				for j := 1; j < 4-q; j++ {
					set(x+b2i(side > 0)+side*j, y)
				}
			}
		}
	}
}

// lit is the light that is always left in the water, so that something can be seen at night.
func (c *cut) lit() int {
	if c.Kind == "die" {
		return 200
	}
	return 84
}

// bits: noughts and ones run through the water of the wafer.
func (v *View) bits(c *cut, t int, lit uint32) {
	for i := range 46 {
		h := hash(i, 3, 321)
		sp := 2 + h%5
		x := mod(h*7+t*sp/4, c.W-c.Bank) + c.Bank
		y := c.Top + 6 + hash(i, 4, 321)%(c.Deep-14)
		if y >= c.floor(x)-4 {
			continue
		}
		col := px.Pal[px.Green[4]]&0xFFFFFF | lit
		if h>>9&7 == 0 {
			col = px.Pal[px.Glow[4]]
		}
		put := func(x, y, w, h int) { v.C.Box(v.SX(x), v.SY(y), v.Len(w), v.Len(h), col) }
		if (h>>5+t/40)&1 == 0 {
			put(x+1, y, 1, 4)
			continue
		}
		put(x, y, 1, 4)
		put(x+2, y, 1, 4)
		put(x+1, y, 1, 1)
		put(x+1, y+3, 1, 1)
	}
}

// strands are the plants that stand among the fish; front: those before them.
func (v *View) strands(p *Place, t int, front bool) {
	c := p.Spot.Cut
	if c.Weed == 0 {
		return
	}
	x0 := v.X >> 4
	vw, _ := v.span()
	for i := range c.W / 9 {
		h := hash(i, 5, 322+c.seed)
		if h%100 >= c.Weed*2/3 || (h>>13&3 == 0) != front {
			continue
		}
		x := i*9 + h>>4%9
		if x < c.from()+6 || x < x0-12 || x > x0+vw+12 {
			continue
		}
		foot := c.floor(x) + 2
		if front {
			foot += 5
		}
		high := (12 + h>>6%26) * min(c.Deep, 90) / 76
		k := [3][]uint8{px.Green, px.Leaf, px.Sea}[h>>9%3]
		if c.Fish == "s" && h>>11&1 == 0 {
			k = px.Purple
		}
		tint := px.Opt{Tint: c.shade(x, foot-4), TintA: 80, Lit: c.lit()}
		if front {
			tint.TintA = 40
		}
		leaf := weedPic(k[2+h>>12&1], k[3+h>>12&1])
		for up := 0; up < high; up += 2 {
			sway := px.Sin(t*2+up*6+h)*up/high*5>>14 + c.Flow*up/12
			row := 0
			if up%6 == 2 && up < high-2 {
				row = 1 + up/6&1
			}
			v.Put(leaf[row], x+sway, foot-up, tint)
		}
	}
}

var weedPics = map[[2]uint8]*[3]*px.Pic{}

// weedPic gives the three rows of which a plant consists: a stalk, and with a leaf on either side.
func weedPic(a, b uint8) *[3]*px.Pic {
	if q := weedPics[[2]uint8{a, b}]; q != nil {
		return q
	}
	q := &[3]*px.Pic{}
	for i := range q {
		o := px.NewPic(7, 2, 3, 1)
		o.Rect(0, 0, 2, 2, a)
		switch i {
		case 1:
			o.Rect(-3, 0, 3, 1, b)
			o.Rect(-2, 1, 2, 1, b)
		case 2:
			o.Rect(2, 0, 2, 1, b)
			o.Rect(2, 1, 1, 1, b)
		}
		q[i] = o
	}
	weedPics[[2]uint8{a, b}] = q
	return q
}

// afloat paints what swims on the surface; it goes up and down with the waves.
func (v *View) afloat(p *Place, t int) {
	c := p.Spot.Cut
	for _, l := range strings.Split(c.fishery.Top, ";") {
		f := strings.Fields(l)
		if len(f) < 2 || !px.Has(f[0]) {
			continue
		}
		x, _ := strconv.Atoi(f[1])
		s := px.Get(f[0])
		h := px.Sin(x*5+t*2) >> 14
		if f[0] == "d_duck" {
			x += px.Sin(t/3) * 14 >> 14
			v.Put(s.At(t), x, c.Top+3+h, px.Opt{Flip: px.Cos(t/3) > 0})
			continue
		}
		v.Put(s.At(t), x, c.Top+2+h, px.Opt{})
		o := px.Opt{Tint: c.shade(x, c.Top+c.Deep/2), TintA: 90, Lit: c.lit()}
		stalk := weedPic(px.Green[3], px.Green[4])[0]
		for y := c.floor(x); y > c.Top+3; y -= 2 {
			v.Put(stalk, x+px.Sin(t+y*4+x)*(y-c.Top)/60*2>>14, y, o)
		}
	}
}

// inWater puts everything into the water that is below the surface: what has sunk, plants, the fish, and before them again plants and the
// posts of the pier.
func (v *View) inWater(p *Place, s *Scene) {
	c := p.Spot.Cut
	if v.SY(c.Top) >= ViewH {
		return
	}
	v.Flatly(func() {
		if c.Kind == "fall" {
			v.falling(p, s.T)
		}
		for _, t := range p.Things {
			if t.Tag != "sunk" {
				continue
			}
			o := px.Opt{Flip: t.Flip, Tint: c.shade(t.X, t.Y-6), TintA: 96, Lit: c.lit()}
			if len(t.S.Light) > 0 {
				o.TintA, o.Lit = 40, 140
			}
			v.Put(t.S.At(v.T+t.Phase), t.X, t.Y, o)
			v.thingLamps(t, t.S, s, 256)
		}
		v.strands(p, s.T, false)
		v.afloat(p, s.T)
		if s.Water != nil {
			s.Water(v)
		}
		v.posts(p)
		v.strands(p, s.T, true)
	})
}

// paintCut draws the ground of such a water: the bank, the pier with its posts, the bottom.
func paintCut(p *Place) *px.Pic {
	c := p.Spot.Cut
	o := px.NewPic(p.W, p.H, 0, 0)
	line, deck := waterLine, waterLine+12
	ground := func(x, y, d int) uint8 { // d: how far below its upper edge
		switch c.Floor {
		case "sand":
			if d == 0 {
				return px.Sand[4]
			}
			if n := noise(x, y*3, 17, 87); n > 158 {
				return px.Sand[4]
			} else if hash(x/3, y, 88)%23 == 0 || d > 8 {
				return px.Sand[2]
			}
			return px.Sand[3]
		case "pebble":
			k := (y + x/9) / 3
			q := hash((x+k*3)/6, k, 89)
			if (x+k*3)%6 == 0 {
				return px.Stone[1]
			}
			return []uint8{px.Stone[2], px.Stone[3], px.Sand[1], px.Stone[4], px.Earth[4]}[q%5]
		case "stone", "ember":
			if c.Floor == "ember" {
				if n := abs(noise(x*2, y*3, 21, 90) - 128); n < 7 && d > 1 {
					return px.Glow[1]
				}
			}
			if n := noise(x, y*2, 13, 87); n > 150 || d == 0 {
				return px.Stone[3]
			} else if n < 80 {
				return px.Stone[1]
			}
			return px.Stone[2]
		case "tile":
			if (y-p.H)%6 == 0 || (x+(y-p.H)/6*5)%11 == 0 {
				return px.Stone[3]
			}
			if hash(x/11, y/6, 91)%5 == 0 {
				return px.Stone[5]
			}
			return px.Stone[4]
		case "wafer":
			return floorStyle("circuit")(x, y)
		}
		if d == 0 {
			return px.Earth[4]
		}
		if n := noise(x, y*2, 12, 87); n > 164 {
			return px.Earth[4]
		} else if hash(x/3, y/2, 88)%19 == 0 {
			return px.Stone[3]
		}
		return px.Earth[3]
	}
	for x := range p.W { // the bottom
		if x >= c.Bank {
			for y := max(c.bed[x], c.Top+4); y < p.H; y++ {
				o.P[y*p.W+x] = ground(x, y, y-c.bed[x])
			}
		}
	}
	if c.Kind == "ice" { // the lake is closed but for a hole
		for x := range p.W {
			thick := 5 + noise(x, 3, 19, 94)>>7
			for y := line - 1; y < c.Top+thick; y++ {
				if x >= c.hole[0] && x < c.hole[1] && y > line+4 && !(y < deck-2 && (x < c.hole[0]+(deck-y)/3 || x > c.hole[1]-1-(deck-y)/3)) {
					if y < c.Top-1 { // one looks into it
						o.P[y*p.W+x] = px.Water[1+b2i(y > line+8)]
					}
					continue
				}
				q := px.Grey[7]
				switch n := noise(x, y*3, 26, 95); {
				case y >= c.Top+thick-2:
					q = px.Sea[5]
				case y > deck:
					q = px.Sea[6]
				case n > 168:
					q = px.Sea[7]
				case n < 74:
					q = px.Grey[6]
				}
				o.P[y*p.W+x] = q
			}
		}
		return o
	}
	turf := map[string][]uint8{"sea": px.Sand, "fall": px.Stone, "hot": px.Stone, "town": px.Stone}[c.Kind]
	edge := c.Bank + 2
	for x := range c.Bank + 8 { // the bank, seen a little from above, with its cut edge below
		round := max(0, x-edge+5)
		for y := line - 2 + round*round/5; y < p.H; y++ {
			var q uint8
			switch d := y - line; {
			case d < 0 && hash(x, 0, 89)%3 != 0:
				continue
			case y < deck-round/3 && c.Kind == "die":
				q = px.Green[1]
				if x%9 == 0 || y%5 == 0 {
					q = px.Green[2]
				}
			case y < deck-round/3 && turf != nil:
				q = turf[3]
				if n := noise(x, y*3, 20, 87); n > 158 {
					q = turf[4]
				} else if hash(x/3, y, 88)%27 == 0 {
					q = turf[2]
				}
			case y < deck-round/3:
				q = px.Grass[4]
				if n := noise(x, y*3, 22, 87); n > 158 {
					q = px.Grass[5]
				} else if n < 90 {
					q = px.Grass[3]
				}
				if d > 9 {
					q = px.Darker[q]
				}
			case x < edge+4 || y > c.Top+6:
				q = px.Earth[3]
				if n := noise(x, y, 8, 90); n > 170 {
					q = px.Earth[2]
				} else if hash(x/3, y/2, 91)%23 == 0 {
					q = px.Stone[3]
				}
				if c.Kind == "fall" || c.Kind == "hot" || c.Kind == "town" {
					q = px.Stone[1+noise(x, y, 7, 90)>>7]
				} else if c.Kind == "die" {
					q = px.Ink[1]
				}
			default:
				continue
			}
			if x >= edge+6 && y < c.bed[x] {
				continue
			}
			o.P[y*p.W+x] = q
		}
	}
	if c.Pier > 0 {
		for x := c.Bank - 4; x < c.Pier; x++ {
			for y := line; y < deck; y++ {
				r := tileRow(y - line)
				q := px.Wood[4]
				if x%7 == 0 {
					q = px.Wood[2]
				} else if hash(x/7, 0, 92)%4 == 0 {
					q = px.Wood[5]
				}
				if r[1] == 0 && y > line && x%7 == 3 {
					q = px.Wood[3]
				}
				o.P[y*p.W+x] = q
			}
			o.Rect(x, line-1, 1, 1, px.Wood[5])
			o.Rect(x, deck, 1, 3, px.Wood[3])
			o.Rect(x, deck+2, 1, 1, px.Wood[1])
		}
	}
	return o
}

// posts carry the pier; they stand in the water, before the fish.
func (v *View) posts(p *Place) {
	c := p.Spot.Cut
	for x := c.Pier - 6; c.Pier > 0 && x > c.Bank+8; x -= 34 {
		for y := waterLine + 15; y < c.floor(x)+3; y++ {
			a, b := px.Wood[3], px.Wood[2]
			if hash(x, y/3, 93)%5 == 0 && y > c.Top+4 {
				a = px.Green[3]
			}
			if (y-c.Top)%23 == 9 {
				a, b = px.Ink[2], px.Ink[2]
			}
			v.wet(c, x, y, 2, a)
			v.wet(c, x+2, y, 3, b)
		}
	}
}

// wet draws a dot that lies in the water and takes its colour.
func (v *View) wet(c *cut, x, y, n int, col uint8) {
	a, b, z := v.SX(x), v.SY(y), v.Zoom>>4
	if b < 0 || b+z > ViewH || a+n*z <= 0 || a >= ViewW {
		return
	}
	q := px.Pal[col] & 0xFFFFFF
	if y > c.Top {
		q = px.Mix(q, c.shade(x, y), clamp(60+(y-c.Top)*2, 0, 170)) & 0xFFFFFF
	}
	q |= uint32(c.lit()) << 24
	for j := range z {
		for i := max(0, a); i < min(ViewW, a+n*z); i++ {
			v.C.P[(b+j)*ViewW+i] = q
		}
	}
}

// falling is the waterfall behind the pool.
func (v *View) falling(p *Place, t int) {
	c := p.Spot.Cut
	x0, x1 := p.W-62, p.W-24
	bright := [4]uint32{px.RGB(244, 252, 250), px.RGB(206, 236, 236), px.RGB(160, 212, 222), px.RGB(118, 184, 204)}
	vw, _ := v.span()
	for y := max(v.Y>>4, 0); y < c.Top+26; y++ {
		for x := max(x0-4, v.X>>4); x < min(x1+4, v.X>>4+vw+1); x++ {
			edge := min(x-x0, x1-1-x) + noise(x, y*2-t*5, 9, 323)>>6 - 1
			if edge < 0 {
				continue
			}
			n := noise(x*3, y-t*3, 13, 324)
			k := 3 - n/70
			if edge < 3 {
				k = max(0, k-1)
			}
			if y > c.Top { // it dives and dissolves into bubbles
				if n < 90+(y-c.Top)*7 {
					continue
				}
				k = 0
			}
			q := v.Hour.under(bright[clamp(k, 0, 3)])&0xFFFFFF | unlit
			a, b, z := v.SX(x), v.SY(y), v.Zoom>>4
			for j := range z {
				for i := range z {
					if a+i >= 0 && a+i < ViewW && b+j >= 0 && b+j < ViewH {
						v.C.P[(b+j)*ViewW+a+i] = q
					}
				}
			}
		}
	}
}
