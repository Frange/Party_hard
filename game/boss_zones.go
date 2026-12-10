package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The NEW attacks of the DJ bosses (v1.9.210): two for each one. All of them are floor ZONES (a box, a disc or an annulus) that
// are shown first, darker and darker, and then hit once; only the generator of each pattern is its own.
//
//	BARCELONA  baMosaic        the floor breaks into tiles: the pink ones fall first, then the turquoise ones.
//	           baEqualizer     columns of the equalizer: the odd ones first, then the even ones.
//	VENTISCA   baSnowflake     a giant snowflake grows from him: stand between two of its arms.
//	           baIcicles       icicles fall one after another on top of you: keep walking.
//	EXPRESO    baPlatforms     change of platform: the even bands first, then the odd ones.
//	           baCrossing      level crossing: a cross of two barriers closes on where you are, three times.
//	SUPERNOVA  baPulsar        rings round him: one ring yes, one no, and then the other way round.
//	           baAsteroidRing  rocks ring you in: stay inside until they fall, then get out of the middle.
// ---------------------------------------------------------------------------

const (
	zRect = iota
	zDisc
	zRing // annulus r0..r
)

const (
	zoneDur  = 0.3 // seconds a zone hurts once it hits
	zoneLead = 1.5 // a later zone is shown this long before it hits (the first ones: during the whole warning)
)

type bossZone struct {
	kind   int
	box    Rect
	c, off Vec
	r, r0  float64
	at     float64 // second of the ATTACK it hits (0: the end of the warning)
	follow int     // 1 + index of the target it follows (0: none)
	axis   int     // (follow) 1: a horizontal band at his height, 2: a vertical one, 0: a disc at him + off
	lock   float64 // (follow) second of the attack it stops following (negative: during the warning)
	boom   bool
	hurt   [2]bool
}

type bossZoneRow struct {
	name       string
	warn, stun float64
	build      func(g *Game) []bossZone
	cols       [2]uint32 // the two colours (alternate zones)
	wind, act  int
}

var bossZoneRows = map[bossAtk]bossZoneRow{
	baMosaic:       {"mosaic", 1.4, 1.6, mosaicZones, [2]uint32{0xe83aa8, 0x18b8c8}, AnimCrouch, AnimCheer},
	baEqualizer:    {"equalizer", 1.3, 1.6, equalizerZones, [2]uint32{0xf0c030, 0xe83aa8}, AnimDJ, AnimCheer},
	baSnowflake:    {"snowflake", 1.3, 1.6, snowflakeZones, [2]uint32{0x40b8ff, 0x8cd8ff}, AnimCheer, AnimPunch},
	baIcicles:      {"icicles", 1.2, 1.5, icicleZones, [2]uint32{0x8cd8ff, 0x40b8ff}, AnimPoint, AnimPoint},
	baPlatforms:    {"platforms", 1.4, 1.6, platformZones, [2]uint32{0xf0c030, 0xff6050}, AnimPoint, AnimCheer},
	baCrossing:     {"crossing", 1.3, 1.6, crossingZones, [2]uint32{0xff6050, 0xf0c030}, AnimCheer, AnimPunch},
	baPulsar:       {"pulsar", 1.4, 1.8, pulsarZones, [2]uint32{0x9a6aff, 0x18d8e8}, AnimCrouch, AnimCheer},
	baAsteroidRing: {"asteroids", 1.4, 1.8, asteroidZones, [2]uint32{0xff9a30, 0x9a6aff}, AnimCheer, AnimPoint},
}

