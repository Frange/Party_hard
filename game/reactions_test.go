package game

import (
	"math/rand"
	"testing"
)

// rxGame: a headless party with the reaction / rivalry state, their dice and flags put back afterwards.
func rxGame(t *testing.T) *Game {
	t.Helper()
	g := scoreGame(t)
	prevRB, prevRD, prevRF, prevCh := reactBook, reactDice, *reactFlag, rxChance
	prevVB, prevVD, prevVF := rivalBook, rivalDice, *rivalFlag
	prevMem := map[string]float64{}
	for k, v := range phraseMem {
		prevMem[k] = v
	}
	prevRng := g.rng
	t.Cleanup(func() {
		reactBook, reactDice, *reactFlag, rxChance = prevRB, prevRD, prevRF, prevCh
		rivalBook, rivalDice, *rivalFlag = prevVB, prevVD, prevVF
		phraseMem = prevMem
		g.rng = prevRng
	})
	*reactFlag, *rivalFlag = "", 0
	reactDice, rivalDice = rand.New(rand.NewSource(21)), rand.New(rand.NewSource(22))
	phraseMem = map[string]float64{}
	g.time = 50
	return g
}

// rxScene: n calm guests within 40 px of the player (in sight of him), all the others far away and busy.
func rxScene(t *testing.T, g *Game, n int) (Vec, []*Guest) {
	t.Helper()
	at := g.p.pos
	var near []*Guest
	for _, gu := range g.guests {
		if gu.out() {
			continue
		}
		gu.icon, gu.iconT, gu.path, gu.partner, gu.leader, gu.hurry = "", 0, nil, nil, nil, false
		gu.state, gu.timer = gIdle, 5
		if len(near) < n && gu.perf == "" && gu.quirk == "" && !gu.armed {
			for k := 0; k < 12; k++ {
				p := g.lvl.NearestFree(Vec{at.X + float64(len(near)%4*12-18+k), at.Y + float64(len(near)/4*14-14)})
				if dist(p, at) < 40 && g.lvl.LOS(p, at) {
					gu.pos = p
					near = append(near, gu)
					break
				}
			}
			if len(near) > 0 && near[len(near)-1] == gu {
				continue
			}
		}
		gu.state = gScared // far or not: not calm, never a speaker
	}
	if len(near) < n {
		t.Fatalf("only %d calm guests could be put next to the player", len(near))
	}
	return at, near
}

// The tables: 6-10 lines per happening, <= 48 bytes, all different, every one with its English (<= 48 bytes too).
func TestGuestReactionTextsESEN(t *testing.T) {
	seen := map[string]bool{}
	for k, lines := range rxLines {
		if len(lines) < 6 || len(lines) > 10 {
			t.Errorf("%s: %d lines (6-10 asked)", rxNames[k], len(lines))
		}
		for _, s := range lines {
			en := langDataEN[s]
			if en == "" || rxLinesEN[s] == "" {
				t.Errorf("no English for %q", s)
			}
			if len(s) > 48 || len(en) > 48 {
				t.Errorf("too long (bytes): %q (%d) / %q (%d)", s, len(s), en, len(en))
			}
			if seen[s] {
				t.Errorf("repeated line %q", s)
			}
			seen[s] = true
		}
	}
	if len(rxLinesEN) != len(seen) {
		t.Errorf("English table has %d entries for %d lines (orphans)", len(rxLinesEN), len(seen))
	}
}

// Only calm guests inside the radius (and in sight) speak; at most two per happening; nobody far away.
func TestGuestReactionRadiusAndMaxTwo(t *testing.T) {
	g := rxGame(t)
	b := g.reactLive()
	rxChance = 1
	at, near := rxScene(t, g, 6)
	in := map[*Guest]bool{}
	for _, gu := range near {
		in[gu] = true
	}
	if !g.reactTell(b, rxNote{kind: rxFire, pos: at, at: g.time}) {
		t.Fatal("nobody commented a fire with six calm guests next to it")
	}
	n := 0
	for _, gu := range g.guests {
		if gu.icon == "" {
			continue
		}
		n++
		if !in[gu] {
			t.Errorf("a guest out of the scene spoke: %q at %.0f px", gu.icon, dist(gu.pos, at))
		}
		if !rxHas(rxLines[rxFire], gu.icon) {
			t.Errorf("not a fire line: %q", gu.icon)
		}
	}
	if n < 1 || n > rxPer {
		t.Errorf("%d speakers for one happening (1..%d)", n, rxPer)
	}
	// a happening far from every calm guest: silence
	for _, gu := range near {
		gu.icon = ""
	}
	g.time += 60
	far := Vec{at.X + 900, at.Y + 900}
	if g.reactTell(b, rxNote{kind: rxBoom, pos: far, at: g.time}) {
		for _, gu := range g.guests {
			if gu.icon != "" {
				t.Errorf("a guest %.0f px away reacted: %q", dist(gu.pos, far), gu.icon)
			}
		}
	}
}

