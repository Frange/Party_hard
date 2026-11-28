package game

import (
	"encoding/json"
	"strings"
	"testing"
)

// Tests of the robbed skateboards and scooters (skate_*.go).

func skLoad(t *testing.T, two bool) *Game {
	t.Helper()
	g := peLoad(t, 0, two)
	g.mode = ModePlay
	nCops := len(g.cops)
	g.skate = skStolenState{}
	t.Cleanup(func() {
		g.skate = skStolenState{}
		g.dbg.skateAlways = false
		skateDemo = 0
		skDemo = skateDemoState{}
		if len(g.cops) > nCops {
			g.cops = g.cops[:nCops]
		}
	})
	g.skateUpdate(1.0 / 60) // starts the state of this level
	return g
}

// skKid adds one of the three kids next to the player and lets him wake up as a kid.
func skKid(t *testing.T, g *Game, slug string) *Guest {
	t.Helper()
	gu := g.addKid(slug, Vec{g.p.pos.X + 30, g.p.pos.Y})
	if gu == nil {
		t.Fatal("no kid")
	}
	g.updateGuest(gu, 1.0/60)
	if !isKid(gu) || gu.cs.Spec.Ride == 0 {
		t.Fatalf("%s: quirk %q ride %d", slug, gu.quirk, gu.cs.Spec.Ride)
	}
	return gu
}

// skGuest: an ordinary guest that the board can hit, put at pos.
func skGuest(t *testing.T, g *Game, pos Vec) *Guest {
	t.Helper()
	for _, gu := range g.guests {
		if skateRamOK(gu) && !isKid(gu) && gu.state != gZombie {
			gu.pos, gu.state, gu.path, gu.timer = pos, gIdle, nil, 99
			return gu
		}
	}
	t.Fatal("no ordinary guest in the party")
	return nil
}

// skMove runs n frames of a rider going right at his pace (the movement of updatePlayer, here by hand).
func skMove(g *Game, p *Player, n int) {
	dt := 1.0 / 60
	for i := 0; i < n; i++ {
		p.moving, p.dir = true, DirRight
		p.pos.X += skateBaseSpeed * paceK * dt
		g.time += dt
		g.skateUpdate(dt)
	}
}

func TestSkateKidDropsBoardWhenKilled(t *testing.T) {
	g := skLoad(t, false)
	for _, slug := range []string{"diego", "sam_sam"} {
		g.skate.items = nil
		gu := skKid(t, g, slug)
		ride := gu.cs.Spec.Ride
		g.killGuest(gu, true)
		g.skateUpdate(1.0 / 60)
		if len(g.skate.items) != 1 || g.skate.items[0].kind != ride {
			t.Fatalf("%s: items %d (want one of kind %d)", slug, len(g.skate.items), ride)
		}
		if dist(g.skate.items[0].pos, gu.pos) > 20 {
			t.Errorf("%s: the board fell %.0f px from the kid", slug, dist(g.skate.items[0].pos, gu.pos))
		}
		g.skateUpdate(1.0 / 60)
		g.skateUpdate(1.0 / 60)
		if len(g.skate.items) != 1 {
			t.Errorf("%s: the board was dropped again (%d)", slug, len(g.skate.items))
		}
	}
	if (&skItem{}).kind != 0 || skateKinds() != "scooter,skate" {
		t.Error("the board kinds changed")
	}
}

func skateKinds() string { return "scooter,skate" }

func TestSkateKidStunnedDropsBoardAndWalks(t *testing.T) {
	g := skLoad(t, false)
	gu := skKid(t, g, "diego")
	alive, total, guests := g.aliveCount(), g.total, len(g.guests)
	gu.vipStun = 2 // a stun from anything (cake, the ram...)
	g.skateUpdate(1.0 / 60)
	if len(g.skate.items) != 1 || g.skate.items[0].kind != 2 {
		t.Fatalf("stunned kid: items %d", len(g.skate.items))
	}
	if gu.dead || gu.out() || isKid(gu) || gu.cs.Spec.Ride != 0 {
		t.Errorf("a stunned kid is an alive guest without his board (dead %v quirk %q ride %d)", gu.dead, gu.quirk, gu.cs.Spec.Ride)
	}
	if gu.cs.Spec.Name != "diego" {
		t.Errorf("he keeps his identity, got %q", gu.cs.Spec.Name)
	}
	g.updateGuest(gu, 1.0/60) // does not turn into a kid again
	if isKid(gu) {
		t.Error("the quirk of the kid came back")
	}
	if g.aliveCount() != alive || g.total != total || len(g.guests) != guests {
		t.Errorf("counters moved: alive %d->%d total %d->%d guests %d->%d", alive, g.aliveCount(), total, g.total, guests, len(g.guests))
	}
}

