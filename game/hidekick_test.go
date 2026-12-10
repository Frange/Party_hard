package game

import (
	"fmt"
	"testing"
)

// hkScene: a quiet party in play, the player next to a portable toilet and one idle guest a few steps away.
func hkScene(t *testing.T, guests bool) (*Game, *Prop, *Guest) {
	t.Helper()
	pinDice(t, 7)
	g := playGame(t, 0, 7)
	hk = hkState{}
	g.cops, g.guards, g.amb, g.ambT = nil, nil, nil, 1e9
	g.policeCalled, g.wanted = false, 0
	g.murderT, g.slasherT, g.slot2.t, g.eventT, g.arrivalT, g.cheerT, g.streakT = 1e9, 1e9, 1e9, 1e9, 1e9, 1e9, 1e9
	st := g.lvl.Def.Start
	g.p.pos = st
	pr := &Prop{Name: "portapotty", K: propKinds["portapotty"], X: st.X + 6, Y: st.Y}
	pr.Foot = Rect{pr.X - 13, pr.Y, 26, 4}
	g.lvl.Props = append(g.lvl.Props, pr)
	var gu *Guest
	if guests {
		// The quirk of a guest (the famous ones with a routine of their own: quirkOf) is only set on his first update
		// (game.go updateGuest, quirkInit), and hkPickGuest never sends a guest with a quirk. Right after loadLevel every
		// quirk is still "": the scene took whoever came first, and when that was one of them (Meathook, the skeletons, the
		// moonwalker...: it depends on who the party drew, and that on the parties loaded before) nobody could ever come
		// and the tests failed with "no kick" only in a long run. The quirks are set here as the game does, before choosing.
		for _, o := range g.guests {
			if !o.quirkInit {
				o.quirkInit = true
				if o.cs != nil && o.cs.Spec != nil {
					o.quirk = quirkOf(o.cs.Spec.Name)
				}
			}
		}
		for _, o := range g.guests {
			if gu == nil && !o.out() && o.perf == "" && o.leader == nil && o.partner == nil && o.py == nil && o.quirk == "" {
				gu = o
			}
		}
		if gu == nil {
			t.Fatal("no guest in the party")
		}
		for _, o := range g.guests {
			if o != gu {
				o.state, o.timer = gIdle, 9999 // held: the others are not candidates and stay put
				o.path = nil
			}
		}
		gu.pos = g.lvl.NearestFree(Vec{st.X + 70, st.Y + 30})
		gu.state, gu.timer, gu.path, gu.need = gIdle, 3, nil, 0
	}
	return g, pr, gu
}

// hkWhy: what the scene looks like when the guest did not do his part (a test that fails only in a long run says why).
func hkWhy(g *Game, gu *Guest) string {
	states := ""
	for _, c := range g.cops {
		states += fmt.Sprint(c.state, " ")
	}
	free := 0
	for _, o := range g.guests {
		if !o.out() && o.timer <= 1000 {
			free++
		}
	}
	ran := ""
	for id := range g.pev.ran {
		ran += id + " "
	}
	door, path, near := Vec{}, -1, ""
	if pr := hkPotty(g.p); pr != nil {
		door = Vec{pr.X, pr.Y + 10}
		path = len(g.lvl.PathG(gu.pos, door))
		for _, o := range g.lvl.Props {
			if o != pr && dist(Vec{o.X, o.Y}, door) < 90 {
				near += fmt.Sprintf("%s@%.0f,%.0f ", o.Name, o.X, o.Y)
			}
		}
	}
	extra := fmt.Sprintf(" | perf %q py %v leader %v partner %v quirk %q bitten %.1f | door %.0f,%.0f dist %.0f path %d free(door) %v free(guest) %v | players %d charSc %.2f ice %v tablesOff %v | props near the door: %s",
		gu.perf, gu.py != nil, gu.leader != nil, gu.partner != nil, gu.quirk, gu.bitten, door.X, door.Y, dist(gu.pos, door), path, g.lvl.Free(door), g.lvl.Free(gu.pos),
		len(g.players()), g.charSc, iceLevel != nil, tablesOff, near)
	return extra + fmt.Sprintf(" || time %.1f | hk phase %d hid %.1f thr %.1f cool %.1f retry %.1f | player hidden %v potty %v | guest state %d timer %.1f out %v dead %v pos %.0f,%.0f queue %v inside %v poison %.1f drunk %d icon %q | free guests %d | police %v wanted %.1f called %v cops [%s] bodies %d | storm %v | events [%s] | off %v",
		g.time, hk.phase, hk.hid[0], hk.thr[0], hk.cool, hk.retry, g.p.hidden, hkPotty(g.p) != nil, gu.state, gu.timer, gu.out(), gu.dead, gu.pos.X, gu.pos.Y,
		gu.queue != nil, gu.inside != nil, gu.poison, gu.drunk, gu.icon, free, g.hkPolice(), g.wanted, g.policeCalled, states, len(g.bodies), g.wth.started, ran, g.hkOff())
}

