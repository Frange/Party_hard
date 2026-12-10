package game

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// The table: every objective belongs to a campaign level that gives a medal, once; texts <= 48 bytes in ES and EN,
// each kind with what it needs. The levels still without one are listed (they give the medal for winning).
func TestLevelObjectiveTable(t *testing.T) {
	seenKey, seenID := map[string]bool{}, map[string]bool{}
	for _, o := range levelObjectives {
		if !medalLevel(o.key) || campaignIdx(o.key) < 0 {
			t.Errorf("%s: not a campaign level with a medal", o.key)
		}
		if seenKey[o.key] || seenID[o.id] || o.id == "" {
			t.Errorf("%s / %q: repeated or empty", o.key, o.id)
		}
		seenKey[o.key], seenID[o.id] = true, true
		for what, p := range map[string][2]string{"name": o.name, "goal": o.goal, "special": o.special, "tip": o.tip, "tag": o.tag} {
			for l, s := range p {
				if len(s) > 48 {
					t.Errorf("%s %s[%d] %q: %d bytes (max 48)", o.key, what, l, s, len(s))
				}
			}
			if (p[0] == "") != (p[1] == "") {
				t.Errorf("%s %s: only one language %q", o.key, what, p)
			}
			if p[0] != "" && langDataEN[p[0]] == "" {
				t.Errorf("%s %s %q: no English entry", o.key, what, p[0])
			}
		}
		if o.goal[0] == "" || o.special[0] == "" || o.name[0] == "" {
			t.Errorf("%s: goal, special and name are needed", o.key)
		}
		switch o.kind {
		case rkCount:
			if o.need <= 0 || o.progress == nil {
				t.Errorf("%s: a count objective needs need and progress", o.key)
			}
		case rkNever:
			if o.broken == nil || o.tag[0] == "" {
				t.Errorf("%s: a never objective needs broken and tag", o.key)
			}
		case rkFast:
			if o.secs <= 0 {
				t.Errorf("%s: a clock objective needs secs", o.key)
			}
		default:
			t.Errorf("%s: kind %d not supported", o.key, o.kind)
		}
		for _, c := range o.clash {
			if _, ok := retoByID(c); !ok {
				t.Errorf("%s: clash with an unknown RETO %q", o.key, c)
			}
		}
	}
	var missing []string
	for _, k := range medalLevels() {
		if objectiveFor(k) == nil {
			missing = append(missing, k)
		}
	}
	t.Logf("%d objectives, %d levels without one yet: %v", len(levelObjectives), len(missing), missing)
	for _, l := range []string{"OBJ FALLADO", "OBJ OK", "Objetivo: %s", "Objetivo: gana la fiesta", "¡OBJETIVO CUMPLIDO!",
		"Gana la fiesta para la medalla", "OBJETIVO FALLADO", "Objetivo cumplido", "SIN MEDALLA", "MEDALLA"} {
		if langDataEN[l] == "" {
			t.Errorf("%q: no English entry", l)
		}
	}
}

// objCase: one example objective, met and failed (the template for the other levels: one row each).
type objCase struct {
	key  string
	met  func(g *Game) // makes it met during the party
	fail func(g *Game) // makes it fail (or not reach it)
	// a "never" objective fails at once (red chip); a count one just does not get there
	failsNow bool
}

