package game

import "testing"

// the balloons of the two sleepers keep 6 px of paper over the first line and under the last one (the second line of
// "silence... sure it's not a trap?" used to touch the bottom edge), in both languages and for every sentence they say
func TestMenuBubblePadding(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for tier := 0; tier <= tierGold; tier++ {
			for i := 0; i < 2; i++ {
				for tm := 0.0; tm < 400; tm += 1.7 { // the sentences change with the time
					bubbleReqs = bubbleReqs[:0]
					g.time = tm
					g.menuSay(i, 300, 300, 0)
					r := &bubbleReqs[len(bubbleReqs)-1]
					l := r.lines
					n := float64(len(r.lines))
					top := r.pad + fontInkTop
					bottom := r.h - (r.pad + (n-1)*bubLineH + 14) // ink rows 3..13 plus the shadow row
					if top < 6 || bottom < 6 {
						t.Errorf("[%s] t=%.1f %q: margins top %.0f bottom %.0f (need >= 6)", lang, tm, l, top, bottom)
					}
				}
			}
		}
	}
	bubbleReqs = bubbleReqs[:0]
}
