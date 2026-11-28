package game

import (
	"math"
	"strings"
	"testing"
)

// Tests of the DJ boss (boss_*.go), without a window and with fixed dice.

func bossGame(t *testing.T, two bool, deaths int) *Game {
	t.Helper()
	g := layerGame(t, two)
	snapshotLang(t)
	snapshotGlobals(t)
	pinSession(t, g, 21)
	pinDice(t, 21)
	godPrev, immPrev, dbgImmPrev := g.god, g.powerImmune, g.dbg.immune // an earlier test (shuffled order) can leave immunity on: die() would not kill
	g.god, g.powerImmune, g.dbg.immune = false, false, false
	t.Cleanup(func() { g.god, g.powerImmune, g.dbg.immune = godPrev, immPrev, dbgImmPrev })
	prevSnd, prevProg := g.snd, progressFrozen
	progressFrozen = true
	prevProgress := g.progress
	stats := map[string]int{}
	for k, v := range g.progress.Stats {
		stats[k] = v
	}
	t.Cleanup(func() {
		g.progress = prevProgress
		g.progress.Stats = stats
		g.snd, progressFrozen = prevSnd, prevProg
		g.taunt = tauntState{}
		g.bossRun, g.boss = bossRun{}, nil
		g.loadLevel(0)
		g.mode = ModeMenu
	})
	g.snd = &Sounds{muted: true}
	g.taunt = tauntState{}
	g.bossBegin(bossBcnID, deaths)
	g.loadLevel(bossBarcelona.levelIdx())
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	if g.boss == nil {
		t.Fatal("loading BARCELONA in boss mode left no boss")
	}
	return g
}

// bossStep: n frames of the fight.
func bossStep(g *Game, n int) {
	for i := 0; i < n && g.mode == ModePlay; i++ {
		g.time += 1.0 / 60
		g.updateBoss(1.0 / 60)
	}
}

// bossFightNow puts the boss in the fight at once, in the phase ph, all guests dead.
func bossFightNow(g *Game, ph int) {
	g.bossKillCrowd()
	bossStep(g, 1)
	g.boss.phase, g.boss.t = bpFight, 0
	g.boss.air, g.boss.prot, g.boss.shieldT = false, 0, 0
	g.boss.ph = ph
	g.boss.st, g.boss.stT, g.boss.gap = bsMove, 0, 99
	g.boss.pos = g.boss.def.land
	g.boss.hp = g.boss.maxHP
	if ph > 0 {
		g.boss.hp = g.boss.cuts[ph-1]
	}
}

// ---- the booth is protected until the last guest dies; then he jumps ------------------------------------------------

func TestBossProtectedUntilNoGuestsThenLeaps(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	if b.phase != bpSeated || b.hp != bossBarcelona.hp || b.hp != 10 || b.maxHP != 10 {
		t.Fatalf("it must start seated with 10 life: phase %d hp %d", b.phase, b.hp)
	}
	if b.dj == nil || b.dj.perf != "dj" || dist(b.dj.pos, bossBarcelona.home) > 1 {
		t.Fatalf("the DJ is not in the middle of his booth: %+v", b.dj)
	}
	// the booth is centred in the square, with the platform solid and clear space round it
	if math.Abs(b.dj.pos.X-480) > 1 || math.Abs(bossBarcelona.stage.Center().X-480) > 1 {
		t.Errorf("the booth is not centred: DJ %v stage %v", b.dj.pos, bossBarcelona.stage)
	}
	// nobody can hurt the DJ while somebody else lives: a blow at his feet, a knife on his back, a trap
	g.p.pos = Vec{b.dj.pos.X, b.dj.pos.Y + 20}
	for i := 0; i < 5; i++ {
		g.killGuest(b.dj, true)
		g.p.cooldown = 0
		g.stab()
	}
	if b.dj.out() || g.djDead || b.hp != 10 {
		t.Fatalf("the protected DJ was hurt: dead %v djDead %v hp %d", b.dj.dead, g.djDead, b.hp)
	}
	if b.shld <= 0 {
		t.Error("the shield does not flash when the booth is hit (no 'protected' feedback)")
	}
	left := g.bossCrowdLeft()
	if left < 40 {
		t.Fatalf("the party has only %d people besides the DJ", left)
	}
	bossStep(g, 120)
	if b.phase != bpSeated {
		t.Fatal("the DJ jumped while the party was alive")
	}
	// kill them all but one: still seated; the last one dies for real (killGuest): he jumps
	var last *Guest
	for _, gu := range g.guests {
		if !gu.out() && gu != b.dj {
			last = gu
		}
	}
	for _, gu := range g.guests {
		if gu != b.dj && gu != last && !gu.out() {
			gu.dead = true
		}
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	bossStep(g, 5)
	if b.phase != bpSeated || g.bossCrowdLeft() != 1 {
		t.Fatalf("one guest left and the phase is %d (crowd %d)", b.phase, g.bossCrowdLeft())
	}
	g.killGuest(last, true)
	if g.mode != ModePlay || g.djDead {
		t.Fatalf("killing the last guest must not end the party nor kill the DJ (mode %d djDead %v)", g.mode, g.djDead)
	}
	bossStep(g, 2)
	if b.phase != bpJump {
		t.Fatalf("the last guest died and the DJ did not jump (phase %d)", b.phase)
	}
	if !g.bossHidesGuest(b.dj) || !g.bossProtects(b.dj) {
		t.Error("while he jumps the guest of the booth must be hidden and still protected")
	}
	bossStep(g, int(bossJumpT*60)+3)
	if b.phase != bpFight || b.st != bsMove || dist(b.pos, b.def.land) > 8 {
		t.Fatalf("after the leap he must be fighting on the square: phase %d st %d pos %v", b.phase, b.st, b.pos)
	}
	if b.songPhase != 0 {
		t.Errorf("the song of phase 1 was not asked for (%d)", b.songPhase)
	}
}

// ---- the blows, the phases, the stun ----------------------------------------------------------------------------------

func TestBossTenBlowsThreePhasesAndTheStunWindow(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 0)
	if !b.vulnerable() {
		t.Fatal("walking towards the player he must be hittable")
	}
	hit := func() bool {
		g.p.pos = Vec{b.pos.X + 14, b.pos.Y}
		g.p.dead = false
		b.prot, b.shieldT = 0, 0 // (the chains of blows have their own test)
		return g.bossStab(g.p)
	}
	// armoured while he winds up and attacks: a blow does nothing
	b.atk, b.st, b.stT = baDiscs, bsWind, 0
	g.bossWindBegin()
	if !hit() || b.hp != 10 || b.vulnerable() {
		t.Fatalf("a blow while he winds up must only spark: hp %d", b.hp)
	}
	// the stun after an attack is the window: it lands
	b.clearFx(true)
	b.st, b.stT, b.stDur = bsStun, 0, 1.5
	if !b.vulnerable() || !hit() || b.hp != 9 {
		t.Fatalf("in the stun a blow must land: hp %d", b.hp)
	}
	phaseAt := map[int]int{}
	for i := 0; i < 20 && b.phase == bpFight; i++ {
		b.st, b.stT, b.stDur = bsStun, 0, 5
		b.clearFx(true)
		before := b.ph
		hit()
		if b.ph != before {
			phaseAt[b.hp] = b.ph
			if b.st != bsPhase {
				t.Errorf("a new phase must pause the fight (st %d)", b.st)
			}
			if b.vulnerable() {
				t.Error("he must not be hittable while the phase changes")
			}
			bossStep(g, int(bossPhaseT*60)+2)
		}
	}
	if phaseAt[7] != 1 || phaseAt[4] != 2 || len(phaseAt) != 2 {
		t.Fatalf("the phases must change at 7 and 4 life: %v", phaseAt)
	}
	if b.hp != 0 || b.phase != bpDying || b.hitsDone != 10 {
		t.Fatalf("10 blows must bring him down: hp %d phase %d blows %d", b.hp, b.phase, b.hitsDone)
	}
	// every phase has its own song, all different
	seen := map[string]bool{}
	for i := range b.def.phases {
		sp := b.songSpec(i)
		if _, ok := genreSongs[sp.style]; !ok || seen[sp.style] {
			t.Errorf("phase %d: song %q missing or repeated", i, sp.style)
		}
		seen[sp.style] = true
	}
	if b.songPhase != 2 {
		t.Errorf("the last song asked for is %d, want the third", b.songPhase)
	}
	// between 4 and 5 attacks in the whole fight
	used := map[bossAtk]bool{}
	for _, ph := range b.def.phases {
		for _, a := range ph.attacks {
			used[a] = true
		}
	}
	if len(used) < 7 || len(used) > 9 { // the five of the first prototype and the three new ones (the scream is a reaction)
		t.Errorf("the boss has %d attacks, want 7 to 9", len(used))
	}
}

