package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The rules of the bonus parties WALLY and ALL AGAINST YOU (v1.9.204). One state, g.bonus (nil in every other party), and a
// handful of hooks in game.go that do nothing when it is nil:
//   bonusSetup (end of loadLevel), bonusIntroBegin/Tick/Draw (the objective card, as maze_intro.go), bonusTick (every frame),
//   bonusBlock (killGuest: the ghosts of WALLY cannot die), bonusCheckDone, bonusGuestUpdate (the hunters), bonusHearts (HUD).
//
// WALLY: everybody wears the SAME character (picked at random every load) but one, who differs in a small detail (his shoes, a
// hat, the glasses, a beard...). Kill the odd one to win. The others are "ghosts": a blow only makes a short "bloop" and a small
// push (no transparency, no tint: they look exactly like the real ones).
// ALL AGAINST YOU: every guest hunts you in staggered waves (chase_crowd.go), three hearts per player, no police; win by killing
// everybody.
// ---------------------------------------------------------------------------

const (
	wallyGuests   = 60   // x1.4 at the start, trimmed by the cap to the 65-70 of every party (cap.go)
	wallyHintSecs = 60.0 // seconds without finding him before the hint shows
	wallyPushDist = 7.0
	huntGuests    = 46
	huntWave0     = 3.0  // seconds until the first wave
	huntWaveGap   = 14.0 // seconds between waves
	huntWaves     = 4
	huntHearts    = 3 // v1.9.205: three hearts (it was five)
	huntImmT      = 1.6
)

// the detail of the odd one
const (
	wallyKindShoes = iota
	wallyKindHat
	wallyKindGlasses
	wallyKindBeard
	wallyKinds
)

// tests: a fixed seed / a fixed detail (0 = random; the detail is 1 + wallyKind*)
var (
	wallySeedOverride int64
	wallyKindOverride int
)

type bonusState struct {
	kind    string // wallyIcon or huntedIcon
	introT  float64
	introAt float64
	t       float64
	// WALLY
	odd     *Guest
	oddKind int
	base    CharSpec
	hinted  bool
	face    map[*Guest]Dir // the direction every guest takes when he stands still (wally_crowd.go)
	fat     [2]float64     // the fatigue of each player, 0..1 (wally_tired.go)
	tired   [2]float64     // seconds left of the exhaustion of each player
	// ALL AGAINST YOU
	crowd  *chaseCrowd
	waveOn [huntWaves]bool
	hp     [2]int
	imm    [2]float64
}

// bonusOn: the party in course is WALLY or ALL AGAINST YOU.
// (by the definition, not by g.bonus: the festival and the other random extras ask before bonusSetup has run)
func (g *Game) bonusOn() bool {
	return g.lvl != nil && g.lvl.Def != nil && (g.lvl.Def.Icon == wallyIcon || g.lvl.Def.Icon == huntedIcon)
}

func (g *Game) wallyOn() bool  { return g.bonusOn() && g.bonus != nil && g.bonus.kind == wallyIcon }
func (g *Game) huntedOn() bool { return g.bonusOn() && g.bonus != nil && g.bonus.kind == huntedIcon }

// wallyOddSpec: the spec of the odd one: the base with ONE detail changed (kind: wallyKind*).
func wallyOddSpec(base CharSpec, kind int, r *rand.Rand) CharSpec {
	s := base
	switch kind {
	case wallyKindShoes:
		if wallyLum(s.Shoes) < 90 { // dark shoes -> bright red; light shoes -> black
			s.Shoes = hx(0xd8302c)
		} else {
			s.Shoes = hx(0x14141a)
		}
	case wallyKindHat:
		if s.Hat != HatNone {
			s.Hat = HatNone
		} else {
			s.Hat, s.HatCol = HatBeanie, hx(0xd8302c)
		}
	case wallyKindGlasses:
		if s.Glasses != GlassNone {
			s.Glasses = GlassNone
		} else {
			s.Glasses = GlassRound
		}
	default:
		if s.Beard != 0 {
			s.Beard = 0
		} else {
			s.Beard = 1
		}
	}
	return s
}

func wallyLum(c color.RGBA) int { return (int(c.R)*3 + int(c.G)*6 + int(c.B)) / 10 }

