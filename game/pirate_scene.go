package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The painted picture of the BARCO PIRATA (v1.7.0): a stormy night over the open sea. The sky with storm clouds,
// stars and a full moon; on the horizon a skull island with a palm; the dark sea with the broken path of the moon on
// it; the curved hull of the galleon (higher at the stern and the bow: the castles), its gun ports, wales and the
// lit gallery of the captain's cabin at the stern; the planked decks with the two castle rails and their stairs; the
// beakhead with the figurehead and the bowsprit with a black jib; the gangplank, the dock and a rowboat. Painted once
// (960x540) and drawn by the floors "bay" and "galleon" (draw.go renderBG). What moves (waves, fog, the ghost ship,
// the lightning, the kraken) is drawn every frame by pirate_sea.go / pirate_night.go.
// ---------------------------------------------------------------------------

var (
	pirateSceneBuf *pixBuf
	pirateSceneImg *ebiten.Image
)

func phHash(a, b int) int {
	h := uint32(a)*374761393 + uint32(b)*668265263 + 0x9e3779b9
	h = (h ^ (h >> 13)) * 1274126177
	return int((h ^ (h >> 16)) & 0x7fffffff)
}

// the palette of the night: cold blues for the sky and the sea, the wood kept readable, the warmth only in the lamps
var (
	pirSkyTop   = rgb(0x05070f)
	pirSkyHor   = rgb(0x1e2846)
	pirSeaHor   = rgb(0x1c2a4a) // the sea at the horizon
	pirSeaDeep  = rgb(0x0a1426) // in front, deep water
	pirMoon     = rgb(0xeef0f6)
	pirMoonX    = 704.0
	pirMoonY    = 30.0
	pirMoonR    = 15.0
	pirPlankA   = rgb(0x6e5a4a)
	pirPlankB   = rgb(0x665444)
	pirSeam     = rgb(0x30241e)
	pirCastle   = rgb(0x7c6452)
	pirCastleB  = rgb(0x745e4c)
	pirHullC    = rgb(0x3e2a22)
	pirHullD    = rgb(0x22160f)
	pirHullL    = rgb(0x56392a)
	pirRailC    = rgb(0x86684e)
	pirDockA    = rgb(0x6c6458)
	pirDockB    = rgb(0x625a50)
	pirGoldTrim = rgb(0xb48a3a)
)

// pirLanterns: the lanterns of the layout (pirate.go places them at these spots): the deck around each one is
// painted with its warm pool of light.
var pirLanterns = []Vec{{150, 186}, {112, 340}, {300, 166}, {690, 168}, {812, 238}, {634, 474}}

// blend paints c over the pixel at (x,y) with opacity a (0..1).
func pirBlend(b *pixBuf, x, y int, c color.RGBA, a float64) {
	if a <= 0 {
		return
	}
	b.set(x, y, mixc(b.get(x, y), c, math.Min(1, a)))
}

// pirateScene paints the whole picture once (960x540).
func pirateScene() *pixBuf {
	if pirateSceneBuf != nil {
		return pirateSceneBuf
	}
	b := newPix(960, 540)
	for y := 0; y < 540; y++ {
		for x := 0; x < 960; x++ {
			if float64(y) < pirHor {
				b.set(x, y, pirateSkyAt(x, y))
			} else {
				b.set(x, y, pirateSeaAt(x, y))
			}
		}
	}
	pirateClouds(b)
	pirateMoonArt(b)
	pirateSkullIsle(b, 300, int(pirHor)+34)
	pirateHull(b)
	pirateDecks(b)
	pirateDockArt(b)
	pirateBeak(b)
	pirateRowboat(b, 236, 474)
	for _, l := range pirLanterns { // the warm pools of the lanterns on the planks
		for y := int(l.Y) - 30; y <= int(l.Y)+30; y++ {
			for x := int(l.X) - 40; x <= int(l.X)+40; x++ {
				dx, dy := (float64(x)-l.X)/40, (float64(y)-l.Y)/30
				if r := dx*dx + dy*dy; r < 1 && pirateShape(float64(x), float64(y), 0) {
					pirBlend(b, x, y, rgb(0xc08050), 0.22*(1-r))
				}
			}
		}
	}
	pirateSceneBuf = b
	return b
}

