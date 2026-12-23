package game

import (
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Room is a place inside a house: a wall at the back, a floor, doors.
type Room struct {
	Wall, Floor string
	High        int // height of the wall in pixels
	Cave        bool
	pic         *px.Pic
	drawnAs     string
	Lamp        int // 0..255: light that is always there
}

// Styles of walls and floors, bought and changed like clothes.
var wallStyles = []struct {
	ID    string
	Name  Tx
	Price int
	f     func(x, y, h int) uint8
}{
	{"green", T("Green leaves", "绿叶"), 60, func(x, y, h int) uint8 {
		if d := (x + y/20%2*12) % 24; y%20 == 8 && (d == 6 || d == 8) || y%20 == 9 && d == 7 {
			return px.Green[4]
		}
		return px.Green[3]
	}},
	{"cream", T("Cream stripes", "奶油条纹"), 60, func(x, y, h int) uint8 {
		if x/6%2 == 0 {
			return px.Wood[7]
		}
		return px.Wood[6]
	}},
	{"blue", T("Blue tiles", "蓝瓷砖"), 80, func(x, y, h int) uint8 {
		if y > h-20 {
			if y == h-20 || (h-y)%8 == 0 || x%8 == 0 {
				return px.Sand[2]
			}
			return px.Sand[4]
		}
		return px.Sea[2]
	}},
	{"night", T("Night boards", "夜色木板"), 80, func(x, y, h int) uint8 {
		if x%12 == 0 {
			return px.Purple[0]
		}
		return px.Indigo[0]
	}},
	{"steel", T("Steel plates", "钢板"), 90, func(x, y, h int) uint8 {
		switch {
		case x%36 == 0 || y%22 == 0:
			return px.Grey[1]
		case x%36 == 1 || y%22 == 1:
			return px.Grey[3]
		case (x%36 == 4 || x%36 == 32) && (y%22 == 4 || y%22 == 18):
			return px.Grey[4]
		}
		return px.Grey[2]
	}},
	{"wood", T("Wooden boards", "木板"), 50, func(x, y, h int) uint8 {
		if x%10 == 0 || hash(x/10, y/9, 3)%7 == 0 && x%10 == 4+y/9%3 {
			return px.Wood[2]
		}
		return px.Wood[3]
	}},
	{"pink", T("Pink dots", "粉点点"), 60, func(x, y, h int) uint8 {
		if q := (x + y/8%2*6) % 12; q < 2 && y%8 < 2 {
			return px.Pink[5]
		}
		return px.Pink[4]
	}},
	{"stars", T("Starry sky", "星空"), 120, func(x, y, h int) uint8 {
		if hash(x, y, 91)%160 == 0 {
			return px.Glow[3]
		}
		if y > h*2/3 {
			return px.Indigo[1]
		}
		return px.Indigo[0]
	}},
	{"brick", T("Red bricks", "红砖"), 70, func(x, y, h int) uint8 {
		if y%5 == 0 || (x+y/5%2*5)%10 == 0 {
			return px.Brick[2]
		}
		return px.Brick[3]
	}},
	{"white", T("White plaster", "白墙"), 40, func(x, y, h int) uint8 { return px.Grey[6] }},
	{"bamboo", T("Bamboo", "竹墙"), 90, func(x, y, h int) uint8 {
		switch x % 5 {
		case 0:
			return px.Green[2]
		case 1:
			return px.Green[5]
		}
		if (y+x/5*7)%19 == 0 {
			return px.Green[3]
		}
		return px.Green[4]
	}},
	{"sea", T("Under the sea", "海底"), 120, func(x, y, h int) uint8 {
		if hash(x/2, y/2, 92)%90 == 0 {
			return px.Blue[6]
		}
		return px.Blue[3]
	}},
	{"stone", T("Rough stone", "石墙"), 70, func(x, y, h int) uint8 {
		if y%9 == 0 || (x+y/9%2*8)%17 == 0 {
			return px.Stone[1]
		}
		if hash(x/17, y/9, 5)%4 == 0 {
			return px.Stone[3]
		}
		return px.Stone[2]
	}},
}

var floorStyles = []struct {
	ID    string
	Name  Tx
	Price int
	f     func(x, y int) uint8
}{
	{"boards", T("Oak boards", "橡木地板"), 60, func(x, y int) uint8 { return boards(x, y, px.Wood, 4) }},
	{"dark", T("Dark boards", "深色地板"), 60, func(x, y int) uint8 { return boards(x, y, px.Wood, 3) }},
	{"tiles", T("Kitchen tiles", "厨房地砖"), 80, func(x, y int) uint8 {
		if x%14 == 0 || y%10 == 0 {
			return px.Sand[1]
		}
		if (x/14+y/10)%2 == 0 {
			return px.Sand[3]
		}
		return px.Sand[4]
	}},
	{"steel", T("Steel floor", "钢地板"), 80, func(x, y int) uint8 {
		if x%20 == 0 || y%14 == 0 {
			return px.Grey[1]
		}
		if (x/20+y/14)%2 == 0 {
			return px.Grey[3]
		}
		return px.Grey[2]
	}},
	{"check", T("Chessboard", "棋盘"), 90, func(x, y int) uint8 {
		if (x/12+y/8)%2 == 0 {
			return px.Grey[6]
		}
		return px.Ink[2]
	}},
	{"straw", T("Straw mats", "草席"), 70, func(x, y int) uint8 {
		if x%40 < 2 || y%24 == 0 {
			return px.Green[3]
		}
		if y%3 == 0 {
			return px.Green[5]
		}
		return px.Gold[4]
	}},
	{"stone", T("Stone slabs", "石板"), 60, func(x, y int) uint8 {
		if y%10 == 0 || (x+y/10%2*9)%19 == 0 {
			return px.Stone[2]
		}
		return px.Stone[3+hash((x+y/10%2*9)/19, y/10, 6)%4/3]
	}},
	{"hay", T("Hay", "干草"), 20, func(x, y int) uint8 {
		if hash(x/3, y, 7)%6 == 0 {
			return px.Gold[4]
		}
		if hash(x/4, y, 8)%7 == 0 {
			return px.Gold[2]
		}
		return px.Gold[3]
	}},
	{"grass", T("Grass", "草地"), 90, func(x, y int) uint8 {
		if hash(x/2, y, 9)%23 == 0 {
			return px.Green[5]
		}
		return px.Green[4]
	}},
	{"clouds", T("Clouds", "云"), 120, func(x, y int) uint8 {
		if noise(x, y, 18, 95) > 130 {
			return px.Grey[7]
		}
		return px.Blue[6]
	}},
	{"circuit", T("Circuit board", "电路板"), 150, func(x, y int) uint8 {
		h := hash(x/16, y/16, 96)
		u, v := x%16, y%16
		if h&1 == 0 && v == 7 || h&2 == 0 && u == 7 {
			return px.Gold[3]
		}
		if h&12 == 0 && u > 4 && u < 10 && v > 4 && v < 10 {
			return px.Gold[4]
		}
		return px.Green[2]
	}},
}

func boards(x, y int, r []uint8, k int) uint8 {
	row := y / 8
	if y%8 == 7 {
		return r[k-1]
	}
	if (x+hash(row, 0, 4)%40)%46 == 0 {
		return r[k-1]
	}
	if y%8 == 3 && hash((x+row*13)/9, row, 5)%5 == 0 {
		return r[k-1]
	}
	return r[k]
}

func styleOf(l string, wall bool) int {
	if wall {
		for i := range wallStyles {
			if wallStyles[i].ID == l {
				return i
			}
		}
	} else {
		for i := range floorStyles {
			if floorStyles[i].ID == l {
				return i
			}
		}
	}
	return 0
}

// room paints wall and floor, and lets light in.
func (v *View) room(p *Place, s *Scene, dark int) {
	r := p.Room
	if key := r.Wall + "|" + r.Floor; r.drawnAs != key {
		r.pic, r.drawnAs = px.NewPic(p.W, p.H, 0, 0), key
		w, f := wallStyles[styleOf(r.Wall, true)].f, floorStyles[styleOf(r.Floor, false)].f
		for y := range p.H {
			for x := range p.W {
				var k uint8
				switch {
				case y < 3 || x < 3 || x >= p.W-3:
					k = px.Wood[1]
				case y < 5:
					k = px.Wood[4]
				case y < r.High-5:
					k = w(x-3, y-5, r.High-10)
				case y < r.High-1:
					k = px.Wood[3]
				case y < r.High:
					k = px.Wood[1]
				case y >= p.H-4:
					k = px.Wood[1]
				default:
					k = f(x-3, y-r.High)
					if y < r.High+3 {
						k = px.Darker[k]
					}
				}
				r.pic.P[y*p.W+x] = k
			}
		}
	}
	v.C.Draw(r.pic, -v.X, -v.Y, px.Opt{})
	n := 256 - dark
	lamp := r.Lamp
	v.L.Reset(clamp(96+n*159/256+lamp, 0, 255), clamp(92+n*158/256+lamp, 0, 255), clamp(130+n*118/256+lamp*3/4, 0, 255))
}
