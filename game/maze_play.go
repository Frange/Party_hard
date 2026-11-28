package game

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LABERINTONTO, the rules (v1.9.3). The party is a normal one of the list; what is different:
//   - OBJECTIVE: the DJ stands on his stage at the exit (clearing B). Killing him wins the party; the others are optional.
//     He takes several blows (mazeDJLife, more with two players) and every blow leaves him armoured for a moment.
//   - EVERYBODY AGAINST YOU: the guests are hunters (chase_crowd.go). They sleep in WAVES by zone (how far their corridor
//     is from the entrance): wave 0 wakes 5 s after the start, the others when somebody gets near their zone (or by
//     the clock), and all of them when you come within reach of the DJ (he shouts for help). The security guards keep their
//     own patrols and see you as always.
//   - THREE HEARTS per player: a blow of a hunter takes one (and 1.6 s of immunity); the last one kills. A medikit gives one
//     back, a flashlight widens the circle of light for a while.
//   - SHORTCUTS: some hedges are gates; they open when the pack that guards them is dead.
//   - No police, no ambulance, nobody new arrives, no random events (the maze is its own trouble).
// The fog is maze_fog.go. All the state lives in g.maze (nil in every other party).
// ---------------------------------------------------------------------------

const (
	mazeHearts      = 3     // v1.9.205: three again (v1.9.204 had five); the hunters are fiercer instead
	mazeImmT        = 1.6   // immunity after a blow
	mazeDJLife1     = 6     // blows the DJ takes with one player
	mazeDJLife2     = 9     // ...and with two
	mazeDJArmT      = 0.55  // after a blow the DJ is armoured this long
	mazeWave0       = 3.0   // seconds until the first wave wakes
	mazeWaveGap     = 28.0  // the later waves wake by the clock this many seconds apart
	mazeAmbushDist  = 170.0 // the DJ calls everybody when a player is this close
	mazeLightR      = 84.0  // radius of the circle of light
	mazeLightFlashR = 124.0 // ...with the flashlight
	mazeFlashT      = 45.0  // seconds the flashlight lasts
	mazeGateGroup   = 4     // hunters that guard a gate
	mazeGates       = 3
	mazeChase1      = 5 // hunters on the chase at once with one player
	mazeChase2      = 7 // ...and with two
)

// pickups
const (
	mpFlash = iota // a flashlight
	mpKit          // a medikit
)

type mazePick struct {
	kind int
	pos  Vec
	got  bool
}

type mazeGate struct {
	r     Rect // the hedge that closes it
	open  bool
	group []*Guest
	img   *ebiten.Image // the hedge that is drawn while it is closed
}

type mazeState struct {
	m       *mazeGrid
	crowd   *chaseCrowd
	distA   [mzRows][mzCols]int
	maxD    int
	waveOn  [mazeZones]bool
	t       float64
	progr   int // the farthest any player has got along the corridors (cells from the entrance)
	hp      [2]int
	imm     [2]float64
	flashT  [2]float64 // seconds of flashlight left, per player
	dj      *Guest
	djHP    int
	djMax   int
	djArm   float64
	djHit   float64 // flash of the DJ after a blow
	ambush  bool
	gates   []*mazeGate
	picks   []*mazePick
	guestZ  map[*Guest]int
	waveMsg [mazeZones]bool
	introT  float64 // seconds left of the objective card (0 = none); the game is held while it shows
	introAt float64 // seconds shown
}

// mazeOn: the party in course is a maze.
func (g *Game) mazeOn() bool {
	return g.maze != nil && g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.maze != nil
}

// mazeFresh: loadLevel asks for the definition to play; the maze is a new one every time (a new seed).
func (g *Game) mazeFresh(def *LevelDef) *LevelDef {
	if def == nil || def.Icon != mazeIcon || def.maze == nil {
		return def
	}
	nd := mazeDef(newMaze(mazeSeedNext()))
	nd.Icon = mazeIcon
	return nd
}

