package game

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// crashEnv: a temp folder for crash.txt and the state of the session put back when the test ends. The Go runtime is
// never armed here (only Main does that): the tests look at the file handling.
func crashEnv(t *testing.T) (dir, path string) {
	t.Helper()
	prev, pt, pg := crash, crashTestIn, crashGoIn
	t.Cleanup(func() { crash, crashTestIn, crashGoIn = prev, pt, pg })
	crash = crashState{}
	dir = t.TempDir()
	return dir, filepath.Join(dir, crashFileName)
}

func crashStart(t *testing.T, dir string, at time.Time) {
	t.Helper()
	f := crashOpen(dir, at)
	if f == nil {
		t.Fatal("crash.txt could not be opened")
	}
	f.Close()
}

var crashT0 = time.Date(2026, 11, 30, 13, 5, 12, 0, time.Local)

// The header says the version, the system and the date, and nothing about the machine or its folders.
func TestCrashHeaderHasNoPersonalData(t *testing.T) {
	h := crashHeader(crashT0)
	for _, want := range []string{crashMark, versionLabel(), runtime.GOOS + "/" + runtime.GOARCH, "2026-11-30 13:05:12"} {
		if !strings.Contains(h, want) {
			t.Errorf("the header %q lacks %q", h, want)
		}
	}
	if strings.Count(h, "\n") != 1 || !strings.HasSuffix(h, "\n") {
		t.Errorf("the header is not one line: %q", h)
	}
	home, _ := os.UserHomeDir()
	host, _ := os.Hostname()
	wd, _ := os.Getwd()
	exe, _ := os.Executable()
	for _, bad := range []string{home, host, wd, filepath.Dir(exe), os.Getenv("USER"), os.Getenv("USERNAME")} {
		if len(bad) > 2 && strings.Contains(h, bad) {
			t.Errorf("the header carries %q", bad)
		}
	}
}

// A run that ends well leaves no crash.txt; one that fails keeps its report; reports are added, never overwritten.
func TestCrashFileAppendsAndCleanRunLeavesNothing(t *testing.T) {
	dir, path := crashEnv(t)
	// 1. a clean session: the file is there while it runs, and gone after
	crashStart(t, dir, crashT0)
	if got := string(mustRead(t, path)); got != crashHeader(crashT0) {
		t.Fatalf("while running: %q", got)
	}
	crashClose()
	if exists(path) {
		t.Fatalf("a clean run left crash.txt: %q", mustRead(t, path))
	}
	// 2. a session with a panic: the guard notes it and panics again with the same value
	crashStart(t, dir, crashT0)
	func() {
		defer func() {
			if r := recover(); r != "boom 1" {
				t.Errorf("the guard did not pass the panic on: %v", r)
			}
		}()
		func() {
			defer crashGuard("Update")
			panic("boom 1")
		}()
	}()
	crashClose() // what Main's deferred call does while the panic goes up: nothing
	first := string(mustRead(t, path))
	if !strings.HasPrefix(first, crashHeader(crashT0)) || !strings.Contains(first, "Update: boom 1") {
		t.Fatalf("the report of the panic: %q", first)
	}
	if !strings.Contains(first, "goroutine ") || !strings.Contains(first, "crashlog_test.go") {
		t.Errorf("with the runtime not armed the guard must write the stack itself: %q", first)
	}
	// 3. the next session is ADDED under it; it ends well, so only its own line goes
	t1 := crashT0.Add(time.Hour)
	crash = crashState{}
	crashStart(t, dir, t1)
	if got := string(mustRead(t, path)); got != first+crashHeader(t1) {
		t.Fatalf("the second session did not append: %q", got)
	}
	crashClose()
	if got := string(mustRead(t, path)); got != first {
		t.Fatalf("the clean second session changed the first report: %q", got)
	}
	// 4. a third one with an error of the loop: added too
	t2 := crashT0.Add(2 * time.Hour)
	crashStart(t, dir, t2)
	crashNote("RunGame", errors.New("no gráficos"))
	crashClose()
	got := string(mustRead(t, path))
	if !strings.HasPrefix(got, first+crashHeader(t2)) || !strings.Contains(got, "RunGame: no gráficos") {
		t.Fatalf("the third session: %q", got)
	}
	if strings.Count(got, crashMark) != 2 {
		t.Errorf("%d session lines, want 2", strings.Count(got, crashMark))
	}
}

