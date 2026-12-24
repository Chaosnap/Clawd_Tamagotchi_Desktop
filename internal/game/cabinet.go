package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What the machines in the arcade share: until somebody plays, the game plays by itself behind its name and a short list. Coins of the
// real world buy small upgrades.

// machine is a game in a cabinet.
type machine interface {
	Screen
	Demo()                 // begins to play by itself
	Menu() []menuLine      // what can be chosen beside playing, reading and leaving
	Choose(id string) bool // true: it begins, and the front goes away
}

type menuLine struct{ id, text, small string }

// front lies on a game that plays by itself.
type front struct {
	i    *gameInfo
	m    machine
	t    int
	band [2]int
}

// Over leaves the game visible.
func (f *front) Over() {}

// front shows the name of a game and what can be done.
func (g *Game) front(i *gameInfo, m machine) {
	m.Demo()
	g.Push(&front{i: i, m: m})
}

// Run shows the list and begins what is chosen.
func (f *front) Run(g *Game, on bool) {
	f.t++
	c, w := g.C, g.W
	for i := 0; i < 336; i += 8 { // darker at the left, where the list is
		c.Glaze(i, 0, 8, H, nightInk, (336-i)*176/336)
	}
	g.marquee(f.i.Name.String(), 56, 30, f.t)
	if f.t > 30 {
		x := 60
		for k := range 3 {
			o := px.Opt{Map: medalMaps[k]}
			if w.Flags["medal:"+f.i.ID] <= k {
				o = px.Opt{Map: shadowMap, Alpha: 120}
			}
			g.iconAt("medal", x+8, 113, 1, o)
			x += 20
		}
		s := pick("No score yet", "还没有成绩")
		if n := w.Best[f.i.ID]; n > 0 {
			s = pick("Best: ", "最好：") + f.i.Unit(n)
		}
		px.Text12.Outlined(c, x+8, 106, s, px.Wood[8], px.Ink[1])
	}
	l := append([]menuLine{{"play", pick("Play", "开始"), ""}}, f.m.Menu()...)
	l = append(l, menuLine{"help", pick("How it works", "怎么玩"), ""}, menuLine{"leave", pick("Enough", "不玩了"), ""})
	high := min(36, 210/len(l)&^1)
	used := g.bigMenu("front:"+f.i.ID, on, 62, 136, high, f.t-34, l, &f.band)
	if on && f.t > 8 && (g.In.Press(KB) || g.In.Press(KMenu)) {
		used = "leave"
	}
	switch used {
	case "":
	case "help":
		g.sheet("help", pick("How it works", "怎么玩"), f.i.help(), option{id: "ok", icon: "ticket", text: pick("Understood", "明白了")})
	case "leave":
		g.quitGame(f.i)
	default:
		if f.m.Choose(used) {
			g.Pop()
			g.Sound("ok")
		}
	}
}

// bigMenu writes large lines below each other on the dark side of a picture; a soft strip and a line glide to what is chosen. t: ticks
// since the lines began to come in.
func (g *Game) bigMenu(key string, on bool, x, y, high, t int, l []menuLine, band *[2]int) (used string) {
	c, u := g.C, &g.ui
	u.begin(key, on && t > 0)
	at := -1
	for i, q := range l {
		hot, hit := u.Area(q.id, x-22, y+i*high, 250, high-2)
		u.own()
		if hot {
			at = i
		}
		if hit {
			used = q.id
		}
	}
	if t > 0 && at >= 0 {
		wd := px.Text12.Width(l[at].text) * 2
		if l[at].small != "" {
			wd += px.Text12.Width(l[at].small) + 14
		}
		to := [2]int{(y + at*high) * 16, wd * 16}
		if band[0] == 0 {
			*band = [2]int{to[0], 0}
		}
		for i := range to {
			if d := to[i] - band[i]; abs(d) < 24 {
				band[i] = to[i]
			} else {
				band[i] += d / 3
			}
		}
		by, bw := band[0]/16, band[1]/16
		for i := 0; i < bw+96; i += 4 {
			c.Glaze(x-34+i, by, 4, high-2, px.RGB(18, 12, 34), min(i*5, (bw+96-i)*3, 150))
		}
		c.Rect(x, by+high-6, bw&^1, 2, px.Crab[3])
	}
	for i, q := range l {
		in := clamp((t-i*5)*20, 0, 200)
		if in == 0 {
			continue
		}
		lx, ly, col := x-(200-in)*(200-in)/200, y+i*high+(high-36)/2, px.Wood[8]
		if i == at {
			col = px.Gold[5]
		}
		px.Text12.Big(c, lx+2, ly+4, q.text, px.Ink[1])
		px.Text12.Big(c, lx, ly+2, q.text, col)
		if q.small != "" {
			px.Text12.Outlined(c, lx+px.Text12.Width(q.text)*2+14, ly+10, q.small, px.Wood[7], px.Ink[1])
		}
	}
	u.end()
	return
}