// pirateSkyAt: the night sky: a gradient to the horizon and the stars.
func pirateSkyAt(x, y int) color.RGBA {
	t := float64(y) / pirHor
	c := mixc(pirSkyTop, pirSkyHor, t*t)
	if h := phHash(x, y*7+3); h%173 == 0 && y < int(pirHor)-12 {
		c = mixc(c, rgb(0xd8dcf0), 0.5+float64(h%5)*0.1)
	}
	return c
}

// pirateSeaAt: the colour of the open water at (x,y): a gradient from the horizon to the deep front, the broken path
// of the moon under it, ripples and swells, the shadow of the ship and the foam along its waterline.
func pirateSeaAt(x, y int) color.RGBA {
	t := math.Pow(clampF((float64(y)-pirHor)/320, 0, 1), 0.7)
	c := mixc(pirSeaHor, pirSeaDeep, t)
	// the path of the moon: broken streaks that widen towards the front, until the ship hides it
	if y < 150 {
		k := float64(y) - pirHor
		w := 10 + k*0.5
		if dx := math.Abs(float64(x) - pirMoonX); dx < w && (y/2)%3 != 0 && phHash(x/5, y/2)%5 < 3 {
			c = mixc(c, rgb(0xc8d4ec), 0.6*(1-dx/w)*(1-k/90))
		}
	}
	// a line of foam where the sky meets the sea
	if y == int(pirHor) {
		c = mixc(c, rgb(0x3a4a70), 0.6)
	}
	// ripples: short light and dark dashes; long, slow swells
	if y%4 == 0 {
		h := phHash(x/9, y)
		if h%7 == 0 {
			c = mixc(c, rgb(0x6878a8), 0.35*(1-t*0.5))
		} else if h%7 == 1 {
			c = shade(c, 0.82)
		}
	}
	if s := math.Sin(float64(x)*0.03 + float64(y)*0.35); s > 0.93 {
		c = shade(c, 1.12)
	}
	// the shadow of the hull on the water (south and east of the ship)
	fx, fy := float64(x), float64(y)
	if pirateDeck(fx-6, fy-pirateDepth(fx)-8, 2) && !pirateDeck(fx, fy, 2) {
		c = shade(c, 0.72)
	}
	return c
}

// pirateDepth: how much of the hull side is seen below the south rail at x: higher at the stern (the quarterdeck and
// the cabin) and at the bow (the forecastle), the sheer of a galleon.
func pirateDepth(x float64) float64 {
	stern := clampF((pirQD+40-x)/(pirQD+40-pirX0), 0, 1)
	bow := clampF((x-(pirFC-40))/(pirTip-(pirFC-40)), 0, 1)
	return 30 + 18*math.Pow(stern, 1.2) + 12*bow
}

// pirateClouds: dark storm clouds on the left of the sky, their edges lit by the moon.
func pirateClouds(b *pixBuf) {
	blobs := [][4]float64{{40, 14, 70, 14}, {130, 22, 80, 12}, {220, 10, 60, 10}, {300, 30, 70, 9}, {90, 40, 60, 8},
		{430, 16, 50, 8}, {880, 18, 60, 9}, {940, 34, 40, 7}}
	for _, bl := range blobs {
		cx, cy, rx, ry := bl[0], bl[1], bl[2], bl[3]
		for y := int(cy - ry); y <= int(cy+ry); y++ {
			for x := int(cx - rx); x <= int(cx+rx); x++ {
				dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
				r := dx*dx + dy*dy + 0.15*math.Sin(float64(x)*0.2)
				if r < 1 && y >= 0 && y < int(pirHor)-2 {
					c := rgb(0x141a2a)
					if dy < -0.55 && r > 0.6 {
						c = rgb(0x3a4462) // the lit upper edge
					}
					pirBlend(b, x, y, c, 0.85)
				}
			}
		}
	}
}

