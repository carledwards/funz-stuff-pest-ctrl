package main

import (
	"fmt"
	"math"
	"sort"
)

// The second job: a colony living in a potted plant. Take their sugar, and they
// will follow it anywhere, such as into a jar.
const (
	colony     = 16
	antTall    = 0.3
	antStep    = 0.3
	antSpeed   = 3.08
	carryWalk  = 3.0
	losesYou   = 9   // how many cells behind an ant gives up
	worries    = 6   // and when it is close to that
	notices    = 3.0 // how near sugar has to pass for an ant to join in
	nipReach   = 0.5
	crumbCount = 3
	crumbFeeds = 7.0 // ant-seconds
	homeward   = 1.5 // how fast they carry a lump back
)

type SugarAt int

const (
	InPile SugarAt = iota
	Held
	Loose // the ants have it
)

var (
	pile     = vec{45.5, 14.5, 0}
	rampFoot = vec{20.5, 13.9, 0}

	traps = [...]Trap{
		{"jar", 1, 1, 36}, {"matchbox", 1, 1, 18}, {"tin", 37, -1, 38}, {"teacup", 54, -1, 30},
	}
)

// Trap is something for ants to go into. Each can be shut once.
type Trap struct {
	Name string
	x    int // the column at its back
	way  int // it opens east, or west
	y    int // its middle row
}

// at is a place so far from the back of the trap, and off its middle line.
func (t *Trap) at(deep, off float64) vec {
	x := float64(t.x) + deep
	if t.way < 0 {
		x = float64(t.x) + 1 - deep
	}
	return vec{x, float64(t.y) + 0.5 + off, 0}
}

func (t *Trap) back() vec  { return t.at(3.5, 0) }
func (t *Trap) mouth() vec { return t.at(9.2, 0) }

// deep is how far something is from the back.
func (t *Trap) deep(p vec) float64 {
	if t.way < 0 {
		return float64(t.x) + 1 - p.x
	}
	return p.x - float64(t.x)
}

// trapAt is the open trap that a place is inside, or -1.
func (g *Game) trapAt(p vec) int {
	if c := g.H.Over(p.x, p.y); c.Ch == 'j' {
		return int(c.Kind)
	}
	return -1
}

type Ant struct {
	At      vec
	Heading float64
	Step    float64
	Jarred  bool
	In      int  // which trap
	Eaten   bool // well, taken
	Follows bool // it is after the lump you took
	ToJar   bool // it followed you in, and can smell the sugar in there
	Behind  int  // cells between it and the lump
	Dazed   float64
	pace    float64
	ox, oy  float64 // where in a cell it likes to walk, so they don't all overlap
	goal    vec
	idle    float64
}

type Crumb struct {
	At   vec
	Left float64
}

type Ants struct {
	All     []Ant
	Sugar   SugarAt
	At      vec // the lump, when loose
	Hold    float64
	Crumbs  int
	Dropped []Crumb
	Active  int // the trap with sugar in it, or -1
	Used    [len(traps)]bool
	Spider  Spider
	field   []int // to the sugar
	home    []int
	jar     []int
	refresh float64
	nips    int
	heldFor float64
	waiting int // were still going into the trap a moment ago
}

func (g *Game) newColony() *Ants {
	a := &Ants{Hold: 1, home: g.H.antField(pile), Active: -1}
	a.Spider = Spider{At: vec{30.5, 25.5, 0}, Guards: -1}
	for i := 0; i < colony; i++ {
		t := float64(i) * 2.4
		at := vec{pile.x - 1 + math.Cos(t)*(0.6+float64(i)*0.13), pile.y + math.Sin(t)*(0.6+float64(i)*0.13), 0}
		if a.home[g.H.index(at)] < 0 {
			at = vec{pile.x - 1, pile.y, 0}
		}
		at.z = g.H.Over(at.x, at.y).Floor
		a.All = append(a.All, Ant{At: at, Heading: t, pace: 0.58 + 0.48*float64(i*7%colony)/(colony-1), // some are quick, some are slow

			ox: g.rng.Float64()*0.6 - 0.3, oy: g.rng.Float64()*0.6 - 0.3, goal: at})
	}
	g.Ants = a
	g.spin()
	return a
}

