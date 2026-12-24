package snd

import (
	"encoding/binary"
	"math"
	"strings"
	"sync"
)

// Engine makes the sound of the game. The game tells it from one side what is to be heard, the loudspeaker asks from the other side for the
// next samples.
type Engine struct {
	mu           sync.Mutex
	b            buses
	out          [2 * block]float32
	at           int // what has been handed out of it
	now          *player
	old          []*player
	kept         map[string]*player // tunes that were left a moment ago go on where they were
	room         *room
	chorus       chorus
	echo         *echo
	hits         []*hit
	jam          jam
	air          air
	music, sfx   float32 // as they are
	musicT, sfxT float32 // as they shall be
	duck         float32
	muffle       float32
	low          [4]filter
	tilt         [4]float32
	keep         [2]float32
	pace         float32
	layer        int
	seed         dice
	T            int64 // blocks since the beginning
	Lost         int   // sounds that nobody knows
	last         map[string]int64
	ready        bool
}

// New gives an engine that is silent until it is told to play.
func New() *Engine {
	e := &Engine{room: newRoom(), echo: newEcho(), kept: map[string]*player{}, last: map[string]int64{}, musicT: 0.7, sfxT: 0.8, pace: 1, seed: 7, at: 2 * block}
	e.music, e.sfx = e.musicT, e.sfxT
	e.air.e, e.jam.d = e, 11
	return e
}

var (
	bookMu sync.Mutex
	book   = map[string]*song{}
	scores = map[string]string{}
)

func collect(src string) {
	for _, l := range strings.Split(src, "\nsong ") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		l = "song " + strings.TrimPrefix(l, "song ")
		id := strings.Fields(l)[1]
		if scores[id] != "" {
			panic("two songs " + id)
		}
		scores[id] = l
	}
}

// Songs lists the names of all tunes.
func Songs() (l []string) {
	for id := range scores {
		l = append(l, id)
	}
	return
}

// Sounds lists the names of all effects.
func Sounds() (l []string) {
	for id := range sounds {
		l = append(l, id)
	}
	return
}

// Knows tells whether there is an effect of a name, HasSong whether there is a tune.
func Knows(name string) bool { s, _ := effect(name); return s != nil || jamOf(name) != nil }

// HasSong tells whether there is a tune.
func HasSong(name string) bool {
	id, _, _ := strings.Cut(name, "@")
	return scores[id] != ""
}

// songOf reads a tune once; "home@night" is the arrangement of home for the night.
func songOf(name string) *song {
	bookMu.Lock()
	defer bookMu.Unlock()
	if s := book[name]; s != nil {
		return s
	}
	id, how, _ := strings.Cut(name, "@")
	src := scores[id]
	if src == "" {
		return nil
	}
	s := parse(src, how)
	book[name] = s
	return s
}