// ---- dying: only the FIGHT starts again, all his life, the afro grows, 6 sizes ---------------------------------------------

// bossKill: the boss kills player pl (two blows).
func bossKill(g *Game, pl *Player) {
	b := g.boss
	b.immT = [2]float64{}
	g.bossHurt(pl, b.pos, baDiscs)
	b.immT = [2]float64{}
	g.bossHurt(pl, b.pos, baDiscs)
}

func TestBossDeathRestartsOnlyTheFightAndGrowsTheAfro(t *testing.T) {
	g := bossGame(t, false, 0)
	if g.bossAfro(g.p) != 0 {
		t.Fatal("the afro starts at 0")
	}
	bossFightNow(g, 0)
	lvl, nProps := g.lvl, len(g.lvl.Props)
	nGuests, nGuards := len(g.guests), len(g.guards)
	for try := 1; try <= 8; try++ {
		b := g.boss
		if try > 1 {
			bossFightNow(g, 0)
		}
		for k := 0; k < 4; k++ {
			b.st, b.stT, b.stDur = bsStun, 0, 5
			b.prot, b.shieldT = 0, 0
			g.p.pos = Vec{b.pos.X + 14, b.pos.Y}
			g.bossStab(g.p)
		}
		if b.hp != 6 {
			t.Fatalf("try %d: hp %d after 4 blows", try, b.hp)
		}
		g.p.dead = false
		bossKill(g, g.p)
		if g.mode != ModeLose || !g.p.dead {
			t.Fatalf("try %d: the party must be lost (mode %d)", try, g.mode)
		}
		if g.bossRun.deaths[0] != try || g.bossRun.defeats != try {
			t.Fatalf("try %d: deaths %v defeats %d", try, g.bossRun.deaths, g.bossRun.defeats)
		}
		// the retry: ONLY the fight: the same level, nobody new, ALL his life, the afro one size bigger
		if !g.bossFightRetry() {
			t.Fatalf("try %d: the fight must be able to restart without loading the party", try)
		}
		g.bossRestartFight()
		if g.lvl != lvl || len(g.lvl.Props) != nProps || len(g.guests) != nGuests || len(g.guards) != nGuards {
			t.Fatalf("try %d: the party was loaded again (level %v props %d guests %d)", try, g.lvl == lvl, len(g.lvl.Props), len(g.guests))
		}
		if g.mode != ModePlay || g.p.dead || g.boss == b || g.boss.hp != g.boss.maxHP || g.boss.phase != bpJump || !g.bossArena {
			t.Fatalf("try %d: the boss must start again with full life (%+v)", try, g.boss)
		}
		if live := bossLiveGuests(g); live != 0 {
			t.Fatalf("try %d: %d guests alive after the restart", try, live)
		}
		if st := g.bossStartFor(0); dist(g.p.pos, st) > 1 {
			t.Fatalf("try %d: the player is at %v, want the start %v", try, g.p.pos, st)
		}
		want := try
		if want > bossAfroMax {
			want = bossAfroMax
		}
		if g.bossAfro(g.p) != want {
			t.Fatalf("try %d: afro %d, want %d", try, g.bossAfro(g.p), want)
		}
	}
	if bossAfroMax != 6 || len(bossAfroDims) != 7 {
		t.Fatalf("6 sizes of afro, got %d", bossAfroMax)
	}
	for n := 1; n <= bossAfroMax; n++ { // every size draws something and each is bigger than the one before
		im := bossAfroImage(n, bossAfroColor(g.p), false)
		front := bossAfroImage(n, bossAfroColor(g.p), true)
		if im == nil || front == nil || im.Bounds().Dx() <= 2 {
			t.Fatalf("afro %d has no picture", n)
		}
		if n > 1 && im.Bounds().Dx() <= bossAfroImage(n-1, bossAfroColor(g.p), false).Bounds().Dx() {
			t.Errorf("afro %d is not bigger than %d", n, n-1)
		}
	}
	// it goes back to normal on leaving
	g.loadLevel(0)
	if g.bossRun.on || g.bossAfro(g.p) != 0 || g.boss != nil || g.bossArena {
		t.Fatalf("leaving the party must clear the mode and the afro: %+v", g.bossRun)
	}
}

