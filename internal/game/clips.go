package game

// All actions of Clawd; * goes round and round. The words are explained at Clip.
const clipSource = `
# standing and going
idle*: 70 | 34 > h1 | 34 > h0
idle_look*: 60 | 40 fx2 | 40 fx-2 | 30 fx0
idle_blink: 6 eyes=blink | 6 eyes=open
walk*: 30
run*: 30
sneak*: 14 by2 l=w0 h=front eyes=side fx1 | 14 l=w1 | 14 l=w2 fx-1 | 14 l=w3
carry*: 30 h=top
swim*: 14 low5 h=out bx-1 l=air | 14 h=low bx1 y-1
paddle*: 10 low5 h=low eyes=squeeze | 10 h=out y-1
climb*: 30 back
float*: 40 > y-3 l=air h=out | 40 > y-5 l=air2
fly*: 8 y-7 h=fly l=air | 8 y-6 h=flap l=air2
jump: 5 by2 h-2 h=down | 10 > 0 y-9 l=air h=up h1 | 8 > y0 l=stand h=out h0 | 5 by2 h-1 w1 h=low ~land | 6 0
hop: 4 by2 | 7 > 0 y-5 l=air | 6 > y0 | 4 by1 ~land | 4 0
land: 4 by3 h-2 w2 h=low eyes=squeeze ~land !dust | 8 0
slide*: 10 tilt-2 l=wide h=out eyes=wide | 10 tilt-1
tiptoe*: 12 by-1 l=w0 h=chin | 12 l=w1 | 12 l=w2 | 12 l=w3
held*: 12 l=dang0 h=up eyes=wide sign=sweats | 12 l=dang1
thrown*: 5 turn32 l=air h=up eyes=wide | 5 turn64 | 5 turn96 | 5 turn128 | 5 turn160 | 5 turn192 | 5 turn224 | 5 turn0
splat: 10 by4 h-4 w4 l=wide h=low eyes=cross ~land !dust | 40 eyes=dizzy sign=stars | 12 0
dizzy*: 14 bx-1 tilt-1 eyes=dizzy sign=stars | 14 bx1 tilt1
backidle*: 60 back | 40 > h1 | 40 > h0
backwalk*: 30 back

# hands and head
wave: 8 r=wave1 eyes=happy | 8 r=wave2 | 8 r=wave1 | 8 r=wave2 | 8 r=wave1 | 8 r=wave2 | 6 0
wave2: 8 h=wave1 eyes=happy y-1 | 8 h=wave2 y0 | 8 h=wave1 y-1 | 8 h=wave2 y0 | 8 h=wave1 y-1 | 8 0
nod: 7 fy2 eyes=blink | 7 fy0 eyes=open | 7 fy2 eyes=blink | 7 fy0 eyes=open
shake: 6 fx-2 eyes=blink | 6 fx2 | 6 fx-2 | 6 fx2 | 6 0
clap: 6 h=clap eyes=happy ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 h=clap0 | 6 h=clap ~clap | 6 0
cheer: 6 by2 h=down | 9 > 0 y-6 h=high eyes=happy l=air !confetti ~cheer | 8 > y0 l=stand | 5 by2 | 9 > by0 y-5 l=air | 8 > y0 l=stand | 8 0
point: 40 r=point fx2 | 6 0
pointup: 10 r=high eyes=wide y-1 ~idea | 34 y0 eyes=shine | 6 0
shrug: 10 h=out by-1 eyes=blink tilt1 | 26 | 6 0
think*: 60 r=chin a=belly fx-1 fy-1 eyes=side | 40 fx1 eyes=roll | 40 eyes=blink
bow: 12 fy3 by1 h=belly eyes=blink | 24 | 10 0
salute: 8 r=salute eyes=open by-1 ~tick | 40 | 6 0
beckon: 8 r=point eyes=happy | 8 r=hold2 | 8 r=point | 8 r=hold2 | 8 r=point | 6 0
facepalm: 10 r=face a=hip eyes=blink | 50 fy1 sign=gloom | 8 0
thumbs: 8 r=point2 eyes=happy/open tilt1 ~tick | 40 | 6 0
heartarms: 12 h=heart eyes=happy sign=blush !heart | 16 bx-2 | 16 bx2 !heart | 16 bx-2 | 8 0
handsup: 10 h=high eyes=wide sign=sweats | 40 | 8 0
stretch: 14 > h=high h2 eyes=squeeze by-1 | 40 tilt1 | 26 tilt-1 | 12 0
yawn: 14 > r=mouth eyes=blink h1 mouth=yawn | 46 sign=tear | 10 0 eyes=half | 10 eyes=open
sneeze: 14 > tilt-1 eyes=squeeze h1 | 14 h2 | 6 tilt2 h-2 by2 mouth=laugh ~sneeze !drops | 20 eyes=wince | 8 0
cough: 6 r=mouth by1 eyes=squeeze ~cough | 8 by0 | 6 by1 ~cough | 8 0
scratch: 6 r=ear eyes=blink/open tilt1 | 6 r=up | 6 r=ear | 6 r=up | 6 r=ear | 8 0
taptoe*: 16 l=up4 h=belly eyes=half | 16 l=stand ~tick
lookl: 34 fx-2 | 6 fx0
lookr: 34 fx2 | 6 fx0
lookup: 44 fy-1 eyes=up | 6 0
lookdown: 40 fy2 eyes=blink | 6 0
lookout: 60 r=brow fx2 eyes=side | 40 fx-1 | 8 0
peek*: 50 by5 h-2 low4 eyes=side | 30 eyes=open fx2 | 30 fx-2
hide: 12 h=eyes by3 h-2 | 60 | 10 h=cheek eyes=open/blink | 20 | 8 0
count: 12 r=up eyes=side | 12 r=wave1 | 12 r=high | 12 a=up | 12 a=high eyes=happy | 8 0
secret: 40 r=mouth eyes=side fx2 bx2 | 8 0
hug*: 40 h=hug eyes=happy sign=blush | 30 > h-1 w1 | 30 > h0 w0
highfive: 8 r=reach eyes=happy | 8 y-3 l=air ~clap !stars | 14 y0 l=stand | 6 0
blowkiss: 14 r=mouth eyes=blink | 10 r=point eyes=happy !heart ~kiss | 20 | 6 0
peace: 10 r=ear a=hip eyes=happy/open tilt1 ~shutter | 40 | 6 0

# feelings
happy: 5 by2 | 9 > 0 y-5 h=up eyes=happy l=air ~happy | 8 > y0 l=stand | 5 by2 | 9 > by0 y-4 l=air | 8 > y0 l=stand | 6 0
laugh*: 6 by1 eyes=happy mouth=laugh h=belly | 6 by2 h-1
rofl*: 10 turn192 by0 y-2 l=air h=belly eyes=happy mouth=laugh sign=tear | 10 l=air2 y-3
love*: 20 h=hug eyes=heart sign=blush !heart | 20 tilt1 | 20 tilt-1
shy*: 40 h=cheek eyes=blink sign=blush tilt1 l=in | 40 tilt-1 eyes=side
cry*: 10 eyes=weep sign=tears h=down | 10 by1
sob*: 8 h=eyes by2 h-1 sign=tears | 8 by3
angry*: 8 eyes=angry sign=anger h=hip | 8 bx1 | 8 bx-1
rage*: 4 h=high eyes=furious sign=steam bx1 | 4 bx-1 by1
stomp: 10 l=up1 eyes=angry sign=anger h=hip | 6 l=stand by1 ~land !dust | 10 by0 l=up4 | 6 l=stand by1 ~land !dust | 6 0 eyes=angry
sulk*: 70 back by3 h-1 h=down | 50 tilt1
pout*: 60 eyes=side h=belly fx-2 | 30 h1
shock: 6 y-4 l=air h=up eyes=shock mouth=oh ~gasp | 6 y0 l=wide | 40 sign=gloom | 8 0
scared*: 5 h=cheek eyes=tiny sign=sweat bx1 l=in | 5 bx-1
tremble*: 4 bx1 h=hug eyes=squeeze by1 | 4 bx-1
confused*: 40 r=ear eyes=query tilt1 | 40 tilt-1 eyes=open/query
sleepy*: 40 eyes=half | 30 eyes=blink fy2 tilt1 | 12 eyes=half fy0 tilt0
proud*: 40 h=hip by-1 eyes=blink tilt-1 | 30 h1 !stars
smug*: 50 h=belly eyes=sly tilt1 | 40 tilt1
relief: 20 > h=belly h1 eyes=blink | 24 > h-1 sign=sweat !puff | 10 0
yuck: 10 h=mouth eyes=squeeze mouth=tongue tilt-1 | 30 bx1 | 8 0
gloom*: 50 by2 h=down eyes=blank sign=gloom l=in | 40 h-1
melt*: 30 by4 h-5 w6 l=wide h=low eyes=half | 30 h-5 w7
starry*: 16 h=cheek eyes=star y-1 | 16 y0
teary*: 24 h=pray eyes=tearful | 24 by1
idea: 10 r=high eyes=wide y-2 ~idea !bulb | 30 y0 eyes=shine | 8 0
wink: 8 eyes=open/blink tilt1 ~tick !stars | 26 | 6 0
stare*: 80 eyes=blank | 6 eyes=blink
money*: 14 eyes=money h=clap0 | 14 h=clap
dead: 10 turn64 eyes=cross l=air h=high ~land | 90 | 1 !ghost | 60 | 12 0
begging*: 20 h=pray eyes=tearful fy1 | 20 bx1 | 20 bx-1

# moving for fun
dance*: 10 bx-2 r=high a=hip l=d1 eyes=happy | 10 bx0 h=out l=stand | 10 bx2 a=high r=hip l=d2 | 10 bx0 h=out l=stand
dance2*: 8 by2 h=up tilt-1 eyes=happy | 8 by0 h=down tilt1 | 8 by2 h=up | 8 by0 h=down tilt-1
disco*: 12 r=high a=hip tilt1 eyes=star l=d1 | 12 r=swing2 tilt-1 l=stand | 12 r=high | 12 r=swing2 l=d2
robodance*: 10 r=up a=down fx2 eyes=robot | 10 r=down a=up fx-2 ~tick | 10 h=out fx0 by2 | 10 h=side by0 ~tick
spin: 5 fx3 h=out | 5 back fx0 | 5 0 fx-3 h=out | 5 fx0 | 5 fx3 | 5 back fx0 | 5 0 fx-3 h=out | 8 0 eyes=happy
cartwheel: 24 > x12 turn256 h=high l=air eyes=happy | 1 0 x12 | 24 > x0 | 6 0
flip: 6 by3 h=down | 22 > 0 y-17 turn-128 l=air2 h=belly | 18 > y0 turn-256 | 1 turn0 | 6 by2 h=out l=wide ~land !dust | 10 0 eyes=happy h=high | 8 0
moonwalk*: 8 l=s1 bx1 eyes=sly r=ear | 8 l=w0 bx0 | 8 l=s2 bx-1 | 8 l=w2 bx0
pushup*: 14 turn-64 h=side l=s1 eyes=squeeze y-3 | 14 a=far y-8
jacks*: 9 h=high l=wide y-2 eyes=squeeze | 9 h=down l=in y0 ~step
squat*: 18 by3 h=front eyes=squeeze | 18 by0 h=side
yoga*: 90 > l=up1 h=top eyes=blink tilt1 | 70 > tilt-1
meditate*: 60 > by4 h-1 h=lap eyes=blink l=sit y-2 | 60 > y-3
hula*: 8 bx-2 h=high eyes=happy tool=t_hoop tx-4 ty11 | 8 by1 bx0 | 8 bx2 by0 | 8 by1 bx0
lift*: 24 > h=top by2 eyes=squeeze tool=t_barbell tx-2 | 24 > by0 h=high tx-4 sign=sweat
airguitar*: 6 r=strum1 a=out tilt-1 eyes=squeeze l=wide | 6 r=strum2 tilt-1 by1
tag*: 5 l=r0 h=reach eyes=happy by-1 | 5 l=r1 by0 | 5 l=r2 by-1 | 5 l=r3 by0

# work
type*: 5 r=keys a=keys2 by3 l=sit eyes=code | 5 r=keys2 a=keys ~key | 5 r=keys | 5 a=keys2 r=keys2 ~key | 5 a=keys r=keys ~key
typehard*: 3 r=keys a=keys2 by3 l=sit eyes=bits ~key | 3 r=keys2 a=keys sign=sweat ~key
debug*: 40 r=chin a=keys by3 l=sit eyes=bug | 30 a=keys2 ~key | 30 eyes=side
write*: 8 r=stir1 a=belly eyes=half fy1 tool=t_pencil ~scratch | 8 r=stir2
read*: 90 h=book eyes=half fy1 tool=t_book tx-5 fx-1 | 90 fx1 | 8 r=pad ~page
readup*: 60 h=book eyes=wide tool=t_book tx-5 | 60 eyes=shine
paint*: 14 r=reach a=hold eyes=side tool=t_brush | 14 r=neck | 14 r=out ~brush | 40 r=chin eyes=roll
sketch*: 7 r=stir1 a=hug eyes=half fy1 tool=t_pencil ~scratch | 7 r=stir2 | 7 r=stir1 | 30 eyes=side
hammer*: 14 r=swing a=front eyes=half tool=t_hammer ta-20 | 5 r=stir1 ta50 by1 ~hammer !spark | 8 by0
saw*: 9 r=reach a=front tool=t_saw eyes=squeeze ~saw | 9 r=stir1
solder*: 20 r=stir1 a=front tool=t_iron eyes=side fy1 | 12 !spark ~sizzle
craft*: 10 h=clap0 eyes=half fy1 ~tick | 10 h=clap | 10 r=stir1 a=front ~scratch | 10 r=stir2
chop*: 9 r=swing a=front tool=t_knife eyes=half fy1 | 5 r=stir1 ty1 ~chop
stir*: 9 r=stir1 a=hip tool=t_ladle eyes=happy | 9 r=stir2 | 9 r=stir1 ty1 ~stir | 9 r=stir2 ty0
wok*: 10 h=hold tool=t_pan eyes=wide | 8 h=swing ta-10 y-1 ~sizzle | 10 h=hold ta0 y0
taste: 14 r=belly tool=t_ladle ta128 eyes=blink | 24 mouth=chew | 24 r=side tool= ta0 eyes=shine !stars | 8 0
serve: 12 r=up tool=t_tray ty-2 eyes=happy | 40 fy1 | 8 0
eat*: 10 h=mouth eyes=happy ~munch | 8 h=belly mouth=chew fy1 | 8 fy0 | 8 fy1 | 8 fy0
gobble*: 5 h=mouth mouth=chew eyes=squeeze ~munch !crumb | 5 by1
drink*: 40 r=mouth eyes=blink fy-1 tilt-1 ~sip | 30 r=hold eyes=happy fy0 tilt0
slurp*: 14 h=mouth mouth=o eyes=blink ~slurp | 14 fy1
wash*: 9 r=stir1 a=front eyes=half ~scrub !bubble | 9 r=stir2
sweep*: 12 h=swing2 tool=t_broom ty-3 ta-16 bx-1 eyes=half ~sweep !dust | 12 ta16 bx1
mop*: 12 h=hold tool=t_mop ta-16 bx-2 ~sweep | 12 ta16 bx2
swingsit*: 60 h=up l=sit eyes=happy | 30 eyes=open
swingfore*: 40 h=up l=fore w2 eyes=happy mouth=smile
swingback*: 40 h=up l=tuck w-2 eyes=open
water*: 20 r=out tool=t_can ta16 eyes=happy tilt1 !water ~pour | 20 ty1
hoe: 12 r=high a=up tool=t_hoe ta-40 eyes=squeeze | 6 r=stir1 a=front ta60 by2 ~dig !dirt | 12 | 8 0
sow: 10 a=hug r=belly eyes=half | 10 r=point !seed ~seed | 10 r=low | 8 0
harvest: 10 by3 h=low eyes=half | 12 > by3 h=down | 8 0 h=high eyes=happy y-3 l=air ~pop | 8 y0 l=stand | 8 0
tug: 10 by3 h=low eyes=squeeze | 14 tilt-1 sign=sweat | 10 tilt0 by3 | 14 tilt-2 by2 | 10 0 y-5 h=high l=air eyes=star mouth=laugh ~pop !dirt | 8 y0 l=stand | 6 0
scythe: 10 h=reach tool=t_sickle ta-60 | 8 h=front ta60 bx-2 ~swish !leaf | 8 0
axe: 14 r=high a=up tool=t_axe ta-60 eyes=squeeze | 5 r=stir1 a=front ta50 bx-1 ~axe !chips | 12 | 6 0
mine: 14 r=high a=up tool=t_pick ta-60 eyes=squeeze | 5 r=stir1 a=front ta60 by2 ~pick !spark | 12 | 6 0
pickside*: 5 r=high a=up tool=t_pick ta-60 eyes=squeeze | 8 r=stir1 a=front ta60 by2 bx1
pickdown*: 5 r=high a=up tool=t_pick ta-40 by-1 eyes=down | 8 r=low a=front ta110 by3 eyes=squeeze
pickup*: 5 r=low a=front tool=t_pick ta20 by2 eyes=up | 8 r=high a=up ta-70 by-2 eyes=squeeze
runduck*: 30 by4 h-5 w3 h=low eyes=squeeze
rundash*: 30 tilt1 h=out eyes=fire mouth=grin
runflip: 2 l=air2 h=belly | 20 > turn256 l=air2 h=belly eyes=happy | 1 turn0 l=air h=out eyes=happy
stumble: 8 tilt2 h=up eyes=cross mouth=oh | 18 tilt1 h=out eyes=cross | 10 0 eyes=dizzy
minejump*: 12 l=air h=out eyes=up
minefall*: 7 l=air h=fly eyes=wide | 7 l=air2 h=flap eyes=wide
dig: 12 h=hold tool=t_shovel by2 | 8 by3 ty2 ~dig | 12 by0 h=reach ty0 ta-40 !dirt | 8 0
shaketree: 6 h=reach bx2 eyes=squeeze | 6 bx3 ~rustle | 6 bx2 | 6 bx3 ~rustle | 6 bx2 | 6 bx3 | 6 0
slap: 3 r=high bx-1 eyes=angry | 4 r=far bx3 ~swish | 6 r=point bx2 | 5 0
slapback: 3 a=high eyes=side fx-1 | 4 a=far bx-3 ~swish | 6 a=point bx-2 eyes=sly | 5 0
netround*: 6 r=out a=hold eyes=angry mouth=grin
netswing: 12 r=high tool=t_net ta-50 eyes=side | 6 r=point ta70 bx2 ~swish | 20 by2 | 8 0
cast: 16 r=high tool=t_rod ta-60 eyes=side | 6 r=point ta20 ~swish | 10
fish*: 60 r=hold tool=t_rod ta8 a=hip eyes=half | 40 h1
rodhold*: 60 r=hold a=hip eyes=half | 40 h1
rodback*: 8 r=high a=out eyes=side bx-1 tilt-1 | 20 by1 | 20 by0
rodcast: 5 r=high a=out eyes=squeeze tilt-1 bx-1 | 7 tilt1 bx2 r=point eyes=open | 30 tilt0 bx0 r=hold a=hip
rodwatch*: 24 r=hold a=front eyes=wide by1 | 24 by0
rodbored*: 70 r=hold a=hip eyes=half h1 | 14 eyes=blink mouth=yawn h0 | 40 mouth=yawn | 60 mouth=flat eyes=half
rodbang*: 5 h=hold2 eyes=wide mouth=o y-2 | 12 y0 | 12 by1
rodpull*: 9 h=hold eyes=squeeze bx-1 tilt-1 l=s2 | 9 bx-2
rodstrain*: 4 h=hold eyes=squeeze mouth=teeth bx-2 tilt-2 l=s2 sign=sweat | 4 bx-1
rodgive*: 24 h=hold eyes=open bx0 | 24 by1
rodland*: 6 h=hold2 eyes=sparkle mouth=o y-3 l=air | 40 y0 l=stand
rodshow*: 8 by2 h=down | 9 0 y-6 h=top l=air eyes=star mouth=laugh !stars | 8 y0 l=stand | 14 by1
rodproud*: 50 h=top eyes=happy mouth=smile | 40 by1
rodlost*: 40 r=hold a=hip eyes=sad mouth=flat by1 | 30 eyes=side
reel*: 6 h=hold tool=t_rod ta-14 eyes=squeeze bx-2 tilt-1 ~reel | 6 bx-2 ta-18
showoff: 8 by2 h=down | 60 0 h=top eyes=happy y-1 !stars ~fanfare | 8 0
give: 12 h=point eyes=happy | 40 bx1 | 8 0
take: 12 h=hold2 eyes=shine | 30 h=hug eyes=happy sign=blush | 8 0
pet*: 12 r=point2 eyes=happy tilt1 | 12 r=point
milk*: 10 h=front by3 r=low eyes=half | 10 a=low r=front ~drip
feed: 12 a=hug r=belly | 10 r=out !seed ~seed | 10 r=belly | 10 r=out !seed ~seed | 8 0
phone*: 60 r=ear tool=t_phone eyes=open fx-1 | 50 eyes=happy
photo: 16 h=eyes tool=t_camera tx-4 eyes=blink/open | 30 | 6 ~shutter !flash | 12 | 8 0
sing*: 12 r=mouth tool=t_mic ty2 mouth=sing eyes=blink tilt-1 !note | 12 tilt1 a=out
guitar*: 7 r=strum1 a=out tool=t_guitar ty2 eyes=blink bx-1 | 7 r=strum2 ty0 !note | 7 r=strum1 ty2 bx1 | 7 r=strum2 ty0
flute*: 14 h=chin tool=t_flute ty-1 eyes=blink tilt-1 !note | 14 tilt1
drum*: 6 r=swing a=stir1 tool=t_stick eyes=squeeze l=sit by2 ~drum | 6 a=swing r=stir1 ~drum
piano*: 8 r=keys a=keys2 eyes=blink l=sit by2 tilt-1 !note | 8 r=keys2 a=keys tilt1
conduct*: 12 r=high a=out tool=t_baton eyes=blink | 12 r=out a=up | 12 r=up a=low | 12 r=wave1 a=out
telescope*: 90 r=eyes a=front eyes=open/blink fy-1 | 60 eyes=star/blink
game*: 7 h=pad tool=t_pad tx-5 eyes=side by3 l=sit | 7 tilt1 ~tick | 7 tilt-1 | 7 eyes=wide ~tick
tvwatch*: 80 h=lap by3 l=sit eyes=open | 40 eyes=wide | 60 eyes=happy
magic: 16 r=high tool=t_wand ta-30 eyes=blink | 8 r=point ta40 eyes=shine !magic ~magic | 30 y-2 l=air | 8 0
bigmagic: 30 > y-7 h=high tool=t_wand l=air eyes=glare !magic ~charge | 10 eyes=star !magic ~magic | 40 y-9 | 14 > y0 | 8 0
potion: 14 r=mouth tool=t_flask eyes=squeeze fy-1 ~sip | 30 | 20 tool= r=side eyes=dizzy sign=sparks bx1 | 20 bx-1 | 8 0
push*: 8 h=front bx3 tilt1 l=s1 eyes=squeeze | 8 l=w0 sign=sweat ~scrape
pull*: 8 h=reach bx-3 tilt-1 l=s2 eyes=squeeze | 8 l=w2 ~scrape
throw: 12 r=high tilt-1 eyes=side | 6 r=point tilt1 ~swish | 14 | 6 0
dartaim*: 60 r=point2 tool=t_dart eyes=side fx2 | 60 by1
dartpull*: 14 > r=high tool=t_dart eyes=blink/side fx2 bx-1 tilt-1 | 26 by1
dartthrow: 5 r=point eyes=wide fx2 bx2 tilt1 | 20 | 9 0
wind*: 10 r=reach eyes=side ~tick | 10 r=point | 10 r=swing2 | 10 r=hold
build*: 12 r=swing tool=t_hammer ta-30 eyes=half | 5 r=stir1 ta40 ~hammer | 10 | 30 r=chin tool= eyes=side
wrap*: 10 h=clap0 eyes=half fy1 ~paper | 10 h=belly | 10 h=clap | 10 r=stir1
blow: 24 > h2 w1 eyes=squeeze mouth=o h=hip | 30 h-1 w0 tilt1 mouth=o ~blow !puff | 10 0
toast_: 12 r=reach eyes=happy | 8 y-2 ~clink !stars | 24 y0 | 6 0
fan*: 7 r=hold2 tool=t_fan eyes=blink | 7 ta16

# sitting, lying, washing
sit*: 90 by3 l=sit h=lap | 40 h1 | 40 h0
chair*: 40 by2 l=dang0 h=lap | 40 l=dang1
kindle: 14 by3 l=sit h=front eyes=half fy1 | 5 h=clap ~tick !spark | 11 h=clap0 | 5 h=clap ~tick !spark | 11 h=clap0 | 5 h=clap ~tick !spark | 8 h=clap0 eyes=wide | 26 > h=hip h2 w1 mouth=o eyes=squeeze | 22 h-1 w0 tilt1 ~blow | 22 0 by1 h=cheek eyes=star | 18 y-1 | 6 0
sitdrink*: 50 by3 l=sit r=mouth eyes=blink fy-1 ~sip | 50 r=hold eyes=happy fy0
sleep*: 60 > by4 h-2 w1 eyes=sleep h=down !zz | 60 > h-1 w0
nap*: 50 > by3 l=sit h=belly eyes=sleep fy2 tilt1 !zz | 50 > h1
snore*: 40 > by4 h-2 w2 eyes=sleep mouth=yawn h=down !zz ~snore | 40 > h0 w0
bed*: 70 > eyes=sleep !zz h=down | 70 > h1
wake: 20 eyes=half | 14 eyes=blink | 24 > h=high h2 eyes=squeeze mouth=yawn | 10 0
bath*: 40 low4 h=out eyes=blink sign=blush !steam | 40 y-1
soak*: 60 h=out eyes=blink sign=blush !steam | 60 y-1 | 60 y0 eyes=content | 60 y-1
scrub*: 8 r=top a=ear eyes=squeeze !bubble ~scrub | 8 a=top r=ear
teeth*: 6 r=mouth tool=t_tooth eyes=side ~scrub | 6 r=cheek
umbrella*: 60 r=hold tool=t_umbrella tx-2 | 40 h1 fx-1
dress: 10 y-2 h=high eyes=blink ~cloth !stars | 10 fx3 y0 | 6 back fx0 | 10 0 h=hip eyes=happy tilt1 | 30 | 6 0
mirror*: 40 r=ear a=hip eyes=happy tilt1 | 40 tilt-1 eyes=open/blink

# with a thing in his hands
skate*: 40 y-4 h=out l=wide tilt-1 tool=t_skateboard tx-12 ty11 | 40 tilt1 by1
skatepush*: 12 y-4 h=out l=s1 by1 tool=t_skateboard tx-12 ty10 ~step | 26 l=stand by0 ty11
reach: 10 r=reach fx2 | 14 r=far ~tick | 8 0
shakebox: 8 h=hold2 y-1 eyes=side | 7 bx-1 h=hold ~rustle | 7 bx1 h=hold2 | 7 bx-1 h=hold ~rustle | 7 bx1 h=hold2 | 16 bx0 eyes=wide h=high !stars ~pop | 20 eyes=happy | 8 0
coininsert: 12 r=reach fx2 | 12 r=point ~coin | 10 0
hold*: 60 r=point eyes=content by1 | 40 r=reach | 50 r=point eyes=blink/open
kite*: 50 r=high a=up fy-1 eyes=up | 40 r=up a=high by1 bx-1 | 50 r=high a=up by0 bx0 eyes=happy | 30 r=up bx1
inspect*: 70 r=low tool=t_magnifier eyes=blink/big fx1 | 40 bx2 fy1 | 40 bx-1 fy0
bubbles*: 24 r=front tool=t_bubblewand ty-2 eyes=blink | 50 eyes=happy r=hold !bubble ~blow
mug*: 60 r=hold tool=t_mug eyes=content | 50 r=chin ty-1 eyes=blink ~sip | 30 r=hold ty0 eyes=content
readletter*: 80 h=book tool=t_letter tx-5 eyes=half fy1 | 60 eyes=open | 40 eyes=happy
lampwalk*: 30 r=out tool=t_lamp
lampstand*: 60 r=out tool=t_lamp eyes=open | 40 h1
sparkler*: 16 r=high tool=t_sparkler eyes=happy tilt1 | 16 r=wave2 tilt-1
flagwave*: 10 r=high tool=t_flag eyes=happy ta-16 | 10 ta16 tilt1
balloonhold*: 50 r=up tool=t_balloon eyes=happy | 50 h1 bx1
laptop*: 5 r=keys a=keys2 by1 l=sit eyes=half tool=t_laptop tx-4 ty4 | 5 r=keys2 a=keys tx-3 ty5 ~key | 5 r=keys tx-4 ty4 | 5 a=keys2 r=keys2 tx-3 ty5 ~key
laptopthink*: 60 r=chin a=keys by1 l=sit eyes=side tool=-t_laptop tx-4 ty4 | 60 eyes=up
violin*: 14 r=strum1 a=chin tool=-t_violin ty-3 ta-32 eyes=blink tilt-1 !note | 14 r=hold tilt1
drums*: 6 r=swing a=stir1 tool=t_drumset tx-11 ty13 eyes=squeeze l=sit by1 ~drum | 6 a=swing r=stir1 tx-6 ty6 ~drum
maraca*: 8 r=wave1 tool=t_maraca a=hip eyes=happy l=d1 | 8 r=wave2 l=stand | 8 r=wave1 l=d2 | 8 r=wave2 l=stand
rose: 14 r=point tool=t_rose eyes=content sign=blush | 50 bx1 | 8 0
lollipop*: 50 r=hold2 tool=t_lollipop tx-3 eyes=content | 40 r=chin ty-1 eyes=blink
rollpin*: 10 h=pad tool=t_rollingpin tx-5 ty1 eyes=half by1 | 10 bx1 ty2 by2
potcarry*: 30 h=hold tool=t_pot tx-8 ty0
flipcake: 12 r=out tool=t_pan ta16 eyes=side | 8 r=up ta-16 eyes=up !pancake ~swish | 26 | 10 r=out ta0 eyes=wide ~pop | 14 eyes=happy | 8 0
palette*: 40 a=hold r=up tool=-t_palette eyes=side | 30 r=reach | 40 eyes=half/open
capewind*: 10 h=hip tilt-1 eyes=open bx1 | 10 bx0

# states
hungry*: 30 h=belly eyes=sad mouth=drool by1 | 30 h-1 ~growl
starving*: 50 by4 h-3 w3 l=wide h=low eyes=blank mouth=drool | 40 h-4
exhausted*: 40 by3 h-2 h=low eyes=tired mouth=tongue sign=sweat | 40 h-1
cold*: 4 h=hug x1 sign=flake | 4 x-1 | 4 x1 | 4 x-1 | 4 x1 | 4 x-1 | 40 x0 !steam | 6 eyes=blink | 30 eyes=open
hot*: 24 h=out eyes=tired mouth=tongue sign=sweat by2 | 24 h-1
wet*: 30 h=out eyes=blank !drops | 5 bx2 eyes=squeeze !drops | 5 bx-2 | 5 bx2 !drops | 5 bx-2 | 20 bx0
sick*: 50 by3 h-1 h=belly eyes=half sign=blush | 40 tilt1
zapped: 4 h=high l=wide eyes=shock ~zap !spark | 4 bx1 | 4 bx-1 eyes=glitch | 4 bx1 | 4 bx-1 | 30 bx0 eyes=blank !puff sign=steam | 10 0
frozen: 90 h=up eyes=wide sign=flake | 10 x1 | 10 x-1 | 6 0 ~crack !ice
reboot: 20 eyes=blank | 40 eyes=load fy1 | 30 eyes=power ~boot | 10 eyes=wide | 10 0
lowbat*: 60 eyes=lowbat by2 h-1 h=down | 40 h-2
scan*: 60 eyes=scan | 40 fx2 | 40 fx-2
glitch: 5 bx2 eyes=glitch ~zap | 5 bx-3 tilt2 | 5 bx1 y-2 | 5 turn128 y-5 | 5 0 eyes=glitch | 20 | 8 0
loadwait*: 60 eyes=load h=lap
grow: 16 by2 h-2 eyes=squeeze | 20 > 0 h3 w3 y-3 eyes=shine h=high !magic ~levelup | 30 h1 w1 y0 | 10 0
splash: 6 h=high eyes=squeeze !water ~splash | 14 y-2 l=air | 8 0
stuck*: 10 low4 h=top eyes=squeeze bx1 | 10 bx-1 sign=sweat
stargaze*: 120 by3 l=sit h=low fy-2 eyes=up | 60 eyes=star | 60 eyes=happy
smell: 14 fy1 bx2 eyes=blink h=back | 40 h1 | 20 eyes=happy h0 sign=blush | 8 0
listen*: 40 r=ear eyes=blink tilt1 | 40 fx1 eyes=side
pocketlook: 16 h=belly eyes=side fy2 | 30 r=hip | 20 h=out eyes=blank | 8 0
fourth: 50 fy1 h=belly eyes=blank | 10 eyes=blink | 30 eyes=open | 10 r=wave1 | 10 r=wave2 | 10 r=wave1 | 8 0
`
