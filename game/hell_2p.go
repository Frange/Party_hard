package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// EL INFIERNO for TWO PLAYERS (v1.9.1). Two thrones: the red one (Satan) and a pink one (Satanasa, his partner). Both bosses have
// their own life (hellHP2P), their own state machine (the same code as the one of Satan, run "as" each boss: hellAsBoss swaps
// the embedded hellBoss of hellState with h.b2) and their own attacks: Satanasa never charges, she lashes three lanes of fire
// (atkWhip) and is a little faster. They take turns: only one of them winds up an attack at a time (hellMayAttack), so the
// players are never overwhelmed. Every hit rule is the old one, per player: the first blow of hell makes him a skeleton, the second
// kills him; if one of the two falls the other goes on and can lift him up by standing beside him for a few seconds (once per
// player); if both fall the screen restarts. Both bosses beaten = victory; the end puts player 1 on the red throne and player 2
// on the pink one.
// With the switch of the improved Satan (hell_v2.go) both of them teleport, scream, wrap themselves in lightning and summon imps.
// ---------------------------------------------------------------------------

const (
	hellHP2P      = 20  // blows each boss takes with two players
	hellRescueT   = 2.5 // seconds beside a fallen partner to lift him up
	hellRescueR   = 28.0
	hellWhipLen   = 140.0
	hellWhipHalf  = 10.0
	hellWhipSpan  = 0.6 // radians between the three lanes
	hellWhipFireT = 0.5
)

var hellApproach2 = Vec{532, 140} // where the second player stops in front of the pink throne

// hellAsBoss runs fn with boss i (0 Satan, 1 Satanasa) swapped into the embedded boss of hellState.
func (g *Game) hellAsBoss(i int, fn func()) {
	h := g.hell
	if h == nil || h.b2 == nil || i == h.kind {
		fn()
		return
	}
	h.hellBoss, *h.b2 = *h.b2, h.hellBoss
	fn()
	h.hellBoss, *h.b2 = *h.b2, h.hellBoss
}

// hellAs makes h.hits / h.immT / h.skelT the ones of player pl until the returned function is called (nested calls are safe).
// With one player it does nothing.
func (g *Game) hellAs(pl *Player) func() {
	h := g.hell
	if h == nil || !g.is2P() || pl == nil {
		return noFocus
	}
	want := pl
	if pl == g.first() {
		want = nil
	}
	if h.cur == want {
		return noFocus
	}
	swap := func() {
		h.hits, h.alt.hits = h.alt.hits, h.hits
		h.immT, h.alt.immT = h.alt.immT, h.immT
		h.skelT, h.alt.skelT = h.alt.skelT, h.skelT
	}
	old := h.cur
	swap()
	h.cur = want
	return func() {
		swap()
		h.cur = old
	}
}

// hellEach: fn for every player an area attack can reach (just g.p with one player), each as g.p with his own hits.
func (g *Game) hellEach(fn func(p *Player)) {
	if !g.is2P() || g.hell == nil {
		fn(g.p)
		return
	}
	for _, pl := range g.players() {
		if pl.dead {
			continue
		}
		pl := pl
		g.withPlayer(pl, func() {
			defer g.hellAs(pl)()
			fn(pl)
		})
	}
}

// hellNearestLive: the living player nearest to pos (nil when nobody lives).
func (g *Game) hellNearestLive(pos Vec) *Player {
	var best *Player
	bd := 1e18
	for _, pl := range g.players() {
		if pl.dead {
			continue
		}
		if d := dist(pl.pos, pos); d < bd {
			best, bd = pl, d
		}
	}
	return best
}

// hellAnyoneAlive: is a player still standing (the seated Satan waits for the last guest to die only while somebody can fight)?
func (g *Game) hellAnyoneAlive() bool {
	if !g.is2P() {
		return !g.p.dead
	}
	return g.livePlayers() > 0
}

// hellAnySkeleton: is any living player a skeleton now?
func (g *Game) hellAnySkeleton() bool {
	for _, pl := range g.players() {
		if pl.dead {
			continue
		}
		restore := g.hellAs(pl)
		sk := g.hell.hits == 1
		restore()
		if sk {
			return true
		}
	}
	return false
}

// hellMayAttack: may this boss start an attack now? With two they take turns and never attack at once.
func (g *Game) hellMayAttack() bool {
	h := g.hell
	if h.b2 == nil || h.b2.hp <= 0 || h.b2.dead {
		return true
	}
	if o := h.b2; o.sb == sbWind || o.sb == sbStrike || o.sb == sbTele {
		return false
	}
	return h.atkTurn == h.kind || h.atkTurnT > 3
}

