package game

import "fmt"

// DEBUG > TÍTULOS: to see each of the 30 opening titles (title_variants.go). One row chooses the number (◄ ►, Enter plays it)
// and another plays a random one the way the program would pick it. Nothing is saved: the file of the last title is only
// written by a real start of the program (titlepick.go), and the DEBUG session freezes the progress.

var titleDebugSel = 1 // the title the row shows

func (g *Game) titleDebugRows() []debugRow {
	noVal := func() string { return "" }
	pick := stepRow("Título de arranque (◄ ► elige, Enter lo ve)",
		func() string { return fmt.Sprintf("◄ %d. %s ►", titleDebugSel, tr(titleVarOf(titleDebugSel).es)) },
		func() { g.debugBegin(); g.startTitleVar(titleDebugSel, ModeDebug) },
		func(dir int) { titleDebugSel = (titleDebugSel-1+dir+titleVariantN)%titleVariantN + 1 })
	pick.page = dbgPgTitle
	return []debugRow{pick, {"Ver uno al azar (sin guardar)", noVal, func() {
		g.debugBegin()
		g.startTitleVar(pickTitleVariant(titleDebugSel, titleRand), ModeDebug)
	}, dbgPgTitle}}
}
