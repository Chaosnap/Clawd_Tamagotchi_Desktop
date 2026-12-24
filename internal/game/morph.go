package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// morphDef is something that he can turn into for a while.
type morphDef struct {
	Name   Tx
	Sprite string
	Map    *px.Map
	Alpha  int
	High   int // floats so high
	Eyes   int // distance of his eyes from the middle, 0: it has eyes of its own
	At     int // where they are, percent of the height
	Speed  int // percent
	Line   Tx  // what he says about it
}

var morphs = map[string]*morphDef{
	"frog":     {T("Frog", "青蛙"), "k_fern", nil, 0, 0, 0, 0, 130, T("Fern would be proud.", "阿蕨会很骄傲的。")},
	"ghost":    {T("Ghost", "幽灵"), "k_null", nil, 170, 5, 0, 0, 110, T("I can see the floor through me.", "透过我能看见地板。")},
	"statue":   {T("Statue", "石像"), "y_statue", nil, 0, 0, 0, 0, 35, T("...", "……")},
	"cloud":    {T("Cloud", "云"), "z_cloud", nil, 0, 14, 4, 45, 130, T("My status is: cloudy.", "我的状态：多云。")},
	"teapot":   {T("Teapot", "茶壶"), "u_kettle", nil, 0, 0, 0, 0, 80, T("I'm a teapot. Error 418.", "我是一只茶壶。错误 418。")},
	"snowman":  {T("Snowman", "雪人"), "y_snowman", nil, 0, 0, 0, 0, 60, T("Please, no radiators.", "麻烦离暖气远一点。")},
	"pumpkin":  {T("Pumpkin", "南瓜"), "y_pumpkin_lamp", nil, 0, 0, 0, 0, 75, T("Midnight is not a deadline any more.", "午夜不再是截止时间了。")},
	"present":  {T("Present", "礼物"), "y_present", nil, 0, 0, 2, 40, 70, T("Do not shake.", "请勿摇晃。")},
	"mushroom": {T("Mushroom", "蘑菇"), "n_mushroom2", nil, 0, 0, 2, 35, 70, T("There is not much room in here.", "蘑菇里头没什么房间。")},
	"cactus":   {T("Cactus", "仙人掌"), "a_cactus", nil, 0, 0, 2, 60, 60, T("Free hugs. Read the small print.", "免费拥抱，请阅读小字。")},
	"crate":    {T("Cardboard box", "纸箱"), "a_crate", nil, 0, 0, 3, 55, 70, T("If it fits, it ships.", "装得下，就发得走。")},
	"ufo":      {T("Flying saucer", "飞碟"), "z_ufo", nil, 0, 18, 0, 0, 190, T("Take me to your reader.", "带我去见你们的读者。")},
	"moon":     {T("Moon", "月亮"), "z_moon", nil, 0, 10, 3, 55, 90, T("I only show one side.", "我只给人看一面。")},
	"bush":     {T("Bush", "灌木"), "n_bush", nil, 0, 0, 3, 55, 60, T("Nobody is here. Leaves only.", "这里没有人，只有叶子。")},
	"cat":      {T("Cat", "猫"), "i_cat_black", nil, 0, 0, 0, 0, 160, T("I knocked something over. On purpose.", "我碰倒了一个东西，故意的。")},
	"duck":     {T("Duck", "鸭子"), "i_duck_white", nil, 0, 0, 0, 0, 90, T("Debugging myself, finally.", "终于可以给自己调试了。")},
	"chicken":  {T("Chicken", "小鸡"), "i_chicken_gold", nil, 0, 0, 0, 0, 110, T("Which came first? I did not log it.", "先有谁的？我没记日志。")},
	"octopus":  {T("Octopus", "章鱼"), "i_octopus", nil, 0, 0, 0, 0, 100, T("Eight hands. Still one to-do at a time.", "八只手，还是一次只做一件事。")},
	"bug":      {T("Bug", "虫子"), "a_bug", nil, 0, 0, 0, 0, 150, T("I am a feature now.", "我现在是一项功能了。")},
	"window":   {T("Window", "窗口"), "z_termwin", nil, 0, 4, 4, 62, 90, T("Do not close me.", "请不要关闭我。")},
	"robot":    {T("Robot", "机器人"), "u_robot", nil, 0, 0, 0, 0, 100, T("Beep. That was sincere.", "哔。这句是真心的。")},
	"barrel":   {T("Barrel", "木桶"), "y_barrel", nil, 0, 0, 2, 50, 120, T("Rolling release.", "滚动更新。")},
}

var morphOrder = []string{"frog", "ghost", "cloud", "duck", "teapot", "cactus", "mushroom", "cat", "crate", "statue", "snowman", "pumpkin", "present", "ufo", "moon", "bush", "chicken", "octopus", "bug", "window", "robot", "barrel"}

// become turns him into something for some minutes of the player.
func (w *World) become(id string, ticks int) {
	if morphs[id] == nil {
		return
	}
	w.g.Sound("magic")
	w.puff()
	w.hero.morph = &morph{ID: id, left: ticks}
	w.Flags["morph:"+id] = 1
	n := 0
	for _, k := range morphOrder {
		n += w.Flags["morph:"+k]
	}
	w.Best["morphs"] = max(w.Best["morphs"], n)
}

func (w *World) unmorph() {
	if w.hero.morph != nil {
		w.hero.morph = nil
		w.puff()
		w.g.Sound("pop")
	}
}

// puff hides a change behind smoke and stars.
func (w *World) puff() {
	x, y := w.hero.Px()
	for i := range 14 {
		w.spit(fSmoke, x+px.Cos(i*18)*6>>14, y, 4+i, px.Cos(i*18)*120>>14, 0, 20+i*6, 0, 30, px.Grey[7], 0)
	}
	w.fly(&w.hero.Actor, "magic")
}
