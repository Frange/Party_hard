package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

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
			if icon == mazeIcon { // v1.9.204: the maze is a surprise: its picture is heavily blurred (colours, no layout)
				src = thumbBlurHeavy(src)
			}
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

// the card of the selected party (v1.7.0: bigger, brighter text): a dark box beside the picture with the name at 2x,
// the kind of party and its music, the medal with the objective and the special line. Everything wraps inside the
// box (8 px of padding) and the box keeps 14 px from the picture, 16 px from the panel edge and 16 px above the list.
const (
	levelCardX   = levelThumbX + thumbW + 16 // 582: 14 px right of the purple frame of the picture
	levelCardW   = 914.0 - levelCardX        // to 16 px from the right edge of the panel (930)
	levelCardY   = levelThumbY - 2           // the box lines up with the frame of the picture
	levelCardH   = thumbH + 4
	levelCardPad = 12.0
	selCardGap   = 8.0 // between two blocks of the card (title, subtitle, objective, special line)
)

// cardLine: one line of text of the card, already translated and wrapped.
type cardLine struct {
	s     string
	x, y  float64
	scale float64
	col   color.RGBA
}

// cardLayout: the lines of the card and where the medal goes (medalY < 0: no medal).
type cardLayout struct {
	lines          []cardLine
	medalX, medalY float64
	medalS         float64
	divY, divX     float64 // the thin divider above the medal row (divY < 0: none)
	divW           float64
	cut            bool // something did not fit and was cut with "…" (tests)
}

// cardPitch: the line pitch of the card text at scale s (the font is 16 px high, the ink of a line ~10 px); whole pixels.
func cardPitch(s float64) float64 { return math.Round(15 * s) }

