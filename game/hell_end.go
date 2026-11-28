package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE END OF EL INFIERNO (about 19 s): Satan has burned away and the throne is empty. The player walks up the dais
// (hesWalk), steps onto the throne and sits (hesSit); the fire rises on both sides, the sky of hell flashes with
// lightning and he turns into the new Satan: first the horns, the glowing eyes and the red skin, then bat wings that
// unfold behind him, and at the change itself the sprite of the skin "Satán" (hell_satan_skin.go: wings, horns, a sword,
// flames) takes his place (hesTransform); the new devil flaps his wings and laughs on his throne (hesHold); the screen fades
// to black (hesFade), a beat of black (hesBlack) and the COMIC FINALE of Murrey begins (hesFinale, hell_finale.go, 30 s); then, if the
// skins were won now, a card says so (hesCard) and the game goes back to the main menu, GOLD mode (finishHellToMenu), where Murrey
// tells the secret code the first time (menu_murray.go).
// The first time, the two skins "Satán" are unlocked (Progress.HellSatan). Nothing here counts for trophies, medals or the 71.
// ---------------------------------------------------------------------------

const (
	hesWalk = iota
	hesSit
	hesTransform
	hesHold
	hesFade
	hesBlack
	hesFinale // the comic finale of Murrey (hell_finale.go)
	hesCard   // the card of the new skins (only the first time)
	hesCode   // Murrey shows the secret code of DEBUG (the first time, and in a replay of the scene)
	hesStats  // the last card: the totals of the career (records_credits.go), then the menu
)

// the lengths of the stages (seconds); hesWalk lasts until he arrives
const (
	hellSitT       = 1.3
	hellTransformT = 6.2
	hellHoldT      = 1.8
	hellFadeT      = 2.2
	hellBlackT     = 0.9 // a beat of black before the finale (it used to be 4 s of black)
)

// hellNewSatanScale: the size of the new Satan on the throne (the picture of the boss is 1.0).
const hellNewSatanScale = 1.4

var hellApproach = Vec{480, 140} // where he stops in front of the dais steps before climbing

// hellApproachRed: the same, in front of the red throne (it moves left with two players).
func hellApproachRed() Vec {
	if hellTwo() {
		return Vec{hellApproach.X - hellTwinShift, hellApproach.Y}
	}
	return hellApproach
}

type hellEnd struct {
	stage  int
	t      float64
	path   []Vec
	pos    Vec // where the player is (it follows the walk, then the seat)
	flash  float64
	nextLt float64 // time of the next lightning
	ltN    int
	done   bool
	skins  bool // the two skins "Satán" were won just now (the card says so)
	did    map[string]bool
	hold   bool    // debug: the finale is frozen at e.t (captures)
	enterG float64 // ENTER does nothing until e.t passes this (the guard after a jump)
	// two players (hell_2p.go): the second one walks to the pink throne
	pos2  Vec
	path2 []Vec
}

// hidePlayer: from the moment he sits the final animation paints him itself.
func (e *hellEnd) hidePlayer() bool { return e.stage >= hesSit }

// hellEndBegin: Satan is gone: the animation starts with the player walking to the throne.
func (g *Game) hellEndBegin() {
	h, p := g.hell, g.first()
	h.phase, h.t = hpEnd, 0
	e := &h.end
	*e = hellEnd{stage: hesWalk, pos: p.pos}
	e.path = g.lvl.Path(p.pos, hellApproachRed())
	g.hellBanner("", "", 0)
	g.snd.Play("win")
	p.dead = false
	p.knockT, p.stunT = 0, 0
	if g.is2P() { // both walk to their thrones (a fallen one is up again for the end)
		p2 := g.p2
		e.pos2 = p2.pos
		e.path2 = g.lvl.Path(p2.pos, hellApproach2)
		p2.dead = false
		p2.knockT, p2.stunT = 0, 0
	}
}

func hellPathLen(from Vec, path []Vec) float64 {
	l, c := 0.0, from
	for _, q := range path {
		l += dist(c, q)
		c = q
	}
	return l
}

