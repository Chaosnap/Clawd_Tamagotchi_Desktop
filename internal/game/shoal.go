package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The fish in water that is cut open: how they look, and what goes on in their heads.

const (
	fmRoam  = iota // it has plans of its own
	fmLook         // the bait! it stands still and thinks
	fmCome         // it swims there
	fmPeck         // it pushes the bait with its nose
	fmBite         // it has it in its mouth
	fmFlee         // away from here
	fmPull         // it is on the hook and does not like it
	fmSpent        // it has given up
)

// swimmer is a fish in the water, or a thing from the bottom that hangs on the hook.
type swimmer struct {
	f        *Fish
	thing    string // instead: an item, or "chest"
	x, y     int    // the middle of its body, 1/256 of a pixel
	vx, vy   int
	goX, goY int // where it is on its way to, in pixels
	home     int // how deep it likes to be, in 1/256 of the depth
	dir      int // 1: to the right
	turn     int // ticks until it has turned round
	mood     int
	t        int // ticks in this mood
	left     int // ticks until it thinks of something else
	size     int // millimetres
	seed     int
	known    bool // he has caught one before
	shy      int  // ticks in which it does not want to hear of bait
	pecks    int  // how often it will still push the bait
	lead     *swimmer
	dx, dy   int // its place behind the one that leads
}

func (q *swimmer) set(mood, left int) { q.mood, q.t, q.left = mood, 0, left }

// ---- pictures

// fishPic holds the pictures of a fish that swims, head to the left: its tail goes to and fro.
type fishPic struct {
	f [4]*px.Pic
	m *px.Map
}

var fishPics = map[string]*fishPic{}

// upright: animals that move like a pump.
func upright(id string) bool {
	return strings.HasPrefix(id, "jellyfish") || id == "squid" || id == "octopus"
}

// crawls: animals that walk on the bottom.
func crawls(id string) bool { return id == "crayfish" || id == "lobster" || id == "turtle" }

func winds(id string) bool { return id == "eel" || id == "eel_glow" }

// grownTo tells how many times as large as in the book a fish is drawn.
func grownTo(f *Fish, size int) int {
	switch {
	case f.Rare == 5 || size < 420:
		return 1
	case size < 1150:
		return 2
	}
	return 3
}

func picOfFish(f *Fish, n int) *fishPic {
	key := f.ID + num(n)
	if q := fishPics[key]; q != nil {
		return q
	}
	q := &fishPic{}
	var p *px.Pic
	if f.Rare == 5 {
		p = cropped(px.Get("d_" + f.ID).F[0])
	} else {
		p, q.m = picOf(f.ID)
		if p = cropped(p); f.ID == "turtle" {
			p = mirrored(p)
		}
	}
	if n > 1 {
		p = enlarged(p, n)
	}
	for i := range q.f {
		k := [4]int{0, 1, 2, 1}[i] * max(n, p.W/22)
		switch {
		case crawls(f.ID):
			q.f[i] = p
		case upright(f.ID):
			q.f[i] = squeezed(p, k, true)
		default:
			q.f[i] = squeezed(p, k, false)
		}
	}
	fishPics[key] = q
	return q
}

// cropped copies the part of a picture that is not empty; its anchor is its middle.
func cropped(p *px.Pic) *px.Pic {
	x0, y0, w, h := p.Bounds()
	q := px.NewPic(w, h, w/2, h/2)
	for y := range h {
		copy(q.P[y*w:(y+1)*w], p.P[(y+y0)*p.Stride+x0:])
	}
	return q
}

func mirrored(p *px.Pic) *px.Pic {
	q := px.NewPic(p.W, p.H, p.W/2, p.H/2)
	for y := range p.H {
		for x := range p.W {
			q.P[y*p.W+x] = p.P[y*p.W+p.W-1-x]
		}
	}
	return q
}