// bossLiveGuests: guests that are alive besides the DJ.
func bossLiveGuests(g *Game) int {
	n := 0
	for _, gu := range g.guests {
		if !gu.out() && gu != g.boss.dj {
			n++
		}
	}
	for _, gd := range g.guards {
		if !gd.dead {
			n++
		}
	}
	return n
}

// the afro grows ONLY with the deaths the boss causes: not a death before he jumps, nor any other cause
func TestBossAfroOnlyFromBossDeaths(t *testing.T) {
	g := bossGame(t, false, 0)
	// before he jumps: a death does not grow the afro, does not count as a defeat, and the party loads again
	g.p.dead = false
	g.die("test")
	if g.mode != ModeLose || g.bossRun.deaths[0] != 0 || g.bossRun.defeats != 0 || g.bossAfro(g.p) != 0 {
		t.Fatalf("a death before the boss: deaths %v defeats %d", g.bossRun.deaths, g.bossRun.defeats)
	}
	if g.bossFightRetry() {
		t.Fatal("before the jump the retry loads the party (there is no fight to restart)")
	}
	g.mode = ModePlay
	g.loadLevel(g.levelIdx)
	g.mode = ModePlay
	if g.boss == nil || g.boss.phase != bpSeated || g.bossArena {
		t.Fatalf("the party loads again, seated: %+v", g.boss)
	}
	// in the fight but not by his hand (a test death): the defeat counts for Murrey, the afro does not grow
	bossFightNow(g, 0)
	g.p.dead = false
	g.die("test")
	if g.bossRun.deaths[0] != 0 || g.bossRun.defeats != 1 || g.bossAfro(g.p) != 0 {
		t.Fatalf("a death that is not his: deaths %v defeats %d", g.bossRun.deaths, g.bossRun.defeats)
	}
	// by his hand: it grows
	g.bossRestartFight()
	bossFightNow(g, 0)
	bossKill(g, g.p)
	g.bossRestartFight()
	if g.bossRun.deaths[0] != 1 || g.bossAfro(g.p) != 1 {
		t.Fatalf("killed by the boss: deaths %v afro %d", g.bossRun.deaths, g.bossAfro(g.p))
	}
}

// two players: the fight restarts only when both fall; every player has his own afro
func TestBossTwoPlayersRestartWhenBothFall(t *testing.T) {
	g := bossGame(t, true, 0)
	bossFightNow(g, 0)
	b := g.boss
	p1, p2 := g.players()[0], g.players()[1]
	bossKill(g, p2)
	if g.mode != ModePlay || !p2.dead || p1.dead || g.bossFightRetry() == false {
		t.Fatalf("p2 fell, p1 goes on: mode %d", g.mode)
	}
	bossKill(g, p1)
	if g.mode != ModeLose || g.bossRun.deaths != [2]int{1, 1} || g.bossRun.defeats != 1 {
		t.Fatalf("both fell: mode %d deaths %v defeats %d", g.mode, g.bossRun.deaths, g.bossRun.defeats)
	}
	g.bossRestartFight()
	if g.mode != ModePlay || p1.dead || p2.dead || g.boss == b || g.boss.hp != g.boss.maxHP {
		t.Fatalf("restart: mode %d p1 %v p2 %v", g.mode, p1.dead, p2.dead)
	}
	if g.bossAfro(p1) != 1 || g.bossAfro(p2) != 1 || dist(p1.pos, p2.pos) < 10 {
		t.Errorf("afros %d %d, players at %v %v", g.bossAfro(p1), g.bossAfro(p2), p1.pos, p2.pos)
	}
	for _, p := range []*Player{p1, p2} {
		if !g.lvl.Free(p.pos) || g.lvl.SolidP(p.pos.X, p.pos.Y) {
			t.Errorf("a player restarts on a solid: %v", p.pos)
		}
	}
}

// the blow of the boss: the first makes the afro bigger (immunity, a knock), the second kills
func TestBossFirstBlowGrowsTheAfroSecondKills(t *testing.T) {
	g := bossGame(t, false, 2)
	b := g.boss
	bossFightNow(g, 0)
	if g.bossAfro(g.p) != 2 {
		t.Fatalf("two deaths = afro 2, got %d", g.bossAfro(g.p))
	}
	g.bossHurt(g.p, b.pos, baDiscs)
	if g.p.dead || g.mode != ModePlay || g.bossAfro(g.p) != 3 || b.immT[0] <= 0 || g.p.knockT <= 0 {
		t.Fatalf("the first blow: dead %v afro %d imm %.1f knock %.1f", g.p.dead, g.bossAfro(g.p), b.immT[0], g.p.knockT)
	}
	g.bossHurt(g.p, b.pos, baDiscs) // inside the 2 s of immunity: nothing
	if g.p.dead || b.hits[0] != 1 {
		t.Fatal("a blow during the immunity must not count")
	}
	b.immT[0] = 0
	g.bossHurt(g.p, b.pos, baWoofer)
	if !g.p.dead || g.mode != ModeLose {
		t.Fatalf("the second blow must kill: dead %v mode %d", g.p.dead, g.mode)
	}
	if g.bossRun.lastAtk != int(baWoofer) || g.bossRun.deaths[0] != 3 {
		t.Errorf("last attack %d deaths %v", g.bossRun.lastAtk, g.bossRun.deaths)
	}
}

// ---- Murrey every 5th defeat, gentler after 5 -------------------------------------------------------------------------

func TestBossMurreyEveryFifthDefeat(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			g := bossGame(t, two, 0)
			uiLang = lang
			hit := []int{}
			for d := 1; d <= 12; d++ {
				g.bossRun.defeats = d
				g.bossRun.lastAtk = (d % int(baN))
				if g.bossTauntRetry(func() {}) {
					hit = append(hit, d)
					if !g.taunt.active || g.taunt.text == "" || strings.ContainsAny(g.taunt.text, "{}") {
						t.Fatalf("%v %s defeat %d: bad card %q", two, lang, d, g.taunt.text)
					}
					if g.taunt.dur < 4.9 || g.taunt.dur > 8.1 {
						t.Errorf("the card lasts %.1f s: unos segundos", g.taunt.dur)
					}
					// the text fits the big bubble (5 lines at most) and nothing is cut
					_, _, _, _, _, _, _, tw := tauntLayout(120, 120, 1)
					lines := g.tauntWrap(g.taunt.text, tw)
					if len(lines) > tauntMaxLines || strings.Join(lines, " ") != g.taunt.text {
						t.Errorf("%v %s defeat %d: the bubble cuts the text (%d lines): %q", two, lang, d, len(lines), g.taunt.text)
					}
					g.taunt.active = false
				}
				if g.bossTauntRetry(func() {}) && d%5 != 0 { // a second retry of the same defeat does not call him again
					t.Errorf("defeat %d called Murrey twice", d)
				}
			}
			if len(hit) != 2 || hit[0] != 5 || hit[1] != 10 {
				t.Fatalf("Murrey must come at the 5th and 10th defeat, came at %v", hit)
			}
		}
	}
	// the normal taunt of every 3rd death is off against a boss
	g := bossGame(t, false, 0)
	bossFightNow(g, 0)
	g.progress.Stats = map[string]int{tauntStatKey: 2}
	g.p.dead = false
	g.die("x")
	if g.taunt.pending {
		t.Error("the taunt of every 3rd death must not come against a boss")
	}
}

