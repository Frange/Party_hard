package game

import (
	"image/png"
	"math/rand"
	"os"
	"testing"
)

// HELL_DUMP=/path/sheet.png go test -run TestHellDumpSheet: a contact sheet of Satan and the creatures (to look at).
func TestHellDumpSheet(t *testing.T) {
	fromKind := 1
	path := os.Getenv("HELL_DUMP")
	if path == "" {
		t.Skip("HELL_DUMP not set")
	}
	k := 4
	W, H := 1100, 1000
	if v := os.Getenv("HELL_FROM"); v != "" {
		fromKind = int(v[0] - '0')
	}
	sheet := newPix(W/k, H/k)
	x := 2
	for pose := 0; pose < satPoseCount; pose++ {
		b := genSatan(pose).outlinedSel(0.35)
		for yy := 0; yy < b.h; yy++ {
			for xx := 0; xx < b.w; xx++ {
				if c := b.get(xx, yy); c.A > 0 {
					sheet.set(x+xx, 2+yy, c)
				}
			}
		}
		x += satW + 2
	}
	r := rand.New(rand.NewSource(5))

	y0 := 76
	for kind := fromKind; kind <= hkKinds; kind++ {
		xx := 2
		for v := 0; v < 4; v++ {
			s := hellBuild(r, kind, v)
			for vw := 0; vw < 3; vw++ {
				b := genChar(&s, vw, poseFor(AnimIdle, 0))
				for yy := 0; yy < b.h; yy++ {
					for x2 := 0; x2 < b.w; x2++ {
						if c := b.get(x2, yy); c.A > 0 {
							sheet.set(xx+x2, y0+yy, c)
						}
					}
				}
				xx += charW
			}
		}
		y0 += charH
		if y0+charH > H/k {
			break
		}
	}
	// scale up
	out := newPix(W, H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			out.set(x, y, sheet.get(x/k, y/k))
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out.toRGBA()); err != nil {
		t.Fatal(err)
	}
}

// HELL_BG=/path/bg.png go test -run TestHellDumpBackground: the painted background (to look at).
func TestHellDumpBackground(t *testing.T) {
	path := os.Getenv("HELL_BG")
	if path == "" {
		t.Skip("HELL_BG not set")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, paintHell().toRGBA()); err != nil {
		t.Fatal(err)
	}
}

// hellGame: the shared game with EL INFIERNO loaded (1 player), everything put back when the test ends.
func hellGame(t *testing.T) *Game { return hellGameN(t, false) }

// hellGameN: the same for one player (false) or two (true: Satan and Satanasa).
func hellGameN(t *testing.T, two bool) *Game {
	t.Helper()
	g := layerGame(t, two)
	pinSession(t, g, 11)
	pinDice(t, 11)
	prevSnd, prevProg, prevFl, prevPend := g.snd, progressFrozen, hellForceListed, hellDbgPending
	progressFrozen = true
	hellDbgPending = 0
	stats := map[string]int{}
	for k, v := range g.progress.Stats {
		stats[k] = v
	}
	prevProgress := g.progress
	t.Cleanup(func() {
		g.progress = prevProgress
		g.progress.Stats = stats
		g.snd, progressFrozen, hellForceListed, hellDbgPending = prevSnd, prevProg, prevFl, prevPend
		g.hell = nil
		g.levelIdx = 0
	})
	g.snd = &Sounds{muted: true}
	g.loadLevel(hellLevelIndex)
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	if g.hell == nil {
		t.Fatal("loading the hell level left no hell state")
	}
	return g
}

// step: n frames of the party.
func hellStep(g *Game, n int) {
	for i := 0; i < n && g.mode == ModePlay; i++ {
		g.time += 1.0 / 60
		g.updateHell(1.0 / 60)
	}
}

