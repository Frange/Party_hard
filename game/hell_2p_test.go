package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// hell2Game: hell for two players (Satan and Satanasa), the bosses already up and fighting; both players immune unless a test says so.
func hell2Game(t *testing.T, v2 bool) *Game {
	t.Helper()
	snapshotLang(t)
	prevV2, prevF, prevFo, prevTwo, prevDbg := hellV2, hellV2Fails, hellV2Force, twoPlayerMode, dbgTwoPlayers
	hellV2, hellV2Fails, hellV2Force, twoPlayerMode = v2, 0, 0, true
	t.Cleanup(func() {
		hellV2, hellV2Fails, hellV2Force, twoPlayerMode, dbgTwoPlayers = prevV2, prevF, prevFo, prevTwo, prevDbg
	})
	g := hellGameN(t, true)
	if g.p2 == nil || g.hell.b2 == nil {
		t.Fatal("hell with two players has no second player or no Satanasa")
	}
	g.hellForceFight()
	hellStep(g, 2)
	return g
}

func hell2Immune(g *Game) { g.hell.immT, g.hell.alt.immT = 100, 100 }

// both players at the entrance on free ground, two bosses with their own life, the pink throne solid and painted; one player unchanged
func TestHell2PSetupTwoBossesTwoThrones(t *testing.T) {
	g := hell2Game(t, false)
	h := g.hell
	p1, p2 := g.first(), g.p2
	if len(g.players()) != 2 || p1 == p2 || dist(p1.pos, p2.pos) < 20 {
		t.Fatalf("players %d at %v and %v", len(g.players()), p1.pos, p2.pos)
	}
	for _, p := range []*Player{p1, p2} {
		if g.lvl.SolidP(p.pos.X, p.pos.Y) || !hellInArena(p.pos, 4) {
			t.Fatalf("player at %v is inside a solid or out of the arena", p.pos)
		}
	}
	if h.kind != 0 || h.b2.kind != 1 || h.hp != hellHP2P || h.b2.hp != hellHP2P || h.hp == hellSatanHP {
		t.Fatalf("lives: Satan %d Satanasa %d (kinds %d %d)", h.hp, h.b2.hp, h.kind, h.b2.kind)
	}
	if dist(h.pos, hellLow(hellSeatRed())) > 12 || dist(h.b2.pos, hellLow(hellSeat2)) > 12 { // v1.9.210: they step down from the thrones
		t.Fatalf("they do not stand at their thrones: %v %v", h.pos, h.b2.pos)
	}
	// the thrones: the pink one is solid and painted (pink cushion) and the red one stays red; the one-player hell has only the red
	if g.lvl.Free(Vec{hellSeat2.X, hellThrone2.Y + 10}) || g.lvl.Free(Vec{hellSeatRed().X, hellThroneRed().Y + 10}) {
		t.Fatal("a throne is not solid")
	}
	two, one := paintHellN(true), paintHellN(false)
	cush := func(b *pixBuf, x int) [3]uint8 { c := b.get(x, 114); return [3]uint8{c.R, c.G, c.B} }
	redX := int(hellSeat.X - hellTwinShift)
	if cush(two, redX) != cush(one, int(hellSeat.X)) || cush(two, redX) != [3]uint8{0x8a, 0x0e, 0x18} {
		t.Fatalf("the red throne changed: %v", cush(two, redX))
	}
	if cush(two, int(hellSeat2.X)) != [3]uint8{0xc0, 0x3c, 0x80} || cush(one, int(hellSeat2.X)) == [3]uint8{0xc0, 0x3c, 0x80} {
		t.Fatalf("the pink throne: two %v one %v", cush(two, int(hellSeat2.X)), cush(one, int(hellSeat2.X)))
	}
	if hellThrone2.X < hellDais.X || hellThrone2.X+hellThrone2.W > hellDais.X+hellDais.W || hellThrone2.X < hellThroneRed().X+hellThroneRed().W+8 {
		t.Fatalf("the pink throne is off the dais or too close to the red one: %+v", hellThrone2)
	}
	if hellSeat2.Y < hellThrone2.Y+hellThrone2.H || hellSeat2.X < 16 || hellSeat2.X > screenW-16 {
		t.Fatal("bad seat")
	}
}

