package game

import "strings"

// Thirty experiments, and a few places to begin with. An experiment is written down like a recipe: what stands in the tank, what he may
// use, what should come of it, and a way to do it that the robot can follow.

type portion struct {
	m uint8
	n int
}

// wish is something that has to be true at the end.
type wish struct {
	kind       uint8
	m          uint8
	n          int
	x, y, w, h int
}

const (
	wishHave uint8 = iota // at least so much of it in a part of the tank
	wishMost              // at most so much
	wishLit               // so many lamps shine
	wishSwim              // so many fish are where they belong
	wishDry               // no ant has wet feet
	wishSafe              // nobody got the current
)

// deed is one move of the robot.
type pourStep struct {
	what           string
	m              uint8
	x0, y0, x1, y1 int
	r, n           int
}

type trial struct {
	Group     int
	Name, Say Tx
	Map       string
	Kit       []portion
	Want      []wish
	Hold      int
	Best      [2]int // what he may use for three stars, for two
	Pull      bool   // he may turn the world
	Wind      bool
	Hand      [4]int // where he can reach; no width: everywhere
	Do        []pourStep
}

type backPic struct { // a picture on the back of the glass
	name string
	x, y int
}

var trials []*trial

var trialGroups = [5]Tx{T("Downhill", "往低处走"), T("Hot and cold", "忽冷忽热"), T("Under current", "通上电"), T("Alive", "活的"), T("Something is off", "不太对劲")}

// The prize for a whole row.
var trialPrizes = [5]string{"snowglobe", "terrarium", "globe", "bonsai", "scope"}

func matterByID(id string) uint8 {
	for i := range stuff {
		if stuff[i].ID == id {
			return uint8(i)
		}
	}
	panic("tank: what is " + id + "?")
}

// digits reads "12", "-3" and lists like "12,30".
func digits(s string) (l []int) {
	n, sign := 0, 1
	for _, ch := range s + "," {
		switch {
		case ch == ',':
			l = append(l, n*sign)
			n, sign = 0, 1
		case ch == '-':
			sign = -1
		case ch >= '0' && ch <= '9':
			n = n*10 + int(ch-'0')
		default:
			panic("tank: no number: " + s)
		}
	}
	return
}

func setTrials() {
	trials = nil
	var q *trial
	for _, line := range strings.Split(strings.TrimSpace(trialText), "\n") {
		if line == "" {
			continue
		}
		if line[0] == '=' {
			f := strings.Split(line[2:], "|")
			q = &trial{Group: digits(f[0])[0] - 1, Name: T(f[1], f[2]), Say: T(f[3], f[4]), Hold: 30}
			trials = append(trials, q)
			continue
		}
		f := strings.Fields(line)
		n := func(i int) int { return digits(f[i])[0] }
		switch f[0] {
		case "kit":
			for i := 1; i+1 < len(f); i += 2 {
				q.Kit = append(q.Kit, portion{matterByID(f[i]), n(i + 1)})
			}
		case "want":
			var s wish
			switch f[1] {
			case "have", "most":
				a, b := digits(f[4]), digits(f[5])
				s = wish{wishHave, matterByID(f[2]), n(3), a[0], a[1], b[0], b[1]}
				if f[1] == "most" {
					s.kind = wishMost
				}
			case "lit":
				s = wish{kind: wishLit, m: mtLamp, n: n(2)}
			case "swim":
				s = wish{kind: wishSwim, m: mtFish, n: n(2)}
			case "dry":
				s = wish{kind: wishDry, m: mtAnt}
			case "safe":
				s = wish{kind: wishSafe, m: mtFish}
			}
			q.Want = append(q.Want, s)
		case "hold":
			q.Hold = n(1)
		case "best":
			q.Best = [2]int{n(1), n(2)}
		case "laws":
			q.Pull, q.Wind = q.Pull || f[1] == "pull", q.Wind || f[1] == "wind"
		case "hand":
			a, b := digits(f[1]), digits(f[2])
			q.Hand = [4]int{a[0], a[1], b[0], b[1]}
		case "do":
			d := pourStep{what: f[1], n: 1}
			switch f[1] {
			case "wait":
				d.n = n(2)
			case "pull", "wind":
				d.r = n(2)
			default:
				a, b := digits(f[2]), digits(f[3])
				d = pourStep{"pour", matterByID(f[1]), a[0], a[1], b[0], b[1], n(4), n(5)}
			}
			q.Do = append(q.Do, d)
		default:
			q.Map += line + "\n"
		}
	}
}

