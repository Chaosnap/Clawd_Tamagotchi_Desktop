package game

import (
	"strconv"
	"strings"
)

// Dish is a recipe. Every need is an item or a group of items ("veg", "fishy"); a number behind it means more than one.
type Dish struct {
	*Item
	How  string // toss fry boil steam bake deep brew blend
	Need []need
	Buff string // what it does: quick luck warm cool bright calm strong
	Hint Tx
}

type need struct {
	Tag string
	N   int
}

// Dishes in the order of the recipe book.
var Dishes []*Dish

var dishByID = map[string]*Dish{}

// Ways of cooking, in the order of the buttons of the stove.
var methods = []struct {
	ID   string
	Name Tx
	Clip string
	Snd  string
}{
	{"toss", T("Toss", "凉拌"), "stir", "stir"}, {"fry", T("Stir-fry", "煎炒"), "wok", "sizzle"}, {"boil", T("Boil", "煮"), "stir", "bubble"}, {"steam", T("Steam", "蒸"), "stare", "steam"},
	{"bake", T("Bake", "烤"), "peek", "oven"}, {"deep", T("Deep-fry", "炸"), "serve", "sizzle"}, {"brew", T("Brew", "冲泡"), "sitdrink", "pour"}, {"blend", T("Blend", "打碎"), "tremble", "blend"},
}

