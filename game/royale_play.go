package game

import (
	"flag"
	"fmt"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BATTLE ROYAL, the rules (v1.9.204, v1.9.205). royaleCount people on the plaza; everybody hits the nearest one (a guest or you); the
// last one standing wins. Three hearts per player (a blow of a guest takes one, 1.2 s of immunity); a blow of yours kills the guest it lands on.
// No police, no ambulance, nobody arrives. With two players, when only the two of them are left a DUEL starts (royale_duel.go).
//
// PERFORMANCE: the guests do not use the normal guest brain (updateGuest returns at the hook): a small fixed machine in
// royale_ai.go on top of a spatial hash (royGrid: 24 px cells rebuilt once per frame, no allocation) and a budget of
// royBudget target decisions per frame. The state lives in g.royale (nil in every other party).
// ---------------------------------------------------------------------------

const (
	royHearts    = 3
	royImmT      = 1.2
	royCell      = 24.0
	royCols      = 40
	royRows      = 23
	royBudget    = 48   // target decisions per frame
	royReach     = 17.0 // a guest starts a blow this close
	royHitR      = 24.0 // ...and it lands within this
	royNearR     = 170.0
	royPool      = 80   // distinct characters shared by the crowd (the sprites are built once each)
	royHitChance = 0.85 // a blow lands this often (the rest are dodged or blocked)
	royHPMin     = 16   // hits a guest takes before he falls: 16 to 20 (600 people last about a minute, not seconds)
	royHPVar     = 5
	royFewLeft   = 20   // this few left: everybody knows where everybody is and goes straight for them
	royWindMin   = 0.12 // the wind-up of a blow: no hesitation
	royWindVar   = 0.12
	royRecMin    = 0.35 // ...and the recovery
	royRecVar    = 0.25
)

type royMem struct {
	gu     *Guest
	idx    int32
	hp     int
	st     int8 // 0 walking, 1 winding up, 2 recovering
	t, dec float64
	stun   float64
	windT  float64
	recT   float64
	still  float64
	wander float64
	tgt    *royMem
	tp     *Player
	wp     Vec
	kv     Vec
	spd    float64
	ref    Vec
	refT   float64
	sideN  int     // sidesteps in a row without getting anywhere
	walkOK float64 // seconds walked freely since
	busyAt float64 // royaleState.t when he last fought / was stunned (the tests)
	hunt   float64 // seconds he stays on his target player whatever is nearer (the "chicken" rule)
}

type royaleState struct {
	mems     []royMem
	head     [royCols * royRows]int32
	nxt      []int32
	rng      *rand.Rand
	budget   int
	start    int
	alive    int
	hp       [2]int
	imm      [2]float64
	t        float64
	introT   float64
	introAt  float64
	duel     royDuel
	maxStill float64 // the longest any walking guest stood still (tests)
	hide     royHide // the "chicken" rule: whoever hides in a corner gets ten guests on him (royale_hide.go)
}

func (g *Game) royaleOn() bool {
	return g.royale != nil && g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.Title == royaleTitle
}

// royaleLevelNow: the level built is the ROYALE (true during the load, before the state exists).
func (g *Game) royaleLevelNow() bool {
	return g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.Title == royaleTitle
}

// royaleSetup: the end of loadLevel. Arms the party (or clears it in every other one).
var royaleCountF = flag.Int("royalecount", 0, "debug: people of the ROYALE (default royaleCount), for the benchmarks")

var royaleAtF = flag.String("royaleat", "", "debug: where the player starts in the BATTLE ROYAL: x,y (captures of the chicken rule)")

func (g *Game) royaleSetup() {
	n := royaleCount
	if *royaleCountF != 0 {
		n = maxI(0, *royaleCountF) // -1 = nobody: straight to the duel (captures)
	}
	g.royaleSetupN(n)
}

func (g *Game) royaleSetupN(n int) {
	g.royale = nil
	if g.lvl == nil || g.lvl.Def == nil || g.lvl.Def.Title != royaleTitle || g.fromEditor {
		return
	}
	s := &royaleState{rng: rand.New(rand.NewSource(int64(g.levelIdx)*7919 + 31)), hp: [2]int{royHearts, royHearts}}
	g.guests, g.guards, g.cops, g.animals, g.bodies, g.weapons = nil, nil, nil, nil, nil, nil
	var pool []*CharSet
	var names []string
	for i := 0; i < royPool; i++ {
		cs, nm := g.newGuestCS()
		pool = append(pool, cs)
		names = append(names, nm)
	}
	s.mems = make([]royMem, n)
	s.nxt = make([]int32, n)
	for i := 0; i < n; i++ {
		var pos Vec
		for tries := 0; tries < 30; tries++ {
			pos = g.lvl.RandomRoam(s.rng)
			if dist(pos, g.lvl.Def.Start) > 90 && g.lvl.Free(pos) {
				break
			}
		}
		pos = g.lvl.NearestFree(pos)
		k := i % royPool
		gu := &Guest{pos: pos, dir: Dir(s.rng.Intn(4)), cs: pool[k], name: names[k], style: s.rng.Intn(4), off: s.rng.Float64() * 6, state: gIdle, role: i % 2, keep: true}
		m := &s.mems[i]
		*m = royMem{gu: gu, idx: int32(i), hp: royHPMin + s.rng.Intn(royHPVar), dec: s.rng.Float64() * 0.3, spd: 48 + s.rng.Float64()*16}
		gu.roy = m
		g.guests = append(g.guests, gu)
	}
	s.alive = n
	s.hide.fightAt = [2]float64{-100, -100}
	g.royale = s
	g.total = n
	g.royaleWallOnce()
	var ax, ay float64
	if n, _ := fmt.Sscanf(*royaleAtF, "%f,%f", &ax, &ay); n == 2 && g.p != nil {
		g.p.pos = royClampVec(Vec{ax, ay})
	}
	g.royaleGrid()
}

// royaleGrid: rebuild the spatial hash with the guests that are on their feet.
func (g *Game) royaleGrid() {
	s := g.royale
	for i := range s.head {
		s.head[i] = -1
	}
	for i := range s.mems {
		m := &s.mems[i]
		if m.gu.out() {
			continue
		}
		c := royCellOf(m.gu.pos)
		s.nxt[i] = s.head[c]
		s.head[c] = int32(i)
	}
}

func royCellOf(p Vec) int {
	cx, cy := int(p.X/royCell), int(p.Y/royCell)
	if cx < 0 {
		cx = 0
	} else if cx >= royCols {
		cx = royCols - 1
	}
	if cy < 0 {
		cy = 0
	} else if cy >= royRows {
		cy = royRows - 1
	}
	return cy*royCols + cx
}

// royNearest: the nearest living guest to pos within r (not self); nil if none.
func (s *royaleState) nearest(pos Vec, r float64, self *royMem) (*royMem, float64) {
	cx0, cy0 := int((pos.X-r)/royCell), int((pos.Y-r)/royCell)
	cx1, cy1 := int((pos.X+r)/royCell), int((pos.Y+r)/royCell)
	if cx0 < 0 {
		cx0 = 0
	}
	if cy0 < 0 {
		cy0 = 0
	}
	if cx1 >= royCols {
		cx1 = royCols - 1
	}
	if cy1 >= royRows {
		cy1 = royRows - 1
	}
	var best *royMem
	bd := r * r
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			for i := s.head[cy*royCols+cx]; i >= 0; i = s.nxt[i] {
				m := &s.mems[i]
				if m == self || m.gu.out() {
					continue
				}
				dx, dy := m.gu.pos.X-pos.X, m.gu.pos.Y-pos.Y
				if d := dx*dx + dy*dy; d < bd {
					best, bd = m, d
				}
			}
		}
	}
	return best, math.Sqrt(bd)
}

