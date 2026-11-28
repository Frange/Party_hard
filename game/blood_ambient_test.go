package game

import (
	"encoding/json"
	"fmt"
	"image"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// bloodGame: the shared headless party with the blood forced on (DEBUG switch) and a clean state; everything goes back after.
func bloodGame(t *testing.T) *Game {
	t.Helper()
	g := hudPlay(t, false)
	prevDbg, prevTotal, prevTitle, prevB, prevPref, prevSeen := g.dbg, g.total, g.titleT, g.ambBlood, ambientBloodPref, bloodNoticeSeen
	t.Cleanup(func() {
		g.dbg, g.total, g.titleT, g.ambBlood, ambientBloodPref, bloodNoticeSeen = prevDbg, prevTotal, prevTitle, prevB, prevPref, prevSeen
		settingsBloodNav = false
	})
	g.ambBlood = bloodState{}
	g.dbg.goreAmb = true
	g.titleT = 0
	g.mode = ModePlay
	g.royale = nil
	g.total = g.aliveCount() // no deaths yet
	return g
}

// bloodDie: d more deaths (the x of BAJAS x/N goes up).
func bloodDie(g *Game, d int) { g.total += d }

func TestBloodEveryDeathIsOneDrop(t *testing.T) {
	g := bloodGame(t)
	g.bloodTick(1.0 / 60) // the party begins: nothing is falling
	if g.ambBlood.bloodFalling() != 0 || g.ambBlood.spawned != 0 {
		t.Fatalf("drops with no deaths: %+v", g.ambBlood.spawned)
	}
	bloodDie(g, 5)
	for i := 0; i < 90; i++ {
		g.bloodTick(1.0 / 60)
	}
	st := &g.ambBlood
	if st.born != 5 || st.spawned != 5 || st.pending != 0 || st.lost != 0 {
		t.Fatalf("5 deaths: born %d, spawned %d, pending %d, lost %d", st.born, st.spawned, st.pending, st.lost)
	}
	// the drops start above the top edge and fall
	g.ambBlood = bloodState{}
	g.bloodTick(1.0 / 60)
	bloodDie(g, 1)
	g.bloodTick(1.0 / 60)
	var d *bloodDrop
	for i := range st.drops {
		if st.drops[i].state == 1 {
			d = &st.drops[i]
		}
	}
	if d == nil || d.y > 40 {
		t.Fatalf("a death did not make a drop from the top: %+v", d)
	}
	y0 := d.y
	g.bloodTick(0.1)
	if d.y <= y0 {
		t.Error("the drop does not fall")
	}
}

func TestBloodDropsAreCappedAndAllCounted(t *testing.T) {
	g := bloodGame(t)
	g.bloodTick(1.0 / 60)
	bloodDie(g, 600) // the ROYALE: a crowd dies
	maxSeen := 0
	for i := 0; i < 60*20; i++ {
		g.bloodTick(1.0 / 60)
		if n := g.ambBlood.bloodFalling(); n > maxSeen {
			maxSeen = n
		}
		if n := g.ambBlood.bloodFalling(); n > bloodMaxDrops {
			t.Fatalf("%d drops at once (cap %d)", n, bloodMaxDrops)
		}
	}
	st := &g.ambBlood
	if st.born != 600 {
		t.Fatalf("born %d, want 600", st.born)
	}
	if st.spawned+st.pending+st.lost != 600 {
		t.Errorf("spawned %d + pending %d + lost %d != 600", st.spawned, st.pending, st.lost)
	}
	if maxSeen < bloodMaxDrops-5 {
		t.Errorf("a crowd should fill the pool, max seen %d", maxSeen)
	}
	if len(st.drops) != bloodMaxDrops {
		t.Errorf("pool is not fixed: %d", len(st.drops))
	}
}

func bloodPainted(img *image.RGBA) (n, centre, deepest int) {
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			if img.RGBAAt(x, y).A == 0 {
				continue
			}
			n++
			dep := minI(minI(x, screenW-1-x), minI(y, screenH-1-y))
			if dep > deepest {
				deepest = dep
			}
			if x >= 280 && x < 680 && y >= 140 && y < 400 {
				centre++
			}
		}
	}
	return
}

