package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The endings for two players.
//
// Same two endings, with the two heroes and their characters (twoscenes.go): the blue one is patient,
// the red one nervous. On the way home the blue one walks at his own pace and the red one yawns, jumps
// at a balloon and runs round and round the blue one because of a cat (normal ending) or walks
// backwards shrieking at the ghosts of the conga and slips on a T-Rex footprint (secret ending). At the
// door the red one has lost the keys and gets stuck in the doorway with the blue one. In the bedroom there
// are two beds: the blue one says good night and snores at once; the red one sits up to count sheep (or
// dinosaurs), throws his pillow at the snorer and finally, as everything goes quiet, falls asleep too.
// ---------------------------------------------------------------------------

// endTwoOff is where the red one walks relative to the blue one on the street (pixels; positive = behind).
func endTwoOff(t float64, secret bool) float64 {
	off := 34 + 14*math.Sin(t*1.3)
	if !secret {
		off += 40 * (introEase((t-1.4)/0.8) - introEase((t-3.8)/0.8)) // yawning, he drops behind
		if t > 6.4 && t < 8.3 {                                       // the ghosts: he backs away
			off = 34 + 36*math.Sin((t-6.4)*3.3)
		}
	} else if t > 11 && t < 13 { // slipping on the footprint
		off = 34 + 20*math.Sin((t-11)*3)
	}
	return off
}

// endTwoActor: what the red one does at time t on the street: animation, phase, direction, hop.
func endTwoActor(e *endState) (anim int, ph float64, dir Dir, hop, lean float64) {
	t := e.t
	anim, ph, dir = AnimWalk, e.total*6.8, DirLeft
	if e.stage != endWalk {
		return
	}
	switch {
	case !e.trueEnd && t > 1.6 && t < 3.8: // a huge yawn, dragging his feet
		anim, ph = AnimTired, e.total*3
		lean = 0.05
	case !e.trueEnd && t > 4.0 && t < 5.4: // the balloon scares him
		hop = math.Abs(math.Sin(t*9)) * 8
		anim, ph = AnimPanic, t*8
	case !e.trueEnd && t > 6.4 && t < 8.3: // the ghosts: backwards, looking at them
		anim, ph = AnimPanic, e.total*10
		dir = DirRight
		hop = math.Abs(math.Sin(t*9)) * 5
	case e.trueEnd && t > 6 && t < 14.5: // backwards, looking at the ghosts
		dir = DirRight
		anim = AnimWalk
		if t > 6 && t < 7.4 {
			hop = math.Abs(math.Sin(t*9)) * 6
			anim = AnimPanic
		}
		if t > 11 && t < 12.4 { // slips on the footprint
			anim, ph = AnimFall, 0
		}
	}
	return
}

func (g *Game) endHero2(c *ebiten.Image, e *endState, camX float64) {
	cs := g.sceneHero(1, false)
	if cs == nil {
		return
	}
	recLayer("actor:hero")
	var x, alpha float64
	alpha = 1
	switch e.stage {
	case endWalk:
		x = e.heroX + endTwoOff(e.t, e.trueEnd) - camX
	case endDoor:
		// the keys: he searches his pockets, then rushes at the door and gets stuck with the blue one
		x = 150 - camX
		if e.t > 1.5 {
			u := introEase((e.t - 1.5) / 0.9)
			x = 150 + (129-150)*u - camX
		}
		if e.t > 2.4 {
			alpha = 1 - clampF((e.t-2.4)/0.2, 0, 1)
		}
	default:
		return
	}
	anim, ph, dir, hop, lean := endTwoActor(e)
	if e.stage == endDoor {
		anim, ph, dir = AnimPanic, e.total*9, DirLeft // pockets, pockets...
		if e.t > 1.5 {
			anim, ph, dir = AnimWalk, e.total*7, DirUp
		}
		hop = 0
	}
	tint := sceneTint(1, g.sceneHero(0, false), cs)
	img, flip := cs.img(anim, dir, ph)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	if lean != 0 {
		op.GeoM.Rotate(lean)
	}
	op.GeoM.Translate(math.Round(x), math.Round(endGround+11-hop))
	op.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
	op.ColorScale.ScaleAlpha(float32(alpha))
	fillShadow(c, x, endGround+11)
	c.DrawImage(img, op)
	if e.stage == endWalk && !e.trueEnd && e.t > 3.8 && e.t < 6.0 { // the balloon, going down with a "pffft"
		u := (e.t - 3.8) / 2.2
		bx := e.heroX - camX + 140 - u*170
		by := 70 + u*60 + math.Sin(u*18)*18
		filledEllipse(c, bx, by, 6-3*u, 7-3*u, rgb(0xe03a8a))
		fillRect(c, bx, by+6, 1, 12, rgba(0xc8c8d8, 180))
		if int(e.t*8)%3 == 0 {
			e.sayAt("pffft", bx+6, by-8, 0xf4f0ff, 200)
		}
	}
}