// pirateMoonArt: the full moon with its halo and craters.
func pirateMoonArt(b *pixBuf) {
	for y := int(pirMoonY - 3*pirMoonR); y <= int(pirMoonY+3*pirMoonR); y++ {
		for x := int(pirMoonX - 3*pirMoonR); x <= int(pirMoonX+3*pirMoonR); x++ {
			d := math.Hypot(float64(x)+0.5-pirMoonX, float64(y)+0.5-pirMoonY) / pirMoonR
			switch {
			case d <= 1:
				c := pirMoon
				if phHash(x/3, y/3)%7 == 0 || math.Hypot(float64(x)-pirMoonX+5, float64(y)-pirMoonY+3) < 4 {
					c = rgb(0xc4cad8) // the craters
				}
				if float64(x) > pirMoonX+pirMoonR*0.55 {
					c = shade(c, 0.9)
				}
				b.set(x, y, c)
			case d < 3 && y < int(pirHor):
				pirBlend(b, x, y, rgb(0x8090b8), 0.32*(1-(d-1)/2))
			}
		}
	}
}

// pirateSkullIsle: an island of rock on the horizon whose face is a skull (eyes, nose, teeth), with a leaning palm
// and its dark reflection. (cx, base): the middle of its foot on the water.
func pirateSkullIsle(b *pixBuf, cx, base int) {
	rock, rockL, rockD := rgb(0x2c3040), rgb(0x48506a), rgb(0x161822)
	// the reflection first
	for y := base; y < base+10; y++ {
		w := 70 - (y-base)*4
		for x := cx - w; x <= cx+w; x++ {
			if (y+x/3)%2 == 0 {
				pirBlend(b, x, y, rgb(0x0a0e18), 0.55)
			}
		}
	}
	// the rock: a dome with a lumpy outline, darker on the right
	for y := base - 52; y < base; y++ {
		k := float64(base-y) / 52
		w := 66 * math.Sqrt(math.Max(0, 1-k*k*k))
		w += 3 * math.Sin(float64(y)*0.7)
		for x := cx - int(w); x <= cx+int(w); x++ {
			c := rock
			switch {
			case float64(x-cx) < -w*0.55:
				c = rockL
			case float64(x-cx) > w*0.5:
				c = rockD
			}
			if phHash(x/2, y/2)%13 == 0 {
				c = shade(c, 0.85)
			}
			b.set(x, y, c)
		}
	}
	// the skull face: two eye caves, a nose, the teeth
	eye := rgb(0x05060a)
	for _, ex := range []float64{float64(cx) - 18, float64(cx) + 16} {
		b.ellipse(ex, float64(base-30), 10, 8, eye)
		b.ellipse(ex-2, float64(base-32), 3, 2, rgb(0x1c2030))
	}
	for i := 0; i < 7; i++ { // the nose: a triangle
		b.rect(cx-i/2-1, base-24+i, i+2, 1, eye)
	}
	b.rect(cx-24, base-12, 48, 7, eye) // the mouth and the teeth
	for x := cx - 22; x < cx+22; x += 6 {
		b.rect(x, base-12, 4, 4, rgb(0x9aa0b4))
		b.rect(x, base-8, 4, 2, rgb(0x6a7088))
	}
	// the surf at its foot
	for x := cx - 72; x <= cx+72; x += 2 {
		if phHash(x, base)%3 != 0 {
			b.set(x, base, rgb(0x8a96b8))
		}
	}
	// the palm on the top, leaning to the right, its fronds against the sky
	trunk := rgb(0x1a1612)
	tx, ty := cx+30, base-40
	for i := 0; i < 26; i++ {
		x := tx + i*i/40
		b.rect(x, ty-i, 3, 1, trunk)
	}
	top := Vec{float64(tx + 16), float64(ty - 26)}
	for _, a := range []float64{-2.7, -2.1, -1.2, -0.5, 0.1, 0.6} {
		for r := 0.0; r < 16; r++ {
			x := int(top.X + math.Cos(a)*r)
			y := int(top.Y + math.Sin(a)*r + r*r/40)
			b.rect(x, y, 2, 1, rgb(0x10140e))
		}
	}
}

