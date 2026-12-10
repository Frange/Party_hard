package game

import (
	"bytes"
	"math"
	"math/rand"
	"testing"
)

// hellFightGame: hell with Satan already up and the player in the middle of the arena, far from him.
func hellFightGame(t *testing.T) *Game {
	g := hellGame(t)
	g.hellForceFight()
	hellStep(g, 2)
	return g
}

// the first blow makes a skeleton whatever the player wears: every famous skin, the beans of Fall Guys, the sponge...
func TestHellSkeletonWithAnySkin(t *testing.T) {
	g := hellFightGame(t)
	names := map[string]bool{}
	var list []string
	probe := rand.New(rand.NewSource(1))
	for _, f := range famousPresets {
		if n := f(probe).Name; n != "" && !names[n] {
			names[n] = true
			list = append(list, n)
		}
	}
	for _, n := range beanSlugs {
		if !names[n] {
			list = append(list, n)
		}
	}
	list = append(list, "bob_esponja", "crash", "taz", "bender", "johnny5")
	checked := 0
	for _, n := range list {
		f := presetByName(n)
		if f == nil {
			continue
		}
		base := f(rand.New(rand.NewSource(5)))
		skel := hellSkeletonSpec(&base)
		plain := skel
		plain.Name, plain.DisplayName = "", ""
		a := genChar(&skel, vFront, Pose{})
		b := genChar(&plain, vFront, Pose{})
		if !bytes.Equal(a.p, b.p) {
			t.Errorf("%s: the skeleton still draws the special picture of the skin", n)
		}
		if o := genChar(&base, vFront, Pose{}); bytes.Equal(a.p, o.p) {
			t.Errorf("%s: the skeleton looks exactly like the original", n)
		}
		checked++
	}
	if checked < 40 {
		t.Fatalf("only %d skins checked", checked)
	}
	// and in the game: a Fall Guys bean hit by Satan becomes a skeleton for real
	for _, n := range []string{"judia_azul", "bob_esponja", "bender"} {
		base := presetByName(n)(rand.New(rand.NewSource(5)))
		g.p.cs = newCharSet(&base)
		g.hell.hits, g.hell.immT = 0, 0
		g.hellHitsPlayer()
		if !isHellCS(g.p.cs) || !g.hellSkeleton() {
			t.Fatalf("%s did not become a skeleton", n)
		}
		img := genChar(g.p.cs.Spec, vFront, Pose{})
		if isBean(g.p.cs.Spec) && !isBean(&CharSpec{Name: n}) {
			t.Fatal("impossible")
		}
		if bytes.Equal(img.p, genChar(&base, vFront, Pose{}).p) {
			t.Fatalf("%s: the picture did not change", n)
		}
	}
}

// at most 3 guests attack at the same time, they go for the player when they see him and the rest keep partying
func TestHellGuestsHuntLikeGuardsMaxThree(t *testing.T) {
	g := hellGame(t)
	h := g.hell
	// put 10 guests around the player, in plain sight
	g.p.pos = g.lvl.Def.Start
	n := 0
	for _, gu := range g.guests {
		if n == 10 {
			break
		}
		gu.pos = Vec{g.p.pos.X + 40 + float64(n)*4, g.p.pos.Y + float64(n%3)*3}
		if !g.lvl.Free(gu.pos) {
			continue
		}
		gu.dir = DirLeft
		gu.state, gu.timer = gIdle, 5
		n++
	}
	if n < 6 {
		t.Skip("no room to place guests")
	}
	maxSeen := 0
	for i := 0; i < 600 && g.mode == ModePlay; i++ {
		g.p.pos = g.lvl.Def.Start // stands still
		h.immT = 99               // this test is about who attacks, not about dying
		g.time += 1.0 / 60
		for _, gu := range g.guests {
			g.updateGuest(gu, 1.0/60)
		}
		g.updateHell(1.0 / 60)
		if len(h.atkers) > maxSeen {
			maxSeen = len(h.atkers)
		}
		if len(h.atkers) > hellMaxAtk {
			t.Fatalf("%d guests attack at once (max %d)", len(h.atkers), hellMaxAtk)
		}
	}
	if maxSeen != hellMaxAtk {
		t.Fatalf("expected exactly %d attackers at the peak, saw %d", hellMaxAtk, maxSeen)
	}
	// when one of them dies there is room for another one
	first := h.atkers[0].gu
	g.killGuest(first, true)
	g.hellPruneAtkers()
	if len(h.atkers) != hellMaxAtk-1 {
		t.Fatalf("a dead attacker still counts (%d)", len(h.atkers))
	}
	for i := 0; i < 300; i++ {
		g.time += 1.0 / 60
		for _, gu := range g.guests {
			g.updateGuest(gu, 1.0/60)
		}
		g.updateHell(1.0 / 60)
		h.immT = 99
	}
	if len(h.atkers) != hellMaxAtk {
		t.Fatalf("the free place was not taken by another guest (%d attackers)", len(h.atkers))
	}
}

