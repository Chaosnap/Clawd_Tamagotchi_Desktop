package snd

// The room around the instruments: an echo that dies away in many small steps, a chorus that makes one voice into three, and an echo in time with the beat.

type room struct {
	line  [8][]float32
	at    [8]int
	damp  [8]float32
	keep  [8]float32
	soft  float32
	in    [4][]float32
	inAt  [4]int
	pre   []float32
	preAt int
	turn  float32
	t60   float32
}

var roomSizes = [8]int{1423, 1789, 2129, 2477, 2819, 3253, 3607, 4019}
var roomDoors = [4]int{229, 173, 613, 447}

func newRoom() *room {
	r := &room{pre: make([]float32, 1440)}
	for i, n := range roomSizes {
		r.line[i] = make([]float32, n+40)
	}
	for i, n := range roomDoors {
		r.in[i] = make([]float32, n)
	}
	r.set(1.8, 0.35)
	return r
}

// set: how many seconds it rings, and how quickly the high tones are lost.
func (r *room) set(t60, soft float32) {
	r.t60, r.soft = t60, soft
	for i, n := range roomSizes {
		r.keep[i] = db(-60 * float32(n) / (t60 * Rate))
	}
}

func (r *room) run(in *[block]float32, l, o *[block]float32, level float32) {
	r.turn += block * 0.31 / Rate
	if r.turn > 1 {
		r.turn--
	}
	sway := [2]float32{12 + 11*sine(r.turn), 12 + 11*sine(r.turn+0.37)}
	for k := range in {
		x := r.pre[r.preAt]
		r.pre[r.preAt] = in[k] + 1e-18
		if r.preAt++; r.preAt == len(r.pre) {
			r.preAt = 0
		}
		for i := range r.in { // it is broken up at the walls that are near
			b, j := r.in[i], r.inAt[i]
			d := b[j]
			y := x - 0.62*d
			b[j] = y
			x = d + 0.62*y
			if j++; j == len(b) {
				j = 0
			}
			r.inAt[i] = j
		}
		var v [8]float32
		sum := float32(0)
		for i := range r.line {
			b := r.line[i]
			n, j := roomSizes[i], r.at[i]
			q := j - n
			if q < 0 {
				q += len(b)
			}
			y := b[q]
			if i < 2 { // two of them move a little, so that nothing rings like a tin
				f := sway[i]
				w := int(f)
				f -= float32(w)
				p := j - n + 24 - w
				if p < 0 {
					p += len(b)
				} else if p >= len(b) {
					p -= len(b)
				}
				p1 := p - 1
				if p1 < 0 {
					p1 += len(b)
				}
				y = b[p]*(1-f) + b[p1]*f
			}
			r.damp[i] += (y - r.damp[i]) * (1 - r.soft)
			v[i] = r.damp[i] * r.keep[i]
			sum += v[i]
		}
		sum *= 0.25
		for i := range r.line {
			b := r.line[i]
			b[r.at[i]] = v[i] - sum + x*0.5
			if r.at[i]++; r.at[i] == len(b) {
				r.at[i] = 0
			}
		}
		l[k] += (v[0] - v[2] + v[4] - v[6]) * level
		o[k] += (v[1] - v[3] + v[5] - v[7]) * level
	}
}

type chorus struct {
	buf [2048]float32
	at  int
	t   float32
}

func (c *chorus) run(in, l, r *[block]float32) {
	c.t += block * 0.55 / Rate
	if c.t > 1 {
		c.t--
	}
	var tap [3]float32
	var next [3]float32
	for i := range tap {
		tap[i] = 520 + 190*sine(c.t+float32(i)*0.333)
		next[i] = 520 + 190*sine(c.t+block*0.55/Rate+float32(i)*0.333)
	}
	for k := range in {
		c.buf[c.at&2047] = in[k]
		var y [3]float32
		for i := range tap {
			d := tap[i] + (next[i]-tap[i])*float32(k)/block
			n := int(d)
			f := d - float32(n)
			a, b := c.buf[(c.at-n)&2047], c.buf[(c.at-n-1)&2047]
			y[i] = a + (b-a)*f
		}
		c.at++
		l[k] += y[0]*0.6 + y[2]*0.35
		r[k] += y[1]*0.6 + y[2]*0.35
	}
}

type echo struct {
	l, r   []float32
	at, n  int
	fl, fr float32
	back   float32
}

func newEcho() *echo {
	return &echo{l: make([]float32, Rate), r: make([]float32, Rate), n: Rate / 3, back: 0.38}
}

func (e *echo) run(in, l, r *[block]float32) {
	for k := range in {
		p := e.at - e.n
		if p < 0 {
			p += len(e.l)
		}
		a, b := e.l[p], e.r[p]
		e.fl += (a - e.fl) * 0.42
		e.fr += (b - e.fr) * 0.42
		e.l[e.at] = in[k] + e.fr*e.back + 1e-18
		e.r[e.at] = e.fl
		if e.at++; e.at == len(e.l) {
			e.at = 0
		}
		l[k] += a
		r[k] += b
	}
}
