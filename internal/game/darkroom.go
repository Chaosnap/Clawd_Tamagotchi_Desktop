package game

import (
	"bytes"
	"image/png"
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The darkroom: colours, frames and stickers of photographs, and the prints themselves.

// develop puts colours, stickers, frame and date on a picture whose corner is at x, y.
func (l *lens) develop(g *Game, c *px.Canvas, x, y int) {
	if g.skip {
		return
	}
	if l.open && l.tab == tabTone && l.t%12 == 0 || l.raw == nil {
		l.raw = shrink(c, x, y, l.fw, lensH, 44, 44)
	}
	was := g.C
	g.C = c
	defer func() { g.C = was }()
	tones[l.tone].do(c, x, y, l.fw, lensH, g.T)
	for _, s := range l.stick {
		g.sticker(c, s, x, y)
	}
	s := l.snap
	if s == nil {
		s = &Snap{Note: "…"}
	}
	edges[l.edge].F(g, x, y, l.fw, lensH, s)
	if l.stamp {
		d := l.w.Clock.Today()
		t := d.String()
		if !d.Own {
			t = num(d.Y) + " " + num(d.M) + " " + num(d.D)
		}
		up := edges[l.edge].Foot
		px.Text12.Outlined(c, x+l.fw-24-px.Text12.Width(t), y+lensH-26-up, t, px.Orange[4], px.Red[1])
	}
}

// ---- colours

type tone struct {
	Name Tx
	f    func(r, g, b int) (int, int, int)     // colour by colour
	F    func(c *px.Canvas, x, y, w, h, t int) // or the whole picture
}

var tones []tone

func (q *tone) do(c *px.Canvas, x, y, w, h, t int) {
	if q.F != nil {
		q.F(c, x, y, w, h, t)
	}
	if q.f == nil {
		return
	}
	for j := max(y, c.Y0); j < min(y+h, c.Y1); j++ {
		row := c.P[j*c.W+x : j*c.W+x+w]
		for i, v := range row {
			r, g, b := q.f(int(v&255), int(v>>8&255), int(v>>16&255))
			row[i] = uint32(clamp(r, 0, 255)) | uint32(clamp(g, 0, 255))<<8 | uint32(clamp(b, 0, 255))<<16
		}
	}
}

func lum(r, g, b int) int { return (r*77 + g*150 + b*29) >> 8 }

// flat turns a picture into a few flat colours, from dark to light, in squares of two pixels.
func flat(cols ...string) func(c *px.Canvas, x, y, w, h, t int) {
	l := make([]uint32, len(cols))
	for i, s := range cols {
		l[i] = hx(s)
	}
	return func(c *px.Canvas, x, y, w, h, t int) {
		for j := y; j < y+h; j += 2 {
			for i := x; i < x+w; i += 2 {
				n := 0
				for k := range 4 {
					v := c.P[(j+k>>1)*c.W+i+k&1]
					n += lum(int(v&255), int(v>>8&255), int(v>>16&255))
				}
				v := l[min(n*len(l)/(4*232), len(l)-1)]
				c.P[j*c.W+i], c.P[j*c.W+i+1], c.P[(j+1)*c.W+i], c.P[(j+1)*c.W+i+1] = v, v, v, v
			}
		}
	}
}

// curve makes dark things darker and light ones lighter.
func curve(v int) int {
	if v < 128 {
		return v * v / 128
	}
	return 255 - (255-v)*(255-v)/127
}

// edgeDark darkens the corners by up to a of 256.
func edgeDark(c *px.Canvas, x, y, w, h, a int, warm bool) {
	for j := 0; j < h; j++ {
		dy := (2*j - h) * 256 / h
		row := c.P[(y+j)*c.W+x : (y+j)*c.W+x+w]
		for i := range row {
			dx := (2*i - w) * 256 / w
			k := 256 - max(0, (dx*dx+dy*dy)>>8-150)*a/362
			v := row[i]
			r, g, b := int(v&255), int(v>>8&255), int(v>>16&255)
			if warm {
				b = b * k >> 8
			}
			row[i] = uint32(r*k>>8) | uint32(g*k>>8)<<8 | uint32(b*k>>8)<<16
		}
	}
}

func setTones() {
	tones = []tone{
		{Name: T("As it is", "原色")},
		{Name: T("Warm sun", "暖阳"), f: func(r, g, b int) (int, int, int) { return r*276>>8 + 10, g*258>>8 + 3, b * 206 >> 8 }},
		{Name: T("Ice blue", "冰蓝"), f: func(r, g, b int) (int, int, int) { return r * 212 >> 8, g*250>>8 + 4, b*276>>8 + 14 }},
		{Name: T("Cherry", "樱粉"), f: func(r, g, b int) (int, int, int) { return r*216>>8 + 44, g*204>>8 + 24, b*212>>8 + 38 }},
		{Name: T("Old print", "旧照片"), f: func(r, g, b int) (int, int, int) {
			l := lum(r, g, b)*206>>8 + 26
			return l*270>>8 + 8, l * 232 >> 8, l * 176 >> 8
		}, F: func(c *px.Canvas, x, y, w, h, t int) { edgeDark(c, x, y, w, h, 120, false) }},
		{Name: T("Black and white", "黑白"), f: func(r, g, b int) (int, int, int) {
			l := lum(r, g, b)
			l = (l + curve(l)*2) / 3
			return l, l, l
		}},
		{Name: T("Handheld", "掌机绿"), F: flat("1b2b1f", "3d5a34", "7f9a3c", "c3cf73")},
		{Name: T("Poster", "海报"), F: flat("232a54", "2b6f80", "e06a55", "f2be6e", "fff2d2")},
		{Name: T("Night light", "夜光"), F: flat("120c2c", "3a1f66", "8a2f8c", "ee5b8a", "ffb36b", "fff0bd")},
		{Name: T("Glitch", "故障"), F: func(c *px.Canvas, x, y, w, h, t int) {
			line := make([]uint32, w)
			for j := range h {
				row := c.P[(y+j)*c.W+x : (y+j)*c.W+x+w]
				copy(line, row)
				d := 0
				if q := hash(j/10, t/9, 17); q%9 == 0 {
					d = q>>4%19 - 9
				}
				for i := range row {
					r, g, b := line[clamp(i-4+d*2, 0, w-1)], line[clamp(i+d*2, 0, w-1)], line[clamp(i+4+d*2, 0, w-1)]
					v := r&255 | g&0xFF00 | b&0xFF0000
					if j%4 == 3 {
						v = v >> 1 & 0x7F7F7F
					}
					row[i] = v
				}
			}
		}},
		{Name: T("Film", "胶片"), f: func(r, g, b int) (int, int, int) {
			return (r + curve(r)) / 2 * 262 >> 8, (g+curve(g))/2 + 4, (b+curve(b))/2*232>>8 + 12
		}, F: func(c *px.Canvas, x, y, w, h, t int) {
			edgeDark(c, x, y, w, h, 170, false)
			for i := range 6 { // light that has come in at the corner
				c.Glaze(x, y, (6-i)*18, h, px.RGB(255, 120, 50), 14)
			}
		}},
		{Name: T("Dream", "梦境"), F: dream, f: func(r, g, b int) (int, int, int) { return r*236>>8 + 24, g*232>>8 + 16, b*240>>8 + 30 }},
	}
}

// dream lets everything light glow softly.
func dream(c *px.Canvas, x, y, w, h, t int) {
	const q = 8
	bw, bh := w/q+3, h/q+3
	a, b := make([][3]int, bw*bh), make([][3]int, bw*bh)
	for j := range bh {
		for i := range bw {
			for k := range 4 {
				v := c.P[clamp(y+(j-1)*q+2+k>>1*4, y, y+h-1)*c.W+clamp(x+(i-1)*q+2+k&1*4, x, x+w-1)]
				for m := range 3 {
					a[j*bw+i][m] += max(0, int(v>>(8*m)&255)-70) >> 1
				}
			}
		}
	}
	for range 3 {
		for j := range bh {
			for i := range bw {
				var s [3]int
				for k := range 9 {
					o := a[clamp(j+k/3-1, 0, bh-1)*bw+clamp(i+k%3-1, 0, bw-1)]
					s[0], s[1], s[2] = s[0]+o[0], s[1]+o[1], s[2]+o[2]
				}
				b[j*bw+i] = [3]int{s[0] / 9, s[1] / 9, s[2] / 9}
			}
		}
		a, b = b, a
	}
	for j := range h {
		v0, fv := j/q+1, j%q
		for i := range w {
			u0, fu := i/q+1, i%q
			o := &c.P[(y+j)*c.W+x+i]
			p, r, s, z := a[v0*bw+u0], a[v0*bw+min(u0+1, bw-1)], a[min(v0+1, bh-1)*bw+u0], a[min(v0+1, bh-1)*bw+min(u0+1, bw-1)]
			n := uint32(0)
			for m := range 3 {
				l := ((p[m]*(q-fu)+r[m]*fu)*(q-fv) + (s[m]*(q-fu)+z[m]*fu)*fv) / (q * q)
				k := int(*o >> (8 * m) & 255)
				n |= uint32(255-(255-k)*(255-min(l, 255))/255) << (8 * m)
			}
			*o = n
		}
	}
}

// ---- frames

type edge struct {
	Name Tx
	Foot int // how much of the lower rim is taken
	F    func(g *Game, x, y, w, h int, s *Snap)
}

var edges []edge

// rim fills a border inside of a rectangle: top, right, bottom, left.
func rim(c *px.Canvas, x, y, w, h, t, r, b, l int, col uint8) {
	c.Rect(x, y, w, t, col)
	c.Rect(x, y+h-b, w, b, col)
	c.Rect(x, y+t, l, h-t-b, col)
	c.Rect(x+w-r, y+t, r, h-t-b, col)
}

// put draws a picture of the atlas n times as large with its middle at a point.
func (g *Game) put(name string, x, y, n int, flip bool) {
	if !px.Has(name) {
		return
	}
	p := *px.Get(name).F[0]
	p.AX, p.AY = 0, 0
	g.C.Draw(&p, x-p.W*n/2, y-p.H*n/2, px.Opt{W: p.W * n, H: p.H * n, Flip: flip})
}

var heartArt = []string{".##.##.", "#######", "#######", ".#####.", "..###..", "...#..."}

func setEdges() {
	edges = []edge{
		{Name: T("None", "无相框"), F: func(g *Game, x, y, w, h int, s *Snap) {}},
		{Name: T("Instant print", "拍立得"), Foot: 44, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 14, 14, 48, 14, px.Grey[7])
			rim(c, x+14, y+14, w-28, h-62, 2, 0, 0, 2, px.Grey[4])
			rim(c, x, y, w, h, 0, 2, 2, 0, px.Grey[5])
			l := px.Text12.Wrap(s.Note, w-40)
			for i, t := range l[:min(len(l), 2)] {
				px.Text12.Center(c, x, y+h-32-8*b2i(len(l) > 1)+i*16, w, t, px.Ink[2])
			}
		}},
		{Name: T("Film strip", "胶卷"), Foot: 24, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			for i := range 2 {
				yy := y + i*(h-28)
				c.Rect(x, yy, w, 28, px.Ink[0])
				for k := 8; k < w-10; k += 24 {
					c.Rect(x+k, yy+7, 12, 14, px.Wood[8])
					c.Rect(x+k, yy+7, 12, 2, px.Wood[6])
				}
			}
			px.Text10.Text(c, x+10, y+30, "CLAWD 400", px.Gold[4], -1)
			px.Text10.Right(c, x+w-10, y+30, "▸ "+num(12+s.Min%20)+"A", px.Gold[4])
		}},
		{Name: T("Stamp", "邮票"), Foot: 14, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 18, 18, 18, 18, px.Grey[7])
			rim(c, x+16, y+16, w-32, h-32, 2, 2, 2, 2, px.Wood[4])
			for i := 0; i <= w/16; i++ {
				c.Disc(x+i*16+(w%16)/2, y, 5, 5, px.Wood[4])
				c.Disc(x+i*16+(w%16)/2, y+h-1, 5, 5, px.Wood[4])
			}
			for i := 0; i <= h/16; i++ {
				c.Disc(x, y+i*16, 5, 5, px.Wood[4])
				c.Disc(x+w-1, y+i*16, 5, 5, px.Wood[4])
			}
			px.Text12.Outlined(c, x+26, y+24, pick("CLAWD POST", "小克邮政"), px.Grey[7], px.Red[2])
			px.Text12.Big(c, x+w-26-px.Text12.Width("80")*2, y+h-52, "80", px.Grey[7])
		}},
		{Name: T("Flowers", "花边"), Foot: 6, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 8, 8, 8, 8, px.Wood[8])
			rim(c, x+8, y+8, w-16, h-16, 2, 2, 2, 2, px.Leaf[4])
			l := []string{"flower_pink", "leaf", "flower_white", "flower_red", "leaf", "flower_yellow", "flower_violet"}
			for i, q := range [][3]int{{14, 16, 4}, {44, 14, 2}, {66, 20, 2}, {18, 48, 2}, {16, 72, 2}, {38, 38, 2}, {90, 12, 2}} {
				g.put("n_"+l[i], x+q[0], y+q[1], q[2], false)
				g.put("n_"+l[i], x+w-q[0], y+h-q[1], q[2], true)
			}
		}},
		{Name: T("Hearts", "爱心"), Foot: 14, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 20, 20, 20, 20, px.Pink[4])
			rim(c, x+18, y+18, w-36, h-36, 2, 2, 2, 2, px.Grey[7])
			for i := 0; i*24 < w-16; i++ {
				k := map[byte]uint8{'#': [2]uint8{px.Grey[7], px.Red[5]}[i&1]}
				pixels(c, x+(w%24)/2+4+i*24, y+4, heartArt, k)
				pixels(c, x+(w%24)/2+4+i*24, y+h-16, heartArt, k)
			}
			for i := 1; i*24 < h-30; i++ {
				k := map[byte]uint8{'#': [2]uint8{px.Red[5], px.Grey[7]}[i&1]}
				pixels(c, x+4, y+8+i*24, heartArt, k)
				pixels(c, x+w-18, y+8+i*24, heartArt, k)
			}
		}},
		{Name: T("Television", "老电视"), Foot: 24, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			for j := y; j < y+h; j += 4 {
				c.Glaze(x, j, w, 2, px.RGB(10, 10, 30), 46)
			}
			c.Glaze(x+34, y+26, w/5, 6, px.RGB(255, 255, 255), 60)
			rim(c, x, y, w, h, 16, 64, 24, 16, px.Wood[3])
			rim(c, x, y, w, h, 4, 0, 0, 4, px.Wood[4])
			rim(c, x+16, y+16, w-80, h-40, 6, 6, 6, 6, px.Ink[1])
			for i := range 2 {
				c.Disc(x+w-32, y+44+i*44, 13, 13, px.Wood[1])
				c.Disc(x+w-32, y+43+i*44, 11, 11, px.Wood[7])
				c.Rect(x+w-33+i*4, y+34+i*44, 4, 10, px.Wood[2])
			}
			for i := range 7 {
				c.Rect(x+w-46, y+h-100+i*8, 30, 4, px.Wood[1])
			}
			c.Rect(x+w-36, y+h-34, 8, 4, px.Red[5])
		}},
		{Name: T("Window", "电脑窗口"), Foot: 18, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 24, 4, 20, 4, px.Grey[6])
			c.Rect(x+4, y+4, w-8, 18, px.Crab[3])
			px.Text12.Text(c, x+10, y+6, "photo_"+num(100+s.Min%900)+".png", px.Grey[7], -1)
			for i := range 3 {
				bx := x + w - 22 - i*18
				c.Rect(bx, y+6, 14, 14, px.Grey[6])
				c.Rect(bx+4, y+[3]int{10, 9, 15}[i], 6, [3]int{6, 7, 2}[i], px.Ink[2])
				if i == 1 {
					c.Rect(bx+5, y+11, 4, 4, px.Grey[6])
				}
			}
			px.Text10.Text(c, x+8, y+h-16, s.Where+" · "+clockText(s.Min), px.Ink[2], -1)
			px.Text10.Right(c, x+w-10, y+h-16, num(w)+"×"+num(h), px.Ink[2])
		}},
		{Name: T("Festive lights", "彩灯"), Foot: 0, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			cols := [...]uint8{px.Red[5], px.Gold[5], px.Green[5], px.Blue[6], px.Pink[4]}
			for side := range 2 {
				for i := 0; i < w; i += 2 {
					d := abs(i%76-38) * abs(i%76-38) / 90
					yy := y + 20 - d
					if side == 1 {
						yy = y + h - 22 + d
					}
					c.Rect(x+i, yy, 2, 2, px.Green[1])
					if i%19 < 2 {
						k := i / 19
						col := cols[k%5]
						if g.T/24%3 == k%3 {
							col = px.Lighter[col]
						}
						c.Rect(x+i-2, yy+2-side*10, 6, 8, col)
						c.Rect(x+i-4, yy+4-side*10, 10, 4, col)
					}
				}
			}
			g.put("j_star", x+20, y+20, 4, false)
			g.put("j_star", x+w-20, y+20, 4, false)
		}},
		{Name: T("Comic", "漫画格"), Foot: 14, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 12, 12, 12, 12, px.Grey[7])
			rim(c, x+12, y+12, w-24, h-24, 4, 4, 4, 4, px.Ink[0])
			t := s.Where + pick(". ", "，") + clockText(s.Min)
			wd := px.Text12.Width(t) + 18
			c.Rect(x+12, y+12, wd+4, 28, px.Ink[0])
			c.Rect(x+16, y+16, wd-4, 20, px.Gold[5])
			px.Text12.Text(c, x+22, y+19, t, px.Ink[0], -1)
			l := px.Text12.Wrap(s.Note, min(w*2/3, 260))
			wd = 0
			for _, q := range l {
				wd = max(wd, px.Text12.Width(q)+20)
			}
			ht := len(l)*16 + 10
			c.Rect(x+w-16-wd, y+h-16-ht, wd+4, ht+4, px.Ink[0])
			c.Rect(x+w-12-wd, y+h-12-ht, wd-4, ht-4, px.Grey[7])
			for i, q := range l {
				px.Text12.Text(c, x+w-4-wd, y+h-8-ht+i*16, q, px.Ink[0], -1)
			}
		}},
		{Name: T("Camcorder", "录像机"), Foot: 10, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			for i := range 4 {
				a, b := x+16+(w-34)*(i&1), y+16+(h-34)*(i>>1)
				c.Rect(a-(i&1)*22, b, 24, 2, px.Grey[7])
				c.Rect(a, b-(i>>1)*22, 2, 24, px.Grey[7])
			}
			c.Disc(x+34, y+34, 6, 6, px.Red[5])
			px.Text12.Outlined(c, x+46, y+28, "REC", px.Grey[7], px.Ink[1])
			t := "00:" + num(s.Min/60%60/10) + num(s.Min/60%10) + ":" + num(s.Min%60/10) + num(s.Min%10)
			px.Text12.Outlined(c, x+w-30-px.Text12.Width(t), y+28, t, px.Grey[7], px.Ink[1])
			c.Rect(x+w-58, y+h-40, 28, 12, px.Grey[7])
			c.Rect(x+w-30, y+h-37, 3, 6, px.Grey[7])
			c.Rect(x+w-56, y+h-38, 24, 8, px.Ink[1])
			c.Rect(x+w-55, y+h-37, 14, 6, px.Green[5])
			px.Text12.Outlined(c, x+28, y+h-42, s.Where, px.Grey[7], px.Ink[1])
		}},
		{Name: T("Seaside", "海边"), Foot: 26, F: func(g *Game, x, y, w, h int, s *Snap) {
			c := g.C
			rim(c, x, y, w, h, 8, 8, 0, 8, px.Sea[6])
			for k, col := range [3]uint8{px.Sea[6], px.Sea[5], px.Sea[3]} {
				for i := 0; i < w; i += 4 {
					d := px.Sin(i*3+k*70) * 5 >> 14 &^ 1
					c.Rect(x+i, y+h-34+k*11+d, 4, 34, col)
				}
			}
			g.put("i_shell_fan", x+26, y+h-18, 2, false)
			g.put("i_shell_spiral", x+w-28, y+h-16, 2, true)
			g.put("n_starfish", x+60, y+h-12, 2, false)
			g.put("i_fish_clown", x+w-72, y+h-14, 2, true)
		}},
	}
}

