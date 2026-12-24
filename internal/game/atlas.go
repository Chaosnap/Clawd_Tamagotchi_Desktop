package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The map: one pixel of it is a tile of the land. The corner of the window shows a part of it, the sheet of paper all of it.

type landmark struct {
	Spot string
	Name Tx
	Big  bool // the name can always be read
}

var landmarks = []landmark{
	{"door:home", T("Home", "家"), true}, {"farm", T("Farm", "农田"), true}, {"pasture", T("Meadow", "牧场"), true}, {"door:barn", T("Barn", "牛棚"), false}, {"door:coop", T("Coop", "鸡舍"), false}, {"door:greenhouse", T("Greenhouse", "温室"), false}, {"door:seedhouse", T("Seed house", "种子屋"), false}, {"windmill", T("Windmill", "风车"), false},
	{"plaza", T("Square", "广场"), true}, {"door:shop", T("Pagu's shop", "帕古的店"), false}, {"door:post", T("Post office", "邮局"), false}, {"door:tailor", T("Tailor", "裁缝铺"), false}, {"door:teahouse", T("Teahouse", "茶馆"), false}, {"door:workshop", T("Workshop", "工坊"), false}, {"door:library", T("Library", "图书馆"), false}, {"door:moss", T("Moss's cottage", "小苔的小屋"), false}, {"stall", T("Night stall", "夜宵摊"), false},
	{"glade", T("Wishing tree", "许愿树"), true}, {"owl", T("Old oak", "老橡树"), false}, {"camp", T("Camp", "营地"), false}, {"graves", T("Quiet corner", "安静的角落"), false}, {"door:herbs", T("Herb hut", "草药屋"), false},
	{"door:mine", T("Mine", "矿洞"), true}, {"lookout", T("Lookout", "观星台"), true}, {"spring", T("Hot spring", "温泉"), true},
	{"pier", T("Lake", "湖"), true}, {"lotus", T("Lotus pond", "荷塘"), false}, {"door:otto", T("Fish hut", "鱼棚"), false},
	{"beach", T("Beach", "沙滩"), true}, {"seapier", T("Sea pier", "海边栈桥"), false}, {"door:lighthouse", T("Lighthouse", "灯塔"), true},
	{"station", T("Old station", "旧车站"), true}, {"door:arcade", T("Null's arcade", "空空的街机厅"), false}, {"orchard", T("Orchard", "果园"), true},
}

// paintMini paints the land small.
func (w *World) paintMini() *px.Canvas {
	if w.mini != nil && w.miniKey == w.painted {
		return w.mini
	}
	w.miniKey = w.painted
	g := w.land.G
	c := px.NewCanvas(g.W, g.H)
	snow := w.season() == 3
	for y := range g.H {
		for x := range g.W {
			h := hash(x, y, 71) & 15
			var k uint8
			switch g.At(x, y) {
			case grass:
				k = px.Grass[4]
				if h == 0 {
					k = px.Grass[3]
				}
			case meadow:
				k = px.Grass[5]
				if h < 2 {
					k = px.Bloom[3]
				}
			case forest:
				k = px.Grass[2]
				if h < 5 {
					k = px.Grass[3]
				}
			case path:
				k = px.Sand[4]
			case sand:
				k = px.Sand[5]
				if h == 0 {
					k = px.Sand[4]
				}
			case water:
				k = px.Water[4]
			case deep:
				k = px.Water[3]
				if (x+y*3)%23 < 3 && y%5 == 0 {
					k = px.Water[4]
				}
			case fall:
				k = px.Water[5]
			case rocky:
				k = px.Stone[4]
				if h < 3 {
					k = px.Stone[3]
				}
			case soft:
				k = px.Earth[3]
			case plank, stairs:
				k = px.Wood[5]
			case plaza:
				k = px.Stone[5]
				if (x+y)&1 == 0 {
					k = px.Stone[4]
				}
			case cliff:
				k = px.Stone[2]
			default:
				k = px.Ink[2]
			}
			if w.inField("land", x/2, y/2) {
				k = px.Earth[3-y/2&1]
			}
			c.P[y*c.W+x] = px.Pal[k]
		}
	}
	dot := func(x, y int, k uint8) { c.Rect(x, y, 1, 1, k) }
	for _, t := range w.land.Things {
		x, y := t.X/T8, t.Y/T8
		switch {
		case t.Use == "shake" || t.Use == "tree":
			top, low := px.Leaf[3], px.Leaf[2]
			if snow {
				top, low = px.Grey[7], px.Pine[2]
			}
			dot(x, y-2, top)
			dot(x+1, y-2, top)
			dot(x-1, y-1, top)
			dot(x, y-1, top)
			dot(x+1, y-1, low)
			dot(x, y, px.Wood[2])
		case t.Tag != "" && shells[t.Arg] != [2]string{} || t.Arg == "home" || t.Arg == "mine":
			r := px.Crab
			if s := shells[t.Arg][0]; s != "" {
				r = px.Ramps[s]
			}
			if t.Arg == "mine" {
				r = px.Stone
			}
			c.Rect(x-4, y-6, 8, 4, r[min(3, len(r)-1)])
			c.Rect(x-3, y-7, 6, 1, r[min(4, len(r)-1)])
			c.Rect(x-4, y-2, 8, 2, px.Wood[7])
			c.Rect(x-1, y-2, 2, 2, px.Wood[2])
		}
	}
	w.mini = c
	return c
}

