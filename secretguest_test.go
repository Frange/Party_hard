package main

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// sgGame: a headless party with the secret guest state put back afterwards.
func sgGame(t *testing.T) *Game {
	t.Helper()
	g := scoreGame(t)
	prevDice, prevForce, prevBook, prevNight := secretDice, secretForce, secretBook, nightBook
	prevLH, prevSB, prevSession := g.lh, g.sb, paperSession
	t.Cleanup(func() {
		secretDice, secretForce, secretBook, nightBook = prevDice, prevForce, prevBook, prevNight
		g.lh, g.sb, paperSession = prevLH, prevSB, prevSession
		g.toasts, g.credit = nil, false
	})
	paperSession = &paperSessionT{rng: newTestRand(3)}
	g.lh.closed = true // no level hint plate: the secret guest is chosen at once
	g.sb.t = 1e9
	g.time = 2
	return g
}

// sgStart: what startLevel does for the secret guest, forced, and the first frame that picks him.
func sgStart(t *testing.T, g *Game) *secretRun {
	t.Helper()
	secretForce = 1
	g.secretBegin()
	g.secretGuestTick()
	s := g.secretNow()
	if s == nil || s.gu == nil {
		t.Fatalf("no secret guest in a campaign party (level %d)", g.levelIdx)
	}
	return s
}

// The secret guest is always an ordinary guest: never a stage artist, a VIP invitation carrier, a famous or named
// guest, a special group, a kid or the arsonist (the VIP and his staff are guards: never in the pool). 1 party in 3.
func TestSecretGuestOrdinaryOnlyAndSometimes(t *testing.T) {
	g := sgGame(t)
	// make some guests special: none of them may be chosen
	type undo struct {
		gu         *Guest
		perf, name string
		vip, keep  bool
	}
	var back []undo
	n := 0
	for _, gu := range g.guests {
		if gu.out() {
			continue
		}
		back = append(back, undo{gu, gu.perf, gu.name, gu.vipCard, gu.keep})
		switch n % 5 {
		case 0:
			gu.perf = "dj"
		case 1:
			gu.vipCard = true
		case 2:
			gu.name = "Famoso Falso"
		case 3:
			gu.keep = true
		}
		n++
	}
	t.Cleanup(func() {
		for _, u := range back {
			u.gu.perf, u.gu.name, u.gu.vipCard, u.gu.keep = u.perf, u.name, u.vip, u.keep
		}
	})
	seen := map[*Guest]bool{}
	for seed := int64(1); seed <= 200; seed++ {
		gu := g.secretPick(rand.New(rand.NewSource(seed)))
		if gu == nil {
			t.Fatal("no ordinary guest found")
		}
		seen[gu] = true
		if gu.perf != "" || gu.vipCard || gu.name != "" || gu.keep || gu.py != nil || gu.quirk != "" || gu.out() ||
			(gu.cs != nil && gu.cs.Spec != nil && (g.isFamous(gu.cs.Spec.Name) || isKidSlug(gu.cs.Spec.Name))) {
			t.Fatalf("seed %d: a special guest was chosen: %+v", seed, gu)
		}
	}
	if len(seen) < 5 {
		t.Errorf("only %d different secret guests in 200 parties", len(seen))
	}
	// the odds: about 1 party in 3, with its own dice
	secretForce = 0
	secretDice = rand.New(rand.NewSource(11))
	armed := 0
	for i := 0; i < 600; i++ {
		g.secretBegin()
		if secretBook.armed {
			armed++
		}
	}
	if armed < 150 || armed > 250 {
		t.Errorf("%d of 600 parties with a secret guest, want about 200", armed)
	}
	// never in STEALTH
	secretForce = 1
	st := g.stealth
	g.stealth = true
	g.secretBegin()
	g.stealth = st
	if g.secretNow() != nil {
		t.Error("a secret guest in a STEALTH party")
	}
}

