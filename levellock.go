package main

// v1.4.1: the parties not reached yet keep their secret. In the party list (drawLevelSelect, draw.go) a locked row
// shows only "???", a lock and a plain dark icon: no number, no name, no subtitle, no medal line. The save does
// not change: only what is painted. The random mode plays the venues of the parties already open (randomPool),
// never a reroll of one not reached yet (its title card would give the name away).

// lockedPartyLabel: the text of a hidden row (the same in ES and EN).
const lockedPartyLabel = "???"

// partyReached: campaign party idx can be played already (the save's Unlocked; retired ones are never listed).
func (g *Game) partyReached(idx int) bool {
	return idx >= 0 && idx < g.progress.Unlocked && idx < campaignLen() && !campaignRetired(idx)
}

// randomRollOf: the campaign party whose venue the random-mode level j rerolls (same kind and title, campaign.go
// builtinLevels), or -1 for a venue that is not in the campaign (PUB, PLAZA EUROPEA, CENTRO COMERCIAL...).
func randomRollOf(j int) int {
	if j < 0 || j >= len(levelDefs) {
		return -1
	}
	t := levelDefs[j].Title
	for i, e := range campaignLevels {
		if e.kind != "" && e.title == t {
			return i
		}
	}
	return -1
}

// randomPool: the random-mode levels that can come out now: the extra venues and the rerolls of the parties
// already reached.
func (g *Game) randomPool() []int {
	var out []int
	for j := campaignN; j < len(levelDefs); j++ {
		if c := randomRollOf(j); c < 0 || g.partyReached(c) {
			out = append(out, j)
		}
	}
	return out
}