// ---- stickers

var stickerNames = []string{"x_heart", "x_stars", "x_note", "x_sparks", "x_bulb", "x_zzz", "x_anger", "x_bang", "x_query", "x_sweat", "x_blush",
	"t:0", "t:1", "t:2", "t:3", "t:4", "t:5", "t:6", "t:7", "i_crown", "i_rainbow", "i_medal",
	"n_bow", "n_flower_red", "n_butterfly", "i_sunflower", "i_tulip", "i_mapleleaf", "i_snowball", "i_icecream", "i_cake_birthday", "i_coffee", "i_onigiri",
	"i_strawberry", "i_watermelon", "i_cat_black", "i_dog", "i_duck", "i_koi", "i_fish_clown", "i_butterfly_monarch", "i_ladybug", "i_shell_fan", "i_firework",
	"i_moth_moon", "i_heart", "i_starfruit", "i_popcorn", "i_potion", "i_ticket", "i_letter", "i_gift", "i_lantern", "j_star", "j_logo_c"}

var stickerTexts = []Tx{T("Wow!", "哇！"), T("Hm?", "嗯？"), T("Yes!", "好耶！"), T("Food!", "开饭！"), T("Good night", "晚安"), T("♪ ♪", "♪ ♪"), T("Nice day", "今天真好"), T("Hello", "你好呀")}

