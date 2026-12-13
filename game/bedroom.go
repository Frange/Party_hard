package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// partyColors cycle in the neighbours' disco.
var partyColors = []uint32{0xe03a8a, 0x3a6ae0, 0x3ad0a8, 0xf0c030, 0x9a4ae0, 0xe05a30}

// The intros make the neighbours' speakers pump with the beat (see audio.go): bedPumpOn turns it on,
// bedPump is how hard the last kick hit (0..1) and bedBeatN the number of the beat. The menu leaves them off.
var (
	bedPumpOn bool
	bedPump   float64
	bedBeatN  int
)

// bedTwo draws the room with two beds (the cinematics of the two player mode); bedPillow is how much
// each of them has the pillow pulled over his head (0..1).
var (
	bedTwo    bool
	bedPoses  [2]bedPose
	bedShiftX float64 // the two beds slid to the right (the menu, to leave room for its list)
	bedShiftY float64 // and down, when a long row of the list (JUGADORES) is level with them
)

// bedPose is what one of the two sleepers is doing (bedroom2p.go).
type bedPose struct {
	sit     float64 // 0 lying .. 1 sitting up in bed
	pillow  float64 // the pillow over the head
	turn    float64 // seconds between two turns in bed (0 = lies still on his back)
	earplug bool    // paper balls in the ears
	fist    bool    // banging on the wall
	puff    bool    // fuming
	away    bool    // already out of bed
	enter   float64 // 0 = not entering; (0,1) = sliding in under the lifted blanket (bedsleep.go)
}

// bed1 is the pose of the sleeper of the one player room (the two player room has bedPoses).
var bed1 bedPose

// drawBedroom is the title backdrop: our hero tries to sleep in his bed,
// tossing and turning, while the house across the street throws a party that
// can be seen through the window.
// bedSkyClip: the rectangle the sky was last clipped to (the cloud test reads it).
var bedSkyClip image.Rectangle

// bedSceneDead / bedSceneBird: the bedroom of the endings (after the parties are over): the window shows the guests lying dead
// (no dance, no jumps, no music) and the budgie is there, flying to its cage and then asleep (bedroom_scene.go).
var bedSceneDead, bedSceneBird bool

