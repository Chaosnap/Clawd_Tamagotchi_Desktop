package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// play is the screen on which the world goes on.
type play struct {
	hud  int // 0..256: how far the instruments have come in
	bump [3]int
	last [3]int
	coin int // the number that is shown runs after the true one
	face string
	t    int
}

// Run lets the world go on and paints it with its instruments.
func (p *play) Run(g *Game, on bool) {
	w := g.W
	if w == nil {
		return
	}
	p.t++
	busy := false
	if on {
		in := *g.In
		if p.over(g, &in) {
			in.MIn, in.MHit, in.MHeld = false, 0, 0
		}
		if g.tilt == nil {
			w.control(&in)
		}
		w.tick()
		w.camera()
		if g.W != w || g.Top() != Screen(p) {
			busy = true
		}
	}
	g.paintWorld(w)
	if g.tilt != nil {
		g.drawTilt()
	}
	w.overlay(g, busy)
	want := 256
	if w.auto || w.hideHud > 0 || g.tilt != nil {
		want = 0
	}
	p.hud += sgn(want-p.hud) * min(abs(want-p.hud), 14)
	if p.hud > 0 {
		p.instruments(g, w, on)
	}
	if p.hud < 256 {
		p.quiet(g, w)
	}
	if w.talk != nil {
		w.runTalk(g, on)
	}
	if !on || g.wipe != nil || g.tilt != nil || g.Top() != Screen(p) || w.talk != nil {
		return
	}
	in := g.In
	switch {
	case in.Press(KMenu) || in.Press(KB) && !w.hero.busy():
		if w.auto {
			w.takeOver()
			break
		}
		g.Push(newComputer(g, ""))
		g.Sound("tab")
	case in.Press(KBag):
		g.Push(newComputer(g, "bag"))
		g.Sound("tab")
	case in.Press(KMap):
		g.Push(newAtlas(g))
		g.Sound("page")
	}
}

// paintWorld draws what the camera sees; to save power every second picture can be the one before.
func (g *Game) paintWorld(w *World) {
	g.view.Fancy = !g.Set.Simple
	if !g.Set.Calm || g.tilt != nil {
		w.paint(g.C)
		return
	}
	if g.back == nil {
		g.back = px.NewCanvas(W, H)
	}
	if g.T-g.backAt == 1 {
		copy(g.C.P, g.back.P)
		return
	}
	w.paint(g.C)
	copy(g.back.P, g.C.P)
	g.backAt = g.T
}

// over tells whether the mouse is on an instrument, and uses it.
func (p *play) over(g *Game, in *Input) bool {
	w := g.W
	if !in.MIn || p.hud < 200 || w.talk != nil {
		return false
	}
	hit := in.MHit&1 != 0
	switch x, y := in.MX, in.MY; {
	case x < 176 && y < 66:
		if hit {
			g.Push(newComputer(g, ""))
			g.Sound("tab")
		}
	case x > W-122 && y < 122:
		if hit {
			if y > 40 {
				g.Push(newAtlas(g))
				g.Sound("page")
			} else {
				g.Push(newComputer(g, "calendar"))
				g.Sound("tab")
			}
		}
	case y > H-44 && x > W/2-140 && x < W/2+140:
		if hit {
			if i := (x - W/2 + 136) / 34; i >= 0 && i < 8 {
				w.HotAt = i
				g.Sound("tick")
			}
		}
	default:
		return false
	}
	return true
}

// camera follows him; he stays exactly in his place on the screen while he walks, so that nothing trembles.
func (w *World) camera() {
	h := w.hero
	hx, hy := h.Px()
	up := 10
	if w.here.Side() != nil {
		up = 28
	}
	if w.camAt == w.here { // when a script puts him somewhere else, the picture does not jump
		if d := hx - w.camWas[0]; abs(d) > 5 {
			w.lead[0] -= d
		}
		if d := hy - w.camWas[1]; abs(d) > 5 {
			w.lead[1] -= d
		}
	} else {
		w.lead = [2]int{}
	}
	w.camAt, w.camWas = w.here, [2]int{hx, hy}
	tx, ty := 0, 0
	if h.moved > 0 && w.steered() {
		switch h.Dir {
		case Right:
			tx = 14
		case Left:
			tx = -14
		case Away:
			ty = -8
		default:
			ty = 8
		}
	}
	if w.camTo != nil {
		tx, ty = w.camTo[0]-hx, w.camTo[1]-hy+up
	}
	if f := w.talkingTo; f != nil && f.Place == w.here {
		fx, fy := f.Px()
		tx, ty = (fx-hx)/2, (fy-hy)/2+16
	}
	for i, t := range [2]int{tx, ty} {
		d := t - w.lead[i]
		switch {
		case abs(d) > 24:
			w.lead[i] += sgn(d) * (abs(d) / 12)
		case w.T%3 == 0:
			w.lead[i] += sgn(d)
		}
	}
	w.camX, w.camY = hx+w.lead[0], hy-up+w.lead[1]
}

