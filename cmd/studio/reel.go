package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game"
	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// reel goes through the show of the folder demo without a window. It writes sheets of small pictures, one every one and a half seconds
// and more of them wherever one picture turns into another; the words with their times; and which ticks took too long.
func reel(dir string, abroad bool) {
	const every, turning = 90, 6
	type long struct {
		ms float64
		at string
	}
	var (
		shots, turns []*px.Canvas
		name         string
		page, passes int
		slow         []long
		took         []float64
		pace         []string
		last         = time.Now()
	)
	stamp := func(t int) string { return fmt.Sprintf("%d:%02d.%02d", t/3600, t/60%60, t%60*100/60) }
	flush := func() {
		if len(shots) > 0 {
			save(dir, fmt.Sprintf("%02d_%s", page, name), board(shots, 4), 1)
			shots = nil
			page++
		}
	}
	rest := func() { // how fast this chapter is drawn as a rule
		if n := len(took); n > 0 {
			slices.Sort(took)
			pace = append(pace, fmt.Sprintf("%-10s half of the ticks below %5.1f ms, 95%% below %5.1f ms", name, took[n/2], took[n*95/100]))
			took = took[:0]
		}
	}
	log, miss := game.Reel(nil, false, abroad, func(g *game.Game, chapter string, t int) {
		ms := float64(time.Since(last).Microseconds()) / 1000
		if ms > 14 {
			slow = append(slow, long{ms, chapter + " " + stamp(t)})
		}
		took = append(took, ms)
		if chapter != name {
			flush()
			rest()
			name = chapter
		}
		if t%every == every-1 {
			if shots = append(shots, smaller(g.C, 2)); len(shots) == 24 {
				flush()
			}
		}
		if g.Passing() && t%turning == 0 && !abroad {
			if turns = append(turns, smaller(g.C, 3)); len(turns) == 48 {
				save(dir, fmt.Sprintf("turns_%d", passes), board(turns, 6), 1)
				turns = nil
				passes++
			}
		}
		last = time.Now()
	})
	flush()
	rest()
	if len(turns) > 0 {
		save(dir, fmt.Sprintf("turns_%d", passes), board(turns, 6), 1)
	}
	if err := os.WriteFile(filepath.Join(dir, "words.txt"), []byte(strings.Join(log, "\n")+"\n"), 0o644); err != nil {
		panic(err)
	}
	if len(log) > 0 {
		fmt.Println("length", log[len(log)-1])
	}
	slices.SortFunc(slow, func(a, b long) int { return int(b.ms*100 - a.ms*100) })
	fmt.Println(len(slow), "ticks took longer than 14 ms")
	for _, l := range slow[:min(12, len(slow))] {
		fmt.Printf("%7.1f ms  %s\n", l.ms, l.at)
	}
	fmt.Println(strings.Join(pace, "\n"))
	for _, m := range miss {
		fmt.Println("MISSED", m)
	}
	if len(miss) > 0 {
		os.Exit(1)
	}
}

// smaller makes one pixel of n x n.
func smaller(c *px.Canvas, n int) *px.Canvas {
	o := px.NewCanvas(c.W/n, c.H/n)
	for y := range o.H {
		for x := range o.W {
			var r, g, b uint32
			for j := range n {
				for _, v := range c.P[(y*n+j)*c.W+x*n:][:n] {
					r, g, b = r+v&255, g+v>>8&255, b+v>>16&255
				}
			}
			k := uint32(n * n)
			o.P[y*o.W+x] = r/k | g/k<<8 | b/k<<16
		}
	}
	return o
}

// board puts pictures side by side.
func board(l []*px.Canvas, cols int) *px.Canvas {
	w, h := l[0].W+2, l[0].H+2
	o := px.NewCanvas(cols*w, (len(l)+cols-1)/cols*h)
	for i, p := range l {
		for y := range p.H {
			copy(o.P[(i/cols*h+y)*o.W+i%cols*w:], p.P[y*p.W:(y+1)*p.W])
		}
	}
	return o
}
