package main

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// films writes the moving pictures of the read-me, those that are named or all of them.
func films(dir string, only []string) {
	l := game.Films(only...)
	if len(only) == 0 || slices.Contains(only, "dress") {
		l = append(l, dressFilm())
	}
	for _, f := range l {
		if f.Name == "title" { // TRIAL
			for _, q := range [][2]int{{0, 2}, {2, 3}, {2, 2}, {4, 2}} {
				TRIALn, TRIALd = q[0], q[1]
				n, _ := film(filepath.Join(dir, fmt.Sprintf("trial_%d_%d.gif", q[0], q[1])), f)
				fmt.Printf("trial closely %d within %d: %d KB\n", q[0], q[1], n/1024)
			}
		}
		n, err := film(filepath.Join(dir, f.Name+".gif"), f)
		if err != nil {
			panic(err)
		}
		save(dir, f.Name+"_all", contact(f), 1)
		fmt.Printf("%-8s %3d pictures %5.1f s %6d KB\n", f.Name, len(f.Pics), float64(len(f.Pics)*f.Wait)/100, n/1024)
	}
}

// contact puts sixteen moments of a film side by side.
func contact(f game.Film) *px.Canvas {
	w, h := f.Pics[0].W/2, f.Pics[0].H/2
	o := px.NewCanvas(4*w, 4*h)
	for i := range 16 {
		p := f.Pics[i*(len(f.Pics)-1)/15]
		for y := range h - 2 {
			for x := range w - 2 {
				o.P[(i/4*h+y)*o.W+i%4*w+x] = p.P[y*2*p.W+x*2]
			}
		}
	}
	return o
}

// film writes a GIF. Every picture has its own 255 colours; what has not changed so that one could see it is left as it was, but where much has
// changed it looks more closely for a moment, so that nothing leaves a trace. In the last pictures the colours of the first one come back,
// which had to do with 255 for everything: nothing jumps when it begins again.
var TRIALn, TRIALd = 2, 2

func film(name string, f game.Film) (int64, error) {
	const last = 8
	var o gif.GIF
	var shown, was, first []uint32
	closely := make([]int, f.Pics[0].W*f.Pics[0].H) // for how many pictures more
	for n, c := range f.Pics {
		p := slices.Clone(c.P)
		if k := n - len(f.Pics) + last; n > 0 && k >= 0 {
			for i, v := range first {
				if near(p[i], v, 12) && int(p[i]*2654435761>>29) <= k {
					p[i] = v
				}
			}
		}
		for i := range closely {
			if closely[i]--; n == 0 || !near(was[i], p[i], 12) {
				closely[i] = TRIALn
			}
		}
		many := map[uint32]int{}
		x0, y0, x1, y1 := c.W, c.H, 0, 0
		same := func(i int) bool {
			return n > 0 && near(shown[i], p[i], 5) && (closely[i] < 0 || closely[i] == TRIALn || near(shown[i], p[i], TRIALd))
		}
		for i, v := range p {
			if v &= 0xFFFFFF; !same(i) {
				many[v]++
				x, y := i%c.W, i/c.W
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
			}
		}
		if len(many) == 0 {
			x0, y0, x1, y1 = 0, 0, 1, 1
		}
		pal, of := fewer(many, 255)
		all := color.Palette{color.RGBA{}}
		for _, v := range pal {
			all = append(all, color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255})
		}
		size := 1
		if f.Twice {
			size = 2
		}
		im := image.NewPaletted(image.Rect(x0*size, y0*size, x1*size, y1*size), all)
		next := make([]uint32, len(p))
		copy(next, shown)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if i := y*c.W + x; !same(i) {
					k := of[p[i]&0xFFFFFF]
					for j := range size * size {
						im.SetColorIndex(x*size+j%size, y*size+j/size, k+1)
					}
					next[i] = pal[k]
				}
			}
		}
		if shown, was = next, p; n == 0 {
			first = next
		}
		o.Image, o.Delay, o.Disposal = append(o.Image, im), append(o.Delay, f.Wait), append(o.Disposal, gif.DisposalNone)
	}
	w, err := os.Create(name)
	if err != nil {
		return 0, err
	}
	defer w.Close()
	if err := gif.EncodeAll(w, &o); err != nil {
		return 0, err
	}
	return w.Seek(0, 1)
}

