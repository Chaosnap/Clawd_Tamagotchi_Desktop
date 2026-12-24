package game

// For the time being: what the rest of the program needs to be built.

func (w *World) music() {}

type song struct {
	ID   string
	Name Tx
	Free bool
}

var songList = []*song{{"home", T("Home", "家"), true}}
