package snd

// Feasts and the story.
const tunesFeasts = `
song feast 116 room=1.6 echo=.75 rest=6 times=4 loud=-16 gain=2.356
track lead brass v=.57 pan=.1
track gl glock v=.28 pan=.3
track acc accordion v=.42 at=64 pan=-.2
track gtr uke v=.36 at=66 pan=-.3
track str strings v=.32 at=62
track bass pickbass v=.56
track k kick v=.41
track s snare v=.25
track cl clap v=.17 pan=.1
track t tamb v=.12 pan=.35
track cr splash_ v=.21 pan=.25
[I 4]
ch G | C/G | G | D7
gtr !x.xxx.xx
k !x.x.
cl !..x...x. | ..x...x. | ..x...x. | ..x..xxx
bass !1.5.1.5.
[A 8]
ch G | D/F# | Em7 | C6 | G/B | Am7 | D7 | G6
lead d5 _ g a b _ a g | f# _ a _ d6 _ _ _ | . g5 a b e6 _ d _ | c _ b5 a g _ _ _ | d _ g a b _ d6 _ | c _ b5 a e _ _ _ | f# _ a c6 b5 _ a _ | g _ _ _ . . . .
gtr !x.xxx.xx
bass !1.5.1.5. | 1.5.1.a.
k !x...x...
s !..x...x. | ..x..xx.
t !x.x.x.x.
cr !x....... | ........ | ........ | ........
gl . | . . . . . . [d6 e] f# | . | . . . . . . [g5 a] b | . | . . . . . . [e6 d] c | . | . . [g5 b] d6 g _ . .
[B 8]
ch C6 | Bm7 | Am7 | G6 | C6 | C#dim7 | G/D E7 | A7 D7
acc e5 _ _ g _ _ c6 _ | b5 _ _ _ f# _ d _ | c _ _ e _ _ a _ | g _ _ _ d _ b4 _ | e5 _ _ g _ _ c6 _ | bb5 _ _ _ g _ e _ | d _ g _ g# _ b _ | c#6 _ a5 _ f# _ a _
str !x_______
gtr !x.xxx.xx
bass !1.5.1.5. | 1.5.1.a.
k !x...x...
s !..x...x.
cl !.x.x
> I / A A B A:-gl A

song birthday 104 swing=57 room=1.7 echo=.75 rest=8 times=3 gain=1.540
track box box v=.50 pan=-.1
track lead recorder v=.63 pan=.1
track br brass v=.68 pan=.2
track gl glock v=.36 pan=.35
track gtr uke v=.46 at=65 pan=-.25
track str strings v=.48 at=61 pan=-.1
track bass upright v=.61
track k kickm v=.72
track s brush v=.28
track cl clap v=.29
track t tamb v=.20 pan=.35
track ch1 chime v=.6 pan=.3
[I 8]
ch F6 | C/E | Dm7 | Bb6 | F/A | Bb6 | Gm7 | C7sus C7
box c5 _ f _ a _ [g f] g | _ _ e _ c _ . . | d _ f _ a _ [g f] a | bb _ _ _ _ _ . . | c6 _ a5 _ f _ a _ | g _ f _ d _ f _ | bb _ a _ g _ f _ | g _ _ _ e _ _ _
str v=.7 !x___
ch1 !.... | .... | .... | .... | .... | .... | .... | ..x.
[A 8]
ch F6 | C/E | Dm7 | Bb6 | F/C | Dm7 | Gm7 C7 | F6
lead c5 _ f _ a _ [g f] g | _ _ e _ c _ . . | d _ f _ a _ [g f] a | bb _ _ _ _ _ . . | c6 _ a5 _ f _ a _ | g _ f _ d _ f _ | g _ a bb a _ g _ | f _ _ _ _ _ . .
gl . | . . . . . . [c6 d] e | . | . . . . [d6 c] [bb5 a] f _ | . | . | . | . . [f5 a] c6 f _ . .
gtr !x.xxx.xx
bass !1.5.1.5. | 1.5.1.a.
k !x...x...
s !..x...x.
cl !........ | ........ | ........ | ....x.xx | ........ | ........ | ........ | ..x.x...
[B 8]
ch Bb6 | C/Bb | Am7 | Dm7 | Gm7 | C7 | F6 | F7
br d5 _ f _ bb _ a _ | g _ _ _ e _ _ _ | c _ e _ g _ a _ | f _ _ _ _ _ . . | bb _ a g f _ d _ | e _ g _ bb _ d6 _ | c _ _ _ a5 _ _ _ | a _ _ _ _ _ . .
gl . . . . . . . . | . . [g5 c6] e g _ . . | . . . . . . . . | . . [a5 d6] f a _ . . | . | . | . . . . [c6 d] [f a] c7 _ | .
str !x_______
gtr !x.xxx.xx
bass !1.5.1.5. | 1.5.1.a.
k !x...x...
s !..x...x.
t !x.x.x.x.
> I / A A B A I:-ch1

song carol 88 room=3/.35 echo=.75 rest=10 times=3 loud=-17.5 gain=1.533
track box celesta v=.53 pan=.15
track hum hum v=.21 at=60 n=4
track str strings v=.41 at=62 pan=-.15
track bell bell v=.54 pan=.3
track gl glock v=.36 pan=.35
track lead recorder v=.62 pan=.05
track gtr harp v=.47 at=62 pan=-.25
track bass upright v=.67
track sl sleigh v=.20 pan=-.3
track k kickm v=.90
[I 4]
ch G | Em7 | C | D7sus
sl !x.x.x.x.
bell g5 _ _ _ | d _ _ _ | e _ _ _ | d _ _ _
gtr !1.2.3.4.5.4.3.2.
[A 8]
ch G | D/F# | Em7 | C G/B | Am7 | G/B C | A7 | D7sus D7
box b4 _ _ c5 d _ g _ | f# _ e _ d _ _ _ | e _ _ f# g _ b _ | a _ g _ d _ _ _ | c _ e _ a _ _ g | b _ _ a g _ e _ | c# _ e _ a _ g _ | f# _ _ _ . . . .
gtr !1.2.3.4.5.4.3.2.
bass !1___5___
sl !x.x.x.x.
k !x.......
[B 8]
ch Em7 | Bm7 | C | G | Am7 | G/B | C D7 | G
lead g5 _ _ f# e _ b4 _ | d5 _ _ _ f# _ _ _ | e _ _ d c _ g _ | d _ _ _ b4 _ _ _ | c5 _ e _ g _ a _ | b _ _ a g _ d _ | e _ g _ f# _ a _ | g _ _ _ _ _ . .
hum !x_______
gtr !1.2.3.4.5.4.3.2.
bass !1___5___
sl !x.x.x.x.
k !x.......
gl . | . . . . . . b5 d6 | . | . . . . . . d6 g | . | . | . | . . [g5 b] d6 g _ . .
[C 8]
ch G | D/F# | Em7 | C G/B | Am7 | G/B C | Am7 D7 | G
box b5+g _ _ c6 d _ g _ | f# _ e _ d _ _ _ | e _ _ f# g _ b _ | a _ g _ d _ _ _ | c _ e _ a _ _ g | b _ _ a g _ e _ | c _ e _ d _ f# _ | g _ _ _ _ _ _ _
hum !x_______
str !x_______
bell g5 _ _ _ | a _ _ _ | b _ _ _ | g _ _ _ | e _ _ _ | d _ _ _ | c _ d _ | g _ _ _
gtr !1.2.3.4.5.4.3.2.
bass !1___5___
sl !x.x.x.x.
k !x...x...
> I / A B C A:-k B I

song lion 126 room=1.2 echo=.5 rest=-1 loud=-15.5 gain=1.334
track su suona v=.52 pan=.1
track dz dizi v=.41 pan=-.15
track pp pipa v=.65 pan=.25
track zh zheng v=.37 at=66 pan=-.3
track bass pickbass v=.60
track tk taiko v=.50
track tr taikor v=.11 pan=.2
track gs gongs v=.10 pan=.3
track gg gong v=.17 pan=-.2
track cy cymc v=.08 pan=-.35
[I 4]
ch D5 | D5 | D5 | D5
tk !x...x...x.x.xxxx | x...x...x.x.xxxx | x.xxx.xxx.xxx.xx | xxxxxxxxx...x...
gs !x...x...x...x... 
cy !..x...x...x...x. | ..x...x...x...x. | x.x.x.x.x.x.x.x. | x.x.x.x.x...x...
gg !x............... | ................ | x............... | ............x...
[A 8]
ch D5 | D5 | G | A7sus | D5 | Bm7 | G A7sus | D5
su d5 _ _ e f# _ a _ b _ a _ f# _ e _ | f# _ _ _ a _ _ _ _ _ _ _ . . . . | b _ _ a b _ d6 _ e _ d _ b5 _ a _ | b _ a _ e _ _ _ _ _ _ _ . . . . | d6 _ _ b5 a _ f# _ a _ b _ a _ f# _ | e _ f# _ d _ _ _ b4 _ d5 _ e _ f# _ | g _ _ a b _ d6 _ a5 _ _ b a _ e _ | d _ _ _ _ _ _ _ . . . .
pp . | . . . . . . . . [a5 a] [a a] f# . a . b . | . | . . . . . . . . [e5 e] [e e] a . b . d6 . | . | . | . | . . . . . . . . d5 . a . d6 . . .
bass !1.....1.5...1... 
tk !x..xx.x.x.x.x.xx | x..xx.x.xxxxx...
tr !..x..x..x..x..x.
gs !x...x...x...x...
cy !..x...x...x...x.
gg !x............... | ................
[B 8]
ch Bm7 | Bm7 | G6 | G6 | Em7 | Em7 | A7sus | A7sus
dz b5 _ _ _ a _ f# _ e _ f# _ a _ _ _ | b _ _ _ _ _ _ _ d6 _ b5 _ a _ f# _ | e _ _ _ g _ a _ b _ _ a g _ e _ | d _ _ _ _ _ _ _ . . . . . . . . | e _ _ _ g _ a _ b _ d6 _ e _ _ _ | d _ b5 _ a _ g _ e _ _ _ _ _ _ _ | a _ _ _ b _ d6 _ e _ _ d b5 _ d6 _ | a5 _ _ _ _ _ _ _ . . . . . . . .
zh !1234543212345432
bass !1.......5...1...
tk !x.....x.x....... | x.....x.x...x.xx
gs !x.......x.......
cy !....x.......x...
> I / A A:-pp B A I

song matsuri 104 room=1.5 echo=.75 rest=8 times=4 gain=0.951
track dz dizi v=.49 pan=.1
track zh zheng v=.83 at=64 pan=-.25
track gtr pipa v=.84 pan=.3
track hum hum v=.23 at=57 n=3
track bass upright v=.57
track tk taiko v=.81
track tr taikor v=.14 pan=.2
track kn anvil v=.04 pan=.35
track w wood v=.11 pan=-.35
track cl clap v=.25
[I 4]
ch Em7 | Em7 | A7sus | Em7
tk !x...x.x.x...x... | x...x.x.x.x.x.xx
tr !..x...x...x...x.
kn !x.xxx.xxx.xxx.xx
[A 8]
ch Em7 | Em7 | Gadd9 | A6 | Em7 | Bm7 | A7sus | Em7
dz e5 _ _ _ g _ a _ b _ _ _ a _ b _ | d6 _ _ b5 a _ g _ a _ _ _ _ _ _ _ | b _ _ _ d6 _ b5 _ a _ g _ e _ g _ | a _ _ _ _ _ _ _ . . . . . . . . | e6 _ _ _ d _ b5 _ a _ _ _ b _ d6 _ | b5 _ _ a g _ e _ d _ _ _ e _ g _ | a _ _ _ b _ a _ g _ e _ d _ _ _ | e _ _ _ _ _ _ _ . . . . . . . .
gtr . | . . . . . . . . . . . . [e5 e] [g a] | . | . . . . . . . . e6 . d . b5 . a . | . | . | . | . . . . . . . . [e5 e] g a . b .
bass !1.....1.5....... 
tk !x...x.x.x...x... | x...x.x.x.x.x.xx
tr !..x...x...x...x.
kn !x.xxx.xxx.xxx.xx
w !................ | ............x.x.
[B 8]
ch Cmaj7 | D6 | Em7 | Em7 | Cmaj7 | D6 | Bm7 | Em7
zh g5 _ _ e _ _ g _ b _ _ _ _ _ _ _ | a _ _ f# _ _ d _ e _ _ _ _ _ _ _ | b5 _ _ g _ _ e _ d _ _ e _ _ g _ | e _ _ _ _ _ _ _ . . . . . . . . | e6 _ _ b5 _ _ g _ e _ _ g _ _ b _ | a _ _ _ d6 _ _ _ a5 _ _ f# _ _ d _ | f# _ _ a _ _ b _ d6 _ _ b5 _ _ a _ | b _ _ _ _ _ _ _ . . . . . . . .
hum !x_______________
bass !1.......5...1...
tk !x.......x.......
kn !x...x...x...x...
cl !....x.......x... 
> I / A B A:-gtr I

song spooky 132 beats=3 room=2.8/.5 echo=1 rest=12 times=3 gain=3.647
track org organ v=.35 at=60 pan=-.15
track piz pizz v=.66 pan=.2
track th whistle v=.43 pan=.1
track mar marimba v=.38 pan=.3
track cel celesta v=.38 pan=-.3
track bass upright v=.49
track w woodl v=.09 pan=.35
track h brush v=.20
track b2 bell v=.72 pan=-.1
[A 16]
ch Cm | Cm | Ab7 | G7 | Cm | Cm | Fm6 | G7 | Cm | C7 | Fm | Dm7b5 | Cm/G | Ab7 G7 | Cm | G7b9
piz c5 _ eb _ g _ | f# _ g _ eb _ | gb _ f _ eb _ | d _ _ _ b4 _ | c5 _ eb _ g _ | f# _ g _ c6 _ | b5 _ c6 _ ab5 _ | g _ _ _ . . | c _ eb _ g _ | bb _ _ g e _ | f _ ab _ c6 _ | ab5 _ f _ d _ | eb _ d _ c _ | gb _ eb _ f d | c _ _ _ _ _ | . . . . . .
org !..x.x.
bass !1..... | 5.....
w !x..... | ....x.
b2 c4 _ _ _ _ _ | . | . | . | . | . | . | .
cel . | . | . | . . . g5 f d | . | . | . | . . . d6 b5 g | . | . | . | . . . ab5 f d | . | . | . | g5 ab b d6 f _
[B 16]
ch Fm6 | Fm6 | Cm | Cm | G7b9 | G7b9 | Cm | C7b9 | Fm6 | Fm6 | Cm | Am7b5 | Ab7 | G7 | Cm | Cm
th c5 _ _ _ ~d _ | ~f _ _ _ ~ab _ | ~g _ _ _ _ _ | . . . . . . | ab5 _ _ _ ~g _ | ~f _ _ _ ~d _ | ~eb _ _ _ _ _ | . . . . . . | c6 _ _ _ ~b5 _ | ~c6 _ _ _ ~d _ | ~eb _ _ _ ~c _ | ~g5 _ _ _ _ _ | gb _ _ _ ~eb _ | ~d _ _ _ ~b4 _ | ~c5 _ _ _ _ _ | . . . . . .
mar . | . | . . g5 eb c eb | g f# g eb c g4 | . | . | . . c6 g5 eb c | bb4 c5 e g bb _ | . | . | . . g5 eb c eb | c6 _ a5 _ eb _ | . | . | . . c5 eb g c6 | eb _ c _ g5 _
org !..x.x.
bass !1..... | 5.....
h !..o.o.
> A:-cel B A:-w B:-mar

song lantern 68 room=2.8 echo=.75 rest=14 times=3 loud=-18 gain=3.623
track dz dizi v=.40 pan=.1
track zh zheng v=.42 at=64 pan=-.2
track er erhu v=.38 pan=-.05
track str strings v=.28 at=60 pan=.1
track pp pipa v=.7 pan=.3
track bass upright v=.54
track b2 bell v=.43 pan=.35
track w woodl v=.09 pan=-.3
[I 4]
ch Gadd9 | Em7 | Cmaj9 | D9sus
zh !1.2.3.4.5.4.3.2.
b2 d5 _ _ _ | . | g _ _ _ | .
[A 8]
ch Gadd9 | Em7 | Cmaj9 | D6 | Gadd9 | Bm7 | Cmaj9 D9sus | Gadd9
dz d5 _ _ e g _ a _ | b _ _ a g _ _ _ | e _ g _ a _ [b a] g | a _ _ _ _ _ . . | b _ _ d6 b5 _ a _ | f# _ _ a d _ _ _ | e _ g _ a _ [g e] d | g _ _ _ _ _ . .
zh !1.2.3.4.5.4.3.2.
bass !1___5___
w !x....... | ........
[B 8]
ch Cmaj9 | D/C | Bm7 | Em7 | Am9 | D9sus | Gadd9 | D9sus
er e5 _ _ g b _ _ a | f# _ _ e d _ _ _ | d _ _ e f# _ a _ | g _ _ _ e _ _ _ | c _ e _ g _ _ e | a _ _ g e _ d _ | d _ _ _ b4 _ d5 _ | e _ _ _ _ _ . .
str !x___
zh !1.2.3.4.5.4.3.2.
bass !1___5___
pp . | . . . . . . [d6 d] b5 | . | . . . . . . [b5 b] g | . | . . . . . . . . | . . . . [b5 b] a g d | . . . . . . . .
> I / A A:-w B A B:-pp I

song newyear 122 room=1.8 echo=.75 rest=6 times=4 loud=-16 gain=2.288
track lead synth v=.42 pan=.05
track gl glock v=.21 pan=.3
track arp thin v=.47 at=74 pan=-.3
track str strings v=.25 at=62
track b1 sbass v=.99
track k kick v=.20
track s clap v=.10
track h hato v=.07 pan=.2
track t tamb v=.06 pan=-.3
track cr crash v=.07 pan=.25
track tm tom v=.23
[I 4]
ch A | E/G# | F#m7 | Dmaj9
arp !1234123412341234
k !x...x...x...x...
cr !x............... | ................ | ................ | ................
tm !................ | ................ | ................ | ........x.x.xxxx
[A 8]
ch A | E/G# | F#m7 | Dmaj9 | A/C# | Dmaj9 | Bm7 | E7sus E7
lead e5 _ a _ _ _ b _ c#6 _ _ b5 _ _ a _ | g# _ _ _ _ _ _ _ e _ _ _ . . . . | . . a _ _ _ b _ c#6 _ _ e _ _ c# _ | a5 _ _ _ _ _ _ _ f# _ _ _ . . . . | e _ a _ _ _ b _ c#6 _ _ b5 _ _ a _ | f# _ _ _ a _ _ _ d6 _ _ c# _ _ b5 _ | d6 _ _ b5 _ _ f# _ a _ _ _ _ _ _ _ | a _ _ _ b _ _ _ g# _ _ _ _ _ _ _
arp v=.7 !1234123412341234
b1 !1.1.1.1.1.1.1.5.
k !x...x...x...x...
s !....x.......x...
h !..x...x...x...x.
t !x.xxx.xxx.xxx.xx
cr !x............... | ................ | ................ | ................
[B 8]
ch Dmaj9 | E6 | C#m7 | F#m9 | Bm9 | E9sus | Aadd9 | E9sus
str !x_______________
gl f#5 _ _ _ a _ _ _ c#6 _ _ _ e _ _ _ | b5 _ _ _ g# _ _ _ e _ _ _ _ _ _ _ | e _ _ _ g# _ _ _ b _ _ _ e6 _ _ _ | c# _ _ _ a5 _ _ _ f# _ _ _ _ _ _ _ | d _ _ _ f# _ _ _ a _ _ _ c#6 _ _ _ | b5 _ _ _ a _ _ _ f# _ _ _ e _ _ _ | c# _ e _ a _ c#6 _ e _ _ _ _ _ _ _ | . . . . . . . . . . . . . . . .
b1 !1.......1.......
k !x.......x.......
t !x.xxx.xxx.xxx.xx
tm !................ | ................ | ................ | ................ | ................ | ................ | ................ | x...x...x.x.xxxx
> I / A A B A I

song reveal 60 room=3/.4 echo=1 rest=20 times=1 loud=-19 gain=2.213
track pno felt v=.40 at=60 n=4 pan=-.08
track box box v=.43 pan=.15
track str strings v=.32 at=60
track cel cello v=.46 pan=-.2
track bass upright v=.61
track pad glass v=.38 at=64
[A 8]
ch Cmaj9 | Am9 | Fmaj9 | G9sus | Cmaj9 | E7sus | Am9 | Fmaj9
pno !1.2.3.4.3.2.4.3.
box . | . . . . . . . . | . . . . . . . . | . . . . d5 _ _ _ | e _ _ g d _ _ _ | . . . . . . b4 _ | c5 _ _ e b4 _ _ _ | . . . . . . . .
bass !1_______
pad !x___
[B 8]
ch Dm9 | G13 | Em7 | Am9 | Fmaj9 | Fm6 | C/G | G7sus
cel a3 _ _ c4 f _ _ _ | e _ _ d b3 _ _ _ | g _ _ b d4 _ _ _ | c _ _ _ _ _ . . | a3 _ _ c4 f _ a _ | ab _ _ f d _ _ _ | e _ _ g c _ e _ | d _ _ _ _ _ . .
pno v=.8 !1.2.3.4.3.2.4.3.
str !x___
bass !1_______
box . | . . . . . . . . | . | . . . . e6 _ c _ | . | . | . | . . . . g5 _ a b
[C 8]
ch Cmaj9 | Am9 | Fmaj9 | G9sus | Cmaj9 | E7#9 Am9 | Dm9 G13 | Cadd9
box e5 _ _ g d _ _ _ | c5 _ _ e b4 _ _ _ | a4 _ _ c5 g4 _ a _ | d5 _ _ _ _ _ g a | b _ _ a g _ e _ | g _ _ g# a _ _ g | f _ _ a e _ d _ | c _ _ _ _ _ _ _
str !x___
cel e4 _ _ _ | c _ _ _ | f _ _ _ | d _ _ _ | g _ _ _ | d _ c _ | f _ d _ | e _ _ _
pno v=.8 !1.2.3.4.3.2.4.3.
bass !1_______
> A B C /  A:-box

song credits 84 swing=54 room=2.2 echo=.75 rest=30 times=1 gain=1.209
track box box v=.55 pan=-.12
track lead flute v=.60 pan=.1
track alt accordion v=.56 pan=.2
track br brass v=.34 pan=.15
track str strings v=.43 at=61 pan=-.1
track keys rhodes v=.50 at=61 pan=-.15
track gtr guitar v=.56 at=61 pan=-.3
track gl glock v=.42 pan=.35
track bass upright v=.67
track k kick v=.89
track s snare v=.4
track br2 brush v=.31
track h shaker v=.18 pan=-.35
track cr crash v=.3 pan=.25
track ch1 chime v=.6 pan=.3
[I 8]
ch Fadd9 | Dm9 | Bbmaj9 | C9sus | Fadd9 | A7sus | Bbmaj9 | C9sus
box a5 _ _ c6 g5 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ _ _ . . | a _ _ c6 g5 _ _ _ | g _ _ a d _ e _ | f _ _ _ d _ _ _ | c _ _ _ _ _ . .
gtr !1.2.3.4.3.2.4.3.
ch1 !.... | .... | .... | .... | .... | .... | .... | ..x.
[A 8]
ch Fmaj9 | Dm9 | Bbmaj9 | C9sus | Fmaj9 | A7#9 Dm9 | Gm9 C13 | F69
lead a5 _ _ c6 g5 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ _ _ c d | e _ _ d c _ a _ | c _ _ c# d _ _ c | bb4 _ _ d5 a4 _ g _ | f _ _ _ _ _ . .
gtr !1.2.3.4.3.2.4.3.
keys !x..o..x.
bass !1..5..8. | 1..5..3.
k !x...x...
br2 !..x...x.
h !oxoxoxox
[B 8]
ch Bbmaj9 | Am7 D7b9 | Gm9 | C13 | Am7 | D7b9 | Gm9 | C13sus C13
alt d6 _ _ _ c _ bb5 c6 | a5 _ _ _ _ _ f# g | bb _ _ _ a _ g a | e _ _ _ . . c d | e _ _ g c6 _ _ b5 | a _ f# _ eb _ _ _ | d _ _ f bb _ a g | f _ g _ a _ g _
str !x_______
gtr !1.2.3.4.3.2.4.3.
keys !x..o..x.
bass !1..5..8. | 1.5.1.a. | 1..5..8. | 1..5..a.
k !x...x...
br2 !..x...x.
h !oxoxoxox
[C 8]
ch Fmaj9 | Dm9 | Bbmaj9 | C9sus | Fmaj9 | A7#9 Dm9 | Bbmaj9 C13 | F69
br a4 _ _ c5 g4 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ _ _ c5 d | e _ _ d c _ a4 _ | c5 _ _ c# d _ _ f | d _ _ c a4 _ g _ | f _ _ _ _ _ _ _
gl a5 _ _ c6 g5 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ . . . . | . . c6 e g _ _ _ | . . . . a5 _ f _ | . . . . . . . . | . . a5 c6 f g c7 _
str !x_______
gtr !1.2.3.4.3.2.4.3.
keys !x..o..x.
bass !1..5..8. | 1..5..3.
k !x..xx...
s !..x...x. | ..x...x. | ..x...x. | ..x..xxx
h !oxoxoxox
cr !x....... | ........ | ........ | ........
[D 8]
ch Dbmaj9 | Eb/Db | Cm7 | Fm9 | Bbm9 | Eb13 | Abmaj9 | C9sus
lead f5 _ _ ab c6 _ _ bb5 | g _ _ f eb _ _ _ | eb _ _ g bb _ _ ab | g _ _ _ c _ _ _ | db _ _ f ab _ c6 _ | bb5 _ g _ f _ eb _ | c _ _ eb g _ _ _ | f _ _ _ g _ bb _
str !x_______
box . | . . . . . . g6 eb | . | . . . . ab6 _ g _ | . | . | . . eb6 g bb _ _ _ | .
gtr !1.2.3.4.3.2.4.3.
bass !1..5..8. | 1..5..8.
k !x.......
h !oxoxoxox
[Z 8]
ch Fadd9 | Dm9 | Bbmaj9 | Bbm6 | Fadd9 | Fadd9 | Fadd9 | Fadd9
box a5 _ _ c6 g5 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | db _ _ _ g _ _ _ | a _ _ _ _ _ _ _ | . . c6 _ g _ _ _ | a _ _ _ _ _ _ _ | f _ _ _ _ _ _ _
gtr v=.8 !1.2.3.4.3.2.4.3. | 1.2.3.4.3.2.4.3. | 1.2.3.4.3.2.4.3. | 1.2.3.4.3.2.4.3. | 1.2.3.4.3.2.4.3. | 1...2...3...4... | x............... | x...............
str !x_______
bass !1_______
ch1 !.... | .... | .... | .... | .... | .... | x... | ....
> I A B C D B:-keys C Z

song voyage 63 room=3.4/.3 echo=1 rest=20 times=1 loud=-19 gain=2.639
track box box v=.52 pan=.1
track pad air v=.45 at=63
track harp harp v=.50 at=62 pan=-.25
track lead whistle v=.55 pan=-.05
track bass sub v=.44
track ch1 chime v=.6 pan=.3
[A 8]
ch Cmaj9 | Cmaj9 | Am9 | Am9 | Fmaj9 | Fmaj9 | G9sus | G9sus
pad !x_______
bass !1_______
harp !1...2...3...4... | ....3...2...4...
box . | . . . . e5 _ _ g | d _ _ _ _ _ . . | . . . . c5 _ _ e | b4 _ _ _ _ _ . . | . . . . a4 _ _ c5 | g4 _ _ _ a _ _ _ | d5 _ _ _ _ _ _ _
[B 8]
ch Fmaj9 | G/F | Em7 | Am9 | Dm9 | G13 | Cadd9 | Cadd9
pad !x_______
bass !1_______
harp !1.2.3.4.3.2.4.3.
lead c6 _ _ _ a5 _ g _ | b _ _ _ _ _ g _ | d6 _ _ _ b5 _ g _ | c6 _ _ _ _ _ . . | a5 _ _ _ f _ a _ | b _ _ _ a _ b _ | c6 _ _ _ _ _ _ _ | . . . . . . . .
ch1 !.... | .... | .... | .... | .... | .... | .... | x...
> A B / A:-box B:-lead
`
