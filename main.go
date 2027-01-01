// Pest-CTRL: you are an exterminator who can shrink, and every pest has to be
// caught its own way. Drawn with half-block pixels.
package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	tickRate = 60
	// Bigger terminals get a centred picture; past this size, the amount of
	// colour data per frame starts to slow terminals down.
	maxCols, maxLines = 150, 50
	minCols, minLines = 64, 20
	hudLines          = 2
)

var (
	touch bool // a phone browser, with a stick and buttons instead of keys
	mouse bool // a browser that can also look by mouse

	jobRow [jobs]int // the line each job in the list was last drawn on
)

// A phone has buttons where a keyboard has keys.
var onPhone = strings.NewReplacer("HOLD SPACE!", "HOLD ON!", "hold space", "hold on", "space: ", "tap: ", "Z: ", "size: ",
	"G: ", "crumb: ", " (Z)", "", " (G)", "", "   Q: quit", "", "   R: this one again", "")

func hint(s string) string {
	if touch {
		return onPhone.Replace(s)
	}
	return s
}

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, "funz-stuff-pest-ctrl:", err)
		os.Exit(1)
	}
}

func run(s tcell.Screen, keys <-chan Key, seed int64) {
	events := make(chan tcell.Event, 64)
	quit := make(chan struct{})
	defer close(quit)
	go s.ChannelEvents(events, quit)

	g, cv := NewGame(seed), &Canvas{}
	const step = time.Second / tickRate
	frames, stop := newFrames(step)
	defer func() { stop() }()

	pace, skip, show := pacer{last: time.Now()}, false, redraw{}
	show.touch(time.Now())
	// wake restarts the frames, if they had stopped, when something happens.
	wake := func() {
		now := time.Now()
		show.touch(now)
		if frames == nil {
			frames, stop = newFrames(step)
			pace = pacer{last: now} // the time asleep doesn't count
		}
	}
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return
			}
			wake()
			switch ev := ev.(type) {
			case *tcell.EventResize:
				s.Clear()
				s.Sync()
			case *tcell.EventKey:
				if handleTap(g, tcellCmd(ev)) {
					return
				}
				if c := tcellCmd(ev); c == CmdAct && g.Ride != nil {
					g.tapped[CmdAct] = moveTap
				}
			}
		case k := <-keys:
			wake()
			if handleKey(g, k) {
				return
			}
		case now := <-frames:
			showResting(g.Mode != Playing || g.Paused)
			showLabels(g.labels())
			for n := pace.steps(now, step); n > 0; n-- {
				g.Tick(1.0 / tickRate)
			}
			if skip {
				skip = false
				continue
			}
			if !show.due(g, now) {
				if show.asleep(g, now) {
					stop()
					frames = nil // a nil channel never delivers
				}
				continue
			}
			began := time.Now()
			draw(s, cv, g)
			// If the terminal can't keep up, drop to 30 fps rather than lag.
			skip = halveWhenSlow && time.Since(began) > step*8/10
		}
	}
}

// handleKey takes real press and release events.
func handleKey(g *Game, k Key) (quit bool) {
	switch {
	case k.Cmd == CmdBlur:
		g.ReleaseAll()
	case k.Cmd == CmdLook:
		g.MouseLook(k.X, k.Y)
	case k.Cmd == CmdStick:
		if g.Mode == Title && math.Abs(k.Y) > 0.5 && math.Abs(g.StickY) <= 0.5 { // a flick
			if k.Y > 0 {
				g.Pick(g.Job - 1)
			} else {
				g.Pick(g.Job + 1)
			}
		}
		g.StickX, g.StickY = k.X, k.Y
		if g.Mode == Playing && g.Ride == nil && math.Hypot(k.X, k.Y) > 0 {
			g.free = false
		}
	case k.Cmd == CmdTap:
		if g.Mode == Title {
			for i, y := range jobRow {
				if int(k.Y) == y && g.Job != i {
					g.Pick(i)
				}
			}
		}
		if g.Paused {
			g.Paused = false
			return false
		}
		if g.Ride == nil {
			handleTap(g, CmdAct)
		}
	case k.Release:
		g.held[k.Cmd] = false
	case g.Mode == Playing && k.Cmd >= CmdForward && k.Cmd <= CmdShift:
		g.held[k.Cmd] = g.Mode == Playing
	default:
		quit = handleTap(g, k.Cmd)
		// A press that started something else isn't also holding on.
		g.held[k.Cmd] = (k.Cmd == CmdAct || k.Cmd == CmdJump) && g.Mode == Playing && g.Ride != nil
	}
	return quit
}

