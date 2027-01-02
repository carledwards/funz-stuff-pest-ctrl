package main

import (
	"math"
	"sort"
)

type Color struct{ R, G, B float64 }

func (c Color) mul(k float64) Color { return Color{c.R * k, c.G * k, c.B * k} }
func (c Color) tint(d Color) Color  { return Color{c.R * d.R, c.G * d.G, c.B * d.B} }
func (c Color) add(d Color) Color   { return Color{c.R + d.R, c.G + d.G, c.B + d.B} }
func (c Color) mix(d Color, k float64) Color {
	return Color{c.R + (d.R-c.R)*k, c.G + (d.G-c.G)*k, c.B + (d.B-c.B)*k}
}

var (
	colWhite = Color{255, 255, 255}
	colGold  = Color{255, 208, 72}
	colRed   = Color{255, 84, 64}
	colGreen = Color{110, 240, 140}
	colHaze  = Color{92, 76, 66} // what the far side of the room fades to
)

type Canvas struct {
	W, H   int
	Pix    []Color
	depth  []float64
	focal  float64
	mid    float64 // the horizon, in the middle of the picture
	roll   float64 // how much it slopes
	at     vec     // the camera
	fx, fy float64
	scale  float64 // how big the viewer is; 1 is pest-sized
	time   float64
	watch  *Cat    // whose view is marked on the floor
	back   bool    // this one looks behind you
	page   page    // the frame it is drawn into
	mirror *Canvas // and this is where to put it
}

func (cv *Canvas) Resize(w, h int) {
	if w == cv.W && h == cv.H {
		return
	}
	cv.W, cv.H = w, h
	cv.Pix, cv.depth = make([]Color, w*h), make([]float64, w*h)
	cv.focal = min(0.62*float64(w), 1.2*float64(h))
}

func (cv *Canvas) horizon(x float64) float64 { return cv.mid + cv.roll*(x-float64(cv.W)/2) }

func (cv *Canvas) Draw(g *Game) {
	cv.at, cv.roll, cv.time = g.eye(), 0, g.Time
	cv.fx, cv.fy = g.facing()
	tilt := g.Tilt
	if g.Mode == Title { // look round the kitchen from up high, then from the floor
		a := g.Time * 0.13
		cv.at = vec{28 + math.Cos(a)*19, 22 + math.Sin(a)*12, 11}
		cv.fx, cv.fy = -math.Cos(a+0.25), -math.Sin(a+0.25)
		tilt = -0.3
	}
	if cv.back {
		cv.fx, cv.fy = -cv.fx, -cv.fy
		tilt = -0.3
		cv.at.z += 0.45 // it is on a stalk
	}
	if g.Ride != nil {
		cv.roll = g.Ride.Lean*0.3 + 0.03*math.Sin(g.Time*40)*min(1, g.Ride.Shake*3)
	} else if g.Stun > 0 {
		cv.roll = 0.8 * g.Stun * math.Sin(g.Stun*9)
	}
	cv.scale = max(1, cv.at.z/smallEye*0.9)
	if g.Ride != nil {
		cv.scale = 1.6
	}
	cv.at.z += math.Sin(g.Bob) * 0.018 * cv.scale
	cv.mid = float64(cv.H)*0.48 + tilt*cv.focal
	cv.watch = nil
	if g.Cat.about() && g.Mode == Playing && g.small() {
		cv.watch = g.Cat
	}
	for x := 0; x < cv.W; x++ {
		cv.column(g.H, x)
	}
	cv.sprites(g)
	if g.Ride != nil {
		cv.mount(g)
	}
	if g.Job == 1 && g.Ants.Sugar == Held && !cv.back {
		cv.carry(g)
		cv.rearView(g)
	}
	if g.Wrapped > 0 && !cv.back {
		cv.webbed(g.Wrapped)
	}
	if g.altering() || g.Flash > 0 {
		cv.zap(g)
	}
}

// crossing is one cell along a ray: where it was entered and left.
type crossing struct {
	c         *Cell
	near, far float64
	sideX     bool // entered across an east or west edge
}

