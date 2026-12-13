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
// THE DETAIL BOX OF THE HUD CHIPS (owner, v1.6.x): a click on the chip "RETO ..." (reto.go) or "OBJ ..."
// (levelobjectives.go) of the HUD panel opens a box right of the panel with the whole text: the RETO (name,
// description, progress, points) or the objective of the party (goal, what is special, progress, the medal).
//
//   - mouse: the chips light up under the pointer (drawChipHot) and a small "Clic: ver detalles" shows where the box
//     goes; a click on a chip opens its box, a second click on it (or any click elsewhere) closes it.
//   - keyboard: Q (fixed, only when no action of the settings uses it) goes RETO -> OBJ -> closed.
//   - it never pauses the party and touches no game state: g.hud.info only (reset with the HUD at every party).
//   - the box is closed by itself when its chip goes away (stealth, end of the party...) and it moves under the police
//     stars when they would touch it. The cards and the news are in the message bar at the bottom (msgbar.go, v1.7.0):
//     the box no longer gives way to them nor pushes them down.
// ---------------------------------------------------------------------------

const (
	hudInfoNone = iota
	hudInfoReto
	hudInfoObj
)

const (
	hudInfoSideGap = 12.0  // right of the HUD panel
	hudInfoPad     = 10.0  // text inside the box
	hudInfoInnerW  = 300.0 // the longest line before it wraps
	hudInfoLineH   = 12.0
	hudInfoGap     = 12.0 // to any other box (the police stars)
	hudChipHitPX   = 3.0  // the hit box of a chip grows this much left and right (the gap between chips is 10)
	hudChipHitH    = 11.0 // one scale-1 row of the panel (hudRowDY): the hit boxes of two rows never overlap
)

// hudInfoKey: the fixed key of the keyboard (free in a party: see input.go / input2.go).
const hudInfoKey = ebiten.KeyQ

// hudInfoDemo: the debug flag -hudinfo N (captures): 1 opens the RETO box, 2 the OBJ box, 3 puts the pointer on the
// OBJ chip (hover). Any debug flag freezes the progress (main.go debugFlagsActive).
var hudInfoDemo = flag.Int("hudinfo", 0, "in the party: open the detail box of the RETO (1) / OBJ (2) chip, or hover the OBJ chip (3) (debug)")

// hardware access for the tests
var (
	hudInfoCursorFn = stageCursor
	hudInfoClickFn  = func() bool { return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) }
	hudInfoKeyFn    = inpututil.IsKeyJustPressed
)