func TestHellSatanNeedsExactlyTwentyFiveBlows(t *testing.T) {
	g := hellGame(t)
	h := g.hell
	if h.phase != hpSeated || h.hp != hellSatanHP || hellSatanHP != 25 {
		t.Fatalf("hell must start with Satan seated and 25 life: phase %d hp %d", h.phase, h.hp)
	}
	// while somebody lives, Satan stays on his throne and a blow reaches nobody
	hellStep(g, 120)
	if h.phase != hpSeated {
		t.Fatal("Satan stood up with guests still alive")
	}
	if g.hellStab(g.p) {
		t.Fatal("a blow must not reach a seated Satan")
	}
	g.hellKillAll()
	if g.mode != ModePlay {
		t.Fatalf("killing everybody must not end the party (mode %d): hell ends with Satan", g.mode)
	}
	hellStep(g, 1)
	if h.phase != hpRise {
		t.Fatalf("the last guest died and Satan did not rise (phase %d)", h.phase)
	}
	hellStep(g, int(hellRiseT*60)+5)
	if h.phase != hpFight {
		t.Fatalf("Satan is not fighting after standing up (phase %d)", h.phase)
	}
	for i := 1; i <= hellSatanHP; i++ {
		g.p.pos = Vec{h.pos.X + 12, h.pos.Y}
		if !g.hellStab(g.p) {
			t.Fatalf("blow %d did not reach Satan", i)
		}
		if i < hellSatanHP && (h.hp != hellSatanHP-i || h.phase != hpFight) {
			t.Fatalf("after %d blows: hp %d phase %d (want %d, fight)", i, h.hp, h.phase, hellSatanHP-i)
		}
	}
	if h.hp != 0 || h.phase != hpDying {
		t.Fatalf("the 25th blow must kill him: hp %d phase %d", h.hp, h.phase)
	}
}

func TestHellSkeletonThenDeath(t *testing.T) {
	g := hellGame(t)
	h := g.hell
	g.hellForceFight()
	hellStep(g, 2)
	if isHellCS(g.p.cs) {
		t.Fatal("the player starts as a skeleton")
	}
	g.hellHitsPlayer()
	if !isHellCS(g.p.cs) || !g.hellSkeleton() || g.p.dead || g.mode != ModePlay {
		t.Fatalf("the first blow must make a skeleton and not kill: skel %v dead %v mode %d", g.hellSkeleton(), g.p.dead, g.mode)
	}
	if k, _, _ := hellOf(g.p.cs.Spec); k != hkSkeleton {
		t.Fatalf("the player became kind %d, want the skeleton", k)
	}
	if h.immT <= 0 {
		t.Fatal("no immunity after the first hit")
	}
	// inside the 2 s of immunity a blow does nothing
	g.hellHitsPlayer()
	if g.p.dead || h.hits != 1 {
		t.Fatal("a blow during the immunity must not count")
	}
	// the second blow kills and the party is lost (the screen restarts from the lose panel)
	h.immT = 0
	g.hellHitsPlayer()
	if !g.p.dead || g.mode != ModeLose {
		t.Fatalf("the second blow must kill: dead %v mode %d", g.p.dead, g.mode)
	}
}

// the blow lands on the ring: walking out of it in the 0.7 s of the telegraph makes it miss, and a hit gives immunity
func TestHellTelegraphIsDodgeable(t *testing.T) {
	g := hellGame(t)
	h := g.hell
	g.hellKillAll()
	hellStep(g, int(hellRiseT*60)+10)
	h.pos = Vec{480, 300}
	g.p.pos = Vec{480, 322}
	h.sb, h.sbT, h.path, h.lastAtk, h.gap = sbChase, 0, nil, atkFan, 0 // not the fan: the claw
	hellStep(g, 2)
	if h.sb != sbWind || h.atk != atkClaw {
		t.Fatalf("Satan next to the player must wind up first (state %d)", h.sb)
	}
	if h.sbT > 0.1 {
		t.Fatal("wind-up already running")
	}
	g.p.pos = Vec{480 + 90, 322} // he walks away during the telegraph
	hellStep(g, int((hellWindOf(atkClaw)+0.1)*60))
	if h.hits != 0 {
		t.Fatal("the blow hit a player who left the ring")
	}
	if h.sb != sbStrike && h.sb != sbRecover {
		t.Fatalf("after the telegraph he must strike (state %d)", h.sb)
	}
	// recovery: he cannot attack for a while
	hellStep(g, 40)
	if h.sb != sbRecover {
		t.Fatalf("Satan must recover after a blow (state %d)", h.sb)
	}
	if hellRecoverT < 1.0 || hellWindT < 0.5 || hellImmT < 1.5 {
		t.Fatal("the fight must leave fair margins")
	}
}

