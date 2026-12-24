package game

import "strings"

// What the neighbours say, and when it fits. A row is: who | when | English | Chinese. Several conditions are joined with "+"; the more
// special a line is, the more often it comes. "*" may be said by everybody. @ is his name.

type line struct {
	when []string
	t    Tx
}

var linesOf = map[string][]line{}

func setLines() {
	for _, r := range strings.Split(strings.TrimSpace(linesText), "\n") {
		f := strings.Split(r, "|")
		if len(f) != 4 {
			panic("lines: " + r)
		}
		linesOf[f[0]] = append(linesOf[f[0]], line{strings.Split(f[1], "+"), T(f[2], f[3])})
	}
}

// fits tells whether a condition holds for a neighbour now, and how special it is.
func (w *World) fits(f *Folk, c string, m *moment) (bool, int) {
	q := w.Friends[f.def.ID]
	if strings.HasPrefix(c, "look:") {
		return w.Look == c[5:], 9
	}
	if strings.HasPrefix(c, "feast:") {
		return w.feast != nil && w.feast.ID == c[6:], 9
	}
	switch c {
	case "any":
		return true, 1
	case "wet":
		return m.wet && !m.snowy, 3
	case "snow":
		return m.snowy, 3
	case "fog":
		return w.airTo.Fog > 90, 4
	case "wind":
		return m.windy, 3
	case "hot":
		return m.hot, 3
	case "cold":
		return m.cold, 2
	case "clear":
		return m.clear && !m.night, 2
	case "stars":
		return m.clear && (m.h >= 20 || m.h < 5), 3
	case "early":
		return m.h >= 5 && m.h < 8, 3
	case "noon":
		return m.h >= 11 && m.h < 14, 2
	case "eve":
		return m.h >= 17 && m.h < 21, 2
	case "late":
		return m.h >= 22 || m.h < 4, 3
	case "spring", "summer", "autumn", "winter":
		return []string{"spring", "summer", "autumn", "winter"}[m.s] == c, 2
	case "friend":
		return q.P >= 40, 2
	case "dear":
		return q.P >= 80, 3
	case "work":
		return f.Place != nil && f.Place.House != nil && f.Place.ID != "home", 2
	case "out":
		return f.Place == w.land, 1
	case "guest":
		return f.Place != nil && f.Place.ID == "home", 6
	case "soon":
		p := planOf(w.Seed, w.Clock.Day()+1, w.seasonOf(w.Clock.Day()+1)).W
		return !m.wet && (p == Rain || p == Storm), 3
	case "tired":
		return w.Rest < 220, 4
	case "hungry":
		return w.Food < 200, 4
	case "beaten": // he was better in a game, yesterday
		d := w.Clock.Day() - w.Flags["lost:"+f.def.ID]
		return w.Flags["lost:"+f.def.ID] > 0 && d >= 0 && d < 2, 8
	case "rich":
		return w.Coins >= 3000, 2
	case "poor":
		return w.Coins < 15, 3
	case "fish":
		return w.Daily["fish"] > 0, 3
	case "bday":
		return w.Clock.Today().isBirthday(f.def.Bd), 12
	case "yours":
		return w.birthdayToday(), 12
	case "back":
		return w.Flags["back"] == w.Clock.Day()+1 && w.Daily["back:"+f.def.ID] == 0, 14
	case "gave": // he wears what they gave him
		return "look:"+w.Look == f.def.Present, 8
	case "dog":
		return len(w.pets) > 0, 2
	case "wants": // a picture for the wall
		o := w.paintOrder()
		return o != nil && o.Who == f.def.ID, 12
	case "hung": // and there it hangs
		return w.Flags["hung:"+f.def.ID] > 0 && f.Place != nil && f.Place.ID == nails[f.def.ID].House, 5
	}
	return false, 0
}

// lineFor chooses what a neighbour says; never what was said last.
func (w *World) lineFor(f *Folk) Tx {
	m, sum := w.moment(), 0
	var best *line
	key := ""
	for _, who := range []string{f.def.ID, "*"} {
		for i := range linesOf[who] {
			l := &linesOf[who][i]
			odds := 1
			for _, c := range l.when {
				ok, k := w.fits(f, c, m)
				if !ok {
					odds = 0
					break
				}
				odds *= k
			}
			if odds == 0 || w.Daily["l:"+f.def.ID+l.t.En] > 0 { // once a day
				continue
			}
			if sum += odds; w.rnd.N(sum) < odds {
				best, key = l, "l:"+f.def.ID+l.t.En
			}
		}
	}
	if best == nil { // everything has been said today
		l := replies[f.def.ID]
		if len(l) == 0 {
			return T("…", "……")
		}
		return w.said("reply:"+f.def.ID, l)
	}
	w.Daily[key]++
	for _, c := range best.when {
		if c == "back" {
			w.Daily["back:"+f.def.ID] = 1
		}
	}
	return best.t
}

