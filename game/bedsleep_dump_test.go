package game

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// TestBedSleepDump writes a contact sheet of the eight postures of a skin (BED_DUMP=file.png, BED_SKIN=slug|satan_j1,
// BED_2P=1 for the narrow bed, BED_BLEND=1 for the postures halfway to the next one); a tool for looking at them, no checks.
func TestBedSleepDump(t *testing.T) {
	path := os.Getenv("BED_DUMP")
	if path == "" {
		t.Skip("BED_DUMP not set")
	}
	var look sleepLook
	if n := os.Getenv("BED_SKIN"); n != "" {
		sk := sleeperSkins()
		sp, ok := sk[n]
		if !ok {
			t.Fatalf("no skin %s", n)
		}
		look = sleepLookOf(newCharSet(&sp))
	} else {
		look = sleepLookOf(nil)
	}
	l := sleepLayout1P()
	who := 0
	if os.Getenv("BED_2P") != "" {
		l, who = sleepLayout2P(1), 2
	}
	cols, rows := 2, 4
	W, H := l.cols*2, l.rows*2
	out := image.NewRGBA(image.Rect(0, 0, cols*W, rows*H))
	for i := 0; i < pCount; i++ {
		ox, oy := (i%cols)*W, (i/cols)*H
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				c := color.RGBA{0xaa, 0xb4, 0xcc, 255}
				if x < 20 || x > W-20 {
					c = color.RGBA{0x30, 0x30, 0x40, 255}
				}
				out.SetRGBA(ox+x, oy+y, c)
			}
		}
		hx := int(l.headPX-l.left) / 1
		for y := 20; y < H-20; y++ {
			for x := hx - 29; x < hx+29; x++ {
				out.SetRGBA(ox+x, oy+y, color.RGBA{0xa2, 0xaa, 0xbb, 255})
			}
		}
		ps := sleepPoses[i]
		if os.Getenv("BED_BLEND") != "" {
			ps = blendPose(&sleepPoses[i], &sleepPoses[(i+1)%pCount], 0.5)
		}
		w, _, pix := sleepFrameBytes(ps, who, look)
		for cy := 0; cy < l.rows; cy++ {
			for cx := 0; cx < w; cx++ {
				k := (cy*w + cx) * 4
				if pix[k+3] == 0 {
					continue
				}
				c := color.RGBA{pix[k], pix[k+1], pix[k+2], 255}
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 2; dx++ {
						out.SetRGBA(ox+cx*2+dx, oy+cy*2+dy, c)
					}
				}
			}
		}
	}
	f, _ := os.Create(path)
	defer f.Close()
	png.Encode(f, out)
}
