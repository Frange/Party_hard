package main

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// rvScene: the first pair of rivals put into two ordinary guests, 50 px apart next to the player; no police.
func rvScene(t *testing.T, g *Game) (*Guest, *Guest) {
	t.Helper()
	p := rivalPairs[0]
	var two []*Guest
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.quirk != "" || gu.armed {
			continue
		}
		if s := guestSlug(gu); s != "" { // nobody else of the party is already one of them
			for _, rp := range rivalPairs {
				if s == rp.a || s == rp.b {
					gu.cs = two0CS(t, "")
				}
			}
		}
		if len(two) < 2 {
			two = append(two, gu)
		}
	}
	if len(two) < 2 {
		t.Fatal("no guests for the rivalry")
	}
	for i, sl := range []string{p.a, p.b} {
		gu := two[i]
		gu.cs = two0CS(t, sl)
		gu.name = nameFromSpec(gu.cs.Spec)
		gu.pos = g.lvl.NearestFree(Vec{g.p.pos.X + float64(i*50-25), g.p.pos.Y - 30})
		gu.state, gu.timer, gu.path, gu.partner, gu.leader, gu.hurry, gu.starT, gu.icon = gIdle, 5, nil, nil, nil, false, 1e6, ""
	}
	g.cops, g.duet = nil, nil
	var keep []*Vehicle
	for _, v := range g.veh {
		if v.kind != 0 && v.kind != 2 {
			keep = append(keep, v)
		}
	}
	g.veh = keep
	for _, gu := range g.guests { // nobody panicking around
		switch gu.state {
		case gAlarm, gScared, gRun, gFlee, gToPhone, gCall, gReport:
			gu.state, gu.timer = gIdle, 5
		}
	}
	return two[0], two[1]
}

// two0CS: the character sheet of a famous slug ("" = a plain guest).
func two0CS(t *testing.T, slug string) *CharSet {
	t.Helper()
	if slug == "" {
		s := genericSpec(rand.New(rand.NewSource(3)))
		return newCharSet(&s)
	}
	f := withPresetByName(slug)
	if f == nil {
		t.Fatalf("no preset for %s", slug)
	}
	s := f(rand.New(rand.NewSource(4)))
	return newCharSet(&s)
}

// rvStep: one frame of the party for the duel and the guests in it.
func rvStep(g *Game, dt float64) {
	g.time += dt
	g.rivalTick()
	b := &rivalBook
	for _, gu := range append([]*Guest{b.a, b.b}, b.crowd...) {
		if gu != nil && !gu.out() {
			g.updateGuest(gu, dt)
		}
	}
}

// The pairs exist among the famous presets and their lines are short and in both languages.
func TestGuestRivalryPairsAndTexts(t *testing.T) {
	var all []string
	for _, p := range rivalPairs {
		for _, s := range []string{p.a, p.b} {
			if withPresetByName(s) == nil {
				t.Errorf("rival %q is not a famous preset", s)
			}
		}
		all = append(all, p.dare, p.reply)
	}
	if n := len(rivalPairs); n < 4 || n > 6 {
		t.Errorf("%d pairs (4-6 asked)", n)
	}
	all = append(append(append(all, rivalWin...), rivalLose...), rivalCheer...)
	for _, s := range all {
		en := langDataEN[s]
		if en == "" || len(s) > 48 || len(en) > 48 {
			t.Errorf("bad line %q / %q", s, en)
		}
	}
	for _, tx := range paperRivalTexts {
		v := ptVals{P: ptPerson{name: "Lionel Mesi"}, Q: ptPerson{name: "Cristiano Ronalda"}}
		for li, lang := range []string{"es", "en"} {
			s := ptExpand(tx[li], lang, &v)
			if strings.ContainsAny(s, "{}") || !strings.Contains(s, "Lionel Mesi") || utf8.RuneCountInString(s) > 130 {
				t.Errorf("bad news %q", s)
			}
		}
	}
}

// Only with BOTH rivals alive in the party; never more than one duel per party.
func TestGuestRivalryOnlyBothAlive(t *testing.T) {
	g := rxGame(t)
	a, c := rvScene(t, g)
	if i, _, _ := g.rivalFind(nil); i != 0 {
		t.Fatalf("the pair is not found (%d)", i)
	}
	c.dead = true
	t.Cleanup(func() { c.dead = false })
	if i, _, _ := g.rivalFind(nil); i >= 0 {
		t.Fatal("a pair found with one of them dead")
	}
	*rivalFlag = 1
	for i := 0; i < 30*10; i++ {
		rvStep(g, 1.0/30)
	}
	if rivalBook.a != nil {
		t.Fatal("a duel started with one of the rivals dead")
	}
	_ = a
}

