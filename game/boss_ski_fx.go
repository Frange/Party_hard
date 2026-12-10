package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The attacks of DJ VENTISCA (boss_ski.go). Every one has a WARNING of its own (marks on the floor, never under 1 s), then the
// attack, then he is dizzy; their state lives in skiFx (bossState.fx). The table bossAttacks (boss_attacks.go) gets their rows
// here (init), and the hooks of the row of the boss (tick, items, clear, jump) make them move, hurt and be drawn.
//
//	baSnowballs  a few lanes (red, with arrows at the edge they come from) and a snowball rolls down each, growing; no lane is on
//	             top of you, so a step is enough. On the snow you slide: leave in time.
//	baAvalanche  columns of the floor go dark (1.3 s, darker and darker) and the slab of snow falls on them; the rest is free.
//	baIceBlast   blue circles close (the first one is on you until the last moment), then they freeze with a blow; the ice that is
//	             left (bossIceAt) makes whoever steps on it slide like on a rink, for 9 s.
//	baSnowmen    "!" where they come out; snowmen walk at you: one blow kills them, they do not count towards winning.
//	baSlalom     a red rail from him to the edge (it follows you, then stops); he skis down it and crashes into a snow bank: dizzy 2 s.
// ---------------------------------------------------------------------------

const (
	skiBallSpeed   = 200.0
	skiBallR0      = 8.0
	skiBallR1      = 16.0
	skiLaneHalf    = 20.0 // half the width of a lane (the mark)
	skiLaneEvery   = 0.45 // seconds between two balls of an attack
	skiColW        = 56.0 // width of a column of the avalanche
	skiColFall     = 0.9  // the slab stays on the floor this long
	skiBlastR      = 44.0
	skiIceLife     = 9.0 // the patches of ice last this long
	skiIceFade     = 1.5
	skiSlalomSpeed = 250.0
	skiSlalomHalf  = 22.0
	skiSnowmanLife = 10.0
)

// the numbers of each phase of the fight: snowballs, columns, circles of ice, snowmen
var skiParams = [3]struct{ balls, cols, blasts, men int }{{3, 3, 2, 2}, {4, 4, 2, 3}, {5, 5, 3, 3}}

type skiLane struct {
	y     float64
	dir   float64 // +1 comes from the left, -1 from the right
	delay float64 // seconds after the attack begins
	fired bool
}

type skiBall struct {
	pos  Vec
	dir  float64
	r    float64
	hurt [2]bool
	t    float64
}

type skiCol struct {
	x    float64 // centre
	fell float64 // seconds since the slab fell (-1: not yet)
	hurt [2]bool
}

type skiBlast struct {
	pos      Vec
	frozen   bool
	t        float64 // seconds since it froze
	follows  bool    // the circle that is on a player until the last moment
	followOf int     // which player
}

type skiPatch struct {
	pos   Vec
	until float64 // g.time
}

type skiBank struct {
	pos Vec
	t   float64
}

type skiFx struct {
	lanes  []skiLane
	balls  []*skiBall
	cols   []skiCol
	blasts []skiBlast
	ice    []skiPatch
	// the slalom
	slDir   float64 // angle of the rail
	slLen   float64 // how far the rail goes
	slOn    bool
	slMoved float64
	slHurt  [2]bool
	bank    *skiBank
}

// ski: the own state of the fight of DJ VENTISCA.
func (b *bossState) ski() *skiFx {
	if f, ok := b.fx.(*skiFx); ok {
		return f
	}
	f := &skiFx{}
	b.fx = f
	return f
}

