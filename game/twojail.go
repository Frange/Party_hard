package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The police with two players: personal cuffs, custody and the prison break.
//
// The criminality level of the party (g.wanted, the stars) is ONE for the whole party, but the
// cuffs are personal: a player is a suspect (p.jail.sus) when a witness or an officer saw HIM
// kill (or saw him carrying a body). Rules asked by the user:
//
//   - the police are called: the cuffs go to the one they saw; if they see the other one too (kills
//     in front of somebody, a body on his shoulder), both are suspects.
//   - a special killer, or an armed guest, seen killing clears BOTH of them; whoever kills again
//     and is seen is the only suspect again (suspect.go).
//   - an officer who catches a suspect does not kill him: with the other player free he is held
//     at the police vehicle (jailPlayer). He can NOT get out by himself (2026-11-18, the owner).
//   - the partner goes to him and presses E once next to him without any officer seeing it: he hands
//     him the picks (handPicks) and a 20 s timer shows over the prisoner (jailBreakT). The partner may
//     leave: the timer does not need him near. When it ends the chains break (escapeJail): the prisoner
//     escapes in a prisoner suit, dragging a ball and chain: 70 % of his speed, and it is his LAST LIFE:
//     if he is caught again the officer SHOOTS him (he dies and the yellow booth cannot bring him
//     back, p.jail.lastLife / reviveBlocked "disparado").
//   - if the free player dies while the other is held the party is lost (a hurt one that can be revived has 60 s,
//     case H). If he is CAUGHT while the other is held (v1.9.212, the owner) BOTH are in custody, each at his own
//     place (jailSpot), and the party is lost at once: no emergency picks, the picks he had do not save anybody.
//
// With one player none of this runs: a catch ends the party as always.
// ---------------------------------------------------------------------------

const (
	jailBreakT   = 20.0 // seconds the chains take to break once the partner handed him the picks
	jailRescueT  = 5.0  // seconds of E next to him to hand him the picks
	jailReach    = 30.0 // how close the partner must be
	convictSpeed = 0.7  // speed of the one who escaped, with the ball and chain
	chainLen     = 13.0 // pixels between his ankle and the ball
)

// jailHold: somebody is in custody, so the officers stay on the scene (mayLeave).
var jailHold bool

// jailState is what a player carries for the police rules (two players only).
type jailState struct {
	sus      bool    // the police are after him: his cuffs mark shows
	killT    float64 // when he last killed (the suspect if nobody saw it)
	held     bool    // in custody, at the police vehicle
	picks    bool    // the partner handed him the picks: the chains break in jailBreakT seconds
	t        float64 // seconds since the picks were handed over (0 without them)
	pos      Vec     // where he is held
	free     float64 // progress of the handing of the picks by his partner, 0..jailRescueT
	lastLife bool    // he escaped: no more chances
	ball     Vec     // where the ball of the chain lies
	holeT    float64 // seconds the broken bars stay where he escaped
	holePos  Vec
}

// speedMul: the one who escaped drags a ball and chain.
func (p *Player) speedMul() float64 {
	if p.jail.lastLife {
		return convictSpeed
	}
	return 1
}

// ---- who is a suspect ---------------------------------------------------------------------

// isSuspectP: the police are after this player (his cuffs show).
func (g *Game) isSuspectP(p *Player) bool {
	if p == nil || p.dead || p.jail.held || g.wanted <= 0 || g.playerCleared() {
		return false
	}
	if !g.is2P() {
		return true
	}
	return p.jail.sus
}

// markSuspect: the police are after p (two players).
func (g *Game) markSuspect(p *Player) {
	if g.is2P() && p != nil && !p.dead && !p.jail.held && !g.playerCleared() {
		p.jail.sus = true
		p.disguised = false // seen again: the old disguise no longer covers him (the next one must work)
	}
}

// clearSuspects takes the cuffs off both players.
func (g *Game) clearSuspects() {
	for _, pl := range g.players() {
		pl.jail.sus = false
	}
}

// anySuspect: some living free player is a suspect.
func (g *Game) anySuspect() bool {
	for _, pl := range g.players() {
		if !pl.dead && !pl.jail.held && pl.jail.sus {
			return true
		}
	}
	return false
}

