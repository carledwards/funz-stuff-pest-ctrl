package main

import (
	"math"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

const dt = 1.0 / tickRate

func ticks(g *Game, n int) {
	for i := 0; i < n; i++ {
		g.Tick(dt)
	}
}

// shrunk is a game with the clues found, at pest size.
func shrunk(x, y, angle float64) *Game {
	g := NewGame(1)
	g.Mode, g.Size, g.Wants, g.Tilt = Playing, 0, 0, 0
	g.At, g.Angle = vec{x, y, 0}, angle
	g.M.State, g.M.For = Hide, -1e9
	g.Cat = nil
	return g
}

func TestKitchen(t *testing.T) {
	g := NewGame(1)
	for i := 0; i < houseW; i++ {
		for j := 0; j < houseH; j++ {
			if edge := i == 0 || j == 0 || i == houseW-1 || j == houseH-1; edge != g.H.At(i, j).Solid {
				t.Errorf("wall trouble at %d,%d", i, j)
			}
		}
	}
	if !g.room(g.At.x, g.At.y, bigWide, 17, maxStep) {
		t.Error("you start inside the furniture")
	}
	trap := g.H.Field(4, 36, riderTall)
	for _, p := range []vec{hole, {24.5, 9.5, 0}, {8.5, 16.5, 0}, {26.5, 21.5, 0}} {
		if trap[int(p.y)*houseW+int(p.x)] < 0 {
			t.Errorf("can't ride from %v to the trap", p)
		}
	}
	// At full height there is room to walk right round the table.
	g.At.z = 0
	for i := 0.0; i <= 1; i += 0.01 {
		for _, p := range []vec{{18 + 22*i, 16, 0}, {18 + 22*i, 33, 0}, {18, 16 + 17*i, 0}, {40, 16 + 17*i, 0}} {
			if !g.room(p.x, p.y, bigWide, 17, maxStep) {
				t.Fatalf("something blocks the way round the table at %.1f,%.1f", p.x, p.y)
			}
		}
	}
	// Under the cupboards there is room for a mouse, but not with a rider.
	if c := g.H.At(10, 3); !c.fits(0, mouseTall, 0.1) || c.fits(0, riderTall, 0.1) || c.fits(0, 17, 0.1) {
		t.Error("the cupboards are the wrong height")
	}
}

func TestAlteringSize(t *testing.T) {
	g := shrunk(45.5, 33.5, west)
	g.Size, g.Wants = 1, 1
	g.Alter()
	last := g.eye().z
	for g.altering() {
		g.Tick(dt)
		if z := g.eye().z; z > last || z < last*0.91 {
			t.Fatalf("the view jumped from %.2f to %.2f", last, z)
		} else {
			last = z
		}
	}
	if !g.small() || math.Abs(last-smallEye) > 0.01 {
		t.Errorf("size %.2f, eyes at %.2f", g.Size, last)
	}
	g.At = vec{26, 21.5, 0} // under the table
	if g.Alter(); g.altering() {
		t.Error("grew up through the table")
	}
	g.At = vec{45.5, 33.5, 0}
	g.Alter()
	if ticks(g, 200); !g.big() {
		t.Error("couldn't grow back in the open")
	}
}

const north, east, south, west = -math.Pi / 2, 0, math.Pi / 2, math.Pi

func TestWalkingUnderThings(t *testing.T) {
	walk := func(size float64) float64 {
		g := shrunk(26.5, 14, south)
		g.Size, g.Wants = size, size
		handleKey(g, Key{Cmd: CmdForward})
		ticks(g, 60*5)
		return g.At.y
	}
	if x := walk(0); x < 22 {
		t.Errorf("small, we got only to %.1f under the table", x)
	}
	if x := walk(1); x > 17.1 {
		t.Errorf("full size, we walked through the table to %.1f", x)
	}
}

func TestMouseNotices(t *testing.T) {
	for _, c := range []struct {
		from  float64 // where you stand, as it faces east
		state State
	}{{2, Bolt}, {-2, Eat}} {
		g := shrunk(20+c.from, 9.5, east)
		g.M = Mouse{At: vec{20, 9.5, 0}, State: Eat}
		ticks(g, 5)
		if g.M.State != c.state {
			t.Errorf("from %+.0f it is in state %d", c.from, g.M.State)
		}
	}
	// It comes for cheese, and leaves when that is gone.
	g := shrunk(8, 26, west)
	g.M = Mouse{At: vec{24.5, 9.5, 0}, State: Roam}
	g.Bait = &vec{20.5, 9.5, 0}
	g.M.smell(g)
	ate := false
	for i := 0; i < 60*40; i++ {
		g.Tick(dt)
		ate = ate || g.M.State == Eat
	}
	if !ate || g.Bait != nil {
		t.Errorf("ate %v, cheese left %v", ate, g.Bait != nil)
	}
}

// riding is a game on the mouse's back.
func riding(x, y, heading float64) *Game {
	g := shrunk(x, y, heading)
	g.M = Mouse{At: vec{x, y, 0}, Heading: heading, State: Eat}
	g.mount()
	return g
}

func TestRodeo(t *testing.T) {
	g := riding(20, 9.5, west)
	if ticks(g, 60*12); g.Falls == 0 {
		t.Error("you can stay on without doing anything")
	}
	g = riding(20, 9.5, west)
	handleKey(g, Key{Cmd: CmdRight})
	if ticks(g, 60*2); g.Falls == 0 {
		t.Error("you can lean one way for ever")
	}
	for _, way := range []float64{-1, 1} { // the ears must tell the truth
		g = riding(20, 9.5, west)
		g.Ride.Next, g.Ride.Throws = 0.5, 0.5*way
		if g.Ride.Warning() != way {
			t.Error("wrong warning")
		}
		if ticks(g, 55); g.Ride == nil || g.Ride.Lean*way < 0.2 {
			t.Errorf("thrown the wrong way: %+v", g.Ride)
		}
	}
	loose, tight := riding(20, 9.5, west), riding(20, 9.5, west)
	handleKey(tight, Key{Cmd: CmdAct})
	for _, g := range []*Game{loose, tight} {
		g.Ride.Next = 0.01
		ticks(g, 30)
	}
	if math.Abs(tight.Ride.Lean) > math.Abs(loose.Ride.Lean)*0.5 || tight.Ride.Grip >= 1 {
		t.Errorf("holding tight: %.2f against %.2f", tight.Ride.Lean, loose.Ride.Lean)
	}
	g = riding(12, 7.2, north)
	g.Ride.Next = 1e9
	g.M.At.y = 6.8
	g.Ride.For = settlesIn
	if ticks(g, 2); g.Ride != nil || !strings.Contains(g.Msg, "Scraped") {
		t.Error("rode under the cupboards")
	}
	for y := 35.3; y < 39; y += 0.4 { // any way in counts, at once
		g = riding(8.2, y, west)
		g.Ride.Next = 1e9
		if ticks(g, 20); g.Mode != Done {
			t.Errorf("rode in at %.1f and it didn't count: %+v", y, g.M.At)
		}
	}
	g = riding(9, 37, west)
	g.Ride.Next = 1e9
	if ticks(g, 60*2); g.Mode != Done {
		t.Errorf("rode into the trap and nothing happened: %+v", g.M.At)
	}
}

func TestPay(t *testing.T) {
	g := NewGame(1)
	if g.Pay() != fee {
		t.Errorf("starts at %d", g.Pay())
	}
	if g.Falls = 100; g.Pay() != leastPay {
		t.Errorf("should never pay %d", g.Pay())
	}
}

func TestDrawsEverywhere(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{64, 20}, {80, 24}, {100, 30}, {200, 60}, {40, 10}} {
		s.SetSize(size[0], size[1])
		cv := &Canvas{}
		for _, tall := range []float64{0, 0.5, 1} {
			g := shrunk(30, 20, 1)
			g.Size, g.Wants = tall, tall
			draw(s, cv, g)
			for x := 1; x < houseW-1 && size[0] < 100; x += 2 {
				for y := 1; y < houseH-1; y += 2 {
					if c := g.H.At(x, y); c.fits(c.Floor, g.between(0.6, 17), 0) {
						g.At, g.Angle = vec{float64(x) + 0.5, float64(y) + 0.5, c.Floor}, float64(x*7+y*3)
						cv.Draw(g)
					}
				}
			}
		}
		g := riding(20, 9.5, west)
		g.Ride.Lean = 0.9
		draw(s, cv, g)
		for _, m := range []Mode{Title, Done} {
			g = NewGame(1)
			g.Mode, g.Time = m, 2
			draw(s, cv, g)
		}
	}
}

