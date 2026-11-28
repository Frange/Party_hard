package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The look of the room of the menu (v1.9.1), by mode: normal = a rainy night, bronze = the city at night, silver = a
// purple dawn, gold = a warm sunset with red curtains. Pictures on the wall, a shelf with the TV and the console, a bookcase,
// a radiator, a rug, a plant, lamps with a warm halo, dust in the light. Everything is drawn behind the bed and the text of
// the menu, and in the places the lists, the case, the Murrey icon and the version lines leave free (bedDecorBoxes, which
// the geometry test checks against those reserved places). The intro uses it too (v1.9.2); the endings keep the old room.
// ---------------------------------------------------------------------------

// bedRich: the room is drawn with the new decor (the menus AND the intro; not the endings, the interludes nor the quiet scenes).
func (g *Game) bedRich() bool {
	return g.end == nil && g.inter == nil && !g.bedQuiet && !g.bedWindowParty && g.as != nil
}

type decorBox struct {
	name       string
	x, y, w, h float64
}

// the places of the decor (screen px, 960x540)
var (
	decPosterL   = decorBox{"cuadro izq", 270, 40, 54, 70}
	decPosterR   = decorBox{"cuadro der", 716, 24, 54, 70} // as small as the left one: COMPLETADO (completion.go) starts 16 px to its right
	decShelf     = decorBox{"estante", 736, 230, 196, 4}
	decConsole   = decorBox{"consola", 742, 212, 40, 18}
	decPad       = decorBox{"mando", 788, 218, 22, 12}
	decTV        = decorBox{"tele", 820, 202, 48, 28}
	decLamp      = decorBox{"lampara", 886, 202, 26, 28}
	decBookcase  = decorBox{"libreria", 836, 250, 96, 56} // 52 of body + 4 of feet: it stands on the floor (its feet at y 306)
	decRadiator  = decorBox{"radiador", 256, 258, 60, 34}
	decPlant     = decorBox{"planta", 20, 404, 64, 92}
	decRug       = decorBox{"alfombra", 400, 466, 160, 56}
	decCage      = decorBox{"jaula", 286, 118, 36, 66}
	decPendant   = decorBox{"lampara colgante", 504, 0, 28, 18}
	decWindowBox = decorBox{"ventana", 340, 22, 356, 190}
)

// bedDecorBoxes: what the decor occupies, with one player or with two (two: the second bed is on the right, the first
// headboard on the left: no radiator, no bookcase) and with the beds slid down by shiftY (the rug leaves then).
func bedDecorBoxes(two bool, shiftY float64) []decorBox {
	l := []decorBox{decPosterL, decPosterR, decShelf, decConsole, decPad, decTV, decLamp, decPlant, decCage, decPendant}
	if !two {
		l = append(l, decBookcase, decRadiator)
	}
	if shiftY < 10 {
		l = append(l, decRug)
	}
	return l
}

// the palette of every mode of the room
type roomPal struct {
	wall, floor, skyTop, skyBot, curtain, curtainHi uint32
}

func roomPalOf(tier int) roomPal {
	switch tier {
	case tierBronze:
		return roomPal{0x1a2430, 0x0e1620, 0x081430, 0x1a3866, 0x2a3a30, 0x4a5a48}
	case tierSilver:
		return roomPal{0x241f3a, 0x14101e, 0x2a2058, 0xc890b0, 0x4a3a78, 0x7a6aa8}
	case tierGold:
		return roomPal{0x3a2c10, 0x241a08, 0x40163a, 0xf0a040, 0x9a1c1c, 0xd24a3a}
	}
	return roomPal{0x16202c, 0x0d1420, 0x1e2a3c, 0x10182a, 0x2e1c3a, 0x4a3060}
}

