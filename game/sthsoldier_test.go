package game

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- the soldiers: always five, immune, one runs to the warning, red / yellow / green, the radio ----------------

func TestSoldiersAlwaysFiveSpreadAndReachable(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealth2, g.stealthNext, g.stealth2Next, g.sth = false, false, false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	for _, idx := range []int{0, 1, 3, 5, 14, 21, 22, 26} {
		for _, two := range []bool{false, true} {
			if idx >= len(levelDefs) {
				continue
			}
			g.startStealthN(idx, two)
			sold := g.sth.sold
			if len(sold) != sthSoldiers {
				t.Fatalf("level %d two=%v: %d soldiers, always %d", idx, two, len(sold), sthSoldiers)
			}
			if len(g.guards) != 0 || len(g.cops) != 0 {
				t.Errorf("level %d: guards or police in the stealth mode", idx)
			}
			for i, a := range sold {
				if len(g.lvl.Path(g.lvl.Def.Start, a.post)) == 0 {
					t.Errorf("level %d: soldier %d has an unreachable post %v", idx, i, a.post)
				}
				if a.cs == nil || a.cs.Spec == nil || a.cs.Spec.Hat != HatHelmet || a.cs.Spec.Carry != HoldRifle {
					t.Errorf("soldier %d: helmet and rifle expected", i)
				}
				for j := i + 1; j < len(sold); j++ {
					if dist(a.post, sold[j].post) < 70 {
						t.Errorf("level %d: soldiers %d and %d share a zone (%.0f px)", idx, i, j, dist(a.post, sold[j].post))
					}
				}
			}
		}
	}
}

func TestSoldiersAreImmune(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	g.p.pos = Vec{200, 300}
	sd := soldierAt(g, Vec{215, 300}, DirLeft)
	alive := g.aliveCount()
	if !g.stealthAttackSoldier(g.p) {
		t.Fatal("a blow at a soldier must be taken (no knife swing)")
	}
	if g.sth.hitSoldier != 1 || g.sth.phase != sthRed || g.sth.detections != 1 {
		t.Errorf("hitting a soldier gives the player away: hits %d phase %d", g.sth.hitSoldier, g.sth.phase)
	}
	if g.aliveCount() != alive || len(g.sth.sold) != 1 || sd.caught {
		t.Error("a soldier cannot be killed and does not count as a guest")
	}
	// far away the blow is a normal one
	g2 := stealthGame(t)
	g2.snd = &Sounds{muted: true}
	soldierAt(g2, Vec{400, 300}, DirLeft)
	if g2.stealthAttackSoldier(g2.p) {
		t.Error("a soldier far away must not take the blow")
	}
	// nothing of the game's own damage touches them: they are in no list of victims
	g3 := stealthGame(t)
	soldierAt(g3, Vec{210, 300}, DirLeft)
	if n := len(g3.guests) + len(g3.guards); n != len(g3.guests) {
		t.Error("soldiers are not guards")
	}
}

func TestSoldierNearestRunsToTheWarning(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	near := soldierAt(g, Vec{420, 300}, DirRight)
	far := soldierAt(g, Vec{850, 120}, DirRight)
	// a guest sees the player: the warning (the player is at 200,300)
	suspectGuest(g, Vec{150, 300}, DirRight)
	runStealth(g, 0.7)
	if g.sth.phase != sthRed {
		t.Fatal("the guest must detect him")
	}
	if g.sth.responder != near {
		t.Fatalf("the nearest soldier must be the one that runs (responder %v)", g.sth.responder)
	}
	if near.state != sdRush || dist(near.rushTo, g.p.pos) > 5 {
		t.Errorf("the nearest soldier runs to the exact spot of the warning: state %d to %v", near.state, near.rushTo)
	}
	if far.state != sdRush {
		t.Error("in red the five hunt")
	}
	best := 1e9
	for i := 0; i < 60*10; i++ {
		g.time += 1.0 / 60
		g.updateSoldiers(1.0 / 60)
		best = math.Min(best, dist(near.pos, g.p.pos))
	}
	if best > 20 {
		t.Errorf("the soldier did not arrive at the spot: closest %.0f px", best)
	}
}

