package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What comes by without being asked for, whether the player steers or not: every few minutes something happens somewhere near him. It
// runs beside everything else, he can look at it, walk up to it, or leave it alone.

// chance is one of these things. Fits is 0 if it cannot happen now, or how likely it is.
type chance struct {
	ID   string
	Fits func(w *World, m *moment) int
	Do   func(s *S)
}

// tickChance lets the next one come when it is time.
func (w *World) tickChance() {
	if w.Stay && w.T < 60*60 || w.slot == 0 && !w.eager { // not in pictures and at the title
		return
	}
	if w.chanceT == 0 {
		w.chanceT = w.rnd.In(70, 150) * 60
	}
	if w.chanceT--; w.chanceT > 0 {
		return
	}
	w.chanceT = w.rnd.In(170, 330) * 60
	if q := w.pickChance(); q != nil {
		w.happens(q)
	} else {
		w.chanceT = 40 * 60
	}
}

func (w *World) pickChance() *chance {
	h, m := w.hero, w.moment()
	if w.talk != nil || w.angling != nil || w.light != nil || w.g.wipe != nil || w.g.tilt != nil || h.lifted || h.script != nil && !h.soft || h.set == "bed" || h.set == "sleep" || w.event != "" {
		return nil
	}
	odds, sum := make([]int, len(chances)), 0
	for i, q := range chances {
		if slices.Contains(w.lately, q.ID) {
			continue
		}
		odds[i] = max(0, q.Fits(w, m))
		sum += odds[i]
	}
	if sum == 0 {
		return nil
	}
	k := w.rnd.N(sum)
	for i, n := range odds {
		if k -= n; k < 0 {
			return chances[i]
		}
	}
	return nil
}

// happens starts one of them.
func (w *World) happens(q *chance) {
	if w.lately = append(w.lately, q.ID); len(w.lately) > 6 {
		w.lately = w.lately[1:]
	}
	w.stat("chance:" + q.ID)
	w.event = q.ID
	w.show(func(s *S) {
		defer func() { w.event = "" }()
		q.Do(s)
	})
}

// clearing looks for free ground so far from him that he sees it at once and has to walk a little.
func (w *World) clearing(near, far, wide int) (int, int, bool) {
	hx, hy := w.hero.Px()
	for range 60 {
		a, r := w.rnd.N(256), w.rnd.In(near, far)
		x, y := hx+r*px.Cos(a)>>14, hy+r*px.Sin(a)*2/3>>14
		if y < hy-58 || y > hy+66 || !w.here.Free(x, y, wide) || !w.here.Free(x, y-6, wide) {
			continue
		}
		if g := w.here.G; g != nil {
			if k := g.At(x/T8, y/T8); k >= water && k != soft && k != plaza || w.here == w.land && acreAt(x, y, wide/2) != nil {
				continue
			}
		}
		if !w.here.covered(x, y) && w.here.joined(hx, hy, x, y) {
			return x, y, true
		}
	}
	return 0, 0, false
}

// covered tells whether a tree or a house stands before a point of the ground.
func (p *Place) covered(x, y int) bool {
	for _, t := range p.Things {
		if f := t.S.F[0]; f.H > 24 && t.Y > y && t.Y-t.Lift-f.AY < y && abs(t.X-x) < f.W/2+8 {
			return true
		}
	}
	return false
}

// lay puts something down that he can use until it is gone.
func (w *World) lay(name, use string, x, y int) *Thing {
	t := &Thing{S: px.Get(name), X: x, Y: y, Use: use, Tag: "chance", block: []int{0, 0, 0, 0}}
	p := w.here
	p.Things = append(p.Things, t)
	p.Sort()
	return t
}

// lure lets him go there if nobody steers him, and use it. i counts the ticks since it lies there: he may need a second hint.
func (w *World) lure(t *Thing, i int) {
	h := w.hero
	if i%1200 != 0 || t.Hidden || t.Data > 0 || w.steered() || h.script != nil && !h.soft || h.Place != w.here || !slices.Contains(w.here.Things, t) {
		return
	}
	w.run(&h.Actor, true, func(s *S) {
		s.A.sign, s.A.signT = "bang", 50
		s.Wait(40)
		s.use(t)
		t.Data++
	})
}

// lies waits until somebody has taken it, at most n ticks.
func (s *S) lies(t *Thing, n int) {
	for i := 0; i < n && !t.Hidden; i++ {
		s.W.lure(t, i)
		s.Wait(1)
	}
}

// until waits while something is there, at most n ticks.
func (s *S) until(n int, f func() bool) bool {
	for range n {
		if f() {
			return true
		}
		s.Wait(1)
	}
	return false
}

