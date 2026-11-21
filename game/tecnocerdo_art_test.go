package game

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tcSpec(t *testing.T) CharSpec {
	t.Helper()
	f := presetByName(tcSlug)
	if f == nil {
		t.Fatalf("%s: no preset", tcSlug)
	}
	return f(newRand(5))
}

// The pig king exists as a famous guest: preset (the LAST famous preset, so nobody moves), special pool,
// PERSONAJES card and wardrobe, visible name with one letter changed (not the original, never translated),
// description / shop line / short lines in ES and EN, the regal march and a fixed drawing.
func TestReyCerdoRegistered(t *testing.T) {
	if presetByName(tcSlug) == nil {
		t.Fatal("no preset")
	}
	// later characters (doctor_huevo...) are appended after it: it only has to stay in the list, never moved up front
	if first := famousPresets[0](newRand(1)); first.Name == tcSlug {
		t.Errorf("%q is the FIRST famous preset (new characters go at the end)", tcSlug)
	}
	inPool := false
	for _, s := range specialPool {
		inPool = inPool || s == tcSlug
	}
	if !inPool {
		t.Error("not in the special pool")
	}
	if strings.Contains(tcSlug, "techno") || strings.Contains(tcSlug, "blade") {
		t.Errorf("slug %q uses the real name", tcSlug)
	}
	sp := tcSpec(t)
	n := nameFromSpec(&sp)
	if n != tcName || autoDisplayName(tcSlug) != tcName {
		t.Errorf("name %q / %q, want %q", n, autoDisplayName(tcSlug), tcName)
	}
	if ipOriginalNames[ipHash(ipWords(n))] || ipFind(n, ipOriginalInText) != "" {
		t.Errorf("%q is an original name", n)
	}
	// one letter changed from the original: the original's hash is in the list and one letter removed gives it back
	found := false
	for i := 0; i <= len(n); i++ {
		for c := 'a'; c <= 'z'; c++ {
			w := strings.ToLower(n[:i]) + string(c) + strings.ToLower(n[i:])
			found = found || ipOriginalNames[ipHash([]string{w})]
		}
	}
	if !found {
		t.Errorf("%q is not one letter away from a listed original name", n)
	}
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	uiLang = "en"
	if tr(n) != n {
		t.Errorf("proper name translated: %q -> %q", n, tr(n))
	}
	d, ok := charDescs[tcSlug]
	if !ok || d[0] == "" || langDataEN[d[0]] != d[1] {
		t.Errorf("description %v", d)
	}
	if f := funnyDesc["skin:"+tcSlug]; f == "" || langDataEN[f] == "" {
		t.Errorf("shop line %q", f)
	}
	if len(catchphrases[tcSlug]) < 2 {
		t.Errorf("%d lines", len(catchphrases[tcSlug]))
	}
	for _, l := range catchphrases[tcSlug] {
		if len([]rune(l)) > 48 || langDataEN[l] == "" {
			t.Errorf("line %q: too long or not translated", l)
		}
	}
	cards := map[string]albumCard{}
	for _, c := range charCards() {
		cards[c.slug] = c
	}
	if c, ok := cards[tcSlug]; !ok || c.cardName() != tcName {
		t.Errorf("card %q", c.cardName())
	}
	ward := false
	for _, o := range wardCharacters() {
		ward = ward || o.id == tcSlug
	}
	if !ward {
		t.Error("not in the wardrobe list")
	}
	if gaitSlugs[tcSlug] != "march" {
		t.Errorf("gait %q", gaitSlugs[tcSlug])
	}
	if !charimpFixed(builtinChar{sp, tcSlug, "special_people", ""}) {
		t.Error("the drawing depends on chance")
	}
	for _, r := range rivalPairs { // not in a rivalry (a tribute, no duels)
		if r.a == tcSlug || r.b == tcSlug {
			t.Error("in a rivalry pair")
		}
	}
}

