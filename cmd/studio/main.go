// Studio works without a window: it draws contact sheets, takes pictures of the game, lets a robot play it and records its tunes.
// The workflow "check" uses it.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("studio sheets|shots|films|play|saves|show|movie folder [album or film [english]]")
		os.Exit(2)
	}
	dir := "."
	if len(os.Args) > 2 {
		dir = os.Args[2]
	}
	switch os.Args[1] {
	case "sheets":
		sheets(dir)
	case "shots":
		if len(os.Args) > 4 { // "english" after the name of an album
			game.Abroad, os.Args = true, os.Args[:4]
		}
		shots(dir, strings.Join(os.Args[min(3, len(os.Args)):], ""))
	case "films":
		films(dir, os.Args[min(3, len(os.Args)):])
	case "show":
		l := os.Args[min(3, len(os.Args)):]
		if abroad := slices.Contains(l, "english"); slices.Contains(l, "1") {
			reel(dir, abroad, 1)
		} else if slices.Contains(l, "2") {
			reel(dir, abroad, 2)
		} else {
			halves(dir, abroad)
		}
	case "movie":
		movie(dir, slices.Contains(os.Args, "english"))
	case "play":
		play()
	case "saves": // two worlds as this version writes them, see game.Samples
		for name, b := range game.Samples() {
			if err := os.WriteFile(filepath.Join(dir, name+".json"), b, 0o644); err != nil {
				panic(err)
			}
		}
	}
}

func save(dir, name string, c *px.Canvas, n int) {
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := c.PNG(f, n); err != nil {
		panic(err)
	}
}

// play lets him live by himself and writes down what he does.
func play() {
	for _, q := range []struct {
		name string
		s    game.Season
		min  int
		w    game.Weather
	}{{"spring, sunny, his own time", 0, 360, game.Sunny}, {"autumn, rain", 2, 360, game.Rain}, {"winter, snow, from the evening on", 3, 1200, game.Snow}} {
		fmt.Println("==", q.name)
		game.Watch(os.Stdout, q.s, q.min, q.w, 24*60)
	}
}
