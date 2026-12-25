package game

import (
	"sort"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Light of the hours: what comes from everywhere, what the sun or the moon adds where there is no shadow, the colours of the sky (top,
// middle, horizon) and the colours that are mixed into shadows and bright parts.
type hour struct {
	min             int
	amb, sun        [3]int
	top, mid, low   uint32
	dark, light     [3]int
	contrast, stars int
}

func hx(s string) uint32 {
	n := 0
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			n = n*16 + int(c-'0')
		default:
			n = n*16 + int(c-'a') + 10
		}
	}
	return px.RGB(n>>16, n>>8&255, n&255)
}

// The day goes through rose, gold and bright noon to gold, orange, lilac and the deep blue of the hour after sunset. Red light on blue shade
// makes grey grass; so in these minutes the shadows are violet and the bright parts rose.
var hours = []hour{
	{0, [3]int{64, 76, 130}, [3]int{36, 49, 72}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 28}, [3]int{250, 252, 270}, 76, 256},
	{280, [3]int{66, 77, 130}, [3]int{34, 45, 68}, hx("171d42"), hx("29325f"), hx("4a4a80"), [3]int{7, 8, 28}, [3]int{250, 251, 268}, 76, 225},
	{312, [3]int{84, 86, 176}, [3]int{20, 20, 44}, hx("232a5c"), hx("4c4478"), hx("a86a84"), [3]int{18, 6, 50}, [3]int{262, 247, 276}, 77, 120},
	{332, [3]int{102, 96, 206}, [3]int{66, 34, 44}, hx("2f386e"), hx("70588c"), hx("de8c80"), [3]int{38, 3, 70}, [3]int{288, 241, 262}, 80, 50},
	{352, [3]int{124, 108, 196}, [3]int{148, 76, 54}, hx("3c4c86"), hx("9472a0"), hx("f0a080"), [3]int{46, 2, 66}, [3]int{298, 244, 246}, 81, 15},
	{388, [3]int{134, 124, 168}, [3]int{222, 138, 68}, hx("4c6ca6"), hx("ba94a8"), hx("fac48c"), [3]int{24, 4, 34}, [3]int{276, 251, 238}, 69, 0},
	{440, [3]int{142, 146, 184}, [3]int{180, 140, 86}, hx("4f84c0"), hx("9cb8d0"), hx("f0dcb4"), [3]int{10, 4, 16}, [3]int{264, 255, 246}, 60, 0},
	{520, [3]int{154, 164, 200}, [3]int{142, 122, 84}, hx("4a8ac8"), hx("86bce2"), hx("dcece4"), [3]int{4, 4, 12}, [3]int{260, 258, 252}, 58, 0},
	{720, [3]int{156, 168, 202}, [3]int{142, 128, 94}, hx("3f86c8"), hx("7ab8e4"), hx("cfe8ee"), [3]int{2, 4, 12}, [3]int{260, 258, 253}, 58, 0},
	{930, [3]int{154, 162, 196}, [3]int{150, 124, 80}, hx("4484c4"), hx("80b8e0"), hx("d8e8e4"), [3]int{5, 4, 13}, [3]int{262, 257, 250}, 58, 0},
	{1015, [3]int{142, 140, 178}, [3]int{186, 128, 60}, hx("587fb8"), hx("a6b8cc"), hx("f8dca6"), [3]int{12, 4, 18}, [3]int{268, 254, 238}, 62, 0},
	{1062, [3]int{130, 118, 166}, [3]int{230, 138, 50}, hx("5c6aa4"), hx("c49ca4"), hx("ffcc84"), [3]int{22, 5, 26}, [3]int{272, 251, 234}, 66, 0},
	{1096, [3]int{126, 104, 172}, [3]int{220, 106, 46}, hx("54569a"), hx("d4809a"), hx("ffb06c"), [3]int{36, 3, 48}, [3]int{284, 247, 236}, 76, 0},
	{1114, [3]int{104, 96, 206}, [3]int{128, 58, 46}, hx("443f84"), hx("b0648e"), hx("fc8c60"), [3]int{46, 2, 78}, [3]int{296, 240, 256}, 82, 10},
	{1130, [3]int{88, 92, 204}, [3]int{38, 20, 46}, hx("34357a"), hx("84568e"), hx("e87866"), [3]int{29, 4, 64}, [3]int{270, 245, 280}, 79, 45},
	{1155, [3]int{82, 86, 180}, [3]int{14, 14, 40}, hx("262c66"), hx("54488a"), hx("ac5e80"), [3]int{15, 6, 42}, [3]int{256, 248, 272}, 77, 110},
	{1200, [3]int{70, 80, 150}, [3]int{20, 28, 52}, hx("1a2150"), hx("313a70"), hx("5e5488"), [3]int{8, 7, 32}, [3]int{251, 250, 270}, 76, 200},
	{1265, [3]int{64, 76, 130}, [3]int{36, 49, 72}, hx("151b40"), hx("202b5a"), hx("384880"), [3]int{6, 8, 28}, [3]int{250, 252, 270}, 76, 256},
	{1440, [3]int{64, 76, 130}, [3]int{36, 49, 72}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 28}, [3]int{250, 252, 270}, 76, 256},
}

func lerp3(a, b [3]int, t int) (o [3]int) {
	for i := range o {
		o[i] = a[i] + (b[i]-a[i])*t>>8
	}
	return
}

