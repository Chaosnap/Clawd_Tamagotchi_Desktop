package px

import "testing"

// In English the quotes are narrow and the three dots stand on the line.
func TestLatin(t *testing.T) {
	defer func(o bool) { Latin = o }(Latin)
	for _, f := range []*Font{Text12, Text10} {
		Latin = false
		wide := f.Width("“so”")
		Latin = true
		if a, b := f.Width("“so”"), f.Width("\"so\""); a != b || a >= wide {
			t.Errorf("size %d: quotes are %d wide, plain ones %d, chinese ones %d", f.Size, a, b, wide)
		}
		if g := f.glyph('…'); g.top != g.h {
			t.Errorf("size %d: three dots stand %d over the line", f.Size, g.top-g.h)
		}
	}
}
