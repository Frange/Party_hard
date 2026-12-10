package game

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestSleeperLinesPerTier(t *testing.T) {
	snapshotLang(t)
	seen := map[string]int{}
	for tier := tierBronze; tier <= tierGold; tier++ {
		ls := sleeperLinesFor(tier, true)
		if len(ls) < 4 {
			t.Errorf("tier %d: only %d lines", tier, len(ls))
		}
		for _, l := range ls {
			if prev, ok := seen[l]; ok {
				t.Errorf("%q shared by tiers %d and %d", l, prev, tier)
			}
			seen[l] = tier
			if len([]rune(l)) > 40 {
				t.Errorf("%q too long", l)
			}
			uiLang = "en"
			if tr(l) == l {
				t.Errorf("%q has no English text", l)
			}
			uiLang = "es"
		}
	}
	if &sleeperLinesFor(tierGold, false)[0] != &sleeperLines[0] {
		t.Error("a live party keeps the classic complaints")
	}
}

func TestMenuTwoLinesPerTier(t *testing.T) {
	snapshotLang(t)
	seen := map[string]bool{}
	for tier := tierBronze; tier <= tierGold; tier++ {
		for i := 0; i < 2; i++ {
			for _, l := range menuTwoLinesByTier[tier][i] {
				if seen[l] {
					t.Errorf("%q repeated", l)
				}
				seen[l] = true
				uiLang = "en"
				if tr(l) == l {
					t.Errorf("%q has no English", l)
				}
				uiLang = "es"
			}
		}
		for tt := 0.0; tt < 200; tt += 0.5 {
			if menuLineTier(0, tt, tier, true) == menuLineTier(1, tt, tier, true) {
				t.Fatalf("tier %d t=%.1f: both say the same", tier, tt)
			}
		}
	}
	if menuLineTier(0, 5, tierGold, false) != menuLine(0, 5) {
		t.Error("live party keeps old lines")
	}
}

// every complaint of every tier, 1 and 2 players, ES and EN, drawn in the menu: it stays on screen, clear of the list
// texts, and (with PH_SHOTDIR set) the frames are saved as PNG for a look.
func TestMenuTierLinesLayout(t *testing.T) {
	snapshotLang(t)
	snapshotGlobals(t)
	pinDice(t, 5)
	prevOff := vipOff
	t.Cleanup(func() { vipOff = prevOff })
	vipOff = true
	drawn := map[string]int{} // the 2P balloons are gated by the bubble manager's clock: counted over both languages
	defer func() {
		for tier := tierBronze; tier <= tierGold; tier++ {
			for _, two := range []bool{false, true} {
				if drawn[fmt.Sprint(tier, two)] == 0 {
					t.Errorf("tier %d two=%v: no complaint was ever drawn", tier, two)
				}
			}
		}
	}()
	for _, lang := range []string{"es", "en"} {
		for tier := tierBronze; tier <= tierGold; tier++ {
			for _, two := range []bool{false, true} {
				g := auditGame(t)
				auditReset(g)
				t.Cleanup(func() { auditReset(g); g.mode = ModeMenu })
				gameLang, editorLang, uiLang = lang, lang, lang
				twoPlayerMode = two
				g.loadLevel(0)
				g.lvl.graded = true
				g.mode = ModeMenu
				g.dbg.tier = tier + 1
				t.Cleanup(func() { g.dbg.tier = 0 })
				seen := map[string]bool{}
				for step := 0; step < 160 && len(seen) < 6; step++ {
					g.time = 3 + float64(step)*0.85
					img := ebiten.NewImage(screenW, screenH)
					for k := 0; k < 12 && two; k++ { // the 2P bubble manager fades a balloon in over several frames
						g.Draw(img)
					}
					textRec = &textRecorder{}
					g.Draw(img)
					var list []textRect
					for _, r := range textRec.texts {
						list = append(list, r)
					}
					textRec = nil
					for _, r := range list {
						for _, l := range sleeperLinesFor(tier, true) {
							if two {
								break
							}
							if r.s == tr(l) {
								seen[r.s] = true
								checkLineBox(t, lang, tier, two, r, list)
							}
						}
						for i := 0; i < 2; i++ {
							for _, l := range menuTwoLinesByTier[tier][i] {
								if two && r.s == tr(l) {
									seen[r.s] = true
									checkLineBox(t, lang, tier, two, r, list)
								}
							}
						}
					}
					img.Deallocate()
				}
				drawn[fmt.Sprint(tier, two)] += len(seen)
			}
		}
	}
}

