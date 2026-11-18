package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// ---- the news of each party (newspaper_party.go) -------------------------------------------------------------------

// plvKeys: the banks every visible party of the list must have (retired parties excluded).
func plvKeys(t *testing.T) []string {
	t.Helper()
	var keys []string
	for i := 0; i < campaignLen(); i++ {
		if k := paperLevelKeyOf(i); k != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) != 25 { // (v1.7.0: the PARQUE DE ATRACCIONES left)
		t.Fatalf("%d visible parties, want 25", len(keys))
	}
	return keys
}

// plvNeeds: every need a news may ask for.
func plvNeedKnown(n string) bool {
	switch {
	case n == "", n == "dead", n == "famousdead", n == "famous", n == "guest", n == "vip", n == "vipdead", n == "police",
		n == "calm", n == "many", n == "animal":
		return true
	case strings.HasPrefix(n, "dead:"):
		_, ok := paperCauses[n[5:]]
		return ok
	case strings.HasPrefix(n, "event:"), strings.HasPrefix(n, "rare:"):
		return true
	}
	return false
}

// TestPaperLevelBankEveryParty: each of the 26 visible parties has at least 30 news, in Spanish AND English (the same
// count: every news carries both), all different, with the same slots in both languages, a known need, a translated
// section head; a mix of news about what happened (needs a fact) and news about the place (needs nothing); and no slot
// that only exists in the facts a news did not ask for ({V}/{C} need a death, {F} a famous guest, {I} the VIP).
func TestPaperLevelBankEveryParty(t *testing.T) {
	loadLanguages()
	seen := map[string]string{}
	for _, k := range plvKeys(t) {
		bank := paperLevelBank[k]
		es, en, facts, place := 0, 0, 0, 0
		for i, n := range bank {
			id := paperLevelID(k, i)
			if strings.TrimSpace(n.es) != "" {
				es++
			}
			if strings.TrimSpace(n.en) != "" {
				en++
			}
			if n.es == n.en {
				t.Errorf("%s: not translated: %q", id, n.es)
			}
			if !plvNeedKnown(n.need) {
				t.Errorf("%s: unknown need %q", id, n.need)
			}
			if n.need == "" {
				place++
			} else {
				facts++
			}
			if _, ok := langDataEN[n.head]; !ok {
				t.Errorf("%s: section head %q has no English", id, n.head)
			}
			if a, b := strings.Join(tplSlots(n.es), ","), strings.Join(tplSlots(n.en), ","); a != b {
				t.Errorf("%s: slots differ: es %s / en %s", id, a, b)
			}
			for _, s := range tplSlots(n.es + n.en) {
				ok := true
				switch s {
				case "V", "C":
					ok = n.need == "dead" || strings.HasPrefix(n.need, "dead:") || n.need == "famousdead"
				case "F":
					ok = n.need == "famous"
				case "I":
					ok = n.need == "vip" || n.need == "vipdead"
				case "G":
				default:
					ok = false
				}
				if !ok {
					t.Errorf("%s: slot {%s} with need %q", id, s, n.need)
				}
			}
			for _, s := range []string{n.es, n.en} {
				if prev, dup := seen[s]; dup {
					t.Errorf("%s repeats %s: %q", id, prev, s)
				}
				seen[s] = id
			}
		}
		if es < 30 || en < 30 || es != en {
			t.Errorf("%s: %d news in Spanish, %d in English (want >= 30 each, the same)", k, es, en)
		}
		if facts < 10 || place < 15 {
			t.Errorf("%s: %d news about what happened, %d about the place", k, facts, place)
		}
	}
}