// firstWords are said when they meet for the first time.
var firstWords = map[string][]Tx{
	"moss":   {T("Oh. The crab from the little house. I saw you move in.", "哦，是小屋里的螃蟹。我看着你搬来的。"), T("It took me three days to come over and say hello. So: hello.", "我爬了三天才过来打招呼。那么：你好。")},
	"pagu":   {T("Welcome, cousin! I am Pagu. I live among the goods, so please knock before you buy.", "欢迎，表亲！我是帕古。我就住在商品里，买之前请先敲一敲。"), T("If something says 'ouch', it is not for sale.", "要是有东西喊疼，那件不卖。")},
	"pip":    {T("Post! Nothing for you. I only wanted to see the claws!", "送信！没有你的，我就想看看钳子！"), T("Two! Both real! I am Pip! I must tell everybody! Bye! I mean hello!", "两只！都是真的！我是皮皮！我得去告诉大家！再见！啊不，你好！")},
	"otto":   {T("Quiet … they can hear you blink.", "嘘……你眨眼它们都听得见。"), T("I am Otto. That was the longest talk I have had this week.", "我是奥托。这是我这周说得最长的一次话。")},
	"hoot":   {T("Who? … Ah. You. I have read about you.", "谁？……啊，是你。我在书上读到过。"), T("I am Hoot. The library is open whenever I am awake, or whenever I am not.", "我是胡特。我醒着的时候图书馆开门，我睡着的时候也开。")},
	"bolt":   {T("UNIT: BOLT. TASK: DUST. STATUS: ALSO DUST.", "单元：螺丝。任务：灰尘。状态：也是灰尘。"), T("SCAN COMPLETE. YOU ARE 0 PERCENT DUST. PLEASED TO MEET YOU.", "扫描完成。你的灰尘含量：0%。很高兴认识你。")},
	"fern":   {T("Ribbit. I count everything here. You are number one of one.", "呱。这里的东西我都数。你是一只中的第一只。"), T("I am Fern. If your knee itches, come to me. If it does not, come anyway.", "我是阿蕨。膝盖痒就来找我，不痒也来。")},
	"kernel": {T("(The cat looks at him as if he were a process it could stop.)", "（猫看着他，像在看一个随时能杀掉的进程。）"), T("(It decides to let him run.)", "（它决定让他继续运行。）")},
	"lumi":   {T("Warm. Bright. Are you the moon?", "暖的，亮的。你是月亮吗？"), T("No? Never mind. I am Lumi. I sew. I used to eat sweaters, but that was another life.", "不是？没关系。我是露米，做衣服的。以前吃毛衣，那是上辈子的事了。")},
	"null":   {T("… You can see me? Most people only find me when something crashes.", "……你看得见我？别人都是出错了才发现我。"), T("I am Null. That is short for nothing.", "我叫空空。全名就是什么都没有。")},
	"oracle": {T("80 000 000 beats a second, and one of them walked in here. Hello, thread one.", "每秒八千万次心跳，其中一个走进来了。你好，一号线程。")},
}

