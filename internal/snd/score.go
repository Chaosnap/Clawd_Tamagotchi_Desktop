package snd

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A song is a text.
//
//	song home 84 swing=58 room=1.6 night=.9
//	track lead flute v=.7 pan=.1 night=box
//	track k kick
//	[A 8]
//	ch   Fmaj9 | Em7b5 A7 | Dm9 | Cm9 F13 | ...
//	bass !1..5..8.
//	lead c5 _ a4 c | [d e] f . _ | ...
//	k    !x...x...
//	> I / A A B:-k A
//
// Bars stand between |; what stands in one shares its time evenly, [ ] shares one of these parts again. Notes: c d e f g a b with # or b, a
// number for the octave (without one it is the nearest to the note before), ' and , lift and lower it by an octave, + joins notes, ^ is
// loud, ? soft, * short, ~ glides there from the note before. _ holds, . is silence, % is the bar before.
// After ! stands a pattern of single signs that is repeated: on a drum X x o - are loud to very soft and r a roll; with chords x plays all
// of it, \ and / strum it, 1 2 3... are its notes from below; in the bass 1 is the root, 3 5 7 the chord, 8 the octave, 4 the fifth below,
// a and b lead from below or above to the next root.
// The last line gives the order of the parts; behind / it is repeated for ever. B:-k-s leaves tracks out, B:lead,bass plays only these.

const beat = 96 // ticks in a quarter

type track struct {
	name          string
	p             *patch
	hit           *sound
	vel, pan      float32
	oct           int
	rev, cho, del float32 // -1: as the instrument likes it
	at, n         int     // chords: around which note, how many voices
	gate          float32
	layer         int // sounds only from this level of excitement on
	low           bool
}

type event struct {
	at, long  int
	tr        int
	note, vel float32
	glide     bool
}

type song struct {
	id         string
	bpm        float32
	bar        int
	swing      float32 // where the second of two eighths comes, 0.5 is straight
	sixteenths bool    // the swing is one of sixteenths
	t60, soft  float32
	echo       float32 // in beats
	wow        float32
	gain       float32
	want       float32 // dB, how loud it shall be; the gain is made for that by tools/loud.py
	rest       float32 // seconds of silence before it begins again; < 0: for ever without a pause
	times      int     // how often it goes round before that
	hum        float32
	tracks     []track
	events     []event
	harmony    []chord
	long, back int // ticks, and where it goes on at the end
}

type part struct {
	name  string
	bars  int
	lines []partLine
	ch    []chord
}

type partLine struct {
	track string
	src   string
}

// bug stops the program: a song is part of it, and a wrong one is found by the tests.
func bug(where, f string, a ...any) { panic("song " + where + ": " + fmt.Sprintf(f, a...)) }

// number reads one; a dot behind it says that somebody has set it by ear, and the tools leave it alone.
func number(where, s string) float32 {
	if strings.Count(s, ".") == 2 {
		s = strings.TrimSuffix(s, ".")
	}
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		bug(where, "no number %q", s)
	}
	return float32(v)
}

// options reads a=b.
func options(l []string) (m map[string]string) {
	m = map[string]string{}
	for _, s := range l {
		k, v, ok := strings.Cut(s, "=")
		if !ok {
			v = "1"
		}
		m[k] = v
	}
	return
}

