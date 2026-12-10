package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// JEFES DJ (v1.9.1): the frame of the DJ boss fights, part of the REAL game. In some parties the DJ cannot be killed with
// the rest: his booth is protected until the last guest is dead; then he jumps down and has to be beaten (the same idea
// as Satan: hell_boss.go). Every boss is a DIFFERENT DJ (own look, own songs, own attacks), described by ONE ROW of the
// table bossDefs (the party by campaign index, the row of the list, the arena, the phases, the songs, the hints) and its
// attacks are rows of the table bossAttacks (boss_attacks.go): a new boss is a row in each table, no code in the frame.
// In the NORMAL CAMPAIGN (not the random mode, not the daily challenge, not STEALTH, not the editor) every party that has a
// live row (bossDef.live) starts in boss mode and the boss is compulsory to complete it. Today live: BARCELONA (row 3 of
// the list). Planned: ESQUÍ (row 12), TREN (row 19), ESTACIÓN ESPACIAL (row 29). The DEBUG page JEFES still launches loose
// fights (straight to the jump) and the flags -boss / -bossdeaths still work (boss_debug.go).
//
// ONE FLAG: g.bossArena is true from the moment he jumps until the party is won or left. Everything that could add people
// respects it (boss_arena.go): no guest, guard, cop, car or event appears, no stars, and the floor is CLEAN (every prop
// and ambient car inside the arena is gone: only the outer walls, the fence that closes the gate and the platform stay).
//
// The fight (boss_core.go the states, boss_attacks.go the five attacks, boss_draw.go the drawing):
//   - seated: the booth is protected (the shield shows, a blow does nothing) while anybody else is alive;
//   - jump: the last one dies, the DJ leaps from the booth into the square;
//   - fight, in 3 phases by life (each with its own song and attacks). Between attacks he walks to the player (a blow
//     lands); every attack is announced by a clear WARNING (marks on the floor, he raises his arms), he is armoured
//     while he winds up and while he attacks, and after it he is STUNNED for 1-2 s (the window to hit him);
//   - like Satan (hell_v2.go) he TELEPORTS every 4 blows (a mark 0.6 s before), no blow chains (a short shield after each
//     blow; the 3rd blow in a row makes him scream (a bass wave that pushes, no damage, and leaves him dizzy) or raise
//     his shield 1.8 s);
//   - his blows: the first one knocks the player back (like the skeleton of Satan), the second kills; 2 s of
//     immunity after the first. No checkpoints: when HE kills you only the FIGHT restarts (clean arena, no guests, no
//     objects, he has ALL his life back, you at the start); the party is not loaded again;
//   - every 5th defeat Murrey appears
//     full screen with a hint about the boss' moves (boss_murrey.go); after 5 defeats in a row the boss is a little
//     gentler (projectiles 15 % slower and 0.2 s more warning), never with less life;
//   - winning = completing the party (completeLevel); two players: one life bar, both can hit him, the other goes on
//     when one falls.
// ---------------------------------------------------------------------------

const (
	bossHitR        = 40.0 // reach of the player's blow to the boss (his body is big)
	bossImmT        = 2.0  // the player's immunity after the first blow of the boss
	bossMurreyEvery = 5    // Murrey shows up every this many defeats
	bossEasyAfter   = 5    // defeats in a row after which the boss is a little gentler
	bossEasySpeed   = 0.85 // ...projectiles this much slower
	bossEasyWarn    = 0.2  // ...and this many seconds more warning
	bossJumpT       = 1.3  // the leap out of the booth
	bossPhaseT      = 2.2  // the change of phase: he cannot be hit, the song changes
	bossDieT        = 3.0  // his fall
	bossStunHit     = 0.35 // a blow staggers him this long
	bossSpeed       = 30.0 // his walk (the player walks 46)
	bossBodyR       = 10.0 // a projectile hits a player this close to his chest
	bossTwoPlayerHP = 1.7  // the life of a boss with two players, times the life with one (rule of the owner: more life with 2)
	bossTeleEvery   = 4    // blows between two teleports
	bossChain       = 3    // blows in a row (bossChainReset s apart at most) before he reacts: scream or shield
	bossChainReset  = 3.0
	bossProtHit     = 0.45 // after every blow he is armoured this long (no chains of blows)
	bossShieldT     = 1.8  // the shield of the reaction
	bossTeleDis     = 0.5  // the smoke eats him
	bossTeleMark    = 0.6  // the mark of where he will appear (the warning)
	bossTeleT       = bossTeleDis + bossTeleMark + 0.15
	bossWarnK       = 1.4 // v1.9.210: every warning lasts this much longer than its row says...
	bossWarnMin     = 0.8 // ...and never less than this
	// v1.9.210: the DJ never goes higher than this (feet). His sprite is bossTall high, so all of him stays below the top
	// QUARTER of the screen (which holds the bar of his life). The camera does not scroll: the screen is the world.
	bossTall = 104.0
	bossMinY = screenH/4 + bossTall + 1
)

// the phases of the party (the boss)
const (
	bpSeated = iota // the booth is protected while anybody else lives
	bpJump          // the leap
	bpFight         // the fight
	bpDying         // he falls
	bpDone          // the party is complete
)

// what the boss does in the fight
const (
	bsMove  = iota // he walks to the nearest player: he can be hit
	bsWind         // the WARNING of the attack: armoured
	bsAct          // the attack: armoured
	bsStun         // dizzy after the attack: the window to hit him
	bsPhase        // change of phase
	bsTele         // the teleport: he dissolves, the mark shows where he will be, he appears
)

