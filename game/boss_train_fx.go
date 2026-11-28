package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The attacks of DJ EXPRESO (boss_train.go). Every one has a WARNING of its own (marks on the floor, lamps, never under 1 s),
// then the attack, then he is dizzy. Their state lives in trFx (bossState.fx); the rows of the table bossAttacks are set here and the
// hooks of the row of the boss (tick, items, clear, jump) make them move, hurt and be drawn.
//
//	baTrain      the horn sounds, the lamps of the tracks flash and the band of the track(s) goes red for 1.5 s; then a train crosses
//	             the whole station at speed. It has a gap of two cars' worth of space between its cars; the platforms are safe.
//	baSuitcases  suitcases fly in an arc from him; each lands in a red circle that closes while it flies: leave the circle.
//	baSteam      he blows the whistle: a cone of steam towards you (it follows you, then stops) with the safe side marked green and
//	             a safe gap at his back; in the last phase a second cone goes sideways.
//	baTurnstile  bars (blinking first) turn slowly round him like a turnstile; the hub next to him and everything beyond the tips is safe.
//	baSleepers   "!" where they come out; sleepy passengers with a suitcase run at you: one blow kills them, they do not count.
// ---------------------------------------------------------------------------

const (
	trTrackBand  = 17.0 // half the width of the danger band of a track
	trGapLen     = 150.0
	trCaseR      = 30.0
	trCaseR0     = 58.0
	trCaseHeight = 90.0
	trSteamRange = 190.0
	trSteamT     = 1.0
	trBarLen     = 108.0
	trBarHalf    = 7.0
	trBarHub     = 22.0
	trBarSpeed   = 0.85
	trSleeperLif = 10.0
)

// the numbers of each phase of the fight
var trParams = [3]struct {
	trains         int
	speed          float64
	cases          int
	cones          int
	half           float64
	bars           int
	men            int
	tracksTogether bool
}{{1, 300, 3, 1, 0.62, 2, 2, false}, {2, 330, 4, 1, 0.7, 2, 3, false}, {2, 360, 5, 2, 0.58, 3, 3, true}}

var trTracks = [2]float64{278, 310}

type trRun struct {
	y, dir, speed float64
	cars, look    int
	gapAt         int
	head          float64
	delay         float64
	started, done bool
	hurt          [2]bool
}

func (t *trRun) length() float64 { return float64(t.cars)*trainCarLen + trGapLen }

// span: the x interval of car i (0 = the head).
func (t *trRun) span(i int) (lo, hi float64) {
	s := float64(i) * trainCarLen
	if i >= t.gapAt {
		s += trGapLen
	}
	a, b := t.head-t.dir*s, t.head-t.dir*(s+trainCarLen)
	return math.Min(a, b), math.Max(a, b)
}

// covers: is the point under one of the cars of this train?
func (t *trRun) covers(p Vec) bool {
	if !t.started || t.done || math.Abs(p.Y-t.y) >= trBandHit {
		return false
	}
	for i := 0; i < t.cars; i++ {
		if lo, hi := t.span(i); p.X > lo && p.X < hi {
			return true
		}
	}
	return false
}

const trBandHit = trTrackBand - 1

type trCase struct {
	from, to Vec
	landed   bool
	t        float64 // seconds since it landed
}

type trFx struct {
	trains  []*trRun
	cases   []trCase
	aims    []float64 // the cones of steam
	half    float64
	steamT  float64 // seconds of steam on show (-1: not yet)
	steamHt [2]bool
	bars    struct {
		c    Vec
		a0   float64
		dir  float64
		n    int
		ang  float64
		on   bool
		hurt [2]float64 // the second at which the bar last hurt this player
	}
	cs []*CharSet
}

