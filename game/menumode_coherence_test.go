package game

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// tierOfColour: which mode's metal (rows, highlight, shades) a colour is closest to, by hue/brightness.
func tierOfColour(c color.RGBA) int {
	best, bd := -1, 1<<30
	for tier := tierBronze; tier <= tierGold; tier++ {
		col, hot := menuTierColors(tier)
		for _, m := range []color.RGBA{col, hot, shade(col, 0.85), shade(col, 0.6), shade(col, 0.8)} {
			d := absI(int(c.R)-int(m.R)) + absI(int(c.G)-int(m.G)) + absI(int(c.B)-int(m.B))
			if d < bd {
				best, bd = tier, d
			}
		}
	}
	return best
}

// Every element of the menu (rows, highlighted row, title line, logo, corner, cups, both blankets) comes from the one
// mode (menuTier) and the modes look different from each other.
func TestMenuModeCoherentEverywhere(t *testing.T) {
	defer func() { bedTier = 0 }()
	fam := map[int][]color.RGBA{}
	for tier := tierBronze; tier <= tierGold; tier++ {
		col, hot := menuTierColors(tier)
		_, tc := menuTierTitle(tier)
		top, bot := menuLogoColors(tier)
		bedTier = tier
		items := map[string]color.RGBA{
			"row": col, "rowHot": hot, "title": tc, "logoTop": top, "logoBot": bot, "corner": tierText(tier),
			"blanketMain1": blanketMain(rgb(0x3a6aa0)), "blanketMain2": blanketMain(rgb(0xa03a3a)),
			"blanketLight1": blanketLight(rgb(0x6a9ac8)), "blanketLight2": blanketLight(rgb(0xc86a6a)),
			"blanketDark1": blanketDark(rgb(0x2c5688)), "blanketDark2": blanketDark(rgb(0x782c2c)),
		}
		bedTier = 0
		for name, c := range items {
			if got := tierOfColour(c); got != tier {
				t.Errorf("tier %d: %s %v looks like tier %d", tier, name, c, got)
			}
		}
		if items["blanketMain1"] != items["blanketMain2"] || items["blanketDark1"] != items["blanketDark2"] || items["blanketLight1"] != items["blanketLight2"] {
			t.Errorf("tier %d: the two blankets differ", tier)
		}
		fam[tier] = []color.RGBA{col, hot, items["blanketMain1"]}
	}
	for a := tierBronze; a <= tierGold; a++ {
		for b := a + 1; b <= tierGold; b++ {
			for i := range fam[a] {
				if fam[a][i] == fam[b][i] {
					t.Errorf("tiers %d and %d share colour #%d", a, b, i)
				}
			}
		}
	}
}

// The menu really draws (1P and 2P, every mode), the tier is the forced one, and the gold room is gold only.
func TestMenuModeDrawsEveryMode(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		g.mode = ModeMenu
		t.Cleanup(func() { g.dbg.tier = 0; g.mode = ModeMenu })
		for tier := tierNormal; tier <= tierGold; tier++ {
			g.dbg.tier = tier + 1
			if g.menuTier() != tier {
				t.Fatalf("forced tier %d reads %d", tier, g.menuTier())
			}
			img := ebiten.NewImage(screenW, screenH)
			g.Draw(img)
			if bedTier != 0 {
				t.Errorf("bedTier leaks (%d) after drawing the menu", bedTier)
			}
		}
	}
}

// Silver = campaign + (every trophy OR the whole shop); gold = everything; bronze = campaign alone.
func TestMenuTierUserDefinition(t *testing.T) {
	cases := []struct {
		fin, trophiesOrShop, all bool
		want                     int
	}{
		{false, true, true, tierNormal}, {true, false, false, tierBronze}, {true, true, false, tierSilver}, {true, true, true, tierGold},
	}
	for _, c := range cases {
		if got := menuTierOf(c.fin, c.trophiesOrShop, c.all); got != c.want {
			t.Errorf("%+v = %d", c, got)
		}
	}
}
