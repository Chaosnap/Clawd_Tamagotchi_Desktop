package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The camera. The whole window is the viewfinder: the world goes on in it, and what lies outside of the picture is only a little darker.
// Below is one slim line with six drawers: shape, pose, face, colours, frame, stickers. A drawer opens when it is wanted. What is seen in
// the viewfinder is exactly what comes out: colours, stickers and frame are put on the living picture, and the shutter copies it.

// Snap is what is known about a photograph.
type Snap struct {
	Day, Min int
	Where    string
	W        Weather
	Who      []string // neighbours by id, animals as "pet:kind:name"
	Tags     []string
	Shape    int
	X, Y     int // size in pixels
	Star     bool
	Note     string
}

const (
	lensY = 8   // where the picture begins on the screen
	lensH = 304 // how high it is
	barY  = 320
)

var lensShapes = []struct {
	Name Tx
	W    int
}{{T("Landscape 3:2", "横幅 3:2"), 456}, {T("Square", "方形"), 304}, {T("Portrait 3:4", "竖幅 3:4"), 228}, {T("Cinema 2:1", "电影 2:1"), 608}}

// lensPose is a way to stand before the camera.
type lensPose struct {
	Clip string
	Name Tx
}

var lensPoses = []lensPose{{"", T("As he is", "自然站着")}, {"photo", T("Selfie", "自拍")}, {"peace", T("Peace", "比耶")}, {"wave", T("Wave", "挥手")}, {"cheer", T("Hooray", "欢呼")}, {"thumbs", T("Very good", "点赞")}, {"heartarms", T("Heart", "比心")}, {"jump", T("Jump", "跳起来")}, {"dance", T("Dance", "跳舞")},
	{"handsup", T("Claws up", "举手")}, {"proud", T("Proud", "神气")}, {"shy", T("Shy", "害羞")}, {"laugh", T("Laugh", "大笑")}, {"think", T("Think", "思考")}, {"shrug", T("Shrug", "摊手")}, {"salute", T("Salute", "敬礼")}, {"bow", T("Bow", "鞠躬")}, {"hug", T("Hug", "抱抱")}, {"stretch", T("Stretch", "伸懒腰")},
	{"sit", T("Sit", "坐下")}, {"meditate", T("Meditate", "打坐")}, {"yoga", T("Yoga", "瑜伽")}, {"sleep", T("Sleep", "睡觉")}, {"stargaze", T("Look at the sky", "看天空")}, {"readup", T("Read", "看书")}, {"drink", T("Drink", "喝东西")}, {"guitar", T("Guitar", "弹吉他")}, {"sing", T("Sing", "唱歌")}, {"cartwheel", T("Cartwheel", "侧手翻")}, {"spin", T("Spin", "转圈")},
	{"float", T("Float", "飘起来")}, {"scared", T("Scared", "吓一跳")}, {"dizzy", T("Dizzy", "晕了")}, {"fourth", T("Look at you", "看着你")}, {"backidle", T("From behind", "背影")}}

// lensFace is an expression that he keeps in any pose.
type lensFace struct {
	Eyes, Mouth, Sign string
	Name              Tx
}

var lensFaces = []lensFace{{"", "", "", T("As it comes", "随动作")}, {"happy", "smile", "", T("Happy", "开心")}, {"open", "grin", "", T("Grin", "咧嘴笑")}, {"wince", "laugh", "", T("Laughing", "大笑")}, {"sparkle", "o", "", T("Sparkling", "闪闪发光")}, {"star", "smile", "", T("Starry", "星星眼")}, {"heart", "smile", "heart", T("In love", "爱心眼")},
	{"blink", "smile", "", T("Content", "眯眼笑")}, {"sly", "smirk", "", T("Sly", "坏笑")}, {"wide", "o", "bang", T("Surprised", "惊讶")}, {"tear", "wavy", "tear", T("In tears", "含泪")}, {"sad", "frown", "gloom", T("Sad", "难过")}, {"angry", "pout", "anger", T("Angry", "生气")}, {"tired", "flat", "sweat", T("Tired", "累了")},
	{"sleep", "drool", "zzz", T("Asleep", "睡着")}, {"open/blink", "tongue", "", T("Cheeky", "吐舌头")}, {"half", "smirk", "", T("Unmoved", "淡定")}, {"money", "grin", "", T("Rich", "发财")}, {"hypno", "wavy", "query", T("Confused", "迷糊")}, {"cat", "cat", "", T("Cat", "猫猫脸")}, {"caret", "smile", "", T("^_^", "^_^")}, {"lowbat", "flat", "", T("Low battery", "没电了")}}

