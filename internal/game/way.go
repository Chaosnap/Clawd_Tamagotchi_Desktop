package game

import "slices"

// Ways. Whoever wants to go somewhere looks for a way first and then goes along it. What a way promises has been looked at point by
// point, so nobody bumps into anything; and if something is put down on it meanwhile, he looks for another one.
//
// Ways run in the eight directions in which the player steers him, too. So he goes evenly, and the picture glides along with him.

// feet is how wide the feet are for which ways are looked for, also of those who are smaller or larger.
const feet = 14

// ways is the map by which a place is searched. Its tables are used again and again, looking for a way leaves nothing behind.
type ways struct {
	w, h int
	toll []uint8 // what it costs to go over a tile; 0: something stands there. Roads are liked better than grass
	rim  []bool  // something stands right beside it, so he rather keeps away
	part []int32 // tiles with the same number can be reached from each other

	cost, from []int32
	dir        []int8
	seen, done []int32 // the number of the last search that has reached a tile, or finished it
	n          int32
	heap       []node
	todo       []int32
}

type node struct{ f, at int32 }

var (
	wayX = [8]int{1, -1, 0, 0, 1, 1, -1, -1}
	wayY = [8]int{0, 0, 1, -1, 1, -1, 1, -1}
)

func (p *Place) tiles() (int, int) { return p.W / T8, p.H / T8 }

// ways gives the map; it is drawn anew when something has been put down or taken away.
func (p *Place) ways() *ways {
	w, h := p.tiles()
	n, q := w*h, p.paths
	if q == nil {
		q = &ways{w: w, h: h, toll: make([]uint8, n), rim: make([]bool, n), part: make([]int32, n), cost: make([]int32, n), from: make([]int32, n), dir: make([]int8, n), seen: make([]int32, n), done: make([]int32, n)}
		p.paths = q
	} else if !p.stale {
		return q
	}
	p.stale = false
	for i := range q.toll {
		q.toll[i], q.part[i] = 0, 0
		if m := q.middle(i); !p.Free(m[0], m[1], feet) {
			continue
		}
		q.toll[i] = 10
		if p.G != nil {
			switch p.G.At(i%w, i/w) {
			case path, plaza, plank, stairs:
				q.toll[i] = 9
			default:
				q.toll[i] = 13
			}
		}
	}
	parts := int32(0)
	for i, v := range q.toll {
		q.rim[i] = false
		for d := range 8 {
			if k := q.beside(i, d); k < 0 || q.toll[k] == 0 {
				q.rim[i] = true
				break
			}
		}
		if v == 0 || q.part[i] != 0 {
			continue
		}
		parts++
		q.part[i] = parts
		q.todo = append(q.todo[:0], int32(i))
		for len(q.todo) > 0 {
			at := int(q.todo[len(q.todo)-1])
			q.todo = q.todo[:len(q.todo)-1]
			for d := range 4 {
				if k := q.beside(at, d); k >= 0 && q.toll[k] != 0 && q.part[k] == 0 {
					q.part[k] = parts
					q.todo = append(q.todo, int32(k))
				}
			}
		}
	}
	return q
}

// middle is the point of a tile, in pixels, on which somebody stands.
func (q *ways) middle(i int) [2]int { return [2]int{i%q.w*T8 + T8/2, i/q.w*T8 + T8/2 + 2} }

func (q *ways) tile(x, y int) int { return clamp(y/T8, 0, q.h-1)*q.w + clamp(x/T8, 0, q.w-1) }

// beside gives the next tile in one of the eight directions, -1 at the border.
func (q *ways) beside(i, d int) int {
	x, y := i%q.w+wayX[d], i/q.w+wayY[d]
	if x < 0 || y < 0 || x >= q.w || y >= q.h {
		return -1
	}
	return y*q.w + x
}

