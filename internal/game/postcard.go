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
func (noSpeaker) Mood(string, int)      {}
func (noSpeaker) Volume(int, int)       {}

// Blank makes a game without files and sound, for tests and pictures.
func Blank(now time.Time) *Game { return New(noStore{}, noSpeaker{}, now) }

// stageWorld makes a world for a picture: his own time, a day of a season, a time and a weather.
func stageWorld(g *Game, season Season, day, min int, q Weather) *World {
	w := newWorld("小克", [2]int{}, true, 42)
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
	shot := func(name, place, spot string, dx, dy int, s Season, min int, q Weather) {
		w := stageWorld(g, s, 3, min, q)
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
		for range 40 {
			w.T++
			w.hero.tick(w)
			w.tickDust()
		}
		w.paint(g.C)
		c := px.NewCanvas(W, H)
		copy(c.P, g.C.P)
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