// marquee writes the name of a game in letters of blocks. They fall into their places one by one and then ride on a slow wave.
func (g *Game) marquee(s string, x, y, t int) {
	n := 4
	if px.Text12.Width(s)*n > 440 {
		n = 3
	}
	for i, r := range []rune(s) {
		wd := px.Text12.Width(string(r))
		if k := t - 4 - i*4; k >= 0 && r != ' ' {
			dy := px.Sin(t*2-i*24) * 3 >> 14 &^ 1
			if k < 14 {
				dy = -(14 - k) * (14 - k) * 3 / 4 &^ 1
			}
			g.block3(string(r), x, y+dy, n)
		}
		x += wd * n
	}
}

// block3 draws one large letter: three colours from the top to the bottom, a dark edge and a shadow.
func (g *Game) block3(s string, x, y, n int) {
	t := px.NewCanvas(px.Text12.Width(s)+2, 16)
	px.Text12.Text(t, 1, 1, s, px.Grey[7], -1)
	for pass := range 3 {
		for j := range t.H {
			for i := range t.W {
				if t.P[j*t.W+i]&0xFFFFFF == 0 {
					continue
				}
				px0, py0 := x+(i-1)*n, y+(j-1)*n
				switch pass {
				case 0:
					g.C.Glaze(px0+n, py0+n+2, n, n, nightInk, 150)
				case 1:
					g.C.Rect(px0-2, py0-2, n+4, n+4, px.Ink[1])
				default:
					k := px.Orange[3]
					if j < 6 {
						k = px.Gold[5]
					} else if j < 10 {
						k = px.Gold[4]
					}
					g.C.Rect(px0, py0, n, n, k)
				}
			}
		}
	}
}

// ---- upgrades

type upgrade struct {
	ID    string
	Icon  string
	Name  Tx
	Notes [3]Tx // what every step gives
	Price [3]int
}

// up tells how often something has been improved.
func (w *World) up(game, id string) int { return w.Flags["up:"+game+":"+id] }

// workshelf sells the next step of everything that can be improved in a game.
func (g *Game) workshelf(i *gameInfo, l []upgrade, at string) {
	w := g.W
	var o []option
	for _, q := range l {
		n := clamp(w.up(i.ID, q.ID), 0, 3)
		p := option{id: q.ID, icon: q.Icon, text: q.Name.String() + "  " + strings.Repeat("●", n) + strings.Repeat("○", 3-n), note: pick("finished", "已满级"), off: true, tip: q.Notes[min(n, 2)].String()}
		if n < 3 {
			p.note, p.off = num(q.Price[n]), false
			p.do = func() {
				if w.pay(q.Price[n]) {
					w.Flags["up:"+i.ID+":"+q.ID]++
					g.Sound("levelup")
				}
				g.workshelf(i, l, q.ID)
			}
		}
		o = append(o, p)
	}
	o = append(o, option{id: "back", icon: "", text: pick("Back", "回去")})
	g.sheet("shelf:"+i.ID, pick("Upgrades", "升级")+"   "+num(w.Coins)+pick(" coins", " 枚钱币"), nil, o...).at = at
}
