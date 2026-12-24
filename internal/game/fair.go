package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The plaza on a feast day. From above one sees a stage with garlands behind the fountain. Who joins in sees the same plaza from the side,
// under a wide sky: there the neighbours stand in their hats, and there everything takes place that is done on this day (see revels.go).

// finery is how a feast looks, and who runs it.
type finery struct {
	Host string   // the neighbour who speaks
	Hats []string // what they wear, in turn
	Hang []string // what hangs between the poles
	Fair []string // things at the plaza seen from the side: "name x row lift"
	Land []string // and seen from above, in the six places round the stage
	Food []string // what lies on the tables
	Look string   // clothes that one gets the first time
	Gift string   // and what one gets every time
}

var fineries = map[string]*finery{}

// id | host | hats | what hangs | things at the fair | things on the land | on the tables | clothes | gift
const fineryText = `
birthday|pip|party propeller party crown|bunting_red bunting_blue|table_white 84 8;giftbox 280 9;present 296 12;speaker 132 2;speaker 228 2|giftbox present speaker speaker present giftbox|cake_birthday cookies icecream|birthday|cake_birthday
eve|pagu|tiger lantern wool bow|lantern_paper|gate 180 0;drum 82 9;crackers 128 3 6;crackers 232 3 6;table 284 8;lamp_red 60 3;lamp_red 318 3|crackers drum lamp_red lamp_red table_white present|dumplings tangyuan redpacket|newyear|dumplings
spring|bolt|tiger lantern bow crown|lantern_paper|gate 180 0;drum 82 9;drum 280 9;crackers 128 3 6;crackers 232 3 6;lamp_red 60 3;lamp_red 318 3|drum crackers lamp_red lamp_red drum present|redpacket candy|liondance|redpacket
lantern|hoot|lantern bow wool|lantern_paper|gate 180 0;table 284 8;lamp_red 60 3;lamp_red 318 3|lamp_red lamp_red lamp_red lamp_red table_white lamp_red|tangyuan lantern candy|lantern|lantern
dragon|otto|leaf towel straw|bunting_green bunting_red|drum 82 9;table 284 8;lamp_red 60 3;reeds 304 9;reeds 40 12|drum table_white lamp_red lamp_red reeds reeds|zongzi zongzi egg|hanfu|zongzi
qixi|lumi|star bow wreath|lights lantern_paper|rosebush 84 8;letterheart 276 9;rosebush 292 7;lamp_red 60 3;tulips 100 13|rosebush rosebush lamp_red lamp_red tulips tulips|chocolate teacup|starband|chocolate
moon|hoot|bunny moon bunny|lantern_paper|gate 180 0;table 84 8;table 284 8;lamp_red 60 3;lamp_red 318 3;chrysanth 116 13|table_white lamp_red lamp_red lamp_red tulips tulips|mooncake teacup mooncake|mooncake|mooncake
newyear|bolt|party crown wool star|bunting_star bunting_flake|speaker 130 2;speaker 230 2;table_white 84 8;snowman 282 8|speaker speaker snowman present table_white giftbox|cocoa toast cookies|party|cocoa
valentine|lumi|heart bow heart|bunting_heart|rosebush 84 8;giftbox 284 9;rosebush 300 7;letterheart 104 11;tulips 268 14|rosebush giftbox rosebush rosebush tulips tulips|chocolate cookies|cupid|chocolate
arbor|moss|sprout leaf|bunting_green|sapling 80 8;sapling 288 8;pot 100 11;barrel 268 10;sapling 306 11|sapling barrel sapling sapling pot pot|juice_green salad|sapling|sapling
pie|hoot|chef propeller|bunting_star bunting_red|table_white 84 8;table_white 284 8;signboard 122 3|table_white table_white signpost speaker present present|applepie pumpkinpie berrypie|toast|applepie
fool|null|propeller witch bow party|bunting_red bunting_blue|signboard 78 5;giftbox 284 9;signboard 104 8;signpost 300 7|signpost signpost signpost signpost crate signpost|candy soda|clown|candy
egg|fern|bunny wreath bunny|bunting_star bunting_green|crate 82 8;tulips 98 12;crate 280 9;tulips 262 13;tulips 296 12|crate tulips tulips tulips egg_red egg_blue|egg cookies chocolate|easter|chocolate
kite|pip|propeller bird|bunting_blue bunting_green|table_white 84 8;bench 286 6|bench table_white tulips tulips pot pot|sandwich juice_orange|kite|feather
rest|otto|towel straw|bunting_fish|umbrella 84 8;umbrella 284 8;towel 104 14;towel 262 15|umbrella umbrella towel towel barrel barrel|icecream juice_red|beach|coffee
children|bolt|propeller cat bunny party|bunting_red bunting_green bunting_blue|balloon 76 9 26;balloon 86 8 32;balloon 95 10 24;balloon 276 9 27;balloon 287 8 34;balloon 297 10 25;speaker 130 2|balloon balloon speaker giftbox present present|candy popcorn icecream|kidcap|candy
summer|fern|wreath straw wreath|lights|bonfire 180 9;log 116 8;log 244 8;speaker 92 4;barrel 270 6|barrel speaker sunflower sunflower log barrel|skewer juice_red fries|wreath|skewer
cat|kernel|cat|bunting_fish|cushion 180 3 13;carton 72 10;carton 288 10;table 256 4|carton carton cushion carton present barrel|milk grilledfish sushi|cat|milk
harvest|moss|straw pumpkin leaf|bunting_leaf|bigpumpkin 286 9;haybale 72 8;haybale 90 11;scale 256 9;crate 104 8;barrel 112 12|haybale bigpumpkin haybale haybale crate crate|soup_pumpkin applepie corn|sunflower|pumpkin
code|bolt|bulb propeller bulb|bunting_bits|ledboard 88 4;ledboard 274 4;table_white 300 11|ledboard ledboard crate crate table_white barrel|coffee chip latte|cyber|coffee
halloween|null|witch pumpkin cat witch|bunting_bat|cauldron 86 9;pumpkin_lamp 112 14;pumpkin_lamp 256 13;pumpkin_lamp 300 9;grave 64 5;grave 48 7;dead 316 4|pumpkin_lamp pumpkin_lamp cauldron pumpkin_lamp pumpkin_lamp pumpkin_lamp|candy candyapple pumpkinpie|pumpkin|candy
sale|pagu|bag crown bag|bunting_tag|carton 70 9;carton 82 13;carton 288 9;carton 300 12;table 266 4;signboard 96 4|carton carton carton carton carton giftbox|gift coffee cloth|bag|ticket
snow|fern|wool santa wool|bunting_flake|snowman 78 9;snowpile 96 12;snowman 290 9;snowpile 272 13;snowpile 306 12|snowman snowpile snowpile snowpile snowman snowpile|cocoa ricecake|snowman|cocoa
solstice|kernel|wool chef wool|lantern_paper|cauldron 84 9;table 284 8;lamp_red 60 3;lamp_red 318 3|cauldron table_white lamp_red lamp_red snowpile snowpile|dumplings tangyuan teacup|hotpot|tangyuan
xmaseve|lumi|santa antlers wool santa|lights|fairtree 206 3;present 190 9;present 226 10;giftbox 218 14;snowman 78 9;present 296 11|giftbox present xmastree snowman present snowpile|cookies cocoa gingerbread|santa|cookies
christmas|pagu|santa antlers santa bow|lights|fairtree 206 3;present 190 9;present 226 10;giftbox 218 14;snowman 78 9;giftbox 296 10|giftbox present xmastree snowman present snowpile|gingerbread gift cocoa|reindeer|gingerbread
yearend|bolt|party star crown party|lights|ledboard 180 0;speaker 122 3;speaker 238 3;table_white 84 8;table_white 288 8|speaker speaker table_white giftbox present present|soda popcorn cake_choco|star|firework
since|moss|party wreath heart party|bunting_star bunting_heart|table_white 84 8;letterheart 278 9;rosebush 294 8;speaker 130 2|table_white present rosebush rosebush tulips tulips|cake_berry teacup cookies|idol|cake_berry
`

