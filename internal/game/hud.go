package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The instruments over the world: how he is (top left) and his coins, the hour, the date and the map (top right), the belt (below).
// Few things, large enough to be read at a glance, with room around each of them. Everything can be clicked: under the mouse it lights
// up, and a slip beside it tells what it is, what a click does and which key does the same.

const (
	hudM         = 10 // distance from the edge of the window
	statW, statH = 188, 80
	coinH        = 22
	dayW         = 132
	skyH, lineH  = 42, 22
	mapH         = 66
	dayH         = 2 + skyH + lineH + 2 + mapH + 2
	beltStep     = 38
	beltX        = W/2 - 4*beltStep + 3
)

// The three needs: what they are called, what a click does.
var needNames = [3]Tx{T("Food", "饱腹"), T("Rest", "精神"), T("Fun", "心情")}
var needActs = [3]Tx{T("Click: find him something to eat", "点一下：给他找点吃的"), T("Click: a little nap", "点一下：让他打个盹"), T("Click: dance", "点一下：让他跳个舞")}

// needArt: g leaf, a main colour, b light.
var needArt = [3]string{
	"...gg.. ..gaaa. .aaaaaa aabaaaa aaaaaaa aaaaaaa .aaaaa.",
	"..aaa.. .aa.... aa..... aa..... aaa...a .aaaaaa ..aaaa.",
	".aa.aa. abaaaaa aaaaaaa aaaaaaa .aaaaa. ..aaa.. ...a...",
}

// needCols: colour of the bar, its lower edge, the light in the icon.
func needCols(i int) (bar, low, light uint8) {
	switch i {
	case 0:
		return px.Orange[3], px.Orange[2], px.Orange[5]
	case 1:
		return px.Sea[4], px.Sea[3], px.Sea[6]
	}
	return px.Pink[3], px.Pink[2], px.Pink[4]
}

// barIcon draws the sign of a need, 14 x 14.
func barIcon(c *px.Canvas, i, x, y int) {
	bar, low, light := needCols(i)
	if i == 0 {
		low = bar
	}
	pixels(c, x, y, strings.Fields(needArt[i]), map[byte]uint8{'g': px.Green[4], 'a': low, 'b': light})
}

// pixels draws a small picture that is written with letters, two screen pixels for each.
func pixels(c *px.Canvas, x, y int, rows []string, key map[byte]uint8) {
	for j, r := range rows {
		for i := range len(r) {
			if k, ok := key[r[i]]; ok {
				c.Rect(x+i*2, y+j*2, 2, 2, k)
			}
		}
	}
}

// pill is a bar with round ends that is filled to n of 1000.
func (g *Game) pill(x, y, w, h, n int, col, low uint8) {
	c := g.C
	c.Rect(x+2, y, w-4, h, px.Wood[6])
	c.Rect(x, y+2, w, h-4, px.Wood[6])
	v := max(6, w*clamp(n, 0, 1000)/1000&^1)
	if n <= 0 {
		return
	}
	c.Rect(x+2, y, v-4, h, col)
	c.Rect(x, y+2, v, h-4, col)
	c.Rect(x+2, y+h-2, v-4, 2, low)
}

// plate is a card with round corners and a soft shadow; hot: the mouse is over it.
func (g *Game) plate(x, y, w, h int, hot bool) {
	c := g.C
	c.Glaze(x+4, y+h, w-6, 2, px.RGB(20, 16, 40), 80)
	c.Glaze(x+w, y+4, 2, h-4, px.RGB(20, 16, 40), 80)
	edge := cEdge
	if hot {
		edge = px.Crab[3]
	}
	c.Rect(x+4, y, w-8, h, edge)
	c.Rect(x+2, y+2, w-4, h-4, edge)
	c.Rect(x, y+4, w, h-8, edge)
	c.Rect(x+4, y+2, w-8, h-4, cPaper)
	c.Rect(x+2, y+4, w-4, h-8, cPaper)
}