// column walks one ray through the room twice: once for the floor, walls and
// anything standing on the floor, and once for what has a gap under it.
func (cv *Canvas) column(h *House, px int) {
	k := (float64(px) + 0.5 - float64(cv.W)/2) / cv.focal
	dx, dy := cv.fx-cv.fy*k, cv.fy+cv.fx*k // one unit of depth
	mid := cv.horizon(float64(px))
	row := func(z, t float64) float64 { return mid - (z-cv.at.z)*cv.focal/t }
	along := func(t float64, sideX bool) float64 {
		if sideX {
			return cv.at.y + dy*t
		}
		return cv.at.x + dx*t
	}
	put := func(py int, c Color, glow float64, in *Cell, t, side float64) {
		i := py*cv.W + px
		cv.depth[i], cv.Pix[i] = t, cv.shade(c, glow, in, t, side)
	}
	side := func(sideX bool) float64 {
		if sideX {
			return 0.95
		}
		return 0.8
	}

	var path [houseW + houseH + 4]crossing
	n := 0
	x, y := int(math.Floor(cv.at.x)), int(math.Floor(cv.at.y))
	stepX, stepY := 1, 1
	perX, perY := math.Inf(1), math.Inf(1)
	nextX, nextY := math.Inf(1), math.Inf(1)
	if dx != 0 {
		perX = math.Abs(1 / dx)
		nextX = (float64(x+1) - cv.at.x) * perX
		if dx < 0 {
			stepX, nextX = -1, (cv.at.x-float64(x))*perX
		}
	}
	if dy != 0 {
		perY = math.Abs(1 / dy)
		nextY = (float64(y+1) - cv.at.y) * perY
		if dy < 0 {
			stepY, nextY = -1, (cv.at.y-float64(y))*perY
		}
	}
	at := crossing{c: h.At(x, y), near: 0.001}
	for {
		sideX := nextX < nextY
		if sideX {
			at.far, x, nextX = nextX, x+stepX, nextX+perX
		} else {
			at.far, y, nextY = nextY, y+stepY, nextY+perY
		}
		at.far = max(at.far, 0.001)
		path[n] = at
		n++
		at = crossing{c: h.At(x, y), near: at.far, sideX: sideX}
		if at.c.Solid || n == len(path)-1 {
			path[n] = at
			break
		}
	}

	top, bottom := 0, cv.H-1 // still empty, inclusive
	for i := 0; i < n && top <= bottom; i++ {
		p, next := path[i], path[i+1]
		if cv.at.z > p.c.Floor {
			for ; bottom >= top && float64(bottom)+0.5 > row(p.c.Floor, p.far); bottom-- {
				t := min(p.far, max(p.near, (cv.at.z-p.c.Floor)*cv.focal/(float64(bottom)+0.5-mid)))
				fx, fy := cv.at.x+dx*t, cv.at.y+dy*t
				c, glow := floorTex(p.c, fx, fy, t/cv.scale, cv.time)
				if cv.watch != nil && !p.c.cover() && cv.watch.watches(fx, fy) {
					c = c.mix(colGold.mix(colRed, min(1, cv.watch.Noise*1.3)), 0.42)
				}
				put(bottom, c, glow, p.c, t, 1)
			}
		}
		for ; top <= bottom && float64(top)+0.5 < row(ceiling, p.far); top++ {
			t := min(p.far, max(p.near, (ceiling-cv.at.z)*cv.focal/(mid-float64(top)-0.5)))
			put(top, Color{240, 236, 224}, 0.1, p.c, t, 0.85)
		}
		z := func(py int) float64 { return cv.at.z + (mid-float64(py)-0.5)*p.far/cv.focal }
		if next.c.Solid {
			for ; top <= bottom; top++ {
				c, glow := wallTex(next.c, along(p.far, next.sideX), z(top), p.far/cv.scale, cv.time)
				put(top, c, glow, p.c, p.far, side(next.sideX))
			}
		} else if next.c.Floor > p.c.Floor {
			for ; bottom >= top && float64(bottom)+0.5 > row(next.c.Floor, p.far); bottom-- {
				c, glow := wallTex(next.c, along(p.far, next.sideX), z(bottom), p.far/cv.scale, cv.time)
				put(bottom, c, glow, p.c, p.far, side(next.sideX))
			}
		}
	}

	over := func(py int, t float64) bool { return py >= 0 && py < cv.H && t < cv.depth[py*cv.W+px] }
	for i := 0; i < n; i++ {
		p := path[i]
		if !p.c.slab() {
			continue
		}
		if i > 0 && (path[i-1].c.Lo != p.c.Lo || path[i-1].c.Hi != p.c.Hi) {
			t := p.near
			for py := max(0, int(row(p.c.Hi, t)+0.5)); py < min(cv.H, int(row(p.c.Lo, t)+0.5)); py++ {
				if over(py, t) {
					c, glow := wallTex(p.c, along(t, p.sideX), cv.at.z+(mid-float64(py)-0.5)*t/cv.focal, t/cv.scale, cv.time)
					if p.c.Ch == 't' {
						c, glow = trapTex(along(t, p.sideX), 2.4, cv.time)
					}
					put(py, c, glow, path[i-1].c, t, side(p.sideX))
				}
			}
		}
		for _, z := range [2]float64{p.c.Lo, p.c.Hi} {
			if z == p.c.Lo && cv.at.z >= z || z == p.c.Hi && cv.at.z <= z {
				continue
			}
			a, b := row(z, p.near), row(z, p.far)
			for py := max(0, int(min(a, b)+0.5)); py < min(cv.H, int(max(a, b)+0.5)); py++ {
				t := min(p.far, max(p.near, (z-cv.at.z)*cv.focal/(mid-float64(py)-0.5)))
				if over(py, t) {
					c, glow := topTex(p.c, cv.at.x+dx*t, cv.at.y+dy*t, t/cv.scale)
					light := 1.0
					if z == p.c.Lo && (p.c.Ch == 'D' || p.c.Ch == 'P' || p.c.Ch == '.') {
						light = 1.1 // the sun comes through a leaf
					} else if z == p.c.Lo {
						light = 0.42 // nobody dusts under there
					}
					put(py, c, glow, p.c, t, light)
				}
			}
		}
	}
}

