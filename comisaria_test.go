package main

import (
	"fmt"
	"math"
	"testing"
)

// The COMISARÍA took the place of the FESTIVAL: same index, same icon (the save key of medals, won_N and the album),
// same editor key; no big crowd any more; the old festival editor corrections are ignored.
func TestComisariaKeepsFestivalKey(t *testing.T) {
	i := campaignIdx("festival")
	if i != 11 {
		t.Fatalf("the station is at index %d, want 11 (the place of the festival)", i)
	}
	e := campaignLevels[i]
	if e.kind != "comisaria" || e.title != comisariaTitle || e.retired {
		t.Fatalf("index 11: %+v", e)
	}
	if k := campaignKey(i); k != "c12_festival" {
		t.Errorf("editor key %q, want c12_festival", k)
	}
	if bigCrowd["festival"] != 0 {
		t.Error("the station must not be a big-crowd party")
	}
	for _, x := range campaignLevels {
		if x.title == "FESTIVAL" {
			t.Error("the FESTIVAL is still in the campaign")
		}
	}
	old := &LevelAsset{Meta: LevelMeta{Title: "FESTIVAL"}}
	if !staleOverride(old, "festival") {
		t.Error("an editor correction of the old festival should be ignored")
	}
	if staleOverride(&LevelAsset{Meta: LevelMeta{Title: comisariaTitle}}, "festival") {
		t.Error("an editor correction of the station itself must be kept")
	}
	if staleOverride(old, "funfair") {
		t.Error("other parties keep their corrections")
	}
}

// Every layout of the dice: nothing on top of anything, every point reachable from the start, the station has at least
// two ways out, the street fence two gates, and the key pieces are there (patrol cars of the 5 units, booth, barrier,
// STOP, flags, bar, buffet, DJ, toilets, 10 rounds of guards).
func TestComisariaLayout(t *testing.T) {
	snapshotPropKinds(t)
	fitAllFootprints()
	for s := int64(1); s <= 6; s++ {
		d := genNamed("comisaria", s*97, "")
		if d == nil {
			t.Fatalf("seed %d: no level", s)
		}
		name := fmt.Sprintf("seed %d", s)
		l := buildLevel(d)
		for _, is := range levelOverlaps(l) {
			t.Errorf("%s: overlap %s", name, is)
		}
		if b := genBad(d); len(b) > 0 {
			t.Errorf("%s: %d unreachable points, first (%.0f,%.0f)", name, len(b), b[0].X, b[0].Y)
		}
		if l.SolidP(d.Start.X, d.Start.Y) {
			t.Errorf("%s: the start is blocked", name)
		}
		ex, what := buildingExits(l)
		if len(ex) == 0 {
			t.Errorf("%s: no building found", name)
		}
		for k, e := range ex {
			if e < 2 {
				t.Errorf("%s: %s has %d exit(s)", name, what[k], e)
			}
		}
		if n := streetGates(l); n < 2 {
			t.Errorf("%s: %d open gate(s) in the street fence", name, n)
		}
		cnt := map[string]int{}
		units := map[int]bool{}
		for _, p := range d.Props {
			cnt[p.Kind]++
			if p.Kind == "com_patrol" {
				units[p.Var] = true
			}
		}
		for _, k := range []string{"com_booth", "com_barrier", "com_stop", "bar", "buffet", "dj", "toilet", "phone"} {
			if cnt[k] == 0 {
				t.Errorf("%s: no %s", name, k)
			}
		}
		if cnt["flagpole"] < 2 || cnt["com_patrol"] < 5 || len(units) != 5 {
			t.Errorf("%s: flags %d, patrol cars %d of %d units", name, cnt["flagpole"], cnt["com_patrol"], len(units))
		}
		if len(d.Guards) != comStaffN || len(d.Dance) == 0 || len(d.Performers) == 0 {
			t.Errorf("%s: %d guard rounds, %d dance floors, %d performers", name, len(d.Guards), len(d.Dance), len(d.Performers))
		}
		for _, r := range d.Roam {
			if r.Y < roamTopY {
				t.Errorf("%s: a roaming area touches the top edge (%v)", name, r)
			}
		}
	}
}

