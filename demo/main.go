// Command demo is the game for whoever wants to film it. It opens like the game itself; "continue" on the title begins a show in which the
// game plays itself, chapter after chapter, with words below. What is shown is in internal/game/show*.go, how to use it in README.md.
//
// Its worlds are only there while they are shown: what lies in the folder of the game is neither read nor written.
package main

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/desk"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
)

func main() {
	desk.Run(desk.Program{Name: "clawd-tamagotchi-demo", Title: "Clawd Tamagotchi", Folder: "ClawdTamagotchi Demo", Open: game.OpenShow, Show: true})
}