func (g *Game) drawBedroom(dst *ebiten.Image) {
	t := g.time
	quiet := g.bedQuiet             // the ending: the neighbours are asleep too
	gold := g.bedTier() == tierGold // everything won: a golden room, the party in the window is dead and he sleeps in peace
	// the neighbours lie dead in their blood from the moment the story is finished (menutier.go: bronze, silver, gold)
	dead := (windowPartyDead(false, g.bedTier(), quiet) && !g.bedWindowParty) || bedSceneDead
	litWin := !quiet || g.bedWindowParty || bedSceneDead // the window shows the party (the scene at home: alive but on mute)
	wall, floor := rgb(0x16202c), rgb(0x0d1420)
	if gold {
		wall, floor = rgb(0x3a2c10), rgb(0x241a08)
	}
	rich := g.bedRich() // the room of the menus (bedroom_decor.go); the cinematics keep the old one
	tier := g.bedTier()
	pal := roomPalOf(tier)
	gagNowID, gagNowU = -1, 0
	if rich && g.mode == ModeMenu && !hasBackButton(g.mode) {
		gagNowID, gagNowU = g.bedGagAt(t)
	}
	if rich {
		g.bedWall(dst, tier, pal)
		g.bedDecorBack(dst, tier, t, bedTwo, bedShiftY)
	}
	if !rich {
		fillRect(dst, 0, 0, screenW, 300, wall)
		for y := 0.0; y < 300; y += 3 {
			if int(y/3)%4 == 0 {
				fillRect(dst, 0, y, screenW, 1, shade(wall, 0.92))
			}
		}
		fillRect(dst, 0, 300, screenW, screenH-300, floor)
		fillRect(dst, 0, 298, screenW, 3, rgb(0x080c14))
		for x := 0.0; x < screenW; x += 40 { // floorboards
			fillRect(dst, x, 301, 1, screenH-301, shade(floor, 0.8))
		}
	}

	// ---- window onto the neighbours' party -------------------------------
	ox := -212.0 // the window sits over the bed, in the middle of the room
	fr := func(x, y, w, h float64, c color.RGBA) { fillRect(dst, x+ox, y, w, h, c) }
	fe := func(x, y, rx, ry float64, c color.RGBA) { filledEllipse(dst, x+ox, y, rx, ry, c) }
	frameCol := rgb(0x08101a)
	if gold {
		frameCol = rgb(0xc8921c)
	}
	fr(552, 22, 356, 190, frameCol)
	gx, gy, gw, gh := 566.0, 36.0, 328.0, 162.0
	if rich {
		// the sky is clipped to the glass: clouds, birds and gags that drift past its edge are cut there and never show on
		// the wall, the pictures or the curtains (v1.9.2: a dark cloud was drawn inside the room)
		sky := dst.SubImage(image.Rect(int(gx+ox), int(gy), int(gx+ox+gw), int(gy+gh))).(*ebiten.Image)
		bedSkyClip = sky.Bounds()
		g.bedSkyBack(sky, tier, t, gx+ox, gy, gw, gh)
		if gagNowID >= 0 {
			g.drawGagWindow(sky, gagNowID, gagNowU, t, false)
		}
	} else {
		for y := 0.0; y < gh; y += 2 {
			fr(gx, gy+y, gw, 2, mixc(rgb(0x1a1440), rgb(0x0d1428), y/gh))
		}
		fe(618, 66, 9, 9, rgb(0xe8e6d4)) // moon
		fe(614, 63, 8, 8, rgb(0x1a1440))
	}
	// the house across the street
	fr(586, 92, 290, 106, rgb(0x1c1a2c))
	fr(580, 84, 302, 10, rgb(0x2e2a44))
	fr(580, 84, 302, 2, rgb(0x46406a))
	for i := 0; i < 5; i++ { // small windows upstairs, some lit
		wx := 600.0 + float64(i)*56
		col := rgb(0x2a2a44)
		if (i+int(t*2))%3 == 0 {
			col = rgb(0xe8c860)
		}
		fr(wx, 98, 14, 10, col)
	}
	// the big living-room window with the disco inside
	rx, ry, rw, rh := 606.0, 112.0, 250.0, 80.0
	fr(rx-3, ry-3, rw+6, rh+6, rgb(0x0a0814))
	fr(rx, ry, rw, rh, rgb(0x2a1038))
	ci := int(t * 2.4)
	if bedPumpOn {
		ci = bedBeatN // the floor changes colour on every kick
	}
	if dead {
		ci = 0 // nobody dances: the floor lights stand still
	}
	for cy := 0; cy < 3; cy++ { // flashing floor
		for cx := 0; cx < 12; cx++ {
			c := partyColors[(cx+cy*2+ci)%len(partyColors)]
			fr(rx+float64(cx)*rw/12, ry+rh-24+float64(cy)*8, rw/12-1, 7, rgba(c, 200))
		}
	}
	bx := rx + rw/2 // disco ball
	fr(bx, ry, 1, 12, rgb(0x8a8aa0))
	fe(bx, ry+18, 7, 7, rgb(0xd8dcec))
	for k := 0; k < 8 && !dead; k++ {
		a := t*3 + float64(k)
		fr(bx+math.Cos(a)*(11+float64(k%3)*6), ry+18+math.Sin(a)*(7+float64(k%2)*8), 2, 2, rgba(partyColors[(k+ci)%len(partyColors)], 220))
	}
	for i := 0; i < 6; i++ { // dancers
		dx := rx + 24 + float64(i)*42
		if dead { // the neighbours are all dead on the floor, in their blood (no movement)
			bodyDead(fr, fe, dx, ry+rh-8, i, shade(rgb(partyColors[(i*2+1)%len(partyColors)]), 0.6))
			continue
		}
		bob := math.Abs(math.Sin(t*6+float64(i)*1.7)) * 4
		if bedPumpOn { // they jump on the kick
			bob = bedPump * 5
		}
		by := ry + rh - 12 - bob
		shirt := rgb(partyColors[(i*2+1)%len(partyColors)])
		fr(dx-3, by-12, 6, 9, shirt)
		fr(dx-3, by-3, 2, 6, rgb(0x14141c))
		fr(dx+1, by-3, 2, 6, rgb(0x14141c))
		fe(dx, by-16, 3.2, 3.4, rgb(0xe0b088))
		up := math.Sin(t*6+float64(i)*1.7) > 0
		if bedPumpOn {
			up = (bedBeatN+i)%2 == 0
		}
		if up {
			fr(dx-6, by-20, 2, 10, shirt)
			fr(dx+4, by-14, 2, 8, shirt)
		} else {
			fr(dx-6, by-14, 2, 8, shirt)
			fr(dx+4, by-20, 2, 10, shirt)
		}
	}
	for _, sx := range []float64{rx + 4, rx + rw - 18} { // speakers
		if bedPumpOn { // the cone swells exactly on the kick of the sound
			k := bedPump
			fr(sx-k*2, ry+rh-40-k*2, 14+k*4, 30+k*4, rgb(0x1c1828))
			fe(sx+7, ry+rh-18, 6+k*8, 6+k*8, rgba(0xff5aa0, uint8(150*k)))
			fe(sx+7, ry+rh-18, 3+k*6, 3+k*6, rgb(0x5a5470))
			fe(sx+7, ry+rh-18, 1+k*2, 1+k*2, rgb(0x8a84a0))
			fe(sx+7, ry+rh-31, 2, 2, rgb(0x3a3648))
			continue
		}
		fr(sx, ry+rh-40, 14, 30, rgb(0x14121c))
		pul := 2 + 2*math.Abs(math.Sin(t*8))
		if dead { // nobody plays any music: the cones stand still
			pul = 2
		}
		fe(sx+7, ry+rh-18, pul+2, pul+2, rgb(0x3a3648))
	}
	for k, c := range []uint32{0xe03a8a, 0x3ad0a8, 0xf0c030} { // balloons
		fe(872+float64(k)*3, 70+float64(k)*14+math.Sin(t*2+float64(k))*3, 7, 9, rgba(c, 230))
		fr(872+float64(k)*3, 79+float64(k)*14, 1, 20-float64(k)*8, rgba(0xc8c8d8, 140))
	}
	if !litWin { // the house across the street: lights out, music off
		fr(586, 92, 290, 106, rgb(0x14122a))
		fr(580, 84, 302, 10, rgb(0x1e1a34))
		for i := 0; i < 5; i++ {
			fr(600+float64(i)*56, 98, 14, 10, rgb(0x1c1a30))
		}
		fr(rx-3, ry-3, rw+6, rh+6, rgb(0x0a0814))
		fr(rx, ry, rw, rh, rgb(0x120a1c))
		fr(rx+rw/2-26, ry+rh-30, 52, 26, rgb(0x1a1226))
		fr(rx+rw/2-22, ry+rh-26, 44, 18, rgb(0x2a2a4a)) // a pile of tired people on the sofa, asleep
	}
	if g.bedWindowParty && !dead { // musical notes float up from the silent party: only to look at
		for k := 0; k < 4; k++ {
			f := math.Mod(t*0.35+float64(k)/4, 1)
			nx, ny := 640+float64(k)*60+math.Sin(t*2+float64(k))*6, 108-f*42
			na := rgba(partyColors[(k+ci)%len(partyColors)], uint8(230*(1-f)))
			fe(nx, ny+5, 3, 2.4, na)
			fr(nx+2, ny-5, 1, 10, na)
			fr(nx+2, ny-5, 4, 1, na)
		}
	}
	// colour spill of the party into the night
	pc := partyColors[ci%len(partyColors)]
	if rich {
		g.bedWindowFront(dst.SubImage(image.Rect(int(gx+ox), int(gy), int(gx+ox+gw), int(gy+gh))).(*ebiten.Image), tier, t, gx+ox, gy, gw, gh)
	}
	// curtains and frame
	curt := uint32(0x2e1c3a)
	if rich {
		curt = pal.curtain
	}
	for k := 0.0; k < 30; k += 6 {
		fr(gx+k, gy, 5, gh, shade(rgb(curt), 0.85+0.2*math.Sin(k)))
		fr(gx+gw-30+k, gy, 5, gh, shade(rgb(curt), 0.85+0.2*math.Cos(k)))
	}
	fr(728, 36, 4, 162, rgb(0x08101a))
	fr(540, 208, 380, 10, rgb(0x2a1e18))
	fr(540, 208, 380, 2, rgb(0x4a3528))
	if bedSceneBird && !rich {
		g.drawCageBack(dst, tier, t) // the cage of the budgie (the cinematics keep the old room, the bird lives here too)
	}

	// ---- the bed, in the middle, with the hero tossing and turning --------
	const bx0, bx1, by0, by1 = 332.0, 712.0, 268.0, 440.0
	if bedTwo { // the two player version: two separate beds with a table in between (bedroom2p.go)
		g.drawTwoBedsShifted(dst, t, quiet, gold, bedShiftX, bedShiftY)
	} else {
		fillRect(dst, bx0-52, 330, 40, 70, rgb(0x2e2119)) // bedside table
		fillRect(dst, bx0-52, 330, 40, 4, rgb(0x4a3528))
		fillRect(dst, bx0-44, 352, 24, 16, rgb(0x14100c))
		fillRect(dst, bx0-44, 306, 24, 18, rgb(0x0a0a0e)) // alarm clock
		clock := "3:47"
		if quiet {
			clock = "6:30"
		}
		g.drawText(dst, clock, bx0-42, 310, rgb(0xff3030), 0.9)
		fillRect(dst, bx0-48, 398, 6, 20, rgb(0x2a1e18))
		fillRect(dst, bx0-22, 398, 6, 20, rgb(0x2a1e18))
		fillRect(dst, bx0-12, 250, 14, 190, rgb(0x3a2a1e)) // headboard
		fillRect(dst, bx0-12, 250, 14, 3, rgb(0x5a4030))
		fillRect(dst, bx0+2, by0, bx1-bx0, by1-by0, rgb(0xaab4cc)) // mattress
		fillRect(dst, bx0+2, by0, bx1-bx0, 6, rgb(0xc4cce0))
		fillRect(dst, bx0+2, by1-6, bx1-bx0, 6, rgb(0x6a7690))
		fillRect(dst, bx1, 300, 12, 150, rgb(0x3a2a1e)) // footboard
		fillRect(dst, bx0-10, by1+4, 8, 18, rgb(0x2a1e18))
		fillRect(dst, bx1, by1+4, 8, 18, rgb(0x2a1e18))
		fillRect(dst, bx0+8, by0+10, 58, by1-by0-20, rgb(0xa2aabb)) // pillow, as wide as the bed
		fillRect(dst, bx0+8, by0+10, 58, 4, rgb(0xc4ccdc))
		fillRect(dst, bx0+8, by1-14, 58, 4, rgb(0x8a92a4))
		fillRect(dst, bx0+62, by0+10, 4, by1-by0-20, rgb(0x8a92a4))
		// the sleeper and, over him, the blanket (bedsleep.go); with nobody in bed only the blanket is drawn
		g.drawSleeper(dst, bx0-30, (by0+by1)/2, t)
	}

	if gold {
		fillRect(dst, 0, 0, screenW, screenH, rgba(0x2a1800, 70))
		for i := 0; i < 46; i++ { // golden glitter drifting over the room
			gx2 := math.Mod(float64(i*137)+t*6*(1+float64(i%3)), screenW)
			gy2 := math.Mod(float64(i*71)+t*(10+float64(i%5)*4), screenH)
			a := uint8(70 + 150*math.Abs(math.Sin(t*2+float64(i))))
			fillRect(dst, gx2, gy2, 2, 2, rgba(0xffe070, a))
		}
	} else {
		fillRect(dst, 0, 0, screenW, screenH, rgba(0x02040a, 100))
	}
	if !quiet && !bedTwo {
		fillRect(dst, bx0+2, by0, bx1-bx0, by1-by0, rgba(pc, 16)) // the party's lights on the sheets
	}
	if rich { // the lights, the dust, the gags and the budgie go over the night tint
		g.bedDecorFront(dst, tier, t)
	} else if bedSceneBird {
		g.drawSceneBudgie(dst, t)
	}
	dst.DrawImage(g.as.vignette, nil)
	if !g.bedEmpty && !g.bedNoTalk && !hasBackButton(g.mode) && (!bedTwo || bedShiftX != 0) {
		if bedTwo {
			g.menuTwoOverlay(dst, t)
			return
		}
		g.drawSleeperTalk(dst)
	}
}

