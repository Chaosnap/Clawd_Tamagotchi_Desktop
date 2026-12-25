package game

import (
	"slices"
	"strings"
)

// He lives by himself. As long as nobody steers he thinks of something to do: what he needs, what suits the hour, the weather and the
// season, what is near, and what he has not done for a while. Then he goes there on foot like anybody else and does it. Any key takes
// over. Who does not like it switches it off, for each world; then he stays where he is and waits.

// mind is what he has in his head meanwhile. It is not saved.
type mind struct {
	last map[string]int // the tick at which he did something for the last time
	next int            // the tick at which the next idea may come
	plan string         // what he is about
	n    int            // how many ideas he had
}

// moment is what he sees when he looks up.
type moment struct {
	h                                               int
	s                                               Season
	night, eve, wet, snowy, cold, hot, windy, clear bool
	in                                              bool // under a roof
}

func (w *World) moment() *moment {
	a, m := w.nowAir(), w.Clock.Min()
	return &moment{h: m / 60, s: w.season(), night: m >= 1320 || m < 300, eve: m >= 1080 && m < 1320, wet: a.Rain > 30, snowy: a.Snow > 20 || w.season() == 3 && a.White > 110,
		cold: a.Temp < 5, hot: a.Temp > 28, windy: a.Wind > 80, clear: a.Cloud < 110 && a.Rain < 10 && a.Snow < 10 && a.Fog < 60, in: w.here.Inside()}
}

// idea is something that comes into his mind.
type idea struct {
	Key  string
	At   string // the part of the valley; what is near comes to mind more often
	Wait int    // seconds before it comes again
	Odds func(w *World, m *moment) int
	Do   func(s *S)
	Says []Tx // what he thinks on the way, now and then
}

var ideas []*idea

// ---- getting about

// gate names the spot of the land from which a sight is seen.
var gate = map[string]string{"lake": "pier", "seaside": "seapier", "peak": "lookout", "glade": "glade", "spring": "spring", "campfire": "camp", "fair": "stage"}

// quarters says which part of the valley a spot or a place belongs to.
var quarters = map[string]string{
	"home": "home", "garden": "home", "farm": "farm", "pasture": "farm", "greenhouse": "farm", "barn": "farm", "coop": "farm", "seedhouse": "farm",
	"plaza": "plaza", "stall": "plaza", "stage": "plaza", "fair": "plaza", "shop": "plaza", "post": "plaza", "tailor": "plaza", "teahouse": "plaza", "workshop": "plaza", "library": "plaza", "moss": "plaza",
	"pier": "lake", "lotus": "lake", "lake": "lake", "otto": "lake", "beach": "beach", "seapier": "beach", "seaside": "beach", "lighthouse": "beach",
	"glade": "forest", "owl": "forest", "camp": "forest", "graves": "forest", "campfire": "forest", "herbs": "forest", "lookout": "mountain", "peak": "mountain", "spring": "mountain",
	"windmill": "east", "station": "east", "orchard": "east", "arcade": "east",
}

// quarter tells in which part of the valley he is.
func (w *World) quarter() string {
	if w.here != w.land {
		return quarters[w.here.ID]
	}
	hx, hy := w.hero.Px()
	best, at := 1<<30, ""
	for n, q := range w.land.Spots {
		if d := dist(q[0]-hx, q[1]-hy); quarters[n] != "" && (d < best || d == best && n < at) {
			best, at = d, n
		}
	}
	return quarters[at]
}

// settle waits until the picture stands still.
func (s *S) settle() {
	for s.W.g.wipe != nil || s.W.g.tilt != nil {
		s.Wait(1)
	}
}

// travel goes to another place, on foot and through all doors.
func (s *S) travel(place string) bool {
	w := s.W
	p := w.places[place]
	if p == nil {
		return false
	}
	if w.here == p {
		return true
	}
	if w.here != w.land {
		if s.Depart(); w.here != w.land && w.g.wipe == nil && w.g.tilt == nil {
			s.Out()
		}
		if s.settle(); w.here != w.land {
			return false
		}
	}
	if p == w.land {
		return true
	}
	q, ok := w.land.Spots["door:"+place]
	if !ok {
		if q, ok = w.land.Spots[gate[place]]; !ok {
			return false
		}
	}
	if !s.Walk(q[0], q[1]) && !s.Walk(w.land.Near(q[0], q[1], 14)) {
		return false
	}
	if p.Spot != nil {
		w.visit(place)
		s.Wait(2)
	} else {
		s.Enter(place)
	}
	s.settle()
	return w.here == p
}

// stroll goes to somewhere round a spot of the land.
func (s *S) stroll(spot string, r int) bool {
	w := s.W
	if !s.travel("land") {
		return false
	}
	q, ok := w.land.Spots[spot]
	if !ok {
		return false
	}
	for range 8 {
		x, y := q[0]+w.rnd.In(-r, r), q[1]+w.rnd.In(-r/2, r/2)
		if hx, hy := s.A.Px(); w.land.Free(x, y, 14) && w.land.joined(hx, hy, x, y) && s.Walk(x, y) {
			return true
		}
	}
	return s.Walk(w.land.Near(q[0], q[1], 14))
}

// having lists the things of a place that serve a purpose.
func (p *Place) having(use string) (l []*Thing) {
	for _, t := range p.Things {
		if t.Use == use && !t.Hidden {
			l = append(l, t)
		}
	}
	return
}

// with goes to something that serves a purpose and uses it; near: only what stands close to that spot.
func (s *S) with(place, use, near string) bool {
	w := s.W
	if !s.travel(place) {
		return false
	}
	l := w.here.having(use)
	if q, ok := w.here.Spots[near]; ok {
		l = slices.DeleteFunc(l, func(t *Thing) bool { return dist(t.X-q[0], t.Y-q[1]) > 210 })
	}
	if len(l) == 0 {
		return false
	}
	return s.use(One(w.rnd, l))
}

func (s *S) use(t *Thing) bool {
	q := target{thing: t}
	if !s.WalkTo(&q) {
		return false
	}
	s.W.actNow(s, &q)
	s.settle()
	return true
}

// plays shows some actions one after the other.
func (s *S) plays(names ...string) {
	for _, n := range names {
		if c := Clips[n]; c != nil && c.Loop {
			s.Loop(n, max(c.Len, 150))
		} else if c != nil {
			s.Do(n)
		}
		s.Wait(s.W.rnd.In(8, 30))
	}
}

// some gives n different ones of a list.
func some(r *Rand, n int, l ...string) []string {
	k := slices.Clone(l)
	for i := range min(n, len(k)) {
		j := i + r.N(len(k)-i)
		k[i], k[j] = k[j], k[i]
	}
	return k[:min(n, len(k))]
}