// the attacks: the id is the index in the table bossAttacks (boss_attacks.go); a new boss adds its ids BEFORE baN
type bossAtk int

const (
	baDiscs    bossAtk = iota // flying records that bounce
	baWoofer                  // a ring of bass that pushes: look for the gap
	baLasers                  // lasers that sweep the floor: look for the gap
	baDancers                 // dancers that run at you (one blow kills them; they do not count for the win)
	baDrop                    // he leaps and lands on you (the red ring)
	baFan                     // a fan of records with an empty lane: the lane is green
	baSpeakers                // speakers come up and pulse rings of bass: keep out of the rings
	baSpin                    // he runs to a side and turns beams round him: the green ring is safe
	baScream                  // the scream: a wave that pushes without hurting and leaves him dizzy (the reaction to 3 blows)
	// DJ VENTISCA (boss_ski.go)
	baSnowballs // snowballs roll along marked lanes and grow
	baAvalanche // columns of the floor go dark and the slab of snow falls on them
	baIceBlast  // frozen circles: a blow where they close, and the ice that is left makes you slide
	baSnowmen   // snowmen that walk at you (one blow, they do not count)
	baSlalom    // he skis along a marked rail and crashes into a snow bank: dizzy
	// DJ EXPRESO (boss_train.go)
	baTrain     // a train crosses the tracks (horn and lights first), with a gap between two cars
	baSuitcases // suitcases fly in an arc and land in red circles that close
	baSteam     // the whistle: a cone of steam with a safe gap at his back
	baTurnstile // bars turn slowly round him
	baSleepers  // sleepy passengers with a suitcase run at you (one blow, they do not count)
	// DJ SUPERNOVA (the space station, boss_space*.go)
	baMeteors    // meteorites: round shadows on the floor, then they fall
	baGravity    // gravity pulls everybody to the middle while a laser turns outside the green circle
	baBlackHole  // a black hole opens and drags: do not touch its core
	baClones     // three holograms (no shadow) next to the real one: only the real one takes the blows
	baTeleBehind // he vanishes and falls behind you (the ring warns)
	// the new floor patterns (v1.9.210, boss_zones.go)
	baMosaic
	baEqualizer
	baSnowflake
	baIcicles
	baPlatforms
	baCrossing
	baPulsar
	baAsteroidRing
	baN
)

// bossPhaseDef: one phase of the fight.
type bossPhaseDef struct {
	name    string    // the banner when it begins
	attacks []bossAtk // what he may do (a repeated one comes more often)
	idle    float64   // pause between two attacks
	discs   int       // discs of an attack
	dancers int       // dancers of an attack
	sweeps  int       // lasers of an attack (they alternate: across, then along)
	gaps    int       // gaps of the ring of bass
	lanes   int       // lanes of the fan of records (odd: the middle one is empty)
	waves   int       // fans of an attack
	spk     int       // speakers of an attack
	beams   int       // beams of the turning laser
}

// bossDef: one boss. Add a row to bossDefs for the next one.
type bossDef struct {
	id     string
	row    int     // the row of the list of parties where he lives (documentation: the party is found by levelIdx)
	live   bool    // part of the normal campaign (false: DEBUG only)
	name   string  // the boss' name on the bar (a proper name: not translated)
	hp     int     // blows that kill him (one player)
	hp2    float64 // factor of his life with two players (0: bossTwoPlayerHP)
	cuts   []int   // life at which the next phase begins
	phases []bossPhaseDef
	songs  []string // style key of the song of each phase (boss_music.go)
	// the party
	levelIdx func() int // the campaign index of the party
	home     Vec        // where the DJ plays (the middle of the booth)
	land     Vec        // where he lands
	arena    Rect       // the floor of the fight (projectiles bounce on its edge); it is CLEARED of every object when he jumps
	stage    Rect       // the booth: solid, the records ricochet on it
	start    Vec        // where the players stand when the fight (re)starts (player 2 a few steps to the right)
	spots    []Vec      // free places for the turning laser (his centre) and the like
	keep     []string   // kinds of props that stay in the arena besides the platform and the booth (the floor decoration)
	seals    []bossSeal // fences that close the exits of the arena during the fight
	level    func(base *LevelDef) *LevelDef
	look     func(r *rand.Rand) CharSpec
	jump     func(g *Game)               // he jumps: the specific part of cleaning the arena (boss_ski.go, boss_train.go)
	hints    [baN][2]string              // the hint of each attack, for Murrey
	hint     [2]string                   // the general hint
	fresh    []bossAtk                   // the attacks added in v1.9.210 (the DEBUG row that only throws these)
	twin     bool                        // a PAIR of DJs (boss_twin.go): twice the life each, phases 1 and 2
	look2    func(r *rand.Rand) CharSpec // (twin) the look of the second DJ
	// optional hooks of a boss with a look and moves of his own (nil: the common ones)
	drawBody   func(g *Game, dst *ebiten.Image)                              // replaces the DJ's body
	drawShield func(g *Game, dst *ebiten.Image)                              // replaces the shield of the booth
	items      func(g *Game, dst *ebiten.Image, items []drawItem) []drawItem // extra things drawn among the people
	tick       func(g *Game, dt float64)                                     // every frame of the party of the boss
	stab       func(g *Game, p *Player) bool                                 // a blow of the player: true when it was spent on something of his
	clear      func(b *bossState, all bool)                                  // clearFx: the effects of the attacks go
}

