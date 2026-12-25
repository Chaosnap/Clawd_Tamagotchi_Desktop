package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Critter is a small animal that flies, sits or crawls about: insects that can be caught, and birds that cannot.
type Critter struct {
	x, y, z    int // 1/256 of a pixel
	vx, vy, vz int
	item       string // "" for birds and leaves: nobody can catch them
	fly        byte
	kind       string // bird, gull, rabbit
	t, life    int
	home       [2]int // it stays round this point
	shy        bool   // it has noticed him
	on         *Thing // tree or lamp on which it sits
	scale      int
}

// slow tells whether it can be picked up without a net.
func (c *Critter) slow() bool {
	return c.fly == 'c' && c.item != "mantis" && c.item != "spider"
}

const bitsMost = 9

// habitat tells what kind of place a point of the land is, for the table of insects.
func (w *World) habitat(x, y int) byte {
	g := w.here.G
	switch k := g.At(x/T8, y/T8); {
	case wet(k):
		return 'w'
	case k == forest:
		return 'f'
	case k == sand:
		return 'b'
	case k == rocky:
		return 'r'
	case green(k):
		return 'g'
	}
	return 0
}

// tickBits lets small animals come, live and go.
func (w *World) tickBits() {
	if w.here.G != nil && w.T%50 == 0 && !w.g.Blind || w.here.G != nil && w.T%400 == 0 {
		w.bringBit(false)
	}
	hx, hy := w.hero.Px()
	n := 0
	for _, b := range w.bits {
		b.t++
		if b.t > b.life || dist(b.x>>8-w.camX, b.y>>8-w.camY) > 330 {
			continue
		}
		b.move(w, hx, hy)
		w.bits[n] = b
		n++
	}
	clear(w.bits[n:])
	w.bits = w.bits[:n]
}

// seedBits fills a new picture at once.
func (w *World) seedBits() {
	if w.here.G == nil {
		return
	}
	for range 5 {
		w.bringBit(true)
	}
}

// bringBit tries to bring one animal; seen: it may appear in the picture.
func (w *World) bringBit(seen bool) {
	r := w.rnd
	x, y := w.camX+r.In(-200, 200), w.camY+r.In(-120, 120)
	if !seen && abs(x-w.camX) < 165 && abs(y-w.camY) < 95 && r.P(60) {
		return
	}
	if x < 8 || y < 8 || x > w.here.W-8 || y > w.here.H-8 {
		return
	}
	min, s := w.Clock.Min(), w.season()
	if len(w.bits) < 14 && r.P(16) && min > 300 && min < 1180 && !w.wetNow() { // birds
		b := &Critter{x: x << 8, y: y << 8, kind: "bird", life: 1800, home: [2]int{x, y}, scale: r.N(3)}
		if y > 1180 {
			b.kind, b.z, b.vx = "gull", 40<<8, []int{-150, 150}[r.N(2)]
		} else if k := w.habitat(x, y); k != 'g' && k != 'f' {
			return
		}
		w.bits = append(w.bits, b)
		return
	}
	if len(w.bits) >= bitsMost {
		return
	}
	hab := w.habitat(x, y)
	var on *Thing
	if hab == 'g' || hab == 'f' || r.P(50) { // a tree or a lamp nearby?
		for _, t := range w.here.Things {
			if abs(t.X-x) < 40 && abs(t.Y-y) < 40 {
				if t.Use == "shake" || t.Use == "tree" {
					if r.P(30) {
						on, hab = t, 't'
						break
					}
				} else if t.S == px.Get("y_lamp") && w.g.view.Dark > 90 {
					on, hab = t, 'l'
					break
				}
			}
		}
	}
	if hab == 0 {
		return
	}
	sum := 0
	fit := func(b *Bug) bool {
		return strings.IndexByte(b.Where, hab) >= 0 && awake(b.Seasons, b.From, b.To, s, min) && (!w.wetNow() && w.air.Wind < 190 || b.Fly == 'c')
	}
	odds := func(b *Bug) int {
		n := rareOdds[b.Rare]
		if w.Flags["luck"] > int(w.Clock.Age) && b.Rare > 2 {
			n *= 2
		}
		return n
	}
	for _, b := range Bugs {
		if fit(b) {
			sum += odds(b)
		}
	}
	if sum == 0 {
		return
	}
	k := r.N(sum)
	for _, b := range Bugs {
		if !fit(b) {
			continue
		}
		if k -= odds(b); k >= 0 {
			continue
		}
		c := &Critter{x: x << 8, y: y << 8, item: b.ID, fly: b.Fly, life: 2400 + r.N(2400), home: [2]int{x, y}, on: on}
		switch {
		case on != nil && (b.Fly == 's' || b.Fly == 'c'):
			c.x, c.y, c.z = on.X<<8+128, on.Y<<8+256, r.In(9, 18)<<8
		case on != nil:
			c.x, c.y, c.home = (on.X+r.In(-14, 14))<<8, (on.Y+4)<<8, [2]int{on.X, on.Y + 4}
			c.z = 14 << 8
		case b.Fly == 'f' || b.Fly == 'z' || b.Fly == 'g':
			c.z = r.In(8, 18) << 8
		}
		w.bits = append(w.bits, c)
		return
	}
}

