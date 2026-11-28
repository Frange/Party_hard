package game

import (
	"encoding/json"
	"math"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- the numbered list of animations in DEBUG ---------------------------------------------------------------

// the list is numbered 1..N without gaps, every row is unique, ALL on the one tab ESCENAS, has its English text, and the first rows
// are the scenes of the menu list with the same numbers and names
func TestDebugAnimListNumberedAndUnique(t *testing.T) {
	g := prizeGame(t)
	list := debugAnimList()
	if len(list) < sceneCount+3 {
		t.Fatalf("only %d animations (the %d scenes and the 3 of the menu were expected)", len(list), sceneCount)
	}
	rows := g.debugAnimRows()
	if len(rows) != len(list) {
		t.Fatalf("%d rows for %d animations", len(rows), len(list))
	}
	seen := map[string]bool{}
	for i, r := range rows {
		want := debugAnimLabel(i, list[i].es)
		if r.label != want || !strings.HasPrefix(r.label, strconv.Itoa(i+1)+". ") {
			t.Errorf("row %d: label %q (want %q)", i, r.label, want)
		}
		if seen[r.label] || seen[list[i].es] || seen[list[i].en] {
			t.Errorf("row %q twice", r.label)
		}
		seen[r.label], seen[list[i].es], seen[list[i].en] = true, true, true
		if r.page != dbgPgAnim {
			t.Errorf("row %q on page %d (want the single tab ESCENAS %d)", r.label, r.page, dbgPgAnim)
		}
		if langDataEN[r.label] == "" || langDataEN[r.label] == r.label {
			t.Errorf("no English text for %q", r.label)
		}
		if list[i].play == nil || list[i].en == "" {
			t.Errorf("animation %d is incomplete", i+1)
		}
		if i < sceneCount && list[i].scene != i {
			t.Errorf("row %d does not play the scene %d of the menu list", i+1, i)
		}
	}
	if debugPageRows(g.debugRows(), dbgPgAnim) != len(list) {
		t.Error("the rows of the tab ESCENAS do not add up")
	}
	if n := len(list); n > debugMaxCompact {
		t.Errorf("%d animations do not fit the tab (%d)", n, debugMaxCompact)
	}
	for _, nm := range debugPageNames {
		if strings.HasPrefix(nm, "ESCENAS") && nm != "ESCENAS" {
			t.Errorf("the tab %q: ESCENAS must be one tab", nm)
		}
	}
	// the pieces of the secret ending are not rows of their own (they are inside the ending), neither the acts of hell
	for _, a := range list {
		for _, bad := range []string{"fiesta y foto", "dinosaurio", "periódico", "en casa y FIN", "tarjeta con Murrey", "se levanta", "esqueleto"} {
			if strings.Contains(a.es, bad) {
				t.Errorf("%q repeats a piece of another animation (%q)", a.es, bad)
			}
		}
	}
}

// playing every animation from DEBUG starts it and writes nothing: progress.json keeps its content (the copy of the session is the only
// thing that may change, and "Salir del DEBUG" puts the real one back)
func TestDebugAnimsPlayWithoutTouchingProgress(t *testing.T) {
	g := prizeGame(t)
	progressFrozen = false
	old := testStartLevel
	t.Cleanup(func() { testStartLevel = old; hellDbgPending = 0; hellForceListed = false })
	started := -1
	testStartLevel = func(_ *Game, i int) { started = i }
	real := cloneProgress(g.progress)
	for i, r := range g.debugAnimRows() {
		g.mode, g.end, g.intro, g.inter, g.hfall = ModeDebug, nil, nil, nil, nil
		g.blood, g.murray, g.allFx, g.sceneReplay = bloodFx{}, murrayOffer{}, allTrophiesFx{}, false
		started = -1
		r.act()
		if !progressFrozen || debugSnap == nil {
			t.Errorf("animation %d: the session is not open or the progress is not frozen", i+1)
		}
		moved := g.mode != ModeDebug || g.blood.on || g.murray.phase != 0 || g.allFx.on || started >= 0
		if !moved {
			t.Errorf("animation %d (%s) did not start anything", i+1, r.label)
		}
	}
	g.mode, g.end, g.intro, g.inter, g.hfall = ModeDebug, nil, nil, nil, nil
	g.blood, g.murray, g.allFx = bloodFx{}, murrayOffer{}, allTrophiesFx{}
	g.debugEnd()
	if !reflect.DeepEqual(g.progress, real) {
		t.Error("the real progress changed while the animations played")
	}
}

// the pages of the DEBUG screen still fit with the animation ones (rows, footer and tabs) in both languages
func TestDebugAnimPagesFitTabs(t *testing.T) {
	snapshotLang(t)
	g := layerGame(t, false)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for i, nm := range debugPageNames {
			x, w := debugTabRect(i)
			if tw := g.textW(nm, 1.1); tw+6 > w {
				t.Errorf("[%s] tab %q is %.0f px wide in a tab of %.0f", lang, nm, tw, w)
			}
			if x+w > 810 || x < 150 {
				t.Errorf("tab %d is outside the frame", i)
			}
		}
	}
	if len(debugPageNames) != dbgPages || dbgPages != 8 { // (v1.9.1: + JEFES; v1.9.2: + TÍTULOS)
		t.Errorf("%d pages", dbgPages)
	}
}

