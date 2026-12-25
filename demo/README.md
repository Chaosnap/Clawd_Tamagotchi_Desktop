# Clawd Tamagotchi Demo

录视频用的演示程序。标题页按“继续”，游戏就自己演一遍，自带像素字幕、音乐和音效，演完回到标题页。English below.

## 直接拿成片

不想自己录，就用云端渲染好的这一份：1920×1080，60 帧，一帧不掉，字幕、音乐和音效都在里面，响度和一般视频一样，可以直接上传。从标题画面开始，演完十五段，回到标题画面淡出。每一段从几分几秒开始，见下面“十五段”的表。

1. 登录 GitHub，打开 <https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/actions/workflows/movie.yml>，点最上面那次打绿勾的运行。
2. 拉到那一页的最底下，在 Artifacts 里下载 `Clawd_Tamagotchi_…_demo_1080p60.mp4`。

附件只保留 90 天。过期了，或者游戏更新了想要新的，就在同一页点 “Run workflow” 重新渲染；那里也能选英文字幕。

## 拿到程序，自己录

1. 登录 GitHub，打开 <https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/actions/workflows/demo.yml>，点最上面那次打绿勾的运行。
2. 拉到那一页的最底下，在 Artifacts 里下载自己系统的那一个：`Clawd_Tamagotchi_demo_mac.zip`、`…_windows_x64.zip` 或 `…_linux_x64.tar.gz`。名字以 `report-` 开头的是检查报告，不用管。
3. 解压，打开。程序没有买签名，第一次打开会被系统拦一下：
   * macOS：双击一次，再到“系统设置 → 隐私与安全性”最下面点“仍要打开”。
   * Windows：点“更多信息 → 仍要运行”。

附件只保留 90 天，过期了就在同一页点 “Run workflow” 重新打一份。它不进 Release，也不读、不写你玩游戏的存档。

## 录

* **画面**：60 帧。游戏的画面是 640×360，录制的分辨率取它的整数倍，像素的边缘才锐利：1920×1080 是三倍，2560×1440 是四倍。
  * 1080p、1440p 或 4K 的屏幕：按 F11 全屏（Mac 用 Control+Command+F），直接录整个屏幕。
  * 笔记本屏幕：比例对不上，用窗口更好。标题页“设置”里的窗口大小都是整数倍，录窗口，再把标题栏裁掉。
* **声音**：录屏软件里要打开“系统声音”。OBS 在 Windows 上是“桌面音频”；在 Mac 上用来源“macOS 屏幕采集”，它连声音一起录（macOS 13 以上）。先录十秒听一下再正式录。
* **过程**：标题页停几秒，按空格选“继续”，然后手离开鼠标和键盘，它自己会点。画面里出现的箭头也是它的。
* 换别的窗口到前面，它也照样演、照样出声。

演的时候可以按：

* 空格：停住，再按一次接着演
* → ：跳到下一段
* ← ：这一段从头来；刚开头时按，回到上一段
* H：字幕收起来或放出来（想自己配字幕时用）
* N：静音（想自己配乐时用）
* F12（Mac 要连 fn 一起按）：把这一刻存成图片，可以当封面。先按空格停住，再按 H 收起字幕，存出来最干净
* Esc：结束，回到标题页

F12 的图片存在 `photos` 文件夹里：

* macOS：`~/Library/Application Support/ClawdTamagotchi Demo/photos`
* Windows：`%AppData%\ClawdTamagotchi Demo\photos`
* Linux：`~/.config/ClawdTamagotchi Demo/photos`

录坏了一段不用从头来：按 ← 重演那一段，剪的时候接上就行。每次演的几乎一样，只有夜宵摊的客人会换，那一段会长几秒或短几秒。

## 十五段

演示程序从按下“继续”算起，一共 8:12（英文 8:05）；成片连头尾的标题画面一共 8:24：

| 段 | 演示程序 | 成片 |
|---|---|---|
| 开场 | 0:00 | 0:08 |
| 家 | 0:28 | 0:36 |
| 光和天气 | 1:01 | 1:09 |
| 种田 | 1:40 | 1:49 |
| 厨房 | 2:05 | 2:14 |
| 钓鱼 | 2:40 | 2:48 |
| 硅矿深处 | 3:03 | 3:11 |
| 街机厅 | 3:26 | 3:34 |
| 夜宵摊 | 4:03 | 4:11 |
| 衣柜 | 4:25 | 4:29 |
| 邻居和节日 | 4:49 | 4:53 |
| 生日 | 5:44 | 5:48 |
| 拍照和画画 | 6:15 | 6:19 |
| 你不在的时候 | 6:53 | 6:58 |
| 晚安 | 7:40 | 7:44 |

---

A program for making videos: "continue" on the title begins a show in which the game plays itself, with words, music and sound, and comes back to the title at the end. The words are English when the language in the settings is English.

* The finished video (1920×1080, 60 pictures a second, with sound): sign in to GitHub, open the newest green run of the workflow [`movie`](https://github.com/Chaosnap/Clawd_Tamagotchi_Desktop/actions/workflows/movie.yml), Artifacts at the bottom of the page. “Run workflow” on the same page makes a new one, with English words, too.
* Get the program: sign in to GitHub, open the newest green run of the workflow `demo` (the link above), Artifacts at the bottom of the page, `Clawd_Tamagotchi_demo_…` (not `report-…`). It is not part of any release, and it neither reads nor writes your worlds.
* Record 60 pictures a second at a whole multiple of 640×360 (1920×1080, 2560×1440), and switch on the sound of the system in the recorder (OBS on a Mac: the source “macOS Screen Capture” takes it along).
* Space holds the picture, → next chapter, ← this chapter again (at its beginning: the one before), H words, N sound, F12 (on a Mac with fn) a picture of this moment (folder `photos`, see above), Esc back to the title.
