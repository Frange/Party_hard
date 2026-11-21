package game

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// ESPECIAL CASINO-SKATE (levelobjectives_sp2.go): the five VIPs of the CASINO and the pig king of the SKATE PARK who
// gets up once. The rows of objCases (levelobjectives_test.go) use sp2KillVIPs / sp2DownTecno.

// sp2Party: the campaign level armed as a medal party, in play, with own dice. Returns the g.total of the level
// before the objective was armed.
func sp2Party(t *testing.T, key string, seed int64) (*Game, int) {
	t.Helper()
	g := sp2Game(t)
	prevRng, prevSeed := g.rng, objSP2Seed
	t.Cleanup(func() { g.rng, objSP2Seed = prevRng, prevSeed })
	g.rng = rand.New(rand.NewSource(seed))
	objSP2Seed = seed
	g.loadLevel(campaignIdx(key))
	total := g.total
	g.mode = ModePlay
	g.toasts = nil
	g.objBegin()
	g.lh.closed = true
	if g.obj == nil {
		t.Fatalf("%s: no objective armed", key)
	}
	g.time = 0
	if key == "casino" && len(g.objCasVIPs()) != objCasN {
		r := rand.New(rand.NewSource(seed))
		t.Fatalf("casino seed %d: %d VIPs (spots %d, free guests %d of %d, ids %d)", seed, len(g.objCasVIPs()), len(g.objCasSpots(r)), len(g.objPlainGuests(r)), len(g.guests), len(g.objCasPick(r, objCasN)))
	}
	return g, total
}

// sp2Game: medalGame with no VIP zone dice rolled by these tests (vipOff, also during medalGame's closing loadLevel),
// so the zones of the other tests come out exactly as without them (the party list draws the level behind it).
func sp2Game(t *testing.T) *Game {
	t.Helper()
	prev, prevElim := vipOff, vipEliminated
	vipEliminated = map[string]bool{}                            // killing a VIP marks him "eliminated" (global): never leak it to other tests
	t.Cleanup(func() { vipOff, vipEliminated = prev, prevElim }) // registered first: runs last
	g := medalGame(t)
	vipOff = true
	return g
}

// sp2KillVIPs: the player stabs the first n VIPs of the casino (the real killGuest).
func sp2KillVIPs(g *Game, n int) {
	vs := g.objCasVIPs()
	if len(vs) < n {
		panic(fmt.Sprintf("sp2KillVIPs: the casino has %d VIPs, %d asked", len(vs), n))
	}
	for _, v := range vs[:n] {
		g.killGuest(v.gu, true)
	}
}

// sp2Plain: an ordinary guest of the party that is not a VIP nor the pig king.
func sp2Plain(g *Game) *Guest {
	sp := g.objSP2()
	for _, gu := range g.guests {
		if gu.out() || gu.py != nil || gu.perf != "" {
			continue
		}
		if sp != nil && (sp.objCasVIPOf(gu) != nil || gu == sp.tc) {
			continue
		}
		return gu
	}
	return nil
}

// sp2Rise: the game time runs until the pig king is up again (the real objTick).
func sp2Rise(g *Game) {
	for i := 0; i < 80 && g.objSP2().down; i++ {
		g.time += 0.1
		g.objTick()
	}
}

// sp2DownTecno: the pig king falls n times by the player's hand (the first time he gets up).
func sp2DownTecno(g *Game, n int) {
	tc := g.objTecnoGuest()
	if tc == nil {
		panic("sp2DownTecno: the skate park has no pig king")
	}
	for i := 0; i < n; i++ {
		g.killGuest(tc, true)
		sp2Rise(g)
	}
}