// glances makes him look up if he has nothing to do.
func (w *World) glances(clip, sign string) {
	h := w.hero
	h.sign, h.signT = sign, 60
	if h.script == nil && h.moved == 0 {
		w.run(&h.Actor, true, func(s *S) { s.Loop(clip, 80) })
	}
}

// awaits: something comes down for him. Who lives by himself leaves what he was about, looks up and waits for it.
func (w *World) awaits(x, y, n int) {
	h := w.hero
	if w.steered() || h.Place != w.here || h.script != nil && !h.soft || h.lifted {
		w.glances("lookup", "query")
		return
	}
	h.sign, h.signT = "query", 60
	w.run(&h.Actor, true, func(s *S) {
		s.FaceTo(x, y)
		s.Loop("lookup", n)
		s.Wait(20)
	})
}

func onLand(w *World) int { return b2i(w.here == w.land && w.hero.Place == w.land) }

func setChances() {
	dry := func(w *World, m *moment) int { return onLand(w) * b2i(!m.wet && !m.snowy) }
	chances = []*chance{
		{"parcel", func(w *World, m *moment) int { return 10 * dry(w, m) * b2i(m.h >= 7 && m.h < 21) }, parcelLands},
		{"plane", func(w *World, m *moment) int { return 10 * dry(w, m) * b2i(!m.night) }, planeLands},
		{"visitor", func(w *World, m *moment) int { return 13 * dry(w, m) * b2i(!m.night) }, crabPasses},
		{"ducks", func(w *World, m *moment) int { return 9 * onLand(w) * b2i(!m.night && !m.snowy) }, ducksCross},
		{"cloud", func(w *World, m *moment) int {
			return 9 * onLand(w) * b2i(!m.wet && m.h >= 9 && m.h < 17 && w.nowAir().Cloud < 150)
		}, shadowPasses},
		{"mole", func(w *World, m *moment) int { return 8 * dry(w, m) }, moleAsks},
		{"ufo", func(w *World, m *moment) int { return 14 * dry(w, m) * b2i(m.night || m.h >= 21) }, saucer},
		{"vending", func(w *World, m *moment) int { return 14 * onLand(w) * b2i(m.h >= 22 || m.h < 4) }, vendingAppears},
		{"whale", func(w *World, m *moment) int {
			return 26*b2i(w.here.ID == "lake" || w.here.ID == "seaside") + 12*onLand(w)*b2i(w.quarter() == "lake" || w.quarter() == "beach")
		}, whaleRises},
		{"bow", func(w *World, m *moment) int { return 200 * onLand(w) * b2i(w.nowAir().Bow > 90) }, bowEnds},
		{"fuse", func(w *World, m *moment) int { return 60 * b2i(w.here.ID == "home" && w.weather() == Storm) }, fuseBlows},
		{"radio", func(w *World, m *moment) int {
			return 9 * b2i(w.here.ID == "home" && len(w.here.having("music")) > 0 && (m.eve || m.night))
		}, radioSpeaks},
		{"bubbles", func(w *World, m *moment) int { return 7 * dry(w, m) * b2i(!m.night && !m.cold) }, bubblesDrift},
		{"knock", func(w *World, m *moment) int { return 12 * b2i(w.here.ID == "home" && m.h >= 9 && m.h < 21) }, someoneKnocks},
	}
}

var chances []*chance

// ---- a parcel on a balloon

func parcelLands(s *S) {
	w := s.W
	x, y, ok := w.clearing(36, 92, 16)
	if !ok {
		return
	}
	box, ball := w.bring("z_parcel", w.land, x, y, 120), w.bring("z_balloon", w.land, x, y, 128)
	defer w.dismiss(box)
	for i := 0; box.Z > 0; i++ {
		if box.Z--; box.Z == 80 {
			w.awaits(x, y, 240)
		}
		box.X = x + px.Sin(i*3)*min(9, box.Z/4)>>14
		ball.X, ball.Z = box.X, box.Z+8
		s.Wait(3)
	}
	w.dismiss(box)
	w.soundAt("land", x, y)
	t := w.lay("z_parcel", "parcel", x, y)
	defer w.land.Remove(t)
	w.show(func(s *S) {
		defer w.dismiss(ball)
		for i := range 300 {
			ball.Z++
			ball.X = x + i*i/900 + px.Sin(i*4)*3>>14
			s.Wait(1)
		}
	})
	s.lies(t, 60*240)
}