// parse makes a song out of its text. how is "" or the name of another arrangement, "night".
func parse(src, how string) *song {
	s := &song{swing: 0.5, t60: 1.7, soft: 0.35, echo: 0.75, gain: 1, want: -17, rest: 22, times: 3, bar: 4 * beat, hum: 1}
	var parts []*part
	var form string
	where := "?"
	for _, l := range strings.Split(src, "\n") {
		if i := strings.Index(l, "//"); i >= 0 {
			l = l[:i]
		}
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		switch {
		case f[0] == "song":
			s.id, s.bpm = f[1], number(f[1], f[2])
			where = s.id
			o := options(f[3:])
			mine, quiet := float32(0), float32(0)
			for k, v := range o {
				switch k {
				case "swing":
					s.swing = number(where, v) / 100
				case "swing16":
					s.swing, s.sixteenths = number(where, v)/100, true
				case "beats":
					s.bar = int(number(where, v) * beat)
				case "room":
					a, b, two := strings.Cut(v, "/")
					if s.t60 = number(where, a); two {
						s.soft = number(where, b)
					}
				case "echo":
					s.echo = number(where, v)
				case "wow":
					s.wow = number(where, v)
				case "gain":
					s.gain = number(where, v)
				case "loud":
					s.want = number(where, v)
				case "rest":
					s.rest = number(where, v)
				case "times":
					s.times = int(number(where, v))
				case "hum":
					s.hum = number(where, v)
				default:
					if strings.Contains(k, ".") {
						switch a, b, _ := strings.Cut(k, "."); {
						case a != how:
						case b == "bpm":
							s.bpm *= number(where, v)
						case b == "gain":
							mine = number(where, v)
						case b == "loud":
							quiet = number(where, v)
						default:
							bug(where, "what is %q", k)
						}
						continue
					}
					bug(where, "what is %q", k)
				}
			}
			if mine > 0 {
				s.gain = mine
			}
			if quiet < 0 {
				s.want = quiet
			}
		case f[0] == "track":
			s.addTrack(f[1:], how)
		case f[0][0] == '[':
			h := strings.Fields(strings.Trim(strings.Join(f, " "), "[]"))
			n := 0
			if len(h) == 2 {
				n, _ = strconv.Atoi(h[1])
			}
			if n < 1 {
				bug(where, "a part needs a name and a number of bars: %q", l)
			}
			parts = append(parts, &part{name: h[0], bars: n})
		case f[0] == ">":
			form += " " + strings.Join(f[1:], " ")
		default:
			if len(parts) == 0 {
				bug(where, "%q stands outside of all parts", l)
			}
			p := parts[len(parts)-1]
			src := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), f[0]))
			if n := len(p.lines) - 1; f[0] == "+" { // the line before goes on
				p.lines[n].src += " " + src
			} else {
				p.lines = append(p.lines, partLine{f[0], src})
			}
		}
	}
	s.arrange(parts, form)
	return s
}

func (s *song) addTrack(f []string, how string) {
	where := s.id + " " + f[0]
	o := options(f[2:])
	if v, ok := o[how]; ok && how != "" {
		if v == "-" {
			s.tracks = append(s.tracks, track{name: f[0]})
			return
		}
		f[1] = v
	}
	t := track{name: f[0], vel: 0.7, rev: -1, cho: -1, del: -1, at: 62, n: 4, gate: 1, low: f[0][0] == 'b'}
	if p := patches[f[1]]; p != nil {
		t.p, t.oct = p, p.oct
	} else if h := drums[f[1]]; h != nil {
		t.hit = h
	} else {
		bug(where, "no instrument %q", f[1])
	}
	for k, v := range o {
		if k == how || k == "night" || k == "rain" || k == "snow" || k == "near" {
			continue
		}
		if k == how+".v" {
			k = "v"
		} else if strings.Contains(k, ".") {
			continue
		}
		if _, mine := o[how+".v"]; k == "v" && mine && how != "" {
			v = o[how+".v"]
		}
		n := number(where, v)
		switch k {
		case "v":
			t.vel = n
		case "pan":
			t.pan = n
		case "oct":
			t.oct += int(n)
		case "rev":
			t.rev = n
		case "cho":
			t.cho = n
		case "del":
			t.del = n
		case "at":
			t.at = int(n)
		case "n":
			t.n = int(n)
		case "gate":
			t.gate = n
		case "layer":
			t.layer = int(n)
		default:
			bug(where, "what is %q", k)
		}
	}
	s.tracks = append(s.tracks, t)
}

// chord is a harmony: its notes above the root.
type chord struct {
	at, long int
	root     int // 0..11, c is 0
	bass     int // the lowest note, if it is another one
	tones    []int
	name     string
}