// Tune changes the music: what plays becomes silent, then the other begins. "" is silence.
func (e *Engine) Tune(name string) {
	var s *song
	if name != "" {
		s = songOf(name)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.now != nil && e.now.id == name && !e.now.over {
		return
	}
	if p := e.now; p != nil {
		p.fadeTo(0, 1.1)
		e.old = append(e.old, p)
		e.now = nil
	}
	if s == nil {
		return
	}
	for i, p := range e.old { // it is still fading out
		if p.id == name && !p.over {
			p.fadeTo(1, 1.2)
			e.old = append(e.old[:i], e.old[i+1:]...)
			e.now = p
			return
		}
	}
	if p := e.kept[name]; p != nil && e.T-p.left < 90*Rate/block {
		delete(e.kept, name)
		p.over, p.loud, p.l, p.from, p.hits = false, 0, p.l[:0], p.from[:0], p.hits[:0]
		p.fadeTo(1, 2)
		e.now = p
		return
	}
	p := newPlayer(s, name, e.seed.bits())
	if len(e.old) > 0 {
		p.wait = int(0.8 * Rate)
	}
	e.now = p
}

// Beat begins a tune with its first bar at this moment and has a beat every so many sixtieths of a second: for plays in which one has to
// keep time.
func (e *Engine) Beat(name string, per int) {
	s := songOf(name)
	if s == nil || per < 1 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if p := e.now; p != nil {
		p.fadeTo(0, 0.25)
		e.old = append(e.old, p)
	}
	delete(e.kept, name)
	e.now = newPlayer(s, name, e.seed.bits())
	e.now.pace = 3600 / float32(per) / s.bpm
}

// Mood changes what is around: rain, wind, the sea, birds..., or how the music sounds.
func (e *Engine) Mood(name string, n int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	v := float32(min(max(n, 0), 100)) / 100
	switch name {
	case "pace": // 100 is as written, 0 half as fast, and it may be more
		e.pace = 0.5 + float32(max(n, 0))/200
	case "layer":
		e.layer = n
	default:
		e.air.set(name, v)
	}
}

// Volume sets how loud music and effects are, 0..100.
func (e *Engine) Volume(music, sfx int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	f := func(n int) float32 { v := float32(min(max(n, 0), 100)) / 100; return v * v * 1.15 }
	e.musicT, e.sfxT = f(music), f(sfx)
}

// effect finds a sound; the number behind a name of a tuned one says how many semitones higher it is.
func effect(name string) (*sound, float32) {
	if s := sounds[name]; s != nil {
		return s, 0
	}
	if who, ok := strings.CutPrefix(name, "voice_"); ok { // strangers share a voice, everyone at a height of their own
		n := 0
		for _, c := range who {
			n = n*7 + int(c)
		}
		return sounds["voice"], float32(n%11 - 5)
	}
	k := len(name)
	for k > 0 && name[k-1] >= '0' && name[k-1] <= '9' {
		k--
	}
	n := 0
	for _, c := range name[k:] {
		n = n*10 + int(c-'0')
	}
	return sounds[name[:k]], float32(n)
}

// Play plays an effect: vol 0..100, pan -100..100. "jam_guitar" is somebody who plays along with the music for the next second; whoever
// wants to hear more asks again.
func (e *Engine) Play(name string, vol, pan int) {
	s, up := effect(name)
	e.mu.Lock()
	defer e.mu.Unlock()
	if j := jamOf(name); j != nil {
		e.jam.ask(j, name, float32(vol)/100, float32(pan)/100)
		return
	}
	if s == nil {
		e.Lost++
		return
	}
	e.play(s, name, float32(vol)/100, float32(pan)/100, up)
}

func (e *Engine) play(s *sound, key string, vol, pan, up float32) {
	if vol <= 0 {
		return
	}
	if t, ok := e.last[key]; ok && e.T-t < Rate/50/block { // the same thing twice in one moment is only loud
		return
	}
	e.last[key] = e.T
	if len(e.hits) > 28 {
		e.hits = append(e.hits[:0], e.hits[1:]...)
	}
	h := strike(s, vol*(1+0.07*e.seed.white()), pan*0.8, up, e.seed.bits())
	h.key = key
	e.hits = append(e.hits, h)
}

func (e *Engine) block() {
	e.T++
	b := &e.b
	*b = buses{}
	n := 0
	for _, p := range e.old {
		p.render(b, e.pace, e.layer)
		if p.over {
			p.left = e.T
			e.kept[p.id] = p
		} else {
			e.old[n] = p
			n++
		}
	}
	e.old = e.old[:n]
	if len(e.kept) > 6 {
		clear(e.kept)
	}
	if p := e.now; p != nil {
		if p.render(b, e.pace, e.layer); p.s.t60 != e.room.t60 || p.s.soft != e.room.soft {
			if len(e.old) == 0 {
				e.room.set(p.s.t60, p.s.soft)
			}
		}
		e.echo.n = min(max(int(p.s.echo*60*Rate/p.s.bpm), 2000), Rate-block)
	}
	duck := float32(0)
	var fl, fr, wet [block]float32
	n = 0
	for _, h := range e.hits {
		var l, r [block]float32
		h.render(&l, &r)
		for k := range l {
			fl[k] += l[k]
			fr[k] += r[k]
			wet[k] += (l[k] + r[k]) * h.rev * 0.5
		}
		if h.s.duck > 0 && float32(h.age)/Rate < h.s.long*0.8 {
			duck = max(duck, h.s.duck)
		}
		if !h.dead {
			e.hits[n] = h
			n++
		}
	}
	e.hits = e.hits[:n]
	e.jam.render(e, &fl, &fr, &wet)
	e.air.render(&fl, &fr, &wet)
	e.duck += (duck - e.duck) * 0.02
	e.chorus.run(&b.chorus, &b.l, &b.r)
	e.echo.run(&b.echo, &b.l, &b.r)
	// the music goes through a wall if there is one, and is as loud as wanted
	m0, s0 := e.music*(1-e.duck), e.sfx
	e.music += (e.musicT - e.music) * 0.004
	e.sfx += (e.sfxT - e.sfx) * 0.02
	m1, s1 := e.music*(1-e.duck), e.sfx
	e.muffle += (e.air.v[aMuffle] - e.muffle) * 0.006
	if e.muffle > 0.01 {
		cut := float32(17000 * math.Exp2(-5*float64(e.muffle)))
		for i := range e.low {
			e.low[i].set(cut, 0.6)
		}
		for k := range b.l {
			b.l[k] = e.low[0].low(b.l[k])
			b.r[k] = e.low[1].low(b.r[k])
			b.room[k] = e.low[2].low(b.room[k])
		}
	}
	var wl, wr [block]float32
	for k := range wet { // a little less at the bottom, a little more air: small loudspeakers like that
		for i, p := range [2]*float32{&b.l[k], &b.r[k]} {
			x := *p
			e.tilt[i] += (x - e.tilt[i]) * 0.0165
			e.tilt[i+2] += (x - e.tilt[i+2]) * 0.42
			*p = x - e.tilt[i]*0.36 + (x-e.tilt[i+2])*0.4
		}
		m, s := m0+(m1-m0)*float32(k)/block, s0+(s1-s0)*float32(k)/block
		wet[k] = wet[k]*s*0.9 + b.room[k]*m
		b.l[k] = b.l[k]*m + fl[k]*s
		b.r[k] = b.r[k]*m + fr[k]*s
	}
	e.room.run(&wet, &wl, &wr, 0.9)
	for k := range b.l {
		// nothing below what can be heard, and no edges where it gets too loud
		x, y := b.l[k]+wl[k], b.r[k]+wr[k]
		e.keep[0] += (x - e.keep[0]) * 0.003
		e.keep[1] += (y - e.keep[1]) * 0.003
		e.out[2*k], e.out[2*k+1] = bound(x-e.keep[0]), bound(y-e.keep[1])
	}
}

// bound rounds off what would be too loud.
func bound(x float32) float32 {
	const from = 0.6
	switch {
	case x > from:
		x = (x - from) / (1 - from)
		return from + (1-from)*x/(1+x)*0.98
	case x < -from:
		return -bound(-x)
	}
	return x
}

// Fill writes the next samples, left and right in turn.
func (e *Engine) Fill(out []float32) {
	for len(out) > 0 {
		if e.at == len(e.out) {
			e.mu.Lock()
			e.block()
			e.mu.Unlock()
			e.at = 0
		}
		n := copy(out, e.out[e.at:])
		e.at += n
		out = out[n:]
	}
}

// Read gives the same as bytes: 32 bit floating point numbers, the lowest byte first.
func (e *Engine) Read(b []byte) (int, error) {
	n := len(b) / 4
	for i := 0; i < n; {
		if e.at == len(e.out) {
			e.mu.Lock()
			e.block()
			e.mu.Unlock()
			e.at = 0
		}
		for e.at < len(e.out) && i < n {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(e.out[e.at]))
			e.at++
			i++
		}
	}
	return n * 4, nil
}
