package game

// Passages between places. The land is seen from above, houses and sights from the side. Towards a sight the camera turns until the sky
// comes down; how a house is entered depends on the house (see curtains.go).

// change moves him to another place with the right passage.
func (w *World) change(place string, x, y, dir int) {
	p := w.places[place]
	if p == nil || w.g.wipe != nil || w.g.tilt != nil {
		return
	}
	if place == "die" {
		w.passRound()
		return
	}
	do := func() { w.goTo(place, x, y, dir) }
	from, to := w.here.Side() != nil, p.Side() != nil
	if from != to && (w.here.Spot != nil || p.Spot != nil) {
		w.g.Tilt(from, do)
		return
	}
	house := p
	if w.here.House != nil {
		house = w.here
	}
	w.through(house.ID, from, do)
}

// Enter brings him into a place by its usual way and waits until the picture is there.
func (s *S) Enter(place string) {
	w := s.W
	if p := w.places[place]; p != nil && w.here != p {
		q := p.Spots["in"]
		w.change(place, q[0], q[1], Right)
		s.Wait(2)
	}
}

// visit goes from the land to a sight, and remembers where he came from.
func (w *World) visit(spot string) {
	p := w.places[spot]
	if p == nil || w.here == p {
		return
	}
	if w.here == w.land {
		hx, hy := w.hero.Px()
		p.Spots["back"] = [2]int{hx, hy}
	}
	q := p.Spots["in"]
	w.change(spot, q[0], q[1], Right)
}

// Out leaves a house or a sight.
func (s *S) Out() {
	if s.W.here != s.W.land {
		s.W.goOut()
		s.Wait(2)
	}
}

func (w *World) goOut() {
	switch {
	case w.here.ID == "die":
		w.passRound()
	case w.here.Spot != nil:
		q := w.here.Spots["back"]
		x, y := w.land.Near(q[0], q[1], 14)
		w.change("land", x, y, Front)
	case w.here.House != nil:
		q, ok := w.land.Spots["door:"+w.here.ID]
		if !ok {
			q = w.land.Spots["home"]
		}
		w.change("land", q[0], q[1], Front)
	}
}

// crossDoor: whoever walks through an opening is on the other side.
func (w *World) crossDoor() {
	h := w.hero
	x, y := h.Px()
	switch {
	case w.here.House != nil:
		if x < w.here.House.Exit && h.Dir == Left {
			w.goOut()
		}
	case w.here.Spot != nil:
		if x < 10 && h.Dir == Left {
			w.goOut()
		}
	case h.Dir == Away:
		for _, t := range w.here.Things {
			if t.Use != "door" || t.Hidden {
				continue
			}
			ax, ay, aw, ah := t.area()
			if x > ax-3 && x < ax+aw+3 && y > ay && y < ay+ah+7 {
				w.openDoor(t)
				return
			}
		}
	}
}

// openDoor: what is behind a door on the land.
func (w *World) openDoor(t *Thing) {
	if w.g.wipe != nil || w.g.tilt != nil {
		return
	}
	if t.Arg == "mine" {
		w.g.Sound("door")
		w.playGame("miner")
		return
	}
	if p := w.places[t.Arg]; p != nil {
		q := p.Spots["in"]
		w.change(t.Arg, q[0], q[1], Right)
		w.stat("door")
	}
}
