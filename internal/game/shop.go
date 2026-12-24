package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// good is something on a shelf.
type good struct {
	ID    string
	Price int
	Left  int     // how many there are today; 0: as many as one likes, -1: sold out
	Cost  []Stack // what has to be brought along
	Token bool    // paid with tokens of the arcade
	Q     int     // quality
	Tab   int
	Old   int // the price without the discount for friends
}

// trader is somebody who buys and sells. All lines are in the voice of the keeper.
type trader struct {
	Who   string // the neighbour; "": a stall with a jar for the money
	Name  Tx
	Cloth [2]uint8 // stripes of the awning
	Wall  string
	Tabs  []Tx
	Buys  func(i *Item) int // percent of its worth; nil: buys nothing
	Hi    []Tx
	Sold  []Tx // he bought something from them
	Paid  []Tx // they bought something from him
	Poor  Tx
	Stock func(w *World, r *Rand, add func(q good))
}

// kinds gives a price in percent for some kinds and groups, "*" for everything else.
func kinds(l map[string]int) func(i *Item) int {
	return func(i *Item) int {
		if i.Price < 2 || i.ID == "beacon" || i.ID == "fragment" || i.ID == "ticket" || i.ID == "photo" || i.ID == "letter" {
			return 0
		}
		best := l["*"]
		if v, ok := l[i.Kind]; ok {
			best = v
		}
		for _, t := range i.Tags {
			best = max(best, l[t])
		}
		return best
	}
}

var traders map[string]*trader