// lifeFor: his life and the life at which each phase begins, for one or two players (the same shares of the bar).
func (d *bossDef) lifeFor(two bool) (hp int, cuts []int) {
	k := 1.0
	if two {
		k = d.hp2
		if k <= 0 {
			k = bossTwoPlayerHP
		}
	}
	hp = int(math.Round(float64(d.hp) * k))
	for _, c := range d.cuts {
		cuts = append(cuts, int(math.Round(float64(c)*k)))
	}
	return
}

// bossSeal: a prop (kind, anchor) that is put in an exit of the arena when he jumps.
type bossSeal struct {
	kind string
	x, y float64
}

// bossDefs: THE TABLE. One row per boss; the next agent only adds a row here (and his attacks to bossAttacks).
var bossDefs = []*bossDef{bossBarcelona}

// bossCampaignOn: the switch of the real game (tests that want a plain party turn it off).
var bossCampaignOn = true

func bossDefByID(id string) *bossDef {
	for _, d := range bossDefs {
		if d.id == id {
			return d
		}
	}
	return nil
}

// bossDefForLevel: the boss of this party (nil: none).
func bossDefForLevel(i int) *bossDef {
	for _, d := range bossDefs {
		if d.levelIdx() == i {
			return d
		}
	}
	return nil
}

// bossRun: what lives across the retries of one fight (a loadLevel keeps it while the party is the boss' one; any other
// party, the menu or a win clears it).
type bossRun struct {
	on       bool
	id       string
	defeats  int  // defeats of the team: Murrey and the gentler boss
	lastAtk  int  // the attack that hurt last (-1: none): Murrey's hint
	murreys  int  // times Murrey showed up
	murreyAt int  // the defeat he showed up for last (a second retry of the same defeat does not call him again)
	onlyNew  bool // DEBUG: only the new attacks of this boss
}

// bossMinion: a dancer.
type bossMinion struct {
	own     bool    // not a dancer: it hurts as hurtAs and is drawn by draw
	hurtAs  bossAtk // (own) the attack Murrey's hint talks about
	draw    func(g *Game, dst *ebiten.Image, m *bossMinion)
	pos     Vec
	t, life float64
	style   int
	dir     Dir
	dead    bool
	deadT   float64
}

type bossDisc struct {
	pos, vel Vec
	bounces  int
	maxB     int // bounces before it is gone (0: 3)
	t        float64
}

// bossSpeaker: a speaker that comes up and pulses rings of bass (baSpeakers).
type bossSpeaker struct {
	pos    Vec
	delay  float64 // seconds after the attack begins
	pulses []bossPulse
}

type bossPulse struct {
	at   float64 // seconds after the speaker starts
	r    float64
	on   bool
	hurt [2]bool
}

// bossSpin: the turning laser (baSpin): a centre, beams that turn, and a ring that is safe.
type bossSpin struct {
	c      Vec
	a0     float64 // the angle of the first beam at the start
	dir    float64 // 1 or -1
	n      int
	ang    float64 // now
	on     bool
	from   Vec // where he was when he began to run to the centre
	safeR  float64
	safeHW float64
}

// bossPush: a player being pushed away by the scream (a few pixels at a time, no damage).
type bossPush struct {
	pl   *Player
	dir  Vec
	left float64
}

type bossSweep struct {
	vertical bool
	from     float64 // where the beam starts
	dirSign  float64
	half     float64 // half the width of its gaps
	delay    float64 // seconds after the attack begins
	gaps     []float64
	hurt     [2]bool
	pos      float64
}

type bossRing struct {
	r    float64
	gaps []float64 // the centres (radians) of the gaps
	hurt [2]bool
	on   bool
}

// bossState: the fight of this try (a new one on every retry: the boss has all his life again).
type bossState struct {
	def    *bossDef
	dj     *Guest
	rng    *rand.Rand
	phase  int
	t      float64
	hp     int
	maxHP  int   // his life at the start of this try (more with two players)
	cuts   []int // life at which the next phase begins (scaled like maxHP)
	ph     int   // the phase of the fight (0, 1, 2)
	pos    Vec
	face   float64
	from   Vec // the leap
	st     int
	stT    float64
	stDur  float64 // the length of the current stun / phase change
	walk   float64
	moving bool
	path   []Vec
	rep    float64
	gap    float64
	atk    bossAtk
	last   bossAtk
	lock   Vec // the drop: where it lands
	air    bool
	flash  float64
	shld   float64 // the shield of the booth flashes
	armor  float64 // a blow on his armour flashes
	hits   [2]int  // blows of the boss that landed on each player in this try
	immT   [2]float64
	// the attacks
	discs   []bossDisc
	ring    bossRing
	sweeps  []bossSweep
	minions []*bossMinion
	aims    []float64 // the lines of the discs (radians)
	aims2   []float64 // the lines of the second fan (shown before it flies)
	fanT    float64   // the second fan flies at this second of the attack (0: none)
	fanGap  float64   // the lane of the fan that stays empty (radians)
	dancers []Vec     // where the dancers will come out
	spk     []bossSpeaker
	spin    bossSpin
	pushes  []bossPush
	scream  float64 // seconds of the shock wave of the scream on show
	// the reactions (hell_v2.go style)
	shieldT  float64 // the shield of the reaction: nothing hurts him
	prot     float64 // a short armour after every blow
	streak   int     // blows in a row
	lastHitT float64 // b.t of the last blow
	sinceTp  int     // blows since the last teleport
	tpFrom   Vec
	tpTo     Vec
	teleN    int        // teleports done (tests)
	zones    []bossZone // the floor patterns (boss_zones.go)
	freshN   int        // DEBUG "new attacks": which one comes next
	react    int        // the last reaction: 0 none, 1 shield, 2 scream
	// words
	banner, banner2 string
	bannerT         float64
	won             bool
	lost            bool
	dancerCS        []*CharSet
	fx              any        // the own state of DJ VENTISCA / DJ EXPRESO (boss_ski.go, boss_train.go)
	songPhase       int        // the song that plays now (-1: none yet)
	hitsDone        int        // blows of the players that landed (tests)
	sp              *supFx     // the effects of DJ SUPERNOVA (boss_space*.go)
	tw              *twinState // the pair of DJs (boss_twin.go); nil for a single boss
}

