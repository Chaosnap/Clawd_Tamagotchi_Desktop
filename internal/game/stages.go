package game

import (
	"math"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The title plays on small stages: corners of the valley by night, each with one warm light and with everybody round it. They take turns,
// another one comes whenever the game is opened. A stage is a px.Diorama, so light and shadows are worked out for every pixel; who
// stands on it lives by scripts like everybody else, but nothing of it is saved, and nobody can be steered.
//
// Every scene begins in the dark. Then Clawd makes light, and the word comes.

// stageIDs in the order in which they take turns, and what the settings call them.
var stageIDs = []string{"camp", "room", "stall", "spring", "pier"}
var stageNames = []Tx{T("Camp fire", "湖边篝火"), T("Snowed in", "下雪的家"), T("Night stall", "星空夜宵摊"), T("Hot spring", "雪中温泉"), T("Lanterns", "放灯的码头")}

type stage struct {
	id     string
	g      *Game  // for the sounds
	w      *World // lets the scripts run and knows the date; there is no land in it
	d      *px.Diorama
	t      int
	lit    int // the tick in which it gets light; the word comes after that
	bright bool
	amb    [3]float32 // the light that is everywhere, when the lamps are on
	hero   *mime
	cast   []*mime
	lights []*glimmer
	motes  []mote
	rnd    *Rand
	step   string           // the sound of a step
	live   func()           // what moves besides the figures
	over   func()           // what is painted over them
	hears  func(h *hearing) // what is in the air
	sky    *nightSky
	star   [3]int // a shooting star: ticks that are left, and where it began
}

// newStage builds a scene; bright: its light is on already.
func newStage(g *Game, id string, bright bool) *stage {
	q := &stage{id: id, g: g, bright: bright, rnd: NewRand(uint64(g.T)*31 + uint64(len(id))), step: "step_grass"}
	w := newWorld("", [2]int{}, false, 7)
	if h := g.heads(false)[clamp(g.Set.Last, 1, Slots)]; h != nil && !h.Clock.Own {
		w.Seed = h.Seed // the weather is that of the world of the player
	}
	w.live = live{g: g, here: &Place{ID: "stage"}, places: map[string]*Place{}, rnd: q.rnd, hero: &Hero{}, theatre: q}
	w.Clock.Civ = civil(g.In.Now)
	q.w = w
	switch id {
	case "room":
		q.room()
	case "stall":
		q.stall()
	case "spring":
		q.spring()
	case "pier":
		q.pier()
	default:
		q.camp()
	}
	if bright {
		q.t = q.lit + 120
	}
	q.amb = q.d.Amb
	q.d.Shade(320, 60, 290, 50, .40)  // behind the word
	q.d.Shade(320, 326, 380, 42, .40) // and behind the menu
	q.d.Veil = px.RGB(8, 8, 32)
	q.d.Build()
	return q
}

// begins makes the empty stage. The ground begins at the row edge; everything has the colours of one season, whatever the calendar says.
func (q *stage) begins(edge int, s Season) *px.Diorama {
	paintSeason(s, s, 0)
	q.d = px.NewDiorama(edge)
	return q.d
}

// hurry: the light is on, and he has long been doing something else.
func (q *stage) hurry() {
	if q.t < q.lit+120 {
		q.t, q.bright = q.lit+120, true
		q.hero.does(q.hero.act)
	}
}

// close ends the scripts.
func (q *stage) close() {
	for _, m := range q.cast {
		m.script.Kill()
	}
}

// tick lets everything on it move. The eye never does, and neither does what is built: whoever stands there breathes, looks about and
// walks, and one sees it best against something that keeps still.
func (q *stage) tick() {
	q.t++
	for i, l := range q.lights {
		l.Now = (l.low + (1-l.low)*q.on(l.at, l.n)) * (1 + l.wild*flicker(q.t+i*131))
	}
	on := .55 + .45*q.on(q.lit, 60)
	for i, v := range q.amb {
		q.d.Amb[i] = v * on
	}
	if q.star[0] > 0 {
		q.star[0]--
	}
	if q.live != nil {
		q.live()
	}
	for _, m := range q.cast {
		m.tick()
	}
	q.drift()
}

// paint shows the moment; fade: 0 is black, 256 all of it.
func (q *stage) paint(dst *px.Canvas, fade int) {
	q.d.Plain, q.d.Fade = q.g.Set.Simple, fade
	q.d.Paint(dst, q.t, func() {
		if q.over != nil {
			q.over()
		}
		q.drawMotes()
	})
}

// on rises from 0 to 1 while something is switched on.
func (q *stage) on(at, n int) float32 {
	v := float32(q.t-at) / float32(max(n, 1))
	v = max(0, min(1, v))
	return v * v * (3 - 2*v)
}

// swell goes slowly from -1 to 1 and back.
func swell(t, period int) float32 {
	return float32(math.Sin(float64(t%period) * 2 * math.Pi / float64(period)))
}

// flicker is how a flame trembles, -1..1.
func flicker(t int) float32 {
	v := float64(t)
	return float32(.5*math.Sin(v*.19) + .3*math.Sin(v*.37+1) + .2*math.Sin(v*.93+2))
}

// ---- building

// glimmer is a lamp that somebody switches on, and that is never quite still.
type glimmer struct {
	*px.Flame
	at, n int
	wild  float32
	low   float32 // so bright it is before that, 0..1
}

func shine(r, g, b float32) [3]float32 { return [3]float32{r / 255, g / 255, b / 255} }

// lamp puts a light at a point; a is how strong it is, r how far it reaches.
func (q *stage) lamp(x, y, z float32, col [3]float32, a, r float32) *glimmer {
	l := &glimmer{Flame: &px.Flame{X: x, Y: y, Z: z, Col: col, A: a, R: r, Size: 2.2}, wild: .05}
	q.lights = append(q.lights, l)
	q.d.Lamps = append(q.d.Lamps, l.Flame)
	return l
}

// soft makes a lamp one that throws no shadows and only fills the dark a little.
func (l *glimmer) soft() *glimmer {
	l.Soft, l.wild = true, l.wild*.6
	return l
}

// goes on at a tick and takes n of them.
func (l *glimmer) goes(at, n int) *glimmer {
	l.at, l.n = at, n
	return l
}

// put sets a thing on a column and a row of the picture, n pixels of the screen for each of its own.
func (q *stage) put(name string, col, row float32, n int) *px.Card {
	x, z := px.Place(col, row)
	return q.set(name, x, z, n)
}

// set does the same for a point of the ground.
func (q *stage) set(name string, x, z float32, n int) *px.Card {
	s := px.Get(name)
	c := &px.Card{Pic: s.F[0], X: x, Z: z, N: n, T: s.T}
	if len(s.F) > 1 {
		c.More = s.F[1:]
	}
	q.d.Cards = append(q.d.Cards, c)
	return c
}

// tufts of grass, columns and rows and how large.
func (q *stage) tufts(l ...[3]int) {
	for i, p := range l {
		c := q.put("st_tuft"+num(i&1), float32(p[0]), float32(p[1]), p[2])
		c.More, c.T, c.Thin = []*px.Pic{px.Get("st_tuft" + num(1-i&1)).F[0]}, 70+i*13, true
	}
}

// bulbs hangs a string of little lamps between two points of the picture; they light up one by one.
func (q *stage) bulbs(z float32, ax, ay, bx, by, sag float64, n, at int) {
	d := q.d
	cols := [3]uint32{px.RGB(255, 206, 112), px.RGB(255, 164, 84), px.RGB(255, 226, 160)}
	point := func(t float64) (int, int) {
		return int((ax + (bx-ax)*t) * 2), int((ay + (by-ay)*t + sag*4*t*(1-t)) * 2)
	}
	d.Cast = append(d.Cast, &px.Card{Z: z, Draw: func() {
		for i := range n*26 + 1 {
			x, y := point(float64(i) / float64(n*26))
			d.Dot(x, y, 1, px.RGB(20, 16, 36), 218, false)
		}
		for i := range n {
			x, y := point((float64(i) + .5) / float64(n))
			on := q.on(at+i*5, 6)
			col := px.Mix(px.RGB(92, 82, 96), cols[i%3], int(on*256))
			for j := range 6 {
				for k := -2; k < 2; k++ {
					if (j == 0 || j == 5) && (k == -2 || k == 1) {
						continue
					}
					d.Dot(x+k, y+2+j, 1, col, 256, on > .5)
				}
			}
		}
	}})
}

// ---- who is there

// mime is somebody on a stage: a crab, painted anew in every moment, or one of the others, who has a few pictures.
type mime struct {
	Actor
	q    *stage
	c    *px.Card
	doll *Doll
	wear Outfit
	name string  // of his pictures: k_otto
	look string  // which of them: "" as usual, shut, laugh...
	z    float32 // how far away he is
	lift float32 // how high he sits
	beat int     // ticks of a breath, 0: one cannot see it
	hop  int     // ticks for which he goes on hopping
	off  int     // so that not all do the same at the same time
	wink int     // ticks until he shuts his eyes for a moment
	act  func(s *S)
}

func (q *stage) enters(m *mime, x, z float32, n int) *mime {
	m.q, m.X, m.z, m.off = q, int(x*256), z, len(q.cast)*47
	m.wink = 100 + q.rnd.N(200)
	m.c = &px.Card{Kind: px.CardBody, X: x, Z: z, N: n}
	q.cast = append(q.cast, m)
	q.d.Cast = append(q.d.Cast, m.c)
	return m
}

// crab lets somebody like Clawd come.
func (q *stage) crab(o Outfit, x, z float32, n int) *mime {
	m := q.enters(&mime{Actor: Actor{Dir: Front}, doll: NewDoll(), wear: o}, x, z, n)
	m.c.Live, m.c.Pic = true, m.doll.Draw(&Pose{}, &m.wear, 0)
	return m
}

// friend lets one of the others come.
func (q *stage) friend(name string, x, z float32, n int) *mime {
	m := q.enters(&mime{Actor: Actor{Dir: Right}, name: name, beat: 170}, x, z, n)
	m.c.Pic = m.pic("")
	return m
}

// sits puts somebody on a thing: so far beside its middle, and so high in pixels of his own.
func (m *mime) sits(on *px.Card, dx, high float32) *mime {
	m.X, m.z, m.lift = int((on.X+dx)*256), on.Z-.05, high
	return m
}

// left turns somebody round.
func (m *mime) left() *mime {
	m.Dir = Left
	return m
}

// bathes: only what is above the water can be seen.
func (m *mime) bathes(deep float32) *mime {
	m.lift, m.c.Clip, m.c.Thin = -deep, true, true
	return m
}

// does gives somebody a script.
func (m *mime) does(f func(s *S)) *mime {
	m.act = f
	m.q.w.run(&m.Actor, true, f)
	return m
}

// secondLooks are kept as the second picture of the usual sprite.
var secondLooks = map[string]string{"k_hoot_shut": "k_hoot", "k_hoot_read_shut": "k_hoot_read", "k_fern_sing": "k_fern", "k_moss_in": "k_moss", "k_pagu_rest": "k_pagu"}

func (m *mime) pic(look string) *px.Pic {
	if look == "" {
		return px.Get(m.name).F[0]
	}
	if n := secondLooks[m.name+"_"+look]; n != "" {
		return px.Get(n).F[1]
	}
	return px.Get(m.name + "_" + look).F[0]
}

// shut gives the picture of a look with closed eyes, if there is one.
func (m *mime) shut(look string) string {
	n := "shut"
	if look != "" {
		n = look + "_shut"
	}
	if secondLooks[m.name+"_"+n] != "" || px.Has(m.name+"_"+n) {
		return n
	}
	return look
}

func (m *mime) tick() {
	q := m.q
	m.moved = 0
	m.script.Step()
	up := float32(0)
	if m.hop > 0 {
		m.hop--
		up = float32(m.hop*(16-m.hop)*6/64) + .5
	}
	c := m.c
	c.X, c.Z = float32(m.X)/256, m.z
	if m.doll != nil {
		p := m.animate(q.w)
		c.Flip = p.Side < 0 && m.mirrored(&p)
		dx := float32(p.X)
		if c.Flip {
			p.Side, p.Over, dx = -p.Side, true, -dx
		}
		low := float32(p.Low)
		p.Low = 0
		if !q.g.Blind && !q.g.skip {
			c.Pic = m.doll.Draw(&p, &m.wear, q.t)
		}
		c.X += dx
		c.Lift = m.lift + float32(int(up)-p.Y) - low
		return
	}
	look := m.look
	if m.wink--; m.wink < 6 {
		if look = m.shut(look); m.wink < 0 {
			m.wink = 130 + q.rnd.N(260)
		}
	}
	c.Pic, c.Flip, c.Lift = m.pic(look), m.Dir == Left, m.lift+float32(int(up))
	if m.beat > 0 && (q.t+m.off)/(m.beat/2)&1 == 1 {
		c.Pic = sunk(c.Pic)
	}
}

var exhaled = map[*px.Pic]*px.Pic{}

// sunk is the picture of somebody who breathes out: a row of his belly is gone, and what is above it sits lower by it.
func sunk(p *px.Pic) *px.Pic {
	if q := exhaled[p]; q != nil {
		return q
	}
	q := px.NewPic(p.W, p.H, p.AX, p.AY)
	for y := range p.H {
		from := y
		if y <= p.H*2/3 {
			from--
		}
		if from >= 0 {
			copy(q.P[y*q.Stride:y*q.Stride+p.W], p.P[from*p.Stride:from*p.Stride+p.W])
		}
	}
	exhaled[p] = q
	return q
}

// shows gives somebody another look for a while.
func (m *mime) shows(s *S, look string, n int) {
	was := m.look
	m.look = look
	s.Wait(n)
	m.look = was
}

// paces goes along the stage to x, v pixels in 256 ticks.
func (m *mime) paces(s *S, x float32, v int) {
	m.set = ""
	to := int(x * 256)
	for abs(to-m.X) > v {
		m.Dir = Right
		if to < m.X {
			m.Dir = Left
		}
		m.X += sgn(to-m.X) * v
		m.moved = v
		s.Wait(1)
	}
	m.X = to
}

// head is the point over somebody, on the screen.
func (m *mime) head() (x, y int, ok bool) {
	bx, by, bw, bh := m.q.d.Box(m.c)
	return bx + bw/2, by, bh > 0
}

// touched looks whom a point of the screen meets: he hops and is glad.
func (q *stage) touched(x, y int) bool {
	for i := len(q.cast) - 1; i >= 0; i-- {
		m := q.cast[i]
		bx, by, bw, bh := q.d.Box(m.c)
		if m.c.Hide || x < bx || y < by || x >= bx+bw || y >= by+bh {
			continue
		}
		if m.hop == 0 {
			m.hop = 16
			q.fly(&m.Actor, "heart")
			q.g.Sound("pop")
		}
		return true
	}
	return false
}

// ---- sounds and small things

func (q *stage) who(a *Actor) *mime {
	for _, m := range q.cast {
		if &m.Actor == a {
			return m
		}
	}
	return nil
}

// noise is what somebody on a stage can be heard doing: softly, for the music is in front.
func (q *stage) noise(a *Actor, name string) {
	if name == "step" {
		name = q.step
	}
	q.hark(name, 26, a.X>>8)
}

// hark plays a sound that comes from x.
func (q *stage) hark(name string, vol, x int) {
	q.g.Snd.Play(name, vol, clamp(x*60/100, -60, 60))
}

// mote is a small thing that flies over a stage. Its place is a point of the screen.
type mote struct {
	kind    uint8
	x, y    float32
	vx, vy  float32
	t, life int
	n       int // size
	col     uint32
	seed    int
}

const mostMotes = 260

func (q *stage) spit(kind uint8, x, y, vx, vy float32, life, n int, col uint32) {
	if len(q.motes) < mostMotes && !q.g.Blind {
		q.motes = append(q.motes, mote{kind, x, y, vx, vy, 0, max(life, 1), n, col, q.rnd.N(1024)})
	}
}

func (q *stage) span(a, b float32) float32 { return a + (b-a)*float32(q.rnd.N(1001))/1000 }

// embers fly up from a fire.
func (q *stage) embers(x, y, n int, wide float32) {
	for range n {
		q.spit(fEmber, float32(x)+q.span(-wide, wide), float32(y)+q.span(-6, 2), q.span(-.3, .3), q.span(-2.2, -.7), 60+q.rnd.N(90), 2, 0)
	}
}

// fly lets something come from somebody, as World.fly does in the valley.
func (q *stage) fly(a *Actor, name string) {
	m := q.who(a)
	if m == nil {
		return
	}
	hx, hy, ok := m.head()
	if !ok {
		return
	}
	x, y, n := float32(hx), float32(hy), max(2, m.c.N-1)
	switch name {
	case "zz":
		q.spit(fZ, x+8, y+6, .12, -.34, 130, n, px.RGB(236, 240, 255))
	case "heart":
		q.spit(fHeart, x+q.span(-14, 14), y, q.span(-.1, .1), -.42, 80, n, px.Pal[px.Pink[3]]&0xFFFFFF)
	case "note":
		q.spit(fNote, x+q.span(-26, 26), y+4, q.span(-.2, .2), -.44, 84, n, [3]uint32{px.RGB(255, 226, 150), px.RGB(255, 180, 120), px.RGB(190, 226, 255)}[q.rnd.N(3)])
	case "stars":
		for range 4 {
			q.spit(fStar, x+q.span(-30, 30), y+q.span(-10, 30), 0, -.2, 34+q.rnd.N(20), n, px.RGB(255, 236, 170))
		}
	case "spark": // where his claws are
		q.embers(hx+[4]int{Left: -36, Right: 36}[a.Dir], hy+44, 7, 8)
	case "steam":
		q.spit(fSteam, x+q.span(-8, 8), y+10, q.span(-.1, .1), -.35, 80, 5, px.RGB(230, 226, 240))
	case "bubble":
		q.spit(fRing, x+q.span(-30, 30), y+q.span(0, 30), q.span(-.2, .2), -.4, 60, 2, px.RGB(214, 240, 255))
	case "seed", "crumb", "chips":
		for range 5 {
			q.spit(fDot, x+q.span(-10, 10), y+40, q.span(-.6, .6), q.span(-1.2, -.4), 34, 2, px.Pal[px.Wood[6]]&0xFFFFFF)
		}
	case "drops", "water":
		for range 6 {
			q.spit(fDrop, x+q.span(-24, 24), y+q.span(10, 34), q.span(-.8, .8), q.span(-1.6, -.5), 34, 2, px.RGB(190, 226, 240))
		}
	}
}

func (q *stage) drift() {
	n := 0
	for _, m := range q.motes {
		m.t++
		switch m.kind {
		case fEmber:
			m.vx = m.vx*.96 + float32(math.Sin(float64(m.t)*.11+float64(m.seed)))*.045
			m.vy *= .99
		case fDot, fDrop:
			m.vy += .07
		case fZ, fHeart, fNote, fRing:
			m.x += float32(math.Sin(float64(m.t)*.07+float64(m.seed))) * .22
		}
		m.x, m.y = m.x+m.vx, m.y+m.vy
		if m.t < m.life {
			q.motes[n] = m
			n++
		}
	}
	q.motes = q.motes[:n]
}

func (q *stage) drawMotes() {
	d := q.d
	for _, m := range q.motes {
		x, y, left := int(m.x), int(m.y), m.life-m.t
		a := clamp(min(m.t*40, left*768/m.life), 0, 256)
		switch m.kind {
		case fEmber:
			k := min(m.t*6/m.life, 5)
			n := m.n
			if k > 2 {
				n = 1
			}
			if hash(m.t/4, m.seed, 404)&3 == 0 {
				a = a * 5 / 8
			}
			d.Dot(x, y, n, emberCols[k], a, k < 4)
		case fSteam, fSmoke:
			r := m.n + (m.n+4)*m.t/m.life
			d.Puff(x, y, r, m.col, a*46>>8)
		case fDot, fDrop:
			d.Dot(x, y, m.n, m.col, a, false)
		default:
			for j, r := range small[m.kind] {
				for i, ch := range r {
					if ch == 'x' {
						d.Dot(x+(i-2)*m.n, y+(j-2)*m.n, m.n, m.col, a, m.kind == fStar)
					}
				}
			}
		}
	}
}

// plume is smoke that always rises from the same place, n clouds of it.
func (q *stage) plume(x0, y0, high, wide, n, period int, col uint32, a, on float32) {
	for i := range n {
		f := (i*period/n + q.t) % period
		t := float64(f) / float64(period)
		x := float64(x0) + float64(wide)*(math.Sin(t*3+float64(i)*.4)*t+t)
		v := a * on * float32(1-t) * float32(min(1, t*7))
		q.d.Puff(int(x), y0-int(float64(high)*t), 3+int(9*t), col, int(v*256))
	}
}

// flakes fall over the whole picture, some of them near and large.
func (q *stage) flakes(n int) {
	for i := range n {
		h := hash(i, 5, 77)
		z := 1 + h%3
		fall := (h>>2&63 + 40) * z
		y := (hash(i, 6, 77)%(H*64)+q.t*fall/2)%((H+20)*64)/64 - 10
		x := hash(i, 7, 77)%(W+60) - 30 + int(9*swell(q.t+i*53, 260+i%7*40)) - q.t*z/9%(W+60)
		if x < -30 {
			x += W + 60
		}
		if y < 84 && z == 3 {
			z = 2
		}
		q.d.Dot(x, y, z, px.RGB(236, 240, 252), 205-z*22, false)
	}
}

// glowworms: little lights that come and go, x0..x1 and y0..y1 on the screen.
func (q *stage) glowworms(n, x0, x1, y0, y1 int, on float32) {
	for i := range n {
		x := x0 + hash(i, 1, 88)%(x1-x0) + int(26*swell(q.t+i*211, 900+i*37)+10*swell(q.t+i*97, 410+i*23))
		y := y0 + hash(i, 2, 88)%(y1-y0) + int(12*swell(q.t+i*151, 760+i*41))
		if a := int((swell(q.t+i*177, 240+i*19) - .1) * 220 * on); a > 0 {
			q.d.Dot(x, y, 2, px.RGB(226, 255, 150), min(a, 256), true)
		}
	}
}

// dust floats in the light.
func (q *stage) dust(n int, on float32) {
	for i := range n {
		x := hash(i, 3, 88)%W + int(20*swell(q.t+i*133, 1300+i*29))
		y := (hash(i, 4, 88)%200+(1<<20)-q.t/(9+i%5))%200 + 100
		q.d.Shine(x&^1, y&^1, 2, px.RGB(255, 214, 150), int(on*(36+34*swell(q.t+i*79, 380+i*11))))
	}
}

// ---- the deep sky over a lake, which most scenes share

const skyRows = 77 // the horizon

type nightSky struct {
	p     []uint32 // 320 x skyRows
	stars [][3]int // those that twinkle: place, colour, colour of the sky behind it
}

type hue struct {
	at  float64
	col uint32
}

// hueAt mixes the colours of a scale.
func hueAt(l []hue, v float64) uint32 {
	for i := 1; i < len(l); i++ {
		if v <= l[i].at {
			t := (v - l[i-1].at) / (l[i].at - l[i-1].at)
			return px.Mix(l[i-1].col, l[i].col, int(max(t, 0)*256))
		}
	}
	return l[len(l)-1].col
}

// nightLake paints what is far away: the milky way that stands upright over a lake, mountains, trees on the far shore, and all of it once
// more in the water.
func (q *stage) nightLake() {
	k := &nightSky{p: make([]uint32, ViewW*skyRows)}
	q.sky = k
	sky := k.p
	deep := []hue{{0, px.RGB(8, 9, 34)}, {.2, px.RGB(16, 20, 62)}, {.4, px.RGB(34, 38, 98)}, {.6, px.RGB(66, 64, 132)}, {.8, px.RGB(112, 98, 158)}, {1, px.RGB(168, 140, 176)}}
	way := func(y int) float64 { return 160 + float64(y-40)*.42 - 10*math.Sin(float64(y)/17) }
	for y := range skyRows {
		for x := range ViewW {
			d := math.Abs(float64(x)-way(y)) / (26 + float64(y)*.10)
			n := float64(noise(x*5, y*5, 46, 3))/255*.6 + float64(noise(x*5, y*5, 17, 5))/255*.4
			v := math.Pow(float64(y)/skyRows, 1.7)*.60 + max(0, 1-d*d)*(.35+.9*n)*.52
			c := hueAt(deep, (math.Floor(v*22)+.5)/22)
			if d < .34 && n < .47 { // clouds of dust in it
				c = px.Mix(c, px.RGB(26, 20, 62), 141)
			}
			sky[y*ViewW+x] = c
		}
	}
	starCols := [4]uint32{px.RGB(255, 246, 224), px.RGB(210, 224, 255), px.RGB(255, 222, 190), px.RGB(255, 255, 255)}
	for i := range 560 {
		x, y, b := hash(i, 1, 61)%ViewW, hash(i, 2, 61)%(skyRows-4), hash(i, 3, 61)
		if i > 170 && math.Abs(float64(x)-way(y)) > 24 {
			continue
		}
		c, a, at := starCols[b>>7&3], min(256, 90+(b&127)*8/5), y*ViewW+x
		if a > 170 && i%3 == 0 {
			k.stars = append(k.stars, [3]int{at, int(c), int(sky[at])})
		}
		sky[at] = px.Mix(sky[at], c, a)
		if b%31 == 0 {
			for _, o := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				j := max(y+o[1], 0)*ViewW + clamp(x+o[0], 0, ViewW-1)
				sky[j] = px.Mix(sky[j], c, a*90>>8)
			}
		}
	}
	for _, m := range [4]struct {
		x, w, h int
		col     uint32
	}{{26, 110, 26, px.RGB(34, 36, 84)}, {304, 120, 30, px.RGB(30, 32, 78)}, {140, 84, 12, px.RGB(52, 50, 104)}, {226, 60, 13, px.RGB(42, 42, 94)}} {
		for x := max(0, m.x-m.w); x < min(ViewW, m.x+m.w); x++ {
			t := 1 - float64(abs(x-m.x))/float64(m.w)
			top := int(skyRows - float64(m.h)*t - 6*float64(noise(x*6, m.x, 24, 9))/255*t)
			for y := max(top, 0); y < skyRows; y++ {
				a := clamp((y-skyRows+14)*256/30, 0, 90)
				if (x < m.x) == (m.x > 160) && y < top+7+hash(x/3, m.x, 2)%4 {
					a = 56
				}
				sky[y*ViewW+x] = px.Mix(m.col, px.RGB(86, 78, 134), a)
			}
		}
	}
	for x, i := -3, 0; x < ViewW+4; i++ { // trees on the far shore, one by one
		high := 5 + hash(i, 4, 4)%8
		for j := range high {
			wide := (j + 1) * (high / 2) * 3 / (4 * high)
			if j%3 == 2 {
				wide++
			}
			for u := max(x-wide, 0); u <= min(x+wide, ViewW-1); u++ {
				sky[(skyRows-high+j)*ViewW+u] = px.RGB(16, 20, 50)
			}
		}
		x += 2 + hash(i, 9, 4)%4
	}
	n := 0
	for _, s := range k.stars { // those that a mountain hides do not twinkle
		if y := s[0] / ViewW; y < skyRows-32 {
			k.stars[n] = s
			n++
		}
	}
	k.stars = k.stars[:n]
	b := q.d.Back
	for y := range 2 * skyRows {
		for x := range W {
			b.P[y*W+x] = sky[y/2*ViewW+x/2]
		}
	}
	softened(b, 2*skyRows, 90)
	for y := 2 * skyRows; y < 2*q.d.Edge; y++ {
		q.mirrored(y)
	}
}

