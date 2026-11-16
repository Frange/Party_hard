package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PLAZA DE TOROS, THE LOOK (v1.4.1, asked by the user: "no parece una plaza de toros"). genBullring (gen2.go) is NOT
// touched: same floors, walls, gates, zones, props and dice, so the 4 gates of the ruedo (the 4 openings of the ring
// of posts, bullring_test.go) keep their place, size and use. Only the baked background changes: renderBG (draw.go)
// calls drawBullringLook after the walls, and this picture, made once by code, is laid over the floor and the posts
// around the centre of the ruedo (480, 232):
//   r   0-141  the yellow sand, raked in wavy concentric rings, with the two pale circles of the tercios and the
//              shadow of the barrier along its foot
//   r 141-156  the barrera: the wooden step (estribo), the red boards and the ochre cap, right over the old posts (the
//              posts are still the solid part); four red burladeros in the middle of the arcs
//   r 156-166  the callejón (grey-brown passage), r 166-171 the contrabarrera (red, white cap)
//   r 171-216  the tendidos: rings of pale stone steps with radial stairs
//   r 216-230  the gallery of arches (white columns over a dark floor), r 230-240 the red tiled roof
// The 4 gates: in each opening of the barrier the sand goes on to a straight passage through the stands (the old
// walkable gap, nothing new is solid), framed by stone kerbs, with the two leaves of the gate folded back against the
// barrier and a big arch in the facade: toriles (west, red), cuadrillas (north), arrastre (east) and the
// puerta grande (south, towards the street). The president's box (palco) sits on the stands right of the north gate, below the title.
// The stands are only paint: nothing is solid but what was solid before (the posts, the outer walls and fences).
// Limited palette, no antialias. The picture stops above the street fence (y 441) and below the top wall (y 14).
// ---------------------------------------------------------------------------

const (
	bullTitle = "PLAZA DE TOROS"
	bullCX    = 480.0
	bullCY    = 232.0
	bullY0    = 14  // the top wall
	bullY1    = 441 // just above the street fence (y 444)
	bullOuter = 240.0
	bullGateH = 22.8 // half the opening of a gate, degrees (the posts end at 25 degrees: 24.9 - their half width)
)

var (
	brSand    = rgb(0xdcaa50)
	brSandL   = rgb(0xe8bc64)
	brSandD   = rgb(0xc6923e)
	brRake    = rgb(0xbd8a38)
	brSandSh  = rgb(0xb4843a)
	brTercio  = rgb(0xf0dcb0)
	brEstribo = rgb(0x7a4e26)
	brRed     = rgb(0xa8281e)
	brRedD    = rgb(0x84201a)
	brRedL    = rgb(0xc43a2a)
	brOchre   = rgb(0xd8b048)
	brWhite   = rgb(0xf0e8d6)
	brAlley   = rgb(0x968670)
	brAlleyD  = rgb(0x807260)
	brStone   = rgb(0xd6cab2)
	brStoneM  = rgb(0xc0b49c)
	brRiser   = rgb(0xa29680)
	brStair   = rgb(0xe8dec8)
	brGalF    = rgb(0x5e4c40)
	brRoof    = rgb(0xb0583a)
	brRoofD   = rgb(0x8c422c)
	brAlbero  = rgb(0xcc9c4c)
	brAlberoD = rgb(0xb88a40)
	brDark    = rgb(0x2e2420)
)

var (
	bullLookBuf *pixBuf
	bullLookImg *ebiten.Image
)

// isBullring: the level gets the look (the campaign PLAZA DE TOROS and the bullrings of the random mode: same generator).
func isBullring(def *LevelDef) bool { return def != nil && def.Title == bullTitle }

// drawBullringLook lays the painted bullring over the baked background (renderBG, draw.go), after the walls.
func drawBullringLook(bg *ebiten.Image, def *LevelDef) {
	if !isBullring(def) {
		return
	}
	if bullLookImg == nil {
		bullLookImg = bullringLook().img()
	}
	bg.DrawImage(bullLookImg, nil)
}

