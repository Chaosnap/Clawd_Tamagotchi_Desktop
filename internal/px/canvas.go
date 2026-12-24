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
	Z              []int16  // if there is one: the row on which the thing stands that a pixel shows, see Stage
	Base           int16    // this row for everything that is drawn now
	N              []uint16 // if there is one: which way the surface looks that a pixel shows, see Round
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
		if c.Z != nil {
			z := c.Z[y*c.W+x : y*c.W+x1]
			for i := range z {
				z[i] = c.Base
			}
			if c.N != nil {
				clear(c.N[y*c.W+x : y*c.W+x1])
			}
		}
	}
}

// Rect fills a rectangle with a colour of the palette.
func (c *Canvas) Rect(x, y, w, h int, i uint8) { c.Box(x, y, w, h, Pal[i]) }

// Set paints a pixel with a colour of the palette.
func (c *Canvas) Set(x, y int, i uint8) {
	if x >= c.X0 && y >= c.Y0 && x < c.X1 && y < c.Y1 {
		c.P[y*c.W+x] = Pal[i]
		if c.Z != nil {
			c.Z[y*c.W+x] = c.Base
			if c.N != nil {
				c.N[y*c.W+x] = 0
			}
		}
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
	plain := o.Alpha == 0 && o.TintA == 0 && o.Dither == 0 && !o.Shine && o.Lit == 0
	for j := max(c.Y0-y, 0); j < min(c.Y1-y, p.H-o.Cut); j++ {
		sy := j
		if o.Upside {
			sy = p.H - 1 - j
		}
		src, dst := p.P[sy*p.Stride:sy*p.Stride+p.W], c.P[(y+j)*c.W+x+a:(y+j)*c.W+x+b]
		if c.Z != nil {
			z := c.Z[(y+j)*c.W+x+a : (y+j)*c.W+x+b]
			for i := range z {
				k := a + i
				if o.Flip {
					k = p.W - 1 - k
				}
				if src[k] != 0 {
					z[i] = c.Base
				}
			}
			if c.N != nil {
				c.relief(o.Round, src, p.W, sy, a, (y+j)*c.W+x+a, b-a, o.Flip, o.Fig)
			}
		}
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
	} else if o.Lit > 0 && v>>24 == 0 {
		v |= uint32(o.Lit) << 24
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
				if c.Z != nil {
					c.Z[(y+j)*c.W+x+i] = c.Base
					if c.N != nil {
						n := uint16(0)
						if o.Fig > 0 {
							n = figured | uint16(o.Fig)
						} else if o.Round != nil {
							if n = o.Round[sy*p.W+sx]; o.Flip && n != 0 {
								n = n&255 | (256-n>>8)<<8
							}
						}
						c.N[(y+j)*c.W+x+i] = n
					}
				}
			}
		}
	}
}

// figured marks a pixel of a figure in the plane of the shapes; its number stands in the low byte.
const figured = 0xFF00

// relief writes the shape of one row of a picture beside its colours.
func (c *Canvas) relief(l []uint16, src []uint8, w, row, a, at, n int, flip bool, fig uint8) {
	out := c.N[at : at+n]
	for i := range out {
		k := a + i
		if flip {
			k = w - 1 - k
		}
		if src[k] == 0 {
			continue
		}
		v := uint16(0)
		if fig > 0 {
			v = figured | uint16(fig)
		} else if l != nil {
			if v = l[row*w+k]; flip && v != 0 {
				v = v&255 | (256-v>>8)<<8
			}
		}
		out[i] = v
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
