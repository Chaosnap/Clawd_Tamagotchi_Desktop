package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// folkDef is what never changes about a neighbour.
type folkDef struct {
	ID      string
	Name    Tx
	What    Tx     // what kind of creature
	Sprite  string // standing; the second picture has the eyes shut
	Walk    string
	Rest    string
	Speed   int
	Wide    int
	Hover   int  // height above the ground
	Flies   bool // goes straight, over everything
	Hops    int  // height of the hops while walking
	Col     func() uint8
	Like    []string // things or groups
	Hate    []string
	Day     []stay
	Bd      [2]int   // birthday: month, day
	Present string   // for a friend
	Ask     []string // what they wish for
}

// stay says where somebody is from an hour on.
type stay struct {
	From  int
	Place string
	Spot  string
	DX    int
	DY    int
	Do    string // sleep, work, stroll
}

func ramp(r *[]uint8, i int) func() uint8 { return func() uint8 { return (*r)[i] } }

var folkDefs = []*folkDef{
	{ID: "moss", Name: T("Moss", "小苔"), What: T("a snail", "蜗牛"), Sprite: "k_moss", Speed: 44, Wide: 16, Col: ramp(&px.Green, 3), Like: []string{"berry", "carrot", "cabbage", "strawberry", "veg"}, Hate: []string{"salt", "salty"}, Bd: [2]int{4, 12}, Present: "look:sapling", Ask: []string{"berry", "carrot", "cabbage", "radish", "salad", "clover"},
		Day: []stay{{0, "moss", "folk", 0, 0, "sleep"}, {6, "land", "door:moss", 34, 12, "stroll"}, {10, "land", "farm", 40, 18, "stroll"}, {16, "land", "plaza", 40, -30, "stroll"}, {20, "moss", "folk", 0, 0, "stroll"}, {23, "moss", "folk", 0, 0, "sleep"}}},
	{ID: "pagu", Name: T("Pagu", "帕古"), What: T("a hermit crab", "寄居蟹"), Sprite: "k_pagu", Speed: 120, Wide: 18, Col: ramp(&px.Blue, 3), Like: []string{"shell", "gem", "teacup", "conch", "pearl"}, Hate: []string{"boot"}, Bd: [2]int{8, 8}, Present: "look:captain", Ask: []string{"shell_fan", "shell_spiral", "conch", "teacup", "amethyst", "pearl"},
		Day: []stay{{0, "shop", "folk", 20, -4, "sleep"}, {8, "shop", "folk", 20, -4, "work"}, {20, "land", "beach", 26, 6, "stroll"}, {22, "shop", "folk", 20, -4, "sleep"}}},
	{ID: "pip", Name: T("Pip", "皮皮"), What: T("a sparrow", "麻雀"), Sprite: "k_pip", Walk: "k_pip_fly", Speed: 420, Wide: 8, Flies: true, Col: ramp(&px.Wood, 3), Like: []string{"wheat", "pancakes", "bread", "cookies", "popcorn"}, Hate: []string{"hot"}, Bd: [2]int{10, 9}, Present: "look:post", Ask: []string{"wheat", "pancakes", "bread", "popcorn", "sunflower"},
		Day: []stay{{0, "post", "folk", 10, 0, "sleep"}, {7, "land", "home", 44, 2, "stroll"}, {9, "land", "plaza", -30, 14, "stroll"}, {12, "post", "folk", 10, 0, "work"}, {17, "land", "station", 20, 10, "stroll"}, {20, "post", "folk", 10, 0, "sleep"}}},
	{ID: "otto", Name: T("Otto", "奥托"), What: T("an otter", "水獭"), Sprite: "k_otto", Speed: 210, Wide: 14, Col: ramp(&px.Wood, 4), Like: []string{"sushi", "fishy", "sashimi", "fishchips"}, Hate: []string{"veg"}, Bd: [2]int{7, 7}, Present: "look:diver", Ask: []string{"sushi", "trout", "shrimp", "soup_fish", "grilledfish", "clam"},
		Day: []stay{{0, "otto", "folk", 0, 0, "sleep"}, {5, "land", "pier", 6, 6, "work"}, {12, "otto", "folk", 0, 0, "work"}, {17, "land", "beach", -40, 4, "stroll"}, {21, "otto", "folk", 0, 0, "stroll"}, {23, "otto", "folk", 0, 0, "sleep"}}},
	{ID: "hoot", Name: T("Hoot", "胡特"), What: T("an owl", "猫头鹰"), Sprite: "k_hoot", Walk: "k_hoot_fly", Speed: 380, Wide: 12, Flies: true, Col: ramp(&px.Wood, 2), Like: []string{"mush", "pie", "book", "fossil", "soup_mushroom"}, Hate: []string{"candy"}, Bd: [2]int{11, 30}, Present: "look:wizard", Ask: []string{"mushroom", "soup_mushroom", "book", "fossil", "applepie", "moth"},
		Day: []stay{{0, "land", "owl", 0, 4, "stroll"}, {4, "land", "lookout", -10, 6, "stroll"}, {6, "library", "folk", 0, 0, "sleep"}, {18, "library", "folk", 0, 0, "work"}, {22, "land", "owl", 0, 4, "stroll"}}},
	{ID: "bolt", Name: T("Bolt", "螺丝"), What: T("a cleaning robot", "扫地机器人"), Sprite: "k_bolt", Speed: 240, Wide: 16, Col: ramp(&px.Sea, 3), Like: []string{"battery", "wire", "gear", "chip", "metal"}, Hate: []string{"flour", "honey"}, Bd: [2]int{1, 1}, Present: "look:robot", Ask: []string{"battery", "wire", "gear", "magnet", "bar_copper", "led"},
		Day: []stay{{0, "workshop", "folk", 0, 0, "sleep"}, {7, "workshop", "folk", 0, 0, "work"}, {18, "land", "plaza", -10, -18, "stroll"}, {20, "arcade", "folk", -40, 2, "stroll"}, {23, "workshop", "folk", 0, 0, "sleep"}}},
	{ID: "fern", Name: T("Fern", "阿蕨"), What: T("a frog", "青蛙"), Sprite: "k_fern", Walk: "k_fern_jump", Speed: 330, Wide: 12, Hops: 12, Col: ramp(&px.Green, 4), Like: []string{"honey", "soup_mushroom", "herb", "soup_green", "herbtea", "mushroom_brown"}, Hate: []string{"coffee", "salty"}, Bd: [2]int{5, 21}, Present: "look:frog", Ask: []string{"honey", "herb", "soup_green", "mushroom_brown", "bamboo", "herbtea"},
		Day: []stay{{0, "herbs", "folk", 0, 0, "sleep"}, {7, "land", "lotus", 14, 8, "stroll"}, {11, "herbs", "folk", 0, 0, "work"}, {16, "land", "camp", 24, 14, "stroll"}, {20, "herbs", "folk", 0, 0, "stroll"}, {22, "herbs", "folk", 0, 0, "sleep"}}},
	{ID: "kernel", Name: T("Kernel", "猫内核"), What: T("a cat", "猫"), Sprite: "k_kernel_sit", Walk: "k_kernel_walk", Rest: "k_kernel_sleep", Speed: 270, Wide: 14, Col: ramp(&px.Grey, 2), Like: []string{"fishy", "egg", "milk", "grilledfish", "sashimi"}, Hate: []string{"fruit"}, Bd: [2]int{2, 22}, Present: "look:kittenhat", Ask: []string{"sardine", "milk", "eggdish", "grilledfish", "wool", "minnow"},
		Day: []stay{{0, "land", "plaza", 60, -40, "stroll"}, {3, "teahouse", "folk", 20, 0, "sleep"}, {10, "teahouse", "folk", 20, 0, "work"}, {13, "land", "plaza", -46, -56, "sleep"}, {16, "teahouse", "folk", 20, 0, "work"}}},
	{ID: "lumi", Name: T("Lumi", "露米"), What: T("a moth", "飞蛾"), Sprite: "k_lumi", Speed: 250, Wide: 6, Hover: 15, Flies: true, Col: ramp(&px.Gold, 4), Like: []string{"led", "cloth", "wool", "light", "amethyst", "topaz"}, Hate: []string{"firework"}, Bd: [2]int{9, 15}, Present: "look:moonrobe", Ask: []string{"wool", "cloth", "led", "amethyst", "candy", "tulip"},
		Day: []stay{{0, "land", "plaza", 0, -30, "stroll"}, {2, "tailor", "folk", 0, 0, "sleep"}, {12, "tailor", "folk", 0, 0, "work"}, {21, "land", "plaza", 0, -30, "stroll"}}},
	{ID: "null", Name: T("Null", "空空"), What: T("a ghost", "幽灵"), Sprite: "k_null", Speed: 170, Wide: 10, Hover: 4, Flies: true, Col: ramp(&px.Purple, 4), Like: []string{"glass", "feather", "candy", "record", "old", "ticket"}, Hate: []string{"garlic"}, Bd: [2]int{12, 31}, Present: "look:glitch", Ask: []string{"feather", "candy", "record", "popcorn", "soda", "fossil"},
		Day: []stay{{0, "arcade", "folk", 0, 0, "work"}, {3, "land", "graves", 0, 4, "stroll"}, {6, "arcade", "folk", 0, 0, "sleep"}, {10, "arcade", "folk", 0, 0, "work"}}},
	{ID: "oracle", Name: T("Oracle", "先知"), What: T("a chip", "芯片"), Sprite: "k_oracle", Speed: 1, Wide: 12, Hover: 5, Col: ramp(&px.Sea, 5), Like: []string{"chip", "coffee", "siliconbud", "prism"}, Hate: nil, Bd: [2]int{6, 23}, Present: "look:hologram", Ask: []string{"coffee"},
		Day: []stay{{0, "die", "folk", 0, 0, "work"}}},
}

