package game

import (
	"math/rand"
	"testing"
)

// rampLoad: campaign row (1 based) loaded headless as a NORMAL campaign party with the guest ramp on, one or two
// players, the dice pinned.
func rampLoad(t *testing.T, row int, seed int64, two bool) *Game {
	t.Helper()
	killTargetLevels(t) // the whole campaign in levelDefs, the campaign boss off (put back)
	rampInTests(t)
	pinDice(t, seed)
	idx := campaignAtSlot(row - 1)
	if idx < 0 {
		t.Fatalf("no campaign party in row %d", row)
	}
	g := capTotalGame(t, idx, seed, two)
	return g
}

// The number of guests by row: one player starts rows 1, 2 and 3 with about 25, 35 and 45 people and row 4 with the
// crowd of always; two players keep the same proportion over their bigger party. The kill target (goalMax) of a ramp
// row is its start plus rampRoom places.
func TestRampGuestsPerRow(t *testing.T) {
	want1 := []int{25, 35, 45}
	for _, two := range []bool{false, true} {
		for row := 1; row <= 4; row++ {
			lo, hi := 1<<30, 0
			for seed := int64(1); seed <= 6; seed++ {
				g := rampLoad(t, row, seed*31+int64(row), two)
				n := g.total
				lo, hi = minI(lo, n), maxI(hi, n)
				full := minI(goalCap+g.twoExtra, g.totalCap()) // what this party would count without the ramp
				switch {
				case row <= 3 && !two:
					if n < want1[row-1]-2 || n > want1[row-1] {
						t.Errorf("row %d seed %d, 1 player: starts with %d, want about %d", row, seed, n, want1[row-1])
					}
					if g.goalMax() != want1[row-1]+rampRoom {
						t.Errorf("row %d, 1 player: kill target %d, want %d", row, g.goalMax(), want1[row-1]+rampRoom)
					}
				case row <= 3 && two:
					start := ((full-goalStartRoom)*want1[row-1] + rampBase/2) / rampBase
					if g.goalMax() != start+rampRoom {
						t.Errorf("row %d, 2 players (extra %d): kill target %d, want %d", row, g.twoExtra, g.goalMax(), start+rampRoom)
					}
					if n < start-2 || n > start {
						t.Errorf("row %d seed %d, 2 players (extra %d): starts with %d, want about %d", row, seed, g.twoExtra, n, start)
					}
					// the same proportion as one player (25/59, 35/59, 45/59) over the two-player start, within a guest
					if d := n*rampBase - (full-goalStartRoom)*want1[row-1]; d > rampBase || d < -3*rampBase {
						t.Errorf("row %d, 2 players: %d of %d is not the proportion %d/%d", row, n, full-goalStartRoom, want1[row-1], rampBase)
					}
				default: // row 4: as always
					if g.goalMax() != full {
						t.Errorf("row 4 two=%v: kill target %d, want %d (no ramp)", two, g.goalMax(), full)
					}
					if n < 45 || n > full-goalStartRoom {
						t.Errorf("row 4 two=%v seed %d: starts with %d, want 45..%d as always", two, seed, n, full-goalStartRoom)
					}
				}
				if g.rampRow() != map[bool]int{true: row, false: 0}[row <= 3] {
					t.Errorf("row %d: rampRow %d", row, g.rampRow())
				}
				if n > g.goalMax()-g.startRoom() {
					t.Errorf("row %d two=%v: starts with %d, over the start limit %d", row, two, n, g.goalMax()-g.startRoom())
				}
				if g.guestLive() > g.guestCap() {
					t.Errorf("row %d: %d guests alive over the live cap %d", row, g.guestLive(), g.guestCap())
				}
			}
			t.Logf("two=%v row %d (%s): starts with %d..%d", two, row, levelDefs[campaignAtSlot(row-1)].Title, lo, hi)
		}
	}
}

