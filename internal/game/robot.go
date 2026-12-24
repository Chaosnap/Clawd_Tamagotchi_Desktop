package game

import (
	"fmt"
	"io"
	"slices"
	"time"
)

// Life is what a look at his days without the player found out.
type Life struct {
	Ideas  map[string]int // how often he had an idea
	Places map[string]int // seconds that he was somewhere
	Longest,
	Idle int // seconds: the longest idea, and the time in which he only stood about
	Low [3]int // the lowest that his needs came to
}

// Watch lets him live by himself for some seconds, 60 of which are an hour of his own time, and writes down what he does.
func Watch(out io.Writer, season Season, min int, q Weather, seconds int) *Life {
	g := Blank(time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC))
	w := stageWorld(g, season, 3, min, q)
	w.Stay = false
	for id, f := range w.Friends {
		f.Met = id != "null"
	}
	for _, k := range []string{"guitar", "kite", "skateboard", "bubblewand"} {
		w.Tools[k] = 1
	}
	w.Wear = LookOf("farmer").Outfit
	f := fieldSizes[0]
	for i, c := range []string{"radish", "carrot", "potato", "strawberry"} {
		p := w.dig("land", f[0]+i, f[1])
		p.Crop, p.Gene, p.Wet = c, [3]int{1, 1, 1}, 200
	}
	w.newAnimal("chicken", 2)
	w.newAnimal("sheep", 1)
	g.Swap(&play{})
	l := &Life{Ideas: map[string]int{}, Places: map[string]int{}, Low: [3]int{1000, 1000, 1000}}
	was, since, at := "", 0, 0
	write := func(key string) {
		if was != "" {
			l.Longest = max(l.Longest, (g.T-since)/60)
		}
		if key != "" {
			l.Ideas[key]++
			fmt.Fprintf(out, "%s  %-12s %-10s food %4d rest %4d fun %4d\n", clockText(w.Clock.Min()), key, w.here.ID, w.Food, w.Rest, w.Fun)
		}
		was, since = key, g.T
	}
	for range seconds * 60 {
		g.idle(1)
		if n := w.mind.n; n != at {
			at = n
			write(w.mind.plan)
		} else if w.mind.plan == "" && was != "" {
			write("")
		}
		if g.T%60 == 0 {
			l.Places[w.here.ID]++
			l.Idle += b2i(w.mind.plan == "")
			l.Low = [3]int{min2(l.Low[0], w.Food), min2(l.Low[1], w.Rest), min2(l.Low[2], w.Fun)}
		}
	}
	keys := []string{}
	for k := range l.Ideas {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if n := l.Ideas[b] - l.Ideas[a]; n != 0 {
			return n
		}
		if a < b {
			return -1
		}
		return 1
	})
	for _, k := range keys {
		fmt.Fprintf(out, "%d %s, ", l.Ideas[k], k)
	}
	fmt.Fprintf(out, "\nplaces %v\nlongest %d s, idle %d s of %d, lowest %v, bag %d kinds, %d coins\n\n", l.Places, l.Longest, l.Idle, seconds, l.Low, len(w.Bag), w.Coins)
	w.leave()
	return l
}
