package snd

// The band plays a song.

type player struct {
	s     *song
	id    string // with its arrangement
	tick  float64
	next  int
	round int
	wait  int // samples of silence that are left
	l     []*voice
	free  []*voice
	from  []int // the track of every voice
	hits  []*hit
	loud  float32 // fading in and out
	to    float32
	step  float32
	seed  uint32
	wave  float32
	over  bool
	left  int64   // when it was left, in blocks
	solo  int     // only this track, counted from 1; 0: all
	pace  float32 // its own, see Beat; 0: that of the engine
}

func newPlayer(s *song, id string, seed uint32) *player {
	return &player{s: s, id: id, loud: 1, to: 1, seed: seed | 1}
}

// fadeTo lets it become louder or softer over so many seconds.
func (p *player) fadeTo(v, seconds float32) {
	p.to = v
	p.step = 1
	if seconds > 0 {
		p.step = block / (seconds * Rate)
	}
}

func (p *player) dice() uint32 {
	d := dice(p.seed)
	v := d.bits()
	p.seed = uint32(d)
	return v
}

// buses are where sounds go: directly, into the room, into the chorus and into the echo.
type buses struct{ l, r, room, chorus, echo [block]float32 }

func (p *player) render(b *buses, pace float32, layer int) {
	s := p.s
	if p.loud != p.to {
		if p.loud < p.to {
			p.loud = min(p.loud+p.step, p.to)
		} else {
			p.loud = max(p.loud-p.step, p.to)
		}
		if p.loud == 0 && p.to == 0 {
			p.over = true
			return
		}
	}
	if p.pace > 0 {
		pace = p.pace
	}
	ticks := float64(s.bpm*pace) * beat / 60 / Rate
	switch {
	case p.wait > 0:
		if p.wait -= block; p.wait <= 0 {
			p.tick, p.next, p.round = 0, 0, 0
		}
	default:
		end := p.tick + ticks*block
		for p.next < len(s.events) && float64(s.events[p.next].at) < end {
			p.begin(&s.events[p.next], ticks, layer)
			p.next++
		}
		p.tick = end
		if end >= float64(s.long) {
			p.tick += float64(s.back - s.long)
			p.next = 0
			for p.next < len(s.events) && s.events[p.next].at < s.back {
				p.next++
			}
			if p.round++; s.rest >= 0 && p.round >= s.times {
				p.wait = int(s.rest*Rate) + int(p.dice()%(Rate*8))
			}
		}
	}
	bend := float32(0)
	if s.wow > 0 {
		p.wave += block * 0.43 / Rate
		if p.wave > 64 {
			p.wave -= 64
		}
		bend = s.wow * (sine(p.wave) + 0.4*sine(p.wave*2.7))
	}
	n := 0
	for i, v := range p.l {
		var l, r [block]float32
		v.bend = bend
		v.render(&l, &r)
		rev, cho, del := v.rev*0.5, v.cho*0.5, v.del*0.5
		for k := range l {
			b.l[k] += l[k] * p.loud
			b.r[k] += r[k] * p.loud
			m := (l[k] + r[k]) * p.loud
			b.room[k] += m * rev
			b.chorus[k] += m * cho
			b.echo[k] += m * del
		}
		if v.dead {
			p.free = append(p.free, v)
		} else {
			p.l[n], p.from[n] = v, p.from[i]
			n++
		}
	}
	p.l, p.from = p.l[:n], p.from[:n]
	n = 0
	for _, h := range p.hits {
		var l, r [block]float32
		h.render(&l, &r)
		for k := range l {
			b.l[k] += l[k] * p.loud
			b.r[k] += r[k] * p.loud
			b.room[k] += (l[k] + r[k]) * p.loud * h.rev * 0.5
		}
		if !h.dead {
			p.hits[n] = h
			n++
		}
	}
	p.hits = p.hits[:n]
}

func (p *player) begin(e *event, ticks float64, layer int) {
	t := &p.s.tracks[e.tr]
	if t.layer > layer || p.solo > 0 && p.solo != e.tr+1 {
		return
	}
	d := dice(p.dice())
	vel := e.vel * (1 + 0.06*p.s.hum*d.white())
	if t.hit != nil {
		if len(p.hits) > 24 {
			return
		}
		h := strike(t.hit, vel*t.vel*p.s.gain, t.pan, 0, d.bits())
		if h.rev = max(h.rev, 0.08); t.rev >= 0 {
			h.rev = t.rev
		}
		p.hits = append(p.hits, h)
		return
	}
	long := int(float64(e.long) / ticks)
	if e.glide {
		for i := len(p.l) - 1; i >= 0; i-- {
			if v := p.l[i]; p.from[i] == e.tr && v.age < v.len+block*8 && v.gone < block*12 {
				v.to, v.len, v.gone = e.note, v.age+long, 0
				return
			}
		}
	}
	if len(p.l) >= 48 { // the one that is softest goes
		k := 0
		for i, v := range p.l {
			if v.level*v.vel*v.mul < p.l[k].level*p.l[k].vel*p.l[k].mul {
				k = i
			}
		}
		p.free = append(p.free, p.l[k])
		p.l = append(p.l[:k], p.l[k+1:]...)
		p.from = append(p.from[:k], p.from[k+1:]...)
	}
	var v *voice
	if n := len(p.free); n > 0 {
		v, p.free = p.free[n-1], p.free[:n-1]
	} else {
		v = &voice{}
	}
	v.start(t.p, e.note, vel, t.pan, long, d.bits())
	v.mul = t.vel * t.vel * p.s.gain
	if t.rev >= 0 {
		v.rev = t.rev
	}
	if t.cho >= 0 {
		v.cho = t.cho
	}
	if t.del >= 0 {
		v.del = t.del
	}
	p.l, p.from = append(p.l, v), append(p.from, e.tr)
}