// pirateHull: the bulwarks all round the deck and, on the south side, the curved side of the hull: strakes, two wales,
// a row of gun ports with their muzzles, the dark waterline and the foam; higher at the castles (pirateDepth). At the
// stern: the gold-trimmed gallery of the captain's cabin with its lit windows and the two big stern lanterns.
func pirateHull(b *pixBuf) {
	for x := int(pirX0) - 8; x <= int(pirTip)+2; x++ {
		fx := float64(x) + 0.5
		hx := clampF(fx, pirX0, pirTip)
		h := pirateHalf(hx)
		yn, ys := pirateMid-h, pirateMid+h
		castle := fx < pirQD+pirRail || fx > pirFC
		// the north bulwark: we see its inner face over the deck edge (taller at the castles)
		bw := 6.0
		if castle {
			bw = 10
		}
		for y := int(yn - bw - 2); y < int(yn); y++ {
			c := rgb(0x4e3628)
			switch {
			case float64(y) < yn-bw: // the cap rail
				c = pirRailC
			case x%14 == 0:
				c = pirHullD // the stanchions
			}
			b.set(x, y, c)
		}
		// the south side: the cap rail, then the hull down to the water
		dp := pirateDepth(fx)
		for y := int(ys); y < int(ys+dp); y++ {
			k := float64(y) - ys
			c := pirHullC
			switch {
			case k < 2:
				c = pirRailC
			case k < 5:
				c = pirHullL
			case k > dp-4:
				c = rgb(0x141018) // the dark band on the waterline
			case int(k)%5 == 0:
				c = pirHullD // the seams of the strakes
			case k >= 9 && k < 11, k >= dp-12 && k < dp-10:
				c = rgb(0x18100c) // the black wales
			}
			if castle && k >= 5 && k < dp-4 && (int(k)+x/3)%9 == 4 {
				c = shade(c, 1.12) // the carved planks of the castles
			}
			b.set(x, y, c)
		}
		// the foam along the waterline
		for y := int(ys + dp); y < int(ys+dp)+2; y++ {
			if phHash(x, y)%3 != 0 {
				pirBlend(b, x, y, rgb(0xb8c4e0), 0.6)
			}
		}
	}
	// the gun ports along the waist (both rows of the lower deck), with their muzzles; not at the gangplank
	for x := 288; x < 700; x += 36 {
		if x > 448 && x < 512 {
			continue
		}
		ys := pirateMid + pirateHalf(float64(x))
		y := int(ys) + 13
		b.rect(x-1, y-1, 11, 9, rgb(0x6a1a18)) // the red lining
		b.rect(x, y, 9, 7, rgb(0x0a0608))
		b.ellipse(float64(x)+4.5, float64(y)+4, 2.6, 2.4, rgb(0x2a2a32))
		b.ellipse(float64(x)+4.5, float64(y)+4, 1.2, 1.1, rgb(0x050506))
	}
	// on the north side the muzzles of the lower guns poke out over the water
	for x := 300; x < 700; x += 48 {
		yn := pirateMid - pirateHalf(float64(x))
		b.rect(x, int(yn)-16, 4, 5, rgb(0x2a2a32))
		b.rect(x, int(yn)-16, 4, 1, rgb(0x5a5a66))
	}
	// the stern gallery: windows of the captain's cabin, warm and lit, in a gold frame
	ys := pirateMid + pirateHalf(pirX0)
	gy := int(ys) + 8
	b.rect(int(pirX0)-2, gy-2, 92, 22, pirGoldTrim)
	b.rect(int(pirX0)-1, gy-1, 90, 20, rgb(0x2a1a14))
	for i := 0; i < 6; i++ {
		x := int(pirX0) + 2 + i*15
		b.rect(x, gy+2, 11, 13, rgb(0x120a08))
		b.rect(x+1, gy+3, 9, 11, rgb(0xd09a58))
		b.rect(x+1, gy+8, 9, 1, rgb(0x2a1a14))
		b.rect(x+5, gy+3, 1, 11, rgb(0x2a1a14))
		b.rect(x+1, gy+3, 9, 2, rgb(0xf0c880))
	}
	for x := int(pirX0) - 2; x < int(pirX0)+90; x += 4 { // the carved scroll under the gallery
		b.set(x, gy+21, pirGoldTrim)
		b.set(x+1, gy+22, shade(pirGoldTrim, 0.7))
	}
	// the transom: the flat stern seen edge on, gold trim, and the two big stern lanterns on their brackets
	for y := int(pirateMid - pirateHalf(pirX0) - 10); y < int(ys+pirateDepth(pirX0)); y++ {
		b.rect(int(pirX0)-8, y, 6, 1, pirHullD)
		b.set(int(pirX0)-3, y, pirGoldTrim)
	}
	for _, ly := range []float64{pirateMid - pirateHalf(pirX0) - 8, ys + 2} {
		x, y := int(pirX0)-18, int(ly)-14
		b.rect(x+6, y+12, 12, 2, pirHullD) // the bracket
		b.rect(x, y, 10, 14, pirGoldTrim)
		b.rect(x+2, y+2, 6, 10, rgb(0xf8d088))
		b.rect(x+3, y+3, 4, 8, rgb(0xfff0c0))
		b.rect(x+3, y-3, 4, 3, pirGoldTrim)
		for yy := y - 14; yy < y+28; yy++ { // its glow
			for xx := x - 16; xx < x+26; xx++ {
				d := math.Hypot(float64(xx-x-5), float64(yy-y-7)) / 20
				if d < 1 && !(xx >= x && xx < x+10 && yy >= y-3 && yy < y+14) {
					pirBlend(b, xx, yy, rgb(0xe0a060), 0.28*(1-d))
				}
			}
		}
	}
	// the anchor hanging by the bow, on its chain
	ax := 780
	ay := int(pirateMid+pirateHalf(float64(ax))) + 8
	for y := ay; y < ay+18; y += 2 {
		b.set(ax, y, rgb(0x6a6a74))
	}
	anchorArt(b, ax-8, ay+16, rgb(0x3a3a44), rgb(0x6a6a78))
}

