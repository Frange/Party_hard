package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// STEALTH mode ("modo SIGILO"), rebuilt in v1.9.204: its own mode, apart from the normal game. Only here do these rules
// apply (g.stealth is false everywhere else and every hook starts with that check).
//
// ENTRY POINTS: the LEVEL SELECTOR (stealth_select.go: only once the second boss of the campaign is beaten, and only in
// the parties listed in sthLevels that the player has won), the DEBUG menu row stealthMenuLabel and the flag -stealth [-level N] (main.go).
// startStealth(levelIdx) is the one place that starts it.
//
// RULES
//   - The party is won as usual (nobody left alive) but UNSEEN: if the player was never detected the end panel says
//     "SIN SER VISTO" and a toast shows the badge (it is not saved: the progress is frozen while the mode runs).
//   - ONLY THE BOX AND THE KNIFE: no traps, no poison, no clothes or suits, no hiding places (the level is stripped of
//     them in stealthDef, the keys do nothing and the help does not list them).
//   - NO POLICE. FIVE SOLDIERS (sthsoldier.go): immune, each with his post (safety zone) and his round; they talk by
//     walkie-talkie and share the last known position of the player. A guest or a camera that detects the player makes
//     the nearest soldier run to the spot at least.
//   - DETECTED = somebody has the player inside their cone (guests, soldiers) for sthSeeTime seconds, or somebody saw a
//     kill (suspectSeenBy). Phases: RED ("ALERTA", sthRedTime s): the five soldiers hunt him; seen again resets the
//     timer; a soldier that reaches him captures him. YELLOW ("PRECAUCION", sthYellowTime s): less active; a body
//     found by a soldier opens it too. Then GREEN: back to their zones, normal round.
//   - THE CARDBOARD BOX (E): with it on, nobody detects the player and he walks at sthBoxSpeed and cannot attack. It
//     does NOT work with an alert (red or yellow): it falls off when the alert starts and cannot be put on until it is
//     green again. If somebody sees him MOVING in the box the suspicion meter ("?") fills and the box is torn off
//     (broken for sthBoxRepair s). It also fails when somebody BUMPS into him or when he stands still in front of a
//     soldier closer than sthBoxNear px for sthBoxStill s.
//   - Facilitation: sthGuests guests instead of 45-60 (sthGuests2P with two players), sthHedges extra short hedges that
//     make corridors (stealthDef: a copy of the level, the original is untouched), no random events or killers.
//   - TWO PLAYERS: the same rules with more guests (and the decoy noise of stealth2p.go, which only moves soldiers).
// ---------------------------------------------------------------------------

const (
	sthCalm = iota
	sthRed
	sthYellow
)

const (
	sthRedTime    = 14.0  // seconds of ALERT
	sthYellowTime = 10.0  // seconds of CAUTION
	sthSeeTime    = 0.40  // seconds inside a cone before it counts as detected
	sthSeeAlert   = 0.22  // ...with an alert on: they are ready
	sthBoxSpeed   = 0.5   // speed under the box
	sthBoxBump    = 11.0  // closer than this somebody bumps into the box
	sthBoxNear    = 60.0  // a soldier closer than this and in front...
	sthBoxStill   = 2.0   // ...and the player standing still this long: the box is blown
	sthSusTime    = 2.0   // seconds in the sight of somebody, moving in the box, for the suspicion to fill
	sthSusRange   = 110.0 // how far a guest notices a box that walks (soldiers: x1.3)
	sthBoxRepair  = 6.0   // seconds a torn box cannot be put on again
	sthGuests     = 36    // guests of a stealth party (1 player)
	sthGuests2P   = 52    // ...and with two players (the normal game adds 20-30; the hard cap of 95 is never near)
	sthHedges     = 7     // short hedges added to make corridors
	sthGraceTime  = 4.0   // seconds of play at the start without detection (the player stands in the open)
	sthIntroTime  = 3.0   // seconds of the MODO SIGILO plate (the action key skips it after sthIntroMin)
	sthIntroMin   = 0.5
	sthNoiseNear  = 130.0 // 2 players: the decoy needs a soldier this close to make the noise
	sthNoiseThrow = 90.0  // ...and the noise falls this far in front of him
	sthNoiseRange = 330.0 // soldiers this close to the noise go to it
	sthNoiseTime  = 6.0   // seconds they stay on it
	sthNoiseCD    = 4.0   // seconds before the same player can make another one
)

const stealthMenuLabel = "Modo SIGILO: ganar sin ser visto (caja de cartón)"

// sthPlayer: what is kept per player (the detection is per player, the phase panel is shared).
type sthPlayer struct {
	meter  float64 // 0..1: how long somebody has been looking at him
	box    bool    // wearing the cardboard box
	still  float64 // seconds standing still in the box in front of a soldier
	sus    float64 // 0..1: how suspicious the watchers are of the box that moves (the "?")
	repair float64 // seconds left before a torn box can be put on again
}