// drawSleeper draws the hero in bed (bedsleep.go): a drawn posture, never a flipped sprite, with the blanket over him.
// Every few seconds he turns into another posture; the Zs, his sleep talk and his dreams hang over his head.
func (g *Game) drawSleeper(dst *ebiten.Image, cx, cy, t float64) {
	calm := g.bedQuiet // (not tied to the mode: in gold he mutters his gold lines, bedroom_tier_lines.go)
	ctx := g.sleepCtx1()
	cs := g.as.playerCS
	main, light, dark := blanketMain(rgb(0x3a6aa0)), blanketLight(rgb(0x6a9ac8)), blanketDark(rgb(0x2c5688))
	bp := bed1
	if g.bedEmpty {
		g.sleeperEmptyBed(dst, 0, main, light, dark)
		return
	}
	if bp.sit > 0.4 {
		g.sitterOne(dst, cs, bp.sit)
		g.sleeperSitBlanket(dst, 0, main, light, dark)
	} else {
		s := g.sleeperDraw(dst, 0, ctx, t, cs, bp, main, light, dark)
		if pil := math.Max(s.pillow, bp.pillow); pil > 0.01 {
			pillowOverHead(dst, sleepHead1X+4, pil)
		}
	}
	// above the head: the Zs, his sleep talk or a dream; drawn last, over the night tint, so it stays sharp
	g.talkX, g.talkY, g.talkT = sleepHead1X, 354, t
	g.talkN, g.talkKind = sleeperTalkState(ctx, t)
	if calm && g.talkKind == 2 {
		g.talkKind = 1
	}
}

