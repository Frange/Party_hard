package game

import (
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// THE KNOCK ON THE TOILET DOOR (v1.9.1): the player has been hiding in a PORTABLE TOILET for a long time (25-40 s, a die
// per hiding) and a guest who "has to go" comes: he walks to the door (running, bursting), finds it occupied, KNOCKS for
// 1.5-2 s (the toilet shakes, "¡TOC, TOC! ¡Abre!" over his head, a line in the message bar: the warning, and it can be
// cancelled by coming out yourself) and then pulls the player out: he comes out where he went in (hideLeave), dazed for
// hkDaze seconds (cannot sprint, walks slower; no damage, no stars) and the guest goes in and uses it the normal way
// (updateToilet: the queue becomes "inside", relief, out). The toilet counts as busy for hkBusy more seconds, so the player
// cannot jump back in at once, and hkCool seconds must pass before it can happen again.
//
// Only the portable toilets (prop "portapotty") are used by guests as a toilet and also hide the player; the other refuges
// (bush, closet, dumpster, stall) are not something a guest needs, so nothing is done there.
// It never happens while the police look for the player (wanted, or an officer chasing / searching / arresting / tired
// after a chase: his refuge from the police stays one) nor in STEALTH, the editor, the island and hell. With 2 players
// it works for whichever of them hides. Own dice (hkRng): g.rng never moves. The bazooka (bazooka.go) and the recovery bar
// of hiding (game.go) are not touched: the hiding trophy counts when he goes in, as always.
// ---------------------------------------------------------------------------

const (
	hkMinHide  = 25.0 // seconds hidden before a guest comes (a die between the two)
	hkMaxHide  = 40.0
	hkKnockMin = 1.5 // seconds knocking (the warning)
	hkKnockMax = 2.0
	hkDaze     = 0.8   // seconds of daze after being pulled out
	hkBusy     = 2.5   // seconds the toilet cannot be entered again by the player
	hkCool     = 25.0  // seconds before it can happen again
	hkWalkMax  = 25.0  // the guest gives up if he does not arrive
	hkRange    = 420.0 // how far the guest may come from
	hkSlow     = 0.55  // walking speed while dazed
)

var (
	hkRng  *rand.Rand
	hkSeed int64 // tests: non-zero = deterministic dice
)

type hkState struct {
	lvl       *Level
	hid       [2]float64 // seconds each player has been hiding in a portable toilet
	thr       [2]float64 // seconds at which a guest comes for him (0 = not rolled)
	dazeT     [2]float64
	cool      float64 // game time before which nothing happens
	retry     float64
	who       *Player
	gu        *Guest
	pr        *Prop
	phase     int // 0 nothing, 1 the guest walks to the door, 2 he knocks
	t         float64
	knock     float64 // seconds the guest knocks this time
	busyPr    *Prop
	busyUntil float64
	kicks     int // how many times a player was pulled out this party (tests)
}

var hk hkState

func hkDice() *rand.Rand {
	if hkRng == nil {
		sd := hkSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x70c70c
		}
		hkRng = rand.New(rand.NewSource(sd))
	}
	return hkRng
}

func (g *Game) hkSync() {
	if hk.lvl != g.lvl {
		hk = hkState{lvl: g.lvl}
	}
}

// hkPolice: the police are after a player (no knocking then: his refuge from them is respected).
func (g *Game) hkPolice() bool {
	if g.wanted > 0 {
		return true
	}
	for _, c := range g.cops {
		if c.medic {
			continue
		}
		switch c.state {
		case cChase, cSearch, cArrest, cTired:
			return true
		}
	}
	return false
}

// hkPotty: the portable toilet p hides in (nil = he is not in one).
func hkPotty(p *Player) *Prop {
	if p == nil || !p.hidden || p.dead || p.hideProp == nil || p.hideProp.gone || p.hideProp.Name != "portapotty" {
		return nil
	}
	return p.hideProp
}

// hkLocked: the guest has just taken the toilet pr: the player cannot go in for a moment (game.go interact).
func (g *Game) hkLocked(pr *Prop) bool {
	return hk.lvl == g.lvl && hk.busyPr == pr && g.time < hk.busyUntil
}

// hkDazed: p is still dizzy from being pulled out (game.go: no sprint, slower).
func (g *Game) hkDazed(p *Player) bool {
	return hk.lvl == g.lvl && hk.dazeT[g.playerIndex(p)] > 0
}

func (g *Game) hkOff() bool {
	return g.mode != ModePlay || g.stealth || g.fromEditor || g.noRandomExtras() || g.testVictim != nil || g.lvl == nil
}

// hkUpdate: every frame of the play (game.go updatePlay).
func (g *Game) hkUpdate(dt float64) {
	g.hkSync()
	g.hkDemo()
	for i := range hk.dazeT {
		if hk.dazeT[i] > 0 {
			hk.dazeT[i] -= dt
		}
	}
	if g.hkOff() {
		hk.phase, hk.who, hk.gu, hk.pr = 0, nil, nil, nil
		return
	}
	for _, p := range g.players() {
		i := g.playerIndex(p)
		if hkPotty(p) == nil {
			hk.hid[i], hk.thr[i] = 0, 0
			continue
		}
		if hk.thr[i] == 0 {
			hk.thr[i] = hkMinHide + hkDice().Float64()*(hkMaxHide-hkMinHide)
		}
		hk.hid[i] += dt
	}
	if hk.phase == 0 {
		g.hkTryStart()
		return
	}
	g.hkStep(dt)
}

