package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PRIZE of the last party (v1.8.x): winning the ISLA NUBLADA (Parque Fiestásico, jurassic.go) gives the DEBUG mode for
// good, for as long as that save lives. Progress.DebugPrize: 0 = not won, 1 = won and the congratulations popup
// still waits (it is saved this way: if the game is closed before the player sees it, it comes out next time),
// 2 = popup seen. Old saves have 0 (the field is omitempty: the signed save does not change until it is won).
// Wiping the progress (wipeProgress) drops it with everything else. The DEBUG row of the main menu is shown while
// debugAvail() is true; the only other way in are the command line flags (-menudebug, -debugscreen).
// ---------------------------------------------------------------------------

const (
	debugPrizePending = 1
	debugPrizeSeen    = 2
)

// debugAvail: is the DEBUG row of the main menu offered? (the prize of the save, or a command line flag)
func (g *Game) debugAvail() bool { return g.debugMenu || g.progress.DebugPrize > 0 }

// grantDebugPrize: the island was won. Only the first time, and never inside a DEBUG session (its progress is a copy).
func (g *Game) grantDebugPrize() {
	if g.progress.DebugPrize != 0 || debugSnap != nil {
		return
	}
	g.progress.DebugPrize = debugPrizePending
	saveProgress(g.progress)
}

// prizeOpen: the congratulations popup is on screen (main menu, the prize waits to be seen, no DEBUG session running).
func (g *Game) prizeOpen() bool {
	return g.mode == ModeMenu && g.progress.DebugPrize == debugPrizePending && debugSnap == nil
}

// updatePrize runs the popup; true while it is open (the menu below is frozen).
func (g *Game) updatePrize() bool {
	if !g.prizeOpen() {
		g.prizeT = 0
		return false
	}
	g.time += 1.0 / 60
	g.prizeT += 1.0 / 60
	if g.prizeT < 0.6 { // the key that left the ending must not close it at once
		return true
	}
	if actConfirm.just() || actBack.just() || ebitenClick() {
		g.progress.DebugPrize = debugPrizeSeen
		saveProgress(g.progress)
		g.snd.Play("win")
		g.prizeT = 0
	}
	return true
}

// prizeLines: the text of the popup (Spanish; tr() translates it).
var prizeLines = []string{
	"Has terminado la Isla Nublada (Parque Fiestásico).",
	"Premio: el modo DEBUG queda activo SIEMPRE.",
	"Lo verás arriba en el menú principal.",
	"Vale mientras dure esta partida: si borras el progreso,",
	"desaparece con todos tus datos y estadísticas.",
}

const (
	prizeBoxX, prizeBoxY, prizeBoxW, prizeBoxH = 150.0, 110.0, 660.0, 320.0
	prizeBtnY, prizeBtnH, prizeBtnW            = 366.0, 40.0, 220.0
	prizeLineY0, prizeLineH                    = 184.0, 28.0
)

func (g *Game) drawPrize(dst *ebiten.Image) {
	if !g.prizeOpen() {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, 190))
	fillRect(dst, prizeBoxX, prizeBoxY, prizeBoxW, prizeBoxH, rgb(0x0a0c14))
	fillRect(dst, prizeBoxX, prizeBoxY, prizeBoxW, 3, rgb(0xffa030))
	fillRect(dst, prizeBoxX, prizeBoxY+prizeBoxH-3, prizeBoxW, 3, rgb(0xffa030))
	g.drawTextC(dst, "¡ENHORABUENA!", 480, prizeBoxY+22, rgb(0xffd060), 3)
	for i, s := range prizeLines {
		col := rgb(0xf4f0ff)
		if i == 1 {
			col = rgb(0xffa030)
		}
		g.drawTextC(dst, s, 480, prizeLineY0+float64(i)*prizeLineH, col, 1.4)
	}
	bx := 480 - prizeBtnW/2
	fillRect(dst, bx, prizeBtnY, prizeBtnW, prizeBtnH, shade(rgb(0x2aa060), 0.45))
	fillRect(dst, bx-3, prizeBtnY-3, prizeBtnW+6, 3, rgb(0xffffff))
	fillRect(dst, bx-3, prizeBtnY+prizeBtnH, prizeBtnW+6, 3, rgb(0xffffff))
	g.drawTextC(dst, "¡GENIAL!", 480, prizeBtnY+12, rgb(0xf4f4f4), 1.6)
}
