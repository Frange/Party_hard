package game

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"
)

// ---- the front page of the party (newspaper_front.go) --------------------------------------------------------------

// pfrKeys: every visible party of the list plus the secret island.
func pfrKeys(t *testing.T) []string {
	return append(plvKeys(t), paperIslandKey)
}

// pfrFacts: a party of key with the given result (a fresh session: nothing to avoid).
func pfrFacts(key string, seed int64) paperFacts {
	return paperFacts{level: "3", levelN: 3, seed: seed, levelKey: key, secs: 200, kills: 6, knife: 6, seen: 2}
}

// TestPaperFrontEveryParty: every party of the list and the island has its own front pages (>= 8, two that need
// nothing, and the calm / massacre / famous dead / police / medal results), its names, its own 30+ news, everything
// in Spanish and English with the same slots, and no slot left over when filled.
func TestPaperFrontEveryParty(t *testing.T) {
	loadLanguages()
	seen := map[string]string{}
	for _, k := range pfrKeys(t) {
		bank := paperFrontBank[k]
		if len(bank) < 8 {
			t.Errorf("%s: %d front pages, want >= 8", k, len(bank))
		}
		if _, ok := paperPlaces[k]; !ok {
			t.Errorf("%s: no names for the place", k)
		}
		if n := len(paperLevelBank[k]); n < 30 {
			t.Errorf("%s: %d news of its own, want >= 30", k, n)
		}
		needs := map[string]int{}
		for i, p := range bank {
			needs[p.need]++
			id := paperFrontID(k, p, i)
			if p.head == p.headEN || p.sub == p.subEN || p.head == "" || p.sub == "" || p.headEN == "" || p.subEN == "" {
				t.Errorf("%s: missing or untranslated: %+v", id, p)
			}
			if !strings.Contains(p.head, "{") && strings.ToUpper(p.head) != p.head {
				t.Errorf("%s: a headline is written in capitals: %q", id, p.head)
			}
			if a, b := strings.Join(tplSlots(p.head+p.sub), ","), strings.Join(tplSlots(p.headEN+p.subEN), ","); a != b {
				t.Errorf("%s: slots differ: es %s / en %s", id, a, b)
			}
			if prev, dup := seen[p.head]; dup {
				t.Errorf("%s: the same headline as %s: %q", id, prev, p.head)
			}
			seen[p.head] = id
		}
		for _, n := range []string{"calm", "many", "famousdead", "police", "medal"} {
			if needs[n] == 0 {
				t.Errorf("%s: no front page for %q", k, n)
			}
		}
		if needs[""] < 2 {
			t.Errorf("%s: %d front pages that need nothing, want >= 2", k, needs[""])
		}
	}
}

// pfrWorstFacts: the widest names the paper may print, in a party where everything happened.
func pfrWorstFacts(key string, seed int64) []paperFacts {
	var out []paperFacts
	for _, name := range []string{"Maximiliana Robledo", "Wilfredo Fernández", "Bartolomé Villalobo"} {
		f := plvFullFacts(key, seed, true)
		for i := range f.deaths {
			f.deaths[i].who = ptPerson{name: name, fem: i%2 == 0}
		}
		f.famous = []ptPerson{{name: name}}
		f.guests = []ptPerson{{name: name, fem: true}}
		f.hero = ptPerson{name: name}
		f.kills, f.guestsTotal, f.secs = 70, 70, 3599
		f.vip, f.vipHere = paperVIPName(&vipDefs[0]), true
		for i := range vipDefs {
			if p := paperVIPName(&vipDefs[i]); paperTextW(p.name) > paperTextW(f.vip.name) {
				f.vip = p
			}
		}
		out = append(out, f)
	}
	return out
}

