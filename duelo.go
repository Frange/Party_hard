package main

import (
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE DEADLY DANCE DUEL (owner, v1.4.1: "duelos de baile entre invitados... quien pierda muere"). Two ordinary guests
// (no artists, VIPs, famous guests, kids, the secret or the bad-day guest, no personality, nobody another event holds)
// dare each other ("¡Te reto!" / "¡Acepto!"), and 6-10 free guests around form a RING (a full circle of radius ~28-34 px)
// to watch, clapping and shouting. The two dance duelRounds rounds of 3-4 s, each round both with a different dance
// (AnimDance*, the pirouette...), notes and sparkles over them. Then the ring "votes" (a digit over each dancer: the
// votes of the ring; the result comes from the duel's own dice, either one may win) and THE LOSER DIES: he falls with
// his body and blood like any death of an event (peleaKill: not the player's kill, no stars, no police heat, it counts
// in BAJAS x/N like any other death). The winner strikes a victory pose, the ring claps, and the ring breaks up.
//
// CLEAN CUT: one of the two killed or taken by anything else (the player, a fright), the police in the party, panic
// near, or a new body near (a watcher killed): everything stops at once and everybody is let go (nobody stays held).
//
// WHEN: NOT a planned party event: own dice (duelDice) decided once per party, outside the mean of
// TestPartyEventsFrequencyPerParty (like hands.go). A "Reactive" entry of the frame runs it so that pevTaken sees its
// guests and partyItems draws it. ~1 party in 4-5 rolls one (duelChance), at most 2 in a party (duelSecondP), one at a
// time, never while a Big event or the dance group runs, never in stealth, the RETO DE HOY or the island, only with
// room for the ring and 8+ free guests near. It adds no guest and never touches g.total.
//
// Debug: -pevent duelo (the duel ~3 s into the party of -level, no dice). Newspaper: one special brief (paperDuelBriefs).
// ---------------------------------------------------------------------------

var (
	duelDareTx   = pevTexts("¡Te reto!", "¡Te reto a un duelo!", "¡A muerte en la pista!", "¡Tú y yo, ahora!")
	duelAcceptTx = pevTexts("¡Acepto!", "¡Acepto el reto!", "¡Prepárate a perder!", "¡Hecho! ¡A bailar!")
	duelCrowdTx  = pevTexts("¡Corro, corro!", "¡Duelo a muerte!", "¡Dale, dale!", "¡Esos pasos!", "¡Uy, uy, uy!")
	duelWinTx    = pevTexts("¡Invicto!", "¡La pista es mía!", "¡Descansa en paz!")
	duelLoseTx   = pevTexts("Mis piernas...", "Me falta el aire...", "Adiós, mundo cruel")
)

const (
	duelChance   = 0.22 // parties that roll a duel (some of them never find the room or the people: ~1 in 5 seen)
	duelSecondP  = 0.30 // of those, the ones that roll a second one later
	duelAtMin    = 80.0
	duelAtMax    = 250.0
	duelSecondAt = 100.0 // the second one comes this many s after the first one (plus up to duelSecondAt)
	duelWindow   = 120.0 // it keeps trying (every duelRetry s) this long after its time
	duelRetry    = 4.0
	duelMinFree  = 8 // free guests near the spot (the two + 6 to watch)
	duelRingMin  = 6
	duelRingMax  = 10
	duelRingR0   = 28.0
	duelRingR1   = 34.0
	duelGap      = 9.0 // half the distance between the two dancers
	duelWalkMax  = 14.0
	duelDareLen  = 3.0
	duelRoundMin = 3.0
	duelRoundMax = 4.0
	duelVoteLen  = 2.2
	duelWinLen   = 2.8
	duelNearR    = 160.0 // a new body this near = cut
)

const (
	dlWalk = iota
	dlDare
	dlRound
	dlVote
	dlWin
	dlOver
)

// duelDance: the moves of the rounds (both always on a different one).
var duelDance = []int{AnimDance0, AnimDance1, AnimDance2, AnimDance3, AnimDance4, AnimDance5, AnimDance6, AnimDance7,
	AnimDance8, AnimDance9, AnimDance10, AnimDance11, AnimPirouette}

type duelState struct {
	a, b     *pevMem
	ring     []*pevMem
	phase    int
	t0       float64
	center   Vec
	rounds   int
	round    int
	roundLen []float64
	animA    []int
	animB    []int
	winner   int // 0 = a, 1 = b
	votes    [2]int
	bodies   int
	police   bool // the police were already called when it started
	cut      bool
	killed   *Guest // the loser, once dead
	shoutAt  float64
}

func (s *duelState) pevHas(gu *Guest) bool {
	if s.phase == dlOver {
		return false
	}
	return s.a != nil && s.a.gu == gu || s.b != nil && s.b.gu == gu || pevHasIn(s.ring, gu)
}

// ---- the party plan (own dice) ---------------------------------------------------------------------------------

var (
	duelRng   *rand.Rand
	duelSeed  int64 // tests: non-zero = deterministic dice
	duelBook  duelPlan
	duelForce int // tests: 1 = a duel at 3 s (no dice), -1 = never, 0 = the dice
)

// duelPlan: the duels of the party on screen (memory only).
type duelPlan struct {
	g        *Game
	lvl      *Level
	at       [2]float64 // party time of each duel to come (0 = none / dropped)
	started  int
	finished int
	cuts     int
	nextLook float64
	win      ptPerson // the first duel that ended with a death (the newspaper)
	lose     ptPerson
}

func duelDice() *rand.Rand {
	if duelRng == nil {
		sd := duelSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0xd0e1
		}
		duelRng = rand.New(rand.NewSource(sd))
	}
	return duelRng
}