// anchorArt paints a 17x16 anchor with its top-left at (x,y).
func anchorArt(b *pixBuf, x, y int, body, light color.RGBA) {
	b.rect(x+6, y, 5, 3, body) // the ring
	b.set(x+8, y+1, rgb(0x1a1418))
	b.rect(x+7, y+3, 3, 11, body) // the shank
	b.rect(x+3, y+4, 11, 2, body) // the stock
	b.rect(x+7, y+3, 1, 10, light)
	for i := 0; i < 6; i++ { // the arms
		b.rect(x+7-i, y+13-i/2, 2, 2, body)
		b.rect(x+8+i, y+13-i/2, 2, 2, body)
	}
	b.rect(x, y+9, 3, 3, body) // the flukes
	b.rect(x+14, y+9, 3, 3, body)
}

// pirateDecks: the planks along the ship (cut by the curve of the hull), darker waterways along the sides, the two
// raised castles with their rails and stairs, and the shadow they throw on the waist.
func pirateDecks(b *pixBuf) {
	for y := int(pirTop); y <= int(pirBot); y++ {
		for x := int(pirX0); x <= int(pirTip); x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if !pirateDeck(fx, fy, 0) {
				continue
			}
			castle := fx < pirQD || fx >= pirFC+pirRail
			row := (y - int(pirTop)) / 6
			a, bb := pirPlankA, pirPlankB
			if castle {
				a, bb = pirCastle, pirCastleB
			}
			cc := a
			if row%2 == 1 {
				cc = bb
			}
			if (y-int(pirTop))%6 == 5 {
				cc = pirSeam // the seam between two planks
			} else if (x+row*37)%86 == 0 {
				cc = pirSeam // the butt joint of a plank
			} else if (x+row*37)%86 == 3 && (y-int(pirTop))%6 == 2 {
				cc = rgb(0x8a7a6a) // the nails
			} else if phHash(x/3, y)%23 == 0 {
				cc = shade(cc, 0.9) // the grain
			}
			// the waterway: a darker margin plank following the curve of the hull
			if !pirateDeck(fx, fy, -5) {
				cc = shade(cc, 0.78)
			}
			// the castles throw a shadow on the main deck
			if !castle && ((fx >= pirQD+pirRail && fx < pirQD+pirRail+6) || (fx < pirFC && fx >= pirFC-3)) {
				cc = shade(cc, 0.74)
			}
			b.set(x, y, cc)
		}
	}
	// the rails of the castles: turned balusters under a cap rail, open at the stairs; only inside the hull
	rail := func(x int, gaps [2][2]float64) {
		h := pirateHalf(float64(x) + 4)
		for y := int(pirateMid - h); y < int(pirateMid+h); y++ {
			open := false
			for _, gp := range gaps {
				if float64(y) >= gp[0] && float64(y) < gp[1] {
					open = true
				}
			}
			if open {
				// the steps: light treads and dark risers going down towards the main deck
				for i := 0; i < int(pirRail); i++ {
					cc := pirCastle
					if i%3 == 2 {
						cc = pirSeam
					}
					b.set(x+i, y, cc)
				}
				continue
			}
			b.set(x, y, pirHullD)
			b.rect(x+1, y, 5, 1, pirRailC)
			b.set(x+1, y, shade(pirRailC, 1.15))
			b.set(x+6, y, pirHullC)
			b.set(x+7, y, shade(pirPlankB, 0.7))
			if (y-int(pirTop))%24 < 3 {
				b.rect(x, y, 7, 1, shade(pirRailC, 0.85)) // a post under the rail
			}
		}
		for _, gp := range gaps { // the newel posts beside every opening, with a gold knob
			for _, yy := range []int{int(gp[0]) - 3, int(gp[1])} {
				b.rect(x-1, yy, int(pirRail)+2, 3, pirRailC)
				b.rect(x-1, yy+2, int(pirRail)+2, 1, pirHullD)
				b.rect(x+3, yy, 2, 1, pirGoldTrim)
			}
		}
	}
	rail(int(pirQD), pirQDStairs)
	rail(int(pirFC), pirFCStairs)
}

