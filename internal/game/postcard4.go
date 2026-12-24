package game

import "time"

// ShopCards takes pictures of the shops and of the houses in which they are.
func ShopCards() (l []Postcard) {
	g := New(memStore{}, noSpeaker{}, time.Date(2026, 4, 12, 10, 20, 0, 0, time.UTC))
	w := richWorld(g, pick("Clawd", "小克"), 1, 12, 620)
	w.Coins = 860
	w.add("ticket", 64, 0)
	w.Tools["can"], w.Tools["hoe"] = 1, 2
	open := func(id string, keys ...Btn) *shop {
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		s := newShop(g, id).(*shop)
		g.Push(s)
		g.wait(40)
		for _, k := range keys {
			g.press(k)
		}
		g.wait(90)
		return s
	}
	for _, q := range []struct {
		name, id string
		keys     []Btn
	}{{"960_shop_pagu", "shop", []Btn{KRight, KRight}}, {"961_shop_pagu_sell", "shop", []Btn{KZ, KRight, KDown, KA}}, {"962_shop_tailor", "tailor", []Btn{KRight}}, {"963_shop_colours", "tailor", []Btn{KC, KRight}}, {"964_shop_tools", "workshop", []Btn{KRight}}, {"965_shop_rooms", "workshop", []Btn{KC, KRight}},
		{"966_shop_tea", "teahouse", nil}, {"967_shop_library", "library", []Btn{KRight}}, {"968_shop_seeds", "moss", []Btn{KRight}}, {"969_shop_herbs", "herbs", []Btn{KRight}}, {"970_shop_fish", "otto", nil}, {"971_shop_prizes", "arcade", []Btn{KRight}},
		{"972_shop_market", "market", []Btn{KRight}}, {"973_shop_farm", "farm", nil}, {"974_shop_animals", "farm", []Btn{KC, KRight, KRight}}, {"975_shop_post", "post", nil}} {
		open(q.id, q.keys...)
		l = append(l, g.snap(q.name))
	}
	open("shop", KC)
	for range 3 {
		g.press(KA)
	}
	g.wait(14)
	l = append(l, g.snap("976_shop_buying"))
	w.Crate = []Stack{{"radish", 12, 2}, {"egg", 4, 1}, {"amethyst", 2, 0}}
	w.Skill[Crafting] = 90
	for name, q := range map[string]func(*Game) Screen{"980_crate": newCrate, "981_notice": newNotice, "982_craft": newCraft} {
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		g.Push(q(g))
		g.wait(16)
		g.press(KRight)
		g.wait(20)
		l = append(l, g.snap(name))
	}
	SetEnglish(true)
	g.Set.English = true
	open("shop", KRight)
	l = append(l, g.snap("977_shop_english"))
	SetEnglish(Abroad)
	g.Set.English = Abroad
	// furnishing
	for i := range homePlan {
		w.fillFlag("room:" + homePlan[i].ID)
	}
	w.rebuildHome()
	for i, f := range furnitureOrder {
		if i%3 == 0 {
			w.Store[f.ID] = 1 + i%4/3
		}
	}
	for i, s := range wallStyles {
		if i%2 == 0 {
			w.Flags["wall:"+s.ID] = 1
		}
	}
	w.goTo("home", 120, 222, 0)
	furnish := func(room string) *decor {
		g.Swap(&play{})
		g.wait(2)
		g.toasts = nil
		d := newDecor(g, room).(*decor)
		g.Push(d)
		g.wait(24)
		return d
	}
	d := furnish("living")
	g.press(KRight)
	g.wait(20)
	l = append(l, g.snap("983_decor_living"))
	g.press(KA)
	for range 30 {
		g.Tick(&Input{Now: g.In.Now, MX: -1, MY: -1, Held: 1 << KRight})
	}
	l = append(l, g.snap("984_decor_carry"))
	d = furnish("bedroom")
	d.tab = 3
	g.press(KBag)
	g.wait(20)
	l = append(l, g.snap("985_decor_drawer"))
	d.tab = 7
	g.wait(2)
	g.press(KRight)
	g.press(KRight)
	g.press(KRight)
	g.wait(10)
	l = append(l, g.snap("986_decor_wallpaper"))
	g.Swap(&play{})
	g.wait(2)
	g.Push(newComputer(g, "arrange"))
	g.wait(20)
	g.press(KRight)
	g.wait(10)
	l = append(l, g.snap("987_decor_house"))
	for _, id := range []string{"shop", "tailor", "teahouse"} {
		g.Swap(&play{})
		at := w.places[id].Spots["folk"]
		w.goTo(id, at[0]-16, at[1]+4, 0)
		g.wait(60)
		l = append(l, g.snap("978_house_"+id))
	}
	return
}