// ---- instruments

// moodFace is his expression for the small camera at the top left.
func (w *World) moodFace() (eyes, mouth string) {
	h := w.hero
	if h.pose.Eyes != "" && h.pose.Eyes != "open" {
		return h.pose.Eyes, h.pose.Mouth
	}
	switch {
	case w.Food < 100:
		return "sad", "drool"
	case w.Rest < 100:
		return "tired", ""
	case w.Rest < 220:
		return "half", ""
	case w.Fun < 150:
		return "blank", ""
	case w.Fun > 800:
		return "happy", ""
	}
	return "", ""
}

func (p *play) instruments(g *Game, w *World, on bool) {
	c := g.C
	off := (256 - p.hud) * 80 / 256 &^ 1

	// his face and how he is
	y := 8 - off
	g.box(8, y, 56, 56, px.Wood[5])
	h := &g.view.Hour
	for j := 0; j < 52; j += 2 { // the sky of the hour behind him
		c.Box(10, y+2+j, 52, 2, px.Mix(px.Mix(h.top, h.mid, j*5), 0xFFFFFF, 40))
	}
	c.X0, c.Y0, c.X1, c.Y1 = 10, max(0, y+2), 62, max(0, y+54)
	if w.hero.morph != nil {
		s := px.Get(morphs[w.hero.morph.ID].Sprite).At(g.T)
		q := *s
		q.AX, q.AY = s.W/2, s.H
		n := 2
		if s.H > 26 {
			n = 1
		}
		c.Draw(&q, 36, y+54, px.Opt{W: s.W * n, H: s.H * n, Map: morphs[w.hero.morph.ID].Map})
	} else {
		pose := Pose{Side: w.hero.pose.Side / 2}
		pose.Eyes, pose.Mouth = w.moodFace()
		if g.T%200 < 7 {
			pose.Eyes = "blink"
		}
		bob := 0
		if g.T/34&1 == 1 {
			pose.H = 1
		}
		pic := g.faceDoll().Draw(&pose, &w.Wear, g.T)
		c.Draw(pic, 36, y+58+bob, px.Opt{W: pic.W * 2, H: pic.H * 2})
	}
	c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
	// level
	lv := num(w.Level)
	n := px.Text10.Width(lv) + 8
	c.Rect(62-n, y+42, n, 14, cEdge)
	c.Rect(62-n, y+44, n-2, 10, px.Crab[3])
	px.Text10.Text(c, 65-n, y+43, lv, px.Grey[7], -1)

	for i, v := range [3]int{w.Food, w.Rest, w.Fun} {
		if v > p.last[i]+12 && p.t > 10 {
			p.bump[i] = 24
		}
		p.last[i] = v
		if p.bump[i] > 0 {
			p.bump[i]--
		}
		by := y + 2 + i*16
		col := [3]uint8{px.Orange[3], px.Mint[2], px.Pink[2]}[i]
		low := v < 200 && g.T/16&1 == 0
		if low {
			col = px.Red[3]
		}
		c.Rect(70, by, 88, 12, cEdge)
		c.Rect(72, by+2, 84, 8, px.Wood[4])
		c.Rect(72, by+2, 84*v/1000&^1, 8, col)
		c.Rect(72, by+2, 84*v/1000&^1, 2, px.Lighter[col])
		if p.bump[i] > 0 && p.bump[i]/3&1 == 1 {
			c.Rect(72, by+2, 84*v/1000&^1, 8, px.Grey[7])
		}
		barIcon(c, i, 66, by-1)
	}
	// coins
	if d := w.Coins - p.coin; d != 0 {
		p.coin += sgn(d) * max(1, abs(d)/8)
	}
	s := num(p.coin)
	g.iconAt("coin", 76, y+55, 1, px.Opt{})
	px.Text12.Outlined(c, 88, y+48, s, px.Gold[5], px.Ink[1])

	// clock and map
	x := W - 8 - 112 + off*3/2
	g.box(x, 8, 112, 112, cPaper)
	d := w.Clock.Today()
	px.Text12.Text(c, x+8, 12, d.String(), cInk, -1)
	px.Text10.Right(c, x+104, 14, weekdays[d.Wd].String(), cDim)
	px.Text12.Text(c, x+8, 27, clockText(w.Clock.Min()), px.Crab[2], -1)
	weatherIcon(c, x+88, 27, w.weather(), w.Clock.Min(), g.T)
	px.Text10.Right(c, x+84, 29, w.airTo.Name().String()+" "+num(w.airTo.Temp)+"°", cDim)
	w.minimap(g, x+4, 46, 104, 70)

	// belt
	by := H - 40 + off
	c.Glaze(W/2-140, by-2, 280, 40, px.RGB(24, 18, 40), 110)
	for i, id := range w.Hot {
		sx := W/2 - 136 + i*34
		on := i == w.HotAt
		edge, fill := px.Wood[3], px.Wood[6]
		sy := by
		if on {
			edge, fill, sy = px.Crab[3], px.Wood[8], by-4
		}
		c.Rect(sx+2, sy, 28, 32, edge)
		c.Rect(sx, sy+2, 32, 28, edge)
		c.Rect(sx+2, sy+2, 28, 28, fill)
		w.hotIcon(g, id, sx+2, sy+2)
		px.Text10.Outlined(c, sx+3, sy+1, num(i+1), px.Grey[6], cEdge)
	}
	if s := w.heldName(); s != "" && w.hotT > 0 {
		w.hotT--
		px.Text12.Outlined(c, W/2-px.Text12.Width(s)/2, by-24, s, px.Grey[7], cEdge)
	} else if n := w.near; n != nil && n.hint != "" && !w.hero.busy() && w.talk == nil && g.Set.Hints && on {
		g.keyHint(W/2, by-26, g.keyName(KA), n.hint)
	}
	if w.hero.busy() && w.hero.soft && w.talk == nil && w.hero.labelT == 0 && w.hero.set != "" && w.hero.moved == 0 && g.Set.Hints {
		g.keyHint(W/2, by-26, pick("WASD", "方向键"), pick("get up", "起来"))
	}
}

