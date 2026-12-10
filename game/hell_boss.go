package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The fight of EL INFIERNO. Satan sits on his throne while there is anybody alive at the party. When the last guest dies
// he stands up (hbRise) and hunts the player like the special killers do (killer.go): he walks to him, winds up with a
// clear TELEGRAPH (the arm goes up and a red ring shows on the floor where the blow will land), lunges and then needs a
// moment to recover; that is the time to hit him. 25 blows kill him (hellSatanHP). His first hit turns the player into a
// skeleton (the sprite changes, 2 s of immunity and a knock back); his second kills (g.die: the screen restarts).
//
// Fairness: the blow lands where the ring was when the wind-up began (walk out of it and it misses), a hit gives 2 s of
// immunity, he cannot strike twice in a row (recovery 1.3 s) and he has no armour except while he winds up and strikes.
// ---------------------------------------------------------------------------

const (
	hellSatanHP   = 25   // blows of the player that kill him
	hellRiseT     = 2.4  // standing up from the throne
	hellWindT     = 0.70 // the telegraph of the blow
	hellStrikeT   = 0.22 // the lunge
	hellRecoverT  = 1.30 // after the blow he cannot attack: the player's window
	hellStunT     = 0.35 // a blow in the back of the chase staggers him
	hellDieT      = 2.6  // his death: he burns away
	hellImmT      = 2.0  // the player's immunity after Satan's hit
	hellHitR      = 24.0 // radius of the blow (the ring on the floor)
	hellReach     = 30.0 // he starts the wind-up when the player is this close
	hellPlayerHit = 36.0 // reach of the player's blow to Satan (his body is big)
	hellSpeed     = 31.0 // his walk (the player walks 46)
	hellGapMin    = 0.5  // pause between two of his attacks while he chases (plus a random 0.6 s)
	// v1.9.210: once off his throne he never goes higher than this (feet): all his sprite (satH tall, plus the bobbing)
	// stays below the top QUARTER of the screen, like the DJs (bossMinY). The camera does not scroll: the screen is the world.
	hellMinY = screenH/4 + satH + 3
)

// hellLow: a point where Satan (or Satanasa) may stand in the fight: never above hellMinY.
func hellLow(p Vec) Vec {
	p.Y = math.Max(p.Y, hellMinY)
	return p
}

// hellKeepLow: whatever moved him (walk, claw, charge, teleport), neither boss goes above hellMinY in the fight.
func (g *Game) hellKeepLow() {
	h := g.hell
	if h == nil || h.phase != hpFight && h.phase != hpDying { // nil: the final animation has just left hell
		return
	}
	h.pos = hellLow(h.pos)
	if h.b2 != nil {
		h.b2.pos = hellLow(h.b2.pos)
	}
}

// the phases of the party
const (
	hpSeated = iota // everybody is still alive: he sits on his throne
	hpRise          // he stands up
	hpFight         // the chase
	hpDying         // he burns away
	hpEnd           // the final animation (hell_end.go)
)

// the states of Satan in the fight
const (
	sbChase = iota
	sbWind
	sbStrike
	sbRecover
	sbStun
	sbTele // v2 (hell_v2.go): he dissolves into smoke and appears somewhere else
)

// hellBoss: everything that belongs to ONE boss (Satan, and in 2 players also SATANASA, hell_2p.go). hellState embeds the first one, so
// h.pos, h.sb... are Satan's; the second lives in h.b2 and g.hellAsBoss swaps it in while its code runs.
type hellBoss struct {
	kind   int // 0 Satan, 1 Satanasa
	hp     int
	dead   bool    // 2 players: he has fallen (he burns away for hellDieT seconds, deadT)
	deadT  float64 // seconds since he fell
	pos    Vec
	face   float64 // +1 looks to the right, -1 to the left
	sb     int     // state in the fight
	sbT    float64 // seconds in the state
	path   []Vec
	repath float64
	walk   float64
	lock   Vec // where the ring is: the blow lands here
	lunge0 Vec // where the lunge starts
	// the four attacks (hell_attacks.go)
	atk     int        // the attack in course (atkClaw, atkCharge, atkFan, atkRain)
	lastAtk int        // the previous one: he never repeats it twice in a row
	gap     float64    // seconds before he may start another attack
	aim     Vec        // unit vector of the charge / the fan, fixed when the wind-up begins
	drops   []hellDrop // the balls of fire of the rain
	flashT  float64
	v2      hellV2State // the improved Satan (hell_v2.go); v2.on is false unless the debug switch was on when the party loaded
}

