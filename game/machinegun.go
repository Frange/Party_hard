package game

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// 1.9.212, SECRET: the METRALLETA. A soldier or a SWAT operator who dies by the player's hand (knife or trap; also the
// police staff of the COMISARÍA in those uniforms) drops one of every three times (own dice) a machine gun. The action
// key picks it up; for smgTime seconds it shoots by itself at the nearest person in sight, smgMaxShots people at most,
// and then it jams and breaks. The shots are ordinary kills (points, witnesses, statistics) but they never build a kill
// chain or a RACHA (countKill). Never in boss fights, the bonus parties, the maze, ROYALE, EL INFIERNO or the stealth
// mode. Debug: -metralleta 1 (one at the player's feet) / 2 (already in his hands).
// ---------------------------------------------------------------------------

const (
	smgChance   = 3     // 1 time in 3
	smgTime     = 3.0   // seconds it lasts in his hands
	smgMaxShots = 10    // people
	smgEvery    = 0.27  // seconds between two shots
	smgFirst    = 0.15  // ...and before the first one
	smgRange    = 160.0 // reach
	smgReach    = 22.0  // the action key picks it up from this close
	smgDropLife = 30.0  // seconds it stays on the floor
	smgTracerT  = 0.12
	smgBrokenT  = 1.6 // the "jammed" words over his head
)

const (
	smgDropSay  = "¡Se le ha caído una metralleta!"
	smgTakeSay  = "¡Metralleta! Dura 3 segundos"
	smgBrokeTxt = "¡Encasquillada!"
)

type smgDrop struct {
	pos  Vec
	born float64
}

type smgState struct {
	drops []smgDrop
	rng   *rand.Rand
}

// smgNowDebug: the -metralleta flag (1 = on the floor next to the player, 2 = in his hands).
var smgNowDebug int

func (g *Game) smgAllowed() bool {
	return g.lvl != nil && !g.stealth && !g.isHell() && !g.mazeOn() && g.royale == nil && !g.bonusOn() && !g.bossOn()
}

func smgUnit(kind int) bool { return kind == unitMilitary || kind == unitSWAT }

