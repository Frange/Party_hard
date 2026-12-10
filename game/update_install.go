package game

// ---------------------------------------------------------------------------
// AUTOMATIC UPDATE, part 2: download, check and install. Everything happens inside <game folder>/.update:
//
//	download.zip   the release zip, installed only if its SHA-256 matches SHA256SUMS.txt of the same release
//	new/           the unpacked release (no path outside it, no links)
//	backup/        what the new version replaces, moved there (Windows allows moving the running .exe)
//	journal.txt    every step, written before it is done: a failure (or the program dying) is undone from it
//	done           written when the install is complete; the next start removes .update
//
// WHAT IS NEVER TOUCHED: the save, the settings, the language, last title, crash.txt, imports/ (updProtected). In the
// folders where the player may have his own files (updUserArea) a file is only replaced or removed if it is still the one
// that was installed: FILES.sha256 (build.sh) lists them. Without that list nothing there is overwritten.
// ---------------------------------------------------------------------------

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	updWorkName    = ".update"
	updFilesList   = "FILES.sha256"
	updMaxZip      = 800 << 20
	updMaxUnpacked = 3 << 30
	updMaxEntries  = 50000
	updStall       = 45 * time.Second
)

// why an update failed: the window says it in the player's words (update_ui.go).
var (
	errUpdNet     = errors.New("download failed")
	errUpdSum     = errors.New("checksum")
	errUpdPackage = errors.New("bad package")
	errUpdFolder  = errors.New("not an install folder")
	errUpdWrite   = errors.New("cannot write")
)

// updGameDirOf: the folder an update may be installed in, from the path of the running program: the one with the
// VERSION.txt of a release. Never the source tree of the game.
func updGameDirOf(exe string) (string, error) {
	d := filepath.Dir(exe)
	if s := filepath.ToSlash(d); strings.HasSuffix(s, ".app/Contents/MacOS") {
		d = filepath.Clean(filepath.Join(d, "..", "..", ".."))
	}
	b, err := os.ReadFile(filepath.Join(d, "VERSION.txt"))
	if err != nil || !strings.HasPrefix(string(b), "Party Rock!") {
		return "", errUpdFolder
	}
	for _, dev := range []string{"go.mod", ".git"} {
		if _, err := os.Lstat(filepath.Join(d, dev)); err == nil {
			return "", errUpdFolder
		}
	}
	return d, nil
}

// fetch: addr into the file dst, returning its SHA-256. progress gets the bytes so far.
func (c *updClient) fetch(ctx context.Context, addr, dst string, max int64, progress func(done, total int64)) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stall := time.AfterFunc(updStall, cancel) // a dead connection does not leave the window waiting for ever
	defer stall.Stop()
	res, err := c.get(ctx, addr)
	if err != nil {
		return "", fmt.Errorf("%w: %v", errUpdNet, err)
	}
	defer res.Body.Close()
	f, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 64<<10)
	var done int64
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			stall.Reset(updStall)
			if done += int64(n); done > max {
				return "", errUpdPackage
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				return "", fmt.Errorf("%w: %v", errUpdWrite, werr)
			}
			h.Write(buf[:n])
			if progress != nil {
				progress(done, res.ContentLength)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("%w: %v", errUpdNet, err)
		}
	}
	if res.ContentLength > 0 && done != res.ContentLength {
		return "", errUpdNet
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// updParseSums: "<sha256>  <name>" lines (shasum / sha256sum) -> name: hash. Names may hold spaces.
func updParseSums(data string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 67 || line[64] != ' ' {
			continue
		}
		sum := strings.ToLower(line[:64])
		if _, err := hex.DecodeString(sum); err != nil {
			continue
		}
		name := strings.TrimPrefix(strings.TrimPrefix(line[65:], " "), "*")
		out[strings.TrimPrefix(name, "./")] = sum
	}
	return out
}

// updSafeName: a relative slash path that stays where it is put, also on Windows.
func updSafeName(n string) bool {
	if n == "" || strings.HasPrefix(n, "/") || strings.ContainsAny(n, "\\:\x00") || path.Clean(n) != n {
		return false
	}
	for _, p := range strings.Split(n, "/") {
		if p == "." || p == ".." || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") {
			return false
		}
	}
	return true
}