// hellPS: what the hits of hell do to ONE player (the first player's live in hellState.hits... and the second's in alt, hell_2p.go).
type hellPS struct {
	hits  int     // times hell has hit him (0, 1 = skeleton)
	immT  float64 // immunity left
	skelT float64 // the transformation effect
}

type hellState struct {
	phase int
	t     float64 // seconds in the phase
	hellBoss
	// the guests of hell hunt the player like guards (hell_guests.go)
	atkers []*hellAtk
	cool   map[*Guest]float64
	// the player
	hits     int     // times Satan has hit him (0, 1 = skeleton)
	immT     float64 // immunity left
	skelT    float64 // the transformation effect
	hitsDone int     // blows of the player that landed (for the tests)
	// banners
	bannerT float64
	banner  string
	banner2 string
	end     hellEnd
	mur     hellMur // Murrey's cameo (hell_murray.go)
	// two players (hell_2p.go)
	b2       *hellBoss  // Satanasa (nil with one player)
	alt      hellPS     // the hits of the second player, swapped in by hellPS
	cur      *Player    // whose hits are in hits/immT/skelT now (nil = the first player)
	atkTurn  int        // which boss may start an attack (they take turns)
	atkTurnT float64    // seconds the turn has waited
	revived  [2]bool    // each player is helped up once per party
	rescue   [2]float64 // seconds the partner has stood by the fallen one
}

// hellSetup is called at the end of loadLevel: in hell it replaces the party with the creatures of hell and silences
// everything a normal party adds (police, killers, events, arrivals...).
func (g *Game) hellSetup() {
	if !g.isHell() {
		g.hell = nil
		return
	}
	h := &hellState{phase: hpSeated, cool: map[*Guest]float64{}}
	h.hellBoss = hellBoss{hp: hellSatanHP, pos: hellSeatRed(), face: 1, lastAtk: -1}
	h.v2 = hellV2State{on: hellV2, soft: hellV2 && hellV2Fails >= 5, force: hellV2Force}
	hellV2Force = 0
	g.hell = h
	if !g.wantTwoPlayers() { // one player: no second one (two players: Satanasa joins Satan, hell_2p.go)
		g.p2 = nil
	}
	def := g.lvl.Def
	hellRng = nil // the same crowd every time the screen restarts
	r := hellDice()
	g.guests, g.guards, g.cops, g.veh, g.animals = nil, nil, nil, nil, nil
	n := def.Guests
	if cap := g.totalCap(); n > cap {
		n = cap
	}
	for k := 0; k < n; k++ {
		var pos Vec
		for tries := 0; tries < 40; tries++ {
			pos = g.lvl.RandomRoam(g.rng)
			if dist(pos, def.Start) > 140 {
				break
			}
		}
		spec := hellGuestSpec(r, k)
		gu := &Guest{pos: pos, dir: Dir(g.rng.Intn(4)), cs: newCharSet(&spec), style: g.rng.Intn(4), off: g.rng.Float64() * 6,
			state: gIdle, timer: g.rng.Float64() * 3, role: k % 2}
		g.guests = append(g.guests, gu)
	}
	g.settleGuests()
	g.total = len(g.guests)
	if g.is2P() {
		g.hell2Setup()
	}
	g.hellQuiet()
	g.hud.reset(g)
	g.lh.reset(g)
	g.cam = g.camTarget()
}