// bedWall paints the wall (a faint pattern) and the floor (boards), with the skirting board.
func (g *Game) bedWall(dst *ebiten.Image, tier int, pal roomPal) {
	wall, floor := rgb(pal.wall), rgb(pal.floor)
	fillRect(dst, 0, 0, screenW, 300, wall)
	for y := 0.0; y < 300; y += 3 {
		if int(y/3)%4 == 0 {
			fillRect(dst, 0, y, screenW, 1, shade(wall, 0.92))
		}
	}
	for x := 8.0; x < screenW; x += 32 { // a wallpaper of little diamonds
		for y := 10.0; y < 288; y += 32 {
			o := 0.0
			if int(y/32)%2 == 1 {
				o = 16
			}
			fillRect(dst, x+o, y, 2, 2, shade(wall, 1.12))
		}
	}
	fillRect(dst, 0, 288, screenW, 10, shade(wall, 1.2)) // the skirting board
	fillRect(dst, 0, 288, screenW, 1, shade(wall, 1.5))
	fillRect(dst, 0, 298, screenW, 3, rgb(0x080c14))
	fillRect(dst, 0, 300, screenW, screenH-300, floor)
	for x := 0.0; x < screenW; x += 40 {
		fillRect(dst, x, 301, 1, screenH-301, shade(floor, 0.8))
	}
	for y := 340.0; y < screenH; y += 46 { // the boards' butt joints
		for x := 20.0; x < screenW; x += 80 {
			fillRect(dst, x+math.Mod(y, 40), y, 1, 6, shade(floor, 0.8))
		}
	}
}

