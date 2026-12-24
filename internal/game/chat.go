package game

import (
	"slices"
	"strings"
)

// Talking with a neighbour. What they say comes from lines.go, their stories from tales.go. The answers stand beside the last thing they
// said, so that nothing has to be clicked away in between.

// topic is something that can be said next; Do gives what the neighbour answers, "" ends the talk.
type topic struct {
	icon, text string
	do         func() string
}

func (w *World) chat(s *S, f *Folk) {
	if !w.steered() {
		w.smallTalk(s, f)
		return
	}
	id, q := f.def.ID, w.Friends[f.def.ID]
	if f.rest {
		w.asleep(s, f)
		return
	}
	if id == "oracle" && w.Flags["ending"] == 0 {
		q.Met = true
		w.ending(s, f)
		return
	}
	f.talking, w.talkingTo, f.sign = true, f, ""
	defer func() { f.talking, w.talkingTo = false, nil }()
	s.FaceTo(f.Px())
	text := ""
	if !q.Met {
		q.Met = true
		w.gain(8)
		w.stat("met")
		s.Do("wave")
		l := firstWords[id]
		for _, t := range l[:len(l)-1] {
			s.Say(id, t)
		}
		text = l[len(l)-1].String()
		w.note(T("Met "+f.def.Name.En+", "+f.def.What.En+".", "认识了"+f.def.Name.Zh+"，"+f.def.What.Zh+"。"), "")
		w.befriend(f, 5)
	} else {
		text = w.lineFor(f).String()
	}
	if day := w.Clock.Day(); q.Day != day {
		q.Day = day
		w.befriend(f, 3)
		w.feel(0, 0, 30)
		if q.Wish != "" && w.count(q.Wish) == 0 {
			s.say(id, text)
			text = strings.ReplaceAll(w.said("wish", wishWords).String(), "%", nameOf(q.Wish))
		}
	}
	for w.steered() && text != "" {
		l := w.topics(s, f)
		o := make([]choice, len(l))
		for i, t := range l {
			o[i] = choice{t.icon, t.text}
		}
		text = l[s.talk(id, text, o)].do()
	}
	s.Hush()
	f.emote(One(w.rnd, []string{"note", "heart", "dots"}), 60)
}

var wishWords = []Tx{
	T("Say, have you got this: %? It would make my day.", "对了，你有没有“%”？有的话我会高兴一整天。"),
	T("I keep thinking of %. Do you know how that is?", "我老是想着“%”。你懂这种感觉吧？"),
	T("If you come across %: think of me. I pay in coins and in joy.", "要是碰到“%”，记得想到我。我用金币和高兴付账。"),
	T("I wrote % on a piece of paper and looked at it. It is not the same.", "我把“%”写在纸上看了半天，不是一回事。"),
	T("There is a % missing in my life. Only one. I have checked.", "我的生活里缺一个“%”。就一个，我查过了。"),
}

// topics is what the player can choose from.
func (w *World) topics(s *S, f *Folk) (l []topic) {
	id, q := f.def.ID, w.Friends[f.def.ID]
	add := func(icon, en, zh string, do func() string) { l = append(l, topic{icon, pick(en, zh), do}) }
	if q.Wish != "" && w.count(q.Wish) > 0 {
		add(q.Wish, "Here: "+nameEn(q.Wish), "给你："+nameZh(q.Wish), func() string { return w.grant(s, f) })
	}
	if t := w.taleOf(f); t != nil {
		add("book", "Tell me: "+t.title.En, "说来听听："+t.title.Zh, func() string {
			w.tell(s, f, t)
			return ""
		})
	}
	add("", "And what else?", "再聊聊", func() string {
		s.Do(One(w.rnd, []string{"nod", "think", "laugh", "shrug"}))
		return w.lineFor(f).String()
	})
	if f.Place.ID == "home" && w.Daily["room:"+id] == 0 {
		add("", "How do you like it here?", "你觉得这屋子怎么样？", func() string {
			w.Daily["room:"+id] = 1
			w.befriend(f, 4)
			return w.aboutRoom()
		})
	}
	if q.Gifted != w.Clock.Day() {
		add("", "I have something for you", "送你一样东西", func() string { return w.present(s, f) })
	}
	if id != "kernel" && id != "oracle" {
		add("", "Any news?", "有什么新鲜事？", func() string { return w.gossip(f) })
	}
	if id == "hoot" && w.moment().night {
		add("", "Three riddles, please", "来三个谜语", func() string { return w.riddles(s, f) })
	}
	if t := traders[f.Place.ID]; t != nil && t.Who == id {
		add("", "Show me your goods", "看看货", func() string {
			s.Hush()
			s.open(newShop(w.g, f.Place.ID))
			return ""
		})
	}
	if q.P >= 40 && f.Place.ID != "home" && id != "oracle" && w.Daily["guest:"+id] == 0 {
		add("", "Come to my place", "去我家坐坐", func() string {
			w.Daily["guest:"+id] = w.Clock.Min() + 1
			return w.said("come:"+id, comeWords).String()
		})
	}
	add("", "Bye!", "再见", func() string { return "" })
	return
}