func (b *Critter) move(w *World, hx, hy int) {
	r := w.rnd
	x, y := b.x>>8, b.y>>8
	d := dist(x-hx, y-hy)
	fast := w.hero.moved > 460
	switch b.kind {
	case "gull":
		b.x += b.vx
		b.y += px.Sin(b.t) >> 9
		return
	case "bird":
		if b.vz != 0 { // away
			b.x, b.y, b.z = b.x+b.vx, b.y+b.vy, b.z+b.vz
			if b.z > 90<<8 {
				b.life = 0
			}
			return
		}
		if d < 34 || fast && d < 60 {
			b.vz, b.vx, b.vy = 190, []int{-230, 230}[b2i(x > hx)], -60
			w.soundAt("rustle", x, y)
			return
		}
		if b.t%70 == 0 && r.P(60) {
			b.vx = r.In(-1, 1) * 90
		}
		if b.t%70 < 12 {
			b.x += b.vx
		}
		return
	}
	switch b.fly {
	case 'f': // flutters round flowers
		if b.t%24 == 0 {
			b.vx = r.In(-70, 70) + (b.home[0]-x)*2
			b.vy = r.In(-46, 46) + (b.home[1]-y)*2
			if d < 30 {
				b.vx += sgn(x-hx) * 60
			}
		}
		b.x, b.y = b.x+b.vx, b.y+b.vy
		b.z = (12+px.Sin(b.t*5)*5>>14)<<8 + px.Sin(b.t*23)*2>>6
	case 'z': // darts from point to point
		if b.t%64 == 0 {
			b.vx, b.vy = clamp(b.home[0]+r.In(-60, 60)-x, -46, 46)*10, clamp(b.home[1]+r.In(-30, 30)-y, -30, 30)*10
			if d < 26 && w.held() == "net" && fast {
				b.vx, b.vy = sgn(x-hx)*500, sgn(y-hy)*300
			}
		}
		if b.t%64 < 26 {
			b.x, b.y = b.x+b.vx, b.y+b.vy
		}
		b.z = (13 + px.Sin(b.t*3)*2>>14) << 8
	case 'g': // glows
		if b.t%40 == 0 {
			b.vx, b.vy = r.In(-34, 34)+(b.home[0]-x), r.In(-20, 20)+(b.home[1]-y)
		}
		b.x, b.y = b.x+b.vx, b.y+b.vy
		b.z = (12 + px.Sin(b.t+b.home[0])*6>>14) << 8
	case 'h': // hops
		if b.t%90 == 0 || d < 20 && b.t%30 == 0 {
			b.vx, b.vy, b.vz = r.In(-160, 160), r.In(-70, 70), 420
			if d < 26 {
				b.vx, b.vy = sgn(x-hx)*200+1, sgn(y-hy)*90
			}
		}
		if b.vz != 0 || b.z > 0 {
			b.x, b.y, b.z = b.x+b.vx, b.y+b.vy, b.z+b.vz
			b.vz -= 34
			if b.z <= 0 {
				b.z, b.vz = 0, 0
			}
		}
	case 'c':
		if b.on == nil {
			if b.t%160 == 0 {
				b.vx, b.vy = r.In(-12, 12), r.In(-6, 6)
			}
			b.x, b.y = b.x+b.vx, b.y+b.vy
		} else if b.t%9 == 0 && b.t/200&1 == 0 {
			b.z = clamp(b.z+r.In(-1, 1)<<8, 6<<8, 20<<8)
		}
	case 's':
		if fast && d < 30 && !b.shy && r.P(4) { // off it goes
			b.shy = true
		}
		if b.shy {
			b.x, b.y, b.z = b.x+240, b.y-30, b.z+300
			if b.z > 100<<8 {
				b.life = 0
			}
		}
	}
	if b.item == "heisenbug" && d < 60 && b.t%50 == 0 { // it is somewhere else as soon as one looks
		b.x, b.y = b.x+r.In(-40, 40)<<8, b.y+r.In(-24, 24)<<8
	}
}