// mazeSetup: the end of loadLevel. Arms the maze (or clears it in every other party).
func (g *Game) mazeSetup() {
	g.maze = nil
	if g.lvl == nil || g.lvl.Def == nil || g.lvl.Def.maze == nil || g.fromEditor {
		return
	}
	m := g.lvl.Def.maze
	s := &mazeState{m: m, guestZ: map[*Guest]int{}}
	s.distA = m.dist(m.a[0], m.a[1])
	for j := range s.distA {
		for i := range s.distA[j] {
			s.maxD = maxI(s.maxD, s.distA[j][i])
		}
	}
	for i := range s.hp {
		s.hp[i] = mazeHearts
	}
	s.crowd = newChaseCrowd(chaseCfg{
		Speed: 50, See: 150, Hear: 135, Shout: 210, Reach: 22, // v1.9.205: they come at you (speed 40 -> 50, longer ears, shorter pauses)
		WindT: 0.5, StrikeT: 0.15, RecoverT: 1.0, HitR: 17, MaxStrike: 4, GiveUp: 12, EnrolGap: 1.5,
		MaxChase: func() int { // never the whole party at once (v1.9.205: more of them)
			if g.is2P() {
				return mazeChase2
			}
			return mazeChase1
		},
		Awake: func(z int) bool { return z >= 0 && z < mazeZones && s.waveOn[z] },
		Hit:   func(p *Player, from Vec, gu *Guest) { g.mazeHit(p, from) },
	})
	g.maze = s
	for _, gu := range g.guests {
		if gu.perf == "dj" {
			s.dj = gu
			continue
		}
		if gu.perf != "" || gu.py != nil {
			continue
		}
		ci, cj := mazeCellAt(gu.pos)
		z := mazeZones - 1
		if ci >= 0 {
			z = m.zoneOf(ci, cj, &s.distA, s.maxD)
		}
		s.guestZ[gu] = z
		s.crowd.add(gu, z)
	}
	s.djMax = mazeDJLife1
	if g.is2P() {
		s.djMax = mazeDJLife2
	}
	s.djHP = s.djMax
	g.mazeSetGates(s)
	g.mazePlacePicks(s)
	g.mazeDebugSetup(s)
}

// mazeDebugSetup: the debug flags -mazeat and -mazewaves.
func (g *Game) mazeDebugSetup(s *mazeState) {
	if *mazeWavesF {
		for z := range s.waveOn {
			s.waveOn[z] = true
		}
	}
	defer func() {
		var p2 Vec
		if _, err := fmt.Sscanf(*mazeP2AtF, "%f,%f", &p2.X, &p2.Y); err == nil && g.p2 != nil {
			g.p2.pos = g.lvl.NearestFree(p2)
		}
	}()
	at := *mazeAtF
	if at == "" {
		return
	}
	var pos Vec
	switch at {
	case "dj":
		pos = Vec{s.dj.pos.X - 6, s.dj.pos.Y + 52}
	case "mid":
		pos = mazeCellCentre(mzCols/2, mzRows/2)
	default:
		if _, err := fmt.Sscanf(at, "%f,%f", &pos.X, &pos.Y); err != nil {
			return
		}
	}
	pos = g.lvl.NearestFree(pos)
	for k, p := range g.players() {
		if p != nil {
			p.pos = Vec{pos.X + float64(k)*14, pos.Y}
		}
	}
}

// mazeSetGates: a pack of hunters guards every gate (the nearest ones that are not in the first wave).
func (g *Game) mazeSetGates(s *mazeState) {
	for _, r := range s.m.gateRects() {
		gt := &mazeGate{r: r}
		c := Vec{r.X + r.W/2, r.Y + r.H/2}
		type cand struct {
			gu *Guest
			d  float64
		}
		var cs []cand
		for gu := range s.guestZ {
			if !gu.out() {
				cs = append(cs, cand{gu, dist(gu.pos, c)})
			}
		}
		for k := 0; k < mazeGateGroup && len(cs) > 0; k++ {
			b := 0
			for i := range cs {
				if cs[i].d < cs[b].d {
					b = i
				}
			}
			gt.group = append(gt.group, cs[b].gu)
			cs = append(cs[:b], cs[b+1:]...)
		}
		gt.img = s.m.gatePatch(r)
		s.gates = append(s.gates, gt)
	}
}