// hellQuiet: no random extras in hell (killers, events, arrivals, police...). Called every frame.
func (g *Game) hellQuiet() {
	g.slasherT, g.slasherDone = 1e9, true
	g.slot2.t = 1e9
	g.eventT = g.time + 1e9
	g.arrivals, g.arrivalT = 3, 1e9
	g.murderT, g.streakT, g.cheerT, g.duetT = 1e9, 1e9, 1e9, 1e9
	g.ambT, g.towT = 1e9, 1e9
	g.nextSong = 1e9
	g.exhibitPlan = false
	g.pendingCar, g.pendingAmb = -1, -1
	g.wanted, g.stars = 0, 0
	g.policeCalled = false
	g.rt, g.obj = nil, nil // no RETO and no medal objective: hell has neither
}

// hellLocked: the player cannot be moved by the keys (the fight is not on, the final animation is).
func (g *Game) hellLocked() bool {
	return g.hell != nil && (g.hell.phase == hpEnd || g.hell.phase == hpDying)
}

// hellHidesPlayer: the final animation paints the player itself.
func (g *Game) hellHidesPlayer(pl *Player) bool {
	return g.hell != nil && g.hell.phase == hpEnd && g.hell.end.hidePlayer()
}

func (g *Game) hellBanner(s, s2 string, secs float64) {
	g.hell.banner, g.hell.banner2, g.hell.bannerT = s, s2, secs
}

// updateHell runs every frame of the party of hell.
func (g *Game) updateHell(dt float64) {
	h := g.hell
	if h == nil || !g.isHell() || g.mode != ModePlay {
		return
	}
	g.hellQuiet()
	g.hellPruneAtkers()
	h.t += dt
	g.hellDebugTick()
	if h.flashT > 0 {
		h.flashT -= dt
	}
	if h.bannerT > 0 {
		h.bannerT -= dt
	}
	if h.immT > 0 {
		h.immT -= dt
	}
	if h.skelT > 0 {
		h.skelT -= dt
	}
	if h.alt.immT > 0 { // the second player's
		h.alt.immT -= dt
	}
	if h.alt.skelT > 0 {
		h.alt.skelT -= dt
	}
	g.hellMurreyTick(dt) // Murrey's cameo (hell_murray.go): only a drawing
	if g.p == nil {
		return
	}
	switch h.phase {
	case hpSeated:
		if g.aliveCount() == 0 && g.hellAnyoneAlive() {
			g.hellRise()
		}
	case hpRise:
		g.hellFaceTo(g.p.pos)
		if h.t < dt*1.5 || int(h.t*8)%2 == 0 {
			g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*40, h.pos.Y - 8}, 1)
			if h.b2 != nil { // Satanasa rises too
				g.hellFire(Vec{h.b2.pos.X + (g.rng.Float64()-0.5)*40, h.b2.pos.Y - 8}, 1)
			}
		}
		if h.b2 != nil {
			h.b2.face = -1
		}
		if k := math.Min(1, (h.t/hellRiseT-0.45)/0.55); k > 0 { // standing, he steps down out of the top quarter
			y := hellSeat.Y + (hellMinY-hellSeat.Y)*k
			h.pos.Y = y
			if h.b2 != nil {
				h.b2.pos.Y = y
			}
		}
		if h.t >= hellRiseT {
			h.phase, h.t = hpFight, 0
			h.sb, h.sbT = sbChase, 0
			h.pos = Vec{h.pos.X, hellMinY}
			if h.b2 != nil {
				h.b2.sb, h.b2.sbT = sbChase, 0
				h.b2.pos = Vec{h.b2.pos.X, hellMinY}
			}
		}
	case hpFight:
		if h.b2 != nil {
			g.hell2Fight(dt)
		} else {
			g.hellFight(dt)
		}
	case hpDying:
		g.hellDying(dt)
	case hpEnd:
		g.hellEndUpdate(dt)
	}
	g.hellKeepLow()
}

