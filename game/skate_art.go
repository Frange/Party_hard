package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pixel art of the boards (procedural, like everything): the skateboard, the kick scooter and the police electric
// scooter. Each one comes as a BASE (deck and wheels, under the feet) and a MAST (the stem and the handlebar of the
// scooters, in front of the rider), in a side view (facing right; the left one is a mirror) and a front/back view.

const (
	skViewSide  = 0
	skViewFront = 1
	skPartBase  = 0
	skPartMast  = 1
	skKindElec  = 9 // the police electric scooter (not a Ride kind of the kids)
)

var skateImgCache = map[string]*ebiten.Image{}

// skateSprite returns the image (cached) for a kind (1 scooter, 2 skateboard, skKindElec), view and part.
func skateSprite(kind, view, part int, col color.RGBA) *ebiten.Image {
	key := fmt.Sprintf("%d/%d/%d/%02x%02x%02x", kind, view, part, col.R, col.G, col.B)
	if im, ok := skateImgCache[key]; ok {
		return im
	}
	b := skatePix(kind, view, part, col)
	var im *ebiten.Image
	if b != nil {
		im = b.outlined(hx(0x1c1c26)).img()
	}
	skateImgCache[key] = im
	return im
}

// skatePix paints one piece. Pieces keep a free pixel all round (the outline goes there).
func skatePix(kind, view, part int, col color.RGBA) *pixBuf {
	metal, dark, wheel := hx(0x9a9aa6), hx(0x3a3a46), hx(0xf0f0f0)
	hi := shade(col, 1.25)
	switch kind {
	case 2: // skateboard
		if part == skPartMast {
			return nil
		}
		if view == skViewSide {
			b := newPix(22, 7)
			b.rect(3, 2, 16, 2, col)
			b.rect(3, 2, 16, 1, hi)
			b.rect(1, 1, 2, 1, col)  // the tail, upturned
			b.rect(19, 1, 2, 1, col) // the nose
			b.rect(5, 4, 3, 1, metal)
			b.rect(14, 4, 3, 1, metal)
			b.rect(5, 5, 3, 1, wheel)
			b.rect(14, 5, 3, 1, wheel)
			return b
		}
		b := newPix(12, 7)
		b.rect(1, 1, 10, 2, col)
		b.rect(1, 1, 10, 1, hi)
		b.rect(2, 3, 2, 2, wheel)
		b.rect(8, 3, 2, 2, wheel)
		return b
	case 1: // kick scooter
		if view == skViewSide {
			if part == skPartBase {
				b := newPix(24, 8)
				b.rect(4, 3, 15, 2, col)
				b.rect(4, 3, 15, 1, hi)
				b.rect(1, 4, 3, 3, wheel) // the small rear wheel
				b.set(2, 5, dark)
				b.rect(19, 4, 3, 3, wheel) // the front wheel
				b.set(20, 5, dark)
				return b
			}
			b := newPix(8, 22) // the stem rises from the front wheel
			b.rect(3, 2, 1, 19, metal)
			b.rect(4, 2, 1, 19, shade(metal, 0.8))
			b.rect(1, 1, 5, 2, dark) // the handlebar grip
			return b
		}
		if part == skPartBase {
			b := newPix(12, 8)
			b.rect(2, 1, 8, 2, col)
			b.rect(2, 1, 8, 1, hi)
			b.rect(3, 3, 2, 3, wheel)
			b.rect(7, 3, 2, 3, wheel)
			return b
		}
		b := newPix(16, 14)
		b.rect(5, 3, 2, 10, metal)
		b.rect(1, 1, 14, 2, dark)
		b.rect(0, 1, 2, 2, col)
		b.rect(14, 1, 2, 2, col)
		return b
	case skKindElec: // police electric scooter: grey deck, blue lights, battery column
		blue, ledW := hx(0x3a7ae8), hx(0xfff4a8)
		if view == skViewSide {
			if part == skPartBase {
				b := newPix(26, 9)
				b.rect(4, 3, 17, 3, hx(0x4a4a58))
				b.rect(4, 3, 17, 1, hx(0x6a6a7a))
				b.rect(4, 6, 17, 1, blue) // the LED strip under the deck
				b.rect(1, 4, 4, 4, dark)  // rear wheel
				b.set(2, 5, metal)
				b.rect(21, 4, 4, 4, dark) // front wheel
				b.set(22, 5, metal)
				b.rect(1, 3, 4, 1, hx(0x6a6a7a)) // the fender
				return b
			}
			b := newPix(9, 24)
			b.rect(3, 2, 2, 21, hx(0x6a6a7a))
			b.rect(4, 9, 3, 12, hx(0x2a2a34)) // the battery column
			b.rect(4, 9, 1, 12, blue)
			b.rect(1, 1, 6, 2, dark)
			b.set(7, 2, ledW) // the headlight
			return b
		}
		if part == skPartBase {
			b := newPix(12, 9)
			b.rect(2, 1, 8, 3, hx(0x4a4a58))
			b.rect(2, 4, 8, 1, blue)
			b.rect(3, 4, 2, 4, dark)
			b.rect(7, 4, 2, 4, dark)
			return b
		}
		b := newPix(16, 14)
		b.rect(5, 3, 2, 10, hx(0x6a6a7a))
		b.rect(1, 1, 14, 2, dark)
		b.rect(6, 4, 4, 3, blue)
		b.set(7, 8, ledW)
		b.set(8, 8, ledW)
		return b
	}
	return nil
}

// skateDrawPiece draws a piece with its feet-point (the bottom centre) at (x, y); flip mirrors it (facing left).
func skateDrawPiece(dst *ebiten.Image, im *ebiten.Image, x, y float64, flip bool) {
	if im == nil {
		return
	}
	w, h := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
	}
	op.GeoM.Translate(math.Round(x-w/2), math.Round(y-h))
	dst.DrawImage(im, op)
}

// skateDrawPieceT is skateDrawPiece with a tilt (radians, + = nose up for the way he faces), a scale across (sx) and along (sy)
// the piece, all round the centre of the piece. Nearest filter (crisp pixels).
func skateDrawPieceT(dst *ebiten.Image, im *ebiten.Image, x, y float64, flip bool, tilt, sx, sy float64) {
	if im == nil {
		return
	}
	if tilt == 0 && sx == 1 && sy == 1 {
		skateDrawPiece(dst, im, x, y, flip)
		return
	}
	w, h := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
	cx, cy := math.Round(x-w/2)+w/2, math.Round(y-h)+h/2
	dirSign := 1.0
	if flip {
		dirSign = -1
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Scale(dirSign*sx, sy)
	op.GeoM.Rotate(-tilt * dirSign)
	op.GeoM.Translate(math.Round(cx), math.Round(cy))
	dst.DrawImage(im, op)
}
