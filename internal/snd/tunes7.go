package snd

// Records that are only heard from the player at home, and the train.
const tunesRecords = `
song train 92 room=1.8 echo=.75 gain=2.591
track gtr steelg v=.50 at=60 pan=-.25
track lead reed v=.55 pan=.12
track vib vibes v=.50 pan=.3
track pad warm v=.46 at=59
track bass upright v=.56
track s brush v=.17
track h shaker v=.11 pan=-.3
track w woodl v=.12 pan=.35
[I 4]
ch Amaj9 | F#m9 | Dmaj9 | E9sus
gtr !1.2.3.4.3.2.4.2.
s !x.xxx.xxx.xxx.xx
w !x.x.....x.x.....
[A 8]
ch Amaj9 | F#m9 | Dmaj9 | E9sus | C#m7 | F#m9 | Bm9 | E13sus E13
lead . . e5 _ g# _ b _ | a _ _ g# e _ _ _ | . . f# _ a _ c#6 _ | b5 _ _ a f# _ _ _ | g# _ _ e _ _ b4 _ | c#5 _ _ _ _ _ . . | d _ f# _ a _ _ g# | f# _ _ _ e _ _ _
gtr !1.2.3.4.3.2.4.2.
bass !1__.5_1_ | 1__.5_a_
s !x.xxx.xxx.xxx.xx
w !x.x.....x.x.....
[B 8]
ch Dmaj9 | C#m7 | Bm9 | Amaj9 | Dmaj9 | D#m7b5 G#7b9 | C#m7 F#7 | Bm9 E13
vib f#5 _ _ a _ _ c#6 _ | b5 _ _ g# _ _ e _ | d _ _ f# _ _ a _ | g# _ _ _ e _ _ _ | f# _ _ a _ _ e6 _ | c# _ _ _ c _ _ _ | b5 _ _ g# a# _ _ _ | a _ _ f# g# _ c#6 _
pad !x_______________
gtr !1.2.3.4.3.2.4.2.
bass !1__.5_1_ | 1__.5_a_ | 1__.5_1_ | 1__.5_a_ | 1__.5_1_ | 1_5_1_a_ | 1_5_1_a_ | 1_5_1_a_
s !x.xxx.xxx.xxx.xx
h !..x...x.
> I / A B A:-w B A:-lead I

song sideways 102 swing16=56 room=1 echo=.75 gain=0.938
track bp pickbass v=.82
track keys wurli v=.56 at=61 pan=-.2
track lead brass v=.94 pan=.1
track plk pluck v=.74 pan=.25
track gtr steelg v=.56 at=64 pan=.3
track k kick v=.69
track s snare v=.78
track h hat v=.29 pan=-.3
track cg conga v=.24 pan=.35
track cb cowbell v=.11 pan=-.4
track cl clap v=.38
[I 4]
ch Em7 | Em7 | A9 | A9
bp !1..8..7.1.5.7.8. | 1..8..7.1...a.b.
k !x.....x..x....x.
s !....x..-.-..x..-
h !xxxxxxxxxxxxxxxx
cb !x...x...x...x...
[A 8]
ch Em7 | Em7 | A9 | A9 | Em7 | Em7 | Cmaj7 | B7#9
lead e5 _ . g . d _ . b4 . . . . . . . | . . . . . . . . [e5 g] b . a . g . | e _ . g . c# _ . a4 . . . . . . . | . . . . . . . . b . c#5 . e . g . | e _ . g . d _ . b4 . . . . . . . | . . . . b5 . . a . g . . e . d . | e _ _ _ . g . b _ _ a _ g _ e _ | d# _ _ _ _ _ _ _ d _ _ _ . . . .
keys !..x...x....x..x. | ..x...x.x....x..
bp !1..8..7.1.5.7.8. | 1..8..7.1...a.b.
k !x.....x..x....x.
s !....x..-.-..x..-
h !x.xxx.xxx.xxx.xx
cg !......x...x.x... | ......x...x..xxx
[B 8]
ch Am9 | D13 | Gmaj9 | Cmaj9 | F#m7b5 | B7b9 | Em9 | E7#9
plk c6 _ . b5 . a . . g . . e . g . . | a _ . f# . e . . d . . . . . . . | b _ . a . g . . f# . . d . f# . . | g _ . e . d . . b4 . . . . . . . | a5 _ . g . e . . c . . e . a . . | b _ . a . f# . . d# . . . . . . . | e _ _ g _ _ b _ _ d6 _ _ _ _ _ _ | e _ _ _ _ _ d _ _ _ b5 _ g _ e _
gtr !..x..x....x..x.. 
bp !1..1..5.1.8.7.5. | 1..1..5.1.5.a.b.
k !x.....x..x....x.
s !....x..-.-..x..-
h !x.xxx.xxx.xxx.xx
cl !....x.......x...
cb !x...x...x...x...
> I / A A:-keys B A B:-cl I

song lobsters 74 swing16=60 room=1.3 echo=.75 wow=.12 gain=1.107
track keys rhodes v=.60 at=59 n=4
track vib vibes v=.63 pan=.25
track lead felt v=.53 pan=.1
track bass upright v=.72
track k kickm v=.86
track s snare v=.59
track r rim v=.28
track h hat v=.31 pan=-.25
track c crackle v=.44
[I 4]
ch Ebmaj9 | D7#9 | Gm9 | Cm9 F13
keys !x.........x..... | x.....o...x.....
c !x.....x...x..... | ..x....x....x...
[A 8]
ch Ebmaj9 | D7#9 | Gm9 | Cm9 F13 | Ebmaj9 | D7#9 | Gm9 | Dbmaj9 C7b9
lead . . . . g5 _ f _ d _ _ bb4 _ _ c5 _ | f _ _ _ _ _ eb _ c _ _ _ . . . . | . . . . d5 _ f _ a _ _ g _ _ f _ | eb _ _ d _ _ c _ a4 _ _ _ . . . . | . . . . g5 _ f _ d _ _ g _ _ bb _ | a _ _ _ _ _ f# _ d _ _ _ . . . . | f _ d _ _ _ bb4 _ d5 _ _ a4 _ _ bb _ | c5 _ _ _ f _ _ _ e _ _ _ db _ _ _
keys !x.........x..... | x.....o...x.....
bass !1.....1...5..... | 1.....1...5...a.
k !x......x..x..... | x..x...x..x.....
s !....x.......x...
r !..............x. | ................
h !x.x.x.x.x.x.x.x. | x.x.x.xxx.x.x.x.
c !x.....x...x..... | ..x....x....x...
[B 8]
ch Cm9 | F13 | Bbmaj9 | Ebmaj9 | Am7b5 | D7b9 | Gm9 | G7#9
vib eb5 _ _ g _ _ bb _ d6 _ _ _ _ _ c _ | a5 _ _ _ _ _ g _ d _ _ _ _ _ _ _ | c _ _ d _ _ f _ a _ _ _ _ _ g _ | f _ _ _ _ _ d _ bb4 _ _ _ _ _ _ _ | c5 _ _ eb _ _ g _ a _ _ _ _ _ g _ | f# _ _ _ _ _ eb _ c _ _ _ _ _ _ _ | bb4 _ _ d5 _ _ f _ a _ _ _ _ _ g _ | f _ _ _ _ _ _ _ bb _ _ _ _ _ _ _
keys !x.........x..... | x.....o...x.....
bass !1.....1...5..... | 1.....1...5...a.
k !x......x..x..... | x..x...x..x.....
s !....x.......x...
h !x.x.x.x.x.x.x.x. | x.x.x.xxx.x.x.x.
c !x.....x...x..... | ..x....x....x...
> I / A B A:-lead B A I

song notfound 138 beats=3.5 room=1.4 echo=.5 gain=2.017
track plk pluck v=.32 pan=-.2
track lead square v=.40 pan=.12
track kal kalimba v=.31 pan=.3
track pad pad v=.34 at=60
track b1 sbass v=1.04
track k kick v=.19
track s snareb v=.08
track h hat v=.08 pan=-.3
track g glitch_ v=.02 pan=.5
track gb beep_ v=.02 pan=-.5
[I 4]
ch Bm9 | Bm9 | Gmaj9 | A6
plk b4 d5 f# b f# d a4 | b4 d5 f# c#6 f# d a4 | g4 b d5 f# a f# d | a4 c#5 e f# a e c#
g !....... | .....xx | ....... | ...x.x.
[A 8]
ch Bm9 | Bm9 | Gmaj9 | A6 | Bm9 | D/F# | Gmaj9 | F#7sus F#7
plk b4 d5 f# b f# d a4 | b4 d5 f# c#6 f# d a4 | g4 b d5 f# a f# d | a4 c#5 e f# a e c# | b4 d5 f# b f# d a4 | f#4 a d5 f# a f# d | g4 b d5 f# b f# d | f#4 b c#5 f# e c# a#4
lead f#5 _ _ _ _ e d | c# _ _ _ _ _ . | d _ _ _ _ f# a | b _ a _ e _ _ | f# _ _ _ _ a b | d6 _ _ a5 _ f# _ | b _ _ _ a _ f# | e _ _ _ c# _ _
b1 !1..1.5. | 1..1.a.
k !x..x.x.
s !..x...x
h !xxxxxxx
gb !x...... | ....... | ..x.... | .......
[B 8]
ch Em9 | A13 | Dmaj9 | Gmaj9 | C#m7b5 | F#7b9 | Bm9 | Bm9
kal g5 _ b _ d6 _ _ | c# _ b5 _ f# _ _ | a _ f# _ e _ _ | d _ e _ f# _ _ | g _ b _ e6 _ _ | c# _ a#5 _ g _ _ | f# _ _ d _ c# _ | b4 _ _ _ _ _ _
pad !x______
b1 !1__1_5_ | 1__1_a_
k !x...x.. 
h !x.x.x.x
g !....... | .....x. | ....... | x.x.x.x
> I / A A:-lead B A I

song disco 118 room=1.6 echo=.75 loud=-16 gain=1.645
track b1 sbass v=.94
track str strings v=.46 at=66 pan=-.15
track keys stab v=.51 at=63 pan=.2
track lead synth v=.60 pan=.08
track gtr steelg v=.35 at=66 pan=-.35
track gl glock v=.27 pan=.35
track k kickb v=.31
track s clap v=.16
track h hato v=.12 pan=.2
track hh hat v=.13 pan=-.25
track cb cowbell v=.05 pan=-.4
track cr crash v=.10 pan=.3
track tm toml v=.39
[I 4]
ch Dm9 | G13 | Dm9 | G13
b1 !1.8.1.8.1.8.1.8.
k !x...x...x...x...
h !..x...x...x...x.
cb !x..x..x...x.x...
[A 8]
ch Dm9 | G13 | Cmaj9 | Fmaj9 | Bm7b5 | E7b9 | Am9 | A7#9
lead a5 _ _ _ . f _ e _ _ d _ . . . . | b _ _ _ . a _ g _ _ e _ . . . . | g _ _ _ . e _ d _ _ b4 _ . . . . | c5 _ e _ g _ _ _ _ _ . . . . . . | a _ _ _ . f _ e _ _ d _ . . . . | g# _ _ _ . f _ e _ _ b4 _ . . . . | c5 _ e _ a _ _ _ b _ _ _ c6 _ _ _ | c# _ _ _ _ _ _ _ . . . . . . . .
gtr !..xx..x...xx..x.
b1 !1.8.1.8.1.8.1.8. | 1.8.1.8.1.8.5.a.
k !x...x...x...x...
s !....x.......x...
h !..x...x...x...x.
hh !x.x.x.x.x.x.x.x.
cr !x............... | ................ | ................ | ................
[B 8]
ch Fmaj9 | G/F | Em7 | Am9 | Dm9 | G13 | Cmaj9 | E7#9
str c6 _ _ _ _ _ a5 _ g _ _ _ e _ _ _ | d _ _ _ _ _ _ _ g _ _ _ b _ _ _ | d6 _ _ _ _ _ b5 _ g _ _ _ e _ _ _ | c6 _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ | a5 _ _ _ _ _ f _ e _ _ _ d _ _ _ | b _ _ _ _ _ _ _ a _ _ _ g _ _ _ | e _ _ _ g _ _ _ b _ _ _ d6 _ _ _ | d _ _ _ _ _ _ _ b5 _ _ _ g# _ _ _
keys !x..x..x...x..x..
b1 !1.8.1.8.1.8.1.8. | 1.8.1.8.1.8.5.a.
k !x...x...x...x...
s !....x.......x...
h !..x...x...x...x.
gl . | . . . . . . . . [d6 e] [g a] b . . . | . | . . . . . . . . [c6 e] [g b] c7 . . . | . | . | . | .
tm !................ | ................ | ................ | ................ | ................ | ................ | ................ | ........x.x.xxxx
> I / A A B A:-gtr B I

song sleepmode 54 beats=3 room=3.4/.3 echo=1 rest=20 times=3 loud=-20 gain=2.570
track box box v=.44 pan=.08
track pad glass v=.37 at=62
track harp harp v=.44 at=62 pan=-.25
track b1 sub v=.4
track hh heart_ v=.1.
[A 16]
ch Cadd9 | Em7 | Fmaj9 | G6 | Am9 | Em7 | Fmaj9 | G9sus | Cadd9 | E7sus | Am9 | D9 | Fmaj9 | Fm6 | Cadd9 | Cadd9
box g5 _ e | b4 _ _ | c5 _ a4 | b _ d5 | e _ c | g4 _ b | a _ c5 | d _ _ | g _ e | b _ a | c6 _ b5 | f# _ e | a _ g | f _ d | e _ _ | . . .
pad !x__
harp !1.2.3. | 3.2.4.
b1 !1__
hh !x.. | ...
> A /  A:-hh

song tin 96 swing=54 room=1.8 echo=.75 gain=2.103
track kal kalimba v=.39 pan=-.2
track mar marimba v=.47 pan=.25
track gl celesta v=.45 pan=.35
track lead flute v=.43 pan=.05
track pad warm v=.38 at=60
track bass upright v=.52
track d drip_ v=.09 pan=.4
track w wood v=.08 pan=-.35
track wl woodl v=.08 pan=-.25
track k kickm v=.42
track h shaker v=.10 pan=.3
[I 4]
ch Bm7 | Gmaj9 | D6 | A6
kal [d5 f#] . b4 [d5 a] . f# b4 . | [d5 b] . f# [d a4] . b d5 . | [d f#] . a [d6 a5] . f# d . | [c# e] . a [c#6 a5] . e c# .
d !..x....x.......x | .......x..x.....
[A 8]
ch Bm7 | Gmaj9 | D6 | A6 | Bm7 | Gmaj9 | Em9 | A9sus
kal [d5 f#] . b4 [d5 a] . f# b4 . | [d5 b] . f# [d a4] . b d5 . | [d f#] . a [d6 a5] . f# d . | [c# e] . a [c#6 a5] . e c# . | [d5 f#] . b4 [d5 a] . f# b4 . | [d5 b] . f# [d a4] . b d5 . | [e g] . b [d6 b5] . g e . | [d e] . a [b a] . e d .
mar . . f#5 _ . . a _ | . . . f# d _ _ _ | . . a _ . . d6 _ | . . . b5 a _ _ _ | . . f# _ . . a _ | . . . b d6 _ _ _ | . . b5 _ . a _ g | e _ _ _ . . . .
bass !1..5..1. | 1..5..a.
k !x..x..x.
w !...x..x.
wl !..x....x
h !oxoxoxox
d !..x....x.......x | .......x..x.....
[B 8]
ch Gmaj9 | A6 | F#m7 | Bm9 | Em9 | A13 | Dmaj9 | F#7#9
lead b5 _ _ a f# _ _ _ | e _ _ f# a _ _ _ | c#6 _ _ a5 e _ _ _ | f# _ _ _ _ _ . . | g _ _ a b _ d6 _ | c# _ _ b5 f# _ _ _ | a _ _ _ e _ f# _ | a# _ _ _ e _ c# _
pad !x_______
kal !1.23.4.3 
bass !1..5..1. | 1..5..a.
k !x..x..x.
w !...x..x.
h !oxoxoxox
gl . | . . . . . . e6 c# | . | . . . . d6 _ a5 _ | . | . | . . . . d6 f# a _ | .
> I / A A:-w B A B:-gl I

song modem 156 beats=3 room=1.6 echo=1 gain=2.958
track lead pulse v=.45 pan=.08
track alt square v=.34 pan=-.2
track arp thin v=.43 at=70 pan=.3
track b1 trib v=.96
track str strings v=.22 at=62
track k kickm v=.15
track h hat v=.06 pan=-.3
track g glitch_ v=.03 pan=.5
[A 16]
ch Eb | Eb | Bb/D | Bb/D | Cm7 | Cm7 | Abmaj7 | Bb7 | Eb | G7 | Cm7 | F7 | Abmaj7 | Bb7 | Eb6 | Bb7
lead g5 _ _ | bb _ g | f _ _ | d _ f | eb _ _ | g _ eb | c _ _ | d _ f | g _ _ | b _ g | c6 _ bb5 | a _ f | c _ eb | ab _ f | g _ eb | . . .
alt . | eb4 g bb | . | d f bb | . | eb g c5 | . | f4 ab d5 | . | d g b | . | eb a c5 | . | d f ab | . | bb4 ab f
b1 !1.. | 5..
arp !..2.3. 
k !x..
h !.xx
g !... | ... | ... | ... | ... | ... | ... | .xx
[B 16]
ch Abmaj7 | Bb7 | Gm7 | Cm7 | Fm7 | Bb7 | Ebmaj7 | Eb7 | Abmaj7 | Abm6 | Eb/Bb | C7 | Fm7 | Bb7sus | Eb6 | Eb6
lead c6 _ eb | d _ bb5 | bb _ d6 | c _ g5 | ab _ c6 | bb5 _ f | g _ bb | db6 _ _ | c _ ab5 | cb6 _ ab5 | bb _ g | e _ g | ab _ f | eb _ f | eb _ _ | . . .
str !x_____
b1 !1.. | 5..
arp !..2.3.
k !x..
h !.xx
> / A A:-g B A:-alt B

song hermit 148 swing=66 room=1.2 echo=.75 gain=1.150
track cl reed v=.78 pan=.1
track tp brass v=.86 pan=-.12
track pno wurli v=.55 at=62 pan=-.2
track vib vibes v=.60 pan=.25
track gtr banjo v=.58 at=62 pan=.35
track bass upright v=.72
track k kickm v=.99
track r ride v=.23 pan=.3
track s brush v=.42
track sn snare v=1.25
[A 8]
ch Ab6 | F7b9 | Bbm7 | Eb7 | Ab6 | F7 | Bb7 Eb7 | Ab6
cl c5 _ . eb . c [d eb] f | _ gb f eb c _ . . | db _ . f . db [e f] ab | _ g f db bb4 _ . . | c5 _ . eb . ab c6 _ | a5 _ f eb c _ a4 _ | d5 f ab c6 bb5 g eb db | c _ ab4 _ . . . .
gtr !x.x.x.x.
bass !1.3.5.6. | 1.3.5.a.
r !x.xxx.xx
s !..x...x.
sn !.......- | ......-.
[B 8]
ch C7 | C7 | F7 | F7 | Bb9 | Bb9 | Eb7sus | Eb7
tp e5 _ g _ bb _ _ g | . e _ c _ _ . . | eb _ a _ c6 _ _ a5 | . f _ eb _ _ . . | d _ f _ ab _ _ c6 | . bb5 _ ab _ f d _ | bb _ _ ab _ _ f _ | g _ db _ bb4 _ . .
vib . | . . . . bb5 g e c | . | . . . . c6 a5 f eb | . | . . . . . . . . | . | . . . . [g5 bb] [db6 eb] g _
bass !1.3.5.6. | 8.7.5.a. | 1.3.5.6. | 8.7.5.a. | 1.3.5.6. | 8.7.5.a. | 1.3.5.6. | 1.3.5.a.
pno !..x..x.. | .x..x...
r !x.xxx.xx
s !..x...x.
[C 8]
ch Ab6 | F7b9 | Bbm7 | Eb7 | Ab6 | F7 | Bb7 Eb7 | Ab6
vib eb5 _ [f eb] c eb _ ab _ | a _ c6 _ gb _ f _ | db _ bb5 _ ab f db _ | g _ [bb g] eb db _ . . | c _ eb _ [g ab] c6 eb _ | c _ a5 _ f _ eb _ | d f ab bb g _ eb _ | ab _ _ _ . . . .
pno !..x..x.. | .x..x...
bass !1.3.5.6. | 1.3.5.a.
r !x.xxx.xx
s !..x...x.
k !x...x...
> / A A:-sn B A C B:-vib A

song tides 60 room=4/.3 echo=1 rest=20 times=2 loud=-20 gain=2.443
track pad air v=.34 at=62
track low pad v=.48 at=52 n=3
track vib vibes v=.46 pan=.2
track lead ocarina v=.41 pan=-.1
track harp harp v=.41 at=64 pan=-.25
track b1 sub v=.46
[A 8]
ch Abmaj9 | Abmaj9 | Fm9 | Fm9 | Dbmaj9 | Dbmaj9 | Ebm9 | Ab13sus
pad !x_______
low !x_______
b1 !1_______
vib . . eb5 g c6 _ _ _ | . . . . . . bb5 _ | . . c5 eb ab _ _ _ | . . . . . . g _ | . . ab4 c5 f _ _ _ | . . . . . . eb _ | . . bb4 db5 gb _ f _ | . . . . db _ _ _
harp !1.......3....... | ....2.......4...
[B 8]
ch Dbmaj9 | Eb/Db | Cm7 | Fm9 | Bbm9 | Eb13 | Abmaj9 | Abmaj9
pad !x_______
b1 !1_______
lead f5 _ _ ab | bb _ g _ | eb _ _ g | ab _ _ _ | db6 _ c ab5 | g _ f _ | eb _ _ _ | _ _ . .
harp !1.2.3.4.3.2.4.3.
> A B A:-harp B:-lead

song panic 70 swing=60 room=2 echo=.75 wow=.05 gain=3.265
track pno piano v=.31 at=61 pan=-.12
track lead reed v=.48 pan=.12
track vib vibes v=.44 pan=.3
track bass upright v=.52
track s sweep_ v=.22
track r ride v=.13 pan=.3
track g beep_ v=.03 pan=.5
[I 4]
ch Gmaj9 | F#7#9 | Bm9 | Bbm7 Eb7
pno !x..o..x.
bass !1___5_8. | 1___5_a.
[A 8]
ch Am9 | D13 | Gmaj9 | Cmaj9 | F#m7b5 | B7b9 | Em9 | Em9 A13
lead . b4 c5 e g _ _ b | a _ _ f# _ e d _ | . d f# a b _ _ d6 | g5 _ _ _ e _ _ _ | . e g a c6 _ _ b5 | a _ f# _ d# _ c _ | b4 _ _ _ g5 _ f# _ | e _ _ _ c# _ f# _
pno !x..o..x.
bass !1___5_8. | 1___5_a.
s !x.x.
r !x.xx.xx.xx.x
g !........ | ........ | ........ | ......xx
[B 8]
ch Cmaj9 | Cm6 | G/B | E7b9 | Am9 | D7b9 | G69 | D7#9
vib g5 _ _ e b _ _ _ | a _ _ g eb _ _ _ | d _ _ g b _ d6 _ | f _ _ d b5 _ g# _ | c6 _ _ b5 g _ e _ | f# _ _ a eb _ c _ | b4 _ d5 _ e _ a _ | f# _ _ _ c _ _ _
pno !x..o..x.
bass !1___5_8. | 1___5_a.
s !x.x.
r !x.xx.xx.xx.x
> I / A B A:-lead-g B A I
`
