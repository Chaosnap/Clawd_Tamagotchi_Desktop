package game

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/co"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The show: the game plays itself for a video, chapter after chapter, and writes below what is to be seen. The program in the folder demo
// opens the game with OpenShow. Its title is the usual one; "continue" begins the show. Everything in it is done with the means of the
// game: scripts lead him about, the hand of the show presses keys and moves the arrow, and the robots that try out the small games play
// them. The show only adds the line below, the name of a chapter, and the passages from one to the next.
//
// Its worlds are only there for a moment and are written nowhere. It has a clock of its own, so that it is the same every time.

// part is a chapter.
type part struct {
	ID   string
	Name Tx
	Tune string // for all of it; "": what the game would play
	Bare bool   // its name is not written into the picture
	Do   func(d *show)
}

// show is the director.
type show struct {
	g      *Game
	parts  []part
	at     int   // the chapter that runs
	c      *co.C // its script
	t, T   int   // ticks of this chapter, and of all
	ending bool
	pause  bool
	mute   bool // without words
	flow   bool // the chapter before has come to its end, so this one can go on where he is
	was    Settings

	keys, kept uint32 // the keys that the hand holds, now and a tick ago
	hits       uint32 // and those that it only touches in this tick
	btn, btn0  uint8  // and the buttons of the mouse
	mx, my     int    // the arrow, 1/256 of a pixel of the canvas
	mx0, my0   int
	arrow      bool // it is in the picture
	wheel      int

	lines []string // what is written below
	lineT int      // for how long it has been there
	need  int      // and how long it takes to read
	axis  int      // its middle
	above bool     // and whether it stands at the upper edge
	high  bool     // the next line stands at the upper edge, because something else is below
	mid   int      // its middle, if that is not the middle of the window
	tag   string   // what this picture is called, in the corner below
	nameT int      // ticks since the name of the chapter appeared; negative: it is still to come
	tune  string
	turn  *tilt         // a passage between two chapters
	clean []uint32      // the last picture without words
	shift time.Duration // how far its clock has been moved, for a feast
	talk  bool          // messages of the game may be seen
	shots int           // photographs that the player has taken in this tick

	Log  []string // what was written when, for the check
	Miss []string // what did not happen that should have
}

const (
	nameTime = 170     // for how long the name of a chapter is to be seen
	gone     = 1 << 20 // it has been shown
)

var showDay = time.Date(2026, 7, 4, 10, 0, 0, 0, time.UTC)

// now is the time on the clock of the show.
func (d *show) now() time.Time {
	return showDay.Add(time.Duration(d.T)*time.Second/60 + d.shift)
}

// showStore keeps the settings where the program wants them, and everything else nowhere.
type showStore struct {
	disk Store
	memStore
}

func (s *showStore) Read(n string) []byte {
	if n == "settings.json" {
		return s.disk.Read(n)
	}
	return s.memStore.Read(n)
}

func (s *showStore) Write(n string, b []byte) error {
	if n == "settings.json" {
		return s.disk.Write(n, b)
	}
	return s.memStore.Write(n, b)
}

func (s *showStore) Remove(n string) {
	if n != "settings.json" {
		s.memStore.Remove(n)
	}
}

// OpenShow makes the program for videos.
func OpenShow(files Store, snd Speaker, now time.Time) *Game {
	mem := &showStore{files, memStore{}}
	g := New(mem, snd, now)
	if !g.Set.Told { // nobody is asked for the language: the first time it is Chinese, the settings can change it
		g.Set.Told, g.Set.English = true, false
		SetEnglish(false)
	}
	g.Set.Last = 1
	w := newWorld(pick("Clawd", "小克"), [2]int{}, false, 7) // the line that the title offers
	w.Clock.Age, w.Clock.Civ, w.Level, w.Coins, w.Seconds = 24*1440, civil(now), 14, 2480, 48211
	if b, err := json.Marshal(w); err == nil {
		_ = mem.Write(slotName(1), b)
	}
	g.heads(true)
	g.reel = true
	g.Swap(newTitle(g))
	return g
}

