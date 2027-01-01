package main

import "math"

// Surfaces are worked out on the spot, from where they are in the room. t is
// the distance measured in your own size, so detail fades at any height.

func soften(c, plain Color, t float64) Color { return c.mix(plain, min(1, max(0, (t-5)/14))) }

func frac(v float64) float64 { return v - math.Floor(v) }

func noise(x, y int) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&1023) / 1023
}

// wallTex colours an upright face: a runs along it and z is the height.
func wallTex(c *Cell, a, z, t, now float64) (Color, float64) {
	switch c.Ch {
	case 'W':
		if z > 11 && z < 20 && a > 13.3 && a < 20.7 {
			if math.Abs(a-17) < 0.25 || math.Abs(z-15.5) < 0.2 {
				return Color{238, 236, 226}, 0.5
			}
			sky := Color{150, 205, 250}.mix(Color{230, 242, 255}, max(0, math.Sin(a*1.3+z*0.9+now*0.05)))
			if z < 12.6+math.Sin(a*1.7)*0.5 {
				sky = Color{96, 168, 84}
			}
			return sky, 1
		}
		if z > 10.4 && z < 20.6 && a > 12.8 && a < 21.2 {
			return Color{240, 238, 230}, 0.2
		}
	case 'O':
		if r := math.Hypot(a-24.5, max(0, z-0.75)); r < 0.42 && z < 1.3 {
			return Color{10, 8, 10}, 1
		} else if r < 0.5 && z < 1.4 {
			return Color{120, 90, 60}, 0
		}
	case 'E':
		if z < 20.5 {
			plain := Color{150, 104, 66}
			col := plain.mul(0.92 + 0.16*noise(int(a*3), int(z/5)))
			if u := frac((a - 44) / 3); u > 0.15 && u < 0.85 && frac(z/9) > 0.1 && frac(z/9) < 0.9 {
				col = plain.mul(0.84)
			}
			if math.Hypot(a-48.4, z-10) < 0.35 {
				return colGold, 0.3
			}
			return soften(col, plain, t), 0
		}
	case 'C':
		if z > 8.6 {
			return Color{226, 222, 214}, 0
		}
		plain := Color{94, 138, 142}
		col := plain
		u, v := frac((a-1)/5), (z-1)/7.6
		switch {
		case u < 0.03 || u > 0.97:
			col = plain.mul(0.5)
		case u > 0.13 && u < 0.87 && v > 0.1 && v < 0.9:
			col = plain.mul(1.13)
			if u > 0.76 && math.Abs(v-0.72) < 0.05 {
				col = Color{230, 220, 190}
			}
		}
		return soften(col, plain, t*0.5), 0
	case 'S':
		if z > 8.6 {
			return Color{60, 62, 68}, 0
		}
		u, v := (a-31)/6, (z-1)/7.6
		switch {
		case u > 0.12 && u < 0.88 && v > 0.2 && v < 0.62:
			return Color{40, 30, 30}.add(Color{70, 34, 12}.mul(0.6 + 0.3*math.Sin(now*2+z))), 0.6
		case u > 0.1 && u < 0.9 && math.Abs(v-0.7) < 0.025:
			return Color{230, 232, 236}, 0
		case v > 0.84 && math.Abs(frac(u*5)-0.5) < 0.2:
			return Color{50, 50, 56}, 0
		}
		return Color{198, 200, 206}, 0
	case 'F':
		if math.Abs(z-12.4) < 0.1 {
			return Color{120, 124, 132}, 0
		}
		u := (a - 44) / 6
		if math.Abs(u-0.12) < 0.03 && (z > 13 && z < 16.5 || z > 7.5 && z < 11.8) {
			return Color{130, 134, 142}, 0
		}
		if u > 0.4 && u < 0.72 && z > 9 && z < 11.6 { // a child's drawing, on a magnet
			col := Color{250, 248, 236}
			if math.Hypot(u-0.56, (z-10.2)/6) < 0.07 {
				col = Color{240, 120, 110}
			}
			return col, 0.1
		}
		return Color{222, 226, 230}, 0
	case 'T':
		return Color{176, 120, 72}, 0
	case 'H', 'L':
		return Color{150, 98, 58}.mul(0.9 + 0.2*noise(int(z*2), int(a*5))), 0
	case 'b':
		if frac(a*1.2) < 0.5 && z > 0.15 && z < 0.36 {
			return Color{250, 250, 245}, 0
		}
		return Color{214, 84, 78}, 0
	case 'c':
		if z > 0.35 && z < 0.95 && frac(a*0.9) > 0.2 {
			return Color{255, 232, 120}, 0
		}
		if math.Hypot(a-10.8, z-0.3) < 0.28 || math.Hypot(a-38.6, z-0.3) < 0.28 {
			return Color{26, 18, 14}, 0.5 // where it got in
		}
		return Color{224, 76, 60}, 0
	case 'B':
		band := int(z / 0.4)
		if frac(z/0.4) < 0.12 || frac(z/0.4) > 0.88 {
			return [3]Color{{60, 90, 150}, {170, 60, 60}, {70, 130, 80}}[band%3], 0
		}
		return Color{238, 230, 208}.mul(0.9 + 0.1*frac(z*20)), 0
	case 'X':
		return trapTex(a, z, now)
	case 'V', 'D':
		if c.slab() && z > c.Lo-0.01 {
			return Color{70, 150, 62}, 0
		}
		return Color{92, 62, 44}.mul(0.8 + 0.4*noise(int(a*5), int(z*9))), 0
	case 'P':
		if c.slab() && z > c.Lo-0.01 {
			return Color{70, 150, 62}, 0
		}
		if z > 2.3 {
			return Color{206, 112, 72}, 0
		}
		if math.Abs(z-1.3+0.18*math.Sin(a*3)) < 0.12 {
			return Color{240, 196, 150}, 0
		}
		return soften(Color{186, 96, 62}.mul(0.93+0.14*noise(int(a*2), int(z*4))), Color{186, 96, 62}, t), 0
	case 'K':
		if frac(z*0.8) < 0.1 {
			return Color{96, 116, 58}, 0
		}
		return Color{122, 146, 74}.mul(0.88 + 0.24*frac(a*2.3)), 0
	case 'R':
		return Color{214, 168, 84}, 0
	case 'N':
		if z < 0.15 || z > 0.3 {
			return Color{226, 160, 40}, 0
		}
		return Color{250, 200, 70}, 0
	case 'Q':
		if z > 0.3 && z < 1.7 && math.Abs(frac(a/2)-0.5) < 0.3 {
			return Color{250, 246, 232}, 0
		}
		return [2]Color{{220, 74, 66}, {72, 120, 210}}[int(a/2)%2], 0
	case 'Y':
		if frac((a-6)/7) < 0.02 {
			return Color{58, 74, 120}, 0
		}
		return soften(Color{96, 120, 180}.mul(0.93+0.12*noise(int(a*4), int(z*4))), Color{96, 120, 180}, t), 0
	case 'J', 'j':
		return tinTex(c.Kind, a, z)
	}
	if c.Room == 1 { // the living room
		switch {
		case z < 0.12:
			return Color{104, 84, 66}, 0
		case z < 1.5:
			return Color{240, 238, 230}, 0
		case math.Abs(z-7) < 0.15:
			return Color{244, 242, 234}, 0
		case z < 7:
			return soften(Color{126, 158, 150}.mul(1-0.08*math.Floor(frac(a)*2)), Color{122, 152, 145}, t), 0
		}
		return Color{222, 224, 206}, 0
	}
	// Plaster above, wallpaper below, and a skirting board along the floor.
	plain := Color{236, 214, 160}
	switch {
	case z < 0.12:
		return Color{120, 106, 88}, 0
	case z < 1.5:
		col := Color{238, 234, 224}
		if math.Abs(z-1.25) < 0.05 {
			col = Color{190, 184, 172}
		}
		return col, 0
	case frac(a/1.5) < 0.5:
		return soften(Color{246, 228, 180}, plain, t), 0
	}
	u, v := frac(a/1.5)-0.75, frac(z/2)-0.5
	if math.Hypot(u*1.5, v*2) < 0.2 {
		return soften(Color{214, 120, 104}, plain, t*2), 0
	}
	return soften(Color{230, 204, 146}, plain, t), 0
}

