package game

import (
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
	_ "unsafe" // go:linkname
)

// Under go test the graveyard acts and the graffiti event stay off unless a test asks for them (gyInTests,
// gfInTests): the other tests' parties stay as they were. Production code never asks whether it runs in a test.
func init() { gyTestsOff, gfTestsOff = true, true }

// ---- ebiten's deferred draw queue (memory of the test binary) ----
// The tests never start ebiten's game loop (no window): every DrawImage, WritePixels or Deallocate made outside a
// frame is queued by ebiten (internal/atlas, appendDeferred) to run at the next BeginFrame, which never comes in a
// test. Nothing reads those images back (ReadPixels panics before the game starts), but the queue keeps a copy of
// every vertex and pixel buffer and every image alive: about 10 GB after a few hundred tests that load levels
// (renderBG, groundDetail), and macOS killed the full pass ("signal: killed"). The queue is dropped every few
// seconds: it can never run in a test, so nothing observable changes, and the memory goes back to the GC.

//go:linkname ebitenDeferred github.com/hajimehoshi/ebiten/v2/internal/atlas.deferred
var ebitenDeferred []func()

//go:linkname ebitenDeferredM github.com/hajimehoshi/ebiten/v2/internal/atlas.deferredM
var ebitenDeferredM sync.Mutex

// dropEbitenDeferred discards the draw commands queued for a frame that will never come; it reports how many.
func dropEbitenDeferred() int {
	ebitenDeferredM.Lock()
	n := len(ebitenDeferred)
	ebitenDeferred = nil
	ebitenDeferredM.Unlock()
	return n
}

// The tests run with the repository root as working directory (as when the game lived there), so assets/, music/,
// CHANGELOG.md... are found as before; the Go sources of the game are in game/ (srcPath, readSrcOrDie, globSrc).
const srcDirName = "game"

func srcPath(name string) string { return filepath.Join(srcDirName, name) }

// readSrcOrDie reads a Go source of the package (name relative to game/); a missing file stops the test run
// (a source-reading test must never pass for lack of its input).
func readSrcOrDie(name string) ([]byte, error) {
	b, err := os.ReadFile(srcPath(name))
	if err != nil {
		panic("test reads the source " + name + ": " + err.Error())
	}
	return b, nil
}

// globSrc lists the sources of game/ that match the pattern, as bare names (like Glob in the old root folder).
func globSrc(pattern string) ([]string, error) {
	paths, err := filepath.Glob(srcPath(pattern))
	if err != nil || len(paths) == 0 {
		panic("globSrc " + pattern + ": nothing found")
	}
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = filepath.Base(p)
	}
	return out, nil
}

func TestMain(m *testing.M) {
	// never the user's assets/language.json (see lang.go)
	langFileOff = true
	// no festival in the tests of other systems: festival_test.go turns it on for its own (festival.go)
	dbgFest = 1
	if err := os.Chdir(".."); err != nil { // go test starts in game/: go up to the repository root
		panic(err)
	}
	if _, err := os.Stat(srcPath("testiso_test.go")); err != nil {
		panic("the repository root was not found: " + err.Error())
	}
	stop := make(chan struct{})
	go func() {
		tk := time.NewTicker(2 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				dropEbitenDeferred()
			}
		}
	}()
	code := m.Run()
	close(stop)
	code = userDirCheckExit(code) // a test that reached for the real user folder fails the run (userdir_test.go)
	os.Exit(code)
}

// snapshotPropKinds takes a deep copy of the prop registry and puts it back when the test ends.
// Every test that mutates propKinds (applyObjects, exportObjects, withAssetProps...) must call it first:
// props rebuilt from asset PNGs have no Draw func and would break any test that runs after.
func snapshotPropKinds(t *testing.T) {
	t.Helper()
	saved := make(map[string]*PropKind, len(propKinds))
	for n, k := range propKinds {
		if k == nil {
			saved[n] = nil
			continue
		}
		c := *k
		saved[n] = &c
	}
	t.Cleanup(func() {
		for n := range propKinds {
			delete(propKinds, n)
		}
		for n, k := range saved {
			propKinds[n] = k
		}
	})
}

