package game

import (
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"testing"
)

// layoutDump (PH_LAYOUT_DUMP=icon,icon): prints the props of those campaign parties, to design the variants.
func TestLayoutDump(t *testing.T) {
	want := os.Getenv("PH_LAYOUT_DUMP")
	if want == "" {
		t.Skip()
	}
	snapshotPropKinds(t)
	if st := loadAssetStore(); st != nil {
		applyObjects(st.Objs)
	}
	fitAllFootprints()
	for _, d := range builtinLevels()[:campaignN] {
		if !containsWord(want, d.Icon) {
			continue
		}
		fmt.Printf("== %s %s start %v W%v H%v\n", d.Icon, d.Title, d.Start, d.W, d.H)
		cnt := map[string]int{}
		for _, p := range d.Props {
			k := propKinds[p.Kind]
			if k == nil {
				continue
			}
			f, b := instFoot(p, k), instBase(p, k)
			fmt.Printf("%-12s #%d (%4.0f,%4.0f) v%d foot[%3.0f,%3.0f %3.0fx%3.0f] base[%3.0f,%3.0f %3.0fx%3.0f] use%v\n", p.Kind, cnt[p.Kind], p.X, p.Y, p.Var,
				f.X, f.Y, f.W, f.H, b.X, b.Y, b.W, b.H, k.Use)
			cnt[p.Kind]++
		}
		fmt.Printf("roam %v\ndance %v\nperf %v\ndoors %v\npools %v\n", d.Roam, d.Dance, d.Performers, d.Doors, d.Pools)
		if os.Getenv("PH_LAYOUT_WALLS") != "" {
			for _, w := range d.Walls {
				fmt.Printf("wall %v st%d\n", w.R, w.Style)
			}
			for _, f := range d.Floors {
				fmt.Printf("floor %v %s\n", f.R, f.Kind)
			}
		}
	}
}

func containsWord(list, w string) bool {
	s := ""
	for _, c := range list + "," {
		if c == ',' {
			if s == w {
				return true
			}
			s = ""
			continue
		}
		s += string(c)
	}
	return false
}

// layoutFixed: what a variant may never move or change (walls, doors, floors, start, performers, zones...).
var layoutFixedKinds = map[string]bool{
	"dj": true, "stage": true, "speaker": true, "truss": true, "screen": true, "bar": true, "minibar": true, "punch": true,
	"buffet_drinks": true, "toilet": true, "portapotty": true, "bathtub": true, "stall": true, "lift": true, "phone": true,
	"stool": true, "fireplace": true, "fridge": true, "counter": true, "stove": true, "mirrorball": true, "murray": true,
	"car": true, "motorbike": true, "rope": true, "slot": true,
}

// layoutCampaign: the campaign party with that icon (nil if none).
func layoutCampaign(defs []*LevelDef, icon string) (int, *LevelDef) {
	for i, d := range defs[:campaignN] {
		if d.Icon == icon {
			return i, d
		}
	}
	return -1, nil
}