// hourOf mixes the rows of the table and lets the weather change them: clouds take the sun away and give some of it back from everywhere,
// rain makes the day dark, snow and fog make it pale.
func hourOf(min int, q *Air) hour {
	min = (min%1440 + 1440) % 1440
	i := sort.Search(len(hours), func(i int) bool { return hours[i].min > min })
	a := hours[i-1]
	b := hours[len(hours)-1]
	if i < len(hours) {
		b = hours[i]
	}
	t := (min - a.min) * 256 / max1(b.min-a.min)
	o := hour{min, lerp3(a.amb, b.amb, t), lerp3(a.sun, b.sun, t), px.Mix(a.top, b.top, t), px.Mix(a.mid, b.mid, t), px.Mix(a.low, b.low, t), lerp3(a.dark, b.dark, t), lerp3(a.light, b.light, t),
		a.contrast + (b.contrast-a.contrast)*t>>8, a.stars + (b.stars-a.stars)*t>>8}
	cover := clamp((q.Cloud-70)*256/170, 0, 256)
	if q.Fog > 60 {
		cover = max(cover, (q.Fog-60)*5/4)
	}
	cover = clamp(cover, 0, 256)
	if cover == 0 {
		return o
	}
	gloom := clamp(q.Rain/2+q.Storm*5/8, 0, 256)
	for k := range o.amb {
		lost := o.sun[k] * cover * 15 >> 12
		o.sun[k] -= lost
		o.amb[k] = (o.amb[k] + lost*100>>8) * (256 - gloom*76>>8) >> 8
	}
	cloud := px.Mix(hx("a8b4c4"), hx("6c7c94"), clamp(q.Rain*3/2, 0, 256))
	cloud = px.Mix(cloud, hx("404c66"), q.Storm)
	cloud = px.Mix(cloud, hx("b8c4d2"), max(q.Snow, clamp(q.Fog, 0, 256)))
	dim := px.Mix(cloud, o.mid, 90)
	if min < 330 || min > 1190 {
		dim = px.Mix(cloud, o.mid, 226)
	}
	sky := cover * (170 + gloom/4) >> 8
	o.top, o.mid, o.low = px.Mix(o.top, dim, sky), px.Mix(o.mid, dim, sky), px.Mix(o.low, dim, sky)
	o.stars = o.stars * max(0, 256-cover*5/4) >> 8
	return o
}

// moonlight: how much of it there is depends on the moon; phase 0..28, 14: full. The shadows of the sun are gone before those of the moon
// come, which fall to the other side.
func (h *hour) moonlight(phase int) {
	k := 256
	if h.min <= 330 || h.min >= 1170 {
		k = 256 - abs(phase%28-14)*13
		for i := range h.sun {
			h.amb[i] += h.sun[i] * (256 - k) >> 10
		}
		k = k * 5 >> 2
	}
	k = k * min(abs(h.min-330), abs(h.min-1170), 24) / 24
	for i := range h.sun {
		h.sun[i] = h.sun[i] * k >> 8
	}
}

// solar gives the minute of the table for a minute of the day: in winter the sun rises late and goes down early, in summer it stays up
// until long after supper. Only the light keeps to it, nobody's rules do.
func solar(min int, season Season) int {
	q := [4][2]int{{388, 1096}, {360, 1122}, {394, 1086}, {428, 1042}}[season&3]
	a := [4]int{0, q[0], q[1], 1440}
	b := [4]int{0, 388, 1096, 1440}
	min = (min%1440 + 1440) % 1440
	for i := range 3 {
		if min <= a[i+1] {
			return b[i] + (min-a[i])*(b[i+1]-b[i])/(a[i+1]-a[i])
		}
	}
	return min
}

// slant tells how the shadows of the sun or the moon lie: so many 1/256 pixels to the left and back for each pixel of height. They are
// long in the morning and in the evening, and at noon they do not hide behind their things. q: 256 in the morning, -256 in the evening.
func slant(min int) (skew, flat, q int) {
	if min < 330 || min > 1170 {
		min = (min+720)%1440/2 + 390 // the moon does it at night
	}
	q = (750 - min) * 256 / 420
	return q*(159+abs(q)*243>>8)>>8 - 40, 92 + q*q>>8*18>>8, q
}

// under gives a colour as it looks in the light of the hour; for hills and woods far away, which no lamp reaches. When the sun is low it
// stands behind them.
func (h *hour) under(c uint32) uint32 {
	o, k := uint32(0), 256
	if h.min > 300 && h.min < 1200 {
		k = clamp(70+min(h.min-340, 1130-h.min)*3/2, 70, 256)
	}
	for i := range 3 {
		v := int(c>>(8*i)) & 255
		o |= uint32(min(255, v*(h.amb[i]+h.sun[i]*k>>8)>>8)) << (8 * i)
	}
	return o
}

func max1(a int) int { return max(a, 1) }

// darkness tells how much lamps are needed, 0..256.
func (h *hour) darkness() int {
	n := h.amb[0] + h.amb[1] + h.amb[2] + h.sun[0] + h.sun[1] + h.sun[2]
	return clamp((640-n)*256/250, 0, 256)
}

// tone is how much of the sky the water shows, most of it when the sky is colourful.
func (h *hour) tone() int {
	return 44 + max(0, 110-abs(h.min-1105)*110/130) + max(0, 90-abs(h.min-365)*90/80)
}