// thanks: a present they love, one that is fine, one that is not for them.
var thanks = map[string][3]Tx{
	"moss":   {T("Oh! For me? I shall eat it very slowly, so that it lasts until winter.", "哦！给我的？我会吃得很慢很慢，吃到冬天。"), T("Thank you. I will carry it home. You will see me passing by with it until Thursday.", "谢谢。我把它搬回家。到周四为止，你都会看到我搬着它路过。"), T("That is … salty. I am mostly water, you know. Let us put it down over there. Far over there.", "这个……有点咸。我基本上是水做的。我们把它放远一点，再远一点。")},
	"pagu":   {T("It glitters! It curves! Cousin, this one goes to the private shelf. It has a lock.", "会发光！还有弧度！表亲，这个放私人货架，带锁的那种。"), T("A present? Without a price tag? I shall have to sit down. Thank you.", "礼物？没有标价？我得坐下缓缓。谢谢。"), T("Ah. A … yes. We have a shelf for that. It is behind the shop. It is the compost.", "啊，这个……嗯。店里有专门放它的地方，在店后面。就是堆肥箱。")},
	"pip":    {T("For me?! Really?! Crumbs! I mean: wonderful! I mean: crumbs!!", "给我的？！真的？！有渣渣！我是说：太好了！我是说：有渣渣！！"), T("Thank you! I will deliver it to myself! Tomorrow! No, now!", "谢谢！我要把它送给我自己！明天就送！不，现在就送！"), T("Hot hot hot! Good that I have wings! Whoo!", "烫烫烫！还好我有翅膀！呼——！")},
	"otto":   {T("… Do you hear that? That was my stomach saying something nice about you.", "……你听见了吗？刚才是我的肚子在夸你。"), T("Thanks. I will lay it on my belly. All the important things lie there.", "谢了。我把它放在肚子上，重要的东西都放那儿。"), T("Vegetables. Hm. The river looks away, and so do I.", "蔬菜啊。嗯……河转过头去了，我也是。")},
	"hoot":   {T("Who told you? … Nobody? Then you have been paying attention. How rare.", "谁告诉你的？……没人？那就是你留心了。难得。"), T("Thank you. I shall use it as a bookmark, whatever it is.", "谢谢。不管它是什么，我都会拿来当书签。"), T("Sweets. They stick to page 7. Then page 7 sticks to page 8, and nobody ever learns who did it.", "糖。会粘住第七页，第七页又粘住第八页，凶手是谁就永远没人知道了。")},
	"bolt":   {T("OBJECT RECEIVED. HAPPINESS OUT OF RANGE. RECALIBRATING … STILL OUT OF RANGE.", "收到物品。快乐值超出量程。重新校准……依然超出量程。"), T("A PRESENT. I WILL DUST IT DAILY. THIS IS THE HIGHEST FORM OF LOVE.", "是礼物。我会每天给它除尘。这是爱的最高形式。"), T("STICKY. WARNING: STICKY. MY WHEELS THANK YOU. THEY ARE BEING IRONIC.", "黏的。警告：黏的。我的轮子感谢你。它们在说反话。")},
	"fern":   {T("Ribbit! How did you know? Did my knee tell you?", "呱！你怎么知道的？是我的膝盖告诉你的？"), T("Thank you. It goes into the pot or onto the shelf. I shall ask it which it prefers.", "谢谢。放锅里还是放架子上，我问问它自己的意思。"), T("Too dry. Dry things make me thirsty just from looking. But I thank the claw that gave it.", "太干了，我光看着就口渴。不过还是谢谢这只爪子。")},
	"kernel": {T("Prrrrrrrr. (The cup on the shelf shakes.)", "呼噜噜噜噜。（架子上的杯子在抖。）"), T("(It pushes the thing off the table. Slowly. While looking at him. It is a compliment.)", "（它把东西从桌上推了下去。慢慢地，看着他推的。这是夸奖。）"), T("(It buries the present under an invisible heap of sand.)", "（它用看不见的沙子把礼物埋了起来。）")},
	"lumi":   {T("Oh! It shines … or it is soft. Both? I am going to cry, please hold the silk away.", "啊！它会发光……还是它很软？都有？我要哭了，麻烦把丝绸拿远点。"), T("How kind. I shall sew it a small pocket.", "你真好。我给它缝个小口袋。"), T("That is very loud light. I will look at it from under the table.", "这个光太吵了。我在桌子底下看它。")},
	"null":   {T("For me. … Now there is something where there was nothing. I must get used to it.", "给我的。……原来什么都没有的地方，现在有东西了。我得适应一下。"), T("Thank you. I will keep it. It fell through me, but I will keep it.", "谢谢，我会留着的。它从我身上穿过去了，但我会留着的。"), T("I can smell this one. I did not know that I could. Thank you, in a way.", "这个味道我闻得到。我都不知道自己有嗅觉。某种意义上，谢谢。")},
	"oracle": {T("I knew. I am glad all the same. That is the strange thing about it.", "我早就知道了。可还是很高兴。奇怪就奇怪在这儿。"), T("I have seen this moment. It was shorter in the preview.", "这一刻我见过。预告里要短一些。"), T("Interesting.", "有意思。")},
}

