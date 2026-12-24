package game

import (
	"strconv"
	"strings"
)

// A Clip is an action: a row of poses. They are written as text (see clips): keys divided by "|", each with its length in ticks (1/60 s)
// and what changes against the key before: numbers (x y bx by w h tilt turn fx fy low tx ty ta), legs l=, hands r= (right) a= (left)
// h= (both), eyes= mouth= sign= tool=. Lengths are pixels of the world, 256 is a whole turn, tilt counts steps. "0" goes back to standing, ">" moves during the whole key instead of its first ticks,
// "~name" makes a sound, "!name" sets things flying.
type Clip struct {
	Name string
	Loop bool
	Keys []Key
	Len  int
}

// Key is one pose of a clip.
type Key struct {
	Pose
	N      int
	Slow   bool
	Sounds []string
	Fly    []string
}

// handAt: how far the block of the hand is from hanging at the side. The body is 16 wide and begins 8 to the left of the hand.
var handAt = map[string]Arm{
	"side": {0, 0, false}, "up": {0, -4, false}, "high": {-5, -8, false}, "top": {-7, -8, false}, "out": {2, -1, false}, "reach": {4, -3, false}, "far": {5, 0, false}, "low": {0, 3, false}, "down": {-1, 3, false},
	"wave1": {1, -6, false}, "wave2": {-2, -8, false}, "back": {-2, 1, false}, "fly": {3, -4, false}, "flap": {3, 2, false}, "point": {5, -2, false}, "point2": {0, -7, false},
	"front": {-6, 2, true}, "belly": {-8, 3, true}, "chin": {-7, 1, true}, "mouth": {-8, 0, true}, "eyes": {-5, -3, true}, "cheek": {-4, 0, true}, "hip": {-2, 3, true}, "clap": {-8, -1, true}, "clap0": {-6, 0, true},
	"hug": {-6, 1, true}, "hold": {-1, 1, true}, "hold2": {-1, -2, true}, "salute": {-3, -5, true}, "keys": {-5, 4, true}, "keys2": {-6, 3, true}, "heart": {-6, -9, true}, "brow": {-6, -5, true}, "ear": {-1, -4, true},
	"swing": {1, -6, true}, "swing2": {3, 3, true}, "lap": {-5, 4, true}, "book": {-4, 3, true}, "pad": {-4, 4, true}, "pray": {-8, 1, true}, "face": {-6, -3, true}, "stir1": {-4, 1, true}, "stir2": {-7, 2, true},
	"strum1": {-7, 0, true}, "strum2": {-7, 3, true}, "neck": {2, -2, true},
}

// legsAt: the feet, written for walking to the right.
var legsAt = map[string][4]Leg{
	"stand": {}, "w0": {{1, 1}, {0, 0}, {1, 1}, {0, 0}}, "w1": {{1, 0}, {-1, 0}, {1, 0}, {-1, 0}}, "w2": {{0, 0}, {1, 1}, {0, 0}, {1, 1}}, "w3": {{-1, 0}, {1, 0}, {-1, 0}, {1, 0}},
	"r0": {{2, 2}, {-1, 0}, {2, 2}, {-1, 0}}, "r1": {{2, 0}, {-2, 1}, {2, 0}, {-2, 1}}, "r2": {{-1, 0}, {2, 2}, {-1, 0}, {2, 2}}, "r3": {{-2, 1}, {2, 0}, {-2, 1}, {2, 0}},
	"wide": {{-2, 0}, {-1, 0}, {1, 0}, {2, 0}}, "in": {{2, 0}, {1, 0}, {-1, 0}, {-2, 0}}, "sit": {{-3, 0}, {-1, 0}, {1, 0}, {3, 0}}, "up1": {{0, 2}, {}, {}, {}}, "up4": {{}, {}, {}, {0, 2}},
	"kick": {{}, {}, {}, {4, 3}}, "kickl": {{-4, 3}, {}, {}, {}}, "air": {{-1, 1}, {}, {}, {1, 1}}, "air2": {{1, 1}, {0, 1}, {0, 1}, {-1, 1}}, "s1": {{-1, 0}, {-1, 0}, {-1, 0}, {-1, 0}}, "s2": {{1, 0}, {1, 0}, {1, 0}, {1, 0}},
	"dang0": {{0, 1}, {1, 1}, {0, 1}, {1, 1}}, "dang1": {{1, 1}, {0, 1}, {1, 1}, {0, 1}}, "x": {{3, 0}, {}, {}, {-3, 0}}, "fore": {{-2, 0}, {-1, 0}, {1, 0}, {2, 0}}, "tuck": {{0, 3}, {0, 3}, {0, 3}, {0, 3}}, "d1": {{0, 1}, {}, {0, 1}, {}}, "d2": {{}, {0, 1}, {}, {0, 1}},
}