func setFair() {
	for _, l := range strings.Split(strings.TrimSpace(fineryText), "\n") {
		f := strings.Split(l, "|")
		if len(f) != 9 {
			panic("finery: " + l)
		}
		fineries[f[0]] = &finery{f[1], strings.Fields(f[2]), strings.Fields(f[3]), strings.Split(f[4], ";"), strings.Fields(f[5]), strings.Fields(f[6]), f[7], f[8]}
	}
}

// festive finds a picture among the things that stand outside, the plants, and the small things.
func festive(name string) *px.Sprite {
	for _, k := range [3]string{"y_", "n_", "z_"} {
		if px.Has(k + name) {
			return px.Get(k + name)
		}
	}
	return px.Get("n_tulips")
}

// The six places round the stage on the land, from the middle of the fountain.
var landStands = [6][2]int{{-46, 8}, {48, 8}, {-104, -46}, {106, -46}, {-30, 46}, {36, 46}}

// decorate puts up what belongs to the feast of today, or to the next one if it is near, and takes away the old.
func (w *World) decorate() {
	p := w.land
	if p == nil || w.places["fair"] == nil {
		return
	}
	for i := 0; i < len(p.Things); {
		if t := p.Things[i]; t.Tag == "feast" {
			p.Remove(t)
		} else {
			i++
		}
	}
	f := w.feast
	if f == nil {
		l, in := w.coming(18)
		for i, q := range l {
			if in[i] <= q.Days {
				f = q
				break
			}
		}
	}
	w.festal = f
	w.setFairGround(f)
	w.partyRoom()
	if f == nil {
		return
	}
	q := fineries[f.ID]
	at := p.Spots["stage"]
	x0, y0 := at[0], at[1]+32 // the fountain
	add := func(s *px.Sprite, dx, dy, lift int) *Thing {
		t := &Thing{S: s, X: x0 + dx, Y: y0 + dy, Lift: lift, Tag: "feast", Phase: (x0 + dx*3 + dy) & 255}
		p.Things = append(p.Things, t)
		p.footprint(t, 1)
		return t
	}
	add(px.Get("y_stage"), 0, -62, 0).Use = "feast"
	if slices.ContainsFunc(q.Fair, func(s string) bool { return strings.HasPrefix(s, "gate ") }) {
		add(px.Get("y_gate"), 0, -78, 0)
	} else {
		add(px.Get("y_pole"), -70, -60, 0)
		add(px.Get("y_pole"), 70, -60, 0)
	}
	if q.Hang[0] == "lantern_paper" {
		for i := range 7 {
			add(px.Get("y_lantern_paper"), i*19-57, -59, 46-min(i, 6-i))
		}
	} else {
		for i := range 4 {
			add(festive(q.Hang[i%len(q.Hang)]), i*33-49, -59, 45)
		}
	}
	for i, n := range q.Land {
		s, d := festive(n), landStands[i]
		if n == "xmastree" {
			d[1] += 10
		}
		t := add(s, d[0], d[1], 0)
		t.Flip = i&1 == 1
		if n == "balloon" {
			t.Lift = 22
		}
		if strings.HasPrefix(n, "table") {
			t.Pane = laid(q.Food)
		}
	}
	if k := w.Flags["snowman"]; k > 0 && w.season() == 3 {
		t := add(px.Get("y_snowbody"), 74, 30, 0)
		t.Data, t.Pane = k, snowPerson
	} else if k > 0 {
		delete(w.Flags, "snowman")
	}
	p.Sort()
	w.miniKey = -1
}