// duelRoll: the duels of one party (pure, for the tests): the time of each one, 0 = none.
func duelRoll(r *rand.Rand) (first, second float64) {
	a, b, c, d := r.Float64(), r.Float64(), r.Float64(), r.Float64() // always the four
	if a < duelChance {
		first = duelAtMin + b*(duelAtMax-duelAtMin)
		if c < duelSecondP {
			second = first + duelSecondAt + d*duelSecondAt
		}
	}
	return first, second
}

func duelDebug() bool { return strings.HasPrefix(dbgPartyEvent, "duelo") }

// duelLive: the plan of the party on screen (rolled the first time it is asked in a party).
func (g *Game) duelLive() bool {
	b := &duelBook
	if g == nil || g.lvl == nil {
		return false
	}
	if b.g != g || b.lvl != g.lvl {
		*b = duelPlan{g: g, lvl: g.lvl}
		switch {
		case duelForce < 0 || g.stealth || g.isIsland():
		case duelForce > 0 || duelDebug():
			b.at[0] = 3
		case g.dc != nil: // the RETO DE HOY
		case dbgPartyEvent != "": // another event forced for a capture or a test: no duel in the way
		default:
			b.at[0], b.at[1] = duelRoll(duelDice())
		}
	}
	return true
}

// duelEligible: called every frame by the frame (Reactive): is it the time of a duel, and is there room for it now?
func duelEligible(g *Game, t partyTraits) bool {
	if !g.duelLive() {
		return false
	}
	b := &duelBook
	k := b.started
	if k >= 2 || b.at[k] <= 0 || g.time < b.at[k] || g.time < b.nextLook {
		return false
	}
	b.nextLook = g.time + duelRetry
	if g.time > b.at[k]+duelWindow { // it never found room: dropped (and the second one with it)
		b.at[0], b.at[1] = 0, 0
		return false
	}
	if g.partyBigBusy() || g.partyMajorRunning() >= partyMaxActive || g.partyGroupBusy(&partyEvent{Group: "dance"}) ||
		rivalBook.g == g && rivalBook.rivalOn() {
		if duelDebug() {
			println("duelo wait: another event", int(g.time))
		}
		return false
	}
	return true
}

