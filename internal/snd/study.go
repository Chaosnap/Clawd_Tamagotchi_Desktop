package snd

import (
	"fmt"
	"math"
	"slices"
	"sync"
)

// Study looks at a tune the way an ear would listen to it, as far as numbers can do that. It is for the workshop and for the tests.
type Study struct {
	ID       string
	Seconds  float32 // once round
	Bars     int
	Notes    int
	Peak     float32
	Loud     float32 // dB, as loud as a steady tone of full scale would be 0
	Want     float32 // as loud as it shall be
	Gain     float32 // what stands in the score
	Low, Mid float32 // shares of the energy below 180 Hz, up to 2500 Hz
	High     float32
	Clashes  []string // long notes of a tune that rub against the chord below
	Samples  []float32
	Roll     []Note
	Tracks   []string
	Bar      int
	Long     int
}

// Note is one of them, for a picture.
type Note struct {
	At, Long, Track int
	Pitch, Vel      float32
}

// NewStudy plays a tune for so many seconds, 0: once round.
func NewStudy(name string, seconds float32) *Study {
	s := songOf(name)
	if s == nil {
		return nil
	}
	q := &Study{ID: name, Bars: s.long / s.bar, Notes: len(s.events), Seconds: float32(s.long) / beat * 60 / s.bpm, Bar: s.bar, Long: s.long, Want: s.want, Gain: s.gain}
	if seconds <= 0 {
		seconds = q.Seconds
	}
	e := New()
	e.Volume(100, 0)
	e.music = e.musicT
	e.Tune(name)
	q.Samples = make([]float32, int(seconds*Rate)*2)
	e.Fill(q.Samples)
	q.measure()
	for _, t := range s.tracks {
		q.Tracks = append(q.Tracks, t.name)
	}
	for _, n := range s.events {
		t := &s.tracks[n.tr]
		v := Note{n.at, n.long, n.tr, n.note, n.vel * t.vel}
		if t.hit != nil {
			v.Pitch = -1
		}
		q.Roll = append(q.Roll, v)
	}
	q.listen(s)
	return q
}

func (q *Study) measure() {
	var lo, hi [2]filter
	for i := range lo {
		lo[i].set(180, 0.7)
		hi[i].set(2500, 0.7)
	}
	var all, whole, low, high float64
	var hp [2]filter
	hp[0].set(60, 0.7)
	hp[1].set(60, 0.7)
	for i, x := range q.Samples {
		q.Peak = max(q.Peak, x, -x)
		_, _, h := hp[i&1].run(x)
		all += float64(h * h)
		whole += float64(x * x)
		l := lo[i&1].low(x)
		low += float64(l * l)
		_, _, t := hi[i&1].run(x)
		high += float64(t * t)
	}
	n := float64(len(q.Samples))
	q.Loud = float32(10*math.Log10(all/n+1e-12) + 3)
	q.Low, q.High = float32(low/whole), float32(high/whole)
	q.Mid = 1 - q.Low - q.High
}

// listen looks for long notes of the tune half a tone above a note of the chord.
func (q *Study) listen(s *song) {
	names := []string{"c", "c#", "d", "eb", "e", "f", "f#", "g", "g#", "a", "bb", "b"}
	seen := map[string]bool{}
	for _, e := range s.events {
		t := &s.tracks[e.tr]
		if t.hit != nil || t.low {
			continue
		}
		at := e.at
		for i := range s.harmony {
			c := &s.harmony[i]
			from, to := max(at, c.at), min(at+e.long, c.at+c.long)
			if to-from < beat*3/4 {
				continue
			}
			k := (int(e.note) - c.root + 120) % 12
			has := func(v int) bool {
				return slices.ContainsFunc(c.tones, func(n int) bool { return n%12 == (v+12)%12 })
			}
			if has(k) {
				continue
			}
			bad := ""
			switch {
			case has(k - 1):
				bad = "half a tone above a note of the chord"
			case has(k+1) && (k == 3 || k == 4 || k == 7 || k == 8):
				bad = "half a tone below a note of the chord"
			}
			if bad != "" {
				l := fmt.Sprintf("%s bar %d %s: %s%d over %s: %s", q.ID, c.at/s.bar+1, t.name, names[int(e.note)%12], int(e.note)/12-1, c.name, bad)
				if !seen[l] {
					seen[l] = true
					q.Clashes = append(q.Clashes, l)
				}
			}
		}
	}
}

