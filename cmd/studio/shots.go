package main

import (
	"fmt"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// albums are the pictures in parts that can be taken side by side.
var albums = map[string]func() []game.Postcard{
	"places": game.Postcards, "menus": game.MenuCards, "work": game.WorkCards, "shops": game.ShopCards, "moves": game.MoveCards, "lens": game.LensCards, "alone": game.AloneCards, "water": game.WaterCards, "doors": game.DoorCards, "folk": game.FolkCards, "story": game.StoryCards, "chance": game.ChanceCards, "feasts": game.FeastCards, "games": game.GameCards, "farm": game.FarmCards, "title": game.TitleCards, "light": game.LightCards, "uses": game.UseCards, "ideas": game.IdeaCards,
	"land": func() []game.Postcard { return []game.Postcard{{Name: "land", Pic: game.LandPicture(4)}} },
}

// shots takes the pictures of one album, or of all of them.
func shots(dir, album string) {
	for name, f := range albums {
		if album != "" && album != name {
			continue
		}
		for _, s := range f() {
			save(dir, s.Name, s.Pic, 1)
		}
	}
	fmt.Println("ok", px.Pal[1] != 0)
}
