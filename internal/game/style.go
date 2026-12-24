package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

type wallpaper struct {
	ID    string
	Name  Tx
	Price int
	f     func(x, y, h int) uint8
}

type flooring struct {
	ID    string
	Name  Tx
	Price int
	f     func(x, y int) uint8
}

// Styles of walls and floors, bought and changed like clothes. x and y count from the upper left corner of the wall or the floor, h is
// the height of the wall.
var wallStyles = []wallpaper{
	{"green", T("Green leaves", "绿叶"), 60, func(x, y, h int) uint8 {
		if c := panel(x, y, h, px.Wood); c != 0 {
			return c
		}
		if x%28 == 0 {
			return px.Green[1]
		}
		if d := (x + y/14%2*14) % 28; y%14 == 6 && (d == 12 || d == 16) || y%14 == 7 && (d == 13 || d == 14 || d == 15) || y%14 == 8 && d == 14 {
			return px.Green[3]
		}
		return px.Green[2]
	}},
	{"cream", T("Cream stripes", "奶油条纹"), 60, func(x, y, h int) uint8 {
		if c := panel(x, y, h, px.Wood); c != 0 {
			return c
		}
		if x/7%2 == 0 {
			return px.Wood[7]
		}
		return px.Wood[6]
	}},
	{"blue", T("Blue with tiles", "蓝墙瓷砖"), 80, func(x, y, h int) uint8 {
		if y > h-22 {
			if y == h-22 {
				return px.Wood[7]
			}
			if y == h-21 {
				return px.Sea[2]
			}
			if (h-y)%7 == 0 || x%9 == 0 {
				return px.Sand[2]
			}
			return px.Sand[4]
		}
		if (x+y/12%2*8)%16 == 5 && y%12 == 4 {
			return px.Sea[1]
		}
		return px.Sea[2]
	}},
	{"night", T("Night boards", "夜色木板"), 80, func(x, y, h int) uint8 {
		if y > h-4 {
			return px.Purple[0]
		}
		if x%14 == 0 {
			return px.Indigo[0]
		}
		if x%14 == 1 && y%9 != 0 {
			return px.Indigo[2]
		}
		return px.Indigo[1]
	}},
	{"steel", T("Steel plates", "钢板"), 90, func(x, y, h int) uint8 {
		switch {
		case x%38 == 0 || y%26 == 25:
			return px.Grey[0]
		case (x%38 == 4 || x%38 == 34) && (y%26 == 3 || y%26 == 21):
			return px.Grey[3]
		case y > h-7:
			if (x+y)/5%2 == 0 {
				return px.Gold[3]
			}
			return px.Ink[1]
		}
		return px.Grey[1]
	}},
	{"wood", T("Wooden boards", "木板"), 50, func(x, y, h int) uint8 {
		if y%9 == 8 || (x+y/9*23)%47 == 0 {
			return px.Wood[2]
		}
		if (x+y/9*31)%29 == 6 && y%9 == 4 {
			return px.Wood[2]
		}
		return px.Wood[3]
	}},
	{"pink", T("Pink dots", "粉点点"), 60, func(x, y, h int) uint8 {
		if y > h-5 {
			return px.Grey[7]
		}
		if q := (x + y/8%2*6) % 12; q < 2 && y%8 < 2 {
			return px.Pink[5]
		}
		return px.Pink[4]
	}},
	{"stars", T("Starry sky", "星空"), 120, func(x, y, h int) uint8 {
		if n := hash(x, y, 91) % 170; n == 0 {
			return px.Glow[3]
		} else if n < 3 {
			return px.Indigo[3]
		}
		if y > h*2/3 {
			return px.Indigo[1]
		}
		return px.Indigo[0]
	}},
	{"brick", T("Red bricks", "红砖"), 70, func(x, y, h int) uint8 {
		if y%6 == 5 || (x+y/6%2*6)%12 == 0 {
			return px.Brick[1]
		}
		if hash((x+y/6%2*6)/12, y/6, 3)%5 == 0 {
			return px.Brick[3]
		}
		return px.Brick[2]
	}},
	{"white", T("White plaster", "白墙"), 40, func(x, y, h int) uint8 {
		if y > h-4 {
			return px.Wood[4]
		}
		return px.Grey[6]
	}},
	{"bamboo", T("Bamboo", "竹墙"), 90, func(x, y, h int) uint8 {
		switch x % 6 {
		case 0:
			return px.Green[2]
		case 1:
			return px.Green[5]
		}
		if (y+x/6*7)%19 == 0 {
			return px.Green[3]
		}
		return px.Green[4]
	}},
	{"sea", T("Under the sea", "海底"), 120, func(x, y, h int) uint8 {
		if hash(x/2, y/2, 92)%90 == 0 {
			return px.Blue[6]
		}
		if y > h-16+px.Sin(x*5)*4>>14 {
			return px.Blue[1]
		}
		return px.Blue[2]
	}},
	{"stone", T("Rough stone", "石墙"), 70, func(x, y, h int) uint8 {
		if y%9 == 0 || (x+y/9%2*8)%17 == 0 {
			return px.Stone[1]
		}
		if hash((x+y/9%2*8)/17, y/9, 5)%4 == 0 {
			return px.Stone[3]
		}
		return px.Stone[2]
	}},
	{"paper", T("Paper screens", "纸屏"), 110, func(x, y, h int) uint8 {
		if x%22 < 2 || y%18 == 0 {
			return px.Wood[2]
		}
		return px.Wood[8]
	}},
	{"glass", T("Glass", "玻璃"), 0, func(x, y, h int) uint8 {
		if x%24 < 2 || y%20 == 0 {
			return px.Grey[6]
		}
		if y > h-10 {
			return px.Brick[2+(x/9+y/5)%2]
		}
		if (x+y)%24 == 7 || (x+y)%24 == 8 {
			return px.Mint[3]
		}
		return px.Mint[2]
	}},
	{"wafer", T("Silicon", "硅"), 0, func(x, y, h int) uint8 {
		k := hash(x/8, y/8, 93)
		u, v := x%8, y%8
		if k&3 == 0 && v == 4 || k&12 == 0 && u == 4 {
			return px.Green[3]
		}
		if k%17 == 0 && u > 2 && u < 6 && v > 2 && v < 6 {
			return px.Glow[7]
		}
		return px.Green[0]
	}},
}