var qualities = map[string][]int{
	"": {0, 4, 7}, "m": {0, 3, 7}, "5": {0, 7}, "6": {0, 4, 7, 9}, "m6": {0, 3, 7, 9}, "69": {0, 4, 7, 9, 14}, "maj7": {0, 4, 7, 11}, "maj9": {0, 4, 7, 11, 14},
	"maj7#11": {0, 4, 7, 11, 18}, "maj13": {0, 4, 11, 14, 21}, "7": {0, 4, 7, 10}, "9": {0, 4, 7, 10, 14}, "13": {0, 4, 10, 14, 21}, "7b9": {0, 4, 7, 10, 13}, "7#9": {0, 4, 7, 10, 15},
	"7#5": {0, 4, 8, 10}, "7b5": {0, 4, 6, 10}, "7#11": {0, 4, 7, 10, 18}, "7b13": {0, 4, 10, 14, 20}, "m7": {0, 3, 7, 10}, "m9": {0, 3, 7, 10, 14}, "m11": {0, 3, 7, 10, 17},
	"m7b5": {0, 3, 6, 10}, "dim": {0, 3, 6}, "dim7": {0, 3, 6, 9}, "aug": {0, 4, 8}, "sus4": {0, 5, 7}, "sus2": {0, 2, 7}, "7sus": {0, 5, 7, 10}, "9sus": {0, 5, 7, 10, 14},
	"13sus": {0, 5, 10, 14, 21}, "add9": {0, 4, 7, 14}, "madd9": {0, 3, 7, 14}, "mmaj7": {0, 3, 7, 11}, "mmaj9": {0, 3, 7, 11, 14},
}

var letters = map[byte]int{'c': 0, 'd': 2, 'e': 4, 'f': 5, 'g': 7, 'a': 9, 'b': 11}

func pitch(s string) (n int, rest string, ok bool) {
	if s == "" {
		return 0, s, false
	}
	n, ok = letters[s[0]|32]
	if !ok {
		return 0, s, false
	}
	s = s[1:]
	for len(s) > 0 && (s[0] == '#' || s[0] == 'b') {
		if s[0] == '#' {
			n++
		} else {
			n--
		}
		s = s[1:]
	}
	return (n + 12) % 12, s, true
}

func chordOf(where, s string) chord {
	name := s
	s, low, slash := strings.Cut(s, "/")
	r, q, ok := pitch(s)
	t, known := qualities[q]
	if !ok || !known {
		bug(where, "no chord %q", name)
	}
	c := chord{root: r, bass: r, tones: t, name: name}
	if slash {
		if b, _, ok := pitch(low); ok {
			c.bass = b
		} else {
			bug(where, "no bass in %q", name)
		}
	}
	return c
}

// slot is one sign or a group of them.
type slot struct {
	s     string
	group []slot
}

func slots(where, src string) (l []slot) {
	var deep [][]slot
	for _, s := range strings.Fields(strings.NewReplacer("[", " [ ", "]", " ] ").Replace(src)) {
		switch s {
		case "[":
			deep = append(deep, l)
			l = nil
		case "]":
			if len(deep) == 0 {
				bug(where, "too many ] in %q", src)
			}
			n := len(deep) - 1
			l = append(deep[n], slot{group: l})
			deep = deep[:n]
		default:
			l = append(l, slot{s: s})
		}
	}
	if len(deep) > 0 {
		bug(where, "a [ is open in %q", src)
	}
	return
}

// share gives every slot its time.
func share(l []slot, at, long int, f func(s string, at, long int)) {
	for i, q := range l {
		a, b := at+long*i/len(l), at+long*(i+1)/len(l)
		if q.group != nil {
			share(q.group, a, b-a, f)
		} else {
			f(q.s, a, b-a)
		}
	}
}

// bars cuts a line; it may be shorter than its part and is repeated then.
func bars(where, src string, n int) []string {
	src = strings.TrimSpace(src)
	src = strings.TrimSuffix(strings.TrimPrefix(src, "|"), "|")
	l := strings.Split(src, "|")
	if n%len(l) != 0 {
		bug(where, "%d bars instead of %d: %q", len(l), n, src)
	}
	for i := range l {
		if strings.TrimSpace(l[i]) == "%" && i > 0 {
			l[i] = l[i-1]
		}
	}
	o := make([]string, n)
	for i := range o {
		o[i] = l[i%len(l)]
	}
	return o
}

