package game

// ---------------------------------------------------------------------------
// THE POLICE CEILING BY ROW (v1.9.207). The police groups are unlocked by the kills of the whole save (FBI 500, army
// 1000, SWAT 1500, Pawer Rangers 2000: trophies.go, goalcops.go) and every group the save has shares each party out in
// stretches (police_groups.go). So whoever played the most had the hardest FIRST party: the rangers in row 1.
//
// The unlock stays exactly as it was (it is a collectible: OBJETIVOS > POLICÍAS reads the save, never this file). What
// is new is a CEILING by row of the NORMAL campaign on which of the unlocked groups may come to a party:
//
//	rows  1-4   only the local police
//	rows  5-10  up to the FBI
//	rows 11-17  up to the army
//	rows 18-24  up to SWAT
//	rows 25 on  every group
//
// The ceiling never brings a group the save has not unlocked: it only cuts the list. It is applied in ONE place,
// policeGroups() (police_groups.go), which is what shares the party out (groupUnitNow), caps the stars (starCap: a
// party with two groups has two stars at most) and names the unit of a star rating (unitForStars, killer.go).
//
// Out of the normal campaign (campaignRowNow, campaignrow.go: the RETO DE HOY, the random mode, the stealth mode, the
// island, hell, a test party of the editor) nothing changes. The debug switch -unlocked N (dbgPoliceGroups) still
// plays with exactly N groups, whatever the row: it is there to look at a group in any party.
//
// Under go test the ceiling is OFF unless a test asks for it (copRowCapInTests, police_rowcap_test.go): many tests
// unlock groups and play them in the first party. Production code never asks whether it runs in a test.
// ---------------------------------------------------------------------------

// copRowCapLast: the last row (1 based) of each ceiling: 1 group up to row 4, 2 up to row 10, 3 up to 17, 4 up to 24.
var copRowCapLast = [...]int{4, 10, 17, 24}

// copRowCapFor: how many groups (1 = only the local police ... 4 = up to SWAT) may come to campaign row r (1 based);
// 0 = no ceiling (row 25 and on, or r <= 0: not a party of the normal campaign).
func copRowCapFor(r int) int {
	if r <= 0 {
		return 0
	}
	for i, last := range copRowCapLast {
		if r <= last {
			return i + 1
		}
	}
	return 0
}

// copRowCap: the ceiling of the party in progress (0 = none). Set by loadLevel (copRowCapSet), read by policeGroups.
var copRowCap int

// copRowCapTestsOff: set by the tests' init (ramp_flag_test.go); a test that wants the ceiling clears it.
var copRowCapTestsOff bool

// copRowCapSet: loadLevel, once it knows which party and which mode it loads.
func (g *Game) copRowCapSet() {
	copRowCap = 0
	if !copRowCapTestsOff {
		copRowCap = copRowCapFor(g.campaignRowNow())
	}
}

// copRowCapCut: the groups the save has unlocked, cut to the ceiling of the party.
func copRowCapCut(groups []int) []int {
	if copRowCap > 0 && len(groups) > copRowCap {
		return groups[:copRowCap]
	}
	return groups
}
