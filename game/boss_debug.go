package game

import (
	"os"
	"strconv"
	"strings"
)

// DEBUG of the DJ bosses (boss_core.go): the page JEFES of DEBUG launches a loose fight of every boss of the table (straight to
// the jump: the crowd is gone, the arena clean), the flags -boss ID and -bossdeaths N (see Murrey and the gentler boss without
// playing) and, for the screenshots, PH_BOSS_DEMO. Nothing is saved: the DEBUG snapshot and the frozen progress take care of it.
// The normal campaign does not need any of this: the boss of a live party starts by itself (bossDef.live).

// the labels of the page JEFES of DEBUG (Satan reuses the fight of hell: -hell 2 and -hellv2)
const (
	bossRowSatan   = "Jefe: Satán (Infierno)"
	bossRowSatanV2 = "Jefe: Satán mejorado (prueba)"
	bossRowPrefix  = "Jefe DJ: "
	bossRowPhase2  = " (fase 2)"
	bossRowNew     = " (ataques nuevos)"
)

// bossDebugPhase2: the pair of twins jumps to phase 2 at once (both on the floor, the second song).
func (g *Game) bossDebugPhase2() {
	if b := g.boss; b != nil && b.tw != nil {
		g.twinJumpPhase2()
	}
}

// bossDebugRows: the page JEFES: one row per boss of the table bossDefs (a new boss shows up here by itself), Satan and the
// improved Satan. Each launches the fight at once (no party to play before) and leaving it comes back to this list.
func (g *Game) bossDebugRows() []debugRow {
	noVal := func() string { return "" }
	var rows []debugRow
	for _, d := range bossDefs {
		id := d.id
		rows = append(rows, debugRow{bossRowPrefix + d.name, noVal, func() { g.bossDebugAct(id) }, dbgPgBoss})
		if d.twin { // the pair: straight to phase 2 (both on the floor)
			rows = append(rows, debugRow{bossRowPrefix + d.name + bossRowPhase2, noVal, func() { g.bossDebugAct(id); g.bossDebugPhase2() }, dbgPgBoss})
		}
		rows = append(rows, debugRow{bossRowPrefix + d.name + bossRowNew, noVal, func() {
			g.bossDebugAct(id)
			g.bossRun.onlyNew = true
		}, dbgPgBoss})
	}
	rows = append(rows,
		debugRow{bossRowSatan, noVal, func() { g.bossDebugSatan(false) }, dbgPgBoss},
		debugRow{bossRowSatanV2, noVal, func() { g.bossDebugSatan(true) }, dbgPgBoss})
	return rows
}

// bossDebugSatan: Satan stands up at once (the action 1 of hell_debug.go: everybody dies), the old one or the improved one.
func (g *Game) bossDebugSatan(v2 bool) {
	hellV2 = v2
	g.bossBack = true
	g.hellDebugAct(1)
}

// bossDebugReturn: back in the main menu after a fight launched from the page JEFES: the DEBUG list again.
func (g *Game) bossDebugReturn() {
	if !g.bossBack {
		return
	}
	if debugSnap == nil {
		g.bossBack = false
		return
	}
	if g.mode == ModeMenu {
		g.bossBack = false
		g.mode = ModeDebug
		g.dbg.page, g.dbgSel = dbgPgBoss, 0
	}
}

// bossStart starts the party of boss id in boss mode with the run at n deaths.
func (g *Game) bossStart(id string, n int) bool {
	d := bossDefByID(id)
	if d == nil || !g.bossBegin(id, n) {
		return false
	}
	g.startLevel(d.levelIdx())
	return true
}

// bossDebugAct: the DEBUG row of boss id.
func (g *Game) bossDebugAct(id string) {
	g.debugBegin()
	g.bossBack = true
	if g.bossStart(id, 0) {
		g.bossKillCrowd() // a loose fight: no party to play first, the DJ comes down at once
		if g.boss != nil {
			g.bossLeap()
		}
	}
}

// bossFlag: -boss ID [-bossdeaths N] (frozen progress, like every capture flag).
func (g *Game) bossFlag(id string, deaths int) {
	progressFrozen = true
	if !g.bossStart(id, deaths) {
		println("-boss: unknown boss " + id)
	}
}