func makeClip(name, src string, loop bool) *Clip {
	c := &Clip{Name: name, Loop: loop}
	var p Pose
	for _, part := range strings.Split(src, "|") {
		f := strings.Fields(part)
		k := Key{}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			panic("clip " + name + ": " + part)
		}
		k.N = n
		for _, w := range f[1:] {
			switch {
			case w == "0":
				p = Pose{}
				continue
			case w == ">":
				k.Slow = true
				continue
			case w == "back":
				p.Back = true
				continue
			case w[0] == '~':
				k.Sounds = append(k.Sounds, w[1:])
				continue
			case w[0] == '!':
				k.Fly = append(k.Fly, w[1:])
				continue
			}
			key, v, ok := strings.Cut(w, "=")
			if !ok { // like y-8 or fx3
				i := strings.IndexAny(w, "-0123456789")
				if i < 1 {
					panic("clip " + name + ": " + w)
				}
				key, v = w[:i], w[i:]
			}
			num, _ := strconv.Atoi(v)
			hand := func() Arm {
				a, ok := handAt[v]
				if !ok {
					panic("clip " + name + ": no hand " + v)
				}
				return a
			}
			switch key {
			case "x":
				p.X = num
			case "y":
				p.Y = num
			case "bx":
				p.BX = num
			case "by":
				p.BY = num
			case "w":
				p.W = num
			case "h":
				if _, err := strconv.Atoi(v); err == nil {
					p.H = num
				} else {
					p.RH = hand()
					p.LH = p.RH
				}
			case "tilt":
				p.Tilt = num
			case "turn":
				p.Turn = num
			case "fx":
				p.FX = num
			case "fy":
				p.FY = num
			case "low":
				p.Low = num
			case "tx":
				p.TX = num
			case "ty":
				p.TY = num
			case "ta":
				p.TTurn = num
			case "l":
				l, ok := legsAt[v]
				if !ok {
					panic("clip " + name + ": no legs " + v)
				}
				p.L = l
			case "r":
				p.RH = hand()
			case "a":
				p.LH = hand()
			case "eyes":
				p.Eyes = v
			case "mouth":
				p.Mouth = v
			case "sign":
				p.Sign = v
			case "tool":
				p.Tool = v
			default:
				panic("clip " + name + ": " + w)
			}
		}
		k.Pose = p
		c.Keys = append(c.Keys, k)
		c.Len += n
	}
	return c
}

// key finds the key at a time and how far it has gone.
func (c *Clip) key(t int) (i, in int) {
	if c.Loop {
		t %= c.Len
	} else if t >= c.Len {
		return len(c.Keys) - 1, c.Keys[len(c.Keys)-1].N
	}
	for i = range c.Keys {
		if t < c.Keys[i].N {
			return i, t
		}
		t -= c.Keys[i].N
	}
	return
}

// At gives the pose at a time; from is the pose before the clip began.
func (c *Clip) At(t int, from *Pose) Pose {
	i, in := c.key(t)
	k := &c.Keys[i]
	last := from
	if i > 0 {
		last = &c.Keys[i-1].Pose
	} else if c.Loop && t >= c.Len {
		last = &c.Keys[len(c.Keys)-1].Pose
	}
	if last == nil {
		last = &k.Pose
	}
	n := min(k.N, 5)
	if k.Slow {
		n = k.N
	}
	return eased(last, &k.Pose, in+1, n)
}

// Clips by name.
var Clips = map[string]*Clip{}

func init() {
	for _, l := range strings.Split(strings.TrimSpace(clipSource), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		name, src, _ := strings.Cut(l, ":")
		loop := strings.HasSuffix(name, "*")
		name = strings.TrimSuffix(name, "*")
		if Clips[name] != nil {
			panic("two clips " + name)
		}
		c := makeClip(name, src, loop)
		Clips[name], handedness[c] = c, c.handed()
	}
}
