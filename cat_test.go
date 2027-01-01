package main

import (
	"math"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// withCat is you, small, with a cat in the room.
func withCat(x, y, angle float64) *Game {
	g := shrunk(x, y, angle)
	g.Cat = &Cat{At: catBed, Heading: math.Pi, nap: 1e9}
	return g
}

func TestNoiseWakesTheCat(t *testing.T) {
	g := withCat(30, 32, east)
	if ticks(g, 60*30); g.Cat.Noise > 0 || g.Cat.up() {
		t.Error("the cat wakes by itself")
	}
	handleKey(g, Key{Cmd: CmdForward})
	if ticks(g, 60*5); g.Cat.Noise > 0 {
		t.Error("walking far away should be silent")
	}
	g.ReleaseAll()
	g.Jump()
	ticks(g, 60*1)
	if one := g.Cat.Noise; one <= 0 || one > 0.15 {
		t.Errorf("one jump makes %.2f", one)
	}
	if ticks(g, 60*5); g.Cat.Noise > 0 {
		t.Error("the noise never fades")
	}
	g.At = vec{22, 15, 0}
	for i := 0; i < 60*40 && !g.Cat.up(); i++ {
		g.Jump()
		g.Tick(dt)
	}
	if !g.Cat.up() {
		t.Error("it slept through all that jumping")
	}
}

func TestCatPouncesAndForgives(t *testing.T) {
	g := withCat(26.5, 14, east)
	g.Cat.to(Prowl)
	g.Cat.goal = g.At
	warned := 0
	for i := 0; i < 60*12 && g.Bats == 0; i++ {
		if g.Tick(dt); g.Cat.State == Crouch {
			warned++
		}
	}
	if g.Bats != 1 || warned < 40 || g.Pay() > fee-perBat {
		t.Fatalf("batted %d times after %d ticks of warning, pay %d", g.Bats, warned, g.Pay())
	}
	was := g.At
	if ticks(g, 90); flat(was, g.At) < 1 || !g.room(g.At.x, g.At.y, smallWide, 0.6, maxStep) {
		t.Errorf("batted from %+v to %+v", was, g.At)
	}
	if ticks(g, 60*20); g.Bats != 1 || g.Cat.State != Asleep {
		t.Errorf("it should be back in bed: state %d, %d bats", g.Cat.State, g.Bats)
	}
}

func TestHidingFromTheCat(t *testing.T) {
	g := withCat(4, 14, east) // under the cupboards
	g.Cat.to(Prowl)
	g.Cat.goal = vec{8.5, 14.5, 0}
	for i := 0; i < 60*15; i++ {
		if g.Tick(dt); g.Bats > 0 {
			t.Fatal("it got under the cupboards")
		}
	}
	if g.Cat.up() {
		t.Error("it never gives up")
	}
	g = withCat(26.5, 14, east)
	g.Cat.to(Crouch)
	g.Cat.At = vec{23, 14, 0}
	ticks(g, int((crouchFor+0.05)*tickRate))
	handleKey(g, Key{Cmd: CmdStepRight}) // a sidestep as it leaps
	if ticks(g, 40); g.Bats > 0 {
		t.Error("there is no dodging it")
	}
}

func TestCatOnTheRide(t *testing.T) {
	g := riding(24, 12, west)
	g.Cat = &Cat{At: catBed, Heading: math.Pi, nap: 1e9}
	g.Ride.Next = 1e9
	for i := 0; i < 60*6 && g.Ride != nil; i++ {
		g.Ride.Lean = 0
		if g.Tick(dt); flat(g.M.At, g.Cat.At) < 1 {
			t.Fatal("rode through the cat")
		}
	}
	g = riding(24, 12, east)
	g.Cat = &Cat{At: vec{21, 12, 0}}
	g.Cat.to(Crouch)
	g.Cat.For = crouchFor
	g.Ride.Next = 1e9
	if ticks(g, 40); g.Ride != nil || g.Bats != 1 || g.Falls != 0 {
		t.Errorf("riding %v, batted %d, falls %d", g.Ride != nil, g.Bats, g.Falls)
	}
}

func TestDrawsTheNemeses(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(minCols, minLines)
	for st := Asleep; st <= Home; st++ {
		for a := 0.0; a < 6.3; a += 0.7 {
			g := withCat(21, 15, 2.5)
			g.Cat.to(st)
			g.Cat.Heading, g.Cat.Noise, g.Time = a, a/6.3, a
			draw(s, &Canvas{}, g)
		}
	}
	for st := Lurk; st <= Shy; st++ {
		g := spiderScene()
		g.Ants.Spider.to(st)
		g.Angle, g.Wrapped = east, float64(st%2)
		draw(s, &Canvas{}, g)
	}
}

func TestCatRounds(t *testing.T) {
	g := withCat(4, 14, east) // out of the way
	home := g.H.Field(int(catBed.x), int(catBed.y), catTall)
	for _, p := range catRounds {
		if home[g.H.index(p)] < 0 {
			t.Errorf("the cat can't get to %v", p)
		}
	}
	g.Cat.nap = 1
	strolled, far := 0, 0.0
	for i := 0; i < 60*70; i++ {
		if g.Tick(dt); g.Cat.State == Stroll {
			strolled++
		}
		far = max(far, flat(g.Cat.At, catBed))
	}
	if strolled < 60*8 || far < 8 || g.Bats > 0 || g.Cat.State != Asleep && g.Cat.nap > 0 {
		t.Errorf("strolled for %d ticks, %.0f cells off, batted %d, state %d", strolled, far, g.Bats, g.Cat.State)
	}
}

func TestStealth(t *testing.T) {
	// The cat stands at 30,14 looking east. Where you are decides everything.
	seen := func(x, y float64, walk bool, secs int) *Game {
		g := withCat(x, y, north)
		g.Cat.At, g.Cat.Heading = vec{30, 14, 0}, east
		g.Cat.to(Stroll)
		g.Cat.stop = 0
		for i := 0; i < 60*secs && !g.Cat.up(); i++ {
			g.Cat.rounds, g.Cat.Heading = []vec{{30, 14, 0}}, east
			g.Cat.At = vec{30, 14, 0}
			g.Vel = vec{}
			if walk {
				g.Vel.x = 2
				g.At = vec{x, y, 0}
			}
			g.Tick(dt)
		}
		return g
	}
	if g := seen(38, 14, true, 4); !g.Cat.up() {
		t.Errorf("walked about in front of it, and it got to %.2f", g.Cat.Noise)
	}
	if g := seen(38, 14, true, 1); g.Cat.up() {
		t.Error("no time to get out of sight")
	}
	if g := seen(38, 14, false, 6); g.Cat.up() || g.Cat.Noise > 0 {
		t.Error("standing still at a distance should work")
	}
	if g := seen(24, 14, true, 6); g.Cat.up() || g.Cat.Noise > 0 {
		t.Error("it has eyes in the back of its head")
	}
	if g := seen(34, 4, true, 6); g.Cat.up() {
		t.Error("it sees under the cupboards")
	}
}

func TestMouseKeepsAwayFromTheCat(t *testing.T) {
	g := withCat(4, 14, east)
	g.Cat.to(Stroll)
	g.Cat.At, g.Cat.stop = vec{30.5, 14, 0}, 1e9
	g.M = Mouse{At: vec{36.5, 14.5, 0}, State: Eat}
	g.Bait = &vec{36.5, 14.5, 0}
	if g.Tick(dt); g.M.State != Bolt || g.Bait == nil {
		t.Errorf("mouse %d, cheese left %v", g.M.State, g.Bait != nil)
	}
}

// However it was disturbed, it always ends up back in bed.
func TestCatGetsHome(t *testing.T) {
	for x := 7.3; x < houseW-1; x += 2.3 {
		for y := 7.3; y < houseH-1; y += 2.3 {
			g := withCat(3, 4, east)
			if !g.H.Over(x, y).fits(0, catTall, 0.1) || g.H.Field(int(catBed.x), int(catBed.y), catTall)[int(y)*houseW+int(x)] < 0 {
				continue
			}
			g.Cat.At = vec{x, y, 0}
			g.Cat.to(Home)
			for i := 0; i < 60*40 && g.Cat.State == Home; i++ {
				g.Tick(dt)
			}
			if g.Cat.State != Asleep {
				t.Fatalf("from %.1f,%.1f it got stuck at %+v", x, y, g.Cat.At)
			}
		}
	}
}