// plvFullFacts: a party where everything happened (every cause of death, famous dead and alive, guests, the VIP...).
func plvFullFacts(key string, seed int64, vipDead bool) paperFacts {
	f := paperFacts{level: "3", levelN: 3, kills: 20, knife: 20, seen: 1, secs: 200, seed: seed, levelKey: key,
		units: 1 << unitPolice, cuffed: 1}
	for c := range paperCauses {
		f.deaths = append(f.deaths, paperDeath{who: ptPerson{name: "Fulgencio Pérez"}, cause: c})
	}
	f.deaths = append(f.deaths, paperDeath{who: ptPerson{name: "Doctor Bacterio"}, cause: "knife", famous: true})
	f.famous = []ptPerson{{name: "Doctor Bacterio"}}
	f.guests = []ptPerson{{name: "Loreto", fem: true}}
	f.vip, f.vipHere, f.vipDead = ptPerson{name: "el Chef Estrella", en: "the Star Chef"}, true, vipDead
	f.animalKinds = []string{"dog"}
	return f
}

// TestPaperLevelNeedsAreFacts: with no facts a party prints only news about its place (never an invented death, famous
// guest or VIP); a news about a cause of death is printed only when someone died that way; with facts, some news
// about what happened do get printed; and every news of every bank can be printed.
func TestPaperLevelNeedsAreFacts(t *testing.T) {
	printed := map[string]bool{}
	for _, k := range plvKeys(t) {
		for seed := int64(1); seed <= 60; seed++ {
			// nothing happened that a news could tell (kills but no names, no famous, no VIP, no police)
			f := paperFacts{level: "3", seed: seed, kills: 3, knife: 3, levelKey: k}
			// (v1.6.x: the page asks for paperLevelRoom news; the only facts left are the shared ones about the result
			// itself, "lv:*:", which are true of any party: few kills, nobody saw anything...)
			picks := paperLevelPicks(f)
			if len(picks) != paperLevelRoom {
				t.Fatalf("%s seed %d: %d news with no facts, want %d", k, seed, len(picks), paperLevelRoom)
			}
			for _, p := range picks {
				if p.fact && !strings.HasPrefix(p.id, "lv:*:") {
					t.Errorf("%s seed %d: news needing a fact with no facts: %q", k, seed, p.es)
				}
				if p.fact && !paperFrontNeedOK(f, plvNewsOf(t, p.id).need) {
					t.Errorf("%s seed %d: a result that did not happen: %q", k, seed, p.es)
				}
			}
			// one death by fire only: no other cause is told
			f.deaths = []paperDeath{{who: ptPerson{name: "Paco Gómez"}, cause: "fire"}}
			for _, p := range paperLevelPicks(f) {
				n := plvNewsOf(t, p.id)
				if strings.HasPrefix(n.need, "dead:") && n.need != "dead:fire" || n.need == "famousdead" || n.need == "famous" ||
					strings.HasPrefix(n.need, "vip") || n.need == "police" || n.need == "calm" {
					t.Errorf("%s seed %d: need %q printed without it: %q", k, seed, n.need, p.es)
				}
				if strings.Contains(p.es, "{") || strings.Contains(p.en, "{") {
					t.Errorf("%s: slot left: %q / %q", p.id, p.es, p.en)
				}
			}
			// everything happened
			for _, vd := range []bool{false, true} {
				full := plvFullFacts(k, seed, vd)
				picks := paperLevelPicks(full)
				nFacts, nDeaths := 0, 0
				for _, p := range picks {
					printed[p.id] = true
					if p.fact {
						nFacts++
					}
					if n := plvNewsOf(t, p.id).need; strings.HasPrefix(n, "dead") || n == "famousdead" {
						nDeaths++
					}
				}
				if nDeaths > 1 {
					t.Errorf("%s seed %d: %d news about deaths on one page (the same death told twice)", k, seed, nDeaths)
				}
				if nFacts == 0 {
					t.Errorf("%s seed %d: no news about what happened", k, seed)
				}
			}
			calm := paperFacts{level: "3", seed: seed, levelKey: k}
			for _, p := range paperLevelPicks(calm) {
				printed[p.id] = true
			}
		}
		// the rarest needs: force each news once
		for i, n := range paperLevelBank[k] {
			f := plvFullFacts(k, 1, n.need == "vipdead")
			if n.need == "calm" {
				f.kills, f.knife, f.deaths = 0, 0, nil
			}
			if !paperLevelNeedOK(f, n.need) {
				t.Errorf("%s: need %q never met even when everything happened", paperLevelID(k, i), n.need)
			}
		}
	}
	missing := 0
	for _, k := range plvKeys(t) {
		for i, n := range paperLevelBank[k] {
			if !printed[paperLevelID(k, i)] && n.need != "calm" && n.need != "vip" && n.need != "vipdead" {
				missing++
			}
		}
	}
	if missing > 26*6 {
		t.Errorf("%d news were never printed in 60 seeds per party", missing)
	}
}