// The staff: 10 guards, two of each unit, dressed as that unit; no extra special guard; the party stays under the
// hard ceiling of 70 (guests + staff) and is not a big crowd.
func TestComisariaStaffAndCap(t *testing.T) {
	killTargetLevels(t)
	// copGunCache starts again when it passes 64 looks: filled by earlier tests, it emptied between the dressing of
	// the staff and the check below and the same uniform came back as another pointer (failed only after other tests)
	gc := copGunCache
	t.Cleanup(func() { copGunCache = gc })
	copGunCache = map[*CharSet]*CharSet{}
	i := campaignIdx("festival")
	for _, seed := range []int64{3, 11, 29} {
		g := playGame(t, i, seed)
		if g.lvl.Def.Title != comisariaTitle {
			t.Fatalf("level %d is %q", i, g.lvl.Def.Title)
		}
		if n := g.comStaffCount(); n != [5]int{2, 2, 2, 2, 2} {
			t.Errorf("seed %d: staff per unit %v, want two of each", seed, n)
		}
		staff := 0
		for _, gd := range g.guards {
			if gd.vip != 0 {
				continue
			}
			if gd.special || gd.staff == 0 {
				t.Errorf("seed %d: a guard that is not staff (special %v)", seed, gd.special)
				continue
			}
			staff++
			if want := g.copCSFor(&Cop{kind: gd.staff - 1, alt: (staff - 1) % 2}); gd.cs != want {
				t.Errorf("seed %d: guard %d does not wear the uniform of unit %d", seed, staff, gd.staff-1)
			}
		}
		if staff != comStaffN {
			t.Errorf("seed %d: %d staff guards, want %d", seed, staff, comStaffN)
		}
		if g.crowdExtra != 0 {
			t.Errorf("seed %d: big-crowd extra %d", seed, g.crowdExtra)
		}
		if g.total > totalCapOne || g.total > g.goalMax() {
			t.Errorf("seed %d: kill target %d over the cap (%d / %d)", seed, g.total, totalCapOne, g.goalMax())
		}
		if g.guestLive() < 30 {
			t.Errorf("seed %d: only %d guests", seed, g.guestLive())
		}
	}
}

// The title, the short description and the hint read in Spanish and English; the sign says POLICÍA / POLICE.
func TestComisariaTitleESEN(t *testing.T) {
	loadLanguages()
	d := genNamed("comisaria", 95, comisariaTitle)
	if d == nil {
		t.Fatal("no level")
	}
	for _, s := range []string{comisariaTitle, d.Intro, partyTypeOfTitle[comisariaTitle], hintThemes[comIcon].goal, hintThemes[comIcon].tip} {
		en, ok := langDataEN[s]
		if s == "" || !ok || en == "" || en == s {
			t.Errorf("%q has no English (%q)", s, en)
		}
		if len([]rune(s)) > 72 || len([]rune(en)) > 72 {
			t.Errorf("%q / %q too long", s, en)
		}
	}
	if langDataEN[comisariaTitle] != "PRECINCT" {
		t.Errorf("English title %q", langDataEN[comisariaTitle])
	}
	if genreOfTitle[comisariaTitle] == "" || len(venueLines[comIcon]) < 6 || len(paperLevelBank[comIcon]) < 30 {
		t.Error("music, venue lines or newspaper of the station missing")
	}
	for _, l := range venueLines[comIcon] {
		if len([]rune(l.es)) > 48 || len([]rune(l.en)) > 48 {
			t.Errorf("venue line too long: %q / %q", l.es, l.en)
		}
	}
	es, en := comisariaBackdrop("es"), comisariaBackdrop("en")
	same := true
	for k := range es.p {
		if es.p[k] != en.p[k] {
			same = false
			break
		}
	}
	if same {
		t.Error("the sign is the same in both languages")
	}
	if comTextW("POLICÍA", 3)+56 > comBlockX1-comBlockX0 {
		t.Error("the sign does not fit the central block")
	}
}

// The rule of the staff: a staff guard who sees an innocent player does nothing (an ordinary guard would grow
// suspicious and react); a stab seen makes him react at once.
func TestComisariaStaffOnlyReactsToCrime(t *testing.T) {
	killTargetLevels(t)
	g := playGame(t, campaignIdx("festival"), 7)
	var gd *Guard
	for _, x := range g.guards {
		if x.staff > 0 {
			gd = x
			break
		}
	}
	if gd == nil {
		t.Fatal("no staff")
	}
	p := g.p
	oldPos, oldStab, oldWanted := p.pos, p.stabT, g.wanted
	t.Cleanup(func() { p.pos, p.stabT, g.wanted = oldPos, oldStab, oldWanted })
	g.wanted = 0
	place := func() {
		gd.pos = Vec{620, 316}
		gd.dir = DirRight
		gd.state, gd.timer, gd.sight, gd.path = gdWait, 99, 0, nil
		p.pos = Vec{650, 316}
	}
	place()
	if !g.sees(gd.pos, gd.dir, p.pos, guardRange, guardDot) {
		t.Fatal("the test setup: the guard does not see the player")
	}
	for i := 0; i < 240; i++ {
		place()
		gd.sight = math.Min(gd.sight, 1.5)
		g.updateGuard(gd, 1.0/60)
		if gd.state == gdReact || gd.state == gdChase || gd.state == gdBeat {
			t.Fatalf("a staff guard reacted to an innocent player (state %d)", gd.state)
		}
	}
	place()
	gd.staff, gd.sight = 0, 0
	for i := 0; i < 240 && gd.state == gdWait; i++ {
		gd.pos, gd.dir, p.pos = Vec{620, 316}, DirRight, Vec{650, 316}
		g.updateGuard(gd, 1.0/60)
	}
	if gd.state != gdReact && gd.state != gdChase {
		t.Errorf("an ordinary guard should react to the player he sees (state %d)", gd.state)
	}
	gd.staff = 1
	place()
	p.stabT = 0.18
	g.updateGuard(gd, 1.0/60)
	if gd.state != gdReact {
		t.Errorf("a staff guard who sees a stab should react (state %d)", gd.state)
	}
}
