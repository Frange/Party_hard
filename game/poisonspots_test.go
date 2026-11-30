package game

import (
	"fmt"
	"sort"
	"testing"
)

// boothLevels: every scenario of allGeneratedLevels (campaign, random pool, island, 3 seeds of every generator) plus
// two more seeds of every generator, built the way the game builds them (with what it adds on load).
var boothLevelsCache struct {
	names []string
	lv    map[string]*Level
}

func boothLevels(t *testing.T) ([]string, map[string]*Level) {
	t.Helper()
	if boothLevelsCache.lv != nil {
		return boothLevelsCache.names, boothLevelsCache.lv
	}
	defs := allGeneratedLevels()
	for _, k := range ovlKinds {
		for _, s := range []int64{7, 29} {
			if d := genNamed(k, s, ""); d != nil {
				defs[fmt.Sprintf("%s-x%d", k, s)] = d
			}
		}
	}
	var names []string
	out := map[string]*Level{}
	for n, d := range defs {
		names = append(names, n)
		out[n] = buildLevel(d)
	}
	sort.Strings(names)
	boothLevelsCache.names, boothLevelsCache.lv = names, out
	return names, out
}

// propReachable: can somebody walk up to this prop (a free cell next to its footprint reachable from the start)?
func propReachable(l *Level, p *Prop, reach []bool) bool {
	f := p.Foot.Grow(10)
	for y := f.Y; y <= f.Y+f.H; y += 4 {
		for x := f.X; x <= f.X+f.W; x += 4 {
			cx, cy := int(x/navCell), int(y/navCell)
			if cx < 0 || cy < 0 || cx >= l.cw || cy >= l.ch {
				continue
			}
			if reach[cy*l.cw+cx] && l.cellFree(cx, cy) {
				return true
			}
		}
	}
	return false
}

// Point 9 (v1.7.0): every party has exactly two places to poison, far apart, one of them close to the DJ, both
// reachable, with the guests' drink trips going to both.
func TestTwoPoisonSpotsPerParty(t *testing.T) {
	names, lv := boothLevels(t)
	if len(names) < 140 {
		t.Fatalf("only %d scenarios", len(names))
	}
	if n := len(builtinLevels()); campaignN != len(campaignLevels) { // a party that cannot be built any more vanishes
		t.Errorf("only %d of %d campaign parties built (%d with the random pool)", campaignN, len(campaignLevels), n)
	}
	for _, n := range names {
		l := lv[n]
		if l.Def.Icon == royaleIcon { // (the Battle Royal is a fight arena: nobody drinks, no poison spots)
			continue
		}
		ps := l.poisonProps()
		if len(ps) != poisonSpotsN {
			t.Errorf("%s: %d places to poison, want %d", n, len(ps), poisonSpotsN)
			continue
		}
		dj := l.djSpot()
		a, b := Vec{ps[0].X, ps[0].Y}, Vec{ps[1].X, ps[1].Y}
		if d := dist(a, b); d < poisonApart {
			t.Errorf("%s: the two places to poison are only %.0f px apart (%s and %s)", n, d, ps[0].Name, ps[1].Name)
		}
		if da, db := dist(a, dj), dist(b, dj); da > poisonNearDJ && db > poisonNearDJ {
			t.Errorf("%s: neither place to poison is near the DJ (%.0f and %.0f px)", n, da, db)
		}
		reach := l.reachFrom(l.NearestFree(l.Def.Start))
		for _, p := range ps {
			if !propReachable(l, p, reach) {
				t.Errorf("%s: the %s at %.0f,%.0f cannot be reached", n, p.Name, p.X, p.Y)
			}
			for _, u := range p.K.Use {
				at := Vec{p.X + u.X*p.sc(), p.Y + u.Y*p.sc()}
				found := false
				for _, q := range l.POIs["drink"] {
					found = found || dist(q, at) < 0.5
				}
				if !found {
					t.Errorf("%s: the use point of the %s is not a drink place", n, p.Name)
				}
			}
		}
		if len(l.poisonAt) != poisonSpotsN || len(l.poisonDrinkUses()) == 0 {
			t.Errorf("%s: the drink trips do not know the places to poison", n)
		}
	}
}

// the drink trips (poiRandom) reach both places to poison
func TestPoisonSpotsGetGuests(t *testing.T) {
	for _, kind := range []string{"club", "house", "oktoberfest"} {
		d := genNamed(kind, 23, "")
		if d == nil {
			continue
		}
		l := buildLevel(d)
		g := &Game{lvl: l}
		g.rng = newTestRand(5)
		hits := map[*Prop]int{}
		trips := 400 * len(l.POIs["drink"])
		for i := 0; i < trips; i++ {
			at, ok := g.poiRandom("drink")
			if !ok {
				t.Fatalf("%s: no drink places", kind)
			}
			for _, p := range l.poisonAt {
				if distRect(at, p.Foot) < 30 {
					hits[p]++
				}
			}
		}
		for _, p := range l.poisonAt {
			if hits[p] < trips/(2*len(l.POIs["drink"])) {
				t.Errorf("%s: the %s at %.0f,%.0f got %d of %d drink trips", kind, p.Name, p.X, p.Y, hits[p], trips)
			}
		}
	}
}