func plvNewsOf(t *testing.T, id string) paperLevelTpl {
	t.Helper()
	for i, n := range paperLevelResults { // the shared news about the result (newspaper_party_island.go)
		if paperLevelID("*", i) == id {
			return n
		}
	}
	for k, bank := range paperLevelBank {
		for i, n := range bank {
			if paperLevelID(k, i) == id {
				return n
			}
		}
	}
	t.Fatalf("no news %s", id)
	return paperLevelTpl{}
}

// TestPaperLevelWorstCasesFit: every news, filled with the longest names it may get (famous guests of the game, the
// longest guest names, the VIPs, every cause of death), in Spanish and English: no slot left, no word wider than the
// column, at most 6 lines, and the longest one of each party, printed on a real page, stays inside its box (tplCheckOnPage).
func TestPaperLevelWorstCasesFit(t *testing.T) {
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	loadLanguages()
	people, fam, _, _, _ := tplWorst(tplAllFamous())
	long := []ptPerson{{name: "Maximiliana Robledo", fem: true}, {name: "Wilfredo Fernández"}} // 19-20 runes, like the nicks
	persons := append(append(append([]ptPerson{}, people...), fam...), long...)
	var vips []ptPerson // the widest VIP names in each language
	var bestES, bestEN ptPerson
	for i := range vipDefs {
		p := paperVIPName(&vipDefs[i])
		if paperTextW(p.name) > paperTextW(bestES.name) {
			bestES = p
		}
		if paperTextW(p.form("", "en")) > paperTextW(bestEN.form("", "en")) {
			bestEN = p
		}
	}
	vips = append(vips, bestES, bestEN)
	// the longest predicate of each cause in each language is what matters: two of them are enough
	causes := []string{}
	var cES, cEN string
	for c, p := range paperCauses {
		if cES == "" || paperTextW(p[0]) > paperTextW(paperCauses[cES][0]) {
			cES = c
		}
		if cEN == "" || paperTextW(p[1]) > paperTextW(paperCauses[cEN][1]) {
			cEN = c
		}
	}
	causes = append(causes, cES, cEN)
	const colW = pcLW - 10
	for _, k := range plvKeys(t) {
		// the news of the party with the most lines (in each language) is also printed on a real page
		pageW := map[string]string{}
		pageHead := map[string]string{}
		pageID := map[string]string{}
		for i, n := range paperLevelBank[k] {
			id := paperLevelID(k, i)
			worst := map[string]string{}
			for _, P := range persons {
				for _, c := range causes {
					for _, I := range vips {
						v := ptVals{P: P, Q: P, F: P, V: P, G: P, I: I, C: c, N: 9, M: 88}
						for lang, s := range map[string]string{"es": ptExpand(n.es, "es", &v), "en": ptExpand(n.en, "en", &v)} {
							if strings.ContainsAny(s, "{}") {
								t.Fatalf("%s %s: slot left: %q", id, lang, s)
							}
							if paperTextW(s) > paperTextW(worst[lang]) {
								worst[lang] = s
							}
						}
					}
				}
			}
			for _, lang := range []string{"es", "en"} {
				w := worst[lang]
				for _, word := range splitWords(w) {
					if paperTextW(word) > colW {
						t.Errorf("%s: the word %q is wider than the column", id, word)
					}
				}
				nl := len(wrapPx(w, colW))
				if nl > 6 {
					t.Errorf("%s %s: %d lines in a small column: %q", id, lang, nl, w)
				}
				if r := utf8.RuneCountInString(w); r > 130 {
					t.Errorf("%s %s: %d characters: %q", id, lang, r, w)
				}
				if p := pageW[lang]; p == "" || nl > len(wrapPx(p, colW)) || (nl == len(wrapPx(p, colW)) && paperTextW(w) > paperTextW(p)) {
					pageW[lang], pageHead[lang], pageID[lang] = w, n.head, id
				}
			}
		}
		for _, lang := range []string{"es", "en"} {
			tplCheckOnPage(t, pageID[lang]+" "+lang, pageHead[lang], pageW[lang])
		}
	}
}

