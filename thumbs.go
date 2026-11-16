package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// v1.5.0: level thumbnails. The party list (drawLevelSelect) shows a 320x180 picture of the selected party. The picture
// is a silent screenshot of the level saved once as assets/thumbs/<icon>.png (tools/mkthumbs.sh regenerates all of
// them with the -thumb flag: no HUD, no title card, the capture shrunk 3x by nearest). A party not reached yet never
// loads its picture (thumbOf returns nil) and a missing PNG shows a plain placeholder.
// ---------------------------------------------------------------------------

const (
	thumbW, thumbH = 320, 180
	thumbsSubdir   = "thumbs"
)

// thumbMode: the -thumb flag. The capture leaves the HUD, the toasts and the overlays out and is saved at 320x180.
var thumbMode bool

// levelSelPin: -levelselrow, a debug pin of the selected row of the party list (0 = none).
var levelSelPin int

// thumbFile: where the picture of the level with this icon lives under the assets folder root.
func thumbFile(root, icon string) string { return filepath.Join(root, thumbsSubdir, icon+".png") }

var (
	thumbCache = map[string]*ebiten.Image{}
	thumbMiss  = map[string]bool{}
	thumbLoads int // PNG files read from disk (tests)
	thumbRoot  string
)

// thumbImage: the picture of a level icon, cached; nil when the PNG is missing or broken.
func thumbImage(icon string) *ebiten.Image {
	if icon == "" {
		return nil
	}
	if im, ok := thumbCache[icon]; ok {
		return im
	}
	if thumbMiss[icon] {
		return nil
	}
	root := thumbRoot
	if root == "" {
		root = assetsRoot(false)
	}
	var data []byte
	var err error = os.ErrNotExist
	if root != "" {
		data, err = os.ReadFile(thumbFile(root, icon))
	}
	if err == nil {
		var src image.Image
		if src, _, err = image.Decode(bytes.NewReader(data)); err == nil {
			thumbLoads++
			im := ebiten.NewImageFromImage(src)
			thumbCache[icon] = im
			return im
		}
	}
	thumbMiss[icon] = true
	return nil
}

// thumbOf: the picture of campaign party idx, only when the party has been reached (a hidden party shows no picture).
func (g *Game) thumbOf(idx int) *ebiten.Image {
	if !g.partyReached(idx) {
		return nil
	}
	return thumbImage(levelDefs[idx].Icon)
}

// drawThumbBox draws the preview of a row at x, y (thumbW x thumbH): the picture, a plain placeholder when it is
// missing, or a grey box with a lock when hidden.
func (g *Game) drawThumbBox(dst *ebiten.Image, x, y float64, im *ebiten.Image, icon string, hidden bool) {
	fillRect(dst, x-2, y-2, thumbW+4, thumbH+4, rgb(0x6a4ab0))
	if im != nil {
		dst.DrawImage(im, &ebiten.DrawImageOptions{GeoM: translateGeo(x, y)})
		return
	}
	if hidden {
		fillRect(dst, x, y, thumbW, thumbH, rgb(0x23262e))
		g.drawLockBig(dst, x+thumbW/2-20, y+thumbH/2-24)
		return
	}
	fillRect(dst, x, y, thumbW, thumbH, rgb(0x161228))
	if icon != "" {
		g.drawLevelIcon(dst, x+thumbW/2-8, y+thumbH/2-8, icon, false)
	}
}

// drawLockBig: the padlock of drawLock at 4x.
func (g *Game) drawLockBig(dst *ebiten.Image, x, y float64) {
	col := rgb(0x7a7e8a)
	fillRect(dst, x+4, y+20, 32, 24, col)
	fillRect(dst, x+8, y+4, 8, 20, col)
	fillRect(dst, x+24, y+4, 8, 20, col)
	fillRect(dst, x+8, y, 24, 8, col)
	fillRect(dst, x+16, y+28, 8, 8, rgb(0x23262e))
}

// thumbShrink: the 960x540 capture at 320x180 by nearest (the middle pixel of every 3x3 block).
func thumbShrink(src *image.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	for y := 0; y < thumbH; y++ {
		for x := 0; x < thumbW; x++ {
			out.SetRGBA(x, y, src.RGBAAt(x*3+1, y*3+1))
		}
	}
	return out
}

// thumbList: "N icon" per campaign party that is listed (retired ones left out), the input of tools/mkthumbs.sh.
func thumbList() string {
	s := ""
	for i, e := range campaignLevels {
		if campaignRetired(i) || e.icon == "" {
			continue
		}
		s += fmt.Sprintf("%d %s\n", i+1, e.icon)
	}
	return s
}

var _ = color.RGBA{}

// the card of the selected party: the picture on the left, name, kind of party, medal and objective on the right
const (
	levelCardX = levelThumbX + thumbW + 16 // 582
	levelCardW = 914.0 - levelCardX
)

func (g *Game) drawLevelCard(dst *ebiten.Image, shown int) {
	x, y := levelThumbX, levelThumbY
	sel := g.menuSel
	switch {
	case sel == shown: // ALEATORIO
		g.drawThumbBox(dst, x, y, nil, "", true)
		g.drawText(dst, "ALEATORIO", levelCardX, y+4, rgb(0xff6a8a), 1.8)
		g.drawWrapped(dst, "Fiesta sorpresa · estilo al azar", levelCardX, y+34, levelCardW, rgb(0x7f8ca0))
		return
	case sel == shown+1 && g.jpListed(): // the island
		g.drawThumbBox(dst, x, y, thumbImage("jurassic"), "jurassic", false)
		g.drawText(dst, "ISLA NUBLADA", levelCardX, y+4, rgb(0xf0c030), 1.8)
		g.drawWrapped(dst, partySubtitle("ISLA NUBLADA"), levelCardX, y+34, levelCardW, rgb(0x9a8a40))
		return
	}
	idx := campaignAtSlot(sel)
	if idx < 0 || idx >= len(levelDefs) {
		return
	}
	if !g.partyReached(idx) { // hidden: grey box and lock, no name, no picture
		g.drawThumbBox(dst, x, y, nil, "", true)
		return
	}
	d := levelDefs[idx]
	g.drawThumbBox(dst, x, y, g.thumbOf(idx), d.Icon, false)
	g.drawText(dst, fmt.Sprintf("%d %s", sel+1, tr(d.Title)), levelCardX, y+4, rgb(0xff6a8a), 1.8)
	g.drawWrapped(dst, partySubtitle(d.Title), levelCardX, y+34, levelCardW, rgb(0x7f8ca0))
	if medalLevel(d.Icon) {
		if g.medalOf(d.Icon) == medalGold {
			drawMedal(dst, levelCardX, y+70, medalGold)
		} else {
			drawMedalEmpty(dst, levelCardX, y+70, 1)
		}
		g.drawWrapped(dst, objGoalLine(d.Icon), levelCardX+medalIconW+10, y+72, levelCardW-medalIconW-10, rgb(0xe8b860))
		if o := objectiveFor(d.Icon); o != nil {
			g.drawWrapped(dst, objLang(o.special), levelCardX+medalIconW+10, y+112, levelCardW-medalIconW-10, rgb(0x9a8a60))
		}
	}
}
