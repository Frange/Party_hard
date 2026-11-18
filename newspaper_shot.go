package main

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE PHOTO OF THE PARTY (v1.6.x): the newspaper prints a real picture of the party that has just ended instead of a
// drawn stock scene. On the first frame of the end screen (ModeLevelDone) Draw calls paperSnapWorld right after the
// world is painted and before the HUD (draw.go), so the picture holds the floor, the props, the bodies and the
// players, but no HUD. A box around the player (3 x the size of the photo, kept inside the screen) is averaged down
// to the photo's size and kept in memory for that party (paperShot); the page prints it in the four sepia tones of the
// paper (pcv.partyPhoto, newspaper_final.go). Nothing is saved; nothing touches g.rng. With no picture (the tests,
// a GPU that cannot be read) the page keeps the drawn scene of before.
// ---------------------------------------------------------------------------

// paperShotZoom: how many screen pixels make one pixel of the photo (the crop is pbPhotoW*3 x pbPhotoH*3).
const paperShotZoom = 3

var paperShot struct {
	party string      // the party the picture belongs to (paperPartyKey)
	im    *image.RGBA // pbPhotoW x pbPhotoH, colour; nil = none
}

// paperSnapWorld takes the picture once per party, on the first end-screen frame (stealth keeps its plate).
func (g *Game) paperSnapWorld(screen *ebiten.Image) {
	if g.mode != ModeLevelDone || g.stealth || thumbMode || screen == nil {
		return
	}
	k := g.paperPartyKey()
	if paperShot.party == k {
		return
	}
	paperShot.party, paperShot.im = k, nil
	b := screen.Bounds()
	if b.Dx() < pbPhotoW*paperShotZoom || b.Dy() < pbPhotoH*paperShotZoom {
		return
	}
	full := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	ok := func() (ok bool) {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		screen.ReadPixels(full.Pix)
		return true
	}()
	if !ok {
		return
	}
	cx, cy := float64(b.Dx())/2, float64(b.Dy())/2
	if ps := g.players(); len(ps) > 0 {
		sx, sy, n := 0.0, 0.0, 0
		for _, p := range ps {
			if p != nil {
				sx += g.wx(p.pos.X)
				sy += g.wy(p.pos.Y)
				n++
			}
		}
		if n > 0 {
			cx, cy = sx/float64(n), sy/float64(n)
		}
	}
	paperShot.im = paperShotCrop(full, int(math.Round(cx)), int(math.Round(cy)))
}

// paperShotCrop: the box of pbPhotoW*z x pbPhotoH*z centred on (cx, cy), kept inside the picture, averaged down to the
// size of the photo. A picture with nothing on it (all black: nothing drawn yet) gives nil.
func paperShotCrop(src *image.RGBA, cx, cy int) *image.RGBA {
	z := paperShotZoom
	cw, ch := pbPhotoW*z, pbPhotoH*z
	sb := src.Bounds()
	x0 := clampI(cx-cw/2, sb.Min.X, sb.Max.X-cw)
	y0 := clampI(cy-ch/2, sb.Min.Y, sb.Max.Y-ch)
	out := image.NewRGBA(image.Rect(0, 0, pbPhotoW, pbPhotoH))
	lit := false
	for y := 0; y < pbPhotoH; y++ {
		for x := 0; x < pbPhotoW; x++ {
			var r, g, b int
			for dy := 0; dy < z; dy++ {
				p := src.Pix[(y0+y*z+dy-sb.Min.Y)*src.Stride+(x0+x*z-sb.Min.X)*4:]
				for dx := 0; dx < z; dx++ {
					r += int(p[dx*4])
					g += int(p[dx*4+1])
					b += int(p[dx*4+2])
				}
			}
			n := z * z
			o := out.Pix[y*out.Stride+x*4:]
			o[0], o[1], o[2], o[3] = uint8(r/n), uint8(g/n), uint8(b/n), 255
			if r+g+b > 3*8*n {
				lit = true
			}
		}
	}
	if !lit {
		return nil
	}
	return out
}

// paperShotFor: the picture of the party on screen, if it was taken.
func (g *Game) paperShotFor() *image.RGBA {
	if paperShot.im != nil && paperShot.party == g.paperPartyKey() {
		return paperShot.im
	}
	return nil
}