// PH_BOSS_DEMO (debug, for the screenshots), a few frames after the party starts:
//
//	leap                 everybody but the DJ dies: he jumps out of the booth
//	fight[:P]            straight into the fight, phase P (0..2)
//	(the ids of the attacks are the order of the constants ba... in boss_core.go; DJ SUPERNOVA: the five last before baScream... see baMeteors)
//	wind:N[:P]           attack N (0 discs, 1 bass, 2 lasers, 3 dancers, 4 drop, 5 fan, 6 speakers, 7 turning laser, 8 scream) held at 75 % of its warning
//	act:N[:P]            attack N, going on
//	stun[:P]             dizzy
//	murrey               the card of Murrey (as on the 5th defeat)
//	tele                 the teleport: held while the mark shows where he will appear
//	shield               the shield of the reaction on, he stands (stun)
//	shove[:P]            the wave that pushes the player away, held
//	dead                 the boss kills player 1 and the fight restarts at once (what R does on the defeat screen)
//	hurt                 the boss' first blow on player 1 (knocked back, immune for 2 s)
var (
	bossDemoMode = os.Getenv("PH_BOSS_DEMO")
	bossDemoDone bool
)

func (g *Game) bossKillCrowd() {
	for _, gu := range g.guests {
		if !gu.out() && gu.perf != "dj" {
			gu.dead = true
		}
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
}

// bossDemoTick: called by updateBoss.
func (g *Game) bossDemoTick() {
	b := g.boss
	if bossDemoMode == "" || b == nil || g.time < 0.5 {
		return
	}
	parts := strings.Split(bossDemoMode, ":")
	num := func(i, def int) int {
		if len(parts) > i {
			if n, err := strconv.Atoi(parts[i]); err == nil {
				return n
			}
		}
		return def
	}
	hold := parts[0] == "wind" || parts[0] == "stun" || parts[0] == "tele" || parts[0] == "shove"
	if bossDemoDone {
		if hold && b.phase == bpFight {
			switch parts[0] {
			case "wind":
				b.stT = 0.75 * g.bossWarn(b.atk)
			case "tele":
				b.stT = 0.9
			case "shove":
				b.shoveT = bossShoveT / 2
			default:
				b.stT = 0
			}
		}
		return
	}
	bossDemoDone = true
	g.bossKillCrowd()
	toFight := func(ph int) {
		g.bossLeap()
		b.phase, b.t = bpFight, 0
		b.ph = clampI(ph, 0, len(b.def.phases)-1)
		b.hp = b.maxHP
		if b.ph > 0 {
			b.hp = b.cuts[b.ph-1]
		}
		b.st, b.stT, b.gap = bsMove, 0, 99
		b.pos = b.def.land
		g.bossBanner(b.def.phases[b.ph].name, "", 99)
	}
	switch parts[0] {
	case "twin2", "twinfall":
		toFight(0)
		b.banner, b.bannerT = "", 0
		if parts[0] == "twin2" {
			g.twinJumpPhase2()
			b.tw.rise = 0
			b.tw.pt.pos = Vec{b.pos.X + 150, b.pos.Y}
			b.tw.pt.st, b.tw.pt.gap = ptMove, 99
			b.gap = 99
		} else {
			b.tw.down = [2]bool{true, true}
			g.twinFall()
		}
	case "twinbooth":
		toFight(0)
		b.banner, b.bannerT = "", 0
		b.gap = 99
		b.tw.fxT = 0.1
	case "leap":
		g.bossLeap()
	case "fight":
		toFight(num(1, 0))
	case "wind", "act":
		toFight(num(2, 0))
		b.banner, b.bannerT = "", 0
		b.atk = bossAtk(clampI(num(1, 0), 0, int(baN)-1))
		b.st, b.stT = bsWind, 0
		g.bossWindBegin()
		if parts[0] == "act" {
			b.st, b.stT = bsAct, 0
			g.bossActBegin()
		}
	case "stun":
		toFight(num(1, 0))
		b.banner, b.bannerT = "", 0
		b.st, b.stT, b.stDur = bsStun, 0, 99
	case "murrey":
		g.bossRun.defeats = bossMurreyEvery
		g.bossRun.lastAtk = int(baDiscs)
		g.bossTauntRetry(func() {})
		g.taunt.dur = 60
	case "tele":
		toFight(num(1, 0))
		b.banner, b.bannerT = "", 0
		g.bossStartTele()
	case "shove":
		toFight(num(1, 0))
		b.banner, b.bannerT = "", 0
		b.gap = 99
		g.bossShove(b.pos)
		b.pushes = nil
		b.shoveT = bossShoveT / 2
	case "shield":
		toFight(num(1, 0))
		b.banner, b.bannerT = "", 0
		b.shieldT = 99
		b.gap = 99
	case "dead":
		toFight(0)
		b.banner, b.bannerT = "", 0
		g.bossHurt(g.p, b.pos, baDiscs)
		b.immT[0] = 0
		g.bossHurt(g.p, b.pos, baDiscs)
		g.bossRestartFight() // (what R does on the defeat screen)
	case "hurt":
		toFight(0)
		b.banner, b.bannerT = "", 0
		g.bossHurt(g.p, b.pos, baDiscs)
	}
}
