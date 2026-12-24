package game

import (
	"slices"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// decor is how he furnishes his house: in the real room, in its real light. A piece is picked up, carried and put down; a drawer below
// holds what stands nowhere, wallpapers and floors. The world waits meanwhile.
type decor struct {
	room   int // number in homePlan
	t      int
	x, y   int    // where the hand is, or the foot of what it carries; pixels of the place
	off    [2]int // from the mouse to that foot
	sel    *Piece
	hold   *Piece
	was    Piece
	riders []rider // what stands on the piece that is carried
	fresh  bool    // it came out of the drawer
	row    string  // where it is held: back, front, top, wall, rug
	mouse  bool
	repeat int
	open   bool
	up     int // how far the drawer has come up, 0..drawerH
	tab    int
	l      computer
	camX   int // sixteenths
	camY   int
	past   []decorState
	home   *Place // where the player looked before
	hx, hy int
	say    string
	sayT   int
	wave   int
}

type rider struct {
	p  *Piece
	dx int
}

// decorState is a room before a change.
type decorState struct {
	room  string
	save  RoomSave
	store map[string]int
}

const drawerH = 152

type drawerTab struct {
	Name   Tx
	Groups string
}

var drawerTabs = []drawerTab{{T("Beds and seats", "坐卧"), "bed seat"}, {T("Tables", "桌柜"), "table shelf"}, {T("Kitchen and bath", "厨卫"), "kitchen wet"}, {T("Light and green", "灯和花草"), "light plant"}, {T("On the wall", "墙上"), "wall"}, {T("Work and play", "工作和玩"), "work fun"}, {T("Rugs and feasts", "地毯和节日"), "rug feast"},
	{T("Wallpaper", "墙纸"), "-wall"}, {T("Floor", "地板"), "-floor"}}

// newDecor begins in a room; "" is the one where he is.
func newDecor(g *Game, room string) Screen {
	w := g.W
	d := &decor{l: computer{top: map[string]int{}, sel: map[string]string{}}, home: w.here, hx: w.camX, hy: w.camY}
	if room == "" {
		hx, hy := w.hero.Px()
		if c := w.here.CellAt(hx, hy); c != nil && c.Mine {
			room = c.ID
		}
	}
	for i, r := range homePlan {
		if r.ID == room {
			d.room = i
		}
	}
	w.here = w.places["home"]
	c := d.cell(w)
	d.x, d.y = c.X+c.W/2, c.Floorline()-10
	tx, ty := d.aim(g, c)
	d.camX, d.camY = tx<<4, ty<<4
	return d
}

func (d *decor) cell(w *World) *Cell { return w.places["home"].House.Cells[d.room] }

func (d *decor) pieces(w *World) *RoomSave { return w.Rooms[homePlan[d.room].ID] }

// aim is where the camera wants to be.
func (d *decor) aim(g *Game, c *Cell) (int, int) {
	x := c.X + c.W/2
	if a, b := c.X-6+80, c.X+c.W+6-80; a < b {
		if x = clamp(d.x, a, b); d.mouse {
			x = a + (b-a)*clamp(g.In.MX, 0, W)/W
		}
	}
	return x, c.Y + 43
}

// footOf is the row of its foot or, on a wall, of its lower edge.
func footOf(c *Cell, q *Piece) int {
	switch rowOf(q) {
	case "wall":
		return c.Floorline() - q.Y
	case "top":
		return c.Floorline() + q.Y - q.On
	}
	return c.Floorline() + q.Y
}

// rowOf tells where a piece stands.
func rowOf(q *Piece) string {
	switch on := standsOn(q.ID); {
	case on == "rug":
		return "rug"
	case q.On > 0:
		return "top"
	case on == "wall" || q.Y > floorDeep+1:
		return "wall"
	case q.Y > floorDeep:
		return "front"
	}
	return "back"
}

func standsOn(id string) string {
	if f := pieceOf(id); f != nil {
		return f.On
	}
	if on := pieceSprite(id).On; on != "" {
		return on
	}
	return "floor"
}

// boxOf gives the rectangle that a piece covers, in pixels of the place.
func boxOf(c *Cell, q *Piece) (x, y, w, h int) {
	p := pieceSprite(q.ID).F[0]
	bx, by, bw, bh := p.Bounds()
	x = c.X + q.X - p.AX + bx
	if q.Flip {
		x = c.X + q.X + p.AX - bx - bw + 1
	}
	y = c.Floorline() + q.Y - p.AY + by
	switch rowOf(q) {
	case "wall":
		y = c.Floorline() - q.Y - p.AY + by
	case "top":
		y -= q.On
	}
	return x, y, bw, bh
}

// topSpan gives the part of a piece on which small things can stand.
func topSpan(q *Piece) (a, b int) {
	t := pieceSprite(q.ID).Top
	if len(t) != 4 || q.On > 0 {
		return 0, 0
	}
	if a = q.X + t[0]; q.Flip {
		a = q.X - t[0] - t[2]
	}
	return a, a + t[2]
}

// host finds the table below a point: x in the room, y the row on which something would stand.
func (d *decor) host(w *World, x, y int) (h *Piece) {
	c, far := d.cell(w), 1<<30
	for _, q := range d.pieces(w).Pieces {
		if a, b := topSpan(q); b > a && x >= a && x < b && (rowOf(q) == "back" || rowOf(q) == "front") {
			if n := abs(footOf(c, q) - topOf(q) - y); n < far {
				h, far = q, n
			}
		}
	}
	return
}

// fits tells why something cannot stand where it is; "" if it can.
func (d *decor) fits(w *World, q *Piece) string {
	c := d.cell(w)
	row := rowOf(q)
	x, y, bw, bh := boxOf(c, q)
	if row != "rug" && (x < c.X-1 || x+bw > c.X+c.W+1) || q.X < 6 || q.X > c.W-6 { // a mat may lie half in the doorway
		return pick("The wall is in the way.", "碰到墙了。")
	}
	if row == "wall" && (y < c.Y-2 || y+bh > c.Floorline()-1) {
		return pick("Too high or too low.", "太高或者太低了。")
	}
	if row == "back" || row == "wall" {
		for _, l := range w.places["home"].House.Ladders {
			if (l[1] > c.Y && l[1] <= c.Y+c.H || l[2] > c.Y && l[2] <= c.Y+c.H) && x < l[0]+8 && x+bw > l[0]-8 {
				return pick("That would block the ladder.", "会挡住梯子。")
			}
		}
	}
	if c.ID == "lab" && (row == "back" || row == "wall") && x < c.X+doorX+20 && x+bw > c.X+doorX-20 {
		return pick("The round door does not like that.", "圆门前面得空着。")
	}
	if row == "top" {
		a := d.host(w, q.X, footOf(c, q))
		if a == nil {
			return pick("There is no table below it.", "下面没有桌子。")
		}
	}
	for _, o := range d.pieces(w).Pieces {
		if o == q || rowOf(o) != row || row == "rug" {
			continue
		}
		ox, oy, ow, oh := boxOf(c, o)
		in := 3
		if row == "wall" {
			in = 1
		}
		if x+in < ox+ow-in && ox+in < x+bw-in && (row != "wall" || y+1 < oy+oh-1 && oy+1 < y+bh-1) {
			return pick("Something else is there.", "那里已经有东西了。")
		}
	}
	return ""
}

func (d *decor) tell(s string) { d.say, d.sayT = s, 110 }

// keep remembers the room, so that one step can be taken back.
func (d *decor) keep(w *World) {
	r := d.pieces(w)
	s := decorState{room: homePlan[d.room].ID, save: RoomSave{Wall: r.Wall, Floor: r.Floor}, store: map[string]int{}}
	for _, q := range r.Pieces {
		o := *q
		s.save.Pieces = append(s.save.Pieces, &o)
	}
	for k, v := range w.Store {
		s.store[k] = v
	}
	if d.past = append(d.past, s); len(d.past) > 60 {
		d.past = d.past[1:]
	}
}

func (d *decor) undo(w *World) {
	if len(d.past) == 0 {
		w.g.Sound("no")
		return
	}
	s := d.past[len(d.past)-1]
	d.past = d.past[:len(d.past)-1]
	for i, r := range homePlan {
		if r.ID == s.room {
			d.room = i
		}
	}
	w.Rooms[s.room] = &s.save
	w.Store = s.store
	d.hold, d.riders, d.sel = nil, nil, nil
	w.rebuildHome()
	w.g.Sound("paper")
}

// grab takes a piece out of the room, with everything that stands on it.
func (d *decor) grab(w *World, q *Piece) {
	d.keep(w)
	r := d.pieces(w)
	d.hold, d.was, d.fresh, d.riders, d.row = q, *q, false, nil, rowOf(q)
	if a, b := topSpan(q); b > a && (d.row == "back" || d.row == "front") {
		for _, o := range r.Pieces {
			if o.On > 0 && o.Y == q.Y && o.X >= a && o.X < b {
				d.riders = append(d.riders, rider{o, o.X - q.X})
			}
		}
	}
	r.Pieces = slices.DeleteFunc(r.Pieces, func(o *Piece) bool {
		return o == q || slices.ContainsFunc(d.riders, func(k rider) bool { return k.p == o })
	})
	d.x = d.cell(w).X + q.X
	w.rebuildHome()
	w.g.Sound("pick")
}

// follow brings what is carried to where the hand is.
func (d *decor) follow(w *World) {
	q, c := d.hold, d.cell(w)
	q.X = clamp(d.x-c.X, 0, c.W) &^ 1
	q.On = 0
	switch d.row {
	case "rug":
		q.Y = 13
	case "wall":
		q.Y = clamp(c.Floorline()-d.y, 4, c.H)
		p := pieceSprite(q.ID).F[0]
		q.Y = max(q.Y, 8+floorDeep*b2i(p.H-p.AY < 3 && standsOn(q.ID) != "wall"))
	case "front":
		q.Y = floorDeep + 1
	case "top":
		if h := d.host(w, q.X, d.y); h != nil {
			q.Y, q.On = h.Y, topOf(h)
		} else {
			q.Y = 6
		}
	default:
		q.Y = 6
	}
	for _, r := range d.riders {
		r.p.X, r.p.Y, r.p.On = q.X+r.dx, q.Y, topOf(q)
		if q.Flip != d.was.Flip {
			r.p.X = q.X - r.dx
		}
	}
}

// release puts down what is carried, if there is room.
func (d *decor) release(w *World) {
	if t := d.fits(w, d.hold); t != "" {
		w.g.Sound("no")
		d.tell(t)
		return
	}
	r := d.pieces(w)
	r.Pieces = append(r.Pieces, d.hold)
	for _, k := range d.riders {
		r.Pieces = append(r.Pieces, k.p)
	}
	d.sel, d.hold, d.riders = d.hold, nil, nil
	d.wave = 14
	w.rebuildHome()
	w.g.Sound("land")
}

// store puts what is carried into the drawer.
func (d *decor) store(w *World) {
	w.Store[d.hold.ID]++
	for _, k := range d.riders {
		w.Store[k.p.ID]++
	}
	d.hold, d.riders, d.sel = nil, nil, nil
	w.g.Sound("pop")
}

func (d *decor) turn(w *World, by int) {
	for range homePlan {
		d.room = mod(d.room+by, len(homePlan))
		if !d.cell(w).Shut {
			break
		}
	}
	c := d.cell(w)
	d.x, d.y, d.sel = c.X+c.W/2, c.Floorline()-10, nil
	w.g.Sound("page")
}

// find gives the piece at a point of the place: the one that is drawn last.
func (d *decor) find(w *World, x, y int) *Piece {
	p, room := w.places["home"], d.pieces(w)
	for i := len(p.Things) - 1; i >= 0; i-- {
		q := p.Things[i].Piece
		if q == nil || !slices.Contains(room.Pieces, q) {
			continue
		}
		bx, by, bw, bh := boxOf(d.cell(w), q)
		if x >= bx && x < bx+bw && y >= by && y < by+bh {
			f := pieceSprite(q.ID).F[0]
			u := x - (d.cell(w).X + q.X) + f.AX
			if q.Flip {
				u = d.cell(w).X + q.X + f.AX - x
			}
			_, y0, _, _ := f.Bounds()
			if f.Get(u, y-by+y0) != 0 || bw < 14 {
				return q
			}
		}
	}
	return nil
}

// next finds the piece that lies in a direction.
func (d *decor) next(w *World, dx, dy int) {
	c := d.cell(w)
	cx, cy := d.x, d.y
	if d.sel != nil {
		x, y, bw, bh := boxOf(c, d.sel)
		cx, cy = x+bw/2, y+bh/2
	}
	best, at := 1<<30, (*Piece)(nil)
	for _, q := range d.pieces(w).Pieces {
		if q == d.sel {
			continue
		}
		x, y, bw, bh := boxOf(c, q)
		u, v := x+bw/2-cx, y+bh/2-cy
		along, across := u*dx+v*dy, abs(u*dy)+abs(v*dx)
		if along <= 0 {
			continue
		}
		if n := along + across*2; n < best {
			best, at = n, q
		}
	}
	if at == nil {
		return
	}
	d.sel = at
	x, y, bw, bh := boxOf(c, at)
	d.x, d.y = x+bw/2, y+bh/2
	w.g.Sound("tick")
}

// Run paints the room, moves the hand and shows the drawer.
func (d *decor) Run(g *Game, on bool) {
	w, in, u, c := g.W, g.In, &g.ui, g.C
	d.t++
	room := d.cell(w)
	tx, ty := d.aim(g, room)
	for i, t := range [2]int{tx << 4, ty << 4} { // the camera glides, also from floor to floor
		v := [2]*int{&d.camX, &d.camY}[i]
		if n := t - *v; abs(n) < 8 {
			*v = t
		} else {
			*v += n/7 + sgn(n)
		}
	}
	w.camX, w.camY = d.camX>>4, d.camY>>4
	w.paint(c)

	if on {
		d.mouse = d.mouse && in.Held == 0 || in.MMoved || in.MHit != 0
	}
	over := d.up > 0 && in.MY > H-32-d.up || in.MY > H-32
	if on && !d.open && d.up == 0 {
		d.hands(g, w, over)
	}
	d.marks(g, w)

	// the drawer
	if d.open {
		d.up = min(drawerH, d.up+22)
	} else {
		d.up = max(0, d.up-26)
	}
	u.begin("decor"+num(d.tab), on && d.open)
	if d.up > 0 {
		d.drawer(g, w, H-32-d.up, on)
	}
	d.strip(g, w, on)
	u.end()
}

// hands reads the keys and the mouse while the drawer is shut.
func (d *decor) hands(g *Game, w *World, over bool) {
	in, c := g.In, d.cell(w)
	if d.mouse && !over {
		d.x, d.y = g.view.Point(in.MX, in.MY)
		if d.hold != nil {
			d.x, d.y = d.x+d.off[0], d.y+d.off[1]
			switch on := standsOn(d.hold.ID); {
			case on == "wall":
			case on == "table" && d.y < c.Floorline()+2 && d.host(w, d.x-c.X, d.y) != nil:
				d.row = "top"
			case on == "rug":
			case d.y > c.Floorline()+13:
				d.row = "front"
			default:
				d.row = "back"
			}
		} else {
			d.sel = d.find(w, d.x, d.y)
		}
	} else if !d.mouse {
		dx, dy := b2i(in.Is(KRight))-b2i(in.Is(KLeft)), b2i(in.Is(KDown))-b2i(in.Is(KUp))
		if dx == 0 && dy == 0 {
			d.repeat = 0
		} else {
			d.repeat++
		}
		switch {
		case d.hold == nil:
			switch {
			case in.Rep(KLeft):
				d.next(w, -1, 0)
			case in.Rep(KRight):
				d.next(w, 1, 0)
			case in.Rep(KUp):
				d.next(w, 0, -1)
			case in.Rep(KDown):
				d.next(w, 0, 1)
			}
		default:
			step := 0
			if d.repeat == 1 || d.repeat > 12 {
				step = 2
			}
			d.x = clamp(d.x+dx*step, c.X, c.X+c.W)
			if d.row == "wall" {
				d.y = clamp(d.y+dy*step, c.Y, c.Floorline()-8)
			} else if d.repeat == 1 && dy != 0 && d.row != "rug" {
				rows := []string{"back", "front"}
				if standsOn(d.hold.ID) == "table" {
					rows = []string{"top", "back", "front"}
				}
				i := clamp(slices.Index(rows, d.row)+dy, 0, len(rows)-1)
				d.row = rows[i]
				g.Sound("tick")
			}
		}
	}
	if d.hold != nil {
		if on := standsOn(d.hold.ID); on == "rug" || on == "wall" {
			d.row = on
		}
		d.follow(w)
	}
	click := d.mouse && !over && in.MHit&1 != 0
	switch {
	case in.Press(KA) || click:
		if d.hold != nil {
			d.release(w)
		} else if d.sel != nil {
			q := d.sel
			mx, my := g.view.Point(in.MX, in.MY)
			d.off = [2]int{c.X + q.X - mx, footOf(c, q) - my}
			d.y = footOf(c, q)
			d.grab(w, q)
		}
	case in.Press(KTool) || d.mouse && !over && in.MHit&2 != 0:
		q := d.hold
		if q == nil && d.sel != nil {
			d.keep(w)
			d.sel.Flip = !d.sel.Flip
			w.rebuildHome()
		} else if q != nil {
			q.Flip = !q.Flip
			d.follow(w)
		}
		g.Sound("swish")
	case in.Press(KBag):
		if d.hold != nil {
			d.store(w)
		} else {
			d.open = true
			g.Sound("tab")
		}
	case in.Press(KZ) && d.hold == nil:
		d.undo(w)
	case in.Press(KPrev) && d.hold == nil:
		d.turn(w, -1)
	case in.Press(KNext) && d.hold == nil:
		d.turn(w, 1)
	case in.Press(KB) || in.Press(KMenu):
		switch {
		case d.hold == nil:
			d.leave(g, w)
		case d.fresh:
			d.store(w)
		default: // back to where it was
			*d.hold = d.was
			for _, k := range d.riders {
				k.p.X, k.p.Y, k.p.On = d.was.X+k.dx, d.was.Y, topOf(d.hold)
			}
			r := d.pieces(w)
			r.Pieces = append(r.Pieces, d.hold)
			for _, k := range d.riders {
				r.Pieces = append(r.Pieces, k.p)
			}
			d.hold, d.riders = nil, nil
			w.rebuildHome()
			g.Sound("back")
		}
	}
}

func (d *decor) leave(g *Game, w *World) {
	h := &w.hero.Actor
	home := w.places["home"]
	if h.Place == home {
		w.here = home
		if x, y := h.Px(); !home.Free(x, y, 12) && !w.hero.busy() {
			x, y = home.Near(x, y, 12)
			h.put(home, x, y)
		}
	} else {
		w.here = d.home
	}
	w.camX, w.camY, w.camAt = d.hx, d.hy, nil
	w.near = nil
	w.Count["furnished"]++
	g.Sound("back")
	g.Pop()
}

// marks draws the frame round the chosen piece and what is being carried.
func (d *decor) marks(g *Game, w *World) {
	v, c, room := g.view, g.C, d.cell(w)
	if d.wave > 0 {
		d.wave--
	}
	frame := func(q *Piece, col uint8, out int) {
		x, y, bw, bh := boxOf(room, q)
		x0, y0 := v.SX(x)*2-4-out, v.SY(y)*2-4-out
		x1, y1 := v.SX(x+bw)*2+4+out, v.SY(y+bh)*2+4+out
		n := clamp(min(x1-x0, y1-y0)/4, 6, 16) &^ 1
		for _, k := range [4][4]int{{x0, y0, 1, 1}, {x1, y0, -1, 1}, {x0, y1, 1, -1}, {x1, y1, -1, -1}} {
			ax, ay := k[0], k[1]
			if k[2] < 0 {
				c.Rect(ax-n, ay-2*b2i(k[3] < 0), n, 2, col)
				c.Rect(ax-2, ay-n*b2i(k[3] < 0), 2, n, col)
			} else {
				c.Rect(ax, ay-2*b2i(k[3] < 0), n, 2, col)
				c.Rect(ax, ay-n*b2i(k[3] < 0), 2, n, col)
			}
		}
	}
	if d.hold == nil {
		if d.sel != nil && !d.open {
			out := (px.Sin(d.t*4) + 16384) >> 14 * 2
			if d.wave > 0 {
				out = d.wave
			}
			frame(d.sel, px.Gold[5], out)
			x, y, bw, _ := boxOf(room, d.sel)
			s := nameOf("u:" + d.sel.ID)
			tw := px.Text12.Width(s) + 12
			lx := clamp(v.SX(x+bw/2)*2-tw/2, 4, W-tw-4)
			ly := max(4, v.SY(y)*2-28)
			g.block(lx, ly, tw, 18, px.Ink[1], 1)
			px.Text12.Text(c, lx+6, ly+2, s, px.Wood[8], -1)
		}
		return
	}
	bad := d.fits(w, d.hold) != ""
	draw := func(q *Piece) {
		p := pieceSprite(q.ID).F[0]
		x, y := room.X+q.X, room.Floorline()+q.Y
		switch rowOf(q) {
		case "wall":
			y = room.Floorline() - q.Y
		case "top":
			y -= q.On
		}
		o := px.Opt{W: p.W * 4, H: p.H * 4, Flip: q.Flip}
		if bad {
			o.Tint, o.TintA = px.RGB(214, 60, 60), 120
		}
		c.Draw(p, v.SX(x)*2, v.SY(y)*2-6, o)
	}
	x, y, bw, bh := boxOf(room, d.hold)
	if row := rowOf(d.hold); row == "wall" {
		c.Glaze(v.SX(x)*2+6, v.SY(y)*2+6, bw*4, bh*4, px.RGB(20, 12, 30), 70)
	} else if row != "rug" {
		c.Glaze(v.SX(x)*2+4, v.SY(y+bh)*2-2, bw*4-8, 8, px.RGB(20, 12, 30), 110)
	}
	draw(d.hold)
	for _, k := range d.riders {
		draw(k.p)
	}
	col := px.Mint[3]
	if bad {
		col = px.Red[4]
	}
	frame(d.hold, col, 2)
}

// strip is the line with the keys at the bottom.
func (d *decor) strip(g *Game, w *World, on bool) {
	c, u, in := g.C, &g.ui, g.In
	y := H - 32
	c.Rect(0, y, W, 32, px.Wood[1])
	c.Rect(0, y, W, 2, px.Wood[3])
	name := homePlan[d.room].Name.String()
	hit := func(k Btn, x int, label string) (int, bool) { // a key with a label; both can be clicked
		kw := capWidth(g.keyName(k))
		all := kw + 6
		if label != "" {
			all += px.Text12.Width(label) + 14
		}
		over := on && in.in(x-2, y+4, all, 26)
		g.keyCap(x, y+9, g.keyName(k), over && in.MHeld&1 != 0 || in.Is(k))
		col := px.Wood[7]
		if over {
			u.point, col = true, px.Gold[5]
		}
		px.Text12.Text(c, x+kw+6, y+10, label, col, -1)
		return x + all, over && in.MHit&1 != 0
	}
	x, used := 12, false
	if d.hold == nil && !d.open {
		if x, used = hit(KPrev, x, ""); used {
			d.turn(w, -1)
		}
		px.Text12.Center(c, x, y+10, 84, name, px.Gold[5])
		x += 88
		if x, used = hit(KNext, x, ""); used {
			d.turn(w, 1)
		}
	} else {
		px.Text12.Text(c, x, y+10, name, px.Gold[5], -1)
		x += 122
	}
	x = 154
	if d.sayT > 0 {
		d.sayT--
		px.Text12.Text(c, x, y+10, d.say, px.Red[6], -1)
		if d.hold != nil {
			return
		}
		x += px.Text12.Width(d.say) + 16
	}
	switch {
	case d.open:
		if x, used = hit(KA, x, pick("Take out", "拿出来")); used {
			used = false
		}
		if _, used = hit(KBag, x, pick("Close the drawer", "关上抽屉")); used {
			d.open = false
		}
	case d.hold != nil:
		x, _ = hit(KA, x, pick("Put down", "放下"))
		if x, used = hit(KTool, x, pick("Turn round", "翻面")); used {
			d.hold.Flip = !d.hold.Flip
			d.follow(w)
		}
		if x, used = hit(KBag, x, pick("Into the drawer", "收进抽屉")); used {
			d.store(w)
			return
		}
		hit(KMenu, x, pick("Put it back", "放回原处"))
	default:
		if d.sel != nil {
			x, _ = hit(KA, x, pick("Pick up", "拿起来"))
			x, _ = hit(KTool, x, pick("Turn round", "翻面"))
		}
		if x, used = hit(KBag, x, pick("Drawer", "抽屉")); used {
			d.open = true
			g.Sound("tab")
		}
		if len(d.past) > 0 {
			if x, used = hit(KZ, x, pick("Undo", "撤销")); used {
				d.undo(w)
			}
		}
		if _, used = hit(KMenu, x, pick("Done", "完成")); used {
			d.leave(g, w)
		}
	}
}

// drawer shows what stands nowhere, and the wallpapers and floors that he owns.
func (d *decor) drawer(g *Game, w *World, y int, on bool) {
	c, u := g.C, &g.ui
	c.Glaze(0, y-6, W, 6, px.RGB(20, 12, 30), 90)
	c.Rect(0, y, W, drawerH, cPaper)
	c.Rect(0, y, W, 2, cEdge)
	names := make([]string, len(drawerTabs))
	for i, t := range drawerTabs {
		names[i] = t.Name.String()
	}
	if u.Tabs(12, y+6, W-24, &d.tab, names...) {
		d.restore(w)
	}
	t := drawerTabs[d.tab]
	var l []string
	room := d.pieces(w)
	switch t.Groups {
	case "-wall":
		for _, s := range wallStyles {
			if w.owns("wall:" + s.ID) {
				l = append(l, "wall:"+s.ID)
			}
		}
	case "-floor":
		for _, s := range floorStyles {
			if w.owns("floor:" + s.ID) {
				l = append(l, "floor:"+s.ID)
			}
		}
	default:
		for _, f := range furnitureOrder {
			if w.Store[f.ID] > 0 && strings.Contains(" "+t.Groups+" ", " "+f.Group+" ") {
				l = append(l, "u:"+f.ID)
			}
		}
		if strings.Contains(" "+t.Groups+" ", " wall ") {
			for _, id := range w.ownPictures() {
				l = append(l, "u:"+id)
			}
		}
	}
	key := "draw" + num(d.tab)
	gy := y + 34
	at, used := d.l.tiles(g, key, 14, gy, 11, 2, 55, 46, len(l), func(i, x, y int) (hot, hit bool) {
		hot, hit = u.Area(key+":"+num(i), x, y, 52, 42)
		fill := px.Wood[7]
		_, rest := kindOf(l[i])
		if l[i] == "wall:"+room.Wall || l[i] == "floor:"+room.Floor {
			fill = px.Gold[5]
		}
		g.block(x, y, 52, 42, fill, 1)
		if kind, _ := kindOf(rest); kind == "photo" || kind == "painting" { // the picture itself
			f := pieceOf(rest).S.F[0]
			h := 34
			wd := min(46, f.W*h/f.H)
			c.Rect(x+26-wd/2-2, y+2, wd+4, h+4, px.Wood[3])
			if q := w.hung(rest, wd, h); q != nil {
				g.paste(q, x+26-wd/2, y+4)
			}
		} else {
			g.stand(l[i], x+26, y+39-2*b2i(hot), 48, 36, 2, px.Opt{})
		}
		if n := w.Store[rest]; n > 1 && l[i][0] == 'u' {
			px.Text10.Outlined(c, x+48-px.Text10.Width(num(n)), y+30, num(n), px.Grey[7], cEdge)
		}
		return
	})
	cell := d.cell(w)
	ty := y + drawerH - 22
	if at < 0 || at >= len(l) {
		d.restore(w)
	}
	switch {
	case len(l) == 0:
		px.Text12.Center(c, 0, gy+36, W, pick("Nothing of this kind is in the drawer. Pagu sells furniture, and the workbench makes it.", "抽屉里没有这一类。帕古那里能买，手工台也能做。"), cDim)
	case at >= 0:
		id := l[at]
		kind, rest := kindOf(id)
		g.text(16, ty, nameOf(id))
		switch kind {
		case "wall": // it is on the wall as soon as one looks at it
			cell.Wall, cell.Floor = rest, room.Floor
		case "floor":
			cell.Floor, cell.Wall = rest, room.Wall
		default:
			if f := pieceOf(rest); f != nil && f.Use != "" && uses[f.Use] != nil {
				px.Text12.Text(c, 24+px.Text12.Width(nameOf(id)), ty, uses[f.Use].Hint.String(), cDim, -1)
			}
		}
	}
	if used >= 0 {
		kind, rest := kindOf(l[used])
		switch kind {
		case "wall":
			d.keep(w)
			room.Wall = rest
			g.Sound("paint")
		case "floor":
			d.keep(w)
			room.Floor = rest
			g.Sound("paint")
		default:
			d.keep(w)
			w.Store[rest]--
			d.hold, d.fresh, d.riders = &Piece{ID: rest}, true, nil
			switch on := standsOn(rest); on {
			case "wall", "rug":
				d.row = on
			case "table":
				d.row = "top"
			default:
				d.row = "back"
			}
			d.x, d.y = cell.X+cell.W/2, cell.Floorline()-34
			if d.row == "top" { // onto the first table
				d.row = "back"
				for _, q := range room.Pieces {
					if a, b := topSpan(q); b > a && rowOf(q) == "back" {
						d.x, d.row = cell.X+(a+b)/2, "top"
						break
					}
				}
			}
			d.was = Piece{}
			p := pieceSprite(rest).F[0]
			_, by, _, bh := p.Bounds()
			d.off = [2]int{0, p.AY - by - bh/2}
			d.follow(w)
			d.open = false
			g.Sound("pick")
		}
	}
	if on && d.up == drawerH && (g.In.Press(KB) || g.In.Press(KMenu) || g.In.Press(KBag) || g.In.MHit&1 != 0 && g.In.MY < y) {
		d.open = false
		d.restore(w)
		g.Sound("back")
	}
}

// restore takes away what was only tried on.
func (d *decor) restore(w *World) {
	c, r := d.cell(w), d.pieces(w)
	c.Wall, c.Floor = r.Wall, r.Floor
}

// ---- the page of the computer: his house as a doll's house

func (p *computer) arrange(g *Game, w *World, x, y, wd, ht int) {
	c, u := g.C, &g.ui
	home := w.places["home"]
	h := home.House
	if k := h.look(); h.pic == nil || h.key != k {
		h.pic, h.key = paintHouse(home), k
	}
	ox, oy := x+2, y
	g.block(x, y, wd, ht-24, px.Sea[5], 1)
	off := c.Clip(x+2, y+2, wd-4, ht-28)
	c.Rect(x, oy+212, wd, ht, px.Green[4])
	c.Rect(x, oy+212, wd, 2, px.Green[5])
	c.Draw(h.pic, ox, oy, px.Opt{})
	for _, t := range home.Things {
		c.Draw(t.S.At(g.T+t.Phase), ox+t.X, oy+t.Y-t.Lift, px.Opt{Flip: t.Flip})
	}
	if a := &w.hero.Actor; a.Place == home && !a.Unseen {
		ax, ay := a.Px()
		c.Draw(wearPic(w.Wear), ox+ax, oy+ay, px.Opt{})
	}
	off()
	n := 0
	for _, k := range w.Store {
		n += k
	}
	tip := pick("Choose a room. ", "选一间房。") + num(n) + pick(" pieces are in the drawer.", " 件家具还在抽屉里。")
	for i, k := range h.Cells {
		if k.Shut {
			c.Glaze(ox+k.X, oy+k.Y, k.W, k.H, px.RGB(22, 14, 38), 150)
			s := pick("Bolt builds it: ", "螺丝可以盖：") + num(homePlan[i].Price)
			px.Text12.Center(c, ox+k.X, oy+k.Y+32, k.W, s, px.Wood[8])
			continue
		}
		hot, hit := u.Area("room"+num(i), ox+k.X-2, oy+k.Y-2, k.W+4, k.H+4)
		if hot {
			tip = k.Name.String() + pick(": furnish it, ", "：布置这里，还有 ") + num(n) + pick(" pieces are in the drawer", " 件家具在抽屉里")
		} else {
			c.Glaze(ox+k.X, oy+k.Y, k.W, k.H, px.RGB(22, 14, 38), 40)
		}
		if hit {
			id := k.ID
			g.Pop()
			g.Push(newDecor(g, id))
			g.Sound("page")
			return
		}
	}
	px.Text12.Text(c, x, y+ht-16, tip, cInk, -1)
}
