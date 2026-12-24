package game

// medal is something to be proud of. Now counts how far he has come, Most is enough.
type medal struct {
	ID         string
	Name, Note Tx
	Icon       string
	Most       int
	Now        func(w *World) int
}

func counted(k string) func(w *World) int { return func(w *World) int { return w.Count[k] } }

func foundOf(t int) func(w *World) int {
	return func(w *World) (n int) {
		for _, e := range w.entries(t) {
			n += b2i(e.done)
		}
		return
	}
}

func skillOf(k int) func(w *World) int { return func(w *World) int { return w.rank(k) } }

var medals = []medal{
	{"days7", T("One week", "满一周"), T("Seven days together", "一起过了七天"), "record", 7, func(w *World) int { return int(w.Clock.Age/1440) + 1 }},
	{"days30", T("One month", "满一个月"), T("Thirty days together", "一起过了三十天"), "medal", 30, func(w *World) int { return int(w.Clock.Age/1440) + 1 }},
	{"days100", T("A hundred days", "一百天"), T("He has counted, too", "他也在数"), "crown", 100, func(w *World) int { return int(w.Clock.Age/1440) + 1 }},
	{"level10", T("Level ten", "十级"), T("Twice his number of legs, plus two", "比腿的两倍还多两级"), "book", 10, func(w *World) int { return w.Level }},
	{"level30", T("Level thirty", "三十级"), T("Senior crab", "资深螃蟹"), "crown", 30, func(w *World) int { return w.Level }},
	{"rich", T("Ten thousand", "万元户"), T("Earn 10000 coins in all", "总共赚到 10000"), "coin", 10000, counted("earned")},
	{"harvest", T("Green claw", "绿爪子"), T("Harvest 100 times", "收获 100 次"), "carrot", 100, counted("harvested")},
	{"crops", T("Botanist", "植物学家"), T("Harvest every crop", "每种作物都收过"), "starfruit", 30, foundOf(2)},
	{"cross", T("Something new", "新品种"), T("Raise a crop that was not there before", "种出原来没有的作物"), "siliconbud", 1, func(w *World) (n int) {
		for k := range w.Flags {
			n += b2i(len(k) > 6 && k[:6] == "cross:")
		}
		return
	}},
	{"fish10", T("Ten fish", "十条鱼"), T("Catch ten kinds", "钓到十种鱼"), "fish_small", 10, foundOf(0)},
	{"fishall", T("The lake knows him", "湖认识他了"), T("Catch forty kinds", "钓到四十种"), "legend_king", 40, foundOf(0)},
	{"bugs10", T("Ten bugs", "十只虫"), T("All of them real ones", "都是真的虫"), "ladybug", 10, foundOf(1)},
	{"bugsall", T("Bug tracker", "缺陷跟踪"), T("Find forty kinds", "找到四十种虫"), "heisenbug", 40, foundOf(1)},
	{"cook10", T("Ten dishes", "十道菜"), T("Cook ten recipes", "做过十种菜"), "stew", 10, foundOf(3)},
	{"cookall", T("Head chef", "主厨"), T("Cook fifty recipes", "做过五十种菜"), "hotpot", 50, foundOf(3)},
	{"looks20", T("A full rail", "衣架满了"), T("Own twenty looks", "拥有二十套形象"), "cloth", 20, foundOf(5)},
	{"looks100", T("Season collection", "百变小克"), T("Own a hundred looks", "拥有一百套形象"), "crown", 100, foundOf(5)},
	{"finds", T("Beachcomber", "拾荒者"), T("Find thirty kinds of things", "捡到三十种东西"), "conch", 30, foundOf(4)},
	{"friend1", T("A friend", "一个朋友"), T("Three hearts with somebody", "和一位邻居到三颗心"), "candy", 60, func(w *World) (n int) {
		for _, f := range w.Friends {
			n = max(n, f.P)
		}
		return
	}},
	{"friends", T("Everybody", "所有人"), T("Three hearts with ten neighbours", "和十位邻居到三颗心"), "cake_birthday", 10, func(w *World) (n int) {
		for _, f := range w.Friends {
			n += b2i(f.P >= 60)
		}
		return
	}},
	{"letters", T("Pen friend", "笔友"), T("Read thirty letters", "读了三十封信"), "letter", 30, func(w *World) (n int) {
		for _, l := range w.Mail {
			n += b2i(l.Read)
		}
		return max(n, w.Count["letters"])
	}},
	{"morphs", T("Shape shifter", "千变万化"), T("Be fifteen different things", "变成过十五种东西"), "potion", 15, func(w *World) (n int) {
		for k := range w.Flags {
			n += b2i(len(k) > 6 && k[:6] == "morph:")
		}
		return
	}},
	{"animals", T("Shepherd", "牧场主"), T("Live with six animals", "和六只动物一起生活"), "milk", 6, func(w *World) int { return len(w.Animals) }},
	{"photos", T("Photographer", "摄影师"), T("Take twenty pictures", "拍二十张照片"), "photo", 20, func(w *World) int { return w.Photos }},
	{"motifs", T("Has seen it all", "什么都拍过"), T("Catch twenty motifs with the camera", "用相机拍到二十种题材"), "photo", 20, func(w *World) int { return w.motifCount() }},
	{"themes", T("On the notice board", "上了公告栏"), T("Be chosen for the theme of the week five times", "五次入选本周摄影题目"), "ticket", 5, counted("themes")},
	{"painter", T("On the wall", "挂上墙了"), T("Finish ten paintings", "画完十幅画"), "paint", 10, func(w *World) int { return len(w.Pictures) }},
	{"bath", T("Very clean", "非常干净"), T("Take twenty baths", "泡二十次澡"), "clam", 20, counted("bath")},
	{"slept", T("Well rested", "睡得很好"), T("Sleep thirty times", "睡三十觉"), "feather", 30, counted("slept")},
	{"strokes", T("Good hands", "好爪子"), T("Get stroked a hundred times", "被摸一百次"), "gift", 100, counted("stroked")},
	{"bow", T("End of the rainbow", "彩虹的尽头"), T("See three rainbows", "看见三次彩虹"), "rainbow", 3, counted("bow")},
	{"aurora", T("Green sky", "绿色的天"), T("See the northern lights", "看见极光"), "icecrystal", 1, counted("aurora")},
	{"meteor", T("Make a wish", "许个愿"), T("See shooting stars on three nights", "三个晚上看见流星"), "starstone", 3, counted("meteor")},
	{"coder", T("Merged", "已合并"), T("Coding at level ten", "编程十级"), "chip", 10, skillOf(Coding)},
	{"cook", T("Taste", "好舌头"), T("Cooking at level ten", "烹饪十级"), "salt", 10, skillOf(Cooking)},
	{"angler", T("Patience", "耐心"), T("Fishing at level ten", "钓鱼十级"), "fish_gold", 10, skillOf(Fishing)},
	{"maker", T("Handy", "手巧"), T("Crafting at level ten", "手工十级"), "gear", 10, skillOf(Crafting)},
	{"runner", T("Runner", "跑者"), T("1500 metres in Crab Runner", "螃蟹快跑 1500 米"), "ticket", 1500, func(w *World) int { return w.Best["runner"] }},
	{"digger", T("Deep down", "地底深处"), T("Reach level 20 in the mine", "矿洞到第 20 层"), "geode", 20, func(w *World) int { return w.Best["miner"] }},
	{"hunter", T("It was a feature", "那是特性"), T("Pin down all twelve kinds of bugs", "集齐十二种虫子标本"), "net", 12, func(w *World) int { return w.pinned() }},
	{"circuit", T("It works", "通了"), T("Solve thirty circuits", "接通三十块电路"), "wire", 30, func(w *World) int { return w.Best["circuit"] }},
	{"tank", T("Peer reviewed", "已发表"), T("Work out or find forty things in the tank", "在沙盒里做成、发现四十件事"), "glass", 40, func(w *World) int { return w.Best["tank"] }},
	{"darts", T("Ten out of ten", "十个对手"), T("Beat all ten at darts", "飞镖赢过全部十位对手"), "dart", 10, func(w *World) int { return w.dartWon() }},
	{"plush", T("Both arms full", "抱了个满怀"), T("Win twelve different soft toys", "抓到十二种不同的玩偶"), "u:plush_bear", 12, func(w *World) int { return w.hugged() }},
	{"stall", T("Talk of the square", "有口皆碑"), T("Make the night stall known to everybody", "让夜宵摊人人都知道"), "lantern", 600, func(w *World) int { return w.Count["fame"] }},
	{"end", T("Understood", "明白了"), T("Answer the question in the wafer", "回答晶圆里的问题"), "fragment", 1, func(w *World) int { return w.Flags["ending"] }},
}
