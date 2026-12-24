package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Item is a kind of thing that can lie in the bag. ID is used in saves and never changes.
type Item struct {
	ID    string
	Name  Tx
	Icon  string // sprite without i_; "fish_small*blue>gold" exchanges colours
	Kind  string // crop wild sea farm pantry stuff gem fish bug dish drink special feast
	Price int
	Food  int
	Tags  []string
	Note  Tx
	Sort  int
}

// Items by id.
var Items = map[string]*Item{}

var itemOrder []*Item

func loadItems(kind, src string) {
	for _, l := range strings.Split(strings.TrimSpace(src), "\n") {
		f := strings.Split(l, "|")
		if len(f) != 9 {
			panic("item: " + l)
		}
		price, _ := strconv.Atoi(f[4])
		food, _ := strconv.Atoi(f[5])
		addItem(&Item{ID: f[0], Name: T(f[1], f[2]), Icon: f[3], Kind: kind, Price: price, Food: food, Tags: strings.Fields(f[6]), Note: T(f[7], f[8])})
	}
}

func addItem(i *Item) {
	if Items[i.ID] != nil {
		panic("two items " + i.ID)
	}
	if i.Icon == "" {
		i.Icon = i.ID
	}
	i.Sort = len(itemOrder)
	Items[i.ID] = i
	itemOrder = append(itemOrder, i)
}

