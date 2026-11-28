package game

import (
	"fmt"
	"testing"
)

// bankKillVIPs: the player stabs the first n VIPs of the vault (the real killGuest).
func bankKillVIPs(g *Game, n int) {
	for _, v := range g.bankVIPs()[:n] {
		g.killGuest(v.gu, true)
	}
}

func bankReach(l *Level, from Vec, to Vec) bool {
	l.initNav()
	r := l.reachFrom(l.NearestFree(from))
	q := l.NearestFree(to)
	return dist(q, to) < 20 && r[l.navIdx(q)]
}

// The BANCO took the place of GLOW NEON: same index, same icon (the save key of medals, won_N and the album), same
// editor key; the old editor corrections are ignored; the English name is BANK.
func TestBankKeepsNeonKey(t *testing.T) {
	i := campaignIdx("neon")
	if i != 2 {
		t.Fatalf("the bank is at index %d, want 2", i)
	}
	e := campaignLevels[i]
	if e.kind != "bank" || e.title != bankTitle || e.retired || e.icon != "neon" {
		t.Fatalf("index 2: %+v", e)
	}
	if k := campaignKey(i); k != "c03_neon" {
		t.Errorf("editor key %q, want c03_neon", k)
	}
	if !staleOverride(&LevelAsset{Meta: LevelMeta{Title: "GLOW NEON"}}, "neon") {
		t.Error("an editor correction of the old rooftop should be ignored")
	}
	if staleOverride(&LevelAsset{Meta: LevelMeta{Title: bankTitle}}, "neon") {
		t.Error("an editor correction of the bank itself must be kept")
	}
	if floorStyleOf("neon") == fsPad {
		t.Error("the bank must not have the dance-pad floor")
	}
}

func TestBankTitleESEN(t *testing.T) {
	loadLanguages()
	d := genNamed("bank", 411, bankTitle)
	if d == nil {
		t.Fatal("no level")
	}
	if langDataEN[bankTitle] != "BANK" {
		t.Errorf("English title %q", langDataEN[bankTitle])
	}
	for _, s := range []string{d.Intro, partyTypeOfTitle[bankTitle], hintThemes[bankIcon].goal, hintThemes[bankIcon].tip} {
		en, ok := langDataEN[s]
		if s == "" || !ok || en == "" || en == s {
			t.Errorf("%q has no English (%q)", s, en)
		}
		if len([]rune(s)) > 72 || len([]rune(en)) > 72 {
			t.Errorf("%q / %q too long", s, en)
		}
	}
	if genreOfTitle[bankTitle] == "" || len(venueLines[bankIcon]) < 6 || len(paperLevelBank[bankIcon]) < 30 {
		t.Error("music, venue lines or newspaper of the bank missing")
	}
	for _, l := range venueLines[bankIcon] {
		if len([]rune(l.es)) > 48 || len([]rune(l.en)) > 48 {
			t.Errorf("venue line too long: %q / %q", l.es, l.en)
		}
	}
	es, en := bankBackdrop("es"), bankBackdrop("en")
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
	if comTextW("BANCO", 3)+40 > 220 {
		t.Error("the sign does not fit the central block")
	}
}