func setShops() {
	traders = map[string]*trader{
		"shop": {Who: "pagu", Name: T("Pagu's shop", "帕古的店"), Cloth: [2]uint8{px.Green[3], px.Wood[8]}, Wall: "wood", Tabs: []Tx{T("Today", "今日"), T("Always here", "常备")}, Buys: kinds(map[string]int{"*": 90}),
			Hi: []Tx{T("Welcome, cousin! Knock on anything you like. Some of it knocks back.", "欢迎，表亲！看中什么就敲一敲，有些会敲回来。"), T("Fresh goods came in with the tide. A few are still upset about it.", "新货是跟着潮水来的，有几件还不太高兴。"),
				T("Everything has a price. The teapot comes with a view.", "样样都有价。这把茶壶还带风景。"), T("It is larger inside than outside. That is true of the shop and of me.", "里面比外面大。说的是店，也是我。")},
			Sold:  []Tx{T("A good choice. It has been looking at you, too.", "好眼光，它也看你很久了。"), T("Wrapped. In my mind.", "包好了，在我心里包的。"), T("Take it quickly, before I grow fond of it.", "快拿走，再放我就舍不得了。")},
			Paid:  []Tx{T("It glitters. That is all I wanted to know.", "会发光，这就够了。"), T("Deal. My shell got heavier again.", "成交。我的壳又重了一点。"), T("I will find it a place. Between two other places.", "我给它找个位置，在两个位置中间。")},
			Poor:  T("Almost. The shelf is patient, and so am I.", "还差一点。架子有耐心，我也有。"),
			Stock: stockPagu},
		"post": {Who: "pip", Name: T("Post office", "邮局"), Cloth: [2]uint8{px.Red[4], px.Wood[8]}, Wall: "white", Tabs: []Tx{T("Presents and paper", "礼物和纸")},
			Hi:    []Tx{T("Look, look! One stamp and a present can fly.", "快看快看！贴张邮票，礼物就会飞。"), T("Just back! No, just leaving. Take your time.", "我刚回来！不对，正要走。你慢慢挑。"), T("I flattened all the wrapping paper myself. On foot.", "这里的包装纸都是我亲脚踩平的。")},
			Sold:  []Tx{T("Tied with a double knot! With a beak!", "打好结了！双层的！用嘴打的！"), T("Shall I write the name on it? I know three kinds of writing: fast, faster, none.", "要写名字吗？我会三种字：快的，更快的，没写的。")},
			Poor:  T("Not enough! Never mind, I pass by again. Eight times.", "钱不够！没关系，我等下还路过，路过八次。"),
			Stock: stockPip},
		"tailor": {Who: "lumi", Name: T("Tailor", "裁缝铺"), Cloth: [2]uint8{px.Purple[4], px.Pink[5]}, Wall: "pink", Tabs: []Tx{T("Clothes", "衣服"), T("Colours", "颜色"), T("Cloth", "料子")}, Buys: kinds(map[string]int{"cloth": 125, "feather": 125}),
			Hi:    []Tx{T("Do not worry, I have given it up. All of these are whole.", "放心，我已经戒了。这些衣服都是完整的。"), T("Try them on slowly. The mirror has no say. The lamp has.", "慢慢试。镜子说的不算，灯说的才算。"), T("Sewn last night, with thread the colour of the moon. White, that is.", "昨晚缝的，线是月光色。其实就是白色。")},
			Sold:  []Tx{T("Turn round once … yes. It got a little brighter in here.", "转一圈……嗯，屋里亮了一点。"), T("It looks better on you than under the lamp. And I like the lamp very much.", "它在你身上比在灯下好看。我可是很喜欢灯的。")},
			Paid:  []Tx{T("Wool! Warm. I will be careful and not eat any of it.", "羊毛！暖的。我会小心，一口都不吃。"), T("Soft. That will be a sleeve one day.", "真软。以后它会是一只袖子。")},
			Poor:  T("Let us leave it on the hanger. I will keep the light on for it.", "先挂着吧，我把灯给它留着。"),
			Stock: stockLumi},
		"workshop": {Who: "bolt", Name: T("Bolt's workshop", "螺丝的工坊"), Cloth: [2]uint8{px.Grey[3], px.Gold[4]}, Wall: "steel", Tabs: []Tx{T("Tools", "工具"), T("Rooms", "房间"), T("Parts", "零件")}, Buys: kinds(map[string]int{"gem": 120, "metal": 120, "stone": 110, "wood": 110, "power": 120, "chip": 120, "light": 110}),
			Hi:    []Tx{T("UNIT: BOLT. TASK: SHOP. STATUS: GLAD.", "单元：螺丝。任务：营业。状态：乐意。"), T("FLOOR CLEANED. CUSTOMER CLEANED. PLEASE ENTER.", "已清扫地面，已清扫顾客，请进。"), T("UPGRADES AVAILABLE: TOOLS, ROOMS, MOOD.", "可升级项目：工具、房间、心情。")},
			Sold:  []Tx{T("TRANSACTION COMPLETE. JOY PLUS 4 PERCENT.", "交易完成。愉悦度上升 4%。"), T("TIGHTENED. AND ONCE MORE, FOR MYSELF.", "已拧紧。又拧了一次，为了我自己。")},
			Paid:  []Tx{T("METAL: RECEIVED. FRIEND: ALSO RECEIVED.", "金属：已接收。朋友：也已接收。")},
			Poor:  T("BALANCE TOO LOW. THIS UNIT CAN WAIT FOR 2^31 SECONDS.", "余额不足。本机可以等待 2^31 秒。"),
			Stock: stockBolt},
		"teahouse": {Who: "kernel", Name: T("Teahouse", "茶馆"), Cloth: [2]uint8{px.Sea[3], px.Wood[8]}, Wall: "paper", Tabs: []Tx{T("Menu", "菜单"), T("Recipes", "菜谱")}, Buys: kinds(map[string]int{"dish": 130, "drink": 130, "tealeaf": 120, "coffeebean": 120, "milk": 110}),
			Hi:    []Tx{T("(The cat sits on the menu. You will have to ask for it.)", "（猫坐在菜单上，得跟它借。）"), T("(It looks at the kettle, then at you. The water boils.)", "（它看了一眼水壶，又看了一眼你。水开了。）"), T("Mrrp. (That means: the soup is good today.)", "喵。（意思是：今天的汤不错。）")},
			Sold:  []Tx{T("(It pushes the plate one inch towards you. A great honour.)", "（它把盘子往你这边推了一寸，很大的面子。）"), T("Purr.", "呼噜。")},
			Paid:  []Tx{T("(It sniffs at the plate and keeps it. No bad review.)", "（它闻了闻，收下了，没给差评。）")},
			Poor:  T("(It pulls the plate back.)", "（它把盘子拉了回去。）"),
			Stock: stockKernel},
		"library": {Who: "hoot", Name: T("Library", "图书馆"), Cloth: [2]uint8{px.Indigo[2], px.Gold[4]}, Wall: "stars", Tabs: []Tx{T("Knowledge", "知识"), T("Reading room", "阅览室")}, Buys: kinds(map[string]int{"old": 130, "paper": 130, "music": 120}),
			Hi:    []Tx{T("Who? … Ah, a reader. Softly, please, the books are asleep.", "谁？……哦，是读者。轻一点，书在睡觉。"), T("I have read all of these. I will not tell you the ends. An owl has principles.", "这些我都读过。结局我不说，猫头鹰有原则。")},
			Sold:  []Tx{T("Bring it back one day. Or forget, and I shall stand at your window.", "看完记得还。忘了也行，我会站在你窗外。"), T("A fine one. The coffee stain on page 42 is mine.", "好书。第四十二页的咖啡渍是我的。")},
			Paid:  []Tx{T("Something with years in it … which of us is older, I wonder.", "有年头的东西……不知道它和我谁更老。")},
			Poor:  T("Knowledge is free. Paper is not.", "知识是免费的，纸不是。"),
			Stock: stockHoot},
		"moss": {Who: "moss", Name: T("Moss's seeds", "小苔的种子"), Cloth: [2]uint8{px.Green[4], px.Green[6]}, Wall: "bamboo", Tabs: []Tx{T("Seeds", "种子"), T("For the garden", "园艺")}, Buys: kinds(map[string]int{"crop": 110, "wild": 100}),
			Hi:    []Tx{T("The seeds are in the drawer. I have been opening it since this morning.", "种子都在抽屉里。那个抽屉，我从早上开始拉到现在。"), T("What to sow this season? Ask the soil. It says: water first.", "这个季节种什么？问土。土说，先浇水。")},
			Sold:  []Tx{T("Plant them slowly. I have never hurried, and look how far I am.", "慢慢种，不急。我就没急过，你看我走了多远。"), T("They will wait for you. Seeds are good at that.", "它们会等你的，种子最会等。")},
			Paid:  []Tx{T("So fresh. I have decided to finish it this year.", "真新鲜。我决定今年就把它吃完。")},
			Poor:  T("Never mind. A seed waits for people.", "没事，种子会等人的。"),
			Stock: stockMoss},
		"herbs": {Who: "fern", Name: T("Herb hut", "草药屋"), Cloth: [2]uint8{px.Leaf[4], px.Gold[5]}, Wall: "wood", Tabs: []Tx{T("Potions", "药水"), T("Herbs", "草药")}, Buys: kinds(map[string]int{"wild": 120, "honey": 120, "glow": 130, "bug": 100}),
			Hi:    []Tx{T("Ribbit. Before you drink, look at the label. Afterwards, look at yourself.", "呱。喝之前看标签，喝之后看自己。"), T("I tried all of today's potions. That is why I was a teapot yesterday.", "今天的药水我都试过了，所以我昨天是一把茶壶。")},
			Sold:  []Tx{T("Shake three times. Not the bottle, you.", "摇三下。不是摇瓶子，是你自己摇。"), T("If it itches, it works.", "痒就是起作用了。")},
			Paid:  []Tx{T("What a smell! In the pot with it.", "真香！下锅。")},
			Poor:  T("No potions on credit. The last one turned into a cloud and left.", "药水不赊账。上次赊账的那位变成云飘走了。"),
			Stock: stockFern},
		"otto": {Who: "otto", Name: T("Fish hut", "鱼棚"), Cloth: [2]uint8{px.Blue[4], px.Wood[8]}, Wall: "wood", Tabs: []Tx{T("From the river", "河里来的")}, Buys: kinds(map[string]int{"fish": 120, "sea": 115, "fishy": 120, "seafood": 120}),
			Hi:    []Tx{T("Quiet … the ones in the tank are listening. I am Otto.", "嘘……鱼缸里的都在听。随便看。"), T("Freshly dug bait. It is still a little angry.", "鱼饵刚挖的，还有点生气。")},
			Sold:  []Tx{T("Remember: lift the rod when the float goes under. Not before.", "记住，浮标沉下去再提竿，别抢。"), T("Greet the river from me. We talk every day, but still.", "替我跟河问个好。我天天跟它聊，不过还是问一声。")},
			Paid:  []Tx{T("A good fish. You left the small ones in the river, did you?", "好鱼。小的都留在河里了吧？")},
			Poor:  T("Nearly. Sit on the pier for a while, the fish will pay for you.", "差一点。去栈桥坐会儿，鱼会替你付的。"),
			Stock: stockOtto},
		"arcade": {Who: "null", Name: T("Prizes", "奖品台"), Cloth: [2]uint8{px.Purple[2], px.Sea[4]}, Wall: "circuit", Tabs: []Tx{T("Prizes", "奖品"), T("Tokens", "代币")}, Buys: kinds(map[string]int{"old": 120, "music": 130, "decor": 110, "sweet": 0}),
			Hi:    []Tx{T("… You can see the prizes? Good. Sometimes I cannot.", "……你看得见奖品？那就好，我有时候看不见。"), T("Tokens for things. I was exchanged once, too.", "代币换东西。我以前也被换掉过。")},
			Sold:  []Tx{T("Here. It points at you now.", "给你。它现在指向你了。"), T("Gone from the shelf. I know the feeling.", "架子空了一格，这种感觉我懂。")},
			Paid:  []Tx{T("An old thing. We will have a lot to talk about.", "旧东西。我和它有很多话可以聊。")},
			Poor:  T("Not enough tokens … zero and not enough, I know both of them well.", "代币不够……零和不够，我都很熟。"),
			Stock: stockNull},
		"market": {Name: T("Market stall", "集市摊位"), Cloth: [2]uint8{px.Orange[3], px.Wood[8]}, Wall: "straw", Tabs: []Tx{T("Today's stall", "今日摊位")}, Buys: kinds(map[string]int{"*": 85, "crop": 105, "wild": 105, "farm": 110}),
			Hi:    []Tx{T("(The stallkeeper is having breakfast. On the jar: money goes here, thank you.)", "（摊主吃早饭去了。罐子上写着：钱放这里，谢谢。）"), T("(Somebody has drawn a face on the jar. It looks honest.)", "（有人在罐子上画了张脸，看起来很老实。）")},
			Sold:  []Tx{T("(The jar rattles. It seems to be pleased.)", "（罐子叮当一声，好像很高兴。）")},
			Paid:  []Tx{T("(The money lies ready in the jar. Counted twice.)", "（钱已经在罐子里放好了，数过两遍。）")},
			Poor:  T("(The jar says nothing. But one understands.)", "（罐子不说话，但是你懂。）"),
			Stock: stockMarket},
		"farm": {Who: "moss", Name: T("Plans for the farm", "牧场规划"), Cloth: [2]uint8{px.Earth[3], px.Green[5]}, Wall: "wood", Tabs: []Tx{T("Land and houses", "田和房子"), T("Animals", "动物"), T("Things", "用具")},
			Hi:    []Tx{T("A larger field? I can help with the fence. It will be done next year.", "想把田弄大一点？围栏我帮你搬，明年能搬完。"), T("Animals want a place to live. They do not say so, so I do.", "动物要有地方住。它们不说，我替它们说。")},
			Sold:  []Tx{T("Good. The soil is glad. You can tell by the smell.", "好。土很高兴，闻味道就知道。")},
			Poor:  T("Not today. The land will not run away. I would know.", "今天先不了。地不会跑的，这个我清楚。"),
			Stock: stockFarm},
		"mole": {Name: T("The mole's branch", "鼹鼠分店"), Cloth: [2]uint8{px.Gold[3], px.Ink[2]}, Wall: "wood", Tabs: []Tx{T("For down there", "下矿用的"), T("Better things", "升级")}, Buys: kinds(map[string]int{"gem": 100, "stone": 100, "old": 100, "metal": 100, "fuel": 110}),
			Hi:    []Tx{T("Ladders! Rope! Things that go bang! And sandwiches, my wife makes them.", "梯子！绳子！会响的东西！还有三明治，我太太做的。"), T("I have forty branches down here. Business is … deep.", "我在下面有四十家分店。生意嘛……很深。"), T("Is it day up there? No, do not tell me.", "上面是白天吗？算了，别告诉我。")},
			Sold:  []Tx{T("Good choice. Come up again with it, will you.", "好眼光。记得带着它一起上来。"), T("Sold. No exchange below level ten.", "卖了。十层以下概不退换。")},
			Paid:  []Tx{T("Nice stone. I knew its mother.", "好石头，我认识它妈妈。"), T("I bite into it, then I know. … Yes.", "我咬一口就知道。……嗯，真的。")},
			Poor:  T("Less than that? Down here everything is dearer. The air, too.", "这点不够。下面什么都贵，空气也贵。"),
			Stock: stockMole},
	}
}

