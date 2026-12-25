package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The instruments over the world: a slim strip with his face, the three needs and the coins (top left), a small card with the hour, the
// map and the date (top right), the belt (below). The picture belongs to the world, so usually none of them is there: only the hour
// stands in the corner. Each comes when it is wanted: the belt when something else is taken from it, the strip when a need changes,
// all of them when the mouse goes to their edge of the window or H is pressed. Whoever likes them always there, or never, can say so.
// Everything can be clicked: under the mouse it lights up, and a slip beside it tells what it is in words and numbers, what a click
// does and which key does the same.

// Ways of showing the instruments: Settings.Hud.
const (
	hudSlim = iota
	hudFull
	hudNone
)

// The three groups of instruments.
const (
	gStrip = iota
	gCard
	gBelt
)

const (
	hudM      = 8 // distance from the edge of the window
	statH     = 28
	faceW     = 38        // of the strip belong to his face
	needX     = hudM + 44 // the needs begin here
	needW     = 50
	coinX     = needX + 3*needW
	dayW      = 96
	skyH      = 22
	mapH      = 44
	lineH     = 14
	dayH      = 2 + skyH + 2 + mapH + lineH + 2
	beltStep  = 38
	beltX     = W/2 - 4*beltStep + 3
	slipBelow = hudM + statH + 6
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
	case p.in[gStrip] > 200 && in(hudM, hudM, p.statW(), statH):
		switch {
		case x < needX:
			return "face"
		case x < coinX:
			return "need" + num((x-needX)/needW)
		}
		return "coins"
	case p.in[gCard] > 200 && in(W-hudM-dayW, hudM, dayW, dayH):
		if y < hudM+2+skyH || y > hudM+dayH-lineH-2 {
			return "sky"
		}
		return "map"
	case p.in[gBelt] > 200 && in(beltX-6, H-48, 8*beltStep+6, 48):
		if i := (x - beltX) / beltStep; x >= beltX && i < 8 && (x-beltX)%beltStep < 32 {
			return "belt" + num(i)
		}
		return "-"
	}
	return ""
}

// wants tells which instruments should be there at the moment.
func (p *play) wants(g *Game, w *World, on bool) (l [3]bool) {
	if on && g.In.Press(KPeek) {
		p.peek = 300 * b2i(p.peek == 0)
		g.Sound("tick")
	}
	p.peek = max(0, p.peek-1)
	for i := range p.wake {
		p.wake[i] = max(0, p.wake[i]-1)
	}
	if on && g.Set.Hud == hudSlim {
		if in := g.In; in.MIn && g.still < 200 { // the mouse at an edge, or already on what has come from there
			near := func(i, small, large int, d int) {
				if d < small || p.in[i] > 0 && d < large {
					p.wake[i] = max(p.wake[i], 14)
				}
			}
			if in.MX < p.statW()+20 {
				near(gStrip, 12, hudM+statH+12, in.MY)
			}
			if in.MX > W-hudM-dayW-16 {
				near(gCard, 28, hudM+dayH+12, in.MY)
			}
			if in.MX > beltX-24 && in.MX < beltX+8*beltStep+24 {
				near(gBelt, 10, 56, H-in.MY)
			}
		}
		if w.hotT > 0 {
			p.wake[gBelt] = max(p.wake[gBelt], 40)
		}
	}
	if w.auto && p.peek == 0 || w.hideHud > 0 || g.tilt != nil {
		return
	}
	for i := range l {
		l[i] = g.Set.Hud == hudFull || p.peek > 0 || g.Set.Hud == hudSlim && p.wake[i] > 0
	}
	return
}

func (p *play) statW() int { return coinX - hudM + 22 + px.Text12.Width(num(p.coin)) + 10 }

