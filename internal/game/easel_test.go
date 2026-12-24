package game

import (
	"slices"
	"testing"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

func easelAt(t *testing.T) (*Game, *easeling) {
	g, w := playing(t)
	g.Blind = true
	for _, f := range w.Friends {
		f.Met = true
	}
	w.atEasel()
	w.playGame("easel")
	through(g, w, 80)
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("the easel did not open: %T", g.Top())
	}
	m := f.m.(*easeling)
	g.Pop()
	m.begin(blank())
	m.order = nil
	g.wait(2)
	return g, m
}

// Every page of the book can be coloured, and then it looks as it was drawn.
func TestEaselBook(t *testing.T) {
	_, m := easelAt(t)
	for _, b := range bookNames {
		m.openBook(b.ID)
		n, small := len(m.done), 0
		for i := range m.page.area {
			small += b2i(m.page.area[i] < 0)
		}
		if n < 6 || n > 90 || len(m.page.keys) > 20 {
			t.Errorf("%s: %d areas, %d colours", b.ID, n, len(m.page.keys))
		}
		for no := range m.page.keys {
			if m.waits(no) == 0 {
				t.Errorf("%s: nothing to do for number %d", b.ID, no+1)
			}
		}
		for k := 0; m.left > 0 && k < 200; k++ {
			m.next = 0
			m.robot()
		}
		if m.left > 0 || !m.faithful() {
			t.Errorf("%s: %d areas left, faithful %v", b.ID, m.left, m.faithful())
		}
		s := px.Get("pt_book_" + b.ID).F[0]
		for i, k := range m.p {
			if q := s.Get(i%ptW-s.AX, i/ptW-s.AY); q != k {
				t.Errorf("%s: dot %d,%d is %d instead of %d", b.ID, i%ptW, i/ptW, k, q)
				break
			}
		}
		t.Logf("%s: %d areas, %d colours, %d small dots", b.ID, n, len(m.page.keys), small)
	}
}

// solve paints stripes until an order is content.
func (o *order) solve() []uint8 {
	p, row := blank(), 0
	need := map[string]int{}
	for _, q := range o.Wish {
		need[q.Kind] = q.N
	}
	paint := func(rows int, k uint8) {
		for ; rows > 0 && row < ptH; rows, row = rows-1, row+1 {
			for x := range ptW {
				p[row*ptW+x] = k
			}
		}
	}
	most := ptH
	if n, ok := need["few"]; ok {
		most = n
	}
	shades := func(hue string) (l []uint8) {
		for _, k := range paints {
			b := bright(px.Pal[k])
			if k != paper && (hue == "" || hueOf(k) == hue) && (need["light"] == 0 || b > 168) && (need["dark"] == 0 || b < 92) {
				l = append(l, k)
			}
		}
		if len(l) == 0 {
			for _, k := range paints {
				if k != paper && hueOf(k) == hue {
					l = append(l, k)
				}
			}
		}
		return
	}
	used := 0
	for _, hue := range []string{"green", "blue", "gold", "orange", "red", "violet", "grey"} {
		n := need[hue]
		if n == 0 {
			continue
		}
		l := shades(hue)
		rows := (n*ptH + 99) / 100
		k := min(len(l), rows, max(1, most-used-b2i(need["dark"]+need["light"] > 0)))
		for i := range k {
			paint((rows+k-1)/k, l[i])
			used++
		}
	}
	rest := 0
	if n := max(need["dark"], need["light"]); n > 0 {
		rest = (n*ptH + 99) / 100
	}
	l := shades("")
	for i := 0; i < len(l) && used < most && (rest > 0 || used < need["cols"]); i++ {
		n := max(1, (rest+3)/4)
		if used == most-1 {
			n = rest
		}
		paint(max(n, 1), l[i])
		rest -= n
		used++
	}
	if _, ok := need["full"]; ok {
		paint(ptH, l[0])
	}
	if _, ok := need["mirror"]; ok { // enough to be seen
		paint(ptH/2-row, l[0])
	}
	return p
}