// wallySpecsDiffer: how many of the fields that make the look differ (the test of "exactly one detail").
func wallySpecsDiffer(a, b *CharSpec) int {
	n := 0
	if a.Shoes != b.Shoes {
		n++
	}
	if a.Hat != b.Hat || (a.Hat != HatNone && a.HatCol != b.HatCol) {
		n++
	}
	if a.Glasses != b.Glasses {
		n++
	}
	if a.Beard != b.Beard {
		n++
	}
	return n
}

// bonusSetup: the end of loadLevel. Arms the state (or clears it in every other party).
func (g *Game) bonusSetup() {
	g.bonus = nil
	if g.lvl == nil || g.lvl.Def == nil || g.fromEditor {
		return
	}
	switch g.lvl.Def.Icon {
	case wallyIcon:
		g.wallySetup()
	case huntedIcon:
		g.huntedSetup()
	}
}

func (g *Game) wallySetup() {
	g.wallyDemoInit() // -wallydemo (captures)
	s := &bonusState{kind: wallyIcon}
	r := rand.New(rand.NewSource(rand.Int63()))
	if wallySeedOverride != 0 {
		r = rand.New(rand.NewSource(wallySeedOverride))
	}
	base := randomGuestSpec(r)
	base.Skin.A, base.noOverride = 255, true
	// the look every guest shares; the shoes are never so light that the odd pair is not visible
	s.base = base
	s.oddKind = r.Intn(wallyKinds)
	if wallyKindOverride > 0 {
		s.oddKind = (wallyKindOverride - 1) % wallyKinds
	}
	odd := wallyOddSpec(base, s.oddKind, r)
	g.wallyCrowdSetup(s, r) // +30 guests, spread out, with their faces (wally_crowd.go)
	same := newCharSet(&base)
	var cands []*Guest
	for _, gu := range g.guests {
		if gu.perf != "" || gu.py != nil {
			continue
		}
		gu.cs, gu.name, gu.famousOK = same, "", true
		cands = append(cands, gu)
	}
	if len(cands) > 0 {
		s.odd = cands[r.Intn(len(cands))]
		s.odd.cs = newCharSet(&odd)
	}
	g.bonus = s
}

func (g *Game) huntedSetup() {
	s := &bonusState{kind: huntedIcon}
	for i := range s.hp {
		s.hp[i] = huntHearts
	}
	s.crowd = newChaseCrowd(chaseCfg{
		Speed: 50, See: 215, Hear: 140, Shout: 220, Reach: 22, // v1.9.205: fiercer, and they see you from farther than in any other party (never through a wall)
		WindT: 0.5, StrikeT: 0.15, RecoverT: 1.0, HitR: 17, MaxStrike: 4, GiveUp: 12, EnrolGap: 1.2,
		MaxChase: func() int { return g.huntChaseCap() },
		Awake:    func(z int) bool { return z >= 0 && z < huntWaves && s.waveOn[z] },
		Hit:      func(p *Player, from Vec, gu *Guest) { g.huntHit(p, from) },
	})
	g.bonus = s
	var list []*Guest
	for _, gu := range g.guests {
		if gu.perf != "" || gu.py != nil {
			continue
		}
		list = append(list, gu)
	}
	// the waves: the farthest from the start are the last ones to come (stable order by distance)
	start := g.lvl.Def.Start
	for a := 1; a < len(list); a++ {
		for b := a; b > 0 && dist(list[b].pos, start) < dist(list[b-1].pos, start); b-- {
			list[b], list[b-1] = list[b-1], list[b]
		}
	}
	for i, gu := range list {
		s.crowd.add(gu, i*huntWaves/maxI(1, len(list)))
	}
}

// huntChaseCap: the most hunters on the chase at once; it grows with the waves (3, 5, 7, 9 with the waves; +2 with two players, never above 12). Row 5 of the list: a novice must beat it, so the first wave is only three.
func (g *Game) huntChaseCap() int {
	s := g.bonus
	if s == nil {
		return 3
	}
	n := 0
	for _, on := range s.waveOn {
		if on {
			n++
		}
	}
	c := 1 + 2*maxI(1, n)
	if g.is2P() {
		c += 2
	}
	return minI(c, 12)
}

// huntHit: a blow of a hunter lands on a player.
func (g *Game) huntHit(p *Player, from Vec) {
	s := g.bonus
	if s == nil || p == nil || p.dead || g.safeFrom(p) {
		return
	}
	i := minI(maxI(p.idx, 0), 1)
	if s.imm[i] > 0 {
		return
	}
	s.hp[i]--
	s.imm[i] = huntImmT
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
		g.withPlayer(p, func() { g.die("Todos los invitados han ido a por ti") })
	}
}

