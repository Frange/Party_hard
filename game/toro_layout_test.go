package game

import "testing"

// Every layout variant (layout.go) of a bull venue leaves the forced bull a spot: variant 2 of MIAMI BEACH put the
// barrel on its only spot and the bull never came there (TestToroPropOnlyInItsVenuesAndReachable failed when the
// time-seeded layout dice picked it).
func TestToroFitsEveryLayoutVariant(t *testing.T) {
	g := partyGame(t)
	toroGlobals(t)
	saved, now := *layoutF, layoutNow
	t.Cleanup(func() { *layoutF, layoutNow = saved, now })
	toroForce = true
	for _, i := range toroVenues() {
		for v := 0; v < layoutCount(levelDefs[i].Icon); v++ {
			*layoutF = v
			for seed := int64(1); seed <= 3; seed++ {
				toroSeed, toroRng = seed*31+int64(i), nil
				g = peLoad(t, i, false)
				if layoutNow != v {
					t.Errorf("%s: variant %d not built (got %d)", levelDefs[i].Title, v, layoutNow)
				}
				if g.lvl.bullRide() == nil {
					t.Errorf("%s variant %d (seed %d): forced bull found no spot", levelDefs[i].Title, v, seed)
				}
			}
		}
	}
}
