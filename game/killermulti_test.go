package game

import (
	"math/rand"
	"testing"
)

// multiGame: a real party (first non-retired one) loaded with the killer dice pinned and no killer planned.
func multiGame(t *testing.T, level int) *Game { return multiGameN(t, level, false) }

func multiGameN(t *testing.T, level int, two bool) *Game {
	t.Helper()
	g := killerGame(t, two)
	snapshotGlobals(t)
	pinSession(t, g, 21)
	pinDice(t, 21)
	oldAlbum, oldWait := g.progress.Album, g.progress.KillerWait
	oldX, oldDbgK := killerXRng, dbgKillers
	t.Cleanup(func() {
		g.progress.Album, g.progress.KillerWait, killerXRng, dbgKillers = oldAlbum, oldWait, oldX, oldDbgK
	})
	g.progress.Album, g.progress.KillerWait = map[string]int{}, 0
	dbgKillers = 0
	g.loadLevel(level)
	g.mode, g.titleT = ModePlay, 0
	g.slasher, g.slot2 = nil, slasherSlot{}
	g.testVictim = nil
	g.kp = killerPlan{played: true}
	g.slasherT = 0
	return g
}

func multiLevel() int {
	for i := 0; i < campaignN; i++ {
		if !campaignLevels[i].retired && campaignLevels[i].kind != "" {
			return i
		}
	}
	return 0
}

// multiStep plays the killer clock (guests are not killed by anybody but the killers) up to game time t.
func multiStep(g *Game, to float64, peak *int, seen map[string]bool) {
	for ; g.time < to; g.time += 0.25 {
		g.updateSlashers(0.25)
		g.updateVehicles(0.25)
		if n := g.killerActive(); peak != nil && n > *peak {
			*peak = n
		}
		for _, s := range g.allSlashers() {
			if seen != nil {
				seen[s.name] = true
			}
		}
	}
}

func TestKillerPityComesAfterTheTime(t *testing.T) {
	g := multiGame(t, multiLevel())
	killerLastCame = true // the previous party had one: the normal rule would give none
	g.kp = killerPlan{played: true}
	multiStep(g, killerPityAt-5, nil, nil)
	if g.kp.spawned != 0 || len(g.allSlashers()) != 0 {
		t.Fatalf("a killer came before %v s with none planned", killerPityAt)
	}
	multiStep(g, killerPityAt+30, nil, nil)
	if g.kp.spawned != 1 || len(g.allSlashers()) != 1 {
		t.Fatalf("after %v s with no killer, spawned=%d present=%d, want 1", killerPityAt, g.kp.spawned, len(g.allSlashers()))
	}
}

func TestKillerPityNeedsGuestsAndNotTwice(t *testing.T) {
	g := multiGame(t, multiLevel())
	n := 0
	for _, gu := range g.guests {
		if !gu.out() && gu.py == nil {
			if n++; n > killerExtraMinAlive-2 {
				gu.dead = true
			}
		}
	}
	g.time = killerPityAt + 10
	if g.killerPityDue() {
		t.Fatalf("pity with %d guests alive", g.guestLive())
	}
	g2 := multiGame(t, multiLevel())
	g2.kp = killerPlan{planned: true, at: 40, played: true, xRolled: true} // a planned one, no extras
	multiStep(g2, 400, nil, nil)
	if g2.kp.spawned != 1 {
		t.Fatalf("planned killer + pity: spawned=%d, want exactly 1", g2.kp.spawned)
	}
}

func TestKillerSeveralAtOnce(t *testing.T) {
	for _, want := range []int{2, 3} {
		g := multiGame(t, multiLevel())
		g.kp = killerPlan{planned: true, at: 30, played: true, xRolled: true}
		g.kp.xAt[0] = 70
		if want == 3 {
			g.kp.xAt[1] = 110
		}
		peak, seen := 0, map[string]bool{}
		start := g.total
		multiStep(g, 330, &peak, seen)
		if peak != want || len(seen) != want {
			t.Errorf("want %d killers at once: peak=%d distinct=%d", want, peak, len(seen))
		}
		if g.total > g.totalCap() || g.total > g.goalMax() {
			t.Errorf("%d killers: total %d over cap %d / goalMax %d (start %d)", want, g.total, g.totalCap(), g.goalMax(), start)
		}
		if g.guestLive() > g.guestCap() {
			t.Errorf("guest cap broken: %d > %d", g.guestLive(), g.guestCap())
		}
		for _, s := range g.allSlashers() {
			if s.state == slHunt && s.copAt != 0 && (s.copAt < slashCopMin || s.copAt >= slashCopMin+slashCopSpan) {
				t.Errorf("police quota %d out of range", s.copAt)
			}
		}
	}
}

