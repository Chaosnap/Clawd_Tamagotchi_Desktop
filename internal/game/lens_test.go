package game

import (
	"encoding/json"
	"testing"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The camera opens, takes what it shows, and lets him go again.
func TestLens(t *testing.T) {
	g, w := playing(t)
	g.Blind = false
	l := g.aim()
	if l == nil {
		t.Fatal("the camera does not open")
	}
	for i := range lensShapes {
		g.press(K1 + Btn(i))
		if l.shape != i {
			t.Errorf("shape %d is not chosen", i)
		}
	}
	g.press(K1)
	for range lensTabs {
		g.press(KC)
		g.press(KNext)
		g.press(KNext)
		if l.held > 0 {
			g.press(KA)
		}
	}
	if len(l.stick) != 1 {
		t.Errorf("%d stickers instead of one", len(l.stick))
	}
	g.press(KA)
	if len(w.Album) != 1 || len(g.Shots) != 1 {
		t.Fatalf("%d photographs in the album, %d to be written", len(w.Album), len(g.Shots))
	}
	name := w.Album[0]
	s, p := w.Snaps[name], g.Shots[0].Pic
	if s == nil || s.X != p.W || s.Y != p.H || p.W != lensShapes[l.shape].W || s.Note == "" || !s.has("me") {
		t.Fatalf("what is known about it: %+v, %d x %d", s, p.W, p.H)
	}
	n := map[uint32]bool{}
	for _, v := range p.P {
		n[v] = true
	}
	if len(n) < 200 {
		t.Errorf("only %d colours on it", len(n))
	}
	g.press(KB) // the drawer
	g.press(KB)
	g.wait(10)
	if _, ok := g.Top().(*play); !ok || w.hero.busy() || w.hero.mug[0] != "" || w.camTo != nil {
		t.Error("he does not come back from the camera")
	}
	b, err := json.Marshal(w)
	if err != nil {
		t.Fatal(err)
	}
	var o World
	if err = json.Unmarshal(b, &o); err != nil || o.Snaps[name] == nil || o.Snaps[name].Note != s.Note {
		t.Error("the album is not kept", err)
	}
	if f := pieceOf("photo:0:" + name); f == nil || f.On != "wall" || w.hung(f.ID, 54, 36) == nil {
		t.Error("it cannot be hung on a wall")
	}
}

// Wherever he stands, the picture stays on the screen, at every size.
func TestLensReach(t *testing.T) {
	g, w := playing(t)
	g.Blind = false
	for id, p := range w.places {
		at := p.Spots["in"]
		if p == w.land {
			at = p.Spots["plaza"]
		}
		x, y := p.Near(at[0], at[1], 14)
		w.goTo(id, x, y, Front)
		g.wait(2)
		l := g.aim()
		if l == nil {
			t.Errorf("%s: the camera does not open", id)
			continue
		}
		for zoom := 1; zoom < 4; zoom++ {
			for shape := range lensShapes {
				for _, q := range [][2]int{{0, 0}, {p.W, p.H}, {p.W / 2, p.H / 2}} {
					l.zoom, l.shape, l.x, l.y = zoom, shape, q[0]<<8, q[1]<<8
					g.wait(1)
					if l.fx < 8 || l.fx+l.fw > W-8 || l.ox < 0 || l.oy < 0 || l.ox+W/zoom > W || l.oy+H/zoom > H {
						t.Fatalf("%s, zoom %d, shape %d: the picture is at %d, %d wide", id, zoom, shape, l.fx, l.fw)
					}
				}
			}
		}
		g.press(KMenu)
		g.wait(8)
	}
}

// Every colour, frame and sticker can be put on a picture, and every line fits below it.
func TestDarkroom(t *testing.T) {
	g, w := playing(t)
	l := newLens(w)
	l.fw = 304
	for i := range tones {
		c := px.NewCanvas(304, lensH)
		for k := range c.P {
			c.P[k] = uint32(k * 7919)
		}
		l.tone, l.edge = i, i%len(edges)
		l.stick = []sticker{{stickerNames[i%len(stickerNames)], 100, 100, 4}}
		l.develop(g, c, 0, 0)
	}
	for _, e := range []bool{false, true} {
		SetEnglish(e)
		for i := range edges {
			if g.edgeThumb(i) == nil {
				t.Errorf("no picture of frame %d", i)
			}
		}
		for _, m := range motifs {
			for k := range 6 {
				w.Photos = k
				s := w.noteFor(&Snap{Where: pick("Living room", "客厅"), Tags: []string{m.Tag, "me", "friend"}[:1+2*b2i(m.Tag == "crowd" || m.Tag == "friend")], Who: []string{"pagu", "moss", "pip", "pet:cat:Mochi"}, Day: k})
				if s == "" || len(px.Text12.Wrap(s, 264)) > 3 {
					t.Errorf("%s: %q", m.Tag, s)
				}
			}
		}
	}
	SetEnglish(false)
	for _, s := range stickerNames {
		if s[1] == '_' && !px.Has(s) {
			t.Errorf("no picture of the sticker %s", s)
		}
	}
	if len(lensFaces) < 20 || len(lensPoses) < 30 || len(stickerNames) < 45 {
		t.Errorf("%d faces, %d poses, %d stickers", len(lensFaces), len(lensPoses), len(stickerNames))
	}
	for _, f := range lensFaces[1:] {
		if f.Eyes == "" || f.Mouth == "" {
			t.Errorf("the face %s is not complete", f.Name.En)
		}
	}
	was := w.theme()
	for range 6 - w.Clock.Day()%7 {
		w.Clock.Civ += 1440
		if w.theme() != was {
			t.Error("the theme changes within the week")
		}
	}
}
