package main

import "math"

// The mouse's job has a cat in it, asleep in the sun. Noise wakes it, and it
// can't tell one small thing from another.
type CatState int

const (
	Asleep CatState = iota
	Waking
	Prowl
	Crouch // about to jump: this is your warning
	Pounce
	Rest
	Stroll // up for a look round, and not after anyone yet
	Home   // bored, and off back to bed
)

const (
	catTall    = 3.0
	catWide    = 2.0
	catRuns    = 4.4
	catJumps   = 4.2 // how close it likes to be first
	catReach   = 1.0
	wakesFor   = 1.5
	crouchFor  = 0.75
	pounceFor  = 0.45
	forgets    = 4.0 // seconds without seeing you
	getsBored  = 22.0
	earTwitch  = 0.35 // noise
	eyeOpens   = 0.7
	noiseFades = 0.05 // a second

	landNoise  = 0.09
	crashNoise = 0.13

	strolls    = 2.8
	catSpots   = 13.0 // how far it notices things
	catAside   = 0.75 // and how far to each side, in radians
	spotsIn    = 1.3  // seconds, close by
	losesSight = 0.22 // a second
	suspicious = 0.45 // it stops, and looks your way
	blindFor   = 3.0  // after it has given up on you
	mouseMinds = 10.0 // how near a cat has to be
	fallNoise  = 0.28
	rideNoise  = 0.1 // a second
	hurryNoise = 0.07
)

var (
	catBed = vec{15.5, 20, 0}
	// Places it likes to look in on. One is the mouse's front door.
	catRounds = []vec{{33.5, 10.5, 0}, {46.5, 12.5, 0}, {50.5, 26.5, 0}, {42.5, 34.5, 0}, {17.5, 32.5, 0}, {41.5, 26.5, 0}, {10.5, 26.5, 0}}
)

type Cat struct {
	At      vec
	Heading float64
	State   CatState
	For     float64 // in this state
	Noise   float64 // 1 wakes it, or sets it on you if it is up
	nap     float64 // until it next gets up
	rounds  []vec   // still to visit
	stop    float64 // standing about
	Step    float64
	lost    float64 // since it last saw you
	awake   float64
	goal    vec
	from    vec
	field   []int
	refresh float64
	told    int
}

// up reports whether it is after you.
func (c *Cat) up() bool { return c != nil && c.State != Asleep && !c.about() }

// about reports whether it is on its feet, but minding its own business.
func (c *Cat) about() bool { return c != nil && (c.State == Stroll || c.State == Home) }

// watches reports whether a place is in front of it, and near enough to notice.
func (c *Cat) watches(x, y float64) bool {
	dx, dy := x-c.At.x, y-c.At.y
	d := math.Hypot(dx, dy)
	return d < 1.5 || d < catSpots && math.Abs(turnTo(c.Heading, math.Atan2(dy, dx))) < catAside
}

func (c *Cat) to(s CatState) { c.State, c.For = s, 0 }

// noise is anything that might wake the cat. The far side of the room counts for less.
func (g *Game) noise(n float64) {
	if c := g.Cat; c != nil && !c.up() {
		c.Noise += n * max(0.4, min(1, 1.25-flat(g.At, c.At)/40))
	}
}

func (c *Cell) cover() bool { return c.slab() && c.Lo < catTall && c.fits(0, 0.6, 0.1) }

// hidden reports whether you are somewhere a cat can't get at you.
func (g *Game) hidden() bool { return g.Ride == nil && g.H.Over(g.At.x, g.At.y).cover() }

// nearestCover is the closest place to hide.
func (g *Game) nearestCover() vec {
	best, far := g.At, 1e9
	for y := 1; y < houseH-1; y++ {
		for x := 1; x < houseW-1; x++ {
			p := vec{float64(x) + 0.5, float64(y) + 0.5, 0}
			if d := flat(p, g.At); d < far && g.H.At(x, y).cover() {
				best, far = p, d
			}
		}
	}
	return best
}

func (g *Game) catSees() bool {
	c := g.Cat
	return g.small() && !g.hidden() && g.H.Clear(vec{c.At.x, c.At.y, 2.4}, vec{g.At.x, g.At.y, g.At.z + 0.4})
}