// squeezed makes the tail k pixels shorter, or the lower part of what stands upright.
func squeezed(p *px.Pic, k int, up bool) *px.Pic {
	if k == 0 {
		return p
	}
	long := p.W
	if up {
		long = p.H
	}
	from := long * 9 / 16 // the head stays as it is
	part := long - from
	k = min(k, part-1)
	w, h := p.W-k, p.H
	if up {
		w, h = p.W, p.H-k
	}
	q := px.NewPic(w, h, p.W/2, p.H/2)
	at := func(i int) int {
		if i < from {
			return i
		}
		return from + (i-from)*part/(part-k)
	}
	for y := range h {
		for x := range w {
			if up {
				q.P[y*w+x] = p.P[at(y)*p.W+x]
			} else {
				q.P[y*w+x] = p.P[y*p.W+at(x)]
			}
		}
	}
	return q
}

// enlarged makes a picture two or three times as large and keeps its slanting edges sharp.
func enlarged(p *px.Pic, n int) *px.Pic {
	q := px.NewPic(p.W*n, p.H*n, p.W*n/2, p.H*n/2)
	at := func(x, y int) uint8 {
		if x < 0 || y < 0 || x >= p.W || y >= p.H {
			return 0
		}
		return p.P[y*p.W+x]
	}
	for y := range p.H {
		for x := range p.W {
			e, up, dn, le, ri := at(x, y), at(x, y-1), at(x, y+1), at(x-1, y), at(x+1, y)
			set := func(i, j int, c uint8) { q.P[(y*n+j)*q.W+x*n+i] = c }
			for j := range n {
				for i := range n {
					set(i, j, e)
				}
			}
			if up == dn || le == ri {
				continue
			}
			if le == up {
				set(0, 0, le)
			}
			if up == ri {
				set(n-1, 0, ri)
			}
			if le == dn {
				set(0, n-1, le)
			}
			if dn == ri {
				set(n-1, n-1, ri)
			}
			if n < 3 {
				continue
			}
			nw, ne, sw, se := at(x-1, y-1), at(x+1, y-1), at(x-1, y+1), at(x+1, y+1)
			if le == up && e != ne || up == ri && e != nw {
				set(1, 0, up)
			}
			if le == up && e != sw || le == dn && e != nw {
				set(0, 1, le)
			}
			if up == ri && e != se || dn == ri && e != ne {
				set(2, 1, ri)
			}
			if le == dn && e != se || dn == ri && e != sw {
				set(1, 2, dn)
			}
		}
	}
	return q
}

// half gives half of its width and height.
func (q *swimmer) half() (int, int) {
	if q.f == nil {
		return 6, 5
	}
	if winds(q.f.ID) {
		return 14, 3
	}
	p := picOfFish(q.f, grownTo(q.f, q.size)).f[0]
	return p.W / 2, p.H / 2
}

// mouth is the point with which it takes the bait.
func (q *swimmer) mouth() (int, int) {
	w, h := q.half()
	switch {
	case q.f == nil:
		return q.x >> 8, q.y>>8 - h
	case upright(q.f.ID):
		return q.x >> 8, q.y>>8 - h/2
	}
	return q.x>>8 + q.dir*(w-1), q.y>>8 + h/4
}

var beads = map[[3]int]*px.Pic{}

// bead is a small block of one colour.
func bead(c uint8, w, h int) *px.Pic {
	key := [3]int{int(c), w, h}
	q := beads[key]
	if q == nil {
		q = px.NewPic(w, h, w/2, h/2)
		q.Rect(-(w / 2), -(h / 2), w, h, c)
		beads[key] = q
	}
	return q
}