// a guest's blow follows the same rule as Satan's: skeleton, then death; with a telegraph and immunity in between
func TestHellGuestBlowSkeletonThenDeath(t *testing.T) {
	g := hellGame(t)
	h := g.hell
	gu := g.guests[0]
	g.p.pos = Vec{500, 330}
	gu.pos = Vec{g.p.pos.X + 30, g.p.pos.Y}
	if !g.lvl.Free(gu.pos) {
		gu.pos = Vec{g.p.pos.X - 30, g.p.pos.Y}
	}
	gu.dir = DirLeft
	hit := func() {
		for i := 0; i < 600 && h.hits == 0 && !g.p.dead; i++ {
			g.time += 1.0 / 60
			g.updateGuest(gu, 1.0/60)
			g.hellPruneAtkers()
			if a := h.atkOf(gu); a != nil && a.st == haWind && a.t < 0.2 {
				g.p.pos = a.lock // stays put: the blow lands
			}
			h.t += 0
		}
	}
	hit()
	if h.hits != 1 || !isHellCS(g.p.cs) || g.p.dead {
		t.Fatalf("a guest's blow must make a skeleton (hits %d)", h.hits)
	}
	if h.immT <= 0 {
		t.Fatal("no immunity after the guest's blow")
	}
	h.immT = 0
	g.hellHitFrom(gu.pos, true)
	if !g.p.dead || g.mode != ModeLose {
		t.Fatal("the second blow must kill")
	}
	if hellGuestWindT < 0.5 || hellGuestRecoverT < 1.0 || hellGuestSpeed*paceK >= 46*paceK {
		t.Fatal("guests must be slower than the player and telegraph their blows")
	}
}

// Satan has 25 life, a bar of 20 segments inside the screen and four different attacks
func TestHellSatanHasTwentyFiveLifeAndFourAttacks(t *testing.T) {
	g := hellFightGame(t)
	h := g.hell
	if h.hp != hellSatanHP || hellSatanHP != 25 {
		t.Fatalf("Satan has %d life", h.hp)
	}
	w := hellSegW*hellSatanHP + hellSegG*(hellSatanHP-1)
	if hellBarX < 16 || hellBarX+w > screenW-16 || math.Abs(hellBarX+w/2-screenW/2) > 2 {
		t.Fatalf("the bar of 25 is not centred inside the screen (x %.0f w %.0f)", hellBarX, w)
	}
	seen := map[int]bool{}
	for at := 0; at < atkKinds; at++ {
		h.sb, h.sbT, h.immT, h.hits, h.drops = sbChase, 0, 0, 0, nil
		h.pos, g.p.pos = Vec{480, 300}, Vec{480 + 60, 300}
		if at == atkClaw {
			g.p.pos = Vec{480 + 22, 300} // the claw only reaches what is close
		}
		g.p.dead = false
		g.p.cs = newCharSet(&CharSpec{Skin: hx(0xe0b090), Shirt: hx(0x3050a0), Pants: hx(0x203060), Shoes: hx(0x101010), Hair: hx(0x302010)})
		h.atk = at
		g.hellStartAttack(at)
		if h.sb != sbWind || h.atk != at {
			t.Fatalf("attack %d did not start with a wind-up", at)
		}
		// telegraph: the player can leave; nothing hits before the wind-up ends
		hellStep(g, int(hellWindOf(at)*60)-3)
		if h.hits != 0 || h.sb != sbWind {
			t.Fatalf("attack %d hit during its telegraph (hits %d state %d)", at, h.hits, h.sb)
		}
		// he stays put and the strike comes: it hits (claw, charge and fan) or drops fire (rain)
		hellStep(g, 25)
		switch at {
		case atkRain:
			if len(h.drops) == 0 && h.hits == 0 {
				t.Fatal("the rain dropped no balls")
			}
			hellStep(g, 140+60) // v1.9.210: the balls warn longer
			if len(h.drops) != 0 {
				t.Fatal("balls of fire never landed")
			}
		default:
			if h.hits != 1 {
				t.Fatalf("attack %d did not hit a player standing in it (hits %d)", at, h.hits)
			}
		}
		// recovery: he is helpless afterwards (the claw needs the 13 frames of its strike first)
		if at != atkRain {
			hellStep(g, 30)
			if h.sb != sbRecover {
				t.Fatalf("attack %d: state %d, he must recover after the strike", at, h.sb)
			}
		}
		seen[at] = true
		// the rings of the rain can be dodged: standing far from them nothing hits
		if at == atkRain {
			h.sb, h.sbT, h.immT, h.hits, h.drops = sbChase, 0, 0, 0, nil
			h.pos, g.p.pos = Vec{480, 300}, Vec{480 + 60, 300}
			g.hellStartAttack(atkRain)
			hellStep(g, int(hellWindOf(atkRain)*60)+8)
			g.p.pos = Vec{480 + 60, 300 + 200}
			hellStep(g, 200)
			if h.hits != 0 {
				t.Fatal("the balls of fire hit a player who walked away")
			}
		}
	}
	if len(seen) != 4 {
		t.Fatal("not four attacks")
	}
	// he never repeats the previous attack when he picks
	for i := 0; i < 60; i++ {
		h.lastAtk = i % atkKinds
		h.pos, g.p.pos = Vec{480, 300}, Vec{480 + 70, 300}
		if at, ok := g.hellPickAttack(); !ok || at == h.lastAtk {
			t.Fatalf("picked %d after %d (ok %v)", at, h.lastAtk, ok)
		}
	}
	// charge and fan dodge: leaving the lane / the cone
	for _, at := range []int{atkCharge, atkFan} {
		h.sb, h.sbT, h.immT, h.hits = sbChase, 0, 0, 0
		h.pos, g.p.pos = Vec{480, 300}, Vec{480 + 70, 300}
		g.p.dead = false
		g.hellStartAttack(at)
		g.p.pos = Vec{480, 300 + 90}
		hellStep(g, int((hellWindOf(at)+2)*60))
		if h.hits != 0 {
			t.Fatalf("attack %d hit a player who left its mark", at)
		}
	}
}