type stealthState struct {
	sthPlayer  // player 1 (the only one in the normal mode): s.meter, s.box, s.still
	phase      int
	t          float64 // seconds left of the red / yellow phase
	detections int     // times detected in this party (both players)
	exT        float64 // seconds left of the big "!"
	exMax      float64
	boxBlown   float64 // seconds left of the "box blown" flash
	boxTorn    int     // boxes torn off by the suspicion
	grace      float64 // seconds left at the start in which nobody can detect him yet (he is in the open)
	intro      float64 // seconds left of the MODO SIGILO plate (the game is stopped while it shows)
	introAge   float64

	// the soldiers (sthsoldier.go)
	sold       []*sthSoldier
	rng        *rand.Rand
	seer       *sthSoldier // the soldier that has the player in his cone this frame
	responder  *sthSoldier // who runs to the last warning
	lastKnown  Vec         // the last known position of the player, shared on the radio
	lastKnownT float64
	hasKnown   bool
	radioFree  float64 // game time before which no new position report is made
	radioQ     []sthRadioLine
	radios     int // lines said on the walkie-talkie (tests)
	lastSay    string
	bodyFree   float64
	bodies     int // bodies found by the soldiers or reported
	alerts     int // dispatches (a new alert or a new position in red)
	hitSoldier int // blows given to a soldier
	captures   int

	// 2 players (-stealth2p, DEBUG): player 2's own state, who caused each detection, and the decoy noise
	two      sthPlayer
	by       [2]int // detections caused by each player
	culprit  int    // who caused the last detection (0 / 1)
	whistles [2]int // noises made by each player
	cd       [2]float64
	noiseT   float64 // seconds left of the noise that the soldiers walk to
	noisePos Vec
	noiseAt  float64 // timer to send them again
	noiseFx  float64 // seconds of the ring drawn where the noise fell
}

// of: the per-player state (0 = player 1, 1 = player 2).
func (s *stealthState) of(i int) *sthPlayer {
	if i == 1 {
		return &s.two
	}
	return &s.sthPlayer
}

// ---- entry / exit -------------------------------------------------------------------------------

// stealthBegin runs at the start of loadLevel: the mode is on only for the level that asked for it.
func (g *Game) stealthBegin() {
	g.stealth, g.stealthNext = g.stealthNext, false
	g.stealth2, g.stealth2Next = g.stealth && g.stealth2Next, false
	g.sth = stealthState{}
}

// startStealth: the single entry point of the mode (level index into levelDefs). The caller has frozen the
// progress (the selector: startStealthFromSelector; DEBUG session or debug flag).
func (g *Game) startStealth(i int) {
	g.startStealthN(i, false)
}

// startStealth2P: the same mode with two players (DEBUG menu row and -stealth2p).
func (g *Game) startStealth2P(i int) { g.startStealthN(i, true) }

func (g *Game) startStealthN(i int, two bool) { g.startStealthRun(i, two, false) }

// startStealthRetry: the party is played again after a death or a capture (R, the retry of the defeat): the plate
// of the mode is not shown again.
func (g *Game) startStealthRetry(i int) { g.startStealthRun(i, g.stealth2, true) }

func (g *Game) startStealthRun(i int, two, retry bool) {
	g.stealth2Next = two
	if i < 0 || i >= len(levelDefs) {
		i = 0
	}
	g.stealthNext = true
	g.loadLevel(i)
	g.stealthLayer()
	g.mode = ModePlay
	g.sth.grace = sthGraceTime
	if !retry {
		g.sth.intro, g.sth.introAge = sthIntroTime, 0
	}
	if g.snd != nil {
		g.snd.StartMusic()
	}
	if two {
		g.say(fmt.Sprintf("SIGILO 2J: ¡cuidado con los soldados! %s / %s: ruido", actKeyName(0, actDance), actKeyName(1, actDance)))
		return
	}
	g.say(fmt.Sprintf("SIGILO: que nadie te vea. %s = caja", actKeyName(0, actInteract)))
}

// stealthExit leaves the mode after the party: back to the level selector (when it came from there), the DEBUG menu
// or the main menu.
func (g *Game) stealthExit() {
	g.stealthNext, g.stealth2Next = false, false
	fromSel := g.sthFrozen != nil
	g.loadLevel(0) // stealthBegin puts the mode off
	switch {
	case fromSel:
		g.mode = ModeLevelSelect
	case g.debugAvail():
		g.mode = ModeDebug
	default:
		g.mode = ModeMenu
	}
}