// ---- what the days bring

// some picks n of a list for today. What he owns already is left out, but what he bought today keeps its place on the shelf.
func (w *World) some(r *Rand, shop string, n int, l []string) (o []string) {
	l = append([]string{}, l...)
	for i := range l {
		j := i + r.N(len(l)-i)
		l[i], l[j] = l[j], l[i]
	}
	for _, id := range l {
		if len(o) < n && (!w.owns(id) || w.Daily["buy:"+shop+":"+id] > 0) {
			o = append(o, id)
		}
	}
	return
}

// owns tells whether he has something of which one is enough.
func (w *World) owns(id string) bool {
	kind, rest := kindOf(id)
	switch kind {
	case "look":
		return w.Looks[rest]
	case "skin", "song", "cross", "room":
		return rest == "" || w.Flags[id] > 0
	case "wall", "floor":
		return w.Flags[id] > 0 || w.papered(kind, rest)
	case "flag":
		return w.Flags[rest] > 0
	case "dish":
		_, ok := w.Recipes[rest]
		return ok
	}
	return false
}

// papered tells whether a wallpaper or a floor is already somewhere in his house, or costs nothing.
func (w *World) papered(kind, id string) bool {
	for _, r := range homePlan {
		if kind == "wall" && r.Wall == id || kind == "floor" && r.Floor == id {
			return true
		}
	}
	return priceOf(kind+":"+id) == 0
}

