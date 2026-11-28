package game

// ---------------------------------------------------------------------------
// EL INFIERNO (v1.8.2): the secret last screen after the island. Not in the campaign list, not in random mode, no
// medal, no trophy, no objective of the 25/26: it is an extra, unlocked by Murray's offer in the GOLD menu
// (Progress.HellUnlocked, menu_murray.go). One player only.
//
// The party: a few dozen creatures of hell (skeletons, demons, vampires, succubi, imps and Death: hell_art.go). Satan sits
// on his throne (hell_boss.go). When the last guest dies he gets up and hunts the player: 25 blows kill him; his first
// blow turns the player into a skeleton, the second kills (the screen restarts). Beating him ends in the final
// animation of the throne (hell_end.go) and back to the GOLD menu (finishHellToMenu).
// ---------------------------------------------------------------------------

// hellLevelIndex is the level index of hell (it lives outside levelDefs, like the island: specialJurassic = 1000).
const hellLevelIndex = 1001

// isHell: is the party being played EL INFIERNO?
func (g *Game) isHell() bool { return g.levelIdx == hellLevelIndex }

// noRandomExtras: the two secret parties (the island and hell) take none of the random extras of a party.
func (g *Game) noRandomExtras() bool {
	return g.levelIdx == specialJurassic || g.levelIdx == hellLevelIndex || g.mazeOn() || g.royaleLevelNow() || g.bonusOn() // (the maze is its own trouble: maze_play.go)
}

// startHell starts the party of hell by the normal way (called by the blood transition of the menu, by the party list
// and by the DEBUG screen).
//
// v1.9.1: hell is played by one player or by two (hell_2p.go: Satan and Satanasa) as the switch of the main menu says.
func (g *Game) startHell() {
	g.startLevel(hellLevelIndex)
}

// restoreHellPlayers: back in the main menu after the hell the DEBUG row started with 2 players: the switch is 1 again (nothing was saved).
func (g *Game) restoreHellPlayers() {
	if g.hellFromTwo { // the DEBUG row "Ir al INFIERNO con 2 jugadores" switched them on for this party only
		g.hellFromTwo, twoPlayerMode = false, false
		refreshPlayerDevices()
	}
}

// finishHellToMenu: hell is over (the final animation ended): back to the main menu. The menu stays GOLD (the best tier
// ever reached is kept in Progress.MenuTier) and the first-time GOLD popup does not repeat (Progress.DebugPrize).
func (g *Game) finishHellToMenu() {
	replay := g.hellReplayOn() // (loadLevel drops the party of hell: ask before)
	g.loadLevel(0)
	if replay { // seen again from ESCENAS / DEBUG: back to where it came from (scenes.go)
		g.leaveScene()
		return
	}
	g.mode = ModeMenu
	if g.murreyJustTold { // the code was shown at the end of hell: DEBUG is on (hell_end.go hellCodeGiven)
		g.murreyJustTold = false
		g.mainSel = 0 // the DEBUG row is the first
		g.menuMsg, g.menuMsgT = "MODO DEBUG DESBLOQUEADO", 3
	}
}

// isHellDef: is this the definition of hell? Its scenery brings its own objects, so buildLevel adds none of the usual
// street extras (phone booths, toilets, tables, cakes, poison bottles...).
func isHellDef(def *LevelDef) bool { return def != nil && def.Title == "EL INFIERNO" }