func (g *Game) hellEndUpdate(dt float64) {
	h, p := g.hell, g.first()
	e := &h.end
	if e.hold {
		return
	}
	e.t += dt
	if e.flash > 0 {
		e.flash -= dt
	}
	switch e.stage {
	case hesWalk:
		speed := 92.0
		if len(e.path) > 0 {
			var dir Dir
			vel := Vec{}
			m, _ := followIce(&p.pos, &vel, &dir, &e.path, speed, dt)
			p.moving = m
			p.dir = dir
			p.anim += dt * stridePhase(speed)
		}
		e.pos = p.pos
		arrived := len(e.path) == 0 || dist(p.pos, hellApproachRed()) < 3
		if g.is2P() {
			p2 := g.p2
			if len(e.path2) > 0 {
				var dir Dir
				vel := Vec{}
				m, _ := followIce(&p2.pos, &vel, &dir, &e.path2, speed, dt)
				p2.moving = m
				p2.dir = dir
				p2.anim += dt * stridePhase(speed)
			}
			e.pos2 = p2.pos
			arrived = arrived && (len(e.path2) == 0 || dist(p2.pos, hellApproach2) < 3)
		}
		if arrived {
			p.moving = false
			e.stage, e.t = hesSit, 0
			e.pos = p.pos
			if g.is2P() {
				g.p2.moving = false
				e.pos2 = g.p2.pos
			}
		}
	case hesSit:
		// he climbs onto the seat, turns and sits
		k := math.Min(1, e.t/(hellSitT*0.6))
		e.pos = Vec{p.pos.X + (hellSeatRed().X-p.pos.X)*k, p.pos.Y + (hellSeatRed().Y-p.pos.Y)*k}
		if g.is2P() {
			e.pos2 = Vec{g.p2.pos.X + (hellSeat2.X-g.p2.pos.X)*k, g.p2.pos.Y + (hellSeat2.Y-g.p2.pos.Y)*k}
		}
		if e.t >= hellSitT {
			e.stage, e.t = hesTransform, 0
			e.pos = hellSeatRed()
			e.pos2 = hellSeat2
			e.nextLt = 0.9
			g.snd.Play("thunder")
		}
	case hesTransform:
		g.hellEndEffects(dt)
		if e.t >= hellTransformT {
			e.stage, e.t = hesHold, 0
			g.snd.Play("rex_roar")
			g.shake = 1.2
			g.hellEndUnlock()
		}
	case hesHold:
		g.hellEndEffects(dt)
		if e.t >= hellHoldT {
			e.stage, e.t = hesFade, 0
		}
	case hesFade:
		g.hellEndEffects(dt)
		if e.t >= hellFadeT {
			e.stage, e.t = hesBlack, 0
		}
	case hesBlack:
		if e.t >= hellBlackT {
			e.stage, e.t, e.enterG = hesFinale, 0, hellFinaleGuard
		}
	case hesFinale:
		g.hellFinaleSounds(e)
		if (actConfirm.just() || ebitenClick()) && e.t >= e.enterG { // ENTER: the next beat (the last one ends it)
			e.t = hellFinaleNext(e.t)
			e.enterG = e.t + hellFinaleGuard
		}
		if e.t >= hellFinaleLen {
			if e.skins {
				e.stage, e.t = hesCard, 0
			} else {
				g.hellEndCode(e)
			}
		}
	case hesCard:
		if e.t >= hellFinaleCard || (e.t > hellFinaleGuard && (actConfirm.just() || ebitenClick())) {
			g.hellEndCode(e)
		}
	case hesCode:
		// Murrey types the phrase; ENTER shows it whole and the next ENTER leaves (nothing closes by itself)
		if e.t > hellFinaleGuard && (actConfirm.just() || ebitenClick()) {
			if need := g.murrayCodeTyped(murreyCodeFull[0], true); e.t < need {
				e.t = need
			} else {
				g.hellCodeGiven()
				g.hellEndLeave(e)
			}
		}
	case hesStats:
		g.hellStatsUpdate(e)
	}
}

// hellCodeWanted: does the end of hell show the card of the code? The first time (the code was never told) and in a replay of the
// scene (ESCENAS / DEBUG): winning hell again from the party list does not repeat it.
func (g *Game) hellCodeWanted() bool { return g.hellReplayOn() || !g.progress.HellTold }

// hellEndCode: the finale (and the card of the skins) is over: the card of the code, or the way out.
func (g *Game) hellEndCode(e *hellEnd) {
	if g.hellCodeWanted() {
		e.stage, e.t = hesCode, 0
		return
	}
	g.hellEndLeave(e)
}