// Has tells whether an item belongs to a group like "veg" or is the item of that name.
func (i *Item) Has(tag string) bool {
	if i.ID == tag {
		return true
	}
	for _, t := range i.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

var kindNames = map[string]Tx{"crop": T("Harvest", "收成"), "wild": T("From the woods", "山野"), "sea": T("From the beach", "海滩"), "farm": T("From the barn", "牧场"), "pantry": T("Pantry", "调料"), "stuff": T("Materials", "材料"),
	"gem": T("Stones", "矿石"), "fish": T("Fish", "鱼"), "bug": T("Insects", "虫子"), "dish": T("Dishes", "菜"), "drink": T("Drinks", "饮料"), "special": T("Special", "特别的东西"), "feast": T("Festivals", "节日")}

// setPotions makes one potion for everything that he can turn into.
func setPotions() {
	l := []string{"green", "blue", "pink", "gold", "red", "orange", "sea", "leaf", "grey", "wood"}
	for i, id := range morphOrder {
		m := morphs[id]
		addItem(&Item{ID: "potion_" + id, Name: T(m.Name.En+" potion", m.Name.Zh+"药水"), Icon: "potion*purple>" + l[i%len(l)], Kind: "special", Price: 44, Note: m.Line})
	}
}

func setItems() {
	loadItems("crop", `
radish|Radish|樱桃萝卜||9|60|veg root crisp|Quick to grow and a little cheeky.|长得快，脾气有点辣。
daikon|Daikon|白萝卜||14|70|veg root|Sweet after the first frost.|打过霜就甜了。
potato|Potato|土豆||12|80|veg root starch|It has many eyes. It has seen things.|有很多眼睛，见过不少世面。
sweetpotato|Sweet potato|红薯||16|110|veg root sweet starch|Best when it burns your claws.|烫爪子的时候最好吃。
strawberry|Strawberry|草莓||18|70|fruit sweet berry|Keeps its seeds outside. Open source.|种子长在外面，属于开源。
cabbage|Cabbage|卷心菜||16|80|veg leaf|Many layers, no dependencies.|层层嵌套，没有依赖。
napa|Napa cabbage|大白菜||15|80|veg leaf|Half of every winter is this.|冬天有一半都是它。
pea|Peas|豌豆||11|60|veg bean|Five in a row. He counted twice.|一排五颗，他数了两遍。
garlic|Garlic|大蒜||12|20|veg spice|Keeps away vampires and meetings.|防吸血鬼，也防开会。
tulip|Tulip|郁金香||20|0|flower|Not for eating. He tried.|不能吃，他试过了。
tea|Tea leaves|茶叶||14|10|tealeaf|Needs hot water and patience.|需要热水和耐心。
tomato|Tomato|番茄||14|80|veg juicy sour|A fruit, officially. Nobody moved the file.|按理说是水果，文件夹一直没改。
corn|Corn|玉米||15|100|veg sweet starch|Comes in its own packaging.|自带包装。
watermelon|Watermelon|西瓜||42|180|fruit sweet juicy|He knocks and listens before he opens it.|开之前要先敲一敲，听听看。
chili|Chili|辣椒||13|10|veg spice hot|Exit code 1.|返回码 1。
blueberry|Blueberry|蓝莓||12|60|fruit sweet berry|One by one, until the bowl is empty.|一颗一颗，直到碗空了。
sunflower|Sunflower|向日葵||22|20|flower nut|Always knows where the light is.|永远知道光在哪边。
eggplant|Eggplant|茄子||17|80|veg|Purple, and quiet about it.|紫得很低调。
cucumber|Cucumber|黄瓜||11|60|veg juicy crisp|Two slices belong on the eyes.|其中两片要留给眼睛。
rice|Rice ears|稻穗||12|10|grain|When it bows, it is ready.|低头就是熟了。
pumpkin|Pumpkin|南瓜||34|100|veg sweet|Every autumn one of them gets a face.|每年秋天都有一个会长出脸。
carrot|Carrot|胡萝卜||10|100|veg root sweet|Moss says good morning to them.|小苔每天跟它们说早安。
grape|Grapes|葡萄||20|70|fruit sweet juicy|The whole family on one stalk.|一家人整整齐齐。
wheat|Wheat|小麦||8|0|grain|Flour that has not met the mill yet.|还没见过磨坊的面粉。
soybean|Soybeans|大豆||11|30|bean|Could become anything. Mostly tofu.|前途无量，多半成了豆腐。
leek|Leek|大葱||12|30|veg spice|Can be held like a microphone.|可以当话筒。
frostberry|Frostberry|霜莓||26|60|fruit berry cold|Ripens when it is cold enough to complain.|冷到想抱怨的时候才熟。
coffeebean|Coffee beans|咖啡豆||24|0|bean coffeebean|The real power supply.|真正的电源。
siliconbud|Silicon bud|硅芽||45|0|metal|Planted as a joke. It came up.|开玩笑种下去的，结果发芽了。
starfruit|Star fruit|星星果||60|160|fruit sweet star|Fell upwards.|是往上掉下来的。
`)
	loadItems("wild", `
berry|Berries|浆果||5|80|fruit berry sweet|The bush gives, the bush remembers.|灌木愿意给，灌木也会记得。
mushroom|Red mushroom|红蘑菇||6|60|mush|Looks poisonous, is only shy.|看着有毒，其实只是害羞。
mushroom_brown|Brown mushroom|棕蘑菇||9|70|mush|The sensible one of the family.|家里最稳重的一个。
mushroom_glow|Glowing mushroom|荧光蘑菇||28|40|mush glow|A night light that can be soup.|能煮汤的小夜灯。
acorn|Acorn|橡果||4|10|nut|A whole oak, compressed.|一整棵橡树的压缩包。
pinecone|Pine cone|松果||4|0|decor|Opens when the weather is good.|天气好的时候会打开。
chestnut|Chestnut|栗子||12|80|nut sweet|Please remove the spikes first.|请先去掉刺。
herb|Wild herb|野香草||8|10|herb|Fern knows forty-one names for it.|阿蕨知道它的四十一个名字。
clover|Four-leaf clover|四叶草||50|0|luck|An edge case.|边界情况。
bamboo|Bamboo shoot|竹笋||14|70|veg crisp|Yesterday it was not there.|昨天这里还没有它。
apple|Apple|苹果||12|100|fruit sweet|One a day keeps Fern bored.|一天一个，阿蕨没事做。
orange|Orange|橙子||12|90|fruit sweet juicy sour|He is not related to it.|和他没有亲戚关系。
peach|Peach|桃子||16|100|fruit sweet juicy|Blushes when you look at it.|被看久了会脸红。
cherry|Cherries|樱桃||18|60|fruit sweet|Always in pairs. Null checked.|总是成对出现，空空检查过了。
coconut|Coconut|椰子||20|140|fruit nut|Hard outside, a small sea inside.|外面很硬，里面有一片小海。
banana|Banana|香蕉||14|110|fruit sweet|Bends without breaking.|能屈能伸。
mapleleaf|Maple leaf|枫叶||6|0|decor|Autumn, one page of it.|秋天的一页。
feather|Feather|羽毛||10|0|decor|Pip says it is not his.|皮皮说不是他的。
`)
	loadItems("sea", `
shell_fan|Fan shell|扇贝壳||8|0|shell|The sea signs with these.|大海用它签名。
shell_spiral|Spiral shell|螺旋贝||14|0|shell|Recursion, base case: sea.|递归，终止条件是大海。
shell_moon|Moon shell|月光贝||26|0|shell|Paler on nights without a moon.|没有月亮的晚上会更白。
conch|Conch|海螺||32|0|shell|Hold it to your ear: a fan, spinning.|贴着耳朵听，是风扇在转。
pearl|Pearl|珍珠||90|0|gem shell|A complaint, polished for years.|一句抱怨，打磨了很多年。
seaweed|Seaweed|海带||6|20|sea veg|Soup, if you are brave. Paper, if you are patient.|勇敢的话是汤，耐心的话是紫菜。
coral|Coral|珊瑚||22|0|decor|A city, one size smaller.|小一号的城市。
bottle|Message in a bottle|漂流瓶||20|0|paper|It says: the sea is slow, but it delivers.|上面写着：海很慢，但会送到。
clam|Clam|蛤蜊||10|70|seafood sea|Closed for the day.|今天不营业。
`)
	loadItems("farm", `
egg|Egg|鸡蛋||6|60|egg|The hen will not take questions.|母鸡不接受提问。
duckegg|Duck egg|鸭蛋||10|80|egg|Slightly blue, slightly proud.|有点蓝，有点骄傲。
goldegg|Golden egg|金蛋||120|0|egg luck|Do not optimise the goose.|不要去优化那只鹅。
milk|Milk|牛奶||12|90|milk|Cold, with a white moustache included.|附赠一圈白胡子。
yogurt|Yoghurt|酸奶||18|110|milk sour|Milk that had time to think.|想通了的牛奶。
cheese|Cheese|奶酪||28|140|milk cheese|The holes are part of the design.|洞是设计的一部分。
butter|Butter|黄油||20|40|milk butter|Makes everything sound softer.|让一切听起来更软。
wool|Wool|羊毛||24|0|cloth|A cloud with an owner.|有主人的云。
hay|Hay|干草|wheat*gold>green|3|0||Dinner, if you are a cow. Bed, if you are tired.|对牛来说是晚饭，累的时候也是床。
honey|Honey|蜂蜜||18|140|sweet honey|Forty bees, one jar, no meetings.|四十只蜜蜂，一个罐子，没开过会。
`)
	loadItems("pantry", `
flour|Flour|面粉||6|0|flour|He sneezes every time.|每次都要打喷嚏。
ricebag|Rice|大米||7|0|rice|One cup, two cups, a pot too much.|一杯，两杯，一锅太多。
sugar|Sugar|白糖||6|20|sweet sugar|A pinch. A claw. Fine, two.|一小撮，一爪子，好吧两爪子。
noodles|Dry noodles|挂面||8|40|noodle|Straight until they learn otherwise.|本来是直的。
tofu|Tofu|豆腐||9|70|tofu bean|Agrees with everybody.|跟谁都合得来。
chocolate|Cooking chocolate|巧克力||14|80|sweet choco|There were two bars this morning.|早上明明还有两板。
soysauce|Soy sauce|酱油||8|0|sauce|Three drops. That was five.|三滴。刚才那是五滴。
salt|Salt|盐||4|0|salty|The sea, dried and labelled.|晒干并贴好标签的海。
chilisauce|Chili sauce|辣酱||9|0|sauce hot|Bolt uses it to clean contacts.|螺丝拿它清洁触点。
`)
	loadItems("stuff", `
wood|Wood|木头||5|0|wood|Smells like rain.|闻起来像下过雨。
stone|Stone|石头||3|0|stone|It has time.|它不着急。
clay|Clay|黏土||6|0|stone|Remembers every claw.|记得每一个爪印。
coal|Coal|煤||7|0|fuel|Very old sunlight.|很久以前的阳光。
plank|Plank|木板||12|0|wood|Wood that agreed to be flat.|同意变平的木头。
brick|Brick|砖||10|0|stone|Stacks well. No memory leaks.|叠得很好，没有内存泄漏。
glass|Glass|玻璃||14|0|stone|Sand that has seen the light.|见过光的沙子。
rope|Rope|绳子||8|0|cloth|One end is never enough.|一头永远不够。
cloth|Cloth|布||16|0|cloth|Lumi can hear its colour.|露米听得见它的颜色。
compost|Compost|堆肥|coal*ink>wood|5|0|soil|Smells like tomorrow.|闻起来像明天。
sapling|Sapling|树苗|herb|30|0|plant|Will be shade one day.|有一天会变成树荫。
sprinkler|Sprinkler|洒水器|gear*grey>blue|90|0|tool|Rain, on schedule.|准时的雨。
paint|Paint|颜料||12|0|paint|Contains one sunset.|内含一次日落。
wire|Wire|导线||12|0|metal|Goes from A to B. Usually.|从 A 到 B，一般来说。
gear|Gear|齿轮||16|0|metal|Has teeth, does not bite.|有牙，不咬人。
magnet|Magnet|磁铁||18|0|metal|Finds the screws under the stove.|能找到灶台底下的螺丝。
battery|Battery|电池||30|0|power|Someone's breakfast.|某人的早餐。
led|LED|发光管||26|0|light|Small, and very sure of itself.|很小，但很有自信。
chip|Chip|芯片||48|0|chip|He feels watched by it. Kindly.|感觉它在看着他，很温和地。
ladder|Ladder|梯子||1|0||One up, one down.|一格上去，一格下来。
bomb|Small bomb|小炸弹||1|0||Polite enough to wait two seconds.|很有礼貌，会先等两秒。
lampoil|Lamp oil|灯油||1|0||Two minutes of light, bottled.|两分钟的光，装在罐子里。
`)
	loadItems("gem", `
copper|Copper ore|铜矿||8|0|ore|The river has been polishing it.|河水替它抛过光。
iron|Iron ore|铁矿||10|0|ore|Rust is just its way of blushing.|生锈是它害羞的方式。
goldore|Gold ore|金矿||26|0|ore|Heavy for its size, like good news.|比看上去重，像好消息。
siliconore|Silicon ore|硅矿||12|0|ore silicon|Sand with ambitions.|有理想的沙子。
bar_copper|Copper bar|铜锭||22|0|metal|Warm, even when it is cold.|冷天摸着也是暖的。
bar_iron|Iron bar|铁锭||26|0|metal|Straight answers only.|只说直话。
bar_gold|Gold bar|金锭||70|0|metal|Shines at people he does not know.|见谁都发光。
quartz|Quartz|石英||10|0|gem|Counts seconds without being asked.|没人问也在数秒。
amethyst|Amethyst|紫水晶||30|0|gem|A small storm, asleep.|睡着的小暴风雨。
topaz|Topaz|黄玉||40|0|gem|Afternoon, in a solid state.|固态的下午。
sapphire|Sapphire|蓝宝石||60|0|gem|Deeper than the lake.|比湖还深。
emerald|Emerald|绿宝石||64|0|gem|All tests passed.|测试全部通过。
ruby|Ruby|红宝石||70|0|gem|The stone kind.|石头的那种。
prism|Prism|棱镜||160|0|gem luck|White goes in, everybody comes out.|白光进去，大家都出来。
geode|Geode|晶洞||24|0|stone|Closed source, until Bolt opens it.|闭源，直到螺丝把它敲开。
fossil|Fossil|化石||55|0|old|Legacy code.|遗留代码。
amber|Amber|琥珀||48|0|old gem|A bug, kept for reference.|留作参考的一只虫。
thunderglass|Thunder glass|闪电玻璃||80|0|gem old|Sand that has met lightning.|和闪电打过照面的沙子。
icecrystal|Ice crystal|冰晶||22|0|stone|Do not put it into a pocket. He did.|别放进口袋。他放了。
starstone|Star stone|陨石||130|0|gem old|Came a very long way and landed on its side.|跑了很远很远，最后侧着落地。
rainbow|Piece of a rainbow|彩虹碎片||95|0|gem|It was at the end, as documented.|真的在尽头，文档没有骗人。
`)
	loadItems("special", `
seeds|Seeds|种子||5|0||Small promises.|很小的承诺。
potion|Potion|变身药水||30|0||One claw at a time.|一次一爪子。
bait|Bait|鱼饵||3|0||Wriggles. Please do not give it a name.|还在动，请不要给它起名字。
letter|Letter|信||1|0|paper|Pip carried it. Not all of it.|皮皮送来的，不全。
fragment|Fragment|残片||1|0||It hums when he holds it.|拿在手里会嗡嗡响。
beacon|Beacon|信标||1|0||Points at a door that is already here.|指着一扇本来就在这里的门。
crown|Small crown|小王冠||200|0|decor|For whoever feeds the ducks.|给负责喂鸭子的人。
boot|Old boot|旧靴子||1|0||The left one. Again.|又是左脚那只。
key|Small key|小钥匙||12|0||Fits something. Eventually.|总会配上什么的。
book|Old book|旧书||20|0|paper|Somebody underlined everything.|有人把每一行都划了线。
record|Record|唱片||40|0|music|Side B is better.|B 面更好听。
medal|Medal|奖牌||30|0|decor|It says: well done, approximately.|上面写着：做得好，大概。
ticket|Ticket|代币||4|0||Null accepts nothing else.|空空只收这个。
photo|Photograph|照片||5|0|paper|Everyone blinked except him.|除了他，大家都眨眼了。
`)
	loadItems("feast", `
gift|Present|礼物||15|0||Shaking it is allowed.|可以摇一摇。
redpacket|Red envelope|红包||8|0|paper|Thicker than it looks. Or thinner.|比看上去厚，或者薄。
lantern|Paper lantern|纸灯笼||18|0|light|Writes on the river at night.|晚上在河面上写字。
firework|Firework|烟花||20|0|light|Point away from Lumi.|不要对着露米。
candy|Candy|糖果||6|60|sweet|Exactly one more.|就再吃一颗。
`)
}

// ---- pictures

type iconPic struct {
	p *px.Pic
	m *px.Map
}

var icons = map[string]iconPic{}

// picOf gives the picture of a thing: an item, "seed:carrot", "u:sofa" (furniture), "look:chef".
func picOf(id string) (*px.Pic, *px.Map) {
	if v, ok := icons[id]; ok {
		return v.p, v.m
	}
	var v iconPic
	kind, name, ok := strings.Cut(id, ":")
	switch {
	case id == "field": // four beds
		v.p = px.NewPic(14, 14, 0, 0)
		v.p.Rect(0, 1, 14, 12, px.Earth[3])
		for i := range 4 {
			x, y := i%2*7, 1+i/2*6
			v.p.Rect(x+1, y+1, 5, 4, px.Earth[1])
			v.p.Rect(x+3, y, 1, 3, px.Green[4])
			v.p.Rect(x+2, y, 1, 1, px.Green[5])
			v.p.Rect(x+4, y+1, 1, 1, px.Green[5])
		}
	case !ok:
		if i := Items[id]; i != nil {
			v = iconByName(i.Icon)
		} else if px.Has("i_" + id) {
			v = iconByName(id)
		} else if px.Has("z_" + id) {
			v.p = px.Get("z_" + id).F[0]
		} else if px.Has("j_" + id) {
			v.p = px.Get("j_" + id).F[0]
		} else if px.Has("t_" + id) {
			v.p = px.Get("t_" + id).F[0]
		}
	case kind == "seed":
		p := *px.Get("i_seeds").F[0]
		q := px.NewPic(p.W, p.H, 0, 0)
		p.AX, p.AY = 0, 0
		q.Put(&p, 0, 0, px.Opt{})
		if c := Items[name]; c != nil { // a small picture of the plant on the bag
			f, m := picOf(name)
			q.Put(&px.Pic{W: f.W, H: f.H, Stride: f.Stride, P: f.P}, p.W/2-4, p.H/2-2, px.Opt{Map: m, W: 8, H: 8})
		}
		v.p = q
	case kind == "u":
		if q := pieceOf(name); q != nil {
			v.p = q.S.F[0]
		}
	case kind == "look":
		v.p = lookPic(name)
	case kind == "skin":
		v.p = wearPic(Outfit{Skin: name})
	case kind == "wall" || kind == "floor": // a sample
		v.p = px.NewPic(14, 14, 0, 0)
		for y := range 14 {
			for x := range 14 {
				k := px.Wood[1]
				if x > 0 && y > 0 && x < 13 && y < 13 {
					if kind == "wall" {
						k = wallStyle(name)(x+6, y+7, 90)
					} else {
						k = floorStyle(name)(x+3, y)
					}
				}
				v.p.Set(x, y, k)
			}
		}
	case kind == "tool":
		v.p = px.Get(toolPics[name]).F[0]
	case kind == "room":
		v = iconByName("key")
	case kind == "big":
		v.p = px.Get("b2_" + name).F[0]
	case kind == "pet":
		v = iconByName(speciesOf(name).Icons[0])
	case kind == "song":
		v = iconByName("record")
	case kind == "flag":
		v.p = px.Get("y_" + name).F[0]
	case kind == "dish" || kind == "cross": // a card with a small picture
		v.p = px.NewPic(14, 14, 0, 0)
		edge := px.Wood[3]
		if kind == "cross" {
			edge = px.Green[3]
		}
		v.p.Rect(1, 0, 12, 14, edge)
		v.p.Rect(2, 1, 10, 12, px.Wood[8])
		v.p.Rect(3, 11, 8, 1, px.Wood[5])
		f, m := picOf(name)
		v.p.Put(&px.Pic{W: f.W, H: f.H, Stride: f.Stride, P: f.P}, 3, 2, px.Opt{Map: m, W: 8, H: 8})
	}
	icons[id] = v
	return v.p, v.m
}

func iconByName(s string) (v iconPic) {
	name, swap, _ := strings.Cut(s, "*")
	v.p = px.Get("i_" + name).F[0]
	if swap != "" {
		v.m = swapMap(swap)
	}
	return
}

// swapMap reads "blue>gold red>pink".
func swapMap(s string) *px.Map {
	var l [][]uint8
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' }) {
		a, b, _ := strings.Cut(f, ">")
		if px.Ramps[a] == nil || px.Ramps[b] == nil {
			panic("colours " + s)
		}
		l = append(l, px.Ramps[a], px.Ramps[b])
	}
	return px.Swap(l...)
}

