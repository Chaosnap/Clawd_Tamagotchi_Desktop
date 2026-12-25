package game

// The music, and what is in the air: which tune belongs to where he is and to what is going on there, and how loud the rain, the sea or
// the crickets are. The game says it again and again; the speaker is only told what has changed.

type song struct {
	ID   string
	Name Tx
	Free bool // he has it from the beginning
}

// songList: what can be put on at home, in the order in which records turn up.
var songList = []*song{
	{"home", T("Little House", "小屋"), true},
	{"sideways", T("Walking Sideways", "横着走"), true},
	{"sleepmode", T("Sleep Mode", "睡眠模式"), true},
	{"lobsters", T("Lo-Fi Lobsters", "低保真龙虾"), false},
	{"hermit", T("Hermit Rag", "寄居蟹拉格"), false},
	{"tin", T("The Tin Robot", "铁皮机器人"), false},
	{"shore", T("Shells in the Pocket", "一口袋贝壳"), false},
	{"disco", T("Shell Disco", "贝壳迪斯科"), false},
	{"tea", T("Second Cup", "再来一杯"), false},
	{"notfound", T("Song Not Found", "曲目未找到"), false},
	{"tides", T("Tides", "潮汐"), false},
	{"modem", T("Waltz for a Modem", "调制解调器圆舞曲"), false},
	{"rainy", T("Rain on the Roof", "屋顶上的雨"), false},
	{"stall", T("One More Skewer", "再来一串"), false},
	{"train", T("The Train That Does Not Come", "不来的列车"), false},
	{"panic", T("Kernel Panic (slow version)", "内核恐慌（慢版）"), false},
	{"summit", T("Above the Clouds", "云的上面"), false},
	{"matsuri", T("Nobody Counts the Songs", "没人数唱了几首"), false},
	{"arcade", T("Insert Coin", "请投币"), false},
	{"night", T("The Valley Sleeps", "山谷睡着了"), false},
	{"spooky", T("Polite Ghosts", "有礼貌的幽灵"), false},
	{"boss", T("Something Large Is Moving", "有个大家伙在动"), false},
	{"title", T("A Step to the Side", "往旁边一步"), false},
	{"credits", T("Everybody Walks By", "大家都走过来了"), false},
}

// knowsSong tells whether he has a record.
func (w *World) knowsSong(q *song) bool { return q.Free || w.Flags["song:"+q.ID] > 0 }

// spin begins a record, to be heard everywhere (at "") or only where the player stands.
func (w *World) spin(id, at string, seconds int) { w.song, w.songAt, w.songT = id, at, seconds*60 }

// ---- what can be heard

const (
	hMuffle = iota // the music is behind a wall
	hRoof          // rain and wind are outside
	hRain
	hWind
	hSea
	hBirds
	hCrickets
	hCicada
	hFrogs
	hFire
	hWater
	hCrowd
	hCave
	hMachine
	hOwl
	hSnow
	hLayer // how full the arrangement is: 0, 1, 2
	hPace  // 100: as written
	hCount
)

var hearNames = [hCount]string{"muffle", "roof", "rain", "wind", "sea", "birds", "crickets", "cicada", "frogs", "fire", "water", "crowd", "cave", "machine", "owl", "snow", "layer", "pace"}

type hearing [hCount]int

// conduct looks ten times a second at what is on the screen.
func (g *Game) conduct() {
	if g.T%6 != 0 || len(g.stack) == 0 {
		return
	}
	h := hearing{hPace: 100, hLayer: 1}
	tune, at, known := "", "", false
	for i := len(g.stack) - 1; i >= 0 && !known; i-- {
		tune, at, known = g.listen(g.stack[i], &h)
	}
	if !known {
		tune = g.tune
	}
	if d := g.show; d != nil && d.tune != "" { // one tune for a chapter, whatever is cut together in it
		tune, at = d.tune, "show"
	}
	if g.heard[hPace] == 0 { // the first time
		g.heard = hearing{hPace: 100, hLayer: 1}
		for i := range hLayer {
			g.heard[i] = -1
		}
	}
	for i, v := range h {
		if g.heard[i] != v {
			g.heard[i] = v
			g.Snd.Mood(hearNames[i], v)
		}
	}
	if tune == g.tune {
		g.want, g.wantT = tune, 0
		return
	}
	if tune != g.want {
		g.want, g.wantT = tune, 0
	}
	// under the open sky the tune changes only after a moment, so that nobody who walks along a border hears two of them in turn
	if g.wantT += 6; at != g.tuneAt || at != "land" || g.wantT > 160 {
		g.tuneAt = at
		g.Tune(tune)
	}
}