// step tells what it costs to go to the next tile in a direction, 0: that is not possible.
func (q *ways) step(i, d int) (k int, c int32) {
	if k = q.beside(i, d); k < 0 || q.toll[k] == 0 {
		return k, 0
	}
	if c = int32(q.toll[k]); q.rim[k] {
		c += 4
	}
	if d > 3 { // not round a corner of something
		if q.toll[i/q.w*q.w+k%q.w] == 0 || q.toll[k/q.w*q.w+i%q.w] == 0 {
			return k, 0
		}
		c = c * 7 / 5
	}
	return k, c
}

// round calls f for the tiles round a point, the closest first, until it has seen enough.
func (q *ways) round(x, y, most int, f func(k, r int) (more bool)) {
	i, j := clamp(x/T8, 0, q.w-1), clamp(y/T8, 0, q.h-1)
	for r := 0; r <= most; r++ {
		more := true
		for v := max(0, j-r); v <= min(q.h-1, j+r); v++ {
			by := 1
			if abs(v-j) != r {
				by = max(1, 2*r)
			}
			for u := i - r; u <= i+r; u += by {
				if u >= 0 && u < q.w && !f(v*q.w+u, r) {
					more = false
				}
			}
		}
		if !more {
			return
		}
	}
}

// entry is the tile on which a way begins that starts at a point: the one below him, or the closest to which he can go; -1: there is none.
func (q *ways) entry(p *Place, x, y int) int {
	best, near := -1, 1<<30
	q.round(x, y, 6, func(k, r int) bool {
		if q.toll[k] == 0 {
			return best < 0 || near >= r*T8
		}
		m := q.middle(k)
		d := dist(m[0]-x, m[1]-y)
		if r > 0 && p.bend([2]int{x, y}, m, true) == nil {
			d += 100
		}
		if d < near {
			best, near = k, d
		}
		return r > 0 && near >= r*T8
	})
	return best
}

// exit is the tile closest to a point that can be reached from another one.
func (q *ways) exit(x, y, from int) int {
	if k := q.tile(x, y); q.part[k] == q.part[from] {
		return k
	}
	best, near := from, 1<<30
	q.round(x, y, max(q.w, q.h), func(k, r int) bool {
		if q.part[k] == q.part[from] {
			m := q.middle(k)
			if d := dist(m[0]-x, m[1]-y); d < near {
				best, near = k, d
			}
		}
		return near > r*T8
	})
	return best
}

// joined tells whether one can go from one point to another.
func (p *Place) joined(x0, y0, x1, y1 int) bool {
	q := p.ways()
	a, b := q.entry(p, x0, y0), q.entry(p, x1, y1)
	return a >= 0 && b >= 0 && q.part[a] == q.part[b]
}

// search finds a cheap way between two tiles that are joined and gives the tiles at which it turns, both ends among them.
func (q *ways) search(a, b int) []int {
	q.n++
	bx, by := b%q.w, b/q.w
	guess := func(i int) int32 {
		dx, dy := abs(i%q.w-bx), abs(i/q.w-by)
		return int32(11*max(dx, dy) + 4*min(dx, dy))
	}
	q.heap = append(q.heap[:0], node{0, int32(a)})
	q.cost[a], q.dir[a], q.seen[a] = 0, -1, q.n
	for len(q.heap) > 0 {
		at := int(q.pop())
		if q.done[at] == q.n {
			continue
		}
		if q.done[at] = q.n; at == b {
			break
		}
		for d := range 8 {
			k, c := q.step(at, d)
			if c == 0 || q.done[k] == q.n {
				continue
			}
			if q.dir[at] >= 0 && int(q.dir[at]) != d {
				c += turnToll
			}
			if t := q.cost[at] + c; q.seen[k] != q.n || t < q.cost[k] {
				q.seen[k], q.cost[k], q.from[k], q.dir[k] = q.n, t, int32(at), int8(d)
				q.push(node{t + guess(k), int32(k)})
			}
		}
	}
	if q.done[b] != q.n {
		return nil
	}
	q.todo = q.todo[:0]
	for i := int32(b); int(i) != a; i = q.from[i] {
		q.todo = append(q.todo, i)
	}
	q.todo = append(q.todo, int32(a))
	slices.Reverse(q.todo)
	// among the ways that cost the same the one with the fewest turns: as far as possible with one straight and one diagonal piece
	l, o := q.todo, []int{a}
	for at := 0; at < len(l)-1; {
		next, turn := at+1, -1
		for j := min(len(l)-1, at+36); j > at+1; j-- {
			if m, c := q.elbow(int(l[at]), int(l[j])); m >= 0 && c <= q.cost[l[j]]-q.cost[l[at]]+turnToll {
				next, turn = j, m
				break
			}
		}
		if turn >= 0 && turn != int(l[at]) && turn != int(l[next]) {
			o = append(o, turn)
		}
		o = append(o, int(l[next]))
		at = next
	}
	return o
}