// draw puts it into the picture.
func (q *swimmer) draw(v *View, c *cut, t int) {
	x, y := q.x>>8, q.y>>8+px.Sin(t*3+q.seed)>>14
	o := px.Opt{Lit: min(c.lit()+36, 250), Tint: c.shade(x, clamp(y, c.Top+1, c.Top+c.Deep)), TintA: clamp(26+(y-c.Top)*60/c.Deep, 0, 90)}
	if y < c.Top { // it is in the air
		o.Tint, o.TintA, o.Lit = 0, 0, 120
	}
	if q.f == nil {
		p, m := picOf(q.thing)
		if q.thing == "chest" {
			p, m = px.Get("d_chest").F[0], nil
		}
		if p != nil {
			o.Map = m
			e := *p
			e.AX, e.AY = p.W/2, p.H/2
			v.Put(&e, x, y, o)
		}
		return
	}
	id := q.f.ID
	glows := uint32(0)
	switch id {
	case "jellyfish_glow", "legend_ice":
		glows = px.RGB(150, 220, 255)
	case "eel_glow":
		glows = px.RGB(120, 255, 190)
	case "anglerfish":
		glows = px.RGB(255, 226, 130)
	case "legend_fire":
		glows = px.RGB(255, 140, 60)
	case "legend_void":
		glows = px.RGB(190, 130, 255)
	}
	if glows != 0 && y > c.Top {
		o.TintA, o.Lit = o.TintA/3, 200
		v.Light(Glow{X: x, Y: y, R: 26, Col: glows, A: 90 + px.Sin(t*2+q.seed)>>10, H: 0}, false, nil)
	}
	if !q.known && q.f.Rare > 2 && q.mood < fmPull && y > c.Top { // whoever has not been caught yet is only a shadow
		o.Tint, o.TintA = px.Mix(c.tones[c.n+1], px.RGB(10, 14, 34), 90), 226
		if glows != 0 {
			o.Lit = 160
		}
	}
	fast := 5 + (abs(q.vx)+abs(q.vy))/26
	if q.mood == fmPull {
		fast = 26
	} else if q.mood == fmSpent {
		fast = 3
	}
	if winds(id) {
		q.drawEel(v, x, y, t*fast/3, o)
		return
	}
	n := grownTo(q.f, q.size)
	l := picOfFish(q.f, n)
	p := l.f[(t*fast/48+q.seed)&3]
	o.Map, o.Flip = l.m, q.dir > 0
	if q.turn > 0 { // from the front it is thin
		k := abs(q.turn-turnTicks/2) + 2
		if o.W, o.H = max(3, p.W*k/(turnTicks/2+2)), p.H; q.turn > turnTicks/2 {
			o.Flip = !o.Flip
		}
	}
	if q.mood == fmSpent && !upright(id) && y > c.Top { // it lies on its side, a little
		o.Upside = t/50&3 == 0
	}
	v.Put(p, x, y, o)
}

const turnTicks = 12

// drawEel: a body that winds.
func (q *swimmer) drawEel(v *View, x, y, t int, o px.Opt) {
	a, b, eye := px.Sand[1], px.Sand[2], px.Ink[0]
	if q.f.ID == "eel_glow" {
		a, b, eye = px.Mint[3], px.Mint[4], px.Ink[1]
	}
	long := clamp(q.size/24, 20, 38)
	for i := long; i >= 0; i-- { // from the tail to the head
		u := x + q.dir*(long/2-i)
		d := px.Sin(t*2-i*17) * min(i+3, 12) / 12 * 5 / 2 >> 14
		n := 3
		if i > long*3/4 {
			n = 2
		}
		if i == 0 {
			n = 2
		}
		v.Put(bead(a, 1, n), u, y+d, o)
		if n == 3 {
			v.Put(bead(b, 1, 1), u, y+d+1, o)
		}
		if i == 2 {
			v.Put(bead(eye, 1, 1), u, y+d-1, o)
		}
	}
}

// ---- what they like

