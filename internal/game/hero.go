package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Hero is Clawd.
type Hero struct {
	Actor
	doll    *Doll
	pic     *px.Pic
	flip    bool
	px, py  int
	idleClp string
	idleN   int
	still   int // ticks that he has been standing
	morph   *morph
	mouse   bool // follows the mouse button
	goal    [2]int
	goalT   int
	lifted  bool // the mouse holds him up
	liftV   int
	last    string    // what he did of his own will, not to do it twice
	top     int       // height of the picture over the ground
	quilt   int       // rows that lie under a blanket
	robe    *Outfit   // worn for the moment instead of his clothes: pyjamas, bathrobe
	food    string    // what he holds while he eats
	board   bool      // stands on the skateboard
	push    int       // how fast the player makes him go in this tick
	slants  bool      // and that this is diagonally
	sat     int       // ticks that he has been sitting or lying
	mug     [2]string // eyes and mouth that he keeps for the camera
	mugSign string
}

// morph is something he has turned into.
type morph struct {
	ID   string
	left int
}

func (h *Hero) tick(w *World) {
	h.moved, h.push = h.push, 0
	g := w.g
	h.script.Step()
	if h.script != nil && h.script.Done() {
		h.script = nil
	}
	if h.lifted {
		w.carryMouse()
	}
	if h.moved == 0 && !h.busy() {
		h.still++
	} else {
		h.still, h.idleClp = 0, ""
	}
	if h.morph != nil {
		if h.morph.left--; h.morph.left <= 0 {
			w.unmorph()
		}
	}
	if !h.busy() {
		if w.auto {
			w.autopilot()
		} else if h.still > 120 && h.still%7 == 0 {
			w.nudge()
		}
	}
	if h.bubbleT > 0 {
		h.bubbleT--
	}
	if h.signT > 0 {
		h.signT--
	}
	if h.labelT > 0 {
		h.labelT--
	}
	if h.holdT > 0 {
		h.holdT--
	}
	deep := 0
	if x, y := h.Px(); inPool(w.here, x, y) {
		if deep = 5; h.wade == 0 {
			w.g.Sound("splash")
		}
		if h.moved > 0 && w.T%16 == 0 {
			w.spit(fRing, x, y, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
		}
	}
	h.wade += sgn(deep - h.wade)
	h.gear = ""
	switch {
	case h.board && !w.here.Inside():
		h.gear = "skate"
	case w.wetNow() && !w.here.Inside() && w.Wear.Suit != "raincoat" && h.morph == nil:
		h.gear = "umbrella"
	}
	p := h.animate(w)
	if w.moon() && p.Y < 0 { // everything goes higher there
		p.Y = p.Y * 5 / 2
	}
	if h.mug[0] != "" {
		p.Eyes = h.mug[0]
	}
	if h.mug[1] != "" {
		p.Mouth = h.mug[1]
	}
	if h.mugSign != "" {
		p.Sign = h.mugSign
	}
	if h.quilt > 0 {
		p.Low = h.quilt
	}
	if h.signT > 0 && p.Sign == "" {
		p.Sign = h.sign
	}
	if !g.Blind || g.shot != nil {
		o := w.Wear
		if h.robe != nil {
			o = *h.robe
		}
		if h.food != "" && p.Tool == "" {
			p.Tool = "food:" + h.food
		}
		h.pose2(w, &p, &o)
	}
}

// pose2 draws the doll; a figure that looks to the left with something in its hand is drawn mirrored.
func (h *Hero) pose2(w *World, p *Pose, o *Outfit) {
	h.flip = false
	if p.Side < 0 && h.mirrored(p) {
		p.Side, p.Over, h.flip = -p.Side, true, true
	}
	h.pic = h.doll.Draw(p, o, w.T)
	h.px, h.py = p.X, p.Y
	if h.labelT > 0 && w.T%4 == 0 {
		_, y, _, _ := h.pic.Bounds()
		h.top = h.pic.AY - y - p.Y
	}
	if h.flip {
		h.px = -h.px
	}
}

// Draw puts him into the picture.
func (h *Hero) Draw(v *View) {
	if h.Unseen || h.pic == nil {
		return
	}
	x, y := h.Px()
	low := max(h.pose.Low, h.quilt)
	if h.wade > 0 && h.morph == nil { // what is under water cannot be seen
		off := v.C.Clip(0, 0, ViewW, v.SY(y))
		v.Body(h.pic, x+h.px, y+h.py+h.wade+low, y, px.Opt{Flip: h.flip, Lit: 160})
		off()
		r := 9 + v.T/14&3
		v.Dot(x-r-1, y, 3, 1, px.Water[5])
		v.Dot(x+r-2, y, 3, 1, px.Water[5])
		v.Dot(x-7, y+1, 14, 1, px.Water[2])
		return
	}
	climbs := h.Place.ladderAt(x, y) != nil
	if low == 0 && !climbs {
		v.Blot(x, y-1, max(4, 8-h.Z/8), 1, 50)
	}
	if h.morph != nil {
		h.drawMorph(v, x, y-h.Z)
		return
	}
	v.Body(h.pic, x+h.px, y+h.py-h.Z+low, y, px.Opt{Flip: h.flip, Alpha: h.Ghostly, Lit: 142}) // he can always be seen
	if h.Ghostly == 0 && !climbs {
		v.Shadow(h.pic, x+h.px, y, h.Z-h.py-low, 6, h.flip)
	}
	if h.holdT > 0 {
		if p, m := picOf(h.hold); p != nil {
			q := *p
			q.AX, q.AY = q.W/2, q.H
			v.Put(&q, x, y-h.Z-24-min(4, (90-min(90, h.holdT))/4), px.Opt{Map: m, Lit: 230})
		}
	}
}

// drawMorph shows what he has turned into.
func (h *Hero) drawMorph(v *View, x, y int) {
	m := morphs[h.morph.ID]
	s := px.Get(m.Sprite)
	p := s.At(h.clipT)
	o := px.Opt{Map: m.Map, Alpha: m.Alpha, Flip: h.Dir == Left}
	bob := 0
	if h.moved > 0 {
		bob = abs(px.Sin(h.clipT*9)) * 3 >> 14
	} else if h.clipT/40&1 == 1 {
		bob = -1
		o.H = p.H - 1
	}
	q := *p
	q.AX, q.AY = p.W/2, p.H
	v.Body(&q, x, y-max(0, bob)-m.High, y, o)
	v.Shadow(&q, x, y, m.High+max(0, bob), 6, o.Flip)
	if m.Eyes != 0 { // his eyes stay the same
		ex := []int{-m.Eyes, m.Eyes - 2}
		dx := 0
		if h.Dir == Right {
			dx = 1
		} else if h.Dir == Left {
			dx = -1
		}
		if h.clipT%200 > 8 && h.Dir != Away {
			for _, e := range ex {
				v.Dot(x+e+dx, y-max(0, bob)-m.High-p.H*m.At/100, 2, 2, px.Ink[0])
			}
		}
	}
}

// idleOf chooses how he stands: by his needs, the weather and how long nothing has happened.
func (w *World) idleOf(a *Actor) string {
	h := w.hero
	if a != &h.Actor {
		return "idle"
	}
	if h.idleClp != "" {
		if h.clipT < h.idleN {
			return h.idleClp
		}
		h.idleClp = ""
	}
	out := !w.here.Inside()
	switch {
	case w.Food < 60:
		h.idleClp = "starving"
	case w.Rest < 60:
		h.idleClp = "exhausted"
	case w.Food < 200:
		h.idleClp = "hungry"
	case w.Rest < 180:
		h.idleClp = "sleepy"
	case out && w.airTo.Temp < 4 && w.Wear.Suit == "" && w.Wear.Neck == "" && h.still > 300 && h.still%3 != 0:
		h.idleClp = "cold"
	case out && w.airTo.Heat > 110 && h.still > 300 && h.still%4 == 0:
		h.idleClp = "hot"
	case w.Fun < 150:
		h.idleClp = "gloom"
	case h.still > 240 && h.still%5 == 0:
		l := []string{"idle_look", "idle_blink", "lookl", "lookr", "taptoe", "scratch", "stretch", "think", "yawn", "lookup"}
		if w.Fun > 700 {
			l = append(l, "happy", "dance", "peace", "proud", "sing")
		}
		if n := w.Clock.Min(); n > 1320 || n < 300 {
			l = append(l, "yawn", "sleepy", "stargaze")
		}
		h.idleClp = One(w.rnd, l)
	default:
		return "idle"
	}
	c := Clips[h.idleClp]
	h.idleN = c.Len
	if c.Loop {
		h.idleN = c.Len * max(1, 200/c.Len)
	}
	h.clipT = 0
	h.clip = nil
	return h.idleClp
}

// ---- steering

const reach = 15

// control takes the input of the player.
func (w *World) control(in *Input) {
	h := w.hero
	if in.any == 0 {
		w.idle = 0
		if w.auto && in.fresh() {
			w.takeOver()
			if dx, dy := in.Dir(); dx == 0 && dy == 0 && in.MHit == 0 { // the first key only takes the reins
				return
			}
		}
	} else if w.idle++; !w.Stay && w.idle > w.g.Set.patience() && !w.auto && (!h.busy() || h.soft) && !h.lifted && w.talk == nil {
		w.auto, w.autoT, w.near = true, 0, nil // what he has begun he finishes in his own time
	}
	if w.auto {
		w.autoT++
		return
	}
	if w.talk != nil || h.lifted {
		return
	}
	dx, dy := in.Dir()
	hard := h.busy() && !h.soft
	if (dx != 0 || dy != 0) && !hard {
		if h.busy() {
			h.stop()
			w.g.Sound("tick")
		}
		h.mouse, h.goalT = false, 0
		sp := h.Speed
		if in.Is(KRun) {
			sp = sp * haste / 256
		}
		sp = sp * w.pace() / 100
		rail := h.Place.ladderAt(h.Px())
		if rail != nil {
			sp = sp * 5 / 8
		}
		sp = even(sp)
		h.push = sp
		if slants := dx != 0 && dy != 0; slants {
			if sp = oblique(sp); !h.slants { // rows and columns change together, so that he goes in a clean line
				h.X, h.Y = h.X&^255+128, h.Y&^255+128
			}
			h.slants = true
		} else {
			h.slants = false
		}
		if dy == 0 || dx != 0 && (h.Dir == Right || h.Dir == Left) {
			h.Dir = Left
			if dx > 0 {
				h.Dir = Right
			}
		} else {
			h.Dir = Front
			if dy < 0 {
				h.Dir = Away
			}
		}
		if dx != 0 && dy != 0 { // diagonal: look to the side
			h.Dir = Left
			if dx > 0 {
				h.Dir = Right
			}
		}
		if !h.step(dx*sp, dy*sp) {
			h.push = 0 // he stands before a wall
		} else if rail != nil && dy != 0 { // his hands are on both sides of the ladder
			h.X += clamp(rail[0]<<8+128-h.X, -200, 200)
		}
		w.crossDoor()
	}
	w.near = w.findTarget()
	if hard {
		return
	}
	for i := range w.Hot {
		if in.Press(K1 + Btn(i)) {
			w.HotAt = i
			w.hotT = 90
			w.g.Sound("tick")
		}
	}
	if d := in.Wheel; d != 0 || in.Press(KPrev) || in.Press(KNext) {
		if in.Press(KPrev) {
			d = 1
		} else if in.Press(KNext) {
			d = -1
		}
		w.HotAt = (w.HotAt - sgn(d) + len(w.Hot)) % len(w.Hot)
		w.hotT = 90
		w.g.Sound("tick")
	}
	if in.Press(KA) {
		if h.busy() {
			h.stop()
		}
		if w.near != nil {
			w.act(w.near)
		} else {
			w.useHeld()
		}
	}
	if in.Press(KTool) {
		w.useHeld()
	}
	w.mouseControl(in)
}

// pace: how fast he is, in percent.
func (w *World) pace() int {
	n := 100
	if w.Rest < 60 || w.Food < 60 {
		n = 70
	}
	if w.Flags["quick"] > int(w.Clock.Age) {
		n += 25
	}
	if w.hero.gear == "skate" {
		n += 45
	}
	if w.hero.morph != nil {
		n = n * morphs[w.hero.morph.ID].Speed / 100
	}
	return n
}

// mouseControl: a click on something goes there and uses it, holding the button leads him along; he can be stroked and lifted.
func (w *World) mouseControl(in *Input) {
	h := w.hero
	if !in.MIn {
		return
	}
	x, y := w.g.view.Point(in.MX, in.MY)
	if in.MHit&2 != 0 {
		w.useHeld()
		return
	}
	if in.MHit&1 != 0 {
		hx, hy := h.Px()
		if abs(x-hx) < 10 && y < hy+2 && y > hy-19 && !h.busy() { // on himself
			h.goalT = 1
			h.goal = [2]int{in.MX, in.MY}
			return
		}
		h.goalT = 0
		if t := w.targetAt(x, y); t != nil {
			w.run(&h.Actor, true, func(s *S) {
				if s.WalkTo(t) {
					w.actNow(s, t)
				}
			})
			return
		}
		h.mouse = true
		h.goal = w.footing(x, y)
		w.run(&h.Actor, true, (*S).led)
		w.spit(fRing, x, y, 0, 0, 0, 0, 0, 14, px.Grey[7], 0)
	}
	if h.goalT > 0 {
		if in.MHeld&1 == 0 { // a short touch strokes him
			h.goalT = 0
			w.stroke()
		} else if h.goalT++; h.goalT > 16 && (abs(in.MX-h.goal[0])+abs(in.MY-h.goal[1]) > 8 || h.goalT > 40) {
			h.goalT = 0
			h.lifted = true
			h.stop()
			h.set = "held"
			w.g.Sound("pop")
		}
		return
	}
	if h.mouse = h.mouse && in.MHeld&1 != 0 && h.busy(); h.mouse {
		if q := w.footing(x, y); abs(q[0]-h.goal[0])+abs(q[1]-h.goal[1]) > 6 {
			h.goal = q
		}
	}
}

// footing is the point of the floor that belongs to one of the wall above it: whoever clicks on the wallpaper means this room.
func (w *World) footing(x, y int) [2]int {
	if c := w.here.CellAt(x, y); c != nil && !c.Shut {
		y = clamp(y, c.Floorline()+5, c.front()-3)
	} else if q := w.here.Spot; q != nil {
		y = clamp(y, q.Line+3, q.Line+q.Deep-2)
	}
	return [2]int{x, y}
}

// carryMouse: he hangs at the claw of the player.
func (w *World) carryMouse() {
	h, in := w.hero, w.g.In
	if in.MHeld&1 != 0 {
		x, y := w.g.view.Point(in.MX, in.MY)
		x, y = clamp(x, 8, w.here.W-8), y+22
		top, end := 12, w.here.H-4
		if c := w.here.CellAt(x, y-22); c != nil && !c.Shut {
			top, end = c.Floorline()+5, c.front()-3
			x = clamp(x, c.X+12, c.X+c.W-12)
		} else if q := w.here.Spot; q != nil {
			top, end = q.Line+3, q.Line+q.Deep-2
		} else if w.here.House != nil { // between the rooms he stays where he was
			_, row := h.Px()
			top, end = row, row
		}
		at := clamp(y, top, end)
		h.X, h.Y, h.Z = x<<8, at<<8, 8+max(0, at-y)
		return
	}
	h.lifted, h.set = false, ""
	x, y := h.Px()
	x, y = w.here.Near(x, y, h.Wide)
	h.put(w.here, x, y)
	w.run(&h.Actor, false, func(s *S) {
		h.set = "thrown"
		for v := 0; h.Z > 0; v++ {
			h.Z = max(0, h.Z-v/2)
			s.Wait(1)
		}
		w.noise(&h.Actor, "land")
		w.fly(&h.Actor, "dust")
		s.Do("land")
		if w.rnd.P(30) {
			s.Do(One(w.rnd, []string{"happy", "shock", "relief", "wink"}))
		}
	})
	w.stat("lifted")
}

var strokes = []string{"love", "happy", "shy", "wink", "heartarms", "laugh", "blowkiss", "peace", "cheer", "highfive", "relief"}

// stroke: a click on him.
func (w *World) stroke() {
	h := w.hero
	n := w.day("stroke")
	if n <= 8 {
		w.feel(0, 0, 18)
	}
	c := One(w.rnd, strokes)
	if n > 20 {
		c = "dizzy"
	}
	w.g.Sound("pet")
	w.run(&h.Actor, true, func(s *S) {
		h.Dir = Front
		w.fly(&h.Actor, "heart")
		h.set = c
		s.Wait(min(Clips[c].Len, 120))
	})
}

// day counts something that is forgotten at dawn and gives the new number.
func (w *World) day(key string) int { w.Daily[key]++; return w.Daily[key] }

func (w *World) stat(key string) int {
	w.Count[key]++
	return w.Count[key]
}

// patience is how many ticks he waits for the player before he lives by himself.
func (s *Settings) patience() int {
	if s.Alone > 0 {
		return s.Alone * 60
	}
	return 60 * 60
}

// letGo: the player wants to watch, so he lives by himself from now on. false: not in the middle of something.
func (w *World) letGo() bool {
	h := w.hero
	if h.lifted || w.talk != nil || h.busy() && !h.soft {
		return false
	}
	if h.busy() {
		h.stop()
	}
	w.auto, w.autoT, w.near = true, 0, nil
	return true
}

// takeOver: the player steers again.
func (w *World) takeOver() {
	h := w.hero
	w.auto, w.idle = false, 0
	if h.busy() && h.soft {
		h.stop()
	}
	h.bubbleT, h.labelT = 0, 0
}

// ---- what is near

// target is something he can do something with.
type target struct {
	thing  *Thing
	folk   *Folk
	pet    *Pet
	bit    *Critter
	drop   int // number + 1
	plot   *[2]int
	water  bool
	out    bool    // the way out
	rail   *[3]int // a ladder
	up     bool    // and where he goes on it
	x, y   int
	hint   string
	x0, y0 int // the place where a mark floats
}

func rectDist(px, py, x, y, w, h int) int {
	dx, dy := 0, 0
	if px < x {
		dx = x - px
	} else if px > x+w {
		dx = px - x - w
	}
	if py < y {
		dy = y - py
	} else if py > y+h {
		dy = py - y - h
	}
	return dist(dx, dy)
}

// area is the part of a thing that has to be reached.
func (t *Thing) area() (x, y, w, h int) {
	if t.Use == "door" && len(t.S.Door) == 2 {
		dx := t.S.Door[0]
		if t.Flip {
			dx = -dx
		}
		return t.X + dx - 6, t.Y + t.S.Door[1] - 2, 12, 6
	}
	if f := t.S.Foot; len(f) == 4 {
		fx := f[0]
		if t.Flip {
			fx = -f[0] - f[2]
		}
		return t.X + fx, t.Y + f[1], f[2], f[3]
	}
	p := t.S.F[0]
	return t.X - p.W/2, t.Y - 4, p.W, 6
}

// findTarget looks for the best thing in front of him.
func (w *World) findTarget() *target {
	h := w.hero
	hx, hy := h.Px()
	fx, fy := hx, hy-2
	switch h.Dir {
	case Right:
		fx += 11
	case Left:
		fx -= 11
	case Away:
		fy -= 9
	default:
		fy += 9
	}
	var best *target
	score := 1 << 30
	try := func(d int, t target) {
		if d < score {
			score, best = d, &t
		}
	}
	for _, f := range w.folk {
		if f.Place == w.here && !f.Unseen {
			x, y := f.Px()
			if d := dist(x-fx, y-fy); d < 20 {
				try(d-14, target{folk: f, x: x, y: y, hint: pick("Talk to ", "和") + f.def.Name.String() + pick("", "说话"), x0: x, y0: y - 24})
			}
		}
	}
	for i := range w.Drops {
		if q := &w.Drops[i]; q.Place == w.here.ID {
			if d := dist(q.X-hx, q.Y-hy); d < 17 {
				try(d-8, target{drop: i + 1, x: q.X, y: q.Y, hint: pick("Pick up ", "捡起") + nameOf(q.ID), x0: q.X, y0: q.Y - 12})
			}
		}
	}
	for _, p := range w.pets {
		if p.Place == w.here {
			x, y := p.Px()
			if d := dist(x-fx, y-fy); d < 17 {
				try(d-4, target{pet: p, x: x, y: y, hint: p.hint(w), x0: x, y0: y - 16})
			}
		}
	}
	held := w.held()
	for _, b := range w.bits {
		if b.item != "" && (held == "net" || b.slow()) {
			x, y := b.x>>8, b.y>>8
			if d := dist(x-fx, y-fy); d < 24 {
				try(d-6, target{bit: b, x: x, y: y, hint: pick("Catch it", "捉住它"), x0: x, y0: y - b.z>>8 - 10})
			}
		}
	}
	for _, t := range w.here.Things {
		if t.Use == "" || t.Hidden || t.Use == "rock" && held != "pick" {
			continue
		}
		x, y, tw, th := t.area()
		if d := min(rectDist(fx, fy, x, y, tw, th), rectDist(hx, hy, x, y, tw, th)+5); d < reach {
			u := uses[t.Use]
			if u == nil {
				continue
			}
			if t.Use == "shake" || t.Use == "tree" {
				d += 8
			}
			top := t.S.F[0].AY
			try(d, target{thing: t, x: x + tw/2, y: y + th, hint: w.hintOf(t), x0: t.X, y0: t.Y - t.Lift - min(top, 40) - 6})
		}
	}
	if c := w.plotFor(fx, fy); c != nil {
		if s := w.plotHint(c[0], c[1]); s != "" {
			x, y := w.bedPx(w.here, c[0], c[1])
			try(7, target{plot: c, x: x, y: y - 2, hint: s, x0: x, y0: y - 18})
		}
	}
	if x, y, near, ok := w.here.wayOut(); ok && hx < x+near {
		s := pick("Go out", "出门")
		if w.here.Spot != nil {
			s = pick("Go back", "往回走")
		}
		try(6, target{out: true, x: x, y: y, hint: s, x0: x, y0: y - 44})
	}
	if q := w.here.House; q != nil {
		for i := range q.Ladders {
			l := &q.Ladders[i]
			if abs(hx-l[0]) > 13 {
				continue
			}
			if hy >= l[2]-2 && hy < l[2]+floorDeep+4 {
				try(5, target{rail: l, up: true, x: l[0], y: l[2] + 8, hint: pick("Climb up", "爬上去"), x0: l[0], y0: l[2] - 40})
			} else if hy >= l[1]-2 && hy < l[1]+floorDeep {
				try(5, target{rail: l, x: l[0], y: l[1] + 8, hint: pick("Climb down", "爬下去"), x0: l[0], y0: l[1] - 26})
			}
		}
	}
	if best == nil && w.here.G != nil {
		wx, wy := fx, fy
		if h.Dir == Right || h.Dir == Left {
			wx += (fx - hx) / 2
		} else {
			wy += (fy - hy + 2) / 2
		}
		if wet(w.here.G.At(wx/T8, wy/T8)) {
			return &target{water: true, x: wx, y: wy, hint: w.waterHint(wx, wy), x0: wx, y0: wy - 4}
		}
	}
	if best == nil && w.spotWater(hx) {
		return &target{water: true, x: hx, y: w.here.Spot.Line + w.here.Spot.Deep + 6, hint: w.waterHint(hx, hy), x0: hx, y0: hy + 14}
	}
	return best
}

// targetAt finds what the mouse points at.
func (w *World) targetAt(x, y int) *target {
	var best *target
	front := -1 << 30
	for _, f := range w.folk {
		if f.Place == w.here && !f.Unseen {
			fx, fy := f.Px()
			if abs(x-fx) < 11 && y < fy+3 && y > fy-20 && fy > front {
				best, front = &target{folk: f, x: fx, y: fy}, fy
			}
		}
	}
	for _, p := range w.pets {
		if p.Place == w.here {
			fx, fy := p.Px()
			if abs(x-fx) < 9 && y < fy+3 && y > fy-14 && fy > front {
				best, front = &target{pet: p, x: fx, y: fy}, fy
			}
		}
	}
	for i := range w.Drops {
		if q := &w.Drops[i]; q.Place == w.here.ID && abs(x-q.X) < 9 && y < q.Y+3 && y > q.Y-13 {
			return &target{drop: i + 1, x: q.X, y: q.Y}
		}
	}
	for _, b := range w.bits {
		if b.item != "" && abs(x-b.x>>8) < 9 && abs(y-b.y>>8+b.z>>8) < 9 {
			return &target{bit: b, x: b.x >> 8, y: b.y >> 8}
		}
	}
	for _, t := range w.here.Things {
		if t.Use == "" || t.Hidden || uses[t.Use] == nil || t.Use == "rock" && w.held() != "pick" {
			continue
		}
		p := t.S.F[0]
		i, j := x-t.X+p.AX, y-t.Y+t.Lift+p.AY
		if t.Flip {
			i = t.X - x + p.AX
		}
		if p.Get(i, j) == 0 && p.Get(i-1, j) == 0 && p.Get(i, j-1) == 0 {
			continue
		}
		if t.Y+t.Z > front {
			ax, ay, aw, ah := t.area()
			best, front = &target{thing: t, x: ax + aw/2, y: ay + ah}, t.Y+t.Z
		}
	}
	if best == nil {
		if ox, oy, _, ok := w.here.wayOut(); ok && x < ox+4 && y > oy-60 {
			return &target{out: true, x: ox, y: oy}
		}
		if c := w.plotFor(x, y); c != nil && w.plotHint(c[0], c[1]) != "" {
			px0, py0 := w.bedPx(w.here, c[0], c[1])
			return &target{plot: c, x: px0, y: py0 - 2}
		}
		if q := w.here.Spot; q != nil && w.spotWater(x) && y > q.Line+q.Deep-2 {
			return &target{water: true, x: x, y: y}
		}
		if w.here.G != nil && wet(w.here.G.At(x/T8, y/T8)) {
			hx, hy := w.hero.Px()
			if dist(x-hx, y-hy) < 150 {
				return &target{water: true, x: x, y: y}
			}
		}
	}
	return best
}

// WalkTo goes so close to a target that he can use it, and looks at it.
func (s *S) WalkTo(t *target) bool {
	a, w := s.A, s.W
	p := a.Place
	hx, hy := a.Px()
	try := func(x, y int) bool {
		return p.Free(x, y, a.Wide) && p.joined(hx, hy, x, y) && s.Walk(x, y)
	}
	switch {
	case t.out || t.rail != nil: // they go by themselves
	case t.folk != nil:
		x, y := t.folk.Px()
		d := 19
		if hx < x {
			d = -19
		}
		if !try(x+d, y) && !try(x-d, y) && !try(x, y+9) {
			s.Walk(p.Near(x+d, y, a.Wide))
		}
		s.FaceTo(t.folk.Px())
	case t.pet != nil:
		x, y := t.pet.Px()
		d := 15
		if hx < x {
			d = -15
		}
		if !try(x+d, y+1) {
			s.Walk(p.Near(x+d, y+1, a.Wide))
		}
		s.FaceTo(t.pet.Px())
	case t.bit != nil:
		for range 40 {
			x, y := t.bit.x>>8, t.bit.y>>8
			hx, hy = a.Px()
			if dist(x-hx, y-hy) < 20 {
				break
			}
			a.toward(x, y, a.Speed)
			s.Wait(1)
		}
		s.FaceTo(t.bit.x>>8, t.bit.y>>8)
	case t.plot != nil:
		x, y := w.bedPx(p, t.plot[0], t.plot[1])
		y -= 3
		if p.House != nil {
			y += 5
		}
		d := 15
		if hx < x {
			d = -15
		}
		if abs(hx-x) > 16 || abs(hy-y) > 8 {
			if !try(x+d, y) && !try(x-d, y) && !try(x, y+13) {
				s.Walk(p.Near(x+d, y, a.Wide))
			}
		}
		s.FaceTo(x, y)
	case t.water:
		x, y, ok := t.x, p.H, true
		if q := p.Spot; q != nil {
			y = q.Line + q.Deep - 3
		} else {
			x, y, ok = w.shore(t.x, t.y)
		}
		if !ok || !s.Walk(x, y) {
			return false
		}
		s.FaceTo(t.x, t.y)
	case t.thing != nil:
		x, y, tw, th := t.thing.area()
		var l [][2]int
		if t.thing.Use == "door" {
			l = [][2]int{{x + tw/2, y + th + 1}, {x + tw/2, y + th + 4}}
		} else {
			below, above := [2]int{clamp(hx, x+4, max(x+4, x+tw-4)), y + th + 4}, [2]int{clamp(hx, x+4, max(x+4, x+tw-4)), y - 2}
			left, right := [2]int{x - 11, clamp(hy, y+1, y+th)}, [2]int{x + tw + 11, clamp(hy, y+1, y+th)}
			l = [][2]int{below, left, right, above}
			if hx < x {
				l = [][2]int{left, below, right, above}
			} else if hx > x+tw {
				l = [][2]int{right, below, left, above}
			}
			if t.thing.Lift > 0 || t.thing.S.On == "wall" {
				l = [][2]int{{x + tw/2, y + th + 6}, {x + tw/2, y + th + 12}}
			}
		}
		ok := false
		for _, q := range l {
			if try(q[0], q[1]) {
				ok = true
				break
			}
		}
		if !ok {
			i, j := p.Near(x+tw/2, y+th+4, a.Wide)
			if dist(i-x-tw/2, j-y-th) > 40 || !s.Walk(i, j) {
				return false
			}
		}
		s.FaceTo(clamp(a.X>>8, x, x+tw), clamp(a.Y>>8, y, y+th))
	default:
		s.Walk(t.x, t.y)
	}
	return true
}

// shore finds a dry place beside a point in the water.
func (w *World) shore(x, y int) (int, int, bool) {
	hx, hy := w.hero.Px()
	g := w.here.G
	n := dist(hx-x, hy-y)
	for i := 0; i <= n; i += 3 {
		u, v := x+(hx-x)*i/max(1, n), y+(hy-y)*i/max(1, n)
		if !wet(g.At(u/T8, v/T8)) && w.here.Free(u, v, 14) {
			return u, v, true
		}
	}
	return 0, 0, false
}

// spotWater tells whether he stands over water in a sight.
func (w *World) spotWater(x int) bool {
	if w.here.Spot == nil {
		return false
	}
	switch w.here.Spot.Kind {
	case "lake":
		return x >= 84
	case "sea":
		return x >= 144
	case "spring":
		return x >= 72 && x <= 188
	}
	return false
}

func (w *World) waterHint(x, y int) string {
	if q := w.here.Spot; q != nil && q.Kind == "spring" {
		return pick("Get into the hot water", "泡温泉")
	}
	if w.sightOf(x, y) == "spring" {
		return pick("To the hot spring", "去泡温泉")
	}
	return pick("Fish", "钓鱼")
}
