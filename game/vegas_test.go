package game

import "testing"

// LAS VEGAS (the old CASINO, rebuilt as the Strip at night): same index/icon/key, the same name in ES and EN; the
// skyline is a void band; the landmarks are there (lake with its fountain, wheel, sphere, welcome sign, chapel, taxis
// and limousines, slots and roulettes in the street); nothing stands on anything; every performer, roaming area and
// guard post is reachable; the two halls have two doors each.
func TestVegasRebuiltStrip(t *testing.T) {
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
	for _, p := range d.Props {
		have[p.Kind]++
	}
	for k, n := range map[string]int{"vg_lake": 1, "vg_wheel": 1, "vg_sphere": 1, "vg_welcome": 1, "vg_altar": 1, "vg_taxi": 2,
		"vg_limo": 2, "slot": 6, "roulette": 2, "palm": 4, "dj": 1, "punch": 1, "bar": 1, "couch": 1, "vg_blackjack": 1} {
		if have[k] < n {
			t.Errorf("%s: %d in LAS VEGAS, want %d at least", k, have[k], n)
		}
	}
	// slots and roulettes out in the street too (not only in the hall)
	street := 0
	for _, p := range d.Props {
		if (p.Kind == "slot" || p.Kind == "roulette") && p.Y > vgFrontY+12 {
			street++
		}
	}
	if street < 4 {
		t.Errorf("only %d machines in the street", street)
	}
	l := buildLevel(d)
	if ov := levelOverlaps(l); len(ov) > 0 {
		t.Errorf("overlaps: %v", ov)
	}
	if !l.SolidP(480, 60) || !l.SolidP(vgLake.X, vgLake.Y-40) {
		t.Error("the skyline and the lake must not be walkable")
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
	ex, what := buildingExits(l)
	if len(ex) < 2 {
		t.Errorf("want the casino and the chapel as buildings, got %d", len(ex))
	}
	for k, e := range ex {
		if e < 2 {
			t.Errorf("%s has %d exit(s)", what[k], e)
		}
	}
}

func TestVegasSpritesAndText(t *testing.T) {
	for k, wh := range map[string][2]int{"slot": {24, 42}, "roulette": {70, 44}, "vg_lake": {vgLakeW, vgLakeH}, "vg_wheel": {vgWheelW, vgWheelH},
		"vg_sphere": {vgSphereW, vgSphereH}, "vg_welcome": {vgWelcomeW, vgWelcomeH}, "vg_marquee": {vgMarqueeW, vgMarqueeH}, "vg_taxi": {52, 30}, "vg_limo": {100, 28},
		"vg_altar": {72, 66}, "vg_blackjack": {64, 40}} {
		pk := propKinds[k]
		if pk == nil || pk.W != wh[0] || pk.H != wh[1] {
			t.Fatalf("%s size: %+v", k, pk)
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
	// the sphere really changes its picture: every frame differs from the next
	for f := 0; f < vgSphereFrames; f++ {
		a, b := newPix(vgSphereW, vgSphereH), newPix(vgSphereW, vgSphereH)
		drawVgSphere(a, f)
		drawVgSphere(b, (f+1)%vgSphereFrames)
		diff := 0
		for i := range a.p {
			if a.p[i] != b.p[i] {
				diff++
			}
		}
		if diff < 2000 {
			t.Errorf("sphere frames %d and %d look the same", f, f+1)
		}
	}
	for _, s := range []string{"WELCOME", "TO FABULOUZ", "LAS VEGAS", "NEVADA", "BELLAGIA", "PARIZ", "CASINO", "LUCKY", "TAXI", "WINN", "MANDALEY"} {
		for _, r := range s {
			if r != ' ' && vegasGlyph[r][0] == "" {
				t.Errorf("no glyph for %q in %q", r, s)
			}
		}
	}
	if langDataEN[vegasTitle] != "" && langDataEN[vegasTitle] != vegasTitle {
		t.Error("LAS VEGAS title must be the same in ES and EN")
	}
	if crowdKind(&LevelDef{Icon: "casino"}) != "casino" || crowdChance["casino"] <= 0 || crowdChance["casino"] > 0.5 {
		t.Error("LAS VEGAS: some guests come dressed (Elvis, brides, showgirls), not all")
	}
}
