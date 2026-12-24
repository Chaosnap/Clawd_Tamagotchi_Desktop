package game

import "strings"

// What the neighbours bring to the repair shop, and what the parts do.

var wireChapters = [6]Tx{
	T("Loose wires", "松掉的线"),
	T("Over and under", "各走各的"),
	T("One way", "单行道"),
	T("Two colours", "两种颜色"),
	T("Second thoughts", "会想的零件"),
	T("The beat", "打拍子"),
}

type wireOrder struct {
	Who, Thing string // Thing: the name of its picture
	Say        Tx
}

var wireOrders = func() (l []wireOrder) {
	for _, r := range strings.Split(strings.TrimSpace(wireOrderText), "\n") {
		f := strings.Split(r, "|")
		l = append(l, wireOrder{f[0], f[1], T(f[2], f[3])})
	}
	return
}()

const wireOrderText = `
moss|u_lamp_desk|It only shines when I am not looking. I turn round as fast as I can.|它只在我不看的时候亮。我已经用最快的速度回头了。
pip|u_radio|It only knows the weather of last Tuesday! It was nice, but still!|它只会报上周二的天气！那天是挺好的，可是！
pagu|u_till|It wants eleven thousand for a cup of tea. Business has been quiet.|它说一杯茶一万一。最近生意很清静。
fern|u_lights|Half of the lights are on strike. The other half is wavering.|一半的灯罢工了，另一半正在动摇。
otto|u_kettle|It whistles before the water is in. A question of character.|水还没倒，它就先叫了。性子急。
lumi|u_lamp_moon|It is a moon. It could be a little more so.|这是个月亮。它还可以再月亮一点。
bolt|u_toaster|IT NO LONGER ANSWERS. WE USED TO TALK ABOUT BREAD.|它不回话了。我们以前常聊面包。
hoot|u_cuckoo|The bird says it is a quarter past. It never says past what.|里面的鸟总说过了一刻。至于过了几点，它不说。
kernel|u_fridge|Meow. (When the door is shut, it is dark inside. It has checked.)|喵。（冰箱门一关，里面就黑了。它亲自确认过。）
null|u_tv|There was nobody on it, so I felt at home. Now even that is gone.|里面没有人，我看着很亲切。现在连“没有人”也没有了。
bolt|u_washer|IT TURNS BOTH WAYS AT ONCE. SOCKS LEFT: 0.|它同时往两边转。剩余袜子：0 只。
hoot|u_clock|It runs backwards. The library has asked me to come in yesterday.|它倒着走。图书馆通知我昨天去上班。
pagu|u_coffee|Press for coffee and the lights go out. Press for light and there is coffee.|按咖啡，灯就灭。按灯，它就出咖啡。
pip|y_mailbox|The flag goes up when there is NO post! I have flown here eleven times!|没信的时候旗子才竖起来！我白飞了十一趟！
fern|u_jukebox|It plays two songs at the same time. One of them is mine.|它一次放两首歌，其中一首是我的。
lumi|u_rabbitlamp|The left ear and the right ear are not on speaking terms.|左耳朵和右耳朵互相不说话了。
moss|u_kotatsu|It is warm outside and cold inside. Like February.|它外面热，里面凉。像二月。
null|u_neon|It says OPEN, but only to itself.|它写着“营业中”，可是只亮给自己看。
otto|u_gramophone|The record goes round, the needle goes round, and in the end nobody has got anywhere.|唱片转，唱针也转，转到最后谁也没走远。
kernel|u_robot|Mrrp. (Somebody has slept on it. There is hair in everything.)|喵呜。（有谁在上面睡过。哪儿都是毛。）
moss|y_sprinkler|The water runs back into the tap. It is a shy sprinkler.|水又流回水龙头里去了。这洒水器怕生。
pagu|y_vending|It gives the coins back and keeps the tea. That is the wrong way round.|它退钱，把茶留下。反了，反了。
kernel|u_ricecooker|Meow! (A cat is asleep on the board. It had better stay that way.)|喵！（板子上睡着一只猫。最好让它继续睡。）
otto|u_stove|The left knob lights the right ring, and the right knob lights the cat. Careful.|左边的钮点右边的火，右边的钮点猫。小心点。
fern|u_tank|The bubbles sink. The fish are being very polite about it.|气泡往下沉。鱼都很客气，没说什么。
bolt|u_scope|IT SHOWS WHAT IT WANTS TO SEE. I KNOW THE FEELING.|它只显示它想看见的。这种心情我懂。
hoot|y_telescope|I look in at one end, and somebody looks out at me. I had hoped for a star.|我从这头看进去，那头有人看着我。我本来想看的是星星。
pip|u_arcade|It plays ME! I press nothing, and I am losing!|是它在玩我！我什么都没按，就一直在输！
lumi|u_lamp_lava|It flows upwards. I do not mind. I only wanted you to know.|它往上流。我不介意，只是想让你知道。
null|y_seedmaker|I put nothing in, and nothing came out. Then it stopped doing that, too.|我什么都没放，它就什么都没出。后来它连这个也不做了。
lumi|u_snowglobe|It should snow in blue and shine in yellow. It does it the other way round, and sulks.|该下蓝色的雪，亮黄色的灯。它弄反了，还不高兴。
fern|y_lantern_paper|One side for the pond, one side for the moon. They have run into each other.|一面照池塘，一面照月亮。现在混成一团了。
pagu|y_lamp|Yellow means open, blue means tea. What it shows now, nobody can drink.|黄灯是开门，蓝灯是有茶。它现在亮的这个，没人喝得了。
pip|u_trainset|The yellow train has the right of way! The blue one, too! There was a BANG!|黄火车先走！蓝火车也先走！然后“砰”！
bolt|u_desk_pc|BLUE SCREEN. I SHOULD LIKE A DIFFERENT COLOUR.|蓝屏了。我想换个颜色。
moss|u_terrarium|Yellow by day, blue by night. Now it is always evening in there. The moss is happy. I do not mean me.|白天黄，晚上蓝。现在里面永远是傍晚。苔藓挺高兴的，我不是说我自己。
otto|u_gauge|It says warm and cold at once. Like the sea, if you ask two people.|它同时说热和冷。跟大海一样，问两个人就有两种说法。
hoot|u_globe|The seas light up on land, and the land at sea. I have read maps wrong for a week.|海亮在陆地上，陆地亮在海里。这一周的地图我都看反了。
null|u_mirror|I have never been in it. But the frame used to glow.|镜子里从来没有我。可是镜框以前会亮。
kernel|y_xmastree|Mrrp. (It was not the cat. The cat was on top of it, but it was not the cat.)|喵呜。（不是猫弄的。猫是在树顶上，但不是它弄的。）
pagu|u_safe|It opens for two keys, for one, and for a friendly word. Two would do.|两把钥匙能开，一把也能开，说句好话也开。两把一起才该开。
moss|u_lamp|It goes on when I say good night and off when I say good morning.|我说晚安它就亮，说早安它就灭。
otto|u_steamer|It steams only when nothing is in it. A machine for clouds.|里面没东西的时候它才冒气。算是台造云的机器。
hoot|u_claw|It grips when it should let go, and lets go when it should grip. I have days like that.|该松的时候它抓，该抓的时候它松。我有时候也这样。
fern|y_speaker|It is loud if I sing, and it is loud if I do not. I should like to have a say in it.|我唱它响，我不唱它也响。这事我希望我能说了算。
pip|u_calendar|It is Monday if it rains! Or if it is Monday! But never both! I am CONFUSED!|下雨算星期一！星期一也算星期一！又下雨又星期一就不算！我糊涂了！
lumi|u_candles|They go out when one blows, and also when one only thinks of it.|吹一口气会灭，心里想一想也会灭。
kernel|y_scale|Meow. (It weighs everybody except the cat. The cat has nothing against that.)|喵。（谁站上去它都称，唯独不称猫。猫对此没有意见。）
null|u_rack|It answers when nobody asks. I would have thought that was my job.|没人问的时候它才回答。我还以为那是我的工作。
bolt|u_printer3d|IT PRINTS IF THERE IS PAPER, AND IF THERE IS NONE. IT IS A 3D PRINTER.|有纸它打，没纸它也打。它是三维打印机。
fern|u_drums|They all come in too late. Even the one that comes in too early.|它们全都进晚了。连抢拍的那只也晚了。
moss|u_piano|I press a key on Monday and hear it on Wednesday. I like it. The others complain.|星期一按下去，星期三才响。我觉得挺好，别人有意见。
bolt|u_arcade_pink|IT DANCES. I ASKED IT TO WAIT FOR ME.|它在跳舞。我请它等等我。
pip|u_xmas|Blink, blink! That is what it should say! It says bliiiiink!|它该一闪、一闪的！它现在一——闪——！
otto|y_minecart|Its light blinks like somebody who is late. Slowly, please. Nobody waits for us.|它的灯闪得像赶时间的人。慢一点，没人在等我们。
lumi|u_crabdoll|It should wave left, right, left. It waves with both. That means something else.|它该左右轮流挥。现在两只一起挥，意思就变了。
hoot|u_chess|The clock runs for both sides at once. We have both lost.|棋钟两边一起走。我们俩都输了。
pagu|u_fireplace|The flames should flicker. They applaud.|火苗该跳动的，它们却在鼓掌。
kernel|u_duck|Mrrp. (It quacks in four-four time. It used to be a waltz.)|喵呜。（它现在四拍一嘎。以前是圆舞曲。）
oracle|j_heart|It beats. It has always been beating. It only wants somebody who listens.|它在跳。它一直都在跳，只是需要有人听见。
`

