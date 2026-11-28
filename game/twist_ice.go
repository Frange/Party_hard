package game

import "math/rand"

// ---------------------------------------------------------------------------
// GIRO 63 · RESBALAR DE VERDAD (hockey y esquí). The ground physics of ice.go (inertia: the speed follows the wish
// with an acceleration, a friction slows the glide) now answer per ground and per walker:
//   - PISTA DE HOCKEY: the rink ("ice"/"rink" floors), as before but with a bit more grip so it can be played and
//     dodged (iceAccel/iceFriction in ice.go).
//   - ESTACIÓN DE ESQUÍ: the snow and the rink of the chalet ("snow"/"white") slide too, with more grip than the ice.
//     The paths of the street and the dance floor are ordinary ground. Only this party: OnIce/hasIce are untouched
//     (the hockey events read them), the ski slope is answered by slipAt.
//   - who slides: the player the most; guests skate/ski better than you (more acceleration and grip, smoother);
//     guards, police and the killers slide a little (in between).
//   - zero gravity (twist_zerog.go) is the same machinery for a few seconds on the whole station.
// Reachability is untouched: followIce only changes HOW a path is followed (TestTwistIceWalkersArriveOnSki).
// It is always on (it is the ground, not a "sometimes" event), also in the STEALTH mode.
// ---------------------------------------------------------------------------

// slipK: how a ground slides: acceleration toward the wish (1/s), friction of the glide (1/s), share of the speed.
type slipK struct{ accel, fric, speed float64 }

// walker classes for followIce
const (
	slipGuest  = iota // guests (and the default of followIce)
	slipLaw           // guards, police, the killers
	slipPlayer        // the players
)

var (
	slipSnow  = slipK{3.0, 1.6, 1}   // the ski slope: grips more than the rink
	slipZeroG = slipK{1.5, 0.5, 0.7} // floating: slow to start, slow to stop, slower (twist_zerog.go)
)

// slipClass: guests are the better skaters (the ground's own grip), the law slides a little more, the player the most.
func slipClass(k slipK, class int) slipK {
	switch class { // the guests skate at the ground's own grip (TestIceWalkersArrive / TestGuestGuardCopWalkOnIce)
	case slipLaw:
		k.accel, k.fric = k.accel*0.9, k.fric*0.95
	case slipPlayer:
		k.accel, k.fric = k.accel*0.8, k.fric*0.85
	}
	return k
}

// skiSlope: the ski party (its campaign one and its random-mode rolls).
func skiSlope(d *LevelDef) bool { return twistIs(d, "snow", "ESTACIÓN DE ESQUÍ") }

func skiKind(kind string) bool { return kind == "snow" || kind == "white" }

// onSkiSnow: p is on the snow (or the chalet's rink) of the ski party; the topmost floor decides, like OnIce.
func (l *Level) onSkiSnow(p Vec) bool {
	if l == nil || l.Def == nil || !skiSlope(l.Def) {
		return false
	}
	kind := ""
	for _, f := range l.Def.Floors {
		if f.R.Has(p.X, p.Y) {
			kind = f.Kind
		}
	}
	return skiKind(kind)
}

// hasSlick: anything slides in this level (the rink, the ski slope, or zero gravity right now).
func (l *Level) hasSlick() bool {
	return l != nil && (l.hasIce() || (l.Def != nil && skiSlope(l.Def)) || zeroGOn(l))
}

// slipAt: does the ground slide at p for that walker, and how.
func (l *Level) slipAt(p Vec, class int) (slipK, bool) {
	if l == nil || l.Def == nil {
		return slipK{}, false
	}
	if zeroGOn(l) {
		k := slipZeroG
		if class == slipGuest {
			k.accel *= 1.3 // they float with more grace than you, too
		}
		return k, true
	}
	if l.OnIce(p) || (bossIceAt != nil && bossIceAt(l, p)) { // (the ice DJ VENTISCA leaves: boss_ski.go)
		return slipClass(slipK{iceAccel, iceFriction, 1}, class), true
	}
	if l.onSkiSnow(p) {
		return slipClass(slipSnow, class), true
	}
	return slipK{}, false
}

// ---- the killers have no velocity of their own: kept here, per party ---------------------------------------

var slashVel = map[*Slasher]*Vec{}

func twistSlashVel(s *Slasher) *Vec {
	v := slashVel[s]
	if v == nil {
		v = &Vec{}
		slashVel[s] = v
	}
	return v
}

func twistIceReset() { slashVel = map[*Slasher]*Vec{} }

// the ice twist itself does nothing per frame: the physics live in ice.go / slipAt. It is registered so that the
// debug flag and the tests can name it ("-twist ice").
type twistIce struct{ twistNop }

func (twistIce) on() bool { return true }

func init() {
	twistRegister(&twistDef{
		id: "ice", chance: 1, stealth: true,
		match: func(d *LevelDef) bool {
			return skiSlope(d) || twistIs(d, "hockey", "PISTA DE HOCKEY")
		},
		start: func(g *Game, _ *rand.Rand, _ bool) twistImpl { return twistIce{} },
	})
}

// bossIceAt: the patches of ice of the boss of the ski party (boss_ski.go); nil when there are none.
var bossIceAt func(l *Level, p Vec) bool