// layoutCheckAll: every variant of every party with variants, with the prop sizes in force.
func layoutCheckAll(t *testing.T, tag string) {
	defs := builtinLevels()
	for icon, plans := range layoutPlans {
		if len(plans) < 2 || len(plans) > 3 {
			t.Errorf("%s: %d variants, want 2-3", icon, len(plans))
		}
		_, d := layoutCampaign(defs, icon)
		if d == nil {
			t.Errorf("%s: no campaign party with that icon", icon)
			continue
		}
		badO := len(genBad(d))
		exO, _ := buildingExits(layoutBuild(d))
		for v := 1; v <= len(plans); v++ {
			name := fmt.Sprintf("%s %s v%d", tag, icon, v)
			if n := len(plans[v-1]); n < 1 || n > 3 {
				t.Errorf("%s: moves %d props (1-3)", name, n)
			}
			nd := layoutApply(d, v)
			if nd == nil || nd == d {
				t.Errorf("%s: not built", name)
				continue
			}
			for _, m := range plans[v-1] {
				if layoutFixedKinds[m.Kind] {
					t.Errorf("%s: moves %s, which must stay", name, m.Kind)
				}
			}
			// only the props of the plan moved; nothing else of the definition changed
			moved := 0
			for i := range d.Props {
				if d.Props[i] != nd.Props[i] {
					moved++
					if d.Props[i].Kind != nd.Props[i].Kind || d.Props[i].Var != nd.Props[i].Var {
						t.Errorf("%s: prop %d changed kind or look", name, i)
					}
				}
			}
			if moved != len(plans[v-1]) {
				t.Errorf("%s: %d props moved, the plan has %d", name, moved, len(plans[v-1]))
			}
			if !reflect.DeepEqual(d.Walls, nd.Walls) || !reflect.DeepEqual(d.Doors, nd.Doors) || !reflect.DeepEqual(d.Floors, nd.Floors) ||
				d.Start != nd.Start || !reflect.DeepEqual(d.Performers, nd.Performers) || !reflect.DeepEqual(d.Roam, nd.Roam) ||
				!reflect.DeepEqual(d.Dance, nd.Dance) || !reflect.DeepEqual(d.Pools, nd.Pools) || !reflect.DeepEqual(d.Pads, nd.Pads) {
				t.Errorf("%s: walls, doors, floors, start, performers or zones changed", name)
			}
			// the safety net of the game: overlaps, start, reach of performers / zones / points of use, pockets, edges
			for _, p := range layoutProblems(d, nd) {
				t.Errorf("%s: %s", name, p)
			}
			// strict reach (wide passages, like the generators demand): no new unreachable point
			if b := genBad(nd); len(b) > badO {
				t.Errorf("%s: %d points the guests cannot reach (original %d), first %v", name, len(b), badO, b[0])
			}
			// buildings keep their exits (2 or more)
			exV, what := buildingExits(layoutBuild(nd))
			if len(exV) != len(exO) {
				t.Errorf("%s: %d buildings, original %d", name, len(exV), len(exO))
			}
			for k, e := range exV {
				if e < 2 {
					t.Errorf("%s: %s has %d exit(s)", name, what[k], e)
				}
			}
			// the check the game runs at load accepts it
			if layoutVariant(d, v) == nil {
				t.Errorf("%s: rejected by layoutVariant", name)
			}
		}
	}
}

// Every variant of every party, with the built-in prop sizes and with the sprites of assets/ (the game uses those).
func TestLayoutVariantsAreSafe(t *testing.T) {
	snapshotPropKinds(t)
	fitAllFootprints()
	layoutCheckAll(t, "bare")
	if st := loadAssetStore(); st != nil {
		applyObjects(st.Objs)
		fitAllFootprints()
		layoutCheckAll(t, "assets")
	} else {
		t.Log("no assets folder: only the built-in sizes were checked")
	}
}

// Variant 0 is the original definition itself (same pointer) and equal, field by field, to a fresh build of the party.
func TestLayoutVariantZeroIsOriginal(t *testing.T) {
	a, b := builtinLevels(), builtinLevels()
	for icon := range layoutPlans {
		_, da := layoutCampaign(a, icon)
		_, db := layoutCampaign(b, icon)
		if layoutApply(da, 0) != da {
			t.Errorf("%s: variant 0 is not the original definition", icon)
		}
		if fmt.Sprintf("%v|%v|%v|%v|%v|%v|%v", da.Props, da.Walls, da.Floors, da.Doors, da.Start, da.Roam, da.Performers) !=
			fmt.Sprintf("%v|%v|%v|%v|%v|%v|%v", db.Props, db.Walls, db.Floors, db.Doors, db.Start, db.Roam, db.Performers) {
			t.Errorf("%s: two builds of the original differ", icon)
		}
		v1 := layoutApply(da, 1)
		if fmt.Sprintf("%v", da.Props) != fmt.Sprintf("%v", db.Props) || v1 == da {
			t.Errorf("%s: making variant 1 touched the original", icon)
		}
	}
}

