package game

// campaignRowNow: the row (1 based, the number the party list shows) of the party being loaded or played when it is a
// party of the NORMAL campaign; 0 out of it: the RETO DE HOY (g.dc / g.challenge), the stealth mode, a test party of
// the editor, a roll of the random mode (its index is past the campaign), the island and hell (their indices are
// outside the list), a retired party started by hand, or a campaign replaced by the levels on disk (campaignCustom).
// The rules "by row" of v1.9.207 hang from it: the guest ramp of rows 1-3 (ramp.go) and the police ceiling
// (police_rowcap.go). loadLevel knows all of this before it builds the level (dailyLoad, stealthBegin, g.levelIdx).
func (g *Game) campaignRowNow() int {
	if g.dc != nil || g.challenge || g.stealth || g.fromEditor || campaignCustom || g.levelIdx < 0 || g.levelIdx >= campaignN {
		return 0
	}
	return campaignSlotOf(g.levelIdx) + 1 // a retired party has no row: -1 + 1 = 0
}

// rowRulesSet: loadLevel, once it knows which party and which mode it loads (before it builds anything): what the
// rules by row need to keep for the party.
func (g *Game) rowRulesSet() {
	g.copRowCapSet() // police_rowcap.go
	g.rampSet()      // ramp.go
}
