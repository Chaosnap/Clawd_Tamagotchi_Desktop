package desk

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// folder keeps worlds, settings and photographs in the folder of the user.
type folder struct {
	dir  string
	busy sync.WaitGroup // photographs that are still being written
}

// openFolder: dir is asked for by whoever started the program, otherwise the folder of the user has one with this name.
func openFolder(dir, name string) *folder {
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			base = "."
		}
		dir = filepath.Join(base, name)
	}
	return &folder{dir: dir}
}

func (f *folder) path(name string) string { return filepath.Join(f.dir, filepath.FromSlash(name)) }

// Read gives a file, or nil.
func (f *folder) Read(name string) []byte {
	b, err := os.ReadFile(f.path(name))
	if err != nil {
		return nil
	}
	return b
}

// Write puts the new file beside the old one and exchanges them, so that a world is never half written.
func (f *folder) Write(name string, b []byte) error {
	p := f.path(name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	t, err := os.CreateTemp(filepath.Dir(p), ".new-*")
	if err != nil {
		return err
	}
	_, err = t.Write(b)
	if e := t.Sync(); err == nil {
		err = e
	}
	if e := t.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(t.Name(), p)
	}
	if err != nil {
		_ = os.Remove(t.Name())
	}
	return err
}

// Remove deletes a file.
func (f *folder) Remove(name string) { _ = os.Remove(f.path(name)) }

// photo writes a photograph, twice as large as the game sees it, without making the game wait.
func (f *folder) photo(name string, p []uint32, w int) {
	f.busy.Add(1)
	go func() {
		defer f.busy.Done()
		n := 3 // pixels of the file for each pixel of the picture
		if w >= picW {
			n = 2
		}
		h := len(p) / w
		m := image.NewRGBA(image.Rect(0, 0, w*n, h*n))
		for y := range h * n {
			for x := range w * n {
				v, i := p[y/n*w+x/n], m.PixOffset(x, y)
				m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = uint8(v), uint8(v>>8), uint8(v>>16), 255
			}
		}
		d := f.path("photos")
		if os.MkdirAll(d, 0o755) != nil {
			return
		}
		o, err := os.Create(filepath.Join(d, name+".png"))
		if err != nil {
			return
		}
		defer o.Close()
		_ = png.Encode(o, m)
	}()
}

// crash writes down what went wrong.
func (f *folder) crash(s string) {
	_ = f.Write("crash.txt", []byte(time.Now().Format(time.RFC3339)+"\n"+s+"\n"))
}