// one player: exactly as before
func TestHell2POnePlayerUnchanged(t *testing.T) {
	snapshotLang(t)
	prev, prevDbg := twoPlayerMode, dbgTwoPlayers
	twoPlayerMode, dbgTwoPlayers = false, false
	t.Cleanup(func() { twoPlayerMode, dbgTwoPlayers = prev, prevDbg })
	g := hellGame(t)
	h := g.hell
	if g.p2 != nil || h.b2 != nil || len(g.players()) != 1 || h.hp != hellSatanHP || hellTwo() {
		t.Fatal("one-player hell changed")
	}
	if !g.lvl.Free(Vec{hellSeat2.X, hellThrone2.Y + 10}) {
		t.Fatal("the pink throne is solid with one player")
	}
	if hellBG() != hellBGCache {
		t.Fatal("one player must use the red-only picture")
	}
}

// each boss has his own life and they never wind up at the same time; Satanasa never charges and lashes
func TestHell2PBossesOwnLifeTakeTurnsSatanasaLashes(t *testing.T) {
	for _, v2 := range []bool{false, true} {
		g := hell2Game(t, v2)
		h := g.hell
		g.p.pos = Vec{h.pos.X + 12, h.pos.Y}
		g.withPlayer(g.p, func() { g.hellStab(g.p) })
		if h.hp != hellHP2P-1 || h.b2.hp != hellHP2P {
			t.Fatalf("v2 %v: a blow to Satan changed %d / %d", v2, h.hp, h.b2.hp)
		}
		g.p2.pos = Vec{h.b2.pos.X - 10, h.b2.pos.Y}
		g.withPlayer(g.p2, func() { g.hellStab(g.p2) })
		if h.hp != hellHP2P-1 || h.b2.hp != hellHP2P-1 {
			t.Fatalf("v2 %v: a blow to Satanasa changed %d / %d", v2, h.hp, h.b2.hp)
		}
		both, starts := 0, [2]int{}
		seenAtk := map[int]bool{}
		prev := [2]int{-1, -1}
		for f := 0; f < 60*90 && g.mode == ModePlay; f++ {
			h.hits, h.alt.hits, h.immT, h.alt.immT = 0, 0, 0, 0 // they may hit (so they attack) but nobody falls
			g.p.pos, g.p2.pos = Vec{420, 230}, Vec{540, 230}    // in sight of both
			hellStep(g, 1)
			a0 := h.sb == sbWind || h.sb == sbStrike
			a1 := h.b2.sb == sbWind || h.b2.sb == sbStrike
			if a0 && a1 {
				both++
			}
			for i, b := range []*hellBoss{&h.hellBoss, h.b2} {
				if b.sb == sbWind && prev[i] != sbWind {
					starts[i]++
					if i == 1 {
						seenAtk[b.atk] = true
					}
				}
				prev[i] = b.sb
			}
		}
		if both != 0 {
			t.Fatalf("v2 %v: both bosses attacked at once in %d frames", v2, both)
		}
		if starts[0] < 2 || starts[1] < 2 {
			t.Fatalf("v2 %v: they take no turns: %v attacks", v2, starts)
		}
		if seenAtk[atkCharge] {
			t.Fatal("Satanasa charged")
		}
		if !seenAtk[atkWhip] {
			t.Fatalf("v2 %v: Satanasa never lashed (%v)", v2, seenAtk)
		}
		if h.kind != 0 {
			t.Fatal("a boss was left swapped in")
		}
	}
	// her pool has the lash and no charge, at every distance
	g := hell2Game(t, false)
	g.hellAsBoss(1, func() {
		seen := map[int]bool{}
		for _, d := range []float64{20, 70, 150} {
			for i := 0; i < 80; i++ {
				g.hell.pos, g.p.pos = Vec{480, 300}, Vec{480 + d, 300}
				g.hell.lastAtk = -1
				if at, ok := g.hellPickAttack(); ok {
					seen[at] = true
				}
			}
		}
		if seen[atkCharge] || !seen[atkWhip] || !seen[atkClaw] {
			t.Fatalf("Satanasa's attacks %v", seen)
		}
	})
}

