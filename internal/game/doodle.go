package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What he paints when nobody paints with him: a handful of subjects and a great deal of confidence. And what becomes of pictures: they
// hang at home, or on the wall of somebody else.

type doodle struct {
	p []uint8
	r *Rand
	w *World
}

func (d *doodle) rect(x, y, w, h int, k uint8) {
	for j := max(y, 0); j < min(y+h, ptH); j++ {
		for i := max(x, 0); i < min(x+w, ptW); i++ {
			d.p[j*ptW+i] = k
		}
	}
}

func (d *doodle) disc(x, y, rx, ry int, k uint8) {
	round(x-rx, y-ry, x+rx, y+ry, true, func(x, y int) {
		if onCanvas(x, y) {
			d.p[y*ptW+x] = k
		}
	})
}

// hill: ground whose edge goes up and down; its top is at x.
func (d *doodle) hill(x, y, high, wide int, k uint8) {
	for i := range ptW {
		e := y - (px.Cos((i-x)*128/wide)*high)>>14
		d.rect(i, e, 1, ptH-e, k)
	}
}

func (d *doodle) stamp(q *px.Pic, x, y, n int) {
	if n > 1 {
		q = blown(q, n)
	}
	stampOn(d.p, q, x, y, false)
}

// me: himself as he sees himself. x is the middle, y the ground.
func (d *doodle) me(x, y, n int) {
	k := px.Crab[3]
	d.rect(x-6*n, y-9*n, 12*n, 6*n, k)
	d.rect(x-8*n, y-7*n, 2*n, 2*n, k)
	d.rect(x+6*n, y-7*n, 2*n, 2*n, k)
	for _, i := range [4]int{-5, -3, 2, 4} {
		d.rect(x+i*n, y-3*n, n, 3*n, k)
	}
	d.rect(x-4*n, y-7*n, n, 2*n, px.Ink[0])
	d.rect(x+3*n, y-7*n, n, 2*n, px.Ink[0])
}

// sky of an hour and a weather, with everything that hangs in it.
func (d *doodle) sky(h int, q Weather, end int) {
	wet := q == Rain || q == Storm
	l := [3]uint8{px.Blue[6], px.Blue[7], px.Blue[7]}
	night := h < 5 || h >= 20
	switch {
	case night:
		l = [3]uint8{px.Blue[1], px.Blue[1], px.Purple[0]}
	case wet:
		l = [3]uint8{px.Grey[3], px.Grey[5], px.Grey[5]}
	case q == Snow || q == Fog:
		l = [3]uint8{px.Grey[5], px.Blue[7], px.Grey[7]}
	case h < 8:
		l = [3]uint8{px.Blue[7], px.Pink[4], px.Gold[5]}
	case h >= 17:
		l = [3]uint8{px.Purple[4], px.Crab[6], px.Orange[3]}
	}
	for i, k := range l {
		d.rect(0, i*end/3, ptW, end, k)
	}
	x := d.r.In(8, ptW-9)
	switch {
	case night:
		for range 16 {
			d.rect(d.r.N(ptW), d.r.N(end), 1, 1, px.Gold[5])
		}
		if !wet {
			d.disc(x, 8, 5, 5, px.Gold[5])
			d.disc(x+3, 7, 4, 4, px.Blue[1])
		}
	case wet || q == Snow || q == Fog:
	case h >= 17 || h < 8:
		d.disc(x, end-4, 7, 7, px.Red[5])
	default:
		d.disc(x, 8, 5, 5, px.Gold[4])
		for range 2 {
			a, b := d.r.N(ptW), d.r.In(4, end/2+2)
			d.disc(a, b, 7, 2, px.Grey[7])
			d.disc(a+3, b-2, 3, 2, px.Grey[7])
		}
	}
}

// fall: rain or snow over everything.
func (d *doodle) fall(q Weather) (n int) {
	for range 46 {
		x, y := d.r.N(ptW), d.r.N(ptH)
		if q == Snow {
			d.rect(x, y, 1, 1, px.Grey[7])
		} else {
			d.rect(x, y, 1, 3, px.Blue[4])
		}
		n++
	}
	return
}