// hellRise: the last guest is dead: Satan stands up.
func (g *Game) hellRise() {
	h := g.hell
	h.phase, h.t = hpRise, 0
	g.snd.Play("rex_roar")
	g.snd.Play("boom")
	g.shake = hellRiseT
	g.flash = 0.4
	if h.b2 != nil {
		g.hellBanner("¡SATÁN Y SATANASA SE LEVANTAN!", "Golpéalos hasta que caigan", 3.2)
	} else {
		g.hellBanner("¡SATÁN SE LEVANTA!", "Golpéale hasta que caiga", 3.2)
	}
	for i := 0; i < 5; i++ {
		g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*60, h.pos.Y - 10}, 6)
		if h.b2 != nil {
			g.hellFire(Vec{h.b2.pos.X + (g.rng.Float64()-0.5)*60, h.b2.pos.Y - 10}, 6)
		}
	}
}

// hellFire: a puff of fire and embers.
func (g *Game) hellFire(at Vec, n int) {
	g.burst(at, n, 60, rgb(0xff8a1c), 0.7, 3, -40)
	g.burst(at, n, 40, rgb(0xffd060), 0.5, 2, -50)
	g.burst(at, n/2+1, 30, rgb(0x6a1a10), 0.9, 3, -20)
}

func (g *Game) hellFaceTo(p Vec) {
	h := g.hell
	if p.X > h.pos.X+2 {
		h.face = 1
	} else if p.X < h.pos.X-2 {
		h.face = -1
	}
}

func (g *Game) hellFight(dt float64) {
	h, p := g.hell, g.p
	h.sbT += dt
	g.hellDropsUpdate(dt)
	if h.v2.on {
		g.v2Tick(dt)
	}
	if p.dead {
		return
	}
	switch h.sb {
	case sbChase:
		g.hellFaceTo(p.pos)
		if h.gap > 0 {
			h.gap -= dt
		}
		if h.immT <= 0 && h.gap <= 0 && g.hellMayAttack() {
			if at, ok := g.hellPickAttack(); ok {
				g.hellStartAttack(at)
				return
			}
		}
		h.repath -= dt
		if h.repath <= 0 || len(h.path) == 0 {
			h.repath = 0.4
			h.path = g.lvl.Path(h.pos, hellLow(p.pos))
			for i := range h.path { // a way round that goes up stays at the limit
				h.path[i] = hellLow(h.path[i])
			}
		}
		sp := hellSpeed * h.speedMul()
		if h.immT > 0 { // he gives the player room after a hit
			sp *= 0.6
		}
		m, _ := followIce(&h.pos, &Vec{}, new(Dir), &h.path, sp, dt)
		if m {
			h.walk += dt * 5
		}
	case sbWind: // the telegraph: the arm up and the red mark on the floor. Nothing can interrupt it.
		if h.atk == atkClaw || h.atk == atkRain || h.atk >= atkKinds {
			g.hellFaceTo(p.pos)
		}
		if h.sbT >= hellWindOf(h.atk)+h.v2.windExtra() {
			g.hellBeginStrike()
		}
	case sbStrike:
		if g.hellStrikeUpdate(dt) {
			h.sb, h.sbT = sbRecover, 0
			h.gap = hellGapMin + g.hellRand()*0.6
		}
	case sbRecover:
		if h.sbT >= hellRecoverOf(h.atk) {
			h.sb, h.sbT = sbChase, 0
			h.path = nil
		}
	case sbStun:
		if h.sbT >= hellStunT {
			h.sb, h.sbT = sbChase, 0
			h.path = nil
		}
	case sbTele:
		g.v2TeleUpdate(dt)
	}
}