// the lash: three lanes, a warning of at least 0.5 s, it hits whoever is on a lane (either player) with the normal rules
func TestHell2PWhipHitsBothPlayersOnLanes(t *testing.T) {
	g := hell2Game(t, false)
	h := g.hell
	g.hellAsBoss(1, func() {
		b := g.hell
		b.pos = Vec{480, 300}
		g.p.pos = Vec{480 + 80, 300} // player 1 on the middle lane
		g.hellStartAttack(atkWhip)
		if hellWindOf(atkWhip) < 0.5 {
			t.Fatal("no warning")
		}
	})
	g.p2.pos = Vec{480 + 80, 300 + 80*0.7} // not on a lane (between the middle and the side one)
	h.immT, h.alt.immT = 0, 0
	if h.b2.inWhip(g.p2.pos) && !h.b2.inWhip(g.p.pos) {
		t.Fatal("test setup")
	}
	hellStep(g, int((hellWindOf(atkWhip)-0.1)*60))
	if h.hits != 0 || h.alt.hits != 0 {
		t.Fatal("hit during the wind-up")
	}
	hellStep(g, 20)
	if h.hits != 1 {
		t.Fatalf("player 1 on the lane: hits %d", h.hits)
	}
}

// skeleton then death per player; one down, the other goes on; both down = restart; an area attack reaches both
func TestHell2PHitsPerPlayerAndRestart(t *testing.T) {
	g := hell2Game(t, false)
	h := g.hell
	p1, p2 := g.first(), g.p2
	g.withPlayer(p1, func() { g.hellHitFrom(h.pos, false) })
	if h.hits != 1 || h.alt.hits != 0 || !isHellCS(p1.cs) || isHellCS(p2.cs) || h.immT <= 0 || h.alt.immT != 0 {
		t.Fatalf("the first blow must only touch player 1: %d %d", h.hits, h.alt.hits)
	}
	g.withPlayer(p1, func() { g.hellHitFrom(h.pos, false) }) // inside his own immunity: nothing
	if p1.dead {
		t.Fatal("hit inside the immunity")
	}
	h.immT = 0
	g.withPlayer(p1, func() { g.hellHitFrom(h.pos, false) })
	if !p1.dead || p2.dead || g.mode != ModePlay {
		t.Fatalf("player 1 fell: dead %v/%v mode %d (the other must go on)", p1.dead, p2.dead, g.mode)
	}
	g.withPlayer(p2, func() { g.hellHitFrom(h.b2.pos, false) })
	if h.alt.hits != 1 || p2.dead || !isHellCS(p2.cs) {
		t.Fatal("player 2's first blow is a skeleton")
	}
	h.alt.immT = 0
	g.withPlayer(p2, func() { g.hellHitFrom(h.b2.pos, false) })
	if !p2.dead || g.mode != ModeLose {
		t.Fatalf("both fell: mode %d (the screen must restart)", g.mode)
	}
	if h.cur != nil {
		t.Fatal("the hits of a player were left swapped in")
	}
	// the fan of Satan hits both of them when both stand in it
	g2 := hell2Game(t, false)
	h2 := g2.hell
	h2.pos = Vec{480, 300}
	g2.p.pos = Vec{480 + 50, 300}
	g2.p2.pos = Vec{480 + 60, 300 + 8}
	h2.immT, h2.alt.immT = 0, 0
	g2.hellStartAttack(atkFan)
	hellStep(g2, int((hellWindOf(atkFan)+0.3)*60))
	if h2.hits != 1 || h2.alt.hits != 1 {
		t.Fatalf("the fan hit %d / %d, want both", h2.hits, h2.alt.hits)
	}
}