// the phrases and their hints exist in both languages and are not repeated until all were used
func TestBossMurreyTextsAreVariedAndBilingual(t *testing.T) {
	snapshotLang(t)
	seen := map[string]bool{}
	g := bossGame(t, false, 0)
	for k := 0; k < len(bossTaunts); k++ {
		g.bossRun.murreys = k + 1
		g.bossRun.lastAtk = -1
		uiLang = "es"
		es := g.bossTauntText()
		uiLang = "en"
		en := g.bossTauntText()
		if es == en || seen[es] {
			t.Errorf("phrase %d: ES %q EN %q repeated or untranslated", k, es, en)
		}
		seen[es] = true
	}
	d := bossBarcelona
	for a := baDiscs; a <= baScream; a++ { // (the attacks of the other bosses have their own tests)
		if d.hints[a][0] == "" || d.hints[a][1] == "" || len([]rune(d.hints[a][0])) > 70 {
			t.Errorf("attack %d: hint %q", a, d.hints[a])
		}
	}
}

func TestBossGentlerAfterFiveDefeats(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	hp, speed, warn := b.hp, g.bossSpeedK(), g.bossWarn(baDiscs)
	g.bossRun.defeats = bossEasyAfter - 1
	if g.bossSpeedK() != 1 || g.bossWarn(baDiscs) != warn {
		t.Fatal("4 defeats must not change the boss")
	}
	g.bossRun.defeats = bossEasyAfter
	if math.Abs(g.bossSpeedK()-0.85*speed) > 1e-9 || math.Abs(g.bossWarn(baDiscs)-(warn+0.2)) > 1e-9 {
		t.Fatalf("after 5 defeats: speed %.2f (want 0.85) warn %.2f (want %.2f)", g.bossSpeedK(), g.bossWarn(baDiscs), warn+0.2)
	}
	if b.hp != hp || bossBarcelona.hp != 10 {
		t.Fatal("the boss never gets less life")
	}
	// the discs really fly slower
	bossFightNow(g, 0)
	b.atk = baDiscs
	g.bossWindBegin()
	g.bossActBegin()
	sp := math.Hypot(b.discs[0].vel.X, b.discs[0].vel.Y)
	if math.Abs(sp-bossDiscSpeed*0.85) > 0.01 {
		t.Errorf("disc speed %.1f, want %.1f", sp, bossDiscSpeed*0.85)
	}
}

// ---- winning completes the party ---------------------------------------------------------------------------------------

func TestBossWinCompletesTheParty(t *testing.T) {
	g := bossGame(t, false, 3)
	b := g.boss
	bossFightNow(g, 2)
	b.hp = 1
	b.st, b.stT, b.stDur = bsStun, 0, 5
	g.p.pos = Vec{b.pos.X + 12, b.pos.Y}
	if !g.bossStab(g.p) || b.phase != bpDying || g.mode != ModePlay {
		t.Fatalf("the last blow: phase %d mode %d", b.phase, g.mode)
	}
	bossStep(g, int(bossDieT*60)+5)
	if !b.won || g.mode != ModeLevelDone || b.phase != bpDone {
		t.Fatalf("winning must complete the party: won %v mode %d phase %d", b.won, g.mode, b.phase)
	}
	if !g.djDead || !b.dj.dead {
		t.Error("the DJ must be out once beaten")
	}
	if g.bossRun.on || g.bossAfro(g.p) != 0 {
		t.Errorf("the afro must go back to normal on winning: %+v", g.bossRun)
	}
	if g.endTime <= 0 {
		t.Error("completeLevel did not run (no end time)")
	}
}

// ---- the attacks -----------------------------------------------------------------------------------------------------

func TestBossDiscsHurtAndBounce(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 0)
	b.atk, b.pos = baDiscs, Vec{480, 360}
	g.p.pos = Vec{700, 360}
	b.immT = [2]float64{}
	g.bossWindBegin()
	if len(b.aims) != b.phaseDef().discs {
		t.Fatalf("%d lines for %d discs", len(b.aims), b.phaseDef().discs)
	}
	b.st = bsAct
	g.bossActBegin()
	for i := 0; i < 60*4 && b.hits[0] == 0; i++ {
		g.time += 1.0 / 60
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
	}
	if b.hits[0] != 1 {
		t.Fatalf("a disc aimed at the player never hurt him (hits %d, discs %d)", b.hits[0], len(b.discs))
	}
	// a disc on the arena's edge bounces
	b.discs = []bossDisc{{pos: Vec{b.def.arena.X + 2, 300}, vel: Vec{-100, 0}}}
	g.p.pos = Vec{900, 420}
	g.bossProjectiles(1.0 / 30)
	if b.discs[0].vel.X <= 0 || b.discs[0].bounces != 1 {
		t.Errorf("the disc did not bounce on the edge: %+v", b.discs[0])
	}
	// and on the booth
	b.discs = []bossDisc{{pos: Vec{480, b.def.stage.Y + b.def.stage.H + 3}, vel: Vec{0, -110}}}
	g.bossProjectiles(1.0 / 20)
	if b.discs[0].vel.Y <= 0 {
		t.Errorf("the disc went through the booth: %+v", b.discs[0])
	}
}

