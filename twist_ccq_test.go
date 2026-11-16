package main

import (
	"math"
	"testing"
)

// Tests of the twists 61 (casino), 62 (cheer: stadium and circuit) and 64 (queue: fair and skate park).

// ccqLoad: the shared game (fbGame restores the twist globals) with party icon forced to twist id.
func ccqLoad(t *testing.T, icon, id string) *Game {
	t.Helper()
	g := fbGame(t)
	fbLoad(t, g, campaignIdxT(t, icon), id)
	if g.twistID() != id {
		t.Fatalf("%s: forced %q, running %q", icon, id, g.twistID())
	}
	return g
}

// each twist only in its own parties; never on the island; "sometimes"
func TestTwistCCQOnlyInTheirLevels(t *testing.T) {
	_ = layerGame(t, false)
	want := map[string]string{"casino": "casino", "stadium": "cheer", "circuit": "cheer", "funfair": "queue", "skate": "queue"}
	for i, e := range campaignLevels {
		got := ""
		if td := twistFor(levelDefs[i]); td != nil {
			got = td.id
		}
		mine := got == "casino" || got == "cheer" || got == "queue"
		if (want[e.icon] != "" || mine) && got != want[e.icon] {
			t.Errorf("party %d (%s): twist %q, want %q", i+1, e.icon, got, want[e.icon])
		}
	}
	if twistFor(jurassicLevel()) != nil {
		t.Error("the island has a twist")
	}
	for _, c := range []float64{casChance, ccrChance, qChance} {
		if c <= 0.3 || c >= 0.9 {
			t.Errorf("chance %.2f: it must come sometimes", c)
		}
	}
	g := fbGame(t)
	for _, id := range []string{"casino", "cheer", "queue"} {
		fbLoad(t, g, 0, id) // the house party: none of them
		if g.twistID() != "" {
			t.Errorf("-twist %s runs %q in the house party", id, g.twistID())
		}
	}
	fbLoad(t, g, campaignIdxT(t, "stadium"), "queue")
	if g.twistID() == "queue" {
		t.Error("the queue runs in the stadium")
	}
}

// casPlay: puts gu at a free machine place, playing for 10 s already.
func casPlay(t *testing.T, g *Game, gu *Guest) {
	t.Helper()
	b := g.machBookOf()
	for _, s := range b.spots {
		if s.by == nil {
			gu.pos, gu.dir, gu.path = s.at, s.face, nil
			gu.state, gu.timer, gu.icon, gu.iconT = gLounge, 30, "", 0
			s.by = gu
			b.who[gu] = &machSit{s: s, t0: g.time - 12, at: g.time - 10}
			return
		}
	}
	t.Fatal("no free place to play in the casino")
}

func ccqFree(g *Game, skip ...*Guest) *Guest {
	for _, gu := range g.guests {
		ok := !gu.out() && gu.perf == "" && gu.quirk == "" && !gu.armed && g.machPlaying(gu) == nil
		for _, s := range skip {
			ok = ok && gu != s
		}
		if ok {
			return gu
		}
	}
	return nil
}