// updExtract unpacks the zip into dst and returns the game folder inside it (the one with VERSION.txt). Any entry with
// a path that leaves dst or that is a link throws the whole package away.
func updExtract(zipPath, dst string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("%w: %v", errUpdPackage, err)
	}
	defer r.Close()
	if len(r.File) > updMaxEntries {
		return "", errUpdPackage
	}
	var total int64
	prefix, found := "", false
	for _, f := range r.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !updSafeName(name) || f.Mode()&^(fs.ModeDir|fs.ModePerm) != 0 {
			return "", fmt.Errorf("%w: %q", errUpdPackage, f.Name)
		}
		if path.Base(name) == "VERSION.txt" && !f.FileInfo().IsDir() {
			if p := strings.TrimSuffix(name, "VERSION.txt"); !found || len(p) < len(prefix) {
				prefix, found = p, true
			}
		}
		out := filepath.Join(dst, filepath.FromSlash(name))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(out, 0o755); err != nil {
				return "", fmt.Errorf("%w: %v", errUpdWrite, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return "", fmt.Errorf("%w: %v", errUpdWrite, err)
		}
		mode := os.FileMode(0o644)
		if f.Mode().Perm()&0o111 != 0 || strings.Contains(name, ".app/Contents/MacOS/") {
			mode = 0o755
		}
		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("%w: %v", errUpdPackage, err)
		}
		w, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			rc.Close()
			return "", fmt.Errorf("%w: %v", errUpdWrite, err)
		}
		n, err := io.Copy(w, io.LimitReader(rc, updMaxUnpacked-total+1))
		rc.Close()
		cerr := w.Close()
		if total += n; err != nil || total > updMaxUnpacked {
			return "", fmt.Errorf("%w: %q", errUpdPackage, f.Name)
		}
		if cerr != nil {
			return "", fmt.Errorf("%w: %v", errUpdWrite, cerr)
		}
	}
	if !found {
		return "", errUpdPackage
	}
	return filepath.Join(dst, filepath.FromSlash(prefix)), nil
}

// updProtected: the player's own files; the update never writes, moves or removes them.
func updProtected(rel string) bool {
	rel = strings.ToLower(rel)
	for _, p := range strings.Split(rel, "/") {
		if p == "imports" || p == updWorkName {
			return true
		}
	}
	base := path.Base(rel)
	for _, p := range []string{"progress.json", "settings.json", "language.json", "last_title.json", "editor_prefs.json"} {
		if strings.HasPrefix(base, p) {
			return true
		}
	}
	return base == "crash.txt" || base == "debug.flag"
}

// updUserArea: folders where the player may have edited or added files.
func updUserArea(rel string) bool {
	top, _, _ := strings.Cut(strings.ToLower(rel), "/")
	switch top {
	case "assets", "music", "more", "dj", "bands", "intros":
		return true
	}
	return false
}