// setLens leaves out what the art does not know.
func setLens() {
	keep := func(kind, s string) string {
		for _, q := range strings.Split(s, "/") {
			if s != "" && !px.Has(kind+q) {
				return ""
			}
		}
		return s
	}
	for i := range lensFaces {
		f := &lensFaces[i]
		f.Eyes, f.Mouth, f.Sign = keep("e_", f.Eyes), keep("m_", f.Mouth), keep("x_", f.Sign)
	}
	lensPoses = slices.DeleteFunc(lensPoses, func(q lensPose) bool { return q.Clip != "" && Clips[q.Clip] == nil })
	stickerNames = slices.DeleteFunc(stickerNames, func(s string) bool { return s[1] == '_' && !px.Has(s) })
}

const (
	tabFrame = iota // how the picture is cut
	tabPose
	tabFace
	tabTone
	tabEdge
	tabStick
)

var lensTabs = []Tx{T("Picture", "取景"), T("Pose", "动作"), T("Face", "表情"), T("Colours", "滤镜"), T("Frame", "相框"), T("Stickers", "贴纸")}

type sticker struct {
	Pic     string
	X, Y, N int // the middle, from the corner of the picture; how many times as large
}

// lens is the viewfinder.
type lens struct {
	w                      *World
	t                      int
	x, y                   int // middle of the picture in the place, 1/256 of a pixel
	zoom, shape            int
	pose, face, tone, edge int
	turn                   int // 0: to the front, 1 right, 2 left
	grid, still, stamp     bool
	tab                    int
	tray                   int // 0..256: how far the drawer is open
	open                   bool
	top                    [6]int // how far each drawer is scrolled
	stick                  []sticker
	held                   int // sticker that hangs in the claw, one more than its number
	hx, hy, hn             int
	fx, fy, fw             int // the picture on the screen
	ox, oy                 int // the part of the painted world that is shown
	drag                   [2]int
	dragging               bool
	fire                   bool
	print                  *px.Canvas
	printT                 int
	snap                   *Snap
	name                   string
	nameT                  int
	raw                    *px.Canvas // a small picture without colours, for the samples
	done                   bool
}

func newLens(w *World) *lens {
	x, y := w.hero.Px()
	l := &lens{w: w, x: x<<8 + 128, y: (y-10)<<8 + 128, zoom: 1, grid: false, stamp: false, hn: 4, tab: tabPose, pose: 2, nameT: 0}
	if w.here.Side() != nil {
		l.y = (y - 14) << 8
	} else {
		l.zoom = 2
	}
	l.pose = max(0, slices.IndexFunc(lensPoses, func(q lensPose) bool { return q.Clip == "peace" }))
	return l
}

// takePhoto opens the camera; while he lives alone he takes a picture of himself.
func (w *World) takePhoto(s *S) {
	h := w.hero
	s.A.Dir = Front
	if !w.steered() || w.g.shot != nil {
		s.A.set = "photo"
		s.Wait(46)
		l := newLens(w)
		l.edge, l.tone = 1+w.rnd.N(len(edges)-1), w.rnd.N(5)
		if !w.steered() && !w.g.Blind {
			w.selfie = l
		}
		w.g.Sound("shutter")
		s.Wait(26)
		return
	}
	l := newLens(w)
	defer func() { h.mug, h.mugSign, h.Dir, w.camTo = [2]string{}, "", Front, nil }()
	s.open(l)
	for !l.done {
		p, f := lensPoses[l.pose], lensFaces[l.face]
		if s.A.set != p.Clip {
			s.A.clip, s.A.set = nil, p.Clip
		}
		if c := Clips[p.Clip]; c != nil && !c.Loop && s.A.clip == c && s.A.clipT > c.Len+50 { // once more
			s.A.clip = nil
		}
		s.A.Dir = [3]int{Front, Right, Left}[l.turn]
		h.mug, h.mugSign = [2]string{f.Eyes, f.Mouth}, f.Sign
		s.Wait(1)
	}
}

func (l *lens) width() int { return lensShapes[l.shape].W }

// ---- running

// Run lets the world go on in the viewfinder.
func (l *lens) Run(g *Game, on bool) {
	w := l.w
	if g.W != w || w.hero == nil {
		l.done = true
		g.Pop()
		return
	}
	l.t++
	l.fw = l.width()
	if on {
		l.steer(g)
		if l.done {
			return
		}
		if l.still { // drops hang in the air, and only he can move
			w.hero.tick(w)
		} else {
			w.tick()
		}
	}
	l.see(g)
	c := g.C
	if l.t%20 == 1 || l.fire {
		l.snap = l.look(g)
	}
	off := c.Clip(l.fx, l.fy, l.fw, lensH)
	l.develop(g, c, l.fx, l.fy)
	off()
	if l.fire && !g.skip {
		l.fire = false
		l.shoot(g)
	}
	l.controls(g, on)
}

