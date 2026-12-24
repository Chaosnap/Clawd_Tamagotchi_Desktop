package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/co"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// live is the part of a world that is not saved.
type live struct {
	g          *Game
	slot       int
	rnd        *Rand
	land       *Place
	places     map[string]*Place
	here       *Place
	hero       *Hero
	folk       []*Folk
	bits       []*Critter
	pets       []*Pet
	dust       []speck
	fires      []fireLight
	prints     []footprint
	talk       *Talk
	shows      []*co.C // events that run beside everything else
	camX, camY int
	camTo      *[2]int // the camera looks at this point instead of at him
	quake      int
	plan       dayWeather
	next       dayWeather
	painted    int
	idle       int // ticks without steering
	auto       bool
	plotAt     map[plotKey]*Plot
	mini       *px.Canvas
	miniKey    int
	feast      *Feast
	feastDay   int
	since      int // ticks since the last autosave
	tags       []tag
	near       *target
	photoFrame int
	T          int
	awayMin    int
	dark       bool   // the light is off (surprise party)
	song       string // record that he put on
	songT      int
	playing    int    // he sits at an instrument
	freeKeys   bool   // and the player plays it
	lead       [2]int // how far the camera is away from him
	camWas     [2]int
	camAt      *Place
	talkingTo  *Folk
	hideHud    int // ticks without instruments
	hotT       int // ticks that the name of the thing in his claw is shown
	moving     bool
	gustT      int
}

// newWorld begins a life.
func newWorld(name string, birth [2]int, own bool, seed int) *World {
	w := &World{Ver: 1, Name: name, Birth: birth, Seed: seed, Food: 700, Rest: 800, Fun: 600, Coins: 120, Level: 1, At: "land"}
	w.Clock.Own = own
	if own {
		w.Clock.Civ = 7 * 60
	}
	return w
}

// fill makes sure that nothing is missing, so that old saves go on working.
func (w *World) fill() {
	first := w.Friends == nil
	for _, m := range []*map[string]int{&w.Tools, &w.Store, &w.Flags, &w.Daily, &w.Best, &w.Recipes, &w.Count} {
		if *m == nil {
			*m = map[string]int{}
		}
	}
	if w.Looks == nil {
		w.Looks = map[string]bool{}
	}
	if w.Found == nil {
		w.Found = map[string]*Found{}
	}
	if w.Friends == nil {
		w.Friends = map[string]*Friend{}
	}
	if w.Rooms == nil {
		w.Rooms = map[string]*RoomSave{}
	}
	if w.Trees == nil {
		w.Trees = map[int]int{}
	}
	for _, d := range folkDefs {
		if w.Friends[d.ID] == nil {
			w.Friends[d.ID] = &Friend{Day: -1, Gifted: -1}
		}
	}
	for _, l := range []string{"plain", "pajama"} {
		w.Looks[l] = true
	}
	w.Level = max(1, w.Level)
	for _, r := range homePlan {
		if w.Rooms[r.ID] == nil {
			w.Rooms[r.ID] = r.start()
		}
	}
	if first {
		w.startKit()
	}
}

// startKit is what he owns on the first day.
func (w *World) startKit() {
	for _, s := range []Stack{{"berry", 3, 0}, {"coffee", 2, 1}, {"bread", 1, 1}} {
		w.add(s.ID, s.N, s.Q)
	}
	for c, n := range map[string]int{"radish": 6, "carrot": 6, "potato": 4} {
		w.addSeeds(c, [3]int{1, 1, 1}, n)
	}
	for _, r := range []string{"pancakes", "salad", "soup_mushroom", "grilledfish", "coffee"} {
		w.Recipes[r] = 0
	}
	w.Hot = [8]string{"hand", "seeds", "rod", "net", "", "", "", ""}
	w.Fields = 1
	w.LastDay = -1
}