func openParcel(s *S, t *Thing) {
	w := s.W
	if t.Hidden {
		return
	}
	t.Hidden = true
	w.g.Sound("rustle")
	l := []string{"candy", "wool", "topaz", "amethyst", "honey", "record", "chocolate", "firework", "lantern", "battery", "led", "book", "shell_moon", "coral", "clover", "geode", "cocoa", "seed:tulip", "seed:sunflower", "u:cactus"}
	w.give(One(w.rnd, l), 1, 2)
	w.give(One(w.rnd, []string{"cookies", "candy", "orange", "chestnut", "paint", "cloth"}), w.rnd.In(1, 3), 1)
	w.fly(s.A, "confetti")
	s.A.Dir = Front
	s.Do("happy")
	if w.stat("parcel") == 1 {
		s.Say("hero", T("A parcel for \"whoever finds it\". That is my second name.", "包裹上写着“谁捡到归谁”。那是我的小名。"))
		s.Hush()
	}
}

// ---- a paper plane with a note

var planeNotes = []Tx{
	T("\"If you can read this, the wind works.\"", "“你要是能读到这个，说明风是好的。”"),
	T("\"Shopping list: milk, bread, courage.\"", "“购物清单：牛奶，面包，勇气。”"),
	T("\"I threw this from the lighthouse. Please throw it back.\"", "“我从灯塔上扔的，麻烦扔回来。”"),
	T("\"To whom it may concern: it does not. Have a nice day.\"", "“致相关人士：没什么相关的。祝你今天愉快。”"),
	T("\"This plane was a tax form.\"", "“这架飞机原来是张报税表。”"),
	T("\"Turn over.\" On the back: \"Turn over.\"", "“请看背面。”背面：“请看背面。”"),
	T("\"I like you. Not you. The one who folds this open.\"", "“我喜欢你。不是你，是打开这张纸的那个。”"),
	T("\"Test. Test. The river is on.\"", "“试音，试音。河开着呢。”"),
	T("\"Lost: one afternoon. Reward: another one.\"", "“寻物启事：丢了一个下午。酬谢：另一个下午。”"),
	T("\"Do not look up.\" … Now I have to.", "“别抬头。”……这下我非抬不可了。"),
	T("\"To do: nothing. (Done.)\"", "“待办：什么都不做。（已完成）”"),
	T("\"Somewhere it is your birthday.\"", "“在某个地方，今天是你的生日。”"),
}

func planeLands(s *S) {
	w := s.W
	x, y, ok := w.clearing(30, 80, 14)
	if !ok {
		return
	}
	q := w.bring("z_plane", w.land, x-190, y, 76)
	defer w.dismiss(q)
	w.soundAt("swish", x, y)
	const n = 230
	w.awaits(x, y, n)
	for i := range n { // two swings, and down
		k := n - i
		q.X = x - 190*k/n
		q.Z = 76*k/n + px.Sin(i*5)*12*k/n>>14
		q.Y = y + px.Sin(i*3)*9*k/n>>14
		s.Wait(1)
	}
	w.dismiss(q)
	t := w.lay("z_plane", "plane", x, y)
	defer w.land.Remove(t)
	s.lies(t, 60*200)
}

func unfoldPlane(s *S, t *Thing) {
	w := s.W
	if t.Hidden {
		return
	}
	t.Hidden = true
	w.stat("plane")
	w.g.Sound("paper")
	s.A.Dir = Front
	s.A.set = "readletter"
	s.Wait(40)
	s.Say("", w.said("plane", planeNotes))
	s.Hush()
	s.A.set = ""
	w.feel(0, 0, 30)
	if w.rnd.P(35) {
		w.give("bottle", 1, 1)
	}
	s.Do("throw") // and on it flies
	x, y := s.A.Px()
	w.show(func(s *S) {
		q := w.bring("z_plane", w.here, x, y, 20)
		defer w.dismiss(q)
		for i := range 200 {
			q.X = x + i*3/2
			q.Z = 20 + i/3 + px.Sin(i*6)*5>>14
			s.Wait(1)
		}
	})
}

// ---- another crab on a walk

var crabSays = []Tx{
	T("Oh! You are orange, too. In a way.", "咦！你也是橘色的，某种意义上。"), T("Nice legs. Four?", "腿不错，四条？"), T("Do you know the way sideways?", "请问横着走怎么走？"),
	T("I live in another window.", "我住在另一个窗口里。"), T("They dress me, too. It is all right.", "我家那位也给我换衣服，还行。"), T("Mine is asleep. I am on a walk.", "我家那位睡着了，我出来走走。"),
	T("You have a lake! We have a taskbar.", "你们有湖！我们那儿只有任务栏。"), T("Tell yours to drink some water.", "叫你家那位喝点水。"),
}