func checkLineBox(t *testing.T, lang string, tier int, two bool, r textRect, all []textRect) {
	ax0, ay0, ax1, ay1 := r.ink()
	if ax0 < 8 || ax1 > screenW-4 || ay0 < 4 {
		t.Errorf("[%s tier %d two=%v] %q leaves the screen (%.0f..%.0f, y %.0f)", lang, tier, two, r.s, ax0, ax1, ay0)
	}
	for _, o := range all {
		if o.s == r.s || o.s == "Z" || o.s == "3:47" {
			continue
		}
		bx0, by0, bx1, by1 := o.ink()
		if ax1 > bx0 && ax0 < bx1 && ay1 > by0 && ay0 < by1 {
			t.Errorf("[%s tier %d two=%v] %q overlaps %q", lang, tier, two, r.s, o.s)
		}
	}
}

// every mode (bronze, silver, gold) has its own colours (rows, small letters, blanket) and its own phrases.
func TestMenuModesAreAllDistinct(t *testing.T) {
	snapshotLang(t)
	cols := map[uint32]int{}
	for tier := tierNormal; tier <= tierGold; tier++ {
		c, h := menuTierColors(tier)
		for _, k := range []uint32{uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B), uint32(h.R)<<16 | uint32(h.G)<<8 | uint32(h.B)} {
			if prev, ok := cols[k]; ok {
				t.Errorf("tier %d shares a row colour with tier %d", tier, prev)
			}
			cols[k] = tier
		}
	}
	seen := map[[4]uint8]int{}
	for tier := tierNormal; tier <= tierGold; tier++ {
		bedTier = tier
		b := blanketMain(rgb(0x3a6aa0))
		bedTier = 0
		k := [4]uint8{b.R, b.G, b.B, 0}
		if prev, ok := seen[k]; ok {
			t.Errorf("tier %d has the blanket of tier %d", tier, prev)
		}
		seen[k] = tier
		if tier > tierNormal {
			if tierText(tier) == tierText(tier-1) {
				t.Errorf("tier %d small letters equal to the previous tier", tier)
			}
		}
	}
	if blanketMain(rgb(0x010203)) != rgb(0x010203) {
		t.Error("outside the menu the blanket keeps its colour")
	}
	for tier, want := range map[string]int{"normal": tierNormal, "bronce": tierBronze, "PLATA": tierSilver, "gold": tierGold} {
		if got, ok := parseMenuMode(tier); !ok || got != want {
			t.Errorf("-menumode %s = %d,%v", tier, got, ok)
		}
	}
	if _, ok := parseMenuMode("plomo"); ok {
		t.Error("unknown modes are ignored")
	}
}

// the trophy case keeps its distance: 16 px from the edge, 12 px from the window and from the COMPLETADO box (4 lines in
// English, the tallest), and inside the room of the right column.
func TestMenuCaseMargins(t *testing.T) {
	x, y, w, h := menuCaseRect()
	if x+w > screenW-16 {
		t.Errorf("case reaches x=%.0f", x+w)
	}
	if x-696 < 12 { // right edge of the window frame (bedroom.go: 552-212+356)
		t.Errorf("case %.0f px from the window", x-696)
	}
	complBottom := complY - 3 + complPitch + 4 // (one line since v1.9.207)
	if y-complBottom < 12 {
		t.Errorf("case %.0f px under the COMPLETADO box", y-complBottom)
	}
	if y+h+12 > menuBedTop {
		t.Errorf("case bottom %.0f too close to the headboards at %.0f", y+h, menuBedTop)
	}
}