// sleepHead1X: where the head rests on the pillow of the one player bed.
const sleepHead1X = 369.0

// sleepCtx1: who the sleeper of the one player room is tonight.
func (g *Game) sleepCtx1() sleepCtx {
	calm := g.bedQuiet
	return sleepCtx{seed: bedSeed(), still: calm, loud: g.bedTier() == tierNormal && !calm}
}

// sleeperTalkState: what hangs over the head at time t (1 Zs, 2 sleep talk, 4 a dream, 0 nothing) and a counter to pick
// the line or the picture. It keeps the clock of the postures (sleepSlot).
func sleeperTalkState(ctx sleepCtx, t float64) (n, kind int) {
	tt := t + float64(ctx.seed%97)*0.37
	slot := int(math.Max(0, tt) / sleepSlot)
	ph := math.Mod(math.Max(0, tt), sleepSlot)
	ev := sleepEventOf(ctx, slot)
	n = int(bedHash(ctx.seed, slot/5, 11)%977) + slot/5
	if ctx.still && ev != evSnore {
		ev = evSnore
	}
	switch {
	case ph >= sleepSlot-sleepTrans:
		return n, 0
	case ph < 1.2:
		if ctx.loud {
			return n, 0
		}
		return n, 1
	}
	switch ev {
	case evTalk:
		return n, 2
	case evDream:
		return n, 4
	case evSnore:
		return n, 1
	case evPillow:
		return n, 0
	}
	if ctx.loud {
		return n, 0
	}
	return n, 1
}

