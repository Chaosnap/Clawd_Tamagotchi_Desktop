package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Painting. A canvas of 64 x 44, a tin with 45 colours and twelve tools. One can begin with nothing, with one of one's own photographs,
// or with a page of the colouring book. Neighbours ask for pictures; what they wish can be read off the canvas while one paints.

const (
	ptW = 64
	ptH = 44
	ptN = ptW * ptH
)

var (
	paints  [45]uint8  // the tin: nine columns from dark to light, five in each
	paintOf [256]uint8 // the place of a colour in the tin, from 1 on
	paper   uint8      // what the canvas looks like before
)

// The columns of the tin.
const (
	ptGrey = iota
	ptBrown
	ptRed
	ptOrange
	ptGold
	ptGreen
	ptSea
	ptBlue
	ptViolet
)

func setEasel() {
	paper = px.Wood[8]
	paints = [45]uint8{
		px.Ink[0], px.Ink[3], px.Grey[3], px.Grey[5], px.Grey[7],
		px.Wood[0], px.Wood[2], px.Wood[4], px.Wood[6], px.Wood[8],
		px.Red[1], px.Red[3], px.Red[5], px.Red[6], px.Pink[5],
		px.Crab[0], px.Crab[2], px.Crab[3], px.Orange[3], px.Crab[6],
		px.Gold[1], px.Gold[2], px.Gold[3], px.Gold[4], px.Gold[5],
		px.Green[1], px.Green[2], px.Green[3], px.Green[5], px.Green[6],
		px.Sea[1], px.Sea[2], px.Sea[4], px.Mint[2], px.Sea[6],
		px.Blue[1], px.Blue[3], px.Blue[4], px.Blue[6], px.Blue[7],
		px.Purple[0], px.Purple[2], px.Purple[4], px.Pink[3], px.Pink[4],
	}
	for i, k := range paints {
		paintOf[k] = uint8(i + 1)
	}
	for _, l := range strings.Split(strings.TrimSpace(orderText), "\n") {
		f := strings.Split(l, "|")
		o := order{Who: f[0], Ask: T(f[2], f[3]), Thanks: T(f[4], f[5])}
		for _, s := range strings.Split(f[1], ",") {
			k := strings.Fields(s)
			n := 0
			if len(k) > 1 {
				n, _ = strconv.Atoi(k[1])
			}
			o.Wish = append(o.Wish, demand{k[0], n})
		}
		orders = append(orders, o)
	}
	for _, l := range strings.Split(strings.TrimSpace(titleText), "\n") {
		f := strings.Split(l, "|")
		titles[f[0]] = append(titles[f[0]], T(f[1], f[2]))
	}
}

func bright(c uint32) int { return (int(c&255)*3 + int(c>>8&255)*5 + int(c>>16&255)*2) / 10 }

// nearest finds the paint that comes closest to a colour.
func nearest(c uint32) uint8 {
	best, at := 1<<30, 0
	for i, k := range paints {
		p := px.Pal[k]
		r, g, b := int(c&255)-int(p&255), int(c>>8&255)-int(p>>8&255), int(c>>16&255)-int(p>>16&255)
		if d := r*r*3 + g*g*5 + b*b*2; d < best {
			best, at = d, i
		}
	}
	return paints[at]
}

// blank is a new canvas.
func blank() []uint8 {
	p := make([]uint8, ptN)
	for i := range p {
		p[i] = paper
	}
	return p
}

// stampOn puts a picture on a canvas, in the colours of the tin; x, y is its middle.
func stampOn(p []uint8, q *px.Pic, x, y int, flip bool) {
	var tin [256]uint8
	x0, y0, w, h := q.Bounds()
	for j := range h {
		for i := range w {
			k := q.P[(y0+j)*q.Stride+x0+i]
			if flip {
				k = q.P[(y0+j)*q.Stride+x0+w-1-i]
			}
			a, b := x-w/2+i, y-h/2+j
			if k == 0 || a < 0 || b < 0 || a >= ptW || b >= ptH {
				continue
			}
			if tin[k] == 0 {
				tin[k] = nearest(px.Pal[k] & 0xFFFFFF)
			}
			p[b*ptW+a] = tin[k]
		}
	}
}