// doodle paints something: what it is depends on the hour, on the weather, and on what is on his mind.
func (w *World) doodle(r *Rand, day, h int, q Weather) (p []uint8, name Tx) {
	d := &doodle{p: blank(), r: r, w: w}
	night, wet := h < 5 || h >= 20, q == Rain || q == Storm || q == Snow
	var met []*folkDef
	for _, f := range folkDefs {
		if k := w.Friends[f.ID]; k != nil && k.Met {
			met = append(met, f)
		}
	}
	type subject struct {
		odds int
		do   func() Tx
	}
	flat := func() {
		d.rect(0, 0, ptW, ptH, One(r, []uint8{px.Sea[6], px.Gold[5], px.Pink[4], px.Blue[7], px.Green[6], px.Grey[7]}))
	}
	l := []subject{
		{10, func() Tx {
			flat()
			d.rect(0, 36, ptW, 8, One(r, []uint8{px.Green[3], px.Wood[4], px.Blue[4]}))
			d.me(r.In(27, 37), 39, 3)
			n := w.stat("selves")
			if n == 1 {
				return T("Self-portrait", "自画像")
			}
			return One(r, []Tx{T("Self-portrait no. "+num(n), "自画像，第 "+num(n)+" 次"), T("Self-portrait. Taller this time.", "自画像，这次高一点"), T("Myself, looking at me", "看着我的我")})
		}},
		{8, func() Tx {
			d.sky(h, q, 30)
			d.hill(r.In(10, 54), 30, 3, 40, px.Green[3])
			x := r.In(14, 34)
			wall, light := px.Wood[8], px.Blue[4]
			if night || h >= 17 {
				wall, light = px.Wood[6], px.Gold[4]
			}
			d.rect(x+15, 7, 4, 10, px.Wood[2])
			for i := range 9 {
				d.rect(x+9-i-2, 10+i, 2*i+6, 1, px.Red[3])
			}
			d.rect(x, 19, 22, 16, wall)
			d.rect(x+4, 25, 5, 10, px.Wood[2])
			d.rect(x+13, 23, 5, 5, light)
			d.disc(x+20, 4, 2, 1, px.Grey[5])
			if wet {
				d.fall(q)
				return T("Our house, getting a wash", "我们家在洗澡")
			} else if night {
				return T("Our house. I am inside.", "我们家，我在里面")
			} else if h >= 17 {
				return T("Our house, with the light on", "亮着灯的家")
			}
			return T("Our house. The chimney is straighter in real life.", "我们家，烟囱其实是直的")
		}},
		{10 * b2i(len(met) > 0), func() Tx {
			f := met[r.N(len(met))]
			flat()
			d.rect(0, 34, ptW, 10, One(r, []uint8{px.Green[3], px.Wood[4], px.Grey[5]}))
			s := px.Get(f.Sprite).F[0]
			n := 2
			if s.H*2 > 38 {
				n = 1
			}
			d.stamp(s, 32, 38-s.H*n/2, n)
			switch f.ID {
			case "moss":
				return T("Moss, holding still. That was easy.", "小苔，没有动。它很擅长")
			case "pip":
				return T("Pip, from memory", "皮皮，凭记忆画的")
			case "kernel":
				return T("Kernel. It left halfway through.", "内核，画到一半它走了")
			case "null":
				return T("Null (please look closely)", "空空（请仔细看）")
			case "hoot":
				return T("Hoot, reading over my shoulder", "胡特，在我背后看我画")
			}
			return One(r, []Tx{T(f.Name.En+", with patience", f.Name.Zh+"，很有耐心"), T(f.Name.En+", almost", f.Name.Zh+"，差不多像"), T("For "+f.Name.En+", some day", "想送给"+f.Name.Zh+"的")})
		}},
		{8, func() Tx {
			d.sky(h, q, 24)
			for i := range 5 {
				d.rect(0, 22+i*5, ptW, 5, []uint8{px.Sea[4], px.Blue[4], px.Blue[3], px.Blue[3], px.Blue[1]}[i])
			}
			for range 9 {
				d.rect(r.N(60), r.In(24, 42), r.In(3, 8), 1, px.Blue[7])
			}
			if r.P(40) {
				d.stamp(px.Get("z_whale").F[0], r.In(24, 40), 29, 1)
				return T("The whale said it was not there", "鲸鱼说它没来过")
			}
			d.stamp(px.Get("y_palmboat").F[0], r.In(14, 50), 21, 1)
			return One(r, []Tx{T("The sea. It did not come to look.", "海。海没有来看"), T("The sea, abridged", "海，节选"), T("There is more of it on the right", "右边还有好多")})
		}},
		{16 * b2i(wet), func() Tx {
			d.sky(h, q, 34)
			d.rect(0, 34, ptW, 10, [2]uint8{px.Green[2], px.Grey[7]}[b2i(q == Snow)])
			if q == Snow {
				d.stamp(px.Get("y_snowman").F[0], r.In(16, 48), 28, 1)
				d.fall(q)
				return One(r, []Tx{T("Snow (the white part)", "雪（白的那些）"), T("He held still for hours", "它站了好几个小时没动")})
			}
			d.me(r.In(18, 46), 38, 1)
			n := d.fall(q)
			return One(r, []Tx{T("Rain, "+num(n)+" drops", "雨，共 "+num(n)+" 滴"), T("Wet, but voluntarily", "湿了，自愿的")})
		}},
		{14 * b2i(night && !wet), func() Tx {
			d.sky(h, q, 36)
			d.hill(r.In(16, 48), 36, 5, 44, px.Ink[3])
			d.me(r.In(20, 44), 33, 1)
			return One(r, []Tx{T("Night, painted with the light off", "夜，关着灯画的"), T("All the stars I could reach", "够得着的星星都在这儿了")})
		}},
		{7, func() Tx {
			flat()
			d.rect(0, 28, ptW, 16, px.Wood[4])
			d.disc(32, 34, 20, 6, px.Grey[7])
			s, _ := picOf(Dishes[r.N(len(Dishes))].ID)
			d.stamp(s, 32, 27, 2)
			return One(r, []Tx{T("Supper (imagined)", "晚饭（想象图）"), T("Still life. It did not stay long.", "静物。静了没多久")})
		}},
		{6, func() Tx {
			d.rect(0, 0, ptW, ptH, px.Blue[3])
			k := One(r, []uint8{px.Gold[3], px.Grey[5], px.Red[5], px.Sea[4]})
			d.disc(30, 22, 21, 12, k)
			for i := range 11 {
				d.rect(50+i, 22-i, 1, 2*i+1, k)
			}
			d.disc(18, 19, 3, 3, px.Grey[7])
			d.rect(17, 18, 2, 3, px.Ink[0])
			for i := range 3 {
				d.rect(6+i*3, 9-i*2, 2, 2, px.Blue[7])
			}
			return One(r, []Tx{T("The one that got away, actual size", "跑掉的那条，原大"), T("It was even larger", "其实比这还大")})
		}},
		{7, func() Tx {
			flat()
			a := One(r, []uint8{px.Pink[3], px.Red[5], px.Purple[4], px.Gold[4], px.Orange[3]})
			d.rect(31, 18, 3, 20, px.Green[2])
			d.disc(24, 30, 6, 2, px.Green[3])
			d.disc(41, 27, 6, 2, px.Green[3])
			for i := range 6 {
				d.disc(32+(px.Cos(i*43)*8)>>14, 14+(px.Sin(i*43)*8)>>14, 5, 5, a)
			}
			d.disc(32, 14, 4, 4, px.Gold[2])
			d.rect(23, 36, 19, 8, px.Crab[2])
			return One(r, []Tx{T("A flower that did not mind", "一朵不怕看的花"), T("Smells of paint", "闻起来是颜料味")})
		}},
		{5, func() Tx {
			flat()
			d.stamp(px.Get(One(r, []string{"i_beetle", "i_ladybug", "i_moth", "i_stagbeetle"})).F[0], 32, 22, 2)
			return One(r, []Tx{T("A bug, kept as evidence", "虫子，留作证据"), T("Large insect, frightened", "受惊的大虫子")})
		}},
		{6, func() Tx {
			flat()
			for range r.In(5, 9) {
				k := paints[r.N(9)*5+r.In(1, 4)]
				if x, y, a, b := r.N(56), r.N(36), r.In(4, 18), r.In(4, 14); r.P(60) {
					d.rect(x, y, a, b, k)
				} else {
					d.disc(x, y, b/2+1, b/2+1, k)
				}
			}
			d.rect(r.N(50), r.N(34), 10, 7, px.Crab[3])
			return One(r, []Tx{T("Composition with orange", "有橙色的构图"), T("I do not know either", "我也不知道"), T("Found on the floor of the studio", "画室地板上发现的"), T("The feeling before lunch", "午饭前的心情")})
		}},
	}
	sum := 0
	for _, s := range l {
		sum += s.odds
	}
	n := r.N(sum)
	for _, s := range l {
		if n -= s.odds; n < 0 {
			return d.p, s.do()
		}
	}
	return d.p, T("Untitled", "无题")
}