// over tells whether the mouse is on an instrument, and uses it.
func (p *play) over(g *Game, in *Input) bool {
	w := g.W
	p.hot, p.down = "", false
	if !in.MIn || w.talk != nil {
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
	if !on {
		p.hot = ""
	}
	want, off := p.wants(g, w, on), [3]int{}
	for i := range want {
		p.in[i] = clamp(p.in[i]+b2i(want[i])*44-22, 0, 256)
		k := 256 - p.in[i]
		off[i] = k * k >> 8 // it comes to rest softly
	}
	p.needs(w)
	if p.in[gStrip] > 0 {
		p.status(g, w, hudM-off[gStrip]*44>>8&^1)
	}
	if p.in[gCard] > 0 {
		p.today(g, w, W-hudM-dayW+off[gCard]*112>>8&^1)
	}
	if p.in[gBelt] > 0 {
		p.belt(g, w, H-42+off[gBelt]*50>>8&^1)
	}
	if g.Set.Hud == hudSlim && !w.auto && w.hideHud == 0 && g.tilt == nil {
		if p.in[gCard] < 100 {
			s := clockText(w.Clock.Min())
			px.Text12.Outlined(g.C, W-10-px.Text12.Width(s), 7, s, px.Wood[8], px.Ink[1])
		}
		if p.in[gStrip] < 100 {
			p.warn(g, w)
		}
	}
	if g.Set.Hud == hudNone && w.hotT > 0 && p.in[gBelt] == 0 && w.talk == nil { // what he has taken in his claw, over his head
		x, y := g.over(&w.hero.Actor)
		x, y = x-16, y-36
		if w.hero.pin == nil {
			y -= g.view.Len(24+w.hero.Z) * 2
		}
		g.block(x, y, 32, 32, px.Wood[2], 1)
		g.C.Rect(x+2, y+2, 28, 28, px.Wood[8])
		w.hotIcon(g, w.held(), x+2, y+2)
	}
	w.hotT = max(0, w.hotT-1)
	g.toastY = 8 + p.in[gStrip]*36>>8
	if p.in[gStrip] < 100 && min(w.Food, w.Rest, w.Fun) < 200 && g.Set.Hud == hudSlim {
		g.toastY = 38
	}
	if p.hot != "" && p.since > 8 {
		p.tell(g, w)
	}
}

// needs watches how he is: the strip comes when something has done him good.
func (p *play) needs(w *World) {
	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		if v > p.last[i]+12 && p.t > 10 {
			p.bump[i] = 24
			if v > p.last[i]+40 {
				p.wake[gStrip] = 150
			}
		}
		p.last[i] = v
		p.bump[i] = max(0, p.bump[i]-1)
	}
	if d := w.Coins - p.coin; d != 0 { // the number runs after the true one
		p.coin += sgn(d) * max(1, abs(d)/8)
	}
}

// warn shows a need that has become low, and nothing else.
func (p *play) warn(g *Game, w *World) {
	x := hudM
	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		if v >= 200 {
			continue
		}
		hop := abs(px.Sin(g.T*3)) * 3 >> 15 &^ 1
		g.plate(x, hudM, 58, 22, false)
		barIcon(g.C, i, x+6, hudM+4-hop)
		g.pill(x+26, hudM+7, 26, 8, v, px.Red[3], px.Red[2])
		x += 64
	}
}

// status: his face, the three needs, the coins.
func (p *play) status(g *Game, w *World, y int) {
	c, wd := g.C, p.statW()
	g.plate(hudM, y, wd, statH, p.hot == "face")
	lit := func(x, w int) { // the part under the mouse
		k := px.Wood[7]
		if p.down {
			k = px.Wood[6]
		}
		g.block(x, y+3, w, statH-6, k, 1)
	}
	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		x := needX + i*needW
		if p.hot == "need"+num(i) {
			lit(x, needW-2)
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
		barIcon(c, i, x+4, y+7-hop)
		g.pill(x+22, y+10, 26, 8, v, col, low)
	}
	if p.hot == "coins" {
		lit(coinX+2, wd-(coinX-hudM)-6)
	}
	pixels(c, coinX+4, y+7, []string{"..aaa..", ".abbba.", "abbcbba", "abbcbbd", "abbcbbd", ".abbbd.", "..ddd.."}, map[byte]uint8{'a': px.Gold[4], 'b': px.Gold[3], 'c': px.Gold[5], 'd': px.Gold[2]})
	px.Text12.Text(c, coinX+22, y+8, num(p.coin), cInk, -1)
	p.portrait(g, w, y)
}