// lookPic draws Clawd in an outfit.
func lookPic(id string) *px.Pic {
	l := LookOf(id)
	if l == nil {
		return nil
	}
	d := NewDoll()
	p := d.Draw(&Pose{}, &l.Outfit, 0)
	x, y, w, h := p.Bounds()
	o := px.NewPic(w, h, p.AX-x, p.AY-y)
	for j := range h {
		copy(o.P[j*w:(j+1)*w], p.P[(y+j)*p.Stride+x:])
	}
	return o
}

// nameOf gives the name of a thing.
func nameOf(id string) string {
	kind, name, ok := strings.Cut(id, ":")
	if !ok {
		if i := Items[id]; i != nil {
			return i.Name.String()
		}
		if id == "field" {
			return pick("A larger field", "更大的田")
		}
		return id
	}
	switch kind {
	case "skin":
		if s := skinByID[name]; s != nil {
			return s.Name.String()
		}
	case "wall":
		for _, s := range wallStyles {
			if s.ID == name {
				return pick("Wallpaper: ", "墙纸：") + s.Name.String()
			}
		}
	case "floor":
		for _, s := range floorStyles {
			if s.ID == name {
				return pick("Floor: ", "地板：") + s.Name.String()
			}
		}
	case "tool":
		return toolNames[name].String()
	case "room":
		if r := planByID(homePlan, name); r != nil {
			return pick("A new room: ", "新房间：") + r.Name.String()
		}
	case "big":
		if r := planByID(otherPlan, name); r != nil {
			return pick("Larger: ", "扩建：") + r.Name.String()
		}
	case "pet":
		return speciesOf(name).Name.String()
	case "song":
		for _, s := range songList {
			if s.ID == name {
				return s.Name.String()
			}
		}
	case "flag":
		return pick("Scarecrow", "稻草人")
	case "dish":
		return pick("Recipe: ", "菜谱：") + nameOf(name)
	case "cross":
		return pick("Note: how to grow ", "种植笔记：") + nameOf(name)
	case "seed":
		return nameOf(name) + pick(" seeds", "种子")
	case "u":
		if f := pieceOf(name); f != nil {
			return f.Name.String()
		}
	case "look":
		if l := LookOf(name); l != nil {
			return l.Name.String()
		}
	}
	return id
}
