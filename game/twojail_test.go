package game

import "testing"

// two players, the police called and one officer on the scene
func jailGame(t *testing.T) (*Game, *Cop) {
	old := jailHold // the custody flag is a global: leave it as found
	jailHold = false
	t.Cleanup(func() { jailHold = old })
	g := twoGame(true)
	g.policeCalled, g.pendingCar, g.pendingUnit = true, -1, -1
	g.p.pos, g.p2.pos = Vec{200, 300}, Vec{240, 300}
	c := &Cop{pos: Vec{220, 300}, dir: DirLeft, state: cSweep, maxChase: 6}
	g.cops = append(g.cops, c)
	return g, c
}

func seenKill(g *Game, p *Player) {
	g.withPlayer(p, func() { g.suspectSeen(suspPlayer, nil) })
}

func TestCuffsGoToOneAndThenToBoth(t *testing.T) {
	g, _ := jailGame(t)
	p1, p2 := g.p, g.p2
	g.wanted = 70 // the call to the police raised the search
	seenKill(g, p1)
	if !p1.jail.sus || p2.jail.sus {
		t.Fatal("the cuffs go only to the one they saw")
	}
	if !g.isSuspectP(p1) || g.isSuspectP(p2) {
		t.Fatalf("only the first is a suspect (wanted=%.0f)", g.wanted)
	}
	seenKill(g, p2) // they see the other one too
	if !g.isSuspectP(p1) || !g.isSuspectP(p2) {
		t.Fatal("seeing the second one too: the cuffs are for both")
	}
}

func TestKillerSeenClearsBothAndTheNextKillIsOnlyHis(t *testing.T) {
	g, _ := jailGame(t)
	p1, p2 := g.p, g.p2
	seenKill(g, p1)
	seenKill(g, p2)
	g.slasher = &Slasher{state: slHunt, pos: Vec{400, 300}, need: 2}
	g.suspectSeen(suspSlasher, nil)
	if g.isSuspectP(p1) || g.isSuspectP(p2) || g.wanted != 0 {
		t.Fatal("a killer seen killing takes the cuffs off both")
	}
	seenKill(g, p2) // he kills again and somebody sees it
	if g.isSuspectP(p1) || !g.isSuspectP(p2) {
		t.Fatalf("only the one who killed again is a suspect (p1=%v p2=%v)", p1.jail.sus, p2.jail.sus)
	}
	if p := g.suspectProblems(); len(p) != 0 {
		t.Fatal(p)
	}
}

func TestTwoKillersKeepTheCaseOpen(t *testing.T) {
	g, _ := jailGame(t)
	g.slasher = &Slasher{state: slGone}
	g.slot2.s = &Slasher{state: slHunt, pos: Vec{400, 300}}
	g.lastKiller = lastKill{kind: suspSlasher}
	g.updateSuspect()
	if g.lastKiller.kind != suspSlasher {
		t.Fatal("the second killer is still on the loose")
	}
}

func TestNobodySawItTheLastKillerIsTheSuspect(t *testing.T) {
	g, _ := jailGame(t)
	g.p.jail.killT = 5
	g.p2.jail.killT = 9
	g.wanted = 0
	g.markPlayerWanted(70)
	if !g.p2.jail.sus || g.p.jail.sus {
		t.Fatal("with no witness of the kill the police want the last one who killed")
	}
}

func TestOfficerChasesTheSuspectNotTheOther(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.wanted = 70
	p2.jail.sus = true
	if got := g.copTarget(c); got != p2 {
		t.Fatal("the officer must go after the suspect, not the nearest player")
	}
	if g.copInterest(p1) || !g.copInterest(p2) {
		t.Fatal("interest follows the cuffs")
	}
	p1.jail.sus = true
	if got := g.copTarget(c); got != p1 && got != p2 {
		t.Fatal("nobody")
	}
}

