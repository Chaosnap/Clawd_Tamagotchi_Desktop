package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The map: one pixel of it is a tile of the land. The corner of the window shows a part of it, the sheet of paper all of it.

type landmark struct {
	Spot string
	Name Tx
	Big  bool // the name can always be read
	Down int  // and stands so many tiles lower or higher, because there is something in its way
}

var landmarks = []landmark{
	{"door:home", T("Home", "家"), true, 0}, {"farm", T("Farm", "农田"), true, -8}, {"pasture", T("Meadow", "牧场"), true, 0}, {"door:barn", T("Barn", "牛棚"), false, 0}, {"door:coop", T("Coop", "鸡舍"), false, 0}, {"door:greenhouse", T("Greenhouse", "温室"), false, 0}, {"door:seedhouse", T("Seed house", "种子屋"), false, 0}, {"windmill", T("Windmill", "风车"), false, 0},
	{"plaza", T("Square", "广场"), true, 5}, {"door:shop", T("Pagu's shop", "帕古的店"), false, 0}, {"door:post", T("Post office", "邮局"), false, 0}, {"door:tailor", T("Tailor", "裁缝铺"), false, 0}, {"door:teahouse", T("Teahouse", "茶馆"), false, 0}, {"door:workshop", T("Workshop", "工坊"), false, 0}, {"door:library", T("Library", "图书馆"), false, 0}, {"door:moss", T("Moss's cottage", "小苔的小屋"), false, 0}, {"stall", T("Night stall", "夜宵摊"), false, 0},
	{"glade", T("Wishing tree", "许愿树"), true, 0}, {"owl", T("Old oak", "老橡树"), false, 0}, {"camp", T("Camp", "营地"), false, 0}, {"graves", T("Quiet corner", "安静的角落"), false, 0}, {"door:herbs", T("Herb hut", "草药屋"), false, 0},
	{"door:mine", T("Mine", "矿洞"), true, 0}, {"lookout", T("Lookout", "观星台"), true, 0}, {"spring", T("Hot spring", "温泉"), true, 0},
	{"pier", T("Lake", "湖"), true, 0}, {"lotus", T("Lotus pond", "荷塘"), false, 0}, {"door:otto", T("Fish hut", "鱼棚"), false, 0},
	{"beach", T("Beach", "沙滩"), true, 0}, {"seapier", T("Sea pier", "海边栈桥"), false, 0}, {"door:lighthouse", T("Lighthouse", "灯塔"), true, 0},
	{"station", T("Old station", "旧车站"), true, 0}, {"door:arcade", T("Null's arcade", "空空的街机厅"), false, 0}, {"orchard", T("Orchard", "果园"), true, 0},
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
			h := hash(x, y, 71) & 63
			var k uint8
			switch g.At(x, y) {
			case grass:
				k = px.Grass[4]
				if h == 0 {
					k = px.Grass[3]
				}
			case meadow:
				k = px.Grass[5]
				if h < 3 {
					k = px.Bloom[3]
				}
			case forest: // rows of small trees
				k = px.Grass[3]
				i, j := (x+y>>2&1*2)&3, y&3
				if g.At(x-i, y-j) == forest && g.At(x-i+2, y-j+3) == forest {
					switch {
					case j == 0 && i == 1 || j == 1 && i < 2:
						k = px.Leaf[3]
					case j == 1 && i == 2 || j == 2 && i < 3:
						k = px.Leaf[2]
					case j == 3 && i == 1:
						k = px.Wood[2]
					}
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
				if h < 6 {
					k = px.Stone[3]
				}
			case soft:
				k = px.Earth[3]
			case plank, stairs:
				k = px.Wood[5]
			case plaza:
				k = px.Stone[5] // slabs, with a border round all of them
				switch h := hash((x+y>>1&1*2)/3, y>>1, 24) % 100; {
				case h < 8:
					k = px.Sand[4]
				case h > 86:
					k = px.Stone[4]
				}
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					if g.At(x+d[0], y+d[1]) != plaza {
						k = px.Stone[3]
					}
				}
			case cliff:
				k = px.Stone[2]
			default:
				k = px.Ink[2]
			}
			if w.tilled(x*T8+T8/2, y*T8+T8/2) {
				k = px.Earth[3-y/2&1]
			}
			c.P[y*c.W+x] = px.Pal[k]
		}
	}
	dot := func(x, y int, k uint8) { c.Rect(x, y, 1, 1, k) }
	w.signs = w.signs[:0]
	for _, t := range w.land.Things {
		x, y := t.X/T8, t.Y/T8
		_, name, _ := strings.Cut(t.S.Name, "_")
		tree := t.Use == "shake" || t.Use == "tree"
		switch sign := "mp_" + name; {
		case tree && g.At(x, y) == forest: // it is there already
		case tree:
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
		case strings.HasPrefix(name, "fence"):
			k := px.Wood[4]
			if strings.Contains(name, "white") {
				k = px.Wood[7]
			}
			if strings.HasSuffix(name, "_v") {
				c.Rect(x, y-2, 1, 2, k)
			} else {
				c.Rect(x-1, y-1, 2, 1, k)
			}
		case px.Has(sign):
			p := px.Get(sign).F[0]
			c.Draw(p, x, y, px.Opt{})
			if p.W < 4 {
				break
			}
			w.signs = append(w.signs, [4]int{x - p.AX, y - p.AY, p.W, p.H})
			for i := 0; snow && i < p.W; i++ { // it lies on every roof
				for j := range p.H {
					if p.P[j*p.Stride+i] != 0 {
						dot(x-p.AX+i, y-p.AY+j, px.Grey[7])
						break
					}
				}
			}
		}
	}
	w.mini = c
	return c
}