// wireThanks: what they say when it works again.
var wireThanks = map[string][2]Tx{
	"moss":   {T("It shines. This time I was looking.", "亮了。这次我正好在看。"), T("Thank you. I shall be home with it by Thursday.", "谢谢。星期四之前我应该能把它搬到家。")},
	"pagu":   {T("A fair repair at a fair price. I shall round up.", "修得好，价钱也公道。我给你凑个整。"), T("It works. I had already written it off.", "能用了。我都已经记进亏损里了。")},
	"pip":    {T("It WORKS! I shall tell EVERYBODY!", "修好了！我这就去告诉所有人！"), T("Faster than the post! And the post is ME!", "比送信还快！送信的可是我！")},
	"otto":   {T("Well done. Now it can float again.", "修得好。它又能安心漂着了。"), T("You see? Nothing is broken for ever. Not even wet things.", "看吧，没有什么是修不好的，泡过水的也一样。")},
	"hoot":   {T("Exemplary. I shall put it under M, for miracles.", "堪称范本。我会把它归到“奇迹”那一架。"), T("Thank you. You may keep the screws that were left over.", "多谢。多出来的那几颗螺丝归你了。")},
	"bolt":   {T("FUNCTION RESTORED. I AM NOT CRYING. THAT IS OIL.", "功能已恢复。我没有哭，那是机油。"), T("THANK YOU. I HAVE SAVED THIS MOMENT TWICE.", "谢谢。这一刻我存了两份。")},
	"fern":   {T("Listen … it hums in tune again.", "你听……它哼得不跑调了。"), T("Good as new. Better: it has been somewhere.", "跟新的一样。比新的好，它见过世面了。")},
	"kernel": {T("Meow. (There is no higher praise.)", "喵。（这是最高的评价。）"), T("Purr. (It lies down on it. It is warm.)", "呼噜噜。（它趴上去了。是暖的。）")},
	"lumi":   {T("Oh. How beautiful. I must sit down for a moment. On it.", "哦……真好看。我得坐一会儿。就坐它上面。"), T("It shines, and nobody gets burnt. That is rare.", "亮着，又不烫人。这很难得。")},
	"null":   {T("It works. I was here, too, when it happened.", "能用了。它修好的时候，我也在场。"), T("Thank you. Nobody ever repairs anything for nobody.", "谢谢。很少有人替“没有人”修东西。")},
	"oracle": {T("You can hear it now, can't you?", "现在你听见了吧？"), T("You can hear it now, can't you?", "现在你听见了吧？")},
}

