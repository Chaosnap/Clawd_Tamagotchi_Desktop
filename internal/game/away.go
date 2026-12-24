package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Days without the player. The world goes on all the same: plants grow, animals eat, letters come, and he lives by himself. When the
// player comes back he tells what he did, day by day.

// deed is what he did on such a day.
type deed struct {
	Day  int
	W    Weather
	Icon string
	Text Tx
	Got  []Stack
}

// alone is one day by himself.
func (w *World) alone(day int) {
	r, s := w.rnd, w.seasonOf(day)
	q := planOf(w.Seed, day, s)
	d := deed{Day: day, W: q.W}
	get := func(id string, n, k int) {
		w.add(id, n, k)
		if fishByID(id) == nil {
			w.find(id, k)
		}
		d.Got = append(d.Got, Stack{id, n, k})
	}
	for _, a := range w.Animals { // breakfast comes first
		a.Fed = day
	}
	wet, dry := b2i(q.W == Rain || q.W == Storm), b2i(q.W != Rain && q.W != Storm && q.W != Snow)
	type idea struct {
		key  string
		odds int
		f    func() (string, Tx)
	}
	var l []idea
	add := func(key string, odds int, f func() (string, Tx)) {
		if odds > 0 && (w.did[key] == 0 || day-w.did[key] > 3) {
			l = append(l, idea{key, odds, f})
		}
	}
	var thirsty []*Plot
	for _, p := range w.Plots {
		if p.Crop != "" && !p.Dead && !p.ripe() && p.Wet <= 0 {
			thirsty = append(thirsty, p)
		}
	}
	if len(thirsty) > 0 {
		add("water", 130, func() (string, Tx) {
			for _, p := range thirsty {
				p.Wet = 1200
			}
			return thirsty[0].Crop, One(r, []Tx{T("Watered the beds. One of them said thank you. Or it was the can.", "给地浇了水。有一垄说了谢谢，也可能是水壶说的。"), T("It had not rained, so I did.", "天没下雨，那就我来下。")})
		})
	}
	add("fish", 34-14*wet, func() (string, Tx) {
		var k []*Fish
		for _, f := range Fishes {
			if f.Rare > 0 && f.Rare < 4 && awake(f.Seasons, f.From, f.To, s, []int{420, 660, 1020, 1260}[r.N(4)]) {
				k = append(k, f)
			}
		}
		if len(k) == 0 {
			return "boot", T("Caught nothing. The lake and I looked at each other for four hours.", "什么也没钓到，跟湖对视了四个小时。")
		}
		f := One(r, k)
		n := r.In(1, 3)
		get(f.ID, n, r.N(3))
		w.find(f.ID, f.Min+(f.Max-f.Min)*r.In(10, 60)/100)
		return f.ID, One(r, []Tx{T("Went fishing. The big one is still telling its friends about me.", "去钓鱼了。最大的那条还在跟朋友讲我。"), T("Fished until the float fell asleep.", "一直钓到浮漂睡着。")})
	})
	add("woods", 26, func() (string, Tx) {
		id := One(r, [][]string{{"berry", "herb", "mushroom", "bamboo"}, {"berry", "herb", "cherry", "mushroom"}, {"mushroom_brown", "chestnut", "acorn", "mapleleaf"}, {"pinecone", "wood", "herb"}}[s])
		get(id, r.In(2, 4), r.N(3))
		return id, One(r, []Tx{T("Walked round the forest until it was all the way round.", "绕着森林走，走到绕完为止。"), T("Got lost in the forest on purpose. It did not work.", "想在森林里故意迷一次路，没成功。")})
	})
	add("beach", 24*dry, func() (string, Tx) {
		id := One(r, []string{"shell_fan", "shell_spiral", "seaweed", "clam", "conch", "bottle"})
		get(id, r.In(1, 3), r.N(3))
		return id, One(r, []Tx{T("The sea brought something. I said it could keep the rest.", "海送来一点东西，剩下的我让它自己留着。"), T("Counted waves. There is a new one.", "数了海浪，来了一个新的。")})
	})
	add("code", 22+24*wet, func() (string, Tx) {
		n := r.In(12, 34)
		w.Coins += n
		w.Count["earned"] += n
		return "coin", T("Fixed three bugs and made one. They paid me "+num(n)+" coins for the difference.", "修好三个虫，多出来一个。差额换了 "+num(n)+" 枚钱币。")
	})
	add("cook", 22, func() (string, Tx) {
		var best *Dish
		var pot []string
		for _, k := range Dishes {
			if _, ok := w.Recipes[k.ID]; ok && (best == nil || k.Price > best.Price) {
				if g := w.gather(k); g != nil {
					best, pot = k, g
				}
			}
		}
		if best == nil {
			return "bread", T("Bread with bread. A classic.", "面包夹面包，经典款。")
		}
		for _, id := range pot {
			w.take(id, 1)
		}
		get(best.ID, 1, clamp(1+w.rank(Cooking)/4, 1, 4))
		w.Recipes[best.ID]++
		return best.ID, T("Cooked "+nameEn(best.ID)+". Ate half, kept the better half for you.", "做了"+nameZh(best.ID)+"。吃了一半，好的那半给你留着。")
	})
	add("read", 10+34*wet, func() (string, Tx) {
		return "book", T("Read the same page three times. It ended differently each time.", "同一页书读了三遍，三遍结局都不一样。")
	})
	var met []*folkDef
	for i := range folkDefs {
		if f := w.Friends[folkDefs[i].ID]; f != nil && f.Met {
			met = append(met, folkDefs[i])
		}
	}
	if len(met) > 0 {
		add("friend", 28, func() (string, Tx) {
			f := One(r, met)
			w.Friends[f.ID].P = min(100, w.Friends[f.ID].P+2)
			return "teacup", T("Had tea with "+f.Name.En+". They asked after you.", "去"+f.Name.Zh+"那儿喝了茶，对方问起你。")
		})
	}
	if len(w.Animals) > 0 {
		add("pets", 20, func() (string, Tx) {
			for _, a := range w.Animals {
				a.Pat, a.Love = day, min(1000, a.Love+20)
			}
			a := One(r, w.Animals)
			return speciesOf(a.Kind).Icons[0], T("Stroked everybody once. "+a.Name+" stood in line twice.", "挨个摸了一遍，"+a.Name+"排了两次队。")
		})
	}
	add("insect", 20*dry*b2i(s < 3), func() (string, Tx) {
		var k []*Bug
		for _, b := range Bugs {
			if b.Rare > 0 && b.Rare < 4 && awake(b.Seasons, b.From, b.To, s, 780) {
				k = append(k, b)
			}
		}
		if len(k) == 0 {
			return "ladybug", T("Looked for bugs. Found none. Suspicious.", "找了一天虫，一只都没有，很可疑。")
		}
		b := One(r, k)
		get(b.ID, 1, 0)
		return b.ID, T("Caught a "+nameEn(b.ID)+". This kind of bug I like.", "抓到一只"+nameZh(b.ID)+"。这种虫我喜欢。")
	})
	add("snowman", 70*b2i(q.W == Snow), func() (string, Tx) {
		return "u:snowman", T("Built a snowman. It is taller than me. We are still talking about who is in charge.", "堆了个雪人，比我高。谁说了算，我们还在谈。")
	})
	add("storm", 60*b2i(q.W == Storm), func() (string, Tx) {
		return "u:candles", T("Thunder. Made friends with the dust under the bed.", "打雷，和床底下的灰尘交了朋友。")
	})
	add("sun", 20*b2i(s == 1 && q.W == Sunny), func() (string, Tx) {
		return "coconut", T("Too hot. Sat in the fountain and pretended to be a statue.", "太热了，坐在喷泉里假装是雕像。")
	})
	add("stars", 14*b2i(q.W == Sunny), func() (string, Tx) {
		return "u:telescope", T("Counted one thousand and two stars. Then another one came late.", "数了一千零二颗星星，然后又迟到了一颗。")
	})
	add("sleep", 10+8*wet, func() (string, Tx) {
		return "u:bed_patch", T("Slept until the afternoon. The bed did not mind either.", "睡到下午，床也没有意见。")
	})
	add("paint", 14, func() (string, Tx) {
		if t := w.paintsHimself(r, day, r.In(9, 22), q.W); t.En != "" {
			return "u:easel", T("Painted something. It is called “"+strings.TrimSuffix(t.En, ".")+"”.", "画了一幅画，叫《"+t.Zh+"》。")
		}
		return "u:easel", T("Washed all the brushes. The water is a picture now.", "把画笔都洗了一遍，洗笔水成了一幅画。")
	})
	add("miss", 14, func() (string, Tx) {
		return "u:clock", One(r, []Tx{T("Practised the wave for when you come back.", "练了练挥手，等你回来用。"), T("Put a second pair of slippers at the door. Not my size.", "门口多摆了一双拖鞋，不是我的尺寸。"), T("Left the light on. Good light.", "灯一直开着。好灯。")})
	})
	sum := 0
	for _, i := range l {
		sum += i.odds
	}
	if sum == 0 {
		return
	}
	k := r.N(sum)
	for _, i := range l {
		if k -= i.odds; k < 0 {
			d.Icon, d.Text = i.f()
			w.did[i.key] = day
			break
		}
	}
	w.deeds = append(w.deeds, d)
	w.Diary = append(w.Diary, Note{day, d.Text, d.Icon})
}

