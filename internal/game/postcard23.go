package game

import (
	"strings"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// plant fills the field with what grows in a season: every column a crop, every row a little older; the last one is ripe.
func (w *World) plant(s Season, fields int) {
	w.Fields = fields
	f := fieldSizes[fields-1]
	var l []*Crop
	for _, c := range cropOrder {
		if strings.ContainsRune(c.Seasons, rune('0'+int(s))) {
			l = append(l, c)
		}
	}
	for x := range f[2] {
		for y := range f[3] {
			p := w.dig("land", f[0]+x, f[1]+y)
			p.Crop = l[x%len(l)].ID
			p.Age = p.need() * y / max(1, f[3]-1)
			if y&1 == 0 {
				p.Wet = 900
			}
		}
	}
}

// farmWorld is a farm where somebody has worked for a year.
func farmWorld(g *Game, s Season, min int, q Weather) *World {
	w := stageWorld(g, s, 3, min, q)
	w.Food, w.Rest, w.Fun, w.Coins = 820, 640, 700, 3200
	w.fillFlag("scarecrow")
	w.Tools["can"], w.Tools["hoe"] = 3, 3
	for _, k := range []string{"cow", "cow", "sheep", "sheep", "goat", "pig", "chicken", "chicken", "chicken", "duck", "duck"} {
		w.newAnimal(k, 2)
	}
	w.plant(s, 4)
	return w
}

// FarmCards takes pictures of the farm: the field in every season, the animals, the greenhouse, and all that can grow.
func FarmCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 5, 4, 12, 5, 0, 0, time.UTC))
	shot := func(name string) {
		g.toasts = nil
		l = append(l, g.snap(name))
	}
	field := func(w *World, name string, bx, by int, do string) {
		x, y := w.bedPx(w.land, bx, by)
		w.goTo("land", x+16, y-4, Left)
		g.Swap(&play{})
		g.wait(60)
		if do != "" {
			w.run(&w.hero.Actor, false, func(s *S) { s.Do(do) })
			g.wait(26)
		}
		shot(name)
	}
	for i, q := range []struct {
		name string
		min  int
		w    Weather
		do   string
	}{{"spring", 520, Sunny, "water"}, {"summer", 1120, Sunny, "harvest"}, {"autumn", 1050, Rain, "hoe"}, {"winter", 700, Snow, "sow"}} {
		w := farmWorld(g, Season(i), q.min, q.w)
		if i == 1 {
			for k := range 3 {
				w.Sprinklers = append(w.Sprinklers, Drop{ID: "sprinkler", Place: "land", X: (92+k*4)*16 + 8, Y: 42*16 + 9})
			}
		}
		if i == 2 { // it has not been looked after
			for k, p := range w.Plots {
				p.Weed, p.Dead = k%7 == 2, k%11 == 5
			}
		}
		field(w, num(200+i)+"_field_"+q.name, 96, 42, q.do)
	}
	w := farmWorld(g, 0, 640, Sunny)
	at := w.land.Spots["pasture"]
	x, y := w.land.Near(at[0], at[1]+30, 14)
	w.goTo("land", x, y, Right)
	g.wait(500)
	shot("204_pasture")
	w = farmWorld(g, 3, 1230, Snow)
	for i, h := range []string{"barn", "coop"} {
		in := w.places[h].Spots["in"]
		w.goTo(h, in[0]+60, in[1], Right)
		g.wait(400)
		shot(num(205+i) + "_" + h)
	}
	for i := range greenBeds {
		p := w.dig("greenhouse", i, 0)
		p.Crop = cropOrder[i*5%len(cropOrder)].ID
		p.Age, p.Wet = p.need()*(1+i%4)/4, 900*(i&1)
	}
	in := w.places["greenhouse"].Spots["in"]
	w.goTo("greenhouse", in[0]+70, in[1], Right)
	g.wait(60)
	shot("207_greenhouse")
	// a garden as one has it after some springs: a row of each, most of it ripe, a friend who looks over the fence
	w = farmWorld(g, 0, 575, Sunny)
	w.Wear = LookOf("farmer").Outfit
	f := fieldSizes[3]
	for i, id := range []string{"wheat", "pea", "tulip", "cabbage", "strawberry", "radish", "carrot"} {
		for x := range f[2] {
			if i >= f[3] {
				break
			}
			p := w.dig("land", f[0]+x, f[1]+i)
			p.Crop, p.Age, p.Wet = id, 0, 900
			p.Age = p.need()
			if (x*7+i*5)%6 == 0 {
				p.Age = p.need() * 3 / 4
			}
		}
	}
	field(w, "210_garden", 95, 43, "water")
	// all of them as they grow
	for page := range 2 {
		o := px.NewCanvas(W, H)
		o.Fill(px.Pal[px.Grass[4]])
		for i, c := range cropOrder[page*15 : min(len(cropOrder), page*15+15)] {
			x, y := i%3*213, i/3*72
			o.Rect(x+2, y+46, 209, 10, px.Earth[3])
			s := px.Get("p_" + c.ID)
			for k, q := range s.F {
				o.Draw(q, x+24+k*42, y+50, px.Opt{W: q.W * 2, H: q.H * 2})
			}
			px.Text10.Center(o, x, y+58, 213, Items[c.ID].Name.String(), px.Wood[8])
		}
		l = append(l, Postcard{num(208+page) + "_crops", o})
	}
	return
}
