package game

import (
	"image/color"
	"math"
	"os/exec"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Ko-fi (v1.9.1): a small cup at the bottom right of the main menu (1 and 2 players: it is the same screen) that links to the project page; the game stays free and nothing is asked. The cup is our own pixel art (not the logo of the
// service). Activating it asks "open the project page in the browser?" (default NO) and, on YES, opens kofiURL with the
// browser of the system: no new dependency, the process is not waited for and its errors are ignored.

// kofiURL: the only place where the address is written.
const kofiURL = "https://ko-fi.com/frange_tips"

// kofiNote: the small second line of the question (v1.9.1)
const kofiNote = "Enlace externo, independiente del juego (que es gratis)"

const kofiLabel = "Ko-fi" // the name of the service (not translated)

// kofiOpenURL opens a web address with the system browser; a variable so the tests never open a real browser.
var kofiOpenURL = openInBrowser

func openInBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }() // reaps the child; the game never waits for it
	return nil
}

// the text of the question (ES -> EN), registered with the other translations of the game
func init() {
	for es, en := range map[string]string{
		"¿Abrir la página del proyecto en el navegador?": "Open the project page in your browser?",
		kofiNote:    "External link, independent of the game (which is free)",
		creditsFree: "Totally free game: nothing is asked. Parodies are parodies, with no link to their rights holders. The link to the project page (Ko-fi) is external and independent of the game and of the parodied brands.",
		"Este no es el mejor juego del mundo, es solo un tributo": "This is not the best game in the World, this is just a tribute",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// the state of the icon and of the question
type kofiState struct {
	sel    bool    // the keyboard / pad / mouse focus is on the icon
	ask    bool    // the question is open
	askSel int     // 0 YES, 1 NO (default)
	askT   float64 // seconds since it opened (the key that opened it is ignored a moment)
}

const (
	kofiPadX, kofiPadY   = 6.0, 5.0
	kofiIconW, kofiIconH = 13.0, 11.0
	kofiIconGap          = 5.0
	kofiHomageGap        = 12.0 // to the left of the "Homage to..." line of the corner
)

// kofiRect: the clickable block, bottom right, on the same baseline as the two lines of the version corner, to the
// left of the longest one (its right edge is the corner's: 16 px from the screen edge).
func (g *Game) kofiRect() (x, y, w, h float64) {
	lw, lh := g.bubbleFor(kofiLabel, 1, 0, 0, true)
	h = math.Max(lh, kofiIconH) + 2*kofiPadY // (= the height of the tribute box)
	w = kofiPadX + kofiIconW + kofiIconGap + lw + kofiPadX
	versionLeft := float64(screenW) - menuCornerMargin - g.textW(menuVersionLine(), 1)
	x = math.Round(versionLeft - kofiHomageGap - w)
	y = kofiRowBottom - h
	return
}

// the tribute line (v1.9.1): small, centred at the bottom of the main menu, in a box as tall as the Ko-fi icon
// kofiRowBottom: where the icon, the tribute and the ink of the version line end (the 16 px box of the version text keeps the 16 px margin).
const kofiRowBottom = float64(screenH) - 19

const kofiTribute = "Este no es el mejor juego del mundo, es solo un tributo"

// tributeRect: its box (centred on the screen, 16 px above the bottom edge); ok = false when Murrey's icon of the 2-player menu
// stands there (then the line is not drawn that frame).
func (g *Game) tributeRect() (x, y, w, h float64, ok bool) {
	_, kh := g.bubbleFor(kofiLabel, 1, 0, 0, true)
	w, _ = g.bubbleFor(kofiTribute, 1, 8, 0, true)
	h = math.Max(kh, kofiIconH) + 2*kofiPadY
	x, y = math.Round((screenW-w)/2), kofiRowBottom-h
	ok = true
	if g.murrayIconShown() {
		mx, my, mw, mh := murrayIconRect()
		if x < mx+mw+12 && x+w+12 > mx && y < my+mh+12 && y+h+12 > my {
			ok = false
		}
	}
	return
}

func (g *Game) drawTribute(dst *ebiten.Image) {
	x, y, w, h, ok := g.tributeRect()
	if !ok {
		return
	}
	fillRect(dst, x, y, w, h, rgba(0x05070e, 150))
	g.textInBox(dst, kofiTribute, x, y, w, h, mixc(rgb(0xb8b0d0), tierText(g.menuTier()), 0.45), 1, true)
}

// kofiOverMouse: is the pointer over the icon?
func (g *Game) kofiOverMouse() bool {
	if mouseMenuOff {
		return false
	}
	cx, cy := ebiten.CursorPosition()
	x, y, w, h := g.kofiRect()
	return float64(cx) >= x && float64(cx) < x+w && float64(cy) >= y && float64(cy) < y+h
}

// kofiDialog geometry (960x540): a box in the middle, 16 px of paper around its content.
const (
	kofiDlgW, kofiDlgH = 440.0, 150.0
	kofiBtnW, kofiBtnH = 130.0, 34.0
)

func kofiDlgRect() (x, y, w, h float64) {
	return math.Round((screenW - kofiDlgW) / 2), math.Round((screenH - kofiDlgH) / 2), kofiDlgW, kofiDlgH
}

// kofiBtnRect: button i (0 YES left, 1 NO right).
func kofiBtnRect(i int) (x, y, w, h float64) {
	dx, dy, dw, dh := kofiDlgRect()
	gap := 24.0
	x = dx + (dw-2*kofiBtnW-gap)/2 + float64(i)*(kofiBtnW+gap)
	return x, dy + dh - 16 - kofiBtnH, kofiBtnW, kofiBtnH
}

// kofiAnswer closes the question: sel 0 = YES opens the page, 1 = NO leaves things as they were.
func (g *Game) kofiAnswer(sel int) {
	g.kofi.ask = false
	if sel == 0 {
		_ = kofiOpenURL(kofiURL) // errors are ignored: the game goes on
	}
}

func (g *Game) kofiAskOpen() { g.kofi.ask, g.kofi.askSel, g.kofi.askT = true, 1, 0 }

// updateKofi: the icon and its question in the main menu; true when it took this frame (the rows and Murrey's icon
// must not move). rows: how many rows the list has.
func (g *Game) updateKofi(rows int) bool {
	k := &g.kofi
	if k.ask {
		k.askT += 1.0 / 60
		pick := func(mx, my float64) int {
			for i := 0; i < 2; i++ {
				if x, y, w, h := kofiBtnRect(i); mx >= x && mx < x+w && my >= y && my < y+h {
					return i
				}
			}
			return -1
		}
		click := g.mouseMenu(pick, &k.askSel)
		if actLeft.just() || actRight.just() || actUp.just() || actDown.just() {
			k.askSel = 1 - k.askSel
		}
		if actBack.just() {
			k.ask = false
			return true
		}
		if (actConfirm.just() && k.askT > 0.2) || click {
			g.kofiAnswer(k.askSel)
		}
		return true
	}
	cx, cy := ebiten.CursorPosition()
	moved := cx != g.kofiMX || cy != g.kofiMY
	g.kofiMX, g.kofiMY = cx, cy
	over := g.kofiOverMouse()
	if moved {
		k.sel = over
	}
	if over && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		k.sel = true
		g.kofiAskOpen()
		return true
	}
	if k.sel {
		switch {
		case actConfirm.just():
			g.kofiAskOpen()
		case actUp.just() || actLeft.just():
			k.sel = false
			if g.murrayIconShown() {
				g.murray.iconSel = true
			} else {
				g.mainSel = rows - 1
			}
		case actDown.just() || actRight.just():
			k.sel, g.mainSel = false, 0
		}
		return true
	}
	if !g.murrayIconShown() { // (with Murrey's icon the cycle passes through it first, menu_murray.go)
		if (actDown.just() && g.mainSel == rows-1) || (actUp.just() && g.mainSel == 0) {
			k.sel = true
			return true
		}
	}
	return false
}

// drawKofiCup: our own cup of coffee with a heart, 13x11 px, from its top left corner.
func drawKofiCup(dst *ebiten.Image, x, y float64, steam float64, body, rim, heart color.RGBA) {
	x, y = math.Round(x), math.Round(y)
	fillRect(dst, x+1, y+2, 9, 1, rim)   // the rim
	fillRect(dst, x+1, y+3, 9, 6, body)  // the cup
	fillRect(dst, x+2, y+9, 7, 1, body)  // the foot of the cup
	fillRect(dst, x+10, y+4, 2, 1, body) // the handle
	fillRect(dst, x+11, y+5, 1, 2, body)
	fillRect(dst, x+10, y+7, 2, 1, body)
	fillRect(dst, x+3, y+10, 5, 1, rim) // the saucer
	// the heart, in 5x4 px
	for _, p := range [][2]float64{{3, 4}, {4, 4}, {6, 4}, {7, 4}, {3, 5}, {4, 5}, {5, 5}, {6, 5}, {7, 5}, {4, 6}, {5, 6}, {6, 6}, {5, 7}} {
		fillRect(dst, x+p[0], y+p[1], 1, 1, heart)
	}
	// the steam: two wisps that sway one pixel
	s := math.Round(steam)
	fillRect(dst, x+3+s, y, 1, 2, rgba(0xf0eaff, 150))
	fillRect(dst, x+6-s, y, 1, 1, rgba(0xf0eaff, 110))
}

// drawKofi: the icon with its label.
func (g *Game) drawKofi(dst *ebiten.Image) {
	x, y, w, h := g.kofiRect()
	tier := g.menuTier()
	col, hot := menuTierColors(tier)
	bg, edge := rgba(0x05070e, 150), mixc(rgb(0x6a5a9a), tierText(tier), 0.4)
	lab := mixc(rgb(0xb8b0d0), tierText(tier), 0.55)
	if g.kofi.sel {
		bg, edge, lab = rgba(0x2a2040, 220), rgb(0xffffff), hot
	}
	_ = col
	fillRect(dst, x, y, w, h, bg)
	fillRect(dst, x, y, w, 1, edge)
	fillRect(dst, x, y+h-1, w, 1, edge)
	fillRect(dst, x, y, 1, h, edge)
	fillRect(dst, x+w-1, y, 1, h, edge)
	iy := y + math.Round((h-kofiIconH)/2)
	drawKofiCup(dst, x+kofiPadX, iy, math.Sin(g.time*2.0), rgb(0xf4ead8), rgb(0xc8b89a), rgb(0xe8506a))
	lx := x + kofiPadX + kofiIconW + kofiIconGap
	lw, _ := g.bubbleFor(kofiLabel, 1, 0, 0, true)
	g.textInBox(dst, kofiLabel, lx, y, lw, h, lab, 1, true)
}

// drawKofiAsk: the question over the dimmed menu.
func (g *Game) drawKofiAsk(dst *ebiten.Image) {
	if !g.kofi.ask {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, 170))
	x, y, w, h := kofiDlgRect()
	fillRect(dst, x, y, w, h, rgb(0x0e0a18))
	fillRect(dst, x, y, w, 3, rgb(0xe8506a))
	fillRect(dst, x, y+h-3, w, 3, rgb(0xe8506a))
	q := tr("¿Abrir la página del proyecto en el navegador?")
	qw, qh := g.bubbleFor(q, 1.5, 0, 0, true)
	g.textInBox(dst, q, x, y+16, w, qh+0*qw, rgb(0xf4f0ff), 1.5, true)
	g.textInBox(dst, kofiURL[len("https://"):], x, y+16+qh+14, w, 11, rgb(0x8a86a0), 1, true)
	g.textInBox(dst, tr(kofiNote), x, y+16+qh+14+11+6, w, 11, rgb(0x8a86a0), 1, true)
	for i, lbl := range []string{"SÍ", "NO"} {
		bx, by, bw, bh := kofiBtnRect(i)
		bg, tc := rgb(0x2a2a34), rgb(0xd8d4e8)
		if i == g.kofi.askSel {
			bg, tc = rgb(0x4a3a6a), rgb(0xffffff)
			fillRect(dst, bx-3, by-3, bw+6, 3, rgb(0xffffff))
			fillRect(dst, bx-3, by+bh, bw+6, 3, rgb(0xffffff))
		}
		fillRect(dst, bx, by, bw, bh, bg)
		g.textInBox(dst, tr(lbl), bx, by, bw, bh, tc, 1.5, true)
	}
}