func (s *song) arrange(parts []*part, form string) {
	f := strings.Fields(form)
	if len(f) == 0 {
		bug(s.id, "no order of the parts")
	}
	at := 0
	made := map[string][]event{}
	for _, name := range f {
		if name == "/" {
			s.back = at
			continue
		}
		name, only, cut := strings.Cut(name, ":")
		var p *part
		for _, q := range parts {
			if q.name == name {
				p = q
			}
		}
		if p == nil {
			bug(s.id, "no part %q", name)
		}
		l, ok := made[name]
		if !ok {
			l = s.write(p)
			made[name] = l
		}
		for _, e := range l {
			t := s.tracks[e.tr].name
			if cut {
				if only[0] == '-' {
					if slices.Contains(strings.Split(only[1:], "-"), t) {
						continue
					}
				} else if !slices.Contains(strings.Split(only, ","), t) {
					continue
				}
			}
			if s.tracks[e.tr].p == nil && s.tracks[e.tr].hit == nil {
				continue
			}
			e.at += at
			s.events = append(s.events, e)
		}
		for _, c := range p.ch {
			c.at += at
			s.harmony = append(s.harmony, c)
		}
		at += p.bars * s.bar
	}
	s.long = at
	for i := range s.events {
		s.events[i].at = s.sway(s.events[i].at)
	}
	slices.SortStableFunc(s.events, func(a, b event) int { return a.at - b.at })
}

// sway lets every second eighth or sixteenth come a little later.
func (s *song) sway(at int) int {
	if s.swing == 0.5 {
		return at
	}
	pair := beat
	if s.sixteenths {
		pair = beat / 2
	}
	p := at % pair
	mid := int(s.swing*float32(pair) + 0.5)
	if p <= pair/2 {
		p = p * mid * 2 / pair
	} else {
		p = mid + (p-pair/2)*(pair-mid)*2/pair
	}
	return at - at%pair + p
}

// write turns one part into notes.
func (s *song) write(p *part) (l []event) {
	where := s.id + " [" + p.name + "]"
	var harmony []chord
	for _, q := range p.lines {
		if q.track == "ch" {
			for i, b := range bars(where+" ch", q.src, p.bars) {
				share(slots(where, b), i*s.bar, s.bar, func(n string, at, long int) {
					if n == "_" && len(harmony) > 0 {
						harmony[len(harmony)-1].long += long
						return
					}
					c := chordOf(where, n)
					c.at, c.long = at, long
					harmony = append(harmony, c)
				})
			}
		}
	}
	p.ch = harmony
	for _, q := range p.lines {
		if q.track == "ch" {
			continue
		}
		tr := -1
		for i := range s.tracks {
			if s.tracks[i].name == q.track {
				tr = i
			}
		}
		if tr < 0 {
			bug(where, "no track %q", q.track)
		}
		t := &s.tracks[tr]
		if t.p == nil && t.hit == nil { // silent in this arrangement
			continue
		}
		vel, src := float32(1), q.src
		if strings.HasPrefix(src, "v=") {
			v, rest, _ := strings.Cut(src, " ")
			vel, src = number(where, v[2:]), strings.TrimSpace(rest)
		}
		var o []event
		if strings.HasPrefix(src, "!") {
			o = s.pattern(where+" "+q.track, t, src[1:], p.bars, harmony)
		} else {
			o = s.melody(where+" "+q.track, src, p.bars)
		}
		for _, e := range o {
			e.tr = tr
			e.vel *= vel
			if t.hit == nil {
				e.note += float32(12 * t.oct)
			}
			e.long = max(6, int(float32(e.long)*t.gate))
			l = append(l, e)
		}
	}
	return
}

func (s *song) melody(where, src string, n int) (l []event) {
	last := 72
	held := 0 // how many of the last notes sound together
	for i, b := range bars(where, src, n) {
		share(slots(where, b), i*s.bar, s.bar, func(q string, at, long int) {
			switch q {
			case "_":
				for k := len(l) - held; k < len(l); k++ {
					l[k].long += long
				}
				return
			case ".":
				held = 0
				return
			}
			held = 0
			first := true
			for _, w := range strings.Split(q, "+") {
				e := event{at: at, long: long, vel: 0.72}
				if strings.HasPrefix(w, "~") {
					e.glide, w = true, w[1:]
				}
				r, rest, ok := pitch(w)
				if !ok {
					bug(where, "no note %q in %q", q, b)
				}
				v := last + (r-last%12+18)%12 - 6
				for _, c := range rest {
					switch {
					case c >= '0' && c <= '9':
						v = r + 12*(int(c-'0')+1)
					case c == '\'':
						v += 12
					case c == ',':
						v -= 12
					case c == '^':
						e.vel = 0.92
					case c == '?':
						e.vel = 0.5
					case c == '*':
						e.long = long * 2 / 5
					default:
						bug(where, "no note %q", q)
					}
				}
				if at%(2*beat) == 0 { // the first and the third beat carry
					e.vel += 0.05
				}
				e.note = float32(v)
				if first {
					last = v
				}
				first = false
				l = append(l, e)
				held++
			}
		})
	}
	breathe(l)
	return
}

