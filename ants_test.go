package main

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// amongAnts is the second job, already small.
func amongAnts(seed int64, at vec, angle float64) *Game {
	g := NewGame(seed)
	g.Job = 1
	g.setUp()
	g.Mode, g.Size, g.Wants, g.Tilt = Playing, 0, 0, 0
	g.At, g.Angle = at, angle
	g.At.z = g.H.Over(at.x, at.y).Floor
	return g
}

func TestLounge(t *testing.T) {
	g := amongAnts(1, jarMouth, 0)
	for name, to := range map[string]vec{"the jar": jarBack, "the jar's mouth": jarMouth, "the ruler": rampFoot} {
		if n := g.Ants.home[g.H.index(to)]; n < 0 || n > 110 {
			t.Errorf("ants walk %d cells to %s", n, name)
		}
	}
	for i := range g.Ants.All {
		if a := g.Ants.All[i]; g.Ants.home[g.H.index(a.At)] < 0 {
			t.Errorf("ant %d starts stuck at %+v", i, a.At)
		}
	}
	// Every open spot has a way out, for you as well as for them.
	for x := 1; x < houseW-1; x++ {
		for y := 1; y < houseH-1; y++ {
			if c := g.H.At(x, y); (c.Ch == '.' || c.Ch == 'r' || c.Ch == 'D') && g.Ants.home[y*houseW+x] < 0 {
				t.Errorf("no way out of %d,%d", x, y)
			}
		}
	}
	g.setUp()
	if !g.room(g.At.x, g.At.y, bigWide, 17, maxStep) {
		t.Error("you start inside the furniture")
	}
}

func TestPencilsStopAntsNotYou(t *testing.T) {
	g := amongAnts(1, vec{14, 37, 0}, east)
	if walkable(g.H.At(15, 37), g.H.At(16, 37), antTall) {
		t.Error("ants can climb a pencil")
	}
	g.Ants.Sugar = Held
	handleKey(g, Key{Cmd: CmdForward})
	if ticks(g, 60*2); g.At.x > 16 {
		t.Fatal("walked through a pencil")
	}
	g.Jump()
	if ticks(g, 60*2); g.At.x < 17 {
		t.Errorf("couldn't jump a pencil with the sugar: %+v", g.At)
	}
}

func TestTakingSugar(t *testing.T) {
	g := amongAnts(1, vec{pile.x - 1, pile.y, 0}, east)
	still := *g.Ants
	ticks(g, 60)
	if g.Ants.Sugar != InPile || g.Ants.nips > 0 || still.Hold != 1 {
		t.Error("the ants mind you before you have done anything")
	}
	g.Act()
	if g.Ants.Sugar != Held || g.Ants.Crumbs != crumbCount {
		t.Fatal("couldn't take any sugar")
	}
	// Stand still and they take it back, and then home.
	for i := 0; i < 60*20 && g.Ants.Sugar == Held; i++ {
		g.Tick(dt)
	}
	if g.Ants.Sugar != Loose || g.Falls != 1 {
		t.Fatalf("sugar %d, lost %d times", g.Ants.Sugar, g.Falls)
	}
	if !g.grabbable() {
		t.Error("can't grab it back")
	}
	for i := 0; i < 60*40 && g.Ants.Sugar == Loose; i++ {
		g.Tick(dt)
	}
	if g.Ants.Sugar != InPile {
		t.Errorf("they never got it home: %+v", g.Ants.At)
	}
}

func TestCrumbsDistract(t *testing.T) {
	held := func(crumb bool) float64 {
		g := amongAnts(3, vec{pile.x - 1, pile.y, 0}, west)
		g.Act()
		ticks(g, 50)
		if crumb {
			g.Drop()
		}
		handleKey(g, Key{Cmd: CmdForward})
		ticks(g, 75)
		return g.Ants.Hold
	}
	if with, without := held(true), held(false); with < without {
		t.Errorf("hold %.2f with a crumb, %.2f without", with, without)
	}
}