// handleTap takes plain key input, where holding a key just repeats it.
func handleTap(g *Game, c Cmd) (quit bool) {
	playing := g.Mode == Playing && !g.Paused
	switch c {
	case CmdKill:
		return true
	case CmdQuit:
		if playing {
			g.say("P to pause, then Q to quit", 2)
		}
		return !playing
	case CmdPause:
		if g.Mode == Playing {
			g.Paused = !g.Paused
		}
	case CmdForward, CmdBack, CmdStepLeft, CmdStepRight, CmdLeft, CmdRight, CmdLookUp, CmdLookDown:
		switch {
		case g.Mode == Title && (c == CmdForward || c == CmdLeft):
			g.Pick(g.Job - 1)
		case g.Mode == Title && (c == CmdBack || c == CmdRight):
			g.Pick(g.Job + 1)
		case g.Mode == Done && c == CmdLookUp && g.Time-g.Ended > overPause: // R
			g.Earned -= g.Pay() // you only get paid once
			g.Start()
		}
		if !playing {
			return false
		}
		opposite := map[Cmd]Cmd{CmdForward: CmdBack, CmdBack: CmdForward, CmdLeft: CmdRight, CmdRight: CmdLeft,
			CmdStepLeft: CmdStepRight, CmdStepRight: CmdStepLeft,
			CmdLookUp: CmdLookDown, CmdLookDown: CmdLookUp}[c]
		g.tapped[opposite] = 0
		g.tapped[c] = moveTap
		if (c == CmdLeft || c == CmdRight) && g.Ride == nil {
			g.tapped[c] = turnTap
		}
	case CmdAct, CmdUse, CmdJump:
		switch {
		case g.Mode == Title:
			g.Start()
		case g.Mode == Done && g.Time-g.Ended > overPause:
			g.Pick(g.Job) // back to the list
		case !playing || g.Ride != nil || g.altering():
		case c == CmdJump:
			g.Jump()
		default:
			g.Act()
		}
	case CmdJob1, CmdJob2:
		if g.Mode == Title {
			g.Pick(int(c - CmdJob1))
		}
	case CmdAlter:
		if playing {
			g.Alter()
		}
	case CmdBait:
		if playing {
			g.Drop()
		}
	}
	return false
}

func (g *Game) jobName() string { return fmt.Sprintf("JOB %d: %s", g.Job+1, jobNames[g.Job]) }

func clock(secs float64) string { return fmt.Sprintf("%d:%02d", int(secs)/60, int(secs)%60) }

// order is what to do now.
func (g *Game) order() string {
	switch {
	case g.Mode == Done:
		return "Job done"
	case g.Job == 1:
		return g.antOrder()
	case !g.small():
		return "Shrink, and get after that mouse (Z)"
	case g.Cat.up() && g.Ride != nil:
		return "THE CAT! Ride for the box " + g.arrow(box.x, box.y)
	case g.Cat.up() && g.hidden():
		return "Stay under here until the cat gives up"
	case g.Cat.up():
		to := g.nearestCover()
		return "THE CAT! Get under something " + g.arrow(to.x, to.y)
	case g.Ride != nil:
		return "Ride it into the box to catch it " + g.arrow(box.x, box.y)
	case g.Cat.about() && g.Ride == nil && (g.Cat.Noise > 0.12 || g.M.State == Hide):
		if g.hidden() {
			return "Out of sight. Wait for the cat to pass"
		}
		return "Stay behind the cat, or under something"
	case g.M.State == Hide:
		return "It is in its hole. Wait for it"
	case g.Bait == nil:
		return "Put down some cheese (G)"
	case g.M.State == Eat:
		return "Jump on it from behind " + g.arrow(g.M.At.x, g.M.At.y)
	}
	return "Hide, and wait for it to eat " + g.arrow(g.M.At.x, g.M.At.y)
}