// stealthIntroTick: the plate of the mode stops the game (nothing moves, no clock) for sthIntroTime seconds; the
// action key skips it. True while it is up. Esc / R still work (they go to the normal code).
func (g *Game) stealthIntroTick(dt float64) bool {
	s := &g.sth
	if !g.stealth || s.intro <= 0 {
		return false
	}
	if actBack.justKeys() || pauseStartPressed() || inpututil.IsKeyJustPressed(ebiten.KeyR) {
		s.intro = 0
		return false
	}
	s.intro -= dt
	s.introAge += dt
	if s.introAge >= sthIntroMin && (actInteract.just() || actConfirm.just() || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)) {
		s.intro = 0
	}
	return s.intro > 0
}

// stealthDef: a copy of the level with a few short hedges more, placed on reachable free floor, away from
// the start, the performers and the guards' routes (the original definition is not touched).
func stealthDef(def *LevelDef) *LevelDef {
	cp := *def
	cp.Props = nil
	for _, in := range def.Props { // only the box and the knife: no traps, poison, clothes or hiding places
		if !sthStripKind(propKinds[in.Kind]) && in.Kind != "closet" && in.Kind != "wardrobe" {
			cp.Props = append(cp.Props, in)
		}
	}
	if propKinds["hedge"] == nil {
		return &cp
	}
	so := seatsOff // the hedges go first; the seats of seats.go are placed round them afterwards
	seatsOff = true
	tmp := buildLevel(&cp)
	seatsOff = so
	isHedge := func(p *Prop) bool { return p.Name == "hedge" }
	have := 0
	for _, p := range tmp.Props {
		if isHedge(p) {
			have++
		}
	}
	n0 := len(tmp.Props)
	tmp.ensureBooth("hedge", have+sthHedges, isHedge, []Vec{def.Start}, 24)
	for _, pr := range tmp.Props[n0:] {
		if !isHedge(pr) || stealthHedgeBlocks(def, pr) || stealthHedgeTouches(tmp.Props[:n0], pr) {
			continue
		}
		in := PropInst{Kind: "hedge", X: pr.X, Y: pr.Y}
		if def.PropScale > 0 && def.PropScale != 1 {
			in.Scale = def.PropScale
		}
		cp.Props = append(cp.Props, in)
	}
	return &cp
}

// stealthHedgeTouches: a hedge whose footprint (level: the props the level already had) (plus a step) touches another solid prop's footprint: it would close
// the gap between them (the pirate ship's anchor, v1.4.0) even when the pair rules let them stand side by side.
func stealthHedgeTouches(level []*Prop, pr *Prop) bool {
	foot := pr.Foot.Grow(4)
	for _, o := range level {
		if o.K == nil || o.K.NoSolid {
			continue
		}
		f := o.Foot
		if foot.X < f.X+f.W && f.X < foot.X+foot.W && foot.Y < f.Y+f.H && f.Y < foot.Y+foot.H {
			return true
		}
	}
	return false
}

// stealthHedgeBlocks: a hedge that would sit on a guard's route point, a performer or the start.
func stealthHedgeBlocks(def *LevelDef, pr *Prop) bool {
	foot := pr.Foot.Grow(18)
	for _, route := range def.Guards {
		for _, w := range route {
			if foot.Has(w.X, w.Y) {
				return true
			}
		}
	}
	for _, pf := range def.Performers {
		if foot.Has(pf.Pos.X, pf.Pos.Y) {
			return true
		}
	}
	return foot.Has(def.Start.X, def.Start.Y)
}

// sthStripKind: the props that the stealth mode takes away: traps, poison (bowl and flask), clothes and suits (items,
// wardrobes) and every hiding place.
func sthStripKind(k *PropKind) bool {
	return k != nil && (k.Hide || k.Poison || k.Trap != "" || k.Item != "")
}

func sthStripProp(pr *Prop) bool {
	return sthStripKind(pr.K) || pr.Name == "closet" || pr.Name == "wardrobe"
}

// sthGuestCount: guests of a stealth party (more with two players, as in the normal game).
func sthGuestCount(two bool) int {
	if two {
		return sthGuests2P
	}
	return sthGuests
}

// stealthLayer: what is done to the party once it is loaded: fewer guests, no random events, no police, no
// traps / poison / clothes / hiding places, and the five soldiers.
func (g *Game) stealthLayer() {
	g.twoExtra = 0 // the count of guests is set below (two players: sthGuests2P)
	n, keep := 0, sthGuestCount(g.stealth2)
	for _, gu := range g.guests {
		if gu.perf != "" || gu.out() || gu.py != nil {
			continue
		}
		if n++; n > keep { // the extra ones (groups too) are gone, like in enforceGuestCap
			gu.gone = true
		}
	}
	g.guards, g.cops = nil, nil // no police and no security guards: the soldiers (sthsoldier.go)
	for _, pr := range g.lvl.Props {
		if !pr.gone && sthStripProp(pr) { // whatever the level generator added after stealthDef
			pr.gone = true
		}
	}
	g.total = g.aliveCount()
	for _, gu := range g.guests {
		if g.lvl.SolidP(gu.pos.X, gu.pos.Y) {
			gu.pos = g.lvl.NearestFree(gu.pos)
		}
	}
	const never = 1e9
	g.arrivalT, g.slasherT, g.slot2.t, g.eventT, g.murderT, g.cheerT, g.streakT = never, never, never, never, never, never, never
	g.sthSpawnSoldiers()
}

