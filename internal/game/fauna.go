package game

import (
	"strconv"
	"strings"
)

// Fish tells where and when a fish bites and how it fights.
type Fish struct {
	*Item
	Where    string // r river, l lake, p pond, s sea, h hot spring, d the die
	Seasons  string // digits 0..3
	From, To int    // hours; From > To: over midnight
	Rare     int    // 1 common .. 5 legend
	Min, Max int    // millimetres
	Move     byte   // c calm, d darting, s pulls down, f pulls up, m everything
	Hard     int    // 1..9
}

// Fishes in the order of the book.
var Fishes []*Fish

// id|en|zh|icon|price|where|seasons|hours|rare|cm|move|note
const fishTable = `
minnow|Minnow|小河鱼|fish_small|6|rl|0123|0-24|1|4-9|c1|Practises being a fish.|正在练习当一条鱼。
perch|Perch|河鲈|fish_perch|10|rl|0123|5-20|1|14-34|c2|Wears stripes, votes for nobody.|穿条纹，不站队。
trout|Trout|鳟鱼|fish_trout|16|r|02|5-12|2|20-55|d3|Up before the postman.|起得比邮差还早。
salmon|Salmon|鲑鱼|fish_salmon|28|r|2|6-20|2|50-110|m5|Going home. Everyone understands.|要回家，大家都懂。
silverfish|Silver bream|银鳊|fish_silver|9|rl|012|6-19|1|12-30|c2|Mirror finish, no fingerprints.|镜面抛光，不留指纹。
tench|Tench|丁桂鱼|fish_green|13|lp|12|18-9|2|18-45|s3|Smells of mud and good advice.|带着泥巴味和好建议。
pike|Pike|狗鱼|fish_pike|30|rl|03|6-18|3|50-120|d6|Has read the terms and does not accept.|看过条款，不同意。
loach|Loach|泥鳅|fish_long*grey>wood|11|rph|012|0-24|2|8-18|d4|Slips through every type check.|什么类型检查都能滑过去。
catfish|Catfish|鲶鱼|fish_long|24|rl|12|20-5|3|40-130|s5|The whiskers are antennae. Bad reception.|胡子是天线，信号不好。
goldfish|Goldfish|金鱼|fish_gold|30|p|0123|0-24|2|5-14|c2|Remembers you. Has always remembered you.|记得你，一直都记得。
koi|Koi|锦鲤|koi|90|p|0123|6-18|4|30-80|m6|Please forward to ten friends.|转发给十位好友。
moonfish|Moon carp|月亮鲤|fish_moon|52|lp|0123|21-4|3|20-46|c5|Two of them on clear nights. One is the moon.|晴朗的夜里有两条，其中一条是月亮。
eel|Eel|鳗鱼|eel|26|r|12|19-6|3|40-90|s5|A cable that got away.|一根跑掉的网线。
eel_glow|Glow eel|荧光鳗|eel_glow|70|r|12|21-5|4|40-90|m7|A cable, still plugged in.|还插着电的网线。
bubblefish|Bubblehead|泡泡鱼|fish_puffer*wood>blue|15|l|01|8-20|2|10-22|f3|Thinks in bubbles.|想事情会冒泡。
rainbowfin|Rainbow fin|彩虹鳍|fish_stripe|22|rl|01|6-19|2|12-28|d4|Tested on all colours.|所有颜色都测试过。
cherryfish|Cherry bream|樱花鱼|fish_pink|20|rl|0|6-19|2|14-30|c3|Only when the trees blossom.|樱花开的时候才来。
maplefish|Maple bream|枫叶鱼|fish_red*red>orange|22|rl|2|6-19|2|14-30|c3|Falls upstream.|往上游落。
icetrout|Ice trout|冰鳟|fish_trout*wood>sea,red>mint|38|rl|3|0-24|3|24-60|d5|Kept fresh by itself.|自带冷藏。
swamppike|Mossback|青苔背|fish_flat*wood>green|33|lp|0123|0-24|3|30-70|s5|Older than the pier.|比栈桥还老。
sardine|Sardine|沙丁鱼|fish_small*blue>sea|7|s|0123|0-24|1|10-20|c1|Lives in a small flat with friends.|和朋友们合租小房子。
mackerel|Mackerel|鲭鱼|fish_stripe*gold>sea|13|s|0123|5-20|1|22-45|d3|In a hurry since the Cretaceous.|从白垩纪急到现在。
snapper|Red snapper|真鲷|fish_red|34|s|012|6-20|2|30-75|m4|For good news.|有喜事的时候用。
seabream|Rose bream|樱鲷|fish_pink*pink>red|26|s|01|6-20|2|20-45|c3|Blushes at depth.|越深越脸红。
flounder|Flounder|比目鱼|fish_flat|24|s|0123|0-24|2|20-60|s3|Both eyes on the same side of every argument.|两只眼睛永远站同一边。
clownfish|Clownfish|小丑鱼|fish_clown|28|s|12|6-19|3|7-13|d4|Heard the joke already.|那个笑话它听过了。
puffer|Puffer|河豚|fish_puffer|32|s|012|0-24|3|12-34|f5|Buffer overflow.|缓冲区溢出。
boxfish|Boxfish|箱子鱼|boxfish|30|s|12|8-18|3|10-24|c4|A fish in portable format.|便携格式的鱼。
tuna|Tuna|金枪鱼|fish_salmon*grey>blue,crab>blue|85|s|123|4-12|4|90-240|d8|Does not brake.|没有刹车。
barracuda|Barracuda|梭子鱼|fish_pike*green>grey|48|s|12|0-24|3|60-150|d7|Sharp on both ends.|两头都很锋利。
anglerfish|Anglerfish|灯笼鱼|fish_angler|64|s|0123|20-5|4|30-90|s6|Fishing, too. Awkward.|它也在钓，有点尴尬。
jellyfish|Jellyfish|水母|jellyfish|18|s|12|0-24|2|10-40|f2|No brain, no meetings.|没有大脑，也没有会议。
jellyfish_glow|Moon jelly|月光水母|jellyfish_glow|44|s|12|20-5|3|10-36|f4|Screensaver of the sea.|大海的屏保。
squid|Squid|鱿鱼|squid|22|s|0123|18-6|2|16-48|f4|Leaves comments in ink.|用墨水写批注。
octopus|Octopus|章鱼|octopus|46|s|0123|0-24|3|30-90|m6|Eight arms, one keyboard.|八只手，一个键盘。
shrimp|Shrimp|虾|shrimp|14|rs|0123|0-24|1|5-16|d2|Jumps to conclusions.|爱跳到结论。
crayfish|Crayfish|小龙虾|lobster*blue>red|19|rlph|12|18-6|2|8-18|s3|A cousin. They nod to each other.|远房亲戚，点头之交。
lobster|Lobster|蓝龙虾|lobster|78|s|012|0-24|4|25-60|s7|A cousin with property.|有房产的亲戚。
turtle|Turtle|小乌龟|turtle|40|lp|01|8-18|3|12-30|s2|No hurry. He lets it go again.|不急。看一看就放回去。
cachecarp|Cache carp|缓存鲤|fish_gold*orange>mint|36|ld|0123|0-24|3|20-50|c4|The second time it comes at once.|第二次来得特别快。
phish|Phish|钓鱼邮件鱼|fish_angler*gold>pink|41|lsd|0123|0-24|3|15-40|d5|Dear customer, you have won a worm.|尊敬的客户，您中了一条虫。
nullpike|Null pike|空指针狗鱼|fish_pike*green>purple|57|ld|0123|22-4|4|0-99|m7|Do not dereference.|请勿解引用。
forkfish|Fork fish|分叉鱼|fish_clown*orange>mint|35|rd|0123|0-24|3|12-26|d5|Comes in two versions, both maintained.|有两个版本，都还在维护。
springfin|Steam fin|温泉鳍|fish_red*red>pink|38|h|0123|0-24|3|10-24|c4|Lives where others are cooked.|住在别人会被煮熟的地方。
coppercarp|Copper carp|铜鲤|fish_gold*orange>wood,gold>orange|44|h|0123|0-24|3|20-44|s5|Conducts.|导电。
bitbass|Bit bass|比特鲈|fish_perch*green>sea,red>pink|50|d|0123|0-24|3|8-64|d6|Eight of them make a word.|八条组成一个字节。
legend_moss|The Lake Elder|湖长老|legend_moss|400|l|012|4-7|5|140-190|s8|It was here before the water.|比水来得还早。
legend_king|The River King|河王|legend_king|420|r|2|17-20|5|150-210|m9|Lets itself be caught once in a while, for morale.|偶尔让人钓上来一次，鼓舞士气。
legend_fire|The Ember|余烬|legend_fire|440|h|3|0-24|5|80-120|d9|The spring is warm because of it.|温泉是它焐热的。
legend_ice|The Glacier|冰川|legend_ice|460|s|3|20-6|5|160-240|s9|Moves one metre a year. Except now.|一年走一米，现在除外。
legend_void|The Unindexed|未索引者|legend_void|600|sd|0123|0-4|5|1-999|m9|No record of this fish exists. You are holding it.|查无此鱼。你正拿着它。
`