// signAt is the small picture on the map that belongs to a place: the nearest one behind it.
func (w *World) signAt(p [2]int) (r [4]int, ok bool) {
	best := 1 << 20
	for _, q := range w.signs {
		dx, dy := abs(p[0]/T8-q[0]-q[2]/2), p[1]/T8-q[1]-q[3]
		if dx < q[2]/2+2 && dy > -2 && dy < 5 && dx+abs(dy) < best {
			r, ok, best = q, true, dx+abs(dy)
		}
	}
	return
}

// onLand is where he is on the wide land; if he is in a house or at a sight: the place from which one gets there.
func (w *World) onLand() (x, y int) {
	x, y = w.hero.Px()
	if w.here == w.land {
		return
	}
	q, ok := w.land.Spots["door:"+w.here.ID]
	if b, is := w.here.Spots["back"]; !ok && is {
		q, ok = b, true
	}
	if !ok {
		q = w.land.Spots["home"]
	}
	return q[0], q[1]
}

// whereName is the name of the place where he is.
func (w *World) whereName() string {
	x, y := w.hero.Px()
	if w.here != w.land {
		if q := w.here.CellAt(x, y); q != nil && w.here.ID == "home" {
			return q.Name.String()
		}
		return w.here.Name.String()
	}
	s, near := pick("The valley", "山谷"), 46*T8
	for _, l := range landmarks {
		if q, ok := w.land.Spots[l.Spot]; ok {
			if d := dist(x-q[0], y-q[1]); d < near {
				s, near = l.Name.String(), d
			}
		}
	}
	return s
}