// wrapScaled breaks an already translated text into lines that fit width w at scale s; max > 0 cuts the last one.
func (g *Game) wrapScaled(s string, scale, w float64, max int) (lines []string, cut bool) {
	line := ""
	for _, wd := range strings.Fields(s) {
		t := wd
		if line != "" {
			t = line + " " + wd
		}
		if g.textW(t, scale) > w && line != "" {
			lines = append(lines, line)
			line = wd
		} else {
			line = t
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	if max > 0 && len(lines) > max {
		lines = lines[:max]
		lines[max-1] = g.fitText(lines[max-1]+" …", scale, w)
		cut = true
	}
	for i := range lines {
		if g.textW(lines[i], scale) > w {
			lines[i] = g.fitText(lines[i], scale, w)
			cut = true
		}
	}
	return lines, cut
}

// levelCardLayout lays the card out as a left-aligned column with a clear hierarchy (v1.9.1): the name at 2x, the kind of
// party under it at 1x, a thin divider, then the medal with the objective (1.5x, never bigger than the name; 1.3x or 1x when
// the text is long) centred on the medal, and the special line at 1x under it. One block gap (selCardGap) between blocks.
func (g *Game) levelCardLayout(title, sub string, titleCol, subCol color.RGBA, medal bool, goal, special string) cardLayout {
	return g.levelCardLayoutRes(title, sub, titleCol, subCol, medal, goal, special, 0)
}

// levelCardLayoutRes: the same with `reserve` px kept free at the bottom of the box (the line of records, records_selector.go).
func (g *Game) levelCardLayoutRes(title, sub string, titleCol, subCol color.RGBA, medal bool, goal, special string, reserve float64) cardLayout {
	x0 := levelCardX + levelCardPad
	w := levelCardW - 2*levelCardPad
	top, bottom := levelCardY+levelCardPad, levelCardY+levelCardH-levelCardPad-reserve
	try := func(goalS float64, final bool) (cardLayout, bool) {
		var L cardLayout
		L.medalY, L.divY, L.divX, L.divW = -1, -1, x0, w
		y := top
		add := func(s string, scale, x, w float64, max int, col color.RGBA, gap float64) {
			if s == "" {
				return
			}
			ls, cut := g.wrapScaled(s, scale, w, max)
			L.cut = L.cut || cut
			for _, l := range ls {
				L.lines = append(L.lines, cardLine{l, x, y, scale, col})
				y += cardPitch(scale)
			}
			y += gap
		}
		add(title, 2, x0, w, 2, titleCol, 6)
		add(sub, 1, x0, w, 2, subCol, selCardGap+2)
		if medal {
			L.divY = y
			y += 1 + selCardGap + 2
			gx := x0 + 2*medalIconW + 10
			bh := 2 * medalIconH // the block of the medal row: the taller of the medal and the text
			maxGoal := 2
			if goalS == 1 {
				maxGoal = 3
			}
			goalPitch := cardPitch(goalS) + float64(boolI(goalS == 1)) // v1.9.205: a goal of two lines at 1x keeps 6 px of air between them (the BANCO's)
			ls, cut := g.wrapScaled(goal, goalS, x0+w-gx, maxGoal)
			L.cut = L.cut || cut
			if th := float64(len(ls)) * goalPitch; th > bh {
				bh = th
			}
			L.medalX, L.medalS = x0, 2
			L.medalY = math.Round(y + (bh-2*medalIconH)/2)
			ty := math.Round(y + (bh-float64(len(ls))*goalPitch)/2)
			for _, l := range ls {
				L.lines = append(L.lines, cardLine{l, gx, ty, goalS, rgb(0xffd27a)})
				ty += goalPitch
			}
			y += bh + selCardGap + 2
			// the special line uses the whole width, under the medal row, at 1x
			free := int((bottom - y + cardPitch(1) - 16) / cardPitch(1))
			if free < 1 {
				free = 1
			}
			add(special, 1, x0, w, free, rgb(0xc8d0e0), 0)
		}
		end := y
		ok := !L.cut && end <= bottom
		return L, ok || final
	}
	for _, gs := range []float64{1.5, 1.3} {
		if L, ok := try(gs, false); ok {
			return L
		}
	}
	L, _ := try(1, true)
	return L
}

func (g *Game) drawLevelCardBox(dst *ebiten.Image) {
	fillRect(dst, levelCardX, levelCardY, levelCardW, levelCardH, rgba(0x120c24, 235))
	fillRect(dst, levelCardX, levelCardY, levelCardW, 1, rgb(0x6a4ab0))
	fillRect(dst, levelCardX, levelCardY+levelCardH-1, levelCardW, 1, rgb(0x6a4ab0))
	fillRect(dst, levelCardX, levelCardY, 1, levelCardH, rgb(0x6a4ab0))
	fillRect(dst, levelCardX+levelCardW-1, levelCardY, 1, levelCardH, rgb(0x6a4ab0))
}

func (g *Game) drawCardLayout(dst *ebiten.Image, L cardLayout, medalState int) {
	g.drawLevelCardBox(dst)
	if L.medalY >= 0 {
		if medalState == medalGold {
			drawMedalS(dst, L.medalX, L.medalY, medalGold, L.medalS)
		} else {
			drawMedalEmpty(dst, L.medalX, L.medalY, L.medalS)
		}
	}
	if L.divY >= 0 {
		fillRect(dst, L.divX, L.divY, L.divW, 1, rgb(0x3a2a64))
	}
	for _, l := range L.lines {
		g.drawText(dst, l.s, l.x, l.y, l.col, l.scale)
	}
}

// levelCardFor: the layout of the card of the row sel (ok = false: a hidden party, no text).
func (g *Game) levelCardFor(sel, shown int) (L cardLayout, medalState int, ok bool) {
	switch {
	case sel == shown: // ALEATORIO
		return g.levelCardLayout(tr("ALEATORIO"), tr("Fiesta sorpresa · estilo al azar"), rgb(0xff6a8a), rgb(0xc8d0e0), false, "", ""), 0, true
	case sel == g.hellRow(shown): // EL INFIERNO
		return g.levelCardLayout(tr("EL INFIERNO"), tr("Fiesta secreta · música infernal"), rgb(0xe8502a), rgb(0xe0b0a0), false, "", ""), 0, true
	case sel == shown+1 && g.jpListed(): // the island
		return g.levelCardLayoutRes(tr("ISLA NUBLADA"), partySubtitle("ISLA NUBLADA"), rgb(0xf0c030), rgb(0xe0d080), false, "", "", recCardReserve), 0, true
	}
	idx := campaignAtSlot(sel)
	if idx < 0 || idx >= len(levelDefs) || !g.partyReached(idx) {
		return L, 0, false
	}
	d := levelDefs[idx]
	special := ""
	if o := objectiveFor(d.Icon); o != nil {
		special = objLang(o.special)
	}
	m := medalLevel(d.Icon)
	reserve := recCardReserve
	if sthOffered(idx) { // the SIGILO button of the card takes the place of the special line (stealth_select.go)
		reserve += sthBtnReserve
		special = ""
	}
	L = g.levelCardLayoutRes(fmt.Sprintf("%d %s", sel+1, tr(d.Title)), nightmareSub(d.Icon, partySubtitle(d.Title)), rgb(0xff7a96), rgb(0xc8d0e0),
		m, objGoalLine(d.Icon), special, reserve)
	g.nightmareTint(&L) // the word "PESADILLA" of the four bonus parties, in its colour (nightmare.go)
	return L, g.medalOf(d.Icon), true
}

func (g *Game) drawLevelCard(dst *ebiten.Image, shown int) {
	x, y := levelThumbX, levelThumbY
	sel := g.menuSel
	switch {
	case sel == shown:
		g.drawThumbBox(dst, x, y, randomThumb(), "", false) // ALEATORIO: a big die, not the padlock of a hidden party
	case sel == g.hellRow(shown):
		g.drawThumbBox(dst, x, y, hellThumb(), "hell", false)
	case sel == shown+1 && g.jpListed():
		g.drawThumbBox(dst, x, y, thumbImage("jurassic"), "jurassic", false)
	default:
		idx := campaignAtSlot(sel)
		if idx < 0 || idx >= len(levelDefs) {
			return
		}
		if !g.partyReached(idx) { // hidden: grey box and lock, no name, no picture
			g.drawThumbBox(dst, x, y, nil, "", true)
			return
		}
		g.drawThumbBox(dst, x, y, g.thumbOf(idx), levelDefs[idx].Icon, false)
	}
	if L, m, ok := g.levelCardFor(sel, shown); ok {
		g.drawCardLayout(dst, L, m)
		g.drawLevelRecords(dst, sel, shown)  // the best score and streak of the party (records_selector.go)
		g.drawStealthButton(dst, sel, shown) // the SIGILO button of the two parties that offer it (stealth_select.go)
	}
}

var randomThumbImg *ebiten.Image

// randomThumb: the picture of the ALEATORIO row (v1.9.1): a big die over a dark purple field with confetti, drawn once.
func randomThumb() *ebiten.Image {
	if randomThumbImg != nil {
		return randomThumbImg
	}
	im := ebiten.NewImage(thumbW, thumbH)
	fillRect(im, 0, 0, thumbW, thumbH, rgb(0x161228))
	cols := []uint32{0xff6a8a, 0x40e0ff, 0xf0e040, 0x80ff80, 0xb090f0}
	cr := rand.New(rand.NewSource(1991))
	for i := 0; i < 46; i++ { // confetti, a fixed pattern
		x, y := float64(cr.Intn(thumbW-8)), float64(cr.Intn(thumbH-8))
		fillRect(im, x, y, 4, 4, rgb(cols[i%len(cols)]))
	}
	dx, dy, ds := float64(thumbW/2-44), float64(thumbH/2-44), 88.0
	fillRect(im, dx+4, dy+6, ds, ds, rgba(0x000000, 120)) // shadow
	fillRect(im, dx, dy, ds, ds, rgb(0xf4f4f0))
	fillRect(im, dx, dy, ds, 4, rgb(0xffffff))
	fillRect(im, dx, dy+ds-6, ds, 6, rgb(0xc8c8d8))
	for _, p := range [][2]float64{{20, 20}, {68, 20}, {44, 44}, {20, 68}, {68, 68}} { // the five
		fillRect(im, dx+p[0]-8, dy+p[1]-8, 16, 16, rgb(0xd0304a))
	}
	randomThumbImg = im
	return im
}
