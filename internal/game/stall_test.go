package game

import (
	"reflect"
	"slices"
	"testing"
)

func stallAt(t *testing.T) (*Game, *stalling) {
	g, w := playing(t)
	g.Blind = true
	w.Coins = 600
	for _, f := range w.Friends {
		f.Met = true
	}
	w.setSky(1200, Sunny)
	w.atStall()
	w.playGame("stall")
	through(g, w, 80)
	f, ok := g.Top().(*front)
	if !ok {
		t.Fatalf("the stall did not open: %T", g.Top())
	}
	return g, f.m.(*stalling)
}

// Every dish has one to four words, and every word can be had in many ways.
func TestStallSavours(t *testing.T) {
	var count [12]int
	rich := 0
	for _, d := range Dishes {
		m := savourOf(d)
		if n := ones(m); n < 1 || n > 4 {
			t.Errorf("%s: %s", d.ID, savourWords(m))
		} else {
			rich += b2i(n > 2)
		}
		for i := range count {
			count[i] += m >> i & 1
		}
		if _, ok := cookers[d.How]; !ok {
			t.Errorf("%s cannot be cooked: %s", d.ID, d.How)
		}
	}
	if len(flavours) != len(count) {
		t.Fatalf("%d words", len(flavours))
	}
	for i, n := range count {
		if n < 6 {
			t.Errorf("only %d dishes are %s", n, flavours[i].Name.En)
		}
	}
	t.Logf("%d of %d dishes have three words or more; each word: %v", rich, len(Dishes), count)
	for id := range savours {
		if dishByID[id] == nil {
			t.Errorf("there is no dish %s", id)
		}
	}
	for i := range dinerDefs {
		d := &dinerDefs[i]
		if d.name().Zh == "" || d.Note.Zh == "" || d.Want == 0 && d.Habit != "sits" || d.Want&d.Hate != 0 {
			t.Errorf("guest %s is not finished", d.ID)
		}
	}
}

// What goes onto the board comes out of the bag; what is left goes back; and nothing is lost if the game is closed.
func TestStallBag(t *testing.T) {
	g, m := stallAt(t)
	w := m.w
	w.Bag = nil
	for _, s := range []Stack{{"mushroom_brown", 9, 1}, {"egg", 5, 0}, {"flour", 5, 0}, {"milk", 6, 2}, {"radish", 7, 0}, {"carrot", 4, 1}, {"coffee", 2, 1}} {
		if Items[s.ID] == nil {
			t.Fatalf("no %s", s.ID)
		}
		w.add(s.ID, s.N, s.Q)
	}
	before := slices.Clone(w.Bag)
	if !m.Choose("play") {
		p, ok := g.Top().(*stallPrep)
		if !ok {
			t.Fatalf("no board: %T", g.Top())
		}
		if !reflect.DeepEqual(before, w.Bag) {
			t.Error("looking at the board has changed the bag")
		}
		own := 0
		for _, n := range p.own {
			own += n
		}
		coins := w.Coins
		t.Logf("suggested: %v, %d of it his own, goods for %d, %d guests expected", p.plan, own, p.cost, p.expected)
		if own == 0 || p.sum() < p.expected/2 || len(p.plan) < 3 {
			t.Error("that is no good board")
		}
		if !p.begin() || w.Coins != coins-p.cost {
			t.Errorf("it has cost %d instead of %d", coins-w.Coins, p.cost)
		}
	}
	if g.Top() != Screen(m) {
		t.Fatalf("not open: %T", g.Top())
	}
	total := func(l []Stack) map[string]int {
		n := map[string]int{}
		for _, s := range l {
			n[s.ID+num(s.Q)] += s.N
		}
		return n
	}
	if !reflect.DeepEqual(total(append(slices.Clone(w.Bag), w.Lent...)), total(before)) {
		t.Error("something got lost on the way to the counter")
	}
	m.close()
	if !reflect.DeepEqual(total(w.Bag), total(before)) || len(w.Lent) > 0 {
		t.Error("something got lost on the way back")
	}
	// closed in the middle of an evening
	w.Lent = []Stack{{"milk", 3, 2}}
	n := w.count("milk")
	g.enter(w, 0)
	if w.count("milk") != n+3 || w.Lent != nil {
		t.Errorf("%d milk instead of %d", w.count("milk"), n+3)
	}
}