// sticker draws one with its middle at its place, moved by dx, dy.
func (g *Game) sticker(c *px.Canvas, s sticker, dx, dy int) {
	x, y := s.X+dx, s.Y+dy
	if i, ok := after(s.Pic, "t:"); ok { // a word in a bubble
		t := stickerTexts[clamp(i, 0, len(stickerTexts)-1)].String()
		k := 1 + b2i(s.N > 3)
		w, h := px.Text12.Width(t)*k+12+4*k, 14*k+8
		x0, y0 := x-w/2, y-h/2
		c.Rect(x0+2, y0, w-4, h, px.Ink[0])
		c.Rect(x0, y0+2, w, h-4, px.Ink[0])
		c.Rect(x0+w/4, y0+h, 8, 4, px.Ink[0])
		c.Rect(x0+w/4, y0+h+4, 4, 2, px.Ink[0])
		c.Rect(x0+2, y0+2, w-4, h-4, px.Grey[7])
		c.Rect(x0+w/4+2, y0+h-2, 4, 4, px.Grey[7])
		if k == 2 {
			px.Text12.Big(c, x0+10, y0+6, t, px.Ink[0])
		} else {
			px.Text12.Text(c, x0+8, y0+5, t, px.Ink[0], -1)
		}
		return
	}
	if !px.Has(s.Pic) {
		return
	}
	p := *px.Get(s.Pic).At(g.T)
	p.AX, p.AY = 0, 0
	c.Draw(&p, x-p.W*s.N/2, y-p.H*s.N/2, px.Opt{W: p.W * s.N, H: p.H * s.N})
}