// ensureSuspect: the police were called and want somebody but nobody saw the kill: it is the
// last one who killed.
func (g *Game) ensureSuspect() {
	if !g.is2P() || g.anySuspect() {
		return
	}
	var best *Player
	for _, pl := range g.players() {
		if pl.dead || pl.jail.held || pl.jail.killT <= 0 { // somebody who never killed is no suspect (v1.8.0: J1 died with his own trap and J2 got the cuffs)
			continue
		}
		if best == nil || pl.jail.killT > best.jail.killT {
			best = pl
		}
	}
	if best != nil {
		best.jail.sus = true
	}
}

// shakeOffPolice: p loses the trail (a wardrobe, a disguise). The other one, if he is a suspect,
// keeps the police on the scene.
func (g *Game) shakeOffPolice(p *Player) {
	if !g.is2P() {
		g.wanted, g.seenNow = 0, false
		return
	}
	p.jail.sus = false
	if !g.anySuspect() {
		g.wanted, g.seenNow = 0, false
	}
}

// copInterest: does this officer care about p? (one player: as always)
func (g *Game) copInterest(p *Player) bool {
	if p.carrying != nil {
		return !p.jail.held
	}
	if g.blameGraceOn() {
		return false // busy with a passer-by they took for the suspect (wrongsuspect.go)
	}
	if !g.is2P() {
		return g.wanted > 0
	}
	return g.isSuspectP(p)
}

// copTarget is the player an officer thinks about: with one player always him; with two, the nearest
// suspect (preferring the ones in plain sight), or the nearest free one when nobody is wanted.
func (g *Game) copTarget(c *Cop) *Player {
	if !g.is2P() {
		return g.p
	}
	rng, dot := copRange, copDot
	if c.state == cChase {
		rng, dot = 150, -0.3
	}
	var best, any *Player
	bd, ad := 1e18, 1e18
	for _, pl := range g.players() {
		if pl.dead || pl.jail.held {
			continue
		}
		d := dist(c.pos, pl.pos)
		if d < ad {
			any, ad = pl, d
		}
		if !g.copInterest(pl) {
			continue
		}
		if !pl.hidden && g.sees(c.pos, c.dir, pl.pos, rng, dot) {
			d -= 1000
		}
		if d < bd {
			best, bd = pl, d
		}
	}
	switch {
	case best != nil:
		return best
	case any != nil:
		return any
	}
	return g.p
}

// ---- the catch -----------------------------------------------------------------------------

// copCatch: an officer reached the player he was chasing.
func (g *Game) copCatch(c *Cop, p *Player) {
	if g.bazGraced(p) { // the 2 s of escape after the bazooka (bazooka.go)
		return
	}
	if !g.is2P() {
		g.die("¡La policía te ha atrapado!")
		return
	}
	o := g.otherPlayer(p)
	if p.jail.lastLife && o != nil && !o.dead && !o.jail.held {
		// he already escaped once: the officer SHOOTS him; he stays dead, the yellow booth cannot bring him back
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.3)
		g.burst(Vec{p.pos.X, p.pos.Y - 16}, 14, 80, rgb(0xfff4a0), 0.4, 2, 20)
		g.withPlayer(p, func() { g.die("¡La policía te ha disparado!") })
		return
	}
	if o != nil && !o.dead && o.jail.held {
		// v1.9.212: both in custody = the party is over (also two catches in the same frame)
		if g.safeFrom(p) {
			return
		}
		g.jailPlayer(c, p)
		g.lose("¡Os han detenido a los dos!")
		return
	}
	if p.jail.lastLife || o == nil || o.dead {
		// no second chance, or nobody left outside to free him: out
		g.withPlayer(p, func() { g.die("¡La policía te ha atrapado!") })
		return
	}
	g.jailPlayer(c, p)
}

