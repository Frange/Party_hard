package game

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The three kids are shown as MuppetNotFound (diego), PixelKing (cesar) and KaiserJabali (sam_sam) in both
// languages (owner, 2026-11-21). The slugs, folders and progress keys keep the old names (saved games), so only
// what the player can read is checked: the shown names, every string literal of the game code (ES keys and EN
// values of lang_data.go included), the assets' meta.json and the public texts.
var oldKidNameRe = regexp.MustCompile(`Diego|C[eé]sar|CÉSAR|Sam-sam|SAM-SAM|Samuel`)

func TestKidsShownWithNewNames(t *testing.T) {
	snapshotLang(t)
	want := map[string]string{"diego": "MuppetNotFound", "cesar": "PixelKing", "sam_sam": "KaiserJabali"}
	for slug, name := range want {
		if displayNameOverrides[slug] != name {
			t.Errorf("%s is shown as %q, want %q", slug, displayNameOverrides[slug], name)
		}
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			got := tr(name)
			if got != name {
				t.Errorf("%s: proper name %q changes in %s: %q", slug, name, lang, got)
			}
		}
	}
}

func TestNoOldKidNamesVisible(t *testing.T) {
	lit := regexp.MustCompile("\"(?:[^\"\\\\\\n]|\\\\.)*\"")
	files, _ := globSrc("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := readSrcOrDie(f)
		for i, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") || strings.Contains(line, "maleNames") { // maleNames: ordinary first names for random guests
				continue
			}
			for _, s := range lit.FindAllString(line, -1) {
				if oldKidNameRe.MatchString(s) {
					t.Errorf("%s:%d: old kid name in a visible literal: %s", f, i+1, s)
				}
			}
		}
	}
	for _, slug := range []string{"diego", "cesar", "sam_sam"} {
		b, err := os.ReadFile(filepath.Join("assets", "sprites", "special_people", slug, "meta.json"))
		if err != nil {
			t.Fatal(err)
		}
		if oldKidNameRe.Match(b) {
			t.Errorf("meta.json of %s still shows an old name", slug)
		}
	}
	for _, f := range []string{"LEEME.txt", "README.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := oldKidNameRe.Find(b); m != nil {
			t.Errorf("%s still has the old name %q", f, m)
		}
	}
}
