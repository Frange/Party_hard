package game

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// Everything here runs against a local fake server and temporary folders: no network, nothing of the repo or the player.

func updTestSum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func updTestZip(t *testing.T, files map[string]string, links ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	var names []string
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		h := &zip.FileHeader{Name: n, Method: zip.Deflate}
		mode := fs.FileMode(0o644)
		if strings.Contains(n, "/MacOS/") || strings.HasSuffix(n, ".exe") {
			mode = 0o755
		}
		for _, l := range links {
			if l == n {
				mode = fs.ModeSymlink | 0o777
			}
		}
		h.SetMode(mode)
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(files[n]))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func updTestWrite(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for n, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// updTestTree: every file of dir with its content.
func updTestTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			r, _ := filepath.Rel(dir, p)
			out[filepath.ToSlash(r)] = string(b)
		}
		return nil
	})
	return out
}

func updTestList(files map[string]string) string {
	var b strings.Builder
	for n, body := range files {
		fmt.Fprintf(&b, "%s  %s\n", updTestSum([]byte(body)), n)
	}
	return b.String()
}

var updTestOld = map[string]string{
	"VERSION.txt":                              "Party Rock! v1.9.210\n",
	"LEEME.txt":                                "old readme",
	"PartyRock.exe":                            "old exe",
	"PartyRock.app/Contents/MacOS/PartyRock":   "old binary",
	"PartyRock.app/Contents/Info.plist":        "old plist",
	"PartyRock.app/Contents/Resources/old.txt": "gone in the new app",
	"assets/sprites/a.png":                     "old a",
	"assets/sprites/edited.png":                "old edited",
	"assets/sprites/retired.png":               "retired",
	"assets/sprites/retired_edited.png":        "retired too",
	"assets/language.json":                     `{"lang":"es"}`,
	"music/1_song.mp3":                         "old song",
}

// what the player has on top of the release: his data, his edits and his own files
var updTestPlayer = map[string]string{
	"assets/progress.json":              "MY SAVE",
	"assets/progress.json.bak":          "MY BACKUP",
	"assets/settings.json":              "MY SETTINGS",
	"assets/language.json":              "MY LANGUAGE",
	"assets/last_title.json":            "MY TITLE",
	"assets/editor_prefs.json":          "MY PREFS",
	"crash.txt":                         "MY CRASH",
	"imports/photo.png":                 "MY PHOTO",
	"assets/sprites/edited.png":         "MY ART",
	"assets/sprites/retired_edited.png": "MY OTHER ART",
	"assets/sprites/mine.png":           "MINE",
	"assets/sprites/b.png":              "MY OWN B",
	"music/1_song.mp3":                  "MY SONG",
	"music/my own.mp3":                  "MY MUSIC",
}

var updTestNew = map[string]string{
	"VERSION.txt":                            "Party Rock! v1.9.211\n",
	"LEEME.txt":                              "new readme",
	"PartyRock.exe":                          "new exe",
	"PartyRock.app/Contents/MacOS/PartyRock": "new binary",
	"PartyRock.app/Contents/Info.plist":      "new plist",
	"assets/sprites/a.png":                   "new a",
	"assets/sprites/b.png":                   "new b",
	"assets/sprites/c.png":                   "new c",
	"assets/sprites/edited.png":              "new edited",
	"assets/language.json":                   `{"lang":"es","new":1}`,
	"assets/progress.json":                   "A RELEASE MUST NEVER WIN THIS",
	"imports/photo.png":                      "NOR THIS",
	"music/1_song.mp3":                       "new song",
}

func updTestInstall(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	updTestWrite(t, dir, updTestOld)
	updTestWrite(t, dir, map[string]string{updFilesList: updTestList(updTestOld)})
	updTestWrite(t, dir, updTestPlayer)
	return dir
}

type updTestServer struct {
	*httptest.Server
	tag      string
	draft    bool
	pre      bool
	none     bool
	zip      []byte
	sums     string // "" = no SHA256SUMS asset
	hits     []string
	agent    string
	cutZip   bool
	zipName  string
	redirect string
}

