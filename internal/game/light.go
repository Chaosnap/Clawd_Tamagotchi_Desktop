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

var hours = []hour{
	{0, [3]int{80, 92, 140}, [3]int{30, 40, 56}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
	{270, [3]int{82, 92, 140}, [3]int{28, 36, 54}, hx("161c40"), hx("27305e"), hx("4a4a80"), [3]int{8, 8, 26}, [3]int{250, 250, 266}, 70, 230},
	{330, [3]int{124, 116, 152}, [3]int{56, 38, 36}, hx("2c3468"), hx("6a5688"), hx("d98a80"), [3]int{14, 6, 22}, [3]int{262, 250, 252}, 70, 60},
	{385, [3]int{152, 142, 166}, [3]int{116, 82, 54}, hx("4c6aa4"), hx("b892a8"), hx("f8c08c"), [3]int{14, 4, 14}, [3]int{266, 252, 240}, 60, 0},
	{470, [3]int{162, 164, 190}, [3]int{116, 94, 62}, hx("4f8cc8"), hx("8cbfe0"), hx("e4ecdc"), [3]int{6, 4, 12}, [3]int{262, 256, 248}, 56, 0},
	{600, [3]int{170, 178, 204}, [3]int{104, 92, 66}, hx("3f86c8"), hx("7ab8e4"), hx("cfe8ee"), [3]int{2, 4, 12}, [3]int{260, 258, 252}, 56, 0},
	{930, [3]int{170, 176, 202}, [3]int{108, 92, 62}, hx("4484c4"), hx("80b8e0"), hx("d8e8e4"), [3]int{4, 4, 12}, [3]int{262, 257, 250}, 56, 0},
	{1020, [3]int{162, 156, 176}, [3]int{116, 90, 50}, hx("5a80b8"), hx("a8b8cc"), hx("f8dca4"), [3]int{12, 4, 14}, [3]int{268, 254, 238}, 62, 0},
	{1085, [3]int{150, 134, 162}, [3]int{116, 74, 36}, hx("5a5c98"), hx("d0889c"), hx("ffc078"), [3]int{20, 4, 20}, [3]int{266, 252, 236}, 72, 0},
	{1135, [3]int{128, 114, 160}, [3]int{62, 38, 30}, hx("3a3c78"), hx("8c5c90"), hx("ec8468"), [3]int{16, 4, 26}, [3]int{262, 252, 246}, 70, 40},
	{1190, [3]int{96, 98, 150}, [3]int{24, 28, 46}, hx("222856"), hx("3f3f78"), hx("8a5c88"), [3]int{10, 6, 28}, [3]int{254, 250, 260}, 72, 160},
	{1270, [3]int{82, 92, 140}, [3]int{30, 40, 56}, hx("161c42"), hx("232e60"), hx("40508a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
	{1440, [3]int{80, 92, 140}, [3]int{30, 40, 56}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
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

// moonlight: how much of it there is depends on the moon; phase 0..28, 14: full.
func (h *hour) moonlight(phase int) {
	if h.min > 330 && h.min < 1190 {
		return
	}
	k := 256 - abs(phase%28-14)*13
	for i := range h.sun {
		h.amb[i] += h.sun[i] * (256 - k) >> 10
		h.sun[i] = h.sun[i] * k * 5 >> 10
	}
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
