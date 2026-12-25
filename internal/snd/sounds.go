package snd

// The effects. Everything is made of a few waves and noise; nothing is recorded.
const soundTable = `
// menus: soft, short, all in the same key
click: tri f=760,560 s=.01 d=.016 v=.4 ; noise bp=3000 q=1.2 d=.004 v=.25 rnd=.3 gain=0.776
tick: noise bp=3400 q=2.5 d=.005 v=.5 ; tri f=1500 d=.007 v=.2 rnd=.4 gain=0.692
tock: noise bp=1900 q=2.5 d=.007 v=.5 ; tri f=980 d=.011 v=.24 rnd=.4 gain=0.684
key: noise bp=2300 q=1.5 d=.006 v=.5 ; noise bp=900 q=1.4 at=.013 d=.012 v=.34 ; tri f=430 d=.008 v=.16 rnd=2.2 gain=1.012
tab: @marimba note=72 v=.62 n=.1 ; noise bp=2600 q=1 d=.012 v=.14 rnd=0 gain=0.733
ok: @marimba note=72 v=.74 n=.1 ; @marimba note=79 at=.07 v=.76 n=.15 ; @glock note=67 at=.07 v=.42 rnd=0 rev=.3 gain=0.624
back: @marimba note=74 v=.66 n=.1 ; @marimba note=67 at=.06 v=.64 n=.12 rnd=0 gain=0.912
no: tri f=196,172 d=.05 v=.6 x=2/.1 lp=1100 rnd=0 gain=1.778
page: noise bp=1700,4300,2600 q=.7 n=.17 v=0,.34,.06,0 ; noise bp=3400 q=1 at=.13 d=.018 v=.26 rnd=1 gain=0.638
paper: noise bp=3300,2300 q=.6 n=.14 v=.05,.3,.08,.2,0 rnd=1.5 gain=0.724
idea: @vibes note=79 v=.8 n=.2 ; @vibes note=86 at=.09 v=.84 n=.4 ; @glock note=74 at=.09 v=.5 rnd=0 rev=.5 gain=0.617
star: @celesta note=72 v=.72 ; @celesta note=76 at=.05 v=.74 ; @celesta note=79 at=.1 v=.78 ; @glock note=72 at=.15 v=.6 rnd=.1 rev=.6 gain=0.550
level: @box note=60 v=.8 ; @box note=64 at=.08 v=.8 ; @box note=67 at=.16 v=.82 ; @box note=72 at=.24 v=.9 rnd=0 rev=.4 gain=0.617
levelup: @harp note=60 x=8/.05/2.4/1 v=.8 ; @brass note=72 at=.42 n=.7 v=.6 ; @brass note=76 at=.42 n=.7 v=.56 ; @brass note=79 at=.42 n=.7 v=.6 ; @glock note=72 at=.42 v=.7 ; @glock note=79 at=.54 v=.7 ; sin f=2100 at=.42 d=.4 v=.05 x=9/.05/2/.93 rnd=0 rev=.5 duck=.55 gain=0.776
fanfare: @brass note=67 n=.11 v=.72 ; @brass note=72 at=.13 n=.11 v=.74 ; @brass note=76 at=.26 n=.11 v=.76 ; @brass note=79 at=.39 n=.62 v=.82 ; @brass note=76 at=.39 n=.62 v=.6 ; @brass note=72 at=.39 n=.62 v=.6 ; sin f=150,96 s=.05 at=.39 d=.2 v=.7 ; noise hp=5000 at=.39 d=.3 v=.22 ; @glock note=79 at=.39 v=.6 rnd=0 rev=.5 duck=.7 gain=1.109
happy: @ocarina note=79 n=.07 v=.8 ; @ocarina note=83 at=.09 n=.07 v=.82 ; @ocarina note=86 at=.18 n=.16 v=.86 rnd=.2 rev=.4 gain=0.741
coin: sin f=3120 d=.07 v=.24 ; sin f=4710 d=.05 v=.14 ; noise hp=5000 d=.004 v=.3 ; sin f=2380 at=.055 d=.16 v=.32 ; sin f=3580 at=.055 d=.1 v=.18 ; sin f=6150 at=.055 d=.05 v=.08 rnd=.6 rev=.2 gain=0.398
magic: sin f=880 d=.24 v=.14 x=10/.04/2/.95 ; sin f=1320 at=.02 d=.2 v=.08 x=10/.04/2/.95 ; noise bp=2600,9000 q=1.4 n=.6 v=0,.16,.1,0 rnd=.5 rev=1 gain=0.394
boot: tri f=262 d=.1 v=.4 ; pul f=523 duty=.25 at=.09 d=.07 v=.16 x=4/.09/4.5 ; @celesta note=72 at=.5 v=.8 ; noise lp=700 n=1 v=0,.14,.05,0 rnd=0 rev=.3 gain=0.684
shutter: noise bp=3500 q=1 d=.012 v=.9 ; sin f=900 d=.008 v=.4 ; noise bp=2200 q=1 at=.075 d=.018 v=.8 ; tri f=300 at=.075 d=.012 v=.4 rnd=.1 gain=0.716

// feet
step: noise bp=1500 q=.8 a=.003 d=.02 v=.34 ; noise bp=3600 q=1 at=.02 d=.01 v=.12 rnd=2 gain=0.989
step_path: noise bp=1500 q=.8 a=.003 d=.02 v=.34 ; noise bp=3600 q=1 at=.02 d=.01 v=.12 rnd=2 gain=0.989
step_grass: noise bp=2600 q=.7 a=.006 d=.022 v=.26 ; noise lp=500 d=.015 v=.3 rnd=2 gain=0.944
step_sand: noise bp=1700 q=.6 a=.01 d=.035 v=.3 rnd=2 gain=0.716
step_wood: sin f=190,145 d=.022 v=.5 ; noise bp=1000 q=1.2 d=.01 v=.34 rnd=2 gain=0.933
step_stone: noise bp=2300 q=1.4 d=.009 v=.5 ; sin f=430,310 d=.01 v=.26 rnd=2 gain=0.851
step_snow: noise bp=1300,1900 q=.9 n=.1 v=.1,.42,.2,.3,0 sh=5 rnd=2 gain=0.245
hop: sin f=240,430 n=.075 v=.5,.4,0 ; noise lp=900 d=.01 v=.2 rnd=1 gain=0.708
jump: sin f=260,640 n=.11 v=.5,.4,0 ; noise bp=900 q=1 d=.02 v=.16 rnd=.7 gain=0.661
land: sin f=170,82 s=.02 d=.04 v=.8 ; noise lp=1000 d=.025 v=.5 rnd=1 gain=1.545
skate: noise bp=3800,5200,3600 q=1 n=.3 v=0,.34,0 rnd=2 gain=0.813
scrub: noise bp=2100 q=.9 n=.1 v=0,.42,0 x=3/.12 rnd=1 gain=0.881

// blows and bursts
bonk: sin f=540,310 s=.02 d=.06 v=.8 ; tri f=1080,620 s=.02 d=.03 v=.3 ; noise lp=2000 d=.006 v=.6 rnd=1 gain=0.638
bang: noise lp=3800,300 n=.55 d=.12 v=1 ; sin f=160,46 s=.05 d=.15 v=.8 ; noise bp=900 q=.6 d=.2 v=.5 rnd=1 rev=.35 gain=0.716
burst: noise bp=2600 q=.5 d=.05 v=1 ; sin f=300,90 s=.02 d=.05 v=.7 ; noise hp=5000 at=.05 n=.5 d=.16 v=.24 am=.8/40 rnd=1.5 rev=.4 gain=0.767
pop: sin f=320,1150 n=.055 v=.8,.55,0 ; noise bp=2400 q=1 d=.004 v=.3 rnd=1.5 gain=0.490
crack: noise bp=2800 q=1 d=.008 v=1 ; noise bp=1700 q=1 at=.02 d=.014 v=.7 ; sin f=600,240 s=.01 d=.015 v=.45 rnd=2 gain=1.202
knock: sin f=250,195 d=.03 v=.85 x=3/.16 ; noise bp=1200 q=1.5 d=.012 v=.6 x=3/.16 rnd=.5 gain=1.023
hammer: sin f=920,720 d=.03 v=.4 ; noise bp=2600 q=1 d=.012 v=.8 ; sin f=210,150 d=.04 v=.7 rnd=1 gain=0.881
axe: sin f=200,120 d=.04 v=.85 ; noise bp=1400 q=1 d=.02 v=.8 ; noise hp=3000 d=.01 v=.35 rnd=1 gain=1.200
pick: sin f=1750 fm=2.3/1 d=.05 v=.3 ; noise bp=3400 q=1 d=.008 v=.8 ; sin f=260,190 d=.02 v=.45 rnd=1.5 gain=0.861
dig: noise lp=1600,500 n=.18 d=.05 v=.9 ; sin f=140,90 d=.03 v=.55 ; noise bp=3000 q=1 at=.07 d=.03 v=.2 rnd=1.5 gain=1.274
splat: noise lp=1400,300 n=.16 d=.04 v=.9 ; sin f=220,90 s=.02 d=.04 v=.7 ; noise bp=2400 q=1 at=.03 d=.02 v=.3 rnd=1 gain=1.202
rumble: noise lp=170 n=1.1 v=0,1.4,1.1,.6,0 ; noise bp=330 q=.7 n=1.1 v=0,.5,.4,.2,0 am=.5/11 ; sin f=62,48 n=1 v=0,.22,.18,0 rnd=1 gain=2.296
thunder: noise lp=900,200 n=2.6 v=0,1.2,.5,.9,.4,.2,0 ; noise lp=110 n=2.6 v=0,1.4,1,.6,0 ; noise hp=2000 d=.03 v=.4 rnd=1.5 rev=.5 duck=.2 gain=1.973
zap: saw f=2400,180 s=.05 n=.17 d=.06 v=.4 lp=7000 ; noise hp=3000 d=.03 v=.3 am=.9/70 rnd=1 gain=0.700
rocket: noise bp=800,3000 q=1.6 n=.7 v=0,.4,.26,0 ; sin f=500,1900 n=.7 v=0,.18,.12,0 vib=.3/14 rnd=2 gain=0.676
charge: saw f=160,900 n=.55 lp=600,4200 q=1.4 v=.1,.34,.3,0 vib=.2/18 rnd=.3 gain=0.582
glitch: pul f=1400,300,2100,180 sh=12 n=.17 v=.3 ; noise sh=30 n=.1 v=.18 rnd=3 gain=0.427
scrape: noise bp=1800,2600,1700 q=1.4 n=.24 v=0,.5,.36,0 am=.6/60 rnd=2 gain=1.047

// things
door: noise lp=700 d=.03 v=.6 ; sin f=150,112 d=.05 v=.7 ; noise bp=2400 q=2 at=.02 d=.01 v=.4 ; saw f=210,330,260 n=.17 at=.03 bp=900 q=3 v=0,.09,0 rnd=.6 gain=1.653
bell: @glock note=76 v=.8 ; @glock note=81 at=.09 v=.74 ; sin f=4200 d=.3 v=.05 rnd=.1 rev=.5 gain=0.562
clink: sin f=2900 d=.09 v=.34 ; sin f=4630 d=.05 v=.17 ; sin f=7100 d=.02 v=.1 rnd=1.2 rev=.2 gain=0.474
cloth: noise bp=1300,2100,1200 q=.6 n=.24 v=0,.34,.16,.26,0 rnd=1.5 gain=0.631
rustle: noise bp=4200 q=.7 n=.32 v=0,.34,.1,.3,.06,.16,0 rnd=2 gain=0.724
zip: noise bp=1900,3000,5600 q=1.3 n=.3 v=0,.42,.5,.4,0 am=.85/78 ; pul f=92,168 duty=.12 n=.29 v=0,.1,.13,0 lp=2600 ; noise bp=2900 q=2 at=.3 d=.009 v=.55 ; tri f=1250 at=.3 d=.01 v=.2 rnd=1 rev=.1 gain=0.501
swish: noise bp=900,2700,1100 q=.9 n=.17 v=0,.56,0 rnd=1.5 gain=0.525
sweep: noise bp=2400,3600 q=.8 n=.2 v=0,.36,.14,0 x=2/.26 rnd=1 gain=0.708
brush: noise bp=3000 q=1 n=.09 v=0,.4,0 x=3/.13 rnd=1 gain=0.708
paint: noise bp=1100,1900 q=.9 n=.2 v=0,.3,.2,0 rnd=2 gain=0.661
scratch: noise bp=3400 q=1.2 n=.09 v=0,.4,.14,0 x=2/.1 rnd=1.5 gain=0.479
squeak: sin f=900,1500,1250 n=.13 v=0,.44,.34,0 fm=1/.6 rnd=1.5 gain=0.394
saw: noise bp=1900,2700 q=1.6 n=.17 v=0,.5,0 am=.7/90 x=2/.21 rnd=1 gain=1.035
reel: noise bp=2800 q=2 d=.004 v=.5 x=7/.032 ; tri f=900 d=.004 v=.2 x=7/.032 rnd=1 gain=0.596
shake: noise bp=5200 q=.9 a=.01 d=.02 v=.5 x=4/.09 rnd=1 gain=0.716
seed: noise bp=2600 q=2 d=.006 v=.45 x=5/.035/1/.85 rnd=2 gain=0.902
chop: sin f=330,250 d=.018 v=.7 ; noise bp=1800 q=1 d=.01 v=.8 ; noise hp=4000 d=.005 v=.4 rnd=1 gain=1.059
stir: sin f=2100 d=.03 v=.2 x=3/.16/1 ; noise bp=1400 q=1 n=.42 v=0,.2,.12,.2,0 rnd=1 gain=0.708
sizzle: noise hp=4200 n=.8 v=0,.3,.24,.18,.1,0 am=.5/31 ; noise bp=6500 q=1 d=.003 v=.6 x=9/.07 rnd=1 gain=0.684
steam: noise bp=4800 q=.6 n=.5 v=0,.5,.36,.18,0 rnd=1 gain=0.437
fizz: noise hp=5600 n=.6 v=0,.28,.2,.1,0 am=.5/53 rnd=1 gain=0.891
blend: saw f=170,240 n=.9 lp=1800 v=0,.3,.3,0 ; noise bp=2400 q=.8 n=.9 v=0,.3,.3,0 rnd=.5 gain=0.638
oven: noise lp=300 n=.4 v=0,.9,0 ; sin f=190,140 d=.04 v=.6 ; @glock note=79 at=.34 v=.7 rnd=0 gain=0.989
brew: sin f=180,330 n=.07 v=.4,0 x=7/.11/.8 ; noise lp=600 n=.8 v=0,.24,0 rnd=1 gain=1.603
pour: noise bp=1400,2200 q=1.2 n=.7 v=0,.26,.28,.22,0 ; sin f=520,900 x=9/.07/.7 n=.04 v=.18,0 rnd=1 gain=0.741
bubble: sin f=420,920 n=.05 v=.5,0 x=3/.08/3/.8 rnd=2 gain=0.537
drip: sin f=900,1900 n=.045 v=.4,.3,0 rnd=4 rev=.7 gain=0.490
splash: noise bp=900,2600,1400 q=.6 n=.44 v=0,.9,.45,.16,0 ; sin f=400,1200 at=.06 n=.06 v=.36,0 ; sin f=500,1500 at=.14 n=.05 v=.28,0 ; sin f=620,1400 at=.22 n=.05 v=.18,0 rnd=1.5 rev=.2 gain=0.452
paddle: noise bp=700,1500,800 q=.7 n=.32 v=0,.6,.3,0 ; sin f=380,760 at=.1 n=.05 v=.2,0 rnd=1.5 gain=0.631
flush: noise bp=700,1800,400 q=.9 n=1.3 v=0,.8,.7,.36,0 am=.3/9 ; sin f=300,120 at=.9 n=.3 vib=2/11 v=0,.3,0 rnd=.5 gain=0.501
blow: noise bp=1200,700 q=.8 n=.36 v=0,.6,.4,0 rnd=1 gain=0.759
puff: noise lp=1900,500 n=.24 v=0,.8,.34,0 rnd=1.5 gain=1.161
tunnel: sin f=300,140,420 n=.5 v=0,.44,.34,0 vib=1/9 ; noise bp=500,1600 q=1 n=.5 v=0,.4,0 rnd=.5 rev=.3 gain=0.977
train: tri f=440 n=.9 v=0,.3,.3,.24,0 ; tri f=554 n=.9 v=0,.24,.24,.2,0 ; tri f=659 n=.9 v=0,.22,.22,.16,0 ; noise bp=2400 q=.8 n=.9 v=0,.12,.1,0 ; noise bp=900 q=.8 at=1 d=.06 v=.5 x=4/.2/0/.85 rnd=.1 rev=.5 gain=0.489
radio: noise bp=1600 q=1 n=.32 v=.1,.34,.08,.28,0 ; sin f=900,2400,1400 n=.32 v=.05,.14,0 rnd=3 gain=0.610
robot: pul f=440 sh=5 n=.07 v=.24 x=4/.09/3 rnd=3 gain=0.389
ufo: sin f=520 n=1 vib=4/6 v=0,.34,.34,0 ; sin f=780 vib=4/6 n=1 v=0,.14,0 rnd=.5 rev=.8 gain=0.359
echo: @vibes note=76 v=.8 n=.2 ; @vibes note=76 at=.24 v=.6 n=.2 ; @vibes note=76 at=.48 v=.42 n=.2 ; @vibes note=76 at=.72 v=.28 n=.2 rnd=0 rev=1 gain=0.484
bip: sin f=1760 n=.05 a=.004 v=.3 rnd=5 gain=0.266

// instruments that somebody plays, and the beat of the games
piano: @piano note=60 n=.5 v=.9 rnd=0 rev=.35 gain=0.794
pluck: @harp note=60 v=.9 n=.4 ; @glock note=60 v=.42 rnd=0 rev=.3 gain=0.661
kick: sin f=180,54 s=.035 d=.13 n=.45 v=1 ; noise lp=2600 d=.007 v=.5 rnd=0 gain=1.146
snare: noise hp=1300 lp=8500 d=.07 v=.5 ; tri f=240,180 s=.02 d=.055 v=.5 rnd=0 gain=1.072
hat: noise hp=7600 d=.024 v=.4 rnd=0 gain=0.724
drum: sin f=200,112 s=.03 d=.12 v=.95 ; noise lp=1800 d=.012 v=.5 rnd=.5 gain=1.358

// mouths
munch: noise bp=1500 q=.8 d=.03 v=.8 x=2/.13/-1/.8 ; noise bp=3200 q=1 at=.02 d=.015 v=.44 x=2/.13 rnd=1.5 gain=0.891
sip: noise bp=1600,2600 q=2.6 n=.17 v=0,.5,0 ; sin f=500,820 at=.17 n=.04 v=.36,0 rnd=1 gain=0.871
slurp: noise bp=900,2600 q=3 n=.34 v=0,.7,.55,0 am=.6/34 rnd=1 gain=1.259
gasp: noise bp=1400,2400 q=1.4 n=.2 v=0,.6,0 ; tri f=500,760 n=.13 vow=ia v=0,.5,0 rnd=1 gain=0.437
yawn: tri f=330,520,300,220 n=1 vow=oaau size=1.1 v=0,.8,.8,.5,0 ; noise bp=1200 q=1 n=1 v=0,.1,.1,0 rnd=1 gain=0.385
snore: saw f=88,70 n=.7 vow=ou am=.7/24 v=0,.7,.6,0 ; noise bp=700 q=1 n=.5 at=.9 v=0,.24,0 rnd=1 gain=0.944
sneeze: noise bp=900 q=1 n=.2 v=0,.3,.06 ; saw f=500,700,260 at=.22 n=.2 vow=aiu size=1.2 v=.7,.6,0 ; noise hp=2500 at=.22 d=.06 v=.7 rnd=1 gain=0.251
cough: noise bp=900 q=1 d=.03 v=.7 x=2/.17 ; saw f=220,150 n=.06 vow=oa v=.6,0 x=2/.17 rnd=1 gain=0.912
hum: @hum note=67 n=.22 v=.8 ; @hum note=71 at=.24 n=.22 v=.8 ; @hum note=74 at=.48 n=.4 v=.84 rnd=.5 gain=0.305
kiss: noise bp=2400 q=3 n=.05 v=.8,0 ; sin f=900,1900 n=.06 v=.4,0 rnd=1 gain=0.631
growl: saw f=62,88,58 n=.55 lp=520 am=.7/17 v=0,1.1,.7,1,0 rnd=2 gain=1.035
clap: noise bp=1400 q=1.1 d=.014 v=.7 x=8/.09 ; noise bp=1750 q=1.1 at=.04 d=.012 v=.6 x=7/.103 pan=-.5 ; noise bp=1250 q=1.1 at=.07 d=.014 v=.6 x=7/.087 pan=.5 rnd=1 gain=1.109
cheer: saw f=230,340,310 n=.75 vow=ea v=0,.34,.4,.3,0 pan=-.4 ; saw f=300,430,380 at=.04 n=.7 vow=ea size=1.12 v=0,.3,.36,.24,0 pan=.4 ; saw f=180,250,230 at=.02 n=.8 vow=ea size=.92 v=0,.3,.34,.24,0 ; noise bp=1800 q=.6 n=.8 v=0,.2,.24,.16,0 ; noise bp=1500 q=1.1 at=.2 d=.013 v=.4 x=6/.09 rnd=1 rev=.4 gain=0.468

// animals
pet: noise lp=1600 n=.2 v=0,.24,0 ; sin f=620,820 n=.1 at=.05 v=0,.4,0 rnd=2 gain=0.631
meow: saw f=520,760,690,470 n=.5 vow=iaou size=1.35 v=0,.8,.8,.55,0 vib=.2/7 rnd=1.5 gain=0.132
cat: saw f=600,820,640 n=.25 vow=eau size=1.4 v=0,.7,.55,0 rnd=2 gain=0.193
dog: saw f=330,420,240 n=.11 vow=aou v=1,.8,0 x=2/.21 ; noise bp=900 q=1 d=.02 v=.5 x=2/.21 rnd=1.5 gain=0.260
cow: saw f=150,185,140 n=.95 vow=uoou size=.85 v=0,1,.85,0 rnd=1.5 gain=0.266
sheep: saw f=330,310 n=.55 vow=ea size=1.1 am=.6/13 v=0,.8,.8,0 rnd=2 gain=0.279
pig: saw f=150,220,130 n=.12 vow=on am=.7/45 v=1,.8,0 x=2/.2 rnd=2 gain=0.616
duck: saw f=300,250 n=.13 vow=ea size=1.2 v=1,.8,0 x=2/.19 rnd=2 gain=0.285
chicken: saw f=620,900,560 n=.1 vow=oa size=1.5 v=0,.7,0 x=3/.16/0/.8 rnd=2 gain=0.213
chick: sin f=2900,3900,3100 n=.06 v=0,.4,0 x=2/.12 rnd=2 gain=0.631
gull: saw f=1500,2100,1300 n=.28 vow=ae size=1.7 v=0,.7,.5,0 x=2/.34/-1/.7 rnd=1.5 rev=.4 gain=0.490
whale: sin f=110,190,150,90 n=2.2 v=0,.8,.7,.5,0 vib=.4/4 fm=1/.8 rnd=2 rev=1 duck=.2 gain=0.389
bird1: sin f=3200,4300,3500 n=.09 v=0,.5,0 x=3/.14/1 rnd=2 rev=.5 gain=0.394
bird2: sin f=4200,3000 n=.16 v=0,.4,0 ; sin f=3000,4600 at=.2 n=.1 v=0,.4,0 rnd=2 rev=.5 gain=0.398
bird3: sin f=784 n=.18 v=0,.45,0 ; sin f=622 at=.3 n=.26 v=0,.4,0 rnd=.5 rev=1 gain=0.457
bird4: sin f=4700 n=.5 vib=2/24 v=0,.35,.3,0 rnd=2 rev=.5 gain=0.347
bird5: sin f=2500,3100 n=.12 v=0,.4,0 x=2/.2/-3 ; sin f=3600,2700 at=.46 n=.2 v=0,.35,0 rnd=2 rev=.6 gain=0.412
bird6: sin f=5200,4300 n=.05 v=0,.4,0 x=6/.085/-.4/.93 rnd=2 rev=.5 gain=0.589
owl: sin f=390,350 n=.24 v=0,.6,0 ; sin f=400,330 at=.42 n=.5 v=0,.6,.4,0 vib=.2/6 rnd=.6 rev=1 gain=0.355
frog1: pul f=150,175 duty=.2 n=.2 vow=oa am=.9/36 v=0,.7,0 rnd=2.5 gain=0.582
frog2: pul f=230,260 duty=.2 n=.09 vow=ea am=.8/50 v=0,.6,0 x=2/.14 rnd=2.5 gain=0.684

// everybody speaks with a voice of their own
voice_hero: pul f=440 duty=.3 n=.06 vow=ao size=1.3 v=.8,.7,0 rnd=3 gain=0.172
voice_moss: tri f=165 n=.11 vow=uo v=0,1.6,1.2,0 rnd=1.6 gain=0.944
voice_pagu: pul f=240 duty=.2 n=.055 vow=ea v=.8,.7,0 rnd=3 gain=0.226
voice_pip: sin f=1900,2600 n=.036 v=0,.4,0 rnd=5 gain=0.603
voice_otto: saw f=205 n=.066 vow=oa v=.9,.8,0 rnd=2.6 gain=0.388
voice_hoot: sin f=390,335 n=.09 v=0,.6,.5,0 ; noise bp=700 q=2 n=.08 v=0,.12,0 rnd=2.2 gain=0.442
voice_bolt: pul f=300 duty=.5 sh=6 n=.045 v=.3 rnd=4 gain=0.624
voice_fern: pul f=130 duty=.15 n=.075 vow=oa am=.8/38 v=1,.9,0 rnd=2 gain=0.376
voice_kernel: saw f=330,390 n=.07 vow=ea size=1.2 v=0,.8,0 rnd=2.6 gain=0.372
voice_lumi: sin f=900 n=.065 vib=.6/22 v=0,.36,0 ; noise hp=5000 n=.06 v=0,.05,0 rnd=4 gain=0.575
voice_null: sin f=310,285 n=.12 vib=.5/7 v=0,.5,.4,0 ; noise bp=1500 q=1 n=.1 v=0,.08,0 rnd=3 rev=1 gain=0.543
voice_oracle: sin f=180 n=.16 v=0,.5,.4,0 ; sin f=270.6 n=.16 v=0,.3,.2,0 ; sin f=363 n=.14 v=0,.16,0 rnd=2 rev=1 gain=0.596
voice: pul f=350 duty=.35 n=.055 vow=ea size=1.1 v=.8,.7,0 rnd=4 gain=0.273
`