// gatherUp picks up what lies about.
func (s *S) gatherUp(r, n int) (got int) {
	w := s.W
	for range n {
		hx, hy := w.hero.Px()
		at, d := -1, r
		for i, q := range w.Drops {
			if k := dist(q.X-hx, q.Y-hy); q.Place == w.here.ID && k < d {
				at, d = i, k
			}
		}
		if at < 0 {
			return
		}
		q, was := w.Drops[at], len(w.Drops)
		if !s.Walk(w.here.Near(q.X, q.Y, 14)) {
			return
		}
		if w.pickUp(s, q.X, q.Y); len(w.Drops) >= was {
			return
		}
		got++
		s.Wait(w.rnd.In(10, 40))
	}
	return
}

// chores are the beds that want something from him; he does not decide what is sown.
func (w *World) chores(in string) (l []*Plot) {
	for _, p := range w.Plots {
		if p.In == in && (p.Weed || p.ripe() || p.Crop != "" && !p.Dead && p.Wet < 300) {
			l = append(l, p)
		}
	}
	return
}

// company are the neighbours whom he could go and see.
func (w *World) company() (l []*Folk) {
	for _, f := range w.folk {
		if q := w.Friends[f.def.ID]; q == nil || !q.Met || f.rest || f.Unseen || f.Place == nil || f.def.ID == "oracle" {
			continue
		}
		if f.Place == w.land || f.Place.House != nil && f.Place.ID != "home" || f.Place == w.here {
			l = append(l, f)
		}
	}
	return
}

// ---- deciding

// autopilot is asked whenever he has nothing to do and nobody steers.
func (w *World) autopilot() {
	h, m := w.hero, &w.mind
	if w.T < m.next || w.g.wipe != nil || w.g.tilt != nil || w.talk != nil || h.lifted || h.script != nil {
		return
	}
	if q := w.think(); q != nil {
		w.follow(q)
	}
	m.next = w.T + w.rnd.In(50, 200)
}

// follow makes an idea come true.
func (w *World) follow(q *idea) {
	m := &w.mind
	if m.last == nil {
		m.last = map[string]int{}
	}
	m.last[q.Key], m.plan = w.T, q.Key
	m.n++
	if len(q.Says) > 0 && w.rnd.P(55) {
		w.thinks(w.said("auto:"+q.Key, q.Says))
	}
	w.run(&w.hero.Actor, true, func(s *S) {
		defer func() { m.plan, m.next = "", w.T+w.rnd.In(40, 160) }()
		q.Do(s)
		s.settle()
	})
}

// think picks an idea.
func (w *World) think() *idea {
	m, here := w.moment(), w.quarter()
	odds, sum := make([]int, len(ideas)), 0
	for i, q := range ideas {
		if t, ok := w.mind.last[q.Key]; ok && w.T-t < q.Wait*60 {
			continue
		}
		n := max(0, q.Odds(w, m))
		if q.At == here {
			n *= 3
		}
		odds[i] = n
		sum += n
	}
	if sum == 0 {
		return nil
	}
	k := w.rnd.N(sum)
	for i, n := range odds {
		if k -= n; k < 0 {
			return ideas[i]
		}
	}
	return nil
}

func ideaOf(key string) *idea {
	for _, q := range ideas {
		if q.Key == key {
			return q
		}
	}
	return nil
}

// homely: what he likes to do with the things in his house, and how much. Whatever the player puts there gives him something to do.
var homely = map[string]int{"read": 12, "tv": 12, "piano": 10, "paint": 9, "music": 9, "mirror": 3, "toy": 8, "tank": 8, "tea": 8, "coffee": 6, "clock": 1, "hug": 5, "arcade": 8, "chess": 7, "darts": 6, "claw": 4,
	"drums": 7, "sit": 8, "seat": 8, "code": 13, "rack": 3, "wash": 4, "washer": 3, "cake": 3, "toilet": 2, "bath": 3}

func dry(m *moment) int { return b2i(!m.wet && !m.night) }