// Every pose of every view draws a full sprite inside the box (no more pixels on the edge than the same
// body without the layers), the own layers show, and walking changes the frames.
func TestReyCerdoSpritesAllPoses(t *testing.T) {
	sp := tcSpec(t)
	twin := sp
	twin.Name = "twin"
	anims := []int{AnimIdle, AnimWalk, AnimRun, AnimStab, AnimDance3, AnimDance7, AnimPanic, AnimHop, AnimCheer}
	for _, vw := range []int{vFront, vSide, vBack} {
		for _, a := range anims {
			for f := 0; f < animFrameCount(a); f++ {
				nn, edge := charimpCount(renderChar(&sp, vw, ownPose(a, f)))
				tn, tEdge := charimpCount(renderChar(&twin, vw, ownPose(a, f)))
				if edge > tEdge {
					t.Errorf("view %d anim %d frame %d: %d pixels on the edge (without layers: %d)", vw, a, f, edge, tEdge)
				}
				if nn < 60 || nn < tn*9/10 {
					t.Errorf("view %d anim %d frame %d: only %d pixels (without layers: %d)", vw, a, f, nn, tn)
				}
			}
		}
		if string(renderChar(&sp, vw, ownPose(AnimIdle, 0)).p) == string(renderChar(&twin, vw, ownPose(AnimIdle, 0)).p) {
			t.Errorf("view %d: the own layers are not drawn", vw)
		}
		seen := map[string]bool{}
		for f := 0; f < animFrameCount(AnimWalk); f++ {
			seen[string(renderChar(&sp, vw, ownPose(AnimWalk, f)).p)] = true
		}
		if len(seen) < 3 {
			t.Errorf("view %d: only %d different walking frames", vw, len(seen))
		}
	}
	// the look: snout, nostrils and fur collar from the front, the sword and the crown's gold
	has := func(b *pixBuf, c color.RGBA) bool {
		for i := 0; i+3 < len(b.p); i += 4 {
			if b.p[i+3] != 0 && b.p[i] == c.R && b.p[i+1] == c.G && b.p[i+2] == c.B {
				return true
			}
		}
		return false
	}
	front := renderChar(&sp, vFront, ownPose(AnimIdle, 0))
	for _, c := range append(tcColours(), tcBlade, hx(0xf0c030)) {
		if !has(front, c) {
			t.Errorf("colour %v missing from the front view", c)
		}
	}
}

// Adding him does not move the shared random stream of builtinChars: every other character keeps its spec.
func TestReyCerdoKeepsOthersSpecs(t *testing.T) {
	all := builtinChars()
	saved := famousPresets
	t.Cleanup(func() { famousPresets = saved })
	famousPresets = nil
	for _, f := range saved {
		if f(newRand(1)).Name != tcSlug {
			famousPresets = append(famousPresets, f)
		}
	}
	base := builtinChars()
	if len(all) != len(base)+1 {
		t.Fatalf("%d characters with him, %d without", len(all), len(base))
	}
	byName := map[string]string{}
	for _, b := range all {
		byName[b.cat+"/"+b.name] = fmt.Sprint(b.spec)
	}
	for _, b := range base {
		if byName[b.cat+"/"+b.name] != fmt.Sprint(b.spec) {
			t.Errorf("%s/%s: spec changed", b.cat, b.name)
		}
	}
}

