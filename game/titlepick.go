package game

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// ---------------------------------------------------------------------------
// Which of the 30 titles opens the program (title_variants.go).
//
// A random one every time the game is opened, never the one of the last time. Only the NUMBER of the last one is kept, in its
// own file next to settings.json and progress.json (assets/last_title.json): it is personal data, so scripts/build.sh keeps
// it out of the zips. Without the file (first run, a read-only folder, a broken file) the pick is simply random.
// The dice can be replaced (titleRand) and the file moved (titleFileOverride) so the tests are repeatable and never touch
// the real one; -titlevar N forces one (titleForce) and then nothing is read or saved.
// ---------------------------------------------------------------------------

const lastTitleFile = "last_title.json"

var (
	titleForce        int                                       // -titlevar N (1..titleVariantN): this one, nothing saved
	titleRand         = func(n int) int { return rand.Intn(n) } // the dice: 0..n-1
	titleFileOverride string                                    // the tests point the file to a temporary one
)

// lastTitlePath: where the number of the last title lives ("" = nowhere: no assets folder, or a test without its own file).
func lastTitlePath() string {
	if titleFileOverride != "" {
		return titleFileOverride
	}
	if testing.Testing() || noAssets {
		return ""
	}
	root := assetsRoot(false)
	if root == "" {
		return ""
	}
	return filepath.Join(root, lastTitleFile)
}

type lastTitleData struct {
	Last int `json:"last"`
}

// loadLastTitle: the number of the last title shown, or 0 when there is none (no file, unreadable, nonsense).
func loadLastTitle() int {
	p := lastTitlePath()
	if p == "" {
		return 0
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return 0
	}
	var d lastTitleData
	if json.Unmarshal(b, &d) != nil || d.Last < 1 || d.Last > titleVariantN {
		return 0
	}
	return d.Last
}

// saveLastTitle: remember v. A failure is ignored (the next pick is just random).
func saveLastTitle(v int) {
	p := lastTitlePath()
	if p == "" || progressFrozen {
		return
	}
	b, _ := json.Marshal(lastTitleData{v})
	os.WriteFile(p, b, 0o644)
}

// pickTitleVariant: a title 1..titleVariantN that is not `last` (0 or out of range: any). rnd(n) gives 0..n-1.
func pickTitleVariant(last int, rnd func(int) int) int {
	if last < 1 || last > titleVariantN {
		return clampI(rnd(titleVariantN), 0, titleVariantN-1) + 1
	}
	v := clampI(rnd(titleVariantN-1), 0, titleVariantN-2) + 1
	if v >= last {
		v++
	}
	return v
}

// chooseTitleVariant: the title of this run: the forced one, or a new random one that is remembered.
func chooseTitleVariant() int {
	if titleForce >= 1 && titleForce <= titleVariantN {
		return titleForce
	}
	v := pickTitleVariant(loadLastTitle(), titleRand)
	saveLastTitle(v)
	return v
}