// drawBits puts them into the picture, those on the ground between the things, the others above.
func (w *World) drawBits(v *View) {
	for _, b := range w.bits {
		x, y, z := b.x>>8, b.y>>8, b.z>>8
		if v.SX(x) < -20 || v.SX(x) > ViewW+20 || v.SY(y-z) < -20 || v.SY(y) > ViewH+20 {
			continue
		}
		v.At(y, func() { b.draw(w, v, x, y, z) })
	}
}

func (b *Critter) draw(w *World, v *View, x, y, z int) {
	if b.kind != "" {
		c := [3]uint8{px.Wood[3], px.Blue[4], px.Red[3]}[b.scale%3]
		up := b.t/7&1 == 0
		if b.kind == "gull" {
			c = px.Grey[7]
			up = b.t/14&1 == 0
		}
		if b.vz == 0 && b.kind == "bird" { // hops about
			dy := 0
			if b.t%70 < 12 {
				dy = b.t / 3 & 1
			}
			k := 1
			if b.vx < 0 {
				k = -1
			}
			v.Dot(x-1, y-3-dy, 3, 2, c)
			v.Dot(x+k, y-4-dy, 2, 2, c)
			v.Dot(x+2*k+b2i(k > 0), y-3-dy, 1, 1, px.Gold[4])
			v.Dot(x-2*k, y-4-dy, 1, 1, c)
			v.Dot(x, y-1, 1, 1, px.Wood[2])
			return
		}
		v.Dot(x-1, y-z, 3, 1, c)
		if up {
			v.Dot(x-3, y-z-1, 2, 1, c)
			v.Dot(x+2, y-z-1, 2, 1, c)
		} else {
			v.Dot(x-3, y-z+1, 2, 1, c)
			v.Dot(x+2, y-z+1, 2, 1, c)
		}
		v.Blot(x, y, 3, 1, 40)
		return
	}
	if b.fly == 'g' {
		n := abs(px.Sin(b.t*2 + b.home[1]*9))
		if n > 5000 {
			v.C.Base = int16(v.SY(y))
			px0, py0 := v.SX(x), v.SY(y-z)
			for j := range v.Zoom / 16 {
				for i := range v.Zoom / 16 {
					if q := (py0+j)*ViewW + px0 + i; px0+i >= 0 && px0+i < ViewW && py0+j >= 0 && py0+j < ViewH {
						v.C.P[q] = px.Pal[px.Glow[4]] | 0xFF000000
					}
				}
			}
			v.Light(Glow{X: x, Y: y, R: 13, Col: px.RGB(200, 255, 120), A: n * 90 >> 14, H: z}, false, nil)
		}
		return
	}
	p, m := picOf(b.item)
	if p == nil {
		return
	}
	pw, ph := p.W*5/8, p.H*5/8
	if pw*2 > 14 {
		pw, ph = p.W/2, p.H/2
	}
	o := px.Opt{Map: m, W: max(4, pw), H: max(3, ph), Lit: 110, Flip: b.vx < 0}
	if (b.fly == 'f' || b.fly == 'z') && b.t/5&1 == 0 {
		o.W = max(2, o.W*2/3)
	}
	q := *p
	q.AX, q.AY = p.W/2, p.H
	if b.item == "heisenbug" {
		o.Alpha = 60 + abs(px.Sin(b.t*3))*150>>14
	}
	v.Put(&q, x, y-z, o)
	if b.on == nil && b.fly != 'c' {
		v.Blot(x, y, 2, 1, 36)
	}
}

