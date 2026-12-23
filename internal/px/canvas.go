package px

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

// Canvas is a picture in real colours: R, G<<8, B<<16, shine<<24. Drawing outside of the clip rectangle does nothing.
type Canvas struct {
	W, H           int
	P              []uint32
	X0, Y0, X1, Y1 int
}

// Bayer is the order in which the pixels of a 4 x 4 field change.
var Bayer = [16]int{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

// NewCanvas makes a black one.
func NewCanvas(w, h int) *Canvas {
	return &Canvas{W: w, H: h, P: make([]uint32, w*h), X1: w, Y1: h}
}

// Clip limits drawing and gives back a function that restores the old limits.
func (c *Canvas) Clip(x, y, w, h int) func() {
	a, b, d, e := c.X0, c.Y0, c.X1, c.Y1
	c.X0, c.Y0, c.X1, c.Y1 = max(a, x), max(b, y), min(d, x+w), min(e, y+h)
	return func() { c.X0, c.Y0, c.X1, c.Y1 = a, b, d, e }
}

// RGB makes a colour that takes light.
func RGB(r, g, b int) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

// Mix gives a + (b-a)*t/256.
func Mix(a, b uint32, t int) uint32 {
	u := uint32(t)
	rb := ((a&0xFF00FF)*(256-u) + (b&0xFF00FF)*u) >> 8 & 0xFF00FF
	ga := ((a>>8&0xFF00FF)*(256-u) + (b>>8&0xFF00FF)*u) & 0xFF00FF00
	return rb | ga
}

// Fill paints everything inside the clip rectangle.
func (c *Canvas) Fill(v uint32) { c.Box(c.X0, c.Y0, c.X1-c.X0, c.Y1-c.Y0, v) }

// Box fills a rectangle with a real colour.
func (c *Canvas) Box(x, y, w, h int, v uint32) {
	x1, y1 := min(x+w, c.X1), min(y+h, c.Y1)
	x, y = max(x, c.X0), max(y, c.Y0)
	if x >= x1 {
		return
	}
	for ; y < y1; y++ {
		row := c.P[y*c.W+x : y*c.W+x1]
		for i := range row {
			row[i] = v
		}
	}
}

// Rect fills a rectangle with a colour of the palette.
func (c *Canvas) Rect(x, y, w, h int, i uint8) { c.Box(x, y, w, h, Pal[i]) }

// Set paints a pixel with a colour of the palette.
func (c *Canvas) Set(x, y int, i uint8) {
	if x >= c.X0 && y >= c.Y0 && x < c.X1 && y < c.Y1 {
		c.P[y*c.W+x] = Pal[i]
	}
}

// Frame draws the border of a rectangle.
func (c *Canvas) Frame(x, y, w, h int, i uint8) {
	c.Rect(x, y, w, 1, i)
	c.Rect(x, y+h-1, w, 1, i)
	c.Rect(x, y+1, 1, h-2, i)
	c.Rect(x+w-1, y+1, 1, h-2, i)
}

// Glaze mixes a colour over a rectangle, a: 0..256.
func (c *Canvas) Glaze(x, y, w, h int, v uint32, a int) {
	x1, y1 := min(x+w, c.X1), min(y+h, c.Y1)
	x = max(x, c.X0)
	for y = max(y, c.Y0); y < y1; y++ {
		for i := x; i < x1; i++ {
			c.P[y*c.W+i] = Mix(c.P[y*c.W+i], v, a)
		}
	}
}

// Dither paints amount of 16 pixels.
func (c *Canvas) Dither(x, y, w, h int, i uint8, amount int) {
	x1, y1 := min(x+w, c.X1), min(y+h, c.Y1)
	x = max(x, c.X0)
	for y = max(y, c.Y0); y < y1; y++ {
		for k := x; k < x1; k++ {
			if Bayer[y&3<<2|k&3] < amount {
				c.P[y*c.W+k] = Pal[i]
			}
		}
	}
}

// Grad fills a rectangle from one colour (top or left) over others to the last one, with ordered dither between the steps.
func (c *Canvas) Grad(x, y, w, h int, side bool, cols ...uint8) {
	n := h
	if side {
		n = w
	}
	for j := max(y, c.Y0); j < min(y+h, c.Y1); j++ {
		for i := max(x, c.X0); i < min(x+w, c.X1); i++ {
			t := j - y
			if side {
				t = i - x
			}
			k := (t*(len(cols)-1)*16/max(1, n-1) + Bayer[j&3<<2|i&3]) / 16
			c.P[j*c.W+i] = Pal[cols[min(k, len(cols)-1)]]
		}
	}
}

// Line draws a straight line, t pixels thick.
func (c *Canvas) Line(x0, y0, x1, y1, t int, i uint8) {
	dx, dy, sx, sy := x1-x0, y1-y0, 1, 1
	if dx < 0 {
		dx, sx = -dx, -1
	}
	if dy < 0 {
		dy, sy = -dy, -1
	}
	for e := dx - dy; ; {
		c.Rect(x0-(t-1)/2, y0-(t-1)/2, t, t, i)
		if x0 == x1 && y0 == y1 {
			return
		}
		f := 2 * e
		if f >= -dy {
			e -= dy
			x0 += sx
		}
		if f <= dx {
			e += dx
			y0 += sy
		}
	}
}

// Disc paints a filled ellipse.
func (c *Canvas) Disc(cx, cy, rx, ry int, i uint8) {
	for y := -ry; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			if (4*x*x+2)*(2*ry+1)*(2*ry+1)+(4*y*y)*(2*rx+1)*(2*rx+1) <= (2*rx+1)*(2*rx+1)*(2*ry+1)*(2*ry+1) {
				c.Set(cx+x, cy+y, i)
			}
		}
	}
}

