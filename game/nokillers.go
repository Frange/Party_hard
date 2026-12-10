package game

// ---------------------------------------------------------------------------
// NO SPECIAL KILLERS in the special parties (user, 2026-11-30, v1.9.208). The hearse / helicopter killer (killer.go
// spawnSlasher), the time guarantee and the extra killers (killermulti.go), the debug flags (-killer / -killers) and the power
// of the shop all go through spawnSlasher, so ONE gate there (and in killerDue / killerExtrasOK, so no plan is rolled either)
// keeps them out of: WALLY, the maze, ALL AGAINST YOU, the BATTLE ROYAL and EL INFIERNO. By the definition of the party, not by
// the state: the plan is rolled in loadLevel before those states exist.
// ---------------------------------------------------------------------------

// noSlashers: the party in course takes no special killer.
func (g *Game) noSlashers() bool {
	if g.lvl == nil || g.lvl.Def == nil {
		return false
	}
	return isBonusIcon(g.lvl.Def.Icon) || g.royaleLevelNow() || g.isHell() || g.mazeOn()
}
