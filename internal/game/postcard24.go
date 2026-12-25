package game

import "time"

// TitleCards takes pictures of the title while it begins, and later, when they have found something else to do.
func TitleCards() (l []Postcard) {
	files := memStore{}
	g := New(files, noSpeaker{}, time.Date(2026, 4, 12, 21, 40, 0, 0, time.UTC))
	w := richWorld(g, pick("Clawd", "小克"), 0, 3, 640)
	w.Wear = LookOf("beanie").Outfit
	w.save(g, 1)
	w.leave()
	g.Set.Told, g.Set.Last = true, 1
	for i, id := range stageIDs {
		g.Set.Stage = i + 1
		g.SaveSettings()
		month := time.Month(4)
		if i&1 == 1 {
			month = 12
		}
		g = New(files, noSpeaker{}, time.Date(2026, month, 12, 21, 40, 0, 0, time.UTC))
		was := 0
		for k, n := range []int{24, 58, 84, 112, 190, 900, 2000, 3400} {
			g.wait(n - was)
			was = n
			l = append(l, g.snap("t"+num(i)+num(k)+"_"+id+"_"+num(n)))
		}
	}
	return
}