// see paints the world round the middle of the picture, nearer if he zooms, and finds where the picture lies on the screen.
func (l *lens) see(g *Game) {
	w, v, n := l.w, g.view, l.zoom
	near := 1 + b2i(w.here.Side() != nil)
	w.camTo = &[2]int{l.x >> 8, l.y>>8 + 10/near}
	w.camX, w.camY, w.fine = w.camTo[0], w.camTo[1], [2]int{}
	if g.paintWorld(w); g.skip || g.Blind {
		w.aim()
	}
	sx, sy := v.SX(l.x>>8)*2+near, v.SY(l.y>>8)*2+near
	l.ox, l.oy = clamp(sx-W/2/n, 0, W-(W+n-1)/n), clamp(sy-(lensY+lensH/2)/n, 0, H-(H+n-1)/n)
	l.fx = clamp((sx-l.ox)*n-l.fw/2, 8, W-8-l.fw) &^ 1
	l.fy = lensY
	// what cannot be reached is not aimed at: the middle stays where the picture is
	mx, my := v.Point((l.fx+l.fw/2)/n+l.ox, (l.fy+lensH/2)/n+l.oy)
	if abs(mx-l.x>>8) > 1 {
		l.x = mx<<8 + 128
	}
	if abs(my-l.y>>8) > 1 {
		l.y = my<<8 + 128
	}
	if n == 1 || g.skip {
		return
	}
	if g.zoomed == nil {
		g.zoomed = make([]uint32, W*H)
	}
	copy(g.zoomed, g.C.P)
	for y := range H {
		row, src := g.C.P[y*W:(y+1)*W], g.zoomed[(l.oy+y/n)*W+l.ox:]
		for x := range W {
			row[x] = src[x/n]
		}
	}
}

// at gives the place of a point of the world on the screen, as it is shown.
func (l *lens) at(g *Game, x, y int) (int, int) {
	v := g.view
	return (v.SX(x)*2 - l.ox) * l.zoom, (v.SY(y)*2 - l.oy) * l.zoom
}

// holds tells whether somebody who stands at a point and is so high can be seen in the picture.
func (l *lens) holds(g *Game, x, y, high int) bool {
	a, b := l.at(g, x, y-high/2)
	return a > l.fx+6 && a < l.fx+l.fw-6 && b > l.fy+6 && b < l.fy+lensH-6
}

func (l *lens) steer(g *Game) {
	in, w := g.In, l.w
	if in.MMoved || in.MHit != 0 {
		g.ui.mouse = true
	}
	if l.printT > 0 {
		l.printT--
	}
	l.nameT = max(0, l.nameT-1)
	l.tray = clamp(l.tray+b2i(l.open)*64-32, 0, 256)
	dx, dy := b2i(in.Is(KRight))-b2i(in.Is(KLeft)), b2i(in.Is(KDown))-b2i(in.Is(KUp))
	if l.held > 0 {
		sp := 3 + 3*b2i(in.Is(KRun))
		l.hx, l.hy = clamp(l.hx+dx*sp, 0, l.fw), clamp(l.hy+dy*sp, 0, lensH)
		if in.MMoved {
			l.hx, l.hy = clamp(in.MX-l.fx, 0, l.fw), clamp(in.MY-l.fy, 0, lensH)
		}
		if in.Wheel != 0 {
			l.hn = clamp(l.hn+2*sgn(in.Wheel), 2, 8)
		}
	} else {
		near := 1 + b2i(w.here.Side() != nil)
		sp := (420 + 520*b2i(in.Is(KRun))) / l.zoom / near
		l.x += dx * sp
		l.y += dy * sp
		if in.Wheel != 0 && !(l.open && in.in(0, barY-64, W, 64)) {
			if n := clamp(l.zoom+sgn(in.Wheel), 1, 3); n != l.zoom {
				l.zoom = n
				g.Sound("tick")
			}
		}
		// pulling the picture
		if in.MHit&1 != 0 && in.in(l.fx, l.fy, l.fw, l.ground()-l.fy) {
			l.dragging, l.drag = true, [2]int{in.MX, in.MY}
			for i := len(l.stick) - 1; i >= 0; i-- { // or a sticker that is already there
				s := l.stick[i]
				if abs(in.MX-l.fx-s.X) < 5*s.N && abs(in.MY-l.fy-s.Y) < 5*s.N {
					l.stick = append(l.stick[:i], l.stick[i+1:]...)
					l.held, l.hx, l.hy, l.hn = 1+slices.Index(stickerNames, s.Pic), s.X, s.Y, s.N
					l.dragging = false
					g.Sound("page")
					return
				}
			}
		}
		if l.dragging = l.dragging && in.MHeld&1 != 0; l.dragging {
			l.x -= (in.MX - l.drag[0]) * 128 / l.zoom / near
			l.y -= (in.MY - l.drag[1]) * 128 / l.zoom / near
			l.drag = [2]int{in.MX, in.MY}
		}
	}
	for i := range lensShapes {
		if in.Press(K1 + Btn(i)) {
			l.choose(g, tabFrame, i)
		}
	}
	if d := b2i(in.Press(KC)) - b2i(in.Press(KZ)); d != 0 {
		l.tab, l.open = mod(l.tab+d, len(lensTabs)), true
		g.Sound("tab")
	}
	if d := b2i(in.Rep(KNext)) - b2i(in.Rep(KPrev)); d != 0 {
		k := mod(l.chosen()+d, l.count())
		if l.tab == tabStick && l.held == 0 {
			k = 0
		}
		l.choose(g, l.tab, k)
	}
	switch {
	case in.Press(KTool):
		l.call(g)
	case in.Press(KBag):
		l.still = !l.still
		g.Sound("tick")
	case in.Press(KErase) && len(l.stick) > 0:
		l.stick = l.stick[:len(l.stick)-1]
		g.Sound("back")
	case l.held > 0 && (in.Press(KA) || in.MHit&1 != 0 && in.in(l.fx, l.fy, l.fw, l.ground()-l.fy)):
		if len(l.stick) < 24 {
			l.stick = append(l.stick, sticker{stickerNames[l.held-1], l.hx, l.hy, l.hn})
		}
		l.held = 0
		g.Sound("paper")
	case l.held > 0 && (in.Press(KB) || in.MHit&2 != 0):
		l.held = 0
		g.Sound("back")
	case in.Press(KA):
		l.fire = true
	case in.Press(KB) || in.Press(KMenu):
		if l.open && in.Press(KB) {
			l.open = false
			g.Sound("back")
			break
		}
		l.close(g)
	}
}