func TestBloodFrameGrowsMonotonicallyAndKeepsItsMargin(t *testing.T) {
	var st bloodState
	img := image.NewRGBA(image.Rect(0, 0, screenW, screenH))
	prev, prevPix := -1, []uint8(nil)
	for d := 0; d <= bloodFullAt+5; d++ {
		st.bloodRaster(img, d)
		n, centre, deep := bloodPainted(img)
		if d == 0 && n != 0 {
			t.Fatalf("0 deaths painted %d px", n)
		}
		if d >= 1 && n == 0 {
			t.Fatalf("%d deaths painted nothing", d)
		}
		if n < prev {
			t.Fatalf("the frame shrank at %d deaths: %d < %d", d, n, prev)
		}
		if prevPix != nil { // everything painted before is still painted (the frame only grows)
			for i := 3; i < len(img.Pix); i += 4 {
				if prevPix[i] != 0 && img.Pix[i] == 0 {
					t.Fatalf("a pixel was lost going to %d deaths", d)
				}
			}
		}
		prev, prevPix = n, append(prevPix[:0], img.Pix...)
		if deep >= bloodInset {
			t.Fatalf("%d deaths: the frame reaches %d px from the edge (max %d)", d, deep, bloodInset-1)
		}
		if centre != 0 {
			t.Fatalf("%d deaths: %d px in the middle of the screen", d, centre)
		}
		if share := float64(n) / float64(screenW*screenH); share > 0.12 {
			t.Fatalf("%d deaths cover %.1f%% of the screen", d, share*100)
		}
	}
	// 600 deaths (the ROYALE) look as the full frame: the cap
	var a, b bloodState
	i2 := image.NewRGBA(image.Rect(0, 0, screenW, screenH))
	a.bloodRaster(img, bloodFullAt)
	b.bloodRaster(i2, 600)
	if string(img.Pix) != string(i2.Pix) {
		t.Error("600 deaths differ from the full frame")
	}
	if n, _, _ := bloodPainted(img); n < 6000 {
		t.Errorf("the full frame is too faint: %d px", n)
	}
}

func TestBloodNeedsUnlockAndSwitch(t *testing.T) {
	g := bloodGame(t)
	g.dbg.goreAmb = false
	snapshotGlobals(t)
	bloodDie(g, 30)
	// locked: nothing is ticked or drawn, even with the switch on
	ambientBloodPref = true
	g.ambBlood.demo = -1
	if g.bloodUnlocked() || g.bloodActive() {
		t.Fatal("locked but active")
	}
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	for i := 0; i < 60; i++ {
		g.bloodTick(1.0 / 60)
	}
	g.drawBloodAmbient(scr)
	if g.ambBlood.img != nil || g.ambBlood.spawned != 0 || g.ambBlood.live {
		t.Error("locked: something was ticked or built")
	}
	// unlocked (won): on with the switch, off without it
	g.ambBlood.demo = 0
	g.progress.Stats = map[string]int{fmt.Sprintf("won_%d", huntedIdx): 1}
	if !g.bloodUnlocked() || !g.bloodActive() {
		t.Fatal("won but not active")
	}
	ambientBloodPref = false
	if g.bloodActive() {
		t.Fatal("switched off but active")
	}
	g.drawBloodAmbient(scr)
	if g.ambBlood.img != nil {
		t.Error("off: a layer was built")
	}
	// not in the menus nor the hell nor the duel
	ambientBloodPref = true
	g.mode = ModeMenu
	if g.bloodActive() {
		t.Error("active in the menu")
	}
	g.mode = ModePlay
	g.royale = &royaleState{}
	g.royale.duel.on = true
	if g.bloodActive() {
		t.Error("active in the duel of the royale")
	}
	g.royale = nil
}