// train: the own state of the fight of DJ EXPRESO.
func (b *bossState) train() *trFx {
	if f, ok := b.fx.(*trFx); ok {
		return f
	}
	f := &trFx{steamT: -1}
	r := rand.New(rand.NewSource(7721))
	for k := 0; k < 3; k++ { // the sleepy passengers: three coats
		s := genericSpec(r)
		s.Name, s.DisplayName = "", ""
		s.Female, s.Bust, s.Hips, s.Makeup = k == 1, 0, 0, false
		s.Hat, s.Mask, s.Cape, s.Susp, s.Glasses = []int{HatBeanie, HatNone, HatBowler}[k], color.RGBA{}, color.RGBA{}, color.RGBA{}, GlassNone
		s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
		s.Body, s.Head, s.Stature = BodyNormal, HeadNormal, 0
		s.Top, s.Bottom = TopLong, BotPants
		cols := [3][3]uint32{{0x8a4a2a, 0x3a3a48, 0x2a2a30}, {0x3a6a8a, 0x2a2a30, 0x8a2a3a}, {0x6a6a3a, 0x3a3a48, 0x4a2a1a}}[k]
		s.Shirt, s.Pants, s.Hair, s.Shoes = hx(cols[0]), hx(cols[1]), hx(cols[2]), hx(0x15151b)
		s.HatCol = hx(cols[2])
		s.noOverride = true
		f.cs = append(f.cs, newCharSet(&s))
	}
	b.fx = f
	return f
}

func init() {
	bossAttacks[baTrain] = &bossAttack{name: "train", warn: 1.6, act: 0, stun: 1.6, windBegin: trainWindBegin, actBegin: trainActBegin,
		actTick: trainActTick, floor: floorTrain, windPose: AnimCheer, actPose: AnimCheer}
	bossAttacks[baSuitcases] = &bossAttack{name: "suitcases", warn: 1.4, act: 0.8, stun: 1.6, windBegin: casesWindBegin, actBegin: casesActBegin,
		floor: floorCases, windPose: AnimPunch, actPose: AnimPunch}
	bossAttacks[baSteam] = &bossAttack{name: "steam", warn: 1.5, act: trSteamT, stun: 1.8, windBegin: steamWindBegin, windTick: steamWindTick,
		actBegin: steamActBegin, floor: floorSteam, windPose: AnimDJ, actPose: AnimCheer}
	bossAttacks[baTurnstile] = &bossAttack{name: "turnstile", warn: 1.4, act: 3.6, stun: 1.8, windBegin: turnWindBegin, actBegin: turnActBegin,
		floor: floorTurn, windPose: AnimCrouch, actPose: AnimCheer}
	bossAttacks[baSleepers] = &bossAttack{name: "sleepers", warn: 1.0, act: 0.3, stun: 1.3, windBegin: dancersWindBegin, actBegin: sleepersActBegin,
		floor: floorDancers, windPose: AnimPoint, actPose: AnimCheer}
}

// trainJump: he leaps out of the post: the fences of the tracks go, the ambient trains stop for good (only his own run), the
// openings of the hall and the gate are closed by the seals of the table.
func trainJump(g *Game) {
	l := g.lvl
	l.bossDropWalls(func(w Wall) bool { return w.Style == WallFence && (w.R.Y == 256 || w.R.Y == 326) })
	l.Def.Tracks = nil
	g.trains, g.trainTs = nil, nil
	g.mm.reset()
	g.boss.fx = nil
	g.boss.train()
}

func trainClear(b *bossState, all bool) {
	f := b.train()
	f.trains, f.cases, f.aims, f.steamT, f.bars.on = nil, nil, nil, -1, false
}

// ---- the trains ------------------------------------------------------------------------------------------------------------------

