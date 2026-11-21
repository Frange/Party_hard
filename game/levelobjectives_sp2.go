package game

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LEVEL OBJECTIVES, ESPECIAL CASINO-SKATE (v1.5.0): the helpers of the objectives of the CASINO (icon "casino") and
// the SKATE PARK (icon "skate"); their entries are in levelObjectives (levelobjectives.go, block "ESPECIAL
// CASINO-SKATE"). Everything below only acts while the objective of its level is armed (a campaign medal party): the
// random mode, the RETO DE HOY, the stealth mode and the editor are untouched.
//
// CASINO "Los 5 VIP antes que nadie": in the medal party there are ALWAYS five VIPs of the registry (vip.go, the ones
// the player has not got yet first), each one at a site of his own (a card table, a roulette, the bar, a couch, the
// slot machines / the dance floor; objCasSites), with no cordon and no carpet. The usual VIP zone (vipRoll) is not
// rolled in that party.
//   - The five VIPs are FIVE ORDINARY GUESTS of the party dressed as the VIP (his look from the registry and his name):
//     g.total does not move (they already counted) and the ceiling of 70 (cap.go) holds by construction. They stay
//     at their site (objCasTick walks them back whenever they are calm) and say their VIP lines now and then.
//   - Each VIP has 0-1 escort (own dice, objCasEscortP): a guard of the VIP staff look (vipGuardSpec) with
//     vip = vipEscort. Like all the VIP staff he does not count in g.total / aliveCount (he does not have to die),
//     but he watches like an ordinary guard (game.go: the guard sight also runs for vipEscort) and goes back to his
//     post after a chase.
//   - CHANGE (documented, decision of the owner): killing a VIP here is the kill of a guest: the police are called
//     only if somebody SEES it (witness, as always). The VIP zone's immediate call and the 2 stars (vipOnKill) do not
//     apply: with five VIPs the objective would be impossible. The bonus of the VIP, the "VIP ELIMINADO" line and his
//     album card (ELIMINADO) are given as in the zone.
//   - Counts: each VIP that is down, by anybody (the player, a killer, a trap...). Fails (red chip) when a kill of a
//     PLAYER (knife, poison, his traps: byPlayer || g.credit) of a guest that is not one of the five comes before the
//     fifth VIP is down. The guards, the escorts and the police are NOT "other guests" (decision: killing them never
//     breaks it). Each VIP down says "VIP n/5"; the chip reads "OBJ VIP n/5".
//
// SKATE PARK "Tumba 2 veces a Tecnoblade": the pig king (tecnocerdo_art.go) is ALWAYS at the medal party: his own
// dice of tcMaybeVisit are forced to 1 there (he takes the look of a famous guest already placed, so no guest is
// added), and if the party had no famous guest one plain guest takes his look (g.total does not move either).
//   - "Se levanta una vez": his first fall (any cause) leaves the usual body and blood (spawnBody), but he is not out of
//     the party: he still counts as alive for g.total / BAJAS (aliveCount counts him while he is down, objTecnoDown) so
//     the party can never be won before he is down for good and the kill target never counts him twice. objTcUpMin..
//     objTcUpMax seconds later (own dice) little gold stars twinkle over the body, the body rises (the fall played
//     backwards), a golden flash, and he stands up with full health saying a kind line (tcRiseLine). Then he walks
//     and dances like any guest. The second fall is a normal death (killGuest) and he never gets up again.
//   - The first fall is not a kill of the party (no countKill, no kills stat, no points: those come with the real
//     one), but a stab is still a crime (witness). Each fall by the player's hand counts for his PERSONAJES card
//     (charKill), so the "kill him 5 times" unlock gets 2 per medal party (decision recommended by the owner).
//   - Counts: each fall of the pig king by a PLAYER (byPlayer || g.credit); "TECNO n/2" each time, the chip reads
//     "OBJ TECNO n/2". Fails (red chip) when he is down for good (or gone) with fewer than 2 falls by the players.
// ---------------------------------------------------------------------------