func TestSoldierCautionSendsOnlyTheNearest(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	a := soldierAt(g, Vec{420, 300}, DirRight)
	b := soldierAt(g, Vec{850, 120}, DirRight)
	g.sthBodyFound(Vec{300, 320}, nil) // a body: the yellow phase
	if g.sth.phase != sthYellow {
		t.Fatalf("a body found opens the caution (phase %d)", g.sth.phase)
	}
	if a.state != sdRush || b.state == sdRush {
		t.Errorf("only the nearest runs to look (states %d %d)", a.state, b.state)
	}
	if g.sth.lastSay != "Cuerpo localizado, cambio." {
		t.Errorf("radio: %q", g.sth.lastSay)
	}
	// no police: a witness who phones in a body only warns the soldiers
	g2 := stealthGame(t)
	g2.snd = &Sounds{muted: true}
	soldierAt(g2, Vec{420, 300}, DirRight)
	g2.raisePolice(Vec{300, 300}, false)
	if g2.policeCalled || g2.sth.phase != sthYellow || len(g2.cops) != 0 {
		t.Error("raisePolice in the stealth mode is a report to the soldiers")
	}
}

// How active they are: red much more than yellow, yellow more than green (distance walked and turns of the head).
func TestSoldiersActivityRedYellowGreen(t *testing.T) {
	measure := func(phase int) (walked, turnRate float64) {
		g := stealthGame(t)
		g.snd = &Sounds{muted: true}
		g.sth.phase, g.sth.t = phase, 1e9
		for i := 0; i < sthSoldiers; i++ {
			sd := soldierAt(g, Vec{150 + float64(i)*50, 250 + float64(i%2)*40}, DirDown)
			sd.timer, sd.turnT = 0.5, sthTempos[phase].turn
		}
		g.p.pos = Vec{900, 500}
		for i := 0; i < 60*40; i++ {
			g.time += 1.0 / 60
			g.updateSoldiers(1.0 / 60)
		}
		turns, waited := 0.0, 0.0
		for _, sd := range g.sth.sold {
			walked += sd.walked
			turns += float64(sd.turns)
			waited += sd.waitS
		}
		return walked, turns / waited // turns of the head per second standing
	}
	gw, gt := measure(sthCalm)
	yw, yt := measure(sthYellow)
	rw, rt := measure(sthRed)
	t.Logf("walked green %.0f yellow %.0f red %.0f; turns/s %.2f %.2f %.2f", gw, yw, rw, gt, yt, rt)
	if !(rw > yw*1.2 && yw > gw*1.2) {
		t.Errorf("distance walked must grow green < yellow < red: %.0f %.0f %.0f", gw, yw, rw)
	}
	if !(rt > yt*1.3 && yt > gt*1.3) {
		t.Errorf("turns of the head per second must grow green < yellow < red: %.2f %.2f %.2f", gt, yt, rt)
	}
}

func TestSoldiersGoBackToTheirZonesWhenCalm(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	g.p.pos = Vec{900, 500}
	posts := []Vec{{150, 250}, {300, 250}, {450, 250}, {600, 300}, {700, 250}}
	for _, p := range posts {
		soldierAt(g, p, DirDown)
	}
	g.sthSetPhase(sthRed, 1e9)
	g.sthDispatch(Vec{500, 450})
	for i := 0; i < 60*8; i++ {
		g.time += 1.0 / 60
		g.updateSoldiers(1.0 / 60)
	}
	far := 0
	for _, sd := range g.sth.sold {
		if dist(sd.pos, sd.post) > 100 {
			far++
		}
	}
	if far == 0 {
		t.Fatal("in red they must leave their zones to search")
	}
	g.sthSetPhase(sthCalm, 0)
	for _, sd := range g.sth.sold {
		if sd.center != sd.post {
			t.Fatalf("calm: the zone of soldier %d is his post again", sd.id)
		}
	}
	for i := 0; i < 60*50; i++ {
		g.time += 1.0 / 60
		g.updateSoldiers(1.0 / 60)
	}
	for _, sd := range g.sth.sold {
		if d := dist(sd.pos, sd.post); d > sthTempos[sthCalm].radius*1.6 {
			t.Errorf("soldier %d is %.0f px from his post: green sends them home", sd.id, d)
		}
	}
	if g.sth.lastSay != "Zona despejada. A los puestos." {
		t.Errorf("radio at the end of the alert: %q", g.sth.lastSay)
	}
}

