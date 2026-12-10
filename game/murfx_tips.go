package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MURREY'S ADVICE ON THE WAY (area C, C4). The screens that travel to a party (the interludes: car, boat, balloon and rocket, 1 and
// 2 players; the helicopter arrival of the Cloudy Island) show, at the START, one short line of Murrey about the party they go to:
// "Murrey: Lejos de los toros." One line per playable party (murfxTipIcon / murfxTipTxt, ES / EN).
// Where: a dark band at the top centre (y 16..42), the free strip of every one of those screens (the captions, the jokes, the
// flight sign and the skip hint live at the bottom or over the heroes). When: from murfxTipFrom, fading in and out, and it is held
// back while another text owns that strip (the first titles of the helicopter arrival, in the space and on the Earth).
//
// v1.9.210: the line only comes up where there is ROOM for it. Before it was drawn at fixed seconds and every balloon pushed it away,
// so it flashed in the gaps (0.05-0.5 s). Now, at the start of a screen, the scene is looked at ahead (drawn off screen, second by
// second, noting when a text of the animation is up: murfxScan) and the line gets the first stretch of the timeline that is free of
// other texts for as long as readNeed asks (plus the fades). If there is no such stretch the line is not shown at all.
// The phrases are SHORT (25 letters at most: the longest free stretch is about 2.8 s) and only the stretch of each screen where
// there is such room is looked at (murfxTipRange), so the look ahead costs a couple of dozen drawings and not a hundred and more.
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
	animRec("tip", s)
	x, y, w, h := g.murfxTipRect(s)
	s = g.fitText(s, murfxTipScale, w-24)
	fillRect(dst, x, y, w, h, rgba(0x000000, uint8(215*al)))
	g.textInBox(dst, s, x, y, w, h, rgba(0xf4f0ff, uint8(255*al)), murfxTipScale, true) // same paper above and below the ink
}

// ---- the plan: when does the line go up on this screen --------------------------------------------------------------------------

const (
	murfxScanStep = 0.1  // seconds of the timeline between two looks ahead
	murfxMargin   = 0.02 // spare time at each end of a free stretch (the look ahead is not continuous)
)

// murfxPlanT: what is decided for one screen: the window of the timeline where the line is up (from < 0 = never).
type murfxPlanT struct {
	key        any
	lastT      float64
	from, to   float64
	scanning   bool // a look ahead is drawing the scene: the line itself stays out of it
	img        *ebiten.Image
	planned    bool
	chosenText string
}

var murfxPlan murfxPlanT

// murfxFree: the stretches [a, b) of the timeline (between lo and hi) where busy(t) is false, as a list. The ends are found to 0.01 s
// (the looks are 0.1 s apart; a stretch that is cut a little short would be one that never fits).
func murfxFree(lo, hi float64, busy func(t float64) bool) [][2]float64 {
	var out [][2]float64
	open, a := false, 0.0
	edge := func(freeT, busyT float64) float64 { // the busy second nearest to freeT, between a free sample and a busy one
		for i := 0; i < 4; i++ {
			if m := (freeT + busyT) / 2; busy(m) {
				busyT = m
			} else {
				freeT = m
			}
		}
		return freeT
	}
	prev := lo
	for t := lo; t <= hi+1e-9; t += murfxScanStep {
		if busy(t) {
			if open {
				out = append(out, [2]float64{a, edge(prev, t)})
				open = false
			}
			continue
		}
		if !open {
			open, a = true, t
			if t > lo+1e-9 { // the stretch began somewhere after the last busy sample
				a = t
				lo2, hi2 := t-murfxScanStep, t // busy at lo2, free at hi2
				for i := 0; i < 4; i++ {
					if m := (lo2 + hi2) / 2; busy(m) {
						lo2 = m
					} else {
						hi2 = m
					}
				}
				a = hi2
			}
		}
		prev = t
	}
	if open {
		out = append(out, [2]float64{a, hi + murfxScanStep})
	}
	return out
}

// murfxPick: the first free stretch where the line (text s) can be read: its real length (clock clk) must reach readNeed plus the
// margins. Returns the window [from, to] of the timeline for the line, or from < 0 when none fits.
func murfxPick(free [][2]float64, clk twoClock, s string) (from, to float64) {
	need := readNeed(s) + 0.05
	for _, f := range free {
		a, b := f[0]+murfxMargin, f[1]-murfxMargin
		if b > a && clk.span(a, b) >= need {
			return a, b
		}
	}
	return -1, -1
}

