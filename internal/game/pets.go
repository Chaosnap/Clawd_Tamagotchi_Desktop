package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// species is a kind of animal that lives with him.
type species struct {
	ID    string
	Name  Tx
	Icons []string // one for every colour of coat
	Home  string   // barn, coop or home
	Price int
	Give  string
	Every int  // days between two products
	Hand  bool // has to be milked or shorn
	Speed int
	Wide  int
	Note  Tx
}

var speciesList = []*species{
	{"chicken", T("Chicken", "母鸡"), []string{"chicken", "chicken_brown", "chicken_black", "chicken_gold"}, "coop", 80, "egg", 1, false, 90, 8, T("Lays an egg a day and tells everybody.", "每天一个蛋，每天都要广播。")},
	{"duck", T("Duck", "鸭子"), []string{"duck_white", "duck"}, "coop", 120, "duckegg", 2, false, 80, 8, T("Walks like it owns a harbour.", "走起路来像拥有一座港口。")},
	{"cow", T("Cow", "奶牛"), []string{"cow", "cow_brown"}, "barn", 420, "milk", 1, true, 60, 18, T("Thinks four times before it answers.", "回答之前要想四遍。")},
	{"goat", T("Goat", "山羊"), []string{"goat"}, "barn", 360, "yogurt", 2, true, 100, 12, T("Has read the fence and disagrees.", "看过围栏了，不同意。")},
	{"sheep", T("Sheep", "绵羊"), []string{"sheep"}, "barn", 380, "wool", 3, true, 66, 14, T("A cloud with opinions about grass.", "一朵对草有看法的云。")},
	{"pig", T("Pig", "小猪"), []string{"pig"}, "barn", 300, "mushroom_brown", 1, false, 80, 12, T("Finds what you were not looking for.", "专门找到你没在找的东西。")},
	{"dog", T("Dog", "小狗"), []string{"dog"}, "home", 0, "", 0, false, 330, 10, T("Main thread: you.", "主线程：你。")},
	{"cat", T("Cat", "黑猫"), []string{"cat_black"}, "home", 0, "", 0, false, 240, 10, T("Runs as root.", "拥有最高权限。")},
}

func speciesOf(id string) *species {
	for _, s := range speciesList {
		if s.ID == id {
			return s
		}
	}
	return speciesList[0]
}

// Animal is what is saved about one of them.
type Animal struct {
	Kind string
	Name string
	Coat int
	Born int // day
	Love int // 0..1000
	Fed  int // day of the last meal
	Got  int // day of the last product
	Pat  int // day when it was stroked
	Gift int // 0..5: how good its products are
	X, Y int
	In   string
}

func (a *Animal) grown(day int) bool { return day-a.Born >= 3 }

var petNames = [][2]string{{"Byte", "比特"}, {"Pixel", "像素"}, {"Mochi", "麻薯"}, {"Bean", "豆豆"}, {"Noodle", "面条"}, {"Biscuit", "饼干"}, {"Cache", "缓存"}, {"Cloud", "云朵"}, {"Pepper", "胡椒"}, {"Tofu", "豆腐"}, {"Bug", "小虫"}, {"Patch", "补丁"}, {"Daisy", "雏菊"}, {"Loop", "圈圈"}, {"Sudo", "速多"}, {"Honey", "蜜糖"}, {"Dot", "点点"}, {"Plum", "梅子"}, {"Echo", "回声"}, {"Taro", "芋头"}}

// Pet is one of them, walking about.
type Pet struct {
	Actor
	An     *Animal
	def    *species
	t      int
	wait   int // stands still, because he is with it
	graze  int
	follow bool
}

func (w *World) makePets() {
	w.pets = nil
	for _, a := range w.Animals {
		w.addPet(a)
	}
}

func (w *World) addPet(a *Animal) *Pet {
	d := speciesOf(a.Kind)
	p := &Pet{Actor: Actor{ID: a.Kind, Speed: d.Speed, Wide: d.Wide, Dir: Right}, An: a, def: d}
	place, x, y := p.where(w)
	q := w.places[place]
	if a.In == place && a.X > 0 {
		x, y = a.X, a.Y
	}
	x, y = q.Near(x, y, p.Wide)
	p.put(q, x, y)
	w.pets = append(w.pets, p)
	w.run(&p.Actor, true, p.live)
	return p
}