// keyHint writes what a key does.
func (g *Game) keyHint(x, y int, key, text string) {
	kw, tw := px.Text10.Width(key)+10, px.Text12.Width(text)
	x -= (kw + tw + 8) / 2
	c := g.C
	c.Glaze(x-6, y-2, kw+tw+20, 20, px.RGB(24, 18, 40), 150)
	c.Rect(x, y, kw, 16, cEdge)
	c.Rect(x+1, y+1, kw-2, 12, px.Wood[8])
	px.Text10.Text(c, x+5, y+2, key, cInk, -1)
	px.Text12.Text(c, x+kw+8, y+1, text, px.Wood[8], -1)
}

func (g *Game) keyName(k Btn) string {
	if g.In.Pad {
		return map[Btn]string{KA: "A", KB: "B", KMenu: "≡", KBag: "Y", KTool: "X", KMap: "⧉"}[k]
	}
	return map[Btn]string{KA: "E", KB: "Esc", KMenu: "Esc", KBag: "Tab", KTool: "F", KMap: "M"}[k]
}

func barIcon(c *px.Canvas, i, x, y int) {
	art := [3][]string{
		{"..xx...", ".xxxx..", "xxxxxx.", "xxxxxxx", ".xxxxxx", "..xxxx.", "...xx.."},
		{"...xxx.", "..xx...", ".xx....", ".xx....", ".xxx..x", "..xxxxx", "...xxx."},
		{".xx.xx.", "xxxxxxx", "xxxxxxx", "xxxxxxx", ".xxxxx.", "..xxx..", "...x..."},
	}[i]
	col := [3]uint8{px.Orange[4], px.Gold[5], px.Pink[3]}[i]
	c.Rect(x-2, y-1, 18, 16, cEdge)
	c.Rect(x, y+1, 14, 12, px.Wood[7])
	for j, r := range art {
		for i, ch := range r {
			if ch == 'x' {
				c.Rect(x+i*2, y+j*2-1+1, 2, 2, px.Darker[col])
			}
		}
	}
}