// bot does the whole job through the same keys as a person.
type bot struct {
	g       *Game
	slow    int // ticks between looking at the ride and doing something about it
	lean    float64
	wait    int
	careful bool // waits for slow ants
	was     vec
	still   int
	tries   int // how often it has seen us coming
	bolting bool
	alone   bool // nobody followed last time
	wary    bool // keeps away from the spider
	sneak   bool // got round behind it, and closing in
}

func (b *bot) hold(c Cmd, on bool) {
	if b.g.held[c] != on {
		handleKey(b.g, Key{Cmd: c, Release: !on})
	}
}

func (b *bot) face(x, y float64) float64 {
	off := turnTo(b.g.Angle, math.Atan2(y-b.g.At.y, x-b.g.At.x))
	b.hold(CmdRight, off > 0.06)
	b.hold(CmdLeft, off < -0.06)
	return math.Abs(off)
}

func (b *bot) next(x, y float64, to vec, tall float64) (float64, float64) {
	far := b.g.H.Field(int(to.x), int(to.y), tall)
	cx, cy := int(x), int(y)
	for i := 0; i < 3; i++ {
		for _, a := range around {
			if v, n := far[(cy+a[1])*houseW+cx+a[0]], far[cy*houseW+cx]; v >= 0 && (v < n || n < 0) {
				cx, cy = cx+a[0], cy+a[1]
				break
			}
		}
	}
	return float64(cx) + 0.5, float64(cy) + 0.5
}

