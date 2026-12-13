package game

import (
	"bytes"
	"fmt"
	"image/color"
	"math/rand"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// bloodSwitchFor: the general blood switch as asked for this test (put back, with its kept pictures, when it ends).
func bloodSwitchFor(t *testing.T, on bool) {
	t.Helper()
	prev := bloodPref
	t.Cleanup(func() { bloodPrefSet(prev) })
	bloodPrefSet(on)
}

// bloodParty: the shared headless party with some blood in it (two pools, a burnt spot, a burst of blood and a burst
// of sparks), nothing else moving; everything is put back when the test ends.
func bloodParty(t *testing.T) *Game {
	t.Helper()
	g := bloodGame(t)
	ambientBloodPref = false // only the pools and drops of the party matter here
	pd, pp, pb, pr, prev := g.decals, g.parts, g.bodies, g.rng, bloodPref
	t.Cleanup(func() {
		g.decals, g.parts, g.bodies, g.rng = pd, pp, pb, pr
		bloodPrefSet(prev)
		bloodDrawn = struct{ decals, parts, gibs int }{}
	})
	g.rng = rand.New(rand.NewSource(41))
	at := g.p.pos
	g.decals = []Decal{{pos: at, kind: decalBlood, r: 9}, {pos: Vec{at.X + 20, at.Y}, kind: 1, r: 9}, {pos: Vec{at.X - 20, at.Y}, kind: decalBlood, r: 4}, {pos: at, kind: 2, r: 8}}
	g.parts = nil
	g.burst(Vec{at.X, at.Y - 14}, 18, 80, rgb(0xb01818), 5, 2, 220) // the burst of a kill (game.go spawnBody), long lived
	g.burst(Vec{at.X, at.Y - 14}, 7, 80, rgb(0xffe060), 5, 2, 100)  // sparks
	return g
}

func drawParty(g *Game) {
	img := ebiten.NewImage(screenW, screenH)
	g.Draw(img)
	img.Deallocate()
}

// With SÍ the party paints its blood as always; with NO the pools and the drops of blood are not painted, and the
// burnt spots, the sick and the other particles still are.
func TestBloodSwitchHidesPoolsAndDrops(t *testing.T) {
	g := bloodParty(t)
	bloodPrefSet(true)
	bloodDrawn = struct{ decals, parts, gibs int }{}
	drawParty(g)
	if bloodDrawn.decals != 2 || bloodDrawn.parts != 18 {
		t.Fatalf("blood on: %d pools and %d drops painted, want 2 and 18", bloodDrawn.decals, bloodDrawn.parts)
	}
	bloodPrefSet(false)
	bloodDrawn = struct{ decals, parts, gibs int }{}
	drawParty(g)
	drawParty(g)
	if bloodDrawn.decals != 0 || bloodDrawn.parts != 0 || bloodDrawn.gibs != 0 {
		t.Fatalf("blood off: %d pools, %d drops and %d pieces were painted", bloodDrawn.decals, bloodDrawn.parts, bloodDrawn.gibs)
	}
	// what is not blood is never skipped, whatever the switch says
	for _, on := range []bool{true, false} {
		bloodPrefSet(on)
		for kind := 1; kind < 12; kind++ {
			if bloodSkipDecal(kind) {
				t.Errorf("blood %v: the decal of kind %d (not blood) is skipped", on, kind)
			}
		}
		for _, c := range []color.RGBA{rgb(0xffe060), rgb(0xff9030), rgb(0x303038), rgb(0xd02030), rgb(0xfff4e8), rgb(0x90e0ff), rgb(0x70707a)} {
			if bloodSkipPart(c, 100) || bloodSkipPart(c, 240) {
				t.Errorf("blood %v: a particle of colour %v (not blood) is skipped", on, c)
			}
		}
		if bloodSkipPart(bloodPartBite, 90) { // the red of the fireworks (duets.go): the same colour, another gravity
			t.Errorf("blood %v: the red fireworks are taken for blood", on)
		}
		if got := bloodSkipDecal(decalBlood) || bloodSkipPart(bloodPartCol, 220) || bloodSkipPart(bloodPartBite, bloodPartBiteG) || bloodSkipPart(bloodPartDemon, 200); got == on {
			t.Errorf("blood %v: blood skipped = %v", on, got)
		}
	}
}

// The switch is only a matter of drawing: the same kill leaves the same body, pools, drops and dice with SÍ and with NO,
// drawing changes nothing of the party, and the cleaners find the same stains to mop.
func TestBloodSwitchDoesNotChangeTheParty(t *testing.T) {
	g := bloodParty(t)
	snap := func() string {
		h := fmt.Sprint(len(g.bodies), len(g.decals), len(g.parts), g.total, g.aliveCount(), g.kills, g.points, g.stars, g.wanted, g.policeCalled)
		for _, d := range g.decals {
			h += fmt.Sprintf("|d%d %.3f %.3f %.3f", d.kind, d.pos.X, d.pos.Y, d.r)
		}
		for _, p := range g.parts {
			h += fmt.Sprintf("|p%.3f %.3f %.3f %.3f %.3f %v", p.pos.X, p.pos.Y, p.vel.X, p.vel.Y, p.life, p.col)
		}
		for _, gu := range g.guests {
			h += fmt.Sprintf("|g%.2f,%.2f,%d,%v", gu.pos.X, gu.pos.Y, gu.state, gu.dead)
		}
		return h
	}
	d0, p0, b0 := append([]Decal(nil), g.decals...), append([]Particle(nil), g.parts...), append([]*Body(nil), g.bodies...)
	run := func(on bool) (string, int64, int, int) {
		bloodPrefSet(on)
		g.decals, g.parts, g.bodies = append([]Decal(nil), d0...), append([]Particle(nil), p0...), append([]*Body(nil), b0...)
		g.rng = rand.New(rand.NewSource(77))
		g.spawnBody(Vec{g.p.pos.X + 30, g.p.pos.Y + 10}, g.p.cs, DirDown) // a death: the body, its pool, its drops
		for i := 0; i < 20; i++ {
			g.updateParticles(1.0 / 60)
			if i%5 == 0 {
				drawParty(g)
			}
		}
		_, stains := cleanMess(g)
		return snap(), g.rng.Int63(), stains, len(g.bodies) - len(b0)
	}
	sOn, rOn, stOn, bodiesOn := run(true)
	sOff, rOff, stOff, bodiesOff := run(false)
	if sOn != sOff {
		t.Error("the party is not the same with the blood off (bodies, pools, drops or guests differ)")
	}
	if rOn != rOff {
		t.Error("the dice of the game are not the same with the blood off")
	}
	if bodiesOn != 1 || bodiesOff != 1 {
		t.Errorf("the body: %d with blood, %d without, want 1 and 1", bodiesOn, bodiesOff)
	}
	if stOn != stOff || stOff < 1 {
		t.Errorf("the cleaners find %d stains with blood and %d without (want the same, at least 1)", stOn, stOff)
	}
	// drawing with the blood off leaves the party as it was
	bloodPrefSet(false)
	before := snap()
	g.rng = rand.New(rand.NewSource(5))
	drawParty(g)
	if snap() != before || g.rng.Int63() != rand.New(rand.NewSource(5)).Int63() {
		t.Error("drawing without blood changed the party or its dice")
	}
}

// NO forces the ambient blood off (even -blooddemo), and SÍ leaves it as it was.
func TestBloodSwitchForcesAmbientOff(t *testing.T) {
	g := bloodGame(t)
	bloodSwitchFor(t, true)
	bloodDie(g, 30)
	if !g.bloodActive() {
		t.Fatal("blood on: the ambient blood is not active")
	}
	bloodPrefSet(false)
	if g.bloodActive() {
		t.Fatal("blood off: the ambient blood is still active")
	}
	g.ambBlood.demo = 30
	if g.bloodActive() {
		t.Error("blood off: -blooddemo still shows the ambient blood")
	}
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	for i := 0; i < 90; i++ {
		g.bloodTick(1.0 / 60)
	}
	g.drawBloodAmbient(scr)
	if g.ambBlood.img != nil || g.ambBlood.spawned != 0 || g.ambBlood.live {
		t.Error("blood off: drops were launched or the frame was built")
	}
	amb := ambientBloodPref
	g.bloodToggle()
	if ambientBloodPref != amb {
		t.Error("blood off: the ambient switch could be changed")
	}
	bloodPrefSet(true)
	if !g.bloodActive() || ambientBloodPref != amb {
		t.Error("blood on again: the ambient blood did not come back as it was")
	}
}

// NO: the gold menu never turns red; the transition ends on its first frame as if it had run (the fall into hell).
func TestBloodSwitchSkipsTheRedMenu(t *testing.T) {
	g := layerGame(t, false)
	prevStart, prevBlood, prevMode := bloodStartHell, g.blood, g.mode
	t.Cleanup(func() { bloodStartHell, g.blood, g.mode = prevStart, prevBlood, prevMode })
	calls := 0
	bloodStartHell = func(*Game) { calls++ }
	g.mode = ModeMenu
	bloodSwitchFor(t, true)
	g.startBlood(false)
	if !g.blood.on || g.blood.t != 0 {
		t.Fatalf("blood on: the transition does not start from 0: %+v", g.blood)
	}
	n0 := bloodMenuDrawn
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	g.drawMenuFx(scr)
	if bloodMenuDrawn != n0+1 {
		t.Error("blood on: the red menu was not painted")
	}
	if g.updateBlood(); calls != 0 {
		t.Error("blood on: the hell started on the first frame")
	}
	bloodPrefSet(false)
	g.startBlood(false)
	n0 = bloodMenuDrawn
	g.drawMenuFx(scr)
	if bloodMenuDrawn != n0 {
		t.Error("blood off: the red menu was painted")
	}
	if !g.updateBlood() || calls != 1 || g.blood.on {
		t.Errorf("blood off: the fall into hell did not start at once (calls %d, on %v)", calls, g.blood.on)
	}
	if g.updateBlood() || calls != 1 {
		t.Error("blood off: the transition ran twice")
	}
}

// NO: the back wall of EL INFIERNO loses its drips and the stakes their pools; the rest of the painting is the same
// and the kept picture is painted again when the switch changes.
func TestBloodSwitchHellWall(t *testing.T) {
	bloodSwitchFor(t, true)
	on, on2 := paintHell(), paintHell()
	if !bytes.Equal(on.p, on2.p) {
		t.Fatal("the hell is not painted the same twice: the comparison is not possible")
	}
	hellBGCache = ebiten.NewImage(4, 4)
	bloodPrefSet(false)
	if hellBGCache != nil || hellBG2Cache != nil {
		t.Error("the kept picture of the hell was not dropped when the switch changed")
	}
	off := paintHell()
	diff, wallDiff := 0, 0
	for i := 0; i < len(on.p); i += 4 {
		if on.p[i] != off.p[i] || on.p[i+1] != off.p[i+1] || on.p[i+2] != off.p[i+2] {
			diff++
			if y := i / 4 / screenW; y >= int(hellFloor.Y) && y < int(hellFloor.Y)+22 {
				wallDiff++
			}
		}
	}
	if wallDiff < 200 {
		t.Errorf("only %d pixels of the drips of the wall changed", wallDiff)
	}
	if diff > len(on.p)/4/40 {
		t.Errorf("%d pixels changed: more than the drips and the pools (the rest of the hell must stay)", diff)
	}
	if two := paintHellN(true); bytes.Equal(two.p, func() []byte { bloodPrefSet(true); defer bloodPrefSet(false); return paintHellN(true).p }()) {
		t.Error("the hell of two players is the same with and without blood")
	}
}

// NO: the newspaper of a massacre is the page of a party without victims (no drops, no hand prints) and the letter of
// the station loses its two splashes, with every rip in the same place.
func TestBloodSwitchPaperAndLetter(t *testing.T) {
	bloodSwitchFor(t, true)
	inLang(t, "es", func() {
		d := paperVariants()[0]
		d.kills = 30
		paperNoWear = false
		bloody, _ := renderPaper(d, 0)
		d.kills = 0
		clean, _ := renderPaper(d, 0)
		d.kills = 30
		bloodPrefSet(false)
		off, _ := renderPaper(d, 0)
		bloodPrefSet(true)
		if bytes.Equal(bloody.Pix, clean.Pix) {
			t.Fatal("30 victims leave no blood on the page: nothing to compare")
		}
		if !bytes.Equal(off.Pix, clean.Pix) {
			t.Error("blood off: the page of 30 victims is not the page of a party without victims")
		}
	})
	g := textGame()
	lines, _ := g.inviteLayout(g.inviteScale())
	boxes := g.inviteTextBoxes(lines)
	on := letterWearImage(boxes, 7)
	bloodPrefSet(false)
	off := letterWearImage(boxes, 7)
	diff, redOn, redOff := 0, 0, 0
	red := func(c color.RGBA) bool {
		return c.A > 0 && int(c.R) > int(c.G)+40 && int(c.R) > int(c.B)+40 && c.R < 190
	}
	for i := 0; i < len(on.Pix); i += 4 {
		if (on.Pix[i+3] == 0) != (off.Pix[i+3] == 0) {
			t.Fatal("blood off: the rips of the letter moved")
		}
		a, b := color.RGBA{on.Pix[i], on.Pix[i+1], on.Pix[i+2], on.Pix[i+3]}, color.RGBA{off.Pix[i], off.Pix[i+1], off.Pix[i+2], off.Pix[i+3]}
		if a != b {
			diff++
		}
		if red(a) {
			redOn++
		}
		if red(b) {
			redOff++
		}
	}
	if diff < 40 || redOn < 40 {
		t.Fatalf("the letter with blood has no splashes to take away (%d pixels differ, %d dark red)", diff, redOn)
	}
	if redOff*4 > redOn {
		t.Errorf("blood off: the letter still has %d dark red pixels (%d with blood)", redOff, redOn)
	}
}

// bloodOn() is asked only where things are painted (and by the settings): never by the simulation of the party.
func TestBloodSwitchOnlyInDrawing(t *testing.T) {
	allowed := map[string]bool{
		"blood_switch.go": true, "blood_ambient.go": true, "edgeblood.go": true, "menu_blood.go": true, "settings.go": true, "settings_left.go": true,
		"hell_level.go": true, "hell_fall.go": true, "newspaper_wear.go": true, "invite_wear.go": true, "rex.go": true,
		"bedroom.go": true, "interlude.go": true, // the dead window party and the flashbacks (drawing only)
		"main.go": true, // the -noblood flag
	}
	files, _ := globSrc("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, _ := readSrcOrDie(f)
		if (bytes.Contains(src, []byte("bloodOn()")) || bytes.Contains(src, []byte("bloodPref"))) && !allowed[f] {
			t.Errorf("%s asks the blood switch: only the drawing may (add it to the list if it only draws)", f)
		}
	}
	draw, _ := readSrcOrDie("draw.go")
	if !bytes.Contains(draw, []byte("bloodSkipDecal(d.kind)")) || !bytes.Contains(draw, []byte("bloodSkipPart(pt.col, pt.grav)")) {
		t.Error("the party drawing does not ask the blood switch for its decals and particles")
	}
	// rex.go asks only where the flying pieces are queued to be drawn, never where they are made or moved
	rex, _ := readSrcOrDie("rex.go")
	if n := bytes.Count(rex, []byte("bloodOn()")); n != 1 {
		t.Errorf("rex.go asks the blood switch %d times, want 1 (jurassicItems)", n)
	}
	// every burst of the blood colour in the game is one the switch knows
	if !bloodParticle(rgb(0xb01818), 200) || !bloodParticle(rgb(0xb01818), 240) || bloodParticle(rgb(0xb01819), 200) {
		t.Error("the blood colour of the bursts")
	}
}

// The dead guests of the bedroom window and the flashbacks of the interludes draw blood only with the switch on.
func TestBloodSwitchWindowAndFlashbacks(t *testing.T) {
	bloodSwitchFor(t, true)
	isRed := func(c color.RGBA) bool { return int(c.R) > int(c.G)+40 && int(c.R) > int(c.B)+40 }
	count := func() (red, all int) {
		fr := func(x, y, w, h float64, c color.RGBA) {
			all++
			if isRed(c) {
				red++
			}
		}
		fe := func(x, y, rx, ry float64, c color.RGBA) { all++ }
		for i := 0; i < 6; i++ {
			bodyDead(fr, fe, 100, 100, i, rgb(0x4060a0))
		}
		return
	}
	redOn, allOn := count()
	bloodPrefSet(false)
	redOff, allOff := count()
	if redOn == 0 || allOn <= allOff {
		t.Fatalf("the dead window guests with blood: %d red of %d, without: %d of %d", redOn, allOn, redOff, allOff)
	}
	if redOff != 0 {
		t.Errorf("blood off: the dead window guests still draw %d red pieces", redOff)
	}
	if allOff == 0 {
		t.Error("blood off: the bodies of the window guests vanished too")
	}
	// the flashbacks cannot be rendered headless (buildFlashback reads pixels of the screen): the source is checked, the
	// pools and splashes are drawn only under the switch and the dice are thrown before it
	src, _ := readSrcOrDie("interlude.go")
	for _, want := range []string{
		"drawBlood := bloodOn()",
		"if drawBlood {\n\t\t\tfilledEllipse(m, p.X, p.Y+3, r, r*0.55,",
		"d := r * (0.8 + rng.Float64()*1.3)\n\t\t\tif drawBlood {\n\t\t\t\tfillRect(m,",
	} {
		if !bytes.Contains(src, []byte(want)) {
			t.Errorf("interlude.go: the blood of the flashbacks is not under the switch (missing %q)", want)
		}
	}
}
