package snd

import "strings"

// Somebody in the valley plays along. The notes are made up at the moment in which they are played, but they keep the time of the tune that
// can be heard, and its harmony; if there is none, he accompanies himself.

type jammer struct {
	patch  string // an instrument, or "" for drums
	lo, hi int    // from where to where it plays, 60 is the c in the middle
	gain   float32
	chords bool // it can play more than one note at a time
}

var jammers = map[string]jammer{
	"guitar":    {"steelg", 57, 78, 2.40, true},
	"uke":       {"uke", 62, 81, 3.59, true},
	"piano":     {"piano", 62, 84, 1.05, true},
	"box":       {"box", 60, 79, 1.26, true},
	"harp":      {"harp", 60, 84, 2.37, true},
	"marimba":   {"marimba", 60, 81, 2.14, true},
	"violin":    {"cello", 62, 84, 1.27, false},
	"erhu":      {"erhu", 62, 82, 1.36, false},
	"flute":     {"flute", 65, 86, 0.96, false},
	"ocarina":   {"ocarina", 67, 86, 0.95, false},
	"accordion": {"accordion", 60, 79, 1.11, true},
	"brass":     {"brass", 55, 74, 2.54, false},
	"chip":      {"pulse", 60, 82, 2.48, false},
	"hum":       {"hum", 57, 72, 0.64, false},
	"drums":     {},
}

// jamOf finds who is meant by "jam_guitar".
func jamOf(name string) *jammer {
	if n, ok := strings.CutPrefix(name, "jam_"); ok {
		if j, ok := jammers[n]; ok {
			return &j
		}
	}
	return nil
}

// Jams lists what can be played along.
func Jams() (l []string) {
	for n := range jammers {
		l = append(l, "jam_"+n)
	}
	return
}

type jam struct {
	*jammer
	name     string
	left     int // blocks until he stops; whoever wants to hear more asks again
	vol, pan float32
	own      float64 // ticks of his own time
	note     int
	dir      int
	shape    [4]int // the rhythms of the four bars of a phrase
	bar      int
	l        []*voice
	hits     []*hit
	d        dice
}

// alone is what he plays when nobody else does.
var alone = func() *song {
	s := &song{bpm: 84, bar: 4 * beat, swing: 0.5, gain: 1}
	for i, n := range strings.Fields("Cmaj9 Am7 Fmaj9 G6 Em7 Am9 Dm9 G9sus") {
		c := chordOf("alone", n)
		c.at, c.long = i*4*beat, 4*beat
		s.harmony = append(s.harmony, c)
	}
	s.long = 32 * beat
	return s
}()

// rhythms of a bar in eighths; the last ones have long notes and end a phrase.
var riffs = [...]string{"x.xx.xx.", "x..x..x.", "xxx.x.x.", "x.x.xxx.", "..x.xxx.", "x...x.xx", "x..xx.x.", "x.xxx...", "x.......", "x...x...", "x..x...."}

func (j *jam) ask(q *jammer, name string, vol, pan float32) {
	if j.name != name || j.left == 0 {
		j.jammer, j.name, j.bar, j.note, j.dir = q, name, -1, (q.lo+q.hi)/2, 1
	}
	j.vol, j.pan, j.left = vol, pan, Rate*11/10/block
}

// next decides which note follows: near the last one, and one that fits.
func (j *jam) next(c *chord, near [2]*chord, strong bool) int {
	var fits, near12 [12]bool
	for _, t := range c.tones {
		fits[(c.root+t)%12] = true
	}
	near12 = fits
	if !strong { // notes on the way may be borrowed from the chords before and after it, unless they rub
		for _, q := range near {
			for _, t := range q.tones {
				if k := (q.root + t) % 12; !fits[(k+11)%12] {
					near12[k] = true
				}
			}
		}
	}
	if j.note > j.hi-3 {
		j.dir = -1
	} else if j.note < j.lo+3 {
		j.dir = 1
	} else if j.d.unit() < 0.22 {
		j.dir = -j.dir
	}
	best, most := j.note, float32(0)
	for d := -7; d <= 7; d++ {
		n := j.note + d
		if n < j.lo || n > j.hi || !near12[n%12] {
			continue
		}
		w := float32(0)
		switch a := max(d, -d); {
		case a == 0:
			w = 0.25
		case a < 3:
			w = 3
		case a < 5:
			w = 1.5
		default:
			w = 0.5
		}
		if d*j.dir < 0 {
			w *= 0.3
		}
		if w *= 0.2 + j.d.unit(); w > most {
			best, most = n, w
		}
	}
	return best
}

