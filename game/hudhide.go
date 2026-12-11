package game

import "github.com/hajimehoshi/ebiten/v2"

// ---------------------------------------------------------------------------
// The HUD panel (top left) is shown, and fades out while a PLAYER is near it (hudHideGap around it; it comes back only
// past hudHideOut), so that it never covers the one you control; meanwhile only the kill count stays (hudsize.go). Only
// the players count (owner, v1.1.1): the top left corner of every party is full of guests, and when every guest, cop or
// animal hid it the panel was never seen (v1.1.0 bug). The draw of the players (drawPlayerOne, drawPrisoner) arms
// hudTouch around their own sprite (hudPlayerDraw); updateHUD (stepHide) turns that into a short fade (hudFadeT) with a
// minimum time before the panel may come back (hudHoldT). The notes of the column under the panel (ambulance line /
// notice box) follow the same fade. Nothing here touches the game logic.
// ---------------------------------------------------------------------------

const (
	hudFadeT   = 0.15 // seconds to go from shown to hidden and back
	hudHoldT   = 0.25 // seconds without any character over the panel before it comes back
	hudHideGap = 68.0 // a player this near the panel hides it (v1.9.210: it was 6, "almost on the edge")
	hudHideOut = 84.0 // and it only comes back once he is this far (hysteresis: no flicker at the edge)
)

// hudHideRect: the screen box that hides the panel when a character touches it (panel + safety margin).
func (g *Game) hudHideRect() (x0, y0, x1, y1 float64) {
	b := g.hud.bottom
	if b < hudY+hudCurBaseH()+3 {
		b = hudY + hudCurBaseH() + 3
	}
	gap := hudHideGap
	if g.hud.hide > 0 || g.hud.hold > 0 {
		gap = hudHideOut
	}
	return hudX - gap, hudY - gap, hudX + hudCurW() + gap, b - 3 + gap
}

// hudTouch: a character is drawn in the screen box (x0,y0)-(x1,y1). Called by drawActor/drawLying; it counts only
// while a player is being drawn (g.hud.armed, see hudPlayerDraw): guests, cops, animals... never hide the panel.
func (g *Game) hudTouch(x0, y0, x1, y1 float64) {
	if !g.hud.armed || g.mode != ModePlay {
		return
	}
	if len(g.hud.boxes) < 8 { // where the players are (with the streak label under the feet): hudMiniRect
		g.hud.boxes = append(g.hud.boxes, Rect{x0, y0, x1 - x0, y1 - y0 + 14})
	}
	rx0, ry0, rx1, ry1 := g.hudHideRect()
	if x0 < rx1 && x1 > rx0 && y0 < ry1 && y1 > ry0 {
		g.hud.hit = true
	}
}

// hudPlayerDraw runs fn (the draw of one player) with hudTouch armed, so that his sprite may hide the panel.
func (g *Game) hudPlayerDraw(fn func()) {
	prev := g.hud.armed
	g.hud.armed = true
	defer func() { g.hud.armed = prev }()
	fn()
}

func (h *hudState) stepHide(dt float64) {
	if h.hit {
		h.hold = hudHoldT
		h.hit = false
	} else if h.hold > 0 {
		h.hold -= dt
	}
	step := dt / hudFadeT
	if h.hold > 0 {
		h.hide = min(1, h.hide+step)
	} else {
		h.hide = max(0, h.hide-step)
	}
}

// hudAlpha: 1 shown ... 0 hidden. Outside the party itself (results, lose screen, pause window) it is always shown.
func (g *Game) hudAlpha() float64 {
	if g.mode != ModePlay || g.pause.open || g.bandOn() { // the band never hides: nobody walks under it
		return 1
	}
	return 1 - g.hud.hide
}

// withHudFade paints with fn on dst at the HUD alpha: directly when shown, not at all when hidden, through a
// screen-sized buffer (made once) while it fades.
func (g *Game) withHudFade(dst *ebiten.Image, fn func(*ebiten.Image)) {
	g.withAlpha(dst, g.hudAlpha(), fn)
}

// withAlpha paints with fn on dst at alpha a (see withHudFade).
func (g *Game) withAlpha(dst *ebiten.Image, a float64, fn func(*ebiten.Image)) {
	switch {
	case a >= 1:
		fn(dst)
	case a <= 0:
	default:
		if g.hudBuf == nil {
			g.hudBuf = ebiten.NewImage(screenW, screenH)
		}
		g.hudBuf.Clear()
		fn(g.hudBuf)
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(float32(a))
		dst.DrawImage(g.hudBuf, op)
	}
}
