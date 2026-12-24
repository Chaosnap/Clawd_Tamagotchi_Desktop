// Package snd makes every sound of the game out of numbers: instruments, scores, effects, the weather. Nothing in it was recorded, and
// nothing was taken from anywhere.
package snd

import "math"

// Rate is the number of samples in a second.
const Rate = 48000

// block: what changes slowly is worked out once for so many samples.
const block = 64

var sines [2050]float32

func init() {
	for i := range sines {
		sines[i] = float32(math.Sin(float64(i) * math.Pi / 1024))
	}
}

// sine of a phase that is counted in turns.
func sine(p float32) float32 {
	p -= float32(int32(p))
	if p < 0 {
		p++
	}
	p *= 2048
	i := int32(p)
	return sines[i] + (sines[i+1]-sines[i])*(p-float32(i))
}

// hz gives the frequency of a note; 69 is the a of the tuning fork.
func hz(n float32) float32 { return float32(440 * math.Exp2((float64(n)-69)/12)) }

// fall is the factor for one block of something that dies away with the time constant s, in seconds.
func fall(s float32) float32 {
	if s <= 0 {
		return 0
	}
	return float32(math.Exp(-block / (float64(s) * Rate)))
}

func db(v float32) float32 { return float32(math.Pow(10, float64(v)/20)) }

// dice is a small generator of noise.
type dice uint32

func (d *dice) bits() uint32 {
	x := uint32(*d)
	if x == 0 {
		x = 0x9E3779B9
	}
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	*d = dice(x)
	return x
}

// white gives a number between -1 and 1.
func (d *dice) white() float32 { return float32(int32(d.bits())) / (1 << 31) }

// unit gives a number between 0 and 1.
func (d *dice) unit() float32 { return float32(d.bits()>>8) / (1 << 24) }

// filter lets low, middle or high parts of a sound through.
type filter struct{ k, a1, a2, a3, s1, s2 float32 }

func (f *filter) set(hz, q float32) {
	g := float32(math.Tan(math.Pi * float64(min(max(hz, 10), Rate*0.45)) / Rate))
	f.k = 1 / q
	f.a1 = 1 / (1 + g*(g+f.k))
	f.a2 = g * f.a1
	f.a3 = g * f.a2
}

func (f *filter) run(x float32) (low, band, high float32) {
	v3 := x - f.s2
	v1 := f.a1*f.s1 + f.a2*v3
	v2 := f.s2 + f.a2*f.s1 + f.a3*v3
	f.s1, f.s2 = 2*v1-f.s1, 2*v2-f.s2
	return v2, v1, x - f.k*v1 - v2
}

func (f *filter) low(x float32) float32 { l, _, _ := f.run(x); return l }

// quiet: numbers that have become too small to be heard cost time.
func (f *filter) quiet() {
	if f.s1 < 1e-12 && f.s1 > -1e-12 {
		f.s1 = 0
	}
	if f.s2 < 1e-12 && f.s2 > -1e-12 {
		f.s2 = 0
	}
}

// step rounds the corner of a wave, so that it has no overtones above what can be played: t is the phase, d its step for one sample.
func step(t, d float32) float32 {
	if t < d {
		t /= d
		return t + t - t*t - 1
	}
	if t > 1-d {
		t = (t - 1) / d
		return t*t + t + t + 1
	}
	return 0
}

type wave uint8

const (
	wSine wave = iota
	wTri
	wSaw
	wPulse
	wNoise
)

// osc gives the value of a wave at a phase between 0 and 1; duty belongs to the pulse.
func osc(w wave, p, d, duty float32) float32 {
	switch w {
	case wSine:
		return sine(p)
	case wTri:
		if p < 0.5 {
			return 4*p - 1
		}
		return 3 - 4*p
	case wSaw:
		return 2*p - 1 - step(p, d)
	case wPulse:
		v := float32(-1)
		if p < duty {
			v = 1
		}
		q := p - duty
		if q < 0 {
			q++
		}
		return v + step(p, d) - step(q, d) - (2*duty - 1)
	}
	return 0
}