// The whole duel: they meet, dare, dance face to face, one wins, everybody is let go, the paper may tell it; once.
func TestGuestRivalryDuelRuns(t *testing.T) {
	g := rxGame(t)
	g.rng = rand.New(rand.NewSource(9))
	a, c := rvScene(t, g)
	*rivalFlag = 1
	sawDuel, faced, dared := false, false, false
	for i := 0; i < 30*60 && !rivalBook.done; i++ {
		rvStep(g, 1.0/30)
		b := &rivalBook
		if b.phase == rivTaunt && b.a != nil && b.a.icon == rivalPairs[0].dare {
			dared = true
		}
		if b.phase == rivDuel && !b.done {
			sawDuel = true
			if b.a.dir == faceTo(b.a.pos, b.b.pos) && b.b.dir == faceTo(b.b.pos, b.a.pos) && b.a.state == gFun && b.b.state == gFun {
				faced = true
			}
		}
	}
	b := &rivalBook
	if !b.done || !b.finished || b.cut || !sawDuel || !faced || !dared {
		t.Fatalf("the duel did not run through: done %v finished %v cut %v duel %v faced %v dared %v", b.done, b.finished, b.cut, sawDuel, faced, dared)
	}
	for _, gu := range []*Guest{a, c} {
		if gu.fun == 18 || gu.state == gFun {
			t.Errorf("a rival was not let go: state %d fun %d", gu.state, gu.fun)
		}
	}
	r := g.paperRivalNow()
	if r[0].name == "" || r[1].name == "" || r[0].name == r[1].name {
		t.Errorf("no winner/loser for the paper: %+v", r)
	}
	if br := paperRivalBriefs(paperFacts{rival: r}); len(br) != 1 || !strings.Contains(br[0].es, r[0].name) || !strings.Contains(br[0].en, r[0].name) {
		t.Errorf("paper brief: %+v", br)
	}
	// one per party
	b.a, b.b = nil, nil
	for i := 0; i < 30*30; i++ {
		rvStep(g, 1.0/30)
	}
	if b.a != nil {
		t.Error("a second duel in the same party")
	}
}

// Killing one of them in the middle cuts it clean: the other and the onlookers are let go, no winner, no news.
func TestGuestRivalryCutClean(t *testing.T) {
	g := rxGame(t)
	g.rng = rand.New(rand.NewSource(9))
	a, c := rvScene(t, g)
	*rivalFlag = 1
	for i := 0; i < 30*40 && rivalBook.phase != rivDuel; i++ {
		rvStep(g, 1.0/30)
	}
	b := &rivalBook
	if b.phase != rivDuel || b.done {
		t.Fatalf("the duel never started dancing (phase %d)", b.phase)
	}
	crowd := append([]*Guest(nil), b.crowd...)
	victim, other := b.a, b.b
	victim.dead = true
	t.Cleanup(func() { victim.dead = false })
	rvStep(g, 1.0/30)
	if !b.done || !b.cut || b.finished {
		t.Fatalf("not cut: done %v cut %v finished %v", b.done, b.cut, b.finished)
	}
	for _, gu := range append([]*Guest{other}, crowd...) {
		if gu.fun == 18 && gu.state == gFun {
			t.Errorf("still held after the cut: state %d fun %d", gu.state, gu.fun)
		}
	}
	if g.rivalHas(other) {
		t.Error("the other rival still counts as in the duel")
	}
	if r := g.paperRivalNow(); r[0].name != "" {
		t.Error("a cut duel reaches the newspaper")
	}
	_, _ = a, c
}

// The police in the party: no duel.
func TestGuestRivalryNotWithPolice(t *testing.T) {
	g := rxGame(t)
	rvScene(t, g)
	g.cops = []*Cop{{pos: g.p.pos}}
	t.Cleanup(func() { g.cops = nil })
	*rivalFlag = 1
	for i := 0; i < 30*8; i++ {
		rvStep(g, 1.0/30)
	}
	if rivalBook.a != nil {
		t.Error("a duel started with the police in the party")
	}
}

// The special news of the newspaper are 3 at most, even with the duel as a fourth.
func TestPaperSpecialBriefsMaxThree(t *testing.T) {
	f := paperFacts{
		secretGot: ptPerson{name: "Ana Pi", fem: true},
		night:     []paperWinner{{kind: "drunk", who: ptPerson{name: "Luis Mar"}, n: 9}},
		bday:      paperBday{who: ptPerson{name: "Eva Sol", fem: true}},
		badGot:    ptPerson{name: "Pepe Gris"},
		rival:     [2]ptPerson{{name: "Lionel Mesi"}, {name: "Cristiano Ronalda"}},
	}
	if n := len(paperSpecialBriefs(f)); n > 3 {
		t.Errorf("%d special news (3 at most)", n)
	}
	only := paperFacts{rival: f.rival}
	if br := paperSpecialBriefs(only); len(br) != 1 || br[0].head != paperRivalHead {
		t.Errorf("the duel alone: %+v", br)
	}
}
