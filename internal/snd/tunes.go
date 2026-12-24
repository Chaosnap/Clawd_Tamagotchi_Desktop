package snd

func init() {
	collect(tunesHome)
	collect(tunesLand)
	collect(tunesPlaces)
	collect(tunesRooms)
	collect(tunesGames)
	collect(tunesFeasts)
	collect(tunesRecords)
}

// Clawd's tune is three notes: a step to the side, and back farther than before. It is in the title, at home, at the end, and now and then
// where one does not expect it.
const tunesHome = `
song title 80 swing=55 room=2.4 echo=.75 rest=6 times=2 gain=1.092
track box box v=.67 pan=-.12
track harp harp v=.57 pan=-.3 at=64
track pad pad v=.61 at=60
track lead flute v=.61 pan=.14
track str strings v=.68 pan=-.2
track keys rhodes v=.49 at=62 pan=.2
track bass upright v=.73
track gl glock v=.3 pan=.4
track k kickm v=.98
track s brush v=.31 pan=.1
track h shaker v=.17 pan=-.35
track ch1 chime v=.7 pan=.3
[I 4]
ch Cmaj9 | Am9 | Fmaj9 | G9sus
box e5 _ _ g d _ _ _ | c5 _ _ e b4 _ _ _ | a4 _ _ c5 g4 _ a _ | d5 _ _ _ _ _ . .
pad !x_______
ch1 !.... | .... | .... | ..x.
[A 8]
ch Cmaj9 | Am9 | Fmaj9 | G9sus | Cmaj9 | Am9 | Dm9 G13 | C69
box v=.8 e5 _ _ g d _ _ _ | c5 _ _ e b4 _ _ _ | a4 _ _ c5 g4 _ a _ | d5 _ _ _ . g5 a b | e5 _ _ g d _ _ _ | c5 _ _ e a _ _ g | f _ _ a e _ d _ | c _ _ _ . . . .
harp !1.2.3.4.3.2.4.3. | 1.2.3.4.5.4.3.2.
pad v=.8 !x_______
bass !1_______ | 1___5___
[C 8]
ch Cmaj9 | Am9 | Fmaj9 | G9sus | Cmaj9 | E7#9 Am9 | Dm9 G13 | C69 C9
lead e5 _ _ g d _ _ _ | c5 _ _ e b4 _ _ _ | a4 _ _ c5 g4 _ a _ | d5 _ _ _ _ _ g a | b _ _ a g _ e _ | g _ _ g# a _ _ g | f _ _ a e _ d _ | c _ _ _ _ _ . .
box v=.6 . . . . . . b5 g | . . . . . . g5 e | . . . . . . e5 c | . . b4 d5 g b d6 _ | . . . . . . b5 g | . . . . . . e5 c | . . . . . . b4 d5 | e g c6 _ _ _ . .
harp v=.8 !1.2.3.4.3.2.4.3.
pad v=.7 !x_______
keys !x..o..x.
bass !1..5..8. | 1..5..3.
k !x...x...
s !..x...x.
h !oxoxoxox
[B 8]
ch Fmaj9 | Em7 A7b9 | Dm9 | G13 | Em7 | A7b9 | Dm9 | G13sus G13
lead a5 _ _ _ g _ f g | e _ _ _ _ _ c# d | f _ _ _ e _ d e | b4 _ _ _ . . g a | b _ _ d5 g _ _ f# | e _ c# _ bb4 _ _ _ | a _ _ c5 f _ e d | c _ d _ e _ d _
str c5 _ _ _ | b4 _ bb _ | a _ _ _ | f _ _ _ | d _ e _ | g _ _ _ | f _ _ _ | g _ f _
keys !x..o..x.
pad v=.8 !x_______
harp v=.6 !1.2.3.4.3.2.4.3.
bass !1..5..8. | 1.5.1.a. | 1..5..8. | 1..5..a.
k !x...x...
s !..x...x.
h !oxoxoxox
gl . . | . . | . . | . . . . b5 a g e | . . | . . | . . | . . . . . . . .
ch1 !........ | ........ | ........ | ........ | ........ | ........ | ........ | ....x...
[Z 8]
ch Cmaj9 | Am9 | Fmaj9 | G9sus | Cmaj9 | E7#9 Am9 | Fmaj9 G13 | C69
lead e5 _ _ g d _ _ _ | c5 _ _ e b4 _ _ _ | a4 _ _ c5 g4 _ a _ | d5 _ _ _ _ _ g a | b _ _ a g _ e _ | g _ _ g# a _ _ c6 | a _ _ g e _ d _ | c _ _ _ _ _ _ _
box v=.7 e6 _ _ g d _ _ _ | c6 _ _ e b5 _ _ _ | a5 _ _ c6 g5 _ a _ | d6 _ _ _ . . . . | . . g5 b d6 _ _ _ | . . . . e6 _ c _ | . . . . . . . . | . . e5 g c6 d g _
str g4 _ _ _ | e _ _ _ | c5 _ _ _ | c _ d _ | b4 _ _ _ | d5 _ c _ | a4 _ b _ | g _ _ _
keys !x..o..x.
pad v=.8 !x_______
harp v=.7 !1.2.3.4.3.2.4.3.
bass !1..5..8. | 1..5..3.
k !x...x...
s !..x...x.
h !oxoxoxox
> I A / C B Z C:-str B:-gl A

song home 78 swing16=59 room=1.4 echo=.75 wow=.06 night.bpm=.88 night.loud=-20 gain=2.240 night.gain=1.609
track keys rhodes v=.38 at=60 n=4 night=felt night.v=.46
track gtr guitar v=.47 at=60 pan=-.3 night=harp night.v=.34
track pad warm v=.41 at=58 night=glass night.v=.36
track bass upright v=.46 night.v=.5
track lead ocarina v=.50 pan=.12 night=box night.v=.5
track alt vibes v=.47 pan=.3 night=celesta night.v=.3
track k kickm v=.33 night=-
track s brush v=.13 night=-
track r rim v=.08 pan=.2 night=-
track h shaker v=.08 pan=-.35 night=-
track c crackle v=.18 pan=.5 night=-
[I 4]
ch Bbmaj9 | Am7 D7b9 | Gm9 | C9sus
keys !x.....o...x.....
bass !1_____..5__...a.
gtr !..1.2.3.4.3.2.1.
c !x..... | ..x...
[A 8]
ch Fmaj9 | Dm9 | Bbmaj9 | C9sus | Fmaj9 | Dm9 | Gm9 C13 | F69
lead a4 _ _ c5 g4 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ _ _ . . | a _ _ c5 g4 _ _ _ | f _ _ a d5 _ _ c | bb4 _ _ d5 a4 _ g _ | f _ _ _ _ _ . .
keys !x.....o...x.....
gtr v=.8 !..1.2.3.4.3.2.1.
bass !1_____..5__...8. | 1_____..5__...a.
k !x.....x...x.....
s !....x.......x...
h !x.o.x.o.x.o.x.oo
r !..........x.....
alt . | . . . . . . c5 e | . | . . . . e5 d c a4 | . | . | . | . . a4 c5 g _ _ _
c !x..... | ..x...
[B 8]
ch Bbmaj9 | Am7 D7b9 | Gm9 | C13 | Am7 | D7b9 | Gm9 | C9sus C7b9
lead d5 _ c _ d _ f _ | e _ c a4 c5 _ _ _ | bb4 _ a _ bb _ d5 _ | a4 _ _ _ . . e f | g _ _ a c5 _ e _ | eb _ d _ c _ f#4 _ | a _ bb _ d5 _ f _ | g _ _ _ e _ _ _
alt . . f5 _ _ _ . . | . | . . d5 _ _ _ . . | . . e5 d a4 _ _ _ | . | . . . . . . a4 c5 | . | .
keys !x.....o...x.....
pad !x_______________
gtr v=.7 !..1.2.3.4.3.2.1.
bass !1_____..5__...8. | 1__.5__.1__.5_a. | 1_____..5__...8. | 1_____..5__...a. | 1_____..5__...8. | 1_____..5__...a. | 1_____..5__...8. | 1__.5__.1__.5_a.
k !x.....x...x.....
s !....x.......x...
h !x.o.x.o.x.o.x.oo
r !..........x.....
[C 8]
ch Fmaj9 | Dm9 | Bbmaj9 | C9sus | Fmaj9 | A7b9 Dm9 | Bbmaj9 C13 | F69
alt a5 _ _ c6 g5 _ _ _ | f _ _ a e _ _ _ | d _ _ f c _ d _ | g _ _ _ . . . . | a _ _ c6 g5 _ _ _ | g _ _ bb a _ f _ | d _ f _ e _ d _ | c _ _ _ _ _ . .
lead . . | . . c5 _ a4 _ | . . | . . . . d5 c a4 g | . . | . . . . . . c5 d | f _ d _ bb4 _ a _ | f _ _ _ _ _ . .
pad v=.8 !x_______________
keys !x.....o...x.....
gtr v=.7 !..1.2.3.4.3.2.1.
bass !1_____..5__...8. | 1_____..5__...a.
k !x.....x...x.....
s !....x.......x...
h !x.o.x.o.x.o.x.oo
> I / A A B A:-lead C B:-alt A I

song rainy 66 swing=60 room=2.2 echo=1 wow=.05 night.bpm=.92 gain=2.669
track keys felt v=.34 at=61 n=4
track vib vibes v=.44 pan=.25
track bass upright v=.48
track pad pad v=.40 at=57 night.v=.34
track lead reed v=.48 pan=-.1 night=vibes night.v=.36
track s sweep_ v=.20 night.v=.5
track h ride v=.11 pan=.25 night=-
track k kickm v=.41 night=-
[I 4]
ch Dm9 | G13 | Cmaj9 | A7#5
keys !x..o..o.
bass !1___5_a.
[A 8]
ch Dm9 | G7b9 | Cmaj9 | Fmaj7#11 | Bm7b5 | E7b9 | Am9 | Am9 D9
lead . a4 c5 e a _ _ g | ab _ f _ d _ b4 _ | . e g b e5 _ _ d | b4 _ _ _ . . c5 d | f _ _ d b4 _ a _ | g# _ b _ d5 _ f _ | e _ _ _ c _ b4 _ | c5 _ _ _ f# _ e _
keys !x..o..o.
bass !1___5_8. | 1___5_a. | 1___5_8. | 1___5_a. | 1___5_8. | 1___5_a. | 1___5_8. | 1_5_1_a.
s !x.x.
h !x.xx.xx.xx.x
k !x...
[B 8]
ch Dm9 | G13 | Em7b5 | A7b9 | Dm9 | Fm6 | Cmaj9 A7#5 | Dm9 G7b9
vib f5 _ e _ c _ a4 _ | b _ _ _ e5 _ _ _ | d _ bb4 _ g _ bb _ | c#5 _ _ _ _ _ . . | f _ e _ a _ e _ | f _ d _ c _ ab4 _ | g _ b _ c#5 _ f _ | e _ _ _ ab4 _ b _
keys v=.9 !x..o..o.
pad !x___
bass !1___5_8. | 1___5_a.
s !x.x.
h !x.xx.xx.xx.x
k !x...
[C 8]
ch Dm9 | G13 | Cmaj9 | Fmaj7#11 | Dm9 | G7b9 | C69 | A7#5
lead d5 _ _ _ e _ f _ | e _ _ d b4 _ a _ | g _ _ _ b _ d5 _ | b4 _ _ _ a _ _ _ | f _ a _ c5 _ e _ | d _ _ _ ab4 _ f _ | g _ _ _ e _ _ _ | . . . . . . . .
vib . . . . . . . . | . . . . . . . . | . . . . g5 e d b4 | . . e5 _ _ _ . . | . . | . . | . . a4 d5 e g a _ | f _ _ _ c# _ _ _
keys v=.9 !x..o..o.
pad v=.8 !x___
bass !1___5_8. | 1___5_a.
s !x.x.
h !x.xx.xx.xx.x
k !x...
> I / A B C A:-lead-h B C I:-k

song morning 92 room=2.2 echo=.75 loud=-18 gain=2.442
track gtr guitar v=.45 at=60 pan=-.2
track kal kalimba v=.51 pan=.25
track lead recorder v=.53 pan=.08
track pad air v=.43 at=64
track bass upright v=.56
track h shaker v=.11 pan=-.3
track gl glock v=.34 pan=.4
track ch1 chime v=.6
[I 4]
ch Gadd9 | D/F# | Em9 | Cmaj9
gtr !1.3.2.4.3.2.4.3.
pad !x___
gl . . . . | . . d5 a | . . . . | . b4 d5 _
ch1 !x............... | ................ | ................ | ................
[A 8]
ch Gadd9 | D/F# | Em9 | Cmaj9 | Gadd9 | Bm7 | Cmaj9 | D9sus
lead . d5 g a b _ a g | a _ _ _ _ _ f# d | g _ _ f# g a b g | e _ _ _ _ _ . . | . d g a b _ d6 b5 | a _ _ f# d _ _ _ | e _ g _ b _ a g | a _ _ _ _ _ . .
gtr !1.3.2.4.3.2.4.3.
pad v=.8 !x___
bass !1___..5_
kal !.... | ......4. | .... | ..5.4.3. | .... | ......4. | .... | 1.2.3.4.
h !..x...x.
[B 8]
ch Cmaj9 | Bm7 | Am9 | Gadd9 | Cmaj9 | Bm7 Em7 | Am9 | D9sus D7
kal e5 _ g _ b _ _ a | f# _ d _ _ _ _ _ | c _ e _ g _ _ e | d _ _ _ _ _ . . | e _ g _ b _ d6 _ | a5 _ f# _ g _ _ e | c _ e _ b4 _ c5 _ | d _ _ _ _ _ . .
lead . . . . . . . . | . . . . a5 g f# e | . . . . . . . . | . . . . b5 a g d | . . . . . . . . | . . . . . . . . | . . . . g5 _ e _ | c _ _ _ f# _ a _
gtr v=.9 !1.3.2.4.3.2.4.3.
pad !x___
bass !1___5_8. | 1___5_a.
h !..x...x.
> I / A B A B:-lead I:-gl

song evening 72 swing=56 room=2 echo=.75 loud=-18 gain=1.515
track gtr guitar v=.53 at=59 pan=-.16
track lead ocarina v=.50 pan=.14
track cel cello v=.57 pan=-.3
track pad warm v=.51 at=60
track bass upright v=.63
track box box v=.34 pan=.35
track s brush v=.23
track k kickm v=.62
[I 4]
ch Dadd9 | A/C# | Bm7 | Gmaj9
gtr !1.2.3.4.3.2.
pad !x___
[A 8]
ch Dadd9 | A/C# | Bm9 | Gmaj9 | Dadd9 | F#m7 | Gmaj9 | A9sus
lead f#5 _ _ e d _ a4 _ | b _ c#5 _ e _ _ _ | d _ _ c# d _ f# _ | a _ _ g f# _ _ _ | f# _ _ e d _ a4 _ | c#5 _ _ e a _ _ g | f# _ e d b4 _ d5 _ | e _ _ _ _ _ . .
gtr !1.2.3.4.3.2.
bass !1___..5_
pad v=.8 !x___
cel f#4 _ | e _ | d _ | b3 _ | a _ | c#4 _ | b3 _ | d4 _
k !x.......
s !....x...
[B 8]
ch Gmaj9 | F#m7 Bm7 | Em9 | A13 | Gmaj9 | Gm6 | D/F# B7b9 | Em9 A9sus
lead b5 _ a _ g _ f# _ | a _ e _ f# _ d _ | g _ f# _ e _ b4 _ | c#5 _ _ _ f# _ e _ | d _ _ e g _ b _ | bb _ _ a g _ e _ | f# _ _ a d# _ f# _ | g _ e _ d _ _ _
cel b3 _ d4 _ | c# _ d _ | e _ _ d | c# _ _ _ | b3 _ d4 _ | d _ _ _ | d _ d# _ | e _ d _
gtr !1.2.3.4.3.2.
pad !x___
bass !1___5_8. | 1_5_1_5_ | 1___5_8. | 1___5_a. | 1___5_8. | 1___5_a. | 1_5_1_5_ | 1_5_1_a.
k !x.......
s !....x...
box . . | . . | . . . . . . b5 g | . . e5 g c#6 _ _ _ | . . | . . . . . . . . | . . | . . . . . . e5 a
> I / A A:-cel B A I:-lead

song night 60 room=3 echo=1 rest=40 times=2 loud=-21 gain=2.700
track cel celesta v=.37 pan=.2
track pad glass v=.32 at=62 n=4
track low pad v=.49 at=52 n=3
track harp harp v=.38 pan=-.3 at=62
track lead whistle v=.40 pan=-.1
track bass sub v=.42
[A 8]
ch Dmaj9 | Dmaj9 | Bm9 | Bm9 | Gmaj9 | Gmaj9 | Em9 | A9sus
pad !x_______
low v=.8 !x_______
bass !1_______
cel . . f#5 a e6 _ _ _ | . . . . . . c# _ | . . d5 f# c#6 _ _ _ | . . . . . . a5 _ | . . b4 d5 a _ _ _ | . . . . f# _ _ _ | . . g4 b f#5 _ _ _ | . . e _ d _ _ _
harp !1...2...3...4... | ....3...2.......
[B 8]
ch F#m9 | Bm9 | Em9 | A13 | Gmaj9 | Gm6 | D69 | D69
lead . . . . | c#5 _ _ _ | d _ _ e | f# _ _ _ | a _ _ g | bb _ g d | f# _ _ _ | _ _ . .
pad !x_______
bass !1_______
harp !1...2...3...4... | ....3...2.......
cel . | . . . . a5 c#6 f# _ | . | . . . . . . . . | . | . | . . a5 b e6 _ _ _ | . . . . . . . .
> A B A:-harp B:-cel
`
