package desk

import (
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
)

func now() time.Time { return time.Now() }

// keys remembers what was held in the last tick.
type keys struct {
	held   uint32
	mx, my int
	wheel  float64
	rest   int // ticks until the wheel counts again
	pad    bool
	pads   []ebiten.GamepadID
	chars  []rune
}

var board = []struct {
	b game.Btn
	k []ebiten.Key
}{
	{game.KUp, []ebiten.Key{ebiten.KeyW, ebiten.KeyArrowUp}}, {game.KDown, []ebiten.Key{ebiten.KeyS, ebiten.KeyArrowDown}},
	{game.KLeft, []ebiten.Key{ebiten.KeyA, ebiten.KeyArrowLeft}}, {game.KRight, []ebiten.Key{ebiten.KeyD, ebiten.KeyArrowRight}},
	{game.KA, []ebiten.Key{ebiten.KeyE, ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyNumpadEnter}}, {game.KB, []ebiten.Key{ebiten.KeyX, ebiten.KeyBackspace}},
	{game.KMenu, []ebiten.Key{ebiten.KeyEscape}}, {game.KBag, []ebiten.Key{ebiten.KeyTab, ebiten.KeyI}}, {game.KMap, []ebiten.Key{ebiten.KeyM}},
	{game.KRun, []ebiten.Key{ebiten.KeyShiftLeft, ebiten.KeyShiftRight}}, {game.KPrev, []ebiten.Key{ebiten.KeyQ}}, {game.KNext, []ebiten.Key{ebiten.KeyR}},
	{game.KZ, []ebiten.Key{ebiten.KeyZ}}, {game.KC, []ebiten.Key{ebiten.KeyC}}, {game.KTool, []ebiten.Key{ebiten.KeyF}}, {game.KMute, []ebiten.Key{ebiten.KeyN}},
	{game.K1, []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyNumpad1}}, {game.K2, []ebiten.Key{ebiten.KeyDigit2, ebiten.KeyNumpad2}}, {game.K3, []ebiten.Key{ebiten.KeyDigit3, ebiten.KeyNumpad3}},
	{game.K4, []ebiten.Key{ebiten.KeyDigit4, ebiten.KeyNumpad4}}, {game.K5, []ebiten.Key{ebiten.KeyDigit5, ebiten.KeyNumpad5}}, {game.K6, []ebiten.Key{ebiten.KeyDigit6, ebiten.KeyNumpad6}},
	{game.K7, []ebiten.Key{ebiten.KeyDigit7, ebiten.KeyNumpad7}}, {game.K8, []ebiten.Key{ebiten.KeyDigit8, ebiten.KeyNumpad8}}, {game.K9, []ebiten.Key{ebiten.KeyDigit9, ebiten.KeyNumpad9}},
	{game.KErase, []ebiten.Key{ebiten.KeyDelete}}, {game.KPeek, []ebiten.Key{ebiten.KeyH}}, {game.KWatch, []ebiten.Key{ebiten.KeyV}},
}

// While a name is typed only these count.
var typing = []struct {
	b game.Btn
	k []ebiten.Key
}{
	{game.KErase, []ebiten.Key{ebiten.KeyBackspace, ebiten.KeyDelete}}, {game.KEnter, []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeyEscape, ebiten.KeyTab}},
}

var padKeys = []struct {
	b game.Btn
	p ebiten.StandardGamepadButton
}{
	{game.KA, ebiten.StandardGamepadButtonRightBottom}, {game.KB, ebiten.StandardGamepadButtonRightRight}, {game.KTool, ebiten.StandardGamepadButtonRightLeft}, {game.KBag, ebiten.StandardGamepadButtonRightTop},
	{game.KPrev, ebiten.StandardGamepadButtonFrontTopLeft}, {game.KNext, ebiten.StandardGamepadButtonFrontTopRight}, {game.KZ, ebiten.StandardGamepadButtonFrontBottomLeft}, {game.KC, ebiten.StandardGamepadButtonFrontBottomRight},
	{game.KPeek, ebiten.StandardGamepadButtonLeftStick}, {game.KWatch, ebiten.StandardGamepadButtonRightStick}, {game.KMenu, ebiten.StandardGamepadButtonCenterRight}, {game.KMap, ebiten.StandardGamepadButtonCenterLeft},
	{game.KUp, ebiten.StandardGamepadButtonLeftTop}, {game.KDown, ebiten.StandardGamepadButtonLeftBottom}, {game.KLeft, ebiten.StandardGamepadButtonLeftLeft}, {game.KRight, ebiten.StandardGamepadButtonLeftRight},
}