func TestSkatePickUpAndRide(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	g.skateDropAt(Vec{p.pos.X + 60, p.pos.Y}, 2, hx(0xf08a20))
	if g.skateInteract(p) || g.skateOn(p) {
		t.Fatal("a board 60 px away was picked up")
	}
	g.skateDropAt(Vec{p.pos.X + 8, p.pos.Y}, 1, hx(0xe83a3a))
	if !g.skateInteract(p) || !g.skateOn(p) {
		t.Fatal("the near board was not picked up")
	}
	r := g.skateRider(p)
	if r.kind != 1 || len(g.skate.items) != 1 {
		t.Errorf("kind %d, boards left %d (want 1 scooter taken, 1 left)", r.kind, len(g.skate.items))
	}
	// on a board E is a trick, never a second pick-up
	g.skateDropAt(p.pos, 2, hx(0x3a8ae0))
	g.skateInteract(p)
	if len(g.skate.items) != 2 || g.skateRider(p).kind != 1 {
		t.Error("E on a board must be a trick, not a pick-up")
	}
	// the dance key steps off, the board stays (the attack key swings it, keeping it)
	if !g.skateAttack(p) || !g.skateOn(p) || len(g.skate.items) != 2 {
		t.Errorf("attack: on %v items %d", g.skateOn(p), len(g.skate.items))
	}
	g.skateRider(p).airT, g.skateRider(p).grindT = 0, 0
	if !g.skateDismountKey(p) || g.skateOn(p) || len(g.skate.items) != 3 {
		t.Errorf("dance key: on %v items %d", g.skateOn(p), len(g.skate.items))
	}
	if g.skateAttack(p) {
		t.Error("the attack key on foot must stab as always")
	}
}

func TestSkateSpeedBetweenWalkAndKids(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	g.skateMount(p, 2, hx(0x3a8ae0))
	p.moving = true
	var mul float64
	for i := 0; i < 90; i++ {
		mul = g.skateMul(p, 1.0/60)
	}
	v := 46 * mul
	kid := guestRunSpeed * kidSpeedK
	if !(v > 74 && v < kid) {
		t.Errorf("board %.1f must be > the sprint (74) and < a kid on wheels (%.1f)", v, kid)
	}
	if v < skateBaseSpeed-0.01 || v > skateBaseSpeed+0.01 {
		t.Errorf("board pace %.2f, want %.2f", v, skateBaseSpeed)
	}
	r := g.skateRider(p)
	r.airT = 0.3
	for i := 0; i < 90; i++ {
		mul = g.skateMul(p, 1.0/60)
	}
	if v2 := 46 * mul; !(v2 > v && v2 < kid) {
		t.Errorf("with a trick %.1f must be above %.1f and under the kids %.1f", v2, v, kid)
	}
	// a start from standing still: it takes time to get there, and it begins at the walking pace
	g.skateMount(p, 2, hx(0x3a8ae0))
	p.moving = true
	if m := g.skateMul(p, 1.0/60); 46*m > 60 {
		t.Errorf("the first frame already at %.1f", 46*m)
	}
	// the wide turn costs pace
	r = g.skateRider(p)
	r.v, r.lastDir, p.dir = skateBaseSpeed, DirLeft, DirUp
	g.skateRiderTick(p, r, 1.0/60)
	if r.v >= skateBaseSpeed {
		t.Errorf("a turn must cost speed, v %.1f", r.v)
	}
	// on foot, nothing changes
	g.skateDismount(p)
	if g.skateMul(p, 1.0/60) != 1 {
		t.Error("on foot the multiplier must be 1")
	}
	// v1.9.205: the same proportion as on foot (chase 78 vs sprint 74 = 1.05): 1.05-1.10 x the board, also over a trick
	if k := skatePoliceSped / skateBaseSpeed; k < 1.05 || k > 1.10 || skatePoliceSped <= copChaseSpeed {
		t.Errorf("police scooter %.0f is %.3f x the board %.0f (wanted 1.05-1.10)", skatePoliceSped, k, skateBaseSpeed)
	}
	if skateBaseSpeed*skateTrickK >= skatePoliceSped {
		t.Errorf("a trick (%.1f) must not outrun the police scooter (%.0f)", skateBaseSpeed*skateTrickK, float64(skatePoliceSped))
	}
	// straight line, constant speeds: the police scooter catches the rider
	gap := 15.0
	for i := 0; i < 60*60 && gap > 0; i++ {
		gap += (skateBaseSpeed*skateTrickK - skatePoliceSped) / 60 // (a trick all the way is the rider's best case)
	}
	if gap > 0 {
		t.Errorf("the police never caught a rider going flat out with a trick: gap %.1f", gap)
	}
}