var objCases = []objCase{
	{key: "house", met: func(g *Game) { g.objBump(objHid, 3) }, fail: func(g *Game) { g.objBump(objHid, 2) }},
	{key: "eiffel", met: func(g *Game) { g.run.cleanKills[0] = 5 }, fail: func(g *Game) { g.run.cleanKills[0] = 4; g.run.kills[0][kcKnife] = 30 }},
	{key: "hockey", met: func(g *Game) { g.run.kills[0][kcKnife] = 40; g.run.kills[0][kcPoison] = 3 },
		fail: func(g *Game) { g.run.kills[0][kcBlast] = 1 }, failsNow: true},
	// ---- TANDA 1 (helpers in levelobjectives_t1_test.go) ----
	{key: "beach", met: func(g *Game) { t1KillLifeguards(g, 3); g.run.kills[0][kcKnife] = 8 },
		fail: func(g *Game) { t1KillLifeguards(g, 2); g.run.kills[0][kcKnife] = 8 }, failsNow: true},
	{key: "neon", met: func(g *Game) { bankKillVIPs(g, 2) }, fail: func(g *Game) { bankKillVIPs(g, 1) }},
	{key: "ranch", met: func(g *Game) { g.run.kills[0][kcPoison] = 3 }, fail: func(g *Game) { g.run.kills[0][kcPoison] = 2; g.run.kills[0][kcKnife] = 40 }},
	{key: "alcala", met: func(g *Game) { g.objBump(objTerraceK, 3) }, fail: func(g *Game) { g.objBump(objTerraceK, 2) }},
	{key: "boat", met: func(g *Game) { g.run.seen[0] = 3 }, fail: func(g *Game) { g.run.seen[0] = 4 }, failsNow: true},
	// (v1.7.0: "funfair" left with the PARQUE DE ATRACCIONES)
	{key: "stadium", met: func(g *Game) { g.objBump(objPitchK, 5) }, fail: func(g *Game) { g.objBump(objPitchK, 3); g.objBump(objOffK, 1) }, failsNow: true},
	{key: "guadalajara", met: func(g *Game) {}, fail: func(g *Game) { t1KillDJ(g) }, failsNow: true},
	{key: "circuit", met: func(g *Game) { g.time, g.endTime = 420, 420 }, fail: func(g *Game) { g.time, g.endTime = 481, 0 }, failsNow: true},
	// ---- end of TANDA 1 ----
	// ---- TANDA 2 (the real hooks in levelobjectives_t2_test.go) ----
	{key: "snow", met: func(g *Game) { g.objBump(objBallK, 3) }, fail: func(g *Game) { g.objBump(objBallK, 2) }},
	{key: "roof", met: func(g *Game) { g.objBump(objZapK, 3) }, fail: func(g *Game) { g.objBump(objZapK, 2) }},
	{key: "highway", met: func(g *Game) { g.locatedN = objHeatMax - 1 }, fail: func(g *Game) { g.locatedN = objHeatMax }, failsNow: true},
	{key: "italy", met: func(g *Game) { g.objBump(objArenaK, 4) }, fail: func(g *Game) { g.objBump(objArenaK, 3) }},
	{key: "train", met: func(g *Game) { g.objBump(objRailK, 3) }, fail: func(g *Game) { g.objBump(objRailK, 2) }},
	{key: "cake", met: func(g *Game) { g.objBump(objDrinkK, 4) }, fail: func(g *Game) { g.objBump(objDrinkK, 3) }}, // the OKTOBERFEZT
	{key: "disco70", met: func(g *Game) { g.objBump(objDanceK, 5) }, fail: func(g *Game) { g.objBump(objDanceK, 4) }},
	{key: "pirate", met: func(g *Game) { g.objBump(objCannonK, 3) }, fail: func(g *Game) { g.objBump(objCannonK, 2) }},
	{key: "station", met: func(g *Game) { g.objBump(objZeroGK, 3) }, fail: func(g *Game) { g.objBump(objZeroGK, 2) }},
	{key: mazeIcon, met: func(g *Game) { g.maze = &mazeState{gates: []*mazeGate{{open: true}, {open: true}, {}}} }, fail: func(g *Game) { g.maze = &mazeState{gates: []*mazeGate{{open: true}, {}, {}}} }}, // the LABERINTONTO
	// ---- end of TANDA 2 ----
	// ---- ESPECIAL TORO (the real bull and gates in bullwild_test.go) ----
	{key: "bull", met: func(g *Game) { g.objBump(objBullK, 20); g.objBump(objBullFled, 25) },
		fail: func(g *Game) { g.run.kills[0][kcKnife], g.run.knifed = 1, true }, failsNow: true},
	// ---- end of ESPECIAL TORO ----
	// ---- ESPECIAL COMISARIA-CEMENTERIO (the real staff and killers in levelobjectives_sp1_test.go) ----
	{key: "festival", met: func(g *Game) { sp1KillUnits(g, 5) }, fail: func(g *Game) { sp1KillUnits(g, 4) }},
	{key: "grave", met: func(g *Game) { sp1DownKillers(g, 5) }, fail: func(g *Game) { sp1DownKillers(g, 4) }},
	// ---- end of ESPECIAL COMISARIA-CEMENTERIO ----
	// ---- ESPECIAL CASINO-SKATE (the real VIPs and pig king in levelobjectives_sp2_test.go) ----
	{key: "casino", met: func(g *Game) { sp2KillVIPs(g, 5) },
		fail: func(g *Game) { sp2KillVIPs(g, 3); g.objBump(objCasOtherK, objCasSpare+1) }, failsNow: true},
	{key: "skate", met: func(g *Game) { sp2DownTecno(g, 2) }, fail: func(g *Game) { sp2DownTecno(g, 1) }},
	// ---- end of ESPECIAL CASINO-SKATE ----
}

