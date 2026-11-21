package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- nobody lies dead before the parties are finished (v1.9.1) ---------------------------------------------------
// The intro, the preludes, the arrival and the non-flashback interludes come before (or without) the player's kills: no
// body, pool of blood or dead window party may be drawn there, whatever the save says (a finished save made the intro's
// window party lie dead).

func TestIntroNeverShowsDeadWindowParty(t *testing.T) {
	g := animGame(t)
	oTwo := dbgTwoPlayers
	t.Cleanup(func() { dbgTwoPlayers = oTwo; g.dbg.tier = 0 })
	if got := func() int {
		g.mode = ModeIntro
		defer func() { g.mode = ModeMenu }()
		g.dbg.tier = tierGold + 1
		return g.bedTier()
	}(); got != tierNormal {
		t.Fatalf("bedTier in the intro = %d, want normal", got)
	}
	g.mode = ModeMenu
	g.dbg.tier = tierBronze + 1
	if g.bedTier() != tierBronze {
		t.Fatal("outside the intro the bedroom must keep following the menu mode")
	}
	ts := []float64{1, 6, 12, 15.5, inBurst - 0.5, inBurst + 1, inBurst + 3, 18, inStandUp + 1, inWalk0 + 1, 30}
	for _, two := range []bool{false, true} {
		dbgTwoPlayers = two
		for _, tier := range []int{tierNormal, tierBronze, tierSilver, tierGold} {
			g.dbg.tier = tier + 1
			g.startIntro()
			g.mode = ModeIntro
			scr := ebiten.NewImage(screenW, screenH)
			bodyDeadDrawn = 0
			for _, tt := range ts {
				g.intro.t = tt
				g.introRoom(scr, g.intro)
			}
			if bodyDeadDrawn != 0 {
				t.Fatalf("two=%v tier=%d: the intro drew %d dead window guests", two, tier, bodyDeadDrawn)
			}
			g.intro, g.mode = nil, ModeMenu
		}
	}
}

// The code of the pre-final animations must not call a body drawing at all (the flashbacks of interlude.go are of parties
// the player has already won: allowed, and they are the only ones).
func TestPreFinalAnimationsDrawNoBodies(t *testing.T) {
	banned := []string{"bodyDead(", ".lying(", "spawnBody", "drawBody", "windowPartyDead("}
	for _, f := range []string{"intro.go", "intro2p.go", "prelude.go", "arrival.go", "arrival_travel.go", "arrivals.go",
		"interlude_boat.go", "interlude_balloon.go", "interlude_rocket.go", "interlude_rocket_fly.go", "interlude_rocket2p.go", "interlude2p.go"} {
		b, err := readSrcOrDie(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, ln := range strings.Split(string(b), "\n") {
			if c := strings.Index(ln, "//"); c >= 0 {
				ln = ln[:c]
			}
			for _, w := range banned {
				if strings.Contains(ln, w) {
					t.Errorf("%s:%d draws a body (%s) in an animation that comes before the endings", f, i+1, w)
				}
			}
		}
	}
	// the bedroom of the intro is always the normal one
	b, _ := readSrcOrDie("bedroom.go")
	if strings.Contains(string(b), "windowPartyDead(false, g.menuTier()") {
		t.Error("bedroom.go must go through bedTier(), not menuTier(), for the window party")
	}
}

// control: the menu bedroom of a finished save DOES lie dead (so the counter above can fail).
func TestBedroomWindowDeadAfterStoryOnly(t *testing.T) {
	g := animGame(t)
	t.Cleanup(func() { g.dbg.tier = 0 })
	scr := ebiten.NewImage(screenW, screenH)
	for tier, want := range map[int]bool{tierNormal: false, tierBronze: true, tierGold: true} {
		g.dbg.tier = tier + 1
		g.mode = ModeMenu
		bodyDeadDrawn = 0
		g.drawBedroom(scr)
		if (bodyDeadDrawn > 0) != want {
			t.Errorf("tier %d: dead guests drawn=%d, want dead=%v", tier, bodyDeadDrawn, want)
		}
	}
}
