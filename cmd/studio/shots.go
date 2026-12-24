package main

import (
	"fmt"
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func shots(dir string) {
	m := game.LandPicture(4)
	save(dir, "land", m, 1)
	for _, s := range slices.Concat(game.Postcards(), game.MenuCards(), game.WorkCards(), game.ShopCards(), game.MoveCards()) {
		save(dir, s.Name, s.Pic, 1)
	}
	fmt.Println("ok", px.Pal[1] != 0)
}
