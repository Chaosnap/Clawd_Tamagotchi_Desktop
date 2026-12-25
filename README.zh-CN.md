<p align="center"><img src="docs/img/title.gif" width="640" alt="标题画面：夜里的湖边，小克围着篝火弹吉他，青蛙跟着唱，天上划过一颗流星"></p>

<h1 align="center">Clawd Tamagotchi</h1>

<p align="center">一只橘色的方块螃蟹，和它的一整座小镇。<br>macOS · Windows · Linux</p>

<p align="center"><a href="README.md">English</a> · <b>中文</b> · <a href="https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest"><b>下载</b></a></p>

小克会自己起床、做饭、钓鱼、找邻居聊天。你随时可以接手，带它种田、下矿、布置房间；松开手，它就接着过自己的日子。

小镇的时间默认和你的电脑同步：窗外天黑，镇上也天黑；今天过节，镇上也过节。几天没打开也没关系，它会把那几天自己过完，再讲给你听。

<p align="center"><img src="docs/img/dress.gif" width="644" alt="十四只小克不停地换衣服，做着和衣服相配的动作"></p>

## 1.2 里的新东西

<p align="center"><img src="docs/img/fields.png" width="640" alt="同一片田：春天、夏天的傍晚、秋天的雨、冬天的雪"></p>

* **牧场重新排过。** 大小不一的十一块田错开着放，中间是草地和小路；每棵庄稼各占一格，四周留着空土。干土浅，浇过的土深，哪一格还渴着，站远了也看得出来。
* **地图画细了。** 广场上有喷泉、集市和夜宵摊，每栋房子都是自己的样子，田里种了什么、几棵可以收了也看得见。点一个地方，小克自己走过去。
* **走路和镜头。** 它先看好整条路再出发，绕开挡路的东西，不再卡住；镜头稳稳地跟着它，它停，镜头也停。
* **什么时候放手，由你定。** 一分钟不碰，它就自己过日子；可以改成 10 秒到半小时，或者从不。想马上看，按 `V`。

<p align="center"><img src="docs/img/map.png" width="640" alt="山谷地图：中间是广场，喷泉旁边摆着夜宵摊和三个集市摊位，东边是一块一块的田"></p>

## 下载

| 系统 | 文件 |
|---|---|
| macOS 13 或更新（Apple 芯片和 Intel 通用） | [Clawd_Tamagotchi_mac.zip](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest/download/Clawd_Tamagotchi_mac.zip) |
| Windows 10 / 11 | [x64](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest/download/Clawd_Tamagotchi_windows_x64.zip)（一般选这个） · [ARM64](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest/download/Clawd_Tamagotchi_windows_arm64.zip) |
| Linux | [x64](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest/download/Clawd_Tamagotchi_linux_x64.tar.gz) · [ARM64](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/latest/download/Clawd_Tamagotchi_linux_arm64.tar.gz) |

程序没有买代码签名，第一次打开时系统会拦一下，这样放行：

* **macOS**：把程序拖进“应用程序”，双击一次；再到“系统设置 → 隐私与安全性”最下面点“仍要打开”。
* **Windows**：先把整个文件夹解压出来，双击 `Clawd Tamagotchi.exe`；出现蓝色窗口时点“更多信息 → 仍要运行”。
* **Linux**：运行 `./clawd`，或者用 `./install.sh` 装进应用菜单。需要 OpenGL、ALSA 和 glibc 2.34（Ubuntu 22.04、Debian 12 起）；Wayland 要有 XWayland。

每次更新后的最新预览版在 [nightly](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/releases/tag/nightly)。

## 小镇

<p align="center"><img src="docs/img/door.gif" width="640" alt="小克从院子里推门回家，画面从俯视翻成侧面，转一圈再出来"></p>

进门的时候，世界会当着你的面翻过来：俯视的院子折成侧面的客厅；裁缝铺是拉开一条拉链，图书馆是翻过一页书。

<p align="center"><img src="docs/img/hours.png" width="640" alt="镇上同一个角落：清晨、正午、日落前、夜里"></p>

同一个角落的清晨、正午、日落前和夜里。

<p align="center"><img src="docs/img/titles.png" width="640" alt="另外四个标题画面：下雪天的家、星空下的夜宵摊、雪夜的温泉、放灯的码头"></p>

标题画面是五个会动的小场景，小克和邻居们各过各的晚上。每次打开换一个，也可以在设置里固定。