func trainWindBegin(g *Game) {
	b := g.boss
	f := b.train()
	prm := trParams[b.ph]
	f.trains = nil
	first := b.rng.Intn(2)
	dir := 1.0
	if b.rng.Intn(2) == 0 {
		dir = -1
	}
	for i := 0; i < prm.trains; i++ {
		tk := (first + i) % 2
		t := &trRun{y: trTracks[tk], dir: dir, speed: prm.speed, cars: 4, look: b.rng.Intn(len(trainLooks)), gapAt: 2}
		t.delay = float64(i) * 0.9
		if prm.tracksTogether {
			t.delay = float64(i) * 0.5
		}
		f.trains = append(f.trains, t)
		dir = -dir
	}
	g.snd.Play("alert")
}

func trainActBegin(g *Game) {
	b := g.boss
	f := b.train()
	g.snd.Play("alert")
	for _, t := range f.trains {
		t.head = -20 // the head enters the screen
		if t.dir < 0 {
			t.head = 980
		}
		t.started, t.done = false, false
	}
}

func trainActTick(g *Game, dt float64) bool {
	b := g.boss
	f := b.train()
	for _, t := range f.trains {
		if !t.done {
			return b.stT > 14
		}
	}
	return true
}

// trainsTick: the trains run and hurt whoever is under a car (every frame of the fight).
func (g *Game) trainsTick(dt float64) {
	b := g.boss
	f := b.train()
	if b.st != bsAct || b.atk != baTrain {
		return
	}
	k := g.bossSpeedK()
	for _, t := range f.trains {
		if t.done {
			continue
		}
		if !t.started {
			if b.stT >= t.delay {
				t.started = true
				g.snd.Play("whoosh")
				g.shake = math.Max(g.shake, 0.15)
			}
			continue
		}
		t.head += t.dir * t.speed * k * dt
		for _, pl := range g.bossTargets() {
			i := g.playerIndex(pl)
			if !t.hurt[i] && t.covers(pl.pos) {
				t.hurt[i] = true
				g.bossHurt(pl, Vec{pl.pos.X - t.dir*10, t.y}, baTrain)
			}
		}
		if (t.dir > 0 && t.head-t.length() > 990) || (t.dir < 0 && t.head+t.length() < -30) {
			t.done = true
		}
	}
}

// ---- the suitcases -----------------------------------------------------------------------------------------------------------------

func casesWindBegin(g *Game) {
	b := g.boss
	f := b.train()
	n := trParams[b.ph].cases
	f.cases = nil
	var spots []Vec
	for _, pl := range g.bossTargets() { // one on each player (where he stands now: he has to leave)
		if len(spots) < n {
			spots = append(spots, g.lvl.NearestFree(pl.pos))
		}
	}
	for tries := 0; tries < 12 && len(spots) < n; tries++ {
		if q, ok := g.bxPickAway(b, b.def.arena.Grow(-30), trCaseR*2+14, spots); ok {
			spots = append(spots, q)
		}
	}
	for _, s := range spots {
		f.cases = append(f.cases, trCase{from: Vec{b.pos.X, b.pos.Y - 20}, to: s})
	}
	g.snd.Play("whoosh")
}

func casesActBegin(g *Game) {
	b := g.boss
	f := b.train()
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.35)
	for i := range f.cases {
		c := &f.cases[i]
		c.landed, c.t = true, 0
		g.burst(Vec{c.to.X, c.to.Y - 4}, 16, 90, rgb(0xd8a840), 0.6, 2, 80)
		g.burst(Vec{c.to.X, c.to.Y - 4}, 10, 70, rgb(0xf4f0e0), 0.6, 2, 100)
		for _, pl := range g.bossTargets() {
			if dist(pl.pos, c.to) < trCaseR {
				g.bossHurt(pl, c.to, baSuitcases)
			}
		}
	}
}

// ---- the steam ---------------------------------------------------------------------------------------------------------------------

func (g *Game) steamAim() {
	b := g.boss
	f := b.train()
	prm := trParams[b.ph]
	f.half = prm.half
	f.aims = nil
	a := 0.0
	if p := g.bossNearTarget(b.pos); p != nil {
		a = g.bossAngleTo(b.pos, p.pos)
	}
	f.aims = append(f.aims, a)
	if prm.cones >= 2 {
		f.aims = append(f.aims, a+math.Pi*0.62) // the second one goes to a side
	}
}