func init() {
	bossAttacks[baSnowballs] = &bossAttack{name: "snowballs", warn: 1.2, act: 0, stun: 1.4, windBegin: ballsWindBegin, actBegin: ballsActBegin,
		actTick: ballsActTick, floor: floorBalls, windPose: AnimPoint, actPose: AnimPunch}
	bossAttacks[baAvalanche] = &bossAttack{name: "avalanche", warn: 1.3, act: skiColFall, stun: 1.6, windBegin: avalWindBegin, actBegin: avalActBegin,
		floor: floorAval, windPose: AnimCheer, actPose: AnimCheer}
	bossAttacks[baIceBlast] = &bossAttack{name: "ice", warn: 1.3, act: 0.6, stun: 1.7, windBegin: iceWindBegin, windTick: iceWindTick, actBegin: iceActBegin,
		floor: floorIce, windPose: AnimCrouch, actPose: AnimPunch}
	bossAttacks[baSnowmen] = &bossAttack{name: "snowmen", warn: 1.0, act: 0.3, stun: 1.3, windBegin: dancersWindBegin, actBegin: snowmenActBegin,
		floor: floorDancers, windPose: AnimPoint, actPose: AnimCheer}
	bossAttacks[baSlalom] = &bossAttack{name: "slalom", warn: 1.5, act: 0, stun: 2.0, windBegin: slalomWindBegin, windTick: slalomWindTick,
		actBegin: slalomActBegin, actTick: slalomActTick, floor: floorSlalom, windPose: AnimCrouch, actPose: AnimCrouch}
}

// skiJump: he leaps out of the booth: the ice and the snowballs of before (there are none) are forgotten.
func skiJump(g *Game) {
	b := g.boss
	b.fx = &skiFx{}
	skiIceHook(g)
}

// skiIceHook: the slippery ground of the patches (twist_ice.go reads bossIceAt on every step).
func skiIceHook(g *Game) {
	lvl := g.lvl
	b := g.boss
	bossIceAt = func(l *Level, p Vec) bool {
		if l != lvl || g.boss != b {
			return false
		}
		f, ok := b.fx.(*skiFx)
		if !ok {
			return false
		}
		for _, q := range f.ice {
			if g.time < q.until && dist(p, q.pos) < skiBlastR {
				return true
			}
		}
		return false
	}
}

func skiClear(b *bossState, all bool) {
	f := b.ski()
	f.lanes, f.balls, f.cols, f.blasts, f.slOn, f.slLen = nil, nil, nil, nil, false, 0
	if all {
		f.ice, f.bank = nil, nil
	}
}

// ---- the snowballs -----------------------------------------------------------------------------------------------------------

func ballsWindBegin(g *Game) {
	b := g.boss
	f := b.ski()
	n := skiParams[b.ph].balls
	a := b.def.arena
	f.lanes, f.balls = nil, nil
	var ys []float64
	for tries := 0; tries < 200 && len(ys) < n; tries++ {
		y := a.Y + 30 + b.rng.Float64()*(a.H-60)
		ok := true
		for _, pl := range g.bossTargets() { // no lane on top of a player: a step is enough
			if math.Abs(pl.pos.Y-y) < skiLaneHalf+16 {
				ok = false
			}
		}
		for _, o := range ys {
			if math.Abs(o-y) < 2*skiLaneHalf+10 {
				ok = false
			}
		}
		if ok {
			ys = append(ys, y)
		}
	}
	dir := 1.0
	if b.rng.Intn(2) == 0 {
		dir = -1
	}
	for i, y := range ys {
		f.lanes = append(f.lanes, skiLane{y: y, dir: dir, delay: float64(i) * skiLaneEvery})
		dir = -dir
	}
}

func ballsActBegin(g *Game) {
	g.snd.Play("whoosh")
	for i := range g.boss.ski().lanes {
		g.boss.ski().lanes[i].fired = false
	}
}

// ballsActTick: the balls leave their lanes one after another; over when the last one is gone.
func ballsActTick(g *Game, dt float64) bool {
	b := g.boss
	f := b.ski()
	a := b.def.arena
	all := true
	for i := range f.lanes {
		l := &f.lanes[i]
		if !l.fired {
			all = false
			if b.stT >= l.delay {
				l.fired = true
				x := a.X - 6
				if l.dir < 0 {
					x = a.X + a.W + 6
				}
				f.balls = append(f.balls, &skiBall{pos: Vec{x, l.y}, dir: l.dir, r: skiBallR0})
			}
		}
	}
	return all && len(f.balls) == 0 || b.stT > 14
}