// CASINO: a player wins (cheers under the coins, the curious come to look, then he dances and goes to the bar) and
// another one loses (head down, then walks away); nobody added, g.total untouched, nobody held at the end
func TestTwistCasinoWinnerAndLoser(t *testing.T) {
	g := ccqLoad(t, "casino", "casino")
	c := g.twistNow().(*twistCasino)
	total, guests := g.total, len(g.guests)
	w := ccqFree(g)
	casPlay(t, g, w)
	l := ccqFree(g, w)
	casPlay(t, g, l)
	// a calm guest near them, to come and look
	lk := ccqFree(g, w, l)
	lk.pos = g.lvl.NearestFree(Vec{w.pos.X + 30, w.pos.Y + 20})
	lk.state, lk.timer, lk.path, lk.icon, lk.iconT, lk.partner = gIdle, 1, nil, "", 0, nil
	fbRun(g, casDemoAt+0.1)
	if c.wins != 1 || c.losses != 1 || len(c.hands) != 2 {
		t.Fatalf("the demo gives a win and a loss at %.1f s: wins %d losses %d hands %d", casDemoAt, c.wins, c.losses, len(c.hands))
	}
	if c.hands[0].win == c.hands[1].win {
		t.Fatal("two equal results")
	}
	if !c.hands[0].win {
		w, l = l, w
	}
	if w.state != gFun || w.fun != 18 || w.dAnim != AnimCheer || w.icon != casWinLine {
		t.Errorf("the winner: state %d fun %d anim %d icon %q", w.state, w.fun, w.dAnim, w.icon)
	}
	if l.state != gFun || l.dAnim != AnimTired || l.icon != casLoseLine {
		t.Errorf("the loser: state %d anim %d icon %q", l.state, l.dAnim, l.icon)
	}
	if g.mach.who[w] != nil || g.mach.who[l] != nil {
		t.Error("they still hold their machines")
	}
	if !c.on() {
		t.Error("the show is not on")
	}
	if c.lookers == 0 {
		t.Error("nobody came to look at the winner")
	}
	fbRun(g, casShow)
	if w.state != gDance {
		t.Errorf("after the show the winner should dance, state %d", w.state)
	}
	fbRun(g, casSad+casWild+1)
	if l.state == gFun && l.fun == 18 {
		t.Error("the loser is still held head down")
	}
	if w.state == gDance && w.timer > 1000 {
		t.Error("the winner dances for ever")
	}
	if len(c.hands) != 0 || len(c.looks) != 0 {
		t.Errorf("the twist still holds %d hands, %d lookers", len(c.hands), len(c.looks))
	}
	if g.total != total || len(g.guests) != guests {
		t.Errorf("total %d->%d guests %d->%d", total, g.total, guests, len(g.guests))
	}
}

// ESTADIO: a goal: the scoreboard changes, the free guests celebrate facing the goal, their sight is cut to 40 %
// (a stealth window) and comes back afterwards; never during the stadium wave, and the wave waits for it
func TestTwistCheerGoalStealthWindow(t *testing.T) {
	g := ccqLoad(t, "stadium", "cheer")
	c := g.twistNow().(*twistCheer)
	total, guests := g.total, len(g.guests)
	// the wave is running: the goal waits
	ola := &partyAct{ev: &partyEvent{ID: "ola"}}
	g.pev.act = append(g.pev.act, ola)
	fbRun(g, ccrDemoAt+0.5)
	if c.done != 0 || c.start >= 0 {
		t.Fatal("a goal during the stadium wave")
	}
	g.pev.act = g.pev.act[:len(g.pev.act)-1]
	fbRun(g, 3.1)
	if c.done != 1 || c.score[0]+c.score[1] != 1 {
		t.Fatalf("no goal after the wave: done %d score %v", c.done, c.score)
	}
	fbRun(g, ccrBall+0.1)
	if c.fansN < 10 || !c.euphoric(g) {
		t.Fatalf("only %d fans celebrate", c.fansN)
	}
	if !g.twistCrowdBusy() || waveStart(g, &partyAct{}) {
		t.Error("the wave may start during the euphoria")
	}
	f := c.fans[0].m.gu
	if f.state != gFun || f.dAnim != AnimCheer || f.dir != faceTo(f.pos, c.target) {
		t.Errorf("a fan: state %d anim %d dir %v", f.state, f.dAnim, f.dir)
	}
	// the stealth window: 40 % of the sight for the fans only
	if got := g.twistSightAt(f.pos, guestRange); math.Abs(got-guestRange*ccrSightK) > 1e-9 {
		t.Errorf("a fan sees %.1f, want %.1f", got, guestRange*ccrSightK)
	}
	if got := g.twistSightAt(Vec{-50, -50}, copRange); got != copRange {
		t.Errorf("somebody else sees %.1f, want %.1f", got, copRange)
	}
	from, to, dir, ok := fbSightPair(g, 80)
	if !ok {
		t.Fatal("no clear line of 80 px")
	}
	g.visK, g.blk = 1, blackoutState{}
	save := f.pos
	f.pos = from
	if g.sees(from, dir, to, guestRange, guestDot) {
		t.Error("a celebrating fan sees 80 px")
	}
	f.pos = save
	fbRun(g, ccrShow)
	if c.start >= 0 || len(c.fans) != 0 {
		t.Fatal("the euphoria did not end")
	}
	if f.state == gFun && f.fun == 18 && f.timer > 3 {
		t.Error("a fan is still held")
	}
	if got := g.twistSightAt(f.pos, guestRange); got != guestRange {
		t.Errorf("after the euphoria a fan sees %.1f, want %.1f", got, guestRange)
	}
	if !g.sees(from, dir, to, guestRange, guestDot) {
		t.Error("after the euphoria the sight did not come back")
	}
	if g.total != total || len(g.guests) != guests {
		t.Errorf("total %d->%d guests %d->%d", total, g.total, guests, len(g.guests))
	}
	// at most ccrMax a party
	fbRun(g, ccrGapMax*2+ccrShow*3)
	if c.done > ccrMax || c.done < 1 {
		t.Errorf("%d goals in a party, want 1..%d", c.done, ccrMax)
	}
}

