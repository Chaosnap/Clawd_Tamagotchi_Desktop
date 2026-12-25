package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The wide land: 288 x 176 tiles of 8 pixels. It is made once from the plan below; scattered trees and flowers always grow at the same places.

const landW, landH = 288, 176

// lander helps to draw the plan; all numbers are tiles.
type lander struct {
	*Place
	g    *Ground
	keep []bool // nothing grows here
}

func (l *lander) each(x0, y0, x1, y1 int, f func(x, y int)) {
	for y := max(0, y0); y < min(landH, y1); y++ {
		for x := max(0, x0); x < min(landW, x1); x++ {
			f(x, y)
		}
	}
}

// blob paints an ellipse with an uneven border; rough: 0..100.
func (l *lander) blob(cx, cy, rx, ry, rough int, k uint8) {
	l.each(cx-rx-4, cy-ry-4, cx+rx+5, cy+ry+5, func(x, y int) {
		d := (x-cx)*(x-cx)*1000/(rx*rx) + (y-cy)*(y-cy)*1000/(ry*ry)
		if d < 1000+(noise(x*8, y*8, 40, cx+cy)-128)*rough/20 {
			l.g.set(x, y, k)
		}
	})
}

// road lays ground along points.
func (l *lander) road(width int, k uint8, pts ...[2]int) {
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		n := max(abs(b[0]-a[0]), abs(b[1]-a[1])) * 2
		for q := 0; q <= n; q++ {
			x, y := a[0]*8+(b[0]-a[0])*8*q/max(1, n), a[1]*8+(b[1]-a[1])*8*q/max(1, n)
			x, y = x+(noise(x*2, y*2, 60, 71)-128)/12, y+(noise(x*2, y*2, 60, 72)-128)/12
			for j := -width / 2; j <= (width-1)/2; j++ {
				for i := -width / 2; i <= (width-1)/2; i++ {
					u, v := (x+4)/8+i, (y+4)/8+j
					if o := l.g.At(u, v); o != plank && o != stairs && o != cliff && o != plaza && (!wet(o) || wet(k)) {
						l.g.set(u, v, k)
					}
				}
			}
		}
	}
}

func (l *lander) rect(x, y, w, h int, k uint8) {
	l.each(x, y, x+w, y+h, func(x, y int) { l.g.set(x, y, k) })
}

// clear keeps plants away.
func (l *lander) clear(x, y, w, h int) {
	l.each(x, y, x+w, y+h, func(x, y int) { l.keep[y*landW+x] = true })
}

// put adds a thing at a place in tiles and keeps the ground round it free.
func (l *lander) put(name string, x, y int) *Thing {
	t := l.Add(name, x*8+4, y*8+4)
	if f := t.S.Foot; len(f) == 4 {
		l.clear(x+f[0]/8-2, y+f[1]/8-2, f[2]/8+4, f[3]/8+5)
	} else {
		l.clear(x-1, y-1, 3, 3)
	}
	return t
}

// house puts a building with a door to a room.
func (l *lander) house(name, room string, x, y int, tag string) *Thing {
	t := l.put(name, x, y)
	t.Tag = tag
	d := px.Get(name)
	if len(d.Door) == 2 && room != "" {
		t.Use, t.Arg = "door", room
		l.Spots["door:"+room] = [2]int{t.X + d.Door[0], t.Y + d.Door[1] + 6}
		l.clear((t.X+d.Door[0])/8-2, (t.Y+d.Door[1])/8-1, 5, 5)
	}
	return t
}

func (l *lander) spot(name string, x, y int) { l.Spots[name] = [2]int{x*8 + 4, y*8 + 4} }

