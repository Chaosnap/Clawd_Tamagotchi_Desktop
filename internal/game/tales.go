package game

import (
	"strconv"
	"strings"
)

// Tales: three little scenes with every neighbour, when they have become friends. They are written in a small language, one step a line:
//
//	f|English|Chinese        the neighbour speaks
//	h|…  n|…                 he speaks; a voice tells
//	ask|…                    he is asked; the answers follow: - | answer | reply (each in both languages)
//	do|clip   set|clip       he does something; he goes on like that
//	sign|name  fly|what      over the neighbour's head
//	go|place|minute          the camera turns to a sight, at a certain light
//	wait|ticks  give|id|n  note|…  flag|key  sound|name
//
// A tale begins with # neighbour friendship English title | Chinese title.

type tale struct {
	who   string
	from  int // friendship
	title Tx
	steps [][]string
}

var tales = map[string][]*tale{}

func setTales() {
	var t *tale
	for _, r := range strings.Split(strings.TrimSpace(talesText), "\n") {
		if r = strings.TrimSpace(r); r == "" {
			continue
		}
		if r[0] == '#' {
			f := strings.SplitN(r[2:], " ", 3)
			q := strings.Split(f[2], "|")
			n, _ := strconv.Atoi(f[1])
			t = &tale{who: f[0], from: n, title: T(q[0], q[1])}
			tales[f[0]] = append(tales[f[0]], t)
			continue
		}
		f := strings.Split(r, "|")
		if n := map[string]int{"f": 3, "h": 3, "n": 3, "ask": 3, "-": 5, "note": 3}[f[0]]; n > 0 && n != len(f) {
			panic("tales: " + r)
		}
		t.steps = append(t.steps, f)
	}
}

// taleOf gives the next tale that somebody can tell, or nil.
func (w *World) taleOf(f *Folk) *tale {
	q, l := w.Friends[f.def.ID], tales[f.def.ID]
	if q.Step >= len(l) || q.P < l[q.Step].from || w.Daily["tale:"+f.def.ID] > 0 || f.def.ID == "oracle" && w.Flags["ending"] == 0 {
		return nil
	}
	return l[q.Step]
}

// tell plays a tale. What it gives is given together with the step in the story, so that nothing is lost or given twice.
func (w *World) tell(s *S, f *Folk, t *tale) {
	h, id := w.hero, f.def.ID
	from, back := w.here, [3]int{h.X >> 8, h.Y >> 8, h.Dir}
	defer func() { w.light = nil }()
	for i := 0; i < len(t.steps); i++ {
		r := t.steps[i]
		var x Tx
		if len(r) > 2 {
			x = T(r[1], r[2])
		}
		switch r[0] {
		case "f":
			s.Say(id, x)
		case "h":
			s.Say("hero", x)
		case "n":
			s.Say("", x)
		case "ask":
			var opts []string
			var l [][]string
			for i+1 < len(t.steps) && t.steps[i+1][0] == "-" {
				i++
				l = append(l, t.steps[i])
				opts = append(opts, pick(t.steps[i][1], t.steps[i][2]))
			}
			k := s.talk(id, x.String(), answers(opts))
			w.Flags["said:"+id+num(w.Friends[id].Step)] = k + 1
			a := l[k]
			if a[4] != "" {
				who := id
				if strings.HasPrefix(a[4], "（") && id != "kernel" {
					who = ""
				}
				s.Say(who, T(a[3], a[4]))
			}
		case "do":
			s.Hush()
			s.Do(r[1])
		case "set":
			s.A.set = r[1]
		case "sign":
			f.emote(r[1], 90)
		case "fly":
			w.fly(&f.Actor, r[1])
		case "sound":
			w.g.Sound(r[1])
		case "wait":
			n, _ := strconv.Atoi(r[1])
			s.Hush()
			s.Wait(n)
		case "go":
			n, _ := strconv.Atoi(r[2])
			w.stage(s, f, r[1], n)
		case "note":
			w.note(x, "")
		case "flag":
			w.Flags[r[1]] = 1
		case "give":
			n := 1
			if len(r) > 2 {
				n, _ = strconv.Atoi(r[2])
			}
			w.give(r[1], n, 2)
			s.Wait(30)
		}
	}
	q := w.Friends[id]
	q.Step++
	q.P = min(100, q.P+3)
	w.Daily["tale:"+id] = 1
	w.stat("tales")
	w.gain(15)
	s.Hush()
	s.A.set = ""
	if w.here != from { // home again, the way they came
		done := false
		w.g.Tilt(true, func() {
			w.goTo(from.ID, back[0], back[1], back[2])
			w.light = nil
			w.settleAir()
			f.put(from, back[0]+22, back[1])
			f.face(-1, 0)
			done = true
		})
		for !done || w.g.tilt != nil {
			s.Wait(1)
		}
	}
}

