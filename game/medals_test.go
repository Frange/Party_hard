package game

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// medalGame: the shared test game in one-player play, with its progress put back afterwards.
func medalGame(t *testing.T) *Game {
	t.Helper()
	g := hudPlay(t, false)
	snapshotGlobals(t)
	progressFrozen = true
	if len(levelDefs) < campaignN || campaignN == 0 {
		t.Fatal("no campaign")
	}
	tl := append([]Trophy(nil), trophyList...)
	prevGod := g.god // v1.7.0: TestBankGuestsSpread turned god on and the next parties (RETO, wild bull) ran immune
	t.Cleanup(func() {
		trophyList = tl
		g.god = prevGod
		g.run = runStats{}
		g.dc, g.challenge, g.stealth = nil, false, false
		g.toasts = nil
		g.obj, g.objTries, g.fromEditor = nil, nil, false // the objective of the level (levelobjectives.go)
		g.loadLevel(0)
	})
	return g
}

// The parties with a medal are the campaign list as it is (the island never), whatever is inserted later.
func TestMedalLevelsAreTheCampaign(t *testing.T) {
	ls := medalLevels()
	if len(ls) != len(campaignLevels)-len(retiredParties()) { // the retired parties give none (campaign_retired.go)
		t.Fatalf("%d medal parties for %d campaign parties (%d retired)", len(ls), len(campaignLevels), len(retiredParties()))
	}
	for _, k := range ls {
		if k == "jurassic" || k == "" {
			t.Errorf("party %q gives a medal", k)
		}
	}
	if medalLevel("jurassic") {
		t.Error("the island gives a medal")
	}
}

// v1.5.0: the medal = the party won + the objective of the level met; once per party, never twice, only campaign
// parties (never the RETO DE HOY, the stealth mode, the random mode, the island or the editor).
func TestMedalAwardOnlyImproves(t *testing.T) {
	g := medalGame(t)
	g.progress.Medals = nil
	house := campaignIdx("house")
	arm := func() {
		g.loadLevel(house)
		g.mode = ModePlay
		g.objBegin()
	}
	// objective not met: no medal
	arm()
	g.awardMedal()
	if g.medalOf("house") != medalNone || g.run.medal != medalNone || !g.run.medalOn || g.run.objMet {
		t.Fatalf("medal without the objective: %v %+v", g.progress.Medals, g.run)
	}
	// met: the medal, new
	arm()
	g.objBump(objHid, 5)
	g.awardMedal()
	if g.medalOf("house") != medalGold || !g.run.medalNew || g.run.medal != medalGold || !g.run.objMet {
		t.Fatalf("objective met: saved %d, run %+v", g.medalOf("house"), g.run)
	}
	// a second call in the same party changes nothing (newspaper demo + completeLevel)
	g.awardMedal()
	if !g.run.medalNew || g.progress.Medals["house"] != medalGold {
		t.Fatal("awardMedal ran twice")
	}
	// again in another party: kept, not new, nothing duplicated
	arm()
	g.objBump(objHid, 9)
	g.awardMedal()
	if g.run.medalNew || g.run.medal != medalGold || len(g.progress.Medals) != 1 {
		t.Fatalf("second medal: %+v %v", g.run, g.progress.Medals)
	}
	// no medal: RETO DE HOY, challenge, stealth, a random roll, the island, the editor
	g.progress.Medals = nil
	for name, set := range map[string]func(){
		"reto":    func() { g.dc = &dailyChallenge{} },
		"challe":  func() { g.challenge = true },
		"stealth": func() { g.stealth = true },
		"random":  func() { g.levelIdx = campaignN },
		"island":  func() { g.levelIdx = specialJurassic },
		"editor":  func() { g.fromEditor = true },
	} {
		g.loadLevel(house)
		set()
		g.objBegin()
		if g.obj != nil {
			t.Errorf("%s armed the objective", name)
		}
		g.awardMedal()
		if len(g.progress.Medals) != 0 || g.run.medalOn {
			t.Errorf("%s gave a medal: %v", name, g.progress.Medals)
		}
		g.dc, g.challenge, g.stealth, g.fromEditor = nil, false, false, false
	}
}