func TestTheJar(t *testing.T) {
	g := amongAnts(1, vec{9.5, 36.5, 0}, west)
	g.Ants.Sugar = Held
	for i := range g.Ants.All {
		n := &g.Ants.All[i]
		n.At, n.Follows = vec{13 + float64(i%4)*0.5, 36 + float64(i/4)*0.3, 0}, i < 13
		if i >= 13 { // these never left the plant
			n.At = vec{pile.x - 1, pile.y, g.H.Over(pile.x-1, pile.y).Floor}
		}
	}
	handleKey(g, Key{Cmd: CmdForward})
	ticks(g, 60*2)
	if !g.Ants.Baited || g.Ants.Sugar != InPile {
		t.Fatalf("the sugar should be in the jar: %+v", g.At)
	}
	if g.canShut() {
		t.Error("you can shut yourself in")
	}
	g.ReleaseAll()
	handleKey(g, Key{Cmd: CmdBack})
	ticks(g, 60*3)
	g.ReleaseAll()
	g.At = jarMouth
	ticks(g, 60*8)
	if n := g.Ants.jarred(); n != 13 {
		t.Errorf("%d went in, but 13 were following", n)
	}
	ticks(g, 60*20)
	if n := g.Ants.jarred(); n != 13 {
		t.Errorf("%d in the jar: others came by themselves", n)
	}
	if g.Act(); g.Mode != Done || g.Earned != g.Pay() {
		t.Errorf("mode %d, earned %d", g.Mode, g.Earned)
	}
}

func TestPickingAJob(t *testing.T) {
	g := NewGame(1)
	for _, c := range []struct {
		key  Cmd
		want int
	}{{CmdBack, 1}, {CmdForward, 0}, {CmdRight, 1}, {CmdLeft, 0}, {CmdForward, 1}, {runeCmd('1'), 0}, {runeCmd('2'), 1}} {
		if handleKey(g, Key{Cmd: c.key}); g.Job != c.want || g.Mode != Title {
			t.Errorf("key %d picks job %d, want %d", c.key, g.Job, c.want)
		}
	}
	for job := 0; job < jobs; job++ {
		g.Pick(job)
		handleKey(g, Key{Cmd: CmdAct})
		if g.Job != job || g.Mode != Playing || !g.big() {
			t.Fatalf("job %d didn't start", job)
		}
		before := g.Earned
		g.finish()
		paid := g.Earned
		g.Time += 2
		if handleKey(g, Key{Cmd: CmdLookUp}); g.Job != job || g.Mode != Playing || g.Earned != before {
			t.Errorf("R: job %d, mode %d, earned %d", g.Job, g.Mode, g.Earned)
		}
		g.finish()
		g.Time += 2
		if handleKey(g, Key{Cmd: CmdAct}); g.Job != job || g.Mode != Title || g.Earned != paid {
			t.Errorf("finishing job %d should lead back to the list: job %d, mode %d", job, g.Job, g.Mode)
		}
	}
}

func TestDrawsTheLounge(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{64, 20}, {80, 24}, {200, 60}} {
		s.SetSize(size[0], size[1])
		cv := &Canvas{}
		g := amongAnts(1, pile, 0)
		for _, m := range []Mode{Title, Playing, Done} {
			g.Mode = m
			draw(s, cv, g)
		}
		g.Mode = Playing
		for x := 1; x < houseW-1 && size[0] < 100; x += 2 {
			for y := 1; y < houseH-1; y += 2 {
				if c := g.H.At(x, y); c.fits(c.Floor, 0.6, 0) {
					g.At, g.Angle = vec{float64(x) + 0.5, float64(y) + 0.5, c.Floor}, float64(x*7+y*3)
					g.Ants.Sugar = SugarAt((x + y) % 4 / 2)
					cv.Draw(g)
				}
			}
		}
		g.Ants.Sugar, g.MsgFor, g.Msg = Held, 1, "RUN!"
		draw(s, cv, g)
	}
}