// the partner lifts the fallen one up (as a skeleton, once)
func TestHell2PPartnerLiftsFallenOnce(t *testing.T) {
	g := hell2Game(t, false)
	h := g.hell
	p1, p2 := g.first(), g.p2
	h.hits = 1
	g.withPlayer(p1, func() { g.die("test") })
	if !p1.dead || g.mode != ModePlay {
		t.Fatal("setup")
	}
	p1.pos = Vec{300, 400}
	p2.pos = Vec{300 + 80, 400}
	hell2Immune(g)
	hellStep(g, int((hellRescueT+0.5)*60))
	if !p1.dead {
		t.Fatal("lifted from far away")
	}
	p2.pos = Vec{300 + 14, 400}
	hellStep(g, int((hellRescueT-0.5)*60))
	if !p1.dead {
		t.Fatal("lifted too soon")
	}
	hellStep(g, 60)
	if p1.dead || !isHellCS(p1.cs) || h.hits != 1 || h.immT <= 0 {
		t.Fatalf("not lifted as a skeleton: dead %v hits %d", p1.dead, h.hits)
	}
	g.withPlayer(p1, func() { g.die("again") })
	hellStep(g, int((hellRescueT+1)*60))
	if !p1.dead {
		t.Fatal("lifted twice")
	}
}

// both bosses beaten = victory: the end puts player 1 on the red throne and player 2 on the pink one, and ends in the GOLD menu
func TestHell2PVictoryTwoThronesGoldMenu(t *testing.T) {
	g := hell2Game(t, false)
	oKon, oKonSeq := g.konamiOn, g.konami // the end of hell turns DEBUG on (hell_end.go): the shared game must not keep it
	t.Cleanup(func() { g.konamiOn, g.konami = oKon, oKonSeq })
	g.progress.MenuTier = tierGold
	h := g.hell
	hell2Immune(g)
	h.hp, h.b2.hp = 1, 1
	g.p.pos = Vec{h.pos.X + 10, h.pos.Y}
	g.withPlayer(g.p, func() { g.hellStab(g.p) })
	if !h.dead || h.phase != hpFight || h.b2.dead || h.b2.hp != 1 {
		t.Fatal("Satan fell and the party must go on with Satanasa")
	}
	if g.hellStab(g.p) {
		t.Fatal("a blow reached a fallen boss")
	}
	hellStep(g, 60)
	if h.phase != hpFight {
		t.Fatal("the end began with one boss alive")
	}
	g.p2.pos = Vec{h.b2.pos.X - 10, h.b2.pos.Y}
	g.withPlayer(g.p2, func() { g.hellStab(g.p2) })
	if !h.b2.dead {
		t.Fatal("Satanasa did not fall")
	}
	for i := 0; i < 60*5 && h.phase != hpEnd; i++ {
		hellStep(g, 1)
	}
	if h.phase != hpEnd {
		t.Fatalf("no end after both fell (phase %d)", h.phase)
	}
	e := &h.end
	for i := 0; i < 60*30 && e.stage < hesTransform; i++ {
		g.time += 1.0 / 60
		g.updateHell(1.0 / 60)
	}
	if e.stage < hesTransform || dist(e.pos, hellSeatRed()) > 1 || dist(e.pos2, hellSeat2) > 1 {
		t.Fatalf("the owners are not on their thrones: stage %d %v %v", e.stage, e.pos, e.pos2)
	}
	frames := 0
	for ; g.mode == ModePlay && frames < 60*120; frames++ {
		g.time += 1.0 / 60
		hellCodeEnter(g)
		g.updateHell(1.0 / 60)
	}
	navFake = nil
	if g.mode != ModeMenu || g.menuTier() != tierGold || g.hell != nil {
		t.Fatalf("the end did not leave in the GOLD menu: mode %d tier %d", g.mode, g.menuTier())
	}
}

