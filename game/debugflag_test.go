package game

import (
	"os"
	"path/filepath"
	"testing"
)

// an empty debug.flag next to progress.json offers the DEBUG row; nothing else does, and nothing is saved.
func TestDebugFlagFile(t *testing.T) {
	snapshotGlobals(t)
	dir := t.TempDir()
	if debugFlagIn(dir) {
		t.Fatal("no file, no flag")
	}
	if err := os.WriteFile(filepath.Join(dir, "debug.flag"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !debugFlagIn(dir) {
		t.Fatal("the empty file is the flag")
	}
	prev := debugFlagForce
	t.Cleanup(func() { debugFlagForce = prev })
	g := &Game{}
	debugFlagForce = -1
	if g.debugAvail() {
		t.Error("without the file nor the code the row is hidden")
	}
	debugFlagForce = 1
	if !g.debugAvail() {
		t.Error("with the file the row is offered")
	}
	if g.progress.DebugPrize != 0 {
		t.Error("the shortcut never touches the save")
	}
}