// TestPaperFrontTextsFit: every front page, caption and shared result news of every party, filled with the widest
// names in both languages, keeps its room: the headline fits the page at scale 2, the subtitle fits one line, the caption
// at most three lines under the photo, a result news a small column; and no slot is left.
func TestPaperFrontTextsFit(t *testing.T) {
	loadLanguages()
	const headW, subW = pbX1 - pbX0 - 12, pbX1 - pbX0 - 12
	worst := map[string][2]string{} // the result news with most lines in each language: printed on a real page at the end
	defer func() {
		for lang, w := range worst {
			tplCheckOnPage(t, "result "+lang, w[0], w[1])
		}
	}()
	for _, k := range pfrKeys(t) {
		for _, f := range pfrWorstFacts(k, 3) {
			for i, p := range paperFrontAll(k) {
				v := paperFrontVals(f, "x", p.need)
				for _, s := range []struct{ txt, lang string }{{p.head, "es"}, {p.headEN, "en"}} {
					h := strings.ToUpper(paperFrontExpand(s.txt, s.lang, f, &v))
					if strings.ContainsAny(h, "{}") {
						t.Fatalf("%s %d %s: slot left: %q", k, i, s.lang, h)
					}
					if w := paperTextW(h) * 2; w > headW {
						t.Errorf("%s %d %s: headline %d px wide (> %d): %q", k, i, s.lang, w, headW, h)
					}
				}
				for _, s := range []struct{ txt, lang string }{{p.sub, "es"}, {p.subEN, "en"}} {
					h := paperFrontExpand(s.txt, s.lang, f, &v)
					if strings.ContainsAny(h, "{}") {
						t.Fatalf("%s %d %s: slot left: %q", k, i, s.lang, h)
					}
					if w := paperTextW(h); w > subW {
						t.Errorf("%s %d %s: subtitle %d px wide (> %d): %q", k, i, s.lang, w, subW, h)
					}
				}
			}
			for i, c := range paperFrontCaptions {
				v := paperFrontVals(f, "cap", c.need)
				for _, s := range []struct{ txt, lang string }{{c.es, "es"}, {c.en, "en"}} {
					h := paperFrontExpand(s.txt, s.lang, f, &v)
					if strings.ContainsAny(h, "{}") {
						t.Fatalf("caption %d %s: slot left: %q", i, s.lang, h)
					}
					if n := len(wrapPx(h, pbPhotoW)); n > 3 {
						t.Errorf("%s caption %d %s: %d lines under the photo: %q", k, i, s.lang, n, h)
					}
				}
			}
			for i, n := range paperLevelResults {
				v := paperFrontVals(f, "r", n.need)
				for _, s := range []struct{ txt, lang string }{{n.es, "es"}, {n.en, "en"}} {
					h := paperFrontExpand(s.txt, s.lang, f, &v)
					if strings.ContainsAny(h, "{}") {
						t.Fatalf("result %d %s: slot left: %q", i, s.lang, h)
					}
					if nl := len(wrapPx(h, pcLW-10)); nl > 6 || utf8.RuneCountInString(h) > 140 {
						t.Errorf("%s result %d %s: %d lines: %q", k, i, s.lang, nl, h)
					}
					if w := worst[s.lang]; len(wrapPx(h, pcLW-10)) > len(wrapPx(w[1], pcLW-10)) || w[1] == "" {
						worst[s.lang] = [2]string{n.head, h}
					}
				}
			}
		}
	}
}

// TestPaperFrontFollowsTheResult: the front page tells what happened in the party: no deaths -> the calm one, a famous
// guest killed -> his name in the headline, a big set piece -> that one, the medal -> the medal one; and every party
// prints its OWN front page (its id or its name), never another party's.
func TestPaperFrontFollowsTheResult(t *testing.T) {
	loadLanguages()
	for _, k := range pfrKeys(t) {
		calm := pfrFacts(k, 5)
		calm.kills, calm.knife = 0, 0
		if p := paperFrontChoose(calm); !p.ok || p.tpl.need != "calm" || !strings.HasPrefix(p.id, "fr:"+k+":") {
			t.Errorf("%s: a party with no deaths prints %q (%s)", k, p.head, p.tpl.need)
		}
		fd := pfrFacts(k, 5)
		fd.deaths = []paperDeath{{who: ptPerson{name: "Zonic"}, cause: "knife", famous: true}}
		if p := paperFrontChoose(fd); p.tpl.need != "famousdead" || !strings.Contains(p.head+p.sub, "ZONIC") && !strings.Contains(p.sub, "Zonic") {
			t.Errorf("%s: a famous guest killed: %q / %q", k, p.head, p.sub)
		}
		ufo := pfrFacts(k, 5)
		ufo.rare = map[string]bool{"ufo": true}
		if p := paperFrontChoose(ufo); p.tpl.need != "rare:ufo" || !strings.Contains(p.head, paperPlaces[k].name) {
			t.Errorf("%s: the UFO party prints %q", k, p.head)
		}
		med := pfrFacts(k, 5)
		med.medalOn, med.objMet = true, true
		got := map[string]bool{}
		for s := int64(0); s < 40; s++ {
			med.seed = s
			p := paperFrontChoose(med)
			got[p.tpl.need] = true
			if !strings.HasPrefix(p.id, "fr:"+k+":") && !strings.Contains(p.head, paperPlaces[k].name) {
				t.Errorf("%s: a front page that does not name the party: %q", k, p.head)
			}
		}
		if !got["medal"] {
			t.Errorf("%s: the medal never makes the front page (%v)", k, got)
		}
	}
}

// TestPaperFrontNoRepeatInARow: the same party played many times in a row in one session never prints the same
// headline, nor the same news of its own, twice in a row (the session remembers the last parties).
func TestPaperFrontNoRepeatInARow(t *testing.T) {
	old := paperSession
	t.Cleanup(func() { paperSession = old })
	loadLanguages()
	for _, k := range pfrKeys(t) {
		paperSession = &paperSessionT{rng: newTestRand(11)}
		prevHead := ""
		var prev map[string]bool
		for run := 0; run < 10; run++ {
			f := plvFullFacts(k, 77, false) // the very same result every time
			f = paperVary(f, k+string(rune('a'+run)))
			p := paperFrontChoose(f)
			if p.head == prevHead {
				t.Errorf("%s run %d: the same headline twice in a row: %q", k, run, p.head)
			}
			prevHead = p.head
			now := map[string]bool{}
			for _, n := range paperLevelPicks(f) {
				now[n.id] = true
				if prev[n.id] {
					t.Errorf("%s run %d: %s again right after the last party", k, run, n.id)
				}
			}
			prev = now
		}
	}
}