// near tells whether no part of two colours is further apart than d.
func near(a, b uint32, d int) bool {
	for k := 0; k < 24; k += 8 {
		if q := int(a>>k&255) - int(b>>k&255); q > d || q < -d {
			return false
		}
	}
	return true
}

type shade struct {
	c [3]float64
	v uint32
	n float64
}

// fewer finds n colours for many: again and again the group that is the least alike is cut in two.
func fewer(many map[uint32]int, n int) (pal []uint32, of map[uint32]uint8) {
	type group struct {
		l    []shade
		mean [3]float64
		axis int
		bad  float64
	}
	look := func(l []shade) group {
		g := group{l: l}
		var sum, sq [3]float64
		all := 0.0
		for _, s := range l {
			all += s.n
			for k, c := range s.c {
				sum[k] += c * s.n
				sq[k] += c * c * s.n
			}
		}
		most := -1.0
		for k := range 3 {
			g.mean[k] = sum[k] / all
			d := sq[k] - sum[k]*g.mean[k]
			g.bad += d
			if d > most {
				g.axis, most = k, d
			}
		}
		return g
	}
	var l []shade
	for v, k := range many {
		w := float64(min(k, 4000)) // a small light counts as well as a large sky
		l = append(l, shade{[3]float64{float64(v & 255), float64(v >> 8 & 255), float64(v >> 16)}, v, 20 + w})
	}
	slices.SortFunc(l, func(a, b shade) int { return cmp.Compare(a.v, b.v) })
	of = map[uint32]uint8{}
	if len(l) == 0 {
		return []uint32{0}, of
	}
	groups := []group{look(l)}
	for len(groups) < n {
		at := -1
		for i, g := range groups {
			if len(g.l) > 1 && (at < 0 || g.bad > groups[at].bad) {
				at = i
			}
		}
		if at < 0 {
			break
		}
		g := groups[at]
		slices.SortStableFunc(g.l, func(a, b shade) int { return cmp.Compare(a.c[g.axis], b.c[g.axis]) })
		cut := 1
		for cut < len(g.l)-1 && g.l[cut].c[g.axis] <= g.mean[g.axis] {
			cut++
		}
		groups[at] = look(g.l[:cut])
		groups = append(groups, look(g.l[cut:]))
	}
	for i, g := range groups {
		pal = append(pal, px.RGB(int(g.mean[0]+0.5), int(g.mean[1]+0.5), int(g.mean[2]+0.5))&0xFFFFFF)
		for _, s := range g.l {
			of[s.v] = uint8(i)
		}
	}
	return
}

