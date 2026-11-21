package game

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- the 110 % flow (v1.9.1 redesign) ------------------------------------------------------------------------------------------

// The proposal: congratulation + "110 %" + "Big Whoop" as it is in both languages, short bubbles, and NO secret code anywhere.
func TestProposal110NoCodeAndBigWhoopVerbatim(t *testing.T) {
	snapshotLang(t)
	pages := murrayPagesFor(murProp)
	for _, pg := range pages {
		if pg.kind == pgCode {
			t.Fatal("the proposal tells the code")
		}
	}
	if pages[len(pages)-1].kind != pgAsk {
		t.Fatal("the proposal does not end with the question")
	}
	all := ""
	for _, l := range murrayProposal {
		all += l[0] + "|"
		if n := len([]rune(l[0])); n > 48 {
			t.Errorf("%q has %d letters", l[0], n)
		}
		if langDataEN[l[0]] != l[1] {
			t.Errorf("no English for %q", l[0])
		}
	}
	if !strings.Contains(murrayProposal[0][0], "100 %") || !strings.Contains(all, "110 %") || !strings.Contains(all, "DEBUG") || !strings.Contains(all, "DIOS") {
		t.Error("the proposal lacks the 100 %, 110 %, DIOS or DEBUG")
	}
	got := 0
	for _, l := range murrayProposal {
		if strings.Contains(l[0], "\"Big Whoop\"") {
			got++
			if !strings.Contains(l[1], "\"Big Whoop\"") {
				t.Error("\"Big Whoop\" changed in English")
			}
		}
	}
	if got != 1 {
		t.Errorf("\"Big Whoop\" appears in %d bubbles", got)
	}
	g := textGame()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, l := range murrayAllLines() {
			if n := len(g.finBubbleLines(l[0])); n > 3 {
				t.Errorf("[%s] %q needs %d lines", lang, l[0], n)
			}
		}
	}
}

// The code is told only after the hell: the icon before it repeats the proposal, after it says the code and offers to repeat.
func TestMurreyKindsBeforeAndAfterHell(t *testing.T) {
	g := goldMenuGame(t)
	g.progress.HellDone, g.progress.HellTold = false, false
	g.startMurray(false, false)
	if g.murray.kind != murProp || len(g.murray.pages) != len(murrayProposal)+1 {
		t.Fatalf("before the hell: kind %d pages %d", g.murray.kind, len(g.murray.pages))
	}
	g.murrayClose()
	g.progress.HellDone, g.progress.HellTold = true, true
	g.startMurray(false, false)
	pg := g.murray.pages
	if g.murray.kind != murCode || len(pg) != 2 || pg[0].kind != pgCode || pg[1].kind != pgAsk || pg[1].line != murrayAgain[0] {
		t.Fatalf("after the hell the icon says %+v", pg)
	}
	g.murrayClose()
	twoPlayerMode = true
	if p := murrayPagesFor(murCode); p[1].line != murrayAgain2[0] {
		t.Error("2P: the question to repeat does not say that only P1 goes")
	}
	for _, s := range []string{murrayAgain[0], murrayAgain2[0]} {
		if len([]rune(s)) > 48 || langDataEN[s] == "" {
			t.Errorf("%q: too long or untranslated", s)
		}
	}
}

// Back in the menu for the first time after winning the hell (HellTold false): Murrey comes by himself with comments, the code and the
// offer; once only; the icon stays. A save of an earlier build (HellDone, no HellTold) gets it once too.
func TestMurreyToldOnceAfterHell(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := goldMenuGame(t)
		twoPlayerMode = two
		g.progress.HellDone, g.progress.HellTold = true, false
		frames(t, g, int(murrayWait*60)+10)
		if g.murray.phase != murrayTalk || g.murray.kind != murTold || !g.progress.HellTold {
			t.Fatalf("2P=%v: phase %d kind %d told %v", two, g.murray.phase, g.murray.kind, g.progress.HellTold)
		}
		kinds := []int{pgSay, pgSay, pgCode, pgAsk}
		if len(g.murray.pages) != 4 {
			t.Fatalf("pages %d", len(g.murray.pages))
		}
		for i, k := range kinds {
			if g.murray.pages[i].kind != k {
				t.Errorf("bubble %d kind %d", i, g.murray.pages[i].kind)
			}
		}
		g.murrayAnswer(false)
		frames(t, g, 60*10)
		if g.murray.phase != murrayIdle || !g.murrayIconShown() {
			t.Fatalf("2P=%v: he came again or the icon is missing", two)
		}
	}
}

