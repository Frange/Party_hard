package main

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// pgGame: a headless campaign party with the personality / bad-day / secret guest state put back afterwards.
func pgGame(t *testing.T) *Game {
	t.Helper()
	g := sgGame(t)
	prevPD, prevBD, prevPB, prevBB := personaDice, badDice, personaBook, badBook
	prevPF, prevBF := *personaFlag, *badDayFlag
	t.Cleanup(func() {
		personaDice, badDice, personaBook, badBook = prevPD, prevBD, prevPB, prevBB
		*personaFlag, *badDayFlag = prevPF, prevBF
	})
	*personaFlag, *badDayFlag = "", 0
	personaDice, badDice = rand.New(rand.NewSource(11)), rand.New(rand.NewSource(12))
	return g
}

// pgGuest: a fresh guest state for one pick (free, idle, on his own).
func pgReset(g *Game, gu *Guest, at Vec) {
	gu.pos, gu.state, gu.timer, gu.dur, gu.path, gu.next = at, gIdle, 0, 0, nil, gIdle
	gu.need, gu.drunk, gu.hurry, gu.leader = 0, 0, false, nil
	if p := gu.partner; p != nil {
		p.partner, p.state, p.timer = nil, gIdle, 1
	}
	gu.partner = nil
	g.seatFree(gu)
}

// Some (15-25 %) ordinary guests get a personality; never a special guest, the secret guest or the bad-day guest; the
// guests and the total stay the same.
func TestGuestPersonalitySelection(t *testing.T) {
	g := pgGame(t)
	n0, tot0 := len(g.guests), g.total
	special := map[*Guest]bool{}
	i := 0
	type undo struct {
		gu   *Guest
		perf string
		vip  bool
		keep bool
	}
	var back []undo
	for _, gu := range g.guests {
		if gu.out() || i >= 9 {
			continue
		}
		back = append(back, undo{gu, gu.perf, gu.vipCard, gu.keep})
		switch i % 3 {
		case 0:
			gu.perf = "dj"
		case 1:
			gu.vipCard = true
		case 2:
			gu.keep = true
		}
		special[gu] = true
		i++
	}
	t.Cleanup(func() {
		for _, u := range back {
			u.gu.perf, u.gu.vipCard, u.gu.keep = u.perf, u.vip, u.keep
		}
	})
	got, cands := 0, 0
	for seed := int64(1); seed <= 40; seed++ {
		personaDice, secretDice, badDice = rand.New(rand.NewSource(seed)), rand.New(rand.NewSource(seed+100)), rand.New(rand.NewSource(seed+200))
		secretForce, *badDayFlag = 1, 1
		g.time = 4
		g.secretBegin()
		g.secretGuestTick() // the secret guest first
		g.personaBegin()
		badBook.at = 0
		g.personaTick() // the bad-day guest and the personalities
		sec, bad := g.secretNow(), g.badNow()
		if sec == nil || sec.gu == nil || bad == nil || bad.gu == nil {
			t.Fatal("no secret or bad-day guest in a forced campaign party")
		}
		if sec.gu == bad.gu {
			t.Fatal("the bad-day guest is the secret guest")
		}
		for _, gu := range g.guests {
			p := g.personaOf(gu)
			if p == psUndecided {
				if personaBook.of[gu] == psPlain {
					cands++
				}
				continue
			}
			cands++
			got++
			if special[gu] || gu == sec.gu || gu == bad.gu {
				t.Fatalf("seed %d: a special/secret/bad-day guest got a personality", seed)
			}
		}
		if special[bad.gu] || g.personaOf(bad.gu) != psUndecided {
			t.Fatal("the bad-day guest is special or has a personality")
		}
	}
	rate := float64(got) / float64(cands)
	if rate < 0.15 || rate > 0.25 {
		t.Errorf("personality rate %.3f out of 15-25 %% (%d of %d)", rate, got, cands)
	}
	if len(g.guests) != n0 || g.total != tot0 {
		t.Errorf("guests %d->%d, total %d->%d", n0, len(g.guests), tot0, g.total)
	}
	// outside the party (another level): nothing leaks
	g.lvl = &Level{}
	if g.personaLive() != nil || g.badNow() != nil {
		t.Error("personalities leaked into another party")
	}
}

