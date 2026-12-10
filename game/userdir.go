package game

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// ---------------------------------------------------------------------------
// THE USER FOLDER AND THE MIRROR COPY OF THE GAME (v1.9.207).
//
// The game is saved, as always, in assets/ next to the program (progress.json, settings.json, language.json). Since only
// whole zips are handed out, every update meant copying those files by hand into the new folder. So, ON TOP of that and
// changing nothing of it:
//
//   - every time the game really writes one of those three files in assets/, it also writes a copy in the user folder
//     (os.UserConfigDir()/PartyRock: %AppData%\PartyRock on Windows, ~/Library/Application Support/PartyRock on macOS),
//     atomically (tmp + rename). A copy that cannot be written is ignored: the game goes on.
//   - when the program starts (restoreUserMirror, before anything is loaded):
//     progress.json   assets/ has NO usable game (neither progress.json nor its .bak pass readProgressFile) and the copy
//     is a valid SIGNED save -> the copy is written to assets/progress.json and the game loads as always.
//     settings.json   it does not exist in assets/ and the copy is a JSON object -> restored.
//     language.json   it does not exist in assets/ -> restored. The zips ship a default one (Spanish/Spanish), so
//     there is one more case: it says exactly that default AND assets/ has no usable game (a folder just
//     unzipped) -> the copy wins. In a folder that already has a game, or whose language.json says anything
//     else (the player chose it there, or copied his file by hand), the file of assets/ always wins.
//   - with a game in assets/ the copy of the game is NEVER read (not even when it is newer).
//   - BORRA TODO writes a new empty game with saveProgress, so the copy is overwritten with it (it cannot come back).
//   - nothing in assets/ is ever deleted or moved.
//
// NEVER in the tests nor in the debug runs: mirrorOn() is false while the progress is frozen (any debug / capture flag,
// the DEBUG mode) or with -noassets, and the folder itself is injectable: userDirOverride (PH_USERDIR) = "off" for none,
// or another folder. The test binary starts with "off" and a guard that refuses the real folder (userdir_test.go).
//
// crash.txt (crashlog.go) also falls back to this folder when the folder of the program cannot be written.
// ---------------------------------------------------------------------------

const userDirName = "PartyRock"

// userDirOff: the value of userDirOverride / PH_USERDIR that means "no user folder at all".
const userDirOff = "off"

// userDirOverride: "" = the real folder of the system; userDirOff = none; anything else = that folder.
var userDirOverride = os.Getenv("PH_USERDIR")

// userDirGuard: asked before every read or write in the user folder; false refuses it. nil in the game (the tests set
// it so that nothing of theirs can ever reach the real folder).
var userDirGuard func(dir string) bool

var errUserDirOff = errors.New("user folder: off")

// userDataDir: the user folder ("" = there is none: nothing is read or written).
func userDataDir() string {
	switch userDirOverride {
	case userDirOff:
		return ""
	case "":
		d, err := os.UserConfigDir()
		if err != nil || d == "" {
			return ""
		}
		return filepath.Join(d, userDirName)
	}
	return userDirOverride
}

// userDirAllowed: the folder to use right now, or "" (none, or the guard refused it).
func userDirAllowed() string {
	dir := userDataDir()
	if dir == "" || (userDirGuard != nil && !userDirGuard(dir)) {
		return ""
	}
	return dir
}

// userDirWrite writes name in the user folder atomically (the folder is made if it is missing).
func userDirWrite(name string, data []byte) error {
	dir := userDirAllowed()
	if dir == "" {
		return errUserDirOff
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, name), data)
}

// userDirRead reads name from the user folder.
func userDirRead(name string) ([]byte, error) {
	dir := userDirAllowed()
	if dir == "" {
		return nil, errUserDirOff
	}
	return os.ReadFile(filepath.Join(dir, name))
}

// writeFileAtomic: tmp + rename, so a reader never finds half a file.
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// mirrorOn: the mirror copy is written and read in this run (never with the progress frozen or without assets).
func mirrorOn() bool { return !noAssets && !progressFrozen && userDataDir() != "" }

// mirrorSaved: the game has just written the file path of assets/ for real; its copy goes to the user folder. The
// error is for the tests: the callers ignore it (a copy that cannot be written never stops the game).
func mirrorSaved(path string) error {
	if !mirrorOn() {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return userDirWrite(filepath.Base(path), data)
}

// langDefault: the language.json the zips ship (Spanish for the game and for the editor).
func langDefault(data []byte) bool {
	var lf langFile
	return json.Unmarshal(data, &lf) == nil && lf.Game == "es" && lf.Editor == "es"
}

// langValid: a language.json this program would accept.
func langValid(data []byte) bool {
	var lf langFile
	ok := func(l string) bool { return l == "es" || l == "en" }
	return json.Unmarshal(data, &lf) == nil && ok(lf.Game) && ok(lf.Editor)
}

// restoreUserMirror: called once when the program starts, BEFORE the language, the progress and the settings are
// loaded. It brings back from the user folder what assets/ lacks (rules at the top of this file) and returns the names
// of the files it restored. assets/ with a game: the copy of the game is not even opened.
func restoreUserMirror() (restored []string) {
	if !mirrorOn() {
		return nil
	}
	root := assetsRoot(true)
	if root == "" {
		return nil
	}
	put := func(name string, data []byte) {
		if writeFileAtomic(filepath.Join(root, name), data) == nil {
			restored = append(restored, name)
		}
	}
	_, hasGame := readProgressFile(filepath.Join(root, "progress.json"))
	if !hasGame {
		if data, err := userDirRead("progress.json"); err == nil {
			if _, signed, err := decodeProgress(data, false); err == nil && signed { // the same check as a save of assets/
				put("progress.json", data)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "settings.json")); os.IsNotExist(err) {
		if data, err := userDirRead("settings.json"); err == nil {
			var raw map[string]json.RawMessage
			if json.Unmarshal(data, &raw) == nil && len(raw) > 0 {
				put("settings.json", data)
			}
		}
	}
	cur, err := os.ReadFile(filepath.Join(root, "language.json"))
	missing := os.IsNotExist(err)
	if missing || (err == nil && !hasGame && langDefault(cur)) {
		if data, e := userDirRead("language.json"); e == nil && langValid(data) && (missing || !langDefault(data)) {
			put("language.json", data)
		}
	}
	return restored
}