// roll begins the show at the title.
func (g *Game) roll() {
	d := &show{g: g, parts: showParts(), was: g.Set, nameT: gone, clean: make([]uint32, W*H)}
	g.Wipe(curtainClawd, func() {
		if t, ok := g.stack[0].(*title); ok && t.q != nil {
			t.q.close()
		}
		g.toasts = nil
		s := &g.Set // it looks as good as it can, and nothing lies over it
		s.Hud, s.Hints, s.Names, s.Calm, s.Simple, s.Shake = hudNone, false, false, false, false, true
		g.show = d
		d.start(0)
	})
}

// start begins a chapter.
func (d *show) start(i int) {
	d.c.Kill()
	if i >= len(d.parts) {
		d.stop()
		return
	}
	g, p := d.g, d.parts[i]
	d.at, d.t, d.pause = i, 0, false
	d.keys, d.btn, d.arrow, d.wheel = 0, 0, false, 0
	d.lines, d.high, d.mid, d.tag, d.talk, d.tune, d.turn = nil, false, W/2, "", false, p.Tune, nil
	d.nameT = -40
	if p.Bare {
		d.nameT = gone
	}
	g.flash, g.ui.mouse = 0, false
	g.T = 1<<20 + i<<14 // what is left to chance is the same every time
	d.flow = false
	d.note("== " + p.ID + "  " + p.Name.String())
	d.c = co.New(func(*co.C) { p.Do(d) })
}

func (d *show) note(s string) {
	d.Log = append(d.Log, fmt.Sprintf("%d:%02d.%02d  %s", d.T/3600, d.T/60%60, d.T%60*100/60, s))
}

// stop ends the show: back to the title.
func (d *show) stop() {
	if d.ending {
		return
	}
	d.ending, d.pause = true, false
	d.keys, d.btn, d.arrow, d.lines, d.tag, d.nameT = 0, 0, false, nil, "", gone
	d.note("== end")
	d.g.Wipe(curtainClawd, d.over)
}

// over gives everything back.
func (d *show) over() {
	g, s, q := d.g, &d.g.Set, &d.was
	if g.show != d {
		return
	}
	d.c.Kill()
	s.Hud, s.Hints, s.Names, s.Calm, s.Simple, s.Shake = q.Hud, q.Hints, q.Names, q.Calm, q.Simple, q.Shake
	g.show, g.tilt, g.dive, g.flash = nil, nil, nil, 0
	g.toTitle()
}

// lead gives the input of a tick: that of the show, not that of whoever sits before it. He can turn over the chapters (left, right), hold
// the picture (space), take the words away (H) and go back to the title (Esc). nil: the picture stands still.
func (d *show) lead(in *Input) *Input {
	if !d.ending {
		switch {
		case in.Press(KMenu) || in.Press(KB):
			d.stop()
		case in.Press(KA) || in.Press(KEnter):
			d.pause = !d.pause
		case in.Press(KLeft) && d.t < 150 && d.at > 0:
			d.start(d.at - 1)
		case in.Press(KLeft):
			d.start(d.at)
		case in.Press(KRight):
			d.start(d.at + 1)
		case in.Press(KPeek):
			d.mute = !d.mute
			if d.pause && !d.g.Blind { // the picture stands still: only the words go or come
				copy(d.g.C.P, d.clean)
				if !d.mute {
					d.write()
				}
			}
		}
	}
	if d.pause {
		return nil
	}
	d.t++
	d.T++
	d.shots = len(d.g.Shots)
	d.kept, d.btn0, d.mx0, d.my0, d.wheel, d.hits = d.keys, d.btn, d.mx, d.my, 0, 0
	d.g.In.any = 0 // somebody is there
	if !d.ending {
		if d.c.Step(); d.c.Done() {
			d.start(d.at + 1)
			d.flow = true
		}
	}
	out := &Input{Now: d.now(), MX: -1, MY: -1, Held: d.keys, Hit: d.keys&^d.kept | d.hits | in.Hit&(1<<KMute)}
	if d.arrow {
		out.MX, out.MY, out.MIn = d.mx>>8, d.my>>8, true
		out.MMoved = d.mx>>8 != d.mx0>>8 || d.my>>8 != d.my0>>8
		out.MHeld, out.MHit, out.MLet, out.Wheel = d.btn, d.btn&^d.btn0, d.btn0&^d.btn, d.wheel
		d.g.ui.mouse = d.g.ui.mouse || out.MMoved || out.MHeld != 0
	}
	return out
}