// bedSkyBack paints the sky of the window (the glass is gx,gy,gw,gh) for the mode and what is in it, behind the house.
func (g *Game) bedSkyBack(dst *ebiten.Image, tier int, t float64, gx, gy, gw, gh float64) {
	pal := roomPalOf(tier)
	for y := 0.0; y < gh; y += 2 {
		fillRect(dst, gx, gy+y, gw, 2, mixc(rgb(pal.skyTop), rgb(pal.skyBot), math.Pow(y/gh, 1.1)))
	}
	star := func(i int, a uint8) {
		sx := gx + 6 + float64(bedHash(7, i, 1)%uint32(gw-12))
		sy := gy + 4 + float64(bedHash(7, i, 2)%46)
		tw := 0.5 + 0.5*math.Sin(t*1.7+float64(i)*2.3)
		fillRect(dst, sx, sy, 2, 2, rgba(0xf4f0ff, uint8(float64(a)*(0.4+0.6*tw))))
	}
	moon := func(x, y float64, c uint32, sky uint32) {
		filledEllipse(dst, x, y, 9, 9, rgb(c))
		filledEllipse(dst, x-4, y-3, 8, 8, rgb(sky))
	}
	skyline := func(base float64, col uint32, seed uint32, lights bool, rise float64) {
		x := gx
		i := 0
		for x < gx+gw {
			w := 14 + float64(bedHash(seed, i, 3)%22)
			h := 14 + float64(bedHash(seed, i, 4)%uint32(30*rise+8))
			if x+w > gx+gw {
				w = gx + gw - x
			}
			fillRect(dst, x, base-h, w, h, rgb(col))
			if lights {
				for wy := base - h + 4; wy < base-4; wy += 6 {
					for wx := x + 3; wx < x+w-3; wx += 6 {
						k := int(wx)*7 + int(wy)*13
						on := bedHash(seed, k, int(t*0.25)+k%3)%5 < 2
						if on {
							fillRect(dst, wx, wy, 2, 3, rgba(0xf8d870, 220))
						}
					}
				}
			}
			if h > 36 && bedHash(seed, i, 9)%3 == 0 { // an antenna with a red light
				fillRect(dst, x+w/2, base-h-8, 1, 8, rgb(0x14182a))
				if int(t*1.4)%2 == 0 {
					fillRect(dst, x+w/2-1, base-h-10, 3, 3, rgb(0xe83030))
				}
			}
			x += w + 2
			i++
		}
	}
	switch tier {
	case tierBronze: // the city at night: stars, the moon, high buildings with lights that go on and off
		for i := 0; i < 22; i++ {
			star(i, 230)
		}
		moon(gx+60, gy+30, 0xe8e6d4, pal.skyTop+0x0a0818)
		skyline(gy+gh-70, 0x0a1224, 21, true, 1.2)
	case tierSilver: // dawn: pink horizon, the last stars, a pale sun, thin clouds, two birds
		for i := 0; i < 8; i++ {
			star(i, 120)
		}
		filledEllipse(dst, gx+gw-90, gy+86, 22, 22, rgba(0xffd8c0, 70))
		filledEllipse(dst, gx+gw-90, gy+86, 14, 14, rgb(0xffe8d0))
		for k := 0; k < 3; k++ {
			cx := gx + math.Mod(float64(k)*140+t*3, gw+80) - 40
			fillRect(dst, cx, gy+52+float64(k)*10, 70, 3, rgba(0xf0b0c8, 150))
			fillRect(dst, cx+14, gy+49+float64(k)*10, 40, 3, rgba(0xf8c8d8, 120))
		}
		for k := 0; k < 2; k++ {
			bx := gx + math.Mod(t*18+float64(k)*90, gw+40) - 20
			by := gy + 40 + float64(k)*18 + math.Sin(t*2+float64(k))*3
			up := int(t*6+float64(k))%2 == 0
			if up {
				fillRect(dst, bx-4, by-2, 4, 2, rgb(0x2a1a3a))
				fillRect(dst, bx, by-2, 4, 2, rgb(0x2a1a3a))
			} else {
				fillRect(dst, bx-4, by, 4, 2, rgb(0x2a1a3a))
				fillRect(dst, bx, by, 4, 2, rgb(0x2a1a3a))
			}
		}
		skyline(gy+gh-64, 0x3a2a58, 33, false, 0.8)
	case tierGold: // sunset: a big low sun, orange clouds, black skyline
		filledEllipse(dst, gx+gw*0.52, gy+84, 56, 56, rgba(0xff9020, 50))
		filledEllipse(dst, gx+gw*0.52, gy+84, 34, 34, rgba(0xffb030, 120))
		filledEllipse(dst, gx+gw*0.52, gy+84, 22, 22, rgb(0xffe070))
		for k := 0; k < 3; k++ {
			cx := gx + math.Mod(float64(k)*130+t*2.5, gw+100) - 50
			fillRect(dst, cx, gy+38+float64(k)*14, 80, 4, rgba(0xff7a30, 170))
			fillRect(dst, cx+10, gy+34+float64(k)*14, 50, 4, rgba(0xffa040, 150))
		}
		skyline(gy+gh-64, 0x1a0a14, 45, false, 0.9)
	default: // rainy night: a veiled moon, clouds that drift, a far city with a few lights
		moon(gx+60, gy+30, 0xd8d6c8, 0x1e2a3c)
		skyline(gy+gh-70, 0x0c1424, 11, true, 0.7)
		for k := 0; k < 3; k++ { // dark clouds drifting
			cx := gx + math.Mod(float64(k)*150+t*4, gw+120) - 60
			cy := gy + 22 + float64(k)*14
			filledEllipse(dst, cx, cy, 44, 10, rgba(0x2a3448, 235))
			filledEllipse(dst, cx-20, cy-6, 24, 9, rgba(0x323c52, 235))
			filledEllipse(dst, cx+22, cy-5, 22, 8, rgba(0x323c52, 235))
		}
	}
}