func steamWindBegin(g *Game) {
	g.boss.train().steamT = -1
	g.steamAim()
	g.snd.Play("whoosh")
}

// steamWindTick: the cone follows the player until the last 45 % of the warning, then it stays.
func steamWindTick(g *Game, dt float64) {
	b := g.boss
	if b.stT/g.bossWarn(baSteam) < 0.55 {
		g.steamAim()
	}
}

func steamActBegin(g *Game) {
	f := g.boss.train()
	f.steamT, f.steamHt = 0, [2]bool{}
	g.snd.Play("zap")
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.25)
}

// inSteam: is the point inside a cone of steam (at his feet: the safe gap is the rest of the circle, his back first)?
func (g *Game) inSteam(p Vec) bool {
	b := g.boss
	f := b.train()
	d := dist(p, b.pos)
	if d > trSteamRange || d < 6 {
		return false
	}
	th := g.bossAngleTo(b.pos, p)
	for _, a := range f.aims {
		if bossAngDiff(th, a) < f.half {
			return true
		}
	}
	return false
}

// ---- the turnstile -----------------------------------------------------------------------------------------------------------------------

func turnWindBegin(g *Game) {
	b := g.boss
	f := b.train()
	dir := 1.0
	if b.rng.Intn(2) == 0 {
		dir = -1
	}
	f.bars.c, f.bars.a0, f.bars.dir, f.bars.n, f.bars.on = b.pos, b.rng.Float64()*2*math.Pi, dir, trParams[b.ph].bars, false
	f.bars.ang = f.bars.a0
	f.bars.hurt = [2]float64{-9, -9}
	g.snd.Play("alert")
}

func turnActBegin(g *Game) {
	f := g.boss.train()
	f.bars.on, f.bars.ang = true, f.bars.a0
	g.snd.Play("zap")
}

func (bs *trFx) barAngle(k int) float64 {
	return bs.bars.ang + float64(k)*2*math.Pi/float64(maxI(1, bs.bars.n))
}

// turnTick: the bars turn and hurt whoever they sweep (every frame of the attack).
func (g *Game) turnTick(dt float64) {
	b := g.boss
	f := b.train()
	if !f.bars.on || b.atk != baTurnstile || b.st != bsAct {
		return
	}
	f.bars.ang += f.bars.dir * trBarSpeed * g.bossSpeedK() * dt
	for _, pl := range g.bossTargets() {
		d := dist(pl.pos, f.bars.c)
		if d < trBarHub || d > trBarLen {
			continue
		}
		th := g.bossAngleTo(f.bars.c, pl.pos)
		for k := 0; k < f.bars.n; k++ {
			if bossAngDiff(th, f.barAngle(k))*d < trBarHalf {
				g.bossHurt(pl, f.bars.c, baTurnstile)
				break
			}
		}
	}
}

// ---- the sleepers --------------------------------------------------------------------------------------------------------------------------

func sleepersActBegin(g *Game) {
	b := g.boss
	g.snd.Play("whoosh")
	alive := 0
	for _, m := range b.minions {
		if !m.dead {
			alive++
		}
	}
	for i, p := range b.dancers {
		if alive >= bossDancersMax || i >= trParams[b.ph].men {
			break
		}
		alive++
		b.minions = append(b.minions, &bossMinion{pos: p, life: trSleeperLif, style: i % 3, own: true, hurtAs: baSleepers, draw: drawSleeper})
	}
}

// ---- every frame ----------------------------------------------------------------------------------------------------------------------------

