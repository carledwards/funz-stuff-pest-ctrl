package main

import (
	"math"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// What the browser sends: a stick, taps on the picture, and the mouse.
func TestStickTapAndMouse(t *testing.T) {
	g := NewGame(1)
	stick := func(x, y float64) { handleKey(g, Key{Cmd: CmdStick, X: x, Y: y}) }
	stick(0, -0.9)
	if g.Job != 1 {
		t.Error("a flick down should pick the next job")
	}
	stick(0, -1)
	if g.Job != 1 {
		t.Error("holding it shouldn't go on")
	}
	stick(0, 0)
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(64, 20)
	for job := jobs - 1; job >= 0; job-- {
		g = NewGame(1)
		draw(s, &Canvas{}, g)
		if handleKey(g, Key{Cmd: CmdTap, X: 20, Y: float64(jobRow[job])}); g.Job != job || g.Mode != Playing {
			t.Errorf("tapping job %d: job %d, mode %d", job, g.Job, g.Mode)
		}
	}
	g = shrunk(20, 13, west)
	stick(0, 1)
	ticks(g, 60)
	full := 20 - g.At.x
	g = shrunk(20, 13, west)
	stick(0, 0.4)
	ticks(g, 60)
	if part := 20 - g.At.x; full < 2.5 || part > full*0.55 || part < full*0.25 {
		t.Errorf("a full push walks %.1f, a small one %.1f", full, part)
	}
	g = riding(24, 30, west)
	g.Ride.Next = 1e9
	stick(1, 0)
	if ticks(g, 30); g.Ride == nil || g.Ride.Lean < 0.1 {
		t.Error("the stick doesn't lean")
	}
	g = shrunk(20, 13, west)
	was := g.Angle
	handleKey(g, Key{Cmd: CmdLook, X: 100, Y: -100})
	ticks(g, 60)
	up := g.Tilt
	handleKey(g, Key{Cmd: CmdForward})
	if ticks(g, 60); g.Angle <= was || up < 0.15 || math.Abs(g.Tilt-up) > 0.02 {
		t.Errorf("mouse: angle %.2f from %.2f, tilt %.2f then %.2f walking", g.Angle, was, up, g.Tilt)
	}
}

// A phone has no keys, so nothing may ask for one.
func TestPhoneWords(t *testing.T) {
	touch = true
	defer func() { touch = false }()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(64, 20)
	paused := NewGame(1)
	paused.Mode, paused.Paused = Playing, true
	eating := shrunk(20, 9.5, east)
	eating.M = Mouse{At: vec{21.5, 9.5, 0}, State: Eat}
	ride := riding(24, 10.5, west)
	ride.Ride.Next = 0.3
	hunted, wrapped, chased := spiderScene(), spiderScene(), NewGame(1)
	hunted.Ants.Spider.to(Hunt)
	wrapped.Wrapped = 1
	chased.Mode, chased.Size, chased.Wants = Playing, 0, 0
	chased.Cat.to(Prowl)
	done := NewGame(1)
	done.finish()
	done.Time += 2
	for i, g := range []*Game{NewGame(1), paused, eating, ride, done, shrunk(20, 9.5, east), amongAnts(1, vec{pile.x - 1, pile.y, 0}, 0), hunted, wrapped, chased} {
		draw(s, &Canvas{}, g)
		var all strings.Builder
		for y := 0; y < 20; y++ {
			for x := 0; x < 64; x++ {
				ch, _, _, _ := s.GetContent(x, y)
				all.WriteRune(ch)
			}
			all.WriteByte('\n')
		}
		for _, w := range []string{"space", "SPACE", "(Z)", "(G)", "Z:", "G:", "quit", "shift"} {
			if strings.Contains(all.String(), w) {
				t.Errorf("screen %d asks a phone for %q", i, w)
			}
		}
	}
}