// paintsHimself adds a picture of his own: one in two days, and not more than forty altogether. It gives the name.
func (w *World) paintsHimself(r *Rand, day, h int, q Weather) Tx {
	n := 0
	for i := range w.Pictures {
		if k := &w.Pictures[i]; k.Own {
			if n++; day-k.Day < 2 {
				return Tx{}
			}
		}
	}
	if n >= 40 {
		return Tx{}
	}
	p, name := w.doodle(r, day, h, q)
	w.Pictures = append(w.Pictures, Painting{Name: name.String(), Day: day, Star: clamp(r.In(0, 2)+w.rank(Painter)/4, 1, 3), P: p, Own: true})
	w.Store["painting:"+num(len(w.Pictures)-1)] = 1
	return name
}

// works counts the pictures that the player has painted.
func (w *World) works() (n int) {
	for i := range w.Pictures {
		n += b2i(!w.Pictures[i].Own)
	}
	return
}

// ---- on the wall of somebody else

type nail struct {
	House string
	X, Y  int // from the corner of the room and from its floor
}

var nails = map[string]nail{"moss": {"moss", 179, 32}, "pagu": {"shop", 188, 33}, "pip": {"post", 142, 32}, "otto": {"otto", 34, 34}, "hoot": {"library", 248, 32},
	"bolt": {"workshop", 146, 32}, "fern": {"herbs", 178, 32}, "kernel": {"teahouse", 64, 32}, "lumi": {"tailor", 194, 32}, "null": {"arcade", 283, 32}}

