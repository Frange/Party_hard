package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"testing"
)

// PLAZA DE TOROS (v1.6.1, bullring_geo.go): rebuilt after the user's feedback ("se pisan mil cosas, no tiene
// perspectiva, puedes pisar por las gradas"). The stands and the barrier are SOLID, the ruedo is big, the props stand
// only on free ground, and there are FOUR gates, one per side, each a straight passage 56 px wide out to the esplanade.

// bullringDef: the campaign PLAZA DE TOROS (kind "bullring", icon "bull").
func bullringDef(t *testing.T) (*LevelDef, int) {
	t.Helper()
	killTargetLevels(t)
	for i, e := range campaignLevels {
		if e.kind == "bullring" {
			if e.icon != "bull" || e.title != "PLAZA DE TOROS" {
				t.Fatalf("the bullring entry changed: %+v", e)
			}
			return levelDefs[i], i
		}
	}
	t.Fatal("no bullring in the campaign")
	return nil, -1
}

// bullringDefs: the campaign bullring and a spread of seeds of the generator (the random mode uses them too).
func bullringDefs(t *testing.T) map[string]*LevelDef {
	d, _ := bullringDef(t)
	out := map[string]*LevelDef{"campaign": d}
	for s := int64(1); s <= 12; s++ {
		out[fmt.Sprintf("seed%d", s)] = genNamed("bullring", s*97, "")
	}
	return out
}

func bullringGeomHash(d *LevelDef) string {
	h := fnv.New64a()
	for _, w := range d.Walls {
		fmt.Fprintf(h, "w%.2f,%.2f,%.2f,%.2f,%d;", w.R.X, w.R.Y, w.R.W, w.R.H, w.Style)
	}
	for _, r := range d.Roam {
		fmt.Fprintf(h, "r%.2f,%.2f,%.2f,%.2f;", r.X, r.Y, r.W, r.H)
	}
	fmt.Fprintf(h, "W%.0f,H%.0f", d.W, d.H)
	return fmt.Sprintf("%x", h.Sum64())
}

// bullGateWant: the documented gates (v1.6.1): the axis of each passage and where it comes out into the esplanade.
var bullGateWant = [4]struct {
	side string
	exit Vec
}{{"E", Vec{808, 236}}, {"S", Vec{480, 414}}, {"W", Vec{152, 236}}, {"N", Vec{480, 48}}}

// The 4 exits (updated on purpose in v1.6.1, the user asked to move them): one per side, at the documented places; each
// a passage at least 48 px wide (56) from the esplanade to the sand, free for the player and for the navigation all
// along; the exit point has free room around it (not against the stands nor the top wall or the street fence).
func TestBullringFourExitsUnchanged(t *testing.T) {
	d, _ := bullringDef(t)
	if d.W != 960 || d.H != 540 {
		t.Fatalf("size %vx%v, want 960x540", d.W, d.H)
	}
	for i, w := range bullGateWant {
		if e := bullGateExit(i); e != w.exit {
			t.Errorf("gate %s comes out at %v, documented %v", w.side, e, w.exit)
		}
	}
	l := buildLevel(d)
	for i, w := range bullGateWant {
		e := w.exit
		// from the exit point to the sand, along the axis, the full width minus 4 px of each kerb: >= 48 px free
		dir := Vec{bullCX - e.X, bullCY - e.Y}
		n := math.Hypot(dir.X, dir.Y)
		dir = Vec{dir.X / n, dir.Y / n}
		perp := Vec{-dir.Y, dir.X}
		reachedSand := false
		for s := 0.0; s < n; s += 2 {
			c := Vec{e.X + dir.X*s, e.Y + dir.Y*s}
			if bullZone(c.X, c.Y) == bzSand {
				reachedSand = true
				break
			}
			for off := -24.0; off <= 24; off += 4 {
				p := Vec{c.X + perp.X*off, c.Y + perp.Y*off}
				if l.SolidP(p.X, p.Y) {
					t.Errorf("gate %s: solid at %v (%.0f px off the axis)", w.side, p, off)
					break
				}
			}
			if !l.Free(c) {
				t.Errorf("gate %s: the axis is closed to the navigation at %v", w.side, c)
			}
		}
		if !reachedSand {
			t.Errorf("gate %s: its passage never reaches the sand", w.side)
		}
		// room round the exit point: 14 px free everywhere, so nobody comes out against a wall
		for _, o := range []Vec{{0, 0}, {14, 0}, {-14, 0}, {0, 14}, {0, -14}} {
			if l.SolidP(e.X+o.X, e.Y+o.Y) {
				t.Errorf("gate %s: the exit %v is against something (%v)", w.side, e, o)
			}
		}
		_ = i
	}
	// the north exit is clear of the top wall (y 14) and of the stands (y 65); the south one of the stands and the fence
	if e := bullGateExit(3); e.Y-14 < 30 || bullOutTop-e.Y < 14 {
		t.Errorf("north exit %v too close to the top wall or the stands", e)
	}
	if e := bullGateExit(1); 444-e.Y < 30 || e.Y-bullOutBot < 14 {
		t.Errorf("south exit %v too close to the stands or the street fence", e)
	}
	if h := bullringGeomHash(d); h != bullringHashWant {
		t.Errorf("walls or zones of the bullring changed (hash %s): update bullGateWant/the hash on purpose only", h)
	}
}