// hellStab: the player's blow reaches Satan? (called from stab(); true = it hit him)
func (g *Game) hellStab(p *Player) bool {
	h := g.hell
	if h != nil && h.b2 != nil && g.isHell() { // two players: the nearer boss first
		if h.phase != hpFight || p.dead {
			return false
		}
		first := 0
		if dist(p.pos, h.b2.pos) < dist(p.pos, h.pos) {
			first = 1
		}
		for _, i := range []int{first, 1 - first} {
			hit := false
			g.hellAsBoss(i, func() { hit = g.hellStab1(p) })
			if hit {
				return true
			}
		}
		return false
	}
	return g.hellStab1(p)
}

// hellStab1: the blow of p against the boss that is swapped in.
func (g *Game) hellStab1(p *Player) bool {
	h := g.hell
	if h == nil || !g.isHell() || h.phase != hpFight || p.dead || h.hp <= 0 || h.dead {
		return false
	}
	if h.v2.on && g.v2StabImp(p) {
		return true
	}
	if dist(p.pos, h.pos) >= hellPlayerHit {
		return false
	}
	g.hellHitSatan()
	return true
}

// hellHitSatan: one blow of the player (the 20th kills him).
func (g *Game) hellHitSatan() {
	h := g.hell
	if h.v2.on && g.v2Absorb() { // the lightning shield, the smoke or the reaction to a chain of blows: it bounces
		return
	}
	h.hp--
	h.hitsDone++
	h.flashT = 0.16
	g.snd.Play("stab")
	g.snd.Play("thud")
	g.burst(Vec{h.pos.X, h.pos.Y - 30}, 14, 90, rgb(0xff6a18), 0.6, 2, 220)
	g.burst(Vec{h.pos.X, h.pos.Y - 30}, 6, 60, rgb(0xb01818), 0.6, 2, 220)
	g.shake = math.Max(g.shake, 0.12)
	g.points += g.killVal(60)
	if h.hp <= 0 {
		g.hellKill()
		return
	}
	stunned := h.v2.on && h.sb == sbRecover && (h.atk == atkScream || h.atk == atkShield) // v2: the stun window is not cut short
	if (h.sb == sbChase || h.sb == sbRecover) && !stunned {                               // he reels; while he winds up or strikes nothing stops him
		h.sb, h.sbT = sbStun, 0
		h.path = nil
	}
	if h.v2.on {
		g.v2AfterHit()
	}
}

// hellKill: the 20th blow: Satan burns away.
func (g *Game) hellKill() {
	h := g.hell
	if h.b2 != nil { // two players: this boss falls; the end begins when both have
		g.hell2Down()
		return
	}
	h.phase, h.t = hpDying, 0
	h.drops = nil
	if h.v2.on {
		h.v2.bolts, h.v2.imps, hellV2Fails = nil, nil, 0
	}
	g.snd.Play("boom")
	g.snd.Play("rex_roar")
	g.shake = hellDieT
	g.flash = 0.5
	g.points += g.killVal(500)
	g.hellBanner("¡SATÁN HA CAÍDO!", "", 2.6)
}

func (g *Game) hellDying(dt float64) {
	h := g.hell
	if h.t < hellDieT-0.3 {
		g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*30, h.pos.Y - 20 - g.rng.Float64()*30}, 2)
	}
	if h.t >= hellDieT {
		g.hellEndBegin()
	}
}

// hellHitsPlayer: Satan's blow lands. The first one turns the player into a skeleton, the second kills him.
func (g *Game) hellHitsPlayer() { g.hellHitFrom(g.hell.pos, false) }

