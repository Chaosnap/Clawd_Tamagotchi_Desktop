package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Game is the whole program without its window.
type Game struct {
	C  *px.Canvas // the picture, 640 x 360
	In *Input
	T  int // ticks since the start
}

// Sound plays an effect.
func (g *Game) Sound(string) {}

func picOf(id string) (*px.Pic, *px.Map) { return nil, nil }