// CASINO: five different VIPs always, each at its own reachable spot, 0-1 escort each, no VIP zone, g.total does not
// move, never over the ceiling of 70; the chip reads OBJ VIP 0/5.
func TestObjCasinoFiveVIPs(t *testing.T) {
	for s := int64(1); s <= 6; s++ {
		g, total := sp2Party(t, "casino", s)
		if s == 1 { // a zone in every party that has room: still none in the casino medal party
			pf := vipForce
			vipOff, vipForce = false, true
			g.loadLevel(campaignIdx("casino"))
			vipOff, vipForce = true, pf
			total = g.total
			g.mode = ModePlay
			g.objBegin()
		}
		vs := g.objCasVIPs()
		if len(vs) != objCasN {
			t.Fatalf("seed %d: %d VIPs", s, len(vs))
		}
		if g.lvl.vip != nil {
			t.Errorf("seed %d: a VIP zone in the casino medal party", s)
		}
		if g.total != total || g.total > totalCapOne || g.total > g.goalMax() {
			t.Errorf("seed %d: g.total %d -> %d (max %d)", s, total, g.total, g.goalMax())
		}
		if live := g.guestLive(); live > 70 {
			t.Errorf("seed %d: %d guests", s, live)
		}
		l := g.lvl
		l.initNav()
		reach := l.reachFrom(l.NearestFree(l.Def.Start))
		ids, esc := map[string]bool{}, 0
		for i, v := range vs {
			if ids[v.id] || vipByID(v.id) == nil {
				t.Errorf("seed %d: VIP %q repeated or unknown", s, v.id)
			}
			ids[v.id] = true
			if v.gu.out() || v.gu.name != vipByID(v.id).es || !v.gu.keep {
				t.Errorf("seed %d: VIP %s not a live named guest", s, v.id)
			}
			if !objSpotOK(l, reach, v.spot) || dist(v.gu.pos, v.spot) > 1 {
				t.Errorf("seed %d: VIP %s at %v: not reachable / free", s, v.id, v.spot)
			}
			for _, w := range vs[:i] {
				if dist(w.spot, v.spot) < 40 {
					t.Errorf("seed %d: VIPs %s and %s on the same site", s, v.id, w.id)
				}
			}
			if v.esc != nil {
				esc++
				cx, cy := l.cellOf(v.esc.pos)
				if v.esc.vip != vipEscort || l.SolidP(v.esc.pos.X, v.esc.pos.Y) || !reach[cy*l.cw+cx] || dist(v.esc.pos, v.spot) > 40 {
					t.Errorf("seed %d: escort of %s wrong (%v)", s, v.id, v.esc.pos)
				}
			}
		}
		if g.vipStaffN() != esc {
			t.Errorf("seed %d: %d staff, %d escorts", s, g.vipStaffN(), esc)
		}
		if c, _ := g.objChip(); c != "OBJ VIP 0/5 · extra 3/3" {
			t.Errorf("seed %d: chip %q", s, c)
		}
		t.Logf("seed %d: %d escorts, total %d", s, esc, g.total)
	}
}

// The VIPs stay at their site while the party runs (calm: walked back), nobody stuck in a solid; the casino twist and
// the guests still work.
func TestObjCasinoVIPsStay(t *testing.T) {
	// the same party whatever ran before (v1.6.1: it failed only in the full run): the session state and the own dice
	pinSession(t, sp2Game(t), 3)
	pinDice(t, 3)
	g, _ := sp2Party(t, "casino", 3)
	for i := 0; i < 60*20; i++ {
		g.updatePlay(1.0 / 60)
	}
	far := 0
	for _, v := range g.objCasVIPs() {
		if v.gu.out() {
			continue
		}
		if g.lvl.SolidP(v.gu.pos.X, v.gu.pos.Y) && g.lvl.Free(v.gu.pos) {
			t.Errorf("VIP %s inside a solid at %v", v.id, v.gu.pos)
		}
		if dist(v.gu.pos, v.spot) > 60 {
			if v.gu.state == gScared || v.gu.state == gFlee { // running from something (a body, a car...): not wandering off
				t.Logf("VIP %s scared away (state %d) at %v; bodies %d", v.id, v.gu.state, v.gu.pos, len(g.bodies))
				continue
			}
			far++
			t.Logf("VIP %s far: at %v spot %v state %d", v.id, v.gu.pos, v.spot, v.gu.state)
		}
	}
	if far > 1 {
		t.Errorf("%d VIPs away from their site after 20 s", far)
	}
	if g.aliveCount() < 30 {
		t.Errorf("only %d alive after 20 s of a calm party", g.aliveCount())
	}
}