// A session that was killed leaves its bare header: the next start drops it. Sessions with a report stay.
func TestCrashTidyDropsBareHeaders(t *testing.T) {
	h0, h1, h2 := crashHeader(crashT0), crashHeader(crashT0.Add(time.Minute)), crashHeader(crashT0.Add(2*time.Minute))
	rep := h0 + "panic: x\n\ngoroutine 1 [running]:\nmain.main()\n"
	for name, c := range map[string][2]string{
		"only a bare header":      {h0, ""},
		"two bare headers":        {h0 + h1, ""},
		"report + bare header":    {rep + h1, rep},
		"report + two bare":       {rep + h1 + h2, rep},
		"report":                  {rep, rep},
		"bare header then report": {h1 + rep, h1 + rep}, // only the bare ones at the END are sure to be dead sessions
		"empty":                   {"", ""},
		"foreign text":            {"hola\n", "hola\n"},
	} {
		if got := string(crashTidied([]byte(c[0]))); got != c[1] {
			t.Errorf("%s: %q, want %q", name, got, c[1])
		}
	}
	// through the file: a start after a killed session leaves one header only, and a clean end leaves nothing
	dir, path := crashEnv(t)
	os.WriteFile(path, []byte(h0), 0o644)
	crashStart(t, dir, crashT0.Add(time.Hour))
	if got := string(mustRead(t, path)); got != crashHeader(crashT0.Add(time.Hour)) {
		t.Fatalf("after a killed session: %q", got)
	}
	crashClose()
	if exists(path) {
		t.Error("the file of a killed session and a clean one was not removed")
	}
	// crashDropHeader takes only its own bare line
	if got := string(crashDropHeader([]byte(rep+h1+h2), h1)); got != rep+h2 {
		t.Errorf("drop of a middle bare header: %q", got)
	}
	if got := string(crashDropHeader([]byte(rep+h1), h0)); got != rep+h1 {
		t.Errorf("a header with a report under it was dropped: %q", got)
	}
}

// The file has a size limit: past it the oldest reports go, whole, and the newest stay.
func TestCrashFileIsCapped(t *testing.T) {
	var all []byte
	var last string
	n := 0
	for len(all) <= crashMaxBytes+50_000 {
		h := crashHeader(crashT0.Add(time.Duration(n) * time.Minute))
		last = h + "panic: report number " + strings.Repeat("x", 3000) + "\n"
		all = append(all, last...)
		n++
	}
	out := crashTidied(all)
	if len(out) > crashKeepBytes+len(crashCutNote) || len(out) < crashKeepBytes/2 {
		t.Fatalf("%d bytes kept of %d (limit %d, keep %d)", len(out), len(all), crashMaxBytes, crashKeepBytes)
	}
	if !bytes.HasPrefix(out, []byte(crashCutNote+crashMark)) {
		t.Errorf("the cut file does not start at a report: %q", out[:120])
	}
	if !bytes.HasSuffix(out, []byte(last)) {
		t.Error("the newest report was lost")
	}
	if small := all[:crashMaxBytes/2]; len(crashTidied(small)) != len(small) {
		t.Error("a file under the limit was cut")
	}
	// one huge report: its end is kept
	huge := []byte(crashHeader(crashT0) + strings.Repeat("line of a very long trace\n", 20_000))
	if out := crashTidied(huge); len(out) > crashKeepBytes+len(crashCutNote) || !bytes.HasPrefix(out, []byte(crashCutNote+"line of")) {
		t.Errorf("a huge report: %d bytes kept", len(out))
	}
	// through the file
	dir, path := crashEnv(t)
	os.WriteFile(path, all, 0o644)
	crashStart(t, dir, crashT0)
	if st, _ := os.Stat(path); st == nil || st.Size() > int64(crashKeepBytes+len(crashCutNote)+200) {
		t.Errorf("the file was not cut at the start: %v", st)
	}
	crashClose()
	if !bytes.HasSuffix(mustRead(t, path), []byte(last)) {
		t.Error("after a clean session the newest report is not the end of the file")
	}
}