// What the neighbours wish can be painted.
func TestEaselOrders(t *testing.T) {
	who := map[string]int{}
	for i := range orders {
		o := &orders[i]
		who[o.Who]++
		s := glance(blank())
		if o.met(&s) {
			t.Errorf("%s: %q is content with an empty canvas", o.Who, o.Ask.En)
		}
		for _, q := range o.Wish {
			if q.text() == "" {
				t.Errorf("%s: no words for %s", o.Who, q.Kind)
			}
		}
		if s = glance(o.solve()); !o.met(&s) {
			t.Errorf("%s: %q cannot be painted: %v, %+v", o.Who, o.Ask.En, o.Wish, s)
		}
	}
	for _, d := range folkDefs {
		if who[d.ID] == 0 || paintThanks[d.ID].En == "" {
			t.Errorf("%s has no wish or no thanks", d.ID)
		}
	}
	_, w := playing(t)
	n := 0
	for _, f := range w.Friends {
		f.Met = true
	}
	for range 40 {
		if w.paintOrder() != nil {
			n++
		}
		w.Clock.Civ += 1440
	}
	if n < 38 {
		t.Errorf("an order on only %d of 40 days", n)
	}
}

func TestEaselTools(t *testing.T) {
	_, m := easelAt(t)
	count := func(k uint8) (n int) {
		for _, q := range m.p {
			n += b2i(q == k)
		}
		return
	}
	m.sketch()
	if n := count(paper); n > ptN/10 {
		t.Errorf("%d dots of the sketch are empty", n)
	}
	for i, k := range m.p {
		if paintOf[k] == 0 {
			t.Fatalf("dot %d has a colour that is not in the tin: %d", i, k)
		}
	}
	// every step can be taken back and done again
	last := slices.Clone(m.p)
	n := 0
	for len(m.old) > 0 {
		m.step(&m.old, &m.later)
		n++
	}
	if count(paper) != ptN || n < 10 {
		t.Errorf("%d steps back, %d dots are empty", n, count(paper))
	}
	for len(m.later) > 0 {
		m.step(&m.later, &m.old)
	}
	if !slices.Equal(last, m.p) {
		t.Error("forward again it is another picture")
	}
	// the mirror
	m.begin(blank())
	m.mirror, m.tool, m.col = 4, toBrush, 12
	m.press(5, 5, true, false)
	m.press(20, 9, false, false)
	if s := glance(m.p); s.same != 100 || count(paints[12]) < 40 {
		t.Errorf("in the mirror: %d of a hundred are the same, %d dots", s.same, count(paints[12]))
	}
	m.press(5, 5, true, true)
	if m.p[5*ptW+5] != paper {
		t.Error("it cannot be wiped off")
	}
	// all stamps
	for _, id := range stampsAll() {
		m.begin(blank())
		m.stamp, m.tool = id, toStamp
		for flip := range 2 {
			m.flip = flip > 0
			m.press(32, 22, true, false)
		}
		if count(paper) == ptN && id != "k_null" {
			t.Errorf("the stamp %s leaves nothing", id)
		}
	}
	// a photograph becomes areas
	c := px.NewCanvas(W, H)
	m.w.g.Blind = false
	m.w.paint(c)
	m.w.g.Blind = true
	p := fromPhoto(c)
	areas := 0
	seen := make([]bool, ptN)
	for i := range p {
		if !seen[i] {
			areas++
			for _, k := range patchOf(p, i) {
				seen[k] = true
			}
		}
	}
	if s := glance(p); areas > 700 || s.cols < 4 {
		t.Errorf("the photograph has %d areas and %d colours", areas, s.cols)
	}
	t.Logf("a photograph has %d areas", areas)
}

