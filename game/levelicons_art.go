package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The 14x14 pictures of the parties that still had a flat colour swatch in the list of parties (draw.go drawLevelIcon,
// levelIconArt in italy_icon.go), plus the secret island and the ALEATORIO row (v1.6.x: every row has its own tiny
// picture). Each one is 12x12 pixels, one letter per pixel, inside a 1 px dark frame, like italy_icon.go.
type pixIcon struct {
	rows [12]string
	cols map[byte]uint32
}

// randomIcon: the icon of the ALEATORIO row (not a party: a die).
const randomIcon = "random"

var pixIcons = map[string]pixIcon{
	// HOUSE PARTY: a house at night, its windows lit pink and yellow, the lawn in front
	"house": {[12]string{
		"nnnnnnnnnnnn",
		"nnnnnRRnnnnn",
		"nnnnRRRRnnnn",
		"nnnRRRRRRnnn",
		"nnRRRRRRRRnn",
		"nRRRRRRRRRRn",
		"nnwwwwwwwwnn",
		"nnwYYwwPPwnn",
		"nnwYYwwPPwnn",
		"nnwwwddwwwnn",
		"nnwwwddwwwnn",
		"gggggggggggg",
	}, map[byte]uint32{'n': 0x161a34, 'R': 0xb04a30, 'w': 0xd8c8a0, 'Y': 0xf0d050, 'P': 0xff6ab0, 'd': 0x5a3420, 'g': 0x2a6a30}},
	// MIAMI BEACH: a palm tree against the pink sunset, the sun, the sea and the sand
	"beach": {[12]string{
		"pppppppppppp",
		"pLLLpppppppp",
		"LLLLLppppYYp",
		"LpTpLLpppYYp",
		"ppTppLpppppp",
		"pppTpppppppp",
		"pppTpppppppp",
		"ssssTsssssss",
		"ssssTsssssss",
		"wwwwTwwwwwww",
		"aaaaTaaaaaaa",
		"aaaaaaaaaaaa",
	}, map[byte]uint32{'p': 0xe0708a, 'L': 0x2a8a3a, 'T': 0x7a5030, 'Y': 0xffd040, 's': 0x2a9ad0, 'w': 0xe8f4f8, 'a': 0xe8c888}},
	// BANCO (icon "neon"): the columns and pediment of the bank with a gold coin on its frieze
	"neon": {[12]string{
		"nnnnnnnnnnnn",
		"nnnnnSSnnnnn",
		"nnnSSSSSSnnn",
		"nSSSSSSSSSSn",
		"nFFFFYYFFFFn",
		"nCiCiCCiCiCn",
		"nCiCiCCiCiCn",
		"nCiCiCCiCiCn",
		"nCiCiCCiCiCn",
		"SSSSSSSSSSSS",
		"ssssssssssss",
		"gggggggggggg",
	}, map[byte]uint32{'n': 0x141a30, 'S': 0xd8d4c8, 's': 0x9a968c, 'F': 0x8a8678, 'Y': 0xf0c020, 'C': 0xf0ece0, 'i': 0x2a2a3a, 'g': 0x4a4a52}},
	// PLAZA DE TOROS: the black head of a bull, its horns, over the red cape and the sand of the ring
	"bull": {[12]string{
		"RRRRRRRRRRRR",
		"HRRRRRRRRRRH",
		"HHRRRRRRRRHH",
		"RHHRRRRRRHHR",
		"RRHKKKKKKHRR",
		"RRKKKKKKKKRR",
		"RRKwKKKKwKRR",
		"RRRKKKKKKRRR",
		"RRRKKKKKKRRR",
		"RRRRKmmKRRRR",
		"RRRRKmmKRRRR",
		"YYYYYYYYYYYY",
	}, map[byte]uint32{'R': 0xb02020, 'H': 0xf0e8d0, 'K': 0x16121a, 'w': 0xf4f4f4, 'm': 0x5a5058, 'Y': 0xe8c060}},
	// CRUCERO NOCTURNO: the cruise ship at night, its funnel and lit portholes, the moon and the waves
	"boat": {[12]string{
		"nnnnnnnnnnMn",
		"nnnnnnnnnnnn",
		"nnnnRRnnnnnn",
		"nnnnRRnnnnnn",
		"nnnWWWWWWnnn",
		"nnWWyWWyWWnn",
		"nWWWWWWWWWWn",
		"WyWyWyWyWyWW",
		"HHHHHHHHHHHH",
		"sHHHHHHHHHss",
		"sswsssswssss",
		"ssssssssssss",
	}, map[byte]uint32{'n': 0x101632, 'M': 0xf4f0c0, 'R': 0xd03a30, 'W': 0xeef0f4, 'y': 0xf0d050, 'H': 0x1e3c7a, 's': 0x183a6a, 'w': 0x6ab0e0}},
	// PARQUE DE ATRACCIONES: the big wheel with its coloured cabins
	"funfair": {[12]string{
		"nnnnnnnnnnnn",
		"nnnnRWWYnnnn",
		"nnnWnnnnWnnn",
		"nnWnlnnlnWnn",
		"nnWnnllnnWnn",
		"nnBnnHHnnGnn",
		"nnWnnllnnWnn",
		"nnnWlnnlWnnn",
		"nnnnYWWRnnnn",
		"nnnnTnnTnnnn",
		"nnnTnnnnTnnn",
		"gggggggggggg",
	}, map[byte]uint32{'n': 0x1a1438, 'W': 0xe8e0f0, 'l': 0x8a80a0, 'H': 0xf0c040, 'R': 0xe03a3a, 'Y': 0xf0d040, 'B': 0x3a7ae8, 'G': 0x3ac860, 'T': 0x9a90b0, 'g': 0x2a5a30}},
	// ESTADIO: the floodlights, the stands full of people and the pitch with its halfway line and circle
	"stadium": {[12]string{
		"nnnnnnnnnnnn",
		"nLnnnnnnnnLn",
		"nlnnnnnnnnln",
		"SSSSSSSSSSSS",
		"ScdcdcdcdcdS",
		"SGGGGWGGGGGS",
		"SGGGWGWGGGGS",
		"SGGGGWGGGGGS",
		"SgggggWggggS",
		"ScdcdcdcdcdS",
		"SSSSSSSSSSSS",
		"nnnnnnnnnnnn",
	}, map[byte]uint32{'n': 0x121a30, 'L': 0xfff0a0, 'l': 0x8a8a9a, 'S': 0x6a6a7a, 'c': 0xe04a4a, 'd': 0xf0e060, 'G': 0x3aa040, 'g': 0x2e8a36, 'W': 0xf0f0f0}},
	// SKATE PARK: a pink skateboard flying over the half-pipe
	"skate": {[12]string{
		"nnnnnnnnnnnn",
		"nnnnnnnnnnnn",
		"nnnDDDDDDnnn",
		"nnnnwnnwnnnn",
		"nnnnnnnnnnnn",
		"CnnnnnnnnnnC",
		"CCnnnnnnnnCC",
		"CCCnnnnnnCCC",
		"CCCCnnnnCCCC",
		"CCCCCCCCCCCC",
		"cccccccccccc",
		"cccccccccccc",
	}, map[byte]uint32{'n': 0x183848, 'D': 0xe04080, 'w': 0xf0d040, 'C': 0xa8acb4, 'c': 0x7a7e88}},
	// CEMENTERIO: a tombstone with a cross under the full moon
	"grave": {[12]string{
		"nnnnnnnnnMMn",
		"nnnnnnnnnMMn",
		"nnnnnnnnnnnn",
		"nnnnGGGGnnnn",
		"nnnGGGGGGnnn",
		"nnnGGcGGGnnn",
		"nnnGcccGGnnn",
		"nnnGGcGGGnnn",
		"nnnGGcGGGnnn",
		"nnnGGGGGGnnn",
		"gggGGGGGGggg",
		"gggggggggggg",
	}, map[byte]uint32{'n': 0x2a1a44, 'M': 0xf0f0d0, 'G': 0x9a98a8, 'c': 0x4a4858, 'g': 0x2a4a2a}},
	// CIRCUITO DE NASHCAR: the chequered flag over the oval, a red car on the asphalt and the kerb
	"circuit": {[12]string{
		"nnnnnnnnnnnn",
		"PKWKWKWKWnnn",
		"PWKWKWKWKWnn",
		"PKWKWKWKWKnn",
		"PWKWKWKWKWnn",
		"PKWKWKWKWnnn",
		"Pnnnnnnnnnnn",
		"Pnnnnnnnnnnn",
		"AAAAAAAAAAAA",
		"AArrrAyyAyyA",
		"AAAAAAAAAAAA",
		"wrwrwrwrwrwr",
	}, map[byte]uint32{'n': 0x2a3a5a, 'P': 0xc0c0c8, 'K': 0x101014, 'W': 0xf4f4f4, 'A': 0x4a4a52, 'r': 0xe02a2a, 'y': 0xf0d040, 'w': 0xf4f4f4}},
	// ESTACIÓN DE ESQUÍ: the snowy peak and a red skier on the slope
	"snow": {[12]string{
		"ssssssssssss",
		"sssssWssssss",
		"ssssWWWsssss",
		"sssWWWWWssss",
		"sssmWmWmWsss",
		"ssmmmmmmmmss",
		"smmmmmmmmmms",
		"mmmmmmmmmmmm",
		"WWWWWWWWWWWW",
		"WWWWWrWWWWWW",
		"WWWWkkkWWWWW",
		"WWWWWWWWWWWW",
	}, map[byte]uint32{'s': 0x7ab0e0, 'W': 0xf4f8fc, 'm': 0x5a6a8a, 'r': 0xe02a2a, 'k': 0x2a2a3a}},
	// ROOFTOP PARTY: the city at night, a string of party lights and the railing of the roof
	"roof": {[12]string{
		"nnnnnnnnMnnn",
		"nBBnnnnnnnnn",
		"nByBnnBBBnnn",
		"nBBBnnByBnBB",
		"nByBBnBBBnBy",
		"nBBByBByBnBB",
		"rnynbnrnynbn",
		"nnnnnnnnnnnn",
		"hnhnhnhnhnhn",
		"hhhhhhhhhhhh",
		"FFFFFFFFFFFF",
		"FFvvFFFFFFFF",
	}, map[byte]uint32{'n': 0x0e1430, 'M': 0xf0f0d0, 'B': 0x3a4a78, 'y': 0xf0d050, 'r': 0xff4a6a, 'b': 0x4ab0ff, 'h': 0xb0b4c0, 'F': 0x5a5a64, 'v': 0x8a8a94}},
	// LAS VEGAS (icon "casino"): the neon sign with its chase lights and the star on top
	"casino": {[12]string{
		"nnnnnYnnnnnn",
		"nnnnYYYnnnnn",
		"nYWYWYWYWYWn",
		"nWRRRRRRRRYn",
		"nYRWWRRWWRWn",
		"nWRRRRRRRRYn",
		"nnYWYWYWYWnn",
		"nnnnnPPnnnnn",
		"nnnnnPPnnnnn",
		"nnnnnPPnnnnn",
		"kkkkkPPkkkkk",
		"kkkkkkkkkkkk",
	}, map[byte]uint32{'n': 0x1a1030, 'Y': 0xffd040, 'W': 0xf8f4f0, 'R': 0xd02a4a, 'P': 0x9a9aa8, 'k': 0x2a2a34}},
	// AUTOPISTA: the highway running to the horizon, its centre line and a red car
	"highway": {[12]string{
		"gggggAAggggg",
		"ggggAAAAgggg",
		"ggggAyyAgggg",
		"gggAAAAAAggg",
		"gggAAyyAAggg",
		"ggAAAAAAAAgg",
		"ggAAAyyAAAgg",
		"gAAAAAAAAAAg",
		"gAAAAyyAAAAg",
		"AArrAAAAAAAA",
		"AArrAyyAAAAA",
		"AAAAAAAAAAAA",
	}, map[byte]uint32{'g': 0x3a7a3a, 'A': 0x4a4a52, 'y': 0xf0d040, 'r': 0xe02a2a}},
	// ESTACIÓN DE TREN: the front of a red train, its windows and headlights, on the rails
	"train": {[12]string{
		"nnnnnnnnnnnn",
		"nnRRRRRRRRnn",
		"nRRRRRRRRRRn",
		"nRwwwRRwwwRn",
		"nRwwwRRwwwRn",
		"nRRRRRRRRRRn",
		"nRYRRRRRRYRn",
		"nRRRRRRRRRRn",
		"nnKKKKKKKKnn",
		"nnnKnnnnKnnn",
		"tTtttttttTtt",
		"tTtttttttTtt",
	}, map[byte]uint32{'n': 0x3a3448, 'R': 0xc0302a, 'w': 0x9ad0f0, 'Y': 0xfff0a0, 'K': 0x202024, 't': 0x6a5040, 'T': 0xc0c4cc}},
	// PISTA DE HOCKEY: two crossed sticks and the puck on the ice, the red line
	"hockey": {[12]string{
		"IIIIIIIIIIII",
		"IkIIIIIIIIkI",
		"IIkIIIIIIkII",
		"IIIkIIIIkIII",
		"IIIIkIIkIIII",
		"IIIIIkkIIIII",
		"RRRRRkkRRRRR",
		"IIIIkIIkIIII",
		"IIIkIIIIkIII",
		"IIkIIIIIIkII",
		"IbbIIPPIIbbI",
		"IIIIIIIIIIII",
	}, map[byte]uint32{'I': 0xdcecf8, 'k': 0x8a5a2a, 'b': 0x2a2a30, 'R': 0xd03030, 'P': 0x101014}},
	// DISCO SETENTERA: the mirror ball over the lit squares of the dance floor
	"disco70": {[12]string{
		"nnnnnlnnnnnn",
		"nnnnnlnnnWnn",
		"nnnSsSsSnnnn",
		"nnSsSsSsSnnn",
		"nnsSsSsSsnnn",
		"nnnsSsSsnnnn",
		"nnnnnnnnnnnn",
		"PPYYGGBBPPYY",
		"PPYYGGBBPPYY",
		"GGBBPPYYGGBB",
		"GGBBPPYYGGBB",
		"PPYYGGBBPPYY",
	}, map[byte]uint32{'n': 0x1a0e24, 'l': 0x8a8a9a, 'W': 0xffffff, 'S': 0xe8eaf4, 's': 0x8a90a8, 'P': 0xe04aa0, 'Y': 0xf0c030, 'G': 0x3ac870, 'B': 0x3a8ae8}},
	// ESTACIÓN ESPACIAL: the station with its solar panels among the stars, a planet below
	"station": {[12]string{
		"kkkkkkkwkkkk",
		"kwkkkkkkkkkk",
		"kkkkkSSkkkkk",
		"kPPPkSSkPPPk",
		"kPPPSSSSPPPk",
		"kPPPkSSkPPPk",
		"kkkkkSSkkkkw",
		"kkwkkkkkkkkk",
		"kkkkkkkkkOOO",
		"kkkkkkkkOOOO",
		"kkkkkkkOOOoO",
		"kkkkkkOOOOOO",
	}, map[byte]uint32{'k': 0x04060e, 'w': 0xe0e0f0, 'S': 0xd0d4dc, 'P': 0x2a5ac8, 'O': 0xd07a40, 'o': 0xa05a30}},
	// ISLA NUBLADA: a long-necked dinosaur on the green island over the sea
	"jurassic": {[12]string{
		"ssssssssssss",
		"ssssssssDDDs",
		"sssssssDDsss",
		"sssssssDssss",
		"ssssssDDssss",
		"ssDDDDDDssss",
		"sDDDDDDDDsss",
		"DDsDDDDDDsss",
		"sssDssDsDsss",
		"gggDggDgDggg",
		"gggggggggggg",
		"bbbbbbbbbbbb",
	}, map[byte]uint32{'s': 0x8ab0c8, 'D': 0x2a6a2a, 'g': 0x4aa040, 'b': 0x2a6ab0}},
	// ALEATORIO: a die showing five
	randomIcon: {[12]string{
		"nnnnnnnnnnnn",
		"nWWWWWWWWWWn",
		"nWkkWWWWkkWn",
		"nWkkWWWWkkWn",
		"nWWWWWWWWWWn",
		"nWWWWkkWWWWn",
		"nWWWWkkWWWWn",
		"nWWWWWWWWWWn",
		"nWkkWWWWkkWn",
		"nWkkWWWWkkWn",
		"nWWWWWWWWWWn",
		"nnnnnnnnnnnn",
	}, map[byte]uint32{'n': 0x0a0a10, 'W': 0xf4f0e8, 'k': 0xc02040}},
}

// pixIconImg: the drawn icons, made once (normal and dim): the list draws 27 of them every frame.
var pixIconImg = map[string]*ebiten.Image{}

func init() {
	for id := range pixIcons {
		id := id
		levelIconArt[id] = func(dst *ebiten.Image, x, y float64, dim bool) { drawPixIcon(dst, x, y, id, dim) }
	}
}

func drawPixIcon(dst *ebiten.Image, x, y float64, id string, dim bool) {
	key := id
	if dim {
		key += "/dim"
	}
	img := pixIconImg[key]
	if img == nil {
		ic := pixIcons[id]
		img = ebiten.NewImage(14, 14)
		fillRect(img, 0, 0, 14, 14, rgb(0x0a0a10))
		for r, row := range ic.rows {
			for i := 0; i < len(row); i++ {
				c := rgb(ic.cols[row[i]])
				if dim {
					c = shade(c, 0.4)
				}
				fillRect(img, 1+float64(i), 1+float64(r), 1, 1, c)
			}
		}
		pixIconImg[key] = img
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y)) // whole pixels: a sharp icon
	dst.DrawImage(img, op)
}