func setIdeas() {
	odds := func(n int) func(*World, *moment) int { return func(*World, *moment) int { return n } }
	ideas = []*idea{
		// ---- what he needs
		{"eat", "", 50, func(w *World, m *moment) int {
			switch {
			case w.Food < 260:
				return 6000
			case w.Food < 420:
				return 800
			case w.Food < 780 && (m.h == 7 || m.h == 8 || m.h == 12 || m.h == 18):
				return 220
			case w.Food < 560 && m.h >= 19: // not to bed without supper
				return 400
			}
			return 0
		}, func(s *S) {
			w := s.W
			if w.here == w.land && !w.wetNow() && w.rnd.P(50) { // a picnic
				s.A.Dir = Front
				if w.autoEat(s) {
					return
				}
			}
			if h := w.Clock.Min() / 60; (h == 12 || h == 18 || w.Food < 500) && len(w.mealFor()) > 0 && s.travel("home") {
				if l := w.here.having("cook"); len(l) > 0 && s.use(l[0]) {
					w.autoEat(s)
					return
				}
			}
			food := w.Food
			if s.with("home", "fridge", ""); w.Food <= food && !w.autoEat(s) && s.travel("teahouse") { // nothing left: the teahouse writes it down
				s.A.Dir = Front
				s.spend("eat", "eat", 240, 60, nil)
				w.feel(260, 0, 20)
				s.Say("hero", T("Kernel says it is on the house. I looked: there is nothing on the house.", "猫内核说算在屋顶上。我抬头看了，屋顶上什么都没有。"))
			}
		}, []Tx{T("Food first. Then the plan. The plan is dessert.", "先吃饭，再做计划。计划就是甜点。"), T("My stomach has opened a ticket.", "肚子提了个工单。"), T("I smell something. It may be hope.", "我闻到什么了，也许是希望。")}},
		{"snack", "home", 1500, func(w *World, m *moment) int { return 60 * b2i(m.night && w.Food < 850) }, func(s *S) {
			if s.travel("home") {
				s.Loop("tiptoe", 40)
				if s.with("home", "fridge", "") {
					s.Do("secret")
				}
			}
		}, []Tx{T("The fridge glows at night. It is calling.", "冰箱半夜会发光，它在叫我。")}},
		{"bed", "", 420, func(w *World, m *moment) int {
			switch {
			case w.Rest < 100:
				return 5000
			case m.night:
				return 420 + 1000 - w.Rest
			case w.Rest < 220:
				return 300
			}
			return 0
		}, func(s *S) {
			if !s.with("home", "bed", "") {
				s.Loop("sleep", 1800)
				s.W.feel(0, 200, 0)
			}
		}, []Tx{T("Shutting down. Saving first.", "准备关机，先存个档。"), T("The pillow has been waiting all day. Poor thing.", "枕头等了我一整天，怪可怜的。"), T("Good night. Whoever is there.", "晚安，不管谁在那边。")}},
		{"nap", "", 900, func(w *World, m *moment) int { return b2i(m.h >= 12 && m.h < 17 && w.Rest < 620) * 40 }, func(s *S) {
			w := s.W
			if w.here == w.land && !w.wetNow() && !w.moment().cold {
				s.Do("yawn")
				s.spend("nap", "nap", 1100, 55, func(i int) {
					w.feel(0, 5, 1)
					if i%4 == 1 {
						s.A.sign, s.A.signT = "zzz", 80
					}
				})
				s.Do("stretch")
				return
			}
			if !s.with("home", "sit", "") {
				s.Loop("nap", 600)
			}
		}, []Tx{T("Only closing my eyes. To see better inside.", "只是闭一下眼，好看清里面。"), T("Five minutes. I am not saying which five.", "就睡五分钟，没说是哪五分钟。")}},
		{"diary", "home", 3000, func(w *World, m *moment) int { return 60 * b2i(m.eve && m.h >= 20 && w.Daily["diary"] == 0) }, func(s *S) {
			w := s.W
			if s.with("home", "write", "") {
				return
			}
			s.A.Dir = Front
			s.spend("write", "write", 260, 65, nil)
			if w.day("diary") == 1 {
				w.note(w.dayNote(), "")
				w.gain(2)
			}
		}, []Tx{T("Write it down before it becomes yesterday.", "趁它还没变成昨天，赶紧写下来。")}},

		// ---- at home
		{"home", "home", 12, func(w *World, m *moment) int {
			return 34 + 60*b2i(m.wet) + 26*b2i(m.eve) + 24*b2i(m.cold) + 30*b2i(m.night)
		}, func(s *S) {
			w := s.W
			if !s.travel("home") {
				return
			}
			var l []*Thing
			n := 0
			for _, t := range w.here.Things {
				if at, ok := w.mind.last["use:"+t.Use]; homely[t.Use] > 0 && !t.Hidden && (!ok || w.T-at > 60*200) {
					l = append(l, t)
					n += homely[t.Use]
				}
			}
			if n == 0 {
				s.plays(some(w.rnd, 2, "lookup", "stretch", "think", "dance", "taptoe")...)
				return
			}
			k := w.rnd.N(n)
			for _, t := range l {
				if k -= homely[t.Use]; k < 0 {
					w.mind.last["use:"+t.Use] = w.T
					s.use(t)
					return
				}
			}
		}, []Tx{T("Home. The place where my socks would be.", "回家。要是我穿袜子，袜子就在那儿。"), T("The house has missed me. It creaked.", "房子想我了，它吱呀了一声。"), T("Something at home needs me. I will find out what.", "家里有东西需要我，回去看看是哪个。")}},
		{"tidy", "home", 2400, odds(9), func(s *S) {
			if s.travel("home") {
				s.plays("sweep", "mop", "sweep")
				s.W.fly(s.A, "stars")
				s.Do("proud")
				s.W.feel(0, -5, 12)
			}
		}, []Tx{T("I will move the dust. It likes a change of scene.", "我给灰尘换个地方，它们也想看看新风景。")}},
		{"window", "home", 900, func(w *World, m *moment) int { return 34 * b2i(m.wet || m.snowy) }, func(s *S) {
			w := s.W
			if !s.travel("home") {
				return
			}
			for _, t := range w.here.Things {
				if strings.HasPrefix(t.S.Name, "u_window") && s.WalkTo(&target{thing: t}) {
					break
				}
			}
			s.A.Dir = Away
			s.spend("", "backidle", 420, 60, func(i int) { w.feel(0, 1, 2) })
			s.A.Dir = Front
			s.Do("nod")
		}, []Tx{T("Rain from the inside. The premium version.", "从屋里看雨，这是高级版。"), T("The window is showing weather again.", "窗户又在放天气了。")}},

		// ---- garden and farm
		{"beds", "farm", 60, func(w *World, m *moment) int { return min(len(w.chores("land"))*16, 130) * b2i(!m.night && !m.wet) }, func(s *S) {
			w := s.W
			if !s.stroll("farm", 40) {
				return
			}
			for range 9 {
				hx, hy := w.hero.Px()
				var best *Plot
				d := 9999
				for _, p := range w.chores("land") {
					x, y := w.bedPx(w.here, p.X, p.Y)
					if k := dist(x-hx, y-hy); k < d {
						best, d = p, k
					}
				}
				if best == nil || !s.WalkTo(&target{plot: &[2]int{best.X, best.Y}}) {
					return
				}
				w.tend(s, best.X, best.Y)
				s.Wait(12)
			}
		}, []Tx{T("The carrots are looking at me. All of them.", "胡萝卜们都在看我，每一根。"), T("Watering: telling plants that somebody remembers.", "浇水就是告诉它们：有人记得你。"), T("Good morning, beds. Anything to report?", "各位菜地早上好，有什么要汇报的吗？")}},
		{"greenhouse", "farm", 600, func(w *World, m *moment) int { return min(len(w.chores("greenhouse"))*14, 60) }, func(s *S) {
			w := s.W
			if s.travel("greenhouse") {
				for _, p := range w.chores("greenhouse") {
					if s.WalkTo(&target{plot: &[2]int{p.X, p.Y}}) {
						w.tend(s, p.X, p.Y)
					}
				}
			}
		}, nil},
		{"animals", "farm", 90, func(w *World, m *moment) int {
			n := 0
			for _, p := range w.pets {
				n += b2i(p.An.Pat != w.Clock.Day() && p.Place != nil)
			}
			return min(n*14, 60) * b2i(!m.night)
		}, func(s *S) {
			w := s.W
			for range 3 {
				var best *Pet
				hx, hy := w.hero.Px()
				d := 1 << 30
				for _, p := range w.pets {
					x, y := p.Px()
					k := dist(x-hx, y-hy) + 3000*b2i(p.Place != w.here)
					if p.An.Pat != w.Clock.Day() && p.Place != nil && k < d {
						best, d = p, k
					}
				}
				if best == nil || !s.travel(best.Place.ID) || !s.WalkTo(&target{pet: best}) {
					return
				}
				w.care(s, best)
				s.Wait(20)
			}
		}, []Tx{T("Somebody has to tell the sheep that she is a good sheep.", "总得有人告诉绵羊，它是只好绵羊。"), T("One pat for everybody. No pushing.", "每只摸一下，不许挤。")}},
		{"swing", "home", 700, func(w *World, m *moment) int { return 26 * dry(m) }, func(s *S) { s.with("land", "swing", "garden") }, []Tx{T("Up. Down. A complete story.", "上去，下来，一个完整的故事。"), T("The swing is free. The best things are.", "秋千空着，好东西都空着。")}},
		{"easel", "home", 1200, func(w *World, m *moment) int { return 16 * dry(m) }, func(s *S) { s.with("land", "paint", "garden") }, []Tx{T("The light is good. I shall blame something else today.", "光线很好，今天画不好得怪别的了。")}},
		{"trough", "farm", 1800, func(w *World, m *moment) int {
			return 40 * b2i(w.count("hay") > 0 && len(w.Animals) > 1 && w.Flags["hay"] < 6)
		}, func(s *S) { s.with("land", "trough", "") }, nil},

		// ---- round the plaza
		{"visit", "plaza", 45, func(w *World, m *moment) int { return min(len(w.company())*9, 60) * b2i(!m.night || m.h >= 22) }, func(s *S) {
			w := s.W
			l := w.company()
			if len(l) == 0 {
				return
			}
			f := One(w.rnd, l)
			if !s.travel(f.Place.ID) {
				return
			}
			for range 4 {
				if f.Place != w.here || f.rest {
					s.Do("shrug")
					return
				}
				s.WalkTo(&target{folk: f})
				hx, hy := w.hero.Px()
				if x, y := f.Px(); dist(x-hx, y-hy) < 34 {
					w.smallTalk(s, f)
					return
				}
			}
		}, []Tx{T("I will go and be a guest somewhere.", "我去别人家当一会儿客人。"), T("Who has not seen me today? Bad luck. For now.", "今天谁还没见到我？别急，马上。")}},
		{"fountain", "plaza", 800, func(w *World, m *moment) int { return 18*dry(m) + 26*b2i(m.hot) }, func(s *S) { s.with("land", "fountain", "plaza") }, []Tx{T("The water goes up and changes its mind.", "水往上走，走到一半反悔了。")}},
		{"bench", "plaza", 500, func(w *World, m *moment) int { return 20 * dry(m) }, func(s *S) { s.with("land", "sit", "plaza") }, []Tx{T("A bench is a chair with friends.", "长椅就是有朋友的椅子。")}},
		{"market", "plaza", 900, func(w *World, m *moment) int { return 18 * dry(m) * b2i(m.h >= 8) }, func(s *S) {
			if s.stroll("plaza", 60) {
				for _, t := range some2(s.W.rnd, 2, s.W.here.having("market")) {
					if s.WalkTo(&target{thing: t}) {
						s.plays(One(s.W.rnd, []string{"inspect", "smell", "think", "peek"}))
					}
				}
			}
		}, []Tx{T("Only looking. The tomatoes know that sentence.", "就看看。番茄们听惯这句话了。"), T("I need nothing. I need to see it, though.", "我什么都不缺，就是想看看。")}},
		{"busk", "plaza", 1500, func(w *World, m *moment) int { return 18 * dry(m) * b2i(w.Tools["guitar"] > 0) }, func(s *S) {
			w := s.W
			if s.stroll("stage", 24) {
				s.A.Dir = Front
				s.spend("guitar", "guitar", 900, 30, func(i int) {
					w.g.Snd.Play("pluck"+num([]int{0, 4, 7, 9, 12}[w.rnd.N(5)]), 70, 0)
					if i%6 == 0 {
						w.fly(s.A, "note")
						w.feel(0, 0, 4)
						w.cheers(90)
					}
				})
				s.Do("bow")
				if w.day("busk") == 1 {
					w.earn(w.rnd.In(3, 9))
				}
			}
		}, []Tx{T("Tonight for the first time: the same song.", "今天首次演出：还是那首。")}},
		{"dance", "plaza", 900, func(w *World, m *moment) int { return 14 * dry(m) }, func(s *S) {
			if s.stroll("stage", 30) {
				s.A.Dir = Front
				s.plays(some(s.W.rnd, 4, "dance", "dance2", "spin", "disco", "robodance", "moonwalk", "cartwheel", "hula", "flip", "maraca")...)
				s.W.cheers(110)
				s.W.feel(0, -8, 30)
			}
		}, []Tx{T("Nobody is watching. A pity, actually.", "没人在看。其实有点可惜。")}},
		{"tea", "plaza", 1500, func(w *World, m *moment) int { return (20 + 26*b2i(m.cold || m.wet)) * b2i(m.h >= 9 && m.h < 21) }, func(s *S) {
			w := s.W
			if s.travel("teahouse") {
				if l := append(w.here.having("sit"), w.here.having("seat")...); len(l) > 0 && s.use(One(w.rnd, l)) {
					w.feel(30, 20, 20)
				}
			}
		}, []Tx{T("The teahouse has the good steam.", "茶馆的蒸汽是最好的。")}},
		{"library", "plaza", 1500, func(w *World, m *moment) int { return (18 + 20*b2i(m.wet)) * b2i(m.h >= 9 && m.h < 22) }, func(s *S) {
			if s.with("library", "read", "") && s.W.rnd.P(50) {
				s.with("library", "sit", "")
			}
		}, []Tx{T("The library is where silence is kept.", "图书馆是存放安静的地方。"), T("One more book. That is what I said at the last one.", "再看一本。上一本的时候我也这么说。")}},
		{"tailor", "plaza", 2400, func(w *World, m *moment) int { return 9 * b2i(m.h >= 9 && m.h < 20) }, func(s *S) { s.with("tailor", "mirror", "") }, []Tx{T("Trying on hats in my head.", "在脑子里试帽子。")}},
		{"noodles", "plaza", 1500, func(w *World, m *moment) int { return 34 * b2i(m.h >= 18 && m.h < 23 && !m.wet && w.Food < 850) }, func(s *S) {
			if s.stroll("stall", 12) {
				s.A.Dir = Away
				s.Loop("backidle", 90)
				s.A.Dir = Front
				s.spend("eat", "slurp", 260, 65, nil)
				s.W.feel(90, 0, 18)
				s.Do("melt")
			}
		}, []Tx{T("The night stall is lit. My legs decided on their own.", "夜宵摊亮灯了，我的腿自己做了决定。")}},
		{"feast", "", 200, func(w *World, m *moment) int {
			if w.feast != nil && w.feast.ID == "birthday" && w.Clock.Min() < 1140 && w.Clock.Min() > 300 { // he waits for the player as long as he can
				return 0
			}
			return 900 * b2i(w.festiveNow())
		}, func(s *S) {
			w := s.W
			if w.here.ID != "fair" && !s.stroll("stage", 30) {
				return
			}
			if l := w.here.having("feast"); len(l) > 0 && w.Daily["revels"] < 3 {
				w.day("revels")
				s.use(l[0])
				return
			}
			s.A.Dir = Front
			for range 3 {
				s.plays(One(w.rnd, []string{"dance", "clap", "cheer", "sing", "eat", "dance2", "flagwave", "drink", "disco"}))
				w.fly(s.A, "confetti")
				w.cheers(120)
			}
			w.feel(20, -6, 40)
		}, []Tx{T("Everybody is there. I shall be everybody, too.", "大家都在，那我也去当大家。"), T("I can hear the party from here. It is saying my name, roughly.", "这儿都能听见热闹，它在喊我的名字，大概吧。")}},

		// ---- lake and sea
		{"fishing", "lake", 500, func(w *World, m *moment) int { return 30 + 14*b2i(m.wet) - 18*b2i(m.night) }, func(s *S) {
			w := s.W
			if s.travel(One(w.rnd, []string{"lake", "lake", "seaside"})) {
				x := w.here.W - 60
				if w.here.ID == "lake" {
					x = 150
				}
				if t := (&target{water: true, x: x, y: w.here.Spot.Line + w.here.Spot.Deep + 6}); s.WalkTo(t) {
					w.atWater(s, t.x, t.y)
				}
			}
		}, []Tx{T("I have an appointment with a fish. It does not know yet.", "我和一条鱼有约，它还不知道。"), T("Fishing is waiting with equipment.", "钓鱼就是带着装备等。")}},
		{"boat", "lake", 1800, func(w *World, m *moment) int { return 18 * dry(m) * b2i(!m.windy) }, func(s *S) { s.with("land", "boat", "pier") }, []Tx{T("Once round the lake. Clockwise, for the time.", "绕湖一圈，顺时针，比较准时。")}},
		{"lakeside", "lake", 900, func(w *World, m *moment) int { return 16 }, func(s *S) {
			if s.travel("lake") {
				if !s.with("lake", "sit", "") {
					s.plays("lookup", "stretch")
				}
			}
		}, []Tx{T("The lake is very good at staying.", "湖很擅长待着。")}},
		{"beach", "beach", 500, func(w *World, m *moment) int { return 30 * dry(m) }, func(s *S) {
			w := s.W
			if s.stroll("beach", 90) && s.gatherUp(260, 4) == 0 {
				s.plays(One(w.rnd, []string{"dig", "lookdown", "listen", "stretch"}))
			}
		}, []Tx{T("The sea has tidied up again. Let us see what it threw out.", "大海又收拾过了，去看看它扔出来什么。"), T("Shells: houses without the paperwork.", "贝壳就是不用办手续的房子。")}},
		{"sandcastle", "beach", 1800, func(w *World, m *moment) int { return 16 * dry(m) * b2i(m.s < 3) }, func(s *S) {
			if s.stroll("beach", 80) {
				s.spend("build", "build", 420, 60, func(i int) { s.W.fly(s.A, "dirt") })
				s.plays("proud", "wave2")
				s.W.feel(0, -4, 24)
			}
		}, []Tx{T("I am building a castle. The sea has applied for a visit.", "我在盖城堡，海已经预约参观了。")}},
		{"sun", "beach", 1500, func(w *World, m *moment) int { return 40 * dry(m) * b2i(m.clear && m.s == 1 && m.h > 9 && m.h < 17) }, func(s *S) { s.with("land", "sunbathe", "beach") }, []Tx{T("Sun. The big lamp that nobody pays for.", "太阳，一盏没人交电费的大灯。")}},
		{"seafire", "beach", 1500, func(w *World, m *moment) int { return 26 * b2i(m.eve && !m.wet) }, func(s *S) { s.with("land", "fire", "beach") }, []Tx{T("A fire at the sea. They look at each other and agree to differ.", "海边的火堆。水和火互相看了看，决定各过各的。")}},
		{"lighthouse", "beach", 2400, func(w *World, m *moment) int { return 10 }, func(s *S) {
			if s.travel("lighthouse") {
				s.plays("lookup", "peek", "wave")
			}
		}, []Tx{T("The lighthouse winks. I always wink back.", "灯塔朝我眨眼，我每次都眨回去。")}},

		// ---- forest and mountains
		{"woods", "forest", 500, func(w *World, m *moment) int { return 28 * dry(m) }, func(s *S) {
			w := s.W
			if s.stroll(One(w.rnd, []string{"owl", "glade", "camp"}), 90) && s.gatherUp(280, 4) == 0 {
				if l := w.closest("shake", 200); l != nil {
					s.use(l)
				}
			}
		}, []Tx{T("The forest has more trees than last time. Or the same ones, closer.", "森林里的树比上次多，要不就是同一批站近了。"), T("I walk quietly. The mushrooms are listening.", "走轻一点，蘑菇在听。")}},
		{"camp", "forest", 1200, func(w *World, m *moment) int { return 34*b2i(m.eve && !m.wet) + 14*b2i(m.cold && !m.night) }, func(s *S) {
			if s.travel("campfire") && s.with("campfire", "fire", "") && s.W.rnd.P(30) {
				s.with("campfire", "camp", "")
			}
		}, []Tx{T("The campfire tells the same story every evening. It is a good one.", "篝火每晚讲同一个故事，但是很好听。")}},
		{"wish", "forest", 3000, func(w *World, m *moment) int { return 12 }, func(s *S) {
			if s.travel("glade") {
				s.with("glade", "wish", "")
			}
		}, []Tx{T("I have a wish left over from yesterday.", "我还有个昨天剩下的愿望。")}},
		{"graves", "forest", 3600, func(w *World, m *moment) int { return 5 + 8*b2i(m.night) }, func(s *S) {
			if s.stroll("graves", 20) {
				s.Do("bow")
				s.plays(One(s.W.rnd, []string{"rose", "listen", "lookdown"}))
			}
		}, []Tx{T("It is quiet there. I tell them the news.", "那儿很安静，我去给他们讲讲新闻。")}},
		{"spring", "mountain", 1800, func(w *World, m *moment) int { return 12 + 34*b2i(m.cold || m.snowy) + 10*b2i(m.eve) }, func(s *S) {
			w := s.W
			if s.travel("spring") && s.WalkTo(&target{water: true, x: 130, y: w.here.Spot.Line + 12}) {
				w.atWater(s, 130, 0)
			}
		}, []Tx{T("Hot water, cold nose. That is the whole recipe.", "热水，冷鼻子，配方就这两样。")}},
		{"stars", "mountain", 1500, func(w *World, m *moment) int { return 60 * b2i(m.clear && (m.night || m.h >= 20)) }, func(s *S) {
			w := s.W
			if s.travel("peak") {
				if l := append(w.here.having("scope"), w.here.having("stars")...); len(l) > 0 {
					s.use(One(w.rnd, l))
				} else {
					s.spend("stars", "stargaze", 600, 60, func(i int) { w.feel(0, 0, 3) })
				}
			}
		}, []Tx{T("The stars are on. Somebody left them on all night again.", "星星亮着，又是谁忘了关，开了一整晚。")}},
		{"lookout", "mountain", 1800, func(w *World, m *moment) int { return 14 * dry(m) }, func(s *S) {
			if s.travel("peak") && !s.with("peak", "sit", "") {
				s.plays("lookup", "pointup")
			}
		}, []Tx{T("From up there my house is one pixel. A nice one.", "从上面看，我家只有一个像素，很好看的一个。")}},

		// ---- in the east
		{"orchard", "east", 1200, func(w *World, m *moment) int { return 16 * dry(m) * b2i(m.s > 0) }, func(s *S) { s.with("land", "tree", "orchard") }, []Tx{T("An apple a day. I am eleven days behind.", "一天一苹果，我已经欠了十一天。")}},
		{"windmill", "east", 1800, func(w *World, m *moment) int { return 8*dry(m) + 14*b2i(m.windy && !m.wet) }, func(s *S) {
			if s.stroll("windmill", 40) {
				s.plays("lookup", "spin", "dizzy")
			}
		}, []Tx{T("The windmill waves with all four arms. Show-off.", "风车四只胳膊一起挥，真会显摆。")}},
		{"station", "east", 1800, func(w *World, m *moment) int { return 14 }, func(s *S) {
			if s.with("land", "sit", "station") {
				s.Do("wave")
			}
		}, []Tx{T("I like to see trains arrive. They always look as if they had a reason.", "我喜欢看火车进站，它们看起来总是有事要办。")}},
		{"arcade", "east", 1500, func(w *World, m *moment) int { return 14 + 14*b2i(m.wet) + 14*b2i(m.eve) }, func(s *S) { s.with("arcade", "arcade", "") }, []Tx{T("One round. The machine and I both know that this is not true.", "就玩一局。机器和我都知道这话不能信。")}},

		// ---- wherever he is
		{"insect", "", 240, func(w *World, m *moment) int { return 40 * b2i(w.here == w.land && w.nearBit(170) != nil && !m.wet) }, func(s *S) {
			w := s.W
			if b := w.nearBit(170); b != nil {
				s.Do("shock")
				s.Walk(w.here.Near(b.x>>8-22, b.y>>8+2, 14)) // quietly, and not through the bushes
				if b.t < b.life && s.WalkTo(&target{bit: b}) {
					w.catch(s, b)
				}
			}
		}, []Tx{T("Psst. A bug. The good kind.", "嘘，有虫，好的那种。")}},
		{"grass", "", 700, func(w *World, m *moment) int { return 24 * dry(m) * b2i(w.here == w.land) * b2i(!m.cold) }, func(s *S) {
			w := s.W
			x, y := w.hero.Px()
			s.Walk(w.here.Near(x+w.rnd.In(-40, 40), y+w.rnd.In(-20, 20), 14))
			s.A.Dir = Front
			c := One(w.rnd, []string{"read", "sketch", "flute", "stargaze", "meditate", "lollipop"})
			s.spend(map[string]string{"read": "read", "sketch": "paint", "flute": "sing"}[c], c, 620, 62, func(i int) { w.feel(0, 1, 3) })
		}, []Tx{T("Here is a good place. I can tell by the grass.", "这块地方不错，草告诉我的。")}},
		{"clouds", "", 1200, func(w *World, m *moment) int { return 16 * dry(m) * b2i(w.here == w.land) }, func(s *S) {
			w := s.W
			s.A.Dir = Front
			s.spend("", "lookup", 200, 50, nil)
			w.thinks(w.said("clouds", []Tx{T("That one looks like a cloud.", "那朵长得像云。"), T("A rabbit. Now a loaf. Now nothing, very well done.", "像兔子。像面包。现在什么都不像了，演得真好。"), T("They are not in a hurry either.", "它们也不着急。")}))
			s.spend("", "lookup", 160, 40, nil)
			w.feel(0, 1, 10)
		}, nil},
		{"photo", "", 1800, func(w *World, m *moment) int {
			return 24 * b2i(w.Tools["camera"] > 0 && w.Daily["selfie"] < 2 && (w.here.Spot != nil || w.quarter() == "plaza" || w.nowAir().Bow > 40))
		}, func(s *S) {
			s.W.day("selfie")
			s.W.takePhoto(s)
			s.Do("proud")
		}, []Tx{T("Smile. That was for me.", "笑一个，我说的是我自己。")}},
		{"kite", "", 1500, func(w *World, m *moment) int { return 60 * b2i(w.Tools["kite"] > 0 && m.windy && !m.wet && !m.night) }, func(s *S) {
			w := s.W
			if s.stroll("beach", 80) {
				defer w.wearing("kite")()
				s.spend("kite", "kite", 1100, 55, func(i int) { w.feel(0, 0, 3) })
			}
		}, []Tx{T("Wind! Finally somebody who pulls back.", "起风了！总算有人跟我拔河。")}},
		{"skate", "", 1500, func(w *World, m *moment) int { return 26 * dry(m) * b2i(w.Tools["skateboard"] > 0) }, func(s *S) {
			w := s.W
			if s.travel("land") {
				w.hero.board = true
				defer func() { w.hero.board = false }()
				for range 4 {
					s.stroll("plaza", 130)
				}
			}
		}, []Tx{T("Four wheels, four legs. Nobody gets jealous.", "四个轮子，四条腿，谁也不吃醋。")}},
		{"bubbles", "", 1200, func(w *World, m *moment) int { return 22 * dry(m) * b2i(w.Tools["bubblewand"] > 0) }, func(s *S) {
			s.spend("bubbles", "bubbles", 480, 60, func(i int) { s.W.feel(0, 0, 3) })
		}, nil},
		{"puddle", "", 300, func(w *World, m *moment) int { return 44 * b2i(m.wet && w.here == w.land) }, func(s *S) {
			w := s.W
			for range 3 {
				x, y := w.hero.Px()
				s.Walk(w.here.Near(x+w.rnd.In(-34, 34), y+w.rnd.In(-16, 16), 14))
				s.Do("jump")
				w.fly(s.A, "water")
				w.noise(s.A, "splash")
			}
			s.Do("laugh")
			w.feel(0, -2, 18)
		}, []Tx{T("Puddles are lakes for beginners.", "水坑是给新手准备的湖。"), T("Every puddle once. That is the rule.", "每个水坑都要踩一次，这是规矩。")}},
		{"snowplay", "", 400, func(w *World, m *moment) int { return 44 * b2i(m.snowy && w.here == w.land && !m.night) }, func(s *S) {
			w := s.W
			switch w.rnd.N(3) {
			case 0:
				s.Do("splat")
				s.Loop("nap", 90)
				s.Do("happy")
				w.thinks(T("A snow crab. Life size.", "雪地螃蟹，等身大小。"))
			case 1:
				for range 3 {
					s.Do("throw")
					w.fly(s.A, "ice")
				}
			default:
				s.spend("build", "build", 300, 60, func(i int) { w.fly(s.A, "ice") })
				s.Do("proud")
			}
			w.feel(0, -4, 22)
		}, []Tx{T("Fresh snow. I am the first comment on it.", "新雪，我来留第一条评论。")}},
		{"warm", "", 600, func(w *World, m *moment) int { return 20 * b2i(m.cold && w.here == w.land) }, func(s *S) { s.plays("cold", "jacks", "jump") }, []Tx{T("Moving keeps warm. So does complaining.", "动一动就暖和，抱怨也行。")}},
		{"sport", "", 900, func(w *World, m *moment) int { return 10 + 24*b2i(m.h >= 5 && m.h < 9) }, func(s *S) {
			s.A.Dir = Front
			s.plays(some(s.W.rnd, 3, "stretch", "yoga", "jacks", "squat", "pushup", "hula", "lift", "handsup")...)
			s.W.feel(-4, -10, 14)
		}, []Tx{T("Sport. Eight legs would be more work. I am lucky.", "做操。要是八条腿就更累了，我运气真好。")}},
		{"tiny", "", 6, odds(24), func(s *S) {
			w := s.W
			if w.rnd.P(50) {
				x, y := w.hero.Px()
				if x, y = w.here.Near(x+w.rnd.In(-60, 60), y+w.rnd.In(-24, 24)*b2i(w.here.Side() == nil), 14); w.here.Side() == nil || abs(y-w.hero.Y>>8) < 20 {
					s.Walk(x, y)
				}
			}
			s.A.Dir = Front
			s.plays(One(w.rnd, []string{"lookl", "lookr", "taptoe", "scratch", "think", "peace", "wink", "count", "hop", "spin", "sneeze", "peek", "shrug", "wave", "smell", "listen", "pocketlook", "fourth", "idea", "airguitar", "tag", "phone", "drink"}))
		}, nil},
		{"song", "", 700, odds(12), func(s *S) {
			s.spend("sing", "sing", 260, 65, func(i int) { s.W.fly(s.A, "note") })
			s.W.feel(0, 0, 10)
			s.W.cheers(80)
		}, []Tx{T("La. La la. The rest of the text is the same.", "啦。啦啦。后面的歌词都一样。")}},
	}
	ideas = append(ideas, happenings()...)
}