// Each personality changes a measurable behaviour: the dancer goes to the floor more and longer, the glutton to the bar,
// the shy one less to the crowd, the snitch sees farther and warns sooner.
func TestGuestPersonalityBehaviour(t *testing.T) {
	g := pgGame(t)
	g.personaBegin()
	d := g.lvl.Def
	if len(d.Dance) == 0 || len(g.lvl.POIs["drink"]) == 0 {
		t.Fatalf("level %d has no dance floor or bar for the test", g.levelIdx)
	}
	gu := liveGuest(g, 0)
	home := gu.pos
	type stat struct {
		dance, drink, n int
		danceDur        float64
	}
	run := func(p persona) stat {
		personaBook.of[gu] = p
		g.rng = rand.New(rand.NewSource(5))
		var s stat
		for i := 0; i < 600; i++ {
			pgReset(g, gu, home)
			g.guestPick(gu)
			if gu.state == gGoto && gu.next == gDance {
				s.dance++
				s.danceDur += gu.dur
			}
			if gu.state == gGoto && gu.next == gDrink {
				s.drink++
			}
			s.n++
		}
		pgReset(g, gu, home)
		return s
	}
	plain, dancer, glutton, shy := run(psPlain), run(psDancer), run(psGlutton), run(psShy)
	t.Logf("dance %%: plain %d dancer %d shy %d; drink: plain %d glutton %d (of %d)", plain.dance, dancer.dance, shy.dance, plain.drink, glutton.drink, plain.n)
	if dancer.dance < plain.dance*3/2 || dancer.danceDur/float64(dancer.dance) < 1.2*plain.danceDur/float64(maxI(plain.dance, 1)) {
		t.Errorf("the dancer does not dance more/longer: %+v vs %+v", dancer, plain)
	}
	if glutton.drink < plain.drink*3/2 {
		t.Errorf("the glutton does not go to the bar more: %d vs %d", glutton.drink, plain.drink)
	}
	if shy.dance*10 > plain.dance*8 {
		t.Errorf("the shy one dances as much: %d vs %d", shy.dance, plain.dance)
	}
	// the snitch
	personaBook.of[gu] = psSnitch
	if g.guestSight(gu) <= guestRange*1.2 || g.personaAlarmK(gu) >= 1 {
		t.Errorf("snitch sight %.0f alarm x%.2f", g.guestSight(gu), g.personaAlarmK(gu))
	}
	o := liveGuest(g, 1)
	seers := []*Guest{o, gu}
	g.snitchFirst(seers)
	if seers[0] != gu || seers[1] != o {
		t.Error("the snitch is not the first witness")
	}
	personaBook.of[gu] = psPlain
	if g.guestSight(gu) != guestRange || g.personaAlarmK(gu) != 1 {
		t.Error("a plain guest changed his sight")
	}
	// the shy one runs from a kill near him (and a plain one does not)
	personaBook.of[gu], personaBook.of[o] = psShy, psPlain
	pgReset(g, gu, home)
	pgReset(g, o, Vec{home.X + 10, home.Y})
	gu.timer, o.timer = 5, 5
	v := liveGuest(g, 2)
	vp := v.pos
	t.Cleanup(func() { v.pos = vp })
	v.pos = Vec{home.X + 40, home.Y}
	g.killGuest(v, false)
	if gu.state != gScared || o.state == gScared {
		t.Errorf("after a kill nearby: shy %v plain %v", gu.state, o.state)
	}
}

// The bad-day guest: 1 party in 4-5, pesters others (some walk away, some fight), and his points come once, only when
// a player eliminated him.
func TestBadDayGuest(t *testing.T) {
	g := pgGame(t)
	armed := 0
	for i := 0; i < 900; i++ {
		g.personaBegin()
		if badBook.armed {
			armed++
		}
	}
	if r := float64(armed) / 900; r < 0.17 || r > 0.28 {
		t.Errorf("bad day in %.2f of the parties, want about 1 in 4-5", r)
	}
	*badDayFlag = 1
	g.time = 4
	g.personaBegin()
	g.personaTick()
	s := g.badNow()
	if s == nil || s.gu == nil {
		t.Fatal("no bad-day guest forced")
	}
	if g.secretCandidate(s.gu) {
		t.Error("the bad-day guest may still be chosen as the secret guest")
	}
	intro := badKinds[s.kind].intro
	if s.gu.icon != intro {
		t.Errorf("no intro line over his head: %q", s.gu.icon)
	}
	// let him pester for a while (only him and the guests are updated)
	for f := 0; f < 60*90 && s.pester < 12; f++ {
		g.time += 1.0 / 60
		g.personaTick()
		for _, gu := range g.guests {
			g.updateGuest(gu, 1.0/60)
		}
	}
	t.Logf("pester %d apart %d fight %d", s.pester, s.apart, s.fight)
	if s.pester < 5 || s.apart == 0 || s.fight == 0 {
		t.Errorf("he hardly pestered anybody: %+v", *s)
	}
	// eliminated by a player: +badDayPts once, in the breakdown and the newspaper
	nk := s.gu.nick
	t.Cleanup(func() { s.gu.nick = nk })
	s.gu.nick = "Paco Gruñón"
	g.credit = true
	g.killGuest(s.gu, false)
	g.killGuest(s.gu, false)
	g.badKilled(s.gu, true)
	g.credit = false
	if !s.got || g.badBonus() != badDayPts {
		t.Fatalf("got %v bonus %d", s.got, g.badBonus())
	}
	g.endTime = g.time
	fin := g.previewFinish()
	if fin.badday != badDayPts {
		t.Errorf("breakdown %+v", fin)
	}
	g.finishScore()
	g.finishScore()
	if g.run.fin.badday != badDayPts {
		t.Errorf("after finishScore badday %d", g.run.fin.badday)
	}
	row := false
	for _, r := range g.paperDataNow().score {
		row = row || r[0] == tr("Invitado con mal día") && r[1] == "+200"
	}
	if !row {
		t.Error("no bad-day row in the score table")
	}
	f := g.paperFactsNow()
	f.secretGot, f.night, f.bday = ptPerson{}, nil, paperBday{}
	br := paperSpecialBriefs(f)
	if len(br) != 1 || !strings.Contains(br[0].es, "Paco Gruñón") || !strings.Contains(br[0].en, "Paco Gruñón") {
		t.Errorf("no bad-day news with his name: %+v", br)
	}
	// killed by another hand: lost, no points, no news
	g.run = runStats{}
	g.personaBegin()
	g.personaTick()
	s = g.badNow()
	g.killGuest(s.gu, false)
	if !s.lost || g.badBonus() != 0 || g.badFound().name != "" {
		t.Errorf("killed by another: lost %v bonus %d", s.lost, g.badBonus())
	}
}

