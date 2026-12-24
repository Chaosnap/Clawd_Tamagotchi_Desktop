package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Postcard is a picture of the window.
type Postcard struct {
	Name string
	Pic  *px.Canvas
}

type noStore struct{}

func (noStore) Read(string) []byte         { return nil }
func (noStore) Write(string, []byte) error { return nil }
func (noStore) Remove(string)              {}

type noSpeaker struct{}

func (noSpeaker) Play(string, int, int) {}
func (noSpeaker) Tune(string)           {}
func (noSpeaker) Beat(string, int)      {}
func (noSpeaker) Mood(string, int)      {}
func (noSpeaker) Volume(int, int)       {}

// Blank makes a game without files and sound, for tests and pictures.
func Blank(now time.Time) *Game { return New(noStore{}, noSpeaker{}, now) }

// stageWorld makes a world for a picture: his own time, a day of a season, a time and a weather.
func stageWorld(g *Game, season Season, day, min int, q Weather) *World {
	w := newWorld(pick("Clawd", "小克"), [2]int{}, true, 42)
	w.Stay = true
	for _, r := range homePlan {
		w.fillFlag("room:" + r.ID)
	}
	w.Clock.Civ = int64((int(season)*7+day-1)*1440 + min)
	g.enter(w, 0)
	w.plan = dayWeather{W: q, From: 0, To: 1440}
	w.plan.fill(func(i, n int) int {
		if i == 6 { // an ordinary one of its kind
			return n - 1
		}
		return n / 2
	})
	w.settleAir()
	w.colours()
	return w
}

func (w *World) fillFlag(k string) {
	if w.Flags == nil {
		w.Flags = map[string]int{}
	}
	w.Flags[k] = 1
}