func TestBossBassRingHasGaps(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 1)
	b.atk, b.pos = baWoofer, Vec{480, 360}
	g.p.pos = Vec{600, 360}
	g.bossWindBegin()
	if len(b.ring.gaps) < b.phaseDef().gaps || bossAngDiff(b.ring.gaps[0], 0) > 1e-9 {
		t.Fatalf("gaps %v: one must face the player (angle 0)", b.ring.gaps)
	}
	b.st = bsAct
	g.bossActBegin()
	for i := 0; i < 400 && b.ring.on; i++ {
		g.bossProjectiles(1.0 / 60)
	}
	if b.hits[0] != 0 {
		t.Fatal("standing in the gap the ring must not hurt")
	}
	// out of the gap it does
	g.bossWindBegin()
	g.p.pos = Vec{480 + 130*math.Cos(b.ring.gaps[0]+math.Pi/2*0.9), 360 + 130*math.Sin(b.ring.gaps[0]+math.Pi/2*0.9)}
	g.p.pos = Vec{clampF(g.p.pos.X, 30, 930), clampF(g.p.pos.Y, 180, 430)}
	// (the angle is measured from the boss to the player: make the gaps leave the player out)
	b.ring.gaps = []float64{g.bossAngleTo(b.pos, g.p.pos) + math.Pi}
	b.ring.on, b.ring.r, b.ring.hurt = true, 14, [2]bool{}
	for i := 0; i < 600 && b.ring.on; i++ {
		g.bossProjectiles(1.0 / 60)
	}
	if b.hits[0] != 1 {
		t.Fatalf("the ring did not hurt a player outside the gaps (hits %d)", b.hits[0])
	}
}

func TestBossLasersHaveGaps(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 2)
	b.atk = baLasers
	g.p.pos = Vec{400, 300}
	g.bossWindBegin()
	if len(b.sweeps) != 2 || b.sweeps[0].vertical || !b.sweeps[1].vertical {
		t.Fatalf("phase 3: two lasers, across then along: %+v", b.sweeps)
	}
	for i, s := range b.sweeps {
		c := 400.0
		if s.vertical {
			c = 300
		}
		if len(s.gaps) != 1 || math.Abs(s.gaps[0]-c) < 40 || math.Abs(s.gaps[0]-c) > 100 {
			t.Errorf("sweep %d: the gap %v must be near the player but not on him", i, s.gaps)
		}
	}
	run := func(x, y float64, g0, g1 []float64) int {
		g.p.pos, g.p.dead, g.mode = Vec{x, y}, false, ModePlay
		g.bossWindBegin()
		b.sweeps[0].gaps, b.sweeps[1].gaps = g0, g1
		b.hits, b.immT = [2]int{}, [2]float64{}
		b.st, b.stT = bsAct, 0
		g.bossActBegin()
		for i := 0; i < 60*8 && !g.bossActTick(0); i++ {
			b.stT += 1.0 / 60
			g.bossProjectiles(1.0 / 60)
			b.immT = [2]float64{}
		}
		return b.hits[0]
	}
	// in the gap of both beams (the gap of the first on x, the one of the second on y) nothing touches him
	if n := run(400, 300, []float64{400}, []float64{300}); n != 0 {
		t.Errorf("standing in both gaps the lasers hurt %d times", n)
	}
	// out of the gap of the first, the beam that goes across hurts him
	if n := run(400, 300, []float64{100}, []float64{300}); n == 0 {
		t.Error("the beam going across did not hurt a player outside its gap")
	}
	// out of the gap of the second, the beam that goes along hurts him
	if n := run(400, 300, []float64{400}, []float64{430}); n == 0 {
		t.Error("the beam going along did not hurt a player outside its gap")
	}
}

func TestBossDancersDieInOneBlowAndDoNotCount(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 0)
	crowd, total, alive := len(g.guests), g.total, g.aliveCount()
	b.atk = baDancers
	g.bossWindBegin()
	b.st = bsAct
	g.bossActBegin()
	if len(b.minions) != b.phaseDef().dancers {
		t.Fatalf("%d dancers, want %d", len(b.minions), b.phaseDef().dancers)
	}
	if len(g.guests) != crowd || g.total != total || g.aliveCount() != alive {
		t.Fatal("the dancers must not be guests: they do not count for the win")
	}
	m := b.minions[0]
	g.p.pos = Vec{m.pos.X + 10, m.pos.Y}
	if !g.bossStab(g.p) || !m.dead {
		t.Fatal("one blow must kill a dancer")
	}
	// they run at the player and grab him: a blow of the boss
	g.p.pos = Vec{500, 330}
	b.minions[1].pos = Vec{520, 330}
	b.immT = [2]float64{}
	for i := 0; i < 200 && b.hits[0] == 0; i++ {
		g.bossMinionsUpdate(1.0 / 60)
	}
	if b.hits[0] != 1 {
		t.Error("a dancer that reaches the player must hurt him")
	}
	// at most 4 at once
	b.minions = nil
	for i := 0; i < 5; i++ {
		b.atk = baDancers
		g.bossWindBegin()
		g.bossActBegin()
	}
	if len(b.minions) > bossDancersMax {
		t.Errorf("%d dancers at once, the limit is %d", len(b.minions), bossDancersMax)
	}
}

func TestBossDropRingAndLanding(t *testing.T) {
	g := bossGame(t, false, 0)
	b := g.boss
	bossFightNow(g, 2)
	b.atk = baDrop
	g.p.pos = Vec{600, 360}
	g.bossWindBegin()
	b.st, b.stT = bsWind, 0
	for b.stT < g.bossWarn(baDrop) {
		b.stT += 1.0 / 60
		if b.stT < 0.4 { // it follows the player...
			g.p.pos.X += 0.2
		}
		g.bossWindTick(1.0 / 60)
	}
	lock := b.lock
	g.p.pos = Vec{lock.X + 5, lock.Y} // ...and stops: he is under the ring when it lands
	g.bossActBegin()
	if b.hits[0] != 1 || dist(b.pos, lock) > 1 || b.air {
		t.Fatalf("the landing must hurt who stands in the ring: hits %d pos %v lock %v", b.hits[0], b.pos, lock)
	}
	b.hits, b.immT = [2]int{}, [2]float64{}
	g.p.pos = Vec{lock.X + 90, lock.Y}
	g.bossActBegin()
	if b.hits[0] != 0 {
		t.Error("a player out of the ring must not be hurt")
	}
	if bossAttacks[baDrop].stun < 1 || bossAttacks[baDrop].stun > 2.5 {
		t.Errorf("the stun after the drop: %.1f s", bossAttacks[baDrop].stun)
	}
}