// ---- the cardboard box ---------------------------------------------------------------------------

// stealthBoxed: wearing the box AND calm: with any alert the box does not work.
func (g *Game) stealthBoxed(p *Player) bool {
	return g.stealth && p != nil && g.sth.of(g.playerIndex(p)).box && g.sth.phase == sthCalm
}

// stealthInteract: E puts the box on or takes it off (before any other use of E).
func (g *Game) stealthInteract(p *Player) bool {
	if !g.stealth || p == nil || p != g.p || p.hidden || p.dead || p.carrying != nil {
		return false
	}
	s := &g.sth
	sp := s.of(g.playerIndex(p))
	switch {
	case sp.box:
		sp.box, sp.still, sp.sus = false, 0, 0
		g.say("Caja fuera")
	case s.phase != sthCalm:
		g.say("¡Con la alerta la caja no sirve!")
	case sp.repair > 0:
		g.say("La caja está rota: espera un poco")
	default:
		sp.box, sp.still, sp.sus = true, 0, 0
		g.say("Caja puesta: nadie te ve")
	}
	return true
}

func (g *Game) stealthSpeedMul(p *Player) float64 {
	if g.stealthBoxed(p) {
		p.running = false
		return sthBoxSpeed
	}
	return 1
}

func (g *Game) stealthNoAttack() bool {
	if g.stealthBoxed(g.p) {
		g.say(fmt.Sprintf("Quita la caja para atacar (%s)", actKeyName(g.playerIndex(g.p), actInteract)))
		return true
	}
	return false
}

// ---- detection and phases ------------------------------------------------------------------------

// stealthSeen: somebody has the player inside their vision cone (guests: the same ranges as the normal game;
// the soldiers see further). s.seer is the soldier that has him, if it is one.
func (g *Game) stealthSeen(p *Player) bool {
	g.sth.seer = nil
	if g.cameraSees(p.pos) { // a security camera has him in its cone (camera.go)
		return true
	}
	for _, gu := range g.guests {
		if gu.out() || gu.state == gSleep || gu.state == gLift || gu.state == gZombie {
			continue
		}
		if g.sees(gu.pos, gu.dir, p.pos, guestRange, guestDot) {
			return true
		}
	}
	for _, sd := range g.sth.sold {
		if g.sthSoldierSees(sd, p.pos) {
			g.sth.seer = sd
			return true
		}
	}
	return false
}

// stealthBoxBusted: under the box nobody sees the player, but somebody can bump into him or he can be
// standing still in front of a soldier for too long.
func (g *Game) stealthBoxBusted(p *Player, dt float64) bool {
	sp := g.sth.of(g.playerIndex(p))
	bump := func(at Vec) bool { return dist(at, p.pos) < sthBoxBump }
	for _, gu := range g.guests {
		if !gu.out() && bump(gu.pos) {
			return true
		}
	}
	near := false
	for _, sd := range g.sth.sold {
		if bump(sd.pos) {
			return true
		}
		if g.sees(sd.pos, sd.dir, p.pos, sthBoxNear, sthSoldDot) {
			near = true
		}
	}
	if near && !p.moving {
		sp.still += dt
	} else {
		sp.still = 0
	}
	return sp.still >= sthBoxStill
}

// stealthBoxSuspect: somebody who sees the box MOVE gets suspicious (the "?" over it fills); full, the box is torn
// off and broken for a while. Standing still in the box is quiet (but see stealthBoxBusted).
func (g *Game) stealthBoxSuspect(p *Player, sp *sthPlayer, dt float64) {
	rate := 0.0
	if p.moving {
		for _, gu := range g.guests {
			if gu.out() || gu.state == gSleep || gu.state == gLift || gu.state == gZombie {
				continue
			}
			if g.sees(gu.pos, gu.dir, p.pos, sthSusRange, guestDot) {
				rate = math.Max(rate, 1)
			}
		}
		for _, sd := range g.sth.sold {
			if g.sees(sd.pos, sd.dir, p.pos, sthSusRange*1.3, sthSoldDot) {
				rate = math.Max(rate, 1.5)
				if sd.mark == "" {
					sd.mark, sd.markT = "?", 0.8
				}
			}
		}
	}
	if rate > 0 {
		sp.sus += dt / sthSusTime * rate
	} else {
		sp.sus = math.Max(0, sp.sus-dt*0.7)
	}
	if sp.sus >= 1 {
		s := &g.sth
		sp.box, sp.still, sp.sus, sp.repair = false, 0, 0, sthBoxRepair
		s.boxBlown = 2.5
		s.boxTorn++
		if g.snd != nil {
			g.snd.Play("thud")
		}
		g.say("¡Han visto que la caja se mueve! Te la quitan")
	}
}