// hellHitFrom: a blow of hell lands on the player (from Satan or from a guest at src). The same rule for both: the
// first turns him into a skeleton (whatever skin or outfit he wears), the second kills; 2 s of immunity after a hit.
func (g *Game) hellHitFrom(src Vec, byGuest bool) {
	h, p := g.hell, g.p
	defer g.hellAs(p)() // two players: the hits of THIS player
	if h.immT > 0 || p.dead {
		return
	}
	h.hits++
	g.snd.Play("stab")
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.35)
	g.flash = 0.25
	if h.hits >= 2 {
		if h.v2.on {
			hellV2Fails++
		}
		if byGuest {
			g.die("El infierno te ha enviado al más allá")
		} else if h.kind == 1 {
			g.die("Satanasa te ha enviado al más allá")
		} else {
			g.die("Satán te ha enviado al más allá")
		}
		return
	}
	h.immT = hellImmT
	h.skelT = 1.6
	spec := hellSkeletonSpec(p.cs.Spec)
	p.cs = newCharSet(&spec)
	p.knockT = 0.5
	// knocked back, away from the blow
	d := math.Max(1, dist(p.pos, src))
	for _, k := range []float64{22, 14, 8} {
		np := Vec{p.pos.X + (p.pos.X-src.X)/d*k, p.pos.Y + (p.pos.Y-src.Y)/d*k}
		if !g.lvl.SolidP(np.X, np.Y) {
			p.pos = np
			break
		}
	}
	g.burst(Vec{p.pos.X, p.pos.Y - 16}, 24, 90, rgb(0xe8e2cc), 0.8, 2, 120)
	g.burst(Vec{p.pos.X, p.pos.Y - 16}, 12, 70, rgb(0xff6a18), 0.6, 2, -40)
	if byGuest {
		g.hellBanner("¡EL INFIERNO TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó", 3.2)
	} else if h.kind == 1 {
		g.hellBanner("¡SATANASA TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó", 3.2)
	} else {
		g.hellBanner("¡SATÁN TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó", 3.2)
	}
}

// hellSkeleton: is the player a skeleton now?
func (g *Game) hellSkeleton() bool {
	if g.hell == nil {
		return false
	}
	defer g.hellAs(g.p)()
	return g.hell.hits == 1
}

// ---- drawing --------------------------------------------------------------------------------------------

// satPose: the picture of Satan for what he is doing.
func (h *hellState) satPose() int {
	switch h.phase {
	case hpSeated:
		return satPoseSit
	case hpRise:
		if h.t < hellRiseT*0.45 {
			return satPoseSit
		}
		return satPoseRoar
	case hpDying:
		return satPoseRoar
	case hpFight:
		switch h.sb {
		case sbWind, sbStrike:
			if h.atk == atkScream {
				return satPoseRoar
			}
			if h.sb == sbStrike {
				return satPoseStrike
			}
			return satPoseWind
		case sbRecover, sbStun, sbTele:
			return satPoseIdle
		}
		if int(h.walk)%2 == 0 {
			return satPoseWalkA
		}
		return satPoseWalkB
	}
	return satPoseIdle
}

