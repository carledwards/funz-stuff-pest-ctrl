package main

import "math"

// The kitchen is a grid of cells ten centimetres across; heights use the same
// unit. It is one room at every size: only your eyes move.
const (
	houseW, houseH = 56, 42
	ceiling        = 24.0
)

// Cell is a column of space. Most furniture has a gap under it, so a cell can
// also hold a slab, which is solid from Lo to Hi.
type Cell struct {
	Ch     byte
	Solid  bool
	Floor  float64
	Lo, Hi float64
	Sun    bool
	Web    bool // the spider has been here
	Kind   byte // which of the traps this is part of
	Room   byte // 0 is the kitchen, 1 the living room
}

func (c *Cell) slab() bool { return c.Hi > 0 }

type House struct{ Cells []Cell }

// box fills a block of cells, and leaves the light as it was.
func (h *House) box(x0, y0, x1, y1 int, c Cell) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			was := h.At(x, y)
			c.Sun, c.Room = was.Sun, was.Room
			h.Cells[y*houseW+x] = c
		}
	}
}

// seat is a slab on four legs.
func (h *House) seat(x0, y0, x1, y1 int, c Cell, leg byte) {
	h.box(x0, y0, x1, y1, c)
	c.Ch, c.Floor = leg, c.Lo
	for _, p := range [][2]int{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		h.box(p[0], p[1], p[0], p[1], c)
	}
}

func newHouse(job int) *House {
	h := &House{Cells: make([]Cell, houseW*houseH)}
	for i := range h.Cells {
		h.Cells[i].Room = byte(job)
	}
	box := h.box
	box(0, 0, houseW-1, houseH-1, Cell{Ch: '#', Solid: true})
	box(1, 1, houseW-2, houseH-2, Cell{Ch: '.'})
	for y := 7; y < 24; y++ { // light from the window falls across the floor
		for x := 9 + (y-7)/3; x < 17+(y-7)/3; x++ {
			h.At(x, y).Sun = true
		}
	}
	box(13, 0, 20, 0, Cell{Ch: 'W', Solid: true})
	box(44, 41, 49, 41, Cell{Ch: 'E', Solid: true})
	if job == 1 {
		h.lounge()
	} else {
		h.kitchen()
	}
	return h
}

func (h *House) kitchen() {
	box, seat := h.box, h.seat
	box(55, 24, 55, 24, Cell{Ch: 'O', Solid: true})
	box(1, 1, 30, 6, Cell{Ch: 'C', Lo: 1, Hi: 9}) // cupboards
	box(1, 7, 5, 20, Cell{Ch: 'C', Lo: 1, Hi: 9})
	box(31, 1, 36, 6, Cell{Ch: 'S', Lo: 1, Hi: 9})    // the stove
	box(44, 1, 49, 6, Cell{Ch: 'F', Lo: 0.8, Hi: 18}) // the fridge
	seat(20, 18, 32, 25, Cell{Ch: 'T', Lo: 6.8, Hi: 7.4}, 'L')
	for _, p := range [][2]int{{20, 18}, {32, 18}, {20, 25}, {32, 25}} { // the legs stand in a little
		box(p[0], p[1], p[0], p[1], Cell{Ch: 'T', Lo: 6.8, Hi: 7.4})
	}
	for _, p := range [][2]int{{21, 19}, {31, 19}, {21, 24}, {31, 24}} {
		box(p[0], p[1], p[0], p[1], Cell{Ch: 'L', Floor: 6.8, Lo: 6.8, Hi: 7.4})
	}
	seat(24, 27, 27, 30, Cell{Ch: 'H', Lo: 4.2, Hi: 4.7}, 'L')
	box(24, 30, 27, 30, Cell{Ch: 'H', Lo: 4.2, Hi: 9})
	seat(34, 20, 37, 23, Cell{Ch: 'H', Lo: 4.2, Hi: 4.7}, 'L')
	box(37, 20, 37, 23, Cell{Ch: 'H', Lo: 4.2, Hi: 9})
	for _, p := range [][2]int{{24, 30}, {27, 30}, {37, 20}, {37, 23}} {
		box(p[0], p[1], p[0], p[1], Cell{Ch: 'L', Floor: 4.2, Lo: 4.2, Hi: 9})
	}
	box(13, 12, 15, 13, Cell{Ch: 'b', Floor: 0.5}) // the cat's bowl
	box(38, 10, 40, 11, Cell{Ch: 'c', Floor: 1.3}) // cereal, fallen over
	box(12, 28, 14, 29, Cell{Ch: 'B', Floor: 1.2}) // cookery books
	box(1, 34, 7, 34, Cell{Ch: 'X', Floor: 2.4})   // the trap
	box(1, 39, 7, 39, Cell{Ch: 'X', Floor: 2.4})
	box(1, 35, 2, 38, Cell{Ch: 'X', Floor: 2.4})
	box(3, 35, 7, 38, Cell{Ch: 't', Lo: 2.3, Hi: 2.5})
}