// softened takes the sharpness from the first rows of a picture: a of 256 of every pixel come from its neighbours.
func softened(c *px.Canvas, rows, a int) {
	old := append([]uint32(nil), c.P[:rows*c.W]...)
	for y := range rows {
		for x := range c.W {
			var s [3]uint32
			for j := max(y-1, 0); j <= min(y+1, rows-1); j++ {
				for i := max(x-1, 0); i <= min(x+1, c.W-1); i++ {
					p := old[j*c.W+i]
					s[0], s[1], s[2] = s[0]+p&255, s[1]+p>>8&255, s[2]+p>>16&255
				}
			}
			n := uint32((min(y+1, rows-1) - max(y-1, 0) + 1) * (min(x+1, c.W-1) - max(x-1, 0) + 1))
			c.P[y*c.W+x] = px.Mix(old[y*c.W+x], s[0]/n|s[1]/n<<8|s[2]/n<<16, a)
		}
	}
}

// dash tells how far a small wave bends what it mirrors, -.5..+.5; it changes slowly.
func (q *stage) dash(u, row int) float64 {
	t := q.t + hash(row, 5, 9)%64
	i, f := t/64, float64(t%64)/64
	a, b := float64(hash(u, row, 11+i*7)&255)/255, float64(hash(u, row, 18+i*7)&255)/255
	return a + (b-a)*f*f*(3-2*f) - .5
}