func (b *bot) walk(to vec) {
	x, y := b.next(b.g.At.x, b.g.At.y, to, 0.6)
	b.hold(CmdForward, b.face(x, y) < 0.4)
}

func (b *bot) turn() {
	g := b.g
	if bolts := g.M.State == Bolt; bolts != b.bolting {
		if b.bolting = bolts; bolts {
			b.tries++
		}
	}
	switch {
	case g.altering() || g.Stun > 0:
	case g.Cat.up() && g.Ride == nil && g.small():
		b.sneak = false
		if b.hold(CmdForward, false); !g.hidden() {
			b.walk(g.nearestCover())
		}
	case g.Cat.about() && g.Ride == nil && g.small() && (g.Cat.Noise > 0.2 || g.hidden() && g.Cat.State == Stroll && flat(g.At, g.Cat.At) < 16):
		b.sneak = false
		if b.hold(CmdForward, false); !g.hidden() {
			b.walk(g.nearestCover())
		}
	case g.Ride != nil:
		b.hold(CmdForward, false)
		if b.wait--; b.wait > 0 {
			return
		}
		b.wait = b.slow
		r := g.Ride
		x, y := b.next(g.M.At.x, g.M.At.y, vec{4.5, 37, 0}, riderTall)
		off := turnTo(g.M.Heading, math.Atan2(y-g.M.At.y, x-g.M.At.x))
		lean := 0.0
		if math.Abs(r.Lean) > 0.3 {
			lean = -r.Lean
		} else if math.Abs(off) > 0.15 {
			lean = off
		}
		b.hold(CmdRight, lean > 0)
		b.hold(CmdLeft, lean < 0)
		b.hold(CmdAct, math.Abs(r.Lean) > 0.7 || g.H.Field(4, 36, riderTall)[int(g.M.At.y)*houseW+int(g.M.At.x)] < 0)
	case g.big():
		handleKey(g, Key{Cmd: CmdAlter})
	case g.M.State == Hide || g.M.State == Bolt || g.M.State == Roam && g.Bait == nil:
		spot := vec{38.5, 30.5, 0}
		if math.Hypot(spot.x-g.At.x, spot.y-g.At.y) > 1 {
			b.walk(spot)
		} else if b.hold(CmdForward, false); g.M.State == Roam {
			handleKey(g, Key{Cmd: CmdBait})
		}
	case g.M.State == Eat:
		c, s := math.Cos(g.M.Heading), math.Sin(g.M.Heading)
		back := vec{g.M.At.x - c*2, g.M.At.y - s*2, 0}
		ahead := (g.At.x-g.M.At.x)*c + (g.At.y-g.M.At.y)*s
		b.sneak = ahead < -1.3 || b.sneak && ahead < -0.1
		if !b.sneak {
			side := math.Copysign(3.6, -(g.At.x-g.M.At.x)*s+(g.At.y-g.M.At.y)*c)
			back.x, back.y = back.x-s*side, back.y+c*side
			b.walk(back)
			return
		}
		b.hold(CmdForward, b.face(g.M.At.x, g.M.At.y) < 0.3)
		if g.dist() < 1.7 && g.grounded() {
			handleKey(g, Key{Cmd: CmdAct})
		}
	default: // out of its sight
		b.sneak = false
		if away := []vec{{44.5, 34.5, 0}, {30.5, 34.5, 0}, {44.5, 18.5, 0}}[b.tries%3]; math.Hypot(away.x-g.At.x, away.y-g.At.y) > 1 {
			b.walk(away)
		} else {
			b.hold(CmdForward, false)
		}
	}
}