// No spam: each guest at most once every 20 s, the same kind not again for rxKindGap s, nothing within rxAnyGap s.
func TestGuestReactionCooldownNoSpam(t *testing.T) {
	g := rxGame(t)
	b := g.reactLive()
	rxChance = 1
	at, near := rxScene(t, g, 3)
	last := map[*Guest]float64{}
	var told []float64
	kinds := []rxKind{rxBoom, rxFire, rxPolice, rxBody, rxBoom, rxFamous, rxConga, rxPogo}
	for step := 0; step < 240; step++ { // two minutes, a happening every half second
		g.time += 0.5
		for _, gu := range near {
			if gu.iconT -= 0.5; gu.iconT <= 0 {
				gu.icon = ""
			}
		}
		before := map[*Guest]string{}
		for _, gu := range near {
			before[gu] = gu.icon
		}
		if g.reactTell(b, rxNote{kind: kinds[step%len(kinds)], pos: at, at: g.time}) {
			told = append(told, g.time)
		}
		n := 0
		for _, gu := range near {
			if gu.icon != "" && gu.icon != before[gu] {
				n++
				if t0, ok := last[gu]; ok && g.time-t0 < rxGuestCool {
					t.Fatalf("guest spoke again after %.1f s", g.time-t0)
				}
				last[gu] = g.time
			}
		}
		if n > rxPer {
			t.Fatalf("%d bubbles for one happening", n)
		}
	}
	for i := 1; i < len(told); i++ {
		if told[i]-told[i-1] < rxAnyGap {
			t.Errorf("two reactions %.1f s apart", told[i]-told[i-1])
		}
	}
	if len(told) < 3 || len(told) > 20 {
		t.Errorf("%d reactions in two minutes with three guests (expected a few, never a stream)", len(told))
	}
}

// The poll sees what is new (a body here), not what was already there; the speaker waits for the witnesses.
func TestGuestReactionPollBody(t *testing.T) {
	g := rxGame(t)
	rxChance = 1
	at, _ := rxScene(t, g, 4)
	g.reactTick() // primes: learns what is there
	b := g.reactLive()
	if len(b.notes) != 0 {
		t.Fatalf("the first look made %d notes of what was already there", len(b.notes))
	}
	g.bodies = append(g.bodies, &Body{pos: Vec{at.X + 10, at.Y}})
	t.Cleanup(func() { g.bodies = g.bodies[:len(g.bodies)-1] })
	g.time += rxPoll
	g.reactTick()
	if b.said != 0 {
		t.Fatal("a calm guest talked about the body before the witnesses")
	}
	for i := 0; i < 10; i++ {
		g.time += rxPoll
		g.reactTick()
	}
	if b.said == 0 {
		t.Fatal("nobody near the new body said anything")
	}
	found := false
	for _, gu := range g.guests {
		if rxHas(rxLines[rxBody], gu.icon) {
			found = true
		}
	}
	if !found {
		t.Error("the line said is not a body line")
	}
}

// The reactions use their own dice: g.rng does not move; English lines come out through tr().
func TestGuestReactionOwnDiceAndEnglish(t *testing.T) {
	g := rxGame(t)
	rxChance = 1
	at, _ := rxScene(t, g, 4)
	g.rng = rand.New(rand.NewSource(77))
	b := g.reactLive()
	for i := 0; i < 40; i++ {
		g.time += 0.5
		g.reactTick()
		g.reactTell(b, rxNote{kind: rxKind(i % int(rxCount)), pos: at, at: g.time})
	}
	if got, want := g.rng.Int63(), rand.New(rand.NewSource(77)).Int63(); got != want {
		t.Error("the reactions moved g.rng")
	}
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	uiLang = "en"
	for _, lines := range rxLines {
		for _, s := range lines {
			if tr(s) == s {
				t.Errorf("tr() leaves %q in Spanish", s)
			}
		}
	}
}

func rxHas(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