// v1.6.1: the lower side roam zones were shortened (y 272..322) to keep the lower corners free for the VIP zone;
// walls and gates are the same.
const bullringHashWant = "9dfee6883dfa6723"

// Nobody walks on the stands or on the barrier: every point painted as stands/barrier is solid for the player and
// closed to the navigation; nothing of the level (roam zones, dance, start, guards, animals, DJ) is on them; and in a
// real party (the wild bull loose, 25 s) no guest, guard, cop or animal ever stands on them.
func TestBullringNobodyWalksOnTheStands(t *testing.T) {
	d, _ := bullringDef(t)
	l := buildLevel(d)
	bad := 0
	for y := bullOutTop; y < bullOutBot; y += 2 {
		for x := 160.0; x < 800; x += 2 {
			z := bullZone(x, y)
			if z != bzStands && z != bzBarrier {
				continue
			}
			if !l.SolidP(x, y) {
				bad++
				if bad < 6 {
					t.Errorf("(%v,%v) is stands/barrier but the player can stand there", x, y)
				}
			}
			deep := true // the navigation is a grid of 8 px cells: only checked 6 px or more inside
			for _, o := range []Vec{{6, 0}, {-6, 0}, {0, 6}, {0, -6}} {
				if zz := bullZone(x+o.X, y+o.Y); zz != bzStands && zz != bzBarrier {
					deep = false
				}
			}
			if deep && l.Free(Vec{x, y}) {
				bad++
				if bad < 6 {
					t.Errorf("(%v,%v) is stands/barrier but the navigation walks it", x, y)
				}
			}
		}
	}
	onStands := func(p Vec) bool { z := bullZone(p.X, p.Y); return z == bzStands || z == bzBarrier }
	for _, r := range d.Roam {
		for y := r.Y; y <= r.Y+r.H; y += 4 {
			for x := r.X; x <= r.X+r.W; x += 4 {
				if onStands(Vec{x, y}) {
					t.Fatalf("roam zone %v reaches the stands at (%v,%v)", r, x, y)
				}
			}
		}
	}
	for _, r := range d.Dance {
		if onStands(r.Center()) || onStands(Vec{r.X, r.Y}) || onStands(Vec{r.X + r.W, r.Y + r.H}) {
			t.Errorf("dance floor %v on the stands", r)
		}
	}
	for _, gr := range d.Guards {
		for _, p := range gr {
			if onStands(p) {
				t.Errorf("guard route point %v on the stands", p)
			}
		}
	}
	for _, a := range d.Animals {
		if onStands(a.Pos) {
			t.Errorf("animal %s starts on the stands", a.Kind)
		}
	}
	// a real party, with the wild bull loose
	g := bwParty(t, 5)
	for i := 0; i < 60*25; i++ {
		g.updatePlay(1.0 / 60)
		if i%10 != 0 {
			continue
		}
		for _, gu := range g.guests {
			if !gu.out() && onStands(gu.pos) {
				t.Fatalf("frame %d: guest at %v on the stands", i, gu.pos)
			}
		}
		for _, gd := range g.guards {
			if !gd.dead && onStands(gd.pos) {
				t.Fatalf("frame %d: guard at %v on the stands", i, gd.pos)
			}
		}
		for _, c := range g.cops {
			if onStands(c.pos) {
				t.Fatalf("frame %d: cop at %v on the stands", i, c.pos)
			}
		}
		for _, a := range g.animals {
			if !a.dead && onStands(a.pos) {
				t.Fatalf("frame %d: animal at %v on the stands", i, a.pos)
			}
		}
	}
}

// No object stands on another, on a wall, on the stands or the barrier, or in a gate passage (campaign and seeds, with
// the booths, toilets and items the game adds by itself); the props are on the sand, in the callejón or in the
// esplanade only.
func TestBullringNoObjectsOnTopOfEachOther(t *testing.T) {
	defs := bullringDefs(t)
	var names []string
	for n := range defs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		l := buildLevel(defs[n])
		for _, is := range levelOverlaps(l) {
			t.Errorf("%s: %s", n, is)
		}
		for _, p := range l.Props {
			f := p.Foot
			for y := f.Y; y <= f.Y+f.H; y += 2 {
				for x := f.X; x <= f.X+f.W; x += 2 {
					switch bullZone(x, y) {
					case bzStands, bzBarrier, bzPass:
						t.Errorf("%s: %s at (%v,%v) stands on the stands/barrier or in a gate", n, p.Name, p.X, p.Y)
						y, x = f.Y+f.H+1, f.X+f.W+1
					}
				}
			}
			for i := 0; i < 4; i++ {
				if rectsOverlap(f, bullExitClear(i)) {
					t.Errorf("%s: %s at (%v,%v) blocks the way out of gate %d", n, p.Name, p.X, p.Y, i)
				}
			}
		}
	}
}