// Draw puts a picture with its anchor at (x, y).
func (c *Canvas) Draw(p *Pic, x, y int, o Opt) {
	if o.W > 0 && o.W != p.W || o.H > 0 && o.H != p.H {
		c.scaled(p, x, y, o)
		return
	}
	if o.Flip {
		x -= p.W - 1 - p.AX
	} else {
		x -= p.AX
	}
	y -= p.AY
	m := o.Map
	if m == nil {
		m = &Same
	}
	a, b := max(c.X0-x, 0), min(c.X1-x, p.W)
	if a >= b {
		return
	}
	plain := o.Alpha == 0 && o.TintA == 0 && o.Dither == 0 && !o.Shine
	for j := max(c.Y0-y, 0); j < min(c.Y1-y, p.H-o.Cut); j++ {
		sy := j
		if o.Upside {
			sy = p.H - 1 - j
		}
		src, dst := p.P[sy*p.Stride:sy*p.Stride+p.W], c.P[(y+j)*c.W+x+a:(y+j)*c.W+x+b]
		switch {
		case plain && !o.Flip:
			for i, v := range src[a:b] {
				if v != 0 {
					dst[i] = Pal[m[v]]
				}
			}
		case plain:
			for i := range dst {
				if v := src[p.W-1-a-i]; v != 0 {
					dst[i] = Pal[m[v]]
				}
			}
		default:
			for i := range dst {
				k := a + i
				if o.Flip {
					k = p.W - 1 - k
				}
				if v := src[k]; v != 0 && (o.Dither == 0 || Bayer[(y+j)&3<<2|(x+a+i)&3] < o.Dither) {
					dst[i] = o.colour(Pal[m[v]], dst[i])
				}
			}
		}
	}
}

func (o *Opt) colour(v, under uint32) uint32 {
	if o.TintA > 0 {
		v = Mix(v, o.Tint, o.TintA)
	}
	if o.Shine {
		v |= 0xFF000000
	}
	if o.Alpha > 0 {
		v = Mix(under, v, o.Alpha)
	}
	return v
}

func (c *Canvas) scaled(p *Pic, x, y int, o Opt) {
	w, h := o.W, o.H
	if w <= 0 {
		w = p.W
	}
	if h <= 0 {
		h = p.H
	}
	ax := p.AX * w / p.W
	if o.Flip {
		ax = w - 1 - ax
	}
	x, y = x-ax, y-p.AY*h/p.H
	for j := max(c.Y0-y, 0); j < min(c.Y1-y, h); j++ {
		sy := j * p.H / h
		if o.Upside {
			sy = p.H - 1 - sy
		}
		for i := max(c.X0-x, 0); i < min(c.X1-x, w); i++ {
			sx := i * p.W / w
			if o.Flip {
				sx = p.W - 1 - sx
			}
			if v := p.P[sy*p.Stride+sx]; v != 0 && (o.Dither == 0 || Bayer[(y+j)&3<<2|(x+i)&3] < o.Dither) {
				if o.Map != nil {
					v = o.Map[v]
				}
				q := &c.P[(y+j)*c.W+x+i]
				*q = o.colour(Pal[v], *q)
			}
		}
	}
}

// Halo darkens the pixels round a picture: an outline that lets the ground shine through.
func (c *Canvas) Halo(p *Pic, x, y int, v uint32, a int, flip bool) {
	if flip {
		x -= p.W - 1 - p.AX
	} else {
		x -= p.AX
	}
	y -= p.AY
	get := func(i, j int) bool {
		if flip {
			i = p.W - 1 - i
		}
		return p.Get(i, j) != 0
	}
	for j := -1; j <= p.H; j++ {
		if y+j < c.Y0 || y+j >= c.Y1 {
			continue
		}
		for i := -1; i <= p.W; i++ {
			if x+i >= c.X0 && x+i < c.X1 && !get(i, j) && (get(i-1, j) || get(i+1, j) || get(i, j-1) || get(i, j+1)) {
				q := &c.P[(y+j)*c.W+x+i]
				*q = Mix(*q, v, a)
			}
		}
	}
}

