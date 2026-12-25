package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/co"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
	"slices"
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
	selfie     *lens    // a picture that he takes of himself in this tick
	angling    *angling // he is fishing, and the player holds the rod
	talk       *Talk
	shows      []*co.C // events that run beside everything else
	camX, camY int
	camTo      *[2]int  // the camera looks at this point instead of at him
	swung      *Thing   // the swing that he has moved
	thins      []*Thing // what one can see through at the moment, because he is behind it
	quake      int
	plan       dayWeather
	next       dayWeather
	air        Air   // the weather that can be seen
	airTo      Air   // what it is going to be
	airMin     int64 // the minute for which that is right
	bolt       int   // ticks since the last flash of lightning
	boltAt     int   // where it was
	thunder    int   // ticks until it can be heard
	specks     int
	painted    int
	idle       int  // ticks without steering
	auto       bool // he lives by himself at the moment
	autoT      int  // ticks since he began to
	mind       mind
	plotAt     map[plotKey]*Plot
	cleared    int // how large the field is that can be seen on the land
	mini       *px.Canvas
	miniKey    int
	signs      [][4]int // where on it something stands: x, y, w, h
	feast      *Feast
	festal     *Feast        // the one for which the plaza is decorated, today or in some days
	board      func(g *Game) // what a game at a feast paints over the world
	bot        int           // the key that he touches in it when he plays by himself, from 1 on
	cue        string        // the tune that a scene asks for
	led        string        // what is written on the boards at the plaza
	partying   int           // they have come to his house for the birthday
	tiles      [4][4]int     // places on the screen that stand for the four arrows in a play
	afar       bool          // the camera has stepped back from a sight
	toGo       int           // the last ten seconds of the year
	toGoT      int
	feastDay   int
	since      int // ticks since the last autosave
	near       *target
	hintUp     int // so far the hint for it has gone up, away from his face
	photoFrame int
	T          int
	gone       int    // minutes since the player was here
	dark       bool   // the light is off (surprise party)
	song       string // record that he put on
	songT      int
	songAt     string // where it can be heard, "" everywhere
	zone       int    // the part of the land in which he is, counted from 1, see music.go
	playing    int    // he sits at an instrument
	freeKeys   bool   // and the player plays it
	lead       [2]int // how far the camera is away from him, 1/256 of a pixel like his place
	glides     [2]int // how fast that changes
	fine       [2]int // where camX and camY are exactly, 1/16 of a pixel
	camWas     [2]int
	camAt      *Place
	talkingTo  *Folk
	light      *staged // of a scene that does not happen now
	props      []*prop // what has come by
	theatre    *stage  // there is no land, all of it happens on a stage of the title
	guests     []*guest
	rockets    []rocket
	voices     []*Actor // of things that speak for a moment
	event      string   // the thing that happens at the moment
	lately     []string
	chanceT    int        // ticks until the next one
	eager      bool       // things happen in a world without a save, too (tests)
	cast       []Drawable // walks through the credits
	hideHud    int        // ticks without instruments
	hotT       int        // ticks that the name of the thing in his claw is shown
	moving     bool
	gustT      int
	deeds      []deed         // what he did while the player was away
	did        map[string]int // and when he did such a thing last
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
	if w.Snaps == nil {
		w.Snaps = map[string]*Snap{}
	}
	if w.Flags["kit:camera"] == 0 { // everybody has a camera
		w.Flags["kit:camera"], w.Tools["camera"] = 1, max(1, w.Tools["camera"])
		if !slices.Contains(w.Hot[:], "camera") {
			if i := slices.Index(w.Hot[:], ""); i >= 0 {
				w.Hot[i] = "camera"
			}
		}
	}
}

// startKit is what he owns on the first day.
func (w *World) startKit() {
	for _, s := range []Stack{{"berry", 3, 0}, {"coffee", 2, 1}, {"bread", 1, 1}} {
		w.add(s.ID, s.N, s.Q)
	}
	for _, l := range []Lot{{Crop: "radish", N: 6}, {Crop: "carrot", N: 6}, {Crop: "potato", N: 4}} { // the first one lies on top of the bag
		w.addSeeds(l.Crop, [3]int{1, 1, 1}, l.N)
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
	w.live = live{g: g, slot: slot, bolt: 999, places: map[string]*Place{}, plotAt: map[plotKey]*Plot{}, painted: -1, miniKey: -1, feastDay: -1}
	g.W, g.pc = w, nil
	w.fill()
	for _, s := range w.Lent { // the game was closed while the stall was open
		w.add(s.ID, s.N, s.Q)
	}
	w.Lent = nil
	w.rnd = NewRand(uint64(w.Seed)*77 + uint64(w.Clock.Age) + 5)
	w.land = newLand()
	w.places["land"] = w.land
	w.buildPlaces()
	w.resettle()
	w.clearAcres()
	for _, d := range w.Planted {
		w.growTree(d)
	}
	for _, p := range w.Plots {
		w.plotAt[p.key()] = p
	}
	w.hero = &Hero{Actor: Actor{ID: "hero", Wide: 14, Speed: 384, Dir: Front}, doll: NewDoll()}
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
		}
	}
	if w.Seen > 0 {
		w.gone = int(clampL(civil(g.In.Now)-w.Seen, 0, 1<<30))
	}
	w.makeFolk()
	w.makePets()
	w.setDay()
	w.colours()
	w.idle = max(0, g.Set.patience()-4*60) // whoever only wants to look does not have to wait
}