func (b *bot) play(secs int) *Game {
	handleKey(b.g, Key{Cmd: CmdAct})
	for i := 0; i < secs*tickRate && b.g.Mode != Done; i++ {
		if b.g.Job == 1 {
			b.antTurn()
		} else {
			b.turn()
		}
		ticks(b.g, 1)
	}
	return b.g
}

func TestTheJobCanBeDone(t *testing.T) {
	for seed := int64(1); seed <= 6; seed++ {
		g := (&bot{g: NewGame(seed), slow: 9}).play(400)
		if g.Mode != Done {
			t.Errorf("seed %d: stuck at %.1f tall, at %.1f,%.1f, mouse %+v, falls %d: %s", seed, g.Size, g.At.x, g.At.y, g.M.State, g.Falls, g.order())
		}
	}
}

func TestLooking(t *testing.T) {
	up, down := Key{Cmd: CmdForward}, Key{Cmd: CmdBack}
	shift := decodeKitty("57441;2", 'u')
	for _, tall := range []float64{0, 1} {
		g := shrunk(45.5, 33.5, west)
		g.Size, g.Wants = tall, tall
		ticks(g, 60)
		at, level := g.At, g.Tilt
		handleKey(g, shift)
		handleKey(g, up)
		ticks(g, 30)
		if g.Tilt < level+0.3 || g.At != at {
			t.Errorf("size %v, shift and up: tilt %.2f from %.2f, moved %v", tall, g.Tilt, level, g.At != at)
		}
		handleKey(g, Key{Cmd: CmdForward, Release: true})
		handleKey(g, down)
		ticks(g, 60)
		if g.Tilt > level-0.2 {
			t.Errorf("size %v, shift and down: tilt %.2f from %.2f", tall, g.Tilt, level)
		}
		handleKey(g, Key{Cmd: CmdBack, Release: true})
		handleKey(g, Key{Cmd: CmdShift, Release: true})
		ticks(g, 20) // the view eases to a stop
		tilt := g.Tilt
		if ticks(g, 60); math.Abs(g.Tilt-tilt) > 0.05 {
			t.Error("the view didn't stay where it was put")
		}
		handleKey(g, up)
		if ticks(g, 120); math.Abs(g.Tilt-level) > 0.05 || g.At == at {
			t.Error("walking on should level the view")
		}
		g.ReleaseAll()
		handleTap(g, tcellCmd(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModShift)))
		if ticks(g, 10); g.Tilt < level+0.05 {
			t.Error("no looking up without key releases")
		}
	}
}