// arrow points from where you are facing to a place. Up is ahead.
func (g *Game) arrow(x, y float64) string {
	off := turnTo(g.Angle, math.Atan2(y-g.At.y, x-g.At.x))
	return string([]rune("↑↗→↘↓↙←↖")[(int(math.Round(off/(math.Pi/4)))+8)%8])
}

func draw(s tcell.Screen, cv *Canvas, g *Game) {
	sw, sh := s.Size()
	if sw < minCols || sh < minLines {
		s.Clear()
		text(s, 0, 0, fmt.Sprintf("Need %dx%d, have %dx%d", minCols, minLines, sw, sh), tcell.StyleDefault)
		g.Paused = g.Mode == Playing
		s.Show()
		return
	}
	cv.page.begin(s)
	s = &cv.page
	w, h := min(sw, maxCols), min(sh, maxLines)
	ox, oy := (sw-w)/2, (sh-h)/2
	hud := tcell.StyleDefault.Background(tcell.NewRGBColor(22, 20, 30)).Foreground(tcell.NewRGBColor(232, 230, 224))

	cv.Resize(w, (h-hudLines)*2)
	cv.Draw(g)
	for y := 0; y < h-hudLines; y++ {
		for x := 0; x < w; x++ {
			st := tcell.StyleDefault.
				Foreground(rgb(cv.Pix[2*y*w+x])).
				Background(rgb(cv.Pix[(2*y+1)*w+x]))
			s.SetContent(ox+x, oy+y, '▀', noExtras, st)
		}
	}
	drawHUD(s, ox, oy+h-hudLines, w, hud, g)

	mid := func(y int, str string, st tcell.Style) {
		text(s, ox+(w-len([]rune(str)))/2, y, str, st)
	}
	if g.Mode == Playing && !g.Paused {
		if g.MsgFor > 0 {
			y := oy + 2
			if g.Job == 1 && g.Ants.Sugar == Held { // under the mirror
				_, high := cv.mirrorSize()
				y += high/2 + 2
			}
			mid(y, "  "+hint(g.Msg)+"  ", hud.Bold(true).Foreground(rgb(colGold)))
		}
		if p := g.Prompt(); p != "" {
			mid(oy+(h-hudLines)*6/10, " "+hint(p)+" ", hud.Foreground(rgb(colGreen)))
		}
		if g.Job == 1 {
			drawCount(s, ox, oy, w, hud, g)
		} else if g.Cat != nil {
			drawNoise(s, ox, oy, w, hud, g)
		}
		if g.Ride != nil {
			drawBalance(s, ox+w/2, oy+4, hud, g)
		}
	}
	switch {
	case g.Mode == Title, g.Paused:
		helpPanel(s, ox+w/2, oy+max(0, (h-20)/3), hud, g)
	case g.Mode == Done:
		drawSheet(s, ox+w/2, oy+max(0, (h-20)/2), hud, g)
	}
	s.Show()
}