// the improved Satan with two bosses: both teleport and the fight can be won
func TestHell2PImprovedBothTeleportAndWin(t *testing.T) {
	g := hell2Game(t, true)
	h := g.hell
	if !h.v2.on || !h.b2.v2.on {
		t.Fatal("v2 not on for both")
	}
	for f := 0; f < 60*400 && h.phase == hpFight; f++ {
		hell2Immune(g)
		for _, pl := range g.players() {
			pl := pl
			// each player stays by the nearest boss and hits as often as he can
			tgt := h.pos
			if !h.dead && (h.b2.dead || dist(pl.pos, h.pos) <= dist(pl.pos, h.b2.pos)) {
				tgt = h.pos
			} else {
				tgt = h.b2.pos
			}
			pl.pos = Vec{tgt.X + 12, tgt.Y}
			g.withPlayer(pl, func() { g.hellStab(pl) })
		}
		hellStep(g, 1)
	}
	if !(h.dead && h.b2.dead) {
		t.Fatalf("not both beaten: %v %v (hp %d %d)", h.dead, h.b2.dead, h.hp, h.b2.hp)
	}
	if h.v2.teleCount == 0 || h.b2.v2.teleCount == 0 {
		t.Fatalf("teleports: Satan %d Satanasa %d", h.v2.teleCount, h.b2.v2.teleCount)
	}
	if h.v2.maxStreak > hellV2Chain || h.b2.v2.maxStreak > hellV2Chain {
		t.Fatal("a chain of blows longer than allowed")
	}
}

// the texts of two players exist in both languages and fit the screen
func TestHell2PTexts(t *testing.T) {
	snapshotLang(t)
	g := hellGame(t)
	for _, s := range []string{"SATANASA", "¡SATÁN Y SATANASA SE LEVANTAN!", "Golpéalos hasta que caigan", "¡SATANASA HA CAÍDO!", "¡SATANASA TE HA CONVERTIDO EN ESQUELETO!",
		"Satanasa te ha enviado al más allá", "Quédate junto a tu compañero para levantarle", hellEndCaptions2[0]} {
		if langDataEN[s] == "" {
			t.Errorf("no English text for %q", s)
		}
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, s := range []string{"¡SATÁN Y SATANASA SE LEVANTAN!", "¡SATANASA HA CAÍDO!", "¡SATANASA TE HA CONVERTIDO EN ESQUELETO!", hellEndCaptions2[0]} {
			if w := g.textW(tr(s), 2); w > screenW-32 {
				t.Errorf("%s: %q is %.0f px wide at scale 2", lang, s, w)
			}
		}
		if w := g.textW(tr("Quédate junto a tu compañero para levantarle"), 1); w > screenW-32 {
			t.Errorf("%s: the rescue line is %.0f px wide", lang, w)
		}
		if w := g.textW(tr("SATANASA"), 1) + g.textW("20/20", 1); w > hell2BarW-12 {
			t.Errorf("%s: the label and the counter of her bar collide", lang)
		}
	}
	if hell2BarX < 16+196+12 || hell2BarX+2*hell2BarW+hell2BarGap > 812-12 {
		t.Errorf("the two bars touch the HUD or the trophies: x %.0f", hell2BarX)
	}
}