// laid gives what draws the food on a table.
func laid(l []string) func(v *View, t *Thing) {
	return func(v *View, t *Thing) {
		for i, id := range l {
			p, m := picOf(id)
			if p == nil {
				continue
			}
			q := *p
			q.AX, q.AY = p.W/2, p.H
			v.Put(&q, t.X-16+i*16, t.Y-t.Lift-11, px.Opt{Map: m, W: p.W * 3 / 4, H: p.H * 3 / 4, Lit: 90})
		}
	}
}

// setFairGround furnishes the plaza that is seen from the side.
func (w *World) setFairGround(f *Feast) {
	p := w.places["fair"]
	p.Things = p.Things[:0]
	line := p.Spot.Line
	add := func(s *px.Sprite, x, row, lift int) *Thing {
		t := &Thing{S: s, X: x, Y: line + row, Lift: lift, Phase: x & 255, block: []int{0, 0, 0, 0}}
		p.Things = append(p.Things, t)
		return t
	}
	add(px.Get("y_bench"), 326, 6, 0).Use = "sit"
	if f == nil {
		add(px.Get("y_lamp"), 24, 3, 0)
		add(px.Get("y_lamp"), 336, 3, 0)
		add(px.Get("y_flowerbed"), 120, 4, 0)
		add(px.Get("y_flowerbed"), 240, 4, 0)
		p.Sort()
		return
	}
	q := fineries[f.ID]
	gate, stage := false, true
	for _, l := range q.Fair {
		k := strings.Fields(l)
		x, _ := strconv.Atoi(k[1])
		row, _ := strconv.Atoi(k[2])
		if x == 0 {
			continue
		}
		t := add(festive(k[0]), x, row, 0)
		if len(k) > 3 {
			t.Lift, _ = strconv.Atoi(k[3])
		}
		switch k[0] {
		case "gate":
			gate = true
		case "bonfire":
			stage, t.Use = false, "feast"
		case "table", "table_white":
			t.Pane = laid(q.Food)
		case "ledboard":
			t.Pane = ledShow
			t.Data = x
		case "fairtree":
			stage, t.Use, t.Pane = false, "feast", fairTree
			if w.Daily["prize"] > 0 || w.Clock.Min() < f.From || f.ID == "christmas" {
				t.Data = 40
			}
		}
		t.Flip = x > 200 && k[0] != "ledboard" && k[0] != "signboard" && k[0] != "crackers"
	}
	if stage {
		t := add(px.Get("y_stage"), 180, 4, 0)
		t.Use, t.Z = "feast", -12 // whoever stands on it stands before it
	}
	poles := []int{14, 346}
	if !gate {
		poles = append(poles, 114, 246)
	}
	for _, x := range poles {
		add(px.Get("y_pole"), x, 1, 0)
	}
	if q.Hang[0] == "lantern_paper" {
		for i := range 15 {
			d := (i*23)%100 - 50
			add(px.Get("y_lantern_paper"), 19+i*23, 2, 45-(2500-d*d)/600)
		}
	} else {
		for i := range 10 {
			add(festive(q.Hang[i%len(q.Hang)]), 31+i*33, 2, 46)
		}
	}
	if k := w.Flags["snowman"]; k > 0 && w.season() == 3 {
		t := add(px.Get("y_snowbody"), 214, 9, 0)
		t.Data, t.Pane = k, snowPerson
	}
	if f.ID == "lantern" && w.feast == f {
		w.hangRiddles(p, line)
	}
	p.Sort()
}

