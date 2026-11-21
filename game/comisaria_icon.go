package game

import "github.com/hajimehoshi/ebiten/v2"

// The 14x14 picture of the COMISARÍA in the list of parties (draw.go drawLevelIcon, levelIconArt in italy_icon.go): the
// red and blue lights of a patrol car over the brick front of the station, its navy sign with a gold badge, the windows
// and the door. n night, R red light, B blue light, g grey roof, b brick, s sign (navy), Y badge, w window, d door.
var comisariaIconRows = [12]string{
	"nnnRRnnBBnnn",
	"nnnRRnnBBnnn",
	"gggggggggggg",
	"bwwbbwwbbwwb",
	"bwwbbwwbbwwb",
	"bbbbbbbbbbbb",
	"bssssYsssssb",
	"bssssYsssssb",
	"bwwbbddbbwwb",
	"bwwbbddbbwwb",
	"bbbbbddbbbbb",
	"gggggggggggg",
}

var comisariaIconCols = map[byte]uint32{
	'n': 0x141a30, 'R': 0xe02a2a, 'B': 0x2a5ae8, 'g': 0xb8bcc4, 'b': 0xa84a34, 's': 0x26304e, 'Y': 0xf0c020,
	'w': 0x5ab8c4, 'd': 0x3a2420,
}

func init() {
	levelIconArt[comIcon] = drawComisariaIcon
}

func drawComisariaIcon(dst *ebiten.Image, x, y float64, dim bool) {
	fillRect(dst, x, y, 14, 14, rgb(0x0a0a10))
	for r, row := range comisariaIconRows {
		for i := 0; i < len(row); i++ {
			c := rgb(comisariaIconCols[row[i]])
			if dim {
				c = shade(c, 0.4)
			}
			fillRect(dst, x+1+float64(i), y+1+float64(r), 1, 1, c)
		}
	}
}
