package snd

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// An effect is a line of text: layers with ; between them, each a wave with its measures.
//
//	coin: tri f=1319 n=.05 v=.5 ; pul f=1760 at=.06 d=.12 v=.4 duty=.25
//
// Waves: sin tri saw pul noise, or @box, @bell ... for a note of an instrument (then f is not in hertz but note=76).
// Measures with commas change over the length of the layer, in even steps: f=400,900,500.
//	at    when it begins      n     how long it is, in seconds     a   the first moments, in which it grows
//	d     how fast it dies    v     how loud                       f   hertz
//	s     with f=a,b: how fast it falls from a to b (seconds)      vib semitones/times a second
//	am    depth/times a second   duty of the pulse     fm ratio/depth   sh  hold every sample for so many (rough)
//	lp hp bp  filters, q how narrow     vow  vowels a e i o u, size  how small the mouth is
//	x     times/seconds between them/semitones up each time/how loud each time
//	pan   left -1, right 1
// Words for the whole sound: rnd=semitones by which it differs every time, rev=how much of the room, gain, duck=how far the music steps back.

type curve []float32

func (c curve) at(t float32) float32 {
	if len(c) == 1 || t <= 0 {
		return c[0]
	}
	t *= float32(len(c) - 1)
	i := int(t)
	if i >= len(c)-1 {
		return c[len(c)-1]
	}
	return c[i] + (c[i+1]-c[i])*(t-float32(i))
}

// tone is the same for frequencies: it moves in equal intervals.
func (c curve) tone(t float32) float32 {
	if len(c) == 1 || t <= 0 {
		return c[0]
	}
	t *= float32(len(c) - 1)
	i := int(t)
	if i >= len(c)-1 {
		return c[len(c)-1]
	}
	a, b := c[i], c[i+1]
	return a * float32(math.Exp2(math.Log2(float64(b/a))*float64(t-float32(i))))
}

type layer struct {
	w                wave
	p                *patch // a note of an instrument instead
	note             float32
	at, n, a, d      float32
	v, f, lp, hp, bp curve
	s                float32
	vib, vibR        float32
	am, amR          float32
	fm, fmI          float32
	duty, q          float32
	hold             int
	vow              string
	size             float32
	times            int
	gap, up, more    float32
	pan              float32
}

type sound struct {
	name   string
	layers []layer
	rnd    float32
	rev    float32
	gain   float32
	duck   float32 // by how much the music steps back while it sounds
	long   float32
}

func curveOf(where, s string) (c curve) {
	for _, q := range strings.Split(s, ",") {
		c = append(c, number(where, q))
	}
	return
}

func pair(where, s string) (a, b float32) {
	x, y, ok := strings.Cut(s, "/")
	a = number(where, x)
	if ok {
		b = number(where, y)
	}
	return
}

func soundOf(name, src string) *sound {
	where := "sound " + name
	s := &sound{name: name, rnd: 0.25, gain: 1}
	for _, l := range strings.Split(src, ";") {
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		q := layer{a: 0.001, duty: 0.5, q: 0.8, times: 1, more: 1, size: 1, v: curve{0.5}, f: curve{440}, note: 60}
		waves := map[string]wave{"sin": wSine, "tri": wTri, "saw": wSaw, "pul": wPulse, "noise": wNoise}
		if f[0][0] == '@' {
			if q.p = patches[f[0][1:]]; q.p == nil {
				bug(where, "no instrument %s", f[0])
			}
		} else if w, ok := waves[f[0]]; ok {
			q.w = w
		} else {
			bug(where, "no wave %q", f[0])
		}
		for k, v := range options(f[1:]) {
			switch k {
			case "at":
				q.at = number(where, v)
			case "n":
				q.n = number(where, v)
			case "a":
				q.a = number(where, v)
			case "d":
				q.d = number(where, v)
			case "v":
				q.v = curveOf(where, v)
			case "f":
				q.f = curveOf(where, v)
			case "note":
				q.note = number(where, v)
			case "lp":
				q.lp = curveOf(where, v)
			case "hp":
				q.hp = curveOf(where, v)
			case "bp":
				q.bp = curveOf(where, v)
			case "s":
				q.s = number(where, v)
			case "vib":
				q.vib, q.vibR = pair(where, v)
			case "am":
				q.am, q.amR = pair(where, v)
			case "fm":
				q.fm, q.fmI = pair(where, v)
			case "duty":
				q.duty = number(where, v)
			case "q":
				q.q = number(where, v)
			case "sh":
				q.hold = int(number(where, v))
			case "vow":
				q.vow = v
			case "size":
				q.size = number(where, v)
			case "x":
				l := strings.Split(v, "/")
				q.times, _ = strconv.Atoi(l[0])
				for i, p := range []*float32{&q.gap, &q.up, &q.more} {
					if i+1 < len(l) {
						*p = number(where, l[i+1])
					}
				}
			case "pan":
				q.pan = number(where, v)
			case "rnd":
				s.rnd = number(where, v)
			case "rev":
				s.rev = number(where, v)
			case "gain":
				s.gain = number(where, v)
			case "duck":
				s.duck = number(where, v)
			default:
				bug(where, "what is %q", k)
			}
		}
		if q.n == 0 {
			q.n = 0.3
			if q.d > 0 {
				q.n = q.a + q.d*6
			}
		}
		s.long = max(s.long, q.at+q.n+float32(q.times-1)*q.gap)
		s.layers = append(s.layers, q)
	}
	return s
}