func updHash(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// updInside: the folder that will hold rel is really inside dir (a linked folder of the player that leads elsewhere is left alone).
func updInside(dir, rel string) bool {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	p := filepath.Dir(filepath.Join(dir, filepath.FromSlash(rel)))
	for {
		if _, err := os.Lstat(p); err == nil || filepath.Dir(p) == p {
			break
		}
		p = filepath.Dir(p)
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return false
	}
	r, err := filepath.Rel(root, real)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

type updOp struct {
	rel    string
	remove bool // the new version no longer has it
}

// updPlan: what has to change in gameDir to become the release unpacked in newDir. A whole .app is one step (its
// signature covers all of it).
func updPlan(newDir, gameDir string) ([]updOp, error) {
	var rels []string
	err := filepath.WalkDir(newDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		r, err := filepath.Rel(newDir, p)
		if err == nil {
			rels = append(rels, filepath.ToSlash(r))
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	var installed map[string]string
	if b, err := os.ReadFile(filepath.Join(gameDir, updFilesList)); err == nil {
		installed = updParseSums(string(b))
	}
	var ops []updOp
	inNew, apps := map[string]bool{}, map[string]bool{}
	for _, rel := range rels {
		inNew[rel] = true
		if updProtected(rel) {
			continue
		}
		cur := filepath.Join(gameDir, filepath.FromSlash(rel))
		top, _, nested := strings.Cut(rel, "/")
		isApp := nested && strings.HasSuffix(top, ".app")
		st, lerr := os.Lstat(cur)
		if lerr == nil {
			if st.Mode().IsRegular() {
				h := updHash(cur)
				if h == updHash(filepath.Join(newDir, filepath.FromSlash(rel))) {
					continue
				}
				if updUserArea(rel) && installed[rel] != h {
					continue // the player's version of it
				}
			} else if updUserArea(rel) {
				continue
			}
		}
		if isApp {
			apps[top] = true
		} else if updInside(gameDir, rel) {
			ops = append(ops, updOp{rel: rel})
		}
	}
	for rel, sum := range installed {
		if inNew[rel] || !updSafeName(rel) || updProtected(rel) || !updInside(gameDir, rel) {
			continue
		}
		if top, _, nested := strings.Cut(rel, "/"); nested && strings.HasSuffix(top, ".app") {
			continue
		}
		cur := filepath.Join(gameDir, filepath.FromSlash(rel))
		if st, err := os.Lstat(cur); err == nil && st.Mode().IsRegular() && updHash(cur) == sum {
			ops = append(ops, updOp{rel: rel, remove: true})
		}
	}
	for a := range apps {
		ops = append(ops, updOp{rel: a})
	}
	// data first, then the programs, and the version and the list of files at the very end
	rank := func(r string) int {
		switch {
		case r == updFilesList:
			return 4
		case r == "VERSION.txt":
			return 3
		case strings.HasSuffix(r, ".app"):
			return 2
		case strings.HasSuffix(strings.ToLower(r), ".exe"):
			return 1
		}
		return 0
	}
	sort.Slice(ops, func(i, j int) bool {
		if a, b := rank(ops[i].rel), rank(ops[j].rel); a != b {
			return a < b
		}
		return ops[i].rel < ops[j].rel
	})
	return ops, nil
}

// updRename is os.Rename; a variable so that a test can make it fail half way.
var updRename = os.Rename

// updApply moves the release of newDir into gameDir. On any error everything is put back.
func updApply(newDir, gameDir string) (err error) {
	ops, err := updPlan(newDir, gameDir)
	if err != nil {
		return err
	}
	work := filepath.Join(gameDir, updWorkName)
	backup := filepath.Join(work, "backup")
	j, err := os.Create(filepath.Join(work, "journal.txt"))
	if err != nil {
		return fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	defer j.Close()
	defer func() {
		if err != nil {
			j.Close()
			if rerr := updRollback(gameDir); rerr != nil {
				err = fmt.Errorf("%w (rollback: %v)", err, rerr)
			}
		}
	}()
	log := func(kind, rel string) error {
		_, err := fmt.Fprintf(j, "%s\t%s\n", kind, rel) // unbuffered: it is there even if the program dies next
		return err
	}
	for _, op := range ops {
		rel := filepath.FromSlash(op.rel)
		dst, src, old := filepath.Join(gameDir, rel), filepath.Join(newDir, rel), filepath.Join(backup, rel)
		if _, lerr := os.Lstat(dst); lerr == nil {
			if st, serr := os.Stat(dst); serr == nil && st.IsDir() && !strings.HasSuffix(op.rel, ".app") {
				return fmt.Errorf("%w: %s is a folder", errUpdWrite, op.rel)
			}
			if err = os.MkdirAll(filepath.Dir(old), 0o755); err == nil {
				if err = log("mv", op.rel); err == nil {
					err = updRename(dst, old)
				}
			}
		} else {
			err = log("add", op.rel)
		}
		if err == nil && !op.remove {
			if err = os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
				err = updRename(src, dst)
			}
		}
		if err != nil {
			return fmt.Errorf("%w: %v", errUpdWrite, err)
		}
	}
	if err = os.WriteFile(filepath.Join(work, "done"), []byte("ok\n"), 0o644); err != nil {
		return fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	// the journal goes first: a removal of .update left half done (Windows, the old .exe running) must never look like
	// an install cut short
	j.Close()
	if err = os.Remove(filepath.Join(work, "journal.txt")); err != nil {
		return fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	return nil
}

// updRollback undoes the steps of the journal, last first.
func updRollback(gameDir string) error {
	work := filepath.Join(gameDir, updWorkName)
	f, err := os.Open(filepath.Join(work, "journal.txt"))
	if err != nil {
		return nil
	}
	var lines []string
	for s := bufio.NewScanner(f); s.Scan(); {
		lines = append(lines, s.Text())
	}
	f.Close()
	var first error
	keep := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		kind, rel, ok := strings.Cut(lines[i], "\t")
		if !ok || !updSafeName(rel) || updProtected(rel) {
			continue
		}
		dst := filepath.Join(gameDir, filepath.FromSlash(rel))
		old := filepath.Join(work, "backup", filepath.FromSlash(rel))
		switch kind {
		case "add":
			keep(os.RemoveAll(dst))
		case "mv":
			if _, err := os.Lstat(old); err == nil {
				keep(os.RemoveAll(dst))
				keep(os.Rename(old, dst))
			}
		}
	}
	if first == nil {
		keep(os.Remove(filepath.Join(work, "journal.txt")))
	}
	return first
}

// updCleanup, at the start of the program: an install cut short is undone and .update is removed (on Windows, with the
// old .exe in it). Fresh files mean another copy of the program is at work: left for the next start.
func updCleanup(gameDir string, now time.Time) {
	work := filepath.Join(gameDir, updWorkName)
	if st, err := os.Lstat(work); err != nil || !st.IsDir() {
		return
	}
	if _, err := os.Stat(filepath.Join(work, "done")); err == nil {
		os.Remove(filepath.Join(work, "journal.txt"))
	} else {
		for _, n := range []string{"journal.txt", "download.zip"} {
			if st, err := os.Stat(filepath.Join(work, n)); err == nil && now.Sub(st.ModTime()) < time.Minute {
				return
			}
		}
		if updRollback(gameDir) != nil {
			return // the backup is the only copy: keep it
		}
	}
	os.RemoveAll(work)
}

// install: the whole thing. progress: bytes of the zip; installing is called when it can no longer be cancelled.
func (c *updClient) install(ctx context.Context, rel *updRelease, gameDir string, progress func(done, total int64), installing func()) error {
	work := filepath.Join(gameDir, updWorkName)
	updCleanup(gameDir, time.Now().Add(time.Hour))
	if _, err := os.Lstat(work); err == nil {
		return errUpdWrite // an earlier attempt that could not be undone: its backup stays
	}
	if err := os.Mkdir(work, 0o755); err != nil {
		return fmt.Errorf("%w: %v", errUpdWrite, err)
	}
	ok := false
	defer func() {
		if _, err := os.Stat(filepath.Join(work, "journal.txt")); !ok && err != nil {
			os.RemoveAll(work) // nothing was changed (or all of it was put back)
		}
	}()
	if rel.Sums.URL == "" {
		return errUpdSum
	}
	sumsFile := filepath.Join(work, updSumsName)
	if _, err := c.fetch(ctx, rel.Sums.URL, sumsFile, 1<<20, nil); err != nil {
		return err
	}
	b, err := os.ReadFile(sumsFile)
	if err != nil {
		return errUpdWrite
	}
	want := updParseSums(string(b))[rel.Zip.Name]
	if want == "" {
		return errUpdSum
	}
	zipFile := filepath.Join(work, "download.zip")
	got, err := c.fetch(ctx, rel.Zip.URL, zipFile, updMaxZip, progress)
	if err != nil {
		return err
	}
	if got != want {
		return errUpdSum
	}
	if installing != nil {
		installing()
	}
	newDir, err := updExtract(zipFile, filepath.Join(work, "new"))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := updApply(newDir, gameDir); err != nil {
		return err
	}
	ok = true
	os.Remove(zipFile) // the rest (the old program among it) goes at the next start
	os.RemoveAll(filepath.Join(work, "new"))
	return nil
}