// every attack has a clear warning and is followed by a stun of 1-2 s
func TestBossAttacksWarnAndStun(t *testing.T) {
	g := bossGame(t, false, 0)
	for a := baDiscs; a <= baScream; a++ { // (the attacks of the other bosses have their own tests)
		sp := bossAttacks[a]
		if sp == nil {
			t.Fatalf("attack %d has no row in the table", a)
		}
		if sp.warn < 0.9 || sp.stun < 1 || sp.stun > 2.1 {
			t.Errorf("attack %d: warning %.1f stun %.1f", a, sp.warn, sp.stun)
		}
	}
	// a whole cycle: move -> wind (armoured) -> act (armoured) -> stun (open) -> move
	b := g.boss
	bossFightNow(g, 0)
	g.p.pos = Vec{600, 360}
	b.gap = 0
	seen := map[int]bool{}
	for i := 0; i < 60*20 && b.phase == bpFight; i++ {
		g.time += 1.0 / 60
		g.updateBoss(1.0 / 60)
		b.immT = [2]float64{1, 1} // (he cannot hurt: only the order is watched)
		seen[b.st] = true
		switch b.st {
		case bsWind, bsAct:
			if b.vulnerable() {
				t.Fatal("armoured while he winds up and attacks")
			}
		case bsStun, bsMove:
			if !b.vulnerable() {
				t.Fatal("open while he is dizzy or walking")
			}
		}
	}
	for _, st := range []int{bsMove, bsWind, bsAct, bsStun} {
		if !seen[st] {
			t.Errorf("the state %d never happened in 20 s", st)
		}
	}
}

// ---- two players -------------------------------------------------------------------------------------------------------

func TestBossTwoPlayers(t *testing.T) {
	g := bossGame(t, true, 0)
	if !g.is2P() {
		t.Fatal("not a 2 player game")
	}
	b := g.boss
	p1, p2 := g.players()[0], g.players()[1]
	bossFightNow(g, 0)
	// one life bar, both can hit him
	for _, p := range []*Player{p1, p2} {
		b.st, b.stT, b.stDur = bsStun, 0, 9
		b.prot, b.shieldT = 0, 0
		p.pos = Vec{b.pos.X + 12, b.pos.Y}
		g.withPlayer(p, func() { g.bossStab(p) })
	}
	if b.hp != b.maxHP-2 {
		t.Fatalf("both players hit the same life bar: hp %d, want %d", b.hp, b.maxHP-2)
	}
	// every player has his own blows and his own afro
	g.bossHurt(p2, b.pos, baDiscs)
	if g.bossAfro(p2) != 1 || g.bossAfro(p1) != 0 {
		t.Fatalf("afro p1 %d p2 %d", g.bossAfro(p1), g.bossAfro(p2))
	}
	b.immT = [2]float64{}
	g.bossHurt(p2, b.pos, baDiscs) // the second blow: p2 falls, p1 goes on
	if !p2.dead || p1.dead || g.mode != ModePlay || b.phase != bpFight {
		t.Fatalf("p2 falls and p1 goes on: p1 dead %v p2 dead %v mode %d", p1.dead, p2.dead, g.mode)
	}
	if g.bossRun.deaths != [2]int{0, 1} {
		t.Fatalf("the deaths of the team count for the afro by player: %v", g.bossRun.deaths)
	}
	b.st, b.stT, b.stDur = bsStun, 0, 9
	b.prot, b.shieldT, b.streak = 0, 0, 0
	p1.pos = Vec{b.pos.X + 12, b.pos.Y}
	g.withPlayer(p1, func() { g.bossStab(p1) })
	if b.hp != b.maxHP-3 {
		t.Fatalf("p1 keeps hitting him: hp %d", b.hp)
	}
	// the attacks aim at both (the gaps of the ring: one towards each)
	p1.pos, p2.dead, p2.pos = Vec{300, 360}, false, Vec{700, 360}
	b.pos, b.atk = Vec{480, 360}, baWoofer
	g.bossWindBegin()
	if len(b.ring.gaps) < 2 {
		t.Errorf("two players, %d gaps in the ring", len(b.ring.gaps))
	}
	// the defeat of the team: both out
	b.immT = [2]float64{}
	b.hits = [2]int{1, 1}
	g.bossHurt(p1, b.pos, baDiscs)
	g.bossHurt(p2, b.pos, baDiscs)
	if g.mode != ModeLose || g.bossRun.defeats != 1 || g.bossRun.deaths != [2]int{1, 1} {
		t.Fatalf("both fell: mode %d defeats %d deaths %v", g.mode, g.bossRun.defeats, g.bossRun.deaths)
	}
}

// ---- the party: the guests cap and the party without the mode -------------------------------------------------------------------

func TestBossRespectsTheGuestCap(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := bossGame(t, two, 0)
		n := len(g.guests) + len(g.guards)
		if c := g.totalCap(); n > c {
			t.Errorf("2P %v: %d people, the cap is %d", two, n, c)
		}
		if g.total > g.totalCap() {
			t.Errorf("2P %v: BAJAS target %d over the cap %d", two, g.total, g.totalCap())
		}
		bossFightNow(g, 2)
		for a := baDiscs; a < baN; a++ { // the attacks add no guests at all
			g.boss.atk = a
			g.bossWindBegin()
			g.boss.st = bsAct
			g.bossActBegin()
		}
		bossStep(g, 600)
		if m := len(g.guests) + len(g.guards); m != n {
			t.Errorf("2P %v: the fight changed the number of people from %d to %d", two, n, m)
		}
	}
}