// hellCodeGiven: Murrey has shown the code. The first time (a real game) it is remembered (Progress.HellTold: he never repeats it by
// himself) and DEBUG is ON when the player is back in the menu; the code keeps working whenever he wants. A replay changes nothing.
func (g *Game) hellCodeGiven() {
	if g.hellReplayOn() {
		return
	}
	if !g.progress.HellTold { // (saveProgress writes nothing while the progress is frozen)
		g.progress.HellTold = true
		saveProgress(g.progress)
	}
	g.konamiOn = true
	g.murreyJustTold = true
}

// hellEndLeave: the animation is over: back to the main menu (or to where a replay came from).
func (g *Game) hellEndLeave(e *hellEnd) {
	if e.done {
		return
	}
	if e.stage != hesStats { // the card of the totals comes first (records_credits.go)
		e.stage, e.t = hesStats, 0
		return
	}
	e.done = true
	g.finishHellToMenu()
}

// hellEndEffects: the fire and the lightning of the transformation (more and more as it goes).
func (g *Game) hellEndEffects(dt float64) {
	e := &g.hell.end
	p := 0.0
	switch e.stage {
	case hesTransform:
		p = e.t / hellTransformT
	default:
		p = 1
	}
	// the flames climbing on both sides of the throne
	n := int(1 + p*4)
	for i := 0; i < n; i++ {
		sg := 1.0
		if g.rng.Intn(2) == 0 {
			sg = -1
		}
		g.hellFire(Vec{hellSeatRed().X + sg*(36+g.rng.Float64()*8), hellSeat.Y - g.rng.Float64()*50}, 1)
	}
	if p > 0.5 {
		g.hellFire(Vec{hellSeatRed().X + (g.rng.Float64()-0.5)*50, hellSeat.Y - 20 - g.rng.Float64()*30}, 2)
	}
	if g.is2P() { // the pink throne burns too
		for i := 0; i < n; i++ {
			g.hellFire(Vec{hellSeat2.X + (g.rng.Float64()-0.5)*80, hellSeat2.Y - g.rng.Float64()*50}, 1)
		}
	}
	e.nextLt -= dt
	if e.nextLt <= 0 && e.stage == hesTransform {
		e.nextLt = 0.7 + g.rng.Float64()*0.8
		e.flash = 0.16
		e.ltN++
		g.shake = math.Max(g.shake, 0.4)
		g.snd.Play("thunder")
	}
	if e.stage == hesTransform && e.t > hellTransformT*0.55 && e.t-dt <= hellTransformT*0.55 { // the change itself
		e.flash = 0.35
		g.shake = 1.0
		g.snd.Play("boom")
		g.hellFire(hellSeatRed(), 30)
		if g.is2P() {
			g.hellFire(hellSeat2, 30)
		}
	}
}

// the look of the player in the transformation: 0 = as he was ... 1 = red with horns; the new Satan shows at 0.55.
func (e *hellEnd) look() (tint float64, horns int, satan bool) {
	if e.stage < hesTransform {
		return 0, 0, false
	}
	if e.stage > hesTransform {
		return 1, 4, true
	}
	p := e.t / hellTransformT
	tint = math.Min(1, math.Max(0, (p-0.12)/0.4))
	horns = int(math.Min(4, math.Max(0, (p-0.25)/0.08)))
	return tint, horns, p >= 0.55
}

// hellEndUnlock: hell was won: the two skins "Satán" go to the wardrobe (once, and only in a real game: a replay from ESCENAS or
// DEBUG, a capture flag or a frozen progress change nothing).
func (g *Game) hellEndUnlock() {
	replay := g.hellReplayOn() || progressFrozen
	if !replay {
		g.markSeen("seen_hellend")
	}
	if !replay && !g.progress.HellDone { // Satan beaten: from now on EL INFIERNO is listed in the party selector (hell_draw.go)
		g.progress.HellDone = true
		saveProgress(g.progress)
	}
	if g.progress.HellSatan {
		return
	}
	g.hell.end.skins = true
	if replay {
		return
	}
	g.progress.HellSatan = true
	syncSatanOwned(&g.progress)
	saveProgress(g.progress)
}

// drawHellEndPlayer: the player sitting on the throne (and what he turns into).
func (g *Game) drawHellEndPlayer(dst *ebiten.Image) { g.drawHellEndPlayerAt(dst, 0) }