func trainTick(g *Game, dt float64) {
	b := g.boss
	if b.phase != bpFight {
		return
	}
	f := b.train()
	g.trainsTick(dt)
	g.turnTick(dt)
	for i := range f.cases {
		if f.cases[i].landed {
			f.cases[i].t += dt
		}
	}
	if f.steamT >= 0 && b.st == bsAct && b.atk == baSteam {
		f.steamT += dt
		for _, pl := range g.bossTargets() {
			i := g.playerIndex(pl)
			if !f.steamHt[i] && g.inSteam(pl.pos) {
				f.steamHt[i] = true
				g.bossHurt(pl, b.pos, baSteam)
			}
		}
	}
}

// trainItems: what he draws among the people: the cars of the trains and the bars of the turnstile.
func trainItems(g *Game, screen *ebiten.Image, items []drawItem) []drawItem {
	b := g.boss
	f, ok := b.fx.(*trFx)
	if !ok || b.phase != bpFight {
		return items
	}
	for _, t := range f.trains {
		t := t
		if t.started && !t.done {
			items = append(items, drawItem{t.y + 12, func() { g.drawTrainRun(screen, t) }})
		}
	}
	if (b.atk == baTurnstile && (b.st == bsAct || b.st == bsWind)) && f.bars.n > 0 {
		items = append(items, drawItem{f.bars.c.Y + 0.3, func() { g.drawTurnBars(screen) }})
	}
	if f.steamT >= 0 && b.st == bsAct && b.atk == baSteam {
		items = append(items, drawItem{b.pos.Y + 0.3, func() { g.drawSteamPuffs(screen) }})
	}
	return items
}

// ---- the marks on the floor --------------------------------------------------------------------------------------------------------------

func floorTrain(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.train()
	a := b.def.arena
	blink := g.bxBlink(5)
	for _, t := range f.trains {
		if t.done {
			continue
		}
		band := Rect{a.X - 20, t.y - trTrackBand, a.W + 40, 2 * trTrackBand}
		g.bxRect(dst, band, rgba(0xff3a2a, uint8(50+70*k)))
		col := rgba(0xff3a2a, uint8(140+100*k))
		if blink {
			col = rgba(0xffe090, uint8(160+90*k))
		}
		for x := a.X; x < a.X+a.W; x += 8 { // the edges of the band
			g.bossDot(dst, x, t.y-trTrackBand, col)
			g.bossDot(dst, x, t.y+trTrackBand, col)
		}
		for x := a.X + math.Mod(g.time*60*t.dir+960, 48); x < a.X+a.W; x += 48 { // chevrons that run the way the train will come
			g.bxArrow(dst, x, t.y, t.dir, rgba(0xfff0a0, 200))
		}
		if blink { // the lamps at both ends of the track
			for _, x := range []float64{a.X + 8, a.X + a.W - 8} {
				g.glowAt(dst, Vec{x, t.y}, 14, rgba(0xff2a1a, 170))
				fillRect(dst, g.wx(x)-2, g.wy(t.y)-2, 5, 5, rgb(0xff6050))
			}
		}
	}
}

func floorCases(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.train()
	for _, c := range f.cases {
		if c.landed {
			g.bxDisc(dst, c.to, trCaseR, rgba(0xff3a2a, uint8(160-120*clampF(c.t/0.8, 0, 1))))
			g.drawCaseAt(dst, c.to, 0, true)
			continue
		}
		r := trCaseR + (trCaseR0-trCaseR)*(1-k) // the circle closes
		col := rgba(0xff3a2a, uint8(120+130*k))
		if k > 0.7 && g.bxBlink(8) {
			col = rgba(0xffe0d0, 255)
		}
		g.bxRing(dst, c.to, r, col)
		g.bxRing(dst, c.to, trCaseR, rgba(0xff3a2a, 90))
		g.bxDisc(dst, c.to, trCaseR*k, rgba(0xff4a30, uint8(40+60*k)))
		u := k // the suitcase flies
		p := Vec{c.from.X + (c.to.X-c.from.X)*u, c.from.Y + (c.to.Y-c.from.Y)*u}
		g.drawCaseAt(dst, p, trCaseHeight*math.Sin(math.Pi*u), false)
	}
}

