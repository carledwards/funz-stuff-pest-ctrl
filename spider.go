package main

import "math"

// The ants' job has a spider. Between trips it spins a web on the way to one of
// the traps you have left, and it takes ants off the back of your trail.
type SpiderState int

const (
	Lurk SpiderState = iota
	Move             // to its new web
	Hunt
	Carry // an ant, home
	Feed
	Shy // of a crowd, or after biting you
)

const (
	spiderWalks = 3.2
	spiderRuns  = 4.0
	spiderSees  = 8.0
	spiderRoams = 13.0 // from its web
	feedsFor    = 4.5
	spiderBites = 0.9
	webWide     = 2.3
	webSlows    = 0.45
	webFrom     = 12 // steps from the back of the trap
	crowdKeeps  = 3.2
	wraps       = 1.6 // seconds to get out without trying
	wriggle     = 0.22
)

type Spider struct {
	At      vec
	Heading float64
	Step    float64
	State   SpiderState
	For     float64
	Web     vec
	Guards  int // which trap
	prey    int
	field   []int
	goal    vec
	refresh float64
	sated   float64 // until it will bite you again
}

func (s *Spider) to(st SpiderState) { s.State, s.For, s.refresh = st, 0, 0 }

// webSpot is on the shortest way from the plant to a trap.
func (g *Game) webSpot(trap int) vec {
	field := g.H.antField(traps[trap].back())
	x, y := int(rampFoot.x), int(rampFoot.y)
	for field[y*houseW+x] > webFrom {
		v := field[y*houseW+x]
		for _, d := range around {
			if field[(y+d[1])*houseW+x+d[0]] == v-1 {
				x, y = x+d[0], y+d[1]
				break
			}
		}
	}
	return vec{float64(x) + 0.5, float64(y) + 0.5, 0}
}

// spin sets the spider on its way to another web, if there is a trap to guard.
func (g *Game) spin() {
	a := g.Ants
	var open []int
	for i := range traps {
		if !a.Used[i] && i != a.Spider.Guards {
			open = append(open, i)
		}
	}
	if len(open) == 0 {
		return
	}
	s := &a.Spider
	if s.Guards < 0 { // it starts by the closest one
		s.Guards = 1
	} else {
		s.Guards = open[g.rng.Intn(len(open))]
	}
	s.Web = g.webSpot(s.Guards)
	for i := range g.H.Cells {
		c := &g.H.Cells[i]
		c.Web = flat(vec{float64(i%houseW) + 0.5, float64(i/houseW) + 0.5, 0}, s.Web) < webWide && c.Floor == 0 && !c.slab() && !c.Solid
	}
	s.to(Move)
}

// safe reports whether something is by a crumb, where ants crowd together.
func (a *Ants) safe(p vec) bool {
	for _, c := range a.Dropped {
		if c.Left > 0 && flat(c.At, p) < crowdKeeps {
			return true
		}
	}
	return false
}

// pick finds the hindmost ant it could go for.
func (s *Spider) pick(g *Game) int {
	best, far := -1, -1.0
	for i := range g.Ants.All {
		n := &g.Ants.All[i]
		if n.Jarred || n.Eaten || !n.Follows && !n.ToJar || n.At.z > 0.5 || g.Ants.safe(n.At) ||
			flat(n.At, s.At) > spiderSees || flat(n.At, s.Web) > spiderRoams || g.trapAt(n.At) >= 0 {
			continue
		}
		if d := flat(n.At, g.At); d > far {
			best, far = i, d
		}
	}
	return best
}