func (g *Game) catThinks(dt float64) {
	c := g.Cat
	if c == nil {
		return
	}
	c.For += dt
	if c.State > Waking {
		c.awake += dt
	}
	switch c.State {
	case Asleep:
		if g.catListens(dt); c.State == Asleep && g.small() {
			if c.nap -= dt; c.nap < 0 {
				g.catStrolls()
			}
		}
	case Stroll:
		g.catLooksRound(dt)
	case Waking:
		if c.For > wakesFor {
			c.to(Prowl)
			c.goal, c.lost, c.awake, c.refresh = g.At, 0, 0, 0
		}
	case Prowl:
		if c.lost += dt; g.catSees() {
			c.lost, c.goal = 0, g.At
			if flat(c.At, g.At) < catJumps {
				c.to(Crouch)
				return
			}
		}
		if c.lost > forgets || c.awake > getsBored {
			g.catGoesHome("The cat has lost interest. Shh")
			return
		}
		g.catWalks(c.goal, catRuns*dt, dt)
	case Crouch:
		c.Heading += turnTo(c.Heading, math.Atan2(g.At.y-c.At.y, g.At.x-c.At.x)) * min(1, 8*dt)
		if c.For > crouchFor {
			c.to(Pounce)
			c.from, c.goal = c.At, g.At
			if g.Ride != nil { // it knows how mice run
				sin, cos := math.Sincos(g.M.Heading)
				c.goal.x, c.goal.y = c.goal.x+cos*1.8, c.goal.y+sin*1.8
			}
		}
	case Pounce:
		k := min(1, c.For/pounceFor)
		x, y := c.from.x+(c.goal.x-c.from.x)*k, c.from.y+(c.goal.y-c.from.y)*k
		if g.H.Over(x, y).fits(0, catTall, 0.1) {
			c.At.x, c.At.y = x, y
		}
		c.At.z = 1.6 * math.Sin(math.Pi*k)
		if flat(c.At, g.At) < catReach && g.small() && !g.hidden() {
			c.At.z = 0
			g.batted()
			return
		}
		if k == 1 {
			c.At.z = 0
			c.to(Rest)
		}
	case Rest:
		if c.For > 0.9 {
			c.to(Prowl)
			c.refresh = 0
		}
	case Home:
		if g.catWatches(dt); c.State != Home {
			return
		}
		if g.catWalks(catBed, 2.6*dt, dt); flat(c.At, catBed) < 0.6 {
			c.At = catBed
			c.to(Asleep)
			c.Noise, c.told, c.nap = 0.2, 0, 26+16*g.rng.Float64()
		}
	}
}

func (g *Game) catStrolls() {
	c := g.Cat
	c.to(Stroll)
	c.Noise, c.told, c.refresh, c.stop = 0, 0, 0, 1.5
	c.rounds = nil
	for _, i := range g.rng.Perm(len(catRounds))[:1+g.rng.Intn(2)] {
		c.rounds = append(c.rounds, catRounds[i])
	}
	g.say("The cat is up for a stroll. Keep out of its sight", 3)
}

// catLooksRound walks its rounds, and stops for a look at each place.
func (g *Game) catLooksRound(dt float64) {
	c := g.Cat
	if g.catWatches(dt); c.State != Stroll {
		return
	}
	if c.Noise >= suspicious { // what was that?
		c.Heading += turnTo(c.Heading, math.Atan2(g.At.y-c.At.y, g.At.x-c.At.x)) * min(1, 0.9*dt)
		return
	}
	if c.stop > 0 {
		c.stop -= dt
		c.Heading += 0.9 * math.Sin(c.stop*2.4) * dt
		return
	}
	if len(c.rounds) == 0 {
		c.to(Home)
		c.For, c.refresh = blindFor, 0
		return
	}
	if g.catWalks(c.rounds[0], strolls*dt, dt); flat(c.At, c.rounds[0]) < 0.8 {
		c.rounds, c.stop, c.refresh = c.rounds[1:], 2.6, 0
	}
}

// catWatches fills the meter while it can see you. Far off, it only notices
// what moves.
func (g *Game) catWatches(dt float64) {
	c := g.Cat
	if c.State == Home && c.For < blindFor {
		return
	}
	d := flat(g.At, c.At)
	moving := g.Ride != nil || math.Hypot(g.Vel.x, g.Vel.y) > 0.5 || !g.grounded()
	if c.watches(g.At.x, g.At.y) && (moving || d < 4) && g.catSees() {
		c.Noise += dt / spotsIn * max(0.3, 1.15-d/catSpots)
	} else {
		c.Noise = max(0, c.Noise-losesSight*dt)
	}
	if c.Noise >= suspicious && c.told == 0 {
		c.told = 1
		g.say("It has noticed something. Freeze, or hide!", 2)
	} else if c.Noise < suspicious/2 {
		c.told = 0
	}
	if c.Noise >= 1 {
		c.to(Prowl)
		c.goal, c.lost, c.awake, c.refresh = g.At, 0, 0, 0
		if g.Ride != nil {
			g.say("IT SAW YOU! Ride for the box!", 3)
		} else {
			g.say("IT SAW YOU! Hide under something!", 3)
		}
	}
}