func (g *Game) updateStealth(dt float64) {
	if !g.stealth || g.mode != ModePlay || g.p == nil {
		return
	}
	s := &g.sth
	if s.exT > 0 {
		s.exT -= dt
	}
	if s.boxBlown > 0 {
		s.boxBlown -= dt
	}
	if s.grace > 0 {
		s.grace -= dt
	}
	g.updateStealthNoise(dt)
	g.updateSoldiers(dt)
	g.sthDebugDemo()
	if g.livePlayers() == 0 {
		return
	}
	for _, p := range g.players() {
		if !p.dead {
			g.stealthWatch(p, dt)
		}
	}
	switch s.phase {
	case sthRed:
		if s.t -= dt; s.t <= 0 {
			g.sthSetPhase(sthYellow, sthYellowTime)
		}
	case sthYellow:
		if s.t -= dt; s.t <= 0 {
			g.sthSetPhase(sthCalm, 0)
		}
	}
}

// stealthWatch: who sees THIS player (each one has his own meter and his own box).
func (g *Game) stealthWatch(p *Player, dt float64) {
	s := &g.sth
	sp := s.of(g.playerIndex(p))
	if sp.repair > 0 {
		sp.repair -= dt
	}
	switch {
	case p.hidden: // (no hiding places in this mode; kept for a player placed in one by hand)
		sp.meter = math.Max(0, sp.meter-dt*1.5)
	case g.stealthBoxed(p):
		sp.meter = 0
		if g.stealthBoxBusted(p, dt) {
			s.boxBlown = 2.5
			g.stealthDetectBy(p)
		} else {
			g.stealthBoxSuspect(p, sp, dt)
		}
	default:
		sp.sus = 0
		if s.grace <= 0 && g.stealthSeen(p) {
			k := dt / sthSeeTime
			if s.phase != sthCalm {
				k = dt / sthSeeAlert
			}
			if s.seer != nil && dist(s.seer.pos, p.pos) < 60 {
				k *= 1.5
			}
			sp.meter += k
		} else {
			sp.meter = math.Max(0, sp.meter-dt*1.5)
		}
		if sp.meter >= 1 {
			g.stealthDetectBy(p)
		}
	}
}

// stealthDetect: the player was detected. First time (or from caution): the alert sound, the big "!", the soldiers
// are warned. During the red phase it only starts the time again (and the soldiers get the new position).
func (g *Game) stealthDetect() { g.stealthDetectBy(g.p) }

// stealthDetectBy: player p was detected. The red alert is for both players; it remembers who caused it.
func (g *Game) stealthDetectBy(p *Player) {
	if !g.stealth || p == nil || p.dead {
		return
	}
	s := &g.sth
	i := g.playerIndex(p)
	sp := s.of(i)
	sp.meter, sp.sus = 0, 0
	if sp.box {
		sp.box, sp.still = false, 0
		s.boxBlown = 2.5
	}
	seer := s.seer
	s.seer = nil
	if s.phase == sthRed {
		s.t = sthRedTime
		if !s.hasKnown || dist(p.pos, s.lastKnown) > 70 {
			g.sthShare(p.pos, seer, true)
			g.sthDispatch(p.pos)
		} else {
			s.lastKnown, s.lastKnownT = p.pos, g.time
		}
		return
	}
	g.sthSetPhase(sthRed, sthRedTime)
	s.detections++
	s.by[i]++
	s.culprit = i
	s.exT, s.exMax = 1.6, 1.6
	g.stealthSound()
	g.say("¡Te han visto!")
	g.killPos = p.pos
	g.sthShare(p.pos, seer, true)
	g.sthDispatch(p.pos)
}

// stealthAlertSfx: the alert sting, synthesised like every sound of the game: three quick rising square
// pulses and a held, buzzing top note over a low thump (short, its own tune).
func stealthAlertSfx() []byte {
	return mix(
		tone(587, 0.09, 0.5, 8, 1),
		shift(tone(880, 0.09, 0.5, 8, 1), 0.10),
		shift(tone(1175, 0.09, 0.5, 8, 1), 0.20),
		shift(tone(1175, 0.40, 0.4, 4, 2), 0.30),
		tone(110, 0.28, 0.6, 9, 0),
	)
}

func (g *Game) stealthSound() {
	s := g.snd
	if s == nil || s.muted || s.sfx == nil {
		return
	}
	if _, ok := s.sfx["stealth_alert"]; !ok {
		s.sfx["stealth_alert"] = stealthAlertSfx()
	}
	s.Play("stealth_alert")
}

// ---- the end -------------------------------------------------------------------------------------

