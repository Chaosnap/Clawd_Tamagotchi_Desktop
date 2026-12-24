package game

import (
	"strconv"
	"strings"
	"time"
)

// Feast is a special day. Real is its day in the calendar on the wall (month*100+day, or a name that is worked out), Own the day in his
// own time (season 1..4 *10 + day 1..7, 0: only in real time).
type Feast struct {
	ID         string
	Name, Note Tx
	Icon       string
	Real       string
	Own        int
	From, To   int    // when everybody is at the plaza, minutes of the day
	Days       int    // so many days before it is decorated and its goods are sold
	Sells      string // goods of the shops, see Furniture.Season
}

// feasts: if two fall on one day the first one counts.
var feasts = []*Feast{
	{"birthday", T("Your birthday", "你的生日"), T("He has a plan. Look surprised.", "他有个计划，到时候记得装作很惊讶。"), "cake_birthday", "birthday", 0, 600, 1380, 2, "birthday"},
	{"eve", T("Chinese New Year's Eve", "除夕"), T("Dumplings, red paper, and nobody goes to bed. One dumpling hides a coin.", "包饺子，贴春联，谁也不睡觉。有一个饺子里藏着硬币。"), "dumplings", "eve", 0, 1080, 1440, 9, "newyear"},
	{"spring", T("Spring Festival", "春节"), T("New clothes, red envelopes, a lion with six legs. The best wishes are the loud ones.", "新衣服，红包，还有一头六条腿的狮子。祝福越大声越灵。"), "redpacket", "spring", 11, 540, 1320, 8, "newyear"},
	{"lantern", T("Lantern Festival", "元宵节"), T("Lanterns with riddles on them, and round things in sweet soup.", "灯笼上挂着谜语，甜汤里泡着圆圆的东西。"), "lantern", "lantern", 12, 1080, 1410, 2, "newyear"},
	{"dragon", T("Dragon Boat Festival", "端午节"), T("A boat race on the lake. Sticky rice in leaves for everyone who rows.", "湖上赛龙舟，划船的都有粽子吃。"), "zongzi", "dragon", 23, 600, 1140, 3, ""},
	{"qixi", T("Qixi", "七夕"), T("Two stars meet over a bridge of birds. Letters of all kinds are allowed.", "两颗星星在鹊桥上见面。今天什么信都可以寄。"), "stardust", "qixi", 27, 1140, 1430, 2, ""},
	{"moon", T("Mid-Autumn Festival", "中秋节"), T("The moon is round, and so are the cakes. Look at one while eating the other.", "月亮是圆的，月饼也是。看着一个，吃另一个。"), "mooncake", "moon", 32, 1080, 1420, 3, ""},
	{"newyear", T("New Year's Day", "元旦"), T("First sunrise of the year on the peak. Resolutions are handed out, and handed back.", "去山顶看今年第一个日出。新年计划发下去，再收回来。"), "calendar", "101", 0, 420, 1200, 0, "christmas"},
	{"valentine", T("Valentine's Day", "情人节"), T("Chocolate for whoever you like. Liking yourself counts.", "给喜欢的人送巧克力，喜欢自己也算。"), "chocolate", "214", 13, 600, 1320, 2, ""},
	{"arbor", T("Tree Day", "植树节"), T("Everybody plants one tree. Moss began last year.", "每人种一棵树。小苔去年就开始挖坑了。"), "sapling", "312", 14, 540, 1080, 0, ""},
	{"pie", T("Pi Day", "圆周率日"), T("3.14: a pie for everybody. The last slice never ends.", "3.14，人人有派。最后一块永远切不完。"), "applepie", "314", 0, 600, 1200, 0, ""},
	{"fool", T("April Fools' Day", "愚人节"), T("Do not believe the signs today. Especially not this one.", "今天的牌子都别信，尤其是这一块。"), "cloudcandy", "401", 0, 480, 1260, 0, ""},
	{"egg", T("Egg Day", "彩蛋节"), T("Eggs are hidden all over the land. The hens say they know nothing.", "到处都藏了彩蛋。母鸡们说它们不知情。"), "egg", "easter", 15, 540, 1140, 3, "egg"},
	{"kite", T("Kite Day", "风筝节"), T("Good wind, long string. Bring back the kite, or at least the string.", "风正好，线够长。风筝要带回来，至少把线带回来。"), "kite", "405", 17, 540, 1080, 0, ""},
	{"rest", T("Day Off", "劳动节"), T("Nobody works today. Everybody works very hard at it.", "今天谁都不干活，而且都很努力地不干活。"), "coffee", "501", 0, 540, 1260, 0, ""},
	{"children", T("Children's Day", "儿童节"), T("Balloons, bubbles, and one rule: nobody over the age of zero has to be serious.", "气球，泡泡，一条规矩：零岁以上的都不用太正经。"), "candy", "601", 21, 540, 1200, 1, ""},
	{"summer", T("Midsummer Night", "仲夏夜"), T("The shortest night. A fire on the beach, music, nobody counts the songs.", "最短的一夜。海边点起篝火，有音乐，没人数唱了几首。"), "sunflower", "621", 25, 1140, 1435, 1, ""},
	{"cat", T("Cat Day", "猫猫节"), T("Kernel is the mayor today. The programme: naps.", "今天内核当镇长。议程：打盹。"), "milk", "808", 0, 600, 1260, 0, ""},
	{"harvest", T("Harvest Feast", "丰收节"), T("Bring what you have grown. It is weighed, praised, and eaten.", "把种出来的带来：先称重，再夸奖，然后吃掉。"), "pumpkin", "923", 34, 600, 1260, 2, ""},
	{"code", T("Programmers' Day", "程序员节"), T("1024. Bring a bug, get a coffee. The jar is large.", "1024。带一只虫子来，换一杯咖啡。罐子很大。"), "chip", "1024", 0, 600, 1320, 0, ""},
	{"halloween", T("Halloween", "万圣节"), T("Lights in pumpkins, and doors that open for a riddle or a sweet.", "南瓜里点着灯，敲开门，不给糖就讲冷笑话。"), "pumpkin", "1031", 36, 1020, 1430, 10, "halloween"},
	{"sale", T("Big Sale", "大甩卖"), T("Pagu lost count of the ones: 11.11. Everything costs a third less. Everywhere.", "11.11，帕古数“1”数晕了，全岛商店都便宜三分之一。"), "coin", "1111", 37, 480, 1260, 0, ""},
	{"snow", T("First Snow", "初雪节"), T("Snowmen are built, warmed up for, and judged by nobody.", "堆雪人，打雪仗，不设评委。"), "snowball", "1207", 41, 600, 1200, 2, "snow"},
	{"solstice", T("Winter Solstice", "冬至"), T("The longest night. Dumplings, the hot spring, and tomorrow has more light.", "最长的一夜。吃饺子，泡温泉，明天的光会多一点。"), "tangyuan", "1221", 43, 1020, 1400, 0, "christmas"},
	{"xmaseve", T("Christmas Eve", "平安夜"), T("The tree is lit at six. Hang up a stocking before you go to bed.", "六点点亮圣诞树。睡前记得挂袜子。"), "cookies", "1224", 45, 1020, 1430, 18, "christmas"},
	{"christmas", T("Christmas", "圣诞节"), T("Something is lying under the tree. It has your name on it, spelled almost right.", "树下有东西，写着你的名字，拼得差不多对。"), "gift", "1225", 46, 540, 1320, 0, "christmas"},
	{"yearend", T("New Year's Eve", "跨年夜"), T("Everybody counts backwards together. The rockets are ready. So is Bolt's broom.", "大家一起倒数。烟花备好了，螺丝的扫把也备好了。"), "firework", "1231", 47, 1140, 1440, 0, "christmas"},
	{"since", T("The day you came", "你来的日子"), T("On this day the light in the little house went on for the first time.", "就是这一天，小屋里的灯第一次亮起来。"), "heart", "since", 0, 660, 1260, 0, ""},
}