// endSayWorld: a comic balloon over a point of the street (world coordinates of the endings' canvas).
func (g *Game) endSayWorld(dst *ebiten.Image, e *endState, wx, wy float64, s string) {
	z := e.x.camZ
	if z <= 0 {
		return
	}
	g.speechBubble(dst, e.x.camOX+wx*z, e.x.camOY+wy*z, s)
}

// who talks in endTwoSays: the blue one (the patient one) or the red one (the nervous one)
const (
	etBlue = iota
	etRed
)

// endTwoSays: the balloons of the street, the door and the bedroom of the two player endings, one table per part (and per
// ending), in seconds of the clock of the part (endTwoClock, readtime.go gives each window its real time).
func endTwoSays(stage int, secret bool) []saySlot {
	switch {
	case stage == endWalk && !secret:
		return []saySlot{
			{etBlue, 0.8, 2.4, "Por fin, silencio."},
			{etRed, 2.4, 3.9, "¡¡AAAAAAH!! (bostezo)"},
			{etRed, 4.0, 5.4, "¡¿QUÉ ES ESO?!"},
			{etBlue, 5.5, 6.4, "Un globo. Respira."},
			{etRed, 6.5, 8.0, "¡¡FANTASMAS!!"},
		}
	case stage == endWalk:
		return []saySlot{
			{etBlue, 1.0, 2.6, "Qué aire más limpio."},
			{etRed, 2.8, 4.4, "¿Eso era un T-Rex?"},
			{etRed, 6.0, 7.4, "¡¡FANTASMAS!!"},
			{etBlue, 7.6, 9.2, "Son los de las fiestas."},
			{etRed, 11.0, 12.4, "¡AY! ¡Una huella!"},
			{etBlue, 12.6, 14.2, "Te lo dije."},
			{etRed, 16.0, 17.6, "¡Murrey me mira!"},
			{etBlue, 17.8, 19.4, "Murrey mira a todos."},
		}
	case stage == endDoor:
		return []saySlot{
			{etRed, 0.2, 1.4, "¿Dónde están las llaves?"},
			{etBlue, 1.5, 2.5, "Después de ti."},
			{etRed, 2.5, 3.4, "¡¡ESPERADME!!"},
		}
	}
	return []saySlot{ // the bedroom (both endings)
		{etBlue, 0.6, 2.2, "Buenas noches."},
		{etRed, 2.4, 4.0, "¡Y no ronques!"},
		{etRed, 9.0, 10.4, "¡¡QUE RONCAS!!"},
		{etBlue, 10.5, 11.8, "...zzz... ¿mmm?"},
	}
}

func (g *Game) endTwoSay(dst *ebiten.Image, e *endState) {
	t := e.t
	camX := math.Max(0, e.heroX-300)
	if e.stage == endDoor {
		camX = math.Max(0, 129-300)
	}
	p1x := e.heroX - camX
	p2x := e.heroX + endTwoOff(t, e.trueEnd) - camX
	top := endGround - 46
	if e.stage == endDoor {
		p1x, p2x = 129-camX, 150-camX
		if t > 1.5 {
			p2x = 129 - camX
		}
	}
	for _, sl := range endTwoSays(e.stage, e.trueEnd) {
		if !sceneIn(t, sl.a, sl.b) {
			continue
		}
		x := p1x
		if sl.who == etRed {
			x = p2x
		}
		g.endSayWorld(dst, e, x, top, sl.text)
		break
	}
}

// endCapShown: the caption bar of the street, the door and the bed once the balloons of the two player endings are taken out
// (animCap: one text at a time). raw is walkCaption or bedCaption.
func (g *Game) endCapShown(e *endState, raw func(*endState) string) string {
	if !g.scene2P() || (e.stage != endWalk && e.stage != endDoor && e.stage != endBed) {
		return raw(e)
	}
	ee := *e
	cap := func(x float64) string { ee.t = x; return raw(&ee) }
	tab := endTwoSays(e.stage, e.trueEnd)
	return animCap(e.t, endLenFor(e.stage, e.trueEnd), endTwoClock(e.stage, e.trueEnd), cap, func(x float64) bool { return slotOn(tab, x) })
}