// some2 is some for things.
func some2(r *Rand, n int, l []*Thing) []*Thing {
	k := slices.Clone(l)
	for i := range min(n, len(k)) {
		j := i + r.N(len(k)-i)
		k[i], k[j] = k[j], k[i]
	}
	return k[:min(n, len(k))]
}

// closest is the nearest thing that serves a purpose.
func (w *World) closest(use string, r int) (best *Thing) {
	hx, hy := w.hero.Px()
	for _, t := range w.here.having(use) {
		if d := dist(t.X-hx, t.Y-hy); d < r {
			best, r = t, d
		}
	}
	return
}

// mealFor lists the dishes that he could cook from what is there.
func (w *World) mealFor() (l []*Dish) {
	for _, d := range Dishes {
		if _, ok := w.Recipes[d.ID]; ok && w.gather(d) != nil {
			l = append(l, d)
		}
	}
	return
}

// cheers: whoever is near likes it.
func (w *World) cheers(r int) {
	hx, hy := w.hero.Px()
	for _, f := range w.folk {
		if x, y := f.Px(); f.Place == w.here && !f.rest && dist(x-hx, y-hy) < r && w.rnd.P(40) {
			f.face(hx-x, 0)
			f.emote(One(w.rnd, []string{"note", "heart", "stars"}), 60)
		}
	}
}

