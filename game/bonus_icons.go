package game

import "github.com/hajimehoshi/ebiten/v2"

// The 12x12 pictures of the three bonus parties in the party list (as maze_icon.go): WALLY (a crowd of identical heads and one
// red one), the ROYALE (crossed swords on a crowd) and ALL AGAINST YOU (a red target with a ring of angry dots).
var bonusIconRows = map[string][12]string{
	wallyIcon: {
		"............",
		".bb.bb.bb.b.",
		".bb.bb.bb.b.",
		"............",
		".bb.bb.rr.b.",
		".bb.bb.rr.b.",
		"............",
		".bb.bb.bb.b.",
		".bb.bb.bb.b.",
		"............",
		".bb.bb.bb.b.",
		".bb.bb.bb.b.",
	},
	royaleIcon: {
		"w..........w",
		".w........w.",
		"..w..yy..w..",
		"...w.yy.w...",
		"....wyyw....",
		".....ww.....",
		".....ww.....",
		"....w..w....",
		"...w.rr.w...",
		"..w..rr..w..",
		".w........w.",
		"w..........w",
	},
	huntedIcon: {
		"o....oo....o",
		".o........o.",
		"..rrrrrrrr..",
		"..r......r..",
		".or.rrrr.ro.",
		".or.r..r.ro.",
		".or.r..r.ro.",
		".or.rrrr.ro.",
		"..r......r..",
		"..rrrrrrrr..",
		".o........o.",
		"o....oo....o",
	},
}

var bonusIconCols = map[string]map[byte]uint32{
	wallyIcon:  {'b': 0x6a8ad8, 'r': 0xe83a58},
	royaleIcon: {'w': 0xd8d8e8, 'y': 0xf0d85a, 'r': 0xe83a58},
	huntedIcon: {'r': 0xe83a58, 'o': 0xf0a030},
}

func init() {
	for _, ic := range []string{wallyIcon, royaleIcon, huntedIcon} {
		ic := ic
		levelIconArt[ic] = func(dst *ebiten.Image, x, y float64, dim bool) { drawBonusIcon(dst, ic, x, y, dim) }
	}
	levelIconColors[wallyIcon], levelIconColors[royaleIcon], levelIconColors[huntedIcon] = 0x6a8ad8, 0xd8d8e8, 0xe83a58
}

func drawBonusIcon(dst *ebiten.Image, ic string, x, y float64, dim bool) {
	fillRect(dst, x, y, 14, 14, rgb(0x0a0a10))
	cols := bonusIconCols[ic]
	for r, row := range bonusIconRows[ic] {
		for i := 0; i < len(row); i++ {
			v, ok := cols[row[i]]
			if !ok {
				continue
			}
			c := rgb(v)
			if dim {
				c = shade(c, 0.4)
			}
			fillRect(dst, x+1+float64(i), y+1+float64(r), 1, 1, c)
		}
	}
}
