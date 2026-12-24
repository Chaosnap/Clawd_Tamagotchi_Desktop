package game

// For the time being: what the rest of the program needs to be built.

func (w *World) folkDawn() {}

// Feast is a special day.
type Feast struct {
	ID       string
	From, To int
}

type tag struct{}

func (w *World) feastOf(d Date) *Feast { return nil }
func (w *World) decorate()             {}
func (w *World) dawnFeast()            {}
func (w *World) feastHint() string     { return pick("Join in", "参加活动") }
func (w *World) joinFeast(s *S)        {}

func (w *World) stockShops()                    {}
func (w *World) music()                         {}
func (w *World) furnishHouse(p *Place, c *Cell) {}
func (w *World) autopilot()                     {}
func (w *World) chat(s *S, f *Folk)             { s.Do("wave") }
func (w *World) fish(s *S, x, y int)            { s.Do("cast") }
func (w *World) rocket(x, y int, shape string)  {}
func (w *World) skyLantern(x, y int)            {}

func nightStall(s *S, t *Thing)   { s.Do("shrug") }
func stargazing(s *S, t *Thing)   { s.spend("stars", "telescope", 300, 60, nil) }
func paintPicture(s *S, t *Thing) { s.spend("paint", "paint", 300, 60, nil) }
func roundDoor(s *S, t *Thing)    { s.Do("think") }

type song struct {
	ID   string
	Name Tx
	Free bool
}

var songList = []*song{{"home", T("Home", "家"), true}}

func gameName(id string) string     { return id }
func (w *World) playGame(id string) {}

func drawPainting(v *View, t *Thing) {}

type empty struct{}

func (e *empty) Over() {}

// Run waits for a key.
func (e *empty) Run(g *Game, on bool) {
	g.Panel(200, 150, 240, 60)
	if on && (g.In.Press(KB) || g.In.Press(KA) || g.In.Press(KMenu)) {
		g.Pop()
	}
}

func newComputer(g *Game, page string) Screen { return &empty{} }
func newCrate(g *Game) Screen                 { return &empty{} }
func newShop(g *Game, id string) Screen       { return &empty{} }
func newNotice(g *Game) Screen                { return &empty{} }
func newCraft(g *Game) Screen                 { return &empty{} }
func newKitchen(g *Game, t *Thing) Screen     { return &empty{} }

type picker struct {
	empty
	title string
	ok    func(i *Item) bool
	got   string
}

type title struct{}

func newTitle(g *Game) Screen { return &title{} }

func (t *title) Run(g *Game, on bool) {}

// titled tells whether the title is shown.
func (g *Game) titled() bool { _, ok := g.stack[0].(*title); return ok }