func drawHUD(s tcell.Screen, ox, y, w int, st tcell.Style, g *Game) {
	text(s, ox, y, strings.Repeat(" ", w), st)
	text(s, ox, y+1, strings.Repeat(" ", w), st)
	dim := st.Foreground(tcell.NewRGBColor(96, 92, 108))
	if touch && w > 100 { // a phone on its side has buttons over both ends
		ox, w = ox+18, w-36
	}
	text(s, ox+2, y, "PEST-CTRL", st.Foreground(rgb(colGold)).Bold(true))
	if g.Mode == Title {
		return
	}
	if g.Ride != nil {
		drawGrip(s, ox+13, y, st, hint("GRIP: hold space "), g.Ride.Grip, g.Ride.Tight)
	} else if g.Job == 1 && g.Ants.Sugar == Held {
		drawGrip(s, ox+13, y, st, fmt.Sprintf("CRUMBS: %d  SUGAR ", g.Ants.Crumbs), g.Ants.Hold, g.Ants.nips > 0)
	} else {
		text(s, ox+13, y, g.jobName(), dim)
	}
	pay := fmt.Sprintf("FEE $%d", g.Pay())
	text(s, ox+w-2-len(pay), y, pay, st.Foreground(rgb(colGold)))
	text(s, ox+2, y+1, "> "+hint(g.order()), st.Foreground(rgb(colGreen)))
	falls := fmt.Sprintf("falls %d  %s", g.Falls, clock(g.Run))
	if g.Job == 1 {
		falls = fmt.Sprintf("traps %d  %s", g.Ants.trapsLeft(), clock(g.Run))
	}
	text(s, ox+w-2-len(falls), y+1, falls, dim)
}

// drawBalance shows how far you have slid, and warns of a buck.
func drawBalance(s tcell.Screen, cx, y int, st tcell.Style, g *Game) {
	const half = 15
	r := g.Ride
	grey := st.Foreground(tcell.NewRGBColor(90, 88, 104))
	red := st.Foreground(rgb(colRed)).Bold(true)
	text(s, cx-half-8, y, strings.Repeat(" ", 2*half+17), st)
	for i := -half; i <= half; i++ {
		c := grey
		if n := math.Abs(float64(i)) / half; n > 0.75 {
			c = st.Foreground(rgb(colRed.mul(0.7)))
		}
		s.SetContent(cx+i, y, '─', noExtras, c)
	}
	s.SetContent(cx, y, '┼', noExtras, grey)
	way := r.Warning()
	for _, side := range []int{-1, 1} {
		c := st.Foreground(rgb(colRed.mul(0.6)))
		if int(way) == side { // the side it is about to throw you to
			c = red.Reverse(math.Sin(g.Time*30) > 0)
		}
		x := cx + half + 2
		if side < 0 {
			x = cx - half - 5
		}
		text(s, x, y, "FALL", c)
	}
	c := colGreen.mix(colRed, min(1, math.Abs(r.Lean)*1.2))
	s.SetContent(cx+int(math.Round(max(-1, min(1, r.Lean))*half)), y, '█', noExtras, st.Foreground(rgb(c)))
	if way == 0 {
		return
	}
	warn := " HOLD SPACE! "
	if r.Grip < 0.15 { // nothing left to hold on with
		warn = " LEAN LEFT! "
		if way < 0 {
			warn = " LEAN RIGHT! "
		}
	}
	warn = hint(warn)
	text(s, cx-len(warn)/2, y+2, warn, red.Reverse(true))
}

// drawNoise shows how near the cat is to waking.
func drawNoise(s tcell.Screen, ox, y, w int, st tcell.Style, g *Game) {
	const bars = 20
	c := g.Cat
	text(s, ox, y, strings.Repeat(" ", w), st)
	grey := st.Foreground(tcell.NewRGBColor(150, 146, 160))
	dark := st.Foreground(tcell.NewRGBColor(70, 68, 82))
	how, col := "asleep", colGreen
	switch {
	case c.about() && c.Noise >= suspicious:
		how, col = "staring at you", colRed
	case c.about() && c.Noise > 0.12:
		how, col = "what was that?", colGold
	case c.State == Home:
		how = "going back to bed"
	case c.State == Stroll:
		how, col = "on its rounds", colGold
	case c.State == Crouch || c.State == Pounce:
		how, col = "ABOUT TO POUNCE!", colRed
	case c.up():
		how, col = "AWAKE!", colRed
	case c.Noise >= eyeOpens:
		how, col = "one eye open", colRed
	case c.Noise >= earTwitch:
		how, col = "stirring", colGold
	}
	x := ox + max(1, (w-bars-30)/2)
	label := "NOISE "
	if c.about() {
		label = " SEEN "
	}
	text(s, x, y, label, grey)
	x += 6
	for i := 0; i < bars; i++ {
		b := dark
		if at := float64(i) / bars; c.up() || at < c.Noise {
			b = st.Foreground(rgb(colGreen))
			if at >= eyeOpens {
				b = st.Foreground(rgb(colRed))
			} else if at >= earTwitch {
				b = st.Foreground(rgb(colGold))
			}
		}
		s.SetContent(x+i, y, '▌', noExtras, b)
	}
	look := st.Foreground(rgb(col))
	if c.State == Crouch {
		look = look.Bold(true).Reverse(math.Sin(g.Time*20) > 0)
	}
	text(s, x+bars+2, y, "CAT ", grey)
	text(s, x+bars+6, y, how, look)
}