// shade lights a surface. Distance counts for less the bigger you are.
func (cv *Canvas) shade(c Color, glow float64, in *Cell, t, side float64) Color {
	light := Color{0.92, 0.86, 0.8}
	switch {
	case in.slab() && (in.Ch == 'D' || in.Ch == 'P') && cv.at.z < in.Lo+0.01:
		light = Color{0.62, 0.74, 0.55} // through the leaves
	case in.slab() && in.Ch == 'j':
		light = Color{0.85, 0.95, 0.92}
	case in.slab() && cv.at.z < in.Lo+0.01:
		light = Color{0.5, 0.47, 0.5}
	case in.Sun:
		light = Color{1.16, 1.06, 0.86}
	}
	lit := c.tint(light).mul(side)
	lit = lit.mix(colHaze, min(0.62, t/cv.scale*0.02))
	if glow > 0 {
		lit = lit.mix(c, glow)
	}
	return Color{min(255, lit.R), min(255, lit.G), min(255, lit.B)}
}

// billboard is a flat picture that always faces you.
type billboard struct {
	at         vec // the middle of its base
	wide, high float64
	art        *Sprite
	glow       float64
	depth      float64
}

func (cv *Canvas) toView(p vec) (depth, across float64) {
	x, y := p.x-cv.at.x, p.y-cv.at.y
	return x*cv.fx + y*cv.fy, -x*cv.fy + y*cv.fx
}

// look picks the picture of the mouse for where you see it from.
func (m *Mouse) look(cv *Canvas) billboard {
	b := billboard{at: m.At, wide: 2.1, high: 1}
	x, y := m.At.x-cv.at.x, m.At.y-cv.at.y
	off := turnTo(math.Atan2(y, x), m.Heading) // 0 is running away from you
	step := int(m.Step*3) % 2
	switch {
	case math.Abs(off) < 0.6:
		b.art, b.wide = mouseBack, 1.25
	case math.Abs(off) > 2.5:
		b.art, b.wide = mouseFront, 1.25
	case off > 0:
		b.art = mouseRight[step]
	default:
		b.art = mouseLeft[step]
	}
	if m.State == Eat { // nibbling
		b.high *= 1 + 0.04*math.Sin(m.For*16)
	}
	return b
}