// The parts, in the order in which they are explained.
const (
	wpBattery = iota
	wpTwin
	wpCat
	wpBlue
	wpBoth
	wpClock
	wpSwitch // switch, diode, delay, not, and, or, xor
	wpDiode
	wpDelay
	wpNot
	wpAnd
	wpOr
	wpXor
	wpCount
)

var wireParts = [wpCount]struct {
	Name, Note Tx
	Pic        string
	Sign       Tx // what is written on it
}{
	wpBattery: {Name: T("Battery and lamps", "电池和灯"), Note: T("Turn the pieces until the current gets to every lamp. What is screwed down stays as it is.", "转动这些零件，把电送到每一盏灯。上了螺丝的转不动。"), Pic: "w_battery"},
	wpTwin:    {Name: T("Two in one", "一块两根线"), Note: T("Two wires that have nothing to do with each other.", "两根线各走各的，互不相干。"), Pic: "twin"},
	wpCat:     {Name: T("Sleeping cat", "睡着的猫"), Note: T("No current for the cat, please. It has asked for that. In writing.", "别让电碰到它。它专门写了字条。"), Pic: "w_cat"},
	wpBlue:    {Name: T("Blue current", "蓝电"), Note: T("Yellow lamps want yellow, blue lamps want blue. Mixed, it helps nobody.", "黄灯只要黄电，蓝灯只要蓝电。混在一起，谁都不认。"), Pic: "blue"},
	wpBoth:    {Name: T("Lamp for two", "双色灯"), Note: T("It wants both colours, one from each side.", "两种颜色都要，一边来一种。"), Pic: "both"},
	wpClock:   {Name: T("Metronome", "节拍器"), Note: T("Its current comes and goes. The dots under a lamp tell on which of four beats it wants to shine.", "它的电一下有、一下没有。灯下面的小点，写着它四拍里要亮哪几拍。"), Pic: "w_clock"},
	wpSwitch:  {Name: T("Switch", "开关"), Note: T("On, off. Not every switch wants to be on.", "拨一下通，再拨一下断。不是每个开关都该开着。"), Pic: "w_switch"},
	wpDiode:   {Name: T("Diode", "二极管"), Note: T("The current gets through in the direction of the arrow, and in no other.", "电只能顺着箭头走。"), Pic: "w_diode"},
	wpDelay:   {Name: T("Snail", "蜗牛"), Note: T("What goes through it comes out one beat later. It is doing its best.", "电从它这儿过，要晚一拍。它已经尽力了。"), Pic: "w_snail"},
	wpNot:     {Name: T("NOT", "唱反调"), Note: T("No current in, current out. Current in, nothing out.", "没电进来，它就放电。有电进来，它就不放。"), Pic: "w_gate", Sign: T("NOT", "反")},
	wpAnd:     {Name: T("BOTH", "都要"), Note: T("Lets something out only if there is current on both sides.", "两边都有电，它才放行。"), Pic: "w_gate", Sign: T("BOTH", "都")},
	wpOr:      {Name: T("ANY", "都行"), Note: T("One side is enough for it.", "有一边来电就行。"), Pic: "w_gate", Sign: T("ANY", "或")},
	wpXor:     {Name: T("ONE", "只要一个"), Note: T("Exactly one side, please. Two are too many.", "只要一边来电。两边都来，它就不干了。"), Pic: "w_gate", Sign: T("ONE", "单")},
}