func init() {
	registerPartyEvent(&partyEvent{ID: "duelo", Name: "Duelo de baile a muerte (dados propios, duelo.go)", Group: "dance", Big: true,
		Reactive: true, Prob: duelChance, AtMin: duelAtMin, AtMax: duelAtMax, Dur: 30,
		Eligible: duelEligible, Start: duelStart, Items: duelItems,
		Update: pevGuard(duelUpdate, func(g *Game, a *partyAct) { duelRelease(g, a.D.(*duelState), partyDice()) })})
}

// duelCan: an ordinary guest who can dare or be dared.
func (g *Game) duelCan(gu *Guest) bool {
	return g.pevFreeGuest(gu) && g.personaCandidate(gu) && pevFxs[gu] == nil && gu.state != gLounge && !fursuitSlow(gu) &&
		!g.rivalHas(gu)
}

// duelRingSpots: n points evenly around the centre (a full circle, squashed like the floor), each one free and walkable.
func (g *Game) duelRingSpots(r *rand.Rand, c Vec, n int) []Vec {
	var out []Vec
	a0 := r.Float64() * 2 * math.Pi
	for i := 0; i < duelRingMax+4 && len(out) < n; i++ {
		a := a0 + float64(i)*2*math.Pi/float64(n)
		if i >= n {
			a = a0 + (float64(i-n)+0.5)*2*math.Pi/float64(n) // the gaps, when a point of the circle is blocked
		}
		rad := duelRingR0 + r.Float64()*(duelRingR1-duelRingR0)
		want := Vec{c.X + math.Cos(a)*rad, c.Y + math.Sin(a)*rad*0.8}
		p := g.lvl.NearestFree(want)
		if dist(p, want) > 5 || dist(p, c) < duelRingR0*0.65 || g.lvl.InPool(p) || g.lvl.badGround(p) {
			continue
		}
		clash := false
		for _, o := range out {
			if dist(o, p) < 10 {
				clash = true
			}
		}
		if !clash {
			out = append(out, p)
		}
	}
	return out
}

// duelRingGapMax: the widest empty arc a ring may have (a circle, not a fan against a wall).
const duelRingGapMax = math.Pi * 0.8

// duelGapOf: the widest empty angle of the points around c (radians; the floor is squashed 0.8 in y).
func duelGapOf(c Vec, pts []Vec) float64 {
	if len(pts) < 2 {
		return 2 * math.Pi
	}
	angs := make([]float64, 0, len(pts))
	for _, p := range pts {
		angs = append(angs, math.Atan2((p.Y-c.Y)/0.8, p.X-c.X))
	}
	sort.Float64s(angs)
	best := angs[0] + 2*math.Pi - angs[len(angs)-1]
	for i := 1; i < len(angs); i++ {
		best = math.Max(best, angs[i]-angs[i-1])
	}
	return best
}

