package desk

import (
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
)

// tour is the check of a package (tools/package.sh): in a real window, with a real folder and a real loudspeaker it does what somebody
// does who opens the program for the first time. The second time it finds the world of the first and goes on with it. The show it only
// begins, and watches for a while. Whatever is not as it should be is written in a line that begins with PROBLEM.
type tour struct {
	to    string // pictures are called to-name.png
	stops []stop
	at    int    // ticks at the present stop
	want  string // the next picture that is drawn is kept under this name
	kept  bool   // it has been
	found bool   // there is a world
	x, y  int    // where the mouse is
	over  bool   // the mouse is in use
	down  bool   // its button is
	from  [2]int // where a walk began
	full  image.Point
	begun time.Time
}

// stop: some ticks go by, a picture is kept, then something is done in every tick until it says that it is over.
type stop struct {
	wait int
	name string
	do   func(w *window, in *game.Input) bool
}

func newTour(to string, w *window) *tour {
	t := &tour{to: to, begun: time.Now()}
	press := func(k game.Btn) func(*window, *game.Input) bool {
		return func(_ *window, in *game.Input) bool {
			in.Held, in.Hit = 1<<k, 1<<k
			return true
		}
	}
	if w.Show {
		look := func(*window, *game.Input) bool { return true }
		t.stops = []stop{{170, "title", press(game.KA)}, {420, "begins", look}, {900, "goes-on", look}, {900, "later", t.leave}}
		return t
	}
	if w.files.Read("settings.json") != nil { // the second time, with keys only
		t.stops = []stop{
			{170, "again-title", press(game.KA)}, // the first line of the menu: go on
			{300, "again-world", t.leave},
		}
		return t
	}
	t.stops = []stop{
		{60, "", t.point(254, 213)}, {20, "language", t.click}, // in Chinese
		{220, "", t.point(game.TourNew[0], game.TourNew[1])}, {20, "title", t.click}, // a new world
		{40, "", t.point(468, 321)}, {20, "form", t.click}, // stamped
		{240, "sea", press(game.KA)}, // any key: he arrives
		{200, "", set(func(s *game.Settings) { s.Full = true })},
		{220, "full", set(func(s *game.Settings) { s.Full = false })},
		{220, "back", set(func(s *game.Settings) { s.Mini = true })},
		{160, "mini", set(func(s *game.Settings) { s.Mini = false })},
		{160, "window", t.greet},
		{20, "", t.walk(game.KDown, 60)},
		{30, "world", func(w *window, _ *game.Input) bool { w.g.Snap(); return true }},
		{30, "", t.leave},
	}
	return t
}

func (t *tour) point(x, y int) func(*window, *game.Input) bool {
	return func(_ *window, in *game.Input) bool {
		t.x, t.y, t.over = x, y, true
		in.MX, in.MY, in.MIn, in.MMoved = x, y, true, true
		return true
	}
}

func (t *tour) click(_ *window, in *game.Input) bool {
	in.MHit, in.MHeld, t.down = 1, 1, true
	return true
}

func set(do func(*game.Settings)) func(*window, *game.Input) bool {
	return func(w *window, _ *game.Input) bool {
		do(&w.g.Set)
		w.g.SaveSettings()
		return true
	}
}

// greet listens to what he has to say until he can be steered.
func (t *tour) greet(w *window, in *game.Input) bool {
	t.over = false
	if _, _, _, free := w.g.Where(); free {
		return true
	}
	if t.at%40 == 39 {
		in.Held, in.Hit = 1<<game.KA, 1<<game.KA
	}
	if t.at > 2400 {
		problem("he cannot be steered")
		return true
	}
	return false
}

func (t *tour) walk(k game.Btn, n int) func(*window, *game.Input) bool {
	return func(w *window, in *game.Input) bool {
		_, x, y, _ := w.g.Where()
		if in.Held = 1 << k; t.at == 0 {
			in.Hit, t.from = 1<<k, [2]int{x, y}
		}
		if t.at < n {
			return false
		}
		if dx, dy := x-t.from[0], y-t.from[1]; dx*dx+dy*dy < 100 {
			problem("he does not walk")
		}
		return true
	}
}