// mirrored paints a row of the lake behind the ground: it sees the sky from below, broken into dashes that get longer towards us.
func (q *stage) mirrored(y int) {
	r := float64(y) / 2
	k := (r + .25 - skyRows) / 28
	row := (y - 2*skyRows) / 2
	if k < .3 {
		row = y
	}
	cell, start, f := 6+30*k, float64(hash(row, 2, 3)%60), int((.84-.25*k)*256)
	var line [ViewW]uint32
	was, n := -1, 0.
	for x := range line {
		if u := int((float64(x) + start) / cell); u != was {
			was, n = u, q.dash(u, row)
		}
		at := clamp(int(2*skyRows-r+n*(3+14*k)), 0, skyRows-1)*ViewW + clamp(x+int(n*4), 0, ViewW-1)
		line[x] = px.Mix(px.RGB(12, 16, 44), q.sky.p[at], f)
	}
	out := q.d.Back.P[y*W : (y+1)*W]
	for x := range line {
		c := line[x]
		out[2*x] = px.Mix(c, line[max(x-1, 0)], 44)
		out[2*x+1] = px.Mix(c, line[min(x+1, ViewW-1)], 44)
	}
}

// heaven moves the stars and the lake.
func (q *stage) heaven() {
	b := q.d.Back
	for i, s := range q.sky.stars {
		if (i+q.t)%3 != 0 {
			continue
		}
		c := px.Mix(uint32(s[2]), uint32(s[1]), 120+int(110*swell(q.t+i*71, 150+i%9*37)))
		x, y := s[0]%ViewW*2, s[0]/ViewW*2
		b.P[y*W+x], b.P[y*W+x+1], b.P[(y+1)*W+x], b.P[(y+1)*W+x+1] = c, c, c, c
	}
	for y := 2*skyRows + q.t&3; y < 2*q.d.Edge; y += 4 {
		q.mirrored(y)
	}
}