// breathe gives a melody the small differences with which somebody plays it: higher notes come out more, a phrase begins and ends softly.
func breathe(l []event) {
	for i := 0; i < len(l); {
		j := i + 1
		for j < len(l) && l[j].at-(l[j-1].at+l[j-1].long) < beat/2 && l[j].at-l[i].at < 16*beat {
			j++
		}
		mean := float32(0)
		for _, e := range l[i:j] {
			mean += e.note / float32(j-i)
		}
		for k := i; k < j; k++ {
			e := &l[k]
			e.vel += min(max((e.note-mean)*0.008, -0.05), 0.08)
			if j-i > 3 {
				if k == i {
					e.vel -= 0.05
				}
				if k == j-1 {
					e.vel -= 0.07
				}
			}
			if e.long < beat/2 && e.at%beat != 0 {
				e.vel -= 0.05
			}
		}
		i = j
	}
}

var loudness = map[rune]float32{'X': 1, 'x': 0.78, 'o': 0.55, '-': 0.32, 'r': 0.6}

func (s *song) pattern(where string, t *track, src string, n int, harmony []chord) (l []event) {
	var voicing, live []int // live are the notes that are held, as places in l
	var under *chord
	root := 36
	next := func(at int) (c, then *chord) {
		for i := range harmony {
			if q := &harmony[i]; at >= q.at && at < q.at+q.long {
				if c = q; i+1 < len(harmony) {
					then = &harmony[i+1]
				} else {
					then = &harmony[0]
				}
				return
			}
		}
		return
	}
	for i, b := range bars(where, src, n) {
		b = strings.ReplaceAll(b, " ", "")
		steps := []rune(b)
		for k, c := range steps {
			at := i*s.bar + s.bar*k/len(steps)
			long := s.bar*(k+1)/len(steps) - s.bar*k/len(steps)
			if c == '_' {
				h, _ := next(at)
				if t.hit != nil || h == nil || h == under || len(live) == 0 {
					for _, j := range live {
						l[j].long += long
					}
					continue
				}
				// the chord changes below what is held: notes that both have stay, the others move on
				vel := l[live[0]].vel
				under = h
				if t.low {
					root = nearest(h.bass, root, 28, 43)
					l, live = append(l, event{at: at, long: long, vel: vel, note: float32(root)}), []int{len(l)}
					continue
				}
				before := live
				live = nil
				voicing = h.voices(t.n, t.at, voicing)
				for _, q := range voicing {
					if j := slices.IndexFunc(before, func(j int) bool { return int(l[j].note) == q }); j >= 0 {
						l[before[j]].long += long
						live = append(live, before[j])
					} else {
						l, live = append(l, event{at: at, long: long, vel: vel, note: float32(q)}), append(live, len(l))
					}
				}
				continue
			}
			live = live[:0:0]
			if c == '.' {
				continue
			}
			if t.hit != nil {
				v, ok := loudness[c]
				if !ok {
					bug(where, "a drum cannot play %q", c)
				}
				if l = append(l, event{at: at, long: long, vel: v}); c == 'r' {
					l = append(l, event{at: at + long/3, long: long / 3, vel: v * 0.8}, event{at: at + long*2/3, long: long / 3, vel: v * 1.1})
				}
				continue
			}
			h, then := next(at)
			if h == nil {
				bug(where, "no chord in bar %d", i+1)
			}
			v := float32(0.7)
			if at%(2*beat) == 0 {
				v = 0.82
			} else if at%beat == 0 {
				v = 0.74
			}
			if t.low {
				if h != under {
					root = nearest(h.bass, root, 28, 43)
					under = h
				}
				d := 0
				switch c {
				case '1':
				case '2':
					d = 2
				case '3':
					d = h.degree(3)
				case '4':
					d = h.degree(5) - 12
				case '5':
					d = h.degree(5)
				case '6':
					d = 9
				case '7':
					d = h.degree(7)
				case '8':
					d = 12
				case '9':
					d = 14
				case 'a', 'b':
					to := nearest(then.bass, root, 28, 43)
					d = to - root - 1
					if c == 'b' {
						d += 2
					}
				default:
					bug(where, "a bass cannot play %q", c)
				}
				if h.bass != h.root && c != '1' && c != '8' && c != 'a' && c != 'b' {
					d += (h.root-h.bass+18)%12 - 6
				}
				l, live = append(l, event{at: at, long: long, vel: v, note: float32(root + d)}), []int{len(l)}
				continue
			}
			if h != under {
				voicing = h.voices(t.n, t.at, voicing)
				under = h
			}
			switch {
			case c >= '1' && c <= '9':
				k := int(c - '1')
				l, live = append(l, event{at: at, long: long, vel: v, note: float32(voicing[k%len(voicing)] + k/len(voicing)*12)}), []int{len(l)}
			default:
				gap, up := 1, false
				switch c {
				case 'x':
				case 'X':
					v = 0.95
				case 'o':
					v = 0.5
				case '-':
					v = 0.32
				case '\\':
					gap = 4
				case '/':
					gap, up, v = 3, true, v*0.8
				default:
					bug(where, "chords cannot play %q", c)
				}
				for j := range voicing {
					q := voicing[j]
					if up {
						q = voicing[len(voicing)-1-j]
					}
					l, live = append(l, event{at: at + j*gap, long: max(long-j*gap, 4), vel: v, note: float32(q)}), append(live, len(l))
				}
			}
		}
	}
	return
}