func TestCatchHoldsHimAndPartyGoesOn(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	p1.jail.sus = true
	g.wanted = 70
	g.copCatch(c, p1)
	if !p1.jail.held || p1.dead || g.mode != ModePlay {
		t.Fatal("two players: the catch holds him, it does not end the party")
	}
	if p1.jail.sus || g.isSuspectP(p1) {
		t.Fatal("a prisoner is not a suspect any more")
	}
	if !jailHold || c.mayLeave() {
		t.Fatal("the officers stay while somebody is held")
	}
	if g.nearestPlayer(p1.pos) != p2 {
		t.Fatal("the others look at the free one")
	}
}

func TestPrisonBreakNeedsThePicksAndTakes20s(t *testing.T) {
	g, c := jailGame(t)
	p1 := g.p
	orig := p1.cs
	g.jailPlayer(c, p1)
	g.updateJail(300) // nobody comes: he cannot get out by himself, however long it takes
	if !p1.jail.held || p1.jail.picks || p1.jail.lastLife {
		t.Fatal("without the partner the prisoner never escapes")
	}
	g.handPicks(p1, g.p2)
	g.updateJail(10)
	if !p1.jail.held {
		t.Fatal("still chained after 10 s of the 20")
	}
	g.updateJail(10.5)
	if p1.jail.held || !p1.jail.lastLife {
		t.Fatal("after 20 s the chains break and it is his last life")
	}
	if p1.cs == orig || p1.speedMul() >= 1 {
		t.Fatal("prisoner suit and slower")
	}
	if p1.speedMul() != convictSpeed {
		t.Fatal("speed")
	}
	if jailHold {
		t.Fatal("nobody is held any more")
	}
}

func TestCaughtAgainAfterTheEscapeIsShot(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	p1.jail.lastLife = true
	g.copCatch(c, p1)
	if !p1.dead || p1.jail.held || p1.deathWhy != "¡La policía te ha disparado!" {
		t.Fatalf("no second chance after the escape: the officer shoots (dead=%v why=%q)", p1.dead, p1.deathWhy)
	}
	if !reviveBlocked(p1.deathWhy) || g.reviveTarget() != nil || g.canCallAmbulance(p2) {
		t.Fatal("a shot player cannot be brought back from the yellow booth")
	}
	if g.mode != ModePlay {
		t.Fatal("the other one is still free: the party goes on")
	}
	g.copCatch(c, p2) // the other one is caught with nobody left outside
	if !p2.dead || g.mode != ModeLose {
		t.Fatalf("nobody outside: game over (mode=%d)", g.mode)
	}
}

func TestPartnerDiesWhileHeldIsGameOver(t *testing.T) {
	g, c := jailGame(t)
	g.jailPlayer(c, g.p)
	// v1.8.0 (case H, twocaseh_test.go): a death that can still be saved (a piano) gives 60 s; one that cannot (shot,
	// T-Rex, zombie...) leaves nobody outside who could free his partner: both are out at once.
	g.withPlayer(g.p2, func() { g.die("¡La policía te ha disparado!") })
	if g.mode != ModeLose {
		t.Fatal("the free one died (no way back) while the other was in custody: both are out")
	}
}

func TestPartnerHurtWhileHeldGetsSixtySecondsThenBothLose(t *testing.T) {
	g, c := jailGame(t)
	g.jailPlayer(c, g.p)
	g.withPlayer(g.p2, func() { g.die("un piano") })
	if g.mode != ModePlay {
		t.Fatal("the free one is hurt but revivable and the other is held: 60 s, not lost yet")
	}
	for i := 0; i < 60*62 && g.mode == ModePlay; i++ {
		g.reviveHurtTick(1.0 / 60)
	}
	if g.mode != ModeLose {
		t.Fatal("his 60 s ran out with the partner still held: both lose")
	}
}