// bossOn: the fight itself is on (the boss is down in the arena or about to jump): Murrey's usual taunts stay away.
func (g *Game) bossOn() bool { return g.bossRun.on && g.bossArena }

// bossCampaign: is party i, as it is being started, a party of the normal campaign with a live boss? (not the random mode,
// not the daily challenge, not STEALTH, not the editor: loadLevel runs after those flags are set)
func (g *Game) bossCampaign(i int, d *bossDef) bool {
	return bossCampaignOn && d != nil && d.live && i >= 0 && i < campaignN && g.dc == nil && !g.stealth && !g.fromEditor
}

// bossWants: is the boss mode the one to load for party i? (the mode is armed by DEBUG / the flag, or it is the campaign)
func (g *Game) bossWants(i int) bool {
	d := bossDefForLevel(i)
	if d == nil {
		return false
	}
	return g.bossRun.on && g.bossRun.id == d.id || g.bossCampaign(i, d)
}

// bossBegin arms the mode for a boss and sets the defeats of the run (the flag -bossdeaths and the tests). The party is
// started by the caller.
func (g *Game) bossBegin(id string, defeats int) bool {
	if bossDefByID(id) == nil {
		return false
	}
	g.bossRun = bossRun{on: true, id: id, lastAtk: -1}
	g.bossRun.defeats = defeats
	return true
}

// bossLevelDef: the party of the boss (a copy of the normal one with the protected booth) or nil.
func (g *Game) bossLevelDef(i int, base *LevelDef) *LevelDef {
	if !g.bossWants(i) || base == nil {
		return nil
	}
	return bossDefForLevel(i).level(base)
}

// bossSetup is called at the end of loadLevel: arms the boss of this party (the campaign does it by itself) or clears the whole mode.
func (g *Game) bossSetup() {
	g.boss, g.bossArena = nil, false
	if !g.bossWants(g.levelIdx) {
		g.bossRun = bossRun{}
		return
	}
	d := bossDefForLevel(g.levelIdx)
	if !g.bossRun.on || g.bossRun.id != d.id { // the campaign arms it on its own; a retry of the party keeps what it had
		g.bossRun = bossRun{on: true, id: d.id, lastAtk: -1}
	}
	var dj *Guest
	for _, gu := range g.guests {
		if gu.perf == "dj" && !gu.out() {
			dj = gu
			break
		}
	}
	if dj == nil {
		g.bossRun = bossRun{}
		return
	}
	r := rand.New(rand.NewSource(int64(1000 + g.bossRun.defeats*7)))
	spec := d.look(r)
	spec.noOverride = true
	dj.cs = newCharSet(&spec)
	dj.name = d.name
	dj.pos = d.home
	dj.keep = true
	g.boss = g.bossNewState(d, dj, r)
	g.say("El DJ está protegido: elimina primero a todos los invitados")
}

// bossNewState: the fight of a new try: all his life, seated in his booth.
func (g *Game) bossNewState(d *bossDef, dj *Guest, r *rand.Rand) *bossState {
	b := &bossState{def: d, dj: dj, rng: r, pos: d.home, face: 1, phase: bpSeated, last: -1, songPhase: -1}
	// the dancers: three glittering outfits
	for k := 0; k < 3; k++ {
		ds := bossDancerSpec(r, k)
		ds.noOverride = true
		b.dancerCS = append(b.dancerCS, newCharSet(&ds))
	}
	b.maxHP, b.cuts = d.lifeFor(g.is2P())
	b.hp = b.maxHP
	if d.twin && d.look2 != nil {
		b.tw = newTwin(g, b)
	}
	return b
}

// bossProtects: is this guest the DJ of the boss while he cannot be hurt?
func (g *Game) bossProtects(gu *Guest) bool {
	b := g.boss
	return b != nil && b.dj == gu && b.phase != bpDying && b.phase != bpDone
}

// bossHidesGuest: the DJ guest is not drawn once the boss stands in the square (the boss is).
func (g *Game) bossHidesGuest(gu *Guest) bool {
	b := g.boss
	return b != nil && b.dj == gu && b.phase >= bpJump
}

// bossCrowdLeft: how many are still alive besides the DJ (guests, guards and killers on the hunt).
func (g *Game) bossCrowdLeft() int {
	b := g.boss
	n := g.aliveCount()
	if b != nil && b.dj != nil && !b.dj.out() {
		n--
	}
	return n
}

// bossDJHurt: somebody tried to hurt the protected DJ: the shield flashes.
func (g *Game) bossDJHurt(gu *Guest) bool {
	if !g.bossProtects(gu) {
		return false
	}
	b := g.boss
	if b.phase == bpSeated {
		b.shld = 0.4
		g.snd.Play("thud")
	}
	return true
}