func updTestServe(t *testing.T) (*updTestServer, *updClient) {
	t.Helper()
	files := map[string]string{}
	for n, b := range updTestNew {
		files["mac/"+n] = b
	}
	files["mac/"+updFilesList] = updTestList(updTestNew)
	s := &updTestServer{tag: "v1.9.211", zip: updTestZip(t, files), zipName: "PartyRock-Mac.zip"}
	s.sums = updTestSum(s.zip) + "  " + s.zipName + "\n"
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.hits, s.agent = append(s.hits, r.URL.Path), r.UserAgent()
		switch r.URL.Path {
		case "/latest":
			if s.none {
				http.NotFound(w, r)
				return
			}
			assets := []updAsset{{s.zipName, s.URL + "/zip", int64(len(s.zip))}}
			if s.sums != "" {
				assets = append(assets, updAsset{updSumsName, s.URL + "/sums", int64(len(s.sums))})
			}
			json.NewEncoder(w).Encode(map[string]any{"tag_name": s.tag, "draft": s.draft, "prerelease": s.pre, "assets": assets})
		case "/zip":
			if s.redirect != "" {
				http.Redirect(w, r, s.redirect, http.StatusFound)
				return
			}
			w.Header().Set("Content-Length", fmt.Sprint(len(s.zip)))
			if s.cutZip {
				w.Write(s.zip[:len(s.zip)/2])
				return
			}
			w.Write(s.zip)
		case "/sums":
			fmt.Fprint(w, s.sums)
		}
	}))
	t.Cleanup(s.Close)
	host := strings.TrimPrefix(s.URL, "http://")
	return s, newUpdClient(s.URL+"/latest", func(u *url.URL) bool { return u.Host == host })
}

func updTestLatest(t *testing.T, c *updClient) *updRelease {
	t.Helper()
	rel, err := c.latest(context.Background(), "1.9.210", "PartyRock-Mac.zip")
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

func TestUpdateVersionsAndAddresses(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v1.9.210", "1.9.99", true}, {"1.10.0", "1.9.999", true}, {"v2.0.0", "1.9.210", true},
		{"1.9.210", "1.9.210", false}, {"1.9.99", "1.9.210", false}, {"nightly", "1.9.210", false}, {"v1.9", "1.0.0", false},
	} {
		if got := updNewer(c.a, c.b); got != c.want {
			t.Errorf("updNewer(%q, %q) = %v", c.a, c.b, got)
		}
	}
	for addr, want := range map[string]bool{
		updAPI: true, "https://github.com/Frange/Party_hard/releases/download/v1/x.zip": true,
		"https://release-assets.githubusercontent.com/x": true, "https://objects.githubusercontent.com/x": true,
		"http://github.com/x": false, "https://github.com.evil.com/x": false, "https://evilgithubusercontent.com/x": false,
		"https://user@github.com/x": false, "https://github.com:8443/x": false, "file:///etc/passwd": false,
	} {
		u, _ := url.Parse(addr)
		if got := updAllowedURL(u); got != want {
			t.Errorf("updAllowedURL(%s) = %v", addr, got)
		}
	}
}

func TestUpdateCheckOffersOnlyNewerReleases(t *testing.T) {
	s, c := updTestServe(t)
	if rel := updTestLatest(t, c); rel == nil || rel.Version != "1.9.211" || rel.Zip.URL == "" || rel.Sums.URL == "" {
		t.Fatalf("newer release not offered: %+v", rel)
	}
	if s.agent != "PartyRock" {
		t.Errorf("User-Agent %q", s.agent)
	}
	for name, set := range map[string]func(){
		"no release": func() { s.none = true }, "same": func() { s.tag = "v1.9.210" }, "older": func() { s.tag = "v1.9.99" },
		"draft": func() { s.draft = true }, "prerelease": func() { s.pre = true }, "no zip of this platform": func() { s.zipName = "other.zip" },
	} {
		s.none, s.tag, s.draft, s.pre, s.zipName = false, "v1.9.211", false, false, "PartyRock-Mac.zip"
		set()
		if rel := updTestLatest(t, c); rel != nil {
			t.Errorf("%s: offered %+v", name, rel)
		}
	}
	// offline: silent, nothing shown
	s.Close()
	u := &updater{client: c}
	u.check("1.9.210", "PartyRock-Mac.zip", "")
	if u.phase != updOff {
		t.Error("offline shows a window")
	}
}

func TestUpdateSkippedVersionIsSilent(t *testing.T) {
	_, c := updTestServe(t)
	u := &updater{client: c}
	u.check("1.9.210", "PartyRock-Mac.zip", "1.9.211")
	if u.phase != updOff {
		t.Error("a skipped version is announced")
	}
	u.check("1.9.210", "PartyRock-Mac.zip", "1.9.200")
	if u.phase != updAsk || u.sel != 1 {
		t.Errorf("phase %v sel %d: want the question with the cursor on AHORA NO", u.phase, u.sel)
	}
}