// Found by the player: one toast, the bonus paid once in the final total (never multiplied) and shown in the
// newspaper; his kill counts ONCE like any other kill. Killed by somebody else: no bonus.
func TestSecretGuestBonusOnce(t *testing.T) {
	g := sgGame(t)
	s := sgStart(t, g)
	gu := s.gu
	nk := gu.nick
	t.Cleanup(func() { gu.nick = nk })
	gu.nick = "Pepe Secreto" // the name the game gives him (the test game has no name generator)
	g.points = 1000
	k0 := g.run.killsOf(0) + g.run.killsOf(1)
	g.toasts = nil
	g.credit = true
	g.killGuest(gu, false)
	g.killGuest(gu, false) // again: nothing more
	g.secretKilled(gu, true)
	g.credit = false
	if k := g.run.killsOf(0) + g.run.killsOf(1); k != k0+1 {
		t.Errorf("the secret guest counted %d kills, want 1", k-k0)
	}
	nt := 0
	for _, tt := range g.toasts {
		if tt.secretGuest > 0 {
			nt++
			if tt.secretGuest != secretGuestPts || tt.name != "Pepe Secreto" {
				t.Errorf("toast %+v", tt)
			}
		}
	}
	if nt != 1 {
		t.Errorf("%d secret guest toasts, want 1", nt)
	}
	if secretGuestPts < 200 || secretGuestPts > 400 {
		t.Errorf("bonus %d out of 200-400", secretGuestPts)
	}
	g.endTime = g.time
	fin := g.previewFinish()
	if fin.secret != secretGuestPts || fin.total != fin.base+fin.chain+fin.clean+fin.streak+fin.killExtra+fin.complete+fin.unseen+fin.speed+fin.finalExtra+fin.reto+fin.secret {
		t.Fatalf("breakdown %+v", fin)
	}
	g.finishScore()
	g.finishScore()
	if g.run.fin.secret != secretGuestPts || g.points != g.run.fin.total || g.run.fin.total < fin.total {
		t.Errorf("after finishScore: secret %d points %d (preview %d)", g.run.fin.secret, g.points, fin.total)
	}
	found := false
	for _, r := range g.paperDataNow().score {
		if r[0] == tr("Invitado secreto") && r[1] == "+300" {
			found = true
		}
	}
	if !found {
		t.Error("the newspaper does not show the secret guest's points")
	}
	f := g.paperFactsNow()
	if f.secretGot.name == "" || len(paperSpecialBriefs(f)) == 0 || !strings.Contains(paperSpecialBriefs(f)[0].es, f.secretGot.name) {
		t.Errorf("no news of the secret guest: %+v", f.secretGot)
	}
	// somebody else got him: lost, no points
	g.run = runStats{}
	s = sgStart(t, g)
	g.killGuest(s.gu, false)
	if !s.lost || s.got || g.secretBonus() != 0 {
		t.Errorf("killed by another hand: lost %v got %v bonus %d", s.lost, s.got, g.secretBonus())
	}
	// a new level: nothing leaks
	g.lvl = &Level{}
	if g.secretNow() != nil || g.secretBonus() != 0 {
		t.Error("the secret guest leaked into a new party")
	}
}

// The night's winner only comes with data and a name the game already gave; nothing is printed otherwise.
func TestNightWinnerOnlyWithData(t *testing.T) {
	g := sgGame(t)
	secretBook = secretRun{}
	nightBook.last = nil
	for _, gu := range g.guests {
		gu.drinks, gu.danceT = 0, 0
	}
	if w := g.paperNightNow(); len(w) != 0 {
		t.Fatalf("winners with no data: %+v", w)
	}
	if b := paperSpecialBriefs(g.paperFactsNow()); len(b) != 0 {
		t.Fatalf("special news with no data: %+v", b)
	}
	a, b := liveGuest(g, 0), liveGuest(g, 1)
	an, bn, ann, bnn := a.name, b.name, a.nick, b.nick
	t.Cleanup(func() { a.name, b.name, a.nick, b.nick = an, bn, ann, bnn; a.drinks, b.drinks = 0, 0 })
	a.name, a.nick = "", ""
	a.drinks = 9 // the most, but no name: he cannot win
	b.name, b.drinks = "Rosa Ponche", 4
	w := g.paperNightNow()
	if len(w) != 1 || w[0].kind != "drunk" || w[0].who.name != "Rosa Ponche" || w[0].n != 4 {
		t.Fatalf("winners %+v", w)
	}
	if a.nick != "" {
		t.Error("the paper drew a name for a guest")
	}
	sp := paperSpecialBriefs(g.paperFactsNow())
	if len(sp) != 1 || !strings.Contains(sp[0].es, "Rosa Ponche") || !strings.Contains(sp[0].en, "Rosa Ponche") {
		t.Fatalf("night news %+v", sp)
	}
	// it takes the room of a news of the place: still paperLevelRoom news of the party at most (3 before v1.6.1)
	f := g.paperFactsNow()
	if n := len(paperLevelBriefs(f)); n > paperLevelRoom {
		t.Errorf("%d news of the party, want <= %d", n, paperLevelRoom)
	}
	// it reaches the page
	d := g.paperDataNow()
	got := false
	for _, br := range d.briefs {
		if strings.Contains(br.es, "Rosa Ponche") {
			got = true
		}
	}
	if !got {
		t.Error("the night's winner is not in the paper's list")
	}
}