// Every text of the personalities and the bad day: Spanish and English, short, and the news fit their column.
func TestBadDayTextsESEN(t *testing.T) {
	var all []string
	for _, k := range badKinds {
		all = append(all, k.intro)
		all = append(all, k.pest...)
	}
	all = append(all, badApart...)
	all = append(all, badFight...)
	all = append(all, badBear...)
	all = append(all, "¡Ay!", "Alguien ha venido con un mal día (nube gris)", "Fin de su mal día: +%d al ganar la fiesta",
		"Invitado con mal día", paperBadHead)
	for _, s := range all {
		en, ok := langDataEN[s]
		if !ok || en == "" {
			t.Errorf("no English for %q", s)
		}
		if utf8.RuneCountInString(s) > 48 || utf8.RuneCountInString(en) > 52 {
			t.Errorf("too long: %q / %q", s, en)
		}
	}
	const colW = pcLW - 10
	for _, tx := range paperBadTexts {
		for _, p := range []ptPerson{{name: "Maximiliana Robledo", fem: true}, {name: "Wilfredo Fernández"}} {
			v := ptVals{G: p}
			for li, lang := range []string{"es", "en"} {
				s := ptExpand(tx[li], lang, &v)
				if strings.ContainsAny(s, "{}") || len(wrapPx(s, colW)) > 6 || utf8.RuneCountInString(s) > 130 {
					t.Errorf("bad news %q", s)
				}
			}
		}
	}
	if paperBriefHeads[paperBadHead] == "" {
		t.Error("no English head for the bad-day news")
	}
	for p := psPlain; p <= psSnitch; p++ {
		b := personaPix(p)
		if b.w != 9 || b.h != 9 {
			t.Errorf("icon %d is %dx%d, want 9x9 like the secret star", p, b.w, b.h)
		}
	}
}

// The fullest score table (RETO, secret guest AND bad-day guest) and the bad-day news still fit the page, ES/EN, 1-2P.
func TestBadDayPaperFits(t *testing.T) {
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	loadLanguages()
	for _, lang := range []string{"es", "en"} {
		inLang(t, lang, func() {
			for _, two := range []bool{false, true} {
				f := paperFacts{level: "7", levelN: 7, kills: 14, knife: 9, seed: 99, secretGot: ptPerson{name: "Maximiliana Robledo", fem: true},
					badGot: ptPerson{name: "Wilfredo Fernández"}}
				fin := finishBreak{base: 1210, chain: 180, clean: 60, streak: 54, streakBest: 9, killExtra: 600, complete: bonusComplete,
					unseen: bonusUnseen, speed: 40, finalExtra: 900, reto: 700, secret: secretGuestPts, badday: badDayPts, total: 9999, wallet: 9999, challenge: true}
				pl := []paperPlayer{{kills: [kcN]int{kcKnife: 9}, chainMax: 6, clean: 4}}
				if two {
					pl = append(pl, paperPlayer{kills: [kcN]int{kcKnife: 4}, chainMax: 3, coop: coopStats{points: 570}, title: "Rey de la pista"})
				}
				d := newPaperData(f, fin, pl, 187, 9, "ENTER: siguiente fiesta", 2)
				row, news := false, false
				for _, r := range d.score {
					row = row || r[0] == tr("Invitado con mal día")
				}
				for _, b := range d.briefs {
					news = news || b.head == tr(paperBadHead)
				}
				if !row || !news {
					t.Fatalf("%s two=%v: bad-day row %v news %v", lang, two, row, news)
				}
				_, lay := renderPaper(d, 0)
				var leaves []prect
				for _, b := range lay.blocks {
					switch b.kind {
					case "stats", "brief", "photo", "story", "quote", "score":
						if !prInside(b, prect{"", 0, 0, screenW, screenH}) {
							t.Fatalf("%s two=%v: block %v outside the page", lang, two, b)
						}
						leaves = append(leaves, b)
					}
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