// id|en|zh|icon|price|food|how|needs|buff|note en|note zh
const dishTable = `
salad|Garden salad|田园沙拉|salad|26|160|toss|veg:2|cool|Crisp. It squeaks a little.|很脆，会吱一声。
fruitsalad|Fruit salad|水果沙拉|salad*green>orange|36|180|toss|fruit:3|quick|Everybody brought somebody.|大家都带了朋友来。
sashimi|Sashimi|生鱼片|sushi*orange>pink|54|220|toss|fishy:2 sauce|luck|The knife did the talking.|刀说了算。
coldtofu|Cold tofu|凉拌豆腐|tofu|24|130|toss|tofu sauce|calm|Agrees with the weather.|跟天气很合得来。
pickles|Pickles|泡菜|pickles|22|60|toss|veg:2 salty|warm|Patience, in a jar.|一罐耐心。
sushi|Sushi|寿司|sushi|62|260|toss|fishy rice|luck|Small beds for tired fish.|给累了的鱼准备的小床。
sushiroll|Sushi roll|寿司卷|sushiroll|58|270|toss|seaweed rice veg|quick|Everything in scope.|都在作用域里。
onigiri|Rice ball|饭团|onigiri|24|190|toss|rice seaweed|quick|A triangle that means well.|善意的三角形。
sandwich|Sandwich|三明治|sandwich|34|230|toss|bread veg|quick|A stack. Last in, first eaten.|一个栈，后进先吃。
burger|Burger|汉堡|burger|58|330|fry|bread cheese veg|strong|Bigger than his mouth. He has no mouth.|比嘴大。他没有嘴。
eggdish|Fried egg|煎蛋|eggdish|14|120|fry|egg|quick|Sunny side up, like the forecast.|太阳朝上，和预报一样。
omelette|Omelette|蛋包饭|omelette|40|280|fry|egg rice|quick|There is a smile drawn on it.|上面画了个笑脸。
friedrice|Fried rice|炒饭|friedrice|38|290|fry|rice egg veg|quick|Yesterday's rice, promoted.|昨天的饭，今天升职。
stirfry|Stir-fry|小炒|stirfry|30|210|fry|veg:3|quick|High heat, short meeting.|大火，短会。
eggtomato|Tomato and eggs|番茄炒蛋|omelette*gold>red|32|220|fry|tomato egg|calm|The first dish everyone learns.|每个人学会的第一道菜。
eggplantdish|Braised eggplant|红烧茄子|eggplantdish|36|210|fry|eggplant sauce garlic|calm|Goes with a second bowl of rice.|再来一碗饭。
mapo|Mapo tofu|麻婆豆腐|curry*gold>red|44|230|fry|tofu hot|warm|Runs hot. Works as designed.|发热属于正常现象。
pancakes|Pancakes|松饼|pancakes|34|280|fry|egg flour milk|bright|A tower with a view.|有风景的塔。
grilledfish|Grilled fish|烤鱼|grilledfish|30|220|fry|fishy|strong|On a stick, like all good ideas.|插在签子上，好主意都这样。
skewer|Skewers|烤串|skewer|33|200|fry|mush veg|strong|Three opinions, one stick.|三种意见，一根签子。
curry|Curry|咖喱饭|curry|52|340|boil|rice potato carrot spice|warm|Better on the second day. There is no second day.|第二天更香，但没剩到第二天。
soup_mushroom|Mushroom soup|蘑菇汤|soup_mushroom|24|200|boil|mush:2|calm|The forest, in a bowl.|一碗森林。
soup_red|Tomato soup|番茄汤|soup_red|28|190|boil|tomato:2|warm|Red, and not an error.|红色，但不是报错。
soup_pumpkin|Pumpkin soup|南瓜汤|soup_pumpkin|44|240|boil|pumpkin milk|warm|Autumn, blended.|打碎了的秋天。
soup_corn|Corn soup|玉米浓汤|soup_corn|30|210|boil|corn milk|warm|Yellow on purpose.|是故意黄的。
soup_fish|Fish soup|鱼汤|soup_fish|40|250|boil|fishy veg|strong|White like the morning.|像早上一样白。
soup_green|Herb soup|香草汤|soup_green|26|170|boil|herb veg|calm|Fern nods once.|阿蕨点了一下头。
stew|Stew|炖菜|stew|46|320|boil|fishy carrot potato|warm|Everything in it knows each other by now.|锅里的大家已经很熟了。
hotpot|Hot pot|火锅|hotpot|72|420|boil|hot veg:2 fishy|warm|Bring people.|叫上大家。
noodlesoup|Noodle soup|汤面|noodlesoup|36|290|boil|noodle veg|warm|Slurping is applause.|吸溜就是鼓掌。
eggnoodles|Noodles with egg|鸡蛋面|noodlesoup*red>gold|38|300|boil|noodle egg|quick|For birthdays: one single noodle.|过生日的话，要一根到底。
congee|Congee|白粥|congee|16|160|boil|rice|calm|For days that need to be gentle.|给需要温柔的日子。
porridge|Eight-treasure porridge|八宝粥|porridge|42|260|boil|rice bean nut sweet|calm|He counted seven. The eighth is you.|他数出七宝，第八宝是你。
dumplings|Dumplings|饺子|dumplings|44|300|boil|flour veg:2|luck|One of them hides a coin.|其中一个里有硬币。
tangyuan|Tangyuan|汤圆|tangyuan|36|220|boil|rice nut sugar|luck|Round, because everyone is home.|圆的，因为都到家了。
baozi|Steamed buns|包子|baozi|38|290|steam|flour veg|strong|Closed for warmth.|关着是为了保暖。
steamedegg|Steamed egg|蒸蛋|pudding*gold>gold|22|170|steam|egg milk|calm|It trembles. So does he.|它在抖，他也在抖。
steamedfish|Steamed fish|清蒸鱼|grilledfish*wood>grey|48|250|steam|fishy sauce leek|calm|Eight minutes. Not nine.|八分钟，不是九分钟。
zongzi|Zongzi|粽子|zongzi|46|300|steam|rice bean leafy|strong|Unwrapping is part of it.|拆开也是一部分。
mooncake|Mooncake|月饼|mooncake|60|240|bake|flour egg sweet nut|luck|Quarter it. Four people.|切四份，四个人。
ricecake|Chestnut cake|栗子糕|jelly*pink>wood|40|200|steam|chestnut sugar rice|calm|Falls apart politely.|散得很有礼貌。
bakedpotato|Baked sweet potato|烤红薯|sweetpotato*pink>red|28|240|bake|sweetpotato|warm|Two claws, taking turns.|两只爪子轮流拿。
bread|Bread|面包|bread|16|170|bake|flour:2|strong|The house smells of yes.|屋里闻起来像"好的"。
toast|Toast|吐司|toast|18|150|bake|bread butter|quick|Lands on the right side.|掉地上也是对的那面朝上。
pizza|Pizza|披萨|pizza|62|380|bake|flour cheese tomato|strong|Eight slices, no remainder.|八片，没有余数。
pie|Vegetable pie|蔬菜派|pie|42|280|bake|flour veg butter|strong|Encapsulated.|封装好的。
applepie|Apple pie|苹果派|applepie|52|290|bake|apple flour sugar|bright|First, invent the universe.|首先，创造一个宇宙。
pumpkinpie|Pumpkin pie|南瓜派|pumpkinpie|64|320|bake|pumpkin egg flour|warm|The coach did not make it.|没来得及变成马车。
berrypie|Berry pie|莓果派|berrypie|56|290|bake|berry:2 flour|bright|Stains everything it loves.|喜欢谁就染谁。
cookies|Cookies|曲奇|cookies|34|170|bake|flour sugar butter|bright|Accept all.|全部接受。
gingerbread|Gingerbread|姜饼|gingerbread|44|200|bake|flour spice sugar|warm|It looks like him. Awkward to eat.|长得像他，有点下不了口。
cake_berry|Strawberry cake|草莓蛋糕|cake_berry|78|320|bake|strawberry egg flour milk|bright|The strawberry comes last.|草莓要留到最后。
cake_choco|Chocolate cake|巧克力蛋糕|cake_choco|82|340|bake|choco egg flour milk|bright|No bugs. Only chips.|没有虫，只有巧克力豆。
cake_birthday|Birthday cake|生日蛋糕|cake_birthday|90|360|bake|egg flour milk sweet:2|luck|Make a wish. He will not log it.|许个愿，他不会记进日志。
pudding|Pudding|布丁|pudding|36|190|bake|egg milk sugar|calm|Handles shocks well.|抗震性能良好。
popcorn|Popcorn|爆米花|popcorn|22|120|deep|corn|bright|Exceptions, all caught.|异常，全部接住。
fries|Fries|薯条|fries|26|200|deep|potato|quick|None ever reached the table.|没有一根能活着上桌。
fishchips|Fish and chips|炸鱼薯条|fishchips|48|320|deep|fishy potato|strong|The gulls send their regards.|海鸥向您问好。
tempura|Tempura|天妇罗|fries*red>grey|50|270|deep|veg:2 flour shrimp|quick|A coat for every vegetable.|给每样蔬菜一件外套。
springroll|Spring rolls|春卷|sushiroll*green>gold|40|250|deep|flour veg:2 sauce|luck|Bites back at first.|第一口会烫回来。
donut|Doughnut|甜甜圈|cookies*wood>pink|38|210|deep|flour sugar egg|bright|A loop with sugar.|撒了糖的循环。
coffee|Coffee|咖啡|coffee|12|40|brew|coffeebean|quick|Turns coffee into code.|把咖啡变成代码。
latte|Latte|拿铁|latte|26|90|brew|coffeebean milk|quick|There is a crab in the foam.|奶泡里有只螃蟹。
teacup|Green tea|绿茶|teacup|18|40|brew|tealeaf|calm|Sit first.|先坐下。
milktea|Milk tea|奶茶|milktea|34|140|brew|tealeaf milk sugar|bright|Half sugar. He lied.|说了半糖，骗人的。
fruittea|Fruit tea|水果茶|soda*blue>orange|32|110|brew|tealeaf fruit|cool|Summer, with a straw.|带吸管的夏天。
cocoa|Hot cocoa|热可可|cocoa|30|150|brew|choco milk|warm|Wraps both claws round it.|要用两只爪子捧着。
herbtea|Herb tea|花草茶|teacup*green>pink|24|50|brew|herb|calm|Tastes like Fern's voice.|喝起来像阿蕨的声音。
ricewine|Rice wine|米酒|wine|40|60|brew|rice:2 sugar|warm|The room is slightly rotated.|房间旋转了一点点。
juice_orange|Orange juice|橙汁|juice_orange|26|100|blend|orange|bright|Good morning, liquid.|早上好，液体版。
juice_red|Tomato juice|番茄汁|juice_red|24|90|blend|tomato|strong|Vampires ask for the recipe.|吸血鬼来要过配方。
juice_grape|Grape juice|葡萄汁|juice_grape|34|100|blend|grape|calm|Not wine. Not yet.|不是酒，暂时不是。
juice_green|Green juice|蔬菜汁|juice_green|28|110|blend|veg:2|strong|Healthy. He makes the face.|很健康，他做了那个表情。
juice_blue|Berry smoothie|莓果奶昔|juice_blue|38|140|blend|berry milk|bright|Blue screen of delight.|幸福蓝屏。
soda|Soda|汽水|soda|24|60|blend|fruit sugar|cool|Thousands of tiny releases.|几千个小版本发布。
icecream|Ice cream|冰淇淋|icecream|42|160|blend|milk sugar cold|cool|Melts on schedule.|按时融化。
popsicle|Popsicle|冰棍|popsicle|26|80|blend|fruit cold|cool|There is a joke on the stick.|棍子上写着一个笑话。
jam|Jam|果酱|jam|40|110|boil|fruit:2 sugar|bright|Keeps summer for later.|把夏天存起来。
candyapple|Candied fruit|糖葫芦|skewer*wood>red|36|150|boil|fruit:2 sugar rope|bright|Shiny, and stuck to his claw.|亮亮的，粘在爪子上了。
yogurtbowl|Yoghurt bowl|酸奶碗|yogurt|38|180|toss|yogurt fruit nut|bright|Layers with clean interfaces.|分层清晰，接口干净。
siliconsoup|Silicon broth|硅芽清汤|soup_corn*gold>mint|88|200|boil|siliconbud salty|luck|Clears the cache.|清一清缓存。
starjelly|Star jelly|星星果冻|jelly*pink>purple|120|240|steam|starfruit sugar|luck|It hums in E.|会哼 E 调。
`

