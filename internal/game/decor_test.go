package game

import (
	"testing"
	"time"
)

// Everything that stands in a new house stands where the player could have put it, too; and nothing gets lost when he moves it.
func TestFurnishing(t *testing.T) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 18, 0, 0, 0, time.UTC))
	w := stageWorld(g, 1, 3, 600, Sunny)
	d := newDecor(g, "living").(*decor)
	count := func() (n int) {
		for _, r := range w.Rooms {
			n += len(r.Pieces)
		}
		for _, k := range w.Store {
			n += k
		}
		return
	}
	all := count()
	for i, r := range homePlan {
		d.room = i
		for _, q := range append([]*Piece{}, w.Rooms[r.ID].Pieces...) {
			if s := d.fits(w, q); s != "" {
				t.Errorf("%s: %s at %d,%d: %s", r.ID, q.ID, q.X, q.Y, s)
				continue
			}
			was := *q
			d.grab(w, q)
			d.y = footOf(d.cell(w), &was)
			d.row = rowOf(&was)
			d.follow(w)
			if abs(q.X-was.X) > 1 || q.Y != was.Y || q.On != was.On {
				t.Errorf("%s: %s moved from %v to %v", r.ID, q.ID, was, *q)
			}
			d.release(w)
			if d.hold != nil {
				t.Fatalf("%s: %s cannot be put back: %s", r.ID, q.ID, d.say)
			}
		}
	}
	if n := count(); n != all {
		t.Fatalf("%d pieces became %d", all, n)
	}
	d.room = 0
	d.grab(w, w.Rooms["living"].Pieces[2])
	d.store(w)
	if n := count(); n != all {
		t.Fatalf("%d pieces became %d in the drawer", all, n)
	}
	for len(d.past) > 0 {
		d.undo(w)
	}
	if n := count(); n != all {
		t.Fatalf("%d pieces became %d after undoing", all, n)
	}
}