// ---- prints

// prints are the photographs that are at hand.
type prints struct {
	l      map[string]*px.Canvas
	order  []string
	thumbs map[string]*px.Canvas
	gone   map[string]bool
	at     int // tick in which the last one was read
}

func (q *prints) put(name string, p *px.Canvas) {
	if q.l == nil {
		q.l, q.thumbs, q.gone = map[string]*px.Canvas{}, map[string]*px.Canvas{}, map[string]bool{}
	}
	q.l[name] = p
	if q.order = append(q.order, name); len(q.order) > 24 {
		delete(q.l, q.order[0])
		q.order = q.order[1:]
	}
}

// printOf gives a photograph. One that lies on the disk is read when it is asked for, at most one in a tick; until then it is nil.
func (g *Game) printOf(w *World, name string) *px.Canvas {
	q := &g.prints
	if p := q.l[name]; p != nil {
		return p
	}
	if q.gone[name] || q.at == g.T || g.Files == nil {
		return nil
	}
	q.at = g.T
	pw, ph := W, H
	if s := w.Snaps[name]; s != nil && s.X > 0 {
		pw, ph = s.X, s.Y
	}
	b := g.Files.Read("photos/" + name + ".png")
	m, err := png.Decode(bytes.NewReader(b))
	if len(b) == 0 || err != nil {
		if q.gone == nil {
			q.put("", nil)
		}
		q.gone[name] = true
		return nil
	}
	r := m.Bounds()
	p := px.NewCanvas(pw, ph)
	for j := range ph {
		for i := range pw {
			a, b2, c, _ := m.At(r.Min.X+(2*i+1)*r.Dx()/(2*pw), r.Min.Y+(2*j+1)*r.Dy()/(2*ph)).RGBA()
			p.P[j*pw+i] = a>>8 | b2>>8<<8 | c>>8<<16
		}
	}
	q.put(name, p)
	return p
}

