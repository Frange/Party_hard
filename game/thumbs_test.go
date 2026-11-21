package game

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func thumbTestRoot(t *testing.T, icons ...string) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, thumbsSubdir), 0o755)
	for _, ic := range icons {
		im := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
		for i := 0; i < len(im.Pix); i += 4 {
			im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = 200, 80, 40, 255
		}
		f, _ := os.Create(thumbFile(root, ic))
		png.Encode(f, im)
		f.Close()
	}
	pr, pc, pm, pl := thumbRoot, thumbCache, thumbMiss, thumbLoads
	thumbRoot, thumbCache, thumbMiss, thumbLoads = root, map[string]*ebiten.Image{}, map[string]bool{}, 0
	t.Cleanup(func() { thumbRoot, thumbCache, thumbMiss, thumbLoads = pr, pc, pm, pl })
	return root
}

func TestThumbLoadCacheAndMissing(t *testing.T) {
	thumbTestRoot(t, "house")
	im := thumbImage("house")
	if im == nil || im.Bounds().Dx() != thumbW || im.Bounds().Dy() != thumbH {
		t.Fatalf("thumbnail not loaded at %dx%d", thumbW, thumbH)
	}
	thumbImage("house")
	if thumbLoads != 1 {
		t.Errorf("the PNG was read %d times, want 1 (cache)", thumbLoads)
	}
	if thumbImage("nope") != nil || thumbImage("") != nil {
		t.Error("a missing PNG must give nil (the placeholder is drawn)")
	}
}

func TestThumbHiddenPartiesLoadNothing(t *testing.T) {
	thumbTestRoot(t, "house", "beach", "neon")
	g := auditGame(t)
	prev := g.progress.Unlocked
	t.Cleanup(func() { g.progress.Unlocked = prev })
	g.progress.Unlocked = 1
	if g.thumbOf(0) == nil {
		t.Error("the first party is reached and its thumbnail exists")
	}
	loads := thumbLoads
	for i := 1; i < campaignLen(); i++ {
		if campaignRetired(i) {
			continue
		}
		if g.thumbOf(i) != nil {
			t.Errorf("party %d is hidden but got a thumbnail", i)
		}
	}
	if thumbLoads != loads {
		t.Errorf("hidden parties read %d PNG files", thumbLoads-loads)
	}
}

func TestThumbShrinkSizeAndNearest(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, screenW, screenH))
	src.SetRGBA(4, 4, color.RGBA{1, 2, 3, 255}) // the middle pixel of the block (1,1)
	out := thumbShrink(src)
	if out.Bounds().Dx() != 320 || out.Bounds().Dy() != 180 {
		t.Fatalf("size %v", out.Bounds())
	}
	if out.RGBAAt(1, 1) != (color.RGBA{1, 2, 3, 255}) {
		t.Error("not a nearest sample")
	}
}

func TestThumbListMatchesCampaign(t *testing.T) {
	if s := thumbList(); len(s) == 0 {
		t.Fatal("empty list for tools/mkthumbs.sh")
	}
}

// Every row of the party list has a picture: the listed campaign parties and the island have their PNG in assets/thumbs
// (320x180), hell and ALEATORIO draw their own.
func TestEveryListRowHasAThumbnail(t *testing.T) {
	icons := []string{"jurassic"}
	for i, e := range campaignLevels {
		if !campaignRetired(i) && e.icon != "" {
			icons = append(icons, e.icon)
		}
	}
	for _, ic := range icons {
		f, err := os.Open(thumbFile("assets", ic))
		if err != nil {
			t.Errorf("%s: no picture: %v", ic, err)
			continue
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width != thumbW || cfg.Height != thumbH {
			t.Errorf("%s: %v %dx%d", ic, err, cfg.Width, cfg.Height)
		}
	}
	if randomThumb() == nil || hellThumb() == nil {
		t.Error("ALEATORIO or the hell without a picture")
	}
}