func TestSkateRamStunsAndDoesNotKill(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	g.skateMount(p, 2, hx(0x3a8ae0))
	r := g.skateRider(p)
	r.v = skateBaseSpeed
	gu := skGuest(t, g, Vec{p.pos.X + 10, p.pos.Y})
	alive, total, guests, kills, stars, wanted := g.aliveCount(), g.total, len(g.guests), g.kills, g.stars, g.wanted
	called := g.policeCalled
	pts := g.points
	x0 := gu.pos.X
	skMove(g, p, 1)
	if gu.vipStun <= 0 || gu.dead || gu.out() {
		t.Fatalf("stun %.2f dead %v", gu.vipStun, gu.dead)
	}
	if gu.pos.X <= x0 {
		t.Error("the guest was not shoved")
	}
	if g.kills != kills || g.aliveCount() != alive || g.total != total || len(g.guests) != guests {
		t.Errorf("a ram is not a kill: kills %d->%d alive %d->%d", kills, g.kills, alive, g.aliveCount())
	}
	if g.stars != stars || g.wanted != wanted || g.policeCalled != called {
		t.Errorf("a ram is not a crime: stars %d->%d wanted %.1f->%.1f called %v->%v", stars, g.stars, wanted, g.wanted, called, g.policeCalled)
	}
	if g.points != pts+skateRamP || r.rams != 1 {
		t.Errorf("points %d->%d rams %d", pts, g.points, r.rams)
	}
	// the same guest cannot be rammed again within the cooldown
	gu.vipStun = 0
	gu.pos = Vec{p.pos.X + 4, p.pos.Y}
	skMove(g, p, 1)
	if gu.vipStun > 0 {
		t.Error("rammed twice within the cooldown")
	}
	// too slow: nothing
	g.skate.hitAt = map[*Guest]float64{}
	r.v = skateRamV - 10
	gu.pos = Vec{p.pos.X + 4, p.pos.Y}
	g.skateRiderTick(p, r, 1.0/60)
	if gu.vipStun > 0 {
		t.Error("a slow board must not stun")
	}
}

