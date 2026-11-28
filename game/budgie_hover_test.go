package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.1: "the pointer over the budgie does nothing". Cause: the greeting was taken (and its 3 s silence started) but the bubble was
// dropped on the perches with no free band above them (the frame at the top right, the showcase): 0 of 14 phrases fitted there.

// every phrase fits somewhere beside every perch, 16 px inside the screen and clear of Ko-fi, the tribute and the panels
func TestBudgieGreetingFitsEveryPerch(t *testing.T) {
	g := auditGame(t)
	pl, pu := twoPlayerMode, uiLang
	t.Cleanup(func() { twoPlayerMode, uiLang = pl, pu; auditReset(g) })
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, two := range []bool{false, true} {
			for _, mur := range []bool{false, true} {
				auditReset(g)
				twoPlayerMode = two
				g.mode = ModeMenu
				g.murray = murrayOffer{iconForce: mur}
				kx, ky, kw, kh := g.kofiRect()
				tx, ty, tw, th, _ := g.tributeRect()
				for _, sp := range budgieSpots(two) {
					for _, p := range murfxBudHello {
						bx, by, bw, bh, _, ok := g.murfxBudBubbleRect(sp.x, sp.y, pickLang(p))
						if !ok {
							t.Errorf("%s two=%v murrey=%v %s %q: no place for the bubble", lang, two, mur, sp.name, p[0])
							continue
						}
						if bx < 16 || by < 16 || bx+bw > float64(screenW)-16 || by+bh > float64(screenH)-16 {
							t.Errorf("%s %s %q: bubble %v,%v %vx%v less than 16 px from the edge", lang, sp.name, p[0], bx, by, bw, bh)
						}
						for _, o := range [][4]float64{{kx, ky, kw, kh}, {tx, ty, tw, th}} {
							if bx < o[0]+o[2]+8 && bx+bw+8 > o[0] && by < o[1]+o[3]+8 && by+bh+8 > o[1] {
								t.Errorf("%s %s %q: bubble touches Ko-fi or the tribute", lang, sp.name, p[0])
							}
						}
					}
				}
			}
		}
	}
}

// the real draw path (drawBudgieLate -> drawBudgie -> greeting), the pointer put on the bird where it is drawn: in every mode of
// the menu, 1P and 2P, with and without Murrey, a phrase comes and is placed; without the pointer nothing; never twice in a row.
func TestBudgieHoverEveryMenuMode(t *testing.T) {
	g := auditGame(t)
	// the gag that plays in the room (one where the budgie itself talks silences the pointer greeting) comes from bedSeed() = bedDice, which
	// nobody pinned: it was a new random room every run ("fails one run in N", worse with -shuffle). Pinned: the same room every run.
	pinDice(t, 5)
	pl := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = pl; g.dbg.tier = 0; g.murray = murrayOffer{}; auditReset(g) })
	img := ebiten.NewImage(screenW, screenH)
	for tier := 0; tier < 4; tier++ {
		for _, two := range []bool{false, true} {
			for _, mur := range []bool{false, true} {
				auditReset(g)
				twoPlayerMode = two
				g.mode = ModeMenu
				g.dbg.tier = tier + 1
				g.murray = murrayOffer{iconForce: mur}
				bedSceneBird, gagNowID = false, -1
				g.time += 100
				// no pointer: silence
				budCursor = func() (int, int) { return 5, 5 }
				for f := 0; f < 20; f++ {
					g.time += 1.0 / 60
					g.Draw(img)
					if murfxBudSpeaking(g.time) && murfxBud.hoverNext > 0 {
						t.Fatalf("tier %d two=%v murrey=%v: greeted without the pointer", tier, two, mur)
					}
				}
				budCursor = func() (int, int) { return int(murfxBudPos.X), int(murfxBudPos.Y) - 5 }
				got := false
				for f := 0; f < 90 && !got; f++ {
					g.time += 1.0 / 60
					g.Draw(img)
					if murfxBudSpeaking(g.time) && murfxBud.hoverNext > 0 {
						got = true
						if _, _, _, _, _, ok := g.murfxBudBubbleRect(murfxBudPos.X, murfxBudPos.Y, pickLang(murfxBud.txt)); !ok {
							t.Errorf("tier %d two=%v murrey=%v: the bubble has no place at %v", tier, two, mur, murfxBudPos)
						}
					}
				}
				if !got {
					t.Fatalf("tier %d two=%v murrey=%v: nothing with the pointer on the bird (pos %v maytalk %v gag %d until %.1f t %.1f init %v hoverNext %.1f)", tier, two, mur, murfxBudPos, g.murfxBudMayTalk(), gagNowID, murfxBud.until, g.time, murfxBud.init, murfxBud.hoverNext)
				}
				// the cooldown: the pointer stays, no new phrase inside the 3 s after the bubble
				until, first := murfxBud.until, murfxBud.txt
				for g.time < until+murfxBudHoverGap-0.2 {
					g.time += 1.0 / 20
					g.Draw(img)
					if murfxBud.txt != first && murfxBud.until != until {
						t.Fatalf("tier %d: repeated inside the cooldown", tier)
					}
				}
			}
		}
	}
}

// the pointer a little outside the picture still counts (10 px of margin), far away it does not
func TestBudgieHoverMargin(t *testing.T) {
	t.Cleanup(func() { budCursor = ebiten.CursorPosition })
	budCursor = func() (int, int) { return 500 + 9 + 10 - 1, 100 }
	if !murfxBudHover(500, 100) {
		t.Error("10 px of margin missing")
	}
	budCursor = func() (int, int) { return 500 + 9 + 10 + 3, 100 }
	if murfxBudHover(500, 100) {
		t.Error("too generous")
	}
}
