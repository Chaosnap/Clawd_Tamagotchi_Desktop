package snd

import "math"

// Four ways to make a note: something is struck, something is plucked, something is blown, or waves go through a filter.

type kind uint8

const (
	struck kind = iota
	plucked
	blown
	waves
)

// partial is one of the tones of a struck thing. It may be bent by a second one, which makes it brighter for a moment.
type partial struct {
	at    float32 // times the note
	level float32
	tau   float32 // seconds until a third is left, for middle c
	mod   float32 // the second one: times the note
	index float32
	soon  float32 // and in how many seconds that is over
}

type tone struct {
	w     wave
	semi  float32
	level float32
	pan   float32 // -1..1
	duty  float32
}

// patch is an instrument.
type patch struct {
	kind kind
	gain float32
	oct  int // the octave in which it likes to play, compared with what is written

	part []partial // struck
	ring float32   // seconds in which it is silent after the key was let go; 0: it rings on
	trem float32   // how much the loudness goes up and down
	hard float32   // how much louder means brighter

	bright, t60, pos float32 // plucked: how bright, how long, where it is plucked
	bend             float32 // semitones by which it begins too high

	tone          []tone // waves
	cut, q, track float32
	open, close   float32 // the filter opens by so many octaves, and closes again in so many seconds
	pwm           float32

	a, d, s, r           float32 // how it begins, sinks, stays, ends
	vib, rate, wait      float32 // semitones, times a second, seconds until it begins
	breath               float32
	harm                 [4]float32 // blown: the second, third, fourth, fifth tone
	rev, cho, del, noise float32    // what goes into the room, the chorus, the echo; the noise of the key
}

const parts = 6

type voice struct {
	p         *patch
	note, to  float32 // to: where it glides
	vel, pan  float32 // how hard it is played: that changes its colour
	mul       float32 // how loud the track is: that does not
	age, len  int
	level     float32 // of the envelope at the end of the last block
	loud      float32 // and what came out of it, with everything that makes it louder or softer
	off       float32 // the level at which it was let go
	gone      int     // samples since then
	ph, mo    [parts]float32
	amp, idx  [parts]float32
	af, mf    [parts]float32
	f, g      filter
	line      []float32
	n         int
	x1, y1    float32
	z1, c, lp float32
	fb        float32
	d         dice
	lfo       float32
	rev, cho  float32
	del       float32
	bend      float32 // semitones by which everything wavers, as on an old tape
	dead      bool
}

func (v *voice) start(p *patch, note, vel, pan float32, long int, seed uint32) {
	line := v.line
	*v = voice{p: p, note: note, to: note, vel: vel, mul: 1, pan: pan, len: long, d: dice(seed*2654435761 + 12345), line: line, rev: p.rev, cho: p.cho, del: p.del}
	v.lfo = v.d.unit()
	high := float32(math.Exp2(float64(60-note) / 22)) // high notes are short
	switch p.kind {
	case struck:
		bright := 1 + p.hard*(vel-0.7)*2
		for i, q := range p.part {
			v.amp[i], v.af[i] = q.level, fall(q.tau*high)
			v.idx[i], v.mf[i] = max(0, q.index*bright)/(2*math.Pi), fall(q.soon*min(high, 1.6))
			v.ph[i] = 0
		}
	case plucked:
		v.pluck(high)
	default:
		for i := range v.ph {
			v.ph[i] = v.d.unit()
		}
		if p.kind == waves && len(p.tone) == 1 {
			v.ph[0] = 0
		}
	}
}