// Bug tells where and when an insect can be seen.
type Bug struct {
	*Item
	Where    string // g grass and flowers, t trees, w near water, f forest, b beach, r under stones, l at lamps, i indoors
	Seasons  string
	From, To int
	Rare     int
	Fly      byte // f flutters, z darts, s sits, h hops, c crawls, g glows
}

// Bugs in the order of the book.
var Bugs []*Bug

// id|en|zh|icon|price|where|seasons|hours|rare|fly|note
const bugTable = `
butterfly_white|Cabbage white|菜粉蝶|butterfly_white|8|g|012|6-19|1|f|Reads the cabbages.|在读卷心菜。
butterfly_yellow|Brimstone|黄粉蝶|butterfly_white*grey>gold|9|g|01|6-19|1|f|A post-it with plans.|有计划的便利贴。
butterfly_blue|Blue butterfly|蓝蝶|butterfly_blue|18|g|01|8-18|2|f|A piece of the sky that got loose.|松掉的一小块天。
butterfly_monarch|Monarch|帝王蝶|butterfly_monarch|26|g|12|8-18|2|f|Travels without luggage.|出远门从不带行李。
butterfly_swallow|Swallowtail|凤蝶|butterfly_swallow|22|gf|01|7-18|2|f|Dressed for an occasion.|像要去赴约。
butterfly_glass|Glasswing|透翅蝶|butterfly_glass|64|f|01|8-17|4|f|Transparent. Fully documented.|完全透明，文档齐全。
moth|Moth|飞蛾|moth|7|l|012|19-5|1|f|Lumi knows its grandmother.|露米认识它外婆。
moth_moon|Luna moth|月蛾|moth_moon|58|lf|01|22-4|4|f|Has one week. Uses it well.|只有一周，过得很好。
bee|Bee|蜜蜂|bee|10|g|012|7-18|1|z|On the clock.|正在上班。
ladybug|Ladybird|瓢虫|ladybug|11|g|01|8-18|1|c|Seven dots. He counted them twice.|七个点，他数了两遍。
grasshopper|Grasshopper|蚱蜢|grasshopper|9|g|12|8-19|1|h|Jump, then look.|先跳，再看。
cricket|Cricket|蟋蟀|cricket|13|g|2|18-5|2|h|Plays one note, means it.|只会一个音，很认真。
mantis|Mantis|螳螂|mantis|24|g|12|8-18|2|c|Waiting for a promise to resolve.|在等一个承诺兑现。
dragonfly_red|Red darter|红蜻蜓|dragonfly_red|17|w|12|8-19|2|z|Autumn, a preview.|秋天的预览版。
dragonfly_blue|Emperor|碧伟蜓|dragonfly_blue|28|w|1|8-18|3|z|Four wings, four opinions.|四只翅膀，四种意见。
cicada|Cicada|蝉|cicada|15|t|1|7-19|2|s|Seventeen years of notes, one speech.|准备了十七年的发言。
beetle|Green beetle|绿甲虫|beetle|14|tf|12|18-6|2|c|Polishes itself.|每天给自己抛光。
stagbeetle|Stag beetle|锹甲|stagbeetle|46|t|1|19-6|3|s|Looks fierce, collects sap.|看着凶，其实在喝树汁。
beetle_gold|Gold beetle|金龟子|beetle_gold|72|t|1|20-5|4|s|Worth more than it thinks.|比自己以为的值钱。
beetle_rainbow|Jewel beetle|彩虹吉丁|beetle_rainbow|120|t|1|10-16|5|s|All channels at full.|所有通道拉满。
firefly|Firefly|萤火虫|firefly|20|wf|1|19-3|2|g|On. Off. On. It means something.|亮，灭，亮。是有意思的。
ant|Ant|蚂蚁|ant|4|gr|012|7-19|1|c|Eventually consistent.|最终一致。
spider|Spider|蜘蛛|spider|12|fr|012|18-6|2|c|A web developer.|网站开发者。
caterpillar|Caterpillar|毛毛虫|caterpillar|8|g|01|7-19|1|c|Scheduled for a major update.|已安排大版本升级。
snail|Snail|蜗牛|snail|7|gf|012|0-24|1|c|Moss asks you to put it back.|小苔请你把它放回去。
waterbug|Pond skater|水黾|waterbug|13|w|012|7-19|2|z|Does not know that water is deep.|不知道水是深的。
flea|Sand flea|沙蚤|cricket*wood>sand|10|b|12|8-20|1|h|Small, busy, salty.|小，忙，咸。
hermit|Tiny hermit|迷你寄居蟹|snail*red>orange|21|b|012|0-24|2|c|Pagu says it is not family.|帕古说不是亲戚。
snowfly|Snow midge|雪蚊|moth*wood>grey|16|gf|3|10-16|2|f|The only one awake.|唯一没睡的。
frostmoth|Frost moth|霜蛾|moth_moon*green>blue|54|lf|3|20-5|4|f|Sews at the windows at night.|夜里在窗上绣花。
lampbug|Lamp beetle|台灯虫|beetle*green>orange|19|l|012|19-5|2|s|Likes tabs. Hates darkness.|喜欢开着灯。
heisenbug|Heisenbug|海森虫|heisenbug|150|gftwb|0123|0-24|5|z|Gone as soon as you look at it. You looked.|一看它就不见了。你看了。
`

