package game

import "time"

// Pictures of the kitchen, the shops and everything else that is made or traded.

// WorkCards takes them.
func WorkCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 18, 20, 0, 0, time.UTC))
	w := richWorld(g, pick("Clawd", "小克"), 1, 12, 1110)
	for _, i := range itemOrder {
		if edible(i) && i.Kind != "dish" && i.Kind != "drink" && w.count(i.ID) < 6 {
			w.add(i.ID, 6, 2)
		}
	}
	w.Best["dish:pizza"], w.Best["dish:curry"] = 4, 6
	show := func(name string) { l = append(l, g.snap(name)) }
	kitchenAt := func() *kitchen {
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		k := newKitchen(g, nil).(*kitchen)
		g.Push(k)
		g.wait(20)
		return k
	}
	k := kitchenAt()
	g.press(KRight)
	g.press(KDown)
	show("950_kitchen_recipes")
	k.tab, k.how, k.free = 1, 4, []string{"flour", "egg", "milk", "pumpkin"}
	g.wait(3)
	show("951_kitchen_idea")
	for i, id := range []string{"salad", "friedrice", "hotpot", "baozi", "pizza", "fries", "milktea", "juice_blue"} {
		d := dishByID[id]
		pot := w.gather(d)
		if pot == nil {
			continue
		}
		k = kitchenAt()
		k.begin(g, d.How, d, pot)
		if i < 3 {
			g.wait(130)
			g.press(KA)
			show("952_cut_" + id)
		}
		k.next(g, kHeat)
		for n := range 330 { // he does it well: the needle is kept in the middle
			q := &Input{Now: g.In.Now, MX: -1, MY: -1}
			if k.heat < k.zone || k.hows == "brew" && k.cup < k.cups && k.level < k.marks[k.cup].at*10-90 {
				q.Held = 1 << KA
			}
			for _, m := range k.marks {
				if m.got == 0 && m.at == k.st+1 && k.hows != "brew" {
					q.Hit = 1 << [3]Btn{KLeft, KA, KRight}[m.dir+1]
				}
			}
			g.Tick(q)
			if k.step != kHeat || n > 240 && k.flip < 0 {
				break
			}
		}
		show("953_heat_" + d.How + "_" + id)
		if i%4 == 1 {
			k.next(g, kSeason)
			g.wait(24)
			show("954_season_" + id)
		}
		if i%3 == 1 {
			k.points = [3]int{90, 95, 100}
			k.finish(g)
			g.wait(100)
			show("955_served_" + id)
		}
	}
	return
}
