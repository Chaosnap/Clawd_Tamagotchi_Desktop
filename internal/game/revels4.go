package game

import (
	"slices"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The words round the plays, and what a feast changes at home and in the letter box.

func setRevels() {
	add := func(id string, name, intro, so, well, diary Tx, do func(s *S) int) {
		revels[id] = &revel{name, intro, [2]Tx{so, well}, diary, do}
	}
	add("eve", T("Fold dumplings", "包饺子"),
		T("Good that you come! Pinch the edge shut, but only when the ring is there. One of them gets a coin. Remember which.", "来得正好！光圈一碰到皮边就捏一下。有一个要包硬币，记住是第几个。"),
		T("They look like Moss when she sleeps. They taste the same as the others.", "长得像小苔睡着的样子，味道倒是一样的。"),
		T("I could sell these. I will not. But I could.", "这个拿去卖都行。我不卖，但是能卖。"),
		T("Folded dumplings. One had a coin in it, all had a fold in the wrong place.", "包了饺子。有一个里面有硬币，每一个都有一道褶捏错了地方。"), foldDumplings)
	add("spring", T("Lion dance", "舞狮"),
		T("You are the front of the lion, Pip is the back. Six legs in all. Do not think about it, dance.", "你当狮子头，皮皮当狮子尾，一共六条腿。别想太多，跳就是了。"),
		T("The lion stumbled over itself. That is also lucky.", "狮子把自己绊了一跤，这也是好兆头。"),
		T("My sensors report: a real lion.", "传感器报告：是真狮子。"),
		T("Danced as a lion. The back half wanted to fly away twice.", "舞了一回狮子。后半截有两次差点飞走。"), lionDance)
	add("lantern", T("Guess the riddles", "猜灯谜"),
		T("Every lantern carries a riddle. Whoever is right may let it go.", "每盏灯笼都挂着一个谜语。猜对了，就能把它放上天。"),
		T("The night is long, the riddles will wait.", "夜还长，谜语会等你。"),
		T("All up in the sky. Now the moon has to guess.", "全都飞上去了。现在轮到月亮猜了。"),
		T("Let lanterns fly. Each one took a question along.", "放了灯笼，每一盏都带走了一个问题。"), guessLanterns)
	add("dragon", T("Row in the race", "赛龙舟"),
		T("The green boat still needs somebody who can keep time. To the reeds and back. Whoever drums is right.", "绿船还缺一个会踩点的。划到芦苇那边再回来，鼓点说了算。"),
		T("You rowed honestly. The water says so too.", "划得很实在，湖水也这么说。"),
		T("Faster than me. I will need a moment.", "比我还快。让我缓一缓。"),
		T("Raced over the lake in a green dragon. It never blinked.", "坐着绿色的龙划过了湖，它一眼都没眨。"), boatRace)
	add("qixi", T("Build the bridge", "搭鹊桥"),
		T("Up there two stars would like to meet. The magpies help, but somebody has to tell them where.", "天上有两颗星星想见面。喜鹊愿意帮忙，得有人告诉它们站哪儿。"),
		T("They waved to each other. That is something.", "它们隔着河挥了挥手，也算见过了。"),
		T("Look how bright it is now. I am not even jealous.", "你看，多亮啊。我一点都不嫉妒。"),
		T("Built a bridge of birds, so that two lights could stand next to each other.", "用小鸟搭了一座桥，让两盏光站到一起。"), magpieBridge)
	add("moon", T("Dice for mooncakes", "博饼"),
		T("Six dice, one bowl. Fours are good. Do not ask me why, it was so before I was old.", "六颗骰子一只碗，掷到四就好。别问为什么，我还没老的时候就这样了。"),
		T("The moon is round for everybody.", "月亮对谁都是圆的。"),
		T("What a throw! Even the bowl is surprised.", "这一把！连碗都惊了。"),
		T("Threw dice for mooncakes under a very round moon.", "在一个很圆的月亮下面掷骰子赢月饼。"), mooncakeDice)
	add("newyear", T("See the first sunrise", "看第一个日出"),
		T("I have a place on the peak from which it can be seen first. I have also swept it.", "山顶上有个地方看得最早，我还特意扫过了。"),
		T("One sunrise used up, 364 to go.", "日出用掉一个，还剩三百六十四个。"),
		T("One sunrise used up, 364 to go.", "日出用掉一个，还剩三百六十四个。"),
		T("Saw the first sunrise of the year. It looked used, but well cared for.", "看了今年第一个日出。看着像二手的，但保养得很好。"), firstSun)
	add("valentine", T("Catch hearts", "接住爱心"),
		T("Today they fall out of the sky. Catch as many as you can. Leave the bills on the ground.", "今天它们会从天上掉下来，能接多少接多少。账单就让它掉地上吧。"),
		T("The ones on the ground belong to the ants. They are happy as well.", "掉地上的归蚂蚁，它们也很开心。"),
		T("So many! You will have to give some away.", "这么多！你得送一些出去。"),
		T("Caught hearts all afternoon. Kept one, sent one.", "接了一下午的爱心。留了一颗，寄走一颗。"), catchHearts)
	add("arbor", T("Plant a tree", "种一棵树"),
		T("I began digging last year. The holes are ready now.", "我去年就开始挖了，现在坑正好。"),
		T("It stands. Trees are not particular.", "站住了。树不挑剔。"),
		T("Good work. We will talk again when it is taller than the house.", "种得好。等它比房子高了，我们再聊。"),
		T("Planted a tree. It does not know yet that it is mine.", "种了一棵树，它还不知道自己归我。"), plantDay)
	add("pie", T("Cut the pie", "切派"),
		T("Everybody gets the same. That is mathematics, and also peace.", "每个人都一样大。这是数学，也是和平。"),
		T("Some pieces are more equal than others.", "有几块比较平等。"),
		T("To the third decimal place! I am touched.", "精确到小数点后三位！我很感动。"),
		T("Cut a pie into equal pieces. The rest of the number is still coming.", "把派切得一样大。那个数剩下的部分还没到。"), cutPie)
	add("fool", T("Three boxes", "三个箱子"),
		T("Three boxes, three signs. Exactly one sign tells the truth. I did not write them. That was a lie.", "三个箱子，三块牌子，只有一块说真话。牌子不是我写的。这句是假的。"),
		T("Fooled. It is the day for it.", "被骗到了吧，今天就该这样。"),
		T("You have seen through nothing at all, namely me.", "你看穿了一个什么都没有的人，也就是我。"),
		T("Three signs, one truth. Nearly believed the wrong one.", "三块牌子，一句真话，差点信错。"), threeBoxes)
	add("egg", T("Look for eggs", "找彩蛋"),
		T("I have hidden ten of them round the plaza. I have also forgotten where. Hop!", "我在广场周围藏了十个，藏完就忘了藏哪儿。蹦起来！"),
		T("The rest will hatch, then they will find us.", "剩下的会自己孵出来，然后来找我们。"),
		T("You see everything! Even the one that I had not painted yet.", "你眼睛真尖！连我还没画完的那个都找到了。"),
		T("Looked for eggs in the grass. The grass looked back.", "在草里找彩蛋，草也在看我。"), huntEggs)
	add("kite", T("Fly the kite", "放风筝"),
		T("The wind is a letter without an address. Hold on tight!", "风是一封没写地址的信。抓紧了！"),
		T("It is up there and you are down here. That is how it should be.", "它在上面，你在下面，这就对了。"),
		T("You fly nearly like a bird. Nearly, I said.", "你飞得快赶上鸟了。我说的是快赶上。"),
		T("Flew a kite. For a moment it was not clear who was holding whom.", "放了风筝。有那么一会儿，说不清是谁牵着谁。"), flyKite)
	add("rest", T("Do nothing", "什么都不做"),
		T("The competition of the day: who can do nothing for longest. I have trained all year.", "今天的比赛：看谁什么都不做最久。我练了一整年。"),
		T("Doing nothing is hard work. Rest a little from it.", "什么都不做也很累的，歇会儿吧。"),
		T("Perfect form. Not a hair moved.", "满分，一根毛都没动。"),
		T("Did nothing for a whole minute. Proud of it, but did not show it.", "整整一分钟什么都没做。很骄傲，但没表现出来。"), doNothing)
	add("children", T("One, two, three, statue", "一二三木头人"),
		T("I count and look the other way. When I turn round, nobody has moved. That is the rule.", "我数数，背对着你们。我一回头，谁都不许动。规矩就这一条。"),
		T("I saw you. I see everything, I have three sensors.", "我看见你动了。我有三个传感器，什么都看得见。"),
		T("Nobody moved, and yet you are here. Unexplained.", "明明谁都没动，你却已经到这儿了，无法解释。"),
		T("Played statue. Pip is very bad at it, statues do not chirp.", "玩了木头人。皮皮很不擅长，木头人是不会叽叽喳喳的。"), statues)
	add("summer", T("Dance round the fire", "围着篝火跳舞"),
		T("The night is so short that we have to begin at once. Do not count the songs!", "今晚短得很，得马上开始。不许数唱了几首！"),
		T("The fire did not mind.", "篝火一点都不介意。"),
		T("Look, the fire is dancing as well now.", "看，连篝火都跟着跳起来了。"),
		T("Danced round a fire until it got light, which was soon.", "围着篝火跳到天亮，天亮得很快。"), roundFire)
	add("cat", T("Find the mayor", "找镇长"),
		T("I shall sit in a box. You will find me. If not, I shall not be sad, I shall be asleep.", "我要坐进箱子里，你来找。找不到我也不难过，我会睡着。"),
		T("You opened the wrong boxes with great dignity.", "你把错的箱子都开得很有尊严。"),
		T("Every time. Very well, you may stroke me once.", "回回都中。好吧，准你摸一下。"),
		T("Looked for the mayor in four boxes. He was in the one that he liked best.", "在四个箱子里找镇长，他在自己最喜欢的那个里。"), catBox)
	add("harvest", T("Weigh the pumpkins", "称南瓜"),
		T("Three pumpkins want to know how heavy they are. Take your time, they do.", "三个南瓜想知道自己有多重。慢慢来，它们也不急。"),
		T("Heavy enough. They have stopped asking.", "够重就行，它们不问了。"),
		T("To the strawberry! I would have needed until winter.", "精确到一颗草莓！换我得称到冬天。"),
		T("Weighed pumpkins against carrots. Everything has its weight, the pumpkin has more.", "拿胡萝卜称南瓜。什么都有分量，南瓜的分量多一点。"), weighIt)
	add("code", T("Find the wrong line", "找出写错的那行"),
		T("Three programs, in each one a line is wrong. I have looked at them all night. I have only two eyes.", "三个程序，每个都有一行写错了。我看了一晚上，我只有两只眼睛。"),
		T("The others are still running. We will know when they stop.", "剩下的还在跑，停了我们就知道了。"),
		T("Reviewed and approved. Merge!", "审查通过，合并！"),
		T("Found wrong lines in other people's programs. Did not look into my own.", "在别人的程序里找出了错。没去看自己的。"), findBroken)
	add("halloween", T("Costume contest", "变装比赛"),
		T("I go as nothing, as every year. And you? I have something to lend.", "我每年都扮成“没有”。你呢？我这儿有衣服可以借。"),
		T("Boo. That was meant kindly.", "嘘。这是夸你的意思。"),
		T("I got frightened, and I do not even have a heart.", "吓到我了，我连心都没有。"),
		T("Went as somebody else. Was recognised by the walk.", "扮成了别人，结果走路的样子被认出来了。"), costumes)
	add("sale", T("Only what is on the list", "只抢清单上的"),
		T("Everything has to go! Here is your list. Whoever takes more than that pays for a hobby.", "统统清仓！清单给你，拿多了就叫爱好了。"),
		T("Some of that nobody needed. Me neither, that is why it was here.", "有几样谁都不需要。我也不需要，所以才在这儿。"),
		T("Exactly what was on it. You are bad for business. I respect that.", "正好是清单上的。你对生意很不利，我敬你。"),
		T("Bought only what was on the list. The list was long.", "只买了清单上的。清单很长。"), rushSale)
	add("snow", T("Build a snowman", "堆雪人"),
		T("The snow is just right: it sticks, and it does not ask questions.", "雪正好：黏得住，也不多问。"),
		T("He leans a little. So do I.", "他有点歪，我也是。"),
		T("Look, he is smiling. Or that is the carrot.", "看，他在笑。也可能是胡萝卜。"),
		T("Built a snowman. We looked at each other for a while.", "堆了个雪人，我们对看了好一会儿。"), buildSnowman)
	add("solstice", T("Keep the light going", "把光传下去"),
		T("The longest night. Somebody has to pass the light on until morning. I would do it, but I am lying here.", "最长的一夜，得有人把光传到天亮。本来该我来，可我正躺着呢。"),
		T("It went out, it was lit again. That is how it has always been done.", "灭了，又点上了。一直都是这么过来的。"),
		T("All the way to the morning. From now on the days get longer. You are welcome.", "一直传到了天亮。从明天起白天变长，不用谢。"),
		T("Kept four lanterns going through the longest night.", "最长的一夜，守着四盏灯笼没让它们灭。"), fourLamps)
	add("xmaseve", T("Light the tree", "点亮圣诞树"),
		T("Every note lights a lamp. I would do it alone, but then there would be only one.", "唱对一个音，就亮一盏灯。我自己来也行，那就只有一盏了。"),
		T("Bright enough. Some lamps are shy.", "够亮了，有几盏灯比较害羞。"),
		T("Oh. Oh! May I sit on it?", "哇。哇！我可以坐上去吗？"),
		T("Sang until the tree was lit. Hung up a stocking, just in case.", "唱到圣诞树全亮了。回家挂了只袜子，以防万一。"), lightTree)
	add("christmas", T("Whose present is it?", "这是谁的礼物？"),
		T("The labels have come off. I priced the paper, not the names. Help me: who gets what?", "名签全掉了，我只给包装纸定了价。帮帮我：哪份是谁的？"),
		T("Everybody has something now, and some have already swapped.", "人人都有了，有几个已经换过一轮。"),
		T("Every single one right. You know us well.", "一份都没错。你真了解我们。"),
		T("Shook presents and guessed names. In the last one was mine.", "摇礼物，猜名字。最后一份是我的。"), swapPresents)
	add("yearend", T("Direct the fireworks", "指挥烟花"),
		T("They call, you fire. I stand here with the broom. Afterwards is also part of it.", "他们喊什么，你就放什么。我拿着扫把等着，收尾也是一部分。"),
		T("The sky was full, and so is my dustpan.", "天上是满的，我的簸箕也是。"),
		T("Every wish fulfilled. I will sweep with pleasure.", "有求必应。我扫得心甘情愿。"),
		T("Painted the sky for the last evening of the year. It had to be swept afterwards.", "在一年的最后一晚给天空画画，画完得扫。"), directSky)
	add("since", T("Remember together", "一起回忆"),
		T("I have brought three questions. They are about you.", "我带了三个问题，都是关于你的。"),
		T("It does not matter how many it was. It was many.", "是多少不重要，反正很多。"),
		T("You remember everything. Then I may forget some of it.", "你都记得，那我就可以忘掉一些了。"),
		T("It is the day the light went on. Everybody came. I brought myself.", "是灯亮起来的那一天。大家都来了，我把自己带来了。"), memories)
	add("birthday", T("The party", "去派对"),
		T("There they are! We have practised the singing. Twice.", "来啦！我们练过唱歌了，练了两遍。"),
		T("Happy birthday! Take as long as you like for it.", "生日快乐！慢慢过，不着急。"),
		T("Happy birthday! Take as long as you like for it.", "生日快乐！慢慢过，不着急。"),
		T("Today it was all about somebody else, and it was the best day.", "今天全是在给别人过，却是最好的一天。"), func(s *S) int { return s.W.party(s) })
}

// ---- at home

// partyRoom hangs something up in the living room as well, and puts something beside the door.
func (w *World) partyRoom() {
	p := w.places["home"]
	if p == nil || p.House == nil {
		return
	}
	for i := 0; i < len(p.Things); {
		if t := p.Things[i]; t.Tag == "feast" {
			p.Remove(t)
		} else {
			i++
		}
	}
	f := w.festal
	if f == nil {
		return
	}
	c, q := p.House.Cells[0], fineries[f.ID]
	line := c.Floorline()
	add := func(name string, x, y, lift, z int) *Thing {
		t := &Thing{S: festive(name), X: x, Y: y, Lift: lift, Z: z, Tag: "feast", Phase: x & 255, block: []int{0, 0, 0, 0}}
		if px.Has("u_" + name) {
			t.S = px.Get("u_" + name)
		}
		p.Things = append(p.Things, t)
		return t
	}
	if q.Hang[0] == "lantern_paper" {
		for x := c.X + 16; x < c.X+c.W-8; x += 32 {
			add("lantern_paper", x, line, 52, -30)
		}
	} else {
		for i := range c.W / 33 {
			add(q.Hang[i%len(q.Hang)], c.X+17+i*33, line, 57, -30)
		}
	}
	front := line + floorDeep + 1
	switch f.ID {
	case "xmaseve", "christmas":
		add("xmas", c.X+24, line+7, 0, 0)
		add("wreath", c.X+c.W-16, line, 34, -4)
		t := add("stocking", c.X+46, line, 24, 0)
		if f.ID == "christmas" && w.feast == f && w.Daily["stocking"] == 0 {
			t.Use = "stocking"
		}
	case "eve", "spring", "lantern":
		add("couplets", c.X+10, line, 26, -4)
		add("fu", c.X+c.W/2+34, line, 34, -4)
	case "halloween", "harvest":
		add("pumpkin_lamp", c.X+c.W-14, front, 0, 0) // not at the door, where it would hide him
	case "birthday":
		t := add("table_white", c.X+c.W/2-38, front, 0, 0) // beside him, not before him
		t.Pane = laid([]string{"cookies", "cake_birthday", "icecream"})
		if w.feast == f {
			t.Use = "feast"
		}
	case "valentine", "qixi", "egg":
		add("pot", c.X+c.W-14, front, 0, 0)
	}
	p.Sort()
}

// emptyStocking: something is in it on Christmas morning.
func emptyStocking(s *S, t *Thing) {
	w := s.W
	t.Use = ""
	w.Daily["stocking"] = 1
	s.A.Dir = Away
	s.Loop("backidle", 40)
	s.A.Dir = Front
	w.g.Sound("paper")
	gift := One(w.rnd, []string{"topaz", "amethyst", "pearl", "record", "starfruit", "chocolate"})
	w.give(gift, 1, 3)
	w.give("cookies", 2, 2)
	w.fly(s.A, "stars")
	s.Do("happy")
	s.Say("hero", T("Something was in it! And a crumb. Somebody has already tasted it.", "里面真有东西！还有一点渣，有人先尝过了。"))
	s.Hush()
}

// dawnFeast is the letter that lies in the box on the morning of a feast.
func (w *World) dawnFeast() {
	f := w.feastOf(w.Clock.Today())
	if f == nil || f.ID == "birthday" {
		return
	}
	q, r := fineries[f.ID], revels[f.ID]
	if q == nil || r == nil {
		return
	}
	when := clockText(f.From)
	gift, n := "", 0
	if slices.Contains([]string{"spring", "christmas", "newyear", "since", "moon"}, f.ID) {
		gift, n = q.Gift, 1
	}
	w.post(q.Host, T("Today: "+f.Name.En+"! "+f.Note.En+" From "+when+" at the plaza: "+r.Name.En+". Everybody will be there.", "今天是"+f.Name.Zh+"！"+f.Note.Zh+when+" 起在广场："+r.Name.Zh+"。大家都会来。"), gift, n)
	if f.ID == "christmas" && w.Flags["stocking"] == 0 {
		w.Flags["stocking"] = w.Clock.Day()
	}
}