// jailPlayer puts p in custody at the vehicle of the officer who caught him (c may be nil).
func (g *Game) jailPlayer(c *Cop, p *Player) {
	at := p.pos
	if c != nil {
		at = g.vehDoor(c)
	}
	p.jail.held, p.jail.t, p.jail.free, p.jail.picks = true, 0, 0, false
	p.jail.sus = false
	p.jail.pos = g.jailSpot(p, g.lvl.NearestFree(at))
	p.pos = p.jail.pos
	p.dir = DirDown
	p.cs = g.prisonerCS(p) // the prisoner suit from the very moment of the arrest (v1.8.0)
	p.moving, p.danceT, p.knockT, p.hidden = false, 0, 0, false
	if p.carrying != nil {
		p.carrying.carried = false
		p.carrying.pos = p.pos
		p.carrying = nil
	}
	jailHold = true // before copNext: with the custody flag still off he went straight back to his car (copMayLeave)
	if c != nil {
		g.releaseCop(c)
		g.copNext(c)
	}
	p.msg, p.msgT = jailCries[g.rng.Intn(len(jailCries))], 2.2
	g.snd.Play("thud")
	g.snd.Play("alert")
	g.shake = math.Max(g.shake, 0.15)
	if o := g.otherPlayer(p); o != nil && !o.jail.held {
		g.say(g.playerName(p) + " detenido: ¡que " + g.playerName(o) + " lo saque (" + actionHintFor(actInteract, g.playerIndex(o)) + ")!") // template "{a} detenido: ¡que {b} lo saque ({k})!"
	}
	g.sayNews("jail_held", map[string]string{"victim": g.playerName(p)})
	jailHold = true
}

// jailApart: two prisoners are never held closer than this.
const jailApart = 120.0

// jailSpot: where p is held: at, unless the partner is held near it; then the free spot farthest in the first ring
// of candidates that keeps jailApart from him.
func (g *Game) jailSpot(p *Player, at Vec) Vec {
	o := g.otherPlayer(p)
	if o == nil || !o.jail.held || dist(at, o.jail.pos) >= jailApart {
		return at
	}
	best := at
	for _, r := range []float64{jailApart, jailApart * 1.5, jailApart * 2.5} {
		for _, d := range []Vec{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			q := g.lvl.NearestFree(Vec{o.jail.pos.X + d.X*r, o.jail.pos.Y + d.Y*r})
			if q.X < 40 || q.X > screenW-40 || q.Y < 90 || q.Y > screenH-30 {
				continue
			}
			if dist(q, o.jail.pos) >= jailApart {
				return q
			}
			if dist(q, o.jail.pos) > dist(best, o.jail.pos) {
				best = q
			}
		}
	}
	return best
}

var jailCries = []string{"¡SOY INOCENTE!", "¡FUE EL MAYORDOMO!", "¡QUIERO MI LLAMADA!", "¡ESTO ES UN MALENTENDIDO!", "¡ME HAN PLANTADO UN CUCHILLO!"}

// ---- every frame -------------------------------------------------------------------------------

// updateJail runs the custody timers, the rescue and the prison break.
func (g *Game) updateJail(dt float64) {
	if !g.is2P() || g.mode == ModeLose {
		jailHold = false
		return
	}
	g.debugJailStep()
	hold := false
	for _, p := range g.players() {
		if p.jail.holeT > 0 {
			p.jail.holeT -= dt
		}
		if p.dead {
			continue
		}
		if p.jail.held {
			g.jailTick(p, dt)
			hold = hold || p.jail.held // he may have escaped just now
		}
		if p.jail.lastLife && !p.jail.held {
			g.updateBall(p, dt)
		}
	}
	jailHold = hold
}

func (g *Game) jailTick(p *Player, dt float64) {
	p.moving = false
	o := g.otherPlayer(p)
	pressing := false
	if o != nil && !o.dead && !o.jail.held && !o.hidden {
		g.asPlayer(o.idx, func() { pressing = actInteract.just() }) // one press is enough (v1.8.0)
	}
	if !p.jail.picks { // without the picks he cannot get out by himself: he waits for the partner
		g.jailRescue(p, o, pressing, dt)
		return
	}
	if p.jail.t += dt; p.jail.t >= jailBreakT {
		g.escapeJail(p)
	}
}

// jailRescue: the partner presses E once next to the prisoner, unseen by the officers, and hands him the picks.
func (g *Game) jailRescue(p, o *Player, pressing bool, dt float64) {
	if o == nil || o.dead || o.jail.held {
		p.jail.free = math.Max(0, p.jail.free-dt)
		return
	}
	near := dist(o.pos, p.jail.pos) < jailReach
	seen := g.copSeesAt(o.pos)
	switch {
	case pressing && near && !seen: // ONE press of E hands over the picks: no holding (v1.8.0)
		g.handPicks(p, o)
	case pressing && near && seen:
		if o.msgT <= 0 {
			o.msg, o.msgT = "¡NOS VEN!", 1.0
		}
	case p.jail.free > 0:
		p.jail.free = math.Max(0, p.jail.free-dt*0.5)
	}
}