// hellSpeedMul: Satanasa is a little faster than Satan.
func (h *hellBoss) speedMul() float64 {
	if h.kind == 1 {
		return 1.15
	}
	return 1
}

// hell2Setup: the second boss and the lives of the two (called by hellSetup with two players).
func (g *Game) hell2Setup() {
	h := g.hell
	h.hp = hellHP2P
	h.b2 = &hellBoss{kind: 1, hp: hellHP2P, pos: hellSeat2, face: -1, lastAtk: -1, v2: h.v2}
	h.b2.v2.force = 0
	if h.v2.force == 6 { // debug (-hellv2 6): her lash, with the player next to her
		h.v2.force, h.b2.v2.force = 0, 7
	}
	h.atkTurn = 0
}

// hell2Fight: the fight with two bosses (one frame): each runs its own state machine against the nearest living player.
func (g *Game) hell2Fight(dt float64) {
	h := g.hell
	h.atkTurnT += dt
	for i := 0; i < 2; i++ {
		g.hellAsBoss(i, func() {
			if h.dead {
				h.deadT += dt
				if h.deadT < hellDieT-0.3 {
					g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*30, h.pos.Y - 20 - g.rng.Float64()*30}, 2)
				}
				return
			}
			tgt := g.hellNearestLive(h.pos)
			if tgt == nil {
				return
			}
			g.withPlayer(tgt, func() {
				defer g.hellAs(tgt)()
				g.hellFight(dt)
			})
		})
	}
	g.hell2Rescue(dt)
	if h.dead && h.b2 != nil && h.b2.dead && h.deadT >= hellDieT && h.b2.deadT >= hellDieT {
		g.hellEndBegin()
	}
}

// hell2Down: the boss that is swapped in has fallen (the last blow). The other goes on; when both are down the end begins.
func (g *Game) hell2Down() {
	h := g.hell
	h.dead, h.deadT = true, 0
	h.drops = nil
	h.v2.bolts, h.v2.imps, h.v2.pushes = nil, nil, nil
	g.snd.Play("boom")
	g.snd.Play("rex_roar")
	g.shake = hellDieT
	g.flash = 0.4
	g.points += g.killVal(500)
	if h.kind == 1 {
		g.hellBanner("¡SATANASA HA CAÍDO!", "", 2.6)
	} else {
		g.hellBanner("¡SATÁN HA CAÍDO!", "", 2.6)
	}
	if h.b2 != nil && h.b2.dead {
		hellV2Fails = 0
	}
}

// hell2Rescue: the living partner stands beside the fallen one for hellRescueT seconds and lifts him up (a skeleton, once per player).
func (g *Game) hell2Rescue(dt float64) {
	h := g.hell
	for i, pl := range g.players() {
		o := g.otherPlayer(pl)
		if !pl.dead || o == nil || o.dead || h.revived[i&1] {
			h.rescue[i&1] = 0
			continue
		}
		if dist(o.pos, pl.pos) < hellRescueR {
			h.rescue[i&1] += dt
		} else {
			h.rescue[i&1] = math.Max(0, h.rescue[i&1]-dt*2)
		}
		if h.rescue[i&1] >= hellRescueT {
			g.hellLiftUp(pl, i&1)
		}
	}
}

// hellLiftUp: the fallen player gets up as a skeleton with the usual 2 s of immunity.
func (g *Game) hellLiftUp(pl *Player, i int) {
	h := g.hell
	h.revived[i], h.rescue[i] = true, 0
	pl.dead, pl.deathWhy = false, ""
	pl.knockT = 0.8
	pl.hidden, pl.carrying = false, nil
	pl.pos = g.lvl.NearestFree(pl.pos)
	if !isHellCS(pl.cs) {
		spec := hellSkeletonSpec(pl.cs.Spec)
		pl.cs = newCharSet(&spec)
	}
	restore := g.hellAs(pl)
	h.hits, h.immT = 1, hellImmT
	restore()
	g.snd.Play("win")
	g.burst(Vec{pl.pos.X, pl.pos.Y - 14}, 16, 70, rgb(0x70ff90), 0.7, 2, -20)
	g.burst(Vec{pl.pos.X, pl.pos.Y - 14}, 10, 60, rgb(0xe8e2cc), 0.7, 2, 100)
}

// ---- Satanasa's own attack: the lash of three lanes of fire -------------------------------------------------