// bossAnyAlive: a player is still on his feet.
func (g *Game) bossAnyAlive() bool {
	for _, pl := range g.players() {
		if !pl.dead {
			return true
		}
	}
	return false
}

// ---- the speed of the attacks (a little gentler after 5 defeats in a row) -------------------------------------

func (g *Game) bossEasy() bool { return g.bossRun.defeats >= bossEasyAfter }

// bossSpeedK: the factor of the speed of projectiles, rings and dancers.
func (g *Game) bossSpeedK() float64 {
	if g.bossEasy() {
		return bossEasySpeed
	}
	return 1
}

// bossWarn: the warning of an attack in seconds.
func (g *Game) bossWarn(a bossAtk) float64 {
	w := math.Max(bossWarnMin, bossAttacks[a].warn*bossWarnK)
	if g.bossEasy() {
		w += bossEasyWarn
	}
	return w
}

// ---- the frame ------------------------------------------------------------------------------------------------

// bossQuiet: once the DJ comes down nothing else happens in the party: no police, no killers, no arrivals, no events.
// (Runs every frame of the fight; boss_arena.go does the rest: nobody new may stay, the ambient cars go.)
func (g *Game) bossQuiet() {
	g.slasherT, g.slasherDone = 1e9, true
	g.slot2.t = 1e9
	g.eventT = g.time + 1e9
	g.arrivals, g.arrivalT = 3, 1e9
	g.murderT, g.streakT, g.cheerT, g.duetT = 1e9, 1e9, 1e9, 1e9
	g.ambT, g.towT = 1e9, 1e9
	g.exhibitPlan = false
	g.pendingCar, g.pendingAmb = -1, -1
	g.wanted, g.stars = 0, 0
	g.policeCalled = false
	g.cops = nil
}

func (g *Game) bossBanner(s, s2 string, secs float64) {
	g.boss.banner, g.boss.banner2, g.boss.bannerT = s, s2, secs
}

// updateBoss runs every frame of a party of the boss (after the players moved).
func (g *Game) updateBoss(dt float64) {
	b := g.boss
	if b == nil || g.mode != ModePlay {
		return
	}
	b.t += dt
	g.bossDemoTick()
	for _, f := range []*float64{&b.flash, &b.shld, &b.armor, &b.bannerT} {
		if *f > 0 {
			*f -= dt
		}
	}
	for i := range b.immT {
		if b.immT[i] > 0 {
			b.immT[i] -= dt
		}
	}
	if b.phase >= bpJump {
		g.bossQuiet()
		g.bossArenaTick()
	}
	for _, f := range []*float64{&b.shieldT, &b.prot} {
		if *f > 0 {
			*f -= dt
		}
	}
	switch b.phase {
	case bpSeated:
		if g.bossCrowdLeft() <= 0 && g.bossAnyAlive() {
			g.bossLeap()
		}
	case bpJump:
		g.bossJumping(dt)
	case bpFight:
		g.bossFight(dt)
	case bpDying:
		g.bossDying(dt)
	}
	g.bossMinionsUpdate(dt)
	if b.def.tick != nil {
		b.def.tick(g, dt)
	}
	g.bossKeepLow()
}

// bossLow: a point where a DJ may stand: never above bossMinY.
func bossLow(p Vec) Vec {
	p.Y = math.Max(p.Y, bossMinY)
	return p
}

// bossLift: the height of a jump, cut so the whole sprite stays below the top quarter of the screen.
func bossLift(feetY, lift float64) float64 {
	return math.Max(0, math.Min(lift, feetY-bossTall-screenH/4))
}

// bossKeepLow: whatever moved him (walk, leap, teleport, drop, rail, slots), no DJ goes above bossMinY once he is out of the
// booth (nor his twin, his holograms or the mark of the teleport).
func (g *Game) bossKeepLow() {
	b := g.boss
	if b == nil || b.phase < bpJump {
		return
	}
	b.pos = bossLow(b.pos)
	if b.st == bsTele {
		b.tpTo = bossLow(b.tpTo)
	}
	if b.tw != nil && b.tw.fase == 2 {
		b.tw.pt.pos = bossLow(b.tw.pt.pos)
	}
	if b.sp != nil {
		for _, f := range b.sp.fakes {
			f.pos = bossLow(f.pos)
		}
	}
}

// bossLeap: the last one is dead: he jumps out of the booth.
func (g *Game) bossLeap() {
	b := g.boss
	b.phase, b.t = bpJump, 0
	b.from = b.def.home
	b.pos = b.from
	g.bossEnterArena() // the floor is cleaned, nobody new comes (boss_arena.go)
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.5)
	g.flash = math.Max(g.flash, 0.3)
	g.bossBanner(b.def.name+" SALTA DE LA CABINA", "Golpéale cuando se quede mareado", 3.6)
	g.bossSong(0)
	g.bossFace()
}

func (g *Game) bossFace() {
	b := g.boss
	p := g.nearestPlayer(b.pos)
	if p == nil {
		return
	}
	if p.pos.X > b.pos.X+2 {
		b.face = 1
	} else if p.pos.X < b.pos.X-2 {
		b.face = -1
	}
}