func init() {
	for k, v := range map[string]string{
		"Clic: ver detalles":                      "Click: details",
		"Clic o Q: cerrar":                        "Click or Q: close",
		"Clic: cerrar · Q: ver objetivo":          "Click: close · Q: see goal",
		"OBJETIVO · %s":                           "GOAL · %s",
		"Progreso: %d/%d":                         "Progress: %d/%d",
		"Tiempo restante: %d:%02d":                "Time left: %d:%02d",
		"Aguanta sin bajas tuyas: %d:%02d":        "Hold on without your kills: %d:%02d",
		"Estado: en curso":                        "Status: in progress",
		"Estado: cumplido":                        "Status: done",
		"Estado: cumplido, cobras al ganar":       "Status: done, paid when you win",
		"Estado: fallado":                         "Status: failed",
		"Recompensa: +%d puntos al ganar":         "Reward: +%d points if you win",
		"Premio: la medalla de esta fiesta":       "Prize: the medal of this party",
		"Gana la fiesta con el objetivo cumplido": "Win the party with the goal done",
		"Ya tienes la medalla de esta fiesta":     "You already have this party's medal",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// hudChipBox: the screen box of one chip of the HUD panel (where it is drawn, see paintHUDPanel).
type hudChipBox struct {
	c          hudChip
	x, y, w, h float64 // the chip as drawn (icon + text), y = top of the text box
}

// chipListBoxes: the boxes of chips drawn from x (or ending at x) on the row y; the same walk as drawChipList.
func (g *Game) chipListBoxes(chips []hudChip, x, y float64, alignRight bool) []hudChipBox {
	if alignRight {
		x -= g.hudChipsW(chips)
	}
	var out []hudChipBox
	for _, c := range chips {
		w := g.hudChipW(c)
		out = append(out, hudChipBox{c, x, y, w, hudChipHitH - 2})
		x += w + hudChipGap
	}
	return out
}

// hudChipBoxes: every chip of the panel now, where paintHUDPanel draws it.
func (g *Game) hudChipBoxes() []hudChipBox {
	if g.bandOn() { // in the column of the band (topband.go)
		var out []hudChipBox
		for k, r := range g.bandGoalRows() {
			y := bandRow1Y + float64(k)*(bandRow2Y-bandRow1Y) - bandH
			c := hudChip{s: r.name, c: r.c, info: r.info}
			out = append(out, hudChipBox{c, bandSideX, y, bandSideR - bandSideX, bandRowH - 2})
		}
		return out
	}
	if lines := g.hudChipLines(); len(lines) > 0 {
		var out []hudChipBox
		for k, cl := range lines {
			out = append(out, g.chipListBoxes(cl, hudX+hudPad, g.hudChipRowsY()+hudRowPitchNow()*float64(k), false)...)
		}
		return out
	}
	return g.chipListBoxes(g.hudChips(), hudX+hudCurW()-hudPad, hudChipShareY(), true)
}

// hit: the point is on the chip (a little wider than the ink, one panel row high).
func (b hudChipBox) hit(mx, my float64) bool {
	return mx >= b.x-hudChipHitPX && mx < b.x+b.w+hudChipHitPX && my >= b.y-1 && my < b.y+b.h+1
}

// hudChipAt: the clickable chip under the point (hudInfoNone = none). Only while the panel is really shown.
func (g *Game) hudChipAt(mx, my float64) int {
	if g.mode != ModePlay || g.pause.open || g.hudAlpha() < 0.5 {
		return hudInfoNone
	}
	for _, b := range g.hudChipBoxes() {
		if b.c.info != hudInfoNone && b.hit(mx, my) {
			return b.c.info
		}
	}
	return hudInfoNone
}

// hudChipHot: the pointer is on the chip of that kind, or its box is open.
func (g *Game) hudChipHot(kind int) bool {
	mx, my := hudInfoCursorFn()
	return g.hud.info == kind || g.hudChipAt(float64(mx), float64(my)) == kind
}

// hudInfoAvail: the chip of that kind is in the panel now.
func (g *Game) hudInfoAvail(kind int) bool {
	for _, c := range g.hudChips() {
		if c.info == kind && kind != hudInfoNone {
			return true
		}
	}
	return false
}

// hudInfoKeyFree: no action of the settings (player 1 or 2) uses the fixed key.
func hudInfoKeyFree() bool {
	for _, b := range []*Bindings{&binds, &binds2} {
		for _, a := range b {
			for _, k := range a.Keys {
				if k == hudInfoKey {
					return false
				}
			}
		}
	}
	return true
}

// updateHUDInfo: the clicks and the key (called by updateHUD, so a pause or a window freezes it too).
func (g *Game) updateHUDInfo() {
	h := &g.hud
	if h.info != hudInfoNone && !g.hudInfoAvail(h.info) { // its chip went away: the box goes too
		h.info = hudInfoNone
	}
	if g.mode != ModePlay {
		return
	}
	if d := *hudInfoDemo; d > 0 && g.time > 0.3 {
		*hudInfoDemo = 0
		switch d {
		case 1, 2:
			h.info = d
		case 3:
			for _, b := range g.hudChipBoxes() {
				if b.c.info == hudInfoObj {
					x, y := int(b.x+2), int(b.y+4)
					hudInfoCursorFn = func() (int, int) { return x, y }
				}
			}
		}
	}
	if hudInfoClickFn() {
		mx, my := hudInfoCursorFn()
		on := g.hudChipAt(float64(mx), float64(my))
		switch {
		case on == hudInfoNone: // anywhere else: close
			h.info = hudInfoNone
		case on == h.info: // the same chip again: close
			h.info = hudInfoNone
		default:
			h.info = on
		}
		return
	}
	if hudInfoKeyFn(hudInfoKey) && hudInfoKeyFree() {
		h.info = g.hudInfoNext(h.info)
	}
}

// hudInfoNext: the key walks RETO -> OBJ -> closed, skipping the ones that are not in the panel.
func (g *Game) hudInfoNext(cur int) int {
	for k := cur + 1; k <= hudInfoObj; k++ {
		if g.hudInfoAvail(k) {
			return k
		}
	}
	return hudInfoNone
}

// ---- the box --------------------------------------------------------------------------------------------

type hudInfoLine struct {
	s string
	c color.RGBA
}

// hudInfoLines: the lines of the box of that kind (already translated and wrapped), the first one is the title.
func (g *Game) hudInfoLines(kind int) []hudInfoLine {
	white, dim := rgb(0xf4f6ff), rgb(0xb8b0d0)
	var out []hudInfoLine
	add := func(s string, c color.RGBA) {
		for _, l := range g.wrapText(s, 1, hudInfoInnerW) {
			out = append(out, hudInfoLine{l, c})
		}
	}
	state := func(st int, ok string) string {
		switch st {
		case rsFailed:
			return tr("Estado: fallado")
		case rsSafe:
			return tr(ok)
		}
		return ""
	}
	clock := func(f string, left float64) string {
		l := maxI(0, int(left))
		return fmt.Sprintf(tr(f), l/60, l%60)
	}
	switch kind {
	case hudInfoReto:
		r := g.rt
		if r == nil {
			return nil
		}
		d := r.def()
		add(fmt.Sprintf(tr("RETO · %s"), tr(d.name)), rgb(0xff9030))
		add(tr(d.desc), white)
		s := state(r.state, "Estado: cumplido, cobras al ganar")
		if s == "" {
			switch d.kind {
			case rkCount:
				s = fmt.Sprintf(tr("Progreso: %d/%d"), minI(g.retoProgress(), d.need), d.need)
			case rkCalm:
				s = clock("Aguanta sin bajas tuyas: %d:%02d", retoCalmS-g.clockTime())
			case rkFast:
				s = clock("Tiempo restante: %d:%02d", retoFastS-g.clockTime())
			default:
				s = tr("Estado: en curso")
			}
		}
		add(s, white)
		add(fmt.Sprintf(tr("Recompensa: +%d puntos al ganar"), d.pts), rgb(0xf0e060))
	case hudInfoObj:
		r := g.obj
		if r == nil {
			return nil
		}
		o := r.o
		add(fmt.Sprintf(tr("OBJETIVO · %s"), objLang(o.name)), rgb(0xf0c030))
		add(objLang(o.goal), white)
		if pl := g.objPlateLines(); len(pl) > 1 && pl[1] != "" {
			add(pl[1], dim)
		}
		s := state(r.state, "Estado: cumplido")
		if s == "" {
			switch o.kind {
			case rkCount:
				s = fmt.Sprintf(tr("Progreso: %d/%d"), minI(g.objProgress(), o.need), o.need)
			case rkFast:
				s = clock("Tiempo restante: %d:%02d", o.secs-g.clockTime())
			default:
				s = tr("Estado: en curso")
			}
		}
		add(s, white)
		add(tr("Premio: la medalla de esta fiesta"), rgb(0xf0e060))
		if g.lvl != nil && g.lvl.Def != nil && g.medalOf(g.lvl.Def.Icon) == medalGold {
			add(tr("Ya tienes la medalla de esta fiesta"), dim)
		} else {
			add(tr("Gana la fiesta con el objetivo cumplido"), dim)
		}
	default:
		return nil
	}
	foot := "Clic o Q: cerrar"
	if kind == hudInfoReto && g.hudInfoAvail(hudInfoObj) {
		foot = "Clic: cerrar · Q: ver objetivo"
	}
	if !hudInfoKeyFree() {
		foot = "Clic: cerrar"
	}
	out = append(out, hudInfoLine{tr(foot), rgb(0x8a84a0)})
	return out
}

// hudInfoTextH: the height of a scale-1 line of text (the font box).
func (g *Game) hudInfoTextH() float64 {
	_, h := textMeasure(g, "ÁgjRETO")
	return math.Ceil(h)
}

// hudInfoStep: the pitch of the lines of the box (the font boxes never touch).
func (g *Game) hudInfoStep() float64 {
	return math.Max(hudInfoLineH, g.hudInfoTextH()+1)
}

// hudInfoRect: where the box of these lines goes (right of the HUD panel; under the police stars if it would touch them).
func (g *Game) hudInfoRect(lines []hudInfoLine) (x, y, w, h float64) {
	tw := 0.0
	for _, l := range lines {
		tw = math.Max(tw, g.textW(l.s, 1))
	}
	w = math.Ceil(tw) + 2*hudInfoPad
	n := float64(len(lines))
	h = (n-1)*g.hudInfoStep() + g.hudInfoTextH() + 2*hudInfoPad + 4 // +4: a little air above the footer
	x, y = hudX+hudCurW()+hudInfoSideGap, hudY
	if g.bandOn() { // under the band, by its chips
		return math.Min(bandSideX, screenW-16-w), 12, w, h
	}
	if sx, sy, sw, sh, ok := g.starsRect(); ok && x < sx+sw+hudInfoGap && x+w > sx-hudInfoGap && y < sy+sh+hudInfoGap {
		y = sy + sh + hudInfoGap
	}
	return
}

// starsRect: the police stars at the top centre (drawStars), when they are drawn.
func (g *Game) starsRect() (x, y, w, h float64, ok bool) {
	if g.bandOn() || g.mode != ModePlay || g.starsShown() <= 0 { // with the band the stars are not on the stage
		return 0, 0, 0, 0, false
	}
	const size, gap = 10.0, 3.0
	n := g.starCap()
	w = float64(n)*size + float64(n-1)*gap
	return math.Round(screenW/2 - w/2), 16, w, size, true
}

// hudInfoShown: the box is drawn this frame.
func (g *Game) hudInfoShown() bool {
	if g.hud.info == hudInfoNone || g.mode != ModePlay || !g.hudInfoAvail(g.hud.info) {
		return false
	}
	return true // v1.7.0: the cards and the news are in the message bar at the bottom (msgbar.go): nothing to give way to
}

// drawHUDInfo: the detail box (or, with the pointer on a chip and no box open, the "click" hint in its place).
func (g *Game) drawHUDInfo(dst *ebiten.Image) {
	if g.mode != ModePlay {
		return
	}
	if !g.hudInfoShown() {
		mx, my := hudInfoCursorFn()
		if g.hud.info == hudInfoNone && g.hudChipAt(float64(mx), float64(my)) != hudInfoNone {
			lines := []hudInfoLine{{tr("Clic: ver detalles"), rgb(0xf4f6ff)}}
			x, y, w, _ := g.hudInfoRect(lines)
			h := g.hudInfoTextH() + 8
			fillRect(dst, x, y, w-2*hudInfoPad+12, h, rgb(0x05070e))
			fillRect(dst, x, y, w-2*hudInfoPad+12, 1, rgb(0x6a4ab0))
			g.drawText(dst, lines[0].s, x+6, y+4, lines[0].c, 1)
		}
		return
	}
	kind := g.hud.info
	lines := g.hudInfoLines(kind)
	if len(lines) == 0 {
		return
	}
	x, y, w, h := g.hudInfoRect(lines)
	g.recPanel(x, y, w, h)
	edge := rgb(0xff9030)
	if kind == hudInfoObj {
		edge = rgb(0xf0c030)
	}
	fillRect(dst, x, y, w, h, rgb(0x08060f)) // opaque: what is under it does not show through
	fillRect(dst, x, y, w, 1, edge)
	fillRect(dst, x, y+h-1, w, 1, edge)
	fillRect(dst, x, y, 1, h, edge)
	fillRect(dst, x+w-1, y, 1, h, edge)
	ty := y + hudInfoPad
	for i, l := range lines {
		if i == len(lines)-1 {
			ty += 4
		}
		g.drawText(dst, l.s, x+hudInfoPad, ty, l.c, 1)
		ty += g.hudInfoStep()
	}
}

// drawChipHot: the light behind a chip under the pointer, stronger when its box is open (inside drawChipList).
func (g *Game) drawChipHot(dst *ebiten.Image, c hudChip, x, y float64) {
	if c.info == hudInfoNone || g.mode != ModePlay {
		return
	}
	open := g.hud.info == c.info
	mx, my := hudInfoCursorFn()
	hot := g.hudChipAt(float64(mx), float64(my)) == c.info
	if !open && !hot {
		return
	}
	w := g.hudChipW(c)
	a := uint8(40)
	if open {
		a = 70
	}
	fillRect(dst, x-2, y-1, w+4, hudChipHitH-1, rgba(0xffffff, a))
	fillRect(dst, x-2, y+hudChipHitH-2, w+4, 1, c.c) // underline in the chip colour
}
