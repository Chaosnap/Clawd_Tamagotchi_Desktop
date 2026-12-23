package game

import (
	"testing"
	"time"
)

// Every room and every sight can be built and entered.
func TestPlaces(t *testing.T) {
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, 700, Sunny)
	for id, p := range w.places {
		if id == "land" {
			continue
		}
		at, ok := p.Spots["in"]
		if !ok || !p.Free(at[0], at[1], 14) {
			t.Errorf("%s: nobody can come in at %v", id, at)
		}
		if p.House != nil && id != "greenhouse" {
			for x := at[0]; x < p.House.Cells[0].X+p.House.Cells[0].W-10; x += 4 {
				if !p.Free(x, at[1], 14) {
					t.Errorf("%s: the way is blocked at %d", id, x)
					break
				}
			}
		}
	}
	h := w.places["home"]
	in := h.Spots["in"]
	for _, c := range h.House.Cells {
		if way := h.Way(in[0], in[1], c.X+c.W/2, c.Floorline()+16); way == nil {
			t.Errorf("no way to %s", c.ID)
		} else if l := way[len(way)-1]; dist(l[0]-c.X-c.W/2, l[1]-c.Floorline()-16) > 20 {
			t.Errorf("the way to %s ends at %v", c.ID, l)
		}
	}
	for _, n := range []string{"home", "garden", "farm", "plaza", "glade", "owl", "camp", "lookout", "spring", "pier", "beach", "station", "windmill"} {
		a, b := w.land.Spots["home"], w.land.Spots[n]
		way := w.land.Way(a[0], a[1], b[0], b[1])
		if n != "home" && (way == nil || dist(way[len(way)-1][0]-b[0], way[len(way)-1][1]-b[1]) > 24) {
			t.Errorf("no way from home to %s: %v", n, way)
		}
	}
}

func benchmark(b *testing.B, place, spot string, dx, dy, min int, q Weather) {
	g := Blank(time.Unix(1e9, 0))
	w := stageWorld(g, 1, 3, min, q)
	p := w.places[place]
	at := p.Spots[spot]
	x, y := p.Near(at[0]+dx, at[1]+dy, 14)
	w.hero.put(p, x, y)
	w.here, w.camX, w.camY = p, x, y-20
	w.hero.tick(w)
	w.paint(g.C)
	for b.Loop() {
		w.T++
		w.paint(g.C)
	}
}

func BenchmarkForest(b *testing.B)  { benchmark(b, "land", "owl", 0, 0, 480, Sunny) }
func BenchmarkPlaza(b *testing.B)   { benchmark(b, "land", "plaza", 0, 0, 1300, Rain) }
func BenchmarkLiving(b *testing.B)  { benchmark(b, "home", "in", 60, 0, 1260, Sunny) }
func BenchmarkBedroom(b *testing.B) { benchmark(b, "home", "in", 60, -88, 600, Sunny) }
func BenchmarkLake(b *testing.B)    { benchmark(b, "lake", "in", 120, 0, 1100, Sunny) }
func BenchmarkPeak(b *testing.B)    { benchmark(b, "peak", "in", 80, 0, 1380, Sunny) }