func (g *Game) drawSleeperTalk(dst *ebiten.Image) {
	hx0, hy0, t := g.talkX, g.talkY, g.talkT
	switch g.talkKind {
	case 1:
		for i := 0; i < 3; i++ {
			f := math.Mod(t*0.55+float64(i)/3, 1)
			g.drawText(dst, "Z", math.Round(hx0-8+f*34+float64(i)*3), math.Round(hy0-44-f*40), rgba(0xe8f0ff, uint8(240*(1-f))), float64(2+i))
		}
	case 2:
		if g.mode == ModeIntro || g.mode == ModeEnding { // v1.9.208: in the animations the captions and balloons of the story are the only texts
			break
		}
		dead := g.windowDead()
		ls := sleeperLinesFor(g.bedTier(), dead) // dead window: no noise, but another party elsewhere (bedroom_tier_lines.go)
		g.speechBubble(dst, hx0, hy0-48, ls[g.talkN%len(ls)])
	case 4:
		g.dreamCloud(dst, hx0+8, hy0-60, t, g.talkN)
	}
}

var sleeperLines = []string{
	"quiero dormiiiiiiir...",
	"¡que paren la música ya!",
	"así no hay quien se duerma",
	"mi cama sí, tu bajo no",
	"¡son las 3:47, por favor!",
	"mañana tengo que madrugar",
	"¿es que ellos no madrugan?",
	"¡un poco de respeto, ya!",
	"ni con la almohada encima",
	"voy a llamar a la poli...",
	"hasta mis ovejas bailan",
}