// portrait is his face as it is at the moment, with whatever he wears on it. It opens the menu.
func (p *play) portrait(g *Game, w *World, y int) {
	c, x := g.C, hudM
	bg := px.Mix(g.view.Hour.top, g.view.Hour.mid, 128)
	c.Box(x+4, y+2, faceW-4, statH-4, bg)
	c.Box(x+2, y+4, faceW-2, statH-8, bg)
	edge := cEdge
	if p.hot == "face" {
		edge = px.Crab[3]
	}
	c.Rect(x+faceW, y+2, 2, statH-4, edge)
	open := c.Clip(x+2, y+2, faceW-2, statH-4)
	defer open()
	if m := w.hero.morph; m != nil {
		s := px.Get(morphs[m.ID].Sprite).At(g.T)
		q := *s
		q.AX, q.AY = s.W/2, s.H
		c.Draw(&q, x+20, y+24, px.Opt{Map: morphs[m.ID].Map})
	} else {
		pose := Pose{Side: w.hero.pose.Side / 3}
		pose.Eyes, pose.Mouth = w.moodFace()
		if g.T%200 < 7 {
			pose.Eyes = "blink"
		}
		dy := g.T / 34 & 1 * 2
		if p.hot == "face" && p.down {
			dy = 4
		}
		pic := g.faceDoll().Draw(&pose, &w.Wear, g.T)
		low := 42
		if w.Wear.Hat == "" { // without a hat his face is in the middle
			low = 38
		}
		c.Draw(pic, x+20, y+low+dy, px.Opt{W: pic.W * 2, H: pic.H * 2})
	}
	for _, q := range [2]int{y + 2, y + 24} { // its corners are round
		c.Rect(x+2, q, 2, 2, edge)
	}
}

// today: the sky of the moment with the hour in it, the map, the date.
func (p *play) today(g *Game, w *World, x int) {
	c, y := g.C, hudM
	hot := p.hot == "sky" || p.hot == "map"
	g.plate(x, y, dayW, dayH, hot)
	w.littleSky(g, x+2, y+2, dayW-4, skyH)
	s := clockText(w.Clock.Min())
	if g.T%80 > 60 {
		s = strings.Replace(s, ":", " ", 1)
	}
	bigDigits(c, x+8, y+6, s, px.Wood[8], cEdge)
	c.Rect(x+2, y+2+skyH, dayW-4, 2, cEdge)
	w.minimap(g, x+2, y+4+skyH, dayW-4, mapH)
	ly := y + 4 + skyH + mapH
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
	t := " " + num(w.airTo.Temp) + "°"
	a, b, e := px.Text10.Width(date), px.Text10.Width(name), px.Text10.Width(t)
	if a+b+e+6 > dayW-8 {
		t, e = "", 0
	}
	if a+b+6 > dayW-6 { // a long name stands alone
		date, a = "", -6
	}
	at := x + (dayW-a-b-e-6)/2
	px.Text10.Text(c, at, ly+1, date, cInk, -1)
	px.Text10.Text(c, at+a+6, ly+1, name, col, -1)
	px.Text10.Text(c, at+a+6+b, ly+1, t, cDim, -1)
	edge := cEdge
	if hot {
		edge = px.Crab[3]
	}
	for _, k := range [4][2]int{{x + 2, y + 2}, {x + dayW - 4, y + 2}, {x + 2, y + dayH - 4}, {x + dayW - 4, y + dayH - 4}} { // round corners
		c.Rect(k[0], k[1], 2, 2, edge)
	}
}

func (p *play) belt(g *Game, w *World, y int) {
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
		px.Text12.Outlined(c, W/2-px.Text12.Width(s)/2, y-26, s, px.Grey[7], cEdge)
	}
}