// befriend changes a friendship; a new step of it is celebrated.
func (w *World) befriend(f *Folk, n int) {
	q := w.Friends[f.def.ID]
	was := bond(q.P)
	q.P = clamp(q.P+n, 0, 100)
	if n > 2 {
		f.emote("heart", 80)
	}
	if now := bond(q.P); now != was && n > 0 && q.P >= 15 {
		w.g.Sound("level")
		w.g.Toast("heart", pick(f.def.Name.En+": "+now.En, f.def.Name.Zh+"："+now.Zh))
		w.note(T(f.def.Name.En+" and I: "+now.En+".", "我和"+f.def.Name.Zh+"："+now.Zh+"。"), "")
	}
}

// asleep: nobody is woken up.
func (w *World) asleep(s *S, f *Folk) {
	s.FaceTo(f.Px())
	n := f.def.Name
	s.Say("hero", w.said("asleep", []Tx{T("Fast asleep. I will whisper: good night.", "睡得正香。我小声说：晚安。"), T(n.En+" is dreaming. One can see it at the edges.", n.Zh+"在做梦，从边上看得出来。"), T("Sleeping. I shall come back when there is somebody at home.", "睡着了。等里面有人在家我再来。"),
		T("Shh. The day is resting, too.", "嘘，今天也在休息。")}))
	s.Hush()
	s.Do("tiptoe")
}

// grant hands over what they wished for.
func (w *World) grant(s *S, f *Folk) string {
	q := w.Friends[f.def.ID]
	it := q.Wish
	if !w.take(it, 1) {
		return "…"
	}
	q.Wish, q.WishN = "", q.WishN+1
	n := priceOf(it)*3 + 10
	w.earn(n)
	w.gain(12)
	w.stat("wishes")
	w.befriend(f, 12)
	w.feel(0, 0, 60)
	s.Hush()
	w.handOver(s, f, it)
	return w.said("granted", grantedWords).String()
}

var grantedWords = []Tx{T("You are the best crab I know. And I know two.", "你是我认识的最好的螃蟹。我一共认识两只。"), T("You remembered! I had nearly forgotten myself.", "你还记得！我自己都快忘了。"), T("I shall tell everybody about this. Except the ones who wanted it, too.", "我要告诉所有人。除了也想要这个的那几位。"),
	T("Now it is a good day. Until when is a day good? I will use all of it.", "今天是好日子了。好日子到几点为止？我要全用完。")}

// handOver: a thing goes from claw to claw.
func (w *World) handOver(s *S, f *Folk, it string) {
	h := w.hero
	h.hold, h.holdT = it, 40
	s.Do("give")
	h.hold, h.holdT = "", 0
	w.fly(&f.Actor, "heart")
	w.g.Sound("pop")
}

// liking: 2 they love it, 1 fine, 0 not for them; and which of their likes it was.
func liking(d *folkDef, i *Item) (int, string) {
	for _, t := range d.Like {
		if i.Has(t) {
			return 2, t
		}
	}
	for _, t := range d.Hate {
		if i.Has(t) {
			return 0, ""
		}
	}
	return 1, ""
}