// ---- the frame -------------------------------------------------------------------------------------------------

func (g *Game) bonusTick(dt float64) {
	s := g.bonus
	if s == nil || g.mode != ModePlay {
		return
	}
	s.t += dt
	switch s.kind {
	case wallyIcon:
		g.wallyFatigueTick(dt)
		g.wallyDemoTick()
		if !s.hinted && s.t >= wallyHintSecs && s.odd != nil && !s.odd.out() {
			s.hinted = true
			g.say(wallyHint(s.oddKind))
		}
	case huntedIcon:
		for i := range s.imm {
			if s.imm[i] > 0 {
				s.imm[i] -= dt
			}
		}
		for z := 0; z < huntWaves; z++ {
			if !s.waveOn[z] && s.t >= huntWave0+float64(z)*huntWaveGap {
				s.waveOn[z] = true
				if z > 0 {
					g.say("Llega otra oleada de invitados furiosos")
				}
			}
		}
		s.crowd.tick(g, dt)
	}
}

// bonusGuestUpdate: the hook of updateGuest. True = the guest is a hunter now and took the frame.
func (g *Game) bonusGuestUpdate(gu *Guest, dt float64) bool {
	s := g.bonus
	if s == nil || s.crowd == nil || g.mode != ModePlay {
		return false
	}
	return s.crowd.step(g, gu, dt)
}

// bonusBlock: the hook of killGuest. True = the blow does not kill (the ghosts of WALLY): a "bloop" and a small push.
func (g *Game) bonusBlock(gu *Guest, byPlayer bool) bool {
	s := g.bonus
	if s == nil || s.kind != wallyIcon || gu == s.odd || gu.out() || gu.perf != "" {
		return false
	}
	if !byPlayer {
		return true
	}
	g.snd.Play("squeak")
	if g.p != nil {
		d := math.Max(1, dist(gu.pos, g.p.pos))
		np := Vec{gu.pos.X + (gu.pos.X-g.p.pos.X)/d*wallyPushDist, gu.pos.Y + (gu.pos.Y-g.p.pos.Y)/d*wallyPushDist}
		if g.lvl.Free(np) && !g.lvl.SolidP(np.X, np.Y) {
			gu.pos = np
		}
	}
	gu.icon, gu.iconT = "...", 0.8
	g.burst(Vec{gu.pos.X, gu.pos.Y - 18}, 5, 40, rgb(0xe8e0f8), 0.35, 1, 60)
	return true
}

// wallyWon: WALLY is over, the odd one is dead.
func (g *Game) wallyWon() bool {
	s := g.bonus
	return s != nil && s.kind == wallyIcon && s.odd != nil && s.odd.out()
}

// bonusCheckDone: WALLY is won when the odd one is dead. True = this party takes the check (the normal one is skipped).
func (g *Game) bonusCheckDone() bool {
	s := g.bonus
	if s == nil || s.kind != wallyIcon {
		return false
	}
	if g.mode == ModePlay && g.wallyWon() && !g.slowBegin() {
		g.completeLevel()
	}
	return true
}

// wallyHint: the line after a minute without finding him.
func wallyHint(kind int) string {
	switch kind {
	case wallyKindShoes:
		return "Pista: mira los pies"
	case wallyKindHat:
		return "Pista: mira la cabeza"
	case wallyKindGlasses:
		return "Pista: mira las gafas"
	}
	return "Pista: mira la barba"
}

// ---- the objective card ----------------------------------------------------------------------------------------

func (g *Game) bonusIntroBegin(retry bool) {
	if g.bonus == nil || retry || thumbMode || g.fromEditor || g.walkBot || g.selftest > 0 {
		return
	}
	g.bonus.introT, g.bonus.introAt = mazeIntroSecs, 0
}

// bonusIntroTick: true while the card holds the game.
func (g *Game) bonusIntroTick(dt float64) bool {
	s := g.bonus
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return false
	}
	if actBack.justKeys() || pauseStartPressed() {
		s.introT = 0
		return false
	}
	s.introAt += dt
	s.introT -= dt
	if s.introAt >= mazeIntroMin && (actInteract.justEither() || actAttack.justEither()) {
		s.introT = 0
	}
	return s.introT > 0
}