// tinTex is the outside of each of the traps.
func tinTex(kind byte, a, z float64) (Color, float64) {
	switch kind {
	case 1: // a matchbox
		switch {
		case z < 0.5:
			return Color{112, 66, 52}.mul(0.85 + 0.3*noise(int(a*6), int(z*8))), 0
		case z > 0.85 && z < 1.85 && frac(a/3.2) > 0.25 && frac(a/3.2) < 0.75:
			return Color{250, 226, 120}, 0
		}
		return Color{212, 62, 50}, 0
	case 2: // a tin, with its label still on
		switch {
		case z < 0.35 || z > 1.95:
			return Color{206, 212, 220}, 0.1
		case z > 1 && z < 1.5 && frac(a/2.4) > 0.3:
			return Color{250, 246, 232}, 0
		}
		return Color{70, 140, 88}, 0
	case 3: // a teacup
		if z > 1.35 && z < 1.6 || z > 0.9 && z < 1.2 && frac(a) < 0.4 {
			return Color{76, 112, 200}, 0
		}
		return Color{246, 244, 238}, 0.1
	}
	return glassTex(a, z), 0.25
}

// glassTex is greenish, with a shine on it.
func glassTex(a, z float64) Color {
	if s := frac((a + z*0.8) / 2.6); s > 0.3 && s < 0.38 || s > 0.44 && s < 0.47 {
		return Color{244, 255, 252}
	}
	if z > 1.95 {
		return Color{190, 232, 222}
	}
	return Color{132, 190, 180}
}

