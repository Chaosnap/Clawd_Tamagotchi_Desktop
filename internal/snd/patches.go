package snd

// The instruments.
var patches = map[string]*patch{
	// struck
	"rhodes": {gain: 0.34, a: 0.002, ring: 0.16, rev: 0.22, cho: 0.35, hard: 1.1, trem: 0.12, rate: 4.2,
		part: []partial{{1, 1, 1.5, 1, 0.9, 0.7}, {1.002, 0.28, 0.8, 14, 0.7, 0.05}, {2, 0.1, 0.8, 0, 0, 1}}},
	"wurli": {gain: 0.33, a: 0.002, ring: 0.12, rev: 0.18, cho: 0.2, hard: 1.4, trem: 0.3, rate: 5.4,
		part: []partial{{1, 1, 1.1, 2, 1.1, 0.35}, {3, 0.14, 0.4, 0, 0, 1}, {1, 0.2, 0.3, 7, 0.8, 0.04}}},
	"felt": {gain: 0.4, a: 0.004, ring: 0.3, rev: 0.34, noise: 0.16, hard: 0.6,
		part: []partial{{1, 1, 1.9, 1, 0.22, 0.5}, {2.001, 0.34, 1.1, 0, 0, 1}, {3.004, 0.13, 0.7, 0, 0, 1}, {4.01, 0.06, 0.45, 0, 0, 1}, {1.003, 0.35, 1.4, 0, 0, 1}}},
	"piano": {gain: 0.34, a: 0.001, ring: 0.2, rev: 0.26, noise: 0.22, hard: 1.2,
		part: []partial{{1, 1, 1.7, 1, 0.55, 0.35}, {2.002, 0.5, 1.1, 1, 0.3, 0.2}, {3.007, 0.26, 0.75, 0, 0, 1}, {4.018, 0.15, 0.5, 0, 0, 1}, {5.03, 0.09, 0.34, 0, 0, 1}, {1.0025, 0.4, 1.3, 0, 0, 1}}},
	"box": {gain: 0.38, oct: 1, rev: 0.42, noise: 0.12, hard: 0.7,
		part: []partial{{1, 1, 1.0, 0, 0, 1}, {2.003, 0.1, 0.5, 0, 0, 1}, {4.02, 0.08, 0.22, 0, 0, 1}, {6.27, 0.16, 0.08, 0, 0, 1}}},
	"celesta": {gain: 0.34, oct: 1, rev: 0.36, noise: 0.08, hard: 0.7,
		part: []partial{{1, 1, 0.8, 1, 0.35, 0.12}, {4, 0.18, 0.28, 0, 0, 1}, {1.002, 0.3, 1.1, 0, 0, 1}}},
	"glock": {gain: 0.3, oct: 1, rev: 0.4, hard: 0.7,
		part: []partial{{1, 1, 1.3, 0, 0, 1}, {2.756, 0.3, 0.5, 0, 0, 1}, {5.404, 0.18, 0.22, 0, 0, 1}, {8.933, 0.08, 0.1, 0, 0, 1}}},
	"kalimba": {gain: 0.42, rev: 0.3, noise: 0.2, hard: 1,
		part: []partial{{1, 1, 0.62, 0, 0, 1}, {5.42, 0.16, 0.07, 0, 0, 1}, {1.004, 0.25, 0.8, 0, 0, 1}, {9.1, 0.05, 0.03, 0, 0, 1}}},
	"marimba": {gain: 0.46, rev: 0.24, noise: 0.12, hard: 1.1,
		part: []partial{{1, 1, 0.3, 0, 0, 1}, {3.93, 0.24, 0.09, 0, 0, 1}, {9.24, 0.07, 0.03, 0, 0, 1}}},
	"vibes": {gain: 0.36, rev: 0.34, trem: 0.38, rate: 4.6, hard: 0.8, ring: 0.7,
		part: []partial{{1, 1, 2.0, 0, 0, 1}, {4, 0.16, 0.6, 0, 0, 1}, {10.1, 0.05, 0.12, 0, 0, 1}}},
	"steel": {gain: 0.32, rev: 0.3, cho: 0.2, hard: 1.2,
		part: []partial{{1, 1, 0.55, 2, 0.7, 0.16}, {2.002, 0.42, 0.4, 0, 0, 1}, {3.01, 0.16, 0.22, 0, 0, 1}, {4.07, 0.08, 0.14, 0, 0, 1}}},
	"bell": {gain: 0.26, rev: 0.5, hard: 0.8,
		part: []partial{{0.5, 0.3, 3.2, 0, 0, 1}, {1, 1, 2.4, 0, 0, 1}, {1.19, 0.32, 1.7, 0, 0, 1}, {2, 0.5, 1.4, 0, 0, 1}, {2.51, 0.24, 0.8, 0, 0, 1}, {3.01, 0.2, 0.6, 0, 0, 1}}},
	"bowl": {gain: 0.34, a: 0.03, rev: 0.6,
		part: []partial{{1, 1, 4.2, 0, 0, 1}, {1.004, 0.6, 4.4, 0, 0, 1}, {2.71, 0.3, 2.6, 0, 0, 1}, {5.1, 0.1, 1.2, 0, 0, 1}}},
	"toy": {gain: 0.34, rev: 0.2, noise: 0.25, hard: 1,
		part: []partial{{1, 1, 0.42, 3, 0.5, 0.05}, {2.9, 0.3, 0.16, 0, 0, 1}, {5.8, 0.12, 0.06, 0, 0, 1}}},
	"block": {gain: 0.5, rev: 0.2, noise: 0.3, part: []partial{{1, 1, 0.05, 0, 0, 1}, {2.6, 0.4, 0.03, 0, 0, 1}}},

	// plucked
	"guitar":   {kind: plucked, gain: 0.56, bright: 0.42, t60: 2.4, pos: 0.18, ring: 0.12, rev: 0.22, cho: 0.06},
	"steelg":   {kind: plucked, gain: 0.44, bright: 0.72, t60: 3.2, pos: 0.13, ring: 0.12, rev: 0.24, cho: 0.14},
	"uke":      {kind: plucked, gain: 0.5, bright: 0.5, t60: 1.2, pos: 0.24, ring: 0.09, rev: 0.18},
	"harp":     {kind: plucked, gain: 0.6, bright: 0.5, t60: 3.4, pos: 0.38, rev: 0.42},
	"zheng":    {kind: plucked, gain: 0.46, bright: 0.8, t60: 3.6, pos: 0.07, bend: 0.35, rev: 0.36},
	"pipa":     {kind: plucked, gain: 0.46, bright: 0.86, t60: 0.9, pos: 0.1, bend: 0.2, rev: 0.24},
	"banjo":    {kind: plucked, gain: 0.42, bright: 0.92, t60: 0.7, pos: 0.09, rev: 0.16},
	"pizz":     {kind: plucked, gain: 0.62, bright: 0.24, t60: 0.5, pos: 0.3, rev: 0.36},
	"upright":  {kind: plucked, gain: 0.72, bright: 0.2, t60: 1.7, pos: 0.32, ring: 0.07, rev: 0.05},
	"pickbass": {kind: plucked, gain: 0.42, bright: 0.5, t60: 2.4, pos: 0.16, ring: 0.06, rev: 0.03},

	// blown: a sine with a few overtones and breath
	"flute":    {kind: blown, gain: 0.2, harm: [4]float32{0.3, 0.1, 0.04, 0}, breath: 0.16, a: 0.05, d: 0.3, s: 0.86, r: 0.07, vib: 0.16, rate: 5, wait: 0.28, rev: 0.36, del: 0.12},
	"ocarina":  {kind: blown, gain: 0.235, harm: [4]float32{0.07, 0.05, 0, 0}, breath: 0.07, a: 0.035, d: 0.3, s: 0.9, r: 0.06, vib: 0.13, rate: 5.4, wait: 0.3, rev: 0.36, del: 0.14},
	"whistle":  {kind: blown, gain: 0.15, oct: 1, harm: [4]float32{0.02, 0, 0, 0}, breath: 0.12, a: 0.03, d: 0.2, s: 0.9, r: 0.05, vib: 0.22, rate: 5.8, wait: 0.2, rev: 0.4, del: 0.16},
	"recorder": {kind: blown, gain: 0.175, harm: [4]float32{0.14, 0.26, 0.04, 0.06}, breath: 0.06, a: 0.02, d: 0.2, s: 0.9, r: 0.05, vib: 0.08, rate: 5, wait: 0.4, rev: 0.3},
	"dizi":     {kind: blown, gain: 0.17, harm: [4]float32{0.55, 0.4, 0.24, 0.16}, breath: 0.22, a: 0.03, d: 0.3, s: 0.85, r: 0.06, vib: 0.22, rate: 5.6, wait: 0.22, rev: 0.4, del: 0.1},
	"organ":    {kind: blown, gain: 0.12, harm: [4]float32{0.7, 0.45, 0.35, 0.15}, a: 0.008, s: 1, r: 0.05, vib: 0.1, rate: 6.2, trem: 0.16, rev: 0.3, cho: 0.4},
	"glass":    {kind: blown, gain: 0.1, harm: [4]float32{0.04, 0.1, 0, 0}, a: 0.5, s: 1, r: 1.2, trem: 0.3, rate: 3.6, rev: 0.6, cho: 0.3},

	// waves
	"pad": {kind: waves, gain: 0.095, tone: []tone{{w: wSaw, semi: -0.09, level: 1, pan: -0.7}, {w: wSaw, semi: 0.08, level: 1, pan: 0.7}, {w: wTri, semi: -12, level: 0.7}}, cut: 620, q: 0.7, track: 0.35,
		a: 0.7, s: 1, r: 0.9, rev: 0.5, cho: 0.5},
	"warm": {kind: waves, gain: 0.105, tone: []tone{{w: wTri, semi: -0.06, level: 1, pan: -0.6}, {w: wTri, semi: 0.06, level: 1, pan: 0.6}, {w: wSaw, level: 0.25}}, cut: 900, q: 0.7, track: 0.4,
		a: 0.45, s: 1, r: 0.6, rev: 0.4, cho: 0.5},
	"air": {kind: waves, gain: 0.1, tone: []tone{{w: wSaw, semi: 11.94, level: 0.5, pan: -0.8}, {w: wSaw, semi: 0.07, level: 0.8, pan: 0.8}, {w: wNoise, level: 0.16}}, cut: 1500, q: 0.8, track: 0.3,
		a: 1.1, s: 1, r: 1.4, rev: 0.7, cho: 0.4},
	"strings": {kind: waves, gain: 0.1, tone: []tone{{w: wSaw, semi: -0.07, level: 1, pan: -0.6}, {w: wSaw, semi: 0.05, level: 1, pan: 0.5}, {w: wSaw, semi: 0.12, level: 0.6}}, cut: 1900, q: 0.7, track: 0.45,
		a: 0.18, s: 1, r: 0.32, vib: 0.07, rate: 5.2, wait: 0.3, rev: 0.45, cho: 0.25},
	"cello": {kind: waves, gain: 0.2, tone: []tone{{w: wSaw, level: 1}, {w: wSaw, semi: 0.05, level: 0.5}}, cut: 1100, q: 0.9, track: 0.4, a: 0.1, s: 1, r: 0.2, vib: 0.14, rate: 5, wait: 0.25, rev: 0.4},
	"erhu":  {kind: waves, gain: 0.17, tone: []tone{{w: wSaw, level: 1}, {w: wPulse, duty: 0.3, level: 0.3}}, cut: 2100, q: 1.6, track: 0.3, a: 0.07, d: 0.4, s: 0.85, r: 0.12, vib: 0.32, rate: 5.8, wait: 0.16, rev: 0.4, del: 0.12},
	"reed":  {kind: waves, gain: 0.17, tone: []tone{{w: wPulse, duty: 0.5, level: 1}}, cut: 1300, q: 0.8, track: 0.6, a: 0.03, d: 0.3, s: 0.85, r: 0.07, vib: 0.09, rate: 5, wait: 0.35, rev: 0.32},
	"accordion": {kind: waves, gain: 0.12, tone: []tone{{w: wPulse, duty: 0.32, semi: -0.08, level: 1, pan: -0.4}, {w: wPulse, duty: 0.32, semi: 0.09, level: 1, pan: 0.4}}, cut: 2500, q: 0.7, track: 0.4,
		a: 0.04, s: 1, r: 0.07, rev: 0.22},
	"brass": {kind: waves, gain: 0.15, tone: []tone{{w: wSaw, semi: -0.04, level: 1, pan: -0.3}, {w: wSaw, semi: 0.05, level: 1, pan: 0.3}}, cut: 620, q: 0.8, track: 0.5, open: 1.7, close: 0.35,
		a: 0.035, d: 0.4, s: 0.8, r: 0.09, vib: 0.08, rate: 5, wait: 0.4, rev: 0.3},
	"suona": {kind: waves, gain: 0.13, tone: []tone{{w: wPulse, duty: 0.16, level: 1}, {w: wSaw, semi: 0.05, level: 0.4}}, cut: 3300, q: 2.2, track: 0.2, a: 0.02, s: 1, r: 0.06, vib: 0.3, rate: 6.4, wait: 0.12, rev: 0.34},
	"hum":   {kind: waves, gain: 0.2, tone: []tone{{w: wPulse, duty: 0.3, semi: -0.05, level: 1, pan: -0.3}, {w: wPulse, duty: 0.3, semi: 0.06, level: 0.8, pan: 0.3}}, cut: 640, q: 2.4, track: 0.15, a: 0.09, s: 1, r: 0.16, vib: 0.14, rate: 5, wait: 0.2, rev: 0.5, cho: 0.4},

	// little machines
	"square": {kind: waves, gain: 0.11, tone: []tone{{w: wPulse, duty: 0.5, level: 1}}, cut: 9000, q: 0.7, a: 0.002, d: 0.25, s: 0.6, r: 0.04, vib: 0.12, rate: 6, wait: 0.2, rev: 0.12, del: 0.14},
	"pulse":  {kind: waves, gain: 0.12, tone: []tone{{w: wPulse, duty: 0.25, level: 1}}, cut: 9000, q: 0.7, a: 0.002, d: 0.2, s: 0.5, r: 0.04, vib: 0.14, rate: 6, wait: 0.18, rev: 0.14, del: 0.18},
	"thin":   {kind: waves, gain: 0.12, tone: []tone{{w: wPulse, duty: 0.125, level: 1}}, cut: 8000, q: 0.7, a: 0.002, d: 0.12, s: 0.3, r: 0.04, rev: 0.14, del: 0.2},
	"blip":   {kind: waves, gain: 0.13, tone: []tone{{w: wPulse, duty: 0.25, level: 1}}, cut: 6000, q: 0.7, a: 0.001, d: 0.07, s: 0, r: 0.03, rev: 0.12, del: 0.22},
	"trib":   {kind: waves, gain: 0.26, tone: []tone{{w: wTri, level: 1}}, cut: 3500, q: 0.7, a: 0.002, d: 0.5, s: 0.7, r: 0.03},
	"synth":  {kind: waves, gain: 0.12, tone: []tone{{w: wSaw, semi: -0.09, level: 1, pan: -0.5}, {w: wSaw, semi: 0.09, level: 1, pan: 0.5}, {w: wPulse, duty: 0.3, level: 0.5}}, cut: 1700, q: 1.1, track: 0.5, open: 1.4, close: 0.4, a: 0.006, d: 0.4, s: 0.7, r: 0.1, vib: 0.12, rate: 5.6, wait: 0.25, rev: 0.26, del: 0.24, cho: 0.2},
	"pluck":  {kind: waves, gain: 0.17, tone: []tone{{w: wSaw, semi: -0.05, level: 1, pan: -0.4}, {w: wPulse, duty: 0.4, semi: 0.05, level: 0.8, pan: 0.4}}, cut: 420, q: 1.6, track: 0.5, open: 3.4, close: 0.09, a: 0.002, d: 0.22, s: 0, r: 0.08, rev: 0.26, del: 0.26},
	"stab":   {kind: waves, gain: 0.1, tone: []tone{{w: wSaw, semi: -0.1, level: 1, pan: -0.7}, {w: wSaw, semi: 0.1, level: 1, pan: 0.7}, {w: wPulse, duty: 0.3, semi: 12, level: 0.3}}, cut: 700, q: 1, track: 0.4, open: 2.2, close: 0.14, a: 0.004, d: 0.3, s: 0.2, r: 0.1, rev: 0.3, del: 0.16},
	"sbass":  {kind: waves, gain: 0.2, tone: []tone{{w: wSaw, level: 0.7}, {w: wPulse, duty: 0.4, semi: -0.04, level: 0.5}, {w: wSine, level: 0.8}}, cut: 240, q: 1.2, track: 0.4, open: 2, close: 0.12, a: 0.003, d: 0.5, s: 0.7, r: 0.05},
	"sub":    {kind: waves, gain: 0.23, tone: []tone{{w: wSine, level: 1}, {w: wTri, level: 0.7}}, cut: 700, q: 0.7, track: 0.3, a: 0.006, d: 0.8, s: 0.8, r: 0.06},
	"acid":   {kind: waves, gain: 0.15, tone: []tone{{w: wSaw, level: 1}}, cut: 260, q: 5, track: 0.3, open: 2.8, close: 0.13, a: 0.002, d: 0.3, s: 0.4, r: 0.04, rev: 0.06},
}