// enter makes the world live: builds the places, brings everybody to their places and lets the time catch up.
func (g *Game) enter(w *World, slot int) {
	w.live = live{g: g, slot: slot, places: map[string]*Place{}, plotAt: map[plotKey]*Plot{}, painted: -1, miniKey: -1, feastDay: -1}
	g.W = w
	w.fill()
	w.rnd = NewRand(uint64(w.Seed)*77 + uint64(w.Clock.Age) + 5)
	w.land = newLand()
	w.places["land"] = w.land
	w.buildPlaces()
	for _, d := range w.Planted {
		w.growTree(d)
	}
	for _, p := range w.Plots {
		w.plotAt[p.key()] = p
	}
	w.hero = &Hero{Actor: Actor{ID: "hero", Wide: 14, Speed: 350, Dir: Front}, doll: NewDoll()}
	p := w.places[w.At]
	if p == nil {
		p = w.land
		w.At = "land"
	}
	if w.X == 0 && w.Y == 0 {
		q := w.land.Spots["home"]
		w.X, w.Y = q[0], q[1]
	}
	x, y := p.Near(w.X, w.Y, 14)
	w.hero.put(p, x, y)
	w.here = p
	w.camX, w.camY = x, y-10
	if w.Clock.Own {
		if w.LastDay < 0 {
			w.LastDay = w.Clock.Day()
			w.dawn(true)
		}
	} else {
		now := civil(g.In.Now)
		if w.LastDay < 0 {
			w.Clock.Civ = now
			w.LastDay = w.Clock.Day()
			w.dawn(true)
		} else if d := now - w.Clock.Civ; d > 45 {
			w.awayMin = int(min(d, 1<<30))
		}
	}
	w.makeFolk()
	w.makePets()
	w.setDay()
	w.colours()
}

// stow writes the live things back into the fields that are saved.
func (w *World) stow() {
	if w.hero == nil {
		return
	}
	w.At = w.hero.Place.ID
	w.X, w.Y = w.hero.Px()
	for _, p := range w.pets {
		if p.An != nil && p.Place != nil {
			p.An.X, p.An.Y = p.Px()
		}
	}
}

// leave ends all scripts, so that nothing stays behind.
func (w *World) leave() {
	w.hero.stop()
	for _, f := range w.folk {
		f.stop()
	}
	for _, p := range w.pets {
		p.stop()
	}
	for _, s := range w.shows {
		s.Kill()
	}
	w.shows = nil
	if t := w.talk; t != nil {
		w.talk = nil
	}
}

func (w *World) season() Season {
	s := w.Clock.Today().Season()
	if w.g.Set.South && !w.Clock.Own {
		s = (s + 2) & 3
	}
	return s
}

func (w *World) weather() Weather { return w.plan.at(w.Clock.Min()) }

// wetNow tells whether the ground gets wet from above.
func (w *World) wetNow() bool { q := w.weather(); return q == Rain || q == Storm }

func (w *World) steered() bool { return !w.auto }

// setDay fixes what belongs to the date.
func (w *World) setDay() {
	d := w.Clock.Day()
	w.plan, w.next = planOf(w.Seed, d, w.season()), planOf(w.Seed, d+1, w.season())
	if d == w.feastDay {
		return
	}
	w.feastDay = d
	w.feast = w.feastOf(w.Clock.Today())
	w.decorate()
}

// colours gives everything the colours of the season.
func (w *World) colours() {
	d := w.Clock.Today()
	s := w.season()
	key := int(s)<<10 | d.Turn()
	if key != w.painted {
		w.painted = key
		paintSeason(s, (s+1)&3, d.Turn())
		w.miniKey = -1
	}
}