// finish comes after everything else has been painted: the passage, the name of the chapter and the line below.
func (d *show) finish() {
	g := d.g
	g.Shots = g.Shots[:min(len(g.Shots), d.shots)] // what he photographs in the show stays in it
	if !d.talk {
		g.toasts = nil
	}
	if d.turn != nil && !g.turned(d.turn) {
		d.turn = nil
	}
	if !g.Blind {
		copy(d.clean, g.C.P)
	}
	d.lineT++
	d.nameT++
	if !g.Blind && !d.mute {
		d.write()
	}
}

// write puts the words over the picture.
func (d *show) write() {
	c := d.g.C
	if len(d.lines) > 0 && d.lineT < d.need+100 {
		y := H - 18 - 28*len(d.lines)
		if d.above {
			y = 16
		}
		for i, s := range d.lines {
			lettered(c, d.axis-px.Text12.Width(s), y+i*28, s, px.Wood[8])
		}
	}
	if d.tag != "" {
		lettered(c, 22+px.Text12.Width(d.tag), H-32, d.tag, px.Gold[5])
	}
	if t := d.nameT; t >= 0 && t < nameTime { // letter by letter, in and out again
		name := []rune(d.parts[d.at].Name.String())
		a, b := 0, min(len(name), t/4+1)
		if t > 130 {
			a = min(len(name), (t-130)/4+1)
		}
		x := 26
		for i, r := range name {
			if i >= a && i < b {
				d.g.huge(string(r), x+px.Text12.Width(string(r))*3/2, 22, 3, px.Gold[5])
			}
			x += px.Text12.Width(string(r)) * 3
		}
	}
}

// lettered writes a line twice as large, with a dark edge, so that it can be read over anything.
func lettered(c *px.Canvas, x, y int, s string, col uint8) {
	x &^= 1
	for _, q := range [9][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-2, -2}, {2, -2}, {-2, 2}, {2, 2}, {0, 4}} {
		px.Text12.Big(c, x+q[0], y+q[1], s, px.Ink[1])
	}
	px.Text12.Big(c, x, y, s, col)
}

// ---- what the scripts work with

func (d *show) wait(n int) { d.c.Wait(n) }

// until waits for something, but not longer than n ticks.
func (d *show) until(n int, f func() bool) bool {
	for range n {
		if f() {
			return true
		}
		d.wait(1)
	}
	return f()
}

// want is until for something without which the chapter makes no sense: if it does not come, the check says so.
func (d *show) want(n int, what string, f func() bool) bool {
	if d.until(n, f) {
		return true
	}
	d.Miss = append(d.Miss, d.parts[d.at].ID+": "+what)
	d.note("MISSED " + what)
	return false
}

// tell writes a line below. The one before can always be read to its end first; at the upper edge it waits for the name of the chapter to go.
func (d *show) tell(t Tx) {
	d.read()
	for d.high && d.nameT < nameTime {
		d.wait(1)
	}
	s := t.String()
	d.lines, d.lineT, d.axis, d.above = px.Text12.Wrap(s, min(296, min(d.mid, W-d.mid)-10)), 0, d.mid, d.high
	d.need = 48 + 11*len([]rune(s))
	if english {
		d.need = 56 + 7*len(s)/2
	}
	d.need = max(d.need, 100)
	d.note(s)
}

// read waits until the line below has been read.
func (d *show) read() {
	for len(d.lines) > 0 && d.lineT < d.need {
		d.wait(1)
	}
}

// hush takes the line away as soon as it has been read.
func (d *show) hush() {
	d.read()
	d.lines = nil
}