// calm lets every dot become what most of those around it are, so that there are areas instead of grain.
func calm(p []uint8, times int) {
	for range times {
		q := slices.Clone(p)
		for y := range ptH {
			for x := range ptW {
				var l [9]uint8
				n := 0
				for d := range 9 {
					a, b := x+d%3-1, y+d/3-1
					if a >= 0 && b >= 0 && a < ptW && b < ptH {
						l[n] = q[b*ptW+a]
						n++
					}
				}
				best, most := q[y*ptW+x], 0
				for _, k := range l[:n] {
					c := 0
					for _, o := range l[:n] {
						c += b2i(o == k)
					}
					if c > most {
						best, most = k, c
					}
				}
				if most > n/2 {
					p[y*ptW+x] = best
				}
			}
		}
	}
}

// fromPhoto turns a photograph into large flat areas.
func fromPhoto(c *px.Canvas) []uint8 {
	t := shrink(c, 0, 0, c.W, c.H, ptW, ptH)
	var sum, gain [3]int
	for _, v := range t.P {
		for k := range sum {
			sum[k] += int(v >> (8 * k) & 255)
		}
	}
	grey := (sum[0] + sum[1] + sum[2]) / 3
	for k := range gain { // evening light and moonlight go away by half, or everything would be of one colour
		gain[k] = clamp((256+grey*256/max(sum[k], 1))/2, 200, 340)
	}
	p := make([]uint8, ptN)
	for i, v := range t.P {
		var q [3]int
		for k := range q {
			q[k] = min(int(v>>(8*k)&255)*gain[k]>>8, 255)
		}
		p[i] = nearest(px.RGB(q[0], q[1], q[2]))
	}
	calm(p, 2)
	return p
}

// ---- the colouring book

var bookNames = []struct {
	ID   string
	Name Tx
}{{"hill", T("Evening on the hill", "山坡上的傍晚")}, {"snail", T("The snail", "蜗牛")}, {"house", T("A small house", "小房子")}, {"balloon", T("Up and away", "升空")}, {"lighthouse", T("The lighthouse", "灯塔")},
	{"coffee", T("Still hot", "还烫着")}, {"cat", T("Do not disturb", "请勿打扰")}, {"sunflower", T("Sunflower", "向日葵")}, {"lake", T("The lake at night", "夜里的湖")}, {"fish", T("Somebody orange", "橙色的那位")},
	{"windmill", T("Windmill", "风车")}, {"cactus", T("Very far south", "很南很南的地方")}, {"snowman", T("Winter guest", "冬天的客人")}, {"wave", T("The wave", "浪")}, {"whale", T("Whale under stars", "星星底下的鲸")},
	{"train", T("The evening train", "傍晚的火车")}, {"rocket", T("Rocket", "火箭")}, {"mushroom", T("To let, with garden", "带花园，出租")}, {"pagoda", T("Above the clouds", "云上")}, {"ufo", T("Good evening", "晚上好")}}

// pageOf is a page of the book: which area every dot belongs to, and which colour an area should have.
type pageOf struct {
	area  []int16 // of every dot, -1: too small to be coloured, it is there already
	keys  []uint8 // the colours in the order of their numbers
	want  []uint8 // of every area: a number, from 0 on
	size  []int
	at    [][2]int // where the number stands
	roomy []bool   // is there enough room for it?
}

func bookPage(id string) (q *pageOf, p []uint8) {
	s := px.Get("pt_book_" + id).F[0]
	src := make([]uint8, ptN)
	for y := range ptH {
		for x := range ptW {
			src[y*ptW+x] = s.Get(x-s.AX, y-s.AY)
		}
	}
	q, p = &pageOf{area: make([]int16, ptN)}, blank()
	for i := range q.area {
		q.area[i] = -2
	}
	var lots [][]int
	used := map[uint8]bool{}
	for i := range src {
		if q.area[i] == -2 {
			l := patchOf(src, i)
			for _, k := range l {
				q.area[k] = -1
			}
			lots = append(lots, l)
			used[src[i]] = used[src[i]] || len(l) > 3
		}
	}
	for _, k := range paints { // the numbers go along the tin
		if used[k] {
			q.keys = append(q.keys, k)
		}
	}
	for _, l := range lots {
		no := int16(len(q.want))
		if len(l) < 4 {
			no = -1
		}
		for _, k := range l {
			if q.area[k] = no; no < 0 {
				p[k] = src[k]
			}
		}
		if no < 0 {
			continue
		}
		q.want = append(q.want, uint8(slices.Index(q.keys, src[l[0]])))
		q.size = append(q.size, len(l))
		x, y, room := middle(l)
		q.at = append(q.at, [2]int{x, y})
		q.roomy = append(q.roomy, room)
	}
	return
}