// newAnimal brings one into the house.
func (w *World) newAnimal(kind string, gift int) *Animal {
	d := speciesOf(kind)
	n := petNames[(w.Seed+len(w.Animals)*7+w.Clock.Day())%len(petNames)]
	a := &Animal{Kind: kind, Name: pick(n[0], n[1]), Coat: w.rnd.N(max(1, len(d.Icons)-b2i(kind == "chicken"))), Born: w.Clock.Day() - 3, Fed: w.Clock.Day(), Got: w.Clock.Day(), Gift: gift, Love: 200}
	w.Animals = append(w.Animals, a)
	w.addPet(a)
	return a
}

// where says at which place and round which point it lives at the moment.
func (p *Pet) where(w *World) (string, int, int) {
	min := w.Clock.Min()
	day := min > 400 && min < 1130 && !w.wetNow()
	switch {
	case p.def.Home == "home":
		if day && p.An.Kind == "cat" {
			q := w.land.Spots["home"]
			return "land", q[0] - 60, q[1] + 8
		}
		return "home", 230, 208 + 14
	case day:
		q := w.land.Spots["pasture"]
		return "land", q[0] + 20, q[1] + 40
	}
	c := w.places[p.def.Home].House.Cells[0]
	return p.def.Home, c.X + c.W/2, c.Floorline() + 14
}

func (p *Pet) live(s *S) {
	w, r := s.W, s.W.rnd
	for {
		place, x, y := p.where(w)
		q := w.places[place]
		if p.An.Kind == "dog" && p.follow {
			p.chase(s)
			continue
		}
		if p.Place != q {
			p.moveTo(s, q, x, y)
			continue
		}
		min := w.Clock.Min()
		switch {
		case w.airTo.Storm > 60 && p.An.Kind != "duck" && r.P(60): // thunder is a very large dog
			p.sign, p.signT = "sweat", 80
			s.Wait(60 + r.N(100))
		case min > 1260 || min < 330:
			p.sign, p.signT = "zzz", 90
			s.Wait(200 + r.N(100))
		case r.P(50):
			p.graze = r.In(50, 160)
			s.Wait(p.graze + 20)
		default:
			nx, ny := x+r.In(-90, 90), y+r.In(-36, 44)
			if q.House != nil {
				nx, ny = x+r.In(-80, 80), y+r.In(-4, 4)
			}
			if q.Free(nx, ny, p.Wide) {
				s.Walk(nx, ny)
			}
			s.Wait(r.In(20, 90))
		}
	}
}

// chase: the dog comes along.
func (p *Pet) chase(s *S) {
	w := s.W
	h := w.hero
	if p.Place != h.Place {
		x, y := h.Px()
		x, y = h.Place.Near(x-14, y, p.Wide)
		p.put(h.Place, x, y)
	}
	x, y := h.Px()
	px0, py0 := p.Px()
	if d := dist(x-px0, y-py0); d > 200 {
		x, y = h.Place.Near(x-16, y, p.Wide)
		p.put(h.Place, x, y)
	} else if d > 34 {
		k := 22
		if px0 < x {
			k = -22
		}
		for i := 0; i < 40 && !p.toward(x+k, y+1, max(p.Speed, h.moved)); i++ {
			s.Wait(1)
		}
	}
	s.Wait(6)
}

// moveTo changes the place: where the player can see it, through the door.
func (p *Pet) moveTo(s *S, q *Place, x, y int) {
	w := s.W
	if p.Place == w.here && p.Place != nil {
		if d, ok := p.Place.Spots["door:"+q.ID]; ok {
			s.Walk(d[0], d[1])
		} else if p.Place.House != nil {
			s.Walk(48, p.Place.House.Cells[0].Floorline()+14)
		}
	}
	if d, ok := q.Spots["door:"+p.Place.ID]; ok && q == w.here {
		x, y = d[0], d[1]
	} else if d, ok := q.Spots["in"]; ok && q == w.here {
		x, y = d[0], d[1]
	}
	x, y = q.Near(x, y, p.Wide)
	p.put(q, x, y)
	s.Wait(10 + w.rnd.N(60))
}