// satanessCands: the candidates of her attacks: no charge; the lash of fire instead.
func satanessCands(c []int) []int {
	var out []int
	for _, x := range c {
		if x != atkCharge {
			out = append(out, x)
		}
	}
	return append(out, atkWhip)
}

// hellWhipAngles: the three lanes (the middle one at the player, fixed when the wind-up begins).
func (h *hellBoss) whipAngles() [3]float64 {
	a := math.Atan2(h.aim.Y, h.aim.X)
	return [3]float64{a - hellWhipSpan, a, a + hellWhipSpan}
}

// hellInWhip: is the point on one of the three lanes?
func (h *hellBoss) inWhip(q Vec) bool {
	for _, a := range h.whipAngles() {
		ux, uy := math.Cos(a), math.Sin(a)
		rx, ry := q.X-h.pos.X, q.Y-h.pos.Y
		along := rx*ux + ry*uy
		perp := math.Abs(rx*uy - ry*ux)
		if along > 0 && along < hellWhipLen && perp < hellWhipHalf {
			return true
		}
	}
	return false
}

// hellWhipStrike: the fire runs along the lanes; true when it is over.
func (g *Game) hellWhipStrike() bool {
	h := g.hell
	for _, a := range h.whipAngles() {
		r := 10 + g.hellRand()*(hellWhipLen-10)
		g.hellFire(Vec{h.pos.X + math.Cos(a)*r, h.pos.Y - 6 + math.Sin(a)*r}, 2)
	}
	g.hellEach(func(p *Player) {
		if !p.dead && h.inWhip(p.pos) {
			g.hellHitFrom(h.pos, false)
		}
	})
	return h.sbT >= hellWhipFireT
}

// drawV2Whip: the three red lanes of the wind-up (they fill up as the lash comes).
func (g *Game) drawV2Whip(dst *ebiten.Image, k float64) {
	h := g.hell
	col := alphaCol(rgb(0xff2810), uint8(80+130*k))
	fill := alphaCol(rgb(0xff4a18), uint8(30+50*k))
	for _, a := range h.whipAngles() {
		ux, uy := math.Cos(a), math.Sin(a)
		for s := 8.0; s <= hellWhipLen; s += 3 {
			cx, cy := h.pos.X+ux*s, h.pos.Y+uy*s
			if s <= hellWhipLen*k+6 {
				for w := -hellWhipHalf; w <= hellWhipHalf; w += 4 {
					fillRect(dst, math.Round(g.wx(cx-uy*w)), math.Round(g.wy(cy+ux*w)), 2, 1, fill)
				}
			}
			if int(s/6)%2 == 0 {
				for _, sg := range []float64{-1, 1} {
					fillRect(dst, math.Round(g.wx(cx-uy*hellWhipHalf*sg)), math.Round(g.wy(cy+ux*hellWhipHalf*sg)), 2, 2, col)
				}
			}
		}
	}
}

// ---- Satanasa's picture ---------------------------------------------------------------------------------------

var (
	sneSkin    = hx(0xb8409c)
	sneSkinL   = hx(0xdc68bc)
	sneSkinD   = hx(0x7c2670)
	sneSkinDD  = hx(0x4c1446)
	sneWingA   = hx(0x1c1450)
	sneWingB   = hx(0x30288a)
	sneCloth   = hx(0x2a1030)
	sneHair    = hx(0x1e0a2e)
	sneHairL   = hx(0x5a2488)
	sneRose    = hx(0xf0a8c8)
	sneRecolor = map[color.RGBA]color.RGBA{
		satRed: sneSkin, satRedL: sneSkinL, satRedD: sneSkinD, satRedDD: sneSkinDD,
		satWingA: sneWingA, satWingB: sneWingB, satCloth: sneCloth, satGold: sneRose, satGoldD: hx(0xb06a88),
	}
)