// Postcards takes pictures of places at all times of the day.
func Postcards() (l []Postcard) {
	g := Blank(time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC))
	var w *World
	set := func(place, spot string, dx, dy int, s Season, min int, q Weather, change func(a *Air)) {
		w = stageWorld(g, s, 3, min, q)
		if change != nil {
			change(&w.airTo)
			w.air = w.airTo
		}
		p := w.places[place]
		at := p.Spots[spot]
		if spot == "" {
			at = [2]int{0, 0}
		}
		x, y := p.Near(at[0]+dx, at[1]+dy, 14)
		w.hero.put(p, x, y)
		w.here = p
		w.camX, w.camY = x, y-10
		if p.Side() != nil {
			w.camY = y - 28
		}
	}
	run := func(n int) {
		for range n {
			w.T++
			w.hero.tick(w)
			w.sky()
			w.tickAir()
			w.tickDust()
		}
	}
	shot := func(name, place, spot string, dx, dy int, s Season, min int, q Weather) {
		set(place, spot, dx, dy, s, min, q, nil)
		run(160)
		w.bolt = 999
		w.paint(g.C)
		c := px.NewCanvas(W, H)
		copy(c.P, g.C.P)
		l = append(l, Postcard{name, c})
	}
	air := func(name, place, spot string, dx, dy int, s Season, min, bolt int, change func(a *Air)) {
		set(place, spot, dx, dy, s, min, Sunny, change)
		run(160)
		w.bolt, w.boltAt = bolt, 90
		w.paint(g.C)
		c := px.NewCanvas(W, H)
		copy(c.P, g.C.P)
		l = append(l, Postcard{name, c})
	}
	// film shows one part of the picture in eight steps, to see how things move
	film := func(name, place, spot string, dx, dy int, s Season, min, step int, change func(a *Air)) {
		set(place, spot, dx, dy, s, min, Sunny, change)
		run(120)
		w.bolt = 999
		c := px.NewCanvas(4*240, 2*200)
		for i := range 8 {
			run(step)
			w.paint(g.C)
			for y := range 198 {
				copy(c.P[(i/4*200+y)*c.W+i%4*240:][:238], g.C.P[(y+90)*W+200:])
			}
		}
		l = append(l, Postcard{name, c})
	}
	shot("01_home_morning", "land", "home", 0, 0, 0, 440, Sunny)
	shot("02_home_dusk", "land", "home", -30, 10, 2, 1100, Sunny)
	shot("03_home_snow_night", "land", "home", 0, 10, 3, 1250, Snow)
	shot("04_plaza_noon", "land", "plaza", 0, 0, 1, 720, Sunny)
	shot("05_plaza_evening", "land", "plaza", 0, 0, 1, 1150, Sunny)
	shot("06_plaza_night_rain", "land", "plaza", -60, 0, 2, 1300, Rain)
	shot("07_forest_morning", "land", "owl", 0, 0, 0, 480, Sunny)
	shot("08_camp_night", "land", "camp", 0, 0, 1, 1320, Sunny)
	shot("09_beach_sunset", "land", "beach", 0, 0, 1, 1090, Sunny)
	shot("10_pier_fog", "land", "pier", 0, 0, 2, 420, Fog)
	shot("11_waterfall", "land", "", 960, 300, 0, 620, Sunny)
	shot("12_farm", "land", "farm", 60, 0, 1, 540, Windy)
	shot("13_living_day", "home", "in", 40, 0, 0, 600, Sunny)
	shot("14_living_night", "home", "in", 60, 0, 3, 1260, Snow)
	shot("15_kitchen", "home", "in", 220, 0, 1, 1080, Sunny)
	shot("16_lab_night", "home", "in", 380, 0, 1, 1380, Sunny)
	shot("17_bedroom_night", "home", "in", 60, -88, 1, 1350, Sunny)
	shot("18_studio", "home", "in", 220, -88, 0, 900, Cloudy)
	shot("19_attic", "home", "in", 390, -88, 2, 1200, Storm)
	shot("20_shop", "shop", "in", 90, 0, 0, 700, Sunny)
	shot("21_tailor", "tailor", "in", 80, 0, 0, 1230, Sunny)
	shot("22_teahouse", "teahouse", "in", 110, 0, 2, 1000, Rain)
	shot("23_library", "library", "in", 110, 0, 3, 1300, Sunny)
	shot("24_arcade", "arcade", "in", 100, 0, 0, 1300, Sunny)
	shot("25_workshop", "workshop", "in", 90, 0, 0, 800, Sunny)
	shot("26_lake_sunset", "lake", "in", 120, 0, 2, 1095, Sunny)
	shot("27_lake_night", "lake", "in", 150, 0, 1, 1340, Sunny)
	shot("28_seaside_day", "seaside", "in", 100, 0, 1, 700, Sunny)
	shot("29_peak_night", "peak", "in", 80, 0, 1, 1380, Sunny)
	shot("30_glade", "glade", "in", 70, 0, 0, 540, Sunny)
	shot("31_spring_snow", "spring", "in", 90, 0, 3, 1130, Snow)
	shot("32_campfire", "campfire", "in", 90, 0, 1, 1290, Sunny)
	shot("33_die", "die", "in", 100, 0, 0, 0, Sunny)

	air("40_drizzle", "land", "home", 0, 0, 0, 660, 999, func(a *Air) { *a = Air{Cloud: 200, Rain: 80, Wind: 50, Way: 1, Wet: 150, Puddle: 20, Temp: 12} })
	air("41_downpour_dusk", "land", "plaza", 0, 0, 1, 1120, 999, func(a *Air) { *a = Air{Cloud: 250, Rain: 240, Wind: 130, Way: -1, Wet: 256, Puddle: 220, Temp: 18} })
	air("42_thunder", "land", "home", 0, 0, 1, 1260, 2, func(a *Air) {
		*a = Air{Cloud: 256, Rain: 230, Storm: 240, Wind: 190, Way: 1, Wet: 256, Puddle: 200, Temp: 18}
	})
	air("43_sun_shower", "land", "plaza", -20, 20, 0, 900, 999, func(a *Air) {
		*a = Air{Cloud: 100, Rain: 110, Wind: 40, Way: 1, Wet: 230, Puddle: 160, Temp: 16, Bow: 200}
	})
	air("44_light_snow", "land", "plaza", 0, 0, 3, 640, 999, func(a *Air) { *a = Air{Cloud: 190, Snow: 90, Wind: 30, Way: 1, White: 140, Temp: -2} })
	air("45_blizzard_night", "land", "home", 0, 0, 3, 1230, 999, func(a *Air) { *a = Air{Cloud: 250, Snow: 250, Wind: 220, Way: -1, White: 240, Temp: -6} })
	air("46_morning_fog", "land", "farm", 20, 0, 0, 400, 999, func(a *Air) { *a = Air{Cloud: 120, Fog: 230, Wind: 12, Way: 1, Wet: 60, Temp: 7} })
	air("47_fog_night", "land", "plaza", 0, 0, 2, 1290, 999, func(a *Air) { *a = Air{Cloud: 150, Fog: 200, Wind: 12, Way: 1, Wet: 60, Temp: 9} })
	air("48_autumn_wind", "land", "owl", 0, 0, 2, 960, 999, func(a *Air) { *a = Air{Cloud: 90, Wind: 230, Way: 1, Temp: 14} })
	air("49_noon_heat", "land", "beach", 0, 0, 1, 780, 999, func(a *Air) { *a = Air{Cloud: 20, Wind: 30, Way: 1, Temp: 34, Heat: 220} })
	air("50_frost", "land", "farm", 0, 0, 3, 440, 999, func(a *Air) { *a = Air{Cloud: 20, Wind: 20, Way: 1, White: 70, Temp: -3, Frost: 230} })
	air("51_aurora", "peak", "in", 100, 0, 3, 1400, 999, func(a *Air) { *a = Air{Cloud: 20, Wind: 40, Way: 1, White: 180, Temp: -6, Aurora: 230} })
	air("52_meteors", "lake", "in", 120, 0, 1, 1380, 999, func(a *Air) { *a = Air{Cloud: 10, Wind: 20, Way: 1, Temp: 19, Meteor: 256} })
	air("53_fireflies", "land", "spring", 0, 0, 1, 1310, 999, func(a *Air) { *a = Air{Cloud: 20, Wind: 20, Way: 1, Temp: 21} })
	air("54_lake_rain", "lake", "in", 120, 0, 0, 700, 999, func(a *Air) { *a = Air{Cloud: 220, Rain: 170, Wind: 60, Way: 1, Wet: 250, Puddle: 100, Temp: 12} })
	air("55_sea_storm", "seaside", "in", 120, 0, 1, 1000, 2, func(a *Air) {
		*a = Air{Cloud: 256, Rain: 230, Storm: 240, Wind: 200, Way: -1, Wet: 256, Puddle: 200, Temp: 18}
	})
	air("56_lake_fog", "lake", "in", 100, 0, 2, 420, 999, func(a *Air) { *a = Air{Cloud: 120, Fog: 210, Wind: 12, Way: 1, Wet: 60, Temp: 7} })
	air("57_lake_noon", "lake", "in", 100, 0, 1, 760, 999, func(a *Air) { *a = Air{Cloud: 90, Wind: 60, Way: 1, Temp: 24} })
	air("58_window_rain", "home", "in", 60, 0, 2, 1040, 999, func(a *Air) { *a = Air{Cloud: 230, Rain: 200, Wind: 60, Way: 1, Wet: 250, Puddle: 100, Temp: 12} })
	air("59_window_evening", "home", "in", 130, -88, 1, 1050, 999, func(a *Air) { *a = Air{Cloud: 30, Wind: 60, Way: 1, Temp: 24} })
	air("60_window_moon", "home", "in", 60, -88, 3, 1420, 999, func(a *Air) { *a = Air{Cloud: 10, Wind: 20, Way: 1, White: 180, Temp: -4} })
	air("61_petals", "land", "wish", 0, 10, 0, 700, 999, func(a *Air) { *a = Air{Cloud: 60, Wind: 120, Way: 1, Temp: 17} })

	air("62_lake_left", "lake", "in", 0, 0, 2, 1000, 999, func(a *Air) { *a = Air{Cloud: 230, Rain: 190, Wind: 60, Way: 1, Wet: 256, Puddle: 180, Temp: 12} })
	air("63_spring_night", "spring", "in", 90, 0, 3, 1300, 999, func(a *Air) { *a = Air{Cloud: 30, Wind: 20, Way: 1, White: 220, Temp: -4} })
	air("64_wish_night", "land", "camp", 0, 0, 2, 1300, 999, func(a *Air) { *a = Air{Cloud: 30, Wind: 60, Way: 1, Temp: 11} })

	film("70_film_rain", "land", "home", 0, 0, 1, 1140, 3, func(a *Air) { *a = Air{Cloud: 250, Rain: 200, Wind: 120, Way: 1, Wet: 256, Puddle: 220, Temp: 18} })
	film("71_film_snow", "land", "home", 0, 0, 3, 1140, 5, func(a *Air) { *a = Air{Cloud: 250, Snow: 160, Wind: 60, Way: 1, White: 200, Temp: -3} })
	film("72_film_wind", "land", "owl", 0, 10, 2, 900, 8, func(a *Air) { *a = Air{Cloud: 90, Wind: 230, Way: 1, Temp: 14} })
	film("73_film_fire", "campfire", "in", 90, 0, 1, 1290, 6, nil)
	film("74_film_lake", "lake", "in", 120, 0, 1, 1090, 8, nil)
	return
}

// LandPicture draws the whole land, one pixel for n x n.
func LandPicture(n int) *px.Canvas {
	g := Blank(time.Unix(0, 0))
	w := stageWorld(g, 0, 3, 720, Sunny)
	return w.landPicture(n)
}

func (w *World) landPicture(n int) *px.Canvas {
	p := w.land
	c := px.NewCanvas(p.W/n, p.H/n)
	for y := range c.H {
		for x := range c.W {
			c.P[y*c.W+x] = px.Pal[p.G.Chunk(x*n>>7, y*n>>7).P[(y*n&127)<<7|x*n&127]]
		}
	}
	for _, t := range p.Things {
		q := t.S
		if w.season() == 3 && bareSprite[q] != nil {
			q = bareSprite[q]
		}
		f := q.F[0]
		c.Draw(f, t.X/n, (t.Y-t.Lift)/n, px.Opt{Flip: t.Flip, W: max(1, f.W/n), H: max(1, f.H/n)})
	}
	return c
}