// shrink gives a part of a canvas in another size; every pixel is the mean of those below it.
func shrink(c *px.Canvas, x, y, w, h, tw, th int) *px.Canvas {
	o := px.NewCanvas(tw, th)
	if w*th > h*tw { // the middle of it, in the right proportion
		n := h * tw / th
		x, w = x+(w-n)/2, n
	} else {
		n := w * th / tw
		y, h = y+(h-n)/2, n
	}
	for j := range th {
		for i := range tw {
			var s [4]int
			for b := y + j*h/th; b < max(y+(j+1)*h/th, y+j*h/th+1); b++ {
				for a := x + i*w/tw; a < max(x+(i+1)*w/tw, x+i*w/tw+1); a++ {
					v := c.P[b*c.W+a]
					s[0], s[1], s[2], s[3] = s[0]+int(v&255), s[1]+int(v>>8&255), s[2]+int(v>>16&255), s[3]+1
				}
			}
			o.P[j*tw+i] = uint32(s[0]/s[3]) | uint32(s[1]/s[3])<<8 | uint32(s[2]/s[3])<<16
		}
	}
	return o
}

// thumbOf keeps small versions of a print.
func (g *Game) thumbOf(p *px.Canvas, name string, w, h int) *px.Canvas {
	if p == nil {
		return nil
	}
	q := &g.prints
	key := name + "/" + num(w) + "x" + num(h)
	if t := q.thumbs[key]; t != nil {
		return t
	}
	if q.thumbs == nil || len(q.thumbs) > 200 {
		q.thumbs = map[string]*px.Canvas{}
	}
	t := shrink(p, 0, 0, p.W, p.H, w, h)
	q.thumbs[key] = t
	return t
}

