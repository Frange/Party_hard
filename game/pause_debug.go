package game

import "github.com/hajimehoshi/ebiten/v2"

// ---------------------------------------------------------------------------
// DEBUG row of the PAUSE window (only while the DEBUG mode is on: g.debugAvail, debugprize.go).
//
// The DEBUG screen of the main menu (debugmode.go) reloads levels and swaps the whole progress, so it cannot be
// opened over a party that must stay loaded. This is a short list of its own with what is useful in the middle
// of a party: INVENCIBLE on / off, MATAR A TODOS, GANAR LA FIESTA, PERDER LA FIESTA and ATRÁS (Esc / ○ too:
// back to the pause window). The party stays loaded and paused, g.time does not move while the list is open.
//
// Nothing here may reach the real save: the first action takes a copy of the progress and freezes it
// (progressFrozen, like the DEBUG screen does); when the party list or the main menu are on screen again the
// copy is put back and the freeze lifted (pauseDbgWatch, called every frame from Game.Update).
// ---------------------------------------------------------------------------

const (
	pdRowGod = iota
	pdRowKill
	pdRowWin
	pdRowLose
	pdRowBack
	pdRows
)

var pauseDbgLabels = [pdRows]string{"INVENCIBLE", "MATAR A TODOS", "GANAR LA FIESTA", "PERDER LA FIESTA", "← ATRÁS"}

var (
	pauseDbgSnap       *Progress // progress as it was before the first debug action of this party
	pauseDbgPrevFrozen bool
	pauseDbgPrevImmune bool
	pauseDbgOwn        bool // this file froze the progress (and not the DEBUG screen or a flag)
)

// pauseDbgFreeze: before an action that could change the progress (kills, win, defeat).
func (g *Game) pauseDbgFreeze() {
	if pauseDbgOwn || debugSnap != nil || progressFrozen {
		return // already frozen by someone else (DEBUG screen, flag) or by us
	}
	c := cloneProgress(g.progress)
	pauseDbgSnap, pauseDbgPrevFrozen, pauseDbgOwn = &c, progressFrozen, true
	progressFrozen = true
}

// pauseDbgWatch: the party was left (list or menu on screen): the real progress comes back and nothing was saved.
func (g *Game) pauseDbgWatch() {
	if g.mode != ModeMenu && g.mode != ModeLevelSelect {
		return
	}
	if pauseDbgOwn {
		if pauseDbgSnap != nil {
			g.progress = *pauseDbgSnap
		}
		progressFrozen = pauseDbgPrevFrozen
		pauseDbgSnap, pauseDbgOwn = nil, false
		g.syncShop()
		g.applyShop()
	}
	if g.pauseDbgGodSet {
		g.dbg.immune, g.pauseDbgGodSet = pauseDbgPrevImmune, false
	}
}

func (g *Game) updatePauseDebug(in pauseInput) {
	if in.toggle || in.back {
		g.pause.dbgOpen = false
		return
	}
	if in.up {
		g.pause.dsel = (g.pause.dsel + pdRows - 1) % pdRows
	}
	if in.down {
		g.pause.dsel = (g.pause.dsel + 1) % pdRows
	}
	pick := in.ok
	moved := !g.pause.mouseSet || in.mx != g.pause.mx || in.my != g.pause.my
	g.pause.mx, g.pause.my, g.pause.mouseSet = in.mx, in.my, true
	if r := pauseRowAtSub(in.mx, in.my); r >= 0 {
		if moved {
			g.pause.dsel = r
		}
		if in.click {
			g.pause.dsel, pick = r, true
		}
	}
	if pick {
		g.pauseDebugChoose(g.pause.dsel)
	}
}

func pauseRowAtSub(mx, my int) int {
	fx, fy := float64(mx), float64(my)
	if fx < pauseRowX || fx >= pauseRowX+pauseRowW {
		return -1
	}
	for i := 0; i < pdRows; i++ {
		y := pauseDbgSubY0 + float64(i)*pauseDbgSubDY
		if fy >= y && fy < y+pauseDbgSubH {
			return i
		}
	}
	return -1
}

func (g *Game) pauseDebugChoose(row int) {
	switch row {
	case pdRowGod:
		if !g.pauseDbgGodSet {
			pauseDbgPrevImmune, g.pauseDbgGodSet = g.dbg.immune, true
		}
		g.dbg.immune = !g.dbg.immune
	case pdRowKill:
		g.pauseDbgFreeze()
		for _, gu := range g.guests {
			if !gu.out() {
				g.killGuest(gu, true)
			}
		}
	case pdRowWin:
		g.pauseDbgFreeze()
		g.pause = pauseState{}
		g.completeLevel()
	case pdRowLose:
		g.pauseDbgFreeze()
		g.pause = pauseState{}
		god, pw, im := g.god, g.powerImmune, g.dbg.immune
		g.god, g.powerImmune, g.dbg.immune = false, false, false // lose() ignores an invulnerable player
		g.lose("DEBUG")
		g.god, g.powerImmune, g.dbg.immune = god, pw, im
	case pdRowBack:
		g.pause.dbgOpen = false
	}
}

func (g *Game) drawPauseDebug(dst *ebiten.Image, py, cx float64) {
	g.drawTextC(dst, "DEBUG", cx, py+18, rgb(0xff6a8a), 3)
	for i := 0; i < pdRows; i++ {
		y := pauseDbgSubY0 + float64(i)*pauseDbgSubDY
		col := rgb(0x3fb59a)
		if i == g.pause.dsel {
			fillRect(dst, pauseRowX, y, pauseRowW, pauseDbgSubH, rgb(0x2a1a4a))
			fillRect(dst, pauseRowX, y, pauseRowW, 2, rgb(0xffffff))
			fillRect(dst, pauseRowX, y+pauseDbgSubH-2, pauseRowW, 2, rgb(0xffffff))
			col = rgb(0xff6a8a)
		}
		s := tr(pauseDbgLabels[i])
		if i == pdRowGod {
			s += ": " + tr(map[bool]string{true: "SÍ", false: "NO"}[g.dbg.immune])
		}
		g.textInBox(dst, s, pauseRowX, y, pauseRowW, pauseDbgSubH, col, 2, true)
	}
}