// hkHold: keeps the guest from wandering off before the thing starts.
func hkHold(g *Game, gu *Guest) {
	if hk.phase == 0 && gu.state == gIdle {
		gu.timer = 3
	}
}

func TestHideKickThresholdKnocksAndThrowsOut(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	g.hideEnter(g.p, pr)
	hid := 0.0
	knocked := false
	var knockT float64
	for i := 0; i < 60*80 && hk.kicks == 0; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
		if hk.gu != nil { // the nearest free guest comes, not necessarily the one the scene placed (another one may have been freed meanwhile)
			gu = hk.gu
		}
		if hk.phase == 2 && !knocked {
			knocked, knockT = true, g.time
			if !g.p.hidden {
				t.Fatal("the player must still be inside while the guest knocks")
			}
			if gu.icon != "¡TOC, TOC! ¡Abre!" && gu.icon != "WC!" && gu.icon == "" {
				t.Fatalf("no knock bubble: %q", gu.icon)
			}
		}
		if hk.phase == 0 && !knocked && g.p.hidden {
			hid += 1.0 / 60
		}
	}
	if hk.kicks != 1 || !knocked {
		t.Fatalf("the player was never pulled out (kicks %d, knocked %v, phase %d, guest state %d, hid %.1f)", hk.kicks, knocked, hk.phase, gu.state, hk.hid[0])
	}
	if g.p.hidden {
		t.Fatal("still hidden after the guest pulled him out")
	}
	if d := g.time - knockT; d < hkKnockMin-0.1 || d > hkKnockMax+0.2 {
		t.Errorf("knocked for %.2f s, want %.1f-%.1f", d, hkKnockMin, hkKnockMax)
	}
	if hid < hkMinHide-3 { // the time before the guest arrived is hid minus the walk
		t.Errorf("pulled out after only %.1f s hidden", hid)
	}
	if !g.hkDazed(g.p) || g.hkLocked(pr) == false {
		t.Error("dazed and the toilet must be taken for a moment")
	}
	if g.p.dead || g.stars != 0 || g.p.stunT > 0 || g.p.knockT > 0 {
		t.Error("no damage, no stars, no stun")
	}
	// the guest goes in and uses it the normal way, and comes out
	if !runPlay(g, 3, func() bool { return gu.inside == pr && gu.state == gToilet }) {
		t.Fatalf("the guest did not go in (state %d, queue %v)", gu.state, gu.queue != nil)
	}
	if !runPlay(g, 12, func() bool { return gu.inside == nil && gu.state != gToilet }) {
		t.Fatal("the guest never came out")
	}
	if g.hkDazed(g.p) {
		t.Error("the daze must be over by now")
	}
}

func TestHideKickDazeStopsSprintButNotDamage(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	g.hideEnter(g.p, pr)
	for i := 0; i < 60*80 && hk.kicks == 0; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
	}
	if hk.kicks != 1 {
		t.Fatal("no kick: " + hkWhy(g, gu))
	}
	if !g.hkDazed(g.p) {
		t.Fatal("not dazed")
	}
	runPlay(g, hkDaze+0.2, func() bool { return false })
	if g.hkDazed(g.p) {
		t.Error("daze lasts too long")
	}
}

func TestHideKickInteractLockedForAMoment(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	g.hideEnter(g.p, pr)
	for i := 0; i < 60*80 && hk.kicks == 0; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
	}
	if hk.kicks != 1 {
		t.Fatal("no kick: " + hkWhy(g, gu))
	}
	g.p.pos = Vec{pr.X, pr.Y + pr.Foot.H + 6}
	g.p.cooldown = 0
	g.interact()
	if g.p.hidden {
		t.Fatal("he could jump straight back into the toilet the guest took")
	}
	g.time += hkBusy + 0.1
	if g.hkLocked(pr) {
		t.Fatal("the lock never ends")
	}
}

func TestHideKickCancelledWhenHeLeavesFirst(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	g.hideEnter(g.p, pr)
	if !func() bool {
		for i := 0; i < 60*80; i++ {
			hkHold(g, gu)
			g.updatePlay(1.0 / 60)
			if hk.phase == 2 {
				return true
			}
		}
		return false
	}() {
		t.Fatal("the guest never knocked: " + hkWhy(g, gu))
	}
	g.hideLeave(g.p) // he comes out before the door opens
	runPlay(g, 3, func() bool { return false })
	if hk.kicks != 0 {
		t.Fatal("pulled out although he had already left")
	}
	if hk.phase != 0 {
		t.Fatal("the knock went on with nobody inside")
	}
	if g.hkDazed(g.p) {
		t.Error("dazed for nothing")
	}
}