// lounge is the living room, with a planter big enough to get lost in.
func (h *House) lounge() {
	h.box(6, 1, 26, 2, Cell{Ch: 'Y', Lo: 1.2, Hi: 9}) // the sofa
	h.box(6, 3, 26, 7, Cell{Ch: 'Y', Lo: 1.2, Hi: 4.4})
	for y := 24; y < 34; y++ {
		for x := 20; x < 44; x++ {
			h.At(x, y).Ch = 'r'
		}
	}
	h.seat(24, 18, 33, 22, Cell{Ch: 'T', Lo: 4, Hi: 4.5}, 'L') // a low table

	const cx, cy, wide = 40.5, 14.5, 8.0 // the planter
	for y := 5; y < 25; y++ {
		for x := 31; x < 51; x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			switch {
			case d <= wide-1:
				h.box(x, y, x, y, Cell{Ch: 'D', Floor: 2.6 + 0.2*noise(x/2, y/2)})
			case d <= wide+0.2:
				h.box(x, y, x, y, Cell{Ch: 'P', Floor: 2.9})
			}
		}
	}
	leaf := func(x0, y0, x1, y1 int, lo float64) {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if (x == x0 || x == x1) && (y == y0 || y == y1) {
					continue // rounded off
				}
				if c := h.At(x, y); c.Ch == 'D' || c.Ch == 'P' || c.Ch == '.' {
					c.Lo, c.Hi = lo, lo+0.25
				}
			}
		}
	}
	leaf(34, 8, 39, 12, 5.2)
	leaf(41, 7, 46, 11, 6.4)
	leaf(36, 16, 41, 21, 5.8)
	leaf(43, 16, 48, 20, 4.9)
	leaf(35, 13, 38, 15, 7.4)
	leaf(41, 12, 44, 14, 7.8)
	for _, p := range [][3]int{{39, 12, 9}, {40, 15, 10}, {43, 11, 7}, {37, 17, 6}, {44, 18, 5}, {36, 10, 6}, {41, 19, 6}} {
		h.box(p[0], p[1], p[0], p[1], Cell{Ch: 'K', Floor: float64(p[2])})
	}
	for i := 0; i < 11; i++ { // a ruler leans on the rim
		h.box(31-i, 13, 31-i, 14, Cell{Ch: 'R', Floor: 2.9 - 0.26*float64(i+1)})
	}
	h.box(32, 13, 32, 14, Cell{Ch: 'P', Floor: 2.9})

	h.box(12, 24, 19, 24, Cell{Ch: 'N', Floor: 0.45}) // pencils: jump them, and the ants go round
	h.box(16, 32, 16, 39, Cell{Ch: 'N', Floor: 0.45})
	h.box(22, 28, 24, 30, Cell{Ch: 'B', Floor: 1.2})
	h.box(8, 27, 9, 28, Cell{Ch: 'Q', Floor: 2})
	h.box(10, 29, 11, 30, Cell{Ch: 'Q', Floor: 2})

	for i, t := range traps { // each lies on its side, open at one end
		col := func(u float64) int { return int(math.Floor(t.at(u, 0).x)) }
		for u := 0.5; u < 8; u++ {
			x := col(u)
			h.box(x, t.y-2, x, t.y+2, Cell{Ch: 'J', Floor: 2.2, Kind: byte(i)})
			if u > 2 {
				h.box(x, t.y-1, x, t.y+1, Cell{Ch: 'j', Lo: 2.1, Hi: 2.3, Kind: byte(i)})
			}
		}
	}
}

var outside = &Cell{Ch: '#', Solid: true}

func (h *House) At(x, y int) *Cell {
	if x < 0 || y < 0 || x >= houseW || y >= houseH {
		return outside
	}
	return &h.Cells[y*houseW+x]
}

func (h *House) Over(x, y float64) *Cell { return h.At(int(math.Floor(x)), int(math.Floor(y))) }

// fits reports whether a body this tall, with its feet at z, can be in a cell.
func (c *Cell) fits(z, tall, step float64) bool {
	return !c.Solid && c.Floor-z <= step && (!c.slab() || max(z, c.Floor)+tall <= c.Lo)
}

// Clear reports whether nothing lies between two points.
func (h *House) Clear(a, b vec) bool {
	n := int(math.Hypot(b.x-a.x, b.y-a.y)/0.1) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		c := h.Over(a.x+(b.x-a.x)*t, a.y+(b.y-a.y)*t)
		if z := a.z + (b.z-a.z)*t; c.Solid || z < c.Floor-0.01 || c.slab() && z > c.Lo && z < c.Hi {
			return false
		}
	}
	return true
}

// Field measures the way from every cell to one target, for a body that tall.
// -1 means there is none.
func (h *House) Field(tx, ty int, tall float64) []int {
	far := make([]int, len(h.Cells))
	for i := range far {
		far[i] = -1
	}
	if !h.At(tx, ty).fits(0, tall, 0.1) {
		return far
	}
	far[ty*houseW+tx] = 0
	for queue := [][2]int{{tx, ty}}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		for _, d := range around {
			x, y := at[0]+d[0], at[1]+d[1]
			if h.At(x, y).fits(0, tall, 0.1) && far[y*houseW+x] < 0 {
				far[y*houseW+x] = far[at[1]*houseW+at[0]] + 1
				queue = append(queue, [2]int{x, y})
			}
		}
	}
	return far
}

var around = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