func setDishes() {
	for _, l := range strings.Split(strings.TrimSpace(dishTable), "\n") {
		f := strings.Split(l, "|")
		if len(f) != 11 {
			panic("dish: " + l)
		}
		price, _ := strconv.Atoi(f[4])
		food, _ := strconv.Atoi(f[5])
		kind := "dish"
		if f[6] == "brew" || f[6] == "blend" {
			kind = "drink"
		}
		d := &Dish{Item: &Item{ID: f[0], Name: T(f[1], f[2]), Icon: f[3], Kind: kind, Price: price, Food: food, Tags: []string{"meal"}, Note: T(f[9], f[10])}, How: f[6], Buff: f[8]}
		for _, n := range strings.Fields(f[7]) {
			t, c, ok := strings.Cut(n, ":")
			k := 1
			if ok {
				k, _ = strconv.Atoi(c)
			}
			d.Need = append(d.Need, need{t, k})
		}
		addItem(d.Item)
		Dishes = append(Dishes, d)
		dishByID[d.ID] = d
	}
	Items["bread"].Tags = append(Items["bread"].Tags, "bread")
	for _, id := range []string{"icecream", "popsicle"} {
		Items[id].Tags = append(Items[id].Tags, "cold")
	}
	Items["seaweed"].Tags = append(Items["seaweed"].Tags, "leafy")
	Items["bamboo"].Tags = append(Items["bamboo"].Tags, "leafy")
	Items["wood"].Tags = append(Items["wood"].Tags, "fuel")
	// what cannot be planned: a dish from whatever was in the pot
	addItem(&Item{ID: "mystery", Name: T("Mystery dish", "神秘料理"), Icon: "stew*orange>purple", Kind: "dish", Price: 12, Food: 120, Note: T("Technically edible. He documented it anyway.", "理论上能吃。他还是写了文档。")})
	addItem(&Item{ID: "burnt", Name: T("Charcoal", "焦炭"), Icon: "meatballs*wood>ink,red>ink", Kind: "dish", Price: 1, Food: 20, Tags: []string{"fuel"}, Note: T("Warm. Very warm.", "暖的，非常暖。")})
}