// lunar holds the days that follow the moon: Spring Festival, Dragon Boat, Qixi, Mid-Autumn; one line a year, from 2024 on.
const lunar = `210 610 810 917|129 531 829 1006|217 619 819 925|206 609 808 915|126 528 826 1003|213 616 816 922|203 605 805 912|123 624 824 1001|211 612 812 919|131 601 801 908|219 620 820 927|208 610 810 916|128 530 828 1004|215 618 817 924|204 607 807 913|124 527 826 1002|212 614 814 920|201 603 803 910|122 622 822 928|210 611 811 917|130 531 731 1005|217 619 819 925|206 608 808 915|126 529 827 1004|214 615 816 922|202 604 805 911|123 623 823 930|211 613 812 919|201 601 801 907|219 620 820 926|208 610 810 916|128 530 829 1005|215 617 817 924|204 606 806 913|124 625 825 1002|212 614 814 921|202 603 802 909|121 622 821 928|209 611 811 917|129 601 801 1006|217 619 819 925|205 608 808 915|126 528 827 1003|214 616 816 923|203 604 804 911|123 623 823 929|211 613 812 919`

var lunarDays = map[int][4]int{}

func init() {
	for i, l := range strings.Split(lunar, "|") {
		var q [4]int
		for k, s := range strings.Fields(l) {
			q[k], _ = strconv.Atoi(s)
		}
		lunarDays[2024+i] = q
	}
}