func newLand() *Place {
	l := &lander{Place: newPlace("land", T("The valley", "山谷"), landW*T8, landH*T8), g: newGround(landW, landH), keep: make([]bool, landW*landH)}
	l.G = l.g
	g := l.g

	// ---- heights: the mountains in the north
	edge := func(x, y0, wave, seed int) int { return y0 + (noise(x*8, 0, 150, seed)-128)*wave/128 }
	l.each(0, 0, landW, landH, func(x, y int) {
		h := 0
		if y < edge(x, 40, 5, 1) && (x < 142 || x > 168 || y < 34) {
			h = 1
		}
		if y < edge(x, 25, 4, 2) && x > 30 && x < 250 {
			h = 2
		}
		if y < 13+(noise(x*8, 0, 90, 3)-128)/60 && x > 130 && x < 176 {
			h = 3
		}
		g.Level[y*landW+x] = uint8(h)
	})
	// ---- kinds of ground
	coast := func(x int) int { return 154 + (noise(x*8, 0, 210, 5)-128)/22 + (noise(x*8, 0, 60, 6)-128)/60 }
	l.each(0, 0, landW, landH, func(x, y int) {
		k, c := grass, coast(x)
		switch {
		case y > c+9:
			k = deep
		case y > c:
			k = water
		case y > c-11-(noise(x*8, y*8, 90, 7)-128)/40 && x > 18 && x < 262:
			k = sand
		case x < 104 && y > 40 && y < 106 && noise(x*8, y*8, 120, 8)+min(0, (y-48)*12)+min(0, (98-y)*12)+min(0, (98-x)*10) > 92:
			k = forest
		case y < 26 && noise(x*8, y*8, 110, 9) > 118:
			k = rocky
		case x > 226 && y > 44 && y < 130 && noise(x*8, y*8, 140, 10) > 96:
			k = meadow
		}
		g.Kind[y*landW+x] = k
	})
	l.blob(60, 122, 27, 13, 16, water)
	l.blob(60, 122, 20, 8, 12, deep)
	l.blob(38, 112, 7, 5, 10, water) // the pond with the lotus
	l.blob(150, 126, 9, 4, 10, water)

	// cliffs: two tiles of rock per step below every edge
	for x := range landW {
		for y := landH - 2; y > 0; y-- {
			if d := g.level(x, y-1) - g.level(x, y); d > 0 {
				for j := 0; j < 2*d+1 && y+j < landH; j++ {
					g.set(x, y+j, cliff)
				}
			}
		}
	}
	// the river: from the waterfall into the lake and on to the sea
	l.road(5, water, [2]int{118, 8}, [2]int{119, 20}, [2]int{118, 30}, [2]int{121, 42}, [2]int{120, 52}, [2]int{112, 64}, [2]int{111, 74}, [2]int{104, 88}, [2]int{98, 100}, [2]int{88, 112}, [2]int{80, 120})
	l.road(5, water, [2]int{80, 126}, [2]int{94, 134}, [2]int{100, 142}, [2]int{104, 150}, [2]int{104, 160})
	for x := 114; x < 124; x++ { // where the river falls
		for y := range 60 {
			if g.At(x, y) == cliff && x >= 116 && x <= 121 {
				g.set(x, y, fall)
			}
		}
	}

	// ---- stairs
	stair := func(x, y, w int) { // straight up, though the edge of the rock is not
		top, end := landH, 0
		for i := range w {
			j := y
			for j > 0 && g.At(x+i, j) != cliff {
				j--
			}
			end = max(end, j)
			for j > 0 && g.At(x+i, j) == cliff {
				j--
			}
			top = min(top, j)
		}
		for j := top; j <= end; j++ {
			for i := range w {
				g.set(x+i, j, stairs)
			}
		}
	}
	stair(134, 52, 4)
	stair(150, 32, 4)
	stair(150, 20, 4)
	stair(208, 50, 4)
	stair(82, 50, 4)
	stair(204, 33, 4)

	// ---- the town
	l.each(130, 94, 170, 122, func(x, y int) {
		if d := (x-149)*(x-149)*100/(17*17) + (y-108)*(y-108)*100/(11*11); d < 100 {
			g.set(x, y, plaza)
		}
	})
	// ---- paths
	l.road(3, path, [2]int{150, 70}, [2]int{150, 82}, [2]int{148, 98})
	l.road(3, path, [2]int{152, 72}, [2]int{164, 73}, [2]int{176, 74}, [2]int{196, 74})
	l.road(3, path, [2]int{150, 72}, [2]int{140, 66}, [2]int{136, 52})
	l.road(2, path, [2]int{136, 41}, [2]int{146, 38}, [2]int{152, 34})
	l.road(2, path, [2]int{152, 26}, [2]int{152, 21})
	l.road(3, path, [2]int{133, 106}, [2]int{120, 104}, [2]int{112, 102}, [2]int{98, 102}, [2]int{92, 96}, [2]int{80, 88}, [2]int{66, 84}, [2]int{48, 86}, [2]int{30, 80})
	l.road(3, path, [2]int{80, 88}, [2]int{84, 74}, [2]int{82, 62}, [2]int{84, 52})
	l.road(2, path, [2]int{84, 41}, [2]int{84, 36})
	l.road(3, path, [2]int{120, 104}, [2]int{124, 88}, [2]int{116, 76}, [2]int{106, 74}, [2]int{94, 74}, [2]int{84, 74})
	l.road(3, path, [2]int{148, 118}, [2]int{140, 128}, [2]int{144, 138}, [2]int{146, 146})
	l.road(3, path, [2]int{165, 110}, [2]int{186, 112}, [2]int{206, 108}, [2]int{230, 110}, [2]int{252, 114}, [2]int{270, 116})
	l.road(2, path, [2]int{230, 110}, [2]int{238, 96}, [2]int{250, 78})
	l.road(2, path, [2]int{208, 76}, [2]int{210, 62}, [2]int{210, 50})
	l.road(2, path, [2]int{210, 41}, [2]int{206, 34})
	l.road(2, path, [2]int{98, 102}, [2]int{94, 110}, [2]int{92, 114})
	l.road(2, path, [2]int{48, 86}, [2]int{42, 98}, [2]int{40, 104})
	l.road(2, path, [2]int{144, 138}, [2]int{120, 140}, [2]int{112, 142}, [2]int{98, 146}, [2]int{70, 146})
	l.road(2, path, [2]int{206, 108}, [2]int{204, 126}, [2]int{214, 138}, [2]int{230, 146})
	l.road(2, path, [2]int{30, 80}, [2]int{26, 66}, [2]int{30, 58})

	// ---- bridges and piers
	l.rect(105, 72, 13, 4, plank)
	l.rect(93, 100, 12, 4, plank)
	l.rect(98, 140, 11, 4, plank)
	l.rect(80, 109, 7, 5, path)   // firm ground between the hut and the pier
	l.rect(78, 114, 12, 3, plank) // the pier of the lake
	l.rect(76, 114, 3, 7, plank)
	l.rect(172, 150, 4, 14, plank) // the pier of the sea
	l.rect(168, 161, 12, 3, plank)
	for _, b := range [][4]int{{102, 71, 3, 6}, {118, 71, 3, 6}, {90, 99, 3, 6}, {105, 99, 3, 6}, {95, 139, 3, 6}, {109, 139, 3, 6}} { // firm ground at both ends
		l.each(b[0], b[1], b[0]+b[2], b[1]+b[3], func(x, y int) {
			if wet(g.At(x, y)) {
				g.set(x, y, path)
			}
		})
	}

	// ---- his house and garden
	l.house("b2_home", "home", 150, 66, "home")
	l.put("y_mailbox", 160, 68).Use = "mail"
	l.put("y_bench", 139, 69).Use = "sit"
	l.put("y_easel", 135, 74).Use = "paint"
	swing := l.put("y_swing", 131, 67)
	swing.Use = "swing"
	l.Swings = append(l.Swings, swing)
	l.put("y_hive", 128, 72).Use = "hive"
	l.put("y_hive", 125, 73).Use = "hive"
	l.put("y_flowerbed", 145, 69)
	l.put("n_cherry", 166, 65)
	l.put("n_hydrangea", 141, 64)
	l.put("n_rosebush", 163, 70)
	l.put("n_oak", 132, 62)
	for i := range 6 {
		l.put("y_fence_white", 154+i*2, 78)
		l.put("y_fence_white", 134+i*2, 78)
	}
	l.clear(126, 60, 42, 18)
	l.put("y_lamp", 147, 78)
	l.spot("home", 153, 70)
	l.spot("garden", 137, 74)

	// ---- the farm
	l.house("b2_barn", "barn", 220, 60, "barn")
	l.house("b2_coop", "coop", 200, 58, "coop")
	l.house("b2_greenhouse", "greenhouse", 184, 60, "greenhouse")
	l.house("b2_shed", "seedhouse", 236, 62, "seedhouse")
	l.put("b2_silo", 230, 57)
	l.put("b2_well", 178, 68).Use = "well"
	l.put("y_bin", 172, 71).Use = "bin"
	l.put("y_compost", 228, 66).Use = "compost"
	l.put("y_seedmaker", 233, 67).Use = "seedmaker"
	l.put("y_trough", 214, 66).Use = "trough"
	l.put("y_board", 178, 76).Use = "farmboard"
	l.put("y_cart", 224, 68)
	l.put("n_haybale", 227, 61)
	l.clear(174, 52, 70, 44)
	l.spot("farm", 186, 78)
	l.spot("pasture", 218, 72)
	for x := 176; x <= 240; x += 2 {
		if x < 206 || x > 211 {
			l.put("y_fence", x, 53)
		}
		if x < 184 || x > 187 {
			l.put("y_fence", x, 94)
		}
	}
	for y := 56; y <= 94; y += 2 {
		l.put("y_fence_v", 242, y)
		if y < 70 || y > 78 {
			l.put("y_fence_v", 174, y)
		}
	}

	// ---- houses round the plaza
	l.house("b2_treeshop", "shop", 150, 92, "shop")
	l.house("b2_post", "post", 133, 96, "post")
	l.house("b2_tailor", "tailor", 168, 96, "tailor")
	l.house("b2_teahouse", "teahouse", 124, 114, "teahouse")
	l.house("b2_workshop", "workshop", 178, 106, "workshop")
	l.house("b2_library", "library", 170, 122, "library")
	l.house("b2_cottage", "moss", 192, 104, "moss")
	l.put("b2_nightstall", 138, 112).Use = "stall"
	l.put("y_fountain", 149, 108).Use = "fountain"
	l.put("y_board", 160, 106).Use = "notice"
	l.put("b2_stall_red", 158, 116).Use = "market"
	l.put("b2_stall_blue", 151, 118).Use = "market"
	l.put("b2_stall_green", 143, 118).Use = "market"
	for _, p := range [][2]int{{139, 100}, {159, 99}, {164, 112}, {134, 106}, {136, 119}} {
		l.put("y_lamp", p[0], p[1])
	}
	l.put("y_bench", 143, 103).Use = "sit"
	l.put("y_bench", 156, 103).Use = "sit"
	l.put("y_flowerbed", 140, 106)
	l.put("y_flowerbed", 158, 110)
	l.clear(118, 88, 68, 36)
	l.spot("plaza", 149, 112)
	l.spot("stall", 138, 114)
	l.spot("stage", 149, 104)

	// ---- the forest
	l.put("y_wishtree", 30, 54).Use = "wish"
	l.blob(30, 56, 9, 5, 10, grass)
	l.clear(21, 49, 19, 13)
	l.spot("glade", 30, 58)
	l.put("n_oak2", 60, 76).Tag = "owl"
	l.spot("owl", 61, 79)
	l.house("b2_herbhut", "herbs", 44, 105, "herbs")
	l.put("y_tent", 70, 62).Use = "camp"
	l.put("y_campfire", 75, 64).Use = "fire"
	l.put("n_log", 78, 67).Use = "sit"
	l.clear(64, 56, 18, 14)
	l.spot("camp", 74, 67)
	l.put("n_stump", 56, 90).Use = "sit"
	l.put("y_signpost", 92, 92)
	l.put("y_signpost", 87, 78)
	l.put("y_grave", 20, 94)
	l.put("y_grave", 23, 96)
	l.put("n_dead", 17, 93)
	l.clear(12, 88, 18, 12)
	l.spot("graves", 22, 98)

	// ---- the mountains
	l.house("b2_mine", "mine", 84, 34, "mine")
	l.put("y_minecart", 92, 35)
	l.put("y_telescope", 156, 9).Use = "stars"
	l.spot("lookout", 153, 11)
	l.clear(132, 0, 44, 13)
	l.blob(208, 27, 8, 4, 8, water)
	l.clear(196, 20, 24, 15)
	l.spot("spring", 208, 32)
	for _, p := range [][3]int{{198, 27, 1}, {218, 28, 2}, {202, 22, 3}, {214, 22, 1}, {200, 31, 3}} {
		l.put("n_rock"+string(rune('0'+p[2])), p[0], p[1])
	}

	// ---- lake, beach, east
	l.house("b2_fishhut", "otto", 88, 107, "otto")
	l.put("y_boat", 70, 119).Use = "boat"
	l.put("y_lamp", 79, 113)
	l.spot("pier", 78, 119)
	l.spot("lotus", 46, 111)
	l.house("b2_lighthouse", "lighthouse", 236, 146, "lighthouse")
	l.put("y_umbrella", 134, 148)
	l.put("y_towel", 137, 150).Use = "sunbathe"
	l.put("y_umbrella", 160, 149)
	l.put("y_sandcastle", 164, 151)
	l.put("y_campfire", 150, 149).Use = "fire"
	l.put("n_driftwood", 146, 151).Use = "sit"
	l.put("n_driftwood", 155, 152).Use = "sit"
	l.spot("beach", 148, 151)
	l.spot("seapier", 174, 160)
	l.clear(128, 142, 52, 14)
	l.put("b2_windmill", 252, 72)
	l.put("b2_sails", 252, 72).Lift = 64
	l.spot("windmill", 252, 76)
	l.house("b2_arcade", "arcade", 268, 112, "arcade")
	for i := range 12 {
		l.Add("y_rails", (262+i*2)*8, 121*8)
	}
	l.put("y_lamp", 258, 114)
	l.put("y_bench", 278, 114).Use = "sit"
	l.spot("station", 266, 117)
	l.clear(252, 104, 34, 20)
	for i, n := range []string{"n_apple", "n_orange", "n_peach", "n_apple", "n_peach", "n_orange", "n_apple", "n_orange"} {
		t := l.put(n, 244+i%4*8, 94+i/4*8)
		t.Use, t.Arg = "tree", n[2:]
	}
	l.clear(238, 86, 38, 20)
	l.spot("orchard", 252, 100)

	l.scatter()
	l.farmland()
	l.close()
	l.Sort()
	return l.Place
}