// tick lets the world live for one sixtieth of a second.
func (w *World) tick() {
	g := w.g
	w.T++
	speed := 1
	if w.hero.set == "bed" && w.Clock.Own {
		speed = 20
	}
	if n := w.Clock.tick(g.In.Now, speed); n > 0 {
		w.pass(n)
	}
	w.Seconds += b2i(w.T%60 == 0)
	w.colours()

	w.hero.tick(w)
	for _, f := range w.folk {
		f.tick(w)
	}
	for _, p := range w.pets {
		p.tick(w)
	}
	for i := 0; i < len(w.shows); i++ {
		if s := w.shows[i]; s.Done() {
			w.shows = append(w.shows[:i], w.shows[i+1:]...)
			i--
		} else {
			s.Step()
		}
	}
	w.tickBits()
	w.tickDust()
	n := 0
	for _, f := range w.fires {
		if f.left--; f.left > 0 {
			w.fires[n] = f
			n++
		}
	}
	w.fires = w.fires[:n]
	for i := range w.prints {
		w.prints[i].t++
	}
	if w.quake > 0 {
		w.quake--
	}
	if w.hideHud > 0 {
		w.hideHud--
	}
	for _, t := range w.here.Things {
		if t.Shake > 0 {
			t.Shake--
		}
	}
	w.sky()
	if w.since++; w.since > 60*60 {
		w.since = 0
		w.save(g, w.slot)
	}
	w.music()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// pass lets minutes go by, also many at once after a break.
func (w *World) pass(n int) {
	long := n > 45
	end := w.Clock.Civ
	start := end - int64(n)
	for at := start; at < end; {
		k := min(end-at, 10)
		at += k
		w.Clock.Civ = at
		if d := w.Clock.Day(); d != w.LastDay {
			w.LastDay = d
			w.setDay()
			w.dawn(false)
		}
		w.minutes(int(k), long)
	}
	w.Clock.Civ = end
	if long {
		w.setDay()
		w.afterBreak(n)
	}
}

// minutes lets needs, fields and animals go on by at most ten minutes.
func (w *World) minutes(n int, long bool) {
	asleep := w.hero.set == "bed" || w.hero.set == "sleep" || long && (w.Clock.Min() > 1380 || w.Clock.Min() < 420)
	w.Count["min"] += n
	for range n {
		w.Count["beat"]++
		b := w.Count["beat"]
		if asleep {
			w.Rest = min(1000, w.Rest+3)
			if b%3 == 0 {
				w.Food = max(0, w.Food-1)
			}
			continue
		}
		w.Rest = max(0, w.Rest-1)
		if b%5 != 0 {
			w.Food = max(0, w.Food-1)
		}
		if b%3 == 0 {
			w.Fun = max(0, w.Fun-1)
			if w.Food < 100 || w.Rest < 100 {
				w.Fun = max(0, w.Fun-2)
			}
		}
	}
	if long { // he looks after himself
		if w.Food < 350 {
			w.Food = 700
		}
		if w.Rest < 200 {
			w.Rest = 700
		}
		w.Fun = max(w.Fun, 420)
	}
	w.farmMinutes(n)
	w.petMinutes(n)
}

// dawn begins a day.
func (w *World) dawn(first bool) {
	w.Daily = map[string]int{}
	w.sellCrate()
	w.farmDawn()
	w.petDawn()
	w.sprinkleDrops()
	w.mailDawn(first)
	w.folkDawn()
	w.stockShops()
	w.dawnFeast()
}

// afterBreak tells what happened while the player was away.
func (w *World) afterBreak(n int) {
	h := n / 60
	days := n / 1440
	name := w.Name
	var l []Tx
	ripe, dry := 0, 0
	for _, p := range w.Plots {
		if p.ripe() {
			ripe++
		} else if p.Crop != "" && p.Wet <= 0 {
			dry++
		}
	}
	if days > 0 {
		l = append(l, T(num(days)+" days went by. "+name+" watered, cooked and looked at the sea.", "过去了 "+num(days)+" 天。"+name+"浇了水，做了饭，看了会儿海。"))
	} else {
		l = append(l, T(num(h)+" hours went by here.", "这里过去了 "+num(h)+" 个小时。"))
	}
	if ripe > 0 {
		l = append(l, T(num(ripe)+" beds are ripe.", num(ripe)+" 块地熟了。"))
	}
	if dry > 0 {
		l = append(l, T(num(dry)+" beds are thirsty.", num(dry)+" 块地渴了。"))
	}
	for _, t := range l {
		w.g.Toast("", t.String())
	}
	if days > 0 {
		w.note(One(w.rnd, awayNotes), "")
	}
}

var awayNotes = []Tx{T("Quiet days. Counted the waves, lost count, began again.", "安静的日子。数海浪，数丢了，重新数。"), T("Somebody left a cup on the table. It was me.", "有人把杯子落在桌上了。是我。"), T("Practised the wave for when they come back.", "练习了一下挥手，等他们回来用。"), T("The light was on when I came home. Good light.", "回家时灯亮着。好灯。"), T("Fixed a bug. It thanked me and left.", "修了一只虫。它道了谢就走了。")}

// note writes a line into the diary.
func (w *World) note(t Tx, pic string) {
	w.Diary = append(w.Diary, Note{w.Clock.Day(), t, pic})
	if len(w.Diary) > 400 {
		w.Diary = w.Diary[len(w.Diary)-400:]
	}
}

// show starts something that runs beside everything else.
func (w *World) show(f func(s *S)) *co.C {
	c := co.New(func(c *co.C) { f(&S{c, w, &w.hero.Actor}) })
	w.shows = append(w.shows, c)
	return c
}

// goTo brings him into another place behind a curtain.
func (w *World) goTo(place string, x, y, dir int) {
	p := w.places[place]
	if p == nil {
		return
	}
	h := w.hero
	h.put(p, x, y)
	h.Dir = dir
	w.here = p
	w.camX, w.camY, w.camAt = x, y-10, nil
	if p.Side() != nil {
		w.camY = y - 28
	}
	w.bits, w.dust, w.fires, w.prints = nil, nil, nil, nil
	w.near = nil
	w.seedBits()
}

// ---- sky

func (w *World) sky() {
	r := w.rnd
	if w.here.Inside() {
		return
	}
	switch q := w.weather(); {
	case q == Storm && r.N(1400) == 0:
		w.g.flash = 150
		w.quake = 10
		w.g.Snd.Play("thunder", 100, r.In(-40, 40))
	case (q == Windy || w.season() != 3 && r.P(30)) && r.N(30) == 0 && w.T%2 == 0:
		c := px.Leaf[4]
		switch w.season() {
		case 0:
			c = px.Bloom[3]
		case 2:
			c = One(r, []uint8{px.Orange[2], px.Red[3], px.Gold[3]})
		}
		if w.here.Spot != nil {
			w.spit(fLeaf, w.camX+r.In(-90, 60), w.here.Spot.Line+r.N(w.here.Spot.Deep+1), r.In(20, 60), r.In(60, 160), 0, -20, 1, 260, c, 0)
		} else {
			w.spit(fLeaf, w.camX+r.In(-200, 160), w.camY+r.In(-60, 110), r.In(20, 70), r.In(60, 200), r.In(-10, 20), -20, 1, 260, c, 0)
		}
	}
}

// drawSky paints rain, snow and fog over the lit picture.
func (w *World) drawSky(v *View) {
	c, t := v.C, w.T
	ox, oy := v.X*v.Zoom>>8, v.Y*v.Zoom>>8 // where the picture is
	h := &v.Hour
	lit := func(r, g, b int) uint32 { // the drops take the light of the hour
		k := min(256, (h.amb[0]+h.amb[1]+h.amb[2])*2/3)
		return px.RGB(r*k>>8, g*k>>8, b*k>>8)
	}
	switch q := w.weather(); q {
	case Rain, Storm:
		n := 80
		if q == Storm {
			n = 150
		}
		col := lit(214, 232, 255)
		for i := range n {
			k := hash(i, 0, 51)
			sp := 5 + k%4
			x := mod(k*7+i*41-t*sp/3-ox*sp/6, ViewW+20)
			y := mod(k*3+t*sp-oy*sp/6, ViewH+20) - 10
			for j := range 3 + sp/2 {
				if u, e := x-j/3, y+j; u >= 0 && u < ViewW && e >= 0 && e < ViewH {
					p := &c.P[e*ViewW+u]
					*p = px.Mix(*p, col, 60+sp*8)
				}
			}
		}
	case Snow:
		col := lit(255, 255, 255)
		for i := range 130 {
			k := hash(i, 0, 52)
			sp := 2 + k%3
			x := mod(k*5+px.Sin(t+k)*9>>14-t*sp/6-ox*sp/3, ViewW)
			y := mod(k*3+t*sp/4-oy*sp/3, ViewH)
			c.Box(x, y, 1+sp/4, 1+sp/4, col)
		}
	case Fog:
		col := lit(224, 230, 236)
		for y := range ViewH {
			for x := range ViewW {
				if n := noise((x+ox)/2+t/7, y+oy, 34, 53); n > 80 {
					p := &c.P[y*ViewW+x]
					*p = px.Mix(*p, col, min((n-80)*3/4, 150))
				}
			}
		}
	}
}

func mod(a, b int) int { return (a%b + b) % b }