// listen gives the tune of a screen and where it belongs to; false: this one has none, the one below counts.
func (g *Game) listen(s Screen, h *hearing) (tune, at string, known bool) {
	switch m := s.(type) {
	case *play:
		g.along(g.W, h)
		return g.W.score(), g.W.here.ID, true
	case *title:
		if m.q == nil || m.q.t < m.q.lit && m.word.t == 0 { // it begins when it gets light
			return "", "title", true
		}
		m.q.hear(h)
		return "title", "title", true
	case *credits:
		m.w.around(h)
		return "credits", "credits", true
	case *kitchen:
		h[hFire], h[hMuffle] = 24, 0
		return "kitchen", "kitchen", true
	case *mining:
		h[hCave], h[hLayer] = 60, clamp((m.level-1)/7, 0, 2)
		if m.level == 0 {
			h[hCave] = 30
		}
		if m.fighting() {
			return "boss", "mine", true
		}
		return "mine", "mine", true
	case *running:
		h[hPace] = 100
		if m.over == 0 && m.ready == 0 {
			h[hPace] = clamp(100+(m.speed()-600)/22, 96, 136)
		}
		return "runner", "runner", true
	case *hunting:
		h[hPace], h[hMachine] = clamp(98+m.wave*2, 100, 130), 30
		return "hunt", "hunt", true
	case *wiring:
		h[hMachine] = 45
		return "circuit", "circuit", true
	case *tanking:
		h[hWater] = 14
		return "tank", "tank", true
	case *darting:
		h[hCrowd], h[hFire] = 30, 30
		return "darts", "darts", true
	case *clawing:
		h[hMachine] = 40
		return "claw", "claw", true
	case *stalling:
		h[hCrowd], h[hFire], h[hCrickets] = 45, 40, 25
		return "stall", "stall", true
	case *easeling:
		g.W.around(h)
		return "easel", "easel", true
	case *computer:
		if m.page != "settings" { // there one wants to hear how loud it is
			h[hMuffle] = 60
		}
	case *atlas, *sheet, *ask, *awayCard, *picker:
		h[hMuffle] = max(h[hMuffle], 45)
	}
	return "", "", false
}

// along is what is in the air; and if he plays an instrument, he plays along with the tune.
func (g *Game) along(w *World, h *hearing) {
	w.around(h)
	if q := jams[w.hero.set]; q != "" && !w.freeKeys && !w.hero.Unseen {
		g.Snd.Play("jam_"+q, 90, 0)
	}
}

// jams: which instrument belongs to a movement.
var jams = map[string]string{"guitar": "guitar", "piano": "piano", "flute": "flute", "violin": "violin", "sing": "hum", "drum": "drums"}

// ---- in the valley

// zone is a part of the land with a tune of its own.
type zone struct {
	Spot, Tune string
	R          int  // how far one can hear it, in pixels
	Rain       bool // it stays the same when it rains
	Night      bool // and at night
}

var zones = []zone{
	{"plaza", "plaza", 190, false, false}, {"farm", "farm", 190, false, false}, {"pasture", "farm", 170, false, false}, {"windmill", "farm", 120, false, false}, {"orchard", "farm", 130, false, false},
	{"glade", "wood", 190, false, false}, {"owl", "wood", 130, false, false}, {"camp", "wood", 120, false, false}, {"graves", "graves", 110, true, true}, {"lookout", "summit", 190, true, true},
	{"spring", "bath", 130, true, true}, {"pier", "lake", 180, false, false}, {"lotus", "lake", 120, false, false}, {"beach", "shore", 230, false, false}, {"seapier", "shore", 190, false, false},
	{"station", "train", 150, true, true},
}

// rooms with a tune; the other houses share one.
var roomTunes = map[string]string{"shop": "shop", "post": "shop", "tailor": "shop", "teahouse": "tea", "library": "books", "workshop": "workshop", "lighthouse": "lighthouse", "arcade": "arcade",
	"seaside": "shore", "lake": "lake", "peak": "summit", "glade": "wood", "spring": "bath", "campfire": "evening", "die": "reveal", "fair": "plaza",
	"water:lake": "lake", "water:sea": "shore", "water:river": "lake", "water:lotus": "lake", "water:basin": "plaza", "water:fall": "wood", "water:hot": "bath", "water:ice": "winter", "water:wafer": "modem"}