// hold keeps keys down for some ticks.
func (d *show) hold(n int, l ...Btn) {
	bits := uint32(0)
	for _, k := range l {
		bits |= 1 << k
	}
	d.keys |= bits
	d.wait(n)
	d.keys &^= bits
}

// tap presses a key.
func (d *show) tap(k Btn) {
	d.hold(4, k)
	d.wait(2)
}

// point brings the arrow to a place on the canvas in n ticks.
func (d *show) point(x, y, n int) { d.follow(n, func() (int, int) { return x, y }) }

// follow brings it to something that may move meanwhile, with a small bow, as a hand does.
func (d *show) follow(n int, to func() (x, y int)) {
	if !d.arrow { // it comes in from below
		x, _ := to()
		d.arrow, d.mx, d.my = true, clamp(x+90, 0, W)<<8, (H+20)<<8
	}
	x0, y0 := d.mx, d.my
	for i := 1; i <= n; i++ {
		x, y := to()
		x, y = x<<8, y<<8
		e := smooth(i * 256 / n)
		b := px.Sin(i*128/n) * dist((x-x0)>>8, (y-y0)>>8) >> 11
		d.mx, d.my = lerp(x0, x, e)+b*sgn(y-y0), lerp(y0, y, e)-b
		d.wait(1)
	}
	x, y := to()
	d.mx, d.my = x<<8, y<<8
}

// widget finds something on the page that is open; at says where in it, 0..256.
func (d *show) widget(id string, at int) (x, y int, ok bool) {
	for _, q := range d.g.ui.now {
		if q.id == id {
			return q.x + q.w*at>>8, q.y + q.h/2, true
		}
	}
	return
}

// onto brings the arrow to a widget.
func (d *show) onto(id string, n int) bool {
	if !d.want(90, "there is no "+id, func() bool { _, _, ok := d.widget(id, 128); return ok }) {
		return false
	}
	x, y, _ := d.widget(id, 128)
	d.follow(n, func() (int, int) {
		if u, v, ok := d.widget(id, 128); ok {
			x, y = u, v
		}
		return x, y
	})
	return true
}

// press brings it there and clicks.
func (d *show) press(id string, n int) {
	if d.onto(id, n) {
		d.wait(8)
		d.click()
	}
}

// click presses the button where the arrow is.
func (d *show) click() {
	d.btn = 1
	d.wait(5)
	d.btn = 0
	d.wait(3)
}

// act lets him do something and waits until it is done, but not longer than n ticks.
func (d *show) act(n int, f func(s *S)) bool {
	done := false
	w := d.g.W
	w.run(&w.hero.Actor, false, func(s *S) {
		f(s)
		done = true
	})
	return d.until(n, func() bool { return done })
}

// does begins something without waiting for its end.
func (d *show) does(f func(s *S)) {
	w := d.g.W
	w.run(&w.hero.Actor, false, f)
}

// quit leaves the world of the picture before.
func (d *show) quit() {
	g := d.g
	if g.W != nil {
		g.W.leave()
	}
	if g.dive, g.tilt = nil, nil; g.wipe != nil && g.wipe.do != nil {
		g.wipe = nil
	}
	d.shift = 0
	g.In.Now = d.now()
}

// world makes a new one for the chapter and goes into it.
func (d *show) world(s Season, day, min int, q Weather) *World {
	d.quit()
	w := stageWorld(d.g, s, day, min, q)
	w.Food, w.Rest, w.Fun, w.Level, w.Coins = 860, 900, 620, 12, 1200
	d.settled(w)
	return w
}

// feast makes a world on the day of a feast, so much later than a quarter of an hour after its beginning. It goes by a real clock, so that
// of the show is moved to that day. He takes part by himself.
func (d *show) feast(id string, later time.Duration) *World {
	d.quit()
	w := feastWorld(d.g, id)
	now := d.g.In.Now.Add(later)
	d.shift = now.Sub(d.now())
	w.Clock.Civ, d.g.In.Now = civil(now), now
	w.auto, w.autoT = true, 9*60
	w.day("revel") // nobody explains how it is played
	d.settled(w)
	return w
}