func (g *Game) spiderThinks(dt float64) {
	a := g.Ants
	s := &a.Spider
	s.For += dt
	s.sated = max(0, s.sated-dt)
	// It is as pleased to have you as an ant, but only if you come close.
	if s.sated == 0 && s.State != Feed && s.State != Carry && g.small() && g.Wrapped == 0 && flat(g.At, s.At) < spiderBites && g.At.z < 0.45 {
		g.Wrapped = 1
		g.Bats++
		g.Vel = vec{}
		s.sated = 7
		s.to(Shy)
		g.say("All wrapped up! Wriggle!", 2)
		return
	}
	if s.State != Shy && s.State != Carry && s.State != Feed && a.safe(s.At) {
		s.to(Shy)
	}
	switch s.State {
	case Lurk, Move:
		if s.prey = s.pick(g); s.prey >= 0 {
			s.to(Hunt)
			g.say("SPIDER! It is after the ones at the back", 2.5)
			return
		}
		if s.State == Move {
			if g.spiderWalks(s.Web, spiderWalks, dt); flat(s.At, s.Web) < 0.6 {
				s.to(Lurk)
			}
		}
	case Hunt:
		n := &a.All[s.prey]
		if n.Jarred || g.trapAt(n.At) >= 0 || a.safe(n.At) || n.At.z > 0.5 || flat(n.At, s.Web) > spiderRoams+2 || !n.Follows && !n.ToJar {
			s.to(Move)
			return
		}
		if g.spiderWalks(n.At, spiderRuns, dt); flat(n.At, s.At) < 0.6 {
			n.Eaten, n.Follows, n.ToJar = true, false, false
			g.say("The spider got one!", 2)
			s.to(Carry)
		}
	case Carry:
		if g.spiderWalks(s.Web, spiderWalks, dt); flat(s.At, s.Web) < 0.6 || s.For > 8 {
			s.to(Feed)
		}
	case Feed:
		if s.For > feedsFor {
			s.to(Move)
		}
	case Shy:
		from := g.At
		for _, c := range a.Dropped {
			if flat(c.At, s.At) < crowdKeeps+1 {
				from = c.At
			}
		}
		if d := flat(s.At, from); d > 0.01 && d < 6 {
			was := s.At
			g.H.creep(&s.At, (s.At.x-from.x)/d*spiderWalks*dt, (s.At.y-from.y)/d*spiderWalks*dt)
			s.turn(was)
		}
		if s.For > 2.5 {
			s.to(Move)
		}
	}
}

func (g *Game) spiderWalks(to vec, speed, dt float64) {
	s := &g.Ants.Spider
	if s.refresh -= dt; s.refresh <= 0 {
		s.refresh = 0.25
		s.field = g.H.antField(to)
	}
	was := s.At
	if flat(s.At, to) < 1.5 {
		if d := flat(s.At, to); d > 0.01 {
			far := min(d, speed*dt)
			g.H.creep(&s.At, (to.x-s.At.x)/d*far, (to.y-s.At.y)/d*far)
		}
	} else {
		g.H.follow(&s.At, s.field, to, 0, 0, speed*dt)
	}
	s.turn(was)
}

func (s *Spider) turn(was vec) {
	if d := flat(was, s.At); d > 1e-6 {
		s.Step += d
		s.Heading += turnTo(s.Heading, math.Atan2(s.At.y-was.y, s.At.x-was.x)) * min(1, d*5)
	}
}

func (s *Spider) look(now float64) []billboard {
	step := int(s.Step*4) % 2
	b := billboard{at: s.At, wide: 2.3, high: 1.35, art: spiderArt[step]}
	if s.State == Hunt { // up on its toes
		b.high = 1.6
	}
	all := []billboard{b}
	if s.State == Carry || s.State == Feed {
		at := s.At
		at.z += 0.15
		all = append(all, billboard{at: at, wide: 0.7, high: 0.4, art: bundleArt, glow: 0.2})
	}
	return all
}

// webbed draws the silk over your eyes.
func (cv *Canvas) webbed(left float64) {
	cx, cy := float64(cv.W)*0.5, float64(cv.H)*0.45
	for y := 0; y < cv.H; y++ {
		for x := 0; x < cv.W; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			r, t := math.Hypot(dx, dy)/float64(cv.H), (math.Atan2(dy, dx)+math.Pi)/(2*math.Pi)*12
			sag := r + 0.05*math.Abs(frac(t)-0.5)
			if frac(sag*7) < 0.14 || math.Min(frac(t), 1-frac(t))*r < 0.025 {
				i := y*cv.W + x
				cv.Pix[i] = cv.Pix[i].mix(Color{236, 240, 248}, 0.35+0.5*left)
			}
		}
	}
}

var (
	spiderArt = [2]*Sprite{
		mirror("...v.......", "..v.v..v...", ".v..v.v.v..", ".v...vv..vv", "v..vvv.vvVV", "v.v...vvVVV", "..v.vvvvVrr", "..vv..vvVVr",
			".v.vvvvvvVV", ".v.v..vrrvv", ".v.v.v.vvvv", "v..v.v..wvv", "v.v...v...."),
		mirror("....v......", "...v.v.v...", "..v..vv.v..", "..v...v..vv", ".v.vvvvvvVV", ".v.v..vvVVV", ".v..vvvvVrr", "v..v..vvVVr",
			"v.v.vvvvvVV", "v.v.v.vrrvv", ".v.v.v.vvvv", ".v.v..v.wvv", "v..v..v...."),
	}
	bundleArt = art("..WqWWq...", "WqWWqWWqW.", "qWWqWWqWWq", ".WqWWqWWq.")
)