// groupIcons: a picture and a name for every group of ingredients.
var tagNames = map[string]Tx{"veg": T("any vegetable", "任意蔬菜"), "fruit": T("any fruit", "任意水果"), "fishy": T("any fish", "任意鱼"), "mush": T("any mushroom", "任意蘑菇"), "berry": T("any berry", "任意莓果"), "egg": T("any egg", "任意蛋"), "milk": T("something from milk", "奶制品"), "sauce": T("a sauce", "酱料"), "sweet": T("something sweet", "甜的东西"),
	"nut": T("nuts", "坚果"), "bean": T("beans", "豆子"), "hot": T("something hot", "辣的东西"), "spice": T("a spice", "香料"), "cold": T("something icy", "冰的东西"), "rice": T("rice", "米"), "flour": T("flour", "面粉"), "noodle": T("noodles", "面条"), "herb": T("herbs", "香草"), "leafy": T("something to wrap it in", "能包起来的叶子"), "tealeaf": T("tea leaves", "茶叶"),
	"choco": T("chocolate", "巧克力"), "salty": T("salt", "盐"), "coffeebean": T("coffee beans", "咖啡豆"), "sugar": T("sugar", "糖"), "tofu": T("tofu", "豆腐"), "cheese": T("cheese", "奶酪"), "butter": T("butter", "黄油"), "seaweed": T("seaweed", "海带"), "honey": T("honey", "蜂蜜"), "rope": T("a stick or string", "绳子")}

