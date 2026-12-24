package snd

// Inside of houses.
const tunesRooms = `
song shop 96 swing=62 room=1.2 echo=.75 gain=2.606
track piz pizz v=.46 at=62 pan=-.2
track cl reed v=.57 pan=.12
track mar marimba v=.50 pan=.3
track bass upright v=.54
track s brush v=.21
track w wood v=.09 pan=.35
track wl woodl v=.12 pan=.35
track b2 bongo v=.11 pan=-.3
[A 8]
ch Bb6 | G7b9 | Cm7 | F7 | Bb6 | Bb7/D | Ebmaj7 Edim7 | Bb/F F7
cl . f5 d bb4 [d5 _ f] g f | . ab f d b4 _ _ _ | . g5 eb c [eb _ g] a g | . f d c a4 _ _ _ | . f5 d bb4 [d5 _ f] g bb | ab _ g f d _ _ _ | eb _ g bb a g e _ | f _ d _ c _ [c c# d]
piz !.x.x
bass !1.5.1.5. | 1.3.5.a. | 1.5.1.5. | 1.3.5.a. | 1.5.1.5. | 1.5.1.a. | 1.5.1.5. | 1.5.1.a.
s !.x.x.x.x
w !x..x..x. | ........
wl !........ | ..x..xx.
[B 8]
ch Eb6 | Ab7 | Bb6 | G7 | C9 | C9 | F7sus | F7
mar bb5 g eb bb4 eb5 g bb _ | c6 _ ab5 _ gb _ ab _ | bb f d bb4 d5 f bb _ | b _ g _ f _ d _ | e g bb d6 c bb5 g e | . bb5 . g . e . d | eb _ [eb f g] c _ _ _ | [a4 c5 eb] [f eb c] a4 _ . .
piz !.x.x
bass !1.5.1.5. | 1.5.1.a. | 1.5.1.5. | 1.3.5.a. | 1.5.1.5. | 1.3.5.a. | 1.5.1.5. | 1.3.5.a.
s !.x.x.x.x
b2 !..x..xx. | ..x.x.x.
> / A A B A:-w-wl

song tea 72 room=2.2 echo=.75 gain=5.942
track zh zheng v=.33 at=64 pan=-.2
track dz dizi v=.33 pan=.12
track er erhu v=.35 pan=-.05
track pp pipa v=.51 pan=.3
track pad warm v=.30 at=60
track bass upright v=.39
track w woodl v=.06 pan=.3
track sh shaker v=.05 pan=-.3
[I 4]
ch Fadd9 | Dm7 | Bb6 | C9sus
zh !1.2.3.4.5.4.3.2.
bass !1___
[A 8]
ch Fadd9 | Dm7 | Bb6 | C6 | Fadd9 | Am7 | Bb6 C9sus | Fadd9
er c5 _ _ d f _ _ g | a _ [g f] d _ _ . . | f _ _ g d _ c _ | g _ _ _ _ _ . . | a _ _ c6 g5 _ _ a | [g f] e _ g c _ _ _ | d _ f g [a g] f d _ | f _ _ _ _ _ . .
zh !1.2.3.4.5.4.3.2.
bass !1___5_1_ | 1___5_a_
w !x...... . | ......x.
sh !..x...x.
pp . | . . . . [a5 a a a] g _ | . | . . . . [g5 g g g] f d | . | . . . . [c6 c c c] a5 _ | . | . . c5 d f g a c6
[B 8]
ch Bb6 | C6 | Am7 | Dm7 | Gm7 | C9sus | Fadd9 | C9sus
dz d6 _ _ c a5 _ g _ | c6 _ _ a5 g _ _ _ | a _ _ g e _ g _ | f _ d _ _ _ . . | bb _ _ a g _ f _ | g _ [a g] f d _ c _ | f _ _ g a _ c6 _ | g5 _ _ _ _ _ . .
zh !1.2.3.4.5.4.3.2.
pad !x___
bass !1___5_1_ | 1___5_a_
w !x....... | ......x.
sh !..x...x.
> I / A B A:-er-pp B A

song books 80 beats=3 room=2.4/.45 echo=1 rest=30 times=2 loud=-18.5 gain=2.648
track pno felt v=.31 at=60 n=4 pan=-.1
track cel celesta v=.46 pan=.2
track str cello v=.49 pan=-.25
track bass upright v=.56
track tk wood v=.07 pan=.4
track tl woodl v=.09 pan=.4
[A 16]
ch Am9 | Am9 | Fmaj9 | Fmaj9 | Dm9 | G13 | Cmaj9 | E7b9 | Am9 | Am9/G | F#m7b5 | Fmaj9 | Dm9 | E7sus | Am9 | E7b9
cel e5 _ _ | b _ a | g _ _ | e _ c | f _ e | a _ e | g _ _ | f _ d | c _ _ | b4 _ d5 | c _ e | g _ a | f _ e | a4 _ d5 | c _ _ | b4 _ _
pno !.xo
bass !1__ | 5__
tk !x.. | ...
tl !... | x..
[B 16]
ch Fmaj9 | G6 | Em7 | Am9 | Dm9 | G13 | Cmaj9 | C9 | Fmaj9 | Fm6 | Em7 | A7b9 | Dm9 | G7sus | C69 | E7b9
str c4 _ _ | d _ _ | e _ d | c _ _ | f _ e | d _ b3 | g _ _ | bb _ _ | a _ _ | ab _ _ | b _ _ | c#4 _ _ | d _ _ | c _ _ | e _ _ | d _ g#3
cel . a5 c6 | . b5 d6 | . g5 b | . . e5 | . a5 c6 | . f5 e | . d5 g | . . . | . a5 g | . ab g | . f# d | . . bb4 | . f5 a | . g5 f | . e g | b _ _
pno !.xo
bass !1__
tk !x.. | ...
tl !... | x..
> A B A:-str B:-cel A

song workshop 104 swing16=56 room=1.1 echo=.75 gain=1.272
track bp pickbass v=.68
track plk pluck v=.65 pan=.2
track keys wurli v=.46 at=60 pan=-.2
track lead synth v=.73 pan=.05
track k kick v=.47
track s snare v=.51
track h hat v=.21 pan=-.3
track an anvil v=.06 pan=.4
track st steam_ v=.39 pan=-.45
track c clave v=.08 pan=.3
[I 4]
ch Gm7 | Gm7 | C9 | C9
bp !1..1..5.7..8.75.
an !....x.......x..x
h !x.xxx.x.x.xxx.x.
k !x..x..x.x..x....
[A 8]
ch Gm7 | Gm7 | C9 | C9 | Ebmaj7 | F6 | Gm7 | D7#9
bp !1..1..5.7..8.75. | 1..1..5.8..7.5a.
plk d5 . . g . . f . d . c . bb4 . d5 . | . . . . . . . . . . . . . . . . | e5 . . g . . bb . g . e . d . c . | . . . . . . . . . . . . . . . . | g5 . . bb . . a . g . f . eb . d . | f . . a . . g . f . e . c . d . | . . g4 . bb . c5 . d . f . g . . . | f# . . . f . . . . . . . . . . .
keys !..x...x....x..x. | ..x...x.....x...
k !x..x..x.x..x....
s !....x..-.-..x...
h !x.xxx.x.x.xxx.x.
an !................ | ....x.......x..x
st !..............x. | ................
[B 8]
ch Ebmaj9 | F13 | Dm7 | Gm9 | Cm9 | F13 | Bbmaj9 | D7sus D7
lead g5 _ _ _ f _ eb _ d _ _ _ bb4 _ _ _ | c5 _ _ _ d _ eb _ f _ _ _ a _ _ _ | a _ _ g _ _ f _ d _ _ _ _ _ _ _ | bb _ _ a _ _ f _ g _ _ _ d _ _ _ | eb _ _ _ f _ g _ bb _ _ _ g _ _ _ | a _ _ _ g _ f _ d _ _ _ c _ _ _ | d _ _ _ _ _ _ _ f _ _ _ a _ _ _ | g _ _ _ _ _ _ _ f# _ _ _ _ _ _ _
keys !x..x..x...x.x...
bp !1..1..5.8..8.5a.
k !x..x..x.x..x....
s !....x..-.-..x...
h !x.xxx.x.x.xxx.x.
c !x..x..x...x.x...
st !..............x. | ................
> I / A A:-keys B A:-an I

song cottage 88 beats=3 room=1.6 echo=1 gain=2.541
track gtr guitar v=.51 at=61 pan=-.2
track lead recorder v=.62 pan=.1
track uke uke v=.46 at=66 pan=.3
track mar kalimba v=.50 pan=.3
track bass upright v=.65
track s brush v=.23
track h shaker v=.15 pan=-.3
[I 4]
ch Cadd9 | Am7 | Fmaj7 | G7sus
gtr !1.2.3.4.3.2.
bass !1__...
[A 16]
ch Cadd9 | Cadd9 | Am7 | Am7 | Fmaj7 | Fmaj7 | G7sus | G7 | Cadd9 | E7 | Am7 | D7 | Fmaj7 | G7 | C6 | G7sus
lead g4 _ _ a c5 _ | e _ _ d c _ | d _ _ c a4 _ | c5 _ _ _ _ _ | a4 _ _ c5 f _ | e _ _ c a4 _ | c5 _ _ d _ _ | b4 _ _ _ _ _ | g _ _ a c5 _ | e _ _ g# b _ | a _ _ g e _ | f# _ _ e d _ | c _ _ d e _ | d _ _ b4 g _ | c5 _ _ _ _ _ | . . . . . .
gtr !1.2.3.4.3.2.
bass !1__... | 5__...
s !..x.x.
mar . | . . . . . . | . | . . e5 g a _ | . | . | . | . . d5 f g _ | . | . | . | . | . | . | . . e5 g c6 _ | c6 _ g5 _ d _
[B 16]
ch Fmaj7 | G6 | Em7 | Am7 | Dm7 | G7 | Cadd9 | C7 | Fmaj7 | F#m7b5 | C/G | A7 | Dm7 | G7 | Cadd9 | G7sus
mar a5 _ _ g f e | d _ _ _ g _ | g _ _ f# g b | a _ _ _ e _ | f _ _ e d c | b4 _ _ d5 f _ | e _ _ _ g _ | bb _ _ _ _ _ | a _ _ g f e | c6 _ _ b5 a _ | g _ _ e c _ | c# _ _ e g _ | f _ _ e d f | b4 _ _ c5 d _ | c _ _ _ _ _ | . . . . . .
uke !..x.x.
gtr v=.8 !1.2.3.4.3.2.
bass !1__...
s !..x.x.
h !x.o.o.
> I / A:-mar B A I:-uke

song lighthouse 96 beats=3 room=2.8 echo=1 rest=28 times=2 loud=-18.5 gain=3.657
track acc accordion v=.48 pan=.1
track gtr guitar v=.36 at=59 pan=-.2
track pad glass v=.34 at=62
track wh whistle v=0.32 pan=.15
track bass upright v=.48
track bl bell v=.41 pan=.4
[I 4]
ch Em9 | Em9 | Cmaj9 | Cmaj9
gtr !1.2.3.4.3.2.
pad !x_____
bl b5 _ _ _ _ _ | . | . | .
[A 16]
ch Em9 | Em9 | Cmaj9 | Cmaj9 | G | G | D/F# | D/F# | Em9 | Em9 | Cmaj9 | Am9 | Em/B | B7 | Em9 | Em9
acc b4 _ _ e5 _ f# | g _ _ f# e _ | b _ _ g _ e | d _ _ _ _ _ | d _ _ g _ a | b _ _ a g _ | f# _ _ e _ d | a _ _ _ _ _ | b _ _ g _ e | f# _ _ g f# e | g _ _ e _ c | b4 _ _ c5 e _ | g _ _ f# _ e | d# _ _ f# b4 _ | e5 _ _ _ _ _ | . . . . . .
gtr !1.2.3.4.3.2.
bass !1__... | 5__...
[B 16]
ch Cmaj9 | D6 | Bm7 | Em9 | Am9 | D9 | Gmaj9 | G7 | Cmaj9 | Cm6 | G/B | E7b9 | Am9 | B7sus | Em9 | B7
wh e6 _ _ _ d _ | b5 _ _ _ a _ | d6 _ _ _ b5 _ | g _ _ _ _ _ | c6 _ _ _ b5 _ | a _ _ _ f# _ | b _ _ _ _ _ | d6 _ _ _ f _ | e _ _ _ d _ | eb _ _ _ c _ | b5 _ _ _ d6 _ | f _ _ _ d _ | c _ _ _ a5 _ | b _ _ _ e _ | g _ _ _ _ _ | f# _ _ _ d# _
pad !x_____
gtr !1.2.3.4.3.2.
bass !1__...
> I / A B:-wh A B I
`
