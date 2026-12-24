package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/co"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Directions in which somebody looks.
const (
	Right = iota
	Left
	Away
	Front
)

// Actor is somebody who walks about: Clawd, a neighbour, an animal. X and Y are 1/256 of a pixel, the middle between the feet.
type Actor struct {
	ID       string
	Place    *Place
	X, Y, Z  int
	Dir      int
	Wide     int // width of the feet
	Speed    int
	moved    int // how fast in this tick
	ran      bool
	gear     string // the action with which he walks at the moment: umbrella, skate
	clip     *Clip
	clipT    int
	set      string // action chosen by a script; "" stands or walks
	from     Pose
	pose     Pose
	script   *co.C
	soft     bool // the player may break off the script by walking away
	way      [][2]int
	stuck    int
	bubble   string
	bubbleT  int
	sign     string
	signT    int
	label    string // words with an asterisk over his head, see label.go
	labelT   int
	hold     string // thing that is shown over the head
	holdT    int
	Unseen   bool
	Ghostly  int
	talkingT int
}

// Px gives the place in pixels.
func (a *Actor) Px() (int, int) { return a.X >> 8, a.Y >> 8 }

// Feet is for the order of drawing.
func (a *Actor) Feet() (int, int) { return a.Px() }

func (a *Actor) put(p *Place, x, y int) {
	a.Place, a.X, a.Y, a.way = p, x<<8+128, y<<8+128, nil
}

// face turns towards a direction.
func (a *Actor) face(dx, dy int) {
	switch {
	case dx == 0 && dy == 0:
	case abs(dx)*5 >= abs(dy)*4 && dx > 0:
		a.Dir = Right
	case abs(dx)*5 >= abs(dy)*4:
		a.Dir = Left
	case dy < 0:
		a.Dir = Away
	default:
		a.Dir = Front
	}
}

// step moves by (vx, vy), sliding along walls; false if nothing moved.
func (a *Actor) step(vx, vy int) bool {
	p := a.Place
	if p == nil {
		return false
	}
	ok := func(x, y int) bool { return p.Free(x>>8, y>>8, a.Wide) }
	x, y := a.X, a.Y
	if !ok(a.X, a.Y) { // he stands in something: let him out
		a.X, a.Y = clamp(a.X+vx, 0, p.W<<8-1), clamp(a.Y+vy, 0, p.H<<8-1)
		if a.stuck++; a.stuck > 60 {
			i, j := p.Near(a.X>>8, a.Y>>8, a.Wide)
			a.put(p, i, j)
			a.stuck = 0
		}
		return true
	}
	a.stuck = 0
	if vx != 0 && ok(a.X+vx, a.Y) {
		a.X += vx
	} else if vx != 0 && vy == 0 { // round a corner
		for _, d := range [2]int{-1, 1} {
			if ok(a.X+vx, a.Y+d*5<<8) && ok(a.X, a.Y+d*abs(vx)*2/3) {
				a.Y += d * abs(vx) * 2 / 3
				break
			}
		}
	}
	if vy != 0 && ok(a.X, a.Y+vy) {
		a.Y += vy
	} else if vy != 0 && vx == 0 {
		for _, d := range [2]int{-1, 1} {
			if ok(a.X+d*7<<8, a.Y+vy) && ok(a.X+d*abs(vy)*2/3, a.Y) {
				a.X += d * abs(vy) * 2 / 3
				break
			}
		}
	}
	return a.X != x || a.Y != y
}

// toward goes to a point in pixels; true when it is reached.
func (a *Actor) toward(x, y, speed int) bool {
	dx, dy := x<<8+128-a.X, y<<8+128-a.Y
	d := isqrt((dx>>2)*(dx>>2)+(dy>>2)*(dy>>2)) << 2
	if d <= speed {
		if a.Place.Free(x, y, a.Wide) {
			a.X, a.Y = x<<8+128, y<<8+128
		}
		return true
	}
	vx, vy := dx*speed/d, dy*speed/d
	a.face(dx, dy)
	a.moved = speed
	if !a.step(vx, vy) {
		if a.stuck++; a.stuck > 40 {
			a.stuck = 0
			return true
		}
	}
	return false
}

// follow goes along the way; true at the end.
func (a *Actor) follow(speed int) bool {
	if len(a.way) == 0 {
		return true
	}
	if a.toward(a.way[0][0], a.way[0][1], speed) {
		a.way = a.way[1:]
	}
	return len(a.way) == 0
}

// play begins an action.
func (a *Actor) play(name string) {
	c := Clips[name]
	if c == nil {
		panic("no action " + name)
	}
	if a.clip != c {
		a.from, a.clip, a.clipT = a.pose, c, 0
	}
}