func duelStart(g *Game, a *partyAct) bool {
	r := duelDice()
	// a dance floor with room, else an open spot (pe_dancebattle.go), where the ring can really go all around
	var c Vec
	var spots []Vec
	for try := 0; try < 4 && spots == nil; try++ {
		p, ok := g.battleSpot(r)
		if !ok {
			return false
		}
		sp := g.duelRingSpots(r, p, duelRingMin+r.Intn(duelRingMax-duelRingMin+1))
		if len(sp) >= duelRingMin && duelGapOf(p, sp) <= duelRingGapMax {
			c, spots = p, sp
		}
	}
	if spots == nil || !g.rivalCalmAround(c) {
		if duelDebug() {
			println("duelo wait: no room for the ring or no calm", spots == nil, int(g.time))
		}
		return false
	}
	var cand, free []*Guest
	for _, gu := range g.guests {
		if !g.pevFreeGuest(gu) || dist(gu.pos, c) > 240 {
			continue
		}
		free = append(free, gu)
		if g.duelCan(gu) {
			cand = append(cand, gu)
		}
	}
	if len(free) < duelMinFree || len(cand) < 2 {
		if duelDebug() {
			println("duelo wait: free guests", len(free), "duelists", len(cand), int(g.time))
		}
		return false
	}
	near := func(l []*Guest) {
		for i := 1; i < len(l); i++ {
			for j := i; j > 0 && dist(l[j].pos, c) < dist(l[j-1].pos, c); j-- {
				l[j], l[j-1] = l[j-1], l[j]
			}
		}
	}
	near(cand)
	pa, pb := g.lvl.NearestFree(Vec{c.X - duelGap, c.Y}), g.lvl.NearestFree(Vec{c.X + duelGap, c.Y})
	if dist(pa, pb) < 12 {
		return false
	}
	s := &duelState{a: &pevMem{gu: cand[0], pt: pa}, b: &pevMem{gu: cand[1], pt: pb}, center: c, t0: g.time, bodies: len(g.bodies),
		police: g.policeCalled}
	if !g.pevSendTo(s.a, pa) || !g.pevSendTo(s.b, pb) {
		pevReleaseAll([]*pevMem{s.a, s.b}, r)
		return false
	}
	// the ring: the nearest free guests, each to the nearest spot still empty
	near(free)
	left := append([]Vec(nil), spots...)
	for _, gu := range free {
		if len(left) == 0 {
			break
		}
		if gu == s.a.gu || gu == s.b.gu {
			continue
		}
		bi := 0
		for i := range left {
			if dist(gu.pos, left[i]) < dist(gu.pos, left[bi]) {
				bi = i
			}
		}
		m := &pevMem{gu: gu, pt: left[bi]}
		if !g.pevSendTo(m, left[bi]) {
			continue
		}
		s.ring = append(s.ring, m)
		left = append(left[:bi], left[bi+1:]...)
	}
	var got []Vec
	for _, m := range s.ring {
		got = append(got, m.pt)
	}
	if len(s.ring) < duelRingMin || duelGapOf(c, got) > duelRingGapMax {
		duelRelease(g, s, r)
		return false
	}
	// the rounds and the moves: each round both on a different dance, never the same one twice in a row for one dancer
	s.rounds = 2 + r.Intn(2)
	for i := 0; i < s.rounds; i++ {
		s.roundLen = append(s.roundLen, duelRoundMin+r.Float64()*(duelRoundMax-duelRoundMin))
		var da, db int
		for {
			da, db = duelDance[r.Intn(len(duelDance))], duelDance[r.Intn(len(duelDance))]
			if da != db && (i == 0 || da != s.animA[i-1] && db != s.animB[i-1]) {
				break
			}
		}
		s.animA, s.animB = append(s.animA, da), append(s.animB, db)
	}
	// the votes: the winner by the duel's own dice, a majority of the ring (close or clear)
	s.winner = r.Intn(2)
	n := len(s.ring)
	w := n/2 + 1 + r.Intn(n-n/2)
	if w > n {
		w = n
	}
	s.votes[s.winner], s.votes[1-s.winner] = w, n-w
	a.D = s
	duelBook.started++
	if fastEv || duelDebug() {
		println("duelo start", int(g.time), "ring", n, "rounds", s.rounds, "at", int(c.X), int(c.Y), "screen", int(g.wx(c.X)), int(g.wy(c.Y)))
	}
	return true
}

func (s *duelState) both() bool { return s.a.mine() && s.b.mine() }

// duelAlarm: the police in the party, panic near, or a new body near (a watcher killed).
func (g *Game) duelAlarm(s *duelState) bool {
	if !g.rivalCalmAround(s.center) || g.policeCalled && !s.police {
		return true
	}
	for i := s.bodies; i < len(g.bodies); i++ {
		if dist(g.bodies[i].pos, s.center) < duelNearR {
			return true
		}
	}
	return false
}