// ---- ESCENAS: the two new scenes ----------------------------------------------------------------------------

func TestSceneListHellScenes(t *testing.T) {
	snapshotLang(t)
	g := prizeGame(t)
	if sceneList[sceneHellFall].key == "" || sceneList[sceneHellEnd].key == "" || sceneCount != sceneHellEnd+1 {
		t.Fatal("the two hell scenes are not in the list")
	}
	debugSnap = nil
	g.progress.Stats = map[string]int{}
	for _, i := range []int{sceneHellFall, sceneHellEnd} {
		if g.sceneUnlocked(i) {
			t.Errorf("scene %d open without having been seen", i)
		}
		for _, s := range []string{sceneList[i].title, sceneList[i].desc, sceneList[i].lockTitle, sceneList[i].hint} {
			if trENof(s) == s {
				t.Errorf("no English text for %q", s)
			}
		}
		g.progress.Stats[sceneList[i].key] = 1
		if !g.sceneUnlocked(i) {
			t.Errorf("scene %d closed after being seen", i)
		}
	}
	// the list and its card fit in the panel (12 px between the last row and the card, 16 above the bottom)
	last := sceneRowY(sceneCount-1) + 19
	if sceneCardY-last < 12 || sceneCardY+118 > 499-12 {
		t.Errorf("the scene list does not fit: last row ends %.0f, card %.0f..%.0f", last, sceneCardY, sceneCardY+118)
	}
	if sceneRowY(1)-sceneRowY(0) < 22 {
		t.Error("the rows of the scene list touch")
	}
}

// the fall into hell: it runs on its own, plays the whole time, can be skipped, starts the party only when it is not a replay
func TestHellFallAnimation(t *testing.T) {
	g := prizeGame(t)
	old := testStartLevel
	t.Cleanup(func() { testStartLevel = old; hellDbgPending = 0 })
	started := -1
	testStartLevel = func(_ *Game, i int) { started = i }
	prevSnd := g.snd
	t.Cleanup(func() { g.snd, g.mode, g.hfall, g.sceneReplay = prevSnd, ModeMenu, nil, false })
	g.snd = &Sounds{muted: true}
	img := ebiten.NewImage(screenW, screenH)
	// the blood calls it (bloodStartHell), not the party directly
	g.mode = ModeMenu
	bloodStartHell(g)
	if g.mode != ModeHellFall || g.hfall == nil || g.hfall.replay {
		t.Fatalf("the end of the blood did not start the fall: mode %d", g.mode)
	}
	for i := 0; i < int(hellFallLen*60)-30; i++ {
		g.updateHellFall()
		if i%90 == 0 {
			g.drawHellFall(img)
		}
	}
	if started >= 0 || g.hfall == nil {
		t.Fatalf("it ended too early (started %d)", started)
	}
	for i := 0; i < 90 && g.hfall != nil; i++ {
		g.updateHellFall()
	}
	if started != hellLevelIndex {
		t.Errorf("after the fall the party of hell did not start: level %d", started)
	}
	// a replay goes back where it came from and starts nothing
	started = -1
	g.mode = ModeDebug
	g.playScene(sceneHellFall, ModeDebug)
	if g.mode != ModeHellFall || !g.hfall.replay || !g.sceneReplay {
		t.Fatalf("the replay did not start: mode %d", g.mode)
	}
	for i := 0; i < int(hellFallLen*60)+60 && g.mode == ModeHellFall; i++ {
		g.updateHellFall()
	}
	if g.mode != ModeDebug || started >= 0 || g.hfall != nil {
		t.Errorf("replay: mode %d started %d", g.mode, started)
	}
}

