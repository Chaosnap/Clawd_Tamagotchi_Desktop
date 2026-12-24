// Command jukebox plays the tunes and sounds of the game into files, so that one can listen to them and look at them.
//
//	jukebox folder            every tune once round, with a picture of its notes and what can be measured
//	jukebox folder home tea   only these
//	jukebox folder -gain      what gain every tune needs to be as loud as the others
//	jukebox folder -mix       how loud every instrument is in it
//	jukebox folder -sounds    every effect, one after the other
//	jukebox folder -air       rain, wind, birds...
//	jukebox folder -jam home  everybody who can play along, with a tune or alone
//	jukebox folder -record    all of it for listening, each in a file of its own (see tools/record.py)
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/snd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("jukebox folder [tunes | -sounds | -air | -jam | -gain | -mix | -record]")
		os.Exit(2)
	}
	dir, l := os.Args[1], os.Args[2:]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	switch {
	case len(l) > 0 && l[0] == "-record":
		record(dir)
		return
	case len(l) > 0 && l[0] == "-sounds":
		effects(dir, l[1:])
		return
	case len(l) > 0 && l[0] == "-air":
		names := snd.AirNames()
		slices.Sort(names)
		for _, n := range names {
			o := snd.TryAir(n, 20)
			wav(filepath.Join(dir, "air_"+n+".wav"), o)
			fmt.Printf("%-10s peak %.2f loud %.1f dB\n", n, peak(o), loud(o))
		}
		return
	case len(l) > 0 && l[0] == "-jam":
		tune := ""
		if len(l) > 1 {
			tune = l[1]
		}
		names := snd.Jams()
		slices.Sort(names)
		for _, n := range names {
			o := snd.TryJam(n, tune, 24)
			wav(filepath.Join(dir, n+".wav"), o)
			fmt.Printf("%-14s peak %.2f loud %.1f dB\n", n, peak(o), snd.Ear(o))
		}
		return
	case len(l) > 0 && l[0] == "-gain":
		l = l[1:]
		if len(l) == 0 {
			l = snd.Songs()
		}
		slices.Sort(l)
		for _, n := range l {
			q := snd.NewStudy(n, 0)
			fmt.Printf("%s %.3f\n", n, float64(q.Gain)*math.Pow(10, float64(q.Want-q.Loud)/20))
		}
		return
	case len(l) > 0 && l[0] == "-mix":
		l = l[1:]
		if len(l) == 0 {
			l = snd.Songs()
			slices.Sort(l)
		}
		for _, n := range l {
			fmt.Println(strings.Join(snd.Mix(n), " |"))
		}
		return
	case len(l) == 0:
		l = snd.Songs()
		slices.Sort(l)
	}
	out := make([]string, len(l))
	var all sync.WaitGroup
	gate := make(chan bool, 7)
	for i, n := range l {
		all.Go(func() {
			gate <- true
			defer func() { <-gate }()
			q := snd.NewStudy(n, 0)
			if q == nil {
				out[i] = "there is no tune " + n
				return
			}
			name := strings.ReplaceAll(n, "@", "_")
			wav(filepath.Join(dir, name+".wav"), q.Samples)
			roll(filepath.Join(dir, name+".png"), q)
			out[i] = fmt.Sprintf("%-16s %3d bars %5.1f s %5d notes  peak %.2f  loud %5.1f dB  low %2.0f%% mid %2.0f%% high %2.0f%%", n, q.Bars, q.Seconds, q.Notes, q.Peak, q.Loud, q.Low*100, q.Mid*100, q.High*100)
			for _, c := range q.Clashes {
				out[i] += "\n    " + c
			}
		})
	}
	all.Wait()
	for _, s := range out {
		fmt.Println(s)
	}
}

func peak(o []float32) (p float32) {
	for _, x := range o {
		p = max(p, x, -x)
	}
	return
}

func loud(o []float32) float64 {
	s := 0.0
	for _, x := range o {
		s += float64(x * x)
	}
	return 10*math.Log10(s/float64(len(o))+1e-12) + 3
}

// record writes what one can listen to without the game: every tune once round and a little farther, every effect and every weather.
func record(dir string) {
	var all sync.WaitGroup
	gate := make(chan bool, 7)
	each := func(sub, before string, l []string, play func(n string) []float32) {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			panic(err)
		}
		for _, n := range l {
			all.Go(func() {
				gate <- true
				defer func() { <-gate }()
				wav(filepath.Join(dir, sub, before+n+".wav"), play(n))
			})
		}
	}
	each("music", "", snd.Songs(), func(n string) []float32 {
		return fade(snd.NewStudy(n, snd.NewStudy(n, 0).Seconds+5).Samples, 5)
	})
	each("sounds", "", snd.Sounds(), func(n string) []float32 {
		o := snd.Try(n, 0)
		return fade(o[:min(len(o), heard(o)+snd.Rate/5)&^1], 0.05)
	})
	each("sounds", "air_", snd.AirNames(), func(n string) []float32 { return fade(snd.TryAir(n, 20), 2) })
	all.Wait()
}

