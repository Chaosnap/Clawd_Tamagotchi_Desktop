package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Who and what comes by for a while and belongs to nobody: things that scripts move about, and other crabs.

// prop is a picture that a script moves: a parcel on a balloon, a saucer, a whale. X and Y are the point of the ground below it.
type prop struct {
	Place   *Place
	S       *px.Sprite
	X, Y, Z int
	Flip    bool
	Map     *px.Map
	Low     int // so many rows of it are under water
	Alpha   int // how much one sees through it
	Lit     int
	Far     bool // stands behind everything
	Still   int  // 1 and more: this picture of the sprite instead of a moving one
	Then    func(v *View)
}

// bring puts a prop into a place.
func (w *World) bring(name string, p *Place, x, y, z int) *prop {
	q := &prop{Place: p, S: px.Get(name), X: x, Y: y, Z: z, Lit: 60}
	w.props = append(w.props, q)
	return q
}

// dismiss takes it away.
func (w *World) dismiss(l ...*prop) {
	for _, q := range l {
		for i, o := range w.props {
			if o == q {
				w.props = append(w.props[:i], w.props[i+1:]...)
				break
			}
		}
	}
}

func (q *prop) Feet() (int, int) {
	if q.Far {
		return q.X, -1000
	}
	return q.X, q.Y
}

func (q *prop) Draw(v *View) {
	if q.Alpha > 250 {
		if q.Then != nil {
			q.Then(v)
		}
		return
	}
	p := q.S.At(v.T)
	if q.Still > 0 {
		p = q.S.F[(q.Still-1)%len(q.S.F)]
	}
	o := *p
	o.AX, o.AY = p.W/2, p.H
	k := px.Opt{Flip: q.Flip, Map: q.Map, Alpha: q.Alpha, Lit: q.Lit}
	if q.Low > 0 {
		off := v.C.Clip(0, 0, ViewW, v.SY(q.Y))
		v.Body(&o, q.X, q.Y-q.Z+q.Low, q.Y, k)
		off()
	} else {
		if q.Z < 40 && q.Alpha == 0 {
			v.Blot(q.X, q.Y-1, max(3, p.W/2-2-q.Z/6), 1, 50)
		}
		v.Body(&o, q.X, q.Y-q.Z, q.Y, k)
		if q.Alpha == 0 {
			v.Shadow(&o, q.X, q.Y, q.Z, 6, q.Flip)
		}
	}
	if q.Then != nil {
		q.Then(v)
	}
}

// guest is another crab, with a colour and clothes of its own.
type guest struct {
	Actor
	doll   *Doll
	o      Outfit
	pic    *px.Pic
	flip   bool
	px, py int
	low    int
}

// invite lets a crab come to a place.
func (w *World) invite(o Outfit, p *Place, x, y int) *guest {
	q := &guest{Actor: Actor{ID: "guest", Speed: 180, Wide: 12}, doll: NewDoll(), o: o}
	q.put(p, x, y)
	w.guests = append(w.guests, q)
	return q
}

// part says goodbye to it.
func (w *World) part(q *guest) {
	for i, o := range w.guests {
		if o == q {
			q.stop()
			w.guests = append(w.guests[:i], w.guests[i+1:]...)
			return
		}
	}
}

func (q *guest) tick(w *World) {
	if q.script != nil {
		q.moved = 0
		q.script.Step()
	}
	if q.bubbleT > 0 {
		q.bubbleT--
	}
	q.dress(w)
	if q.signT > 0 {
		q.signT--
	}
}

// dress draws it as it stands at the moment.
func (q *guest) dress(w *World) {
	p := q.animate(w)
	if q.signT > 0 && p.Sign == "" {
		p.Sign = q.sign
	}
	if w.g.Blind {
		return
	}
	q.flip = false
	if p.Side < 0 && q.mirrored(&p) {
		p.Side, q.flip = -p.Side, true
	}
	q.pic = q.doll.Draw(&p, &q.o, w.T)
	q.px, q.py = p.X, p.Y
	if q.flip {
		q.px = -q.px
	}
}

func (q *guest) Draw(v *View) {
	if q.pic == nil || q.Unseen {
		return
	}
	x, y := q.Px()
	v.Blot(x, y-1, max(4, 8-q.Z/8), 1, 50)
	v.Body(q.pic, x+q.px, y+q.py-q.Z+q.low, y, px.Opt{Flip: q.flip, Alpha: q.Ghostly, Lit: 130})
	if q.Ghostly == 0 {
		v.Shadow(q.pic, x+q.px, y, q.Z-q.py-q.low, 6, q.flip)
	}
}

// company of the moment: everybody and everything that has come by here.
func (w *World) passing() (l []Drawable) {
	for _, q := range w.props {
		if q.Place == w.here {
			l = append(l, q)
		}
	}
	for _, q := range w.guests {
		if q.Place == w.here {
			l = append(l, q)
		}
	}
	return
}