// afterBreak tells what happened while the player was away; n minutes were lived, real ones may be more.
func (w *World) afterBreak(n, real int) {
	h := real / 60
	ripe, dry := 0, 0
	for _, p := range w.Plots {
		if p.ripe() {
			ripe++
		} else if p.Crop != "" && !p.Dead && p.Wet <= 0 {
			dry++
		}
	}
	var l []Tx
	if ripe > 0 {
		l = append(l, T(num(ripe)+" beds are ripe.", num(ripe)+" 块地熟了。"))
	}
	if dry > 0 {
		l = append(l, T(num(dry)+" beds are thirsty.", num(dry)+" 块地渴了。"))
	}
	if len(w.deeds) == 0 || w.g.Blind {
		w.deeds = nil
		if h > 0 {
			l = append([]Tx{T(num(h)+" hours went by here.", "这里过去了 "+num(h)+" 个小时。")}, l...)
		}
		for _, t := range l {
			w.g.Toast("", t.String())
		}
		return
	}
	if m := w.unread(); m > 0 {
		l = append(l, T(num(m)+" letters in the box.", "信箱里有 "+num(m)+" 封信。"))
	}
	days := max(1, (real+720)/1440)
	if days >= 3 {
		w.Flags["back"] = w.Clock.Day() + 1 // the neighbours have noticed
	}
	a := &awayCard{deeds: w.deeds, title: T(num(days)+" days without you", "你不在的这 "+num(days)+" 天")}
	if days == 1 {
		a.title = T("A day without you", "你不在的这一天")
	}
	for i, t := range l {
		if i > 0 {
			a.foot += " "
		}
		a.foot += t.String()
	}
	if k := days - 7; k > 0 {
		a.more = T("Of the "+num(k)+" days before that he only says: much the same. Ate, slept, waited.", "再往前的 "+num(k)+" 天，他说都差不多：吃饭，睡觉，等你。").String()
	}
	w.deeds = nil
	w.g.Push(a)
	w.g.Sound("paper")
}