// The trophy wants gold in EVERY party of the list (counted from the list, so a new party joins by itself), not the island.
func TestMedalTrophyAllGold(t *testing.T) {
	g := medalGame(t)
	delete(g.progress.Trophies, medalTrophy)
	g.progress.Medals = map[string]int{"jurassic": medalGold}
	ls := medalLevels()
	for _, k := range ls[:len(ls)-1] {
		g.progress.Medals[k] = medalGold
	}
	delete(g.progress.Medals, ls[len(ls)-1])
	for _, i := range retiredParties() { // a retired party with a medal never counts (campaign_retired.go)
		g.progress.Medals[campaignLevels[i].icon] = medalGold
	}
	g.medalSync()
	g.checkTrophies()
	if g.progress.Trophies[medalTrophy] {
		t.Fatal("trophy with a party left")
	}
	var tr Trophy
	for _, x := range trophyList {
		if x.id == medalTrophy {
			tr = x
		}
	}
	if tr.need != len(ls) || g.progress.Stats[medalStat] != len(ls)-1 || secretTrophy[medalTrophy] {
		t.Fatalf("x/N: %d/%d (want %d/%d), secret %v", g.progress.Stats[medalStat], tr.need, len(ls)-1, len(ls), secretTrophy[medalTrophy])
	}
	g.progress.Medals[ls[len(ls)-1]] = medalGold
	g.medalSync()
	g.checkTrophies()
	if !g.progress.Trophies[medalTrophy] {
		t.Fatal("no trophy with gold everywhere")
	}
	// a party inserted later (the pirate ship) is needed too
	old := campaignLevels
	t.Cleanup(func() { campaignLevels = old; g.medalSync() })
	campaignLevels = append(append([]campaignEntry(nil), old[:len(old)-1]...), campaignEntry{kind: "x", icon: "test_new"}, old[len(old)-1])
	g.medalSync()
	if g.medalAllGold() || g.progress.Stats[medalStat] != len(ls) {
		t.Error("a new party without gold still counts as all gold")
	}
	// it is one more trophy before the legend; the legend stays the last one
	if trophyList[len(trophyList)-1].id != legendTrophy {
		t.Error("the legend is not the last trophy")
	}
}

