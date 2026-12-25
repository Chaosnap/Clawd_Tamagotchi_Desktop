package game

import (
	"maps"
	"slices"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// pinboard is a large sheet for many small pictures: four side by side, four rows, each as large as the world is.
type pinboard struct {
	name  string
	n     int
	page  *px.Canvas
	pages []Postcard
}

const boardCols, boardRows = 4, 4

// pin adds the picture that the game shows now.
func (b *pinboard) pin(g *Game, name string) {
	const cw, ch = W / 2, H / 2
	k := b.n % (boardCols * boardRows)
	if k == 0 {
		b.page = px.NewCanvas(boardCols*cw, boardRows*ch)
		b.pages = append(b.pages, Postcard{b.name + num(b.n/(boardCols*boardRows)), b.page})
	}
	x0, y0 := k%boardCols*cw, k/boardCols*ch
	for y := range ch - 2 {
		for x := range cw - 2 {
			b.page.P[(y0+y)*b.page.W+x0+x] = g.C.P[y*2*W+x*2]
		}
	}
	if name != "" {
		b.page.Rect(x0, y0, px.Text10.Width(name)+6, 12, px.Ink[1])
		px.Text10.Text(b.page, x0+3, y0+1, name, px.Grey[7], -1)
	}
	b.n++
}

// row begins a new row.
func (b *pinboard) row() {
	for b.n%boardCols != 0 {
		b.n++
	}
}

// alone leaves only the world on the screen.
func (g *Game) alone() {
	for len(g.stack) > 1 {
		g.Pop()
	}
	g.wipe, g.tilt = nil, nil
	g.Swap(&play{})
	g.toasts = nil
}

// UseCards shows everything that can be done with the things of the world, four moments of each; then everything he can turn into.
func UseCards() []Postcard {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	b := &pinboard{name: "use"}
	late := map[string]int{"stars": 1290, "scope": 1290, "fire": 1240, "camp": 1290, "bed": 1320, "wish": 1200, "lamp": 1260}
	for _, id := range slices.Sorted(maps.Keys(uses)) {
		at := 700
		if q := late[id]; q > 0 {
			at = q
		}
		g.alone()
		w := stageWorld(g, 1, 3, at, Sunny)
		w.Coins, w.Food, w.Rest, w.Fun = 500, 700, 700, 600
		w.add("hay", 9, 0)
		w.add("compost", 9, 0)
		w.add("bread", 9, 0)
		var t *Thing
		where := ""
		for _, k := range slices.Sorted(maps.Keys(w.places)) {
			for _, q := range w.places[k].Things {
				if q.Use == id && !q.Hidden && t == nil && (id != "door" || q.Arg == "shop") {
					t, where = q, k
				}
			}
		}
		if t == nil {
			continue
		}
		x, y := w.places[where].Near(t.X-20, t.Y+12, 14)
		w.goTo(where, x, y, Right)
		g.wait(50)
		w.run(&w.hero.Actor, false, func(s *S) {
			ax, ay, aw, ah := t.area()
			q := target{thing: t, x: ax + aw/2, y: ay + ah}
			s.WalkTo(&q)
			w.actNow(s, &q)
		})
		b.row()
		for k, n := range []int{70, 80, 150, 300} {
			g.wait(n)
			s := ""
			if k == 0 {
				s = id + " " + where
			}
			b.pin(g, s)
		}
		w.stopAll()
	}
	b.row()
	for i, id := range morphOrder {
		g.alone()
		w := stageWorld(g, 0, 3, 640, Sunny)
		q := w.land.Spots["home"]
		w.goTo("land", q[0]-20, q[1]+40, Right)
		w.become(id, 9999)
		g.wait(30)
		if i&1 == 1 {
			g.hold(26, KRight)
		}
		b.pin(g, id)
	}
	return b.pages
}

// IdeaCards shows what he does when nobody steers: some moments of each of his ideas, whenever he begins with something else.
func IdeaCards() []Postcard {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	b := &pinboard{name: "idea"}
	for i, q := range ideas {
		g.alone()
		w := stageWorld(g, Season(i%4), 3, []int{640, 1000, 1170}[i%3], Sunny)
		w.Coins, w.Food, w.Rest, w.Fun = 500, 400, 500, 500
		for _, t := range []string{"net", "rod", "kite", "camera", "skateboard", "bubbles", "guitar", "umbrella"} {
			w.Tools[t] = 1
		}
		for _, k := range []string{"hay", "bread", "tomato", "potato", "bait"} {
			w.add(k, 9, 0)
		}
		if at, ok := w.land.Spots[gate[q.At]]; ok {
			w.goTo("land", at[0], at[1]+10, Right)
		} else if at, ok := w.land.Spots[q.At]; ok {
			w.goTo("land", at[0], at[1]+10, Right)
		}
		g.wait(20)
		w.auto = true
		b.row()
		g.toasts = nil
		w.follow(q)
		seen, last, done := 0, "", 0
		for t := 0; t < 60*70 && seen < boardCols && done < 100; t += 10 {
			w.auto = true
			g.idle(10)
			a := &w.hero.Actor
			if w.mind.plan != q.Key {
				done++
			}
			if a.set != last && a.set != "" && a.moved == 0 && g.tilt == nil {
				g.wait(24)
				s := ""
				if seen == 0 {
					s = q.Key + " " + w.here.ID
				}
				b.pin(g, s)
				seen++
			}
			last = a.set
		}
		if seen == 0 {
			b.pin(g, q.Key+" ?")
		}
		w.stopAll()
	}
	return b.pages
}