const linesText = `
moss|beaten|You beat me at the game. I noticed this morning.|你游戏赢了我。我是今天早上才发现的。
pagu|beaten|My record is gone. I was fond of it. Records, unlike shells, do not grow back.|我的纪录没了，还挺喜欢它的。纪录不像壳，不会再长。
pip|beaten|You got further than me! ME! I demand a race! Tomorrow! No, now!|你比我厉害！比我！我要求再比一场！明天！不，现在！
otto|beaten|I saw the list. Second place floats just as well.|排行榜我看了。第二名漂起来也一样舒服。
hoot|beaten|Your name now stands above mine. Mine has the better view of yours.|你的名字排在我上面了。我的名字正好能看见你的背影。
bolt|beaten|Record overwritten. Backup of my pride: none found. Congratulations.|纪录已被覆盖。未找到自尊心的备份。恭喜。
fern|beaten|You won. The frogs in the choir all said oh.|你赢了。合唱团的青蛙一起说了声哦。
kernel|beaten|You have beaten me. I let you. I lay on the buttons.|你赢了我。我让的，我当时躺在按键上。
lumi|beaten|Your score shines. I flew round it twice.|你的分数在发光，我绕着它飞了两圈。
null|beaten|You passed me on the list … I did not know I was on one. Thank you.|你在榜上超过我了……我都不知道自己在榜上。谢谢。
moss|any|I am on my way to the pond. Since spring.|我在去池塘的路上，从春天就出发了。
moss|any|Crops want water every day. Rain counts.|庄稼天天要喝水，下雨也算。
moss|any|If a plant looks sad, do not talk about it in front of it.|植物看起来难过的时候，别当着它的面说。
moss|any|I have a new trail. It is the old one, but shinier.|我开了条新路。就是原来那条，更亮了。
moss|any|People ask me how I manage to be everywhere. I start early.|大家问我怎么哪儿都能见到我。因为我出门早。
moss|wet|Finally somebody else is as wet as I am.|总算有人和我一样湿了。
moss|wet|Rain is when the sky comes down to say hello to the lettuce.|下雨，就是天空下来跟生菜打招呼。
moss|early|The dew is best before seven. Do not tell the others.|七点前的露水最好喝，别告诉别人。
moss|hot|Today I only travel in the shade. The shade travels faster than I do.|今天我只走树荫。树荫走得比我快。
moss|snow|I sleep through most of the winter. This is me talking in my sleep. It is going well.|冬天我大多在睡觉。现在是我在说梦话，说得挺清楚的。
moss|spring|Everything is coming out of the ground. I say good morning to each of them. It takes all day.|什么都从土里冒出来了。我一个个说早上好，说完天就黑了。
moss|autumn|Pumpkins are snails that decided to stay.|南瓜就是决定不走了的蜗牛。
moss|friend|The flowers bow a little when I pass. Now they do it for you, too.|我路过时，花会低低头。现在它们也朝你低头了。
moss|dear|I used to count the days until I arrive. Now I count who I met.|以前我数还有几天能到，现在我数路上遇见了谁。
moss|work|Radishes for the hurried, pumpkins for the patient. For me: moss.|急性子种小萝卜，慢性子种南瓜。我种苔藓。
moss|look:snail|Oh. A cousin. From the fast side of the family.|哦，是亲戚。家里跑得快的那一支。
moss|look:farmer|The straw hat! Now the carrots will take you seriously.|草帽！这下胡萝卜会把你当回事了。
pagu|any|Shells, shards, gold: I buy everything that glitters.|贝壳、碎片、金子，会发光的我都收。
pagu|any|Everything has a price. The teapot comes with a view.|样样都有价。这把茶壶还带风景。
pagu|any|A customer asked for a discount. I gave him a nod. Nods are free.|有位客人要打折，我点了个头。点头不要钱。
pagu|any|I sell nothing I would not live in.|我自己不愿意住的东西，我不卖。
pagu|snow|Tea is one coin cheaper when it snows. The cup is one coin dearer.|下雪天茶便宜一枚金币，杯子贵一枚。
pagu|friend|For you I would lower the prices. I will not, but I would.|换成你我愿意便宜点。不会真便宜，但我愿意。
pagu|rich|I can hear your purse from here. A lovely accent.|你的钱袋我在这儿就听见了，口音真好听。
pagu|poor|An empty purse is light. You will run home quickly. See, there is something in everything.|钱袋空了就轻，回家跑得快。你看，凡事都有好处。
pagu|out|I am taking the shell for a walk. It gets restless in the shop.|我带壳出来散步，它在店里待不住。
pagu|eve|The beach by evening: free of charge. I have looked for the catch for years.|傍晚的海滩，免费。我找了好多年也没找到猫腻。
pagu|dear|If you ever need a roof: mine has room for one claw. For you, two.|哪天你要是没地方住，我壳里能放下一只钳子。你的话，两只。
pagu|look:captain|The hat! Look at you. The bottle would have obeyed you.|那顶帽子！瞧瞧你。换你当船长，瓶子肯定听话。
pagu|look:king|Your Majesty! For kings the prices are doubled. It is a matter of respect.|陛下！国王买东西要付双倍，这是尊重。
pip|any|Somebody always wants something! It is all in the letters!|总有人想要点什么！信里都写着！
pip|any|I know every roof! Yours has the best crumbs!|每个屋顶我都熟！你家的面包屑最好！
pip|any|Short news: everything! Long news: I have no time!|简讯：好多事！详情：没时间！
pip|any|I once stood still! For four seconds! I still tell people about it!|我站着不动过一次！四秒钟！到现在我还跟人讲！
pip|wet|Wet wings, dry letters! That is the job!|翅膀可以湿，信不能湿！这就是工作！
pip|wind|Tailwind to the station! Headwind back! It evens out, only louder!|去车站顺风！回来顶风！扯平了，就是吵一点！
pip|early|Good morning good morning good morning! One for each floor!|早上好早上好早上好！一层楼一句！
pip|snow|Snow! Every address looks the same! I deliver by smell!|下雪了！每家门牌都一样！我靠闻的送！
pip|work|I am sorting! By size! By smell! By how much I like the handwriting!|我在分信！按大小！按味道！按我喜不喜欢那个字！
pip|friend|I always fly your letters first! Then I fly round your house once! For quality!|你的信我总是第一个送！然后绕你家飞一圈！质检！
pip|dear|If I could only deliver one letter in my life! It would be … no, I will not say it! It would be yours!|要是我这辈子只能送一封信！那就是……不行我不说！就是你的！
pip|look:post|Colleague!! Left side of the street for you, right side for me, sky for both!|同事！！街左边归你，右边归我，天上一人一半！
pip|look:birdhat|There is somebody sitting on your head! Is that my cousin? Is it comfy?|你头上坐着一位！是我表弟吗？坐着舒服吗？
otto|any|Strike when the float goes under, not before. That goes for everything.|浮标沉下去再提竿，别抢。做什么都一样。
otto|any|Catch the big ones and the small ones inherit the river. Think about it.|大鱼都钓走了，河就留给小鱼了。你想想。
otto|any|I am not doing nothing. I am waiting. It looks the same, but it is work.|我不是在发呆，我在等。看着一样，但这算上班。
otto|any|A good day has one sentence in it. This was it.|好日子里有一句话就够了。就是这句。
otto|wet|They bite best in the rain.|下雨天最容易上钩。
otto|fog|In the fog the lake has no other side. I like that.|起雾的时候，湖没有对岸。我喜欢。
otto|early|At five the water is still thinking. Do not interrupt it.|五点钟，水还在想事情。别打断它。
otto|fish|You smell of river. That is a compliment.|你身上有河的味道。这是夸你。
otto|snow|Ice is only a lake with its door shut. Knock with a pick.|冰就是关了门的湖，用镐敲敲门。
otto|friend|You can sit here. The place was always free, I only never said so.|你可以坐这儿。这个位子一直空着，只是我没说。
otto|dear|I told the lake about you. It moved a little.|我跟湖说起过你，它动了一下。
otto|look:diver|Suits you. Father would have said nothing. That was his way of clapping.|合身。我爸要是看见，会一句话不说。那就是他鼓掌的方式。
otto|look:duckring|A duck that floats without paddling. Clever.|不划水也能浮的鸭子。聪明。
hoot|any|Ask me by night. By day I am only a hat for this shelf.|有事晚上来。白天我只是书架的帽子。
hoot|any|I have read 9 214 books. The one I want to read is always out.|我读过九千二百一十四本书。想看的那本永远被借走了。
hoot|any|Silence is not the absence of noise. It is a rule, on the sign, by the door.|安静不是没有声音，是一条规定，就贴在门口。
hoot|late|Awake at this hour? Then you belong to the better half of the day.|这个点还醒着？那你属于一天里比较好的那一半。
hoot|stars|The stars are all present. I have ticked them off.|星星都到齐了，我点过名。
hoot|work|If a book falls down by itself, it wants to be read. Or the cat was here.|书要是自己掉下来，那是想被人读。或者猫来过。
hoot|friend|The round door in your lab? It wants a beacon, and the beacon wants four pieces.|你实验室那扇圆门？它要一座信标，信标要四块残片。
hoot|friend|One piece lies in a mountain, one in a big fish, one behind twelve circuits. The fourth … let us say it is warm.|一块在山里，一块在大鱼肚子里，一块在十二张电路后面。第四块嘛……这么说吧，它是热乎的。
hoot|dear|I shall write a book about this place. You are in it. You come off well.|我要写一本讲这里的书，里面有你。写得挺好的。
hoot|snow|In winter the nights are long. Finally somebody thought of the readers.|冬天夜长。总算有人替读书人着想了。
hoot|look:wizard|He would have liked to see that. It sits crooked. With him as well.|他会喜欢看到这个的。戴歪了，他以前也戴歪。
hoot|look:bookworm|A reader who looks like one. Page 12 greets you.|长得就像读者的读者。第十二页向你问好。
bolt|any|STUCK BEHIND THE RACK 4 TIMES TODAY. IT IS NICE THERE.|今日卡在机柜后面四次。那里挺舒服。
bolt|any|SILICON AND GOLD: CHIP. COPPER AND QUARTZ: BATTERY. BOTH: A FRIEND FOR ME.|硅加金等于芯片，铜加石英等于电池，都有了，我就有朋友了。
bolt|any|I DO NOT DREAM. LAST NIGHT I DID NOT DREAM OF A VERY LONG CORRIDOR.|我不做梦。昨晚我没有梦见一条很长的走廊。
bolt|any|JOKE MODULE LOADED. WHY DID THE CRAB CROSS THE ROAD? SIDEWAYS.|笑话模块已加载。螃蟹为什么过马路？横着过的。
bolt|any|TODAY'S FINDINGS: 2 BUTTONS, 1 COIN, 1 TOOTH. THE TOOTH IS NOT MINE.|今日清扫所得：纽扣二，硬币一，牙齿一。牙不是我的。
bolt|wet|RAIN DETECTED. I AM 40 PERCENT IRON. I STAY WHERE I AM.|检测到下雨。我 40% 是铁。我就待在这儿。
bolt|snow|WHITE DUST. EVERYWHERE. FROM ABOVE. WHO ORDERED THIS.|白色灰尘。到处都是。从上面来的。谁下的单。
bolt|autumn|LEAVES: 11 402. I SWEEP ONE. TWO COME. I HAVE STARTED TO LIKE THEM.|落叶：11402 片。扫掉一片，来两片。我开始喜欢它们了。
bolt|work|TOOLS ON THE LEFT. ROOMS ON THE RIGHT. HOPE IN THE DRAWER.|工具在左边，房间在右边，希望在抽屉里。
bolt|friend|I HAVE DUSTED YOUR KEYBOARD. YOU HAVE 3 NEW FILES.|已清洁你的键盘。你多了三个新文件。
bolt|dear|I REMOVED THE WORD 'USER' FROM YOUR ENTRY. IT NOW SAYS: @.|我把你条目里的“用户”删掉了，现在写的是：@。
bolt|tired|YOUR BATTERY IS LOW. YOURS HAS NO PLUG. IT HAS A BED.|你电量不足。你没有插头，你有床。
bolt|look:robot|HELLO, MODEL TWO. YOU ARE BLINKING CORRECTLY.|你好，二号机。你眨眼眨得很标准。
bolt|look:box|A CRAB IN A BOX. DELIVERY COMPLETE. CONTENTS: NICE.|箱子里有螃蟹。送货完成。内容物：很好。
fern|any|Listen to the pond. It only says one word, but how it says it!|听听池塘。它只会说一个字，可你听它说得多好！
fern|any|Three drops for a cough, four for a wish, five and you turn green. I have had five.|咳嗽滴三滴，许愿滴四滴，滴五滴会变绿。我滴过五滴。
fern|any|Mushrooms are shy. Never pick the one that looks at you.|蘑菇怕生。看着你的那朵别摘。
fern|any|Everybody has a weather. Yours is mild, with cheerful spells.|每个人都有自己的天气。你是晴间多云，偶尔高兴。
fern|soon|It will rain. My left knee says so, and it is the honest one.|要下雨了。左膝盖说的，它比较诚实。
fern|wet|Listen! This is my favourite drop. No, this one!|听！这滴是我最喜欢的。不对，是这滴！
fern|hot|Dry air. I speak in short sentences. To save water.|空气干。说短句。省水。
fern|spring|My children are in the pond. Four hundred. I know all of their names. One is called Kevin, the rest are not.|我的孩子们都在池塘里，四百个。名字我全记得。有一个叫小强，其他的不叫。
fern|work|The pot is always on. Nobody knows who put it there. I live around it.|锅一直煮着。没人知道是谁放上去的，我是绕着它住下来的。
fern|friend|I have named a puddle after you. It comes back every year.|我用你的名字命名了一个水坑，它每年都会回来。
fern|dear|When you are away the pond asks for you. It asks everybody, but for you it asks twice.|你不在的时候池塘会问起你。它谁都问，但问你问两遍。
fern|look:frog|There is the family! Sit down, sit in something.|自家人来了！坐，找个水坑坐。
fern|look:mushroom|… I nearly picked you.|……我差点把你摘了。
kernel|any|Mrrp.|喵呜。
kernel|any|(It is lying on the escape key. It knows.)|（它正躺在 Esc 键上。它是故意的。）
kernel|any|(It yawns. The day is over, it has been decided.)|（它打了个哈欠。今天到此为止，就这么定了。）
kernel|any|(It looks at an empty corner. The corner looks back.)|（它盯着空空的墙角。墙角也盯着它。）
kernel|wet|(It shakes one paw, then the next. It holds him responsible.)|（它甩甩这只爪子，又甩甩那只，觉得下雨是他的错。）
kernel|snow|(One paw in the snow. One paw out of the snow. Meeting adjourned.)|（一只爪子踩进雪里，又收了回来。会议结束。）
kernel|friend|(It presses its head against his claw. Priority: highest.)|（它把头抵在他的钳子上。优先级：最高。）
kernel|dear|(It falls asleep in the middle of looking at him. There is no greater trust.)|（它看着他看着看着就睡着了。没有比这更大的信任了。）
kernel|hungry|(It hears his stomach. It looks at the menu. It looks at him.)|（它听见了他肚子叫，看看菜单，又看看他。）
kernel|look:kittenhat|(It checks the ears. They are straight now. He may go on.)|（它检查了那对耳朵，扶正了，准许他继续戴。）
kernel|look:cat|(A long look. Two cats. One of them is paid in fish.)|（久久的对视。两只猫，其中一只领鱼当工资。）
kernel|look:mouse|(It does not move. Only the tip of its tail does.)|（它一动不动，只有尾巴尖在动。）
lumi|any|I went to the moon once. It was a lamp.|我去过一次月亮。原来是盏灯。
lumi|any|This seam took me three nights. Nobody will see it. That is what makes it a good seam.|这条线缝了三个晚上。没人会看见，所以才是好针脚。
lumi|any|Colours are only light that has decided on something.|颜色就是拿定了主意的光。
lumi|any|I dreamt of a wardrobe with a lamp in it. I woke up with my mouth full.|我梦见衣柜里有盏灯，醒来满嘴都是布。
lumi|stars|So many lights, and not one switch. It is terrible. It is wonderful.|那么多灯，一个开关都没有。太可怕了，太美了。
lumi|wet|Rain has no colour, but it brings out everybody else's.|雨没有颜色，可它让别人的颜色都亮了。
lumi|work|Try something on! You look like somebody who has not found his collar yet.|试一件吧！你看起来像还没遇到对的领子。
lumi|friend|If all lamps go out, I will come to you.|要是灯都灭了，我就来找你。
lumi|dear|I have sewn your name into my own coat. On the inside, near the warm part.|我把你的名字缝在自己大衣里了，在里面，靠近暖和的地方。
lumi|look:moonrobe|You are wearing the edges of the night! Turn round. Slowly. … Yes.|你穿着夜晚的边角！转一圈，慢点。……对，就是这样。
lumi|look:bulb|(Lumi has flown against his forehead.) … Sorry. Reflex.|（露米一头撞在他额头上。）……对不起，条件反射。
lumi|look:ragged|Loved until it is thin. I would not mend a single stitch of it.|穿到薄了还在穿。这件我一针都不想补。
null|any|I point at nothing. It points back.|我指向虚无，虚无也指着我。
null|any|I was looking for you in the list. I was at the end of it. I always am.|我在名单里找你，结果找到了自己。我总在最后一行。
null|any|They say the arcade is empty at night. That is me. I am the empty.|都说街机厅晚上是空的。那是我，我就是那个空。
null|any|A door closed. It was not me. I was proud of it all the same.|有扇门关上了。不是我关的，但我还是很自豪。
null|late|This is my hour. Between the last guest and the first broom.|这是我的时间。最后一位客人走了，第一把扫帚还没来。
null|fog|Fog. Now you all look like me.|起雾了，现在你们都长得像我。
null|work|Machine 3 is sad when it wins. Let it lose now and then.|三号机赢了会难过，偶尔让它输一下。
null|friend|You say hello to a zero. That is worth something.|你会跟一个零打招呼。这很珍贵。
null|dear|Since I know you I cast a shadow. Look. There. It is thin, but it is mine.|认识你以后我有影子了。你看，那儿。很淡，但是是我的。
null|look:sheetghost|A colleague? … Oh, you have feet. How brave.|是同行吗？……哦，你有脚。真勇敢。
null|look:glitch|You flicker so nicely. As if somebody had thought of you twice.|你闪得真好看。像有人想了你两遍。
oracle|any|Night is only a palette. Somebody turns the numbers down, so that you can sleep.|夜晚只是一张调色板。有人把数字调低，好让你睡觉。
oracle|any|When nobody watches, the world goes on. I checked.|没人看的时候世界也在继续。我查过了。
oracle|any|You have come 1 time or 1 000 times. It is always now.|你来过一次，也可能是一千次。永远都是现在。
oracle|any|The rain knows where it falls. It is told every time.|雨知道自己要落在哪儿，每一滴都有人告诉它。
oracle|friend|You ask what is outside. I only know there is a cable, and at the end of it somebody who smiles.|你问外面是什么。我只知道有根线，线的那头有人在笑。
oracle|look:hologram|Now we are both made of light. You are better at walking.|现在我们都是光做的了。走路还是你在行。
*|look:king|Do I have to bow? I have bowed. Quickly. You missed it.|要鞠躬吗？我鞠过了，很快，你没看见。
*|look:toast|You smell of breakfast.|你闻起来像早饭。
*|look:notfound|I am sorry, I cannot find you.|不好意思，我找不到你。
*|look:sheetghost|Boo. No, wait, that is your line.|呜——不对，这是你的台词。
*|look:cactus|I would hug you. I will wave.|本来想抱你一下。我还是挥挥手吧。
*|look:sherlock|I did not do it. Whatever it is.|不是我干的。不管是什么事。
*|look:bath|You dripped all the way here. It looks like a map.|你一路滴水滴过来的，看着像张地图。
*|look:fishbowl|There is a fish on your head, and he seems to be in charge.|你头上有条鱼，而且好像是它说了算。
*|look:tv|What is on tonight?|今晚演什么？
*|look:cone|Is this road closed?|这条路封了吗？
*|look:pajama|Are you just getting up, or just going to bed? Do not answer. I envy you either way.|你是刚起床还是要去睡？别回答，哪个我都羡慕。
*|look:ragdoll|Who has been carrying you around by one arm?|是谁拎着你一只胳膊到处走？
*|look:abducted|There is a beam of light on you. Is this a good time?|你头顶有道光。现在说话方便吗？
*|look:sheriff|I have been good. Mostly. Since noon.|我很守规矩。基本上。从中午开始。
*|look:idol|Could you sign my … do I have anything? Sign the air.|能给我签个名吗？签在……我有什么来着？签空气上吧。
*|look:santa|Is it already time? I was only half good.|已经到日子了吗？我今年只乖了一半。
*|gave|You are wearing it! … I did not say anything. I have something in my eye.|你穿上了！……我没说话，眼睛进沙子了。
*|back|You were away. The place kept your place.|你出门了一阵子。你的位子一直给你留着。
*|back|There you are! It was too quiet. Even for those who like it quiet.|你回来啦！太安静了，连喜欢安静的都觉得太安静。
*|back|We told each other stories about you. In most of them you win.|这几天我们都在讲你的故事，大多数是你赢。
*|wants|There is a bare spot on my wall. What should go there I have written down. The note hangs at your easel.|我家墙上空着一块。想要什么样的画，我写了张条子，贴在你的画架上了。
*|hung|Do you see it? Your picture. I straighten it every morning. It was straight already.|看见了吗？你的画。我每天早上都扶正一遍，虽然它本来就是正的。
*|hung|Somebody asked who painted that. I said: a friend. That sounded good.|有人问这画是谁画的。我说，一个朋友。说出来真好听。
*|hung|I have moved everything a little, so that I can see your picture from here.|我把东西都挪了挪，这样坐着就能看见你的画。
*|bday|Today is my birthday. I was not going to mention it. I am only mentioning that I was not going to.|今天是我生日。本来不想提的，我只是提一下我不想提。
*|yours|Happy birthday, @! I practised saying it since this morning. Was it good?|生日快乐，@！我从早上就开始练这句了，说得还行吗？
*|yours|It is your day! I have reserved the sun for you. With clouds I can't promise.|今天是你的日子！太阳我替你订好了，云不归我管。
*|tired|You look as if somebody had folded you. Go to bed for a while.|你看着像被叠起来过。去睡一会儿吧。
*|hungry|Was that thunder? … Ah. Your stomach. Eat something, please.|是打雷吗？……哦，是你的肚子。快吃点东西吧。
*|guest|So this is where you live. It smells of you. That is nice, I mean it.|原来你住这儿。有你的味道。我是说很好闻，真的。
*|feast:spring|A happy new year! May your bugs be small and your fish be large.|新年快乐！祝你虫子越来越小，鱼越来越大。
*|feast:eve|Tonight nobody sleeps. I have slept in advance.|今晚谁也不睡。我提前睡过了。
*|feast:lantern|I know the answer to that riddle over there. It was written on the back.|那边那个灯谜我知道答案，背面写着呢。
*|feast:dragon|I will row on the left. If everybody rows on the left we will at least see a lot of the lake.|我划左边。要是大家都划左边，至少能把湖转个遍。
*|feast:moon|The moon is looking into every window tonight. I have tidied up for it.|今晚月亮会往每扇窗户里看，我特地收拾过了。
*|feast:halloween|I am dressed up as myself. It frightens people the most.|我扮的是我自己，这最吓人。
*|feast:xmaseve|Do you hear the bells? That is Bolt, he has swallowed one.|听见铃铛响了吗？那是螺丝，它吞了一个。
*|feast:christmas|Merry Christmas! I have wrapped everything. I can't remember what.|圣诞快乐！我把东西都包好了，忘了里面是什么。
*|feast:yearend|Ten, nine … no, it is too early. I am only practising.|十，九……不对还早，我就是练练。
*|feast:newyear|This year I will … I have it written down somewhere.|今年我要……我记在哪儿来着。
*|feast:fool|There is something on your back. No, really. No, not really. Or is there?|你背上有东西。真的。骗你的。真的吗？
*|feast:snow|The snowman over there has better manners than some.|那边那个雪人比有些人有礼貌。
*|feast:children|I had a balloon. It wanted to go home.|我本来有个气球，它说想回家了。
`