// ---- the two skins "Satán" ---------------------------------------------------------------------------------

func TestWardrobeSatanSkinsOnlyAfterHell(t *testing.T) {
	g := prizeGame(t)
	g.progress.HellSatan = false
	g.syncShop()
	has := func() (a, b bool) {
		for _, it := range g.wardPickList() {
			a = a || it.id == satanSlugs[0]
			b = b || it.id == satanSlugs[1]
		}
		return
	}
	if a, b := has(); a || b || ownedID("skin:"+satanSlugs[0]) || wardBaseValid(satanSlugs[1]) {
		t.Fatal("the skins are in the wardrobe before finishing hell")
	}
	g.progress.HellSatan = true
	g.syncShop()
	if a, b := has(); !a || !b {
		t.Fatalf("the skins are not in the wardrobe after hell: %v %v", a, b)
	}
	if !wardBaseValid(satanSlugs[0]) || !wardBaseValid(satanSlugs[1]) {
		t.Error("the skins cannot be worn")
	}
	// they are no card, no trophy reward and no old purchase: nothing of the 71 / OBJETIVOS / shop counts them
	for _, c := range albumCards() {
		if satanVariantOf(c.slug) >= 0 {
			t.Errorf("%s is a card of OBJETIVOS", c.slug)
		}
	}
	for _, tr := range trophyList {
		if satanVariantOf(strings.TrimPrefix(tr.reward.id, "skin:")) >= 0 {
			t.Errorf("%s is the reward of a trophy", tr.id)
		}
	}
	for _, id := range g.progress.Owned {
		if strings.Contains(id, "satan_j") {
			t.Errorf("the skin %s was written into Owned", id)
		}
	}
	g.progress.HellSatan = false
	g.syncShop()
}

// the save keeps its format: no new key until the skins are won, and it reads back
func TestSatanSkinProgressOmitEmpty(t *testing.T) {
	b, _ := json.Marshal(Progress{})
	if strings.Contains(string(b), "hellSatan") {
		t.Errorf("an old save gained a key: %s", b)
	}
	b, _ = json.Marshal(Progress{HellSatan: true})
	var back Progress
	if err := json.Unmarshal(b, &back); err != nil || !back.HellSatan {
		t.Errorf("round trip: %v %v", err, back.HellSatan)
	}
}

// player 1 is red with black horns, player 2 purple with blue horns: different looks, both seen from every side, and the skeleton still works
func TestSatanSkinsDifferAndTurnToSkeleton(t *testing.T) {
	var specs [2]CharSpec
	var pics [2][]byte
	for i, slug := range satanSlugs {
		f := presetByName(slug)
		if f == nil {
			t.Fatalf("no preset for %s", slug)
		}
		specs[i] = f(rand.New(rand.NewSource(5)))
		if kind, v, ok := hellOf(&specs[i]); !ok || kind != hkSatan || v != i {
			t.Errorf("%s: kind %d variant %d", slug, kind, v)
		}
		for vw := 0; vw < 3; vw++ {
			b := genChar(&specs[i], vw, poseFor(AnimIdle, 0))
			n := 0
			for k := 3; k < len(b.p); k += 4 {
				if b.p[k] > 0 {
					n++
				}
			}
			if n < 200 {
				t.Errorf("%s view %d: only %d pixels", slug, vw, n)
			}
			if vw == 0 {
				pics[i] = append([]byte(nil), b.p...)
			}
		}
		// Satan's first blow: bones, whatever he wears
		skel := hellSkeletonSpec(&specs[i])
		plain := skel
		plain.Name, plain.DisplayName = "", ""
		a, p := genChar(&skel, vFront, Pose{}), genChar(&plain, vFront, Pose{})
		if !reflect.DeepEqual(a.p, p.p) || reflect.DeepEqual(a.p, genChar(&specs[i], vFront, Pose{}).p) {
			t.Errorf("%s: the skeleton is not a skeleton", slug)
		}
	}
	if reflect.DeepEqual(pics[0], pics[1]) || specs[0].Skin == specs[1].Skin {
		t.Error("player 1 and player 2 look the same")
	}
	if specs[0].Skin.R < 0xb0 || specs[1].Skin.B < 0x90 || specs[1].Skin.R > specs[1].Skin.B { // red, and purple
		t.Errorf("colours: %v %v", specs[0].Skin, specs[1].Skin)
	}
	// the big devil of the end: both colourings, every pose of the throne
	for v := 0; v < 2; v++ {
		for _, up := range []bool{true, false} {
			if newSatanImg(v, satPoseSit, up) == nil {
				t.Error("no picture of the new Satan")
			}
		}
	}
	if reflect.DeepEqual(genNewSatan(0, satPoseSit, true).p, genNewSatan(1, satPoseSit, true).p) {
		t.Error("the two big devils are the same picture")
	}
}