// Every special news, with the longest names, fits a small column (<= 6 lines, <= 130 runes) on a real page, in both
// languages; and a page with the fullest score table (RETO x3/x5, streak, RETO, secret guest) keeps its layout.
func TestSecretAndNightNewsFit(t *testing.T) {
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	loadLanguages()
	const colW = pcLW - 10
	names := []ptPerson{{name: "Maximiliana Robledo", fem: true}, {name: "Wilfredo Fernández"}, {name: "Wwwwwwwwwwwwwwwwwwww"}}
	var texts [][2]string
	texts = append(texts, paperSecretTexts...)
	for _, k := range []string{"drunk", "dance", "last"} {
		texts = append(texts, paperNightTexts[k]...)
	}
	heads := []string{paperSecretHead, paperNightHead}
	for i, tx := range texts {
		head := heads[minI(i/len(paperSecretTexts), 1)]
		for _, p := range names {
			v := ptVals{G: p, N: 88}
			for li, lang := range []string{"es", "en"} {
				s := ptExpand(tx[li], lang, &v)
				if strings.ContainsAny(s, "{}") {
					t.Fatalf("slot left: %q", s)
				}
				if nl := len(wrapPx(s, colW)); nl > 6 {
					t.Errorf("%d lines: %q", nl, s)
				}
				if r := utf8.RuneCountInString(s); r > 130 {
					t.Errorf("%d runes: %q", r, s)
				}
				h := head
				if lang == "en" {
					h = paperBriefHeads[head]
				}
				tplCheckOnPage(t, "special "+lang, h, s)
			}
		}
	}
	// the fullest score table on a page with both special news first
	for _, lang := range []string{"es", "en"} {
		inLang(t, lang, func() {
			for _, two := range []bool{false, true} {
				f := paperFacts{level: "7", levelN: 7, kills: 14, knife: 9, seed: 99, secretGot: names[0],
					night: []paperWinner{{"dance", names[1], 12}}}
				fin := finishBreak{base: 1210, chain: 180, clean: 60, streak: 54, streakBest: 9, killExtra: 600, complete: bonusComplete,
					unseen: bonusUnseen, speed: 40, finalExtra: 900, reto: 700, secret: secretGuestPts, total: 9999, wallet: 9999, challenge: true}
				pl := []paperPlayer{{kills: [kcN]int{kcKnife: 9}, chainMax: 6, clean: 4}}
				if two {
					pl = append(pl, paperPlayer{kills: [kcN]int{kcKnife: 4}, chainMax: 3, coop: coopStats{points: 570}, title: "Rey de la pista"})
				}
				d := newPaperData(f, fin, pl, 187, 9, "ENTER: siguiente fiesta", 2)
				hasRow := false
				for _, r := range d.score {
					hasRow = hasRow || r[0] == tr("Invitado secreto")
				}
				if !hasRow {
					t.Fatalf("%s two=%v: no secret guest row", lang, two)
				}
				_, lay := renderPaper(d, 0)
				var leaves []prect
				scoreOK := false
				for _, b := range lay.blocks {
					switch b.kind {
					case "stats", "brief", "photo", "story", "quote", "score":
						if !prInside(b, prect{"", 0, 0, screenW, screenH}) {
							t.Fatalf("%s two=%v: block %v outside the page", lang, two, b)
						}
						leaves = append(leaves, b)
						scoreOK = scoreOK || b.kind == "score"
					}
				}
				if !scoreOK {
					t.Fatalf("%s two=%v: no score box", lang, two)
				}
				for i := range leaves {
					for j := i + 1; j < len(leaves); j++ {
						if prHit(leaves[i], leaves[j]) {
							t.Fatalf("%s two=%v: blocks overlap: %v and %v", lang, two, leaves[i], leaves[j])
						}
					}
				}
				for i := range lay.texts {
					for j := i + 1; j < len(lay.texts); j++ {
						a, b := lay.texts[i], lay.texts[j]
						if prHit(prect{"", a.x, a.y, a.w, a.h}, prect{"", b.x, b.y, b.w, b.h}) {
							t.Errorf("%s two=%v: %q overlaps %q", lang, two, a.s, b.s)
						}
					}
				}
			}
		})
	}
}
