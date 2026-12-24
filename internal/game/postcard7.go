package game

import "time"

// AloneCards takes pictures of his life without the player.
func AloneCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
	var w *World
	// once: he has an idea, and when it looks right the picture is taken
	once := func(name, key, look string, s Season, min int, q Weather, place, spot string, dx, dy int, right func() bool, more int) {
		w = stageWorld(g, s, 3, min, q)
		w.Food, w.Rest, w.Fun = 620, 640, 600
		for id, f := range w.Friends {
			f.Met = id != "null"
		}
		for i := range 12 {
			p := w.dig("land", fieldSizes[0][0]+i%6, fieldSizes[0][1]+i/6)
			p.Crop, p.Gene, p.Age, p.Wet = []string{"radish", "carrot", "potato", "strawberry"}[i%4], [3]int{1, 1, 1}, 900+i*190, i%3*400
		}
		w.newAnimal("sheep", 1)
		w.Wear = LookOf(look).Outfit
		p := w.places[place]
		at := p.Spots[spot]
		x, y := p.Near(at[0]+dx, at[1]+dy, 14)
		w.goTo(place, x, y, Front)
		w.camAt = nil
		g.Swap(&play{})
		g.wait(30)
		g.toasts = nil
		w.auto, w.autoT = true, 9*60
		w.follow(ideaOf(key))
		n := 0
		for ; n < 60*60 && (right == nil || !right()); n++ {
			g.idle(1)
		}
		g.wait(more)
		l = append(l, g.snap(name))
	}
	does := func(clips ...string) func() bool {
		return func() bool {
			for _, c := range clips {
				if w.hero.set == c {
					return true
				}
			}
			return false
		}
	}
	once("350_alone_fish", "fishing", "sailor", 1, 1090, Sunny, "land", "pier", 0, -20, func() bool { return w.hero.holdT > 0 }, 30)
	once("351_alone_talk", "visit", "beanie", 0, 640, Sunny, "land", "plaza", 0, 0, func() bool {
		for _, f := range w.folk {
			if f.Place == w.here && f.bubbleT > 0 {
				return true
			}
		}
		return false
	}, 30)
	once("352_alone_race", "race", "starband", 0, 400, Sunny, "land", "door:moss", 10, 30, does("stretch"), 20)
	once("353_alone_hat", "hat", "farmer", 2, 700, Windy, "land", "plaza", -40, 30, func() bool { return w.hero.robe != nil }, 110)
	once("354_alone_stars", "stars", "beanie", 1, 1330, Sunny, "land", "lookout", 0, 0, does("telescope"), 90)
	once("355_alone_beds", "beds", "farmer", 1, 500, Sunny, "land", "farm", 0, 0, does("water", "harvest"), 24)
	once("356_alone_snow", "snowplay", "beanie", 3, 700, Snow, "land", "plaza", 20, 40, does("throw", "nap", "build"), 30)
	once("357_alone_bed", "bed", "plain", 2, 1380, Rain, "home", "in", 0, 0, func() bool { return w.hero.signT > 40 && w.hero.set == "bed" }, 10)
	once("358_alone_fire", "seafire", "plain", 1, 1180, Sunny, "land", "beach", 0, 0, does("sit", "guitar"), 200)
	once("359_alone_sheep", "sheep", "farmer", 0, 640, Sunny, "land", "pasture", 0, 0, does("nap"), 60)
	w.autoT = 100
	once("360_alone_start", "clouds", "plain", 0, 560, Sunny, "land", "home", 0, 20, does("lookup"), 60)
	w.autoT = 100
	g.wait(10)
	l[len(l)-1] = g.snap("360_alone_start")
	return
}
