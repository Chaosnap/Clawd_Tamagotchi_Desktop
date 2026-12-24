package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// lost names something that is in a, but no longer in b.
func lost(at string, a, b any) string {
	switch a := a.(type) {
	case map[string]any:
		m, ok := b.(map[string]any)
		if !ok {
			return at
		}
		for k, v := range a {
			if s := lost(at+"."+k, v, m[k]); s != "" {
				return s
			}
		}
		return ""
	case []any:
		l, ok := b.([]any)
		if !ok || len(l) != len(a) {
			return at
		}
		for i, v := range a {
			if s := lost(at+fmt.Sprintf("[%d]", i), v, l[i]); s != "" {
				return s
			}
		}
		return ""
	}
	if a != b {
		return fmt.Sprintf("%s (%v, now %v)", at, a, b)
	}
	return ""
}

// TestOldSaves reads the saves of all versions that were given to players (testdata, see Samples). When this fails, the format has been
// changed in a way that takes something from them: give the new field a new name and leave the old one, or carry it over in readWorld.
func TestOldSaves(t *testing.T) {
	l, _ := filepath.Glob("testdata/*.json")
	for name, b := range Samples() {
		l = append(l, "now-"+name)
		check(t, "now-"+name, b)
	}
	for _, name := range l {
		if b, err := os.ReadFile(name); err == nil {
			check(t, name, b)
		}
	}
	t.Logf("read %s", strings.Join(l, " "))
}

func check(t *testing.T, name string, b []byte) {
	var a struct {
		World    World
		Settings Settings
	}
	to := any(&a)
	lived := strings.Contains(name, "lived")
	if lived {
		to = &a.World
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(to); err != nil {
		t.Errorf("%s cannot be read: %v", name, err)
		return
	}
	var was, is any
	c, _ := json.Marshal(to)
	_, _ = json.Unmarshal(b, &was), json.Unmarshal(c, &is)
	if s := lost("", was, is); s != "" {
		t.Errorf("%s: %s is lost", name, s)
	}
	if !lived {
		return
	}
	g := New(memStore{slotName(1): b}, noSpeaker{}, time.Date(2030, 1, 2, 10, 0, 0, 0, time.UTC))
	w := readWorld(g, 1)
	if w == nil {
		t.Errorf("%s is not a world", name)
		return
	}
	coins, bag, animals := w.Coins, len(w.Bag), len(w.Animals)
	g.enter(w, 1)
	g.Swap(&play{})
	g.wait(5)
	if w.Coins < coins || len(w.Bag) < bag || len(w.Animals) != animals {
		t.Errorf("%s: %d coins, %d kinds in the bag, %d animals became %d, %d, %d", name, coins, bag, animals, w.Coins, len(w.Bag), len(w.Animals))
	}
	for _, q := range apps { // every page opens with it
		if q.Run != nil {
			g.pc = nil
			g.Swap(&play{})
			g.Push(newComputer(g, q.ID))
			g.wait(3)
		}
	}
	w.leave()
}
