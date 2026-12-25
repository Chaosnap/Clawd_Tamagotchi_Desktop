package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// scene collects what the view has to know.
func (w *World) scene() *Scene {
	if w.cleared != w.Fields {
		w.clearAcres()
	}
	s := &Scene{Place: w.here, Minute: w.Clock.Min(), Season: w.season(), Weather: w.weather(), Now: *w.nowAir(), Bolt: w.bolt, BoltAt: w.boltAt, T: w.T, Phase: w.moonPhase()}
	if l := w.light; l != nil { // a scene at another hour
		s.Minute, s.Weather, s.Now = l.min, Sunny, l.air
	}
	if !w.g.Set.Shake { // no flashes for those who do not want them
		s.Bolt = 999
	}
	for _, t := range w.here.Swings { // before him, so he sits on them
		row, z := t.hang(w.T, w.nowAir())
		s.Actors = append(s.Actors, seat{t, row, z})
	}
	s.Actors = append(s.Actors, w.hero)
	if a := w.angling; a != nil && w.here == a.place {
		s.Actors = append(s.Actors, stick{a})
		s.Water = a.draw
	}
	for _, f := range w.folk {
		if f.Place == w.here && !f.Unseen {
			s.Actors = append(s.Actors, f)
		}
	}
	for _, p := range w.pets {
		if p.Place == w.here {
			s.Actors = append(s.Actors, p)
		}
	}
	s.Actors = append(append(s.Actors, w.passing()...), w.cast...)
	for _, f := range w.fires {
		s.Fires = append(s.Fires, f.Glow)
	}
	s.Flat = w.drawFlat
	s.Front = w.drawFront
	s.Air = w.drawSky
	return s
}

// drawFlat paints what lies on the ground: footprints and beds of earth.
func (w *World) drawFlat(v *View) {
	for i := range w.prints {
		p := &w.prints[i]
		if p.t > 900 {
			continue
		}
		c := px.Sand[2]
		if w.season() == 3 {
			c = px.Grey[5]
		}
		v.Dot(p.x-5+i&1*8, p.y-1-i&1, 2, 1, c)
	}
	w.drawPlots(v)
	w.drawDrops(v)
	w.drawBits(v)
}

// drawFront paints what flies.
func (w *World) drawFront(v *View) {
	w.drawDust(v)
	if a := w.angling; a != nil && w.here == a.place {
		a.front(v)
	}
}

// paint draws the world on the canvas of the window.
func (w *World) paint(c *px.Canvas) {
	w.aim()
	v := w.g.view
	v.Draw(w.scene())
	v.Finish(c)
	w.toned(c.P)
}

// aim points the view at what the camera looks at, without painting.
func (w *World) aim() {
	v := w.g.view
	v.Zoom, v.day, v.hung, v.place = Wide, w.Clock.Day(), w.hung, w.here
	v.hats, v.led, v.minute = nil, w.led, w.Clock.Min()
	if w.feast != nil {
		v.hats = fineries[w.feast.ID].Hats
	} else if w.partying > 0 {
		v.hats = fineries["birthday"].Hats
	}
	v.found = 0
	for i, f := range fragPieces {
		v.found |= b2i(w.Flags["frag:"+f.ID] != 0) << i
	}
	n := w.measure()
	v.gauge = [4]int{n[0] * 20, n[1] * 2, n[2] * 20, n[3] * 1000 / 1440}
	if w.here.Side() != nil {
		v.Zoom = Near
		if w.afar {
			v.Zoom = Wide
		}
	}
	if h := w.here.House; h != nil && w.here.ID == "home" {
		for _, c := range h.Cells {
			c.Off = c.Shut || w.dark || w.Flags["off:"+c.ID] != 0
		}
	}
	x, y := w.camX, w.camY
	if w.camTo != nil {
		x, y = w.camTo[0], w.camTo[1]
	}
	at := [2]int{x << 4, y << 4}
	if w.fine[0]>>4 == x && w.fine[1]>>4 == y {
		at = w.fine
	}
	if w.quake > 0 && w.g.Set.Shake {
		at[0] += (w.T/2&1*2 - 1) << 4
	}
	v.Aim(w.here, at[0], at[1])
}
