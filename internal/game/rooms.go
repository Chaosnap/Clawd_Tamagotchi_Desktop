package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// roomPlan is a room as it looks before anybody changes it. Text lists what stands in it, "name x options": hN hangs N above the floor,
// f stands in front, r lies on the floor, < is turned round, ^ stands on the thing before it.
type roomPlan struct {
	ID          string
	Name        Tx
	W           int
	Wall, Floor string
	Lamp        int // colour of the light at the ceiling, -1: none
	Text        string
	Price       int // his own rooms: what Bolt wants for opening it
}

// The rooms of his house: three below, three above.
var homePlan = []*roomPlan{
	{"living", T("Living room", "客厅"), 184, "green", "boards", 2, "mat 10 r; lamp 18; sofa_red 52; window 52 h27; poster_crab 84 h30; table_small 86; ^radio 0; fireplace 122; ^candles -14; ^snowglobe 8; rug_round 62 r; clock 152 h40", 0},
	{"kitchen", T("Kitchen", "厨房"), 136, "blue", "tiles", 4, "fridge 16; counter 46; ^jars -8; ^ricecooker 8; stove 78; sink 110; pots 46 h42; window_plain 80 h32; shelf_wall 114 h42; table_round 66 f; ^fruitbowl 0; stool 42 f", 0},
	{"lab", T("Lab", "实验室"), 208, "steel", "steel", 6, "rack 18; desk_pc 64; workbench 120; neon 64 h40; board 120 h31; robot 20 f", 260},
	{"bedroom", T("Bedroom", "卧室"), 184, "night", "dark", 3, "bed_patch 32; window 34 h27; rug_star 78 r; dresser 78; ^lamp_moon -4; poster_night 78 h36; wardrobe 118; mirror 143 h28; bookshelf_low 118 f", 0},
	{"studio", T("Studio", "画室"), 136, "cream", "boards", 2, "easel 24; window_shop 34 h29; piano 78; plant_big 114; painting 82 h36; rug_round 40 r", 180},
	{"attic", T("Attic", "阁楼"), 208, "wood", "dark", 1, "tank 24; shelf_things 62; telescope 100; window_round 100 h30; chest 132; map 134 h30; lamp 144 f", 340},
}