// bedWindowFront paints what is on the glass: the rain and its drops (normal), a gleam, a roller blind
func (g *Game) bedWindowFront(dst *ebiten.Image, tier int, t float64, gx, gy, gw, gh float64) {
	if tier == tierNormal {
		for i := 0; i < 34; i++ {
			sx := gx + float64(bedHash(3, i, 1)%uint32(gw))
			sp := 150 + float64(bedHash(3, i, 2)%90)
			sy := gy + math.Mod(float64(bedHash(3, i, 3)%uint32(gh))+t*sp, gh)
			fillRect(dst, sx, sy, 1, 6, rgba(0xa8c0e0, 90))
			fillRect(dst, sx-1, sy+6, 1, 2, rgba(0xa8c0e0, 60))
		}
		for i := 0; i < 5; i++ { // drops that slide down the glass
			sx := gx + 20 + float64(bedHash(5, i, 1)%uint32(gw-40))
			sy := gy + math.Mod(float64(bedHash(5, i, 2)%uint32(gh))+t*(9+float64(i)*3), gh)
			fillRect(dst, sx, sy, 3, 4, rgba(0xc8d8f0, 120))
			fillRect(dst, sx+1, sy-3, 1, 3, rgba(0xc8d8f0, 70))
		}
	}
	if gagNowID >= 0 {
		g.drawGagWindow(dst, gagNowID, gagNowU, t, true)
	}
	fillRect(dst, gx+14, gy+10, 3, gh-30, rgba(0xffffff, 8)) // the gleam on the glass
	fillRect(dst, gx+22, gy+10, 1, gh-30, rgba(0xffffff, 8))
	if tier == tierSilver { // the blind is half rolled up
		for k := 0; k < 4; k++ {
			fillRect(dst, gx, gy+float64(k)*4, gw, 3, rgb(0xb0a0c8))
			fillRect(dst, gx, gy+float64(k)*4+3, gw, 1, rgb(0x6a5a88))
		}
		fillRect(dst, gx+gw/2-3, gy+16, 6, 4, rgb(0x6a5a88))
	}
}

// bedDecorBack paints the decor that hangs on the wall and stands on the floor (before the window and the bed).
func (g *Game) bedDecorBack(dst *ebiten.Image, tier int, t float64, two bool, shiftY float64) {
	pal := roomPalOf(tier)
	// the pictures: two of the six, a pair for every session and mode (the ones of the other modes differ)
	picTilt.on = gagNowID == gagPicture
	if picTilt.on { // the gag of the crooked picture: it tips over, stays, and is put straight again (bedgags.go)
		picTilt.side, picTilt.a = 1, picGagTilt(gagNowU)
	}
	pa := int(bedHash(bedSeed(), 1, tier) % picCount)
	pb := (pa + 1 + int(bedHash(bedSeed(), 2, tier)%(picCount-1))) % picCount
	g.drawPicture(dst, pa, decPosterL, 27, 35, t, 0)
	g.drawPicture(dst, pb, decPosterR, 27, 35, t, 1)
	if !two && !g.debugAvail() { // the radiator under the left wall; not with the DEBUG row: the ten rows put JUGADORES right over it
		g.drawRadiator(dst, tier, t)
	}
	g.drawShelfUnit(dst, tier, t)
	if !two {
		g.drawBookcase(dst, tier)
	}
	g.drawCageBack(dst, tier, t)
	if shiftY < 10 {
		drawArt(dst, rugImg(), decRug.x, decRug.y, 4)
		fillRect(dst, decRug.x, decRug.y+decRug.h, decRug.w, 2, rgba(0x000000, 60)) // a little shadow
	}
	g.drawPlant(dst, tier, t)
	_ = pal
}

// bedBudLate: the caller draws the budgie itself, after what goes over the room (the trophy case of the menu): bedroom_decor.go
// skips it and drawBudgieLate paints it (the bird is never behind a frame, a case or a piece of furniture).
var bedBudLate bool

// drawBudgieLate paints the bird (and its phrase) at the end of the menu room, over the case.
func (g *Game) drawBudgieLate(dst *ebiten.Image) {
	if !g.bedRich() || g.as == nil {
		return
	}
	g.drawBudgie(dst, g.time)
	if gagNowID == gagBudgie {
		g.drawGagRoom(dst, gagNowID, gagNowU, g.time)
	}
}

var picTilt struct {
	on   bool
	side int
	a    float64
}

// drawPicture: a picture on the wall (cached art, a little shadow); the gag of the crooked picture tilts it.
func (g *Game) drawPicture(dst *ebiten.Image, kind int, b decorBox, w, h int, t float64, side int) {
	fillRect(dst, b.x+3, b.y+3, b.w, b.h, rgba(0x000000, 70))
	im := picImg(kind, w, h)
	tilt := 0.0
	if picTilt.on && picTilt.side == side {
		tilt = picTilt.a
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, 0)
	op.GeoM.Rotate(tilt)
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(math.Round(b.x+b.w/2), math.Round(b.y))
	dst.DrawImage(im, op)
	fillRect(dst, b.x+b.w/2-1, b.y-6, 2, 6, rgb(0x2a2018)) // the nail and the string
}