// slip tells what something is and what a click does. at: -1 it ends at x, 0 x is its middle, 1 it begins there.
func (g *Game) slip(x, y, at int, head, act string, key Btn) {
	c := g.C
	kw := 0
	if key != KNone {
		kw = capWidth(g.keyName(key)) + 8
	}
	w := max(px.Text12.Width(head), px.Text12.Width(act)+kw) + 20
	h := 24
	if act != "" {
		h = 44
	}
	switch at {
	case -1:
		x -= w
	case 0:
		x -= w / 2
	}
	x, y = clamp(x, 4, W-w-4)&^1, clamp(y, 4, H-h-4)&^1
	c.Rect(x+2, y, w-4, h, px.Ink[2])
	c.Rect(x, y+2, w, h-4, px.Ink[2])
	px.Text12.Text(c, x+10, y+5, head, px.Wood[8], -1)
	if act != "" {
		px.Text12.Text(c, x+10, y+25, act, px.Wood[6], -1)
		if kw > 0 {
			g.keyCap(x+w-kw-2, y+23, g.keyName(key), false)
		}
	}
}

// ---- what the mouse is over

// hudAt names the instrument at a point: face, need0..2, coins, sky, map, belt0..7; "-" is a card with nothing to click.
func (p *play) hudAt(w *World, x, y int) string {
	in := func(a, b, wd, ht int) bool { return x >= a && y >= b && x < a+wd && y < b+ht }
	switch {
	case in(hudM, hudM, statW, statH):
		if x < hudM+74 {
			return "face"
		}
		return "need" + num(clamp((y-hudM-6)/23, 0, 2))
	case in(hudM, hudM+statH+8, p.coinW(), coinH):
		return "coins"
	case in(W-hudM-dayW, hudM, dayW, dayH):
		if y < hudM+2+skyH+lineH {
			return "sky"
		}
		return "map"
	case in(beltX-6, H-48, 8*beltStep+6, 48):
		if i := (x - beltX) / beltStep; x >= beltX && i < 8 && (x-beltX)%beltStep < 32 {
			return "belt" + num(i)
		}
		return "-"
	}
	return ""
}

func (p *play) coinW() int { return px.Text12.Width(num(p.coin)) + 38 }

// over tells whether the mouse is on an instrument, and uses it.
func (p *play) over(g *Game, in *Input) bool {
	w := g.W
	p.hot, p.down = "", false
	if !in.MIn || p.hud < 200 || w.talk != nil {
		return false
	}
	was := p.was
	p.hot = p.hudAt(w, in.MX, in.MY)
	if p.was = p.hot; p.hot == "" {
		return false
	}
	if p.hot == "-" {
		return true
	}
	if p.hot != was {
		p.since = 0
	}
	p.since++
	p.down = in.MHeld&1 != 0
	g.ui.point = true
	if in.MHit&1 != 0 {
		p.use(g, w, p.hot)
	}
	return true
}

// use does what an instrument is for.
func (p *play) use(g *Game, w *World, id string) {
	page := func(name string, tab int) {
		c := newComputer(g, name).(*computer)
		if name == "bag" {
			c.tab["bag"] = tab
		}
		g.Push(c)
		g.Sound("tab")
	}
	switch id {
	case "face":
		page("", 0)
	case "need0":
		page("bag", 1)
	case "need1":
		w.atOnce("nap", []string{"nap"}, func(int) { w.feel(0, 4, 0) })
	case "need2":
		w.atOnce("dance", []string{"dance", "dance2", "disco", "moonwalk"}, func(i int) {
			w.feel(-1, -2, 9)
			w.fly(&w.hero.Actor, "note")
		})
	case "coins":
		page("bag", 0)
	case "sky":
		page("calendar", 0)
	case "map":
		g.Push(newAtlas(g))
		g.Sound("page")
	default:
		if i := int(id[len(id)-1] - '0'); i >= 0 && i < 8 {
			w.HotAt, w.hotT = i, 90
			g.Sound("tick")
		}
	}
}

// atOnce lets him do a small thing where he stands.
func (w *World) atOnce(verb string, clips []string, f func(i int)) {
	h := &w.hero.Actor
	if h.busy() && !h.soft || h.Place.ladderAt(h.Px()) != nil || w.hero.wade > 0 || w.hero.morph != nil {
		w.g.Sound("no")
		return
	}
	w.g.Sound("ok")
	clip := One(w.rnd, clips)
	w.run(h, true, func(s *S) {
		s.A.Dir = Front
		s.spend(verb, clip, 600, 60, f)
	})
}

// ---- the cards