// bossJumping: the arc of the leap.
func (g *Game) bossJumping(dt float64) {
	b := g.boss
	u := math.Min(1, b.t/bossJumpT)
	b.pos = Vec{b.from.X + (b.def.land.X-b.from.X)*u, b.from.Y + (b.def.land.Y-b.from.Y)*u}
	b.air = u < 1
	g.bossFace()
	if u >= 1 {
		b.air = false
		b.phase, b.t = bpFight, 0
		b.ph = 0
		b.st, b.stT = bsMove, 0
		b.gap = 0.9
		g.snd.Play("thud")
		g.shake = math.Max(g.shake, 0.35)
		g.burst(Vec{b.pos.X, b.pos.Y - 2}, 26, 110, rgb(0xf0e6d0), 0.6, 2, 60)
		g.burst(Vec{b.pos.X, b.pos.Y - 2}, 16, 90, rgb(0xe040a0), 0.6, 2, -20)
		for _, pl := range g.players() { // the landing pushes whoever is under him (no damage)
			if !pl.dead && dist(pl.pos, b.pos) < 36 {
				g.bossPush(pl, b.pos, 30)
			}
		}
	}
}

// bossPush moves a player away from src (a short shove on free floor, no damage).
func (g *Game) bossPush(pl *Player, src Vec, k float64) {
	d := math.Max(1, dist(pl.pos, src))
	for _, f := range []float64{1, 0.6, 0.3} {
		np := Vec{pl.pos.X + (pl.pos.X-src.X)/d*k*f, pl.pos.Y + (pl.pos.Y-src.Y)/d*k*f}
		if !g.lvl.SolidP(np.X, np.Y) {
			pl.pos = np
			return
		}
	}
}

// bossPhaseDef: the definition of the phase of the fight.
func (b *bossState) phaseDef() *bossPhaseDef { return &b.def.phases[b.ph] }

// bossPick: the next attack of this phase (never the same twice in a row).
func (g *Game) bossPick() bossAtk {
	b := g.boss
	pool := b.phaseDef().attacks
	if g.bossRun.onlyNew && len(b.def.fresh) > 0 {
		b.freshN++
		return b.def.fresh[(b.freshN-1)%len(b.def.fresh)]
	}
	for tries := 0; tries < 12; tries++ {
		a := pool[b.rng.Intn(len(pool))]
		if a != b.last || len(pool) == 1 {
			return a
		}
	}
	return pool[0]
}

// bossVulnerable: a blow reaches him now.
func (b *bossState) vulnerable() bool {
	return b.phase == bpFight && (b.st == bsMove || b.st == bsStun) && !b.air && b.shieldT <= 0 && b.prot <= 0 && (b.tw == nil || b.tw.canHit() && !b.tw.mainDead())
}

// bossFight: the states of the fight.
func (g *Game) bossFight(dt float64) {
	b := g.boss
	b.stT += dt
	b.moving = false
	g.bossProjectiles(dt)
	if !g.bossAnyAlive() {
		return
	}
	if b.tw != nil && g.twinTick(dt) { // the pair: the booth, the twin, the fall and the rise (boss_twin.go)
		return
	}
	switch b.st {
	case bsMove:
		g.bossFace()
		b.gap -= dt
		if b.gap <= 0 {
			b.atk = g.bossPick()
			b.st, b.stT = bsWind, 0
			g.bossWindBegin()
			return
		}
		g.bossChase(dt)
	case bsWind:
		g.bossWindTick(dt)
		if b.stT >= g.bossWarn(b.atk) {
			b.st, b.stT = bsAct, 0
			g.bossActBegin()
		}
	case bsAct:
		if g.bossActTick(dt) {
			if b.atk != baScream { // the reaction does not make him repeat the attack of before
				b.last = b.atk
			}
			b.st, b.stT = bsStun, 0
			b.stDur = bossAttacks[b.atk].stun
			b.clearFx(false)
		}
	case bsTele:
		g.bossTeleTick(dt)
	case bsStun:
		if b.stT >= b.stDur {
			b.st, b.stT = bsMove, 0
			b.gap = b.phaseDef().idle
			b.path = nil
		}
	case bsPhase:
		if b.stT >= bossPhaseT {
			b.st, b.stT = bsMove, 0
			b.gap = b.phaseDef().idle + 0.4
			b.path = nil
		}
	}
}

// bossChase: he walks to the nearest player (never into a solid: the path of the level).
func (g *Game) bossChase(dt float64) {
	b := g.boss
	p := g.nearestPlayer(b.pos)
	if p == nil || p.dead {
		return
	}
	b.rep -= dt
	if b.rep <= 0 || len(b.path) == 0 {
		b.rep = 0.4
		b.path = g.lvl.Path(b.pos, bossLow(p.pos))
		for i := range b.path {
			b.path[i] = bossLow(b.path[i])
		}
	}
	if dist(b.pos, p.pos) < 22 {
		return
	}
	m, _ := followIce(&b.pos, &Vec{}, new(Dir), &b.path, bossSpeed, dt)
	if m {
		b.walk += dt * 5
		b.moving = true
	}
}

