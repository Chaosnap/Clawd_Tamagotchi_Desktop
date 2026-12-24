#!/usr/bin/env python3
"""Records every tune and every effect into assets/music and assets/sounds, so that one can listen to them without the game, and writes
the list of the tunes. The game itself plays the scores in internal/snd and needs none of these files.

    python3 tools/record.py          on a Mac; Go, afconvert (part of macOS) and ffmpeg are needed
"""
import os
import re
import shutil
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RIGHTS = "(c) 2026 Chaosnap. All rights reserved."

# tunes that are not on a record in the game: Chinese name | English name | where
PLACES = """
autumn|秋天|Autumn|秋天的野外
bath|泡着|In Hot Water|温泉
birthday|你的生日|Your Birthday|生日那天
books|小声点|Quiet, Please|图书馆
carol|雪夜|Snowy Night|圣诞前后
circuit|接上了|It Lights Up|电路谜题
claw|差一点|Almost|抓娃娃机
cottage|别人家|Somebody Else's House|小苔、阿蕨和奥托的家
darts|三零一|Three Hundred and One|飞镖
easel|六十四乘四十四|Sixty-four by Forty-four|画画
evening|傍晚|Evening|傍晚的野外
farm|翻地|Turning the Soil|牧场
feast|大家都来|Everybody Came|节日的会场
graves|旧文件|Old Files|墓园
hunt|第一波|First Wave|捉虫行动
kitchen|火候|Medium Heat|做菜
lake|湖边|By the Lake|湖和水边
lantern|灯会|Lanterns|元宵、七夕、中秋
lighthouse|一圈十秒|Ten Seconds a Turn|灯塔
lion|六条腿的狮子|A Lion with Six Legs|舞狮
mine|往下|Down|硅矿深处
morning|早上|Morning|清晨的野外
newyear|红纸|Red Paper|除夕和春节
plaza|广场|The Plaza|小镇广场
reveal|玻璃外面|Outside the Glass|晶片和先知
runner|横着跑|Running Sideways|螃蟹快跑
shop|欢迎光临|Come In|各家小店
spring|春天|Spring|春天的野外
summer|夏天|Summer|夏天的野外
tank|沙子|Grains|粒子沙盒
voyage|气球和包裹|A Balloon and a Parcel|开场
wet|屋檐下|Under the Roof|下雨的野外
winter|冬天|Winter|冬天的野外
wood|树底下|Under the Trees|森林
workshop|螺丝拧紧|Tightened|工坊
"""


def names():
    with open(os.path.join(HERE, "internal", "game", "music.go"), encoding="utf-8") as f:
        s = f.read()
    s = s[s.index("var songList"):]
    s = s[:s.index("\n}\n")]
    d = {i: (zh, en, "唱片") for i, en, zh in re.findall(r'\{"(\w+)", T\("([^"]*)", "([^"]*)"\)', s)}
    for q in PLACES.strip().split("\n"):
        i, zh, en, where = q.split("|")
        d[i] = (zh, en, where)
    return d


def pack(job):
    wav, out, kind, rate, title, album = job
    raw = wav[:-4] + ".raw.m4a"
    subprocess.run(["afconvert", "-f", "m4af", "-d", kind, "-b", str(rate), "-q", "127", wav, raw], check=True)
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", raw, "-map_metadata", "-1", "-c", "copy", "-fflags", "+bitexact", "-flags", "+bitexact", "-movflags", "+faststart", "-metadata", "title=" + title,
                    "-metadata", "artist=Chaosnap", "-metadata", "album=" + album, "-metadata", "copyright=" + RIGHTS, out], check=True)


def main():
    called = names()
    tmp = tempfile.mkdtemp()
    subprocess.run(["go", "run", "./cmd/jukebox", tmp, "-record"], cwd=HERE, check=True)
    jobs, table = [], []
    for sub, kind, rate in (("music", "aach", 48000), ("sounds", "aac ", 96000)):
        to = os.path.join(HERE, "assets", sub)
        shutil.rmtree(to, ignore_errors=True)
        os.makedirs(to)
        for f in sorted(os.listdir(os.path.join(tmp, sub))):
            name, wav = f[:-4], os.path.join(tmp, sub, f)
            zh, en, where = called.get(name, (name, name, ""))
            if sub == "music":
                if name not in called:
                    raise SystemExit("no name for the tune " + name)
                n = (os.path.getsize(wav) - 44) // 192000
                table.append(f"| [`{name}.m4a`]({name}.m4a) | {zh} | {en} | {where} | {n // 60}:{n % 60:02d} |")
            jobs.append((wav, os.path.join(to, name + ".m4a"), kind, rate, zh + " / " + en if zh != en else name, "Clawd Tamagotchi" + ("" if sub == "music" else ": sounds")))
    with ThreadPoolExecutor(6) as p:
        list(p.map(pack, jobs))
    shutil.rmtree(tmp)
    with open(os.path.join(HERE, "assets", "music", "README.md"), "w", encoding="utf-8") as f:
        f.write("# 音乐 / Music\n\n这些是录下来给人听的。游戏自己按 `internal/snd/` 里的乐谱现场演奏，不读这些文件；夜里、下雨、进屋时还会换乐器和音色。\n"
                "音效和环境声在 [`../sounds/`](../sounds)。用 `python3 tools/record.py` 重新录。\n\n"
                "Recordings for listening. The game plays the scores in `internal/snd/` itself and does not read these files.\n\n"
                "**© 2026 Chaosnap。保留所有权利 / All rights reserved.** 见 [`LICENSE-ASSETS.md`](../../LICENSE-ASSETS.md)。\n\n"
                "| 文件 | 曲名 | Title | 在哪里听到 | 长度 |\n|---|---|---|---|---|\n" + "\n".join(table) + "\n")
    print(len(table), "tunes,", len(jobs) - len(table), "sounds")


if __name__ == "__main__":
    main()