// speechBubble draws a small comic balloon centred over (x, y).
func (g *Game) speechBubble(dst *ebiten.Image, x, y float64, s string) {
	animNote("bubble", s)
	// v1.9.2: sized by the real ink (bubbleFor) and the text centred in it by textInBox: whole pixels everywhere, so the
	// letters are never glued to an edge or cut by the box and the box is as sharp as the text.
	w, h := g.bubbleFor(s, 2, 12, 4, true)
	bx := math.Round(math.Max(8, math.Min(screenW-8-w, x-w/2)))
	by := math.Round(y - 4 - h) // the same foot as before (the tail starts 4 px over y)
	fillRect(dst, bx-2, by-2, w+4, h+4, rgb(0x14121c))
	fillRect(dst, bx, by, w, h, rgb(0xfffaf0))
	fillRect(dst, math.Round(x)-4, by+h, 9, 4, rgb(0xfffaf0)) // tail towards the head
	fillRect(dst, math.Round(x)-2, by+h+4, 5, 3, rgb(0xfffaf0))
	g.hiBub, g.hiAlign = true, hiCentre // the letters go on the final screen at a whole scale (hitext.go)
	g.textInBox(dst, s, bx, by, w, h, rgb(0x14102a), 2, true)
	g.hiBub = false
}

var _ = color.RGBA{}

// bodyDead draws one dead guest of the window party: lying down, a pool and splashes of blood (still, crisp pixels).
var bodyDeadDrawn int // test counter: how many dead window guests were drawn

func bodyDead(fr func(x, y, w, h float64, c color.RGBA), fe func(x, y, rx, ry float64, c color.RGBA), dx, ly float64, i int, shirt color.RGBA) {
	bodyDeadDrawn++
	dark, red := rgb(0x6a0a10), rgb(0xb01418)
	blood := bloodOn() // only the drawing of the blood depends on the switch (blood_switch.go)
	if blood {
		fr(dx-13, ly-1, 28, 6, dark) // the pool
		fr(dx-9, ly+3, 20, 2, red)
		fr(dx-4, ly-5, 14, 3, red)
	}
	dir := 1.0
	if i%2 == 1 {
		dir = -1
	}
	fr(dx-7, ly-4, 12, 6, shirt) // torso
	if dir > 0 {
		fr(dx-14, ly-3, 7, 4, rgb(0x14141c)) // legs
		fe(dx+9, ly-1, 3, 3, rgb(0xc8a078))  // head
	} else {
		fr(dx+5, ly-3, 7, 4, rgb(0x14141c))
		fe(dx-9, ly-1, 3, 3, rgb(0xc8a078))
	}
	if !blood {
		return
	}
	fr(dx-2, ly-3, 4, 2, red) // the wound
	for k := 0; k < 3; k++ {  // splashes up the wall
		fr(dx-10+float64((i*7+k*9)%20), ly-11-float64((k*5+i)%7), 2, 2, red)
	}
}

// bedTier: the mode the bedroom is drawn in. The INTRO is where the story starts (the party is alive and the bass is
// loud), so it is always the normal room, whatever the save: nobody lies dead in a scene that comes before the player
// finishes the parties (the intro seen again from the scenes menu included).
func (g *Game) bedTier() int {
	if g.mode == ModeIntro {
		return tierNormal
	}
	return g.menuTier()
}

// windowPartyDead: the party in the window lies dead once the story is finished (tier bronze or better) or all is won.
func windowPartyDead(gold bool, tier int, quiet bool) bool {
	return (gold || tier >= tierBronze) && !quiet
}
