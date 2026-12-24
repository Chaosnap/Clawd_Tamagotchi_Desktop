package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Pictures of painting.

// atEasel puts him before the easel in the garden.
func (w *World) atEasel() {
	for _, t := range w.land.Things {
		if t.Use == "paint" {
			w.goTo("land", t.X+4, t.Y+6, Away)
			w.hero.stop()
			w.g.wait(30)
			return
		}
	}
}

// sketch paints a small landscape with the tools, as a player would.
func (m *easeling) sketch() {
	use := func(tool, col int, l ...[2]int) {
		m.tool, m.col = tool, col
		for i, q := range l {
			m.press(q[0], q[1], i == 0, false)
		}
		if n := len(l) - 1; tool == toLine || tool == toRing {
			m.release(l[n][0], l[n][1])
		}
		m.t++
	}
	use(toBucket, 39, [2]int{5, 5})
	use(toBroad, 24, [2]int{0, 22}, [2]int{63, 22})
	use(toBroad, 24, [2]int{0, 17}, [2]int{63, 17})
	use(toLine, 26, [2]int{0, 30}, [2]int{20, 24})
	use(toLine, 26, [2]int{20, 24}, [2]int{44, 31})
	use(toLine, 26, [2]int{44, 31}, [2]int{63, 27})
	use(toBucket, 26, [2]int{30, 40})
	use(toBrush, 27, [2]int{4, 40}, [2]int{30, 37}, [2]int{60, 41})
	m.disc = true
	use(toRing, 23, [2]int{44, 4}, [2]int{54, 14})
	use(toBrush, 4, [2]int{8, 7}, [2]int{18, 7})
	use(toBrush, 4, [2]int{12, 5}, [2]int{15, 5})
	m.stamp = "me"
	use(toStamp, 4, [2]int{22, 17})
	m.stamp = "n_pine2"
	use(toStamp, 4, [2]int{54, 18})
	m.a.T += 200
}

