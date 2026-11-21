package game

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The TWO VIPS of the vault of the BANCO (bank.go) and its medal objective "Elimina a los 2 VIP de la caja fuerte"
// (levelobjectives.go, key "neon", id bankObjID).
//   - In EVERY party of the bank (any mode, not the editor) two ordinary guests of the party are dressed as two VIPs of
//     the registry (vip.go: the ones the player has not got yet first) and stand at the two spots of the vault
//     (bankVIPSpots). They are guests: g.total does not move and the ceiling of 70 (cap.go) holds by construction. The
//     usual VIP zone (vipRoll) is not rolled in the bank. The security guards around the vault are the level's own
//     guards (bankRoutes); the VIPs have no escort of their own.
//   - Like the casino's, killing a VIP is the kill of a guest: the police are called only if somebody SEES it
//     (witness, as always). His bonus, the "VIP ELIMINADO" line and his album card are given as in the VIP zone.
//   - Counts: each VIP that is down, by anybody. DECISION (documented): the objective is met by WINNING the party with
//     both VIPs down; it never fails by itself (the vault is a closed place and the VIPs cannot leave it): being
//     arrested or seen does not break it. The chip reads "OBJ VIP n/2".
// ---------------------------------------------------------------------------

const (
	bankObjID = "bank_vips"
	bankVIPN  = 2
)

type bankVIP struct {
	gu    *Guest
	id    string
	spot  Vec
	talkT float64
}

type bankState struct {
	lvl  *Level
	rng  *rand.Rand
	vips []*bankVIP
	said int
	last float64
}

var (
	bankSt   *bankState
	bankSeed int64 // tests: non-zero = deterministic dice
)

func init() {
	if _, ok := langDataEN["VIP %d/2"]; !ok {
		langDataEN["VIP %d/2"] = "VIP %d/2"
	}
}

// bankState: the state when it belongs to the level being played.
func (g *Game) bankState() *bankState {
	if bankSt == nil || g.lvl == nil || bankSt.lvl != g.lvl {
		return nil
	}
	return bankSt
}

// bankBegin: loadLevel (game.go) asks it once the guests exist: two plain guests become the two VIPs of the vault.
func (g *Game) bankBegin(def *LevelDef) {
	bankSt = nil
	if !bankLevel(def) || g.fromEditor || g.lvl == nil || g.stealth || g.dc != nil { // (the RETO DE HOY brings its own VIP zone)
		return
	}
	sd := bankSeed
	if sd == 0 {
		sd = time.Now().UnixNano() ^ 0x7b4a
	}
	r := rand.New(rand.NewSource(sd))
	st := &bankState{lvl: g.lvl, rng: r}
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
	ids := append(miss, got...)
	pool := g.objPlainGuests(r)
	if len(pool) < bankVIPN {
		// v1.8.2: the goal visitors (8-12 "keep" faces) plus the cast fill the capped party, so no plain guest was left and
		// the vault had no VIPs: the earliest free "keep" guests (the cast, never the visitors added last) take the place.
		for _, gu := range g.guests {
			if len(pool) >= bankVIPN {
				break
			}
			if gu.keep && !gu.out() && gu.perf == "" && gu.py == nil && !gu.vipCard && gu.name != tcName && gu.leader == nil && gu.inside == nil {
				pool = append(pool, gu)
			}
		}
	}
	for i := 0; i < bankVIPN && i < len(ids) && i < len(pool); i++ {
		d := vipByID(ids[i])
		if d == nil {
			continue
		}
		gu := pool[i]
		spec := d.spec()
		gu.cs, gu.origCS = newCharSet(&spec), nil
		gu.name, gu.nick = d.es, ""
		gu.keep, gu.famousOK = true, true
		gu.pos, gu.dir, gu.path, gu.vel = bankVIPSpots[i], DirDown, nil, Vec{}
		gu.state, gu.timer, gu.partner, gu.tgt = gIdle, 1, nil, nil
		st.vips = append(st.vips, &bankVIP{gu: gu, id: d.id, spot: bankVIPSpots[i], talkT: 3 + r.Float64()*6})
	}
	bankSt = st
}

// bankVIPs: the VIPs of this party (tests).
func (g *Game) bankVIPs() []*bankVIP {
	if st := g.bankState(); st != nil {
		return st.vips
	}
	return nil
}

// bankDown: the VIPs of the vault that are down (by anybody).
func (g *Game) bankDown() int {
	n := 0
	for _, v := range g.bankVIPs() {
		if v.gu.out() {
			n++
		}
	}
	return n
}

// bankKill: killGuest (game.go) is about to kill gu: if it is a VIP of the vault, his bonus and his card. Only a kill
// of the player (his hands, poison, traps: mine) pays: a car, a train or a killer is never the player's (v1.6.1, runover.go);
// the medal still counts the VIPs down by anybody (bankDown).
func (g *Game) bankKill(gu *Guest, mine bool) {
	st := g.bankState()
	if st == nil || gu == nil || gu.out() || !mine {
		return
	}
	for _, v := range st.vips {
		if v.gu != gu {
			continue
		}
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
		g.award(gu.pos, pay, "VIP ELIMINADO")
		g.say("VIP ELIMINADO: " + d.es)
		g.stat("vips", 1)
		return
	}
}

// bankTick: every frame of the party (game.go, next to the arches): the VIPs stay at their spot and talk now and then.
func (g *Game) bankTick() {
	st := g.bankState()
	if st == nil || g.mode != ModePlay {
		return
	}
	dt := clampF(g.time-st.last, 0, 0.25)
	st.last = g.time
	for _, v := range st.vips {
		gu := v.gu
		if gu.out() || gu.state != gIdle {
			continue
		}
		gu.need = 0 // the VIPs have their own bathroom
		if dist(gu.pos, v.spot) > 8 {
			gu.path = g.lvl.PathG(gu.pos, v.spot)
			gu.state, gu.next, gu.dur = gGoto, gIdle, 1.5
			continue
		}
		gu.timer = math.Max(gu.timer, 1)
		v.talkT -= dt
		if v.talkT <= 0 && gu.icon == "" {
			v.talkT = 6 + st.rng.Float64()*6
			if d := vipByID(v.id); d != nil && len(d.lines) >= 2 {
				for _, p := range g.players() {
					if p != nil && !p.dead && dist(p.pos, gu.pos) < 150 {
						gu.icon, gu.iconT = d.lines[st.rng.Intn(2)][0], 3
						break
					}
				}
			}
		}
	}
	if n := g.bankDown(); n > st.said {
		st.said = n
		g.say(fmt.Sprintf(tr("VIP %d/2"), n))
	}
}

// drawBank: a small gold crown over each VIP of the vault still alive (draw.go, next to the casino's).
func (g *Game) drawBank(dst *ebiten.Image) {
	g.drawBankClock(dst) // the hands of the clock of the facade, at the real time (bank_clock.go)
	if g.mode != ModePlay {
		return
	}
	gold, light, dark := rgb(0xf0c030), rgb(0xfff2a0), rgb(0x4a3408)
	bob := math.Round(math.Sin(g.time*3) * 1)
	for _, v := range g.bankVIPs() {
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
}
