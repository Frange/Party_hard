package game

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// crash.txt (v1.9.207): what the game leaves behind when it dies.
//
// The Windows program has no console (-H=windowsgui): a panic closed the window and left nothing to send. Now every
// run opens crash.txt NEXT TO THE PROGRAM (next to the .app on macOS; if that folder cannot be written and it is a
// normal run, in the user folder of userdir.go) and:
//
//   - writes ONE header line of the session at its end (the file is never overwritten):
//     ==== Party Rock! v.X.Y.Z | windows/amd64 | sesión/session 2026-11-30 13:05:12 ====
//   - hands the file to the Go runtime (debug.SetCrashOutput, traceback "all"): ANY fatal crash, in whatever goroutine
//     (a panic nobody recovers, a runtime fatal error), is written under that line by the runtime itself;
//   - the panics of the game loop (Update / Draw: they do not run in the main goroutine) and of Main pass first through
//     crashGuard, which adds a line with the exact time and the place and panics again with the same value, so the
//     runtime trace follows. If the runtime could not be given the file, crashGuard writes the stack itself;
//   - an error that ends the loop (RunGame) is noted too (crashNote).
//
// A session that ends well takes its header line back (crashClose; exitClean for the debug paths that call os.Exit), so a
// game that never fails leaves no crash.txt. A session killed from outside leaves its bare header; the next start drops
// it (crashTidied), which also cuts the file to its newest reports when it grows past crashMaxBytes.
//
// What is written: the version, the system (GOOS/GOARCH), dates and the trace. No user name, no folder: the program is
// built with -trimpath, so the trace has module paths only ("partyhardy/game/x.go").
//
// -crashtest panics in Update after a few frames, -crashgo in a goroutine of its own, to see all this work.
// The tests never arm the runtime (crashInstall is only called by Main).
// ---------------------------------------------------------------------------

const (
	crashFileName  = "crash.txt"
	crashMaxBytes  = 256 << 10           // a bigger file loses its oldest reports when the program starts
	crashKeepBytes = 128 << 10           // what is kept of it then (whole reports, the newest)
	crashMark      = "==== Party Rock! " // every session starts with a line that begins like this
	crashCutNote   = "[... informes más antiguos recortados / older reports cut ...]\n"
	crashTestAfter = 20 // frames before the panic of -crashtest / -crashgo
)

type crashState struct {
	path    string // the file of this session ("" = none)
	header  string // the line this session wrote
	existed bool   // the file was there before this session
	armed   bool   // the Go runtime writes its fatal traces to it
	dirty   bool   // this session reported something: its header stays
}

var (
	crash   crashState
	crashMu sync.Mutex
)

// crashTestIn / crashGoIn: frames left before the test panic in Update / in another goroutine (0 = off).
var crashTestIn, crashGoIn int

// crashHeader: the line of a session that starts now.
func crashHeader(now time.Time) string {
	return fmt.Sprintf("%s%s | %s/%s | sesión/session %s ====\n", crashMark, versionLabel(), runtime.GOOS, runtime.GOARCH, now.Format("2006-01-02 15:04:05"))
}

// crashLastMark: where the last session line of data starts (-1: none).
func crashLastMark(data []byte) int {
	i := bytes.LastIndex(data, []byte("\n"+crashMark))
	if i >= 0 {
		return i + 1
	}
	if bytes.HasPrefix(data, []byte(crashMark)) {
		return 0
	}
	return -1
}

// crashTidied: data without the bare headers at its end (sessions that were killed: nothing was reported) and, when
// it is over crashMaxBytes, cut to its newest reports.
func crashTidied(data []byte) []byte {
	for {
		i := crashLastMark(data)
		if i < 0 {
			break
		}
		rest := data[i:]
		nl := bytes.IndexByte(rest, '\n')
		if nl >= 0 && len(bytes.TrimSpace(rest[nl:])) > 0 {
			break // something was reported under it
		}
		data = data[:i]
	}
	if len(data) <= crashMaxBytes {
		return data
	}
	tail := data[len(data)-crashKeepBytes:]
	if i := bytes.Index(tail, []byte("\n"+crashMark)); i >= 0 {
		tail = tail[i+1:] // from the start of a report
	} else if i := bytes.IndexByte(tail, '\n'); i >= 0 {
		tail = tail[i+1:] // one huge report: its end
	}
	return append([]byte(crashCutNote), tail...)
}

// crashDropHeader: data without the session line header when nothing was written under it (before the next session
// line or the end of the file).
func crashDropHeader(data []byte, header string) []byte {
	i := bytes.LastIndex(data, []byte(header))
	if i < 0 || (i > 0 && data[i-1] != '\n') {
		return data
	}
	rest := data[i+len(header):]
	end := len(rest)
	if j := bytes.Index(rest, []byte(crashMark)); j >= 0 && (j == 0 || rest[j-1] == '\n') {
		end = j
	}
	if len(bytes.TrimSpace(rest[:end])) > 0 {
		return data
	}
	return append(append([]byte(nil), data[:i]...), rest[end:]...)
}