// CIRCUITO: the fastest race car crossing the finish line sets it off (flash where it is)
func TestTwistCheerCircuitFinishLine(t *testing.T) {
	g := ccqLoad(t, "circuit", "cheer")
	c := g.twistNow().(*twistCheer)
	prev := g.ovalCars
	t.Cleanup(func() { g.ovalCars = prev })
	g.ovalCars = []*ovalCar{{lane: 2, col: 1, sp: ovalLaneSpeed[2], s: 1}} // somewhere harmless: crosses nothing yet
	fbRun(g, ccrDemoAt+0.2)
	if c.done != 0 {
		t.Fatal("it went off with no car")
	}
	car := &ovalCar{lane: 2, col: 1, sp: ovalLaneSpeed[2], s: ccrFinishX - ovX0 - 8}
	g.ovalCars = []*ovalCar{car}
	car.place()
	fbRun(g, 1.0/60)
	car.s += 16 // (fbRun does not move the cars)
	car.place()
	fbRun(g, 1.0/60)
	if c.done != 1 || c.flash.Y > ovCY || c.fansN == 0 {
		t.Fatalf("the race car crossed the line: done %d flash %v fans %d", c.done, c.flash, c.fansN)
	}
	fbRun(g, ccrShow+0.1)
	if c.start >= 0 || len(c.fans) != 0 {
		t.Error("the euphoria did not end")
	}
	// with no race car it is called anyway after ccrCarWait
	g.ovalCars = []*ovalCar{{lane: 2, col: 1, sp: ovalLaneSpeed[2], s: 1}}
	c2 := &twistCheer{rng: c.rng, kind: "race", start: -1, armed: -1, prevX: map[*ovalCar]float64{}, at: g.time}
	twistCur.im = c2
	fbRun(g, ccrCarWait+0.2)
	if c2.done != 1 {
		t.Error("with no car the flag never came")
	}
}

// qArrive: the walkers of the line are at their slots (the guests do not move in these tests).
func qArrive(l *qLine) {
	for _, m := range l.mems {
		if m.m.gu.state == gGoto {
			gu := m.m.gu
			gu.pos, gu.path, gu.state, gu.timer, gu.moving = m.m.pt, nil, gIdle, 9999, false
		}
	}
}

