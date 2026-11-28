package game

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- the 30 opening titles (title_variants.go, titlepick.go) -------------------------------------------------------

func titleTestGame(t *testing.T, two bool) *Game {
	t.Helper()
	snapshotGlobals(t)
	g := layerGame(t, two)
	if g.snd == nil {
		g.snd = newSounds(true)
	}
	progressFrozen = true
	debugSnap = nil
	g.progress.Stats = map[string]int{"played": 2, "seen_intro": 1}
	return g
}

// all 30 draw without a panic along the whole timeline, in one and in two players, in both languages
func TestIntroTitlesAllDraw(t *testing.T) {
	snapshotLang(t)
	if titleVariantN != 30 || len(titleVars) != 30 {
		t.Fatalf("%d titles, 30 were asked for", len(titleVars))
	}
	img := ebiten.NewImage(screenW, screenH)
	for _, two := range []bool{false, true} {
		g := titleTestGame(t, two)
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for v := 1; v <= titleVariantN; v++ {
				g.startTitleVar(v, ModeMenu)
				frames := 0
				for g.mode == ModeTitle && frames < 60*12 {
					g.updateTitle()
					if g.title != nil && (frames%20 == 0 || frames < 130 && frames%7 == 0) {
						g.drawTitle(img)
					}
					frames++
				}
				if g.mode != ModeMenu || g.title != nil {
					t.Errorf("title %d did not end by itself (mode %v)", v, g.mode)
				}
				if sec := float64(frames) / 60; math.Abs(sec-titleDuration) > 0.1 {
					t.Errorf("title %d lasts %.2f s, the original lasts %.2f", v, sec, titleDuration)
				}
			}
		}
	}
}

// same length as the one of always (4-9 s), skippable the same way (Enter / Esc / click: a short fade)
func TestIntroTitlesSkippable(t *testing.T) {
	g := titleTestGame(t, false)
	for v := 1; v <= titleVariantN; v++ {
		g.startTitleVar(v, ModeMenu)
		runTitle(g, 0.4)
		g.skipTitle()
		runTitle(g, tiSkipFade+0.1)
		if g.mode != ModeMenu {
			t.Errorf("title %d: skipping did not lead to the menu (mode %v)", v, g.mode)
		}
	}
	if titleDuration < 4 || titleDuration > 9 {
		t.Fatalf("duration %.1f", titleDuration)
	}
}

// the variants keep the logo: both words are lit at the end of the entrance in every one (even with the neon ones)
func TestIntroTitlesLogoVisible(t *testing.T) {
	for v := 1; v <= titleVariantN; v++ {
		vr := titleVarOf(v)
		for _, tt := range []float64{tiSlam + 0.8, tiSub + 1, tiEnd - 0.3} {
			if _, _, on := titlePartyAt(vr.party, tt, 480); !on {
				t.Errorf("title %d: PARTY is dark at %.2f s", v, tt)
			}
			x, y, on := titleRockAt(vr.rock, tt, 480)
			if !on || x != 480 || y > titleY || y < titleY-17 {
				t.Errorf("title %d: ROCK! at %.2f s is at %.0f,%.0f lit=%v", v, tt, x, y, on)
			}
		}
		if x, y, _ := titlePartyAt(vr.party, tiParty+0.6, 480); x != 480 || y != titleY-66 {
			t.Errorf("title %d: PARTY does not end in its place (%.0f,%.0f)", v, x, y)
		}
	}
}

// the one of always is number 1, drawn as before
func TestIntroTitleOneIsTheOriginal(t *testing.T) {
	v := titleVarOf(1)
	if v.bg != nil || v.fg != nil || v.pal != nil || v.party != entLeft || v.rock != entTop {
		t.Fatal("title 1 must be the original one")
	}
	if x, _, _ := titlePartyAt(entLeft, tiParty, 480); x != -200 {
		t.Fatalf("PARTY starts at %.0f", x)
	}
}

// the digits of the countdown (the only text of the titles besides the ones of always) are drawn at a whole scale, on whole
// pixels; the words of the title are the same strings as ever and no other title writes a word of its own
func TestTextCrispTitles(t *testing.T) {
	snapshotLang(t)
	img := ebiten.NewImage(screenW, screenH)
	g := titleTestGame(t, false)
	known := map[string]bool{"PARTY": true, "ROCK!": true, "FIESTA NOCTURNA": true, "tributo a Party Hard": true, "NIGHT PARTY": true, "tribute to Party Hard": true}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for v := 1; v <= titleVariantN; v++ {
			g.startTitleVar(v, ModeMenu)
			textRec = &textRecorder{}
			for f := 0; f < 60*8 && g.mode == ModeTitle; f++ {
				g.updateTitle()
				if f%5 == 0 && g.title != nil {
					g.drawTitle(img)
				}
			}
			rec := textRec
			textRec = nil
			for _, r := range rec.texts {
				if r.scale != math.Trunc(r.scale) {
					t.Errorf("[%s] title %d: %q at scale %v (not whole)", lang, v, r.s, r.scale)
				}
				if r.x != math.Round(r.x) || r.y != math.Round(r.y) {
					t.Errorf("[%s] title %d: %q at %v,%v (not whole pixels)", lang, v, r.s, r.x, r.y)
				}
				isDigit := r.s == "3" || r.s == "2" || r.s == "1"
				if isDigit && v != 7 {
					t.Errorf("title %d writes the digit %q", v, r.s)
				}
				if !isDigit && !known[r.s] && len([]rune(r.s)) > 1 {
					t.Errorf("[%s] title %d writes %q (a new text needs ES/EN in the text files)", lang, v, r.s)
				}
			}
		}
	}
}

