package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE PLAY HUD: one compact panel in the top left corner (it replaces the loose lines POINTS / KILLS /
// GENTE / GUARDIAS / forces that used to float over the map).
//
//	+--------------------------------------+
//	| [icon]23 [shield]2            01240  |   people left (scale 2; pops when it drops, gold for the last guests),
//	| [======progress bar=====-----------] |   guards (shield), points (scale 2, counting up). 2P: bar split by who killed
//	| BAJAS 12/35  7 5                     |   figures at scale 2; the 2P kills at scale 1 in each player's colour
//	| [clock] 1:23 [icons]   RETO 1/3      |   chips (RETO, CADENA) when they fit next to the icons...
//	| RETO OK  CADENA x4                   |   ...or on their own row (only then)
//	| POLICIA:2 FBI:1 ASESINO:1            |   forces on the scene (only when there are any)
//	+--------------------------------------+
//
// v1.4.1 (owner: "too big, it gets in the way"): 196 x 75 instead of 248 x 91; the words GENTE / GUARDIAS / PUNTOS
// became the person and shield icons and the place of the numbers; the BAJAS figures stay at scale 2 (asked before).
//
// Stars of the police stay top centre (drawStars); the help "?" and the trophy counter stay top right; the stealth
// phase panel stays on the right (650,34). Everything under the panel (item, ambulance, jail) starts at hudState.bottom.
// Points count up (animated), the bar eases; both are updated in updatePlay, so a pause freezes them.
// ---------------------------------------------------------------------------

const (
	hudX, hudY = 16.0, 16.0 // 16 px from the screen edges (as the trophy counter)
	hudW       = 196.0
	hudPad     = 8.0
	hudRow1Y   = 0.0  // people / guards / points (text box top of the scale-2 figures; glyphs ~6..24 inside)
	hudBarY    = 28.0 // relative to hudY
	hudRowBY   = 29.0 // BAJAS row (text box top of the scale-2 figures; the box is 32 high, the glyphs sit in its middle)
	hudRowTY   = 56.0 // TIME row (clock + M:SS)
	hudRowCY   = 67.0 // chips row (when it is needed), then the forces rows
	hudRowDY   = 11.0 // pitch of the scale-1 rows under the TIME row
	hudBaseH   = 75.0 // height without chips row and forces (>= 6 px under the ink of the last row)
)

type hudState struct {
	pts    float64 // points shown (counts up to g.points)
	bar    float64 // progress shown, 0..1
	people int     // last people count (to pop the number when it drops)
	pop    float64 // seconds left of the pop flash
	bottom float64 // y of the first free line under the panel (set when drawn)
	hit    bool    // a character was drawn over the panel in the last frame (hudhide.go)
	hold   float64 // seconds left before the panel may come back
	hide   float64 // 0 = fully shown, 1 = hidden (zero value: shown)
	armed  bool    // a player is being drawn: hudTouch counts (hudhide.go)
	boxes  []Rect  // the players drawn this frame (hudhide.go): the kill plate keeps off them
	mini   int     // the spot of the kill plate (hudsize.go)
	info   int     // the detail box of a chip that is open (hudinfo.go): hudInfoNone / hudInfoReto / hudInfoObj
}

func (h *hudState) reset(g *Game) {
	*h = hudState{pts: float64(g.points), bar: g.hudProgress(), people: g.hudCounts().people, bottom: hudY + hudCurBaseH() + 4}
}

// hudCounts: everything the panel shows, computed in one place (the draw and the tests use it).
type hudCounts struct {
	people, guards, killers int
	forces                  []string // "POLICIA:2", "FBI:1"... (police tiers present) + killers
}

func (g *Game) hudCounts() hudCounts {
	var c hudCounts
	for _, gu := range g.guests {
		if !gu.out() && !g.bossIsDJ(gu) {
			c.people++
		}
	}
	for _, gd := range g.guards {
		if !gd.dead {
			c.guards++
		}
	}
	byKind := map[int]int{}
	for _, cp := range g.cops {
		if !cp.medic && cp.state != cLeave {
			byKind[cp.kind]++
		}
	}
	for _, s := range g.allSlashers() {
		if s.state != slGone {
			c.killers++
		}
	}
	for _, k := range []int{unitPolice, unitFBI, unitMilitary, unitSWAT, unitRangers} {
		if n := byKind[k]; n > 0 {
			c.forces = append(c.forces, fmt.Sprintf("%s:%d", starLabel(k), n))
		}
	}
	if c.killers > 0 {
		c.forces = append(c.forces, fmt.Sprintf("ASESINO:%d", c.killers))
	}
	return c
}

// hudProgress: how much of the party is done (0..1), by the people who are already out.
func (g *Game) hudProgress() float64 {
	if g.total <= 0 {
		return 0
	}
	return clampF(float64(g.total-g.aliveCount())/float64(g.total), 0, 1)
}

// updateHUD runs the animations of the panel (called from updatePlay).
func (g *Game) updateHUD(dt float64) {
	h := &g.hud
	if d := float64(g.points) - h.pts; d < 0 || d > 1e7 {
		h.pts = float64(g.points)
	} else if d > 0 {
		h.pts = math.Min(float64(g.points), h.pts+math.Max(1, d*math.Min(1, dt*12)))
	}
	h.bar += (g.hudProgress() - h.bar) * math.Min(1, dt*6)
	if p := g.hudCounts().people; p != h.people {
		if p < h.people {
			h.pop = 0.35
		}
		h.people = p
	}
	if h.pop > 0 {
		h.pop -= dt
	}
	h.stepHide(dt)
	if g.bandOn() {
		h.hide, h.hold = 0, 0 // nothing of the HUD is over the stage
	}
	g.updateHUDInfo() // a click on the RETO / OBJ chip: its detail box (hudinfo.go)
}

// hudLerp mixes two colours.
func hudLerp(a, b color.RGBA, t float64) color.RGBA {
	t = clampF(t, 0, 1)
	return color.RGBA{uint8(lerp(float64(a.R), float64(b.R), t)), uint8(lerp(float64(a.G), float64(b.G), t)), uint8(lerp(float64(a.B), float64(b.B), t)), 255}
}

// drawPersonIcon: the little guest of the GENTE counter (9x14).
func drawPersonIcon(dst *ebiten.Image, x, y float64, c color.RGBA) {
	dark := rgb(0x1a0c10)
	fillRect(dst, x+1, y-1, 7, 7, dark)
	fillRect(dst, x-1, y+5, 11, 10, dark)
	fillRect(dst, x+2, y, 5, 5, c)               // head
	fillRect(dst, x, y+6, 9, 5, c)               // shoulders and chest
	fillRect(dst, x+1, y+11, 3, 3, c)            // legs
	fillRect(dst, x+5, y+11, 3, 3, c)            //
	fillRect(dst, x+3, y+2, 1, 1, dark)          // eyes
	fillRect(dst, x+5, y+2, 1, 1, dark)          //
	fillRect(dst, x+4, y+6, 1, 3, shade(c, 0.7)) // jacket line
}

// drawHUDPanel paints the panel and returns nothing; the y under it is left in g.hud.bottom.
func (g *Game) drawHUDPanel(dst *ebiten.Image) {
	cnt := g.hudCounts()
	lines := g.hudForceLines(cnt.forces)
	g.hud.bottom = hudY + hudPanelH(g.hudRows(len(lines))) + 3 // the column under the panel keeps its place while hidden
	g.withHudFade(dst, func(d *ebiten.Image) {
		if hudSmall {
			g.paintHUDSmall(d, cnt, lines)
		} else {
			g.paintHUDPanel(d, cnt, lines)
		}
	})
	g.drawHUDMini(dst) // the kill count while the panel is hidden (hudsize.go)
	g.hud.boxes = g.hud.boxes[:0]
}

// hudPanelH: the height of the panel with n scale-1 rows under the TIME row (chips row + forces).
func hudPanelH(n int) float64 {
	return hudCurBaseH() + hudRowPitchNow()*float64(maxI(n, 0))
}

func (g *Game) paintHUDPanel(dst *ebiten.Image, cnt hudCounts, lines []string) {
	h := &g.hud
	chipLines := g.hudChipLines()
	rows := len(lines) + len(chipLines)
	ph := hudPanelH(rows)
	px, py := hudX, hudY
	fillRect(dst, px, py, hudW, ph, rgba(0x08060f, 175))
	edge := rgba(0x6a5a9a, 190)
	fillRect(dst, px, py, hudW, 1, edge)
	fillRect(dst, px, py+ph-1, hudW, 1, edge)
	fillRect(dst, px, py, 1, ph, edge)
	fillRect(dst, px+hudW-1, py, 1, ph, edge)

	// ---- people left: icon + number (scale 2), then the guards: shield + number
	people := cnt.people
	numCol := g.hudPeopleColor(people)
	r1 := py + hudRow1Y
	drawPersonIcon(dst, px+hudPad, r1+8, numCol)
	ns := itoa(people)
	nx := px + hudPad + 15
	g.drawText(dst, ns, nx, r1, numCol, 2)
	gx := nx + math.Max(g.textW(ns, 2), 24) + 8 // the guards do not move with one or two digits
	drawGuardIcon(dst, gx, r1+11)
	g.drawText(dst, itoa(cnt.guards), gx+10, r1+7, rgb(0xff9a60), 1)

	// ---- points (counts up), right aligned
	pts := g.points
	if g.mode == ModePlay {
		pts = int(math.Round(h.pts))
	}
	ps := fmt.Sprintf("%04d", pts)
	right := px + hudW - hudPad
	g.drawText(dst, ps, right-g.textW(ps, 2), r1, rgb(0xb88cff), 2)

	// ---- progress bar (the thin line): how much of the party is done
	g.paintHUDBar(dst, px+hudPad, py+hudBarY, hudW-2*hudPad, 3)

	// ---- kills: the figures at scale 2; the word BAJAS and the 2P kills at scale 1, centred on the same line
	ry := py + hudRowBY
	ry1 := ry + 8
	kw := "BAJAS"
	g.drawText(dst, kw, px+hudPad, ry1, rgb(0xff6aa8), 1)
	kx := px + hudPad + g.textW(kw+" ", 1)
	ks := g.hudKillText()
	g.drawText(dst, ks, kx, ry, rgb(0xff6aa8), 2)
	if g.is2P() {
		x := kx + g.textW(ks, 2) + 10
		for i, pl := range g.players() {
			c := ringColor(pl)
			s := itoa(g.run.killsOf(i))
			g.drawText(dst, s, x, ry1, color.RGBA{c[0], c[1], c[2], 255}, 1)
			x += g.textW(s, 1) + 6
		}
	}

	// ---- the time of the level (the one the speed bonus counts)
	g.drawHUDClock(dst, px+hudPad, py+hudRowTY)
	g.drawHUDStatus(dst, g.hudIconsX(), py+hudRowTY+hudIconDY) // status icons (hudicons.go): right of the clock, only the active ones
	cy := py + hudRowTY
	fy := py + hudRowCY
	if len(chipLines) > 0 { // the chips do not fit next to the icons: their own row(s), left aligned
		for k, cl := range chipLines {
			g.drawChipList(dst, cl, px+hudPad, cy+hudRowDY*float64(k+1), false)
		}
		fy += hudRowDY * float64(len(chipLines))
	} else {
		g.drawChipsAt(dst, right, cy, true) // RETO / OBJ / CADENA on the TIME row, right aligned
	}

	// ---- forces on the scene
	for i, l := range lines {
		g.drawText(dst, l, px+hudPad, fy+hudRowDY*float64(i), rgb(0x90c8ff), 1)
	}
}

// hudPeopleColor: the colour of the people counter (pops white when it drops, gold for the last guests).
func (g *Game) hudPeopleColor(people int) color.RGBA {
	if g.hud.pop > 0 {
		return hudLerp(rgb(0xff8070), rgb(0xffffff), g.hud.pop/0.35)
	}
	if a := g.aliveCount(); a >= 1 && a <= lastGuestsMax && g.mode == ModePlay {
		return hudLerp(rgb(0xff8070), rgb(0xffd860), 0.5+0.5*math.Sin(g.time*4)) // the last guests: the number glows gold
	}
	return rgb(0xff8070)
}

// paintHUDBar: the progress line, bh px high (2P: split by who killed).
func (g *Game) paintHUDBar(dst *ebiten.Image, bx, by, bw, bh float64) {
	h := &g.hud
	fillRect(dst, bx-1, by-1, bw+2, bh+2, rgb(0x14102a))
	fillRect(dst, bx, by, bw, bh, rgb(0x2a2440))
	fw := math.Round(bw * clampF(h.bar, 0, 1))
	if g.is2P() {
		k0, k1 := g.run.killsOf(0), g.run.killsOf(1)
		w0 := 0.0
		if k0+k1 > 0 {
			w0 = math.Round(fw * float64(k0) / float64(k0+k1))
		}
		c0, c1 := ringColor(g.players()[0]), ringColor(g.players()[1])
		fillRect(dst, bx, by, w0, bh, color.RGBA{c0[0], c0[1], c0[2], 255})
		fillRect(dst, bx+w0, by, fw-w0, bh, color.RGBA{c1[0], c1[1], c1[2], 255})
		if k0+k1 == 0 {
			fillRect(dst, bx, by, fw, bh, rgb(0x9a90c0))
		}
	} else {
		fillRect(dst, bx, by, fw, bh, hudLerp(rgb(0xff6aa8), rgb(0x60ff80), h.bar))
	}
	if fw >= 2 { // a lighter top line gives the fill a little relief
		fillRect(dst, bx, by, fw, 1, rgba(0xffffff, 70))
	}
}

// drawGuardIcon: the little shield of the guards counter (7x8, dark edge).
func drawGuardIcon(dst *ebiten.Image, x, y float64) {
	dark, c := rgb(0x1a0c10), rgb(0xff9a60)
	fillRect(dst, x-1, y-1, 9, 7, dark)
	fillRect(dst, x, y+6, 7, 2, dark)
	fillRect(dst, x+1, y+8, 5, 1, dark)
	fillRect(dst, x, y, 7, 5, c)
	fillRect(dst, x+1, y+5, 5, 2, c)
	fillRect(dst, x+2, y+7, 3, 1, c)
	fillRect(dst, x+3, y+1, 1, 5, shade(c, 0.6))
}

// hudForceLines packs the forces ("POLICIA:2") into at most two lines of the panel width.
func (g *Game) hudForceLines(forces []string) []string {
	var lines []string
	cur := ""
	for _, f := range forces {
		try := f
		if cur != "" {
			try = cur + " " + f
		}
		if cur != "" && g.textW(try, 1) > hudCurW()-2*hudPad {
			lines = append(lines, cur)
			cur = f
			continue
		}
		cur = try
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > 2 {
		lines = lines[:2]
	}
	return lines
}

// hudChip: one chip of the TIME row (RETO x3 of the debug RETO DE HOY, RETO of reto.go, CADENA xN).
type hudChip struct {
	s     string
	c     color.RGBA
	flag  bool
	medal bool // the objective of the level (levelobjectives.go): a tiny medal instead of the flag
	info  int  // hudInfoReto / hudInfoObj: a click on the chip opens its detail box (hudinfo.go); 0 = not clickable
}

const hudChipGap = 10.0

// hudChips: the chips that apply right now, left to right.
func (g *Game) hudChips() []hudChip {
	if g.stealth || g.mode != ModePlay {
		return nil
	}
	var out []hudChip
	if g.challenge {
		s := "RETO x3"
		if left, ok := g.dailyTimeLeft(); ok { // RETO DE HOY "Contrarreloj": the time left, red in the last minute
			s = "RETO " + hudClockText(left)
		}
		col := rgb(0xff9030)
		if left, ok := g.dailyTimeLeft(); ok && left < 60 && int(g.time*2)%2 == 0 {
			col = rgb(0xff4a3a)
		}
		out = append(out, hudChip{s: s, c: col, flag: true})
	}
	if s, c := g.retoChip(); s != "" { // the RETO of every 2 or 3 parties (reto.go)
		out = append(out, hudChip{s: s, c: color.RGBA{c[0], c[1], c[2], 255}, flag: true, info: hudInfoReto})
	}
	if s, c := g.objChip(); s != "" { // the objective of the level, for its medal (levelobjectives.go)
		out = append(out, hudChip{s: s, c: c, medal: true, info: hudInfoObj})
	}
	if n := maxI(g.chainNow(0), g.chainNow(1)); n >= 2 {
		out = append(out, hudChip{s: fmt.Sprintf("CADENA x%d", n), c: rgb(0x60e0ff)})
	}
	return out
}

// hudChipW: the width of a chip (the flag takes 9 px before the text).
func (g *Game) hudChipW(c hudChip) float64 {
	w := g.textW(c.s, 1)
	if c.flag || c.medal {
		w += 9
	}
	return w
}

// hudChipsW: the width of every chip with their gaps.
func (g *Game) hudChipsW(chips []hudChip) float64 {
	w := 0.0
	for i, c := range chips {
		if i > 0 {
			w += hudChipGap
		}
		w += g.hudChipW(c)
	}
	return w
}

// hudChipRow: the chips need their own row (they do not fit right of the clock and the status icons).
func (g *Game) hudChipRow() bool {
	chips := g.hudChips()
	if len(chips) == 0 {
		return false
	}
	left := g.hudIconsX()
	if hudSmall { // the small panel has no clock on that row: only the icons take room there
		ic := g.hudIcons()
		return len(ic) == 0 || hudX+hudSmallW-hudPad-g.hudChipsW(chips) < hudX+hudPad+hudStripW(ic)+hudChipGap
	}
	if ic := g.hudIcons(); len(ic) > 0 {
		left += hudStripW(ic)
	}
	return hudX+hudW-hudPad-g.hudChipsW(chips) < left+hudChipGap
}

// hudChipLines: when the chips do not fit on the TIME row, the rows under it, each one inside the panel (a chip
// that does not fit next to the previous one starts a new row). nil = they fit on the TIME row.
func (g *Game) hudChipLines() [][]hudChip {
	if !g.hudChipRow() {
		return nil
	}
	room := hudCurW() - 2*hudPad
	var out [][]hudChip
	var cur []hudChip
	for _, c := range g.hudChips() {
		if len(cur) > 0 && g.hudChipsW(append(append([]hudChip(nil), cur...), c)) > room {
			out = append(out, cur)
			cur = nil
		}
		cur = append(cur, c)
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// drawChipsAt: the chips from x (left aligned) or ending at x (alignRight).
func (g *Game) drawChipsAt(dst *ebiten.Image, x, y float64, alignRight bool) {
	g.drawChipList(dst, g.hudChips(), x, y, alignRight)
}

func (g *Game) drawChipList(dst *ebiten.Image, chips []hudChip, x, y float64, alignRight bool) {
	if alignRight {
		x -= g.hudChipsW(chips)
	}
	for _, c := range chips {
		g.drawChipHot(dst, c, x, y) // hover / open: the chip lights up (hudinfo.go)
		tx := x
		if c.flag {
			drawChallengeFlag(dst, x, y+2, c.c) // centred on the capitals of the chip
			tx += 9
		}
		if c.medal {
			drawChipMedal(dst, x, y+1, c.c)
			tx += 9
		}
		g.drawText(dst, c.s, tx, y, c.c, 1)
		x += g.hudChipW(c) + hudChipGap
	}
}

// drawChipMedal: the 6x8 medal icon of the objective chip (ribbon + disc in the chip colour, dark edge).
func drawChipMedal(dst *ebiten.Image, x, y float64, c color.RGBA) {
	dark := rgb(0x1a0c10)
	fillRect(dst, x+1, y, 1, 3, rgb(0xd02a3a))
	fillRect(dst, x+4, y, 1, 3, rgb(0x2a5ad0))
	fillRect(dst, x, y+3, 6, 5, dark)
	fillRect(dst, x+1, y+3, 4, 5, c)
	fillRect(dst, x, y+4, 6, 3, c)
	fillRect(dst, x+2, y+4, 1, 1, rgb(0xffffff))
}

// drawChallengeFlag: the 6x7 flag icon of the RETO chip (whole pixels, dark edge).
func drawChallengeFlag(dst *ebiten.Image, x, y float64, c color.RGBA) {
	dark := rgb(0x1a0c10)
	fillRect(dst, x, y, 1, 7, rgb(0xd8d0f0))
	fillRect(dst, x+1, y, 5, 1, dark)
	fillRect(dst, x+1, y+1, 5, 3, c)
	fillRect(dst, x+1, y+4, 4, 1, dark)
}

// hudClockColor: the colour of the level time. Green while the full speed bonus is within reach (<3:00), amber while
// there is still some (<5:00), grey after. For 1.5 s after crossing a threshold it flashes to white in hard steps
// (no blur, no fade).
func hudClockColor(t float64) color.RGBA {
	green, amber, grey := rgb(0x60e090), rgb(0xffc040), rgb(0x9a94b0)
	var c color.RGBA
	var since float64
	switch {
	case t < timeFastS:
		c, since = green, -1
	case t < timeMidS:
		c, since = amber, t-timeFastS
	default:
		c, since = grey, t-timeMidS
	}
	if since >= 0 && since < 1.5 && int(since/0.25)%2 == 0 {
		return rgb(0xffffff)
	}
	return c
}

// hudClockText: M:SS (minutes are not capped: 12:05, 104:09).
func hudClockText(t float64) string {
	if t < 0 {
		t = 0
	}
	return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60)
}

// drawHUDClock: a 7x7 clock icon and the time, on the TIME row of the panel.
func (g *Game) drawHUDClock(dst *ebiten.Image, x, y float64) { g.drawHUDClockAt(dst, x, y, y) }

// drawHUDClockAt: the icon at height y, the figures with their text box at ty.
func (g *Game) drawHUDClockAt(dst *ebiten.Image, x, y, ty float64) {
	c := hudClockColor(g.clockTime())
	dark := rgb(0x1a0c10)
	fillRect(dst, x, y, 7, 7, dark)
	fillRect(dst, x+1, y+1, 5, 5, c)
	fillRect(dst, x+2, y+2, 3, 3, dark)
	fillRect(dst, x+3, y+2, 1, 2, c) // minute hand
	fillRect(dst, x+3, y+3, 2, 1, c) // hour hand
	g.drawText(dst, hudClockText(g.clockTime()), x+11, ty, c, 1)
}

// hudSideGap: the free space between the HUD panel and the first note under it.
const hudSideGap = 12.0

// hudSide: the y of each note stacked in the column under the HUD panel (OBJETO, ambulance, jail), one under the
// other and never touching: a block only takes room when it is on screen. x is always hudX. v1.5.0: the stamina bar
// is no longer here: it is drawn over the head of each player (sprintbar.go).
func (g *Game) hudSide() (obj, rev, jail float64) {
	y := g.hud.bottom - 3 + hudSideGap + g.cdLineH() // the countdown line goes first (countdown.go)
	lines := 1
	if g.is2P() {
		lines = 2
	}
	obj = y
	for _, pl := range g.players() {
		if pl.item != "" && g.mode == ModePlay {
			y += 12*float64(lines) + 2 + 6 // the row(s), then 12 px to the next block (the stamina row used to give them)
			break
		}
	}
	rev = y
	if g.is2P() {
		y += g.reviveHudH() // one line, or the box "Tu compañero ha muerto..." (revive.go)
	}
	jail = y
	return
}