// minimap shows what is round him, like a cut-out of the printed sheet; at home it shows the rooms.
func (w *World) minimap(g *Game, x, y, wd, ht int) {
	c := g.C
	open := c.Clip(x, y, wd, ht)
	defer open()
	if w.here.ID == "home" {
		w.roomMap(g, x, y, wd, ht)
		return
	}
	hx, hy := w.onLand()
	m := w.paintMini()
	tw, th := wd/2, ht/2
	tx, ty := clamp(hx/T8-tw/2, 0, m.W-tw), clamp(hy/T8-th/2, 0, m.H-th)
	paper := px.Pal[px.Wood[7]] & 0xFFFFFF
	for j := range th {
		for i := range tw {
			c.Box(x+i*2, y+j*2, 2, 2, px.Mix(m.P[(ty+j)*m.W+tx+i]&0xFFFFFF, paper, 48))
		}
	}
	at := func(px0, py0 int) (int, int) { return x + (px0/T8-tx)*2, y + (py0/T8-ty)*2 }
	for _, f := range w.folk { // whom he knows
		fx, fy := f.Px()
		if f.Place != w.land || !w.Friends[f.ID].Met {
			continue
		}
		if i, j := at(fx, fy); i > x+4 && j > y+4 && i < x+wd-6 && j < y+ht-6 {
			c.Rect(i-3, j-3, 6, 6, cEdge)
			c.Rect(i-2, j-2, 4, 4, f.def.Col())
		}
	}
	pi, pj := at(hx, hy)
	pi, pj = clamp(pi, x+10, x+wd-10), clamp(pj, y+14, y+ht-4)
	if q := w.land.Spots["home"]; w.here == w.land { // the way home, if it is not on this part of the sheet
		if i, j := at(q[0], q[1]); i < x || j < y || i > x+wd || j > y+ht {
			i, j = clamp(i, x+8, x+wd-8), clamp(j, y+8, y+ht-8)
			if abs(i-pi) < 20 && abs(j-pj+4) < 18 { // not under his feet
				i = pi + 20
				if i > x+wd-8 {
					i = pi - 20
				}
			}
			g.block(i-7, j-7, 14, 14, cPaper, 1)
			pixels(c, i-5, j-5, []string{"..r..", ".rrr.", "rrrrr", ".wdw.", ".wdw."}, map[byte]uint8{'r': px.Crab[3], 'w': px.Wood[5], 'd': px.Wood[2]})
		}
	}
	w.pin(g, pi, pj)
}

// pin is he himself on a map: the point is where he stands.
func (w *World) pin(g *Game, x, y int) {
	y -= 2 + g.T/30&1*2
	g.block(x-9, y-11, 18, 14, cPaper, 1)
	pixels(g.C, x-7, y-9, []string{".xxxxx.", ".oxxxo.", "xxxxxxx", ".xxxxx.", ".x.x.x."}, map[byte]uint8{'x': px.Crab[3], 'o': px.Ink[1]})
}