// skiBallsTick: the balls roll, grow and hurt (every frame of the fight).
func (g *Game) skiBallsTick(dt float64) {
	b := g.boss
	f := b.ski()
	a := b.def.arena
	k := g.bossSpeedK()
	keep := f.balls[:0]
	for _, ba := range f.balls {
		ba.t += dt
		ba.pos.X += ba.dir * skiBallSpeed * k * dt
		u := clampF((ba.pos.X-a.X)/a.W, 0, 1)
		if ba.dir < 0 {
			u = 1 - u
		}
		ba.r = skiBallR0 + (skiBallR1-skiBallR0)*u
		for _, pl := range g.bossTargets() {
			i := g.playerIndex(pl)
			if ba.hurt[i] {
				continue
			}
			if math.Abs(pl.pos.X-ba.pos.X) < ba.r && math.Abs(pl.pos.Y-ba.pos.Y) < ba.r*0.8+4 {
				ba.hurt[i] = true
				g.bossHurt(pl, ba.pos, baSnowballs)
			}
		}
		if ba.pos.X < a.X-30 || ba.pos.X > a.X+a.W+30 {
			continue
		}
		keep = append(keep, ba)
	}
	f.balls = keep
}

// ---- the avalanche -------------------------------------------------------------------------------------------------------------

func avalWindBegin(g *Game) {
	b := g.boss
	f := b.ski()
	n := skiParams[b.ph].cols
	a := b.def.arena
	f.cols = nil
	add := func(x float64) {
		x = clampF(x, a.X+skiColW/2, a.X+a.W-skiColW/2)
		for _, c := range f.cols {
			if math.Abs(c.x-x) < skiColW+8 {
				return
			}
		}
		f.cols = append(f.cols, skiCol{x: x, fell: -1})
	}
	for _, pl := range g.bossTargets() { // one on each player: the floor goes dark under him
		if len(f.cols) < n {
			add(pl.pos.X + (b.rng.Float64()-0.5)*20)
		}
	}
	for tries := 0; tries < 100 && len(f.cols) < n; tries++ {
		add(a.X + skiColW/2 + b.rng.Float64()*(a.W-skiColW))
	}
}

func avalActBegin(g *Game) {
	b := g.boss
	f := b.ski()
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.4)
	for i := range f.cols {
		f.cols[i].fell = 0
		for _, pl := range g.bossTargets() {
			if math.Abs(pl.pos.X-f.cols[i].x) < skiColW/2 {
				pi := g.playerIndex(pl)
				if !f.cols[i].hurt[pi] {
					f.cols[i].hurt[pi] = true
					g.bossHurt(pl, Vec{f.cols[i].x, pl.pos.Y}, baAvalanche)
				}
			}
		}
		for k := 0; k < 14; k++ {
			g.burst(Vec{f.cols[i].x + (b.rng.Float64()-0.5)*skiColW, b.def.arena.Y + b.rng.Float64()*b.def.arena.H}, 1, 40, rgb(0xf4f8ff), 0.6, 2, 30)
		}
	}
}

// ---- the ice ---------------------------------------------------------------------------------------------------------------------

func iceWindBegin(g *Game) {
	b := g.boss
	f := b.ski()
	n := skiParams[b.ph].blasts
	f.blasts = nil
	for i, pl := range g.bossTargets() { // a circle on each player (it follows him until the last moment)
		if len(f.blasts) < n {
			f.blasts = append(f.blasts, skiBlast{pos: pl.pos, follows: true, followOf: g.playerIndex(pl)})
		}
		_ = i
	}
	var avoid []Vec
	for tries := 0; tries < 20 && len(f.blasts) < n; tries++ {
		for _, bl := range f.blasts {
			avoid = append(avoid, bl.pos)
		}
		if q, ok := g.bxPickAway(b, b.def.arena.Grow(-50), skiBlastR*2+10, avoid); ok {
			f.blasts = append(f.blasts, skiBlast{pos: q})
		}
	}
}

// iceWindTick: the circles on the players follow them, then stop (the last 45 % of the warning).
func iceWindTick(g *Game, dt float64) {
	b := g.boss
	f := b.ski()
	if b.stT/g.bossWarn(baIceBlast) >= 0.55 {
		return
	}
	for i := range f.blasts {
		bl := &f.blasts[i]
		if bl.follows {
			for _, pl := range g.players() {
				if g.playerIndex(pl) == bl.followOf && !pl.dead {
					bl.pos = g.lvl.NearestFree(pl.pos)
				}
			}
		}
	}
}