func (p *play) instruments(g *Game, w *World, on bool) {
	off := (256 - p.hud) * 100 / 256 &^ 1
	if !on {
		p.hot = ""
	}
	p.status(g, w, hudM-off)
	p.today(g, w, W-hudM-dayW+off*3/2)
	p.belt(g, w, H-42+off, on)
	if p.hot != "" && p.since > 8 {
		p.tell(g, w)
	}
}

// status: his face, the three needs, the coins.
func (p *play) status(g *Game, w *World, y int) {
	c, x := g.C, hudM
	g.plate(x, y, statW, statH, false)
	p.portrait(g, w, x+10, y+10, p.hot == "face")
	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		if v > p.last[i]+12 && p.t > 10 {
			p.bump[i] = 24
		}
		p.last[i] = v
		if p.bump[i] > 0 {
			p.bump[i]--
		}
		row := y + 6 + i*23
		if p.hot == "need"+num(i) {
			k := px.Wood[7]
			if p.down {
				k = px.Wood[6]
			}
			g.block(x+76, row, statW-84, 22, k, 1)
		}
		col, low, _ := needCols(i)
		hop := 0
		if v < 200 {
			if hop = abs(px.Sin(g.T*4)) * 5 >> 15 &^ 1; g.T/20&1 == 0 {
				col, low = px.Red[3], px.Red[2]
			}
		}
		if p.bump[i]/4&1 == 1 {
			col, low = px.Gold[5], px.Gold[4]
		}
		barIcon(c, i, x+82, row+4-hop)
		g.pill(x+104, row+6, 72, 10, v, col, low)
	}
	if d := w.Coins - p.coin; d != 0 { // the number runs after the true one
		p.coin += sgn(d) * max(1, abs(d)/8)
	}
	y += statH + 8
	hot := p.hot == "coins"
	g.plate(x, y, p.coinW(), coinH, hot)
	g.iconAt("coin", x+15, y+11, 1, px.Opt{})
	px.Text12.Text(c, x+28, y+5, num(p.coin), cInk, -1)
}

// portrait shows him in his clothes before the sky of the hour, 60 x 60.
func (p *play) portrait(g *Game, w *World, x, y int, hot bool) {
	c, h := g.C, &g.view.Hour
	edge := cEdge
	if hot {
		edge = px.Crab[3]
	}
	if hot && p.down {
		y += 2
	}
	g.block(x, y, 60, 60, edge, 1)
	for j := 0; j < 56; j += 2 {
		c.Box(x+2, y+2+j, 56, 2, px.Mix(h.top, h.mid, j*256/56))
	}
	c.Box(x+2, y+46, 56, 12, px.Mix(h.low, px.Pal[px.Green[2]]&0xFFFFFF, 190))
	c.Box(x+2, y+46, 56, 2, px.Mix(h.low, px.Pal[px.Green[4]]&0xFFFFFF, 190))
	open := c.Clip(x+2, y+2, 56, 56)
	defer open()
	if m := w.hero.morph; m != nil {
		s := px.Get(morphs[m.ID].Sprite).At(g.T)
		q := *s
		q.AX, q.AY = s.W/2, s.H
		n := 2
		if s.H > 26 || s.W > 28 {
			n = 1
		}
		c.Draw(&q, x+30, y+54, px.Opt{W: s.W * n, H: s.H * n, Map: morphs[m.ID].Map})
		return
	}
	pose := Pose{Side: w.hero.pose.Side / 2}
	pose.Eyes, pose.Mouth = w.moodFace()
	if g.T%200 < 7 {
		pose.Eyes = "blink"
	}
	if g.T/34&1 == 1 {
		pose.H = 1
	}
	pic := g.faceDoll().Draw(&pose, &w.Wear, g.T)
	_, top, _, _ := pic.Bounds()
	foot := y + 52 + clamp((pic.AY-top)*2-46, 0, 14) // rather his feet than his hat go out of the picture
	c.Draw(pic, x+30, foot, px.Opt{W: pic.W * 2, H: pic.H * 2})
}