// paste copies a small canvas onto the screen.
func (g *Game) paste(t *px.Canvas, x, y int) {
	c := g.C
	for j := max(0, c.Y0-y); j < min(t.H, c.Y1-y); j++ {
		a, b := max(0, c.X0-x), min(t.W, c.X1-x)
		if a < b {
			copy(c.P[(y+j)*c.W+x+a:(y+j)*c.W+x+b], t.P[j*t.W+a:j*t.W+b])
		}
	}
}

// edgeThumb shows a frame round a small landscape.
func (g *Game) edgeThumb(i int) *px.Canvas {
	key := "edge" + num(i) + pick("e", "c")
	if t := g.prints.thumbs[key]; t != nil {
		return t
	}
	c := px.NewCanvas(228, 228)
	c.Rect(0, 0, 228, 140, px.Sea[6])
	c.Rect(0, 140, 228, 88, px.Green[4])
	c.Disc(160, 60, 18, 18, px.Gold[5])
	was := g.C
	g.C = c
	edges[i].F(g, 0, 0, 228, 228, &Snap{Note: pick("A good day.", "好天气。"), Where: pick("Lake", "湖边"), Min: 725})
	g.C = was
	return g.thumbOf(c, key, 44, 44)
}

// ---- the shutter

func (l *lens) shoot(g *Game) {
	p := px.NewCanvas(l.fw, lensH)
	for y := range lensH {
		copy(p.P[y*l.fw:(y+1)*l.fw], g.C.P[(l.fy+y)*W+l.fx:])
	}
	l.keep(g, p)
	g.flash = 150
	g.Sound("shutter")
	l.print, l.printT = p, 150
}