// Tile fills a rectangle with copies of a picture.
func (c *Canvas) Tile(p *Pic, x, y, w, h, ox, oy int, o Opt) {
	defer c.Clip(x, y, w, h)()
	for j := y - mod(oy, p.H); j < y+h; j += p.H {
		for i := x - mod(ox, p.W); i < x+w; i += p.W {
			c.Draw(p, i+p.AX, j+p.AY, o)
		}
	}
}

func mod(a, b int) int { return (a%b + b) % b }

// Copy puts another canvas at (x, y).
func (c *Canvas) Copy(o *Canvas, x, y int) {
	for j := max(0, c.Y0-y); j < min(o.H, c.Y1-y); j++ {
		a, b := max(0, c.X0-x), min(o.W, c.X1-x)
		if a < b {
			copy(c.P[(y+j)*c.W+x+a:], o.P[j*o.W+a:j*o.W+b])
		}
	}
}

// PNG writes the canvas, every pixel n x n.
func (c *Canvas) PNG(w io.Writer, n int) error {
	im := image.NewRGBA(image.Rect(0, 0, c.W*n, c.H*n))
	for y := range c.H * n {
		for x := range c.W * n {
			v := c.P[y/n*c.W+x/n]
			im.SetRGBA(x, y, color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255})
		}
	}
	return (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(w, im)
}

// ---- light ------------------------------------------------------------------------------------------------------------------

// Light is the brightness of the world: a colour for everything and lamps. Lamps are added up at half size and drawn in dithered steps.
type Light struct {
	R, G, B int // 0..255, for everything
	w, h    int
	buf     []uint16
	lamps   bool
	steps   [16][256]uint8
}

// NewLight makes one for a canvas of w x h.
func NewLight(w, h int) *Light {
	l := &Light{R: 255, G: 255, B: 255, w: (w + 1) / 2, h: (h + 1) / 2}
	l.buf = make([]uint16, l.w*l.h*3)
	const step = 26
	for d := range l.steps {
		for v := range l.steps[d] {
			l.steps[d][v] = uint8(min(255, (v+Bayer[d]*step/16)/step*step))
		}
	}
	return l
}

// Reset begins a new picture in a light of this colour.
func (l *Light) Reset(r, g, b int) {
	l.R, l.G, l.B = r, g, b
	if l.lamps {
		clear(l.buf)
	}
	l.lamps = false
}

// Lamp adds a round light at a pixel; the colour is its brightness in the middle. wide: it is an ellipse, half as high as wide.
func (l *Light) Lamp(x, y, radius int, col uint32, strength int, flat bool) {
	r, g, b := int(col&255)*strength>>8, int(col>>8&255)*strength>>8, int(col>>16&255)*strength>>8
	x, y, radius = x>>1, y>>1, max(2, radius>>1)
	ry := radius
	if flat {
		ry = radius * 5 / 8
	}
	if x+radius < 0 || y+ry < 0 || x-radius >= l.w || y-ry >= l.h {
		return
	}
	l.lamps = true
	for j := max(0, y-ry); j < min(l.h, y+ry+1); j++ {
		dy := (j - y) * radius / ry
		for i := max(0, x-radius); i < min(l.w, x+radius+1); i++ {
			d := ((i-x)*(i-x) + dy*dy) * 256 / (radius * radius)
			if d < 256 {
				f := (256 - d) * (256 - d) >> 8 // 256 in the middle, 0 at the border, soft at both
				p := l.buf[(j*l.w+i)*3:]
				p[0] += uint16(r * f >> 8)
				p[1] += uint16(g * f >> 8)
				p[2] += uint16(b * f >> 8)
			}
		}
	}
}

// At gives the brightness at a pixel, 0..255.
func (l *Light) At(x, y int) int {
	x, y = min(max(x>>1, 0), l.w-1), min(max(y>>1, 0), l.h-1)
	p := l.buf[(y*l.w+x)*3:]
	return min(255, (l.R+l.G+l.B+int(p[0])+int(p[1])+int(p[2]))/3)
}

// Fall lets the light fall on a canvas.
func (l *Light) Fall(c *Canvas) {
	if !l.lamps && l.R >= 255 && l.G >= 255 && l.B >= 255 {
		return
	}
	ar, ag, ab := uint32(l.R), uint32(l.G), uint32(l.B)
	for y := range c.H {
		row, lr := c.P[y*c.W:(y+1)*c.W], l.buf[y>>1*l.w*3:]
		for x, p := range row {
			e := p >> 24
			if e == 255 {
				continue
			}
			r, g, b := ar, ag, ab
			if l.lamps {
				q, s := lr[x>>1*3:], &l.steps[y&3<<2|x&3]
				r = min(255, r+uint32(s[min(q[0], 255)]))
				g = min(255, g+uint32(s[min(q[1], 255)]))
				b = min(255, b+uint32(s[min(q[2], 255)]))
			}
			if e > 0 {
				r, g, b = r+(255-r)*e/255, g+(255-g)*e/255, b+(255-b)*e/255
			}
			row[x] = (p&255)*(r+1)>>8 | (p>>8&255)*(g+1)>>8<<8 | (p>>16&255)*(b+1)>>8<<16 | p&0xFF000000
		}
	}
}
