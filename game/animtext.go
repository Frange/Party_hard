package game

import "github.com/hajimehoshi/ebiten/v2"

// animtext.go (v1.9.208): "in an animation only ONE text at a time". Every reading text of an animation (the caption at the foot
// of the picture, a comic balloon, a banner with words) tells animNote that it is on the screen; the tests of
// animtext_test.go draw every animation frame by frame with animTextRec set and check that no frame holds two of them.
// Outside the tests animTextRec is nil and animNote does nothing.

// animHit: one text that is visible in the frame being drawn.
type animHit struct{ kind, text string }

// animTextRec: where the texts of the frame are noted (nil = nobody listens).
var animTextRec *[]animHit

func animNote(kind, text string) {
	animCount()
	animRec(kind, text)
}

// animTick / animN: how many texts of an animation were drawn in the current engine tick (the top "Murrey: ..." line steps
// aside when there is one, see murfx_tips.go). Unlike animTextRec this works outside the tests too.
var (
	animTick int64 = -1
	animN    int
)

func animCount() {
	if tk := ebiten.Tick(); tk != animTick {
		animTick, animN = tk, 0
	}
	animN++
}

// animBusy: a balloon or a caption of the animation is on the screen in this tick.
func animBusy() bool { return animTick == ebiten.Tick() && animN > 0 }

// animRec: tells the test recorder only (it does not count as a text that blocks the others).
func animRec(kind, text string) {
	if animTextRec != nil && text != "" {
		*animTextRec = append(*animTextRec, animHit{kind, text})
	}
}

// ---------------------------------------------------------------------------
// The caption bar steps aside for the balloons (v1.9.208). The owner: "in the animations there is only one text at a time: the
// conversation and the actions or events were two different texts and there was no time to read both".
//
// A balloon (somebody talks) always wins: the caption bar is empty while one is on. And a caption is only shown when it has a
// clear stretch long enough to read it (readNeed, in real seconds of the scene's clock): otherwise it stays hidden altogether, it
// never flashes for a moment. The function is stateless: it only looks at the caption function and at the balloon windows of the
// scene, so the readtime and animtext tests can walk it exactly as the screen does.
// ---------------------------------------------------------------------------

const animStep = 0.02 // seconds of the timeline between two looks

// animCap: the caption of the timeline second t (cap) once the balloons (on) are taken out. end is the length of the scene.
func animCap(t, end float64, clk twoClock, cap func(float64) string, on func(float64) bool) string {
	s := cap(t)
	if s == "" || on(t) {
		return ""
	}
	pa, pb := t, t // the window of the phrase
	for pa-animStep >= 0 && cap(pa-animStep) == s {
		pa -= animStep
	}
	for pb+animStep < end && cap(pb+animStep) == s {
		pb += animStep
	}
	need := readNeed(s) + 0.05
	bestA, bestB, bestLen := 0.0, 0.0, -1.0
	start, open := 0.0, false
	for x := pa; x <= pb+animStep/2; x += animStep {
		if !on(x) && x <= pb {
			if !open {
				start, open = x, true
			}
			continue
		}
		if open {
			if l := clk.span(start, x); l > bestLen {
				bestA, bestB, bestLen = start, x, l
			}
			open = false
		}
	}
	if open {
		if l := clk.span(start, pb+animStep); l > bestLen {
			bestA, bestB, bestLen = start, pb+animStep, l
		}
	}
	if bestLen < need || t < bestA-1e-9 || t >= bestB {
		return ""
	}
	return s
}

// slotOn: a balloon table is on at second t.
func slotOn(tab []saySlot, t float64) bool {
	_, ok := saySlotAt(tab, t)
	return ok
}