func (g *Game) hkTryStart() {
	if g.time < hk.cool || g.time < hk.retry || g.hkPolice() || baz.shooter != nil {
		return
	}
	for _, p := range g.players() {
		i := g.playerIndex(p)
		pr := hkPotty(p)
		if pr == nil || hk.hid[i] < hk.thr[i] || g.pottyOccupied(pr) {
			continue
		}
		gu := g.hkPickGuest(pr)
		if gu == nil {
			hk.retry = g.time + 3
			return
		}
		door := Vec{pr.X, pr.Y + 10}
		gu.path = g.lvl.PathG(gu.pos, door)
		gu.need, gu.hurry, gu.hurryT = 0, true, -99
		gu.state, gu.next, gu.dur = gGoto, gToilet, 6
		gu.wcInit, gu.inside, gu.queue = false, nil, nil
		gu.icon, gu.iconT = "WC!", 2
		hk.who, hk.gu, hk.pr, hk.phase, hk.t = p, gu, pr, 1, 0
		return
	}
}

// pottyOccupied: a guest is inside the portable toilet pr.
func (g *Game) pottyOccupied(pr *Prop) bool {
	for _, o := range g.guests {
		if o.inside == pr && o.state == gToilet && !o.out() {
			return true
		}
	}
	return false
}

// hkPickGuest: the nearest guest who can come: free (no group, partner, show, held by an event, kid) and with a way.
func (g *Game) hkPickGuest(pr *Prop) *Guest {
	door := Vec{pr.X, pr.Y + 10}
	var best *Guest
	bd := hkRange
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.py != nil || gu.leader != nil || gu.partner != nil || gu.quirk != "" || gu.inside != nil ||
			gu.queue != nil || gu.timer > 1000 || gu.poison > 0 || gu.bitten > 0 || gu.drunk >= 3 {
			continue
		}
		switch gu.state {
		case gIdle, gLounge, gDance, gDrink:
		default:
			continue
		}
		d := dist(gu.pos, door)
		if d < 30 || d >= bd {
			continue
		}
		if len(g.lvl.PathG(gu.pos, door)) == 0 {
			continue
		}
		best, bd = gu, d
	}
	return best
}

func (g *Game) hkCancel(cool float64) {
	hk.phase, hk.who, hk.gu, hk.pr = 0, nil, nil, nil
	hk.cool = g.time + cool
}

func (g *Game) hkStep(dt float64) {
	p, gu, pr := hk.who, hk.gu, hk.pr
	if hkPotty(p) != pr || g.hkPolice() { // he came out himself (or the police came): nothing is forced, the guest goes in or leaves
		g.hkCancel(8)
		return
	}
	if gu == nil || gu.out() || (gu.state != gGoto && gu.state != gToilet) {
		g.hkCancel(8)
		return
	}
	hk.t += dt
	if hk.phase == 1 {
		if gu.state == gToilet {
			if !gu.wcInit { // he has just arrived: updateToilet looks at the door next frame
				return
			}
			if gu.queue != pr { // another toilet, or he got in: not our case
				g.hkCancel(8)
				return
			}
			hk.phase, hk.t = 2, 0
			hk.knock = hkKnockMin + hkDice().Float64()*(hkKnockMax-hkKnockMin)
			gu.wcWait = 99 // he waits at the door: no accident while he knocks
			gu.icon, gu.iconT = "¡TOC, TOC! ¡Abre!", 0.6
			g.say("Alguien llama a la puerta...")
			g.snd.Play("thud")
		} else if hk.t > hkWalkMax {
			g.hkCancel(8)
		}
		return
	}
	gu.wcWait = 99
	gu.dir = DirUp
	if gu.iconT <= 0 {
		gu.icon, gu.iconT = "¡TOC, TOC! ¡Abre!", 0.6
	}
	if int(hk.t*4) != int((hk.t-dt)*4) {
		pr.shake = g.time + 0.2
	}
	if hk.t >= hk.knock {
		g.hkExpel(p, gu, pr)
	}
}

// hkExpel: the guest pulls the player out of the toilet and takes his place.
func (g *Game) hkExpel(p *Player, gu *Guest, pr *Prop) {
	i := g.playerIndex(p)
	g.hideLeave(p)
	p.cooldown = 0
	p.msg, p.msgT = "¡Oye!", 1.2
	hk.dazeT[i] = hkDaze
	hk.hid[i], hk.thr[i] = 0, 0
	hk.busyPr, hk.busyUntil = pr, g.time+hkBusy
	hk.kicks++
	pr.shake = g.time + 0.4
	gu.wcWait = 7
	gu.icon, gu.iconT = "¡Mi turno!", 1.8
	g.say("¡Te han sacado del baño!")
	g.snd.Play("thud")
	g.hkCancel(hkCool)
}

// hkNow: -wcnow (debug, with -shot): a few frames after the start the player goes into a portable toilet at his feet, has
// "been there" for ages and the nearest guest comes to knock.
var hkNow bool

func (g *Game) hkDemo() {
	if !hkNow || g.tick != 20 || g.lvl == nil || g.p == nil {
		return
	}
	st := g.p.pos
	pr := &Prop{Name: "portapotty", K: propKinds["portapotty"], X: st.X + 6, Y: st.Y}
	pr.Foot = Rect{pr.X - 13, pr.Y, 26, 4}
	g.lvl.Props = append(g.lvl.Props, pr)
	g.cops, g.wanted, g.policeCalled = nil, 0, false
	g.hideEnter(g.p, pr)
	hk.hid[0], hk.thr[0] = hkMaxHide+1, hkMinHide
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.leader == nil && gu.partner == nil && gu.py == nil && gu.quirk == "" {
			gu.pos = g.lvl.NearestFree(Vec{st.X + 60, st.Y + 25})
			gu.state, gu.timer, gu.path = gIdle, 3, nil
			break
		}
	}
}