func TestUpdateInstallKeepsThePlayersFiles(t *testing.T) {
	_, c := updTestServe(t)
	dir := updTestInstall(t)
	var last int64
	installing := false
	if err := c.install(context.Background(), updTestLatest(t, c), dir, func(d, _ int64) { last = d }, func() { installing = true }); err != nil {
		t.Fatal(err)
	}
	if last == 0 || !installing {
		t.Error("no progress or no install notice")
	}
	got := updTestTree(t, dir)
	want := map[string]string{}
	for n, b := range updTestPlayer {
		want[n] = b
	}
	for _, n := range []string{"VERSION.txt", "LEEME.txt", "PartyRock.exe", "PartyRock.app/Contents/MacOS/PartyRock",
		"PartyRock.app/Contents/Info.plist", "assets/sprites/a.png", "assets/sprites/c.png"} {
		want[n] = updTestNew[n]
	}
	want[updFilesList] = got[updFilesList] // map order
	if !strings.Contains(got[updFilesList], updTestSum([]byte("new c"))) {
		t.Error("the list of installed files is not the new one")
	}
	for n, b := range want {
		if got[n] != b {
			t.Errorf("%s = %q, want %q", n, got[n], b)
		}
	}
	for _, n := range []string{"assets/sprites/retired.png", "PartyRock.app/Contents/Resources/old.txt"} {
		if _, ok := got[n]; ok {
			t.Errorf("%s should be gone", n)
		}
	}
	if st, err := os.Stat(filepath.Join(dir, "PartyRock.app/Contents/MacOS/PartyRock")); err != nil || st.Mode().Perm()&0o100 == 0 {
		t.Error("the program lost its execute permission", err)
	}
	updCleanup(dir, time.Now())
	if _, err := os.Stat(filepath.Join(dir, updWorkName)); err == nil {
		t.Error(".update left after the next start")
	}
}

func TestUpdateWithoutFileListNeverOverwritesAssets(t *testing.T) {
	_, c := updTestServe(t)
	dir := updTestInstall(t)
	os.Remove(filepath.Join(dir, updFilesList))
	if err := c.install(context.Background(), updTestLatest(t, c), dir, nil, nil); err != nil {
		t.Fatal(err)
	}
	got := updTestTree(t, dir)
	if got["assets/sprites/a.png"] != "old a" || got["assets/sprites/retired.png"] != "retired" || got["PartyRock.exe"] != "new exe" || got["assets/sprites/c.png"] != "new c" {
		t.Errorf("a %q retired %q exe %q c %q", got["assets/sprites/a.png"], got["assets/sprites/retired.png"], got["PartyRock.exe"], got["assets/sprites/c.png"])
	}
}

// a refused or broken package leaves the folder exactly as it was
func TestUpdateRefusedPackagesChangeNothing(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
		set  func(s *updTestServer)
	}{
		{"wrong sha", errUpdSum, func(s *updTestServer) { s.sums = strings.Repeat("0", 64) + "  PartyRock-Mac.zip\n" }},
		{"no SHA256SUMS", errUpdSum, func(s *updTestServer) { s.sums = "" }},
		{"zip not listed", errUpdSum, func(s *updTestServer) { s.sums = updTestSum(s.zip) + "  other.zip\n" }},
		{"cut download", errUpdNet, func(s *updTestServer) { s.cutZip = true }},
		{"redirect elsewhere", errUpdNet, func(s *updTestServer) { s.redirect = "http://example.invalid/x" }},
		{"zip slip", errUpdPackage, func(s *updTestServer) {
			s.zip = updTestZip(t, map[string]string{"mac/VERSION.txt": "Party Rock! v1.9.211", "mac/../../evil": "x"})
		}},
		{"absolute path", errUpdPackage, func(s *updTestServer) {
			s.zip = updTestZip(t, map[string]string{"VERSION.txt": "Party Rock! v1.9.211", "/tmp/evil": "x"})
		}},
		{"windows path", errUpdPackage, func(s *updTestServer) {
			s.zip = updTestZip(t, map[string]string{"VERSION.txt": "Party Rock! v1.9.211", `..\evil`: "x"})
		}},
		{"link", errUpdPackage, func(s *updTestServer) {
			s.zip = updTestZip(t, map[string]string{"VERSION.txt": "Party Rock! v1.9.211", "assets/out": "/etc"}, "assets/out")
		}},
		{"not a release", errUpdPackage, func(s *updTestServer) { s.zip = updTestZip(t, map[string]string{"hello": "x"}) }},
	} {
		s, c := updTestServe(t)
		tc.set(s)
		if tc.want == errUpdPackage {
			s.sums = updTestSum(s.zip) + "  PartyRock-Mac.zip\n"
		}
		root := t.TempDir()
		dir := filepath.Join(root, "a", "game")
		updTestWrite(t, dir, updTestOld)
		before := updTestTree(t, root)
		err := c.install(context.Background(), updTestLatest(t, c), dir, nil, nil)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: error %v, want %v", tc.name, err, tc.want)
		}
		if after := updTestTree(t, root); fmt.Sprint(after) != fmt.Sprint(before) {
			t.Errorf("%s: the folder changed: %v", tc.name, after)
		}
		if _, err := os.Stat(filepath.Join(dir, updWorkName)); err == nil {
			t.Errorf("%s: .update left behind", tc.name)
		}
	}
}