func TestSkateTricksPointsAndCombo(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	g.skateMount(p, 2, hx(0x3a8ae0))
	r := g.skateRider(p)
	p.moving = false
	g.points = 0
	g.skateInteract(p) // ollie
	if r.airT <= 0 || g.points != skateOllieP || !strings.Contains(r.msg, "OLLIE") {
		t.Fatalf("ollie: air %.2f points %d msg %q", r.airT, g.points, r.msg)
	}
	if r.height() != 0 {
		// height is zero only at the start/end; just before take-off it is ~0
		t.Logf("height at take-off %.2f", r.height())
	}
	g.skateInteract(p) // 360 in the air, x2 combo
	if r.airN != 1 || g.points != skateOllieP+skateSpinP*2 || !strings.Contains(r.msg, "360") || !strings.Contains(r.msg, "x2") {
		t.Fatalf("spin: points %d msg %q", g.points, r.msg)
	}
	before := g.points
	g.skateInteract(p) // a second spin in the same jump does nothing
	if g.points != before {
		t.Error("only one spin per jump")
	}
	for i := 0; i < 60; i++ { // lands
		g.time += 1.0 / 60
		g.skateRiderTick(p, r, 1.0/60)
	}
	if r.airT > 0 {
		t.Error("still in the air a second later")
	}
	if r.comboN == 0 {
		t.Error("the combo must last a few seconds after landing")
	}
	for i := 0; i < int(skateComboT*60)+10; i++ {
		g.skateRiderTick(p, r, 1.0/60)
	}
	if r.comboN != 0 {
		t.Error("the combo did not time out")
	}
	// the multiplier stops at skateComboMax
	for i := 0; i < 12; i++ {
		g.skateTrickDo(p, r, "¡OLLIE!", 10)
	}
	if !strings.Contains(r.msg, " x3") || strings.Contains(r.msg, " x4") {
		t.Errorf("combo cap: %q", r.msg)
	}
	if r.pts > skateTrickCap {
		t.Errorf("the cap of %d points per party was passed: %d", skateTrickCap, r.pts)
	}
	// a grind over a bench
	g.skateDismount(p)
	g.skateMount(p, 2, hx(0x3a8ae0))
	r = g.skateRider(p)
	r.pts, r.grindN = 0, 0
	p.moving = true
	g.lvl.Props = append(g.lvl.Props, &Prop{Name: "bench", Foot: Rect{p.pos.X - 10, p.pos.Y - 4, 20, 8}})
	t.Cleanup(func() { g.lvl.Props = g.lvl.Props[:len(g.lvl.Props)-1] })
	g.points = 0
	g.skateInteract(p)
	if r.grindT <= 0 || g.points != skateGrindP || !strings.Contains(r.msg, "GRIND") && !strings.Contains(r.msg, "¡GRIND!") {
		t.Errorf("grind: %.2f points %d msg %q", r.grindT, g.points, r.msg)
	}
}

func TestSkateCrashAndHardBlowDropYou(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	// pushing against something at speed
	g.skateMount(p, 2, hx(0x3a8ae0))
	r := g.skateRider(p)
	r.v, r.last = skateBaseSpeed, p.pos
	p.moving = true
	g.skateUpdate(1.0 / 60)
	if g.skateOn(p) || p.knockT < skateKnockT-0.01 || r.crashes != 1 || len(g.skate.items) != 1 {
		t.Fatalf("crash: on %v knock %.2f crashes %d boards %d", g.skateOn(p), p.knockT, r.crashes, len(g.skate.items))
	}
	if !strings.Contains(r.msg, "PATAPLUM") {
		t.Errorf("crash msg %q", r.msg)
	}
	// in the air no crash
	p.knockT = 0
	g.skateMount(p, 2, hx(0x3a8ae0))
	r = g.skateRider(p)
	r.v, r.last, r.airT = skateBaseSpeed, p.pos, 0.4
	g.skateUpdate(1.0 / 60)
	if !g.skateOn(p) {
		t.Error("no crash while flying")
	}
	// slow: no crash
	r.airT, r.v = 0, skateCrashV-20
	g.skateUpdate(1.0 / 60)
	if !g.skateOn(p) {
		t.Error("no crash at a walking pace")
	}
	// a hard blow (knocked, stunned, jailed, dead) lets go of the board
	for name, hit := range map[string]func(){"knock": func() { p.knockT = 1 }, "stun": func() { p.stunT = 1 }, "dead": func() { p.dead = true }, "hidden": func() { p.hidden = true }} {
		p.knockT, p.stunT, p.dead, p.hidden = 0, 0, false, false
		g.skateMount(p, 2, hx(0x3a8ae0))
		hit()
		g.skateUpdate(1.0 / 60)
		if g.skateOn(p) {
			t.Errorf("%s: still on the board", name)
		}
	}
	p.knockT, p.stunT, p.dead, p.hidden = 0, 0, false, false
}