func duelUpdate(g *Game, a *partyAct, dt float64) bool {
	s := a.D.(*duelState)
	r := duelDice()
	if s.phase == dlOver {
		return true
	}
	age := g.time - s.t0
	if s.phase < dlWin && (!s.both() || g.duelAlarm(s)) || s.phase == dlWin && g.duelAlarm(s) {
		if fastEv || duelDebug() {
			println("duelo cut: phase", s.phase, "a", s.a.gu.state, s.a.mine(), "b", s.b.gu.state, s.b.mine(), "calm", g.rivalCalmAround(s.center),
				"called", g.policeCalled, "bodies", len(g.bodies)-s.bodies)
		}
		duelCut(g, s, r)
		return true
	}
	// the ring keeps facing the duel; one taken by anything else is let go
	s.ring = pevPruneMems(s.ring)
	for _, m := range s.ring {
		if m.gu.state == gIdle && m.gu.timer > 1000 {
			m.want = gIdle
			m.keep()
			m.gu.dir = faceTo(m.gu.pos, s.center)
		}
	}
	if s.phase >= dlDare && s.phase <= dlRound && g.time >= s.shoutAt {
		s.shoutAt = g.time + 1.6 + r.Float64()*1.4
		if len(s.ring) > 0 {
			if m := s.ring[r.Intn(len(s.ring))]; m.gu.icon == "" {
				if l := g.freshPhrase("duel/crowd", duelCrowdTx, r.Intn); l != "" {
					m.gu.icon, m.gu.iconT = l, 1.6
				}
			}
		}
	}
	switch s.phase {
	case dlWalk:
		if peleaArrived(s.a) && peleaArrived(s.b) {
			s.phase, s.t0 = dlDare, g.time
			s.a.want, s.b.want = gIdle, gIdle
			s.a.gu.icon, s.a.gu.iconT = pevPick(r, duelDareTx), 1.5
			s.a.pose(AnimPoint)
			s.b.pose(AnimIdle)
		} else if age > duelWalkMax {
			duelCut(g, s, r)
			return true
		}
	case dlDare:
		if age > duelDareLen/2 && s.b.gu.dAnim == AnimIdle {
			s.b.gu.icon, s.b.gu.iconT = pevPick(r, duelAcceptTx), 1.5
			s.b.gu.dAnim, s.a.gu.dAnim = AnimPoint, AnimIdle
		}
		if age > duelDareLen {
			s.phase, s.t0, s.round = dlRound, g.time, 0
			s.a.pose(s.animA[0])
			s.b.pose(s.animB[0])
		}
	case dlRound:
		if age > s.roundLen[s.round] {
			s.round++
			s.t0 = g.time
			if s.round >= s.rounds {
				s.phase = dlVote
				s.a.pose(AnimIdle)
				s.b.pose(AnimIdle)
				for _, m := range s.ring { // hands up: the vote
					m.pose(AnimCheer)
				}
				lose := s.a
				if s.winner == 0 {
					lose = s.b
				}
				lose.gu.dAnim, lose.gu.dir = AnimTired, DirDown
				lose.gu.icon, lose.gu.iconT = g.freshPhrase("duel/lose", duelLoseTx, r.Intn), duelVoteLen
			} else {
				s.a.pose(s.animA[s.round])
				s.b.pose(s.animB[s.round])
			}
		}
	case dlVote:
		for _, m := range s.ring {
			m.keep()
		}
		s.a.keep()
		s.b.keep()
		if age > duelVoteLen {
			win, lose := s.a, s.b
			if s.winner == 1 {
				win, lose = s.b, s.a
			}
			name := rivalPerson(lose.gu)
			lose.gu.icon, lose.gu.iconT = "", 0
			peleaKill(g, lose.gu) // falls with his body and blood: not the player's, no stars, no police heat
			s.killed = lose.gu
			s.bodies = len(g.bodies) // his own body is no alarm
			win.pose(AnimCheer)
			win.gu.icon, win.gu.iconT = g.freshPhrase("duel/win", duelWinTx, r.Intn), 2.4
			for _, m := range s.ring {
				m.hold(gIdle) // they clap (duelItems)
				m.gu.timer, m.gu.lookT, m.gu.fun = 9999, 5, 0
			}
			s.phase, s.t0 = dlWin, g.time
			duelBook.finished++
			if fastEv || duelDebug() {
				println("duelo death", g.time, "loser at", int(g.wx(lose.gu.pos.X)), int(g.wy(lose.gu.pos.Y)))
			}
			if wn := rivalPerson(win.gu); duelBook.win.name == "" && wn.name != "" && name.name != "" {
				duelBook.win, duelBook.lose = wn, name
			}
		}
	case dlWin:
		if s.winnerMem().mine() {
			s.winnerMem().keep()
		}
		if age > duelWinLen {
			duelRelease(g, s, r)
			return true
		}
	}
	if s.phase == dlDare || s.phase == dlRound {
		s.a.keep()
		s.b.keep()
		s.a.gu.dir, s.b.gu.dir = faceTo(s.a.gu.pos, s.b.gu.pos), faceTo(s.b.gu.pos, s.a.gu.pos)
		if s.phase == dlRound && int(age*2)%3 == 2 { // now and then they turn to the ring
			s.a.gu.dir, s.b.gu.dir = DirDown, DirDown
		}
	}
	return false
}