func TestUpdateRollbackOnFailureHalfWay(t *testing.T) {
	_, c := updTestServe(t)
	rel := updTestLatest(t, c)
	t.Cleanup(func() { updRename = os.Rename })
	for fail := 1; fail < 40; fail++ {
		dir := updTestInstall(t)
		before := updTestTree(t, dir)
		n := 0
		updRename = func(a, b string) error {
			if n++; n == fail {
				return errors.New("disk on fire")
			}
			return os.Rename(a, b)
		}
		err := c.install(context.Background(), rel, dir, nil, nil)
		if err == nil {
			if fail < 5 {
				t.Fatalf("only %d renames: the failure is never reached", fail-1)
			}
			return
		}
		if !errors.Is(err, errUpdWrite) {
			t.Fatalf("rename %d: %v", fail, err)
		}
		if after := updTestTree(t, dir); fmt.Sprint(after) != fmt.Sprint(before) {
			t.Fatalf("rename %d: not restored:\n%v\n%v", fail, before, after)
		}
	}
	t.Fatal("never finished")
}

// the program dies in the middle: the next start puts everything back
func TestUpdateCutShortIsUndoneAtNextStart(t *testing.T) {
	dir := updTestInstall(t)
	before := updTestTree(t, dir)
	updTestWrite(t, dir, map[string]string{
		".update/journal.txt":              "mv\tPartyRock.exe\nadd\tassets/sprites/c.png\nmv\tassets/progress.json\n",
		".update/backup/PartyRock.exe":     "old exe",
		"PartyRock.exe":                    "new exe",
		"assets/sprites/c.png":             "new c",
		".update/new/assets/sprites/d.png": "d",
	})
	updCleanup(dir, time.Now()) // fresh: another copy of the program may be at it
	if _, err := os.Stat(filepath.Join(dir, updWorkName)); err != nil {
		t.Fatal("a running install was torn down")
	}
	updCleanup(dir, time.Now().Add(time.Hour))
	if after := updTestTree(t, dir); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("not restored:\n%v\n%v", before, after)
	}
}

func TestUpdateOnlyInAnInstalledCopy(t *testing.T) {
	d := t.TempDir()
	exe := filepath.Join(d, "PartyRock.app", "Contents", "MacOS", "PartyRock")
	if _, err := updGameDirOf(exe); err == nil {
		t.Error("a folder without VERSION.txt is accepted")
	}
	updTestWrite(t, d, map[string]string{"VERSION.txt": "Party Rock! v1.9.210\n"})
	if got, err := updGameDirOf(exe); err != nil || got != d {
		t.Errorf("mac: %q %v", got, err)
	}
	if got, err := updGameDirOf(filepath.Join(d, "PartyRock.exe")); err != nil || got != d {
		t.Errorf("windows: %q %v", got, err)
	}
	updTestWrite(t, d, map[string]string{"go.mod": "module x"})
	if _, err := updGameDirOf(exe); err == nil {
		t.Error("the source tree is accepted")
	}
}

func TestUpdateNeverChecksInTestsOrCaptures(t *testing.T) {
	if updMayCheck(true, false, "") || updMayCheck(false, true, "") || updMayCheck(false, false, "1") || !updMayCheck(false, false, "") {
		t.Error("updMayCheck")
	}
}

func TestUpdateSettingsKeys(t *testing.T) {
	prev, prevNo := settingsFileOverride, noAssets
	t.Cleanup(func() { settingsFileOverride, noAssets = prev, prevNo })
	settingsFileOverride, noAssets = filepath.Join(t.TempDir(), "settings.json"), false
	if !updCheckEnabled() || updSkipped() != "" {
		t.Fatal("defaults: check on, nothing skipped")
	}
	updPutSetting("update_skip", "1.9.211")
	updSetCheck(false)
	saveBindings() // the rest of the game saving its settings keeps them
	if updCheckEnabled() || updSkipped() != "1.9.211" {
		t.Errorf("lost: %v %q", updCheckEnabled(), updSkipped())
	}
	updSetCheck(true)
	if !updCheckEnabled() || updSkipped() != "" {
		t.Error("switching on forgets the skipped version")
	}
}