// v1.8.1: the second one falls while the first waits in custody: the party goes on, the first gets emergency picks.
func TestSecondCaughtGivesEmergencyPicksAndGoesOn(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	g.copCatch(c, p2)
	if g.mode != ModePlay || !p1.jail.held || !p2.jail.held || p2.dead {
		t.Fatalf("both held and the party goes on (mode=%d)", g.mode)
	}
	if !p1.jail.picks || p2.jail.picks {
		t.Fatal("only the first gets the emergency picks")
	}
	for i := 0; i < 600 && g.mode == ModePlay; i++ { // 10 s with both held and nobody free: no lock, no defeat
		g.updateJail(1.0 / 60)
		g.updateTwoPlayers(1.0 / 60)
	}
	if g.mode != ModePlay || !p1.jail.held || !jailHold {
		t.Fatal("10 s later the first is still chained and the party goes on")
	}
	g.updateJail(9.5)
	if !p1.jail.held {
		t.Fatal("19.5 s: still chained")
	}
	g.updateJail(1)
	if p1.jail.held || !p1.jail.lastLife || !p2.jail.held || g.mode != ModePlay {
		t.Fatal("at 20 s the first breaks free alone; the second is still held")
	}
	if !jailHold {
		t.Fatal("the second is still held: the officers stay")
	}
}

func TestFreedFirstRescuesTheSecond(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	g.copCatch(c, p2)
	g.updateJail(20.1)
	if p1.jail.held {
		t.Fatal("J1 must be free")
	}
	c.pos, c.dir = Vec{700, 100}, DirUp
	p1.pos = Vec{p2.jail.pos.X + 10, p2.jail.pos.Y}
	g.jailRescue(p2, p1, true, 0.1)
	if !p2.jail.picks {
		t.Fatal("one press of E from the freed J1 hands the picks to J2")
	}
	g.updateJail(20.1)
	if p2.jail.held || g.mode != ModePlay || jailHold {
		t.Fatal("both free, party on, nobody held")
	}
}

func TestFreedFirstCaughtAgainBothLose(t *testing.T) {
	g, c := jailGame(t)
	p1 := g.p
	g.jailPlayer(c, p1)
	g.copCatch(c, g.p2)
	g.updateJail(20.1)
	g.copCatch(c, p1) // J1 caught again before freeing J2
	if g.mode != ModeLose {
		t.Fatal("the one who escaped was caught again with the other still held: both lose")
	}
	if jailHold {
		t.Fatal("the defeat screen is free")
	}
}

func TestFirstThatAlreadyEscapedGetsNoSecondChance(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	g.handPicks(p1, p2)
	g.updateJail(20.1) // J1 escaped, lastLife
	g.jailPlayer(c, p2)
	if g.mode != ModePlay || !p2.jail.held {
		t.Fatal("J2 is held and J1 is free: the party goes on")
	}
	g.copCatch(c, p1) // J1 (already used his chance) caught with J2 held
	if g.mode != ModeLose {
		t.Fatal("no second emergency: both lose")
	}
}

func TestPartnerHandsThePicksUnseenAndCanLeave(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	c.pos, c.dir = Vec{700, 100}, DirUp // far and looking away
	p2.pos = Vec{p1.jail.pos.X + 10, p1.jail.pos.Y}
	for i := 0; i < 30 && !p1.jail.picks; i++ {
		g.jailRescue(p1, p2, true, 0.2)
	}
	if !p1.jail.picks || !p1.jail.held {
		t.Fatalf("one press of E next to him hands him the picks, he is still chained (progress %.1f)", p1.jail.free)
	}
	p2.pos = Vec{p1.jail.pos.X + 400, p1.jail.pos.Y + 100} // the rescuer leaves: the timer does not need him
	g.updateJail(19.5)
	if !p1.jail.held {
		t.Fatal("19.5 s: still chained")
	}
	g.updateJail(1)
	if p1.jail.held || !p1.jail.lastLife {
		t.Fatal("the chains break even with the rescuer away")
	}
	if g.progress.Stats["jail_helps"] != 1 {
		t.Fatalf("the help is counted once (jail_helps=%d)", g.progress.Stats["jail_helps"])
	}
}

