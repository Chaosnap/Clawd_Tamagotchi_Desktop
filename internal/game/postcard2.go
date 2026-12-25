package game

import (
	"time"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// Pictures of the title and of everything that is shown in windows.

type memStore map[string][]byte

func (m memStore) Read(n string) []byte { return m[n] }
func (m memStore) Write(n string, b []byte) error {
	m[n] = append([]byte(nil), b...)
	return nil
}
func (m memStore) Remove(n string) { delete(m, n) }

func (g *Game) snap(name string) Postcard {
	c := px.NewCanvas(W, H)
	copy(c.P, g.C.P)
	return Postcard{name, c}
}

// ticks lets n ticks go by; only the last one is painted.
func (g *Game) ticks(n int, in func() *Input) {
	for i := range n {
		q := in()
		q.Now = g.In.Now
		g.skip = i < n-1
		g.Tick(q)
	}
	g.skip = false
}

// wait lets n ticks go by without any key.
func (g *Game) wait(n int) { g.ticks(n, func() *Input { return &Input{MX: -1, MY: -1} }) }

// idle lets n ticks go by without any key and without a picture.
func (g *Game) idle(n int) {
	for range n {
		g.skip = true
		g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
	}
	g.skip = false
}

// hold lets n ticks go by with keys held down.
func (g *Game) hold(n int, keys ...Btn) {
	bits := uint32(0)
	for _, k := range keys {
		bits |= 1 << k
	}
	g.ticks(n, func() *Input { return &Input{MX: -1, MY: -1, Held: bits, Hit: bits &^ g.In.Held} })
}

// hover lets n ticks go by with the mouse at a point.
func (g *Game) hover(n, x, y int) {
	g.ticks(n, func() *Input { return &Input{MX: x, MY: y, MIn: true} })
}

// press touches a key for one tick.
func (g *Game) press(k Btn) {
	g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1, Held: 1 << k, Hit: 1 << k})
	g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1})
}

// richWorld is a life of some weeks, for pictures.
func richWorld(g *Game, name string, season Season, day, min int) *World {
	w := stageWorld(g, season, day, min, Sunny)
	w.Name = name
	r := NewRand(5)
	i := 0
	for _, q := range itemOrder {
		if i++; i%3 == 0 {
			w.add(q.ID, 1+r.N(9), r.N(4))
		}
	}
	for _, c := range cropOrder {
		w.addSeeds(c.ID, [3]int{1 + r.N(4), 1 + r.N(5), 1 + r.N(3)}, 2+r.N(9))
	}
	for i, f := range Fishes {
		if i%3 != 1 {
			w.find(f.ID, f.Min+(f.Max-f.Min)*r.N(100)/100)
		}
	}
	for i, f := range Bugs {
		if i%4 != 2 {
			w.find(f.ID, 0)
		}
	}
	for i, d := range Dishes {
		if i%2 == 0 {
			w.Recipes[d.ID] = 1 + r.N(5)
		}
	}
	for i, l := range Looks {
		if i%2 == 0 {
			w.Looks[l.ID] = true
		}
	}
	for i, d := range folkDefs {
		if f := w.Friends[d.ID]; i < 9 {
			f.Met, f.P = true, 100-i*9
		}
	}
	w.Count["harvested"], w.Count["earned"] = 130, 6200
	for i, t := range awayNotes {
		w.Diary = append(w.Diary, Note{w.Clock.Day() - 5 + i, t, ""})
	}
	w.Mail = append(w.Mail, Letter{From: "pip", Text: T("Two letters today, one of them was for you. It was a good day.", "今天两封信，有一封是你的。今天真好。"), Gift: "bread", N: 1, Day: w.Clock.Day()})
	w.Coins, w.Level, w.XP, w.Seconds = 2480, 14, 120, 48211
	return w
}

