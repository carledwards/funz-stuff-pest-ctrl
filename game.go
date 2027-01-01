package main

import (
	"math"
	"math/rand"
)

const (
	bigEye, smallEye   = 16.0, 0.55
	bigWalk, smallWalk = 13.0, 4 // cells a second
	bigWide, smallWide = 1, 0.22
	alterTime          = 1.7 // seconds
	walkGrip           = 11.0
	turnSlow           = 1.1 // radians a second, as a turn begins
	turnFast           = 2.7
	turnRamp           = 0.22 // seconds from one to the other
	moveTap            = 0.28 // how long one press lasts where releases aren't reported
	turnTap            = 0.11
	jumpSpeed          = 3.3
	gravity            = 9.0
	maxStep            = 0.3
	lookDown           = -0.3 // how a tall person looks at a floor
	lookSpeed          = 1.1
	lookMost           = 0.95
	overPause          = 0.8

	fee      = 200
	perFall  = 15
	perBait  = 5
	perAnt   = 10 // for each one the spider got, or you left behind
	perBat   = 20 // batted by a cat, or wrapped by a spider
	leastPay = 40
)

type vec struct{ x, y, z float64 } // z is up

type Mode int

const (
	Title Mode = iota
	Playing
	Done
)

// Litter is what the pest has left about.
type Litter struct {
	At   vec
	Art  *Sprite
	Wide float64
}

var litter = []Litter{
	{vec{42.5, 13.5, 0}, droppingsArt, 0.9}, {vec{50.5, 21.5, 0}, droppingsArt, 0.9}, {vec{29.5, 9.5, 0}, droppingsArt, 0.9},
	{vec{37.3, 11.6, 0}, crumbsArt, 1.1}, {vec{36.2, 12.6, 0}, crumbsArt, 1}, {vec{27.5, 22.5, 0}, crumbsArt, 1.2},
}

type Game struct {
	Mode    Mode
	Job     int
	Paused  bool
	Time    float64
	Ended   float64
	rng     *rand.Rand
	H       *House
	At      vec // feet
	Vel     vec
	Angle   float64 // 0 faces east, turning right adds
	turning float64
	Fall    float64
	Bob     float64
	Tilt    float64 // looking up or down, as rise over distance
	Look    float64 // the part of that you chose
	Stun    float64

	Size  float64 // 1 is full height, 0 is pest-sized
	Wants float64 // the size we are changing to
	Flash float64

	Cat     *Cat
	Bats    int
	fling   vec
	Wrapped float64 // in silk; 0 is free

	M    Mouse
	Ants *Ants
	Bait *vec
	Ride *Ride

	Msg    string
	MsgFor float64

	Run      float64
	Best     [jobs]float64
	Earned   int
	Record   bool
	Falls    int
	Baits    int
	RideFor  float64
	BestRide float64

	StickX, StickY float64 // the phone's stick, each -1 to 1
	free           bool    // the mouse is doing the looking, so leave the view alone
	held           [cmdCount]bool
	tapped         [cmdCount]float64
}

const jobs = 2

var (
	jobNames = [jobs]string{"THE MOUSE", "THE ANTS"}
	jobWays  = [jobs]string{"ride it, but mind the cat", "lure them past the spider"}
)

func NewGame(seed int64) *Game {
	g := &Game{rng: rand.New(rand.NewSource(seed))}
	g.setUp()
	return g
}

func (g *Game) setUp() {
	*g = Game{rng: g.rng, Job: g.Job, Best: g.Best, Earned: g.Earned, Time: g.Time, H: newHouse(g.Job), At: vec{45.5, 33.5, 0}, Angle: -2.45,
		Size: 1, Wants: 1, Tilt: lookDown}
	g.M = Mouse{At: vec{35.5, 29.5, 0}, Heading: math.Pi, State: Roam}
	if g.Job == 0 {
		g.Cat = &Cat{At: catBed, Heading: math.Pi, nap: 12 + 8*g.rng.Float64()}
	} else {
		g.newColony()
		g.At, g.Angle = vec{20.5, 36, 0}, -0.85
	}
}

// Start takes the next call.
func (g *Game) Start() {
	g.setUp()
	g.Mode = Playing
	g.say([jobs]string{"\"THERE! A MOUSE!\"", "\"THEY'RE LIVING IN MY PLANT!\""}[g.Job], 4)
}