func ids[V any](l []V, id func(v V) string) (o []string) {
	for _, v := range l {
		if s := id(v); s != "" {
			o = append(o, s)
		}
	}
	return
}

func furnitureOf(groups string) []string {
	return ids(furnitureOrder, func(f *Furniture) string {
		if f.Price == 0 || f.Season != "" || groups != "" && !strings.Contains(" "+groups+" ", " "+f.Group+" ") {
			return ""
		}
		return "u:" + f.ID
	})
}

// festiveGoods are sold in the days before a feast.
func (w *World) festiveGoods(add func(q good), tab int) {
	for _, f := range furnitureOrder {
		if f.Season != "" && f.Price > 0 && w.festive(f.Season) {
			add(good{ID: "u:" + f.ID, Left: 4, Tab: tab})
		}
	}
}

func stockPagu(w *World, r *Rand, add func(q good)) {
	w.festiveGoods(add, 0)
	for _, id := range w.some(r, "shop", 11, furnitureOf("")) {
		add(good{ID: id, Left: 1 + r.N(2)*b2i(priceOf(id) < 150)})
	}
	for _, id := range w.some(r, "shop", 2, ids(wallStyles, func(s wallpaper) string { return "wall:" + s.ID })) {
		add(good{ID: id, Left: 1})
	}
	for _, id := range w.some(r, "shop", 1, ids(floorStyles, func(s flooring) string { return "floor:" + s.ID })) {
		add(good{ID: id, Left: 1})
	}
	for _, id := range strings.Fields("flour ricebag noodles sugar salt soysauce chilisauce tofu chocolate rope cloth paint plank brick glass coal compost") {
		add(good{ID: id, Tab: 1})
	}
	if w.Tools["bubblewand"] == 0 || w.Daily["buy:shop:tool:bubblewand"] > 0 {
		add(good{ID: "tool:bubblewand", Left: 1, Tab: 1})
	}
}

