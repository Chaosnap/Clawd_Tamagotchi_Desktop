package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// aim opens the camera and waits until it is there.
func (g *Game) aim() *lens {
	w := g.W
	w.run(&w.hero.Actor, false, func(s *S) { w.takePhoto(s) })
	g.wait(12)
	l, _ := g.Top().(*lens)
	return l
}

// LensCards takes pictures of the camera and of the album.
func LensCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 12, 5, 0, 0, time.UTC))
	world := func(s Season, min int, q Weather, place, spot string, dx, dy int) *World {
		w := stageWorld(g, s, 3, min, q)
		w.Food, w.Rest, w.Fun, w.Coins, w.Level = 820, 430, 650, 1280, 12
		p := w.places[place]
		at := p.Spots[spot]
		x, y := p.Near(at[0]+dx, at[1]+dy, 14)
		w.goTo(place, x, y, Front)
		w.camAt = nil
		for id, f := range w.Friends {
			f.Met, f.P = id != "null", 60
		}
		g.Swap(&play{})
		g.wait(150)
		g.toasts = nil
		return w
	}
	shot := func(name string) { l = append(l, g.snap(name)) }
	w := world(1, 725, Sunny, "land", "plaza", 0, 30)
	q := g.aim()
	if q == nil {
		return
	}
	shot("330_lens")
	q.open = true
	for i, n := range []string{"frame", "pose", "face", "tone", "edge", "stick"} {
		q.tab = i
		if i == 4 {
			q.edge = 1
		}
		g.wait(14)
		shot("33" + num(i+1) + "_lens_" + n)
	}
	q.open, q.edge, q.shape = false, 0, 3
	q.zoom = 1
	g.press(KTool)
	g.wait(170)
	shot("337_lens_call")
	q.zoom, q.shape, q.edge, q.pose = 2, 0, 1, 6
	q.stick = []sticker{{"x_heart", 60, 60, 4}, {"t:2", 360, 50, 4}, {"i_crown", 230, 96, 2}}
	g.wait(4)
	g.press(KA)
	g.wait(40)
	shot("338_lens_print")
	// every colour and every frame on one sheet
	sheet := func(name string, n int, f func(i int)) {
		o := px.NewCanvas(W, H)
		for i := range min(n, 12) {
			f(i)
			g.wait(2)
			t := shrink(g.C, q.fx, q.fy, q.fw, lensH, 156, 104)
			for y := range t.H {
				copy(o.P[(i/4*120+4+y)*W+i%4*160+2:], t.P[y*t.W:(y+1)*t.W])
			}
			px.Text10.Center(o, i%4*160, i/4*120+109, 160, []string{q.nameOf(tabTone, i), q.nameOf(tabEdge, i)}[b2i(name[2] == '0')], px.Wood[8])
		}
		l = append(l, Postcard{name, o})
	}
	q.stick, q.edge, q.tone, q.still = nil, 0, 0, true
	sheet("339_tones", len(tones), func(i int) { q.tone = i })
	q.tone = 0
	sheet("340_edges", len(edges), func(i int) { q.edge = i })
	q.still, q.edge = false, 0
	// some more photographs for the album
	for i, m := range [][4]int{{1080, 0, 0, 4}, {1290, 2, 2, 11}, {380, 1, 3, 3}, {725, 6, 8, 9}, {1140, 9, 10, 5}} {
		w.Clock.Civ += int64((m[0] - w.Clock.Min() + 1440) % 1440)
		w.airMin = -1
		q.tone, q.edge, q.shape, q.pose = m[1], m[2], i%3, 4+i*3
		g.wait(30)
		g.press(KA)
		g.wait(10)
	}
	g.press(KB)
	g.wait(20)
	g.toasts = nil
	w.Snaps[w.Album[2]].Star = true
	p := newComputer(g, "diary").(*computer)
	p.tab["diary"] = 3
	g.Push(p)
	g.wait(40)
	shot("341_album")
	g.Push(&viewer{l: w.Album, at: 0})
	g.wait(4)
	shot("342_viewer")
	g.Pop()
	g.Push(&giver{name: w.Album[0]})
	g.wait(20)
	shot("343_giver")
	g.Pop()
	g.Pop()
	g.Push(newNotice(g))
	g.wait(20)
	shot("344_theme")
	g.Pop()
	// at home, with pictures on the wall
	keep, snaps := w.Album, w.Snaps
	w = world(3, 1150, Snow, "home", "in", 60, 0)
	w.Album, w.Snaps = keep, snaps
	r := w.Rooms["living"]
	for i, n := range keep[:min(4, len(keep))] {
		r.Pieces = append(r.Pieces, &Piece{ID: "photo:" + num(snaps[n].Shape) + ":" + n, X: [4]int{22, 112, 136, 168}[i], Y: 50})
	}
	w.rebuildHome()
	g.wait(60)
	shot("345_hung")
	if q = g.aim(); q != nil {
		q.edge, q.shape, q.zoom, q.tone = 6, 1, 1, 1
		g.wait(20)
		shot("346_lens_home")
	}
	return
}
