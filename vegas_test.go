package main

import "testing"

// LAS VEGAS (the old CASINO): same index/icon/key, name in ES and EN, the decoration is there, solid-free and in
// the yards, the sprites keep their size and are not empty, the old actors are still there and all is reachable.
func TestVegasRenamedInPlaceAndDecorated(t *testing.T) {
	_ = layerGame(t, false)
	pi := campaignIdx("casino")
	if pi < 0 || campaignLevels[pi].title != vegasTitle || campaignKey(pi) != "c20_casino" {
		t.Fatalf("casino slot %d title %q key %q", pi, campaignLevels[pi].title, campaignKey(pi))
	}
	d := levelDefs[pi]
	if d.Title != vegasTitle || langDataEN[d.Intro] == "" || len(d.Intro) > 120 {
		t.Fatalf("title %q intro %q (en %q)", d.Title, d.Intro, langDataEN[d.Intro])
	}
	if partyTypeOfTitle[vegasTitle] == "" || genreForTitle(vegasTitle).id != "jazz" || suitPlan[vegasTitle] == 0 {
		t.Error("the title-keyed tables did not follow LAS VEGAS")
	}
	have := map[string]int{}
	slots, rouls := 0, 0
	for _, p := range d.Props {
		have[p.Kind]++
		switch p.Kind {
		case "slot":
			slots++
		case "roulette":
			rouls++
		}
	}
	for _, k := range []string{"vegassign", "vegasfount", "vegashotel", "vegastower", "vegasballoon"} {
		if have[k] == 0 {
			t.Errorf("no %s in LAS VEGAS", k)
		}
		if propKinds[k] == nil || !propKinds[k].NoSolid {
			t.Errorf("%s must be NoSolid decoration", k)
		}
	}
	if slots == 0 || rouls == 0 {
		t.Errorf("slots %d roulettes %d", slots, rouls)
	}
	l := buildLevel(d)
	if ov := levelOverlaps(l); len(ov) > 0 {
		t.Errorf("overlaps: %v", ov)
	}
	seen := reachable(l, d.Start)
	for _, pf := range d.Performers {
		p := pf.Pos
		if !seen[[2]int{int(p.X) / 4, int(p.Y) / 4}] && !seen[[2]int{int(p.X) / 4, int(p.Y)/4 + 3}] {
			t.Errorf("performer %v unreachable", p)
		}
	}
}

func TestVegasSpritesSizeAndText(t *testing.T) {
	for k, wh := range map[string][2]int{"slot": {24, 42}, "roulette": {70, 44}, "vegassign": {88, 118}, "vegasfount": {96, 64},
		"vegashotel": {92, 110}, "vegastower": {36, 100}, "vegasballoon": {40, 64}} {
		pk := propKinds[k]
		if pk == nil || pk.W != wh[0] || pk.H != wh[1] {
			t.Fatalf("%s size changed: %+v", k, pk)
		}
		for v := 0; v < max(1, pk.Vars); v++ {
			b := newPix(pk.W, pk.H)
			pk.Draw(b, v)
			n := 0
			for y := 0; y < pk.H; y++ {
				for x := 0; x < pk.W; x++ {
					if b.get(x, y).A > 0 {
						n++
					}
				}
			}
			if n < 100 {
				t.Errorf("%s v%d nearly empty (%d px)", k, v, n)
			}
		}
	}
	for _, s := range []string{"BIENVENIDOS", "WELCOME", "LAS VEGAS", "FABULOZO"} {
		for _, r := range s {
			if r != ' ' && vegasGlyph[r][0] == "" {
				t.Errorf("no glyph for %q", r)
			}
		}
	}
	if len(vegasTitle) > 48 || langDataEN[vegasTitle] != "" && langDataEN[vegasTitle] != vegasTitle {
		t.Error("LAS VEGAS title must be the same in ES and EN")
	}
}
