package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LABERINTONTO, the objective card (v1.9.204): when the party is entered from the menu or the campaign (not when it is
// retried after dying or with R) big crisp letters say what to do, "MATA AL DJ", for mazeIntroSecs seconds. The game is held
// (nothing moves, the clock does not run) and the action key (interact or attack, either player) skips it after a first
// moment. The texts are the usual Spanish keys with their English twin in langDataEN.
// ---------------------------------------------------------------------------

const (
	mazeIntroSecs = 2.8
	mazeIntroMin  = 0.35 // the key that opened the party must not skip it
)

func init() {
	for k, v := range map[string]string{
		"MATA AL DJ": "KILL THE DJ",
		"Te espera en la salida, al otro lado del seto": "He waits at the exit, across the hedges",
		"Pulsa %s para empezar":                         "Press %s to start",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// mazeIntroBegin: called by startLevel after the load. retry = the same party again after dying (no card).
func (g *Game) mazeIntroBegin(retry bool) {
	if g.maze == nil || retry || g.fromEditor || g.walkBot || g.selftest > 0 {
		return
	}
	g.maze.introT, g.maze.introAt = mazeIntroSecs, 0
}

// mazeIntroTick: true while the card holds the game.
func (g *Game) mazeIntroTick(dt float64) bool {
	s := g.maze
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return false
	}
	if actBack.justKeys() || pauseStartPressed() { // leaving the party works as always
		s.introT = 0
		return false
	}
	s.introAt += dt
	s.introT -= dt
	if s.introAt >= mazeIntroMin && (actInteract.justEither() || actAttack.justEither()) {
		s.introT = 0
	}
	return s.introT > 0
}

// mazeIntroLines: the three lines of the card (translated), the key hint filled in.
func (g *Game) mazeIntroLines() [3]string {
	key := actionHintFor(actInteract, 0)
	if g.is2P() {
		key += " / " + actionHintFor(actInteract, 1)
	}
	return [3]string{tr("MATA AL DJ"), tr("Te espera en la salida, al otro lado del seto"), fmt.Sprintf(tr("Pulsa %s para empezar"), key)}
}

// mazeIntroRect: the panel of the card (centred, 16 px margins inside).
func (g *Game) mazeIntroRect() (Rect, [3]float64, [3]float64) {
	ls := g.mazeIntroLines()
	scales := [3]float64{pxScale(4), pxScale(1), pxScale(1)}
	var ws, hs [3]float64
	mw, th := 0.0, 0.0
	for i, l := range ls {
		ws[i], hs[i] = g.bubbleFor(l, scales[i], 0, 0, true)
		mw = math.Max(mw, ws[i])
		th += hs[i]
	}
	const pad, gap = 16.0, 14.0
	w, h := mw+2*pad, th+2*gap+2*pad
	return R(math.Round(screenW/2-w/2), math.Round(screenH/2-h/2), w, h), ws, hs
}

// mazeIntroDraw: dim the world a little and draw the card.
func (g *Game) mazeIntroDraw(dst *ebiten.Image) {
	s := g.maze
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x05030a, 120))
	r, _, hs := g.mazeIntroRect()
	fillRect(dst, r.X, r.Y, r.W, r.H, rgba(0x08060f, 235))
	edge := rgba(0xe040a0, 255)
	fillRect(dst, r.X, r.Y, r.W, 2, edge)
	fillRect(dst, r.X, r.Y+r.H-2, r.W, 2, edge)
	fillRect(dst, r.X, r.Y, 2, r.H, edge)
	fillRect(dst, r.X+r.W-2, r.Y, 2, r.H, edge)
	ls := g.mazeIntroLines()
	scales := [3]float64{4, 1, 1}
	cols := [3]color.RGBA{rgb(0xf0d85a), rgb(0xe8e0f8), rgb(0xb8b0d0)}
	if int(s.introAt*2)%2 == 0 {
		cols[2] = rgb(0xffffff)
	}
	y := r.Y + 16
	for i, l := range ls {
		g.textInBox(dst, l, r.X+16, y, r.W-32, hs[i], cols[i], scales[i], true)
		y += hs[i] + 14
	}
}