func crabPasses(s *S) {
	w, r := s.W, s.W.rnd
	hx, hy := w.hero.Px()
	side := r.N(2)*2 - 1
	from := func(d int) (int, int, bool) {
		for i := range 30 {
			x, y := clamp(hx+d*(170+i*2), 16, w.land.W-16), hy+r.In(-60, 60)
			if x, y = w.land.Near(x, y, 14); abs(x-hx) > 150 && w.land.joined(x, y, hx, hy) {
				return x, y, true
			}
		}
		return 0, 0, false
	}
	x, y, ok := from(side)
	if !ok {
		return
	}
	var o Outfit
	for range 20 {
		if l := One(r, Looks); l.Skin == "" && (l.Kind == "day" || l.Kind == "job" || l.Kind == "old" || l.Kind == "beast") {
			o = l.Outfit
			break
		}
	}
	o.Skin = One(r, []string{"red", "blue", "green", "pink", "purple", "mint", "sea", "grey", "white", "black", "tiger", "calico", "dalmatian"})
	q := w.invite(o, w.land, x, y)
	defer w.part(q)
	near := func() bool {
		ax, ay := q.Px()
		bx, by := w.hero.Px()
		return w.hero.Place == w.land && dist(ax-bx, ay-by) < 34
	}
	met := false
	w.run(&q.Actor, true, func(s *S) {
		for i := 0; i < 5 && !near(); i++ {
			bx, by := w.hero.Px()
			if w.hero.Place != w.land {
				break
			}
			tx, ty := w.land.Near(bx+side*26, by+4, 14)
			s.Walk(tx, ty)
		}
		if near() {
			met = true
			s.FaceTo(w.hero.Px())
			q.sign, q.signT = "bang", 40
			s.Wait(34)
			s.Do("wave")
			t := w.said("crab", crabSays).String()
			q.bubble, q.bubbleT = t, 90+len([]rune(t))*pick(3, 8)
			s.Wait(q.bubbleT)
			s.Do(One(r, []string{"bow", "nod", "peace", "happy", "salute"}))
		}
		tx, ty, ok := from(-side)
		if ok {
			s.Walk(tx, ty)
		}
	})
	if s.until(60*40, func() bool { return met || !q.busy() }); met {
		s.Wait(30)
		if h := w.hero; h.script == nil || h.soft && !w.steered() {
			w.run(&h.Actor, true, func(s *S) {
				s.FaceTo(q.Px())
				s.A.sign, s.A.signT = "heart", 60
				s.Do("wave")
				s.Wait(150)
			})
		}
		s.until(700, func() bool { return !near() })
		w.give(One(r, []string{"shell_fan", "shell_spiral", "conch", "candy", "seaweed", "coral"}), 1, 2)
		w.feel(0, 0, 60)
		w.stat("crabs")
	}
	s.until(60*40, func() bool { return !q.busy() })
}

// ---- a duck and what follows her

func ducksCross(s *S) {
	w := s.W
	hx, hy := w.hero.Px()
	side := w.rnd.N(2)*2 - 1
	ax, ay := w.land.Near(hx-side*150, hy+w.rnd.In(10, 34), 10)
	bx, by := w.land.Near(hx+side*150, hy+w.rnd.In(10, 34), 10)
	way := w.land.Way(ax, ay, bx, by)
	if way == nil || len(way) == 0 {
		return
	}
	lead := &Actor{ID: "duck", Speed: 120, Wide: 8}
	lead.put(w.land, ax, ay)
	lead.way = way
	const n, gap = 6, 26
	var row []*prop
	var trail [][3]int
	for i := range n {
		name := "i_chick"
		if i == 0 {
			name = "i_duck_white"
		}
		row = append(row, w.bring(name, w.land, ax, ay, 0))
	}
	defer w.dismiss(row...)
	looked := false
	for t, done := 0, 0; t < 60*60 && done < n*gap; t++ {
		if lead.follow(lead.Speed) {
			done++
		}
		x, y := lead.Px()
		trail = append(trail, [3]int{x, y, b2i(lead.Dir == Left)})
		for i, q := range row {
			at := max(0, len(trail)-1-i*gap)
			if done > 0 {
				at = min(len(trail)-1, max(0, len(trail)-1-i*gap))
			}
			p := trail[at]
			q.X, q.Y, q.Flip = p[0], p[1]+i&1, p[2] == 1
			q.Z = (t/6 + i) & 1
		}
		if x, _ := lead.Px(); !looked && abs(x-hx) < 50 {
			looked = true
			w.soundAt("duck", x, y)
			w.glances("melt", "heart")
		}
		if t%200 == 90 {
			w.soundAt("chick", x, y)
		}
		s.Wait(1)
	}
}

// ---- a cloud that looks like something

