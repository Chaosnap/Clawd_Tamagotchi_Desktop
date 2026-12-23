package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Outfit is a set of things that Clawd wears. Every slot holds the name of a sprite without its letter, or "".
type Outfit struct {
	Hat, Face, Suit, Neck, Back string
	Skin                        string // see skins
	Eyes                        string // colour of the eyes, "": dark
	Arms, Legs                  string // colour like "grey6": sleeves or trousers; with "+" hands or feet, too; "blue3/ink1": trousers and shoes
}

// Look is an outfit with a name that can be bought, found or given.
type Look struct {
	ID    string
	Name  Tx
	Kind  string // tab in the wardrobe
	Price int    // 0: not for sale
	Outfit
}

// parts reads "hat=toque suit=chef arms=grey6".
func parts(s string) (o Outfit) {
	for _, f := range strings.Fields(s) {
		k, v, _ := strings.Cut(f, "=")
		switch k {
		case "hat":
			o.Hat = v
		case "face":
			o.Face = v
		case "suit":
			o.Suit = v
		case "neck":
			o.Neck = v
		case "back":
			o.Back = v
		case "skin":
			o.Skin = v
		case "eyes":
			o.Eyes = v
		case "arms":
			o.Arms = v
		case "legs":
			o.Legs = v
		default:
			panic("outfit: " + f)
		}
	}
	return
}

func look(id, en, zh, kind string, price int, p string) *Look {
	return &Look{id, T(en, zh), kind, price, parts(p)}
}

// Kinds of looks, in the order of the tabs.
var lookKinds = []struct {
	ID   string
	Name Tx
}{
	{"day", T("Everyday", "日常")}, {"job", T("Jobs", "职业")}, {"old", T("Old times", "古今")}, {"feast", T("Festivals", "节日")}, {"beast", T("Animals", "动物")}, {"food", T("Food", "食物")}, {"plant", T("Plants", "草木")}, {"odd", T("Wonders", "奇想")},
}