// handPicks: the partner passed the picks to the prisoner; from now on the chains break by themselves in
// jailBreakT seconds, whether the partner stays or leaves.
func (g *Game) handPicks(p, o *Player) {
	p.jail.picks, p.jail.t, p.jail.free = true, 0, 0
	p.msg, p.msgT = "¡GANZÚAS!", 1.8
	if o != nil {
		o.msg, o.msgT = "Aguanta 20 s", 1.8
	}
	g.burst(Vec{p.jail.pos.X, p.jail.pos.Y - 18}, 12, 60, rgb(0xf8e040), 0.5, 2, 30)
	g.snd.Play("win")
	g.say(g.playerName(p) + " tiene las ganzúas: las cadenas ceden en 20 s") // template "{a} tiene las ganzúas: las cadenas ceden en 20 s"
}

// escapeJail: the 20 s of the picks are over: the chains break, prison break in a striped suit and with a
// ball and chain, slower, on his last life. It counts as one escape helped (trophy "Cómplice", stat "jail_helps").
func (g *Game) escapeJail(p *Player) {
	p.jail.held, p.jail.free, p.jail.t, p.jail.picks = false, 0, 0, false
	g.stat("jail_helps", 1)
	p.jail.lastLife = true
	p.cs = g.prisonerCS(p)
	p.pos = g.lvl.NearestFree(Vec{p.jail.pos.X - 12, p.jail.pos.Y + 8})
	p.jail.ball = p.pos
	p.jail.holeT, p.jail.holePos = 9, p.jail.pos
	p.knockT, p.immT = 0, 2
	p.msg, p.msgT = jailBreakCries[g.rng.Intn(len(jailBreakCries))], 2.6
	// the police go after him again if they are still around
	if g.lawActive() {
		g.wanted = math.Max(g.wanted, 30)
		p.jail.sus = true
	}
	g.burst(Vec{p.jail.pos.X, p.jail.pos.Y - 12}, 26, 100, rgb(0xc8c0b0), 0.8, 2, 120)
	g.burst(Vec{p.pos.X, p.pos.Y - 18}, 16, 80, rgb(0xf0e060), 0.5, 2, 40)
	g.snd.Play("siren")
	g.snd.Play("thud")
	g.shake = math.Max(g.shake, 0.3)
	g.say("¡FUGA! " + g.playerName(p) + " se escapa con bola y todo (última vida)")
	g.sayNews("jail_break", map[string]string{"victim": g.playerName(p)})
	jailHold = false
}

var jailBreakCries = []string{"¡LIBRE POR FIN!", "¡ADIÓS, FUNCIONARIOS!", "¡CORRO COMO PUEDO!", "¡ESTA BOLA PESA!", "¡YO NO ESTUVE AQUÍ!"}

// updateBall: the ball follows him at a chain's length and drags silently.
func (g *Game) updateBall(p *Player, dt float64) {
	d := dist(p.jail.ball, p.pos)
	if d > chainLen {
		k := (d - chainLen) / d
		p.jail.ball.X += (p.pos.X - p.jail.ball.X) * k
		p.jail.ball.Y += (p.pos.Y - p.jail.ball.Y) * k
		// no sound: the clink of the chain was a loop that annoyed everybody (v1.8.0)
	}
}

// prisonerCS: the player's own build, in black and white stripes: player 1 white and black, player 2 the opposite
// (black and white), from the moment the police catch him until the end of the party.
func (g *Game) prisonerCS(p *Player) *CharSet {
	return g.shopCS("convict"+itoa(p.idx)+":"+g.equipSigOf(p.idx), func() *CharSpec {
		sp := g.playerSpecFor(p.idx, "", "")
		light, dark := hx(0xf4f4f6), hx(0x16161c)
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pattern = TopLong, light, dark, 2
		sp.Pants = hx(0xe6e6ea)
		if p.idx == 1 {
			sp.Shirt, sp.Shirt2, sp.Pants = dark, light, hx(0x24242c)
		}
		sp.Hat, sp.Cape.A, sp.Susp.A, sp.Mask.A = HatNone, 0, 0, 0
		sp.noOverride = true
		return sp
	})
}

// ---- drawing -----------------------------------------------------------------------------------

