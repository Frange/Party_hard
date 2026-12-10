package game

import (
	"math/rand"
	"testing"
)

// The user (v1.4.1): "las fiestas se vuelven ENORMES; he tenido que matar a 92 personas para ganar un escenario.
// Dijimos máximo 65-70 y NO se puede superar". The 92 came from the big-crowd parties (cap.go bigCrowd: funfair,
// festival, snow), whose kill target was 65+30 = 95 with one player. Now every target goes through totalCap()
// (cap.go): 70 with one player, 95 with two. This test plays every campaign party, one and two players, with the
// party events at their normal pace and with -fastevents plus every arrival route forced again and again, and
// checks the hard ceiling on g.total (BAJAS x/N), whatever goalMax says.

// capTotalGame: a real party loaded headless (like playGame), for one or two players.
func capTotalGame(t *testing.T, level int, seed int64, two bool) *Game {
	t.Helper()
	g := layerGame(t, two)
	god, rng := g.god, g.rng
	t.Cleanup(func() {
		g.god, g.rng = god, rng
		g.cops, g.veh, g.bodies = nil, nil, nil
		g.policeCalled, g.pendingCar, g.pendingUnit, g.pendingAmb = false, -1, -1, -1
		g.ambCalled, g.callerGuest, g.callerGuard = false, nil, nil
		g.mode = ModeMenu
	})
	g.rng = rand.New(rand.NewSource(seed))
	g.loadLevel(level)
	g.rng = rand.New(rand.NewSource(seed))
	g.mode = ModePlay
	g.titleT = 0
	g.god = true
	g.time = 30
	return g
}

type capTotalRun struct{ total, live, made int }

// capTotalPlay: a kill every 2 s; with forced, every arrival route is also pushed (killTargetStress's list).
func capTotalPlay(g *Game, secs float64, forced bool) (r capTotalRun) {
	note := func() {
		r.total = maxI(r.total, g.total)
		r.live = maxI(r.live, g.guestLive())
		r.made = maxI(r.made, len(g.guests))
	}
	note()
	for i := 0; i < int(secs*60) && g.mode == ModePlay; i++ {
		g.updatePlay(1.0 / 60)
		switch {
		case i%120 == 0:
			for _, gu := range g.guests {
				if !gu.out() && gu.perf == "" && gu.py == nil {
					g.killGuest(gu, true)
					break
				}
			}
		case !forced:
		case i%120 == 30:
			for k := 0; k < 4; k++ {
				g.addGuestAt(g.lvl.RandomRoam(g.rng))
			}
		case i%120 == 50:
			g.forceEv = evGod + 1
		case i%120 == 70:
			g.powerFamous()
			g.pwFamAt = -999
		case i%120 == 90:
			g.startTheme(&Event{})
		case i%120 == 100:
			g.limoArrives(&Vehicle{alt: 1 + g.rng.Intn(6)})
		case i%120 == 110:
			g.addKidAt("sam_sam", g.lvl.RandomRoam(g.rng))
		}
		note()
	}
	return r
}

func TestGuestTotalNeverExceedsCap(t *testing.T) {
	n := killTargetLevels(t)
	fe, fz := fastEv, progressFrozen
	t.Cleanup(func() { fastEv, progressFrozen = fe, fz })
	progressFrozen = true
	secs := 90.0
	if testing.Short() {
		secs = 30
	}
	for _, two := range []bool{false, true} {
		ceiling := totalCapOne
		if two {
			ceiling = totalCapTwo
		}
		var worst capTotalRun
		worstName := ""
		for _, forced := range []bool{false, true} {
			fastEv = forced
			for i := 0; i < n; i++ {
				if campaignLevels[i].retired {
					continue
				}
				g := capTotalGame(t, i, int64(101+i*7)+map[bool]int64{false: 0, true: 3}[forced], two)
				if g.lvl.Def.Title == royaleTitle { // 300 people on purpose: the user's explicit exception (royale_play.go)
					continue
				}
				ceil := ceiling
				if g.lvl.Def.Icon == wallyIcon { // WALLY: the user's explicit exception (+30 guests), checked against its own ceiling (wally_crowd.go)
					ceil = wallyCrowdMax(two)
				}
				if g.goalMax() > ceiling {
					t.Errorf("L%02d %s two=%v: goalMax %d above the ceiling %d", i+1, g.lvl.Def.Title, two, g.goalMax(), ceiling)
				}
				r := capTotalPlay(g, secs, forced)
				if r.total > ceil {
					t.Errorf("L%02d %s two=%v forced=%v: g.total reached %d (ceiling %d)", i+1, g.lvl.Def.Title, two, forced, r.total, ceil)
				}
				if r.total > worst.total {
					worstName = g.lvl.Def.Title
				}
				worst.total, worst.live, worst.made = maxI(worst.total, r.total), maxI(worst.live, r.live), maxI(worst.made, r.made)
			}
		}
		t.Logf("two=%v: max g.total %d (%s), max live %d, max guests created %d, ceiling %d", two, worst.total, worstName, worst.live, worst.made, ceiling)
	}
}
