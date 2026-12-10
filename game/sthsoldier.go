package game

import (
	"image/color"
	"math"
	"math/rand"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// SOLDIERS of the STEALTH mode (v1.9.204). There are no police here: five soldiers (camouflage, helmet, rifle) are
// spread over the party, each with his own SAFETY ZONE (his post) and his own patrol round around it.
//   - They cannot be killed: they are not guests nor guards (nothing in the game can hit them); the knife only makes
//     noise and gives the player away (stealthAttackSoldier).
//   - Somebody (a guest, a camera, a soldier) detects the player: ONE soldier, the nearest, runs at least to the spot
//     of the warning (sthDispatch). ALERT (red): the five hunt, they sweep sectors round the last known position, turn
//     faster and run. CAUTION (yellow): less active. CALM (green): they go back to their zones and patrol normally.
//   - They talk by WALKIE-TALKIE: a short bubble with a radio icon ("Última posición: zona norte!") and they share the
//     last known position of the player among them (sthStealth.lastKnown), whoever saw him.
//   - In ALERT or CAUTION a soldier that reaches the player captures him (the party is lost, "retry" keeps the mode).
// ---------------------------------------------------------------------------

const (
	sthSoldiers   = 5     // always five, in 1 and 2 players
	sthSoldRange  = 172.0 // their cone reaches further than the guards' (100) and the cops' (130)
	sthSoldDot    = 0.45  // (1.9.212: range +15 % and a wider cone, drawn from the same two numbers)
	sthSoldCatch  = 15.0  // closer than this, in alert or caution: captured
	sthPostFar    = 230.0 // a post is at least this far from the start
	sthPostEdge   = 70.0  // ...and this far from the edge of the party
	sthRadioCD    = 2.6   // seconds between two position reports on the radio
	sthRadioShow  = 2.4   // seconds a radio bubble stays
	sthRushRed    = 66.0  // running speed of the alert
	sthRushYellow = 50.0
	sthReturnSpd  = 32.0
)

// sdState: what a soldier is doing.
type sdState int

const (
	sdWait   sdState = iota // standing, looking round
	sdRoam                  // walking to a point of his round
	sdRush                  // running to a spot (a warning, a sector of the search)
	sdReturn                // going back to his zone
)

// sthTempo: how active a soldier is in a phase (the index is sthCalm / sthRed / sthYellow).
type sthTempo struct {
	speed            float64 // walking speed of the round
	turn             float64 // seconds between two turns of the head
	waitMin, waitMax float64 // seconds standing between two points
	radius           float64 // how far from the centre of his zone he roams
}

var sthTempos = [3]sthTempo{
	sthCalm:   {24, 1.8, 1.5, 3.0, 85},
	sthRed:    {60, 0.45, 0.15, 0.45, 140},
	sthYellow: {38, 0.9, 0.7, 1.4, 110},
}

type sthSoldier struct {
	id      int
	pos     Vec
	vel     Vec
	dir     Dir
	cs      *CharSet
	post    Vec // his safety zone
	center  Vec // where he roams now (the post in calm, a sector of the search in alert)
	rushTo  Vec
	state   sdState
	path    []Vec
	timer   float64
	turnT   float64
	anim    float64
	curSpd  float64
	moving  bool
	repath  float64
	say     string  // the walkie bubble
	sayT    float64 // seconds left of it
	mark    string  // "!" or "?" over his head
	markT   float64
	scanT   float64
	walked  float64 // distance walked in the party (the tests compare the phases with it)
	turns   int     // turns of the head (the same)
	waitS   float64 // seconds standing (the turns are counted against it)
	spotT   float64 // seconds left of the "he has seen you" mark of the cone
	caught  bool
	sawPlay bool // he has the player in his cone this frame
}

// sthRadioLine: a line waiting for its turn on the radio.
type sthRadioLine struct {
	at   float64 // game time at which it is said
	from *sthSoldier
	text string
}

// ---- look -----------------------------------------------------------------------------------

// sthSoldierSpec: the soldier of the mode, procedural like everybody (camouflage uniform, helmet, rifle). Each of the
// five has his own face, build and shade so that they can be told apart, but they read as one unit.
func sthSoldierSpec(i int) CharSpec {
	r := rand.New(rand.NewSource(int64(2040 + i*131)))
	s := genericSpec(r)
	s.Female = i == 3
	s.Name = ""
	s.Skin = hx([]uint32{0xe0b890, 0xc89868, 0x9a6a44, 0xe8c4a0, 0x7a4c30}[i%5])
	s.Hair, s.Hair2, s.Beard = hx(0x2a1c10), HairShort, 0
	if s.Female {
		s.Hair2 = HairBob
	}
	base := []uint32{0x6a8c48, 0x78903e, 0x5a8040, 0x7a9650, 0x688a44}[i%5]
	dark := []uint32{0x4a3a22, 0x3a4a22, 0x46341e, 0x3e4c28, 0x50402a}[i%5] // brown / dark green blotches on the green
	s.Top, s.Bottom, s.Pattern = TopLong, BotPants, 1                       // dithered camouflage on the shirt
	s.Shirt, s.Shirt2 = hx(base), hx(dark)
	s.Pants, s.Shoes = hx(0x4a5c30), hx(0x161410)
	s.Hat, s.HatCol, s.Accent = HatHelmet, hx(0x5a7238), hx(0x2a3a1e)
	s.Glasses = []int{GlassNone, GlassShades, GlassNone, GlassShades, GlassNone}[i%5]
	s.Body = []int{BodyBig, BodyNormal, BodyBig, BodySlim, BodyBig}[i%5]
	s.Stature = []int{0, 0, 1, 0, -1}[i%5]
	s.Carry = HoldRifle
	s.Mask, s.MaskKind, s.Weapon, s.Ride = color.RGBA{}, 0, 0, 0
	return s
}

// ---- placing them -----------------------------------------------------------------------------

// sthPickPosts: n posts spread over the free ground (farthest point first), every one reachable from the start and
// away from it. Deterministic for a level (own dice).
func (g *Game) sthPickPosts(rng *rand.Rand, n int) []Vec {
	l := g.lvl
	start := l.Def.Start
	var cand []Vec
	for tries := 0; tries < 900 && len(cand) < 220; tries++ {
		c := l.RandomRoam(rng)
		if !l.Free(c) || l.SolidP(c.X, c.Y) || dist(c, start) < sthPostFar || c.X < sthPostEdge || c.Y < sthPostEdge || c.X > l.W-sthPostEdge || c.Y > l.H-sthPostEdge {
			continue
		}
		cand = append(cand, c)
	}
	var posts []Vec
	reach := map[int]bool{}
	ok := func(i int) bool {
		if v, seen := reach[i]; seen {
			return v
		}
		v := len(l.Path(start, cand[i])) > 0
		reach[i] = v
		return v
	}
	for len(posts) < n && len(cand) > 0 {
		type sc struct {
			i int
			s float64
		}
		var order []sc
		for i, c := range cand {
			m := 0.6*dist(c, start) - 0.35*dist(c, Vec{l.W / 2, l.H / 2}) // spread, but towards the middle of the party
			for _, p := range posts {
				m = math.Min(m, dist(c, p))
			}
			order = append(order, sc{i, m})
		}
		sort.SliceStable(order, func(a, b int) bool { return order[a].s > order[b].s })
		picked := -1
		for _, o := range order {
			if ok(o.i) {
				picked = o.i
				break
			}
		}
		if picked < 0 {
			break
		}
		posts = append(posts, cand[picked])
		cand = append(cand[:picked], cand[picked+1:]...)
		reach = map[int]bool{} // the indexes moved
	}
	for len(posts) < n { // a very small party: the rest wait round the start, well apart
		k := float64(len(posts))
		posts = append(posts, l.NearestFree(Vec{start.X + 60 + 40*k, start.Y + 30*math.Sin(k*2.1)}))
	}
	return posts
}

// sthSpawnSoldiers puts the five soldiers on their posts.
func (g *Game) sthSpawnSoldiers() {
	s := &g.sth
	s.sold = nil
	s.rng = rand.New(rand.NewSource(int64(g.levelIdx)*7919 + 2041))
	for i, post := range g.sthPickPosts(rand.New(rand.NewSource(int64(g.levelIdx)*31+7)), sthSoldiers) {
		sp := sthSoldierSpec(i)
		sd := &sthSoldier{id: i, pos: post, post: post, center: post, dir: Dir(i % 4), cs: newCharSet(&sp), state: sdWait}
		sd.timer = 0.5 + s.rng.Float64()*2
		sd.turnT = sthTempos[sthCalm].turn
		s.sold = append(s.sold, sd)
	}
}

// ---- radio ----------------------------------------------------------------------------------------

// sthZoneName: where in the party a point is (north / south / east / west / centre), for the radio.
func sthZoneName(p Vec) string {
	dx, dy := p.X-screenW/2, p.Y-screenH/2
	switch {
	case math.Abs(dx) < 150 && math.Abs(dy) < 100:
		return "¡Última posición: zona centro!"
	case math.Abs(dx)*0.6 > math.Abs(dy):
		if dx > 0 {
			return "¡Última posición: zona este!"
		}
		return "¡Última posición: zona oeste!"
	case dy > 0:
		return "¡Última posición: zona sur!"
	}
	return "¡Última posición: zona norte!"
}

// sthTalk: a soldier says a line on the walkie-talkie now (bubble + radio icon).
func (g *Game) sthTalk(sd *sthSoldier, text string) {
	if sd == nil {
		return
	}
	sd.say, sd.sayT = text, sthRadioShow
	g.sth.radios++
	g.sth.lastSay = text
}

// sthQueue: a line for later (the answer on the radio).
func (g *Game) sthQueue(delay float64, from *sthSoldier, text string) {
	g.sth.radioQ = append(g.sth.radioQ, sthRadioLine{at: g.time + delay, from: from, text: text})
}

func (g *Game) sthNearestSoldier(at Vec, not *sthSoldier) *sthSoldier {
	var best *sthSoldier
	bd := math.MaxFloat64
	for _, sd := range g.sth.sold {
		if sd == not {
			continue
		}
		if d := dist(sd.pos, at); d < bd {
			best, bd = sd, d
		}
	}
	return best
}

// sthShare: somebody has the player's position; every soldier now knows it (the walkie-talkie).
func (g *Game) sthShare(at Vec, from *sthSoldier, speak bool) {
	s := &g.sth
	s.lastKnown, s.lastKnownT, s.hasKnown = at, g.time, true
	if !speak || g.time < s.radioFree {
		return
	}
	s.radioFree = g.time + sthRadioCD
	if from == nil {
		from = g.sthNearestSoldier(at, nil)
	}
	g.sthTalk(from, sthZoneName(at))
	if o := g.sthNearestSoldier(at, from); o != nil && s.phase == sthRed {
		g.sthQueue(1.0, o, "Recibido, cambio.")
	}
}

// ---- alert / dispatch -------------------------------------------------------------------------------

// sthDispatch: a warning at `at`. In ALERT every soldier goes to a sector round it (the nearest one to the exact
// spot); in CAUTION only the nearest goes to look. at least ONE runs to the spot.
func (g *Game) sthDispatch(at Vec) {
	s := &g.sth
	order := append([]*sthSoldier(nil), s.sold...)
	if len(order) == 0 {
		return
	}
	sort.SliceStable(order, func(a, b int) bool { return dist(order[a].pos, at) < dist(order[b].pos, at) })
	for k, sd := range order {
		if s.phase != sthRed && k > 0 {
			break
		}
		to := at
		if k > 0 {
			ang := (float64(k)/float64(len(order)-1))*2*math.Pi + float64(s.alerts)
			to = g.lvl.NearestFree(Vec{at.X + math.Cos(ang)*(90+20*float64(k)), at.Y + math.Sin(ang)*(60+14*float64(k))})
		}
		sd.rushTo = to
		if k == 0 {
			sd.rushTo = at
		}
		if p := g.lvl.Path(sd.pos, sd.rushTo); len(p) > 0 {
			sd.path = p
		} else {
			sd.path = nil
		}
		sd.center = sd.rushTo
		sd.state, sd.repath = sdRush, 0
		sd.mark, sd.markT = "!", 1.4
		if k == 0 {
			sd.dir = faceTo(sd.pos, at)
		}
	}
	s.responder = order[0]
	s.alerts++
}

// sthGoHome: the alert is over: everybody back to his zone.
func (g *Game) sthGoHome() {
	for _, sd := range g.sth.sold {
		sd.center = sd.post
		sd.state, sd.path = sdReturn, g.lvl.Path(sd.pos, sd.post)
		sd.mark, sd.markT = "", 0
	}
}

// sthSetPhase: the one place where the phase changes (calm / red / yellow).
func (g *Game) sthSetPhase(ph int, t float64) {
	s := &g.sth
	old := s.phase
	s.phase, s.t = ph, t
	if ph != sthCalm { // the box does not work with any alert: it is gone and cannot be put on until it is calm again
		for i := 0; i < 2; i++ {
			if sp := s.of(i); sp.box {
				sp.box, sp.still, sp.sus = false, 0, 0
				s.boxBlown = 2.5
			}
		}
	}
	if old == ph {
		return
	}
	switch ph {
	case sthYellow:
		if old == sthRed {
			g.sthTalk(g.sthNearestSoldier(s.lastKnown, nil), "Lo hemos perdido. Ojo abierto, cambio.")
		}
	case sthCalm:
		g.sthGoHome()
		g.sthTalk(g.sthNearestSoldier(s.lastKnown, nil), "Zona despejada. A los puestos.")
	}
}

// sthBodyFound: a soldier saw a body (or a witness reported one): CAUTION and the nearest soldier goes to see it.
func (g *Game) sthBodyFound(at Vec, finder *sthSoldier) {
	s := &g.sth
	if g.time < s.bodyFree {
		return
	}
	s.bodyFree = g.time + 6
	s.bodies++
	if s.phase == sthCalm {
		g.sthSetPhase(sthYellow, sthYellowTime)
	} else if s.phase == sthYellow {
		s.t = math.Max(s.t, sthYellowTime)
	}
	g.sthShare(at, nil, false)
	if finder == nil {
		finder = g.sthNearestSoldier(at, nil)
	}
	g.sthTalk(finder, "Cuerpo localizado, cambio.")
	if s.phase == sthYellow {
		g.sthDispatch(at)
	}
}

// sthPoliceCall: the "call the police" of the normal game, here a report to the soldiers.
func (g *Game) sthPoliceCall(at Vec, informed bool) {
	if informed {
		g.stealthDetect()
		return
	}
	g.sthBodyFound(at, nil)
}

// stealthAttackSoldier: the player hits at a soldier in front of him. Nothing hurts a soldier: it is only noise and
// it gives the player away. True when the blow went to a soldier (no knife swing).
func (g *Game) stealthAttackSoldier(p *Player) bool {
	if !g.stealth || p == nil {
		return false
	}
	for _, sd := range g.sth.sold {
		if dist(sd.pos, p.pos) < 30 {
			g.snd.Play("thud")
			g.sth.hitSoldier++
			sd.mark, sd.markT = "!", 1.2
			g.say("Los soldados son inmunes: ¡el golpe ha hecho ruido!")
			sd.dir = faceTo(sd.pos, p.pos)
			g.stealthDetectBy(p)
			return true
		}
	}
	return false
}

// ---- seeing ---------------------------------------------------------------------------------------

func (g *Game) sthRange() float64 {
	if g.sth.phase == sthRed {
		return sthSoldRange * 1.15
	}
	return sthSoldRange
}

// sthSoldierSees: does this soldier have the point in his cone?
func (g *Game) sthSoldierSees(sd *sthSoldier, at Vec) bool {
	return g.sees(sd.pos, sd.dir, at, g.sthRange(), sthSoldDot)
}

// ---- update ---------------------------------------------------------------------------------------

func (g *Game) updateSoldiers(dt float64) {
	s := &g.sth
	for i := 0; i < len(s.radioQ); {
		q := s.radioQ[i]
		if g.time >= q.at {
			g.sthTalk(q.from, q.text)
			s.radioQ = append(s.radioQ[:i], s.radioQ[i+1:]...)
			continue
		}
		i++
	}
	tp := sthTempos[s.phase]
	for _, sd := range s.sold {
		g.sthSoldierTick(sd, tp, dt)
	}
	g.sthSeparate(dt)
}

func (g *Game) sthPickPoint(sd *sthSoldier, tp sthTempo) {
	l := g.lvl
	for tries := 0; tries < 8; tries++ {
		ang, r := g.sth.rng.Float64()*2*math.Pi, 25+g.sth.rng.Float64()*(tp.radius-25)
		to := l.NearestFree(Vec{sd.center.X + math.Cos(ang)*r, sd.center.Y + math.Sin(ang)*r*0.75})
		if dist(to, sd.center) > tp.radius*1.4 {
			continue
		}
		if p := l.Path(sd.pos, to); len(p) > 0 {
			sd.path, sd.state = p, sdRoam
			return
		}
	}
	sd.state, sd.timer = sdWait, 0.5
}

func (g *Game) sthSoldierTick(sd *sthSoldier, tp sthTempo, dt float64) {
	s := &g.sth
	sd.moving = false
	if sd.sayT > 0 {
		sd.sayT -= dt
	}
	if sd.markT > 0 {
		if sd.markT -= dt; sd.markT <= 0 {
			sd.mark = ""
		}
	}
	if sd.spotT > 0 {
		sd.spotT -= dt
	}
	// the players: in alert / caution he chases who he sees and captures who he reaches
	sd.sawPlay = false
	for _, p := range g.players() {
		if p.dead || p.hidden {
			continue
		}
		if g.sthSoldierSees(sd, p.pos) && !g.stealthBoxed(p) {
			sd.sawPlay = true
			if s.phase != sthCalm {
				sd.spotT = 0.6
				sd.repath -= dt
				if sd.repath <= 0 {
					sd.repath = 0.3
					sd.path, sd.state = g.lvl.Path(sd.pos, p.pos), sdRush
					sd.rushTo = p.pos
					sd.center = p.pos
					if g.time-s.lastKnownT > 0.8 {
						g.sthShare(p.pos, sd, g.time >= s.radioFree)
					}
				}
				if dist(sd.pos, p.pos) < sthSoldCatch && !sd.caught {
					sd.caught = true
					s.captures++
					g.withPlayer(p, func() { g.die("Los soldados te han capturado") })
				}
			}
		}
	}
	// bodies in his cone
	if sd.scanT -= dt; sd.scanT <= 0 {
		sd.scanT = 0.4
		for _, b := range g.bodies {
			if !b.reported && !b.carried && !b.bagged && g.sthSoldierSees(sd, b.pos) {
				b.reported = true
				g.sthBodyFound(b.pos, sd)
				break
			}
		}
	}
	// movement
	switch sd.state {
	case sdWait:
		sd.timer -= dt
		sd.waitS += dt
		if sd.turnT -= dt; sd.turnT <= 0 {
			sd.turnT = tp.turn
			sd.dir = Dir((int(sd.dir) + 1 + s.rng.Intn(3)) % 4) // looks round: a different way every time
			sd.turns++
		}
		if sd.timer <= 0 {
			if dist(sd.pos, sd.center) > tp.radius*1.5 {
				sd.state, sd.path = sdReturn, g.lvl.Path(sd.pos, sd.center)
			} else {
				g.sthPickPoint(sd, tp)
			}
		}
	case sdRoam:
		g.sthWalk(sd, tp.speed, dt, func() {
			sd.state, sd.timer = sdWait, tp.waitMin+s.rng.Float64()*(tp.waitMax-tp.waitMin)
		})
	case sdRush:
		spd := sthRushRed
		if s.phase != sthRed {
			spd = sthRushYellow
		}
		g.sthWalk(sd, spd, dt, func() {
			sd.state, sd.timer = sdWait, 0.3
		})
	case sdReturn:
		spd := sthReturnSpd
		if s.phase == sthRed {
			spd = sthRushRed
		}
		g.sthWalk(sd, spd, dt, func() { sd.state, sd.timer = sdWait, 0.5 })
	}
	if sd.moving {
		sd.anim += dt * stridePhase(sd.curSpd)
	}
}

// sthWalk moves a soldier along his path; done runs when he arrives (or has no path).
func (g *Game) sthWalk(sd *sthSoldier, speed, dt float64, done func()) {
	if len(sd.path) == 0 {
		done()
		return
	}
	before := sd.pos
	m, arr := followIce(&sd.pos, &sd.vel, &sd.dir, &sd.path, speed*paceK, dt, slipLaw)
	sd.moving, sd.curSpd = m, speed
	sd.walked += dist(before, sd.pos)
	if arr {
		done()
	}
}

// sthSeparate: the soldiers do not stand fused together.
func (g *Game) sthSeparate(dt float64) {
	const minDist, push = 14.0, 36.0
	for _, a := range g.sth.sold {
		var fx, fy float64
		for _, o := range g.sth.sold {
			if o == a {
				continue
			}
			dx, dy := a.pos.X-o.pos.X, a.pos.Y-o.pos.Y
			if d := math.Hypot(dx, dy); d > 0 && d < minDist {
				k := (minDist - d) / minDist
				fx += dx / d * k
				fy += dy / d * k
			}
		}
		np := Vec{a.pos.X + fx*push*dt, a.pos.Y + fy*push*dt}
		if (fx != 0 || fy != 0) && g.lvl.Free(np) && !g.lvl.SolidP(np.X, np.Y) {
			a.pos = np
		}
	}
}

// ---- drawing --------------------------------------------------------------------------------------

func sthSoldierPose(g *Game, sd *sthSoldier) (int, float64) {
	switch {
	case sd.moving && sd.state == sdRush && g.sth.phase == sthRed:
		return AnimRun, sd.anim
	case sd.moving:
		return AnimWalk, sd.anim
	}
	return AnimIdle, g.time*1.2 + sd.pos.X
}

// stealthDrawItems: the soldiers, in the depth order of the people (draw.go).
func (g *Game) stealthDrawItems(dst *ebiten.Image) []drawItem {
	if !g.stealth {
		return nil
	}
	var items []drawItem
	for _, sd := range g.sth.sold {
		sd := sd
		items = append(items, drawItem{sd.pos.Y, func() {
			g.glowWatcher(dst, sd.pos, color.RGBA{110, 220, 70, 46})
			anim, phase := sthSoldierPose(g, sd)
			g.drawActor(dst, sd.cs, anim, phase, sd.pos, sd.dir, 0, false)
		}})
	}
	return items
}

// drawSoldierCones: the cone of every soldier, as the guards' ones of the old mode.
func (g *Game) drawSoldierCones(dst *ebiten.Image, alpha uint8) {
	for _, sd := range g.sth.sold {
		col := rgba(0xffa030, alpha)
		if sd.spotT > 0 {
			col = rgba(0xff3020, alpha+30)
		}
		g.stealthCone(dst, sd.pos, sd.dir, g.sthRange(), sthSoldDot, col)
	}
}

// sthRadioIcon: a small walkie-talkie (antenna, body, grille) at x,y (top left), 9 x 12 px, with two radio waves.
func sthRadioIcon(dst *ebiten.Image, x, y float64) {
	ink, body, hi := rgb(0x10140c), rgb(0x56683a), rgb(0xa8c070)
	fillRect(dst, x+1, y, 2, 4, ink)             // antenna
	fillRect(dst, x+1, y+1, 1, 3, hi)            //
	fillRect(dst, x, y+3, 7, 9, ink)             // outline
	fillRect(dst, x+1, y+4, 5, 7, body)          // body
	fillRect(dst, x+2, y+5, 3, 2, rgb(0x1c2a14)) // screen
	fillRect(dst, x+2, y+8, 3, 1, hi)            // grille
	fillRect(dst, x+2, y+10, 3, 1, hi)
	fillRect(dst, x+8, y+1, 1, 1, rgb(0xf0e060)) // waves
	fillRect(dst, x+9, y+3, 1, 1, rgb(0xf0e060))
	fillRect(dst, x+9, y, 1, 1, rgb(0xf0e060))
}

// drawSoldierTalk: the walkie bubbles and the "!" / "?" marks, over everything (after the lighting).
func (g *Game) drawSoldierTalk(dst *ebiten.Image) {
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	type box struct{ x, y, w, h float64 }
	var placed []box
	for _, sd := range g.sth.sold {
		px, top := math.Round(g.wx(sd.pos.X)), math.Round(g.wy(sd.pos.Y))-46*sc
		if sd.mark != "" && sd.sayT <= 0 {
			col := sthColRed
			if sd.mark == "?" {
				col = sthColYellow
			}
			g.bigText(dst, sd.mark, px, top-22, col, rgb(0x20100a), 2)
		}
		if sd.sayT <= 0 || sd.say == "" {
			continue
		}
		const padX, padY, iconW = 6.0, 4.0, 14.0
		tw, th := g.bubbleFor(sd.say, 1, 0, padY, true)
		w, h := math.Ceil(tw)+2*padX+iconW, th+2*padY
		x := math.Round(px - w/2)
		x = math.Max(16, math.Min(screenW-16-w, x))
		y := math.Round(top - h - 8)
		if y < 16 {
			y = 16
		}
		for moved := true; moved; { // two bubbles never overlap
			moved = false
			for _, b := range placed {
				if x < b.x+b.w+4 && b.x < x+w+4 && y < b.y+b.h+4 && b.y < y+h+4 {
					y = b.y + b.h + 6
					moved = true
				}
			}
		}
		placed = append(placed, box{x, y, w, h})
		fillRect(dst, x-1, y-1, w+2, h+2, rgb(0x10140c))
		fillRect(dst, x, y, w, h, rgb(0x1c2614))
		fillRect(dst, x, y, w, 1, rgb(0x8ab04a))
		sthRadioIcon(dst, x+padX-1, y+math.Round((h-12)/2))
		g.textInBox(dst, sd.say, x+padX+iconW, y, w-2*padX-iconW, h, rgb(0xe4f0c8), 1, true)
		fillRect(dst, math.Max(x+4, math.Min(x+w-8, px-2)), y+h, 4, 3, rgb(0x1c2614)) // the tail
	}
}