var turnToll int32 = 8 // what a turn costs; a tile of road costs 9

// elbow goes from one tile to another with at most one turn: where that is, and what it costs; -1: something is in the way.
func (q *ways) elbow(a, b int) (turn int, cost int32) {
	dx, dy := b%q.w-a%q.w, b/q.w-a/q.w
	m, far := min(abs(dx), abs(dy)), max(abs(dx), abs(dy))
	across, along := -1, -1
	for d := range 8 {
		switch {
		case d > 3 && wayX[d] == sgn(dx) && wayY[d] == sgn(dy):
			across = d
		case d < 4 && (abs(dx) > abs(dy) && wayX[d] == sgn(dx) && wayY[d] == 0 || abs(dy) > abs(dx) && wayY[d] == sgn(dy) && wayX[d] == 0):
			along = d
		}
	}
	turn, cost = -1, 1<<30
	for first := range 2 {
		at, sum, bend := a, int32(0), a
		for i := range far {
			d := along
			if first == 0 && i < m || first == 1 && i >= far-m {
				d = across
			}
			if first == 0 && i == m || first == 1 && i == far-m {
				bend = at
			}
			k, c := q.step(at, d)
			if c == 0 {
				at = -1
				break
			}
			at, sum = k, sum+c
		}
		if at == b && sum < cost {
			turn, cost = bend, sum
		}
	}
	return
}

func (q *ways) push(v node) {
	q.heap = append(q.heap, v)
	l := q.heap
	for i := len(l) - 1; i > 0 && l[i].f < l[(i-1)/2].f; i = (i - 1) / 2 {
		l[i], l[(i-1)/2] = l[(i-1)/2], l[i]
	}
}

func (q *ways) pop() int32 {
	l := q.heap
	v := l[0]
	l[0] = l[len(l)-1]
	l = l[:len(l)-1]
	q.heap = l
	for i := 0; ; {
		c := 2*i + 1
		if c >= len(l) {
			break
		}
		if c+1 < len(l) && l[c+1].f < l[c].f {
			c++
		}
		if l[i].f <= l[c].f {
			break
		}
		l[i], l[c] = l[c], l[i]
		i = c
	}
	return v.at
}

// ---- in pixels

// clear tells whether nothing stands between two points of which one is straight or diagonally beside the other.
func (p *Place) clear(a, b [2]int) bool {
	dx, dy := b[0]-a[0], b[1]-a[1]
	for range max(abs(dx), abs(dy)) {
		if a[0], a[1] = a[0]+sgn(dx), a[1]+sgn(dy); !p.Free(a[0], a[1], feet) {
			return false
		}
	}
	return true
}

// bend goes from one point to another with at most one turn, first diagonally or first straight, whatever is possible; nil: neither is.
func (p *Place) bend(a, b [2]int, across bool) [][2]int {
	dx, dy := b[0]-a[0], b[1]-a[1]
	m := min(abs(dx), abs(dy))
	if m == 0 || abs(dx) == abs(dy) {
		if p.clear(a, b) {
			return [][2]int{b}
		}
		return nil
	}
	l := [2][2]int{{a[0] + sgn(dx)*m, a[1] + sgn(dy)*m}, {b[0] - sgn(dx)*m, b[1] - sgn(dy)*m}}
	for i := range l {
		if k := l[(i+b2i(!across))&1]; p.clear(a, k) && p.clear(k, b) {
			return [][2]int{k, b}
		}
	}
	return nil
}