func (g *Game) drawRadiator(dst *ebiten.Image, tier int, t float64) {
	b := decRadiator
	warm := 0.0
	if tier >= tierBronze {
		warm = 0.5 + 0.5*math.Sin(t*0.8)
	}
	fillRect(dst, b.x, b.y, b.w, b.h, rgb(0x4a4e5a))
	for i := 0.0; i < b.w-4; i += 7 {
		fillRect(dst, b.x+2+i, b.y+2, 5, b.h-6, rgb(0x6a6e7c))
		fillRect(dst, b.x+2+i, b.y+2, 1, b.h-6, rgb(0x8a8e9c))
		if warm > 0 {
			fillRect(dst, b.x+2+i, b.y+b.h-8, 5, 3, mixc(rgb(0x6a6e7c), rgb(0xe07a3a), warm*0.7))
		}
	}
	fillRect(dst, b.x, b.y+b.h-2, b.w, 2, rgb(0x2e3038))
	fillRect(dst, b.x+8, b.y+b.h, 4, 4, rgb(0x2e3038))
	fillRect(dst, b.x+b.w-12, b.y+b.h, 4, 4, rgb(0x2e3038))
}

// drawShelfUnit: the shelf on the right wall with the console and its pad, the TV and a lamp.
func (g *Game) drawShelfUnit(dst *ebiten.Image, tier int, t float64) {
	s := decShelf
	fillRect(dst, s.x, s.y, s.w, s.h, rgb(0x5a3e28))
	fillRect(dst, s.x, s.y, s.w, 1, rgb(0x8a6040))
	drawArt(dst, consoleImg(), decConsole.x, decConsole.y, 2)
	// the pad is in front of the console, its cable curls to it
	pdx := padGagDX(gagNowID, gagNowU)
	drawArt(dst, padImg(), decPad.x+pdx, decPad.y, 2)
	fillRect(dst, decPad.x-6+pdx, decPad.y+8, 6, 1, rgb(0x14141a))
	g.drawTV(dst, tier, t)
	g.drawShelfLamp(dst, tier, t)
}

// tvScreen: what the TV shows (a mode each, loading bar in the normal one); gagScreen overrides it (bedgags.go).
func (g *Game) drawTV(dst *ebiten.Image, tier int, t float64) {
	b := decTV
	fillRect(dst, b.x, b.y, b.w, b.h, rgb(0x2a2a32))
	fillRect(dst, b.x, b.y, b.w, 2, rgb(0x4a4a56))
	fillRect(dst, b.x+b.w-6, b.y+b.h-6, 3, 3, rgb(0xd83a20)) // the power light
	sx, sy, sw, sh := b.x+4, b.y+4, b.w-14, b.h-10
	fillRect(dst, sx, sy, sw, sh, rgb(0x0a0a10))
	scr := tvGag.screenOf(g, tier, t)
	scr(dst, sx, sy, sw, sh)
	for y := 0.0; y < sh; y += 2 { // scanlines
		fillRect(dst, sx, sy+y, sw, 1, rgba(0x000000, 50))
	}
	fillRect(dst, b.x+b.w-8, b.y+6, 5, 3, rgb(0x6a6a78)) // the knobs
	fillRect(dst, b.x+b.w-8, b.y+12, 5, 3, rgb(0x6a6a78))
	fillRect(dst, b.x+4, b.y+b.h, b.w-8, 3, rgb(0x14141a)) // the feet (on the shelf)
	// the glow of the screen on the wall
	col := tvGlowOf(tier)
	filledEllipse(dst, sx+sw/2, sy+sh/2, 40, 28, rgba(col, 10))
}

func tvGlowOf(tier int) uint32 {
	switch tier {
	case tierBronze:
		return 0x3a78ff
	case tierSilver:
		return 0xe070c0
	case tierGold:
		return 0xffc030
	}
	return 0x58e0a0
}