func iceActBegin(g *Game) {
	b := g.boss
	f := b.ski()
	g.snd.Play("zap")
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.3)
	skiIceHook(g)
	for i := range f.blasts {
		bl := &f.blasts[i]
		bl.frozen, bl.t = true, 0
		f.ice = append(f.ice, skiPatch{pos: bl.pos, until: g.time + skiIceLife})
		g.burst(Vec{bl.pos.X, bl.pos.Y - 4}, 22, 90, rgb(0xb8ecff), 0.7, 2, 60)
		for _, pl := range g.bossTargets() {
			if dist(pl.pos, bl.pos) < skiBlastR {
				g.bossHurt(pl, bl.pos, baIceBlast)
			}
		}
	}
}

// ---- the snowmen ------------------------------------------------------------------------------------------------------------------

func snowmenActBegin(g *Game) {
	b := g.boss
	g.snd.Play("whoosh")
	alive := 0
	for _, m := range b.minions {
		if !m.dead {
			alive++
		}
	}
	for i, p := range b.dancers {
		if alive >= bossDancersMax || i >= skiParams[b.ph].men {
			break
		}
		alive++
		b.minions = append(b.minions, &bossMinion{pos: p, life: skiSnowmanLife, style: i % 3, own: true, hurtAs: baSnowmen, draw: drawSnowman})
	}
}

// ---- the slalom -------------------------------------------------------------------------------------------------------------------

func slalomWindBegin(g *Game) {
	b := g.boss
	b.from = b.pos
	f := b.ski()
	f.slOn, f.slMoved, f.slHurt = false, 0, [2]bool{}
	f.bank = nil
	g.slalomAim()
}

// slalomAim: the rail points at the nearest player and goes as far as the first solid or the edge of the field.
func (g *Game) slalomAim() {
	b := g.boss
	f := b.ski()
	if p := g.bossNearTarget(b.pos); p != nil {
		f.slDir = g.bossAngleTo(b.pos, bossLow(p.pos))
	}
	a := b.def.arena.Grow(-8)
	if top := bossMinY - 0.5; a.Y < top { // the rail never climbs over his limit
		a.H, a.Y = a.Y+a.H-top, top
	}
	f.slLen = g.bxRay(b.pos, f.slDir, 900, a)
}

// slalomWindTick: the rail follows the player until the last 45 % of the warning, then it is fixed.
func slalomWindTick(g *Game, dt float64) {
	b := g.boss
	if b.stT/g.bossWarn(baSlalom) < 0.55 {
		g.slalomAim()
	}
}

func slalomActBegin(g *Game) {
	b := g.boss
	f := b.ski()
	f.slOn, f.slMoved = true, 0 // (the rail was fixed in the last part of the warning)
	b.from = b.pos
	g.snd.Play("whoosh")
}

// slalomActTick: he skis along the rail (hurting whoever he touches) and stops where it ends, in a snow bank.
func slalomActTick(g *Game, dt float64) bool {
	b := g.boss
	f := b.ski()
	step := math.Min(skiSlalomSpeed*g.bossSpeedK()*dt, f.slLen-f.slMoved)
	f.slMoved += step
	b.pos = Vec{b.from.X + math.Cos(f.slDir)*f.slMoved, b.from.Y + math.Sin(f.slDir)*f.slMoved}
	b.face = 1
	if math.Cos(f.slDir) < 0 {
		b.face = -1
	}
	if int(f.slMoved)%7 == 0 {
		g.burst(Vec{b.pos.X, b.pos.Y - 2}, 1, 30, rgb(0xf4f8ff), 0.4, 2, 20)
	}
	for _, pl := range g.bossTargets() {
		pi := g.playerIndex(pl)
		if !f.slHurt[pi] && dist(pl.pos, b.pos) < skiSlalomHalf {
			f.slHurt[pi] = true
			g.bossHurt(pl, b.pos, baSlalom)
		}
	}
	if f.slMoved >= f.slLen-0.01 {
		f.slOn = false
		f.bank = &skiBank{pos: Vec{b.pos.X + math.Cos(f.slDir)*10, b.pos.Y + math.Sin(f.slDir)*10}}
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.45)
		g.burst(Vec{b.pos.X, b.pos.Y - 10}, 30, 120, rgb(0xf4f8ff), 0.8, 3, 80)
		return true
	}
	return false
}