// patchOf collects everything of one colour that hangs together.
func patchOf(p []uint8, at int) []int {
	seen := make([]bool, ptN)
	l := []int{at}
	seen[at] = true
	for n := 0; n < len(l); n++ {
		i := l[n]
		for _, d := range [4]int{-ptW, 1, ptW, -1} {
			k := i + d
			if k < 0 || k >= ptN || (d == 1 || d == -1) && k/ptW != i/ptW || seen[k] || p[k] != p[at] {
				continue
			}
			seen[k] = true
			l = append(l, k)
		}
	}
	return l
}

// middle finds the dot of an area that is farthest from its edge; the number takes two by two.
func middle(l []int) (x, y int, room bool) {
	in := make(map[int]bool, len(l))
	for _, i := range l {
		in[i] = true
	}
	far := func(i int) (n int) {
		for r := 1; r < 12; r++ {
			for _, d := range [8][2]int{{-r, 0}, {r + 1, 0}, {0, -r}, {0, r + 1}, {-r, r + 1}, {r + 1, r + 1}, {-r, -r}, {r + 1, -r}} {
				a, b := i%ptW+d[0], i/ptW+d[1]
				if a < 0 || b < 0 || a >= ptW || b >= ptH || !in[b*ptW+a] {
					return
				}
			}
			n = r
		}
		return
	}
	best := -1
	for _, i := range l {
		two := i%ptW < ptW-1 && in[i+1] && in[i+ptW] && in[i+ptW+1]
		n := far(i)*2 + b2i(two)
		if n > best {
			best, x, y, room = n, i%ptW, i/ptW, two
		}
	}
	return
}

// ---- what neighbours would like to have on the wall

type demand struct {
	Kind string
	N    int
}

type order struct {
	Who         string
	Wish        []demand
	Ask, Thanks Tx
}

var orders []order