// Try plays an effect alone and gives what comes out.
func Try(name string, seconds float32) []float32 {
	e := New()
	e.Volume(0, 100)
	e.sfx, e.music = e.sfxT, 0
	e.Play(name, 100, 0)
	if seconds <= 0 {
		s, _ := effect(name)
		seconds = s.long + 0.6
	}
	o := make([]float32, int(seconds*Rate)*2)
	e.Fill(o)
	return o
}

// TryAir plays what is in the air alone.
func TryAir(name string, seconds float32) []float32 {
	e := New()
	e.Volume(0, 100)
	e.sfx = e.sfxT
	if e.Mood(name, 100); name == "roof" {
		e.Mood("rain", 70)
	}
	for i := range e.air.v {
		e.air.v[i] = e.air.to[i]
	}
	o := make([]float32, int(seconds*Rate)*2)
	e.Fill(o)
	return o
}

// Ear gives how loud something is for an ear, which does not care much for the lowest notes: the curve "A", in dB.
func Ear(o []float32) float32 {
	type pole struct{ x, y [2]float32 }
	var h [4]pole
	var t [2]pole
	sum := 0.0
	for i, x := range o {
		c := i & 1
		for k, f := range [4]float32{20.6, 20.6, 107.7, 737.9} {
			a := float32(math.Exp(-2 * math.Pi * float64(f) / Rate))
			p := &h[k]
			y := a * (p.y[c] + x - p.x[c])
			p.x[c], p.y[c] = x, y
			x = y
		}
		for k := range t {
			p := &t[k]
			p.y[c] += (x - p.y[c]) * 0.797
			x = p.y[c]
		}
		sum += float64(x * x)
	}
	return float32(10*math.Log10(sum/float64(len(o))+1e-12) + 5)
}

// Mix tells how loud every track is alone, against the whole.
func Mix(name string) (l []string) {
	s := songOf(name)
	if s == nil {
		return
	}
	n := int(min(float32(s.long)/beat*60/s.bpm, 64)*Rate) * 2
	loud, share := make([]float32, len(s.tracks)+1), make([]int, len(s.tracks)+1)
	var all sync.WaitGroup
	gate := make(chan bool, 6)
	one := func(i int) {
		gate <- true
		defer func() { <-gate }()
		e := New()
		e.Volume(100, 0)
		e.music = e.musicT
		e.Tune(name)
		e.now.solo = i
		o := make([]float32, n)
		e.Fill(o)
		// only where it plays
		on, was := o[:0:0], 0
		for k := 0; k+9600 <= len(o); k += 9600 {
			q := o[k : k+9600]
			p := float32(0)
			for _, x := range q {
				p = max(p, x, -x)
			}
			if p > 0.004 {
				on = append(on, q...)
				was++
			}
		}
		loud[i], share[i] = Ear(on), was*960000/len(o)
	}
	for i := 0; i <= len(s.tracks); i++ {
		if i == 0 || s.tracks[i-1].p != nil || s.tracks[i-1].hit != nil {
			all.Go(func() { one(i) })
		}
	}
	all.Wait()
	l = append(l, fmt.Sprintf("%-16s %6.1f dB", name, loud[0]))
	for i, t := range s.tracks {
		if share[i+1] > 0 {
			l = append(l, fmt.Sprintf("%5s %5.1f %3d%%", t.name, loud[i+1]-loud[0], share[i+1]))
		}
	}
	return
}

// TryJam lets somebody play along with a tune, or alone if there is none.
func TryJam(who, tune string, seconds float32) []float32 {
	e := New()
	e.Volume(0, 100)
	if tune != "" {
		e.Volume(60, 70)
		e.Tune(tune)
	}
	e.music, e.sfx = e.musicT, e.sfxT
	o := make([]float32, 0, int(seconds*Rate)*2)
	b := make([]float32, Rate)
	for len(o) < cap(o) {
		e.Play(who, 100, 0)
		e.Fill(b)
		o = append(o, b...)
	}
	return o
}