// ground is the line at which the instruments begin.
func (l *lens) ground() int {
	if l.open {
		return barY - 64
	}
	return barY - 4
}

func (l *lens) close(g *Game) {
	l.done = true
	w := l.w
	w.camTo = nil
	hx, hy := w.hero.Px()
	w.lead = [2]int{(w.camX - hx) << 8, (w.camY - hy + 10 + 18*b2i(w.here.Side() != nil)) << 8} // the camera comes back from where it is
	g.Pop()
	g.Sound("back")
}

// ---- the drawers

func (l *lens) count() int {
	return [...]int{len(lensShapes) + 9, len(lensPoses), len(lensFaces), len(tones), len(edges), len(stickerNames)}[l.tab]
}

func (l *lens) chosen() int {
	return [...]int{l.shape, l.pose, l.face, l.tone, l.edge, l.held - 1}[l.tab]
}

func (l *lens) nameOf(tab, k int) string {
	switch tab {
	case tabPose:
		return lensPoses[k].Name.String()
	case tabFace:
		return lensFaces[k].Name.String()
	case tabTone:
		return tones[k].Name.String()
	case tabEdge:
		return edges[k].Name.String()
	case tabStick:
		return ""
	}
	return [...]string{lensShapes[0].Name.String(), lensShapes[1].Name.String(), lensShapes[2].Name.String(), lensShapes[3].Name.String(), pick("As far as the eye", "一倍"), pick("Twice as near", "两倍"), pick("Three times", "三倍"), pick("To the front", "朝前"), pick("To the right", "朝右"), pick("To the left", "朝左"), pick("Lines of thirds", "九宫格"), pick("Date", "印日期"), pick("Hold still", "定格")}[k]
}

func (l *lens) choose(g *Game, tab, k int) {
	g.Sound("tick")
	switch tab {
	case tabPose:
		l.pose = k
	case tabFace:
		l.face = k
	case tabTone:
		l.tone = k
	case tabEdge:
		l.edge = k
	case tabStick:
		if l.held == 0 {
			l.hx, l.hy, l.hn = l.fw/2, lensH/3, 4
		}
		l.held = k + 1
	default:
		switch {
		case k < 4:
			l.shape = k
		case k < 7:
			l.zoom = k - 3
		case k < 10:
			l.turn = k - 7
		case k == 10:
			l.grid = !l.grid
		case k == 11:
			l.stamp = !l.stamp
		default:
			l.still = !l.still
		}
	}
	if s := l.nameOf(tab, k); s != "" {
		l.name, l.nameT = s, 70
	}
}