// smgMaybeDrop: a soldier or SWAT officer has just died at pos.
func (g *Game) smgMaybeDrop(pos Vec) {
	if !g.smgAllowed() || g.smgFiring { // the gun's own victims do not hand out more guns
		return
	}
	if g.smg.rng == nil {
		g.smg.rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	if g.smg.rng.Intn(smgChance) != 0 {
		return
	}
	g.smgDropAt(pos)
	g.say(smgDropSay)
}

func (g *Game) smgDropAt(pos Vec) {
	g.smg.drops = append(g.smg.drops, smgDrop{pos: g.lvl.NearestFree(pos), born: g.time})
	g.snd.Play("clac")
}

// smgPickup (interact): the action key next to a dropped gun. true = taken.
func (g *Game) smgPickup(p *Player) bool {
	if p == nil || p.dead || p.hidden || p.jail.held || p.carrying != nil || p.smgT > 0 || !g.smgAllowed() {
		return false
	}
	i := g.smgNearest(p)
	if i < 0 {
		return false
	}
	g.smg.drops = append(g.smg.drops[:i], g.smg.drops[i+1:]...)
	g.smgArm(p)
	return true
}

func (g *Game) smgArm(p *Player) {
	p.smgT, p.smgShots, p.smgCD, p.smgBroke, p.smgShotT = smgTime, 0, smgFirst, 0, 0
	p.danceT = 0
	g.say(smgTakeSay)
	g.snd.Play("clac")
}

func (g *Game) smgNearest(p *Player) int {
	best, bd := -1, smgReach
	for i, d := range g.smg.drops {
		if k := dist(p.pos, d.pos); k <= bd {
			best, bd = i, k
		}
	}
	return best
}

// smgTarget: the nearest person he can shoot (never the other player, never a boss's protected DJ).
func (g *Game) smgTarget(from Vec) (at Vec, hit func(), ok bool) {
	bd := smgRange
	see := func(q Vec) (float64, bool) {
		d := dist(from, q)
		return d, d < bd && g.lvl.LOS(from, q)
	}
	for _, gu := range g.guests {
		if gu.out() || g.pevAloft(gu) || (g.boss != nil && g.boss.dj == gu) {
			continue
		}
		if d, in := see(gu.pos); in {
			gu := gu
			bd, at, ok = d, gu.pos, true
			hit = func() {
				if gu.state == gZombie || gu.armed { // not a crime, as with the knife
					g.credit, g.noHeat, g.killCause = true, true, kcKnife
					g.killGuest(gu, false)
					g.credit, g.noHeat = false, false
					return
				}
				g.killGuest(gu, true)
			}
		}
	}
	for _, gd := range g.guards {
		if gd.dead {
			continue
		}
		if d, in := see(gd.pos); in {
			gd := gd
			bd, at, ok = d, gd.pos, true
			hit = func() { g.killGuard(gd) }
		}
	}
	if g.canKillCops() {
		for _, c := range g.cops {
			if d, in := see(c.pos); in {
				c := c
				bd, at, ok = d, c.pos, true
				hit = func() { g.stabCop(c) }
			}
		}
	}
	return at, hit, ok
}

// smgTick (updatePlayer, for the current player g.p): the clock of the gun in his hands and its shots.
func (g *Game) smgTick(p *Player, dt float64) {
	if p.smgBroke > 0 {
		p.smgBroke -= dt
	}
	if p.smgShotT > 0 {
		p.smgShotT -= dt
	}
	if p.smgT <= 0 {
		return
	}
	if p.dead || p.jail.held || !g.smgAllowed() { // it is lost, not broken
		p.smgT = 0
		return
	}
	p.smgT -= dt
	p.smgCD -= dt
	if p.smgCD <= 0 && !p.hidden && p.knockT <= 0 && p.stunT <= 0 && g.mode == ModePlay {
		if at, hit, ok := g.smgTarget(p.pos); ok {
			p.smgCD = smgEvery
			p.smgShots++
			p.smgAim, p.smgShotT = at, smgTracerT
			p.dir = faceTo(p.pos, at)
			p.stabT = 0
			g.snd.Play("spark")
			g.shake = math.Max(g.shake, 0.12)
			g.burst(Vec{p.pos.X, p.pos.Y - 12}, 2, 40, rgb(0xd8b040), 0.3, 1, 160) // casings
			g.smgFiring = true
			hit()
			g.smgFiring = false
		}
	}
	if p.smgT <= 0 || p.smgShots >= smgMaxShots {
		g.smgBreak(p)
	}
}

func (g *Game) smgBreak(p *Player) {
	p.smgT, p.smgBroke = 0, smgBrokenT
	g.snd.Play("clac")
	g.burst(Vec{p.pos.X, p.pos.Y - 14}, 14, 70, rgb(0x8890a0), 0.7, 2, 220) // pieces of metal
	g.burst(Vec{p.pos.X, p.pos.Y - 14}, 6, 30, rgb(0x505058), 0.8, 2, -40)  // a puff of smoke
}

// ---- drawing -----------------------------------------------------------------------------------------------------

// smgSprite: the gun, 18 x 9 px, its muzzle to the right (flip: to the left); x,y is its centre.
func smgSprite(dst *ebiten.Image, x, y float64, flip bool) {
	x, y = math.Round(x), math.Round(y)
	r := func(dx, dy, w, h float64, c uint32) {
		if flip {
			dx = -dx - w
		}
		fillRect(dst, x+dx, y+dy, w, h, rgb(c))
	}
	r(-10, -4, 20, 7, 0x101014) // outline
	r(-9, -3, 14, 4, 0x4a505c)  // body
	r(-9, -3, 14, 1, 0x9098a8)  // light edge
	r(5, -2, 6, 2, 0x787f8c)    // barrel
	r(-9, 1, 4, 4, 0x6a4a28)    // stock
	r(-2, 1, 4, 5, 0x2a2a30)    // magazine
	r(-1, 5, 3, 1, 0xd8b040)    // bullets
}

// smgSigns: the "take it" sign over a dropped gun next to a player (overhead.go).
func (g *Game) smgSigns(out []ovLabel) []ovLabel {
	if len(g.smg.drops) == 0 || !g.smgAllowed() {
		return out
	}
	for _, pl := range g.players() {
		if pl.dead || pl.hidden || pl.smgT > 0 || pl.carrying != nil {
			continue
		}
		if i := g.smgNearest(pl); i >= 0 {
			d := g.smg.drops[i]
			l := g.ovSign(ovKey{ovBoard, nil, &g.smg}, fmt.Sprintf(tr("%s: coger"), actionHintFor(actInteract, g.playerIndex(pl))), g.wx(d.pos.X), g.wy(d.pos.Y)-28)
			return append(out, l)
		}
	}
	return out
}

// drawMachineguns: the guns on the floor, the ones in the hands, the shots, the ammunition left and the jam.
func (g *Game) drawMachineguns(dst *ebiten.Image) {
	if g.lvl == nil || (g.mode != ModePlay && g.mode != ModeLose) {
		return
	}
	keep := g.smg.drops[:0]
	for _, d := range g.smg.drops {
		age := g.time - d.born
		if age > smgDropLife {
			continue
		}
		keep = append(keep, d)
		if age > smgDropLife-5 && int(age*6)%2 == 0 {
			continue // about to go: it blinks
		}
		x, y := g.wx(d.pos.X), g.wy(d.pos.Y)-4
		if g.as != nil && g.as.glow != nil {
			g.glowAt(dst, Vec{d.pos.X, d.pos.Y - 4}, 18, rgba(0xffd040, uint8(120+60*math.Sin(g.time*6))))
		}
		smgSprite(dst, x, y-math.Round(1+math.Sin(g.time*4)), false)
	}
	g.smg.drops = keep
	if l, ok := g.overPos(ovBoard, nil, &g.smg); ok { // the "take it" sign (overhead.go)
		g.skateBubbleAt(dst, l.txt, l.x, l.y, l.box.W-2, l.box.H-2, rgb(0xffffff))
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	for _, p := range g.players() {
		if p.dead || p.hidden {
			continue
		}
		px, feet := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
		lift := g.smgLift(p) // two players side by side: the second one's words and pips go higher
		if p.smgBroke > 0 {
			g.bigText(dst, smgBrokeTxt, clampUseTextX(px, g.textW(tr(smgBrokeTxt), 1)), math.Max(16, feet-46*sc-14-lift), rgb(0xff8040), rgb(0x20100a), 1)
		}
		if p.smgT <= 0 {
			continue
		}
		hand := Vec{px, feet - math.Round(14*sc)}
		flip := p.dir == DirLeft
		gx := hand.X + 8
		if flip {
			gx = hand.X - 8
		}
		smgSprite(dst, gx, hand.Y, flip)
		if p.smgShotT > 0 { // muzzle flash, tracer and the hit
			mx, my := gx+12, hand.Y-1
			if flip {
				mx = gx - 12
			}
			tx, ty := g.wx(p.smgAim.X), g.wy(p.smgAim.Y)-math.Round(14*sc)
			n := math.Max(1, math.Floor(math.Hypot(tx-mx, ty-my)/6))
			for i := 0.0; i <= n; i++ {
				k := i / n
				fillRect(dst, math.Round(mx+(tx-mx)*k)-1, math.Round(my+(ty-my)*k)-1, 3, 3, rgba(0xfff0a0, uint8(110+140*k)))
			}
			fillRect(dst, mx-4, my-2, 9, 5, rgb(0xffa020))
			fillRect(dst, mx-2, my-4, 5, 9, rgb(0xffd040))
			fillRect(dst, mx-2, my-2, 5, 5, rgb(0xffffff))
			fillRect(dst, math.Round(tx)-3, math.Round(ty)-3, 7, 7, rgb(0xff4020))
		}
		// ammunition left (ten pips) and the time left
		y := math.Max(16, feet-46*sc-8-lift)
		for i := 0; i < smgMaxShots; i++ {
			c := rgb(0xffd040)
			if i < p.smgShots {
				c = rgb(0x3a3a44)
			}
			fillRect(dst, px-20+float64(i)*4, y, 3, 6, c)
		}
		fillRect(dst, px-20, y+7, math.Round(39*clampF(p.smgT/smgTime, 0, 1)), 2, rgb(0xff5030))
	}
}

// smgLift: how much higher the second player's counter and words are drawn when they would cover the first one's.
func (g *Game) smgLift(p *Player) float64 {
	if p.idx != 1 || !g.is2P() {
		return 0
	}
	o := g.otherPlayer(p)
	if o == nil || o.dead || (o.smgT <= 0 && o.smgBroke <= 0) || math.Abs(o.pos.X-p.pos.X) > 100 || math.Abs(o.pos.Y-p.pos.Y) > 30 {
		return 0
	}
	return 18
}

// smgDebugStart (-metralleta): a moment after the start.
func (g *Game) smgDebugStart() {
	if smgNowDebug == 0 || g.time < 0.3 || g.time > 0.3+1.0/50 || g.p == nil || !g.smgAllowed() {
		return
	}
	if smgNowDebug >= 2 {
		g.smgArm(g.p)
		return
	}
	if len(g.smg.drops) == 0 {
		g.smgDropAt(Vec{g.p.pos.X + 14, g.p.pos.Y})
	}
}