// pluck fills the string with noise: how it is bent at the beginning.
func (v *voice) pluck(high float32) {
	p := v.p
	f := hz(v.note)
	soft := 0.5 - 0.5*p.bright // how much of the neighbour goes into every sample of the string
	whole := Rate/f - soft
	v.n = int(whole - 0.3)
	frac := whole - float32(v.n)
	v.c = (1 - frac) / (1 + frac)
	v.lp = soft
	v.fb = float32(math.Pow(10, -3/float64(f*p.t60*min(high, 2))))
	if cap(v.line) < v.n {
		v.line = make([]float32, v.n+64)
	}
	v.line = v.line[:v.n]
	var lp filter
	lp.set(min(f*(3+p.bright*22)*(0.4+v.vel), 15000), 0.7)
	sum := float32(0)
	for i := range v.line {
		v.line[i] = lp.low(v.d.white())
		sum += v.line[i]
	}
	sum /= float32(v.n)
	k := max(1, int(p.pos*float32(v.n)))
	most := float32(0.01)
	old := append([]float32(nil), v.line...)
	for i := range v.line { // where it is plucked there is no knot
		v.line[i] = old[i] - sum
		if i >= k {
			v.line[i] -= (old[i-k] - sum) * 0.8
		}
		most = max(most, v.line[i], -v.line[i])
	}
	for i := range v.line {
		v.line[i] /= most
	}
	v.age = 0
}

// envelope gives the level at an age, for everything that is held.
func (v *voice) envelope(age int) float32 {
	p := v.p
	t := float32(age) / Rate
	if t < p.a {
		x := t / p.a
		return x * (2 - x)
	}
	if p.d <= 0 {
		return max(p.s, 0)
	}
	return p.s + (1-p.s)*float32(math.Exp(-float64((t-p.a)/p.d)))
}

// render adds one block to the left and the right.
func (v *voice) render(l, r *[block]float32) {
	p := v.p
	held := v.age < v.len
	next := v.age + block
	var to float32
	switch {
	case p.kind == struck || p.kind == plucked:
		to = 1
		if p.a > 0 {
			to = min(1, float32(next)/Rate/p.a)
		}
		if !held && p.ring > 0 {
			v.gone += block
			to *= float32(math.Exp(-float64(v.gone) / float64(p.ring*Rate)))
			if to < 0.002 {
				v.dead = true
			}
		}
	case held:
		to = v.envelope(next)
		v.off = to
	default:
		v.gone += block
		to = v.off * float32(math.Exp(-float64(v.gone)/float64(p.r*Rate)))
		if to < 0.001 {
			v.dead = true
		}
	}
	if v.dead {
		to = 0
	}
	v.level = to
	g := v.vel * v.vel * p.gain * v.mul
	if p.kind == blown || p.kind == waves {
		g = v.vel * p.gain * v.mul
	}
	v.lfo += p.rate * block / Rate
	if v.lfo > 1 {
		v.lfo--
	}
	sway := sine(v.lfo)
	if p.trem > 0 {
		g *= 1 - p.trem*(0.5+0.5*sway)
	}
	if d := v.to - v.note; d != 0 { // it glides
		if v.note += d * 0.06; d < 0.02 && d > -0.02 {
			v.note = v.to
		}
	}
	note := v.note + v.bend
	if p.vib > 0 {
		if t := float32(v.age)/Rate - p.wait; t > 0 {
			note += p.vib * sway * min(1, t*2.5)
		}
	}
	a := v.loud
	da := (to*g - a) / block
	if v.loud = to * g; v.age == 0 && p.a <= 0 { // what is struck is there at once
		a, da = v.loud, 0
	}
	gl, gr := pans(v.pan)
	switch p.kind {
	case struck:
		v.strike(l, r, hz(note)/Rate, a, da, gl, gr)
	case plucked:
		v.string(l, r, a, da, gl, gr)
	case blown:
		v.blow(l, r, hz(note)/Rate, a, da, gl, gr)
	case waves:
		v.wave(l, r, note, a, da, gl, gr)
	}
	v.age = next
}

// pans gives the shares of left and right.
func pans(p float32) (l, r float32) {
	p = (min(max(p, -1), 1) + 1) / 8
	return sine(0.25-p) * 1.2, sine(p) * 1.2
}

