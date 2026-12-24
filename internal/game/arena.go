package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// What the games have in common that have a world of their own, seen from the side: a picture whose light finds its way round corners,
// small things that fly about, and crabs who act in it.

type arena struct {
	g     *Game
	S     *px.Stage
	C     *px.Canvas
	Q     *px.Field
	X, Y  int // the pixel of its world at the upper left corner
	T     int
	quake int
	r     *Rand // for what is only seen, so that it changes nothing in the game
	bits  []bit
	after []func() // painted when the light is done
}

// bit is a small thing that flies.
type bit struct {
	x, y, vx, vy int // 1/256 of a pixel
	g, drag      int // how it falls; what is left of its speed after a tick, of 256
	life, t      int
	col, col2    uint8 // at the beginning and at the end
	size         int8  // of the coarse pixels; 0: one that is only half as large
	shines       bool
}

func (g *Game) newArena() *arena {
	return &arena{g: g, S: g.view.S, C: g.view.S.C, Q: px.NewField(4, ViewW/4+8, ViewH/4+8), r: NewRand(uint64(g.T) + 77)}
}

// open begins a picture: everything is dark but for amb.
func (a *arena) open(amb [3]int) {
	s := a.S
	s.Zoom, s.Flat, s.Before, s.Plain, s.Only, s.Hues = 16, 16, 16, !a.g.view.Fancy, false, false
	s.Side, s.High, s.Night, s.Heat, s.Breeze = 0, 128, 0, 0, 0
	if a.quake > 0 && a.g.Set.Shake {
		k := min(a.quake, 12)/3 + 1
		a.X, a.Y = a.X+a.r.In(-k, k), a.Y+a.r.In(-k, k)
	}
	s.OX, s.OY = a.X, a.Y
	s.Begin(a.T)
	s.Amb, s.Sun = amb, [3]int{}
	a.C.X0, a.C.Y0, a.C.X1, a.C.Y1 = 0, 0, ViewW, ViewH
	a.Q.Clear(-(mod(a.X, 4))-12, -(mod(a.Y, 4))-12)
	a.after = a.after[:0]
}

// lamp adds a light at a point of its world.
func (a *arena) lamp(x, y, r int, col uint32, k int) { a.Q.Lamp(x-a.X, y-a.Y, r, col, k) }

// pic draws a picture with its anchor at a point of its world.
func (a *arena) pic(p *px.Pic, x, y int, o px.Opt) { a.C.Draw(p, x-a.X, y-a.Y, o) }

// sprite draws one by its name, with the lights that belong to it.
func (a *arena) sprite(name string, x, y int, o px.Opt) {
	s := px.Get(name)
	a.pic(s.At(a.T), x, y, o)
	a.lights(s, x, y, 256)
}

// frame draws a chosen picture of a sprite.
func (a *arena) frame(name string, i, x, y int, o px.Opt) {
	s := px.Get(name)
	a.pic(s.F[mod(i, len(s.F))], x, y, o)
}

func (a *arena) lights(s *px.Sprite, x, y, k int) {
	for _, l := range s.Light {
		if len(l) > 4 {
			a.lamp(x+l[0], y+l[1], l[2], px.Pal[px.Glow[l[3]]]&0xFFFFFF, l[4]*k>>8+a.flicker(x, 14))
		}
	}
}

// flicker is a small number that moves like a flame.
func (a *arena) flicker(seed, n int) int {
	return (px.Sin(a.T*5+seed*31) + px.Sin(a.T*11+seed*17)) * n >> 15
}

// body draws somebody: one light for all of him.
func (a *arena) body(p *px.Pic, x, y int, o px.Opt) {
	bx, by, w, h := p.Bounds()
	bx, by = bx-p.AX, by-p.AY
	if o.Flip {
		bx = -bx - w + 1
	}
	x, y = x-a.X, y-a.Y
	o.Fig = a.S.Figure(x+bx-1, y+by-1, x+bx+w+1, y+by+h+1, y)
	a.C.Draw(p, x, y, o)
}

func (a *arena) rect(x, y, w, h int, k uint8) { a.C.Rect(x-a.X, y-a.Y, w, h, k) }

func (a *arena) glaze(x, y, w, h int, col uint32, k int) { a.C.Glaze(x-a.X, y-a.Y, w, h, col, k) }

// spit lets a small thing fly; x and y in pixels, the speed in 1/256 of a pixel.
func (a *arena) spit(x, y, vx, vy, g, life int, col, col2 uint8, size int8, shines bool) {
	if len(a.bits) < 700 && !a.g.Blind {
		a.bits = append(a.bits, bit{x: x << 8, y: y << 8, vx: vx, vy: vy, g: g, drag: 252, life: max(life, 1), col: col, col2: col2, size: size, shines: shines})
	}
}

// burst lets n of them fly to all sides.
func (a *arena) burst(x, y, n, speed int, cols []uint8, size int8, shines bool) {
	for range n {
		v, t := a.r.In(speed/4, speed), a.r.N(256)
		a.spit(x+a.r.In(-3, 3), y+a.r.In(-3, 3), px.Cos(t)*v>>14, px.Sin(t)*v>>14-speed/3, 14*b2i(!shines)+4, a.r.In(20, 54), One(a.r, cols), 0, size, shines)
	}
}

