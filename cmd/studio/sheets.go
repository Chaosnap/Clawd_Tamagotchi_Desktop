package main

import (
	"fmt"
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// sheets draws all looks, all expressions and all actions of Clawd. Pictures are enlarged, the texts are not.
func sheets(dir string) {
	d := game.NewDoll()
	put := func(c *px.Canvas, p *game.Pose, o *game.Outfit, x, y, t, n int) {
		pic := d.Draw(p, o, t)
		c.Draw(pic, x+p.X*n, y+p.Y*n, px.Opt{W: pic.W * n, H: pic.H * n})
	}
	paper := px.Pal[px.Sand[4]]

	const cols, cw, ch, rows = 10, 44 * 3, 46 * 3, 10
	for page := 0; page*cols*rows < len(game.Looks); page++ {
		l := game.Looks[page*cols*rows : min(len(game.Looks), (page+1)*cols*rows)]
		c := px.NewCanvas(cols*cw, (len(l)+cols-1)/cols*ch)
		c.Fill(paper)
		for i, k := range l {
			x, y := i%cols*cw, i/cols*ch
			put(c, &game.Pose{}, &k.Outfit, x+cw/2, y+ch-20, 10, 3)
			px.Text12.Center(c, x, y+ch-16, cw, k.Name.String(), px.Ink[1])
		}
		save(dir, fmt.Sprintf("looks%d", page+1), c, 1)
	}

	// some of them from all sides
	views := []string{"plain", "detective", "post", "hoodie", "chef", "wizard", "frog", "cat", "knight", "toast", "santa", "hero", "duckring", "pajama", "sheetghost", "student"}
	c := px.NewCanvas(8*cw, len(views)*ch/2)
	c.Fill(paper)
	for i, n := range views {
		x, y := i%2*4*cw, i/2*ch
		o := game.LookOf(n)
		walk := game.Clips["walk"]
		for k, side := range []int{0, 3, -3, 0} {
			p := walk.At(k*6+3, nil)
			p.Side = side
			p.Back = k == 3
			put(c, &p, &o.Outfit, x+k*cw+cw/2, y+ch-14, 10, 3)
		}
	}
	save(dir, "views", c, 1)

	names := make([]string, 0, len(game.Clips))
	for n := range game.Clips {
		names = append(names, n)
	}
	sort.Strings(names)
	const aw, ah, page = 38 * 3, 44 * 3, 36
	for k := 0; k*page < len(names); k++ {
		l := names[k*page : min(len(names), (k+1)*page)]
		c := px.NewCanvas(12*aw, (len(l)+2)/3*ah)
		c.Fill(paper)
		for i, n := range l {
			clip := game.Clips[n]
			x, y := i%3*aw*4, i/3*ah
			c.Rect(x, y, 1, ah, px.Sand[2])
			c.Rect(x, y, aw*4, 1, px.Sand[2])
			px.Text12.Text(c, x+4, y+2, n, px.Ink[1], -1)
			for q := range 4 {
				t := clip.Len * (2*q + 1) / 8
				p := clip.At(t, &game.Pose{})
				put(c, &p, &game.Outfit{}, x+q*aw+aw/2, y+ah-12, t, 3)
			}
		}
		save(dir, fmt.Sprintf("actions%d", k+1), c, 1)
	}

	eyes, mouths, signs := px.Names("e_"), px.Names("m_"), px.Names("x_")
	all := append(append(append([]string{}, eyes...), mouths...), signs...)
	c = px.NewCanvas(12*30*4, (len(all)+11)/12*34*4)
	c.Fill(paper)
	for i, e := range all {
		p := game.Pose{}
		switch e[0] {
		case 'e':
			p.Eyes = e[2:]
		case 'm':
			p.Mouth = e[2:]
		case 'x':
			p.Sign = e[2:]
		}
		x, y := i%12*30*4, i/12*34*4
		put(c, &p, &game.Outfit{}, x+15*4, y+29*4, 0, 4)
		px.Text12.Center(c, x, y+29*4+3, 30*4, e, px.Ink[1])
	}
	save(dir, "expressions", c, 1)

	c = px.NewCanvas(9*30*4, 3*26*4)
	c.Fill(paper)
	for i, s := range game.Skins() {
		x, y := i%9*30*4, i/9*26*4
		put(c, &game.Pose{}, &game.Outfit{Skin: s.ID}, x+15*4, y+20*4, 0, 4)
		px.Text12.Center(c, x, y+20*4+4, 30*4, s.Name.String(), px.Ink[1])
	}
	save(dir, "skins", c, 1)
	fmt.Println(len(game.Looks), "looks,", len(names), "actions,", len(eyes), "eyes,", len(mouths), "mouths,", len(signs), "signs")
}