// awayCard is the page on which he wrote it down.
type awayCard struct {
	t     int
	title Tx
	deeds []deed
	foot  string
	more  string
}

// Over leaves the world visible.
func (a *awayCard) Over() {}

// Run shows the page, one day after the other.
func (a *awayCard) Run(g *Game, on bool) {
	w, c, u := g.W, g.C, &g.ui
	if w == nil {
		g.Pop()
		return
	}
	a.t++
	c.Glaze(0, 0, W, H, px.RGB(22, 14, 38), min(a.t*10, 120))
	const wd = 480
	row := 34 - 4*b2i(len(a.deeds) > 5)
	h := 48 + len(a.deeds)*row + 44
	if a.more != "" {
		h += 18
	}
	k := max(0, 16-a.t)
	x, y := (W-wd)/2, ((H-h)/2+k*k)&^1
	if y > 58 { // he looks over the edge
		o := w.Wear
		g.figure(&o, x+wd-64, y+4, 3, [4]int{x + wd - 130, 0, 130, y + 2}, "wave")
	}
	g.Panel(x, y, wd, h)
	c.Rect(x+wd/2-28, y-6, 56, 14, px.Gold[4])
	c.Glaze(x+wd/2-28, y-6, 56, 4, 0xFFFFFF, 60)
	px.Text12.Big(c, x+20, y+12, a.title.String(), cInk)
	g.line(x+16, y+42, wd-32)
	ry := y + 48
	if a.more != "" {
		px.Text10.Text(c, x+20, ry+2, a.more, cDim, -1)
		ry += 18
	}
	for i, d := range a.deeds {
		at := a.t - 24 - i*16
		if at < 0 {
			break
		}
		if at == 0 {
			g.Sound("page")
		}
		dx := max(0, 8-at) * 4
		t := w.Clock.dateOf(d.Day)
		close := b2i(row < 34) // a long page: everything stands a little closer
		px.Text10.Text(c, x+20+dx, ry+4-2*close, t.String(), cDim, -1)
		px.Text10.Text(c, x+20+dx, ry+17-3*close, weekdays[t.Wd].String(), cDim, -1)
		weatherIcon(c, x+72+dx, ry+7, d.W, 720, g.T)
		g.icon(d.Icon, x+98+dx, ry+1, px.Opt{})
		right := x + wd - 18
		for _, s := range d.Got {
			right -= 34
			g.icon(s.ID, right, ry+1, px.Opt{})
			if s.N > 1 {
				px.Text10.Outlined(c, right+26-px.Text10.Width(num(s.N)), ry+18-4*close, num(s.N), px.Grey[7], cEdge)
			}
		}
		l := px.Text12.Wrap(d.Text.String(), right-x-140)
		for j, s := range l {
			if j < 2 {
				px.Text12.Text(c, x+132+dx, ry+9-2*close-min(len(l)-1, 1)*(8+close)+j*(16-2*close), s, cInk, -1)
			}
		}
		ry += row
		if i < len(a.deeds)-1 {
			c.Rect(x+20, ry-2, wd-40, 1, cSoft)
		}
	}
	u.begin("away", on)
	done := a.t > 24+len(a.deeds)*16
	back := false
	if done {
		g.dim(x+20, y+h-30, fitted(px.Text12, a.foot, wd-170))
		back = u.Button("back", x+wd-130, y+h-36, 114, 26, pick("I am back", "我回来了"))
	}
	u.end()
	if on && (g.In.Press(KB) || g.In.Press(KMenu) || g.In.Press(KA) || g.In.MHit&1 != 0) {
		if !done {
			a.t = 24 + len(a.deeds)*16
		} else if g.In.MHit == 0 {
			back = true
		}
	}
	if back {
		g.Pop()
		w.welcome()
	}
}

// welcome: he is glad that somebody is there again.
func (w *World) welcome() {
	h := w.hero
	if h.busy() {
		h.stop()
	}
	w.feel(0, 0, 120)
	w.run(&h.Actor, true, func(s *S) {
		h.Dir = Front
		h.sign, h.signT = "heart", 120
		s.Do("cheer")
		w.fly(&h.Actor, "heart")
		w.thinks(w.said("back", []Tx{T("You are back! Everything is as you left it. Except what grew.", "你回来啦！东西都原样留着，会长的那些除外。"), T("Good timing. I was about to practise the wave for the ninth time.", "正好，我刚要练第九遍挥手。"), T("Welcome home. I waited, watered, and ate for two.", "欢迎回来。等也等了，水也浇了，饭吃了两人份。")}))
	})
}