// present: something out of the bag, once a day.
func (w *World) present(s *S, f *Folk) string {
	id, q := f.def.ID, w.Friends[f.def.ID]
	s.Hush()
	it := w.choose(s, pick("For "+f.def.Name.En, "送给"+f.def.Name.Zh), pick("My bag is empty. Even my claws are.", "包里什么都没有，爪子里也没有。"), func(i *Item) bool {
		return i.Price > 0 && i.Kind != "special"
	})
	if it == "" || !w.take(it, 1) {
		return w.said("nogift", []Tx{T("Changed your mind? You are here, that will do.", "改主意了？你人来了就行。"), T("The thought counts. I am counting: one.", "心意算数。我数数：一份。")}).String()
	}
	q.Gifted = w.Clock.Day()
	k, tag := liking(f.def, Items[it])
	n := []int{1, 4, 10}[k]
	if d := dishByID[it]; d != nil { // made by himself
		n += 2
	}
	bday := w.Clock.Today().isBirthday(f.def.Bd)
	if bday {
		n *= 3
	}
	if tag != "" && !slices.Contains(q.Known, tag) {
		q.Known = append(q.Known, tag)
	}
	w.stat("gifts")
	w.handOver(s, f, it)
	w.befriend(f, n)
	w.feel(0, 0, 20+k*20)
	if k == 2 {
		f.emote(One(w.rnd, []string{"heart", "sparks", "stars"}), 110)
		w.g.Sound("happy")
	}
	t := thanks[id][2-k].String()
	if bday && k > 0 {
		t = pick("For my birthday! ", "是生日礼物！") + t
	}
	return t
}

// ---- news

// gossip is always useful: what somebody likes, what bites where, what is coming.
func (w *World) gossip(f *Folk) string {
	r, day, m := w.rnd, w.Clock.Day(), w.Clock.Min()
	var l []Tx
	add := func(en, zh string) { l = append(l, T(en, zh)) }
	key := "gossip:" + f.def.ID
	if w.Daily[key] >= 3 {
		return w.said("nonews", []Tx{T("That was all. The rest I would have to make up.", "就这些了，再说我就得现编了。"), T("No more news. There is only one day in a day.", "没了，一天里就只有一天的事。")}).String()
	}
	w.Daily[key]++
	for range 12 { // what somebody likes
		d := One(r, folkDefs)
		q := w.Friends[d.ID]
		if d == f.def || d.ID == "oracle" {
			continue
		}
		if !q.Met {
			if o := w.folkOf(d.ID); o != nil && o.Place != nil {
				add("Do you know "+d.Name.En+" yet? "+strings.ToUpper(d.What.En[:1])+d.What.En[1:]+". Look here: "+o.Place.Name.En+".", "你见过"+d.Name.Zh+"没有？是"+d.What.Zh+"，去这儿找找："+o.Place.Name.Zh+"。")
			}
			continue
		}
		if t := One(r, d.Like); !slices.Contains(q.Known, t) {
			q.Known = append(q.Known, t)
			en, zh := "", ""
			withBoth(func() { en = tagName(t) }, func() { zh = tagName(t) })
			add("Between us: "+d.Name.En+" is fond of this: "+strings.ToLower(en)+".", "悄悄告诉你："+d.Name.Zh+"喜欢这个："+zh+"。")
			break
		}
	}
	p := planOf(w.Seed, day+1, w.seasonOf(day+1)).W
	add("Tomorrow: "+strings.ToLower(weatherNames[p].En)+". I have it from the clouds.", "明天"+weatherNames[p].Zh+"。云自己说的。")
	if q, in := w.coming(25); len(q) > 0 {
		if in[0] == 0 {
			add("It is "+q[0].Name.En+" today! "+q[0].Note.En, "今天是"+q[0].Name.Zh+"！"+q[0].Note.Zh)
		} else {
			add(q[0].Name.En+" in "+num(in[0])+" days. "+q[0].Note.En, "再过"+num(in[0])+"天就是"+q[0].Name.Zh+"。"+q[0].Note.Zh)
		}
	}
	for range 30 { // a fish that he does not know and that bites today
		q := One(r, Fishes)
		if w.Found[q.ID] != nil || q.Rare > 4 || !strings.Contains(q.Seasons, num(int(w.season()))) || strings.Trim(q.Where, "d") == "" {
			continue
		}
		en, zh := "", ""
		withBoth(func() { en = whereText(q.Where, whereNames) }, func() { zh = whereText(q.Where, whereNames) })
		when, wann := "", ""
		if q.To-q.From != 24 {
			when, wann = ", from "+num(q.From)+" to "+num(q.To)+" o'clock", "，"+num(q.From)+"点到"+num(q.To)+"点"
		}
		add("Somebody saw a "+strings.ToLower(q.Name.En)+": "+en+when+".", "有人见过"+q.Name.Zh+"："+zh+wann+"。")
		break
	}
	for range 30 { // the same for an insect
		q := One(r, Bugs)
		if w.Found[q.ID] != nil || q.Rare > 4 || !awake(q.Seasons, q.From, q.To, w.season(), m) {
			continue
		}
		en, zh := "", ""
		withBoth(func() { en = whereText(q.Where, bugWhere) }, func() { zh = whereText(q.Where, bugWhere) })
		add("There is a "+strings.ToLower(q.Name.En)+" about. Right now. "+en+".", "现在外面有"+q.Name.Zh+"，"+zh+"。")
		break
	}
	for range 20 { // what could go into a pot
		q := One(r, Dishes)
		if _, ok := w.Recipes[q.ID]; ok || len(q.Need) < 2 {
			continue
		}
		var a, b []string
		withBoth(func() {
			for _, n := range q.Need {
				a = append(a, strings.ToLower(tagName(n.Tag)))
			}
		}, func() {
			for _, n := range q.Need {
				b = append(b, tagName(n.Tag))
			}
		})
		add("I smelled it at somebody's window: "+strings.Join(a, " and ")+", in one pot. Try it.", "我在别人家窗外闻到的："+strings.Join(b, "加")+"，一锅做。你试试。")
		break
	}
	t := l[(w.Daily[key]+day+r.N(2))%len(l)]
	if f.def.ID == "bolt" {
		t.En = strings.ToUpper(t.En)
	}
	return t.String()
}