func (cv *Canvas) sprites(g *Game) {
	var all []billboard
	if g.Job == 1 {
		all = append(all, g.Ants.show(cv, g)...)
	}
	if g.Job == 0 && g.M.State != Hide && g.M.State != Caught && g.Ride == nil {
		all = append(all, g.M.look(cv))
	}
	if g.Cat != nil && !(g.Cat.State == Asleep && g.Mode == Done) {
		all = append(all, g.Cat.look(cv, g.Time))
		if b, ok := g.Cat.sign(g.Time); ok && g.Mode == Playing && g.small() {
			all = append(all, b)
		}
	}
	if g.Bait != nil {
		all = append(all, billboard{at: *g.Bait, wide: 0.55, high: 0.42, art: cheeseArt, glow: 0.3})
	}
	for _, l := range litter {
		if g.Job != 0 {
			break
		}
		all = append(all, billboard{at: l.At, wide: l.Wide, high: 0.3, art: l.Art})
	}
	if g.Job == 0 && g.Mode == Playing && g.small() {
		at := vec{box.x + 0.5, box.y, 3.4 + 0.3*math.Sin(g.Time*4)}
		if g.Cat.up() && g.Ride == nil { // never mind that now
			to := g.nearestCover()
			at.x, at.y, at.z = to.x, to.y, 0.9+0.1*math.Sin(g.Time*8)
			if g.hidden() {
				at.z = -9
			}
		}
		all = append(all, billboard{at: at, wide: 1.6, high: 1.9, art: arrowArt, glow: 1})
	}
	for i := range all {
		all[i].depth, _ = cv.toView(all[i].at)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].depth > all[j].depth })
	for _, b := range all {
		cv.billboard(g.H, b)
	}
}

func (cv *Canvas) billboard(h *House, b billboard) {
	d, across := cv.toView(b.at)
	if d < 0.15 {
		return
	}
	scale := cv.focal / d
	cx := float64(cv.W)/2 + across*scale
	base := cv.horizon(cx) - (b.at.z-cv.at.z)*scale
	wide, high := b.wide*scale, b.high*scale
	in := h.Over(b.at.x, b.at.y)
	for y := max(0, int(base-high)); y < min(cv.H, int(base)+1); y++ {
		v := 1 - (base-float64(y)-0.5)/high
		if v < 0 || v >= 1 {
			continue
		}
		line := b.art.Rows[int(v*float64(b.art.H))]
		for x := max(0, int(cx-wide/2)); x < min(cv.W, int(cx+wide/2)+1); x++ {
			u := (float64(x)+0.5-cx)/wide + 0.5
			if u < 0 || u >= 1 || cv.depth[y*cv.W+x] < d {
				continue
			}
			if ch := line[int(u*float64(b.art.W))]; ch != '.' {
				cv.Pix[y*cv.W+x] = cv.shade(palette[ch], b.glow, in, d, 1)
			}
		}
	}
}

// stamp draws a picture straight onto the canvas, leaning by slope.
func (cv *Canvas) stamp(a *Sprite, left, top, size, slope float64) {
	w, h := float64(a.W)*size, float64(a.H)*size
	for y := max(0, int(top)-int(w*math.Abs(slope))); y < cv.H && y < int(top+h+w*math.Abs(slope))+1; y++ {
		for x := max(0, int(left)); x < min(cv.W, int(left+w)+1); x++ {
			u := int(math.Floor((float64(x) + 0.5 - left) / size))
			v := int(math.Floor((float64(y) + 0.5 - top - slope*(float64(x)-left-w/2)) / size))
			if u < 0 || v < 0 || u >= a.W || v >= a.H || a.Rows[v][u] == '.' {
				continue
			}
			cv.Pix[y*cv.W+x] = palette[a.Rows[v][u]]
		}
	}
}