// weatherIcon is a small picture of the weather, 16 x 14.
func weatherIcon(c *px.Canvas, x, y int, q Weather, min, t int) {
	day := min > 330 && min < 1170
	round := func(cx, cy, r int, k uint8) {
		for j := -r; j <= r; j++ {
			for i := -r; i <= r; i++ {
				if i*i+j*j <= r*r+1 {
					c.Rect(cx+i*2, cy+j*2, 2, 2, k)
				}
			}
		}
	}
	cloud := func(k uint8) {
		c.Rect(x, y+6, 16, 4, k)
		c.Rect(x+2, y+4, 10, 6, k)
		c.Rect(x+6, y+2, 6, 4, k)
	}
	body := func(k uint8, r int) {
		if day {
			round(x+8, y+6, r, px.Gold[4])
			if t/30&1 == 0 {
				for _, d := range [4][2]int{{8, -4}, {8, 16}, {-4, 6}, {18, 6}} {
					c.Rect(x+d[0], y+d[1], 2, 2, px.Gold[3])
				}
			}
			return
		}
		round(x+8, y+6, r, px.Gold[5])
		round(x+12, y+4, r-1, k)
	}
	switch q {
	case Sunny:
		body(cPaper, 3)
	case Cloudy:
		cloud(px.Grey[4])
	case Rain, Storm:
		cloud(px.Blue[4])
		for i := range 3 {
			c.Rect(x+2+i*5, y+11+(t/6+i)%3, 2, 2, px.Blue[3])
		}
		if q == Storm {
			c.Rect(x+8, y+9, 2, 4, px.Gold[3])
			c.Rect(x+6, y+12, 2, 4, px.Gold[3])
		}
	case Snow:
		cloud(px.Grey[4])
		for i := range 3 {
			c.Rect(x+2+i*5, y+11+(t/12+i)%3, 2, 2, px.Blue[5])
		}
	case Fog:
		for i := range 4 {
			c.Rect(x+(t/20+i)%3, y+i*4, 14, 2, px.Grey[4])
		}
	case Windy:
		for i := range 3 {
			c.Rect(x+(t/8+i*3)%5, y+i*5, 10, 2, px.Sea[4])
			c.Rect(x+(t/8+i*3)%5+10, y+i*5-2, 2, 2, px.Sea[4])
		}
	}
}

// quiet is all that can be seen while he lives by himself.
func (p *play) quiet(g *Game, w *World) {
	if w.hideHud > 0 {
		return
	}
	y := 8 - p.hud*30/256
	s := clockText(w.Clock.Min())
	c := g.C
	px.Text12.Outlined(c, W-14-px.Text12.Width(s), y, s, px.Wood[8], px.Ink[1])
	if (g.T/60)%8 < 5 {
		s = pick("He lives by himself · any key to steer", "他在自己过日子 · 按任意键接手")
		px.Text10.Outlined(c, W-14-px.Text10.Width(s), y+16, s, px.Wood[7], px.Ink[1])
	}
}

// ---- the belt

func (w *World) held() string { return w.Hot[clamp(w.HotAt, 0, 7)] }

func (w *World) heldName() string {
	switch id := w.held(); id {
	case "":
		return ""
	case "hand":
		return pick("Claws", "爪子")
	case "seeds":
		if l := w.seedNow(); l != nil {
			return nameOf("seed:"+l.Crop) + " ×" + num(l.N)
		}
		return pick("No seeds left", "种子用完了")
	default:
		if t := toolNames[id]; t.En != "" {
			return t.String()
		}
		return nameOf(id)
	}
}

var toolNames = map[string]Tx{"rod": T("Fishing rod", "钓竿"), "net": T("Net", "捕虫网"), "hoe": T("Hoe", "锄头"), "can": T("Watering can", "水壶"), "axe": T("Axe", "斧头"), "pick": T("Pickaxe", "镐子"), "wand": T("Wand", "魔杖"), "camera": T("Camera", "相机"), "guitar": T("Guitar", "吉他"), "skateboard": T("Skateboard", "滑板"), "kite": T("Kite", "风筝"), "bubblewand": T("Bubble wand", "泡泡棒")}

