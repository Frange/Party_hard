package game

import (
	"math/rand"
	"time"
)

// v1.9.1: the police do not go after a special killer (slasher, ghost, doctor...) until he has killed between 3 and 6
// guests (rolled once per killer with own dice, g.rng never moves), unless fewer than 3 guests are left alive in the
// party: then they go for him at once. Witnesses, the call, the stars and the rest of the police rules are untouched.

const (
	slashCopMin   = 3
	slashCopSpan  = 4 // 3..6
	slashCopFewer = 3 // fewer guests alive than this: no wait
)

var (
	slashRng  *rand.Rand
	slashSeed int64 // tests: non-zero = deterministic dice
)

func slashDice() *rand.Rand {
	if slashRng == nil {
		sd := slashSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x51a5be
		}
		slashRng = rand.New(rand.NewSource(sd))
	}
	return slashRng
}

// slashCopsMayGo: the police may attack this killer now.
func (g *Game) slashCopsMayGo(s *Slasher) bool {
	if s.copAt == 0 {
		s.copAt = slashCopMin + slashDice().Intn(slashCopSpan)
	}
	if s.kills >= s.copAt {
		return true
	}
	alive := 0
	for _, gu := range g.guests {
		if !gu.out() {
			alive++
		}
	}
	return alive < slashCopFewer
}
