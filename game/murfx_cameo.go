package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE BUDGIE'S CAMEO (area C, C7). On the victory screen of a party (the newspaper, ModeLevelDone) the budgie of the room crosses the
// page now and then: one victory in four (murfxCameoOdds). The newspaper fills the whole screen with text, so the bird flies along
// the torn top edge of the paper (y 2..12, where there is no text; the test renders the pages and keeps it clear), small as it is in
// the room (11 x 8, wearing its cosmetic if the save has one), from one side to the other in murfxCameoLen seconds. It never stops
// over the page and it takes no key. The roll is made once per victory screen with its own dice.
// ---------------------------------------------------------------------------

const (
	murfxCameoOdds  = 4   // 1 in 4
	murfxCameoLen   = 5.5 // seconds to cross
	murfxCameoDelay = 0.8 // seconds after the page appears
	murfxCameoY     = 2.0 // top of the bird (its wave moves it +-1)
	murfxCameoW     = 11  // the picture of the bird
	murfxCameoH     = 8
)

type murfxCameoSt struct {
	rolled, on bool
	t          float64
	dir        float64 // 1 to the right, -1 to the left
	last       int     // g.tick of the last frame
	serial     int
}

var murfxCameo murfxCameoSt

// murfxCameoForce: debug (PH_MURFX_CAMEO=1): every victory has the cameo.
var murfxCameoForce = envInt("PH_MURFX_CAMEO", 0) == 1

// murfxCameoPos: where the bird is at second t of the cameo (its top left corner); ok = it is on the screen.
func murfxCameoPos(t, dir float64) (x, y float64, ok bool) {
	u := (t - murfxCameoDelay) / murfxCameoLen
	if u < 0 || u > 1 {
		return 0, 0, false
	}
	span := float64(screenW + 2*murfxCameoW)
	if dir > 0 {
		x = -murfxCameoW + u*span
	} else {
		x = float64(screenW+murfxCameoW) - u*span
	}
	return math.Round(x), murfxCameoY + math.Round(math.Sin(u*18)), true
}

// murfxCameoRoll: a victory screen opens: does the bird come? (dice: the dice of the budgie, murfxBudSt.rnd)
func murfxCameoRoll() (on bool, dir float64) {
	dir = 1
	if murfxBud.rnd(2) == 0 {
		dir = -1
	}
	return murfxCameoForce || murfxBud.rnd(murfxCameoOdds) == 0, dir
}

// murfxCameoDraw draws the cameo over the newspaper (called by Draw in ModeLevelDone after the page).
func (g *Game) murfxCameoDraw(dst *ebiten.Image) {
	c := &murfxCameo
	if g.mode != ModeLevelDone || g.stealth || g.as == nil {
		c.rolled, c.on = false, false
		return
	}
	if !c.rolled || g.tick < c.last { // a new victory screen
		c.rolled, c.t = true, 0
		c.on, c.dir = murfxCameoRoll()
		c.serial++
	}
	dt := float64(g.tick-c.last) / 60 // the clock of the game (g.time stands still on this screen)
	if c.last == 0 || dt > 0.5 {
		dt = 1.0 / 60
	}
	c.last = g.tick
	if !c.on {
		return
	}
	c.t += dt
	x, y, ok := murfxCameoPos(c.t, c.dir)
	if !ok {
		return
	}
	f := int(c.t*14) % 4
	im := budgieFlyImg(f)
	op := &ebiten.DrawImageOptions{}
	face := 1
	if c.dir < 0 {
		face = -1
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(murfxCameoW, 0)
	}
	op.GeoM.Translate(x, y)
	dst.DrawImage(im, op)
	g.murfxBudgieHat(dst, g.murfxCosmeticNow(bedSeed()), x, y, murfxCameoW, face, true)
}