// bullGateOf: the gate whose opening (or passage) holds the angle a (degrees 0-360), and how far from its axis.
func bullGateOf(a float64) (gate int, off float64) {
	gate = int(math.Floor((a+45)/90)) % 4 // 0 east, 1 south, 2 west, 3 north
	off = math.Remainder(a-float64(gate)*90, 360)
	return gate, off
}

// bullringLook paints the picture (960 x 540, transparent outside the plaza), once.
func bullringLook() *pixBuf {
	if bullLookBuf != nil {
		return bullLookBuf
	}
	b := newPix(960, 540)
	// half the width of the straight passage of a gate through the stands: the opening at the barrier
	passHalf := math.Floor(144 * math.Sin(bullGateH*math.Pi/180))
	for y := bullY0; y < bullY1; y++ {
		for x := 0; x < 960; x++ {
			dx, dy := float64(x)+0.5-bullCX, float64(y)+0.5-bullCY
			r := math.Hypot(dx, dy)
			if r >= bullOuter {
				continue
			}
			a := math.Atan2(dy, dx) * 180 / math.Pi
			if a < 0 {
				a += 360
			}
			gate, off := bullGateOf(a)
			// distance across the axis of the nearest gate (the passages are straight bands)
			across := math.Abs(dy)
			if gate == 1 || gate == 3 {
				across = math.Abs(dx)
			}
			if c, ok := bullPixel(x, y, r, a, off, gate, across, passHalf); ok {
				b.set(x, y, c)
			}
		}
	}
	bullPalco(b, 302, 184)
	bullLookBuf = b
	return b
}

// bullPixel: the colour of one point of the plaza (polar r, a around the centre).
func bullPixel(x, y int, r, a, off float64, gate int, across, passHalf float64) (color.RGBA, bool) {
	inGap := math.Abs(off) < bullGateH
	inPass := across < passHalf && r >= 144 && math.Abs(off) < 45
	h := phHash(x*7+y*13, x^y)
	switch {
	case r < 141 || (inGap && r < 156):
		return bullSand(x, y, r, a, h), true
	case inPass:
		return bullPassage(r, across, passHalf, gate, a, h), true
	case r < 143:
		return brEstribo, true
	case r < 156:
		// the barrera: red boards, ochre cap; the pillars of the gates and the burladeros
		if math.Abs(off) < bullGateH+2.6 {
			return shade(brRedD, 0.9), true // the gate pillar
		}
		if r >= 153.5 {
			return brOchre, true
		}
		if int(a*10)%32 < 3 { // the seams of the boards
			return brRedD, true
		}
		if r < 145 {
			return brRedD, true
		}
		return brRed, true
	case r < 166:
		// the callejón, with the leaves of the gates folded back against the barrier
		if r < 160 && math.Abs(off) >= bullGateH+2.6 && math.Abs(off) < bullGateH+13 {
			if r < 157 {
				return brOchre, true
			}
			return brRedL, true
		}
		if r < 158 {
			return brAlleyD, true
		}
		if h%19 == 0 {
			return brAlleyD, true
		}
		return brAlley, true
	case r < 171:
		if r >= 169.5 {
			return brWhite, true
		}
		if r < 167 {
			return brRedD, true
		}
		return brRed, true
	case r < 216:
		// the tendidos: steps of 5 px, a riser line on each, radial stairs every 11.25 degrees
		k := r - 171
		if math.Mod(a+5.625, 11.25) < 1.4*180/(math.Pi*r)*2 {
			if int(k)%3 == 0 {
				return brRiser, true
			}
			return brStair, true
		}
		if math.Mod(k, 5) < 1 {
			return brRiser, true
		}
		if int(k/5)%2 == 0 {
			return brStone, true
		}
		return brStoneM, true
	case r < 230:
		// the gallery: white arches (columns every 4.5 degrees and the arch over each bay) on a dark floor
		col := math.Mod(a, 4.5) * math.Pi / 180 * r // px from the column
		if r < 217.5 || r >= 228.5 {
			return brWhite, true
		}
		if col < 2.5 {
			return brWhite, true
		}
		if r < 220 && (col < 4.5 || col > 4.5*math.Pi/180*r-2) {
			return brWhite, true // the springing of the arch
		}
		return brGalF, true
	default:
		// the roof: red tiles in rows, the eave darker
		if r >= 238 || math.Mod(a*r*math.Pi/180, 4) < 1 {
			return brRoofD, true
		}
		return brRoof, true
	}
}

