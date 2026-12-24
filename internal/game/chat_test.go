package game

import (
	"testing"
)

// meet puts him next to somebody and lets him begin to talk.
func meet(w *World, id string) *Folk {
	f := w.folkOf(id)
	p := w.places["shop"]
	if id == "oracle" {
		p = w.places["die"]
	}
	in := p.Spots["in"]
	w.goTo(p.ID, in[0]+20, in[1], Right)
	f.put(p, in[0]+44, in[1])
	f.rest = false
	return f
}

// Every tale of every neighbour can be told to its end, gives what it promises, and brings him back to where he was.
func TestTales(t *testing.T) {
	for _, d := range folkDefs {
		if len(tales[d.ID]) != 3 {
			t.Errorf("%s has %d tales", d.ID, len(tales[d.ID]))
		}
		for n, q := range tales[d.ID] {
			g, w := playing(t)
			w.Flags["ending"] = 1
			f := meet(w, d.ID)
			fr := w.Friends[d.ID]
			fr.Met, fr.P, fr.Step, fr.Day = true, q.from, n, w.Clock.Day()
			if w.taleOf(f) != q {
				t.Errorf("%s does not begin %q", d.ID, q.title.En)
				continue
			}
			here, bag, looks := w.here, len(w.Bag), len(w.Looks)
			done := false
			w.run(&w.hero.Actor, true, func(s *S) { w.tell(s, f, q); done = true })
			for i := 0; !done && i < 12000; i++ {
				if i%9 == 0 && w.talk != nil {
					if i%4 == 0 && len(w.talk.opts) > 0 {
						g.press(KDown)
					}
					g.press(KA)
				} else {
					g.idle(1)
				}
			}
			switch {
			case !done:
				t.Errorf("%s: %q does not end", d.ID, q.title.En)
			case w.here != here || w.light != nil:
				t.Errorf("%s: %q does not lead back: %s", d.ID, q.title.En, w.here.ID)
			case fr.Step != n+1:
				t.Errorf("%s: %q does not count", d.ID, q.title.En)
			case len(w.Bag) == bag && len(w.Looks) == looks && len(w.Seeds) == 0:
				t.Errorf("%s: %q gives nothing", d.ID, q.title.En)
			}
			w.leave()
		}
	}
}

// Talking about everything there is to talk about, for a while, with everybody.
func TestChat(t *testing.T) {
	for i, d := range folkDefs {
		g, w := playing(t)
		f := meet(w, d.ID)
		fr := w.Friends[d.ID]
		w.add(d.Ask[0], 3, 2)
		w.add("berry", 5, 1)
		fr.Wish = d.Ask[0]
		r := NewRand(uint64(i + 3))
		seen := map[string]bool{}
		for range 40 {
			if g.Top() != Screen(g.stack[0]) {
				g.press(KMenu)
				g.idle(20)
				continue
			}
			if !w.hero.busy() {
				f.put(w.hero.Place, w.hero.X>>8+24, w.hero.Y>>8)
				f.rest = false
				w.run(&w.hero.Actor, true, func(s *S) { w.chat(s, f) })
			}
			for range 400 {
				g.idle(1)
				if q := w.talk; q != nil && q.shown < q.total {
					q.shown = q.total
				}
				if q := w.talk; q != nil && q.up == 12 {
					for _, o := range q.opts {
						seen[o.text] = true
					}
					for range r.N(len(q.opts) + 1) {
						g.press(KDown)
					}
					g.press(KA)
					break
				}
				if g.Top() != Screen(g.stack[0]) {
					g.idle(20)
					g.press(KA)
					break
				}
			}
		}
		if !fr.Met || fr.P < 5 {
			t.Errorf("%s: met %v, friendship %d after a long talk", d.ID, fr.Met, fr.P)
		}
		t.Logf("%s: friendship %d, wish %q, %d things to say, known %v", d.ID, fr.P, fr.Wish, len(seen), fr.Known)
		w.leave()
	}
}

// There is always something to say, whatever the weather and the hour.
func TestLines(t *testing.T) {
	_, w := playing(t)
	for _, d := range folkDefs {
		f := meet(w, d.ID)
		w.Friends[d.ID].P = 90
		said := map[string]int{}
		for range 60 {
			said[w.lineFor(f).En]++
		}
		if len(said) < 6 {
			t.Errorf("%s has only %d things to say", d.ID, len(said))
		}
		if len(firstWords[d.ID]) == 0 || thanks[d.ID][2].En == "" || d.ID != "oracle" && len(replies[d.ID]) == 0 {
			t.Errorf("%s has no first words, no thanks or no replies", d.ID)
		}
	}
	for _, d := range folkDefs { // what they wish for and like exists
		for _, i := range d.Ask {
			if Items[i] == nil {
				t.Errorf("%s wishes for %q, which does not exist", d.ID, i)
			}
		}
		for _, k := range append(append([]string{}, d.Like...), d.Hate...) {
			n := 0
			for _, i := range Items {
				if i.Has(k) {
					n++
				}
			}
			if n == 0 {
				t.Errorf("nothing is %q for %s", k, d.ID)
			}
		}
	}
}
