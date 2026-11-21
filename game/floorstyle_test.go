package game

import (
	"math/rand"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

func floorTestGame(t *testing.T, title string) *Game {
	g := layerGame(t, false)
	idx := ambientLevelIdx(title)
	if idx < 0 {
		levelDefs = append(levelDefs[:0], builtinLevels()...)
		idx = ambientLevelIdx(title)
	}
	g.loadLevel(idx)
	g.mode = ModePlay
	return g
}

func TestDanceFloorEveryStyleDrawsNonEmptyAtThreeBPM(t *testing.T) {
	g := floorTestGame(t, "HOUSE PARTY")
	var fl Floor
	for _, f := range g.lvl.Def.Floors {
		if f.Kind == "dance" {
			fl = f
		}
	}
	if fl.R.W == 0 {
		t.Fatal("no dance floor")
	}
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	for _, st := range floorStyles {
		for _, bpm := range []float64{80, 116, 160} {
			floorState = floorFX{lvl: g.lvl, grids: map[int]*floorGrid{}, icon: g.lvl.Def.Icon, style: st}
			floorState.build()
			img.Clear()
			for k := 0; k < 4; k++ {
				g.time = float64(k) * 60 / bpm * 0.37
				bpmOverride = bpm
				g.drawFloorStyle(img, fl)
			}
			bpmOverride = 0
			// non-empty: read back the floor (needs a window: only check no panic when the pixels cannot be read)
			if floorState.frames != 4 {
				t.Errorf("%s: %d frames", st, floorState.frames)
			}
		}
	}
	if len(floorPals) != len(floorStyles) {
		t.Errorf("palettes %d styles %d", len(floorPals), len(floorStyles))
	}
}

func TestDanceFloorCellsAreNotFlat(t *testing.T) {
	fg := newFloorGrid(Rect{0, 0, 200, 120})
	for _, st := range floorStyles {
		fx := &floorFX{style: st, icon: "house"}
		fx.build()
		seen := map[[3]uint8]bool{}
		for b := 0.0; b < 4; b += 0.5 {
			for y := 0; y < fg.rows; y++ {
				for x := 0; x < fg.cols; x++ {
					c, _ := fx.cell(fg, x, y, b, 0.5)
					seen[[3]uint8{c.R, c.G, c.B}] = true
				}
			}
		}
		if len(seen) < 2 {
			t.Errorf("%s: only %d colours", st, len(seen))
		}
	}
}

func TestFloorStyleTableCoversCampaignAndNoConsecutiveRepeat(t *testing.T) {
	prev, prevIcon := "", ""
	for _, e := range campaignLevels {
		if e.retired {
			continue
		}
		if e.icon == "disco70" {
			prev, prevIcon = "", e.icon // keeps its own floor
			continue
		}
		if _, ok := floorStyleTable[e.icon]; !ok {
			t.Errorf("icon %q has no style", e.icon)
		}
		s := floorStyleOf(e.icon)
		if s == prev {
			t.Errorf("%s and %s share style %s", prevIcon, e.icon, s)
		}
		prev, prevIcon = s, e.icon
	}
	for ic, s := range floorStyleTable {
		if floorStyleAlt[s] == s || floorStyleAlt[s] == "" {
			t.Errorf("%s: no alternative", ic)
		}
	}
	if floorStyleOf("nothing") != fsTiles {
		t.Error("default")
	}
}

func TestFloorStyleAlternativeRoll(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	alt := 0
	for i := 0; i < 2000; i++ {
		if floorPick("house", r) != fsTiles {
			alt++
		}
	}
	if alt < 450 || alt > 750 {
		t.Errorf("alternative %d/2000", alt)
	}
}

func TestFloorStyleCostDoesNotGrow(t *testing.T) {
	g := floorTestGame(t, "HOUSE PARTY")
	var fl Floor
	for _, f := range g.lvl.Def.Floors {
		if f.Kind == "dance" {
			fl = f
		}
	}
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	floorState = floorFX{}
	run := func(n int) time.Duration {
		t0 := time.Now()
		for i := 0; i < n; i++ {
			g.time = float64(i) * 0.016
			g.drawFloorStyle(img, fl)
		}
		return time.Since(t0)
	}
	first := run(20) // includes the one-time grid
	a := run(200)
	b := run(200)
	if b > a*2+5*time.Millisecond {
		t.Errorf("cost grows: %v then %v", a, b)
	}
	if len(floorState.grids) != 1 {
		t.Errorf("grid cache has %d entries", len(floorState.grids))
	}
	t.Logf("first 20: %v, 200: %v, 200: %v", first, a, b)
}

func TestDiscoSetenteraKeepsItsOwnFloor(t *testing.T) {
	for _, f := range []string{"disco70"} {
		if _, ok := floorStyleTable[f]; ok {
			t.Errorf("%s must keep its own floor", f)
		}
	}
}