// Counts: each VIP down; escorts, guards and other people's kills never break it; a kill of a player of an ordinary
// guest before the fifth VIP fails at once; after the five it does not matter.
func TestObjCasinoCounts(t *testing.T) {
	g, _ := sp2Party(t, "casino", 2)
	sp2KillVIPs(g, 2)
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ VIP 2/5 · extra 3/3" {
		t.Errorf("chip %q after 2 VIPs", c)
	}
	for _, gd := range g.guards { // the escorts and the guards
		if !gd.dead {
			g.killGuard(gd)
		}
	}
	g.killGuest(sp2Plain(g), false) // somebody else's kill (a killer, an animal)
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ VIP 2/5 · extra 3/3" {
		t.Errorf("chip %q after escorts, guards and another's kill", c)
	}
	sp2KillVIPs(g, 5)
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ OK" || !g.objMet() {
		t.Errorf("chip %q met %v after the five", c, g.objMet())
	}
	g.killGuest(sp2Plain(g), true)
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ OK" || !g.objMet() {
		t.Errorf("chip %q met %v: a guest after the five broke it", c, g.objMet())
	}
	// failed: a guest of the player (a trap: g.credit) before the five
	g2, _ := sp2Party(t, "casino", 5)
	sp2KillVIPs(g2, 4)
	g2.credit = true
	for i := 0; i <= objCasSpare; i++ { // the 4th stray kill breaks it (3 are spared since v1.8.0)
		g2.killGuest(sp2Plain(g2), false)
	}
	g2.credit = false
	g2.objTick()
	if c, _ := g2.objChip(); c != "OBJ FALLADO" || g2.objMet() {
		t.Errorf("chip %q met %v after a guest before the fifth VIP", c, g2.objMet())
	}
	sp2KillVIPs(g2, 5)
	g2.objTick()
	if g2.objMet() {
		t.Error("met after failing")
	}
}

// Killing a VIP here calls the police only when somebody sees it: unseen, no stars, no call; his bonus and card come.
func TestObjCasinoVIPKillUnseen(t *testing.T) {
	g, _ := sp2Party(t, "casino", 4)
	v := g.objCasVIPs()[0]
	for _, gu := range g.guests {
		if gu != v.gu && !gu.out() {
			gu.pos = g.lvl.NearestFree(Vec{v.gu.pos.X, 20})
			if dist(gu.pos, v.gu.pos) < 300 {
				gu.gone = true // out of the way (only this test)
			}
		}
	}
	for _, gd := range g.guards {
		gd.pos = Vec{-500, -500}
	}
	g.cops = nil
	pts := g.points
	g.p.pos = Vec{v.gu.pos.X, v.gu.pos.Y + 10}
	g.killGuest(v.gu, true)
	if g.stars != 0 || g.policeCalled {
		t.Errorf("unseen VIP kill: stars %d, police %v", g.stars, g.policeCalled)
	}
	if g.points-pts < vipByID(v.id).bonus || !vipEliminated[v.id] {
		t.Errorf("no VIP bonus (%d) or card", g.points-pts)
	}
}

// SKATE PARK: the pig king is always there in the medal party (one, a famous guest's place or a plain guest's look),
// g.total does not move; elsewhere (other levels, the random mode, the RETO DE HOY) the visit keeps its own dice.
func TestObjTecnoAlwaysThere(t *testing.T) {
	prev := tcVisitChance
	t.Cleanup(func() { tcVisitChance = prev })
	tcVisitChance = 0 // the dice never says yes: only the medal party brings him
	for s := int64(1); s <= 4; s++ {
		g, total := sp2Party(t, "skate", s)
		n := 0
		for _, gu := range g.guests {
			if !gu.out() && gu.name == tcName {
				n++
			}
		}
		if n != 1 || g.objTecnoGuest() == nil {
			t.Errorf("seed %d: %d pig kings", s, n)
		}
		if g.total != total || g.total > totalCapOne {
			t.Errorf("seed %d: g.total %d -> %d", s, total, g.total)
		}
		if c, _ := g.objChip(); c != "OBJ TECNO 0/2" {
			t.Errorf("seed %d: chip %q", s, c)
		}
	}
	g := sp2Game(t)
	g.loadLevel(campaignIdx("house"))
	if g.objTecnoForced() {
		t.Error("forced in the house party")
	}
	g.loadLevel(campaignIdx("skate"))
	if !g.objTecnoForced() {
		t.Error("not forced in the skate medal party")
	}
	g.stealth = true
	if g.objTecnoForced() || g.objSP2Party(g.lvl.Def, "casino") {
		t.Error("forced in the stealth mode")
	}
	g.stealth = false
	g.levelIdx = campaignN // a random-mode roll
	if g.objTecnoForced() {
		t.Error("forced in the random mode")
	}
	for _, o := range levelObjectives { // the zone and the visit of every other level keep their own dice
		if o.key != "casino" && o.key != "skate" {
			g.levelIdx = campaignIdx(o.key)
			d := levelDefs[g.levelIdx]
			if g.objSP2Party(d, "casino") || g.objSP2Party(d, "skate") {
				t.Errorf("%s: treated as the casino / skate medal party", o.key)
			}
		}
	}
}

