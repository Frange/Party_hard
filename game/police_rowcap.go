package game

// ---------------------------------------------------------------------------
// ONE POLICE TYPE PER SCREEN (v1.9.212, the owner). The police types no longer take turns inside a party: every party
// has ONE type from the first call to the last (same cars, same officers, stars = its tier). In the NORMAL campaign
// the type is fixed by the row of the party, in stretches of five, the hardest at the end:
//
//	rows  1-5   local police      (1 star)
//	rows  6-10  FBI               (2 stars)
//	rows 11-15  army              (3 stars)
//	rows 16-20  SWAT              (4 stars)
//	rows 21-29  Pawer Rangers     (5 stars)
//
// Out of the normal campaign (campaignRowNow = 0: RETO DE HOY, random mode, island, a test party of the editor) it is
// the hardest type the save has come to. The debug switch -unlocked N (dbgPoliceGroups) plays with the N-th type.
// Parties with their own enemies (hell, comisaría, stealth) do not use any of this.
//
// Under go test the row rule is OFF unless a test asks for it (copRowCapTestsOff): then it is the hardest type
// unlocked in the shop (police:N). Production code never asks whether it runs in a test.
// ---------------------------------------------------------------------------

// copTierFirstRow: the first campaign row (1 based) of every police type, by unit.
var copTierFirstRow = [...]int{1, 6, 11, 16, 21}

// copRowUnit: the police type of campaign row r (1 based); -1 for r <= 0 (not a party of the normal campaign).
func copRowUnit(r int) int {
	if r <= 0 {
		return -1
	}
	u := unitPolice
	for i, first := range copTierFirstRow {
		if r >= first {
			u = i
		}
	}
	return u
}

// copFixed: the type of the party in progress; -1 = the hardest one unlocked. Set by loadLevel (copRowCapSet).
var copFixed = -1

// copRowCapTestsOff: set by the tests' init (ramp_flag_test.go); a test that wants the row rule clears it.
var copRowCapTestsOff bool

// copRowCapSet: loadLevel, once it knows which party and which mode it loads.
func (g *Game) copRowCapSet() {
	copFixed = -1
	if copRowCapTestsOff {
		return
	}
	if copFixed = copRowUnit(g.campaignRowNow()); copFixed >= 0 {
		return
	}
	copFixed = unitPolice
	for u := unitFBI; u < len(groupStat) && g.copTypeOpen(u); u++ {
		copFixed = u
	}
}

// policeUnit: the one police type of the party.
func policeUnit() int {
	if dbgPoliceGroups > 0 {
		return minI(dbgPoliceGroups, len(groupStat)) - 1
	}
	if copFixed >= 0 {
		return copFixed
	}
	u := unitPolice
	for next := unitFBI; next < len(groupStat) && policeTierOpen(next); next++ {
		u = next
	}
	return u
}