// snapshotGlobals restores the debug/progress globals a test may touch.
func snapshotGlobals(t *testing.T) {
	t.Helper()
	pf, ds, dp, pg := progressFrozen, debugSnap, debugPrevFrozen, dbgPoliceGroups
	tro := thumpRealOf
	tcr := thumpClockRate // an intro that was started and not finished leaves its slower clock (readtime.go)
	t.Cleanup(func() {
		progressFrozen, debugSnap, debugPrevFrozen, dbgPoliceGroups, thumpClockRate = pf, ds, dp, pg, tcr
		thumpRealOf = tro
	})
	// v1.5.0 (RETO, single medal, guard routes, level twists, layouts, kids on the street, time of day...): the
	// switches and session state of the new systems a test may change; the game objects (g.god, g.obj...) are put
	// back by the helper that hands out the shared game (partyGame, medalGame)
	gs, gr, gv := guardSeed, guardRng, guardVaryOff
	tf, tsd, tr, tc, il := twistForce, twistSeed, twistRng, twistCur, iceLevel
	ks, tcv, tod := kidStreetShowAll, tcVisitChance, todInTests
	sd, sf := secretDice, secretForce
	ls, lr, ln := layoutSeed, layoutRng, layoutNow
	vo, sm, tm, klc, pm := vipOff, snakeMisses, tankMisses, killerLastCame, phraseMem
	t.Cleanup(func() {
		guardSeed, guardRng, guardVaryOff = gs, gr, gv
		twistForce, twistSeed, twistRng, twistCur, iceLevel = tf, tsd, tr, tc, il
		kidStreetShowAll, tcVisitChance, todInTests = ks, tcv, tod
		secretDice, secretForce = sd, sf
		layoutSeed, layoutRng, layoutNow = ls, lr, ln
		vipOff, snakeMisses, tankMisses, killerLastCame, phraseMem = vo, sm, tm, klc, pm
	})
}

// snapshotLang puts the three language globals back when the test ends. Any test that sets uiLang,
// gameLang or editorLang, or draws with g.Draw (pickLanguage copies gameLang into uiLang), must call it:
// a test once left uiLang = "en" and the next ones ran in English. TestTestsRestoreLanguage checks it.
func snapshotLang(t *testing.T) {
	t.Helper()
	ui, gl, el := uiLang, gameLang, editorLang
	t.Cleanup(func() { uiLang, gameLang, editorLang = ui, gl, el })
}

// pinDice gives the package-level dice of the game (the own generators of each system, most of them seeded from the
// clock) a fixed seed for this test and puts the old ones back when it ends. A party loaded after it plays the same
// every run, whatever ran before: the "it fails one run in N" of the behaviour tests (pe_*_test.go) came from dice
// nobody pinned (guard routes, twists, rivalries, secret guests, personalities, blackout...) and from the pity
// counters an earlier test left (snakeMisses: a snake came or not). partyRng is left to the caller (peMidParty pins
// it per party).
//   - hard: no test sets them before loading a party: always pinned.
//   - soft: some tests set them (or their xSeed) before loading: pinned only when the test left them alone (nil and,
//     when there is one, a zero xSeed), so the test's own choice wins.
//
// kidStreetDiceOwn: the test set kidStreetDice itself (kidStreetSeed): pinDice leaves it.
var kidStreetDiceOwn bool