func stockPip(w *World, r *Rand, add func(q good)) {
	for _, id := range []string{"gift", "candy", "redpacket", "lantern", "firework", "book"} {
		add(good{ID: id})
	}
	w.festiveGoods(add, 0)
	for _, id := range []string{"tool:camera", "tool:kite"} {
		if w.Tools[id[5:]] == 0 || w.Daily["buy:post:"+id] > 0 {
			add(good{ID: id, Left: 1})
		}
	}
	for _, id := range w.some(r, "post", 6, []string{"u:poster_night", "u:poster_crab", "u:poster_wave", "u:poster_code", "u:map", "u:calendar", "u:clock", "u:flag", "u:board", "u:bunting_blue", "u:bunting_green"}) {
		add(good{ID: id, Left: 2})
	}
	if r.P(40) {
		add(good{ID: "record", Left: 1})
	}
}

func stockLumi(w *World, r *Rand, add func(q good)) {
	var l []string
	for _, k := range Looks {
		if k.Price > 0 {
			l = append(l, "look:"+k.ID)
		}
	}
	for _, id := range w.some(r, "tailor", 12, l) {
		add(good{ID: id, Left: 1})
	}
	l = nil
	for _, k := range skins {
		if k.Price > 0 {
			l = append(l, "skin:"+k.ID)
		}
	}
	for _, id := range w.some(r, "tailor", 6, l) {
		add(good{ID: id, Left: 1, Tab: 1})
	}
	for _, id := range []string{"cloth", "wool", "rope", "feather", "paint"} {
		add(good{ID: id, Tab: 2, Left: 6 * b2i(id == "feather")})
	}
}

// toolSteps: what the levels of a tool cost.
var toolSteps = []struct {
	Price int
	Cost  []Stack
}{{45, nil}, {140, []Stack{{"bar_copper", 3, 0}}}, {380, []Stack{{"bar_iron", 3, 0}, {"bar_gold", 1, 0}}}}

var toolDeals = map[string]Tx{
	"hoe": T("Digs {o}@{} beds with one stroke.", "一锄头挖 {o}@{} 格地。"), "can": T("Waters {o}@{} beds at once.", "一次浇 {o}@{} 格地。"), "axe": T("Every tree gives more wood: {o}+@{}.", "砍树多得木头：{o}+@{}。"), "pick": T("Rocks by the wayside give more, and in the mine three strokes become two.", "路边的石头敲出来的更多，矿里三下能敲完的只要两下。"),
	"net": T("Reaches further. Insects hate it.", "够得更远，虫子很讨厌它。"), "rod": T("A stronger line: the big ones get away less often.", "线更结实，大鱼没那么容易跑。"), "wand": T("Turns him into something. It decides.", "把他变成别的东西，变什么由它定。"), "camera": T("Takes real photographs. They lie in a folder beside the saves.", "真的能拍照，照片存在存档旁边的文件夹里。"),
	"guitar": T("Six strings, two claws, many neighbours.", "六根弦，两只爪，很多邻居。"), "skateboard": T("Faster than walking, louder than thinking.", "比走路快，比思考响。"), "bubblewand": T("Blows bubbles of every size. None of them is a risk.", "吹大大小小的泡泡，都没有风险。"), "kite": T("Wants wind. On a calm day it is a hat.", "要有风。没风的日子它是一顶帽子。"),
	"lamp": T("Shines further and burns longer. For the mine.", "照得更远，烧得更久。下矿用的。"), "pack": T("Room for more stones. The back has not been asked.", "能装更多石头。背没有发表意见。"), "boots": T("He jumps higher in them and falls more softly.", "跳得更高，摔得更轻。"),
}