func TestKillerExtraNeedsGuestsAndRoom(t *testing.T) {
	g := multiGame(t, multiLevel())
	g.kp = killerPlan{planned: true, at: 30, played: true, xRolled: true}
	g.kp.xAt[0] = 70
	n := 0
	for _, gu := range g.guests {
		if !gu.out() && gu.py == nil {
			if n++; n > killerExtraMinAlive-2 {
				gu.dead = true
			}
		}
	}
	multiStep(g, 140, nil, nil)
	if g.kp.xDone != 0 {
		t.Errorf("an extra killer came with only %d guests alive", g.guestLive())
	}
}

func TestKillerExtraDiceRates(t *testing.T) {
	g := multiGame(t, multiLevel())
	two, three, n := 0, 0, 2000
	for i := 0; i < n; i++ {
		killerXRng = rand.New(rand.NewSource(int64(i)*7 + 1))
		g.kp = killerPlan{planned: true, played: true, spawned: 1}
		g.time = 100
		g.killerExtraTick()
		if g.kp.xAt[0] > 0 {
			two++
			if d := g.kp.xAt[0] - 100; d < killerXDelayMin || d > killerXDelayMax {
				t.Fatalf("2nd killer %v s after the first", d)
			}
		}
		if g.kp.xAt[1] > 0 {
			three++
			if g.kp.xAt[0] <= 0 {
				t.Fatal("a third without a second")
			}
		}
	}
	if two < n*14/100 || two > n*22/100 || three < n*2/100 || three > n*6/100 {
		t.Errorf("of %d parties with a killer: %d have 2+ (want ~18%%), %d have 3 (want ~4%%)", n, two, three)
	}
}

func TestKillerNoExtrasInHellStealthOrCemetery(t *testing.T) {
	g := multiGame(t, multiLevel())
	g.time = 1000
	if !g.killerPityDue() {
		t.Fatal("control: the pity must be due in a normal party")
	}
	g.stealth = true
	if g.killerPityDue() || g.killerExtrasOK() {
		t.Error("killer in STEALTH")
	}
	g.stealth = false
	old := g.levelIdx
	for _, idx := range []int{hellLevelIndex, specialJurassic} {
		g.levelIdx = idx
		if g.killerPityDue() || g.killerExtrasOK() {
			t.Errorf("killer in the secret party %d", idx)
		}
	}
	g.levelIdx = old
	g.slasherT = 1e9 // how the hell boss closes the door (hell_boss.go)
	if g.killerPityDue() {
		t.Error("pity ignored a closed killer door")
	}
}

func TestKillersFlagForcesThree(t *testing.T) {
	g := multiGame(t, multiLevel())
	dbgKillers = 3
	g.kp = killerPlan{planned: true, at: killerForcedAt, played: true}
	peak, seen := 0, map[string]bool{}
	multiStep(g, 80, &peak, seen)
	if peak != 3 || len(seen) != 3 {
		t.Errorf("-killers 3: peak=%d distinct=%d", peak, len(seen))
	}
}

// Two players: the second slot of the game plus the extras never pass 3 killers at once, and the 95 cap holds.
func TestKillerMaxThreeWithTwoPlayers(t *testing.T) {
	g := multiGameN(t, multiLevel(), true)
	g.kp = killerPlan{planned: true, at: 30, played: true, xRolled: true}
	g.kp.xAt[0], g.kp.xAt[1] = 40, 50
	peak := 0
	multiStep(g, 400, &peak, nil)
	if peak > killerMaxAtOnce || peak < 2 {
		t.Errorf("2P: peak of killers at once = %d, want 2..%d", peak, killerMaxAtOnce)
	}
	if g.total > g.totalCap() {
		t.Errorf("2P total %d over the cap %d", g.total, g.totalCap())
	}
}