// the blood only reads the party: the generator of the game is not touched, nobody moves, nothing is added (the whole party is
// not compared run against run because the game itself keeps a few clock-driven dice)
func TestBloodDoesNotChangeTheGame(t *testing.T) {
	g := bloodGame(t)
	g.rng = rand.New(rand.NewSource(99))
	ref := rand.New(rand.NewSource(99))
	snap := func() string {
		h := fmt.Sprint(g.total, g.aliveCount(), len(g.guests), len(g.bodies), len(g.decals), len(g.parts), g.time, g.points, g.kills)
		for _, gu := range g.guests {
			h += fmt.Sprintf("|%.2f,%.2f,%d", gu.pos.X, gu.pos.Y, gu.state)
		}
		return h
	}
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	g.bloodTick(1.0 / 60)
	total := g.total
	before := snap()
	bloodDie(g, 45)
	for i := 0; i < 600; i++ {
		g.bloodTick(1.0 / 60)
		if i%60 == 0 {
			g.drawBloodAmbient(scr)
		}
	}
	g.total = total
	if g.ambBlood.spawned == 0 {
		t.Fatal("the blood never ran")
	}
	if snap() != before {
		t.Error("the blood changed the party")
	}
	if g.rng.Int63() != ref.Int63() {
		t.Error("the blood used the random generator of the game")
	}
}

func TestBloodAllocatesNothingPerFrame(t *testing.T) {
	g := bloodGame(t)
	g.bloodTick(1.0 / 60)
	bloodDie(g, 40)
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	g.drawBloodAmbient(scr) // builds the layer once
	n := testing.AllocsPerRun(50, func() {
		g.bloodTick(1.0 / 60)
	})
	if n != 0 {
		t.Errorf("bloodTick allocates %.0f per frame", n)
	}
}

func BenchmarkBloodTick600(b *testing.B) {
	var st bloodState
	st.bloodBuild()
	for i := 0; i < b.N; i++ {
		for k := range st.drops {
			if st.drops[k].state == 0 {
				st.bloodSpawn()
			}
		}
	}
}