// The ramp is of the NORMAL campaign only: the RETO DE HOY, the stealth mode, a test party of the editor, a roll of
// the random mode, the island, hell and the bonus parties keep the numbers of always; and with the switch of the tests
// off nothing changes at all.
func TestRampOnlyInTheNormalCampaign(t *testing.T) {
	g := rampLoad(t, 1, 5, false)
	prev := struct {
		dc         *dailyChallenge
		ch, st, ed bool
		idx        int
	}{g.dc, g.challenge, g.stealth, g.fromEditor, g.levelIdx}
	t.Cleanup(func() {
		g.dc, g.challenge, g.stealth, g.fromEditor, g.levelIdx = prev.dc, prev.ch, prev.st, prev.ed, prev.idx
	})
	house := g.levelIdx
	if g.rampRow() != 1 || g.goalMax() != rampStart[0]+rampRoom || g.startRoom() != rampRoom {
		t.Fatalf("row 1: rampRow %d goalMax %d startRoom %d", g.rampRow(), g.goalMax(), g.startRoom())
	}
	check := func(what string) {
		t.Helper()
		if g.rampRow() != 0 || g.goalMax() != goalCap || g.startRoom() != goalStartRoom {
			t.Errorf("%s: rampRow %d goalMax %d startRoom %d, want no ramp (0, %d, %d)", what, g.rampRow(), g.goalMax(), g.startRoom(), goalCap, goalStartRoom)
		}
	}
	g.dc = &dailyChallenge{}
	check("RETO DE HOY (g.dc)")
	g.dc, g.challenge = nil, true
	check("RETO DE HOY (g.challenge)")
	g.challenge, g.stealth = false, true
	check("stealth")
	g.stealth, g.fromEditor = false, true
	check("editor")
	g.fromEditor = false
	for _, idx := range []int{campaignN, specialJurassic, hellLevelIndex, mazeIdx, campaignIdx(royaleIcon), campaignIdx(huntedIcon), campaignAtSlot(3), campaignAtSlot(12)} {
		g.levelIdx = idx
		check("index " + itoa(idx))
	}
	g.levelIdx = house
	rampTestsOff = true // (rampInTests puts it back)
	check("ramp switched off")
	rampTestsOff = false
	prevCustom := campaignCustom
	campaignCustom = true
	check("custom campaign")
	campaignCustom = prevCustom
	if g.rampRow() != 1 {
		t.Errorf("back in row 1: rampRow %d", g.rampRow())
	}
	// the party list (medalGoalFor, one player) follows the ramp too
	for row, want := range map[int]int{1: 28, 2: 38, 3: 48, 4: 65, 13: 65} {
		if got := g.medalGoalFor(levelDefs[campaignAtSlot(row-1)]); got != want {
			t.Errorf("medalGoalFor row %d = %d, want %d", row, got, want)
		}
	}
	// a real load out of the campaign: the RETO DE HOY of the first party has the crowd of always
	g.dcArm = &dailyChallenge{}
	g.rng = rand.New(rand.NewSource(7))
	g.loadLevel(house)
	if g.dc == nil || g.total < 45 {
		t.Errorf("RETO DE HOY in the house: dc=%v, starts with %d (want >= 45)", g.dc != nil, g.total)
	}
	g.dc, g.challenge = nil, false
}

// Whoever comes later (taxis, limousines, the hands of God, famous powers, themed groups, kids...) never brings a
// party of the first rows back to the crowd of always: with every arrival route forced again and again the total
// (BAJAS x/N) stays under the kill target of the row, one and two players.
func TestRampLateArrivalsKeepTheRow(t *testing.T) {
	fe, fz := fastEv, progressFrozen
	t.Cleanup(func() { fastEv, progressFrozen = fe, fz })
	progressFrozen = true
	secs := 75.0
	if testing.Short() {
		secs = 25
	}
	for _, two := range []bool{false, true} {
		for row := 1; row <= 3; row++ {
			for _, forced := range []bool{false, true} {
				fastEv = forced
				g := rampLoad(t, row, int64(40+row), two)
				start, goal := g.total, g.goalMax()
				r := capTotalPlay(g, secs, forced)
				if r.total > goal {
					t.Errorf("row %d two=%v forced=%v: the total reached %d, over the kill target %d of the row", row, two, forced, r.total, goal)
				}
				if !two && r.total > rampStart[row-1]+rampRoom {
					t.Errorf("row %d forced=%v: the total reached %d (started with %d), want <= %d", row, forced, r.total, start, rampStart[row-1]+rampRoom)
				}
				t.Logf("two=%v row %d forced=%v: start %d, max total %d (target %d), max alive at once %d", two, row, forced, start, r.total, goal, r.live)
			}
		}
	}
}