// ---- the choice -------------------------------------------------------------------------------------------------------

// never the last one, from every last (0 and nonsense: any), with many seeds; and every title does come up
func TestIntroTitlePickNeverRepeats(t *testing.T) {
	seen := map[int]bool{}
	for seed := int64(1); seed <= 40; seed++ {
		rng := rand.New(rand.NewSource(seed))
		last := 0
		for i := 0; i < 400; i++ {
			v := pickTitleVariant(last, rng.Intn)
			if v < 1 || v > titleVariantN {
				t.Fatalf("seed %d: title %d out of range", seed, v)
			}
			if v == last {
				t.Fatalf("seed %d: title %d twice in a row", seed, v)
			}
			seen[v] = true
			last = v
		}
	}
	if len(seen) != titleVariantN {
		t.Errorf("only %d of %d titles ever came up", len(seen), titleVariantN)
	}
	for _, bad := range []int{-3, 0, 31, 99} {
		if v := pickTitleVariant(bad, func(n int) int { return n - 1 }); v < 1 || v > titleVariantN {
			t.Errorf("last %d: got %d", bad, v)
		}
	}
	// the extreme dice: the first and the last result never give `last`
	for last := 1; last <= titleVariantN; last++ {
		for _, d := range []func(int) int{func(int) int { return 0 }, func(n int) int { return n - 1 }} {
			if v := pickTitleVariant(last, d); v == last || v < 1 || v > titleVariantN {
				t.Errorf("last %d with an extreme die: %d", last, v)
			}
		}
	}
}

func titleFileGlobals(t *testing.T) string {
	t.Helper()
	oF, oR, oP, oFr := titleFileOverride, titleRand, progressFrozen, titleForce
	t.Cleanup(func() { titleFileOverride, titleRand, progressFrozen, titleForce = oF, oR, oP, oFr })
	titleForce, progressFrozen = 0, false
	titleFileOverride = filepath.Join(t.TempDir(), lastTitleFile)
	return titleFileOverride
}

// the number of the last one is kept in its own file; the next start is a different one, run after run
func TestIntroTitleLastIsSavedAndAvoided(t *testing.T) {
	p := titleFileGlobals(t)
	titleRand = rand.New(rand.NewSource(7)).Intn
	last := 0
	for i := 0; i < 200; i++ {
		v := chooseTitleVariant()
		if v == last {
			t.Fatalf("run %d: title %d again", i, v)
		}
		if got := loadLastTitle(); got != v {
			t.Fatalf("run %d: saved %d, chose %d", i, got, v)
		}
		last = v
	}
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), `"last"`) || len(b) > 40 {
		t.Fatalf("the file must hold only the index: %q %v", b, err)
	}
}

// no file, a broken file, a file of nonsense, an unwritable place: still a random title, no error, no panic
func TestIntroTitlePickWithoutFile(t *testing.T) {
	p := titleFileGlobals(t)
	titleRand = rand.New(rand.NewSource(3)).Intn
	if v := chooseTitleVariant(); v < 1 || v > titleVariantN { // the file did not exist
		t.Fatalf("no file: %d", v)
	}
	for _, body := range []string{"", "{", "[1,2]", `{"last": 99}`, `{"last": -1}`, `{"last": "x"}`, "\x00\x01"} {
		os.WriteFile(p, []byte(body), 0o644)
		if got := loadLastTitle(); got != 0 {
			t.Errorf("%q read as %d", body, got)
		}
		if v := chooseTitleVariant(); v < 1 || v > titleVariantN {
			t.Errorf("%q: %d", body, v)
		}
	}
	titleFileOverride = filepath.Join(t.TempDir(), "nope", "dir", lastTitleFile) // the folder does not exist: the save fails quietly
	if v := chooseTitleVariant(); v < 1 || v > titleVariantN {
		t.Fatalf("unwritable: %d", v)
	}
	titleFileOverride = ""
	if lastTitlePath() != "" {
		t.Error("a test without its own file must not point at the real assets/last_title.json")
	}
	if v := chooseTitleVariant(); v < 1 || v > titleVariantN {
		t.Fatalf("no place at all: %d", v)
	}
}