// animate chooses standing or walking if no script says otherwise, and gives the pose.
func (a *Actor) animate(w *World) Pose {
	name, side := a.set, 0
	if name == "" || a.moved > 0 && (Clips[name] == nil || !walkable[name]) {
		run := a.moved > 460
		switch {
		case a.moved > 0 && a.Place.onLadder(a.Px()):
			name = "climb"
		case a.gear != "" && (a.moved > 0 || name == "" && a.Dir != Away):
			name = a.gear
		case a.moved > 0 && a.Dir == Away:
			name = "backwalk"
		case a.moved > 0 && run:
			name = "run"
		case a.moved > 0:
			name = "walk"
		case a.Dir == Away:
			name = "backidle"
		case name == "":
			name = w.idleOf(a)
		}
	}
	if a.Dir == Right {
		side = 3
	} else if a.Dir == Left {
		side = -3
	}
	if a.moved == 0 && side != 0 {
		side = side * 2 / 3
	}
	a.play(name)
	i, in := a.clip.key(a.clipT)
	if in == 0 && (a.clip.Loop || a.clipT < a.clip.Len) {
		k := &a.clip.Keys[i]
		for _, s := range k.Sounds {
			w.noise(a, s)
		}
		for _, f := range k.Fly {
			w.fly(a, f)
		}
	}
	a.pose = a.clip.At(a.clipT, &a.from)
	a.clipT++
	p := a.pose
	if !p.Back {
		p.Side = side
	}
	return p
}

// Actions during which he can walk.
var walkable = map[string]bool{"walk": true, "run": true, "sneak": true, "carry": true, "swim": true, "skate": true, "umbrella": true, "potcarry": true, "tag": true, "float": true, "fly": true, "lampwalk": true, "flagwave": true, "balloonhold": true, "sparkler": true, "capewind": true, "paddle": true, "tiptoe": true, "push": true, "water": true}

// Actions that are drawn mirrored when he looks to the left, because he has something in his right hand.
func (c *Clip) handed() bool {
	for i := range c.Keys {
		if c.Keys[i].Tool != "" || c.Keys[i].RH != c.Keys[i].LH {
			return true
		}
	}
	return false
}

var handedness = map[*Clip]bool{}

func init() {
	for _, c := range Clips {
		handedness[c] = c.handed()
	}
}

// ---- scripts

// S is what a script works with: somebody it moves and the world around.
type S struct {
	*co.C
	W *World
	A *Actor
}

// run gives an actor a new script; the old one ends.
func (w *World) run(a *Actor, soft bool, f func(s *S)) {
	a.script.Kill()
	a.set, a.way, a.soft = "", nil, soft
	a.script = co.New(func(c *co.C) {
		defer func() { // whatever was going on in his talk is over
			if w.hero != nil && a == &w.hero.Actor {
				w.talk, w.camTo, w.talkingTo = nil, nil, nil
				w.hero.quilt, w.hero.food = 0, ""
			}
		}()
		f(&S{c, w, a})
		a.set = ""
	})
}

func (a *Actor) busy() bool { return !a.script.Done() }

// stop ends what somebody does.
func (a *Actor) stop() {
	a.script.Kill()
	a.script, a.set, a.way, a.Z = nil, "", nil, 0
}

// Walk goes to a point in pixels and looks for a way; false if he could not come close.
func (s *S) Walk(x, y int) bool {
	a := s.A
	a.set = ""
	ax, ay := a.Px()
	if dist(ax-x, ay-y) < 3 {
		return true
	}
	if a.way = a.Place.Way(ax, ay, x, y); a.way == nil {
		return false
	}
	sp := a.Speed
	if len(a.way) > 0 && a == &s.W.hero.Actor && s.W.steered() && dist(ax-x, ay-y) > 60 {
		sp = sp * 3 / 2
	}
	for !a.follow(sp) {
		s.Wait(1)
	}
	ax, ay = a.Px()
	return dist(ax-x, ay-y) < 24
}

// Look turns to a direction.
func (s *S) Look(dir int) { s.A.Dir = dir }

// FaceTo looks at a point.
func (s *S) FaceTo(x, y int) {
	ax, ay := s.A.Px()
	s.A.face(x-ax, y-ay)
}

// Do plays an action once to its end.
func (s *S) Do(name string) {
	s.A.clip = nil
	s.A.set = name
	s.Wait(Clips[name].Len)
	s.A.set = ""
}

// Loop plays an action for a number of ticks.
func (s *S) Loop(name string, n int) {
	s.A.set = name
	s.Wait(n)
	s.A.set = ""
}

// Set begins an action and goes on at once.
func (s *S) Set(name string) { s.A.set = name }

// ---- things that fly

