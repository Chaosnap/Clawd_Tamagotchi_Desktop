// Command clawd is the game. Its window is in desk, everything that happens in it is in internal/game.
package main

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/desk"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
)

func main() {
	desk.Run(desk.Program{Name: "clawd-tamagotchi", Title: "Clawd Tamagotchi", Folder: "ClawdTamagotchi", Open: game.New})
}