func (h *House) index(p vec) int { return int(p.y)*houseW + int(p.x) }

// walkable reports whether something low could step from one cell to the next.
func walkable(from, to *Cell, tall float64) bool {
	return math.Abs(to.Floor-from.Floor) <= antStep && to.fits(to.Floor, tall, antStep)
}

// antField measures the way to a place for anything that walks but can't jump.
func (h *House) antField(to vec) []int {
	far := make([]int, len(h.Cells))
	for i := range far {
		far[i] = -1
	}
	x, y := int(to.x), int(to.y)
	far[y*houseW+x] = 0
	for queue := [][2]int{{x, y}}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		for _, d := range around {
			nx, ny := at[0]+d[0], at[1]+d[1]
			if walkable(h.At(nx, ny), h.At(at[0], at[1]), 0.6) && !h.At(nx, ny).Solid && far[ny*houseW+nx] < 0 {
				far[ny*houseW+nx] = far[at[1]*houseW+at[0]] + 1
				queue = append(queue, [2]int{nx, ny})
			}
		}
	}
	return far
}

func flat(a, b vec) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

// source is where the smell of sugar is coming from, if it is on the move.
func (g *Game) source() (vec, bool) {
	a := g.Ants
	switch {
	case a.Sugar == Held:
		return g.At, true
	case a.Sugar == Loose:
		return a.At, true
	}
	return vec{}, false
}

func (g *Game) inTrap() bool { return g.trapAt(g.At) >= 0 }

func (a *Ants) jarred() (n int) {
	for i := range a.All {
		if a.All[i].Jarred {
			n++
		}
	}
	return n
}

func (a *Ants) following() (n int) {
	for i := range a.All {
		if a.All[i].Follows {
			n++
		}
	}
	return n
}

func (a *Ants) eaten() (n int) {
	for i := range a.All {
		if a.All[i].Eaten {
			n++
		}
	}
	return n
}

// inActive is how many are in the trap that is still open.
func (a *Ants) inActive() (n int) {
	for i := range a.All {
		if a.All[i].Jarred && a.All[i].In == a.Active {
			n++
		}
	}
	return n
}

func (a *Ants) left() int { return colony - a.jarred() - a.eaten() }

func (a *Ants) trapsLeft() (n int) {
	for _, used := range a.Used {
		if !used {
			n++
		}
	}
	return n
}

// nearestTrap is the closest one you could still use, away from the spider if possible.
func (g *Game) nearestTrap() *Trap {
	best := &traps[0]
	far := 1e9
	for i := range traps {
		d := flat(traps[i].mouth(), g.At)
		if g.Ants.Spider.Guards == i {
			d += 100
		}
		if !g.Ants.Used[i] && d < far {
			best, far = &traps[i], d
		}
	}
	return best
}

// entering is how many are on their way into the jar by themselves.
func (a *Ants) entering() (n int) {
	for i := range a.All {
		if a.All[i].ToJar && !a.All[i].Jarred {
			n++
		}
	}
	return n
}

// trail is how far behind each follower is, nearest first.
func (a *Ants) trail() (behind []int) {
	for i := range a.All {
		if a.All[i].Follows {
			behind = append(behind, a.All[i].Behind)
		}
	}
	sort.Ints(behind)
	return behind
}

func (a *Ants) straggling() bool {
	t := a.trail()
	return len(t) > 0 && t[len(t)-1] >= worries
}

// grabbable reports whether there is a lump within reach.
func (g *Game) grabbable() bool {
	a := g.Ants
	return g.small() && (a.Sugar == InPile && a.Active < 0 && flat(g.At, pile) < 1.6 || a.Sugar == Loose && flat(g.At, a.At) < 1.3)
}

func (g *Game) canShut() bool {
	a := g.Ants
	return g.small() && a.Active >= 0 && a.inActive() > 0 && !g.inTrap() && flat(g.At, traps[a.Active].mouth()) < 2.6
}