// Way finds the points at which somebody turns who goes from one point to another, all in pixels. The last one is the goal, or the point
// closest to it that he can reach. nil: he cannot come closer than he is.
func (p *Place) Way(x0, y0, x1, y1 int) [][2]int {
	return p.wayTo([2]int{x0, y0}, [2]int{x1, y1}, true)
}

func (p *Place) wayTo(from, to [2]int, across bool) [][2]int {
	if from == to {
		return nil
	}
	free := p.Free(to[0], to[1], feet)
	if free && dist(to[0]-from[0], to[1]-from[1]) < 100 { // it can be seen
		if o := p.bend(from, to, across); o != nil {
			return p.onRails(from, o)
		}
	}
	q := p.ways()
	a := q.entry(p, from[0], from[1])
	if a < 0 {
		return nil
	}
	b := q.exit(to[0], to[1], a)
	if b == a && !free {
		return nil
	}
	var o [][2]int
	if a != b {
		l := q.search(a, b)
		if l == nil {
			return nil
		}
		// from where he is to the first turn, if he can; otherwise first to the middle of the tile
		if o = p.bend(from, q.middle(l[1]), across); o == nil {
			if o = p.bend(from, q.middle(a), true); o == nil {
				o = [][2]int{q.middle(a)}
			}
			o = append(o, q.middle(l[1]))
		}
		for _, k := range l[2:] {
			o = append(o, q.middle(k))
		}
	} else {
		o = [][2]int{q.middle(a)}
	}
	if free { // the last steps lead to the point itself
		was := from
		if len(o) > 1 {
			was = o[len(o)-2]
		}
		if m := p.bend(was, to, across); m != nil {
			o = append(o[:len(o)-1], m...)
		} else if m := p.bend(o[len(o)-1], to, across); m != nil {
			o = append(o, m...)
		}
	}
	// what lies in the middle of a straight piece is no turn
	n, was := 0, from
	for i, k := range o {
		if k == was {
			continue
		}
		if i+1 < len(o) && bearing(was, k) >= 0 && bearing(was, k) == bearing(k, o[i+1]) {
			continue
		}
		o[n] = k
		n++
		was = k
	}
	if n == 0 {
		return nil
	}
	return p.onRails(from, o[:n])
}

// bearing is the direction of a piece of a way, 0..8, or -1 if it is none of the eight.
func bearing(a, b [2]int) int {
	dx, dy := b[0]-a[0], b[1]-a[1]
	if dx != 0 && dy != 0 && abs(dx) != abs(dy) {
		return -1
	}
	return (sgn(dy)+1)*3 + sgn(dx) + 1
}

// onRails: whoever climbs a ladder does it in its middle.
func (p *Place) onRails(from [2]int, o [][2]int) (l [][2]int) {
	if p.House == nil {
		return o
	}
	was := from
	for _, k := range o {
		if abs(k[1]-was[1]) > 12 && abs(k[0]-was[0]) < 8 {
			for y := min(was[1], k[1]); y <= max(was[1], k[1]); y += 4 {
				if r := p.ladderAt(k[0], y); r != nil {
					if k[0] = r[0]; len(l) > 0 {
						l[len(l)-1][0] = r[0]
					} else if from[0] != r[0] {
						l = append(l, [2]int{r[0], from[1]})
					}
					break
				}
			}
		}
		l, was = append(l, k), k
	}
	return
}

// ---- going

// even rounds a speed to halves of a pixel. With those the steps on the screen follow each other like clockwork, and the picture glides.
func even(speed int) int { return max(128, (speed+64)&^127) }

// share gives a part of a speed; one that is even stays even.
func share(speed, n, of int) int {
	if speed&127 == 0 {
		return even(speed * n / of)
	}
	return max(1, speed*n/of)
}