// the fall into hell: one player falls alone (as always), two players fall together
func TestHell2PFallDrawsBothPlayers(t *testing.T) {
	g := prizeGame(t)
	snapshotLang(t)
	prevTwo, prevDbg, prevDrawn := twoPlayerMode, dbgTwoPlayers, hfPlayersDrawn
	prevSnd := g.snd
	t.Cleanup(func() {
		twoPlayerMode, dbgTwoPlayers, hfPlayersDrawn = prevTwo, prevDbg, prevDrawn
		g.snd, g.hfall = prevSnd, nil
	})
	g.snd = &Sounds{muted: true}
	img := ebiten.NewImage(screenW, screenH)
	for _, two := range []bool{false, true} {
		twoPlayerMode, dbgTwoPlayers = two, false
		g.hfall = &hellFall{}
		for _, tt := range []float64{0.5, 2, 4, 5.5, hellFallLand + 0.3, hellFallLand + 1.2} {
			g.hfall.t = tt
			hfPlayersDrawn = 0
			g.drawHellFall(img)
			want := 1
			if two {
				want = 2
			}
			if hfPlayersDrawn != want {
				t.Fatalf("two=%v t=%.1f: %d players drawn, want %d", two, tt, hfPlayersDrawn, want)
			}
		}
	}
	g.hfall = nil
}

// the pair of thrones is centred on the middle of the room (x = 480) with two players; with one nothing moves
func TestHell2PThronesCentred(t *testing.T) {
	snapshotLang(t)
	prev, prevDbg := twoPlayerMode, dbgTwoPlayers
	t.Cleanup(func() { twoPlayerMode, dbgTwoPlayers = prev, prevDbg })
	twoPlayerMode, dbgTwoPlayers = true, false
	a, b := hellSeatRed(), hellSeat2
	if a.X+b.X != 960 || a.Y != b.Y || b.X-a.X < 80 || b.X-a.X > 130 {
		t.Fatalf("seats not symmetric about 480: %v %v", a, b)
	}
	ra, rb := hellThroneRed(), hellThrone2
	if ra.X+ra.W/2 != a.X || rb.X+rb.W/2 != b.X || ra.X+ra.W+16 > rb.X || ra.X < hellDais.X+16 || rb.X+rb.W > hellDais.X+hellDais.W-16 {
		t.Fatalf("thrones off their seats / overlap / off the dais: %+v %+v", ra, rb)
	}
	if a.X-hellApproachRed().X != 0 || b.X != hellApproach2.X {
		t.Fatalf("approach points do not match the seats: %v %v", hellApproachRed(), hellApproach2)
	}
	if hellDais.X+hellDais.W/2 != 480 {
		t.Fatal("the dais is not centred")
	}
	// the seat is not inside either solid throne and the player start is clear of both
	g := hell2Game(t, false)
	if dist(g.hell.pos, hellLow(a)) > 4 || dist(g.hell.b2.pos, hellLow(b)) > 4 {
		t.Fatalf("bosses not in front of their thrones: %v %v", g.hell.pos, g.hell.b2.pos)
	}
	for _, p := range g.players() {
		for _, r := range []Rect{ra, rb} {
			if r.Grow(4).Has(p.pos.X, p.pos.Y) {
				t.Fatalf("player %v trapped in a throne", p.pos)
			}
		}
	}
	// the painted picture is symmetric about the middle: both cushions, mirrored distance
	two := paintHellN(true)
	c := func(x int) [3]uint8 { q := two.get(x, 114); return [3]uint8{q.R, q.G, q.B} }
	if c(int(a.X)) != [3]uint8{0x8a, 0x0e, 0x18} || c(int(b.X)) != [3]uint8{0xc0, 0x3c, 0x80} {
		t.Fatalf("cushions: %v %v", c(int(a.X)), c(int(b.X)))
	}
	// one player: Satan in the centre, as always
	twoPlayerMode, dbgTwoPlayers = false, false
	if hellSeatRed() != hellSeat || hellSeat.X != 480 || hellThroneRed() != hellThrone || hellApproachRed() != hellApproach {
		t.Fatal("one-player hell moved")
	}
}
