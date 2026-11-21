package game

import (
	"encoding/json"
	"math/rand"
	"testing"
)

// pstyleSetup: the style globals given back after the test, and the dice seeded.
func pstyleSetup(t *testing.T, seed int64) {
	t.Helper()
	ps, pr, pd, pf := pstyle, pstyleRng, pstyleSeed, *pstyleF
	t.Cleanup(func() { pstyle, pstyleRng, pstyleSeed, *pstyleF = ps, pr, pd, pf })
	*pstyleF = ""
	pstyleReseed(seed)
}

// pstyleGame: the shared headless game, muted, in play.
func pstyleGame(t *testing.T) *Game {
	g := layerGame(t, false)
	mode, snd := g.mode, g.snd
	t.Cleanup(func() { g.mode, g.snd = mode, snd })
	g.snd = &Sounds{muted: true, sfx: map[string][]byte{}}
	return g
}

// Every party with options is a party of the campaign, its close genres are real genres different from the usual
// one, with energy, dances and colour; the parties of fixed music have none.
func TestPartyStyleGenresValidPerLevel(t *testing.T) {
	pstyleGame(t) // builds the campaign (levelDefs)
	for _, ic := range partyStyleFixed {
		if len(partyStyleOptions[ic]) > 0 {
			t.Errorf("%s has fixed music but has style options", ic)
		}
	}
	for icon, opts := range partyStyleOptions {
		i := campaignIdx(icon)
		if i < 0 {
			t.Errorf("%s: not a party of the campaign", icon)
			continue
		}
		if campaignLevels[i].retired {
			t.Errorf("%s: retired party", icon)
		}
		if levelDefs[i].Icon != icon {
			t.Errorf("%s: level icon %q", icon, levelDefs[i].Icon)
		}
		base := genreForTitle(levelDefs[i].Title).id
		if len(opts) < 1 || len(opts) > 3 {
			t.Errorf("%s: %d options, want 1-3 (2-4 genres with the usual one)", icon, len(opts))
		}
		seen := map[string]bool{}
		for _, id := range opts {
			if id == base || seen[id] {
				t.Errorf("%s: option %q repeats the usual genre or itself", icon, id)
			}
			seen[id] = true
			gi, ok := genreTable[id]
			if !ok || gi.label == "" {
				t.Errorf("%s: %q is not a genre", icon, id)
			}
			if _, song := genreSongs[id]; !song && !gi.legacy {
				t.Errorf("%s: %q has no songs", icon, id)
			}
			if e := partyStyleEnergy[id]; !((e >= 0.75 && e <= 0.85) || (e >= 1.15 && e <= 1.25)) {
				t.Errorf("%s: energy of %q is %.2f, want +-15..25 %%", id, icon, e)
			}
			if _, ok := partyStyleDances[id]; !ok {
				t.Errorf("%q has no dances", id)
			}
			if partyStyleColour[id] == 0 {
				t.Errorf("%q has no colour", id)
			}
			if tr(gi.label) == gi.label && uiLang == "en" {
				t.Errorf("%q label not translated", id)
			}
		}
	}
	for id, set := range partyStyleDances {
		for _, a := range set {
			if a < AnimDance0 || a > AnimDance11 {
				t.Errorf("%s: %d is not a dance", id, a)
			}
		}
	}
}

// The dice: the same seed gives the same styles, some parties keep the usual genre, all options come out, the
// fixed parties never change, and -partystyle forces only a close genre.
func TestPartyStyleSelectionBySeed(t *testing.T) {
	base := genreForTitle("HOUSE PARTY").id
	a, b := rand.New(rand.NewSource(77)), rand.New(rand.NewSource(77))
	got, n := map[string]int{}, 2000
	for k := 0; k < n; k++ {
		x, y := partyStyleRoll(a, "house", base, ""), partyStyleRoll(b, "house", base, "")
		if x != y {
			t.Fatal("not deterministic")
		}
		got[x]++
	}
	if f := float64(n-got[""]) / float64(n); f < 0.38 || f > 0.52 {
		t.Errorf("%.0f %% of the parties change style, want about 45 %%", 100*f)
	}
	for _, id := range partyStyleOptions["house"] {
		if got[id] == 0 {
			t.Errorf("%s never comes out", id)
		}
	}
	r := rand.New(rand.NewSource(5))
	for _, ic := range partyStyleFixed {
		for k := 0; k < 200; k++ {
			if s := partyStyleRoll(r, ic, "metal", ""); s != "" {
				t.Fatalf("%s changed to %s", ic, s)
			}
		}
		if partyStyleRoll(r, ic, "metal", "rock") != "" {
			t.Errorf("%s: forced style accepted on a fixed party", ic)
		}
	}
	if partyStyleRoll(r, "stadium", "pop", "rock") != "rock" || partyStyleRoll(r, "stadium", "pop", "jazz") != "" || partyStyleRoll(r, "stadium", "pop", "pop") != "" {
		t.Error("forcing a style: only a close genre of that party")
	}
}