// He gets up once: the first fall leaves a body, BAJAS and the kill target do not move, the party cannot end; 3-4 s
// later he stands up alive (body gone, his line); the second fall is for good. Each fall by the player counts for his
// card; the chip goes TECNO 1/2 then OK.
func TestObjTecnoRisesOnce(t *testing.T) {
	g, total := sp2Party(t, "skate", 2)
	tc := g.objTecnoGuest()
	key := albumKeyOf(tcSlug)
	ck := g.progress.CharKills[key]
	alive, bodies := g.aliveCount(), len(g.bodies)
	stars := g.run.killsOf(0)
	g.killGuest(tc, true)
	if !tc.dead || len(g.bodies) != bodies+1 {
		t.Fatal("the first fall left no body")
	}
	if g.aliveCount() != alive || g.total != total || g.run.killsOf(0) != stars {
		t.Errorf("first fall: alive %d->%d total %d->%d kills %d->%d", alive, g.aliveCount(), total, g.total, stars, g.run.killsOf(0))
	}
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ TECNO 1/2" {
		t.Errorf("chip %q after the first fall", c)
	}
	if key != "" && g.progress.CharKills[key] != ck+1 {
		t.Errorf("card kills %d -> %d", ck, g.progress.CharKills[key])
	}
	g.killGuest(tc, true) // a body cannot be killed again
	if g.objCount(objTecnoK) != 1 {
		t.Error("the body counted again")
	}
	t0 := g.time
	sp2Rise(g)
	if tc.dead || g.objSP2().down {
		t.Fatal("he did not get up")
	}
	if up := g.time - t0; up < objTcUpMin-0.15 || up > objTcUpMax+0.15 {
		t.Errorf("got up after %.1f s", up)
	}
	if len(g.bodies) != bodies || tc.icon != tcRiseLine[0] || g.lvl.SolidP(tc.pos.X, tc.pos.Y) {
		t.Errorf("after getting up: bodies %d, line %q, solid %v", len(g.bodies), tc.icon, g.lvl.SolidP(tc.pos.X, tc.pos.Y))
	}
	g.killGuest(tc, true)
	g.objTick()
	if !tc.dead || g.aliveCount() != alive-1 {
		t.Errorf("second fall: dead %v alive %d", tc.dead, g.aliveCount())
	}
	if c, _ := g.objChip(); c != "OBJ OK" || !g.objMet() {
		t.Errorf("chip %q met %v after two falls", c, g.objMet())
	}
	if key != "" && g.progress.CharKills[key] != ck+2 {
		t.Errorf("card kills %d -> %d after two falls", ck, g.progress.CharKills[key])
	}
	for i := 0; i < 100; i++ { // never again
		g.time += 0.1
		g.objTick()
	}
	if !tc.dead {
		t.Error("he got up twice")
	}
}