// Point 10 (v1.7.0): phone booths, closets, toilets, dumpsters and the drinks keep their distance: 48 px between
// the footprints of two different ones, and a row of the same kind never touching.
func TestBoothsKeepTheirDistance(t *testing.T) {
	names, lv := boothLevels(t)
	for _, n := range names {
		l := lv[n]
		reach := l.reachFrom(l.NearestFree(l.Def.Start))
		var bs []*Prop
		for _, p := range l.Props {
			if !p.gone && boothSpaced(p.Name, p.K) {
				bs = append(bs, p)
			}
		}
		for i, a := range bs {
			for _, b := range bs[i+1:] {
				if boothsTooClose(a.Name, a.K, a.Foot, b.Name, b.K, b.Foot) {
					t.Errorf("%s: %s at %.0f,%.0f and %s at %.0f,%.0f are too close (%.0f px)", n, a.Name, a.X, a.Y,
						b.Name, b.X, b.Y, rectGapDist(a.Foot, b.Foot))
				}
			}
			if (a.K.Phone || a.K.TechPhone || a.K.Poison || a.Name == "portapotty") && !propReachable(l, a, reach) {
				t.Errorf("%s: the %s at %.0f,%.0f cannot be reached", n, a.Name, a.X, a.Y)
			}
		}
	}
}

// the rule itself: two different booths 47 px apart are too close, 48 px are fine; a row of the same kind may stand
// side by side but not one in front of the other
func TestBoothSpacingRule(t *testing.T) {
	fitAllFootprints()
	ph, pt := propKinds["phone"], propKinds["portapotty"]
	foot := func(k *PropKind, x, y float64) Rect { return instFoot(PropInst{X: x, Y: y}, k) }
	a := foot(ph, 100, 200)
	if b := foot(pt, 100+ph.FW/2+47+pt.FW/2, 200); !boothsTooClose("phone", ph, a, "portapotty", pt, b) {
		t.Error("47 px between a phone and a toilet should be too close")
	}
	if b := foot(pt, 100+ph.FW/2+48+pt.FW/2, 200); boothsTooClose("phone", ph, a, "portapotty", pt, b) {
		t.Error("48 px between a phone and a toilet should be fine")
	}
	r := foot(pt, 300, 200)
	if boothsTooClose("portapotty", pt, r, "portapotty", pt, foot(pt, 332, 200)) {
		t.Error("a row of portable toilets 32 px apart should be fine")
	}
	if !boothsTooClose("portapotty", pt, r, "portapotty", pt, foot(pt, 313, 188)) {
		t.Error("one portable toilet right behind another should be too close")
	}
	if boothsTooClose("bar", propKinds["bar"], a, "phone", ph, a) {
		t.Error("a bar is not one of the spaced booths")
	}
}

// with a VIP zone (what loadLevel does after the dice) the two places to poison still follow the rule, off the zone
func TestTwoPoisonSpotsWithVIP(t *testing.T) {
	withZone := 0
	for i, d := range builtinLevels() {
		l := vipBuildWith(d, "king")
		if l.vip == nil {
			continue
		}
		if d.Icon == royaleIcon { // (see TestTwoPoisonSpotsPerParty)
			continue
		}
		withZone++
		ps := l.poisonProps()
		if len(ps) != poisonSpotsN {
			t.Errorf("%s#%d (VIP): %d places to poison", d.Title, i, len(ps))
			continue
		}
		dj := l.djSpot()
		a, b := Vec{ps[0].X, ps[0].Y}, Vec{ps[1].X, ps[1].Y}
		if dist(a, b) < poisonApart || dist(a, dj) > poisonNearDJ && dist(b, dj) > poisonNearDJ {
			t.Errorf("%s#%d (VIP): apart %.0f, from the DJ %.0f / %.0f", d.Title, i, dist(a, b), dist(a, dj), dist(b, dj))
		}
		for _, p := range ps {
			if l.vip.in.Grow(4).Hits(p.Foot) {
				t.Errorf("%s#%d (VIP): the %s stands in the VIP zone", d.Title, i, p.Name)
			}
		}
	}
	if withZone < 10 {
		t.Errorf("only %d parties with a VIP zone", withZone)
	}
}