// roomMap shows his house cut open, small.
func (w *World) roomMap(g *Game, x, y, wd, ht int) {
	c, h := g.C, w.here.House
	hx, hy := w.hero.Px()
	c.Box(x, y, wd, ht, px.Mix(px.Pal[px.Sea[5]]&0xFFFFFF, px.Pal[px.Wood[7]]&0xFFFFFF, 150))
	x0, x1, y0, y1 := 1<<20, 0, 1<<20, 0
	for _, q := range h.Cells {
		x0, x1, y0, y1 = min(x0, q.X), max(x1, q.X+q.W), min(y0, q.Y), max(y1, q.Y+q.H)
	}
	k := (wd - 12) * 256 / (x1 - x0) // 1/256
	ox, oy := x+6, y+ht-4-(y1-y0)*k>>8
	at := func(i, j int) (int, int) { return (ox + (i-x0)*k>>8) &^ 1, (oy + (j-y0)*k>>8) &^ 1 }
	for i := range 3 { // the roof
		c.Rect(ox-4+i*4, oy-4-i*2, wd-4-i*8, 2, px.Crab[3-i&1])
	}
	c.Rect(ox-2, oy-2, wd-8, ht-(oy-y), cEdge)
	for _, q := range h.Cells {
		a, b := at(q.X, q.Y)
		e, f := at(q.X+q.W, q.Y+q.H)
		e, f = e-2, f-2
		in := hx >= q.X-4 && hx < q.X+q.W+4 && hy >= q.Y && hy <= q.Y+q.H+4
		wall, floor := px.Pal[wallStyle(q.Wall)(11, 24, 60)]&0xFFFFFF, px.Pal[floorStyle(q.Floor)(9, 5)]&0xFFFFFF
		if q.Shut {
			wall, floor = px.Pal[px.Wood[3]]&0xFFFFFF, px.Pal[px.Wood[2]]&0xFFFFFF
		} else if !in {
			wall, floor = px.Mix(wall, px.Pal[px.Wood[2]]&0xFFFFFF, 110), px.Mix(floor, px.Pal[px.Wood[2]]&0xFFFFFF, 110)
		}
		c.Box(a, b, e-a, f-b, wall)
		c.Box(a, f-2, e-a, 2, floor)
		if in {
			for _, r := range [4][4]int{{a - 2, b - 2, e - a + 4, 2}, {a - 2, f, e - a + 4, 2}, {a - 2, b, 2, f - b}, {e, b, 2, f - b}} {
				c.Rect(r[0], r[1], r[2], r[3], px.Gold[5])
			}
		}
	}
	i, j := at(hx, hy)
	w.pin(g, clamp(i, x+10, x+wd-10), j-2)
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
	ready := map[string]int{}
	for _, p := range w.Plots { // what grows, and in gold what is ready
		if p.Crop == "" || p.Dead {
			continue
		}
		k := px.Leaf[4]
		if p.ripe() {
			k = px.Gold[4]
			ready[p.In]++
		}
		if p.In == "land" {
			x, y := w.bedPx(w.land, p.X, p.Y)
			c.Rect(x0+x*2/T8&^1, y0+(y-8)*2/T8&^1, 2, 2, k)
		}
	}
	at := func(x, y int) (int, int) { return x0 + x/T8*2, y0 + y/T8*2 }
	u.begin("atlas", on)
	hot, spot := "", [4]int{}
	var names []func()
	for _, l := range landmarks {
		p, ok := w.land.Spots[l.Spot]
		if !ok {
			continue
		}
		x, y := at(p[0], p[1])
		box := [4]int{x - 6, y - 6, 12, 12}
		q, drawn := w.signAt(p)
		if drawn {
			box = [4]int{x0 + q[0]*2, y0 + q[1]*2, q[2] * 2, q[3] * 2}
		}
		h, hit := u.Area(l.Spot, box[0]-2, box[1]-2, box[2]+4, box[3]+4)
		if h {
			hot, spot = l.Spot, box
		}
		if !drawn { // nothing stands there, so a dot shows the place
			c.Rect(x-2, y-2, 4, 4, cEdge)
			c.Rect(x-1, y-1, 2, 2, px.Gold[5])
		}
		if l.Big && !h { // written last, so that nothing covers it
			names = append(names, func() {
				s := l.Name.String()
				px.Text10.Outlined(c, x-px.Text10.Width(s)/2, y+4+l.Down*2, s, cInk, px.Wood[8])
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
			if s, ok := w.signAt(q); ok { // beside the door
				q = [2]int{(s[0] + s[2] + 1) * T8, (s[1] + s[3] - 1) * T8}
			}
			fx, fy = q[0], q[1]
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
	x, y := at(w.onLand()) // himself, on a piece of paper, because the roof of his house has the colour that he has
	w.pin(g, x, y)
	if w.feast != nil {
		if p, ok := w.land.Spots["stage"]; ok {
			x, y := at(p[0], p[1])
			g.iconAt("firework", x, y-16+px.Sin(g.T*5)*2>>14&^1, 1, px.Opt{})
		}
	}
	for _, f := range names {
		f()
	}
	for _, l := range landmarks {
		if l.Spot == hot {
			g.markBox(spot)
			x, y := spot[0]+spot[2]/2, spot[1]+spot[3]
			if l.Down > 0 {
				_, y = at(0, w.land.Spots[l.Spot][1])
				y += l.Down*2 - 6
			}
			s := l.Name.String()
			if n := ready[map[string]string{"farm": "land", "door:greenhouse": "greenhouse"}[hot]]; n > 0 {
				s += pick(": "+num(n)+" ready", "："+num(n)+" 棵可以收了")
			}
			n := px.Text12.Width(s) + 16
			bx, by := clamp(x-n/2, 4, W-n-4), y+10
			if by > H-30 || l.Down < 0 {
				by = spot[1] - 32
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