const (
	objCasID    = "casino_vips"
	objTecnoID  = "skate_tecno"
	objCasN     = 5 // the VIPs of the casino
	objTecnoN   = 2 // the falls of the pig king
	objCasSpare = 3 // other kills of the players allowed before the five VIPs

	objCasEscortP = 0.6 // chance that a VIP of the casino has his escort
	objCasSpread  = 70.0
	objTcUpMin    = 3.0 // the pig king gets up this long after his first fall...
	objTcUpMax    = 4.0 // ... at most this long
	objTcRise     = 0.45
	vipEscort     = 4 // vipGuard.vip of the escort of a casino VIP (no zone; vip.go roles are 1..3)

	objCasOtherK = "casother" // CASINO: a kill of a player of a guest that is not one of the five, before the five
	objTecnoK    = "tecno"    // SKATE PARK: falls of the pig king by a player
)

// tcRiseLine: what the pig king says when he gets up (a kind line of our own, <= 48 bytes ES and EN).
var tcRiseLine = [2]string{"¡Los cerdos reales no se rinden!", "Royal pigs don't give up!"}

// objCasSites: the sites of the casino's VIPs, in order: the props that make each one (the first found wins).
var objCasSites = [][]string{
	{"pokertable", "vg_blackjack", "table", "clothtable", "seattable"}, // a card table (LAS VEGAS: its blackjack)
	{"roulette"},
	{"bar", "counter"},
	{"couch", "sofa", "seatpouf", "armchair"},
	{"slot", "dj"}, // the slot machines / the hall of the dance floor
}

var objSP2Seed int64 // tests: non-zero = deterministic dice of the casino and the pig king

// objTecnoDemo: captures only (PH_TECNODEMO=1 with -level N of the SKATE PARK and -shot): at 1 s the pig king falls
// next to the player (not by his hand) and gets up exactly objTcDemoUp s later.
var objTecnoDemo = os.Getenv("PH_TECNODEMO") == "1"

const objTcDemoUp = 3.5

// objCasVIP: one VIP of the casino.
type objCasVIP struct {
	gu    *Guest
	id    string
	spot  Vec
	esc   *Guard
	talkT float64
}

// objSP2State: what the casino and the skate park remember during the party (objRun.sp2).
type objSP2State struct {
	lvl  *Level
	rng  *rand.Rand
	vips []*objCasVIP
	said int
	// the pig king
	tc     *Guest
	down   bool    // fallen the first time, waiting to get up
	risen  bool    // he already got up once
	upAt   float64 // when he gets up
	body   *Body
	flashT float64 // the golden flash when he stands up
	sparkT float64
	lastT  float64 // g.time of the last tick
}