// feastTunes are for the days on which everybody comes to the plaza; the others have the ordinary one.
var feastTunes = map[string]string{"birthday": "birthday", "eve": "lantern", "spring": "lion", "lantern": "lantern", "moon": "lantern", "qixi": "lantern", "dragon": "lion", "summer": "matsuri", "children": "matsuri",
	"halloween": "spooky", "solstice": "carol", "xmaseve": "carol", "christmas": "carol", "snow": "carol", "yearend": "newyear", "newyear": "newyear"}

// cueTunes are the names that scenes use.
var cueTunes = map[string]string{"summer": "matsuri"}

// hour and weather of the picture that can be seen at the moment.
func (w *World) skyNow() (min int, a *Air) {
	if w.light != nil {
		return w.light.min, &w.light.air
	}
	return w.Clock.Min(), &w.air
}

// beat begins a tune with the scene, which has a beat every so many ticks.
func (w *World) beat(cue string, per int) {
	w.cue = cue
	if q := cueTunes[cue]; q != "" {
		cue = q
	}
	w.g.Beat(cue, per)
}

// drum is heard on the beats if there is no music.
func (g *Game) drum(t, per int) {
	if t%per == 0 && g.Set.Music == 0 {
		g.Sound([]string{"kick", "hat", "snare", "hat"}[t/per%4])
	}
}

// score chooses the tune.
func (w *World) score() string {
	if w.songT > 0 {
		w.songT -= 6
	}
	if q := cueTunes[w.cue]; q != "" {
		return q
	}
	if w.cue == "silence" {
		return ""
	} else if w.cue != "" {
		return w.cue
	}
	if w.toGo > 0 || w.playing > 0 && w.freeKeys { // the last ten seconds of the year; and the player plays himself
		return ""
	}
	if w.song != "" && w.songT > 0 && (w.songAt == "" || w.songAt == w.here.ID) {
		return w.song
	}
	hm, a := w.skyNow()
	night, evening, wet := hm < 290 || hm >= 1290, hm >= 1050 && hm < 1290, a.Rain > 40
	id := w.here.ID
	if w.feast != nil && w.festiveNow() && (id == "fair" || id == "land" && w.zone == 1 || id == "home" && w.feast.ID == "birthday") {
		if q := feastTunes[w.feast.ID]; q != "" {
			return q
		}
		return "feast"
	}
	switch {
	case id == "home":
		switch {
		case wet || a.Snow > 120:
			return "rainy"
		case night || hm >= 1230:
			return "home@night"
		}
		return "home"
	case w.here.House != nil:
		if q := roomTunes[id]; q != "" {
			return q
		}
		return "cottage"
	case id != "land":
		q := roomTunes[id]
		switch {
		case night && (q == "evening" || q == "wood" || q == "plaza" || q == "lake" || q == "shore"):
			return "night"
		case q == "":
			return "evening"
		}
		return q
	}
	z := w.zoneNow()
	switch {
	case z != nil && z.Night && night, z != nil && z.Rain && wet:
		return z.Tune
	case night:
		return "night"
	case wet && evening:
		return "rainy"
	case wet:
		return "wet"
	case z != nil:
		return z.Tune
	case evening:
		return "evening"
	case hm < 560:
		return "morning"
	}
	return []string{"spring", "summer", "autumn", "winter"}[w.season()&3]
}

// zoneNow tells in which part of the land he is. Who is in one stays in it a little beyond its edge.
func (w *World) zoneNow() *zone {
	x, y := w.hero.Px()
	far := func(i int) int { // 256 at the edge
		q, ok := w.land.Spots[zones[i].Spot]
		if !ok {
			return 1 << 20
		}
		return dist(x-q[0], y-q[1]) * 256 / zones[i].R
	}
	if w.zone > 0 && far(w.zone-1) < 330 {
		return &zones[w.zone-1]
	}
	w.zone = 0
	best := 256
	for i := range zones {
		if d := far(i); d < best {
			best, w.zone = d, i+1
		}
	}
	if w.zone == 0 {
		return nil
	}
	return &zones[w.zone-1]
}