// on tells whether something in the first drawer is chosen.
func (l *lens) isOn(k int) bool {
	switch {
	case l.tab != tabFrame:
		return k == l.chosen()
	case k < 4:
		return k == l.shape
	case k < 7:
		return k == l.zoom+3
	case k < 10:
		return k == l.turn+7
	}
	return [3]bool{l.grid, l.stamp, l.still}[k-10]
}

var lensDark = px.RGB(22, 16, 36)

// controls draws everything that is not on the picture.
func (l *lens) controls(g *Game, on bool) {
	c, in := g.C, g.In
	fx, fy, fw := l.fx, l.fy, l.fw
	for _, r := range [4][4]int{{0, 0, W, fy}, {0, fy + lensH, W, H - fy - lensH}, {0, fy, fx, lensH}, {fx + fw, fy, W - fx - fw, lensH}} {
		c.Glaze(r[0], r[1], r[2], r[3], lensDark, 150)
	}
	for i := range 4 { // the corners of the picture
		x, y := fx-4+(fw+6)*(i&1), fy-4+(lensH+6)*(i>>1)
		c.Rect(x-(i&1)*14, y, 16, 2, px.Wood[8])
		c.Rect(x, y-(i>>1)*14, 2, 16, px.Wood[8])
	}
	if l.grid {
		for i := 1; i < 3; i++ {
			c.Glaze(fx+fw*i/3&^1, fy, 2, lensH, px.RGB(255, 250, 235), 70)
			c.Glaze(fx, fy+lensH*i/3&^1, fw, 2, px.RGB(255, 250, 235), 70)
		}
	}
	mouse := func(x, y, wd, ht int) (hot, hit bool) {
		hot = on && in.MIn && l.held == 0 && in.in(x, y, wd, ht)
		if hot {
			g.ui.point = true
		}
		return hot, hot && in.MHit&1 != 0
	}
	if l.held > 0 {
		off := c.Clip(fx, fy, fw, lensH)
		g.sticker(c, sticker{stickerNames[l.held-1], fx + l.hx, fy + l.hy, l.hn}, 0, 0)
		off()
		g.keyHint(W/2, fy+10, g.keyName(KA), pick("put it here (wheel: size)", "贴在这里（滚轮改大小）"))
	}

	// the drawer
	if l.tray > 0 {
		y := barY - 62 + (256-l.tray)*40>>8
		c.Glaze(0, y, W, H-y, lensDark, 190*l.tray>>8)
		const cw = 52
		n, cols := l.count(), 11
		most := max(0, (n+cols-1)/cols-1)
		top := &l.top[l.tab]
		if in.Wheel != 0 && on && in.in(0, y, W, 60) {
			*top = clamp(*top-sgn(in.Wheel), 0, most)
		} else if k := l.chosen(); k >= 0 && (in.Rep(KNext) || in.Rep(KPrev)) {
			*top = k / cols
		}
		*top = clamp(*top, 0, most)
		for i := *top * cols; i < min(n, (*top+1)*cols); i++ {
			x := 34 + i%cols*cw
			hot, hit := mouse(x, y+6, 48, 48)
			l.cell(g, i, x, y+6-2*b2i(hot), hot)
			if hit {
				l.choose(g, l.tab, i)
			}
			if hot {
				l.name, l.nameT = l.nameOf(l.tab, i), 2
			}
		}
		if most > 0 {
			for d := range 2 {
				x := 8 + d*(W-32)
				hot, hit := mouse(x-4, y+6, 24, 48)
				col := px.Wood[5+3*b2i(hot)]
				if d == 0 && *top == 0 || d == 1 && *top == most {
					col = px.Grey[3]
				} else if hit {
					*top += 2*d - 1
					g.Sound("tick")
				}
				for j := range 8 {
					c.Rect(x+6+(1-2*d)*(min(j, 7-j)*-2+3), y+22+j*2, 4, 2, col)
				}
			}
		}
	}
	// the line below
	x := W/2 - len(lensTabs)*44/2
	for i := range lensTabs {
		hot, hit := mouse(x+i*44, barY-2, 42, 40)
		l.tabIcon(g, i, x+i*44+21, barY+16, i == l.tab && l.open, hot)
		if hot {
			l.name, l.nameT = lensTabs[i].String(), 2
		}
		if hit {
			l.open = !(l.open && l.tab == i)
			l.tab = i
			g.Sound("tab")
		}
	}
	// the shutter
	hot, hit := mouse(W-76, barY-8, 68, 44)
	d := 2 * b2i(on && (in.Is(KA) && l.held == 0 || hot && in.MHeld&1 != 0))
	c.Rect(W-70, barY-2+d, 56, 32-d, px.Ink[1])
	c.Rect(W-72, barY+d, 60, 28-d, px.Ink[1])
	c.Rect(W-68, barY+d, 52, 26, [2]uint8{px.Red[4], px.Red[5]}[b2i(hot)])
	c.Rect(W-68, barY+22+d, 52, 4, px.Red[2])
	pixels(c, W-54, barY+4+d, camArt, map[byte]uint8{'w': px.Grey[7], 'k': px.Red[2]})
	if hit {
		l.fire = true
	}
	// call the others, hold still, leave
	hot, hit = mouse(8, barY-2, 112, 36)
	kx := 12 + g.keyCap(12, barY+6, g.keyName(KTool), hot && in.MHeld&1 != 0) + 6
	px.Text12.Outlined(c, kx, barY+7, pick("Look here!", "看这边！"), [2]uint8{px.Wood[7], px.Grey[7]}[b2i(hot)], px.Ink[1])
	if hit {
		l.call(g)
	}
	hot, hit = mouse(130, barY-2, 50, 36)
	kx = 132 + g.keyCap(132, barY+6, g.keyName(KB), hot && in.MHeld&1 != 0) + 6
	px.Text12.Outlined(c, kx, barY+7, pick("Done", "收起"), [2]uint8{px.Wood[7], px.Grey[7]}[b2i(hot)], px.Ink[1])
	if hit {
		l.close(g)
		return
	}
	if l.nameT > 0 && l.name != "" {
		wd := px.Text12.Width(l.name) + 16
		y := l.ground() - 24
		c.Glaze((W-wd)/2, y, wd, 20, lensDark, 200)
		px.Text12.Center(c, 0, y+3, W, l.name, px.Wood[8])
	}
	if l.still {
		px.Text12.Outlined(c, fx+10, fy+8, pick("▮▮ held", "▮▮ 定格"), px.Gold[5], px.Ink[1])
	}
	// the print comes out at the right and goes into the album
	if l.print != nil && l.printT > 0 {
		p := l.print
		h := 84
		wd := p.W * h / p.H
		in := 150 - l.printT
		y := barY - 12 - min(h+16, in*6)
		if l.printT < 16 {
			y += (16 - l.printT) * 8
		}
		x := W - 20 - wd
		off := c.Clip(0, 0, W, barY-10)
		c.Glaze(x-2, y-2, wd+10, h+10, lensDark, 110)
		c.Rect(x-4, y-4, wd+8, h+8, px.Grey[7])
		if t := g.thumbOf(p, l.snapName(), wd, h); t != nil {
			g.paste(t, x, y)
		}
		off()
	}
}