// hang puts up what somebody has got from him.
func (w *World) hang(who string) {
	q, n := nails[who], w.Flags["hung:"+who]
	p := w.places[q.House]
	if p == nil || p.House == nil || n < 1 || n > len(w.Pictures) {
		return
	}
	for _, t := range p.Things {
		if t.Piece != nil && strings.HasPrefix(t.Piece.ID, "painting:") {
			p.Remove(t)
			break
		}
	}
	p.stand(p.House.Cells[0], &Piece{ID: "painting:" + num(n-1), X: q.X, Y: q.Y})
	p.Sort()
}

// bestow gives a picture away: it is taken off the walls at home and hangs in another house from now on.
func (w *World) bestow(n int, who string, k int) {
	id, home := "painting:"+num(n), false
	w.Pictures[n].For = who
	delete(w.Store, id)
	for _, r := range w.Rooms {
		for i := len(r.Pieces) - 1; i >= 0; i-- {
			if r.Pieces[i].ID == id {
				r.Pieces = slices.Delete(r.Pieces, i, i+1)
				home = true
			}
		}
	}
	if home {
		w.rebuildHome()
	}
	w.Flags["hung:"+who] = n + 1
	w.hang(who)
	w.Daily["paint:"+who] = 1
	if f := w.folkOf(who); f != nil {
		w.befriend(f, k)
	}
}

// hangsAtHome tells whether a piece stands or hangs in one of his rooms.
func (w *World) hangsAtHome(id string) bool {
	for _, r := range w.Rooms {
		if slices.ContainsFunc(r.Pieces, func(q *Piece) bool { return q.ID == id }) {
			return true
		}
	}
	return false
}

// ---- who gets it?

