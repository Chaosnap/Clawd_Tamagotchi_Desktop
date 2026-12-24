package game

import "time"

// FolkCards takes pictures of talks with the neighbours and of their tales.
func FolkCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	n := 500
	shot := func(name string) {
		l = append(l, g.snap(num(n)+"_"+name))
		n++
	}
	begin := func(id, place, spot string, season Season, min int, p int) (*World, *Folk) {
		w := stageWorld(g, season, 3, min, Sunny)
		q := w.places[place].Spots[spot]
		w.goTo(place, q[0], q[1], Right)
		g.Swap(&play{})
		f := w.folkOf(id)
		x, y := w.here.Near(q[0]+24, q[1], 12)
		f.put(w.here, x, y)
		f.rest = false
		fr := w.Friends[id]
		fr.P, fr.Met = p, p > 0
		g.wait(30)
		g.toasts = nil
		return w, f
	}
	say := func(w *World, all bool) { // until somebody has said it, or asks
		for i := 0; i < 1500; i++ {
			g.idle(1)
			if q := w.talk; q != nil && q.up == 12 {
				q.shown = q.total
				if !all || len(q.opts) > 0 {
					break
				}
				g.press(KA)
			}
		}
		g.wait(12)
	}
	talk := func(w *World, f *Folk) {
		w.run(&w.hero.Actor, true, func(s *S) { w.chat(s, f) })
	}
	w, f := begin("moss", "land", "farm", 0, 560, 0)
	talk(w, f)
	say(w, false)
	shot("first_words")
	w, f = begin("fern", "land", "lotus", 1, 1100, 46)
	w.add("honey", 1, 2)
	w.Friends["fern"].Wish = "honey"
	talk(w, f)
	say(w, true)
	shot("menu")
	g.press(KA)
	g.wait(40)
	shot("wish")
	w, f = begin("pagu", "shop", "in", 0, 700, 30)
	talk(w, f)
	say(w, true)
	shot("shop")
	w, f = begin("kernel", "home", "guest", 3, 1200, 70)
	w.Daily["guest:kernel"] = 1190
	talk(w, f)
	say(w, true)
	shot("guest")
	for i, q := range []string{"moss", "pip", "bolt", "otto", "null", "kernel"} {
		w, f = begin(q, "land", "plaza", 0, 700, 85)
		w.Friends[q].Step = 2
		t := w.taleOf(f)
		w.talkingTo = f
		w.run(&w.hero.Actor, true, func(s *S) { w.tell(s, f, t) })
		seen := 0
		for k := 0; k < 6000 && seen < 2; k++ {
			g.idle(1)
			if d := w.talk; d != nil && d.up == 12 {
				d.shown = d.total
				if w.light != nil && g.tilt == nil {
					if seen++; seen == 2 {
						break
					}
				}
				g.press(KA)
			}
		}
		g.wait(16)
		shot("tale" + num(i) + "_" + q)
	}
	return
}
