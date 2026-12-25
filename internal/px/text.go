package px

import (
	"encoding/binary"
	"strings"
	"unicode/utf8"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/assets"
)

// Font is a pixel font (format: see art/font.py).
type Font struct {
	Size, Ascent, Line int
	g                  map[rune]glyph
	bits               []byte
}

type glyph struct {
	adv, w, h, left, top int
	off                  int
}

// Text12 is for reading, Text10 for small labels.
var Text12, Text10 = font("font/text12.bin"), font("font/text10.bin")

func font(name string) *Font {
	b, err := assets.FS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	f := &Font{Size: int(b[4]), Ascent: int(b[5]), Line: int(b[6]), g: map[rune]glyph{}}
	n := int(binary.LittleEndian.Uint32(b[8:]))
	for i := range n {
		e := b[12+i*14:]
		f.g[rune(binary.LittleEndian.Uint32(e))] = glyph{int(e[4]), int(e[5]), int(e[6]), int(int8(e[7])), int(int8(e[8])), int(binary.LittleEndian.Uint32(e[10:]))}
	}
	f.bits = b[12+n*14:]
	return f
}

// Latin sets the quotes narrow and the three dots on the line, as English wants it. In Chinese they are as wide as a character.
var Latin bool

func (f *Font) glyph(r rune) glyph {
	if Latin {
		switch r {
		case '“', '”':
			r = '"'
		case '‘', '’':
			r = '\''
		case '…':
			g := f.find(r)
			g.top = g.h
			return g
		}
	}
	return f.find(r)
}

func (f *Font) find(r rune) glyph {
	if g, ok := f.g[r]; ok {
		return g
	}
	if g, ok := Text12.g[r]; ok && f != Text12 {
		g.off += 1 << 30
		return g
	}
	return f.g['?']
}

// Width of a text in pixels. {x} marks (see Text) take no room.
func (f *Font) Width(s string) (w int) {
	skip := false
	for _, r := range s {
		switch {
		case r == '{':
			skip = true
		case r == '}':
			skip = false
		case !skip:
			w += f.glyph(r).adv
		}
	}
	return
}

// Mark colours: {r} red, {g} green, {b} blue, {o} orange, {v} violet, {d} dim, {} back to normal.
func markColour(m string) (uint8, bool) {
	switch m {
	case "r":
		return Red[3], true
	case "g":
		return Green[3], true
	case "b":
		return Blue[3], true
	case "o":
		return Orange[2], true
	case "v":
		return Purple[3], true
	case "d":
		return Stone[3], true
	case "w":
		return Grey[7], true
	case "y":
		return Gold[4], true
	}
	return 0, false
}

// Text draws a line with its upper left corner at (x, y) and gives the x behind it. At most n letters are drawn if n >= 0.
func (f *Font) Text(c *Canvas, x, y int, s string, col uint8, n int) int {
	now := col
	for i := 0; i < len(s); {
		if s[i] == '{' {
			if e := strings.IndexByte(s[i:], '}'); e > 0 {
				if v, ok := markColour(s[i+1 : i+e]); ok {
					now = v
				} else {
					now = col
				}
				i += e + 1
				continue
			}
		}
		if n == 0 {
			break
		}
		n--
		r, size := rune(s[i]), 1
		if r >= 0x80 {
			for _, q := range s[i:] {
				r = q
				break
			}
			size = len(string(r))
		}
		i += size
		x += f.letter(c, x, y, r, now)
	}
	return x
}

func (f *Font) letter(c *Canvas, x, y int, r rune, col uint8) int {
	g, o := f.glyph(r), f
	if g.off >= 1<<30 {
		g.off -= 1 << 30
		o = Text12
	}
	gy, n := y+o.Ascent-g.top, (g.w+7)/8
	if y > c.Y1 || gy+g.h < c.Y0 || x > c.X1 || x+g.adv < c.X0 {
		return g.adv
	}
	for j := range g.h {
		row := o.bits[g.off+j*n:]
		for i := range g.w {
			if row[i>>3]&(0x80>>(i&7)) != 0 {
				c.Set(x+g.left+i, gy+j, col)
			}
		}
	}
	return g.adv
}

// Big draws a line twice as large.
func (f *Font) Big(c *Canvas, x, y int, s string, col uint8) int {
	for _, r := range Strip(s) {
		g, o := f.glyph(r), f
		if g.off >= 1<<30 {
			g.off -= 1 << 30
			o = Text12
		}
		n := (g.w + 7) / 8
		for j := range g.h {
			row := o.bits[g.off+j*n:]
			for i := range g.w {
				if row[i>>3]&(0x80>>(i&7)) != 0 {
					c.Rect(x+(g.left+i)*2, y+(o.Ascent-g.top+j)*2, 2, 2, col)
				}
			}
		}
		x += g.adv * 2
	}
	return x
}