func (p *Pet) tick(w *World) {
	p.moved = 0
	p.t++
	if p.signT > 0 {
		p.signT--
	}
	if p.graze > 0 {
		p.graze--
	}
	if p.wait > 0 {
		p.wait--
		hx, _ := w.hero.Px()
		p.Dir = Right
		if hx < p.X>>8 {
			p.Dir = Left
		}
		return
	}
	p.script.Step()
}

// hint is what the player reads beside it.
func (p *Pet) hint(w *World) string {
	day := w.Clock.Day()
	if p.ready(day) {
		if p.An.Kind == "sheep" {
			return pick("Shear ", "剪毛：") + p.An.Name
		}
		return pick("Milk ", "挤奶：") + p.An.Name
	}
	return pick("Stroke ", "摸摸") + p.An.Name
}

func (p *Pet) ready(day int) bool {
	a, d := p.An, p.def
	return d.Hand && a.grown(day) && a.Fed >= day-1 && day-a.Got >= d.Every
}

// care: he strokes it, milks it or shears it.
func (w *World) care(s *S, p *Pet) {
	a, d := p.An, p.def
	day := w.Clock.Day()
	p.wait = 400
	defer func() { p.wait = 20 }()
	if p.ready(day) {
		if a.Kind == "sheep" {
			s.Loop("scratch", 90)
			w.fly(s.A, "steam")
		} else {
			s.Loop("milk", 120)
		}
		if p.ready(day) {
			a.Got = day
			w.give(d.Give, 1+b2i(w.rnd.P(a.Love/18)), clamp(a.Gift+a.Love/400, 0, 5))
			w.train(Farming, 3)
			a.Love = min(1000, a.Love+15)
		}
	}
	s.A.set = "pet"
	s.Wait(26)
	w.g.Sound(voiceOf(a.Kind))
	p.sign, p.signT = "heart", 70
	s.Wait(44)
	s.A.set = ""
	if a.Pat != day {
		a.Pat = day
		a.Love = min(1000, a.Love+45)
		w.feel(0, 0, 30)
		w.stat("stroked")
	}
	if a.Kind == "dog" && w.steered() {
		p.follow = !p.follow
		if p.follow {
			w.g.Toast("", a.Name+pick(" comes along", "跟着你走"))
		} else {
			w.g.Toast("", a.Name+pick(" stays here", "留在这里"))
		}
	}
}

func voiceOf(kind string) string {
	switch kind {
	case "cat", "dog", "cow", "duck", "pig", "chicken":
		return kind
	case "goat", "sheep":
		return "sheep"
	}
	return "pet"
}

// Draw puts it into the picture; it hops along because it has only one picture.
func (p *Pet) Draw(v *View) {
	a := p.An
	name := p.def.Icons[clamp(a.Coat, 0, len(p.def.Icons)-1)]
	x, y := p.Px()
	o := px.Opt{Flip: p.Dir == Left, Lit: 100}
	young := v.day-a.Born < 3
	if young && a.Kind == "chicken" {
		name = "chick"
	}
	f := px.Get("i_" + name).F[0]
	q := *f
	q.AX, q.AY = f.W/2, f.H
	if young && a.Kind != "chicken" {
		o.W, o.H = f.W*2/3, f.H*2/3
	}
	z := 0
	if p.moved > 0 {
		z = p.t / 7 & 1
	}
	asleep := p.sign == "zzz" && p.signT > 0
	if asleep || p.graze > 0 && p.t/20&1 == 0 { // lies down, or bends to the grass
		if o.W == 0 {
			o.W, o.H = f.W, f.H
		}
		o.H--
	}
	v.Blot(x, y-1, max(3, f.W/2-2), 1, 50)
	v.Body(&q, x, y-z, y, o)
	v.Shadow(&q, x, y, z, 5, o.Flip)
	if p.signT > 0 {
		v.Sign(p.sign, x+4, y-f.H-2, p.signT)
	}
}

// ---- days of the farm