func command() bool {
	return ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyAlt)
}

// input collects everything that came in since the last tick.
func (w *window) input() *game.Input {
	k, in := &w.keys, &game.Input{Now: now()}
	l := board
	if w.g.Typing() {
		l = typing
		k.chars = ebiten.AppendInputChars(k.chars[:0])
		in.Text = string(k.chars)
	}
	if !command() {
		for _, q := range l {
			for _, key := range q.k {
				if ebiten.IsKeyPressed(key) {
					in.Held |= 1 << q.b
				}
				if inpututil.IsKeyJustPressed(key) {
					in.Hit |= 1 << q.b
				}
			}
		}
	}
	if in.Held != 0 {
		k.pad = false
	}
	held := in.Held
	k.pads = ebiten.AppendGamepadIDs(k.pads[:0])
	for _, id := range k.pads {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		for _, q := range padKeys {
			if ebiten.IsStandardGamepadButtonPressed(id, q.p) {
				held |= 1 << q.b
			}
		}
		x, y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal), ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		for _, q := range []struct {
			on bool
			b  game.Btn
		}{{x < -0.38, game.KLeft}, {x > 0.38, game.KRight}, {y < -0.38, game.KUp}, {y > 0.38, game.KDown}, {math.Hypot(x, y) > 0.94, game.KRun}} {
			if q.on {
				held |= 1 << q.b
			}
		}
	}
	if held != in.Held {
		k.pad = true
	}
	in.Hit |= held &^ k.held
	in.Held, k.held, in.Pad = held, held, k.pad

	cx, cy := ebiten.CursorPosition()
	if !w.set.Mini {
		in.MX, in.MY = int(math.Floor((float64(cx)-w.x)/w.k)), int(math.Floor((float64(cy)-w.y)/w.k))
		in.MIn = in.MX >= 0 && in.MY >= 0 && in.MX < picW && in.MY < picH && ebiten.IsFocused()
		in.MMoved = in.MX != k.mx || in.MY != k.my
		k.mx, k.my = in.MX, in.MY
		for i, b := range []ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight} {
			if ebiten.IsMouseButtonPressed(b) {
				in.MHeld |= 1 << i
			}
			if inpututil.IsMouseButtonJustPressed(b) && in.MIn {
				in.MHit |= 1 << i
			}
			if inpututil.IsMouseButtonJustReleased(b) {
				in.MLet |= 1 << i
			}
		}
	}
	mode := ebiten.CursorModeVisible
	if in.MIn {
		mode = ebiten.CursorModeHidden // the game has an arrow of its own
	}
	if ebiten.CursorMode() != mode {
		ebiten.SetCursorMode(mode)
	}
	_, wy := ebiten.Wheel()
	k.wheel += wy
	if k.rest > 0 {
		k.rest--
	} else if math.Abs(k.wheel) >= 0.8 { // a pad of a laptop sends many small steps
		in.Wheel = 1
		if k.wheel < 0 {
			in.Wheel = -1
		}
		k.wheel, k.rest = 0, 5
	} else if wy == 0 {
		k.wheel = 0
	}
	return in
}

// shortcuts are for the window itself.
func (w *window) shortcuts() {
	g := w.g
	hit := inpututil.IsKeyJustPressed
	if hit(ebiten.KeyF11) || hit(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt) || hit(ebiten.KeyF) && ebiten.IsKeyPressed(ebiten.KeyControl) && ebiten.IsKeyPressed(ebiten.KeyMeta) {
		g.Set.Full = !g.Set.Full
		g.SaveSettings()
	}
	if hit(ebiten.KeyF12) {
		g.Snap()
	}
	if w.set.Mini {
		w.carry()
	}
}

// drag moves the small window, which has no bar.
type drag struct {
	on     bool
	x, y   int // where it was taken
	wx, wy int
	last   int // tick of the last click
}

func (w *window) carry() {
	d := &w.drag
	cx, cy := ebiten.CursorPosition()
	px, py := ebiten.WindowPosition()
	x, y := px+int(float64(cx)/w.dpi), py+int(float64(cy)/w.dpi)
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if w.g.T-d.last < 24 { // twice: large again
			w.g.Set.Mini = false
			w.g.SaveSettings()
			return
		}
		*d = drag{true, x, y, px, py, w.g.T}
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		d.on = false
	}
	if d.on && (x != d.x || y != d.y) {
		ebiten.SetWindowPosition(d.wx+x-d.x, d.wy+y-d.y)
	}
}