// tastes tells for every fish which bait it likes, the best one first: w worms, g grain, b fruit, m meat, l light, c cheese, p plants,
// h chili, $ coins.
var tastes = map[string]string{
	"minnow": "wg", "perch": "wm", "trout": "wm", "salmon": "ml", "silverfish": "gw", "tench": "gw", "pike": "m", "loach": "wp", "catfish": "cm", "goldfish": "gb", "koi": "bg", "moonfish": "lb",
	"eel": "mw", "eel_glow": "lm", "bubblefish": "bp", "rainbowfin": "bw", "cherryfish": "b", "maplefish": "gb", "icetrout": "lm", "swamppike": "mp", "sardine": "wp", "mackerel": "mw", "snapper": "m",
	"seabream": "bm", "flounder": "mw", "clownfish": "pw", "puffer": "mb", "boxfish": "gp", "tuna": "m", "barracuda": "m", "anglerfish": "lm", "jellyfish": "pl", "jellyfish_glow": "l", "squid": "ml",
	"octopus": "cm", "shrimp": "pw", "crayfish": "cm", "lobster": "cm", "turtle": "pb", "cachecarp": "gc", "phish": "$w", "nullpike": "lm", "forkfish": "bw", "springfin": "pw", "coppercarp": "$g",
	"bitbass": "$l", "legend_moss": "pg", "legend_king": "bm", "legend_fire": "h", "legend_ice": "ml", "legend_void": "$l",
}

// baitList: what can be put on a hook; the letter says to which taste it belongs.
var baitList = []struct {
	ID    string
	Taste byte
}{{"bait", 'w'}, {"corn", 'g'}, {"wheat", 'g'}, {"rice", 'g'}, {"berry", 'b'}, {"strawberry", 'b'}, {"blueberry", 'b'}, {"cherry", 'b'}, {"shrimp", 'm'}, {"minnow", 'm'}, {"sardine", 'm'}, {"clam", 'm'},
	{"mushroom_glow", 'l'}, {"cheese", 'c'}, {"seaweed", 'p'}, {"chili", 'h'}, {"coin", '$'}}

func tasteOf(id string) byte {
	for _, b := range baitList {
		if b.ID == id {
			return b.Taste
		}
	}
	return 0
}

// likes tells how much a fish likes a bait, 0..3.
func likes(f *Fish, bait string) int {
	if f.ID == bait {
		return 0
	}
	k := tasteOf(bait)
	switch i := strings.IndexByte(tastes[f.ID], k); {
	case k == 0:
		return 0
	case i == 0:
		return 3
	case i > 0:
		return 2
	case k == 'w' && f.Rare < 4: // a worm is a worm
		return 1
	}
	return 0
}

// ---- how they come and go

// stock fills the water.
func (a *angling) stock() {
	n := 6
	if a.c.Deep > 80 {
		n = 9
	}
	for range n {
		a.arrive(true)
	}
}

// lot chooses a fish that is about in this water at this hour; not more than two of a kind.
func (a *angling) lot() *Fish {
	w := a.w
	for range 6 {
		f := w.bites(a.c.Fish, 4)
		if f == nil {
			return nil
		}
		n := 0
		for _, q := range a.fish {
			if q.f == f && q.lead == nil {
				n++
			}
		}
		if n < 2 {
			return f
		}
	}
	return nil
}

// legend tells which of the great ones could come now.
func (a *angling) legend() *Fish {
	for _, f := range Fishes {
		if f.Rare == 5 && strings.Contains(f.Where, a.c.Fish) && awake(f.Seasons, f.From, f.To, a.w.season(), a.w.Clock.Min()) {
			return f
		}
	}
	return nil
}

func (a *angling) arrive(inside bool) {
	f := a.lot()
	if f == nil {
		return
	}
	a.bring(f, inside)
	if f.ID == "minnow" || f.ID == "sardine" { // they never come alone
		l := a.fish[len(a.fish)-1]
		for i := range a.w.rnd.In(3, 5) {
			q := a.bring(f, inside)
			q.lead, q.dx, q.dy = l, 9+i*8+a.w.rnd.N(5), a.w.rnd.In(-9, 9)
			q.x, q.y = l.x-l.dir*q.dx<<8, l.y+q.dy<<8
		}
	}
}