// Spread is the width of a line whose letters stand track pixels further apart.
func (f *Font) Spread(s string, track int) int {
	return f.Width(s) + track*max(0, utf8.RuneCountInString(s)-1)
}

// Ink writes a line in any colour over a picture, its letters track pixels further apart, with a soft shadow below them; a: 0..256.
// It gives the x behind the line.
func (f *Font) Ink(c *Canvas, x, y int, s string, col, shade uint32, track, a int) int {
	if a > 0 {
		for _, d := range [4][2]int{{0, 1}, {1, 1}, {-1, 1}, {0, 2}} {
			f.stain(c, x+d[0], y+d[1], s, shade, track, a*110>>8)
		}
		f.stain(c, x, y, s, col, track, min(a, 256))
	}
	return x + f.Spread(s, track)
}

// stain mixes a colour into the pixels that the letters cover.
func (f *Font) stain(c *Canvas, x, y int, s string, col uint32, track, a int) {
	for _, r := range s {
		g, o := f.glyph(r), f
		if g.off >= 1<<30 {
			g.off -= 1 << 30
			o = Text12
		}
		n := (g.w + 7) / 8
		for j := range g.h {
			v := y + o.Ascent - g.top + j
			if v < c.Y0 || v >= c.Y1 {
				continue
			}
			row := o.bits[g.off+j*n:]
			for i := range g.w {
				if u := x + g.left + i; row[i>>3]&(0x80>>(i&7)) != 0 && u >= c.X0 && u < c.X1 {
					q := &c.P[v*c.W+u]
					*q = Mix(*q, col, a) & 0xFFFFFF
				}
			}
		}
		x += g.adv + track
	}
}

// Center draws a line in the middle of x..x+w.
func (f *Font) Center(c *Canvas, x, y, w int, s string, col uint8) {
	f.Text(c, x+(w-f.Width(s))/2, y, s, col, -1)
}

// Right draws a line that ends at x.
func (f *Font) Right(c *Canvas, x, y int, s string, col uint8) {
	f.Text(c, x-f.Width(s), y, s, col, -1)
}

// Outlined draws a line with a border.
func (f *Font) Outlined(c *Canvas, x, y int, s string, col, edge uint8) {
	plain := Strip(s)
	for _, d := range [8][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		f.Text(c, x+d[0], y+d[1], plain, edge, -1)
	}
	f.Text(c, x, y, s, col, -1)
}

// Strip removes the marks.
func Strip(s string) string {
	for {
		a := strings.IndexByte(s, '{')
		if a < 0 {
			return s
		}
		b := strings.IndexByte(s[a:], '}')
		if b < 0 {
			return s
		}
		s = s[:a] + s[a+b+1:]
	}
}

const noStart = "，。！？、；：）》」』”’…—,.!?;:)]%~～·"

// Wrap breaks a text into lines of at most w pixels: between words, or between Chinese letters.
func (f *Font) Wrap(s string, w int) (l []string) {
	for _, para := range strings.Split(s, "\n") {
		line, width, brk, mark := []rune{}, 0, -1, false
		open := ""
		flush := func(n int) {
			t := strings.TrimRight(string(line[:n]), " ")
			l = append(l, open+t)
			// a colour goes on in the next line
			if a := strings.LastIndexByte(open+t, '{'); a >= 0 {
				full := open + t
				if b := strings.IndexByte(full[a:], '}'); b > 0 {
					open = full[a : a+b+1]
				}
			}
			line = append([]rune{}, line[n:]...)
			for len(line) > 0 && line[0] == ' ' {
				line = line[1:]
			}
			width, brk = f.Width(string(line)), -1
		}
		for _, r := range para {
			if r == '{' {
				mark = true
			}
			adv := 0
			if !mark {
				adv = f.glyph(r).adv
				if width+adv > w && len(line) > 0 && !strings.ContainsRune(noStart, r) && r != ' ' {
					if brk > 0 && r < 0x2E80 {
						flush(brk)
					} else {
						flush(len(line))
					}
				}
			}
			line = append(line, r)
			width += adv
			if r == '}' {
				mark = false
			}
			if r == ' ' || r >= 0x2E80 || r == '-' {
				brk = len(line)
			}
		}
		l = append(l, open+string(line))
	}
	return
}