// panel is the wainscot at the foot of a wall, 0 above it.
func panel(x, y, h int, r []uint8) uint8 {
	switch d := h - y; {
	case d > 16:
		return 0
	case d == 16:
		return r[5]
	case d == 15 || d < 4 && d > 2:
		return r[2]
	case x%20 == 0 || x%20 == 19:
		return r[2]
	case x%20 == 1:
		return r[4]
	}
	return r[3]
}

var floorStyles = []flooring{
	{"boards", T("Oak boards", "橡木地板"), 60, func(x, y int) uint8 { return boards(x, y, px.Wood, 4) }},
	{"dark", T("Dark boards", "深色地板"), 60, func(x, y int) uint8 { return boards(x, y, px.Wood, 3) }},
	{"tiles", T("Kitchen tiles", "厨房地砖"), 80, func(x, y int) uint8 {
		r := tileRow(y)
		if (x+r[0]*8)/16%2 == 0 {
			return px.Sand[4]
		}
		return px.Sand[2]
	}},
	{"steel", T("Steel floor", "钢地板"), 80, func(x, y int) uint8 {
		r := tileRow(y)
		if r[1] == 0 || (x+r[0]*10)%26 == 0 {
			return px.Grey[0]
		}
		if (x+y*2)%6 == 0 {
			return px.Grey[3]
		}
		return px.Grey[2]
	}},
	{"check", T("Chessboard", "棋盘"), 90, func(x, y int) uint8 {
		if (x/10+tileRow(y)[0])%2 == 0 {
			return px.Grey[6]
		}
		return px.Ink[2]
	}},
	{"straw", T("Straw mats", "草席"), 70, func(x, y int) uint8 {
		if x%44 < 2 {
			return px.Green[2]
		}
		if y%2 == 0 {
			return px.Gold[4]
		}
		return px.Green[5]
	}},
	{"stone", T("Stone slabs", "石板"), 60, func(x, y int) uint8 {
		r := tileRow(y)
		if r[1] == 0 || (x+r[0]*9)%21 == 0 {
			return px.Stone[2]
		}
		return px.Stone[3+hash((x+r[0]*9)/21, r[0], 6)%4/3]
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
		if hash(x/2, y, 9)%13 == 0 {
			return px.Green[5]
		}
		return px.Green[4]
	}},
	{"clouds", T("Clouds", "云"), 120, func(x, y int) uint8 {
		if noise(x, y*3, 18, 95) > 130 {
			return px.Grey[7]
		}
		return px.Blue[6]
	}},
	{"circuit", T("Circuit board", "电路板"), 150, func(x, y int) uint8 {
		h := hash(x/12, y/5, 96)
		u, v := x%12, y%5
		if h&1 == 0 && v == 2 || h&2 == 0 && u == 5 {
			return px.Gold[3]
		}
		if h&12 == 0 && u > 3 && u < 8 && v > 0 && v < 4 {
			return px.Gold[4]
		}
		return px.Green[2]
	}},
}

// tileRow: rows of tiles get higher towards the viewer; number of the row and of the line in it.
func tileRow(y int) [2]int {
	for i, a := 0, 0; ; i++ {
		h := 2 + i
		if y < a+h {
			return [2]int{i, y - a}
		}
		a += h
	}
}

func boards(x, y int, r []uint8, k int) uint8 {
	q := tileRow(y)
	if q[1] == 0 {
		return r[k-1]
	}
	if (x+hash(q[0], 0, 4)%40)%46 == 0 {
		return r[k-1]
	}
	if q[1] == 2 && hash((x+q[0]*13)/7, q[0], 5)%5 == 0 {
		return r[min(k+1, len(r)-1)]
	}
	return r[k]
}

func wallStyle(id string) func(x, y, h int) uint8 {
	for i := range wallStyles {
		if wallStyles[i].ID == id {
			return wallStyles[i].f
		}
	}
	return wallStyles[0].f
}

func floorStyle(id string) func(x, y int) uint8 {
	for i := range floorStyles {
		if floorStyles[i].ID == id {
			return floorStyles[i].f
		}
	}
	return floorStyles[0].f
}
