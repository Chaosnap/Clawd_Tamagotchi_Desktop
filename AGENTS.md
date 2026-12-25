# 给接手的人（或 AI）

先读 [`docs/STATUS.md`](docs/STATUS.md)（做到哪、下一步、已知问题），再读 [`docs/TECH.md`](docs/TECH.md)、[`docs/DESIGN.md`](docs/DESIGN.md)、[`docs/ART.md`](docs/ART.md)。

## 规矩（项目所有者定的）

1. **轻活在本地，重活在 GitHub Actions。** 本地可以做：渲染美术（`python3 art/build.py 目录`，只用标准库；小克穿上每套衣服的样子用 `python3 art/dress.py 目录` 看）、生成和试听音乐音效（`go run ./cmd/jukebox 目录 曲名`）、编辑文件、git。编译、测试、机器人试玩、截图、打包都在 Actions 里做。本地不装依赖，不运行游戏，**一个测试也不跑**：`go test`、`go vet` 都算，哪怕只测声音那一小块。
2. **勤提交，直接推 `main`。** 每完成一小块就推；每个阶段更新 `docs/STATUS.md`。
3. 用中文回复项目所有者，简短直接。一件一件做，不要开子代理。
4. 提交身份用 `Chaosnap <78152294+Chaosnap@users.noreply.github.com>`（只在这个仓库里设置）。文件里不要出现邮箱、本机路径、密钥和其他私人信息，推送前扫一遍差异。
5. 美术和声音保留所有权利，不要套用开源素材许可，也不要拿外面的素材、采样或旋律。代码许可证没有定，不要替所有者决定。
6. 公开文字里提到鹿鹿的 Clawd on Desk 时只写“灵感来源于”。那个仓库的文件不能放进来。
7. 小克和所有画面都用粗颗粒的平涂：不描边、不打高光、不加细碎的抖点。规矩在 [`docs/ART.md`](docs/ART.md)。所有者给的参考图只放在本机的 `ref/`，不上传。
8. 界面让位给画面：HUD 默认极简，没有东西常驻在底下，指示标是四个橘色的角（不要爪子，像扳手），转场不盖东西。细则也在 `docs/ART.md`。
9. 其他游戏只学技巧和理念，不用、不临摹它们的素材、角色、文字和整页布局。

## 怎么看结果

```bash
tools/ci.sh          # 等当前提交的检查跑完，把报告取到 .ci/（不进仓库），打印摘要
tools/ci.sh build    # 等三个平台的包打好，把日志和窗口截图取到 .build/
tools/ci.sh look     # 提交标题以“(look 册名 …)”结尾时：只拍那几本截图册，取到 .look/，几分钟就有
tools/ci.sh demo     # 演示程序：逐段的截图、字幕表、耗时，取到 .demo/
tools/ci.sh movie    # 提交标题以“(movie)”结尾时：把演示渲染成 1080p60 的成片，关于它的一切（不含视频）取到 .movie/；“(movie sound)”只重做声音
```

每份报告有几十兆，旧的会留在 `.git/` 里；占地方了就跑一次 `git gc --prune=now`。

`.ci/summary.txt` 先看；`.ci/build.log` 是编译错误；`.ci/test.log` 是没过的测试；`.ci/shots/` 是游戏截图；`.ci/sheets/` 是素材总表；`.ci/music/` 是乐曲分析；`.ci/play.log` 是小克自己过日子的流水账。

发正式版：改 `VERSION`（≥ 1.0.0），推送，`build` 和 `check` 都成功后会自动创建 `v<VERSION>` 的 Release，说明写在 `tools/pack/release.md`。这一版写出的两份样本存档也要收进 `internal/game/testdata/`，以后的版本就不会把它读坏（做法见 `docs/TECH.md` 里“旧存档的保险”）。

主页默认是英文（`README.md`），中文是 `README.zh-CN.md`，改一份就改另一份。里面的图用 `python3 tools/readme_pictures.py` 从 `.ci/` 里取；动图只在提交标题里有 `film` 时才会拍；只要头图就写 `(look film:title film:title_en)`，再用 `python3 tools/readme_pictures.py .look` 取。

## 目录

| | |
|---|---|
| `cmd/clawd/` | 桌面程序的入口 |
| `desk/` | 窗口、输入、放音、存档目录、安装包自检。唯一引用 Ebitengine 的地方 |
| `demo/` | 给所有者录视频用的演示程序，自动演、带字幕。Actions 打包，不进 Release |
| `cmd/studio/` | 无界面工具：截图、机器人试玩、总表。CI 用它 |
| `cmd/jukebox/` | 声音工坊：把曲子和音效写成 WAV，量响度，画音符图 |
| `internal/px/` | 画布、精灵、调色板、光照、文字 |
| `internal/snd/` | 合成器、乐谱（`tunes*.go`）、音效（`sounds.go`）、环境声、即兴 |
| `internal/co/` | 协程 |
| `internal/game/` | 全部规则、台词、界面、小游戏。哪个文件管什么见 `docs/TECH.md` |
| `art/` | 美术源码（Python 标准库）：`art/*.py` 画，`art/pix/*.txt` 字符画 |
| `art/fpga/` | FPGA 版的美术，存档用 |
| `assets/` | 成品：图集、字体、图标，还有录好的音乐和音效（`tools/record.py`，只为了试听）。CI 生成的用 `tools/take_assets.sh` 收进仓库 |
| `tools/` | CI 脚本、打包、`loud.py`（响度） |

## 约定

* 每句给玩家看的话都写成 `T("English", "中文")`，两种语言一起写。中文是主要语言，语气温和、简短、有一点冷幽默。
* 新物品、衣服、家具、庄稼、鱼都是表里的一行，用不变的英文名字存档。
* 剧本函数第一个参数是 `s *S`，凡是会等待的动作都可能在等待处被打断，所以拿走和给出东西要在同一步里完成。
* 画面里的坐标是整数像素；会动的东西用 1/256 像素。不要用浮点数决定规则，三个平台要一致。
* 旧存档要能一直读：不改字段类型，新字段的零值就是默认值。
* 有新画面，就在 `postcard*.go` 里加一张截图；有新规则，就加一个测试。