// genSataness: SATANASA, the partner of Satan: violet-pink skin, long dark hair, the same horns and wings (blue), a rose-gold belt
// and no beard. The same poses as Satan's, so every picture of the fight has its pair.
func genSataness(pose int) *pixBuf {
	b := genSatanW(pose, -1)
	hy := 14
	switch pose {
	case satPoseWalkA, satPoseWalkB, satPoseWind, satPoseRoar:
		hy = 13
	case satPoseStrike:
		hy = 17
	}
	// no moustache and no goatee: the skin of the chest takes their place
	for y := hy + 7; y <= hy+14; y++ {
		for x := satCX - 5; x <= satCX+4; x++ {
			if c := b.get(x, y); c == satRedDD || c == satMouthD {
				b.set(x, y, satRed)
			}
		}
	}
	for i := 0; i+3 < len(b.p); i += 4 {
		if b.p[i+3] == 0 {
			continue
		}
		if n, ok := sneRecolor[color.RGBA{b.p[i], b.p[i+1], b.p[i+2], b.p[i+3]}]; ok {
			b.p[i], b.p[i+1], b.p[i+2] = n.R, n.G, n.B
		}
	}
	// the long hair falls on both sides of the face over the wings (never over the face), with a fringe and a rose in it
	free := func(x, y int) bool {
		c := b.get(x, y)
		return c.A == 0 || c == sneWingA || c == sneWingB
	}
	for _, sg := range []int{-1, 1} {
		for y := hy - 4; y <= hy+24; y++ {
			w := 4
			if y > hy+14 {
				w = 3
			}
			if y > hy+20 {
				w = 2
			}
			for k := 0; k < w; k++ {
				x := satCX + sg*(9+k) - boolI(sg < 0)
				if free(x, y) {
					c := sneHair
					if k == 0 && y%4 == 0 {
						c = sneHairL
					}
					b.set(x, y, c)
				}
			}
		}
	}
	for x := satCX - 6; x <= satCX+5; x++ { // the fringe
		for y := hy - 9; y <= hy-8; y++ {
			if c := b.get(x, y); c == sneSkin || c == sneSkinL {
				b.set(x, y, sneHair)
			}
		}
	}
	b.rect(satCX+6, hy-7, 3, 3, sneRose) // a rose in her hair
	b.set(satCX+7, hy-6, hx(0xc03060))
	return b
}

var sneImgs [satPoseCount]*ebiten.Image

// hellBossImg: the picture of a boss (0 Satan, 1 Satanasa) in a pose.
func hellBossImg(kind, pose int) *ebiten.Image {
	if kind == 0 {
		return satanImg(pose)
	}
	if pose < 0 || pose >= satPoseCount {
		pose = 0
	}
	if sneImgs[pose] == nil {
		sneImgs[pose] = genSatanessImg(pose)
	}
	return sneImgs[pose]
}

func genSatanessImg(pose int) *ebiten.Image { return genSataness(pose).outlinedSel(0.35).img() }

// ---- the pink throne ------------------------------------------------------------------------------------------

// hellThronePaintPink: the throne of Satanasa: it matches the red one (dark with trim) but is her own: a round-topped back with
// a heart, rose-gold trim and a pink cushion.
func hellThronePaintPink(b *pixBuf, cx int) {
	dark, darkL := rgb(0x24102c), rgb(0x40244c)
	rose, roseD := rgb(0xf0a8c8), rgb(0xb06a88)
	// the back: a tall slab with a round top
	b.rect(cx-34, 60, 68, 58, dark)
	b.ellipse(float64(cx), 56, 34, 22, dark)
	b.rect(cx-34, 60, 2, 58, darkL)
	b.rect(cx+32, 60, 2, 58, shade(dark, 0.7))
	b.ellipse(float64(cx), 56, 31, 19, darkL)
	b.ellipse(float64(cx), 58, 29, 18, dark)
	// two curled horns on the top and a pair of skulls
	for _, sg := range []int{-1, 1} {
		for i := 0; i < 8; i++ {
			b.rect(cx+sg*(22+i)-boolI(sg < 0)*2, 36-i*i/6, 3, 3, hx(0xe8dcb4))
		}
		hellSkull(b, cx+sg*30, 60)
	}
	// the rose-gold trim and a heart
	b.rect(cx-34, 60, 68, 2, rose)
	b.limbLine(float64(cx-34), 118, float64(cx-34), 60, 1, roseD)
	hx0, hy0 := cx, 80
	b.ellipse(float64(hx0-5), float64(hy0-3), 6, 5, roseD)
	b.ellipse(float64(hx0+5), float64(hy0-3), 6, 5, roseD)
	b.tri(float64(hx0-11), float64(hy0-1), float64(hx0+11), float64(hy0-1), float64(hx0), float64(hy0+14), roseD)
	b.ellipse(float64(hx0-4), float64(hy0-4), 3, 2, rose)
	// armrests, the pink cushion and the base
	for _, sg := range []int{-1, 1} {
		x := cx + sg*34
		b.rect(x-5, 96, 10, 26, dark)
		b.rect(x-5, 96, 10, 2, rose)
		b.rect(x-5, 118, 10, 4, darkL)
		b.rect(x+sg*3-1, 100, 3, 3, hx(0xe8dcb4))
	}
	b.rect(cx-30, 108, 60, 12, rgb(0xc03c80))
	b.rect(cx-30, 108, 60, 2, rgb(0xf06aa8))
	b.rect(cx-30, 118, 60, 2, rgb(0x7a1a4c))
	b.rect(cx-36, 120, 72, 5, dark)
	b.rect(cx-36, 120, 72, 1, rose)
	b.rect(cx-38, 125, 76, 3, roseD)
}