// around writes down what is in the air where he is.
func (w *World) around(h *hearing) {
	hm, a := w.skyNow()
	x, y := w.hero.Px()
	s, id := w.season(), w.here.ID
	inside := w.here.House != nil
	part := func(v, from, to int) int { return clamp((v-from)*100/(to-from), 0, 100) }
	if inside {
		h[hRoof] = 100
	}
	h[hRain], h[hSnow] = part(a.Rain, 6, 236), part(a.Snow, 10, 200)
	h[hWind] = part(a.Wind, 50, 240)
	day, dusk, night := hm >= 300 && hm < 1110, hm >= 1110 && hm < 1200, hm < 280 || hm >= 1170
	dry := 100 - min(h[hRain]*3, 100, 100)
	if id == "die" || id == "water:wafer" { // there is no sky
		*h = hearing{hPace: 100, hLayer: 1, hMachine: 80, hRoof: 100, hMuffle: h[hMuffle]}
		return
	}
	if day || dusk {
		q := [4]int{90, 66, 44, 16}[s&3]
		if hm < 540 {
			q += 20
		}
		if dusk {
			q /= 3
		}
		h[hBirds] = min(q, 100) * dry / 100
	}
	if night {
		h[hCrickets] = [4]int{45, 100, 72, 0}[s&3] * dry / 100
	}
	if s == 1 && hm >= 560 && hm < 1090 {
		h[hCicada] = 70 * dry / 100 * (256 - clamp(a.Cloud-80, 0, 176)) >> 8
	}
	if inside {
		h[hWind] = h[hWind] * 3 / 5
		h[hBirds] /= 2
		h[hCrickets] /= 5
		h[hCicada] /= 5
	}
	pond := 0 // how near frogs would be
	switch {
	case w.here == w.land:
		w.nearWater(h, x/T8, y/T8)
		pond = h[hWater]
		if q := w.land.Spots["lotus"]; dist(x-q[0], y-q[1]) < 260 {
			pond = 100
		}
	case id == "seaside" || id == "water:sea":
		h[hSea] = 100
		h[hWind] = max(h[hWind], 14)
	case id == "lighthouse":
		h[hSea] = 44
	case id == "peak":
		h[hWind] = max(h[hWind], 30)
	case id == "lake":
		h[hWater], pond = 22, 80
	case id == "water:river" || id == "spring" || id == "water:hot":
		h[hWater], pond = 60, 30
	case id == "water:fall":
		h[hWater] = 100
	case id == "water:lotus" || id == "water:lake":
		h[hWater], pond = 18, 100
	case id == "water:basin":
		h[hWater] = 40
	case id == "workshop":
		h[hMachine] = 34
	case id == "arcade":
		h[hMachine] = 50
	case id == "otto":
		h[hWater] = 16
	}
	if (night || dusk) && s < 2 {
		h[hFrogs] = pond * (60 + min(h[hRain], 40, 40)) / 100
	}
	if night && (id == "glade" || id == "campfire" || id == "water:fall" || w.here == w.land && w.zone > 0 && zones[w.zone-1].Tune == "wood") {
		h[hOwl] = 80
	} else if night && w.here == w.land {
		h[hOwl] = 25
	}
	for _, t := range w.here.Things {
		if t.Use == "fire" && (t.Piece == nil || !t.Piece.Off) {
			h[hFire] = max(h[hFire], 90-dist(t.X-x, t.Y-y))
		}
	}
	n := 0
	for _, f := range w.folk {
		if f.Place == w.here && !f.Unseen {
			if q := f.Actor.X>>8 - x; abs(q) < 170 {
				n++
			}
		}
	}
	h[hCrowd] = clamp((n-2)*14, 0, 60)
	if w.feast != nil && w.festiveNow() && (id == "fair" || w.here == w.land && w.zone == 1) {
		h[hCrowd] = min(h[hCrowd]+36, 100, 100)
	}
	if w.hero.set == "bed" { // he hears less and less of it
		h[hMuffle] = max(h[hMuffle], 45)
	}
}

// nearWater looks for the sea, the river and falling water around a tile.
func (w *World) nearWater(h *hearing, x, y int) {
	g := w.land.G
	if y > 118 { // the sea lies along the whole south
		for d := 0; d < 34; d++ {
			if k := g.At(x, y+d); (k == water || k == deep) && y+d > 142 {
				h[hSea] = 100 - d*100/34
				break
			}
		}
	}
	near := 14
	for j := -near; j <= near; j += 2 {
		for i := -near; i <= near; i += 2 {
			if y+j < 143 && g.At(x+i, y+j) == water {
				near = min(near, max(abs(i), abs(j)))
			}
		}
	}
	h[hWater] = (14 - near) * 4
	for _, f := range g.feet {
		if d := dist(f[0]-x, f[1]-y); d < 26 {
			h[hWater] = max(h[hWater], 100-d*3)
		}
	}
}