const orderText = `
moss|green 40,few 4|Something green, please. It must not be in a hurry.|想要一幅绿绿的、不着急的画。|I can look at this for weeks. I will.|这幅我能看上好几个星期。我真的会看。
moss|light 40,cols 5|My wall is bare in the morning, just when the light comes.|早上光一照进来，墙上空空的。来幅亮堂的吧。|Now the morning has something to do.|早晨总算有事可做了。
pagu|blue 45,cols 4|A sea for over the counter. People buy more near the sea.|要一片海，挂在柜台上面。靠海的地方，客人买得多。|Sold! I mean: thank you.|成交！我是说，谢谢。
pagu|gold 30,full|Something golden. It need not be real.|来点金灿灿的，不是真金也行。|It shines. The till is jealous.|真亮，收银机都嫉妒了。
pip|cols 8,full|As many colours as you have! I must tell everybody!|颜色越多越好！我好跟大家说！|I counted them on the way. I lost count!|路上我数了一遍，数乱了！
pip|blue 30,light 40|The sky, please. I should like to have it indoors, too.|画片天空吧，我想在屋里也看得见。|I flew right into it. That is praise!|我一头撞上去了。这是夸奖！
otto|blue 40,cols 3|A river. With room for the fish that one does not see.|画条河，给看不见的鱼留点地方。|There, on the left. That one has just not bitten.|看左边那条，刚刚没咬钩。
otto|orange 30,dark 15|Evening on the water, when nothing bites and it does not matter.|水边的傍晚，什么也没钓着，也没关系的那种。|Exactly that evening. I was there.|就是那个傍晚，我在场。
hoot|dark 55,cols 4|A night. The best hours are never painted.|请画一幅夜晚。最好的时辰总没人画。|At last a picture that is awake.|终于有一幅醒着的画了。
hoot|mirror,cols 3|Something symmetrical. The shelves have been asking for it.|来点对称的，书架们念叨很久了。|Left equals right. I have checked it twice.|左边等于右边，我核对了两遍。
bolt|mirror,few 4|REQUEST: SYMMETRICAL IMAGE. REASON: IT CALMS.|申请：对称图像。理由：看着安心。|DEVIATION: ZERO. SATISFACTION: HIGH.|偏差：零。满意度：高。
bolt|grey 35,cols 4|REQUEST: SOMETHING GREY. IT IS A VERY GOOD COLOUR.|申请：灰色的画。灰色是很好的颜色。|FILED UNDER: FAMILY PICTURES.|归档位置：全家福。
fern|green 30,red 6|A meadow, with something in it that blooms.|画片草地，里面要有开着花的。|It smells of nothing. I smell it anyway.|闻着没味道，可我还是闻到了。
fern|violet 25,cols 4|Lavender. Or whatever you think of when I say it.|薰衣草。或者你听见这三个字想到的东西。|I have hung it over the bunches. They are proud.|挂在草药束上面了，它们很得意。
kernel|orange 30,cols 3|(Looks at the orange paint. Looks at you.)|（看看橙色颜料，又看看你。）|(Purrs, and sits down with its back to the picture.)|（呼噜呼噜，背对着画坐下了。）
kernel|blank 45,cols 2|(Lies down on the white paper. Perhaps that is the idea.)|（趴在白纸上。也许这就是题目。）|(It likes the empty part best.)|（它最满意的是空着的那块。）
lumi|gold 20,dark 40|A light in the dark. Like a lamp, or like me.|黑暗里的一点光。像盏灯，或者像我。|I have flown round it three times. It is bright!|我绕着它飞了三圈，真亮！
lumi|red 30,cols 4|Something warm for the shop window.|橱窗里想放一幅暖和的。|The dresses look friendlier already.|衣服们看上去都和气多了。
null|blank 65,cols 2|A picture of me. It will not be much work.|画一张我吧，要画的地方不多。|A good likeness. Above all the left side.|很像，尤其是左半边。
null|violet 30,dark 40|Something for the darkest corner. It feels left out.|给最黑的那个角落来一幅吧，它觉得被冷落了。|The corner says thank you. It has never said anything before.|角落说谢谢。它以前从没说过话。
oracle|mirror,cols 5|You are going to paint something symmetrical. I am only saying.|你会画一幅对称的画。我只是说说。|I knew it. It surprised me all the same.|我早就知道，还是吃了一惊。
oracle|blue 25,gold 6,dark 30|Stars, on something deep.|星星，落在很深的东西上。|One of them has not been discovered yet. Now it has.|其中有一颗还没被发现。现在发现了。
`

var hueNames = map[string]Tx{"green": T("green", "绿色"), "blue": T("blue", "蓝色和青色"), "gold": T("yellow", "黄色"), "orange": T("orange", "橙色"), "red": T("red and pink", "红色和粉色"), "violet": T("violet", "紫色"), "grey": T("grey", "灰色")}

// hueOf tells to which family a paint belongs.
func hueOf(k uint8) string {
	i := int(paintOf[k]) - 1
	if i < 0 {
		return ""
	}
	switch i / 5 {
	case ptGrey:
		if i%5 > 0 && i%5 < 4 {
			return "grey"
		}
	case ptRed:
		return "red"
	case ptOrange:
		return "orange"
	case ptGold:
		return "gold"
	case ptGreen:
		return "green"
	case ptSea, ptBlue:
		return "blue"
	case ptViolet:
		if i%5 > 2 {
			return "red"
		}
		return "violet"
	}
	return ""
}

// sight is what can be read off a canvas.
type sight struct {
	hue         map[string]int // dots
	cols        int            // colours that cover twelve dots or more, the paper not among them
	dark, light int
	blank       int
	same        int // of a hundred dots so many look the same on both sides
}

func glance(p []uint8) (s sight) {
	s.hue = map[string]int{}
	var n [256]int
	for i, k := range p {
		n[k]++
		s.same += b2i(k == p[i/ptW*ptW+ptW-1-i%ptW])
	}
	for k, c := range n {
		if c == 0 {
			continue
		}
		if uint8(k) == paper {
			s.blank = c
			continue
		}
		s.hue[hueOf(uint8(k))] += c
		s.cols += b2i(c >= 12)
		if l := bright(px.Pal[k]); l < 92 {
			s.dark += c
		} else if l > 168 {
			s.light += c
		}
	}
	s.same = s.same * 100 / ptN
	return
}