func TestSoldiersRadioSharesTheLastKnownPosition(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	soldierAt(g, Vec{260, 300}, DirLeft) // sees the player (60 px)
	soldierAt(g, Vec{800, 100}, DirLeft) // far away, sees nothing
	runStealth(g, 1.0)
	if !g.sth.hasKnown || dist(g.sth.lastKnown, g.p.pos) > 10 {
		t.Fatalf("the last known position is shared: %v (player %v)", g.sth.lastKnown, g.p.pos)
	}
	if g.sth.radios == 0 || !strings.Contains(g.sth.lastSay, "Última posición: zona") {
		t.Errorf("the radio must announce the zone (said %q, %d lines)", g.sth.lastSay, g.sth.radios)
	}
	said := false
	for _, sd := range g.sth.sold {
		if sd.sayT > 0 && sd.say != "" {
			said = true
		}
	}
	if !said {
		t.Error("a soldier must have the walkie bubble up")
	}
	// the far soldier was sent to the zone too (everybody knows)
	if g.sth.sold[1].state != sdRush || dist(g.sth.sold[1].rushTo, g.sth.lastKnown) > 200 {
		t.Errorf("the far soldier must go to the shared position (state %d to %v)", g.sth.sold[1].state, g.sth.sold[1].rushTo)
	}
	for _, p := range []Vec{{480, 270}, {480, 100}, {480, 450}, {100, 270}, {900, 270}} {
		if !strings.HasPrefix(sthZoneName(p), "¡Última posición: zona ") {
			t.Error("zone text")
		}
	}
	if sthZoneName(Vec{480, 30}) == sthZoneName(Vec{480, 520}) || sthZoneName(Vec{20, 270}) == sthZoneName(Vec{940, 270}) {
		t.Error("north / south / east / west must differ")
	}
}

func TestSoldierCapturesInAlertOnly(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	g.p.pos = Vec{200, 300}
	soldierAt(g, Vec{210, 300}, DirLeft)
	g.updateSoldiers(1.0 / 60)
	if g.p.dead {
		t.Error("in calm (not yet seen) he is not captured")
	}
	g.sthSetPhase(sthRed, 14)
	g.updateSoldiers(1.0 / 60)
	if !g.p.dead || g.sth.captures != 1 {
		t.Errorf("a soldier that reaches him in alert captures him (dead %v)", g.p.dead)
	}
}

// The box with an alert: soldiers do not see through it either, but it is not even worn.
func TestSoldiersBoxedPlayerIsNotChased(t *testing.T) {
	g := stealthGame(t)
	g.snd = &Sounds{muted: true}
	soldierAt(g, Vec{320, 300}, DirLeft)
	g.stealthInteract(g.p)
	g.p.moving = false
	runStealth(g, 3)
	if g.sth.detections != 0 || g.sth.phase != sthCalm {
		t.Error("calm soldiers do not see a boxed player")
	}
}

func TestSoldierCharactersDrawAndTalkWithoutPanic(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealthNext, g.sth = false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	g.startStealth(0)
	g.sth.intro = 0
	img := ebiten.NewImage(screenW, screenH)
	for i, sd := range g.sth.sold {
		sd.say, sd.sayT = sthZoneName(sd.pos), 2
		if i%2 == 0 {
			sd.mark, sd.markT = "!", 1
		}
	}
	g.sth.phase, g.sth.t = sthRed, 5
	g.drawStealth(img)
	for _, it := range g.stealthDrawItems(img) {
		it.fn()
	}
	g.sth.intro, g.sth.introAge = 2, 1
	g.drawStealthBanner(img)
}

func TestSoldierBubblesAndPlateFitTheScreen(t *testing.T) {
	snapshotLang(t)
	g := layerGame(t, false)
	for _, lang := range []string{"es", "en"} {
		setLang(t, lang)
		for _, key := range []string{"¡Última posición: zona norte!", "¡Última posición: zona centro!", "Lo hemos perdido. Ojo abierto, cambio.", "Cuerpo localizado, cambio.", "Zona despejada. A los puestos."} {
			tw, _ := g.bubbleFor(tr(key), 1, 0, 4, true)
			if w := tw + 12 + 14; w > 330 {
				t.Errorf("%s: %q is %.0f px wide", lang, key, w)
			}
		}
		for _, c := range []struct {
			s     string
			scale float64
		}{{"MODO SIGILO", 5}, {"Acaba con todos sin que te vean", 2}, {"5 soldados vigilan: solo tienes la caja y el cuchillo", 1.5}} {
			if w := g.textW(tr(c.s), pxScale(c.scale)); w > screenW-32 {
				t.Errorf("%s: plate line %q is %.0f px (screen %d, margin 16)", lang, c.s, w, screenW)
			}
		}
	}
	_ = math.Pi
}