// drawCount shows where every ant is: one mark each.
func drawCount(s tcell.Screen, ox, y, w int, st tcell.Style, g *Game) {
	a := g.Ants
	jar, trail, gone := a.jarred(), a.trail(), a.eaten()
	after := len(trail) + a.entering()
	grey := st.Foreground(tcell.NewRGBColor(150, 146, 160))
	brown, gold := st.Foreground(rgb(Color{196, 110, 70})), st.Foreground(rgb(colGold))
	green, red := st.Foreground(rgb(colGreen)), st.Foreground(rgb(colRed)).Bold(true)
	text(s, ox, y, strings.Repeat(" ", w), st)
	x := ox + max(1, (w-colony-44)/2)
	group := func(label string, n int, style func(i int) tcell.Style) {
		text(s, x, y, label, grey)
		x += len(label)
		for i := 0; i < n; i++ {
			s.SetContent(x, y, '▌', noExtras, style(i))
			x++
		}
		x += 2
	}
	plain := func(c tcell.Style) func(int) tcell.Style { return func(int) tcell.Style { return c } }
	home := a.left() - after
	group(fmt.Sprintf("PLANT %d ", home), home, plain(brown))
	group(fmt.Sprintf("FOLLOWING %d ", after), after, func(i int) tcell.Style {
		if i < len(trail) && trail[i] >= worries { // about to give up on you
			return red.Reverse(math.Sin(g.Time*14) > 0)
		}
		return gold
	})
	group(fmt.Sprintf("CAUGHT %d ", jar), jar, plain(green))
	if gone > 0 {
		group(fmt.Sprintf("EATEN %d ", gone), gone, plain(red))
	}
}

// drawGrip shows how much hold you have left, on a mouse or on some sugar.
func drawGrip(s tcell.Screen, x, y int, st tcell.Style, label string, left float64, busy bool) {
	const bars = 16
	grey := st.Foreground(tcell.NewRGBColor(90, 88, 104))
	full := colGold
	if left < 0.3 {
		full = colRed
	}
	c := st
	if busy {
		c = st.Foreground(rgb(colGold)).Bold(true)
	}
	text(s, x, y, label, c)
	for i := 0; i < bars; i++ {
		c := grey
		if float64(i)/bars < left {
			c = st.Foreground(rgb(full))
		}
		s.SetContent(x+len(label)+i, y, '▌', noExtras, c)
	}
}

var caught = []string{
	"▄███  ▄██▄  █  █  ▄███  █  █  █████",
	"█     █  █  █  █  █     █  █    █  ",
	"█     ████  █  █  █ ▀█  ████    █  ",
	"█     █  █  █  █  █  █  █  █    █  ",
	"▀███  █  █  ▀██▀  ▀██▀  █  █    █  ",
}