// catch swings the net.
func (w *World) catch(s *S, b *Critter) {
	h := w.hero
	s.FaceTo(b.x>>8, b.y>>8)
	if b.slow() && w.held() != "net" {
		s.Set("harvest")
		s.Wait(20)
	} else {
		s.Set("netswing")
		s.Wait(18)
	}
	hx, hy := h.Px()
	hit := b.t < b.life && dist(b.x>>8-hx, b.y>>8-hy) < 30+4*w.Tools["net"]
	if hit && b.item == "heisenbug" && w.rnd.P(60) {
		hit = false
	}
	if !hit {
		b.shy = true
		s.Wait(22)
		h.set = ""
		w.stat("missed")
		s.Do(One(w.rnd, []string{"confused", "shrug"}))
		return
	}
	id := b.item
	b.life, b.item = 0, ""
	w.g.Sound("pop")
	s.Wait(16)
	h.set = ""
	mm := 0
	if q := bugByID(id); q != nil {
		mm = q.Rare
		w.gain(1 + q.Rare*2)
	}
	fresh := w.Found[id] == nil
	w.add(id, 1, 0)
	w.find(id, mm)
	w.stat("bugs")
	w.feel(0, -1, 20)
	w.showOff(s, id, fresh)
}

func bugByID(id string) *Bug {
	for _, b := range Bugs {
		if b.ID == id {
			return b
		}
	}
	return nil
}