// MenuCards takes pictures of the title and of all windows.
func MenuCards() (l []Postcard) {
	at := func(mon time.Month, d, h, m int) time.Time { return time.Date(2026, mon, d, h, m, 0, 0, time.UTC) }
	files := memStore{}
	g := New(files, noSpeaker{}, at(4, 12, 10, 0))
	for i, q := range []struct {
		name, look string
		s          Season
		min        int
	}{{pick("Clawd", "小克"), "farmer", 0, 500}, {pick("Square", "方方"), "wizard", 2, 1110}, {"Pixel", "frog", 1, 1330}} {
		w := richWorld(g, q.name, q.s, 3+i, q.min)
		w.Wear = LookOf(q.look).Outfit
		w.save(g, i+1)
		w.leave()
	}
	g.Set.Told, g.Set.Last = true, 1
	g.SaveSettings()
	for i, id := range stageIDs {
		g = New(files, noSpeaker{}, at(12, 24, 21, 40))
		g.Set.Stage = i + 1
		g.wait(520)
		l = append(l, g.snap("8"+num(i)+"_title_"+id))
	}
	g = New(files, noSpeaker{}, at(12, 24, 21, 40))
	g.Set.Stage = 1
	g.wait(34)
	l = append(l, g.snap("85_title_dark"))
	g.wait(500)
	t := g.stack[0].(*title)
	sub := func(name, mode string, n int) {
		t.turn(g, mode)
		g.wait(n)
		l = append(l, g.snap(name))
	}
	t.form = form{name: pick("Clawd", "小克"), month: 3, day: 14}
	sub("86_title_register", "new", 40)
	t.form.stamp = 1
	g.wait(30)
	l = append(l, g.snap("87_title_stamp"))
	t.form.stamp = 0
	sub("88_title_worlds", "slots", 20)
	sub("89_title_settings", "settings", 20)
	sub("90_title_language", "lang", 20)

	w := richWorld(g, pick("Clawd", "小克"), 0, 12, 640)
	_ = w
	page := func(name, id string, keys ...Btn) {
		g.pc = nil
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		g.Push(newComputer(g, id))
		g.wait(18)
		for _, k := range keys {
			g.press(k)
		}
		g.wait(14)
		l = append(l, g.snap(name))
	}
	for i, a := range apps {
		if a.Run != nil {
			page("9"+num(i/10+1)+num(i%10)+"_page_"+a.ID, a.ID, KRight)
		}
	}
	page("930_book_bugs", "book", KC, KRight)
	page("931_book_dishes", "book", KC, KC, KRight)
	page("932_medals", "book", KZ, KRight)
	page("933_diary_letters", "diary", KC, KRight)
	page("934_settings_sound", "settings", KC)
	page("935_settings_game", "settings", KC, KC)
	page("936_settings_keys", "settings", KZ)
	page("937_wardrobe_hats", "wardrobe", KC, KRight, KRight)
	g.Swap(&play{})
	g.wait(2)
	g.Push(newAtlas(g))
	g.wait(20)
	l = append(l, g.snap("938_map"))
	for i, n := range []int{4, 40} { // he tells about the days alone
		w := newWorld(pick("Clawd", "小克"), [2]int{}, false, 11+i)
		h := New(memStore{}, noSpeaker{}, at(4, 12, 18, 0))
		h.enter(w, 1)
		for k, c := range []string{"radish", "siliconbud", "strawberry"} {
			bx, by := bedNo(k)
			p := w.dig("land", bx, by)
			p.Crop, p.Wet = c, 1500
		}
		w.newAnimal("chicken", 2)
		w.Friends["moss"].Met, w.Friends["hoot"].Met = true, true
		h.Swap(&play{})
		h.wait(2)
		h.In.Now = h.In.Now.Add(time.Duration(n) * 24 * time.Hour)
		h.wait(200)
		l = append(l, h.snap("939_away_"+num(n)))
	}
	SetEnglish(true)
	g.Set.English = true
	page("940_english_bag", "bag", KRight, KRight)
	page("941_english_settings", "settings")
	SetEnglish(Abroad)
	g.Set.English = Abroad
	chart := func(name, spot string) { // the map, with a place on it chosen
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		g.Push(newAtlas(g))
		g.ui.focus["atlas"] = spot
		g.wait(20)
		l = append(l, g.snap(name))
	}
	planted := stageWorld(g, 0, 5, 700, Sunny)
	planted.Fields = 4
	for i := range bedsOf(4) * 3 / 4 {
		bx, by := bedNo(i)
		p := planted.dig("land", bx, by)
		p.Crop, p.Wet, p.Age = []string{"radish", "corn", "strawberry"}[i/12%3], 900, i%5*2000
	}
	chart("942_map_square", "plaza")
	chart("945_map_farm", "farm")
	stageWorld(g, 3, 5, 700, Snow)
	chart("943_map_winter", "door:shop")
	feastWorld(g, "christmas")
	chart("944_map_feast", "pier")
	return
}