// vowels: where the mouth lets the voice through.
var vowels = map[byte][3]float32{'a': {760, 1180, 2500}, 'e': {460, 1900, 2600}, 'i': {290, 2250, 3000}, 'o': {470, 860, 2500}, 'u': {320, 760, 2300}, 'n': {260, 1100, 2100}, 'm': {240, 900, 2000}}

// stroke is a layer that sounds.
type stroke struct {
	l       *layer
	up, vel float32 // factor of the frequency, loudness
	start   int     // samples until it begins
	age     int
	ph, mo  float32
	last    float32
	f       [4]filter
	d       dice
	keep    float32
	left    int
	dead    bool
}

// hit is an effect that sounds.
type hit struct {
	s           *sound
	l           []stroke
	notes       []*voice
	when        []int
	vel, pan    float32
	rev         float32
	age         int
	music, dead bool
	key         string
}

// strike begins an effect.
func strike(s *sound, vel, pan, up float32, seed uint32) *hit {
	h := &hit{s: s, vel: vel * s.gain, pan: pan, rev: s.rev}
	d := dice(seed*2654435761 + 7)
	turn := up + s.rnd*d.white()
	for i := range s.layers {
		q := &s.layers[i]
		v := float32(1)
		for k := range q.times {
			semi := turn + q.up*float32(k)
			at := int((q.at + float32(k)*q.gap) * Rate)
			if q.p != nil {
				n := &voice{}
				n.start(q.p, q.note+semi, q.v[0]*v, q.pan, int(q.n*Rate), d.bits())
				n.f, n.g = filter{}, filter{}
				h.notes, h.when = append(h.notes, n), append(h.when, at)
			} else {
				h.l = append(h.l, stroke{l: q, up: float32(math.Exp2(float64(semi) / 12)), vel: v, start: at, d: dice(d.bits())})
			}
			v *= q.more
		}
	}
	return h
}

func (h *hit) render(l, r *[block]float32) {
	h.dead = true
	var a, b [block]float32
	for i := range h.l {
		q := &h.l[i]
		if q.dead {
			continue
		}
		h.dead = false
		if q.start >= block {
			q.start -= block
			continue
		}
		q.render(&a, &b)
	}
	for i, n := range h.notes {
		if n.dead {
			continue
		}
		h.dead = false
		if h.when[i] >= block {
			h.when[i] -= block
			continue
		}
		n.render(&a, &b)
	}
	gl, gr := pans(h.pan)
	gl, gr = gl*h.vel*1.18, gr*h.vel*1.18
	for k := range a {
		l[k] += a[k] * gl
		r[k] += b[k] * gr
	}
	h.age += block
}