func fishByID(id string) *Fish {
	for _, f := range Fishes {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// showOff holds something up; the first one of its kind gets a line.
func (w *World) showOff(s *S, id string, fresh bool) {
	h := w.hero
	h.Dir = Front
	h.hold, h.holdT = id, 90
	if !fresh {
		w.g.Toast(id, nameOf(id))
		s.Loop("happy", 50)
		return
	}
	h.holdT = 150
	w.g.Sound("fanfare")
	s.Set("showoff")
	if w.steered() {
		i := Items[id]
		s.Wait(40)
		w.g.Toast(id, pick("New: ", "新发现：")+nameOf(id))
		if i != nil {
			s.Say("hero", T(i.Name.En+"! "+i.Note.En, i.Name.Zh+"！"+i.Note.Zh))
		}
	} else {
		s.Wait(80)
	}
	h.set = ""
}

// ---- things that lie about

// sprinkleDrops lays out what can be found today: shells on the beach, mushrooms and berries in the forest.
func (w *World) sprinkleDrops() {
	r := NewRand(uint64(w.Seed)*31 + uint64(w.Clock.Day())*977)
	n := 0
	for _, d := range w.Drops { // what lay there longer than two days is gone
		if d.t < 2 {
			d.t++
			w.Drops[n] = d
			n++
		}
	}
	w.Drops = w.Drops[:n]
	s := int(w.season())
	forestThings := [4][]string{{"mushroom_brown", "bamboo", "herb", "clover", "bamboo", "herb"}, {"mushroom", "herb", "berry", "berry", "mushroom_brown", "feather"}, {"mushroom", "mushroom_brown", "acorn", "chestnut", "chestnut", "mapleleaf"}, {"pinecone", "pinecone", "acorn", "feather", "mushroom_brown", "herb"}}[s]
	beachThings := []string{"shell_fan", "shell_fan", "shell_spiral", "shell_moon", "seaweed", "clam", "clam", "conch", "coral", "wood"}
	put := func(want func(k uint8) bool, x0, y0, x1, y1, n int, l []string) {
		w.strew(r, want, x0, y0, x1, y1, n, l)
	}
	woods := func(k uint8) bool { return k == forest }
	shore := func(k uint8) bool { return k == sand }
	fields := func(k uint8) bool { return k == grass || k == meadow }
	put(woods, 8, 42, 102, 106, 9, forestThings)
	put(woods, 8, 42, 102, 106, 1, []string{"mushroom_glow", "clover", "feather", "sapling"})
	put(shore, 20, 142, 260, 166, 9, beachThings)
	if r.P(35) {
		put(shore, 60, 146, 220, 166, 1, []string{"bottle", "pearl", "bottle"})
	}
	put(func(k uint8) bool { return k == rocky }, 100, 3, 200, 24, 4, []string{"stone", "stone", "quartz", "coal", "copper", "geode"})
	put(fields, 60, 50, 270, 140, 3, [][]string{{"herb", "clover", "feather"}, {"herb", "feather", "berry"}, {"mapleleaf", "acorn", "feather"}, {"feather", "pinecone", "wood"}}[s])
	// and what the weather of yesterday has left behind
	d := w.Clock.Day() - 1
	was := planOf(w.Seed, d, w.seasonOf(d))
	switch was.W {
	case Storm:
		put(shore, 20, 142, 260, 166, 6, []string{"wood", "seaweed", "bottle", "conch", "amber", "shell_moon"})
		put(shore, 40, 142, 240, 162, 1, []string{"thunderglass"})
		put(woods, 8, 42, 102, 106, 4, []string{"wood", "wood", "feather"})
	case Rain:
		put(woods, 8, 42, 102, 106, 6, []string{"mushroom", "mushroom_brown", "mushroom_brown", "herb"})
	case Windy:
		put(fields, 40, 50, 270, 140, 6, []string{"feather", "wood", []string{"cherry", "peach", "apple", "pinecone"}[s], "feather"})
	case Snow:
		put(fields, 60, 50, 270, 140, 4, []string{"icecrystal"})
	}
	if was.Stars > 0 && was.W != Rain && was.W != Storm && was.W != Snow {
		put(fields, 60, 50, 270, 140, 1, []string{"starstone"})
	}
}

// strew lays n things on the ground of the land, between two tiles, where want likes it.
func (w *World) strew(r *Rand, want func(k uint8) bool, x0, y0, x1, y1, n int, l []string) {
	for tries := 0; n > 0 && tries < 400; tries++ {
		x, y := r.In(x0, x1), r.In(y0, y1)
		if !want(w.land.G.At(x, y)) || !w.land.Free(x*T8+4, y*T8+4, 14) {
			continue
		}
		w.Drops = append(w.Drops, Drop{ID: One(r, l), Place: "land", X: x*T8 + r.N(8), Y: y*T8 + r.N(8)})
		n--
	}
}

// pickUp takes something from the ground.
func (w *World) pickUp(s *S, x, y int) {
	at := -1
	best := 26
	for i, d := range w.Drops {
		if n := dist(d.X-x, d.Y-y); d.Place == w.here.ID && n < best {
			at, best = i, n
		}
	}
	if at < 0 {
		return
	}
	s.FaceTo(w.Drops[at].X, w.Drops[at].Y)
	s.Set("harvest")
	s.Wait(18)
	if at >= len(w.Drops) || dist(w.Drops[at].X-x, w.Drops[at].Y-y) > 26 {
		return
	}
	d := w.Drops[at]
	w.Drops = append(w.Drops[:at], w.Drops[at+1:]...)
	fresh := w.Found[d.ID] == nil
	w.stat("picked")
	w.feel(0, 0, 8)
	switch d.ID {
	case "bottle":
		s.Wait(20)
		s.A.set = ""
		w.openBottle(s)
		return
	}
	if kind, _ := kindOf(d.ID); kind != "" {
		w.give(d.ID, 1, d.Q)
		s.Wait(24)
		return
	}
	w.add(d.ID, 1, d.Q)
	w.find(d.ID, d.Q)
	if fresh {
		w.showOff(s, d.ID, true)
		return
	}
	w.g.Sound("pop")
	w.g.Toast(d.ID, nameOf(d.ID))
	s.A.hold, s.A.holdT = d.ID, 40
	s.Wait(22)
}

var bottleNotes = []Tx{T("Dear finder: it works on my island.", "致捡到的人：在我的岛上是好的。"), T("If you read this, the sea has zero packet loss.", "如果你读到这个，说明大海没有丢包。"), T("I threw this one in for a friend I have not met yet. Hello.", "这是扔给一个还没认识的朋友的。你好。"), T("Recipe: chestnut, sugar, rice. Steam it. Think of me.", "菜谱：栗子、糖、米。上锅蒸。想起我。"),
	T("Day 40. The coconut and I agree on most things.", "第 40 天。我和椰子在大多数事情上意见一致。"), T("Please return this bottle. There is a deposit.", "请归还此瓶，有押金的。"), T("Wish you were here. Wish I were there. Meet halfway?", "要是你在这儿就好了。要是我在那儿就好了。各走一半？"), T("The tide table: it comes. It goes. That is all of it.", "潮汐表：来。去。完。")}

// openBottle reads a message from the sea.
func (w *World) openBottle(s *S) {
	n := w.Count["bottles"]
	w.stat("bottles")
	w.find("bottle", 0)
	w.g.Sound("paper")
	t := bottleNotes[n%len(bottleNotes)]
	if n%len(bottleNotes) == 3 && w.learn("ricecake") {
		w.g.Toast("ricecake", pick("Recipe learned", "学会了菜谱"))
	}
	s.Set("readletter")
	s.Say("", T("In the bottle: “"+t.En+"”", "瓶子里写着：“"+t.Zh+"”"))
	w.earn(15)
	s.A.set = ""
}

// learn adds a recipe to the book; false if he knows it.
func (w *World) learn(id string) bool {
	if _, ok := w.Recipes[id]; ok || dishByID[id] == nil {
		return false
	}
	w.Recipes[id] = 0
	return true
}

// drawDrops lays the things on the ground.
func (w *World) drawDrops(v *View) {
	for i := range w.Drops {
		d := &w.Drops[i]
		if d.Place != w.here.ID || v.SX(d.X) < -10 || v.SX(d.X) > ViewW+10 || v.SY(d.Y) < -4 || v.SY(d.Y) > ViewH+16 {
			continue
		}
		p, m := picOf(d.ID)
		if p == nil {
			continue
		}
		x, y := d.X, d.Y
		v.At(y, func() {
			q := *p
			q.AX, q.AY = p.W/2, p.H
			v.Blot(x, y-1, 4, 1, 60)
			v.Put(&q, x, y, px.Opt{Map: m, W: p.W * 3 / 4, H: p.H * 3 / 4, Lit: 90})
			if k := (v.T + x*7) % 160; k < 10 {
				v.Dot(x-2, y-7, 1, 1, px.Glow[4])
				if k > 3 && k < 7 {
					v.Dot(x-3, y-7, 3, 1, px.Glow[4])
					v.Dot(x-2, y-8, 1, 3, px.Glow[4])
				}
			}
		})
	}
	for i := range w.Sprinklers {
		d := &w.Sprinklers[i]
		if d.Place != w.here.ID {
			continue
		}
		x, y := d.X, d.Y
		v.At(y, func() {
			v.Put(px.Get("y_sprinkler").F[0], x, y, px.Opt{})
			if (w.Clock.Min()/10)%72 < 2 && v.T%3 == 0 {
				k := v.T % 64
				v.Dot(x+px.Cos(k*4)*24>>14, y-4+px.Sin(k*4)*15>>14, 2, 1, px.Water[5])
				v.Dot(x+px.Cos(k*4+128)*15>>14, y-4+px.Sin(k*4+128)*9>>14, 2, 1, px.Water[4])
			}
		})
	}
}
