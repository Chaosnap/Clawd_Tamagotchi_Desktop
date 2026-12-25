package game

import (
	"testing"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// TestHours: from minute to minute the light changes a little and never jumps, in every season and with every moon, over midnight too.
func TestHours(t *testing.T) {
	for i := 1; i < len(hours); i++ {
		if hours[i].min <= hours[i-1].min {
			t.Fatalf("row %d comes too early", i)
		}
	}
	at := func(min int, season Season, phase int) hour {
		h := hourOf(solar(min, season), &Air{})
		h.moonlight(phase)
		return h
	}
	for season := range Season(4) {
		for _, phase := range [3]int{0, 7, 14} {
			for m := range 1440 {
				a, b := at(m, season, phase), at(m+1, season, phase)
				for k := range 3 {
					if d := abs(a.amb[k] - b.amb[k]); d > 9 {
						t.Errorf("season %d, minute %d: the light from everywhere jumps by %d", season, m, d)
					}
					if d := abs(a.sun[k] - b.sun[k]); d > 16 {
						t.Errorf("season %d, minute %d: the light of the sun jumps by %d", season, m, d)
					}
				}
			}
		}
	}
	for _, m := range [2]int{330, 1170} { // when the shadows change sides there are none
		h := at(m, 0, 14)
		if h.sun[0]+h.sun[1]+h.sun[2] >= 24 {
			t.Errorf("minute %d: shadows of %v change sides", m, h.sun)
		}
	}
	if a, b := at(1050, 3, 14), at(1050, 1, 14); a.darkness() <= b.darkness() {
		t.Errorf("half past five: winter %d is not darker than summer %d", a.darkness(), b.darkness())
	}
	for season := range Season(4) { // the light of noon and of midnight is the same all year
		if solar(720, season) < 700 || solar(720, season) > 760 || solar(0, season) != 0 {
			t.Errorf("season %d: noon is %d, midnight %d", season, solar(720, season), solar(0, season))
		}
	}
}

// TestSlant: shadows turn like the hand of a sundial.
func TestSlant(t *testing.T) {
	for m := range 1440 {
		if m == 329 || m == 330 || m == 1170 || m == 1169 {
			continue
		}
		a, fa, _ := slant(m)
		b, fb, _ := slant((m + 1) % 1440)
		if abs(a-b) > 6 || abs(fa-fb) > 2 {
			t.Errorf("minute %d: %d %d, then %d %d", m, a, fa, b, fb)
		}
	}
	if a, _, _ := slant(400); a < 200 {
		t.Errorf("in the morning a shadow is long, not %d", a)
	}
	if a, _, _ := slant(750); a > -30 {
		t.Errorf("at noon it can be seen, but it is %d", a)
	}
}

// TestWake: lamps and windows come on one after the other, all are on at night, and late at night most windows are dim.
func TestWake(t *testing.T) {
	v := &View{Min: 1140}
	lamp, house := px.Get("y_lamp"), px.Get("b2_cottage")
	for _, s := range []*px.Sprite{lamp, house} {
		first := map[int]bool{}
		for phase := range 40 {
			q := &Thing{S: s, Phase: phase * 7}
			last, begun := 0, 0
			for v.Dark = 0; v.Dark < 180; v.Dark++ {
				k := v.wake(q, s)
				if k < last {
					t.Errorf("%s: %d after %d", s.Name, k, last)
				}
				if k > 0 && last == 0 {
					begun = v.Dark
				}
				last = k
			}
			if last != 256 || begun < 10 {
				t.Errorf("%s: it comes on at %d and burns with %d", s.Name, begun, last)
			}
			first[begun] = true
		}
		if len(first) < 5 {
			t.Errorf("%s: only %d different moments", s.Name, len(first))
		}
	}
	v.Dark, v.Min = 180, 120
	if k := v.wake(&Thing{S: house}, house); k < 60 || k > 160 {
		t.Errorf("at two in the night a window has %d", k)
	}
	if k := v.wake(&Thing{S: lamp}, lamp); k != 256 {
		t.Errorf("and a street lamp %d", k)
	}
}