func (l *lens) snapName() string { return "now" + num(l.w.Photos) }

var camArt = []string{"....wwwww.....", "wwwwwwwwwwwwww", "wwwwwkkkkwwwww", "wwwwkkwwkkwwww", "wwwwkwwwwkwwww", "wwwwkkwwkkwwww", "wwwwwkkkkwwwww", "wwwwwwwwwwwwww"}

var stickArt = []string{".wwwwwwwwww.", "wwwwwwwwwwww", "wwrrwwrrwwww", "wrrrrrrrrwww", "wrrrrrrrrwww", "wwrrrrrrwwww", "wwwrrrrwwwww", "wwwwrrwwwggg", "wwwwwwwwwgg.", "wwwwwwwwwg..", ".wwwwwwww..."}

// tabIcon draws the sign of a drawer.
func (l *lens) tabIcon(g *Game, i, x, y int, open, hot bool) {
	c := g.C
	if open || hot {
		c.Glaze(x-20, y-16, 40, 32, px.RGB(255, 240, 214), 40+50*b2i(open))
	}
	if open {
		c.Rect(x-12, y+16, 24, 2, px.Crab[4])
	}
	ink := px.Wood[7+b2i(hot || open)]
	switch i {
	case tabFrame:
		for k := range 4 {
			a, b := x-12+22*(k&1), y-10+18*(k>>1)
			c.Rect(a-(k&1)*6, b, 8, 2, ink)
			c.Rect(a, b-(k>>1)*6, 2, 8, ink)
		}
	case tabPose:
		o := l.w.Wear
		g.figure(&o, x, y+8, 1, [4]int{x - 20, y - 16, 40, 30}, "wave")
	case tabFace:
		c.Rect(x-12, y-10, 24, 20, px.Crab[3])
		c.Rect(x-8, y-4, 4, 6, px.Ink[1])
		c.Rect(x+4, y-4, 4, 6, px.Ink[1])
		c.Rect(x-4, y+4, 8, 2, px.Ink[1])
	case tabTone:
		for k, q := range [3]uint8{px.Red[4], px.Gold[4], px.Blue[5]} {
			c.Rect(x-14+k*10, y-8+k&1*4, 8, 12, q)
		}
	case tabEdge:
		c.Rect(x-14, y-12, 28, 24, ink)
		c.Rect(x-10, y-8, 20, 14, px.Sea[4])
		c.Rect(x-10, y, 20, 6, px.Green[4])
	default:
		pixels(c, x-12, y-11, stickArt, map[byte]uint8{'w': ink, 'r': px.Red[4], 'g': px.Grey[4]})
	}
}