// PARQUE DE ATRACCIONES and SKATE PARK: a queue forms at a ride (out of the bowls), moves one at a time, nobody waits
// more than the limit, a guest in it only sees qPanicR, the police breaks it, and it ends letting everybody go
func TestTwistQueueFormsMovesAndEnds(t *testing.T) {
	for _, icon := range []string{"funfair", "skate"} {
		g := ccqLoad(t, icon, "queue")
		q := g.twistNow().(*twistQueue)
		total, guests := g.total, len(g.guests)
		fbRun(g, qDemoAt+0.1)
		l := q.cur
		if l == nil || len(l.mems) < 3 {
			t.Fatalf("%s: no queue formed", icon)
		}
		ride := false
		for _, n := range qRides[q.kind] {
			ride = ride || l.prop.Name == n
		}
		if !ride {
			t.Errorf("%s: a queue at %q", icon, l.prop.Name)
		}
		for i := 0; i < l.n; i++ {
			if p := l.slot(i); !g.qSlotOK(p) || g.lvl.InBowl(p) {
				t.Errorf("%s: slot %d %v is not free", icon, i, p)
			}
		}
		qArrive(l)
		fbRun(g, 0.1)
		m0 := l.mems[0].m.gu
		if got := g.twistSightAt(m0.pos, guestRange); got != qPanicR {
			t.Errorf("%s: a guest in the line sees %.0f, want %.0f", icon, got, qPanicR)
		}
		for _, m := range l.mems {
			if !(m.m.gu.state == gIdle && m.m.gu.timer > 1000) {
				t.Errorf("%s: a guest in the line is not held (state %d)", icon, m.m.gu.state)
			}
		}
		maxWait := 0.0
		for i := 0; i < int(qSession*60)+60 && q.cur != nil; i++ {
			g.time += 1.0 / 60
			g.twistTick(1.0 / 60)
			if q.cur != nil {
				qArrive(q.cur)
				for _, m := range q.cur.mems {
					maxWait = math.Max(maxWait, g.time-m.joined)
				}
			}
		}
		if q.cur != nil {
			t.Fatalf("%s: the queue never ended", icon)
		}
		if q.served < 2 {
			t.Errorf("%s: only %d got their turn", icon, q.served)
		}
		if maxWait > qWaitMax+6+0.5 {
			t.Errorf("%s: somebody waited %.1f s", icon, maxWait)
		}
		if got := g.twistSightAt(m0.pos, guestRange); got != guestRange {
			t.Errorf("%s: after the queue the sight is %.0f", icon, got)
		}
		// the police breaks the next one
		g.time = q.nextAt
		fbRun(g, 0.05)
		if q.cur == nil {
			t.Fatalf("%s: the second queue did not form", icon)
		}
		held := append([]*qMem(nil), q.cur.mems...)
		prevCops := g.cops
		g.cops = append(g.cops, &Cop{pos: q.cur.gate})
		fbRun(g, 0.05)
		g.cops = prevCops
		if q.cur != nil || q.broken != 1 {
			t.Errorf("%s: the police did not break the queue", icon)
		}
		for _, m := range held {
			if gu := m.m.gu; gu.state == gIdle && gu.timer > 1000 {
				t.Errorf("%s: a guest is left held after the police", icon)
			}
		}
		if g.total != total || len(g.guests) != guests {
			t.Errorf("%s: total %d->%d guests %d->%d", icon, total, g.total, guests, len(g.guests))
		}
	}
}

// the three run for real in their party (the whole game for 40 s): they show and nothing breaks
func TestTwistCCQRunInTheGame(t *testing.T) {
	prevMach := *machNowF
	t.Cleanup(func() { *machNowF = prevMach })
	*machNowF = true
	for _, c := range []struct{ icon, id string }{{"casino", "casino"}, {"stadium", "cheer"}, {"circuit", "cheer"}, {"funfair", "queue"}, {"skate", "queue"}} {
		g := ccqLoad(t, c.icon, c.id)
		g.mode = ModePlay
		total := g.total
		seen := false
		for i := 0; i < 40*60; i++ {
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				g.mode = ModePlay
			}
			if g.twistNow() != nil && g.twistNow().on() {
				seen = true
			}
		}
		if !seen {
			t.Errorf("%s: the twist %s never showed in 40 s", c.icon, c.id)
		}
		_ = total // (the arrivals of the party add people on their own here: g.total is checked by the twist-only tests)
	}
}

// the lines: Spanish and English, at most 48 bytes
func TestTwistCCQTexts(t *testing.T) {
	var all []string
	all = append(all, casWinLine, casLoseLine, ccrGoalMsg, ccrGoalMsg2, ccrRaceMsg, qBreakMsg)
	for _, l := range [][]string{casWildL, casLookL, casLoseL2, ccrGoalL, ccrRaceL, qTurnL, qBoredL, qJoinL} {
		all = append(all, l...)
	}
	for _, s := range all {
		en, ok := langDataEN[s]
		if !ok || en == "" || en == s {
			t.Errorf("%q has no English", s)
		}
		if len(s) > 48 || len(en) > 48 {
			t.Errorf("too long: %q (%d) / %q (%d)", s, len(s), en, len(en))
		}
	}
}