func TestRescuerCaughtWhileTheTimerRunsKeepsTheTimer(t *testing.T) {
	g, c := jailGame(t)
	g.jailPlayer(c, g.p)
	g.handPicks(g.p, g.p2)
	g.updateJail(5)
	g.copCatch(c, g.p2)
	if g.mode != ModePlay || !g.p2.jail.held || !g.p.jail.picks {
		t.Fatal("the rescuer was caught during the 20 s: both held, the timer goes on, the party goes on")
	}
	g.updateJail(15.1)
	if g.p.jail.held || g.p.jail.t != 0 && g.p.jail.picks {
		t.Fatal("the original timer ends at 20 s from the picks")
	}
}

func TestRescueFailsIfAnOfficerSees(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	p2.pos = Vec{p1.jail.pos.X + 10, p1.jail.pos.Y}
	c.pos, c.dir = Vec{p2.pos.X + 30, p2.pos.Y}, DirLeft // looking straight at him
	for i := 0; i < 40; i++ {
		g.jailRescue(p1, p2, true, 0.2)
	}
	if !p1.jail.held || p1.jail.picks {
		t.Fatal("an officer saw them: the rescue cannot work")
	}
	// too far: nothing either
	c.pos, c.dir = Vec{900, 100}, DirUp
	p2.pos = Vec{p1.jail.pos.X + 200, p1.jail.pos.Y}
	g.jailRescue(p1, p2, true, 3)
	if !p1.jail.held || p1.jail.picks || p1.jail.free != 0 {
		t.Fatal("too far to hand him the picks")
	}
}

func TestOnePlayerCatchEndsTheParty(t *testing.T) {
	g := twoGame(false)
	c := &Cop{pos: Vec{210, 300}, dir: DirLeft, state: cChase}
	g.cops = append(g.cops, c)
	g.copCatch(c, g.p)
	if g.mode != ModeLose {
		t.Fatal("one player: a catch ends the party as always")
	}
	if g.copTarget(c) != g.p || !g.copInterest(g.p) == (g.wanted > 0) && g.wanted > 0 {
		t.Fatal("one player: the target is always him")
	}
}

func TestShakeOffAndCloseCaseClearTheCuffs(t *testing.T) {
	g, _ := jailGame(t)
	p1, p2 := g.p, g.p2
	g.wanted = 70
	p1.jail.sus, p2.jail.sus = true, true
	g.shakeOffPolice(p1)
	if p1.jail.sus || !p2.jail.sus || g.wanted == 0 {
		t.Fatal("one wardrobe change frees only him: the other one is still wanted")
	}
	g.shakeOffPolice(p2)
	if g.wanted != 0 {
		t.Fatal("nobody left to hunt")
	}
	p1.jail.sus, p2.jail.sus = true, true
	g.closeCase()
	if p1.jail.sus || p2.jail.sus {
		t.Fatal("a closed case leaves no suspects")
	}
}

func TestPrisonerSuitIsStriped(t *testing.T) {
	g, _ := jailGame(t)
	cs := g.prisonerCS(g.p)
	if cs == nil || cs.Spec == nil || cs.Spec.Pattern != 2 || cs.Spec.Top != TopLong {
		t.Fatal("the prisoner suit is a striped long-sleeved top")
	}
	if g.prisonerCS(g.p) != cs {
		t.Fatal("the suit is cached")
	}
	if g.prisonerCS(g.p2) == cs {
		t.Fatal("each player keeps his own build")
	}
}