// ledShow writes on a board of lights what there is to know.
func ledShow(v *View, t *Thing) {
	s := v.led
	if s == "" {
		s = clockText(v.minute)
	}
	n := px.Text12.Width(s)
	k := 1
	if n <= 26 {
		k = 2
	}
	x, y := v.SX(t.X)-n*k/2, v.SY(t.Y-35)-6*k
	col := px.Glow[4]
	if v.led != "" {
		col = px.Glow[2]
	}
	if k == 2 {
		px.Text12.Big(v.C, x, y, s, col)
		return
	}
	px.Text12.Text(v.C, x, y, s, col, -1)
}

// fairSpots is where the neighbours stand there: x and row. The host has the first one.
var fairSpots = [10][2]int{{212, 12}, {104, 13}, {126, 18}, {146, 11}, {236, 18}, {256, 12}, {86, 18}, {276, 18}, {64, 13}, {300, 15}}

// fairPlace tells where somebody stands on a feast day.
func (w *World) fairPlace(id string) stay {
	host, i := fineries[w.feast.ID].Host, 0
	if id != host {
		for _, d := range folkDefs {
			if d.ID == host {
				continue
			}
			if i++; d.ID == id {
				break
			}
		}
	}
	if w.here.ID == "fair" {
		return stay{0, "fair", "folk", fairSpots[i%10][0], fairSpots[i%10][1], "feast"}
	}
	return stay{0, "land", "stage", (i%5-2)*27 + i/5*13 - 4, -16 + i/5*15, "feast"}
}

// festiveNow tells whether everybody is at the plaza. After midnight they stay for a while.
func (w *World) festiveNow() bool {
	f := w.feast
	if f == nil {
		return false
	}
	m := w.Clock.Min()
	if m < 300 {
		m += 1440
	}
	to := f.To
	if to >= 1440 {
		to = 1500
	}
	return m >= f.From && m < to
}

