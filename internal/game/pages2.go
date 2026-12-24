package game

import (
	"bytes"
	"image/png"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// More pages of the little computer: neighbours, calendar, diary.

// face draws a neighbour standing at (x, y).
func (g *Game) face(d *folkDef, x, y, n int, known bool) {
	s := px.Get(d.Sprite)
	k := 0
	if len(s.F) > 1 && (g.T+len(d.ID)*37)%190 < 7 {
		k = 1
	}
	o := px.Opt{}
	if !known {
		o.Tint, o.TintA = px.Pal[px.Wood[4]], 255
	}
	g.pic(s.F[k], x, y, n, o)
}

func bond(p int) Tx {
	switch {
	case p >= 90:
		return T("Best friends", "最好的朋友")
	case p >= 60:
		return T("Good friends", "好朋友")
	case p >= 40:
		return T("Friends", "朋友")
	case p >= 15:
		return T("Acquainted", "熟人")
	}
	return T("Just met", "刚认识")
}

// about names the landmark next to a point of the land.
func (w *World) about(x, y int) string {
	best, name := 1<<30, w.land.Name.String()
	for _, l := range landmarks {
		if q, ok := w.land.Spots[l.Spot]; ok {
			if d := dist(q[0]-x, q[1]-y); d < best {
				best, name = d, l.Name.String()
			}
		}
	}
	return name
}

func (p *computer) friends(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	id := func(i int) string { return folkDefs[i].ID }
	at, used := p.tiles(g, "folk", x, y, 1, 11, 186, 23, len(folkDefs), func(i, sx, sy int) (hot, hit bool) {
		d := folkDefs[i]
		f := w.Friends[d.ID]
		hot, hit = u.Area("folk:"+num(i), sx, sy, 186, 22)
		switch {
		case hot:
			g.block(sx, sy, 186, 22, px.Wood[6], 1)
		case p.sel["folk"] == d.ID:
			g.block(sx, sy, 186, 22, px.Wood[7], 1)
		}
		c.X0, c.Y0, c.X1, c.Y1 = sx, sy, sx+186, sy+22
		g.face(d, sx+16, sy+21, 1, f.Met)
		c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
		if !f.Met {
			g.dim(sx+36, sy+4, "？？？")
			return
		}
		g.text(sx+36, sy+4, d.Name.String())
		g.hearts(sx+118, sy+7, f.P, 5)
		return
	})
	k := p.chosen(g, "folk", len(folkDefs), at, used, id)
	if k < 0 {
		return
	}
	d := folkDefs[k]
	f := w.Friends[d.ID]
	dx, dw := x+204, wd-204
	col := d.Col()
	g.box(dx, y, 124, 116, px.Wood[5])
	c.Rect(dx+2, y+2, 120, 112, px.Darker[col])
	c.Rect(dx+2, y+88, 120, 26, col)
	c.Glaze(dx+30, y+100, 64, 6, 0, 60)
	n := 4
	if s := px.Get(d.Sprite).F[0]; s.W > 24 || s.H > 22 {
		n = 3
	}
	z := 0
	if d.Hover > 0 {
		z = 10 + px.Sin(g.T*2)*4>>14
	}
	c.X0, c.Y0, c.X1, c.Y1 = dx+2, y+2, dx+122, y+114
	g.face(d, dx+62, y+104-z, n, f.Met)
	c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
	tx := dx + 136
	if !f.Met {
		g.text(tx, y+4, "？？？")
		g.para(tx, y+26, dw-136, pick("Somebody lives here whom he has not met. Go and say hello.", "还有一位没见过的邻居。去打个招呼吧。"), cDim)
		return
	}
	g.text(tx, y+4, d.Name.String())
	g.chip(tx+px.Text12.Width(d.Name.String())+8, y+4, d.What.String(), px.Darker[col], px.Grey[7])
	g.hearts(tx, y+26, f.P, 10)
	g.dim(tx, y+42, bond(f.P).String())
	b := T(months[d.Bd[0]-1]+" "+num(d.Bd[1]), num(d.Bd[0])+"月"+num(d.Bd[1])+"日")
	g.iconAt("cake_berry", tx+8, y+72, 1, px.Opt{})
	g.text(tx+22, y+64, b.String())
	if q := w.folkOf(d.ID); q != nil && q.Place != nil {
		where := q.Place.Name.String()
		if q.Place == w.land {
			fx, fy := q.Px()
			where = pick("near: ", "") + w.about(fx, fy) + pick("", "附近")
		}
		if q.rest {
			where += pick(" (asleep)", "（睡着了）")
		}
		g.dim(tx, y+90, pick("Now: ", "现在在"))
		px.Text12.Text(c, tx+px.Text12.Width(pick("Now: ", "现在在"))+4, y+90, where, cInk, -1)
	}
	yy := y + 128
	g.dim(dx, yy, pick("Likes", "喜欢"))
	if len(f.Known) == 0 {
		g.para(dx+44, yy, dw-44, pick("Not known yet. A present would tell.", "还不知道。送点东西试试看。"), px.Wood[4])
	}
	for i, q := range f.Known {
		if i < 9 {
			hot, _ := u.Area("known"+num(i), dx+42+i*28, yy-6, 26, 26)
			g.iconAt(tagIcon(q), dx+55+i*28, yy+7, 2, px.Opt{})
			if hot {
				u.Tip(tagName(q), dx+42+i*28, yy+22)
			}
		}
	}
	yy += 34
	g.line(dx, yy-8, dw)
	g.dim(dx, yy, pick("Wish", "愿望"))
	if f.Wish != "" {
		g.iconAt(f.Wish, dx+55, yy+7, 2, px.Opt{})
		g.text(dx+76, yy, nameOf(f.Wish))
		if w.count(f.Wish) > 0 {
			g.sprite("j_check", dx+82+px.Text12.Width(nameOf(f.Wish)), yy+7, px.Opt{})
		}
	} else {
		g.para(dx+44, yy, dw-44, pick("Nothing at the moment.", "暂时没有。"), px.Wood[4])
	}
	yy += 26
	if s := aboutFolk[d.ID]; s.En != "" {
		g.para(dx, yy, dw, s.String(), cInk)
	}
	if d.Present != "" && w.Looks[d.Present[len("look:"):]] {
		px.Text10.Text(c, dx, y+ht-14, pick("Gave him: ", "送过他：")+nameOf(d.Present), cDim, -1)
	}
}

// aboutFolk is what he has written down about them.
var aboutFolk = map[string]Tx{
	"moss": T("Goes everywhere, arrives later. Knows every carrot by its first name.", "哪儿都去，只是到得晚。认识田里的每根胡萝卜。"), "pagu": T("Runs the shop from his own shell. Prices are friendly, the shelf is heavy.", "在自己的壳里开店。价格很友好，货架很重。"),
	"pip": T("Post, news and opinions, in this order. Never lands for long.", "送信、送消息、送意见，按这个顺序。从不久留。"), "otto": T("Fishes lying on his back. Says the sky is also water.", "躺着钓鱼。他说天空也是一种水。"),
	"hoot": T("Awake when nobody is. Asks questions that have answers.", "大家都睡了他才醒。只问有答案的问题。"), "bolt": T("Repairs what is broken and some things that are not.", "修坏的东西，有时也修没坏的。"),
	"fern": T("Knows forty-one words for wet. Boils all of them.", "知道四十一种“湿”的说法，每种都能煮成汤。"), "kernel": T("The teahouse is his. So is your chair.", "茶馆是他的，你坐的椅子也是。"),
	"lumi": T("Sews by lamplight. Has given up lamps, officially.", "在灯下缝衣服。官方说法是已经戒灯了。"), "null": T("Was here before the arcade. Will be here after the credits.", "街机厅开张前就在，片尾字幕之后也在。"),
	"oracle": T("Knows how it ends. Likes the middle better.", "知道结局，但更喜欢中间那段。"),
}

// ---- the calendar

func (p *computer) calendar(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	today, day := w.Clock.Today(), w.Clock.Day()
	first, from, n, rowH, title := 0, 0, 28, 46, ""
	if today.Own {
		from = max(0, day/28+p.month) * 28
		title = pick("Year "+num(from/28+1), "第 "+num(from/28+1)+" 年")
	} else {
		m := time.Date(today.Y, time.Month(today.M+p.month), 1, 0, 0, 0, 0, time.UTC)
		from = int(m.Unix() / 86400)
		n = m.AddDate(0, 1, -1).Day()
		first = (int(m.Weekday()) + 6) % 7 // weeks begin on Monday
		rowH = 36
		title = pick(months[m.Month()-1]+" "+num(m.Year()), num(m.Year())+" 年 "+num(int(m.Month()))+" 月")
	}
	px.Text12.Center(c, x+30, y+3, 304, title, cInk)
	if u.Button("back", x, y, 28, 20, "‹") {
		p.month--
	}
	if u.Button("on", x+336, y, 28, 20, "›") {
		p.month++
	}
	for i := range 7 {
		s := weekdays[(i+1)%7].String()
		px.Text10.Center(c, x+i*52, y+25, 50, s, cDim)
	}
	gy := y + 38
	at, used := -1, -1
	for i := range n {
		k := first + i
		cx, cy := x+k%7*52, gy+k/7*rowH
		d := w.Clock.dateOf(from + i)
		hot, hit := u.Area("day"+num(i), cx, cy, 50, rowH-2)
		if hot {
			at = i
		}
		if hit {
			used = i
		}
		fill := px.Wood[7]
		if today.Own {
			fill = [4]uint8{px.Pink[5], px.Green[6], px.Orange[5], px.Blue[6]}[d.M-1]
		}
		if hot || p.sel["day"] == num(from+i) {
			fill = px.Wood[6]
		}
		edge := fill
		if from+i == day {
			edge = px.Crab[3]
		}
		c.Rect(cx, cy, 50, rowH-2, edge)
		c.Rect(cx+2, cy+2, 46, rowH-6, fill)
		ink := cInk
		if from+i < day {
			ink = px.Wood[4]
		}
		px.Text10.Text(c, cx+4, cy+2, num(d.D), ink, -1)
		if f := w.feastOf(d); f != nil {
			g.iconAt(f.Icon, cx+36, cy+rowH-16, 1, px.Opt{})
		}
		if d.isBirthday(w.Birth) {
			g.iconAt("cake_birthday", cx+14, cy+rowH-14, 1, px.Opt{})
		}
		for _, q := range folkDefs {
			if d.isBirthday(q.Bd) && w.Friends[q.ID].Met {
				c.X0, c.Y0, c.X1, c.Y1 = cx+2, cy+2, cx+48, cy+rowH-4
				g.face(q, cx+14, cy+rowH-3, 1, true)
				c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
			}
		}
		if a := from + i - day; a >= 0 && a <= 4 {
			weatherIcon(c, cx+31, cy+3, planOf(w.Seed, from+i, w.seasonOf(from+i)).W, 720, g.T)
		}
	}
	if used >= 0 {
		p.sel["day"] = num(from + used)
	}
	show := day
	if v, ok := after(p.sel["day"], ""); ok && v >= from && v < from+n {
		show = v
	}
	if at >= 0 {
		show = from + at
	}

	dx, dw := x+380, wd-380
	d := w.Clock.dateOf(show)
	g.text(dx, y+3, d.String())
	px.Text12.Right(c, dx+dw, y+3, weekdays[d.Wd].String(), cDim)
	g.line(dx, y+22, dw)
	yy := y + 30
	switch {
	case show == day:
		g.dim(dx, yy, pick("Today. ", "今天。")+w.airTo.Name().String())
		yy += 20
	case show > day && show <= day+4:
		q := planOf(w.Seed, show, w.seasonOf(show))
		g.dim(dx, yy, pick("Forecast: ", "预报：")+q.W.String())
		yy += 20
	}
	some := false
	if f := w.feastOf(d); f != nil {
		g.iconAt(f.Icon, dx+20, yy+20, 3, px.Opt{})
		g.text(dx+44, yy+6, fitted(px.Text12, f.Name.String(), dw-44))
		px.Text10.Text(c, dx+44, yy+24, clockText(f.From)+"–"+clockText(f.To), cDim, -1)
		yy = g.para(dx, yy+44, dw, f.Note.String(), cInk) + 6
		some = true
	}
	if d.isBirthday(w.Birth) {
		yy = g.para(dx, yy, dw, pick("Your birthday! He has a plan. Look surprised.", "你的生日！他有个计划，到时候记得装作很惊讶。"), px.Crab[1]) + 6
		some = true
	}
	for _, q := range folkDefs {
		if d.isBirthday(q.Bd) && w.Friends[q.ID].Met {
			yy = g.para(dx, yy, dw, pick(q.Name.En+" has a birthday.", q.Name.Zh+"的生日。"), px.Crab[1]) + 6
			some = true
		}
	}
	if !some {
		g.para(dx, yy, dw, pick("Nothing written down. A free day.", "没有安排，空白的一天。"), px.Wood[4])
	}
	px.Text10.Text(c, x, y+ht-10, pick("The weather is known for four days.", "天气预报看得到四天之内。"), px.Wood[4], -1)
}

// ---- the diary

func (p *computer) diary(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	t := p.tab["diary"]
	u.Tabs(x, y, &t, pick("Diary", "日记"), pick("Letters", "信件"), pick("Paintings", "画作"), pick("Photos", "照片"))
	p.tab["diary"], p.tabbed = t, true
	c.Rect(x, y+20, wd, 2, cEdge)
	y, ht = y+28, ht-28
	dx, dw := x+268, wd-268
	page := func(x, w int) { // a sheet of the book
		g.block(x, y, w, ht, px.Wood[6], 1)
		g.block(x+2, y+2, w-4, ht-4, px.Grey[7], 1)
	}
	switch t {
	case 0:
		if len(w.Diary) == 0 {
			g.para(x+10, y+20, 300, pick("He has not written anything yet. Something has to happen first.", "还没写什么。得先发生点什么。"), cDim)
			return
		}
		n := len(w.Diary)
		page(dx, dw)
		for i := range 11 {
			c.Rect(dx+12, y+44+i*16, dw-24, 1, px.Blue[6])
		}
		id := func(i int) string { return num(n - i) }
		at, used := p.tiles(g, "note", x, y, 1, 9, 248, 25, n, func(i, sx, sy int) (hot, hit bool) {
			q := &w.Diary[n-1-i]
			hot, hit = u.Area("note:"+num(i), sx, sy, 248, 24)
			switch {
			case hot:
				g.block(sx, sy, 248, 24, px.Wood[6], 1)
			case p.sel["note"] == id(i):
				g.block(sx, sy, 248, 24, px.Wood[7], 1)
			}
			px.Text10.Text(c, sx+6, sy+6, w.Clock.dateOf(q.Day).String(), cDim, -1)
			px.Text12.Text(c, sx+62, sy+4, fitted(px.Text12, q.Text.String(), 180), cInk, -1)
			return
		})
		if k := p.chosen(g, "note", n, at, used, id); k >= 0 {
			q := &w.Diary[n-1-k]
			d := w.Clock.dateOf(q.Day)
			g.dim(dx+14, y+12, d.String()+"  "+weekdays[d.Wd].String())
			yy := g.para(dx+14, y+31, dw-28, q.Text.String(), px.Blue[1])
			if q.Pic != "" {
				g.iconAt(q.Pic, dx+dw/2, max(yy+40, y+ht-60), 4, px.Opt{})
			}
		}
	case 1:
		var l []int
		wait := 0
		for i := len(w.Mail) - 1; i >= 0; i-- {
			if w.Mail[i].Read {
				l = append(l, i)
			} else {
				wait++
			}
		}
		if wait > 0 {
			px.Text10.Right(c, x+wd, y-22, pick(num(wait)+" unread, in the box before the house", "还有 "+num(wait)+" 封没拆，在家门口的信箱里"), px.Crab[2])
		}
		if len(l) == 0 {
			g.para(x+10, y+20, 300, pick("No letters yet. The box stands in front of the house.", "还没有看过的信。信箱在家门口。"), cDim)
			return
		}
		page(dx, dw)
		id := func(i int) string { return num(l[i]) }
		at, used := p.tiles(g, "mail", x, y, 1, 9, 248, 25, len(l), func(i, sx, sy int) (hot, hit bool) {
			q := &w.Mail[l[i]]
			hot, hit = u.Area("mail:"+num(i), sx, sy, 248, 24)
			switch {
			case hot:
				g.block(sx, sy, 248, 24, px.Wood[6], 1)
			case p.sel["mail"] == id(i):
				g.block(sx, sy, 248, 24, px.Wood[7], 1)
			}
			if d := folkByID(q.From); d != nil {
				c.X0, c.Y0, c.X1, c.Y1 = sx, sy, sx+36, sy+24
				g.face(d, sx+18, sy+23, 1, true)
				c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
			}
			px.Text12.Text(c, sx+38, sy+4, fitted(px.Text12, q.Text.String(), 204), cInk, -1)
			return
		})
		if k := p.chosen(g, "mail", len(l), at, used, id); k >= 0 {
			q := &w.Mail[l[k]]
			from := pick("Somebody", "不知道是谁")
			if d := folkByID(q.From); d != nil {
				from = d.Name.String()
				c.Rect(dx+dw-44, y+10, 32, 32, px.Darker[d.Col()])
				c.X0, c.Y0, c.X1, c.Y1 = dx+dw-44, y+10, dx+dw-12, y+42
				g.face(d, dx+dw-28, y+40, 1, true)
				c.X0, c.Y0, c.X1, c.Y1 = 0, 0, W, H
			}
			g.dim(dx+14, y+12, w.Clock.dateOf(q.Day).String())
			yy := g.para(dx+14, y+48, dw-28, q.Text.String(), px.Blue[1])
			px.Text12.Right(c, dx+dw-14, yy+8, "— "+from, px.Blue[1])
			if q.Gift != "" {
				g.iconAt(q.Gift, dx+30, y+ht-28, 2, px.Opt{})
				px.Text10.Text(c, dx+50, y+ht-32, nameOf(q.Gift), cDim, -1)
			}
		}
	case 2:
		n := len(w.Pictures)
		if n == 0 {
			g.para(x+10, y+20, 300, pick("No paintings yet. The easel stands in the garden, and one is upstairs in the studio.", "还没有画。花园里有个画架，楼上画室里也有。"), cDim)
			return
		}
		id := func(i int) string { return num(n - i) }
		at, used := p.tiles(g, "pict", x, y, 3, 4, 80, 58, n, func(i, sx, sy int) (hot, hit bool) {
			hot, hit = u.Area("pict:"+num(i), sx, sy, 76, 54)
			edge := px.Wood[3]
			if hot || p.sel["pict"] == id(i) {
				edge = px.Crab[3]
			}
			c.Rect(sx, sy, 76, 54, edge)
			c.Rect(sx+3, sy+3, 70, 48, px.Wood[7])
			g.painting(&w.Pictures[n-1-i], sx+6, sy+5, 1)
			return
		})
		if k := p.chosen(g, "pict", n, at, used, id); k >= 0 {
			q := &w.Pictures[n-1-k]
			g.box(dx+16, y+2, 212, 152, px.Wood[4])
			c.Rect(dx+22, y+8, 200, 140, px.Wood[8])
			g.painting(q, dx+26, y+12, 3)
			g.text(dx+16, y+162, q.Name)
			g.stars(dx+16, y+182, q.Star)
			px.Text10.Right(c, dx+228, y+164, w.Clock.dateOf(q.Day).String(), cDim)
			if g.ui.Button("hang", dx+16, y+200, 212, 24, pick("Hang it on a wall", "拿去挂起来")) {
				w.Store["painting:"+num(n-1-k)] = 1
				g.Toast("paint", pick("Put with the furniture", "放进家具里了，去布置页挂上"))
			}
		}
	case 3:
		n := len(w.Album)
		if n == 0 {
			g.para(x+10, y+20, 300, pick("No photographs yet. With a camera in his claw, F takes one. F12 always does.", "还没有照片。手里拿着相机按 F 就能拍，F12 随时可以截图。"), cDim)
			return
		}
		id := func(i int) string { return w.Album[n-1-i] }
		at, used := p.tiles(g, "phot", x, y, 2, 3, 122, 74, n, func(i, sx, sy int) (hot, hit bool) {
			hot, hit = u.Area("phot:"+num(i), sx, sy, 116, 70)
			edge := px.Grey[7]
			if hot || p.sel["phot"] == id(i) {
				edge = px.Crab[3]
			}
			c.Glaze(sx+2, sy+2, 116, 70, 0, 60)
			c.Rect(sx, sy, 116, 70, edge)
			c.Rect(sx+4, sy+4, 108, 60, px.Ink[2])
			p.photo(g, id(i), sx+4, sy+4, 108, 60)
			return
		})
		if k := p.chosen(g, "phot", n, at, used, id); k >= 0 {
			c.Glaze(dx+8, y+12, 240, 158, 0, 60)
			c.Rect(dx+4, y+8, 240, 158, px.Grey[7])
			p.photo(g, id(k), dx+12, y+16, 224, 126)
			px.Text10.Center(c, dx+4, y+148, 240, id(k), cDim)
			g.para(dx+4, y+180, dw-8, pick("The files lie in the folder “photos” beside the saves.", "照片文件在存档旁边的 photos 文件夹里。"), px.Wood[4])
		}
	}
}

// painting draws one of his pictures n times as large.
func (g *Game) painting(q *Painting, x, y, n int) {
	if len(q.P) < 64*44 {
		return
	}
	g.C.Draw(&px.Pic{W: 64, H: 44, Stride: 64, P: q.P}, x, y, px.Opt{W: 64 * n, H: 44 * n})
}

// photo draws a photograph into a rectangle; the file is read only once.
func (p *computer) photo(g *Game, name string, x, y, w, h int) {
	key := name + num(w)
	q, ok := p.photos[key]
	if !ok {
		b := g.Files.Read("photos/" + name + ".png")
		if m, err := png.Decode(bytes.NewReader(b)); err == nil && len(b) > 0 {
			r := m.Bounds()
			q = &px.Canvas{P: make([]uint32, w*h), W: w, H: h}
			for j := range h {
				for i := range w {
					var s [3]uint32
					for k := range 4 { // the mean of four points
						a, b2, c2, _ := m.At(r.Min.X+(i*4+1+k&1*2)*r.Dx()/(w*4), r.Min.Y+(j*4+1+k&2)*r.Dy()/(h*4)).RGBA()
						s[0], s[1], s[2] = s[0]+a>>8, s[1]+b2>>8, s[2]+c2>>8
					}
					q.P[j*w+i] = s[0]>>2 | s[1]>>2<<8 | s[2]>>2<<16
				}
			}
		}
		p.photos[key] = q
	}
	if q == nil {
		g.sprite("j_cross", x+w/2, y+h/2, px.Opt{})
		return
	}
	for j := range h {
		for i := range w {
			if x+i < W && y+j < H {
				g.C.P[(y+j)*W+x+i] = q.P[j*w+i]
			}
		}
	}
}