// withBoth runs one function in English and one in Chinese.
func withBoth(en, zh func()) {
	was := english
	english = true
	en()
	english = false
	zh()
	english = was
}

// ---- guests

var comeWords = []Tx{T("To your house? Now? I will just quickly be somebody who visits people.", "去你家？现在？等我一下，我得变成一个会串门的人。"), T("With pleasure. I will go ahead and act surprised when you open the door.", "好啊，我先走一步，等你开门我再装作很惊讶。"), T("I thought you would never ask. I had my shoes on. I have no shoes.", "就等你这句话，我鞋都穿好了。我没有鞋。")}

// aboutRoom names one of the things that stand in his house.
func (w *World) aboutRoom() string {
	var l []string
	for _, c := range w.places["home"].House.Cells {
		if !c.Shut {
			for _, p := range w.Rooms[c.ID].Pieces {
				if q := Furnitures[p.ID]; q != nil && q.Price > 0 {
					l = append(l, p.ID)
				}
			}
		}
	}
	if len(l) == 0 {
		return pick("So much room for thoughts!", "好宽敞，适合放想法！")
	}
	k := One(w.rnd, l)
	t := roomWords[(w.Clock.Day()+w.rnd.N(3))%len(roomWords)]
	return strings.ReplaceAll(t.String(), "%", Furnitures[k].Name.String())
}

var roomWords = []Tx{T("The % is standing exactly where I would have put it. I had not told anybody.", "“%”摆的位置和我想的一模一样，我可没跟别人说过。"), T("I like the %. It looks as if it had always been waiting for you.", "我喜欢这个“%”，看着像等了你很久。"), T("May I touch the %? … I have already touched it.", "我能摸摸这个“%”吗？……我已经摸过了。"),
	T("A room is good when one wants to sit down in it. I am sitting. In my mind.", "让人想坐下来的屋子就是好屋子。我坐下了，在心里。"), T("Who does the dusting of the %? I am asking for a friend. He is a robot.", "“%”上的灰是谁擦的？我替朋友问问，他是个机器人。"), T("If you ever move out I shall move into the %.", "哪天你要搬走，我就住进这个“%”里。")}

// ---- riddles

