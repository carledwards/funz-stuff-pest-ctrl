package main

import "math"

type State int

const (
	Roam  State = iota
	Sniff       // on its way to the cheese
	Eat
	Bolt // running for the hole
	Hide
	Caught
)

const (
	mouseTall  = 0.75
	riderTall  = 1.9 // with you on its back
	seesFor    = 3.4 // how far ahead it notices you
	seesAside  = 1.15
	eatsFor    = 20.0
	hidesFor   = 3.5
	mouseWalk  = 2.6
	mouseBolts = 7.5
)

var (
	hole = vec{54.5, 24.5, 0}
	box  = vec{5, 37, 0}
)

type Mouse struct {
	At      vec
	Heading float64
	State   State
	For     float64 // in this state, or until the next idea
	Step    float64 // distance run, for the legs
	goal    vec
	field   []int
	resting float64
}

func (g *Game) dist() float64 { return math.Hypot(g.M.At.x-g.At.x, g.M.At.y-g.At.y) }

func (m *Mouse) head(g *Game, to vec) {
	m.goal = to
	m.field = g.H.Field(int(to.x), int(to.y), mouseTall)
}

func (m *Mouse) smell(g *Game) {
	if m.State == Roam && g.Bait != nil {
		m.State, m.For, m.resting = Sniff, 0, 1.2
		m.head(g, *g.Bait)
	}
}

// sees reports whether it has noticed you, which depends on where it is looking.
func (m *Mouse) sees(g *Game) bool {
	d := g.dist()
	if !g.small() {
		return d < 5
	}
	off := math.Abs(turnTo(m.Heading, math.Atan2(g.At.y-m.At.y, g.At.x-m.At.x)))
	return (d < seesFor && off < seesAside || d < 0.75 && g.grounded()) &&
		g.H.Clear(vec{m.At.x, m.At.y, 0.5}, vec{g.At.x, g.At.y, 0.4})
}

func (m *Mouse) bolt(g *Game) {
	m.State, m.For, m.resting = Bolt, 0, 0
	m.head(g, hole)
}

func (m *Mouse) think(g *Game, dt float64) {
	m.For += dt
	if c := g.Cat; c.up() || c.about() && flat(c.At, m.At) < mouseMinds { // it knows about cats
		if m.State == Hide {
			m.For = 0
		} else if m.State != Bolt {
			m.bolt(g)
		}
	}
	if m.State == Hide {
		if m.For > hidesFor {
			m.State, m.For, m.field = Roam, 0, nil
			m.smell(g)
		}
		return
	}
	// A jump from behind: this is how you get on.
	if d := g.dist(); g.small() && !g.grounded() && g.At.z > 0.2 && d < 1.15 && g.Stun == 0 {
		g.mount()
		return
	}
	if m.State != Bolt && m.sees(g) {
		if g.small() {
			g.say("It saw you! Come at it from behind", 3)
		}
		m.bolt(g)
	}
	if m.resting > 0 {
		m.resting -= dt
		return
	}
	speed := mouseWalk
	switch m.State {
	case Roam:
		if m.field == nil || math.Hypot(m.goal.x-m.At.x, m.goal.y-m.At.y) < 0.4 {
			to := vec{float64(7+g.rng.Intn(46)) + 0.5, float64(7+g.rng.Intn(33)) + 0.5, 0}
			if g.H.Over(to.x, to.y).fits(0, riderTall, 0.1) && g.H.Over(to.x, to.y).Ch != 't' {
				m.head(g, to)
				m.resting = 0.5 + g.rng.Float64()*1.5
			}
			return
		}
	case Sniff:
		speed = 3.4
		if math.Hypot(m.goal.x-m.At.x, m.goal.y-m.At.y) < 0.9 {
			m.State, m.For = Eat, 0
			g.say("It is eating. Creep up behind and jump", 3)
		}
	case Eat:
		if m.For > eatsFor {
			g.Bait = nil
			m.State, m.For, m.field = Roam, 0, nil
			g.say("It finished the cheese", 2)
		}
		return
	case Bolt:
		speed = mouseBolts
		if math.Hypot(hole.x-m.At.x, hole.y-m.At.y) < 0.5 {
			m.State, m.For = Hide, 0
		}
	}
	m.run(g, speed*dt)
}