func pinDice(t *testing.T, seed int64) {
	t.Helper()
	hard := []**rand.Rand{&wildRng, &costumeRng, &excuseRng, &guardRng, &gyRng, &killerRng, &layoutRng,
		&pstyleRng, &personaDice, &badDice, &retoDice, &reactDice, &rivalDice, &secretDice, &todRng, &tcDice,
		&trainRng, &twistRng, &floorRng, &venueRng, &vaRng, &weatherRng, &blameRng, &localRng, &pirRng, &famPrioRng, &bedDice}
	type soft struct {
		r  **rand.Rand
		sd *int64
	}
	softs := []soft{{&cdRng, &cdSeed}, {&toroRng, &toroSeed}, {&mdRng, &mdSeed}, {&lifeRng, &lifeSeed},
		{&snakeRng, &snakeSeed}, {&tankRng, &tankSeed}, {&crowdRng, &crowdSeed}, {&danceRng, &danceSeed},
		{&gfRng, &gfSeed}, {&sackRng, &sackSeed}, {&handsRng, &handsSeed}, {&rwRng, &rwSeed}, {&sscnRng, &sscnSeed},
		{&fursuitRng, &fursuitSeed}, {&petRng, &petSeed}, {&fetchRng, &fetchSeed}, {&iceSkRng, &iceSkSeed},
		{&duelRng, &duelSeed}, {&heroRng, &heroSeed}, {&fgRng, nil}}
	type rv struct {
		p *(*rand.Rand)
		v *rand.Rand
	}
	var undo []rv
	k := int64(0)
	pin := func(p **rand.Rand) { // k = the place of the dice in the lists, skipped or not: each one always gets its seed
		undo = append(undo, rv{p, *p})
		*p = rand.New(rand.NewSource(seed*1000003 + k*7919 + 11))
	}
	for _, p := range hard {
		k++
		pin(p)
	}
	for _, s := range softs {
		k++
		if *s.r == nil && (s.sd == nil || *s.sd == 0) {
			pin(s.r)
		}
	}
	k++
	if !kidStreetDiceOwn {
		pin(&kidStreetDice)
	}
	// dice that pinDice used to leave to the clock (partyevents.go, vipchance.go): own places in the numbering, so that the
	// seeds of every other dice stay as they were (v1.8.0: TestRoadworksCarsDoNotRunOverWorkers failed once in the BANCO)
	for i, sp := range []soft{{&partyRng, &partySeed}, {&vipRng, &vipSeed}} {
		if *sp.r == nil && *sp.sd == 0 {
			undo = append(undo, rv{sp.r, *sp.r})
			*sp.r = rand.New(rand.NewSource(seed*1000003 + int64(200+i)*7919 + 11))
		}
	}
	seeds := []*int64{&discoSeed, &smokeSeed, &objSP1Seed, &objSP2Seed, &blackoutSeed, &bankSeed} // (bankSeed: the BANCO VIPs were drawn from the clock, v1.8.0)
	savedS := make([]int64, len(seeds))
	for i, p := range seeds {
		savedS[i] = *p
		if *p == 0 {
			*p = seed*999983 + int64(i)*104729 + 7
		}
	}
	// and the pity counters of the session ("N parties in a row without one: the next one has it")
	misses := []*int{&snakeMisses, &tankMisses}
	savedM := make([]int, len(misses))
	for i, p := range misses {
		savedM[i], *p = *p, 0
	}
	lastKiller := killerLastCame
	killerLastCame = false
	oktoPrev := oktoDanceRng // the table dance of the OKTOBERFEZT (oktoberfest.go): pinned last, so no other dice moves
	oktoDanceRng = rand.New(rand.NewSource(seed*1000003 + 97))
	themePrev, themeHistPrev := themeRng, themeHist // the themed song that opens a party (themesongs.go): pinned last too
	themeRng, themeHist = rand.New(rand.NewSource(seed*1000003+193)), map[string][]int{}
	alienPrev, alienLvlPrev, alienUsedPrev := alienRng, alienLvl, alienUsed // the aliens of the station (aliens.go): pinned last too
	alienRng, alienLvl, alienUsed = rand.New(rand.NewSource(seed*1000003+389)), nil, nil
	slashPrev := slashRng // the police against a killer (slashercops.go): pinned last too
	slashRng = rand.New(rand.NewSource(seed*1000003 + 577))
	kxPrev := killerXRng // extra killers and the time guarantee (killermulti.go): pinned last too
	killerXRng = rand.New(rand.NewSource(seed*1000003 + 613))
	bazPrev, bazStPrev := bazRng, baz // the bazooka against a hiding place (bazooka.go): pinned last too
	bazRng, baz = rand.New(rand.NewSource(seed*1000003+521)), bazState{}
	stkPrev, rmPrev, rsPrev, rslPrev := streakRng, rareMiss, rareSeen, rareSeenLvl // streaker dice and big-event pity (eventpity.go): pinned last too
	streakRng = rand.New(rand.NewSource(seed*1000003 + 641))
	rareMiss, rareSeen, rareSeenLvl = [evKinds]int{}, [evKinds]bool{}, nil
	hkPrev, hkStPrev := hkRng, hk // the guest who throws the player out of the toilet (hidekick.go): pinned last too
	hkRng, hk = rand.New(rand.NewSource(seed*1000003+683)), hkState{}
	atPrev := ateamRng // the black car / van (ateam.go): pinned last too
	ateamRng = rand.New(rand.NewSource(seed*1000003 + 709))
	t.Cleanup(func() {
		ateamRng = atPrev
		hkRng, hk = hkPrev, hkStPrev
		streakRng, rareMiss, rareSeen, rareSeenLvl = stkPrev, rmPrev, rsPrev, rslPrev
		bazRng, baz = bazPrev, bazStPrev
		killerXRng = kxPrev
		slashRng = slashPrev
		alienRng, alienLvl, alienUsed = alienPrev, alienLvlPrev, alienUsedPrev
		themeRng, themeHist = themePrev, themeHistPrev
		oktoDanceRng = oktoPrev
		for i, p := range misses {
			*p = savedM[i]
		}
		killerLastCame = lastKiller
		for i := len(undo) - 1; i >= 0; i-- {
			*undo[i].p = undo[i].v
		}
		for i, p := range seeds {
			*p = savedS[i]
		}
	})
}

