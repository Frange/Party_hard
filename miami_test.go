package main

import "testing"

// MIAMI BEACH rebuilt (v1.7.0): same index, icon, key and title; the landmarks of the photos are there (two art deco
// hotels with neon, the band shell of the DJ, palms with lights, the tiki bar, the pool with sunbeds, patio tables,
// chiringuitos and the lifeguard hut on the sand, the coral wall, convertibles on Ocean Drive); nothing of the old
// beach concert is left; nothing stands on anything; every performer, roaming area and guard post is reachable.
func TestMiamiRebuilt(t *testing.T) {
	_ = layerGame(t, false)
	pi := campaignIdx("beach")
	if pi != 1 || campaignKey(pi) != "c02_beach" {
		t.Fatalf("beach slot %d key %q", pi, campaignKey(pi))
	}
	d := levelDefs[pi]
	if d.Title != miamiTitle || langDataEN[d.Intro] == "" || len(d.Intro) > 120 {
		t.Fatalf("title %q intro %q (en %q)", d.Title, d.Intro, langDataEN[d.Intro])
	}
	if !beachParty(d) || seaShoreY(d) != miaSandY {
		t.Error("MIAMI BEACH must stay a beach party (sea sky + sand): the tide, the foam and the closed sea need it")
	}
	have := map[string]int{}
	for _, p := range d.Props {
		have[p.Kind]++
	}
	for k, n := range map[string]int{"mia_hotel": 2, "mia_shell": 1, "mia_palmlit": 4, "mia_tiki": 1, "mia_shack": 2, "mia_tower": 1,
		"mia_car": 4, "mia_table": 4, "mia_coral": 5, "sunbed": 4, "palm": 5, "dj": 1, "punch": 1} {
		if have[k] < n {
			t.Errorf("%s: %d in MIAMI BEACH, want %d at least", k, have[k], n)
		}
	}
	for _, old := range []string{"stage", "bungalow", "screen", "truss", "lifeguard", "surfboard", "crate", "barrel", "motorbike"} {
		if have[old] > 0 {
			t.Errorf("the old beach concert is still there: %s", old)
		}
	}
	for _, f := range d.Floors {
		if f.Kind == "boardwalk" {
			t.Error("the old boardwalk is still there")
		}
	}
	if len(d.Pools) != 1 || !d.Swim {
		t.Fatal("MIAMI BEACH needs its pool (the lifeguards of the medal watch it)")
	}
	l := buildLevel(d)
	if ov := levelOverlaps(l); len(ov) > 0 {
		t.Errorf("overlaps: %v", ov)
	}
	if !l.SolidP(480, 40) || !l.SolidP(120, 250) || !l.SolidP(840, 250) {
		t.Error("the sea and the two hotels must not be walkable")
	}
	reach := l.reachFrom(l.NearestFree(d.Start))
	ok := func(p Vec) bool {
		q := l.NearestFree(p)
		cx, cy := l.cellOf(q)
		return dist(p, q) <= 24 && l.cellFree(cx, cy) && reach[cy*l.cw+cx]
	}
	for _, pf := range d.Performers {
		if !ok(pf.Pos) && !ok(Vec{pf.Pos.X, pf.Pos.Y + 12}) {
			t.Errorf("performer %v unreachable", pf.Pos)
		}
	}
	for _, r := range append(append([]Rect{}, d.Roam...), d.Dance...) {
		if !ok(r.Center()) {
			t.Errorf("area %v unreachable", r)
		}
	}
	for _, route := range d.Guards {
		for _, p := range route {
			if !ok(p) {
				t.Errorf("guard post %v unreachable", p)
			}
		}
	}
	// the sand is reached through both openings of the coral wall, the deck through both openings of the hedge
	for _, gp := range miaCoralGaps {
		if !ok(Vec{(gp[0] + gp[1]) / 2, 198}) {
			t.Errorf("coral wall opening %v closed", gp)
		}
	}
	for _, gp := range miaHedgeGaps {
		if !ok(Vec{(gp[0] + gp[1]) / 2, miaHedgeY + 4}) {
			t.Errorf("hedge opening %v closed", gp)
		}
	}
	// every place to drink (tiki bar, chiringuitos, punch) can be reached
	for _, p := range l.POIs["drink"] {
		if !ok(p) {
			t.Errorf("drink spot %v unreachable", p)
		}
	}
}

func TestMiamiSprites(t *testing.T) {
	for _, k := range []string{"mia_hotel", "mia_shell", "mia_palmlit", "mia_tiki", "mia_shack", "mia_tower", "mia_car", "mia_table", "mia_coral"} {
		pk := propKinds[k]
		if pk == nil {
			t.Fatalf("%s missing", k)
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
			if n < pk.W*pk.H/6 {
				t.Errorf("%s v%d nearly empty (%d px)", k, v, n)
			}
		}
	}
	// the two hotels differ (pink FLAMINGO, turquoise CORAL) and their names have a glyph for every letter
	a, b := newPix(miaHotelW, miaHotelH), newPix(miaHotelW, miaHotelH)
	drawMiaHotel(a, 0)
	drawMiaHotel(b, 1)
	diff := 0
	for i := range a.p {
		if a.p[i] != b.p[i] {
			diff++
		}
	}
	if diff < 4000 {
		t.Error("the two hotels look the same")
	}
	for _, s := range append(miaHotelNames[:], "TIKI", "BAR") {
		for _, r := range s {
			if vegasGlyph[r][0] == "" {
				t.Errorf("no glyph for %q in %q", r, s)
			}
		}
	}
	if langDataEN[miamiTitle] != "" && langDataEN[miamiTitle] != miamiTitle {
		t.Error("MIAMI BEACH must be the same in ES and EN")
	}
}

// An editor correction saved for the old beach concert is ignored; one made on the new map is kept.
func TestMiamiStaleOverride(t *testing.T) {
	old := &LevelAsset{Meta: LevelMeta{Title: miamiTitle, Props: []LevelProp{{Kind: "stage"}, {Kind: "bungalow"}}}}
	if !staleOverride(old, "beach") {
		t.Error("the old beach concert correction must be ignored")
	}
	cur := &LevelAsset{Meta: LevelMeta{Title: miamiTitle, Props: []LevelProp{{Kind: "mia_hotel"}}}}
	if staleOverride(cur, "beach") {
		t.Error("a correction of the new map must be kept")
	}
	if miamiStale(old, "house") {
		t.Error("only the beach")
	}
}
