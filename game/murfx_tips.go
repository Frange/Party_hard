package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MURREY'S ADVICE ON THE WAY (area C, C4). The screens that travel to a party (the interludes: car, boat, balloon and rocket, 1 and
// 2 players; the helicopter arrival of the Cloudy Island) show, at the START, one short line of Murrey about the party they go to:
// "Murrey: En esta no te acerques a los toros." One line per playable party (murfxTipIcon / murfxTipTxt, ES / EN).
// Where: a dark band at the top centre (y 16..42), the free strip of every one of those screens (the captions, the jokes, the
// flight sign and the skip hint live at the bottom or over the heroes). When: from murfxTipFrom, fading in and out, and it is held
// back while another text owns that strip (the first titles of the helicopter arrival, in the space and on the Earth).
// ---------------------------------------------------------------------------

const (
	murfxTipY     = 16.0 // top of the band (>= 16 px from the edge)
	murfxTipH     = 26.0
	murfxTipFrom  = 1.0 // seconds from the start of a screen
	murfxTipLen   = 4.0 // how long it is up (with the fades)
	murfxTipFade  = 0.4
	murfxTipScale = 1.5
)

// murfxTipOf: Murrey's advice for the party with this icon (campaign.go).
func murfxTipOf(icon string) ([2]string, bool) {
	for i, ic := range murfxTipIcon {
		if ic == icon && i < len(murfxTipTxt) {
			return murfxTipTxt[i], true
		}
	}
	return [2]string{}, false
}

// murfxTipAlpha: how visible it is at second t of a screen that gives it the window [from, from+length].
func murfxTipAlpha(t, from, length float64) float64 {
	if t < from || t > from+length {
		return 0
	}
	return clampF((t-from)/murfxTipFade, 0, 1) * (1 - clampF((t-(from+length-murfxTipFade))/murfxTipFade, 0, 1))
}

// murfxTipLine: the whole text of the band, in the language of the screen.
func murfxTipLine(p [2]string) string {
	return tr("Murrey") + ": " + pickLang(p)
}

// murfxTipRect: where the band goes (x, y, w, h) for a line of text; wide texts are cut to the room between the margins (>= 16 px).
func (g *Game) murfxTipRect(s string) (x, y, w, h float64) {
	w = math.Min(math.Round(g.textW(s, murfxTipScale))+24, screenW-32)
	return math.Round(screenW/2 - w/2), murfxTipY, w, murfxTipH
}

// murfxTipDraw draws the band for the party with that icon at alpha al (0..1).
func (g *Game) murfxTipDraw(dst *ebiten.Image, icon string, al float64) {
	p, ok := murfxTipOf(icon)
	if !ok || al <= 0 {
		return
	}
	s := murfxTipLine(p)
	x, y, w, h := g.murfxTipRect(s)
	s = g.fitText(s, murfxTipScale, w-24)
	fillRect(dst, x, y, w, h, rgba(0x000000, uint8(215*al)))
	g.textInBox(dst, s, x, y, w, h, rgba(0xf4f0ff, uint8(255*al)), murfxTipScale, true) // same paper above and below the ink
}

// murfxInterTip: the advice on an interlude (its time t, the party it goes to). The rocket flight ends in space with its own captions
// at the foot: the top strip is free there too.
func (g *Game) murfxInterTip(dst *ebiten.Image, in *interState) {
	if in == nil || in.next < 0 || in.next >= len(campaignLevels) {
		return
	}
	g.murfxTipDraw(dst, campaignLevels[in.next].icon, murfxTipAlpha(in.t, murfxTipFrom, murfxTipLen))
}

// murfxArrivalTip: the advice of the helicopter arrival at the Cloudy Island; it waits for the island part (the sign of the space and
// of the Earth use that strip first).
func (g *Game) murfxArrivalTip(dst *ebiten.Image, t float64) {
	g.murfxTipDraw(dst, "jurassic", murfxTipAlpha(t, arrTravel+0.6, 2.6))
}