// farmland lays the ways between the patches of the field and puts there what a farm needs. It comes after everything that grows by chance, so
// that all the trees of the valley stay where they have always been.
func (l *lander) farmland() {
	l.road(3, path, [2]int{196, 74}, [2]int{208, 76})
	l.road(2, path, [2]int{186, 76}, [2]int{186, 86}, [2]int{187, 98}, [2]int{187, 111})
	l.wilds()
	for _, t := range farmThings {
		l.Add(t.name, t.x, t.y)
	}
}

type farmThing struct {
	name string
	x, y int
}

var farmThings = []farmThing{
	{"y_scarecrow", 1682, 664}, {"n_haybale", 1692, 636}, {"y_barrel", 1505, 673}, {"y_crate", 1592, 676},
	{"n_flowers_white", 1482, 692}, {"n_flowers_yellow", 1475, 714}, {"n_flowers_pink", 1603, 674}, {"n_flowers_blue", 1777, 690}, {"n_flowers_red", 1585, 746},
	{"n_flowers_orange", 1853, 742}, {"n_flowers_violet", 1604, 546}, {"n_grass3", 1580, 704}, {"n_clover", 1599, 648}, {"n_grass3", 1855, 712}, {"n_grass1", 1498, 548},
}

// lane tells whether a tile lies on the way that leaves the farm to the south: nothing that grows by chance may stand there.
func lane(x, y int) bool { return x >= 183 && x <= 190 && y > 94 && y < 111 }