// run follows the field one cell at a time, turning as it goes.
func (m *Mouse) run(g *Game, far float64) {
	to := m.goal
	cx, cy := int(m.At.x), int(m.At.y)
	n := m.field[cy*houseW+cx]
	for _, a := range around {
		x, y := cx+a[0], cy+a[1]
		if v := m.field[y*houseW+x]; v >= 0 && (v < n || n < 0) && v > 0 {
			to, n = vec{float64(x) + 0.5, float64(y) + 0.5, 0}, v
		}
	}
	d := math.Hypot(to.x-m.At.x, to.y-m.At.y)
	if d < 1e-6 {
		return
	}
	m.Heading += turnTo(m.Heading, math.Atan2(to.y-m.At.y, to.x-m.At.x)) * min(1, far*3)
	k := min(1, far/d)
	m.At.x, m.At.y = m.At.x+(to.x-m.At.x)*k, m.At.y+(to.y-m.At.y)*k
	m.Step += far
}

// Ride is you on its back. Leaning steers it, and also slides you towards that
// side, so you can't lean one way for long; its bucks throw you about as well.
type Ride struct {
	Lean   float64 // -1 to 1; past either end you are off
	Grip   float64 // what is left for holding tight
	Hop    float64 // height of its back above where it runs
	rise   float64
	Next   float64 // seconds until it bucks
	Throws float64 // which way, and how hard
	Push   float64 // a buck that is still going on
	For    float64
	Steer  float64 // the lean you are asking for, which builds up gently
	Turn   float64 // how fast it is turning, for show
	Tight  bool
	Veer   float64 // which way it is dodging something it ran into
	veers  float64 // and for how much longer
	Shake  float64
	Wave   float64 // 1 with your hat in the air, 0 with both hands in its fur
}

const (
	rideSpeed  = 4.1
	leanTurns  = 1.9 // radians a second
	leanSlides = 0.65
	leanGrows  = 0.55
	buckWarns  = 0.55 // its ears tell you
	gripLasts  = 2.4
	gripBack   = 4.5
	settlesIn  = 3.0 // seconds in which it won't dive under anything
)

func (g *Game) mount() {
	g.Ride = &Ride{Grip: 1, Next: 2.2}
	g.Bait = nil
	g.Vel, g.Fall = vec{}, 0
	g.Angle = g.M.Heading
	g.Ride.plan(g)
	g.noise(0.12)
	g.say("YEE-HAW! Lean to steer. Get it into the trap", 4)
}

func (r *Ride) plan(g *Game) {
	r.Throws = 0.32 + 0.01*min(35, r.For)
	if g.rng.Intn(2) == 0 {
		r.Throws = -r.Throws
	}
}

// Warning is -1 or 1 as it gets ready to throw you left or right.
func (r *Ride) Warning() float64 {
	if r.Next < buckWarns {
		return math.Copysign(1, r.Throws)
	}
	return 0
}

func (r *Ride) eye(g *Game) vec {
	fx, fy := math.Cos(g.M.Heading), math.Sin(g.M.Heading)
	return vec{g.M.At.x - fx*0.2, g.M.At.y - fy*0.2, 1.4 + r.Hop + 0.05*math.Sin(g.M.Step*5)}
}