func TestBallFollowsAtChainLength(t *testing.T) {
	g, _ := jailGame(t)
	p := g.p
	p.jail.lastLife = true
	p.jail.ball = p.pos
	p.pos.X += 60
	g.updateBall(p, 0.016)
	if d := dist(p.jail.ball, p.pos); d > chainLen+0.01 {
		t.Fatalf("the ball must be at a chain's length, it is %.1f away", d)
	}
}

// v1.8.0: ONE press of E is enough to hand over the picks (no holding for 5 s).
func TestOnePressHandsThePicks(t *testing.T) {
	g, c := jailGame(t)
	p1, p2 := g.p, g.p2
	g.jailPlayer(c, p1)
	c.pos, c.dir = Vec{700, 100}, DirUp
	p2.pos = Vec{p1.jail.pos.X + 10, p1.jail.pos.Y}
	g.jailRescue(p1, p2, true, 1.0/60)
	if !p1.jail.picks {
		t.Fatal("a single press next to him must hand over the picks")
	}
}

// v1.8.0: the prisoner suit goes on at the arrest (J1 white/black stripes, J2 the opposite); the ball no longer clinks.
func TestPrisonerSuitAtArrestAndInvertedForJ2(t *testing.T) {
	g, c := jailGame(t)
	before1, before2 := g.p.cs, g.p2.cs
	g.jailPlayer(c, g.p)
	g.jailPlayer(nil, g.p2)
	if g.p.cs == before1 || g.p2.cs == before2 || g.p.cs != g.prisonerCS(g.p) || g.p2.cs != g.prisonerCS(g.p2) {
		t.Fatal("both wear the prisoner suit from the arrest")
	}
	a, b := g.p.cs.Spec, g.p2.cs.Spec
	if a.Shirt == b.Shirt || a.Shirt != b.Shirt2 || a.Shirt2 != b.Shirt {
		t.Fatalf("J2's stripes must be the inverse of J1's: %v/%v vs %v/%v", a.Shirt, a.Shirt2, b.Shirt, b.Shirt2)
	}
	g.snd.sfx = map[string][]byte{}
	g.p.jail.lastLife, g.p.jail.ball, g.p.pos.X = true, g.p.pos, g.p.pos.X+80
	g.updateBall(g.p, 0.016)
	if _, ok := g.snd.sfx["chain"]; ok {
		t.Fatal("the ball must not make any sound")
	}
}

// v1.8.0: capturing a player does not send the unit home while he is held (a closed case or a cordon used to), and the
// custody has nothing to do with his ambulance: the HUD tells him to free him even when his ambulance is spent.
func TestHeldPlayerKeepsTheUnitAndTheRightMessage(t *testing.T) {
	g, c := jailGame(t)
	g.rev.spent[g.p2.idx&1] = true // J2 already used his ambulance
	g.jailPlayer(c, g.p2)
	c.state = cSearch
	g.closeCase() // e.g. a decoy suspect was taken meanwhile
	if c.state == cLeave || c.state == cCordon {
		t.Fatalf("the officer went away with J2 held (state %d)", c.state)
	}
	c.onSceneT = copMinStay + 5
	c.state = cCordon
	g.updateCordon(c, 0.1)
	if c.state == cLeave {
		t.Fatal("a cordon must not break up while a player is held")
	}
	if got := g.reviveHudLine(); got != "J2 detenido: ¡libéralo!" {
		t.Fatalf("the line over a held player must be about freeing him, not his ambulance: %q", got)
	}
	// freed: picks work whatever the ambulance
	g.p.pos = Vec{g.p2.jail.pos.X + 10, g.p2.jail.pos.Y}
	c.pos, c.dir = Vec{700, 100}, DirUp
	g.jailRescue(g.p2, g.p, true, 0.016)
	if !g.p2.jail.picks {
		t.Fatal("the spent ambulance must not block the picks")
	}
	g.p2.dead = true
	g.p2.jail.held = false
	if got := g.reviveHudLine(); got == "J2 detenido: ¡libéralo!" {
		t.Fatal("a dead player is not in custody")
	}
}
