package main

import (
	"flag"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// DISTRIBUCIÓN VARIABLE (v1.4.1): a few big props of some parties change place from one party to the next, so the
// map is not learnt by heart.
//
//   - Every party in layoutPlans has 2-3 hand-made VARIANTS; each one moves at most 3 props (the Nth prop of a kind,
//     in the order of Def.Props) to a fixed spot. Nothing else moves: walls, doors, exits, floors, start, performers,
//     the DJ / stage / speakers, the bathroom, the drinks and anything an event is tied to stay where they are.
//   - loadLevel rolls with its OWN dice (layoutDice, never g.rng): half of the parties keep the original layout, the
//     other half get one of the variants. Variant 0 IS the original definition (the same pointer, byte for byte).
//   - A party corrected in the editor (an override in assets/backgrounds: LevelDef.edited) is never varied; neither
//     is the RETO DE HOY (same map for everybody), the random mode nor the editor's own scenarios.
//   - Safety net: a variant is built once and checked (layoutProblems: nothing on anything, every performer / zone /
//     point of use still reached from the start, no pocket closed, nothing on the top edge); if it fails with the
//     sprites of this computer the party is played with the original layout. TestLayoutVariants* check all of them.
//   - -layout N fixes the variant (0 = original; above the last one = the last one). Debug flag: progress frozen.
// ---------------------------------------------------------------------------

// layoutMove: the Nth prop of that kind (0 = the first one in Def.Props) goes to To.
type layoutMove struct {
	Kind string
	Nth  int
	To   Vec
}

// layoutPlans: the variants of every party that has them, by Def.Icon (variant v is layoutPlans[icon][v-1]).
var layoutPlans = map[string][][]layoutMove{
	// HOUSE PARTY (levels.go level1): the TV and the kitchen tables, the bedroom, the garden barbecue and bench.
	// Bathroom, bar, punch, DJ, speakers and the doors stay.
	"house": {
		{{"tv", 0, Vec{550, 250}}, {"table", 0, Vec{240, 262}}, {"table", 1, Vec{190, 318}}},
		{{"bed", 0, Vec{660, 346}}, {"table", 3, Vec{790, 343}}, {"table", 2, Vec{710, 140}}},
		{{"bbq", 1, Vec{70, 190}}, {"bench", 0, Vec{250, 395}}, {"tv", 0, Vec{470, 262}}},
	},
	// GLOW NEON (level3): the buffet crosses the roof, the lounge table, a sofa, the umbrellas and a palm.
	// The bar and its stools, the DJ, the ropes of the dance floor and the helipads stay.
	"neon": {
		{{"buffet", 0, Vec{700, 330}}, {"table", 0, Vec{240, 300}}},
		{{"sofa", 1, Vec{880, 400}}, {"table", 0, Vec{800, 330}}, {"umbrella", 1, Vec{72, 410}}},
		{{"table", 0, Vec{700, 300}}, {"palm", 1, Vec{740, 250}}, {"umbrella", 0, Vec{72, 120}}},
	},
	// ROOFTOP PARTY (level2): sunbeds, the lounge table, a sofa and the dumpster. Pool, minibar, DJ, buffet stay.
	"roof": {
		{{"sunbed", 0, Vec{240, 200}}, {"table", 0, Vec{720, 330}}},
		{{"sofa", 1, Vec{880, 410}}, {"dumpster", 0, Vec{880, 270}}},
		{{"sunbed", 2, Vec{220, 170}}, {"sunbed", 3, Vec{270, 200}}, {"umbrella", 2, Vec{72, 430}}},
	},
	// CASINO (generated, seed 397): the tables and one couch of the lounges, a roulette of the lower room.
	// Slots, bar, punch, DJ and the roulettes of the upper room stay.
	"casino": {
		{{"table", 0, Vec{420, 170}}, {"table", 1, Vec{200, 300}}},
		{{"couch", 0, Vec{320, 190}}, {"table", 0, Vec{216, 140}}},
		{{"roulette", 2, Vec{614, 365}}, {"table", 1, Vec{400, 370}}},
	},
	// CRUCERO NOCTURNO (generated, seed 149): couches, tables and sunbeds of the deck. Both bars, the punch, the DJ
	// and the hull stay.
	"boat": {
		{{"sunbed", 1, Vec{700, 330}}, {"table", 1, Vec{470, 250}}},
		{{"couch", 0, Vec{172, 230}}, {"sunbed", 0, Vec{590, 280}}},
		{{"table", 0, Vec{180, 340}}, {"umbrella", 0, Vec{620, 240}}, {"couch", 1, Vec{476, 330}}},
	},
	// MIAMI BEACH (levels.go level4): the lifeguard tower, the crates, the barrel and the surfboards. Stage, band,
	// DJ, screen, toilets, bungalow and the sunbeds of the boardwalk stay.
	"beach": {
		{{"lifeguard", 0, Vec{110, 290}}, {"crate", 0, Vec{330, 420}}},
		{{"crate", 1, Vec{620, 410}}, {"barrel", 0, Vec{260, 420}}}, // the barrel off the only bull spot (events_toro.go)
		{{"surfboard", 0, Vec{330, 130}}, {"surfboard", 1, Vec{348, 130}}, {"surfboard", 2, Vec{366, 130}}},
	},
}

var layoutF = flag.Int("layout", -1, "debug: layout variant of the party (0 = original, 1..3; parties without variants ignore it)")

var (
	layoutRng  *rand.Rand // own dice (never g.rng)
	layoutSeed int64      // tests: non-zero = deterministic dice
	// layoutNow: the variant of the party being played (0 = original). Debug and tests.
	layoutNow int
)

func layoutDice() *rand.Rand {
	if layoutRng == nil {
		sd := layoutSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		layoutRng = rand.New(rand.NewSource(sd))
	}
	return layoutRng
}

// layoutCount: how many layouts a party has, the original included (1 = it never changes).
func layoutCount(icon string) int { return 1 + len(layoutPlans[icon]) }

// layoutApply: a copy of d with the moves of variant v (d itself for 0); nil when a move does not find its prop.
func layoutApply(d *LevelDef, v int) *LevelDef {
	plans := layoutPlans[d.Icon]
	if v <= 0 || v > len(plans) {
		return d
	}
	c := cloneDef(d)
	for _, m := range plans[v-1] {
		n, found := 0, false
		for i := range c.Props {
			if c.Props[i].Kind != m.Kind {
				continue
			}
			if n == m.Nth {
				c.Props[i].X, c.Props[i].Y = m.To.X, m.To.Y
				found = true
				break
			}
			n++
		}
		if !found {
			return nil
		}
	}
	return c
}

// layoutBuild: buildLevel with the decisions of loadLevel switched off (no VIP carpet, bull or roadworks), so the
// check sees the bare party.
func layoutBuild(d *LevelDef) *Level {
	vd, td, rd := vipDecision, toroDecision, rwDecision
	vipDecision, toroDecision, rwDecision = "", false, false
	defer func() { vipDecision, toroDecision, rwDecision = vd, td, rd }()
	return buildLevel(d)
}

// layoutTargets: the points every layout must keep within reach of the start: performers, the roam areas and dance
// floors, every point of use of the props, guard routes and helipads.
func layoutTargets(l *Level) []Vec {
	d := l.Def
	var pts []Vec
	for _, pf := range d.Performers {
		pts = append(pts, pf.Pos)
	}
	for _, r := range d.Roam {
		pts = append(pts, r.Center())
	}
	for _, r := range d.Dance {
		pts = append(pts, r.Center())
	}
	for _, ps := range l.POIs {
		pts = append(pts, ps...)
	}
	for _, route := range d.Guards {
		pts = append(pts, route...)
	}
	pts = append(pts, d.Pads...)
	return pts
}

// layoutReach: the targets of l that the player cannot reach from the start (flood fill of the navigation grid,
// a target counts when a free spot within 24 px of it is reached), and how many free cells are cut off.
func layoutReach(l *Level) (lost []Vec, pockets int) {
	l.initNav()
	reach := l.reachFrom(l.NearestFree(l.Def.Start))
	for _, p := range layoutTargets(l) {
		q := l.NearestFree(p)
		cx, cy := l.cellOf(q)
		if dist(p, q) > 24 || !l.cellFree(cx, cy) || !reach[cy*l.cw+cx] {
			lost = append(lost, p)
		}
	}
	for i, b := range l.blocked {
		if !b && !reach[i] {
			pockets++
		}
	}
	return
}

// layoutProblems: why variant v of orig cannot be played ("" list = it can). orig must be the original definition.
func layoutProblems(orig, v *LevelDef) []string {
	var out []string
	if v == nil {
		return []string{"a move did not find its prop"}
	}
	if v == orig {
		return nil
	}
	lo, lv := layoutBuild(orig), layoutBuild(v)
	for _, is := range levelOverlaps(lv) {
		out = append(out, "overlap "+is.String())
	}
	if lv.SolidP(v.Start.X, v.Start.Y) {
		out = append(out, "start blocked")
	}
	lostO, pockO := layoutReach(lo)
	lostV, pockV := layoutReach(lv)
	if len(lostV) > len(lostO) {
		out = append(out, "unreachable targets")
	}
	if pockV > pockO+4 {
		out = append(out, "closed pocket")
	}
	// the moved props: whole sprite inside the ground, away from the top and side edges, off the doors and the start
	for i, p := range v.Props {
		if i < len(orig.Props) && orig.Props[i] == p {
			continue
		}
		k := propKinds[p.Kind]
		if k == nil {
			continue
		}
		b, f := instBase(p, k), instFoot(p, k)
		if b.Y < 24 || b.X < 12 || b.X+b.W > v.W-12 || f.Y+f.H > v.H-8 {
			out = append(out, "edge "+p.Kind)
		}
		for _, dr := range v.Doors {
			if f.Grow(6).Hits(dr.R) {
				out = append(out, "door "+p.Kind)
			}
		}
		if f.Grow(14).Has(v.Start.X, v.Start.Y) {
			out = append(out, "start "+p.Kind)
		}
		// it covers no point of use of another prop
		for _, ps := range lv.POIs {
			for _, q := range ps {
				if f.Grow(-1).Has(q.X, q.Y) {
					out = append(out, "poi under "+p.Kind)
				}
			}
		}
	}
	return out
}

type layoutKey struct {
	def *LevelDef
	v   int
}

type layoutEntry struct {
	fp uint64    // fingerprint of the original it was made from (an editor change rebuilds it)
	d  *LevelDef // nil = the variant did not pass the check
}

var layoutCache = map[layoutKey]*layoutEntry{}

// layoutVariant: variant v of d, checked once; nil when it fails.
func layoutVariant(d *LevelDef, v int) *LevelDef {
	key := layoutKey{d, v}
	fp := vipPrint(d)
	if e := layoutCache[key]; e != nil && e.fp == fp {
		return e.d
	}
	nd := layoutApply(d, v)
	if len(layoutProblems(d, nd)) > 0 {
		nd = nil
	}
	layoutCache[key] = &layoutEntry{fp, nd}
	return nd
}

// layoutPick: the definition loadLevel plays for party i (the original or one of its variants).
func (g *Game) layoutPick(i int, def *LevelDef) *LevelDef {
	layoutNow = 0
	if def == nil || def.edited || def.Custom || i < 0 || i >= campaignN || g.dc != nil {
		return def
	}
	n := len(layoutPlans[def.Icon])
	if n == 0 {
		return def
	}
	v := 0
	if *layoutF >= 0 {
		v = minI(*layoutF, n)
	} else if r := layoutDice(); r.Intn(2) == 1 {
		v = 1 + r.Intn(n)
	}
	if v == 0 {
		return def
	}
	if nd := layoutVariant(def, v); nd != nil {
		layoutNow = v
		return nd
	}
	return def
}
