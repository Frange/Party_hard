package game

import (
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The original names are only kept as hashes (ipnames_test.go): these are the ones of the mad doctor.
func init() {
	for _, h := range []uint64{0x16caa90eb89d7f5a, 0xf1c736bbc0056d8f, 0x63ad049b932db2e8, 0x0703f73626d3b8ed, 0x2ff284a3f4469a4d} {
		ipOriginalNames[h] = true
		ipOriginalInText[h] = true
	}
}

var toonAll = []string{toonDoctor, "butthead", "beavis"}

func toonBox(b *pixBuf) (w, h, n int) {
	x0, y0, x1, y1 := b.w, b.h, -1, -1
	for y := 0; y < b.h; y++ {
		for x := 0; x < b.w; x++ {
			if b.p[(y*b.w+x)*4+3] != 0 {
				n++
				x0, x1 = minI(x0, x), maxI(x1, x)
				y0, y1 = minI(y0, y), maxI(y1, y)
			}
		}
	}
	if n == 0 {
		return 0, 0, 0
	}
	return x1 - x0 + 1, y1 - y0 + 1, n
}

func TestToonSpritesNonEmptyDistinctAndProportioned(t *testing.T) {
	seen := map[string]string{}
	for _, f := range famousPresets {
		sp := f(newRand(5))
		if inStrs(toonAll, sp.Name) {
			continue
		}
		seen[string(renderChar(&sp, vFront, ownPose(AnimIdle, 0)).p)] = sp.Name
	}
	own := map[string]bool{}
	boxes := map[string][2]int{}
	for _, slug := range toonAll {
		sp := fbSpec(t, slug)
		for vw, name := range []string{"front", "back", "side"} {
			b := renderChar(&sp, vw, ownPose(AnimIdle, 0))
			if _, _, n := toonBox(b); n < 80 {
				t.Errorf("%s %s: only %d pixels", slug, name, n)
			}
		}
		front := renderChar(&sp, vFront, ownPose(AnimIdle, 0))
		if other, ok := seen[string(front.p)]; ok {
			t.Errorf("%s draws the same as %s", slug, other)
		}
		if own[string(front.p)] {
			t.Errorf("%s repeats another of the three", slug)
		}
		own[string(front.p)] = true
		w, h, _ := toonBox(front)
		boxes[slug] = [2]int{w, h}
	}
	d, bu, be := boxes[toonDoctor], boxes["butthead"], boxes["beavis"]
	// the doctor is wide and round, the friends tall and thin (the picture)
	if d[0] < 2*bu[0] || d[0] < 2*be[0] {
		t.Errorf("the doctor is not much wider than the friends: %v %v %v", d, bu, be)
	}
	if d[1] >= bu[1] || d[1] >= be[1] {
		t.Errorf("the doctor is not shorter than the friends: %v %v %v", d, bu, be)
	}
	if float64(bu[0])/float64(bu[1]) > 0.55 || float64(be[0])/float64(be[1]) > 0.55 {
		t.Errorf("the friends are not thin: %v %v", bu, be)
	}
}

func TestToonTraits(t *testing.T) {
	sp := fbSpec(t, toonDoctor)
	f := renderChar(&sp, vFront, ownPose(AnimIdle, 0))
	for name, c := range map[string]color.RGBA{"orange moustache": toonStache, "red jacket": hx(0xd81c18), "yellow lapels": toonLapel, "blue lenses": toonLens, "white gloves": toonGlove, "black trousers": toonBlackBag} {
		if fbHas(f, c) < 3 {
			t.Errorf("the doctor shows no %s", name)
		}
	}
	if fbHas(f, toonStache) < 9 {
		t.Errorf("the moustache is tiny: %d px", fbHas(f, toonStache))
	}
	if sp.Hair2 != HairBald || sp.Body != BodyObese {
		t.Errorf("the doctor must be bald and round")
	}
	for _, slug := range []string{"butthead", "beavis"} {
		s := fbSpec(t, slug)
		b := renderChar(&s, vFront, ownPose(AnimIdle, 0))
		if fbHas(b, toonStache) != 0 || fbHas(b, toonGlove) != 0 {
			t.Errorf("%s shows the doctor's moustache or gloves", slug)
		}
		if s.Body != BodySlim || s.Bottom != BotShorts {
			t.Errorf("%s: thin legs in shorts expected", slug)
		}
	}
	be, bu := fbSpec(t, "beavis"), fbSpec(t, "butthead")
	if be.Shirt.B < 0xb0 || be.Shirt.R > 0x60 { // blue tee
		t.Errorf("beavis shirt %v is not blue", be.Shirt)
	}
	if be.Hair.R < 0xd0 || be.Hair.B > 0x60 { // blond
		t.Errorf("beavis hair %v is not blond", be.Hair)
	}
	if bu.Pants.R < 0x90 || bu.Pants.G > 0x50 { // red shorts
		t.Errorf("butthead shorts %v are not red", bu.Pants)
	}
	if bu.Shirt.R > 0x50 || bu.Hair.R > 0x80 { // dark tee, brown hair
		t.Errorf("butthead tee %v / hair %v", bu.Shirt, bu.Hair)
	}
}

// every guest animation, view and frame works for the three (same box, something drawn), and the skeleton / body forms too
func TestToonAllAnimationsAndSkeleton(t *testing.T) {
	for _, slug := range toonAll {
		sp := fbSpec(t, slug)
		for anim := 0; anim < AnimCount; anim++ {
			for vw := 0; vw < 3; vw++ {
				for f := 0; f < animFrameCount(anim); f++ {
					p := poseFor(anim, f)
					p.Anim, p.F = anim, f
					b := genChar(&sp, vw, p)
					if b.w != charW || b.h != charH {
						t.Fatalf("%s anim %d view %d: %dx%d", slug, anim, vw, b.w, b.h)
					}
					if _, _, n := toonBox(b); n < 40 {
						t.Errorf("%s anim %d view %d frame %d: %d pixels", slug, anim, vw, f, n)
					}
				}
			}
		}
		sk := hellSkeletonSpec(&sp)
		for vw := 0; vw < 3; vw++ {
			b := renderChar(&sk, vw, ownPose(AnimWalk, 1))
			if _, _, n := toonBox(b); n < 60 {
				t.Errorf("%s skeleton view %d: %d pixels", slug, vw, n)
			}
			if fbHas(b, toonStache) != 0 || fbHas(b, toonLens) != 0 || fbHas(b, toonGlove) != 0 {
				t.Errorf("%s skeleton keeps the doctor's face or gloves", slug)
			}
		}
		// a demon / creature form of the same name draws without the extra layers too
		cr := sp
		cr.hell = 1
		if fbHas(renderChar(&cr, vFront, ownPose(AnimIdle, 0)), toonStache) != 0 {
			t.Errorf("%s: layers drawn on a hell creature", slug)
		}
	}
}

func TestToonNamesAndPolicy(t *testing.T) {
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	want := map[string]string{toonDoctor: "Doctor Eggmon", "beavis": "Beabis", "butthead": "Butt-Hed"}
	for slug, name := range want {
		sp := fbSpec(t, slug)
		if got := nameFromSpec(&sp); got != name {
			t.Errorf("%s: name %q, want %q", slug, got, name)
		}
		for _, lg := range []string{"es", "en"} {
			uiLang = lg
			if got := tr(name); got != name {
				t.Errorf("%s %s: the proper name was translated to %q", slug, lg, got)
			}
		}
		if ipOriginalNames[ipHash(ipWords(name))] {
			t.Errorf("%q is an original name", name)
		}
	}
	for _, orig := range []string{"Eggman", "Dr. Eggman", "Robotnik", "Dr. Robotnik"} {
		if !ipOriginalNames[ipHash(ipWords(orig))] && !ipOriginalNames[ipHash(ipWords(strings.TrimPrefix(orig, "Dr. ")))] {
			t.Errorf("the original %q is not guarded", orig)
		}
	}
	if !inStrs(properNameSlugs, toonDoctor) {
		t.Error("the doctor is not a proper-name slug")
	}
	// texts: <= 48 characters, both languages, no original names
	for _, l := range catchphrases[toonDoctor] {
		if n := len([]rune(l)); n > 48 || langDataEN[l] == "" || len([]rune(langDataEN[l])) > 48 {
			t.Errorf("doctor phrase %q (%d) / %q", l, n, langDataEN[l])
		}
	}
	if len(catchphrases[toonDoctor]) < 4 {
		t.Errorf("only %d doctor phrases", len(catchphrases[toonDoctor]))
	}
	d := charDescs[toonDoctor]
	if d[0] == "" || langDataEN[d[0]] != d[1] || len([]rune(d[0])) > 60 {
		t.Errorf("doctor description %v", d)
	}
	if f := funnyDesc["skin:"+toonDoctor]; f == "" || langDataEN[f] == "" {
		t.Error("the doctor has no funny description in both languages")
	}
	for _, slug := range []string{"beavis", "butthead"} {
		if len(quirkLines[slug]) < 3 {
			t.Errorf("%s lost its own phrases", slug)
		}
	}
}

func TestToonDuets(t *testing.T) {
	pairs := map[string]int{}
	for _, d := range duetDefs {
		pairs[d.a+"+"+d.b]++
		if !(d.a == toonDoctor || d.b == toonDoctor || (d.a == "butthead" && d.b == "beavis")) {
			continue
		}
		if len(d.steps) < 3 {
			t.Errorf("duet %s+%s has %d steps", d.a, d.b, len(d.steps))
		}
		for _, s := range d.steps {
			if n := len([]rune(s.line)); n > 48 {
				t.Errorf("duet line of %d characters: %q", n, s.line)
			}
			if langDataEN[s.line] == "" && !strings.HasPrefix(s.line, "*") {
				t.Errorf("no English for %q", s.line)
			}
		}
	}
	if pairs[toonDoctor+"+sonic"] != 1 || pairs["butthead+beavis"] != 1 || pairs["beavis+butthead"] != 1 {
		t.Errorf("duets missing: %v %v %v", pairs[toonDoctor+"+sonic"], pairs["butthead+beavis"], pairs["beavis+butthead"])
	}
	// the pair of friends still goes together (starGroups)
	ok := false
	for _, g := range starGroups {
		if reflect.DeepEqual(g, []string{"beavis", "butthead"}) {
			ok = true
		}
	}
	if !ok {
		t.Error("the two friends are no longer a group of friends")
	}
}

func TestToonAlbumCards(t *testing.T) {
	g := goalDetailGame(t)
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	n, doc := 0, 0
	for _, c := range albumCards() {
		if c.kind() == cardChar {
			n++
			if c.slug == toonDoctor {
				doc++
				if c.nameES != "Doctor Eggmon" {
					t.Errorf("card name %q", c.nameES)
				}
			}
		}
	}
	if doc != 1 {
		t.Fatalf("%d doctor cards", doc)
	}
	if _, all := g.careerGot(cardChar); all != n {
		t.Errorf("careerGot counts %d characters, the album has %d", all, n)
	}
	for _, lg := range []string{"es", "en"} {
		uiLang = lg
		for _, name := range []string{"Doctor Eggmon", "Beabis", "Butt-Hed"} {
			if w := g.textW(name, 1); w > albumNameW-4 {
				t.Errorf("%s: %q is %.0f px on a %.0f px card", lg, name, w, albumNameW+8)
			}
		}
	}
	g.progress.Album, g.progress.CharKills = map[string]int{}, map[string]int{}
	for _, c := range albumCards() {
		g.progress.Album[c.key] = albumKilled
	}
	g.goTab(tabChars)
	found := 0
	for _, lg := range []string{"es", "en"} {
		uiLang = lg
		for i, c := range g.albumView() {
			if c.slug != toonDoctor {
				continue
			}
			found++
			g.albumSel = i
			ct := g.goalDetailContent()
			if ct.name != "Doctor Eggmon" || len(ct.paras) == 0 || ct.paras[0].s != tr(charDesc(c.slug)) {
				t.Errorf("%s: window %q", lg, ct.name)
			}
		}
	}
	if found != 2 {
		t.Errorf("found %d detail windows, want 2", found)
	}
}

func TestToonInFamousListsAndCaps(t *testing.T) {
	prevK := famPrioKills // (a global left by other tests: a fresh album has no kills)
	famPrioKills = nil
	t.Cleanup(func() { famPrioKills = prevK })
	inPool := false
	for _, s := range specialPool {
		inPool = inPool || s == toonDoctor
	}
	if !inPool || presetByName(toonDoctor) == nil {
		t.Error("the doctor is not in the pool of famous guests")
	}
	for _, slug := range toonAll {
		if !famousMissing(map[string]int{}, slug) {
			t.Errorf("%s is not 'missing' for a fresh album (famousprio)", slug)
		}
		if w := famPrioWeight(map[string]int{}, slug); w != famPrioW {
			t.Errorf("%s weight %v", slug, w)
		}
		if inStrs(kidSlugs, slug) {
			t.Errorf("%s is exempt from the priority", slug)
		}
	}
	if totalCapOne != 70 || totalCapTwo != 95 {
		t.Errorf("the guest caps moved: %d / %d", totalCapOne, totalCapTwo)
	}
}

func TestToonSaveUntouched(t *testing.T) {
	rt := reflect.TypeOf(Progress{})
	for i := 0; i < rt.NumField(); i++ {
		n := strings.ToLower(rt.Field(i).Name)
		if strings.Contains(n, "toon") || strings.Contains(n, "doctor") || strings.Contains(n, "eggm") {
			t.Errorf("Progress.%s: nothing new is saved", rt.Field(i).Name)
		}
	}
}

func TestToonExportedPictures(t *testing.T) {
	n := 0
	for _, b := range builtinChars() {
		if !inStrs(toonAll, b.name) {
			continue
		}
		n++
		dir := filepath.Join(spritesDir("assets", b.cat), b.name)
		ca, err := loadCharAsset(dir)
		if err != nil {
			t.Fatalf("%s: %v (run TOON_EXPORT=assets go test -run TestToonExport ./game/)", b.name, err)
		}
		if !ca.Meta.ShopOnly {
			t.Errorf("%s: meta is not shop_only", b.name)
		}
		if !charimpSame(ca, charimpFresh(b)) {
			t.Errorf("%s: the exported pictures are not the ones the code draws", b.name)
		}
	}
	if n != len(toonAll) {
		t.Errorf("%d of %d are built-in characters", n, len(toonAll))
	}
}

// TOON_EXPORT=assets go test -run TestToonExport ./game/ writes the pictures of the three (method of TestAteamExport).
func TestToonExport(t *testing.T) {
	root := os.Getenv("TOON_EXPORT")
	if root == "" {
		t.Skip("set TOON_EXPORT to an assets folder")
	}
	for _, b := range builtinChars() {
		if !inStrs(toonAll, b.name) {
			continue
		}
		ca := charimpFresh(b)
		if old, err := loadCharAsset(filepath.Join(spritesDir(root, b.cat), b.name)); err == nil {
			carry := ca.Meta.Carry
			ca.Meta = old.Meta
			ca.Meta.Carry = carry
		} else {
			spec := b.spec
			ca.Meta.ShopOnly = true
			ca.Meta.DisplayName = nameFromSpec(&spec)
			ca.Meta.Gender = "m"
		}
		if err := saveCharAsset(root, ca); err != nil {
			t.Fatal(err)
		}
	}
}