// The code opens DEBUG only after the hell: a save with the prize seen but no HellDone does nothing; flags, debug.flag keep working.
func TestKonamiNeedsHellDone(t *testing.T) {
	g := prizeGame(t)
	debugFlagForce = -1
	t.Cleanup(func() { debugFlagForce = 0 })
	g.progress.DebugPrize, g.progress.HellDone = debugPrizeSeen, false
	pressSeq(t, g, konamiSeq)
	if g.konamiOn || hasDebugRow(g) || g.debugAvail() {
		t.Fatal("the code opened DEBUG without having beaten Satan")
	}
	g.progress.HellDone, g.progress.HellTold = true, true
	pressSeq(t, g, konamiSeq)
	if !g.konamiOn || !hasDebugRow(g) {
		t.Fatal("the code does not open DEBUG after the hell")
	}
	g2 := prizeGame(t)
	g2.debugMenu = true
	if !g2.debugAvail() {
		t.Error("the development flag stopped working")
	}
	g3 := prizeGame(t)
	debugFlagForce = 1
	if !g3.debugAvail() {
		t.Error("debug.flag stopped working")
	}
}

// Save compatibility: HellTold is omitempty; an old save with HellDone and no HellTold decodes as "not told".
func TestHellToldSaveCompat(t *testing.T) {
	js, _ := json.Marshal(Progress{})
	if strings.Contains(string(js), "hellTold") {
		t.Error("an empty progress writes hellTold")
	}
	var old Progress
	if err := json.Unmarshal([]byte(`{"debugPrize":2,"hellDone":true}`), &old); err != nil || old.HellTold || !old.HellDone {
		t.Fatalf("old save: %+v %v", old, err)
	}
	if c := cloneProgress(Progress{HellTold: true}); !c.HellTold {
		t.Error("cloneProgress loses HellTold")
	}
}

// ---- the fall with metal ------------------------------------------------------------------------------------------------------

func TestHellFallMetalIsRequestedAndStarts(t *testing.T) {
	snapshotGlobals(t)
	gs := genreSongs[hellFallStyle]
	if gs.bpm < 160 || len(gs.tracks) < 3 || len(gs.perc) == 0 {
		t.Fatalf("the metal song is poor: bpm %.0f tracks %d perc %d", gs.bpm, len(gs.tracks), len(gs.perc))
	}
	dist := false
	for _, tr := range gs.tracks {
		dist = dist || tr.inst == "dist"
	}
	if !dist {
		t.Error("no distorted guitar")
	}
	kick := false
	for _, p := range gs.perc {
		kick = kick || strings.Contains(p.pattern, "k.k.k.k.k.k.k.k.") // a kick on every eighth: double bass
	}
	if !kick {
		t.Error("no double kick")
	}
	g := layerGame(t, false)
	g.snd = newSounds(true) // muted: nothing is heard, the tracks are still chosen
	g.startHellFall(true)
	if g.hfall == nil {
		t.Fatal("no fall")
	}
	key := trackKey(hellFallStyle, int(hellFallSpec().seed%1000), "hellfall")
	deadline := time.Now().Add(60 * time.Second)
	for g.snd.cur != key && time.Now().Before(deadline) {
		g.hfall.t = 0.1 // (the music is asked each frame; the fall itself does not advance here)
		g.updateHellFall()
		g.hfall.t = 0.1
		time.Sleep(20 * time.Millisecond)
	}
	if g.snd.cur != key {
		t.Fatal("the metal of the fall never started")
	}
	if g.snd.fadeDip <= 0.9 {
		t.Errorf("no fade-in at the start: dip %.2f", g.snd.fadeDip)
	}
	if g.snd.music != nil && g.snd.music.IsPlaying() {
		t.Error("a muted game plays the metal")
	}
	g.hfall.t = hellFallMusicFade + 0.1
	g.updateHellFall()
	if g.snd.fadeDip > 0.05 {
		t.Errorf("the fade-in did not end: %.2f", g.snd.fadeDip)
	}
	g.hfall = nil
	g.mode = ModeMenu
}

// ---- Murrey in the fight --------------------------------------------------------------------------------------------------------

