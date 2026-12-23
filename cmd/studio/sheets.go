package main

import (
	"fmt"
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// sheets draws all looks, all expressions and all actions of Clawd.
func sheets(dir string) {
	d := game.NewDoll()
	put := func(c *px.Canvas, p *game.Pose, o *game.Outfit, x, y, t int) {
		pic := d.Draw(p, o, t)
		c.Halo(pic, x, y, px.Pal[px.Ink[1]], 150, false)
		c.Draw(pic, x, y, px.Opt{})
	}
	const cols, cw, ch = 11, 92, 88
	for page := 0; page*88 < len(game.Looks); page++ {
		l := game.Looks[page*88 : min(len(game.Looks), page*88+88)]
		c := px.NewCanvas(cols*cw, (len(l)+cols-1)/cols*ch)
		c.Fill(px.Pal[px.Sand[4]])
		for i, k := range l {
			x, y := i%cols*cw, i/cols*ch
			put(c, &game.Pose{}, &k.Outfit, x+cw/2, y+ch-20, 10)
			px.Text10.Center(c, x, y+ch-14, cw, k.Name.String(), px.Ink[1])
		}
		save(dir, fmt.Sprintf("looks%d", page+1), c, 2)
	}
	names := make([]string, 0, len(game.Clips))
	for n := range game.Clips {
		names = append(names, n)
	}
	sort.Strings(names)
	const aw, ah, ac = 84, 84, 12
	for page := 0; page*36 < len(names); page++ {
		l := names[page*36 : min(len(names), page*36+36)]
		c := px.NewCanvas(ac*aw, (len(l)+2)/3*ah)
		c.Fill(px.Pal[px.Sand[4]])
		for i, n := range l {
			clip := game.Clips[n]
			x, y := i%3*aw*4, i/3*ah
			px.Text10.Text(c, x+4, y+2, n, px.Ink[1], -1)
			for k := range 4 {
				p := clip.At(clip.Len*(2*k+1)/8, &game.Pose{})
				put(c, &p, &game.Outfit{}, x+k*aw+aw/2, y+ah-8, clip.Len*(2*k+1)/8)
			}
			c.Rect(x, y, 1, ah, px.Sand[2])
			c.Rect(x, y, aw*4, 1, px.Sand[2])
		}
		save(dir, fmt.Sprintf("actions%d", page+1), c, 2)
	}
	eyes := px.Names("e_")
	mouths, signs := px.Names("m_"), px.Names("x_")
	c := px.NewCanvas(12*62, (len(eyes)+len(mouths)+len(signs)+11)/12*64)
	c.Fill(px.Pal[px.Sand[4]])
	n := 0
	for _, l := range [][]string{eyes, mouths, signs} {
		for _, e := range l {
			p := game.Pose{}
			switch e[0] {
			case 'e':
				p.Eyes = e[2:]
			case 'm':
				p.Mouth = e[2:]
			case 'x':
				p.Sign = e[2:]
			}
			x, y := n%12*62, n/12*64
			put(c, &p, &game.Outfit{}, x+31, y+50, 0)
			px.Text10.Center(c, x, y+51, 62, e, px.Ink[1])
			n++
		}
	}
	save(dir, "expressions", c, 2)
	c = px.NewCanvas(9*62, 3*64)
	c.Fill(px.Pal[px.Sand[4]])
	for i, s := range game.Skins() {
		x, y := i%9*62, i/9*64
		put(c, &game.Pose{}, &game.Outfit{Skin: s.ID}, x+31, y+50, 0)
		px.Text10.Center(c, x, y+51, 62, s.Name.String(), px.Ink[1])
	}
	save(dir, "skins", c, 2)
	fmt.Println(len(game.Looks), "looks,", len(names), "actions,", len(eyes), "eyes,", len(mouths), "mouths,", len(signs), "signs")
}