func (g *Game) easelPictures(shot func(string)) (l []Postcard) {
	w := g.W
	for len(g.stack) > 1 {
		g.Pop()
	}
	for _, f := range w.Friends {
		f.Met = true
	}
	w.setSky(1010, Sunny)
	w.atEasel()
	shot("990_easel_there")
	gameByID("easel").Glass = [4]int{-6, -13, 24, 14}
	w.playGame("easel")
	l = append(l, g.strip("991_easel_in", 5))
	m := g.Top().(*front).m.(*easeling)
	g.wait(150)
	shot("992_easel_front")

	// a picture of one's own
	g.Pop()
	m.begin(blank())
	m.order = &orders[1]
	g.wait(20)
	shot("993_easel_blank")
	m.sketch()
	m.sayT, m.order = 0, &orders[0]
	m.seen = glance(m.p)
	g.wait(3)
	shot("994_easel_canvas")
	m.tool, m.col, m.disc = toRing, 12, false
	m.x, m.y = 30<<8, 8<<8
	g.press(KDown)
	g.hold(1, KA)
	g.hold(30, KA, KRight, KDown)
	shot("995_easel_circle")
	g.wait(2)
	g.press(KZ)
	m.mirror = 4
	m.tool = toBrush
	g.press(KBag)
	g.press(KDown)
	g.press(KDown)
	g.wait(4)
	shot("996_easel_shelf")
	g.press(KBag)
	m.mirror = 0
	m.choose(toStamp)
	g.wait(16)
	shot("997_easel_stamps")
	g.press(KDown)
	g.press(KA)
	g.wait(20)
	shot("998_easel_stamp")
	g.press(KMenu)
	g.wait(14)
	shot("999_easel_pause")
	g.press(KB)

	// framed, and off it goes
	m.order = &order{Who: "moss", Wish: []demand{{"cols", 3}}, Thanks: orders[0].Thanks}
	m.seen = glance(m.p)
	m.finish()
	g.wait(26)
	shot("1000_easel_framed")
	g.wait(40)
	shot("1001_easel_order")
	f := g.Top().(*framed)
	f.deliver()
	g.wait(20)
	shot("1002_easel_sent")
	g.Push(&handing{n: f.n})
	g.wait(16)
	g.press(KRight)
	g.wait(3)
	shot("1003_easel_handing")
	g.press(KB)
	g.Pop()
	m.still = false

	// the colouring book
	for i := range bookNames {
		if i%3 == 0 {
			w.Flags["book:"+bookNames[i].ID] = 1
		}
	}
	m.begin(blank())
	g.Push(&bookList{m: m})
	g.wait(16)
	g.press(KRight)
	g.wait(3)
	shot("1004_easel_book")
	g.press(KB)
	for i, id := range []string{"snail", "lighthouse", "whale", "train"} {
		m.openBook(id)
		m.order, m.sayT = nil, 0
		g.wait(3)
		shot(num(1005+i) + "_easel_page_" + id)
	}
	for m.left > 8 {
		m.next = 0
		m.robot()
	}
	g.wait(8)
	shot("1009_easel_page_half")
	for m.left > 0 {
		m.next = 0
		m.robot()
	}
	g.wait(30)
	shot("1010_easel_page_done")

	// other hours, and inside
	m.begin(blank())
	m.order = nil
	m.sketch()
	w.setSky(1330, Sunny)
	g.wait(3)
	shot("1011_easel_night")
	w.setSky(700, Rain)
	g.wait(3)
	shot("1012_easel_rain")
	m.inside = true
	w.setSky(700, Sunny)
	g.wait(3)
	shot("1013_easel_studio")
	w.setSky(1330, Sunny)
	g.wait(3)
	shot("1014_easel_studio_night")
	c := px.NewCanvas(W, H)
	w.setSky(1080, Sunny)
	w.paint(c)
	m.begin(fromPhoto(c))
	m.order = nil
	g.wait(3)
	shot("1015_easel_photo")

	// what he paints by himself
	g.C.Rect(0, 0, W, H, px.Wood[3])
	for i := range 35 {
		p, name := w.doodle(NewRand(uint64(i)*77+3), i, [5]int{7, 12, 18, 23, 10}[i%5], []Weather{Sunny, Rain, Sunny, Sunny, Snow}[i%5])
		x, y := 10+i%7*90, 4+i/7*70
		g.C.Rect(x-2, y-2, 84, 57, px.Wood[6])
		g.painting(&Painting{P: p}, x+8, y+2, 1)
		px.Text10.Text(g.C, x, y+55, fitted(px.Text10, name.String(), 86), px.Wood[8], -1)
	}
	l = append(l, g.snap("1016_easel_doodles"))
	for len(g.stack) > 1 {
		g.Pop()
	}
	for i := range 9 {
		w.paintsHimself(NewRand(uint64(i)), w.Clock.Day()-30+i*2, 9+i, Sunny)
	}
	at := w.places["moss"].Spots["folk"]
	w.goTo("moss", at[0]+10, at[1], Left)
	w.hero.stop()
	g.wait(40)
	shot("1017_easel_hung")
	// a look at the walls of all others
	sheet := px.NewCanvas(W, H)
	for i, d := range folkDefs[:10] {
		q := nails[d.ID]
		w.Flags["hung:"+d.ID] = 1 + i%len(w.Pictures)
		w.hang(d.ID)
		w.goTo(q.House, 48+q.X, w.places[q.House].Spots["folk"][1], Away)
		w.hero.stop()
		g.wait(30)
		t := shrink(g.C, 0, 0, W, H, W/4-2, H/4-2)
		for y := range t.H {
			copy(sheet.P[(i/4*H/4+y)*W+i%4*W/4:], t.P[y*t.W:(y+1)*t.W])
		}
	}
	l = append(l, Postcard{"1019_easel_walls", sheet})
	p := newComputer(g, "diary").(*computer)
	p.tab["diary"] = 2
	g.Push(p)
	g.wait(20)
	shot("1018_easel_album")
	g.Pop()
	return
}
