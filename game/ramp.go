package game

import "flag"

// ---------------------------------------------------------------------------
// THE GUEST RAMP OF THE FIRST ROWS (v1.9.207). The first party of the campaign already had 57-59 guests, the same as
// row 13: a newcomer started with the full crowd. Now the first three rows of the NORMAL campaign grow into it:
//
//	row 1 (FIESTA EN CASA)      about 25 guests at the start
//	row 2 (CRUCERO NOCTURNO)    about 35
//	row 3 (BARCELONA, the boss) about 45
//	row 4 and on                as always (59 at the start, 65 at most)
//
// Two players: the same proportion over what a two-player party has (rampScale: the 20-30 extra people count too),
// about 34-38 / 47-53 / 60-68.
//
// HOW: one number, goalMax() (cap.go), is the ceiling of everything a party counts (BAJAS x/N): the start is trimmed to
// goalMax-startRoom (trimStartTotal) and every route that adds people later (taxis, limousines, the bus, the hands of
// God, famous powers, kids, visitors, vendors...) asks guestRoom()/goalLeft(), which read it. The ramp scales that one
// number (rampGoal) and keeps fewer places for the late arrivals (rampRoom instead of goalStartRoom), so nothing can
// bring a party of row 1 back to 58: its total never passes rampStart+rampRoom. What is derived from the total (the
// stars per located kill, the stretches of the police groups, the closing time, the newspaper) follows by itself.
// The objectives of the three rows (hide 3 bodies / seen 3 times at most / poison 3 guests) do not depend on the
// crowd; ramp_test.go plays them.
//
// WHERE: only the normal campaign (campaignRowNow, campaignrow.go). Never the RETO DE HOY, the random mode, the
// stealth mode, a test party of the editor, the bonus parties, the island or hell.
//
// WHO: only a save in the BASIC mode (MODO BÁSICO, menutier.go: the story is not finished yet). The game has no
// difficulty modes ("Veterano" and "Imbatible" are trophies; MODO BRONCE / PLATA / ORO are the looks of the menu once
// the campaign, the trophies and everything are done), but those modes say who is no newcomer: from MODO BRONCE on
// (every party of the campaign won) the first rows are played again with the crowd of always, so the records a
// veteran set with 58 guests can still be beaten. rampSet (loadLevel) keeps the answer for the party.
//
// Under go test the ramp is OFF unless a test asks for it (rampInTests, ramp_test.go): hundreds of tests load the
// first party as "a normal party" and measure its crowd. Production code never asks whether it runs in a test.
// ---------------------------------------------------------------------------

// rampStart: the guests a one-player party of rows 1..3 starts with.
var rampStart = [...]int{25, 35, 45}

const (
	rampBase = goalCap - goalStartRoom // 59: what a normal one-player party starts with (cap.go trimStartTotal)
	rampRoom = 3                       // places of the target kept for the late arrivals in a ramp row (normal: goalStartRoom)
)

// rampTestsOff: set by the tests' init (ramp_flag_test.go); a test that wants the ramp clears it (rampInTests).
var rampTestsOff bool

// rampVeteran: the save is past the basic mode (MODO BRONCE and up: the story is finished), so its first rows have no
// ramp. Set by loadLevel (rampSet).
var rampVeteran bool

// dbgRamp: the debug flag -ramp N (captures; the progress is frozen like with every flag): 1 plays the first rows with
// the ramp as a save in the basic mode does, 2 without it as a veteran save does; 0 = what the save says.
var dbgRamp = flag.Int("ramp", 0, "guest ramp of rows 1-3: 1 on (as a save in the basic mode), 2 off (as a veteran save); 0 = what the save says (debug, progress frozen)")

// rampSet: loadLevel asks the mode of the save once per party (menuTier walks the whole progress).
func (g *Game) rampSet() {
	switch *dbgRamp {
	case 1:
		rampVeteran = false
	case 2:
		rampVeteran = true
	default:
		rampVeteran = g.menuTier() > tierNormal
	}
}

// rampRowOf: the ramp row (1..len(rampStart)) of campaign row r (1 based), 0 = no ramp there.
func rampRowOf(r int) int {
	if rampTestsOff || rampVeteran || r < 1 || r > len(rampStart) {
		return 0
	}
	return r
}

// rampRow: the ramp row of the party being loaded or played (0 = none: a normal party).
func (g *Game) rampRow() int {
	if isBonusIdx(g.levelIdx) {
		return 0
	}
	return rampRowOf(g.campaignRowNow())
}

// rampScale: full = the kill target of a normal party (goalMax without the ramp); the target of ramp row r: the same
// proportion of the start (full-goalStartRoom) plus the places of the late arrivals.
func rampScale(full, r int) int {
	if r < 1 || r > len(rampStart) {
		return full
	}
	start := ((full-goalStartRoom)*rampStart[r-1] + rampBase/2) / rampBase
	return minI(full, maxI(1, start)+rampRoom)
}

// rampGoal: goalMax of the party in progress, full being its normal value.
func (g *Game) rampGoal(full int) int { return rampScale(full, g.rampRow()) }

// rampGoalIcon: the same for a campaign party by its icon and ONE player (the party list, medals.go medalGoalFor).
func rampGoalIcon(icon string, full int) int {
	if campaignCustom {
		return full
	}
	i := campaignIdx(icon)
	if i < 0 || isBonusIdx(i) {
		return full
	}
	return rampScale(full, rampRowOf(campaignSlotOf(i)+1))
}

// rampCanDrop: a KEPT guest of the start (a member of a famous group, a famous face on his own, a visitor...) that a
// ramp row may leave at home. Never a performer (the DJ, the band, the boss), an invitation carrier, the arsonist, a
// kid the street rule owns, or anybody already busy with something of his own (a quirk, a partner, inside a prop).
func (g *Game) rampCanDrop(gu *Guest) bool {
	return gu != nil && gu.keep && gu.perf == "" && gu.py == nil && !gu.vipCard && !gu.out() && !kidStreet.own[gu] &&
		gu.quirk == "" && gu.partner == nil && gu.inside == nil
}

// rampTrimKept: the last step of the start trim (cap.go trimStartTotal), only in a ramp row. A normal party never
// drops a kept guest; with 45-60 people the famous groups of the start always fit. A party of 25 does not hold them
// all (three to five groups, the faces on their own and the visitors are 30-40 people), so once the plain guests are
// gone some of the kept ones stay at home too, picked with the dice of the party, until the start fits its limit.
// Whoever followed a guest that stays at home walks on his own.
func (g *Game) rampTrimKept(limit int) {
	if g.rampRow() == 0 {
		return
	}
	for len(g.guests)+len(g.guards)-g.vipStaffN() > limit {
		var cand []int
		for i, gu := range g.guests {
			if g.rampCanDrop(gu) {
				cand = append(cand, i)
			}
		}
		if len(cand) == 0 {
			return
		}
		i := cand[g.rng.Intn(len(cand))]
		gone := g.guests[i]
		g.guests = append(g.guests[:i], g.guests[i+1:]...)
		for _, o := range g.guests {
			if o.leader == gone {
				o.leader = nil
			}
		}
		for name, own := range g.famousOwned { // his famous name is free again in this party
			if own == gone {
				delete(g.famousOwned, name)
			}
		}
	}
}