func tagName(t string) string {
	if n, ok := tagNames[t]; ok {
		return n.String()
	}
	return nameOf(t)
}

// tagIcon shows a group by one of its things.
func tagIcon(t string) string {
	if Items[t] != nil {
		return t
	}
	for _, i := range itemOrder {
		if i.Has(t) && i.Kind != "dish" && i.Kind != "drink" {
			return i.ID
		}
	}
	return "bread"
}

// fits finds a way to give every need its ingredients; all of them have to be used.
func (d *Dish) fits(pot []string) bool {
	var l []string
	for _, n := range d.Need {
		for range n.N {
			l = append(l, n.Tag)
		}
	}
	if len(l) != len(pot) {
		return false
	}
	used := make([]bool, len(pot))
	var try func(i int) bool
	try = func(i int) bool {
		if i == len(l) {
			return true
		}
		for k, id := range pot {
			if !used[k] && Items[id] != nil && Items[id].Has(l[i]) {
				used[k] = true
				if try(i + 1) {
					return true
				}
				used[k] = false
			}
		}
		return false
	}
	return try(0)
}

// cookWhat gives the dish that comes out of a pot, the most exact recipe first; nil: something without a name.
func cookWhat(how string, pot []string) *Dish {
	var best *Dish
	score := -1
	for _, d := range Dishes {
		if d.How != how || !d.fits(pot) {
			continue
		}
		s := 0
		for _, n := range d.Need {
			if Items[n.Tag] != nil {
				s += 10 * n.N
			} else {
				s += n.N
			}
		}
		if s > score {
			best, score = d, s
		}
	}
	return best
}