// with the switch of the campaign off (and no DEBUG mode) BARCELONA is exactly what it was: the same def, the normal DJ
// (killable), no boss, no shield
func TestBossOffBarcelonaIsUntouched(t *testing.T) {
	g := layerGame(t, false)
	snapshotGlobals(t)
	pinSession(t, g, 22)
	pinDice(t, 22)
	prevSnd, prevCamp := g.snd, bossCampaignOn
	bossCampaignOn = false
	t.Cleanup(func() { g.snd = prevSnd; bossCampaignOn = prevCamp; g.loadLevel(0); g.mode = ModeMenu })
	g.snd = &Sounds{muted: true}
	g.bossRun = bossRun{}
	bi := bossBarcelona.levelIdx()
	base := levelDefs[bi]
	before := len(base.Props)
	g.loadLevel(bi)
	if g.boss != nil || g.bossRun.on {
		t.Fatal("the mode is off: no boss may exist")
	}
	for _, p := range g.lvl.Def.Props {
		if p.Kind == "boss_booth" || p.Kind == "boss_stage" {
			t.Fatalf("the booth of the boss is in the normal party: %s", p.Kind)
		}
	}
	if len(base.Props) != before {
		t.Fatal("the shared definition of BARCELONA changed")
	}
	var dj *Guest
	for _, gu := range g.guests {
		if gu.perf == "dj" {
			dj = gu
		}
	}
	if dj == nil || g.bossProtects(dj) || g.bossHidesGuest(dj) {
		t.Fatal("the DJ of the normal party must be a normal guest")
	}
	g.mode = ModePlay
	g.killGuest(dj, true)
	if !dj.dead || !g.djDead {
		t.Error("the DJ of the normal BARCELONA must die like always")
	}
	// the normal party ends with the last guest
	for _, gu := range g.guests {
		gu.dead = true
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	g.checkDone()
	if g.mode == ModePlay {
		t.Error("with the mode off the last guest must complete the party")
	}
	// loading any other party clears a mode that was left on
	g.bossBegin(bossBcnID, 3)
	g.loadLevel(0)
	if g.bossRun.on || g.bossRun.deaths != [2]int{} {
		t.Errorf("another party must clear the boss mode: %+v", g.bossRun)
	}
}

// the party of the boss: nothing stands on anything, everything is reachable, there is room all round the booth
func TestBossBarcelonaLevelGeometry(t *testing.T) {
	g := bossGame(t, false, 0)
	l := g.lvl
	for _, iss := range levelOverlaps(l) { // (the DJ stands behind the desk, inside the platform: that is the booth)
		if !(iss.What == "performer" && (iss.A == "boss_booth" || iss.B == "boss_booth")) {
			t.Fatalf("overlap in the party of the boss: %v", iss)
		}
	}
	var booth *Prop
	for _, p := range l.Props {
		if p.Name == "boss_booth" {
			booth = p
		}
	}
	if booth == nil {
		t.Fatal("no booth")
	}
	st := bossBarcelona.stage
	if booth.Foot.X != st.X || booth.Foot.Y != st.Y || booth.Foot.W != st.W || booth.Foot.H != st.H {
		t.Errorf("the solid part of the booth %v is not the stage %v", booth.Foot, st)
	}
	// the DJ cannot be reached: the nearest free spot to him is farther than the blow (26 px)
	dj := bossBarcelona.home
	for a := 0.0; a < 2*math.Pi; a += 0.1 {
		for r := 0.0; r < 60; r += 2 {
			p := Vec{dj.X + math.Cos(a)*r, dj.Y + math.Sin(a)*r}
			if l.Free(p) && dist(p, dj) < 30 {
				t.Fatalf("a player can stand at %v, %.0f px from the DJ: the booth is not protected by space", p, dist(p, dj))
			}
		}
	}
	// room all round the booth: free floor 30 px away on every side, and a path from the start to each
	d := l.Def
	for _, p := range []Vec{{st.X - 30, st.Y + st.H/2}, {st.X + st.W + 30, st.Y + st.H/2}, {480, st.Y - 30}, {480, st.Y + st.H + 30}, bossBarcelona.land} {
		q := l.NearestFree(p)
		if dist(p, q) > 6 || l.Path(d.Start, q) == nil {
			t.Errorf("no walkable room at %v (free spot %v)", p, q)
		}
	}
	if bad := genBad(d); len(bad) > 0 {
		t.Errorf("unreachable: %v", bad)
	}
	// the whole square is walkable from the start and the arena is big
	cs := d.CellSize
	free, all := 0, 0
	for y := bcnBackH + cs/2; y < 440; y += cs {
		for x := cs / 2; x < 960; x += cs {
			all++
			if p := (Vec{x, y}); l.Free(p) {
				free++
				if l.Path(d.Start, p) == nil {
					t.Errorf("free spot %v cut off from the start", p)
				}
			}
		}
	}
	if free*100 < all*72 {
		t.Errorf("only %d%% of the square is free", free*100/all)
	}
	// where the boss lands and the arena corners are free floor
	for _, p := range []Vec{bossBarcelona.land, {bossBarcelona.arena.X + 30, bossBarcelona.arena.Y + 30}, {bossBarcelona.arena.X + bossBarcelona.arena.W - 30, bossBarcelona.arena.Y + bossBarcelona.arena.H - 30}} {
		if !l.Free(l.NearestFree(p)) {
			t.Errorf("nothing free near %v", p)
		}
	}
}

// the texts: every banner and tag of the boss has an English text; the proper name stays
func TestBossTextsInBothLanguages(t *testing.T) {
	snapshotLang(t)
	g := bossGame(t, false, 0)
	b := g.boss
	strs := []string{"¡TU AFRO CRECE!", "Otro golpe y te quedas fuera", "Golpéale cuando se quede mareado", bossRowPrefix + bossBarcelona.name,
		"El DJ está protegido: elimina primero a todos los invitados", "El DJ te ha mandado a la cola del guardarropa",
		b.def.name + " SALTA DE LA CABINA", b.def.name + " HA CAÍDO", g.lvl.Def.Intro}
	for _, ph := range b.def.phases {
		strs = append(strs, ph.name)
	}
	uiLang = "en"
	for _, s := range strs {
		if e := tr(s); e == s {
			t.Errorf("no English text for %q", s)
		}
	}
	if !strings.Contains(tr(b.def.name+" HA CAÍDO"), b.def.name) {
		t.Error("the name of the boss must not be translated")
	}
}

// DEBUG: the row of the page FIESTAS starts the party in boss mode; the flag does it with the deaths of the run
func TestBossDebugRowAndFlag(t *testing.T) {
	g := prizeGame(t)
	snapshotGlobals(t)
	pinSession(t, g, 23)
	pinDice(t, 23)
	prev := testStartLevel
	prevSnd, prevProg := g.snd, progressFrozen
	t.Cleanup(func() {
		testStartLevel = prev
		g.snd, progressFrozen = prevSnd, prevProg
		g.bossRun, g.boss = bossRun{}, nil
		debugSnap = nil
		g.loadLevel(0)
		g.mode = ModeMenu
	})
	g.snd = &Sounds{muted: true}
	testStartLevel = func(g *Game, i int) { g.loadLevel(i); g.mode = ModePlay }
	row := debugRowNamed(t, g, bossRowPrefix+bossBarcelona.name)
	if row.page != dbgPgBoss {
		t.Errorf("the row is on page %d, want JEFES", row.page)
	}
	row.act()
	if !g.bossRun.on || g.boss == nil || g.levelIdx != bossBarcelona.levelIdx() || g.bossRun.deaths != [2]int{} {
		t.Fatalf("the DEBUG row did not start the boss: %+v", g.bossRun)
	}
	if !g.bossArena || g.boss.phase != bpJump || bossLiveGuests(g) != 0 {
		t.Fatalf("a loose fight starts at the jump, with a clean arena: arena %v phase %d guests %d", g.bossArena, g.boss.phase, bossLiveGuests(g))
	}
	if debugSnap == nil {
		t.Error("the DEBUG row must freeze the progress (debugBegin)")
	}
	g.bossFlag(bossBcnID, 4)
	if g.bossRun.deaths != [2]int{4, 4} || g.bossAfro(g.p) != 4 || g.bossRun.defeats != 4 || !progressFrozen {
		t.Fatalf("-bossdeaths 4: %+v afro %d frozen %v", g.bossRun, g.bossAfro(g.p), progressFrozen)
	}
	if g.bossStart("nobody", 0) || g.bossBegin("nobody", 0) {
		t.Error("an unknown boss must not start")
	}
	g.loadLevel(3 + 1) // any other party clears it
	if g.bossRun.on {
		t.Error("another party must clear the mode")
	}
}

// two players: more life (x1.7, a constant of the table), the phases at the same shares, the bar still fits its box
func TestBossTwoPlayersHaveMoreLife(t *testing.T) {
	g1 := bossGame(t, false, 0)
	one, cuts1 := g1.boss.maxHP, g1.boss.cuts
	if one != 10 || len(cuts1) != 2 || cuts1[0] != 7 || cuts1[1] != 4 || g1.boss.hp != 10 {
		t.Fatalf("one player: life %d cuts %v", one, cuts1)
	}
	g2 := bossGame(t, true, 0)
	b := g2.boss
	if bossTwoPlayerHP != 1.7 || bossBarcelona.hp2 != bossTwoPlayerHP {
		t.Fatalf("the factor of two players is %v", bossBarcelona.hp2)
	}
	if b.maxHP != 17 || b.hp != 17 || b.cuts[0] != 12 || b.cuts[1] != 7 || b.maxHP <= one {
		t.Fatalf("two players: life %d/%d cuts %v", b.hp, b.maxHP, b.cuts)
	}
	// every blow still counts one: 17 blows and the phases come at 12 and 7
	bossFightNow(g2, 0)
	p1 := g2.players()[0]
	phases := map[int]int{}
	for i := 0; i < 40 && b.phase == bpFight; i++ {
		b.st, b.stT, b.stDur = bsStun, 0, 9
		b.prot, b.shieldT = 0, 0
		b.clearFx(true)
		before := b.ph
		p1.pos = Vec{b.pos.X + 12, b.pos.Y}
		g2.withPlayer(p1, func() { g2.bossStab(p1) })
		if b.ph != before {
			phases[b.hp] = b.ph
			bossStep(g2, int(bossPhaseT*60)+2)
		}
	}
	if b.hitsDone != 17 || phases[12] != 1 || phases[7] != 2 {
		t.Fatalf("17 blows with phases at 12 and 7: blows %d phases %v", b.hitsDone, phases)
	}
	// the bar: 17 segments inside the same width, nothing wider than with one player, centred
	for _, n := range []int{10, 17, 25} {
		segW := math.Floor((bossBarW - bossBarSegG*float64(n-1)) / float64(n))
		segW = math.Min(segW, bossBarSegW)
		w := segW*float64(n) + bossBarSegG*float64(n-1)
		if segW < 8 || w > bossBarW {
			t.Errorf("%d segments: width %.0f of %.0f, segment %.0f", n, w, bossBarW, segW)
		}
	}
}

// DEBUG > JEFES: one row per boss of the table (a new boss shows up by itself) + Satan + the improved Satan; each launches the right fight
func TestBossDebugPageListsTheTable(t *testing.T) {
	g := prizeGame(t)
	snapshotGlobals(t)
	pinSession(t, g, 24)
	pinDice(t, 24)
	prev, pv2, pend := testStartLevel, hellV2, hellDbgPending
	prevSnd := g.snd
	t.Cleanup(func() {
		testStartLevel, hellV2, hellDbgPending = prev, pv2, pend
		g.snd = prevSnd
		g.bossRun, g.boss, g.bossBack, g.hell = bossRun{}, nil, false, nil
		debugSnap = nil
		g.loadLevel(0)
		g.mode = ModeMenu
	})
	g.snd = &Sounds{muted: true}
	testStartLevel = func(g *Game, i int) { g.loadLevel(i); g.mode = ModePlay }
	var labels []string
	for _, r := range g.debugRows() {
		if r.page == dbgPgBoss {
			labels = append(labels, r.label)
		}
	}
	want := []string{}
	for _, d := range bossDefs {
		want = append(want, bossRowPrefix+d.name)
		if d.twin {
			want = append(want, bossRowPrefix+d.name+bossRowPhase2)
		}
	}
	want = append(want, bossRowSatan, bossRowSatanV2)
	if len(labels) != len(want) {
		t.Fatalf("the page JEFES lists %v, want %v", labels, want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Errorf("row %d: %q want %q", i, labels[i], want[i])
		}
	}
	if debugPageNames[dbgPgBoss] != "JEFES" || langDataEN["JEFES"] == "" {
		t.Error("the page JEFES has no name or no English text")
	}
	before := cloneProgress(g.progress)
	// the DJ
	debugRowNamed(t, g, bossRowPrefix+bossBarcelona.name).act()
	if g.boss == nil || !g.bossRun.on || g.levelIdx != bossBarcelona.levelIdx() || !progressFrozen || debugSnap == nil || !g.bossArena {
		t.Fatalf("the row of the DJ did not launch his fight: boss %v", g.boss)
	}
	// leaving the party comes back to the list of bosses, in DEBUG
	g.loadLevel(0)
	g.mode = ModeMenu
	g.bossDebugReturn()
	if g.mode != ModeDebug || g.dbg.page != dbgPgBoss || g.bossBack {
		t.Fatalf("after leaving: mode %d page %d", g.mode, g.dbg.page)
	}
	// Satan, the old one and the improved one
	debugRowNamed(t, g, bossRowSatan).act()
	if !g.isHell() || hellDbgPending != 2 && hellDbgPending != 1 && g.hell == nil || hellV2 {
		t.Fatalf("Satan: hell %v v2 %v", g.isHell(), hellV2)
	}
	g.loadLevel(0)
	g.mode = ModeMenu
	g.bossDebugReturn()
	if g.mode != ModeDebug {
		t.Fatal("after Satan the list must come back")
	}
	debugRowNamed(t, g, bossRowSatanV2).act()
	if !g.isHell() || !hellV2 || g.hell == nil || !g.hell.v2.on {
		t.Fatalf("improved Satan: hell %v v2 %v", g.isHell(), hellV2)
	}
	// nothing of the real progress changed
	if g.progress.Unlocked != before.Unlocked || len(g.progress.Stats) != len(before.Stats) {
		t.Error("the progress changed")
	}
}
