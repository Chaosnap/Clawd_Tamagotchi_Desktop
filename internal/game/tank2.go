package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// What the materials of the tank are like, what happens when they meet, and what he writes down about it.

type material struct {
	ID         string
	Name, Note Tx
	Ph, Dens   uint8
	Flow       uint8 // how far it runs aside in a tick
	Light      uint8 // how easily the wind takes it along
	Cond       bool
	Cols       []uint8 // its shades: the first one nearly always, the last one where a liquid meets the air
}

var stuff [mtKinds]material

// The same in short, for the simulation.
var (
	phase     [mtKinds + 4]uint8
	flows     [mtKinds + 4]uint8
	light     [mtKinds + 4]uint8
	speeds    [mtKinds + 4]uint8 // how far it falls in a tick
	conducts  [mtKinds + 4]bool
	still     [mtKinds + 4]bool // does nothing by itself
	acts      [mtKinds + 4]bool // does something to others
	sinks     [mtKinds + 4][mtKinds + 4]uint8
	rules     [mtKinds + 4][mtKinds + 4]uint8
	reactions []reaction
)

// The palette of the tank, in rows of four.
var tankShelf = [28]uint8{
	mtSand, mtEarth, mtSalt, mtSnow,
	mtWater, mtOil, mtAcid, mtLava,
	mtCoffee, mtGas, mtFire, mtSpark,
	mtWall, mtWood, mtMetal, mtGlass,
	mtIce, mtSeed, mtCrumbs, mtPowder,
	mtFirework, mtAnt, mtFish, mtGlitch,
	mtBattery, mtLamp, mtSpring, mtDrain,
}

