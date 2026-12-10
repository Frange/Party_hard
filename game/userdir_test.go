package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// ---------------------------------------------------------------------------
// The user folder in the tests. The test binary has NONE (userDirOverride = "off", whatever PH_USERDIR says) and a
// guard refuses the real folder of this machine even if a test asks for it: nothing of a test can be written to or read
// from ~/Library/Application Support/PartyRock (%AppData%\PartyRock). Every refusal is counted and TestMain fails the
// whole run with it (userDirCheckExit), whichever test did it.
// ---------------------------------------------------------------------------

// realUserDir: the real user folder of this machine, worked out without the code of the game.
func realUserDir() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		return ""
	}
	return filepath.Join(d, userDirName)
}

// userDirViolations: times a test reached for the real user folder (refused every time).
var userDirViolations atomic.Int32

func underDir(dir, root string) bool {
	if root == "" {
		return false
	}
	c := func(p string) string {
		p = filepath.Clean(p)
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		return p
	}
	d, r := c(dir), c(root)
	return d == r || strings.HasPrefix(d, r+string(filepath.Separator))
}

func init() {
	userDirOverride = userDirOff
	real := realUserDir()
	userDirGuard = func(dir string) bool {
		if underDir(dir, real) {
			userDirViolations.Add(1)
			return false
		}
		return true
	}
}

// userDirVerdict: the exit code of a test run in which the real user folder was reached for n times, and what to say.
func userDirVerdict(code int, n int32) (int, string) {
	if n <= 0 {
		return code, ""
	}
	if code == 0 {
		code = 1
	}
	return code, fmt.Sprintf("FAIL: %d time(s) a test tried to read or write the REAL user folder %s (refused; see userdir_test.go)", n, realUserDir())
}

// userDirCheckExit: called by TestMain with the exit code of the run: some test reached for the real user folder = the run fails.
func userDirCheckExit(code int) int {
	code, msg := userDirVerdict(code, userDirViolations.Load())
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
	return code
}