// The medal of the three ramp rows can still be won with the smaller crowd: the house has bodies and hiding places for
// its "Esconde 3 cuerpos" (the real dispose), the cruise and BARCELONA need nothing the crowd lacks, and winning the
// party with the objective met gives the medal.
func TestRampMedalStillReachable(t *testing.T) {
	for row := 1; row <= 3; row++ {
		g := rampLoad(t, row, int64(60+row), false)
		prevMedals, prevTries := g.progress.Medals, g.objTries
		t.Cleanup(func() {
			g.progress.Medals, g.objTries = prevMedals, prevTries
			g.obj, g.run, g.toasts = nil, runStats{}, nil
		})
		fz := progressFrozen
		progressFrozen = true
		t.Cleanup(func() { progressFrozen = fz })
		g.progress.Medals = nil
		g.run = runStats{}
		icon := g.lvl.Def.Icon
		if !g.partyMedalOn() {
			t.Fatalf("row %d (%s): not a medal party", row, icon)
		}
		g.objBegin()
		o := objectiveFor(icon)
		if g.obj == nil || o == nil {
			t.Fatalf("row %d (%s): no objective armed", row, icon)
		}
		if o.kind == rkCount && o.need > g.total/3 {
			t.Errorf("row %d (%s): the objective needs %d, too many for a party of %d", row, icon, o.need, g.total)
		}
		switch icon {
		case "house": // hide 3 bodies: kill three guests and put each body away with the real dispose
			spots := 0
			for _, pr := range g.lvl.Props {
				if pr != nil && pr.K != nil && !pr.gone && pr.K.Hide {
					spots++
				}
			}
			if spots == 0 {
				t.Errorf("the house has no place to hide a body")
			}
			for k := 0; k < o.need; k++ {
				var victim *Guest
				for _, gu := range g.guests {
					if !gu.out() && gu.perf == "" && gu.py == nil {
						victim = gu
						break
					}
				}
				if victim == nil {
					t.Fatalf("no guest left to kill after %d", k)
				}
				nb := len(g.bodies)
				g.killGuest(victim, true)
				if len(g.bodies) != nb+1 {
					t.Fatalf("the kill %d left no body", k+1)
				}
				g.p.carrying = g.bodies[len(g.bodies)-1]
				g.p.carrying.carried = true
				g.dispose(false)
			}
		case "boat": // seen killing 3 times at most: nothing to do
		case "ranch": // poison 3 guests
			g.run.kills[0][kcPoison] = o.need
		default:
			t.Fatalf("row %d is %q: the test does not know its objective", row, icon)
		}
		g.objTick()
		if !g.objMet() {
			t.Errorf("row %d (%s): objective not met (progress %d of %d)", row, icon, g.objProgress(), o.need)
		}
		killAll(g)
		if g.mode == ModePlay {
			g.updatePlay(1.0 / 60)
		}
		if g.run.medal != medalGold || g.medalOf(icon) != medalGold {
			t.Errorf("row %d (%s): party won with the objective met but no medal (mode %d, medalSet %v, alive %d)", row, icon, g.mode, g.run.medalSet, g.aliveCount())
		}
	}
}

// Row 3 keeps its boss with the smaller crowd: BARCELONA loads with the protected DJ and about 45 people.
func TestRampRowThreeKeepsItsBoss(t *testing.T) {
	g := rampLoad(t, 3, 9, false)
	prevBoss := bossCampaignOn
	bossCampaignOn = true // (killTargetLevels put it off: its cleanup, registered first, runs last and wins)
	t.Cleanup(func() { bossCampaignOn = prevBoss; g.loadLevel(0) })
	g.rng = rand.New(rand.NewSource(9))
	g.loadLevel(g.levelIdx)
	if g.boss == nil {
		t.Fatalf("BARCELONA in the campaign loaded without its boss")
	}
	if g.total < 43-3 || g.total > 45 {
		t.Errorf("BARCELONA with its boss starts with %d, want about 45", g.total)
	}
}