func init() {
	for id, row := range bossZoneRows {
		build := row.build
		bossAttacks[id] = &bossAttack{name: row.name, warn: row.warn, act: 0, stun: row.stun,
			windBegin: func(g *Game) { g.boss.zones = build(g); g.zonesFollow(-g.bossWarn(g.boss.atk)); g.snd.Play("whoosh") },
			windTick:  func(g *Game, dt float64) { g.zonesFollow(g.boss.stT - g.bossWarn(g.boss.atk)) },
			actTick:   zonesActTick, floor: floorZones, windPose: row.wind, actPose: row.act}
	}
	for k, v := range bossZoneHints {
		d := map[bossAtk]*bossDef{baMosaic: bossBarcelona, baEqualizer: bossBarcelona, baSnowflake: bossSki, baIcicles: bossSki,
			baPlatforms: bossTrain, baCrossing: bossTrain, baPulsar: bossSpace, baAsteroidRing: bossSpace}[k]
		d.hints[k] = v
		d.fresh = append(d.fresh, k)
	}
	for _, d := range []*bossDef{bossBarcelona, bossSki, bossTrain, bossSpace} { // (a map has no order)
		if len(d.fresh) == 2 && d.fresh[0] > d.fresh[1] {
			d.fresh[0], d.fresh[1] = d.fresh[1], d.fresh[0]
		}
	}
}

var bossZoneHints = map[bossAtk][2]string{
	baMosaic:       {"El mosaico cae por colores: cuando caiga el primero, pasa a una losa ya caída.", "The mosaic falls by colour: once the first one falls, step onto a fallen tile."},
	baEqualizer:    {"Las columnas del ecualizador caen alternas: cruza a la que acaba de caer.", "The equalizer columns fall in turns: cross into the one that just fell."},
	baSnowflake:    {"El copo crece desde él: ponte entre dos brazos.", "The snowflake grows from him: stand between two arms."},
	baIcicles:      {"Los carámbanos te persiguen: no te pares.", "The icicles chase you: do not stop."},
	baPlatforms:    {"Los andenes caen alternos: pasa a la franja que acaba de caer.", "The platforms fall in turns: move into the band that just fell."},
	baCrossing:     {"Las barreras se cruzan donde estás: sal en diagonal.", "The barriers cross where you stand: leave on a diagonal."},
	baPulsar:       {"Los anillos caen uno sí y otro no: salta al que ya ha caído.", "The rings fall every other one: step into one that already fell."},
	baAsteroidRing: {"Quédate dentro del anillo de rocas y, cuando caigan, sal del centro.", "Stay inside the ring of rocks and, once they fall, leave the middle."},
}

// ---- the patterns -------------------------------------------------------------------------------------------------------------

// zoneGrid: the arena cut in cells of w x h (0: the whole side); wave decides when each one falls.
func zoneGrid(a Rect, w, h float64, wave func(ix, iy int) float64) []bossZone {
	if w <= 0 {
		w = a.W
	}
	if h <= 0 {
		h = a.H
	}
	var out []bossZone
	for iy := 0; float64(iy)*h < a.H; iy++ {
		for ix := 0; float64(ix)*w < a.W; ix++ {
			x, y := a.X+float64(ix)*w, a.Y+float64(iy)*h
			r := Rect{x, y, math.Min(w, a.X+a.W-x), math.Min(h, a.Y+a.H-y)}
			out = append(out, bossZone{kind: zRect, box: r, at: wave(ix, iy)})
		}
	}
	return out
}

func mosaicZones(g *Game) []bossZone {
	first := g.boss.rng.Intn(2)
	return zoneGrid(g.boss.def.arena, 72, 72, func(ix, iy int) float64 { return float64((ix+iy+first)%2) * 1.6 })
}

func equalizerZones(g *Game) []bossZone {
	first := g.boss.rng.Intn(2)
	return zoneGrid(g.boss.def.arena, 64, 0, func(ix, iy int) float64 { return float64((ix+first)%2) * 1.5 })
}

func platformZones(g *Game) []bossZone {
	first := g.boss.rng.Intn(2)
	return zoneGrid(g.boss.def.arena, 0, 44, func(ix, iy int) float64 { return float64((iy+first)%2) * 1.5 })
}

