package game

import (
	"math/rand"
	"strings"
	"testing"
)

// loadOktober loads the OKTOBERFEZT from the campaign (its row, icon "cake") on the audit game.
func loadOktober(t *testing.T, seed int64) *Game {
	t.Helper()
	g := layerGame(t, false)
	god, rng := g.god, g.rng
	t.Cleanup(func() {
		g.god, g.rng = god, rng
		g.cops, g.veh, g.bodies = nil, nil, nil
		g.mode = ModeMenu
	})
	idx := campaignIdx(oktoIcon)
	if idx < 0 || idx >= len(levelDefs) || levelDefs[idx].Title != oktoberTitle {
		t.Fatalf("the OKTOBERFEZT is not built at campaign index %d", idx)
	}
	// the goal visitors (12 "keep" faces since v1.8.2) take the places of the ordinary guests this test counts, and the
	// weighted famous picks use their own time-seeded dice (famousprio.go): both pinned, like peLoad does
	prevVis, prevFoc, prevFam := charVisitors, charVisitorsFocus, famPrioRng
	t.Cleanup(func() { charVisitors, charVisitorsFocus, famPrioRng = prevVis, prevFoc, prevFam })
	charVisitors, charVisitorsFocus = 4, 0
	famPrioRng = rand.New(rand.NewSource(seed*13 + 7))
	g.rng = rand.New(rand.NewSource(seed))
	g.loadLevel(idx)
	g.rng = rand.New(rand.NewSource(seed))
	g.mode = ModePlay
	g.god = true
	return g
}

// v1.5.x: the OKTOBERFEZT took the place of the FIESTA DE CUMPLEAÑOS: the same index (row 22 of the list), the same
// internal icon "cake" (won_N, medal and editor key kept), not retired, the birthday gone from the campaign and the
// random pool; an editor correction of the old birthday is ignored; the -kind flag still loads it. The title is the
// same in Spanish and English and has one letter changed from the real name.
func TestOktoberInCampaignAndTitle(t *testing.T) {
	const birthdayIdx = 23 // the index of the FIESTA DE CUMPLEAÑOS in v1.5.0 (row 22: two retired parties before it)
	idx := campaignIdx(oktoIcon)
	if oktoIcon != "cake" || idx != birthdayIdx {
		t.Fatalf("icon %q at index %d, want \"cake\" at %d", oktoIcon, idx, birthdayIdx)
	}
	e := campaignLevels[idx]
	if e.kind != "oktoberfest" || e.title != oktoberTitle || e.retired {
		t.Fatalf("campaign entry %+v", e)
	}
	if row := campaignSlotOf(idx); row != 19 { // (v1.9.205 order)
		t.Errorf("the OKTOBERFEZT is row %d of the list, want 20", row+1)
	}
	for _, e := range campaignLevels {
		if e.kind == "birthday" || e.title == "FIESTA DE CUMPLEAÑOS" {
			t.Errorf("the birthday party is still in the campaign: %+v", e)
		}
	}
	for _, e := range extraLevels {
		if e.kind == "birthday" || e.title == "FIESTA DE CUMPLEAÑOS" {
			t.Errorf("the birthday party is in the random pool: %+v", e)
		}
	}
	for _, d := range levelDefs {
		if d.Title == "FIESTA DE CUMPLEAÑOS" {
			t.Error("the birthday party is still built (campaign or random mode)")
		}
	}
	defs := builtinLevels()
	if idx >= campaignN || defs[idx].Title != oktoberTitle || defs[idx].Icon != oktoIcon {
		t.Error("the level is not built at its campaign index")
	}
	old := &LevelAsset{}
	old.Meta.Title = "FIESTA DE CUMPLEAÑOS"
	mine := &LevelAsset{}
	mine.Meta.Title = oktoberTitle
	if !staleOverride(old, oktoIcon) || staleOverride(mine, oktoIcon) || staleOverride(old, "hockey") {
		t.Error("an editor correction of the old birthday must be ignored, one of the OKTOBERFEZT kept")
	}
	if d := devKindLevel("oktoberfest"); d == nil || d.Icon != oktoIcon || d.Title != oktoberTitle {
		t.Error("the -kind oktoberfest flag no longer loads the level")
	}
	if devKindLevel("nonsense") != nil {
		t.Error("an unknown kind gave a level")
	}
	if oktoberTitle != "OKTOBERFEZT" || strings.Contains(strings.ToUpper(oktoberTitle), "OKTOBERFEST") {
		t.Errorf("title %q must have one letter changed", oktoberTitle)
	}
	snapshotLang(t)
	uiLang = "en"
	if tr(oktoberTitle) != oktoberTitle {
		t.Errorf("the English title is %q, want the same", tr(oktoberTitle))
	}
	if g := genreForTitle(oktoberTitle); g.label != "Música: Polka" {
		t.Errorf("genre label %q", g.label)
	}
	if levelIconArt[oktoIcon] == nil || floorStyleOf(oktoIcon) == fsHearts || crowdKind(&LevelDef{Icon: oktoIcon}) != "" ||
		vaKindOf(&LevelDef{Icon: oktoIcon}) != "" || mirrorBallIcons[oktoIcon] || bigCrowd[oktoIcon] != 0 {
		t.Error("a birthday table still applies to the OKTOBERFEZT (icon art, floor, cone hats, clowns, mirror ball, big crowd)")
	}
	if len(paperLevelBank[oktoIcon]) < 30 {
		t.Errorf("%d news of the party, want >= 30", len(paperLevelBank[oktoIcon]))
	}
	for _, p := range paperLevelBank[oktoIcon] {
		if strings.Contains(strings.ToLower(p.es), "cumplea") || strings.Contains(strings.ToLower(p.en), "birthday") {
			t.Errorf("a birthday news item in the OKTOBERFEZT: %q", p.es)
		}
	}
}

