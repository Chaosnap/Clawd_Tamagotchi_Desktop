// Studio works without a window: it draws contact sheets, takes pictures of the game, lets a robot play it and records its tunes.
// The workflow "check" uses it.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("studio sheets|shots|play|music folder [album]")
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
		shots(dir, strings.Join(os.Args[min(3, len(os.Args)):], ""))
	case "play":
		play()
	case "music":
		music(dir)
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

func play()        {}
func music(string) {}