// drawSatan: the devil at his position (feet on pos), flipped towards where he looks; white for an instant when hit.
func (g *Game) drawSatan(dst *ebiten.Image) {
	h := g.hell
	if h == nil || h.phase == hpEnd || (h.dead && h.deadT >= hellDieT) {
		return
	}
	dying, dyingT := h.phase == hpDying, h.t // two players: each boss burns away on his own (hell_2p.go)
	if h.dead {
		dying, dyingT = true, h.deadT
	}
	pose := h.satPose()
	img := hellBossImg(h.kind, pose)
	x, y := g.wx(h.pos.X), g.wy(h.pos.Y)
	// a soft shadow
	for i := 0; i < 3; i++ {
		fillRect(dst, x-18+float64(i)*3, y-2+float64(i), 36-float64(i)*6, 1, rgba(0x000000, uint8(60+i*30)))
	}
	op := &ebiten.DrawImageOptions{}
	bob, jx := 0.0, 0.0
	switch h.phase {
	case hpSeated:
		bob = math.Round(math.Sin(g.time*1.6) * 0.8) // he breathes
	case hpRise:
		jx = math.Round((g.rng.Float64() - 0.5) * 3)
		bob = -math.Round(math.Max(0, math.Sin(h.t*3))) * 2
	case hpDying:
		jx = math.Round((g.rng.Float64() - 0.5) * 4)
	case hpFight:
		if h.dead {
			jx = math.Round((g.rng.Float64() - 0.5) * 4)
		}
		if h.sb == sbWind { // he trembles with rage
			jx = math.Round((g.rng.Float64() - 0.5) * 2)
		}
		if h.sb == sbChase && int(h.walk)%2 == 1 {
			bob = -1
		}
	}
	ox := float64(satCX)
	if h.face < 0 { // the picture looks to the player's side: it is symmetric, but the raised arm swaps sides
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(satW, 0)
		ox = satW - satCX
	}
	op.GeoM.Translate(-ox, -satFeetY-2)
	op.GeoM.Translate(math.Round(x+jx), math.Round(y+bob))
	if h.flashT > 0 {
		op.ColorScale.Scale(2.2, 1.9, 1.8, 1)
	}
	if dying {
		k := float32(math.Max(0.15, 1-dyingT/hellDieT))
		op.ColorScale.Scale(1, k+0.2, k+0.2, k)
	}
	if a := h.v2Alpha(); a < 1 {
		op.ColorScale.ScaleAlpha(a)
	}
	dst.DrawImage(img, op)
	g.hudTouch(x-26, y-70, x+26, y)
}

// hellItems adds what hell draws among the people (sorted by the feet).
func (g *Game) hellItems(screen *ebiten.Image, items []drawItem) []drawItem {
	h := g.hell
	if h == nil || !g.isHell() {
		return items
	}
	items = g.hellFires(screen, items)
	if h.phase == hpEnd && h.end.hidePlayer() {
		items = append(items, drawItem{hellSeat.Y + 0.3, func() { g.drawHellEndPlayer(screen) }})
		if g.is2P() {
			items = append(items, drawItem{hellSeat2.Y + 0.3, func() { g.drawHellEndPlayerAt(screen, 1) }})
		}
	}
	if h.b2 != nil && g.is2P() { // the pink throne's pair of flames (the right one of the red throne would be inside it)
		items = g.hellItems2(screen, items)
	}
	items = g.hellBossItems(screen, items)
	if h.b2 != nil { // Satanasa: the same drawings of the boss swapped in, each one wrapped to swap her in again when it runs
		n1 := len(items)
		g.hellAsBoss(1, func() { items = g.hellBossItems(screen, items) })
		for k := n1; k < len(items); k++ {
			f := items[k].fn
			items[k].fn = func() { g.hellAsBoss(1, f) }
		}
	}
	return items
}

// hellBossItems: the drawings of the boss that is swapped in: him, his marks and (improved Satan) shield, imps and bolts.
func (g *Game) hellBossItems(screen *ebiten.Image, items []drawItem) []drawItem {
	h := g.hell
	items = append(items, drawItem{h.pos.Y + 0.05, func() { g.drawSatan(screen) }})
	items = g.hellV2Items(screen, items)
	if h.phase == hpFight && h.sb == sbWind && !h.dead { // the red mark of the attack, on the floor (under the people)
		items = append(items, drawItem{h.lock.Y - 40, func() { g.drawHellTelegraph(screen) }})
	}
	if len(h.drops) > 0 || len(h.atkers) > 0 {
		items = append(items, drawItem{-40, func() { g.drawHellMarks(screen) }})
	}
	return items
}

// drawHellRing: where a blow will land: a yellow ring that pulses faster and fills up as the blow comes (k from 0 to 1).
func (g *Game) drawHellRing(dst *ebiten.Image, at Vec, rad, t, k float64) {
	g.v2Ring(dst, at, rad, t, k, hellWarnEdge, hellWarnFill)
}