// TC_EXPORT=assets-root go test -run TestReyCerdoExport writes his pictures from the code (same method as TestKtmExport).
func TestReyCerdoExport(t *testing.T) {
	root := os.Getenv("TC_EXPORT")
	if root == "" {
		t.Skip("set TC_EXPORT to an assets folder")
	}
	for _, b := range builtinChars() {
		if b.name != tcSlug {
			continue
		}
		ca := charimpFresh(b)
		if old, err := loadCharAsset(filepath.Join(spritesDir(root, b.cat), b.name)); err == nil {
			carry := ca.Meta.Carry
			ca.Meta = old.Meta
			ca.Meta.Carry = carry
		} else {
			ca.Meta.ShopOnly = true
			ca.Meta.DisplayName = tcName
			ca.Meta.Gender = "m"
		}
		if err := saveCharAsset(root, ca); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("not in builtinChars")
}

// The exported pictures in assets/ are the ones the code draws, and the rig built from them walks in 3 views.
func TestReyCerdoExportedPictures(t *testing.T) {
	for _, b := range builtinChars() {
		if b.name != tcSlug {
			continue
		}
		ca, err := loadCharAsset(filepath.Join(spritesDir("assets", b.cat), b.name))
		if err != nil {
			t.Fatal(err)
		}
		if !charimpSame(ca, charimpFresh(b)) {
			t.Error("the exported pictures are not the ones the code draws")
		}
		if ca.Meta.DisplayName != tcName {
			t.Errorf("meta display name %q", ca.Meta.DisplayName)
		}
		rig := buildRig(ca)
		for vw := 0; vw < 3; vw++ {
			f0 := rig.render(vw, poseFor(AnimWalk, 0))
			if n, _ := charimpAPix(f0); n < 60 {
				t.Errorf("rig vw %d: only %d pixels", vw, n)
			}
			if string(rig.render(vw, poseFor(AnimWalk, 1)).p) == string(f0.p) {
				t.Errorf("rig vw %d: walking does not change the frames", vw)
			}
		}
		return
	}
	t.Fatal("not in builtinChars")
}

// TC_SHEET=dir go test -run TestReyCerdoSheet writes an enlarged sheet: idle / walk / stab in the 3 views.
func TestReyCerdoSheet(t *testing.T) {
	dir := os.Getenv("TC_SHEET")
	if dir == "" {
		t.Skip("set TC_SHEET to a directory")
	}
	sp := tcSpec(t)
	z := 10
	poses := []Pose{poseFor(AnimIdle, 0), poseFor(AnimWalk, 1), poseFor(AnimStab, 1)}
	cellW := 3*charW*z + 12
	big := image.NewRGBA(image.Rect(0, 0, len(poses)*cellW, charH*z))
	for i := 0; i < len(big.Pix); i += 4 {
		big.Pix[i], big.Pix[i+1], big.Pix[i+2], big.Pix[i+3] = 0x6a, 0x8a, 0x5a, 255
	}
	for pi, p := range poses {
		for vi, vw := range []int{vFront, vSide, vBack} {
			b := renderChar(&sp, vw, p)
			for y := 0; y < b.h; y++ {
				for x := 0; x < b.w; x++ {
					i := (y*b.w + x) * 4
					if b.p[i+3] == 0 {
						continue
					}
					c := color.RGBA{b.p[i], b.p[i+1], b.p[i+2], 255}
					for dy := 0; dy < z; dy++ {
						for dx := 0; dx < z; dx++ {
							big.SetRGBA(pi*cellW+(vi*charW+x)*z+dx, y*z+dy, c)
						}
					}
				}
			}
		}
	}
	f, err := os.Create(filepath.Join(dir, "reycerdo.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, big)
}

// His visits: the shuffled pool keeps its old length (the party's g.rng does not move), and when his dice say so one
// famous guest already placed takes his look: the same number of guests, never two of him in a party.
func TestReyCerdoVisitsSometimes(t *testing.T) {
	pool := specialPoolShuffled()
	if len(pool) != len(specialPool)-1 {
		t.Fatalf("shuffled pool %d, special pool %d", len(pool), len(specialPool))
	}
	for _, s := range pool {
		if s == tcSlug {
			t.Fatal("the pig king is in the shuffled pool")
		}
	}
	prev := tcVisitChance
	t.Cleanup(func() { tcVisitChance = prev })
	g := &Game{}
	other := presetByName("elvis")(newRand(1))
	for i := 0; i < 6; i++ {
		g.guests = append(g.guests, &Guest{cs: newCharSet(&other), name: nameFromSpec(&other)})
	}
	tcVisitChance = 0
	g.tcMaybeVisit(g.guests)
	count := func() int {
		n := 0
		for _, gu := range g.guests {
			if gu.name == tcName {
				n++
			}
		}
		return n
	}
	if count() != 0 {
		t.Fatal("visited with chance 0")
	}
	tcVisitChance = 1
	g.tcMaybeVisit(g.guests)
	g.tcMaybeVisit(g.guests)
	if count() != 1 || len(g.guests) != 6 {
		t.Errorf("%d pig kings among %d guests, want 1 among 6", count(), len(g.guests))
	}
}