func (q *stroke) render(l, r *[block]float32) {
	p := q.l
	n := int(p.n * Rate)
	at := func(age int) (v float32) { // how loud it is then
		t := float32(age) / Rate
		if age >= n {
			return 0
		}
		v = p.v.at(t/p.n) * q.vel
		if p.d > 0 && t > p.a {
			v *= float32(math.Exp(-float64((t - p.a) / p.d)))
		}
		if t < p.a {
			v *= t / p.a
		}
		if left := n - age; left < 240 {
			v *= float32(left) / 240
		}
		return
	}
	from := q.start
	q.start = 0
	t := float32(q.age) / Rate
	x := t / p.n
	f := p.f.tone(x)
	if p.s > 0 && len(p.f) == 2 {
		f = p.f[1] + (p.f[0]-p.f[1])*float32(math.Exp(-float64(t/p.s)))
	}
	f *= q.up
	if p.vib != 0 {
		f *= float32(math.Exp2(float64(p.vib*sine(t*p.vibR)) / 12))
	}
	d := min(f/Rate, 0.45)
	g := at(q.age)
	dg := (at(q.age+block) - g) / block
	if p.am != 0 {
		k0, k1 := 1-p.am*(0.5+0.5*sine(t*p.amR)), 1-p.am*(0.5+0.5*sine((t+block/Rate)*p.amR))
		dg = (at(q.age+block)*k1 - g*k0) / block
		g *= k0
	}
	var buf [block]float32
	hold := max(p.hold, 1)
	for k := from; k < block; k++ {
		if q.left--; q.left <= 0 || hold == 1 {
			q.left = hold
			ph := q.ph
			if p.fm > 0 {
				ph += p.fmI * sine(q.mo) / 6.283
				ph -= float32(math.Floor(float64(ph)))
			}
			if p.w == wNoise {
				q.keep = q.d.white()
			} else {
				q.keep = osc(p.w, ph, min(d*float32(hold), 0.4), p.duty)
			}
		}
		if q.ph += d; q.ph >= 1 {
			q.ph--
		}
		if q.mo += d * p.fm; q.mo >= 1 {
			q.mo -= float32(int32(q.mo))
		}
		buf[k] = q.keep
	}
	up := float32(math.Sqrt(float64(q.up)))
	if p.lp != nil {
		q.f[0].set(p.lp.tone(x)*up, p.q)
		for k := range buf {
			buf[k] = q.f[0].low(buf[k])
		}
	}
	if p.hp != nil {
		q.f[1].set(p.hp.tone(x)*up, 0.75)
		for k := range buf {
			_, _, buf[k] = q.f[1].run(buf[k])
		}
	}
	if p.bp != nil {
		q.f[2].set(p.bp.tone(x)*up, p.q)
		for k := range buf {
			_, b, _ := q.f[2].run(buf[k])
			buf[k] = b * q.f[2].k * 1.4
		}
	}
	if p.vow != "" {
		z := x * float32(len(p.vow)-1)
		i := min(int(z), len(p.vow)-1)
		j := min(i+1, len(p.vow)-1)
		a, b := vowels[p.vow[i]], vowels[p.vow[j]]
		m := z - float32(i)
		var sum [block]float32
		for w, loud := range [3]float32{1, 0.6, 0.28} {
			q.f[w].set((a[w]+(b[w]-a[w])*m)*p.size, 5)
			for k := range buf {
				_, y, _ := q.f[w].run(buf[k])
				sum[k] += y * loud * q.f[w].k * 2.6
			}
		}
		buf = sum
	}
	gl, gr := pans(p.pan)
	for k := range buf {
		y := buf[k] * g
		g += dg
		l[k] += y * gl
		r[k] += y * gr
	}
	if q.age += block - from; q.age >= n {
		q.dead = true
	}
}

// drums and sounds are filled from their tables.
var drums, sounds = map[string]*sound{}, map[string]*sound{}

func table(src string, m map[string]*sound) {
	for _, l := range strings.Split(src, "\n") {
		if i := strings.Index(l, "//"); i >= 0 {
			l = l[:i]
		}
		name, src, ok := strings.Cut(l, ":")
		if !ok {
			if strings.TrimSpace(l) != "" {
				panic(fmt.Sprintf("what is %q", l))
			}
			continue
		}
		name = strings.TrimSpace(name)
		if m[name] != nil {
			panic("two sounds " + name)
		}
		m[name] = soundOf(name, src)
	}
}

func init() {
	table(drumTable, drums)
	table(soundTable, sounds)
}