func (s *duelState) winnerMem() *pevMem {
	if s.winner == 1 {
		return s.b
	}
	return s.a
}

// duelCut: the clean cut: nobody dies, everybody is let go.
func duelCut(g *Game, s *duelState, r *rand.Rand) {
	if s.phase == dlOver {
		return
	}
	s.cut = true
	duelBook.cuts++
	for _, m := range []*pevMem{s.a, s.b} {
		if m != nil && m.mine() && m.gu.icon != "" {
			for _, l := range append(append([]string(nil), duelDareTx...), duelAcceptTx...) {
				if m.gu.icon == l {
					m.gu.icon, m.gu.iconT = "", 0
				}
			}
		}
	}
	duelRelease(g, s, r)
	if fastEv || duelDebug() {
		println("duelo cut", int(g.time))
	}
}

// duelRelease: everybody back to his own business (the ones something else took are only forgotten).
func duelRelease(g *Game, s *duelState, r *rand.Rand) {
	if s.phase == dlOver {
		return
	}
	for _, m := range append([]*pevMem{s.a, s.b}, s.ring...) {
		if m == nil || m.gu == nil || m.gu.out() {
			continue
		}
		gu := m.gu
		if m.mine() || gu.state == gFun && gu.fun == 18 {
			gu.state, gu.timer, gu.path, gu.moving, gu.fun, gu.dAnim = gIdle, 0.5+r.Float64()*2, nil, false, 0, AnimIdle
			gu.dur, gu.lookT = 0, 0
		} else {
			pevForget(m)
		}
	}
	s.ring = nil
	s.phase = dlOver
}

// ---- drawing -------------------------------------------------------------------------------------------------

// duelItems: the ring claps, notes and sparkles over the two while they dance, the votes over them, and claps again
// for the winner.
func duelItems(g *Game, dst *ebiten.Image, a *partyAct, items []drawItem) []drawItem {
	s := a.D.(*duelState)
	if s.phase < dlRound || s.phase == dlOver {
		return items
	}
	plot := g.plotter(dst)
	k := g.pevK()
	px := g.pevPx()
	if s.phase == dlRound || s.phase == dlWin {
		for _, m := range s.ring {
			gu := m.gu
			if gu.out() || gu.state != gIdle || gu.timer < 1000 {
				continue
			}
			items = append(items, drawItem{gu.pos.Y + 0.3, func() {
				cx, cy := g.pevXY(gu.pos)
				drawClapPix(plot, cx, cy-k(34), px, g.time, int(math.Abs(gu.pos.X)))
			}})
		}
	}
	for i, m := range []*pevMem{s.a, s.b} {
		gu, i := m.gu, i
		if gu.out() {
			continue
		}
		switch s.phase {
		case dlRound:
			items = append(items, drawItem{gu.pos.Y + 0.4, func() {
				cx, cy := g.pevXY(gu.pos)
				drawNotesPix(plot, cx, cy-k(40), px, g.time+float64(i)*0.37, 2)
				duelSparkPix(plot, cx, cy-k(20), px, g.time+float64(i)*1.3)
			}})
		case dlVote:
			v := s.votes[i]
			items = append(items, drawItem{gu.pos.Y + 0.4, func() {
				cx, cy := g.pevXY(gu.pos)
				if v >= 10 {
					drawDigitPix(plot, cx-4*px, cy-k(46), px, v/10, pevGold)
					drawDigitPix(plot, cx, cy-k(46), px, v%10, pevGold)
				} else {
					drawDigitPix(plot, cx-px, cy-k(46), px, v, pevGold)
				}
			}})
		case dlWin:
			if i == s.winner {
				items = append(items, drawItem{gu.pos.Y + 0.4, func() {
					cx, cy := g.pevXY(gu.pos)
					drawStarsPix(plot, cx, cy-k(38), px, g.time)
				}})
			}
		}
	}
	return items
}