// tell writes the slip for the instrument under the mouse.
func (p *play) tell(g *Game, w *World) {
	left := W - hudM - dayW - 6
	switch id := p.hot; {
	case id == "face":
		n := w.Level*20 + 10
		g.slip(hudM, slipBelow, 1, w.Name+"  "+pick("Lv ", "等级 ")+num(w.Level)+pick("  ("+num(n-w.XP)+" to go)", "（还差 "+num(n-w.XP)+" 升级）"), pick("Click: menu", "点一下：打开菜单"), KMenu)
	case strings.HasPrefix(id, "need"):
		i := int(id[4] - '0')
		g.slip(needX+i*needW, slipBelow, 1, needNames[i].String()+"  "+num([3]int{w.Food, w.Rest, w.Fun}[i]/10)+"%", needActs[i].String(), KNone)
	case id == "coins":
		g.slip(coinX, slipBelow, 1, num(w.Coins)+pick(" coins", " 枚金币"), pick("Click: bag", "点一下：打开背包"), KBag)
	case id == "sky":
		s := pick("Tomorrow: ", "明天：") + weatherNames[planOf(w.Seed, w.Clock.Day()+1, w.seasonOf(w.Clock.Day()+1)).W].String()
		g.slip(left, hudM, -1, w.airTo.Name().String()+" "+num(w.airTo.Temp)+"°   "+s, pick("Click: calendar", "点一下：看日历"), KNone)
	case id == "map":
		g.slip(left, hudM+skyH, -1, w.whereName(), pick("Click: large map", "点一下：打开大地图"), KMap)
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
	min0, base, size, mid, reach := w.Clock.Min(), ht-4, 10, wd-16, 10 // it rises beside the figures of the clock
	if ht > 36 {
		size, mid, reach = 17, wd/2, wd/2-12
	}
	day := min0 > 330 && min0 < 1170
	a := (min0 - 330) * 128 / 840
	if !day {
		a = (min0 - 1170 + 1440) % 1440 * 128 / 600
	}
	sx, sy := x+(mid-px.Cos(a)*reach>>14)&^1, y+(base-px.Sin(a)*(base-10)>>14)&^1
	veil := clamp((q.Cloud-60)*2+q.Fog, 0, 230)
	phase := w.moonPhase()
	for j := -5; j <= 5; j++ {
		for i := -5; i <= 5; i++ {
			d := i*i + j*j
			switch {
			case d > size+8 || d > size && !day:
			case d > size: // its glow
				c.Glaze(sx+i*2, sy+j*2, 2, 2, px.Pal[px.Gold[6]]&0xFFFFFF, 80*(256-veil)>>8)
			case day:
				c.Box(sx+i*2, sy+j*2, 2, 2, px.Mix(px.Pal[px.Gold[5]]&0xFFFFFF, h.mid, veil))
			default:
				edge := px.Cos(phase*256/28) * isqrt((size+1)*256-j*j*256) >> 14 // where its light ends, 1/16
				lit := i*16 > edge
				if phase > 14 {
					lit = i*16 < -edge
				}
				k := 40
				if lit {
					k = 236
				}
				c.Box(sx+i*2, sy+j*2, 2, 2, px.Mix(px.Mix(h.top, px.RGB(255, 244, 216), k), h.mid, veil))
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
	cloud := px.Mix(px.Mix(white, h.mid, 60), px.RGB(89, 100, 120), clamp(q.Rain+q.Storm, 0, 200))
	if !day {
		cloud = px.Mix(h.mid, white, 46)
	}
	for i := range n {
		cx := x + (hash(i, 3, 9)%wide+t/(14+i*5))%wide&^1 - 36
		cy := y + i*7%(ht-12)&^1
		c.Box(cx, cy+6, 28, 4, cloud)
		c.Box(cx+4, cy+4, 20, 2, cloud)
		c.Box(cx+8, cy+2, 10, 2, cloud)
	}

	// hills
	far, near := px.Mix(h.low, px.Pal[px.Grass[3]]&0xFFFFFF, 150), px.Mix(h.low, px.Pal[px.Grass[1]]&0xFFFFFF, 210)
	dark := clamp(g.view.Dark, 0, 200)
	far, near = px.Mix(far, px.RGB(20, 26, 52), dark*3/4), px.Mix(near, px.RGB(20, 26, 52), dark)
	for i := 0; i < wd; i += 2 {
		k := (ht/6 + px.Sin(i*3+20)*ht/9>>14 + px.Sin(i*7)*2>>14) &^ 1
		c.Box(x+i, y+ht-k-2, 2, k+2, far)
		k = (ht/12 + px.Sin(i*4+150)*ht/12>>14) &^ 1
		c.Box(x+i, y+ht-k, 2, k, near)
	}

	// what falls
	many := wd * ht / 400
	for i := range q.Rain * many / 100 {
		a, b := (hash(i, 1, 7)+t)%wd&^1, (hash(i, 2, 7)+t*4)%(ht+4)&^1-4
		c.Glaze(x+a, y+b, 2, 4, px.RGB(196, 220, 244), 170)
	}
	for i := range q.Snow * many / 100 {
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
