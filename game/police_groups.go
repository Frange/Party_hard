package game

// Police types (v1.9.212): one per party, chosen by police_rowcap.go. No more turns inside a party. A party never
// changes type: policeUnit() names the unit of every call, vehicle and star rating.

// groupStat: how hard each group searches. Small steps, all in one place.
var groupStat = [...]struct {
	crew  int     // officers per vehicle (the police: 1 or 2 by the bodies found)
	sight float64 // how far they spot the player (x copRange)
	pace  float64 // how fast they walk and sweep (x copWalkSpeed / copSweepSpeed)
}{
	unitPolice:   {1, 1.00, 1.00},
	unitFBI:      {2, 1.05, 1.04},
	unitMilitary: {3, 1.10, 1.08},
	unitSWAT:     {4, 1.15, 1.12},
	unitRangers:  {5, 1.20, 1.16},
}

// dbgPoliceGroups: -unlocked N (debug) plays as if the first N groups were unlocked.
// It never touches the progress (debugFlagsActive freezes it anyway).
var dbgPoliceGroups int

func groupOK(kind int) bool { return kind >= 0 && kind < len(groupStat) }

func groupSight(kind int) float64 {
	if !groupOK(kind) {
		return 1
	}
	return groupStat[kind].sight
}

func groupPace(kind int) float64 {
	if !groupOK(kind) {
		return 1
	}
	return groupStat[kind].pace
}

// policeGroups: the star ladder of the party, 0 .. its type (so starCap = its tier).
func policeGroups() []int {
	out := make([]int, policeUnit()+1)
	for i := range out {
		out[i] = i
	}
	return out
}

// groupUnitNow: the unit that handles the case.
func (g *Game) groupUnitNow() int {
	if g.isIsland() && dbgRexKill { // -trexkill: the Power Rangers come for the T-Rex at once
		return unitRangers
	}
	return policeUnit()
}

// groupCrew: how many officers a vehicle of this group brings.
func (g *Game) groupCrew(unit int) int {
	if unit != unitPolice && groupOK(unit) {
		return groupStat[unit].crew
	}
	found := 0
	for _, b := range g.bodies {
		if b.reported && !b.carried && !b.bagged {
			found++
		}
	}
	if found >= 2 {
		return 2
	}
	return 1
}

// updatePoliceGroup: only the T-Rex debug switch still sends another unit in (the type of a party never changes).
func (g *Game) updatePoliceGroup() {
	want := g.groupUnitNow()
	if g.swatKills > 0 { // the burst of this call was fired: everybody is going back, nobody new comes (copcrew.go)
		return
	}
	if want <= g.respKind || want == g.pendingUnit || (g.pendingUnit >= 0 && g.pendingUnit > want) {
		return
	}
	working := false
	for _, c := range g.cops {
		if !c.medic && c.state != cLeave {
			working = true
			break
		}
	}
	if !working {
		return
	}
	g.escalateTo(want)
	g.announceUnit(want)
}

// starCap: the most stars there can be: the tier of the police type of the party.
func (g *Game) starCap() int { return len(policeGroups()) }

// clampStars keeps the rating (and the floor a new call starts from) inside starCap.
func (g *Game) clampStars() {
	c := g.starCap()
	if g.stars > c {
		g.stars = c
	}
	if g.starFloor > c {
		g.starFloor = c
	}
}

// starsDrawn: how many star icons the HUD drew in the last frame (drawStars; tests read it).
var starsDrawn int

// syncStars (v1.7.1, owner's bug: 1 star on the HUD while the army arrived): the stars ARE the tier of the unit that
// handles the case, on scene or already sent: police 1, FBI 2, army 3, SWAT 4, rangers 5 (the groups come strictly in
// order, so unit = stars-1 within starCap). A higher rating (located kills, VIP, countdown) sends its unit; whatever unit is committed sets the
// stars. Nobody after the player and only the local police: no star.
func (g *Game) syncStars() {
	if g.swatKills == 0 {
		if u := minI(maxI(g.stars, 1)-1, g.starCap()-1); u > maxI(g.respKind, g.pendingUnit) && g.copsWorking() {
			g.escalateTo(u)
			g.announceUnit(u)
		}
	}
	committed := maxI(g.respKind, g.pendingUnit)
	if committed > unitPolice || g.stars > 0 {
		g.stars = committed + 1
	}
	if g.stars > g.starFloor {
		g.starFloor = g.stars
	}
}

// copsWorking: some officer (not a medic) is on the case.
func (g *Game) copsWorking() bool {
	for _, c := range g.cops {
		if !c.medic && c.state != cLeave {
			return true
		}
	}
	return false
}

// starsShown: the stars the HUD shows: never fewer than the floor of the party (v1.8.1: they only go up), within starCap.
func (g *Game) starsShown() int {
	return minI(maxI(g.stars, g.starFloor), g.starCap())
}

// floorUnit: the unit that every dispatch starts from: the type of the party (comisaría: nobody comes by car).
func (g *Game) floorUnit() int {
	if g.comisariaNow() {
		return unitPolice
	}
	return policeUnit()
}