// today: a small window with the sky and the hour in it, the date, the map.
func (p *play) today(g *Game, w *World, x int) {
	c, y := g.C, hudM
	g.plate(x, y, dayW, dayH, p.hot == "sky" || p.hot == "map")
	w.littleSky(g, x+2, y+2, dayW-4, skyH)
	s := clockText(w.Clock.Min())
	if g.T/30&1 == 1 {
		s = strings.Replace(s, ":", " ", 1)
	}
	bigDigits(c, x+12, y+12, s, px.Wood[8], cEdge)
	ly := y + 2 + skyH
	fill := cPaper
	if p.hot == "sky" {
		fill = px.Wood[7]
	}
	c.Rect(x+2, ly, dayW-4, lineH, fill)
	d := w.Clock.Wall()
	date, name, col := d.String(), weekdays[d.Wd].String(), cDim
	if f := w.feastOf(w.Clock.Today()); f != nil {
		name, col = f.Name.String(), px.Crab[1]
	}
	px.Text12.Text(c, x+10, ly+5, date, cInk, -1)
	at := x + 10 + px.Text12.Width(date) + 8
	px.Text12.Text(c, at, ly+5, name, col, -1)
	if t := num(w.airTo.Temp) + "°"; at+px.Text12.Width(name)+px.Text12.Width(t)+6 < x+dayW-10 {
		px.Text12.Right(c, x+dayW-10, ly+5, t, cDim)
	}
	c.Rect(x+2, ly+lineH, dayW-4, 2, cEdge)
	w.minimap(g, x+2, ly+lineH+2, dayW-4, mapH)
	for _, k := range [4][2]int{{x + 2, y + 2}, {x + dayW - 4, y + 2}, {x + 2, y + dayH - 4}, {x + dayW - 4, y + dayH - 4}} { // round corners
		edge := cEdge
		if p.hot == "sky" || p.hot == "map" {
			edge = px.Crab[3]
		}
		c.Rect(k[0], k[1], 2, 2, edge)
	}
}

func (p *play) belt(g *Game, w *World, y int, on bool) {
	c := g.C
	for i, id := range w.Hot {
		sx := beltX + i*beltStep
		chosen, hot := i == w.HotAt, p.hot == "belt"+num(i)
		edge, fill, sy := px.Wood[2], px.Wood[6], y
		if hot {
			edge, fill = px.Crab[2], px.Wood[7]
		}
		if chosen {
			edge, fill, sy = px.Crab[3], px.Wood[8], y-4
		}
		if hot && p.down {
			sy += 2
		}
		c.Glaze(sx+2, sy+32, 28, 2, px.RGB(20, 16, 40), 90)
		g.block(sx, sy, 32, 32, edge, 1)
		c.Rect(sx+2, sy+2, 28, 28, fill)
		w.hotIcon(g, id, sx+2, sy+2)
	}
	if s := w.heldName(); s != "" && w.hotT > 0 {
		w.hotT--
		px.Text12.Outlined(c, W/2-px.Text12.Width(s)/2, y-26, s, px.Grey[7], cEdge)
	} else if n := w.near; n != nil && n.hint != "" && !w.hero.busy() && w.talk == nil && g.Set.Hints && on {
		g.keyHint(W/2, y-28, g.keyName(KA), n.hint)
	}
	if w.hero.busy() && w.hero.soft && w.talk == nil && w.hero.labelT == 0 && w.hero.set != "" && w.hero.moved == 0 && g.Set.Hints {
		g.keyHint(W/2, y-28, pick("WASD", "方向键"), pick("get up", "起来"))
	}
}