// pinSession: the session state of the shared game that pinDice does not cover, for a test that plays a whole party
// on medalGame (sp1Party, bwParty): the party-event and VIP-style dice, the history of the party events, the session
// memory of the witnesses, the speech-bubble memory (on the wall clock: the game clock instead), the pity counters an
// earlier test left (snakes, tanks, the killer of the last party) and the dice of partyPinDice (VIP zone, weather,
// costumes, toro...). Everything goes back when the test ends. Without it TestObjComisariaReachable,
// TestObjGraveReachable and TestBullWildKillsAGuestNotThePlayers failed in a group (or with -count) and passed alone:
// another event or VIP zone put a witness or a cop by the player. Call it BEFORE pinDice and before loading the party.
func pinSession(t *testing.T, g *Game, seed int64) {
	t.Helper()
	pr, vs, ph, pm, ms := partyRng, vipStyleRng, partyHist, phraseMem, memState
	ss, sc := sayState, sayClock
	sm, tm, klc := snakeMisses, tankMisses, killerLastCame
	t.Cleanup(func() {
		partyRng, vipStyleRng, partyHist, phraseMem, memState = pr, vs, ph, pm, ms
		sayState, sayClock = ss, sc
		snakeMisses, tankMisses, killerLastCame = sm, tm, klc
	})
	partyRng = rand.New(rand.NewSource(seed*7919 + 3))
	vipStyleRng = rand.New(rand.NewSource(seed*7919 + 5))
	partyHist, phraseMem = nil, map[string]float64{}
	memState.seen, memState.lvl, memState.pick, memState.spoke, memState.last = nil, nil, nil, nil, 0
	sayState.mem, sayState.last, sayState.lastAt, sayState.shownAt, sayState.queue = nil, "", 0, 0, nil
	sayClock = func() float64 { return g.time }
	snakeMisses, tankMisses, killerLastCame = 0, 0, false
	tl := tankLast // the tank of the previous party (tankchance.go): it changes tankDue of this one
	t.Cleanup(func() { tankLast = tl })
	tankLast = false
	// the "soft" dice of pinDice are pinned only when nil: one an earlier test left running (not nil) went on with its
	// sequence and the party changed. Here nobody chose them: start them all from nothing (pinDice then pins them).
	type soft struct {
		r  **rand.Rand
		sd *int64
	}
	softs := []soft{{&cdRng, &cdSeed}, {&toroRng, &toroSeed}, {&mdRng, &mdSeed}, {&lifeRng, &lifeSeed},
		{&snakeRng, &snakeSeed}, {&tankRng, &tankSeed}, {&crowdRng, &crowdSeed}, {&danceRng, &danceSeed},
		{&gfRng, &gfSeed}, {&sackRng, &sackSeed}, {&handsRng, &handsSeed}, {&rwRng, &rwSeed}, {&sscnRng, &sscnSeed},
		{&fursuitRng, &fursuitSeed}, {&petRng, &petSeed}, {&fetchRng, &fetchSeed}, {&iceSkRng, &iceSkSeed},
		{&duelRng, &duelSeed}, {&heroRng, &heroSeed}}
	for _, s := range softs {
		r, sd := *s.r, *s.sd
		t.Cleanup(func() { *s.r, *s.sd = r, sd })
		*s.r, *s.sd = nil, 0
	}
	partyPinDice(t)
}

// oldCornerHUD: the test is about the corner panel and the bar at the bottom, which the parties no longer use but a
// boss fight and the code behind bandHUD still do (topband.go).
func oldCornerHUD(t *testing.T) {
	t.Helper()
	bandHUD = false
	t.Cleanup(func() { bandHUD = true })
}