// ---- small talk

// speak lets somebody say a line in a bubble and tells how long it takes to read.
func (a *Actor) speak(t Tx, name string) int {
	a.bubble = strings.ReplaceAll(t.String(), "@", name)
	a.bubbleT = 70 + len([]rune(a.bubble))*pick(3, 7)
	a.labelT = 0
	return a.bubbleT
}

// smallTalk: he and a neighbour have a chat among themselves.
func (w *World) smallTalk(s *S, f *Folk) {
	h, r, id := w.hero, w.rnd, f.def.ID
	f.talking = true
	defer func() { f.talking = false }()
	hx, hy := h.Px()
	fx, fy := f.Px()
	s.FaceTo(fx, fy)
	f.face(hx-fx, 0)
	m := w.moment()
	open := slices.Clone(openers)
	switch {
	case m.wet:
		open = append(open, T("Rain. My umbrella says hello, too.", "下雨了，我的伞也向你问好。"), T("Rain. My umbrella says hello, too.", "下雨了，我的伞也向你问好。"))
	case m.snowy:
		open = append(open, T("Snow! Even falling over is quiet today.", "下雪了！今天连摔跤都没声音。"), T("Your nose is white. So is everything.", "你鼻子上有雪，到处都有雪。"))
	case m.hot:
		open = append(open, T("Hot today. I am half lunch.", "今天真热，我快成午饭了。"))
	case m.night:
		open = append(open, T("Still awake? So am I, as you can see.", "还没睡？你看，我也没睡。"))
	}
	s.A.set = One(r, []string{"wave", "wave2", "nod", "beckon"})
	s.Wait(h.speak(w.said("open", open), w.Name))
	hx, hy = h.Px()
	if fx, fy = f.Px(); f.Place != h.Place || dist(fx-hx, fy-hy) > 60 {
		return
	}
	s.A.set = ""
	l := replies[id]
	if len(l) == 0 {
		return
	}
	f.face(hx-fx, 0)
	w.g.Sound("voice_" + id)
	s.Wait(f.speak(w.said("reply:"+id, l), w.Name))
	s.A.set = One(r, []string{"laugh", "nod", "think", "shock", "shrug", "clap"})
	s.Wait(h.speak(w.said("close", closers), w.Name))
	s.A.set = ""
	f.emote(One(r, []string{"heart", "note", "stars"}), 70)
	s.Do(One(r, []string{"highfive", "wave", "heartarms", "bow", "thumbs"}))
	w.feel(0, 0, 25)
	if q := w.Friends[id]; q != nil && w.day("small:"+id) == 1 {
		q.P = min(100, q.P+2)
	}
}