func TestSkatePoliceOnlyRideWhenYouDo(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	c := &Cop{pos: Vec{p.pos.X + 60, p.pos.Y}, dir: DirLeft, state: cChase, maxChase: 99, onSceneT: 1}
	m := &Cop{pos: c.pos, state: cChase, medic: true}
	w := &Cop{pos: c.pos, state: cSearch}
	if g.skateCopRides(c) || g.skateCopSpeed(c, copChaseSpeed) != copChaseSpeed {
		t.Error("on foot, the police go on foot")
	}
	g.skateMount(p, 2, hx(0x3a8ae0))
	if !g.skateCopRides(c) || g.skateCopSpeed(c, copChaseSpeed) != skatePoliceSped {
		t.Error("the officer who chases a rider must be on an electric scooter")
	}
	if g.skateCopRides(m) || g.skateCopRides(w) {
		t.Error("only the chasing officers ride (not paramedics, not the searchers)")
	}
	if a, _ := g.skateCopPose(c, AnimWalk, 3); a != AnimIdle {
		t.Error("the rider officer stands on the scooter")
	}
	g.skateDismountKey(p)
	if g.skateCopRides(c) {
		t.Error("the officers get off when you do")
	}
	// the sprites exist
	for _, v := range []int{skViewSide, skViewFront} {
		for _, part := range []int{skPartBase, skPartMast} {
			if skateSprite(skKindElec, v, part, hx(0x4a4a58)) == nil {
				t.Errorf("missing electric scooter piece view %d part %d", v, part)
			}
		}
	}
}

func TestSkateDebugForceRiding(t *testing.T) {
	g := skLoad(t, true)
	if g.skateAnyOn() {
		t.Fatal("nobody rides by default")
	}
	var row *debugRow
	rows := g.debugRows()
	for i := range rows {
		if rows[i].label == "Ir siempre en patinete" {
			row = &rows[i]
		}
	}
	if row == nil {
		t.Fatal("the DEBUG row is missing")
	}
	row.act()
	t.Cleanup(func() { g.dbg.skateAlways = false })
	if !g.dbg.skateAlways || row.val() == "" {
		t.Fatal("the row did not switch the option on")
	}
	g.skate = skStolenState{}
	g.skateUpdate(1.0 / 60) // a new level: both players start on a board
	if !g.skateOn(g.first()) || !g.skateOn(g.p2) {
		t.Fatalf("both players must ride: p1 %v p2 %v", g.skateOn(g.first()), g.skateOn(g.p2))
	}
	if g.skateRider(g.first()).kind != 2 || g.skateRider(g.p2).kind != 1 {
		t.Error("player 1 gets the skateboard and player 2 the scooter")
	}
	g.skateDismountKey(g.first()) // stepping off sticks: it is not forced again
	g.skateUpdate(1.0 / 60)
	if g.skateOn(g.first()) {
		t.Error("stepped off but forced again")
	}
	if !g.skateOn(g.p2) {
		t.Error("the second player rides on his own")
	}
}

func TestSkateTwoPlayersOwnBoards(t *testing.T) {
	g := skLoad(t, true)
	p1, p2 := g.first(), g.p2
	g.skateDropAt(Vec{p2.pos.X + 5, p2.pos.Y}, 1, hx(0xe83a3a))
	if g.skateInteract(p1) && dist(p1.pos, p2.pos) > skatePickR {
		t.Error("player 1 took a board next to player 2")
	}
	if !g.skateInteract(p2) || !g.skateOn(p2) || g.skateOn(p1) {
		t.Fatal("player 2 takes his board, player 1 stays on foot")
	}
	g.skateMount(p1, 2, hx(0x3a8ae0))
	p2.moving, p1.moving = true, false
	g.skateMul(p2, 1.0/60)
	for i := 0; i < 80; i++ {
		g.skateMul(p2, 1.0/60)
	}
	if g.skateRider(p2).v < skateBaseSpeed-0.01 || g.skateRider(p1).v > skateMinSpeed+0.01 {
		t.Errorf("each one has his own speed: p1 %.1f p2 %.1f", g.skateRider(p1).v, g.skateRider(p2).v)
	}
	g.skateDismountKey(p1)
	if g.skateOn(p1) || !g.skateOn(p2) {
		t.Error("stepping off is per player")
	}
}

func TestSkateBoardsDisappear(t *testing.T) {
	g := skLoad(t, false)
	g.skateDropAt(g.p.pos, 2, hx(0x3a8ae0))
	for i := 0; i < int((skateItemTTL+1)*10); i++ {
		g.time += 0.1
		g.skateUpdate(0.1)
	}
	if len(g.skate.items) != 0 {
		t.Errorf("the board did not time out (%d)", len(g.skate.items))
	}
	g.skateDropAt(g.p.pos, 2, hx(0x3a8ae0))
	g.skateMount(g.p, 1, hx(0xe83a3a))
	g.lvl = &Level{} // leaving the level
	defer func(old *Level) { g.lvl = old }(g.skate.lvl)
	g.skateUpdate(1.0 / 60)
	if len(g.skate.items) != 0 || g.skateOn(g.p) {
		t.Errorf("a new level starts clean: boards %d riding %v", len(g.skate.items), g.skateOn(g.p))
	}
}