// Looks: all outfits. The first is Clawd as he is.
var Looks = []*Look{
	look("plain", "Just Clawd", "本色", "day", 0, ""),
	look("pajama", "Pyjamas", "星星睡衣", "day", 0, "hat=nightcap suit=robe_pajama arms=blue5 legs=blue5"),
	look("rain", "Raincoat", "小黄雨衣", "day", 60, "hat=rainhood suit=raincoat arms=gold4 legs=crab3/gold3"),
	look("beanie", "Bobble hat", "毛线帽", "day", 50, "hat=beanie neck=scarf_red"),
	look("winter", "Snow day", "下雪天", "day", 80, "hat=beanie_blue suit=sweater neck=scarf_stripe arms=red3 legs=sea2"),
	look("hoodie", "Hoodie", "连帽衫", "day", 60, "suit=hoodie hat=headphones arms=sea3 legs=ink3"),
	look("notfound", "Not found", "404", "day", 64, "suit=hoodie_red hat=cap_back arms=red3 legs=ink3"),
	look("student", "School uniform", "学生", "day", 60, "hat=cap suit=uniform back=pack arms=grey6 legs=blue2/ink1"),
	look("jogger", "Jogger", "晨跑", "day", 60, "hat=sweatband suit=track arms=sea3 legs=sea2/grey7"),
	look("football", "Number ten", "十号球员", "day", 70, "suit=jersey hat=sweatband arms=red4 legs=ink2/grey7"),
	look("beach", "Beach day", "泳圈", "day", 70, "hat=sunhat suit=swimring face=shades"),
	look("duckring", "Duck ring", "小鸭泳圈", "day", 80, "suit=duckring face=snorkel"),
	look("surf", "Surfer", "冲浪", "day", 90, "back=surfboard neck=lei face=shades legs=orange3"),
	look("boss", "Deal with it", "墨镜老大", "day", 88, "face=deal neck=chain"),
	look("office", "Office worker", "上班族", "day", 60, "suit=office face=round arms=blue2 legs=blue2/ink1"),
	look("tux", "Dinner jacket", "礼服", "day", 120, "hat=tophat suit=tux face=monocle arms=ink2 legs=ink2/ink1"),
	look("bath", "After the bath", "刚洗完澡", "day", 60, "suit=bathrobe face=cucumber hat=snowpile arms=pink4"),
	look("box", "Moving box", "纸箱", "day", 20, "suit=box"),
	look("bag", "Paper bag", "纸袋", "day", 15, "suit=bag"),
	look("cone", "Traffic cone", "路锥", "day", 30, "hat=cone suit=cone arms=orange2 legs=orange2"),
	look("kidcap", "Propeller cap", "螺旋桨帽", "day", 66, "hat=propeller suit=overalls arms=red4 legs=blue3/red3"),
	look("superpants", "Heart shorts", "爱心短裤", "day", 25, "suit=superpants legs=grey6/crab3"),
	look("ragged", "Much washed", "洗旧了", "day", 5, "suit=rags hat=bucket"),
	look("balloons", "Balloons", "气球", "day", 70, "back=balloons hat=party"),
	look("kite", "Kite day", "放风筝", "day", 60, "back=kite hat=straw suit=sweater arms=red3"),
	look("sheetghost", "Bed sheet", "床单", "day", 20, "suit=sheet arms=grey6+ legs=grey6+"),
	look("bookworm", "Bookworm", "书虫", "day", 55, "face=round neck=scarf_green suit=sweater arms=red3 legs=earth3"),
	look("sherlock", "Consulting detective", "名侦探", "day", 90, "hat=deerstalker suit=trench face=monocle arms=wood5 legs=wood2"),
	look("nap", "Do not disturb", "请勿打扰", "day", 40, "hat=nightcap face=eyemask suit=robe_pajama arms=blue5 legs=blue5"),
	look("library", "Too many books", "书太多", "day", 40, "hat=bookhat face=round neck=scarf_green"),
	look("plate", "Table for one", "盘子还没收", "day", 30, "hat=plate suit=apron arms=grey6"),
	look("pinwheel", "Pinwheel", "小风车", "day", 40, "back=pinwheel hat=straw neck=kerchief"),
	look("medal", "First prize", "第一名", "day", 0, "neck=medal hat=wreath"),
	look("kittenhat", "Cat on the head", "头顶有猫", "day", 90, "hat=kitten"),
	look("birdhat", "Bird on the head", "头顶有鸟", "day", 80, "hat=bird"),

	look("chef", "Chef", "大厨", "job", 90, "hat=toque suit=chef arms=grey6 legs=ink2"),
	look("farmer", "Farmer", "农夫", "job", 60, "hat=straw suit=overalls arms=red4 legs=blue3/wood2"),
	look("builder", "Builder", "工程师", "job", 70, "hat=hardhat suit=vest legs=blue2/wood2"),
	look("detective", "Detective", "侦探", "job", 90, "hat=fedora arms=wood5 suit=trench legs=ink2"),
	look("astronaut", "Astronaut", "宇航员", "job", 160, "hat=space suit=space back=jetpack arms=grey6+ legs=grey6+"),
	look("diver", "Diver", "潜水员", "job", 130, "hat=diver suit=diver back=tank arms=sand1+ legs=sand1/ink1"),
	look("post", "Postman", "邮递员", "job", 70, "hat=postcap suit=post back=mailbag arms=blue3 legs=blue1/ink1"),
	look("painter", "Painter", "画家", "job", 70, "hat=artist suit=smock arms=wood7 legs=ink3"),
	look("dj", "DJ", "DJ", "job", 90, "hat=headphones face=star suit=leather arms=ink2 legs=purple2"),
	look("scholar", "Graduate", "学士", "job", 80, "hat=mortarboard suit=gown arms=ink2 legs=ink2"),
	look("doctor", "Doctor", "医生", "job", 90, "hat=doctor suit=labcoat neck=steth face=mask arms=grey6 legs=sea4"),
	look("fireman", "Firefighter", "消防员", "job", 100, "hat=fire suit=fire arms=red3 legs=ink2/gold4"),
	look("conductor", "Train driver", "列车长", "job", 90, "hat=conductor suit=conductor arms=blue2 legs=blue2/ink1"),
	look("pilot", "Pilot", "飞行员", "job", 110, "hat=pilot suit=bomber neck=scarf_long arms=wood3 legs=wood2"),
	look("sailor", "Sailor", "水手", "job", 70, "hat=sailor suit=sailor arms=grey6 legs=blue3"),
	look("captain", "Captain", "船长", "job", 120, "hat=captain suit=captain face=beard arms=blue1 legs=grey6/ink1"),
	look("scientist", "Scientist", "科学家", "job", 90, "hat=curls suit=labcoat face=goggles arms=grey6 legs=ink2"),
	look("barista", "Barista", "咖啡师", "job", 80, "hat=barista suit=apron arms=grey7 legs=ink2"),
	look("gardener", "Gardener", "园丁", "job", 60, "hat=sunhat suit=apron neck=garland legs=green3/orange2"),
	look("magician", "Magician", "魔术师", "job", 110, "hat=magic suit=magician back=cape_black arms=purple1 legs=purple1"),
	look("clown", "Clown", "小丑", "job", 80, "hat=clown suit=clown face=nose arms=gold4 legs=sea4/red4"),
	look("photographer", "Photographer", "摄影师", "job", 80, "hat=beret suit=photo neck=camera arms=grey6 legs=earth3"),
	look("waiter", "Waiter", "服务生", "job", 70, "suit=waiter face=moustache arms=grey7 legs=ink2/ink1"),
	look("police", "Officer", "警官", "job", 90, "hat=police suit=conductor face=shades arms=blue2 legs=blue1/ink1"),
	look("bandleader", "Drum major", "军乐队", "job", 90, "hat=bandhat suit=king arms=red3 legs=grey7/ink1"),
	look("musician", "Street singer", "街头歌手", "job", 90, "hat=curls suit=leather back=guitar arms=ink2 legs=blue3/wood2"),
	look("miner", "Miner", "矿工", "job", 60, "hat=hardhat suit=overalls face=bandaid arms=red4 legs=blue3/ink1"),
	look("boxer", "Boxer", "拳击手", "job", 80, "hat=boxing suit=boxer arms=red3+ legs=blue3/ink1"),
	look("rocker", "Rocker", "摇滚", "job", 90, "hat=mohawk suit=leather face=fangs back=guitar arms=ink2 legs=ink2/red3"),
	look("idol", "Idol", "偶像", "job", 120, "hat=idol suit=idol arms=pink4 legs=grey7/pink3"),

	look("knight", "Knight", "骑士", "old", 130, "hat=knight suit=armor back=cape_red arms=grey5 legs=grey4"),
	look("robin", "Archer", "绿林好汉", "old", 90, "hat=robin suit=robin back=quiver arms=green3 legs=green2/wood2"),
	look("samurai", "Samurai", "武士", "old", 140, "hat=kabuto suit=samurai back=sword arms=red3 legs=blue1"),
	look("ninja", "Ninja", "忍者", "old", 110, "hat=ninja suit=ninja back=sword arms=ink2 legs=ink2"),
	look("pirate", "Pirate", "海盗", "old", 110, "hat=pirate suit=pirate face=patch arms=red2 legs=ink2/wood2"),
	look("viking", "Viking", "维京人", "old", 110, "hat=viking suit=fur face=beard_brown arms=wood6 legs=wood2"),
	look("cowboy", "Cowboy", "牛仔", "old", 90, "hat=cowboy suit=cowboy neck=kerchief arms=wood7 legs=blue3/wood2"),
	look("king", "King", "国王", "old", 200, "hat=crown suit=king back=cape_king arms=red3 legs=grey7/gold3"),
	look("queen", "Queen", "女王", "old", 200, "hat=tiara suit=queen neck=pearls arms=purple3 legs=purple3"),
	look("pharaoh", "Pharaoh", "法老", "old", 150, "hat=nemes suit=pharaoh face=goatee legs=crab3/gold4"),
	look("legion", "Centurion", "罗马百夫长", "old", 130, "hat=galea suit=armor back=cape_red legs=crab3/wood3"),
	look("senator", "Senator", "元老", "old", 80, "hat=wreath suit=toga legs=crab3/wood3"),
	look("emperor", "Little emperor", "小皇帝", "old", 220, "hat=mianguan suit=dragonrobe arms=gold3 legs=gold3/ink1"),
	look("zhuangyuan", "Top scholar", "状元郎", "old", 160, "hat=scholar suit=scholarflower arms=red3 legs=ink2"),
	look("hanfu", "Hanfu", "青衫", "old", 90, "hat=bun suit=hanfu arms=mint2 legs=grey7"),
	look("yukata", "Yukata", "浴衣", "old", 90, "suit=yukata hat=clip arms=blue3 legs=crab3/wood3"),
	look("opera", "Opera general", "京剧武生", "old", 180, "hat=opera suit=dragonrobe back=flags face=opera arms=gold3 legs=ink2"),
	look("wukong", "Monkey King", "齐天大圣", "old", 260, "hat=wukong suit=wukong face=wukong back=tail_wukong arms=gold3 legs=red3/ink1"),
	look("gentleman", "Silent film", "默片演员", "old", 80, "hat=tophat suit=tux face=chaplin arms=ink2 legs=ink3/ink1"),
	look("genie", "Genie", "灯神", "old", 150, "hat=turban suit=genie face=goatee skin=blue legs=purple4"),

	look("santa", "Father Clawd", "圣诞老蟹", "feast", 0, "hat=santa suit=santa face=beard arms=red3 legs=red3/ink1"),
	look("reindeer", "Reindeer", "驯鹿", "feast", 90, "hat=antlers suit=reindeer face=reindeer arms=wood3+ legs=wood3/ink1"),
	look("xmastree", "Christmas tree", "圣诞树", "feast", 0, "hat=xmastree suit=xmastree arms=pine2+ legs=wood3"),
	look("snowman", "Snowman", "雪人", "feast", 80, "hat=snowhat suit=snowman neck=scarf_red arms=grey7+ legs=grey7"),
	look("ginger", "Gingerbread", "姜饼人", "feast", 80, "suit=ginger hat=gingerbow neck=bow arms=wood3+ legs=wood3"),
	look("newyear", "New Year jacket", "新年棉袄", "feast", 0, "hat=tiger suit=tangsuit arms=red3 legs=ink2/red4"),
	look("liondance", "Lion dancer", "舞狮", "feast", 0, "hat=liondance suit=liondance arms=red4 legs=gold4/red3"),
	look("mooncake", "Moon rabbit", "玉兔", "feast", 0, "hat=bunny suit=hanfu back=crescent arms=grey6 legs=grey6"),
	look("birthday", "Birthday star", "寿星", "feast", 0, "hat=cake suit=birthday neck=ruff arms=mint2 legs=mint2"),
	look("party", "Party", "派对", "feast", 30, "hat=party face=star neck=bow"),
	look("pumpkin", "Pumpkin", "南瓜", "feast", 80, "hat=calyx suit=pumpkin arms=orange2+ legs=green3"),
	look("vampire", "Vampire", "吸血鬼", "feast", 100, "suit=vampire back=cape_black face=fangs hat=slick arms=ink1 legs=ink1"),
	look("witch", "Little witch", "小女巫", "feast", 100, "hat=witch suit=witch arms=purple1 legs=orange2/ink1"),
	look("mummy", "Mummy", "木乃伊", "feast", 80, "suit=mummy arms=wood7+ legs=wood7"),
	look("skeleton", "Skeleton", "骷髅", "feast", 80, "suit=skeleton arms=wood8+ legs=wood8"),
	look("franken", "Bolts", "科学怪蟹", "feast", 90, "suit=franken hat=bolts skin=green arms=ink3 legs=ink3"),
	look("jiangshi", "Jiangshi", "小僵尸", "feast", 100, "hat=jiangshi suit=jiangshi skin=pale arms=blue1 legs=blue1"),
	look("easter", "Painted egg", "彩蛋", "feast", 0, "suit=easter hat=eggshell"),
	look("cupid", "Cupid", "丘比特", "feast", 0, "suit=cupid back=wings_angel hat=curls"),
	look("lantern", "Lantern bearer", "提灯人", "feast", 0, "suit=tangsuit hat=bun back=lanterns arms=red3 legs=ink2/red3"),

	look("frog", "Frog", "青蛙", "beast", 70, "hat=frog suit=frog arms=green4+ legs=green4"),
	look("cat", "Black cat", "黑猫", "beast", 70, "hat=cat suit=cat face=whiskers back=tail_cat arms=ink3+ legs=ink3"),
	look("bunny", "Rabbit", "兔子", "beast", 70, "hat=bunny suit=bunny back=fluff arms=grey6+ legs=grey6"),
	look("bear", "Bear", "小熊", "beast", 70, "hat=bear suit=bear face=dognose arms=wood3+ legs=wood3"),
	look("panda", "Panda", "熊猫", "beast", 90, "hat=panda suit=panda arms=ink2+ legs=ink2"),
	look("fox", "Fox", "狐狸", "beast", 80, "hat=fox suit=fox back=tail_fox arms=orange2 legs=ink2"),
	look("shiba", "Shiba", "柴犬", "beast", 80, "hat=shiba suit=shiba back=tail_shiba face=dognose arms=orange3+ legs=wood7"),
	look("dog", "Floppy ears", "垂耳狗", "beast", 70, "hat=dog suit=dog back=tail_dog neck=bell face=dognose arms=wood4+ legs=wood4"),
	look("pig", "Piglet", "小猪", "beast", 60, "hat=pig suit=pig face=snout back=tail_pig arms=pink3+ legs=pink3"),
	look("mouse", "Mouse", "老鼠", "beast", 60, "hat=mouse suit=mouse back=tail_mouse face=whiskers arms=grey4+ legs=grey4"),
	look("cow", "Cow", "奶牛", "beast", 70, "hat=cow suit=cow neck=bell back=tail_cow arms=grey6+ legs=ink2"),
	look("chick", "Chick", "小鸡", "beast", 60, "hat=chick suit=chick face=beak arms=gold4+ legs=orange3"),
	look("duck", "Duck", "鸭子", "beast", 60, "hat=duck suit=duck face=bill arms=gold4+ legs=orange3"),
	look("penguin", "Penguin", "企鹅", "beast", 80, "hat=penguin suit=penguin neck=scarf_red arms=ink2+ legs=orange3"),
	look("shark", "Shark", "鲨鱼", "beast", 90, "hat=shark suit=shark back=tail_shark arms=blue4+ legs=blue4"),
	look("tiger", "Tiger", "老虎", "beast", 90, "hat=tiger suit=tiger back=tail_tiger face=whiskers arms=orange3+ legs=orange3"),
	look("lion", "Lion", "狮子", "beast", 100, "hat=lion suit=lion back=tail_lion face=dognose arms=gold3+ legs=gold3"),
	look("koala", "Koala", "考拉", "beast", 80, "hat=koala suit=koala face=koalanose arms=grey3+ legs=grey3"),
	look("wolf", "Wolf", "狼", "beast", 80, "hat=wolf suit=wolf back=tail_wolf arms=grey3+ legs=grey3"),
	look("hedgehog", "Hedgehog", "刺猬", "beast", 80, "hat=hedgehog suit=hedgehog back=spines face=dognose arms=wood3+ legs=wood3"),
	look("ladybug", "Ladybird", "瓢虫", "beast", 70, "hat=ladybug suit=ladybug arms=ink2+ legs=ink2"),
	look("butterfly", "Butterfly", "蝴蝶", "beast", 100, "hat=butterfly suit=butterfly back=wings_butterfly arms=purple3+ legs=purple3"),
	look("bee", "Bee", "蜜蜂", "beast", 80, "hat=bee suit=bee back=wings_bee arms=ink2+ legs=ink2"),
	look("snail", "Snail", "蜗牛", "beast", 80, "hat=snail suit=snail back=shell_snail arms=sand3+ legs=sand3"),
	look("turtle", "Turtle", "乌龟", "beast", 80, "suit=frog back=shell_turtle arms=green4+ legs=green4"),
	look("octopus", "Octopus", "章鱼", "beast", 90, "hat=octopus suit=octopus arms=purple3+ legs=purple3"),
	look("whale", "Whale", "鲸鱼", "beast", 100, "hat=whale suit=whale back=tail_shark arms=blue3+ legs=blue3"),
	look("unicorn", "Unicorn", "独角兽", "beast", 160, "hat=unicorn suit=unicorn back=tail_unicorn arms=grey6+ legs=pink3"),
	look("dragon", "Little dragon", "小火龙", "beast", 160, "hat=dragon suit=dragon back=wings_dragon arms=red3+ legs=red3"),
	look("dino", "Dinosaur", "恐龙", "beast", 90, "hat=dino suit=dino back=tail_dino arms=green4+ legs=green4"),
	look("sheep", "Sheep", "绵羊", "beast", 80, "hat=sheep suit=sheep back=fluff arms=wood7+ legs=wood2"),
	look("lobster", "Lobster", "龙虾", "beast", 90, "hat=lobster suit=lobster arms=red3+ legs=red3"),

	look("toast", "Toast", "吐司", "food", 40, "suit=toast arms=wood5+ legs=wood4"),
	look("sushi", "Sushi", "三文鱼寿司", "food", 60, "suit=sushi arms=grey6+ legs=grey6"),
	look("burger", "Burger", "汉堡", "food", 60, "hat=sesame suit=burger arms=orange3+ legs=orange2"),
	look("icecream", "Ice cream", "冰淇淋", "food", 60, "hat=scoops suit=icecream arms=orange3+ legs=orange2"),
	look("strawberry", "Strawberry", "草莓", "food", 50, "hat=calyx suit=strawberry arms=red4+ legs=red3"),
	look("melon", "Watermelon", "西瓜", "food", 50, "suit=melon arms=red4+ legs=green3"),
	look("pineapple", "Pineapple", "菠萝", "food", 60, "hat=pineapple suit=pineapple arms=gold3+ legs=gold2"),
	look("avocado", "Avocado", "牛油果", "food", 50, "suit=avocado arms=green5+ legs=green3"),
	look("egg", "Fried egg", "煎蛋", "food", 40, "suit=friedegg arms=grey7+ legs=grey6"),
	look("cupcake", "Cupcake", "纸杯蛋糕", "food", 60, "hat=frosting suit=cupcake arms=pink4+ legs=sea4"),
	look("bubbletea", "Bubble tea", "珍珠奶茶", "food", 60, "hat=straw_tea suit=bubbletea arms=wood5+ legs=wood4"),
	look("onigiri", "Rice ball", "饭团", "food", 50, "suit=onigiri arms=grey6+ legs=ink2"),
	look("bao", "Soup dumpling", "小笼包", "food", 50, "suit=bao arms=wood7+ legs=wood6"),
	look("pudding", "Pudding", "布丁", "food", 50, "hat=caramel suit=pudding arms=gold4+ legs=gold3"),
	look("hotpot", "Out of the pot", "锅里出来的", "food", 50, "hat=pot skin=red"),
	look("cherry", "Cherry on top", "顶着樱桃", "food", 30, "hat=cherry"),
	look("citrus", "Tangerine on top", "顶着橘子", "food", 30, "hat=citrus"),

	look("cactus", "Cactus", "仙人掌", "plant", 60, "hat=cactusflower suit=cactus arms=green4+ legs=orange2"),
	look("sunflower", "Sunflower", "向日葵", "plant", 80, "hat=sunflower suit=sunflower arms=green4 legs=green4"),
	look("sapling", "Seedling", "小树苗", "plant", 0, "hat=sprout suit=sapling legs=orange2"),
	look("mushroom", "Toadstool", "蘑菇", "plant", 70, "hat=mushroom suit=mushroom arms=wood7+ legs=wood6"),
	look("wreath", "Flower wreath", "花环", "plant", 40, "hat=wreath neck=garland"),
	look("leaf", "Leaf on the head", "头顶一片叶", "plant", 10, "hat=leaf"),
	look("lei", "Island flowers", "海岛花串", "plant", 50, "neck=lei hat=clip legs=green5"),

	look("mermaid", "Mermaid", "美人鱼", "odd", 110, "hat=tiara suit=mermaid neck=shell legs=sea3"),
	look("masque", "Masked ball", "假面舞会", "odd", 90, "face=carnival suit=queen hat=slick arms=purple3 legs=purple3"),
	look("sheriff", "Sheriff", "警长", "job", 100, "hat=cowboy suit=waiter face=moustache neck=medal arms=grey7 legs=ink2/wood2"),
	look("tinkerer", "Tinkerer", "发明家", "job", 90, "hat=goggles_up suit=apron face=freckles arms=wood6 legs=blue3/wood2"),
	look("wizard", "Wizard", "魔法师", "odd", 150, "hat=wizard suit=wizard back=cape_blue arms=blue2 legs=blue2"),
	look("angel", "Angel", "天使", "odd", 160, "hat=halo suit=angel back=wings_angel arms=grey7 legs=grey7"),
	look("devil", "Little devil", "小恶魔", "odd", 160, "hat=horns suit=devil back=wings_devil arms=red2 legs=red2"),
	look("elf", "Elf", "精灵", "odd", 90, "hat=elf suit=elf arms=green3 legs=red3/green3"),
	look("robot", "Robot", "机器人", "odd", 140, "hat=robot suit=robot eyes=glow5 arms=grey4+ legs=grey3"),
	look("alien", "Alien", "外星人", "odd", 120, "hat=alien suit=alien skin=green arms=purple2 legs=purple2"),
	look("abducted", "Abducted", "被外星人绑架", "odd", 180, "hat=ufo"),
	look("moonrobe", "Moon", "月亮", "odd", 110, "hat=moon suit=moonrobe back=crescent arms=blue1 legs=blue1"),
	look("cloud", "Cloud", "云", "odd", 90, "suit=cloud arms=blue6+ legs=blue6"),
	look("star", "Star", "星星", "odd", 100, "suit=star arms=gold4+ legs=gold3"),
	look("hero", "Superhero", "超级英雄", "odd", 130, "hat=hero suit=hero back=cape_red arms=blue3 legs=blue3/red3"),
	look("cyber", "Cyber", "赛博", "odd", 160, "hat=cyber suit=cyber back=wings_mech arms=ink2 legs=ink2/glow5"),
	look("tv", "Television", "电视机", "odd", 100, "hat=tv suit=tv eyes=glow3 arms=wood3+ legs=wood2"),
	look("teapot", "Teapot", "茶壶", "odd", 90, "hat=teapot suit=teapot legs=sea2"),
	look("fishbowl", "Fishbowl", "金鱼缸", "odd", 100, "hat=fishbowl neck=shell"),
	look("ragdoll", "Rag doll", "布偶", "odd", 70, "suit=ragdoll hat=bow_red arms=wood6+ legs=pink3"),
	look("chip", "Chip", "芯片", "odd", 128, "hat=chip suit=chip eyes=glow4 arms=green2+ legs=gold4"),
	look("lighthouse", "Lighthouse", "灯塔", "odd", 110, "hat=lighthouse suit=lighthouse arms=grey7+ legs=red4"),
	look("bulb", "Good idea", "灵光一闪", "odd", 60, "hat=bulb"),
	look("ice", "Frozen", "冰块", "odd", 80, "suit=ice hat=icecrown arms=blue6+ legs=blue6"),
	look("fire", "On fire", "热力四射", "odd", 100, "hat=flamehair face=visor skin=red"),
	look("vr", "Another world", "另一个世界", "odd", 90, "face=vr suit=hoodie arms=sea3"),
	look("threed", "3D cinema", "立体电影", "odd", 40, "face=three_d neck=scarf_stripe"),
	look("satellite", "Dish", "卫星锅", "odd", 60, "hat=satellite suit=space arms=grey6 legs=grey6"),
	look("paperboat", "Paper boat", "纸船", "odd", 20, "hat=paperboat"),
	look("starband", "Star bobbers", "星星发箍", "odd", 30, "hat=star face=heart"),
	look("hologram", "Hologram", "全息投影", "odd", 0, "skin=holo"),
	look("shiny", "Shiny", "闪光", "odd", 0, "skin=gold"),
	look("glitch", "Glitch", "故障", "odd", 0, "skin=glitch"),
	look("pocket", "Pocket game", "掌机绿", "odd", 0, "skin=pocket"),
	look("galaxy", "Galaxy", "银河", "odd", 0, "skin=galaxy"),
}