// build puts into the tank what a map says. It gives the pictures on the back and the lamps.
func (q *tank) build(text string) (pics []backPic, lamps [][2]int) {
	rect := func(k uint8, x, y, w, h int, over bool) {
		for j := max(y, 0); j < min(y+h, tankH); j++ {
			for i := max(x, 0); i < min(x+w, tankW); i++ {
				if o := q.at(i, j); over || q.m[o] == mtNone {
					q.put(o, k)
				}
			}
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		var v [][]int
		for _, s := range f[1:] {
			if c := s[0]; c >= '0' && c <= '9' || c == '-' {
				v = append(v, digits(s))
			}
		}
		switch f[0] {
		case "fill":
			rect(matterByID(f[1]), v[0][0], v[0][1], v[1][0], v[1][1], false)
		case "line":
			k, r := matterByID(f[1]), v[2][0]
			x0, y0, x1, y1 := v[0][0], v[0][1], v[1][0], v[1][1]
			d := max(abs(x1-x0), abs(y1-y0), 1)
			for t := range d + 1 {
				rect(k, x0+(x1-x0)*t/d-r, y0+(y1-y0)*t/d-r, 2*r+1, 2*r+1, true)
			}
		case "disc":
			k, cx, cy, rx, ry := matterByID(f[1]), v[0][0], v[0][1], v[1][0], v[1][1]
			for y := -ry; y <= ry; y++ {
				for x := -rx; x <= rx; x++ {
					if x*x*ry*ry+y*y*rx*rx <= rx*rx*ry*ry {
						rect(k, cx+x, cy+y, 1, 1, true)
					}
				}
			}
		case "cup":
			k, x, y, w, h, t := matterByID(f[1]), v[0][0], v[0][1], v[1][0], v[1][1], v[2][0]
			rect(k, x, y, t, h, true)
			rect(k, x+w-t, y, t, h, true)
			rect(k, x, y+h-t, w, t, true)
		case "drop", "tap":
			k := matterByID(f[1])
			for i := range v[1][0] {
				if x, y := v[0][0]+i*v[2][0], v[0][1]; x >= 0 && x < tankW {
					o := q.at(x, y)
					if f[0] == "tap" { // one that only drips
						q.put(o, mtSpring)
						q.v[o], q.s[o] = k, 1
					} else {
						q.put(o, k)
					}
				}
			}
		case "bat":
			rect(mtBattery, v[0][0], v[0][1], 7, 7, true)
		case "lamp":
			rect(mtLamp, v[0][0], v[0][1], 7, 7, true)
			lamps = append(lamps, [2]int{v[0][0], v[0][1]})
		case "pic":
			pics = append(pics, backPic{f[1], v[0][0], v[0][1]})
		case "pull":
			q.lean(v[0][0])
		case "wind":
			q.wind = v[0][0]
		default:
			rect(matterByID(f[0]), v[0][0], v[0][1], v[1][0], v[1][1], true)
		}
	}
	return
}

// What a wish has come to: how much there is, and whether it is enough.
func (q *tank) wishes(s *wish, lamps [][2]int) (n int, ok bool) {
	switch s.kind {
	case wishHave:
		n = q.count(s.m, s.x, s.y, s.w, s.h)
		return n, n >= s.n
	case wishMost:
		n = q.count(s.m, s.x, s.y, s.w, s.h)
		return n, n <= s.n
	case wishLit:
		for _, l := range lamps {
			n += b2i(q.e[q.at(l[0]+3, l[1]+3)] > 0)
		}
		return n, n >= s.n
	case wishSwim:
		for i, k := range q.m {
			n += b2i(k == mtFish && q.v[i]&32 == 0)
		}
		return n, n >= s.n
	case wishDry:
		return q.wet, q.wet == 0
	}
	return q.hurt, q.hurt == 0
}

// The places to begin with, for whoever does not know yet what to draw.
type tankScene struct {
	ID   string
	Name Tx
	Note Tx
	Map  string
	Back int
}

var tankScenes []tankScene

func setTankScenes() {
	tankScenes = []tankScene{
		{"empty", T("An empty tank", "空空的缸"), T("Everything is still possible.", "什么都还有可能。"), "", 0},
		{"hills", T("Hills in the rain", "雨里的小山"), T("Give it some seeds.", "撒几粒种子试试。"), `
disc earth 40,150 70,40
disc earth 200,152 74,46
disc rock 200,170 60,50
fill water 86,128 60,16
tap water 6,2 20 12
drop seed 30,108 4 6
drop seed 190,104 4 8
drop ant 210,100 4 6`, 0},
		{"sea", T("Under the sea", "海底"), T("Three fish live here. They have not noticed anything.", "这儿住着几条鱼。它们什么都没发现。"), `
disc sand 60,150 80,22
disc sand 190,152 70,18
disc rock 206,138 16,18
line plant 40,130 36,104 0
line plant 52,130 56,96 0
line plant 150,138 146,112 0
line plant 158,138 162,100 0
fill water 0,40 240,104
drop fish 60,70 7 22`, 0},
		{"volcano", T("A volcano", "火山岛"), T("It has only cleared its throat so far.", "它目前只是清了清嗓子。"), `
line rock 60,143 104,62 6
line rock 180,143 136,62 6
line rock 70,143 108,80 8
line rock 170,143 132,80 8
wall 104,140 32,4
fill lava 112,74 16,66
tap lava 116,72 5 2
fill water 0,124 240,20
drop seed 30,120 3 6`, 1},
		{"night", T("A winter's night", "雪夜小屋"), T("The lights are on. Somebody is at home.", "灯亮着，有人在家。"), `
earth 0,132 240,12
wood 40,96 3,36
wood 90,96 3,36
line wood 34,98 66,72 1
line wood 66,72 98,98 1
wood 40,112 53,2
lamp 63,102
bat 78,125
metal 66,109 1,20
metal 66,128 12,1
wood 160,104 3,28
wood 204,104 3,28
line wood 154,106 183,84 1
line wood 183,84 212,106 1
lamp 180,108
bat 192,125
metal 183,115 1,14
metal 183,128 9,1
line plant 126,131 126,92 0
line plant 118,120 134,120 0
line plant 120,110 132,110 0
line plant 122,100 130,100 0
tap snow 5,2 24 10`, 2},
	}
}

// ---- the thirty

const trialText = `
= 1|A hole in the gutter|水槽漏了|The glass is over there. The water does not know that yet.|杯子在那边，水还不知道。
line wood 8,40 82,52 1
line wood 96,54 158,64 1
cup glass 146,92 46,52 3
kit wood 60 water 1200
want have water 500 149,95 40,46
best 800 1000
do wood 82,51 97,54 1 16
do water 20,28 20,28 2 70
do wait 500
= 1|The clever bird|口渴的皮皮|Pip is thirsty. The water stands too low, and Pip does not dive.|皮皮口渴了。水太低，皮皮又不会潜水。
cup glass 96,70 44,74 3
fill water 99,96 38,45
pic k_pip 96,70
kit sand 1000
want have water 60 99,71 38,8
best 820 920
do sand 118,56 118,56 1 125
do wait 500
= 1|Only the oil, please|只要油|The salad wants oil. Of water it has had enough.|沙拉只要油，水它喝够了。
glass 50,40 3,60
cup glass 50,60 70,40 3
cup glass 114,104 56,40 3
fill water 53,80 64,17
fill oil 53,66 64,14
kit water 1200
want have oil 400 117,107 50,34
want most water 40 117,107 50,34
best 960 1080
do water 84,54 84,54 2 84
do wait 500
= 1|Rain on the biscuits|下雨了|Keep the biscuits dry for ten seconds.|让饼干在雨里干上十秒。
tap water 6,3 24 10
wood 98,116 44,3
wood 102,119 3,24
wood 135,119 3,24
fill crumbs 106,108 28,8
kit wood 150
want have crumbs 180 98,100 44,16
want most water 4 98,100 44,16
hold 600
best 90 120
do wood 90,92 120,82 0 20
do wood 120,82 150,92 0 20
do wait 900
= 1|One drop is enough|一滴就够|The cup is large. The coffee is nearly finished.|杯子很大，咖啡只剩一点点。
cup glass 92,84 58,60 3
kit spring 8 coffee 14
want have coffee 600 95,87 52,54
best 13 18
do spring 117,50 122,50 0 6
do coffee 120,47 120,47 1 1
do wait 900
= 1|Nobody may stir|不许搅拌|Salt water at the bottom, sweet water above it, oil on top.|最下面盐水，中间淡水，最上面油。
cup glass 94,64 50,80 3
kit water 700 salt 160 oil 340
want have oil 120 97,112 44,14
want have water 120 97,126 44,9
want have brine 90 97,135 44,6
hold 90
best 860 1000
do water 118,50 118,50 2 48
do wait 60
do salt 112,50 124,50 0 9
do wait 300
do oil 118,50 118,50 2 16
do wait 500
= 2|Only ice and fire|只用冰和火|Light the lamp. There is nothing else in the house.|把灯点亮。家里只剩这两样了。
cup wall 90,92 60,52 4
bat 94,133
lamp 139,133
kit ice 260 fire 420
want lit 1
hold 60
best 460 580
do ice 102,110 137,110 1 20
do fire 102,114 137,114 1 12
do wait 60
do fire 137,113 102,113 1 12
do wait 60
do fire 102,112 137,112 1 12
do wait 300
= 2|A window|一块窗玻璃|Sand is halfway there. It only needs some warmth.|沙子已经成功了一半，只差一点热情。
wall 84,118 72,4
wall 84,104 4,14
wall 152,104 4,14
wall 100,122 4,22
wall 136,122 4,22
kit sand 200 lava 200
want have glass 50 88,100 64,18
best 270 340
do sand 90,96 150,96 0 24
do wait 20
do sand 150,96 90,96 0 24
do wait 30
do lava 90,92 150,92 0 24
do wait 20
do lava 150,92 90,92 0 24
do wait 900
= 2|A cloud to order|订一朵云|The seeds upstairs are thirsty. The water lives downstairs.|楼上的种子渴了，水住在楼下。
cup wall 90,112 50,32 4
fill water 94,118 42,22
line wall 96,44 200,22 1
wall 94,44 3,22
wall 199,22 3,30
wood 146,84 56,3
fill earth 148,78 52,6
drop seed 156,77 4 12
kit lava 260
want have plant 12 146,40 56,38
best 170 220
do lava 114,108 114,108 1 24
do wait 1800
= 2|The ice palace|冰雕展|Lava is coming down the hill. Keep the palace cold for fifteen seconds.|岩浆下山了。让冰雕再撑十五秒。
line wall 0,40 150,92 1
fill lava 58,50 22,8
tap lava 50,46 3 4
ice 156,108 50,36
ice 156,98 8,10
ice 177,94 8,14
ice 198,98 8,10
kit water 320
want have ice 2020 150,90 62,54
hold 900
best 220 270
do water 60,42 86,50 1 32
do wait 1100
= 2|Salt from the sea|晒盐|There is salt in the sea. Somewhere.|海里有盐。反正就在里面。
cup wall 70,104 100,40 4
fill brine 74,124 92,16
kit oil 420 fire 60
want have salt 50 74,104 92,36
best 360 420
do oil 80,112 160,112 1 36
do wait 40
do fire 82,120 90,120 1 6
do wait 500
= 2|The missing piece of wall|补墙|A piece of the wall is missing. Earth, water and fire are here.|墙缺了一截。土、水和火都在这儿。
wall 40,112 68,32
wall 132,112 68,32
kit earth 300 water 160 fire 500
want have wall 40 108,112 24,32
best 420 560
do earth 112,120 128,120 1 14
do wait 50
do water 112,120 128,120 1 6
do wait 160
do fire 109,136 130,136 1 14
do wait 60
do earth 112,120 128,120 1 9
do wait 50
do water 112,120 128,120 1 4
do wait 160
do fire 109,132 130,132 1 14
do wait 60
do fire 130,131 109,131 1 14
do wait 200
= 3|Over the wall|翻过墙去|The battery is on this side. The lamp is on that one.|电池在这边，灯在那边。
wall 30,100 20,44
bat 37,93
wall 112,64 12,80
wall 190,84 20,60
lamp 197,77
kit metal 460
want lit 1
hold 60
best 230 330
do metal 44,95 110,61 0 40
do metal 110,61 126,61 0 10
do metal 126,61 196,80 0 40
do wait 300
= 3|Please do not shock the fish|别电到鱼|The lamp should shine. The fish would rather not notice.|灯要亮，鱼最好什么都不知道。
cup glass 40,92 160,52 3
fill water 43,100 154,41
drop fish 70,120 4 32
wall 10,96 24,48
bat 19,89
wall 206,96 24,48
lamp 214,89
wall 90,0 60,94
kit metal 460
want lit 1
want safe
hold 90
best 230 330
do metal 26,91 84,91 0 30
do metal 84,91 89,96 0 6
do metal 89,96 151,96 0 30
do metal 151,96 156,91 0 6
do metal 156,91 213,91 0 30
do wait 300
= 3|Not enough metal|金属不够用|The metal reaches halfway. The sea reaches everywhere.|金属只够一半的路，海水哪儿都到得了。
wall 10,76 20,68
bat 16,69
wall 210,76 20,68
lamp 217,69
cup wall 50,96 140,20 4
wall 70,116 6,28
wall 164,116 6,28
kit metal 150 water 900
want lit 1
hold 60
best 560 700
do metal 23,72 31,72 0 8
do metal 31,72 55,94 0 24
do metal 55,95 55,110 0 10
do metal 216,72 208,72 0 8
do metal 208,72 184,94 0 24
do metal 184,95 184,110 0 10
do water 120,90 120,90 2 36
do wait 500
= 3|From a safe distance|站远一点|The glass wants the water. Between them there is a piece of wood, and a reason to stand back.|杯子想要水。中间隔着一块木头，还有一个“请后退”的理由。
line wall 74,18 112,56 1
wall 110,56 3,12
cup wall 130,22 76,46 3
wood 130,57 3,8
wood 113,65 17,3
fill water 133,28 70,37
cup glass 88,98 62,46 3
kit powder 200 lava 12
hand 60,0 44,30
want have water 500 91,101 56,40
best 130 170
do powder 79,14 79,14 1 18
do wait 120
do lava 79,14 79,14 0 4
do wait 900
= 3|Off and on again|关掉再打开|Twelve glitches live in this box. One spark would do, if only it got around.|箱子里住着十二个乱码。一个火花就够了，只要它能传遍整个箱子。
cup glass 80,84 80,60 3
drop glitch 88,137 12 6
kit water 1000 spark 6
want most glitch 0 0,0 240,144
best 720 860
do water 120,76 120,76 2 60
do wait 60
do spark 120,137 120,137 1 1
do wait 60
do spark 100,138 100,138 1 1
do wait 60
do spark 140,138 140,138 1 1
do wait 60
do spark 120,139 120,139 1 1
do wait 60
do spark 110,139 110,139 1 1
do wait 300
= 3|The tree|圣诞树|Six lamps, one battery and not much metal.|六盏灯，一块电池，金属不多。
pic y_xmastree 120,143
bat 117,137
lamp 98,112
lamp 134,108
lamp 106,88
lamp 128,82
lamp 112,64
lamp 117,42
kit metal 340
want lit 6
hold 60
best 165 230
do metal 120,136 120,49 0 40
do metal 119,115 105,115 0 10
do metal 121,111 133,111 0 10
do metal 119,91 113,91 0 6
do metal 121,85 127,85 0 6
do metal 119,67 119,67 0 1
do wait 300
= 4|Dry feet|别湿了脚|The ants want to go over to the crumbs. None of them wants to swim.|蚂蚁想去对面吃饼干屑，可谁也不想游泳。
wall 0,100 84,44
wall 156,100 84,44
fill water 84,110 72,34
fill crumbs 176,96 30,4
drop ant 14,99 8 7
kit wood 140
want have ant 3 156,60 84,40
want dry
best 90 120
do wood 82,99 158,99 0 40
do wait 2400
= 4|Patience|种一朵花|A seed, some earth, some water and a little time.|一粒种子，一点土，一点水，再等一会儿。
cup wall 104,110 34,34 4
kit earth 360 seed 6 water 260
want have flower 4 60,20 120,90
best 250 340
do earth 120,100 120,100 1 28
do wait 40
do seed 116,120 116,120 0 1
do seed 120,120 120,120 0 1
do seed 125,120 125,120 0 1
do wait 30
do water 120,112 120,112 1 9
do wait 1200
= 4|The frozen fish|冻住的鱼|It is cold in there. No fire, please. The fish are still needed.|里面很冷。别用火，鱼还要呢。
cup glass 84,90 72,54 3
ice 92,108 56,33
drop fish 106,115 3 14
kit salt 600
want swim 3
best 380 480
do salt 100,100 140,100 1 58
do wait 900
= 4|Good news travels fast|好消息传得快|Two ants and nothing to eat. Make it ten ants.|两只蚂蚁，什么吃的都没有。把它们变成十只。
drop ant 104,143 2 32
kit crumbs 160
want have ant 10 0,0 240,144
best 90 120
do crumbs 100,138 140,138 0 40
do wait 200
do crumbs 140,138 100,138 0 40
do wait 2400
= 4|Up to the moon|够到月亮|A vine goes where the water is. The moon is up there.|藤往有水的地方长。月亮在上面。
pic z_moon 120,36
cup wall 104,120 34,24 4
fill earth 108,130 26,10
drop seed 116,129 2 8
kit water 700
want have plant 3 96,20 48,26
best 420 560
do water 120,112 120,112 1 8
do wait 300
do water 114,84 126,84 1 9
do wait 200
do water 126,70 114,70 1 9
do wait 200
do water 114,58 126,58 1 9
do wait 200
do water 126,48 114,48 1 9
do wait 200
do water 114,42 126,42 1 9
do wait 200
do water 126,38 114,38 1 9
do wait 300
= 4|Coffee for the roses|玫瑰的早餐|They will not open before their first coffee.|不喝上第一口咖啡，谁也不肯开。
line plant 60,143 54,96 0
line plant 57,120 44,106 0
line plant 58,128 72,110 0
line plant 120,143 122,84 0
line plant 121,116 104,98 0
line plant 121,106 138,90 0
line plant 182,143 186,98 0
line plant 183,126 170,110 0
line plant 184,118 200,104 0
kit coffee 260
want have flower 50 30,70 180,74
best 150 200
do coffee 46,80 74,80 1 6
do coffee 106,72 138,72 1 7
do coffee 170,82 200,82 1 6
do wait 600
= 5|A happy new year|新年快乐|The sky is empty. That can be changed.|天上空空的。这好办。
wall 20,130 30,14
wall 62,122 24,22
wall 100,134 34,10
wall 150,126 26,18
wall 190,132 30,12
kit firework 14 spark 10
want have confetti 100 0,0 240,96
hold 5
best 10 14
do firework 34,128 34,128 0 1
do firework 74,120 74,120 0 1
do firework 116,132 116,132 0 1
do firework 162,124 162,124 0 1
do firework 204,130 204,130 0 1
do wait 10
do spark 34,129 34,129 0 1
do spark 74,121 74,121 0 1
do spark 116,133 116,133 0 1
do spark 162,125 162,125 0 1
do spark 204,131 204,131 0 1
do wait 300
= 5|A fuse with gaps|断断续续的引线|Light it at the left. The surprise waits at the right.|从左边点火，惊喜在右边。
wall 10,110 220,4
fill powder 20,109 40,1
fill powder 76,109 36,1
fill powder 128,109 36,1
fill powder 180,109 18,1
drop firework 204,109 6 2
kit powder 60 spark 2
hand 0,90 180,30
want have confetti 30 100,0 140,108
hold 5
best 51 58
do powder 60,109 75,109 0 10
do powder 112,109 127,109 0 10
do powder 164,109 179,109 0 10
do spark 21,109 21,109 0 1
do wait 400
= 5|Which way is down?|哪边是下|The glass stays where it is. The world can be turned.|杯子不动，世界可以转。
laws pull
wall 60,12 120,4
wall 60,128 120,4
wall 60,12 4,120
wall 176,12 4,120
wall 64,50 87,4
wall 147,42 4,8
wall 90,90 86,4
wall 90,82 4,8
wall 146,120 4,8
fill water 64,44 50,6
want have water 120 150,94 26,34
best 5 7
do wait 10
do pull 3
do wait 200
do pull 0
do wait 200
do pull 1
do wait 200
do pull 0
do wait 200
do pull 3
do wait 300
= 5|Chaff and wheat|风选|Sand to the left, snow to the right. Nobody said it has to be done by hand.|沙子去左边，雪去右边。没人说一定要用手挑。
laws wind
cup glass 40,100 44,44 3
cup glass 100,100 100,44 3
hand 44,4 34,24
kit sand 200 snow 200
want have sand 90 43,103 38,38
want have snow 45 103,103 94,38
want most snow 15 43,103 38,38
best 230 300
do wind 3
do sand 60,14 60,14 1 18
do wait 20
do snow 60,14 60,14 2 34
do wait 1200
= 5|A wire of water|水做的电线|Nothing falls down here. Not even water.|这里什么都不会往下掉，水也不会。
pull 4
bat 60,70
lamp 170,70
kit water 500
want lit 1
hold 60
best 340 420
do water 68,73 168,73 1 30
do wait 400
= 5|And then …|然后就……|Everything is ready. Nearly everything. Then one spark.|都准备好了。差不多都准备好了。然后，一个火花。
cup wall 30,18 80,34 3
wood 44,49 16,3
fill water 33,30 74,19
line wall 36,60 96,74 1
line wall 110,77 170,90 1
wall 34,52 3,10
wall 44,58 18,2
fill powder 46,55 14,3
metal 4,57 42,1
cup glass 164,108 60,36 3
bat 167,134
lamp 214,134
pic y_scarecrow 126,143
kit wood 70 spark 2
want lit 1
hold 60
best 52 64
do wood 96,73 110,76 1 16
do wait 20
do spark 6,57 6,57 0 1
do wait 1200
`