func stockBolt(w *World, r *Rand, add func(q good)) {
	for _, t := range []string{"can", "hoe", "axe", "pick", "net", "rod"} {
		n := w.Tools[t]
		if t == "net" || t == "rod" { // these he has from the beginning
			n = max(n, 1)
		}
		bought := w.Daily["buy:workshop:tool:"+t]
		if n -= bought; n < len(toolSteps) {
			add(good{ID: "tool:" + t, Price: toolSteps[n].Price, Cost: toolSteps[n].Cost, Left: 1})
		}
	}
	if w.Tools["skateboard"] == 0 || w.Daily["buy:workshop:tool:skateboard"] > 0 {
		add(good{ID: "tool:skateboard", Left: 1})
	}
	add(good{ID: "sprinkler", Left: 3})
	for _, p := range homePlan {
		if id := "room:" + p.ID; p.Price > 0 && (w.Flags[id] == 0 || w.Daily["buy:workshop:"+id] > 0) {
			add(good{ID: id, Left: 1, Tab: 1})
		}
	}
	for _, id := range w.some(r, "workshop", 3, furnitureOf("work light")) {
		add(good{ID: id, Left: 1, Tab: 1})
	}
	for _, id := range []string{"wire", "gear", "magnet", "led", "battery", "chip", "bar_copper", "bar_iron", "bar_gold", "plank", "brick", "glass"} {
		add(good{ID: id, Tab: 2, Left: []int{0, 3}[b2i(id == "chip" || id == "bar_gold")]})
	}
}

func stockKernel(w *World, r *Rand, add func(q good)) {
	var food, drink, learn []string
	for _, d := range Dishes {
		if d.Price <= 90 {
			if d.Kind == "drink" {
				drink = append(drink, d.ID)
			} else {
				food = append(food, d.ID)
			}
		}
		learn = append(learn, "dish:"+d.ID)
	}
	for _, id := range w.some(r, "teahouse", 6, food) {
		add(good{ID: id, Q: 3, Left: 2, Price: Items[id].Price*8/5 + 2})
	}
	for _, id := range w.some(r, "teahouse", 4, drink) {
		add(good{ID: id, Q: 3, Left: 3, Price: Items[id].Price*8/5 + 2})
	}
	for _, id := range w.some(r, "teahouse", 5, learn) {
		add(good{ID: id, Left: 1, Tab: 1})
	}
}

func stockHoot(w *World, r *Rand, add func(q good)) {
	var cross []string
	for _, c := range crossings {
		cross = append(cross, "cross:"+c[2])
	}
	for _, id := range w.some(r, "library", 3, cross) {
		add(good{ID: id, Left: 1})
	}
	for _, id := range w.some(r, "library", 4, ids(Dishes, func(d *Dish) string { return "dish:" + d.ID })) {
		add(good{ID: id, Left: 1})
	}
	add(good{ID: "book", Tab: 1})
	for _, id := range w.some(r, "library", 6, []string{"u:bookshelf", "u:bookshelf_wide", "u:bookshelf_low", "u:globe", "u:telescope", "u:lamp_desk", "u:armchair", "u:candles", "u:map", "u:scope", "u:chess"}) {
		add(good{ID: id, Left: 1, Tab: 1})
	}
}

func stockMoss(w *World, r *Rand, add func(q good)) {
	s := num(int(w.season()))
	next := num(int(w.season()+1) & 3)
	var later []string
	for _, c := range cropOrder {
		switch id := "seed:" + c.ID; {
		case c.ID == "starfruit" || c.ID == "siliconbud":
		case strings.Contains(c.Seasons, s):
			add(good{ID: id})
		case strings.Contains(c.Seasons, next):
			later = append(later, id)
		}
	}
	for _, id := range w.some(r, "moss", 3, later) {
		add(good{ID: id, Left: 5})
	}
	for _, id := range []string{"sapling", "compost", "hay", "sprinkler"} {
		add(good{ID: id, Tab: 1})
	}
	for _, id := range w.some(r, "moss", 5, furnitureOf("plant")) {
		add(good{ID: id, Left: 2, Tab: 1})
	}
}

func stockFern(w *World, r *Rand, add func(q good)) {
	add(good{ID: "potion"})
	for _, id := range w.some(r, "herbs", 7, ids(morphOrder, func(s string) string { return "potion_" + s })) {
		add(good{ID: id, Left: 2})
	}
	if w.Tools["wand"] == 0 || w.Daily["buy:herbs:tool:wand"] > 0 {
		add(good{ID: "tool:wand", Left: 1})
	}
	for _, id := range []string{"herb", "honey", "mushroom", "mushroom_brown", "mushroom_glow", "bamboo", "clover"} {
		add(good{ID: id, Tab: 1, Left: []int{4, 1}[b2i(id == "clover")]})
	}
	for _, id := range w.some(r, "herbs", 3, []string{"u:terrarium", "u:bonsai", "u:plant_hang", "u:shelf_plants", "u:jars", "u:hammock", "u:lamp_lava"}) {
		add(good{ID: id, Left: 1, Tab: 1})
	}
}

