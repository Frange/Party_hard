package main

import (
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// The open sea around the CRUCERO NOCTURNO (v1.8.x), the sister of pirate_sea.go: the water and the sky are painted every
// frame behind everybody (drawBackAnim, ambient.go, right after drawSeaLife whose dolphins, flying fish, whale... are
// shared with the pirate ship). NOTHING here moves the view: the camera and the horizon stay still, only the things
// in the water and in the sky move. All of it is only a picture: no solid, no guest, nothing the police can see.
// What it paints:
//   - the sunset: clouds drifting, gulls, a lighthouse on a far island that blinks, a sailing boat, the sun's glitter on
//     the water that is left free beside the bow;
//   - the foam of the ship: a wake behind the stern, foam streaking along both sides, the bow wave;
//   - bobbing buoys with a blinking light, over open water only;
//   - on deck: fairy lights along both rails twinkling, and their glitter on the water under the lower rail.
// Built once per level (the table is the cruiseSea of the level), nothing allocated per frame.

type cruBuoy struct {
	x, y, ph float64
	green    bool
}

type cruDash struct{ x, y, w, sp, ph float64 }

type cruSeaT struct {
	def    *LevelDef
	buoys  []cruBuoy
	foam   []cruDash // streaks along the hull
	glints [][2]float64
	refl   [][3]float64 // the sun's glitter: x, y, w of the pieces that fall on open water, per line [i]
	reflI  []int
}

var cruCur *cruSeaT

// cruSeaCount: what the last frame drew (tests read it).
var cruSeaCount int

func cruiseParty(def *LevelDef) bool {
	return def != nil && strings.HasPrefix(def.Title, "CRUCERO NOCTURNO") && seaShape(def) != nil
}

const (
	cruStern = 60.0  // the stern of the cruise (yachtShape)
	cruMidY  = 271.0 // the axis of the ship
)

func cruSeaFor(def *LevelDef) *cruSeaT {
	if cruCur != nil && cruCur.def == def {
		return cruCur
	}
	sh := seaShape(def)
	c := &cruSeaT{def: def}
	rng := rand.New(rand.NewSource(titleSeed(def.Title) + 23))
	// buoys: a few, on open water, apart from each other and from the borders
	for try := 0; try < 3000 && len(c.buoys) < 6; try++ {
		x, y := 30+rng.Float64()*900, 70+rng.Float64()*440
		if !seaOpen(def, x, y, 22) || !seaOpen(def, x, y+10, 22) || y < 100 {
			continue
		}
		far := true
		for _, b := range c.buoys {
			if math.Hypot(b.x-x, b.y-y) < 110 {
				far = false
			}
		}
		if far {
			c.buoys = append(c.buoys, cruBuoy{math.Round(x), math.Round(y), rng.Float64() * 6.28, len(c.buoys)%2 == 1})
		}
	}
	// foam streaks along the sides: on the band of water just outside the hull's rim
	for try := 0; try < 9000 && len(c.foam) < 150; try++ {
		x, y := 8+rng.Float64()*944, 44+rng.Float64()*490
		if sh(x, y, 14) || !sh(x, y, 34) { // between the hull's rim and 34 px away from the ship
			continue
		}
		if !sh(x, y, 22) && len(c.foam) >= 90 { // 90 hug the rim, the rest are further out
			continue
		}
		c.foam = append(c.foam, cruDash{x, y, 6 + rng.Float64()*10, 14 + rng.Float64()*10, rng.Float64() * 6.28})
	}
	// the glitter of the lights of the lower rail: where the water is
	for x := 90.0; x <= 780; x += 30 {
		for y := 496.0; y <= 520; y += 12 {
			if seaOpen(def, x, y, 4) {
				c.glints = append(c.glints, [2]float64{x, y})
			}
		}
	}
	// the sun's glitter on the free water: only the pieces of the lines that are not under the hull
	for i := 0; i < seaReflN; i++ {
		x, y, w := seaReflLine(i)
		if y < 44 {
			continue
		}
		run := -1.0
		for xx := x; xx <= x+w+0.5; xx += 6 {
			bad := xx > x+w-0.5 || (y > 78 && sh(xx, y, 6)) || (y > 44 && y <= 78 && sh(xx, y, 0))
			if !bad && run < 0 {
				run = xx
			}
			if bad && run >= 0 {
				c.refl = append(c.refl, [3]float64{run, y, math.Min(xx, x+w) - run})
				c.reflI = append(c.reflI, i)
				run = -1
			}
		}
	}
	cruCur = c
	return c
}

// drawCruiseSea: the sunset, the foam, the buoys and the fairy lights of the cruise (nothing on any other level).
func (g *Game) drawCruiseSea(dst *ebiten.Image) {
	def := g.lvl.Def
	if !cruiseParty(def) {
		return
	}
	cruSeaCount = 0
	c := cruSeaFor(def)
	t := g.time
	ox, oy := g.camI.X, g.camI.Y
	sh := seaShape(def)

	// --- the sky: clouds drifting slowly (they loop off the screen's edge, never a visible jump)
	for i := 0; i < 5; i++ {
		w := 54 + float64(i%3)*22
		x := math.Mod(float64(i)*210+t*(1.6+0.5*float64(i%3)), screenW+2*w) - w
		y := 6 + float64(i)*5.5
		x = math.Round(x)
		bgRect(dst, x+ox, y+oy, w, 2, bgCol(0xe8, 0x90, 0xb0, 70))
		bgRect(dst, x+8+ox, y-2+oy, w-26, 2, bgCol(0xf4, 0xa8, 0xb8, 62))
		bgRect(dst, x+4+ox, y+2+oy, w-10, 1, bgCol(0x60, 0x30, 0x70, 55))
		cruSeaCount++
	}
	// --- the far island with its lighthouse (left of the sun, over the horizon) and the sailing boat
	cruIsland(dst, t, ox, oy)

	// --- the sun's glitter on the water left free beside the bow
	rc := bgCol(0xff, 0xa0, 0x58, 150)
	for k, p := range c.refl {
		i := c.reflI[k]
		sx := seaReflShift(t, i)
		if p[1] > 78 && sh(p[0]+sx, p[1], 4) {
			continue
		}
		bgRect(dst, p[0]+sx+ox, p[1]+oy, p[2], 1, rc)
		cruSeaCount++
	}

	// --- the foam: a wake behind the stern (a V that opens and fades) and streaks along both sides, flowing to the stern
	for lane := 0; lane < 9; lane++ {
		for j := 0; j < 3; j++ {
			s := math.Mod(t*15+float64(lane)*13.7+float64(j)*17, 52)
			x := cruStern - 4 - s
			if x < 6 {
				continue
			}
			spread := 0.45 + s/52*1.1
			y := cruMidY + (float64(lane)-4)*9*spread
			a := 200 * (1 - s/52)
			bgRect(dst, math.Round(x)+ox, math.Round(y)+oy, 6+s*0.14, 1, bgWhite(math.Min(255, a*1.25)))
			bgRect(dst, math.Round(x)+3+ox, math.Round(y)+1+oy, 4+s*0.1, 1, bgWhite(a*0.5))
			cruSeaCount++
		}
	}
	for _, d := range c.foam {
		x := math.Round(math.Mod(d.x-t*d.sp+2*screenW, screenW))
		if !seaOpen(def, x, d.y, 3) || !sh(x, d.y, 34) || sh(x, d.y, 12) {
			continue
		}
		k := 0.5 + 0.5*math.Sin(t*0.8+d.ph)
		bgRect(dst, x+ox, d.y+oy, d.w, 1, bgWhite(110+130*k))
		bgRect(dst, x+2+ox, d.y-1+oy, d.w-4, 1, bgWhite(50+60*k))
		cruSeaCount += 2
	}

	// --- buoys: a red/white one and a green one, bobbing, with a light that blinks
	for _, b := range c.buoys {
		bob := math.Round(math.Sin(t*1.3 + b.ph))
		x, y := b.x, b.y+bob
		body := rgba(0xd84038, 255)
		lamp := rgba(0xff5040, 255)
		if b.green {
			body, lamp = rgba(0x30a860, 255), rgba(0x60ff90, 255)
		}
		bgRect(dst, x-6+ox, b.y+4+oy, 12, 1, bgWhite(70+40*math.Sin(t*1.1+b.ph))) // the ripple
		bgRect(dst, x-3+ox, y+oy, 6, 3, body)
		bgRect(dst, x-4+ox, y+3+oy, 8, 3, body)
		bgRect(dst, x-4+ox, y+4+oy, 8, 1, bgWhite(220))
		bgRect(dst, x-1+ox, y-4+oy, 2, 4, rgba(0x30343c, 255)) // the mast
		if math.Mod(t+b.ph, 2.4) < 1.0 {
			bgRect(dst, x-1+ox, y-6+oy, 2, 2, lamp)
			bgRect(dst, x-3+ox, y-8+oy, 6, 6, bgCol(lamp.R, lamp.G, lamp.B, 55)) // the glow
			cruSeaCount++
		}
		cruSeaCount += 5
	}

	// --- gulls: two over the sky and two over the water below the ship
	cruGull(dst, t, 0, 17, 9, 8.5, 1, ox, oy)
	cruGull(dst, t, 1, 61, 20, 6.5, 1, ox, oy)
	cruGull(dst, t, 2, 32, 12, 11, 1, ox, oy)
	cruGull(dst, t, 3, 508, 8, 9, -1, ox, oy)
	cruGull(dst, t, 4, 523, 5, 7, -1, ox, oy)

	// --- the fairy lights along the two rails and their glitter on the water below the lower one
	cruLights(dst, t, 67, 3, ox, oy)
	cruLights(dst, t, 471, -3, ox, oy)
	for i, p := range c.glints {
		k := 0.5 + 0.5*math.Sin(t*1.7+float64(i)*1.9)
		jx := float64(phHash(i, 77)%9) - 4
		bgRect(dst, p[0]+jx+math.Round(2*math.Sin(t*0.9+float64(i)))+ox, p[1]+oy, 2+float64(i%3), 1, bgCol(0xff, 0xd0, 0x70, 10+55*k))
		cruSeaCount++
	}
}

// cruGull: a gull of the sky (flaps, glides, sways) crossing the whole screen; dir is the way it flies.
func cruGull(dst *ebiten.Image, t float64, i int, y0, amp, sp, dir float64, ox, oy float64) {
	span := float64(screenW + 80)
	x := math.Mod(float64(i)*263+t*sp*dir+2*span, span) - 40
	y := math.Round(y0 + amp*0.35*math.Sin(t*0.5+float64(i)*2))
	x = math.Round(x)
	c := bgCol(0xf4, 0xf0, 0xf0, 235)
	switch int(t*2.2+float64(i)*0.6) % 4 { // wings: up, flat, down, flat
	case 0:
		bgRect(dst, x-3+ox, y-1+oy, 2, 1, c)
		bgRect(dst, x-1+ox, y+oy, 3, 1, c)
		bgRect(dst, x+2+ox, y-1+oy, 2, 1, c)
	case 2:
		bgRect(dst, x-3+ox, y+1+oy, 2, 1, c)
		bgRect(dst, x-1+ox, y+oy, 3, 1, c)
		bgRect(dst, x+2+ox, y+1+oy, 2, 1, c)
	default:
		bgRect(dst, x-4+ox, y+oy, 9, 1, c)
		bgRect(dst, x-1+ox, y+1+oy, 3, 1, bgCol(0xb8, 0xb0, 0xc0, 235))
	}
	cruSeaCount += 3
}

// cruLights: a string of fairy lights along a rail (y), sagging between posts every 112 px, bulbs every 14 px that twinkle.
// sag is how far each swag hangs (negative: up, for the lower rail, so it hangs into the deck).
func cruLights(dst *ebiten.Image, t, y float64, sag float64, ox, oy float64) {
	const x0, x1, post = 84.0, 756.0, 112.0
	bgRect(dst, x0+ox, y+oy, x1-x0, 1, bgCol(0x20, 0x20, 0x28, 90)) // the wire
	cols := [4][3]uint8{{0xff, 0xc8, 0x60}, {0xff, 0x70, 0x90}, {0x70, 0xe0, 0xff}, {0xb0, 0xff, 0x80}}
	for i, x := 0, x0; x <= x1; i, x = i+1, x+16 {
		f := math.Mod(x-x0, post) / post
		yy := math.Round(y + sag*math.Sin(math.Pi*f))
		k := 0.5 + 0.5*math.Sin(t*2.2+float64(i)*1.7)
		c := cols[i%4]
		bgRect(dst, x-2+ox, yy-2+oy, 6, 6, bgCol(c[0], c[1], c[2], 24+44*k))
		bgRect(dst, x-1+ox, yy-1+oy, 3, 3, bgCol(c[0], c[1], c[2], 170+85*k))
		cruSeaCount += 3
	}
}

// cruIsland: a dark island on the horizon with a lighthouse whose lamp blinks and sweeps a beam, and a little sailing
// boat that drifts across the horizon, bobbing.
func cruIsland(dst *ebiten.Image, t, ox, oy float64) {
	const ix, base = 292.0, 41.0
	dark := seaGraded(rgb(0x1a1226))
	// the mound: rows that widen towards the water
	for r := 0.0; r < 6; r++ {
		w := 20 + r*9
		bgRect(dst, ix-w/2+ox, base-5+r+oy, w, 1, dark)
	}
	bgRect(dst, ix+30+ox, base-3+oy, 22, 3, dark) // a second, lower rock
	bgRect(dst, ix+36+ox, base-4+oy, 10, 1, dark)
	// the lighthouse: a tapering tower with a white band, a gallery and a lamp
	bgRect(dst, ix-2+ox, base-17+oy, 5, 13, dark)
	bgRect(dst, ix-1+ox, base-13+oy, 3, 2, rgba(0xd8c8d0, 255))
	bgRect(dst, ix-3+ox, base-19+oy, 7, 2, dark)
	bgRect(dst, ix-1+ox, base-22+oy, 3, 3, dark)
	ph := math.Mod(t, 5)
	if ph < 1.2 { // the flash
		a := math.Sin(math.Pi * ph / 1.2)
		bgRect(dst, ix-1+ox, base-21+oy, 3, 2, bgCol(0xff, 0xf0, 0xa0, 255*a))
		bgRect(dst, ix-5+ox, base-23+oy, 11, 6, bgCol(0xff, 0xe0, 0x90, 60*a))
		bgRect(dst, ix-26+ox, base-21+oy, 24, 1, bgCol(0xff, 0xe8, 0xb0, 90*a))
		bgRect(dst, ix+4+ox, base-21+oy, 24, 1, bgCol(0xff, 0xe8, 0xb0, 90*a))
	}
	cruSeaCount += 14
	// the sailing boat: crosses the horizon right to left, slowly (3 px/s), a hull, a lit mainsail and a jib
	loop := float64(screenW) + 60
	bx := math.Round(math.Mod(540+loop-t*3, loop)) - 30
	by := base + math.Round(0.5+0.5*math.Sin(t*1.1+1))
	bgRect(dst, bx-5+ox, by-1+oy, 11, 1, dark)
	bgRect(dst, bx-3+ox, by+oy, 7, 1, dark)
	bgRect(dst, bx+ox, by-10+oy, 1, 9, dark)
	for r := 0.0; r < 8; r++ { // the mainsail, lit by the sun
		bgRect(dst, bx+1+ox, by-9+r+oy, 1+math.Floor(r*0.5), 1, bgCol(0xff, 0xd8, 0xb8, 230))
	}
	for r := 0.0; r < 6; r++ {
		bgRect(dst, bx-1-math.Floor(r*0.5)+ox, by-8+r+oy, 1+math.Floor(r*0.5), 1, bgCol(0xe8, 0xa8, 0xc0, 220))
	}
	cruSeaCount += 20
}
