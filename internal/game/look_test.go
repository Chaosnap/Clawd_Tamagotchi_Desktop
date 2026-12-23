package game

import (
	"testing"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func TestLooks(t *testing.T) {
	for _, l := range Looks {
		for p, n := range map[string]string{"h_": l.Hat, "f_": l.Face, "s_": l.Suit, "n_": l.Neck, "b_": l.Back} {
			if n != "" && !px.Has(p+n) {
				t.Errorf("%s: no %s%s", l.ID, p, n)
			}
		}
		if skinByID[l.Skin] == nil {
			t.Errorf("%s: no skin %s", l.ID, l.Skin)
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: %v", l.ID, r)
				}
			}()
			NewDoll().Draw(&Pose{}, &l.Outfit, 0)
			NewDoll().Draw(&Pose{Back: true}, &l.Outfit, 0)
		}()
	}
	if len(Looks) < 120 {
		t.Error("only", len(Looks), "looks")
	}
}

func TestClips(t *testing.T) {
	d := NewDoll()
	for n, c := range Clips {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: %v", n, r)
				}
			}()
			for i := 0; i < c.Len*2; i += 3 {
				p := c.At(i, nil)
				d.Draw(&p, &Outfit{}, i)
			}
		}()
	}
	if len(Clips) < 90 {
		t.Error("only", len(Clips), "actions")
	}
}