// mazePlacePicks: two flashlights and two medikits in dead ends far from the entrance (the seed decides which).
func (g *Game) mazePlacePicks(s *mazeState) {
	m := s.m
	rng := rand.New(rand.NewSource(m.seed ^ 0x3c6ef372))
	var dead [][2]int
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			if m.degree(i, j) == 1 && s.distA[j][i] >= s.maxD/4 && !inClear(m, i, j) {
				dead = append(dead, [2]int{i, j})
			}
		}
	}
	rng.Shuffle(len(dead), func(a, b int) { dead[a], dead[b] = dead[b], dead[a] })
	kinds := []int{mpFlash, mpKit, mpKit, mpFlash}
	for k, c := range dead {
		if k >= len(kinds) {
			break
		}
		s.picks = append(s.picks, &mazePick{kind: kinds[k], pos: mazeCellCentre(c[0], c[1])})
	}
}

// ---- the frame -------------------------------------------------------------------------------------------------

// mazeTick: every frame of the party.
func (g *Game) mazeTick(dt float64) {
	s := g.maze
	if s == nil || g.mode != ModePlay {
		return
	}
	s.t += dt
	for i := range s.imm {
		if s.imm[i] > 0 {
			s.imm[i] -= dt
		}
		if s.flashT[i] > 0 {
			s.flashT[i] -= dt
		}
	}
	if s.djArm > 0 {
		s.djArm -= dt
	}
	if s.djHit > 0 {
		s.djHit -= dt
	}
	// how far the players got
	for _, p := range g.players() {
		if p == nil || p.dead {
			continue
		}
		if ci, cj := mazeCellAt(p.pos); ci >= 0 && s.distA[cj][ci] > s.progr {
			s.progr = s.distA[cj][ci]
		}
	}
	// the waves
	for z := 0; z < mazeZones; z++ {
		if s.waveOn[z] {
			continue
		}
		byClock := s.t >= mazeWave0+float64(z)*mazeWaveGap
		byWalk := z > 0 && s.progr >= z*(s.maxD+1)/mazeZones-3
		if byClock || byWalk || (s.ambush && z > 0) {
			s.waveOn[z] = true
			if z > 0 && !s.waveMsg[z] {
				s.waveMsg[z] = true
				g.say("Se oyen pasos detrás de los setos...")
			}
		}
	}
	// the DJ shouts when somebody reaches him
	if s.dj != nil && !s.dj.out() && !s.ambush {
		for _, p := range g.players() {
			if p != nil && !p.dead && dist(p.pos, s.dj.pos) < mazeAmbushDist {
				s.ambush = true
				for z := range s.waveOn {
					s.waveOn[z] = true
				}
				s.dj.icon, s.dj.iconT = "!!!", 2
				g.snd.Play("alert")
				g.say("¡El DJ ha dado la alarma!")
				break
			}
		}
	}
	s.crowd.tick(g, dt)
	g.mazeGatesTick(s)
	g.mazePicksTick(s)
}

// mazeGuestUpdate: the hook of updateGuest. True = the guest is a hunter now and took the frame.
func (g *Game) mazeGuestUpdate(gu *Guest, dt float64) bool {
	s := g.maze
	if s == nil || g.mode != ModePlay {
		return false
	}
	return s.crowd.step(g, gu, dt)
}

// mazeHit: a blow of a hunter lands on a player.
func (g *Game) mazeHit(p *Player, from Vec) {
	s := g.maze
	if s == nil || p == nil || p.dead || g.safeFrom(p) {
		return
	}
	i := minI(maxI(p.idx, 0), 1)
	if s.imm[i] > 0 {
		return
	}
	s.hp[i]--
	s.imm[i] = mazeImmT
	g.snd.Play("stab")
	g.shake = math.Max(g.shake, 0.3)
	g.flash = math.Max(g.flash, 0.15)
	d := math.Max(1, dist(p.pos, from))
	for _, k := range []float64{20, 12, 6} {
		np := Vec{p.pos.X + (p.pos.X-from.X)/d*k, p.pos.Y + (p.pos.Y-from.Y)/d*k}
		if !g.lvl.SolidP(np.X, np.Y) && g.lvl.Free(np) {
			p.pos = np
			break
		}
	}
	p.knockT = 0.3
	g.burst(Vec{p.pos.X, p.pos.Y - 12}, 12, 70, rgb(0xb01818), 0.5, 2, 200)
	if s.hp[i] <= 0 {
		g.withPlayer(p, func() { g.die("Los invitados te han acorralado en el laberinto") })
	}
}