var openers = []Tx{T("How is the day?", "今天过得怎么样？"), T("I was just passing by. On purpose.", "我就是路过。特地路过的。"), T("I brought nothing. Only me.", "我什么都没带，就带了我自己。"), T("What are you doing?", "你在干嘛呢？"), T("Did you hear that, too? The wind said something.", "你也听见了吗？刚才风说了句话。"),
	T("You look well. Especially round the edges.", "你气色不错，尤其是边边角角。"), T("I have a question. I forgot it on the way.", "我有个问题，路上忘了。"), T("May I stand here for a moment?", "我能在这儿站一会儿吗？"), T("News: I had breakfast.", "新闻：我吃早饭了。")}

var closers = []Tx{T("I will remember that. Or write it down.", "我记住了。记不住就写下来。"), T("I thought so, too, only shorter.", "我也这么想，就是没这么长。"), T("Good talk. Same time tomorrow?", "聊得真好，明天还这个点？"), T("Right. I shall go and do nothing about it.", "有道理。那我去什么都不做了。"), T("That explains the noise.", "这就解释了那个声音。"),
	T("Wise. I shall tell the ducks.", "有智慧，我去告诉鸭子。"), T("Hm. That will stay with me until lunch.", "嗯。这话够我想到午饭。"), T("You always know something.", "你总是知道点什么。")}