var riddleList = []struct {
	Q     Tx
	A     [3]Tx
	Right int
}{
	{T("I have two states and can only keep one. Who am I?", "我有两种状态，却只能留住一种。我是谁？"), [3]Tx{T("A flip-flop", "触发器"), T("A cat", "猫"), T("The weather", "天气")}, 0},
	{T("The more there is of me, the less you see.", "我越多，你看见的越少。"), [3]Tx{T("Coffee", "咖啡"), T("Darkness", "黑暗"), T("Leaves", "树叶")}, 1},
	{T("I run all day and never leave my place.", "我整天跑，却从不离开原地。"), [3]Tx{T("Moss", "小苔"), T("The river", "河"), T("The clock", "时钟")}, 2},
	{T("I have teeth and do not eat.", "我有牙，却不吃东西。"), [3]Tx{T("A comb", "梳子"), T("Otto", "奥托"), T("A crab", "螃蟹")}, 0},
	{T("What walks sideways and writes straight?", "什么横着走，却写得一手直的？"), [3]Tx{T("A snake", "蛇"), T("A typewriter", "打字机"), T("You", "你")}, 2},
	{T("Take one away and I am nothing, yet I am not zero.", "拿走一个我就什么都不是，可我又不是零。"), [3]Tx{T("One", "一"), T("Null", "空空"), T("A hole", "洞")}, 0},
	{T("It belongs to you, and the others use it more than you do.", "它是你的，别人却用得比你多。"), [3]Tx{T("Your bed", "你的床"), T("Your name", "你的名字"), T("Your umbrella", "你的伞")}, 1},
	{T("It gets wetter the more it dries.", "它越擦别人，自己越湿。"), [3]Tx{T("The rain", "雨"), T("A towel", "毛巾"), T("Fern", "阿蕨")}, 1},
	{T("I am always coming and never here.", "我一直在来，却从没到过。"), [3]Tx{T("Tomorrow", "明天"), T("The post", "信"), T("Moss", "小苔")}, 0},
	{T("You throw me out when you need me and take me in when you don't.", "用的时候把我扔出去，不用的时候把我收回来。"), [3]Tx{T("The broom", "扫把"), T("A guest", "客人"), T("The anchor", "船锚")}, 2},
	{T("The one who makes it does not need it. The one who gets it does not notice it.", "做它的人不需要它，得到它的人不知道它。"), [3]Tx{T("Breakfast", "早饭"), T("A dream", "梦"), T("A bug", "虫子")}, 2},
	{T("I am light as a feather, and yet nobody can hold me for ten minutes.", "我轻得像羽毛，可谁也憋不住我十分钟。"), [3]Tx{T("Breath", "一口气"), T("A secret", "秘密"), T("A soap bubble", "肥皂泡")}, 0},
}

func (w *World) riddles(s *S, f *Folk) string {
	if w.Daily["riddles"] > 0 {
		return pick("Three a night. More would make the moon jealous.", "一晚三个。再多，月亮要吃醋了。")
	}
	w.Daily["riddles"] = 1
	s.Say("hoot", T("Three riddles. Three answers. No help from the snail.", "三个谜语，三个答案，不许问蜗牛。"))
	from := w.rnd.N(len(riddleList))
	for i := range 3 {
		q := &riddleList[(from+i*5)%len(riddleList)]
		if s.talk("hoot", q.Q.String(), answers([]string{q.A[0].String(), q.A[1].String(), q.A[2].String()})) != q.Right {
			f.emote("gloom", 80)
			w.g.Sound("no")
			return pick("No. Come back when you are older than a day.", "不对。等你再老一天再来吧。")
		}
		f.emote("sparks", 60)
		w.g.Sound("ok")
	}
	w.befriend(f, 6)
	w.gain(15)
	w.stat("riddles")
	if w.fragment("owl") {
		return pick("All three. Then this is yours. I sat on it for a hundred years, it is quite warm.", "全对。那这个归你了。我孵了它一百年，还热乎呢。")
	}
	w.give("feather", 1, 2)
	return pick("Right again. Take a feather, I grow them myself.", "又答对了。送你根羽毛，自己长的。")
}

// folkDawn: new wishes in the morning; an old one is given up after a week.
func (w *World) folkDawn() {
	r, day, n := w.rnd, w.Clock.Day(), 0
	for _, d := range folkDefs {
		if q := w.Friends[d.ID]; q.Wish != "" {
			if r.P(12) {
				q.Wish = ""
				continue
			}
			n++
		}
	}
	for i := range folkDefs {
		d := folkDefs[(i+day)%len(folkDefs)]
		if q := w.Friends[d.ID]; n < 3 && q.Met && q.Wish == "" && d.ID != "oracle" && r.P(34) {
			q.Wish = One(r, d.Ask)
			n++
		}
	}
}
