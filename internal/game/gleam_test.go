package game

import (
	"testing"
	"time"
)

// TestGleam: there is a roof above the woods and nowhere else, and light comes through it in some places, none of them on a trunk.
func TestGleam(t *testing.T) {
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, 700, Sunny)
	q := w.land.roof()
	if q != w.land.roof() {
		t.Error("it is worked out again every time")
	}
	for _, n := range []string{"home", "plaza", "farm", "beach"} {
		if at := w.land.Spots[n]; q.at(at[0], at[1]) != 0 {
			t.Errorf("%s: a roof of %d", n, q.at(at[0], at[1]))
		}
	}
	if at := w.land.Spots["owl"]; q.at(at[0], at[1]) < 100 {
		t.Errorf("the owl: a roof of %d", q.at(at[0], at[1]))
	}
	if len(q.gaps) < 20 || len(q.gaps) > 200 {
		t.Errorf("%d gaps", len(q.gaps))
	}
	for _, k := range q.gaps {
		if q.at(k.x, k.y) < 170 {
			t.Errorf("%v: it is not in the wood", k)
		}
		for _, o := range w.land.Things {
			if o.S.F[0].H > 24 && abs(o.X-k.x) < 5 && abs(o.Y-k.y) < 4 {
				t.Errorf("%v: a trunk stands in it", k)
			}
		}
	}
	for _, p := range w.places {
		if p.G == nil && p.roof() != nil {
			t.Errorf("%s has a wood", p.ID)
		}
	}
	t.Logf("%d gaps", len(q.gaps))
}