// Whole evenings, from the first to the one when everybody knows the stall. Every one of them ends, and the better the stall is known the
// more it brings.
func TestStallEvenings(t *testing.T) {
	g, m := stallAt(t)
	w := m.w
	evening := func(known bool, seed int) (coins, guests, loved, ticks int) {
		w.Daily = map[string]int{}
		w.Clock.Civ += 1440
		w.setSky(1200, []Weather{Sunny, Rain, Snow}[seed%3])
		w.Coins = 2000
		for g.Top() != Screen(m) {
			g.Pop()
		}
		m.prepare()
		p := g.Top().(*stallPrep)
		p.suggest()
		if !p.begin() {
			t.Fatal("it did not open")
		}
		cost := p.cost
		m.r = NewRand(uint64(seed)*99 + 3)
		for ticks = range 60 * 600 {
			m.a.T++
			if m.step(m.think()); m.still {
				break
			}
			if len(m.l) > len(m.seats)*2 || m.coins < 0 {
				t.Fatalf("%d guests, %d coins", len(m.l), m.coins)
			}
		}
		if !m.still {
			t.Fatalf("the evening does not end: %d guests, %d plates", len(m.l), m.plates())
		}
		return m.coins - cost, m.guests, m.loved, ticks
	}
	var first, last int
	for i := range 6 {
		c, n, l, k := evening(false, i)
		t.Logf("evening %d: %d coins more than the goods cost, %d guests, %d of them happy, %d seconds, known %d", i, c, n, l, k/60, w.Count["fame"])
		first += c
		if n < 6 {
			t.Errorf("only %d guests", n)
		}
	}
	if w.Count["fame"] < 60 || first < 100 {
		t.Errorf("after six good evenings: known %d, %d coins", w.Count["fame"], first)
	}
	w.Count["fame"] = 700
	for _, u := range stallUps {
		w.Flags["up:stall:"+u.ID] = 3
	}
	for _, d := range Dishes {
		w.learn(d.ID)
	}
	seen := map[string]bool{}
	for i := range 6 {
		c, n, l, k := evening(true, i+10)
		t.Logf("later %d: %d coins, %d guests, %d of them happy, %d seconds; %v", i, c, n, l, k/60, w.Tonight)
		last += c
		for id := range m.seen {
			seen[id] = true
		}
	}
	if last < first*2 {
		t.Errorf("a famous stall brings %d, a new one %d", last, first)
	}
	if len(seen) < 15 {
		t.Errorf("only %d kinds of guests in six evenings", len(seen))
	}
}

// A dish that stays on the fire goes from raw to charcoal, and one can take it off at any time after the first half.
func TestStallFire(t *testing.T) {
	_, m := stallAt(t)
	var d *Dish
	for _, k := range Dishes {
		if k.How == "fry" {
			d = k
			break
		}
	}
	m.open([]slip{{d: d, taste: savourOf(d), l: make([]serving, 5)}}, true)
	m.x = m.fireX(0) << 8
	if !m.start(0) {
		t.Fatal("it does not cook")
	}
	at := -1
	for i := range m.fire {
		if m.fire[i].dish != nil {
			at = i
		}
	}
	was, order := -1, []int{}
	for range 60 * 20 {
		m.burn()
		if s := m.fire[at].state(); s != was {
			was = s
			order = append(order, s)
		}
	}
	if !slices.Equal(order, []int{ckRaw, ckNearly, ckGood, ckPerfect, ckGood, ckOver, ckBurnt}) {
		t.Errorf("it goes through %v", order)
	}
	if !m.take(at) || m.load == nil || m.load.state != ckBurnt || m.take(at) {
		t.Error("the charcoal stays where it is")
	}
}