// speck is a small thing that flies about for a while.
type speck struct {
	x, y, z, vx, vy, vz, g int // 1/256 of a pixel
	life, t                int
	kind                   uint8
	col, col2              uint8
}

func (w *World) spit(kind uint8, x, y, z, vx, vy, vz, g, life int, col, col2 uint8) {
	if len(w.dust) < 400 && !w.g.Blind {
		w.dust = append(w.dust, speck{x << 8, y << 8, z << 8, vx, vy, vz, g, life, 0, kind, col, col2})
	}
}

// Kinds of specks.
const (
	fDot uint8 = iota
	fBig
	fHeart
	fNote
	fZ
	fStar
	fRing
	fDrop
	fSmoke
	fLeaf
	fPaper
	fSpark
)

// fly lets something fly from somebody.
func (w *World) fly(a *Actor, name string) {
	x, y := a.Px()
	dx := 1
	if a.Dir == Left {
		dx = -1
	}
	r := w.rnd
	switch name {
	case "zz":
		w.spit(fZ, x+dx*8, y, 16, dx*40, 0, 70, 0, 100, px.Grey[7], 0)
	case "dust", "puff":
		for i := range 5 {
			w.spit(fSmoke, x+(i-2)*4, y, 1, (i-2)*40, 0, 30+r.N(30), 0, 24, px.Sand[4], px.Sand[2])
		}
	case "dirt":
		for range 6 {
			w.spit(fDot, x+dx*14, y, 2, dx*r.In(-20, 120), r.In(-20, 20), r.In(120, 260), 14, 40, px.Earth[r.In(2, 4)], 0)
		}
	case "water":
		for range 4 {
			w.spit(fDrop, x+dx*(20+r.N(5)), y, 9, dx*r.In(20, 90), r.In(-20, 40), r.In(-20, 40), 12, 40, px.Water[4], px.Water[5])
		}
	case "drops":
		for range 4 {
			w.spit(fDrop, x+r.In(-8, 8), y, r.In(6, 14), r.In(-90, 90), 0, r.In(20, 120), 12, 40, px.Water[5], 0)
		}
	case "stars", "spark", "magic", "bubble":
		k, c := fStar, px.Glow[3]
		if name == "spark" {
			k, c = fSpark, px.Glow[2]
		} else if name == "magic" {
			c = px.Glow[8]
		} else if name == "bubble" {
			k, c = fRing, px.Water[5]
		}
		for range 5 {
			w.spit(k, x+r.In(-12, 12), y, r.In(4, 22), r.In(-50, 50), 0, r.In(10, 90), 0, 46, c, 0)
		}
	case "heart":
		w.spit(fHeart, x+r.In(-8, 8), y, 18, r.In(-20, 20), 0, 60, 0, 60, px.Pink[2], 0)
	case "note":
		w.spit(fNote, x+r.In(-10, 10), y, 17, r.In(-30, 30), 0, 60, 0, 60, One(r, []uint8{px.Glow[3], px.Glow[6], px.Glow[9]}), 0)
	case "confetti", "chips", "seed", "crumb", "leaf", "pancake":
		cols := []uint8{px.Red[3], px.Gold[4], px.Mint[2], px.Blue[5], px.Pink[3]}
		switch name {
		case "chips":
			cols = []uint8{px.Wood[5], px.Wood[6]}
		case "seed", "crumb":
			cols = []uint8{px.Gold[4], px.Wood[4]}
		case "leaf":
			cols = []uint8{px.Leaf[4], px.Leaf[3]}
		case "pancake":
			cols = []uint8{px.Gold[3], px.Wood[5]}
		}
		n := 5
		if name == "confetti" {
			n = 24
		}
		for range n {
			w.spit(fPaper, x+dx*r.In(-6, 12), y, r.In(6, 18), r.In(-110, 110), r.In(-20, 20), r.In(60, 220), 8, 70, One(r, cols), 0)
		}
	case "steam", "ghost":
		w.spit(fSmoke, x, y, 18, r.In(-10, 10), 0, 50, 0, 50, px.Grey[6], px.Grey[5])
	case "bulb", "flash":
		w.fire(x, y-20, 60, px.Pal[px.Glow[4]], 160, 20)
	case "ice":
		for range 6 {
			w.spit(fSpark, x+r.In(-9, 9), y, r.In(2, 18), r.In(-40, 40), 0, r.In(20, 80), 6, 40, px.Glow[6], 0)
		}
	}
}

