package game

import (
	"encoding/json"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Store keeps files; the window hands in the folder of the user, tests hand in a map.
type Store interface {
	Read(name string) []byte // nil: there is none
	Write(name string, b []byte) error
	Remove(name string)
}

// Speaker plays effects and tunes.
type Speaker interface {
	Play(name string, vol, pan int) // vol 0..100, pan -100..100
	Tune(name string)               // begins softly, "" ends it
	Beat(name string, per int)      // begins at once, a beat every so many ticks
	Mood(name string, amount int)   // what is in the air: "rain", "sea", "crickets"..., 0..100; see music.go
	Volume(music, sfx int)          // 0..100
}

// Settings belong to the player, not to a world.
type Settings struct {
	English bool
	Told    bool // the language was chosen by the player
	Size    int  // 1..6 times 640 x 360, 0: as large as fits
	Full    bool
	Music   int // 0..10
	Sfx     int
	Mute    bool
	Hush    bool // silent while another window is in front
	Shake   bool // the picture may shake and flash
	Scan    bool // lines like an old screen
	Hints   bool
	Alone   int // after so many seconds without the player he lives by himself; 0: after a minute
	AutoMin int `json:",omitempty"` // the same in minutes, as it was written down before 1.2
	Mini    bool
	Last    int  // slot that was played last
	South   bool // the southern half of the world: seasons turned round
	Names   bool // names over the heads
	Simple  bool // light without shadows of lamps, glow and fog
	Calm    bool // the world is painted thirty times a second instead of sixty
	Hud     int  // the instruments: 0 come when they are wanted, 1 always, 2 never
	Stage   int  // the scene of the title, counted from 1; 0: they take turns
	Turn    int  // which one comes next
}

// Screen is something that fills the window or lies above others. Run draws it and, if it is on top, takes the input.
type Screen interface {
	Run(g *Game, on bool)
}

// Game is the whole program without its window.
type Game struct {
	C     *px.Canvas // the picture, 640 x 360
	In    *Input
	T     int // ticks since the start
	Set   Settings
	Files Store
	Snd   Speaker
	W     *World // the world that is played, nil at the title
	Quit  bool
	Blind bool // a robot plays, nobody looks
	skip  bool // this tick is not looked at: the rules go on, the world is not painted
	Rest  int  // the window is not in front: the world is painted every so many ticks only

	ui        UI
	stack     []Screen
	view      *View
	toasts    []toast
	wipe      *wipe
	flash     int
	shot      func(name string, c *px.Canvas) // takes a photograph of the window
	Shots     []Postcard                      // photographs that the window should write to disk
	tune      string
	want      string // the tune that belongs here, and for how long it has been another one; see music.go
	wantT     int
	tuneAt    string
	heard     hearing
	songPage  int        // of his records in the settings
	doll      *Doll      // for pictures of him in the interface
	pc        *computer  // its little computer remembers the page
	back      *px.Canvas // the world of the last tick, see Settings.Calm
	backAt    int
	head      *[Slots + 1]*Head // what the list of worlds shows
	tilt      *tilt             // the camera turns
	dive      *dive             // into a game or out of it
	reel      bool              // this program is for videos: "continue" begins the show
	show      *show             // which goes on at the moment
	wantPhoto string            // name under which the picture of this tick is kept
	toastY    int               // where messages begin
	prints    prints            // photographs that are at hand
	zoomed    []uint32
	still     int // ticks since the mouse was moved
}

type toast struct {
	icon, text string
	t          int
	coins      int
}

// wipe hides a change of the picture behind a curtain of dots.
type wipe struct {
	t    int
	do   func()
	kind int
}

// New makes the program and shows the title.
func New(files Store, snd Speaker, now time.Time) *Game {
	g := &Game{C: px.NewCanvas(W, H), In: &Input{Now: now}, Files: files, Snd: snd, view: newView()}
	g.Set = Settings{Size: 2, Music: 6, Sfx: 7, Shake: true, Hints: true, Names: true, English: Abroad}
	if b := files.Read("settings.json"); b != nil {
		_ = json.Unmarshal(b, &g.Set)
		if m := g.Set.AutoMin; m > 2 && g.Set.Alone == 0 { // who had chosen something keeps it
			g.Set.Alone = m * 60
		}
		g.Set.AutoMin = 0
	}
	g.ui = UI{g: g, c: g.C, focus: map[string]string{}}
	SetEnglish(g.Set.English)
	g.Volume()
	g.stack = []Screen{newTitle(g)}
	return g
}

// SaveSettings writes them down.
func (g *Game) SaveSettings() {
	b, _ := json.MarshalIndent(&g.Set, "", " ")
	_ = g.Files.Write("settings.json", b)
	SetEnglish(g.Set.English)
	g.Volume()
}

// Volume tells the speaker how loud it should be.
func (g *Game) Volume() {
	if g.Set.Mute {
		g.Snd.Volume(0, 0)
	} else {
		g.Snd.Volume(g.Set.Music*10, g.Set.Sfx*10)
	}
}

// Sound plays an effect.
func (g *Game) Sound(name string) { g.Snd.Play(name, 100, 0) }

// Tune changes the music.
func (g *Game) Tune(name string) {
	if g.tune != name {
		g.tune = name
		g.Snd.Tune(name)
	}
}

// Beat begins a tune at this moment, for a play in which one has to keep time.
func (g *Game) Beat(name string, per int) {
	g.tune = name
	g.Snd.Beat(name, per)
}

// Push puts a screen on top, Pop takes the top one away.
func (g *Game) Push(s Screen) { g.stack = append(g.stack, s) }

// Pop takes the top screen away.
func (g *Game) Pop() {
	if len(g.stack) > 1 {
		g.stack = g.stack[:len(g.stack)-1]
	}
	g.ui.field = ""
}

// Top is the screen that takes the input.
func (g *Game) Top() Screen { return g.stack[len(g.stack)-1] }

// Swap replaces everything by one screen.
func (g *Game) Swap(s Screen) { g.stack = append(g.stack[:0:0], s) }

// Wipe closes a curtain, does something and opens it again.
func (g *Game) Wipe(kind int, f func()) {
	if g.wipe != nil {
		if g.wipe.do != nil {
			g.wipe.do()
		}
	}
	g.wipe = &wipe{do: f, kind: kind}
}

// Toast shows a small message for a while.
func (g *Game) Toast(icon, text string) {
	for i := range g.toasts {
		if g.toasts[i].text == text {
			g.toasts[i].t = min(g.toasts[i].t, 20)
			return
		}
	}
	g.toasts = append(g.toasts, toast{icon: icon, text: text})
}

// coins tells what he has earned; what comes soon after is added on the same slip.
func (g *Game) coins(n int) {
	for i := range g.toasts {
		if t := &g.toasts[i]; t.coins > 0 && t.t < 170 {
			t.coins += n
			t.t, t.text = min(t.t, 20), "+"+num(t.coins)
			return
		}
	}
	g.toasts = append(g.toasts, toast{icon: "coin", text: "+" + num(n), coins: n})
}

// Tick lets one sixtieth of a second go by and paints the picture.
func (g *Game) Tick(in *Input) {
	if d := g.show; d != nil {
		if in = d.lead(in); in == nil {
			return
		}
	}
	in.tick(g.In)
	g.In = in
	g.T++
	if g.Files == nil {
		return
	}
	if in.Press(KMute) && g.ui.field == "" {
		g.Set.Mute = !g.Set.Mute
		g.SaveSettings()
		g.Toast("", pick("Sound ", "声音")+pick2(!g.Set.Mute))
	}
	c := g.C
	c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
	g.toastY = 64
	if g.still++; in.MMoved || in.MHeld != 0 {
		g.still = 0
	}
	real := *in
	n := len(g.stack)
	from := 0
	for i := n - 1; i >= 0; i-- {
		if _, ok := g.stack[i].(over); !ok {
			from = i
			break
		}
	}
	l := g.stack
	g.ui.point = false
	for i := from; i < n && i < len(l); i++ {
		on := i == n-1 && g.wipe == nil && g.dive == nil
		if !on {
			g.In = &Input{Now: in.Now, MX: -1, MY: -1, any: in.any}
		} else {
			g.In = &real
		}
		l[i].Run(g, on)
	}
	g.In = &real
	if g.dive != nil {
		g.drawDive()
	}
	if g.wantPhoto != "" {
		g.Photo(g.wantPhoto)
		g.wantPhoto = ""
	}
	g.drawToasts()
	if g.flash > 0 {
		if g.Set.Shake {
			c.Glaze(0, 0, W, H, px.RGB(255, 250, 235), g.flash)
		}
		g.flash = g.flash * 7 / 8
	}
	if w := g.wipe; w != nil {
		g.drawWipe(w)
	}
	g.conduct()
	if g.ui.mouse && !g.Blind && g.wipe == nil && g.still < 240 { // an arrow that rests goes out of the picture
		g.drawMouse()
	}
	if d := g.show; d != nil {
		d.finish()
	}
}

// over is a screen that leaves the one below visible.
type over interface{ Over() }

func pick2(on bool) string {
	if on {
		return pick("on", "开")
	}
	return pick("off", "关")
}

func (g *Game) drawMouse() {
	if g.In.MIn {
		g.pointer(g.In.MX, g.In.MY, g.ui.point, g.In.MHeld&1 != 0)
	}
}

func (g *Game) drawWipe(w *wipe) {
	const n = wipeN
	w.t++
	t := w.t
	if t == n {
		if f := w.do; f != nil {
			w.do = nil
			f()
		}
	}
	k := t
	if t > n+4 {
		k = 2*n + 4 - t
	}
	k = clamp(k, 0, n)
	switch w.kind {
	case curtainWave: // goes through the picture from below
		top, low := H+16-(H+32)*k/n, H+20
		if t > n+4 {
			top, low = -20, (H+40)*k/n-20
		}
		for x := 0; x < W; x += 4 {
			d := (px.Sin(x*2+t*9)*9>>14 + px.Sin(x*5-t*7)*4>>14) &^ 1
			a, b := top+d, low+d
			for i, r := range [...]struct {
				h int
				c uint8
			}{{4, px.Grey[7]}, {6, px.Water[5]}, {14, px.Water[4]}, {40, px.Water[3]}, {110, px.Water[2]}, {900, px.Water[1]}} {
				if y1 := min(a+r.h, b); y1 > a {
					if g.C.Rect(x, a, 4, y1-a, r.c); i > 2 && hash(x/4, i, 99)%5 == 0 && y1-a > 20 { // bubbles
						g.C.Rect(x, y1-8-hash(x, i, 99)%12&^1, 4, 4, px.Water[5])
					}
				}
				a += r.h
			}
			if t > n+4 && b > -8 {
				g.C.Rect(x, b-4, 4, 4, px.Grey[7])
			}
		}
	default:
		g.drawShape(k)
	}
	if t >= 2*n+4 && g.wipe == w {
		g.wipe = nil
	}
}

func isqrt(n int) int {
	r := 0
	for b := 1 << 15; b > 0; b >>= 1 {
		if (r+b)*(r+b) <= n {
			r += b
		}
	}
	return r
}

func (g *Game) drawToasts() {
	y := g.toastY
	for i := 0; i < len(g.toasts); i++ {
		t := &g.toasts[i]
		t.t++
		if t.t > 200 {
			g.toasts = append(g.toasts[:i], g.toasts[i+1:]...)
			i--
			continue
		}
		if i > 5 {
			continue
		}
		w := px.Text12.Width(t.text) + 20
		if t.icon != "" {
			w += 28
		}
		x := 8 - max(0, 10-t.t)*(w+8)/10 - max(0, t.t-190)*(w+8)/10
		x &^= 1
		g.box(x, y, w, 28, cPaper)
		tx := x + 10
		if t.icon != "" {
			g.icon(t.icon, x+4, y, px.Opt{})
			tx = x + 34
		}
		g.text(tx, y+7, t.text)
		y += 32
	}
}

// Photo puts the picture of the window into the list of pictures to be written.
func (g *Game) Photo(name string) {
	c := px.NewCanvas(W, H)
	copy(c.P, g.C.P)
	g.Shots = append(g.Shots, Postcard{name, c})
}