// mount draws the head in front of you, its ears, and a hand in its fur.
func (cv *Canvas) mount(g *Game) {
	r := g.Ride
	size := max(1, float64(cv.H)/40)
	w := float64(rideHead.W) * size
	sway := r.Turn*2.5*size + math.Sin(g.M.Step*5)*size*0.6
	left := float64(cv.W)/2 - w/2 + sway - r.Lean*size*3
	top := float64(cv.H) - float64(rideHead.H)*size*0.95 + math.Abs(math.Sin(g.M.Step*5))*size - r.Hop*size*6
	slope := r.Lean * 0.22
	for i, x := range []float64{2.2, 14.8} {
		side := float64(2*i - 1)
		ear, lean := top-3.6*size, slope
		if r.Warning() == side { // this is the way it will throw you
			ear += math.Sin(g.Time*60)*size*0.8 - size*1.6
		}
		cv.stamp(rideEar, left+x*size, ear+slope*side*6*size, size, lean)
	}
	cv.stamp(rideHead, left, top, size, slope)
	cv.stamp(rideHand, left+2*size, top+(7-7*slope)*size, size, slope)
	cv.waveHat(g, left+19*size, top+(9.5+7*slope)*size, size)
}

// waveHat draws your other arm, rodeo style: up waving a hat, or down with its
// hand in the fur at (gripX, gripY) while you hold on tight.
func (cv *Canvas) waveHat(g *Game, gripX, gripY, size float64) {
	r := g.Ride
	swing := math.Sin(r.For * 8)
	size = max(1, min(size, float64(cv.W)/50)) // a tall screen has less room beside the head
	// Up and out to the side, clear of where you are going.
	upX := min(float64(cv.W)/2+(25+3*swing-4*r.Lean)*size, float64(cv.W)-7*size)
	upY := float64(cv.H) - (19+1.5*math.Cos(r.For*16)+5*r.Hop)*size
	k := r.Wave * r.Wave * (3 - 2*r.Wave)
	x, y := gripX+(upX-gripX)*k, gripY+(upY-gripY)*k
	// It comes from your shoulder, just right of the middle, and reaches outwards.
	elbowX, elbowY := gripX+3*size+(float64(cv.W)/2+11*size-gripX-3*size)*k, float64(cv.H)+4*size
	const steps = 40
	for i := 0; i <= steps; i++ { // the sleeve
		t := float64(i) / steps
		wide := (2 + 1.2*t) * size
		cx, cy := x+(elbowX-x)*t, y+2*size+(elbowY-y-2*size)*t
		for py := max(0, int(cy-size)); py < min(cv.H, int(cy+size)+1); py++ {
			for px := max(0, int(cx-wide)); px < min(cv.W, int(cx+wide)); px++ {
				c := palette['u']
				if float64(px) < cx-wide*0.3 {
					c = palette['U']
				}
				cv.Pix[py*cv.W+px] = c
			}
		}
	}
	if k > 0.15 {
		cv.stamp(hatArt, x-9.5*size, y-10*size, size, 0.32*swing*k)
	}
	cv.stamp(fistArt, x-3*size, y-2.5*size, size, 0)
}

// zap is what changing size looks like: rings closing in, or opening out.
func (cv *Canvas) zap(g *Game) {
	k := max(min(1, g.Flash*2.5), 0)
	if g.altering() {
		k = max(k, 0.55*math.Sin(math.Pi*g.Size)+0.12)
	}
	way := 1.0
	if g.Wants < g.Size {
		way = -1
	}
	for y := 0; y < cv.H; y++ {
		for x := 0; x < cv.W; x++ {
			r := math.Hypot(float64(x)/float64(cv.W)-0.5, float64(y)/float64(cv.H)-0.5)
			ring := max(0, math.Sin(r*42-way*g.Time*16))
			i := y*cv.W + x
			cv.Pix[i] = cv.Pix[i].mix(hue(r*1.5+g.Time*0.5).mix(colWhite, 0.3), k*ring*ring*min(1, r*2.2))
		}
	}
}