func (g *Game) stealthWin() {
	g.endTime = g.time
	g.snd.Play("win")
	g.mode = ModeLevelDone
	if g.sth.detections == 0 {
		g.toasts = append(g.toasts, trophyToast{name: "SIN SER VISTO", reward: "Modo sigilo"})
	}
}

func (g *Game) stealthDoneTitle(s string) string {
	if g.stealth && g.sth.detections == 0 {
		return "SIN SER VISTO"
	}
	return s
}

func (g *Game) stealthDoneSub(s string) string {
	if !g.stealth {
		return s
	}
	if g.sth.detections == 0 {
		if g.stealth2 {
			return "Fantasmas perfectos: nadie os detectó"
		}
		return "Fantasma perfecto: nadie te detectó"
	}
	return tr("Fiesta limpia, pero te detectaron:") + " " + strconv.Itoa(g.sth.detections)
}

func (g *Game) stealthDoneHint(s string) string {
	if g.stealth {
		return "ENTER: salir del modo sigilo"
	}
	return s
}

// ---- drawing -------------------------------------------------------------------------------------

// stealthDrawBox draws the player as a cardboard box; false when he does not wear it.
func (g *Game) stealthDrawBox(dst *ebiten.Image, p *Player) bool {
	if !g.stealthBoxed(p) || p.dead {
		return false
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	x, y := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
	bob := 0.0
	if p.moving {
		bob = math.Round(math.Abs(math.Sin(p.anim*1.2)) * 1.5)
	}
	w, h := math.Round(22*sc), math.Round(24*sc)
	y -= bob
	fillRect(dst, x-w/2-1, y-2, w+2, 4, rgba(0x000000, 70)) // shadow
	fillRect(dst, x-w/2, y-h, w, h, rgb(0xb98a52))          // sides
	fillRect(dst, x-w/2, y-h, w, 3, rgb(0xd8b878))          // lid flaps
	fillRect(dst, x-1, y-h, 2, h, rgb(0xd8b878))            // tape
	fillRect(dst, x-w/2, y-h+3, w, 1, rgb(0x7a5430))
	fillRect(dst, x-w/2, y-4, w, 4, rgb(0x9a6e3e)) // darker base
	fillRect(dst, x-w/2, y-h, 1, h, rgb(0x7a5430)) // edges
	fillRect(dst, x+w/2-1, y-h, 1, h, rgb(0x7a5430))
	fillRect(dst, x-w/2+3, y-h*0.55, w-6, 3, rgb(0x2a1c10)) // the slit he looks through
	return true
}

// stealthCone paints the cone of vision of one watcher as strips along his looking direction, cut where a
// wall stops the sight.
func (g *Game) stealthCone(dst *ebiten.Image, pos Vec, dir Dir, rng, minDot float64, col color.RGBA) {
	if g.visK > 0 {
		rng *= g.visK
	}
	sx, sy := g.wx(pos.X), g.wy(pos.Y)
	if sx < -rng || sx > screenW+rng || sy < -rng || sy > screenH+rng {
		return
	}
	v := dirVec(dir)
	half := math.Sqrt(1-minDot*minDot) / minDot
	eye := Vec{pos.X, pos.Y - 10}
	for s := 6.0; s <= rng; s += 4 {
		at := Vec{eye.X + v.X*s, eye.Y + v.Y*s}
		if !g.lvl.LOS(eye, at) {
			break
		}
		w := math.Min(s*half, math.Sqrt(math.Max(0, rng*rng-s*s)))
		cx, cy := g.wx(at.X), g.wy(at.Y)
		if v.X != 0 {
			fillRect(dst, math.Round(cx)-2, math.Round(cy-w), 4, math.Round(2*w), col)
		} else {
			fillRect(dst, math.Round(cx-w), math.Round(cy)-2, math.Round(2*w), 4, col)
		}
	}
}

var (
	sthColRed    = rgb(0xff4a3a)
	sthColYellow = rgb(0xffd23a)
	sthColCalm   = rgb(0x60e090)
)

func (g *Game) stealthPhaseColor() color.RGBA {
	switch g.sth.phase {
	case sthRed:
		return sthColRed
	case sthYellow:
		return sthColYellow
	}
	return sthColCalm
}

// drawStealth: cones, the detection bar, the "?" of the box, the big "!", the soldiers' radio and the phase panel.
func (g *Game) drawStealth(dst *ebiten.Image) {
	if !g.stealth || g.mode != ModePlay || g.lvl == nil || g.p == nil {
		return
	}
	s := &g.sth
	alpha := uint8(46)
	if s.phase == sthRed {
		alpha = 72
	}
	g.drawSoldierCones(dst, alpha)
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	for i, p := range g.players() {
		px, top := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))-44*sc
		sp := s.of(i)
		if m := sp.meter; m > 0.02 && !p.dead { // how close he is to being detected
			bw := 24.0
			fillRect(dst, px-bw/2-1, top-1, bw+2, 5, rgb(0x14102a))
			c := sthColYellow
			if m > 0.6 {
				c = sthColRed
			}
			fillRect(dst, px-bw/2, top, math.Round(bw*math.Min(1, m)), 3, c)
		}
		if sp.box && sp.sus > 0.02 && !p.dead { // the box that moves: the "?" of the watchers fills up
			c := sthColYellow
			if sp.sus > 0.6 {
				c = sthColRed
			}
			bw := 24.0
			by := top - 4 + 4*sc
			fillRect(dst, px-bw/2-1, by-1, bw+2, 5, rgb(0x14102a))
			fillRect(dst, px-bw/2, by, math.Round(bw*math.Min(1, sp.sus)), 3, c)
			g.bigText(dst, "?", px, by-24, c, rgb(0x14102a), 2)
		}
		if s.exT > 0 && i == s.culprit {
			g.drawBigBang(dst, px, top-8, s)
		}
	}
	g.drawStealthNoise(dst)
	g.drawSoldierTalk(dst)
	g.drawStealthHUD(dst)
}