// ---- every frame ------------------------------------------------------------------------------------------------------------------

func skiTick(g *Game, dt float64) {
	b := g.boss
	if b.phase != bpFight {
		return
	}
	f := b.ski()
	g.skiBallsTick(dt)
	for i := range f.cols {
		if f.cols[i].fell >= 0 {
			f.cols[i].fell += dt
		}
	}
	for i := range f.blasts {
		if f.blasts[i].frozen {
			f.blasts[i].t += dt
		}
	}
	if f.bank != nil {
		f.bank.t += dt
	}
	keep := f.ice[:0]
	for _, p := range f.ice {
		if g.time < p.until {
			keep = append(keep, p)
		}
	}
	f.ice = keep
}

// skiItems: what he draws among the people: the balls, the snow bank, the patches of ice (under everybody).
func skiItems(g *Game, screen *ebiten.Image, items []drawItem) []drawItem {
	b := g.boss
	if b.tw != nil {
		items = g.twinItems(screen, items)
	}
	f, ok := b.fx.(*skiFx)
	if !ok || b.phase < bpJump {
		return items
	}
	if len(f.ice) > 0 {
		items = append(items, drawItem{12, func() { g.drawSkiIce(screen) }})
	}
	for _, ba := range f.balls {
		ba := ba
		items = append(items, drawItem{ba.pos.Y + 0.1, func() { g.drawSkiBall(screen, ba) }})
	}
	if f.bank != nil {
		bk := f.bank
		items = append(items, drawItem{bk.pos.Y + 4, func() { g.drawSkiBank(screen, bk) }})
	}
	return items
}

// ---- the marks on the floor -------------------------------------------------------------------------------------------------------

func floorBalls(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.ski()
	a := b.def.arena
	blink := g.bxBlink(5)
	for _, l := range f.lanes {
		if b.st == bsAct && l.fired && len(f.balls) == 0 {
			continue
		}
		al := uint8(70 + 90*k)
		g.bxRect(dst, Rect{a.X, l.y - skiLaneHalf, a.W, 2 * skiLaneHalf}, rgba(0xff3a2a, al/3))
		col := rgba(0xff3a2a, uint8(120+110*k))
		if blink {
			col = rgba(0xffa090, uint8(120+110*k))
		}
		for x := a.X + 8; x < a.X+a.W; x += 10 {
			g.bossDot(dst, x, l.y-skiLaneHalf, col)
			g.bossDot(dst, x, l.y+skiLaneHalf, col)
		}
		ax := a.X + 16
		if l.dir < 0 {
			ax = a.X + a.W - 16
		}
		for s := 0.0; s < 3; s++ { // three arrows at the edge the ball comes from
			g.bxArrow(dst, ax+l.dir*s*22, l.y, l.dir, rgb(0xfff0a0))
		}
	}
}

func floorAval(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.ski()
	a := b.def.arena
	for _, c := range f.cols {
		r := Rect{c.x - skiColW/2, a.Y, skiColW, a.H}
		if c.fell < 0 { // the floor goes dark, darker and darker
			g.bxRect(dst, r, rgba(0x0a1430, uint8(60+120*k)))
			if g.bxBlink(6) {
				g.bxRect(dst, Rect{r.X, r.Y, 2, r.H}, rgba(0xff3a2a, 200))
				g.bxRect(dst, Rect{r.X + r.W - 2, r.Y, 2, r.H}, rgba(0xff3a2a, 200))
			}
			for y := a.Y + 12; y < a.Y+a.H; y += 40 { // flakes that fall
				g.bossDot(dst, c.x+math.Sin(y*0.7+g.time*3)*18, y+math.Mod(g.time*50, 40), rgba(0xf4f8ff, 220))
			}
			continue
		}
		u := clampF(c.fell/skiColFall, 0, 1) // the slab: a white column that settles
		g.bxRect(dst, r, rgba(0xf4f8ff, uint8(230-170*u)))
		g.bxRect(dst, Rect{r.X, r.Y, r.W, r.H}.Grow(-6), rgba(0xbcd4ec, uint8(160-120*u)))
	}
}