// TestPaperLevelSessionNoRepeat: the same party played again and again in one session does not print the same news
// of its bank in two parties in a row.
func TestPaperLevelSessionNoRepeat(t *testing.T) {
	old := paperSession
	t.Cleanup(func() { paperSession = old })
	paperSession = &paperSessionT{rng: newTestRand(9)}
	for _, k := range []string{"house", "pirate", "alcala"} {
		var prev map[string]bool
		for run := 0; run < 12; run++ {
			f := plvFullFacts(k, int64(run), false)
			f = paperVary(f, k+string(rune('a'+run)))
			now := map[string]bool{}
			for _, p := range paperLevelPicks(f) {
				now[p.id] = true
				if prev[p.id] {
					t.Errorf("%s run %d: %s again right after the last party: %q", k, run, p.id, p.es)
				}
			}
			prev = now
		}
	}
}

// TestPaperLevelFromGame: a real party: the deaths are written down with their cause (electrocuted, poisoned, and an
// odd one) and the guest's name, a new level starts a new book, and the page prints the news of the party's bank.
func TestPaperLevelFromGame(t *testing.T) {
	old := paperSession
	t.Cleanup(func() { paperSession = old; elecDeathNext = false })
	paperSession = &paperSessionT{rng: newTestRand(5)}
	g := scoreGame(t)
	a, b, c := liveGuest(g, 0), liveGuest(g, 1), liveGuest(g, 2)
	a.name, b.name, c.name = "Pepe Electro", "Rosa Veneno", "Toni Raro"
	g.killGuestElec(a, false)
	b.poison = 0.01
	if !g.updatePoison(b, 0.1) {
		t.Fatal("the poison did not kill")
	}
	g.killGuest(c, false)
	f := g.paperFactsNow()
	want := map[string]string{"Pepe Electro": "elec", "Rosa Veneno": "poison", "Toni Raro": "other"}
	if len(f.deaths) != 3 {
		t.Fatalf("deaths: %+v", f.deaths)
	}
	for _, d := range f.deaths {
		if want[d.who.name] != d.cause {
			t.Errorf("%s died of %q, want %q", d.who.name, d.cause, want[d.who.name])
		}
	}
	if f.levelKey != paperLevelKeyOf(g.levelIdx) || f.levelKey == "" {
		t.Fatalf("level key %q for index %d", f.levelKey, g.levelIdx)
	}
	picks := paperLevelPicks(f)
	if len(picks) == 0 {
		t.Fatal("no news of the party")
	}
	d := g.paperDataNow()
	found := 0
	for _, p := range picks {
		for _, br := range d.briefs {
			if br.es == paperBriefText(paperBrief{p.head, p.es, p.en}) {
				found++
			}
		}
	}
	if found != len(picks) {
		t.Errorf("%d of %d news of the party reach the page", found, len(picks))
	}
	// a new level: a new book
	g.lvl = &Level{}
	if len(paperDeathsOf(g)) != 0 {
		t.Error("the deaths of the last party leaked into a new one")
	}
}

// TestPaperDeathCallersExist: the functions of the game that tell how a guest died still exist with those names (a
// rename would quietly turn their deaths into "other").
func TestPaperDeathCallersExist(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	var src strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	all := src.String()
	for _, c := range paperDeathCallers {
		name := strings.TrimPrefix(c.fn, "(*Game).")
		if !strings.Contains(all, "func (g *Game) "+name+"(") {
			t.Errorf("%s (cause %s) is not a function of the game any more", c.fn, c.cause)
		}
	}
}
