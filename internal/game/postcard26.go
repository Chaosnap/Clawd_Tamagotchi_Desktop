package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// LightCards takes pictures of light and shadow: lamps, fires, windows, the sun when it stands low.
func LightCards() (l []Postcard) {
	g := Blank(time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC))
	shot := func(name, place, spot string, dx, dy int, s Season, min int, q Weather, change func(w *World)) {
		w := stageWorld(g, s, 3, min, q)
		p := w.places[place]
		at := p.Spots[spot]
		x, y := p.Near(at[0]+dx, at[1]+dy, 14)
		w.hero.put(p, x, y)
		w.here, w.camX, w.camY = p, x, y-10
		if p.Side() != nil {
			w.camY = y - 28
		}
		if change != nil {
			change(w)
		}
		for range 160 {
			w.T++
			w.hero.tick(w)
			w.sky()
			w.tickAir()
			w.tickDust()
		}
		w.bolt = 999
		w.paint(g.C)
		c := px.NewCanvas(W, H)
		copy(c.P, g.C.P)
		l = append(l, Postcard{name, c})
	}
	shot("1100_light_greenhouse_night", "land", "door:greenhouse", 14, 16, 0, 1330, Sunny, nil)
	shot("1101_light_greenhouse_dusk", "land", "door:greenhouse", 14, 16, 1, 1165, Sunny, nil)
	shot("1102_light_greenhouse_noon", "land", "door:greenhouse", 14, 16, 1, 760, Sunny, nil)
	shot("1103_light_greenhouse_snow", "land", "door:greenhouse", 14, 16, 3, 1320, Snow, nil)
	shot("1104_light_living", "home", "in", 60, 0, 3, 1300, Sunny, nil)
	shot("1105_light_fire", "home", "in", 100, 4, 3, 1300, Sunny, func(w *World) { // only the fire and the lamp on the floor
		for _, c := range w.here.House.Cells {
			c.Lamp = -1
		}
	})
	shot("1106_light_bedroom", "home", "in", 60, -88, 1, 1350, Sunny, nil)
	shot("1107_light_morning", "home", "in", 60, 0, 0, 520, Sunny, nil)
	shot("1108_light_camp", "land", "camp", 18, 12, 1, 1320, Sunny, nil)
	shot("1109_light_street", "land", "home", -36, 34, 1, 1330, Sunny, nil)
	shot("1110_light_plaza", "land", "plaza", 0, 0, 1, 1330, Sunny, nil)
	shot("1111_light_low_sun", "land", "home", -20, 14, 2, 1090, Sunny, nil)
	shot("1112_light_forest", "land", "owl", 0, 0, 0, 470, Sunny, nil)
	shot("1113_light_snow", "land", "home", 0, 10, 3, 1290, Snow, nil)
	shot("1114_light_rain", "land", "plaza", -60, 0, 2, 1300, Rain, nil)
	shot("1115_light_teahouse", "teahouse", "in", 110, 0, 2, 1300, Sunny, nil)
	shot("1116_light_library", "library", "in", 110, 0, 3, 1300, Sunny, nil)
	shot("1117_light_workshop", "workshop", "in", 90, 0, 0, 1300, Sunny, nil)
	shot("1118_light_arcade", "land", "door:arcade", 0, 20, 1, 1320, Sunny, nil)
	shot("1119_light_teahouse_out", "land", "door:teahouse", 10, 16, 1, 1320, Sunny, nil)
	shot("1120_light_noon", "land", "plaza", 0, 0, 1, 720, Sunny, nil)
	shot("1121_light_campfire", "campfire", "in", 90, 0, 1, 1290, Sunny, nil)
	for i, m := range []int{318, 336, 354, 390, 480, 720, 960, 1050, 1094, 1112, 1128, 1160} { // one day before the tea house
		shot(num(1122+i)+"_light_day_"+num(m), "land", "door:teahouse", 14, 20, 0, m, Sunny, nil)
	}
	shot("1134_light_dusk_home", "land", "home", -20, 24, 0, 1124, Sunny, nil)
	shot("1135_light_dusk_plaza", "land", "plaza", 0, 0, 0, 1122, Sunny, nil)
	shot("1136_light_late", "land", "home", -20, 24, 0, 60, Sunny, nil)
	inSun := func(near string) func(w *World) { // he stands where the light comes through the leaves
		return func(w *World) {
			at, best := w.land.Spots[near], 1<<30
			for _, k := range w.land.roof().gaps {
				if d := abs(k.x-at[0]) + abs(k.y-at[1]); d < best && w.land.Free(k.x, k.y, 14) {
					best = d
					w.hero.put(w.land, k.x, k.y)
					w.camX, w.camY = k.x, k.y-24
				}
			}
		}
	}
	for i, m := range []int{440, 560, 750, 930, 1070} {
		shot(num(1137+i)+"_light_wood_"+num(m), "land", [5]string{"owl", "glade", "owl", "camp", "owl"}[i], 0, 0, Season(i%3), m, Sunny, inSun([5]string{"owl", "glade", "owl", "camp", "owl"}[i]))
	}
	shot("1142_light_wood_mist", "land", "owl", 0, 0, 2, 430, Fog, inSun("owl"))
	shot("1143_light_wood_rain", "land", "owl", 0, 0, 1, 700, Rain, inSun("owl"))
	shot("1144_light_afternoon", "land", "home", -20, 24, 1, 1030, Sunny, nil)
	return
}
