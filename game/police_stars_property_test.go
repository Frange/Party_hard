package game

import (
	"math/rand"
	"testing"
)

// v1.8.0 (owner's bug, 5th report): the stars are the tier of the unit committed in the CASE and never fall inside it;
// once a tier has been reached (army...), EVERY unit that is sent afterwards (car, helicopter, officer) is that tier or
// higher, whatever the route (witness, guard, caller, escape, hiding, reinforcement, destroyed car, burst of the army).
// Only a capture (closeCase) or a new party forgets it.
//
// Property test over random sequences of events, 1 and 2 players.
func TestPoliceCaseNeverDowngradesRandom(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	snapshotGlobals(t)
	for _, two := range []bool{false, true} {
		for _, groups := range []int{3, 5} {
			withGroups(t, groups)
			for seed := int64(1); seed <= 5; seed++ {
				policeProperty(t, two, groups, seed)
			}
		}
	}
}

func policeProperty(t *testing.T, two bool, groups int, seed int64) {
	t.Helper()
	pg := layerGame(t, two)
	pinSession(t, pg, seed)
	pinDice(t, seed)
	g := playGame(t, 0, seed)
	g.amb, g.ambT = nil, 1e9
	g.p.pos = g.lvl.Def.Start
	rnd := rand.New(rand.NewSource(seed*77 + int64(groups)))
	peakU, peakS, peakR := unitPolice, 0, unitPolice // peakR: the tier that has been ON SCENE (a pending one takes over when it arrives)
	seenVeh := map[*Vehicle]bool{}
	seenCop := map[*Cop]bool{}
	captures := closeCaseN
	_ = captures
	tag := func(i int) string {
		return "2P=" + map[bool]string{false: "no", true: "yes"}[two] + " seed " + itoa(int(seed)) + " groups " + itoa(groups) + " frame " + itoa(i)
	}
	for i := 0; i < 60*420; i++ {
		if i%60 == 0 { // one random event per second
			r := rnd.Intn(14)
			switch r {
			case 0, 1: // a murder in view and a witness who calls
				if v := victimInView(g); v != nil {
					g.killGuest(v, true)
					g.kills += 1 + rnd.Intn(4)
					g.raisePolice(v.pos, rnd.Intn(2) == 0)
				}
			case 2: // a witness phones (any guest)
				for _, gu := range g.guests {
					if !gu.out() && rnd.Intn(8) == 0 {
						g.callPolice(gu, rnd.Intn(2) == 0)
						break
					}
				}
			case 3: // a guard phones
				if len(g.guards) > 0 {
					g.callPoliceGuard(g.guards[rnd.Intn(len(g.guards))])
				}
			case 4: // the player shakes them off
				if g.policeCalled {
					policeEscape(g)
				}
			case 5: // hiding: far from everybody
				g.p.pos = g.lvl.Def.Start
			case 6: // lots of kills at once
				g.kills += 5 + rnd.Intn(15)
				if g.kills > g.total {
					g.kills = g.total
				}
			case 7: // the army fires its burst
				if g.policeCalled {
					g.swatKills = 1
				}
			case 8: // the car with its crew still inside is destroyed
				for _, v := range g.veh {
					if (v.kind == 0 || v.kind == 2) && !v.dead {
						g.vehicleDestroyed(v)
						break
					}
				}
			case 9: // an officer dies
				for _, c := range g.cops {
					if !c.medic {
						g.removeCop(c)
						break
					}
				}
			case 10: // the VIP / countdown ask for stars
				if g.policeCalled {
					g.stars = maxI(g.stars, 2+rnd.Intn(2))
					g.clampStars()
					if g.stars > g.starFloor {
						g.starFloor = g.stars
					}
					g.escalateTo(unitForStars(g.stars))
				}
			case 11: // a capture closes the case (rare)
				if rnd.Intn(4) == 0 {
					g.closeCase() // v1.8.1: the floor of the party stays: the peaks are NOT reset
				}
			}
		}
		g.updatePlay(1.0 / 60)
		if g.mode != ModePlay {
			break
		}
		captures = closeCaseN                               // (v1.8.1: a capture no longer resets the peaks)
		if g.starsShown() < peakS && g.starCap() >= peakS { // the HUD never shows fewer stars than the peak of the party
			t.Fatalf("%s: the HUD stars fell to %d under the peak %d", tag(i), g.starsShown(), peakS)
		}
		// new units must not be below the tier reached before this frame
		for _, v := range g.veh {
			if !seenVeh[v] {
				seenVeh[v] = true
				if (v.kind == 0 || v.kind == 2) && v.unit < peakU {
					t.Fatalf("%s: a vehicle of unit %d was sent after the tier %d (resp %d pending %d floor %d)", tag(i), v.unit, peakU, g.respKind, g.pendingUnit, g.starFloor)
				}
			}
		}
		for _, c := range g.cops {
			if !seenCop[c] {
				seenCop[c] = true
				if !c.medic && c.kind < peakR {
					t.Fatalf("%s: an officer of unit %d appeared after the tier %d", tag(i), c.kind, peakR)
				}
			}
		}
		for _, c := range g.cops {
			if !c.medic && c.state != cLeave && c.state != cCordon && c.kind < peakR {
				t.Fatalf("%s: unit %d working on scene below the tier %d (resp %d)", tag(i), c.kind, peakR, g.respKind)
			}
		}
		peakU = maxI(peakU, g.respKind)
		peakR = maxI(peakR, g.respKind)
		if g.policeCalled {
			peakU = maxI(peakU, g.pendingUnit)
			if g.stars > 0 && g.stars < peakS {
				t.Fatalf("%s: stars fell %d -> %d (floor %d resp %d pending %d swat %d)", tag(i), peakS, g.stars, g.starFloor, g.respKind, g.pendingUnit, g.swatKills)
			}
			if g.stars == 0 && peakU > unitPolice {
				t.Fatalf("%s: stars hidden while unit %d is committed (resp %d pending %d floor %d swat %d cops %d veh %d comis %v)", tag(i), peakU, g.respKind, g.pendingUnit, g.starFloor, g.swatKills, len(g.cops), len(g.veh), g.comisariaNow())
			}
		}
		peakS = maxI(peakS, g.stars)
		if g.starFloor < peakS-0 && g.starFloor != 0 && g.policeCalled && g.starFloor < peakS {
			t.Fatalf("%s: floor %d under the peak %d", tag(i), g.starFloor, peakS)
		}
	}
}