// ---- the bars of the two bosses ----------------------------------------------------------------------------------

const (
	hell2SegW, hell2SegG = 6.0, 1.0
	hell2BarW            = hell2SegW*hellHP2P + hell2SegG*(hellHP2P-1) // 139
	hell2BarGap          = 20.0
	hell2BarX            = 480 - hell2BarW - hell2BarGap/2
)

// drawHell2Bars: Satan's bar on the left and Satanasa's on the right, side by side at the top centre.
func (g *Game) drawHell2Bars(dst *ebiten.Image) {
	h := g.hell
	for i := 0; i < 2; i++ {
		kind, hp := i, h.b2.hp
		if h.kind == i { // the boss swapped in
			hp = h.hp
		}
		x0 := hell2BarX + float64(i)*(hell2BarW+hell2BarGap)
		fillRect(dst, x0-6, hellBarY-22, hell2BarW+12, 52, rgba(0x05070e, 215))
		line, name, full := rgb(0xc02828), "SATÁN", rgb(0xd02a1c)
		if kind == 1 {
			line, name, full = rgb(0xc03c80), "SATANASA", rgb(0xd0468c)
		}
		fillRect(dst, x0-6, hellBarY-22, hell2BarW+12, 1, alphaCol(line, 200))
		g.drawText(dst, tr(name), x0, hellBarY-16, rgb(0xff8aa8), 1)
		cnt := itoa(maxI(hp, 0)) + "/" + itoa(hellHP2P)
		g.drawText(dst, cnt, x0+hell2BarW-g.textW(cnt, 1), hellBarY-16, rgb(0xf0e0a0), 1)
		for k := 0; k < hellHP2P; k++ {
			col := rgb(0x2a1218)
			if k < hp {
				col = full
			}
			fillRect(dst, x0+float64(k)*(hell2SegW+hell2SegG), hellBarY, hell2SegW, 12, col)
			if k < hp {
				fillRect(dst, x0+float64(k)*(hell2SegW+hell2SegG), hellBarY, hell2SegW, 3, alphaCol(rgb(0xffffff), 70))
			}
		}
	}
}

// drawHell2Hint: the rescue (a ring over the fallen partner) and its line of text.
func (g *Game) drawHell2Hint(dst *ebiten.Image) {
	h := g.hell
	any := false
	for i, pl := range g.players() {
		if !pl.dead || h.revived[i&1] {
			continue
		}
		any = true
		x, y := g.wx(pl.pos.X), g.wy(pl.pos.Y)
		k := math.Min(1, h.rescue[i&1]/hellRescueT)
		for ang := 0.0; ang < 2*math.Pi; ang += 0.2 {
			fillRect(dst, math.Round(x+math.Cos(ang)*hellRescueR), math.Round(y+math.Sin(ang)*hellRescueR*0.7), 2, 2, alphaCol(rgb(0x70ff90), 160))
		}
		for ang := 0.0; ang < 2*math.Pi*k; ang += 0.1 {
			fillRect(dst, math.Round(x+math.Cos(ang-math.Pi/2)*(hellRescueR-4)), math.Round(y+math.Sin(ang-math.Pi/2)*(hellRescueR-4)*0.7), 3, 3, rgb(0xffffff))
		}
	}
	if any && h.phase == hpFight {
		g.drawTextC(dst, tr("Quédate junto a tu compañero para levantarle"), 480, hellBarY+42, rgb(0x90ffb0), 1)
	}
}

// hellAnyFallen: is a player down (the line of the rescue takes the place of the skeleton hint)?
func (g *Game) hellAnyFallen() bool {
	for _, pl := range g.players() {
		if pl.dead && g.is2P() {
			return true
		}
	}
	return false
}

// hellItems2: the fire beside the pink throne (the right flame of the red one is not drawn with two players).
func (g *Game) hellItems2(screen *ebiten.Image, items []drawItem) []drawItem {
	items = append(items, drawItem{hellSeat2.Y - 1, func() { g.hellFlame(screen, g.wx(hellSeat2.X+52), g.wy(hellSeat2.Y-6), 16, 7) }})
	return items
}