// shut puts the lid on. That trap is done with, and the spider moves on.
func (g *Game) shut() {
	a := g.Ants
	t := &traps[a.Active]
	for i := range a.All { // whoever is through the door is in
		if n := &a.All[i]; !n.Eaten && !n.Jarred && g.trapAt(n.At) == a.Active {
			n.Jarred, n.In, n.Follows = true, a.Active, false
		}
	}
	n := a.inActive()
	x := int(math.Floor(t.at(7.5, 0).x))
	for y := t.y - 1; y <= t.y+1; y++ {
		*g.H.At(x, y) = Cell{Ch: 'J', Room: 1, Floor: 2.2, Kind: byte(a.Active)}
	}
	a.Used[a.Active], a.Active, a.waiting = true, -1, 0
	for i := range a.All {
		a.All[i].ToJar = false
	}
	if a.left() == 0 || a.trapsLeft() == 0 {
		g.finish()
		return
	}
	g.say(fmt.Sprintf("%d in the %s! The spider is on the move", n, t.Name), 4)
	g.spin()
}

// actAnts is the space bar on this job. It reports whether it did anything.
func (g *Game) actAnts() bool {
	a := g.Ants
	switch {
	case g.Wrapped > 0:
		g.Wrapped = max(0, g.Wrapped-wriggle)
	case g.canShut():
		g.shut()
	case g.grabbable():
		if a.Sugar == InPile {
			a.Crumbs = crumbCount
			g.say("RUN! Pick a trap, and mind the spider", 3)
		} else {
			g.say("Got it back! Run!", 2)
		}
		a.Sugar, a.Hold, a.refresh, a.heldFor = Held, 1, 0, 0
		for i := range a.All {
			if flat(a.All[i].At, g.At) < 4 {
				a.All[i].Dazed = 0.9
			}
		}
	default:
		return false
	}
	return true
}

func (g *Game) crumble() {
	a := g.Ants
	switch {
	case a.Sugar != Held:
		g.say("You need some sugar for that", 1.5)
	case a.Crumbs == 0:
		g.say("No crumbs left", 1.5)
	default:
		a.Crumbs--
		a.Dropped = append(a.Dropped, Crumb{vec{g.At.x, g.At.y, g.H.Over(g.At.x, g.At.y).Floor}, crumbFeeds})
	}
}

func (g *Game) antsThink(dt float64) {
	a := g.Ants
	from, smell := g.source()
	if a.refresh -= dt; a.refresh <= 0 && smell {
		a.refresh = 0.15
		// Somewhere they can't reach, they make for where you last could be.
		f := g.H.antField(from)
		reach := 0
		for _, v := range f {
			if v >= 0 {
				reach++
			}
		}
		if reach > 30 || a.field == nil {
			a.field = f
		}
	}
	g.spiderThinks(dt)
	a.nips = 0
	a.heldFor += dt
	for i := range a.All {
		if !a.All[i].Eaten {
			g.antThinks(&a.All[i], from, smell, dt)
		}
	}
	left := a.Dropped[:0]
	for _, c := range a.Dropped {
		if c.Left > 0 {
			left = append(left, c)
		}
	}
	a.Dropped = left
	if a.Active >= 0 && a.entering() == 0 {
		if a.inActive() == 0 {
			a.Active = -1
			g.say("Nobody came. That trap is still good", 3)
		} else if a.waiting > 0 {
			g.say("They are in. Shut the lid!", 4)
		}
	}
	if a.left() == 0 && a.Active < 0 {
		g.finish()
		return
	}
	a.waiting = a.entering()

	switch a.Sugar {
	case Held:
		if t := g.trapAt(g.At); t >= 0 && traps[t].deep(g.At) < 5 {
			a.Sugar, a.Active, a.refresh = InPile, t, 0
			a.jar = g.H.antField(traps[t].back())
			n := a.following()
			for i := range a.All {
				a.All[i].ToJar = a.All[i].ToJar || a.All[i].Follows
				a.All[i].Follows = false
			}
			g.say(fmt.Sprintf("You brought %d. Get out of their way!", n), 4)
			return
		}
		if a.nips == 0 || g.Wrapped > 0 { // they keep clear of silk
			a.Hold = min(1, a.Hold+0.3*dt)
			return
		}
		if a.Hold -= (0.15 + 0.1*float64(min(5, a.nips))) * dt; a.Hold <= 0 {
			a.Sugar, a.At, a.refresh = Loose, vec{g.At.x, g.At.y, g.H.Over(g.At.x, g.At.y).Floor}, 0
			g.Falls++
			g.Stun = 0.5
			g.say("They've got the sugar! Grab it back", 3)
		}
	case Loose:
		hands := 0
		for i := range a.All {
			if !a.All[i].Jarred && !a.All[i].Eaten && flat(a.All[i].At, a.At) < 1.2 {
				hands++
			}
		}
		if hands > 0 {
			g.H.follow(&a.At, a.home, pile, 0, 0, homeward*dt)
		}
		if flat(a.At, pile) < 1 {
			a.Sugar = InPile
			for i := range a.All {
				a.All[i].Follows = false
			}
			g.say("It is back in the pile. Try again", 3)
		}
	}
}