func (g *Game) catListens(dt float64) {
	c := g.Cat
	d := flat(g.At, c.At)
	speed := math.Hypot(g.Vel.x, g.Vel.y)
	switch {
	case g.Ride != nil:
		g.noise((rideNoise + hurryNoise*g.on(CmdForward)) * dt)
	case g.big():
		g.noise(0.12 * speed / bigWalk * dt)
	case g.small() && d < 8 && g.grounded(): // tiptoe, this close
		g.noise(0.2 * (1 - d/8) * speed / smallWalk * dt)
	}
	c.Noise = max(0, c.Noise-noiseFades*dt)
	stage := 0
	if c.Noise >= earTwitch {
		stage = 1
	}
	if c.Noise >= eyeOpens {
		stage = 2
	}
	if stage > c.told && g.MsgFor < 1.5 {
		g.say([]string{"", "The cat's ear twitched. Quietly!", "The cat has one eye open. Hush!"}[stage], 2)
	}
	c.told = stage
	if c.Noise >= 1 {
		c.to(Waking)
		c.Heading = math.Atan2(g.At.y-c.At.y, g.At.x-c.At.x)
		if g.Ride != nil {
			g.say("THE CAT IS UP! Ride for the box!", 3)
		} else {
			g.say("THE CAT IS UP! Hide under something!", 3)
		}
	}
}

func (g *Game) catGoesHome(why string) {
	g.Cat.to(Home)
	g.Cat.refresh, g.Cat.Noise, g.Cat.told = 0, 0, 0
	g.say(why, 2.5)
}

func (g *Game) catWalks(to vec, far, dt float64) {
	c := g.Cat
	if c.refresh -= dt; c.refresh <= 0 {
		c.refresh = 0.25
		c.field = g.H.Field(int(to.x), int(to.y), catTall)
	}
	here := int(c.At.y)*houseW + int(c.At.x)
	best, next := c.field[here], c.At
	for _, d := range around {
		x, y := int(c.At.x)+d[0], int(c.At.y)+d[1]
		if v := c.field[y*houseW+x]; v >= 0 && (best < 0 || v < best) {
			best, next = v, vec{float64(x) + 0.5, float64(y) + 0.5, 0}
		}
	}
	if best == 0 { // the last step, to the very place
		next = to
	}
	d := flat(c.At, next)
	if d < 1e-6 {
		return
	}
	k := min(1, far/d)
	c.Heading += turnTo(c.Heading, math.Atan2(next.y-c.At.y, next.x-c.At.x)) * min(1, far*2)
	c.At.x, c.At.y = c.At.x+(next.x-c.At.x)*k, c.At.y+(next.y-c.At.y)*k
	c.Step += far
}

// batted is a paw the size of a door. It means no harm.
func (g *Game) batted() {
	away := math.Atan2(g.At.y-g.Cat.At.y, g.At.x-g.Cat.At.x)
	if g.Ride != nil {
		g.tumble("")
		g.Falls-- // the cat's fault, and charged as such
	}
	g.Bats++
	g.Stun, g.Fall = 1.2, 0
	g.fling = vec{9 * math.Cos(away), 9 * math.Sin(away), 0}
	g.catGoesHome("Batted across the floor! The cat is very pleased")
}

// bump keeps you from walking through the cat.
func (g *Game) bump(dt float64) {
	c := g.Cat
	if c == nil || c.State == Pounce {
		return
	}
	if d := flat(g.At, c.At); d < catWide && d > 0.01 {
		g.shove((g.At.x-c.At.x)/d*(catWide-d), (g.At.y-c.At.y)/d*(catWide-d))
		g.noise(0.5 * dt)
	}
}

// sign hangs over its head, when it has something on its mind.
func (c *Cat) sign(now float64) (b billboard, ok bool) {
	b = billboard{at: c.At, wide: 1, high: 1.6, art: alertArt, glow: 1}
	b.at.z = 4.2 + 0.12*math.Sin(now*9)
	switch {
	case c.about() && c.Noise > 0.12:
		b.art = wonderArt
	case !c.up():
		return b, false
	}
	return b, true
}

