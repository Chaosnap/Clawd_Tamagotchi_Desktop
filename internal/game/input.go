package game

import "time"

// Btn is a button of the game; keyboard and gamepad are translated by the window.
type Btn uint8

// The buttons.
const (
	KUp Btn = iota
	KDown
	KLeft
	KRight
	KA    // use, talk, confirm
	KB    // back
	KMenu // the little computer
	KBag
	KMap
	KRun
	KPrev // the page before, the page after
	KNext
	KZ // the tab before, the tab after
	KC
	KTool // use what he holds
	K1
	K2
	K3
	K4
	K5
	K6
	K7
	K8
	K9
	KMute
	KErase
	KEnter
	KPeek  // shows the instruments for a moment
	KWatch // lets him live by himself at once
	keys
)

// KNone is no key at all.
const KNone Btn = 255

// Input is what came in since the last tick.
type Input struct {
	Held, Hit  uint32
	MX, MY     int // the mouse on the canvas of 640 x 360
	MIn        bool
	MMoved     bool
	MHeld      uint8 // 1 left, 2 right
	MHit, MLet uint8
	Wheel      int
	Text       string
	Now        time.Time
	Pad        bool // the gamepad was used last
	rep        [keys]int
	any        int // ticks since anything was touched
}

// Is tells whether a button is down.
func (i *Input) Is(k Btn) bool { return i.Held>>k&1 != 0 }

// Press tells whether it was just pressed.
func (i *Input) Press(k Btn) bool { return i.Hit>>k&1 != 0 }

// Rep is Press that repeats while the button is held.
func (i *Input) Rep(k Btn) bool { n := i.rep[k]; return n == 1 || n > 22 && n%5 == 0 }

func (i *Input) tick(old *Input) {
	i.rep, i.any = old.rep, old.any+1
	for k := range i.rep {
		if i.Held>>k&1 != 0 || i.Hit>>k&1 != 0 {
			i.rep[k]++
		} else {
			i.rep[k] = 0
		}
	}
	if (i.Held|i.Hit)&^looks != 0 || i.MHeld != 0 || i.MHit != 0 || i.Wheel != 0 || i.Text != "" {
		i.any = 0
	}
}

const looks = 1<<KPeek | 1<<KMute // whoever only looks does not steer

// fresh tells whether something was touched just now; what is still being held from before does not count.
func (i *Input) fresh() bool { return i.Hit&^looks != 0 || i.MHit != 0 || i.Wheel != 0 || i.Text != "" }

// Dir gives the direction of the arrows, -1..1 each.
func (i *Input) Dir() (dx, dy int) {
	if i.Is(KLeft) {
		dx--
	}
	if i.Is(KRight) {
		dx++
	}
	if i.Is(KUp) {
		dy--
	}
	if i.Is(KDown) {
		dy++
	}
	return
}

func (i *Input) in(x, y, w, h int) bool {
	return i.MIn && i.MX >= x && i.MY >= y && i.MX < x+w && i.MY < y+h
}