// drawSuspectCuffs: the cuffs mark over every suspect.
func (g *Game) drawSuspectCuffs(dst *ebiten.Image) {
	if g.mode != ModePlay || g.otherCuffed() {
		return
	}
	for _, p := range g.players() {
		if g.isSuspectP(p) && !p.hidden && !p.dead {
			g.drawCuffs(dst, p.pos)
		}
	}
}

// jailItems adds the prisoners (sitting by the police vehicle) and the broken bars to the scene.
func (g *Game) jailItems(dst *ebiten.Image, items []drawItem) []drawItem {
	if !g.is2P() || (g.mode != ModePlay && g.mode != ModeLose) {
		return items
	}
	for _, p := range g.players() {
		p := p
		if p.jail.held {
			items = append(items, drawItem{p.jail.pos.Y + 0.1, func() { g.drawPrisoner(dst, p) }})
		}
		if p.jail.holeT > 0 {
			items = append(items, drawItem{p.jail.holePos.Y - 6, func() { g.drawBrokenBars(dst, p) }})
		}
	}
	return items
}

// drawPrisoner: cuffed by the police vehicle, with the time left and the rescue bar over his head.
func (g *Game) drawPrisoner(dst *ebiten.Image, p *Player) {
	g.withPlayer(p, func() {
		c := ringColor(p)
		col := color.RGBA{c[0], c[1], c[2], 255}
		x, y := math.Round(g.wx(p.jail.pos.X)), math.Round(g.wy(p.jail.pos.Y))
		// the cell: a ring of the police colours under his feet and two bars at his sides
		for a := 0.0; a < 2*math.Pi; a += 0.25 {
			fillRect(dst, math.Round(x+math.Cos(a)*12), math.Round(y-1+math.Sin(a)*5), 1, 1, color.RGBA{230, 60, 60, 230})
		}
		g.hudPlayerDraw(func() { g.drawActor(dst, p.cs, AnimIdle, g.time*2, p.jail.pos, DirDown, 0, false) })
		g.drawCuffs(dst, p.jail.pos)
		for _, bx := range []float64{-9, 9} {
			fillRect(dst, x+bx, y-26, 1, 24, color.RGBA{150, 156, 170, 230})
		}
		// the 20 s of the picks: a clock in a box and a bar that fills as the chains give way
		w := 26.0
		if p.jail.picks {
			fillRect(dst, x-w/2, y-68, w, 3, rgb(0x2a2a3a)) // over the name tag, the message and the stamina bar
			fillRect(dst, x-w/2, y-68, w*math.Min(1, p.jail.t/jailBreakT), 3, col)
			g.drawJailClock(dst, p, x, y-68-6)
		}
		if p.jail.free > 0 && !p.jail.picks {
			fillRect(dst, x-w/2, y-48, w, 3, rgb(0x2a2a3a))
			fillRect(dst, x-w/2, y-48, w*math.Min(1, p.jail.free/jailRescueT), 3, rgb(0x60e080))
		}
		g.drawPlayerTag(dst, p)
	})
}

// drawJailClock: "0:14" in a box over the prisoner, bottom edge at by (6 px over the bar), fixed width so it does not jitter.
func (g *Game) drawJailClock(dst *ebiten.Image, p *Player, cx, by float64) {
	if g.face == nil {
		return
	}
	s := reviveClock(jailBreakT - p.jail.t)
	_, lh := textMeasure(g, tr(s))
	w := math.Ceil(g.textW("0:00", 1)) + 2*revNotePad
	h := math.Ceil(lh) + 2*revNotePad
	x := math.Round(clampF(cx-w/2, 16, screenW-16-w))
	y := math.Round(clampF(by-h, 16, screenH-16-h))
	g.panel(dst, x, y, w, h)
	g.drawText(dst, s, x+revNotePad, y+revNotePad, reviveClockColor(jailBreakT-p.jail.t), 1)
}

// drawBrokenBars: the bent bars and the hole where he got out.
func (g *Game) drawBrokenBars(dst *ebiten.Image, p *Player) {
	x, y := math.Round(g.wx(p.jail.holePos.X)), math.Round(g.wy(p.jail.holePos.Y))
	a := uint8(math.Min(1, p.jail.holeT/2) * 255)
	for dx := -9.0; dx <= 9; dx++ {
		for dy := -3.0; dy <= 3; dy++ {
			if dx*dx/81+dy*dy/9 <= 1 {
				fillRect(dst, x+dx, y+dy, 1, 1, color.RGBA{20, 16, 14, a})
			}
		}
	}
	for i, bx := range []float64{-8, -3, 3, 8} {
		h := 14.0 - float64(i%2)*4
		fillRect(dst, x+bx, y-h, 1, h, color.RGBA{150, 156, 170, a})
		fillRect(dst, x+bx+float64(1-2*(i%2)), y-h, 2, 1, color.RGBA{150, 156, 170, a}) // bent tip
	}
}

