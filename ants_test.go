package main

import (
	"math"
	"strings"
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
	g := amongAnts(1, traps[0].mouth(), 0)
	places := map[string]vec{"the ruler": rampFoot}
	for i := range traps {
		places[traps[i].Name], places[traps[i].Name+"'s mouth"] = traps[i].back(), traps[i].mouth()
		if g.trapAt(traps[i].back()) != i || g.trapAt(traps[i].mouth()) != -1 {
			t.Errorf("the %s is in the wrong place", traps[i].Name)
		}
	}
	for name, to := range places {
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

func TestTrapsWorkOnce(t *testing.T) {
	for i := range traps {
		tr := &traps[i]
		g := amongAnts(1, tr.at(8.5, 0), math.Atan2(0, -float64(tr.way)))
		a := g.Ants
		a.Spider.At, a.Spider.Web, a.Spider.sated = vec{40, 14.5, 3}, vec{40, 14.5, 3}, 1e9
		a.Spider.to(Feed)
		a.Spider.For = -1e9
		for c := range g.H.Cells {
			g.H.Cells[c].Web = false
		}
		a.Sugar = Held
		for k := range a.All {
			n := &a.All[k]
			n.At, n.Follows = tr.at(11+float64(k%4)*0.5, float64(k/4)*0.3-0.5), k < 13
			if k >= 13 { // these never left the plant
				n.At = vec{pile.x - 1, pile.y, g.H.Over(pile.x-1, pile.y).Floor}
			}
		}
		handleKey(g, Key{Cmd: CmdForward})
		ticks(g, 60*2)
		if a.Active != i || a.Sugar != InPile {
			t.Fatalf("the sugar should be in the %s: %+v", tr.Name, g.At)
		}
		if g.canShut() {
			t.Error("you can shut yourself in")
		}
		g.ReleaseAll()
		g.At = tr.mouth()
		if ticks(g, 60*25); a.inActive() != 13 {
			t.Errorf("%s: %d went in, but 13 were following", tr.Name, a.inActive())
		}
		g.Act()
		if !a.Used[i] || a.Active != -1 || g.Mode != Playing || a.trapsLeft() != len(traps)-1 || a.left() != 3 {
			t.Errorf("%s: used %v, active %d, mode %d, %d left", tr.Name, a.Used, a.Active, g.Mode, a.left())
		}
		if g.H.At(int(tr.at(7.5, 0).x), tr.y).fits(0, 0.6, 0.3) {
			t.Errorf("the %s is still open", tr.Name)
		}
		if a.Spider.Guards == i {
			t.Error("the spider guards a trap that is shut")
		}
	}
}

func TestTheJobEnds(t *testing.T) {
	// Out of traps: paid for what you caught.
	g := amongAnts(1, traps[3].mouth(), east)
	a := g.Ants
	a.Used, a.Active = [len(traps)]bool{true, true, true, false}, 3
	for i := 0; i < 5; i++ {
		a.All[i].Jarred, a.All[i].In = true, 3
	}
	for i := 5; i < 8; i++ {
		a.All[i].Eaten = true
	}
	g.Act()
	if want := fee - perAnt*11; g.Mode != Done || g.Pay() != want {
		t.Errorf("mode %d, paid %d, want %d", g.Mode, g.Pay(), want)
	}
	// Growing back is how you call it a day.
	g = amongAnts(1, vec{20.5, 36, 0}, east)
	if g.Alter(); g.small() == false || !g.altering() {
		t.Fatal("couldn't grow")
	}
	if ticks(g, 200); g.Mode != Playing {
		t.Error("finished with nothing caught")
	}
	g = amongAnts(1, vec{20.5, 36, 0}, east)
	g.Ants.All[0].Jarred, g.Ants.Used[0] = true, true
	g.Alter()
	if ticks(g, 200); g.Mode != Done {
		t.Error("growing back should finish the job")
	}
	// Every ant accounted for: done, however many the spider had.
	g = amongAnts(1, traps[0].mouth(), east)
	for i := range g.Ants.All {
		g.Ants.All[i].Eaten = true
	}
	if ticks(g, 2); g.Mode != Done || g.Pay() != leastPay {
		t.Errorf("mode %d, paid %d", g.Mode, g.Pay())
	}
}

// spiderScene has you holding sugar with two followers, one near the spider.
func spiderScene() *Game {
	g := amongAnts(1, vec{30, 34.5, 0}, west)
	a := g.Ants
	a.Sugar = Held
	a.Spider = Spider{At: vec{40.5, 34.5, 0}, Web: vec{42.5, 34.5, 0}, Guards: 3}
	for c := range g.H.Cells {
		g.H.Cells[c].Web = false
	}
	a.All[0].At, a.All[0].Follows = vec{31, 34.5, 0}, true
	a.All[1].At, a.All[1].Follows = vec{35.5, 32.5, 0}, true
	return g
}

func TestSpiderTakesTheHindmost(t *testing.T) {
	g := spiderScene()
	if got := g.Ants.Spider.pick(g); got != 1 {
		t.Fatalf("it picks ant %d", got)
	}
	was := g.Pay()
	for i := 0; i < 60*5 && g.Ants.eaten() == 0; i++ {
		g.Tick(dt)
	}
	if !g.Ants.All[1].Eaten || g.Ants.All[0].Eaten || g.Mode != Playing || g.Pay() > was-perAnt {
		t.Errorf("eaten %d, mode %d, pay %d from %d", g.Ants.eaten(), g.Mode, g.Pay(), was)
	}
	// A crumb by it keeps the spider off.
	g = spiderScene()
	g.Ants.Dropped = []Crumb{{g.Ants.All[1].At, 1000}}
	if ticks(g, 60*6); g.Ants.eaten() > 0 {
		t.Error("the spider went into a crowd")
	}
}

func TestSpiderWrapsYou(t *testing.T) {
	free := func(try bool) int {
		g := spiderScene()
		g.Ants.Spider.At = vec{30.5, 34.5, 0}
		g.Tick(dt)
		if g.Wrapped == 0 || g.Bats != 1 {
			t.Fatal("it didn't mind you at all")
		}
		for i := 1; i < 600; i++ {
			if try && i%12 == 0 {
				g.Act()
			}
			if g.Tick(dt); g.Wrapped == 0 {
				return i
			}
		}
		return 600
	}
	if fast, slow := free(true), free(false); fast > 60 || slow < fast*3/2 || slow > 120 {
		t.Errorf("out in %d ticks wriggling, %d without", fast, slow)
	}
}

func TestWebsAreJumped(t *testing.T) {
	far := func(jump bool) float64 {
		g := spiderScene()
		g.Ants.Sugar, g.Ants.Spider.sated = InPile, 1e9
		g.Ants.Spider.At = vec{5, 10, 0}
		for x := 24; x < 28; x++ {
			g.H.At(x, 36).Web = true
		}
		g.At = vec{28.3, 36.5, 0}
		handleKey(g, Key{Cmd: CmdForward})
		for i := 0; i < 75; i++ {
			if jump {
				g.Jump()
			}
			g.Tick(dt)
		}
		return 28.3 - g.At.x
	}
	if j, w := far(true), far(false); w > 3.5 || j < w*1.3 {
		t.Errorf("%.1f jumping, %.1f walking", j, w)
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
		if g.Job != job || g.Mode != Playing || !g.big() || (g.Cat != nil) != (job == 0) {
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
	trap := &traps[0]
	best := 1e9
	for i := range traps { // the closest, unless the spider has it
		d := flat(traps[i].mouth(), rampFoot)
		if b.wary && a.Spider.Guards == i {
			d += 40
		}
		if !a.Used[i] && d < best {
			best, trap = d, &traps[i]
		}
	}
	b.alone = b.alone || strings.HasPrefix(g.Msg, "Nobody came")
	switch {
	case g.altering() || g.Stun > 0:
	case g.Wrapped > 0:
		if b.wait--; b.wait < 0 {
			b.wait = 11
			handleKey(g, Key{Cmd: CmdAct})
		}
	case g.big():
		handleKey(g, Key{Cmd: CmdAlter})
	case a.Sugar == Held:
		if head(trap.back()); b.careful && a.straggling() && near > 0.8 {
			b.hold(CmdForward, false)
		}
		if b.wait--; (a.nips > 1 || b.wary && a.Spider.State == Hunt) && a.Crumbs > 0 && b.wait < 0 {
			b.wait = 60 + b.slow*3
			handleKey(g, Key{Cmd: CmdBait})
		}
	case g.grabbable():
		if b.wait--; b.wait < 0 {
			b.wait = b.slow
			handleKey(g, Key{Cmd: CmdAct})
		}
	case a.Sugar == Loose:
		head(a.At)
	case a.Active < 0 && a.jarred() > 0 && (a.left() <= 2 || b.alone) && g.At.z < 0.1: // enough is enough
		b.hold(CmdForward, false)
		if handleKey(g, Key{Cmd: CmdAlter}); !g.altering() {
			head(vec{13.5, 21.5, 0})
		}
	case a.Active >= 0:
		if head(traps[a.Active].mouth()); g.canShut() && a.entering() == 0 {
			handleKey(g, Key{Cmd: CmdAct})
		}
	default:
		head(vec{pile.x - 1, pile.y, 0})
	}
}

// down looks a few cells along the way to somewhere.
func (b *bot) down(field []int) (x, y float64) {
	cx, cy := int(b.g.At.x), int(b.g.At.y)
	look := 2
	if b.still++; flat(b.was, b.g.At) > 0.3 {
		b.was, b.still = b.g.At, 0
	} else if b.still > 40 { // caught on a corner
		look = 1
	}
	for i := 0; i < look; i++ {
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
		b := &bot{g: NewGame(seed), slow: 9, careful: seed%2 == 0, wary: seed%3 == 0}
		b.g.Pick(1)
		if g := b.play(600); g.Mode != Done {
			t.Errorf("seed %d: at %+v, sugar %d at %+v, %d in the jar, lost %d: %s", seed, g.At, g.Ants.Sugar, g.Ants.At, g.Ants.jarred(), g.Falls, g.order())
		}
	}
}

// firstTrip is how many ants come along with the first lump.
func firstTrip(seed int64, careful bool) int {
	b := &bot{g: NewGame(seed), slow: 9, careful: careful}
	b.g.Pick(1)
	handleKey(b.g, Key{Cmd: CmdAct})
	for i := 0; i < 200*tickRate && !(b.g.Ants.Active >= 0 && b.g.Ants.entering() == 0); i++ {
		b.antTurn()
		ticks(b.g, 1)
		b.g.Ants.Spider.to(Lurk) // not today
		b.g.Ants.Spider.At = b.g.Ants.Spider.Web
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

// Stepping off the side of something must not leave you caught on its edge.
func TestNeverCaughtOnAnEdge(t *testing.T) {
	for x := 20.1; x < 32; x += 0.2 {
		for _, way := range []float64{north, south} {
			g := amongAnts(1, vec{x, 14, 0}, way)
			g.Ants.Spider.sated = 1e9
			g.At.z = g.H.Over(g.At.x, g.At.y).Floor
			handleKey(g, Key{Cmd: CmdForward})
			ticks(g, 12)
			g.ReleaseAll()
			ticks(g, 60)
			was := g.At
			handleKey(g, Key{Cmd: CmdForward})
			if ticks(g, 60); flat(was, g.At) < 0.5 {
				t.Errorf("stuck at %+v", g.At)
			}
		}
	}
	for i := range traps { // or shutting a lid you are leaning on
		g := amongAnts(1, traps[i].at(8.05, 0), 0)
		g.Ants.Active = i
		g.Ants.All[0].Jarred, g.Ants.All[0].In = true, i
		g.Act()
		g.Ants.Spider.sated = 1e9
		g.Angle = math.Atan2(0, float64(traps[i].way))
		was := g.At
		handleKey(g, Key{Cmd: CmdForward})
		if ticks(g, 60); !g.Ants.Used[i] || flat(was, g.At) < 0.5 {
			t.Errorf("stuck on the lid of the %s at %+v", traps[i].Name, g.At)
		}
	}
}