// petMinutes: they eat, on the meadow or from the trough.
func (w *World) petMinutes(n int) {
	min, day := w.Clock.Min(), w.Clock.Day()
	if min < 420 || min > 1200 {
		return
	}
	for _, a := range w.Animals {
		if a.Fed == day {
			continue
		}
		d := speciesOf(a.Kind)
		switch {
		case d.Home == "home":
			a.Fed = day // eats from his plate
		case w.season() != 3 && !w.wetNow() && min > 660:
			a.Fed = day
		case w.Flags["hay"] > 0:
			w.Flags["hay"]--
			a.Fed = day
		}
	}
}

// roomFor tells how many more animals fit into a stable.
func (w *World) roomFor(home string) int {
	n := 6 + 4*w.Flags["big:"+home]
	for _, a := range w.Animals {
		if speciesOf(a.Kind).Home == home {
			n--
		}
	}
	return n
}

// petDawn: eggs in the straw, now and then a young one.
func (w *World) petDawn() {
	r, day := w.rnd, w.Clock.Day()
	for _, a := range w.Animals {
		d := speciesOf(a.Kind)
		if a.Fed < day-1 {
			a.Love = max(0, a.Love-60)
			continue
		}
		a.Love = min(1000, a.Love+8)
		if !a.grown(day) || d.Hand || d.Give == "" || day-a.Got < d.Every {
			if d.Home == "home" && r.P(9) { // brings something
				w.Drops = append(w.Drops, Drop{ID: One(r, []string{"feather", "acorn", "boot", "bottle", "wool", "ticket", "pinecone"}), Place: "home", X: 70 + r.N(60), Y: 208 + 14})
			}
			continue
		}
		a.Got = day
		id, q := d.Give, clamp(a.Gift+a.Love/400, 0, 5)
		if a.Kind == "chicken" && a.Coat == 3 && r.P(30) {
			id = "goldegg"
		}
		if d.Home == "coop" {
			c := w.places["coop"].House.Cells[0]
			w.Drops = append(w.Drops, Drop{ID: id, Place: "coop", X: c.X + 30 + r.N(c.W-60), Y: c.Floorline() + 10 + r.N(8), Q: q})
		} else {
			p := w.land.Spots["pasture"]
			x, y := w.land.Near(p[0]+r.In(-40, 80), p[1]+r.In(0, 80), 12)
			w.Drops = append(w.Drops, Drop{ID: id, Place: "land", X: x, Y: y, Q: q})
		}
	}
	for _, d := range speciesList {
		if d.Home == "home" || w.roomFor(d.Home) <= 0 {
			continue
		}
		var l []*Animal
		for _, a := range w.Animals {
			if a.Kind == d.ID && a.grown(day) && a.Love > 480 {
				l = append(l, a)
			}
		}
		if len(l) >= 2 && r.P(9) {
			a, b := l[0], l[1]
			c := w.newAnimal(d.ID, clamp(max(a.Gift, b.Gift)+r.In(-1, 1), 0, 5))
			c.Born, c.Coat = day, One(r, []*Animal{a, b}).Coat
			if d.ID == "chicken" && r.P(5) {
				c.Coat = 3
			}
			w.note(T("A small "+strings.ToLower(d.Name.En)+" this morning. "+c.Name+" already has opinions.", "今天早上多了一只小"+d.Name.Zh+"。"+c.Name+"已经有自己的看法了。"), "")
		}
	}
	if w.Flags["dog"] == 0 && w.Count["min"] > 4*1440 && r.P(40) { // somebody sits before the door
		w.Flags["dog"] = 1
		a := w.newAnimal("dog", 0)
		w.Mail = append(w.Mail, Letter{From: "", Day: day, Text: T("(a paw print, and nothing else)", "（一个爪印，没有别的）")})
		w.note(T("There was a dog at the door. Now there is a dog in the house. His name is "+a.Name+".", "门口有一只小狗。现在屋里有一只小狗了，它叫"+a.Name+"。"), "")
	}
	if w.Flags["cat"] == 0 && w.Count["min"] > 9*1440 && r.P(30) {
		w.Flags["cat"] = 1
		a := w.newAnimal("cat", 0)
		w.note(T("A black cat looked at the house, the bed and me, in this order. It stays. It is called "+a.Name+".", "一只黑猫先看了看房子，再看了看床，最后看了看我。它决定留下，它叫"+a.Name+"。"), "")
	}
}