var replies = map[string][]Tx{
	"moss":   {T("I am on my way to the gate. Since Tuesday.", "我正要去门口。从星期二开始的。"), T("The lettuce grew a little. I watched all of it.", "生菜长高了一点，我全程看着的。"), T("Slow is a speed, too.", "慢也是一种速度。"), T("I left early, so I am almost on time.", "我出门早，所以差不多准时。"), T("Rain is coming. My shell is humming.", "要下雨了，我的壳在哼歌。"), T("Somebody walked past me today. A tree.", "今天有人超过我了，是一棵树。")},
	"pagu":   {T("Today only: the same prices as yesterday.", "仅限今日：和昨天一样的价格。"), T("I moved house this morning. Same house, other side.", "我早上搬了家。还是那个壳，换了一边。"), T("Everything has a price. This chat is a free sample.", "什么都有价格，这次聊天算试用装。"), T("I counted the stock. One of the buttons is a beetle.", "我点了库存，有一颗纽扣其实是甲虫。"), T("Business is quiet. I like it when business whispers.", "生意有点安静。我喜欢生意小声说话。"), T("A customer asked for ‘nothing, thanks’. We were out of it.", "有位客人要“不用了谢谢”，刚好卖完。")},
	"pip":    {T("Post! No, not for you. I just like saying it.", "有信！不是你的，我就是喜欢喊。"), T("I flew over your house. The roof says hello!", "我刚飞过你家，屋顶让我带个好！"), T("Can't stop! Well, I can. I stopped. Hello!", "停不下来！好吧能停。我停了。你好！"), T("A letter with no address. I read the wind and gave it to a tree.", "有封没写地址的信，我看了看风向，交给了一棵树。"), T("I know a secret! It is already on the board.", "我知道一个秘密！已经贴公告栏了。"), T("Fast, faster, me!", "快，更快，我！")},
	"otto":   {T("The fish are not biting. They are chewing, thoughtfully.", "鱼没咬钩，它们在细嚼慢咽。"), T("I float, therefore I am.", "我浮故我在。"), T("Shh. The lake has just fallen asleep.", "嘘，湖刚睡着。"), T("I lost my favourite stone. It sank, as stones do.", "我最喜欢的石头丢了。沉了，石头嘛。"), T("Weather for ducks. I am ducks, in spirit.", "这天气适合鸭子，我精神上是鸭子。"), T("Hold my hand if you nap on water. That is the whole trick.", "在水上打盹要手牵手，诀窍就这一个。")},
	"hoot":   {T("Who? — Oh. You. That was rhetorical.", "谁？哦，是你。刚才是设问。"), T("I have read about today. It is accurate so far.", "我在书里读到过今天，目前为止很准确。"), T("Three books are overdue. One of them is by you.", "有三本书逾期了，其中一本是你写的。"), T("The night has excellent footnotes.", "夜晚的脚注写得极好。"), T("I am not old. I am a first edition.", "我不老，我是初版。"), T("Knowledge is a pillow. A hard one.", "知识是枕头，硬的那种。")},
	"bolt":   {T("STATUS: FINE. ONE SCREW: UNKNOWN.", "状态：良好。有一颗螺丝：来历不明。"), T("I CLEANED THE PLAZA. THEN I CLEANED IT AGAIN, FOR FUN.", "广场扫完了。又扫了一遍，为了开心。"), T("DUST IS A FRIEND WHO COMES BACK.", "灰尘是会回来的朋友。"), T("I WAS STUCK IN A CORNER. IT WAS A GOOD CORNER.", "我卡在墙角了，是个不错的墙角。"), T("BATTERY 81 PERCENT. MOOD 100.", "电量 81%，心情 100%。"), T("DO YOU NEED OIL? I ALWAYS ASK.", "需要上油吗？我见谁都问。")},
	"fern":   {T("It smells of rain and a little of toast.", "闻起来像要下雨，还有一点像烤面包。"), T("Ribbit is a full sentence. I checked.", "“呱”是完整的句子，我查过了。"), T("I have a tea for that. I have a tea for everything.", "这个我有茶能治。什么我都有茶。"), T("The mushrooms moved again. Politely.", "蘑菇又挪地方了，很有礼貌。"), T("Listen: the pond is keeping time.", "你听，池塘在打拍子。"), T("Do not pick that one. It is thinking.", "那朵别摘，它在想事情。")},
	"kernel": {T("Mrow. (He means it.)", "喵。（他是认真的。）"), T("(He looks at a point behind you. There is nothing there. Probably.)", "（他盯着你身后某处。那儿什么都没有，大概。）"), T("Prrr. Uptime: nine lives.", "呼噜。运行时间：九条命。"), T("(He sits down on your question.)", "（他坐到了你的问题上。）"), T("Mew. (The sunbeam is taken.)", "咪。（这块阳光有主了。）")},
	"lumi":   {T("Is it bright here? That is me. Sorry.", "这儿是不是很亮？是我，不好意思。"), T("I circled the lamp forty times. It is a good lamp.", "我绕着灯飞了四十圈，是盏好灯。"), T("The moon turned me down again. Kindly.", "月亮又拒绝了我，很温柔地。"), T("I dreamt I was a window.", "我梦见自己是一扇窗。"), T("Fly with me! Oh. Right. Legs.", "一起飞吧！哦，对，你是用腿的。")},
	"null":   {T("Boo. … Was that all right?", "吓。……刚才那下可以吗？"), T("I walked through a wall. It walked through me, too.", "我穿过了一堵墙，它也穿过了我。"), T("Nobody saw me today. New record.", "今天没人看见我，新纪录。"), T("I put a coin into the machine. It fell through me.", "我往机器里投币，币从我身上掉过去了。"), T("You can see me? You are the nice kind of odd.", "你看得见我？你是怪得很好的那种。")},
}