// With the keys: paint, go to the tin, pause, put it away, go on, finish, give it to somebody.
func TestEaselKeys(t *testing.T) {
	g, m := easelAt(t)
	w := m.w
	g.Blind = false // the tin listens while it is painted
	m.x, m.y = 10<<8, 10<<8
	g.hold(1, KA)
	g.hold(40, KA, KRight)
	g.wait(2)
	if n := len(m.old); n != 1 || m.p[10*ptW+14] != paints[m.col] {
		t.Fatalf("%d strokes, the dot is %d", n, m.p[10*ptW+14])
	}
	col := m.col
	g.press(KBag)
	g.press(KRight)
	g.press(KRight)
	g.press(KA)
	if m.shelf || m.col == col {
		t.Errorf("the tin: shelf %v, colour %d", m.shelf, m.col)
	}
	if g.wait(2); len(m.old) != 1 {
		t.Error("the key that chose a colour has painted as well")
	}
	g.press(K5)
	if m.tool != toBucket {
		t.Errorf("tool %d", m.tool)
	}
	g.press(KMenu)
	g.wait(3)
	if _, ok := g.Top().(*sheet); !ok {
		t.Fatalf("no pause but %T", g.Top())
	}
	g.press(KB)
	g.wait(3)
	p := slices.Clone(m.p)
	m.keep()
	g.quitGame(m.info)
	through(g, w, 80)
	w.save(g, 1)
	v := readWorld(g, 1)
	if v == nil || v.Draft == nil || !slices.Equal(v.Draft.P, p) {
		t.Fatal("the picture on the easel was not saved")
	}
	w.playGame("easel")
	through(g, w, 80)
	m = g.Top().(*front).m.(*easeling)
	if m.Choose("play") {
		t.Fatal("it did not ask what becomes of the picture on the easel")
	}
	g.wait(3)
	g.press(KA)
	g.wait(3)
	if g.Top() != Screen(m) || !slices.Equal(m.p, p) {
		t.Fatalf("it does not go on: %T", g.Top())
	}
	m.finish()
	g.wait(20)
	f, ok := g.Top().(*framed)
	if !ok || len(w.Pictures) != 1 || w.Draft != nil || w.Store["painting:0"] != 1 {
		t.Fatalf("not finished: %T, %d pictures", g.Top(), len(w.Pictures))
	}
	if w.Pictures[0].Name == "" || w.works() != 1 {
		t.Errorf("the picture is called %q", w.Pictures[0].Name)
	}
	w.bestow(f.n, "moss", 6)
	hangs := 0
	for _, q := range w.places["moss"].Things {
		hangs += b2i(q.Piece != nil && q.Piece.ID == "painting:0")
	}
	if hangs != 1 || w.Store["painting:0"] != 0 || w.Pictures[0].For != "moss" {
		t.Errorf("%d pictures hang at Moss's", hangs)
	}
	g.press(KMenu)
	through(g, w, 80)
	if _, ok := g.Top().(*play); !ok {
		t.Errorf("at the end there is %T", g.Top())
	}
	for who, q := range nails { // every wall takes one
		w.Flags["hung:"+who] = 1
		w.hang(who)
		w.hang(who)
		n := 0
		for _, k := range w.places[q.House].Things {
			n += b2i(k.Piece != nil && k.Piece.ID == "painting:0")
		}
		if n != 1 {
			t.Errorf("%s: %d pictures on the wall", who, n)
		}
	}
}

// What he paints by himself is a picture, and there are not too many of them.
func TestDoodles(t *testing.T) {
	_, w := playing(t)
	for _, f := range w.Friends {
		f.Met = true
	}
	names := map[string]int{}
	for i := range 400 {
		p, name := w.doodle(NewRand(uint64(i)), i, i%24, Weather(i%7))
		if len(p) != ptN || slices.Contains(p, 0) || name.En == "" || name.Zh == "" {
			t.Fatalf("picture %d %q is broken", i, name.En)
		}
		if s := glance(p); s.cols < 2 {
			t.Errorf("%q has %d colours", name.En, s.cols)
		}
		names[name.En]++
	}
	n := 0
	for day := range 200 {
		n += b2i(w.paintsHimself(w.rnd, day, 12, Sunny).En != "")
	}
	if n != 40 || len(w.Pictures) != 40 || w.works() != 0 {
		t.Errorf("%d pictures of his own in 200 days", n)
	}
	t.Logf("%d different names", len(names))
}

// Who looks to the left with something in his hand is drawn the other way round, also when he has turned while he did it.
func TestMirroredFigure(t *testing.T) {
	g, w := playing(t)
	g.Blind = false
	h := w.hero
	for _, n := range []string{"paint", "rodhold", "read", "hammer"} {
		if !handedness[Clips[n]] {
			t.Errorf("%s: nothing in his hand", n)
		}
		h.Dir, h.set = Left, n
		g.wait(3)
		if !h.flip {
			t.Errorf("%s: he holds it on the wrong side", n)
		}
		h.Dir = Right
		if g.wait(3); h.flip {
			t.Errorf("%s: he is the wrong way round", n)
		}
	}
	h.set = ""
}
