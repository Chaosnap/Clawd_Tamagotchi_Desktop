package snd

// The games. They go on without a pause.
const tunesGames = `
song arcade 124 room=.9 echo=.75 rest=8 times=4 gain=2.138
track lead pulse v=.43 pan=.05
track alt square v=.36 pan=.25
track arp thin v=.34 at=74 pan=-.3
track b1 trib v=1.18
track k kickb v=.12
track s snareb v=.07
track h hat v=.07 pan=-.2
track o hato v=.04 pan=.25
[I 4]
ch Cm7 | Cm7 | Ab6 | G7
arp !1234123412341234
b1 !1..1..1.1..1..5.
k !x...x...x...x...
o !..x...x...x...x.
[A 8]
ch Cm7 | Cm7 | Ab6 | Bb6 | Cm7 | Cm7 | Abmaj7 | G7
lead c5 . eb . g . . f . eb . c . bb4 c5 . | . . eb . g . bb . g _ _ _ . . . . | c6 . bb5 . ab . . g . f . eb . c d . | . . d . f . ab . g _ f _ d _ bb4 _ | c5 . eb . g . . f . eb . c . bb4 c5 . | . . eb . g . c6 . bb5 _ _ _ g _ _ _ | ab _ _ g _ _ eb _ c _ _ _ eb _ f _ | g _ _ _ f _ _ _ d _ _ _ b4 _ _ _
arp !1234123412341234
b1 !1..1..1.1..1..5. | 1..1..1.1..1.5a.
k !x...x...x...x...
s !....x.......x... | ....x.......x.-x
h !x.xxx.xxx.xxx.xx
o !..x...x...x...x.
[B 8]
ch Fm9 | Bb13 | Ebmaj9 | Abmaj9 | Dm7b5 | G7b9 | Cm9 | C7
lead c6 _ _ _ ab5 _ _ bb _ _ c6 _ _ _ ab5 _ | g _ _ _ _ _ _ f _ _ d _ _ _ f _ | bb _ _ _ g _ _ f _ _ g _ _ _ bb _ | c6 _ _ _ _ _ _ bb5 _ _ g _ _ _ eb _ | f _ _ _ ab _ _ c6 _ _ ab5 _ _ _ f _ | d _ _ _ f _ _ ab _ _ b _ _ _ d6 _ | c _ _ _ bb5 _ _ g _ _ eb _ _ _ d _ | c _ _ _ e _ _ _ g _ _ _ bb _ _ _
alt ab4 _ _ _ f _ _ _ _ _ _ _ _ _ _ _ | d _ _ _ _ _ _ _ bb4 _ _ _ _ _ _ _ | g _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ | eb5 _ _ _ _ _ _ _ c _ _ _ _ _ _ _ | d _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ | b4 _ _ _ _ _ _ _ f5 _ _ _ _ _ _ _ | eb _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ | e _ _ _ _ _ _ _ _ _ _ _ _ _ _ _
arp v=.7 !1234123412341234
b1 !1..1..1.1..1..5. | 1..1..1.1..1.5a.
k !x...x...x...x...
s !....x.......x... | ....x.......x.-x
h !x.xxx.xxx.xxx.xx
o !..x...x...x...x.
[C 4]
ch Cm7 | Bb6 | Ab6 | G7
alt [c6 g5] [eb g] [c6 g5] [eb g] | [bb f] [d f] [bb f] [d f] | [ab eb] [c eb] [ab eb] [c eb] | [g d] [b4 d5] [g b] [d6 f]
b1 !1.......1.......
k !x.......x.......
h !x.x.x.x.x.x.x.x.
> I / A A B A:-o C B A

song mine 92 room=2.8/.5 echo=.75 rest=-1 loud=-18 gain=1.346
track pad pad v=.42 at=55 n=3
track b1 sub v=.62
track bb acid v=.3 oct=0 layer=1
track plk pluck v=.56 pan=.2
track kal kalimba v=.40 pan=-.25
track k heart_ v=1.56
track an anvil v=.03 pan=.5
track dr drip_ v=.09 pan=-.5
track h hat v=.34 pan=-.3 layer=1
track s rim v=.42 pan=.1 layer=1
track kk kick v=.5 layer=2
track str strings v=.34 pan=-.15 layer=2
[A 8]
ch Em9 | Em9 | Cmaj7#11 | Cmaj7#11 | Em9 | Em9 | Am9 | B7b9
plk e4 . b . . . e5 . . . d . . . b4 . | g . . . f# . . . . . . . . . . . | e4 . b . . . e5 . . . f# . . . d . | b4 . . . . . . . . . . . . . . . | e4 . b . . . e5 . . . g . . . f# . | d . . . b4 . . . . . . . . . . . | c5 . e . . . a . . . g . . . e . | d# . . . f# . . . c . . . b4 . . .
pad !x_______________
b1 !1_______........ | ........1___5___
bb !1..1..1.1..1..5.
k !x...............
an ! ......x.....x... | ................
dr !............x... | ................ | ....x..........x | ................
h !x.x.x.xxx.x.x.x.
s !....x.......x..x
kk !x..x..x.x..x....
[B 8]
ch Am9 | Em9 | Fmaj7#11 | Em9 | Am9 | Cmaj9 | B7sus | B7b9
kal c5 _ _ e b _ _ a | g _ _ _ _ _ . . | . . a4 b e5 _ _ d | b4 _ _ _ _ _ . . | c5 _ _ e b _ _ c6 | b5 _ _ g e _ _ _ | . . e f# a _ _ f# | d# _ _ _ c _ _ _
str e4 _ | g _ | a _ | b _ | c5 _ | b4 _ | a _ | f# d#
pad !x_______________
plk !1...2...3...4...
b1 !1_______........ | ........1___5___
bb !1..1..1.1..1..5.
k !x.......x.......
dr !..........x..... | ................
h !x.x.x.xxx.x.x.x.
s !....x.......x..x
kk !x..x..x.x..x....
> / A A:-plk B A

song boss 140 room=1.5 echo=.75 rest=-1 loud=-15.5 gain=1.864
track b1 sbass v=.86
track str strings v=.27 at=60 pan=-.2
track br brass v=.50 pan=.15
track lead synth v=.37 pan=0
track tk taiko v=.28
track tr taikor v=.05 pan=.35
track k kick v=.18
track s snareb v=.07
track h hat v=.08 pan=-.3
track cr crash v=.07 pan=.25
[I 4]
ch Em | Em | C | B7
b1 !1.11.11.1.11.1a.
tk !x..x..x...x.x...
tr !..x..x..x..x.xxx
cr !x............... | ................ | ................ | ............x...
[A 8]
ch Em | Em | C | D | Em | G | F | B7
br e4 _ _ . e _ g _ f# _ e _ . . b _ | a _ _ g _ _ f# _ g _ _ _ . . . . | e _ _ . e _ g _ c5 _ b4 _ . . g _ | a _ _ b _ _ a _ f# _ _ _ . . . . | e _ _ . e _ g _ f# _ e _ . . b _ | d5 _ _ b4 _ _ g _ d5 _ _ _ . . . . | c _ _ a4 _ _ f _ a _ c5 _ f _ _ _ | d# _ _ _ b4 _ _ _ f# _ _ _ a _ _ _
str !xxxxxxxxxxxxxxxx
b1 !1.11.11.1.11.1a.
k !x.....x.x.......
s !....x.......x... | ....x..x.x..x.xx
h !x.x.x.x.x.x.x.x.
tk !x..x..x...x.x...
cr !x............... | ................
[B 8]
ch Am | Em | F | C | Am | G | F#m7b5 | B7
lead c6 _ _ _ _ _ b5 _ a _ _ _ e _ _ _ | g _ _ _ _ _ f# _ e _ _ _ _ _ _ _ | a _ _ _ _ _ g _ f _ _ _ c6 _ _ _ | g5 _ _ _ _ _ _ _ e _ _ _ _ _ _ _ | c6 _ _ _ _ _ b5 _ a _ _ _ c6 _ _ _ | d _ _ _ _ _ c _ b5 _ _ _ g _ _ _ | a _ _ _ c6 _ _ _ e _ _ _ c _ _ _ | b5 _ _ _ a _ _ _ f# _ _ _ d# _ _ _
str !x.xxx.xxx.xxx.xx
b1 !1.1.1.1.1.1.1.5.
k !x.......x.......
s !....x.......x...
h !x.xxx.xxx.xxx.xx
tk !..x..x....x..x.. | ..x..x..xxxxxxxx
cr !x............... | ................ | ................ | ................
> I / A A B A:-str

song runner 168 room=1 echo=.75 rest=-1 loud=-16 gain=1.022
track lead brass v=.86 pan=.1
track alt steel v=.62 pan=.2
track gtr uke v=.58 at=66 pan=-.25
track org organ v=.55 at=64 pan=.25
track bass pickbass v=.75
track k kick v=.76
track s snare v=.54
track h hat v=.31 pan=-.3
track w wood v=.17 pan=.4
track cr splash_ v=.47 pan=.3
[I 4]
ch D | D | G | A7
bass !1.5.8.5.
gtr !.x.x.x.x
k !x...x...
w !x..x..x. | ..x..x.x
[A 16]
ch D | D | G | A7 | D | Bm | Em7 | A7 | D | D7 | G | Gm6 | D/F# | B7 | E7 A7 | D
lead d5 _ f# d a _ f# _ | . f# e d f# _ _ _ | g _ b g d6 _ b5 _ | a _ g e c# _ . . | d _ f# d a _ f# _ | . b a f# d _ _ _ | e _ g b a _ g _ | e _ c# e a4 _ . . | d5 _ f# d a _ f# _ | . a b c6 a5 _ _ _ | b _ g b d6 _ b5 _ | bb _ g bb d6 _ _ _ | a5 _ f# a d6 _ a5 _ | b _ a _ f# _ d# _ | e _ g# b a _ g e | d _ _ _ . . . .
bass !1.5.8.5. | 1.5.8.5. | 1.5.8.5. | 1.5.7.a.
gtr !.x.x.x.x
k !x...x...
s !..x...x. | ..x...x. | ..x...x. | ..x..xxx
h !xxxxxxxx
cr !x....... | ........ | ........ | ........
[B 16]
ch G | A | F#m | Bm | G | A | D | D7 | G | A/G | F#m | B7 | Em | Gm6 | A7 | A7
alt b5 _ _ d6 _ b5 g _ | a _ _ c#6 _ a5 e _ | a _ _ c#6 _ a5 f# _ | f# _ _ d _ _ . . | b _ _ d6 _ b5 g _ | e6 _ _ c# _ a5 e _ | f# _ a _ d6 _ _ _ | c _ _ _ a5 _ f# _ | g _ _ b _ g d _ | e _ _ a _ e c# _ | f# _ _ a _ f# c# _ | d# _ f# _ a _ b _ | g _ _ b _ g e _ | g _ _ bb _ g d _ | e _ a _ c#6 _ e _ | a5 _ _ _ . . . .
org !.x.x.x.x
bass !1.3.5.8.
k !x..xx...
s !..x...x. | ..x...x. | ..x...x. | ..x.x.xx
h !x.x.x.x.
w !..x..x.x | .x..x.x.
[C 8]
ch D | D | G | G | D | D | A7 | A7
w !x..x..x. | ..x..x.x
k !x...x...
s !........ | ........ | ........ | ....x.xx | ........ | ........ | ....x.x. | xxxxxxxx
alt d5 . a . f# . a . | d6 . a5 . f# . a . | b . g . d . g . | b . g . d6 . b5 . | a . f# . d . f# . | a . f# . d6 . a5 . | e . g . c#6 . a5 . | [e6 c#] [a5 g] [e c#] [a4 g]
bass !1....... | ....5.8. 
h !x.xxx.xx
> I / A A:-gtr B A C B:-org

song hunt 126 swing=66 room=1.3 echo=.75 rest=-1 gain=2.294
track cl reed v=.69 pan=.1
track vib vibes v=.54 at=62 pan=.25
track piz pizz v=.86 pan=-.25
track gtr steelg v=.44 at=61 pan=-.3
track bass upright v=.56
track r ride v=.16 pan=.3
track s brush v=.24
track rm rim v=.16 pan=-.15
track sn snap v=.22 pan=.2
[A 8]
ch Gm6 | Gm6 | Eb7 | D7#9 | Gm6 | Gm6 | Am7b5 D7b9 | Gm6
cl g4 _ . bb . _ a bb | . d5 _ c# _ _ . . | . g _ f _ db bb4 g | . . f# a c5 _ _ _ | g4 _ . bb . _ a bb | . d5 _ g _ _ f# g | eb _ c _ a4 _ f# _ | g _ _ _ _ _ . .
piz . . . . . . . . | . . . . . . d5 c# | . . . . . . . . | . . . . . . a5 g# | . . . . . . . . | . . . . . . . . | . . . . . . . . | . . d5 c# d _ g _
bass !1.2.3.5. | 8.7.5.a. | 1.3.5.8. | 1.3.5.a.
r !x.xxx.xx
sn !..x...x.
rm !.......x | ........
[B 8]
ch Cm7 | F9 | Bbmaj7 | Ebmaj7 | Am7b5 | D7b9 | Gm6 | D7#9
vib eb5 _ . g _ . bb _ | a _ . f _ . eb _ | d _ . f _ . a _ | g _ _ _ _ _ . . | eb _ . c _ . g _ | f# _ . eb _ . c _ | bb4 _ d5 _ g _ _ _ | f# . f . c . a4 .
bass !1.2.3.5. | 1.3.5.a. | 1.3.5.8. | 1.7.5.a.
gtr !..x...x.
r !x.xxx.xx
s !..x...x.
rm !...x...x | ........
[C 8]
ch Gm6 | Gm6 | Eb7 | D7#9 | Gm6 | Gm6 | Eb7 D7b9 | Gm6
piz g4 . g . bb . g . | db5 . c . bb4 . g . | g . g . bb . db5 . | c . a4 . f# . . . | g . g . bb . g . | db5 . c . bb4 . g . | g . bb . a . f# . | g . . . d5 . g4 .
vib . . . . d5+g5 _ _ _ | . . . . . . . . | . . . . db5+g5 _ _ _ | . . . . . . f5+a5 . | . . . . d5+bb5 _ _ _ | . . . . . . . . | . . . . . . . . | . . . . . . . .
bass !1....... | ......a.
sn !..x...x.
rm !x....... | ...x....
> / A A:-sn B A C B:-gtr

song circuit 75 room=2/.5 echo=.75 rest=-1 wow=.03 loud=-18.5 gain=1.893
track keys rhodes v=.39 at=61
track plk pluck v=.54 pan=.25
track kal kalimba v=.44 pan=-.25
track b1 sub v=.6
track pad glass v=.34 at=64
track k kickm v=.41
track c clave v=.05 pan=.35
track r rim v=.09 pan=-.3
track h hat v=.12 pan=-.35
track g beep_ v=.02 pan=.55
track gg glitch_ v=.08 pan=-.55
[A 8]
ch F#m9 | F#m9 | Dmaj9 | E6 | F#m9 | A6 | Bm9 | C#7#9
plk f#4 . . c#5 . . e . . a . . g# . . . | . . e . . c# . . b4 . . . . . . . | f# . . c#5 . . f# . . a . . e . . . | . . g# . . e . . b4 . . . . . . . | f# . . c#5 . . e . . a . . c#6 . . . | . . a5 . . e . . c# . . . . . . . | d . . f# . . a . . c#6 . . b5 . . . | . . g# . . f . . e . . . . . . .
keys !x...........o... | ..x.......x.....
b1 !1_____..1___..5. | 1_______..1_..a.
k !x.....x...x..... | x.....x.......x.
r !....x.......x...
h !..x...x...x...x.
c !...x..x....x..x. | ................
g !................ | ..........x.x...
[B 8]
ch Dmaj9 | E/D | C#m7 | F#m9 | Bm9 | E13 | Amaj9 | C#7#9
kal f#5 _ _ a _ _ c#6 _ _ _ _ _ b5 _ _ _ | g# _ _ _ _ _ e _ _ _ _ _ . . . . | e _ _ g# _ _ b _ _ _ _ _ g# _ _ _ | f# _ _ _ _ _ c# _ _ _ _ _ . . . . | d _ _ f# _ _ a _ _ _ _ _ g# _ _ _ | f# _ _ _ _ _ c# _ _ _ _ _ d _ _ _ | e _ _ g# _ _ c#6 _ _ _ _ _ b5 _ _ _ | g# _ _ _ _ _ f _ _ _ _ _ e _ _ _
pad !x_______________
keys !x...........o... | ..x.......x.....
b1 !1_____..1___..5. | 1_______..1_..a.
k !x.....x...x..... | x.....x.......x.
r !....x.......x...
h !..x...x...x...x.
gg !................ | .............x..
> / A A:-c B A:-keys B

song tank 72 room=3/.4 echo=.75 rest=-1 loud=-18.5 gain=3.162
track mar marimba v=.51 pan=.2
track harp harp v=.42 at=64 pan=-.25
track pad air v=.41 at=64
track lead ocarina v=.44 pan=.05
track box celesta v=.46 pan=.3
track b1 sub v=.5
track d drip_ v=.13 pan=.4
track w woodl v=.11 pan=-.35
[A 8]
ch Gmaj9 | A/G | Gmaj9 | A/G | Em9 | F#m7 | Gmaj9 | A6
mar [d5 b4 d5] g [. f# e] d | [e c# e] a [. g e] c# | [d b4 d5] g [. a b] d6 | [c# a5 e] [. c#6 a5] e _ | [g e b4] [. e5 g] b _ | [a e c#] [. e a] c#6 _ | [b5 f# d] [. f# b] d6 [. c# b5] | [a e c#] [. a4 c#5] e _
pad !x___
b1 !1___
d !............x... | ................ | ......x......... | ..............x.
w !x.....x...x..... | ....x.......x...
[B 8]
ch Cmaj7#11 | D6 | Bm7 | Em9 | Cmaj9 | D/C | Gmaj9 | A6
lead e5 _ g b | a _ f# d | f# _ a d6 | b5 _ _ _ | e _ g b | d6 _ a5 f# | g _ _ b | a _ e _
harp !1.2.3.4.5.4.3.2.
pad !x___
b1 !1___
box . . . [b5 g d] | . . . . | . . . [d6 b5 f#] | . . [e6 b5 g] [e b4 g] | . . . . | . . . [a5 f# d] | . . [d6 b5 f#] [d b4 g] | . . . .
w !x.....x...x..... | ....x.......x...
> / A A:-w B A:-pad B:-lead

song darts 128 swing=65 room=1.1 echo=.75 rest=-1 gain=1.730
track pno wurli v=.46 at=62 pan=-.15
track lead organ v=.62 pan=.12
track gtr steelg v=.79 pan=.25
track bass upright v=.57
track k kickm v=.58
track s brush v=.25
track r ride v=.16 pan=.3
track sn snap v=.23 pan=-.3
[A 12]
ch F6 | Bb9 | F6 | F7 | Bb9 | Bdim7 | F/C | D7b9 | Gm7 | C13 | F6 D7b9 | Gm7 C13
lead . . c5 d f _ d _ | . f _ d _ _ c _ | a4 _ c5 d f _ a _ | ab _ g _ f _ d _ | . . f g ab _ f _ | . ab _ f _ _ d _ | c _ f _ a _ f _ | eb _ d _ c _ a4 _ | bb _ d5 _ f _ a _ | g _ e _ d _ bb4 _ | a _ c5 _ f# _ a _ | bb _ g _ e _ . .
pno !..x..x.. | ..x..o.x
bass !1.3.5.6. | 1.3.5.a. | 1.3.5.6. | 8.7.5.a. | 1.3.5.6. | 1.3.5.a. | 1.5.1.3. | 1.3.5.a. | 1.3.5.7. | 1.3.5.a. | 1.5.1.a. | 1.5.1.a.
k !x...x...
s !..x...x.
r !x.xxx.xx
[B 12]
ch F6 | Bb9 | F6 | F7 | Bb9 | Bdim7 | F/C | D7b9 | Gm7 | C13 | F6 | C7#9
gtr c5 _ [d eb e] f _ . . | . . [f g ab] f _ d _ | c _ a4 _ c5 _ . . | . [c eb] f _ ab _ f _ | d _ _ f _ _ bb _ | ab _ _ f _ _ d _ | c _ [f g a] c6 _ a5 _ | f# _ eb _ c _ a4 _ | [bb d5 f] a _ g _ f | e _ d _ bb4 _ g _ | a _ c5 _ f _ _ _ | . . . . . . . .
pno !..x..x.. | ..x..o.x
bass !1.3.5.6. | 1.3.5.a. | 1.3.5.6. | 8.7.5.a. | 1.3.5.6. | 1.3.5.a. | 1.5.1.3. | 1.3.5.a. | 1.3.5.7. | 1.3.5.a. | 1.3.5.6. | 1.3.5.a.
sn !..x...x.
r !x.xxx.xx
> / A B A:-lead B

song claw 132 room=1.2 echo=.5 rest=-1 gain=0.878
track lead organ v=.61 pan=.1
track gl glock v=.29 pan=.3
track acc accordion v=.38 at=64 pan=-.2
track b1 trib v=1.53
track k kickm v=.44
track s snare v=.29
track t tamb v=.14 pan=.35
track w wood v=.09 pan=-.35
[A 8]
ch C6 | C#dim7 | Dm7 | G7 | C6 | A7 | D7 | G7
lead g5 . e . [g a] g e . | g . e . bb _ . . | a . f . [a b] a f . | a . f . d _ . . | g . e . c6 . b5 . | a . g . e . c# . | d . f# . a . c6 . | b5 . a . g . f .
acc !.x.x.x.x
b1 !1.5.1.5.
k !x...x...
s !..x...x. | ..x..xx.
t !..x...x.
[B 8]
ch F6 | F#dim7 | C/G | A7 | Dm7 | G7 | C6 | G7
gl a5 _ c6 _ f _ c _ | a5 _ c6 _ eb _ c _ | g5 _ c6 _ e _ c _ | c# _ e _ g _ e _ | f _ d _ a5 _ d6 _ | b5 _ d6 _ f _ d _ | [e g] [e c] [g5 c6] [g5 e] | d _ g _ b4 _ . .
acc !.x.x.x.x
b1 !1.5.1.5.
k !x...x...
s !..x...x.
w !..x..x.x | .x..x...
[C 8]
ch Ab6 | Ab6 | Eb6 | Eb6 | Ab6 | Ab6 | G7 | G7
lead c6 . ab5 . [c6 db] c ab5 . | eb _ _ ab _ _ . . | bb . g . [bb c6] bb5 g . | eb _ _ bb4 _ _ . . | c6 . ab5 . [c6 db] c ab5 . | eb6 _ _ c _ _ . . | b5 . d6 . g5 . b . | d . f . g _ _ _
gl . . . . . . . . | . . . . . . ab6 eb | . . . . . . . . | . . . . . . g6 eb | . . . . . . . . | . . . . . . ab6 c7 | . . . . . . . . | . . . . . . . .
acc !.x.x.x.x
b1 !1.5.1.5.
k !x...x...
s !..x...x. | ..x.xxxx
t !x.x.x.x.
> / A A:-t B A C A B:-s

song stall 98 swing16=57 room=1.4 echo=.75 rest=20 times=4 gain=1.891
track keys wurli v=.38 at=61 pan=-.15
track bp pickbass v=.56
track lead reed v=.51 pan=.1
track pip pipa v=.62 pan=.3
track zh zheng v=.74 pan=-.3
track k kick v=.38
track s snare v=.35
track cl snap v=.15 pan=.15
track h hat v=.14 pan=-.3
track cg conga v=.12 pan=.35
track sh shaker v=.08 pan=.4
[I 4]
ch Dm9 | G13 | Cmaj9 | A7#9
keys !x..o..x...x.o...
bp !1.....1.5..8..7. | 1.....1.5..7..a.
h !x.xxx.xxx.xxx.xx
[A 8]
ch Dm9 | G13 | Cmaj9 | A7#9 | Dm9 | G13 | Em7 | A7b9
lead . . a4 _ c5 _ d _ f _ _ e _ _ d _ | e _ _ _ _ _ d _ b4 _ _ _ . . . . | . . g _ b _ c5 _ e _ _ d _ _ b4 _ | c5 _ _ _ _ _ g4 _ e _ _ _ . . . . | . . a _ c5 _ d _ f _ _ a _ _ g _ | e _ _ f _ _ e _ d _ b4 _ . . . . | g5 _ _ _ f# _ e _ d _ _ _ b4 _ _ _ | c#5 _ _ _ e _ _ _ g _ _ _ bb _ _ _
pip . | . . . . . . . . . . . . [g5 g] [g g] a _ | . | . . . . . . . . . . . . [e5 e] [e e] g _ | . | . | . | .
keys !x..o..x...x.o...
bp !1.....1.5..8..7. | 1.....1.5..7..a.
k !x.....x...x..... | x.....x..x......
s !....x..-.-..x... | ....x..-.-..x..-
h !x.xxx.xxx.xxx.xx
cg !..x..x....x..x.. | ......x.x.....xx
[B 8]
ch Fmaj9 | E7#9 | Am9 | D9 | Fmaj9 | E7#9 | Am9 | A7#9
zh c6 _ _ a5 _ _ g _ e _ _ _ _ _ _ _ | . . e _ g _ a _ b _ _ g _ _ e _ | g _ _ a _ _ c6 _ e _ _ _ _ _ _ _ | d _ _ c _ _ a5 _ f# _ _ _ . . . . | c6 _ _ a5 _ _ g _ e _ _ _ _ _ _ _ | . . e _ g _ b _ d6 _ _ b5 _ _ g# _ | a _ _ _ c6 _ _ _ b5 _ _ g _ _ e _ | c# _ _ _ _ _ _ _ . . . . . . . .
lead a4 _ _ _ _ _ _ _ c5 _ _ _ _ _ _ _ | b4 _ _ _ _ _ _ _ d5 _ _ _ _ _ _ _ | c _ _ _ _ _ _ _ b4 _ _ _ g _ _ _ | a _ _ _ _ _ _ _ c5 _ _ _ _ _ _ _ | a4 _ _ _ _ _ _ _ c5 _ _ _ e _ _ _ | d _ _ _ _ _ _ _ b4 _ _ _ g# _ _ _ | a _ _ _ _ _ _ _ c5 _ _ _ d _ _ _ | e _ _ _ _ _ _ _ g _ _ _ _ _ _ _
keys !x.....x...x..... | ..x...x...x.x...
bp !1..1..1.5..8..7. | 1..1..1.5..7..a.
k !x.....x...x..... | x.....x..x......
cl !....x.......x...
sh !x.xxx.xxx.xxx.xx
cg !..x..x....x..x.. | ......x.x.....xx
> I / A A:-cg B A:-lead B:-zh A

song easel 76 room=2.4 echo=.75 rest=14 times=3 loud=-18.5 gain=2.292
track harp harp v=.44 at=64 pan=-.2
track lead reed v=.57 pan=.1
track box celesta v=.51 pan=.25
track str strings v=.37 at=60 pan=-.1
track vib vibes v=.4 pan=.3
track bass upright v=.62
[I 4]
ch Dbmaj9 | Ebm9 | Gbmaj9 | Ab13
harp !1.2.3.4.5.4.3.2.
bass !1___5___
[A 8]
ch Dbmaj9 | Dbmaj9 | Gbmaj7#11 | Gbmaj7#11 | Bbm9 | Ebm9 | Ab9sus | Ab7b9
lead f5 _ _ eb f _ ab _ | c _ _ _ _ _ . . | . . bb4 c5 f _ _ eb | c _ _ bb4 _ _ . . | f5 _ _ eb f _ ab _ | bb _ _ gb f _ _ _ | eb _ _ db bb4 _ _ _ | c5 _ _ _ eb _ gb _
box . | . . . . . . [ab5 c6] eb | . | . . . . . . [c6 bb5] f | . | . | . . . . . . [bb5 ab] eb | .
harp !1.2.3.4.5.4.3.2.
bass !1___5___
[B 8]
ch Gbmaj9 | Ab/Gb | Fm7 | Bbm9 | Ebm9 | Ab13 | Dbmaj9 | Db9
box bb5 _ ab _ f _ _ db | eb _ _ _ c6 _ _ _ | ab5 _ g _ eb _ _ c | db _ _ _ f _ _ _ | gb _ f _ db _ _ bb4 | c5 _ _ _ f _ _ _ | eb _ f _ ab _ c6 _ | b5 _ _ _ _ _ _ _
str !x___
harp !1.2.3.4.5.4.3.2.
bass !1___5___
[C 4]
ch Gb7#11 | E7#11 | Dbmaj9/F | Ab9sus
vib [gb5 ab bb] [c6 d e] gb _ | [e b5 g#] [f# e d] b4 _ | c5 _ eb _ ab _ c6 _ | bb5 _ _ _ _ _ _ _
harp !1.2.3.4.5.4.3.2.
str !x___
bass !1_______
> I / A B A C B:-str A

song kitchen 116 swing=58 room=1.1 echo=.75 rest=-1 gain=1.186
track gtr uke v=.49 at=65 pan=-.25
track wh whistle v=.70 pan=.1
track mar marimba v=.60 pan=.25
track acc accordion v=.62 pan=-.1
track bass upright v=.65
track k kickm v=.78
track s brush v=.34
track w wood v=.16 pan=.35
track t trian v=.19 pan=.45
track tm trianm v=.28 pan=.45
[I 4]
ch F6 | D7b9 | Gm7 | C7
gtr !x.xxx.xx
bass !1.5.1.5.
w !..x..xx.
[A 8]
ch F6 | D7b9 | Gm7 | C7 | F6 | D7b9 | Gm7 C7 | F6
wh c6 _ a5 c6 _ a5 f _ | . a _ f# _ eb _ _ | d _ f a _ g bb _ | . a _ g _ e _ _ | c6 _ a5 c6 _ d _ c | . a5 _ f# _ eb _ c | d _ bb _ a g e _ | f _ _ _ _ _ . .
gtr !x.xxx.xx
bass !1.5.1.5. | 1.3.5.a.
k !x...x...
s !..x...x.
t !x....... | ........
tm !..xx.xx.
[B 8]
ch Bb6 | Bdim7 | F/C | D7b9 | G7 | C7 | F6 | C7sus C7
mar d5 f bb d6 _ bb5 f _ | d f ab b _ ab f _ | c f a c6 _ a5 f _ | f# a c6 eb _ c a5 _ | b d6 b5 g f d b4 _ | c5 e g bb _ g e _ | f a c6 a5 f c a4 _ | bb c5 f _ e _ g _
acc f5 _ _ _ | f _ _ _ | f _ _ _ | f# _ _ _ | f _ _ _ | e _ _ _ | f _ _ _ | f _ e _
gtr !x.xxx.xx
bass !1.5.1.5. | 1.3.5.a.
k !x...x...
s !..x...x.
w !..x..xx. | x..x..x.
> I / A A:-t B A:-tm B:-acc
`
