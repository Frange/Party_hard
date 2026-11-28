package game

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

// SKATE_SHEET=/path/sheet.png go test -run TestSkateSheet ./game/ : the pieces of the boards, 8x, to look at them.
func TestSkateSheet(t *testing.T) {
	out := os.Getenv("SKATE_SHEET")
	if out == "" {
		t.Skip("set SKATE_SHEET to write the sheet")
	}
	kinds := []struct {
		kind int
		col  color.RGBA
	}{{2, hx(0xf08a20)}, {1, hx(0xe83a3a)}, {skKindElec, hx(0x4a4a58)}}
	const z = 8
	img := image.NewRGBA(image.Rect(0, 0, 4*34*z, len(kinds)*28*z))
	draw.Draw(img, img.Bounds(), &image.Uniform{hx(0x6a6a72)}, image.Point{}, draw.Src)
	for r, k := range kinds {
		c := 0
		for _, v := range []int{skViewSide, skViewFront} {
			for _, part := range []int{skPartBase, skPartMast} {
				b := skatePix(k.kind, v, part, k.col)
				if b == nil {
					c++
					continue
				}
				src := b.outlined(hx(0x1c1c26)).toRGBA()
				for y := 0; y < b.h; y++ {
					for x := 0; x < b.w; x++ {
						col := src.RGBAAt(x, y)
						if col.A == 0 {
							continue
						}
						for dy := 0; dy < z; dy++ {
							for dx := 0; dx < z; dx++ {
								img.SetRGBA((c*34+2+x)*z+dx, (r*28+2+y)*z+dy, col)
							}
						}
					}
				}
				c++
			}
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