func fromTo(s string) (int, int) {
	a, b, _ := strings.Cut(s, "-")
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	return x, y
}

func setFauna() {
	for _, l := range strings.Split(strings.TrimSpace(fishTable), "\n") {
		f := strings.Split(l, "|")
		if len(f) != 13 {
			panic("fish: " + l)
		}
		price, _ := strconv.Atoi(f[4])
		rare, _ := strconv.Atoi(f[8])
		q := &Fish{Item: &Item{ID: f[0], Name: T(f[1], f[2]), Icon: f[3], Kind: "fish", Price: price, Food: 40 + price*2, Tags: []string{"fishy", "seafood"}, Note: T(f[11], f[12])}, Where: f[5], Seasons: f[6], Rare: rare, Move: f[10][0], Hard: int(f[10][1] - '0')}
		q.From, q.To = fromTo(f[7])
		a, b := fromTo(f[9])
		q.Min, q.Max = a*10, b*10
		if q.Rare == 5 || q.ID == "turtle" || q.ID == "goldfish" {
			q.Tags = nil // not for the pan
			q.Food = 0
		}
		addItem(q.Item)
		Fishes = append(Fishes, q)
	}
	for _, l := range strings.Split(strings.TrimSpace(bugTable), "\n") {
		f := strings.Split(l, "|")
		if len(f) != 12 {
			panic("bug: " + l)
		}
		price, _ := strconv.Atoi(f[4])
		rare, _ := strconv.Atoi(f[8])
		q := &Bug{Item: &Item{ID: f[0], Name: T(f[1], f[2]), Icon: f[3], Kind: "bug", Price: price, Note: T(f[10], f[11])}, Where: f[5], Seasons: f[6], Rare: rare, Fly: f[9][0]}
		q.From, q.To = fromTo(f[7])
		addItem(q.Item)
		Bugs = append(Bugs, q)
	}
}

// awake tells whether something is about at an hour of a season.
func awake(seasons string, from, to int, s Season, min int) bool {
	if !strings.ContainsRune(seasons, rune('0'+int(s))) {
		return false
	}
	h := min / 60
	if from <= to {
		return h >= from && h < to
	}
	return h >= from || h < to
}

// rareOdds: how many lots an animal gets in the draw.
var rareOdds = [6]int{0, 60, 28, 11, 4, 1}