// oblique is how fast one goes along each axis on a diagonal.
func oblique(speed int) int { return share(speed, 181, 256) }

// follow goes along the way; true at its end. What is left of a tick at a turn is used behind it, so that he does not hesitate there.
func (a *Actor) follow(speed int) bool {
	p := a.Place
	if len(a.way) == 0 || p == nil {
		return true
	}
	if p.ladderAt(a.Px()) != nil {
		speed = share(speed, 5, 8)
	}
	a.moved = speed
	wide := min(a.Wide, feet)
	for left := 256; left > 0 && len(a.way) > 0; {
		q := a.way[0]
		dx, dy := q[0]<<8+128-a.X, q[1]<<8+128-a.Y
		if dx == 0 && dy == 0 {
			a.way = a.way[1:]
			continue
		}
		v, far := speed, max(abs(dx), abs(dy))
		if dx != 0 && dy != 0 {
			v, far = oblique(speed), min(abs(dx), abs(dy))
		}
		n := min(far, max(1, v*left>>8))
		x, y := a.X+sgn(dx)*n, a.Y+sgn(dy)*n
		if !p.Free(x>>8, y>>8, wide) {
			return a.barred(sgn(dx)*n, sgn(dy)*n)
		}
		a.X, a.Y, a.stuck = x, y, 0
		if d := abs(dx) + abs(dy); d > 24<<8 || dx != 0 && d > 12<<8 { // for a few steps he does not turn round
			a.face(dx, dy)
		}
		left -= max(1, n<<8/v)
	}
	return len(a.way) == 0
}

// barred: something stands where nothing stood when the way was looked for. He goes round it, and gives up only if there is no other way.
func (a *Actor) barred(vx, vy int) bool {
	a.step(vx, vy)
	if a.stuck++; a.stuck < 6 {
		return false
	}
	a.stuck = 0
	if a.turns++; a.turns > 4 {
		a.way = nil
		return true
	}
	x, y := a.Px()
	end := a.way[len(a.way)-1]
	a.way = a.Place.Way(x, y, end[0], end[1])
	return len(a.way) == 0
}

// Walk goes to a point in pixels and looks for a way; false if he could not come close.
func (s *S) Walk(x, y int) bool {
	a := s.A
	a.set = ""
	ax, ay := a.Px()
	if dist(ax-x, ay-y) < 3 {
		return true
	}
	a.turns, a.stuck = 0, 0
	a.way = a.Place.Way(ax, ay, x, y)
	if len(a.way) > 0 {
		a.face(x-ax, y-ay)
	}
	sp := a.Speed
	if a == &s.W.hero.Actor {
		if s.W.steered() && dist(ax-x, ay-y) > 60 {
			sp = sp * haste / 256
		}
		sp = even(sp * s.W.pace() / 100)
	}
	for !a.follow(sp) {
		s.Wait(1)
	}
	ax, ay = a.Px()
	return dist(ax-x, ay-y) < 24
}

const haste = 427 // how much faster he runs than he walks, 256: as fast

// led: he goes to where the mouse points, as long as its button is held, and then on to where it was last.
func (s *S) led() {
	w, h := s.W, s.W.hero
	h.turns, h.stuck = 0, 0
	at, wait, fast := [2]int{-1 << 20, 0}, 0, false
	for {
		x, y := h.Px()
		d := dist(h.goal[0]-x, h.goal[1]-y)
		if wait--; wait <= 0 && h.goal != at {
			at, wait = h.goal, 6
			dx, dy := abs(at[0]-x), abs(at[1]-y)
			h.way = h.Place.wayTo([2]int{x, y}, at, min(dx, dy)*12 > max(dx, dy)*5) // in the direction that is closest to that of the mouse
		}
		if d > 70 {
			fast = true
		} else if d < 30 {
			fast = false
		}
		sp := h.Speed
		if fast {
			sp = sp * haste / 256
		}
		if h.follow(even(sp*w.pace()/100)) && !h.mouse {
			return
		}
		s.Wait(1)
	}
}
