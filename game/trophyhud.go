package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// The trophy counter in the top right corner (main menu and levels) while there
// are trophies left to win. Inside a level it turns see-through when the player
// walks under it, like the tall props do. Clicking it pauses the game and opens
// a window with every trophy and its progress.
// ---------------------------------------------------------------------------

const (
	trophyHudW, trophyHudH = 92.0, 24.0
	trophyHudX, trophyHudY = float64(960) - trophyHudW - 16, 16.0 // 16 px from the screen edges
	trophyCloseX           = 900.0                                // the close button of the window
	trophyCloseY           = 66.0
)

// trophyHudShown: menu and levels, ALWAYS (v1.8.1: it used to vanish once every trophy was won; with 72/72 it stays,
// in gold: trophyHudDone).
func (g *Game) trophyHudShown() bool {
	if g.iconMode {
		return false
	}
	return g.mode == ModeMenu || g.mode == ModePlay
}

// trophyHudDone: every trophy of the list is won (the counter reads 72/72 and turns gold).
func (g *Game) trophyHudDone() bool { return g.trophyCount() >= trophyMainTotal() }

// updateTrophyHud handles the click on the counter and the window. It returns true while the
// window is open: the rest of the frame is skipped, which is what pauses the game.
func (g *Game) updateTrophyHud() bool {
	if g.trophyOv {
		if !g.trophyHudShown() && g.mode != ModeMenu && g.mode != ModePlay {
			g.trophyOv = false
			return false
		}
		if g.updateGoalDetail() { // the detail window over the list (goal_detail.go)
			return true
		}
		g.updateTrophyList()
		if mouseClickFn() {
			mx, my := mouseCursorFn()
			fx, fy := float64(mx), float64(my)
			outside := fx < 230 || fx > 930 || fy < 56 || fy > 496
			onX := fx >= trophyCloseX && fx <= trophyCloseX+22 && fy >= trophyCloseY-4 && fy <= trophyCloseY+18
			if outside || onX {
				g.trophyOv = false
			}
		}
		if actBack.just() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.trophyOv = false
		}
		return true
	}
	if !g.trophyHudShown() {
		return false
	}
	// see-through while the player is in that corner of the screen
	tgt := 1.0
	if g.mode == ModePlay && !g.cornerInBand() {
		sx, sy := g.wx(g.p.pos.X), g.wy(g.p.pos.Y)
		if sx > trophyHudX-30 && sx < trophyHudX+trophyHudW+30 && sy > trophyHudY-10 && sy < trophyHudY+trophyHudH+46 {
			tgt = 0.3
		}
	}
	g.trophyHudA += (tgt - g.trophyHudA) * 0.2
	if mouseClickFn() {
		mx, my := mouseCursorFn()
		fx, fy := float64(mx), float64(my+g.cornerDY())
		if r := g.trophyRect(); fx >= r.X && fx <= r.X+r.W && fy >= r.Y && fy <= r.Y+r.H {
			g.trophyOv = true
			g.trophySel, g.trophyScroll = 0, 0
			return true
		}
	}
	return false
}

func (g *Game) drawTrophyHud(dst *ebiten.Image) {
	if g.trophyHudShown() {
		if g.trophyHudA <= 0 {
			g.trophyHudA = 1
		}
		a := g.trophyHudA
		mx, my := mouseCursorFn()
		my += g.cornerDY()
		r := g.trophyRect()
		hot := float64(mx) >= r.X && float64(mx) <= r.X+r.W && float64(my) >= r.Y && float64(my) <= r.Y+r.H
		focus := g.mode == ModeMenu && g.cornerSel == cornerTrophy
		hot = hot || focus
		cd := g.cornerImg(dst)
		bg := rgba(0x05070e, uint8(190*a))
		edge := rgba(0x6a4ab0, uint8(200*a))
		numCol := rgba(0xf0e060, uint8(255*a))
		if g.trophyHudDone() { // every trophy won: the counter turns gold
			bg, edge, numCol = rgba(0x2a1e04, uint8(205*a)), rgba(0xffd860, uint8(235*a)), rgba(0xfff0a0, uint8(255*a))
		}
		if hot && a > 0.9 {
			bg = rgba(0x2a1a4a, 220)
		}
		fillRect(cd, r.X, r.Y, r.W, r.H, bg)
		fillRect(cd, r.X, r.Y, r.W, 1, edge)
		fillRect(cd, r.X, r.Y+r.H-1, r.W, 1, edge)
		if focus {
			drawCornerRing(cd, r.X, r.Y, r.W, r.H)
		}
		cup := rgba(0xe8c040, uint8(255*a))
		x, y := r.X+8, r.Y+5
		tx, ty, sc := r.X+30, r.Y+5, 1.3
		if g.cornerInBand() { // the narrow counter of the band
			x, y, tx, ty, sc = r.X+6, r.Y+8, r.X+22, r.Y+8, 1.0
		}
		filledEllipse(cd, x+7, y+5, 6, 5, cup)
		fillRect(cd, x+1, y, 12, 6, cup)
		fillRect(cd, x+5, y+9, 3, 4, cup)
		fillRect(cd, x+2, y+13, 9, 2, cup)
		fillRect(cd, x-1, y+1, 2, 4, cup)
		fillRect(cd, x+13, y+1, 2, 4, cup)
		txt := fmt.Sprintf("%d/%d", g.trophyCount(), trophyMainTotal())
		g.drawText(cd, txt, tx, ty, numCol, sc)
		g.drawTrophyOptBar(cd, a) // the optional 2-player trophies: a thin teal bar (trophies_opt.go)
	}
	if g.trophyOv {
		fillRect(dst, 0, 0, float64(screenW), float64(screenH), rgba(0x000000, 170))
		g.drawTrophyPanel(dst)
		fillRect(dst, trophyCloseX, trophyCloseY-4, 22, 22, rgba(0x6a1a2a, 230))
		g.drawTextC(dst, "X", trophyCloseX+11, trophyCloseY, rgb(0xffd0d8), 1.3)
		_ = math.Pi
		g.drawGoalDetail(dst)
	}
}