// crashOpen prepares crash.txt in dir for this session: tidies it, appends the header and returns the file open for
// appending (the caller closes it). nil: the folder cannot be written. It never arms the runtime.
func crashOpen(dir string, now time.Time) *os.File {
	path := filepath.Join(dir, crashFileName)
	existed := false
	if data, err := os.ReadFile(path); err == nil {
		existed = true
		if out := crashTidied(data); len(out) != len(data) {
			if len(out) == 0 {
				existed = os.Remove(path) != nil
			} else {
				os.WriteFile(path, out, 0o644) // in place: another program of the game may hold it open
			}
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	h := crashHeader(now)
	if _, err := f.WriteString(h); err != nil {
		f.Close()
		if !existed {
			os.Remove(path)
		}
		return nil
	}
	crashMu.Lock()
	crash = crashState{path: path, header: h, existed: existed}
	crashMu.Unlock()
	return f
}

// crashExeDir: the folder of the program (of the .app on macOS, where assets/ lives too).
func crashExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	d := filepath.Dir(exe)
	if strings.Contains(d, ".app/Contents/MacOS") {
		d = filepath.Join(d, "..", "..", "..")
	}
	return filepath.Clean(d)
}

// crashInstall: called by Main as soon as the flags are read. debugRun (a debug / capture flag): only the folder of the
// program is tried, never the user folder.
func crashInstall(debugRun bool) {
	var dirs []string
	if d := crashExeDir(); d != "" {
		dirs = append(dirs, d)
	}
	if !debugRun {
		if d := userDirAllowed(); d != "" && os.MkdirAll(d, 0o755) == nil {
			dirs = append(dirs, d)
		}
	}
	for _, d := range dirs {
		f := crashOpen(d, time.Now())
		if f == nil {
			continue
		}
		debug.SetTraceback("all")
		armed := debug.SetCrashOutput(f, debug.CrashOptions{}) == nil // the runtime keeps its own duplicate of the file
		f.Close()
		crashMu.Lock()
		crash.armed = armed
		crashMu.Unlock()
		return
	}
}

// crashAppend adds text to the file of the session and keeps its header for good.
func crashAppend(text string) {
	crashMu.Lock()
	defer crashMu.Unlock()
	if crash.path == "" {
		return
	}
	crash.dirty = true // even if this line cannot be written: crashClose must leave the file (and the runtime) alone
	f, err := os.OpenFile(crash.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	f.WriteString(text)
	f.Close()
}

func crashStamp() string { return time.Now().Format("2006-01-02 15:04:05") }

// crashReport notes a panic: when and where; with the runtime not armed, the stack too.
func crashReport(where string, r any) {
	crashMu.Lock()
	armed := crash.armed
	crashMu.Unlock()
	text := fmt.Sprintf("[%s] pánico en / panic in %s: %v\n", crashStamp(), where, r)
	if !armed {
		text += string(debug.Stack()) + "\n"
	}
	crashAppend(text)
}

// crashNote notes an error that ends the program without a panic.
func crashNote(where string, err error) {
	crashAppend(fmt.Sprintf("[%s] error en / error in %s: %v\n", crashStamp(), where, err))
}

// crashGuard: deferred at the top of Main and of every entry of the game loop. A panic is noted and goes on as it
// was: the program still dies of it, and the runtime writes its trace.
func crashGuard(where string) {
	if r := recover(); r != nil {
		crashReport(where, r)
		panic(r)
	}
}

// crashClose: the session ends well: its header line is taken back (and the file with it, when it was only that).
func crashClose() {
	crashMu.Lock()
	c := crash
	if c.path == "" || c.dirty {
		crashMu.Unlock()
		return
	}
	crash = crashState{}
	crashMu.Unlock()
	if c.armed {
		debug.SetCrashOutput(nil, debug.CrashOptions{})
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	out := crashDropHeader(data, c.header)
	switch {
	case len(out) == len(data): // something was written under it: it stays
	case len(out) == 0 && !c.existed:
		os.Remove(c.path)
	default:
		os.WriteFile(c.path, out, 0o644)
	}
}

// exitClean: os.Exit for the paths that leave on purpose (captures, benchmarks, lists): no bare header is left.
func exitClean(code int) {
	crashClose()
	os.Exit(code)
}

// ---- the game loop --------------------------------------------------------------------------------------------------

// crashGame guards the entries of the game loop.
type crashGame struct{ ebiten.Game }

func (c *crashGame) Update() error {
	defer crashGuard("Update")
	crashTestTick()
	return c.Game.Update()
}

func (c *crashGame) Draw(screen *ebiten.Image) {
	defer crashGuard("Draw")
	c.Game.Draw(screen)
}

func (c *crashGame) Layout(w, h int) (int, int) {
	defer crashGuard("Layout")
	return c.Game.Layout(w, h)
}

// crashGameFS: the same for a game that draws its own final screen (finalscreen.go): the wrapper must keep offering it.
type crashGameFS struct {
	crashGame
	fs ebiten.FinalScreenDrawer
}

func (c *crashGameFS) DrawFinalScreen(screen ebiten.FinalScreen, off *ebiten.Image, geoM ebiten.GeoM) {
	defer crashGuard("DrawFinalScreen")
	c.fs.DrawFinalScreen(screen, off, geoM)
}

// wrapCrash: the game with its loop guarded; it offers exactly the optional methods the game offers.
func wrapCrash(g ebiten.Game) ebiten.Game {
	if fs, ok := g.(ebiten.FinalScreenDrawer); ok {
		return &crashGameFS{crashGame{g}, fs}
	}
	return &crashGame{g}
}

// crashTestTick: -crashtest / -crashgo: the panic asked for, a few frames in.
func crashTestTick() {
	if crashGoIn > 0 {
		if crashGoIn--; crashGoIn == 0 {
			go func() { panic("crashtest: pánico de prueba en otra goroutine (-crashgo)") }()
		}
	}
	if crashTestIn > 0 {
		if crashTestIn--; crashTestIn == 0 {
			panic("crashtest: pánico de prueba (-crashtest)")
		}
	}
}