func init() {
	for k, v := range map[string]string{
		"VIP %d/5":                      "VIP %d/5",
		"TECNO %d/2":                    "TECNO %d/2",
		tcRiseLine[0]:                   tcRiseLine[1],
		"¡Tecnoblade se ha levantado!":  "Tecnoblade got back up!",
		"¡Cinco VIP juegan esta noche!": "Five VIPs are playing tonight!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// objSP2Party: will the party being loaded (def) be the medal party of that icon? (the zone is decided in loadLevel,
// before the objective is armed: the same rule as partyMedalOn, but on def)
func (g *Game) objSP2Party(def *LevelDef, icon string) bool {
	return def != nil && def.Icon == icon && g.levelIdx >= 0 && g.levelIdx < campaignN && g.dc == nil && !g.challenge &&
		!g.stealth && !g.fromEditor && medalLevel(icon)
}

// objTecnoForced: the pig king comes for sure (tcMaybeVisit, during loadLevel).
func (g *Game) objTecnoForced() bool {
	return g.lvl != nil && g.objSP2Party(g.lvl.Def, "skate")
}

// objSP2Begin: objBegin of these two objectives.
func (g *Game) objSP2Begin() {
	if g.obj == nil || g.lvl == nil || g.stealth || (g.obj.o.id != objCasID && g.obj.o.id != objTecnoID) {
		return
	}
	sd := objSP2Seed
	if sd == 0 {
		sd = time.Now().UnixNano() ^ 0x5b2
	}
	sp := &objSP2State{lvl: g.lvl, rng: rand.New(rand.NewSource(sd))}
	g.obj.sp2 = sp
	if g.obj.o.id == objCasID {
		g.objCasBegin(sp)
	} else {
		g.objTecnoBegin(sp)
	}
}

// objSP2: the state when it belongs to the level being played (nil otherwise).
func (g *Game) objSP2() *objSP2State {
	if g.obj == nil || g.obj.sp2 == nil || g.obj.sp2.lvl != g.lvl || g.lvl == nil {
		return nil
	}
	return g.obj.sp2
}

// objPlainGuest: an ordinary guest nobody else is using (no name, group, performer, VIP card, arsonist...).
func objPlainGuest(gu *Guest) bool {
	return gu != nil && !gu.out() && gu.perf == "" && gu.name == "" && !gu.keep && gu.py == nil && !gu.vipCard &&
		!gu.famousOK && gu.quirk == "" && gu.leader == nil && gu.inside == nil && gu.queue == nil && !gu.armed
}

// objPlainGuests: the guests that may take a VIP's or the pig king's look, in a shuffled order (own dice) by tiers:
// first the ones with no name at all (objPlainGuest), then the named people of the crowd that are not famous, then any
// other guest who is not a performer, the arsonist, an invitation carrier, the pig king or part of a group (a famous
// guest only when the party has nobody else: a crowd of only special people, e.g. a test store).
func (g *Game) objPlainGuests(r *rand.Rand) []*Guest {
	var tiers [3][]*Guest
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.py != nil || gu.vipCard || gu.name == tcName || gu.leader != nil || gu.inside != nil {
			continue
		}
		famous := gu.cs != nil && gu.cs.Spec != nil && g.isFamous(gu.cs.Spec.Name)
		switch {
		case objPlainGuest(gu):
			tiers[0] = append(tiers[0], gu)
		case !gu.keep && !famous && !gu.famousOK:
			tiers[1] = append(tiers[1], gu)
		case !gu.keep:
			tiers[2] = append(tiers[2], gu)
		}
	}
	var out []*Guest
	for _, t := range tiers {
		r.Shuffle(len(t), func(i, j int) { t[i], t[j] = t[j], t[i] })
		out = append(out, t...)
	}
	return out
}

// ---- CASINO ----

// objSpotOK: a guest can stand there and get there from the start.
func objSpotOK(l *Level, reach []bool, p Vec) bool {
	cx, cy := l.cellOf(p)
	if !l.cellFree(cx, cy) || l.SolidP(p.X, p.Y) || !reach[cy*l.cw+cx] {
		return false
	}
	for _, b := range l.bowls {
		if b.Grow(6).Has(p.X, p.Y) {
			return false
		}
	}
	for _, w := range l.Pools {
		if w.Grow(6).Has(p.X, p.Y) {
			return false
		}
	}
	return true
}

// objCasSpots: the five sites of the VIPs: next to the props of objCasSites (in front of them, reachable, apart from
// each other); a site the level lacks is any reachable free spot of the roam areas far from the others.
func (g *Game) objCasSpots(r *rand.Rand) []Vec {
	l := g.lvl
	l.initNav()
	reach := l.reachFrom(l.NearestFree(l.Def.Start))
	var out []Vec
	apart := func(p Vec) bool {
		if dist(p, l.Def.Start) < 90 {
			return false
		}
		for _, q := range out {
			if dist(p, q) < objCasSpread {
				return false
			}
		}
		return true
	}
	for _, names := range objCasSites {
		found := false
		for _, name := range names {
			var props []*Prop
			for _, pr := range l.Props {
				if pr.Name == name {
					props = append(props, pr)
				}
			}
			r.Shuffle(len(props), func(i, j int) { props[i], props[j] = props[j], props[i] })
			for _, pr := range props {
				f := pr.Foot
				for _, c := range []Vec{{f.X + f.W/2, f.Y + f.H + 12}, {f.X - 12, f.Y + f.H/2}, {f.X + f.W + 12, f.Y + f.H/2}, {f.X + f.W/2, f.Y - 10}} {
					p := l.NearestFree(c)
					if dist(p, c) < 16 && objSpotOK(l, reach, p) && apart(p) {
						out = append(out, p)
						found = true
						break
					}
				}
				if found {
					break
				}
			}
			if found {
				break
			}
		}
	}
	for tries := 0; len(out) < objCasN && tries < 400; tries++ { // the missing sites: anywhere reachable
		p := l.NearestFree(l.RandomRoam(r))
		if objSpotOK(l, reach, p) && (apart(p) || tries > 300) {
			out = append(out, p)
		}
	}
	return out
}

// objCasPick: n different VIPs of the registry, the ones the player has not got yet first.
func (g *Game) objCasPick(r *rand.Rand, n int) []string {
	var miss, got []string
	for _, d := range vipRegistry() {
		if vipGot(g.progress.Album, d.id) {
			got = append(got, d.id)
		} else {
			miss = append(miss, d.id)
		}
	}
	r.Shuffle(len(miss), func(i, j int) { miss[i], miss[j] = miss[j], miss[i] })
	r.Shuffle(len(got), func(i, j int) { got[i], got[j] = got[j], got[i] })
	out := append(miss, got...)
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// objKeepFallback: v1.9.0. The goal visitors (12 "keep" faces), the cast and the groups fill the capped party and can leave
// fewer than n plain guests (the goal would be impossible, as the vault's was): the earliest free "keep" guests of the
// cast (not performers, groups, carriers...) complete the pool up to n.
func (g *Game) objKeepFallback(pool []*Guest, n int) []*Guest {
	for _, gu := range g.guests {
		if len(pool) >= n {
			break
		}
		if gu.keep && !gu.out() && gu.perf == "" && gu.py == nil && !gu.vipCard && gu.name != tcName && gu.leader == nil &&
			gu.inside == nil && gu.queue == nil && !gu.armed {
			pool = append(pool, gu)
		}
	}
	return pool
}

// objCasBegin: five plain guests become the five VIPs at their sites; 0-1 escort each.
func (g *Game) objCasBegin(sp *objSP2State) {
	r := sp.rng
	spots := g.objCasSpots(r)
	ids := g.objCasPick(r, objCasN)
	pool := g.objPlainGuests(r)
	pool = g.objKeepFallback(pool, objCasN)
	l := g.lvl
	for i := 0; i < objCasN && i < len(spots) && i < len(ids) && i < len(pool); i++ {
		d := vipByID(ids[i])
		if d == nil {
			continue
		}
		gu := pool[i]
		spec := d.spec()
		gu.cs, gu.origCS = newCharSet(&spec), nil
		gu.name, gu.nick = d.es, ""
		gu.keep, gu.famousOK = true, true
		gu.pos, gu.dir, gu.path, gu.vel = spots[i], DirDown, nil, Vec{}
		gu.state, gu.timer, gu.partner, gu.tgt = gIdle, 1, nil, nil
		v := &objCasVIP{gu: gu, id: d.id, spot: spots[i], talkT: 3 + r.Float64()*6}
		if r.Float64() < objCasEscortP {
			side := 18.0
			if r.Intn(2) == 0 {
				side = -18
			}
			post := l.NearestFree(Vec{spots[i].X + side, spots[i].Y + 4})
			if dist(post, spots[i]) < 40 {
				es := vipGuardSpec(r, i)
				gd := &Guard{pos: post, dir: DirDown, cs: newCharSet(&es), route: []Vec{post}, state: gdWait, home: post, leash: 150, timer: 1}
				gd.vipGuard = vipGuard{vip: vipEscort, vipID: d.id, vipPost: post, vipFace: DirDown, vipHP: 1}
				g.guards = append(g.guards, gd)
				v.esc = gd
			}
		}
		sp.vips = append(sp.vips, v)
	}
	g.say("¡Cinco VIP juegan esta noche!")
}

// objCasVIPOf: the casino VIP that guest is (nil = an ordinary guest).
func (sp *objSP2State) objCasVIPOf(gu *Guest) *objCasVIP {
	for _, v := range sp.vips {
		if v.gu == gu {
			return v
		}
	}
	return nil
}

// objCasDown: the casino's VIPs that are down (by anybody).
func (g *Game) objCasDown() int {
	sp := g.objSP2()
	if sp == nil {
		return 0
	}
	n := 0
	for _, v := range sp.vips {
		if v.gu.out() {
			n++
		}
	}
	return n
}

// objCasCount: the five VIPs of this party (tests).
func (g *Game) objCasVIPs() []*objCasVIP {
	if sp := g.objSP2(); sp != nil {
		return sp.vips
	}
	return nil
}

// objCasTick: the VIPs stay at their site and talk now and then.
func (g *Game) objCasTick(sp *objSP2State, dt float64) {
	for _, v := range sp.vips {
		gu := v.gu
		if gu.out() || gu.state != gIdle {
			continue
		}
		gu.need = 0 // the VIPs have their own bathroom: never a run for the toilet
		if dist(gu.pos, v.spot) > 8 {
			gu.path = g.lvl.PathG(gu.pos, v.spot)
			gu.state, gu.next, gu.dur = gGoto, gIdle, 1.5
			continue
		}
		gu.timer = math.Max(gu.timer, 1) // never picks another activity while calm
		v.talkT -= dt
		if v.talkT <= 0 && gu.icon == "" {
			v.talkT = 6 + sp.rng.Float64()*6
			if d := vipByID(v.id); d != nil && len(d.lines) >= 2 {
				for _, p := range g.players() {
					if p != nil && !p.dead && dist(p.pos, gu.pos) < 150 {
						gu.icon, gu.iconT = d.lines[sp.rng.Intn(2)][0], 3
						break
					}
				}
			}
		}
	}
	if n := g.objCasDown(); n > sp.said {
		sp.said = n
		g.say(fmt.Sprintf(tr("VIP %d/5"), n))
	}
}

// ---- SKATE PARK ----

// objTecnoBegin: the pig king of the party (tcMaybeVisit forced him in); a plain guest takes his look if none came.
func (g *Game) objTecnoBegin(sp *objSP2State) {
	for _, gu := range g.guests {
		if !gu.out() && gu.name == tcName && gu.cs != nil && isReyCerdo(gu.cs.Spec) {
			sp.tc = gu
			break
		}
	}
	if sp.tc == nil {
		if pool := g.objKeepFallback(g.objPlainGuests(sp.rng), 1); len(pool) > 0 {
			gu := pool[0]
			spec := presetReyCerdo(nil)
			gu.cs, gu.origCS, gu.name, gu.nick = newCharSet(&spec), nil, nameFromSpec(&spec), ""
			sp.tc = gu
		}
	}
	if sp.tc != nil {
		sp.tc.keep = true // never trimmed or sent home by an event
	}
}

// objTecnoDown: the pig king lies on the floor waiting to get up (he still counts as alive: aliveCount).
func (g *Game) objTecnoDown(gu *Guest) bool {
	sp := g.objSP2()
	return sp != nil && sp.down && sp.tc == gu
}

// objTecnoGuest: the pig king of this party (tests).
func (g *Game) objTecnoGuest() *Guest {
	if sp := g.objSP2(); sp != nil {
		return sp.tc
	}
	return nil
}

// objTecnoBroken: he is down for good (or gone) and the players did not get their two falls.
func (g *Game) objTecnoBroken() bool {
	sp := g.objSP2()
	if sp == nil {
		return false
	}
	if sp.tc == nil {
		return true // armed but no pig king: it can never be met
	}
	return sp.tc.out() && !sp.down && g.objCount(objTecnoK) < objTecnoN
}

// objSP2Kill: killGuest is about to kill gu (byPlayer as killGuest gets it). True = it was the pig king's first
// fall and it is fully handled here: killGuest must stop.
func (g *Game) objSP2Kill(gu *Guest, byPlayer bool) bool {
	sp := g.objSP2()
	if sp == nil || gu == nil || gu.out() {
		return false
	}
	mine := byPlayer || g.credit
	if sp.tc != nil && gu == sp.tc {
		if mine {
			g.objBump(objTecnoK, 1)
			g.say(fmt.Sprintf(tr("TECNO %d/2"), minI(g.objCount(objTecnoK), objTecnoN)))
		}
		if !sp.risen && !sp.down {
			g.objTecnoFall(sp, gu, byPlayer)
			return true
		}
		return false
	}
	if len(sp.vips) == 0 {
		return false
	}
	if v := sp.objCasVIPOf(gu); v != nil {
		g.objCasVIPDown(v)
		return false
	}
	if mine && g.objCasDown() < objCasN {
		g.objBump(objCasOtherK, 1)
	}
	return false
}

// objCasVIPDown: a casino VIP is about to die: his bonus and his card, as in the VIP zone (no police here).
func (g *Game) objCasVIPDown(v *objCasVIP) {
	d := vipByID(v.id)
	if d == nil {
		return
	}
	vipEliminated[d.id] = true
	g.albumMark("vip:"+d.id, albumKilled)
	pay := d.bonus
	if pay <= 0 {
		pay = vipDefaultPay
	}
	g.award(v.gu.pos, pay, "VIP ELIMINADO")
	g.say("VIP ELIMINADO: " + d.es)
	g.stat("vips", 1)
}

// objTecnoFall: his first fall. The usual body and blood; he is not out of the party (aliveCount counts him).
func (g *Game) objTecnoFall(sp *objSP2State, gu *Guest, byPlayer bool) {
	g.killCause = kcNone
	gu.dead, gu.icon = true, ""
	gu.poison, gu.bitten, gu.gasT, gu.smogT, gu.lift = 0, 0, 0, 0, 0
	if byPlayer && gu.cs != nil && gu.cs.Spec != nil {
		g.charKill(gu.cs.Spec.Name) // each fall counts for his card (goalchars.go)
	}
	g.killByPlayer = byPlayer
	g.spawnBody(gu.pos, gu.cs, gu.dir)
	sp.body = g.bodies[len(g.bodies)-1]
	sp.body.label = guestLabel(gu)
	g.killByPlayer = false
	if gu.partner != nil && gu.partner.partner == gu {
		gu.partner.partner = nil
		if gu.partner.state == gChat || gu.partner.state == gKiss || gu.partner.state == gWaitP {
			gu.partner.state, gu.partner.timer = gIdle, 1
		}
	}
	gu.partner, gu.tgt, gu.path = nil, nil, nil
	sp.down, sp.upAt, sp.sparkT = true, g.time+objTcUpMin+sp.rng.Float64()*(objTcUpMax-objTcUpMin), 0
	if byPlayer {
		g.snd.Play("stab")
		g.witness() // a stab is a stab: whoever saw it reports it
	} else {
		g.snd.Play("thud")
	}
}

// objTecnoTick: the stars over his body, the rise and the getting up.
func (g *Game) objTecnoTick(sp *objSP2State, dt float64) {
	if sp.flashT > 0 {
		sp.flashT -= dt
	}
	if objTecnoDemo && !sp.risen && !sp.down && sp.tc != nil && !sp.tc.out() && g.time > 1 && g.p != nil {
		sp.tc.pos = g.lvl.NearestFree(Vec{g.p.pos.X + 34, g.p.pos.Y - 30})
		g.killGuest(sp.tc, false)
		sp.upAt = g.time + objTcDemoUp
	}
	if !sp.down || sp.tc == nil {
		return
	}
	b := sp.body
	inLevel := false
	for _, x := range g.bodies {
		if x == b {
			inLevel = true
			break
		}
	}
	at := sp.tc.pos
	if inLevel {
		at = b.pos
	}
	sp.sparkT -= dt
	if sp.sparkT <= 0 {
		sp.sparkT = 0.18
		g.objSparkle(sp, Vec{at.X, at.Y - 8}, 2, 26)
	}
	left := sp.upAt - g.time
	if inLevel && left > 0 && left < objTcRise && !b.carried && !b.bagged && !b.skeleton {
		b.fallT = objTcRise - left // the fall played backwards: he rises
	}
	if left <= 0 {
		g.objTecnoRise(sp)
	}
}

// objSparkle: little gold and white stars that float up (own dice: g.rng does not move).
func (g *Game) objSparkle(sp *objSP2State, at Vec, n int, speed float64) {
	cols := []uint32{0xffe070, 0xfff6c0, 0xffffff, 0xf0c030}
	for i := 0; i < n; i++ {
		a := sp.rng.Float64() * 2 * math.Pi
		s := speed * (0.4 + sp.rng.Float64()*0.6)
		l := 0.6 + sp.rng.Float64()*0.5
		p := Vec{at.X + (sp.rng.Float64()-0.5)*18, at.Y + (sp.rng.Float64()-0.5)*8}
		g.parts = append(g.parts, Particle{pos: p, vel: Vec{math.Cos(a) * s * 0.5, -math.Abs(math.Sin(a))*s - 10}, life: l, max: l,
			col: rgb(cols[sp.rng.Intn(len(cols))]), size: 2, grav: -12})
	}
}

// objTecnoRise: he stands up where his body is, with full health, and says his line.
func (g *Game) objTecnoRise(sp *objSP2State) {
	gu, b := sp.tc, sp.body
	pos := gu.pos
	for _, x := range g.bodies {
		if x != b {
			continue
		}
		pos = b.pos
		for _, pl := range g.players() {
			if pl != nil && pl.carrying == b {
				pl.carrying = nil
			}
		}
		for _, c := range g.cops {
			if c.target == b || c.carry == b {
				g.releaseCop(c)
			}
		}
		b.resv, b.claimed, b.carried = nil, nil, false
		g.removeBody(b)
		break
	}
	pos = g.lvl.NearestFree(g.lvl.outOfBowls(pos))
	gu.pos, gu.vel = pos, Vec{}
	gu.dead, gu.gone = false, false
	gu.state, gu.timer, gu.path, gu.next = gIdle, 1.2, nil, gIdle
	gu.poison, gu.bitten, gu.gasT, gu.smogT, gu.stabT = 0, 0, 0, 0, 0
	gu.sawKiller, gu.sawP, gu.warned = false, nil, false
	gu.icon, gu.iconT = tcRiseLine[0], 3.2
	gu.dir = DirDown
	sp.down, sp.risen, sp.body, sp.flashT = false, true, nil, 0.6
	g.objSparkle(sp, Vec{pos.X, pos.Y - 20}, 22, 60)
	g.snd.Play("spark")
	g.say("¡Tecnoblade se ha levantado!")
}

// objSP2Tick: every frame of the party (objTick).
func (g *Game) objSP2Tick() {
	sp := g.objSP2()
	if sp == nil {
		return
	}
	dt := clampF(g.time-sp.lastT, 0, 0.25) // objTick has no dt: the game time since the last tick
	sp.lastT = g.time
	g.objCasTick(sp, dt)
	g.objTecnoTick(sp, dt)
}

// drawObjSP2: a small gold crown over each VIP of the casino still alive; the stars and the flash of the pig king.
func (g *Game) drawObjSP2(dst *ebiten.Image) {
	sp := g.objSP2()
	if sp == nil || g.mode != ModePlay {
		return
	}
	gold, light, dark := rgb(0xf0c030), rgb(0xfff2a0), rgb(0x4a3408)
	bob := math.Round(math.Sin(g.time*3) * 1)
	for _, v := range sp.vips {
		if v.gu.out() {
			continue
		}
		x, y := math.Round(g.wx(v.gu.pos.X)), math.Round(g.wy(v.gu.pos.Y))-56+bob
		fillRect(dst, x-5, y-1, 11, 7, dark)
		fillRect(dst, x-4, y+2, 9, 3, gold)
		for _, dx := range []float64{-4, 0, 4} {
			fillRect(dst, x+dx, y, 1, 2, gold)
		}
		fillRect(dst, x-4, y+2, 9, 1, light)
	}
	if sp.tc == nil {
		return
	}
	star := func(x, y float64, c [3]uint32) {
		fillRect(dst, x-2, y, 5, 1, rgb(c[0]))
		fillRect(dst, x, y-2, 1, 5, rgb(c[0]))
		fillRect(dst, x, y, 1, 1, rgb(c[1]))
	}
	if sp.down {
		at := sp.tc.pos
		if sp.body != nil {
			at = sp.body.pos
		}
		cx, cy := math.Round(g.wx(at.X)), math.Round(g.wy(at.Y))
		for i := 0; i < 3; i++ {
			a := g.time*2 + float64(i)*2.1
			if int(g.time*6+float64(i))%3 == 0 {
				continue // twinkle
			}
			star(cx+math.Round(math.Cos(a)*12), cy-14+math.Round(math.Sin(a)*5), [3]uint32{0xffe070, 0xffffff, 0})
		}
	}
	if sp.flashT > 0 && !sp.tc.out() {
		cx, cy := math.Round(g.wx(sp.tc.pos.X)), math.Round(g.wy(sp.tc.pos.Y))-22
		r := math.Round((0.6 - sp.flashT) * 50)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			star(cx+math.Round(math.Cos(a)*r), cy+math.Round(math.Sin(a)*r*0.7), [3]uint32{0xffe070, 0xffffff, 0})
		}
	}
}
