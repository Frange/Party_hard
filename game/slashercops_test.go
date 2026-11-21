package game

import (
	"math/rand"
	"testing"
)

func slashPinned(t *testing.T, n int) (*Game, *Slasher) {
	t.Helper()
	pinDice(t, 6)
	g := playGame(t, 0, 6)
	g.slasher = &Slasher{state: slHunt, hp: 3, copAt: n}
	return g, g.slasher
}

func TestSlasherCopsWaitForTheKills(t *testing.T) {
	g, s := slashPinned(t, 4)
	for k := 0; k < 4; k++ {
		s.kills = k
		if g.slashCopsMayGo(s) {
			t.Fatalf("%d kills of 4: the police must wait", k)
		}
	}
	s.kills = 4
	if !g.slashCopsMayGo(s) {
		t.Fatal("the quota is met: the police may go")
	}
	s.kills = 6
	if !g.slashCopsMayGo(s) {
		t.Fatal("over the quota: still allowed")
	}
}

func TestSlasherCopsFewGuestsNoWait(t *testing.T) {
	g, s := slashPinned(t, 6)
	s.kills = 0
	n := 0
	for _, gu := range g.guests {
		if !gu.out() {
			if n++; n > 2 {
				gu.dead = true
			}
		}
	}
	if n < 3 {
		t.Fatal("the party has too few guests for this test")
	}
	n = 2
	if !g.slashCopsMayGo(s) {
		t.Fatalf("%d guests alive: the police must go at once", n)
	}
}

func TestSlasherCopsQuotaRolledOnceBetween3And6(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 200; i++ {
		slashRng = rand.New(rand.NewSource(int64(i)))
		g := &Game{}
		s := &Slasher{}
		g.slashCopsMayGo(s)
		if s.copAt < 3 || s.copAt > 6 {
			t.Fatalf("quota %d out of 3..6", s.copAt)
		}
		first := s.copAt
		g.slashCopsMayGo(s)
		if s.copAt != first {
			t.Fatal("the quota must not be rolled again")
		}
		seen[s.copAt] = true
	}
	if len(seen) != 4 {
		t.Fatalf("not every value 3..6 came up: %v", seen)
	}
	slashRng = nil
}