var lookByID = map[string]*Look{}

// LookOf finds a look by its lasting name.
func LookOf(id string) *Look { return lookByID[id] }

// Skin is what Clawd himself is made of: a ramp in the place of "crab" and a pattern.
type Skin struct {
	ID      string
	Name    Tx
	Ramp    []uint8
	Pattern string
	Price   int
}

var skins = []*Skin{
	{"", T("Clawd orange", "小克橘"), px.Crab, "", 0},
	{"red", T("Boiled red", "煮熟了"), px.Red, "", 40},
	{"blue", T("Lobster blue", "深海蓝"), px.Blue[1:], "", 60},
	{"green", T("Moss green", "苔绿"), px.Green[2:], "", 40},
	{"pink", T("Pink", "桃粉"), px.Pink, "", 40},
	{"purple", T("Violet", "葡萄紫"), px.Purple[1:], "", 40},
	{"mint", T("Mint", "薄荷"), px.Mint, "", 40},
	{"sea", T("Sea green", "海水青"), px.Sea[1:], "", 40},
	{"pale", T("Very pale", "没晒太阳"), []uint8{px.Blue[3], px.Grey[4], px.Blue[6], px.Grey[5], px.Grey[6], px.Grey[7], px.Grey[7]}, "", 60},
	{"grey", T("Stone", "石头"), px.Stone, "speck", 60},
	{"white", T("Porcelain", "白瓷"), []uint8{px.Grey[3], px.Grey[4], px.Grey[5], px.Grey[6], px.Grey[7], px.Grey[7], px.Grey[7]}, "", 80},
	{"black", T("Night", "夜色"), []uint8{px.Ink[0], px.Ink[1], px.Ink[2], px.Ink[3], px.Ink[4], px.Ink[5], px.Grey[4]}, "", 80},
	{"wood", T("Wooden", "木头"), px.Wood[1:7], "grain", 60},
	{"dalmatian", T("Spotted", "斑点"), []uint8{px.Grey[3], px.Grey[4], px.Grey[5], px.Grey[6], px.Grey[7], px.Grey[7], px.Grey[7]}, "spots", 80},
	{"tiger", T("Striped", "条纹"), px.Orange, "stripes", 80},
	{"calico", T("Calico", "三花"), []uint8{px.Grey[3], px.Grey[4], px.Grey[5], px.Wood[7], px.Wood[8], px.Grey[7], px.Grey[7]}, "calico", 90},
	{"leopard", T("Leopard", "豹纹"), px.Gold[1:6], "rings", 90},
	{"camo", T("Camouflage", "迷彩"), px.Green[2:6], "camo", 70},
	{"melon", T("Melon rind", "西瓜皮"), px.Green[2:6], "melon", 70},
	{"rainbow", T("Rainbow", "彩虹"), px.Crab, "rainbow", 150},
	{"gold", T("Gold", "黄金"), px.Gold, "gleam", 300},
	{"galaxy", T("Galaxy", "银河"), []uint8{px.Ink[0], px.Blue[0], px.Blue[1], px.Purple[1], px.Purple[2], px.Purple[3], px.Purple[5]}, "stars", 260},
	{"holo", T("Hologram", "全息"), []uint8{px.Sea[2], px.Sea[3], px.Sea[4], px.Glow[5], px.Glow[5], px.Sea[6], px.Glow[9]}, "scan", 0},
	{"glitch", T("Glitch", "故障"), px.Crab, "glitch", 0},
	{"pocket", T("Pocket green", "掌机绿"), []uint8{px.Green[2], px.Green[2], px.Green[3], px.Green[4], px.Green[5], px.Green[6], px.Green[6]}, "", 0},
}

var skinByID = map[string]*Skin{}

func init() {
	for _, l := range Looks {
		if lookByID[l.ID] != nil {
			panic("two looks " + l.ID)
		}
		lookByID[l.ID] = l
	}
	for _, s := range skins {
		skinByID[s.ID] = s
	}
}

// shade reads a colour like "grey6".
func shade(s string) uint8 {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	r := px.Ramps[s[:i]]
	k := 0
	for _, d := range s[i:] {
		k = k*10 + int(d-'0')
	}
	if r == nil || k >= len(r) {
		panic("no colour " + s)
	}
	return r[k]
}

// Skins lists what Clawd can be made of.
func Skins() []*Skin { return skins }