// the window over the main menu: keys / pad (navFake) and mouse; never starts a download by itself
func TestUpdatePopupControls(t *testing.T) {
	g := auditGame(t)
	prev, prevNo, prevC, prevM := settingsFileOverride, noAssets, mouseCursorFn, mouseClickFn
	off := mouseMenuOff
	t.Cleanup(func() {
		settingsFileOverride, noAssets, mouseCursorFn, mouseClickFn, mouseMenuOff = prev, prevNo, prevC, prevM, off
		navFake, upd = nil, updater{}
		auditReset(g)
	})
	settingsFileOverride, noAssets, mouseMenuOff = filepath.Join(t.TempDir(), "settings.json"), false, false
	mx, my, clicked := 0, 0, false
	mouseCursorFn = func() (int, int) { return mx, my }
	mouseClickFn = func() bool { return clicked }
	press := func(a Action) {
		navFake = map[Action]bool{a: true}
		g.tick++
		g.updatePopup()
		navFake = nil
	}
	ask := func() {
		upd = updater{phase: updAsk, sel: 1, rel: &updRelease{Version: "1.9.211"}}
		g.tick += 10
		navFake = map[Action]bool{actConfirm: true}
		if !g.updatePopup() || upd.phase != updAsk {
			t.Fatal("the first frame of the window must take no input")
		}
		navFake = nil
	}
	ask()
	press(actConfirm) // AHORA NO
	if upd.phase != updOff || updSkipped() != "" {
		t.Errorf("not now: %v %q", upd.phase, updSkipped())
	}
	ask()
	press(actBack)
	if upd.phase != updOff {
		t.Error("back does not close")
	}
	ask()
	press(actDown)
	press(actConfirm)
	if upd.phase != updOff || updSkipped() != "1.9.211" {
		t.Errorf("skip: %v %q", upd.phase, updSkipped())
	}
	ask()
	x, y, w, h := updButtonRect(1, 3)
	mx, my, clicked = int(x+w/2), int(y+h/2), true
	g.tick++
	g.updatePopup()
	clicked = false
	if upd.phase != updOff {
		t.Error("the mouse does not press AHORA NO")
	}
	if g.updatePopup() {
		t.Error("a closed window holds the menu")
	}
}

// texts inside the window, whole positions, not on top of each other, in both languages
func TestUpdatePopupLayout(t *testing.T) {
	g := auditGame(t)
	pu, pg := uiLang, gameLang
	t.Cleanup(func() { uiLang, gameLang, upd = pu, pg, updater{}; auditReset(g) })
	for _, lang := range []string{"es", "en"} {
		uiLang, gameLang = lang, lang
		for _, ph := range []updPhase{updAsk, updDown, updInst, updDone, updFailed} {
			for _, err := range []error{errUpdSum, errUpdPackage, errUpdFolder, errUpdWrite, errUpdNet, fmt.Errorf("%w (rollback: x)", errUpdWrite)} {
				auditReset(g)
				g.mode = ModeMenu
				upd = updater{phase: ph, rel: &updRelease{Version: "10.99.999"}, err: err, done: 799 << 20, total: 800 << 20, shownAt: g.tick}
				textRec = &textRecorder{}
				img := ebiten.NewImage(screenW, screenH)
				g.drawUpdatePopup(img)
				img.Deallocate()
				rs := textRec.texts
				textRec = nil
				if len(rs) == 0 {
					t.Fatalf("%v: nothing drawn", ph)
				}
				for i, r := range rs {
					if r.x < updBoxX+16 || r.x+r.w > updBoxX+updBoxW-16 || r.y < updBoxY+12 || r.y+r.h > updBoxY+updBoxH-12 {
						t.Errorf("%s %v: %q out of the window (%v %v %v %v)", lang, ph, r.s, r.x, r.y, r.w, r.h)
					}
					for _, o := range rs[:i] {
						if r.y < o.y+o.h && o.y < r.y+r.h && r.x < o.x+o.w && o.x < r.x+r.w {
							t.Errorf("%s %v: %q over %q", lang, ph, r.s, o.s)
						}
					}
				}
			}
		}
	}
}