func (v *voice) strike(l, r *[block]float32, f, a, da, gl, gr float32) {
	var out [block]float32
	loud := float32(0)
	for i, q := range v.p.part {
		s := v.amp[i]
		if s < 0.0004 {
			continue
		}
		loud = max(loud, s)
		e := s * v.af[i]
		ds := (e - s) / block
		x, ph, dp := v.idx[i], v.ph[i], f*q.at
		if dp > 0.42 {
			v.amp[i] = 0
			continue
		}
		if x > 0.002 {
			dx := (x*v.mf[i] - x) / block
			mp, dm := v.mo[i], f*q.mod
			for k := range out {
				out[k] += s * sine(ph+x*sine(mp))
				ph += dp
				mp += dm
				s += ds
				x += dx
			}
			v.mo[i] = mp - float32(int32(mp))
			v.idx[i] = x
		} else {
			for k := range out {
				out[k] += s * sine(ph)
				ph += dp
				s += ds
			}
		}
		v.ph[i] = ph - float32(int32(ph))
		v.amp[i] = e
	}
	if loud == 0 {
		v.dead = true
	}
	if v.p.noise > 0 && v.age < 1200 { // the mallet itself
		n := v.p.noise * (1 - float32(v.age)/1200)
		for k := range out {
			v.x1 += (v.d.white() - v.x1) * 0.35
			out[k] += v.x1 * n * n
		}
	}
	for k, x := range out {
		x *= a
		a += da
		l[k] += x * gl
		r[k] += x * gr
	}
}

func (v *voice) string(l, r *[block]float32, a, da, gl, gr float32) {
	n, at := v.n, 0
	if n < 2 {
		v.dead = true
		return
	}
	at = v.gone0()
	most := float32(0)
	for k := range l {
		x := v.line[at]
		y := (1-v.lp)*x + v.lp*v.x1
		v.x1 = x
		z := v.c*y + v.y1 - v.c*v.z1
		v.y1, v.z1 = y, z
		v.line[at] = z * v.fb
		if at++; at == n {
			at = 0
		}
		most = max(most, z, -z)
		o := z * a
		a += da
		l[k] += o * gl
		r[k] += o * gr
	}
	v.mo[0] = float32(at)
	if most < 0.0006 && v.age > 4000 {
		v.dead = true
	}
}

// gone0: where on the string the next sample is.
func (v *voice) gone0() int { return int(v.mo[0]) }

func (v *voice) blow(l, r *[block]float32, f, a, da, gl, gr float32) {
	p, ph := v.p, v.ph[0]
	if v.age == 0 {
		v.f.set(min(f*Rate*2.2, 9000), 1.4)
	}
	soft := 0.55 + 0.6*v.vel
	chiff := p.breath * (1 + 3*max(0, 1-float32(v.age)/3600))
	for k := range l {
		x := sine(ph)
		for i, h := range p.harm {
			if h > 0 {
				x += h * soft * sine(ph*float32(i+2))
			}
		}
		_, b, _ := v.f.run(v.d.white())
		x = (x + b*chiff) * a
		a += da
		ph += f
		l[k] += x * gl
		r[k] += x * gr
	}
	v.ph[0] = ph - float32(int32(ph))
}

func (v *voice) wave(l, r *[block]float32, note, a, da, gl, gr float32) {
	p := v.p
	t := float32(v.age) / Rate
	cut := p.cut * float32(math.Exp2(float64(p.track*(note-60)/12)))
	if p.open > 0 {
		cut *= float32(math.Exp2(float64(p.open * v.vel * float32(math.Exp(-float64(t/max(p.close, 0.001)))))))
	}
	v.f.set(cut, p.q)
	v.g.set(cut, p.q)
	var ol, or [block]float32
	for i := range p.tone {
		q := &p.tone[i]
		ph, d := v.ph[i], hz(note+q.semi)/Rate
		if d > 0.4 {
			continue
		}
		tl, tr := pans(q.pan)
		tl, tr = tl*q.level, tr*q.level
		duty := q.duty
		if duty == 0 {
			duty = 0.5
		}
		if p.pwm > 0 {
			duty += p.pwm * sine(v.lfo+float32(i)*0.3)
		}
		if q.w == wNoise {
			for k := range ol {
				x := v.d.white()
				ol[k] += x * tl
				or[k] += v.d.white() * tr
			}
			continue
		}
		for k := range ol {
			x := osc(q.w, ph, d, duty)
			ol[k] += x * tl
			or[k] += x * tr
			if ph += d; ph >= 1 {
				ph--
			}
		}
		v.ph[i] = ph
	}
	for k := range ol {
		x, y := v.f.low(ol[k]), v.g.low(or[k])
		l[k] += x * a * gl
		r[k] += y * a * gr
		a += da
	}
}