func folkByID(id string) *folkDef {
	for _, d := range folkDefs {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// Folk is a neighbour who is about.
type Folk struct {
	Actor
	def     *folkDef
	rest    bool // asleep
	talking bool
	t       int
	shut    int // eyes shut for so many ticks
	home    [2]int
	greeted int
	greets  int // when he last came for a photograph
	hop     int
	n       int  // his place in the list
	staged  bool // plays a part at a feast
}

func (w *World) makeFolk() {
	w.folk = nil
	for i, d := range folkDefs {
		f := &Folk{Actor: Actor{ID: d.ID, Speed: d.Speed, Wide: d.Wide, Dir: Left}, def: d, greeted: -1, n: i}
		w.folk = append(w.folk, f)
		w.run(&f.Actor, true, f.live)
	}
}

func (w *World) folkOf(id string) *Folk {
	for _, f := range w.folk {
		if f.def.ID == id {
			return f
		}
	}
	return nil
}

// now tells where the plan of the day wants somebody.
func (f *Folk) now(w *World) stay {
	if f.def.ID != "oracle" && w.festiveNow() && w.partying == 0 {
		return w.fairPlace(f.def.ID)
	}
	if g := w.Daily["guest:"+f.def.ID]; g > 0 && w.Clock.Min()+1 >= g && w.Clock.Min() < g+100 { // he was asked
		k := 0
		for i, d := range folkDefs {
			if d == f.def {
				k = i
			}
		}
		return stay{0, "home", "guest", k%4*26 - 30, k % 3 * 2, "stroll"}
	}
	h := w.Clock.Min() / 60
	st := f.def.Day[0]
	for _, q := range f.def.Day {
		if h >= q.From {
			st = q
		}
	}
	if st.Place == "land" && w.airTo.Rain > 130 && !f.def.Flies && f.def.ID != "moss" && f.def.ID != "fern" && f.def.ID != "otto" || st.Place == "land" && w.weather() == Storm { // at home when it rains
		st = f.def.Day[0]
		if h >= 7 && h < 22 {
			st.Do = "stroll"
		}
		if st.Place == "land" {
			st = f.def.Day[1]
		}
	}
	if w.here.ID == "lake" && st.Spot == "pier" { // the same pier, seen from the side
		st.Place, st.Spot, st.DX, st.DY = "lake", "folk", 0, 0
	}
	if w.here.ID == "peak" && st.Spot == "lookout" {
		st.Place, st.Spot, st.DX, st.DY = "peak", "folk", 0, 0
	}
	if w.here.ID == "campfire" && st.Spot == "camp" {
		st.Place, st.Spot, st.DX, st.DY = "campfire", "folk", 0, 0
	}
	return st
}

func (w *World) stayPx(f *Folk, st stay) (int, int) {
	p := w.places[st.Place]
	q, ok := p.Spots[st.Spot]
	if !ok {
		q = p.Spots["in"]
		q[0] = p.W * 2 / 3
	}
	x, y := q[0]+st.DX, q[1]+st.DY
	if !f.def.Flies {
		x, y = p.Near(x, y, f.Wide)
	}
	return x, y
}

func (f *Folk) live(s *S) {
	w := s.W
	for {
		st := f.now(w)
		x, y := w.stayPx(f, st)
		fx, fy := f.Px()
		if f.Place != w.places[st.Place] || dist(fx-x, fy-y) > 90 {
			f.rest = false
			f.travel(s, st, x, y)
			f.home = [2]int{x, y}
			s.Wait(20)
			continue
		}
		f.home = [2]int{x, y}
		f.rest = st.Do == "sleep"
		switch {
		case f.talking:
			s.Wait(10)
		case f.rest:
			if f.sign == "" || f.signT == 0 {
				f.sign, f.signT = "zzz", 90
			}
			s.Wait(150 + w.rnd.N(100))
		default:
			f.pastime(s, st)
		}
	}
}

// travel brings somebody to another place; where the player can see it, on foot.
func (f *Folk) travel(s *S, st stay, x, y int) {
	w := s.W
	p := w.places[st.Place]
	seen := func(p *Place, x, y int) bool {
		return p != nil && p == w.here && (p.Side() != nil || dist(x-w.camX, y-w.camY) < 320)
	}
	fx, fy := f.Px()
	if f.Place == nil || !seen(f.Place, fx, fy) && !seen(p, x, y) {
		f.put(p, x, y)
		return
	}
	if f.Place != p && seen(f.Place, fx, fy) { // out by the door
		if q, ok := f.Place.Spots["door:"+p.ID]; ok {
			f.goTo(s, q[0], q[1])
		} else if f.Place.House != nil {
			f.goTo(s, 46, f.Place.House.Cells[0].Floorline()+14)
		} else if f.Place.Spot != nil {
			f.goTo(s, 6, fy)
		}
	}
	if f.Place != p {
		if q, ok := p.Spots["door:"+f.Place.ID]; ok && seen(p, q[0], q[1]) { // in by the door
			f.put(p, q[0], q[1])
		} else if q, ok := p.Spots["in"]; ok && p == w.here {
			f.put(p, q[0], q[1])
		} else {
			f.put(p, x, y)
			return
		}
	}
	f.goTo(s, x, y)
	fx, fy = f.Px()
	if dist(fx-x, fy-y) > 60 {
		f.put(p, x, y)
	}
}

func (f *Folk) goTo(s *S, x, y int) {
	if !f.def.Flies {
		s.Walk(x, y)
		return
	}
	for range 2000 {
		fx, fy := f.X, f.Y
		dx, dy := x<<8-fx, y<<8-fy
		d := isqrt((dx>>3)*(dx>>3)+(dy>>3)*(dy>>3)) << 3
		sp := min(f.Speed, 90+d/40)
		if d <= sp {
			f.X, f.Y = x<<8, y<<8
			return
		}
		f.X, f.Y = fx+dx*sp/d, fy+dy*sp/d
		f.face(dx, dy/2)
		f.moved = sp
		s.Wait(1)
	}
}

// pastime: what somebody does who has nothing special to do.
func (f *Folk) pastime(s *S, st stay) {
	w, r := s.W, s.W.rnd
	hx, hy := w.hero.Px()
	fx, fy := f.Px()
	if w.hero.Place == f.Place && dist(hx-fx, hy-fy) < 46 && !w.hero.Unseen {
		f.face(hx-fx, 0)
		if f.greeted != w.Clock.Day() {
			f.greeted = w.Clock.Day()
			f.emote("bang", 50)
		}
		s.Wait(50)
		return
	}
	switch k := r.N(10); {
	case k < 4:
		s.Wait(r.In(60, 200))
	case k < 5:
		f.Dir ^= 1
		if f.Dir > Left {
			f.Dir = r.N(2)
		}
		s.Wait(r.In(40, 90))
	case k < 7 && st.Do != "feast":
		n := 26
		if st.Do == "stroll" {
			n = 60
		}
		x, y := f.home[0]+r.In(-n, n), f.home[1]+r.In(-n/3, n/3)
		if f.Place.Side() != nil {
			y = f.home[1] + r.In(-2, 5)
		}
		if f.Place.Free(x, y, f.Wide) || f.def.Flies && f.Place.Side() == nil {
			f.goTo(s, x, y)
		}
		s.Wait(r.In(20, 90))
	default:
		f.habit(s, st)
		s.Wait(r.In(30, 120))
	}
}

// habit is something that only this neighbour does.
func (f *Folk) habit(s *S, st stay) {
	w, r := s.W, s.W.rnd
	x, y := f.Px()
	switch f.def.ID {
	case "moss":
		if st.Spot == "farm" { // she waters what she passes
			for _, p := range w.Plots {
				if p.In == "land" && p.Crop != "" && p.Wet <= 0 && w.Friends["moss"].P >= 20 {
					p.Wet = 700
					f.emote("heart", 60)
					w.fly(&f.Actor, "drops")
					return
				}
			}
		}
		f.emote(One(r, []string{"heart", "dots", "note"}), 60)
	case "pagu":
		f.shut = 60
		s.Wait(70)
		f.emote("query", 50)
	case "otto":
		if st.Spot == "pier" || f.Place.ID == "lake" {
			w.fly(&f.Actor, "water")
			f.emote(One(r, []string{"stars", "dots", "sweat"}), 60)
		} else {
			f.emote("note", 60)
		}
	case "bolt":
		for i := range 9 { // stuck
			f.X += (i&1*2 - 1) * 256
			s.Wait(5)
		}
		f.emote("sweat", 50)
	case "fern":
		f.emote("note", 70)
		for range 6 {
			f.shut = 7
			s.Wait(14)
		}
	case "kernel":
		if r.P(40) {
			f.rest = true
			f.emote("zzz", 90)
			s.Wait(300)
			f.rest = false
		} else {
			f.emote("dots", 50)
		}
	case "lumi":
		for i := range 90 {
			f.X, f.Y = x<<8+px.Sin(i*3)*10>>6, y<<8+(px.Sin(i*3+64)-16384)*4>>6
			f.moved = 100
			s.Wait(1)
		}
		w.fly(&f.Actor, "spark")
	case "null":
		for f.Ghostly = 200; f.Ghostly > 30; f.Ghostly -= 6 {
			s.Wait(2)
		}
		s.Wait(40)
		for ; f.Ghostly < 200; f.Ghostly += 6 {
			s.Wait(2)
		}
	default:
		f.emote(One(r, []string{"note", "dots", "stars"}), 60)
	}
}

func (f *Folk) emote(sign string, n int) { f.sign, f.signT = sign, n }

func (f *Folk) tick(w *World) {
	f.moved = 0
	f.t++
	if f.shut > 0 {
		f.shut--
	}
	if f.signT > 0 {
		f.signT--
	}
	if f.bubbleT > 0 {
		f.bubbleT--
	}
	if f.talking {
		hx, _ := w.hero.Px()
		f.Dir = Right
		if hx < f.X>>8 {
			f.Dir = Left
		}
		return
	}
	f.script.Step()
	if f.def.ID == "null" && f.Ghostly == 0 {
		f.Ghostly = 200
	}
}

// Draw puts a neighbour into the picture.
func (f *Folk) Draw(v *View) {
	x, y := f.Px()
	d := f.def
	s := px.Get(d.Sprite)
	k := 0
	z := d.Hover
	switch {
	case f.moved > 0 && d.Walk != "":
		s = px.Get(d.Walk)
		k = f.t / 6
		if d.Flies {
			z += 10
		}
	case f.rest && d.Rest != "":
		s = px.Get(d.Rest)
	case f.rest || f.shut > 0:
		k = 1
	case d.ID == "lumi":
		k = f.t / 5
	case d.ID == "oracle":
		k = b2i(f.t%240 < 9)
	case f.t%190 < 7 && (d.ID == "hoot"):
		k = 1
	}
	z += f.Z
	if f.moved > 0 && d.Hops > 0 {
		z += abs(px.Sin(f.t*5)) * d.Hops >> 14
	} else if f.moved > 0 && !d.Flies && d.ID != "moss" && d.ID != "bolt" {
		z += f.t / 7 & 1
	}
	if d.Hover > 0 {
		z += px.Sin(f.t*2) * 2 >> 14
	}
	if f.rest && d.Flies {
		z = 0
	}
	z += f.hop
	p := s.F[k%len(s.F)]
	flip := f.Dir == Left
	v.Blot(x, y-1, max(3, p.W/2-3-z/4), 1, 50)
	v.Body(p, x, y-z, y, px.Opt{Flip: flip, Alpha: f.Ghostly, Lit: 112})
	if n := len(v.hats); n > 0 && !f.rest {
		v.hat(s, v.hats[f.n%n], x, y-z, px.Opt{Flip: flip, Alpha: f.Ghostly})
	}
	if f.Ghostly == 0 {
		v.Shadow(p, x, y, z, 6, flip)
	}
	if v.air.Rain > 22 && f.Place.House == nil && !f.rest && !d.Flies && d.ID != "moss" && d.ID != "fern" && d.ID != "otto" { // they do not mind a little rain
		m := umbrellas[hash(len(d.ID), int(d.ID[0]), 5)%len(umbrellas)]
		v.Put(px.Get("t_umbrella").F[0], x+3, y-z-p.AY+5, px.Opt{Map: m, Lit: 112})
	}
	if d.ID == "lumi" && !f.rest {
		v.Light(Glow{X: x, Y: y + 4, R: 46, Col: px.RGB(255, 224, 150), A: 90, H: z + 5}, false, nil)
	}
	if f.signT > 0 && f.sign != "" {
		v.Sign(f.sign, x, y-z-p.AY-1, f.signT)
	}
}

var umbrellas = []*px.Map{px.Swap(px.Red, px.Blue), px.Swap(px.Red, px.Green), px.Swap(px.Red, px.Gold), px.Swap(px.Red, px.Purple)}

// Sign draws a small sign over a head.
func (v *View) Sign(name string, x, y, left int) {
	if !px.Has("x_" + name) {
		return
	}
	p := px.Get("x_" + name).At(v.T)
	q := *p
	q.AX, q.AY = p.W/2, p.H
	v.Put(&q, x, y-min(3, left/4), px.Opt{Lit: 220})
}