// drawBigBang: the big exclamation of the detection, popping up over the player's head.
func (g *Game) drawBigBang(dst *ebiten.Image, cx, bottom float64, s *stealthState) {
	age := s.exMax - s.exT
	k := math.Min(1, age/0.12) // pops in
	hot := int(g.time*10)%2 == 0
	body := sthColRed
	if hot {
		body = sthColYellow
	}
	w, h := math.Round(22*k), math.Round(30*k)
	if w < 4 {
		return
	}
	x, y := math.Round(cx-w/2), math.Round(bottom-h-math.Abs(math.Sin(age*9))*3*(1-k*0.5))
	edge := rgb(0x3a0a04)
	fillRect(dst, x-2, y+2, w+4, h-4, edge)
	fillRect(dst, x+2, y-2, w-4, h+4, edge)
	fillRect(dst, x, y, w, h, body)
	ink := rgb(0x3a0a04)
	fillRect(dst, cx-3, y+4, 6, math.Round(h*0.5), ink) // the bar of the "!"
	fillRect(dst, cx-3, y+h-10, 6, 6, ink)              // its dot
}

// drawStealthHUD: phase panel at the top centre: colour, name, seconds left and a bar that empties.
func (g *Game) drawStealthHUD(dst *ebiten.Image) {
	s := &g.sth
	col := g.stealthPhaseColor()
	const px, py, pw, ph = 650.0, 34.0, 290.0, 54.0
	fillRect(dst, px, py, pw, ph, rgba(0x08060f, 215))
	fillRect(dst, px, py, pw, 2, col)
	fillRect(dst, px, py+ph-2, pw, 2, col)
	label, sub := "EN SIGILO", fmt.Sprintf("%s: ponerte la caja", actKeyName(0, actInteract))
	if g.stealth2 {
		sub = fmt.Sprintf("%s: caja · %s o %s: ruido (señuelo)", actKeyName(0, actInteract), actKeyName(0, actDance), actKeyName(1, actDance))
	}
	switch s.phase {
	case sthRed:
		label, sub = "ALERTA", "Los soldados te buscan sin parar"
		if g.stealth2 {
			sub = g.stealthCulpritText()
		}
	case sthYellow:
		label, sub = "PRECAUCIÓN", "Siguen buscando: no te dejes ver"
	default:
		if s.box || (g.stealth2 && s.two.box) {
			sub = fmt.Sprintf("CAJA PUESTA · %s: quitarla", actKeyName(0, actInteract))
			if g.stealth2 {
				sub = fmt.Sprintf("%s: caja (puesta) · %s o %s: ruido", actKeyName(0, actInteract), actKeyName(0, actDance), actKeyName(1, actDance))
			}
		}
	}
	g.drawText(dst, label, px+10, py+2, col, 2)
	g.drawText(dst, sub, px+10, py+30, rgb(0xd8d0f0), 1)
	if s.phase != sthCalm {
		left := int(math.Ceil(s.t))
		g.drawText(dst, fmt.Sprintf("%ds", left), px+pw-58, py+2, col, 2)
		total := sthRedTime
		if s.phase == sthYellow {
			total = sthYellowTime
		}
		bw := pw - 20
		fillRect(dst, px+10, py+ph-6, bw, 3, rgb(0x2a2440))
		fillRect(dst, px+10, py+ph-6, math.Round(bw*clampF(s.t/total, 0, 1)), 3, col)
	}
}