// pirateDockArt: the gangplank (with its cleats and side ropes) and the little dock on its piles.
func pirateDockArt(b *pixBuf) {
	p := pirPlank
	for y := int(p.Y); y < int(p.Y+p.H); y++ {
		for x := int(p.X); x < int(p.X+p.W); x++ {
			cc := pirDockA
			if (x-int(p.X))%8 == 7 {
				cc = pirSeam
			}
			if (y-int(p.Y))%8 == 0 {
				cc = rgb(0x4a382c) // the cleats
			}
			b.set(x, y, cc)
		}
	}
	for y := int(p.Y) - 4; y < int(p.Y+p.H); y++ { // the hand ropes on both sides
		sag := int(2 * math.Sin(math.Pi*float64(y-int(p.Y)+4)/(p.H+4)))
		b.set(int(p.X)-2-sag, y, rgb(0xb8a080))
		b.set(int(p.X+p.W)+1+sag, y, rgb(0xb8a080))
	}
	d := pirDock
	for y := int(d.Y); y < int(d.Y+d.H); y++ {
		for x := int(d.X); x < int(d.X+d.W); x++ {
			cc := pirDockA
			if ((x-int(d.X))/7)%2 == 1 {
				cc = pirDockB
			}
			if (x-int(d.X))%7 == 6 {
				cc = rgb(0x3a3028) // the gaps between the boards
			} else if phHash(x, y/3)%31 == 0 {
				cc = shade(cc, 0.88)
			}
			b.set(x, y, cc)
		}
	}
	b.rect(int(d.X), int(d.Y+d.H), int(d.W), 3, rgb(0x3a3028)) // the edge of the boards seen from the south
	for x := int(d.X); x <= int(d.X+d.W)-6; x += 52 {          // the piles and their ripples
		b.rect(x, int(d.Y+d.H), 6, 7, rgb(0x4a3a2e))
		b.rect(x, int(d.Y+d.H)+7, 6, 1, rgb(0x8a96b8))
		b.rect(x-2, int(d.Y+d.H)+9, 10, 1, rgba(0x8a96b8, 140))
	}
	// a bollard at each end with a mooring rope
	for _, x := range []int{int(d.X) + 4, int(d.X+d.W) - 10} {
		b.rect(x, int(d.Y)+4, 6, 6, rgb(0x2a2a30))
		b.rect(x+1, int(d.Y)+4, 4, 1, rgb(0x6a6a74))
	}
}