func TestHellFinalAnimationEndsInGoldMenu(t *testing.T) {
	g := hellGame(t)
	g.progress.MenuTier = tierGold
	g.hellForceFight()
	h := g.hell
	h.hp = 1
	g.p.pos = Vec{h.pos.X + 10, h.pos.Y}
	g.hellStab(g.p)
	if h.phase != hpDying {
		t.Fatal("not dying")
	}
	frames, animFrames := 0, 0
	for ; g.mode == ModePlay && frames < 60*100; frames++ {
		g.time += 1.0 / 60
		hellCodeEnter(g)
		g.updateHell(1.0 / 60)
		if animFrames == 0 && g.hell != nil && g.hell.phase == hpEnd && g.hell.end.stage >= hesCode {
			animFrames = frames // the ANIMATION ends where the card of the code begins (the cards wait for ENTER)
		}
	}
	navFake = nil
	secs := float64(animFrames) / 60
	if g.mode != ModeMenu {
		t.Fatalf("the animation did not end in the menu after %.1f s (mode %d)", secs, g.mode)
	}
	// from the first frame of the animation (after his death) to the menu: the throne scene (~15 s), a beat of black and the comic
	// finale of Murrey (30 s); it used to be ~19 s with 3 s of black (v1.9.1 redesign: the black became the finale)
	if secs < 40 || secs > 60 {
		t.Fatalf("the ending lasts %.1f s, want 40..60", secs)
	}
	if hellBlackT > 1.5 || hellFinaleLen < 25 || hellFinaleLen > 32 {
		t.Fatalf("the black beat is %.1f s and the finale %.1f s", hellBlackT, hellFinaleLen)
	}
	if g.menuTier() != tierGold || g.progress.MenuTier != tierGold {
		t.Fatalf("the menu must stay GOLD: tier %d saved %d", g.menuTier(), g.progress.MenuTier)
	}
	if g.hell != nil {
		t.Fatal("hell state left behind in the menu")
	}
}

// hell is an extra: no victory, no medal, no trophies of the 71, no level of the lists
func TestHellCountsForNothing(t *testing.T) {
	g := hellGame(t)
	before := map[string]int{}
	for k, v := range g.progress.Stats {
		before[k] = v
	}
	medals := len(g.progress.Medals)
	g.hellKillAll()
	g.hellForceFight()
	g.hell.hp = 1
	g.p.pos = Vec{g.hell.pos.X + 10, g.hell.pos.Y}
	g.hellStab(g.p)
	for i := 0; i < 60*40 && g.mode == ModePlay; i++ {
		g.time += 1.0 / 60
		g.updateHell(1.0 / 60)
	}
	for _, k := range []string{"wins", "distinct", "won_island", "fast", "long", "nopolice"} {
		if g.progress.Stats[k] != before[k] {
			t.Errorf("hell changed the statistic %q: %d -> %d", k, before[k], g.progress.Stats[k])
		}
	}
	for k, v := range g.progress.Stats {
		if len(k) > 4 && k[:4] == "won_" && v != before[k] {
			t.Errorf("hell set %s", k)
		}
	}
	if len(g.progress.Medals) != medals {
		t.Error("hell gave a medal")
	}
	if hellLevelIndex < campaignN || hellLevelIndex == specialJurassic {
		t.Error("hell must be outside the campaign and different from the island")
	}
	for _, d := range builtinLevels() {
		if d.Title == "EL INFIERNO" {
			t.Fatal("hell must not be one of the normal levels")
		}
	}
	if len(trophyList) != 78 || trophyMainTotal() != 70 {
		t.Errorf("the trophies are %d (%d counting), hell must not add any (78 / 70)", len(trophyList), trophyMainTotal())
	}
}

func TestHellCrowdRespectsTheCap(t *testing.T) {
	g := hellGame(t)
	if g.total > g.totalCap() || g.total > 70 || g.total < 10 {
		t.Fatalf("hell has %d guests (cap %d)", g.total, g.totalCap())
	}
	if len(g.guards)+len(g.cops)+len(g.animals)+len(g.veh) != 0 {
		t.Fatal("hell has no guards, police, animals or vehicles")
	}
	kinds := map[int]int{}
	for _, gu := range g.guests {
		k, _, ok := hellOf(gu.cs.Spec)
		if !ok {
			t.Fatal("a guest of hell is not a creature of hell")
		}
		kinds[k]++
	}
	if len(kinds) < 5 {
		t.Fatalf("only %d models among the guests: %v", len(kinds), kinds)
	}
	// the party never calls the police
	g.raisePolice(g.p.pos, true)
	if g.policeCalled {
		t.Fatal("police called in hell")
	}
	if g.p2 != nil {
		t.Fatal("hell is for one player")
	}
}