// royaleTick: every frame of the party, once, before the guests move.
func (g *Game) royaleTick(dt float64) {
	s := g.royale
	if s == nil || g.mode != ModePlay {
		return
	}
	s.t += dt
	for i := range s.imm {
		if s.imm[i] > 0 {
			s.imm[i] -= dt
		}
	}
	n := 0
	for i := range s.mems {
		if !s.mems[i].gu.out() {
			n++
		}
	}
	s.alive = n
	s.budget, s.start = royBudget, (s.start+37)%maxI(1, len(s.mems))
	g.royaleGrid()
	g.royaleHideTick(dt)
	g.royaleEndTick(dt)
}

// royaleEndTick: win, duel.
func (g *Game) royaleEndTick(dt float64) {
	s := g.royale
	if s.duel.on {
		g.royaleDuelTick(dt)
		return
	}
	if s.alive > 0 {
		return
	}
	alive := 0
	for _, p := range g.players() {
		if p != nil && !p.dead {
			alive++
		}
	}
	if alive == 2 {
		g.royaleDuelStart()
		return
	}
	if alive >= 1 && !g.slow.active {
		g.royaleWin()
	}
}

func (g *Game) royaleWin() {
	if g.mode != ModePlay || g.slow.active {
		return
	}
	if !g.slowBegin() {
		g.completeLevel()
	}
}