func (g *Game) walkCaption2(e *endState) string {
	if !e.trueEnd {
		switch {
		case e.stage == endDoor && e.t < 2.4:
			return endCapTxt[7][0]
		case e.stage == endDoor && e.t < 4.5:
			return endCapTxt[7][1]
		case e.stage == endDoor:
			return endCapTxt[7][2]
		case e.t < 3.8:
			return endCapTxt[6][0]
		case e.t < 6.6:
			return endCapTxt[6][1]
		default:
			return endCapTxt[6][2]
		}
	}
	switch {
	case e.stage == endDoor && e.t < 2.4:
		return endCapTxt[10][0]
	case e.stage == endDoor && e.t < 4.6:
		return endCapTxt[10][1]
	case e.stage == endDoor && e.t < 6.2:
		return endCapTxt[10][2]
	case e.stage == endDoor && e.t < 8.2:
		return endCapTxt[10][3]
	case e.stage == endDoor:
		return endCapTxt[10][4]
	case e.t < 5:
		return endCapTxt[9][0]
	case e.t < 10:
		return endCapTxt[9][1]
	case e.t < 15.5:
		return endCapTxt[9][2]
	default:
		return endCapTxt[9][3]
	}
}

// ---- the bedroom with two beds ---------------------------------------------------------------------

// endBedPoses: what each of them does in bed at time e.t.
func endBedPoses(e *endState) [2]bedPose {
	end := endLenFor(endBed, e.trueEnd)
	up := func(a, b float64) float64 { return introEase((e.t-a)/0.5) * (1 - introEase((e.t-b)/0.5)) }
	var p [2]bedPose
	p[0].turn = 0 // the blue one falls asleep at once and does not move
	p[1].turn = 2.6
	if e.t > end-9 {
		p[1].turn = 0
	}
	p[1].sit = up(5.6, 9.0) // counting out loud
	pil := 0.0
	if e.trueEnd {
		for _, at := range []float64{21.6, 22.4, 23.2, 24.0} {
			pil = math.Max(pil, up(at-0.1, at+0.5))
		}
	}
	p[1].pillow = math.Max(pil, up(11, 12.5))
	return p
}

// bedCaption2: what the narrator says in the two beds.
func (g *Game) bedCaption2(e *endState) string {
	end := endLenFor(endBed, e.trueEnd)
	if !e.trueEnd {
		switch {
		case e.t < 5:
			return endCapTxt[8][0]
		case e.t < 12:
			return endCapTxt[8][1]
		case e.t < 19:
			return endCapTxt[8][2]
		case e.t < end-9:
			return endCapTxt[8][3]
		default:
			return endCapTxt[8][4]
		}
	}
	switch {
	case e.t < 5:
		return endCapTxt[11][0]
	case e.t < 11:
		return endCapTxt[11][1]
	case e.t < 17:
		return endCapTxt[11][2]
	case e.t < 21:
		return endCapTxt[11][3]
	case e.t < 25:
		return endCapTxt[11][4]
	case e.t < 28:
		return endCapTxt[11][5]
	default:
		return endCapTxt[11][6]
	}
}

func (g *Game) drawBedEnd2(dst *ebiten.Image, e *endState) {
	if e.bed == nil {
		e.bed = ebiten.NewImage(screenW, screenH)
	}
	g.time = e.total
	e.bed.Fill(rgb(0x08060c))
	bedTwo, bedPoses = true, endBedPoses(e)
	g.bedSceneOn(e)
	g.drawBedroom(e.bed)
	g.bedSceneOff()
	bedTwo, bedPoses = false, [2]bedPose{}
	g.endBedGagsRoom(e.bed, e)
	// a slow zoom on the two beds
	zoom := 1 + math.Min(0.14, e.t/endLen(endBed)*0.2)
	dst.Fill(rgb(0x05060c))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-480, -330)
	op.GeoM.Scale(zoom, zoom)
	op.GeoM.Translate(480, 330)
	dst.DrawImage(e.bed, op)
	// the red one's thought cloud with his sheep (or dinosaurs): the one-player cloud, moved over his bed
	if e.t >= 4 {
		if e.x.cloudTmp == nil {
			e.x.cloudTmp = ebiten.NewImage(screenW, screenH)
		}
		e.x.cloudTmp.Clear()
		g.drawSheepCloud(e.x.cloudTmp, e)
		cop := &ebiten.DrawImageOptions{}
		cop.GeoM.Translate(570, 0)
		dst.DrawImage(e.x.cloudTmp, cop)
	}
	// the lights go out
	dark := 0.0
	if e.t > endLen(endBed)-5 {
		dark = math.Min(1, (e.t-(endLen(endBed)-5))/4.2)
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000008, uint8(235*dark)))
	if e.t > endLen(endBed)-4.5 { // both asleep: one Z over each head
		for i := 0; i < 3; i++ {
			f := math.Mod(e.t*0.5+float64(i)/3, 1)
			g.drawText(dst, "Z", 200+f*50+float64(i)*8, 300-f*80, rgba(0xe8f0ff, uint8(240*(1-f))), float64(3+i))
			g.drawText(dst, "z", 700+f*40+float64(i)*8, 310-f*70, rgba(0xffe8e8, uint8(240*(1-f))), float64(2+i))
		}
	}
	g.endCaption(dst, g.endCapShown(e, g.bedCaption))
	g.bedGags(dst, e)
	g.endBedSay(dst, e, zoom)
}