func answers(l []string) (o []choice) {
	for _, t := range l {
		o = append(o, choice{text: t})
	}
	return
}

// staged is the light of a scene that does not happen now.
type staged struct {
	min int
	air Air
}

// stage goes to a sight with somebody, at the hour that the tale wants.
func (w *World) stage(s *S, f *Folk, place string, min int) {
	p := w.places[place]
	s.Hush()
	done := false
	w.g.Tilt(false, func() {
		x := p.W/2 - 14
		for _, t := range p.Things {
			if t.Use == "sit" || t.Use == "fire" {
				x = t.X - 16
			}
		}
		_, y := p.Near(x, p.Spots["in"][1], 12)
		w.goTo(place, x, y, Right)
		f.put(p, x+30, y)
		f.face(-1, 0)
		q := dayWeather{W: Sunny, To: 1440, Way: 1}
		q.fill(func(i, n int) int { return n / 2 })
		a := q.air(w.Clock.Day(), min, w.season(), 0)
		a.White = w.airTo.White
		w.light = &staged{min, a}
		done = true
	})
	for !done || w.g.tilt != nil {
		s.Wait(1)
	}
	s.Wait(40)
}

const talesText = `
# moss 20 The way|路程
f|I have a plan. I want to see the sea.|我有个计划：我想去看海。
h|It is ten minutes from here.|离这儿才十分钟。
f|For you. I have worked it out: I arrive in the autumn of next year.|那是你。我算过了，我明年秋天到。
ask|What should I take along?|路上该带点什么？
-|An umbrella|一把伞|I am wearing one. It is called a house.|我身上就背着一把，叫房子。
-|Something to eat|一点吃的|Berries. One for every milestone. Then let there be two milestones.|浆果，一个里程碑吃一颗。那就定两个里程碑吧。
-|A friend|一个朋友|… They all walk too fast. But I have noticed that some come back.|……他们都走得太快了。不过我发现，有的会走回来。
f|Take these. Sow them behind me, then I can see which way I came.|这个给你。种在我身后，我就能看见自己是从哪儿来的。
give|seed:strawberry|6
note|Moss is on the way to the sea. It is ten minutes. It takes a year.|小苔要去看海。路程十分钟，要走一年。

# moss 45 Inside|壳里
f|Do you want to know what is inside my shell?|你想知道我壳里有什么吗？
h|A bed? A lamp?|床？台灯？
f|A seed. It fell in two winters ago. I did not want to wake it.|一颗种子。前年冬天掉进来的，我没忍心叫醒它。
fly|leaf
n|Something small and green looked out from under the shell.|壳边探出来一点小小的绿色。
f|This morning it knocked. From inside.|今天早上它敲门了，从里面敲的。
ask|What do we do with it?|拿它怎么办？
-|Plant it in the sun|种到太阳底下|Then it will be taller than both of us. I should like to look up to somebody I know.|那它会长得比我们俩都高。能抬头看一个认识的人，挺好的。
-|Let it stay with you|让它留在你那儿|That is what I told it. It said: all right, but I grow.|我也是这么跟它说的。它说：行，不过我会长。
f|It has a little brother. I have made him into a hat for you. You need not water him. You may.|它还有个弟弟，我给你做成了帽子。不用浇水。想浇也行。
give|look:sapling

# moss 80 The sea|海
f|I have stopped walking.|我不走了。
h|Are you tired?|累了吗？
f|No. A ladybird passed me on her way back. She said: it is only water.|不是。有只瓢虫从那边回来，路过我，说：不就是水嘛。
do|think
n|So he picked the snail up. It was quite easy. Nobody had thought of it before.|于是他把小苔抱了起来。其实很轻。之前谁也没想到可以这样。
go|seaside|1112
wait|90
f|…|……
f|It does not stop.|它没有尽头。
h|No.|嗯。
f|Good. Then there is no need to hurry.|那就好，那就不用赶了。
wait|60
n|They sat there until the lamp of the lighthouse went on.|他们一直坐到灯塔亮起来。
f|I was going to write 'arrived' into my little book. I shall write 'was accompanied'.|我本来想在本子上写“到达”。现在我想写“有人陪”。
sign|heart
give|conch|1
note|Moss has seen the sea. The sea has seen Moss.|小苔见到海了，海也见到小苔了。

# pagu 20 Moving house|换壳
f|Cousin, I need an honest opinion. That is rare goods.|表亲，我需要一句实话。这东西最近缺货。
f|The shell pinches. I have three offers: a teapot, a boot, and a tin can.|壳有点挤了。我看中三处新房：茶壶、靴子、铁罐。
ask|Which one?|选哪个？
-|The teapot|茶壶|It whistles when I am angry. Then everybody would know.|我一生气它就会叫，那大家不就都知道了。
-|The boot|靴子|Roomy. But the other boot is said to be still looking for it.|宽敞。可听说另一只靴子还在找它。
-|The tin can|铁罐|Modern. But everybody who comes past reads the label aloud.|新潮。可谁路过都要念一遍标签。
f|You are right, whichever it was. I stay where I am and eat less.|你说得对，不管你说的是哪个。我还是住老地方，少吃点。
f|For the consultation. I have entered it under 'expenses'.|这是咨询费，我记在成本里了。
give|amethyst|1

# pagu 45 The captain|船长
f|I was a captain once. For one afternoon.|我当过船长，当了一个下午。
h|On a ship?|在船上？
f|In a bottle. It was floating past, and nobody was at the wheel.|在瓶子里。它刚好漂过去，没人掌舵。
f|We discovered an island. It was this one. From the other side.|我们发现了一座岛，就是这座。从另一边发现的。
ask|Do you believe me?|你信吗？
-|And then?|后来呢？|Then the cork came off, and I became a merchant. Merchants stay dry.|后来瓶塞掉了，我就改行做生意。做生意不会湿。
-|Do you miss it?|会想念吗？|Only when it is windy. So, mostly.|刮风的时候会。也就是经常。
f|The hat is still good. It has been waiting for a head with ideas.|帽子还好好的，一直在等一个有主意的脑袋。
give|look:captain

# pagu 80 The first coin|第一枚金币
f|Come with me for a moment. I want to show you something that is not for sale.|跟我来一趟。给你看一样不卖的东西。
go|seaside|1285
f|This is the first coin I ever earned. A child gave it to me for a shell.|这是我挣的第一枚金币，有个孩子拿它买一只壳。
f|My shell. I was in it.|是我的壳，我当时还在里面。
h|Did you sell it?|你卖了？
f|I said: it is occupied. The child said: then keep the coin, for the rent.|我说：里面有人住。孩子说：那这钱你留着，交房租。
set|sit
wait|50
f|Since then I ask high prices. One never knows when somebody generous comes by.|从那以后我开价都很高。谁知道什么时候又会来一个大方的人呢。
f|And once a year I give the sea its change.|然后每年一次，我给大海找零。
sound|coin
n|A coin flew out over the water. It glittered for a long time on its way down.|一枚金币飞了出去，落进水里。它往下沉，亮了很久。
f|From today you pay less. Do not tell anybody. I have a reputation.|从今天起，给你算便宜点。别说出去，我还要面子。
flag|cheap
give|pearl|1
note|Pagu's prices are high because somebody was generous once.|帕古的价格那么高，是因为曾经有人很大方。

# pip 20 No address|没写地址的信
f|Quick quick quick! Question! How many letters have I carried?|快快快！考考你！我一共送过多少封信？
ask|Well? Well?|多少？多少？
-|A hundred|一百|That was before breakfast!|那是早饭前的数！
-|A million|一百万|Nearly! Twelve thousand four hundred and six!|差一点！一万两千四百零六封！
-|Too many|太多了|There is no such number!|没有这个数！
f|And guess how many of them were for me!|再猜猜！有几封是写给我的！
wait|60
f|… It is a nice round number.|……是个圆圆的数。
h|Zero?|零？
sign|bang
f|You said it! Not me! I have to fly! Post!|是你说的！我可没说！我得飞了！送信！
give|feather|2
note|Pip carries everybody's letters and has never got one. I own a pencil.|皮皮送大家的信，自己一封也没收到过。我有铅笔。

# pip 45 For the sparrow|麻雀收
h|I have a letter here. Can you deliver it?|我有封信，你能送一下吗？
f|Of course! Who for! The address is …|当然！给谁的！地址是……
wait|50
f|… 'For the sparrow on the roof.'|……“屋顶上的麻雀收。”
f|I know all the sparrows here. There is … there is only one.|这儿的麻雀我全认识。一共……一共就一只。
ask|What did he write?|他在信里写了什么？
-|Thank you for the post.|谢谢你来送信。|（Pip read it, turned it round, and read the back, too. There was nothing on the back.）|（皮皮读完，翻过来，把背面也读了一遍。背面什么都没写。）
-|Come in, there are crumbs.|进来坐，有面包屑。|（Pip read it three times. At the word 'crumbs' the wings trembled.）|（皮皮读了三遍。读到“面包屑”的时候翅膀在抖。）
-|This letter wants to be read slowly.|这封信请慢慢读。|（Pip read it as slowly as possible. It took four seconds.）|（皮皮用最慢的速度读完了，花了四秒钟。）
n|Then nobody said anything for a whole minute. That had never happened before.|然后整整一分钟没人说话。这是从来没有过的事。
f|I will deliver it! To me! Tomorrow morning! I will knock twice!|我要把它送出去！送给我自己！明天早上！我要敲两次门！
sign|heart
f|Take my spare cap! You are staff now!|备用的帽子给你！你现在是正式员工了！
give|look:post

# pip 80 Above|上面
f|Have you ever been above the clouds?|你去过云上面吗？
h|I have four legs and no feathers.|我有四条腿，没有羽毛。
f|To the peak, then! Early! I will show you where the post comes from!|那就去山顶！要早！我带你看信是从哪儿来的！
go|peak|352
f|There.|你看。
wait|60
f|Every morning the sun writes the same letter to everybody. I only carry the copies.|每天早上，太阳给大家写同一封信。我送的都是抄本。
h|What does it say?|上面写了什么？
f|'Still here. Yours, the sun.'|“我还在。太阳敬上。”
h|That is a good letter.|是封好信。
f|Shh. This is the only place where I am quiet.|嘘。我只有在这儿才安静。
wait|110
n|They were quiet together for eleven seconds. It is still the record.|他们一起安静了十一秒。这个纪录保持到现在。
sign|heart
give|sunflower|3
note|The sun writes to everybody, every day. Pip showed me the original.|太阳每天给每个人写信，皮皮带我看了原件。

# otto 20 The big one|那条大的
f|I once had a fish on the hook … this big.|我钓到过一条鱼……有这么大。
h|That big?|这么大？
f|No. This big. My arms were too close together.|不，这么大。刚才手没张开。
ask|…|……
-|How much did it grow today?|今天它又长了多少？|A little, each time I tell it. I feed it well.|每讲一次就长一点，我喂得好。
-|I believe you|我信你|… Nobody has said that before. Then I must be honest: up to here.|……头一回有人这么说。那我得老实点：到这儿。
-|What became of it?|后来呢？|I looked at it, it looked at me. We agreed that it had won.|我看看它，它看看我。我们一致认为是它赢了。
f|Here, the good bait. If you meet it: give it my regards, and nothing else.|这是好鱼饵。要是碰上它，替我问个好，别的就算了。
give|bait|12

# otto 45 Below|水下
f|People think the lake ends at the top.|大家都以为湖到水面就结束了。
f|That is only the lid.|那只是盖子。
ask|…|……
-|What is at the bottom?|底下有什么？|A bicycle, a statue, and my grandfather's watch. It still runs. That is why fish are punctual.|一辆自行车，一座雕像，还有我爷爷的表。表还在走，所以鱼都很准时。
-|Are you never afraid?|你不怕吗？|Of course I am. Then I come up, breathe, and go down again. That is all there is to diving.|怕啊。怕了就上来喘口气，再下去。潜水就这么回事。
f|This was my father's. It is a little wide. But so is the lake.|这是我爸的，有点大。不过湖也大。
give|look:diver

# otto 80 Hand in hand|手拉手
f|Otters hold hands when they sleep on the water.|水獭在水上睡觉要拉着手。
h|So that nobody drifts away.|免得漂散了。
f|My family lives down the river. I have always slept with the pier. It has a good grip.|我家人在下游。我一直是拉着栈桥睡的，它抓得很稳。
go|lake|1312
n|The pier creaked. The water was still warm from the day.|栈桥嘎吱响。水里还留着白天的温度。
do|give
n|He held out a claw.|他伸出了一只钳子。
f|Careful with the pinching.|别夹太紧。
h|I have a gentle setting.|我有轻柔档。
wait|120
n|When they woke up they were still in the same place. Only the lake had turned a little.|醒来的时候他们还在原地，只是湖转了一点点。
sign|heart
give|pearl|1
note|Slept on the lake, holding on to Otto. Did not drift.|拉着奥托在湖上睡了一觉，没有漂走。

# hoot 20 Overdue|逾期
f|There is a book that has been out for ninety-three years.|有一本书，借出去九十三年了。
h|Who has it?|谁借的？
f|The card says 'H.' I have a suspicion.|借书卡上写着“胡”。我怀疑一个人。
ask|…|……
-|You?|你？|Who? … Yes. It is under my pillow. I have not finished it. The ending looks sad.|谁？……对，就在我枕头底下。我没看完，结局好像有点伤心。
-|A ghost?|是鬼？|He has a card of his own. He returns everything. Blank.|鬼有自己的借书卡，每本都还，还回来是空白的。
-|I won't tell|我不说出去|Discretion. The good chair is yours from now on.|守口如瓶。以后好椅子归你。
f|Tell me: do you read the last page first?|你说，看书要不要先看最后一页？
ask|Well?|怎么样？
-|Always|每次都看|Then you already know that it ends well. How restful.|那你早就知道结局很好了，真省心。
-|Never|从不|Brave. I shall give you a thick one.|勇敢。那借你一本厚的。
-|I eat it|我会把它吃掉|… Kindly leave your claws at the counter.|……请把钳子寄存在柜台。
give|book|1

# hoot 45 The hat|帽子
f|In my youth I was the assistant of a wizard.|年轻时，我给一位巫师当过助手。
h|A real one?|真的巫师？
f|He could make things vanish. Mostly his own glasses.|他能让东西消失，主要是他自己的眼镜。
f|One evening he said: Hoot, hold my hat, I shall be back in a moment.|有天晚上他说：胡特，帮我拿着帽子，我马上回来。
h|And?|然后呢？
f|It has been a long moment. I am counting.|这个“马上”有点长。我一直在数。
ask|…|……
-|He will come back|他会回来的|Who knows. Until then a hat should not be alone.|谁知道呢。在那之前，帽子不该孤零零的。
-|You miss him|你想他了|Who? … Yes.|谁？……嗯。
f|Wear it. If a deep voice asks for it, say that I kept it dry.|你戴着吧。要是有个低沉的声音来要，就说我一直没让它淋雨。
give|look:wizard

# hoot 80 One too many|多了一颗
f|I have counted the stars every night for sixty years. There is something I must tell you. Come up to the peak.|六十年来，我每晚都数星星。有件事得告诉你，到山顶来。
go|peak|1405
f|Since a certain evening there has been one too many.|从某天晚上起，就多了一颗。
h|Perhaps you counted twice.|也许你数重了。
f|I did count twice. It was too many both times.|我是数了两遍，两遍都多。
f|Down there. Between the trees. It goes out around eleven. Lately it has been later.|在下面，树中间那颗。以前十一点左右就灭，最近晚了些。
do|lookout
h|That is my window.|那是我家的窗户。
f|I know. I have entered it all the same. It needs a name.|我知道。可我还是记进去了。得给它起个名字。
ask|What shall I write?|写什么好？
-|@|@|A good name for a star. Short, and it comes back every evening.|好名字。短，而且每天晚上都会回来。
-|Not Yet Asleep|还没睡|Fitting. I shall write it small, so as not to wake it.|很贴切。我写小一点，免得吵醒它。
-|Home|家|… Yes. Then I need not look it up.|……嗯。那就不用查了。
sign|stars
give|fossil|1
note|There is a star that is my window. It is in Hoot's list.|有一颗星星是我家的窗户，记在胡特的清单里。

# bolt 20 Definition|定义
f|QUERY: WHAT IS A FRIEND. 412 ANSWERS FOUND. NONE FITS THROUGH MY DOOR.|查询：什么是朋友。找到 412 个结果，没有一个进得了我的门。
ask|PLEASE ASSIST.|请协助。
-|Somebody who comes back|会再回来的人|DUST COMES BACK. IS DUST A FRIEND? … SAVED.|灰尘也会回来。灰尘是朋友吗？……已保存。
-|You need not tidy up for them|来了不用打扫的人|ERROR. ERROR. … INTERESTING.|错误。错误。……有意思。
-|I don't know either|我也不知道|THEN WE ARE TWO. THIS IS A PARTIAL RESULT.|那我们是两个了。这算部分结果。
f|I WILL BUILD ONE, TO BE SURE. IN STOCK: 1 BODY, 0 COURAGE.|保险起见，我打算造一个。库存：身体 1，勇气 0。
give|gear|3

# bolt 45 Model two|二号机
f|THE FRIEND IS FINISHED. IT HAS YOUR SHAPE. THIS WAS NOT PLANNED.|朋友造好了。外形像你。这不在计划内。
h|Does it speak?|它会说话吗？
f|IT SAID: 'PLEASE TRY ME ON.' THEN I NOTICED THAT IT IS HOLLOW.|它说：“请试穿。”然后我发现它是空心的。
ask|WHAT NOW.|怎么办。
-|I can be inside|我可以待在里面|THEN IT IS NOT HOLLOW ANY MORE. PROBLEM SOLVED.|那就不空心了。问题解决。
-|You did that well|做得真好|PRAISE RECEIVED. STORING. STORING. MEMORY FULL. WORTH IT.|收到表扬。存储中。存储中。内存已满。值得。
give|look:robot

# bolt 80 Dust|灰尘
f|REPORT: EVERYTHING IS CLEAN. NO TASKS LEFT. THIS FEELS LIKE A LOOSE SCREW.|报告：全部干净。没有任务了。感觉像松了一颗螺丝。
h|Come along. I know where there is more dust.|跟我来，我知道哪儿还有灰。
go|peak|1370
f|…|……
f|WARNING. DUST: NOT COUNTABLE. IT IS SHINING.|警告。灰尘：无法统计。它们在发光。
h|Those are stars.|那是星星。
f|HOOT SAYS STARS ARE MADE OF DUST. SO AM I. SO ARE YOU.|胡特说星星是灰尘做的。我也是。你也是。
h|Do you want to clean it up?|你想把它扫干净吗？
wait|80
f|… NO.|……不。
f|NEW TASK FOUND: LOOK. TIME REMAINING: UNKNOWN. STATUS: HAPPY.|发现新任务：看。剩余时间：未知。状态：开心。
sign|heart
give|battery|3
note|Showed Bolt the stars. He did not sweep. He looked.|带螺丝去看了星星。没有扫，就看着。

# fern 20 The knees|膝盖
f|My left knee says rain, my right knee says sun. They have not spoken to each other since Tuesday.|左膝盖说下雨，右膝盖说天晴。它们从周二起就不说话了。
ask|Whom do you believe?|你信谁？
-|The left one|左膝盖|It is the older one. It has seen more puddles.|左边那个年纪大，见过的水坑多。
-|The right one|右膝盖|An optimist! It will be glad, it hardly ever hears that.|乐观！它会高兴的，难得有人信它。
-|The calendar|我看日历|Ribbit. That is cheating with paper.|呱。用纸作弊。
f|Drink this and wait until tomorrow. One of them will apologise.|喝了这个，等到明天。它们俩总有一个要道歉。
give|herbtea|1

# fern 45 The forty-second word|第四十二个词
f|There are forty-one words for 'wet'. One is missing: for when the rain has stopped and the trees go on.|“湿”有四十一种说法，还缺一个：雨停了，树还在下。
ask|What do you call that?|你管它叫什么？
-|Afterrain|后雨|Afterrain. It rolls off the tongue. My tongue is long, so that takes a while.|后雨。从舌头上滚下去真顺。我舌头长，得滚一会儿。
-|Tree-talk|树话|Then I have been listening in all my life.|那我这辈子都在偷听。
-|Nearly|差一点|… That is beautiful. I have to sit down in something.|……真好听。我得找个水坑坐一会儿。
f|Whoever has named a wetness belongs to the family. Here is the family coat.|给湿取过名字的，就是自家人。来，家里的外套。
give|look:frog

# fern 80 The choir|合唱
f|Tonight the pond is singing, and one voice is missing. Do not look at me like that. You have a mouth.|今晚池塘要合唱，还缺一个声部。别那么看我，你有嘴。
go|glade|1290
n|It was dark. One after the other they began: high ones, low ones, and one that was always late.|天黑了。一个接一个唱起来：高的，低的，还有一个总是慢半拍。
ask|Now you!|到你了！
-|Ribbit|呱|Ribbit with a crab's accent! There was applause. One clap, but a wet one.|带螃蟹口音的呱！有掌声，就一下，湿的。
-|Clack|咔|Percussion! We have never had percussion!|打击乐！我们从来没有过打击乐！
-|(silence)|（不出声）|A rest. The most difficult note of all.|休止符。最难的一个音。
do|sing
n|Nobody knows how long it lasted. The moon stayed until the end.|没人知道唱了多久。月亮听到了最后。
sign|note
give|honey|3
note|Sang in the pond's choir. Third row, with percussion.|参加了池塘合唱团，第三排，兼打击乐。

# kernel 20 Sit|坐
n|The cat sat down on his foot.|猫坐到了他的脚上。
ask|(It is purring. Quietly, as if by accident.)|（它在呼噜，很轻，好像不小心的。）
-|Keep still|不动|(It goes on sitting.)|（它继续坐着。）
-|Keep very still|一动不动|(It closes one eye. That is half a contract.)|（它闭上一只眼。合同算签了一半。）
-|Pull the foot away|把脚抽出来|(It looks at him. He puts the foot back.)|（它看了他一眼。他把脚放了回去。）
wait|80
n|Three hours later.|三小时后。
h|I cannot feel that leg any more. I have three others. It is worth it.|那条腿已经没感觉了。我还有三条。值得。
f|(It lays a sardine before him. Only slightly used.)|（它在他面前放了一条沙丁鱼，只用过一点点。）
give|sardine|1

# kernel 45 Something is missing|缺了点什么
f|(It looks at his head. It feels its own ears. It looks at his head.)|（它看看他的头，摸摸自己的耳朵，又看看他的头。）
h|What is missing?|缺了什么？
f|Mew. (That is obvious.)|咪。（这还用说。）
n|It went behind the counter. Something fell down. Then something else, that one on purpose.|它走到柜台后面。掉了一样东西。又掉了一样，这次是故意的。
f|(It comes back with two ears on a band.)|（它叼着一对耳朵回来了。）
ask|(It waits.)|（它在等。）
-|Put them on|戴上|(It blinks slowly. Hired.)|（它慢慢眨了眨眼。录用了。）
-|'Can they hear?'|“这能听见吗？”|(It lays a paw on his mouth.)|（它把一只爪子按在他嘴上。）
give|look:kittenhat

# kernel 80 One word|一个词
n|The cat walked ahead and waited until he came.|猫走在前面，停下来等他。
go|campfire|1330
n|It lay down by the fire and left exactly as much room as a crab needs.|它在火边躺下，留出的空位刚好够一只螃蟹。
set|sit
wait|80
h|I have always wanted to ask. You can actually speak, can't you?|我一直想问。你其实会说话吧？
wait|100
f|Naturally.|当然。
do|shock
h|Then why do you never …?|那你怎么从来不……
f|You all do it so well.|你们说得挺好的。
wait|60
n|It has never said another word. Sometimes it blinks.|之后它再也没说过一个词，只是偶尔眨眨眼。
sign|heart
give|goldegg|1
note|The cat can … no. Nobody would believe me.|猫会……算了，没人会信的。

# lumi 20 Day thirty-one|第三十一天
f|Thirty-one days without a lamp! This is my calendar. The holes are from … another time.|戒灯第三十一天！这是我的日历。上面的洞是……以前咬的。
f|Would you walk past the lantern with me? I should like to hold on to something.|你能陪我走过那盏路灯吗？我想抓着点什么。
ask|Please?|好吗？
-|Hold my claw|抓着我的钳子|… Are we past it? I had my eyes shut. … We are past it!|……过去了吗？我刚才闭着眼。……过去了！
-|Look at me instead|看着我就好|You are orange. You are nearly a lamp yourself. That is no help. … It is.|你是橙色的，几乎就是一盏灯。这样没用。……有用。
-|One look is allowed|看一眼没关系|One. … Two. … All right. Thirty-one days and one minute.|一眼。……两眼。……好了。三十一天零一分钟。
give|cloth|2

# lumi 45 The edges|边角
f|I have sewn something out of what was left over from the night.|我用夜里剩下的料子缝了件东西。
h|What is left over from a night?|夜里会剩下什么？
f|The edges. Nobody looks at the edges. Everybody looks at the moon.|边角。没人看边角，大家都看月亮。
ask|Do you like it?|喜欢吗？
-|It is beautiful|真好看|Not so loud, the lamp gets jealous.|小声点，台灯会吃醋的。
-|Does it glow?|会发光吗？|A little. I could not help it.|一点点。我没忍住。
give|look:moonrobe

# lumi 80 To the moon|去月亮
f|I want to try it tonight. To the moon. The real one.|今晚我想试一试，飞去月亮。真的那个。
h|It is far.|很远的。
f|I know. That is why somebody should know when I left.|我知道。所以得有个人记着我是几点走的。
go|peak|1345
n|Lumi flew. A small light, then a smaller one, and then one could not tell it from the others.|露米飞了起来。先是小小的一点光，再小一点，后来就和别的光分不清了。
fly|spark
wait|110
n|He waited. He put his lamp where it can be seen from far away.|他等着，把灯放在了很远也看得见的地方。
do|lookup
wait|60
f|… I am back.|……我回来了。
h|Did you get there?|到了吗？
f|No. It never gets any nearer. But when I turned round there was a light, and that one did.|没有，它一直不变近。可我一回头，看见有盏灯，那盏越飞越近。
sign|heart
give|topaz|2
note|Lumi flew to the moon and came back. I was the lamp.|露米飞去月亮又回来了。我是那盏灯。

# null 20 Something|东西
f|What is it like, to be something?|“是个东西”，是什么感觉？
ask|…|……
-|A little heavy|有点重|I thought so. You all leave footprints.|我猜也是。你们走路都有脚印。
-|One gets hungry|会饿|I am only ever empty. I believe that is different.|我只是空。我想那不一样。
-|Somebody says your name|会有人叫你的名字|… Would you say mine?|……能叫一下我的吗？
h|Null.|空空。
f|Oh.|哦。
f|Once more, please.|再叫一次，好吗。
h|Null.|空空。
sign|heart
f|I found this in a place that does not exist any more. You have it.|这个是我在一个已经不存在的地方捡到的，给你。
give|record|1

# null 45 A body|身体
f|Yesterday I tried on a body. It was too wide at the edges. It flickered.|昨天我试穿了一个身体。边上太大了，一直在闪。
h|Did it hurt?|疼吗？
f|I do not know. I should have liked to ask somebody.|不知道。当时想找个人问问。
ask|…|……
-|You can ask me|可以问我|Even at night? Even if it is about nothing?|半夜也行？没什么事也行？
-|You look good without|你不穿也挺好|You can see me. That is what looks good about it.|你看得见我，这才是好看的地方。
f|I have made it smaller. It fits you. It still flickers when you are glad.|我把它改小了，合你的身。你高兴的时候它还是会闪。
give|look:glitch

# null 80 The photograph|照片
f|I have never been in a picture. When everybody has stepped out of it, the rest is me.|我从来没上过照片。大家都走开以后，剩下的那个就是我。
h|Come. Stand here.|来，站这儿。
go|glade|1262
n|He put the camera on a stump, set the timer, ran, and fell over.|他把相机放在树桩上，按下定时，跑过去，摔了一跤。
do|splat
sign|flash
wait|50
n|The picture shows a tree, a crab with one leg in the air, and beside him, quite clearly, a place that somebody is taking up.|照片上有一棵树，一只翘着一条腿的螃蟹，还有他旁边，很清楚地，有一块被谁占着的地方。
f|That is me.|那是我。
h|Yes.|嗯。
f|I am quite wide!|我还挺宽的！
sign|heart
give|amethyst|2
note|Null is in a photograph now. On the left. Next to me.|空空上照片了。左边，我旁边。

# oracle 20 One question|一个问题
f|You may ask one question. Everybody gets one.|你可以问一个问题，每个人一个。
ask|Choose well.|想好了再问。
-|Am I real?|我是真的吗？|You are the only one who asks. The others are busy being it.|只有你会问这个。别人都忙着“是”。
-|What is outside?|外面是什么？|A table, I think. And a hand that comes back every day.|我想是一张桌子，还有一只每天都会回来的手。
-|What is for dinner?|今晚吃什么？|At last, a question with an answer. Soup.|终于有个有答案的问题。喝汤。
give|prism|1

# oracle 45 In between|空隙
f|Between two beats of the clock there is a gap. I live there.|时钟两次跳动之间有个空隙，我住在那里。
h|Is it big?|大吗？
f|Twelve nanoseconds. With a view.|十二纳秒，带风景。
ask|You may come in. Wipe your feet. All of them.|可以进来坐。擦擦脚，每只都擦。
-|It is cosy|挺舒服的|Is it not? I once invited the winter. It did not fit.|是吧？我请过冬天来做客，它进不来。
-|I am already out again|我已经出来了|Yes. That is how visits go here. It was nice.|是的，在这儿做客就是这样。很愉快。
give|quartz|3

# oracle 80 The window|窗口
f|Today I looked at the end.|今天我看了一眼结局。
h|And?|怎么样？
f|There is somebody who has not closed the window, although it is late.|有个人明明很晚了，还没把窗口关掉。
f|Say hello from me.|替我问个好。
do|wave
n|He waved. Not at the oracle.|他挥了挥手。不是朝着先知。
sign|heart
note|Somebody is out there. I waved. I think they saw it.|外面有人。我挥手了，我觉得对方看见了。
give|coffee|3
`