// The last one alive: his first fall does not end the party (he still counts), the second does.
func TestObjTecnoNoEarlyWin(t *testing.T) {
	g, _ := sp2Party(t, "skate", 3)
	tc := g.objTecnoGuest()
	for _, gu := range g.guests {
		if gu != tc {
			gu.gone = true
		}
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	g.slasher = nil
	if g.aliveCount() != 1 {
		t.Fatalf("alive %d", g.aliveCount())
	}
	g.killGuest(tc, true)
	if g.aliveCount() != 1 || g.mode != ModePlay {
		t.Errorf("first fall of the last one: alive %d, mode %v", g.aliveCount(), g.mode)
	}
}

// Failed: the second fall by somebody else (a killer): red chip at once, no medal.
func TestObjTecnoFailsByOthers(t *testing.T) {
	g, _ := sp2Party(t, "skate", 4)
	tc := g.objTecnoGuest()
	g.killGuest(tc, true)
	sp2Rise(g)
	g.killGuest(tc, false)
	g.objTick()
	if c, _ := g.objChip(); c != "OBJ FALLADO" || g.objMet() {
		t.Errorf("chip %q met %v", c, g.objMet())
	}
}

// Texts: ES and EN, <= 48 bytes, the goal row of the list <= 36 characters; the new lines translated.
func TestObjSP2Texts(t *testing.T) {
	snapshotLang(t)
	for _, k := range []string{"casino", "skate"} {
		o := objectiveFor(k)
		if o == nil {
			t.Fatalf("%s: no objective", k)
		}
		for _, l := range []string{"es", "en"} {
			prev := uiLang
			uiLang = l
			row := objGoalLine(k)
			uiLang = prev
			if n := utf8.RuneCountInString(row); n > 36 {
				t.Errorf("%s %s: %q is %d characters", k, l, row, n)
			}
		}
	}
	for _, s := range []string{tcRiseLine[0], tcRiseLine[1], "¡Tecnoblade se ha levantado!", "¡Cinco VIP juegan esta noche!"} {
		if len(s) > 48 {
			t.Errorf("%q: %d bytes", s, len(s))
		}
	}
	for _, s := range []string{tcRiseLine[0], "¡Tecnoblade se ha levantado!", "¡Cinco VIP juegan esta noche!", "VIP %d/5", "TECNO %d/2", "OBJ %s %d/%d"} {
		if langDataEN[s] == "" {
			t.Errorf("%q: no English", s)
		}
	}
}

// the chip counts the extra kills still allowed (3/3, 2/3... 0/3 in orange) and the English chip reads the same; the
// texts of the objective explain the rule.
func TestObjCasinoChipExtraKills(t *testing.T) {
	snapshotLang(t)
	g, _ := sp2Party(t, "casino", 2)
	g.credit = true
	for left := objCasSpare - 1; left >= 0; left-- {
		g.killGuest(sp2Plain(g), false)
		g.objTick()
		want := fmt.Sprintf("OBJ VIP 0/5 · extra %d/%d", left, objCasSpare)
		if c, _ := g.objChip(); c != want {
			t.Errorf("chip %q, want %q", c, want)
		}
	}
	g.credit = false
	if _, col := g.objChip(); col != rgb(0xff9030) {
		t.Errorf("no extra kills left: orange chip, got %v", col)
	}
	uiLang = "en"
	if c, _ := g.objChip(); c != "OBJ VIP 0/5 · extra 0/3" {
		t.Errorf("EN chip %q", c)
	}
	o := objectiveFor("casino")
	if o.goal[0] != "Mata 5 VIP; máx. 3 extra" || !strings.Contains(o.goal[1], "max. 3") {
		t.Errorf("goal %q / %q", o.goal[0], o.goal[1])
	}
}

// v1.9.0 regression: when the capped party has fewer than five plain guests (visitors, cast and groups are "keep"/led),
// the five VIPs still exist (the "keep" guests of the cast take the place), so the objective is never impossible.
func TestObjCasinoFiveVIPsWithoutPlainGuests(t *testing.T) {
	for s := int64(1); s <= 4; s++ {
		g, _ := sp2Party(t, "casino", s)
		for _, gu := range g.guests { // the worst case: nobody is a plain guest
			if !gu.out() && gu.perf == "" && gu.py == nil && gu.leader == nil && gu.inside == nil {
				gu.keep = true
			}
		}
		g.obj = nil
		g.mode = ModePlay
		g.objBegin()
		if n := len(g.objCasVIPs()); n != objCasN {
			t.Fatalf("seed %d: %d VIPs with no plain guests, want %d", s, n, objCasN)
		}
	}
}

// v1.9.0 regression: the pig king exists even when every guest of the capped party is "keep" (no plain guest left).
func TestObjPigKingWithoutPlainGuests(t *testing.T) {
	for s := int64(1); s <= 4; s++ {
		g, _ := sp2Party(t, "skate", s)
		for _, gu := range g.guests { // everybody is "keep"; the old king is just a named guest (no tcName) again
			if gu.name == tcName {
				gu.name = "x"
			}
			if !gu.out() && gu.perf == "" && gu.py == nil && gu.leader == nil && gu.inside == nil {
				gu.keep = true
			}
		}
		g.obj = nil
		g.mode = ModePlay
		g.objBegin()
		if g.objTecnoGuest() == nil {
			t.Fatalf("seed %d: no pig king with no plain guests", s)
		}
	}
}