func tvNormalScreen(dst *ebiten.Image, x, y, w, h, t float64) {
	// a loading bar that fills and starts again, and a little spinner
	fillRect(dst, x, y, w, h, rgb(0x102030))
	f := math.Mod(t*0.18, 1)
	fillRect(dst, x+4, y+h-8, w-8, 4, rgb(0x203a50))
	fillRect(dst, x+4, y+h-8, math.Floor((w-8)*f/2)*2, 4, rgb(0x58e0a0))
	a := t * 5
	for k := 0; k < 8; k++ {
		al := uint8(255 - (int(a*2)+k)%8*28)
		fillRect(dst, x+w/2-6+math.Round(math.Cos(float64(k)*math.Pi/4)*6)-1, y+5+math.Round(math.Sin(float64(k)*math.Pi/4)*6)-1, 2, 2, rgba(0xc8f0e0, al))
	}
}

func (g *Game) drawShelfLamp(dst *ebiten.Image, tier int, t float64) {
	b := decLamp
	cx := b.x + b.w/2
	fillRect(dst, cx-3, b.y+14, 6, b.h-14-1, rgb(0x6a4a30)) // the base
	fillRect(dst, cx-7, b.y+b.h-3, 14, 3, rgb(0x4a3220))
	shade1 := rgb(0xf0a040)
	fillRect(dst, cx-10, b.y+4, 20, 12, shade1)
	fillRect(dst, cx-8, b.y, 16, 4, shade(shade1, 0.85))
	fillRect(dst, cx-10, b.y+4, 20, 2, shade(shade1, 1.2))
	g.halo(dst, cx, b.y+14, 54, 0xffa840, 22, t)
}

// halo: a warm light made of soft rings (alpha, premultiplied by rgba).
func (g *Game) halo(dst *ebiten.Image, cx, cy, r float64, col uint32, a uint8, t float64) {
	flick := 1 + 0.06*math.Sin(t*5.3+cx)
	for k := 4; k >= 1; k-- {
		rr := r * float64(k) / 4 * flick
		filledEllipse(dst, cx, cy, rr, rr*0.8, rgba(col, a/3))
	}
}

// drawBookcase: a small bookcase with books and a few objects (1P only: the second bed of 2P takes that corner).
func (g *Game) drawBookcase(dst *ebiten.Image, tier int) {
	b := decBookcase
	wood, hi := rgb(0x4a3322), rgb(0x6a4a30)
	fillRect(dst, b.x+4, b.y+b.h, b.w-8, 3, rgba(0x000000, 70)) // its shadow on the floor
	fillRect(dst, b.x+4, b.y+b.h-4, 8, 4, shade(wood, 0.6))     // the feet
	fillRect(dst, b.x+b.w-12, b.y+b.h-4, 8, 4, shade(wood, 0.6))
	bodyH := b.h - 4
	fillRect(dst, b.x, b.y, b.w, bodyH, wood)
	fillRect(dst, b.x, b.y, b.w, 2, hi)
	for r := 0; r < 2; r++ {
		sy := b.y + 4 + float64(r)*26
		fillRect(dst, b.x+3, sy, b.w-6, 22, rgb(0x1c140e))
		x := b.x + 6
		i := 0
		for x < b.x+b.w-10 {
			bw := 4 + float64(bedHash(61, i, r)%3)*2
			bh := 14 + float64(bedHash(62, i, r)%8)
			if r == 0 && i == 6 { // a small trophy
				fillRect(dst, x, sy+22-12, 8, 3, rgb(0xe0b030))
				fillRect(dst, x+3, sy+22-9, 2, 5, rgb(0xe0b030))
				fillRect(dst, x+1, sy+22-4, 6, 4, rgb(0xa07820))
				x += 11
				i++
				continue
			}
			if r == 1 && i == 5 { // a globe
				filledEllipse(dst, x+6, sy+22-9, 6, 6, rgb(0x3a7ac8))
				fillRect(dst, x+3, sy+22-12, 4, 3, rgb(0x4aa04a))
				fillRect(dst, x+5, sy+22-3, 2, 3, rgb(0x6a4a30))
				x += 15
				i++
				continue
			}
			cols := []uint32{0xb83a3a, 0x3a6ab8, 0xd8a030, 0x3a9a5a, 0x8a4ab0, 0xe0e0d0}
			c := cols[bedHash(63, i, r)%uint32(len(cols))]
			fillRect(dst, x, sy+22-bh, bw, bh, rgb(c))
			fillRect(dst, x, sy+22-bh, 1, bh, shade(rgb(c), 1.25))
			fillRect(dst, x+1, sy+22-bh+3, bw-2, 2, shade(rgb(c), 0.7))
			x += bw + 1
			i++
		}
	}
	fillRect(dst, b.x, b.y+bodyH-2, b.w, 2, shade(wood, 0.7))
}