// bossHit: a blow of a player lands on him.
func (g *Game) bossHit(p *Player) {
	b := g.boss
	if b.tw != nil { // the pair (boss_twin.go)
		g.twinHit(p)
		return
	}
	b.hp--
	b.hitsDone++
	b.flash = 0.16
	g.snd.Play("stab")
	g.snd.Play("thud")
	g.burst(Vec{b.pos.X, b.pos.Y - 36}, 14, 90, rgb(0xf0e040), 0.6, 2, 220)
	g.burst(Vec{b.pos.X, b.pos.Y - 36}, 6, 60, rgb(0xe040a0), 0.6, 2, 220)
	g.shake = math.Max(g.shake, 0.12)
	g.points += g.killVal(60)
	if b.hp <= 0 {
		g.bossDown()
		return
	}
	if b.ph < len(b.cuts) && b.hp <= b.cuts[b.ph] { // the next phase: a pause, a new song, no attacks in the air
		b.ph++
		b.st, b.stT = bsPhase, 0
		b.clearFx(true)
		b.streak, b.shieldT, b.prot = 0, 0, 0
		g.bossBanner(b.def.phases[b.ph].name, "", 2.4)
		g.bossSong(b.ph)
		g.shake = math.Max(g.shake, 0.3)
		g.flash = math.Max(g.flash, 0.25)
		g.snd.Play("boom")
		return
	}
	if b.st == bsMove { // he reels
		b.st, b.stT, b.stDur = bsStun, 0, bossStunHit
		b.path = nil
	} else if b.st == bsStun {
		b.stDur = math.Min(b.stDur+0.2, b.stT+bossStunHit+0.6) // a blow in the window keeps him dizzy a moment longer
	}
	b.prot = bossProtHit // no chains: he is armoured a moment after every blow
	g.bossAfterHit()
}

// bossAfterHit: a blow landed (and he is still up): count it; at the 4th since the last teleport he vanishes, at the 3rd in
// a row he reacts at once (the scream or the shield, never the same twice): hell_v2.go v2AfterHit.
func (g *Game) bossAfterHit() {
	b := g.boss
	if b.t-b.lastHitT > bossChainReset {
		b.streak = 0
	}
	b.lastHitT = b.t
	b.streak++
	b.sinceTp++
	if b.sinceTp >= bossTeleEvery {
		g.bossStartTele()
		return
	}
	if b.streak >= bossChain {
		g.bossReact()
	}
}

// bossReact: the third blow in a row: the scream (a push and he is left dizzy) or the shield.
func (g *Game) bossReact() {
	b := g.boss
	b.streak = 0
	scream := b.rng.Intn(2) == 0
	if b.react == 1 { // not the same one twice
		scream = true
	} else if b.react == 2 {
		scream = false
	}
	if scream {
		b.react = 2
		g.bossStartAttack(baScream)
		return
	}
	b.react = 1
	b.shieldT = bossShieldT
	b.prot = 0
	if b.st == bsStun { // he recovers while the shield is up
		b.st, b.stT, b.gap = bsMove, 0, 0.9
		b.path = nil
	}
	g.snd.Play("zap")
	g.burst(Vec{b.pos.X, b.pos.Y - 36}, 12, 80, rgb(0xa8e0ff), 0.5, 2, 0)
}

// bossStartAttack: the attack a starts now (a reaction; the normal ones are picked by bossFight).
func (g *Game) bossStartAttack(a bossAtk) {
	b := g.boss
	b.clearFx(false)
	b.atk = a
	b.st, b.stT = bsWind, 0
	b.path = nil
	g.bossWindBegin()
}

// bossStab: the blow of player p (called from stab()); true when it reached a dancer or the boss.
func (g *Game) bossStab(p *Player) bool {
	b := g.boss
	if b == nil || p.dead {
		return false
	}
	if b.st == bsTele && b.phase == bpFight { // dissolved: there is nobody to hit
		return false
	}
	for _, m := range b.minions { // the dancers die with one blow
		if !m.dead && dist(p.pos, Vec{m.pos.X, m.pos.Y}) < 26 {
			g.bossKillMinion(m)
			return true
		}
	}
	if b.tw != nil {
		if g.twinStab(p) {
			return true
		}
		if b.tw.mainDead() || !b.tw.canHit() {
			return false
		}
	}
	if b.def.stab != nil && b.def.stab(g, p) { // (the holograms of DJ SUPERNOVA)
		return true
	}
	if b.phase != bpFight || dist(p.pos, b.pos) >= bossHitR {
		return false
	}
	if !b.vulnerable() {
		b.armor = 0.25 // armoured (or shielded): it only sparks
		g.snd.Play("thud")
		g.burst(Vec{b.pos.X, b.pos.Y - 36}, 5, 50, rgb(0xb0e0ff), 0.3, 2, 0)
		return true
	}
	g.bossHit(p)
	return true
}

func (g *Game) bossKillMinion(m *bossMinion) {
	m.dead, m.deadT = true, 0
	g.snd.Play("stab")
	g.burst(Vec{m.pos.X, m.pos.Y - 14}, 10, 70, rgb(0xf0c040), 0.5, 2, 120)
	g.burst(Vec{m.pos.X, m.pos.Y - 14}, 8, 60, rgb(0xe040a0), 0.5, 2, 120)
}

// bossDown: his last point of life.
func (g *Game) bossDown() {
	b := g.boss
	b.phase, b.t = bpDying, 0
	b.clearFx(true)
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, bossDieT)
	g.flash = math.Max(g.flash, 0.5)
	g.points += g.killVal(500)
	g.bossBanner(b.def.name+" HA CAÍDO", "", 2.8)
}

func (g *Game) bossDying(dt float64) {
	b := g.boss
	if b.t < bossDieT-0.4 {
		g.burst(Vec{b.pos.X + (b.rng.Float64()-0.5)*40, b.pos.Y - 20 - b.rng.Float64()*40}, 3, 90, rgb(0xf0e040), 0.7, 2, 40)
		g.burst(Vec{b.pos.X + (b.rng.Float64()-0.5)*40, b.pos.Y - 20 - b.rng.Float64()*40}, 3, 90, rgb(0xe040a0), 0.7, 2, 40)
	}
	if b.t >= bossDieT {
		g.bossFinish()
	}
}