// alone takes the picture that he takes of himself while nobody steers: from what is on the screen.
func (l *lens) alone(g *Game) {
	w := l.w
	x, y := w.hero.Px()
	l.fw, l.zoom = l.width(), 1
	l.fx = clamp(g.view.SX(x)*2-l.fw/2, 0, W-l.fw)
	l.fy = clamp(g.view.SY(y)*2-lensH*2/3, 0, H-lensH)
	l.snap = l.look(g)
	p := px.NewCanvas(l.fw, lensH)
	for j := range lensH {
		copy(p.P[j*l.fw:(j+1)*l.fw], g.C.P[(l.fy+j)*W+l.fx:])
	}
	l.develop(g, p, 0, 0)
	l.keep(g, p)
	g.flash = 120
}

// keep puts a print into the album and writes down what is on it.
func (l *lens) keep(g *Game, p *px.Canvas) {
	w, s := l.w, l.snap
	for i := range p.P {
		p.P[i] &= 0xFFFFFF
	}
	w.Photos++
	name := "clawd_" + w.Clock.Wall().file() + "_" + num(w.Photos)
	if w.Snaps == nil {
		w.Snaps = map[string]*Snap{}
	}
	w.Album = append(w.Album, name)
	w.Snaps[name] = s
	g.prints.put(name, p)
	g.Shots = append(g.Shots, Postcard{name, p})
	w.add("photo", 1, 0)
	w.find("photo", 0)
	w.feel(0, 0, 12)
	n, news := 0, ""
	for _, t := range s.Tags {
		if m := motifOf(t); m != nil && w.Flags["motif:"+t] == 0 {
			w.Flags["motif:"+t] = w.Clock.Day() + 1
			w.gain(3)
			if n++; n < 4 {
				if n > 1 {
					news += pick(", ", "、")
				}
				news += m.Name.String()
			}
		}
	}
	if n > 0 && w.steered() { // all of them on one slip
		g.Toast("camera", pick("New motifs: ", "新题材：")+news)
	}
	if q := w.theme(); q != nil && w.Flags[w.themeKey()] == 0 && q.fits(s) && w.steered() {
		g.Toast("photo", pick("This fits the theme of the week! Take it to the notice board.", "这张符合本周题目！可以拿去公告栏。"))
	}
	if len(w.Album) > 400 { // the oldest that nobody loves goes
		if i := slices.IndexFunc(w.Album, func(s string) bool { q := w.Snaps[s]; return q == nil || !q.Star }); i >= 0 {
			delete(w.Snaps, w.Album[i])
			w.Album = slices.Delete(w.Album, i, i+1)
		}
	}
}
