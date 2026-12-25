package game

import (
	"math"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The word over the title, and the choices below it. The letters come one after the other when it has got light; the A has eyes in the
// place of its bar, and looks about. Whoever pushes a letter hears its note.

const (
	wordY, wordH = 34, 52
	taglineY     = 91
	choiceY      = 315
	wordNight    = 0x200808 // what lies behind words: a very dark blue
)

var (
	wordParts = [5]string{"j_word_c", "j_word_l", "j_word_a", "j_word_w", "j_word_d"}
	wordGaps  = [5]int{15, 10, 9, 16, 0} // the room behind each of them
	wordNotes = [5]int{0, 4, 7, 9, 12}
	wordCream = px.RGB(255, 247, 230)
)

type word struct {
	t   int    // ticks since the first letter began to come; 0: not yet
	hop [5]int // ticks for which a letter goes on hopping
}

// TourNew is a point on "new world" when there is no world yet; the check of a package clicks on it.
var TourNew = [2]int{240, choiceY + 6}

// menuAt is the tick of the word in which the choices come.
const menuAt = 62

func (d *word) draw(g *Game, on bool) {
	c, in := g.C, g.In
	wide := 0
	for i, n := range wordParts {
		wide += px.Get(n).F[0].W + wordGaps[i]
	}
	x := (W - wide) / 2
	for i, n := range wordParts {
		s := px.Get(n)
		f, at := s.F[0], x
		x += f.W + wordGaps[i]
		k := d.t - i*8
		if k <= 0 {
			continue
		}
		if k == 1 {
			g.Snd.Play("pluck"+num(wordNotes[i]), 70, i*24-48)
		}
		y := wordY
		if k < 26 { // it rises into its place
			y += (26 - k) * (26 - k) * 12 / 676
		}
		if d.hop[i] > 0 {
			d.hop[i]--
			y -= d.hop[i] * (20 - d.hop[i]) / 10
		} else if on && d.t > menuAt && in.MHit&1 != 0 && in.in(at-6, wordY-8, f.W+12, wordH+14) {
			d.hop[i] = 20
			g.Snd.Play("pluck"+num(wordNotes[i]), 90, i*24-48)
		}
		a := min(k*12, 256)
		col := px.Mix(px.RGB(255, 188, 112), wordCream, min(k*4, 256)) // still warm from the fire
		var eyes [2]int
		open := false
		if len(s.F) > 2 {
			f = s.F[1]
			if t := d.t % 290; t > 6 && (t < 14 || t > 20) {
				f, open, eyes = s.F[2], true, d.looks(g, at)
			}
		}
		put := func(dx, dy int, v uint32, a int) {
			o := px.Opt{Tint: v, TintA: 256, Alpha: a}
			if a >= 256 {
				o.Alpha = 0
			}
			c.Draw(f, at+dx, y+dy, o)
			if open {
				for _, ex := range [2]int{15, 24} {
					c.Glaze(at+dx+ex+eyes[0], y+dy+31+eyes[1], 5, 6, v, a)
				}
			}
		}
		for _, q := range [4][3]int{{0, 2, 128}, {0, 1, 128}, {1, 2, 76}, {-1, 2, 76}} {
			put(q[0], q[1], wordNight, a*q[2]>>8)
		}
		put(0, 0, col, a)
	}
	if k := d.t - 40; k > 0 {
		d.tagline(c, k)
	}
}

// looks: where the eyes of the A look, one pixel to each side: at the mouse, or at what goes on below.
func (d *word) looks(g *Game, x int) [2]int {
	if g.ui.mouse && g.In.MIn {
		dx, dy := g.In.MX-x-27, g.In.MY-wordY-34
		return [2]int{b2i(dx > 30) - b2i(dx < -30), b2i(dy > 24) - b2i(dy < -24)}
	}
	return [4][2]int{{0, 1}, {1, 1}, {0, 0}, {-1, 1}}[d.t/170&3]
}

// tagline stands between two lines that get lost to the sides.
func (d *word) tagline(c *px.Canvas, k int) {
	const s = "TAMAGOTCHI"
	f := px.Text12
	wide := f.Spread(s, 8)
	x := (W - wide) / 2
	f.Ink(c, x, taglineY, s, wordCream, wordNight, 8, min(k*9, 240))
	for i := range min(k*3, 74) {
		a := int(192 * math.Pow(1-float64(i)/74, .8))
		c.Glaze(x-16-i, taglineY+8, 1, 1, wordCream, a)
		c.Glaze(x+wide+15+i, taglineY+8, 1, 1, wordCream, a)
	}
}

// choices writes the lines of the menu beside each other. A bar of light glides to the one that is chosen. age: ticks since they began to
// come in.
func (t *title) choices(g *Game, on bool, age int, l []menuLine) (used string) {
	c, u, f := g.C, &g.ui, px.Text12
	var wide [8]int
	sum := 0
	for i, q := range l {
		if wide[i] = f.Spread(q.text, 2); q.small != "" {
			wide[i] += 10 + px.Text10.Width(q.small)
		}
		sum += wide[i]
	}
	gap := clamp((600-sum)/max(len(l)-1, 1), 20, 54)
	x, room := (W-sum-gap*(len(l)-1))/2, min(gap/2, 16)
	u.begin("title"+num(len(l)), on && age > 0)
	for i, q := range l {
		hot, hit := u.Area(q.id, x-room, choiceY-10, wide[i]+2*room, 32)
		u.own()
		if hit {
			used = q.id
		}
		a := clamp((age-i*5)*12, 0, 256)
		col := px.RGB(236, 228, 232)
		if hot || q.id == u.Focused() {
			t.lit(c, x+wide[i]/2, max(46, wide[i]/2+14), a)
			col = px.RGB(255, 252, 240)
		} else {
			a = a * 190 >> 8
		}
		to := f.Ink(c, x, choiceY, q.text, col, wordNight, 2, a)
		if q.small != "" {
			px.Text10.Ink(c, to+10, choiceY+2, q.small, col, wordNight, 0, a*160>>8)
		}
		x += wide[i] + gap
	}
	u.end()
	return
}

// lit is the bar of light under what is chosen.
func (t *title) lit(c *px.Canvas, x, half, a int) {
	to := [2]int{x * 16, half * 16}
	if t.bar[0] == 0 {
		t.bar = [2]int{to[0], 0}
	}
	for i := range to {
		if d := to[i] - t.bar[i]; abs(d) < 24 {
			t.bar[i] = to[i]
		} else {
			t.bar[i] += d / 4
		}
	}
	x, half = t.bar[0]/16, max(t.bar[1]/16, 1)
	warm := px.RGB(255, 186, 104)
	for i := -half; i <= half; i++ {
		v := int(float64(a) * math.Pow(1-math.Abs(float64(i))/float64(half+1), 1.2))
		c.Glaze(x+i, choiceY+18, 1, 1, warm, v)
		c.Glaze(x+i, choiceY+19, 1, 1, warm, v*115>>8)
	}
}