// cell is one thing in a drawer, 48 x 48.
func (l *lens) cell(g *Game, i, x, y int, hot bool) {
	c := g.C
	on := l.isOn(i)
	if on {
		c.Rect(x-2, y-2, 52, 52, px.Crab[4])
	}
	c.Rect(x, y, 48, 48, px.Wood[7+b2i(hot || on)])
	o := l.w.Wear
	box := [4]int{x, y, 48, 48}
	switch l.tab {
	case tabPose:
		clip := lensPoses[i].Clip
		if clip == "" {
			clip = "idle"
		}
		if hot || on {
			g.figure(&o, x+24, y+42, 2, box, clip)
			break
		}
		g.poseAt(&o, x+24, y+42, 2, box, clip, Clips[clip].Len/2, nil)
	case tabFace:
		f := lensFaces[i]
		g.poseAt(&o, x+24, y+66, 4, box, "idle", 0, func(p *Pose) {
			if f.Eyes != "" {
				p.Eyes = f.Eyes
			}
			if f.Mouth != "" {
				p.Mouth = f.Mouth
			}
		})
	case tabTone:
		if l.raw != nil {
			g.paste(l.raw, x+2, y+2)
			off := c.Clip(x+2, y+2, 44, 44)
			tones[i].do(c, x+2, y+2, 44, 44, g.T)
			off()
		}
	case tabEdge:
		g.paste(g.edgeThumb(i), x+2, y+2)
	case tabStick:
		g.sticker(c, sticker{stickerNames[i], x + 24, y + 24, 2 + 2*b2i(stickerNames[i][1] == '_' && px.Get(stickerNames[i]).F[0].H < 11)}, 0, 0)
	default:
		l.option(g, i, x, y)
	}
}

// option draws the things of the first drawer.
func (l *lens) option(g *Game, i, x, y int) {
	c := g.C
	ink := px.Wood[2]
	switch {
	case i < 4:
		wd, ht := [4]int{36, 28, 22, 40}[i], [4]int{24, 28, 30, 20}[i]
		c.Rect(x+24-wd/2, y+24-ht/2, wd, ht, ink)
		c.Rect(x+26-wd/2, y+26-ht/2, wd-4, ht-4, px.Sea[5])
		c.Rect(x+26-wd/2, y+22+ht/2-ht/3, wd-4, ht/3, px.Green[4])
	case i < 7:
		px.Text12.Big(c, x+11, y+12, num(i-3)+"×", ink)
	case i < 10:
		o := l.w.Wear
		g.poseAt(&o, x+24, y+42, 2, [4]int{x, y, 48, 48}, "idle", 0, func(p *Pose) { p.Side = [3]int{0, 3, -3}[i-7] })
	case i == 10:
		for k := 1; k < 3; k++ {
			c.Rect(x+8+k*10, y+8, 2, 32, ink)
			c.Rect(x+8, y+8+k*10, 32, 2, ink)
		}
	case i == 11:
		g.fit("today", x+8, y+8, 32, 32, 1, px.Opt{})
		px.Text10.Center(c, x, y+18, 48, "12·24", px.Red[3])
	default:
		c.Rect(x+16, y+14, 6, 20, ink)
		c.Rect(x+26, y+14, 6, 20, ink)
	}
}

// poseAt draws him in one moment of an action; f may change the pose.
func (g *Game) poseAt(o *Outfit, x, y, n int, box [4]int, clip string, t int, f func(*Pose)) {
	k := Clips[clip]
	if k == nil {
		k = Clips["idle"]
	}
	pose := k.At(t, nil)
	if f != nil {
		f(&pose)
	}
	c := g.C
	flip := pose.Side < 0
	if flip {
		pose.Side = -pose.Side
	}
	pic := g.faceDoll().Draw(&pose, o, 0)
	off := c.Clip(box[0], box[1], box[2], box[3])
	c.Draw(pic, x+pose.X*n, y+pose.Y*n, px.Opt{W: pic.W * n, H: pic.H * n, Flip: flip})
	off()
}

// ---- who is on it