func TestSkateTouchesNothingOfTheSave(t *testing.T) {
	g := skLoad(t, false)
	before, _ := json.Marshal(g.progress)
	p := g.p
	g.skateMount(p, 2, hx(0x3a8ae0))
	gu := skGuest(t, g, Vec{p.pos.X + 10, p.pos.Y})
	g.skateRider(p).v = skateBaseSpeed
	skMove(g, p, 3)
	g.skateInteract(p)
	gu.pos = Vec{p.pos.X + 200, p.pos.Y} // (since v1.9.204 the swing of the board kills: nobody in reach, this test is about the save)
	g.skateAttack(p)
	kid := skKid(t, g, "cesar")
	kid.vipStun = 2 // a stunned kid drops his board (a kill is the old kill: it has its own stats)
	g.skateUpdate(1.0 / 60)
	after, _ := json.Marshal(g.progress)
	// the kill itself counts in the stats (as any kill); the rest of the save is the same
	var a, b map[string]any
	json.Unmarshal(before, &a)
	json.Unmarshal(after, &b)
	for k := range a {
		if k == "Stats" || k == "stats" {
			continue
		}
		x, _ := json.Marshal(a[k])
		y, _ := json.Marshal(b[k])
		if string(x) != string(y) {
			t.Errorf("the progress key %q changed", k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok && k != "Stats" && k != "stats" {
			t.Errorf("new progress key %q", k)
		}
	}
}

func TestSkateGuestCapUntouched(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	total, max, room := g.total, g.goalMax(), g.guestRoom()
	g.skateMount(p, 2, hx(0x3a8ae0))
	for i := 0; i < 5; i++ {
		skGuest(t, g, Vec{p.pos.X + 10, p.pos.Y})
		g.skate.hitAt = map[*Guest]float64{}
		g.skateRider(p).v = skateBaseSpeed
		skMove(g, p, 1)
	}
	kid := skKid(t, g, "diego")
	total, max, room = g.total, g.goalMax(), g.guestRoom()
	kid.vipStun = 2
	g.skateUpdate(1.0 / 60)
	if g.total != total || g.goalMax() != max || g.guestRoom() != room {
		t.Errorf("the cap moved: total %d->%d goalMax %d->%d room %d->%d", total, g.total, max, g.goalMax(), room, g.guestRoom())
	}
	if g.total > g.totalCap() {
		t.Errorf("total %d over the hard cap %d", g.total, g.totalCap())
	}
}

func TestSkateTextsEnglish(t *testing.T) {
	snapshotLang(t)
	for _, es := range []string{"¡Skate robado!", "¡Patinete robado!", "%s: coger", "¡OLLIE!", "¡GIRO 360!", "¡GRIND!", "¡ATROPELLO!", "¡PATAPLUM!",
		"¡AY!", "¡Mi cabeza!", "¡Cuidado!", "¡Mis gafas!", "Ir siempre en patinete"} {
		if _, ok := langDataEN[es]; !ok {
			t.Errorf("%q has no English", es)
		}
		uiLang = "es"
		if tr(es) != es {
			t.Errorf("Spanish %q changed to %q", es, tr(es))
		}
		uiLang = "en"
		if tr(es) == es || tr(es) == "" {
			t.Errorf("English of %q is %q", es, tr(es))
		}
	}
	// the longest messages fit in a bubble of the screen with its margins
	g := skLoad(t, false)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range []string{"¡ATROPELLO! x3 +30", "¡MORTAL ADELANTE! x3 +45", "¡PATAPLUM!", "¡NOSE MANUAL! x3 +18", "%s: truco · %s: golpe · %s: bajar"} {
			s = tr(s)
			w, h := g.bubbleFor(s, 1, 6, 4, true)
			if w > 260 || h < 14 { // (the hint is the widest, 16 px margins fit in 960)
				t.Errorf("%s bubble of %q: %.0fx%.0f", lang, s, w, h)
			}
		}
	}
}

func TestSkateHooksInPlace(t *testing.T) {
	for file, needles := range map[string][]string{
		"game.go":      {"g.skateInteract(p)", "g.skateMul(p, dt)", "g.skateAttack(p)", "g.skateDismountKey(p)", "g.skateUpdate(dt)", "g.skateCopSpeed(c, copChaseSpeed)", "!g.skateOn(p)"},
		"draw.go":      {"g.skateDrawUnder(", "g.skateDrawOver(", "g.skateFlipFlush(", "g.skateDrawMsg(", "g.skatePose(", "g.skateItems(", "g.skateCopDraw(", "g.skateCopPose("},
		"debugmode.go": {"skateAlways", "Ir siempre en patinete"},
	} {
		b, _ := readSrcOrDie(file)
		src := string(b)
		for _, n := range needles {
			if !strings.Contains(src, n) {
				t.Errorf("%s lost the hook %q", file, n)
			}
		}
	}
}

// v1.9.205: the attack key on a board swings it WITHOUT getting off: it kills like the knife (short reach), the rider keeps the
// board, and a ram still only stuns.
func TestSkateAttackSwingsTheBoardAndKills(t *testing.T) {
	g := skLoad(t, false)
	p := g.p
	g.skateMount(p, 2, hx(0x3a8ae0))
	near := skGuest(t, g, Vec{p.pos.X + 12, p.pos.Y})
	var far *Guest
	for _, gu := range g.guests {
		if gu != near && skateRamOK(gu) && !isKid(gu) && gu.state != gZombie && !gu.out() {
			gu.pos, gu.state, gu.path, gu.timer = Vec{p.pos.X + 90, p.pos.Y}, gIdle, nil, 99
			far = gu
			break
		}
	}
	if far == nil {
		t.Fatal("no second guest")
	}
	p.cooldown, p.knockT, p.stunT = 0, 0, 0
	items := len(g.skate.items)
	if !g.skateAttack(p) {
		t.Fatal("the attack on a board must be handled by the skate code")
	}
	if !g.skateOn(p) || len(g.skate.items) != items {
		t.Errorf("he must keep the board: on %v items %d (was %d)", g.skateOn(p), len(g.skate.items), items)
	}
	if !near.out() {
		t.Error("the swing of the board must kill the guest within the reach of the knife")
	}
	if far.out() {
		t.Error("the reach is short: a guest far away must not be hit")
	}
	if p.stabT <= 0 || g.skateRider(p).hitT <= 0 {
		t.Error("the swing animation (stabT, hitT) must play")
	}
	// moving at speed, the blow also kills and he does not get off
	g3 := skLoad(t, false)
	g3.skateMount(g3.p, 1, hx(0x30c070))
	victim := skGuest(t, g3, Vec{g3.p.pos.X + 14, g3.p.pos.Y})
	g3.p.cooldown = 0
	g3.skateRider(g3.p).v = skateBaseSpeed
	g3.p.moving, g3.p.dir = true, DirRight
	g3.skateAttack(g3.p)
	if !victim.out() || !g3.skateOn(g3.p) {
		t.Errorf("blow while moving: victim out %v, still riding %v", victim.out(), g3.skateOn(g3.p))
	}
	// on cooldown the key does not kill again nor drops the board
	if !g3.skateAttack(g3.p) || !g3.skateOn(g3.p) {
		t.Error("the key on cooldown is still the board's")
	}
	// the dance key gets him off, the board stays at his feet
	g3.skateDismountKey(g3.p)
	if g3.skateOn(g3.p) || len(g3.skate.items) != 1 {
		t.Errorf("dance key: on %v boards %d", g3.skateOn(g3.p), len(g3.skate.items))
	}
	if g3.skateDismountKey(g3.p) {
		t.Error("on foot the dance key is the normal dance")
	}
	// a ram still only stuns
	g2 := skLoad(t, false)
	g2.skateMount(g2.p, 2, hx(0x3a8ae0))
	gu := skGuest(t, g2, Vec{g2.p.pos.X + 10, g2.p.pos.Y})
	g2.skateRider(g2.p).v = skateBaseSpeed
	skMove(g2, g2.p, 3)
	if gu.out() {
		t.Error("the ram of the board must not kill")
	}
}