func (g *Game) antThinks(n *Ant, from vec, smell bool, dt float64) {
	a := g.Ants
	if n.Dazed > 0 {
		n.Dazed -= dt
		return
	}
	if n.Jarred { // milling about in there
		if n.idle -= dt; n.idle < 0 {
			n.idle = 0.5 + g.rng.Float64()
			n.goal = traps[n.In].at(2.3+g.rng.Float64()*2.6, g.rng.Float64()*2.4-1.2)
		}
		n.toward(g.H, n.goal, 1.2*dt)
		return
	}
	for i := range a.Dropped {
		c := &a.Dropped[i]
		if d := flat(c.At, n.At); c.Left > 0 && d < 2.5 && math.Abs(c.At.z-n.At.z) < 0.5 {
			if c.Left -= dt * 0.2; d < 0.5 {
				c.Left -= dt * 0.8
			} else {
				n.toward(g.H, c.At, antSpeed*n.pace*dt)
			}
			return
		}
	}
	i := g.H.index(n.At)
	was := n.At
	pace := antSpeed * n.pace
	if g.H.Cells[i].Web {
		pace *= webSlows
	}
	if n.ToJar {
		if g.trapAt(n.At) == a.Active && traps[a.Active].deep(n.At) < 6.4 {
			n.Jarred, n.In, n.ToJar = true, a.Active, false
			return
		}
		g.H.follow(&n.At, a.jar, traps[a.Active].back(), n.ox, n.oy, pace*dt)
		n.turn(was)
		return
	}
	if !smell {
		n.Follows = false
	} else if a.field != nil && a.field[i] >= 0 {
		d := flat(n.At, from)
		n.Behind = a.field[i]
		if d < notices && n.Behind <= 2*notices {
			n.Follows = true
		} else if n.Behind > losesYou {
			n.Follows = false
		}
		switch {
		case !n.Follows:
		case a.Sugar == Held && d < nipReach:
			if g.At.z-n.At.z < 0.3 {
				a.nips++
			}
			return
		case a.Sugar == Loose && d < 0.6:
			return
		case d < 1.2:
			n.toward(g.H, from, pace*dt)
			return
		default:
			g.H.follow(&n.At, a.field, from, n.ox, n.oy, pace*dt)
			n.turn(was)
			return
		}
	}
	// Nothing to chase: potter about at home, or go back there.
	if a.home[i] > 4 {
		g.H.follow(&n.At, a.home, pile, n.ox, n.oy, antSpeed*0.7*dt)
		n.turn(was)
		return
	}
	if n.idle -= dt; n.idle < 0 {
		n.idle = 0.6 + g.rng.Float64()*2
		t := g.rng.Float64() * 2 * math.Pi
		n.goal = vec{pile.x - 1 + 2*math.Cos(t), pile.y + 2*math.Sin(t), 0}
	}
	n.toward(g.H, n.goal, 1.1*dt)
}