func setTank() {
	m := func(k uint8, id, en, zh, noteEn, noteZh string, ph, dens, flow, wind uint8, cols ...uint8) *material {
		stuff[k] = material{ID: id, Name: T(en, zh), Note: T(noteEn, noteZh), Ph: ph, Dens: dens, Flow: flow, Light: wind, Cols: cols}
		return &stuff[k]
	}
	m(mtNone, "none", "Eraser", "橡皮", "Takes away.", "擦掉。", phNone, 0, 0, 0, px.Ink[1])
	m(mtEdge, "edge", "Glass", "缸壁", "", "", phSolid, 255, 0, 0, px.Grey[3])
	m(mtSand, "sand", "Sand", "沙子", "Flows, slides and piles up. Never in a hurry, never still.", "会流、会滑、会堆成小山。不着急，也闲不住。", phPowder, 95, 0, 3, px.Sand[4], px.Sand[3])
	m(mtEarth, "earth", "Earth", "泥土", "Seeds like it. Water makes mud of it.", "种子喜欢它，水一来就成泥巴。", phPowder, 85, 0, 2, px.Earth[3], px.Earth[2])
	m(mtSalt, "salt", "Salt", "盐", "Melts ice, vanishes in water.", "能化冰，进了水就不见了。", phPowder, 80, 0, 5, px.Grey[7], px.Grey[6])
	m(mtSnow, "snow", "Snow", "雪", "Falls as if it were thinking of something else.", "落下来的样子，像在想别的事。", phPowder, 20, 0, 200, px.Blue[7], px.Grey[7])
	m(mtWater, "water", "Water", "水", "Wants to go down and does not mind which way.", "只想往低处走，走哪条路都行。", phLiquid, 60, 5, 0, px.Water[2], px.Water[2], px.Water[4]).Cond = true
	m(mtOil, "oil", "Oil", "油", "Floats on water and thinks highly of itself. Burns.", "浮在水上面，自我感觉良好。能烧。", phLiquid, 40, 3, 0, px.Gold[2], px.Gold[2], px.Gold[4])
	m(mtAcid, "acid", "Acid", "酸", "Eats nearly everything. Glass bores it.", "几乎什么都吃，唯独啃不动玻璃。", phLiquid, 64, 4, 0, px.Green[5], px.Green[5], px.Green[7])
	m(mtLava, "lava", "Lava", "岩浆", "Slow, hot and convinced.", "慢、烫，而且很坚定。", phLiquid, 110, 1, 0, px.Orange[3], px.Red[4], px.Gold[4])
	m(mtCoffee, "coffee", "Coffee", "咖啡", "Good for him. For ants, not so sure.", "对他有好处。对蚂蚁就难说了。", phLiquid, 61, 5, 0, px.Wood[2], px.Wood[2], px.Wood[5])
	m(mtGas, "gas", "Gas", "气", "Rises, collects under roofs and waits for a spark.", "往上飘，攒在屋顶下，等一个火花。", phGas, 1, 0, 110, px.Mint[2], px.Mint[1])
	m(mtFire, "fire", "Fire", "火", "Short of breath. Lives on others.", "一口气撑不了多久，靠别人活着。", phGas, 1, 0, 140, px.Glow[1], px.Glow[2], px.Glow[3])
	m(mtSpark, "spark", "Spark", "电火花", "A touch of electricity. Metal and water pass it on.", "点一下就通电。金属和水会把它传下去。", phGas, 1, 0, 0, px.Glow[2], px.Glow[3])
	m(mtWall, "wall", "Bricks", "砖墙", "Stays where it is. Somebody has to.", "在哪儿就待在哪儿。总得有人这样。", phSolid, 255, 0, 0, px.Brick[2], px.Brick[1])
	m(mtWood, "wood", "Wood", "木头", "Holds everything, except a grudge against fire.", "什么都撑得住，就是怕火。", phSolid, 255, 0, 0, px.Wood[4], px.Wood[3])
	m(mtMetal, "metal", "Metal", "金属", "Conducts. Acid finds it delicious.", "能导电。酸觉得它很好吃。", phSolid, 255, 0, 0, px.Stone[4], px.Stone[3]).Cond = true
	m(mtGlass, "glass", "Glass", "玻璃", "Lets light through and acid not.", "透光，不透酸。", phSolid, 255, 0, 0, px.Sea[6], px.Sea[7])
	m(mtIce, "ice", "Ice", "冰", "Water that has made up its mind.", "下定了决心的水。", phSolid, 255, 0, 0, px.Blue[6], px.Blue[7])
	m(mtSeed, "seed", "Seeds", "种子", "Need something wet and a little ground.", "要一点湿，再要一点土。", phPowder, 70, 0, 10, px.Green[6], px.Gold[4])
	m(mtCrumbs, "crumbs", "Crumbs", "饼干屑", "What is left of a biscuit. Ants smell it from afar.", "饼干剩下的部分。蚂蚁老远就闻得到。", phPowder, 50, 0, 12, px.Gold[3], px.Wood[5])
	m(mtPowder, "powder", "Gunpowder", "火药", "Please do not. Although …", "千万别点。不过……", phPowder, 75, 0, 4, px.Grey[3], px.Purple[3])
	m(mtFirework, "firework", "Firework", "烟花", "Light it and look up.", "点着，然后抬头。", phPowder, 78, 0, 0, px.Pink[3], px.Pink[4])
	m(mtAnt, "ant", "Ant", "蚂蚁", "Walks up walls, digs through sand, loves crumbs, hates wet feet.", "会爬墙，会钻沙，爱吃饼干屑，不爱湿脚。", phLife, 70, 0, 0, px.Red[4], px.Red[3])
	m(mtFish, "fish", "Fish", "小鱼", "Wants water. Wants nothing else, really.", "想要水。别的真没什么想要的。", phLife, 62, 0, 0, px.Orange[4], px.Orange[3])
	m(mtGlitch, "glitch", "Glitch", "乱码", "Copies what it touches and puts it down somewhere else.", "碰到什么就复制什么，再随手贴到别处。", phLife, 0, 0, 0, px.Glow[8], px.Glow[5])
	m(mtBattery, "battery", "Battery", "电池", "Sends a pulse into everything that conducts, again and again.", "一下一下地，给挨着的导体送电。", phSolid, 255, 0, 0, px.Gold[4], px.Ink[1])
	m(mtLamp, "lamp", "Lamp", "灯", "Shines when current gets to it.", "有电就亮。", phSolid, 255, 0, 0, px.Wood[6], px.Wood[5]).Cond = true
	m(mtSpring, "spring", "Spring", "泉眼", "Remembers the first thing it touches and never stops giving it.", "记住第一个碰到它的东西，然后一直往外冒。", phSolid, 255, 0, 0, px.Sea[5], px.Sea[3])
	m(mtDrain, "drain", "Black hole", "黑洞", "Whatever falls in is somebody else's now.", "掉进去的，就算别人的了。", phSolid, 255, 0, 0, px.Ink[0], px.Purple[3])
	m(mtRock, "rock", "Rock", "石头", "Lava, after thinking it over.", "冷静下来的岩浆。", phHeavy, 100, 0, 0, px.Stone[2], px.Stone[1])
	m(mtMud, "mud", "Mud", "泥巴", "", "", phHeavy, 90, 0, 0, px.Earth[1], px.Earth[1])
	m(mtBrine, "brine", "Salt water", "盐水", "", "", phLiquid, 66, 5, 0, px.Water[3], px.Water[3], px.Water[5]).Cond = true
	m(mtSteam, "steam", "Steam", "蒸汽", "", "", phGas, 1, 0, 130, px.Grey[7], px.Grey[6])
	m(mtSmoke, "smoke", "Smoke", "烟", "", "", phGas, 1, 0, 150, px.Grey[3], px.Grey[2])
	m(mtEmber, "ember", "Embers", "炭火", "", "", phSolid, 255, 0, 0, px.Red[3], px.Orange[2])
	m(mtPlant, "plant", "Vine", "藤", "", "", phSolid, 255, 0, 0, px.Green[4], px.Green[3])
	m(mtFlower, "flower", "Flower", "花", "", "", phSolid, 255, 0, 0, px.Pink[3], px.Gold[4])
	m(mtConfetti, "confetti", "Confetti", "彩纸", "", "", phPowder, 18, 0, 160, px.Pink[3], px.Gold[4])
	m(mtRocket, "rocket", "Rocket", "火箭", "", "", phSolid, 0, 0, 0, px.Glow[3], px.Glow[2])
	m(mtHero, "hero", "Clawd", "小克", "", "", phSolid, 255, 0, 0, px.Crab[3], px.Crab[3]).Cond = true

	names := map[string]uint8{".": mtNone, "=": mtSame, "boom": mtBoom, "grow": mtGrow}
	for i := range stuff {
		q, k := &stuff[i], uint8(i)
		names[q.ID] = k
		phase[k], flows[k], light[k], conducts[k], speeds[k] = q.Ph, q.Flow, q.Light, q.Cond, 1
		if q.Dens > 40 && q.Ph != phLife && k != mtLava {
			speeds[k] = 3
		}
	}
	for _, k := range [...]uint8{mtNone, mtEdge, mtWall, mtWood, mtMetal, mtGlass, mtLamp, mtFlower, mtHero} {
		still[k] = true
	}
	for a := range stuff {
		for b := range stuff {
			p, o := &stuff[a], &stuff[b]
			switch {
			case p.Ph < phPowder || p.Ph == phGas:
			case o.Ph == phNone || o.Ph == phGas:
				sinks[a][b] = 255
			case o.Ph == phLiquid && p.Dens > o.Dens:
				sinks[a][b] = 118
			}
		}
	}
	ids := map[string]uint8{}
	finds = nil
	for i, r := range strings.Split(strings.TrimSpace(findText), "\n") {
		f := strings.Split(r, "|")
		var q find
		for j, s := range strings.Fields(f[1]) {
			q.Of[j] = names[s]
		}
		q.Say = T(f[2], f[3])
		finds = append(finds, q)
		ids[f[0]] = uint8(i + 1)
	}
	reactions = make([]reaction, 1)
	rules = [mtKinds + 4][mtKinds + 4]uint8{}
	for _, r := range strings.Split(strings.TrimSpace(reactionText), "\n") {
		f := strings.Fields(r)
		c := reaction{A: names[f[2]], B: names[f[3]]}
		for _, d := range f[4] {
			c.P = c.P*10 + uint32(d-'0')
		}
		if len(f) > 5 {
			c.Note = ids[f[5]]
		}
		a, b := names[f[0]], names[f[1]]
		rules[a][b] = uint8(len(reactions))
		acts[a] = true
		reactions = append(reactions, c)
	}
}