| | |
|---|---|
| <img src="docs/img/day.gif" width="410" alt="广场的一天：日出、正午、一场阵雨、傍晚、夜里的灯"> | <img src="docs/img/rain.png" width="410" alt="雨夜的广场，小克打着伞，灯光映在湿石板上"> |
| **广场的一天。** 影子跟着太阳转，天黑时灯一盏一盏亮，雨后的石板会反光。 | **雨夜。** 晴、雨、雪、雾、风、雷、极光，每种天气都听得出来。 |
| <img src="docs/img/farm.png" width="410" alt="春天的牧场，一块一块的田里种满了庄稼"> | <img src="docs/img/fish.gif" width="410" alt="小克甩竿，镜头沉到水下，一条狗鱼咬钩"> |
| **牧场。** 30 种庄稼，留种、杂交、施肥、洒水器、温室，还有牛羊鸡鸭。 | **钓鱼。** 水面从中间切开，看着鱼来咬钩。9 片水域，51 种鱼。 |
| <img src="docs/img/home.png" width="410" alt="夜里的客厅，壁炉烧着"> | <img src="docs/img/kitchen.png" width="410" alt="小克戴着厨师帽看着蒸笼的火候"> |
| **家。** 176 件家具，拎起来就能换地方。墙上可以挂你拍的照片和画的画。 | **厨房。** 82 道菜，切、炒、蒸、烤，火候要自己看。 |
| <img src="docs/img/feast.png" width="410" alt="春节舞狮，这只狮子有六条腿"> | <img src="docs/img/wardrobe.png" width="410" alt="衣柜"> |
| **节日。** 一年 28 个，春节、中秋、圣诞都在，还有你的生日。 | **衣柜。** 196 套衣服、25 种颜色；帽子、眼镜、背包可以拆开搭。 |

镇上有 11 位邻居，各有各的作息、口味和故事。相机随时能拿出来，换姿势、滤镜和相框，拍完存进相册。

## 街机厅和别的消遣

| | |
|---|---|
| <img src="docs/img/mine.png" width="410" alt="硅矿深处"> | <img src="docs/img/stall.png" width="410" alt="夜宵摊"> |
| **硅矿深处**：从山脚的矿洞下去，40 层，越往下越亮，也越危险。留点灯油走回来。 | **夜宵摊**：客人只说想吃热的还是甜的。挑道菜，看准火候，趁热端上去。 |
| <img src="docs/img/tank.png" width="410" alt="粒子沙盒里的火山"> | <img src="docs/img/wire.png" width="410" alt="电路谜题"> |
| **粒子沙盒**：45 种材料，大约一百种反应，自己去试。 | **电路谜题**：把灯接亮。60 张修理单，每天一张新的。 |
| <img src="docs/img/run.png" width="410" alt="螃蟹快跑，海边的太阳正落下去"> | <img src="docs/img/hunt.png" width="410" alt="捉虫行动"> |
| **螃蟹快跑**：横着跑，这是它的强项。 | **捉虫行动**：机房里的虫子，一波比一波多。 |
| <img src="docs/img/darts.png" width="410" alt="飞镖盘，三支都在二十分的三倍区"> | <img src="docs/img/easel.png" width="410" alt="画板上画着一列火车"> |
| **飞镖**：301，跟邻居轮流扔。还有**抓娃娃机**，24 种娃娃。 | **画架**：64 × 44 格，45 种颜色，画完能挂在家里，也能送人。 |

## 操作

键盘、鼠标、手柄都可以，键位能在设置里看。一分钟不碰，小克就自己过日子；等多久可以在设置里改，也可以关掉。

| 按键 | |
|---|---|
| `WASD` / 方向键 | 走路，按住 `Shift` 跑 |
| `E` / 空格 / 回车 | 用眼前的东西，和人说话 |
| `Esc` | 小电脑：背包、种子、图鉴、衣柜、日历、日记、设置、存档 |
| `Tab` · `M` | 背包 · 地图 |
| `1`–`8` / `Q` `R` / 滚轮 | 选手里拿什么 |
| `F` | 用手里的东西 |
| `H` | 看一眼状态、日历和小地图 |
| `V` | 现在就放手，看它自己过日子 |
| `F11` · `F12` · `N` | 全屏 · 截图 · 静音 |

窗口有六档大小，也能缩成一扇置顶的小窗，放在角落陪你做别的事。

## 存档

六个存档位，每分钟自动存一次，换新版本不会丢。

* macOS：`~/Library/Application Support/ClawdTamagotchi`
* Windows：`%AppData%\ClawdTamagotchi`
* Linux：`~/.config/ClawdTamagotchi`

照片在里面的 `photos` 文件夹。游戏不联网，不收集任何东西。

## 想看看它是怎么做的

用 Go 写成，画面的每个像素和声音的每个采样都由程序算出来。59 首曲子和音效已经录好，放在 [`assets/music`](assets/music) 和 [`assets/sounds`](assets/sounds)，可以直接听。

* [`AGENTS.md`](AGENTS.md)：接手前先看这个，人和 AI 都适用
* [`docs/STATUS.md`](docs/STATUS.md)：做到哪了
* [`docs/DESIGN.md`](docs/DESIGN.md) · [`docs/TECH.md`](docs/TECH.md) · [`docs/ART.md`](docs/ART.md)：玩法、技术、美术
* [`demo/README.md`](demo/README.md)：自己演八分钟的演示程序，带字幕，录视频用

## 版权

这是非官方、非商业的同人作品，与 Anthropic 没有关系。**Clawd（小克）是 Anthropic 的角色。** 它的姿势、表情和服装灵感来源于鹿鹿的 [Clawd on Desk](https://github.com/rullerzhou-afk/clawd-on-desk)。

**美术和声音保留所有权利**，见 [`LICENSE-ASSETS.md`](LICENSE-ASSETS.md)。代码的许可证还没有选定。第三方内容和署名见 [`NOTICE.md`](NOTICE.md)。