// tell writes the slip for the instrument under the mouse.
func (p *play) tell(g *Game, w *World) {
	below := hudM + statH + 4
	switch id := p.hot; {
	case id == "face":
		n := w.Level*20 + 10
		g.slip(hudM, below, 1, w.Name+"  "+pick("Lv ", "等级 ")+num(w.Level)+pick("  ("+num(n-w.XP)+" to go)", "（还差 "+num(n-w.XP)+" 升级）"), pick("Click: menu", "点一下：打开菜单"), KMenu)
	case strings.HasPrefix(id, "need"):
		i := int(id[4] - '0')
		g.slip(hudM+76, below, 1, needNames[i].String()+"  "+num([3]int{w.Food, w.Rest, w.Fun}[i]/10)+"%", needActs[i].String(), KNone)
	case id == "coins":
		g.slip(hudM+p.coinW()+6, hudM+statH+8, 1, num(w.Coins)+pick(" coins", " 枚金币"), pick("Click: bag", "点一下：打开背包"), KBag)
	case id == "sky":
		s := pick("Tomorrow: ", "明天：") + weatherNames[planOf(w.Seed, w.Clock.Day()+1, w.seasonOf(w.Clock.Day()+1)).W].String()
		g.slip(W-hudM-dayW-8, hudM, -1, w.airTo.Name().String()+" "+num(w.airTo.Temp)+"°   "+s, pick("Click: calendar", "点一下：看日历"), KNone)
	case id == "map":
		g.slip(W-hudM-dayW-8, hudM+skyH+lineH+4, -1, w.whereName(), pick("Click: large map", "点一下：打开大地图"), KMap)
	case strings.HasPrefix(id, "belt"):
		i := int(id[4] - '0')
		if s := w.beltName(w.Hot[i]); s != "" {
			g.slip(beltX+i*beltStep+16, H-42-34, 0, num(i+1)+"  "+s, "", KNone)
		}
	}
}

// ---- figures of the clock

var figures = [10]string{
	".###. ##.## ##.## ##.## ##.## ##.## .###.", "..##. .###. ..##. ..##. ..##. ..##. .####", ".###. ##.## ...## ..##. .##.. ##... #####", ".###. ##.## ...## ..##. ...## ##.## .###.",
	"...## ..### .#.## ##.## ##### ...## ...##", "##### ##... ####. ...## ...## ##.## .###.", ".###. ##... ####. ##.## ##.## ##.## .###.", "##### ...## ...## ..##. ..##. .##.. .##..",
	".###. ##.## ##.## .###. ##.## ##.## .###.", ".###. ##.## ##.## ##.## .#### ...## .###.",
}

// bigDigits writes a time like 18:05 in figures of 10 x 14 with a border, so it can be read before every sky.
func bigDigits(c *px.Canvas, x, y int, s string, col, edge uint8) {
	line := func(dx, dy int, k uint8) {
		at := x + dx
		for i := range len(s) {
			switch ch := s[i]; {
			case ch >= '0' && ch <= '9':
				pixels(c, at, y+dy, strings.Fields(figures[ch-'0']), map[byte]uint8{'#': k})
				at += 12
			case ch == ':':
				c.Rect(at, y+dy+2, 4, 4, k)
				c.Rect(at, y+dy+8, 4, 4, k)
				at += 6
			default:
				at += 6
			}
		}
	}
	for _, d := range [4][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}} {
		line(d[0], d[1], edge)
	}
	line(0, 0, col)
}

// ---- the sky of the moment, seen through a small window