// Who meets whom, what becomes of the two, how likely it is in one tick (of 1024), and what is written down.
const reactionText = `
fire water . steam 420 douse
fire brine . salt 800 drysea
fire coffee . steam 320 aroma
fire snow . water 320 snowfire
fire ice . water 300 icefire
fire mud = wall 60 brick
fire wood = ember 34 wood
fire hero = = 40 ouch
fire oil = fire 420 oilfire
fire gas = fire 900 gasfire
fire plant = fire 120 plantfire
fire flower = fire 120 plantfire
fire seed = fire 60
fire crumbs = ember 40 toast
fire confetti = fire 240
fire powder = boom 500 boom
fire firework = rocket 260
ember water smoke steam 320 douse
ember brine smoke salt 160 drysea
ember coffee smoke steam 200 aroma
ember snow smoke water 160 snowfire
ember ice = water 40 icefire
ember wood = ember 26 wood
ember hero = = 40 ouch
ember oil = fire 200 oilfire
ember gas = fire 800 gasfire
ember plant = fire 80 plantfire
ember flower = fire 80 plantfire
ember crumbs = ember 20 toast
ember confetti = fire 200
ember mud = wall 10 brick
ember powder = boom 500 boom
ember firework = rocket 260
lava water rock steam 700 stone
lava brine rock salt 600 drysea
lava coffee rock steam 700 aroma
lava acid rock smoke 400
lava snow = water 500 snowfire
lava ice = water 150 icefire
lava sand = glass 40 glass
lava mud = wall 60 brick
lava wood = ember 90 wood
lava hero = = 120 ouch
lava plant = fire 200 plantfire
lava flower = fire 200 plantfire
lava seed = fire 100
lava crumbs = ember 100 toast
lava oil = fire 500 oilfire
lava gas = fire 800 gasfire
lava confetti = fire 300
lava powder = boom 500 boom
lava firework = rocket 300
acid metal . gas 44 acidmetal
acid wood smoke . 30 hole
acid wall smoke . 14 hole
acid rock smoke . 40 hole
acid ice water . 60
acid snow water . 100
acid sand . . 12
acid earth . . 16
acid mud . . 12
acid salt . . 30
acid powder . . 30
acid plant = . 60
acid flower = . 60
acid seed = . 60
acid crumbs = . 60
acid glass = = 6 glassproof
acid water water = 20 dilute
acid brine brine = 20 dilute
acid coffee coffee = 20 dilute
acid lamp smoke . 8 hole
acid battery smoke . 8 hole
acid hero = = 8
salt water brine brine 60 brine
salt ice brine brine 120 saltice
salt snow brine brine 120 saltice
salt brine brine = 12
salt coffee . = 30 yuck
brine ice = brine 14
snow water water = 16
snow brine . = 40
snow coffee . = 40
earth water mud . 60 mud
earth brine mud . 60 mud
earth coffee mud . 60 mud
ice water = ice 24 freeze
ice coffee = = 20 icedcoffee
steam ice water = 300 rain
steam snow water = 300 rain
steam edge water = 5 rain
steam wall water = 5 rain
steam glass water = 7 rain
steam metal water = 7 rain
crumbs coffee . = 20 dunk
crumbs water . = 3
plant water grow . 160 plant
flower water plant . 40
plant coffee flower . 300 coffeeflower
plant brine smoke = 6
`