const starTicks = 64

// wish lets a star fall; who sees it looks up.
func (q *stage) wish() {
	if q.star[0] == 0 {
		q.star = [3]int{starTicks, 90 + q.rnd.N(470), 6 + q.rnd.N(20)}
	}
}

// falling is the card far behind everything on which it is painted.
func (q *stage) falling() {
	d := q.d
	d.Cast = append(d.Cast, &px.Card{Z: 90000, Draw: func() {
		if q.star[0] == 0 {
			return
		}
		t := starTicks - q.star[0]
		way := float64(q.star[1]%2*2 - 1)
		for k := range 34 {
			at := float64(t*4 - k*2)
			if at < 0 {
				break
			}
			a := (34 - k) * 7 * min(q.star[0], 20) / 20
			x, y := q.star[1]+int(way*at), q.star[2]+int(at*.42)
			if y < 2*skyRows-30 {
				d.Dot(x, y, 1+b2i(k < 10), px.RGB(255, 246, 226), a, k < 4)
			}
		}
	}})
}

// hear is what is in the air on a stage. Whoever plays an instrument plays along with the tune.
func (q *stage) hear(h *hearing) {
	if q.hears != nil {
		q.hears(h)
	}
	if j := jams[q.hero.set]; j != "" {
		q.g.Snd.Play("jam_"+j, 80, 0)
	}
}