func floorIce(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.ski()
	for _, bl := range f.blasts {
		if bl.frozen {
			g.bxDisc(dst, bl.pos, skiBlastR, rgba(0xdff6ff, uint8(220-160*clampF(bl.t/0.6, 0, 1))))
			continue
		}
		fill := math.Min(1, k/0.55)
		locked := k >= 0.55
		a := uint8(110 + 110*fill)
		col := rgba(0x40b8ff, a)
		if locked && g.bxBlink(7) {
			col = rgba(0xe0f8ff, 255)
		}
		g.bxRing(dst, bl.pos, skiBlastR, col)
		fr := skiBlastR * fill
		g.bxDisc(dst, bl.pos, fr, rgba(0x60c8ff, uint8(50+60*fill)))
		for ang := 0.0; ang < 2*math.Pi; ang += math.Pi / 3 { // the crystal
			g.bxLine(dst, bl.pos, Vec{bl.pos.X + math.Cos(ang)*fr, bl.pos.Y + math.Sin(ang)*fr}, 3, rgba(0xe0f8ff, 200))
		}
	}
}

func floorSlalom(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.ski()
	if f.slLen <= 0 || (b.st == bsAct && !f.slOn) {
		return
	}
	end := Vec{b.from.X + math.Cos(f.slDir)*f.slLen, b.from.Y + math.Sin(f.slDir)*f.slLen}
	if b.st == bsWind {
		end = Vec{b.pos.X + math.Cos(f.slDir)*f.slLen, b.pos.Y + math.Sin(f.slDir)*f.slLen}
	}
	start := b.pos
	if b.st == bsAct {
		start = b.from
	}
	blink := g.bxBlink(7)
	nx, ny := -math.Sin(f.slDir), math.Cos(f.slDir)
	for s := -1.0; s <= 1; s += 0.5 { // the rail: a red band with its edges and chevrons
		col := rgba(0xff3a2a, uint8(60+70*k))
		if s == -1 || s == 1 {
			col = rgba(0xff3a2a, uint8(140+100*k))
			if blink {
				col = rgba(0xffa090, uint8(160+90*k))
			}
		}
		o := s * skiSlalomHalf
		g.bxLine(dst, Vec{start.X + nx*o, start.Y + ny*o}, Vec{end.X + nx*o, end.Y + ny*o}, 3, col)
	}
	for d := 30.0; d < f.slLen-12; d += 36 {
		p := Vec{start.X + math.Cos(f.slDir)*d, start.Y + math.Sin(f.slDir)*d}
		for s := 0.0; s < 4; s++ {
			g.bxLine(dst, Vec{p.X - math.Cos(f.slDir)*s*2 + nx*s*2, p.Y - math.Sin(f.slDir)*s*2 + ny*s*2},
				Vec{p.X - math.Cos(f.slDir)*s*2 - nx*s*2, p.Y - math.Sin(f.slDir)*s*2 - ny*s*2}, 2, rgb(0xfff0a0))
		}
	}
	g.drawSkiBankAt(dst, end, 0.6) // the snow bank where it ends (a ghost until he crashes)
}

// ---- what is drawn ----------------------------------------------------------------------------------------------------------------

func (g *Game) drawSkiBall(dst *ebiten.Image, ba *skiBall) {
	x, y := g.wx(ba.pos.X), g.wy(ba.pos.Y)
	r := math.Round(ba.r)
	fillRect(dst, x-r, y+r-3, 2*r, 3, rgba(0x000000, 70))
	cy := y - r + 2
	for dy := -r; dy <= r; dy++ {
		w := math.Floor(math.Sqrt(math.Max(0, r*r-dy*dy)))
		fillRect(dst, x-w, cy+dy, 2*w+1, 1, skiSnow)
		if dy > r*0.2 {
			fillRect(dst, x-w, cy+dy, 2*w+1, 1, skiSnowS) // the shaded half
		}
	}
	rot := math.Mod(ba.t*6*ba.dir, 4)
	for i := 0.0; i < 3; i++ { // the lumps that roll
		a := rot + i*2.1
		fillRect(dst, x+math.Round(math.Cos(a)*r*0.5), cy+math.Round(math.Sin(a)*r*0.5), 2, 2, rgb(0x8ca8c8))
	}
	g.hudTouch(x-r, cy-r, x+r, y+2)
}