// among is a window with everybody he knows. It gives the one that was chosen; say tells what is written below.
func (g *Game) among(q Screen, key, title string, t int, on bool, say func(d *folkDef) (text string, heart bool)) (who *folkDef) {
	w, u, c := g.W, &g.ui, g.C
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(t*16, 90))
	const x, y, wd, ht = 150, 92, 340, 172
	g.Window(x, y, wd, ht, title, 0)
	u.begin(key, on)
	i, said := 0, ""
	for _, d := range folkDefs {
		if f := w.Friends[d.ID]; f == nil || !f.Met {
			continue
		}
		bx, by := x+16+i%6*52, y+36+i/6*52
		i++
		text, heart := say(d)
		hot, hit := u.Area("to"+d.ID, bx, by, 48, 48)
		u.own()
		fill := px.Wood[7]
		if hot {
			fill, said = px.Gold[5], text
		}
		g.block(bx, by, 48, 48, fill, 1)
		g.face(d, bx+24, by+42, 2, true)
		if heart {
			g.sprite("j_heart", bx+40, by+8, px.Opt{})
		}
		if hit {
			who = d
		}
	}
	if i == 0 {
		g.para(x+20, y+50, wd-40, pick("He does not know anybody yet. Go and say hello first.", "还不认识谁呢。先去打个招呼吧。"), cDim)
	}
	px.Text12.Center(c, x, y+ht-28, wd, said, cInk)
	u.end()
	if on && who == nil && g.Top() == q && (g.In.Press(KB) || g.In.Press(KMenu)) {
		g.Pop()
		g.Sound("back")
	}
	return
}

// handing asks who gets a painting.
type handing struct{ n, t int }

// Over leaves what is below visible.
func (q *handing) Over() {}

var paintThanks = map[string]Tx{
	"moss": T("It is still a little wet. So am I. We shall get on.", "画还有点湿，我也是。我们会处得来的。"), "pagu": T("An original! I shall tell everybody that I knew you before.", "真迹！以后我要跟人说，你没出名的时候我就认识你。"),
	"pip": T("Is that me? No? I shall say it is me!", "这画的是我吗？不是？那我就说是我！"), "otto": T("I will look at it when nothing bites. So: often.", "没鱼咬钩的时候我就看它。也就是经常看。"),
	"hoot": T("It hangs where the calendar was. Everybody knows the date anyway.", "挂在原来挂日历的地方。反正今天几号大家都知道。"), "bolt": T("PICTURE RECEIVED. EMPTY WALL: 0 PERCENT. THE WALL SAYS THANK YOU.", "收到画作。墙面空闲率：0%。墙表示感谢。"),
	"fern": T("There is something green in it, if one wants to see it. I want to.", "想看的话，里面总有点绿的。我想看。"), "kernel": T("(Looks at it for a long time. Then at you. Then at it.)", "（看了它很久，又看看你，又看看它。）"),
	"lumi": T("The colours are still warm!", "颜色还是热的！"), "null": T("Now there is something on my wall. It looks back. I like that.", "我的墙上有东西了。它也在看我，挺好的。"),
	"oracle": T("I knew what it would be before you did. It turned out better.", "你还没动笔，我就知道你要画什么。画得比我知道的好。"),
}

// Run gives it to the one that is chosen.
func (q *handing) Run(g *Game, on bool) {
	w := g.W
	q.t++
	d := g.among(q, "handing", pick("Who gets this picture?", "这幅画送给谁？"), q.t, on, func(d *folkDef) (string, bool) {
		if w.Flags["hung:"+d.ID] > 0 {
			return d.Name.String() + pick(" takes the old one down for it.", "会把墙上那幅旧的换下来。"), false
		}
		return d.Name.String() + pick(" has an empty wall.", "家的墙还空着。"), true
	})
	if d == nil {
		return
	}
	if w.Daily["paint:"+d.ID] > 0 {
		g.Toast("", d.Name.String()+pick(" already has one today.", "今天已经收到过一幅了。"))
		g.Sound("no")
		return
	}
	g.Pop()
	w.bestow(q.n, d.ID, 5+w.Pictures[q.n].Star)
	g.Sound("happy")
	g.Toast("heart", d.Name.String()+pick(": ", "：")+paintThanks[d.ID].String())
}