// settled: nothing is explained any more, and everybody knows him.
func (d *show) settled(w *World) {
	for _, k := range []string{"hud", "fish", "mine", "run"} {
		w.Flags["told:"+k] = 9
	}
	for _, f := range w.Friends {
		f.Met, f.P = true, 60
	}
	w.Name = pick("friend", "朋友") // this is how he speaks to whoever watches
	d.g.Swap(&play{})
}

// ahead lets the world go on for n ticks, or until f is true, before it is to be seen.
func (d *show) ahead(n int, f func() bool) (ok bool) {
	g := d.g
	d.unheard(func() {
		for range n {
			if ok = f != nil && f(); ok {
				return
			}
			g.W.tick()
			g.W.camera()
			g.tilt = nil
		}
		ok = f == nil || f()
	})
	return
}

// unheard does something without a sound.
func (d *show) unheard(f func()) {
	g := d.g
	snd := g.Snd
	g.Snd = noSpeaker{}
	f()
	g.Snd, g.flash = snd, 0
}

// seat puts a neighbour somewhere, and he stays there.
func (d *show) seat(id string, x, y, dir int) *Folk {
	w := d.g.W
	f := w.folkOf(id)
	f.put(w.here, x, y)
	f.home, f.rest, f.Unseen, f.Dir = [2]int{x, y}, false, false, dir
	w.direct(f, func(q *S) {
		for {
			q.Wait(60)
		}
	})
	return f
}

// put sets him down somewhere, spot is a name in the place.
func (d *show) put(place, spot string, dx, dy, dir int) {
	w := d.g.W
	p := w.places[place]
	q := p.Spots[spot]
	x, y := p.Near(q[0]+dx, q[1]+dy, 14)
	w.goTo(place, x, y, dir)
}

// cut goes over to another picture; do changes it. What happens in there is not heard.
func (d *show) cut(kind int, back bool, do func()) {
	g := d.g
	q := &tilt{kind: kind, back: back, him: [2]int{W / 2, H/2 + 14}, door: [2]int{W / 2, H/2 + 19}}
	if !g.Blind {
		q.old, q.now = append([]uint32(nil), d.clean...), make([]uint32, W*H)
	}
	d.unheard(do)
	d.turn = q
	g.Sound(passSounds[kind])
}

// sky sets the hour and the weather of the picture at once.
func (d *show) sky(min int, a Air) {
	if a.Way == 0 {
		a.Way = 1
	}
	d.g.W.light, d.g.W.airTo = &staged{min, a}, a
}

// lapse lets the hours of the picture go by: from one minute of the day to another in n ticks; each is called in every tick.
func (d *show) lapse(from, to, n int, each func(k int)) {
	w := d.g.W
	for i := range n {
		if w.light == nil {
			w.light = &staged{air: w.air}
		}
		w.light.min = mod(from+(to-from)*i/n, 1440)
		w.air.Blow += w.air.Way * 120
		if each != nil {
			each(i * 256 / n)
		}
		d.wait(1)
	}
}

// drift changes the weather of the picture little by little to another one in n ticks.
func (d *show) drift(n int, to Air) {
	w := d.g.W
	if w.light == nil {
		w.light = &staged{w.Clock.Min(), w.air}
	}
	from := w.light.air
	for i := 1; i <= n; i++ {
		a, k := &w.light.air, i*256/n
		for _, p := range [...][3]*int{{&a.Cloud, &from.Cloud, &to.Cloud}, {&a.Rain, &from.Rain, &to.Rain}, {&a.Snow, &from.Snow, &to.Snow}, {&a.Fog, &from.Fog, &to.Fog}, {&a.Storm, &from.Storm, &to.Storm}, {&a.Wind, &from.Wind, &to.Wind},
			{&a.Wet, &from.Wet, &to.Wet}, {&a.Puddle, &from.Puddle, &to.Puddle}, {&a.White, &from.White, &to.White}, {&a.Bow, &from.Bow, &to.Bow}, {&a.Aurora, &from.Aurora, &to.Aurora}, {&a.Meteor, &from.Meteor, &to.Meteor}, {&a.Temp, &from.Temp, &to.Temp}} {
			*p[0] = lerp(*p[1], *p[2], k)
		}
		w.airTo = *a
		d.wait(1)
	}
}

