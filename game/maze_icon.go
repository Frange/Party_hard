package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// The 14x14 picture of the LABERINTONTO in the list of parties: a hedge maze seen from above with the path in dirt.
// g hedge, G lit hedge, d dirt, r the red door of the DJ.
var mazeIconRows = [12]string{
	"gGgGgGgGgGgG",
	"gddddddddddg",
	"gdgGgGgGgGdg",
	"gdgddddddgdg",
	"gdgdgGgGdgdg",
	"gdgdgddrdgdg",
	"gdgdgdgGdgdg",
	"gdgdgdddddgg",
	"gdgdgGgGgGgg",
	"gdgddddddddg",
	"gdgGgGgGgGdg",
	"gGgGgGgGgGgG",
}

var mazeIconCols = map[byte]uint32{'g': 0x2c6a2a, 'G': 0x4a9a3a, 'd': 0xb8915f, 'r': 0xe83a58}

func init() {
	levelIconArt[mazeIcon] = drawMazeIcon
	levelIconColors[mazeIcon] = 0x4a9a3a
}

func drawMazeIcon(dst *ebiten.Image, x, y float64, dim bool) {
	fillRect(dst, x, y, 14, 14, rgb(0x0a0a10))
	for r, row := range mazeIconRows {
		for i := 0; i < len(row); i++ {
			c := rgb(mazeIconCols[row[i]])
			if dim {
				c = shade(c, 0.4)
			}
			fillRect(dst, x+1+float64(i), y+1+float64(r), 1, 1, c)
		}
	}
}

// thumbBlurHeavy (v1.9.204): the picture of the LABERINTONTO in the party list is blurred so hard (box blur of radius 12, three
// passes: close to a gaussian of sigma ~12 px on a 320x180 picture, a hedge is 5 px wide there) that the layout cannot be
// made out, only the colours and the mood. Only the picture shown in the list is blurred, never the PNG on disk.
func thumbBlurHeavy(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]float64, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			i := (y*w + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = float64(r>>8), float64(g>>8), float64(bl>>8), float64(a>>8)
		}
	}
	const rad = 12
	tmp := make([]float64, len(pix))
	for pass := 0; pass < 3; pass++ {
		for y := 0; y < h; y++ { // horizontal, edges clamped
			for c := 0; c < 4; c++ {
				sum := 0.0
				for k := -rad; k <= rad; k++ {
					sum += pix[(y*w+clampInt(k, 0, w-1))*4+c]
				}
				for x := 0; x < w; x++ {
					tmp[(y*w+x)*4+c] = sum / (2*rad + 1)
					sum += pix[(y*w+clampInt(x+rad+1, 0, w-1))*4+c] - pix[(y*w+clampInt(x-rad, 0, w-1))*4+c]
				}
			}
		}
		for x := 0; x < w; x++ { // vertical
			for c := 0; c < 4; c++ {
				sum := 0.0
				for k := -rad; k <= rad; k++ {
					sum += tmp[(clampInt(k, 0, h-1)*w+x)*4+c]
				}
				for y := 0; y < h; y++ {
					pix[(y*w+x)*4+c] = sum / (2*rad + 1)
					sum += tmp[(clampInt(y+rad+1, 0, h-1)*w+x)*4+c] - tmp[(clampInt(y-rad, 0, h-1)*w+x)*4+c]
				}
			}
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		out.Pix[i*4], out.Pix[i*4+1], out.Pix[i*4+2], out.Pix[i*4+3] = uint8(pix[i*4]+0.5), uint8(pix[i*4+1]+0.5), uint8(pix[i*4+2]+0.5), uint8(pix[i*4+3]+0.5)
	}
	return out
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