// mazeDJHurt: the hook of killGuest. True = the blow did not kill the DJ (he takes it, armoured for a moment).
func (g *Game) mazeDJHurt(gu *Guest) bool {
	s := g.maze
	if s == nil || gu != s.dj || s.djHP <= 0 {
		return false
	}
	if s.djArm > 0 {
		return true
	}
	s.djHP--
	if s.djHP <= 0 {
		return false // the last one: he falls
	}
	s.djArm, s.djHit = mazeDJArmT, 0.3
	g.snd.Play("thud")
	g.burst(Vec{gu.pos.X, gu.pos.Y - 14}, 10, 60, rgb(0xf0d85a), 0.4, 2, 120)
	if s.djHP == s.djMax-1 {
		g.say("¡El DJ aguanta! Sigue dándole")
	}
	if !s.ambush {
		s.ambush = true
		for z := range s.waveOn {
			s.waveOn[z] = true
		}
	}
	return true
}

// mazeDone: the DJ of the maze is dead.
func (g *Game) mazeDone() bool {
	return g.mazeOn() && g.maze.dj != nil && g.maze.dj.out()
}

// mazeCheckDone: the party is won when the DJ is dead (the others are optional).
func (g *Game) mazeCheckDone() {
	s := g.maze
	if s == nil || g.mode != ModePlay || s.dj == nil || !s.dj.out() {
		return
	}
	if !g.slowBegin() {
		g.completeLevel()
	}
}

// ---- gates and pickups ------------------------------------------------------------------------------------------

func (g *Game) mazeGatesTick(s *mazeState) {
	for _, gt := range s.gates {
		if gt.open {
			continue
		}
		alive := 0
		for _, gu := range gt.group {
			if !gu.out() {
				alive++
			}
		}
		if alive == 0 {
			gt.open = true
			g.lvl.removeSolid(Wall{gt.r, WallVoid})
			g.snd.Play("whoosh")
			g.burst(Vec{gt.r.X + gt.r.W/2, gt.r.Y + gt.r.H/2}, 22, 80, rgb(0x4a8a38), 0.7, 3, 100)
			g.say("Se ha abierto un atajo entre los setos")
		}
	}
}

func (g *Game) mazePicksTick(s *mazeState) {
	for _, pk := range s.picks {
		if pk.got {
			continue
		}
		for _, p := range g.players() {
			if p == nil || p.dead || dist(p.pos, pk.pos) > 13 {
				continue
			}
			i := minI(maxI(p.idx, 0), 1)
			switch pk.kind {
			case mpFlash:
				for k := range s.flashT {
					s.flashT[k] = mazeFlashT // the light is for the whole team
				}
				g.say("¡Linterna! Ves mucho más lejos un rato")
			case mpKit:
				if s.hp[i] >= mazeHearts {
					continue // already full: it stays for later
				}
				s.hp[i]++
				g.say("Botiquín: un corazón más")
			}
			pk.got = true
			g.snd.Play("spark")
			break
		}
	}
}

// removeSolid: a wall of the level falls (the gate of a maze): its solids, its sight line and the navigation grid.
func (l *Level) removeSolid(w Wall) {
	wr := wallFoot(w)
	drop := func(rs []Rect) []Rect {
		out := rs[:0]
		for _, r := range rs {
			if r != wr {
				out = append(out, r)
			}
		}
		return out
	}
	l.solidsP, l.solidsN, l.sight = drop(l.solidsP), drop(l.solidsN), drop(l.sight)
	ws := l.Walls[:0:0]
	for _, x := range l.Walls {
		if x.R != w.R {
			ws = append(ws, x)
		}
	}
	l.Walls = ws
	l.initNav()
}

// mazeRadius: the radius of the light round a player now.
func (g *Game) mazeRadius(p *Player) float64 {
	s := g.maze
	if s == nil {
		return mazeLightR
	}
	if s.flashT[minI(maxI(p.idx, 0), 1)] > 0 {
		return mazeLightFlashR
	}
	return mazeLightR
}