// what he wears and what he does with it: fourteen of him, six each
var shows = [][6][2]string{
	{{"chef", "stir"}, {"frog", "jump"}, {"student", "write"}, {"santa", "wave"}, {"knight", "salute"}, {"sushi", "dance"}},
	{{"painter", "paint"}, {"astronaut", "float"}, {"snowman", "cold"}, {"idol", "sing"}, {"bee", "fly"}, {"detective", "inspect"}},
	{{"wizard", "magic"}, {"boxer", "jacks"}, {"tv", "glitch"}, {"cowboy", "point"}, {"cat", "scratch"}, {"mooncake", "eat"}},
	{{"hoodie", "typehard"}, {"cupid", "heartarms"}, {"dino", "stomp"}, {"photographer", "photo"}, {"onigiri", "hop"}, {"king", "proud"}},
	{{"duckring", "happy"}, {"ninja", "flip"}, {"bulb", "idea"}, {"conductor", "point"}, {"witch", "potion"}, {"panda", "drink"}},
	{{"farmer", "hoe"}, {"bunny", "hop"}, {"rocker", "airguitar"}, {"toast", "dizzy"}, {"diver", "swim"}, {"birthday", "cheer"}},
	{{"robot", "robodance"}, {"scientist", "think"}, {"penguin", "tiptoe"}, {"beanie", "read"}, {"pirate", "lookout"}, {"lantern", "hold"}},
	{{"rain", "umbrella"}, {"unicorn", "spin"}, {"builder", "hammer"}, {"strawberry", "shy"}, {"wukong", "flip"}, {"pajama", "yawn"}},
	{{"bandleader", "conduct"}, {"shark", "scared"}, {"lei", "hula"}, {"doctor", "nod"}, {"pumpkin", "peek"}, {"angel", "sing"}},
	{{"miner", "pickside"}, {"bubbletea", "drink"}, {"dj", "disco"}, {"sheetghost", "scared"}, {"gardener", "water"}, {"tiger", "stretch"}},
	{{"beach", "bubbles"}, {"samurai", "bow"}, {"burger", "laugh"}, {"scholar", "read"}, {"fox", "hide"}, {"hero", "cheer"}},
	{{"musician", "guitar"}, {"cactus", "handsup"}, {"barista", "serve"}, {"dragon", "rage"}, {"jogger", "run"}, {"egg", "taptoe"}},
	{{"genie", "bow"}, {"kite", "kite"}, {"lobster", "clap"}, {"office", "phone"}, {"ice", "frozen"}, {"party", "dance2"}},
	{{"newyear", "cheer"}, {"octopus", "hug"}, {"tinkerer", "solder"}, {"tux", "blowkiss"}, {"mushroom", "sit"}, {"yukata", "sparkler"}},
}

// dressFilm: he changes his clothes, and does what goes with them.
func dressFilm() game.Film {
	const cols, cw, ch, long, step = 7, 92, 100, 92, 4
	f := game.Film{Name: "dress", Wait: 7}
	d := game.NewDoll()
	type part struct {
		o game.Outfit
		c *game.Clip
	}
	var all [][6]part
	for _, s := range shows {
		var l [6]part
		for i, q := range s {
			k, c := game.LookOf(q[0]), game.Clips[q[1]]
			if k == nil || c == nil {
				fmt.Println("no such thing:", q)
				k, c = game.LookOf("plain"), game.Clips["idle"]
			}
			l[i] = part{k.Outfit, c}
		}
		all = append(all, l)
	}
	for at := 0; at < 6*long; at += step {
		c := px.NewCanvas(cols*cw, len(all)/cols*ch+8)
		c.Fill(px.Pal[px.Sand[4]])
		for i, l := range all {
			x, y := i%cols*cw+cw/2, i/cols*ch+ch-8
			t := (at + 6*long - i%cols*9 - i/cols*5) % (6 * long)
			q := l[t/long]
			t %= long
			c.Rect(x-26, y, 52, 4, px.Sand[3])
			p := q.c.At(t, &game.Pose{})
			pic := d.Draw(&p, &q.o, t)
			hop := []int{12, 9, 5, 2, 0}[min(t/step, 4)]
			c.Draw(pic, x+p.X*2, y+(p.Y-hop)*2, px.Opt{W: pic.W * 2, H: pic.H * 2})
			if t < 4*step { // a small puff where the old clothes went
				far := 18 + t*2
				for _, v := range [][2]int{{10, 0}, {7, 7}, {0, 10}, {-7, 7}, {-10, 0}, {-7, -7}, {0, -10}, {7, -7}} {
					n := 6 - t/step
					c.Rect(x+v[0]*far/10-n/2, y-20+v[1]*far/10-n/2, n, n, px.Sand[2])
				}
			}
		}
		f.Pics = append(f.Pics, c)
	}
	return f
}