// moveBits lets them fly on; blocked tells whether a pixel of the world is hard.
func (a *arena) moveBits(blocked func(x, y int) bool) {
	n := 0
	for _, b := range a.bits {
		b.t++
		b.vy += b.g
		b.vx, b.vy = b.vx*b.drag>>8, b.vy*b.drag>>8
		x, y := b.x+b.vx, b.y+b.vy
		if b.g > 0 && blocked != nil && blocked(x>>8, y>>8) {
			if blocked(b.x>>8, y>>8) {
				b.vy, b.vx, y = -b.vy/4, b.vx/2, b.y
			}
			if blocked(x>>8, b.y>>8) {
				b.vx, x = -b.vx/2, b.x
			}
		}
		b.x, b.y = x, y
		if b.t < b.life {
			a.bits[n] = b
			n++
		}
	}
	a.bits = a.bits[:n]
}

// close lights the picture and puts it on the screen.
func (a *arena) close(bloom int) {
	s, c := a.S, a.C
	for _, b := range a.bits {
		if x, y := b.x>>8-a.X, b.y>>8-a.Y; !b.shines && b.size > 0 {
			c.Rect(x, y, int(b.size), int(b.size), b.col)
		}
	}
	for y := range c.H { // all of it lies in one plane
		z := c.Z[y*c.W : (y+1)*c.W]
		for i := range z {
			z[i] = int16(y)
		}
	}
	s.Pour(a.Q)
	s.Light()
	for _, f := range a.after {
		f()
	}
	for _, b := range a.bits {
		x, y := (b.x>>7)-a.X*2, (b.y>>7)-a.Y*2
		if left := b.life - b.t; b.shines {
			k := b.col
			if b.col2 != 0 && left*2 < b.life {
				k = b.col2
			}
			n := max(int(b.size)*2, 1)
			if left < 10 {
				n = max(n/2, 1)
			}
			s.Spark(x, y, n, n, px.Pal[k]&0xFFFFFF, min(256, left*20), 60, 9999)
		} else if b.size == 0 {
			s.Drop(x, y, 1, 1, s.In(x/2, y/2, px.Pal[b.col]&0xFFFFFF), min(256, left*24), 9999)
		}
	}
	s.Grade(40, [3]int{10, 8, 18}, [3]int{258, 256, 252})
	s.Finish(a.g.C, bloom, ViewH/2, ViewH, ViewH, 0)
	if a.quake > 0 {
		a.quake--
	}
}

// sound plays one at a place of its world.
func (a *arena) sound(name string, x int) {
	d := x - a.X - ViewW/2
	a.g.Snd.Play(name, clamp(100-abs(d)/5, 20, 100), clamp(d*70/160, -70, 70))
}

// screen gives the pixel of the window for a point of its world.
func (a *arena) screen(x, y int) (int, int) { return (x - a.X) * 2, (y - a.Y) * 2 }

// ---- who acts

// puppet is a crab in such a world.
type puppet struct{ guest }

func newPuppet(o Outfit) puppet {
	return puppet{guest{Actor: Actor{ID: "guest", Wide: 12}, doll: NewDoll(), o: o}}
}

// act: what he does at the moment, and how far he has gone in this tick (1/256 of a pixel), so that his legs fit.
func (q *puppet) act(a *arena, name string, moved int) {
	q.moved = moved
	side := 0
	if q.Dir == Right {
		side = 3
	} else if q.Dir == Left {
		side = -3
	}
	if moved == 0 {
		side = side * 2 / 3
	}
	q.play(name)
	i, in := q.clip.key(q.clipT)
	if in == 0 && (q.clip.Loop || q.clipT < q.clip.Len) {
		for _, s := range q.clip.Keys[i].Sounds {
			a.sound(s, q.X>>8)
		}
	}
	q.pose = q.clip.At(q.clipT, &q.from)
	q.clipT++
	p := q.pose
	was := q.phase >> 15
	switch {
	case name == "climb":
		q.climb(a.g.W, &p)
	case moved > 0 && !glides[name]:
		q.stride(a.g.W, &p, name)
	}
	if was != q.phase>>15 {
		a.sound("step_stone", q.X>>8)
	}
	if q.Dir == Away {
		p.Back = true
	}
	if !p.Back {
		p.Side = side
	}
	if q.signT > 0 {
		q.signT--
		if p.Sign == "" {
			p.Sign = q.sign
		}
	}
	if a.g.Blind {
		return
	}
	q.flip = false
	if p.Side < 0 && q.mirrored(&p) {
		p.Side, p.Over, q.flip = -p.Side, true, true
	}
	q.pic = q.doll.Draw(&p, &q.o, a.T)
	q.px, q.py = p.X, p.Y
	if q.flip {
		q.px = -q.px
	}
}

// show draws him where he stands.
func (q *puppet) show(a *arena, o px.Opt) {
	if q.pic == nil {
		return
	}
	o.Flip = q.flip
	if o.Lit == 0 {
		o.Lit = 110
	}
	a.body(q.pic, q.X>>8+q.px, q.Y>>8+q.py-q.Z, o)
}
