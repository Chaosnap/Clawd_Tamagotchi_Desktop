package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// For the time being: what the rest of the program needs to be built.

type folkDef struct {
	ID   string
	Name Tx
}

var folkDefs []*folkDef

// Folk is a neighbour.
type Folk struct {
	Actor
	def *folkDef
}

func (f *Folk) tick(w *World) {}
func (w *World) makeFolk()    {}
func (w *World) folkDawn()    {}

// Animal lives on the farm.
type Animal struct{ X, Y int }

// Pet is an animal that walks about.
type Pet struct {
	Actor
	An *Animal
}

func (p *Pet) Draw(v *View)         {}
func (p *Pet) tick(w *World)        {}
func (p *Pet) hint(w *World) string { return "" }
func (w *World) makePets()          {}
func (w *World) petMinutes(n int)   {}
func (w *World) petDawn()           {}

// Critter flies or crawls about.
type Critter struct {
	x, y, z int
	item    string
}

func (c *Critter) slow() bool { return false }
func (w *World) tickBits()    {}
func (w *World) seedBits()    {}

// Talk is a conversation.
type Talk struct{}

// Feast is a special day.
type Feast struct{ ID string }

type tag struct{}

func (w *World) feastOf(d Date) *Feast { return nil }
func (w *World) decorate()             {}
func (w *World) dawnFeast()            {}
func (w *World) growTree(d Drop)       {}

// Plot is a bed of earth.
type Plot struct {
	X, Y int
	Crop string
	Wet  int
}

func (p *Plot) in() int                                { return 0 }
func (p *Plot) ripe() bool                             { return false }
func (w *World) plotFor(x, y int) *[2]int              { return nil }
func (w *World) plotHint(x, y int) string              { return "" }
func (w *World) farmMinutes(n int)                     {}
func (w *World) farmDawn()                             {}
func (w *World) addSeeds(crop string, g [3]int, n int) {}
func (w *World) sellCrate()                            {}
func (w *World) sprinkleDrops()                        {}
func (w *World) mailDawn(first bool)                   {}
func (w *World) stockShops()                           {}
func (w *World) music()                                {}
func (w *World) furnishHouse(p *Place, c *Cell)        {}

type use struct{ Hint Tx }

var uses = map[string]*use{}

func (w *World) act(t *target)          {}
func (w *World) actNow(s *S, t *target) {}
func (w *World) useHeld()               {}
func (w *World) held() string           { return w.Hot[w.HotAt] }
func (w *World) autopilot()             {}
func (w *World) nudge()                 {}
func (w *World) crossDoor()             {}

type morphDef struct {
	Sprite                       string
	Map                          *px.Map
	Alpha, High, Eyes, At, Speed int
}

var morphs = map[string]*morphDef{}

func (w *World) unmorph() { w.hero.morph = nil }

func drawPainting(v *View, t *Thing) {}

type title struct{}

func newTitle(g *Game) Screen { return &title{} }

func (t *title) Run(g *Game, on bool) {}