// bullSand: the raked yellow sand of the ruedo.
func bullSand(x, y int, r, a float64, h int) color.RGBA {
	c := brSand
	ar := a * math.Pi / 180
	// the rake: wavy concentric rings
	w := r + 3.5*math.Sin(3*ar+1.3) + 2*math.Sin(5*ar+0.4)
	if r > 18 && r < 136 {
		m := math.Mod(w, 21)
		if m < 1.2 {
			c = brRake
		} else if m < 2.4 {
			c = brSandL
		}
	}
	// the two circles of the tercios (dotted)
	if (math.Abs(r-97) < 0.8 || math.Abs(r-110) < 0.8) && int(a*2)%3 != 0 {
		c = brTercio
	}
	// the shadow of the barrier along its foot, deeper on the north side
	if r > 133 && r < 141 && math.Sin(ar) < 0.25 {
		c = brSandSh
	} else if r > 137 && r < 141 {
		c = brSandD
	}
	if h%29 == 0 {
		c = brSandL
	} else if h%31 == 0 {
		c = brSandD
	}
	// the burladeros: red planks in front of the barrier, in the middle of each arc
	if r >= 133 && r < 138 && math.Abs(math.Remainder(a-45, 90)) < 4.2 {
		if r < 134.5 {
			return brOchre
		}
		return brRed
	}
	return c
}

// bullPassage: the straight passage of a gate through the callejón, the contrabarrera and the stands, with its kerbs
// and the arch of the facade at the end.
func bullPassage(r, across, half float64, gate int, a float64, h int) color.RGBA {
	if across > half-3 {
		if across > half-1 {
			return brRiser
		}
		return brStoneM
	}
	if r >= 216 {
		// the arch of the gate in the facade: a frame of the gate's colour, the dark of the tunnel inside
		frame := []color.RGBA{brOchre, brOchre, brRed, brOchre}[gate]
		if gate == 1 {
			frame = brWhite // the puerta grande
		}
		if r >= 236 || across > half-8 {
			return frame
		}
		if r < 219 {
			return frame
		}
		if gate == 2 && int(across)%7 == 0 {
			return brRedD // the toriles: the bars of the red gate
		}
		return brDark
	}
	if h%23 == 0 {
		return brAlberoD
	}
	if r < 160 {
		return brSandD
	}
	return brAlbero
}

// bullPalco: the president's box on the stands (angle deg, radius rr): white frame, red and white awning, ochre rail.
func bullPalco(b *pixBuf, deg, rr float64) {
	cx := int(math.Round(bullCX + math.Cos(deg*math.Pi/180)*rr))
	cy := int(math.Round(bullCY + math.Sin(deg*math.Pi/180)*rr))
	w, hh := 32, 22
	x0, y0 := cx-w/2, cy-hh/2
	b.rect(x0-1, y0-1, w+2, hh+2, brRiser)
	b.rect(x0, y0, w, hh, brWhite)
	b.rect(x0+3, y0+7, w-6, hh-10, brDark) // the inside of the box
	for i := 0; i < w; i += 4 {
		c := brRed
		if (i/4)%2 == 1 {
			c = brWhite
		}
		b.rect(x0+i, y0, 4, 6, c) // the striped awning
	}
	b.rect(x0, y0+6, w, 1, brRedD)
	b.rect(x0+2, y0+hh-5, w-4, 2, brOchre) // the rail
	b.rect(x0+w/2-4, y0+hh-3, 8, 3, brRed) // the drape with the crest
	b.rect(x0+w/2-1, y0+hh-3, 2, 2, brOchre)
}
