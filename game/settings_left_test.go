package game

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// leftGame: the shared headless game on the settings screen, with the volumes, the blood switches and the settings file
// of the test put back when it ends. Nothing is written outside the temp dir.
func leftGame(t *testing.T) *Game {
	t.Helper()
	g := auditGame(t)
	snapshotGlobals(t)
	mv, sv, bp, ab, ov, nav, tab := musicVolPct, sfxVolPct, bloodPref, ambientBloodPref, settingsFileOverride, settingsBloodNav, settingsTab
	demo, mode, sel := g.ambBlood.demo, g.mode, g.setSel
	t.Cleanup(func() {
		musicVolPct, sfxVolPct, ambientBloodPref, settingsFileOverride, settingsBloodNav, settingsTab = mv, sv, ab, ov, nav, tab
		bloodPrefSet(bp)
		g.ambBlood.demo, g.mode, g.setSel = demo, mode, sel
		auditReset(g)
		textRec = nil
	})
	auditReset(g)
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	musicVolPct, sfxVolPct, ambientBloodPref, settingsTab = 100, 100, true, 0
	bloodPrefSet(true)
	g.ambBlood.demo = -1 // the ambient blood locked, as in a new game
	g.mode, g.setSel = ModeSettings, setRowLang
	return g
}

// leftTexts draws the settings screen and returns the texts drawn inside the left column (x < 230).
func leftTexts(t *testing.T, g *Game) []textRect {
	t.Helper()
	g.mode = ModeSettings
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.Draw(img)
	img.Deallocate()
	var out []textRect
	for _, r := range textRec.texts {
		if r.x < 230 && r.y >= setLangY && r.kind != "gradText" {
			out = append(out, r)
		}
	}
	textRec = nil
	return out
}

// The three boxes: 16 px between them, 16 px over the plant, clear of the ATRÁS button, the logo and the panel, whole
// pixels; with the ambient blood locked (taller box) and unlocked.
func TestSettingsLeftBoxesGeometry(t *testing.T) {
	if setSoundY-(setLangY+setLangH) != 16 || setGoreY-(setSoundY+setSoundH) != 16 {
		t.Errorf("the boxes are %.0f and %.0f px apart, want 16", setSoundY-(setLangY+setLangH), setGoreY-(setSoundY+setSoundH))
	}
	for _, locked := range []bool{true, false} {
		bottom := setGoreY + setGoreH(locked)
		if bottom > setLeftBottom || decPlant.y-bottom < 16 {
			t.Errorf("locked=%v: the SANGRE box ends at %.0f, %.0f px over the plant (%.0f): want 16", locked, bottom, decPlant.y-bottom, decPlant.y)
		}
		if backBtnY-bottom < 16 {
			t.Errorf("locked=%v: the SANGRE box is %.0f px from the ATRÁS button", locked, backBtnY-bottom)
		}
		for _, r := range setLeftRows { // every row inside its box with the padding under the last one
			_, y, _, h := setLeftRowRect(r, locked)
			top, end := setSoundY, setSoundY+setSoundH
			if r == setRowGore || r == setRowBlood {
				top, end = setGoreY, bottom
			}
			if y < top+setLeftPad+setLeftTitleH || y+h > end-setLeftPad {
				t.Errorf("locked=%v: row %d (%.0f..%.0f) leaves its box (%.0f..%.0f) or its title", locked, r, y, y+h, top, end)
			}
			if y != math.Round(y) || h != math.Round(h) {
				t.Errorf("row %d at a fractional position", r)
			}
		}
	}
	if setLeftX < 16 || setLeftX+setLeftW > 230-12 {
		t.Errorf("the left column (%.0f..%.0f) is too close to the screen edge or the panel", setLeftX, setLeftX+setLeftW)
	}
	// the rows of one box follow each other without a gap or an overlap
	_, y1, _, h1 := setLeftRowRect(setRowMusic, true)
	_, y2, _, _ := setLeftRowRect(setRowSfx, true)
	_, y3, _, h3 := setLeftRowRect(setRowGore, true)
	_, y4, _, _ := setLeftRowRect(setRowBlood, true)
	if y1+h1 != y2 || y3+h3 != y4 {
		t.Errorf("rows: %.0f+%.0f / %.0f and %.0f+%.0f / %.0f", y1, h1, y2, y3, h3, y4)
	}
	// the mouse finds each row and nothing between the boxes
	for _, r := range setLeftRows {
		x, y, w, h := setLeftRowRect(r, false)
		if got := setLeftRowAt(x+w/2, y+h/2, false); got != r {
			t.Errorf("the mouse over row %d finds %d", r, got)
		}
	}
	if setLeftRowAt(setLeftX+20, setSoundY+setSoundH+8, false) != -1 || setLeftRowAt(setLeftX+20, setLangY+10, false) != -1 || setLeftRowAt(setLeftX+setLeftW+4, setSoundY+30, false) != -1 {
		t.Error("the mouse finds a row outside the rows")
	}
}