func (g *Game) ride(dt float64) {
	r, m := g.Ride, &g.M
	r.For += dt
	g.RideFor += dt
	g.BestRide = max(g.BestRide, r.For)
	lean := g.on(CmdRight) + g.on(CmdStepRight) - g.on(CmdLeft) - g.on(CmdStepLeft) + g.StickX
	lean = max(-1, min(1, lean))
	ease := 3.5 // a tap is a nudge; holding builds up to a full lean
	if lean*r.Steer <= 0 {
		ease = 10 // letting go, or changing sides, is quick
	}
	r.Steer += (lean - r.Steer) * min(1, ease*dt)
	lean = r.Steer

	r.Tight = (g.on(CmdAct)+g.on(CmdJump)) > 0 && r.Grip > 0
	hold := 1.0
	if r.Tight {
		hold = 0.25
		r.Grip = max(0, r.Grip-dt/gripLasts)
		r.Lean -= r.Lean * min(1, 3.2*dt)
	} else {
		r.Grip = min(1, r.Grip+dt/gripBack)
	}

	if r.Tight {
		r.Wave = max(0, r.Wave-7*dt)
	} else {
		r.Wave = min(1, r.Wave+3.5*dt)
	}

	// Bucking: a hop, and a shove to one side.
	if r.Next -= dt; r.Next <= 0 {
		r.Push, r.rise = r.Throws, 2.6
		r.Next = max(1.3, 2.3-0.04*r.For) + g.rng.Float64()*0.9
		r.plan(g)
	}
	const pushes = 0.3 // seconds
	if step := math.Copysign(min(math.Abs(r.Push), math.Abs(r.Push)*dt/pushes+0.002), r.Push); r.Push != 0 {
		r.Push -= step
		r.Lean += step * hold
	}
	r.Hop += r.rise * dt
	if r.rise -= 14 * dt; r.Hop <= 0 {
		if r.rise < -1 {
			g.noise(0.035)
		}
		r.Hop, r.rise = 0, 0
	}
	r.Lean += (r.Lean*leanGrows + lean*leanSlides) * hold * dt
	r.Shake = max(0, r.Shake-dt)

	// Where it runs: your lean, its own wish to get home, and walls.
	turn := lean * leanTurns * (0.4 + 0.6*hold)
	wish, pull := hole, 0.22
	if m.At.x > 6.5 && math.Hypot(box.x-m.At.x, box.y-m.At.y) < 22 {
		wish, pull = box, 0.9 // there is cheese in there
	}
	turn += pull * max(-1, min(1, 3*turnTo(m.Heading, math.Atan2(wish.y-m.At.y, wish.x-m.At.x))))
	clear := mouseTall
	if r.For < settlesIn {
		clear = riderTall
	}
	room := func(off, tall float64) float64 {
		s, c := math.Sincos(m.Heading + off)
		for t := 0.3; t < 2.4; t += 0.15 {
			if !g.H.Over(m.At.x+c*t, m.At.y+s*t).fits(0, tall, 0.1) {
				return t
			}
		}
		return 2.4
	}
	// It turns hard from walls. Low gaps only make it a little shy.
	shy := func(tall, hard float64) {
		if ahead := room(0, tall); ahead < 1.8 {
			side := 1.0
			if room(-0.7, tall) > room(0.7, tall) {
				side = -1
			}
			turn += side * hard * (2.1 - ahead)
		}
	}
	shy(clear, 4.2)
	if clear != riderTall {
		shy(riderTall, 2.2)
	}
	if c := g.Cat; c != nil { // nothing would make it run at a cat
		if d := flat(m.At, c.At); d < 5 {
			off := turnTo(m.Heading, math.Atan2(c.At.y-m.At.y, c.At.x-m.At.x))
			if math.Abs(off) < 1.7 {
				turn -= math.Copysign(3.2*(1-d/5)+0.6, off)
			}
		}
	}
	if r.veers -= dt; r.veers > 0 { // never mind what you want
		turn = r.Veer * 5
	}
	r.Turn += (turn - r.Turn) * min(1, 8*dt)
	m.Heading += turn * dt
	g.Angle = m.Heading
	speed := rideSpeed + 1.3*(g.on(CmdForward)-g.on(CmdBack))
	if g.Cat.up() {
		speed += 1 // it has seen it too
	}
	s, c := math.Sincos(m.Heading)
	x, y := m.At.x+c*speed*dt, m.At.y+s*speed*dt
	if free := func(x, y float64) bool { return g.H.Over(x, y).fits(0, clear, 0.1) }; free(x+c*0.3, y+s*0.3) && free(x, y) {
		m.At.x, m.At.y = x, y
	} else {
		if r.veers <= 0 { // it swerves to whichever side has more room
			r.Veer = 1
			if room(-0.8, clear) > room(0.8, clear) {
				r.Veer = -1
			}
			if r.Shake == 0 {
				r.Shake = 0.5
				g.noise(crashNoise)
				r.Lean += 0.12 * r.Veer * hold
			}
		}
		r.veers = 0.15
	}
	m.Step += speed * dt
	g.At = vec{m.At.x, m.At.y, 0}

	over := g.H.Over(m.At.x, m.At.y)
	switch {
	case over.Ch == 't': // through the opening is enough
		g.finish()
	case over.slab() && over.Lo < riderTall:
		g.tumble("Scraped off! Mind what it runs under")
	case math.Abs(r.Lean) >= 1:
		g.tumble("Thrown! Lean against the bucks")
	}
}

func (g *Game) tumble(why string) {
	m := &g.M
	side := math.Copysign(1, g.Ride.Lean)
	g.Ride = nil
	g.Falls++
	g.noise(fallNoise)
	s, c := math.Sincos(m.Heading)
	// The middle of a cell always has room, however close to a wall it ran.
	g.At = vec{math.Floor(m.At.x) + 0.5, math.Floor(m.At.y) + 0.5, 0}
	for _, d := range []vec{{-s * side, c * side, 0}, {s * side, -c * side, 0}, {-c, -s, 0}, {c, s, 0}} {
		if x, y := m.At.x+d.x*0.9, m.At.y+d.y*0.9; g.room(x, y, smallWide, 0.6, maxStep) {
			g.At.x, g.At.y = x, y
			break
		}
	}
	g.Fall, g.Stun, g.Look = 0, 0.9, 0
	g.say(why, 3)
	m.bolt(g)
}