// royaleHit: a blow of a guest lands on a player.
func (g *Game) royaleHit(p *Player, from Vec) {
	s := g.royale
	if s == nil || p == nil || p.dead || g.safeFrom(p) || s.duel.on {
		return
	}
	i := minI(maxI(p.idx, 0), 1)
	if s.imm[i] > 0 {
		return
	}
	s.hide.fightAt[i] = s.t
	s.hp[i]--
	s.imm[i] = royImmT
	g.snd.Play("stab")
	g.shake = math.Max(g.shake, 0.2)
	g.royaleKnock(p, from, 18)
	p.knockT = 0.25
	g.burst(Vec{p.pos.X, p.pos.Y - 12}, 8, 70, rgb(0xb01818), 0.4, 2, 200)
	if s.hp[i] <= 0 {
		g.withPlayer(p, func() { g.die("Te han eliminado en el Battle Royal") })
	}
}

// royaleSlide: from pos, move up to k px along (ux,uy) in short steps and stop at the last good spot: a solid, the nav grid
// or the end of the enclosure stops it (checking only the end point let a long push jump over a thin wall: the bug where the
// main character left the plaza).
func (g *Game) royaleSlide(pos Vec, ux, uy, k float64) Vec {
	cur := pos
	for done := 0.0; done < k; {
		st := math.Min(3, k-done)
		np := Vec{cur.X + ux*st, cur.Y + uy*st}
		if !royInside(np) || g.lvl.SolidP(np.X, np.Y) || !g.lvl.Free(np) {
			break
		}
		cur, done = np, done+st
	}
	return royClampVec(cur)
}

// royaleKnock: push a player k px away from a point, as far as the floor is free.
func (g *Game) royaleKnock(p *Player, from Vec, k float64) {
	d := math.Max(1, dist(p.pos, from))
	p.pos = g.royaleSlide(p.pos, (p.pos.X-from.X)/d, (p.pos.Y-from.Y)/d, k)
}

// royaleKill: the guest falls (light: a body, a spot of blood, a few drops). byPlayer = a blow of yours.
func (g *Game) royaleKill(gu *Guest, byPlayer bool) {
	if gu.out() {
		return
	}
	gu.dead, gu.icon = true, ""
	g.bodies = append(g.bodies, &Body{pos: gu.pos, cs: gu.cs, dir: gu.dir, fallT: 0.45, born: g.time})
	if len(g.decals) < 120 {
		g.decals = append(g.decals, Decal{pos: gu.pos, kind: 0, r: 8 + float64(len(g.bodies)%4)})
	}
	g.burst(Vec{gu.pos.X, gu.pos.Y - 12}, 5, 70, rgb(0xb01818), 0.5, 2, 220)
	if byPlayer {
		g.snd.Play("stab")
		g.kills++
		g.points += g.killVal(30)
		g.stat("kills", 1)
	}
	if s := g.royale; s != nil && s.alive > 0 {
		s.alive--
		if s.alive == 0 && !s.duel.on {
			g.royaleEndTick(0)
		}
	}
}

// royaleHeartsRect: the box of the hearts of player i, bottom right, 16 px from the edges (the maze box, three hearts wide).
func royaleHeartsRect(i int) Rect {
	w := royHearts*mazeHeartW*mazeHeartS + (royHearts-1)*mazeHeartGap + 2*mazeBoxPad
	h := 8*mazeHeartS + 2*mazeBoxPad
	return R(screenW-16-w, screenH-16-h-float64(i)*(h+mazeBoxGap), w, h)
}

// royaleHearts: the hearts of every player, bottom right (the maze box).
func (g *Game) royaleHearts(dst *ebiten.Image) {
	g.royaleMarkers(dst) // the big J1 / J2 marker of each player, over the crowd (royale_marker.go)
	s := g.royale
	if s == nil || g.mode == ModeMenu || thumbMode || g.bandOn() {
		return
	}
	for i, p := range g.players() {
		if p == nil {
			continue
		}
		b := royaleHeartsRect(i)
		fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 175))
		edge := rgba(0x6a5a9a, 190)
		if i == 1 {
			edge = rgba(0xc85a6a, 190)
		}
		fillRect(dst, b.X, b.Y, b.W, 1, edge)
		fillRect(dst, b.X, b.Y+b.H-1, b.W, 1, edge)
		fillRect(dst, b.X, b.Y, 1, b.H, edge)
		fillRect(dst, b.X+b.W-1, b.Y, 1, b.H, edge)
		for k := 0; k < royHearts; k++ {
			x := b.X + mazeBoxPad + float64(k)*(mazeHeartW*mazeHeartS+mazeHeartGap)
			col := rgb(0xe83a58)
			if k >= s.hp[minI(i, 1)] {
				col = rgb(0x3a2a3a)
			} else if s.imm[minI(i, 1)] > 0 && int(g.time*10)%2 == 0 {
				col = rgb(0xffb0c0)
			}
			for r, row := range mazeHeartRows {
				for c := 0; c < len(row); c++ {
					if row[c] == '#' {
						fillRect(dst, x+float64(c)*mazeHeartS, b.Y+mazeBoxPad+float64(r)*mazeHeartS, mazeHeartS, mazeHeartS, col)
					}
				}
			}
		}
	}
}