// minimap shows what is round him.
func (w *World) minimap(g *Game, x, y, wd, ht int) {
	c := g.C
	hx, hy := w.hero.Px()
	blink := g.T/20&1 == 0
	me := func(px0, py0 int) {
		c.Rect(px0-4, py0-3, 8, 6, cEdge)
		k := px.Crab[3]
		if blink {
			k = px.Crab[4]
		}
		c.Rect(px0-3, py0-3, 6, 5, k)
	}
	p := w.here
	switch {
	case p == w.land:
		m := w.paintMini()
		tw, th := wd/2, ht/2
		tx, ty := clamp(hx/T8-tw/2, 0, m.W-tw), clamp(hy/T8-th/2, 0, m.H-th)
		for j := range th {
			for i := range tw {
				c.Box(x+i*2, y+j*2, 2, 2, m.P[(ty+j)*m.W+tx+i])
			}
		}
		for _, f := range w.folk {
			fx, fy := f.Px()
			if f.Place != w.land || !w.Friends[f.ID].Met {
				continue
			}
			if i, j := x+(fx/T8-tx)*2, y+(fy/T8-ty)*2; i > x+2 && j > y+2 && i < x+wd-4 && j < y+ht-4 {
				c.Rect(i-2, j-2, 6, 6, cEdge)
				c.Rect(i-1, j-1, 4, 4, f.def.Col())
			}
		}
		me(x+(hx/T8-tx)*2, y+(hy/T8-ty)*2)
	case p.House != nil:
		c.Rect(x, y, wd, ht, px.Wood[7])
		k := max(p.W/(wd-8)+1, (p.H-20)/(ht-22)+1)
		ox, oy := x+(wd-p.W/k)/2, y+(ht-14-p.H/k)/2
		for _, q := range p.House.Cells {
			fill := px.Wood[5]
			if q.Shut {
				fill = px.Wood[4]
			} else if hx >= q.X-4 && hx < q.X+q.W+4 && hy >= q.Y && hy <= q.Y+q.H+4 {
				fill = px.Gold[5]
			}
			c.Rect(ox+q.X/k-1, oy+q.Y/k-1, q.W/k+2, q.H/k+2, cEdge)
			c.Rect(ox+q.X/k, oy+q.Y/k, q.W/k, q.H/k, fill)
		}
		me(ox+hx/k, oy+hy/k-3)
		name := p.Name.String()
		if q := p.CellAt(hx, hy); q != nil && p.ID == "home" {
			name = q.Name.String()
		}
		px.Text10.Center(c, x, y+ht-13, wd, name, cDim)
	default:
		h := &g.view.Hour
		for j := 0; j < ht-16; j += 2 {
			c.Box(x, y+j, wd, 2, px.Mix(h.top, h.mid, j*256/(ht-16)))
		}
		c.Rect(x, y+ht-16, wd, 16, px.Wood[7])
		q := p.Spot
		c.Rect(x, y+ht-26, wd, 10, px.Grass[2])
		if q.Kind == "lake" || q.Kind == "sea" {
			c.Rect(x+wd*2/5, y+ht-22, wd*3/5, 6, px.Water[3])
		}
		me(x+4+hx*(wd-8)/p.W, y+ht-28)
		px.Text10.Center(c, x, y+ht-13, wd, p.Name.String(), cDim)
	}
}

// ---- the sheet

type atlas struct {
	t    int
	seen map[string]bool
}

func newAtlas(g *Game) Screen { return &atlas{} }

// Over leaves the world visible at the edges.
func (a *atlas) Over() {}

