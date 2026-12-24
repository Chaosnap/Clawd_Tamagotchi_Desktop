package game

import "time"

// DoorCards takes pictures of the ways into the houses, sixteen moments each.
func DoorCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	for i, id := range []string{"home", "library", "lighthouse", "teahouse", "arcade", "workshop", "tailor", "greenhouse"} {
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
		w.change(id, in[0], in[1], Right)
		every := 3
		if g.tilt == nil {
			every = 2
		}
		l = append(l, g.strip(num(450+i*2)+"_into_"+id, every))
		if g.wait(60); i == 1 || i == 2 {
			w.goOut()
			l = append(l, g.strip(num(451+i*2)+"_out_of_"+id, every))
		}
	}
	return
}