// bossFinish: the DJ is beaten: the party is complete (what killing the last guest does) and the run goes back to normal.
func (g *Game) bossFinish() {
	b := g.boss
	if b.won {
		return
	}
	b.won, b.phase = true, bpDone
	if b.dj != nil {
		b.dj.dead = true
		b.dj.icon = ""
		g.djDead = true
	}
	g.bossRun = bossRun{} // the defeats go back to normal
	g.bossArena = false   // (the party is over: the arena stays as it is, nothing new is added any more)
	g.completeLevel()
}

// ---- the blows of the boss ---------------------------------------------------------------------------------------

// bossHurt: a blow of the boss lands on player pl: the first one knocks him back (2 s of immunity), the second
// kills (the same rule as Satan's skeleton). src: where it came from; atk: which attack (for Murrey's hint).
func (g *Game) bossHurt(pl *Player, src Vec, atk bossAtk) {
	b := g.boss
	if b == nil || pl == nil || pl.dead || b.phase != bpFight {
		return
	}
	i := g.playerIndex(pl)
	if b.immT[i] > 0 {
		return
	}
	g.bossRun.lastAtk = int(atk)
	b.hits[i]++
	g.snd.Play("stab")
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.3)
	g.flash = math.Max(g.flash, 0.2)
	if b.hits[i] >= 2 {
		g.withPlayer(pl, func() { g.die("El DJ te ha mandado a la cola del guardarropa") })
		return
	}
	b.immT[i] = bossImmT
	pl.knockT = 0.5
	g.bossPush(pl, src, 22)
	g.burst(Vec{pl.pos.X, pl.pos.Y - 16}, 22, 90, rgb(0xe040a0), 0.8, 2, 120)
	g.burst(Vec{pl.pos.X, pl.pos.Y - 16}, 12, 70, rgb(0xf0e040), 0.6, 2, -40)
	g.bossBanner("¡TE HA DADO!", "Otro golpe y te quedas fuera", 2.6)
}

// bossLost: called by lose() when the party is lost (every player is out): a defeat against the boss counts for Murrey and
// for the gentler boss. A death before he came down is a normal one (the party loads again, nothing counts).
func (g *Game) bossLost() {
	b := g.boss
	if b == nil || b.won || b.lost {
		return
	}
	b.lost = true
	if b.phase >= bpJump {
		g.bossRun.defeats++
	}
}

// ---- the teleport (hell_v2.go style) ----------------------------------------------------------------------------------------

// bossStartTele: smoke and a mark: he will be somewhere else in a moment (nothing hurts him meanwhile, he hurts nobody).
func (g *Game) bossStartTele() {
	b := g.boss
	b.streak, b.sinceTp = 0, 0
	b.tpFrom = b.pos
	b.tpTo = g.bossPickSpot()
	b.teleN++
	b.clearFx(false)
	b.st, b.stT = bsTele, 0
	b.path = nil
	b.prot, b.shieldT = 0, 0
	g.snd.Play("whoosh")
	g.burst(Vec{b.pos.X, b.pos.Y - 30}, 20, 70, rgb(0xe83aa8), 0.8, 3, -30)
	g.burst(Vec{b.pos.X, b.pos.Y - 30}, 14, 60, rgb(0x18d8e8), 0.8, 3, -30)
}

// bossTeleHidden: he is gone (dissolved, not yet back).
func (b *bossState) teleHidden() bool {
	return b.phase == bpFight && b.st == bsTele && b.stT >= bossTeleDis && b.stT < bossTeleT-0.15
}

// bossTeleTick: the teleport in course: the smoke eats him, the mark shows where he will stand, he appears.
func (g *Game) bossTeleTick(dt float64) {
	b := g.boss
	switch {
	case b.stT < bossTeleDis:
		g.burst(Vec{b.tpFrom.X + (b.rng.Float64()-0.5)*20, b.tpFrom.Y - 20 - b.rng.Float64()*40}, 2, 40, rgb(0xe83aa8), 0.7, 3, -30)
	case b.stT < bossTeleT-0.15:
		b.pos = b.tpTo // he is already there, unseen
	}
	if b.stT >= bossTeleT {
		b.pos = b.tpTo
		b.st, b.stT = bsMove, 0
		b.gap = 0.9
		b.path = nil
		g.bossFace()
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.25)
		g.burst(Vec{b.pos.X, b.pos.Y - 4}, 22, 100, rgb(0xf0e6d0), 0.6, 2, 60)
		g.burst(Vec{b.pos.X, b.pos.Y - 30}, 14, 70, rgb(0xe83aa8), 0.8, 3, -20)
	}
}

// bossPickSpot: where he will appear: free floor of the arena, not by the booth, not on top of a player (90 to 240 px from the
// nearest one), away from where he is.
func (g *Game) bossPickSpot() Vec {
	b := g.boss
	a := b.def.arena.Grow(-40)
	zone := b.def.stage.Grow(28)
	near := func(q Vec) float64 {
		d := 1e9
		for _, pl := range g.bossTargets() {
			d = math.Min(d, dist(pl.pos, q))
		}
		return d
	}
	best, bd := b.def.land, -1.0
	for i := 0; i < 120; i++ {
		q := Vec{a.X + b.rng.Float64()*a.W, a.Y + b.rng.Float64()*a.H}
		if q.Y < bossMinY || !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || zone.Has(q.X, q.Y) {
			continue
		}
		dp, dh := near(q), dist(q, b.pos)
		if dp >= 90 && dp <= 240 && dh >= 80 {
			return q
		}
		if dp >= 60 && dp > bd {
			best, bd = q, dp
		}
	}
	return best
}