// drawSheet is the finished job, with its stamp.
func drawSheet(s tcell.Screen, cx, y int, st tcell.Style, g *Game) {
	best := "best time " + clock(g.Best[g.Job])
	if g.Record {
		best = "new best time!"
	}
	falls := fmt.Sprintf("%d falls", g.Falls)
	if g.Falls == 1 {
		falls = "1 fall"
	}
	what := "One mouse, in a box, rather pleased with itself."
	how := fmt.Sprintf("time %s   %s   %.0f seconds in the saddle", clock(g.Run), falls, g.RideFor)
	if g.Bats > 0 {
		how = fmt.Sprintf("time %s   %s   batted by the cat: %d", clock(g.Run), falls, g.Bats)
	}
	if g.Job == 1 {
		what = fmt.Sprintf("%d of %d ants, caught, with all the sugar they want.", g.Ants.jarred(), colony)
		how = fmt.Sprintf("time %s   eaten %d   left behind %d", clock(g.Run), g.Ants.eaten(), g.Ants.left())
	}
	next := "space: pick a job   R: this one again   Q: quit"
	lines := []string{g.jobName(), "", "", "", "", "", "", "", what, how,
		fmt.Sprintf("PAID $%d   total $%d", g.Pay(), g.Earned), best, "", hint(next)}
	litPanel(s, cx, y, st, g.Time, lines...)
	if t := g.Time - g.Ended; t > 0.35 { // thump
		red := st.Foreground(rgb(colRed.mix(colWhite, max(0, 1-(t-0.35)*4)))).Bold(true)
		for i, l := range caught {
			text(s, cx-len([]rune(l))/2, y+3+i, l, red)
		}
	}
}

// helpPanel lists the controls, on the title screen and while paused.
func helpPanel(s tcell.Screen, cx, y int, st tcell.Style, g *Game) {
	const width, keyCol, textCol = 51, 6, 20
	gold := st.Foreground(rgb(colGold)).Bold(true)
	grey := st.Foreground(tcell.NewRGBColor(165, 160, 175))
	name, line := "P E S T - C T R L", ""
	begin, foot := "↑ ↓ pick a job, space to start", "P pause   Q quit"
	if g.Paused {
		name, line = "P A U S E D", hint(g.order())
		begin, foot = "P to continue", "Q to quit"
	}
	type row struct {
		key, what string // a row without a key is centred
		style     tcell.Style
	}
	rows := []row{
		{"", name, gold},
		{},
		{"", line, st},
		{},
		{"↑ ↓ or W S", "walk", gold},
		{"← →", "turn; lean, when riding", gold},
		{"A D", "sidestep", gold},
		{"shift+↑ ↓", "look up, down (or R F)", gold},
		{"space", "jump, grab, hold on", gold},
		{"Z", "shrink, or grow back", gold},
		{"G", "put down cheese or crumbs", gold},
		{},
		{"", begin, gold},
		{"", foot, grey},
	}
	if touch {
		rows = append(rows[:4:4],
			row{"stick", "walk and turn; lean, riding", gold},
			row{"tap", "same as the big button", gold},
			row{"big one", "jump, grab, hold on", gold},
			row{"size", "shrink, or grow back", gold},
			row{"cheese", "put down cheese or crumbs", gold},
			row{},
			row{"", map[bool]string{true: "tap to continue", false: "tap a job to start"}[g.Paused], gold})
	} else if mouse {
		rows = slices.Insert(rows, 11, row{"mouse", "look; click: space, right: G", gold})
	}
	if !g.Paused { // the jobs to pick from take the place of the line at the top
		list := rows[:2:2]
		for i, name := range jobNames {
			best := ""
			if g.Best[i] > 0 {
				best = "  " + clock(g.Best[i])
			}
			mark, style := " ", grey
			if i == g.Job {
				mark, style = "►", gold
			}
			job := fmt.Sprintf("%s %d  %-10s %-26s%6s", mark, i+1, name, jobWays[i], best)
			jobRow[i] = y + 1 + len(list)
			list = append(list, row{"", job, style})
		}
		rows = append(list, rows[3:]...)
	}
	left := cx - width/2
	for i := 0; i < len(rows)+2; i++ {
		text(s, left, y+i, strings.Repeat(" ", width), st)
	}
	chaseLights(s, left, y, width, len(rows)+2, st, g.Time)
	for i, r := range rows {
		if r.key == "" {
			text(s, left+(width-len([]rune(r.what)))/2, y+1+i, r.what, r.style)
			continue
		}
		text(s, left+keyCol, y+1+i, r.key, r.style)
		text(s, left+textCol, y+1+i, r.what, st)
	}
}