func (t *tour) leave(w *window, _ *game.Input) bool {
	w.g.Leave()
	return true
}

func problem(s string, args ...any) { fmt.Printf("PROBLEM "+s+"\n", args...) }

// step makes the input of this tick.
func (t *tour) step(w *window, in *game.Input) {
	*in = game.Input{Now: in.Now, MX: t.x, MY: t.y, MIn: t.over}
	if !t.found && w.g.W != nil {
		t.found = true
		t.state(w, "found")
	}
	if len(t.stops) == 0 {
		return
	}
	if t.down {
		t.down, in.MLet = false, 1
	}
	switch s := &t.stops[0]; {
	case time.Since(t.begun) > 100*time.Second:
		w.g.Quit = true
	case s.wait > 0:
		s.wait--
	case s.name != "" && !t.kept:
		t.want = s.name
	case s.do(w, in):
		t.stops, t.at, t.kept = t.stops[1:], 0, false
	default:
		t.at++
	}
}

// drawn keeps the picture that has just been drawn, and looks whether the window is what it should be.
func (t *tour) drawn(w *window, screen *ebiten.Image) {
	name, b := t.want, screen.Bounds()
	if name == "" {
		return
	}
	t.want, t.kept = "", true
	m := image.NewRGBA(b)
	screen.ReadPixels(m.Pix)
	if err := writePicture(t.to+"-"+name+".png", m); err != nil {
		problem("no picture: %v", err)
	}
	fmt.Printf("%-12s %dx%d, picture %.2f times as large at %.0f,%.0f, %.0f ticks and %.0f pictures a second\n", name, b.Dx(), b.Dy(), w.k, w.x, w.y, ebiten.ActualTPS(), ebiten.ActualFPS())
	switch name {
	case "full":
		mw, mh, dpi := monitor()
		all := image.Pt(int(float64(mw)*dpi+0.5), int(float64(mh)*dpi+0.5))
		if t.full = b.Size(); !ebiten.IsFullscreen() || t.full != all {
			problem("not over the whole screen of %v", all)
		}
	case "back", "window":
		if ebiten.IsFullscreen() || b.Size() == t.full || !ebiten.IsWindowDecorated() || ebiten.IsWindowFloating() {
			problem("the window has not come back")
		}
	case "mini":
		if ww, wh := ebiten.WindowSize(); ebiten.IsWindowDecorated() || !ebiten.IsWindowFloating() || ww > picW {
			problem("the small window is %dx%d", ww, wh)
		}
	}
}

func writePicture(name string, m image.Image) error {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	if err = png.Encode(f, m); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// state: what was left the first time must be found the second time.
func (t *tour) state(w *window, word string) {
	at, x, y, _ := w.g.Where()
	fmt.Printf("%-12s %s, %d coins, level %d, %s %d,%d\n", word, w.g.W.Name, w.g.W.Coins, w.g.W.Level, at, x, y)
}

// end says what was heard, where he is, and what lies in the folder.
func (t *tour) end(w *window) {
	if n := len(t.stops); n > 0 {
		problem("it stopped early: %d things were not done, the next is at %q", n, t.stops[0].name)
	}
	if w.g.W != nil {
		t.state(w, "left")
	} else if !w.Show { // the show has thrown its own away
		problem("there is no world")
	}
	fmt.Printf("%v, in %.1f s\n", w.snd.ear, time.Since(t.begun).Seconds())
	fmt.Printf("%-12s %s\n", "folder", w.files.dir)
	worlds, photos := 0, 0
	_ = filepath.WalkDir(w.files.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		r, _ := filepath.Rel(w.files.dir, p)
		if i, err := d.Info(); err == nil {
			fmt.Printf("%-12s %s, %d bytes\n", "", filepath.ToSlash(r), i.Size())
		}
		switch r = filepath.ToSlash(r); {
		case r == "crash.txt":
			problem("%s", w.files.Read(r))
		case r == "world1.json":
			worlds++
		case filepath.Dir(r) == "photos":
			photos++
		}
		return nil
	})
	if !w.Show && (worlds != 1 || photos != 1) {
		problem("%d worlds and %d photographs in the folder", worlds, photos)
	}
}