func stockOtto(w *World, r *Rand, add func(q good)) {
	add(good{ID: "bait"})
	var l []string
	for _, i := range itemOrder {
		if i.Kind == "fish" && i.Price <= 60 {
			l = append(l, i.ID)
		}
	}
	for _, id := range w.some(r, "otto", 5, l) {
		add(good{ID: id, Left: 2})
	}
	for _, id := range []string{"clam", "seaweed", "shell_fan", "coral", "bottle"} {
		add(good{ID: id, Left: 3})
	}
	for _, id := range w.some(r, "otto", 3, []string{"u:tank", "u:poster_wave", "u:duck", "u:bathtub", "u:hammock"}) {
		add(good{ID: id, Left: 1})
	}
}

func stockNull(w *World, r *Rand, add func(q good)) {
	for _, q := range []struct {
		id string
		n  int
	}{{"candy", 3}, {"popcorn", 5}, {"soda", 4}, {"potion", 12}, {"record", 24}, {"u:duck", 15}, {"u:rubik", 20}, {"u:crabdoll", 45}, {"u:robot", 60}, {"u:neon", 140}, {"tool:guitar", 110}, {"look:pocket", 200}, {"look:glitch", 250}, {"skin:pocket", 160}, {"skin:glitch", 220}, {"u:arcade", 300}, {"u:arcade_pink", 300}, {"u:jukebox", 350}, {"u:claw", 400}} {
		if kind, rest := kindOf(q.id); kind == "look" && LookOf(rest) == nil || kind == "tool" && w.Tools[rest] > 0 && w.Daily["buy:arcade:"+q.id] == 0 || w.owns(q.id) && w.Daily["buy:arcade:"+q.id] == 0 {
			continue
		}
		add(good{ID: q.id, Price: q.n, Token: true, Left: b2i(strings.Contains(q.id, ":"))})
	}
	add(good{ID: "ticket", Price: 3, Tab: 1})
}

func stockMarket(w *World, r *Rand, add func(q good)) {
	var crop, wild, old []string
	for _, i := range itemOrder {
		switch {
		case i.Kind == "crop" && i.ID != "siliconbud":
			crop = append(crop, i.ID)
		case i.Kind == "wild" || i.Kind == "farm" && i.ID != "hay" && i.ID != "goldegg":
			wild = append(wild, i.ID)
		case i.Kind == "gem" && i.Price >= 24:
			old = append(old, i.ID)
		}
	}
	for _, id := range w.some(r, "market", 5, crop) {
		add(good{ID: id, Left: r.In(2, 6), Q: r.N(4)})
	}
	for _, id := range w.some(r, "market", 4, wild) {
		add(good{ID: id, Left: r.In(1, 4), Q: r.N(3)})
	}
	for _, id := range w.some(r, "market", 2, old) {
		add(good{ID: id, Left: 1, Price: Items[id].Price * 3 / 2})
	}
	for _, id := range w.some(r, "market", 2, []string{"seed:starfruit", "seed:siliconbud", "seed:frostberry", "seed:coffeebean", "seed:watermelon", "seed:grape", "seed:tea"}) {
		add(good{ID: id, Left: 2, Price: priceOf(id) * 2})
	}
	w.festiveGoods(add, 0)
	for _, id := range w.some(r, "market", 3, furnitureOf("rug fun seat light")) {
		add(good{ID: id, Left: 1, Price: priceOf(id) * r.In(70, 95) / 100})
	}
}

func stockFarm(w *World, r *Rand, add func(q good)) {
	if n := w.Fields - w.Daily["buy:farm:field"]; n < len(fieldPrices) {
		add(good{ID: "field", Price: fieldPrices[n], Left: 1})
	}
	for _, h := range []string{"coop", "barn"} {
		id := "big:" + h
		if n := w.Flags[id] - w.Daily["buy:farm:"+id]; n < 2 {
			add(good{ID: id, Price: 300 * (n + 1), Left: 1})
		}
	}
	if w.Flags["scarecrow"] == 0 || w.Daily["buy:farm:flag:scarecrow"] > 0 {
		add(good{ID: "flag:scarecrow", Left: 1})
	}
	for _, s := range speciesList {
		if s.Price > 0 {
			left := w.roomFor(s.Home)
			if left <= 0 {
				left = -1
			}
			add(good{ID: "pet:" + s.ID, Left: left, Tab: 1})
		}
	}
	for _, id := range []string{"hay", "compost", "sapling", "sprinkler"} {
		add(good{ID: id, Tab: 2})
	}
}