func TestNeverStuckAfterAFall(t *testing.T) {
	for x := 1.05; x < houseW-1; x += 0.3 {
		for y := 1.05; y < houseH-1; y += 0.3 {
			g := shrunk(x, y, x*3+y)
			if !g.H.Over(x, y).fits(0, mouseTall, 0.1) {
				continue
			}
			g.M = Mouse{At: vec{x, y, 0}, Heading: x*3 + y}
			g.Ride = &Ride{Lean: 1}
			g.tumble("")
			if !g.room(g.At.x, g.At.y, smallWide, 0.6, maxStep) {
				t.Fatalf("falling off at %.2f,%.2f leaves you stuck at %+v", x, y, g.At)
			}
		}
	}
}

// Leaning into something must not pin the mouse against it.
func TestNeverPinned(t *testing.T) {
	for x := 7.5; x < houseW-1; x += 1.5 {
		for y := 7.5; y < houseH-1; y += 1.5 {
			for _, lean := range []Cmd{CmdLeft, CmdRight} {
				g := shrunk(x, y, 0)
				if !g.H.Over(x, y).fits(0, riderTall, 0.1) {
					continue
				}
				g = riding(x, y, x+y*2)
				handleKey(g, Key{Cmd: lean})
				still := 0
				for i := 0; i < 60*8 && g.Ride != nil; i++ {
					g.Ride.Lean, g.Ride.Next = 0, 1e9
					was := g.M.At
					if g.Tick(dt); g.M.At != was {
						still = 0
					} else if still++; still > 60 && g.Mode == Playing {
						t.Fatalf("pinned for a second at %.2f,%.2f", was.x, was.y)
					}
				}
			}
		}
	}
}

func TestRidingMeters(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(minCols, minLines)
	for _, c := range []struct {
		next, throws, grip float64
		want               string
	}{{2, 1, 1, ""}, {0.3, 1, 1, "HOLD SPACE!"}, {0.3, 1, 0, "LEAN LEFT!"}, {0.3, -1, 0, "LEAN RIGHT!"}} {
		g := riding(24, 10.5, west)
		g.Ride.Next, g.Ride.Throws, g.Ride.Grip = c.next, c.throws, c.grip
		draw(s, &Canvas{}, g)
		var all strings.Builder
		for y := 0; y < minLines; y++ {
			for x := 0; x < minCols; x++ {
				ch, _, _, _ := s.GetContent(x, y)
				all.WriteRune(ch)
			}
		}
		seen := all.String()
		if strings.Count(seen, "FALL") != 2 || !strings.Contains(seen, "GRIP: hold space") || !strings.Contains(seen, "FEE $") {
			t.Errorf("%+v: a meter is missing", c)
		}
		for _, w := range []string{"HOLD SPACE!", "LEAN LEFT!", "LEAN RIGHT!"} {
			if strings.Contains(seen, w) != (w == c.want) {
				t.Errorf("%+v: %q shown %v", c, w, w != c.want)
			}
		}
	}
}

func TestHatWaves(t *testing.T) {
	g := riding(20, 9.5, west)
	g.Ride.Next = 1e9
	if ticks(g, 30); g.Ride.Wave < 1 {
		t.Errorf("the hat should be up by now: %.2f", g.Ride.Wave)
	}
	handleKey(g, Key{Cmd: CmdAct})
	if ticks(g, 15); g.Ride.Wave > 0 {
		t.Errorf("holding tight takes both hands: %.2f", g.Ride.Wave)
	}
	// It must never hide where you are going, whatever shape the screen is.
	for _, size := range [][2]int{{80, 36}, {100, 48}, {200, 100}, {60, 70}, {60, 90}} {
		for i := 0; i < 60; i++ {
			g.Ride.Wave, g.Ride.For, g.Ride.Lean = 1, float64(i)*0.05, math.Sin(float64(i))
			cv := &Canvas{}
			cv.Resize(size[0], size[1])
			cv.waveHat(g, float64(size[0])/2+7*float64(size[1])/40, float64(size[1])*0.9, max(1, float64(size[1])/40))
			for y := 0; y < size[1]*3/4; y++ {
				if x := size[0] / 2; cv.Pix[y*size[0]+x] != (Color{}) {
					t.Fatalf("%v: the hat covers the way ahead", size)
				}
			}
		}
	}
}