// drawBallChain: the chain from his ankle to the ball, and the ball.
func (g *Game) drawBallChain(dst *ebiten.Image, p *Player) {
	if !p.jail.lastLife || p.dead || p.jail.held {
		return
	}
	px, py := g.wx(p.pos.X), g.wy(p.pos.Y)-2
	bx, by := g.wx(p.jail.ball.X), g.wy(p.jail.ball.Y)-2
	for i := 1; i < 6; i++ {
		t := float64(i) / 6
		sag := math.Sin(t*math.Pi) * 2
		fillRect(dst, math.Round(px+(bx-px)*t), math.Round(py+(by-py)*t+sag), 1, 1, color.RGBA{170, 176, 190, 255})
	}
	bx, by = math.Round(bx), math.Round(by)
	for i, w := range []float64{3, 5, 5, 5, 3} {
		fillRect(dst, bx-w/2, by-2+float64(i), w, 1, color.RGBA{36, 36, 44, 255})
	}
	fillRect(dst, bx-1, by-2, 1, 1, color.RGBA{120, 124, 140, 255})
	fillRect(dst, bx-1, by-1, 1, 1, color.RGBA{86, 90, 104, 255})
}

// drawJailHud: who is in custody and how long is left, and who is on his last life.
func (g *Game) drawJailHud(dst *ebiten.Image) {
	if !g.is2P() || g.mode != ModePlay || g.bandOn() { // in the band: the state chips and the messages
		return
	}
	_, _, y := g.hudSide()
	for _, p := range g.players() {
		c := ringColor(p)
		col := color.RGBA{c[0], c[1], c[2], 255}
		switch {
		case p.dead:
		case p.jail.held:
			if p.jail.picks {
				left := int(math.Ceil(jailBreakT - p.jail.t))
				g.drawText(dst, fmt.Sprintf("%s DETENIDO %d:%02d", g.playerName(p), left/60, left%60), hudX, y, col, 1)
				y += 12
				g.drawText(dst, "Ganzúas entregadas: las cadenas ceden solas", hudX, y, rgb(0xb8b0d0), 1)
			} else {
				g.drawText(dst, fmt.Sprintf("%s DETENIDO", g.playerName(p)), hudX, y, col, 1)
				y += 12
				if o := g.otherPlayer(p); o != nil && o.jail.held {
					g.drawText(dst, "Espera a que el otro se libere", hudX, y, rgb(0xb8b0d0), 1)
				} else {
					g.drawText(dst, "El otro: E junto a él, 5 s sin que le vean", hudX, y, rgb(0xb8b0d0), 1)
				}
			}
			y += 12
		case p.jail.lastLife:
			g.drawText(dst, g.playerName(p)+" ÚLTIMA VIDA", hudX, y, col, 1)
			y += 12
		}
	}
}

// ---- debug ---------------------------------------------------------------------------------------

// dbgTwoCuff / dbgTwoJail are set by -twocuff and -twojail (debug).
var (
	dbgTwoCuff bool
	dbgTwoJail int // 1: player 1 is caught at 3 s; 2: the same with the picks handed and 5 s left; 3: picks just handed
)

func (g *Game) debugJailStep() {
	if g.time < 3 {
		return
	}
	if dbgTwoCuff {
		dbgTwoCuff = false
		g.raisePolice(g.first().pos, true)
		g.wanted = 70
		for _, p := range g.players() {
			p.jail.sus = true
		}
	}
	if dbgTwoJail > 0 {
		n := dbgTwoJail
		dbgTwoJail = 0
		g.jailPlayer(nil, g.first())
		if n == 2 || n == 3 { // 2: the picks were handed over and 5 s are left; 3: the picks just handed over (20 s)
			g.first().jail.picks = true
			if n == 2 {
				g.first().jail.t = jailBreakT - 5
			}
		}
	}
}