// Every text of the two boxes is inside its box with 6 px of paper, the label and the value of a row do not touch, in
// Spanish and English, locked and unlocked, with the widest values; nothing is drawn under the boxes (the plant).
func TestSettingsLeftTextsFit(t *testing.T) {
	snapshotLang(t)
	g := leftGame(t)
	for _, lang := range []string{"es", "en"} {
		gameLang, uiLang = lang, lang
		for _, c := range []struct {
			name         string
			demo, vol    int
			blood, ambOn bool
		}{{"locked", -1, 100, true, true}, {"unlocked", 1, 100, true, true}, {"unlocked quiet", 1, 0, true, false}, {"no blood", 1, 50, false, true}, {"no blood locked", -1, 100, false, true}} {
			g.ambBlood.demo, musicVolPct, sfxVolPct, ambientBloodPref = c.demo, c.vol, c.vol, c.ambOn
			bloodPrefSet(c.blood)
			locked := g.setLeftAmbLocked()
			texts := leftTexts(t, g)
			find := func(es string) (textRect, bool) {
				for _, r := range texts {
					if r.s == tr(es) {
						return r, true
					}
				}
				return textRect{}, false
			}
			type box struct{ y, h float64 }
			sound, gore := box{setSoundY, setSoundH}, box{setGoreY, setGoreH(locked)}
			inside := func(what string, r textRect, b box) {
				if r.x < setLeftX+6 || r.x+r.w > setLeftX+setLeftW-6 || r.y < b.y+6 || r.y+r.h > b.y+b.h-4 {
					t.Errorf("%s %s: %s %q (%.0f,%.0f %.0fx%.0f) is not inside its box (y %.0f..%.0f) with its padding", lang, c.name, what, r.s, r.x, r.y, r.w, r.h, b.y, b.y+b.h)
				}
				if r.x != math.Round(r.x) || r.y != math.Round(r.y) || r.scale != 1 {
					t.Errorf("%s %s: %q at a fractional position or scale (%v, %v, x%v)", lang, c.name, r.s, r.x, r.y, r.scale)
				}
			}
			for _, tt := range []struct {
				s string
				b box
			}{{setLeftSoundTitle, sound}, {setLeftGoreTitle, gore}} {
				r, ok := find(tt.s)
				if !ok {
					t.Fatalf("%s %s: the title %q is not drawn", lang, c.name, tt.s)
				}
				inside("title", r, tt.b)
				if math.Abs((r.x+r.w/2)-(setLeftX+setLeftW/2)) > 1 {
					t.Errorf("%s %s: the title %q is not centred", lang, c.name, r.s)
				}
			}
			for _, row := range setLeftRows {
				if row == setRowBlood && locked {
					continue
				}
				b := sound
				if row == setRowGore || row == setRowBlood {
					b = gore
				}
				lab, ok := find(setLeftLabels[row])
				if !ok {
					t.Fatalf("%s %s: the label %q is not drawn", lang, c.name, setLeftLabels[row])
				}
				inside("label", lab, b)
				_, ry, _, rh := setLeftRowRect(row, locked)
				var val textRect
				n := 0
				for _, r := range texts {
					if r.s == tr(g.setLeftValue(row)) && r.y >= ry && r.y < ry+rh {
						val = r
						n++
					}
				}
				if n != 1 {
					t.Fatalf("%s %s: the value %q of row %d drawn %d times in its row", lang, c.name, g.setLeftValue(row), row, n)
				}
				inside("value", val, b)
				if lab.y < ry || lab.y+lab.h > ry+rh || val.y != lab.y {
					t.Errorf("%s %s: row %d: label y %.0f, value y %.0f, row %.0f..%.0f", lang, c.name, row, lab.y, val.y, ry, ry+rh)
				}
				if val.x-(lab.x+lab.w) < 8 {
					t.Errorf("%s %s: %q and %q are %.0f px apart", lang, c.name, lab.s, val.s, val.x-(lab.x+lab.w))
				}
				if math.Abs(val.x+val.w-setLeftValueR) > 1 {
					t.Errorf("%s %s: the value %q does not end at the value column", lang, c.name, val.s)
				}
			}
			if locked { // the hint: two lines at most, inside, clear of the padlock
				lines, _ := g.setLeftHintLines()
				if len(lines) == 0 || len(lines) > 2 {
					t.Fatalf("%s: the hint takes %d lines: %q", lang, len(lines), lines)
				}
				for _, l := range lines {
					r, ok := find(l)
					if !ok {
						t.Fatalf("%s %s: the hint line %q is not drawn", lang, c.name, l)
					}
					inside("hint", r, gore)
					if r.x < setLeftLabelX+9+4 {
						t.Errorf("%s: the hint line %q touches the padlock (x %.0f)", lang, l, r.x)
					}
				}
				if _, ok := find(setLeftLabels[setRowBlood]); ok {
					t.Errorf("%s %s: the locked row also draws its label", lang, c.name)
				}
			}
			// no two texts of the column overlap, and none is under the boxes
			for i, a := range texts {
				if a.y+a.h > setGoreY+setGoreH(locked) && a.y < backBtnY {
					t.Errorf("%s %s: %q is drawn under the boxes (y %.0f)", lang, c.name, a.s, a.y)
				}
				for _, b := range texts[i+1:] {
					if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
						t.Errorf("%s %s: %q and %q overlap", lang, c.name, a.s, b.s)
					}
				}
			}
		}
	}
	for _, k := range []string{setLeftSoundTitle, setLeftGoreTitle, "Música", "Efectos", "Mostrar sangre", "Sangre ambiental", setLeftLockHint, "◄ SÍ ►", "◄ NO ►"} {
		if en, ok := langDataEN[k]; !ok || en == "" {
			t.Errorf("no English for %q", k)
		}
	}
	uiLang = "en"
	if volText(70) != "70%" {
		t.Errorf("English volume: %q", volText(70))
	}
	uiLang = "es"
	if volText(70) != "70 %" {
		t.Errorf("Spanish volume: %q", volText(70))
	}
}