// look picks the picture of the cat.
func (c *Cat) look(cv *Canvas, now float64) billboard {
	b := billboard{at: c.At, wide: 4, high: 4}
	off := turnTo(math.Atan2(c.At.y-cv.at.y, c.At.x-cv.at.x), c.Heading)
	step := int(c.Step*1.2) % 2
	switch c.State {
	case Asleep:
		b.art, b.wide, b.high = catSleeps, 5, 2.1+0.06*math.Sin(now*1.6) // breathing
		if c.Noise >= eyeOpens {
			b.art = catPeeks
		} else if c.Noise >= earTwitch && math.Sin(now*9) > 0.3 {
			b.art = catTwitches
		}
		return b
	case Crouch:
		b.art, b.wide, b.high = catCrouches, 3.6, 2.5
		b.at.x += 0.1 * math.Sin(now*26) // the wiggle
		return b
	case Pounce:
		b.art, b.wide, b.high = catPounces, 4.2, 3.6
		return b
	}
	switch {
	case math.Abs(off) < 0.7:
		b.art, b.wide = catBack, 2.8
	case math.Abs(off) > 2.2:
		b.art, b.wide = catFront, 2.8
	case off > 0:
		b.art, b.wide, b.high = catRight[step], 6, 3.4
	default:
		b.art, b.wide, b.high = catLeft[step], 6, 3.4
	}
	return b
}

var catRest = []string{
	"..cPc..cPc....ccxccxcc.....", "..cccccccc..ccCCxCCxCCcc...", ".cCCxccxCCcccCCCxCCxCCxCc..",
	".cCCCCCCCCccCCCCCxCCxCCxcc.", ".ckkCCCCkkccCCCCCCCCCCCCCcc", ".cCwwnnwwCccCCCCCCCCCCCxccc",
	"..cwwwwwwccwwwCCCCCCCCcccxc", "..ccwwwwcwwwwwccccccccxccc.", "...cccccccccccccxccxccccc..",
}

func catAsleep(ears string, eyes ...string) *Sprite {
	rows := append([]string{ears}, catRest...)
	copy(rows[4:], eyes)
	return art(rows...)
}

var (
	alertArt    = art(".rrr.", ".rrr.", ".rrr.", ".rrr.", "..r..", ".....", "..r..", "..r..")
	wonderArt   = art(".YYY.", "YY.YY", "...YY", "..YY.", "..Y..", ".....", "..Y..", "..Y..")
	catSleeps   = catAsleep("...c....c..................")
	catTwitches = catAsleep("..c......c.................")
	catPeeks    = catAsleep("...c....c..................", ".cCCCCCCeeccCCCCCxCCxCCxcc.", ".ckkCCCCekccCCCCCCCCCCCCCcc")
	catFront    = mirror(
		".cc.....", ".cPc....", ".cPPcccx", ".cCCCCCx", "cCCCCCCx", "cCeekCCC", "cCeekCCC", "cCCCCwwn", ".cCCwwww",
		"..cCwwkw", "..ccwwww", "..cCCCww", ".cCCCCww", ".cCxCCww", ".cCCCCww", ".cCxcCCw", ".cCC.cCC", ".www.www",
	)
	catBack = mirror(
		".cc.....", ".ccc....", ".cccccxx", ".cCCCCCx", ".cCCCCxx", ".cCCCCCx", "..cCCCxx", "..cCCCCC", ".cCCCCxx",
		".cCCCCCC", "cCCCCCxx", "cCCCCCCC", "cCCCCCcc", "cCCCCCcx", "cCCCCCcc", ".cCCCCcx", ".cCC.ccc", ".www.wcc",
	)
	catCrouches = mirror(
		".....cccx", ".cc.cCCCx", ".cPccCCCx", ".cPPccccx", "cCCCCCCCx", "cCCeekkCC", "cCCeekkCC", "cCCCCCwwn", ".cCCCwwww",
		"wwwcccwww", "wwww.cccc",
	)
	catPounces = mirror(
		"ww.......", "wwc.cc...", ".cCccPccx", ".cCcCCCCx", "..cCCCCCx", "..cCeekCC", "..cCeekCC", "..cCCCwwn", "...cCwkkk",
		"...cCwkrr", "....cwwkk", "...cCCwww", "..cCCcwww", "..ww.cccc",
	)
	catBody = []string{
		"c...................c..c..", "cc.................cPccPc.", ".cc................cCCCCc.", "..cc..ccccxccxccc.cCCCekCc",
		"..ccccCCCCxCCxCCCccCCCekCn", "...cCCCCCCxCCxCCxCCCCCwwww", "...cCCCCCCCCCCCCCCCCCcwww.", "...cCCCCCCCCCCCCCCCCcc....",
	}
	catRight = [2]*Sprite{
		art(append(catBody[:8:8], "...cCCcwwwwwwwwwcCCCc.....", "...cCc.cCc.....cCc.cCc....", "..cCc...cCc...cCc...cCc...", "..ww.....ww...ww.....ww...")...),
		art(append(catBody[:8:8], "...cCCcwwwwwwwwwcCCCc.....", "....cCcCc.......cCcCc.....", "....cCcCc.......cCcCc.....", "....wwww........wwww......")...),
	}
	catLeft = [2]*Sprite{catRight[0].flip(), catRight[1].flip()}
)