func TestHideKickNeverWhilePoliceChase(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	st := g.lvl.Def.Start
	c := &Cop{pos: Vec{st.X - 90, st.Y}, dir: DirRight, state: cChase, maxChase: 99, onSceneT: 1, lastSeen: st}
	g.cops = append(g.cops, c)
	g.policeCalled = true
	g.hideEnter(g.p, pr)
	for i := 0; i < 60*90; i++ { // only the rule is run (the officer's own AI would end this made-up chase)
		c.state, c.pos, g.wanted = cChase, Vec{st.X - 90, st.Y}, 20
		g.time += 1.0 / 60
		g.hkUpdate(1.0 / 60)
		if hk.phase != 0 || hk.kicks != 0 {
			t.Fatalf("a guest came while the police chase (phase %d kicks %d, t=%.1f)", hk.phase, hk.kicks, g.time)
		}
	}
	if hk.hid[0] < hkMaxHide {
		t.Fatalf("the player was not hidden long enough to test it (%.1f s)", hk.hid[0])
	}
	g.wanted, c.state = 0, cSweep
	// police on the level but nobody chasing: it does happen
	g.cops = []*Cop{c}
	g.hideLeave(g.p)
	g.hideEnter(g.p, pr)
	ok := false
	for i := 0; i < 60*90 && !ok; i++ {
		c.state = cSweep
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
		ok = hk.kicks == 1
	}
	if !ok {
		t.Fatal("with police in the level but no chase the guest must still come: " + hkWhy(g, gu))
	}
}

func TestHideKickCooldownNoLoop(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	g.hideEnter(g.p, pr)
	for i := 0; i < 60*80 && hk.kicks == 0; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
	}
	if hk.kicks != 1 {
		t.Fatal("no kick: " + hkWhy(g, gu))
	}
	t0 := g.time
	runPlay(g, hkBusy+0.5, func() bool { return false })
	if hkPotty(g.p) != nil {
		t.Fatal("he is still inside")
	}
	// the guest is out again: he goes in once more as soon as he is allowed and stays hidden
	runPlay(g, 14, func() bool { return gu.inside == nil && gu.state != gToilet })
	g.p.pos = Vec{pr.X, pr.Y + pr.Foot.H + 6}
	g.p.cooldown = 0
	g.hideEnter(g.p, pr)
	for g.time < t0+hkCool-1 {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
		if hk.kicks > 1 || hk.phase != 0 {
			t.Fatalf("a second knock %.1f s after the first (cooldown %.0f s)", g.time-t0, hkCool)
		}
		hk.hid[0] = 999 // as if he had hidden for ages: only the cooldown holds it back
	}
}

func TestHideKickNeedsAGuest(t *testing.T) {
	g, pr, _ := hkScene(t, false)
	for _, o := range g.guests {
		o.dead = true
	}
	g.hideEnter(g.p, pr)
	runPlay(g, 90, func() bool { return hk.phase != 0 })
	if hk.phase != 0 || hk.kicks != 0 || !g.p.hidden {
		t.Fatal("it happened with nobody at the party")
	}
}

func TestHideKickOnlyWhereGuestsGo(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	pr.Name, pr.K = "closet", propKinds["closet"]
	g.hideEnter(g.p, pr)
	for i := 0; i < 60*90; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
	}
	if hk.phase != 0 || hk.kicks != 0 || !g.p.hidden {
		t.Fatal("a guest pulled him out of a closet")
	}
}

func TestHideKickNotInStealthIslandOrEditor(t *testing.T) {
	for _, mode := range []string{"stealth", "island", "editor"} {
		g, pr, gu := hkScene(t, true)
		switch mode {
		case "stealth":
			g.stealth = true
			t.Cleanup(func() { g.stealth = false })
		case "island":
			old := g.levelIdx
			g.levelIdx = specialJurassic
			t.Cleanup(func() { g.levelIdx = old })
		case "editor":
			g.fromEditor = true
			t.Cleanup(func() { g.fromEditor = false })
		}
		g.hideEnter(g.p, pr)
		for i := 0; i < 60*70; i++ {
			hkHold(g, gu)
			g.updatePlay(1.0 / 60)
		}
		if hk.phase != 0 || hk.kicks != 0 {
			t.Errorf("%s: a guest came for the hidden player", mode)
		}
	}
}

func TestHideKickTwoPlayersWorksForTheOneHiding(t *testing.T) {
	g, pr, gu := hkScene(t, true)
	st := g.lvl.Def.Start
	g.p2 = &Player{pos: g.lvl.NearestFree(Vec{st.X + 20, st.Y + 40}), dir: DirUp, cs: g.p.cs, idx: 1, stamina: g.perkStamina}
	t.Cleanup(func() { g.p2 = nil })
	g.p.pos = g.lvl.NearestFree(Vec{st.X - 60, st.Y})
	g.hideEnter(g.p2, pr)
	for i := 0; i < 60*80 && hk.kicks == 0; i++ {
		hkHold(g, gu)
		g.updatePlay(1.0 / 60)
	}
	if hk.kicks != 1 || g.p2.hidden {
		t.Fatalf("player 2 was not pulled out (kicks %d, hidden %v)", hk.kicks, g.p2.hidden)
	}
	if g.p.hidden || !g.hkDazed(g.p2) || g.hkDazed(g.p) {
		t.Error("only the one who hid is thrown out and dazed")
	}
}