// ↑↓ walk language -> música -> efectos -> sangre -> (ambient blood when it can be changed) -> tabs; ←→ and the
// confirm button change the values within their limits; the ambient row is off the path while locked or without blood.
func TestSettingsLeftNavigationAndValues(t *testing.T) {
	g := leftGame(t)
	walk := func() []int {
		var out []int
		r := setRowLang
		for i := 0; i < 8; i++ {
			r = settingsRowAt(r, 1)
			out = append(out, r)
			if r == 0 { // the first row of the tab shown (the tabs are not a stop of the arrows)
				break
			}
		}
		return out
	}
	if err := g.Update(); err != nil { // locked
		t.Fatal(err)
	}
	if got := fmt.Sprint(walk()); got != fmt.Sprint([]int{setRowMusic, setRowSfx, setRowGore, 0}) {
		t.Errorf("locked: ↓ from the language goes %v", got)
	}
	if settingsRowAt(0, -1) != setRowGore || settingsRowAt(setRowMusic, -1) != setRowLang {
		t.Error("locked: ↑ does not walk the same rows backwards")
	}
	g.ambBlood.demo = 1 // unlocked
	g.Update()
	if got := fmt.Sprint(walk()); got != fmt.Sprint([]int{setRowMusic, setRowSfx, setRowGore, setRowBlood, 0}) {
		t.Errorf("unlocked: ↓ from the language goes %v", got)
	}
	// the general switch off: the ambient row leaves the path and the selection that was on it moves to the switch
	g.setSel = setRowBlood
	g.setLeftChange(setRowGore, 0)
	if bloodPref || bloodOn() {
		t.Fatal("the switch did not turn the blood off")
	}
	g.Update()
	if settingsBloodNav || g.setSel != setRowGore || fmt.Sprint(walk()) != fmt.Sprint([]int{setRowMusic, setRowSfx, setRowGore, 0}) {
		t.Errorf("blood off: nav %v sel %d walk %v", settingsBloodNav, g.setSel, walk())
	}
	amb := ambientBloodPref
	g.setLeftChange(setRowBlood, 1)
	g.bloodToggle()
	if ambientBloodPref != amb {
		t.Error("the ambient blood changed while the general switch is off")
	}
	if v := g.setLeftValue(setRowBlood); v != "◄ NO ►" {
		t.Errorf("blood off: the ambient row reads %q", v)
	}
	g.setLeftChange(setRowGore, 1)
	if !bloodPref {
		t.Fatal("→ did not turn the blood on again")
	}
	if v := g.setLeftValue(setRowBlood); v != "◄ SÍ ►" {
		t.Errorf("blood on again: the ambient row reads %q (its own setting was kept: %v)", v, ambientBloodPref)
	}
	g.setLeftChange(setRowBlood, -1)
	if ambientBloodPref == amb {
		t.Error("← did not flip the ambient blood")
	}
	// the volumes: steps of 10, stop at 0 and 100 with ←→, the confirm button goes round
	for _, c := range []struct {
		row int
		v   *int
	}{{setRowMusic, &musicVolPct}, {setRowSfx, &sfxVolPct}} {
		*c.v = 100
		g.setLeftChange(c.row, 1)
		if *c.v != 100 {
			t.Errorf("row %d: → past 100 gives %d", c.row, *c.v)
		}
		for want := 90; want >= 0; want -= 10 {
			g.setLeftChange(c.row, -1)
			if *c.v != want {
				t.Fatalf("row %d: ← gives %d, want %d", c.row, *c.v, want)
			}
		}
		g.setLeftChange(c.row, -1)
		if *c.v != 0 {
			t.Errorf("row %d: ← past 0 gives %d", c.row, *c.v)
		}
		g.setLeftChange(c.row, 0)
		if *c.v != 10 {
			t.Errorf("row %d: confirm from 0 gives %d", c.row, *c.v)
		}
		*c.v = 100
		g.setLeftChange(c.row, 0)
		if *c.v != 0 {
			t.Errorf("row %d: confirm from 100 gives %d, want 0", c.row, *c.v)
		}
		*c.v = 50
		x, _, _, _ := setLeftRowRect(c.row, false)
		vw := g.textW(g.setLeftValue(c.row), 1)
		g.setLeftClick(c.row, setLeftValueR-vw+2) // the left arrow
		if *c.v != 40 {
			t.Errorf("row %d: a click on ◄ gives %d, want 40", c.row, *c.v)
		}
		g.setLeftClick(c.row, setLeftValueR-2) // the right arrow
		g.setLeftClick(c.row, setLeftValueR-2)
		if *c.v != 60 {
			t.Errorf("row %d: two clicks on ► give %d, want 60", c.row, *c.v)
		}
		g.setLeftClick(c.row, x+12) // on the label: a step up
		if *c.v != 70 {
			t.Errorf("row %d: a click on the label gives %d, want 70", c.row, *c.v)
		}
	}
	// the rows belong to no tab and are not key rows
	for _, r := range setLeftRows {
		if rowTab(r) != -1 || isBindRow(r) || !isLeftRow(r) {
			t.Errorf("row %d: tab %d bind %v", r, rowTab(r), isBindRow(r))
		}
	}
	if isLeftRow(setRowLang) || isLeftRow(setRowTabs) || isLeftRow(0) || isLeftRow(setRowP2) {
		t.Error("a row of the panel passes for a row of the left boxes")
	}
}

