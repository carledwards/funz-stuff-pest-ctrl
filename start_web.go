//go:build js

package main

import (
	"syscall/js"
	"time"
)

// start runs the game in a browser. Quitting goes back to the title screen.
func start() error {
	s := newWebScreen()
	touch = js.Global().Get("term").Get("touch").Bool()
	mouse = !touch
	keys := make(chan Key, 64)
	send := func(k Key) {
		select {
		case keys <- k:
		default: // never block a browser callback
		}
	}
	s.listen(func(name string, down, ctrl bool) bool {
		cmd := webCmd(name)
		if cmd == CmdNone || ctrl && down {
			return false
		}
		send(Key{Cmd: cmd, Release: !down})
		return true
	}, func(x, y float64) { send(Key{Cmd: CmdStick, X: x, Y: y}) },
		func(x, y float64) { send(Key{Cmd: CmdLook, X: x, Y: y}) }, func(x, y float64) { send(Key{Cmd: CmdTap, X: x, Y: y}) }, func() { send(Key{Cmd: CmdBlur}) })
	for {
		run(s, keys, time.Now().UnixNano())
	}
}

// webCmd maps the browser's name for a key.
func webCmd(name string) Cmd {
	switch name {
	case "ArrowLeft":
		return CmdLeft
	case "ArrowRight":
		return CmdRight
	case "ArrowUp":
		return CmdForward
	case "ArrowDown":
		return CmdBack
	case "Shift":
		return CmdShift
	case "Enter":
		return CmdUse
	case "Escape":
		return CmdPause
	}
	if r := []rune(name); len(r) == 1 {
		return runeCmd(r[0])
	}
	return CmdNone
}

var shownResting = false

// showResting tells the page whether a run is going on, so that it can show
// the controls that would only get in the way during one.
func showResting(now bool) {
	if now != shownResting {
		shownResting = now
		js.Global().Get("term").Call("resting", now)
	}
}

var shownLabels [2]string

// showLabels renames the phone's buttons to what they do at the moment.
func showLabels(act, bait string) {
	if now := [2]string{act, bait}; now != shownLabels {
		shownLabels = now
		js.Global().Get("term").Call("labels", act, bait)
	}
}

// halveWhenSlow is off: browsers drop late frames themselves.
const halveWhenSlow = false

// newFrames follows the browser's own drawing schedule, which is smoother than
// a timer and pauses the game while its tab is hidden.
func newFrames(time.Duration) (frames <-chan time.Time, stop func()) {
	ch, stopped := make(chan time.Time, 1), false
	var tick js.Func
	tick = js.FuncOf(func(js.Value, []js.Value) any {
		if stopped {
			tick.Release()
			return nil
		}
		select {
		case ch <- time.Now():
		default:
		}
		js.Global().Call("requestAnimationFrame", tick)
		return nil
	})
	js.Global().Call("requestAnimationFrame", tick)
	return ch, func() { stopped = true }
}