// -titlevar N forces that one and nothing is read or written; a frozen progress (a capture, DEBUG) never writes the file
func TestIntroTitleForcedAndFrozenDoNotSave(t *testing.T) {
	p := titleFileGlobals(t)
	titleForce = 9
	if v := chooseTitleVariant(); v != 9 {
		t.Fatalf("forced 9, got %d", v)
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("a forced title must not write the file")
	}
	titleForce, progressFrozen = 0, true
	titleRand = rand.New(rand.NewSource(1)).Intn
	chooseTitleVariant()
	if _, err := os.Stat(p); err == nil {
		t.Fatal("a frozen progress must not write the file")
	}
}

// startTitle (the real start of the program) uses the choice
func TestIntroTitleStartUsesTheChoice(t *testing.T) {
	g := titleTestGame(t, false)
	titleFileGlobals(t)
	titleRand = rand.New(rand.NewSource(11)).Intn
	last := 0
	for i := 0; i < 30; i++ {
		g.startTitle()
		if g.title == nil || g.title.v < 1 || g.title.v > titleVariantN || g.title.v == last {
			t.Fatalf("start %d: title %v after %d", i, g.title, last)
		}
		last = g.title.v
	}
	titleForce = 4
	g.startTitle()
	if g.title.v != 4 {
		t.Fatalf("forced 4, got %d", g.title.v)
	}
}

// ---- the file stays out of the packages ----------------------------------------------------------------------------------

func TestIntroTitleFileNotInZips(t *testing.T) {
	sh, err := os.ReadFile("scripts/build.sh")
	if err != nil {
		t.Skip("no build.sh")
	}
	n := 0
	for _, ln := range strings.Split(string(sh), "\n") {
		if strings.Contains(ln, "settings.json*") { // every line that keeps the personal data out
			n++
			if !strings.Contains(ln, lastTitleFile+"*") {
				t.Errorf("build.sh: this line excludes settings.json but not %s: %s", lastTitleFile, strings.TrimSpace(ln))
			}
		}
	}
	if n < 2 {
		t.Errorf("build.sh: %d exclusion lines of personal data were expected (rm and find)", n)
	}
	if mp, err := os.ReadFile("tools/mkpatch/manifest.go"); err == nil && !strings.Contains(string(mp), lastTitleFile) {
		t.Error("the manifest tool would put the file in a patch")
	}
}

// ---- DEBUG > TÍTULOS ---------------------------------------------------------------------------------------------------------

func TestIntroTitleDebugPage(t *testing.T) {
	snapshotLang(t)
	g := titleTestGame(t, false)
	if debugPageNames[dbgPgTitle] != "TÍTULOS" || langDataEN["TÍTULOS"] == "" {
		t.Fatal("the page TÍTULOS has no name or no English text")
	}
	rows := g.titleDebugRows()
	if len(rows) != 2 {
		t.Fatalf("%d rows", len(rows))
	}
	for _, r := range rows {
		if r.page != dbgPgTitle || langDataEN[r.label] == "" {
			t.Errorf("row %q: page %d, EN %q", r.label, r.page, langDataEN[r.label])
		}
	}
	for v := 1; v <= titleVariantN; v++ { // every title has a name in both languages that fits the value column
		vr := titleVarOf(v)
		if vr.es == "" || vr.en == "" || langDataEN[vr.es] == "" {
			t.Errorf("title %d has no names", v)
		}
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			titleDebugSel = v
			if val := rows[0].val(); g.textW(val, 1.3) > 114 {
				t.Errorf("[%s] %q is %.0f px wide (the column has 114)", lang, val, g.textW(val, 1.3))
			}
		}
	}
	titleDebugSel = 1
	// Enter plays the chosen one, from DEBUG, saving nothing; the end goes back to DEBUG
	last := titleFileGlobals(t)
	step := debugSteps[rows[0].label]
	step(+1)
	if titleDebugSel != 2 {
		t.Fatalf("► gave %d", titleDebugSel)
	}
	step(-1)
	step(-1)
	if titleDebugSel != titleVariantN {
		t.Fatalf("◄ from 1 must wrap to %d, got %d", titleVariantN, titleDebugSel)
	}
	titleDebugSel = 6
	rows[0].act()
	if g.mode != ModeTitle || g.title == nil || g.title.v != 6 || g.title.back != ModeDebug {
		t.Fatalf("the row did not start title 6 (mode %v)", g.mode)
	}
	if !progressFrozen {
		t.Error("the DEBUG session must freeze the progress")
	}
	g.skipTitle()
	runTitle(g, 1)
	if g.mode != ModeDebug || g.title != nil {
		t.Fatalf("the preview must go back to DEBUG (mode %v)", g.mode)
	}
	rows[1].act()
	if g.mode != ModeTitle || g.title.v == 6 {
		t.Fatalf("the random row: mode %v", g.mode)
	}
	if _, err := os.Stat(last); err == nil {
		t.Error("a preview must not write the file of the last title")
	}
	g.debugEnd()
	g.mode, g.title = ModeMenu, nil
	titleDebugSel = 1
}