// rocks can be broken with the pick; what is in them besides stone.
var rocks = map[string]string{"n_rock1": "", "n_rock2": "", "n_rock3": "clay", "n_boulder": "geode", "n_spire": "", "n_ore_copper": "copper", "n_ore_quartz": "quartz"}

// close blocks everything that nobody can walk on: water, cliffs, edges between heights.
func (l *lander) close() {
	g := l.g
	l.each(0, 0, landW, landH, func(x, y int) {
		k := g.At(x, y)
		if wet(k) || k == cliff || k == void || x == 0 || y < 2 || x == landW-1 {
			l.fill(x*T8, y*T8, T8, T8, 1)
			return
		}
		if k != stairs { // the sides of the terraces
			for _, d := range [2][2]int{{1, 0}, {0, 1}} {
				if o := g.At(x+d[0], y+d[1]); o != stairs && o != cliff && g.level(x, y) != g.level(x+d[0], y+d[1]) {
					l.fill(x*T8+T8/2*d[0], y*T8+T8/2*d[1], T8, T8, 1)
				}
			}
		}
	})
}

// scatter lets trees, bushes, flowers and stones grow where the plan leaves room.
func (l *lander) scatter() {
	r := NewRand(20261224)
	g := l.g
	var taken [][2]int
	free := func(x, y, d int) bool {
		if l.keep[y*landW+x] {
			return false
		}
		for j := -1; j <= 1; j++ {
			for i := -2; i <= 2; i++ {
				if k := g.At(x+i, y+j); d > 1 && (k == path || k == plaza || k >= soft || wet(k)) {
					return false
				}
			}
		}
		for _, q := range taken[max(0, len(taken)-900):] {
			if dist(q[0]-x, q[1]-y) < d {
				return false
			}
		}
		return true
	}
	add := func(name string, x, y, d int) *Thing {
		if d > 1 {
			taken = append(taken, [2]int{x, y})
		}
		t := &Thing{S: px.Get(name)}
		if i, j := x*8+r.N(8), y*8+r.N(8); !lane(x, y) {
			t = l.Add(name, i, j)
		}
		t.Flip = r.P(50) && t.S.Same == 0
		if what, ok := rocks[name]; ok {
			t.Use, t.Arg = "rock", what
		}
		return t
	}
	for y := 3; y < landH-2; y++ {
		for x := 2; x < landW-2; x++ {
			k, h := g.At(x, y), g.level(x, y)
			thick := noise(x*8, y*8, 130, 61)
			switch k {
			case forest:
				switch {
				case r.N(1000) < 75+thick/3 && free(x, y, 4):
					n := One(r, []string{"n_oak", "n_oak", "n_oak2", "n_birch", "n_maple", "n_pine", "n_pine2", "n_pine"})
					if noise(x*8, y*8, 200, 62) > 150 {
						n = One(r, []string{"n_birch", "n_birch", "n_oak", "n_birch"})
					}
					if x < 44 {
						n = One(r, []string{"n_pine", "n_pine", "n_pine2", "n_oak2"})
					}
					add(n, x, y, 4).Use = "shake"
				case r.N(1000) < 26 && free(x, y, 2):
					add(One(r, []string{"n_bush", "n_bush2", "n_fern", "n_fern", "n_rock1", "n_rock3", "n_stump", "n_log"}), x, y, 2)
				case r.N(1000) < 30 && free(x, y, 1):
					add(One(r, []string{"n_grass1", "n_grass3", "n_fern", "n_clover", "n_pebble"}), x, y, 1)
				}
			case grass, meadow:
				trees := 14 + max(0, thick-150)/3
				if y > 122 {
					trees += 6
				}
				if k == meadow {
					trees = 6
				}
				switch {
				case r.N(1000) < trees && free(x, y, 5):
					n := One(r, []string{"n_oak", "n_oak2", "n_maple", "n_oak", "n_birch"})
					switch {
					case h > 0:
						n = One(r, []string{"n_pine", "n_pine", "n_pine2", "n_pine2", "n_rock2"})
					case y > 134:
						n = One(r, []string{"n_palm", "n_palm2", "n_oak"})
					case x < 106 && y > 104:
						n = One(r, []string{"n_willow", "n_oak", "n_willow"})
					case x > 112 && x < 200 && r.P(18):
						n = "n_cherry"
					}
					t := add(n, x, y, 5)
					if n != "n_rock2" {
						t.Use = "shake"
					}
				case r.N(1000) < 14 && free(x, y, 2):
					add(One(r, []string{"n_bush", "n_bush2", "n_rock1", "n_hydrangea", "n_rosebush", "n_rock3"}), x, y, 2)
				case r.N(1000) < 34 && free(x, y, 1):
					n := One(r, []string{"n_grass1", "n_grass2", "n_grass3", "n_grass3"})
					if noise(x*8, y*8, 70, 63) > 150 || k == meadow && r.P(60) {
						n = "n_flower" + One(r, []string{"s_", "_"}) + []string{"red", "yellow", "white", "pink", "blue", "violet", "orange"}[noise(x*8, y*8, 160, 64)*7/256]
					}
					add(n, x, y, 1)
				}
			case rocky:
				if r.N(1000) < 34 && free(x, y, 3) {
					add(One(r, []string{"n_rock1", "n_rock2", "n_rock3", "n_boulder", "n_spire", "n_pine2", "n_ore_copper", "n_ore_quartz"}), x, y, 3)
				}
			case sand:
				switch {
				case r.N(1000) < 7 && free(x, y, 5) && g.At(x, y+3) == sand:
					add(One(r, []string{"n_palm", "n_palm2", "n_rock1", "n_searock"}), x, y, 5)
				case r.N(1000) < 12 && free(x, y, 1):
					add(One(r, []string{"n_seaweed", "n_pebble", "n_grass2", "n_coral"}), x, y, 1)
				}
			case water:
				land := false
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					land = land || green(g.At(x+d[0], y+d[1]))
				}
				switch {
				case land && y < 140 && r.P(22):
					add("n_reeds", x, y, 1)
				case x < 100 && y > 100 && y < 140 && r.N(1000) < 60 && (x < 48 || x > 74):
					n := "n_lily"
					if x < 48 && r.P(45) {
						n = "n_lotus"
					}
					add(n, x, y, 1).Z = -200
				case y > 158 && r.N(1000) < 5:
					add("n_searock", x, y, 5)
				}
			}
		}
	}
	slices.SortFunc(l.Things, func(a, b *Thing) int { return a.Y - b.Y })
}