func TestHellRowInTheList(t *testing.T) {
	g := hellGame(t)
	g.progress.HellUnlocked, g.progress.HellDone = false, false
	hellForceListed = false
	shown := campaignShown()
	if g.hellRow(shown) != -1 || g.listRows(shown) != shown+1+boolI(g.jpListed()) {
		t.Fatal("hell is listed before Murray's offer was accepted")
	}
	g.progress.HellUnlocked = true // Murrey's offer accepted is not enough any more (v1.9.1): only winning the hell lists it
	if g.hellRow(shown) != -1 {
		t.Fatal("hell is listed after only accepting the offer")
	}
	g.progress.HellDone = true
	if g.hellRow(shown) != g.listRows(shown)-1 || g.hellRow(shown) < shown+1 {
		t.Fatalf("hell must be the LAST row: row %d of %d", g.hellRow(shown), g.listRows(shown))
	}
	if g.jpListed() && g.hellRow(shown) != shown+2 {
		t.Fatalf("hell comes right after the island: row %d", g.hellRow(shown))
	}
	pm := twoPlayerMode
	twoPlayerMode = true
	t.Cleanup(func() { twoPlayerMode = pm })
	if g.hellRow(shown) < 0 { // two players play hell too (hell_2p.go)
		t.Fatal("hell must be offered to two players as well")
	}
	if g.listRows(shown) > levelRowsPerCol*3 {
		t.Fatalf("the list needs %d rows: it only has room for %d", g.listRows(shown), levelRowsPerCol*3)
	}
}

// the texts of hell are translated and the bar of Satan keeps its margins
func TestHellTextsAndMargins(t *testing.T) {
	for _, s := range append(append([]string{}, hellDebugNames...), []string{"EL INFIERNO", "¡SATÁN SE LEVANTA!", "Golpéale hasta que caiga", "¡SATÁN HA CAÍDO!", "¡SATÁN TE HA CONVERTIDO EN ESQUELETO!",
		"Otro golpe y se acabó", "ESQUELETO: otro golpe y caes", "SATÁN", "Satán te ha enviado al más allá", "¡EL INFIERNO TE HA CONVERTIDO EN ESQUELETO!", "El infierno te ha enviado al más allá", "El trono estaba vacío...",
		"...y ahora tiene nuevo dueño.", "Fiesta secreta · música infernal"}...) {
		if langDataEN[s] == "" {
			t.Errorf("no English text for %q", s)
		}
	}
	w := hellSegW*hellSatanHP + hellSegG*(hellSatanHP-1)
	box := Rect{hellBarX - 8, hellBarY - 22, w + 16, 52}
	if box.X < 16 || box.Y < 16 || box.X+box.W > screenW-16 || box.Y+box.H > screenH-16 {
		t.Errorf("the bar of Satan is too close to the edge: %+v", box)
	}
	for name, r := range map[string]Rect{"panel": {16, 16, 196, 76}, "trophies": {812, 16, 132, 40}} {
		if box.X < r.X+r.W+12 && box.X+box.W+12 > r.X && box.Y < r.Y+r.H+12 && box.Y+box.H+12 > r.Y {
			t.Errorf("the bar of Satan is closer than 12 px to the %s", name)
		}
	}
}

// the banners, captions and the bar fit the screen (with 16 px of margin) in both languages
func TestHellTextsFitBothLanguages(t *testing.T) {
	g := hellGame(t)
	snapshotLang(t)
	big := []string{"¡SATÁN SE LEVANTA!", "¡SATÁN HA CAÍDO!", "¡SATÁN TE HA CONVERTIDO EN ESQUELETO!", "¡EL INFIERNO TE HA CONVERTIDO EN ESQUELETO!", hellEndCaptions[0][0], hellEndCaptions[1][0]}
	small := []string{"Golpéale hasta que caiga", "Otro golpe y se acabó", "ESQUELETO: otro golpe y caes"}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, s := range big {
			if w := g.textW(tr(s), 2); w > screenW-32 {
				t.Errorf("%s: %q is %.0f px wide at scale 2", lang, s, w)
			}
		}
		for _, s := range small {
			if w := g.textW(tr(s), 1); w > screenW-32 {
				t.Errorf("%s: %q is %.0f px wide", lang, s, w)
			}
		}
		if w := g.textW(tr("SATÁN"), 1) + g.textW("25/25", 1); w > hellSegW*hellSatanHP-20 {
			t.Errorf("%s: the bar label and the counter collide", lang)
		}
	}
}
