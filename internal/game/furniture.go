package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Furniture is something that can stand, lie or hang in a room.
type Furniture struct {
	ID     string
	Name   Tx
	Price  int    // 0: cannot be bought
	Group  string // bed seat table shelf kitchen light plant rug wall fun wet feast work
	S      *px.Sprite
	On     string // floor, table, wall, rug
	Use    string
	Sort   int
	Season string // a feast at which it is sold
}

// Furnitures by id.
var Furnitures = map[string]*Furniture{}

var furnitureOrder []*Furniture

var groupNames = map[string]Tx{"bed": T("Beds", "床"), "seat": T("Seats", "坐的"), "table": T("Tables", "桌子"), "shelf": T("Shelves", "柜子"), "kitchen": T("Kitchen", "厨房"), "light": T("Lights", "灯"), "plant": T("Plants", "植物"), "rug": T("Rugs", "地毯"), "wall": T("Walls", "墙上"),
	"fun": T("Fun", "玩的"), "wet": T("Bath", "洗漱"), "feast": T("Holidays", "节日"), "work": T("Work", "工作")}

var groupOrder = []string{"bed", "seat", "table", "shelf", "kitchen", "work", "light", "plant", "rug", "wall", "fun", "wet", "feast"}

// The sprite is u_ and the id if none is given in the fifth field.
const furnitureTable = `
bed_patch|Patchwork bed|拼布床|180|bed
bed_blue|Blue bed|蓝被子床|180|bed
bed_star|Starry bed|星星床|260|bed
bed_pink|Pink bed|粉色床|220|bed
bed_royal|Four-poster bed|四柱大床|620|bed
futon|Futon|榻榻米铺盖|120|bed
hammock|Hammock|吊床|160|bed
sofa_red|Red sofa|红沙发|200|seat
sofa_green|Green sofa|绿沙发|200|seat
sofa_blue|Blue sofa|蓝沙发|200|seat
sofa_cream|Cream sofa|奶油沙发|220|seat
armchair|Armchair|单人沙发|130|seat
armchair_sea|Sea-green armchair|海绿沙发椅|130|seat
bean_blue|Blue beanbag|蓝豆袋|80|seat
bean_red|Red beanbag|红豆袋|80|seat
bean_green|Green beanbag|绿豆袋|80|seat
chair|Chair|木椅|40|seat
stool|Stool|凳子|25|seat
chair_office|Office chair|转椅|90|seat
chair_game|Gaming chair|电竞椅|190|seat
chair_rock|Rocking chair|摇椅|140|seat
throne|Throne|王座|900|seat
cushion|Cushion|垫子|18|seat
bench|Bench|长椅|70|seat|y_bench
table|Table|桌子|70|table
table_dark|Dark table|深色桌子|70|table
table_cloth|Table with cloth|铺布的桌子|90|table
table_long|Long table|长桌|120|table
table_small|Small table|小桌|45|table
table_white|White table|白桌子|80|table
table_round|Round table|圆桌|85|table
kotatsu|Kotatsu|被炉|210|table
desk|Desk|书桌|110|work
desk_pc|Desk with two screens|双屏电脑桌|420|work
workbench|Workbench|工作台|260|work
easel|Easel|画架|120|work|y_easel
rack|Server rack|机柜|480|work
scope|Oscilloscope|示波器|150|work
printer3d|3D printer|三维打印机|320|work
globe|Globe|地球仪|60|work
telescope|Telescope|望远镜|380|work|y_telescope
bookshelf|Bookshelf|书架|140|shelf
bookshelf_wide|Wide bookshelf|大书架|220|shelf
bookshelf_low|Low bookshelf|矮书架|80|shelf
shelf_things|Shelf of treasures|宝贝架|160|shelf
shelf_plants|Plant shelf|花架|150|shelf
shelf_goods|Shop shelf|货架|180|shelf
shelf_wall|Wall shelf|墙架|40|wall
wardrobe|Wardrobe|衣柜|200|shelf
dresser|Chest of drawers|斗柜|120|shelf
cabinet|China cabinet|餐具柜|170|shelf
chest|Chest|箱子|90|shelf
safe|Safe|保险箱|240|shelf
vanity|Vanity|梳妆台|230|shelf
fridge|Fridge|冰箱|280|kitchen
stove|Stove|灶台|240|kitchen
sink|Sink|水池|150|kitchen
counter|Counter|料理台|90|kitchen
counter_white|White counter|白料理台|100|kitchen
oven_brick|Brick oven|砖窑|520|kitchen
coffee|Coffee machine|咖啡机|180|kitchen
kettle|Kettle|水壶|30|kitchen
ricecooker|Rice cooker|电饭锅|90|kitchen
toaster|Toaster|烤面包机|70|kitchen
steamer|Steamer|蒸笼|50|kitchen
jars|Jars|罐子们|35|kitchen
fruitbowl|Fruit bowl|水果碗|30|kitchen
pots|Hanging pots|挂锅|60|kitchen
lamp|Floor lamp|落地灯|90|light
lamp_desk|Desk lamp|台灯|50|light
lamp_lava|Lava lamp|熔岩灯|85|light
lamp_moon|Moon lamp|月亮灯|110|light
rabbitlamp|Rabbit lamp|兔子灯|120|light
candles|Candles|蜡烛|35|light
lights|String of lights|彩灯串|70|light
neon|Neon sign|霓虹灯牌|260|light
fireplace|Fireplace|壁炉|480|light
lamp_red|Red lanterns|红灯笼|140|light|y_lamp_red
lantern_paper|Paper lantern|纸灯笼|60|light|y_lantern_paper
plant_big|Monstera|龟背竹|90|plant
plant_cactus|Cactus|仙人掌|45|plant
plant_palm|Palm|散尾葵|85|plant
plant_hang|Hanging plant|吊兰|40|plant
bonsai|Bonsai|盆景|130|plant
terrarium|Terrarium|微景瓶|95|plant
vase|Vase|花瓶|35|plant
pot|Flower pot|花盆|25|plant|y_pot
rug_red|Red rug|红地毯|110|rug
rug_blue|Blue rug|蓝地毯|110|rug
rug_round|Round rug|圆地毯|100|rug
rug_green|Green rug|绿地毯|100|rug
rug_star|Starry rug|星空地毯|150|rug
rug_check|Chess rug|棋盘地毯|130|rug
rug_heart|Heart rug|爱心地毯|140|rug
tatami|Tatami|榻榻米|120|rug
mat|Doormat|门垫|20|rug
window|Window with curtains|带窗帘的窗|120|wall
window_plain|Plain window|木窗|80|wall
window_round|Round window|圆窗|110|wall
window_shop|Wide window|大玻璃窗|200|wall
poster_night|Night poster|夜空海报|45|wall
poster_crab|Crab poster|螃蟹海报|45|wall
poster_wave|Wave print|海浪版画|60|wall
poster_code|Code poster|代码海报|45|wall
painting|Picture frame|画框|50|wall
painting_wide|Wide frame|宽画框|70|wall
map|Map|地图|65|wall
board|Pinboard|软木板|55|wall
clock|Clock|挂钟|50|wall
cuckoo|Cuckoo clock|布谷钟|140|wall
mirror|Mirror|镜子|60|wall
dartboard|Dartboard|飞镖盘|75|wall
calendar|Calendar|日历|20|wall
flag|Flag|小旗|25|wall
bunting_blue|Blue bunting|蓝彩旗|45|wall|y_bunting_blue
bunting_red|Red bunting|红彩旗|45|wall|y_bunting_red
bunting_green|Green bunting|绿彩旗|45|wall|y_bunting_green
arcade|Arcade machine|街机|560|fun
arcade_pink|Pink arcade machine|粉色街机|560|fun
claw|Claw machine|抓娃娃机|700|fun
piano|Piano|钢琴|640|fun
drums|Drum kit|架子鼓|420|fun
gramophone|Gramophone|留声机|230|fun
radio|Radio|收音机|90|fun
jukebox|Jukebox|点唱机|520|fun
tv|Television|电视|260|fun
tank|Aquarium|鱼缸|300|fun
trainset|Train set|小火车|160|fun
rubik|Magic cube|魔方|25|fun
chess|Chess board|棋盘|80|fun
crabdoll|Crab doll|螃蟹玩偶|70|fun
robot|Tin robot|铁皮机器人|95|fun
duck|Rubber duck|小黄鸭|20|fun
snowglobe|Snow globe|雪花球|60|fun
trophy|Trophy|奖杯|0|fun
plush_bear|Toy bear|小熊玩偶|0|fun
plush_bunny|Toy rabbit|小兔玩偶|0|fun
plush_cat|Toy cat|小猫玩偶|0|fun
plush_dog|Toy dog|小狗玩偶|0|fun
plush_panda|Toy panda|熊猫玩偶|0|fun
plush_fox|Toy fox|狐狸玩偶|0|fun
plush_pig|Toy pig|小猪玩偶|0|fun
plush_frog|Toy frog|青蛙玩偶|0|fun
plush_penguin|Toy penguin|企鹅玩偶|0|fun
plush_duck|Toy duck|小鸭玩偶|0|fun
plush_koala|Toy koala|考拉玩偶|0|fun
plush_tiger|Toy tiger|小老虎玩偶|0|fun
plush_sheep|Toy sheep|小羊玩偶|0|fun
plush_owl|Toy owl|猫头鹰玩偶|0|fun
plush_octopus|Toy octopus|章鱼玩偶|0|fun
plush_whale|Toy whale|鲸鱼玩偶|0|fun
plush_ghost|Toy ghost|幽灵玩偶|0|fun
plush_snail|Toy snail|蜗牛玩偶|0|fun
plush_shark|Toy shark|鲨鱼玩偶|0|fun
plush_hedgehog|Toy hedgehog|刺猬玩偶|0|fun
plush_robot|Toy robot|机器人玩偶|0|fun
plush_dragon|Toy dragon|小龙玩偶|0|fun
plush_unicorn|Toy unicorn|独角兽玩偶|0|fun
plush_clawd|Golden crab|金色小克玩偶|0|fun
statue|Statue|雕像|400|fun|y_statue
speaker|Loudspeaker|音箱|190|fun|y_speaker
bathtub|Bathtub|浴缸|320|wet
toilet|Toilet|马桶|120|wet
washer|Washing machine|洗衣机|260|wet
xmas|Christmas tree|圣诞树|240|feast||christmas
stocking|Stocking|圣诞袜|30|feast||christmas
wreath|Wreath|花环|45|feast||christmas
presents|Presents|礼物堆|90|feast||christmas
couplets|Spring couplets|春联|40|feast||newyear
fu|Fortune sign|福字|25|feast||newyear
cake|Cake|蛋糕|60|feast||birthday
pumpkin_lamp|Pumpkin lamp|南瓜灯|55|feast|y_pumpkin_lamp|halloween
egg_red|Red egg|红彩蛋|20|feast|y_egg_red|egg
egg_blue|Blue egg|蓝彩蛋|20|feast|y_egg_blue|egg
egg_gold|Golden egg|金彩蛋|80|feast|y_egg_gold|egg
snowman|Snowman|雪人|60|feast|y_snowman|snow
`