// Every example objective: met -> green chip, toast, medal when the party is won (once); failed -> no medal.
func TestLevelObjectiveExamples(t *testing.T) {
	t.Cleanup(func() { vipEliminated = map[string]bool{} })
	t.Cleanup(func() { vipEliminated = map[string]bool{} })
	g := medalGame(t)
	for _, c := range objCases {
		g.objTries = nil
		if objectiveFor(c.key) == nil {
			t.Fatalf("%s: no objective", c.key)
		}
		// met
		g.progress.Medals = nil
		objArm(t, g, c.key)
		if s, _ := g.objChip(); !strings.HasPrefix(s, "OBJ") || s == "OBJ OK" {
			t.Errorf("%s: chip at the start %q", c.key, s)
		}
		c.met(g)
		g.objTick()
		if objectiveFor(c.key).kind == rkCount {
			if s, _ := g.objChip(); s != "OBJ OK" {
				t.Errorf("%s: chip once met %q", c.key, s)
			}
		}
		if !g.objMet() {
			t.Errorf("%s: met but objMet false", c.key)
		}
		g.awardMedal()
		if g.medalOf(c.key) != medalGold || !g.run.medalNew {
			t.Errorf("%s: no medal with the objective met", c.key)
		}
		// failed
		g.progress.Medals = nil
		objArm(t, g, c.key)
		c.fail(g)
		g.objTick()
		if c.failsNow {
			if s, _ := g.objChip(); s != "OBJ FALLADO" || len(g.toasts) != 1 || !g.toasts[0].objFail {
				t.Errorf("%s: chip %q toasts %+v after breaking it", c.key, s, g.toasts)
			}
			c.met(g) // whatever comes later, it stays failed
			g.objTick()
		}
		if g.objMet() {
			t.Errorf("%s: failed but objMet true", c.key)
		}
		g.awardMedal()
		if g.medalOf(c.key) != medalNone || g.run.medal != medalNone || !g.run.medalOn {
			t.Errorf("%s: medal without the objective", c.key)
		}
		if g.objTries[c.key] != 1 {
			t.Errorf("%s: failed tries %d, want 1", c.key, g.objTries[c.key])
		}
		g.objTries = nil
	}
	// a level without an objective yet: the medal for winning it
	for _, k := range medalLevels() {
		if objectiveFor(k) == nil {
			g.progress.Medals = nil
			g.loadLevel(campaignIdx(k))
			g.objBegin()
			if g.obj != nil {
				t.Fatal("an objective armed for a level without one")
			}
			g.awardMedal()
			if g.medalOf(k) != medalGold {
				t.Errorf("%s (no objective yet): no medal for winning", k)
			}
			break
		}
	}
}

// A RETO that asks the same as the objective of the level is not drawn there.
func TestObjectiveRetoClash(t *testing.T) {
	g := medalGame(t)
	for _, o := range levelObjectives {
		objArm(t, g, o.key)
		for _, id := range o.clash {
			i, _ := retoByID(id)
			if g.retoFits(retoBank[i]) {
				t.Errorf("%s: RETO %s still fits", o.key, id)
			}
		}
	}
	g.obj = nil
}

// MedalRev 1 -> 2: bronze, silver or gold -> the single medal; none stays none; once; the keys never change; round
// trip through the real (signed) file in a temporary folder.
func TestObjectiveMedalMigration(t *testing.T) {
	g := medalGame(t)
	old := `{"unlocked":12,"stats":{"won_0":2,"goldmedals":1},"medals":{"house":1,"beach":2,"neon":3,"ranch":0,"disco":2},"medalRev":1,"menuTier":1,"campaignRev":6,"started":1700000000}`
	p, _, err := decodeProgress([]byte(old), true)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "progress.json")
	if err := writeProgressFile(path, p); err != nil {
		t.Fatal(err)
	}
	q, found := readProgressFile(path)
	if !found || q.MedalRev != 1 || q.Medals["beach"] != medalSilver {
		t.Fatalf("old save read as %+v", q)
	}
	g.progress = q
	g.medalLegacyInit()
	want := map[string]int{"house": medalGold, "beach": medalGold, "neon": medalGold, "disco": medalGold}
	for k, v := range want {
		if g.progress.Medals[k] != v {
			t.Errorf("%s: %d after the migration, want %d", k, g.progress.Medals[k], v)
		}
	}
	if _, ok := g.progress.Medals["ranch"]; ok || len(g.progress.Medals) != len(want) {
		t.Errorf("medals after the migration: %v", g.progress.Medals)
	}
	if g.progress.MedalRev != medalRevNow || g.progress.MenuTier != 1 || g.progress.Unlocked != 12 || g.progress.CampaignRev != 6 {
		t.Errorf("other data moved: %+v", g.progress)
	}
	if g.goldCount() != 3 || g.progress.Stats[medalStat] != 3 { // disco is retired: it never counts
		t.Errorf("goldCount %d, stat %d", g.goldCount(), g.progress.Stats[medalStat])
	}
	// saved and read back: the same, with the same keys
	if err := writeProgressFile(path, g.progress); err != nil {
		t.Fatal(err)
	}
	r, _ := readProgressFile(path)
	js, _ := json.Marshal(r)
	if r.MedalRev != medalRevNow || r.Medals["house"] != medalGold || !strings.Contains(string(js), `"medals"`) || !strings.Contains(string(js), `"medalRev":2`) {
		t.Errorf("round trip: %s", js)
	}
	// only once: a medal set to another value later is not touched again by the migration
	g.progress = r
	g.progress.Medals["house"] = 7
	g.medalLegacyInit()
	if g.progress.Medals["house"] != 7 {
		t.Error("the migration ran twice")
	}
	// a save without medals: nothing appears
	g.progress = Progress{Unlocked: 3, MedalRev: 1}
	g.medalLegacyInit()
	if len(g.progress.Medals) != 0 || g.progress.MedalRev != medalRevNow {
		t.Errorf("no medals: %+v", g.progress)
	}
	// each old value alone
	for v := 0; v <= 3; v++ {
		g.progress = Progress{Unlocked: 3, MedalRev: 1, Medals: map[string]int{"house": v}}
		g.medalLegacyInit()
		if got := g.medalOf("house"); (v > 0) != (got == medalGold) {
			t.Errorf("old medal %d -> %d", v, got)
		}
	}
}