// nearest gives the note of a name that lies next to another one, within limits.
func nearest(name, to, low, high int) int {
	n := to + (name-to%12+18)%12 - 6
	for n < low {
		n += 12
	}
	for n > high {
		n -= 12
	}
	return n
}

// degree gives the third, the fifth or the seventh of a chord, or what stands for it.
func (h *chord) degree(k int) int {
	want := map[int][]int{3: {4, 3, 5, 2}, 5: {7, 6, 8}, 7: {10, 11, 9}}[k]
	for _, w := range want {
		if slices.Contains(h.tones, w) {
			return w
		}
	}
	return map[int]int{3: 12, 5: 7, 7: 12}[k]
}

// voices spreads a chord over n voices around a note, as near as possible to the chord before.
func (h *chord) voices(n, at int, last []int) []int {
	t := slices.Clone(h.tones)
	if h.bass != h.root && len(t) <= n { // the bass does not play the root, somebody must
		n = max(n, len(t))
	}
	drop := func(v int) {
		if i := slices.Index(t, v); i >= 0 && len(t) > n {
			t = slices.Delete(t, i, i+1)
		}
	}
	if len(t) > n {
		drop(0)
		drop(7)
		for len(t) > n {
			t = t[1:]
		}
	}
	best, bestCost := []int(nil), 1<<30
	o := make([]int, len(t))
	var try func(i int)
	try = func(i int) {
		if i == len(t) {
			q := slices.Clone(o)
			slices.Sort(q)
			cost, sum := 0, 0
			for j, v := range q {
				sum += v
				if j > 0 {
					switch d := v - q[j-1]; {
					case d == 0:
						return
					case d == 1:
						cost += 5
						if j == len(q)-1 {
							cost += 12
						}
					case d > 9:
						cost += (d - 9) * 3
					}
				}
				if len(last) == len(q) {
					cost += abs(v-last[j]) * 2
				}
			}
			cost += abs(sum/len(q)-at) * 3
			if q[len(q)-1]-q[0] > 17 {
				cost += 20
			}
			if cost < bestCost {
				best, bestCost = q, cost
			}
			return
		}
		c := (h.root + t[i]) % 12
		for v := at - 14 + (c-(at-14)%12+12)%12; v <= at+14; v += 12 {
			o[i] = v
			try(i + 1)
		}
	}
	try(0)
	return best
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