// The ramp is of the BASIC mode only: a save past it (MODO BRONCE and up: every party of the campaign won) plays the
// first rows with the crowd of always, and loadLevel is what asks the mode.
func TestRampOnlyInTheBasicMode(t *testing.T) {
	g := rampLoad(t, 1, 11, false)
	prevTier, prevDbg := g.progress.MenuTier, g.dbg.tier
	t.Cleanup(func() { g.progress.MenuTier, g.dbg.tier = prevTier, prevDbg; g.loadLevel(0) })
	house := g.levelIdx
	if g.menuTier() != tierNormal || rampVeteran || g.total != rampStart[0] {
		t.Fatalf("a fresh save: tier %d, veteran %v, the house starts with %d (want the basic mode and %d)", g.menuTier(), rampVeteran, g.total, rampStart[0])
	}
	for tier := tierBronze; tier <= tierGold; tier++ {
		g.progress.MenuTier = tier
		g.rng = rand.New(rand.NewSource(11))
		g.loadLevel(house)
		if !rampVeteran || g.rampRow() != 0 || g.goalMax() != goalCap {
			t.Errorf("tier %d: veteran %v, rampRow %d, goalMax %d (want no ramp)", tier, rampVeteran, g.rampRow(), g.goalMax())
		}
		if g.total < 45 || g.total > goalCap-goalStartRoom {
			t.Errorf("tier %d: the house starts with %d, want the 45..%d of always", tier, g.total, goalCap-goalStartRoom)
		}
		if got := g.medalGoalFor(levelDefs[house]); got != goalCap {
			t.Errorf("tier %d: medalGoalFor(house) = %d, want %d", tier, got, goalCap)
		}
	}
	g.progress.MenuTier = tierNormal
	g.rng = rand.New(rand.NewSource(11))
	g.loadLevel(house)
	if rampVeteran || g.total != rampStart[0] {
		t.Errorf("back in the basic mode: veteran %v, the house starts with %d", rampVeteran, g.total)
	}
	// the debug flag -ramp: 1 forces the ramp on a veteran save, 2 takes it from a basic one
	prevFlag := *dbgRamp
	t.Cleanup(func() { *dbgRamp = prevFlag })
	g.progress.MenuTier, *dbgRamp = tierGold, 1
	g.rng = rand.New(rand.NewSource(11))
	g.loadLevel(house)
	if g.total != rampStart[0] {
		t.Errorf("-ramp 1 on a gold save: the house starts with %d, want %d", g.total, rampStart[0])
	}
	g.progress.MenuTier, *dbgRamp = tierNormal, 2
	g.rng = rand.New(rand.NewSource(11))
	g.loadLevel(house)
	if g.total < 45 {
		t.Errorf("-ramp 2 on a basic save: the house starts with %d, want >= 45", g.total)
	}
	*dbgRamp = prevFlag
}

// A VIP zone in a ramp row still fits: the staff of the zone does not count, the invitation carriers are never left at
// home, and the party keeps the size of its row.
func TestRampKeepsTheVIPZone(t *testing.T) {
	prevForce := vipForce
	vipForce = true
	t.Cleanup(func() { vipForce = prevForce })
	zones := 0
	for row := 1; row <= 2; row++ { // (row 3 is the boss: no zone there, loadLevel)
		for seed := int64(1); seed <= 4; seed++ {
			g := rampLoad(t, row, seed*17+int64(row), false)
			if g.total > rampStart[row-1] || g.total < rampStart[row-1]-2 {
				t.Errorf("row %d seed %d with a VIP zone forced: starts with %d, want about %d", row, seed, g.total, rampStart[row-1])
			}
			if g.lvl.vip == nil {
				continue // this layout had no room for the carpet
			}
			zones++
			cards := 0
			for _, gu := range g.guests {
				if gu.vipCard && !gu.out() {
					cards++
				}
			}
			if cards == 0 || g.vipStaffN() == 0 {
				t.Errorf("row %d seed %d: the VIP zone lost its people (%d invitation carriers, %d staff)", row, seed, cards, g.vipStaffN())
			}
			if g.total != len(g.guests)+len(g.guards)-g.vipStaffN() {
				t.Errorf("row %d seed %d: the total %d does not leave the VIP staff out", row, seed, g.total)
			}
		}
	}
	if zones == 0 {
		t.Errorf("no VIP zone in any of the loads: the test checked nothing")
	}
}