// stock says what lies on the shelves today. It is the same whenever one asks, only what was bought is missing.
func (w *World) stock(shop string) (l []good) {
	t := traders[shop]
	h := 0
	for _, c := range shop {
		h = h*31 + int(c)
	}
	r := NewRand(uint64(w.Seed)*7919 + uint64(w.Clock.Day())*104729 + uint64(h))
	off := 100
	if f := w.Friends[t.Who]; f != nil && f.P >= 40 {
		off = 90
		if t.Who == "pagu" && w.Flags["cheap"] > 0 {
			off = 80
		}
	}
	if w.feast != nil && w.feast.ID == "sale" {
		off = off * 67 / 100
	}
	t.Stock(w, r, func(q good) {
		if q.Price == 0 {
			q.Price = priceOf(q.ID)
		}
		q.Old = q.Price
		if !q.Token {
			q.Price = max(1, q.Price*off/100)
		}
		if n := w.Daily["buy:"+shop+":"+q.ID]; q.Left > 0 && !strings.HasPrefix(q.ID, "pet:") {
			if q.Left -= n; q.Left <= 0 {
				q.Left = -1
			}
		}
		l = append(l, q)
	})
	return
}

// priceOf is what something costs new.
func priceOf(id string) int {
	kind, rest := kindOf(id)
	switch kind {
	case "":
		if i := Items[id]; i != nil {
			return i.Price*13/10 + 1
		}
	case "u":
		if f := Furnitures[rest]; f != nil {
			return f.Price
		}
	case "look":
		if l := LookOf(rest); l != nil {
			return l.Price
		}
	case "skin":
		if s := skinByID[rest]; s != nil {
			return s.Price
		}
	case "seed":
		if c := Crops[rest]; c != nil {
			return c.Seed
		}
	case "wall":
		for _, s := range wallStyles {
			if s.ID == rest {
				return s.Price
			}
		}
	case "floor":
		for _, s := range floorStyles {
			if s.ID == rest {
				return s.Price
			}
		}
	case "dish":
		if i := Items[rest]; i != nil {
			return i.Price*4 + 20
		}
	case "cross":
		return 60
	case "room":
		if r := planByID(homePlan, rest); r != nil {
			return r.Price
		}
	case "pet":
		return speciesOf(rest).Price
	case "tool":
		return map[string]int{"camera": 160, "kite": 60, "bubblewand": 30, "skateboard": 150, "wand": 160, "guitar": 240}[rest]
	case "flag":
		return 60
	}
	return 0
}

// deliver hands over something that was bought. Unlike give it makes no noise.
func (w *World) deliver(id string, n, q int) {
	kind, rest := kindOf(id)
	switch kind {
	case "":
		if id == "field" {
			w.Fields++
			w.miniKey = -1
			return
		}
		w.add(id, n, q)
		w.find(id, q)
	case "u":
		w.Store[rest] += n
	case "look":
		w.Looks[rest] = true
	case "seed":
		w.addSeeds(rest, [3]int{1, 1, 1}, n)
	case "skin", "wall", "floor", "song", "cross":
		w.Flags[id] = 1
	case "flag":
		w.Flags[rest] = 1
	case "big":
		w.Flags[id]++
	case "dish":
		w.learn(rest)
	case "tool":
		if rest == "net" || rest == "rod" {
			w.Tools[rest] = max(1, w.Tools[rest])
		}
		w.Tools[rest]++
	case "room":
		w.Flags[id] = 1
		w.rebuildHome()
		w.note(T("There is a new room in the house. It smells of possibility and sawdust.", "家里多了一间房，闻起来像可能性和锯末。"), "key")
	case "pet":
		for range n {
			a := w.newAnimal(rest, 1)
			w.note(T("Somebody new lives at the farm: "+a.Name+".", "牧场来了新朋友："+a.Name+"。"), "chick")
		}
	}
}

// rebuildHome makes his house anew after it was changed. Whoever is inside stays where he is.
func (w *World) rebuildHome() {
	old := w.places["home"]
	p := w.buildHome()
	if old != nil {
		p.House.pic, p.House.key = old.House.pic, old.House.key
	}
	w.places["home"] = p
	if w.here == old {
		w.here = p
	}
	move := func(a *Actor) {
		if a.Place == old {
			a.Place = p
		}
	}
	move(&w.hero.Actor)
	for _, f := range w.folk {
		move(&f.Actor)
	}
	for _, q := range w.pets {
		move(&q.Actor)
	}
	w.partyRoom()
}

// furnishHouse puts a till into the house of whoever sells something.
func (w *World) furnishHouse(p *Place, c *Cell) {
	if traders[c.ID] == nil {
		return
	}
	x := p.Spots["folk"][0]
	t := &Thing{S: px.Get("u_till"), X: x + 30, Y: c.Floorline() + floorDeep + 1, Use: "shop", Arg: c.ID}
	t.block = []int{0, 0, 0, 0}
	p.Things = append(p.Things, t)
}
