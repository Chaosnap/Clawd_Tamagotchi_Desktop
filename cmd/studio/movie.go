package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/snd"
)

// movie plays the show of the folder demo from the title to the title and hands over all of it, for tools/movie.sh: every picture goes to the
// standard output (640 x 360, four bytes for each pixel: red, green, blue, nothing), the sound into the folder (sound.f32: 48000 times a second
// two floating point numbers), together with the words and the chapters with their times, and a picture now and then with which the finished
// video can be compared.
func movie(dir string, abroad bool) {
	const every = 1501 // ticks from one picture to compare to the next
	e := snd.New()
	f, err := os.Create(filepath.Join(dir, "sound.f32"))
	if err != nil {
		panic(err)
	}
	full, empty, done := make(chan []byte, 8), make(chan []byte, 8), make(chan error)
	go func() { // the pictures are taken away while the next one is painted
		var bad error
		for b := range full {
			if bad == nil {
				_, bad = os.Stdout.Write(b)
			}
			empty <- b
		}
		done <- bad
	}()
	for range cap(empty) {
		empty <- make([]byte, game.W*game.H*4)
	}
	var (
		n, begin int
		chapters []string
		last     string
		wave     = make([]float32, 1600)
		raw      = make([]byte, len(wave)*4)
	)
	log, miss := game.Movie(e, abroad, func(g *game.Game, chapter string, left int) {
		if chapter != last {
			if begin == 0 {
				begin = n
			}
			if chapter != "" {
				chapters = append(chapters, fmt.Sprintf("%02d:%02d  %s", n/3600, n/60%60, chapter))
			}
			last = chapter
		}
		b := <-empty
		for i, c := range g.C.P {
			if left < 256 {
				c = c&255*uint32(left)>>8 | c>>8&255*uint32(left)>>8<<8 | c>>16&255*uint32(left)>>8<<16
			}
			binary.LittleEndian.PutUint32(b[i*4:], c)
		}
		full <- b
		e.Fill(wave)
		for i, v := range wave {
			binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v*float32(left)/256))
		}
		if _, err := f.Write(raw); err != nil {
			panic(err)
		}
		if n%every == every/2 && left == 256 {
			save(dir, fmt.Sprintf("still_%06d", n), g.C, 1)
		}
		n++
	})
	close(full)
	if err := <-done; err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}
	for name, l := range map[string][]string{"words.txt": log, "chapters.txt": chapters} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(l, "\n")+"\n"), 0o644); err != nil {
			panic(err)
		}
	}
	fmt.Fprintf(os.Stderr, "ticks %d\nbegin %d\n", n, begin)
	for _, m := range miss { // tools/movie.sh speaks of it, but there is a video all the same
		fmt.Fprintln(os.Stderr, "MISSED", m)
	}
}