// drawCaseAt: a suitcase (lift px above the floor; open: the lid up, on the floor).
func (g *Game) drawCaseAt(dst *ebiten.Image, p Vec, lift float64, open bool) {
	x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y)-lift)
	if lift > 0 {
		fillRect(dst, x-6, g.wy(p.Y)-2, 12, 3, rgba(0x000000, 80))
	}
	body, trim := rgb(0x8a4a2a), rgb(0xd8a840)
	fillRect(dst, x-7, y-9, 14, 9, body)
	fillRect(dst, x-7, y-9, 14, 1, shade(body, 1.3))
	fillRect(dst, x-7, y-5, 14, 1, trim)
	fillRect(dst, x-1, y-6, 3, 3, trim)
	fillRect(dst, x-3, y-12, 6, 3, rgb(0x2a1a0e))
	fillRect(dst, x-2, y-11, 4, 1, rgb(0x6a4a2a))
	if open {
		fillRect(dst, x-6, y-16, 12, 5, shade(body, 1.1))
		fillRect(dst, x-5, y-9, 3, 2, rgb(0xe83a3a))
		fillRect(dst, x+1, y-10, 4, 2, rgb(0x3a78c8))
	}
}

func floorSteam(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.train()
	blink := g.bxBlink(7)
	if b.st == bsAct {
		return // (the puffs are drawn among the people)
	}
	for _, a := range f.aims {
		for d := 14.0; d < trSteamRange; d += 6 { // the cone: dots that fill it
			for s := -f.half; s <= f.half+0.001; s += 0.12 * 60 / math.Max(d, 30) {
				al := uint8(50 + 70*k)
				c := rgba(0xff3a2a, al)
				if blink && d > trSteamRange-14 {
					c = rgba(0xffe0d0, 200)
				}
				g.bossDot(dst, b.pos.X+math.Cos(a+s)*d, b.pos.Y+math.Sin(a+s)*d, c)
				if d > 30 && math.Abs(s) > f.half-0.02 {
					g.bossDot(dst, b.pos.X+math.Cos(a+s)*d, b.pos.Y+math.Sin(a+s)*d, rgba(0xff3a2a, 230))
				}
			}
		}
	}
	// the safe side: green, at his back (and the arrow that points to it)
	back := f.aims[0] + math.Pi
	for s := -0.5; s <= 0.5; s += 0.05 {
		g.bossDot(dst, b.pos.X+math.Cos(back+s)*52, b.pos.Y+math.Sin(back+s)*52, rgba(0x3aff6a, uint8(120+120*k)))
	}
	for s := 0.0; s < 4; s++ {
		g.bossDot(dst, b.pos.X+math.Cos(back)*(44+s*5), b.pos.Y+math.Sin(back)*(44+s*5), bossGreen)
	}
}

func floorTurn(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	f := b.train()
	if f.bars.n == 0 {
		return
	}
	g.bxRing(dst, f.bars.c, trBarLen, rgba(0xff3a2a, uint8(60+70*k)))
	g.bxRing(dst, f.bars.c, trBarHub, rgba(0x3aff6a, uint8(100+120*k))) // the hub next to him is safe
}

// ---- what is drawn ---------------------------------------------------------------------------------------------------------------------------

