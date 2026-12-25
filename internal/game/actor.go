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
	phase    int // where his legs are, 0..65535, see gait.go
	ran      bool
	gear     string // the action with which he walks at the moment: umbrella, skate
	clip     *Clip
	clipT    int
	set      string // action chosen by a script; "" stands or walks
	from     Pose
	pose     Pose
	script   *co.C
	soft     bool     // the player may break off the script by walking away
	way      [][2]int // the points at which he turns, see way.go
	stuck    int      // ticks for which something has been in the way
	turns    int      // how often he has looked for another way because of that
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
	wade     int     // how deep he stands in water
	pin      *[3]int // words and camera stay at this point, so high over the ground, while he goes to and fro
}

// Px gives the place in pixels.
func (a *Actor) Px() (int, int) { return a.X >> 8, a.Y >> 8 }

// between tells how far to the left of that pixel, and above it, he really is: 0 or a half, in sixteenths.
func (a *Actor) between() (dx, dy int) {
	return b2i(a.X&255 < 128) * 8, b2i(a.Y&255 < 128) * 8
}

// over gives the point of the screen at which somebody stands, or the one at which his words belong.
func (g *Game) over(a *Actor) (x, y int) {
	v := g.view
	if q := a.pin; q != nil {
		return v.SX(q[0]) * 2, v.SY(q[1]-q[2]) * 2
	}
	x, y = a.Px()
	x, y = v.SX(x)*2, v.SY(y)*2
	if v.Zoom > Wide {
		dx, dy := a.between()
		x, y = x-dx>>2, y-dy>>2
	}
	return
}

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
	if !ok(a.X, a.Y) { // he stands in something, because the room has changed: out by the shortest way, and nowhere else
		i, j := p.Near(a.X>>8, a.Y>>8, a.Wide)
		n := max(abs(vx), abs(vy), 256)
		a.X += clamp(i<<8+128-a.X, -n, n)
		a.Y += clamp(j<<8+128-a.Y, -n, n)
		return true
	}
	if vx != 0 && ok(a.X+vx, a.Y) {
		a.X += vx
	} else if vx != 0 && vy == 0 { // round a corner
		for _, d := range [2]int{-1, 1} {
			if n := share(abs(vx), 2, 3); ok(a.X+vx, a.Y+d*5<<8) && ok(a.X, a.Y+d*n) {
				a.Y += d * n
				break
			}
		}
	}
	if vy != 0 && ok(a.X, a.Y+vy) {
		a.Y += vy
	} else if vy != 0 && vx == 0 {
		for _, d := range [2]int{-1, 1} {
			if n := share(abs(vy), 2, 3); ok(a.X+d*7<<8, a.Y+vy) && ok(a.X+d*n, a.Y) {
				a.X += d * n
				break
			}
		}
	}
	return a.X != x || a.Y != y
}

// toward goes straight to a point in pixels, for somebody who runs after something; true when it is reached.
func (a *Actor) toward(x, y, speed int) bool {
	dx, dy := x<<8+128-a.X, y<<8+128-a.Y
	if a.Place.ladderAt(a.Px()) != nil {
		speed = speed * 5 / 8
	}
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
	if a.step(vx, vy) {
		a.stuck = 0
	} else if a.stuck++; a.stuck > 40 {
		a.stuck = 0
		return true
	}
	return false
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
		case a.Place.ladderAt(a.Px()) != nil:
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
	if name == "climb" {
		a.climb(w, &p)
	} else if a.moved > 0 && !glides[name] {
		a.stride(w, &p, name)
	}
	if !p.Back {
		p.Side = side
	}
	return p
}

// mirrored: he looks to the left with something in his right hand, so his picture is turned over.
func (a *Actor) mirrored(p *Pose) bool {
	return a.Dir == Left && !p.Back && handedness[a.clip] && !walkable[a.set]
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
	a.script, a.set, a.way, a.Z, a.pin = nil, "", nil, 0, nil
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

// fire lights something up for a moment.
func (w *World) fire(x, y, r int, col uint32, a, ticks int) {
	w.fires = append(w.fires, fireLight{Glow{X: x, Y: y, R: r, Col: col, A: a, H: 12}, ticks})
}

type fireLight struct {
	Glow
	left int
}

// noise plays a sound at somebody's place, softer the further away he is.
func (w *World) noise(a *Actor, name string) {
	if w.theatre != nil {
		w.theatre.noise(a, name)
		return
	}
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
		if w.here == w.land && w.tilled(x, y) {
			break
		}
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