// Every layout of the dice: nothing on top of anything, everything reachable from the start, two ways out, two gates,
// the key pieces are there, the doors are free of props, two ways to the vault, the arches' strips are clear.
func TestBankLayout(t *testing.T) {
	snapshotPropKinds(t)
	fitAllFootprints()
	for s := int64(1); s <= 5; s++ {
		d := genNamed("bank", s*97, "")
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
		if l.SolidP(d.Start.X, d.Start.Y) || d.Start.Y < 454 {
			t.Errorf("%s: the start %v is blocked or not on the street", name, d.Start)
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
		for _, p := range d.Props {
			cnt[p.Kind]++
		}
		for _, k := range []string{"bank_steps", "bank_teller", "bank_atm", "bank_vault", "bank_boxes", "bank_gold", "bank_monitors", "bank_desk", "bank_column", "dj", "sofa", "car"} {
			if cnt[k] == 0 {
				t.Errorf("%s: no %s", name, k)
			}
		}
		if len(d.Guards) < 6 || len(d.Guards) > 8 || len(d.Dance) == 0 || len(d.Performers) == 0 {
			t.Errorf("%s: %d guard rounds, %d dance floors, %d performers", name, len(d.Guards), len(d.Dance), len(d.Performers))
		}
		// every POI, dance floor, roam area, performer, guard post and the two VIP spots: reachable from the start
		pts := []Vec{bankVIPSpots[0], bankVIPSpots[1]}
		for _, r := range d.Roam {
			pts = append(pts, r.Center())
			if r.Y < roamTopY {
				t.Errorf("%s: a roaming area touches the top edge (%v)", name, r)
			}
		}
		for _, r := range d.Dance {
			pts = append(pts, r.Center())
		}
		for _, p := range d.Performers {
			pts = append(pts, p.Pos)
		}
		for _, rt := range d.Guards {
			pts = append(pts, rt...)
		}
		for _, p := range pts {
			if !bankReach(l, d.Start, p) {
				t.Errorf("%s: (%.0f,%.0f) is not reachable from the start", name, p.X, p.Y)
			}
		}
		// the doors: nothing stands in the gaps (a strip of 14 px on each side) and every gap is walkable
		for _, dr := range d.Doors {
			zone := dr.R.Grow(0)
			if dr.Horiz {
				zone = Rect{dr.R.X, dr.R.Y - 14, dr.R.W, dr.R.H + 28}
			} else {
				zone = Rect{dr.R.X - 14, dr.R.Y, dr.R.W + 28, dr.R.H}
			}
			for _, p := range l.Props {
				if pk := propKinds[p.Name]; pk != nil && !pk.NoSolid && pbOverlap(p.Foot, zone) {
					t.Errorf("%s: %s blocks the door %v", name, p.Name, dr.R)
				}
			}
		}
		// two ways to the vault: the door C, or the door B (or A) and the security room
		for _, plug := range []struct {
			name string
			gap  [2]float64
		}{{"C", bankDoorC}, {"B", bankDoorB}} {
			d2 := *d
			d2.Walls = append(append([]Wall{}, d.Walls...), Wall{bankGate(plug.gap, bankDivY, 10), WallPlaster})
			l2 := buildLevel(&d2)
			for _, v := range bankVIPSpots {
				if !bankReach(l2, d.Start, v) {
					t.Errorf("%s: with the door %s shut the vault is unreachable", name, plug.name)
				}
			}
		}
		d3 := *d
		d3.Walls = append(append([]Wall{}, d.Walls...), Wall{bankGate(bankDoorC, bankDivY, 10), WallPlaster}, Wall{bankGate(bankDoorB, bankDivY, 10), WallPlaster}, Wall{bankGate(bankDoorA, bankDivY, 10), WallPlaster})
		if bankReach(buildLevel(&d3), d.Start, bankVIPSpots[0]) {
			t.Errorf("%s: the vault has more doors than A, B and C", name)
		}
	}
}

// The party: two VIPs in the vault (always, reachable), arches in the entrance and in both doors of the vault, 6-8 guards, the
// ceiling of 70 and the usual VIP zone absent.
func TestBankParty(t *testing.T) {
	killTargetLevels(t)
	prev := bankSeed
	t.Cleanup(func() { bankSeed = prev })
	for _, seed := range []int64{3, 11, 29} {
		bankSeed = seed
		g := playGame(t, campaignIdx("neon"), seed)
		if g.lvl.Def.Title != bankTitle {
			t.Fatalf("level 2 is %q", g.lvl.Def.Title)
		}
		vips := g.bankVIPs()
		if len(vips) != bankVIPN {
			t.Fatalf("seed %d: %d VIPs, want %d", seed, len(vips), bankVIPN)
		}
		for _, v := range vips {
			if !bankVault.Has(v.gu.pos.X, v.gu.pos.Y) || v.gu.out() || vipByID(v.id) == nil {
				t.Errorf("seed %d: VIP %s at %v is not alive inside the vault", seed, v.id, v.gu.pos)
			}
			if !bankReach(g.lvl, g.lvl.Def.Start, v.gu.pos) {
				t.Errorf("seed %d: VIP %s unreachable", seed, v.id)
			}
		}
		if g.lvl.vip != nil {
			t.Errorf("seed %d: the bank has the ordinary VIP zone too", seed)
		}
		n := 0
		for _, gd := range g.guards {
			if gd.vip == 0 {
				n++
			}
		}
		if n < 6 || n > 8 {
			t.Errorf("seed %d: %d guards, want 6-8", seed, n)
		}
		if g.total > totalCapOne || g.total > g.goalMax() {
			t.Errorf("seed %d: kill target %d over the cap (%d / %d)", seed, g.total, totalCapOne, g.goalMax())
		}
		run := g.mdActive()
		if run == nil || len(run.extra) != 3 {
			t.Fatalf("seed %d: the arches are not there (%v)", seed, run)
		}
		if run.door != bankGate(bankEntrance, bankFrontY, 12) || run.extra[1] != bankGate(bankDoorC, bankDivY, 10) || run.extra[2] != bankInnerGate() {
			t.Errorf("seed %d: arches at %v %v, want the entrance and the two doors of the vault", seed, run.door, run.extra)
		}
		// a player crossing the main door sets the alarm off (own dice forced)
		pb := mdBeepP
		mdBeepP = 1
		g.time = 100
		c := run.door.Center()
		g.p.pos = Vec{c.X, run.door.Y - mdBand + 6}
		g.updateMetalDet(0.02)
		g.p.pos = Vec{c.X, run.door.Y + run.door.H + 10}
		g.updateMetalDet(0.02)
		mdBeepP = pb
		if run.trips != 1 {
			t.Errorf("seed %d: the arch of the entrance did not beep (%d)", seed, run.trips)
		}
	}
}

// Killing the VIPs: one is not enough, two meet the objective; the guests that are not VIPs do not count.
func TestBankObjective(t *testing.T) {
	t.Cleanup(func() { vipEliminated = map[string]bool{} })
	g := medalGame(t)
	objArm(t, g, "neon")
	if g.obj.o.id != bankObjID || g.obj.o.need != bankVIPN {
		t.Fatalf("objective %q need %d", g.obj.o.id, g.obj.o.need)
	}
	if g.objBroken() {
		t.Error("the bank objective cannot fail by itself")
	}
	for _, gu := range g.guests {
		if !gu.out() && g.bankState().vips[0].gu != gu && g.bankState().vips[1].gu != gu && gu.perf == "" {
			g.killGuest(gu, true)
			break
		}
	}
	if g.bankDown() != 0 {
		t.Fatal("a plain guest counted as a VIP")
	}
	bankKillVIPs(g, 1)
	if g.objProgress() != 1 || g.objMet() {
		t.Errorf("one VIP: progress %d met %v", g.objProgress(), g.objMet())
	}
	g.killGuest(g.bankVIPs()[1].gu, true)
	if g.objProgress() != 2 || !g.objMet() {
		t.Errorf("two VIPs: progress %d met %v", g.objProgress(), g.objMet())
	}
	if len([]byte(g.obj.o.goal[0])) > 48 || len([]byte(g.obj.o.goal[1])) > 48 {
		t.Error("goal too long")
	}
}

// -level opens the party before the first Update: the facade (BANCO / BANK) must already use the language of the game.
func TestStartLevelPicksLanguageBeforeUpdate(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	auditReset(g)
	gameLang, uiLang = "en", "es"
	g.startLevel(campaignIdx("neon"))
	if uiLang != "en" || comSignLang() != "en" {
		t.Errorf("uiLang %q after startLevel with the game in English", uiLang)
	}
}
