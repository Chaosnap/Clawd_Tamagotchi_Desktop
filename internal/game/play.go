package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// play is the screen on which the world goes on.
type play struct {
	in   [3]int // 0..256: how far the groups of instruments have come in
	wake [3]int // ticks for which they stay
	peek int    // ticks for which all of them stay, because H was pressed
	bump [3]int
	last [3]int
	coin int // the number that is shown runs after the true one
	t    int

	hot, was string // the instrument under the mouse, now and one tick ago
	since    int    // for how long
	down     bool   // the button of the mouse is held on it
}

// Run lets the world go on and paints it with its instruments.
func (p *play) Run(g *Game, on bool) {
	w := g.W
	if w == nil {
		return
	}
	p.t++
	busy, auto := false, w.auto
	if on {
		in := *g.In
		if p.over(g, &in) {
			in.MIn, in.MHit, in.MHeld = false, 0, 0
		}
		if g.tilt == nil {
			w.control(&in)
		} else if auto && in.fresh() {
			w.takeOver()
		}
		w.tick()
		w.camera()
		if g.W != w || g.Top() != Screen(p) {
			busy = true
		}
	}
	if !on && auto && g.In.fresh() && g.Top() == Screen(p) { // also behind a curtain
		w.takeOver()
	}
	g.paintWorld(w)
	if l := w.selfie; l != nil {
		if w.selfie = nil; g.tilt == nil {
			l.alone(g)
		}
	}
	if g.tilt != nil {
		g.drawTilt()
	}
	w.overlay(g, busy || g.Top() != Screen(p) || g.show != nil)
	p.instruments(g, w, on)
	if w.board != nil && w.talk == nil && g.tilt == nil {
		w.board(g)
	}
	if w.toGo > 0 && g.tilt == nil {
		g.countdown(w)
	}
	if w.auto && w.board == nil {
		p.quiet(g, w)
	}
	if w.talk != nil {
		w.runTalk(g, on)
	}
	if !on || g.wipe != nil || g.tilt != nil || g.Top() != Screen(p) || w.talk != nil {
		return
	}
	if p.t == 300 && g.Set.Hud == hudSlim && w.Flags["told:hud"] == 0 {
		w.Flags["told:hud"] = 1
		g.Toast("", pick(g.keyName(KPeek)+" shows his needs and the map for a moment, "+g.keyName(KBag)+" opens the bag", "按 "+g.keyName(KPeek)+" 看一眼状态和地图，"+g.keyName(KBag)+" 打开背包"))
	}
	in := g.In
	switch {
	case w.board != nil: // these keys belong to the play at the feast
	case in.Press(KMenu) || in.Press(KB) && !w.hero.busy():
		if auto { // this key has only taken the reins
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
	case in.Press(KWatch) && !auto:
		if w.letGo() {
			g.Sound("tab")
		}
	}
}

// paintWorld draws what the camera sees.
func (g *Game) paintWorld(w *World) {
	g.view.Fancy = !g.Set.Simple
	g.sparing(g.tilt != nil, func() { w.paint(g.C) })
}

// sparing paints what lies behind everything else. To save power every second picture can be the one before, but not if always is set.
func (g *Game) sparing(always bool, paint func()) {
	if g.skip || g.Blind && g.T%60 != 1 {
		return
	}
	every := max(1, g.Rest)
	if g.Set.Calm {
		every = max(2, every)
	}
	if every == 1 || always {
		paint()
		return
	}
	if g.back == nil {
		g.back = px.NewCanvas(W, H)
	}
	if d := g.T - g.backAt; d > 0 && d < every {
		copy(g.C.P, g.back.P)
		return
	}
	paint()
	copy(g.back.P, g.C.P)
	g.backAt = g.T
}

// camera keeps him in the middle: while he walks he stays exactly in his place on the screen and the land glides by under him, and when he
// stops, it stops with him. By itself it moves only if there is something else to see, and then it does not dawdle.
func (w *World) camera() {
	h, up, grid := w.hero, 10, 256
	at := [2]int{h.X, h.Y}
	if h.pin != nil {
		at = [2]int{h.pin[0]<<8 + 128, h.pin[1]<<8 + 128}
	}
	if w.here.Side() != nil {
		if up = 28; !w.afar { // one looks from closer there, so half a pixel can be seen
			grid = 128
		}
	}
	if w.camAt != w.here {
		w.lead, w.glides = [2]int{}, [2]int{}
	} else {
		for i, v := range at {
			if d := v - w.camWas[i]; abs(d) > 5<<8 { // when a script puts him somewhere else, the picture does not jump
				w.lead[i] -= d
			}
		}
	}
	w.camAt, w.camWas = w.here, at
	if q := w.camTo; q != nil { // from there it comes back to him later
		w.lead, w.glides = [2]int{q[0]<<8 + 128 - at[0], (q[1]+up)<<8 + 128 - at[1]}, [2]int{}
		w.camX, w.camY = q[0], q[1]
		return
	}
	to := [2]int{}
	if f := w.talkingTo; f != nil && f.Place == w.here {
		to = [2]int{(f.X - h.X) / 2, (f.Y-h.Y)/2 + 16<<8}
	} else if w.talk != nil && w.here.Side() != nil { // he stands above what is written
		to[1] = 18 << 8
	}
	for i, v := range at {
		glide(&w.lead[i], &w.glides[i], to[i], 8)
		w.fine[i] = ((v+grid-256)&^(grid-1) + (w.lead[i]+grid/2)&^(grid-1)) >> 4
	}
	w.fine[1] -= up << 4
	w.camX, w.camY = w.fine[0]>>4, w.fine[1]>>4
}

// glide brings a value to another one. It gains speed softly and loses it softly, but the last bit does not take long.
func glide(at, speed *int, to, ease int) {
	d := to - *at
	if d*sgn(*speed) < 0 {
		*speed = 0
	}
	v := min(max(abs(d)/ease, 96), abs(*speed)+96)
	if v >= abs(d) {
		*at, *speed = to, 0
		return
	}
	*speed = sgn(d) * v
	*at += *speed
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

// keyHint writes what a key does.
func (g *Game) keyHint(x, y int, key, text string) {
	kw, tw := capWidth(key), px.Text12.Width(text)
	x -= (kw + tw + 8) / 2
	g.C.Glaze(x-6, y-2, kw+tw+20, 20, px.RGB(24, 18, 40), 150)
	g.keyCap(x, y, key, false)
	px.Text12.Text(g.C, x+kw+8, y+1, text, px.Wood[8], -1)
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

// quiet is all that can be seen while he lives by himself: the hour, and now and then how to steer again.
func (p *play) quiet(g *Game, w *World) {
	if w.hideHud > 0 || p.in[gCard] > 0 || g.tilt != nil {
		return
	}
	c, none := g.C, g.Set.Hud == hudNone
	if !none {
		s := clockText(w.Clock.Min())
		px.Text12.Outlined(c, W-10-px.Text12.Width(s), 7, s, px.Wood[8], px.Ink[1])
	}
	if t := w.autoT; t < 8*60 || !none && t%(120*60) < 5*60 {
		s := pick(w.Name+" lives by himself · any key to steer", w.Name+"在自己过日子 · 按任意键接手")
		px.Text10.Outlined(c, W-10-px.Text10.Width(s), 23, s, px.Wood[7], px.Ink[1])
	}
}

// ---- the belt

func (w *World) held() string { return w.Hot[clamp(w.HotAt, 0, 7)] }

func (w *World) heldName() string { return w.beltName(w.held()) }

// beltName is the name of what lies in a place of the belt.
func (w *World) beltName(id string) string {
	switch id {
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

var toolNames = map[string]Tx{"rod": T("Fishing rod", "钓竿"), "net": T("Net", "捕虫网"), "hoe": T("Hoe", "锄头"), "can": T("Watering can", "水壶"), "axe": T("Axe", "斧头"), "pick": T("Pickaxe", "镐子"), "wand": T("Wand", "魔杖"), "camera": T("Camera", "相机"), "guitar": T("Guitar", "吉他"), "skateboard": T("Skateboard", "滑板"), "kite": T("Kite", "风筝"), "bubblewand": T("Bubble wand", "泡泡棒"), "lamp": T("Miner's lamp", "矿灯"), "pack": T("Miner's pack", "矿工背包"), "boots": T("Miner's boots", "矿工靴")}

// toolPics: which picture a tool has in the belt.
var toolPics = map[string]string{"rod": "t_rod", "net": "t_net", "hoe": "t_hoe", "can": "t_can", "axe": "t_axe", "pick": "t_pick", "wand": "t_wand", "camera": "t_camera", "guitar": "t_guitar", "skateboard": "t_skateboard", "bubblewand": "t_bubblewand", "kite": "z_kite", "lamp": "i_minelamp", "pack": "i_pack", "boots": "i_boots"}

func (w *World) hotIcon(g *Game, id string, x, y int) {
	switch {
	case id == "":
	case id == "hand":
		g.sprite("j_hand", x+14, y+14, px.Opt{})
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
	off := g.C.Clip(x, y, 28, 28)
	g.C.Draw(&q, x+14-bw*n/2, y+14-bh*n/2, px.Opt{W: bw * n, H: bh * n})
	off()
}