func shadowPasses(s *S) {
	w := s.W
	shapes := []struct {
		pic  string
		n    int
		what Tx
	}{
		{"z_whale", 3, T("That shadow looks like a whale. A cloud with ambitions.", "那片云影像鲸鱼，是朵有理想的云。")},
		{"x_heart", 9, T("A heart is going over the meadow. Somebody up there means it.", "草地上走过一颗心。上面有谁是认真的。")},
		{"i_duck", 7, T("A duck as large as a house. It is only weather.", "一只房子那么大的鸭子。只是天气而已。")},
		{"z_ufo", 4, T("Only a cloud. Probably. It has windows.", "只是朵云。应该是吧，它有窗户。")},
		{"i_fish_gold", 6, T("The sky has a fish. I have no rod that long.", "天上有条鱼，我没有那么长的竿。")},
	}
	c := shapes[w.rnd.N(len(shapes))]
	if !px.Has(c.pic) {
		c = shapes[0]
	}
	p := px.Get(c.pic).F[0]
	hx, hy := w.hero.Px()
	wd, ht := p.W*c.n, p.H*c.n*3/4
	x, y := hx-170-wd, hy-ht/2
	q := w.bring(c.pic, w.land, x, y, 0)
	defer w.dismiss(q)
	q.Alpha, q.Far = 256, true
	q.Then = func(v *View) { // a shadow only
		for j := range p.H {
			for i := 0; i < p.W; i++ {
				k := i
				for k < p.W && p.P[j*p.Stride+k] != 0 {
					k++
				}
				if k > i {
					v.S.Dim(v.SX(q.X+i*c.n), v.SY(q.Y+j*c.n*3/4), (k-i)*c.n, max(1, c.n*3/4+1), 92)
					i = k
				}
			}
		}
	}
	for i := range (340 + wd*2) * 2 {
		q.X = x + i/2
		if q.X+wd/2 == hx-20 && i&1 == 0 {
			w.glances("lookup", "query")
			w.thinks(c.what)
			w.feel(0, 0, 25)
		}
		s.Wait(1)
	}
}

// ---- a mole that has lost its way

func moleAsks(s *S) {
	w := s.W
	x, y, ok := w.clearing(26, 50, 16)
	if !ok {
		return
	}
	dirt := func(n int) {
		for range n {
			w.spit(fDot, x+w.rnd.In(-6, 6), y, 1, w.rnd.In(-90, 90), w.rnd.In(-20, 30), w.rnd.In(90, 230), 14, 50, px.Earth[w.rnd.In(2, 4)], 0)
		}
	}
	for range 5 {
		dirt(4)
		w.soundAt("dig", x, y)
		s.Wait(16)
	}
	q := w.bring("a_mole", w.land, x, y, 0)
	defer w.dismiss(q)
	for q.Low = 8; q.Low > 0; q.Low-- {
		dirt(2)
		s.Wait(4)
	}
	w.glances("lookdown", "query")
	for i := range 3 {
		s.Wait(24)
		q.Flip = i&1 == 0
	}
	l := []Tx{T("Is this the plaza?", "请问这是广场吗？"), T("Left at the big root, he said.", "他说看见大树根左转。"), T("Bright up here. Is it always like this?", "上面好亮，一直都这样吗？"), T("Third floor, please.", "麻烦按三楼。")}
	t := w.said("mole", l).String()
	n := 100 + len([]rune(t))*pick(3, 8)
	a := &Actor{ID: "mole", Place: w.land, X: x << 8, Y: y << 8}
	a.bubble, a.bubbleT = t, n
	w.voices = append(w.voices, a)
	s.Wait(n)
	if hx, hy := w.hero.Px(); dist(hx-x, hy-y) < 90 {
		w.thinks(w.said("mole2", []Tx{T("Two hundred metres back. Down there it is further.", "往回两百米，走下面更远。"), T("You have gone too far. By a whole garden.", "走过头了，过了整整一个菜园。"), T("No. But stay, it is nice here.", "不是，不过这儿也不错。")}))
	}
	s.Wait(150)
	for q.Low = 0; q.Low < 9; q.Low++ {
		dirt(2)
		s.Wait(3)
	}
	w.Drops = append(w.Drops, Drop{ID: One(w.rnd, []string{"amethyst", "quartz", "potato", "copper", "geode", "clay", "fossil"}), Place: "land", X: x, Y: y + 2})
}

// ---- a flying saucer: they only want to have a look at him

