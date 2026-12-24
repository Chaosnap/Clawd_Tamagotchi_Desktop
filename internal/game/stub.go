package game

// For the time being: what the rest of the program needs to be built.

func (w *World) folkDawn() {}

func (w *World) decorate()         {}
func (w *World) dawnFeast()        {}
func (w *World) feastHint() string { return pick("Join in", "参加活动") }
func (w *World) joinFeast(s *S)    {}

func (w *World) music()                        {}
func (w *World) chat(s *S, f *Folk)            { s.Do("wave") }
func (w *World) rocket(x, y int, shape string) {}
func (w *World) skyLantern(x, y int)           {}

func nightStall(s *S, t *Thing)   { s.Do("shrug") }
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

func (w *World) intro() {}
