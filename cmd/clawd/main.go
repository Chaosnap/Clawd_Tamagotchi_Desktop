// Command clawd is the game in its window: it hands keys, mouse, gamepad and the clock to the game, shows the picture that comes back,
// plays the sound and keeps the files. Everything else is in internal/game.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"runtime/debug"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/assets"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
)

const (
	picW, picH = 640, 360
	title      = "Clawd Tamagotchi"
)

type window struct {
	g     *game.Game
	files *folder
	snd   *speaker
	keys  keys
	drag  drag

	small, big, lines, haze *ebiten.Image
	n                       int // how many times large big is
	bytes                   []byte
	sw, sh                  float64 // the window in pixels of the screen
	dpi                     float64
	x, y, k                 float64 // where the picture lies in it and how large

	set   game.Settings // what the window looks like at present
	fresh bool          // the first tick is still to come
	grace int           // ticks in which the system may still be changing to full screen
	drawn int           // the tick whose picture is on the graphics card

	shot  string // for tests: write a picture of the window to this file after so many ticks, and stop
	ticks int
	done  bool
}

func main() {
	f := flag.NewFlagSet("clawd", flag.ContinueOnError) // some systems start programs with words of their own
	f.SetOutput(io.Discard)
	shot := f.String("shot", "", "write a picture of the window to this file and stop")
	ticks := f.Int("ticks", 240, "with -shot: after so many ticks")
	dir := f.String("dir", "", "folder for worlds and settings")
	_ = f.Parse(os.Args[1:])

	files := openFolder(*dir)
	snd := newSpeaker(*shot != "")
	w := &window{files: files, snd: snd, fresh: true, shot: *shot, ticks: *ticks, bytes: make([]byte, picW*picH*4)}
	w.g = game.New(files, snd, now())

	ebiten.SetWindowTitle(title)
	ebiten.SetWindowIcon(icons("icon16", "icon32", "icon48", "icon128"))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(320, 180, -1, -1)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetTPS(60)
	w.dress()
	err := ebiten.RunGameWithOptions(w, &ebiten.RunGameOptions{X11ClassName: "clawd-tamagotchi", X11InstanceName: "clawd-tamagotchi"})
	files.busy.Wait()
	if err != nil && !errors.Is(err, ebiten.Termination) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func icons(names ...string) (l []image.Image) {
	for _, n := range names {
		if f, err := assets.FS.Open("icon/" + n + ".png"); err == nil {
			if m, err := png.Decode(f); err == nil {
				l = append(l, m)
			}
			_ = f.Close()
		}
	}
	return
}

// Update lets a sixtieth of a second go by.
func (w *window) Update() (err error) {
	defer func() {
		if r := recover(); r != nil { // what went wrong is written down beside the worlds
			w.files.crash(fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			err = fmt.Errorf("%v", r)
		}
	}()
	if w.done {
		return ebiten.Termination
	}
	w.shortcuts()
	w.g.Rest = 0
	switch {
	case w.shot != "":
	case ebiten.IsWindowMinimized():
		w.g.Rest = 60
	case !ebiten.IsFocused():
		w.g.Rest = 3
	}
	w.snd.Hush(w.g.Set.Hush && !ebiten.IsFocused() && w.shot == "")
	w.g.Tick(w.input())
	if ebiten.IsWindowBeingClosed() {
		w.g.Leave()
	}
	w.dress()
	for _, p := range w.g.Shots {
		w.files.photo(p.Name, p.Pic.P, p.Pic.W)
	}
	w.g.Shots = w.g.Shots[:0]
	if w.g.Quit {
		return ebiten.Termination
	}
	return nil
}

// Draw shows the picture. Its pixels stay squares: they are first drawn in whole steps, and only what is left over is scaled softly.
func (w *window) Draw(screen *ebiten.Image) {
	if w.small == nil {
		w.small = ebiten.NewImage(picW, picH)
		w.haze = ebiten.NewImage(picW/16, picH/16+1)
		w.drawn = -1
	}
	if w.drawn != w.g.T {
		w.drawn = w.g.T
		for i, v := range w.g.C.P {
			binary.LittleEndian.PutUint32(w.bytes[i*4:], v|0xFF000000)
		}
		w.small.WritePixels(w.bytes)
	}
	screen.Fill(color.RGBA{16, 12, 24, 255})
	if w.x > 1 || w.y > 1 { // the edges of a screen that is not 16:9 get the colours of the picture, dark and out of focus
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Scale(1.0/16, 1.0/16)
		w.haze.DrawImage(w.small, o)
		o = &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Scale(w.sw/(picW/16), w.sh/float64(picH/16))
		o.ColorScale.Scale(0.3, 0.28, 0.34, 1)
		screen.DrawImage(w.haze, o)
	}
	n := max(1, int(math.Ceil(w.k-0.01)))
	src := w.small
	if n > 1 || w.set.Scan {
		if n != w.n || w.big == nil {
			if w.big != nil {
				w.big.Deallocate()
				w.lines.Deallocate()
			}
			w.big, w.n = ebiten.NewImage(picW*n, picH*n), n
			w.lines = ebiten.NewImage(1, picH*n)
			b := make([]byte, picH*n*4)
			for y := range picH * n {
				if y%n >= n-max(1, n/3) {
					b[y*4+3] = 58
				}
			}
			w.lines.WritePixels(b)
		}
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Scale(float64(n), float64(n))
		w.big.DrawImage(w.small, o)
		if w.set.Scan {
			o := &ebiten.DrawImageOptions{}
			o.GeoM.Scale(float64(picW*n), 1)
			w.big.DrawImage(w.lines, o)
		}
		src = w.big
	}
	o := &ebiten.DrawImageOptions{}
	if s := w.k / float64(n); s != 1 {
		o.Filter = ebiten.FilterLinear
		o.GeoM.Scale(s, s)
	}
	o.GeoM.Translate(w.x, w.y)
	screen.DrawImage(src, o)
	if w.shot != "" && w.g.T >= w.ticks && !w.done {
		w.picture(screen)
		w.done = true
	}
}

// picture writes down what the window shows.
func (w *window) picture(screen *ebiten.Image) {
	b := screen.Bounds()
	m := image.NewRGBA(b)
	screen.ReadPixels(m.Pix)
	f, err := os.Create(w.shot)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	fmt.Printf("window %dx%d, picture %.2f times as large at %.0f,%.0f, %.1f ticks and %.1f pictures a second\n", b.Dx(), b.Dy(), w.k, w.x, w.y, ebiten.ActualTPS(), ebiten.ActualFPS())
	if w.snd.ear != nil {
		fmt.Println(w.snd.ear)
	}
}

// Layout is not used, LayoutF is.
func (w *window) Layout(ow, oh int) (int, int) { return ow, oh }

// LayoutF makes one pixel of the game's surface one pixel of the screen and puts the picture into the middle.
func (w *window) LayoutF(ow, oh float64) (float64, float64) {
	_, _, w.dpi = monitor()
	w.sw, w.sh = math.Ceil(ow*w.dpi), math.Ceil(oh*w.dpi)
	w.k = min(w.sw/picW, w.sh/picH)
	if r := math.Round(w.k); r >= 1 && math.Abs(w.k-r) < 0.02 {
		w.k = r
	}
	w.x, w.y = math.Round((w.sw-picW*w.k)/2), math.Round((w.sh-picH*w.k)/2)
	return w.sw, w.sh
}

// monitor gives the size of the screen in points and the number of pixels in one.
func monitor() (w, h int, dpi float64) {
	m := ebiten.Monitor()
	if m == nil {
		return 1920, 1080, 1
	}
	w, h = m.Size()
	return w, h, max(1, m.DeviceScaleFactor())
}

// dress gives the window the size and the shape that the settings ask for.
func (w *window) dress() {
	s := w.g.Set
	if w.grace > 0 {
		w.grace--
	}
	if !w.fresh && w.grace == 0 && !s.Mini && s.Full == w.set.Full && s.Mini == w.set.Mini && ebiten.IsFullscreen() != s.Full { // the green button of a Mac was used
		s.Full = ebiten.IsFullscreen()
		w.g.Set.Full = s.Full
		w.g.SaveSettings()
	}
	if w.fresh || s.Size != w.set.Size || s.Mini != w.set.Mini {
		mw, mh, dpi := monitor()
		most := max(1, int(min(float64(mw)*0.96*dpi/picW, float64(mh)*0.88*dpi/picH)))
		n := most
		if s.Size > 0 {
			n = clamp(int(math.Round(float64(s.Size)*dpi)), 1, most)
		}
		if s.Mini {
			n = max(1, int(dpi+0.5)/2)
		}
		ww, wh := int(math.Round(float64(picW*n)/dpi)), int(math.Round(float64(picH*n)/dpi))
		ebiten.SetWindowDecorated(!s.Mini)
		ebiten.SetWindowFloating(s.Mini)
		ebiten.SetWindowSize(ww, wh)
		if s.Mini {
			ebiten.SetWindowPosition(mw-ww-24, mh-wh-64)
		} else {
			ebiten.SetWindowPosition(max(0, (mw-ww)/2), max(24, (mh-wh)/2-12))
		}
	}
	if full := s.Full && !s.Mini; w.fresh && full || !w.fresh && full != (w.set.Full && !w.set.Mini) {
		ebiten.SetFullscreen(full)
		w.grace = 150
	}
	w.set, w.fresh = s, false
}

func clamp(n, a, b int) int { return max(a, min(b, n)) }