// toolPics: which picture a tool has in the belt.
var toolPics = map[string]string{"rod": "t_rod", "net": "t_net", "hoe": "t_hoe", "can": "t_can", "axe": "t_axe", "pick": "t_pick", "wand": "t_wand", "camera": "t_camera", "guitar": "t_guitar", "skateboard": "t_skateboard", "bubblewand": "t_bubblewand", "kite": "z_kite"}

func (w *World) hotIcon(g *Game, id string, x, y int) {
	switch {
	case id == "":
	case id == "hand":
		g.pointer(x+20, y+14, false)
	case id == "seeds":
		if l := w.seedNow(); l != nil {
			g.icon("seed:"+l.Crop, x, y, px.Opt{})
			s := num(l.N)
			px.Text10.Outlined(g.C, x+28-px.Text10.Width(s), y+17, s, px.Grey[7], cEdge)
		}
	case toolPics[id] != "":
		g.toolIcon(id, x, y)
	default:
		n := w.count(id)
		o := px.Opt{}
		if n == 0 {
			o.Alpha = 90
		}
		g.icon(id, x, y, o)
		if n != 1 {
			s := num(n)
			px.Text10.Outlined(g.C, x+28-px.Text10.Width(s), y+17, s, px.Grey[7], cEdge)
		}
	}
}

func (g *Game) toolIcon(id string, x, y int) {
	name := toolPics[id]
	if !px.Has(name) {
		return
	}
	p := px.Get(name).F[0]
	bx, by, bw, bh := p.Bounds()
	q := px.Pic{W: bw, H: bh, Stride: p.Stride, P: p.P[by*p.Stride+bx:]}
	n := 2
	if bw > 14 || bh > 14 {
		n = 1
	}
	g.C.X0, g.C.Y0, g.C.X1, g.C.Y1 = x, y, x+28, y+28
	g.C.Draw(&q, x+14-bw*n/2, y+14-bh*n/2, px.Opt{W: bw * n, H: bh * n})
	g.C.X0, g.C.Y0, g.C.X1, g.C.Y1 = 0, 0, W, H
}

// ---- turning the camera

// tilt turns the picture from the view from above to the view from the side: the ground is folded up towards the lower edge while the
// new sky comes down.
type tilt struct {
	old  *px.Canvas
	t    int
	back bool
}

const tiltTicks = 46

// Tilt changes the place while the camera turns; back: from the side to above.
func (g *Game) Tilt(back bool, do func()) {
	old := px.NewCanvas(W, H)
	if g.W != nil && !g.Blind {
		g.W.paint(g.C) // without instruments
	}
	copy(old.P, g.C.P)
	do()
	g.tilt = &tilt{old: old, back: back}
	g.Sound("swish")
}

func (g *Game) drawTilt() {
	q := g.tilt
	q.t++
	if q.t >= tiltTicks {
		g.tilt = nil
		return
	}
	c := g.C
	e := q.t * 256 / tiltTicks
	e = e * e * (768 - 2*e) >> 16
	low, high := q.old, px.NewCanvas(W, H) // low: the picture that is folded away
	copy(high.P, c.P)
	k := e
	if q.back {
		low, high, k = high, low, 256-e
	}
	edge := H * k * 70 / 25600 &^ 1 // the row where the ground begins
	for y := range H {
		out := c.P[y*W : (y+1)*W]
		if y < edge { // the sky comes from above
			src := y + (H*70/100 - edge)
			copy(out, high.P[clamp(src, 0, H-1)*W:clamp(src, 0, H-1)*W+W])
			continue
		}
		u := (y - edge) * H / max(1, H-edge)
		row := low.P[clamp(u, 0, H-1)*W : clamp(u, 0, H-1)*W+W]
		below := high.P[y*W : (y+1)*W]
		// the ground gets nearer to the eye below: a little wider, and it dissolves into the new one
		wide := 256 + k*(y-edge)/max(1, H-edge)/3
		fade := clamp((k-110)*2, 0, 256) // of the new ground
		for x := range out {
			sx := (x-W/2)*256/wide + W/2
			if (px.Bayer[y/2&3<<2|x/2&3]+1)*16 <= fade {
				out[x] = below[x]
			} else {
				out[x] = row[clamp(sx, 0, W-1)]
			}
		}
	}
}