// antTurn is how the test player does the second job.
func (b *bot) antTurn() {
	g, a := b.g, b.g.Ants
	head := func(to vec) {
		x, y := b.down(g.H.antField(to))
		if flat(g.At, to) < 1 {
			x, y = to.x, to.y
		}
		b.hold(CmdForward, b.face(x, y) < 0.5 && flat(g.At, to) > 0.3)
	}
	near := 99.0
	for i := range a.All {
		if n := &a.All[i]; n.Follows && !n.Jarred {
			near = min(near, flat(n.At, g.At))
		}
	}
	switch {
	case g.altering() || g.Stun > 0:
	case g.big():
		handleKey(g, Key{Cmd: CmdAlter})
	case a.Sugar == Held:
		if head(jarBack); (b.careful || a.Baited) && a.straggling() && near > 0.8 {
			b.hold(CmdForward, false)
		}
		if b.wait--; a.nips > 1 && a.Crumbs > 0 && b.wait < 0 {
			b.wait = 60 + b.slow*3
			handleKey(g, Key{Cmd: CmdBait})
		}
	case g.grabbable() && (a.Sugar == Loose || a.jarred() < enough && a.entering() == 0):
		if b.wait--; b.wait < 0 {
			b.wait = b.slow
			handleKey(g, Key{Cmd: CmdAct})
		}
	case a.Sugar == Loose:
		head(a.At)
	case a.Baited && (a.jarred() >= enough || a.entering() > 0):
		if head(jarMouth); g.canShut() && a.entering() == 0 {
			handleKey(g, Key{Cmd: CmdAct})
		}
	default:
		head(vec{pile.x - 1, pile.y, 0})
	}
}

// down looks a few cells along the way to somewhere.
func (b *bot) down(field []int) (x, y float64) {
	cx, cy := int(b.g.At.x), int(b.g.At.y)
	for i := 0; i < 2; i++ {
		for _, d := range around {
			v := field[(cy+d[1])*houseW+cx+d[0]]
			if now := field[cy*houseW+cx]; v >= 0 && (v < now || now < 0) {
				cx, cy = cx+d[0], cy+d[1]
				break
			}
		}
	}
	return float64(cx) + 0.5, float64(cy) + 0.5
}

func TestTheAntsCanBeCaught(t *testing.T) {
	for seed := int64(1); seed <= 6; seed++ {
		b := &bot{g: NewGame(seed), slow: 9, careful: seed%2 == 0}
		b.g.Pick(1)
		if g := b.play(300); g.Mode != Done {
			t.Errorf("seed %d: at %+v, sugar %d at %+v, %d in the jar, lost %d: %s", seed, g.At, g.Ants.Sugar, g.Ants.At, g.Ants.jarred(), g.Falls, g.order())
		}
	}
}

// firstTrip is how many ants come along with the first lump.
func firstTrip(seed int64, careful bool) int {
	b := &bot{g: NewGame(seed), slow: 9, careful: careful}
	b.g.Pick(1)
	handleKey(b.g, Key{Cmd: CmdAct})
	for i := 0; i < 200*tickRate && !(b.g.Ants.Baited && b.g.Ants.entering() == 0); i++ {
		b.antTurn()
		ticks(b.g, 1)
		if a := b.g.Ants; a.following()+a.entering()+a.jarred() > colony {
			return -1
		}
	}
	return b.g.Ants.jarred()
}

func TestSpeedDecidesWhoFollows(t *testing.T) {
	fast, slow := 0, 0
	for seed := int64(1); seed <= 6; seed++ {
		f, s := firstTrip(seed, false), firstTrip(seed, true)
		if f < 1 || s < 1 {
			t.Errorf("seed %d: brought %d at full speed, %d with care", seed, f, s)
		}
		fast, slow = fast+f, slow+s
	}
	t.Logf("first trip: %.1f ants at full speed, %.1f with care", float64(fast)/6, float64(slow)/6)
	if slow < fast+6 || fast > 6*13 {
		t.Errorf("care should pay: %d ants at full speed, %d with care", fast, slow)
	}
}

// Words that stay the same must not be sent to the terminal again.
func TestWordsDontFlicker(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(100, 30)
	s := &counting{Screen: sim, last: map[[2]int]rune{}}
	g, cv := amongAnts(1, vec{pile.x - 1, pile.y, 0}, 0), &Canvas{}
	g.Ants.Sugar = Held
	draw(s, cv, g)
	s.changes = 0
	if draw(s, cv, g); s.changes > 0 {
		t.Errorf("%d characters changed in a frame where nothing did", s.changes)
	}
}

type counting struct {
	tcell.Screen
	last    map[[2]int]rune
	changes int
}

func (c *counting) SetContent(x, y int, ch rune, more []rune, st tcell.Style) {
	if c.last[[2]int{x, y}] != ch {
		c.changes++
	}
	c.last[[2]int{x, y}] = ch
	c.Screen.SetContent(x, y, ch, more, st)
}