// v1.0.0 saves: no medals field, load the same, nothing lost; round trip; a game without a save does not break.
func TestMedalSaveCompatible(t *testing.T) {
	old := `{"unlocked":12,"stats":{"won_0":2,"kills":340},"trophies":{"t_first":true},"wallet":900,"owned":["hat:x"],"equip":{"hat":"hat:x"},"campaignRev":2,"started":1700000000}`
	p, _, err := decodeProgress([]byte(old), true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Medals != nil || p.MenuTier != 0 || p.MedalRev != 0 || p.Unlocked != 12 || p.Wallet != 900 || p.Stats["kills"] != 340 ||
		!p.Trophies["t_first"] || p.CampaignRev != 2 {
		t.Fatalf("old save read as %+v", p)
	}
	js, _ := json.Marshal(p)
	for _, k := range []string{"medals", "menuTier", "medalRev"} {
		if strings.Contains(string(js), `"`+k+`"`) {
			t.Errorf("a save without medals writes %q", k)
		}
	}
	// round trip through the real (signed, obfuscated) file
	dir := t.TempDir()
	path := filepath.Join(dir, "progress.json")
	p.Medals = map[string]int{"house": medalGold, "station": medalBronze}
	p.MenuTier, p.MedalRev = tierGold, 1
	if err := writeProgressFile(path, p); err != nil {
		t.Fatal(err)
	}
	q, found := readProgressFile(path)
	if !found || q.Medals["house"] != medalGold || q.Medals["station"] != medalBronze || q.MenuTier != tierGold || q.MedalRev != 1 ||
		q.Unlocked != 12 || q.Wallet != 900 {
		t.Fatalf("round trip: %+v", q)
	}
	c := cloneProgress(q)
	c.Medals["house"] = 1
	if q.Medals["house"] != medalGold {
		t.Error("cloneProgress shares the medals map")
	}
	// no save at all
	if _, found := readProgressFile(filepath.Join(dir, "none.json")); found {
		t.Error("found a save that does not exist")
	}
	g := medalGame(t)
	g.progress = Progress{Unlocked: 1}
	g.medalLegacyInit()
	if g.progress.MenuTier != tierNormal || g.progress.MedalRev != medalRevNow || g.medalOf("house") != medalNone || g.goldCount() != 0 {
		t.Errorf("new game: %+v", g.progress)
	}
	g.loadLevel(0)
	g.objBegin()
	g.objBump(objHid, 5)
	g.awardMedal() // nil map: created
	if g.medalOf(g.lvl.Def.Icon) != medalGold {
		t.Error("no medal on a new game")
	}
}

// The safeguard: whoever had every trophy (silver/gold menu, COMPLETADO 100 %) in v1.0.0 keeps it with the new trophy.
func TestMedalStickyMenuTier(t *testing.T) {
	g := medalGame(t)
	// a real v1.0.0 file: its 25 parties won (the BARCO PIRATA did not exist), migrated as newGame does
	p := v100Save(25, upTo(25), nil)
	migrateProgress(&p)
	if p.Stats[fmt.Sprintf("won_%d", pirateIdx)] != 0 || p.CampaignRev != campaignRev {
		t.Fatal("the pirate ship came won from v1.0.0")
	}
	for _, tr := range trophyList {
		if tr.id != medalTrophy {
			p.Trophies[tr.id] = true
		}
	}
	g.progress = p
	g.dbg.tier = 0
	if g.othersDone() {
		t.Fatal("the new trophy should be missing")
	}
	g.medalLegacyInit()
	if g.progress.MenuTier < tierSilver || g.menuTier() < tierSilver || !g.allTrophies() {
		t.Fatalf("v1.0.0 save with every trophy: tier %d (kept %d), all %v", g.menuTier(), g.progress.MenuTier, g.allTrophies())
	}
	// once the save has been through the medals, the computation does not run again
	g.progress.MenuTier = 0
	g.medalLegacyInit()
	if g.progress.MenuTier != 0 {
		t.Error("the v1.0.0 computation ran twice")
	}
	// a new save with the same trophies and every one of the 28 parties won (no legacy) is bronze until the gold trophy
	q := cloneProgress(p)
	q.MedalRev = 1
	q.Stats[fmt.Sprintf("won_%d", pirateIdx)] = 1
	q.Stats[fmt.Sprintf("won_%d", alcalaIdx)] = 1      // (ALCALÁ DE HENARES, new in v1.4.0)
	q.Stats[fmt.Sprintf("won_%d", guadalajaraIdx)] = 1 // (GUADALAJARA, new in v1.4.0)
	q.Stats[fmt.Sprintf("won_%d", mazeIdx)] = 1        // (the LABERINTONTO, new in v1.9.3)
	for i := wallyIdx; i <= huntedIdx; i++ {           // (the three bonus parties of v1.9.204)
		q.Stats[fmt.Sprintf("won_%d", i)] = 1
	}
	g.progress = q
	g.medalLegacyInit()
	if g.menuTier() != tierBronze || g.allTrophies() {
		t.Errorf("new save without the gold trophy: tier %d", g.menuTier())
	}
	// the tier never goes down once reached
	g.progress.MenuTier = tierGold
	if g.menuTier() != tierGold {
		t.Error("the kept gold tier was lost")
	}
	// COMPLETADO: the 100 % stays, the new trophy is listed as "new"
	parts := []complPart{{"1 trofeo", "%d trofeos", 59, 60}}
	if a, b := g.complTitle(parts), g.complBreakdown(parts, 400); a != "100 %" || !strings.HasPrefix(b, tr("Nuevo:")) {
		t.Errorf("COMPLETADO with the kept gold: %q / %q", a, b)
	}
	g.progress.MenuTier = tierNormal
	if a, b := g.complTitle(parts), g.complBreakdown(parts, 400); a == "100 %" || !strings.HasPrefix(b, tr("Faltan:")) {
		t.Errorf("COMPLETADO without the kept gold: %q / %q", a, b)
	}
}

// The party list: the medal of every party (won / not) and the objective line of the highlighted party, in ES and EN,
// with its margins.
func TestMedalLevelSelectLayout(t *testing.T) {
	pg, pe, pu := gameLang, editorLang, uiLang
	t.Cleanup(func() { gameLang, editorLang, uiLang = pg, pe, pu })
	g := medalGame(t)
	g.progress.Unlocked = campaignN
	g.progress.Medals = map[string]int{}
	for i, k := range medalLevels() {
		if i%2 == 0 { // won and not won: both medals are drawn (gold / grey)
			g.progress.Medals[k] = medalGold
		}
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for sel := 0; sel < campaignShown(); sel++ { // sel: a row of the list (the retired parties have none)
			auditReset(g)
			g.mode, g.menuSel = ModeLevelSelect, sel
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.Draw(img)
			img.Deallocate()
			rec := textRec
			textRec = nil
			want := objGoalLine(levelDefs[campaignAtSlot(sel)].Icon) // the objective of the medal (levelobjectives.go)
			var line *textRect
			var texts []textRect
			for i, r := range rec.texts {
				if r.x >= 230 && r.s != "3:47" {
					texts = append(texts, r)
				}
				// v1.7.0: the card wraps the objective at 2x (thumbs.go): its first line starts the objective
				if line == nil && r.x >= levelCardX && strings.HasPrefix(want, r.s) && strings.Contains(r.s, ":") {
					line = &rec.texts[i]
				}
			}
			if line == nil {
				t.Fatalf("[%s] party %d: no points line %q", lang, sel, want)
			}
			if x0, _, x1, _ := line.ink(); x0 < 246 || x1 > 914 || (x1-x0) > 2*(levelColX[1]-levelColX[0])-160 {
				t.Errorf("[%s] %q leaves the panel: %.0f-%.0f", lang, line.s, x0, x1)
			}
			// every medal: 16 px inside the panel, 12 px from any text of another row or column
			for i := 0; i < campaignShown(); i++ { // i: the row
				cx := levelColX[i/levelRowsPerCol]
				y := levelRowY0 + float64(i%levelRowsPerCol)*levelRowDY
				pre := "  "
				if i == sel {
					pre = "> "
				}
				label := pre + fmt.Sprintf("%d ", i+1) + tr(levelDefs[campaignAtSlot(i)].Title)
				mx := levelMedalX(cx, g.textW(label, 1.3))
				m := [4]float64{mx, y - 1, mx + medalIconW, y - 1 + medalIconH}
				if m[2] > 930-16 {
					t.Errorf("[%s] medal of %d at x %.0f: too close to the panel edge", lang, i, m[2])
				}
				for _, r := range texts {
					x0, y0, x1, y1 := r.ink()
					sameRow := math.Abs(r.y-y) < 1 && math.Abs(r.x+r.w/2-cx) < 2
					if sameRow {
						if x1 > m[0]-6 {
							t.Errorf("[%s] medal of %d touches its name %q", lang, i, r.s)
						}
						continue
					}
					dx := math.Max(x0-m[2], m[0]-x1)
					dy := math.Max(y0-m[3], m[1]-y1)
					if dx < 12 && dy < 2 {
						t.Errorf("[%s] medal of %d is %.0f px from %q", lang, i, dx, r.s)
					}
				}
			}
		}
	}
}

// The hint plate at the start: the goal and tip first, then "Objetivo: ..." and the special line of the level (only
// when the objective is armed: not in the random mode); every line fits.
func TestMedalHintLine(t *testing.T) {
	hintRestore(t)
	pu := uiLang
	t.Cleanup(func() { uiLang = pu })
	g := medalGame(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, o := range levelObjectives {
			g.loadLevel(campaignIdx(o.key))
			g.mode = ModePlay
			g.objBegin()
			if n := len(g.lh.lines); n != 4 || g.lh.lines[2] != g.medalHintLine() || g.lh.lines[3] != objLang(o.special) {
				t.Fatalf("%s: hint %q", o.key, g.lh.lines)
			}
			for _, l := range g.lh.lines {
				if w := g.textW(l, 1); w+24 > 520 {
					t.Errorf("[%s] %q %.0f px wide", lang, l, w)
				}
			}
			if sh := g.levelHintShown(); len(sh) != 2 || sh[1] != g.lh.lines[1] {
				t.Errorf("first half shows %q", sh)
			}
			g.lh.t = lhDur*0.5 + 0.1
			if sh := g.levelHintShown(); len(sh) != 2 || sh[0] != g.medalHintLine() || sh[1] != g.lh.lines[3] {
				t.Errorf("second half shows %q", sh)
			}
			if want := math.Max(lhDur+lhObjExtra, g.lh.minDur); g.lh.dur() != want { // longer with the objective: 5 s per page of the box
				t.Errorf("plate %.1f s with the objective (min %.1f)", g.lh.dur(), g.lh.minDur)
			}
			// after objTipAfter failed tries the special line becomes the tip
			g.objTries = map[string]int{o.key: objTipAfter}
			g.loadLevel(campaignIdx(o.key))
			g.objBegin()
			if g.lh.lines[3] != objLang(o.tip) {
				t.Errorf("%s: no tip after %d tries: %q", o.key, objTipAfter, g.lh.lines)
			}
			g.objTries = nil
		}
	}
	g.loadLevel(campaignN)
	g.objBegin()
	if len(g.lh.lines) != 2 {
		t.Errorf("random roll has an objective line: %q", g.lh.lines)
	}
}

// The newspaper: the medal and "NEW MEDAL" in the head of the points table, clear of the head text, the row
// "Objetivo cumplido", ES and EN.
func TestMedalPaper(t *testing.T) {
	pu := uiLang
	t.Cleanup(func() { uiLang = pu })
	g := medalGame(t)
	g.loadLevel(campaignIdx("house"))
	g.objBegin()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, c := range []struct {
			m   int
			new bool
		}{{medalGold, true}, {medalGold, false}, {medalNone, false}} {
			g.run = runStats{done: true, medalOn: true, medal: c.m, medalNew: c.new, objMet: c.m == medalGold}
			d := paperSample(paperFacts{seed: 9}, false, false, 3)
			rows := len(d.score)
			g.paperMedal(d)
			if c.m == medalNone {
				if d.scoreTag != tr("SIN MEDALLA") || d.medal != 0 || len(d.score) != rows {
					t.Errorf("[%s] no medal: %q", lang, d.scoreTag)
				}
			} else {
				if d.medal != c.m || strings.Contains(d.scoreTag, tr("¡NUEVA MEDALLA!")) != c.new {
					t.Errorf("[%s] medal new %v: %q", lang, c.new, d.scoreTag)
				}
				if len(d.score) != rows+1 || d.score[rows][0] != tr("Objetivo cumplido") {
					t.Errorf("[%s] no objective row: %q", lang, d.score)
				}
			}
			_, lay := renderPaper(d, 0)
			var head, tag *ptext
			for i, tx := range lay.texts {
				if tx.s == d.scoreHead {
					head = &lay.texts[i]
				}
				if tx.s == d.scoreTag {
					tag = &lay.texts[i]
				}
			}
			if head == nil || tag == nil {
				t.Fatalf("[%s] head %v tag %v", lang, head, tag)
			}
			left := tag.x
			if c.m != medalNone {
				if len(lay.medals) != 1 {
					t.Fatalf("[%s] %d medals drawn", lang, len(lay.medals))
				}
				md := lay.medals[0]
				left = md.x
				if tag.x-(md.x+md.w) < 6 || md.y < head.y-4 || md.y+md.h > head.y+head.h+4 {
					t.Errorf("[%s] medal %v vs tag %+v", lang, md, *tag)
				}
			}
			if left-(head.x+head.w) < 12 {
				t.Errorf("[%s] %q is %d px from the head", lang, d.scoreTag, left-(head.x+head.w))
			}
		}
	}
	// the RETO keeps its own tag
	g.run = runStats{done: true}
	d := paperSample(paperFacts{seed: 9}, false, true, 3)
	tag := d.scoreTag
	g.paperMedal(d)
	if d.scoreTag != tag || d.medal != 0 {
		t.Error("the RETO page got a medal")
	}
}