func trapTex(a, z, now float64) (Color, float64) {
	if z > 2.1 {
		return Color{255, 190, 60}.mul(0.75 + 0.25*math.Sin(now*4+a)), 0.9
	}
	if frac((a+z)*0.8) < 0.5 {
		return Color{240, 184, 48}, 0.15
	}
	return Color{50, 46, 44}, 0.1
}

func floorTex(c *Cell, x, y, t, now float64) (Color, float64) {
	if c.Web && t < 30 {
		if u, v := frac(x*0.9), frac(y*0.9); u < 0.09 || v < 0.09 || frac((x+y)*0.9) < 0.1 || frac((x-y)*0.9) < 0.1 {
			return Color{240, 244, 252}, 0.5
		}
	}
	switch c.Ch {
	case 't':
		if frac(x*0.7+now*0.8) < 0.45 && math.Abs(frac(y/4+0.25)-0.5) < 0.3 {
			return Color{120, 255, 150}, 0.9 // this way in
		}
		return Color{60, 70, 60}, 0.2
	case 'b':
		if math.Hypot(x-14.5, (y-13)*1.4) < 1.1 {
			return Color{140, 92, 60}.mul(0.7 + 0.6*noise(int(x*5), int(y*5))), 0
		}
		return Color{224, 96, 88}, 0
	case 'c':
		return Color{230, 84, 66}, 0
	case 'B':
		return Color{70, 130, 80}, 0
	case 'X':
		return trapTex(x+y, 2.4, now)
	case 'D':
		col := Color{88, 60, 42}.mul(0.7 + 0.6*noise(int(x*5), int(y*5)))
		if n := noise(int(x*3)+40, int(y*3)); n > 0.95 {
			col = Color{190, 184, 170} // a pebble
		} else if n < 0.05 {
			col = Color{112, 130, 60}
		}
		return soften(col, Color{84, 58, 42}, t), 0
	case 'P':
		return Color{214, 120, 78}, 0
	case 'K':
		return Color{120, 140, 72}, 0
	case 'R':
		if f := frac(x * 2); f < 0.16 && (y > 14.4 || int(x*2)%5 == 0 && y > 14) {
			return Color{60, 44, 30}, 0
		}
		return Color{232, 190, 104}, 0
	case 'N':
		return Color{250, 196, 62}, 0
	case 'Q':
		return Color{236, 90, 76}, 0
	case 'J':
		return tinTex(c.Kind, x, 2.1)
	case 'j':
		tr := &traps[c.Kind]
		if frac(tr.deep(vec{x, y, 0})*0.7+now*0.8) < 0.45 && math.Abs(y-tr.back().y) < 0.7 {
			return Color{120, 255, 150}, 0.9 // this way in
		}
		return Color{118, 168, 160}, 0.1
	case 'r':
		if math.Min(x-20, 44-x) < 0.7 || math.Min(y-24, 34-y) < 0.7 {
			return Color{236, 206, 150}, 0
		}
		if int(x+y)%4 == 0 && int(x-y+60)%4 == 0 {
			return soften(Color{240, 190, 110}, Color{170, 66, 62}, t), 0
		}
		return soften(Color{166, 62, 60}.mul(0.9+0.2*noise(int(x*6), int(y*6))), Color{166, 62, 60}, t), 0
	}
	if c.Room == 1 { // floorboards
		plain := Color{186, 138, 92}
		board := int(y / 1.5)
		if frac(y/1.5) < 0.05 || frac((x+float64(board*5))/11) < 0.008 {
			return soften(Color{120, 82, 54}, plain, t*0.7), 0
		}
		return soften(plain.mul(0.84+0.14*noise(board, int((x+float64(board*5))/11))+0.1*noise(int(x), int(y*6))), plain, t*0.5), 0
	}
	u, v := frac(x/4), frac(y/4)
	plain, light := Color{176, 196, 186}, Color{236, 232, 216}
	col := light
	if (int(math.Floor(x/4))+int(math.Floor(y/4)))%2 == 0 {
		col = Color{108, 158, 152}
	}
	if u < 0.025 || v < 0.025 {
		col = Color{126, 120, 108}
	} else if t < 9 {
		col = col.mul(0.94 + 0.1*noise(int(x*5), int(y*5)))
	}
	return soften(col, plain, t*0.45), 0
}