func (g *Game) say(s string, secs float64) { g.Msg, g.MsgFor = s, secs }

func (g *Game) ReleaseAll() {
	g.held, g.tapped = [cmdCount]bool{}, [cmdCount]float64{}
	g.StickX, g.StickY = 0, 0
}

func (g *Game) on(c Cmd) float64 {
	if g.held[c] || g.tapped[c] > 0 {
		return 1
	}
	return 0
}

func (g *Game) big() bool      { return g.Size == 1 }
func (g *Game) small() bool    { return g.Size == 0 }
func (g *Game) altering() bool { return g.Size != g.Wants }

// between is a length that goes from small to big along with you. Each moment
// of a change multiplies it by the same amount, so the room grows evenly.
func (g *Game) between(small, big float64) float64 { return small * math.Pow(big/small, g.Size) }

func (g *Game) facing() (x, y float64) { return math.Cos(g.Angle), math.Sin(g.Angle) }

func (g *Game) eye() vec {
	if g.Ride != nil {
		return g.Ride.eye(g)
	}
	return vec{g.At.x, g.At.y, g.At.z + g.between(smallEye, bigEye)}
}

func (g *Game) Tick(dt float64) {
	if g.Paused {
		return
	}
	g.Time += dt
	if g.Mode != Playing {
		return
	}
	g.Run += dt
	for i := range g.tapped {
		g.tapped[i] = max(0, g.tapped[i]-dt)
	}
	for _, v := range []*float64{&g.MsgFor, &g.Stun, &g.Flash} {
		*v = max(0, *v-dt)
	}
	switch {
	case g.altering():
		g.alter(dt)
	case g.Ride != nil:
		g.ride(dt)
	default:
		g.steer(dt)
	}
	switch {
	case g.Mode != Playing:
	case g.Job == 1:
		g.antsThink(dt)
	case g.Ride == nil:
		g.M.think(g, dt)
	}
	if g.Mode == Playing {
		g.catThinks(dt)
	}
	g.look(dt)
}

func (g *Game) steer(dt float64) {
	if g.Wrapped > 0 {
		g.Wrapped = max(0, g.Wrapped-dt/wraps)
		g.Vel = vec{}
	} else if g.Stun > 0 { // tumbling
		g.Vel = vec{g.fling.x * g.Stun, g.fling.y * g.Stun, 0}
		g.Angle += 7 * g.Stun * dt
	} else {
		if turn := g.on(CmdRight) - g.on(CmdLeft); g.StickX != 0 {
			g.Angle += g.StickX * math.Abs(g.StickX) * turnFast * dt // gentle near the middle
		} else if turn == 0 {
			g.turning = 0
		} else {
			g.turning = min(turnRamp, g.turning+dt)
			g.Angle += turn * (turnSlow + (turnFast-turnSlow)*g.turning/turnRamp) * dt
		}
		fx, fy := g.facing()
		ahead, side := g.ahead(), g.on(CmdStepRight)-g.on(CmdStepLeft)
		walk := float64(smallWalk)
		if g.Job == 1 && g.Ants.Sugar == Held {
			walk = carryWalk
		}
		if g.H.Over(g.At.x, g.At.y).Web && g.grounded() && g.small() {
			walk *= webSlows
		}
		g.fling = vec{}
		ahead = math.Copysign(min(1, math.Abs(ahead)), ahead)
		speed := g.between(walk, bigWalk) / max(1, math.Hypot(ahead, side))
		if ahead <= 0 {
			speed *= 0.85
		}
		k := min(1, walkGrip*dt)
		g.Vel.x += ((fx*ahead-fy*side)*speed - g.Vel.x) * k
		g.Vel.y += ((fy*ahead+fx*side)*speed - g.Vel.y) * k
	}
	was := g.At
	g.shove(g.Vel.x*dt, g.Vel.y*dt)
	g.bump(dt)
	floor := g.H.Over(g.At.x, g.At.y).Floor
	if drop := g.At.z - floor; g.Fall == 0 && drop > 0 && drop <= maxStep { // a step down
		g.At.z -= drop * min(1, 14*dt)
	} else if g.At.z > floor || g.Fall < 0 {
		g.Fall += gravity * dt
		g.At.z -= g.Fall * dt
	}
	if g.At.z <= floor && g.Fall >= 0 {
		g.At.z += (floor - g.At.z) * min(1, 14*dt)
		if g.Fall > 0 {
			g.At.z = floor
			g.noise(landNoise * min(2, g.Fall/jumpSpeed))
		}
		g.Fall = 0
	}
	if g.grounded() {
		g.Bob += math.Hypot(g.At.x-was.x, g.At.y-was.y) * g.between(4.2, 0.9)
	}
}