func (w *World) littleSky(g *Game, x, y, wd, ht int) {
	c, h, q, t := g.C, &g.view.Hour, w.nowAir(), w.T
	open := c.Clip(x, y, wd, ht)
	defer open()
	white := uint32(0xFFFFFF)
	for j := 0; j < ht; j += 2 {
		k := j * 512 / ht
		col := px.Mix(h.top, h.mid, min(k, 256))
		if k > 256 {
			col = px.Mix(h.mid, h.low, k-256)
		}
		c.Box(x, y+j, wd, 2, col)
	}
	if h.stars > 40 {
		for i := range 16 {
			a, b := hash(i, 1, 90)%wd&^1, hash(i, 2, 90)%(ht-14)&^1
			if (t/24+i*5)%9 != 0 {
				c.Box(x+a, y+b, 2, 2, px.Mix(h.top, white, min(h.stars, 200)*(120+i*13%130)>>8))
			}
		}
	}

	// sun or moon on its way from the left to the right
	min0, base := w.Clock.Min(), ht-8
	day := min0 > 330 && min0 < 1170
	a, reach := (min0-330)*128/840, wd/2-14
	if !day {
		a = (min0 - 1170 + 1440) % 1440 * 128 / 600
	}
	sx, sy := x+(wd/2-px.Cos(a)*reach>>14)&^1, y+(base-px.Sin(a)*(base-14)>>14)&^1
	veil := clamp((q.Cloud-60)*2+q.Fog, 0, 230)
	phase := w.moonPhase()
	for j := -5; j <= 5; j++ {
		for i := -5; i <= 5; i++ {
			d := i*i + j*j
			switch {
			case d > 26 || d > 17 && !day:
			case d > 17: // its glow
				c.Glaze(sx+i*2, sy+j*2, 2, 2, px.Pal[px.Gold[6]]&0xFFFFFF, 80*(256-veil)>>8)
			case day:
				c.Box(sx+i*2, sy+j*2, 2, 2, px.Mix(px.Pal[px.Gold[5]]&0xFFFFFF, h.mid, veil))
			default:
				edge := px.Cos(phase*256/28) * isqrt(18*256-j*j*256) >> 14 // where its light ends, 1/16
				lit := i*16 > edge
				if phase > 14 {
					lit = i*16 < -edge
				}
				k := 40
				if lit {
					k = 236
				}
				c.Box(sx+i*2, sy+j*2, 2, 2, px.Mix(px.Mix(h.top, 0xFFF4D8, k), h.mid, veil))
			}
		}
	}
	if q.Bow > 40 {
		for i := 0; i < wd; i += 2 {
			for k, col := range [4]uint8{px.Red[4], px.Gold[4], px.Green[5], px.Blue[5]} {
				r := 54 - k*2
				if d := i - wd*3/5; abs(d) < r {
					c.Glaze(x+i, y+(ht+18-isqrt(r*r-d*d))&^1, 2, 2, px.Pal[col]&0xFFFFFF, min(q.Bow, 180))
				}
			}
		}
	}

	// clouds
	n, wide := clamp((q.Cloud+24)/42, 0, 6), wd+44
	cloud := px.Mix(px.Mix(white, h.mid, 60), 0x596478, clamp(q.Rain+q.Storm, 0, 200))
	if !day {
		cloud = px.Mix(h.mid, white, 46)
	}
	for i := range n {
		cx := x + (hash(i, 3, 9)%wide+t/(14+i*5))%wide&^1 - 36
		cy := y + 4 + i*7%16&^1
		c.Box(cx, cy+6, 32, 4, cloud)
		c.Box(cx+4, cy+4, 24, 2, cloud)
		c.Box(cx+8, cy, 12, 4, cloud)
	}

	// hills
	far, near := px.Mix(h.low, px.Pal[px.Grass[3]]&0xFFFFFF, 150), px.Mix(h.low, px.Pal[px.Grass[1]]&0xFFFFFF, 210)
	dark := clamp(g.view.Dark, 0, 200)
	far, near = px.Mix(far, 0x141A34, dark*3/4), px.Mix(near, 0x141A34, dark)
	for i := 0; i < wd; i += 2 {
		k := (8 + px.Sin(i*3+20)*5>>14 + px.Sin(i*7)*2>>14) &^ 1
		c.Box(x+i, y+ht-k-4, 2, k+4, far)
		k = (4 + px.Sin(i*4+150)*4>>14) &^ 1
		c.Box(x+i, y+ht-k, 2, k, near)
	}

	// what falls
	for i := range q.Rain / 9 {
		a, b := (hash(i, 1, 7)+t)%wd&^1, (hash(i, 2, 7)+t*4)%(ht+4)&^1-4
		c.Glaze(x+a, y+b, 2, 4, 0xC4DCF4, 170)
	}
	for i := range q.Snow / 9 {
		a, b := (hash(i, 1, 8)+px.Sin(t+i*40)*7>>14+wd)%wd&^1, (hash(i, 2, 8)+t*(3+i%3)/8)%ht&^1
		c.Rect(x+a, y+b, 2, 2, px.Grey[7])
	}
	if q.Fog > 30 {
		for j := 0; j < ht; j += 2 {
			k := 90 + px.Sin(j*9+t/3)*40>>14
			c.Glaze(x, y+j, wd, 2, px.Mix(h.low, white, 90), min(q.Fog, 220)*k>>7)
		}
	}
	if q.Storm > 0 && w.bolt < 10 && g.Set.Shake {
		c.Glaze(x, y, wd, ht, white, 140-w.bolt*12)
	}
}

// moonPhase: 0 new, 14 full; the true moon if the clock is the true one.
func (w *World) moonPhase() int {
	if w.Clock.Own {
		return int((w.Clock.Civ/1440 + 7) % 28)
	}
	return int((w.Clock.Civ/1440 - 6) * 2800 / 2953 % 28)
}
