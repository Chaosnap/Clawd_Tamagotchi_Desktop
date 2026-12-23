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
	{0, [3]int{72, 80, 138}, [3]int{24, 32, 58}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
	{270, [3]int{74, 80, 138}, [3]int{24, 30, 54}, hx("161c40"), hx("27305e"), hx("4a4a80"), [3]int{8, 8, 26}, [3]int{250, 250, 266}, 70, 230},
	{330, [3]int{118, 104, 146}, [3]int{60, 36, 36}, hx("2c3468"), hx("6a5688"), hx("d98a80"), [3]int{14, 6, 22}, [3]int{262, 250, 252}, 70, 60},
	{385, [3]int{150, 134, 164}, [3]int{128, 78, 50}, hx("4c6aa4"), hx("b892a8"), hx("f8c08c"), [3]int{14, 4, 14}, [3]int{266, 252, 240}, 60, 0},
	{470, [3]int{162, 164, 190}, [3]int{116, 94, 62}, hx("4f8cc8"), hx("8cbfe0"), hx("e4ecdc"), [3]int{6, 4, 12}, [3]int{262, 256, 248}, 56, 0},
	{600, [3]int{170, 178, 204}, [3]int{104, 92, 66}, hx("3f86c8"), hx("7ab8e4"), hx("cfe8ee"), [3]int{2, 4, 12}, [3]int{260, 258, 252}, 56, 0},
	{930, [3]int{170, 176, 202}, [3]int{108, 92, 62}, hx("4484c4"), hx("80b8e0"), hx("d8e8e4"), [3]int{4, 4, 12}, [3]int{262, 257, 250}, 56, 0},
	{1020, [3]int{162, 150, 176}, [3]int{126, 90, 46}, hx("5a80b8"), hx("a8b8cc"), hx("f8dca4"), [3]int{12, 4, 14}, [3]int{268, 254, 238}, 62, 0},
	{1085, [3]int{146, 116, 150}, [3]int{142, 72, 28}, hx("5a5c98"), hx("d0889c"), hx("ffc078"), [3]int{20, 4, 20}, [3]int{274, 250, 226}, 72, 0},
	{1135, [3]int{118, 92, 146}, [3]int{78, 34, 26}, hx("3a3c78"), hx("8c5c90"), hx("ec8468"), [3]int{16, 4, 26}, [3]int{268, 250, 240}, 74, 40},
	{1190, [3]int{88, 82, 142}, [3]int{20, 22, 44}, hx("222856"), hx("3f3f78"), hx("8a5c88"), [3]int{10, 6, 28}, [3]int{254, 250, 260}, 72, 160},
	{1270, [3]int{74, 80, 138}, [3]int{24, 32, 58}, hx("161c42"), hx("232e60"), hx("40508a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
	{1440, [3]int{72, 80, 138}, [3]int{24, 32, 58}, hx("141a3c"), hx("1f2a58"), hx("35457a"), [3]int{6, 8, 26}, [3]int{250, 252, 268}, 70, 256},
}

func lerp3(a, b [3]int, t int) (o [3]int) {
	for i := range o {
		o[i] = a[i] + (b[i]-a[i])*t>>8
	}
	return
}

// hourOf mixes the rows of the table and lets the weather change them.
func hourOf(min int, w Weather) hour {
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
	grey := func(amb, sun, sky int, cloud uint32) {
		for i := range o.amb {
			o.amb[i] = o.amb[i]*amb>>8 + o.sun[i]*(sun)>>9
			o.sun[i] = o.sun[i] * sun >> 8
		}
		dim := px.Mix(cloud, o.mid, 90)
		if min < 330 || min > 1190 {
			dim = px.Mix(cloud, o.mid, 220)
		}
		o.top, o.mid, o.low = px.Mix(o.top, dim, sky), px.Mix(o.mid, dim, sky), px.Mix(o.low, dim, sky)
		o.stars = o.stars * (256 - sky) >> 8
	}
	switch w {
	case Cloudy:
		grey(262, 90, 130, hx("a8b4c4"))
	case Fog:
		grey(262, 50, 190, hx("c4ccd4"))
	case Rain:
		grey(218, 0, 210, hx("6c7c94"))
	case Snow:
		grey(262, 40, 200, hx("b4c0d0"))
	case Storm:
		grey(166, 0, 236, hx("48546c"))
	}
	return o
}

func max1(a int) int { return max(a, 1) }

// darkness tells how much lamps are needed, 0..256.
func (h *hour) darkness() int {
	n := h.amb[0] + h.amb[1] + h.amb[2] + h.sun[0] + h.sun[1] + h.sun[2]
	return clamp((640-n)*256/250, 0, 256)
}

// open is a colour that looks like c after the light of the hour has fallen on it; for distant hills and mist.
func (h *hour) open(c uint32) uint32 {
	o := uint32(0)
	for i := range 3 {
		v := int(c>>(8*i)) & 255
		o |= uint32(min(255, v*256/max1(h.amb[i]+h.sun[i]))) << (8 * i)
	}
	return o
}
