package game

import (
	"encoding/json"
	"fmt"
)

// Slots is the number of worlds that can be kept.
const Slots = 6

// Stack is a number of equal things; Q is their quality, 0..5 stars.
type Stack struct {
	ID string `json:"id"`
	N  int    `json:"n"`
	Q  int    `json:"q,omitempty"`
}

// Lot is a packet of seeds with three traits of 0..5 stars: how fast they grow, how large they become, how good they taste.
type Lot struct {
	Crop string `json:"c"`
	Gene [3]int `json:"g"`
	N    int    `json:"n"`
	Kept bool   `json:"k,omitempty"`
}

// Letter lies in the letter box or in the drawer.
type Letter struct {
	From string
	Text Tx
	Gift string `json:",omitempty"`
	N    int    `json:",omitempty"`
	Day  int
	Read bool `json:",omitempty"`
}

// Note is a line in his diary.
type Note struct {
	Day  int
	Text Tx
	Pic  string
}

// Found tells about the first one of its kind.
type Found struct {
	Day int `json:"d"`
	N   int `json:"n"`
	Max int `json:"m,omitempty"` // size in millimetres, or best number of stars
}

// Friend is what he and a neighbour have been through.
type Friend struct {
	P      int  // friendship, 0..100
	Met    bool // they have talked
	Day    int  // last day of a talk
	Gifted int  // last day of a gift
	Wish   string
	WishN  int
	Said   int // counts lines, so that nothing is said twice in a row
	Step   int // how far their story went
	Known  []string
}

