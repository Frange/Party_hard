package game

import (
	"strings"
	"testing"
)

// v1.9.213: the first five parties of the list have the band for good; the others do not.
func TestBandOnFirstFiveRows(t *testing.T) {
	want := []string{"house", "boat", "ranch", "stadium", "hunted"}
	slots := campaignSlots()
	for row, idx := range slots {
		d := builtinLevels()[idx]
		has := row < len(want)
		if has && d.Icon != want[row] {
			t.Errorf("row %d is %s, want %s", row+1, d.Icon, want[row])
		}
		if d.Band != has || bandLevel(d) != has {
			t.Errorf("row %d (%s): band %v, want %v", row+1, d.Icon, d.Band, has)
		}
	}
}

// Nothing of the scenario is under the band, and what people use can be reached from the start (every variant of
// the furniture, one and two players).
func TestBandSceneryBelowAndReachable(t *testing.T) {
	for _, idx := range []int{0, campaignIdx("boat"), campaignIdx("ranch"), campaignIdx("stadium"), huntedIdx} {
		for _, two := range []bool{false, true} {
			g := peLoad(t, idx, two)
			g.mode = ModePlay
			l := g.lvl
			d := l.Def
			if !d.Band {
				t.Fatalf("%s: no band", d.Icon)
			}
			base := builtinLevels()[idx]
			for v := 0; v < layoutCount(d.Icon); v++ {
				dv := layoutApply(base, v)
				if dv == nil {
					t.Errorf("%s: layout %d lost a prop", d.Icon, v)
					continue
				}
				lv := buildLevel(dv)
				for _, p := range lv.Props {
					if top := bandPropTop(p.Name, p.K, p.Y); top < bandH {
						t.Errorf("%s layout %d: %s at %.0f,%.0f reaches y %.0f", d.Icon, v, p.Name, p.X, p.Y, top)
					}
				}
			}
			for _, w := range d.Walls {
				if w.Style != WallVoid && w.R.Y < bandH {
					t.Errorf("%s: wall %v under the band", d.Icon, w.R)
				}
			}
			if d.Sign != "" && d.SignPos.Y-20 < bandH {
				t.Errorf("%s: sign at %v", d.Icon, d.SignPos)
			}
			reach := l.reachFrom(l.NearestFree(d.Start))
			can := func(what string, p Vec) {
				q := l.NearestFree(p)
				cx, cy := l.cellOf(q)
				if q.Y < bandFoot-0.01 || dist(p, q) > 40 || !reach[cy*l.cw+cx] {
					t.Errorf("%s two=%v: %s %v not reachable (nearest %v)", d.Icon, two, what, p, q)
				}
			}
			for _, r := range d.Roam {
				can("roam", r.Center())
			}
			for _, r := range d.Dance {
				can("dance", r.Center())
			}
			for _, pf := range d.Performers {
				can("performer", pf.Pos)
			}
			for _, r := range d.Guards {
				for _, p := range r {
					can("guard", p)
				}
			}
			for _, ps := range l.POIs {
				for _, p := range ps {
					can("use point", p)
				}
			}
			if issues := levelOverlaps(l); len(issues) > 0 {
				t.Errorf("%s: %v", d.Icon, issues)
			}
			g.guests[0].pos.Y, g.p.pos.Y = 10, 20 // somebody pushed up goes back
			for k := 0; k < 60*20; k++ {
				g.updatePlay(1.0 / 60)
				for i, gu := range g.guests {
					if !gu.out() && gu.pos.Y < bandFoot-0.01 {
						t.Fatalf("%s frame %d: guest %d at y=%v", d.Icon, k, i, gu.pos.Y)
					}
				}
				for _, p := range g.players() {
					if p.pos.Y < bandFoot-0.01 {
						t.Fatalf("%s frame %d: player at y=%v", d.Icon, k, p.pos.Y)
					}
				}
				for _, c := range g.cops {
					if c.pos.Y < bandFoot-0.01 {
						t.Fatalf("%s frame %d: cop at y=%v", d.Icon, k, c.pos.Y)
					}
				}
			}
		}
	}
}

// The scoreboard of the band: nothing of it runs into another part, whatever is on it.
func TestBandHUDFits(t *testing.T) {
	g := peLoad(t, 0, true)
	g.mode = ModePlay
	all := []string{"POLICIA:9", "FBI:9", "MILITAR:9", "SWAT:9", "PAWER RANGERS:9", "ASESINO:9"}
	s := g.bandForces(all)
	if g.textW(s, 1) > bandLeftW {
		t.Errorf("forces too wide: %v %q", g.textW(s, 1), s)
	}
	if strings.Contains(s, "...") {
		t.Errorf("forces cut: %q", s)
	}
	g.challenge = true
	lines := g.bandChipLines()
	if bandChipY+bandChipDY*float64(len(lines)-1)+13 > bandH {
		t.Errorf("%d rows of chips", len(lines))
	}
	for _, b := range g.hudChipBoxes() {
		if b.x < bandSideX || b.x+b.w > helpBtnX-8 || b.y+b.h > bandH {
			t.Errorf("chip %q at %+v", b.c.s, b)
		}
	}
}