// ---- the end of hell: the new Satan, the skins, the replay ---------------------------------------------------

func TestHellEndNewSatanFlowAndUnlock(t *testing.T) {
	g := hellGame(t)
	g.hellForceFight()
	g.hell.hp = 1
	g.hellHitSatan()
	img := ebiten.NewImage(screenW, screenH)
	sawSatan, sawSkins, black := false, false, 0.0
	h := g.hell
	for i := 0; i < 60*70 && g.mode == ModePlay; i++ {
		g.time += 1.0 / 60
		hellCodeEnter(g)
		g.updateHell(1.0 / 60)
		e := &h.end
		if _, _, s := e.look(); s {
			sawSatan = true
		}
		if e.skins {
			sawSkins = true
		}
		if e.stage == hesBlack {
			black = e.t
		}
		if i%120 == 0 && g.hell != nil {
			g.drawHellEndPlayer(img)
			g.drawHellEndOver(img)
		}
	}
	if !sawSatan {
		t.Error("the player never became the new Satan")
	}
	if !sawSkins {
		t.Error("the black screen does not announce the skins (frozen progress counts as the first time)")
	}
	if black < hellBlackT-0.1 {
		t.Errorf("the black screen lasted %.1f s (want %.1f)", black, hellBlackT)
	}
	if g.progress.HellSatan {
		t.Error("a frozen progress unlocked the skins")
	}
	if g.mode != ModeMenu {
		t.Errorf("after the end the mode is %d (want the menu)", g.mode)
	}
}

// seen again from ESCENAS: it unlocks nothing, goes back to where it came from and gives the progress back
func TestHellEndReplayGoesBackAndFreezesNothingAfter(t *testing.T) {
	g := hellGame(t)
	progressFrozen = false
	t.Cleanup(func() { g.mode, g.sceneReplay = ModeMenu, false })
	g.mode = ModeScenes
	g.playScene(sceneHellEnd, ModeScenes)
	if !g.sceneReplay || !g.hellReplayOn() || !progressFrozen {
		t.Fatalf("replay: %v %v %v", g.sceneReplay, g.hellReplayOn(), progressFrozen)
	}
	for i := 0; i < 60*70 && g.mode == ModePlay; i++ {
		g.hellDebugTick()
		g.time += 1.0 / 60
		hellCodeEnter(g)
		g.updateHell(1.0 / 60)
	}
	navFake = nil
	if g.mode != ModeScenes {
		t.Errorf("the replay ended in mode %d (want the scenes list %d)", g.mode, ModeScenes)
	}
	if progressFrozen || g.hrep.active {
		t.Error("the progress stayed frozen after the replay")
	}
	if g.progress.HellSatan {
		t.Error("a replay unlocked the skins")
	}
	progressFrozen = true
}

// ---- the kills of hell count for nothing ---------------------------------------------------------------------

func TestHellKillsDoNotCountForTrophiesOrStats(t *testing.T) {
	g := hellGame(t)
	n := 0
	for _, gu := range g.guests {
		if !gu.out() {
			n++
		}
	}
	if n < 10 {
		t.Fatalf("only %d guests in hell", n)
	}
	// control first: in an ordinary party the same kill does count (the test below is not just a frozen progress)
	hellIdx := g.levelIdx
	g.levelIdx = 0
	k0 := g.progress.Stats["kills"]
	for _, gu := range g.guests {
		if !gu.out() {
			g.killGuest(gu, true)
			break
		}
	}
	if g.progress.Stats["kills"] != k0+1 {
		t.Fatalf("control: kills %d (want %d)", g.progress.Stats["kills"], k0+1)
	}
	g.levelIdx = hellIdx
	g.checkTrophies() // the control kill may earn "Primera sangre": that is not what is under test
	before := cloneProgress(g.progress)
	runBefore := sumKills(g.run.kills)
	g.hellKillAll()
	g.checkTrophies()
	for _, k := range []string{"kills", "traps", "poison", "chain"} {
		if g.progress.Stats[k] != before.Stats[k] {
			t.Errorf("stat %q went from %d to %d", k, before.Stats[k], g.progress.Stats[k])
		}
	}
	sameInt := func(a, b map[string]int) bool {
		if len(a) != len(b) {
			return false
		}
		for k, v := range a {
			if b[k] != v {
				return false
			}
		}
		return true
	}
	if !sameInt(g.progress.CharKills, before.CharKills) || len(g.progress.Trophies) != len(before.Trophies) {
		t.Error("the kills of hell changed the character kills or the trophies")
	}
	if sumKills(g.run.kills) != runBefore {
		t.Error("the run of the party counted hell's dead")
	}
}