// Drop is a thing that lies on the ground.
type Drop struct {
	ID    string `json:"id"`
	Place string `json:"p"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Q     int    `json:"q,omitempty"`
	t     int
}

// Painting is a picture he made: palette numbers, 64 x 44.
type Painting struct {
	Name string
	Day  int
	Star int
	P    []byte
	Own  bool   `json:",omitempty"` // painted when nobody was looking
	For  string `json:",omitempty"` // who has it now
}

// OutfitSet is a combination that the player has put together.
type OutfitSet struct {
	Name string
	Outfit
}

// RoomSave is a room as he furnished it.
type RoomSave struct {
	Wall, Floor string
	Pieces      []*Piece
}

// World is one life. The exported fields are the save.
type World struct {
	Ver     int
	Name    string
	Birth   [2]int // month and day of the player's birthday, 0: not told
	Seed    int
	Clock   Clock
	Seconds int   // played
	Seen    int64 // minute of the calendar when it was saved
	Stay    bool  // he waits where he is when nobody steers; otherwise he lives by himself

	Food, Rest, Fun  int // 0..1000
	Coins, XP, Level int
	Skill            [6]int
	Wear             Outfit
	Look             string
	Looks            map[string]bool
	Sets             []OutfitSet
	Bag              []Stack
	Seeds            []Lot
	SeedAt           int
	Hot              [8]string
	HotAt            int
	Tools            map[string]int // level of a tool

	At         string
	X, Y       int // pixels
	Plots      []*Plot
	Fields     int // how large the farm is
	Animals    []*Animal
	Rooms      map[string]*RoomSave
	Store      map[string]int // furniture that is not standing anywhere
	Friends    map[string]*Friend
	Mail       []Letter
	Diary      []Note
	Found      map[string]*Found
	Flags      map[string]int
	Daily      map[string]int // is forgotten at dawn
	Best       map[string]int
	Recipes    map[string]int // how often a dish was cooked; 0: known, never cooked
	Pictures   []Painting
	Draft      *draft      // stands on the easel, not finished
	Tank       []byte      // what is in the particle tank, see tank4.go
	Tonight    []stallPlan // the board of the night stall as it was the last time
	Lent       []Stack     // what lies ready behind its counter
	Count      map[string]int
	Drops      []Drop
	Trees      map[int]int // day when the fruit of a tree was taken
	Planted    []Drop      // trees he planted
	Sprinklers []Drop
	Crate      []Stack // to be sold tonight
	LastDay    int
	Photos     int
	Album      []string // names of the photographs
	Snaps      map[string]*Snap
	Dug        string // what is dug out of the mine today, see miner.go
	DugDay     int

	live
}

func (w *World) save(g *Game, slot int) {
	if w == nil || slot < 1 {
		return
	}
	w.stow()
	w.Seen = civil(g.In.Now)
	b, err := json.Marshal(w)
	if err == nil {
		err = g.Files.Write(slotName(slot), b)
	}
	if err != nil {
		g.Toast("", pick("Saving failed: ", "没能保存：")+err.Error())
	}
}

func slotName(n int) string { return fmt.Sprintf("world%d.json", n) }

// Head is what the list of worlds shows.
type Head struct {
	Name    string
	Clock   Clock
	Seconds int
	Coins   int
	Level   int
	Wear    Outfit
	At      string
	Food    int
}

func readHead(g *Game, slot int) *Head {
	b := g.Files.Read(slotName(slot))
	if b == nil {
		return nil
	}
	h := &Head{}
	if json.Unmarshal(b, h) != nil || h.Name == "" {
		return nil
	}
	return h
}

func readWorld(g *Game, slot int) *World {
	b := g.Files.Read(slotName(slot))
	if b == nil {
		return nil
	}
	w := &World{}
	if err := json.Unmarshal(b, w); err != nil {
		return nil
	}
	return w
}

// ---- the bag

func (w *World) count(id string) (n int) {
	for _, s := range w.Bag {
		if s.ID == id {
			n += s.N
		}
	}
	return
}

// tagged counts everything of a group.
func (w *World) tagged(tag string) (n int) {
	for _, s := range w.Bag {
		if i := Items[s.ID]; i != nil && i.Has(tag) {
			n += s.N
		}
	}
	return
}

// add puts things into the bag without a word.
func (w *World) add(id string, n, q int) {
	for i := range w.Bag {
		if w.Bag[i].ID == id && w.Bag[i].Q == q {
			w.Bag[i].N += n
			return
		}
	}
	w.Bag = append(w.Bag, Stack{id, n, q})
	for i := range w.Hot { // new things look for a free place in the belt
		if w.Hot[i] == id {
			return
		}
	}
}

// take removes n things, the worst first; false if there are not enough.
func (w *World) take(id string, n int) bool {
	if w.count(id) < n {
		return false
	}
	for ; n > 0; n-- {
		best := -1
		for i, s := range w.Bag {
			if s.ID == id && (best < 0 || s.Q < w.Bag[best].Q) {
				best = i
			}
		}
		w.drop(best, 1)
	}
	return true
}

// drop removes n things from a stack.
func (w *World) drop(at, n int) {
	if w.Bag[at].N -= n; w.Bag[at].N <= 0 {
		w.Bag = append(w.Bag[:at], w.Bag[at+1:]...)
	}
}

// give puts something into the right place with a message: "u:sofa" into the store, "look:chef" into the wardrobe, "seed:pea" into the box.
func (w *World) give(id string, n, q int) {
	if n < 1 {
		return
	}
	name := nameOf(id)
	switch kind, rest := kindOf(id); kind {
	case "u":
		w.Store[rest] += n
	case "look":
		if w.Looks[rest] {
			w.earn(20)
			return
		}
		w.Looks[rest] = true
	case "seed":
		w.addSeeds(rest, [3]int{1, 1, 1}, n)
	case "":
		if Items[id] == nil {
			return
		}
		w.add(id, n, q)
		w.find(id, q)
	}
	if n > 1 {
		name += " ×" + num(n)
	}
	w.g.Toast(id, name)
}

func kindOf(id string) (kind, rest string) {
	for i := range id {
		if id[i] == ':' {
			return id[:i], id[i+1:]
		}
	}
	return "", id
}

// find notes the first one of its kind.
func (w *World) find(id string, size int) bool {
	f := w.Found[id]
	if f == nil {
		w.Found[id] = &Found{Day: w.Clock.Day(), N: 1, Max: size}
		w.gain(3)
		return true
	}
	f.N++
	f.Max = max(f.Max, size)
	return false
}

func (w *World) earn(n int) {
	w.Coins += n
	w.Count["earned"] += max(0, n)
	if n > 0 {
		w.g.Sound("coin")
		w.g.Toast("coin", "+"+num(n))
	}
}

func (w *World) pay(n int) bool {
	if w.Coins < n {
		w.g.Sound("no")
		w.g.Toast("coin", pick("Not enough coins", "钱不够"))
		return false
	}
	w.Coins -= n
	w.g.Sound("coin")
	return true
}

func (w *World) gain(xp int) {
	w.XP += xp
	for w.XP >= w.Level*20+10 {
		w.XP -= w.Level*20 + 10
		w.Level++
		w.Coins += w.Level * 5
		w.g.Sound("level")
		w.g.Toast("medal", pick("Level ", "升到 ")+num(w.Level)+pick("", " 级")+"  +"+num(w.Level*5))
	}
}

// Skills in the order of World.Skill.
const (
	Coding = iota
	Cooking
	Fishing
	Crafting
	Farming
	Painter
)

var skillNames = [6]Tx{T("Coding", "编程"), T("Cooking", "烹饪"), T("Fishing", "钓鱼"), T("Crafting", "手工"), T("Farming", "种植"), T("Painting", "绘画")}

func (w *World) train(skill, n int) {
	old := w.rank(skill)
	w.Skill[skill] += n
	w.gain(max(1, n/2))
	if r := w.rank(skill); r > old {
		w.g.Sound("level")
		w.g.Toast("book", skillNames[skill].String()+pick(" level ", " ")+num(r)+pick("", " 级"))
	}
}

// rank of a skill, 1..10.
func (w *World) rank(skill int) int {
	r := 1
	for n := 12; r < 10 && w.Skill[skill] >= n; n += 12 + r*8 {
		r++
	}
	return r
}

func (w *World) feel(food, rest, fun int) {
	if !w.steered() && fun > 0 { // together it is more fun
		fun = (fun + 1) / 2
	}
	w.Food, w.Rest, w.Fun = clamp(w.Food+food, 0, 1000), clamp(w.Rest+rest, 0, 1000), clamp(w.Fun+fun, 0, 1000)
}