// assemble puts the neighbours at once where they belong, when the picture of the plaza changes.
func (w *World) assemble() {
	if !w.festiveNow() {
		return
	}
	for _, f := range w.folk {
		if st := f.now(w); st.Do == "feast" {
			x, y := w.stayPx(f, st)
			f.put(w.places[st.Place], x, y)
			f.home, f.rest, f.Dir = [2]int{x, y}, false, Left
			if w.here.ID == "fair" && x < 180 {
				f.Dir = Right
			}
		}
	}
}

// ---- hats

// hatAt: where the lowest row of a hat lies on a picture that looks to the right, from its foot point.
var hatAt = map[string][2]int{"k_bolt": {0, -10}, "k_fern": {3, -10}, "k_fern_jump": {5, -9}, "k_hoot": {0, -15}, "k_hoot_fly": {0, -9}, "k_kernel_sit": {2, -12}, "k_kernel_walk": {8, -10},
	"k_lumi": {0, -7}, "k_moss": {-4, -13}, "k_null": {0, -15}, "k_otto": {0, -19}, "k_pagu": {-4, -17}, "k_pip": {3, -10}, "k_pip_fly": {4, -9}}

// hat puts one on a neighbour whose feet are at (x, y).
func (v *View) hat(s *px.Sprite, name string, x, y int, o px.Opt) {
	at, ok := hatAt[s.Name]
	if !ok || !px.Has("z_hat_"+name) {
		return
	}
	p := *px.Get("z_hat_" + name).F[0]
	p.AX, p.AY = p.W/2, p.H
	if o.Flip {
		at[0] = -at[0]
	}
	v.Put(&p, x+at[0], y+at[1], px.Opt{Flip: o.Flip, Alpha: o.Alpha, Lit: 112})
}

// ---- the ground

// pavement draws the stones of the plaza seen from the side.
func pavement(o *px.Pic, w, h, line, deep int) {
	for x := range w {
		for y := line; y < h; y++ {
			d := y - line
			c := px.Stone[4]
			switch {
			case d >= deep+4:
				c = px.Earth[3]
				if noise(x, y, 8, 90) > 170 {
					c = px.Earth[2]
				} else if hash(x/3, y/2, 91)%23 == 0 {
					c = px.Stone[3]
				}
			case d >= deep:
				c = px.Stone[2]
				if x%14 == 0 {
					c = px.Stone[1]
				}
			default:
				r := tileRow(d)
				n := x + r[0]&1*8
				if q := hash(n/16, r[0], 99); r[1] == 0 || n%16 == 0 {
					c = px.Stone[3]
				} else if q%5 == 0 {
					c = px.Stone[5]
				} else if q%9 == 0 {
					c = px.Sand[4]
				}
			}
			o.P[y*w+x] = c
		}
	}
}

// ---- before and at the feast

func (w *World) feastHint() string {
	f := w.festal
	switch {
	case f == nil:
		return pick("The stage", "舞台")
	case w.feast != f || !w.festiveNow():
		return f.Name.String()
	case f.ID == "birthday" && w.here.ID == "home":
		return pick("Light the candles", "点蜡烛")
	case w.here.ID != "fair":
		return pick("Join in: ", "参加：") + f.Name.String()
	}
	if r := revels[f.ID]; r != nil {
		return r.Name.String()
	}
	return f.Name.String()
}