// He comments the key moments, one bubble at a time, with readable phrases; it touches nothing of the fight.
func TestHellMurreyCameo(t *testing.T) {
	snapshotLang(t)
	g := hellGame(t)
	h := g.hell
	for _, l := range hellMurAll() {
		if n := len([]rune(l[0])); n > 48 {
			t.Errorf("%q has %d letters", l[0], n)
		}
		if langDataEN[l[0]] != l[1] || len([]rune(l[1])) > 48 {
			t.Errorf("%q: English missing or too long", l[0])
		}
	}
	state := func() [6]float64 {
		return [6]float64{float64(h.hp), float64(h.hits), h.pos.X, h.pos.Y, g.p.pos.X, float64(h.phase)}
	}
	before := state()
	h.t = 5
	g.hellMurreyTick(1.0 / 60)
	if h.mur.text != hellMurLines[hmStart] || state() != before {
		t.Fatalf("start line %q, state changed %v -> %v", h.mur.text[0], before, state())
	}
	// a second trigger while the first is on: queued, never two at once
	g.hellKillAll()
	h.phase = hpRise
	g.hellMurreyTick(1.0 / 60)
	if h.mur.text != hellMurLines[hmStart] || h.mur.pend != hellMurLines[hmRise] {
		t.Fatalf("the second bubble overlapped: %v / %v", h.mur.text, h.mur.pend)
	}
	seen := map[[2]string]bool{}
	for i := 0; i < 60*30 && h.mur.text[0] != ""; i++ {
		seen[h.mur.text] = true
		g.hellMurreyTick(1.0 / 60)
	}
	if !seen[hellMurLines[hmRise]] {
		t.Error("the queued line never came")
	}
	h.phase, h.hp, h.hits = hpFight, hellSatanHP/2, 1
	for i := 0; i < 60*20; i++ {
		g.hellMurreyTick(1.0 / 60)
		seen[h.mur.text] = true
	}
	h.hp = 1
	for i := 0; i < 60*20; i++ {
		g.hellMurreyTick(1.0 / 60)
		seen[h.mur.text] = true
	}
	for _, k := range []int{hmSkeleton, hmHalf, hmLast} {
		if !seen[hellMurLines[k]] {
			t.Errorf("moment %d never said", k)
		}
	}
	// the duration is the reading time; nothing in the dying / final animation
	for _, l := range hellMurAll() {
		if hellMurDur(l) < readNeed(l[0]) {
			t.Errorf("%q: %.2f s is too short", l[0], hellMurDur(l))
		}
	}
	h.phase = hpEnd
	g.hellMurreyTick(1.0 / 60)
	if h.mur.text[0] != "" {
		t.Error("he talks over the final animation")
	}
	// geometry (both languages): inside the screen with 16 px, clear of the HUD (top 112) and of the hint bar (x 722)
	img := ebiten.NewImage(screenW, screenH)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, l := range hellMurAll() {
			lines := g.hellMurWrap(l[0])
			if len(lines) > 3 {
				t.Errorf("[%s] %q: %d lines", lang, l[0], len(lines))
			}
			bx, by, bw, bh := g.hellMurBubRect(lines)
			if bx < 16 || bx+bw+2 > screenW-16 || by < 112 || by+bh+10 > hellMurFootY-14 {
				t.Errorf("[%s] %q: bubble %v %v %v %v", lang, l[0], bx, by, bw, bh)
			}
			h.phase = hpFight
			h.mur = hellMur{text: l, t: 99}
			g.drawHellMurrey(img)
		}
	}
	if hellMurFootX+40 > screenW-16 || hellMurFootY > screenH-16 || hellMurFootX-40 < 722+12 {
		t.Error("the rock is too close to the edge or to the hint bar")
	}
}

// ---- the comic finale ---------------------------------------------------------------------------------------------------------

