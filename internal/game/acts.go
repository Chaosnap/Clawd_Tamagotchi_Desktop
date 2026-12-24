package game

import (
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// use is what can be done with a thing.
type use struct {
	Hint Tx
	Do   func(s *S, t *Thing)
	Name func(w *World, t *Thing) string // a hint that depends on how things are
}

var uses map[string]*use

func (w *World) hintOf(t *Thing) string {
	u := uses[t.Use]
	if u.Name != nil {
		return u.Name(w, t)
	}
	return u.Hint.String()
}

// act begins to use what is near.
func (w *World) act(t *target) {
	q := *t
	w.run(&w.hero.Actor, true, func(s *S) { w.actNow(s, &q) })
}

func (w *World) actNow(s *S, t *target) {
	switch {
	case t.out:
		s.Depart()
	case t.rail != nil:
		s.Climb(t.rail, t.up)
	case t.folk != nil:
		w.chat(s, t.folk)
	case t.pet != nil:
		w.care(s, t.pet)
	case t.bit != nil:
		w.catch(s, t.bit)
	case t.drop > 0:
		w.pickUp(s, t.x, t.y)
	case t.plot != nil:
		w.tend(s, t.plot[0], t.plot[1])
	case t.water:
		w.atWater(s, t.x, t.y)
	case t.thing != nil:
		if u := uses[t.thing.Use]; u != nil {
			w.Count["use:"+t.thing.Use]++
			u.Do(s, t.thing)
		}
	}
}

// ---- helpers of the scripts

// seat puts him on a thing; the function it gives lets him get up.
func (w *World) seat(s *S, t *Thing) func() {
	a := s.A
	x, y, d := a.X, a.Y, a.Dir
	q := t.S.Seat
	if len(q) != 2 {
		return func() {}
	}
	sx := q[0]
	if t.Flip {
		sx = -sx
	}
	a.X, a.Dir = (t.X+sx)<<8+128, Front
	if q[1] > 0 { // he stands before it
		a.Y = (t.Y+q[1])<<8 + 128
	} else {
		a.Y, a.Z = (t.Y+1)<<8+128, 1-q[1]+t.Lift
	}
	return func() { a.X, a.Y, a.Z, a.Dir = x, y, 0, d }
}

// spend lets him do something for a while; f runs every so many ticks. When the player steers it goes on until he walks away.
func (s *S) spend(verb, clip string, ticks, every int, f func(i int)) {
	a := s.A
	if verb != "" {
		a.tell(verb)
	}
	a.set = clip
	for i := 1; ticks < 0 && s.W.steered() || i*every <= abs(ticks); i++ {
		s.Wait(every)
		if f != nil {
			f(i)
		}
		if a.set == "" {
			a.set = clip
		}
	}
	a.set = ""
}

// buff gives him something for a while: quick luck warm cool bright calm strong.
func (w *World) buff(name string) {
	n := 40
	if w.Clock.Own {
		n = 300
	}
	w.Flags[name] = int(w.Clock.Age) + n
	if t := buffNames[name]; t.En != "" {
		w.g.Toast("", t.String())
	}
}

func (w *World) has(buff string) bool { return w.Flags[buff] > int(w.Clock.Age) }

var buffNames = map[string]Tx{"quick": T("Quick on his feet", "脚下生风"), "luck": T("Lucky today", "手气正好"), "warm": T("Warm inside", "心里暖暖的"), "cool": T("Pleasantly cool", "清清爽爽"), "bright": T("Full of ideas", "灵感来了"), "calm": T("Very calm", "心平气和"), "strong": T("Strong claws", "爪子有力气")}

// wearing changes what he wears until the function is called; what he owns stays as it is.
func (w *World) wearing(id string) func() {
	l := LookOf(id)
	if l == nil {
		return func() {}
	}
	o := l.Outfit
	if o.Skin == "" {
		o.Skin = w.Wear.Skin
	}
	w.hero.robe = &o
	return func() { w.hero.robe = nil }
}

// eat takes something out of the bag and eats or drinks it.
func (w *World) eat(s *S, id string) {
	i := Items[id]
	if i == nil || i.Food <= 0 || w.count(id) == 0 {
		return
	}
	q := 0
	for _, k := range w.Bag {
		if k.ID == id {
			q = max(q, k.Q)
		}
	}
	w.take(id, 1)
	h := w.hero
	h.Dir = Front
	h.hold, h.holdT = id, 60
	clip, verb := "eat", "eat"
	if i.Kind == "drink" {
		clip, verb = "drink", "drink"
	} else if w.Food < 150 {
		clip = "gobble"
	}
	s.Wait(34)
	h.holdT = 0
	h.food = id
	s.spend(verb, clip, 120, 30, nil)
	h.food = ""
	w.feel(i.Food*(10+q)/10, 0, 10+8*q)
	if d := dishByID[id]; d != nil {
		w.buff(d.Buff)
		if d.Buff == "quick" && i.Kind == "drink" {
			w.feel(0, 60, 0)
		}
	}
	w.stat("eaten")
	switch {
	case id == "burnt":
		s.Do("yuck")
	case id == "chili" || i.Has("hot"):
		s.Do("hot")
	case i.Has("cold"):
		s.Do("cold")
	case w.Food > 960:
		s.Do("sleepy")
	case q >= 4 || w.rnd.P(30):
		s.Do(One(w.rnd, []string{"happy", "relief", "melt", "thumbs"}))
	}
	h.set = ""
}

// said gives a line of a list that was not said the last time.
func (w *World) said(key string, l []Tx) Tx {
	n := w.Count["say:"+key]
	w.Count["say:"+key] = n + 1
	k := (n*7 + w.Seed) % len(l)
	if len(l)%7 == 0 {
		k = (n + w.Seed) % len(l)
	}
	return l[(k%len(l)+len(l))%len(l)]
}

// thinks lets words float over his head without stopping anything.
func (w *World) thinks(t Tx) {
	h := w.hero
	h.bubble = strings.ReplaceAll(t.String(), "@", w.Name)
	h.bubbleT = 90 + len([]rune(h.bubble))*pick(3, 7)
	h.labelT = 0
}

// ---- the table

func setUses() {
	uses = map[string]*use{
		"door": {T("Go in", "进去"), func(s *S, t *Thing) { s.W.openDoor(t); s.Wait(2) }, doorHint},
		"mail": {T("Letter box", "信箱"), func(s *S, t *Thing) { s.W.readMail(s) }, func(w *World, t *Thing) string {
			if n := w.unread(); n > 0 {
				return pick("Read the mail (", "看信（") + num(n) + pick(")", "封）")
			}
			return pick("Letter box", "信箱")
		}},
		"sit":       {T("Sit down", "坐下"), sitDown, nil},
		"seat":      {T("Sit down", "坐下"), sitDown, nil},
		"bed":       {T("Lie down", "躺下"), goToBed, nil},
		"swing":     {T("Swing", "荡秋千"), swinging, nil},
		"hive":      {T("Bee hive", "蜂箱"), beeHive, nil},
		"rock":      {T("Break the rock", "敲石头"), breakRock, nil},
		"well":      {T("Well", "水井"), wishWell, nil},
		"bin":       {T("Shipping crate", "出货箱"), func(s *S, t *Thing) { s.open(newCrate(s.W.g)) }, nil},
		"compost":   {T("Compost heap", "堆肥箱"), composting, nil},
		"seedmaker": {T("Seed maker", "种子机"), seedMaking, nil},
		"farmboard": {T("Plans for the farm", "牧场规划"), func(s *S, t *Thing) { s.open(newShop(s.W.g, "farm")) }, nil},
		"trough":    {T("Fill the trough", "添草料"), fillTrough, nil},
		"stall":     {T("Night stall", "夜宵摊"), nightStall, nil},
		"fountain":  {T("Fountain", "喷泉"), atFountain, nil},
		"notice":    {T("Notice board", "公告栏"), func(s *S, t *Thing) { s.open(newNotice(s.W.g)) }, nil},
		"market":    {T("Market stall", "集市摊位"), func(s *S, t *Thing) { s.open(newShop(s.W.g, "market")) }, nil},
		"shop":      {T("Buy something", "买东西"), func(s *S, t *Thing) { s.open(newShop(s.W.g, t.Arg)) }, nil},
		"wish":      {T("Wishing tree", "许愿树"), wishTree, nil},
		"camp":      {T("Tent", "帐篷"), inTent, nil},
		"fire":      {T("Sit by the fire", "烤火"), byTheFire, nil},
		"stars":     {T("Look at the stars", "看星星"), stargazing, nil},
		"scope":     {T("Look through the telescope", "看望远镜"), stargazing, nil},
		"boat":      {T("Go out in the boat", "划船"), boatTrip, nil},
		"sunbathe":  {T("Lie in the sun", "晒太阳"), sunBath, nil},
		"shake":     {T("Shake the tree", "摇一摇树"), shakeTree, treeHint},
		"tree":      {T("Pick fruit", "摘果子"), pickFruit, nil},
		"read":      {T("Read", "看书"), readBook, nil},
		"code":      {T("Write code", "写代码"), writeCode, nil},
		"craft":     {T("Make something", "做手工"), func(s *S, t *Thing) { s.open(newCraft(s.W.g)) }, nil},
		"wardrobe":  {T("Get dressed", "换衣服"), dressUp, nil},
		"mirror":    {T("Look in the mirror", "照镜子"), atMirror, nil},
		"write":     {T("Write in the diary", "写日记"), writeDiary, nil},
		"chest":     {T("Arrange the room", "布置房间"), func(s *S, t *Thing) { s.open(newComputer(s.W.g, "arrange")) }, nil},
		"toilet":    {T("Sit down for a moment", "坐一会儿"), onToilet, nil},
		"washer":    {T("Do the laundry", "洗衣服"), laundry, nil},
		"toy":       {T("Play with it", "玩一玩"), playToy, nil},
		"rack":      {T("Look after the servers", "看看机柜"), serverRack, nil},
		"music":     {T("Put on music", "放音乐"), putMusic, nil},
		"fridge":    {T("Look into the fridge", "翻冰箱"), openFridge, nil},
		"calendar":  {T("Calendar", "日历"), func(s *S, t *Thing) { s.open(newComputer(s.W.g, "calendar")) }, nil},
		"tea":       {T("Make tea", "泡茶"), makeTea, nil},
		"coffee":    {T("Make coffee", "冲咖啡"), makeCoffee, nil},
		"cake":      {T("Have a slice", "吃一块"), sliceOfCake, nil},
		"xmas":      {T("Look under the tree", "看看树下"), underTree, nil},
		"bath":      {T("Take a bath", "泡澡"), takeBath, nil},
		"cook":      {T("Cook", "做饭"), cookSomething, nil},
		"lamp": {T("Light", "灯"), switchLamp, func(w *World, t *Thing) string {
			return pick("Switch ", "开关") + pick2(t.Piece == nil || t.Piece.Off)
		}},
		"tv":       {T("Watch television", "看电视"), watchTV, nil},
		"piano":    {T("Play the piano", "弹钢琴"), playPiano, nil},
		"drums":    {T("Play the drums", "打鼓"), playDrums, nil},
		"wash":     {T("Wash up", "洗洗爪子"), washUp, nil},
		"arcade":   {T("Play", "玩一局"), atArcade, func(w *World, t *Thing) string { return pick("Play: ", "玩：") + gameName(arcadeGame(t)) }},
		"claw":     {T("Claw machine (5 coins)", "抓娃娃（5 枚钱币）"), clawMachine, nil},
		"chess":    {T("Play chess", "下棋"), playChess, nil},
		"darts":    {T("Throw darts", "扔飞镖"), throwDarts, nil},
		"tank":     {T("Watch the fish", "看鱼"), watchFish, nil},
		"hug":      {T("Hug it", "抱一抱"), hugDoll, nil},
		"clock":    {T("What time is it?", "看看时间"), readClock, nil},
		"paint":    {T("Paint a picture", "画画"), paintPicture, nil},
		"feast":    {T("Join in", "参加活动"), func(s *S, t *Thing) { s.W.joinFeast(s) }, func(w *World, t *Thing) string { return w.feastHint() }},
		"stocking": {T("Look into the stocking", "看看袜子里有什么"), emptyStocking, nil},
		"parcel":   {T("Open the parcel", "拆包裹"), openParcel, nil},
		"plane":    {T("Unfold it", "拆开看看"), unfoldPlane, nil},
		"bow":      {T("Have a look", "看看有什么"), digBow, nil},
		"vending":  {T("A drink, 3 coins", "买瓶喝的，3 枚钱币"), useVending, nil},
		"gauge":    {T("Read it", "看看读数"), readGauge, nil},
		"laws": {T("Sit down", "坐下"), lawBench, func(w *World, t *Thing) string {
			if w.Flags["ending"] == 0 {
				return pick("Sit down", "坐下")
			}
			return pick("Laws of nature", "自然定律")
		}},
		"round": {T("The round door", "圆门"), roundDoor, nil},
		"view":  {T("Enjoy the view", "看风景"), enjoyView, nil},
	}
}

func doorHint(w *World, t *Thing) string {
	if t.Arg == "mine" {
		return pick("Go down into the mine", "下矿洞")
	}
	if p := w.places[t.Arg]; p != nil {
		return p.Name.String()
	}
	return pick("Go in", "进去")
}

// open shows a screen and waits until it is closed.
func (s *S) open(q Screen) {
	if !s.W.steered() || q == nil {
		return
	}
	s.W.g.Push(q)
	s.W.g.Sound("tab")
	s.Wait(2)
}

// ---- sitting and lying

var sitThoughts = []Tx{T("This is a good place to have a thought. It has not arrived yet.", "这儿适合想点事情，只是想法还没到。"), T("Sitting: like standing, but finished.", "坐着就是：站着，但是完成了。"), T("If I sit still the world does the moving.", "我坐着不动，世界自己会动。"), T("I could get up. The option is there.", "我可以起来，选项一直都在。"), T("The wind is reading the leaves out loud.", "风在把树叶一片片念出来。"),
	T("Nothing to do. It is going very well.", "没事可做，进展非常顺利。"), T("I counted my legs again. Still four.", "又数了一遍腿，还是四条。"), T("A cloud went past. We nodded.", "飘过一朵云，我们互相点了点头。"), T("Today has a nice weight.", "今天的分量刚刚好。")}

func sitDown(s *S, t *Thing) {
	w := s.W
	defer w.seat(s, t)()
	h := w.hero
	h.tell("sit")
	r := w.rnd
	for i := 0; ; i++ {
		night := w.g.view.Dark > 170 && !w.here.Inside()
		switch k := r.N(12); {
		case i == 0 || k < 4:
			h.set = "sit"
		case k < 6 && night:
			h.set = "stargaze"
			h.tell("stars")
		case k < 6:
			h.set = "sitdrink"
			h.tell("drink")
		case k == 6:
			h.set = "read"
			h.tell("read")
		case k == 7 && w.Rest < 600:
			h.set = "nap"
			h.tell("nap")
		case k == 8 && w.steered():
			w.thinks(w.said("sit", sitThoughts))
		case k == 9 && w.Fun > 500:
			h.set = "guitar"
			h.tell("guitar")
		default:
			h.set = "sit"
		}
		for range 5 {
			s.Wait(60)
			w.feel(0, 1, 1)
		}
		if !w.steered() && i >= 2 {
			return
		}
	}
}

func goToBed(s *S, t *Thing) {
	w := s.W
	min := w.Clock.Min()
	night := min > 1200 || min < 330
	if w.steered() && !night && w.Rest > 820 {
		s.Say("hero", w.said("notired", []Tx{T("Not tired. The bed says it can wait. It has all day.", "不困。床说没关系，它一整天都有空。"), T("If I lie down now I will only look at the ceiling. It is a nice ceiling, but still.", "现在躺下也只是看天花板。天花板挺好看的，不过算了。")}))
		return
	}
	defer w.wearing("pajama")()
	defer w.seat(s, t)()
	h := w.hero
	alone := !w.steered()
	// Alone he gets up once in the night: a snack, the stars, a look into the fridge. Where a day has only 24 minutes he mostly sleeps through.
	wake := w.rnd.In(200, 420)
	if w.Clock.Own {
		if wake = 1 << 30; w.rnd.P(35) {
			wake = w.rnd.In(130, 260)
		}
	}
	if alone && min > 1080 {
		night = true
	}
	wakeUp := w.rnd.N(90) // minutes after six
	h.quilt = 5
	if len(t.S.Seat) == 2 && t.S.Seat[1] > -8 { // no blanket on a mat
		h.quilt = 2
	}
	h.set = "bed"
	h.tell("sleep")
	w.g.Sound("cloth")
	w.stat("slept")
	for i := 1; ; i++ {
		s.Wait(60)
		w.Rest = min2(1000, w.Rest+2)
		if i%16 == 0 {
			w.noise(&h.Actor, "snore")
		}
		if i%40 == 12 {
			h.sign, h.signT = "zzz", 80
		}
		if i%34 == 20 && w.rnd.P(50) {
			w.thinks(w.said("dream", dreams))
		}
		min := w.Clock.Min()
		up := min >= 360 && min < 1200
		if w.steered() {
			if w.Rest >= 1000 && up {
				break
			}
			continue
		}
		if up && w.Rest > 700 && (min >= 360+wakeUp || !night) || !night && w.Rest >= 1000 {
			break
		}
		if night && i > wake && w.Rest > 600 {
			if w.mind.last != nil && w.Clock.Own { // and soon back to bed
				w.mind.last["bed"] = w.T - 330*60
			}
			break
		}
	}
	h.quilt = 0
	h.set = "wake"
	s.Wait(68)
	h.set = ""
	if w.steered() {
		w.thinks(w.said("wake", []Tx{T("Good morning. All systems: soft.", "早上好。所有系统：软绵绵。"), T("I slept like a log file.", "睡得像一份日志。"), T("New day. No errors yet.", "新的一天，暂时没有报错。"), T("I dreamt I was awake. Very realistic.", "我梦见自己醒着，非常逼真。")}))
	}
}

func min2(a, b int) int { return min(a, b) }

var dreams = []Tx{T("...one more pancake...", "……再来一张松饼……"), T("...no, you merge first...", "……不不，你先合并……"), T("...the sea is in the kitchen...", "……海怎么在厨房里……"), T("...who put a door on the moon...", "……谁在月亮上装了扇门……"), T("...it works... it works...", "……跑通了……跑通了……"), T("...eight legs... how do you choose...", "……八条腿……该先迈哪条……"), T("...soft kitty... hard disk...", "……软软的猫……硬硬的盘……")}

func inTent(s *S, t *Thing) {
	w := s.W
	if w.here == w.land {
		w.visit("campfire")
		s.Wait(2)
		return
	}
	a := s.A
	defer func() { a.Unseen = false }()
	s.Do("yawn")
	a.Unseen = true
	w.g.Sound("cloth")
	for i := 1; i < 20 || w.steered() && i < 600; i++ {
		s.Wait(60)
		w.feel(0, 3, 0)
		if i%4 == 0 {
			w.spit(fZ, t.X+4, t.Y, 22, 40, 0, 60, 0, 90, px.Grey[7], 0)
		}
		if i%20 == 3 {
			w.g.Sound("snore")
		}
		if w.Rest >= 1000 {
			break
		}
	}
}

func byTheFire(s *S, t *Thing) {
	w := s.W
	if w.here == w.land && t.Y < 1100 { // the camp in the forest is seen from the side
		w.visit("campfire")
		s.Wait(2)
		return
	}
	h := w.hero
	s.FaceTo(t.X, t.Y)
	if w.steered() {
		type food struct{ from, to string }
		var l []string
		var give []food
		for _, f := range []food{{"sweetpotato", "bakedpotato"}, {"corn", "popcorn"}, {"mushroom_brown", "skewer"}, {"mushroom", "skewer"}, {"trout", "grilledfish"}, {"perch", "grilledfish"}, {"minnow", "grilledfish"}, {"chestnut", "ricecake"}} {
			if w.count(f.from) > 0 && len(l) < 3 {
				l = append(l, pick("Roast: ", "烤")+nameOf(f.from))
				give = append(give, f)
			}
		}
		l = append(l, pick("Just sit", "坐着就好"))
		if len(l) > 1 {
			if k := s.Ask("hero", pick("A fire. It would be rude not to roast something.", "有火。不烤点什么有点失礼。"), l...); k < len(give) {
				f := give[k]
				s.Hush()
				if w.take(f.from, 1) {
					h.food = f.from
					s.spend("fire", "hold", 200, 50, func(i int) { w.spit(fSmoke, t.X, t.Y, 14, 0, 0, 50, 0, 40, px.Grey[5], 0) })
					h.food = ""
					w.give(f.to, 1, min(5, 1+w.rank(Cooking)/3))
					w.train(Cooking, 2)
				}
				return
			}
			s.Hush()
		}
	}
	h.tell("fire")
	h.set = "sit"
	w.buff("warm")
	for i := 1; ; i++ {
		s.Wait(60)
		w.feel(0, 2, 2)
		if i%9 == 0 {
			h.set = One(w.rnd, []string{"sit", "sit", "guitar", "sitdrink", "nap", "sing", "stargaze"})
		}
		if i%23 == 0 && w.steered() {
			w.thinks(w.said("fire", []Tx{T("Fire is a television with one very good channel.", "火是只有一个频道的电视，但那个频道很好看。"), T("It crackles in no language I know.", "它噼里啪啦说的不是我会的语言。"), T("Once upon a time there was a bug. It was fixed. The end.", "从前有一只虫，后来修好了。完。"), T("Sparks go up. Nobody has ever asked them where.", "火星往上飘，从来没人问过它们去哪儿。")}))
		}
		if !w.steered() && i > 24 {
			return
		}
	}
}

func sunBath(s *S, t *Thing) {
	w := s.W
	if w.g.view.Dark > 120 || w.wetNow() {
		s.Say("hero", T("The sun is not in. I could lie in the moon, but that is a different tan.", "太阳不在。也可以晒月亮，不过晒出来的颜色不一样。"))
		return
	}
	defer w.wearing("beach")()
	a := s.A
	x, y := a.X, a.Y
	defer func() { a.X, a.Y = x, y }()
	a.X, a.Y = t.X<<8+128, (t.Y+1)<<8+128
	a.Dir = Front
	s.spend("sun", "nap", -1200, 60, func(i int) {
		w.feel(0, 2, 3)
		if i == 90 && w.steered() {
			w.thinks(T("Medium rare. Turning over.", "五分熟，翻个面。"))
		}
	})
}

func enjoyView(s *S, t *Thing) {
	s.A.Dir = Away
	s.spend("sit", "backidle", -600, 60, func(i int) { s.W.feel(0, 1, 2) })
}

// ---- the house

func switchLamp(s *S, t *Thing) {
	s.Do("reach")
	if s.W.dark { // it was the fuse
		s.W.dark = false
		s.W.g.Sound("tick")
		s.Do("idea")
		s.W.thinks(T("Back again. I had begun to get on with the dark.", "又亮了。我刚跟黑暗混熟。"))
		return
	}
	if t.Piece != nil {
		t.Piece.Off = !t.Piece.Off
	}
	s.W.g.Sound("tick")
}

func takeBath(s *S, t *Thing) {
	w := s.W
	defer w.seat(s, t)()
	h := w.hero
	h.robe = &Outfit{Skin: w.Wear.Skin, Hat: "duckhat"}
	if !px.Has("h_duckhat") {
		h.robe.Hat = ""
	}
	defer func() { h.robe = nil }()
	h.quilt = 6
	w.g.Sound("splash")
	w.stat("bath")
	s.spend("bath", "bath", -900, 60, func(i int) {
		w.feel(0, 3, 4)
		if i%5 == 0 {
			w.fly(&h.Actor, "bubble")
		}
		if i%7 == 3 {
			h.set = One(w.rnd, []string{"bath", "scrub", "bath", "sing"})
		}
		if i == 22 && w.steered() {
			w.thinks(w.said("bath", []Tx{T("Crab in warm water. I know how it looks.", "热水里的螃蟹。我知道这看起来像什么。"), T("The duck and I agreed on a meeting. This is it.", "我和小黄鸭约了个会，就是现在这个。"), T("All my best ideas are waterproof.", "我最好的主意都防水。")}))
		}
	})
	h.quilt = 0
	h.robe = nil
	w.fly(&h.Actor, "stars")
}

func onToilet(s *S, t *Thing) {
	w := s.W
	defer w.seat(s, t)()
	s.spend("think", "phone", 200, 50, nil)
	w.g.Sound("flush")
	w.feel(0, 0, 10)
	if w.steered() {
		w.thinks(w.said("toilet", []Tx{T("Released to production.", "已发布到生产环境。"), T("The best thinking room in the house. Good acoustics.", "全家最适合思考的房间，回声也好。"), T("Garbage collection complete.", "垃圾回收完成。")}))
	}
}

func washUp(s *S, t *Thing) {
	w := s.W
	s.FaceTo(t.X, t.Y-20)
	s.A.Dir = Front
	s.spend("wash", "wash", 180, 60, func(i int) { w.g.Sound("pour") })
	w.feel(0, 0, 12)
	if w.day("wash") == 1 {
		w.gain(1)
	}
}

func laundry(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Front
	s.Do("give")
	for i := range 6 {
		t.Shake = 40
		w.g.Sound("shutter")
		w.spit(fRing, t.X+w.rnd.In(-6, 6), t.Y, 24, 0, 0, 60, 0, 40, px.Water[5], 0)
		s.Wait(40)
		_ = i
	}
	w.feel(0, 0, 14)
	w.thinks(w.said("laundry", []Tx{T("Two socks went in. Three came out. I will not ask.", "放进去两只袜子，出来三只。我不问。"), T("Watching the drum turn. This is my kind of series.", "看着滚筒转，这是我喜欢的连续剧。"), T("Everything is orange now. It was the scarf. It was me.", "全都变橘了。是围巾的错。好吧，是我掉色。")}))
}

func hugDoll(s *S, t *Thing) {
	s.Loop("hug", 140)
	s.W.feel(0, 2, 24)
	s.W.fly(s.A, "heart")
	if t.Piece == nil {
		return
	}
	for i := range plushies {
		if p := &plushies[i]; t.Piece.ID == "plush_"+p.ID && s.W.day("hug:"+p.ID) == 1 {
			s.W.thinks(p.Note)
		}
	}
}

func readClock(s *S, t *Thing) {
	w := s.W
	m := w.Clock.Min()
	c := clockText(m)
	l := T(c+". Give or take.", "现在是 "+c+"，大概。")
	switch h := m / 60; {
	case h < 5:
		l = T(c+". Even the clock whispers.", c+"。连钟都在小声走。")
	case h < 9:
		l = T(c+". Early. The day still has its wrapping on.", c+"。还早，今天的包装还没拆。")
	case h == 12:
		l = T(c+". Lunch o'clock.", c+"。午饭点整。")
	case h > 21:
		l = T(c+". Late. The good kind.", c+"。晚了，是舒服的那种晚。")
	}
	s.Say("hero", l)
}

func atMirror(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Front
	s.Loop("mirror", 110)
	w.feel(0, 0, 8)
	if w.steered() && w.day("mirror")%3 == 1 {
		s.Say("hero", w.said("mirror", []Tx{T("Still orange. Good.", "还是橘色的，很好。"), T("He waves when I wave. Good reflexes.", "我挥手他也挥手，反应真快。"), T("My better half. Same half.", "我的另一半，还是同一半。"), T("Objects in the mirror are exactly as square as they appear.", "镜中物体和看上去一样方。")}))
	}
}

func dressUp(s *S, t *Thing) {
	w := s.W
	if w.steered() {
		s.open(newComputer(w.g, "wardrobe"))
		return
	}
	var l []string
	for _, k := range Looks {
		if w.Looks[k.ID] {
			l = append(l, k.ID)
		}
	}
	s.Do("dress")
	if len(l) > 0 {
		w.putOn(One(w.rnd, l))
	}
}

// putOn dresses him; the colour of his shell stays if the outfit does not bring one.
func (w *World) putOn(id string) {
	l := LookOf(id)
	if l == nil {
		return
	}
	o := l.Outfit
	if o.Skin == "" && skinPrice(w.Wear.Skin) >= 0 {
		o.Skin = w.Wear.Skin
	}
	w.Wear, w.Look = o, id
}

func skinPrice(id string) int {
	if s := skinByID[id]; s != nil {
		return s.Price
	}
	return 0
}

func readBook(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Front
	s.spend("read", "read", 260, 65, func(i int) { w.feel(0, -1, 4) })
	w.gain(1)
	if !w.steered() {
		return
	}
	n := w.day("read")
	if n == 1 && w.rnd.P(45) { // a recipe falls out
		var l []*Dish
		for _, d := range Dishes {
			if _, ok := w.Recipes[d.ID]; !ok {
				l = append(l, d)
			}
		}
		if len(l) > 0 {
			d := One(w.rnd, l)
			w.learn(d.ID)
			w.g.Sound("fanfare")
			w.g.Toast(d.ID, pick("Recipe found: ", "书里夹着菜谱：")+d.Name.String())
			return
		}
	}
	s.Say("hero", w.said("books", books))
}

var books = []Tx{
	T("“Teach Yourself Crab”. Chapter one: sideways. Chapter two: see chapter one.", "《螃蟹入门》。第一章：横着走。第二章：见第一章。"), T("“The Old Crab and the C”. He goes far out and compiles nothing for eighty-four days.", "《老蟹与 C》。他独自出海，八十四天没编译出一个东西。"), T("“A Brief History of Time Zones”. It ends an hour earlier than expected.", "《时区简史》。比预计早一个小时结束。"),
	T("“War and Peace and Merge”. Very long. Both sides kept their changes.", "《战争与合并》。特别长，两边的修改都保留了。"), T("“Crossbreeding for Beginners”: sunflower beside blueberry, and wait. The next page is missing.", "《杂交入门》：向日葵挨着蓝莓种，然后等。下一页不见了。"), T("“Fish of the Night”: the Elder rises between four and seven, when the lake is still asleep.", "《夜里的鱼》：湖长老在四点到七点之间浮上来，那时湖还没醒。"),
	T("“Weather for Everyone”. Every page says: look out of the window.", "《人人都懂的天气》。每一页都写着：看窗外。"), T("“Soup: A Memoir”. I cried a little. It was the leek.", "《汤的回忆录》。我哭了一点，是大葱的缘故。"), T("“The Round Door”. All pages are blank, but warm.", "《圆门》。每一页都是空白的，但是温的。"),
	T("“Animal Care”: stroke once a day, feed once a day, never explain recursion to a duck.", "《动物照料》：每天摸一次，每天喂一次，绝对不要跟鸭子解释递归。"), T("“How to Win Friends and Influence Pigeons”. Pip has scribbled over the title.", "《如何赢得鸽子与影响他人》。书名被皮皮划掉改过。"), T("“Silent Spring Cleaning”. One line is underlined: the dust was here first.", "《寂静的大扫除》。有一句划了线：灰尘比你先来。"),
	T("“Manual of the Oven”. Preheat. That is a verb and a promise.", "《烤箱手册》。预热。这既是动词，也是承诺。"),
}

func writeCode(s *S, t *Thing) {
	w := s.W
	k := 0
	if w.steered() {
		k = s.Ask("hero", pick("The screens are on. What now?", "屏幕亮着。做点什么？"), pick("Write code (earns coins)", "写代码（赚点钱）"), pick("Hunt bugs", "捉虫"), pick("Never mind", "算了"))
		s.Hush()
	}
	switch k {
	case 1:
		w.playGame("bugs")
		s.Wait(2)
		return
	case 2:
		return
	}
	if w.Rest < 120 && w.steered() {
		s.Say("hero", T("My eyes are two exclamation marks. Sleep first.", "我的眼睛已经是两个感叹号了，先睡觉。"))
		return
	}
	defer w.seat(s, t)()
	h := w.hero
	h.Dir = Front
	h.tell("code")
	n := 0
	for i := 1; i <= 8 || w.steered(); i++ {
		h.set = One(w.rnd, []string{"type", "type", "typehard", "debug"})
		s.Wait(150)
		if w.Rest < 80 {
			break
		}
		w.feel(-1, -6, -1)
		n++
		if n%4 == 0 { // something is finished
			c := 5 + w.rank(Coding)*2
			if w.has("bright") {
				c = c * 3 / 2
			}
			w.earn(c)
			w.train(Coding, 4)
			h.set = "idea"
			h.sign, h.signT = "bulb", 60
			s.Wait(60)
			if w.steered() && w.rnd.P(40) {
				w.thinks(w.said("code", codeLines))
			}
		}
	}
	h.set = ""
}

var codeLines = []Tx{T("It works. I will not touch it again.", "跑通了。我不会再碰它了。"), T("Fixed. Created two more. Net: a family.", "修好一个，多出两个。总的来说：一家子。"), T("The comment says: do not remove. It does not say why.", "注释写着：不要删。没写为什么。"), T("Three hours for one character. It was a good character.", "三个小时改了一个字符。是个好字符。"), T("It compiled the first time. I am suspicious.", "一次就编译通过，我很怀疑。"), T("Renamed ‘temp’ to ‘temp2’. Progress.", "把 temp 改名叫 temp2。有进步。"), T("Deleted forty lines. Everything still works. Best day.", "删了四十行，一切照常。美好的一天。")}

func serverRack(s *S, t *Thing) {
	w := s.W
	s.FaceTo(t.X, t.Y)
	s.spend("rack", "inspect", 220, 55, nil)
	w.g.Sound("clink")
	w.train(Coding, 1)
	w.feel(0, -2, 6)
	if w.steered() {
		w.thinks(w.said("rack", []Tx{T("Blue cable: important. Red cable: also important. All right.", "蓝线：重要。红线：也重要。好的。"), T("It hums. I hum. We are in the same key.", "它嗡嗡，我也嗡嗡，我们同一个调。"), T("Uptime: longer than me.", "运行时间：比我还久。"), T("Moved one box to the left. Performance is up. Morale, too.", "把一台机器往左挪了一格，性能提升，士气也提升。")}))
	}
}

func openFridge(s *S, t *Thing) {
	w := s.W
	w.g.Sound("door")
	s.A.Dir = Front
	if !w.steered() {
		w.autoEat(s)
		return
	}
	id := w.choose(s, pick("What would he like?", "想吃点什么？"), pick("The fridge is empty. The light is very nice, though.", "冰箱是空的，不过灯很好看。"), func(i *Item) bool { return i.Food > 0 })
	if id != "" {
		w.eat(s, id)
	}
}

// autoEat takes the plainest food he has.
func (w *World) autoEat(s *S) bool {
	best := ""
	for _, k := range w.Bag {
		i := Items[k.ID]
		if i == nil || i.Food < 30 || i.ID == "burnt" {
			continue
		}
		if best == "" || i.Price-k.N < Items[best].Price-w.count(best) {
			best = i.ID
		}
	}
	if best == "" {
		if w.day("snack") > 3 {
			return false
		}
		w.add("berry", 1, 0) // there is always something behind the milk
		best = "berry"
	}
	w.eat(s, best)
	return true
}

func makeTea(s *S, t *Thing) {
	w := s.W
	w.g.Sound("pour")
	s.Loop("stir", 80)
	if w.day("tea") > 3 {
		s.Say("hero", T("Four cups today. I can hear colours.", "今天第四杯了，我能听见颜色。"))
		return
	}
	w.add("teacup", 1, 1)
	w.eat(s, "teacup")
}

func makeCoffee(s *S, t *Thing) {
	w := s.W
	s.A.tell("brew")
	w.g.Sound("brew")
	s.Loop("stare", 100)
	if w.day("coffee") > 4 {
		s.Do("tremble")
		s.Say("hero", T("Fifth cup. I am now faster than the kettle.", "第五杯。我现在比水壶还快。"))
	}
	w.add("coffee", 1, 1)
	w.eat(s, "coffee")
}

func sliceOfCake(s *S, t *Thing) {
	w := s.W
	if w.day("cake") > 2 {
		s.Say("hero", T("One slice must stay, so that it is still a cake.", "得留一块，不然它就不是蛋糕了。"))
		return
	}
	s.spend("eat", "eat", 120, 30, nil)
	w.feel(120, 0, 60)
}

func underTree(s *S, t *Thing) {
	w := s.W
	d := w.Clock.Today()
	if (d.M == 12 && !d.Own || d.Own && d.M == 4) && w.day("xmas") == 1 {
		s.Do("shakebox")
		id := One(w.rnd, []string{"candy", "gingerbread", "chocolate", "wool", "topaz", "u:snowglobe", "seed:strawberry", "record"})
		w.give(id, 1, 1)
		s.Do("happy")
		return
	}
	s.Say("hero", w.said("xmas", []Tx{T("Nothing under it. Only a needle, for me.", "树下什么也没有，只有一根松针，是给我的。"), T("One of the balls shows a very small crab.", "有一颗彩球里住着一只很小的螃蟹。")}))
}

func cookSomething(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Front
	if w.steered() {
		s.open(newKitchen(w.g, t))
		return
	}
	w.autoCook(s)
}

// autoCook: he makes the best thing he can from what is there.
func (w *World) autoCook(s *S) bool {
	var best *Dish
	var pot []string
	for _, d := range Dishes {
		if _, ok := w.Recipes[d.ID]; !ok || best != nil && d.Price <= best.Price {
			continue
		}
		if l := w.gather(d); l != nil {
			best, pot = d, l
		}
	}
	if best == nil {
		return false
	}
	for _, id := range pot {
		w.take(id, 1)
	}
	h := w.hero
	clip := "stir"
	for _, m := range methods {
		if m.ID == best.How {
			clip = m.Clip
		}
	}
	s.spend("cook", "chop", 120, 40, nil)
	s.spend("cook", clip, 300, 50, func(i int) { w.fly(&h.Actor, "steam") })
	w.give(best.ID, 1, clamp(w.rank(Cooking)/3+w.rnd.N(2), 0, 4))
	w.Recipes[best.ID]++
	w.train(Cooking, 3)
	s.Do("serve")
	return true
}

// gather picks ingredients for a dish out of the bag, the cheapest first; nil if something is missing.
func (w *World) gather(d *Dish) (l []string) {
	left := map[string]int{}
	for _, k := range w.Bag {
		left[k.ID] += k.N
	}
	for pass := range 2 { // exact things first, groups afterwards
		for _, n := range d.Need {
			if exact := Items[n.Tag] != nil; exact != (pass == 0) {
				continue
			}
			for range n.N {
				best := ""
				for id, k := range left {
					i := Items[id]
					if k < 1 || i == nil || !i.Has(n.Tag) {
						continue
					}
					if best == "" || i.Price < Items[best].Price || i.Price == Items[best].Price && id < best {
						best = id
					}
				}
				if best == "" {
					return nil
				}
				left[best]--
				l = append(l, best)
			}
		}
	}
	return
}

// ---- pastimes

func watchTV(s *S, t *Thing) {
	w := s.W
	a := s.A
	a.Dir = Away
	w.g.Sound("tick")
	a.tell("tv")
	a.set = "backidle"
	s.Wait(70)
	if !w.steered() {
		s.Wait(700)
		w.feel(0, 3, 40)
		return
	}
	for {
		n := w.day("tv")
		var l Tx
		switch n % 6 {
		case 1:
			l = T("The weather: "+w.forecast(true)+".", "天气预报："+w.forecast(false)+"。")
		case 2:
			if w.Daily["tvdish"] == 0 {
				w.Daily["tvdish"] = 1
				var q []*Dish
				for _, d := range Dishes {
					if _, ok := w.Recipes[d.ID]; !ok {
						q = append(q, d)
					}
				}
				if len(q) > 0 {
					d := q[(w.Clock.Day()*7+w.Seed)%len(q)]
					w.learn(d.ID)
					w.g.Toast(d.ID, pick("Recipe learned: ", "学会了：")+d.Name.String())
					l = T("“Cooking with Crabs”. Not like that. Today: "+strings.ToLower(d.Name.En)+". "+d.recipe(true), "《和螃蟹一起做饭》，不是那个意思。今天教："+d.Name.Zh+"。"+d.recipe(false))
					break
				}
			}
			l = T("“Cooking with Crabs” is a repeat. He mouths along.", "《和螃蟹一起做饭》在重播，他跟着背。")
		default:
			l = w.said("tv", tvLines)
		}
		w.feel(0, 1, 14)
		s.Say("", l)
		s.Hush()
		s.Wait(80)
	}
}

func (d *Dish) recipe(en bool) string {
	s := ""
	for i, n := range d.Need {
		if i > 0 {
			s += pickB(en, " + ", " + ")
		}
		t := tagNames[n.Tag]
		if t.En == "" && Items[n.Tag] != nil {
			t = Items[n.Tag].Name
		}
		s += pickB(en, t.En, t.Zh)
		if n.N > 1 {
			s += " ×" + num(n.N)
		}
	}
	for _, m := range methods {
		if m.ID == d.How {
			s += pickB(en, ", "+strings.ToLower(m.Name.En), "，"+m.Name.Zh)
		}
	}
	return s + pickB(en, ".", "。")
}

var tvLines = []Tx{T("A documentary about sand. Season nine.", "一部关于沙子的纪录片，第九季。"), T("The news: nothing happened. In detail.", "新闻：什么也没发生。下面是详细报道。"), T("A detective says: the culprit is in this room. It is a very small room.", "侦探说：犯人就在这个房间里。那个房间很小。"), T("Two snails race. The final is next month.", "两只蜗牛赛跑，决赛在下个月。"), T("A programme about television. It is quite critical.", "一档关于电视的节目，批评得挺狠。"),
	T("Horoscope: Cancer. You will watch television.", "星座运势：巨蟹座。你会看电视。"), T("The test picture. Honestly, the best thing on.", "测试画面。说实话，今天最好看的就是它。"), T("A quiz: which animal walks sideways? He knows this one.", "问答节目：哪种动物横着走？这题他会。"), T("Late night film. A robot learns to love a toaster. The toaster is hesitant.", "深夜电影。机器人学会了爱一台烤面包机，烤面包机还在犹豫。"), T("Shopping channel: a pan that never sticks. The presenter cannot put it down.", "购物频道：永不粘的锅。主持人放不下它了。")}

func putMusic(s *S, t *Thing) {
	w := s.W
	s.FaceTo(t.X, t.Y)
	s.Do("reach")
	if !w.steered() {
		w.spin(One(w.rnd, songList).ID, w.here.ID, 100)
		s.spend("music", One(w.rnd, []string{"dance", "dance2", "disco", "hula"}), 900, 90, func(i int) { w.feel(0, 0, 5) })
		return
	}
	var l, ids []string
	for _, q := range songList {
		if w.knowsSong(q) {
			l, ids = append(l, q.Name.String()), append(ids, q.ID)
		}
	}
	page := 0
	for {
		show := []string{}
		for i := page * 5; i < min(len(l), page*5+5); i++ {
			show = append(show, l[i])
		}
		more := (page+1)*5 < len(l)
		if more {
			show = append(show, pick("More...", "更多……"))
		}
		show = append(show, pick("Quiet, please", "关掉"))
		k := s.Ask("hero", pick("Which record?", "放哪一张？"), show...)
		if more && k == len(show)-2 {
			page++
			continue
		}
		s.Hush()
		if k == len(show)-1 {
			w.song = ""
			return
		}
		w.spin(ids[page*5+k], w.here.ID, 240)
		break
	}
	s.spend("music", One(w.rnd, []string{"dance", "dance2", "disco", "robodance", "hula"}), -600, 90, func(i int) {
		w.feel(0, -1, 6)
		if i%5 == 0 {
			s.A.set = One(w.rnd, []string{"dance", "dance2", "disco", "robodance", "spin", "moonwalk", "airguitar"})
			w.fly(s.A, "note")
		}
	})
}

func playPiano(s *S, t *Thing) {
	w := s.W
	defer w.seat(s, t)()
	s.A.Dir = Away
	w.playing = 1
	defer func() { w.playing = 0 }()
	s.A.tell("piano")
	s.A.set = "piano"
	for i := 0; i < 90 || w.steered(); i++ {
		if w.freeKeys && w.steered() { // the player plays
			s.Wait(1)
			continue
		}
		if i%6 == 0 {
			w.fly(s.A, "note")
			w.feel(0, 0, 2)
		}
		s.Wait([]int{16, 16, 32, 16, 24}[w.rnd.N(5)])
	}
}

func playDrums(s *S, t *Thing) {
	w := s.W
	a := s.A
	x, y := a.X, a.Y
	defer func() { a.X, a.Y = x, y }()
	a.X, a.Y = t.X<<8+128, (t.Y-6)<<8+128
	a.Dir = Front
	s.spend("drums", "drum", -720, 36, func(i int) {
		if i%4 == 0 {
			w.feel(0, -1, 5)
		}
	})
}

func playToy(s *S, t *Thing) {
	w := s.W
	id := ""
	if t.Piece != nil {
		id = t.Piece.ID
	}
	s.FaceTo(t.X, t.Y)
	t.Shake = 30
	switch id {
	case "globe":
		w.g.Sound("swish")
		s.Loop("inspect", 90)
		c := One(w.rnd, []Tx{T("the middle of the sea", "大海正中央"), T("a small island shaped like a comma", "一座逗号形状的小岛"), T("home", "家里"), T("a place where it is already tomorrow", "一个已经是明天的地方"), T("the screw that holds the globe", "固定地球仪的那颗螺丝")})
		s.Say("hero", T("He spins it, shuts his eyes and points: "+c.En+".", "转一圈，闭上眼睛一指："+c.Zh+"。"))
	case "snowglobe":
		w.g.Sound("shutter")
		s.Loop("shake", 60)
		s.Say("hero", T("It snows on a very small house. Somebody in there is shaking an even smaller one.", "雪落在一栋很小的房子上。里面有人在摇一个更小的。"))
	case "duck":
		w.g.Sound("duck")
		s.Loop("happy", 60)
		if w.day("duck") == 1 {
			w.buff("bright")
			s.Say("hero", T("I explained the problem to the duck. The duck was right.", "我把问题讲给小黄鸭听。鸭子是对的。"))
		}
	case "scope":
		s.Loop("inspect", 100)
		s.Say("hero", T("A sine wave. It says hi, over and over.", "一条正弦波，一遍一遍地说“嗨”。"))
	case "rubik":
		s.Loop("game", 160)
		if w.rnd.P(25) {
			w.g.Sound("fanfare")
			s.Say("hero", T("Solved! Quick, nobody breathe.", "解开了！快，谁都别动。"))
		} else {
			s.Say("hero", T("Five sides done. The sixth one knows.", "五面都好了，第六面心里有数。"))
		}
	case "robot":
		w.g.Sound("robot")
		s.Loop("robodance", 120)
	case "trainset":
		w.g.Sound("train")
		s.Loop("happy", 100)
		s.Say("hero", T("All aboard. Next stop: here.", "请上车。下一站：这里。"))
	default:
		s.Loop("inspect", 100)
	}
	w.feel(0, 0, 14)
}

func watchFish(s *S, t *Thing) {
	w := s.W
	s.FaceTo(t.X, t.Y-10)
	s.A.Dir = Away
	s.spend("wait", "backidle", -500, 60, func(i int) {
		w.feel(0, 1, 2)
		if i == 9 && w.steered() {
			w.thinks(w.said("tank", []Tx{T("They have a schedule. I have not cracked it.", "它们有时间表，我还没破解。"), T("The orange one looks at me the way I look at the oven.", "橘色那条看我的眼神，和我看烤箱一样。"), T("Small television. Very good plot.", "小电视，剧情非常好。")}))
		}
	})
}

func playChess(s *S, t *Thing) {
	w := s.W
	s.spend("chess", "think", 300, 60, nil)
	w.feel(0, -1, 12)
	w.gain(1)
	r := w.rnd.N(100) + w.rank(Coding)*4
	switch {
	case r > 80:
		w.g.Sound("fanfare")
		s.Do("cheer")
		s.Say("hero", T("Checkmate. Against myself, but I was a tough opponent.", "将死。对手是我自己，不过我很难对付。"))
		w.stat("chess")
	case r > 40:
		s.Say("hero", T("A draw. We shook hands. It looked odd from outside.", "平局。我们握了手，从旁边看有点奇怪。"))
	default:
		s.Say("hero", T("I lost to myself. He was thinking three moves ahead. I was thinking of soup.", "我输给了自己。他想到了三步之后，我在想汤。"))
	}
}

func throwDarts(s *S, t *Thing) {
	w := s.W
	if w.steered() {
		w.playGame("darts")
		s.Wait(2)
		return
	}
	s.FaceTo(t.X, t.Y)
	for range 3 {
		s.A.set = "dartpull"
		s.Wait(40)
		s.A.set = ""
		w.g.Sound("swish")
		s.Do("dartthrow")
		w.g.Sound("knock")
		s.Wait(20)
	}
	s.Do([]string{"cheer", "shrug", "nod"}[w.rnd.N(3)])
	w.feel(0, 0, 10)
}

func writeDiary(s *S, t *Thing) {
	w := s.W
	defer w.seat(s, t)()
	s.A.Dir = Front
	s.spend("write", "write", 180, 60, nil)
	if w.day("diary") == 1 {
		w.note(w.dayNote(), "")
		w.gain(2)
	}
	s.open(newComputer(w.g, "diary"))
}

// dayNote looks back at the day.
func (w *World) dayNote() Tx {
	d := w.Daily
	switch {
	case d["fish"] > 3:
		return T("Caught "+num(d["fish"])+" fish. The lake did not seem to mind.", "钓了 "+num(d["fish"])+" 条鱼，湖好像不介意。")
	case d["cooked"] > 1:
		return T("Cooked "+num(d["cooked"])+" things. The kitchen smells of decisions.", "做了 "+num(d["cooked"])+" 道菜，厨房里全是决定的味道。")
	case d["stroke"] > 4:
		return T("Somebody patted me "+num(d["stroke"])+" times. I pretended to count something else.", "有人摸了我 "+num(d["stroke"])+" 下。我假装在数别的。")
	case d["talk"] > 3:
		return T("Talked to half the valley. The other half was asleep.", "和半个山谷的人说了话，另一半在睡觉。")
	case w.weather() == Rain:
		return T("Rain on the roof all day. Wrote this sentence to its rhythm.", "屋顶上下了一天雨，这句话是跟着节奏写的。")
	case w.weather() == Snow:
		return T("Snow. The world is loading very quietly.", "下雪了。世界在很安静地加载。")
	}
	return One(w.rnd, []Tx{T("An ordinary day. I kept it anyway.", "普通的一天。我还是把它收好了。"), T("Nothing special. It was nice of it.", "没什么特别的，它真好。"), T("Learned one thing today and forgot which.", "今天学到一件事，忘了是哪件。"), T("Dear diary: hello. That is all.", "亲爱的日记：你好。就这样。")})
}

// arcadeGame: which game a machine holds.
func arcadeGame(t *Thing) string {
	if t.Arg != "" {
		return t.Arg
	}
	return []string{"runner", "bugs", "circuit", "tank"}[t.X/3&3]
}

func atArcade(s *S, t *Thing) {
	w := s.W
	s.A.Dir = Away
	if !w.steered() {
		s.spend("game", "backidle", 500, 60, func(i int) { w.feel(0, -1, 5) })
		return
	}
	s.Do("coininsert")
	w.g.Sound("coin")
	w.playGame(arcadeGame(t))
	s.Wait(2)
}

func clawMachine(s *S, t *Thing) {
	w := s.W
	if !w.steered() {
		s.tries()
		return
	}
	if w.Coins < 5 {
		s.Say("hero", T("Five coins. The bear in there looks at me. Next time.", "要五枚钱币。里面那只熊在看我，下次吧。"))
		return
	}
	w.playGame("claw")
	s.Wait(2)
}

// tries: alone he plays as well, but not for long.
func (s *S) tries() {
	w := s.W
	if w.Coins < 60 || w.day("claw:alone") > 2 {
		s.Do("peek")
		return
	}
	w.Coins -= 5
	w.g.Sound("coin")
	s.Loop("type", 170)
	s.Do("lookup")
	if !w.rnd.P(30) {
		s.Do(One(w.rnd, []string{"shock", "sulk", "shrug"}))
		w.thinks(One(w.rnd, []Tx{T("It waved. Then it fell.", "它挥了挥手，然后掉回去了。"), T("The claw and I are getting to know each other.", "我和爪子还在互相了解。"), T("Next time I aim at the belly.", "下次我对准肚子。")}))
		w.feel(0, 0, 8)
		return
	}
	var l []int
	for i := range plushies {
		if plushies[i].Rare < 2 {
			l = append(l, i)
		}
	}
	p := &plushies[One(w.rnd, l)]
	w.Flags["plush:"+p.ID]++
	w.Best["claw"] = max(w.Best["claw"], w.hugged())
	w.give("u:plush_"+p.ID, 1, 0)
	w.fly(s.A, "heart")
	s.Do("cheer")
	w.thinks(p.Note)
	w.feel(0, 0, 30)
}

// ---- outside

func beeHive(s *S, t *Thing) {
	w := s.W
	day := w.Clock.Day()
	key := "honey" + num(t.X)
	if w.season() == 3 {
		s.Say("hero", T("Quiet. They are all in one ball, humming to stay warm.", "很安静。它们抱成一团，嗡嗡地取暖。"))
		return
	}
	if day-w.Flags[key] < 2 {
		s.Do("listen")
		s.Say("hero", w.said("bees", []Tx{T("Bzz. They say: tomorrow.", "嗡。它们说：明天。"), T("Forty of them, one queen, no meetings.", "四十只，一位女王，从不开会。")}))
		return
	}
	defer w.wearing("bee")()
	s.Loop("inspect", 110)
	w.Flags[key] = day
	w.give("honey", 1+b2i(w.rnd.P(35)), w.rnd.N(3))
	w.train(Farming, 2)
	s.Do("happy")
}

func wishWell(s *S, t *Thing) {
	w := s.W
	if !w.steered() {
		s.Do("lookdown")
		return
	}
	k := s.Ask("hero", pick("Deep, dark, and polite: it answers everything twice.", "又深又黑，很有礼貌：什么话都回答两遍。"), pick("Throw in a coin", "扔一枚钱币"), pick("Drink some water", "喝口水"), pick("Say hello", "打个招呼"), pick("Leave it", "算了"))
	s.Hush()
	switch k {
	case 0:
		if w.Coins < 1 {
			s.Say("hero", T("No coin. I threw in a compliment.", "没有钱币，我扔了一句赞美进去。"))
			return
		}
		w.Coins--
		s.Do("throw")
		s.Wait(40)
		w.g.Sound("splash")
		if w.day("well") == 1 {
			w.buff("luck")
			s.Say("hero", T("Plop. Something down there said: noted.", "扑通。底下有个声音说：记下了。"))
		} else {
			s.Say("hero", T("Plop. One wish a day. The well keeps books.", "扑通。一天只能许一个愿，井记着账呢。"))
		}
	case 1:
		s.spend("drink", "drink", 90, 30, nil)
		w.feel(10, 10, 6)
	case 2:
		s.Do("wave")
		w.g.Sound("echo")
		s.Say("", T("Hello! ... hello ... lo ... Hello, who is this?", "你好！……你好……好……你好，哪位？"))
	}
}

func atFountain(s *S, t *Thing) {
	w := s.W
	if w.day("fountain") == 1 {
		s.Do("harvest")
		if w.rnd.P(50) {
			w.earn(w.rnd.In(1, 6))
			s.Say("hero", T("Found some coins. Somebody's wishes. I will spend them carefully.", "捞到几枚钱币，是别人的愿望。我会小心花的。"))
			return
		}
	}
	h := w.hero
	h.tell("sit")
	if w.weather() == Sunny && w.season() == 1 && w.rnd.P(50) {
		h.set = "splash"
		w.g.Sound("splash")
		s.Wait(120)
		w.feel(0, 0, 20)
		return
	}
	s.spend("sit", "sit", -600, 60, func(i int) { w.feel(0, 1, 2) })
}

func composting(s *S, t *Thing) {
	w := s.W
	id := w.choose(s, pick("What goes on the heap? Two things make one bag.", "扔点什么进去？两样东西变一袋堆肥。"), pick("Nothing in the bag that would rot nicely.", "包里没有适合烂掉的东西。"), func(i *Item) bool {
		return i.Kind == "crop" || i.Kind == "wild" || i.ID == "burnt" || i.ID == "mystery" || i.Kind == "fish" || i.ID == "seaweed"
	})
	if id == "" || !w.take(id, 1) {
		return
	}
	s.Do("throw")
	w.g.Sound("rustle")
	if w.Flags["heap"]++; w.Flags["heap"]%2 == 0 {
		w.give("compost", 1, 0)
		s.Do("happy")
	} else {
		w.thinks(T("One more of something, and it is earth.", "再来一样东西，就变成土了。"))
	}
}

func seedMaking(s *S, t *Thing) {
	w := s.W
	id := w.choose(s, pick("Which harvest becomes seeds?", "把哪样收成变成种子？"), pick("It needs something from the field.", "需要一样田里的收成。"), func(i *Item) bool { return Crops[i.ID] != nil })
	if id == "" {
		return
	}
	q := 0
	for _, k := range w.Bag {
		if k.ID == id {
			q = max(q, k.Q)
		}
	}
	if !w.take(id, 1) {
		return
	}
	w.g.Sound("shutter")
	for range 5 {
		t.Shake = 20
		s.Loop("stare", 20)
	}
	g := [3]int{w.rnd.In(0, 2), w.rnd.In(0, 2), q}
	n := 2 + w.rnd.N(2)
	w.addSeeds(id, g, n)
	w.g.Sound("pop")
	w.g.Toast("seed:"+id, nameOf("seed:"+id)+" ×"+num(n))
}

func fillTrough(s *S, t *Thing) {
	w := s.W
	n := w.count("hay")
	if n == 0 {
		w.g.Sound("no")
		w.thinks(T("In the trough: food for "+num(w.Flags["hay"])+" animals. I have no hay with me.", "槽里还有 "+num(w.Flags["hay"])+" 份草料。我身上没有干草。"))
		return
	}
	n = min(n, 10)
	s.Do("feed")
	if w.take("hay", n) {
		w.Flags["hay"] += n
		w.g.Sound("rustle")
		w.g.Toast("hay", pick("In the trough: ", "槽里现在有：")+num(w.Flags["hay"]))
	}
}

// breakRock: three strokes with the pick. Every rock gives something once a day.
func breakRock(s *S, t *Thing) {
	w := s.W
	s.FaceTo(t.X, t.Y)
	for range 3 {
		s.Do("mine")
		t.Shake = 10
		w.feel(-2, -6, 0)
		for range 5 {
			w.spit(fDot, t.X+w.rnd.In(-6, 6), t.Y+1, w.rnd.In(4, 12), w.rnd.In(-90, 90), 0, w.rnd.In(60, 200), 8, 90, One(w.rnd, []uint8{px.Stone[4], px.Stone[5], px.Stone[3]}), 0)
		}
	}
	day := w.Clock.Day()
	if w.Trees[-t.key()] == day {
		w.thinks(T("Nothing more in it today. It has to grow back. Slowly.", "今天没有了。它得长回来，慢慢地长。"))
		return
	}
	w.Trees[-t.key()] = day
	w.give("stone", w.rnd.In(1, 2)+w.reach("pick")/2, 0)
	if w.rnd.P(map[string]int{"geode": 14, "clay": 40, "copper": 60, "quartz": 60}[t.Arg]) {
		w.give(t.Arg, 1+w.rnd.N(1+w.reach("pick")/2), 0)
	}
	w.train(Crafting, 2)
}

func treeHint(w *World, t *Thing) string {
	if w.held() == "axe" {
		return pick("Cut some wood", "砍点木头")
	}
	return pick("Shake the tree", "摇一摇树")
}

func (t *Thing) key() int { return t.Y*4096 + t.X }

func shakeTree(s *S, t *Thing) {
	w := s.W
	r, day := w.rnd, w.Clock.Day()
	s.FaceTo(t.X, t.Y)
	if w.held() == "axe" {
		for range 3 {
			s.Do("axe")
			t.Shake = 16
			w.feel(-2, -6, 0)
		}
		if w.Trees[-t.key()] == day {
			w.thinks(T("That is enough for one day. It needs some wood itself.", "今天够了，它自己也要用点木头。"))
			return
		}
		w.Trees[-t.key()] = day
		w.give("wood", r.In(1, 2)+w.reach("axe"), 0)
		w.train(Crafting, 2)
		return
	}
	s.Set("shaketree")
	t.Shake = 40
	s.Wait(36)
	s.A.set = ""
	c := px.Leaf[4]
	if w.season() == 2 {
		c = px.Orange[3]
	} else if w.season() == 3 {
		c = px.Grey[7]
	}
	for range 7 {
		w.spit(fLeaf, t.X+r.In(-16, 16), t.Y+2, r.In(24, 44), r.In(-30, 30), 0, -20, 2, 200, c, 0)
	}
	if w.Trees[t.key()] == day {
		return
	}
	w.Trees[t.key()] = day
	x, y := w.here.Near(t.X+r.In(-18, 18), t.Y+10, 12)
	drop := func(id string) {
		w.Drops = append(w.Drops, Drop{ID: id, Place: w.here.ID, X: x, Y: y})
		w.g.Sound("pop")
	}
	s.Wait(10)
	switch k := r.N(100); {
	case k < 34:
		drop([][]string{{"feather", "wood", "cherry"}, {"wood", "wood", "feather"}, {"acorn", "acorn", "chestnut", "mapleleaf"}, {"pinecone", "wood", "pinecone"}}[w.season()][r.N(3)])
	case k < 40:
		w.earn(r.In(2, 8))
		w.thinks(T("Money does grow on trees. Small money.", "钱真的长在树上，是零钱。"))
	case k < 46 && w.season() < 3:
		s.Do("shock")
		w.g.Sound("rustle")
		s.Do("scared")
		w.thinks(T("Sorry. Wrong tree. Lovely nest.", "对不起，摇错了，窝很漂亮。"))
	case k < 49:
		drop("u:" + One(r, []string{"stool", "cushion", "vase", "flag"}))
		w.thinks(T("Furniture. From a tree. I have questions.", "从树上掉下来一件家具，我有些疑问。"))
	}
}

func pickFruit(s *S, t *Thing) {
	w := s.W
	day := w.Clock.Day()
	ok := map[string][]Season{"apple": {2, 1}, "orange": {3, 2}, "peach": {1, 0}}[t.Arg]
	in := false
	for _, q := range ok {
		in = in || q == w.season()
	}
	s.FaceTo(t.X, t.Y)
	if !in || day-w.Trees[t.key()] < 3 && w.Trees[t.key()] > 0 {
		s.Do("lookup")
		w.thinks(T("Not ripe. It is thinking about it.", "还没熟，它正在考虑。"))
		return
	}
	s.Set("shaketree")
	t.Shake = 40
	s.Wait(36)
	s.A.set = ""
	w.Trees[t.key()] = day
	w.give(t.Arg, w.rnd.In(2, 3), w.rnd.N(3))
	w.train(Farming, 1)
	s.Do("happy")
}

func wishTree(s *S, t *Thing) {
	w := s.W
	if w.here == w.land {
		w.visit("glade")
		s.Wait(2)
		return
	}
	if w.day("wishtree") > 1 {
		s.Say("hero", w.said("wishtree", []Tx{T("The ribbons rustle. They have heard me the first time.", "红布条沙沙响，它们第一遍就听见了。"), T("I read some of the others: ‘more time’, ‘a dry sock’, ‘the same again, please’.", "我看了看别人的：“多一点时间”“一只干袜子”“麻烦再来一遍一样的”。")}))
		return
	}
	s.A.Dir = Front
	k := 0
	if w.steered() {
		k = s.Ask("hero", pick("One wish a day. Which one?", "一天一个愿望，许哪个？"), pick("That everybody is well", "大家都好好的"), pick("Something nice to eat", "来点好吃的"), pick("A little luck", "一点点好运"), pick("A surprise", "一个惊喜"))
		s.Hush()
	}
	s.Do("meditate")
	w.fly(s.A, "stars")
	w.g.Sound("magic")
	for i := range 10 {
		w.spit(fLeaf, t.X+w.rnd.In(-30, 30), t.Y+4, 40+i*2, w.rnd.In(-20, 20), 0, -14, 1, 240, One(w.rnd, []uint8{px.Red[3], px.Gold[4], px.Pink[3]}), 0)
	}
	s.Wait(50)
	switch k {
	case 0:
		for _, f := range folkDefs {
			if q := w.Friends[f.ID]; q.Met {
				q.P = min(100, q.P+1)
			}
		}
		s.Say("hero", T("Done. Somewhere, eleven neighbours feel slightly better and do not know why.", "许好了。山谷里十一位邻居忽然心情好了一点，不知道为什么。"))
	case 1:
		w.give(One(w.rnd, []string{"cookies", "pie", "onigiri", "pudding", "applepie", "mooncake"}), 1, 2)
	case 2:
		w.buff("luck")
	default:
		w.give(One(w.rnd, []string{"seed:starfruit", "clover", "topaz", "u:lamp_moon", "potion", "prism", "boot", "candy"}), 1, 0)
	}
}

func boatTrip(s *S, t *Thing) {
	w := s.W
	a := s.A
	x, y, tx, ty := a.X, a.Y, t.X, t.Y
	defer func() {
		a.X, a.Y, a.Z = x, y, 0
		t.X, t.Y = tx, ty
		w.here.Sort()
	}()
	a.tell("boat")
	w.g.Sound("splash")
	a.set = "paddle"
	n := 2400
	cx, cy := tx-60, ty-28 // round the lake
	for i := 0; i <= n; i++ {
		k := i * 256 / n
		t.X, t.Y = cx+px.Cos(k)*60>>14, cy+28+px.Sin(k)*24>>14-28+28
		a.X, a.Y, a.Z = (t.X-4)<<8, (t.Y+1)<<8, 6
		a.Dir = Left
		if k > 128 {
			a.Dir = Right
		}
		t.Flip = k > 128
		if i%60 == 0 {
			w.feel(0, 0, 3)
			w.soundAt("paddle", t.X, t.Y)
			w.spit(fRing, t.X, t.Y, 0, 0, 0, 0, 0, 40, px.Water[5], 0)
		}
		if i%30 == 0 {
			w.here.Sort()
		}
		if i%600 == 300 {
			a.set = One(w.rnd, []string{"sitdrink", "sing", "stargaze", "nap"})
		} else if i%600 == 500 {
			a.set = "paddle"
		}
		s.Wait(1)
	}
	w.stat("boat")
}

// atWater: what he does at the edge of water.
func (w *World) atWater(s *S, x, y int) {
	if q := w.here.Spot; q != nil && q.Kind == "spring" {
		w.soak(s)
		return
	}
	s.FaceTo(x, y)
	if q := w.sightOf(x, y); q != "" {
		w.visit(q)
		s.Wait(2)
		return
	}
	w.fish(s, x, y)
}

// sightOf names the sight that belongs to a point in the water, where he stands at one of the piers or at the hot spring.
func (w *World) sightOf(x, y int) string {
	if w.here != w.land {
		return ""
	}
	for _, q := range [3]struct {
		place string
		r     int
	}{{"spring", 110}, {"lake", 70}, {"seaside", 90}} {
		if at := w.land.Spots[gate[q.place]]; dist(x-at[0], y-at[1]) < q.r {
			return q.place
		}
	}
	return ""
}

// soak: he sits in the hot spring with a towel on his head.
func (w *World) soak(s *S) {
	h, q := w.hero, w.here.Spot
	x, _ := h.Px()
	s.Walk(clamp(x, 92, 168), q.Line+16)
	h.robe = &Outfit{Skin: w.Wear.Skin, Hat: "towel"}
	h.Dir, h.quilt = Front, 3
	defer func() { h.robe, h.quilt = nil, 0 }()
	w.g.Sound("splash")
	w.puff()
	w.stat("bath")
	s.spend("bath", "bath", -900, 60, func(i int) {
		w.feel(0, 5, 5)
		if i%7 == 3 {
			h.set = One(w.rnd, []string{"bath", "bath", "sing", "nap", "stargaze"})
		}
		if i == 8 && w.steered() {
			w.thinks(w.said("soak", []Tx{T("The mountain has a warm heart. I am sitting in it.", "山的心是热的，我正坐在里面。"), T("Crab soup, says the owl. I am ignoring the owl.", "猫头鹰说这是螃蟹汤。我不理它。"), T("Nothing is urgent up to here. Here is where the water ends.", "到这里为止都不急。这里是指水面。"), T("I put my to-do list under the towel. It is asleep now.", "待办清单压在毛巾底下，它睡着了。")}))
		}
	})
}

// choose lets the player pick one thing out of the bag; "" if there is none or he does not want to.
func (w *World) choose(s *S, title, none string, ok func(i *Item) bool) string {
	if !w.steered() {
		for _, k := range w.Bag {
			if i := Items[k.ID]; i != nil && ok(i) {
				return k.ID
			}
		}
		return ""
	}
	n := 0
	for _, k := range w.Bag {
		if i := Items[k.ID]; i != nil && ok(i) {
			n++
		}
	}
	if n == 0 {
		s.say("hero", none)
		return ""
	}
	q := &picker{title: title, ok: ok}
	w.g.Push(q)
	s.Wait(2)
	return q.got
}

// useHeld uses what lies in his claw.
func (w *World) useHeld() {
	h := w.hero
	if h.busy() && !h.soft {
		return
	}
	id := w.held()
	do := func(f func(s *S)) { w.run(&h.Actor, true, f) }
	switch id {
	case "", "hand":
		if h.busy() {
			return
		}
		if w.day("waveair")%4 == 0 {
			do(func(s *S) { s.Do(One(w.rnd, []string{"wave", "peace", "stretch", "jump"})) })
		}
	case "seeds":
		if n := len(w.Seeds); n > 1 { // the next packet
			w.SeedAt = (w.SeedAt + 1) % n
			w.hotT = 120
			w.g.Sound("seed")
		}
	case "net":
		do(func(s *S) {
			if b := w.nearBit(34); b != nil {
				w.catch(s, b)
				return
			}
			s.Do("netswing")
		})
	case "rod":
		do(func(s *S) {
			w.thinks(T("There is no water here. I checked with the rod.", "这儿没有水，我用钓竿确认过了。"))
			s.Do("shrug")
		})
	case "hoe":
		do(func(s *S) { s.Do("hoe") })
	case "axe":
		do(func(s *S) { s.Do("scythe") })
	case "pick":
		do(func(s *S) { s.Do("mine") })
	case "can":
		do(func(s *S) { s.Loop("water", 40) })
	case "wand":
		do(func(s *S) { w.wave(s) })
	case "camera":
		do(func(s *S) { w.takePhoto(s) })
	case "guitar":
		do(func(s *S) {
			s.spend("guitar", "guitar", -600, 60, func(i int) {
				w.feel(0, -1, 4)
			})
		})
	case "bubblewand":
		do(func(s *S) { s.spend("bubbles", "bubbles", -600, 60, func(i int) { w.feel(0, 0, 3) }) })
	case "kite":
		do(func(s *S) {
			defer w.wearing("kite")()
			s.spend("kite", "kite", -900, 60, func(i int) { w.feel(0, 0, 4) })
		})
	case "skateboard":
		if h.board = !h.board; h.board {
			w.g.Sound("skate")
		}
	default:
		w.useItem(id)
	}
}

func (w *World) nearBit(d int) *Critter {
	hx, hy := w.hero.Px()
	var best *Critter
	for _, b := range w.bits {
		if b.item == "" {
			continue
		}
		if n := dist(b.x>>8-hx, b.y>>8-hy); n < d {
			best, d = b, n
		}
	}
	return best
}

// useItem uses something from the bag.
func (w *World) useItem(id string) {
	h := w.hero
	i := Items[id]
	if i == nil || w.count(id) == 0 {
		w.g.Sound("no")
		return
	}
	do := func(f func(s *S)) { w.run(&h.Actor, true, f) }
	hx, hy := h.Px()
	switch {
	case id == "potion" || strings.HasPrefix(id, "potion_"):
		do(func(s *S) {
			if !w.take(id, 1) {
				return
			}
			s.Do("potion")
			k, long := One(w.rnd, morphOrder), 60*90
			if len(id) > 7 {
				k, long = id[7:], 60*180
			}
			w.become(k, long)
			w.thinks(morphs[k].Line)
		})
	case id == "sapling" && w.here == w.land:
		x, y := hx, hy-2
		if k := w.here.G.At(x/T8, y/T8); !green(k) || !w.here.Free(x, y-6, 20) || w.inField("land", x/16, y/16) || len(w.Planted) > 40 {
			w.g.Sound("no")
			w.thinks(T("It would not be happy here. Grass, please, and some room.", "它在这儿不会开心的。要草地，还要一点空间。"))
			return
		}
		do(func(s *S) {
			if !w.take("sapling", 1) {
				return
			}
			s.Do("dig")
			d := Drop{ID: One(w.rnd, []string{"n_cherry", "n_maple", "n_oak", "n_birch", "n_apple_plain", "n_pine2"}), Place: "land", X: x, Y: y - 6}
			w.Planted = append(w.Planted, d)
			w.growTree(d)
			w.here.Sort()
			w.puff()
			w.train(Farming, 3)
			s.Do("proud")
			w.note(T("Planted a tree. It is taller than me already, which is not difficult.", "种了一棵树。它已经比我高了，这倒不难。"), "sapling")
		})
	case id == "sprinkler" && w.here == w.land:
		x, y := hx, hy-6
		if !w.inField("land", x/16, y/16) {
			w.g.Sound("no")
			w.thinks(T("It wants to stand in the field.", "它想站在田里。"))
			return
		}
		do(func(s *S) {
			if w.take("sprinkler", 1) {
				s.Do("build")
				w.Sprinklers = append(w.Sprinklers, Drop{ID: "sprinkler", Place: "land", X: x/16*16 + 8, Y: y/16*16 + 9})
			}
		})
	case id == "firework":
		do(func(s *S) {
			if w.take("firework", 1) {
				s.Do("throw")
				w.rocket(hx, hy-10, "")
				s.Loop("lookup", 80)
				w.feel(0, 0, 40)
			}
		})
	case id == "lantern":
		do(func(s *S) {
			if w.take("lantern", 1) {
				s.Do("give")
				w.skyLantern(hx, hy)
				s.Loop("lookup", 120)
				w.feel(0, 0, 40)
			}
		})
	case id == "gift":
		do(func(s *S) {
			if w.take("gift", 1) {
				s.Do("shakebox")
				w.give(One(w.rnd, []string{"candy", "chocolate", "topaz", "u:rubik", "u:duck", "wool", "potion", "record", "seed:tulip", "firework"}), 1, 1)
			}
		})
	case id == "redpacket":
		do(func(s *S) {
			if w.take("redpacket", 1) {
				w.g.Sound("paper")
				w.earn([]int{8, 18, 28, 66, 88}[w.rnd.N(5)])
				s.Do("happy")
			}
		})
	case id == "geode":
		do(func(s *S) {
			if w.take("geode", 1) {
				s.Do("hammer")
				w.g.Sound("crack")
				w.give(One(w.rnd, []string{"quartz", "amethyst", "topaz", "sapphire", "emerald", "ruby", "quartz", "amber"}), 1, 0)
			}
		})
	case id == "record":
		do(func(s *S) {
			for _, q := range songList {
				if !w.knowsSong(q) {
					if w.take("record", 1) {
						w.Flags["song:"+q.ID] = 1
						w.g.Sound("fanfare")
						w.g.Toast("record", pick("A new song: ", "新曲子：")+q.Name.String())
						w.spin(q.ID, "", 120)
						s.Do("dance")
					}
					return
				}
			}
			s.Say("hero", T("I know all of these by heart. Side B as well.", "这些我都会背了，B 面也会。"))
		})
	case id == "book":
		do(func(s *S) { readBook(s, nil) })
	case i.Food > 0:
		do(func(s *S) { w.eat(s, id) })
	default:
		do(func(s *S) {
			h.hold, h.holdT = id, 70
			s.Do("showoff")
		})
	}
}

// wave: the wand does something small, or changes him.
func (w *World) wave(s *S) {
	if w.hero.morph != nil {
		s.Do("magic")
		w.unmorph()
		return
	}
	if w.Rest < 60 {
		s.Do("exhausted")
		return
	}
	s.Do("bigmagic")
	w.feel(0, -25, 10)
	k := One(w.rnd, morphOrder)
	w.become(k, 60*60)
	w.thinks(morphs[k].Line)
}

func (d Date) file() string {
	return num(d.Y) + "-" + num(d.M/10) + num(d.M%10) + "-" + num(d.D/10) + num(d.D%10)
}

func (w *World) nudge() {
	h := w.hero
	if h.still != 1260 || w.talk != nil {
		return
	}
	switch {
	case w.Food < 220:
		w.thinks(w.said("hungry", []Tx{T("Hungry. Not that I am pointing at the kitchen.", "饿了。我可没有在指厨房。"), T("My stomach returned an empty list.", "肚子返回了一个空列表。")}))
	case w.Rest < 200:
		w.thinks(w.said("tired", []Tx{T("Battery at nine percent. The bed is a charger.", "电量百分之九。床就是充电器。"), T("I could sleep standing up. I am, a little.", "我能站着睡着，现在就有一点。")}))
	case w.Fun < 220:
		w.thinks(w.said("bored", []Tx{T("Bored. I have read the label of everything.", "无聊。我已经把所有东西的标签都看完了。"), T("Shall we do something silly?", "我们做点傻事吧？")}))
	case w.unread() > 0 && w.rnd.P(50):
		w.thinks(T("There is mail in the box, I think. The sparrow looked pleased.", "信箱里好像有信，那只麻雀看起来很得意。"))
	default:
		last := T("If you do not steer I will walk about on my own. I know the way.", "你不带我走，我就自己走走。路我认识。")
		if w.Stay {
			last = T("I will stay right here. Moss says that is an adventure, too.", "我就待在这儿。小苔说这也算一种冒险。")
		}
		w.thinks(w.said("still", []Tx{T("Still here? Me too.", "还在呀？我也在。"), T("I like it when nothing is urgent.", "没有急事的时候真好。"), T("Take your time. I brought some.", "慢慢来，时间我带着呢。"), last}))
	}
}
