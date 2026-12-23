package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Postcard is a picture of a place for the contact sheets.
type Postcard struct {
	Name string
	Pic  *px.Canvas
}

// LandPicture shows the whole land, every n-th pixel.
func LandPicture(n int) *px.Canvas {
	p := newLand()
	paintSeason(0, 1, 128)
	v := newView()
	o := px.NewCanvas(p.W/n, p.H/n)
	for y := 0; y < p.H; y += ViewH {
		for x := 0; x < p.W; x += ViewW {
			v.X, v.Y = x, y
			v.Draw(&Scene{Place: p, Minute: 640, Season: 1})
			for j := 0; j < ViewH; j += n {
				for i := 0; i < ViewW; i += n {
					if (y+j)/n < o.H && (x+i)/n < o.W {
						o.P[(y+j)/n*o.W+(x+i)/n] = v.C.P[j*ViewW+i]
					}
				}
			}
		}
	}
	return o
}

// Postcards shows sights at different hours and seasons.
func Postcards() (l []Postcard) {
	p := newLand()
	v := newView()
	for _, q := range []struct {
		n, spot string
		min     int
		s       Season
		w       Weather
	}{{"home_morning", "home", 480, 0, Sunny}, {"farm", "farm", 640, 1, Sunny}, {"plaza_evening", "plaza", 1120, 2, Sunny}, {"plaza_night", "stall", 1320, 1, Sunny}, {"forest", "camp", 700, 0, Sunny}, {"owl_night", "owl", 1380, 2, Sunny}, {"beach", "beach", 900, 1, Sunny},
		{"pier", "pier", 1060, 1, Sunny}, {"mine", "door:mine", 600, 3, Snow}, {"home_winter", "home", 1180, 3, Snow}, {"station", "station", 1150, 0, Rain}, {"glade", "glade", 420, 0, Sunny}, {"windmill", "windmill", 1000, 2, Sunny}, {"spring_water", "spring", 760, 1, Sunny}, {"fall", "", 760, 1, Sunny}} {
		x, y := 118*8, 44*8
		if q.spot != "" {
			x, y = p.Spots[q.spot][0], p.Spots[q.spot][1]
		}
		paintSeason(q.s, q.s, 0)
		v.Aim(p, x, y-16)
		v.Draw(&Scene{Place: p, Minute: q.min, Season: q.s, Weather: q.w, T: 100})
		v.L.Fall(v.C)
		c := px.NewCanvas(W, H)
		v.Double(c)
		l = append(l, Postcard{"place_" + q.n, c})
	}
	paintSeason(0, 1, 128)
	return
}