// A folder that cannot be written: no file, no panic, and the guard still passes the panic on.
func TestCrashUnwritableFolder(t *testing.T) {
	crashEnv(t)
	blocker := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocker, []byte("x"), 0o644)
	if f := crashOpen(filepath.Join(blocker, "sub"), crashT0); f != nil {
		f.Close()
		t.Fatal("crash.txt opened inside a file")
	}
	if crash.path != "" {
		t.Error("a session file was noted for a folder that cannot be written")
	}
	crashNote("x", errors.New("y")) // nothing to write to: nothing happens
	crashClose()
	defer func() {
		if r := recover(); r != "boom 2" {
			t.Errorf("without a file the guard did not pass the panic on: %v", r)
		}
	}()
	func() {
		defer crashGuard("Draw")
		panic("boom 2")
	}()
}

type crashPlainGame struct{ updates, draws int }

func (p *crashPlainGame) Update() error              { p.updates++; return nil }
func (p *crashPlainGame) Draw(*ebiten.Image)         { p.draws++ }
func (p *crashPlainGame) Layout(w, h int) (int, int) { return 960, 540 }

// The guarded game offers what the game offers (its own final screen: whole-number scaling), passes every call on,
// and -crashtest panics in Update after a few frames with a report in crash.txt.
func TestCrashWrapKeepsTheGame(t *testing.T) {
	dir, path := crashEnv(t)
	if _, ok := wrapCrash(&Game{}).(ebiten.FinalScreenDrawer); !ok {
		t.Error("the guarded game lost DrawFinalScreen (the picture would be scaled by fractions)")
	}
	if _, ok := wrapCrash(&benchGame{Game: &Game{}}).(ebiten.FinalScreenDrawer); !ok {
		t.Error("the guarded benchmark game lost DrawFinalScreen")
	}
	p := &crashPlainGame{}
	w := wrapCrash(p)
	if _, ok := w.(ebiten.FinalScreenDrawer); ok {
		t.Error("the guarded game offers a final screen the game does not have")
	}
	if err := w.Update(); err != nil || p.updates != 1 {
		t.Errorf("Update not passed on: %v %d", err, p.updates)
	}
	w.Draw(nil)
	if lw, lh := w.Layout(1, 1); p.draws != 1 || lw != 960 || lh != 540 {
		t.Errorf("Draw / Layout not passed on: %d %d %d", p.draws, lw, lh)
	}
	crashStart(t, dir, crashT0)
	crashTestIn = 3
	frames := 0
	func() {
		defer func() {
			if r := recover(); r == nil || !strings.Contains(r.(string), "crashtest") {
				t.Errorf("-crashtest did not panic: %v", r)
			}
		}()
		for i := 0; i < 10; i++ {
			frames++
			w.Update()
		}
	}()
	if frames != 3 {
		t.Errorf("the test panic came at frame %d, want 3", frames)
	}
	if got := string(mustRead(t, path)); !strings.Contains(got, "Update: crashtest") {
		t.Errorf("no report of the test panic: %q", got)
	}
}

// The paths that leave on purpose go through exitClean, so a capture or a benchmark leaves no bare header.
func TestCrashNoPlainExitInTheGame(t *testing.T) {
	files, _ := globSrc("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "crashlog.go" {
			continue
		}
		src, _ := readSrcOrDie(f)
		if bytes.Contains(src, []byte("os.Exit(")) {
			t.Errorf("%s calls os.Exit: use exitClean (crashlog.go) so the session line of crash.txt is taken back", f)
		}
	}
	src, _ := readSrcOrDie("main.go")
	for _, want := range []string{"crashInstall(", "defer crashClose()", `defer crashGuard("Main")`, "wrapCrash(rg)", "crashNote("} {
		if !bytes.Contains(src, []byte(want)) {
			t.Errorf("main.go lacks %s", want)
		}
	}
}