// The dice: own rand (g.rng untouched), half of the parties original, every variant comes out; -layout fixes it;
// an editor correction, the RETO DE HOY, the random pool and parties without plans never change.
func TestLayoutPickRules(t *testing.T) {
	defs := builtinLevels()
	saved, seed, rng, now := *layoutF, layoutSeed, layoutRng, layoutNow
	t.Cleanup(func() { *layoutF, layoutSeed, layoutRng, layoutNow = saved, seed, rng, now })
	*layoutF = -1
	layoutSeed, layoutRng = 99, nil
	g := &Game{rng: rand.New(rand.NewSource(5))}
	i, d := layoutCampaign(defs, "house")
	count := map[int]int{}
	for k := 0; k < 2000; k++ {
		nd := g.layoutPick(i, d)
		count[layoutNow]++
		if (layoutNow == 0) != (nd == d) {
			t.Fatalf("layoutNow %d does not match the definition", layoutNow)
		}
	}
	if count[0] < 900 || count[0] > 1100 {
		t.Errorf("original in %d of 2000 parties, want about half", count[0])
	}
	for v := 1; v < layoutCount("house"); v++ {
		if count[v] < 200 {
			t.Errorf("variant %d only %d times", v, count[v])
		}
	}
	if g.rng.Int63() != rand.New(rand.NewSource(5)).Int63() {
		t.Error("layoutPick moved g.rng")
	}
	// -layout N
	for v := 0; v < layoutCount("house"); v++ {
		*layoutF = v
		nd := g.layoutPick(i, d)
		if layoutNow != v || (v == 0) != (nd == d) {
			t.Errorf("-layout %d gave variant %d", v, layoutNow)
		}
	}
	*layoutF = 9
	if g.layoutPick(i, d); layoutNow != layoutCount("house")-1 {
		t.Errorf("-layout 9 gave %d, want the last one", layoutNow)
	}
	*layoutF = 1
	// an editor correction wins
	e := cloneDef(d)
	e.edited = true
	if g.layoutPick(i, e) != e || layoutNow != 0 {
		t.Error("a party with an editor override was varied")
	}
	// RETO DE HOY
	g.dc = &dailyChallenge{}
	if g.layoutPick(i, d) != d {
		t.Error("the RETO DE HOY was varied")
	}
	g.dc = nil
	// random pool and parties without plans
	if len(defs) > campaignN && g.layoutPick(campaignN, defs[campaignN]) != defs[campaignN] {
		t.Error("a random-mode level was varied")
	}
	for j, dd := range defs[:campaignN] {
		if layoutPlans[dd.Icon] == nil && g.layoutPick(j, dd) != dd {
			t.Errorf("%s has no plans but was varied", dd.Icon)
		}
	}
}

// Parties with an editor correction are marked, so they keep their layout.
func TestLayoutOverrideMarksEdited(t *testing.T) {
	saved := levelOverrides
	t.Cleanup(func() { levelOverrides = saved })
	i := campaignIdx("house")
	base := builtinLevels()[i]
	la := levelAssetFromDef(base, "house-fix")
	la.Meta.Override = campaignKey(i)
	levelOverrides = map[string]*LevelAsset{campaignKey(i): la}
	defs := builtinLevels()
	if !defs[i].edited {
		t.Error("the party with an override is not marked as edited")
	}
	if j := campaignIdx("neon"); defs[j].edited {
		t.Error("a party without override is marked as edited")
	}
}

// loadLevel plays the variant: -layout 2 in the house moves the bed; -layout 0 plays levelDefs itself.
func TestLayoutLoadLevelPlaysVariant(t *testing.T) {
	g := layerGame(t, false)
	saved, now := *layoutF, layoutNow
	t.Cleanup(func() { *layoutF, layoutNow = saved, now })
	i := campaignIdx("house")
	if i < 0 || i >= campaignN || levelDefs[i].Icon != "house" {
		t.Fatalf("house party not found (%d)", i)
	}
	*layoutF = 2
	g.loadLevel(i)
	if layoutNow != 2 {
		t.Fatalf("variant %d played, want 2", layoutNow)
	}
	bed := false
	for _, p := range g.lvl.Props {
		if p.Name == "bed" && p.X == 660 && p.Y == levelDefs[i].lowY(352) {
			bed = true
		}
	}
	if !bed {
		t.Error("the bed of variant 2 is not where the plan puts it")
	}
	for _, p := range levelDefs[i].Props {
		if p.Kind == "bed" && p.X != 790 {
			t.Error("playing the variant moved the bed of the original definition")
		}
	}
	*layoutF = 0
	g.loadLevel(i)
	if layoutNow != 0 {
		t.Error("-layout 0 did not play the original definition")
	}
	for _, p := range g.lvl.Props {
		if p.Name == "bed" && p.X != 790 {
			t.Error("-layout 0: the bed is not in its original place")
		}
	}
}