// drawStealthBanner: the plate "MODO SIGILO" at the start of the party (the game is stopped): the title, the goal and how
// to skip it. Whole scales, centred with the same measure it is drawn with.
func (g *Game) drawStealthBanner(dst *ebiten.Image) {
	s := &g.sth
	if !g.stealth || g.mode != ModePlay || s.intro <= 0 {
		return
	}
	const y0, h = 160.0, 220.0
	fillRect(dst, 0, y0, screenW, h, rgba(0x04060a, 225))
	fillRect(dst, 0, y0, screenW, 3, rgb(0x8ab04a))
	fillRect(dst, 0, y0+h-3, screenW, 3, rgb(0x8ab04a))
	g.bigText(dst, "MODO SIGILO", screenW/2, y0+26, rgb(0xd8f08a), rgb(0x1c2a10), 5)
	goal := "Acaba con todos sin que te vean"
	g.drawTextC(dst, goal, screenW/2, y0+104, rgb(0xf4f0e0), 2)
	g.drawTextC(dst, "5 soldados vigilan: solo tienes la caja y el cuchillo", screenW/2, y0+140, rgb(0xb8d090), 1.5)
	hint := fmt.Sprintf("%s: continuar", actKeyName(0, actInteract))
	if s.introAge < sthIntroMin {
		hint = " "
	}
	g.drawTextC(dst, hint, screenW/2, y0+180, rgb(0xa8a0c8), 1)
	fillRect(dst, 16, y0+h-8, math.Round((screenW-32)*clampF(s.intro/sthIntroTime, 0, 1)), 2, rgb(0x6a8a3a))
}

// strings of the mode in English (added to the dictionary of tr(); lang_data.go stays untouched)
func init() {
	for es, en := range map[string]string{
		"EN SIGILO":                           "STEALTH",
		"ALERTA":                              "ALERT",
		"PRECAUCIÓN":                          "CAUTION",
		"%s: ponerte la caja":                 "%s: put the box on",
		"CAJA PUESTA · %s: quitarla":          "BOX ON · %s: take it off",
		"SIGILO: que nadie te vea. %s = caja": "STEALTH: stay unseen. %s = box",
		"SIGILO 2J: ¡cuidado con los soldados! %s / %s: ruido":  "STEALTH 2P: watch the soldiers! %s / %s: noise",
		"Quita la caja para atacar (%s)":                        "Take the box off to attack (%s)",
		"Los soldados te buscan sin parar":                      "The soldiers keep looking for you",
		"Siguen buscando: no te dejes ver":                      "They still search: stay unseen",
		"Caja puesta: nadie te ve":                              "Box on: nobody sees you",
		"Caja fuera":                                            "Box off",
		"¡Con la alerta la caja no sirve!":                      "The box is useless during an alert!",
		"La caja está rota: espera un poco":                     "The box is torn: wait a little",
		"¡Han visto que la caja se mueve! Te la quitan":         "They saw the box move! It is torn off",
		"¡Te han visto!":                                        "You were seen!",
		"SIN SER VISTO":                                         "UNSEEN",
		"Modo sigilo":                                           "Stealth mode",
		"Fantasma perfecto: nadie te detectó":                   "Perfect ghost: nobody spotted you",
		"Fiesta limpia, pero te detectaron:":                    "Clean party, but you were spotted:",
		"ENTER: salir del modo sigilo":                          "ENTER: leave the stealth mode",
		stealthMenuLabel:                                        "STEALTH mode: win unseen (cardboard box)",
		"MODO SIGILO":                                           "STEALTH MODE",
		"Acaba con todos sin que te vean":                       "Take everyone out without being seen",
		"5 soldados vigilan: solo tienes la caja y el cuchillo": "5 soldiers on watch: you only have the box and the knife",
		"%s: continuar":                                         "%s: continue",
		"Los soldados son inmunes: ¡el golpe ha hecho ruido!":   "Soldiers are immune: the blow made noise!",
		"Los soldados te han capturado":                         "The soldiers captured you",
		"¡Última posición: zona norte!":                         "Last position: north zone!",
		"¡Última posición: zona sur!":                           "Last position: south zone!",
		"¡Última posición: zona este!":                          "Last position: east zone!",
		"¡Última posición: zona oeste!":                         "Last position: west zone!",
		"¡Última posición: zona centro!":                        "Last position: centre zone!",
		"Recibido, cambio.":                                     "Copy that, over.",
		"Cuerpo localizado, cambio.":                            "Body located, over.",
		"Lo hemos perdido. Ojo abierto, cambio.":                "We lost him. Eyes open, over.",
		"Policía con memoria (el testigo asustado delata)":      "Police with memory (a scared witness tells on you)",
		"Zona despejada. A los puestos.":                        "Area clear. Back to posts.",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// dbgSthDemo: -sthdemo N (debug, captures): 1 = the player is detected at 1 s (alert, radio, soldiers running);
// 2 = box on and half full "?" (the suspicion of a box that moves).
var dbgSthDemo int

func (g *Game) sthDebugDemo() {
	s := &g.sth
	switch {
	case dbgSthDemo == 1 && g.time > 1 && s.detections == 0:
		s.grace = 0
		g.stealthDetect()
	case dbgSthDemo == 2:
		s.grace = 0
		s.box, s.sus = true, 0.55
	}
}