// The HUD chips: the objective chip next to the RETO one (and the chain), in every state, ES and EN, 1P and 2P:
// every chip inside the panel (hudPad), no two texts touching, rows that do not fit wrap under the TIME row.
func TestObjectiveHudChipsNoOverlap(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		g := hudPlay(t, two)
		t.Cleanup(func() { g.rt, g.obj, g.run = nil, nil, runStats{} })
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for _, o := range levelObjectives {
				objArm(t, g, o.key)
				for _, ost := range []int{rsActive, rsSafe, rsFailed} {
					for _, rst := range []int{-1, rsActive, rsSafe, rsFailed} {
						for _, chain := range []int{0, 12} {
							g.obj.state = ost
							g.rt = nil
							if rst >= 0 {
								i, _ := retoByID("cadena")
								g.rt = &retoRun{idx: i, state: rst}
							}
							g.run.chainN[0], g.run.chainLast[0] = chain, g.time
							rec := hudRecord(g)
							chips := g.hudChips()
							want := 1 + boolI(rst >= 0) + boolI(chain > 0)
							if len(chips) != want {
								t.Fatalf("%d chips, want %d", len(chips), want)
							}
							for _, f := range auditCheck("hud", rec, false, nil, nil) { // the same check as TestHUDLayoutNoOverlap
								t.Errorf("[%s 2P=%v] %s", lang, two, f.msg)
							}
							ph := g.hud.bottom - 3 - hudY
							for _, tx := range rec.texts {
								if tx.x < hudX+hudPad-1 || tx.x+tx.w > hudX+hudW-hudPad+1 || tx.y+tx.h-3*tx.scale > hudY+ph {
									t.Errorf("[%s 2P=%v] %q [%.0f,%.0f %.0fx%.0f] leaves the panel (height %.0f)", lang, two, tx.s, tx.x, tx.y, tx.w, tx.h, ph)
								}
							}
						}
					}
				}
			}
		}
		g.rt, g.obj = nil, nil
		g.run = runStats{}
	}
}

// v1.8.0 (objectives more reachable): the casino lets 3 stray kills pass before the five VIPs and fails on the 4th.
func TestObjectiveCasinoSpareKills(t *testing.T) {
	g := medalGame(t)
	objArm(t, g, "casino")
	g.objBump(objCasOtherK, objCasSpare)
	if g.objBroken() {
		t.Fatalf("casino: %d stray kills must be allowed", objCasSpare)
	}
	g.objBump(objCasOtherK, 1)
	if !g.objBroken() {
		t.Fatalf("casino: %d stray kills must fail it", objCasSpare+1)
	}
}

// v1.8.0: the needs are the softened ones (a guard against raising them by accident). Every count objective stays
// reachable: well under the guest cap (70) and, for the counters of kills, never above 8.
func TestObjectiveSoftenedNeeds(t *testing.T) {
	want := map[string]int{"house": 3, "eiffel": 5, "ranch": 3, "alcala": 3, "stadium": 5, "snow": 3, "roof": 3,
		"italy": 4, "train": 3, "cake": 4, "disco70": 5, "pirate": 3, "station": 3, "neon": 2}
	for k, n := range want {
		o := objectiveFor(k)
		if o == nil || o.need != n {
			t.Errorf("%s: need %v, want %d", k, o, n)
		}
	}
	if objFastSecs != 8*60 || objLifeIn != 8 || objDJLastN != 2 || objCasSpare != 3 {
		t.Error("circuit / beach / guadalajara / casino constants changed")
	}
	for _, o := range levelObjectives {
		if o.kind == rkCount && o.need > 5 {
			t.Errorf("%s: need %d is above 5", o.key, o.need)
		}
	}
}