func (g *Game) grounded() bool {
	return g.Fall == 0 && g.At.z <= g.H.Over(g.At.x, g.At.y).Floor+maxStep
}

func (g *Game) room(x, y, wide, tall, step float64) bool {
	for cy := int(math.Floor(y - wide)); cy <= int(math.Floor(y+wide)); cy++ {
		for cx := int(math.Floor(x - wide)); cx <= int(math.Floor(x+wide)); cx++ {
			if !g.H.At(cx, cy).fits(g.At.z, tall, step) {
				return false
			}
		}
	}
	return true
}

// shove moves you, sliding along whatever is in the way.
func (g *Game) shove(dx, dy float64) {
	wide, tall, step := g.between(smallWide, bigWide), g.between(0.6, 17), maxStep
	if !g.grounded() {
		step = 0.05
	}
	if g.small() && !g.room(g.At.x, g.At.y, wide, tall, step) {
		// Caught on an edge, after stepping off something or shutting a lid.
		// The middle of a cell always has room.
		g.At.x += (math.Floor(g.At.x) + 0.5 - g.At.x) * 0.15
		g.At.y += (math.Floor(g.At.y) + 0.5 - g.At.y) * 0.15
		return
	}
	if g.room(g.At.x+dx, g.At.y, wide, tall, step) {
		g.At.x += dx
	}
	if g.room(g.At.x, g.At.y+dy, wide, tall, step) {
		g.At.y += dy
	}
}

// Jump is for the small; grown-ups don't jump in other people's kitchens.
func (g *Game) Jump() {
	if g.small() && g.Ride == nil && g.grounded() && g.Stun == 0 && g.Wrapped == 0 {
		g.Fall = -jumpSpeed
	}
}

// Alter starts changing size, if there is anything to do that for.
func (g *Game) Alter() {
	switch {
	case g.altering() || g.Ride != nil || g.Stun > 0 || g.Wrapped > 0 || !g.grounded():
	case g.small() && !g.room(g.At.x, g.At.y, bigWide, 17, maxStep):
		g.say("No room to grow here. Get into the open", 2.5)
	case g.small() && g.Job == 1 && g.Ants.Active >= 0:
		g.say("Shut the lid first", 2)
	default:
		g.Wants = 1 - g.Size
		g.Vel, g.Flash = vec{}, 0.4
	}
}

func (g *Game) alter(dt float64) {
	if g.Wants < g.Size {
		g.Size = max(g.Wants, g.Size-dt/alterTime)
	} else {
		g.Size = min(g.Wants, g.Size+dt/alterTime)
	}
	if g.altering() {
		return
	}
	g.Flash = 0.3
	if g.big() && g.Job == 1 && g.Ants.jarred() > 0 { // that will do
		g.finish()
	} else if g.small() && g.Job == 1 {
		g.say("Up the ruler, and into the plant", 4)
	} else if g.small() && g.Baits == 0 {
		g.say("Put down some cheese. And don't wake the cat", 4)
	}
}

// ahead is how hard you are walking forwards. With shift held, up and down look
// instead.
func (g *Game) ahead() float64 {
	if g.held[CmdShift] {
		return 0
	}
	return max(-1, min(1, g.on(CmdForward)-g.on(CmdBack)+g.StickY))
}

// look tilts the view. It stays where you put it until you walk on.
func (g *Game) look(dt float64) {
	way := g.on(CmdLookUp) - g.on(CmdLookDown)
	if g.held[CmdShift] {
		way += g.on(CmdForward) - g.on(CmdBack)
	}
	usual := lookDown * g.Size
	if g.Ride != nil {
		usual = -0.12
	}
	if way != 0 {
		g.free = false
		g.Look = max(-lookMost-usual, min(lookMost-usual, g.Look+max(-1, min(1, way))*lookSpeed*dt))
	} else if g.altering() || g.ahead() > 0 && !g.free || g.Ride != nil {
		g.Look -= g.Look * min(1, 2.5*dt)
	}
	g.Tilt += (usual + g.Look - g.Tilt) * min(1, 14*dt)
}

