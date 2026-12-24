package game

// ---- letters

// post lays a letter into the box.
func (w *World) post(from string, t Tx, gift string, n int) {
	w.Mail = append(w.Mail, Letter{From: from, Text: t, Gift: gift, N: n, Day: w.Clock.Day()})
	if len(w.Mail) > 80 {
		w.Mail = w.Mail[len(w.Mail)-80:]
	}
}

func (w *World) unread() (n int) {
	for _, l := range w.Mail {
		if !l.Read {
			n++
		}
	}
	return
}

// friendLetters: what they write when they feel like it.
var friendLetters = map[string][]Tx{
	"moss":   {T("I set out to visit you on Tuesday. I am at the third fence post. The view is good.", "我周二出发去看你，现在走到第三根篱笆了。风景不错。"), T("A leaf fell on me. We are both fine.", "有片叶子掉在我身上。我们俩都没事。"), T("Your carrots waved. Or it was wind. I waved back to be safe.", "你的胡萝卜跟我挥手了，也可能是风。保险起见我也挥了。")},
	"pagu":   {T("Found this behind the shelf. Found the shelf as well.", "在货架后面找到了这个，顺便找到了货架。"), T("Statistics: you are my most frequent customer. You are also my only one with claws.", "统计：你是来得最勤的顾客，也是唯一有钳子的。"), T("New shell. Two rooms and a window. Come and see, I can turn round in it.", "换了新壳，两室一窗。来看看，我能在里面转身。")},
	"pip":    {T("Delivered 41 letters today. This one is from me!", "今天送了四十一封信，这封是我自己写的！"), T("I flew over your house. The roof is good. I tested it.", "我从你家上面飞过去了。屋顶不错，我试站过。"), T("If the wheat is missing some grains, that was research.", "要是麦子少了几粒，那是研究用的。")},
	"otto":   {T("The lake is flat today. I lay on it to check.", "今天的湖很平，我躺上去确认过了。"), T("Lent you a fish. Do not lend it back.", "借你一条鱼，不用还。"), T("I dreamt that the river ran the other way. Everyone was polite about it.", "梦见河往回流，大家都很有礼貌，没人说破。")},
	"hoot":   {T("Who? You. That was the whole riddle.", "是谁？是你。谜语说完了。"), T("The stars are in order tonight. I checked them against the list.", "今晚的星星都在，我对着清单数过。"), T("You left a light on at three. So did I. Good night to both of us.", "你三点还亮着灯，我也是。祝我们俩晚安。")},
	"bolt":   {T("Swept the square. Found: 3 buttons, 1 key, 1 feeling. Kept the feeling.", "扫了广场，找到三颗扣子、一把钥匙、一种心情。心情我留下了。"), T("Scheduled maintenance: a hug, Thursday, 14:00.", "例行维护：周四下午两点，抱一下。"), T("I hit the same table leg again. We have an understanding.", "我又撞上那条桌腿了，我们已经有默契了。")},
	"fern":   {T("It rained on the pond. Rain on a pond is a conversation.", "下雨了，落在池塘上。雨和池塘在聊天。"), T("Forty-second name for the herb: yours.", "那种草的第四十二个名字，用了你的。"), T("Drink something warm. That is not advice, that is weather.", "喝点热的。这不是建议，是天气。")},
	"kernel": {T("(a paw print on an otherwise empty page)", "（空白的信纸上有一个爪印）"), T("I sat on your letter. It is mine now. Here is one back.", "我坐在你的信上了，它是我的了。回你一封。"), T("The third chair from the window is warm. Do not tell the others.", "靠窗第三把椅子是热的，别告诉别人。")},
	"lumi":   {T("I made a coat for the lamp. It looked cold.", "我给台灯做了件外套，它看着有点冷。"), T("I went past eleven lights last night and only greeted them.", "昨晚路过十一盏灯，我只是打了个招呼。"), T("Your colour is hard to match. I have been mixing since noon.", "你的颜色真难配，我从中午调到现在。")},
	"null":   {T("Dear          ,", "亲爱的          ："), T("I was here. Or I will have been. The arcade says hello.", "我来过。或者说，我将会来过。街机向你问好。"), T("I tried to haunt the bakery. They gave me a bun.", "我去面包房闹鬼，他们给了我一个包子。")},
	"oracle": {T("You will open this letter.", "你会打开这封信。")},
}

// mailDawn: what lies in the box in the morning.
func (w *World) mailDawn(first bool) {
	r, day := w.rnd, w.Clock.Day()
	if first {
		w.post("pip", T("Welcome! I am Pip, I bring the mail. Mornings: letters. Always: opinions. Press E to use what is in front of you, Tab for the bag, M for the map. The rest you find out by poking it.", "欢迎！我是皮皮，负责送信。早上送信，全天提供意见。按 E 用面前的东西，Tab 打开背包，M 看地图。其余的戳一戳就知道了。"), "pancakes", 1)
		w.post("pagu", T("A starter kit, from the shop. The rod is second hand. So is the hand. Come by, eight to eight.", "小店送你的入门套装。钓竿是二手的，手也是。早八晚八，欢迎来坐。"), "seed:radish", 4)
		return
	}
	d := w.Clock.Today()
	for _, f := range folkDefs {
		q := w.Friends[f.ID]
		if d.isBirthday(f.Bd) && q.Met {
			w.post(f.ID, T("It is my birthday today. I am telling you by letter so that it does not look like a hint. "+f.Name.En, "今天是我生日。写信告诉你，这样看起来就不像暗示了。——"+f.Name.Zh), "", 0)
		}
	}
	if w.birthdayToday() && w.Flags["cards"] != d.Y {
		w.Flags["cards"] = d.Y
		w.birthdayMail()
		return
	}
	n := 0
	for i := range folkDefs { // the friendlier, the more often
		f := folkDefs[(i+day)%len(folkDefs)]
		q := w.Friends[f.ID]
		if n >= 2 || !q.Met || !r.P(4+q.P/5) {
			continue
		}
		l := friendLetters[f.ID]
		gift, k := "", 0
		if r.P(20 + q.P/2) {
			gift, k = One(r, f.Ask), 1
			if Items[gift] == nil {
				gift = "candy"
			}
		}
		if len(l) > 0 {
			w.post(f.ID, l[(day+i)%len(l)], gift, k)
			n++
		}
	}
	if d.Wd == 1 && !first {
		w.post("bolt", T("Weekly forecast: "+w.forecast(true)+". Accuracy: also weather.", "本周预报："+w.forecast(false)+"。准确率：看天气。"), "", 0)
	}
}

