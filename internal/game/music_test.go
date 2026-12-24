package game

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/snd"
)

// listener is a speaker that knows what the real one can play.
type listener struct {
	t    *testing.T
	seen map[string]bool
	tune string
	beat int
	mood map[string]int
	n    int // sounds
}

func newListener(t *testing.T) *listener {
	return &listener{t: t, seen: map[string]bool{}, mood: map[string]int{}}
}

func (l *listener) unknown(what, name string) {
	if !l.seen[what+name] {
		l.seen[what+name] = true
		l.t.Errorf("there is no %s %q", what, name)
	}
}

func (l *listener) Play(name string, _, _ int) {
	l.n++
	if !snd.Knows(name) {
		l.unknown("sound", name)
	}
}

func (l *listener) Tune(name string) {
	if l.tune = name; name != "" && !snd.HasSong(name) {
		l.unknown("tune", name)
	}
}

func (l *listener) Beat(name string, per int) {
	l.Tune(name)
	l.beat = per
}

func (l *listener) Mood(name string, n int) {
	if l.mood[name] = n; name != "layer" && name != "pace" && !slices.Contains(snd.AirNames(), name) {
		l.unknown("mood", name)
	}
}

func (l *listener) Volume(int, int) {}

// Every sound that is named in the program exists.
func TestSoundNames(t *testing.T) {
	files, _ := os.ReadDir(".")
	call := regexp.MustCompile(`(?:\bSound|\bsoundAt|\.Play|\bnoise|\.sound|stepSound|passSounds = map\[[a-z]+\]string)[({]`)
	word := regexp.MustCompile(`"([a-z][a-z_0-9]*)"`)
	n := 0
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f.Name())
		s := string(b)
		for _, at := range call.FindAllStringIndex(s, -1) {
			depth, end := 0, at[1]-1
			for ; end < len(s); end++ {
				if s[end] == '(' || s[end] == '{' {
					depth++
				} else if s[end] == ')' || s[end] == '}' {
					if depth--; depth == 0 {
						break
					}
				}
			}
			for _, q := range word.FindAllStringSubmatch(s[at[1]-1:end], -1) {
				if name := q[1]; !strings.HasSuffix(name, "_") && !snd.Knows(name) && !strings.Contains(s[max(0, at[0]-6):at[0]], "func ") {
					t.Errorf("%s: there is no sound %q", f.Name(), name)
				}
				n++
			}
		}
	}
	for id, c := range Clips {
		for _, k := range c.Keys {
			for _, q := range k.Sounds {
				if !snd.Knows(q) {
					t.Errorf("movement %s: there is no sound %q", id, q)
				}
			}
		}
	}
	for _, v := range jams {
		if !snd.Knows("jam_" + v) {
			t.Errorf("nobody can play %q", v)
		}
	}
	t.Logf("%d names of sounds", n)
}

// Wherever he is, whatever the hour and the weather: there is a tune for it.
func TestScore(t *testing.T) {
	g, w := playing(t)
	count := map[string]int{}
	check := func(what string) {
		q := w.score()
		if count[q]++; q == "" || !snd.HasSong(q) {
			t.Errorf("%s: there is no tune %q", what, q)
		}
		var h hearing
		w.around(&h)
		for i, v := range h[:hLayer] {
			if v < 0 || v > 100 {
				t.Errorf("%s: %s is %d", what, hearNames[i], v)
			}
		}
	}
	for s := range 4 {
		for _, sky := range []Weather{Sunny, Rain, Snow, Storm, Windy} {
			for _, min := range []int{120, 420, 720, 1100, 1250, 1400} {
				w = stageWorld(g, Season(s), 2, min, sky)
				for id, p := range w.places {
					w.here = p
					check(id)
				}
				w.here = w.land
				for _, z := range zones {
					q, ok := w.land.Spots[z.Spot]
					if !ok {
						t.Fatalf("there is no place %q", z.Spot)
					}
					w.hero.put(w.land, q[0], q[1]+8)
					check(z.Spot)
				}
			}
		}
	}
	for _, q := range songList {
		if !snd.HasSong(q.ID) {
			t.Errorf("a record without music: %s", q.ID)
		}
	}
	for _, l := range []map[string]string{roomTunes, feastTunes, cueTunes} {
		for k, v := range l {
			if !snd.HasSong(v) {
				t.Errorf("%s: there is no tune %q", k, v)
			}
		}
	}
	for id := range feastTunes {
		if feastByID(id) == nil {
			t.Errorf("there is no feast %q", id)
		}
	}
	t.Log(count)
}

// The speaker hears only what changes, menus sound as if behind a wall, and records are heard where they are played.
func TestConduct(t *testing.T) {
	g, _ := playing(t)
	l := newListener(t)
	g.Snd = l
	w := stageWorld(g, 1, 4, 720, Sunny) // not on a feast day
	at := w.land.Spots["plaza"]
	w.goTo("land", at[0], at[1]+20, Front)
	g.wait(240)
	if l.tune != "plaza" {
		t.Errorf("at the plaza one hears %q", l.tune)
	}
	g.Push(newComputer(g, "bag"))
	g.wait(30)
	if l.mood["muffle"] < 40 || l.tune != "plaza" {
		t.Errorf("behind the menu: muffled by %d, tune %q", l.mood["muffle"], l.tune)
	}
	g.Pop()
	g.wait(30)
	if l.mood["muffle"] != 0 {
		t.Errorf("without the menu it is still muffled by %d", l.mood["muffle"])
	}
	in := w.places["home"].Spots["in"]
	w.goTo("home", in[0], in[1], Front)
	g.wait(60)
	if l.tune != "home" || l.mood["roof"] != 100 {
		t.Errorf("at home one hears %q, roof %d", l.tune, l.mood["roof"])
	}
	w.spin("disco", "home", 4)
	g.wait(60)
	if l.tune != "disco" {
		t.Errorf("he has put on a record, and one hears %q", l.tune)
	}
	g.wait(320)
	if l.tune != "home" {
		t.Errorf("the record is over, and one hears %q", l.tune)
	}
}