// met tells whether a wish has come true, and how far it is: n of most.
func (q demand) met(s *sight) (ok bool, n, most int) {
	pc := func(c int) int { return (c*100 + ptN/2) / ptN }
	n, most = 0, q.N
	switch q.Kind {
	case "cols":
		n = s.cols
	case "few":
		return s.cols > 0 && s.cols <= q.N && pc(s.blank) < 90, s.cols, q.N
	case "dark":
		n = pc(s.dark)
	case "light":
		n = pc(s.light)
	case "blank":
		n = pc(s.blank)
		return n >= most && n < 99, n, most
	case "full":
		n, most = 100-pc(s.blank), 95
	case "mirror":
		if n, most = s.same, 97; pc(s.blank) > 85 {
			n = 0
		}
	default:
		n = pc(s.hue[q.Kind])
	}
	return n >= most, n, most
}

func (q demand) text() string {
	switch q.Kind {
	case "cols":
		return pick("at least "+num(q.N)+" colours", "至少 "+num(q.N)+" 种颜色")
	case "few":
		return pick("not more than "+num(q.N)+" colours", "最多 "+num(q.N)+" 种颜色")
	case "dark":
		return pick("dark: ", "深色 ") + num(q.N) + "%"
	case "light":
		return pick("light: ", "浅色 ") + num(q.N) + "%"
	case "blank":
		return pick("left empty: ", "留白 ") + num(q.N) + "%"
	case "full":
		return pick("nothing left empty", "不留白")
	case "mirror":
		return pick("left as right", "左右对称")
	}
	return hueNames[q.Kind].String() + pick(": ", " ") + num(q.N) + "%"
}

func (o *order) met(s *sight) bool {
	for _, q := range o.Wish {
		if ok, _, _ := q.met(s); !ok {
			return false
		}
	}
	return true
}

// paintOrder is what somebody wishes today; nil if nobody does, or if it has been done.
func (w *World) paintOrder() *order {
	if w.Daily["order"] > 0 {
		return nil
	}
	day := w.Clock.Day()
	for i := range 12 {
		o := &orders[hash(day, i, 77)%len(orders)]
		if f := w.Friends[o.Who]; f != nil && f.Met {
			return o
		}
	}
	return nil
}

// ---- names for pictures

var titles = map[string][]Tx{}

const titleText = `
blue|Water in the afternoon|下午的水
blue|A deeper blue|再深一点的蓝
blue|Probably the sea|大概是海
green|Green, continued|绿色，接上回
green|The meadow behind the meadow|草地后面的草地
red|Warm|暖
red|It was not me|不是我弄的
orange|Myself, from very near|自己，离得很近
orange|Orange on purpose|故意的橙色
gold|Late light|晚一点的光
gold|Butter|黄油
violet|Shortly before night|天黑前一会儿
violet|A quiet colour|一种安静的颜色
grey|Clouds, unsorted|没整理过的云
grey|Very serious|很严肃
dark|After the lamp went out|关灯以后
dark|What the owl sees|猫头鹰看见的
light|Early|清早
light|Window|窗
blank|Mostly empty, on purpose|大部分是空的，故意的
blank|Room for later|给以后留的地方
few|Not finished, but good|没画完，但是可以了
few|Enough|够了
many|I have used them all|都用上了
many|Fair|赶集
mirror|Same on both sides|左右一样
mirror|A fold in the paper|纸上的一道折痕
any|Untitled, but proud|无题，但是很得意
any|It looked different in my head|脑子里不是这样的
any|Third try|第三次尝试
any|For the empty wall|给那面空墙
any|Please do not touch, still wet|别碰，还没干
any|What I meant to say|我想说的是
any|A Tuesday|某个星期二
`

// titleFor proposes a name; n goes on to the next one.
func titleFor(p []uint8, n int) string {
	s := glance(p)
	var l []Tx
	add := func(k string, ok bool) {
		if ok {
			l = append(l, titles[k]...)
		}
	}
	for _, k := range []string{"blue", "green", "red", "orange", "gold", "violet", "grey"} {
		add(k, s.hue[k]*100/ptN > 32)
	}
	add("dark", s.dark*100/ptN > 60)
	add("light", s.light*100/ptN > 55)
	add("blank", s.blank*100/ptN > 60)
	add("few", s.cols < 4)
	add("many", s.cols > 9)
	add("mirror", s.same > 96)
	add("any", true)
	return l[mod(hash(int(p[ptN/2]), int(p[ptN/3]), s.cols)+n, len(l))].String()
}
