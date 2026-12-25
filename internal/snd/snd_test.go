package snd

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func bad(o []float32) (peak float32, wrong bool) {
	for _, v := range o {
		if v != v || math.IsInf(float64(v), 0) {
			return 0, true
		}
		peak = max(peak, v, -v)
	}
	return
}

func names() (l []string) {
	for _, id := range Songs() {
		l = append(l, id)
		if strings.Contains(scores[id], " night.") || strings.Contains(scores[id], " night=") {
			l = append(l, id+"@night")
		}
	}
	slices.Sort(l)
	return
}

// Every tune can be read, everybody in it has something to play, and it goes round without a hole or a crash.
func TestTunes(t *testing.T) {
	for _, id := range names() {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			s := songOf(id)
			if s.back < 0 || s.back >= s.long || len(s.harmony) == 0 {
				t.Fatalf("goes back to %d of %d, %d chords", s.back, s.long, len(s.harmony))
			}
			plays := make([]int, len(s.tracks))
			for i, e := range s.events {
				if plays[e.tr]++; i > 0 && e.at < s.events[i-1].at {
					t.Fatal("events are not in order")
				}
			}
			for i, n := range plays {
				if n == 0 && !strings.Contains(id, "@") { // at night some may be silent
					t.Errorf("%s has nothing to play", s.tracks[i].name)
				}
			}
			e := New()
			e.Volume(100, 0)
			e.music = e.musicT
			e.Tune(id)
			o := make([]float32, 14*Rate*2)
			e.Fill(o)
			if p, wrong := bad(o); wrong || p < 0.02 || p > 1 {
				t.Errorf("from the beginning: peak %.2f, broken %v", p, wrong)
			}
			p := e.now
			p.tick = float64(s.long - 2*beat)
			p.next = 0
			for p.next < len(s.events) && float64(s.events[p.next].at) < p.tick {
				p.next++
			}
			e.Fill(o)
			if p.round != 1 {
				t.Errorf("after the end it is in round %d", p.round)
			}
			if q, wrong := bad(o); wrong || q > 1 {
				t.Errorf("round the end: peak %.2f, broken %v", q, wrong)
			}
		})
	}
}

// Every effect can be heard, ends, and is not too loud.
func TestEffects(t *testing.T) {
	for _, n := range Sounds() {
		o := Try(n, 7)
		p, wrong := bad(o)
		end := len(o)
		for end > 0 && max(o[end-1], -o[end-1]) < 0.002 {
			end--
		}
		if wrong || p < 0.03 || p > 0.9 || end > 12*Rate { // above that it is torn, however soft it may seem to an ear that hears nothing deep
			t.Errorf("%s: peak %.2f, %.2f s, broken %v", n, p, float64(end)/2/Rate, wrong)
		}
	}
	for _, n := range AirNames() {
		if p, wrong := bad(TryAir(n, 3)); wrong || p > 0.9 {
			t.Errorf("in the air %s: peak %.2f, broken %v", n, p, wrong)
		}
	}
	for _, n := range Jams() {
		for _, tune := range []string{"", "home", "plaza", "notfound"} {
			if p, wrong := bad(TryJam(n, tune, 6)); wrong || p < 0.03 || p > 1 {
				t.Errorf("%s with %q: peak %.2f, broken %v", n, tune, p, wrong)
			}
		}
	}
}

// Beat keeps the time of the game exactly.
func TestBeat(t *testing.T) {
	e := New()
	e.Tune("home")
	e.Fill(make([]float32, Rate))
	e.Beat("lion", 30)
	e.Fill(make([]float32, 40*Rate*2)) // 80 beats
	if d := e.now.tick - 80*beat; e.now.id != "lion" || math.Abs(d) > 8 {
		t.Errorf("%s is %.1f ticks away from the beat of the game", e.now.id, d)
	}
	e.Tune("lion")
	if e.now.tick < 79*beat {
		t.Error("the same tune begins again")
	}
}

// Whoever leaves a place and comes back soon hears the tune go on.
func TestComingBack(t *testing.T) {
	e := New()
	b := make([]float32, 6*Rate*2)
	e.Tune("plaza")
	e.Fill(b)
	at := e.now.tick
	e.Tune("shop")
	e.Fill(b)
	e.Tune("plaza")
	if e.now.tick < at {
		t.Errorf("it begins at %.0f instead of %.0f", e.now.tick, at)
	}
	e.Tune("")
	e.Volume(0, 0)
	e.Fill(b)
	if p, _ := bad(b[len(b)/2:]); p > 0.001 {
		t.Errorf("silence has a peak of %.4f", p)
	}
}

// Many things at once do not stop anything.
func TestCrowd(t *testing.T) {
	e := New()
	for i, n := range AirNames() {
		if n != "muffle" {
			e.Mood(n, 60+i)
		}
	}
	e.Tune("lion")
	l := Sounds()
	slices.Sort(l)
	b := make([]float32, Rate/30*2)
	for i := range 300 {
		e.Play(l[i*7%len(l)], 100, i%200-100)
		e.Play("jam_drums", 100, 0)
		if i%40 == 0 {
			e.Tune([]string{"mine", "home@night", "boss", ""}[i/40%4])
			e.Mood("layer", i/40%3)
			e.Mood("pace", 80+i/4)
		}
		e.Fill(b)
		if p, wrong := bad(b); wrong || p > 1 {
			t.Fatalf("after %d: peak %.2f, broken %v", i, p, wrong)
		}
	}
	if e.Play("no such thing", 100, 0); e.Lost != 1 {
		t.Error("an unknown sound is not counted")
	}
}

func BenchmarkSecond(b *testing.B) {
	e := New()
	e.Tune("credits")
	e.Mood("rain", 80)
	e.Mood("sea", 80)
	o := make([]float32, Rate*2)
	for b.Loop() {
		e.Fill(o)
	}
}