// show lists what there is to draw on the ants' job.
func (a *Ants) show(cv *Canvas, g *Game) (all []billboard) {
	all = append(all, billboard{at: vec{pile.x + 0.4, pile.y, g.H.Over(pile.x, pile.y).Floor}, wide: 2, high: 1, art: pileArt, glow: 0.3})
	all = append(all, a.Spider.look(g.Time)...)
	for i := range a.All {
		n := &a.All[i]
		if n.Eaten || n.Jarred && a.Used[n.In] {
			continue
		}
		b := billboard{at: n.At, wide: 0.75, high: 0.38}
		off := turnTo(math.Atan2(n.At.y-cv.at.y, n.At.x-cv.at.x), n.Heading)
		step := int(n.Step*6) % 2
		switch {
		case math.Abs(off) < 0.5:
			b.art, b.wide = antBack, 0.5
		case math.Abs(off) > 2.6:
			b.art, b.wide = antFront, 0.5
		case off > 0:
			b.art = antRight[step]
		default:
			b.art = antLeft[step]
		}
		all = append(all, b)
	}
	for _, c := range a.Dropped {
		all = append(all, billboard{at: c.At, wide: 0.5, high: 0.22, art: sugarArt, glow: 0.5})
	}
	if a.Sugar == Loose {
		at := a.At
		at.z += 0.3 + 0.04*math.Sin(g.Time*20)
		all = append(all, billboard{at: at, wide: 0.6, high: 0.5, art: sugarArt, glow: 0.5})
	}
	if a.Active >= 0 {
		all = append(all, billboard{at: traps[a.Active].at(2.9, 0), wide: 0.7, high: 0.55, art: sugarArt, glow: 0.4})
	}
	if g.Mode != Playing || !g.small() {
		return all
	}
	// Arrows bounce over wherever you could go next.
	point := func(at vec) {
		at.z += 0.25 * math.Sin(g.Time*4)
		all = append(all, billboard{at: at, wide: 1, high: 1.2, art: arrowArt, glow: 1})
	}
	switch {
	case a.Sugar == Loose:
		point(vec{a.At.x, a.At.y, a.At.z + 0.9})
	case a.Sugar == InPile && a.Active < 0 && g.At.z < 0.2:
		point(vec{rampFoot.x + 1, rampFoot.y, 1.6})
	case a.Sugar == InPile && a.Active < 0:
		point(vec{pile.x + 0.4, pile.y, 4})
	default:
		for i := range traps {
			if at := traps[i].at(7.2, 0); !a.Used[i] && (a.Active < 0 || a.Active == i) {
				at.z = 3.2
				point(at)
			}
		}
	}
	return all
}

// carry draws the lump in your arms.
func (cv *Canvas) carry(g *Game) {
	size := max(1, float64(cv.H)/34)
	shake := 0.0
	if g.Ants.nips > 0 {
		shake = math.Sin(g.Time*45) * size
	}
	left := float64(cv.W)/2 - float64(sugarArt.W)*size/2 + shake
	top := float64(cv.H) - 6.2*size + math.Abs(math.Sin(g.Bob*0.5))*size*1.2
	cv.stamp(sugarArt, left, top, size, 0)
	glove := gloveArt
	cv.stamp(glove, left-3*size, top+2*size, size, 0)
	cv.stamp(glove.flip(), left+float64(sugarArt.W-2)*size, top+2*size, size, 0)
}

var gloveArt = art("yyyo.", "yoyyy", "yyyo.", "yoyyy", "uuu..")

// mirrorSize is how big the rear-view mirror is, in pixels.
func (cv *Canvas) mirrorSize() (w, h int) { return cv.W * 2 / 5, cv.H / 5 / 2 * 2 }

// rearView shows what is behind you, which is ants.
func (cv *Canvas) rearView(g *Game) {
	w, h := cv.mirrorSize()
	if cv.mirror == nil {
		cv.mirror = &Canvas{back: true}
	}
	m := cv.mirror
	m.Resize(w, h)
	m.focal = float64(w) * 0.45
	m.Draw(g)
	left := (cv.W - w) / 2
	for y := -1; y <= h; y++ {
		for x := -1; x <= w; x++ {
			c := Color{34, 32, 40}
			if x >= 0 && y >= 0 && x < w && y < h {
				c = m.Pix[y*w+w-1-x]
			}
			cv.Pix[(y+4)*cv.W+left+x] = c // below the counter
		}
	}
}