// fade lets the last seconds become silent.
func fade(o []float32, seconds float32) []float32 {
	n := min(int(seconds*snd.Rate)*2, len(o))
	for i := range n {
		o[len(o)-1-i] *= float32(i) / float32(n)
	}
	return o
}

// heard tells where the last sample is that can be heard.
func heard(o []float32) (end int) {
	for i, x := range o {
		if x > 0.004 || x < -0.004 {
			end = i
		}
	}
	return
}

func effects(dir string, l []string) {
	if len(l) == 0 {
		l = snd.Sounds()
		slices.Sort(l)
	}
	var all []float32
	for _, n := range l {
		o := snd.Try(n, 0)
		end := heard(o)
		best := float32(-99)
		for i := 0; i+9600 <= len(o); i += 2400 {
			best = max(best, snd.Ear(o[i:i+9600]))
		}
		fmt.Printf("%-14s %5.2f s  peak %.2f  loudest %5.1f dB  at %.1f s\n", n, float64(end)/2/snd.Rate, peak(o), best, float64(len(all))/2/snd.Rate)
		all = append(all, o...)
	}
	wav(filepath.Join(dir, "sounds.wav"), all)
}

func wav(name string, o []float32) {
	f, err := os.Create(name)
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(f)
	put := func(v any) { _ = binary.Write(w, binary.LittleEndian, v) }
	w.WriteString("RIFF")
	put(uint32(36 + len(o)*2))
	w.WriteString("WAVEfmt ")
	put([]uint16{16, 0, 1, 2})
	put([]uint32{snd.Rate, snd.Rate * 4})
	put([]uint16{4, 16})
	w.WriteString("data")
	put(uint32(len(o) * 2))
	b := make([]byte, 2)
	for _, x := range o {
		binary.LittleEndian.PutUint16(b, uint16(int16(min(max(x, -1), 1)*32000)))
		w.Write(b)
	}
	w.Flush()
	f.Close()
}

// roll paints the notes, eight bars in a row, and below them how loud it is.
func roll(name string, q *snd.Study) {
	const perBar, rowH, low, high = 150, 150, 26, 100
	rows := (q.Bars + 7) / 8
	m := image.NewRGBA(image.Rect(0, 0, perBar*8, rows*rowH))
	for i := range m.Pix {
		m.Pix[i] = 24
		if i%4 == 3 {
			m.Pix[i] = 255
		}
	}
	box := func(x, y, w, h int, c color.RGBA) {
		for j := y; j < y+h; j++ {
			for i := x; i < x+w; i++ {
				if (image.Point{i, j}).In(m.Rect) {
					m.SetRGBA(i, j, c)
				}
			}
		}
	}
	for r := range rows {
		for b := range 8 {
			box(b*perBar, r*rowH, 1, rowH, color.RGBA{70, 70, 90, 255})
		}
		for p := low; p < high; p += 12 {
			box(0, r*rowH+(high-(p-low)%12-p)*3/2, perBar*8, 1, color.RGBA{38, 38, 48, 255})
		}
		box(0, r*rowH, perBar*8, 1, color.RGBA{90, 90, 110, 255})
	}
	cols := []color.RGBA{{255, 160, 90, 255}, {110, 150, 230, 255}, {120, 210, 140, 255}, {250, 230, 120, 255}, {230, 110, 160, 255}, {120, 220, 220, 255}, {200, 150, 250, 255}, {200, 200, 200, 255}, {240, 120, 100, 255}, {150, 180, 90, 255}}
	for _, n := range q.Roll {
		bar := n.At / q.Bar
		x := bar%8*perBar + n.At%q.Bar*perBar/q.Bar
		y := bar/8*rowH + (high-int(n.Pitch))*3/2
		w := max(2, n.Long*perBar/q.Bar-1)
		c := cols[n.Track%len(cols)]
		if n.Pitch < 0 {
			y, w = bar/8*rowH+rowH-28+n.Track%9*3, 3
		}
		box(x, y, w, 2, c)
	}
	f, err := os.Create(name)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		panic(err)
	}
}