// The medal: 4 kills of guests who are DRINKING. In real play (pinned dice) there are always people drinking (bars,
// stalls, buffet and the long tables), some climb on the long tables to dance (drawn higher, the place does not move),
// and stabbing four drinkers wins the medal.
func TestOktoberDrinkersMedalAndTableDance(t *testing.T) {
	for _, seed := range []int64{1, 2} {
		g := sp1Party(t, oktoIcon, seed)
		if g.obj == nil || g.obj.o.id != "okto_lastround" {
			t.Fatal("no objective armed in the OKTOBERFEZT")
		}
		g.slasherT = 1e9 // no special killer (planned ones, time guarantee, extras): he empties the party and this test is about the drinkers
		if s, _ := g.objChip(); s != "OBJ 0/4" {
			t.Errorf("chip %q", s)
		}
		samples, sum, danced := 0, 0, 0
		for i := 0; i < 30*90; i++ {
			g.updatePlay(1.0 / 30)
			for _, gu := range g.guests {
				if g.oktoLifted(gu) {
					danced++
				}
			}
			if i%30 == 0 && i >= 30*20 {
				samples++
				for _, gu := range g.guests {
					if !gu.out() && g.objDrinking(gu) {
						sum++
					}
				}
			}
		}
		avg := float64(sum) / float64(samples)
		t.Logf("seed %d: %.1f guests drinking on average, %d frames of table dancing", seed, avg, danced)
		if avg < 3 {
			t.Errorf("seed %d: only %.1f guests drinking on average", seed, avg)
		}
		if danced == 0 {
			t.Errorf("seed %d: nobody danced on a long table in 90 s", seed)
		}
		// six drinkers, one at a time, with the real knife (a stab may go to something closer: the waiter, the pizza
		// boy, a dog... then another drinker is tried)
		got, tries := 0, 0
		for got < objDrinkNeed && tries < 30 {
			tries++
			var tgt *Guest
			for w := 0; w < 30*40 && tgt == nil; w++ {
				g.updatePlay(1.0 / 30)
			find:
				for _, gu := range g.guests {
					if gu.out() || gu.state != gDrink || g.pevTaken(gu) {
						continue
					}
					for _, o := range g.guests {
						if o != gu && !o.out() && dist(o.pos, gu.pos) < 20 {
							continue find
						}
					}
					tgt = gu
					break
				}
			}
			if tgt == nil {
				t.Fatalf("seed %d: kill %d: nobody drinking alone for 40 s", seed, got+1)
			}
			g.p.pos, g.p.dead, g.p.cooldown, g.p.stabT, g.p.knockT, g.p.stunT = Vec{tgt.pos.X + 8, tgt.pos.Y}, false, 0, 0, 0, 0
			g.stab()
			if tgt.dead {
				got++
			}
			if n := g.objCount(objDrinkK); n != got {
				t.Fatalf("seed %d: %d drinkers stabbed, counter %d", seed, got, n)
			}
		}
		if got < objDrinkNeed {
			t.Fatalf("seed %d: only %d drinkers stabbed in %d tries", seed, got, tries)
		}
		t.Logf("seed %d: %d drinkers down in %d stabs", seed, got, tries)
		g.objTick()
		if !g.objMet() {
			t.Errorf("seed %d: four drinkers down and the objective is not met", seed)
		}
	}
}