// settings.json: a file without the new entries means full volume and blood (as the game always was); the values are
// saved at once, read back, and a broken value is made valid; the other entries of the file are kept.
func TestSettingsLeftSaveAndOldFiles(t *testing.T) {
	g := leftGame(t)
	ob, ob2, otp, od, seen := binds, binds2, twoPlayerMode, devPref, bloodNoticeSeen
	t.Cleanup(func() { binds, binds2, twoPlayerMode, devPref, bloodNoticeSeen = ob, ob2, otp, od, seen })
	path := settingsFileOverride
	old := `{"players":{"two":false,"dev1":-2,"dev2":-2},"controls_rev":1,"ambient_blood":false,"mine":"kept"}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	musicVolPct, sfxVolPct = 30, 40
	bloodPrefSet(false)
	loadPlayerSettings()
	if musicVolPct != 100 || sfxVolPct != 100 || !bloodPref || ambientBloodPref {
		t.Fatalf("an old file: music %d sfx %d blood %v ambient %v, want 100 100 true false", musicVolPct, sfxVolPct, bloodPref, ambientBloodPref)
	}
	g.setLeftChange(setRowMusic, -1)
	g.setLeftChange(setRowMusic, -1)
	g.setLeftChange(setRowSfx, -1)
	g.setLeftChange(setRowGore, 0)
	var raw map[string]json.RawMessage
	data, _ := os.ReadFile(path)
	if json.Unmarshal(data, &raw) != nil || string(raw["music_volume"]) != "80" || string(raw["sfx_volume"]) != "90" || string(raw["blood"]) != "false" {
		t.Fatalf("not saved at once: %s", data)
	}
	if string(raw["mine"]) != `"kept"` || string(raw["ambient_blood"]) != "false" || !strings.Contains(string(data), "players") {
		t.Errorf("the other entries were lost: %s", data)
	}
	musicVolPct, sfxVolPct = 100, 100
	bloodPrefSet(true)
	loadPlayerSettings()
	if musicVolPct != 80 || sfxVolPct != 90 || bloodPref {
		t.Errorf("not read back: %d %d %v", musicVolPct, sfxVolPct, bloodPref)
	}
	// broken values in the file
	for in, want := range map[string]int{"250": 100, "-5": 0, "37": 40, "34": 30, `"loud"`: 100, "0": 0} {
		os.WriteFile(path, []byte(`{"music_volume":`+in+`,"sfx_volume":`+in+`,"blood":"yes"}`), 0o644)
		loadPlayerSettings()
		if musicVolPct != want || sfxVolPct != want || !bloodPref {
			t.Errorf("file value %s: music %d sfx %d blood %v, want %d %d true", in, musicVolPct, sfxVolPct, bloodPref, want, want)
		}
	}
}

// The rows -setsel asks for exist (the captures of the report use them).
func TestSettingsLeftRowNumbers(t *testing.T) {
	t.Logf("-setsel: language %d, music %d, effects %d, blood %d, ambient blood %d, tabs %d", setRowLang, setRowMusic, setRowSfx, setRowGore, setRowBlood, setRowTabs)
	seen := map[int]bool{}
	for _, r := range []int{setRowLang, setRowTabs, setRowDev1, setRowDev2, setRowBlood, setRowMusic, setRowSfx, setRowGore} {
		if seen[r] || r < int(actCount) || (r >= setRowP2 && r < setRows) {
			t.Errorf("row %d is taken twice or is a key row", r)
		}
		seen[r] = true
	}
}