func snowflakeZones(g *Game) []bossZone {
	b := g.boss
	base := (b.rng.Float64() - 0.5) * math.Pi / 3 // an arm may or may not point at the nearest player
	if p := g.bossNearTarget(b.pos); p != nil {
		base += g.bossAngleTo(b.pos, p.pos)
	}
	a := b.def.arena.Grow(10)
	var out []bossZone
	for k := 0; k < 6; k++ {
		for arm := 0; arm < 6; arm++ {
			th := base + float64(arm)*math.Pi/3
			d := 44 + float64(k)*38
			q := Vec{b.pos.X + math.Cos(th)*d, b.pos.Y + math.Sin(th)*d}
			if a.Has(q.X, q.Y) {
				out = append(out, bossZone{kind: zDisc, c: q, r: 20, at: float64(k) * 0.2})
			}
		}
	}
	return out
}

func icicleZones(g *Game) []bossZone {
	n := maxI(1, len(g.bossTargets()))
	var out []bossZone
	for i := 0; i < 5; i++ {
		at := 0.1 + float64(i)*0.6
		out = append(out, bossZone{kind: zDisc, r: 26, at: at, lock: at - 0.9, follow: 1 + i%n})
	}
	return out
}

func crossingZones(g *Game) []bossZone {
	n := maxI(1, len(g.bossTargets()))
	var out []bossZone
	for i := 0; i < 3; i++ {
		at := 0.1 + float64(i)*1.5
		for axis := 1; axis <= 2; axis++ {
			out = append(out, bossZone{kind: zRect, r: 18, at: at, lock: at - 1.1, follow: 1 + i%n, axis: axis})
		}
	}
	return out
}

func pulsarZones(g *Game) []bossZone {
	b := g.boss
	first := b.rng.Intn(2)
	var out []bossZone
	for k := 0; k < 7; k++ {
		out = append(out, bossZone{kind: zRing, c: b.pos, r0: float64(k) * 46, r: float64(k+1) * 46, at: float64((k+first)%2) * 1.6})
	}
	return out
}

func asteroidZones(g *Game) []bossZone {
	var out []bossZone
	for i := range g.bossTargets() {
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			out = append(out, bossZone{kind: zDisc, r: 26, off: Vec{math.Cos(a) * 80, math.Sin(a) * 80}, follow: 1 + i, lock: -0.9})
		}
		out = append(out, bossZone{kind: zDisc, r: 40, at: 1.6, follow: 1 + i, lock: -0.9})
	}
	return out
}

// ---- the engine ------------------------------------------------------------------------------------------------------------------

// zonesFollow: the zones that follow a player move with him until their lock (now: second of the attack, negative in the warning).
func (g *Game) zonesFollow(now float64) {
	b := g.boss
	tg := g.bossTargets()
	if len(tg) == 0 {
		return
	}
	a := b.def.arena
	for i := range b.zones {
		z := &b.zones[i]
		if z.follow == 0 || (now > z.lock && (z.c != Vec{} || z.box.W > 0)) {
			continue
		}
		p := tg[(z.follow-1)%len(tg)].pos
		switch z.axis {
		case 1:
			z.box = Rect{a.X, p.Y - z.r, a.W, 2 * z.r}
		case 2:
			z.box = Rect{p.X - z.r, a.Y, 2 * z.r, a.H}
		default:
			z.c = Vec{p.X + z.off.X, p.Y + z.off.Y}
		}
	}
}

func (z *bossZone) has(p Vec) bool {
	switch z.kind {
	case zRect:
		return z.box.Has(p.X, p.Y)
	case zDisc:
		return dist(p, z.c) < z.r
	}
	d := dist(p, z.c)
	return d >= z.r0 && d < z.r
}