func saucer(s *S) {
	w := s.W
	h := w.hero
	hx, hy := h.Px()
	q := w.bring("y_saucer", w.land, hx-190, hy, 74)
	defer w.dismiss(q)
	q.Lit = 230
	beam := 0
	q.Then = func(v *View) {
		v.Light(Glow{X: q.X, Y: q.Y, R: 50 + beam/4, Col: px.RGB(140, 240, 220), A: 60 + beam, H: 30}, false, nil)
		if beam > 0 {
			x, y0, y1, a := v.SX(q.X), v.SY(q.Y-q.Z), v.SY(q.Y), beam
			v.later = append(v.later, func() { v.S.Shaft(x-5, y0-2, 10, a, x-17, y1+8, 34, a*3/4, px.RGB(150, 250, 226), v.T, 9999) })
		}
	}
	w.soundAt("ufo", hx, hy)
	for i := range 260 { // it comes nearer and follows him
		x, y := h.Px()
		q.X += clamp((x-q.X)/14+sgn(x-q.X), -3, 3)
		q.Y += clamp((y-q.Y)/14+sgn(y-q.Y), -2, 2)
		q.Z = 66 + px.Sin(i*4)*4>>14
		if i == 90 {
			w.glances("lookup", "query")
		}
		if h.Place != w.land {
			break
		}
		s.Wait(1)
	}
	x, y := h.Px()
	if h.Place != w.land || dist(q.X-x, q.Y-y) > 14 || h.script != nil && !h.soft || w.talk != nil { // he got away
		for i := range 160 {
			q.X += i / 12
			q.Z += i / 20
			s.Wait(1)
		}
		return
	}
	done := false
	q.X, q.Y = x, y
	w.run(&h.Actor, false, func(s *S) {
		defer func() { done, h.Z = true, 0 }()
		h.Dir = Front
		s.Do("shock")
		h.set = "float"
		for i := range 52 {
			h.Z = i * 34 / 52
			s.Wait(2)
		}
		for i := range 3 {
			w.g.Sound("tick")
			h.set = []string{"confused", "spin", "stare"}[i]
			s.Wait(60)
		}
		w.g.flash = 130
		w.g.Sound("levelup")
		if !w.Looks["alien"] {
			w.give("look:alien", 1, 1)
			w.note(T("They have scanned me. I passed.", "它们把我扫描了一遍，我合格了。"), "")
		} else {
			w.give(One(w.rnd, []string{"starstone", "led", "chip", "prism"}), 1, 2)
		}
		h.set = "float"
		for i := range 40 {
			h.Z = 34 - i*34/40
			s.Wait(2)
		}
		h.Z = 0
		h.set = ""
		s.Do("dizzy")
		w.thinks(w.said("ufo", []Tx{T("They have scanned me. I passed.", "它们把我扫描了一遍，我合格了。"), T("Their waiting room has magazines from next week.", "他们候诊室里的杂志是下周的。"), T("I asked for a window seat.", "我要了个靠窗的位子。")}))
	})
	for !done {
		beam = min(150, beam+3)
		s.Wait(1)
	}
	for beam > 0 {
		beam -= 6
		s.Wait(1)
	}
	beam = 0
	for i := range 150 {
		q.X += i / 9
		q.Z += i / 14
		s.Wait(1)
	}
}

// ---- a vending machine that is not there by day

func vendingAppears(s *S) {
	w := s.W
	x, y, ok := w.clearing(70, 130, 34)
	if !ok {
		return
	}
	t := w.lay("y_vending", "vending", x, y)
	t.block = nil
	w.land.footprint(t, 1)
	defer w.land.Remove(t)
	w.soundAt("hum", x, y)
	for i := 0; ; i++ {
		hx, hy := w.hero.Px()
		m := w.Clock.Min()
		if (m > 300 && m < 1290) && dist(hx-x, hy-y) > 210 || m > 420 && m < 1290 {
			return
		}
		w.lure(t, i)
		s.Wait(1)
	}
}

var vendingSays = []Tx{
	T("The label says: \"Tastes like Tuesday.\" It does.", "标签写着：“星期二口味”。还真是。"), T("Warm on one side, cold on the other. Excellent machine.", "一边热一边冰，好机器。"),
	T("The can says thank you. I say you are welcome.", "罐子说谢谢，我说不客气。"), T("It gave me two. I looked round. Nobody. We share a secret now.", "它给了两罐。我看看四周，没人。我们有秘密了。"),
	T("Best before: yes.", "保质期：有。"), T("No machine was here yesterday. I drink faster.", "昨天这里还没有机器。我喝快一点。"),
}

func useVending(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Away
	if !w.pay(3) {
		s.Do("coininsert")
		s.A.Dir = Front
		s.Say("hero", T("Three coins. I have a button. The machine does not want a button.", "要三枚钱币。我有一颗扣子，机器不要扣子。"))
		s.Hush()
		return
	}
	s.Do("coininsert")
	w.g.Sound("coin")
	s.Wait(30)
	w.g.Sound("land")
	s.A.Dir = Front
	id := One(w.rnd, []string{"cocoa", "milktea", "coffee", "juice_orange", "juice_blue"})
	w.give(id, 1+b2i(w.rnd.P(15)), 2)
	w.stat("vending")
	w.eat(s, id)
	w.thinks(w.said("vending", vendingSays))
}