// pirateBeak: past the stem, the beakhead with the figurehead (a mermaid with a skull at her breast, carved and gilt),
// and the bowsprit going up to the right with its stays and a black jib.
func pirateBeak(b *pixBuf) {
	tx, ty := int(pirTip), int(pirateMid)
	// the beakhead: a short pointed platform of dark wood
	for i := 0; i < 22; i++ {
		h := 6 - i/4
		b.rect(tx-4+i, ty-h, 1, 2*h, pirHullC)
		b.set(tx-4+i, ty-h, pirRailC)
	}
	// the figurehead under it: a gilt mermaid leaning out
	gold, goldD := pirGoldTrim, shade(pirGoldTrim, 0.65)
	b.ellipse(float64(tx)+20, float64(ty)+4, 4, 3, gold) // the head
	b.rect(tx+10, ty+5, 10, 5, gold)                     // the body
	b.rect(tx+10, ty+9, 10, 1, goldD)
	for i := 0; i < 8; i++ { // the tail curling under
		b.rect(tx+4+i, ty+10+i/3, 2, 2, goldD)
	}
	b.rect(tx+19, ty+1, 4, 2, rgb(0x5a3a1a)) // the hair
	// the bowsprit
	x0, y0 := tx+8, ty-4
	for i := 0; i < 66; i++ {
		x, y := x0+i, y0-i/2
		b.rect(x, y, 1, 3, rgb(0x4a3020))
		b.set(x, y, rgb(0x7a5638))
	}
	for i := 0; i < 60; i += 2 { // the stays down to the bow
		b.set(x0+60-i, y0-26+i*20/60+6, rgb(0x241a14))
	}
	// the black jib, set below the spar
	for i := 0; i < 34; i++ {
		top := y0 - (14+i)/2 + 2
		h := 3 + i/3
		for y := top; y < top+h; y++ {
			c := rgb(0x16141a)
			if y == top || i == 33 {
				c = rgb(0x2e2a34)
			}
			b.set(x0+14+i, y, c)
		}
	}
}

// pirateRowboat: a small boat moored by the dock (at its centre x,y), oars shipped.
func pirateRowboat(b *pixBuf, x, y int) {
	for i := -18; i <= 18; i++ {
		h := int(6 * math.Sqrt(1-float64(i*i)/(19*19)))
		b.rect(x+i, y-h, 1, 2*h, rgb(0x4a3020))
		if h > 2 {
			b.rect(x+i, y-h+2, 1, 2*h-4, rgb(0x76583e))
		}
	}
	for _, dx := range []int{-8, 0, 8} {
		b.rect(x+dx, y-4, 2, 8, rgb(0x4a3020)) // the thwarts
	}
	b.rect(x-14, y-1, 28, 1, rgb(0xb8a080)) // the oars
	b.rect(x-20, y+7, 40, 1, rgba(0x8a96b8, 120))
	for i := 0; i < 20; i++ { // the painter to the dock
		b.set(x+18+i*4/2, y-i/4, rgb(0xb8a080))
	}
}

// drawPirateFloor paints the part r of the picture (the floors "bay" and "galleon", draw.go renderBG).
func drawPirateFloor(bg *ebiten.Image, r Rect) {
	if pirateSceneImg == nil {
		pirateSceneImg = pirateScene().img()
	}
	x0, y0 := int(math.Max(0, r.X)), int(math.Max(0, r.Y))
	x1, y1 := int(math.Min(960, r.X+r.W)), int(math.Min(540, r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	sub := pirateSceneImg.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x0), float64(y0))
	bg.DrawImage(sub, op)
}