// joinFeast: from the land he goes to the plaza, there he takes part.
func (w *World) joinFeast(s *S) {
	f := w.festal
	if f == nil {
		s.Do("shrug")
		return
	}
	q := fineries[f.ID]
	if w.feast != f || !w.festiveNow() {
		s.A.Dir = Away
		s.Loop("backidle", 40)
		s.A.Dir = Front
		text := f.Note.String()
		if w.feast == f {
			text += pick(" (From "+clockText(f.From)+" to "+clockText(f.To%1440)+".)", "（"+clockText(f.From)+" 到 "+clockText(f.To%1440)+"）")
		} else if l, in := w.coming(18); len(l) > 0 {
			for i := range l {
				if l[i] == f {
					text += pick(" Still "+num(in[i])+" days.", "还有 "+num(in[i])+" 天。")
				}
			}
		}
		s.say("", f.Name.String()+pick(":  ", "：  ")+text)
		return
	}
	home := f.ID == "birthday" && w.here.ID == "home"
	if w.here.ID != "fair" && !home {
		w.setFairGround(f)
		w.visit("fair")
		s.Wait(2)
		s.settle()
		if w.here.ID == "fair" && !w.steered() {
			if s.Walk(180, w.here.Spot.Line+18) {
				w.joinFeast(s)
			}
		}
		return
	}
	r := revels[f.ID]
	if r == nil {
		s.Do("dance")
		return
	}
	s.A.soft = false
	defer func() {
		s.A.soft, s.A.Z, s.A.Unseen, s.A.pin, s.A.set, s.A.hold = true, 0, false, nil, "", ""
		w.board, w.cue, w.hero.robe, w.light, w.camTo, w.afar, w.tiles, w.partying = nil, "", nil, nil, nil, false, [4][4]int{}, 0
		if q := w.here.Spot; q != nil && s.A.Y>>8 < q.Line+2 { // down from the stage
			s.A.Y = (q.Line + 12) << 8
		}
		w.loose()
	}()
	if w.Daily["revel"] == 0 && !home {
		w.Daily["revel"] = 1
		s.Say(q.Host, r.Intro)
	}
	s.Hush()
	s.Wait(2) // the key that brought him here is not meant for the game
	n := r.Do(s)
	w.board = nil
	if n < 0 {
		return
	}
	s.verdict(f, q, r, n)
}

// loose lets all neighbours go on with their own lives who were in a play.
func (w *World) loose() {
	for _, f := range w.folk {
		f.hop, f.Z = 0, 0
		if f.staged {
			f.staged, f.talking, f.Unseen = false, false, false
			w.run(&f.Actor, true, f.live)
			w.assembleOne(f)
		}
	}
}

func (w *World) assembleOne(f *Folk) {
	st := f.now(w)
	x, y := w.stayPx(f, st)
	f.put(w.places[st.Place], x, y)
	f.home = [2]int{x, y}
}

// direct gives a neighbour a part in a play; loose ends it.
func (w *World) direct(f *Folk, do func(s *S)) {
	f.staged = true
	w.run(&f.Actor, true, do)
}

// verdict: how well it went, 0 to 3 stars; then the prizes.
func (s *S) verdict(f *Feast, q *finery, r *revel, n int) {
	w := s.W
	n = clamp(n, 0, 3)
	t := 0
	w.board = func(g *Game) { g.bigStars(W/2, 70, n, t) }
	w.g.Sound([]string{"no", "ok", "coin", "level"}[n])
	s.A.Dir = Front
	if n > 1 {
		w.fly(s.A, "confetti")
	}
	w.cheers(200)
	s.A.set = []string{"shrug", "clap", "cheer", "happy"}[n]
	for ; t < 110; t++ {
		s.Wait(1)
	}
	s.A.set = ""
	s.Say(q.Host, r.After[b2i(n > 1)])
	s.Hush()
	w.board = nil
	first := w.Daily["prize"] == 0
	if first {
		w.Daily["prize"] = 1
		w.earn(20 + 20*n)
		w.gain(15 + 10*n)
		w.give(q.Gift, 1+n/2, 2)
		w.feel(60, 0, 120)
	} else {
		w.earn(4 * n)
		w.feel(20, 0, 60)
	}
	year := w.Clock.Today().Y + 1
	if w.Flags["fest:"+f.ID] != year {
		w.Flags["fest:"+f.ID] = year
		w.stat("feasts")
		if q.Look != "" && !w.Looks[q.Look] {
			w.give("look:"+q.Look, 1, 0)
		}
		w.note(T(f.Name.En+". "+r.Diary.En, f.Name.Zh+"。"+r.Diary.Zh), "firework")
		s.A.Dir = Front
		s.Do("peace")
		if !w.g.Blind {
			w.selfie = newLens(w)
		}
		w.g.Sound("shutter")
		s.Wait(20)
	}
	for _, o := range w.folk {
		if o.Place == w.here && w.Friends[o.def.ID].Met && first {
			w.Friends[o.def.ID].P = min(100, w.Friends[o.def.ID].P+1)
		}
	}
}
