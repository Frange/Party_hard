package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// ROYALE, the objective card (v1.9.204): "SOBREVIVE" in big crisp letters for royaleIntroSecs seconds when the party is
// entered (not when it is retried). The game is held; the action key skips it after a first moment. Pattern of maze_intro.go.
// ---------------------------------------------------------------------------

const (
	royaleIntroSecs = 2.8
	royaleIntroMin  = 0.35
)

func (g *Game) royaleIntroBegin(retry bool) {
	if g.royale == nil || retry || thumbMode || g.fromEditor || g.walkBot || g.selftest > 0 {
		return
	}
	g.royale.introT, g.royale.introAt = royaleIntroSecs, 0
}

func (g *Game) royaleIntroTick(dt float64) bool {
	s := g.royale
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return false
	}
	if actBack.justKeys() || pauseStartPressed() {
		s.introT = 0
		return false
	}
	s.introAt += dt
	s.introT -= dt
	if s.introAt >= royaleIntroMin && (actInteract.justEither() || actAttack.justEither()) {
		s.introT = 0
	}
	return s.introT > 0
}

func (g *Game) royaleIntroLines() [3]string {
	key := actionHintFor(actInteract, 0)
	if g.is2P() {
		key += " / " + actionHintFor(actInteract, 1)
	}
	return [3]string{tr("SOBREVIVE"), fmt.Sprintf(tr("%d contra todos: sé el último en pie"), royaleCount), fmt.Sprintf(tr("Pulsa %s para empezar"), key)}
}

func (g *Game) royaleIntroRect() (Rect, [3]float64) {
	ls := g.royaleIntroLines()
	scales := [3]float64{pxScale(4), pxScale(1), pxScale(1)}
	var hs [3]float64
	mw, th := 0.0, 0.0
	for i, l := range ls {
		w, h := g.bubbleFor(l, scales[i], 0, 0, true)
		hs[i] = h
		mw = math.Max(mw, w)
		th += h
	}
	const pad, gap = 16.0, 14.0
	w, h := mw+2*pad, th+2*gap+2*pad
	return R(math.Round(screenW/2-w/2), math.Round(screenH/2-h/2), w, h), hs
}

func (g *Game) royaleIntroDraw(dst *ebiten.Image) {
	s := g.royale
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x05030a, 120))
	r, hs := g.royaleIntroRect()
	fillRect(dst, r.X, r.Y, r.W, r.H, rgba(0x08060f, 235))
	edge := rgba(0xe040a0, 255)
	fillRect(dst, r.X, r.Y, r.W, 2, edge)
	fillRect(dst, r.X, r.Y+r.H-2, r.W, 2, edge)
	fillRect(dst, r.X, r.Y, 2, r.H, edge)
	fillRect(dst, r.X+r.W-2, r.Y, 2, r.H, edge)
	ls := g.royaleIntroLines()
	scales := [3]float64{4, 1, 1}
	cols := [3]color.RGBA{rgb(0xff5a4a), rgb(0xe8e0f8), rgb(0xb8b0d0)}
	if int(s.introAt*2)%2 == 0 {
		cols[2] = rgb(0xffffff)
	}
	y := r.Y + 16
	for i, l := range ls {
		g.textInBox(dst, l, r.X+16, y, r.W-32, hs[i], cols[i], scales[i], true)
		y += hs[i] + 14
	}
}

// royaleCounter: "QUEDAN n" top centre once the card is gone.
func (g *Game) royaleCounter(dst *ebiten.Image) {
	s := g.royale
	if s != nil && thumbMode { // the miniature of the selector: the name over the crowd (tools/mkthumbs.sh)
		g.royBanner(dst, royaleTitle, rgb(0xff5a4a), 6, 34)
		return
	}
	if s == nil || g.mode != ModePlay || s.introT > 0 || s.duel.on || thumbMode || g.bandOn() {
		return
	}
	t := fmt.Sprintf(tr("QUEDAN %d"), s.alive)
	sc := pxScale(2)
	b := g.royaleCounterBox()
	fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 190))
	g.textInBox(dst, t, b.X, b.Y, b.W, b.H, rgb(0xf0d85a), sc, true)
}

// royaleCounterBox: the box of "QUEDAN n" (the markers of the players keep clear of it, royale_marker.go).
func (g *Game) royaleCounterBox() Rect {
	n := 0
	if g.royale != nil {
		n = g.royale.alive
	}
	w, h := g.bubbleFor(fmt.Sprintf(tr("QUEDAN %d"), n), pxScale(2), 8, 4, true)
	return Rect{math.Round(screenW/2 - w/2), g.royaleTopY(16), w, h}
}

// royaleTopY: the top of a box that sits at the top centre. While the big name of the party is up (titleT) the box goes
// UNDER the title and its small line with 16 px of margin (v1.9.206: "QUEDAN 600" covered the title); otherwise at minY.
func (g *Game) royaleTopY(minY float64) float64 {
	if g.titleT > 0 {
		return math.Max(minY, math.Round(g.levelTitleBottom()+16))
	}
	return minY
}
