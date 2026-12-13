package game

import (
	"flag"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// THE SIZE OF THE HUD PANEL (v1.9.210, owner: "the counter at the top left is too big"): TAB or the □ button of a
// gamepad (the keys of the old minimap, which is gone) switch the panel of hud.go between BIG (196x75, the default) and
// SMALL (156x41, everything at scale 1). One panel, so one preference for both players; it is kept in settings.json
// ("hud_small"; a file without it: big).
//
// When a player comes near the panel it fades out (hudhide.go) and only the kill count (the figures of BAJAS: kills /
// everybody of the party) stays, on a small plate in a spot of the same corner where no player is.
// ---------------------------------------------------------------------------

// hudSmall: the panel is the small one. Saved in settings.json "hud_small".
var hudSmall bool

// hudSmallF: the debug flag of the captures (like every debug flag it freezes the progress).
var hudSmallF = flag.Bool("hudsmall", false, "start with the small HUD panel (TAB or the pad's square switch it) (debug)")

const (
	hudSmallW     = 156.0
	hudSmallBaseH = 41.0 // two rows and the bar
	hudSmallRowY  = 34.0 // text box top of the first optional row (status icons, chips, forces)
	hudSmallRowDY = 12.0
)

// hudNearF: debug flag of the captures: half a second into the party player 1 stands by the HUD corner (1: on it,
// 2: a few steps beside it), to look at the kill plate.
var hudNearF = flag.Int("hudnear", 0, "in the party: put player 1 on (1) or beside (2) the top left panel (debug)")

// hudSizePadButton: □ switches the size on a pad, only while no action of the settings uses it.
const hudSizePadButton = ebiten.StandardGamepadButtonRightLeft

func hudSizePadFree() bool { return !padButtonUsed(hudSizePadButton) }

// hardware access for the tests
var (
	hudSizeKeyFn = inpututil.IsKeyJustPressed
	hudSizePadFn = func() bool {
		if !hudSizePadFree() {
			return false
		}
		for _, id := range padList() {
			if padJustFn(id, hudSizePadButton) {
				return true
			}
		}
		return false
	}
)

// updateHUDSize: TAB or □ switch the panel and the choice is saved (called by updatePlay).
func (g *Game) updateHUDSize() {
	if n := *hudNearF; n > 0 && g.time > 0.5 {
		*hudNearF = 0
		at := [2]Vec{{hudX + 40, hudY + 62}, {hudX + hudCurW() + 55, hudY + 70}}[minI(n, 2)-1]
		g.p.pos = Vec{(at.X - g.camI.X) / wk, (at.Y - g.camI.Y) / wk}
	}
	if !bandHUD && (hudSizeKeyFn(ebiten.KeyTab) || hudSizePadFn()) { // the band has one size
		hudSmall = !hudSmall
		saveBindings()
	}
}

// hudCurW: the width of the panel now.
func hudCurW() float64 {
	if hudSmall {
		return hudSmallW
	}
	return hudW
}

// hudCurBaseH: the height of the panel without optional rows.
func hudCurBaseH() float64 {
	if hudSmall {
		return hudSmallBaseH
	}
	return hudBaseH
}

// hudRows: the optional rows of the panel: the status icons (only the small panel gives them a row of their own), the
// chips that do not share a row and the forces.
func (g *Game) hudRows(forceLines int) int {
	n := forceLines + len(g.hudChipLines())
	if hudSmall && len(g.hudIcons()) > 0 {
		n++
	}
	return n
}

// hudChipRowsY: where the first row of chips of hudChipLines goes (text box top).
func (g *Game) hudChipRowsY() float64 {
	if !hudSmall {
		return hudY + hudRowTY + hudRowDY
	}
	y := hudY + hudSmallRowY
	if len(g.hudIcons()) > 0 {
		y += hudSmallRowDY
	}
	return y
}

func hudRowPitchNow() float64 {
	if hudSmall {
		return hudSmallRowDY
	}
	return hudRowDY
}

// hudChipShareY: the row the chips are on when they need none of their own: the TIME row, or the row of the icons.
func hudChipShareY() float64 {
	if hudSmall {
		return hudY + hudSmallRowY
	}
	return hudY + hudRowTY
}

// paintHUDSmall: the small panel.
//
//	[person]23 [shield]2            [clock]1:23
//	[===== progress bar =====----------------]
//	BAJAS 12/35 7 5                      01240
//	[status icons]              RETO / OBJ ...   (only when there are any)
//	POLICIA:2 ASESINO:1                          (only when there are any)
func (g *Game) paintHUDSmall(dst *ebiten.Image, cnt hudCounts, lines []string) {
	h := &g.hud
	ph := hudSmallBaseH + hudSmallRowDY*float64(g.hudRows(len(lines)))
	px, py := hudX, hudY
	paintHUDPlate(dst, px, py, hudSmallW, ph, 175)
	right := px + hudSmallW - hudPad

	// ---- people left, guards, the time
	numCol := g.hudPeopleColor(cnt.people)
	r1 := py + 2
	drawSmallPersonIcon(dst, px+hudPad, r1+4, numCol)
	ns := itoa(cnt.people)
	nx := px + hudPad + 10
	g.drawText(dst, ns, nx, r1, numCol, 1)
	gx := nx + math.Max(g.textW(ns, 1), 12) + 8
	drawGuardIcon(dst, gx, r1+4)
	g.drawText(dst, itoa(cnt.guards), gx+10, r1, rgb(0xff9a60), 1)
	cs := hudClockText(g.clockTime())
	g.drawHUDClockAt(dst, right-g.textW(cs, 1)-11, r1+5, r1)

	g.paintHUDBar(dst, px+hudPad, py+19, hudSmallW-2*hudPad, 2)

	// ---- kills and points
	r2 := py + 22
	ks := "BAJAS " + g.hudKillText()
	g.drawText(dst, "BAJAS", px+hudPad, r2, rgb(0xff6aa8), 1)
	g.drawText(dst, g.hudKillText(), px+hudPad+g.textW("BAJAS ", 1), r2, rgb(0xff6aa8), 1)
	if g.is2P() {
		x := px + hudPad + g.textW(ks, 1) + 8
		for i, pl := range g.players() {
			c := ringColor(pl)
			s := itoa(g.run.killsOf(i))
			g.drawText(dst, s, x, r2, color.RGBA{c[0], c[1], c[2], 255}, 1)
			x += g.textW(s, 1) + 6
		}
	}
	pts := g.points
	if g.mode == ModePlay {
		pts = int(math.Round(h.pts))
	}
	ps := fmt.Sprintf("%04d", pts)
	g.drawText(dst, ps, right-g.textW(ps, 1), r2, rgb(0xb88cff), 1)

	// ---- optional rows
	y := py + hudSmallRowY
	if len(g.hudIcons()) > 0 {
		g.drawHUDStatus(dst, px+hudPad, y+3)
	}
	chipLines := g.hudChipLines()
	if len(chipLines) > 0 {
		cy := g.hudChipRowsY()
		for k, cl := range chipLines {
			g.drawChipList(dst, cl, px+hudPad, cy+hudSmallRowDY*float64(k), false)
		}
	} else {
		g.drawChipsAt(dst, right, hudChipShareY(), true)
	}
	fy := py + hudSmallRowY + hudSmallRowDY*float64(g.hudRows(0))
	for i, l := range lines {
		g.drawText(dst, l, px+hudPad, fy+hudSmallRowDY*float64(i), rgb(0x90c8ff), 1)
	}
}

// drawSmallPersonIcon: the 7x10 guest of the small panel.
func drawSmallPersonIcon(dst *ebiten.Image, x, y float64, c color.RGBA) {
	dark := rgb(0x1a0c10)
	fillRect(dst, x+1, y-1, 5, 5, dark)
	fillRect(dst, x-1, y+3, 9, 8, dark)
	fillRect(dst, x+2, y, 3, 3, c)
	fillRect(dst, x, y+4, 7, 4, c)
	fillRect(dst, x+1, y+8, 2, 2, c)
	fillRect(dst, x+4, y+8, 2, 2, c)
}

// paintHUDPlate: the dark box with its 1 px edge.
func paintHUDPlate(dst *ebiten.Image, x, y, w, h float64, a uint8) {
	fillRect(dst, x, y, w, h, rgba(0x08060f, a))
	edge := rgba(0x6a5a9a, 190)
	fillRect(dst, x, y, w, 1, edge)
	fillRect(dst, x, y+h-1, w, 1, edge)
	fillRect(dst, x, y, 1, h, edge)
	fillRect(dst, x+w-1, y, 1, h, edge)
}

// hudKillText: the figures of BAJAS (kills / everybody the party had), the same on the panel and on the small plate.
func (g *Game) hudKillText() string {
	return fmt.Sprintf("%d/%d", g.total-g.aliveCount(), g.total)
}

// ---- the kill plate shown while the panel is hidden -----------------------------------------------------

const (
	hudMiniH   = 18.0
	hudMiniPad = 6.0
	hudMiniGap = 8.0 // from any player
)

// hudMiniRect: where the plate goes: the corner of the panel; with a player there, another corner of the room the
// panel takes, or right of it / under it. It stays where it is while that spot is free (no jumping about).
func (g *Game) hudMiniRect() (x, y, w, h float64) {
	w, h = math.Ceil(g.textW(g.hudKillText(), 1))+2*hudMiniPad, hudMiniH
	pw := hudCurW()
	ph := math.Max(g.hud.bottom-3-hudY, hudCurBaseH())
	spots := [...][2]float64{
		{hudX, hudY}, {hudX + pw - w, hudY}, {hudX, hudY + ph - h}, {hudX + pw - w, hudY + ph - h},
		{hudX + pw + 100, hudY}, {hudX, hudY + ph + 120},
	}
	free := func(i int) bool {
		sx, sy := spots[i][0], spots[i][1]
		for _, b := range g.hud.boxes {
			if sx < b.X+b.W+hudMiniGap && sx+w > b.X-hudMiniGap && sy < b.Y+b.H+hudMiniGap && sy+h > b.Y-hudMiniGap {
				return false
			}
		}
		return true
	}
	if i := g.hud.mini; i < 0 || i >= len(spots) || !free(i) {
		for k := range spots {
			if free(k) {
				g.hud.mini = k
				break
			}
		}
	}
	i := clampI(g.hud.mini, 0, len(spots)-1)
	return math.Round(spots[i][0]), math.Round(spots[i][1]), w, h
}

// drawHUDMini: the kill count in the place of the hidden panel, with the opposite alpha.
func (g *Game) drawHUDMini(dst *ebiten.Image) {
	a := 1 - g.hudAlpha()
	if a <= 0 || g.mode != ModePlay {
		return
	}
	x, y, w, h := g.hudMiniRect()
	paint := func(d *ebiten.Image) {
		paintHUDPlate(d, x, y, w, h, 175)
		g.drawText(d, g.hudKillText(), x+hudMiniPad, y+1, rgb(0xff6aa8), 1)
	}
	g.recPanel(x, y, w, h)
	g.withAlpha(dst, a, paint)
}