// turnTo is the shortest turn from one angle to another.
func turnTo(from, to float64) float64 { return math.Remainder(to-from, 2*math.Pi) }

// Prompt says what the space bar would do here, when that isn't obvious.
func (g *Game) Prompt() string {
	switch {
	case g.altering() || g.Ride != nil || g.Stun > 0:
	case g.big():
		return "Z: shrink"
	case g.Job == 1:
		return g.antPrompt()
	case g.Cat.up() || g.Cat.about() && g.Cat.Noise >= suspicious:
		return ""
	case g.small() && g.M.State == Eat && g.dist() < 2.2:
		return "space: jump on!"
	case g.small() && g.H.Over(g.At.x, g.At.y).Ch == 't':
		return "The mouse has to come in with you. Ride it in"
	case g.small() && g.Bait == nil && g.MsgFor <= 0 && g.M.State != Hide:
		return "G: put down cheese"
	}
	return ""
}

// Act is the space bar.
func (g *Game) Act() {
	if g.Job == 1 && g.actAnts() {
		return
	}
	if g.Job == 0 && g.big() && g.dist() < 9 {
		g.say("Far too quick for hands this size", 2)
		return
	}
	g.Jump()
}

func (g *Game) Drop() {
	switch {
	case g.altering() || g.Ride != nil || g.Stun > 0 || g.Wrapped > 0:
	case g.Job == 1:
		g.crumble()
	case !g.small():
		g.say("It won't come out while you are this tall", 2.5)
	case g.Bait != nil:
		g.say("There is already some down", 1.5)
	default:
		fx, fy := g.facing()
		at := vec{g.At.x + fx*0.7, g.At.y + fy*0.7, 0}
		if !g.H.Over(at.x, at.y).fits(0, 1.9, 0.1) {
			g.say("Somewhere more open", 1.5)
			return
		}
		g.Bait = &at
		g.Baits++
		g.M.smell(g)
		g.say("Back off. It bolts if it sees you coming", 4)
	}
}

// Pay is what the job is worth so far.
func (g *Game) Pay() int {
	pay := fee - perFall*g.Falls - perBait*max(0, g.Baits-1) - perBat*g.Bats
	if g.Job == 0 {
		pay -= int(g.Run) / 2
	} else if pay -= int(g.Run)/4 + perAnt*g.Ants.eaten(); g.Mode == Done {
		pay -= perAnt * g.Ants.left()
	}
	return max(leastPay, pay)
}

func (g *Game) finish() {
	g.Ride = nil
	g.M.State = Caught
	g.Mode, g.Ended = Done, g.Time
	g.ReleaseAll()
	g.Earned += g.Pay()
	if best := &g.Best[g.Job]; *best == 0 || g.Run < *best {
		g.Record, *best = *best > 0, g.Run
	}
}

// Pick shows a job on the title screen, with its room behind the list.
func (g *Game) Pick(job int) {
	g.Job = (job + jobs) % jobs
	g.setUp()
}

const mouseTurns = 0.0024 // radians a pixel

// MouseLook turns and tilts the view by hand.
func (g *Game) MouseLook(x, y float64) {
	if g.Mode != Playing || g.Paused || g.Ride != nil || g.altering() || g.Stun > 0 {
		return
	}
	usual := lookDown * g.Size
	g.Angle += x * mouseTurns
	g.Look = max(-lookMost-usual, min(lookMost-usual, g.Look-y*mouseTurns))
	g.free = true
}

// labels are what the two main buttons would do now.
func (g *Game) labels() (act, bait string) {
	act, bait = "jump", "cheese"
	if g.Job == 1 {
		bait = "crumb"
	}
	switch {
	case g.Mode != Playing:
		act = "start"
	case g.Ride != nil:
		act = "HOLD ON"
	case g.Wrapped > 0:
		act = "WRIGGLE"
	case g.Job == 1 && g.canShut():
		act = "shut lid"
	case g.Job == 1 && g.grabbable():
		act = "GRAB"
	case g.Job == 0 && g.small() && g.M.State == Eat && g.dist() < 2.2:
		act = "jump on"
	}
	return act, bait
}