// Reachability: every free cell of the plaza is reached from the start (no pockets, the callejón included), and each
// of the 4 gates on its own leads from the start to the sand (the other three shut).
func TestBullringGatesReachable(t *testing.T) {
	for n, d := range bullringDefs(t) {
		l := buildLevel(d)
		start := l.NearestFree(d.Start)
		reach := l.reachFrom(start)
		for c := range l.blocked {
			if l.blocked[c] || reach[c] {
				continue
			}
			p := cellCenter(c%l.cw, c/l.cw)
			if p.Y < 440 && p.X > 14 && p.X < 946 {
				t.Errorf("%s: free cell %v not reachable from the start", n, p)
				break
			}
		}
		callejon := false
		for c := range l.blocked {
			p := cellCenter(c%l.cw, c/l.cw)
			if !l.blocked[c] && bullZone(p.X, p.Y) == bzCallejon && reach[c] {
				callejon = true
				break
			}
		}
		if !callejon {
			t.Errorf("%s: the callejón is closed", n)
		}
		for _, dz := range d.Dance {
			if !reach[l.navIdx(l.NearestFree(dz.Center()))] {
				t.Errorf("%s: dance floor %v unreachable", n, dz)
			}
		}
		centre := l.navIdx(l.NearestFree(Vec{bullCX, bullCY + 60}))
		shut := append([]bool(nil), l.blocked...)
		for open := 0; open < 4; open++ {
			copy(l.blocked, shut)
			for c := range l.blocked {
				p := cellCenter(c%l.cw, c/l.cw)
				if bullZone(p.X, p.Y) == bzPass && bullInGate(p.X, p.Y) != open {
					l.blocked[c] = true
				}
			}
			if r := l.reachFrom(start); !r[centre] {
				t.Errorf("%s: through gate %d alone the ruedo is unreachable", n, open)
			}
		}
		copy(l.blocked, shut)
	}
}

// The ruedo is the big thing: far bigger than the old one (r 141 circle, ~62 000 px²) and much bigger than the stands.
func TestBullringBigRuedoSmallStands(t *testing.T) {
	sand, stands := 0, 0
	for y := 0.0; y < 540; y++ {
		for x := 0.0; x < 960; x++ {
			switch bullZone(x+0.5, y+0.5) {
			case bzSand:
				sand++
			case bzStands:
				stands++
			}
		}
	}
	if sand < 80000 || stands*3/2 > sand {
		t.Errorf("sand %d px², stands %d px²", sand, stands)
	}
}

// bullExitClear: the ground in front of a gate, outside the stands, that must stay clear: the width of the passage and
// 40 px beyond the stands (or up to the wall).
func bullExitClear(i int) Rect {
	h := bullGateHalf
	switch i {
	case 0:
		return Rect{bullCX + bullOutRX - 4, bullCY - h, 44, 2 * h}
	case 1:
		return Rect{bullCX - h, bullOutBot - 4, 2 * h, 44}
	case 2:
		return Rect{bullCX - bullOutRX - 40, bullCY - h, 44, 2 * h}
	}
	return Rect{bullCX - h, 16, 2 * h, bullOutTop - 12}
}

// The VIP zone has room in the plaza (v1.6.1): it goes in a lower corner of the esplanade, its carpet, cordon and the
// way to its gate never on the stands, the barrier or a gate passage, and at least 24 px from every gate exit.
func TestBullringVIPZoneFits(t *testing.T) {
	for name, d := range bullringDefs(t) {
		bullVIPFits(t, name, d)
	}
}

func bullVIPFits(t *testing.T, name string, d *LevelDef) {
	t.Helper()
	nd, z := vipPlace(d, "king")
	if nd == nil || z == nil {
		t.Errorf("%s: no VIP zone fits in the plaza", name)
		return
	}
	area := Rect{z.in.X - 14, z.in.Y - 22, z.in.W + 28, z.in.H + 22 + 40}
	for y := area.Y; y <= area.Y+area.H; y += 2 {
		for x := area.X; x <= area.X+area.W; x += 2 {
			if zn := bullZone(x, y); zn != bzOut {
				t.Errorf("%s: VIP zone %v reaches the plaza (zone %d) at (%v,%v)", name, z.in, zn, x, y)
				return
			}
		}
	}
	for i := 0; i < 4; i++ {
		if e := bullGateExit(i); area.Grow(24).Has(e.X, e.Y) {
			t.Errorf("%s: VIP zone %v in front of gate %d (%v)", name, z.in, i, e)
		}
	}
}
