package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// The words that sometimes float over his head while he works, after a turning star: what he is up to.
var verbs = map[string]Tx{
	"build": T("Building", "搭东西中"), "sing": T("Humming", "哼歌中"), "phone": T("On the phone", "打电话中"),
	"read": T("Reading", "看书中"), "code": T("Vibing", "写代码中"), "debug": T("Debugging", "捉虫中"), "bake": T("Baking", "烘焙中"), "cook": T("Cooking", "做饭中"), "eat": T("Munching", "吃饭中"), "drink": T("Sipping", "喝茶中"), "sleep": T("Dreaming", "做梦中"), "nap": T("Napping", "打盹中"),
	"fish": T("Fishing", "垂钓中"), "paint": T("Painting", "画画中"), "piano": T("Composing", "弹琴中"), "guitar": T("Strumming", "弹吉他中"), "drums": T("Drumming", "打鼓中"), "dance": T("Grooving", "跳舞中"), "bath": T("Soaking", "泡澡中"), "sit": T("Vibing", "放空中"), "sun": T("Basking", "晒太阳中"), "stars": T("Stargazing", "看星星中"),
	"fire": T("Toasting", "烤火中"), "water": T("Watering", "浇水中"), "farm": T("Farming", "种地中"), "craft": T("Tinkering", "做手工中"), "wash": T("Scrubbing", "洗洗中"), "sweep": T("Sweeping", "扫地中"), "tv": T("Watching", "看电视中"), "game": T("Gaming", "打游戏中"), "write": T("Scribbling", "写日记中"), "think": T("Pondering", "思考中"),
	"meditate": T("Meditating", "冥想中"), "yoga": T("Stretching", "拉伸中"), "wander": T("Wandering", "散步中"), "collect": T("Beachcombing", "捡贝壳中"), "forage": T("Foraging", "采蘑菇中"), "mine": T("Mining", "挖矿中"), "shop": T("Browsing", "逛店中"), "visit": T("Visiting", "串门中"), "swing": T("Swinging", "荡秋千中"),
	"boat": T("Drifting", "泛舟中"), "wish": T("Wishing", "许愿中"), "cat": T("Petting", "撸猫中"), "animals": T("Petting", "摸摸中"), "dress": T("Styling", "试衣服中"), "brew": T("Brewing", "冲咖啡中"), "snow": T("Building", "堆雪人中"), "bug": T("Chasing", "捉虫子中"), "music": T("Listening", "听歌中"), "toy": T("Playing", "玩耍中"), "kite": T("Flying", "放风筝中"),
	"bubbles": T("Bubbling", "吹泡泡中"), "chess": T("Calculating", "下棋中"), "listen": T("Listening", "听雨中"), "rack": T("Defragmenting", "整理机柜中"), "laptop": T("Clauding", "赶稿中"), "wait": T("Loading", "加载中"), "decorate": T("Decorating", "布置中"),
}

// tell begins to show what somebody is doing.
func (a *Actor) tell(verb string) {
	a.label, a.labelT = verb, 300
}

// The star with six petals: it opens and closes.
var petals = [4][]string{
	{".......", ".......", "...x...", "..xxx..", "...x...", ".......", "......."},
	{".......", "..x.x..", "...x...", ".xxxxx.", "...x...", "..x.x..", "......."},
	{"...x...", ".x.x.x.", "..xxx..", "xxxxxxx", "..xxx..", ".x.x.x.", "...x..."},
	{"x..x..x", ".x.x.x.", "..xxx..", "xxxxxxx", "..xxx..", ".x.x.x.", "x..x..x"},
}

// label writes the words with an outline over (x, y).
func (g *Game) label(x, y int, verb string, left int) {
	t, ok := verbs[verb]
	if !ok {
		return
	}
	s := t.String()
	dots := "..."[:min(3, g.T/18%5)]
	w := 20 + px.Text12.Width(s+"...")
	if left < 12 {
		y -= (12 - left) / 2
	}
	x = clamp(x-w/2, 4, W-w-4)
	y = max(6, y)
	c := g.C
	art := petals[[8]int{0, 1, 2, 3, 3, 2, 1, 1}[g.T/7%8]]
	col, rim := px.Crab[4], px.Wood[8]
	for _, d := range [5][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {0, 0}} {
		k := rim
		if d == [2]int{0, 0} {
			k = px.Crab[3]
		}
		for j, r := range art {
			for i, ch := range r {
				if ch == 'x' {
					c.Rect(x+i*2+d[0], y+j*2+d[1], 2, 2, k)
				}
			}
		}
	}
	_ = col
	px.Text12.Outlined(c, x+20, y, s+dots, px.Crab[2], rim)
}