// bring puts a fish into the water: somewhere, or at the far edge.
func (a *angling) bring(f *Fish, inside bool) *swimmer {
	c, r := a.c, a.w.rnd
	q := &swimmer{f: f, seed: r.N(256), dir: 1 - 2*r.N(2), known: a.w.Found[f.ID] != nil}
	q.size = f.Min + (f.Max-f.Min)*(r.N(50)+r.N(51))/100
	switch f.Move {
	case 'c':
		q.home = r.In(80, 170)
	case 'd':
		q.home = r.In(50, 150)
	case 's':
		q.home = 256
	case 'f':
		q.home = r.In(24, 90)
	default:
		q.home = r.In(60, 200)
	}
	x := r.In(c.from()+24, c.W-10)
	if !inside {
		x, q.dir = c.W+26, -1
	}
	q.goX, q.goY = x, a.depth(q, x)
	q.x, q.y = x<<8, q.goY<<8
	q.set(fmRoam, r.N(80))
	a.fish = append(a.fish, q)
	return q
}

// depth gives the row in which a fish likes to swim at a column.
func (a *angling) depth(q *swimmer, x int) int {
	c := a.c
	_, h := q.half()
	low := c.floor(x) - h
	if q.home >= 256 {
		return low + 1
	}
	return clamp(c.Top+4+h+(c.Deep-8)*q.home>>8, c.Top+4+h, max(low-2, c.Top+4+h))
}

// ---- how they swim

// steer turns its way towards a point; speed in 1/256 of a pixel per tick.
func (q *swimmer) steer(x, y, speed int) {
	dx, dy := (x<<8-q.x)>>4, (y<<8-q.y)>>4
	d := dist(dx, dy) + 1
	if d < 160 { // it arrives gently
		speed = speed * (d + 24) / 184
	}
	q.vx += (dx*speed/d - q.vx) / 9
	q.vy += (dy*speed/d - q.vy) / 9
}

// float moves it on and keeps it in the water.
func (a *angling) float(q *swimmer) {
	c := a.c
	q.x += q.vx
	q.y += q.vy
	hw, hh := q.half()
	if q.turn > 0 {
		q.turn--
	} else if abs(q.vx) > 26 && sgn(q.vx) != q.dir {
		q.dir, q.turn = sgn(q.vx), turnTicks
	}
	x := q.x >> 8
	if lo := c.from() + hw + 1; x < lo && q.mood < fmPull {
		q.x, q.vx = lo<<8, abs(q.vx)/2
	}
	top, low := (c.Top+2+hh)<<8, (c.floor(x)-hh+1)<<8
	if q.y > low {
		q.y, q.vy = low, min(q.vy, 0)
	}
	if q.y < top && q.mood < fmPull {
		q.y, q.vy = top, max(q.vy, 0)
	}
}

func swims(f *Fish) int {
	switch {
	case crawls(f.ID):
		return 26
	case upright(f.ID):
		return 36
	}
	switch f.Move {
	case 'c':
		return 62
	case 'd':
		return 92
	case 's':
		return 44
	case 'f':
		return 54
	}
	return 84
}

