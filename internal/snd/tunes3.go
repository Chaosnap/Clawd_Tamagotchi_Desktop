package snd

// Places that have their own tune.
const tunesPlaces = `
song plaza 138 beats=3 room=1.7 echo=1 gain=4.247
track acc accordion v=.42 pan=.1
track gtr guitar v=.29 at=62 pan=-.25
track piz pizz v=.67 pan=.3
track gl glock v=.26 pan=.35
track cl reed v=.41 pan=-.15
track bass upright v=.44
track h brush v=.18
track t trianm v=.11 pan=.4
[I 4]
ch G | Em | Am7 | D7
gtr !.x.x.. | .x.x..
bass !1..... | 1..... | 1..... | 1...a.
h !..o.o.
[A 16]
ch G | G | D/F# | D/F# | Em | Em | C | D7 | G | G | B7 | B7 | Em | A7 | D7sus | D7
acc d5 _ _ e d b4 | d5 _ _ _ g _ | f# _ _ g f# e | d _ _ _ a4 _ | b _ _ c5 b g4 | b _ _ _ e5 _ | e _ _ f# e c | d _ _ _ . . | d _ _ e d b4 | d5 _ g _ b _ | a _ _ b a f# | d# _ _ _ b4 _ | e5 _ _ g f# e | c# _ e _ a _ | g _ _ f# g a | f# _ _ _ . .
gtr !..x.x.
bass !1..... | 5..... | 1..... | 5..... | 1..... | 5..... | 1..... | 1.5.a. | 1..... | 5..... | 1..... | 1...a. | 1..... | 1...a. | 1..... | 1.5.a.
h !..o.o.
piz . | . . b5 _ d6 _ | . | . . f#5 _ a _ | . | . . g5 _ b _ | . | . . a5 c6 b a | . | . . b5 _ d6 _ | . | . . b5 a f# d# | . | . | . | . . d5 e f# a
[B 16]
ch Cmaj7 | C6 | G/B | G/B | Am7 | D7 | G | G7 | Cmaj7 | Cm6 | G/D | E7 | Am7 | D7 | G6 | D7
cl g5 _ e _ c _ | e _ _ _ _ _ | d _ b4 _ g _ | b _ _ _ _ _ | c5 _ e _ a _ | f# _ _ e d c | b4 _ d5 _ g _ | f _ _ _ d _ | e _ g _ b _ | eb _ _ d c a4 | b _ _ d5 g d | g# _ _ b a g# | a _ _ g e c | f# _ _ e d a4 | b _ d5 _ g _ | f# _ e _ d _
gl . | . . g5 b c6 _ | . | . . d6 b5 g _ | . | . | . | . . f5 a b d6 | . | . | . | . | . | . | . . b5 d6 g _ | .
gtr !..x.x.
bass !1..... | 5.....
h !..o.o.
t !x..... | ......
[C 16]
ch G | G | D/F# | D/F# | Em | Em | C | D7 | G | G7 | C | Cm6 | G/D | Am7 D7 | G6 | G6
acc d5+b4 _ _ e d b4 | d5+b4 _ _ _ g+d5 _ | f#+d5 _ _ g f# e | d+a4 _ _ _ a4+f# _ | b+g4 _ _ c5 b g4 | b+g4 _ _ _ e5+b4 _ | e+c5 _ _ f# e c | d+a4 _ _ _ . . | d+b4 _ _ e d b4 | f5+b4 _ _ _ g+d5 _ | e+c5 _ _ g e c | eb+c5 _ _ g eb c | d+b4 _ _ g d b4 | c5 _ _ a4 f# _ | g+d4 _ _ _ _ _ | . . . . . .
cl d5 _ g _ b _ | b _ a _ g _ | a _ _ _ _ _ | f# _ _ g a _ | g _ _ _ _ _ | e _ g _ b _ | c6 _ b5 _ a _ | c6 _ a5 _ f# _ | g _ _ _ _ _ | b _ a _ f _ | g _ _ _ _ _ | c6 _ a5 _ g _ | b _ _ _ _ _ | e _ _ g a _ | b _ _ _ _ _ | . . . . . .
gl . | . . . . b5 d6 | . | . . . . f#5 a | . | . . . . g5 b | . | . . a5 c6 d _ | . | . . . . f5 b | . | . . . . eb5 g | . | . | . . b5 d6 g _ | . . b6 _ g _
gtr !..x.x.
bass !1..... | 5..... | 1..... | 5..... | 1..... | 5..... | 1..... | 1.5.a. | 1..... | 1...a. | 1..... | 1...a. | 1..... | 1..1.. | 1..... | 5.....
h !..o.o.
t !x..... | ......
> I / A B C:-cl B:-gl C I

song wood 84 room=3/.45 echo=.75 loud=-18 gain=3.264
track lead ocarina v=.39 pan=.12
track harp harp v=.34 at=60 n=4 pan=-.25
track mar marimba v=.43 pan=.35
track pad pad v=.36 at=57
track cel cello v=.44 pan=-.2
track bass upright v=.43
track h shaker v=.08 pan=-.4
track w woodl v=.07 pan=.4
[I 4]
ch Dm9 | Dm9 | G/D | G/D
harp !1..3.4..2..3.4.5
pad !x_______________
mar . . . . a5 _ f _ | . . . . . . . . | . . . . b5 _ g _ | . . . . . . d5 _
[A 8]
ch Dm9 | Dm9 | G/D | G/D | Bbmaj7#11 | Bbmaj7#11 | C/D | Dm9
lead . . d5 a _ g _ a | e _ _ _ _ _ . . | . . d5 b _ a _ g | a _ _ _ . . . . | . . f a e6 _ _ d | c _ a5 _ _ _ g _ | e _ g _ d _ _ _ | . . . . . . . .
harp !1..3.4..2..3.4.5
pad !x_______________
bass !1...............  | 1.......5.......
mar . . . . . . . . | . . . . [a5 _ f] e d _ | . | . . . . [b5 _ g] f# d _ | . | . . . . . . . . | . | . . a4 d5 e _ a _
w !....x.....x..... | ....x.........x.
[B 8]
ch Fmaj9 | G/F | Em7 | Am9 | Bbmaj9 | C6 | Dm9 | A7sus A7
lead c6 _ _ a5 g _ a _ | b _ _ _ d6 _ _ _ | b5 _ _ g e _ g _ | c6 _ b5 _ _ _ . . | a _ _ f d _ f _ | g _ a _ c6 _ e _ | f _ e _ c _ a5 _ | g _ e _ c# _ e _
cel a3 _ _ _ | b _ _ _ | g _ _ _ | c4 _ _ _ | d _ _ _ | e _ _ _ | f _ _ _ | d _ c# _
harp !1..3.4..2..3.4.5
pad !x_______________
bass !1.....5.8....... | 1.....5.......a.
h !o.x.o.x.o.x.o.x.
w !....x.....x..... | ....x.........x.
[C 4]
ch Dm9 | Bbmaj9 | Gm9 | A7sus
harp !1..3.4..2..3.4.5
pad !x_______________
bass !1...............
mar d5 _ a _ e6 _ _ _ | d _ a5 _ c6 _ _ _ | bb5 _ f _ a _ _ _ | g _ d _ e _ _ _
> I / A B A:-mar C B A:-lead I

song shore 92 room=1.9 echo=.75 gain=1.047
track gtr guitar v=.46 at=61 pan=-.2
track lead steel v=.74 pan=.12
track alt vibes v=.59 pan=.3
track pad warm v=.56 at=59
track bass upright v=.69
track c clave v=.11 pan=.3
track h shaker v=.18 pan=-.35
track k kickm v=.77
track cg congal v=.38 pan=.25
[I 4]
ch Dmaj9 | Bm9 | Em9 | A13
gtr !x..x..x...x..x.. | ..x..x..x..x..x.
bass !1.....5.5.....1. | 1.....5.5.....a.
h !xoxoxoxoxoxoxoxo
[A 8]
ch Dmaj9 | B7b9 | Em9 | A13 | Dmaj9 | Bm9 | Em9 A7b9 | Dmaj9
lead . f#5 a _ _ e _ f# | _ _ d# _ _ _ . . | . g b _ _ f# _ g | _ _ e _ _ _ . . | . f# a _ _ c#6 _ b5 | _ _ a _ f# _ d _ | . e g _ bb _ _ a | _ _ f# _ _ _ . .
gtr !x..x..x...x..x.. | ..x..x..x..x..x.
bass !1.....5.5.....1. | 1.....5.5.....a.
c !x..x..x....x..x. | ..x..x..x..x..x.
h !xoxoxoxoxoxoxoxo
k !x.....x.x.....x.
cg !..............xx | ......x.......x.
[B 8]
ch Gmaj9 | Gm6 | F#m7 | B7b9 | Em9 | A13 | F#m7 B7b9 | Em9 A13
alt b5 _ _ a _ _ f# _ | bb _ _ a _ _ g _ | a _ _ e _ _ c# _ | d# _ _ f# _ _ a _ | g _ _ f# _ _ d _ | c# _ e _ f# _ b _ | a _ g# _ f# _ d# _ | g _ f# _ e _ c# _
lead . | . | . | . | . . . . b5 _ d6 _ | . . . . . . . . | . | .
pad !x_______________
gtr !x..x..x...x..x.. | ..x..x..x..x..x.
bass !1.....5.5.....1. | 1.....5.5.....a. | 1.....5.5.....1. | 1.....5.5.....a. | 1.....5.5.....1. | 1.....5.5.....a. | 1.....1.5.....a. | 1.....1.5.....a.
c !x..x..x....x..x. | ..x..x..x..x..x.
h !xoxoxoxoxoxoxoxo
k !x.....x.x.....x.
cg !..............xx | ......x.......x.
> I / A A:-c B A B:-lead I

song summit 66 room=3.6/.3 echo=1 rest=30 times=2 loud=-19 gain=2.637
track lead flute v=.42 pan=.08
track pad air v=.35 at=64
track low strings v=.34 at=55 n=3
track harp harp v=.41 at=64 pan=-.3
track gl glock v=.29 pan=.35
track bass upright v=.56
track toml toml v=.91
[A 8]
ch Emaj9 | F#/E | Emaj9 | F#/E | C#m9 | Amaj7#11 | Emaj9/G# | F#7sus
lead b4 _ _ e5 _ _ f# g# | a# _ _ _ g# _ f# _ | g# _ _ b _ _ e _ | f# _ _ _ _ _ . . | e _ _ g# _ _ b c#6 | d# _ _ _ c# _ b5 _ | g# _ _ b _ _ d#6 _ | c# _ _ _ b5 _ _ _
pad !x_______
harp !1.3.4.5.8.5.4.3.
bass !1_______
toml !x....... | ........
[B 8]
ch Amaj7#11 | B6 | G#m7 | C#m9 | Amaj9 | B/A | Emaj9 | Emaj9
lead . | . . . . . . b5 c#6 | d# _ _ b5 _ _ f# _ | g# _ _ _ _ _ _ _ | . . e _ g# _ b _ | d#6 _ _ _ c# _ b5 _ | b _ _ _ _ _ _ _ | . . . . . . . .
low !x_______
pad !x_______
harp !1.3.4.5.8.5.4.3.
bass !1_______
gl . . . . . . b5 d#6 | . . f# _ _ _ . . | . | . . . . e6 _ d# _ | . | . | . . . . g#5 b e6 _ | . . . . . . . .
> A B A:-toml B:-lead

song bath 62 room=3.2/.4 echo=1 rest=26 times=2 loud=-19 gain=3.689
track kot zheng v=.42 at=62 pan=-.15
track lead flute v=.33 pan=.15
track bowl bowl v=.52 pan=-.3
track box marimba v=.36 pan=.35
track pad glass v=.27 at=62
track bass sub v=.5
track w woodl v=.06 pan=.3
[A 8]
ch Dadd9 | Bm7 | Gmaj9 | A9sus | Dadd9 | F#m7 | Gmaj9 | D69
kot [d4 a d5] _ e _ f# _ _ _ | [b3 f#4 b] _ d5 _ a4 _ _ _ | [g3 d4 b] _ d5 _ e _ _ f# | e _ _ _ d _ _ _ | [d4 a d5] _ e _ f# _ a _ | [f#3 c#4 a] _ c#5 _ e _ _ _ | [g3 d4 b] _ d5 _ b4 _ a _ | d _ _ _ _ _ _ _
pad !x___
bass !1___
bowl d4 _ _ _ | . | . | a3 _ _ _ | d4 _ _ _ | . | . | .
w !........ | ......x. | ........ | ........
[B 8]
ch Gmaj9 | A6 | F#m7 | Bm7 | Em9 | A9sus | Dadd9 | Dadd9
lead . . d5 e f# _ _ _ | . . e f# a _ _ _ | b _ _ a f# _ e _ | f# _ _ _ _ _ . . | . . b4 d5 e _ _ _ | . . d e f# _ e _ | d _ _ _ _ _ _ _ | . . . . . . . .
kot [g3 d4 b] _ . _ d5 _ . _ | [a3 e4 a] _ . _ c#5 _ . _ | [f#3 c#4 a] _ . _ e5 _ . _ | [b3 f#4 d5] _ . _ a4 _ . _ | [e3 b4 e5] _ . _ g _ . _ | [a3 e4 b] _ . _ d5 _ . _ | [d4 a d5] _ e _ f# _ a _ | [d6 b5 a] _ [f# e d] _ a4 _ _ _
pad !x___
bass !1___
box . | . . . . . . . . | . . . . a5 _ f# _ | . | . . . . g5 _ e _ | . | . | .
w !........ | ......x. | ........ | ........
> A B A:-bowl B:-box

song lake 100 beats=3 room=2.4 echo=1 loud=-18 gain=1.779
track gtr guitar v=.51 at=60 pan=-.2
track lead vibes v=.62 pan=.15
track alt recorder v=.66 pan=-.1
track pad warm v=.52 at=60
track bass upright v=.68
track r ride v=.30 pan=.3
[I 4]
ch Bbmaj9 | Gm9 | Ebmaj9 | F9sus
gtr !1.2.3.4.3.2.
[A 16]
ch Bbmaj9 | Bbmaj9 | Gm9 | Gm9 | Ebmaj9 | Ebmaj9 | F9sus | F9sus | Dm7 | Dm7 | Gm9 | Gm9 | Cm9 | F13 | Bbmaj9 | Bbmaj9
lead d5 _ _ | f _ c | d _ _ | bb4 _ _ | g _ bb | d5 _ f | c _ _ | . . . | f _ _ | a _ e | f _ _ | d _ bb4 | c5 _ eb | g _ d | f _ _ | . . .
gtr !1.2.3.4.3.2.
bass !1__...... | 5__...... | 1__...... | 5_____a__
r !x...o.
alt . | . | . | . . . . d5 f | a _ g _ d _ | . | . | . . . . f5 g | a _ _ _ g f | e _ _ _ c _ | . | . | . | . | . . . . f5 _ | d _ _ _ _ _
[B 16]
ch Ebmaj9 | F/Eb | Dm7 | Gm9 | Cm9 | F13 | Bbmaj9 | Bb9 | Ebmaj9 | Ebm6 | Bb/D | G7b9 | Cm9 | F9sus | Bbmaj9 | F9sus
alt g5 _ _ _ f _ | a _ _ _ c6 _ | a5 _ _ _ f _ | d _ _ _ _ _ | eb _ _ d eb g | f _ _ _ d _ | c _ _ _ _ _ | d _ _ _ f _ | g _ _ _ bb _ | gb _ _ _ eb _ | f _ _ _ d _ | b4 _ d5 _ ab _ | g _ _ f eb d | c _ _ _ eb _ | d _ _ _ _ _ | . . . . . .
lead . | . . f5 | . . . | . bb4 d5 | . . . | . . a4 | . d5 f | ab _ . | . . . | . . c6 | bb5 _ . | . . . | . . . | . . a4 | . bb4 d5 | a5 _ _
pad !x_____
gtr !1.2.3.4.3.2.
bass !1__...... | 1_____a__
r !x...o.
> I / A:-alt B A I:-r

song graves 58 room=3.8/.5 echo=1 rest=34 times=2 loud=-19 gain=3.432
track org glass v=.32 at=60
track str strings v=.26 at=58 pan=-.2
track box celesta v=.39 pan=.15
track cel cello v=.40 pan=-.1
track bass sub v=.44
track g glitch_ v=.09 pan=.6
[A 8]
ch Am9 | Fmaj9 | C/E | G6 | Dm9 | Am9 | Bm7b5 | E7sus E7
box c5 _ _ e b4 _ _ _ | a _ _ c5 g4 _ _ _ | e _ _ g d _ e _ | b _ _ _ _ _ . . | f _ _ a e _ _ _ | c5 _ _ e b4 _ _ _ | d5 _ _ f a4 _ b _ | a _ _ _ g# _ _ _
org !x___
bass !1___
g !.............x.. | ................
[B 8]
ch Fmaj9 | G6 | Em7 | Am9 | Dm9 | E7b9 | Am9 | Am9
cel c4 _ _ d | e _ d b3 | d4 _ _ b3 | c4 _ _ _ | f _ _ e | d _ b3 g# | a _ _ _ | _ _ . .
box . . . . . . a5 _ | b _ _ _ g _ _ _ | . . . . . . g5 _ | e _ _ _ _ _ _ _ | . . . . a5 _ c6 _ | b5 _ _ _ g# _ _ _ | . . e5 _ a _ b _ | e6 _ _ _ _ _ _ _
str !x___
org !x___
bass !1___
> A B A:-g B:-cel

song farm 112 swing=60 room=1.3 echo=.75 gain=1.307
track bnj banjo v=.82 pan=-.25
track lead reed v=.64 pan=.12
track fid erhu v=.64 pan=-.05
track gtr guitar v=.50 at=60 pan=.3
track bass upright v=.63
track k kickm v=.78
track s brush v=.32
track w wood v=.15 pan=.35
[I 4]
ch C | F | C | G7
bnj [c5 e] [g e] [c5 g4] [c5 e] | [c5 f] [a f] [c5 a4] [c5 f] | [c5 e] [g e] [c5 g4] [c5 e] | [d f] [g f] [d b4] [d5 g]
bass !1.5.
w !..x...xx
[A 8]
ch C | C | F | C | Am | D7 | G7 | G7
lead g5 _ e g a g e c | d _ e _ c _ . . | f _ a f c _ a4 c5 | e _ _ _ . . g a | c6 _ a5 c6 b a e _ | f# _ a _ d _ _ _ | g _ f d b4 _ d5 f | g _ _ _ . . . .
bnj [c5 e g e] [c5 g4 c5 e] [g e c5 g4] [c5 e g e] | % | [c5 f a f] [c5 a4 c5 f] [a f c5 a4] [c5 f a f] | [c5 e g e] [c5 g4 c5 e] [g e c5 g4] [c5 e g e] | [c5 e a e] [c5 a4 c5 e] [a e c5 a4] [c5 e a e] | [c5 f# a f#] [d a4 d5 f#] [a f# d a4] [d5 f# a f#] | [b4 f5 g f] [d b4 d5 f] [g f d b4] [d5 f g f] | [b4 f5 g f] [d b4 d5 f] g f
gtr !.x.x
bass !1.5. | 1.5. | 1.5. | 1.51 | 1.5. | 1.5. | 1.5. | 157a
k !x.x.
s !.x.x
[B 8]
ch F | C/E | G7 | C C7 | F | F#dim7 | C/G A7 | D7 G7
fid a5 _ _ g f _ e f | g _ _ e c _ _ _ | d _ e f g _ b _ | c6 _ _ _ bb5 _ _ _ | a _ _ g f _ a _ | c6 _ _ a5 eb _ _ _ | e _ g _ c#6 _ _ _ | d _ a5 _ b _ g _
gtr !.x.x
bass !1.5. | 1.5. | 1.5. | 1.1a | 1.5. | 1.5. | 1.1a | 1.1a
k !x.x.
s !.x.x
w !..x...xx
> I / A B A:-lead B A I
`