// TestPaperFrontMostNewsAreTheParty: the page prints mostly the news of THIS party (its bank first), not the general
// ones: of the small news the layout takes, at least four are of the party (or its events / special news).
func TestPaperFrontMostNewsAreTheParty(t *testing.T) {
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	loadLanguages()
	for _, k := range pfrKeys(t) {
		f := plvFullFacts(k, 21, false)
		own := map[string]bool{}
		for _, p := range paperLevelPicks(f) {
			own[p.es] = true
		}
		if len(own) < 5 {
			t.Errorf("%s: only %d news of the party picked", k, len(own))
		}
		d := newPaperData(f, finishBreak{}, []paperPlayer{{}}, 200, 3, "x", 0)
		_, lay := renderPaper(d, 0)
		n := 0
		for _, b := range lay.briefs {
			if own[b] {
				n++
			}
		}
		if n < 4 {
			t.Errorf("%s: %d of %d small news on the page are of the party", k, n, len(lay.briefs))
		}
		if d.head == tr(paperHeadline(f)) {
			t.Errorf("%s: the page kept the general headline %q", k, d.head)
		}
	}
}

// TestPaperFrontHeadAndNumbersKeepMargins: the headline, the subtitle and the line of numbers (now in the date line,
// between the date and the page count) keep their margins in both languages, 1 and 2 players.
func TestPaperFrontHeadAndNumbersKeepMargins(t *testing.T) {
	pw, lang := paperNoWear, uiLang
	t.Cleanup(func() { paperNoWear, uiLang = pw, lang })
	paperNoWear = true
	loadLanguages()
	for _, l := range []string{"es", "en"} {
		uiLang = l
		for _, k := range pfrKeys(t) {
			for _, f := range pfrWorstFacts(k, 4) {
				for np := 1; np <= 2; np++ {
					pl := make([]paperPlayer, np)
					d := newPaperData(f, finishBreak{}, pl, 3599, 28, "x", 70)
					if sc := 2; paperTextW(d.head)*sc > pbX1-pbX0 {
						t.Fatalf("%s %s: headline too wide: %q", l, k, d.head)
					}
					if paperTextW(d.dek) > pbX1-pbX0-12 {
						t.Errorf("%s %s: subtitle too wide: %q", l, k, d.dek)
					}
					dateR := pbX0 + paperTextW(d.date)
					mw := paperTextW(d.motto)
					m0, m1 := 480-mw/2, 480-mw/2+mw
					rightL := pbX1 - paperTextW(d.dateR)
					if m0-dateR < 12 || rightL-m1 < 12 {
						t.Errorf("%s %s: the numbers %q touch the date line (%d..%d, date ends %d, pages start %d)", l, k, d.motto, m0, m1, dateR, rightL)
					}
				}
			}
		}
	}
}

// TestPaperShotCropAndPrint: the photo of the party is the box around the player, averaged down to the photo's size; an
// empty picture is no photo; and the page prints it inside its frame (nothing outside the photo's box changes).
func TestPaperShotCropAndPrint(t *testing.T) {
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	src := image.NewRGBA(image.Rect(0, 0, screenW, screenH))
	if paperShotCrop(src, 480, 270) != nil {
		t.Fatal("a black picture made a photo")
	}
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			v := uint8((x / 30 * 40) % 256)
			src.Set(x, y, color.RGBA{v, uint8(y % 200), 90, 255})
		}
	}
	im := paperShotCrop(src, 5, 5) // a corner: the box stays inside the picture
	if im == nil || im.Bounds().Dx() != pbPhotoW || im.Bounds().Dy() != pbPhotoH {
		t.Fatalf("crop: %v", im)
	}
	if got := im.RGBAAt(0, 0); got.B != 90 || got.R != 0 {
		t.Errorf("corner crop does not start at the corner: %v", got)
	}
	loadLanguages()
	f := pfrFacts("house", 3)
	d := newPaperData(f, finishBreak{}, []paperPlayer{{}}, 200, 3, "x", 0)
	plain, lay := renderPaper(d, 0)
	d2 := *d
	d2.shot = im
	shot, _ := renderPaper(&d2, 0)
	var box prect
	for _, b := range lay.blocks {
		if b.kind == "photo" {
			box = b
		}
	}
	if box.w == 0 {
		t.Fatal("no photo block")
	}
	inPhoto, outside := 0, 0
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			if plain.RGBAAt(x, y) == shot.RGBAAt(x, y) {
				continue
			}
			if x >= box.x-1 && x <= box.x+pbPhotoW && y >= box.y && y <= box.y+pbPhotoH+1 {
				inPhoto++
			} else {
				outside++
			}
		}
	}
	if inPhoto < pbPhotoW*pbPhotoH/4 || outside > 0 {
		t.Errorf("the real photo changed %d pixels in its box and %d outside", inPhoto, outside)
	}
}