// the settings: a file with no blood entries keeps the defaults; the switch and the notice are saved and read back
func TestBloodSettingsSaveAndOldFiles(t *testing.T) {
	snapshotGlobals(t)
	ov, ob, ob2, otp, od, pref, seen := settingsFileOverride, binds, binds2, twoPlayerMode, devPref, ambientBloodPref, bloodNoticeSeen
	t.Cleanup(func() {
		settingsFileOverride, binds, binds2, twoPlayerMode, devPref, ambientBloodPref, bloodNoticeSeen = ov, ob, ob2, otp, od, pref, seen
	})
	path := filepath.Join(t.TempDir(), "settings.json")
	settingsFileOverride = path
	old := `{"players":{"two":false,"dev1":-2,"dev2":-2},"controls_rev":99}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	ambientBloodPref, bloodNoticeSeen = false, true
	loadPlayerSettings()
	if !ambientBloodPref || bloodNoticeSeen {
		t.Fatalf("an old file: blood %v (want true), notice seen %v (want false)", ambientBloodPref, bloodNoticeSeen)
	}
	ambientBloodPref, bloodNoticeSeen = false, true
	saveBindings()
	data, _ := os.ReadFile(path)
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil || string(raw["ambient_blood"]) != "false" || string(raw["blood_notice"]) != "true" {
		t.Fatalf("not saved: %s", data)
	}
	ambientBloodPref, bloodNoticeSeen = true, false
	loadPlayerSettings()
	if ambientBloodPref || !bloodNoticeSeen {
		t.Errorf("not read back: %v %v", ambientBloodPref, bloodNoticeSeen)
	}
	if !strings.Contains(string(data), "players") { // the rest of the file is kept
		t.Error("the other entries were lost")
	}
}

// the row of SETTINGS: locked it cannot be selected and is drawn with the hint; unlocked it toggles and is on the arrow path
func TestBloodSettingsRow(t *testing.T) {
	g := bloodGame(t)
	g.dbg.goreAmb = false
	snapshotLang(t)
	snapshotGlobals(t)
	ov, pref := settingsFileOverride, ambientBloodPref
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	t.Cleanup(func() { settingsFileOverride, ambientBloodPref = ov, pref; settingsTab = 0 })
	settingsTab = 0
	g.ambBlood.demo = -1
	g.mode, g.setSel = ModeSettings, setRowLang
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if settingsBloodNav || settingsRowAt(setRowLang, 1) != setRowTabs {
		t.Error("locked: the row is on the path")
	}
	g.ambBlood.demo = 0
	g.progress.Stats = map[string]int{fmt.Sprintf("won_%d", huntedIdx): 1}
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if !settingsBloodNav || settingsRowAt(setRowLang, 1) != setRowBlood || settingsRowAt(setRowBlood, 1) != setRowTabs {
		t.Fatal("unlocked: the row is not between the language and the tabs")
	}
	ambientBloodPref = true
	g.setSel = setRowBlood
	g.bloodToggle()
	if ambientBloodPref {
		t.Error("the toggle did not switch off")
	}
	g.bloodToggle()
	if !ambientBloodPref {
		t.Error("the toggle did not switch on")
	}
	// the text exists in both languages
	for _, k := range []string{bloodLockedText, bloodRowTitle, bloodNoticeText, "◄ SÍ ►", "◄ NO ►"} {
		if _, ok := langDataEN[k]; !ok {
			t.Errorf("no English for %q", k)
		}
	}
}

// the row boxes keep their air (12 px from the language box, 16 px from the screen edge, the text inside with padding), locked and
// unlocked, in Spanish and in English
func TestBloodSettingsRowMargins(t *testing.T) {
	g := bloodGame(t)
	g.dbg.goreAmb = false
	snapshotLang(t)
	if setBloodY-(setLangY+setLangH) < 12 || setBloodX < 16 || setBloodX+setBloodW > 230-12 || setBloodY+setBloodH > screenH-16 {
		t.Fatalf("the box of the blood is cramped: %v %v", setBloodY-(setLangY+setLangH), setBloodX)
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, uiLang = lang, lang
		for _, un := range []bool{false, true} {
			ty, lines, ly, lh := g.settingsBloodLayout(un)
			if ty < setBloodY+6 {
				t.Errorf("%s unlocked=%v: the title is too high (%.0f)", lang, un, ty)
			}
			last := ly + lh*float64(len(lines)-1) + lh
			if !un {
				last = ly + lh*float64(len(lines))
			}
			if last > setBloodY+setBloodH-4 {
				t.Errorf("%s unlocked=%v: the text ends at %.0f, box ends at %.0f", lang, un, last, setBloodY+setBloodH)
			}
			for _, l := range lines {
				if w := g.textW(l, map[bool]float64{false: 1, true: 2}[un]); w > setBloodW-12 {
					t.Errorf("%s unlocked=%v: %q is %.0f px wide in a %.0f px box", lang, un, l, w, setBloodW)
				}
			}
			if len(lines) > 3 {
				t.Errorf("%s: the hint takes %d lines", lang, len(lines))
			}
		}
	}
}

func TestBloodNoticeFitsTheScreen(t *testing.T) {
	g := bloodGame(t)
	snapshotLang(t)
	g.mode = ModeMenu
	for _, lang := range []string{"es", "en"} {
		gameLang, uiLang = lang, lang
		g.ambBlood.noticeT = 1
		x, y, w, h, ok := g.bloodNoticeRect()
		if !ok || x < 16 || x+w > screenW-16 || y+h > screenH-16 || y < 0 {
			t.Errorf("%s: notice at %.0f,%.0f %.0fx%.0f", lang, x, y, w, h)
		}
	}
	g.ambBlood.noticeT = 0
}

// the ROYALE with 600 people: its deaths are counted (total - alive), the drops keep the same cap and a frame costs little
func TestBloodRoyale600KeepsTheCap(t *testing.T) {
	g := royLoad(t, false, 600, 1)
	prev := g.dbg
	t.Cleanup(func() { g.dbg = prev; g.ambBlood = bloodState{} })
	g.dbg.goreAmb = true
	g.ambBlood = bloodState{}
	g.god = true
	g.bloodTick(1.0 / 60)
	if g.bloodDeaths() != 0 {
		t.Fatalf("deaths at the start: %d", g.bloodDeaths())
	}
	for _, gu := range g.guests[:450] { // the crowd kills itself
		g.royaleKill(gu, false)
	}
	maxN := 0
	for i := 0; i < 60*8; i++ {
		g.updatePlay(1.0 / 60)
		g.bloodTick(1.0 / 60)
		if n := g.ambBlood.bloodFalling(); n > maxN {
			maxN = n
		}
	}
	if g.ambBlood.born < 450 {
		t.Errorf("royale deaths counted: %d, want >= 450", g.ambBlood.born)
	}
	if maxN > bloodMaxDrops || maxN < 30 {
		t.Errorf("drops at once: %d (cap %d)", maxN, bloodMaxDrops)
	}
}