// murfxScanBusy: draws the scene (draw) off screen at second t of its timeline and says whether a text of the animation is on it.
// The counters of the animation texts and the recorder of the tests are put back as they were.
func murfxScanBusy(draw func(img *ebiten.Image)) bool {
	p := &murfxPlan
	if p.img == nil {
		p.img = ebiten.NewImage(screenW, screenH)
	}
	tk, n, rec, trec := animTick, animN, animTextRec, textRec // (the recorders of the tests must not see the look ahead)
	animTextRec, textRec = nil, nil
	animTick, animN = ebiten.Tick(), 0
	p.scanning = true
	draw(p.img)
	p.scanning = false
	busy := animBusy()
	animTick, animN, animTextRec, textRec = tk, n, rec, trec
	return busy
}

// murfxWindow: the window of the line for the screen identified by key, planned on the first call (and again when the screen restarts:
// t goes back). set puts the scene at second t, draw draws it, restore puts the scene back.
func (g *Game) murfxWindow(key any, t float64, lo, hi float64, clk twoClock, s string, set func(t float64), draw func(img *ebiten.Image), restore func()) (float64, float64) {
	p := &murfxPlan
	if p.key != key || t < p.lastT-0.5 || !p.planned {
		p.key, p.planned = key, true
		free := murfxFree(lo, hi, func(x float64) bool {
			set(x)
			return murfxScanBusy(draw)
		})
		restore()
		p.from, p.to = murfxPick(free, clk, s)
		p.chosenText = s
	}
	p.lastT = t
	return p.from, p.to
}

// murfxTipRange: the stretch of the timeline of a screen that is looked at: the only one with room for the line (found by
// measuring every screen; the look ahead still checks that it is really free). false = no room on that screen (boat, balloon,
// the arrival of two players). The ends reach past the next balloon, so that the end of the free stretch is found exactly.
func murfxTipRange(kind int, two bool) (lo, hi float64, ok bool) {
	switch {
	case kind == interCar && two:
		return 0, 1.5, true // the first balloon at 1.30 (interTwoClock runs slowly up to it)
	case kind == interCar, kind == interRocket:
		return 0, 2.2, true // the first balloon at 2.00
	case kind == 0 && !two: // the helicopter arrival (no interlude kind)
		return arrTravel + 1.5, arrTravel + 3.3, true // between "Qué vistas" and "Aterrizaje de diez"
	}
	return 0, 0, false
}

// murfxInterTip: the advice on an interlude (its time t, the party it goes to). The rocket flight ends in space with its own captions
// at the foot: the top strip is free there too.
func (g *Game) murfxInterTip(dst *ebiten.Image, in *interState) {
	if in == nil || in.next < 0 || in.next >= len(campaignLevels) || murfxPlan.scanning {
		return
	}
	p, ok := murfxTipOf(campaignLevels[in.next].icon)
	if !ok {
		return
	}
	clk := twoClock{base: interRate(in.kind)}
	if in.two {
		clk = interClock(in.kind)
	}
	lo, hi, ok := murfxTipRange(in.kind, in.two)
	if !ok {
		return
	}
	t0 := in.t
	from, to := g.murfxWindow(in, in.t, lo, hi, clk, murfxTipLine(p),
		func(x float64) { in.t = x }, func(img *ebiten.Image) { g.drawInterlude(img) }, func() { in.t = t0 })
	if from < 0 || animBusy() { // one text at a time in an animation
		return
	}
	g.murfxTipDraw(dst, campaignLevels[in.next].icon, murfxTipAlpha(in.t, from, to-from))
}

// murfxArrivalTip: the advice of the helicopter arrival at the Cloudy Island; it waits for the island part (the sign of the space and
// of the Earth use that strip first).
func (g *Game) murfxArrivalTip(dst *ebiten.Image, e *endState) {
	if e == nil || murfxPlan.scanning {
		return
	}
	a := &e.x.arr
	p, ok := murfxTipOf("jurassic")
	if !ok {
		return
	}
	lo, hi, ok := murfxTipRange(0, e.two)
	if !ok {
		return
	}
	t0 := a.t
	from, to := g.murfxWindow(a, a.t, lo, hi, twoClock{base: rateArrival}, murfxTipLine(p),
		func(x float64) { a.t = x }, func(img *ebiten.Image) { g.drawArrival(img, e) }, func() { a.t = t0 })
	if from < 0 || animBusy() {
		return
	}
	g.murfxTipDraw(dst, "jurassic", murfxTipAlpha(a.t, from, to-from))
}
