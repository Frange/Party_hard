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
	return g.levelIdx == specialJurassic || g.levelIdx == hellLevelIndex
}

// startHell starts the party of hell by the normal way (called by the blood transition of the menu, by the party list
// and by the DEBUG screen).
//
// v1.9.1: hell is for ONE brave soul. Started from the 2-player menu it is played by player 1 alone: the switch goes to 1
// player in memory only (never saved) and comes back when the main menu shows again (restoreHellPlayers).
func (g *Game) startHell() {
	if twoPlayerMode {
		g.hellFromTwo, twoPlayerMode = true, false
	}
	g.startLevel(hellLevelIndex)
}

// restoreHellPlayers: back in the main menu after a hell played from the 2-player menu: the switch is 2 again (nothing was saved).
func (g *Game) restoreHellPlayers() {
	if g.hellFromTwo {
		g.hellFromTwo, twoPlayerMode = false, true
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
}

// isHellDef: is this the definition of hell? Its scenery brings its own objects, so buildLevel adds none of the usual
// street extras (phone booths, toilets, tables, cakes, poison bottles...).
func isHellDef(def *LevelDef) bool { return def != nil && def.Title == "EL INFIERNO" }