// ---- a whale, where no whale should be

func whaleRises(s *S) {
	w := s.W
	p := w.here
	hx, hy := w.hero.Px()
	x, y, far := 0, 0, false
	if p.Spot != nil {
		x, y, far = clamp(hx+w.rnd.In(-40, 40), 60, p.W-60), p.Spot.Line-9, true
	} else {
		ok := false
		for range 200 {
			i, j := (hx+w.rnd.In(-120, 120))/T8, (hy+w.rnd.In(-64, 60))/T8
			wet := true
			for a := -4; a <= 4 && wet; a++ {
				for b := -2; b <= 2; b++ {
					if k := p.G.At(i+a, j+b); k != water && k != deep {
						wet = false
					}
				}
			}
			if wet {
				x, y, ok = i*T8+4, j*T8+4, true
				break
			}
		}
		if !ok {
			return
		}
	}
	w.g.Sound("whale")
	w.glances("listen", "note")
	for range 14 {
		w.spit(fWave, x+w.rnd.In(-20, 20), y, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
		s.Wait(12)
	}
	q := w.bring("z_whale", p, x, y, 0)
	defer w.dismiss(q)
	q.Far = far
	for q.Low = 16; q.Low > 4; q.Low-- {
		w.spit(fDrop, x+w.rnd.In(-20, 20), y, 1, w.rnd.In(-60, 60), 0, w.rnd.In(60, 150), 12, 60, px.Water[5], 0)
		s.Wait(5)
	}
	w.glances("cheer", "bang")
	w.g.Sound("splash")
	for i := range 260 {
		q.Low = 4 + px.Sin(i*3)>>14
		if i > 20 && i < 170 && i%2 == 0 {
			w.spit(fDrop, x+13, y, 12, w.rnd.In(-52, 52), 0, w.rnd.In(240, 330), 12, 90, px.Water[5], px.Grey[7])
		}
		s.Wait(1)
	}
	if w.stat("whale") == 1 {
		w.note(T("A whale. In the lake. Nobody will believe me.", "一头鲸鱼，在湖里。没人会信的。"), "")
		w.give("sapphire", 1, 3)
	} else {
		w.give(One(w.rnd, []string{"pearl", "coral", "shell_moon", "seaweed"}), 1, 2)
	}
	w.thinks(w.said("whale", []Tx{T("A whale. Nobody will believe me.", "一头鲸鱼，没人会信的。"), T("It hummed. I hummed. We have the same key.", "它哼了一声，我也哼了一声，我们一个调。"), T("It is as big as a building with nobody in it.", "它有一栋楼那么大，里面还没住人。")}))
	w.feel(0, 0, 90)
	for q.Low < 17 {
		q.Low++
		s.Wait(6)
	}
}

// ---- the end of the rainbow

func bowEnds(s *S) {
	w := s.W
	x, y, ok := w.clearing(60, 120, 16)
	if !ok {
		return
	}
	q := w.bring("z_mark", w.land, x, y, 0)
	defer w.dismiss(q)
	q.Alpha, q.Far = 256, true
	a := 0
	q.Then = func(v *View) {
		x0, y0 := v.SX(q.X), v.SY(q.Y)
		v.lamps = append(v.lamps, px.Lamp{X: x0, Y: y0, H: 8, R: 46, Col: px.RGB(255, 236, 210), A: a / 2, Sky: true}) // the grass shines where it stands
		v.later = append(v.later, func() { v.S.Bow(x0+236, y0+26, 236, 38, y0-170, y0+3, a, v.T) })
	}
	t := w.lay("z_mark", "bow", x, y)
	t.Lift = 0
	defer w.land.Remove(t)
	for i := 0; i < 60*100 && !t.Hidden; i++ {
		w.lure(t, i)
		if a = min(150, i); w.nowAir().Bow < 30 {
			break
		}
		if i%9 == 0 {
			w.spit(fMagic, x+w.rnd.In(-12, 12), y, w.rnd.In(0, 20), 0, 0, w.rnd.In(10, 50), 0, 60, One(w.rnd, []uint8{px.Glow[0], px.Glow[2], px.Glow[5], px.Glow[7]}), 0)
		}
		s.Wait(1)
	}
	for ; a > 0; a -= 3 {
		s.Wait(1)
	}
}

func digBow(s *S, t *Thing) {
	w := s.W
	if t.Hidden {
		return
	}
	t.Hidden = true
	s.Do("harvest")
	n := 77
	if w.stat("bow") > 1 {
		n = 27
	}
	w.earn(n)
	w.give("rainbow", 1, 3)
	s.A.Dir = Front
	s.Do("cheer")
	w.thinks(T("So there is something here. I had filed this under stories.", "原来真的有东西，我一直把它归在故事类。"))
}

// ---- the fuse

func fuseBlows(s *S) {
	w := s.W
	w.bolt = 0
	w.g.Sound("thunder")
	s.Wait(14)
	w.dark = true
	w.g.Sound("tick")
	w.glances("shock", "bang")
	s.Wait(80)
	w.thinks(T("The fuse! Somebody has turned the world off.", "跳闸了！有人把世界关掉了。"))
	if w.steered() {
		w.g.Toast("", pick("Any lamp in the house brings the light back.", "去按一下家里随便哪盏灯，就能来电。"))
	} else if l := w.here.having("lamp"); len(l) > 0 {
		w.run(&w.hero.Actor, true, func(s *S) {
			s.Wait(120)
			s.use(l[0])
		})
	}
	s.until(60*150, func() bool { return !w.dark })
	w.dark = false
}

// ---- voices out of the radio

var radioLines = []Tx{
	T("The radio: \"… four, two, zero, seven …\"", "收音机：“……四，二，零，七……”"), T("The radio: \"Rain over the beach. Umbrellas for the snails.\"", "收音机：“海滩有雨，请给蜗牛带伞。”"),
	T("The radio: \"Is anybody out there? We are inside.\"", "收音机：“外面有人吗？我们在里面。”"), T("The radio plays a song about a clock that never sleeps.", "收音机在放一首歌，唱的是从不睡觉的时钟。"),
	T("The radio: \"And now, five minutes of silence, by request.\"", "收音机：“应听众点播，下面请欣赏五分钟的安静。”"), T("The radio: \"Lost and found: an umbrella, a Wednesday.\"", "收音机：“失物招领：雨伞一把，星期三一个。”"),
	T("The radio: \"Tonight's stars: all of them.\"", "收音机：“今晚出场的星星：全部。”"), T("The radio: \"This is the last bus speaking. Good night.\"", "收音机：“我是末班车。晚安。”"),
}

func radioSpeaks(s *S) {
	w := s.W
	l := w.here.having("music")
	if len(l) == 0 {
		return
	}
	t := l[0]
	w.soundAt("radio", t.X, t.Y)
	a := &Actor{ID: "radio", Place: w.here, X: t.X << 8, Y: t.Y << 8, Z: t.Lift}
	x := w.said("radio", radioLines).String()
	a.bubble, a.bubbleT = x, 130+len([]rune(x))*pick(3, 8)
	w.voices = append(w.voices, a)
	for i := range a.bubbleT / 30 {
		if i&1 == 0 {
			w.spit(fNote, t.X+w.rnd.In(-4, 4), t.Y, t.Lift+16, w.rnd.In(-30, 30), 0, 50, 0, 60, px.Glow[2+i%5], 0)
		}
		s.Wait(30)
	}
}

// ---- bubbles on the wind

func bubblesDrift(s *S) {
	w := s.W
	hx, hy := w.hero.Px()
	w.glances("lookup", "sparks")
	for i := range 420 {
		if i%5 == 0 {
			w.spit(fRing, hx-150, hy+w.rnd.In(-70, 60), w.rnd.In(10, 50), w.rnd.In(120, 260), w.rnd.In(-20, 20), w.rnd.In(-6, 26), 0, w.rnd.In(200, 420), One(w.rnd, []uint8{px.Water[5], px.Pink[4], px.Mint[3], px.Purple[6]}), 0)
		}
		s.Wait(1)
	}
	w.thinks(w.said("drift", []Tx{T("Bubbles. Somebody is having a very good bath.", "好多泡泡，有人澡洗得很开心。"), T("I counted them. They did not hold still for it.", "我数了数，它们不肯站好。")}))
	w.feel(0, 0, 30)
}

// ---- somebody at the door

func someoneKnocks(s *S) {
	w := s.W
	var l []*Folk
	for _, f := range w.folk {
		if q := w.Friends[f.def.ID]; q != nil && q.Met && q.P >= 15 && !f.rest && !f.Unseen && f.def.ID != "oracle" && w.Daily["guest:"+f.def.ID] == 0 {
			l = append(l, f)
		}
	}
	if len(l) == 0 {
		return
	}
	f := One(w.rnd, l)
	for range 3 {
		w.g.Sound("knock")
		s.Wait(14)
	}
	w.glances("listen", "query")
	s.Wait(70)
	w.Daily["guest:"+f.def.ID] = w.Clock.Min() + 1
	w.g.Toast("", pick(f.def.Name.En+" is at the door.", f.def.Name.Zh+"来坐坐。"))
	w.g.Sound("door")
}