// The share of guests that go to the floor follows the energy; no style = exactly as before.
func TestPartyStyleDanceShare(t *testing.T) {
	for r := 0.0; r < 1; r += 0.001 {
		if partyStyleRemap(r, 1) != r {
			t.Fatal("no style must not change the dice")
		}
	}
	for _, e := range []float64{0.8, 0.85, 1.15, 1.2, 1.25} {
		in, prev := 0, -1.0
		for k := 0; k < 100000; k++ {
			r := float64(k) / 100000
			m := partyStyleRemap(r, e)
			if m < prev || m < 0 || m >= 1 {
				t.Fatalf("e=%.2f: remap not monotonic in [0,1): %v -> %v", e, r, m)
			}
			prev = m
			if m < 0.28 {
				in++
			}
		}
		if got, want := float64(in)/100000, 0.28*e; got < want-0.002 || got > want+0.002 {
			t.Errorf("e=%.2f: %.3f go dancing, want %.3f", e, got, want)
		}
	}
}

// loadLevel: a party with options sometimes plays its style (playlist, label, genre id, dances, energy, lights)
// and sometimes the usual genre; the fixed parties always keep theirs; the save is not touched.
func TestPartyStyleLoadLevel(t *testing.T) {
	pstyleSetup(t, 4242)
	g := pstyleGame(t)
	pf := progressFrozen
	t.Cleanup(func() { progressFrozen = pf })
	i := campaignIdx("house")
	on, off := 0, 0
	for k := 0; k < 40; k++ {
		g.loadLevel(i)
		g.musicMode = ""
		base := genreForTitle(g.lvl.Def.Title)
		if !g.partyStyleActive() {
			off++
			if g.partyGenreID() != base.id || g.partyStyleEnergyK() != 1 || g.partyStyleDance(2) != AnimDance2 || g.partyStyleLights() != nil {
				t.Fatal("no style: everything as always")
			}
			continue
		}
		on++
		id := pstyle.id
		if id == base.id || g.partyGenreID() != id || g.levelGenreLabel() != genreTable[id].label {
			t.Fatalf("style %s: genre %s label %q", id, g.partyGenreID(), g.levelGenreLabel())
		}
		for _, sp := range g.partyPlaylist() {
			if sp.style != id {
				t.Fatalf("style %s: the playlist has %s", id, sp.style)
			}
		}
		if len(g.partyPlaylist()) != 3 {
			t.Fatal("the DJ needs three songs to change")
		}
		if g.partyStyleEnergyK() != partyStyleEnergy[id] || g.partyStyleDance(1) != partyStyleDances[id][1] {
			t.Fatal("energy or dances not of the style")
		}
		if len(g.partyStyleLights()) != len(g.lvl.Def.Dance) {
			t.Fatal("a light per dance floor")
		}
		gu := &Guest{state: gDance, style: 3}
		if a, _ := g.guestPose(gu); a != partyStyleDances[id][3] {
			t.Fatalf("a dancing guest has anim %d", a)
		}
	}
	if on == 0 || off == 0 {
		t.Errorf("on %d off %d: expected both", on, off)
	}
	for _, ic := range partyStyleFixed {
		j := campaignIdx(ic)
		if j < 0 {
			continue // the secret island is not in the list
		}
		for k := 0; k < 8; k++ {
			g.loadLevel(j)
			if g.partyStyleActive() || g.partyGenreID() != genreForTitle(g.lvl.Def.Title).id {
				t.Fatalf("%s: fixed music changed", ic)
			}
		}
	}
	// the save: the style lives only in memory
	g.loadLevel(i)
	before, _ := json.Marshal(g.progress)
	for k := 0; k < 20; k++ {
		g.partyStyleReset()
	}
	after, _ := json.Marshal(g.progress)
	if string(before) != string(after) {
		t.Error("the style touched the progress")
	}
	// STEALTH never changes the music
	st, sn := g.stealth, g.stealthNext
	t.Cleanup(func() { g.stealth, g.stealthNext = st, sn })
	for k := 0; k < 10; k++ {
		g.stealthNext = true
		g.loadLevel(i)
		if g.partyStyleActive() {
			t.Fatal("stealth with a style")
		}
	}
}

// -partystyle: forces a close genre, refuses one of fixed music, "off" keeps the usual one.
func TestPartyStyleFlag(t *testing.T) {
	pstyleSetup(t, 1)
	g := pstyleGame(t)
	*pstyleF = "rock"
	g.loadLevel(campaignIdx("stadium"))
	if !g.partyStyleActive() || g.partyGenreID() != "rock" {
		t.Fatalf("stadium with -partystyle rock: %s", g.partyGenreID())
	}
	g.loadLevel(campaignIdx("grave"))
	if g.partyStyleActive() || g.partyGenreID() != "metal" {
		t.Fatal("the cemetery keeps its metal")
	}
	*pstyleF = "off"
	for k := 0; k < 10; k++ {
		g.loadLevel(campaignIdx("stadium"))
		if g.partyStyleActive() {
			t.Fatal("off: the usual genre")
		}
	}
}
