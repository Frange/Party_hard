package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The wind-up marks of hell in YELLOW (v1.9.206). The floor of hell is reddish, so the old red marks were lost on it; the
// warning is now a bright yellow with a yellow-white edge (and a dark line under it), clearly apart from the red/orange
// of the blow itself (flames, sparks). Times, sizes and damage are untouched: only the colour and the contrast changed.
// The marks are drawn below the characters (drawItem at a negative Y) and never over banners or the HUD.
// ---------------------------------------------------------------------------

var (
	hellWarnEdge  = rgb(0xffe61e) // the line of the mark
	hellWarnHot   = rgb(0xffffc8) // the pulse of the line just before the blow
	hellWarnFill  = rgb(0xffd000) // the filling (it grows with the wind-up)
	hellWarnShade = rgb(0x1c0400) // the dark line under the edge
)

// hellWarnFillA: the alpha of the filling at k (0..1 of the wind-up): never below 105 so the mark is seen from the first frame.
func hellWarnFillA(k float64) uint8 { return uint8(105 + 105*math.Max(0, math.Min(1, k))) }

// hellWarnEdgeA: the alpha of the line; a pulse that gets faster as the blow comes.
func hellWarnEdgeA(k float64) uint8 { return uint8(170 + 85*math.Max(0, math.Min(1, k))) }

// hellWarnEdgeCol: the colour of the line; it flashes to the hot white-yellow twice a second at the start and faster at the end.
func hellWarnEdgeCol(t, k float64) color.RGBA {
	if int(t*(6+10*math.Max(0, math.Min(1, k))))%2 == 0 {
		return alphaCol(hellWarnHot, 255)
	}
	return alphaCol(hellWarnEdge, hellWarnEdgeA(k))
}

// hellWarnDot: a 4x4 piece of the edge (2 px of line, the same of dark shade around it).
func hellWarnDot(dst *ebiten.Image, x, y float64, col color.RGBA) {
	fillRect(dst, x-2, y-2, 6, 6, alphaCol(hellWarnShade, 200))
	fillRect(dst, x-1, y-1, 4, 4, col)
}