// tickDust moves everything that flies.
func (w *World) tickDust() {
	n := 0
	for _, s := range w.dust {
		s.t++
		s.vz -= s.g
		s.x, s.y, s.z = s.x+s.vx, s.y+s.vy, s.z+s.vz
		if s.kind == fLeaf || s.kind == fPaper {
			s.vx += px.Sin(s.t*5+int(s.col)*9) >> 12
			s.vz = max(s.vz, -70)
		}
		if s.z < 0 && s.g > 0 {
			if s.kind == fPaper || s.kind == fDot {
				s.z, s.vx, s.vy, s.vz, s.g = 0, 0, 0, 0, 0
				s.life = min(s.life, s.t+20)
			} else {
				continue
			}
		}
		if s.t < s.life {
			w.dust[n] = s
			n++
		}
	}
	w.dust = w.dust[:n]
}

var small = map[uint8][]string{
	fHeart: {".x.x.", "xxxxx", "xxxxx", ".xxx.", "..x.."}, fNote: {"..xx", "..x.", "..x.", "xxx.", "xx.."}, fZ: {"xxxx", "..x.", ".x..", "xxxx"}, fStar: {"..x..", ".xxx.", "xxxxx", ".xxx.", "..x.."},
	fRing: {".xx.", "x..x", "x..x", ".xx."},
}

func (w *World) drawDust(v *View) {
	for i := range w.dust {
		s := &w.dust[i]
		x, y, z := v.SX(s.x>>8), v.SY(s.y>>8-s.z>>8), v.Zoom/16
		if x < -9 || y < -9 || x > ViewW+9 || y > ViewH+9 {
			continue
		}
		c := v.C
		c.Base = int16(v.SY(s.y >> 8))
		switch s.kind {
		case fDot, fDrop:
			c.Rect(x, y, z, z, s.col)
			if s.kind == fDrop {
				c.Rect(x, y-z, z, z, s.col)
			}
		case fBig, fLeaf, fPaper:
			n := 2
			if s.kind != fBig && s.t/6&1 == 1 {
				n = 1
			}
			c.Rect(x, y, 2*z, n*z, s.col)
		case fSpark:
			if s.t < s.life*2/3 || s.t&2 == 0 {
				c.Rect(x, y, z, z, s.col)
			}
		case fSmoke:
			n := 1 + s.t*4/s.life
			if s.t > s.life*2/3 {
				n = max(1, 6-s.t*6/s.life)
			}
			c.Rect(x-n*z/2, y-n*z/2, n*z, n*z, s.col)
		default:
			art := small[s.kind]
			if s.kind == fStar && (s.t < 8 || s.t > s.life-10) {
				c.Rect(x, y, z, z, s.col)
				continue
			}
			if s.t > s.life-10 && s.t&2 == 0 {
				continue
			}
			for j, r := range art {
				for i, ch := range r {
					if ch == 'x' {
						c.Rect(x+(i-2)*z, y+(j-2)*z, z, z, s.col)
					}
				}
			}
		}
	}
}

// fire lights something up for a moment.
func (w *World) fire(x, y, r int, col uint32, a, ticks int) {
	w.fires = append(w.fires, fireLight{Glow{x, y, r, col, a, 12}, ticks})
}

type fireLight struct {
	Glow
	left int
}

// noise plays a sound at somebody's place, softer the further away he is.
func (w *World) noise(a *Actor, name string) {
	if a.Place != w.here {
		return
	}
	x, y := a.Px()
	w.soundAt(name, x, y)
	if name == "step" {
		w.stepAt(a, x, y)
	}
}

func (w *World) soundAt(name string, x, y int) {
	d := dist(x-w.camX, y-w.camY)
	if d > 260 {
		return
	}
	if name == "step" {
		name = w.stepSound(x, y)
	}
	w.g.Snd.Play(name, clamp(100-d*100/260, 5, 100), clamp((x-w.camX)*70/160, -70, 70))
}

func (w *World) stepSound(x, y int) string {
	g := w.here.G
	if g == nil {
		return "step_wood"
	}
	switch g.At(x/T8, y/T8) {
	case grass, forest, meadow:
		if w.season() == 3 {
			return "step_snow"
		}
		return "step_grass"
	case sand:
		return "step_sand"
	case plank:
		return "step_wood"
	case plaza, stairs, rocky:
		return "step_stone"
	}
	return "step_path"
}

// stepAt leaves traces.
func (w *World) stepAt(a *Actor, x, y int) {
	g := w.here.G
	if g == nil || w.g.Blind {
		return
	}
	k := g.At(x/T8, y/T8)
	snow := w.season() == 3 && (green(k) || k == rocky)
	if k == sand || snow {
		w.prints = append(w.prints, footprint{x, y, 0})
		if len(w.prints) > 160 {
			w.prints = w.prints[1:]
		}
	} else if a.moved > 460 && (k == path || green(k)) {
		w.spit(fSmoke, x, y, 1, 0, 0, 25, 0, 18, px.Sand[3], 0)
	}
}

type footprint struct{ x, y, t int }
