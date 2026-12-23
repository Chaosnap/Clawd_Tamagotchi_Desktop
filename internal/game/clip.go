package game

import (
	"strconv"
	"strings"
)

// A Clip is an action: a row of poses. They are written as text (see clips): keys divided by "|", each with its length in ticks (1/60 s)
// and what changes against the key before: numbers (x y bx by w h tilt turn fx fy low tx ty ta), legs l=, hands r= (right) a= (left)
// h= (both), eyes= mouth= sign= tool=. "0" goes back to standing, ">" moves during the whole key instead of its first ticks,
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

var handAt = map[string]Arm{
	"side": {0, 0, false}, "up": {0, -13, false}, "high": {-3, -23, false}, "top": {-13, -25, false}, "out": {6, -3, false}, "reach": {7, -9, false}, "low": {2, 9, false}, "down": {-1, 6, false},
	"wave1": {6, -15, false}, "wave2": {-2, -19, false}, "back": {-4, 3, false}, "far": {11, -1, false}, "fly": {9, -7, false}, "flap": {8, 4, false},
	"front": {-11, 4, true}, "belly": {-15, 5, true}, "chin": {-14, 1, true}, "mouth": {-16, 0, true}, "eyes": {-9, -6, true}, "cheek": {-7, 1, true}, "hip": {-3, 7, true}, "clap": {-18, -1, true}, "clap0": {-12, -1, true},
	"hug": {-13, 2, true}, "hold": {-2, 3, true}, "hold2": {-2, -3, true}, "salute": {-7, -9, true}, "keys": {-10, 7, true}, "keys2": {-13, 5, true}, "heart": {-13, -21, true}, "brow": {-14, -8, true}, "ear": {-1, -9, true}, "swing": {2, -12, true}, "swing2": {5, 7, true},
	"lap": {-9, 8, true}, "book": {-13, 4, true}, "pray": {-17, 2, true}, "point": {9, -4, true}, "point2": {-1, -15, true}, "face": {-18, -5, true}, "stir1": {-8, 2, true}, "stir2": {-14, 4, true}, "strum1": {-15, 1, true}, "strum2": {-14, 6, true}, "neck": {3, -5, true},
}

var legsAt = map[string][4]Leg{
	"stand": {}, "w0": {{2, 3}, {-1, 0}, {2, 3}, {-1, 0}}, "w1": {{3, 0}, {-2, 0}, {3, 0}, {-2, 0}}, "w2": {{-1, 0}, {2, 3}, {-1, 0}, {2, 3}}, "w3": {{-2, 0}, {3, 0}, {-2, 0}, {3, 0}},
	"r0": {{5, 4}, {-3, 1}, {5, 4}, {-3, 1}}, "r1": {{4, 0}, {-5, 4}, {4, 0}, {-5, 4}}, "r2": {{-3, 1}, {5, 4}, {-3, 1}, {5, 4}}, "r3": {{-5, 4}, {4, 0}, {-5, 4}, {4, 0}},
	"wide": {{-5, 0}, {-2, 0}, {2, 0}, {5, 0}}, "in": {{4, 0}, {1, 0}, {-1, 0}, {-4, 0}}, "sit": {{-6, 0}, {-3, 0}, {3, 0}, {6, 0}}, "up1": {{0, 4}, {0, 0}, {0, 0}, {0, 0}}, "up4": {{0, 0}, {0, 0}, {0, 0}, {1, 4}},
	"kick": {{0, 0}, {0, 0}, {0, 0}, {8, 6}}, "kickl": {{-8, 6}, {0, 0}, {0, 0}, {0, 0}}, "air": {{-3, 2}, {-1, 1}, {1, 1}, {3, 2}}, "air2": {{2, 3}, {1, 2}, {-1, 2}, {-2, 3}}, "s1": {{-3, 0}, {-3, 0}, {-3, 0}, {-3, 0}}, "s2": {{3, 0}, {3, 0}, {3, 0}, {3, 0}},
	"dang0": {{-1, 3}, {1, 3}, {-1, 3}, {1, 3}}, "dang1": {{1, 3}, {-1, 3}, {1, 3}, {-1, 3}}, "x": {{6, 0}, {0, 0}, {0, 0}, {-6, 0}}, "d1": {{0, 3}, {0, 0}, {0, 3}, {0, 0}}, "d2": {{0, 0}, {0, 3}, {0, 0}, {0, 3}},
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
		Clips[name] = makeClip(name, src, loop)
	}
}