func (g *Game) bonusIntroLines() [3]string {
	key := actionHintFor(actInteract, 0)
	if g.is2P() {
		key += " / " + actionHintFor(actInteract, 1)
	}
	title, sub := "ENCUENTRA AL DISTINTO", "Todos van igual menos uno: mátalo"
	if g.bonus != nil && g.bonus.kind == huntedIcon {
		title, sub = "SOBREVIVE Y MÁTALOS A TODOS", "Todos los invitados van a por ti"
	}
	return [3]string{tr(title), tr(sub), fmt.Sprintf(tr("Pulsa %s para empezar"), key)}
}

func (g *Game) bonusIntroRect() (Rect, [3]float64, [3]float64) {
	ls := g.bonusIntroLines()
	scales := [3]float64{pxScale(3), pxScale(1), pxScale(1)}
	var ws, hs [3]float64
	mw, th := 0.0, 0.0
	for i, l := range ls {
		ws[i], hs[i] = g.bubbleFor(l, scales[i], 0, 0, true)
		mw = math.Max(mw, ws[i])
		th += hs[i]
	}
	const pad, gap = 16.0, 14.0
	w, h := mw+2*pad, th+2*gap+2*pad
	return R(math.Round(screenW/2-w/2), math.Round(screenH/2-h/2), w, h), ws, hs
}

func (g *Game) bonusIntroDraw(dst *ebiten.Image) {
	s := g.bonus
	if s == nil || s.introT <= 0 || g.mode != ModePlay {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x05030a, 120))
	r, _, hs := g.bonusIntroRect()
	fillRect(dst, r.X, r.Y, r.W, r.H, rgba(0x08060f, 235))
	edge := rgba(0xe040a0, 255)
	fillRect(dst, r.X, r.Y, r.W, 2, edge)
	fillRect(dst, r.X, r.Y+r.H-2, r.W, 2, edge)
	fillRect(dst, r.X, r.Y, 2, r.H, edge)
	fillRect(dst, r.X+r.W-2, r.Y, 2, r.H, edge)
	ls := g.bonusIntroLines()
	scales := [3]float64{pxScale(3), pxScale(1), pxScale(1)}
	cols := [3]color.RGBA{rgb(0xf0d85a), rgb(0xe8e0f8), rgb(0xb8b0d0)}
	if int(s.introAt*2)%2 == 0 {
		cols[2] = rgb(0xffffff)
	}
	y := r.Y + 16
	for i, l := range ls {
		g.textInBox(dst, l, r.X+16, y, r.W-32, hs[i], cols[i], scales[i], true)
		y += hs[i] + 14
	}
}

// bonusHearts: the hearts of ALL AGAINST YOU, where the maze draws its own (bottom right).
func (g *Game) bonusHearts(dst *ebiten.Image) {
	s := g.bonus
	if s == nil || s.kind != huntedIcon || g.bandOn() {
		return
	}
	for i, p := range g.players() {
		if p == nil {
			continue
		}
		b := mazeHeartsRect(i)
		fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 175))
		edge := rgba(0x6a5a9a, 190)
		if i == 1 {
			edge = rgba(0xc85a6a, 190)
		}
		fillRect(dst, b.X, b.Y, b.W, 1, edge)
		fillRect(dst, b.X, b.Y+b.H-1, b.W, 1, edge)
		fillRect(dst, b.X, b.Y, 1, b.H, edge)
		fillRect(dst, b.X+b.W-1, b.Y, 1, b.H, edge)
		for k := 0; k < huntHearts; k++ {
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

func init() {
	for k, v := range map[string]string{
		"ENCUENTRA AL DISTINTO":                   "FIND THE ODD ONE",
		"Todos van igual menos uno: mátalo":       "Everybody looks alike but one: kill him",
		"SOBREVIVE Y MÁTALOS A TODOS":             "SURVIVE AND KILL THEM ALL",
		"Todos los invitados van a por ti":        "Every guest is out to get you",
		"Todos los invitados han ido a por ti":    "Every guest came after you",
		"Pista: mira los pies":                    "Hint: look at the feet",
		"Pista: mira la cabeza":                   "Hint: look at the head",
		"Pista: mira las gafas":                   "Hint: look at the glasses",
		"Pista: mira la barba":                    "Hint: look at the beard",
		"Llega otra oleada de invitados furiosos": "Another wave of angry guests is coming",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	if _, ok := langDataEN[huntedTitle]; !ok {
		langDataEN[huntedTitle] = "ALL AGAINST YOU"
	}
}