// look writes down what can be seen in the picture.
func (l *lens) look(g *Game) *Snap {
	w := l.w
	s := &Snap{Day: w.Clock.Day(), Min: w.Clock.Min(), Where: w.whereName(), W: w.weather(), Shape: l.shape, X: l.fw, Y: lensH}
	tag := func(on bool, t string) {
		if on && !slices.Contains(s.Tags, t) {
			s.Tags = append(s.Tags, t)
		}
	}
	h, pets, asleep := w.hero, 0, 0
	hx, hy := h.Px()
	me := l.holds(g, hx, hy, 16)
	for _, f := range w.folk {
		if x, y := f.Px(); f.Place == w.here && l.holds(g, x, y, 14) {
			s.Who = append(s.Who, f.def.ID)
			asleep += b2i(f.rest)
		}
	}
	for _, p := range w.pets {
		if x, y := p.Px(); p.Place == w.here && l.holds(g, x, y, 12) {
			if pets++; pets < 7 {
				s.Who = append(s.Who, "pet:"+p.An.Kind+":"+p.An.Name)
			}
		}
	}
	folk := len(s.Who) - min(pets, 6)
	a, m := w.nowAir(), s.Min
	open := !w.here.Inside()
	id := w.here.ID
	tag(me, "me")
	tag(!me, "scenery")
	tag(me && folk > 0, "friend")
	tag(folk >= 4, "crowd")
	tag(folk >= len(folkDefs), "all")
	tag(pets > 0, "animal")
	tag(asleep > 0, "asleep")
	tag(me && h.morph != nil, "morph")
	tag(me && lensPoses[l.pose].Clip == "jump", "jump")
	tag(me && lensPoses[l.pose].Clip == "backidle", "behind")
	tag(open && m >= 300 && m < 420, "dawn")
	tag(open && m >= 1020 && m < 1170, "dusk")
	night := m >= 1200 || m < 290
	tag(open && night, "night")
	tag(open && night && a.Cloud < 90, "stars")
	tag(open && night && a.Cloud < 90 && abs(w.moonPhase()-14) < 2, "moon")
	tag(open && a.Rain > 30, "rain")
	tag(open && a.Storm > 40, "storm")
	tag(open && a.Snow > 20, "snow")
	tag(open && a.Fog > 60, "fog")
	tag(open && a.Bow > 40, "rainbow")
	tag(open && a.Aurora > 40, "aurora")
	tag(open && night && a.Meteor > 100, "meteor")
	for _, q := range []string{"lake", "seaside", "peak", "glade", "spring", "campfire", "home", "die"} {
		tag(id == q, q)
	}
	tag(id == "fair", "plaza")
	if w.here == w.land {
		for _, q := range [][2]string{{"farm", "farm"}, {"pasture", "farm"}, {"plaza", "plaza"}, {"lake", "lake"}, {"door:home", "garden"}} {
			if p, ok := w.land.Spots[q[0]]; ok && dist(hx-p[0], hy-p[1]) < 200 {
				tag(true, q[1])
			}
		}
	}
	tag(w.feastOf(w.Clock.Today()) != nil, "feast")
	s.Note = w.noteFor(s)
	return s
}

// call asks everybody in the picture to look here; whoever is near comes and stands beside him.
func (l *lens) call(g *Game) {
	w := l.w
	l.still = false
	g.Sound("cheer")
	hx, hy := w.hero.Px()
	n := 0
	w.hero.sign, w.hero.signT = "bang", 40
	for _, f := range w.folk {
		x, y := f.Px()
		if f.Place != w.here || f.rest || dist(x-hx, y-hy) > 230 && !l.holds(g, x, y, 14) {
			continue
		}
		n++
		side := 1 - n%2*2
		tx, ty := hx+side*(6+(n+1)/2*17), hy-2-n%3
		if !w.here.Free(tx, ty, f.def.Wide) {
			tx, ty = w.here.Near(tx, ty, f.def.Wide)
		}
		mood := "heart"
		if q := w.Friends[f.def.ID]; q == nil || q.P < 40 {
			mood = [3]string{"note", "sparks", "bulb"}[n%3]
		}
		if f.def.ID == "null" {
			mood = "dots"
		}
		w.run(&f.Actor, true, func(s *S) {
			if dist(x-tx, y-ty) > 6 && f.greets != w.T/1800+1 {
				f.greets = w.T/1800 + 1
				s.Walk(tx, ty)
			}
			f.Dir = b2i(side > 0)
			f.emote(mood, 90)
			for i := range 24 { // a hop
				f.hop = px.Sin(i*128/24) * 5 >> 14
				s.Wait(1)
			}
			f.hop = 0
			for range 90 {
				s.Wait(10)
				if l.done {
					break
				}
			}
			f.live(s)
		})
	}
	for _, p := range w.pets {
		if x, y := p.Px(); p.Place == w.here && l.holds(g, x, y, 12) {
			p.wait, p.sign, p.signT = 700, "heart", 90
			n++
		}
	}
	if n == 0 {
		l.name, l.nameT = pick("Nobody is near", "附近没有别人"), 90
	}
}
