package main

import "strings"

type Sprite struct {
	W, H int
	Rows []string
}

// art makes a picture, filling short rows out with nothing.
func art(rows ...string) *Sprite {
	w := 0
	for _, r := range rows {
		w = max(w, len(r))
	}
	for i, r := range rows {
		rows[i] = r + strings.Repeat(".", w-len(r))
	}
	return &Sprite{w, len(rows), rows}
}

func mirror(half ...string) *Sprite {
	for i, l := range half {
		r := []byte(l)
		for n := len(l) - 1; n >= 0; n-- {
			r = append(r, l[n])
		}
		half[i] = string(r)
	}
	return art(half...)
}

func (s *Sprite) flip() *Sprite {
	f := &Sprite{s.W, s.H, nil}
	for _, r := range s.Rows {
		b := []byte(r)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		f.Rows = append(f.Rows, string(b))
	}
	return f
}

var palette = map[byte]Color{
	'c': {206, 118, 50}, 'C': {242, 164, 84}, 'x': {164, 84, 34}, 'e': {150, 232, 96}, 'v': {40, 34, 48}, 'V': {104, 90, 124},
	'a': {150, 50, 26}, 'A': {228, 112, 58}, 'W': {255, 255, 255}, 'q': {206, 216, 228},
	'k': {28, 24, 30}, 'g': {112, 98, 92}, 'G': {158, 142, 132}, 'H': {186, 170, 158}, 'w': {226, 216, 204},
	'p': {214, 142, 140}, 'P': {244, 184, 180}, 't': {222, 160, 150}, 'n': {236, 110, 120},
	'y': {240, 190, 60}, 'Y': {255, 222, 110}, 'o': {206, 146, 40}, 'd': {58, 42, 34},
	'b': {196, 150, 90}, 'B': {224, 186, 124}, 'r': {255, 84, 60}, 'u': {60, 110, 190}, 'U': {96, 150, 230}, 's': {246, 214, 180},
}

var (
	mouseRight = [2]*Sprite{art(
		"...............ppp",
		"..............pPPPp.pp",
		"......ggGGGGGggPPPpGGpg",
		"....gGGHHHHHGGGppGGGGGGg",
		"...gGGHHHHHHHGGGGGGkkGGGg",
		"..gGGGGHHHHGGGGGGGGkkGGGGn",
		"..gGGGGGGGGGGGGGGGGGGGGGg",
		"t.gGGGGGGGGGGGGGGGGwwwww",
		"t.ggGGGGGGGGGGGGGGwwww",
		".ttggwwwwwwwwwwwwggg",
		"....ppp........ppp",
	), art(
		"...............ppp",
		"..............pPPPp.pp",
		"......ggGGGGGggPPPpGGpg",
		"....gGGHHHHHGGGppGGGGGGg",
		"...gGGHHHHHHHGGGGGGkkGGGg",
		"..gGGGGHHHHGGGGGGGGkkGGGGn",
		".tgGGGGGGGGGGGGGGGGGGGGGg",
		"t.gGGGGGGGGGGGGGGGGwwwww",
		"t.ggGGGGGGGGGGGGGGwwww",
		"...ggwwwwwwwwwwwwggg",
		"......ppp...ppp",
	)}
	mouseLeft  = [2]*Sprite{mouseRight[0].flip(), mouseRight[1].flip()}
	mouseFront = mirror(
		".ppp...", "pPPPp..", "pPPPpgG", ".pppGGG", "..GGGGG", "..GkkGG", "..GkkGG", "..gGGGn", ".gGwwwn", ".gGGwww", "..ppp..",
	)
	mouseBack = mirror(
		".ppp...", "pgggp..", "pgggpgG", ".pppGGG", ".gGGGGH", "gGGGHHH", "gGGGHHH", "gGGGGHH", ".gGGGGt", "..gggpt", "..ppp.t",
	)
	// What you see from its back. The ears are drawn apart, as they move.
	rideHead = mirror(
		".........gGG", ".......gGGHH", "......gGGHHH", ".....gGGHHHH", "....gGGGHHHH", "...gGGGGGHHH", "..gGGGGGGGHH",
		"gGGGGGGGGGGG", "gGGGGGGGGGGG", "gGGGGGGGGGGG", "gGGGGGGGGGGG", "gGGGGGGGGGGG",
	)
	rideHand = art("yoyoy.", "yoyoyy", "yyyyyy", "oyyyyo", "uuuuu.")
	fistArt  = art(".yyyy.", "yoyoyy", "yoyoyy", "yyyyyy", ".uuuu.")
	hatArt   = art(
		"......bb...bb......", ".....bBBb.bBBb.....", ".....bBBBbBBBb.....", "....bBBBBBBBBBb....", "....bBBBBBBBBBb....",
		"....aaaaaaaaaaa....", "xb..aaaaaaaaaaa..bx", "xBbbbbbbbbbbbbbbbBx", ".xBBBBBBBBBBBBBBBx.", "...xxxxxxxxxxxxx...",
	)
	rideEar = art(
		"..ppp..", ".pgggp.", "pgggggp", "pgGGGgp", "pgGGGgp", ".pgGgp.", "..ppp..",
	)
	cheeseArt = art(
		"......YY", "....YYYY", "..YYYoYY", "yyyyyyyy", "yyoyyyoy", "yyyyoyyy",
	)
	droppingsArt = art("..dd....d.", ".ddd..ddd.", "dd...ddd.d")
	crumbsArt    = art("....b...B...", ".bB..Bb..bB.", "bBb.bBBb.Bb.")
	sugarArt     = art(
		".wWWWWWWw.", "wWWWWWWWWw", "wWwWWWWwWw", "qqqqqqqqqq", "qWqqqqwqqq", "qqqwqqqqWq", "qqqqqqqqqq", ".qqqqqqqq.",
	)
	pileArt = art(
		".......WWWW.......", ".......WwwW.......", ".......qqqq.......", "...WWWW....WWWW...", "...WwwWWWWWWwwW...",
		"...qqqqWwwWqqqq...", "WWWW...qqqq...WWWW", "WwwWWWWWWWWWWWWwwW", "qqqqqqqqqqqqqqqqqq",
	)
	antRight = [2]*Sprite{art(
		"...........a...a", "............a.a.", "..aaa......aaa..", ".aAAaa.aa.aAkka.", "aAAAAaaAAaaaaaa.", ".aaaaa.aa..aa...", "...a..a.a..a....", "..a..a...a..a...",
	), art(
		"............a.a.", "...........a.a..", "..aaa......aaa..", ".aAAaa.aa.aAkka.", "aAAAAaaAAaaaaaa.", ".aaaaa.aa..aa...", "....a.a.a.a.....", "....a.a..a.a....",
	)}
	antLeft  = [2]*Sprite{antRight[0].flip(), antRight[1].flip()}
	antFront = mirror("a......", ".a.....", "..aaaaa", "..akkAA", "..akkAA", "a..aaaa", ".a..aaa", "a.a..aa")
	antBack  = mirror(".......", "....aaa", "..aaAAA", "..aAAAA", "..aAAAA", "a..aaaa", ".aa.aaa", "a..a...")
	arrowArt = art("..YYY..", "..YYY..", "..YYY..", "YYYYYYY", ".YYYYY.", "..YYY..", "...Y...")
)