// The drums; f is in hertz.
const drumTable = `
kick: sin f=180,54 s=.035 a=.001 d=.13 n=.45 v=1 ; noise lp=2600 d=.007 v=.5 rnd=0
kickm: sin f=150,58 s=.045 a=.001 d=.1 n=.34 v=1 ; noise lp=1500 d=.008 v=.5 rnd=0
kickb: sin f=240,52 s=.035 a=.001 d=.15 n=.5 v=.8 ; tri f=400,60 s=.012 d=.03 v=.4 ; noise lp=5000 d=.005 v=.3
snare: noise hp=1300 lp=8500 d=.07 v=.38 ; tri f=240,180 s=.02 d=.055 v=.4
snareb: noise bp=2200 q=.6 d=.11 v=.7 ; tri f=230,170 s=.02 d=.08 v=.45 ; noise hp=5000 d=.03 v=.3
brush: noise bp=3400 q=.5 a=.012 d=.075 v=.34
sweep_: noise bp=2600,4200,2600 q=.7 n=.34 v=0,.17,0
rim: tri f=1750 d=.012 v=.5 ; sin f=520 d=.018 v=.4 ; noise hp=3000 d=.006 v=.3
hat: noise hp=7600 d=.022 v=.3
hato: noise hp=7000 d=.13 v=.26
shaker: noise bp=6800 q=.8 a=.018 d=.03 v=.32
ride: noise bp=8200 q=1.2 d=.24 v=.13 ; pul f=5230 duty=.3 hp=6000 d=.12 v=.05 ; sin f=6900 d=.05 v=.08
crash: noise hp=4200 d=.5 v=.3 ; noise bp=8000 q=1 d=.8 v=.2
splash_: noise hp=5200 d=.22 v=.26
clap: noise bp=1500 q=1 d=.008 v=.7 x=3/.011 ; noise bp=1700 q=.9 at=.033 d=.07 v=.6
snap: noise bp=2600 q=2.4 d=.022 v=.9 ; sin f=1700 d=.01 v=.2
tamb: noise hp=8000 d=.05 v=.24 ; pul f=7800 duty=.4 hp=6500 d=.04 v=.1
wood: tri f=920 d=.026 v=.6 ; sin f=2300 d=.01 v=.2
woodl: tri f=620 d=.032 v=.6 ; sin f=1560 d=.012 v=.2
tomh: sin f=230,170 s=.05 d=.15 v=.6 ; noise lp=1800 d=.01 v=.2
tom: sin f=170,118 s=.05 d=.18 v=.6 ; noise lp=1500 d=.01 v=.2
toml: sin f=130,84 s=.06 d=.24 v=.65 ; noise lp=1300 d=.012 v=.2
conga: sin f=330,292 s=.02 d=.1 v=.65 ; noise bp=2200 q=1 d=.008 v=.35
congal: sin f=214,190 s=.02 d=.14 v=.7 ; noise bp=1500 q=1 d=.01 v=.3
bongo: sin f=520,470 s=.015 d=.055 v=.6 ; noise bp=3000 q=1 d=.006 v=.3
clave: sin f=2480 d=.03 v=.42
cowbell: pul f=562 duty=.5 bp=1400 q=1 d=.05 v=.4 ; pul f=845 duty=.5 bp=1900 q=1 d=.05 v=.4
trian: sin f=5200 d=.5 v=.09 ; sin f=7840 d=.34 v=.06 ; sin f=11100 d=.2 v=.04
trianm: sin f=5200 d=.03 v=.12 ; sin f=7840 d=.03 v=.06
chime: sin f=2100 d=.5 v=.07 x=9/.045/2/.93 rnd=0
taiko: sin f=190,88 s=.045 d=.2 v=.62 ; noise lp=900 d=.03 v=.45 ; noise bp=2000 q=1 d=.008 v=.3
taikor: tri f=720 d=.03 v=.5 ; noise bp=1900 q=1.4 d=.012 v=.6
gong: sin f=196 fm=1.41/3 a=.01 d=1.5 n=4 v=.34 ; sin f=262 fm=2.13/2.4 a=.03 d=1 n=3 v=.18 ; noise bp=3400 q=.6 a=.05 d=.7 v=.12
gongs: sin f=560,640 s=.09 fm=1.52/1.6 d=.34 v=.34 ; noise bp=4200 q=.8 d=.1 v=.12
cymc: noise bp=5200 q=.5 d=.16 v=.42 ; pul f=3100 fm=1.37/2 hp=3500 d=.13 v=.12
sleigh: noise bp=9200 q=2 d=.035 v=.36 x=2/.03/0/.6 ; sin f=6400 d=.04 v=.05
crackle: noise hp=2400 lp=7000 d=.002 v=.2 x=3/.09/0/.7
anvil: sin f=1420 fm=2.76/2 d=.16 v=.3 ; sin f=3890 d=.08 v=.12 ; noise hp=4000 d=.006 v=.3
steam_: noise bp=5200 q=.7 a=.02 d=.09 v=.3
glitch_: pul f=1800,300 duty=.3 sh=9 n=.05 v=.24
beep_: sin f=1760 n=.05 a=.003 v=.22
zap_: saw f=1800,120 s=.03 d=.05 v=.28 lp=5000
heart_: sin f=70,48 s=.05 d=.09 v=.9 ; sin f=62,44 s=.05 at=.19 d=.1 v=.6
drip_: sin f=900,1900 n=.045 a=.002 v=.3,.24,0 rev=.6
`