// find is something that he has found out: what was needed, what came of it, and what he wrote down.
type find struct {
	Of  [3]uint8
	Say Tx
}

var finds []find

const (
	noteStone uint8 = iota + 1
	noteDouse
	noteRain
	noteMud
	noteBrick
	noteBrine
	noteDrysea
	noteSaltice
	noteFreeze
	noteIcefire
	noteSnowfire
	noteGlass
	noteWood
	noteOilfire
	noteGasfire
	noteBoom
	noteFuse
	noteRocket
	noteAcidmetal
	noteHole
	noteGlassproof
	noteDilute
	noteMetal
	noteWet
	noteLamp
	noteSprout
	notePlant
	noteFlower
	notePlantfire
	noteCoffeeflower
	noteAntFood
	noteAntCoffee
	noteAntWet
	noteFish
	noteFishPlant
	noteFishCoffee
	noteIcedcoffee
	noteYuck
	noteDunk
	noteToast
	noteGlitch
	noteReboot
	noteSpring
	noteDrain
	noteAroma
	noteTunnel
	noteOuch
	noteZap
)

const findText = `
stone|water lava rock|Water and lava make a stone. Each thinks the other one hardened first.|水碰上岩浆，成了石头。双方都说是对方先硬起来的。
douse|water fire steam|The fire goes out, and the water goes up.|火灭了，水也飞走了。
rain|steam wall water|Steam that meets something cold remembers that it is water.|蒸汽碰到凉的东西，想起自己本来是水。
mud|water earth mud|Mud. The oldest toy in the world.|泥巴，世上最老的玩具。
brick|mud fire wall|Mud that sits by the fire long enough becomes a wall.|泥巴在火边坐久了，就成了砖。
brine|salt water brine|The salt is gone. Only the water knows where.|盐不见了。去哪儿了，只有水知道。
drysea|brine fire salt|When a sea has boiled away, the salt stays behind to turn off the light.|海水烧干了，盐留下来负责关灯。
saltice|salt ice brine|Salt talks the ice out of it.|盐劝了几句，冰就不坚持了。
freeze|ice water ice|Cold is catching.|冷是会传染的。
icefire|fire ice water|Ice and fire: what is left is water. Nobody has won.|冰和火碰到一起，剩下的是水。没有赢家。
snowfire|fire snow water|The snow saw the fire and melted with emotion.|雪看见火，感动得化了。
glass|sand lava glass|After meeting lava, sand sees things clearly.|沙子见过岩浆以后，整个都通透了。
wood|fire wood ember|Wood burns slowly. It has many years to tell of.|木头烧得慢，它有好多年的事要讲。
oilfire|fire oil fire|Oil does not burn slowly.|油可不会慢慢烧。
gasfire|fire gas fire|Whoomp.|呼——！
boom|fire powder smoke|The label says: stand back. He stood back.|标签上写着“请后退”。他后退了。
fuse|spark powder fire|A spark is enough. It usually is.|一个火花就够了。通常都是这样。
rocket|fire firework confetti|It goes up as a plan and comes down as confetti.|上去的时候是计划，下来的时候是彩纸。
acidmetal|acid metal gas|Acid eats metal, and burps.|酸吃了金属，打了个嗝。
hole|acid wall smoke|Now there is a hole. Or rather, there is less wall.|多了一个洞。准确地说，是少了一块墙。
glassproof|acid glass glass|Nothing happens. That is why bottles are made of it.|什么也没发生。所以瓶子都用玻璃做。
dilute|acid water water|With enough water everybody calms down.|水够多，谁都能冷静下来。
metal|spark metal spark|Electricity likes to take the metal road.|电喜欢走金属铺的路。
wet|spark water spark|Water passes it on as well. Please do not bathe just now.|水也会传电。现在先别泡澡。
lamp|spark lamp lamp|He said: light, please. And there was a lamp.|他说：来点光吧。灯就亮了。
sprout|seed mud plant|It only wanted to be wet, and to be left in peace.|它只想要一点水，和一点清静。
plant|plant water plant|It drinks through a straw that it has grown itself.|它用自己长出来的吸管喝水。
flower|plant none flower|A flower! It had been planning this all along.|开花了！原来它早就计划好了。
plantfire|fire plant fire|Everything that it had grown, gone in a moment. The seeds are not impressed.|长了那么久，一下就没了。种子倒是不慌。
coffeeflower|plant coffee flower|With coffee it blossoms at once. Who doesn't.|一喝咖啡就开花。谁不是呢。
antfood|ant crumbs ant|One ant finds a crumb. A moment later everybody has heard of it.|一只蚂蚁找到了饼干屑，转眼大家都听说了。
antcoffee|ant coffee ant|An ant that has had coffee wants to rearrange the world.|喝了咖啡的蚂蚁，想把世界重新整理一遍。
antwet|ant water ant|It can swim. It would just rather not.|它会游泳，只是不太情愿。
fish|fish water fish|Home.|到家了。
fishplant|fish plant fish|Salad.|沙拉。
fishcoffee|fish coffee fish|The fish is awake now. From end to end.|鱼醒了，从头到尾都醒了。
icedcoffee|ice coffee coffee|Iced coffee. Somebody had to discover it.|冰咖啡。总得有人先发现它。
yuck|salt coffee coffee|Salt in coffee. Written down so that nobody has to try it again.|咖啡加盐。记下来，免得有人再试一次。
dunk|crumbs coffee none|Dunked one second too long.|饼干多泡了一秒。
toast|fire crumbs ember|First it is toast, then it is coal. There is not much time in between.|先是烤面包，后是炭。中间那一段很短。
glitch|glitch sand water|It copies one thing and pastes another.|碰一下是复制，再碰一下是粘贴。
reboot|spark glitch confetti|Have you tried switching it off and on again? It helped.|“关掉再打开试试？”还真管用。
spring|spring water water|It remembers the first thing it ever touched, and talks of nothing else.|它记住了碰到的第一样东西，从此只说这一件事。
drain|drain sand none|Everything can go in. Nobody has written back yet.|什么都进得去。还没有谁写信回来。
aroma|fire coffee steam|The whole tank smells of morning.|整个缸里都是早上的味道。
tunnel|hero drain spring|In at the black hole, out at the spring. He does not want to talk about the part in between.|从黑洞进去，从泉眼出来。中间那段他不想多说。
ouch|hero lava fire|Hot. He has checked it himself.|烫。他亲自确认过了。
zap|hero spark lamp|His hair stood on end. He has no hair.|他的头发都竖起来了。他没有头发。
`