// drawPlant: the monstera in its pot in the left corner; its big leaf sways a little.
func (g *Game) drawPlant(dst *ebiten.Image, tier int, t float64) {
	b := decPlant
	fillRect(dst, b.x+8, b.y+b.h-8, 48, 8, rgba(0x000000, 60)) // its shadow
	f := 1 + int(math.Round(math.Sin(t*0.9)))
	if f < 0 {
		f = 0
	}
	if f > 2 {
		f = 2
	}
	drawArt(dst, plantImg(f), b.x, b.y, 2)
}

// drawCageBack: the budgie's cage on its bracket (the bird is drawn over everything, budgie.go).
func (g *Game) drawCageBack(dst *ebiten.Image, tier int, t float64) {
	b := decCage
	fillRect(dst, b.x+14, b.y-2, 20, 3, rgb(0x6a5a30)) // the bracket on the wall
	fillRect(dst, b.x+30, b.y-6, 3, 6, rgb(0x6a5a30))
	fillRect(dst, b.x+17, b.y, 2, 12, rgb(0x8a7a44)) // the chain
	g.drawCage(dst, b.x, b.y+22, 0)
}

var _ color.RGBA

// bedDecorFront: what floats over the room: the halo of the pendant lamp, the dust in the light, the gags and the budgie.
func (g *Game) bedDecorFront(dst *ebiten.Image, tier int, t float64) {
	b := decPendant
	fillRect(dst, b.x+b.w/2, b.y, 1, 8, rgb(0x2a2a30))
	fillRect(dst, b.x+4, b.y+8, b.w-8, 8, rgb(0xe8a040))
	fillRect(dst, b.x+8, b.y+4, b.w-16, 4, rgb(0xc88830))
	fillRect(dst, b.x+6, b.y+16, b.w-12, 2, rgb(0xfff0b0))
	g.halo(dst, b.x+b.w/2, b.y+22, 70, 0xffb050, 18, t)
	for i := 0; i < 16; i++ { // dust motes drifting in the light
		x := 350 + math.Mod(float64(bedHash(9, i, 1)%340)+t*(3+float64(i%4)), 340) + 6*math.Sin(t*0.7+float64(i))
		y := 40 + math.Mod(float64(bedHash(9, i, 2)%210)+t*(2+float64(i%3)), 210) + 4*math.Sin(t*0.9+float64(i*2))
		a := uint8(40 + 70*(0.5+0.5*math.Sin(t*1.3+float64(i))))
		fillRect(dst, math.Round(x), math.Round(y), 2, 2, rgba(0xffe8b8, a))
	}
	if gagNowID >= 0 && !(bedBudLate && gagNowID == gagBudgie) { // (the phrase of the budgie goes with the bird, drawBudgieLate)
		g.drawGagRoom(dst, gagNowID, gagNowU, t)
	}
	if gagNowID >= 0 && bedGags[gagNowID].noisy && gagNowU < 0.5 {
		bedBud.startle(t) // the alarm clock wakes the budgie
	}
	if !bedBudLate {
		g.drawBudgie(dst, t)
	}
	if gagNowID >= 0 {
		g.drawGagCaption(dst, gagNowID, gagNowU)
	}
}