// duelSparkPix: three little crosses that blink around a dancer's body.
func duelSparkPix(plot plotFn, cx, cy, px int, t float64) {
	for i := 0; i < 3; i++ {
		ph := int(t*5) + i*2
		if ph%3 == 0 {
			continue
		}
		a := float64(ph%7) * 0.9
		x := cx + int(math.Round(math.Cos(a)*9))*px
		y := cy + int(math.Round(math.Sin(a)*7))*px
		col := pevNoteCols[(ph+i)%len(pevNoteCols)]
		plot(x, y-px, px, 3*px, col)
		plot(x-px, y, 3*px, px, col)
	}
}

// ---- the newspaper ---------------------------------------------------------------------------------------------

const paperDuelHead = "DUELO A MUERTE"

// paperDuelTexts: {P} won, {Q} died.
var paperDuelTexts = [][2]string{
	{"{^Q} murió perdiendo un duelo de baile contra {P}. El público votó.",
		"{Q} died losing a dance-off to {P}. The crowd voted."},
	{"{^P} ganó el duelo de baile de la noche; {Q} no sobrevivió a la derrota.",
		"{P} won the dance-off of the night; {Q} did not survive the defeat."},
}

// paperDuelNow: the first deadly duel of this party (winner, loser; empty names = none).
func (g *Game) paperDuelNow() [2]ptPerson {
	b := &duelBook
	if b.g != g || b.lvl != g.lvl || b.win.name == "" || b.lose.name == "" {
		return [2]ptPerson{}
	}
	return [2]ptPerson{b.win, b.lose}
}

// paperDuelBriefs: the news of the duel (nightwinner.go joins it to the special news; 3 at most).
func paperDuelBriefs(f paperFacts) []paperBrief {
	if f.duel[0].name == "" || f.duel[1].name == "" {
		return nil
	}
	t := paperDuelTexts[int(paperTplHash(f.seed, "duel", 36)>>1)%len(paperDuelTexts)]
	v := ptVals{P: f.duel[0], Q: f.duel[1]}
	return []paperBrief{{paperDuelHead, ptExpand(t[0], "es", &v), ptExpand(t[1], "en", &v)}}
}

func init() {
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	for _, p := range [][2]string{
		{"¡Te reto!", "I challenge you!"}, {"¡Te reto a un duelo!", "I challenge you to a duel!"},
		{"¡A muerte en la pista!", "To the death, on the floor!"}, {"¡Tú y yo, ahora!", "You and me, now!"},
		{"¡Acepto!", "I accept!"}, {"¡Acepto el reto!", "Challenge accepted!"},
		{"¡Prepárate a perder!", "Get ready to lose!"}, {"¡Hecho! ¡A bailar!", "Deal! Let's dance!"},
		{"¡Corro, corro!", "Circle up, circle up!"}, {"¡Duelo a muerte!", "Dance to the death!"},
		{"¡Dale, dale!", "Go, go, go!"}, {"¡Esos pasos!", "Those moves!"}, {"¡Uy, uy, uy!", "Ooh, ooh, ooh!"},
		{"¡Invicto!", "Undefeated!"}, {"¡La pista es mía!", "The floor is mine!"}, {"¡Descansa en paz!", "Rest in peace!"},
		{"Mis piernas...", "My legs..."}, {"Me falta el aire...", "Can't... breathe..."}, {"Adiós, mundo cruel", "Goodbye, cruel world"},
		{paperDuelHead, "DANCE TO THE DEATH"},
	} {
		add(p[0], p[1])
	}
	if _, ok := paperBriefHeads[paperDuelHead]; !ok {
		paperBriefHeads[paperDuelHead] = "DANCE TO THE DEATH"
	}
}