func (j *jam) render(e *Engine, l, r, wet *[block]float32) {
	if j.left > 0 {
		j.left--
		j.play(e)
	}
	n := 0
	for _, v := range j.l {
		var a, b [block]float32
		v.render(&a, &b)
		for k := range a {
			l[k] += a[k]
			r[k] += b[k]
			wet[k] += (a[k] + b[k]) * 0.16
		}
		if !v.dead {
			j.l[n] = v
			n++
		}
	}
	j.l = j.l[:n]
	n = 0
	for _, h := range j.hits {
		var a, b [block]float32
		h.render(&a, &b)
		for k := range a {
			l[k] += a[k]
			r[k] += b[k]
			wet[k] += (a[k] + b[k]) * 0.06
		}
		if !h.dead {
			j.hits[n] = h
			n++
		}
	}
	j.hits = j.hits[:n]
}

func (j *jam) play(e *Engine) {
	s, at, pace, solo := alone, j.own, float32(1), true
	if p := e.now; p != nil && p.wait <= 0 && p.loud > 0.3 && len(p.s.harmony) > 0 && e.musicT > 0.001 {
		s, at, pace, solo = p.s, p.tick, e.pace, false
		if p.pace > 0 {
			pace = p.pace
		}
	}
	ticks := float64(s.bpm*pace) * beat / 60 / Rate // of a sample
	end := at + ticks*block
	if j.own = end; j.own >= float64(alone.long) {
		j.own -= float64(alone.long)
	}
	const half = beat / 2
	for k := int(at / half); k <= int(at/half)+1; k++ {
		pos := float64(k * half)
		if k&1 == 1 && !s.sixteenths {
			pos = float64((k-1)*half) + beat*float64(s.swing)
		}
		if pos < at || pos >= end || int(pos) >= s.long {
			continue
		}
		bar, in := k*half/s.bar, k*half%s.bar/half
		if bar != j.bar {
			if bar&3 == 0 || j.bar < 0 {
				a, b := int(j.d.bits()%7), int(j.d.bits()%8)
				j.shape = [4]int{a, b, a, 8 + int(j.d.bits()%3)}
			}
			j.bar = bar
		}
		riff := riffs[j.shape[bar&3]]
		if j.patch == "" {
			j.drum(in, bar)
			continue
		}
		i := 0
		for i+1 < len(s.harmony) && s.harmony[i+1].at <= k*half {
			i++
		}
		c := &s.harmony[i]
		if solo && j.chords && in&3 == 0 {
			if in == 0 {
				j.sound(36+(c.root+8)%12+4, 0.5, 3*half, ticks)
			}
			for q, t := range c.tones[1:min(len(c.tones), 4)] {
				if in == 4 || q == 1 {
					j.sound(52+(c.root+t+8)%12, 0.3, 3*half, ticks)
				}
			}
		}
		if riff[in&7] != 'x' {
			continue
		}
		long := 1
		for q := in + 1; q < len(riff) && riff[q] == '.' && q*half < s.bar; q++ {
			long++
		}
		m := len(s.harmony)
		j.note = j.next(c, [2]*chord{&s.harmony[(i+m-1)%m], &s.harmony[(i+1)%m]}, in&3 == 0 || long > 2)
		vel := 0.56 + 0.12*j.d.unit()
		if in&3 == 0 {
			vel += 0.1
		}
		j.sound(j.note, vel, long*half, ticks)
	}
}

func (j *jam) sound(note int, vel float32, long int, ticks float64) {
	if len(j.l) > 10 {
		j.l = append(j.l[:0], j.l[1:]...)
	}
	v := &voice{}
	v.start(patches[j.patch], float32(note), vel, j.pan*0.6, int(float64(long)*0.94/ticks), j.d.bits())
	v.mul = j.gain * j.vol
	j.l = append(j.l, v)
}

// drum: a simple beat with something else every fourth bar.
func (j *jam) drum(in, bar int) {
	hit := func(n string, v float32) {
		if s := drums[n]; s != nil && len(j.hits) < 12 {
			j.hits = append(j.hits, strike(s, v*j.vol*(0.9+0.2*j.d.unit()), j.pan*0.6, 0, j.d.bits()))
		}
	}
	if bar&3 == 3 && in >= 4 {
		hit([]string{"tomh", "tom", "tom", "toml"}[in&3], 0.5)
		return
	}
	switch in {
	case 0:
		hit("kick", 0.6)
	case 4:
		hit("snare", 0.42)
	case 5:
		hit("kick", 0.4)
	}
	hit("hat", 0.4)
}