func (g *Game) drawSkiBank(dst *ebiten.Image, bk *skiBank) {
	g.drawSkiBankAt(dst, bk.pos, 1)
}

// drawSkiBankAt: a heap of snow (k: how solid it looks).
func (g *Game) drawSkiBankAt(dst *ebiten.Image, p Vec, k float64) {
	x, y := g.wx(p.X), g.wy(p.Y)
	a := bxAlpha(k)
	for dy := 0.0; dy < 12; dy++ {
		w := math.Floor(24 * math.Sqrt(math.Max(0, 1-(dy-12)*(dy-12)/144)))
		c := skiSnow
		if dy > 8 {
			c = skiSnowS
		}
		c.A = a
		fillRect(dst, x-w, y-12+dy, 2*w+1, 1, c)
	}
}

func (g *Game) drawSkiIce(dst *ebiten.Image) {
	b := g.boss
	f := b.ski()
	for _, p := range f.ice {
		left := p.until - g.time
		a := 1.0
		if left < skiIceFade {
			a = left / skiIceFade
			if g.bxBlink(8) {
				a *= 0.6
			}
		}
		g.bxDisc(dst, p.pos, skiBlastR, rgba(0xcdeeff, bxAlpha(0.55*a)))
		g.bxRing(dst, p.pos, skiBlastR, rgba(0xffffff, bxAlpha(0.9*a)))
		for i := 0.0; i < 5; i++ { // the shine
			ang := i*1.26 + 0.4
			g.bxLine(dst, Vec{p.pos.X + math.Cos(ang)*8, p.pos.Y + math.Sin(ang)*8}, Vec{p.pos.X + math.Cos(ang)*24, p.pos.Y + math.Sin(ang)*24}, 3, rgba(0xffffff, bxAlpha(0.8*a)))
		}
	}
}

// drawSnowman: a snowman that walks at a player.
func drawSnowman(g *Game, dst *ebiten.Image, m *bossMinion) {
	x, y := math.Round(g.wx(m.pos.X)), math.Round(g.wy(m.pos.Y))
	bob := math.Round(math.Abs(math.Sin(m.t*8)) * 2)
	fillRect(dst, x-8, y-2, 16, 3, rgba(0x000000, 70))
	disc := func(cx, cy, r float64, c color.RGBA) {
		for dy := -r; dy <= r; dy++ {
			w := math.Floor(math.Sqrt(math.Max(0, r*r-dy*dy)))
			fillRect(dst, cx-w, cy+dy, 2*w+1, 1, c)
		}
	}
	disc(x, y-8-bob, 8, skiSnow)
	disc(x+2, y-6-bob, 5, skiSnowS)
	disc(x, y-8-bob, 7, skiSnow)
	disc(x, y-21-bob, 6, skiSnow)
	disc(x, y-34-bob, 5, skiSnow)
	fillRect(dst, x-5, y-40-bob, 10, 2, rgb(0x15151b)) // the hat
	fillRect(dst, x-3, y-46-bob, 6, 6, rgb(0x15151b))
	fillRect(dst, x-3, y-41-bob, 6, 1, rgb(0xe83a3a))
	fillRect(dst, x-2, y-36-bob, 2, 2, rgb(0x15151b)) // the eyes
	fillRect(dst, x+1, y-36-bob, 2, 2, rgb(0x15151b))
	dirx := 1.0
	if m.dir == DirLeft {
		dirx = -1
	}
	fillRect(dst, x+dirx*3-1, y-33-bob, 5, 2, rgb(0xff7a1a)) // the carrot
	for i := 0.0; i < 3; i++ {
		fillRect(dst, x-1, y-23+i*5-bob, 2, 2, rgb(0x15151b)) // the coals
	}
	fillRect(dst, x-12, y-26-bob, 6, 1, rgb(0x5a3a1c)) // the twig arms
	fillRect(dst, x+6, y-26-bob, 6, 1, rgb(0x5a3a1c))
	if g.bxBlink(3) { // the angry eyebrows
		fillRect(dst, x-3, y-38-bob, 3, 1, rgb(0x15151b))
		fillRect(dst, x+1, y-38-bob, 3, 1, rgb(0x15151b))
	}
	g.hudTouch(x-12, y-48, x+12, y+2)
}