// mirrorEnv: a folder of the game (assets/ inside a temp dir, the working directory of the test) and a user folder,
// both temporary, with the saves really written (not frozen, with assets). Everything goes back when the test ends.
func mirrorEnv(t *testing.T) (assets, user string) {
	t.Helper()
	snapshotLang(t)
	wd, _ := os.Getwd()
	pf, na, lo, uo, so := progressFrozen, noAssets, langFileOff, userDirOverride, settingsFileOverride
	t.Cleanup(func() {
		progressFrozen, noAssets, langFileOff, userDirOverride, settingsFileOverride = pf, na, lo, uo, so
		os.Chdir(wd)
	})
	dir := t.TempDir()
	assets = filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	user = filepath.Join(t.TempDir(), "PartyRockUser")
	progressFrozen, noAssets, langFileOff, userDirOverride, settingsFileOverride = false, false, false, user, ""
	if got, _ := filepath.EvalSymlinks(filepath.Dir(progressPath())); got != func() string { r, _ := filepath.EvalSymlinks(assets); return r }() {
		t.Fatalf("progressPath outside the temp dir: %q", progressPath())
	}
	return assets, user
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return b
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func signedSave(t *testing.T, p Progress) []byte {
	t.Helper()
	b, err := encodeProgress(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const langEN = "{\n  \"game\": \"en\",\n  \"editor\": \"es\"\n}"
const langES = "{\n  \"game\": \"es\",\n  \"editor\": \"es\"\n}" // what the zips ship (36 bytes)

// The test binary has no user folder, and the real one is refused even when a test asks for it by mistake.
func TestUserDirNeverRealInTests(t *testing.T) {
	if userDirOverride != userDirOff || userDataDir() != "" || mirrorOn() {
		t.Fatalf("the tests start with a user folder: override %q dir %q", userDirOverride, userDataDir())
	}
	if err := userDirWrite("x.tmp", []byte("x")); err == nil {
		t.Fatal("a write with the folder off went through")
	}
	real := realUserDir()
	if real == "" {
		t.Fatal("this machine has no user config folder: the guard cannot be checked")
	}
	uo := userDirOverride
	t.Cleanup(func() { userDirOverride = uo })
	userDirOverride = "" // the mistake: a test that leaves the real folder on
	if userDataDir() != real {
		t.Fatalf("the real folder is %q, the game says %q", real, userDataDir())
	}
	const probe = "ph_test_probe_do_not_keep.tmp"
	before := exists(real)
	n0 := userDirViolations.Load()
	errW := userDirWrite(probe, []byte("x"))
	_, errR := userDirRead("progress.json")
	if errW == nil || errR == nil {
		t.Errorf("the guard let the real folder through: write %v read %v", errW, errR)
	}
	if exists(filepath.Join(real, probe)) || exists(filepath.Join(real, probe+".tmp")) {
		os.Remove(filepath.Join(real, probe))
		os.Remove(filepath.Join(real, probe+".tmp"))
		t.Error("the probe was written in the REAL user folder")
	}
	if exists(real) != before {
		t.Error("the real user folder was created by a test")
	}
	if got := userDirViolations.Load() - n0; got != 2 {
		t.Errorf("%d refusals counted, want 2", got)
	}
	userDirViolations.Add(-(userDirViolations.Load() - n0)) // these two were on purpose
	// a subfolder of the real one is refused too
	userDirOverride = filepath.Join(real, "sub")
	if userDirWrite(probe, []byte("x")) == nil || exists(filepath.Join(real, "sub")) {
		os.RemoveAll(filepath.Join(real, "sub"))
		t.Error("a subfolder of the real user folder was written")
	}
	userDirViolations.Add(-(userDirViolations.Load() - n0))
	if userDirViolations.Load() != n0 {
		t.Errorf("the refusals this test made on purpose stayed counted: %d, were %d", userDirViolations.Load(), n0)
	}
	// and one refusal, of whatever test, fails the whole run (TestMain asks userDirCheckExit)
	if code, msg := userDirVerdict(0, 1); code == 0 || msg == "" {
		t.Error("a refusal does not fail the run")
	}
	if code, msg := userDirVerdict(0, 0); code != 0 || msg != "" {
		t.Error("a clean run fails")
	}
	if code, _ := userDirVerdict(2, 3); code != 2 {
		t.Error("the exit code of a failed run was changed")
	}
}

// Only userdir.go knows where the user folder is: nothing else in the game asks the system for it.
func TestUserDirSingleDoor(t *testing.T) {
	files, _ := globSrc("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "userdir.go" {
			continue
		}
		src, _ := readSrcOrDie(f)
		for _, call := range []string{"os.UserConfigDir(", "os.UserCacheDir(", "os.UserHomeDir("} {
			if bytes.Contains(src, []byte(call)) {
				t.Errorf("%s calls %s): the user folder must go through userDataDir (userdir.go)", f, call)
			}
		}
	}
	for _, f := range []string{"progress.go", "lang.go", "input.go"} { // the three saves write their copy
		src, _ := readSrcOrDie(f)
		if !bytes.Contains(src, []byte("mirrorSaved(")) {
			t.Errorf("%s does not write the copy of what it saves", f)
		}
	}
}

// Saving for real writes the copy; frozen or without assets nothing is written.
func TestMirrorSaveWritesCopy(t *testing.T) {
	snapshotLang(t)
	assets, user := mirrorEnv(t)
	saveProgress(Progress{Unlocked: 7, Wallet: 321, Stats: map[string]int{"played": 4}})
	a, c := mustRead(t, filepath.Join(assets, "progress.json")), mustRead(t, filepath.Join(user, "progress.json"))
	if !bytes.Equal(a, c) {
		t.Fatal("the copy of the game is not the file of assets/")
	}
	if p, signed, err := decodeProgress(c, false); err != nil || !signed || p.Unlocked != 7 || p.Wallet != 321 {
		t.Fatalf("the copy does not hold the game: %+v %v %v", p, signed, err)
	}
	if exists(filepath.Join(user, "progress.json.tmp")) {
		t.Error("the temporary file of the copy was left behind")
	}
	gameLang, editorLang = "en", "es"
	saveLanguages()
	if got := mustRead(t, filepath.Join(user, "language.json")); !bytes.Equal(got, mustRead(t, filepath.Join(assets, "language.json"))) || !langValid(got) || langDefault(got) {
		t.Fatalf("the copy of the language: %s", got)
	}
	saveBindings()
	sa, sc := mustRead(t, filepath.Join(assets, "settings.json")), mustRead(t, filepath.Join(user, "settings.json"))
	var raw map[string]json.RawMessage
	if !bytes.Equal(sa, sc) || json.Unmarshal(sc, &raw) != nil || len(raw) == 0 {
		t.Fatalf("the copy of the settings: %s", sc)
	}
	// a second save replaces the copy
	saveProgress(Progress{Unlocked: 9})
	if p, _, err := decodeProgress(mustRead(t, filepath.Join(user, "progress.json")), false); err != nil || p.Unlocked != 9 {
		t.Fatalf("the copy was not replaced: %+v %v", p, err)
	}
	// frozen (any debug flag, the DEBUG mode): nothing moves, in assets/ or in the copy
	before := mustRead(t, filepath.Join(user, "progress.json"))
	sBefore := mustRead(t, filepath.Join(user, "settings.json"))
	progressFrozen = true
	saveProgress(Progress{Unlocked: 20})
	gameLang = "es"
	saveLanguages()
	twoPlayerMode = !twoPlayerMode
	saveBindings() // the settings are written in assets/ even frozen (as before), but never copied
	twoPlayerMode = !twoPlayerMode
	if !bytes.Equal(before, mustRead(t, filepath.Join(user, "progress.json"))) || langDefault(mustRead(t, filepath.Join(user, "language.json"))) ||
		!bytes.Equal(sBefore, mustRead(t, filepath.Join(user, "settings.json"))) {
		t.Error("a frozen save reached the copy")
	}
	if restoreUserMirror() != nil {
		t.Error("frozen: the copy was read")
	}
	progressFrozen = false
	// a file a test points the settings to is never copied
	os.Remove(filepath.Join(user, "settings.json"))
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	saveBindings()
	if exists(filepath.Join(user, "settings.json")) {
		t.Error("the settings of a test file were copied to the user folder")
	}
	settingsFileOverride = ""
	// no user folder: saving works the same
	userDirOverride = userDirOff
	saveProgress(Progress{Unlocked: 11})
	if p, ok := readProgressFile(filepath.Join(assets, "progress.json")); !ok || p.Unlocked != 11 {
		t.Error("with the user folder off the game was not saved in assets/")
	}
	if p, _, _ := decodeProgress(mustRead(t, filepath.Join(user, "progress.json")), false); p.Unlocked != 9 {
		t.Error("with the user folder off the copy changed")
	}
}

// A folder without a game takes the copy; then everything loads as always.
func TestMirrorRestoresIntoEmptyAssets(t *testing.T) {
	snapshotLang(t)
	assets, user := mirrorEnv(t)
	os.MkdirAll(user, 0o755)
	save := signedSave(t, Progress{Unlocked: 7, Wallet: 55, Stats: map[string]int{"played": 3}, CampaignRev: campaignRev, Started: 1700000000})
	os.WriteFile(filepath.Join(user, "progress.json"), save, 0o644)
	os.WriteFile(filepath.Join(user, "settings.json"), []byte(`{"players":{"two":true,"dev1":-2,"dev2":-2},"controls_rev":1}`), 0o644)
	os.WriteFile(filepath.Join(user, "language.json"), []byte(langEN), 0o644)
	os.WriteFile(filepath.Join(assets, "language.json"), []byte(langES), 0o644) // the default one of the zip
	got := restoreUserMirror()
	if strings.Join(got, ",") != "progress.json,settings.json,language.json" {
		t.Fatalf("restored %v", got)
	}
	if !bytes.Equal(mustRead(t, filepath.Join(assets, "progress.json")), save) {
		t.Error("the game of assets/ is not the copy")
	}
	if p := loadProgress(); p.Unlocked != 7 || p.Wallet != 55 || p.Stats["played"] != 3 {
		t.Errorf("the game loaded is not the copy: %+v", p)
	}
	gameLang, editorLang = "es", "es"
	loadLanguages()
	if gameLang != "en" {
		t.Errorf("the language of the copy did not win over the default of the zip: %q", gameLang)
	}
	if raw := readSettingsFile(); raw == nil || !strings.Contains(string(raw["players"]), `"two":true`) {
		t.Errorf("the settings of the copy were not restored: %v", raw)
	}
	for _, n := range []string{"progress.json", "settings.json", "language.json"} { // nothing is taken away from the user folder
		if !exists(filepath.Join(user, n)) {
			t.Errorf("%s left the user folder", n)
		}
		if exists(filepath.Join(assets, n+".tmp")) {
			t.Errorf("%s.tmp left in assets/", n)
		}
	}
	// a second start changes nothing (assets/ has the game now)
	if again := restoreUserMirror(); again != nil {
		t.Errorf("the second start restored %v", again)
	}
}

// With a game in assets/ the copy is never read, even when it is another (or a newer) one.
func TestMirrorAssetsWin(t *testing.T) {
	assets, user := mirrorEnv(t)
	os.MkdirAll(user, 0o755)
	os.WriteFile(filepath.Join(user, "progress.json"), signedSave(t, Progress{Unlocked: 20, Wallet: 9999, Started: 1900000000}), 0o644)
	os.WriteFile(filepath.Join(user, "settings.json"), []byte(`{"players":{"two":true,"dev1":-2,"dev2":-2}}`), 0o644)
	os.WriteFile(filepath.Join(user, "language.json"), []byte(langEN), 0o644)
	mine := signedSave(t, Progress{Unlocked: 3, Wallet: 10, Started: 1700000000, CampaignRev: campaignRev})
	os.WriteFile(filepath.Join(assets, "progress.json"), mine, 0o644)
	os.WriteFile(filepath.Join(assets, "settings.json"), []byte(`{"players":{"two":false,"dev1":-2,"dev2":-2}}`), 0o644)
	os.WriteFile(filepath.Join(assets, "language.json"), []byte(langES), 0o644)
	reads := 0
	prev := userDirGuard
	t.Cleanup(func() { userDirGuard = prev })
	userDirGuard = func(dir string) bool { reads++; return prev(dir) }
	if got := restoreUserMirror(); got != nil {
		t.Fatalf("restored %v over a folder that has everything", got)
	}
	if reads != 0 {
		t.Errorf("the user folder was opened %d time(s) with a game in assets/", reads)
	}
	if !bytes.Equal(mustRead(t, filepath.Join(assets, "progress.json")), mine) || loadProgress().Unlocked != 3 {
		t.Error("the game of assets/ lost against the copy")
	}
	if !langDefault(mustRead(t, filepath.Join(assets, "language.json"))) {
		t.Error("the language of a folder with a game was replaced")
	}
	// only the .bak is left: it is still the game of assets/
	os.Rename(filepath.Join(assets, "progress.json"), filepath.Join(assets, "progress.json.bak"))
	if got := restoreUserMirror(); got != nil || exists(filepath.Join(assets, "progress.json")) {
		t.Errorf("the .bak of assets/ did not count as a game: restored %v", got)
	}
	if loadProgress().Unlocked != 3 {
		t.Error("the .bak was not loaded")
	}
	// without a game but with a language the player chose there (not the default): it stays
	os.Remove(filepath.Join(assets, "progress.json.bak"))
	os.Remove(filepath.Join(user, "progress.json"))
	os.WriteFile(filepath.Join(assets, "language.json"), []byte(langEN), 0o644)
	os.WriteFile(filepath.Join(user, "language.json"), []byte(langES), 0o644)
	if got := restoreUserMirror(); got != nil {
		t.Errorf("a language chosen in the folder was replaced: %v", got)
	}
	// a missing settings.json comes back on its own, the rest stays
	os.Remove(filepath.Join(assets, "settings.json"))
	if got := restoreUserMirror(); strings.Join(got, ",") != "settings.json" {
		t.Errorf("restored %v, want only the settings", got)
	}
	// a missing language.json comes back too
	os.Remove(filepath.Join(assets, "language.json"))
	os.WriteFile(filepath.Join(user, "language.json"), []byte(langEN), 0o644)
	if got := restoreUserMirror(); strings.Join(got, ",") != "language.json" {
		t.Errorf("restored %v, want only the language", got)
	}
}

// BORRA TODO overwrites the copy: the old game cannot come back in a new folder.
func TestMirrorWipeReplacesCopy(t *testing.T) {
	snapshotGlobals(t) // the wipe starts the intro (its slower clock)
	g := firstRunGame()
	assets, user := mirrorEnv(t)
	g.progress = Progress{Unlocked: 12, Wallet: 900, Owned: []string{"x"}, Stats: map[string]int{"played": 30, "kills": 400}}
	saveProgress(g.progress)
	if p, _, err := decodeProgress(mustRead(t, filepath.Join(user, "progress.json")), false); err != nil || p.Unlocked != 12 {
		t.Fatalf("no copy of the game before the wipe: %+v %v", p, err)
	}
	g.wipeProgress()
	p, signed, err := decodeProgress(mustRead(t, filepath.Join(user, "progress.json")), false)
	if err != nil || !signed || p.Unlocked != 1 || p.Wallet != 0 || len(p.Owned) != 0 || p.Stats["kills"] != 0 || p.Stats["played"] != 0 {
		t.Fatalf("the copy still holds the old game after BORRA TODO: %+v %v", p, err)
	}
	// a new folder (no game in assets/): what comes back is the empty game, not the old one
	os.Remove(filepath.Join(assets, "progress.json"))
	os.Remove(filepath.Join(assets, "progress.json.bak"))
	restoreUserMirror()
	if lp := loadProgress(); lp.Unlocked != 1 || lp.Wallet != 0 || lp.Stats["kills"] != 0 {
		t.Errorf("the wiped game came back: %+v", lp)
	}
	progressFrozen = true
	g.finishIntro()
}

// A copy that is corrupt, edited by hand or in the old plain format is ignored: a new game, nothing written.
func TestMirrorCorruptCopyIgnored(t *testing.T) {
	assets, user := mirrorEnv(t)
	os.MkdirAll(user, 0o755)
	good := signedSave(t, Progress{Unlocked: 8, CampaignRev: campaignRev})
	tampered := append([]byte(nil), good...)
	tampered[len(tampered)/2] ^= 0x01
	plain, _ := json.Marshal(Progress{Unlocked: 8})
	for name, data := range map[string][]byte{"garbage": []byte("not a save"), "empty": {}, "tampered": tampered, "plain json": plain, "cut": good[:len(good)/2]} {
		os.WriteFile(filepath.Join(user, "progress.json"), data, 0o644)
		if got := restoreUserMirror(); got != nil {
			t.Errorf("%s: restored %v", name, got)
		}
		if exists(filepath.Join(assets, "progress.json")) {
			t.Errorf("%s: a game was written in assets/", name)
			os.Remove(filepath.Join(assets, "progress.json"))
		}
		if p := loadProgress(); p.Unlocked != 1 || p.Wallet != 0 {
			t.Errorf("%s: not a new game: %+v", name, p)
		}
	}
	// the same for the other two
	os.WriteFile(filepath.Join(user, "settings.json"), []byte("{broken"), 0o644)
	os.WriteFile(filepath.Join(user, "language.json"), []byte(`{"game":"xx","editor":"es"}`), 0o644)
	if got := restoreUserMirror(); got != nil || exists(filepath.Join(assets, "settings.json")) || exists(filepath.Join(assets, "language.json")) {
		t.Errorf("broken settings / language were restored: %v", got)
	}
	// a game in assets/ that cannot be read and a good copy: the copy is the game (as a new game would overwrite it too)
	os.WriteFile(filepath.Join(user, "progress.json"), good, 0o644)
	os.WriteFile(filepath.Join(assets, "progress.json"), []byte("PHSAVE1\nbroken"), 0o644)
	if got := restoreUserMirror(); strings.Join(got, ",") != "progress.json" || loadProgress().Unlocked != 8 {
		t.Errorf("an unreadable game in assets/ and a good copy: restored %v", got)
	}
}

// The copy cannot be written (the user folder is not a folder, or is read-only): the game saves and goes on.
func TestMirrorWriteFailureIsHarmless(t *testing.T) {
	assets, _ := mirrorEnv(t)
	blocker := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocker, []byte("x"), 0o644)
	userDirOverride = filepath.Join(blocker, "PartyRock") // its parent is a file: MkdirAll fails on every system
	if err := mirrorSaved(filepath.Join(assets, "nothing.json")); err == nil {
		t.Error("copying a file that does not exist gave no error")
	}
	saveProgress(Progress{Unlocked: 5})
	if p, ok := readProgressFile(filepath.Join(assets, "progress.json")); !ok || p.Unlocked != 5 {
		t.Fatal("the game was not saved in assets/ when the copy failed")
	}
	if err := mirrorSaved(filepath.Join(assets, "progress.json")); err == nil {
		t.Error("the failed copy gave no error")
	}
	saveLanguages()
	saveBindings()
	if !exists(filepath.Join(assets, "language.json")) || !exists(filepath.Join(assets, "settings.json")) {
		t.Error("language / settings were not saved in assets/ when the copy failed")
	}
	if got := restoreUserMirror(); got != nil {
		t.Errorf("restored %v from a folder that cannot exist", got)
	}
	// a read-only user folder
	ro := filepath.Join(t.TempDir(), "ro")
	os.Mkdir(ro, 0o555)
	t.Cleanup(func() { os.Chmod(ro, 0o755) })
	userDirOverride = ro
	saveProgress(Progress{Unlocked: 6})
	if p, ok := readProgressFile(filepath.Join(assets, "progress.json")); !ok || p.Unlocked != 6 {
		t.Error("the game was not saved in assets/ with a read-only user folder")
	}
	if os.Getuid() != 0 && exists(filepath.Join(ro, "progress.json")) {
		t.Error("a copy appeared in a read-only folder")
	}
}

// The default language.json of the zips is what this program writes for Spanish / Spanish (36 bytes).
func TestMirrorLangDefaultIsTheZipFile(t *testing.T) {
	data, _ := json.MarshalIndent(langFile{"es", "es"}, "", "  ")
	if string(data) != langES || len(data) != 36 || !langDefault(data) || langDefault([]byte(langEN)) || !langValid([]byte(langEN)) {
		t.Errorf("default language file: %q (%d bytes)", data, len(data))
	}
	if langValid([]byte(`{"game":"fr","editor":"es"}`)) || langValid([]byte("")) {
		t.Error("an unknown language passes as valid")
	}
}