// stow writes the live things back into the fields that are saved.
func (w *World) stow() {
	if w.hero == nil {
		return
	}
	w.At = w.hero.Place.ID
	w.X, w.Y = w.hero.Px()
	if a := w.angling; a != nil { // the picture with the water is not a place where one can wake up
		w.At, w.X, w.Y = a.fromAt, a.from[0], a.from[1]
	}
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

func (w *World) season() Season { return w.seasonOf(w.Clock.Day()) }

func (w *World) steered() bool { return !w.auto }

// setDay fixes what belongs to the date.
func (w *World) setDay() {
	d := w.Clock.Day()
	w.plan, w.next = planOf(w.Seed, d, w.seasonOf(d)), planOf(w.Seed, d+1, w.seasonOf(d+1))
	w.airMin = -1
	if d == w.feastDay {
		return
	}
	w.feastDay = d
	if w.feast = w.feastOf(w.Clock.Today()); w.feast == nil && w.birthdayToday() { // it is made up for in the week after
		w.feast = feastByID("birthday")
	}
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
	speed *= w.hurry()
	was := w.Clock.Civ
	if n := w.Clock.tick(g.In.Now, speed); n > 0 {
		w.pass(n, int(w.Clock.Civ-was))
	}
	if w.T == 90 && w.Clock.Own && w.gone > 1200 { // his own time waited for the player
		w.thinks(T("You were away for "+num((w.gone+720)/1440)+" days. Here it was one long yawn.", "你走了 "+num((w.gone+720)/1440)+" 天。在我这儿，只是打了个长长的哈欠。"))
	}
	w.Seconds += b2i(w.T%60 == 0)
	w.colours()
	w.tickAir()

	w.hero.tick(w)
	for _, f := range w.folk {
		f.tick(w)
	}
	for _, p := range w.pets {
		p.tick(w)
	}
	for _, q := range w.guests {
		q.tick(w)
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
	w.tickChance()
	n := 0
	for _, a := range w.voices {
		if a.bubbleT--; a.bubbleT > 0 {
			w.voices[n] = a
			n++
		}
	}
	w.voices = w.voices[:n]
	n = 0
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
	if w.board != nil {
		w.hideHud = max(w.hideHud, 2)
	}
	if w.hideHud > 0 {
		w.hideHud--
	}
	w.tickFeast()
	for _, t := range w.here.Things {
		if t.Shake > 0 {
			t.Shake--
		}
	}
	w.restSwing()
	w.tickThin()
	w.sky()
	if w.since++; w.since > 60*60 {
		w.since = 0
		w.save(g, w.slot)
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// pass lets n minutes go by, also many at once after a break; real is how long the break was.
func (w *World) pass(n, real int) {
	long, away := n > 45, n >= 1200
	if away {
		w.deeds, w.did = nil, map[string]int{}
	}
	end := w.Clock.Civ
	start := end - int64(n)
	for at := start; at < end; {
		k := min(end-at, 10)
		at += k
		w.Clock.Civ = at
		if d := w.Clock.Day(); d != w.LastDay {
			if away && at-start > 360 {
				w.alone(w.LastDay)
			}
			w.LastDay = d
			w.setDay()
			w.dawn(false)
		}
		w.minutes(int(k), long)
	}
	w.Clock.Civ = end
	if long {
		w.setDay()
		w.afterBreak(n, real)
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
	w.skyMinutes(long)
}

// skyMinutes: what happens when there is something to be seen in the sky.
func (w *World) skyMinutes(long bool) {
	a := &w.airTo
	once := func(k string, on bool, icon string, t Tx, diary Tx) bool {
		if !on || w.Daily[k] > 0 {
			return false
		}
		w.Daily[k] = 1
		w.stat(k)
		if !long {
			w.g.Toast(icon, t.String())
			w.feel(0, 0, 50)
		}
		if w.Count[k] == 1 {
			w.note(diary, "")
		}
		return true
	}
	if once("bow", a.Bow > 150, "rainbow", T("A rainbow! Its end must be somewhere out there.", "有彩虹！尽头应该就在外面某个地方。"), T("There was a rainbow. I looked for the end. It is a real place.", "出了彩虹。我去找了尽头，是个真的地方。")) {
		w.strew(w.rnd, func(k uint8) bool { return k == grass || k == meadow }, 70, 50, 260, 138, 1, []string{"rainbow"})
	}
	once("aurora", a.Aurora > 110, "", T("Northern lights are out. Look up from the peak.", "极光出来了，去山顶看吧。"), T("The sky was green and moved like water. Nobody complained.", "天是绿的，像水一样在动。没有人投诉。"))
	once("meteor", a.Meteor > 160, "", T("Shooting stars tonight. Wishes are free.", "今晚有流星。许愿不收费。"), T("Stars fell. I made a wish and wrote a test for it.", "星星掉下来了。我许了愿，还给它写了个测试。"))
}

// dawn begins a day.
func (w *World) dawn(first bool) {
	w.Daily = map[string]int{}
	if first {
		w.Flags["since"] = w.Clock.Day() + 1
	}
	w.sellCrate()
	w.farmDawn()
	w.petDawn()
	w.sprinkleDrops()
	w.mailDawn(first)
	w.folkDawn()
	w.dawnFeast()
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
	h, from := w.hero, w.here
	h.put(p, x, y)
	h.Dir = dir
	w.here = p
	w.camX, w.camY, w.camAt = x, y-10, nil
	if p.Side() != nil {
		w.camY = y - 28
	}
	w.bits, w.dust, w.fires, w.prints, w.rockets = nil, nil, nil, nil, nil
	w.near, w.afar = nil, false
	w.seedBits()
	w.assemble()
	w.comesHome(from)
}

func clampL(v, a, b int64) int64 { return max(a, min(b, v)) }

func mod(a, b int) int { return (a%b + b) % b }