func (n *Ant) turn(was vec) {
	if d := flat(was, n.At); d > 1e-6 {
		n.Step += d
		n.Heading += turnTo(n.Heading, math.Atan2(n.At.y-was.y, n.At.x-was.x)) * min(1, d*6)
	}
}

// toward walks straight at a place, as far as the ground allows.
func (n *Ant) toward(h *House, to vec, far float64) {
	was := n.At
	d := flat(to, n.At)
	if d < 0.05 {
		return
	}
	h.creep(&n.At, (to.x-n.At.x)/d*min(far, d), (to.y-n.At.y)/d*min(far, d))
	n.turn(was)
}

// creep moves something along the ground, if it can step there.
func (h *House) creep(p *vec, dx, dy float64) {
	here := h.Over(p.x, p.y)
	if c := h.Over(p.x+dx, p.y); c == here || walkable(here, c, antTall) {
		p.x, here = p.x+dx, c
	}
	if c := h.Over(p.x, p.y+dy); c == here || walkable(here, c, antTall) {
		p.y, here = p.y+dy, c
	}
	p.z += (here.Floor - p.z) * 0.25
}

// follow goes one cell at a time down a field.
func (h *House) follow(p *vec, field []int, end vec, ox, oy, far float64) {
	cx, cy := int(p.x), int(p.y)
	to, best := end, field[cy*houseW+cx]
	if best > 1 {
		for _, d := range around {
			x, y := cx+d[0], cy+d[1]
			if v := field[y*houseW+x]; v >= 0 && v < best && walkable(h.At(cx, cy), h.At(x, y), antTall) {
				to, best = vec{float64(x) + 0.5 + ox, float64(y) + 0.5 + oy, 0}, v
			}
		}
	}
	if d := flat(*p, to); d > 1e-6 {
		h.creep(p, (to.x-p.x)/d*min(far, d), (to.y-p.y)/d*min(far, d))
	}
}

func (g *Game) antOrder() string {
	a := g.Ants
	t := g.nearestTrap()
	if a.Active >= 0 {
		t = &traps[a.Active]
	}
	there := g.arrow(t.mouth().x, t.mouth().y)
	switch {
	case !g.small():
		return "Shrink, and go and see those ants (Z)"
	case g.Wrapped > 0:
		return "Wriggle out of the web!"
	case a.Sugar == Held && a.nips > 0:
		return "They're on you! Keep moving " + there
	case a.Spider.State == Hunt:
		return "Spider! Hurry, or drop a crumb (G)"
	case a.Sugar == Held && a.heldFor > 3 && a.following() == 0:
		return "You've lost them all! Go back a bit"
	case a.Sugar == Held && a.straggling():
		return "Slow down! The ones at the back are losing you"
	case a.Sugar == Held:
		return fmt.Sprintf("Lead them to a trap, say the %s %s", t.Name, there)
	case a.Sugar == Loose:
		return "Get that sugar back " + g.arrow(a.At.x, a.At.y)
	case a.Active >= 0 && g.inTrap():
		return "Get out of there! " + there
	case a.entering() > 0:
		return "Stand clear. They are going in"
	case a.Active >= 0:
		return fmt.Sprintf("Go to the front of the %s and shut it %s", t.Name, there)
	case a.jarred() > 0 && g.At.z < 0.2:
		return fmt.Sprintf("Fetch %d more ants %s or Z: finish here", a.left(), g.arrow(rampFoot.x, rampFoot.y))
	case g.At.z < 0.2:
		return "Climb the ruler into the plant " + g.arrow(rampFoot.x, rampFoot.y)
	}
	return "Take some of their sugar " + g.arrow(pile.x, pile.y)
}

func (g *Game) antPrompt() string {
	a := g.Ants
	switch {
	case g.Wrapped > 0:
		return "space: wriggle!"
	case g.canShut():
		return "space: shut the lid"
	case g.grabbable() && a.Sugar == Loose:
		return "space: grab it back!"
	case g.grabbable():
		return "space: take a sugar lump"
	case a.Sugar == Held && (a.nips > 0 || a.Spider.State == Hunt) && a.Crumbs > 0:
		return "G: drop a crumb"
	}
	return ""
}
