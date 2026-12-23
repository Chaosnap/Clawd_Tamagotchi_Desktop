package game

// All actions of Clawd; * goes round and round. The words are explained at Clip.
const clipSource = `
# standing and going
idle*: 70 | 34 > h1 | 34 > h0
idle_look*: 60 | 40 fx3 | 40 fx-3 | 30 fx0
idle_blink: 6 eyes=blink | 6 eyes=open
walk*: 6 l=w0 by-1 ~step | 6 l=w1 by0 | 6 l=w2 by-1 ~step | 6 l=w3 by0
run*: 4 l=r0 by-2 h=back ~step | 4 l=r1 by0 h=out | 4 l=r2 by-2 h=back ~step | 4 l=r3 by0 h=out
sneak*: 14 by4 l=w0 h=front eyes=side fx2 | 14 l=w1 | 14 l=w2 fx-2 | 14 l=w3
carry*: 6 l=w0 by-1 h=top ~step | 6 l=w1 by0 | 6 l=w2 by-1 ~step | 6 l=w3 by0
swim*: 14 low10 h=out bx-1 l=air | 14 h=low bx1 y-2
paddle*: 10 low10 h=low eyes=squeeze mouth=o | 10 h=out y-2
climb*: 10 back r=high a=up l=w0 | 10 r=up a=high l=w2 y-2
float*: 40 > y-6 l=air h=out | 40 > y-10 l=air2
fly*: 8 y-14 h=fly l=air | 8 y-12 h=flap l=air2
jump: 5 by4 h-3 h=down | 10 > 0 y-18 l=air h=up h2 | 8 > y0 l=stand h=out h0 | 5 by3 h-2 w2 h=low ~land | 6 0
hop: 4 by3 | 7 > 0 y-9 l=air | 6 > y0 | 4 by2 ~land | 4 0
land: 4 by5 h-4 w4 h=low eyes=squeeze ~land !dust | 8 0
slide*: 10 tilt-6 l=wide h=out eyes=wide mouth=grin | 10 tilt-4
tiptoe*: 12 by-2 l=w0 h=chin | 12 l=w1 | 12 l=w2 | 12 l=w3
held*: 12 l=dang0 h=up eyes=wide mouth=o sign=sweats | 12 l=dang1
thrown*: 5 turn32 l=air h=up eyes=wide mouth=oh | 5 turn64 | 5 turn96 | 5 turn128 | 5 turn160 | 5 turn192 | 5 turn224 | 5 turn0
splat: 10 by8 h-8 w8 l=wide h=low eyes=cross ~land !dust | 40 eyes=dizzy sign=stars | 12 0
dizzy*: 14 bx-2 tilt-3 eyes=dizzy sign=stars mouth=wavy | 14 bx2 tilt3
backidle*: 60 back | 40 > h1 | 40 > h0
backwalk*: 6 back l=w0 by-1 ~step | 6 l=w1 by0 | 6 l=w2 by-1 ~step | 6 l=w3 by0

# hands and head
wave: 8 r=wave1 eyes=happy mouth=smile | 8 r=wave2 | 8 r=wave1 | 8 r=wave2 | 8 r=wave1 | 8 r=wave2 | 6 0
wave2: 8 h=wave1 eyes=happy mouth=grin y-2 | 8 h=wave2 y0 | 8 h=wave1 y-2 | 8 h=wave2 y0 | 8 h=wave1 y-2 | 8 0
nod: 7 fy3 eyes=blink | 7 fy0 eyes=open | 7 fy3 eyes=blink | 7 fy0 eyes=open
shake: 6 fx-4 eyes=blink | 6 fx4 | 6 fx-4 | 6 fx4 | 6 0
clap: 6 h=clap eyes=happy mouth=smile ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 0
cheer: 6 by3 h=down | 9 > 0 y-12 h=high eyes=happy mouth=laugh l=air !confetti ~cheer | 8 > y0 l=stand | 5 by3 | 9 > by0 y-10 l=air | 8 > y0 l=stand | 8 0
point: 40 r=point fx3 | 6 0
pointup: 10 r=high eyes=wide mouth=grin y-2 ~idea | 34 y0 eyes=shine | 6 0
shrug: 10 h=out by-2 eyes=blink mouth=flat tilt2 | 26 | 6 0
think*: 60 r=chin a=belly fx-2 fy-1 eyes=side | 40 fx2 eyes=roll | 40 eyes=blink mouth=wavy
bow: 12 fy6 by2 h=belly eyes=blink | 24 | 10 0
salute: 8 r=salute eyes=open mouth=flat by-1 ~tick | 40 | 6 0
beckon: 8 r=point eyes=happy | 8 r=hold2 | 8 r=point | 8 r=hold2 | 8 r=point | 6 0
facepalm: 10 r=face a=hip eyes=blink mouth=flat | 50 fy2 sign=gloom | 8 0
thumbs: 8 r=point2 eyes=happy/open mouth=grin tilt2 ~tick | 40 | 6 0
heartarms: 12 h=heart eyes=happy mouth=smile sign=blush !heart | 16 bx-3 | 16 bx3 !heart | 16 bx-3 | 8 0
handsup: 10 h=high eyes=wide mouth=o sign=sweats | 40 | 8 0
stretch: 14 > h=high h4 eyes=squeeze mouth=o by-2 | 40 tilt4 | 26 tilt-4 | 12 0
yawn: 14 > r=mouth eyes=blink h2 mouth=yawn | 46 sign=tear | 10 0 eyes=half | 10 eyes=open
sneeze: 14 > tilt-4 eyes=squeeze mouth=o h2 | 14 h3 | 6 tilt6 h-3 by3 mouth=laugh ~sneeze !drops | 20 eyes=wince mouth=wavy | 8 0
cough: 6 r=mouth by2 eyes=squeeze ~cough | 8 by0 | 6 by2 ~cough | 8 0
scratch: 6 r=ear eyes=blink/open tilt2 | 6 r=up | 6 r=ear | 6 r=up | 6 r=ear | 8 0
taptoe*: 16 l=up4 h=belly eyes=half mouth=flat | 16 l=stand ~tick
lookl: 34 fx-4 | 6 fx0
lookr: 34 fx4 | 6 fx0
lookup: 44 fy-2 eyes=up mouth=o | 6 0
lookdown: 40 fy4 eyes=blink | 6 0
lookout: 60 r=brow fx3 eyes=side | 40 fx-2 | 8 0
peek*: 50 by10 h-4 low8 eyes=side | 30 eyes=open fx3 | 30 fx-3
hide: 12 h=eyes by6 h-3 | 60 | 10 h=cheek eyes=open/blink | 20 | 8 0
count: 12 r=up eyes=side | 12 r=wave1 | 12 r=high | 12 a=up | 12 a=high eyes=happy | 8 0
secret: 40 r=mouth eyes=side fx4 bx3 | 8 0
hug*: 40 h=hug eyes=happy sign=blush | 30 > h-1 w1 | 30 > h0 w0
highfive: 8 r=reach eyes=happy mouth=grin | 8 y-6 l=air ~clap !stars | 14 y0 l=stand | 6 0
blowkiss: 14 r=mouth eyes=blink mouth=kiss | 10 r=point eyes=happy !heart ~kiss | 20 | 6 0
peace: 10 r=ear a=hip eyes=happy/open mouth=grin tilt3 ~shutter | 40 | 6 0

# feelings
happy: 5 by3 | 9 > 0 y-9 h=up eyes=happy mouth=grin l=air ~happy | 8 > y0 l=stand | 5 by3 | 9 > by0 y-7 l=air | 8 > y0 l=stand | 6 0
laugh*: 6 by1 eyes=happy mouth=laugh h=belly | 6 by3 h-1
rofl*: 10 turn192 by0 y-4 l=air h=belly eyes=happy mouth=laugh sign=tear | 10 l=air2 y-6
love*: 20 h=hug eyes=heart mouth=smile sign=blush !heart | 20 tilt3 | 20 tilt-3
shy*: 40 h=cheek eyes=blink sign=blush tilt3 l=in | 40 tilt-2 eyes=side
cry*: 10 eyes=weep mouth=frown sign=tears h=down | 10 by1
sob*: 8 h=eyes by4 h-1 sign=tears | 8 by6
angry*: 8 eyes=angry mouth=teeth sign=anger h=hip | 8 bx1 | 8 bx-1
rage*: 4 h=high eyes=furious mouth=teeth sign=steam bx2 | 4 bx-2 by1
stomp: 10 l=up1 eyes=angry sign=anger h=hip | 6 l=stand by2 ~land !dust | 10 by0 l=up4 | 6 l=stand by2 ~land !dust | 6 0 eyes=angry
sulk*: 70 back by5 h-2 h=down | 50 tilt2
pout*: 60 eyes=side mouth=pout h=belly fx-4 | 30 h1
shock: 6 y-8 l=air h=up eyes=shock mouth=oh ~gasp | 6 y0 l=wide | 40 sign=gloom | 8 0
scared*: 5 h=cheek eyes=tiny mouth=wavy sign=sweat bx1 l=in | 5 bx-1
tremble*: 4 bx1 h=hug eyes=squeeze mouth=wavy by2 | 4 bx-1
confused*: 40 r=ear eyes=query mouth=flat tilt4 | 40 tilt-2 eyes=open/query
sleepy*: 40 eyes=half | 30 eyes=blink fy3 tilt2 | 12 eyes=half fy0 tilt0
proud*: 40 h=hip by-2 eyes=blink mouth=smirk tilt-2 | 30 h1 !stars
smug*: 50 h=belly eyes=sly mouth=smirk tilt3 | 40 tilt2
relief: 20 > h=belly h2 eyes=blink | 24 > h-2 mouth=o sign=sweat !puff | 10 0
yuck: 10 h=mouth eyes=squeeze mouth=tongue tilt-3 | 30 bx1 | 8 0
gloom*: 50 by4 h=down eyes=blank mouth=frown sign=gloom l=in | 40 h-1
melt*: 30 by8 h-9 w12 l=wide h=low eyes=half mouth=melt | 30 h-10 w14
starry*: 16 h=cheek eyes=star mouth=grin y-2 | 16 y0
teary*: 24 h=pray eyes=tearful mouth=wavy | 24 by1
idea: 10 r=high eyes=wide mouth=o y-4 ~idea !bulb | 30 y0 eyes=shine mouth=grin | 8 0
wink: 8 eyes=open/blink mouth=smirk tilt2 ~tick !stars | 26 | 6 0
stare*: 80 eyes=blank | 6 eyes=blink
money*: 14 eyes=money mouth=grin h=clap0 | 14 h=clap
dead: 10 turn64 eyes=cross mouth=flat l=air h=out ~land | 90 | 1 !ghost | 60 | 12 0
begging*: 20 h=pray eyes=tearful fy2 | 20 bx2 | 20 bx-2

# moving for fun
dance*: 10 bx-4 r=high a=hip l=d1 eyes=happy mouth=smile | 10 bx0 h=out l=stand | 10 bx4 a=high r=hip l=d2 | 10 bx0 h=out l=stand
dance2*: 8 by3 h=up tilt-4 eyes=happy mouth=grin | 8 by0 h=down tilt4 | 8 by3 h=up | 8 by0 h=down tilt-4
disco*: 12 r=high a=hip tilt4 eyes=star mouth=grin l=d1 | 12 r=swing2 tilt-4 l=stand | 12 r=high | 12 r=swing2 l=d2
robodance*: 10 r=up a=down fx3 eyes=robot mouth=flat | 10 r=down a=up fx-3 ~tick | 10 h=out fx0 by3 | 10 h=side by0 ~tick
spin: 5 fx6 h=out | 5 back fx0 | 5 0 fx-6 h=out | 5 fx0 | 5 fx6 | 5 back fx0 | 5 0 fx-6 h=out | 8 0 eyes=happy
cartwheel: 24 > x24 turn256 h=high l=air eyes=happy | 1 0 x24 | 24 > x0 | 6 0
flip: 6 by5 h=down | 22 > 0 y-34 turn-128 l=air2 h=belly | 18 > y0 turn-256 | 1 turn0 | 6 by4 h=out l=wide ~land !dust | 10 0 eyes=happy h=high mouth=grin | 8 0
moonwalk*: 8 l=s1 bx2 eyes=sly r=ear | 8 l=w0 bx0 | 8 l=s2 bx-2 | 8 l=w2 bx0
pushup*: 14 turn-60 h=down l=s1 eyes=squeeze y4 | 14 y0 mouth=o
jacks*: 9 h=high l=wide y-4 mouth=o eyes=squeeze | 9 h=down l=in y0 ~step
squat*: 18 by6 h=front eyes=squeeze | 18 by0 h=side mouth=o
yoga*: 90 > l=up1 h=top eyes=blink tilt3 | 70 > tilt-2
meditate*: 60 > by8 h-1 h=lap eyes=blink l=sit y-3 | 60 > y-6
hula*: 8 bx-4 h=high eyes=happy tool=t_hoop | 8 by1 bx0 | 8 bx4 by0 | 8 by1 bx0
lift*: 24 > h=top by4 eyes=squeeze mouth=teeth tool=t_barbell | 24 > by0 h=high sign=sweat
airguitar*: 6 r=strum1 a=out tilt-5 eyes=squeeze mouth=laugh l=wide | 6 r=strum2 tilt-3 by2
tag*: 5 l=r0 h=reach eyes=happy mouth=laugh by-2 | 5 l=r1 by0 | 5 l=r2 by-2 | 5 l=r3 by0

# work
type*: 5 r=keys a=keys2 by5 l=sit eyes=code | 5 r=keys2 a=keys ~key | 5 r=keys | 5 a=keys2 r=keys2 ~key | 5 a=keys r=keys ~key
typehard*: 3 r=keys a=keys2 by5 l=sit eyes=bits mouth=teeth ~key | 3 r=keys2 a=keys sign=sweat ~key
debug*: 40 r=chin a=keys by5 l=sit eyes=bug mouth=flat | 30 a=keys2 ~key | 30 eyes=side
write*: 8 r=stir1 a=belly eyes=half fy2 tool=t_pencil ~scratch | 8 r=stir2
read*: 90 h=book eyes=half fy2 tool=t_book fx-2 | 90 fx2 | 8 r=clap0 ~page
readup*: 60 h=book eyes=wide tool=t_book mouth=o | 60 eyes=shine
paint*: 14 r=reach a=hold eyes=side tool=t_brush | 14 r=neck | 14 r=out ~brush | 40 r=chin eyes=roll
sketch*: 7 r=stir1 a=hug eyes=half fy2 tool=t_pencil ~scratch | 7 r=stir2 | 7 r=stir1 | 30 eyes=side
hammer*: 14 r=swing a=front eyes=half tool=t_hammer ta-20 | 5 r=stir1 ta50 by2 ~hammer !spark | 8 by0
saw*: 9 r=reach a=front tool=t_saw eyes=squeeze ~saw | 9 r=stir1
solder*: 20 r=stir1 a=front tool=t_iron eyes=side fy2 | 12 !spark ~sizzle
craft*: 10 h=clap0 eyes=half fy2 ~tick | 10 h=clap | 10 r=stir1 a=front ~scratch | 10 r=stir2
chop*: 9 r=swing a=front tool=t_knife eyes=half fy1 | 5 r=stir1 ty4 ~chop
stir*: 9 r=stir1 a=hip tool=t_ladle eyes=happy | 9 r=stir2 | 9 r=stir1 ty2 ~stir | 9 r=stir2 ty0
wok*: 10 h=hold tool=t_pan eyes=wide | 8 h=swing ta-10 y-2 ~sizzle | 10 h=hold ta0 y0
taste: 14 r=mouth tool=t_ladle ty-3 eyes=blink | 24 mouth=chew | 24 r=side tool= eyes=shine mouth=grin !stars | 8 0
serve: 12 h=hold2 tool=t_tray ty-6 tx-4 eyes=happy | 40 fy2 | 8 0
eat*: 10 h=mouth eyes=happy ~munch | 8 h=belly mouth=chew fy1 | 8 fy0 | 8 fy1 | 8 fy0
gobble*: 5 h=mouth mouth=chew eyes=squeeze ~munch !crumb | 5 by1
drink*: 40 r=mouth eyes=blink fy-2 tilt-2 ~sip | 30 r=hold eyes=happy fy0 tilt0
slurp*: 14 h=mouth mouth=o eyes=blink ~slurp | 14 fy2
wash*: 9 r=stir1 a=front eyes=half ~scrub !bubble | 9 r=stir2
sweep*: 12 h=swing2 tool=t_broom ta-10 bx-2 eyes=half ~sweep !dust | 12 ta14 bx2
mop*: 12 h=hold tool=t_mop ta-8 bx-3 ~sweep | 12 ta12 bx3
water*: 20 r=out tool=t_can ta30 eyes=happy tilt2 !water ~pour | 20 ta36
hoe: 12 r=high a=up tool=t_hoe ta-40 eyes=squeeze | 6 r=stir1 a=front ta60 by3 ~dig !dirt | 12 | 8 0
sow: 10 a=hug r=belly eyes=half | 10 r=point !seed ~seed | 10 r=low | 8 0
harvest: 10 by5 h=low eyes=half | 12 > by6 h=down | 8 0 h=high eyes=happy mouth=grin y-6 l=air ~pop | 8 y0 l=stand | 8 0
tug: 10 by5 h=low eyes=squeeze mouth=teeth | 14 tilt-5 sign=sweat | 10 tilt0 by6 | 14 tilt-7 by3 | 10 0 y-10 h=high l=air eyes=star mouth=laugh ~pop !dirt | 8 y0 l=stand | 6 0
scythe: 10 h=reach tool=t_sickle ta-60 | 8 h=front ta60 bx-3 ~swish !leaf | 8 0
axe: 14 r=high a=up tool=t_axe ta-60 eyes=squeeze | 5 r=stir1 a=front ta50 bx-2 ~axe !chips | 12 | 6 0
mine: 14 r=high a=up tool=t_pick ta-60 eyes=squeeze | 5 r=stir1 a=front ta60 by3 ~pick !spark | 12 | 6 0
dig: 12 h=hold tool=t_shovel by3 | 8 by5 ty4 ~dig | 12 by0 h=reach ty0 ta-40 !dirt | 8 0
shaketree: 6 h=reach bx3 eyes=squeeze | 6 bx6 ~rustle | 6 bx3 | 6 bx6 ~rustle | 6 bx3 | 6 bx6 | 6 0
netswing: 12 r=high tool=t_net ta-50 eyes=side | 6 r=point ta70 bx3 ~swish | 20 by3 | 8 0
cast: 16 r=high tool=t_rod ta-60 eyes=side | 6 r=point ta20 ~swish | 10
fish*: 60 r=hold tool=t_rod ta8 a=hip eyes=half | 40 h1
reel*: 6 h=hold tool=t_rod ta-14 eyes=squeeze mouth=teeth bx-3 tilt-3 ~reel | 6 bx-4 ta-18
showoff: 8 by3 h=down | 60 0 h=top eyes=happy mouth=laugh y-2 !stars ~fanfare | 8 0
give: 12 h=point eyes=happy mouth=smile | 40 bx2 | 8 0
take: 12 h=hold2 eyes=shine | 30 h=hug eyes=happy sign=blush | 8 0
pet*: 12 r=point2 eyes=happy tilt3 | 12 r=point
milk*: 10 h=front by5 r=low eyes=half | 10 a=low r=front ~drip
feed: 12 a=hug r=belly | 10 r=out !seed ~seed | 10 r=belly | 10 r=out !seed ~seed | 8 0
phone*: 60 r=ear eyes=open mouth=talk fx-2 | 50 eyes=happy
photo: 16 h=eyes tool=t_camera tx-16 ty-2 eyes=blink/open | 30 | 6 ~shutter !flash | 12 | 8 0
sing*: 12 r=mouth tool=t_mic ty-2 mouth=sing eyes=blink tilt-3 !note | 12 tilt3 a=out
guitar*: 7 r=strum1 a=out tool=t_guitar tx-14 ty5 eyes=blink bx-2 | 7 r=strum2 !note | 7 r=strum1 bx2 | 7 r=strum2
flute*: 14 h=chin tool=t_flute tx-4 eyes=blink tilt-3 !note | 14 tilt3
drum*: 6 r=swing a=stir1 tool=t_stick eyes=squeeze mouth=grin l=sit by4 ~drum | 6 a=swing r=stir1 ~drum
piano*: 8 r=keys a=keys2 eyes=blink l=sit by4 tilt-2 !note | 8 r=keys2 a=keys tilt2
conduct*: 12 r=high a=out tool=t_baton eyes=blink | 12 r=out a=up | 12 r=up a=low | 12 r=wave1 a=out
telescope*: 90 r=eyes a=front eyes=open/blink fy-2 | 60 eyes=star/blink mouth=o
game*: 7 h=clap0 tool=t_pad tx-19 ty7 eyes=side by5 l=sit | 7 tilt3 ~tick | 7 tilt-3 | 7 eyes=wide ~tick
tvwatch*: 80 h=lap by5 l=sit eyes=open | 40 eyes=wide mouth=o | 60 eyes=happy mouth=laugh
magic: 16 r=high tool=t_wand ta-30 eyes=blink | 8 r=point ta40 eyes=shine mouth=grin !magic ~magic | 30 y-3 l=air | 8 0
bigmagic: 30 > y-14 h=high tool=t_wand l=air eyes=glare !magic ~charge | 10 eyes=star !magic ~magic | 40 y-18 mouth=laugh | 14 > y0 | 8 0
potion: 14 r=mouth tool=t_flask tx-4 eyes=squeeze fy-2 ~sip | 30 | 20 tool= r=side eyes=dizzy sign=sparks bx2 | 20 bx-2 | 8 0
push*: 8 h=front bx5 tilt5 l=s1 eyes=squeeze mouth=teeth | 8 l=w0 sign=sweat ~scrape
pull*: 8 h=reach bx-5 tilt-5 l=s2 eyes=squeeze mouth=teeth | 8 l=w2 ~scrape
throw: 12 r=high tilt-4 eyes=side | 6 r=point tilt5 ~swish | 14 | 6 0
wind*: 10 r=reach eyes=side ~tick | 10 r=point | 10 r=swing2 | 10 r=hold
build*: 12 r=swing tool=t_hammer ta-30 eyes=half | 5 r=stir1 ta40 ~hammer | 10 | 30 r=chin tool= eyes=side
wrap*: 10 h=clap0 eyes=half fy2 ~paper | 10 h=belly | 10 h=clap | 10 r=stir1
blow: 24 > h3 w2 eyes=squeeze mouth=o h=hip | 30 h-2 w0 tilt4 mouth=o ~blow !puff | 10 0
toast_: 12 r=reach eyes=happy mouth=grin | 8 y-3 ~clink !stars | 24 y0 | 6 0
fan*: 7 r=chin tool=t_fan eyes=blink | 7 r=cheek ta16

# sitting, lying, washing
sit*: 90 by5 l=sit h=lap | 40 h1 | 40 h0
chair*: 40 by3 l=dang0 h=lap | 40 l=dang1
sitdrink*: 50 by5 l=sit r=mouth eyes=blink fy-2 ~sip | 50 r=hold eyes=happy fy0
sleep*: 60 > by8 h-3 w2 eyes=sleep h=down !zz | 60 > h-1 w0
nap*: 50 > by6 l=sit h=belly eyes=sleep fy3 tilt3 !zz | 50 > h1
snore*: 40 > by8 h-4 w4 eyes=sleep mouth=yawn h=down !zz ~snore | 40 > h0 w0
bed*: 70 > eyes=sleep !zz h=down | 70 > h1
wake: 20 eyes=half | 14 eyes=blink | 24 > h=high h3 eyes=squeeze mouth=yawn | 10 0
bath*: 40 low8 h=out eyes=blink sign=blush !steam | 40 y-1
scrub*: 8 r=top a=ear eyes=squeeze !bubble ~scrub | 8 a=top r=ear
teeth*: 6 r=mouth tool=t_tooth eyes=side mouth=teeth ~scrub | 6 r=cheek
umbrella*: 60 r=up tool=t_umbrella | 40 h1 fx-2
dress: 10 y-3 h=high eyes=blink ~cloth !stars | 10 fx6 y0 | 6 back fx0 | 10 0 h=hip eyes=happy tilt3 | 30 | 6 0
mirror*: 40 r=ear a=hip eyes=happy tilt3 | 40 tilt-3 eyes=open/blink mouth=smirk

# states
hungry*: 30 h=belly eyes=sad mouth=drool by2 | 30 h-1 ~growl
starving*: 50 by8 h-6 w6 l=wide h=low eyes=blank mouth=drool | 40 h-7
exhausted*: 40 by6 h-3 h=low eyes=tired mouth=tongue sign=sweat | 40 h-1
cold*: 4 h=hug bx1 eyes=wince mouth=wavy sign=frost l=in | 4 bx-1
hot*: 24 h=out eyes=tired mouth=tongue sign=sweat by3 | 24 h-1
wet*: 30 h=out eyes=blank mouth=flat !drops | 5 bx3 eyes=squeeze !drops | 5 bx-3 | 5 bx3 !drops | 5 bx-3 | 20 bx0
sick*: 50 by6 h-1 h=belly eyes=half mouth=wavy sign=blush | 40 tilt2
zapped: 4 h=high l=wide eyes=shock mouth=teeth ~zap !spark | 4 bx2 | 4 bx-2 eyes=glitch | 4 bx2 | 4 bx-2 | 30 bx0 eyes=blank !puff sign=steam | 10 0
frozen: 90 h=up eyes=wide mouth=oh sign=frost | 10 bx1 | 10 bx-1 | 6 0 ~crack !ice
reboot: 20 eyes=blank | 40 eyes=load fy2 | 30 eyes=power ~boot | 10 eyes=wide | 10 0
lowbat*: 60 eyes=lowbat by4 h-2 h=down mouth=flat | 40 h-3
scan*: 60 eyes=scan mouth=flat | 40 fx3 | 40 fx-3
glitch: 5 bx4 eyes=glitch ~zap | 5 bx-6 tilt6 | 5 bx2 y-4 | 5 turn128 y-10 | 5 0 eyes=glitch | 20 | 8 0
loadwait*: 60 eyes=load h=lap
grow: 16 by4 h-4 eyes=squeeze | 20 > 0 h6 w6 y-6 eyes=shine mouth=grin h=high !magic ~levelup | 30 h2 w2 y0 | 10 0
splash: 6 h=high eyes=squeeze !water ~splash | 14 y-4 l=air | 8 0
stuck*: 10 low8 h=top eyes=squeeze mouth=teeth bx2 | 10 bx-2 sign=sweat
stargaze*: 120 by5 l=sit h=low fy-3 eyes=up | 60 eyes=star mouth=o | 60 eyes=happy
smell: 14 fy2 bx3 eyes=blink h=back | 40 h2 | 20 eyes=happy h0 sign=blush | 8 0
listen*: 40 r=ear eyes=blink tilt4 | 40 fx2 eyes=side
pocketlook: 16 h=belly eyes=side fy3 | 30 r=hip | 20 h=out eyes=blank mouth=flat | 8 0
fourth: 50 fy1 h=belly eyes=blank | 10 eyes=blink | 30 eyes=open mouth=smile | 10 r=wave1 | 10 r=wave2 | 10 r=wave1 | 8 0
`