// drawHellEndPlayerAt: player i (0, or 1 with two players: he sits on the pink throne and becomes the purple Satan).
func (g *Game) drawHellEndPlayerAt(dst *ebiten.Image, i int) {
	h := g.hell
	e := &h.end
	if h == nil || e.stage < hesSit || e.stage >= hesBlack {
		return
	}
	tint, horns, satan := e.look()
	pos, cs := e.pos, g.first().cs
	if i == 1 {
		pos, cs = e.pos2, g.p2.cs
	}
	x, y := g.wx(pos.X), g.wy(pos.Y)
	if satan {
		// the new Satan: the picture of the skin "Satán" (wings, horns, sword) with a glow and flames
		for i := 0; i < 4; i++ {
			a := uint8(26 - i*5)
			fillRect(dst, x-62-float64(i)*4, y-112-float64(i)*3, 124+float64(i)*8, 120+float64(i)*5, alphaCol(rgb(0xff4a18), a))
		}
		wingsUp := e.stage != hesHold || int(e.t*2.4)%2 == 0
		img := newSatanImg(i, satPoseSit, wingsUp)
		s := hellNewSatanScale                     // bigger than the boss: he is the master of the house now
		if u := e.revealAge(); u >= 0 && u < 0.5 { // he swells at the change
			s *= 1 + 0.5*math.Pow(1-u/0.5, 2)
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-satCX, -satFeetY-2)
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(math.Round(x+(g.rng.Float64()-0.5)*2), math.Round(y))
		dst.DrawImage(img, op)
		// flames on the horns and on the sword
		sw := s
		g.hellFlame(dst, math.Round(x+15.5*sw), y-66*sw, 14, 0.4)
		for _, sg := range []float64{-1, 1} {
			g.hellFlame(dst, math.Round(x+sg*13*sw), y-69*sw, 7, 1.1+sg)
		}
		return
	}
	// the player: sitting, tinted red more and more, with horns growing, glowing eyes and wings unfolding
	anim, phase := AnimSitRest, g.time*0.9
	img, _ := cs.img(anim, DirDown, phase)
	if e.stage == hesTransform {
		p := e.t / hellTransformT
		if w := math.Min(1, math.Max(0, (p-0.3)/0.22)); w > 0 { // the wings grow out of his back
			g.hellEndWings(dst, x, y, w)
		}
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Translate(math.Round(x), math.Round(y))
	t := float32(tint)
	op.ColorScale.Scale(1+0.5*t, 1-0.6*t, 1-0.7*t, 1)
	fillShadow(dst, x, y, 1)
	dst.DrawImage(img, op)
	if horns > 0 { // two horns sprouting from the head
		hx0, hy0 := math.Round(x), math.Round(y)-charBase+4
		for _, sg := range []float64{-1, 1} {
			for i := 0; i < horns; i++ {
				fillRect(dst, hx0+sg*float64(4+i/2)-boolF(sg < 0), hy0-float64(i), 2, 1, hx(0xe8dcb4))
			}
		}
	}
	if e.stage == hesTransform && e.t/hellTransformT > 0.35 { // the eyes light up
		hx0, hy0 := math.Round(x), math.Round(y)-charBase+12
		c := rgb(0xfff060)
		if int(e.t*12)%2 == 0 {
			c = rgb(0xffffff)
		}
		fillRect(dst, hx0-3, hy0, 2, 1, c)
		fillRect(dst, hx0+1, hy0, 2, 1, c)
	}
}

// revealAge: seconds since the new Satan appeared (negative before it).
func (e *hellEnd) revealAge() float64 {
	switch {
	case e.stage < hesTransform:
		return -1
	case e.stage == hesTransform:
		return e.t - hellTransformT*0.55
	}
	return hellTransformT*0.45 + e.t
}

// hellEndWings: dark bat wings growing behind the seated player (k from 0 to 1).
func (g *Game) hellEndWings(dst *ebiten.Image, x, y, k float64) {
	for _, sg := range []float64{-1, 1} {
		n := int(math.Round(14 * k))
		for i := 0; i < n; i++ {
			h := float64(i)*1.6 + 6
			fillRect(dst, math.Round(x+sg*(8+float64(i)*1.8)), math.Round(y-charBase+26-h*0.9), 2, math.Round(h), rgb(0x3a0a18))
			if i%4 == 3 {
				fillRect(dst, math.Round(x+sg*(8+float64(i)*1.8)), math.Round(y-charBase+26-h*0.9), 2, 3, rgb(0x8a2038))
			}
		}
	}
}

// ---- the screen over the world -----------------------------------------------------------------------

// hellEndCaptions2: the second caption of the end with two players (two owners, two thrones).
var hellEndCaptions2 = [2]string{"...y ahora tiene dos dueños.", "...and now it has two owners."}

var hellEndCaptions = [][2]string{
	{"El trono estaba vacío...", "The throne was empty..."},
	{"...y ahora tiene nuevo dueño.", "...and now it has a new owner."},
}

// drawHellEndOver: the lightning, the vignette, the captions and the fade to black.
func (g *Game) drawHellEndOver(dst *ebiten.Image) {
	h := g.hell
	e := &h.end
	switch e.stage { // the finale and what follows are whole pictures of their own
	case hesFinale:
		g.drawHellFinale(dst, e.t)
		return
	case hesCode:
		fillRect(dst, 0, 0, screenW, screenH, color.RGBA{0, 0, 0, 255})
		g.drawMurreyCodeCard(dst, e.t, murreyCodeFull[0], true)
		if e.t > hellFinaleGuard && g.murrayCodeTyped(murreyCodeFull[0], true) <= e.t && int(g.time*2)%2 == 0 {
			bw, bh := murreyStageCodeW+2*finBubPad, murrayCodeH
			g.drawText(dst, "▶", murreyStageBubX+bw-finBubPad-8, murreyStageBubY+bh-14, rgb(0xd07010), 1.3)
		}
		g.drawTextC(dst, tr("ENTER: continuar"), 480, 496, rgb(0xb8b0d0), 1)
		return
	case hesStats:
		g.drawHellStats(dst, e.t)
		return
	case hesCard:
		fillRect(dst, 0, 0, screenW, screenH, color.RGBA{0, 0, 0, 255})
		a := uint8(255 * math.Min(1, e.t/0.8))
		g.drawTextC(dst, "¡Nuevos personajes en el VESTUARIO!", 480, 226, alphaCol(rgb(0xffd890), a), 2)
		g.drawTextC(dst, "Satán rojo y Satán morado", 480, 264, alphaCol(rgb(0xff6a4a), a), 2.4)
		return
	}
	if e.flash > 0 {
		a := uint8(math.Min(1, e.flash/0.16) * 200)
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0xfff0e0), a))
	}
	// a darkening vignette while he changes
	if e.stage >= hesSit {
		k := 0.5
		if e.stage == hesSit {
			k = math.Min(1, e.t/hellSitT) * 0.5
		}
		for i := 0; i < 5; i++ {
			a := uint8(float64(70-i*12) * k)
			fillRect(dst, 0, float64(i)*14, screenW, 14, alphaCol(rgb(0x000000), a))
			fillRect(dst, 0, screenH-float64(i+1)*14, screenW, 14, alphaCol(rgb(0x000000), a))
		}
	}
	// the captions
	cap := -1
	switch e.stage {
	case hesSit:
		cap = 0
	case hesTransform:
		cap = 0
		if e.t > hellTransformT*0.55 {
			cap = 1
		}
	case hesHold, hesFade:
		cap = 1
	}
	if cap >= 0 {
		alpha := uint8(255)
		if e.stage == hesFade {
			alpha = uint8(255 * math.Max(0, 1-e.t/(hellFadeT*0.6)))
		}
		s := tr(hellEndCaptions[cap][0])
		if cap == 1 && g.is2P() {
			s = tr(hellEndCaptions2[0])
		}
		col := color.RGBA{0xff, 0xd8, 0x90, alpha}
		g.drawTextC(dst, s, 480, 456, alphaCol(rgb(0x000000), alpha), 2)
		g.drawTextC(dst, s, 480, 454, col, 2)
	}
	// the fade
	switch e.stage {
	case hesFade:
		a := uint8(255 * math.Min(1, e.t/hellFadeT))
		fillRect(dst, 0, 0, screenW, screenH, color.RGBA{0, 0, 0, a})
	case hesBlack:
		fillRect(dst, 0, 0, screenW, screenH, color.RGBA{0, 0, 0, 255})
	}
}