// topTex is the upper or under side of furniture.
func topTex(c *Cell, x, y, t float64) (Color, float64) {
	switch c.Ch {
	case 'C':
		if x > 14 && x < 19 && y > 2 && y < 5 { // the sink
			return Color{150, 158, 166}, 0
		}
		return soften(Color{228, 224, 216}.mul(0.9+0.15*noise(int(x*3), int(y*3))), Color{220, 216, 208}, t), 0
	case 'S':
		if math.Abs(math.Hypot(frac((x-31)/3)-0.5, frac((y-1)/3)-0.5)-0.3) < 0.07 {
			return Color{220, 70, 40}, 0.4
		}
		return Color{44, 46, 52}, 0
	case 'F':
		return Color{206, 210, 214}, 0
	case 't':
		if frac(x*1.5) < 0.2 || frac(y*1.5) < 0.2 {
			return Color{230, 176, 50}, 0.1
		}
		return Color{70, 66, 60}, 0
	}
	switch c.Ch {
	case 'D', 'P', '.', 'V': // leaves
		plain := Color{92, 176, 78}
		if math.Abs(frac(x/3+y/3)-0.5) < 0.05 || math.Abs(frac(x/2-y/2)) < 0.08 {
			return soften(Color{168, 216, 120}, plain, t), 0
		}
		return soften(plain.mul(0.9+0.2*noise(int(x*3), int(y*3))), plain, t), 0
	case 'Y':
		return Color{112, 136, 196}, 0
	case 'j':
		if c.Kind > 0 {
			return tinTex(c.Kind, x, 2.1)
		}
		return Color{150, 204, 194}, 0.1
	}
	plain := Color{186, 130, 80}
	return soften(plain.mul(0.86+0.24*noise(int(y*2), int(x/5))), plain, t), 0
}