// Run shows the whole land; a click on a place lets him walk there.
func (a *atlas) Run(g *Game, on bool) {
	w, c, u := g.W, g.C, &g.ui
	a.t++
	m := w.paintMini()
	c.Glaze(0, 0, W, H, px.RGB(30, 20, 40), 150)
	x0, y0 := (W-m.W*2)/2, (H-m.H*2)/2
	g.box(x0-6, y0-4, m.W*2+12, m.H*2+8, px.Wood[7])
	paper := px.Pal[px.Wood[7]]
	for j := range m.H {
		edge := min(j, m.H-1-j)
		for i := range m.W {
			e := min(edge, i, m.W-1-i)
			k := 26
			if e < 6 { // the ink fades towards the edge of the paper
				k = 256 - e*34
			}
			c.Box(x0+i*2, y0+j*2, 2, 2, px.Mix(m.P[j*m.W+i], paper, k))
		}
	}
	at := func(x, y int) (int, int) { return x0 + x/T8*2, y0 + y/T8*2 }
	u.begin("atlas", on)
	hot := ""
	var names []func()
	for _, l := range landmarks {
		p, ok := w.land.Spots[l.Spot]
		if !ok {
			continue
		}
		x, y := at(p[0], p[1])
		h, hit := u.Area(l.Spot, x-9, y-13, 18, 18)
		if h {
			hot = l.Spot
		} else {
			c.Rect(x-2, y-2, 4, 4, cEdge)
			c.Rect(x-1, y-1, 2, 2, px.Gold[5])
		}
		if l.Big && !h { // written last, so that nothing covers it
			names = append(names, func() {
				s := l.Name.String()
				px.Text10.Outlined(c, x-px.Text10.Width(s)/2, y+4, s, cInk, px.Wood[8])
			})
		}
		if hit {
			spot := l.Spot
			g.Pop()
			g.Sound("ok")
			w.run(&w.hero.Actor, true, func(s *S) {
				s.Out()
				q := w.land.Spots[spot]
				s.Walk(q[0], q[1])
			})
			return
		}
	}
	for _, f := range w.folk { // whoever he knows can be found
		if !w.Friends[f.ID].Met {
			continue
		}
		fx, fy := f.Px()
		if f.Place != w.land {
			q, ok := w.land.Spots["door:"+f.Place.ID]
			if !ok {
				continue
			}
			fx, fy = q[0]+14, q[1]-18
		}
		x, y := at(fx, fy)
		s := px.Get(f.def.Sprite).F[0]
		c.Rect(x-6, y-7, 12, 12, cEdge)
		c.Rect(x-5, y-6, 10, 10, f.def.Col())
		q := *s
		q.AX, q.AY = s.W/2, s.H
		k := 9 * 256 / max(s.W, s.H)
		c.Draw(&q, x, y+4, px.Opt{W: max(4, s.W*k>>8), H: max(4, s.H*k>>8)})
	}
	hx, hy := w.hero.Px() // himself
	if w.here != w.land {
		if q, ok := w.land.Spots["door:"+w.here.ID]; ok {
			hx, hy = q[0], q[1]
		} else if w.here.Spot != nil {
			q := w.here.Spots["back"]
			hx, hy = q[0], q[1]
		}
	}
	x, y := at(hx, hy)
	bob := px.Sin(g.T*5) * 2 >> 14 &^ 1
	pose := Pose{}
	pic := g.faceDoll().Draw(&pose, &w.Wear, g.T)
	c.Glaze(x-8, y-1, 16, 3, 0, 90)
	c.Draw(pic, x, y+bob, px.Opt{})
	if w.feast != nil {
		if p, ok := w.land.Spots["stage"]; ok {
			x, y := at(p[0], p[1])
			g.iconAt("firework", x, y-16+bob, 1, px.Opt{})
		}
	}
	for _, f := range names {
		f()
	}
	for _, l := range landmarks {
		if l.Spot == hot {
			p := w.land.Spots[l.Spot]
			x, y := at(p[0], p[1])
			g.mark(x, y-6+px.Sin(g.T*5)*3>>14)
			s := l.Name.String()
			n := px.Text12.Width(s) + 16
			bx, by := clamp(x-n/2, 4, W-n-4), y+8
			if by > H-30 {
				by = y - 44
			}
			g.box(bx, by, n, 22, cPaper)
			g.text(bx+8, by+4, s)
		}
	}
	// title
	s := pick("The valley", "山谷地图")
	g.box(x0+4, y0+6, px.Text12.Width(s)+24, 24, cPaper)
	g.text(x0+16, y0+11, s)
	g.keyHint(W/2, H-22, g.keyName(KA), pick("walk there", "走过去"))
	u.end()
	if on && (g.In.Press(KB) || g.In.Press(KMap) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("page")
	}
}