// The houses of the others.
var otherPlan = []*roomPlan{
	{"shop", T("Pagu's shop", "帕古的店"), 236, "wood", "boards", 2, "mat 10 r; shelf_goods 40; shelf_goods 88; window_shop 142 h28; counter 142; counter 176; ^scope 0; shelf_things 212; y_barrel 116 f; y_crate 20 f; lights 88 h50; bunting_red 176 h48; rug_red 74 r", 0},
	{"post", T("Post office", "邮局"), 200, "white", "tiles", 4, "mat 10 r; shelf_things 34; shelf_things 66; window 104 h27; desk 146; ^lamp_desk 12; y_crate 182; clock 146 h42; map 176 h30; y_crate 88 f; y_mailbox 104 ", 0},
	{"tailor", T("Tailor", "裁缝铺"), 212, "pink", "boards", 3, "mat 10 r; wardrobe 34; wardrobe 72; mirror 98 h30; vanity 114; lamp 138; sofa_cream 166; window 166 h27; lamp_lava 100 h30; rug_heart 66 r; lights 116 h52; lamp 200", 0},
	{"teahouse", T("Teahouse", "茶馆"), 240, "paper", "straw", 1, "mat 10 r; cabinet 28; counter 60; ^steamer -8; ^kettle 8; stove 92; y_lantern_paper 118 h40; window_round 124 h30; kotatsu 156; bonsai 126 h28; y_lantern_paper 196 h40; kotatsu 212; poster_wave 212 h32; cushion 134 f; cushion 180 f; dartboard 184 h30", 0},
	{"workshop", T("Bolt's workshop", "螺丝的工坊"), 232, "steel", "steel", 5, "mat 10 r; rack 26; rack 54; workbench 100; board 100 h31; printer3d 82 h34; safe 136; washer 160; workbench 204; neon 204 h40; y_crate 64 f; y_barrel 176 f", 0},
	{"library", T("Library", "图书馆"), 268, "stars", "dark", 3, "mat 10 r; bookshelf_wide 40; bookshelf_wide 88; bookshelf 128; window_round 158 h30; desk 168; ^globe -12; ^lamp_desk 10; bookshelf_wide 214; telescope 250; rug_blue 106 r; bookshelf_low 60 f; armchair 200 f", 0},
	{"moss", T("Moss's cottage", "小苔的小屋"), 200, "bamboo", "straw", 2, "mat 10 r; shelf_plants 32; plant_big 58; window 88 h27; table_small 88; ^terrarium 0; shelf_plants 124; plant_palm 152; y_pot 172; plant_hang 60 h44; plant_hang 118 h46; futon 176 f; y_pot 60 f; y_pot 74 f", 0},
	{"herbs", T("Herb hut", "草药屋"), 200, "wood", "hay", 1, "mat 10 r; shelf_plants 32; shelf_things 64; oven_brick 104; window_plain 142 h32; table_dark 146; ^jars -8; ^candles 10; plant_hang 84 h44; plant_hang 166 h46; hammock 178 f; y_pot 48 f", 0},
	{"otto", T("Fish hut", "鱼棚"), 204, "wood", "dark", 2, "mat 10 r; tank 32; tank 70; window 106 h27; table_dark 108; ^radio 6; y_barrel 138; bathtub 170; poster_wave 170 h34; y_barrel 50 f; stool 96 f", 0},
	{"lighthouse", T("Lighthouse", "灯塔"), 168, "stone", "stone", 1, "mat 10 r; bookshelf 30; table_small 58; ^lamp_desk 0; window_round 58 h30; chair_rock 84; bed_blue 124; map 124 h31; lamp 154", 0},
	{"arcade", T("Null's arcade", "空空的街机厅"), 284, "stars", "check", 8, "mat 10 r; arcade 30; arcade_pink 60; arcade 90; arcade_pink 120; arcade 150; arcade_pink 180; claw 214; jukebox 246; neon 75 h38; lights 150 h52; rug_star 140 r; stool 68 f; speaker 268", 0},
	{"seedhouse", T("Seed house", "种子屋"), 200, "wood", "boards", 2, "mat 10 r; shelf_plants 32; shelf_plants 66; window 102 h27; workbench 104; y_seedmaker 146; shelf_plants 180; board 146 h31; y_pot 84 f; y_pot 122 f", 0},
	{"greenhouse", T("Greenhouse", "温室"), 268, "glass", "grass", 4, "mat 10 r; plant_palm 254", 0},
	{"barn", T("Barn", "牛棚"), 248, "wood", "hay", 1, "mat 10 r; n_haybale 28; n_haybale 52; y_trough 100; window_plain 140 h32; y_trough 180; n_haybale 226; y_barrel 206", 0},
	{"coop", T("Coop", "鸡舍"), 208, "wood", "hay", 2, "mat 10 r; y_trough 60; window_plain 104 h32; n_haybale 144; n_haybale 186", 0},
}

// layout reads the list of a plan.
func layout(src string) (l []*Piece) {
	var host *Piece
	for _, s := range strings.Split(src, ";") {
		f := strings.Fields(s)
		if len(f) < 2 {
			continue
		}
		p := &Piece{ID: f[0], Y: 6}
		p.X, _ = strconv.Atoi(f[1])
		if p.ID[0] == '^' {
			p.ID = p.ID[1:]
			p.X += host.X
			p.Y, p.On = host.Y, topOf(host)
		}
		for _, o := range f[2:] {
			switch o[0] {
			case 'h':
				p.Y, _ = strconv.Atoi(o[1:])
			case 'f':
				p.Y = floorDeep + 1
			case 'r':
				p.Y = 13
			case '<':
				p.Flip = true
			}
		}
		if f[0][0] != '^' {
			host = p
		}
		l = append(l, p)
	}
	return
}

func pieceSprite(id string) *px.Sprite {
	if f := pieceOf(id); f != nil {
		return f.S
	}
	return px.Get(id)
}