// the room side of the jokes: the blue one's snores and the pillow of the red one
func (g *Game) endBedGagsRoom(c *ebiten.Image, e *endState) {
	t := e.t
	if t > 3.5 && t < endLenFor(endBed, e.trueEnd)-5 { // the blue one's snores: a saw
		for i := 0; i < 3; i++ {
			f := math.Mod(t*0.9+float64(i)/3, 1)
			g.drawText(c, "ZZZ", bedHead1X+10+f*40, 290-f*50, rgba(0xa8c0ff, uint8(240*(1-f))), 2)
		}
	}
	if t >= 9.0 && t < 9.9 { // the pillow flies from the red one to the snorer
		u := (t - 9.0) / 0.9
		x := 640 + (bedHead1X+20-640)*u
		y := 330 - math.Sin(math.Pi*u)*90
		fillRect(c, x-14, y-9, 28, 18, rgb(0xd8dee8))
		fillRect(c, x-14, y-9, 28, 3, rgb(0xf0f4fa))
		fillRect(c, x-14, y+6, 28, 3, rgb(0xa8b0c2))
		if u > 0.9 {
			g.sceneBang(c, "¡FOF!", bedHead1X+20, 300, (u-0.9)/0.1, 0xffe060, 1.6)
		}
	}
}

// balloons over the beds: the zoom of the frame is applied by hand (the room is the middle of the screen)
func (g *Game) endBedSay(dst *ebiten.Image, e *endState, zoom float64) {
	t := e.t
	sx := func(x float64) float64 { return 480 + (x-480)*zoom }
	sy := func(y float64) float64 { return 330 + (y-330)*zoom }
	for _, sl := range endTwoSays(endBed, e.trueEnd) {
		if !sceneIn(t, sl.a, sl.b) {
			continue
		}
		if sl.who == etBlue {
			g.speechBubble(dst, sx(bedHead1X), sy(twoBedCenterY-70), sl.text)
		} else {
			g.speechBubble(dst, sx(bedHead2X), sy(twoBedCenterY-70), sl.text)
		}
		break
	}
}

// the clocks of the two player endings (readtime.go): the street, the door and the bed of each one
var (
	endWalkN2P = twoClock{base: rateEndWalk, segs: []rateSeg{{2.40, 3.81, 0.94}, {3.81, 5.50, 0.83}, {5.50, 6.40, 0.56}, {6.40, 6.60, 0.83}, {6.60, 8.90, 0.67}}}
	endWalkS2P = twoClock{base: 1, segs: []rateSeg{{1.00, 2.60, 0.70}, {2.80, 4.40, 0.70}, {6.00, 7.40, 0.61}, {7.60, 9.20, 0.70}, {11.00, 12.40, 0.61}, {12.60, 14.20, 0.70}, {16.00, 17.60, 0.70}, {17.80, 19.40, 0.70}}}
	endDoorN2P = twoClock{base: rateEndWalk, segs: []rateSeg{{0.00, 0.20, 0.86}, {0.20, 1.40, 0.74}, {1.40, 1.50, 0.86}, {1.50, 2.50, 0.62}, {2.50, 3.40, 0.56}, {3.40, 4.50, 0.67}}}
	endDoorS2P = twoClock{base: rateEndWalk, segs: []rateSeg{{0.00, 1.50, 0.67}, {1.50, 2.50, 0.62}, {2.50, 3.40, 0.56}, {3.40, 4.60, 0.84}, {4.60, 6.20, 0.58}, {6.20, 8.20, 0.83}}}
	endBedN2P  = twoClock{base: 1, segs: []rateSeg{{0.60, 2.20, 0.70}, {2.40, 4.00, 0.70}, {9.00, 10.40, 0.61}, {10.50, 11.80, 0.57}}}
	endBedS2P  = twoClock{base: 1, segs: []rateSeg{{0.60, 2.20, 0.70}, {2.40, 4.00, 0.70}, {9.00, 10.40, 0.61}, {10.50, 11.80, 0.57}, {25.01, 28.01, 0.72}}}
)

// endTwoClock: the clock of a part of the two player endings.
func endTwoClock(stage int, secret bool) twoClock {
	switch {
	case stage == endWalk && secret:
		return endWalkS2P
	case stage == endWalk:
		return endWalkN2P
	case stage == endDoor && secret:
		return endDoorS2P
	case stage == endDoor:
		return endDoorN2P
	case secret:
		return endBedS2P
	}
	return endBedN2P
}
