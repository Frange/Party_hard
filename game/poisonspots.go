package game

import (
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// The places to poison (v1.7.0, point 9 of the owner): every party where the
// guests drink or eat has EXACTLY two of them (the punch, a bowl, the gelato
// cart of ITALIA, the rum barrel of the pirate ship, the buffet...). They stand
// far apart (poisonApart) and one of them is always close to the DJ
// (poisonNearDJ), so the player has one in the middle of the party and another
// one somewhere quieter. The ones the level already has are kept when they fit
// that rule; the rest are added here on load (with the drink of the theme) and
// the spare ones are taken away (a small bowl) or left as plain furniture that
// cannot be poisoned (a big buffet table, a gelato cart: demoted).
//
// The guests go to both: their use points are "drink" places like the bars, inside
// the areas where the guests wander, and reachable (poiRandom picks among them).
// ---------------------------------------------------------------------------

const (
	poisonSpotsN = 2
	poisonNearDJ = 220.0 // anchor to anchor: the near one is at most this far from the DJ
	poisonApart  = 360.0 // anchor to anchor: the two are at least this far apart
	poisonDJMin  = 44.0  // ... but never glued to the DJ's desk
	poisonMargin = 20.0  // free floor round a new one (the guests queue at it)
)

// djSpot: where the DJ of the level plays (the performer, else the desk, else the middle of the dance floor or the
// first performer, else the middle of the party).
func (l *Level) djSpot() Vec {
	for _, p := range l.Def.Performers {
		if p.Role == "dj" {
			return p.Pos
		}
	}
	for _, p := range l.Props {
		if p.Name == "dj" && !p.gone {
			return Vec{p.X, p.Y}
		}
	}
	if len(l.Def.Performers) > 0 {
		return l.Def.Performers[0].Pos
	}
	if len(l.Def.Dance) > 0 {
		return l.Def.Dance[0].Center()
	}
	return Vec{l.W / 2, l.H / 2}
}

// poisonKindFor: what the game adds as a place to poison in this party: the drink of the theme when there is one.
func (l *Level) poisonKindFor() string {
	for _, p := range l.Props {
		if p.Name == "gelato" || p.Name == "prum" {
			return p.Name
		}
	}
	switch l.Def.Icon {
	case "italy":
		return "gelato"
	case "pirate":
		return "prum"
	}
	return "bowl"
}

// poisonProps: the places to poison the level has now.
func (l *Level) poisonProps() []*Prop {
	var out []*Prop
	for _, p := range l.Props {
		if p.K != nil && p.K.Poison && !p.gone {
			out = append(out, p)
		}
	}
	return out
}

// demotedKinds: a copy of a kind that cannot be poisoned (a spare buffet stays as a table to eat at).
var demotedKinds = map[*PropKind]*PropKind{}

func demotedKind(k *PropKind) *PropKind {
	if d, ok := demotedKinds[k]; ok {
		return d
	}
	d := *k
	d.Poison = false
	demotedKinds[k] = &d
	return &d
}

// removeProp takes a prop out of a level that is being built: its solids and its use points go with it.
func (l *Level) removeProp(p *Prop) {
	out := l.Props[:0]
	for _, o := range l.Props {
		if o != p {
			out = append(out, o)
		}
	}
	for i := len(out); i < len(l.Props); i++ {
		l.Props[i] = nil
	}
	l.Props = out
	sc := p.sc()
	drop := []Rect{p.Foot}
	for _, r := range p.K.Solids {
		drop = append(drop, Rect{p.X + r.X*sc, p.Y + r.Y*sc, r.W * sc, r.H * sc})
	}
	for _, r := range drop {
		l.solidsP = dropRect(l.solidsP, r)
		l.solidsN = dropRect(l.solidsN, r)
	}
	for _, u := range p.K.Use {
		at := Vec{p.X + u.X*sc, p.Y + u.Y*sc}
		pois := l.POIs[p.K.UseKind]
		for i, q := range pois {
			if math.Abs(q.X-at.X) < 0.01 && math.Abs(q.Y-at.Y) < 0.01 {
				l.POIs[p.K.UseKind] = append(pois[:i:i], pois[i+1:]...)
				break
			}
		}
	}
}

func dropRect(rs []Rect, r Rect) []Rect {
	for i, o := range rs {
		if o == r {
			return append(rs[:i:i], rs[i+1:]...)
		}
	}
	return rs
}

// addLoadProp puts a prop of that kind at p (the way ensureBooth does) with its use points.
func (l *Level) addLoadProp(name string, at Vec) *Prop {
	k := propKinds[name]
	p := &Prop{Name: name, K: k, X: at.X, Y: at.Y, Foot: Rect{at.X - k.FW/2, at.Y - k.FH, k.FW, k.FH}, Sort: at.Y + k.SortOff}
	if k.hasFoot {
		p.Foot = Rect{at.X + k.FootDX, at.Y + k.FootDY, k.FW, k.FH}
	}
	if sc := l.Def.PropScale; sc > 0 && sc != 1 {
		p.scale = sc
		p.Foot = Rect{at.X + (p.Foot.X-at.X)*sc, at.Y + (p.Foot.Y-at.Y)*sc, p.Foot.W * sc, p.Foot.H * sc}
	}
	l.Props = append(l.Props, p)
	if !k.NoSolid {
		l.solidsP = append(l.solidsP, p.Foot)
		l.solidsN = append(l.solidsN, p.Foot)
	}
	for _, u := range k.Use {
		l.POIs[k.UseKind] = append(l.POIs[k.UseKind], Vec{at.X + u.X*p.sc(), at.Y + u.Y*p.sc()})
	}
	return p
}

// poisonSpotFor looks for the best free spot for a new place to poison. ok says whether a spot passes; score: lower is better.
func (l *Level) poisonSpotFor(name string, ok func(Vec) bool, score func(Vec) float64) (Vec, bool) {
	k := propKinds[name]
	if k == nil {
		return Vec{}, false
	}
	wide := l.wideGrid()
	wideN := wideReachCount(l, wide)
	var banned []Vec
	okOpen := func(p Vec) bool { // never where it would close a way through (boothspacing.go)
		for _, b := range banned {
			if dist(b, p) < 20 {
				return false
			}
		}
		return ok(p)
	}
	// first where the guests wander (all of its footprint: the lawn the sack race of PARÍS runs on is left out of
	// it), then anywhere; party: the ESTADIO, the DJ plays on the pitch and the punch stands there too
	for _, m := range []struct{ party, strict bool }{{false, true}, {true, true}, {false, false}, {true, false}} {
		for tries := 0; tries < 12; tries++ {
			p, found := l.poisonSpotScan(name, okOpen, score, m.party, m.strict)
			if !found {
				break
			}
			w2 := append([]bool(nil), wide...)
			markWide(l, w2, instFoot(PropInst{Kind: name, X: p.X, Y: p.Y}, k))
			n2, seen := wideReach(l, w2)
			if wideN-n2 <= wideCells(instFoot(PropInst{Kind: name, X: p.X, Y: p.Y}, k))+24 && wideUsesOK(l, seen, k, p, 1) {
				return p, true
			}
			banned = append(banned, p)
		}
	}
	return Vec{}, false
}

// partyFloors: floors that are bad for a booth but where the party itself happens.
var partyFloors = map[string]bool{"pitch": true, "arena": true, "ice": true}

// badGroundParty: badGround without the floors of the party (partyFloors).
func (l *Level) badGroundParty(p Vec) bool {
	d := l.Def
	if d.Highway && d.Road.Has(p.X, p.Y) {
		return true
	}
	for _, f := range d.Floors {
		if spotBadFloors[f.Kind] && !partyFloors[f.Kind] && f.R.Grow(6).Has(p.X, p.Y) {
			return true
		}
	}
	for _, pd := range d.Pads {
		if math.Hypot(pd.X-p.X, pd.Y-p.Y) < 60 {
			return true
		}
	}
	for _, rs := range d.Roads {
		if rs.R.Grow(8).Has(p.X, p.Y) {
			return true
		}
	}
	return false
}

func (l *Level) poisonSpotScan(name string, ok func(Vec) bool, score func(Vec) float64, partyFloor, strict bool) (Vec, bool) {
	k := propKinds[name]
	if k == nil {
		return Vec{}, false
	}
	reach := l.reachFrom(l.Def.Start)
	best, bs, found := Vec{}, math.Inf(1), false
	inRoam := func(p Vec) bool {
		for _, r := range l.Def.Roam {
			if r.Has(p.X, p.Y) {
				return true
			}
		}
		return len(l.Def.Roam) == 0
	}
	footIn := func(p Vec) bool {
		f := instFoot(PropInst{Kind: name, X: p.X, Y: p.Y}, k)
		for _, c := range []Vec{{f.X, f.Y}, {f.X + f.W, f.Y}, {f.X, f.Y + f.H}, {f.X + f.W, f.Y + f.H}} {
			if !inRoam(c) {
				return false
			}
		}
		return true
	}
	for y := 74.0; y < l.H-30; y += 12 {
		for x := 44.0; x < l.W-40; x += 12 {
			p := Vec{x, y}
			if strict && !footIn(p) {
				continue
			}
			if l.onRoamCentre(name, k, p) {
				continue
			}
			if !ok(p) || !l.boothSpotOK(name, k, p, poisonMargin, reach, partyFloor) || !l.poisonUseRoomy(k, p, reach, partyFloor) {
				continue
			}
			s := score(p)
			if !inRoam(p) { // where the guests walk about is better: they will drink there
				s += 140
			}
			if s < bs {
				best, bs, found = p, s, true
			}
		}
	}
	return best, found
}

// ensurePoisonSpots leaves the level with its two places to poison. It reports whether the level changed.
func (l *Level) ensurePoisonSpots() bool {
	if vipBuilding { // the bare level the VIP zone is looked for in (vip.go): the drinks come later, round the zone
		return false
	}
	fitAllFootprints()
	dj := l.djSpot()
	at := func(p *Prop) Vec { return Vec{p.X, p.Y} }
	have := l.poisonProps()
	changed := false
	var near, far *Prop
	for _, p := range have {
		if d := dist(at(p), dj); d <= poisonNearDJ && (near == nil || d < dist(at(near), dj)) {
			near = p
		}
	}
	// the far one: the biggest distance (from the near one, or from the DJ when there is no near one yet)
	sort.SliceStable(have, func(i, j int) bool {
		ref := dj
		if near != nil {
			ref = at(near)
		}
		return dist(at(have[i]), ref) > dist(at(have[j]), ref)
	})
	for _, p := range have {
		if p == near {
			continue
		}
		if near != nil && dist(at(p), at(near)) >= poisonApart || near == nil && dist(at(p), dj) >= poisonApart-poisonNearDJ/2 {
			far = p
			break
		}
	}
	spare := func(p *Prop) { // a place too many: small ones go, big furniture stays without the poison
		changed = true
		if p.K.W*p.K.H > 2000 {
			p.K = demotedKind(p.K)
		} else {
			l.removeProp(p)
		}
	}
	if !l.Def.Custom { // a level made in the editor keeps what its author put
		for _, p := range append([]*Prop(nil), have...) {
			if p != near && p != far {
				spare(p)
			}
		}
	}
	if changed {
		l.initNav()
	}
	name := l.poisonKindFor()
	nearOK := func(far *Prop) func(Vec) bool {
		return func(p Vec) bool {
			d := dist(p, dj)
			return d <= poisonNearDJ && d >= poisonDJMin && (far == nil || dist(p, at(far)) >= poisonApart)
		}
	}
	if near == nil {
		sp, ok := l.poisonSpotFor(name, nearOK(far), func(p Vec) float64 { return math.Abs(dist(p, dj) - 110) })
		if !ok && far != nil && !l.Def.Custom { // the far one leaves no room near the DJ: it gives way
			spare(far)
			far = nil
			l.initNav()
			sp, ok = l.poisonSpotFor(name, nearOK(nil), func(p Vec) float64 { return math.Abs(dist(p, dj) - 110) })
		}
		if ok {
			near = l.addLoadProp(name, sp)
			changed = true
			l.initNav()
		}
	}
	if far == nil && near != nil {
		mid := Vec{l.W / 2, l.H / 2}
		sp, ok := l.poisonSpotFor(name, func(p Vec) bool { return dist(p, at(near)) >= poisonApart },
			func(p Vec) float64 { return -math.Min(dist(p, at(near)), 480) + 0.2*dist(p, mid) })
		if ok {
			far = l.addLoadProp(name, sp)
			changed = true
			l.initNav()
		}
	}
	l.poisonAt = l.poisonProps()
	return changed
}

// poisonDrinkUses: the spots where the guests stand to drink from the places to poison (they are "drink" places
// like the bars: the guests' drink trips, poiRandom, go to both).
func (l *Level) poisonDrinkUses() []Vec {
	var out []Vec
	for _, p := range l.poisonAt {
		if p.gone || !p.K.Poison {
			continue
		}
		for _, u := range p.K.Use {
			out = append(out, Vec{p.X + u.X*p.sc(), p.Y + u.Y*p.sc()})
		}
	}
	return out
}

// onRoamCentre: the middle of every wandering area stays clear (the game and its tests send people there: the idle
// player of the BANCO waits there while the skater rides by).
func (l *Level) onRoamCentre(name string, k *PropKind, p Vec) bool {
	f := instFoot(PropInst{Kind: name, X: p.X, Y: p.Y}, k).Grow(18)
	for _, r := range l.Def.Roam {
		if c := r.Center(); f.Has(c.X, c.Y) {
			return true
		}
	}
	return false
}

// poisonUseRoomy: the spots where the guests stand to drink have room all round (wide passages, not on a road
// nor at the kerb): a bowl whose drinkers stood on the edge of the AUTOPISTA left the party unbuildable.
func (l *Level) poisonUseRoomy(k *PropKind, p Vec, reach []bool, party bool) bool {
	bad := l.badGround
	if party {
		bad = l.badGroundParty
	}
	for _, u := range k.Use {
		q := Vec{p.X + u.X, p.Y + u.Y}
		if bad(q) || q.Y > l.H-24 {
			return false
		}
		for _, o := range []Vec{{0, 0}, {-12, 0}, {12, 0}, {0, 10}, {-12, 10}, {12, 10}} {
			r := Vec{q.X + o.X, q.Y + o.Y}
			if !l.Free(r) || bad(r) {
				return false
			}
			if cx, cy := int(r.X/navCell), int(r.Y/navCell); cx < 0 || cy < 0 || cx >= l.cw || cy >= l.ch || !reach[cy*l.cw+cx] {
				return false
			}
		}
	}
	return true
}