// topOf is the height at which small things stand on a piece.
func topOf(p *Piece) int {
	t := pieceSprite(p.ID).Top
	if len(t) != 4 {
		return 0
	}
	return max(1, 2-t[1]-t[3])
}

func (r *roomPlan) start() *RoomSave { return &RoomSave{r.Wall, r.Floor, layout(r.Text)} }

func planByID(l []*roomPlan, id string) *roomPlan {
	for _, r := range l {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// stand puts a piece of furniture into a room.
func (p *Place) stand(c *Cell, q *Piece) *Thing {
	s := pieceSprite(q.ID)
	t := &Thing{S: s, X: c.X + q.X, Y: c.Floorline() + q.Y, Flip: q.Flip, Piece: q, Phase: q.X & 255}
	on := s.On
	if f := pieceOf(q.ID); f != nil {
		on, t.Use = f.On, f.Use
	}
	switch q.ID {
	case "y_trough":
		t.Use = "trough"
	case "y_seedmaker":
		t.Use = "seedmaker"
	}
	switch {
	case on == "rug":
		t.Z = -q.Y - 12
	case q.On > 0:
		t.Lift, t.Z = q.On, 1
	case on == "wall" || q.Y > floorDeep+1:
		t.Y, t.Lift = c.Floorline(), q.Y
	case q.Y > floorDeep: // in front of him: it blocks nobody
		t.block = []int{0, 0, 0, 0}
	case len(s.Foot) == 4:
		t.block = []int{s.Foot[0] + 2, -q.Y, s.Foot[2] - 4, q.Y + 1}
	}
	if t.S.Glass == 0 {
		switch q.ID {
		case "tank":
			t.Pane = drawTank
		case "painting", "painting_wide":
			t.Pane = drawHung
		default:
			if kind, _ := kindOf(q.ID); kind == "photo" || kind == "painting" {
				t.Pane = drawHung
			}
		}
	}
	p.Things = append(p.Things, t)
	if t.block == nil || t.block[2] > 0 {
		p.footprint(t, 1)
	}
	return t
}

// buildHome makes his house from the rooms as he furnished them.
func (w *World) buildHome() *Place {
	xs, ys := []int{48, 240, 384}, []int{148, 60}
	h := &House{Ground: 212, Roof: px.Crab, Shell: px.Wood}
	for i, r := range homePlan {
		c := &Cell{ID: r.ID, Name: r.Name, X: xs[i%3], Y: ys[i/3], W: r.W, H: 80, Lamp: r.Lamp, Mine: true}
		s := w.Rooms[r.ID]
		c.Wall, c.Floor = s.Wall, s.Floor
		c.Shut = r.Price > 0 && w.Flags["room:"+r.ID] == 0
		c.Off = c.Shut || w.Flags["off:"+r.ID] != 0
		h.Cells = append(h.Cells, c)
	}
	gap := func(a, b int) {
		if h.Cells[a].Shut || h.Cells[b].Shut {
			h.Boards = append(h.Boards, [2]int{h.Cells[b].X - 8, h.Cells[b].Floorline()})
			return
		}
		h.Gaps = append(h.Gaps, [4]int{h.Cells[b].X - 8, h.Cells[b].Floorline() - 30, 8, 30 + floorDeep})
	}
	gap(0, 1)
	gap(1, 2)
	gap(3, 4)
	gap(4, 5)
	h.Gaps = append(h.Gaps, [4]int{40, 208 - 32, 8, 32 + floorDeep})
	h.Ladders = [][3]int{{220, 120, 208}}
	h.Exit = 36
	p := newHouse("home", T("Home", "家"), 640, 248, h)
	for _, c := range h.Cells {
		if c.Shut {
			continue
		}
		if c.ID == "lab" {
			w.addDoor(p, c)
		}
		for _, q := range w.Rooms[c.ID].Pieces {
			p.stand(c, q)
		}
	}
	p.Spots["in"] = [2]int{62, 208 + 16}
	p.Spots["guest"] = [2]int{140, 208 + 12}
	for i, d := range [][3]int{{14, 0, 0}, {24, 3, 1}, {616, 1, 1}, {604, 4, 0}} { // outside
		t := p.Add([]string{"y_mailbox", "n_grass1", "n_bush", "n_flowers_red"}[i], d[0], 214+d[1])
		t.block = []int{0, 0, 0, 0}
	}
	p.Sort()
	return p
}

// shells gives every house its roof and walls.
var shells = map[string][2]string{"shop": {"green", "wood"}, "post": {"red", "wood"}, "tailor": {"purple", "wood"}, "teahouse": {"sea", "wood"}, "workshop": {"stone", "grey"}, "library": {"indigo", "wood"}, "moss": {"green", "wood"}, "herbs": {"gold", "wood"}, "otto": {"blue", "wood"}, "lighthouse": {"red", "stone"},
	"arcade": {"indigo", "grey"}, "seedhouse": {"brick", "wood"}, "greenhouse": {"", "grey"}, "barn": {"red", "wood"}, "coop": {"orange", "wood"}}

func (w *World) buildHouse(r *roomPlan) *Place {
	c := &Cell{ID: r.ID, Name: r.Name, X: 48, Y: 48, W: r.W, H: 80, Wall: r.Wall, Floor: r.Floor, Lamp: r.Lamp}
	h := &House{Cells: []*Cell{c}, Ground: 112, Exit: 36, Shell: px.Ramps[shells[r.ID][1]]}
	if s := shells[r.ID][0]; s != "" {
		h.Roof = px.Ramps[s]
	}
	h.Gaps = [][4]int{{40, c.Floorline() - 32, 8, 32 + floorDeep}}
	p := newHouse(r.ID, r.Name, r.W+96, 148, h)
	for _, q := range layout(r.Text) {
		t := p.stand(c, q)
		if q.ID == "y_mailbox" || q.ID == "y_barrel" || q.ID == "y_crate" {
			t.Use = ""
		}
	}
	p.Spots["in"] = [2]int{62, c.Floorline() + 16}
	p.Spots["folk"] = [2]int{48 + r.W*3/5, c.Floorline() + 12}
	for i := range 3 {
		t := p.Add([]string{"n_grass1", "n_flowers_yellow", "n_grass3"}[i], []int{16, 30, r.W + 76}[i], 114+i)
		t.block = []int{0, 0, 0, 0}
	}
	w.furnishHouse(p, c)
	p.Sort()
	return p
}

// ---- sights

type spotPlan struct {
	ID         string
	Name       Tx
	Kind       string
	W, H       int
	Line, Deep int
	Things     string // "name x row", row counts from the edge of the ground; * is only looked at
	In         int    // where he comes in
	Back       string // spot of the land to which one returns
}

var spotPlans = []*spotPlan{
	{"lake", T("Lake pier", "湖边栈桥"), "lake", 260, 200, 70, 14, "n_willow 26 3; n_reeds 70 8; n_reeds 78 11; n_rock1 52 5; y_bench 132 4; y_lamp 176 3; n_grass1 12 9; n_flowers_blue 40 10", 30, "pier"},
	{"seaside", T("Sea pier", "海边栈桥"), "sea", 300, 210, 70, 16, "n_palm 24 4; n_palm2 52 3; n_driftwood 84 8; n_shell1 104 12; n_grass2 120 6; y_umbrella 66 10; y_lamp 176 3; y_lamp 244 3", 30, "seapier"},
	{"peak", T("Lookout", "观星台"), "peak", 240, 170, 130, 18, "n_pine2 18 3; n_rock1 40 6; y_bench 88 6; y_telescope 128 8; n_rock2 206 4; n_pine2 226 5; n_grass1 60 12; n_flower_white 170 11", 24, "lookout"},
	{"glade", T("Wishing tree", "许愿树"), "glade", 260, 136, 88, 20, "n_fern 20 8; y_wishtree 130 7; n_mushroom2 84 12; n_mushroom3 176 10; n_fern 214 6; n_flowers_white 60 15; n_flowers_violet 196 17; n_rock3 236 9", 24, "glade"},
	{"spring", T("Hot spring", "温泉"), "spring", 240, 132, 78, 26, "n_rock1 30 4; n_rock3 48 7; n_boulder 206 5; n_rock2 226 9; n_fern 18 16; y_lamp_red 58 3; y_lamp_red 202 3", 20, "spring"},
	{"campfire", T("Campfire", "营地"), "camp", 240, 134, 84, 20, "y_tent 58 6; n_log 100 9; y_campfire 128 12; n_log 158 9; n_stump 184 7; n_fern 214 5; n_bush 24 5", 24, "camp"},
	{"die", T("The die", "晶片"), "die", 316, 126, 76, 18, "u_roundopen 24 2; u_rack 66 3; u_gauge 98 4; u_gauge 112 4; y_bench 146 6; u_gauge 232 4; u_gauge 246 4; u_rack 278 3", 38, "glade"},
	{"fair", T("Plaza", "广场"), "fair", 360, 176, 128, 25, "", 40, "stage"},
}

func (w *World) buildSpot(r *spotPlan) *Place {
	p := newPlace(r.ID, r.Name, r.W, r.H)
	p.Spot = &Spot{Kind: r.Kind, Line: r.Line, Deep: r.Deep}
	for i := range p.block {
		y := i / p.cw * Cell4
		p.block[i] = 1
		if y+Cell4 > r.Line && y < r.Line+r.Deep {
			p.block[i] = 0
		}
	}
	for _, s := range strings.Split(r.Things, ";") {
		f := strings.Fields(s)
		if len(f) < 3 {
			continue
		}
		x, _ := strconv.Atoi(f[1])
		y, _ := strconv.Atoi(f[2])
		t := &Thing{S: px.Get(f[0]), X: x, Y: r.Line + y, Phase: x & 255}
		t.block = []int{0, 0, 0, 0}
		switch f[0] {
		case "y_bench", "n_log", "n_driftwood", "n_stump":
			t.Use = "sit"
		case "y_telescope":
			t.Use = "stars"
		case "y_wishtree":
			t.Use = "wish"
		case "y_campfire":
			t.Use = "fire"
		case "y_tent":
			t.Use = "camp"
		case "u_roundopen":
			t.Use, t.Tag = "round", "round"
		case "u_gauge":
			t.Use, t.Pane, t.Data = "gauge", drawGauge, len(p.Things)
		}
		if r.Kind == "die" && f[0] == "y_bench" {
			t.Use = "laws"
		}
		p.Things = append(p.Things, t)
	}
	p.Spots["in"] = [2]int{r.In, r.Line + r.Deep*2/3}
	p.Spots["back"] = w.land.Spots[r.Back]
	if r.Kind == "fair" {
		p.Spots["folk"] = [2]int{0, r.Line}
	}
	if r.Kind == "die" {
		p.Spots["folk"] = [2]int{190, r.Line + 9}
	}
	p.Sort()
	return p
}

// buildPlaces makes everything but the wide land.
func (w *World) buildPlaces() {
	w.places["home"] = w.buildHome()
	for _, r := range otherPlan {
		w.places[r.ID] = w.buildHouse(r)
	}
	for who := range nails {
		w.hang(who)
	}
	for _, r := range spotPlans {
		w.places[r.ID] = w.buildSpot(r)
	}
}

// drawTank lets fish swim in the glass box.
func drawTank(v *View, t *Thing) {
	x0, y0 := t.X-12, t.Y-t.Lift-31
	for i := range 4 {
		h := hash(t.X, i, 131)
		sp := 3 + h%4
		k := (v.T/sp + h) % 40
		x, dir := k, 1
		if k >= 20 {
			x, dir = 39-k, -1
		}
		y := 3 + h>>4%9 + px.Sin(v.T+h)>>13
		col := [][2]uint8{{px.Orange[3], px.Orange[4]}, {px.Glow[6], px.Glow[6]}, {px.Pink[2], px.Pink[3]}, {px.Gold[4], px.Gold[5]}}[i]
		v.Dot(x0+x, y0+y, 3, 1, col[0])
		v.Dot(x0+x+1, y0+y-1, 1, 1, col[1])
		v.Dot(x0+x+1-2*dir, y0+y, 1, 1, col[1])
	}
	if q := v.T / 4 % 24; q < 16 {
		v.Dot(x0+17, y0+15-q, 1, 1, px.Water[5])
	}
}