func TestHellFinaleTextsAndBeats(t *testing.T) {
	snapshotLang(t)
	prev := 0.0
	for _, c := range hellFinaleCaps {
		if len([]rune(c.s[0])) > 48 || langDataEN[c.s[0]] != c.s[1] || len([]rune(c.s[1])) > 48 {
			t.Errorf("bad phrase %q", c.s[0])
		}
		if c.a < prev || c.b > hellFinaleLen-0.5 || c.b <= c.a {
			t.Errorf("slot %v..%v out of order", c.a, c.b)
		}
		prev = c.b // (one bubble at a time: the next starts after this one ends)
	}
	if hellFinaleLen < 25 || hellFinaleLen > 32 {
		t.Errorf("the finale lasts %.0f s", hellFinaleLen)
	}
	if !strings.Contains(hellFinaleCaps[1].s[0], "\"Big Whoop\"") || !strings.Contains(hellFinaleCaps[1].s[1], "\"Big Whoop\"") {
		t.Error("\"Big Whoop\" must stay as it is in both languages")
	}
	if hellFinaleNext(0) != hellFinaleCaps[0].a || hellFinaleNext(hellFinaleCaps[5].a) != hellFinaleLen {
		t.Error("ENTER does not jump beat by beat and end after the last")
	}
	// every moment of the scene draws (no panic) and is not a black screen in the middle
	g := textGame()
	img := ebiten.NewImage(screenW, screenH)
	for tt := 0.0; tt < hellFinaleLen; tt += 0.75 {
		g.drawHellFinale(img, tt)
	}
	g.drawHellFinale(img, 14)
	// chest, pad and Murrey stay inside the screen while they are visible
	for tt := 0.0; tt < hellFinaleLen; tt += 0.25 {
		if x, _ := hfMurrey(tt); tt > 5.6 && (x < 60 || x > screenW-60) {
			t.Errorf("Murrey at x=%.0f at %.2f s", x, tt)
		}
		if x, y, ok := hfPadPos(tt); ok && (x < 0 || x > screenW || y < 0 || y > screenH) {
			t.Errorf("pad at %.0f,%.0f at %.2f s", x, y, tt)
		}
	}
}

// Real win: the skins and HellDone are granted when he becomes Satan, so ESC in the middle of the finale gives the same as watching it;
// ENTER jumps to the next beat; a replay writes nothing.
func TestHellFinaleEscEnterAndGrants(t *testing.T) {
	g := animGame(t)
	oNo := noAssets
	noAssets = true
	t.Cleanup(func() { noAssets = oNo })
	progressFrozen = false
	g.progress.HellSatan, g.progress.HellDone = false, false
	g.hellForceFight()
	g.hell.hp = 1
	g.hellHitSatan()
	for i := 0; i < 60*80 && g.hell != nil && g.hell.end.stage != hesFinale; i++ {
		g.time += 1.0 / 60
		g.updateHell(1.0 / 60)
	}
	if g.hell == nil || g.hell.end.stage != hesFinale {
		t.Fatal("the finale never started")
	}
	e := &g.hell.end
	if !g.progress.HellDone || !g.progress.HellSatan || !e.skins {
		t.Fatalf("not granted before the finale: done %v skins %v", g.progress.HellDone, g.progress.HellSatan)
	}
	e.t = 3
	e.enterG = 0
	navFake = map[Action]bool{actConfirm: true}
	g.updateHell(1.0 / 60)
	navFake = nil
	if e.t < hellFinaleCaps[1].a-0.1 {
		t.Errorf("ENTER did not jump to the next beat: t=%.2f", e.t)
	}
	pressOnce(t, g, actBack)
	if g.mode != ModeMenu || g.hell != nil || !g.progress.HellSatan || !g.progress.HellDone {
		t.Errorf("ESC in the finale: mode %d hell %v", g.mode, g.hell != nil)
	}
}

// Dying in hell: the defeat screen has his friendly taunt (a different one each death), clear of the panel band (y 170..360).
func TestHellMurreyTauntsTheDefeat(t *testing.T) {
	g := hellGame(t)
	n0 := hellDeathN
	seen := map[[2]string]bool{}
	for i := 0; i < 3; i++ {
		g.hell.mur = hellMur{}
		g.mode = ModePlay
		g.lose("test")
		for k := 0; k < 60*2; k++ {
			g.time += 1.0 / 60
			g.hellMurreyLoseTick()
		}
		if g.hell.mur.text[0] == "" || g.hell.mur.deathAt == 0 {
			t.Fatal("no taunt on the defeat screen")
		}
		seen[g.hell.mur.text] = true
		img := ebiten.NewImage(screenW, screenH)
		g.drawHellUI(img)
	}
	if len(seen) != 3 || hellDeathN != n0+3 {
		t.Errorf("the taunts do not rotate: %d different, counter %d", len(seen), hellDeathN-n0)
	}
	_, by, _, bh := g.hellMurBubRect(g.hellMurWrap(hellMurDeath[0][0]))
	if by < 360+12 || by+bh > screenH {
		t.Errorf("the bubble touches the defeat panel: y %v..%v", by, by+bh)
	}
	g.mode = ModeMenu
}