// forecast names the weather of the coming days.
func (w *World) forecast(en bool) (s string) {
	day := w.Clock.Day()
	for i := 1; i <= 4; i++ {
		p := planOf(w.Seed, day+i, w.season())
		t := weatherNames[p.W]
		d := weekdays[w.Clock.dateOf(day+i).Wd]
		if i > 1 {
			s += pickB(en, ", ", "，")
		}
		if en {
			s += d.En + " " + t.En
		} else {
			s += d.Zh + t.Zh
		}
	}
	return
}

func pickB(en bool, a, b string) string {
	if en {
		return a
	}
	return b
}

// readMail: he takes the letters out of the box and reads them one after the other.
func (w *World) readMail(s *S) {
	if w.unread() == 0 {
		s.Do("lookdown")
		s.Say("hero", One(w.rnd, []Tx{T("Empty. It smells a little of sparrow.", "空的，有股麻雀味。"), T("No mail. The box says sorry.", "没有信。信箱说对不起。"), T("Nothing today. That is also news.", "今天没有信，这也算一条消息。")}))
		return
	}
	w.g.Sound("paper")
	for i := range w.Mail {
		l := &w.Mail[i]
		if l.Read {
			continue
		}
		s.A.set = "readletter"
		from := pick("Somebody", "不知道是谁")
		if d := folkByID(l.From); d != nil {
			from = d.Name.String()
		}
		l.Read = true // first, so that nothing can be taken twice
		gift, n := l.Gift, l.N
		s.say("", pick("From ", "来自")+from+pick(":  ", "：  ")+l.Text.String())
		if gift != "" {
			w.give(gift, max(1, n), 1)
		}
	}
	s.A.set = ""
	w.feel(0, 0, 40)
}

// ---- birthdays

func (d Date) isBirthday(b [2]int) bool {
	if b[0] == 0 {
		return false
	}
	if d.Own { // his own year has four months of seven days
		return d.M == (b[0]+9)%12/3+1 && d.D == b[1]%7+1
	}
	return d.M == b[0] && d.D == b[1]
}

// birthdayToday is also true in the week after, if the player was not here on the day itself.
func (w *World) birthdayToday() bool {
	d := w.Clock.Today()
	if d.isBirthday(w.Birth) {
		return true
	}
	if w.Birth[0] == 0 || w.Flags["birthday"] == d.Y || w.Count["min"] < 1440 {
		return false
	}
	for i := 1; i <= 7; i++ {
		if w.Clock.dateOf(w.Clock.Day() - i).isBirthday(w.Birth) {
			return true
		}
	}
	return false
}

var birthdayCards = map[string]Tx{
	"moss": T("Happy birthday. I started carrying this present last month, so it is on time.", "生日快乐。这份礼物我上个月就开始搬了，所以刚好赶上。"), "pagu": T("Happy birthday! Everything in the shop is free today for one minute. It was 6:14. But here.", "生日快乐！今天店里全部免费一分钟，时间是六点十四分。不过这个给你。"), "pip": T("HAPPY BIRTHDAY! I sang it on your roof at five!", "生日快乐！！我五点钟在你家屋顶上唱过了！"),
	"otto": T("Happy birthday. The big one got away, so it can come to the party.", "生日快乐。那条大的跑掉了，这样它就能来参加派对。"), "hoot": T("What gets bigger the more you take away from it? Not you, today. Happy birthday.", "什么东西越拿越大？今天的答案不是你。生日快乐。"), "bolt": T("Birthday detected. Confetti module: loaded. Broom module: also loaded.", "检测到生日。彩带模块：已加载。扫把模块：也已加载。"),
	"fern": T("Once round the sun. Sit down, you must be tired.", "绕着太阳走了一圈，坐下歇歇吧。"), "kernel": T("(two paw prints. that is a lot, for a cat)", "（两个爪印。对猫来说这已经很多了）"), "lumi": T("Happy birthday! Make a wish, I will look away from the candles. I will try.", "生日快乐！许愿吧，我不看蜡烛。我尽量。"),
	"null": T("Happy birthday. I got you nothing. It is wrapped, though.", "生日快乐。我送你“空”，不过包装得很好。"), "oracle": T("You will be happy today. This is not a forecast. It is a request.", "你今天会开心的。这不是预言，是请求。"),
}

func (w *World) birthdayMail() {
	l := []string{"cookies", "applepie", "pearl", "topaz", "amethyst", "chocolate", "record", "firework", "cake_berry", "clover", "starfruit"}
	y := w.Clock.Today().Y
	for i, f := range folkDefs {
		w.post(f.ID, birthdayCards[f.ID], l[(i+y)%len(l)], 1)
	}
}