func (g *Game) drawTrainRun(dst *ebiten.Image, t *trRun) {
	for i := 0; i < t.cars; i++ {
		kind := 0
		if i == 0 {
			kind = 1
		}
		im := trainCar(t.look, kind)
		w, h := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
		lo, hi := t.span(i)
		cx := (lo + hi) / 2
		if cx+w/2 < -10 || cx-w/2 > 970 {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		if t.dir < 0 {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(w, 0)
		}
		op.GeoM.Translate(math.Round(g.wx(cx)-w/2), math.Round(g.wy(t.y)-h+14))
		dst.DrawImage(im, op)
	}
}

// drawTurnBars: the bars of the turnstile: yellow and black, with a round hub; they blink during the warning.
func (g *Game) drawTurnBars(dst *ebiten.Image) {
	b := g.boss
	f := b.train()
	if b.st == bsWind && !g.bxBlink(7) {
		return
	}
	for k := 0; k < f.bars.n; k++ {
		a := f.barAngle(k)
		for d := trBarHub - 4; d < trBarLen; d += 3 {
			c := trYellow
			if int(d/6)%2 == 0 {
				c = trBlack
			}
			x, y := f.bars.c.X+math.Cos(a)*d, f.bars.c.Y+math.Sin(a)*d
			fillRect(dst, g.wx(x)-2, g.wy(y)-5, 5, 5, c)
		}
		fillRect(dst, g.wx(f.bars.c.X+math.Cos(a)*trBarLen)-3, g.wy(f.bars.c.Y+math.Sin(a)*trBarLen)-7, 7, 7, rgb(0xff6050))
	}
	g.bxDisc(dst, Vec{f.bars.c.X, f.bars.c.Y}, 5, trSteel)
}

// drawSteamPuffs: the cloud of the steam (a few grey and white puffs along the cone, growing).
func (g *Game) drawSteamPuffs(dst *ebiten.Image) {
	b := g.boss
	f := b.train()
	u := clampF(f.steamT/0.35, 0, 1)
	fade := 1 - clampF((f.steamT-0.6)/0.4, 0, 1)
	for _, a := range f.aims {
		for d := 16.0; d < trSteamRange*u; d += 14 {
			for _, s := range []float64{-0.6, -0.3, 0, 0.3, 0.6} {
				off := math.Sin(d*0.3+s*9+g.time*9) * 3
				r := 4 + d*0.05
				col := rgba(0xf4f4f8, bxAlpha(0.8*fade))
				if int(d/14+s*5)%2 == 0 {
					col = rgba(0xc0c8d4, bxAlpha(0.7*fade))
				}
				g.bxDisc(dst, Vec{b.pos.X + math.Cos(a+s*f.half)*d + off, b.pos.Y - 16 + math.Sin(a+s*f.half)*d*0.9}, r, col)
			}
		}
	}
}

// drawSleeper: a sleepy passenger with a suitcase that runs at a player (a "z" over his head).
func drawSleeper(g *Game, dst *ebiten.Image, m *bossMinion) {
	f := g.boss.train()
	cs := f.cs[m.style%len(f.cs)]
	g.drawActor(dst, cs, AnimRun, g.time*6+float64(m.style), m.pos, m.dir, 0, false)
	x, y := math.Round(g.wx(m.pos.X)), math.Round(g.wy(m.pos.Y))
	dx := 9.0
	if m.dir == DirLeft {
		dx = -9
	}
	fillRect(dst, x+dx-5, y-12, 10, 8, rgb(0x8a4a2a))
	fillRect(dst, x+dx-5, y-9, 10, 1, rgb(0xd8a840))
	fillRect(dst, x+dx-2, y-14, 4, 2, rgb(0x2a1a0e))
	zy := y - 40 - math.Round(math.Mod(g.time*10, 6)) // the "z" that floats up
	for i := 0.0; i < 2; i++ {
		zx := x + 4 + i*7
		s := 3 + i*2
		fillRect(dst, zx, zy-i*8, s, 1, rgb(0xf4f8ff))
		for j := 0.0; j < s; j++ {
			fillRect(dst, zx+s-1-j, zy-i*8+j, 1, 1, rgb(0xf4f8ff))
		}
		fillRect(dst, zx, zy-i*8+s-1, s, 1, rgb(0xf4f8ff))
	}
	g.hudTouch(x-14, y-50, x+14, y+2)
}