var useOf = map[string]string{"easel": "paint", "telescope": "scope", "bookshelf": "read", "bookshelf_wide": "read", "bookshelf_low": "read", "desk_pc": "code", "workbench": "craft", "wardrobe": "wardrobe", "vanity": "wardrobe", "desk": "write", "chest": "chest", "toilet": "toilet", "washer": "washer", "trainset": "toy",
	"rack": "rack", "scope": "toy", "printer3d": "craft", "globe": "toy", "speaker": "music", "duck": "toy", "snowglobe": "toy", "fridge": "fridge", "calendar": "calendar", "kettle": "tea", "cake": "cake", "xmas": "xmas", "presents": "xmas", "terrarium": "toy"}

func setFurniture() {
	for i, l := range strings.Split(strings.TrimSpace(furnitureTable), "\n") {
		f := strings.Split(l, "|")
		price, _ := strconv.Atoi(f[3])
		q := &Furniture{ID: f[0], Name: T(f[1], f[2]), Price: price, Group: f[4], Sort: i}
		sp := "u_" + f[0]
		if len(f) > 5 && f[5] != "" {
			sp = f[5]
		}
		if len(f) > 6 {
			q.Season = f[6]
		}
		q.S = px.Get(sp)
		q.On, q.Use = q.S.On, q.S.Use
		if strings.HasPrefix(q.ID, "bunting") || q.ID == "lights" {
			q.On = "wall"
		}
		if q.On == "" {
			q.On = "floor"
		}
		if u := useOf[q.ID]; u != "" {
			q.Use = u
		}
		if q.Use == "" {
			switch q.Group {
			case "bed":
				q.Use = "bed"
			case "seat":
				q.Use = "seat"
			}
		}
		Furnitures[q.ID] = q
		furnitureOrder = append(furnitureOrder, q)
	}
}