// swim lets a fish live for a tick; false: it has gone.
func (a *angling) swim(q *swimmer) bool {
	c, r := a.c, a.w.rnd
	x, y := q.x>>8, q.y>>8
	hx, hy := a.hx>>8, a.hy>>8
	q.t++
	q.left--
	q.shy = max(0, q.shy-1)
	mx, my := q.mouth()
	switch q.mood {
	case fmRoam:
		if l := q.lead; l != nil {
			if l.mood == fmFlee || l.mood >= fmPull {
				q.lead = nil
				q.set(fmFlee, 50+r.N(40))
				break
			}
			q.steer(l.x>>8-l.dir*q.dx, l.y>>8+q.dy+px.Sin(q.t*2+q.seed)*3>>14, swims(q.f)*3/2)
		} else {
			if q.left <= 0 || abs(q.goX-x)+abs(q.goY-y) < 4 {
				a.plan(q)
			}
			sp := swims(q.f)
			if q.f.Move == 'd' && q.left > 100 { // a dash
				sp *= 4
			}
			if upright(q.f.ID) { // it pumps
				sp = max(8, sp+px.Sin(q.t*4+q.seed)*60>>14)
			}
			q.steer(q.goX, q.goY, sp)
		}
		if a.st == stSink && a.who == nil && q.shy == 0 && a.t > 24 && (a.T+q.seed)%10 == 0 {
			if k, d := likes(q.f, a.armed), dist(hx-x, hy-y); d < a.sees(q, k) && r.P(24+k*14) {
				q.lead = nil
				q.set(fmLook, r.In(26, 60))
				a.who = q
				if q.f.Rare == 5 {
					a.say(T("The water holds its breath.", "水屏住了呼吸。"))
				}
			}
		}
	case fmLook: // it turns to the bait and thinks
		q.steer(x+sgn(hx-x)*2, y, 34)
		if q.left <= 0 {
			if k := likes(q.f, a.armed); r.P(44 + 18*k) {
				q.set(fmCome, 0)
				q.pecks = r.N(3) + b2i(q.f.Rare > 2) - b2i(k == 3)
			} else {
				a.lose(q, 260)
			}
		}
	case fmCome:
		q.steer(hx-(mx-x), hy-(my-y), 60+min(q.t, 90)+20*b2i(q.f.Move == 'd'))
		switch d := dist(hx-mx, hy-my); {
		case d < 4:
			q.set(fmPeck, r.In(18, 44))
		case q.t > 420 || d > 120:
			a.lose(q, 200)
		case a.pace > 190 && q.f.Move != 'd' && q.f.Move != 'm' && r.P(3): // too fast for a calm fish
			a.lose(q, 200)
		}
	case fmPeck: // it stands before the bait; now and then it pushes it
		q.steer(hx-(mx-x), hy-(my-y), 70)
		if q.left > 0 {
			break
		}
		if q.pecks <= 0 {
			a.bitten(q)
			break
		}
		q.pecks--
		q.left = r.In(24, 62)
		a.nudged = 12
		a.w.g.Sound("tick")
		a.bubbles(hx, hy, 2)
	case fmFlee:
		q.steer(q.goX, q.goY, 420)
		if q.left <= 0 {
			q.set(fmRoam, 0)
		}
	}
	a.float(q)
	return q.x>>8 < c.W+40 || q.mood >= fmBite && q.mood != fmFlee
}

// plan: where to now?
func (a *angling) plan(q *swimmer) {
	c, r := a.c, a.w.rnd
	x := q.x >> 8
	q.left = r.In(80, 240)
	if q.f.Move == 's' && r.P(55) || r.P(12) { // it stays for a while
		q.goX, q.goY = x, a.depth(q, x)
		return
	}
	to := c.W - 12
	if r.P(9) { // away, out of the picture
		to = c.W + 60
	}
	q.goX = clamp(x+r.In(-90, 90), c.from()+14, to)
	if q.f.Move == 'd' && r.P(45) {
		q.left = 130
	}
	if q.goY = a.depth(q, min(q.goX, c.W-1)); q.home < 256 {
		q.goY = clamp(q.goY+r.In(-12, 12), c.Top+8, max(c.Top+8, c.floor(min(q.goX, c.W-1))-4))
	}
}

// sees: from how far away a fish notices the bait, in pixels.
func (a *angling) sees(q *swimmer, like int) int {
	n := 16 + like*20 + a.w.rank(Fishing)*2 + 22*b2i(a.twitch > 0)
	switch q.f.Rare {
	case 4:
		n = n * 3 / 4
	case 5:
		n = n * 2 / 3 * b2i(like > 1)
	}
	return n
}

// lose: it is no longer interested, and swims away.
func (a *angling) lose(q *swimmer, shy int) {
	q.shy = shy
	q.set(fmRoam, 0)
	if a.who == q {
		a.who = nil
	}
}

// scare: it takes flight.
func (a *angling) scare(q *swimmer) {
	r := a.w.rnd
	x := q.x >> 8
	q.goX = clamp(x+[]int{-110, 110}[b2i(q.x >= a.hx)], a.c.from()+10, a.c.W+30)
	q.goY = clamp(q.y>>8+r.In(-20, 30), a.c.Top+10, a.c.Top+a.c.Deep)
	q.shy = 500
	q.set(fmFlee, 60)
	if a.who == q {
		a.who = nil
	}
	a.bubbles(x, q.y>>8, 5)
}