// ---- for the check

// Reel plays the show without a window, all of it or the first or the second half: see is called after every tick. It gives what was
// written when, and what went wrong.
func Reel(snd Speaker, blind, abroad bool, half int, see func(g *Game, chapter string, t int)) (log, miss []string) {
	Abroad = abroad
	if snd == nil {
		snd = noSpeaker{}
	}
	files := memStore{}
	g := New(files, snd, showDay)
	g.Set.Told, g.Set.English = true, abroad
	g.SaveSettings()
	g = OpenShow(files, snd, showDay)
	g.Blind = blind
	still := &Input{Now: showDay, MX: -1, MY: -1}
	for range 160 { // the title
		if g.Tick(still); half < 2 {
			see(g, "title", g.T)
		}
	}
	g.Tick(&Input{Now: showDay, MX: -1, MY: -1, Held: 1 << KA, Hit: 1 << KA})
	var d *show
	for i := 0; i < 20*3600; i++ {
		g.Tick(&Input{Now: showDay, MX: -1, MY: -1})
		if g.show == nil {
			if d != nil {
				break
			}
			continue
		}
		if d == nil {
			if d = g.show; half == 2 {
				d.Log, d.T = nil, 0
				d.start(halfway)
			}
		}
		if half == 1 && d.at == halfway {
			d.over()
			break
		}
		see(g, d.parts[d.at].ID, d.T)
	}
	if d == nil {
		return nil, []string{"it did not begin"}
	}
	if g.show != nil {
		d.Miss = append(d.Miss, "it does not end")
	}
	return d.Log, d.Miss
}

// Movie plays the show for a video that nobody has to record: the title for some seconds, all chapters, the title again, and then picture
// and sound go out. see is called after every tick with the name of the chapter ("": the title); left says how much there is still to be
// seen and heard, 256: all.
func Movie(snd Speaker, abroad bool, see func(g *Game, chapter string, left int)) (log, miss []string) {
	const before, after, out = 8 * 60, 8 * 60, 100
	Abroad = abroad
	files := memStore{}
	g := New(files, snd, showDay)
	g.Set.Told, g.Set.English = true, abroad
	g.SaveSettings()
	g = OpenShow(files, snd, showDay)
	g.Set.Stage = 1 + slices.Index(stageIDs, "camp")
	var d *show
	tick := func(key uint32, left int) {
		g.Tick(&Input{Now: showDay, MX: -1, MY: -1, Held: key, Hit: key})
		name := ""
		if d = cmp.Or(d, g.show); g.show != nil {
			name = d.parts[d.at].Name.String()
			if d.ending {
				g.Set.Stage = 1 + slices.Index(stageIDs, "pier") // the lanterns say goodbye
			}
		}
		see(g, name, left)
	}
	for range before {
		tick(0, 256)
	}
	tick(1<<KA, 256)
	for i := 0; i < 20*3600 && (d == nil || g.show != nil); i++ {
		tick(0, 256)
	}
	if d == nil {
		return nil, []string{"it did not begin"}
	}
	if g.show != nil {
		d.Miss = append(d.Miss, "it does not end")
	}
	for i := after; i > 0; i-- {
		tick(0, min(256, i*256/out))
	}
	return d.Log, d.Miss
}

// halfway is the chapter with which the second half of the reel begins.
const halfway = 8

// Chapters lists the names of all chapters.
func Chapters() (l []string) {
	for _, p := range showParts() {
		l = append(l, p.ID)
	}
	return
}

// Words is the line that is written below at the moment.
func (g *Game) Words() string {
	if g.show == nil {
		return ""
	}
	return strings.Join(g.show.lines, " ")
}

// Passing tells whether one picture is just turning into another.
func (g *Game) Passing() bool {
	return g.wipe != nil || g.tilt != nil || g.dive != nil || g.show != nil && g.show.turn != nil
}
