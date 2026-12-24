package game

import "time"

// DoorCards takes pictures of the ways into the houses, sixteen moments each, and of some ways out of them.
func DoorCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	n := 450
	for _, id := range []string{"arcade <", "workshop <", "tailor <", "teahouse <", "shop <", "home", "library", "lighthouse", "greenhouse"} {
		id, out := id, false
		if i := len(id) - 2; id[i:] == " <" {
			id, out = id[:i], true
		}
		w := stageWorld(g, 0, 3, 700, Sunny)
		q, ok := w.land.Spots["door:"+id]
		if !ok {
			q = w.land.Spots["home"]
		}
		w.goTo("land", q[0], q[1], Away)
		g.Swap(&play{})
		g.wait(40)
		g.toasts = nil
		in := w.places[id].Spots["in"]
		every := 3
		if k, ok := turns[id]; !ok {
			every = 2
		} else if turnTicks[k] > 50 {
			every = 4
		}
		w.change(id, in[0], in[1], Right)
		l = append(l, g.strip(num(n)+"_into_"+id, every))
		if n++; out {
			g.wait(60)
			w.goOut()
			l = append(l, g.strip(num(n)+"_out_of_"+id, every))
			n++
		}
	}
	return
}