// zonesActTick: every zone hits at its second; over when the last one is gone.
func zonesActTick(g *Game, dt float64) bool {
	b := g.boss
	g.zonesFollow(b.stT)
	over := true
	for i := range b.zones {
		z := &b.zones[i]
		if b.stT < z.at+zoneDur {
			over = false
		}
		if b.stT < z.at || b.stT >= z.at+zoneDur {
			continue
		}
		if !z.boom {
			z.boom = true
			g.snd.Play("thud")
			g.shake = math.Max(g.shake, 0.15)
		}
		for _, pl := range g.bossTargets() {
			pi := g.playerIndex(pl)
			if !z.hurt[pi] && z.has(pl.pos) {
				z.hurt[pi] = true
				g.bossHurt(pl, pl.pos, b.atk)
			}
		}
	}
	return over
}

// floorZones: the zones to come (a fill that grows darker and a blinking edge just before) and the ones that hit (bright).
func floorZones(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	row := bossZoneRows[b.atk]
	warn := g.bossWarn(b.atk)
	now := b.stT - warn
	if b.st == bsAct {
		now = b.stT
	}
	blink := g.bxBlink(6)
	for i := range b.zones {
		z := &b.zones[i]
		if now >= z.at+zoneDur {
			continue
		}
		lead := zoneLead
		if z.at < 0.3 {
			lead = warn + z.at
		}
		left := z.at - now
		if left > lead {
			continue
		}
		col := row.cols[int(z.at/1.5+0.01)%2]
		u := clampF(1-left/lead, 0, 1)
		fill, edge := rgba(col, uint8(30+70*u)), rgba(col, uint8(130+100*u))
		if left <= 0 {
			fill, edge = rgba(0xffffff, 170), rgb(0xffffff)
		} else if left < 0.45 && blink {
			edge = rgb(0xffffff)
		}
		g.drawZone(dst, z, fill, edge)
	}
}

func (g *Game) drawZone(dst *ebiten.Image, z *bossZone, fill, edge color.RGBA) {
	a := g.boss.def.arena
	switch z.kind {
	case zRect:
		x0, y0 := math.Max(z.box.X, a.X), math.Max(z.box.Y, a.Y)
		x1, y1 := math.Min(z.box.X+z.box.W, a.X+a.W), math.Min(z.box.Y+z.box.H, a.Y+a.H)
		if x1-x0 < 4 || y1-y0 < 4 {
			return
		}
		r := Rect{x0 + 2, y0 + 2, x1 - x0 - 4, y1 - y0 - 4} // a gap between two zones
		g.bxRect(dst, r, fill)
		for _, e := range []Rect{{r.X, r.Y, r.W, 2}, {r.X, r.Y + r.H - 2, r.W, 2}, {r.X, r.Y, 2, r.H}, {r.X + r.W - 2, r.Y, 2, r.H}} {
			g.bxRect(dst, e, edge)
		}
	case zDisc:
		g.bxDisc(dst, z.c, z.r, fill)
		g.bxRing(dst, z.c, z.r, edge)
		g.bxRing(dst, z.c, z.r-3, edge)
	case zRing:
		for y := math.Max(a.Y, z.c.Y-z.r); y < math.Min(a.Y+a.H, z.c.Y+z.r); y += 2 {
			dy := y + 1 - z.c.Y
			ow := math.Sqrt(math.Max(0, z.r*z.r-dy*dy))
			iw := math.Sqrt(math.Max(0, z.r0*z.r0-dy*dy))
			for _, s := range [][2]float64{{z.c.X - ow, z.c.X - iw}, {z.c.X + iw, z.c.X + ow}} {
				x0, x1 := math.Max(a.X, s[0]), math.Min(a.X+a.W, s[1])
				if x1 > x0 {
					g.bxRect(dst, Rect{x0, y, x1 - x0, 2}, fill)
				}
			}
		}
		for _, rr := range []float64{z.r - 3, z.r0 + 3} {
			for ang := 0.0; rr > 4 && ang < 2*math.Pi; ang += 4 / rr {
				if q := (Vec{z.c.X + math.Cos(ang)*rr, z.c.Y + math.Sin(ang)*rr}); a.Has(q.X, q.Y) {
					g.bossDot(dst, q.X, q.Y, edge)
				}
			}
		}
	}
}