// easter gives the Sunday after the first full moon of spring as month*100+day.
func easter(y int) int {
	a, b, c := y%19, y/100, y%100
	h := (19*a + b - b/4 - (b-(b+8)/25+1)/3 + 15) % 30
	l := (32 + 2*(b%4) + 2*(c/4) - h - c%4) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return n/31*100 + n%31 + 1
}

// moved adds days to a date written as month*100+day.
func moved(y, md, days int) int {
	t := time.Date(y, time.Month(md/100), md%100+days, 0, 0, 0, 0, time.UTC)
	return int(t.Month())*100 + t.Day()
}

// on tells whether the feast falls on a day.
func (f *Feast) on(w *World, d Date) bool {
	switch f.Real {
	case "birthday":
		return d.isBirthday(w.Birth)
	case "since":
		n := w.Flags["since"] // the first day, counted from 1
		if n == 0 {
			return false
		}
		s := w.Clock.dateOf(n - 1)
		return s.Own == d.Own && s.M == d.M && s.D == d.D && d.Y > s.Y
	}
	if d.Own {
		return f.Own == d.M*10+d.D
	}
	md := d.M*100 + d.D
	q, ok := lunarDays[d.Y]
	switch f.Real {
	case "eve":
		return ok && md == moved(d.Y, q[0], -1)
	case "spring":
		return ok && md == q[0]
	case "lantern":
		return ok && md == moved(d.Y, q[0], 14)
	case "dragon":
		return ok && md == q[1]
	case "qixi":
		return ok && md == q[2]
	case "moon":
		return ok && md == q[3]
	case "easter":
		return md == easter(d.Y)
	}
	n, _ := strconv.Atoi(f.Real)
	return n == md
}

// feastOf gives the feast of a day.
func (w *World) feastOf(d Date) *Feast {
	for _, f := range feasts {
		if f.on(w, d) {
			return f
		}
	}
	return nil
}

func feastByID(id string) *Feast {
	for _, f := range feasts {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// coming gives the feasts of the next days, today's included, with the days until then.
func (w *World) coming(days int) (l []*Feast, in []int) {
	d := w.Clock.Day()
	for i := 0; i <= days; i++ {
		if f := w.feastOf(w.Clock.dateOf(d + i)); f != nil {
			l, in = append(l, f), append(in, i)
		}
	}
	return
}

// festive tells whether the goods of a season are sold today.
func (w *World) festive(season string) bool {
	if season == "snow" && w.season() == Winter {
		return true
	}
	l, in := w.coming(18)
	for i, f := range l {
		if in[i] <= max(f.Days, 1) && f.Sells == season {
			return true
		}
	}
	return false
}