func sumKills(k [2][kcN]int) int {
	n := 0
	for _, a := range k {
		for _, v := range a {
			n += v
		}
	}
	return n
}

// ---- the secret ending: KaiserJabali, PixelKing and MuppetNotFound at the party with the dinosaurs --------------------------------

func TestEndingPartyKidsLapAndWave(t *testing.T) {
	g := prizeGame(t)
	if g.scene2P() {
		t.Skip()
	}
	slugs := map[string]bool{}
	waving := map[string]bool{}
	running := map[string]bool{}
	for tt := 0.0; tt < partyLen; tt += 0.1 {
		kids := g.partyKids(tt)
		if len(kids) != 3 {
			t.Fatalf("t=%.1f: %d kids", tt, len(kids))
		}
		for i, k := range kids {
			slugs[strings.TrimPrefix(k.name, "kid:")] = true
			if k.x < partyKidLapX0-1 || k.x > partyKidLapX1+1 || k.y < 255 || k.y > 270 {
				t.Errorf("t=%.1f %s at (%.0f,%.0f) leaves his lane", tt, k.name, k.x, k.y)
			}
			if k.anim == AnimWave && k.dir == DirDown {
				waving[k.name] = true
			}
			if k.anim == AnimRun {
				running[k.name] = true
			}
			// never on top of a hero (the heroes stand at y 236..240) or of another kid at the same spot
			for _, o := range kids[:i] {
				if math.Abs(o.x-k.x) < 8 && math.Abs(o.y-k.y) < 2 {
					t.Errorf("t=%.1f %s and %s overlap", tt, k.name, o.name)
				}
			}
		}
	}
	for _, s := range []string{"sam_sam", "cesar", "diego"} {
		if !slugs[s] || !waving["kid:"+s] || !running["kid:"+s] {
			t.Errorf("%s: present %v waving %v running %v", s, slugs[s], waving["kid:"+s], running["kid:"+s])
		}
	}
	// the family photo: all three in the front row, waving, at least 90 px from each other and 60 from the heroes (x 226..254)
	kids := g.partyKids(partyFlashAt - 0.2)
	for i, k := range kids {
		if k.anim != AnimWave {
			t.Errorf("%s does not wave in the photo", k.name)
		}
		if k.x > 200 && k.x < 280 {
			t.Errorf("%s stands in front of the heroes (x=%.0f)", k.name, k.x)
		}
		for _, o := range kids[:i] {
			if math.Abs(o.x-k.x) < 60 {
				t.Errorf("%s and %s are too close in the photo", k.name, o.name)
			}
		}
	}
	// they are in the crowd that is drawn, and the balloons of the party find them
	// (drawParty adds them to the crowd it draws; partyCrowd itself stays the 63 of the guests the other tests count)
	for _, m := range g.partyCrowd(&partyState{}, 31, false) {
		if strings.HasPrefix(m.name, "kid:") {
			t.Error("the kids are inside partyCrowd")
		}
	}
	for _, l := range partyLines {
		if strings.HasPrefix(l.who, "kid:") && !slugs[strings.TrimPrefix(l.who, "kid:")] {
			t.Errorf("a balloon of %q has nobody to say it", l.who)
		}
	}
	// the caption is at the top, where no kid reaches (the kids' heads are at 2*(262-44) = 436 px or lower)
	if 14+34 > 2*(partyKidY[1]-charH) {
		t.Error("the caption of the party reaches the kids")
	}
	// and the whole scene draws (with the kids, without a panic) at several moments
	g.end = &endState{stage: endParty}
	img := ebiten.NewImage(screenW, screenH)
	for _, tt := range []float64{2, 12, 24, 30, 33} {
		g.end.t = tt
		g.drawParty(img, g.end)
	}
	g.end = nil
}