// Every layout of the dice: nothing on top of anything, everything reachable, at least two ways in, the key pieces
// are there, the party stays under the hard ceiling.
func TestOktoberLayout(t *testing.T) {
	snapshotPropKinds(t)
	fitAllFootprints()
	for s := int64(0); s < 6; s++ {
		d := genNamed("oktoberfest", oktoberSeed+s*131, "")
		if d == nil {
			t.Fatalf("seed %d: no level", s)
		}
		l := buildLevel(d)
		for _, is := range levelOverlaps(l) {
			t.Errorf("seed %d: overlap %s", s, is)
		}
		if b := genBad(d); len(b) > 0 {
			t.Errorf("seed %d: %d unreachable points, first (%.0f,%.0f)", s, len(b), b[0].X, b[0].Y)
		}
		if l.SolidP(d.Start.X, d.Start.Y) {
			t.Errorf("seed %d: the start is blocked", s)
		}
		ex, what := buildingExits(l)
		for k, e := range ex {
			if e < 2 {
				t.Errorf("seed %d: %s has %d exit(s)", s, what[k], e)
			}
		}
		if n := streetGates(l); n < 2 {
			t.Errorf("seed %d: %d street gates", s, n)
		}
		cnt := map[string]int{}
		for _, p := range d.Props {
			cnt[p.Kind]++
		}
		for _, k := range []string{"stage", "okt_table", "okt_beerbar", "okt_stand", "okt_garland", "okt_heart", "okt_arch",
			"okt_tuba", "okt_bass", "barrel", "ferris", "pine", "portapotty"} {
			if cnt[k] == 0 {
				t.Errorf("seed %d: no %s", s, k)
			}
		}
		if len(d.Dance) == 0 || len(d.Performers) == 0 || len(d.Guards) < 3 || !d.Day {
			t.Errorf("seed %d: dance %d performers %d guards %d day %v", s, len(d.Dance), len(d.Performers), len(d.Guards), d.Day)
		}
		if d.Guests+len(d.Guards) > 70 {
			t.Errorf("seed %d: %d guests + %d guards over the ceiling of 70", s, d.Guests, len(d.Guards))
		}
		for _, r := range d.Roam {
			if r.Y < roamTopY {
				t.Errorf("seed %d: a roaming area touches the top edge (%v)", s, r)
			}
		}
	}
}

// Every ordinary guest wears lederhosen or dirndl, the famous faces too (oktoDressFamous); VIPs, performers (the
// band) and kids keep their look, and the cap of 70 holds.
func TestOktoberEveryGuestDressed(t *testing.T) {
	killTargetLevels(t)
	for _, seed := range []int64{3, 11} {
		g := loadOktober(t, seed)
		if g.lvl.Def.Icon != oktoIcon {
			t.Fatalf("icon %q", g.lvl.Def.Icon)
		}
		if g.total > totalCapOne {
			t.Errorf("seed %d: %d people, over the cap", seed, g.total)
		}
		plain, dressed := 0, 0
		for _, gu := range g.guests {
			if gu.cs == nil || gu.cs.Spec == nil || gu.out() || gu.perf != "" || gu.keep || gu.quirk != "" ||
				gu.py != nil || gu.famousOK || isKidSlug(gu.cs.Spec.Name) || (!oktoDressFamous && g.isFamous(gu.cs.Spec.Name)) {
				continue
			}
			plain++
			id := ""
			if l := int(gu.cs.dress.look); l > 0 && l < len(costumeLooks) {
				id = costumeLooks[l].id
			}
			if id == "bavhat" || id == "bavbody" {
				dressed++
			} else {
				t.Errorf("seed %d: ordinary guest %q wears %q", seed, gu.cs.Spec.Name, id)
			}
		}
		if plain < 4 || dressed != plain {
			t.Errorf("seed %d: %d of %d ordinary guests dressed (groups and performers keep their look)", seed, dressed, plain)
		}
		for _, gu := range g.guests {
			if gu.perf != "" && gu.cs != nil && gu.cs.dress.look != 0 {
				t.Errorf("seed %d: the performer %q of the band was dressed", seed, gu.perf)
			}
		}
		// the dress changes the picture (men and women)
		for _, female := range []bool{false, true} {
			base := costumeBases(t)
			for _, b := range base {
				if b.Spec.Female != female {
					continue
				}
				up := baseFrame(b, AnimIdle, vFront, 0)
				o := &pixBuf{w: up.w, h: up.h, p: append([]byte(nil), up.p...)}
				cs := dressedCharSet(b, dressKey{uint8(costumeLookIdx("bavbody")), 1})
				if oob := cs.paintDress(o, AnimIdle, vFront, 0); oob != 0 {
					t.Errorf("female %v: %d pixels outside the frame", female, oob)
				}
				diff := 0
				for i := range o.p {
					if o.p[i] != up.p[i] {
						diff++
					}
				}
				if diff < 20 {
					t.Errorf("female %v: the dress barely shows (%d)", female, diff)
				}
				break
			}
		}
	}
}
